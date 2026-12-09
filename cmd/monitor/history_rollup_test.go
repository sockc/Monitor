package main
import("context";"testing";"time";"strings")
func TestHistoryTierExactArchive(t *testing.T){
 db:=testUptimeDB(t);ctx:=context.Background();now:=time.Now().UTC().Truncate(time.Hour)
 for _,age:=range []time.Duration{60*24*time.Hour,10*24*time.Hour,2*24*time.Hour,2*time.Hour}{
  ts:=now.Add(-age)
  for i:=0;i<3;i++{s:=Sample{Name:"node",Hostname:"static",Timestamp:ts.Add(time.Duration(i)*5*time.Second),CPU:float64(i*10),Memory:40,Disk:30,Uptime:uint64(i*5),RxBytes:uint64(i*100)}
   if e:=recordSample(db,s);e!=nil{t.Fatal(e)}
  }
 }
 if e:=compactHistory(ctx,db,now);e!=nil{t.Fatal(e)}
 if e:=compactHistory(ctx,db,now);e!=nil{t.Fatal(e)}
 for _,span:=range []int{60,300,3600}{
  var n int;var sum,lo,hi float64
  if e:=db.QueryRow("SELECT SUM(n),SUM(cpu_sum),MIN(cpu_min),MAX(cpu_max) FROM history_rollup WHERE span=?",span).Scan(&n,&sum,&lo,&hi);e!=nil||n!=3||sum!=30||lo!=0||hi!=20{t.Fatalf("span %d: %d %v %v %v %v",span,n,sum,lo,hi,e)}
 }
 var n int;if e:=db.QueryRow("SELECT COUNT(*) FROM samples").Scan(&n);e!=nil||n!=3{t.Fatalf("raw %d %v",n,e)}
 pts,e:=queryHistory(ctx,db,"node",8760);if e!=nil{t.Fatal(e)};var count int64;for _,p:=range pts{count+=p.Count};if count!=12{t.Fatalf("count %d",count)}
 s:=&Store{db:db,Nodes:map[string]Node{}};if e=restoreNodes(s);e!=nil||s.Nodes["node"].Hostname!="static"{t.Fatalf("restore %+v %v",s.Nodes,e)}
 tr,e:=queryTraffic(ctx,db,"node",720);if e!=nil||tr.RX!=600{t.Fatalf("legacy chart %+v %v",tr,e)}
 if _,e=db.Exec("CREATE TRIGGER reject_rollup BEFORE INSERT ON history_rollup BEGIN SELECT RAISE(ABORT,'injected'); END");e!=nil{t.Fatal(e)}
 if e=recordSample(db,Sample{Name:"rollback",Timestamp:now.Add(-48*time.Hour),CPU:42});e!=nil{t.Fatal(e)}
 if e=compactHistory(ctx,db,now);e==nil{t.Fatal("expected rollback")}
 if e=db.QueryRow("SELECT COUNT(*) FROM samples WHERE name='rollback'").Scan(&n);e!=nil||n!=1{t.Fatalf("lost raw %d %v",n,e)}
}
func TestCompactLivePayloadAndTraffic(t *testing.T){
 db:=testUptimeDB(t);ctx:=context.Background();now:=time.Now().UTC().Add(-2*time.Hour).Truncate(time.Second)
 for i:=0;i<20;i++{s:=Sample{Name:"node",Hostname:strings.Repeat("x",1000),Timestamp:now.Add(time.Duration(i)*5*time.Second),CPU:42,Uptime:uint64(i*5),RxBytes:uint64(i*100)}
  if _,w,e:=ingestSample(ctx,db,s,"legacy","legacy");e!=nil||!w{t.Fatalf("ingest %v %v",w,e)}
 }
 var max int;if e:=db.QueryRow("SELECT MAX(length(payload)) FROM samples").Scan(&max);e!=nil||max>250{t.Fatalf("payload %d %v",max,e)}
 if e:=compactHistory(ctx,db,now.Add(26*time.Hour));e!=nil{t.Fatal(e)}
 s:=&Store{db:db,Nodes:map[string]Node{}};if e:=restoreNodes(s);e!=nil||len(s.Nodes["node"].Hostname)!=1000{t.Fatalf("restore %v",e)}
 next:=s.Nodes["node"].Sample;next.Timestamp=next.Timestamp.Add(5*time.Second);next.Uptime+=5;next.RxBytes+=100
 if _,w,e:=ingestSample(ctx,db,next,"legacy","legacy");e!=nil||!w{t.Fatalf("after archive %v %v",w,e)}
 var n int;if e:=db.QueryRow("SELECT SUM(rx) FROM traffic_daily").Scan(&n);e!=nil||n!=2000{t.Fatalf("quota %d %v",n,e)}
 if e:=removeNode(ctx,db,"node");e!=nil{t.Fatal(e)}
 for _,table:=range []string{"node_latest","samples","history_rollup","legacy_history_traffic","legacy_history_baseline"}{if e:=db.QueryRow("SELECT COUNT(*) FROM "+table).Scan(&n);e!=nil||n!=0{t.Fatalf("%s %d %v",table,n,e)}}
}
