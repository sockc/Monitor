package main

import(
 "context"
 "path/filepath"
 "testing"
 "time"
)

func TestTelegramIPConfirmation(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"ip.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 ctx:=context.Background()
 if _,e=db.Exec("INSERT INTO telegram_settings VALUES(1,1,'test','123',1);UPDATE telegram_network_settings SET ipv4=1,ipv6_mode='prefix'");e!=nil{t.Fatal(e)}
 ts:=int64(1000)
 report:=func(v4,v6 string){
  ts+=10;tx,e:=db.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
  if e=observeTelegramIPsTx(ctx,tx,Sample{Name:"router",Timestamp:time.Unix(ts,0),PublicIPv4:v4,PublicIPv6:v6});e!=nil{t.Fatal(e)}
  if e=tx.Commit();e!=nil{t.Fatal(e)}
 }
 count:=func(want int){t.Helper();var n int;if e:=db.QueryRow("SELECT COUNT(*) FROM telegram_deliveries").Scan(&n);e!=nil||n!=want{t.Fatal(n,want,e)}}
 for i:=0;i<3;i++{report("8.8.8.8","2606:4700:1234:5678::1")};count(0)
 report("1.1.1.1","2606:4700:1234:5678::2");report("","");report("1.1.1.1","2606:4700:1234:5678::3");report("1.1.1.1","2606:4700:1234:5678::4");count(0)
 report("1.1.1.1","2606:4700:1234:5678::5");count(1)
 for i:=0;i<3;i++{report("1.1.1.1","2606:4700:1234:5679::1")};count(2)
 var source string;if e=db.QueryRow("SELECT source FROM telegram_lifecycle WHERE kind='ipv4_changed'").Scan(&source);e!=nil||source==""{t.Fatal(source,e)}
 if _,e=db.Exec("UPDATE telegram_network_settings SET ipv4=0");e!=nil{t.Fatal(e)}
 for i:=0;i<3;i++{report("8.8.4.4","2606:4700:1234:5679::1")};count(2)
}
