package main
import (
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "io"
 "net/http"
 "strings"
 "time"
 "github.com/sockc/Monitor/internal/agentstability"
)
const agentStabilityLimit=256
func validStabilityBootID(id string)bool{return agentstability.ValidBootID(id)}
type AgentStabilityRecord struct{agentstability.Event;Received int64 `json:"received"`}
func saveAgentStability(ctx context.Context,db *sql.DB,b agentstability.Batch,token,legacy string,now time.Time)(int,error){
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return 500,e};defer tx.Rollback()
 if token==""||!validNodeToken(ctx,tx,b.Name,token,legacy){return 401,nil}
 sum:=sha256.Sum256([]byte(token));hash:=hex.EncodeToString(sum[:])
 for _,v:=range b.Events{
  var old agentstability.Event;var bound string;var interrupted int
  e=tx.QueryRowContext(ctx,"SELECT id,boot_id,start,end,start_uptime,end_uptime,kind,interrupted,credential_hash FROM agent_stability_events WHERE name=? AND id=?",b.Name,v.ID).Scan(&old.ID,&old.BootID,&old.Start,&old.End,&old.StartUptime,&old.EndUptime,&old.Kind,&interrupted,&bound)
  if e==nil{old.Interrupted=interrupted!=0;if old!=v||bound!=hash{return 409,nil};continue}
  if e!=sql.ErrNoRows{return 500,e}
  if _,e=tx.ExecContext(ctx,"INSERT INTO agent_stability_events(name,id,credential_hash,boot_id,start,end,start_uptime,end_uptime,kind,interrupted,received) VALUES(?,?,?,?,?,?,?,?,?,?,?)",b.Name,v.ID,hash,v.BootID,v.Start,v.End,v.StartUptime,v.EndUptime,v.Kind,v.Interrupted,now.Unix());e!=nil{return 500,e}
 }
 if _,e=tx.ExecContext(ctx,"DELETE FROM agent_stability_events WHERE name=? AND id NOT IN (SELECT id FROM agent_stability_events WHERE name=? ORDER BY end DESC,id DESC LIMIT ?)",b.Name,b.Name,agentStabilityLimit);e!=nil{return 500,e}
 if e=tx.Commit();e!=nil{return 500,e};return 204,nil
}
func registerAgentStability(mux *http.ServeMux,s *Store,legacy string,authorized func(http.ResponseWriter,*http.Request)bool){
 mux.HandleFunc("/api/v1/agent-stability",func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  if r.Method==http.MethodPost{
   r.Body=http.MaxBytesReader(w,r.Body,16*1024);defer r.Body.Close()
   var b agentstability.Batch;dec:=json.NewDecoder(r.Body);dec.DisallowUnknownFields()
   if dec.Decode(&b)!=nil||dec.Decode(new(any))!=io.EOF||!validNodeName(b.Name)||len(b.Events)<1||len(b.Events)>agentstability.MaxBatch{http.Error(w,"invalid batch",400);return}
   ids:=map[string]bool{}
   for _,v:=range b.Events{if !agentstability.ValidEvent(v)||ids[v.ID]{http.Error(w,"invalid event",400);return};ids[v.ID]=true}
   if !strings.HasPrefix(r.Header.Get("Authorization"),"Bearer "){http.Error(w,"unauthorized",401);return}
   ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel()
   s.Lock();defer s.Unlock()
   if n,ok:=s.Nodes[b.Name];!ok||n.LastSeen.IsZero(){http.Error(w,"unauthorized",401);return}
   status,e:=saveAgentStability(ctx,s.db,b,strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer "),legacy,time.Now())
   if e!=nil||status!=204{http.Error(w,http.StatusText(status),status);return}
   w.Header().Set("X-Monitor-Stability-Ack","1");w.WriteHeader(204);return
  }
  if !authorized(w,r){return}
  if r.Method!=http.MethodGet{http.Error(w,"method",405);return}
  name:=r.URL.Query().Get("name");if !validNodeName(name){http.Error(w,"invalid node",400);return}
  s.RLock();_,ok:=s.Nodes[name];s.RUnlock();if !ok{http.Error(w,"unknown node",404);return}
  ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel()
  rows,e:=s.db.QueryContext(ctx,"SELECT id,boot_id,start,end,start_uptime,end_uptime,kind,interrupted,received FROM agent_stability_events WHERE name=? AND NOT EXISTS(SELECT 1 FROM agent_tokens WHERE name=? AND hash='REVOKED') ORDER BY end DESC,id DESC LIMIT ?",name,name,agentStabilityLimit)
  if e!=nil{http.Error(w,"database error",500);return};defer rows.Close()
  out:=[]AgentStabilityRecord{}
  for rows.Next(){var v AgentStabilityRecord;if e=rows.Scan(&v.ID,&v.BootID,&v.Start,&v.End,&v.StartUptime,&v.EndUptime,&v.Kind,&v.Interrupted,&v.Received);e!=nil{http.Error(w,"database error",500);return};out=append(out,v)}
  if e=rows.Err();e!=nil{http.Error(w,"database error",500);return}
  w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(out)
 })
}
