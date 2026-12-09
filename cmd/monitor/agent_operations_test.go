package main
import("context";"testing";"time";"path/filepath";"strings";"net/http";"net/http/httptest")
func TestAgentOperationLifecycle(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"ops.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 ctx:=context.Background();now:=time.Now().Unix();hash:=digest("secret")
 if _,e=db.Exec("INSERT INTO agent_tokens(name,hash) VALUES(?,?)","n",hash);e!=nil{t.Fatal(e)}
 s:=&Store{db:db,Nodes:map[string]Node{"n":{LastSeen:time.Unix(now,0)}}};o:=&agentOps{s:s,caps:map[string]agentCapability{}}
 p:=operationPoll{Name:"n",Instance:strings.Repeat("a",64),Capability:"restart-v1"}
 if _,e=o.create(ctx,"n",now);e==nil{t.Fatal("non-opt-in accepted")}
 if _,ok:=exactOperationCredential(ctx,db,"n","wrong");ok{t.Fatal("wrong credential")}
 if _,ok:=exactOperationCredential(ctx,db,"missing","secret");ok{t.Fatal("legacy credential accepted")}
 if a,e:=o.poll(ctx,p,hash,now);e!=nil||a!=nil{t.Fatal(a,e)}
 a,e:=o.create(ctx,"n",now);if e!=nil{t.Fatal(e)}
 if _,e=o.create(ctx,"n",now);e==nil{t.Fatal("duplicate")}
 b,e:=o.poll(ctx,p,hash,now+1);if e!=nil||b==nil||b.ID!=a.ID||b.State!="dispatched"{t.Fatal(b,e)}
 if b,e=o.poll(ctx,p,hash,now+2);e!=nil||b!=nil{t.Fatal("redelivery",b,e)}
 p.Instance=strings.Repeat("b",64)
 if b,e=o.poll(ctx,p,hash,now+3);e!=nil||b!=nil{t.Fatal(b,e)}
 _,ops,e:=o.snapshot(ctx,now+4);if e!=nil||len(ops)!=1||ops[0].State!="reconnected"{t.Fatal(ops,e)}
 if _,e=o.create(ctx,"n",now+4);e==nil{t.Fatal("cooldown bypass")}
 later:=now+181;s.Nodes["n"]=Node{LastSeen:time.Unix(later,0)}
 if _,e=o.poll(ctx,p,hash,later);e!=nil{t.Fatal(e)}
 if _,e=o.create(ctx,"n",later);e!=nil{t.Fatal(e)}
 if _,e=db.Exec("UPDATE agent_tokens SET hash=? WHERE name='n'",digest("new"));e!=nil{t.Fatal(e)}
 if _,ok:=exactOperationCredential(ctx,db,"n","secret");ok{t.Fatal("rotated token accepted")}
 if b,e=o.poll(ctx,p,digest("new"),later+1);e!=nil||b!=nil{t.Fatal("old task executed",b,e)}
 _,ops,e=o.snapshot(ctx,later+2);if e!=nil||ops[0].State!="cancelled"{t.Fatal(ops,e)}
 if activeOpState("dispatched",now,now)!="unknown"||activeOpState("queued",now,now)!="expired"{t.Fatal("incorrect timeout")}
}
func TestAgentOperationHTTPGuards(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"ops.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s:=&Store{db:db,Nodes:map[string]Node{"n":{LastSeen:time.Now()}}};mux:=http.NewServeMux()
 registerAgentOperations(mux,s,func(w http.ResponseWriter,r *http.Request)bool{if r.Header.Get("X-Admin")!="1"{w.WriteHeader(401);return false};return true})
 send:=func(path,body,origin,token string,admin bool)int{r:=httptest.NewRequest("POST","https://monitor.test"+path,strings.NewReader(body));if admin{r.Header.Set("X-Admin","1")};r.Header.Set("Origin",origin);r.Header.Set("Authorization","Bearer "+token);w:=httptest.NewRecorder();mux.ServeHTTP(w,r);return w.Code}
 const path="/api/v1/agent-operations"
 if n:=send(path,`{"name":"n","action":"restart"}`,"","",false);n!=401{t.Fatal(n)}
 if n:=send(path,`{"name":"n","action":"restart"}`,"https://other.test","",true);n!=403{t.Fatal(n)}
 if n:=send(path,`{"name":"n","action":"shell"}`,"","",true);n!=400{t.Fatal(n)}
 if n:=send(path,`{"name":"n","action":"restart","args":"arbitrary"}`,"","",true);n!=400{t.Fatal(n)}
 if n:=send(path,`{"name":"n","action":"restart"}`,"","",true);n!=409{t.Fatal(n)}
 if n:=send("/api/v1/agent-operation/poll",`{"name":"n","instance":"`+strings.Repeat("a",64)+`","capability":"restart-v1"}`,"","shared",false);n!=401{t.Fatal(n)}
}
