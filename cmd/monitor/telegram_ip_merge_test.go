package main

import (
 "context"
 "path/filepath"
 "testing"
)

func TestTelegramIPMergeFixedWindow(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"merge.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 ctx:=context.Background()
 if _,e=db.Exec("INSERT INTO telegram_settings VALUES(1,1,'test','123',1)");e!=nil{t.Fatal(e)}
 enqueue:=func(kind,source string,now int64){
  t.Helper()
  tx,e:=db.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
  if e=enqueueLifecycleTelegramTx(ctx,tx,"router",kind,source,now);e!=nil{t.Fatal(e)}
  if e=tx.Commit();e!=nil{t.Fatal(e)}
 }
 enqueue("ipv4_changed","100|8.8.8.8|1.1.1.1",100)
 enqueue("ipv4_changed","160|1.1.1.1|9.9.9.9",160)
 var source string;var due int64;var n int
 if e=db.QueryRow("SELECT l.source,d.next_attempt FROM telegram_lifecycle l JOIN telegram_deliveries d ON d.event_id=l.id").Scan(&source,&due);e!=nil||source!="100|8.8.8.8|9.9.9.9"||due!=220{t.Fatal(source,due,e)}
 if _,ok,e:=nextTelegramDelivery(ctx,db,219);e!=nil||ok{t.Fatal("sent before deadline",e)}
 if _,ok,e:=nextTelegramDelivery(ctx,db,220);e!=nil||!ok{t.Fatal("missing due delivery",e)}
 enqueue("ipv4_changed","220|9.9.9.9|8.8.4.4",220)
 enqueue("ipv4_changed","250|8.8.4.4|9.9.9.9",250)
 if e=db.QueryRow("SELECT COUNT(*) FROM telegram_deliveries WHERE state='pending'").Scan(&n);e!=nil||n!=1{t.Fatal("return to original should cancel",n,e)}
 enqueue("ipv6_prefix_changed","260|2606:4700::/64|2606:4700:1::/64",260)
 if e=db.QueryRow("SELECT COUNT(*) FROM telegram_deliveries WHERE state='pending'").Scan(&n);e!=nil||n!=2{t.Fatal("address families merged",n,e)}
 if _,e=db.Exec("INSERT INTO node_alert_policy(name,config,maintenance_until) VALUES('router','{}',400)");e!=nil{t.Fatal(e)}
 enqueue("wan_reconnected","280",280)
 enqueue("ipv4_changed","290|9.9.9.9|1.0.0.1",290)
 if e=db.QueryRow("SELECT COUNT(*) FROM telegram_deliveries").Scan(&n);e!=nil||n!=3{t.Fatal("maintenance created notification",n,e)}
}
