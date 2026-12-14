package main

// Presentation only: keep the original event keys and phases in storage,
// delivery deduplication and Webhook payloads.
func telegramAlertPhaseLabel(phase string)string{
 switch phase{
 case "firing":return "告警"
 case "resolved":return "恢复通知"
 default:return "事件通知"
 }
}
func telegramAlertKindLabel(kind,phase string)string{
 label:=""
 switch kind{
 case "offline":
  if phase=="resolved"{return "节点恢复在线"}
  return "节点离线"
 case "cpu":label="CPU 使用率过高"
 case "memory":label="内存使用率过高"
 case "disk":label="磁盘使用率过高"
 case "network":label="Monitor TCP 连接不稳定"
 case "quota_80":label="流量达到额度的 80%"
 case "quota_90":label="流量达到额度的 90%"
 case "quota_100":label="流量达到额度的 100%"
 case "expiry_30":label="30 天内到期"
 case "expiry_15":label="15 天内到期"
 case "expiry_7":label="7 天内到期"
 case "expiry_overdue":label="服务器已到期"
 case "storage_low":label="Server 磁盘空间不足"
 default:label="监控事件"
 }
 if phase=="resolved"{return label+"（告警已解除）"}
 return label
}
