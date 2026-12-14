package main

import (
 "context"
 "database/sql"
 "fmt"
 "log"
 "net/http"
 "strings"
 "time"
)

// One worker per server, no network requests inside database transactions.
func runTelegramQueue(ctx context.Context,db *sql.DB){
 client:=telegramClient();defer client.CloseIdleConnections()
 ticker:=time.NewTicker(3*time.Second);defer ticker.Stop()
 var nextSend time.Time
 var nextPrune time.Time
 for{
  select{case <-ctx.Done():return;case now:=<-ticker.C:
   if !now.Before(nextPrune){
    if e:=pruneTelegramDeliveries(ctx,db,now.Unix());e!=nil&&ctx.Err()==nil{log.Print("telegram cleanup failed")}
    nextPrune=now.Add(time.Hour)
   }
   if now.Before(nextSend){continue}
   delay,e:=processTelegramDelivery(ctx,db,client,now)
   if e!=nil&&ctx.Err()==nil{log.Print("telegram queue operation failed")}
   if delay>0{nextSend=time.Now().Add(delay)}
  }
 }
}

func cancelTelegramDelivery(ctx context.Context,db *sql.DB,d telegramDelivery,now int64)error{
 _,e:=db.ExecContext(ctx,"UPDATE telegram_deliveries SET state='cancelled',finished=? WHERE id=? AND state='pending'",now,d.ID)
 return e
}

func processTelegramDelivery(ctx context.Context,db *sql.DB,client *http.Client,now time.Time)(time.Duration,error){
 d,ok,e:=nextTelegramDelivery(ctx,db,now.Unix());if e!=nil||!ok{return 0,e}
 c,rev,e:=readTelegramSettings(ctx,db);if e!=nil{return 0,e}
 if !c.Enabled||rev!=d.Revision||now.Unix()-d.Created>=86400{
  return 0,cancelTelegramDelivery(ctx,db,d,now.Unix())
 }
 // A removed or rebound node must not deliver an obsolete event.
 if d.Phase!="test"{
 var exists int
 if d.Phase=="lifecycle"{
 e=db.QueryRowContext(ctx,"SELECT COUNT(*) FROM telegram_lifecycle a WHERE a.id=? AND a.node=? AND NOT EXISTS (SELECT 1 FROM agent_tokens t WHERE t.name=a.node AND t.hash='REVOKED')",d.EventID,d.Node).Scan(&exists)
 }else{
 e=db.QueryRowContext(ctx,"SELECT COUNT(*) FROM alert_events a WHERE a.id=? AND a.node=? AND NOT EXISTS (SELECT 1 FROM agent_tokens t WHERE t.name=a.node AND t.hash='REVOKED')",d.EventID,d.Node).Scan(&exists)
 }
 if e!=nil{return 0,e};if exists==0{return 0,cancelTelegramDelivery(ctx,db,d,now.Unix())}
 policies,e:=readManagementPolicies(ctx,db);if e!=nil{return 0,e}
 kind:=d.Kind;if d.Phase=="lifecycle"{kind="offline"}
 if policies[d.Node].paused(kind,now){
  return 0,cancelTelegramDelivery(ctx,db,d,now.Unix())
 }
 }
 if isTelegramIPKind(d.Kind)||d.Kind=="wan_reconnected"{
  network,e:=readTelegramNetworkSettings(ctx,db);if e!=nil{return 0,e}
  if !network.allows(d.Kind){return 0,cancelTelegramDelivery(ctx,db,d,now.Unix())}
 }
 // Recheck the revision before dispatch; already in-flight HTTP cannot be recalled.
 current,currentRev,e:=readTelegramSettings(ctx,db);if e!=nil{return 0,e}
 if !current.Enabled||currentRev!=rev{return 0,cancelTelegramDelivery(ctx,db,d,now.Unix())}
 name:=d.Node
 if d.Phase!="test"{
  name,e=readTelegramNodeName(ctx,db,d.Node);if e!=nil{return 0,e}
 }
 msg:=fmt.Sprintf("Monitor | %s\n节点: %s\n事件: %s\n时间: %s",telegramAlertPhaseLabel(d.Phase),name,telegramAlertKindLabel(d.Kind,d.Phase),time.Unix(d.Created,0).UTC().Format(time.RFC3339))
 if d.Phase=="lifecycle"{msg=fmt.Sprintf("Monitor | %s\n节点: %s\n时间: %s",lifecycleTelegramLabel(d.Kind),name,time.Unix(d.Created,0).UTC().Format(time.RFC3339))}
 if isTelegramIPKind(d.Kind)&&d.Phase=="lifecycle"{
  var source string
  if e=db.QueryRowContext(ctx,"SELECT source FROM telegram_lifecycle WHERE id=? AND node=?",d.EventID,d.Node).Scan(&source);e!=nil{
   if e==sql.ErrNoRows{return 0,cancelTelegramDelivery(ctx,db,d,now.Unix())};return 0,e
  }
  values:=strings.Split(source,"|")
  if len(values)!=3{return 0,cancelTelegramDelivery(ctx,db,d,now.Unix())}
  msg=fmt.Sprintf("Monitor | %s\n节点: %s\n原地址: %s\n新地址: %s\n时间: %s",lifecycleTelegramLabel(d.Kind),name,values[1],values[2],time.Unix(d.Created,0).UTC().Format(time.RFC3339))
 }
 if d.Phase=="test"{msg="Monitor | Telegram 测试通知"}
 r:=sendTelegram(ctx,client,current,msg)
 if ctx.Err()!=nil{return 0,ctx.Err()}
 delay:=3*time.Second;if r.RetryAfter>delay{delay=r.RetryAfter}
 return delay,finishTelegramDelivery(ctx,db,d,r,time.Now().Unix())
}
