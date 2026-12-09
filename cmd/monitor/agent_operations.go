package main

import (
 "context"
 "crypto/subtle"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "errors"
 "net/http"
 "strings"
 "time"
)

// One-shot allowlisted operations. No shell, arguments, host reboot, arbitrary
// executable, remote file path, URL, or legacy shared credentials are accepted.
// The agent must opt in locally. All capability entries are ephemeral.
type agentCapability struct {Instance string; Hash string; Seen int64}
type AgentOperation struct {
 ID string `json:"id"`
 Node string `json:"node"`
 Action string `json:"action"`
 State string `json:"state"`
 Created int64 `json:"created"`
 Deadline int64 `json:"deadline"`
 Updated int64 `json:"updated"`
}
type agentOps struct {s *Store; caps map[string]agentCapability}
type operationPoll struct {Name string `json:"name"`; Instance string `json:"instance"`; Capability string `json:"capability"`}
type operationCreate struct {Name string `json:"name"`; Action string `json:"action"`}
var errOpConflict=errors.New("operation unavailable or already active")
func validInstance(s string)bool{if len(s)!=64{return false};_,e:=hex.DecodeString(s);return e==nil}
func exactOperationCredential(ctx context.Context,db *sql.DB,name,token string)(string,bool){
 if token==""||len(token)>256{return "",false}
 var hash string
 if db.QueryRowContext(ctx,"SELECT hash FROM agent_tokens WHERE name=?",name).Scan(&hash)!=nil||hash=="REVOKED"{return "",false}
 return hash,subtle.ConstantTimeCompare([]byte(hash),[]byte(digest(token)))==1
}
func activeOpState(state string,deadline,now int64)string{
 if now>=deadline {if state=="queued"{return "expired"};if state=="dispatched"{return "unknown"}}
 return state
}
// Caller holds Store lock, serializing credential rotation, node deletion,
// task dispatch and receipt. State changes never retry an uncertain dispatch.
func (o *agentOps) poll(ctx context.Context,p operationPoll,hash string,now int64)(*AgentOperation,error){
 o.caps[p.Name]=agentCapability{p.Instance,hash,now}
 var a AgentOperation;var instance,taskHash string
 e:=o.s.db.QueryRowContext(ctx,"SELECT id,node,action,state,created,deadline,updated,instance,credential_hash FROM agent_operation WHERE node=? AND state IN ('queued','dispatched')",p.Name).Scan(&a.ID,&a.Node,&a.Action,&a.State,&a.Created,&a.Deadline,&a.Updated,&instance,&taskHash)
 if e==sql.ErrNoRows{return nil,nil};if e!=nil{return nil,e}
 next:=activeOpState(a.State,a.Deadline,now)
 if taskHash!=hash{if a.State=="queued"{next="cancelled"}else{next="unknown"}}else if next==a.State{
  switch a.State{case "queued":if instance==p.Instance{next="dispatched"}else{next="cancelled"}
  case "dispatched":if instance!=p.Instance{next="reconnected"}}
 }
 if next==a.State{return nil,nil}
 result,e:=o.s.db.ExecContext(ctx,"UPDATE agent_operation SET state=?,updated=? WHERE id=? AND state=?",next,now,a.ID,a.State);if e!=nil{return nil,e};n,e:=result.RowsAffected();if e!=nil||n!=1{return nil,e}
 if next!="dispatched"{return nil,nil};a.State=next;a.Updated=now;return &a,nil
}
func (o *agentOps) create(ctx context.Context,name string,now int64)(AgentOperation,error){
 var a AgentOperation
 cap,ok:=o.caps[name];node,exists:=o.s.Nodes[name]
 if !ok||!exists||now-cap.Seen>45||node.LastSeen.IsZero()||now-node.LastSeen.Unix()>45{return a,errOpConflict}
 var hash string
 if e:=o.s.db.QueryRowContext(ctx,"SELECT hash FROM agent_tokens WHERE name=?",name).Scan(&hash);e!=nil{return a,errOpConflict}
 if hash=="REVOKED"||hash!=cap.Hash{return a,errOpConflict}
 var upgrading int
 if e:=o.s.db.QueryRowContext(ctx,"SELECT COUNT(*) FROM agent_upgrade_job WHERE node=? AND state IN ('queued','dispatched') AND deadline>?",name,now).Scan(&upgrading);e!=nil{return a,e};if upgrading>0{return a,errOpConflict}
 id,e:=randomSecret();if e!=nil{return a,e}
 tx,e:=o.s.db.BeginTx(ctx,nil);if e!=nil{return a,e};defer tx.Rollback()
 // Expire stale tasks, then enforce a single active operation and a cooldown.
 if _,e=tx.ExecContext(ctx,"UPDATE agent_operation SET state=CASE WHEN state='queued' THEN 'expired' ELSE 'unknown' END,updated=? WHERE state IN ('queued','dispatched') AND deadline<=?",now,now);e!=nil{return a,e}
 if _,e=tx.ExecContext(ctx,"UPDATE agent_operation SET state=CASE WHEN state='queued' THEN 'cancelled' ELSE 'unknown' END,updated=? WHERE node=? AND state IN ('queued','dispatched') AND credential_hash<>?",now,name,hash);e!=nil{return a,e}
 var n int
 if e=tx.QueryRowContext(ctx,"SELECT COUNT(*) FROM agent_operation WHERE node=? AND (state IN ('queued','dispatched') OR created>?)",name,now-180).Scan(&n);e!=nil{return a,e};if n>0{return a,errOpConflict}
 a=AgentOperation{ID:id,Node:name,Action:"restart",State:"queued",Created:now,Deadline:now+120,Updated:now}
 if _,e=tx.ExecContext(ctx,"INSERT INTO agent_operation(id,node,credential_hash,instance,action,state,created,deadline,updated) VALUES(?,?,?,?,?,?,?,?,?)",a.ID,name,hash,cap.Instance,a.Action,a.State,a.Created,a.Deadline,a.Updated);e!=nil{return a,e}
 if _,e=tx.ExecContext(ctx,"DELETE FROM agent_operation WHERE state NOT IN ('queued','dispatched') AND (created<? OR id NOT IN (SELECT id FROM agent_operation ORDER BY created DESC,id DESC LIMIT 1000))",now-180*86400);e!=nil{return a,e}
 return a,tx.Commit()
}
func (o *agentOps) snapshot(ctx context.Context,now int64)(map[string]bool,[]AgentOperation,error){
 available:=map[string]bool{};ops:=[]AgentOperation{}
 for name,c:=range o.caps{n,ok:=o.s.Nodes[name];if !ok||now-c.Seen>45{delete(o.caps,name);continue};if n.LastSeen.IsZero()||now-n.LastSeen.Unix()>45{continue}
 var hash string;if o.s.db.QueryRowContext(ctx,"SELECT hash FROM agent_tokens WHERE name=?",name).Scan(&hash)==nil&&hash==c.Hash&&hash!="REVOKED"{available[name]=true}}
 rows,e:=o.s.db.QueryContext(ctx,"SELECT id,node,action,state,created,deadline,updated FROM agent_operation ORDER BY created DESC,id DESC LIMIT 100");if e!=nil{return nil,nil,e};defer rows.Close()
 for rows.Next(){var a AgentOperation;if e=rows.Scan(&a.ID,&a.Node,&a.Action,&a.State,&a.Created,&a.Deadline,&a.Updated);e!=nil{return nil,nil,e};a.State=activeOpState(a.State,a.Deadline,now);ops=append(ops,a)}
 return available,ops,rows.Err()
}
func registerAgentOperations(mux *http.ServeMux,s *Store,authorized func(http.ResponseWriter,*http.Request)bool){
 o:=&agentOps{s:s,caps:map[string]agentCapability{}}
 mux.HandleFunc("/api/v1/agent-operation/poll",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST"{http.Error(w,"method",405);return}
  if !strings.HasPrefix(r.Header.Get("Authorization"),"Bearer "){http.Error(w,"unauthorized",401);return}
  r.Body=http.MaxBytesReader(w,r.Body,2048);defer r.Body.Close();var p operationPoll
  dec:=json.NewDecoder(r.Body);dec.DisallowUnknownFields();if dec.Decode(&p)!=nil||!validNodeName(p.Name)||!validInstance(p.Instance)||p.Capability!="restart-v1"{http.Error(w,"invalid poll",400);return}
  s.Lock();defer s.Unlock()
  hash,ok:=exactOperationCredential(r.Context(),s.db,p.Name,strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer "));if !ok{http.Error(w,"unauthorized",401);return}
  if _,ok=s.Nodes[p.Name];!ok{http.Error(w,"unknown node",404);return}
  a,e:=o.poll(r.Context(),p,hash,time.Now().Unix());if e!=nil{http.Error(w,"operation error",500);return}
  w.Header().Set("Cache-Control","no-store");if a==nil{w.WriteHeader(204);return};w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(a)
 })
 mux.HandleFunc("/api/v1/agent-operations",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return};w.Header().Set("Cache-Control","no-store")
  if r.Method=="GET"{s.Lock();defer s.Unlock();available,ops,e:=o.snapshot(r.Context(),time.Now().Unix());if e!=nil{http.Error(w,"operation error",500);return};w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(struct{Available map[string]bool `json:"available"`;Operations []AgentOperation `json:"operations"`}{available,ops});return}
  if r.Method!="POST"{http.Error(w,"method",405);return};if !sameOrigin(r){http.Error(w,"origin",403);return}
  r.Body=http.MaxBytesReader(w,r.Body,2048);defer r.Body.Close();var p operationCreate
  dec:=json.NewDecoder(r.Body);dec.DisallowUnknownFields();if dec.Decode(&p)!=nil||!validNodeName(p.Name)||p.Action!="restart"{http.Error(w,"invalid operation",400);return}
  s.Lock();defer s.Unlock();a,e:=o.create(r.Context(),p.Name,time.Now().Unix());if errors.Is(e,errOpConflict){http.Error(w,"node unavailable or operation active/cooldown",409);return};if e!=nil{http.Error(w,"operation error",500);return}
  w.Header().Set("Content-Type","application/json");w.WriteHeader(201);json.NewEncoder(w).Encode(a)
 })
}
