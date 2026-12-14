package main

import "testing"

func TestWANRedialTrafficDelta(t *testing.T) {
 before, after := uint64(900), uint64(5)
 old := Sample{Uptime:1000,WANInterface:"pppoe-wan",WANUptime:&before,RxBytes:100,TxBytes:200}
 current := Sample{Uptime:1010,WANInterface:"pppoe-wan",WANUptime:&after,RxBytes:500,TxBytes:600}
 if _,_,ok:=trafficDelta(old,current,10);ok {t.Fatal("redial counted as traffic")}
 current.WANUptime=nil
 if rx,tx,ok:=trafficDelta(old,current,10);!ok||rx!=400||tx!=400 {t.Fatal("legacy compatibility lost")}
 after=910;current.WANUptime=&after
 if rx,tx,ok:=trafficDelta(old,current,10);!ok||rx!=400||tx!=400 {t.Fatal("normal traffic lost")}
}
