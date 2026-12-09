//go:build linux

package main
import "testing"
func TestLinuxDefaultRoute(t *testing.T){
 raw:="Iface Destination Gateway Flags RefCnt Use Metric Mask\neth0 00000000 01000000 0003 0 0 100 00000000\neth1 00000000 01000000 0003 0 0 20 00000000\ndocker0 00000000 0 0000 0 0 0 00000000"
 if got:=linuxDefaultIPv4(raw);got!="eth1"{t.Fatal(got)}
 raw6:="00000000000000000000000000000000 00 00000000000000000000000000000000 00 fe800000000000000000000000000001 00000020 00000000 00000000 00000003 eth6"
 if got:=linuxDefaultIPv6(raw6);got!="eth6"{t.Fatal(got)}
 rx,tx,ok:=linuxInterfaceCounters("eth1: 12 0 0 0 0 0 0 0 34 0 0 0 0 0 0 0\ndocker0: 99 0 0 0 0 0 0 0 99 0 0 0 0 0 0 0","eth1")
 if !ok||rx!=12||tx!=34{t.Fatalf("%d %d %v",rx,tx,ok)}
}
