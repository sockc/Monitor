package main

import (
 "bytes"
 "context"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)
func TestTelegramWebBackupSanitized(t *testing.T){
 if runtime.GOOS!="linux"{t.Skip("web backups Linux only")}
 ctx:=context.Background();path:=filepath.Join(t.TempDir(),"main.db")
 db,e:=openDB(path);if e!=nil{t.Fatal(e)};defer db.Close()
 token:="123456:abcdefghijklmnopqrstuv"
 if e=saveTelegramSettings(ctx,db,telegramSettingsInput{Enabled:true,Token:token,ChatID:"123"},time.Now());e!=nil{t.Fatal(e)}
 if e=queueTelegramTest(ctx,db,time.Now());e!=nil{t.Fatal(e)}
 b:=newWebBackups(db,path,true);entry,e:=b.create(ctx);if e!=nil{t.Fatal(e)}
 snapshot:=filepath.Join(b.dir,entry.ID,"monitor.db")
 raw,e:=os.ReadFile(snapshot);if e!=nil{t.Fatal(e)}
 if bytes.Contains(raw,[]byte(token)){t.Fatal("secret present in downloadable database")}
 if private,e:=backupContainsTelegramSettings(ctx,snapshot);e!=nil||private{t.Fatal("backup blocked",e)}
 copyDB,e:=backupReadDB(snapshot,true);if e!=nil{t.Fatal(e)};defer copyDB.Close()
 c,_,e:=readTelegramSettings(ctx,copyDB);if e!=nil||c.Enabled||c.Token!=""{t.Fatal("unsafe restored configuration",e)}
 var state string;if e=copyDB.QueryRow("SELECT state FROM telegram_deliveries").Scan(&state);e!=nil||state!="cancelled"{t.Fatal("pending message survived",e)}
 c,_,e=readTelegramSettings(ctx,db);if e!=nil||!c.Enabled||c.Token!=token{t.Fatal("live config modified",e)}
 if e=db.QueryRow("SELECT state FROM telegram_deliveries").Scan(&state);e!=nil||state!="pending"{t.Fatal("live queue modified",e)}
 _,f,e:=b.verifiedFile(ctx,entry.ID);if e!=nil{t.Fatal(e)};f.Close()
}
