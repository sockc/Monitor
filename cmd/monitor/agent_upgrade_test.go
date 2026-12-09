package main
import("context";"path/filepath";"strings";"testing";"time";"net/http";"net/http/httptest")
func TestUpgradePlatform(t *testing.T){
 for _,name:=range []string{"Linux","Debian GNU/Linux 12 (bookworm)","Ubuntu 24.04 LTS","Rocky Linux 9.5","AlmaLinux 9.5"}{if !upgradePlatform(Node{Sample:Sample{OS:name,Arch:"amd64"}}){t.Fatal(name)}}
 for _,name:=range []string{"OpenWrt 24.10","Windows Server 2025","Darwin","Unknown"}{if upgradePlatform(Node{Sample:Sample{OS:name,Arch:"arm64"}}){t.Fatal(name)}}
 if upgradePlatform(Node{Sample:Sample{OS:"Debian GNU/Linux 12",Arch:"386"}}){t.Fatal("unsupported arch")}
}
func TestUpgradeVersionComparison(t *testing.T){
 for _,p:=range []struct{a,b string;want int}{{"v0.9.9","v0.9.21.1",-1},{"v0.9.21.1","v0.9.22",-1},{"v0.9.22","v0.9.22.0",0},{"v1.0.0","v0.9.22",1}}{if v,ok:=compareReleaseVersion(p.a,p.b);!ok||v!=p.want{t.Fatal(p,v,ok)}}
 for _,bad:=range []string{"","v0.9","v0.9.22-rc","v0.09.22","v0.9.22/../../evil","v0.9.+22","v0.9.22.0.1"}{if _,ok:=parseReleaseVersion(bad);ok{t.Fatal(bad)}}
 t.Setenv("MONITOR_REMOTE_UPGRADE_ENABLED","0");t.Setenv("MONITOR_REMOTE_UPGRADE_TARGET",monitorVersion);if configuredUpgradeTarget()!=""{t.Fatal("closed gate")}
 t.Setenv("MONITOR_REMOTE_UPGRADE_ENABLED","1");if configuredUpgradeTarget()!=monitorVersion{t.Fatal("exact gate")}
 t.Setenv("MONITOR_REMOTE_UPGRADE_TARGET","v999.0.0");if configuredUpgradeTarget()!=""{t.Fatal("wrong target")}
}
func TestUpgradeAtomicBatchAndReceipts(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"ops.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 ctx:=context.Background();now:=time.Now().Unix();s:=&Store{db:db,Nodes:map[string]Node{}}
 u:=&upgradeService{s:s,target:monitorVersion,caps:map[string]upgradeCap{}}
 worker:=strings.Repeat("a",64)
 for _,name:=range []string{"a","b","c","d"}{hash:=digest("token-"+name);if _,e=db.Exec("INSERT INTO agent_tokens(name,hash) VALUES(?,?)",name,hash);e!=nil{t.Fatal(e)}
 s.Nodes[name]=Node{Sample:Sample{Name:name,OS:"Debian GNU/Linux 12 (bookworm)",Arch:"amd64",AgentVersion:"v0.1.0"},LastSeen:time.Unix(now,0)}
 if a,e:=u.poll(ctx,upgradePoll{name,monitorVersion,worker},hash,now);e!=nil||a!=nil{t.Fatal(a,e)}}
 if _,e=u.create(ctx,[]string{"a","a"},now);e==nil{t.Fatal("duplicate names")}
 if _,e=u.create(ctx,[]string{"a","missing"},now);e==nil{t.Fatal("partial batch")}
 var count int;if e=db.QueryRow("SELECT COUNT(*) FROM agent_upgrade_job").Scan(&count);e!=nil||count!=0{t.Fatal(count,e)}
 if _,e=db.Exec("CREATE TRIGGER fail_batch BEFORE INSERT ON agent_upgrade_job WHEN NEW.node='b' BEGIN SELECT RAISE(ABORT,'injected'); END");e!=nil{t.Fatal(e)}
 if _,e=u.create(ctx,[]string{"a","b"},now);e==nil{t.Fatal("injected failure not propagated")}
 if e=db.QueryRow("SELECT COUNT(*) FROM agent_upgrade_job").Scan(&count);e!=nil||count!=0{t.Fatal("atomicity",count,e)}
 if _,e=db.Exec("DROP TRIGGER fail_batch");e!=nil{t.Fatal(e)}
 jobs,e:=u.create(ctx,[]string{"a","b","c"},now);if e!=nil||len(jobs)!=3{t.Fatal(jobs,e)}
 if _,e=u.create(ctx,[]string{"d"},now);e==nil{t.Fatal("global limit bypass")}
 o:=&agentOps{s:s,caps:map[string]agentCapability{"a":{worker,digest("token-a"),now}}};if _,e=o.create(ctx,"a",now);e==nil{t.Fatal("overlapping restart")}
 poll:=upgradePoll{"a",monitorVersion,worker};hash:=digest("token-a")
 a,e:=u.poll(ctx,poll,hash,now+1);if e!=nil||a==nil||a.State!="dispatched"{t.Fatal(a,e)}
 if a,e:=u.poll(ctx,poll,hash,now+2);e!=nil||a!=nil{t.Fatal("redelivery",a,e)}
 receipt:=upgradeReceipt{"a",jobs[0].ID,worker,"succeeded"}
 if e=u.receipt(ctx,receipt,hash,now+3);e==nil{t.Fatal("false success without fresh telemetry")}
 if e=u.verify(ctx,receipt,hash,now+3);e==nil{t.Fatal("verification without telemetry")}
 n:=s.Nodes["a"];n.AgentVersion=monitorVersion;n.LastSeen=time.Unix(now+3,0);s.Nodes["a"]=n
 wrong:=receipt;wrong.Worker=strings.Repeat("b",64);if e=u.receipt(ctx,wrong,hash,now+4);e==nil{t.Fatal("wrong worker")}
 if e=u.verify(ctx,wrong,hash,now+4);e==nil{t.Fatal("wrong verifier")}
 if e=u.verify(ctx,receipt,hash,now+4);e!=nil{t.Fatal(e)}
 var state string;if e=db.QueryRow("SELECT state FROM agent_upgrade_job WHERE id=?",receipt.ID).Scan(&state);e!=nil||state!="dispatched"{t.Fatal("verification mutated task",state,e)}
 if e=u.receipt(ctx,receipt,hash,now+4);e!=nil{t.Fatal(e)}
 if e=u.receipt(ctx,receipt,hash,now+5);e!=nil{t.Fatal("duplicate receipt",e)}
 if a,e:=u.poll(ctx,upgradePoll{"b",monitorVersion,worker},digest("new"),now+6);e!=nil||a!=nil{t.Fatal("rotated credential must cancel",a,e)}
 if a,e:=u.poll(ctx,upgradePoll{"c",monitorVersion,worker},digest("token-c"),now+7);e!=nil||a==nil{t.Fatal(a,e)}
 if e=u.receipt(ctx,upgradeReceipt{"c",jobs[2].ID,worker,"rolled_back"},digest("token-c"),now+8);e!=nil{t.Fatal(e)}
 _,rows,e:=u.inventory(ctx,now+9);if e!=nil||len(rows)!=3{t.Fatal(rows,e)};states:=map[string]string{};for _,j:=range rows{states[j.Node]=j.State};if states["a"]!="succeeded"||states["b"]!="cancelled"||states["c"]!="rolled_back"{t.Fatal(states)}
}
func TestUpgradeHTTPClosedAndUnauthorized(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"ops.db"));if e!=nil{t.Fatal(e)};defer db.Close();t.Setenv("MONITOR_REMOTE_UPGRADE_ENABLED","0")
 s:=&Store{db:db,Nodes:map[string]Node{}};mux:=http.NewServeMux();registerAgentUpgrades(mux,s,func(w http.ResponseWriter,r *http.Request)bool{if r.Header.Get("X-Test")!="admin"{w.WriteHeader(401);return false};return true})
 send:=func(method,body,origin string,admin bool)int{r:=httptest.NewRequest(method,"https://monitor.test/api/v1/agent-upgrades",strings.NewReader(body));if admin{r.Header.Set("X-Test","admin")};r.Header.Set("Origin",origin);w:=httptest.NewRecorder();mux.ServeHTTP(w,r);return w.Code}
 if n:=send("GET","","",false);n!=401{t.Fatal(n)}
 if n:=send("GET","","",true);n!=200{t.Fatal(n)}
 if n:=send("POST",`{"names":["a"]}`,"https://other.test",true);n!=403{t.Fatal(n)}
 if n:=send("POST",`{"names":["a"]}`,"",true);n!=409{t.Fatal(n)}
 if n:=send("POST",`{"names":["a"],"url":"https://evil.test"}`,"",true);n!=400{t.Fatal(n)}
}
