package main

import (
 "context"
 "database/sql"
 "strings"
)

// Fixed window, not a sliding debounce: even a continuously changing
// address cannot postpone an update indefinitely. Only unsent rows before
// their first dispatch deadline may be changed.
const telegramIPMergeWindow int64=120

func mergePendingTelegramIPTx(ctx context.Context,tx *sql.Tx,node,kind,source string,now int64)(bool,error){
 incoming:=strings.Split(source,"|")
 if len(incoming)!=3{return false,nil}
 var id,deliveryID int64;var prev string
 e:=tx.QueryRowContext(ctx,`SELECT l.id,d.id,l.source FROM telegram_lifecycle l
 JOIN telegram_deliveries d ON d.event_id=l.id AND d.phase='lifecycle'
 JOIN telegram_settings s ON s.id=1 AND s.enabled=1 AND s.revision=d.revision
 WHERE l.node=? AND l.kind=? AND d.state='pending' AND d.attempts=0
 AND d.created<=? AND d.next_attempt>? AND d.created>?
 ORDER BY d.id DESC LIMIT 1`,node,kind,now,now,now-telegramIPMergeWindow).Scan(&id,&deliveryID,&prev)
 if e==sql.ErrNoRows{return false,nil};if e!=nil{return false,e}
 old:=strings.Split(prev,"|")
 // Never bridge a skipped event, disabled interval or maintenance gap.
 if len(old)!=3||old[2]!=incoming[1]{return false,nil}
 if old[1]==incoming[2]{
  _,e=tx.ExecContext(ctx,"UPDATE telegram_deliveries SET state='cancelled',finished=? WHERE id=? AND state='pending'",now,deliveryID)
  return e==nil,e
 }
 _,e=tx.ExecContext(ctx,"UPDATE telegram_lifecycle SET source=? WHERE id=?",old[0]+"|"+old[1]+"|"+incoming[2],id)
 return e==nil,e
}
