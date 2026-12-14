package main

import (
 "context"
 "path/filepath"
 "testing"
)
func TestTelegramLifecycleDedup(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"events.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 ctx:=context.Background()
 enqueue:=func(node,kind,source string){
  tx,e:=db.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
  if e=enqueueLifecycleTelegramTx(ctx,tx,node,kind,source,100);e!=nil{t.Fatal(e)}
  if e=tx.Commit();e!=nil{t.Fatal(e)}
 }
 enqueue("a","reboot","1")
 if _,e=db.Exec("INSERT INTO telegram_settings VALUES(1,1,'test','123',1)");e!=nil{t.Fatal(e)}
 enqueue("a","reboot","1");enqueue("a","reboot","1");enqueue("b","reboot","1");enqueue("a","upgrade_succeeded","1")
 var count int
 if e=db.QueryRow("SELECT COUNT(*) FROM telegram_deliveries WHERE phase='lifecycle'").Scan(&count);e!=nil||count!=3{t.Fatal(count,e)}
 if e=db.QueryRow("SELECT COUNT(*) FROM alert_events").Scan(&count);e!=nil||count!=0{t.Fatal("fake alert",count,e)}
}
