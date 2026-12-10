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

func bootTestDB(t *testing.T)*sql.DB{
 t.Helper()
 db,e:=openDB(filepath.Join(t.TempDir(),"monitor.db"))
 if e!=nil{t.Fatal(e)}
 t.Cleanup(func(){db.Close()})
 return db
}
func bootTestNode(name string,boot,seen int64)Node{
 stamp:=time.Unix(seen,0).UTC()
 return Node{Sample:Sample{Name:name,Timestamp:stamp,Uptime:uint64(seen-boot)},LastSeen:stamp}
}
func bootTestBeats(t *testing.T,db *sql.DB,name string,stamps ...int64){
 t.Helper()
 tx,e:=db.Begin();if e!=nil{t.Fatal(e)};defer tx.Rollback()
 for _,s:=range stamps{if _,e=tx.Exec("INSERT INTO heartbeat_minutes(name,ts) VALUES(?,?)",name,s);e!=nil{t.Fatal(e)}}
 if e=tx.Commit();e!=nil{t.Fatal(e)}
}
func TestBootStabilityCompletedAndOpenGaps(t *testing.T){
 db:=bootTestDB(t);ctx:=context.Background()
 base:=time.Date(2026,12,10,0,0,0,0,time.UTC).Unix()
 n:=bootTestNode("node",base+15,base+8*60+10)
 bootTestBeats(t,db,n.Name,base-60,base,base+60,base+120,base+300,base+480)
 bootTestBeats(t,db,"other",base+180,base+240,base+360,base+420)
 for _,v:=range []struct{kind string;start int64}{{"network",base},{"network",base+180},{"network",base+300},{"offline",base+180},{"network",base+9*60}}{
  if _,e:=db.Exec("INSERT INTO alert_events(node,kind,start,end) VALUES(?,?,?,?)",n.Name,v.kind,v.start,v.start+10);e!=nil{t.Fatal(e)}
 }
 out,e:=queryBootStability(ctx,db,n,time.Unix(base+12*60+5,0))
 if e!=nil{t.Fatal(e)}
 if !out.Available||!out.BootEstimated||out.BootTime!=base+15||out.CoverageStart!=base+60||out.CoverageEnd!=base+540{t.Fatal(out)}
 if out.ExpectedMinutes!=8||out.ObservedMinutes!=4||out.GapCount!=2||out.MissingMinutes!=4||out.LongestGapMinutes!=2||out.HeartbeatPercent==nil||*out.HeartbeatPercent!=50{t.Fatal(out)}
 if len(out.RecentGaps)!=2||out.RecentGaps[0].Start!=base+360||out.RecentGaps[0].End!=base+480||out.RecentGaps[0].Cause!="unknown"{t.Fatal(out.RecentGaps)}
 if out.UnconfirmedSince!=base+490||out.UnconfirmedSeconds!=235||out.RecordedNetworkAlerts==nil||*out.RecordedNetworkAlerts!=2{t.Fatal(out)}
 if _,e=db.Exec("INSERT INTO alert_events(node,kind,start,end) VALUES('other','network',?,?)",base+180,base+190);e!=nil{t.Fatal(e)}
 again,e:=queryBootStability(ctx,db,n,time.Unix(base+12*60+5,0))
 if e!=nil||again.GapCount!=out.GapCount||*again.RecordedNetworkAlerts!=2{t.Fatal(again,e)}
}
func TestBootStabilityCurrentMinuteRecovery(t *testing.T){
 db:=bootTestDB(t);base:=time.Date(2026,12,10,0,0,0,0,time.UTC).Unix()
 n:=bootTestNode("node",base,base+4*60+10)
 bootTestBeats(t,db,n.Name,base,base+60,base+240)
 out,e:=queryBootStability(context.Background(),db,n,time.Unix(base+250,0))
 if e!=nil||!out.Available||out.CoverageEnd!=base+240||out.ExpectedMinutes!=4||out.ObservedMinutes!=2||out.GapCount!=1||out.MissingMinutes!=2||out.UnconfirmedSince!=0||out.HeartbeatPercent==nil||*out.HeartbeatPercent!=50{t.Fatal(out,e)}
}
func TestBootStabilityUnknownAndRetention(t *testing.T){
 db:=bootTestDB(t);ctx:=context.Background();base:=time.Date(2026,12,10,0,0,0,0,time.UTC).Unix()
 now:=time.Unix(base+10,0)
 for _,n:=range []Node{{Sample:Sample{Name:"node"}},bootTestNode("node",base-3600,base+5),bootTestNode("node",base-3600,base+30)}{
  out,e:=queryBootStability(ctx,db,n,now);if e!=nil||out.Available||out.HeartbeatPercent!=nil||out.RecordedNetworkAlerts!=nil{t.Fatal(out,e)}
 }
 n:=bootTestNode("node",base-40*86400,base+5)
 cutoff:=base-31*86400
 bootTestBeats(t,db,n.Name,cutoff-60,cutoff+60,cutoff+120,cutoff+180)
 out,e:=queryBootStability(ctx,db,n,now)
 if e!=nil||!out.Available||!out.HistoryLimited||!out.LeadingUnknown||out.CoverageStart!=cutoff+60||out.CoverageEnd!=cutoff+240||out.GapCount!=0||out.ExpectedMinutes!=3||out.HeartbeatPercent==nil||*out.HeartbeatPercent!=100{t.Fatal(out,e)}
 // Recent reboot excludes earlier-boot rows, even within retained history.
 newBoot:=bootTestNode("node",base-20,base+5)
 out,e=queryBootStability(ctx,db,newBoot,now)
 if e!=nil||out.Available||out.GapCount!=0{t.Fatal(out,e)}
 bootTestBeats(t,db,"fresh",base)
 out,e=queryBootStability(ctx,db,bootTestNode("fresh",base-120,base+5),now)
 if e!=nil||out.Available||out.HeartbeatPercent!=nil||out.RecordedNetworkAlerts!=nil{t.Fatal(out,e)}
}
func TestBootStabilityBoundedRecentGaps(t *testing.T){
 db:=bootTestDB(t);base:=time.Date(2026,12,10,0,0,0,0,time.UTC).Unix()
 stamps:=[]int64{}
 for i:=int64(0);i<=25;i++{stamps=append(stamps,base+120*i)}
 bootTestBeats(t,db,"node",stamps...)
 out,e:=queryBootStability(context.Background(),db,bootTestNode("node",base,base+3001),time.Unix(base+3060,0))
 if e!=nil||out.GapCount!=25||out.MissingMinutes!=25||out.LongestGapMinutes!=1||len(out.RecentGaps)!=20||out.RecentGaps[0].End!=base+3000||out.RecentGaps[19].End!=base+720{t.Fatal(out,e)}
}
func TestBootStabilityHTTPGuards(t *testing.T){
 db:=bootTestDB(t)
 s:=&Store{db:db,Nodes:map[string]Node{"node":{Sample:Sample{Name:"node"}}}}
 mux:=http.NewServeMux()
 registerBootStability(mux,s,func(w http.ResponseWriter,r *http.Request)bool{if r.Header.Get("X-Test-Admin")!="yes"{w.WriteHeader(401);return false};return true})
 send:=func(method,name string,admin bool)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,"https://monitor.test/api/v1/boot-stability?name="+name,nil)
  if admin{r.Header.Set("X-Test-Admin","yes")};w:=httptest.NewRecorder();mux.ServeHTTP(w,r);return w
 }
 for _,v:=range []struct{method,name string;admin bool;status int}{{"GET","node",false,401},{"POST","node",true,405},{"GET","",true,400},{"GET","absent",true,404}}{
  if w:=send(v.method,v.name,v.admin);w.Code!=v.status{t.Fatal(v,w.Code)}
 }
 w:=send("GET","node",true);var out BootStability
 if w.Code!=200||w.Header().Get("Cache-Control")!="no-store"||json.Unmarshal(w.Body.Bytes(),&out)!=nil||out.Available||out.Scope!="retained_heartbeat_minutes"{t.Fatal(w.Code,w.Body.String())}
}
