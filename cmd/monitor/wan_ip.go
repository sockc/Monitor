package main

import (
 "context"
 "database/sql"
 "strings"

 "github.com/sockc/Monitor/internal/wanip"
)

// Legacy Agents omit these fields. A netifd report must not put an egress
// address in the public fields: they must match an assigned public WAN IP.
func validWANIPSample(s Sample)bool{
 if s.WANIPSource==""{return s.WANIPv4==""&&s.WANIPv6==""&&s.WANIPv6PD==""}
 if s.WANIPSource!="netifd"||!strings.HasPrefix(strings.ToLower(s.OS),"openwrt"){return false}
 for _,v:=range []struct{family int;wan,public string}{{4,s.WANIPv4,s.PublicIPv4},{6,s.WANIPv6,s.PublicIPv6}}{
  if v.wan!=""{a,ok:=wanip.Address(v.wan,v.family);if !ok||a.String()!=v.wan{return false}}
  if wanip.Public(v.wan,v.family){if v.public!=v.wan{return false}}else if v.public!=""{return false}
 }
 if len(s.WANIPv6PD)>400{return false}
 if pd,ok:=wanip.CanonicalPD(s.WANIPv6PD);!ok||pd!=s.WANIPv6PD{return false}
 if s.PublicIP!=""||s.AutoLocation!=""||s.CountryCode!=""{
  if s.PublicIP==""||s.AutoLocation==""||s.PublicIP!=wanip.GeoIP(s.PublicIPv4,s.PublicIPv6){return false}
 }
 return true
}

func wanGeoSource(s Sample)string{
 if s.WANIPSource!="netifd"{return ""}
 if s.PublicIP!=""&&s.PublicIP==s.PublicIPv6{return "wan_ipv6"}
 if s.PublicIP!=""&&s.PublicIP==s.PublicIPv4{return "wan_ipv4"}
 return ""
}

func nodeGeoForSample(s Sample,g [4]string)([4]string,string){
 if s.WANIPSource=="netifd"{
  // Never present a pre-upgrade egress location as the WAN location.
  if g[3]!="wan_ipv4"&&g[3]!="wan_ipv6"{return [4]string{},"unknown"}
  if g[1]==""{return [4]string{},"unknown"}
  if g[0]!=wanip.GeoIP(s.PublicIPv4,s.PublicIPv6){return g,"wan_history"}
  return g,g[3]
 }
 if g[1]!=""{return g,"ip"};return g,"unknown"
}

// Called before the compact traffic baseline is replaced, even in lightweight
// storage mode. The first confirmed address after a source transition is a
// fresh baseline, not a change from the old (possibly proxied) egress address.
func resetTelegramIPSourceTx(ctx context.Context,tx *sql.Tx,s Sample)error{
 if s.WANIPSource==""&&!strings.HasPrefix(strings.ToLower(s.OS),"openwrt"){return nil}
 var previous string
 e:=tx.QueryRowContext(ctx,"SELECT COALESCE(json_extract(payload,'$.wan_ip_source'),'') FROM traffic_baseline WHERE name=?",s.Name).Scan(&previous)
 if e!=nil&&e!=sql.ErrNoRows{return e}
 if previous==s.WANIPSource{return nil}
 if _,e=tx.ExecContext(ctx,"DELETE FROM telegram_ip_state WHERE node=? AND kind IN ('ipv4_changed','ipv6_changed','ipv6_prefix_changed','wan_ipv4_changed','ipv6_pd_changed')",s.Name);e!=nil{return e}
 _,e=tx.ExecContext(ctx,"UPDATE telegram_deliveries SET state='cancelled',finished=? WHERE node=? AND phase='lifecycle' AND state='pending' AND kind IN ('ipv4_changed','ipv6_changed','ipv6_prefix_changed','wan_ipv4_changed','ipv6_pd_changed')",s.Timestamp.Unix(),s.Name)
 return e
}
