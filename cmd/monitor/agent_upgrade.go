package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "net/http"
 "os"
 "strconv"
 "strings"
 "time"
)

// Upgrade jobs deliberately use a separate, locally provisioned worker.
// The Server may request only its explicitly pinned release version; the
// worker must independently opt into that exact version. No command/URL is accepted.
const upgradeBatchLimit=3
const upgradeDeadline=20*60
const upgradeCooldown=30*60
type UpgradeJob struct {
 ID string `json:"id"`
 Node string `json:"node"`
 Target string `json:"target"`
 State string `json:"state"`
 Created int64 `json:"created"`
 Deadline int64 `json:"deadline"`
 Updated int64 `json:"updated"`
}
type upgradeCap struct {Hash,Target string;Seen int64}
type upgradeService struct{s *Store;target string;caps map[string]upgradeCap}
type upgradePoll struct{Name string `json:"name"`;Target string `json:"target"`;Worker string `json:"worker"`}
type upgradeReceipt struct{Name string `json:"name"`;ID string `json:"id"`;Worker string `json:"worker"`;Outcome string `json:"outcome"`}
type UpgradeNode struct{Name string `json:"name"`;Version string `json:"version"`;Platform string `json:"platform"`;Status string `json:"status"`;Eligible bool `json:"eligible"`}
var errUpgradeConflict=errors.New("upgrade unavailable")
func parseReleaseVersion(v string)([4]int,bool){
 var out [4]int
 if !strings.HasPrefix(v,"v"){return out,false}
 parts:=strings.Split(v[1:],".");if len(parts)<3||len(parts)>4{return out,false}
 for i,p:=range parts{if len(p)==0||len(p)>6||len(p)>1&&p[0]=='0'{return out,false};for _,c:=range p{if c<'0'||c>'9'{return out,false}};n,e:=strconv.Atoi(p);if e!=nil{return out,false};out[i]=n}
 return out,true
}
func compareReleaseVersion(a,b string)(int,bool){
 x,ok:=parseReleaseVersion(a);y,ok2:=parseReleaseVersion(b);if !ok||!ok2{return 0,false}
 for i:=range x{if x[i]<y[i]{return -1,true};if x[i]>y[i]{return 1,true}};return 0,true
}
func configuredUpgradeTarget()string{
 target:=os.Getenv("MONITOR_REMOTE_UPGRADE_TARGET")
 if os.Getenv("MONITOR_REMOTE_UPGRADE_ENABLED")!="1"||target!=monitorVersion{return ""}
 if _,ok:=parseReleaseVersion(target);!ok{return ""};return target
}
func upgradePlatform(n Node)bool{
 if n.Arch!="amd64"&&n.Arch!="arm64"{return false}
 osName:=strings.ToLower(strings.TrimSpace(n.OS))
 // Existing Agent reports os-release PRETTY_NAME, not runtime.GOOS.
 // The local worker will independently verify a supported systemd installation.
 for _,prefix:=range []string{"linux","ubuntu","debian","fedora","centos","rocky linux","almalinux","red hat","oracle linux","opensuse","suse linux","arch linux","amazon linux","raspbian","raspberry pi os"}{
  if osName==prefix||strings.HasPrefix(osName,prefix+" "){return true}
 }
 return false
}
func upgradeVersionStatus(version,target string)string{
 cmp,ok:=compareReleaseVersion(version,target);if !ok{return "unknown"};if cmp<0{return "older"};if cmp>0{return "newer"};return "current"
}
func(u *upgradeService) nodeStatus(ctx context.Context,name string,n Node,now int64)UpgradeNode{
 x:=UpgradeNode{Name:name,Version:n.AgentVersion,Platform:n.OS+" "+n.Arch,Status:upgradeVersionStatus(n.AgentVersion,monitorVersion)}
 if u.target==""||x.Status!="older"||!upgradePlatform(n)||n.LastSeen.IsZero()||now-n.LastSeen.Unix()>45{return x}
 cap,ok:=u.caps[name];if !ok||cap.Target!=u.target||now-cap.Seen>90{return x}
 var hash string
 if u.s.db.QueryRowContext(ctx,"SELECT hash FROM agent_tokens WHERE name=?",name).Scan(&hash)!=nil||hash=="REVOKED"||hash!=cap.Hash{return x}
 var active int
 if u.s.db.QueryRowContext(ctx,"SELECT (SELECT COUNT(*) FROM agent_upgrade_job WHERE node=? AND (created>? OR (state IN ('queued','dispatched') AND deadline>?)))+(SELECT COUNT(*) FROM agent_operation WHERE node=? AND state IN ('queued','dispatched') AND deadline>?)",name,now-upgradeCooldown,now,name,now).Scan(&active)!=nil||active>0{return x}
 x.Eligible=true;return x
}
// All callers serialize with Store lock. Batch submission is atomic, never
// silently skips a node, and never permits overlapping restart/upgrade work.
func(u *upgradeService) create(ctx context.Context,names []string,now int64)([]UpgradeJob,error){
 if u.target==""||len(names)<1||len(names)>upgradeBatchLimit{return nil,errUpgradeConflict}
 seen:=map[string]bool{}
 for _,name:=range names{n,ok:=u.s.Nodes[name];if !ok||!validNodeName(name)||seen[name]||!u.nodeStatus(ctx,name,n,now).Eligible{return nil,errUpgradeConflict};seen[name]=true}
 tx,e:=u.s.db.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"UPDATE agent_upgrade_job SET state=CASE WHEN state='queued' THEN 'expired' ELSE 'unknown' END,updated=? WHERE state IN ('queued','dispatched') AND deadline<=?",now,now);e!=nil{return nil,e}
 var active int;if e=tx.QueryRowContext(ctx,"SELECT COUNT(*) FROM agent_upgrade_job WHERE state IN ('queued','dispatched')").Scan(&active);e!=nil{return nil,e};if active+len(names)>upgradeBatchLimit{return nil,errUpgradeConflict}
 out:=[]UpgradeJob{}
 for _,name:=range names{id,e:=randomSecret();if e!=nil{return nil,e};a:=UpgradeJob{ID:id,Node:name,Target:u.target,State:"queued",Created:now,Deadline:now+upgradeDeadline,Updated:now}
  if _,e=tx.ExecContext(ctx,"INSERT INTO agent_upgrade_job(id,node,credential_hash,target,state,created,deadline,updated) VALUES(?,?,?,?,?,?,?,?)",id,name,u.caps[name].Hash,a.Target,a.State,now,a.Deadline,now);e!=nil{return nil,e};out=append(out,a)
 }
 if _,e=tx.ExecContext(ctx,"DELETE FROM agent_upgrade_job WHERE state NOT IN ('queued','dispatched') AND (created<? OR id NOT IN (SELECT id FROM agent_upgrade_job ORDER BY created DESC,id DESC LIMIT 1000))",now-180*86400);e!=nil{return nil,e}
 return out,tx.Commit()
}
func(u *upgradeService) poll(ctx context.Context,p upgradePoll,hash string,now int64)(*UpgradeJob,error){
 if u.target==""||p.Target!=u.target{return nil,errUpgradeConflict}
 n,ok:=u.s.Nodes[p.Name];if !ok||!upgradePlatform(n)||n.LastSeen.IsZero()||now-n.LastSeen.Unix()>45{return nil,errUpgradeConflict}
 u.caps[p.Name]=upgradeCap{hash,p.Target,now}
 var a UpgradeJob;var taskHash string
 e:=u.s.db.QueryRowContext(ctx,"SELECT id,node,target,state,created,deadline,updated,credential_hash FROM agent_upgrade_job WHERE node=? AND state IN ('queued','dispatched')",p.Name).Scan(&a.ID,&a.Node,&a.Target,&a.State,&a.Created,&a.Deadline,&a.Updated,&taskHash)
 if e==sql.ErrNoRows{return nil,nil};if e!=nil{return nil,e}
 next:=activeOpState(a.State,a.Deadline,now)
 if taskHash!=hash||a.Target!=p.Target{if a.State=="queued"{next="cancelled"}else{next="unknown"}}else if a.State=="queued"&&next=="queued"{cmp,valid:=compareReleaseVersion(n.AgentVersion,p.Target);if !valid||cmp>=0{next="cancelled"}else{next="dispatched"}}
 if next==a.State{return nil,nil}
 worker:="";if next=="dispatched"{worker=p.Worker}
 if _,e=u.s.db.ExecContext(ctx,"UPDATE agent_upgrade_job SET state=?,worker=?,updated=? WHERE id=? AND state=?",next,worker,now,a.ID,a.State);e!=nil{return nil,e}
 if next!="dispatched"{return nil,nil};a.State=next;a.Updated=now;return &a,nil
}
// Verify is read-only: the local worker commits its binary transaction only
// after the Server observes fresh target-version telemetry. A lost verification
// response can therefore never mark a subsequently rolled-back job successful.
func(u *upgradeService) verify(ctx context.Context,p upgradeReceipt,hash string,now int64)error{
 var target,state,worker,taskHash string;var deadline,updated int64
 e:=u.s.db.QueryRowContext(ctx,"SELECT target,state,worker,credential_hash,deadline,updated FROM agent_upgrade_job WHERE id=? AND node=?",p.ID,p.Name).Scan(&target,&state,&worker,&taskHash,&deadline,&updated)
 if e==sql.ErrNoRows{return errUpgradeConflict};if e!=nil{return e}
 if p.Outcome!="succeeded"||state!="dispatched"||worker!=p.Worker||hash!=taskHash||target!=u.target||now>=deadline{return errUpgradeConflict}
 n,ok:=u.s.Nodes[p.Name];if !ok||n.AgentVersion!=target||n.LastSeen.Unix()<=updated||now-n.LastSeen.Unix()>45{return errUpgradeConflict}
 return nil
}
func(u *upgradeService) receipt(ctx context.Context,p upgradeReceipt,hash string,now int64)error{
 var a UpgradeJob;var worker,taskHash string
 e:=u.s.db.QueryRowContext(ctx,"SELECT id,node,target,state,created,deadline,updated,worker,credential_hash FROM agent_upgrade_job WHERE id=? AND node=?",p.ID,p.Name).Scan(&a.ID,&a.Node,&a.Target,&a.State,&a.Created,&a.Deadline,&a.Updated,&worker,&taskHash)
 if e==sql.ErrNoRows{return errUpgradeConflict};if e!=nil{return e}
 if hash!=taskHash||worker!=p.Worker||u.target!=a.Target{return errUpgradeConflict}
 if p.Outcome!="succeeded"&&p.Outcome!="failed"&&p.Outcome!="rolled_back"{return errUpgradeConflict}
 if a.State==p.Outcome{return nil} // exact duplicate receipt
 if a.State!="dispatched"||now>=a.Deadline{return errUpgradeConflict}
 if p.Outcome=="succeeded"{n,ok:=u.s.Nodes[p.Name];if !ok||n.AgentVersion!=a.Target||n.LastSeen.Unix()<=a.Updated||now-n.LastSeen.Unix()>45{return errUpgradeConflict}}
 tx,e:=u.s.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 result,e:=tx.ExecContext(ctx,"UPDATE agent_upgrade_job SET state=?,updated=? WHERE id=? AND state='dispatched'",p.Outcome,now,a.ID);if e!=nil{return e}
 count,e:=result.RowsAffected();if e!=nil{return e};if count!=1{return errUpgradeConflict}
 if e=enqueueLifecycleTelegramTx(ctx,tx,a.Node,"upgrade_"+p.Outcome,a.ID,now);e!=nil{return e}
 return tx.Commit()
}
func(u *upgradeService) inventory(ctx context.Context,now int64)([]UpgradeNode,[]UpgradeJob,error){
 nodes:=[]UpgradeNode{};for name,n:=range u.s.Nodes{nodes=append(nodes,u.nodeStatus(ctx,name,n,now))}
 for name,c:=range u.caps{if _,ok:=u.s.Nodes[name];!ok||now-c.Seen>90{delete(u.caps,name)}}
 jobs:=[]UpgradeJob{};rows,e:=u.s.db.QueryContext(ctx,"SELECT id,node,target,state,created,deadline,updated FROM agent_upgrade_job ORDER BY created DESC,id DESC LIMIT 100");if e!=nil{return nil,nil,e};defer rows.Close()
 for rows.Next(){var a UpgradeJob;if e=rows.Scan(&a.ID,&a.Node,&a.Target,&a.State,&a.Created,&a.Deadline,&a.Updated);e!=nil{return nil,nil,e};a.State=activeOpState(a.State,a.Deadline,now);jobs=append(jobs,a)}
 return nodes,jobs,rows.Err()
}
func registerAgentUpgrades(mux *http.ServeMux,s *Store,authorized func(http.ResponseWriter,*http.Request)bool){
 u:=&upgradeService{s:s,target:configuredUpgradeTarget(),caps:map[string]upgradeCap{}}
 fail:=func(w http.ResponseWriter,e error){if errors.Is(e,errUpgradeConflict){http.Error(w,"upgrade unavailable or conflicting state",409)}else{http.Error(w,"upgrade database error",500)}}
 write:=func(w http.ResponseWriter,status int,v any){w.Header().Set("Cache-Control","no-store");w.Header().Set("Content-Type","application/json");w.WriteHeader(status);json.NewEncoder(w).Encode(v)}
 decode:=func(w http.ResponseWriter,r *http.Request,v any)bool{r.Body=http.MaxBytesReader(w,r.Body,4096);defer r.Body.Close();d:=json.NewDecoder(r.Body);d.DisallowUnknownFields();return d.Decode(v)==nil}
 mux.HandleFunc("/api/v1/agent-upgrades",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return};w.Header().Set("Cache-Control","no-store")
  if r.Method=="GET"{s.Lock();defer s.Unlock();nodes,jobs,e:=u.inventory(r.Context(),time.Now().Unix());if e!=nil{fail(w,e);return};write(w,200,struct{Reference string `json:"reference"`;Enabled bool `json:"enabled"`;Nodes []UpgradeNode `json:"nodes"`;Jobs []UpgradeJob `json:"jobs"`}{monitorVersion,u.target!="",nodes,jobs});return}
  if r.Method!="POST"{http.Error(w,"method",405);return};if !sameOrigin(r){http.Error(w,"origin",403);return};var in struct{Names []string `json:"names"`}
  if !decode(w,r,&in){http.Error(w,"invalid request",400);return}
  s.Lock();defer s.Unlock();jobs,e:=u.create(r.Context(),in.Names,time.Now().Unix());if e!=nil{fail(w,e);return};write(w,201,jobs)
 })
 mux.HandleFunc("/api/v1/agent-upgrade/poll",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST"{http.Error(w,"method",405);return};if !strings.HasPrefix(r.Header.Get("Authorization"),"Bearer "){http.Error(w,"unauthorized",401);return}
  var p upgradePoll;if !decode(w,r,&p)||!validNodeName(p.Name)||!validInstance(p.Worker){http.Error(w,"invalid poll",400);return}
  s.Lock();defer s.Unlock();hash,ok:=exactOperationCredential(r.Context(),s.db,p.Name,strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer "));if !ok{http.Error(w,"unauthorized",401);return}
  a,e:=u.poll(r.Context(),p,hash,time.Now().Unix());if e!=nil{fail(w,e);return};if a==nil{w.Header().Set("Cache-Control","no-store");w.WriteHeader(204);return};write(w,200,a)
 })
 mux.HandleFunc("/api/v1/agent-upgrade/verify",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST"{http.Error(w,"method",405);return};if !strings.HasPrefix(r.Header.Get("Authorization"),"Bearer "){http.Error(w,"unauthorized",401);return}
  var p upgradeReceipt;if !decode(w,r,&p)||!validNodeName(p.Name)||!validInstance(p.Worker)||!validInstance(p.ID){http.Error(w,"invalid verification",400);return}
  s.Lock();defer s.Unlock();hash,ok:=exactOperationCredential(r.Context(),s.db,p.Name,strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer "));if !ok{http.Error(w,"unauthorized",401);return}
  if e:=u.verify(r.Context(),p,hash,time.Now().Unix());e!=nil{fail(w,e);return};w.Header().Set("Cache-Control","no-store");w.WriteHeader(204)
 })
 mux.HandleFunc("/api/v1/agent-upgrade/receipt",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST"{http.Error(w,"method",405);return};if !strings.HasPrefix(r.Header.Get("Authorization"),"Bearer "){http.Error(w,"unauthorized",401);return}
  var p upgradeReceipt;if !decode(w,r,&p)||!validNodeName(p.Name)||!validInstance(p.Worker)||!validInstance(p.ID){http.Error(w,"invalid receipt",400);return}
  s.Lock();defer s.Unlock();hash,ok:=exactOperationCredential(r.Context(),s.db,p.Name,strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer "));if !ok{http.Error(w,"unauthorized",401);return}
  if e:=u.receipt(r.Context(),p,hash,time.Now().Unix());e!=nil{fail(w,e);return};w.Header().Set("Cache-Control","no-store");w.WriteHeader(204)
 })
}
