package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "path/filepath"
 "testing"
 "time"
)

func bootCycleIngest(t *testing.T,db *sql.DB,name string,ts int64,uptime uint64,token string,want bool){
 t.Helper()
 a,w,e:=ingestSample(context.Background(),db,Sample{Name:name,Timestamp:time.Unix(ts,0),Uptime:uptime},token,"legacy")
 if e!=nil||w!=want||a!=(token=="legacy"){t.Fatalf("ingest %v %v %v",a,w,e)}
}
func TestPersistentBootCycleRestartRetentionAndReboot(t *testing.T){
 path:=filepath.Join(t.TempDir(),"monitor.db")
 db,e:=openDB(path);if e!=nil{t.Fatal(e)}
 defer func(){db.Close()}()
 ctx:=context.Background();base:=time.Date(2026,12,10,0,0,0,0,time.UTC).Unix()
 bootCycleIngest(t,db,"node",base,1000,"legacy",true)
 bootCycleIngest(t,db,"node",base+5,1005,"legacy",true)
 bootCycleIngest(t,db,"node",base+64,1064,"legacy",true) // 59s not counted
 bootCycleIngest(t,db,"node",base+124,1124,"legacy",true) // 60s exactly
 bootCycleIngest(t,db,"node",base+124,1124,"legacy",false)
 bootCycleIngest(t,db,"node",base+100,1100,"legacy",false)
 bootCycleIngest(t,db,"node",base+300,1300,"bad",false)
 bootCycleIngest(t,db,"other",base+300,1300,"legacy",true)
 out,e:=queryPersistentBootStats(ctx,db,"node",time.Unix(base+200,0))
 if e!=nil||out.Current==nil||out.Current.GapCount!=1||out.Current.GapSeconds!=60||out.Current.LongestGap!=60||out.UnconfirmedSeconds!=76||out.Current.FirstSeen!=base||out.Current.BootEstimate!=base-1000||len(out.RecentGaps)!=1{t.Fatal(out,e)}
 // Simulate history expiration and a server process restart without any
 // in-memory state. The current cycle's totals and boundary survive.
 if _,e=db.Exec("DELETE FROM heartbeat_minutes");e!=nil{t.Fatal(e)}
 if e=db.Close();e!=nil{t.Fatal(e)}
 db,e=openDB(path);if e!=nil{t.Fatal(e)}
 bootCycleIngest(t,db,"node",base+300,1300,"legacy",true)
 out,e=queryPersistentBootStats(ctx,db,"node",time.Unix(base+301,0))
 if e!=nil||out.Current.GapCount!=2||out.Current.GapSeconds!=236||out.Current.LongestGap!=176||out.UnconfirmedSince!=0||out.RecentGaps[0].Cause!="unknown"{t.Fatal(out,e)}
 // Real reboot: do not count the cross-boot gap.
 bootCycleIngest(t,db,"node",base+600,20,"legacy",true)
 out,e=queryPersistentBootStats(ctx,db,"node",time.Unix(base+605,0))
 if e!=nil||out.Current.ID!=base+600||out.Current.GapCount!=0||len(out.Previous)!=1||out.Previous[0].GapCount!=2||out.Previous[0].CloseReason!="uptime_reset"||out.Previous[0].EndedAt!=base+300{t.Fatal(out,e)}
 // Uptime increases, but does not agree with elapsed time: uncertain boundary.
 bootCycleIngest(t,db,"node",base+1000,100,"legacy",true)
 out,e=queryPersistentBootStats(ctx,db,"node",time.Unix(base+1001,0))
 if e!=nil||out.Current.GapCount!=0||len(out.Previous)!=2||out.Previous[0].CloseReason!="continuity_uncertain"{t.Fatal(out,e)}
 bootCycleIngest(t,db,"node",base+1005,0,"legacy",true)
 out,e=queryPersistentBootStats(ctx,db,"node",time.Unix(base+1006,0))
 if e!=nil||out.Current!=nil||out.Previous[0].CloseReason!="uptime_unavailable"{t.Fatal(out,e)}
 bootCycleIngest(t,db,"node",base+1100,200,"legacy",true)
 out,e=queryPersistentBootStats(ctx,db,"node",time.Unix(base+1101,0))
 if e!=nil||out.Current.GapCount!=0||out.Current.FirstSeen!=base+1100{t.Fatal(out,e)}
}

