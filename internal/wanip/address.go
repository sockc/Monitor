// Package wanip classifies addresses assigned to a WAN interface. It does
// not infer Internet reachability or perform external IP discovery.
package wanip

import "net/netip"

var excluded4 = []netip.Prefix{
 netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
 netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
 netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("198.18.0.0/15"),
 netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"),
 netip.MustParsePrefix("240.0.0.0/4"),
}
var global6 = netip.MustParsePrefix("2000::/3")
var excluded6 = []netip.Prefix{netip.MustParsePrefix("2001:db8::/32"),netip.MustParsePrefix("3fff::/20"),netip.MustParsePrefix("2001::/23")}

// Address accepts assigned unicast addresses, including private and CGNAT,
// but excludes loopback, link-local, mapped addresses and multicast.
func Address(raw string, family int) (netip.Addr,bool) {
 a,e:=netip.ParseAddr(raw)
 if e!=nil||a.Zone()!=""||a.Is4In6()||!a.IsGlobalUnicast()||(family==4&&!a.Is4())||(family==6&&!a.Is6())||(family!=4&&family!=6){return netip.Addr{},false}
 return a,true
}
func Public(raw string,family int)bool{
 a,ok:=Address(raw,family);if !ok||a.IsPrivate(){return false}
 ranges:=excluded4
 if family==6{if !global6.Contains(a){return false};ranges=excluded6}
 for _,p:=range ranges{if p.Contains(a){return false}}
 return true
}
