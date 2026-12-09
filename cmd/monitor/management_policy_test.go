package main
import("testing";"context";"path/filepath";"time";"net/http";"net/http/httptest";"strings";"encoding/json")
func TestManagementPolicyIsolation(t *testing.T){
 ctx:=context.Background();path:=filepath.Join(t.TempDir(),"monitor.db");db,e:=openDB(path);if e!=nil{t.Fatal(e)};defer db.Close()
 now:=time.Now();p:=ManagementPolicy{Name:"test-node",Override:true,OfflineSeconds:45,CPUThreshold:80,MemoryThreshold:70,DiskThreshold:85,DurationSeconds:60,MaintenanceUntil:now.Add(time.Hour).Unix()}
 if !validManagementPolicy(p,now){t.Fatal("valid policy rejected")};g:=defaultAlertSettings();g.Webhook="https://example.com/hook"
 if x:=p.effective(g);x.CPUThreshold!=80||x.Webhook!=g.Webhook{t.Fatal(x)}
 if x:=(ManagementPolicy{}).effective(g);x!=g{t.Fatal("inheritance changed")}
 for _,k:=range []string{"offline","cpu","memory","disk","network"}{if !p.paused(k,now)||p.paused(k,now.Add(2*time.Hour)){t.Fatal(k)}}
 for _,k:=range []string{"quota_80","expiry_7"}{if p.paused(k,now){t.Fatal(k)}}
 if e=saveManagementPolicy(ctx,db,p,now);e!=nil{t.Fatal(e)}
 policies,e:=readManagementPolicies(ctx,db);if e!=nil||policies[p.Name]!=p{t.Fatal(policies,e)}
 if _,e=db.Exec("CREATE TRIGGER fail_audit BEFORE INSERT ON management_audit BEGIN SELECT RAISE(ABORT,'injected'); END");e!=nil{t.Fatal(e)}
 modified:=p;modified.CPUThreshold=30;if e=saveManagementPolicy(ctx,db,modified,now);e==nil{t.Fatal("audit failure not propagated")}
 policies,e=readManagementPolicies(ctx,db);if e!=nil||policies[p.Name]!=p{t.Fatal("transaction failed",policies,e)}
 if _,e=db.Exec("DROP TRIGGER fail_audit");e!=nil{t.Fatal(e)}
 if e=saveManagementPolicy(ctx,db,ManagementPolicy{Name:p.Name},now);e!=nil{t.Fatal(e)}
 policies,e=readManagementPolicies(ctx,db);if e!=nil||len(policies)!=0{t.Fatal(policies,e)}
 audit,e:=readManagementAudit(ctx,db);if e!=nil||len(audit)!=2{t.Fatal(audit,e)}
}
func TestManagementPolicyHTTPGuards(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"monitor.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s:=&Store{db:db,Nodes:map[string]Node{"node":{}}};mux:=http.NewServeMux()
 registerManagementPolicy(mux,s,func(w http.ResponseWriter,r *http.Request)bool{if r.Header.Get("X-Test-Admin")!="yes"{w.WriteHeader(401);return false};return true})
 send:=func(method,body,origin string,admin bool)int{r:=httptest.NewRequest(method,"https://monitor.test/api/v1/management-policy",strings.NewReader(body));r.Header.Set("Origin",origin);if admin{r.Header.Set("X-Test-Admin","yes")};w:=httptest.NewRecorder();mux.ServeHTTP(w,r);return w.Code}
 if n:=send("GET","","",false);n!=401{t.Fatal(n)}
 if n:=send("POST",`{"name":"node"}`,"https://other.test",true);n!=403{t.Fatal(n)}
 if n:=send("POST",`{"name":"absent"}`,"",true);n!=404{t.Fatal(n)}
 if n:=send("POST",`{"name":"node","override":true,"cpu_threshold":0}`,"",true);n!=400{t.Fatal(n)}
 if n:=send("POST",`{"name":"node","shell":"not allowed"}`,"",true);n!=400{t.Fatal(n)}
 raw,_:=json.Marshal(ManagementPolicy{Name:"node",MaintenanceUntil:time.Now().Add(time.Hour).Unix()})
 if n:=send("POST",string(raw),"https://monitor.test",true);n!=204{t.Fatal(n)}
 if n:=send("GET","","",true);n!=200{t.Fatal(n)}
}
