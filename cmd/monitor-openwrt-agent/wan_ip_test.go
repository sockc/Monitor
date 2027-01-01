package main

import (
 "encoding/json"
 "testing"
)

func TestWANAddressSelection(t *testing.T){
 parse:=func(raw string)wanAddressStatus{t.Helper();var s wanAddressStatus;if e:=json.Unmarshal([]byte(raw),&s);e!=nil{t.Fatal(e)};return s}
 wan:=parse(`{"up":true,"device":"eth1","l3_device":"pppoe-wan","ipv4-address":[{"address":"10.14.217.180"}],"ipv6-prefix":[{"address":"2408:8256:88a:91eb::","mask":64}]}`)
 wan6:=parse(`{"up":true,"l3_device":"pppoe-wan","ipv6-address":[{"address":"2408:8256:87a:3dec::9"},{"address":"2408:8256:87a:3dec::8","temporary":true},{"address":"2408:8256:87a:3dec::7","preferred":0},{"address":"fe80::1"}]}`)
 proxy:=parse(`{"up":true,"l3_device":"nikki","ipv4-address":[{"address":"8.8.8.8"}],"ipv6-address":[{"address":"2606:4700::1"}]}`)
 states:=[]wanAddressStatus{wan,wan6,proxy}
 if got:=selectWANAddress(states,"","",4);got!="10.14.217.180"{t.Fatal(got)}
 if got:=selectWANAddress(states,"","",6);got!="2408:8256:87a:3dec::9"{t.Fatal(got)}
 if got:=selectWANAddress([]wanAddressStatus{wan,proxy},"","",6);got!=""{t.Fatal("delegated prefix or proxy used",got)}
 if got:=selectWANAddress(states,"eth9","",4);got!=""{t.Fatal("override ignored",got)}
 if got:=selectWANAddress(states,"pppoe-wan","",6);got!="2408:8256:87a:3dec::9"{t.Fatal(got)}
 extra:=parse(`{"up":true,"l3_device":"pppoe-wan","ipv6-address":[{"address":"2408:8256:87a:3dec::1"},{"address":"2408:8256:87a:3dec::9"}]}`)
 if got:=selectWANAddress([]wanAddressStatus{extra},"","2408:8256:87a:3dec::9",6);got!="2408:8256:87a:3dec::9"{t.Fatal("stable address replaced",got)}
 if got:=selectWANAddress(nil,"","2408:8256:87a:3dec::9",6);got!=""{t.Fatal("stale address",got)}
 dhcp:=parse(`{"up":true,"device":"eth1","ipv4-address":[{"address":"100.64.1.2"},{"address":"8.8.4.4"}]}`)
 if got:=selectWANAddress([]wanAddressStatus{dhcp},"","100.64.1.2",4);got!="8.8.4.4"{t.Fatal("public WAN not preferred",got)}
 down:=parse(`{"up":false,"device":"eth1","ipv4-address":[{"address":"8.8.4.4"}]}`)
 if got:=selectWANAddress([]wanAddressStatus{down},"","",4);got!=""{t.Fatal("down interface",got)}
}

func TestWANPDIndependent(t *testing.T){
 var s wanAddressStatus
 if e:=json.Unmarshal([]byte(`{"up":true,"l3_device":"pppoe-wan","ipv6-address":[{"address":"2408:8256:1234:1::9"}],"ipv6-prefix":[{"address":"2408:8256:1234:3::","mask":64},{"address":"2408:8256:1234:2::","mask":64},{"address":"fd00::","mask":64},{"address":"2408:8256:1234:4::","mask":64,"valid":0}]}`),&s);e!=nil{t.Fatal(e)}
 want:="2408:8256:1234:2::/64,2408:8256:1234:3::/64"
 if got:=selectWANPD([]wanAddressStatus{s},"");got!=want{t.Fatal(got)}
 s.PD[0],s.PD[1]=s.PD[1],s.PD[0]
 if got:=selectWANPD([]wanAddressStatus{s},"");got!=want{t.Fatal(got)}
 if got:=selectWANPD([]wanAddressStatus{s},"eth9");got!=""{t.Fatal(got)}
}
