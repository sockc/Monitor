package main

import (
 "context"
 "testing"
 "time"
 "os"
 "path/filepath"
 "fmt"
)

func TestStorageArchiveKeepsDailyAndActive(t *testing.T){
 db:=testUptimeDB(t);ctx:=context.Background();now:=time.Now().UTC()
 old:=now.Truncate(24*time.Hour).AddDate(0,0,-100);recent:=now.Truncate(24*time.Hour).AddDate(0,0,-10)
 for _,v:=range []struct{name string;day time.Time;rx,tx int;daily bool}{{"match",old,11,22,true},{"mismatch",old,3,4,true},{"missing",old,5,6,false},{"recent",recent,7,8,true}}{
  if _,e:=db.Exec("INSERT INTO traffic_quarter(name,ts,rx,tx) VALUES(?,?,?,?)",v.name,v.day.Unix(),v.rx,v.tx);e!=nil{t.Fatal(e)}
  if v.daily{rx:=v.rx;if v.name=="mismatch"{rx++};if _,e:=db.Exec("INSERT INTO traffic_daily(name,day,rx,tx) VALUES(?,?,?,?)",v.name,v.day.Format("2006-01-02"),rx,v.tx);e!=nil{t.Fatal(e)}}
 }
 expired:=now.AddDate(0,0,-200).Unix()
 tx,e:=db.Begin();if e!=nil{t.Fatal(e)}
 for i:=0;i<1101;i++{if _,e=tx.Exec("INSERT INTO alert_events(node,kind,start,end) VALUES('node','cpu',?,?)",expired,expired+1);e!=nil{t.Fatal(e)}}
 if _,e=tx.Exec("INSERT INTO alert_events(node,kind,start,end) VALUES('node','cpu',?,0)",expired);e!=nil{t.Fatal(e)}
 if e=tx.Commit();e!=nil{t.Fatal(e)}
 for i:=0;i<2;i++{if e=archiveOldTraffic(ctx,db,now);e!=nil{t.Fatal(e)};if e=archiveOldAlerts(ctx,db,now);e!=nil{t.Fatal(e)}}
 for _,v:=range []struct{q string;want int}{{"SELECT COUNT(*) FROM traffic_quarter",3},{"SELECT COUNT(*) FROM traffic_quarter WHERE name='match'",0},{"SELECT SUM(rx) FROM traffic_daily WHERE name='match'",11},{"SELECT COUNT(*) FROM alert_events WHERE end=0",1},{"SELECT COUNT(*) FROM alert_events",1},{"SELECT SUM(count) FROM alert_monthly",1101}}{
  var n int;if e=db.QueryRow(v.q).Scan(&n);e!=nil||n!=v.want{t.Fatalf("%s: %d want %d err %v",v.q,n,v.want,e)}
 }
 rows,e:=readDailyTraffic(ctx,db,"match","");if e!=nil||len(rows)!=1||rows[0].RX!=11{t.Fatalf("daily %+v %v",rows,e)}
}
func TestStorageArchiveAtomicRollback(t *testing.T){
 db:=testUptimeDB(t);ctx:=context.Background();now:=time.Now()
 ts:=now.AddDate(0,0,-200).Unix()
 if _,e:=db.Exec("INSERT INTO alert_events(node,kind,start,end) VALUES('node','cpu',?,?)",ts,ts+1);e!=nil{t.Fatal(e)}
 if _,e:=db.Exec("CREATE TRIGGER block_archive BEFORE DELETE ON alert_events BEGIN SELECT RAISE(ABORT,'injected'); END");e!=nil{t.Fatal(e)}
 if e:=archiveOldAlerts(ctx,db,now);e==nil{t.Fatal("expected rollback")}
 var n int;if e:=db.QueryRow("SELECT COUNT(*) FROM alert_monthly").Scan(&n);e!=nil||n!=0{t.Fatalf("archive partial commit %d %v",n,e)}
 if _,e:=db.Exec("DROP TRIGGER block_archive");e!=nil{t.Fatal(e)}
 if e:=archiveOldAlerts(ctx,db,now);e!=nil{t.Fatal(e)}
 if e:=db.QueryRow("SELECT SUM(count) FROM alert_monthly").Scan(&n);e!=nil||n!=1{t.Fatalf("retry %d %v",n,e)}
}
func TestStoragePressureRepeatedHighFrequency(t *testing.T){
 path:=filepath.Join(t.TempDir(),"monitor.db");db,e:=openDB(path);if e!=nil{t.Fatal(e)};defer db.Close()
 ctx:=context.Background();now:=time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
 // Six simulated retention windows; each contains 4,000 five-second reports
 // across ten nodes. Batched writes emulate retained historical samples,
 // then actual atomic ingestion exercises the live path.
 var warmSize int64
 for cycle:=0;cycle<6;cycle++{
  ts:=now.AddDate(0,0,cycle*31-186)
  tx,e:=db.Begin();if e!=nil{t.Fatal(e)}
  for i:=0;i<4000;i++{
   name:=fmt.Sprintf("node-%d",i%10)
   if _,e=tx.Exec("INSERT INTO samples(name,ts,cpu,memory,disk,payload) VALUES(?,?,1,2,3,?)",name,ts.Unix()+int64(i/10)*5,"{"+fmt.Sprintf("%01000d",i)+"}");e!=nil{t.Fatal(e)}
  }
  if e=tx.Commit();e!=nil{t.Fatal(e)}
  if _,e=pruneOldSamples(ctx,db,ts.AddDate(0,0,31));e!=nil{t.Fatal(e)}
  if _,e=db.Exec("PRAGMA incremental_vacuum(256)");e!=nil{t.Fatal(e)}
  if e=maybeCheckpointWAL(ctx,db,path,1);e!=nil{t.Fatal(e)}
  st,e:=os.Stat(path);if e!=nil{t.Fatal(e)}
  if cycle==1{warmSize=st.Size()};if cycle>1&&st.Size()>warmSize+2*1024*1024{t.Fatalf("unbounded main DB growth: %d vs %d",st.Size(),warmSize)}
 }
 for i:=0;i<1000;i++{
  s:=Sample{Name:"live",Timestamp:now.Add(time.Duration(i)*5*time.Second),Uptime:uint64(i)*5,RxBytes:uint64(i)*100,TxBytes:uint64(i)*200}
  if a,w,e:=ingestSample(ctx,db,s,"legacy","legacy");e!=nil||!a||!w{t.Fatalf("live ingest %d %v %v %v",i,a,w,e)}
 }
 if e=maybeCheckpointWAL(ctx,db,path,1);e!=nil{t.Fatal(e)}
 var n int64;if e=db.QueryRow("SELECT SUM(rx) FROM traffic_daily WHERE name='live'").Scan(&n);e!=nil||n!=99900{t.Fatalf("live sum %d %v",n,e)}
 if n,e:=walSize(path);e!=nil||n!=0{t.Fatalf("WAL %d %v",n,e)}
 var check string;if e=db.QueryRow("PRAGMA quick_check").Scan(&check);e!=nil||check!="ok"{t.Fatalf("integrity %s %v",check,e)}
}
func TestStorageLowThreshold(t *testing.T){if !diskLow(512<<20,100<<30)||!diskLow(2<<30,100<<30)||diskLow(20<<30,100<<30)||diskLow(0,0){t.Fatal("threshold")}}