func TestPersistentBootCycleAtomicFailure(t *testing.T){
 db:=bootTestDB(t);ctx:=context.Background();base:=int64(1796860800)
 bootCycleIngest(t,db,"node",base,1000,"legacy",true)
 if _,e:=db.Exec("CREATE TRIGGER fail_boot_gap BEFORE INSERT ON boot_gaps BEGIN SELECT RAISE(ABORT,'injected gap failure'); END");e!=nil{t.Fatal(e)}
 a,w,e:=ingestSample(ctx,db,Sample{Name:"node",Timestamp:time.Unix(base+90,0),Uptime:1090},"legacy","legacy")
 if !a||w||e==nil{t.Fatal(a,w,e)}
 var seen,beats int64
 if e=db.QueryRow("SELECT ts FROM traffic_baseline WHERE name='node'").Scan(&seen);e!=nil||seen!=base{t.Fatal(seen,e)}
 if e=db.QueryRow("SELECT COUNT(*) FROM heartbeat_minutes WHERE name='node'").Scan(&beats);e!=nil||beats!=1{t.Fatal(beats,e)}
 out,e:=queryPersistentBootStats(ctx,db,"node",time.Unix(base+90,0))
 if e!=nil||out.Current.GapCount!=0||out.Current.LastSeen!=base{t.Fatal(out,e)}
 if _,e=db.Exec("DROP TRIGGER fail_boot_gap");e!=nil{t.Fatal(e)}
 bootCycleIngest(t,db,"node",base+90,1090,"legacy",true)
 out,e=queryPersistentBootStats(ctx,db,"node",time.Unix(base+91,0))
 if e!=nil||out.Current.GapCount!=1||out.Current.GapSeconds!=90{t.Fatal(out,e)}
}

func TestPersistentBootCycleBoundedDetailsAndIdentity(t *testing.T){
 db:=bootTestDB(t);ctx:=context.Background();base:=int64(1796860800)
 for i:=int64(0);i<=105;i++{bootCycleIngest(t,db,"node",base+i*60,uint64(1000+i*60),"legacy",true)}
 out,e:=queryPersistentBootStats(ctx,db,"node",time.Unix(base+6301,0))
 if e!=nil||out.Current.GapCount!=105||out.Current.GapSeconds!=6300||len(out.RecentGaps)!=20{t.Fatal(out,e)}
 var count int
 if e=db.QueryRow("SELECT COUNT(*) FROM boot_gaps WHERE name='node'").Scan(&count);e!=nil||count!=100{t.Fatal(count,e)}
 for i:=int64(1);i<=17;i++{bootCycleIngest(t,db,"node",base+6300+i*300,10,"legacy",true)}
 out,e=queryPersistentBootStats(ctx,db,"node",time.Unix(base+11401,0))
 if e!=nil||out.Current==nil||len(out.Previous)!=15||out.Current.GapCount!=0{t.Fatal(out,e)}
 if e=db.QueryRow("SELECT COUNT(*) FROM boot_gaps WHERE name='node'").Scan(&count);e!=nil||count!=0{t.Fatal(count,e)}
 if _,e=rotateNodeCredential(ctx,db,"node");e!=nil{t.Fatal(e)}
 out,e=queryPersistentBootStats(ctx,db,"node",time.Unix(base+11401,0))
 if e!=nil||out.Current!=nil||out.Previous[0].CloseReason!="credential_rebound"{t.Fatal(out,e)}
 if e=renameNode(ctx,db,"node","new");e!=nil{t.Fatal(e)}
 if _,e=queryPersistentBootStats(ctx,db,"node",time.Now());e!=sql.ErrNoRows{t.Fatal(e)}
 if e=db.QueryRow("SELECT COUNT(*) FROM boot_cycles WHERE name='new'").Scan(&count);e!=nil||count!=16{t.Fatal(count,e)}
 if e=removeNode(ctx,db,"new");e!=nil{t.Fatal(e)}
 if e=db.QueryRow("SELECT COUNT(*) FROM boot_cycles WHERE name='new'").Scan(&count);e!=nil||count!=0{t.Fatal(count,e)}
 if e=db.QueryRow("SELECT COUNT(*) FROM boot_gaps WHERE name='new'").Scan(&count);e!=nil||count!=0{t.Fatal(count,e)}
}

func TestPersistentBootCyclesHTTPGuards(t *testing.T){
 db:=bootTestDB(t);s:=&Store{db:db,Nodes:map[string]Node{"node":{Sample:Sample{Name:"node"}}}}
 mux:=http.NewServeMux()
 registerBootCycles(mux,s,func(w http.ResponseWriter,r *http.Request)bool{if r.Header.Get("X-Test-Admin")!="yes"{w.WriteHeader(401);return false};return true})
 send:=func(method,name string,admin bool)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,"https://monitor.test/api/v1/boot-cycles?name="+name,nil)
  if admin{r.Header.Set("X-Test-Admin","yes")};w:=httptest.NewRecorder();mux.ServeHTTP(w,r);return w
 }
 for _,v:=range []struct{method,name string;admin bool;status int}{{"GET","node",false,401},{"POST","node",true,405},{"GET","",true,400},{"GET","absent",true,404}}{if w:=send(v.method,v.name,v.admin);w.Code!=v.status{t.Fatal(v,w.Code)}}
 w:=send("GET","node",true);var out PersistentBootStats
 if w.Code!=200||w.Header().Get("Cache-Control")!="no-store"||json.Unmarshal(w.Body.Bytes(),&out)!=nil||out.Current!=nil||out.ThresholdSeconds!=60{t.Fatal(w.Code,w.Body.String())}
 if e:=revokeNode(context.Background(),db,"node");e!=nil{t.Fatal(e)}
 if w=send("GET","node",true);w.Code!=404{t.Fatal(w.Code)}
}
