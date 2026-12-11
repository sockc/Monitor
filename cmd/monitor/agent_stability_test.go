package main

import(
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "path/filepath"
 "testing"
 "time"
 "github.com/sockc/Monitor/internal/agentstability"
)
const testBootA="11111111-1111-1111-1111-111111111111"
const testBootB="22222222-2222-2222-2222-222222222222"
func stabilityEvent(i int)agentstability.Event{
 return agentstability.Event{ID:fmt.Sprintf("%032x",i),BootID:testBootA,Start:1796860800+int64(i)*100,End:1796860850+int64(i)*100,StartUptime:100,EndUptime:150,Kind:"transport"}
}
func TestAgentStabilityAPIReplayConflictAndIdentity(t *testing.T){
 db:=bootTestDB(t);ctx:=context.Background()
 s:=&Store{db:db,Nodes:map[string]Node{"node":{LastSeen:time.Now()},"other":{LastSeen:time.Now()}}}
 token,e:=rotateNodeCredential(ctx,db,"node");if e!=nil{t.Fatal(e)}
 other,e:=rotateNodeCredential(ctx,db,"other");if e!=nil{t.Fatal(e)}
 mux:=http.NewServeMux();registerAgentStability(mux,s,"legacy",func(w http.ResponseWriter,r *http.Request)bool{if r.Header.Get("X-Admin")!="yes"{w.WriteHeader(401);return false};return true})
 post:=func(key string,b agentstability.Batch)*httptest.ResponseRecorder{
  raw,_:=json.Marshal(b);r:=httptest.NewRequest("POST","https://monitor.test/api/v1/agent-stability",bytes.NewReader(raw));r.Header.Set("Authorization","Bearer "+key);w:=httptest.NewRecorder();mux.ServeHTTP(w,r);return w
 }
 b:=agentstability.Batch{Name:"node",Events:[]agentstability.Event{stabilityEvent(1)}}
 for _,key:=range []string{"wrong","legacy",other}{if w:=post(key,b);w.Code!=401||w.Header().Get("X-Monitor-Stability-Ack")!=""{t.Fatal(w.Code)}}
 for i:=0;i<2;i++{if w:=post(token,b);w.Code!=204||w.Header().Get("X-Monitor-Stability-Ack")!="1"{t.Fatal(w.Code,w.Body.String())}}
 changed:=stabilityEvent(1);changed.Kind="http"
 if w:=post(token,agentstability.Batch{Name:"node",Events:[]agentstability.Event{stabilityEvent(2),changed}});w.Code!=409{t.Fatal(w.Code)}
 var count int
 if e=db.QueryRow("SELECT COUNT(*) FROM agent_stability_events").Scan(&count);e!=nil||count!=1{t.Fatal(count,e)}
 invalid:=stabilityEvent(3);invalid.BootID="bad"
 if w:=post(token,agentstability.Batch{Name:"node",Events:[]agentstability.Event{invalid}});w.Code!=400{t.Fatal(w.Code)}
 r:=httptest.NewRequest("GET","https://monitor.test/api/v1/agent-stability?name=node",nil);w:=httptest.NewRecorder();mux.ServeHTTP(w,r);if w.Code!=401{t.Fatal(w.Code)}
 r.Header.Set("X-Admin","yes");w=httptest.NewRecorder();mux.ServeHTTP(w,r);var events []AgentStabilityRecord
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&events)!=nil||len(events)!=1||events[0].Event!=b.Events[0]{t.Fatal(w.Code,w.Body.String())}
 newToken,e:=rotateNodeCredential(ctx,db,"node");if e!=nil{t.Fatal(e)}
 if w:=post(token,b);w.Code!=401{t.Fatal(w.Code)}
 if w:=post(newToken,b);w.Code!=409{t.Fatal(w.Code)}
 if e=removeNode(ctx,db,"node");e!=nil{t.Fatal(e)}
 if e=db.QueryRow("SELECT COUNT(*) FROM agent_stability_events").Scan(&count);e!=nil||count!=0{t.Fatal(count,e)}
}
func TestAgentStabilityBoundedReplay(t *testing.T){
 db:=bootTestDB(t);ctx:=context.Background()
 for i:=1;i<=agentStabilityLimit+5;i++{
  code,e:=saveAgentStability(ctx,db,agentstability.Batch{Name:"node",Events:[]agentstability.Event{stabilityEvent(i)}},"legacy","legacy",time.Now())
  if e!=nil||code!=204{t.Fatal(code,e)}
 }
 code,e:=saveAgentStability(ctx,db,agentstability.Batch{Name:"node",Events:[]agentstability.Event{stabilityEvent(1)}},"legacy","legacy",time.Now())
 if e!=nil||code!=204{t.Fatal(code,e)}
 var count int;var earliest int64
 if e=db.QueryRow("SELECT COUNT(*),MIN(start) FROM agent_stability_events").Scan(&count,&earliest);e!=nil||count!=agentStabilityLimit||earliest!=stabilityEvent(6).Start{t.Fatal(count,earliest,e)}
}
func TestBootIDChangeAndMigration(t *testing.T){
 path:=filepath.Join(t.TempDir(),"monitor.db")
 db,e:=openDB(path);if e!=nil{t.Fatal(e)}
 // Simulate schema from the previous candidate, with one preserved row.
 if _,e=db.Exec("ALTER TABLE boot_cycles DROP COLUMN boot_id");e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO boot_cycles(name,id,boot_estimate,first_seen,last_seen,last_uptime) VALUES('node',1796860800,1796859800,1796860800,1796860800,1000)");e!=nil{t.Fatal(e)}
 if e=db.Close();e!=nil{t.Fatal(e)}
 db,e=openDB(path);if e!=nil{t.Fatal(e)};defer db.Close()
 ctx:=context.Background();base:=int64(1796860800)
 for i,id:=range []string{testBootA,testBootB}{
  ts:=base+60*int64(i+1)
  a,w,e:=ingestSample(ctx,db,Sample{Name:"node",Timestamp:time.Unix(ts,0),Uptime:uint64(1000+60*(i+1)),BootID:id},"legacy","legacy")
  if !a||!w||e!=nil{t.Fatal(a,w,e)}
 }
 out,e:=queryPersistentBootStats(ctx,db,"node",time.Unix(base+121,0))
 if e!=nil||out.Current==nil||out.Current.BootID!=testBootB||out.Current.GapCount!=0||len(out.Previous)!=1||out.Previous[0].BootID!=testBootA||out.Previous[0].CloseReason!="boot_id_changed"||out.Previous[0].GapCount!=1{t.Fatal(out,e)}
}
