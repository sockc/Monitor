package main

import (
 "context"
 "database/sql"
)

type telegramNetworkSettings struct {
 IPv4 bool `json:"ipv4"`
 IPv6Mode string `json:"ipv6_mode"`
 WAN bool `json:"wan"`
 WANIPv4 bool `json:"wan_ipv4"`
 IPv6PD bool `json:"ipv6_pd"`
}
func validTelegramNetworkSettings(v telegramNetworkSettings)bool{return v.IPv6Mode=="off"||v.IPv6Mode=="address"||v.IPv6Mode=="prefix"}
func (v telegramNetworkSettings) allows(kind string)bool{
 switch kind{
 case "ipv4_changed":return v.IPv4
 case "ipv6_changed":return v.IPv6Mode=="address"
 case "ipv6_prefix_changed":return v.IPv6Mode=="prefix"
 case "wan_ipv4_changed":return v.WANIPv4
 case "ipv6_pd_changed":return v.IPv6PD
 case "wan_reconnected":return v.WAN
 };return false
}
func readTelegramNetworkSettings(ctx context.Context,db *sql.DB)(telegramNetworkSettings,error){
 var v telegramNetworkSettings
 e:=db.QueryRowContext(ctx,"SELECT ipv4,ipv6_mode,wan,wan_ipv4,ipv6_pd FROM telegram_network_settings WHERE id=1").Scan(&v.IPv4,&v.IPv6Mode,&v.WAN,&v.WANIPv4,&v.IPv6PD)
 return v,e
}
