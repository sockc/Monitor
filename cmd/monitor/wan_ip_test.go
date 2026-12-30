package main

import (
 "context"
 "testing"
 "time"
)

func TestWANIPSampleValidation(t *testing.T){
 good:=Sample{OS:"OpenWrt 24.10",WANIPSource:"netifd",WANIPv4:"10.14.217.180",WANIPv6:"2408:8256:87a:3dec::9",PublicIPv6:"2408:8256:87a:3dec::9"}
 if !validWANIPSample(good)||!validWANIPSample(Sample{OS:"Linux",PublicIPv4:"8.8.8.8"}){t.Fatal("valid report rejected")}
 bad:=good;bad.PublicIPv4="8.8.8.8";if validWANIPSample(bad){t.Fatal("proxy accepted")}
 bad=good;bad.WANIPv4="100.64.0.1";bad.PublicIPv4=bad.WANIPv4;if validWANIPSample(bad){t.Fatal("CGNAT accepted as public")}
 bad=good;bad.PublicIPv6="2606:4700::1";if validWANIPSample(bad){t.Fatal("mismatched IPv6")}
 bad=good;bad.WANIPSource="";if validWANIPSample(bad){t.Fatal("unlabelled WAN data")}
 bad=good;bad.OS="Linux";if validWANIPSample(bad){t.Fatal("unexpected source")}
}
func TestWANIPSourceMigration(t *testing.T){
 db:=testUptimeDB(t);ctx:=context.Background()
 if _,e:=db.Exec("INSERT INTO telegram_settings VALUES(1,1,'test','123',1);UPDATE telegram_network_settings SET ipv4=1,ipv6_mode='prefix'");e!=nil{t.Fatal(e)}
 ts:=int64(1000)
 report:=func(s Sample){
  t.Helper();ts+=10;s.Name="router";s.OS="OpenWrt";s.Timestamp=time.Unix(ts,0);s.Uptime=uint64(ts)
  if !validWANIPSample(s){t.Fatal("fixture invalid",s)}
  if a,w,e:=ingestWithPolicy(ctx,db,s,"secret","secret",false,false);e!=nil||!a||!w{t.Fatal(a,w,e)}
 }
 count:=func(state string,want int){t.Helper();var n int;if e:=db.QueryRow("SELECT COUNT(*) FROM telegram_deliveries WHERE state=? AND kind IN ('ipv4_changed','ipv6_prefix_changed')",state).Scan(&n);e!=nil||n!=want{t.Fatal(state,n,want,e)}}
 for i:=0;i<3;i++{report(Sample{PublicIPv4:"8.8.8.8",PublicIPv6:"2606:4700:1:1::1"})}
 for i:=0;i<3;i++{report(Sample{PublicIPv4:"1.1.1.1",PublicIPv6:"2606:4700:1:1::1"})}
 count("pending",1)
 // Upgrade with CGNAT and a different real IPv6: cancel stale egress
 // notification, do not notify for the initial address of the new source.
 real:=Sample{WANIPSource:"netifd",WANIPv4:"10.14.217.180",WANIPv6:"2408:8256:87a:3dec::9",PublicIPv6:"2408:8256:87a:3dec::9"}
 for i:=0;i<3;i++{report(real)}
 count("pending",0);count("cancelled",1)
 real.WANIPv6="2408:8256:87a:3dec::a";real.PublicIPv6=real.WANIPv6
 for i:=0;i<3;i++{report(real)};count("pending",0)
 real.WANIPv6="2408:8256:87a:3ded::9";real.PublicIPv6=real.WANIPv6
 for i:=0;i<3;i++{report(real)};count("pending",1)
}
