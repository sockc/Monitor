package main

import (
 "context"
 "database/sql"
 "net/netip"
 "strconv"
)

// Confirm three consecutive valid samples. Unknown values interrupt a
// candidate but never erase the last confirmed address. State is bounded to
// one row per node and address mode, and unchanged reports do not write it.
func isTelegramIPKind(kind string)bool{return kind=="ipv4_changed"||kind=="ipv6_changed"||kind=="ipv6_prefix_changed"}

func canonicalTelegramIP(raw string,family int)string{
 if !validIPFamily(raw,family){return ""}
 a,e:=netip.ParseAddr(raw);if e!=nil||a.Zone()!=""{return ""}
 return a.Unmap().String()
}
func observeTelegramIPsTx(ctx context.Context,tx *sql.Tx,s Sample)error{
 v4:=canonicalTelegramIP(s.PublicIPv4,4)
 v6:=canonicalTelegramIP(s.PublicIPv6,6)
 prefix:=""
 if v6!=""{a,e:=netip.ParseAddr(v6);if e==nil{prefix=netip.PrefixFrom(a,64).Masked().String()}}
 for _,v:=range []struct{kind,value string}{{"ipv4_changed",v4},{"ipv6_changed",v6},{"ipv6_prefix_changed",prefix}}{
  if e:=observeTelegramIPTx(ctx,tx,s.Name,v.kind,v.value,s.Timestamp.Unix());e!=nil{return e}
 }
 return nil
}
func observeTelegramIPTx(ctx context.Context,tx *sql.Tx,node,kind,value string,now int64)error{
 var stable,candidate string;var n int
 e:=tx.QueryRowContext(ctx,"SELECT stable,candidate,observations FROM telegram_ip_state WHERE node=? AND kind=?",node,kind).Scan(&stable,&candidate,&n)
 if e==sql.ErrNoRows{
  if value==""{return nil}
  _,e=tx.ExecContext(ctx,"INSERT INTO telegram_ip_state(node,kind,stable,candidate,observations) VALUES(?,?,'',?,1)",node,kind,value);return e
 }
 if e!=nil{return e}
 if value==""||value==stable{
  if candidate==""&&n==0{return nil}
  _,e=tx.ExecContext(ctx,"UPDATE telegram_ip_state SET candidate='',observations=0 WHERE node=? AND kind=?",node,kind);return e
 }
 if value!=candidate{candidate=value;n=1}else{n++}
 if n<3{
  _,e=tx.ExecContext(ctx,"UPDATE telegram_ip_state SET candidate=?,observations=? WHERE node=? AND kind=?",candidate,n,node,kind);return e
 }
 if _,e=tx.ExecContext(ctx,"UPDATE telegram_ip_state SET stable=?,candidate='',observations=0 WHERE node=? AND kind=?",value,node,kind);e!=nil{return e}
 if stable==""{return nil} // first confirmed address is only a baseline
 var ipv4 bool;var mode string
 if e=tx.QueryRowContext(ctx,"SELECT ipv4,ipv6_mode FROM telegram_network_settings WHERE id=1").Scan(&ipv4,&mode);e!=nil{return e}
 enabled:=kind=="ipv4_changed"&&ipv4||kind=="ipv6_changed"&&mode=="address"||kind=="ipv6_prefix_changed"&&mode=="prefix"
 if !enabled{return nil}
 return enqueueLifecycleTelegramTx(ctx,tx,node,kind,strconv.FormatInt(now,10)+"|"+stable+"|"+value,now)
}
