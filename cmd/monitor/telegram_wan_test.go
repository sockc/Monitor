package main

import (
 "context"
 "encoding/json"
 "path/filepath"
 "testing"
 "time"
)

func wanSeconds(n uint64)*uint64{return &n}
func TestTelegramWANResetBoundaries(t *testing.T){
 old:=Sample{Uptime:1000,WANInterface:"pppoe-wan",WANUptime:wanSeconds(500)}
 current:=old;current.Uptime=1030;current.WANUptime=wanSeconds(10)
 if !telegramWANReset(old,current,30){t.Fatal("missed confirmed WAN reset")}
 normal:=current;normal.WANUptime=wanSeconds(530)
 if telegramWANReset(old,normal,30){t.Fatal("normal uptime")}
 jitter:=current;jitter.WANUptime=wanSeconds(525)
 if telegramWANReset(old,jitter,30){t.Fatal("small correction")}
 switched:=current;switched.WANInterface="eth1"
 if telegramWANReset(old,switched,30){t.Fatal("interface switch")}
 reboot:=current;reboot.Uptime=30
 if telegramWANReset(old,reboot,30){t.Fatal("host reboot")}
 missing:=current;missing.WANUptime=nil
 if telegramWANReset(old,missing,30)||telegramWANReset(old,current,601){t.Fatal("unknown continuity")}
 short:=old;short.WANUptime=wanSeconds(5)
 if !telegramWANReset(short,current,30){t.Fatal("missed new anchor with increasing counter")}
}
func TestTelegramWANTransactionalQueue(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"wan.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 ctx:=context.Background()
 if _,e=db.Exec("INSERT INTO telegram_settings VALUES(1,1,'test','123',1);UPDATE telegram_network_settings SET wan=1");e!=nil{t.Fatal(e)}
 old:=Sample{Name:"router",OS:"OpenWrt",Uptime:1000,WANInterface:"pppoe-wan",WANUptime:wanSeconds(500),Timestamp:time.Unix(2000,0)}
 raw,_:=json.Marshal(old)
 if _,e=db.Exec("INSERT INTO traffic_baseline(name,ts,payload) VALUES(?,?,?)",old.Name,old.Timestamp.Unix(),string(raw));e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO boot_cycles(name,id,boot_estimate,first_seen,last_seen,last_uptime,boot_id,report_interval_seconds) VALUES('router',2000,1000,2000,2000,1000,'boot-a',10)");e!=nil{t.Fatal(e)}
 s:=old;s.Timestamp=time.Unix(2030,0);s.Uptime=1030;s.WANUptime=wanSeconds(10)
 observe:=func(id string){t.Helper();s.BootID=id;tx,e:=db.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback();if e=observeTelegramWANTx(ctx,tx,s);e!=nil{t.Fatal(e)};if e=tx.Commit();e!=nil{t.Fatal(e)}}
 observe("boot-b")
 var n int
 if e=db.QueryRow("SELECT COUNT(*) FROM telegram_deliveries").Scan(&n);e!=nil||n!=0{t.Fatal(n,e)}
 observe("boot-a");observe("boot-a")
 if e=db.QueryRow("SELECT COUNT(*) FROM telegram_deliveries WHERE kind='wan_reconnected'").Scan(&n);e!=nil||n!=1{t.Fatal(n,e)}
}
