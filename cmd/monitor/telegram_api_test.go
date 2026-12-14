package main

import (
 "context"
 "encoding/json"
 "path/filepath"
 "strings"
 "testing"
 "time"
)
func TestTelegramSettingsAndTestQueue(t *testing.T){
 path:=filepath.Join(t.TempDir(),"telegram.db")
 db,e:=openDB(path);if e!=nil{t.Fatal(e)};defer db.Close()
 if e=telegramSchema(db);e!=nil{t.Fatal(e)}
 ctx:=context.Background();now:=time.Now()
 token:="123456:abcdefghijklmnopqrstuv"
 in:=telegramSettingsInput{Enabled:true,Token:token,ChatID:"123"}
 if e=saveTelegramSettings(ctx,db,in,now);e!=nil{t.Fatal(e)}
 p,rows,e:=readTelegramPublic(ctx,db);if e!=nil||!p.Configured||!p.Enabled{t.Fatal("missing public settings",e)}
 raw,_:=json.Marshal(p);if strings.Contains(string(raw),token)||strings.Contains(string(raw),"\"token\""){t.Fatal("token exposed")}
 if len(rows)!=0{t.Fatal("unexpected delivery")}
 if e=queueTelegramTest(ctx,db,now);e!=nil{t.Fatal(e)}
 if e=queueTelegramTest(ctx,db,now.Add(time.Second));e!=errTelegramBusy{t.Fatal("rate limit missing",e)}
 in.Token="";in.ChatID="456"
 if e=saveTelegramSettings(ctx,db,in,now.Add(2*time.Second));e!=nil{t.Fatal(e)}
 c,rev,e:=readTelegramSettings(ctx,db);if e!=nil||c.Token!=token||rev!=2{t.Fatal("retained token/revision mismatch",e)}
 _,rows,e=readTelegramPublic(ctx,db);if e!=nil||len(rows)!=1||rows[0].State!="cancelled"{t.Fatal("old test not cancelled",e)}
 if e=saveTelegramSettings(ctx,db,telegramSettingsInput{ClearToken:true},now);e!=nil{t.Fatal(e)}
 c,_,e=readTelegramSettings(ctx,db);if e!=nil||c.Token!=""||c.Enabled{t.Fatal("clear failed",e)}
}
