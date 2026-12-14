package main

import("strings";"testing")

func TestTelegramAlertChineseLabels(t *testing.T){
 for _,kind:=range []string{"offline","cpu","memory","disk","network","quota_80","quota_90","quota_100","expiry_30","expiry_15","expiry_7","expiry_overdue","storage_low"}{
  firing:=telegramAlertKindLabel(kind,"firing")
  resolved:=telegramAlertKindLabel(kind,"resolved")
  if firing=="监控事件"||firing==kind||resolved==firing||strings.Contains(resolved,kind){t.Fatal(kind,firing,resolved)}
 }
 if telegramAlertKindLabel("offline","resolved")!="节点恢复在线"{t.Fatal("offline recovery")}
 if telegramAlertPhaseLabel("firing")!="告警"||telegramAlertPhaseLabel("resolved")!="恢复通知"{t.Fatal("phase localization")}
 if telegramAlertKindLabel("unknown","firing")!="监控事件"{t.Fatal("unknown label")}
}
