package main

import (
 "context"
 "path/filepath"
 "testing"
)

func TestTelegramAlertTransactions(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"telegram.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 if e=alertSchema(db);e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO telegram_settings VALUES(1,1,'test','123',1)");e!=nil{t.Fatal(e)}
 if ok,e:=insertActiveAlert(db,"node","offline",100);e!=nil||!ok{t.Fatal(ok,e)}
 if ok,e:=insertActiveAlert(db,"node","offline",101);e!=nil||ok{t.Fatal("duplicate alert",ok,e)}
 if ok,e:=resolveActiveAlert(db,"node","offline",102);e!=nil||!ok{t.Fatal(ok,e)}
 if ok,e:=resolveActiveAlert(db,"node","offline",103);e!=nil||ok{t.Fatal("duplicate recovery",ok,e)}
 var count int
 if e=db.QueryRow("SELECT COUNT(*) FROM telegram_deliveries").Scan(&count);e!=nil||count!=2{t.Fatal(count,e)}
 if _,e=db.Exec("DROP TABLE telegram_deliveries");e!=nil{t.Fatal(e)}
 if ok,e:=insertActiveAlert(db,"other","cpu",104);e==nil||ok{t.Fatal("queue failure must roll back")}
 if e=db.QueryRowContext(context.Background(),"SELECT COUNT(*) FROM alert_events WHERE node='other'").Scan(&count);e!=nil||count!=0{t.Fatal("partial transaction",count,e)}
}
