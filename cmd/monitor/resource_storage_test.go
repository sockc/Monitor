package main
import("context";"testing";"time";"path/filepath";"os";"fmt";"strings";"runtime";"strconv")

func TestResourceStorageModesAndCrashRecovery(t *testing.T){
 path:=filepath.Join(t.TempDir(),"monitor.db");db,e:=openDB(path);if e!=nil{t.Fatal(e)};defer func(){db.Close()}()
 ctx:=context.Background();p,e:=readStoragePolicies(ctx,db);if e!=nil{t.Fatal(e)};if p.Global.Mode!="light"||p.Global.Days!=30{t.Fatal("default")}
 b:=newResourceBuffer(p,path);b.diskProbe=func(string)(uint64,uint64,bool){return 20<<30,40<<30,true}
 now:=time.Now().UTC().Truncate(5*time.Minute).Add(-10*time.Minute)
 for i:=0;i<60;i++{s:=Sample{Name:"node",Hostname:strings.Repeat("x",1000),Timestamp:now.Add(time.Duration(i)*5*time.Second),Uptime:uint64(i)*5,RxBytes:uint64(i)*100,TxBytes:uint64(i)*20,CPU:float64(i%60)}
  if a,w,e:=b.ingest(ctx,db,s,"legacy","legacy");e!=nil||!a||!w{t.Fatalf("ingest %v %v %v",a,w,e)}
 }
 var n int64;if e=db.QueryRow("SELECT COUNT(*) FROM samples").Scan(&n);e!=nil||n!=0{t.Fatalf("unexpected raw history %d %v",n,e)}
 if e=db.QueryRow("SELECT COUNT(*) FROM resource_history").Scan(&n);e!=nil||n!=0{t.Fatalf("premature flush %d %v",n,e)}
 if e=b.flush(ctx,db,now.Add(5*time.Minute),false);e!=nil{t.Fatal(e)}
 var min,max,sum float64
 if e=db.QueryRow("SELECT n,cpu_min,cpu_max,cpu_sum FROM resource_history").Scan(&n,&min,&max,&sum);e!=nil||n!=60||min!=0||max!=59||sum!=1770{t.Fatalf("aggregate %d %v %v %v %v",n,min,max,sum,e)}
 if e=db.QueryRow("SELECT SUM(rx) FROM traffic_daily").Scan(&n);e!=nil||n!=5900{t.Fatalf("traffic %d %v",n,e)}
 // Simulate process loss without flushing another bucket; committed baseline must survive.
 s:=Sample{Name:"node",Timestamp:now.Add(5*time.Minute),Uptime:300,RxBytes:6000,TxBytes:1200}
 if _,w,e:=b.ingest(ctx,db,s,"legacy","legacy");e!=nil||!w{t.Fatalf("precrash %v %v",w,e)}
 if e=db.Close();e!=nil{t.Fatal(e)};db,e=openDB(path);if e!=nil{t.Fatal(e)}
 b=newResourceBuffer(p,path);b.diskProbe=func(string)(uint64,uint64,bool){return 20<<30,40<<30,true}
 if _,w,e:=b.ingest(ctx,db,s,"legacy","legacy");e!=nil||w{t.Fatalf("duplicate after reopen %v %v",w,e)}
 s.Timestamp=s.Timestamp.Add(5*time.Second);s.Uptime+=5;s.RxBytes+=100;s.TxBytes+=20
 if _,w,e:=b.ingest(ctx,db,s,"legacy","legacy");e!=nil||!w{t.Fatalf("after reopen %v %v",w,e)}
 if e=db.QueryRow("SELECT SUM(rx) FROM traffic_daily").Scan(&n);e!=nil||n!=6100{t.Fatalf("reopen traffic %d %v",n,e)}
 if e=b.update(ctx,db,storagePolicyUpdate{Name:"node",Mode:"minimal",Days:30});e!=nil{t.Fatal(e)}
 s.Timestamp=s.Timestamp.Add(5*time.Second);s.Uptime+=5;s.RxBytes+=100
 if _,w,e:=b.ingest(ctx,db,s,"legacy","legacy");e!=nil||!w{t.Fatalf("minimal %v %v",w,e)}
 if len(b.pending)!=0{t.Fatal("minimal stored pending")}
 if e=db.QueryRow("SELECT SUM(n) FROM resource_history").Scan(&n);e!=nil||n!=61{t.Fatalf("policy change destroyed history %d %v",n,e)}
 if e=db.QueryRow("SELECT COUNT(*) FROM heartbeat_minutes").Scan(&n);e!=nil||n!=6{t.Fatalf("heartbeat %d %v",n,e)}
 if e=b.update(ctx,db,storagePolicyUpdate{Name:"node",Mode:"full",Days:365});e!=nil{t.Fatal(e)}
 s.Timestamp=s.Timestamp.Add(5*time.Second);s.Uptime+=5;s.RxBytes+=100
 if _,w,e:=b.ingest(ctx,db,s,"legacy","legacy");e!=nil||!w{t.Fatalf("full %v %v",w,e)}
 if e=db.QueryRow("SELECT COUNT(*) FROM resource_history WHERE span=5").Scan(&n);e!=nil||n!=1{t.Fatalf("full raw %d %v",n,e)}
 if e=removeNode(ctx,db,"node");e!=nil{t.Fatal(e)}
 for _,table:=range []string{"resource_history","heartbeat_minutes","traffic_baseline","node_storage_policy"}{if e=db.QueryRow("SELECT COUNT(*) FROM "+table).Scan(&n);e!=nil||n!=0{t.Fatalf("delete %s %d %v",table,n,e)}}
}
func TestResourceBudgetAndFailureIsolation(t *testing.T){
 ctx:=context.Background();path:=filepath.Join(t.TempDir(),"monitor.db");db,e:=openDB(path);if e!=nil{t.Fatal(e)};defer db.Close()
 p,e:=readStoragePolicies(ctx,db);if e!=nil{t.Fatal(e)};p.Global.DBLimitMB=32
 b:=newResourceBuffer(p,path);low:=true;b.diskProbe=func(string)(uint64,uint64,bool){if low{return 100<<20,40<<30,true};return 20<<30,40<<30,true}
 now:=time.Now().UTC().Truncate(time.Minute)
 s:=Sample{Name:"node",Timestamp:now,Uptime:100,RxBytes:100}
 if _,w,e:=b.ingest(ctx,db,s,"legacy","legacy");e!=nil||!w||!b.paused||b.reason!="disk_low"{t.Fatalf("disk pause %v %v %s",w,e,b.reason)}
 low=false;b.checked=time.Time{};s.Timestamp=s.Timestamp.Add(5*time.Second);s.Uptime+=5;s.RxBytes+=100
 if _,w,e:=b.ingest(ctx,db,s,"legacy","legacy");e!=nil||!w||b.paused{t.Fatalf("resume %v %v %s",w,e,b.reason)}
 if _,e=db.Exec("CREATE TABLE padding(p BLOB);INSERT INTO padding VALUES(zeroblob(34*1024*1024))");e!=nil{t.Fatal(e)}
 b.checked=time.Time{};s.Timestamp=s.Timestamp.Add(5*time.Second);s.Uptime+=5;s.RxBytes+=100
 if _,w,e:=b.ingest(ctx,db,s,"legacy","legacy");e!=nil||!w||!b.paused||b.reason!="database_budget"{t.Fatalf("budget %v %v %s",w,e,b.reason)}
 var n int64;if e=db.QueryRow("SELECT SUM(rx) FROM traffic_daily").Scan(&n);e!=nil||n!=200{t.Fatalf("traffic lost %d %v",n,e)}
 // Resource history failure never rolls back an essential traffic commit.
 b.policies.Global.DBLimitMB=1024;b.policies.Global.Mode="full";b.checked=time.Time{}
 if _,e=db.Exec("CREATE TRIGGER reject_resource BEFORE INSERT ON resource_history BEGIN SELECT RAISE(ABORT,'injected'); END");e!=nil{t.Fatal(e)}
 s.Timestamp=s.Timestamp.Add(5*time.Second);s.Uptime+=5;s.RxBytes+=100
 if _,w,e:=b.ingest(ctx,db,s,"legacy","legacy");e!=nil||!w{t.Fatalf("optional failure affected ingest %v %v",w,e)}
 if e=db.QueryRow("SELECT SUM(rx) FROM traffic_daily").Scan(&n);e!=nil||n!=300{t.Fatalf("traffic after failure %d %v",n,e)}
 if _,e=db.Exec("DROP TRIGGER reject_resource");e!=nil{t.Fatal(e)}
 if e=b.flush(ctx,db,s.Timestamp,true);e!=nil{t.Fatal(e)}
 if e=db.QueryRow("SELECT SUM(n) FROM resource_history").Scan(&n);e!=nil||n!=1{t.Fatalf("retry %d %v",n,e)}
}
func TestNewResourceTiersAndPreserveLegacy(t *testing.T){
 ctx:=context.Background();path:=filepath.Join(t.TempDir(),"monitor.db");db,e:=openDB(path);if e!=nil{t.Fatal(e)};defer db.Close()
 now:=time.Now().UTC().Truncate(time.Hour)
 old:=Sample{Name:"old",Timestamp:now.Add(-60*24*time.Hour),CPU:42,Hostname:"legacy"}
 if e=recordSample(db,old);e!=nil{t.Fatal(e)}
 if e=compactHistory(ctx,db,now);e!=nil{t.Fatal(e)}
 for _,age:=range []int{2,10,60}{
  ts:=now.AddDate(0,0,-age).Unix()
  v:=resourceBucket{name:"full",span:5,ts:ts,expires:now.AddDate(0,0,300).Unix()}
  v.add(Sample{CPU:5});v.add(Sample{CPU:95});if e=v.write(ctx,db);e!=nil{t.Fatal(e)}
 }
 expired:=resourceBucket{name:"expired",span:300,ts:now.AddDate(0,0,-32).Unix(),expires:now.Unix()-1};expired.add(Sample{CPU:5});if e=expired.write(ctx,db);e!=nil{t.Fatal(e)}
 if e=compactNewResources(ctx,db,now);e!=nil{t.Fatal(e)}
 if e=compactNewResources(ctx,db,now);e!=nil{t.Fatal(e)}
 for _,span:=range []int{60,300,3600}{var n int;var min,max float64;if e=db.QueryRow("SELECT SUM(n),MIN(cpu_min),MAX(cpu_max) FROM resource_history WHERE name='full' AND span=?",span).Scan(&n,&min,&max);e!=nil||n!=2||min!=5||max!=95{t.Fatalf("tier %d %d %v %v %v",span,n,min,max,e)}}
 var n int;if e=db.QueryRow("SELECT COUNT(*) FROM resource_history WHERE name='expired'").Scan(&n);e!=nil||n!=0{t.Fatalf("expiry %d %v",n,e)}
 if e=db.QueryRow("SELECT SUM(n) FROM history_rollup WHERE name='old'").Scan(&n);e!=nil||n!=1{t.Fatalf("legacy lost %d %v",n,e)}
 pts,e:=queryHistory(ctx,db,"full",8760);if e!=nil||len(pts)!=3{t.Fatalf("history chart %d %v",len(pts),e)}
 rows,e:=readStorageTables(ctx,path);if e!=nil{t.Fatal(e)};found:=false;for _,r:=range rows{if r.Name=="resource_history"&&r.Bytes>0{found=true}};if !found{t.Fatalf("missing table sizes %+v",rows)}
}
func procWriteBytes()uint64{
 raw,e:=os.ReadFile("/proc/self/io");if e!=nil{return 0}
 for _,l:=range strings.Split(string(raw),"\n"){if strings.HasPrefix(l,"write_bytes:"){n,_:=strconv.ParseUint(strings.TrimSpace(strings.TrimPrefix(l,"write_bytes:")),10,64);return n}}
 return 0
}
func TestLightweightMultiWindowPressure(t *testing.T){
 ctx:=context.Background();path:=filepath.Join(t.TempDir(),"monitor.db");db,e:=openDB(path);if e!=nil{t.Fatal(e)};defer db.Close()
 p,e:=readStoragePolicies(ctx,db);if e!=nil{t.Fatal(e)}
 b:=newResourceBuffer(p,path);b.diskProbe=func(string)(uint64,uint64,bool){return 20<<30,40<<30,true}
 start:=time.Now().UTC().AddDate(0,0,-65).Truncate(24*time.Hour)
 var before runtime.MemStats;runtime.ReadMemStats(&before);ioBefore:=procWriteBytes();wall:=time.Now()
 for day:=0;day<65;day++{
  ts:=start.AddDate(0,0,day)
  for i:=0;i<12;i++{for node:=0;node<4;node++{s:=Sample{Name:fmt.Sprintf("n%d",node),Timestamp:ts.Add(time.Duration(i)*5*time.Second),Uptime:uint64(day)*86400+uint64(i)*5,RxBytes:uint64(day)*6000+uint64(i)*100,CPU:float64(i%60)}
   if _,w,e:=b.ingest(ctx,db,s,"legacy","legacy");e!=nil||!w{t.Fatalf("day %d ingest %v %v",day,w,e)}
  }}
  if e=b.flush(ctx,db,ts.Add(5*time.Minute),false);e!=nil{t.Fatal(e)}
  if e=compactNewResources(ctx,db,ts.Add(5*time.Minute));e!=nil{t.Fatal(e)}
 }
 var n int;if e=db.QueryRow("SELECT COUNT(*) FROM resource_history").Scan(&n);e!=nil||n>4*31||n<4*29{t.Fatalf("retention unbounded or missing: %d %v",n,e)}
 if e=db.QueryRow("SELECT COUNT(*) FROM samples").Scan(&n);e!=nil||n!=0{t.Fatalf("raw rows %d %v",n,e)}
 var rx int64;if e=db.QueryRow("SELECT SUM(rx) FROM traffic_daily").Scan(&rx);e!=nil||rx!=65*4*1100{t.Fatalf("traffic %d %v",rx,e)}
 if e=maybeCheckpointWAL(ctx,db,path,1);e!=nil{t.Fatal(e)}
 var check string;if e=db.QueryRow("PRAGMA quick_check").Scan(&check);e!=nil||check!="ok"{t.Fatalf("integrity %s %v",check,e)}
 var after runtime.MemStats;runtime.ReadMemStats(&after)
 t.Logf("PASS 65 simulated days, 3120 reports, 4 nodes; db=%d bytes elapsed=%s heap_alloc=%d total_alloc_delta=%d process_write_bytes_delta=%d",fileBytes(path),time.Since(wall),after.HeapAlloc,after.TotalAlloc-before.TotalAlloc,procWriteBytes()-ioBefore)
}
func BenchmarkResourceStorageModes(b *testing.B){
 for _,mode:=range []string{"minimal","light","full"}{b.Run(mode,func(b *testing.B){
  ctx:=context.Background();path:=filepath.Join(b.TempDir(),"monitor.db");db,e:=openDB(path);if e!=nil{b.Fatal(e)};defer db.Close()
  p,e:=readStoragePolicies(ctx,db);if e!=nil{b.Fatal(e)};p.Global.Mode=mode
  r:=newResourceBuffer(p,path);r.diskProbe=func(string)(uint64,uint64,bool){return 20<<30,40<<30,true}
  start:=time.Now().UTC().Truncate(5*time.Minute);ioBefore:=procWriteBytes();b.ResetTimer()
  for i:=0;i<b.N;i++{for j:=0;j<600;j++{idx:=i*600+j;s:=Sample{Name:"node",Timestamp:start.Add(time.Duration(idx)*5*time.Second),Uptime:uint64(idx)*5,RxBytes:uint64(idx)*100,CPU:float64(idx%100)};if _,w,e:=r.ingest(ctx,db,s,"legacy","legacy");e!=nil||!w{b.Fatal(e)}}}
  if e=r.flush(ctx,db,start.Add(time.Duration(b.N*600)*5*time.Second),true);e!=nil{b.Fatal(e)}
  b.StopTimer();var n int;if e=db.QueryRow("SELECT COUNT(*) FROM resource_history").Scan(&n);e!=nil{b.Fatal(e)};b.ReportMetric(float64(n),"history_rows");b.ReportMetric(float64(procWriteBytes()-ioBefore),"process_write_bytes")
 })}
}
