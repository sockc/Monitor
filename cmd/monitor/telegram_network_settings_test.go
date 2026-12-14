package main

import (
 "context"
 "path/filepath"
 "testing"
 "time"
)
func TestTelegramNetworkSettingsCompatibility(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"settings.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 ctx:=context.Background();now:=time.Now()
 in:=telegramSettingsInput{Enabled:true,Token:"123456:abcdefghijklmnopqrstuv",ChatID:"123"}
 if e=saveTelegramSettings(ctx,db,in,now);e!=nil{t.Fatal(e)}
 v,e:=readTelegramNetworkSettings(ctx,db);if e!=nil||v!=(telegramNetworkSettings{IPv6Mode:"off"}){t.Fatal(v,e)}
 in.Token="";in.Network=&telegramNetworkSettings{IPv4:true,IPv6Mode:"prefix",WAN:true}
 if e=saveTelegramSettings(ctx,db,in,now);e!=nil{t.Fatal(e)}
 p,_,e:=readTelegramPublic(ctx,db);if e!=nil||p.Network!=*in.Network{t.Fatal(p,e)}
 _,rev,e:=readTelegramSettings(ctx,db);if e!=nil||rev!=1{t.Fatal(rev,e)}
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)}
 if e=enqueueLifecycleTelegramTx(ctx,tx,"node","ipv4_changed","source",now.Unix());e!=nil{tx.Rollback();t.Fatal(e)}
 if e=tx.Commit();e!=nil{t.Fatal(e)}
 in.Network=&telegramNetworkSettings{IPv6Mode:"prefix",WAN:true}
 if e=saveTelegramSettings(ctx,db,in,now);e!=nil{t.Fatal(e)}
 var state string;if e=db.QueryRow("SELECT state FROM telegram_deliveries").Scan(&state);e!=nil||state!="cancelled"{t.Fatal(state,e)}
 in.Network=nil;if e=saveTelegramSettings(ctx,db,in,now);e!=nil{t.Fatal(e)}
 v,e=readTelegramNetworkSettings(ctx,db);if e!=nil||!v.WAN||v.IPv6Mode!="prefix"{t.Fatal(v,e)}
 in.Network=&telegramNetworkSettings{IPv6Mode:"bogus"};if e=saveTelegramSettings(ctx,db,in,now);e!=errTelegramInvalid{t.Fatal(e)}
 if e=saveTelegramSettings(ctx,db,telegramSettingsInput{ClearToken:true},now);e!=nil{t.Fatal(e)}
 v,e=readTelegramNetworkSettings(ctx,db);if e!=nil||v!=(telegramNetworkSettings{IPv6Mode:"off"}){t.Fatal(v,e)}
}
