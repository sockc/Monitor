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
 if s.WANIPSource==""{return s.WANIPv4==""&&s.WANIPv6==""}
 if s.WANIPSource!="netifd"||!strings.HasPrefix(strings.ToLower(s.OS),"openwrt"){return false}
 for _,v:=range []struct{family int;wan,public string}{{4,s.WANIPv4,s.PublicIPv4},{6,s.WANIPv6,s.PublicIPv6}}{
  if v.wan!=""{a,ok:=wanip.Address(v.wan,v.family);if !ok||a.String()!=v.wan{return false}}
  if wanip.Public(v.wan,v.family){if v.public!=v.wan{return false}}else if v.public!=""{return false}
 }
 return true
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
 if _,e=tx.ExecContext(ctx,"DELETE FROM telegram_ip_state WHERE node=? AND kind IN ('ipv4_changed','ipv6_changed','ipv6_prefix_changed')",s.Name);e!=nil{return e}
 _,e=tx.ExecContext(ctx,"UPDATE telegram_deliveries SET state='cancelled',finished=? WHERE node=? AND phase='lifecycle' AND state='pending' AND kind IN ('ipv4_changed','ipv6_changed','ipv6_prefix_changed')",s.Timestamp.Unix(),s.Name)
 return e
}
