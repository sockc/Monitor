package main

import (
 "context"
 "path/filepath"
 "testing"
 "time"
)
func TestTelegramQueueBoundaries(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"queue.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 ctx:=context.Background()
 if _,e=db.Exec("INSERT INTO telegram_settings VALUES(1,1,'test','123',1)");e!=nil{t.Fatal(e)}
 enqueue:=func(id int64,phase string,now int64){
  tx,e:=db.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
  if e=enqueueTelegramTx(ctx,tx,id,"node","offline",phase,now);e!=nil{t.Fatal(e)}
  if e=tx.Commit();e!=nil{t.Fatal(e)}
 }
 enqueue(1,"firing",100);enqueue(1,"resolved",101)
 d,ok,e:=nextTelegramDelivery(ctx,db,100);if e!=nil||!ok||d.Phase!="firing"{t.Fatal(d,ok,e)}
 if e=finishTelegramDelivery(ctx,db,d,telegramResult{Retry:true,RetryAfter:60*time.Second},100);e!=nil{t.Fatal(e)}
 if _,ok,e=nextTelegramDelivery(ctx,db,120);e!=nil||ok{t.Fatal("recovery overtook firing",e)}
 d,ok,e=nextTelegramDelivery(ctx,db,160);if e!=nil||!ok||d.Phase!="firing"{t.Fatal(d,ok,e)}
 if e=finishTelegramDelivery(ctx,db,d,telegramResult{Delivered:true},160);e!=nil{t.Fatal(e)}
 d,ok,e=nextTelegramDelivery(ctx,db,161);if e!=nil||!ok||d.Phase!="resolved"{t.Fatal(d,ok,e)}
 if e=pruneTelegramDeliveries(ctx,db,86501);e!=nil{t.Fatal(e)}
 if _,ok,e=nextTelegramDelivery(ctx,db,86501);e!=nil||ok{t.Fatal("expired delivery remained",e)}
 if _,e=db.Exec(`WITH RECURSIVE n(i) AS (SELECT 10 UNION ALL SELECT i+1 FROM n WHERE i<1009) INSERT INTO telegram_deliveries(event_id,node,kind,phase,revision,created,next_attempt) SELECT i,'node','offline','firing',1,90000,90000 FROM n`);e!=nil{t.Fatal(e)}
 enqueue(2000,"firing",90001)
 var state string
 if e=db.QueryRow("SELECT state FROM telegram_deliveries WHERE event_id=2000").Scan(&state);e!=nil||state!="dropped"{t.Fatal(state,e)}
 var count int
 if e=db.QueryRow("SELECT COUNT(*) FROM telegram_deliveries WHERE state='pending'").Scan(&count);e!=nil||count!=1000{t.Fatal(count,e)}
}
