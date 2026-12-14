package main

import (
 "context"
 "path/filepath"
 "testing"
 "time"
)

func TestTelegramQueueLifecycle(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"telegram.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 if e=telegramSchema(db);e!=nil{t.Fatal(e)}
 ctx:=context.Background()
 enqueue:=func(id int64,phase string){
  tx,e:=db.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
  if e=enqueueTelegramTx(ctx,tx,id,"node","offline",phase,100);e!=nil{t.Fatal(e)}
  if e=tx.Commit();e!=nil{t.Fatal(e)}
 }
 enqueue(1,"firing")
 if _,ok,e:=nextTelegramDelivery(ctx,db,100);e!=nil||ok{t.Fatal("disabled queue")}
 if _,e=db.Exec("INSERT INTO telegram_settings VALUES(1,1,'test','123',1)");e!=nil{t.Fatal(e)}
 enqueue(1,"firing");enqueue(1,"firing")
 d,ok,e:=nextTelegramDelivery(ctx,db,100);if e!=nil||!ok{t.Fatal("missing queued event",e)}
 if e=finishTelegramDelivery(ctx,db,d,telegramResult{Retry:true,Code:429,RetryAfter:60*time.Second},100);e!=nil{t.Fatal(e)}
 if _,ok,e=nextTelegramDelivery(ctx,db,159);e!=nil||ok{t.Fatal("early retry or duplicate")}
 d,ok,e=nextTelegramDelivery(ctx,db,160);if e!=nil||!ok||d.Attempts!=1{t.Fatal("retry missing")}
 if e=finishTelegramDelivery(ctx,db,d,telegramResult{Delivered:true,Code:200},160);e!=nil{t.Fatal(e)}
 if _,ok,e=nextTelegramDelivery(ctx,db,161);e!=nil||ok{t.Fatal("sent event requeued")}
 enqueue(1,"resolved")
 if d,ok,e=nextTelegramDelivery(ctx,db,161);e!=nil||!ok||d.Phase!="resolved"{t.Fatal("resolution missing")}
}
