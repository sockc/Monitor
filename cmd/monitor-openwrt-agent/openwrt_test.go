package main

import (
 "strings"
 "testing"
 "time"
)

func TestNetifdWAN(t *testing.T) {
 tests:=[]struct{input,device string;ok bool}{
  {`{"up":true,"device":"eth0.2","l3_device":"pppoe-wan"}`,"pppoe-wan",true},
  {`{"up":true,"device":"eth0.2"}`,"eth0.2",true},
  {`{"up":false,"device":"eth0"}`,"",false},
  {`{"up":true,"l3_device":"../../etc/passwd"}`,"",false},
 }
 for _,tc:=range tests {device,ok:=parseIfStatus([]byte(tc.input));if device!=tc.device||ok!=tc.ok {t.Errorf("parse %q got %q %v, want %q %v",tc.input,device,ok,tc.device,tc.ok)}}
}
func TestDefaultRouteSkipsTUN(t *testing.T) {
 raw:="Iface Destination Gateway Flags RefCnt Use Metric Mask MTU Window IRTT\n"+
  "tun0 00000000 0100000A 0003 0 0 0 00000000 0 0 0\n"+
  "pppoe-wan 00000000 0100000A 0003 0 0 100 00000000 0 0 0\n"
 if got:=fallbackDefaultWAN(raw);got!="pppoe-wan"{t.Fatalf("got %q",got)}
 if got:=fallbackDefaultWAN(strings.Replace(raw,"pppoe-wan","wg0",1));got!=""{t.Fatalf("tunnel used %q",got)}
}
func TestTemperatureParsing(t *testing.T){
 for _,tt:=range []struct{raw string;want float64;valid bool}{
  {"53456\n",53.456,true},{"42",42,true},{"-10",-10,false},{"400000",400,false},{"bad",0,false},{"NaN",0,false},{"+Inf",0,false},{"-Inf",0,false},
 } {v,ok:=parseTemp(tt.raw);if ok!=tt.valid||(ok&&v!=tt.want){t.Errorf("input=%q got=%v %v",tt.raw,v,ok)}}
}

func TestLANNeighborCount(t *testing.T){
 raw:="IP address HW type Flags HW address Mask Device\n192.168.1.2 0x1 0x2 aa:bb:cc:dd:ee:ff * br-lan\n192.168.1.3 0x1 0x2 aa:bb:cc:dd:ee:ff * br-lan\n192.168.1.4 0x1 0x0 00:00:00:00:00:00 * br-lan\n192.168.2.2 0x1 0x2 11:22:33:44:55:66 * eth1\n"
 if n:=countLANNeighbors(raw,"br-lan");n!=1{t.Fatalf("neighbors=%d",n)}
 for _,name:=range []string{".","..","unavailable","lo","../x"}{if validNetworkDevice(name){t.Errorf("invalid device accepted %q",name)}}
}

func TestEstimatedWANUptime(t *testing.T){
 now:=time.Unix(1000,0); base:=uint64(42)
 got:=estimatedWANUptime(&base,now,now.Add(10*time.Second))
 if got==nil||*got!=52||base!=42{t.Fatal("cached uptime incorrect")}
 if estimatedWANUptime(nil,now,now)!=nil||estimatedWANUptime(&base,now,now.Add(-time.Second))!=nil||estimatedWANUptime(&base,now,now.Add(61*time.Second))!=nil{t.Fatal("invalid estimate accepted")}
 max:=^uint64(0);if estimatedWANUptime(&max,now,now.Add(time.Second))!=nil{t.Fatal("overflow")}
}
func TestWANCacheInvalidation(t *testing.T){
 deadline:=time.Now().Add(10*time.Second);base:=uint64(42)
 c:=wanCache{device:"pppoe-wan",uptime:&base,next:deadline}
 c.invalidate()
 if c.device!=""||c.uptime!=nil||!c.next.Equal(deadline){t.Fatal("invalidation lost retry deadline or retained stale data")}
}
