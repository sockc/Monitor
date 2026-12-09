package main
import("context";"testing";"time")
func TestAggregatedHistoryTraffic(t *testing.T){
 db:=testUptimeDB(t);now:=time.Now().Add(-time.Minute).Truncate(time.Second)
 s:=Sample{Name:"node",Timestamp:now,Uptime:100,RxBytes:100,TxBytes:200,WANInterface:"eth0"}
 for i:=0;i<5;i++{if i>0{s.Timestamp=s.Timestamp.Add(5*time.Second);s.Uptime+=5;s.RxBytes+=50;s.TxBytes+=80};if i==2{s.WANInterface="eth1"};if i==3{s.RxBytes=1};if e:=recordSample(db,s);e!=nil{t.Fatal(e)}}
 out,e:=queryTraffic(context.Background(),db,"node",24)
 if e!=nil||out.RX!=100||out.TX!=160{t.Fatalf("history %+v %v",out,e)}
}
func TestNewDatabaseIncrementalVacuum(t *testing.T){
 db:=testUptimeDB(t);var mode int
 if e:=db.QueryRow("PRAGMA auto_vacuum").Scan(&mode);e!=nil||mode!=2{t.Fatalf("mode %d %v",mode,e)}
}
