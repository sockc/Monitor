package main

import (
 "context"
 "database/sql"
)

func lifecycleTelegramLabel(kind string)string{
 switch kind{
 case "ipv4_changed":return "公网 IPv4 变化"
 case "ipv6_changed":return "公网 IPv6 地址变化"
 case "ipv6_prefix_changed":return "公网 IPv6 /64 前缀变化"
 case "wan_ipv4_changed":return "OpenWrt WAN IPv4 变化"
 case "ipv6_pd_changed":return "OpenWrt IPv6-PD 变化"
 case "wan_reconnected":return "OpenWrt WAN 重新连接"
 case "reboot":return "检测到节点重启"
 case "upgrade_succeeded":return "Agent 升级成功"
 case "upgrade_failed":return "Agent 升级失败"
 case "upgrade_rolled_back":return "Agent 升级已回滚"
 };return "节点事件"
}

// The lifecycle source has its own ID namespace. It never creates a fake
// active alert. Source and delivery are committed with the original event.
func enqueueLifecycleTelegramTx(ctx context.Context,tx *sql.Tx,node,kind,source string,now int64)error{
 var enabled int
 if e:=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM telegram_settings WHERE id=1 AND enabled=1)").Scan(&enabled);e!=nil{return e}
 if enabled==0{return nil}
 due:=now
 if isTelegramIPKind(kind)||kind=="wan_reconnected"{
  var maintenance bool
  if e:=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM node_alert_policy WHERE name=? AND maintenance_until>?)",node,now).Scan(&maintenance);e!=nil{return e}
  if maintenance{return nil}
 }
 if isTelegramIPKind(kind){
  merged,e:=mergePendingTelegramIPTx(ctx,tx,node,kind,source,now);if e!=nil||merged{return e}
  due=now+telegramIPMergeWindow
 }
 result,e:=tx.ExecContext(ctx,"INSERT INTO telegram_lifecycle(node,kind,source,created) VALUES(?,?,?,?) ON CONFLICT(node,kind,source) DO NOTHING",node,kind,source,now);if e!=nil{return e}
 n,e:=result.RowsAffected();if e!=nil||n==0{return e}
 id,e:=result.LastInsertId();if e!=nil{return e}
 _,e=tx.ExecContext(ctx,`INSERT INTO telegram_deliveries(event_id,node,kind,phase,revision,created,next_attempt,state,finished)
 SELECT ?,?,?,'lifecycle',revision,?,?,
 CASE WHEN (SELECT COUNT(*) FROM telegram_deliveries WHERE state='pending')>=1000 THEN 'dropped' ELSE 'pending' END,
 CASE WHEN (SELECT COUNT(*) FROM telegram_deliveries WHERE state='pending')>=1000 THEN ? ELSE 0 END
 FROM telegram_settings WHERE id=1 AND enabled=1`,id,node,kind,now,due,now)
 return e
}
