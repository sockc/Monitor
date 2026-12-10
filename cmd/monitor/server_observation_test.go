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

func observeServerTest(t *testing.T,db *sql.DB,at int64,mode string){
 t.Helper();if e:=observeServerRuntime(context.Background(),db,time.Unix(at,0),mode);e!=nil{t.Fatal(e)}
}
func TestServerObservationAndNodeOverlap(t *testing.T){
 db:=bootTestDB(t);ctx:=context.Background();base:=int64(1796860800)
 observeServerTest(t,db,base,"start")
 bootCycleIngest(t,db,"node",base+5,1005,"legacy",true)
 observeServerTest(t,db,base+30,"pulse")
 observeServerTest(t,db,base+40,"stop")
 observeServerTest(t,db,base+130,"start")
 bootCycleIngest(t,db,"node",base+140,1140,"legacy",true)
 // Unrelated Agent outage while the Server continued to be observed.
 observeServerTest(t,db,base+160,"pulse")
 observeServerTest(t,db,base+190,"pulse")
 observeServerTest(t,db,base+220,"pulse")
 bootCycleIngest(t,db,"node",base+230,1230,"legacy",true)
 out,e:=queryPersistentBootStats(ctx,db,"node",time.Unix(base+231,0))
 if e!=nil||out.Current==nil||out.Current.GapCount!=2||out.Current.GapSeconds!=225||out.Current.ServerOverlapCount!=1||out.Current.ServerOverlapSeconds!=90||out.ServerObservedSince!=base||len(out.RecentGaps)!=2||out.RecentGaps[0].Cause!="unknown"||out.RecentGaps[1].Cause!="server_overlap"{t.Fatal(out,e)}
 observed,e:=queryServerObservation(ctx,db)
 if e!=nil||observed.Stopped||len(observed.Recent)!=1||observed.Recent[0]!=(ServerObservationGap{base+40,base+130,"server_stopped"}){t.Fatal(observed,e)}
}
func TestServerObservationCrashAndClock(t *testing.T){
 path:=filepath.Join(t.TempDir(),"monitor.db")
 db,e:=openDB(path);if e!=nil{t.Fatal(e)}
 defer func(){db.Close()}()
 base:=int64(1796860800);ctx:=context.Background()
 observeServerTest(t,db,base,"start")
 observeServerTest(t,db,base+30,"pulse")
 if e=db.Close();e!=nil{t.Fatal(e)}
 db,e=openDB(path);if e!=nil{t.Fatal(e)}
 observeServerTest(t,db,base+180,"start")
 observeServerTest(t,db,base+180,"start") // duplicate timestamp
 observeServerTest(t,db,base+100,"pulse") // clock moved backward
 observeServerTest(t,db,base+300,"pulse") // no checkpoint for 120 seconds
 observeServerTest(t,db,base+301,"stop")
 observeServerTest(t,db,base+301,"stop")
 observeServerTest(t,db,base+311,"start")
 out,e:=queryServerObservation(ctx,db)
 if e!=nil||out.FirstSeen!=base||out.LastSeen!=base+311||out.Stopped||len(out.Recent)!=3{t.Fatal(out,e)}
 if out.Recent[2]!=(ServerObservationGap{base+30,base+180,"server_restart_unobserved"})||out.Recent[1]!=(ServerObservationGap{base+180,base+300,"server_observation_gap"})||out.Recent[0]!=(ServerObservationGap{base+301,base+311,"server_stopped"}){t.Fatal(out.Recent)}
 tx,e:=db.Begin();if e!=nil{t.Fatal(e)};defer tx.Rollback()
 seconds,e:=serverOverlapTx(ctx,tx,base+100,base+305)
 if e!=nil||seconds!=204{t.Fatal(seconds,e)}
}
func TestServerObservationAtomicAndBounded(t *testing.T){
 db:=bootTestDB(t);ctx:=context.Background();base:=int64(1796860800)
 observeServerTest(t,db,base,"start")
 if _,e:=db.Exec("CREATE TRIGGER fail_server_gap BEFORE INSERT ON server_observation_gaps BEGIN SELECT RAISE(ABORT,'injected'); END");e!=nil{t.Fatal(e)}
 if e:=observeServerRuntime(ctx,db,time.Unix(base+120,0),"start");e==nil{t.Fatal("expected error")}
 out,e:=queryServerObservation(ctx,db);if e!=nil||out.LastSeen!=base||len(out.Recent)!=0{t.Fatal(out,e)}
 if _,e=db.Exec("DROP TRIGGER fail_server_gap");e!=nil{t.Fatal(e)}
 for i:=int64(1);i<=serverObservationLimit+2;i++{observeServerTest(t,db,base+i*120,"start")}
 var count int;var oldest int64
 if e=db.QueryRow("SELECT COUNT(*),MIN(start) FROM server_observation_gaps").Scan(&count,&oldest);e!=nil||count!=serverObservationLimit||oldest!=base+240{t.Fatal(count,oldest,e)}
}
func TestServerObservationHTTPGuards(t *testing.T){
 db:=bootTestDB(t);s:=&Store{db:db};mux:=http.NewServeMux()
 registerServerObservation(mux,s,func(w http.ResponseWriter,r *http.Request)bool{if r.Header.Get("X-Admin")!="yes"{w.WriteHeader(401);return false};return true})
 send:=func(method string,admin bool)*httptest.ResponseRecorder{r:=httptest.NewRequest(method,"https://monitor.test/api/v1/server-observation",nil);if admin{r.Header.Set("X-Admin","yes")};w:=httptest.NewRecorder();mux.ServeHTTP(w,r);return w}
 if w:=send("GET",false);w.Code!=401{t.Fatal(w.Code)}
 if w:=send("POST",true);w.Code!=405{t.Fatal(w.Code)}
 w:=send("GET",true);var out ServerObservation
 if w.Code!=200||w.Header().Get("Cache-Control")!="no-store"||json.Unmarshal(w.Body.Bytes(),&out)!=nil||out.FirstSeen!=0||len(out.Recent)!=0{t.Fatal(w.Code,w.Body.String())}
}

func TestServerStopAfterConcurrentPulse(t *testing.T){
 db:=bootTestDB(t);base:=int64(1796860800)
 observeServerTest(t,db,base,"start")
 observeServerTest(t,db,base+30,"pulse")
 observeServerTest(t,db,base+29,"stop")
 stopped,e:=queryServerObservation(context.Background(),db)
 if e!=nil||!stopped.Stopped||stopped.LastSeen!=base+30{t.Fatal(stopped,e)}
 observeServerTest(t,db,base+100,"start")
 out,e:=queryServerObservation(context.Background(),db)
 if e!=nil||len(out.Recent)!=1||out.Recent[0]!=(ServerObservationGap{base+30,base+100,"server_stopped"}){t.Fatal(out,e)}
}
