package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "net/http"
 "time"
 "math"
)

// Per-node override; global webhook is authoritative. Maintenance only
// pauses operational alerts, preserving open incidents and traffic reminders.
type ManagementPolicy struct {
 Name string `json:"name"`
 Override bool `json:"override"`
 OfflineSeconds int `json:"offline_seconds"`
 CPUThreshold float64 `json:"cpu_threshold"`
 MemoryThreshold float64 `json:"memory_threshold"`
 DiskThreshold float64 `json:"disk_threshold"`
 DurationSeconds int `json:"duration_seconds"`
 MaintenanceUntil int64 `json:"maintenance_until"`
}
func (p ManagementPolicy) effective(global AlertSettings) AlertSettings {
 if p.Override {global.OfflineSeconds=p.OfflineSeconds;global.CPUThreshold=p.CPUThreshold;global.MemoryThreshold=p.MemoryThreshold;global.DiskThreshold=p.DiskThreshold;global.DurationSeconds=p.DurationSeconds}
 return global
}
func(p ManagementPolicy) paused(kind string,now time.Time) bool {
 if p.MaintenanceUntil<=now.Unix(){return false}
 switch kind{case "offline","cpu","memory","disk","network":return true};return false
}
func validManagementPolicy(p ManagementPolicy,now time.Time)bool{
 if !validNodeName(p.Name)||p.MaintenanceUntil<0||p.MaintenanceUntil>now.Add(7*24*time.Hour).Unix(){return false}
 if !p.Override{return true}
 if p.OfflineSeconds<30||p.OfflineSeconds>3600||p.DurationSeconds<30||p.DurationSeconds>3600{return false}
 for _,v:=range []float64{p.CPUThreshold,p.MemoryThreshold,p.DiskThreshold}{if math.IsNaN(v)||math.IsInf(v,0)||v<1||v>100{return false}}
 return true
}
func readManagementPolicies(ctx context.Context,db *sql.DB)(map[string]ManagementPolicy,error){
 out:=map[string]ManagementPolicy{}
 rows,e:=db.QueryContext(ctx,"SELECT p.name,p.config,p.maintenance_until FROM node_alert_policy p WHERE NOT EXISTS(SELECT 1 FROM agent_tokens t WHERE t.name=p.name AND t.hash='REVOKED')");if e!=nil{return nil,e};defer rows.Close()
 for rows.Next(){var p ManagementPolicy;var name,raw string;var until int64;if e=rows.Scan(&name,&raw,&until);e!=nil{return nil,e};if e=json.Unmarshal([]byte(raw),&p);e!=nil{return nil,e};p.Name=name;p.MaintenanceUntil=until;out[name]=p}
 return out,rows.Err()
}
type ManagementAudit struct {At int64 `json:"at"`;Node string `json:"node"`;Action string `json:"action"`}
func readManagementAudit(ctx context.Context,db *sql.DB)([]ManagementAudit,error){
 out:=[]ManagementAudit{};rows,e:=db.QueryContext(ctx,"SELECT at,node,action FROM management_audit ORDER BY id DESC LIMIT 100");if e!=nil{return nil,e};defer rows.Close()
 for rows.Next(){var a ManagementAudit;if e=rows.Scan(&a.At,&a.Node,&a.Action);e!=nil{return nil,e};out=append(out,a)};return out,rows.Err()
}
// Configuration and audit are atomic; no credentials or arbitrary commands.
func saveManagementPolicy(ctx context.Context,db *sql.DB,p ManagementPolicy,now time.Time)error{
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if p.MaintenanceUntil<=now.Unix(){p.MaintenanceUntil=0}
 raw,e:=json.Marshal(p);if e!=nil{return e}
 if !p.Override&&p.MaintenanceUntil==0{_,e=tx.ExecContext(ctx,"DELETE FROM node_alert_policy WHERE name=?",p.Name)}else{_,e=tx.ExecContext(ctx,"INSERT INTO node_alert_policy(name,config,maintenance_until) VALUES(?,?,?) ON CONFLICT(name) DO UPDATE SET config=excluded.config,maintenance_until=excluded.maintenance_until",p.Name,string(raw),p.MaintenanceUntil)}
 if e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"INSERT INTO management_audit(at,node,action) VALUES(?,?,?)",now.Unix(),p.Name,"alert_policy_saved");e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"DELETE FROM management_audit WHERE id NOT IN (SELECT id FROM management_audit ORDER BY id DESC LIMIT 1000) OR at<?",now.Add(-180*24*time.Hour).Unix());e!=nil{return e}
 return tx.Commit()
}
func registerManagementPolicy(mux *http.ServeMux,s *Store,authorized func(http.ResponseWriter,*http.Request)bool){
 mux.HandleFunc("/api/v1/management-policy",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return};w.Header().Set("Cache-Control","no-store")
  if r.Method=="GET"{policies,e:=readManagementPolicies(r.Context(),s.db);if e!=nil{http.Error(w,"database error",500);return};audit,e:=readManagementAudit(r.Context(),s.db);if e!=nil{http.Error(w,"database error",500);return};global:=getAlertSettings(s.db);global.Webhook="";w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(struct{Global AlertSettings `json:"global"`;Policies map[string]ManagementPolicy `json:"policies"`;Audit []ManagementAudit `json:"audit"`}{global,policies,audit});return}
  if r.Method!="POST"{http.Error(w,"method",405);return};if !sameOrigin(r){http.Error(w,"origin",403);return}
  r.Body=http.MaxBytesReader(w,r.Body,4096);defer r.Body.Close()
  var p ManagementPolicy;decoder:=json.NewDecoder(r.Body);decoder.DisallowUnknownFields()
  now:=time.Now();if decoder.Decode(&p)!=nil||!validManagementPolicy(p,now){http.Error(w,"invalid policy",400);return}
  s.Lock();defer s.Unlock();if _,ok:=s.Nodes[p.Name];!ok{http.Error(w,"unknown node",404);return}
  if e:=saveManagementPolicy(r.Context(),s.db,p,now);e!=nil{http.Error(w,"database error",500);return};w.WriteHeader(204)
 })
}
