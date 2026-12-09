package main

import (
 "context"
 "sync"
 "testing"
 "time"
)

func TestAtomicIngestAndDuplicate(t *testing.T){
 db:=testUptimeDB(t);ctx:=context.Background()
 base:=Sample{Name:"node",Timestamp:time.Unix(100,0),Uptime:100,RxBytes:100,TxBytes:200}
 if a,w,e:=ingestSample(ctx,db,base,"secret","secret");e!=nil||!a||!w{t.Fatalf("baseline %v %v %v",a,w,e)}
 next:=base;next.Timestamp=time.Unix(105,0);next.Uptime=105;next.RxBytes=150;next.TxBytes=280
 var wg sync.WaitGroup
 for i:=0;i<8;i++{wg.Add(1);go func(){defer wg.Done();if a,_,e:=ingestSample(ctx,db,next,"secret","secret");!a||e!=nil{t.Errorf("ingest %v %v",a,e)}}()};wg.Wait()
 var rx,tx,n int64
 if e:=db.QueryRow("SELECT SUM(rx),SUM(tx) FROM traffic_quarter").Scan(&rx,&tx);e!=nil||rx!=50||tx!=80{t.Fatalf("totals %d %d %v",rx,tx,e)}
 if e:=db.QueryRow("SELECT COUNT(*) FROM samples").Scan(&n);e!=nil||n!=2{t.Fatalf("samples %d %v",n,e)}
 if e:=removeNode(ctx,db,"node");e!=nil{t.Fatal(e)}
 next.Timestamp=time.Unix(110,0)
 if a,w,e:=ingestSample(ctx,db,next,"secret","secret");a||w||e!=nil{t.Fatalf("deleted node accepted %v %v %v",a,w,e)}
}
func TestAtomicIngestRollsBackTraffic(t *testing.T){
 db:=testUptimeDB(t);ctx:=context.Background()
 s:=Sample{Name:"node",Timestamp:time.Unix(100,0),Uptime:100,RxBytes:100}
 if _,_,e:=ingestSample(ctx,db,s,"secret","secret");e!=nil{t.Fatal(e)}
 if _,e:=db.Exec("CREATE TRIGGER reject_sample BEFORE INSERT ON samples BEGIN SELECT RAISE(ABORT,'injected'); END");e!=nil{t.Fatal(e)}
 s.Timestamp=time.Unix(105,0);s.Uptime=105;s.RxBytes=150
 if _,w,e:=ingestSample(ctx,db,s,"secret","secret");w||e==nil{t.Fatalf("expected rollback %v %v",w,e)}
 for _,table:=range []string{"traffic_quarter","traffic_daily"}{var n int;if e:=db.QueryRow("SELECT COUNT(*) FROM "+table).Scan(&n);e!=nil||n!=0{t.Fatalf("%s %d %v",table,n,e)}}
 if _,e:=db.Exec("DROP TRIGGER reject_sample");e!=nil{t.Fatal(e)}
 if _,w,e:=ingestSample(ctx,db,s,"secret","secret");!w||e!=nil{t.Fatalf("retry %v %v",w,e)}
}
func TestTrafficDeltaBoundaries(t *testing.T){
 a:=Sample{Uptime:100,RxBytes:100,TxBytes:100,WANInterface:"eth0"}
 b:=a;b.Uptime=105;b.RxBytes=200
 if rx,_,ok:=trafficDelta(a,b,5);!ok||rx!=100{t.Fatal("normal delta")}
 for _,bad:=range []Sample{{Uptime:1,RxBytes:200,TxBytes:100,WANInterface:"eth0"},{Uptime:105,RxBytes:1,TxBytes:100,WANInterface:"eth0"},{Uptime:105,RxBytes:200,TxBytes:100,WANInterface:"eth1"},{Uptime:105,RxBytes:999999999999,TxBytes:100,WANInterface:"eth0"}}{if _,_,ok:=trafficDelta(a,bad,5);ok{t.Errorf("invalid delta %+v",bad)}}
 if _,_,ok:=trafficDelta(a,b,601);ok{t.Fatal("long gap counted")}
}
