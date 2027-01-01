package main

import (
 "context"
 "database/sql"
 "errors"
 "time"
)

// A separate optional channel keeps secrets out of the existing alert JSON.
// Pending deliveries reference a configuration revision, not a copied token.
func telegramSchema(db *sql.DB)error{
 for _,q:=range []string{
  "CREATE TABLE IF NOT EXISTS telegram_settings (id INTEGER PRIMARY KEY CHECK(id=1), enabled INTEGER NOT NULL, token TEXT NOT NULL, chat_id TEXT NOT NULL, revision INTEGER NOT NULL)",
  "CREATE TABLE IF NOT EXISTS telegram_deliveries (id INTEGER PRIMARY KEY AUTOINCREMENT, event_id INTEGER NOT NULL, node TEXT NOT NULL, kind TEXT NOT NULL, phase TEXT NOT NULL, revision INTEGER NOT NULL, created INTEGER NOT NULL, next_attempt INTEGER NOT NULL, attempts INTEGER NOT NULL DEFAULT 0, state TEXT NOT NULL DEFAULT 'pending', http_status INTEGER NOT NULL DEFAULT 0, finished INTEGER NOT NULL DEFAULT 0, UNIQUE(event_id,phase,revision))",
  "CREATE TABLE IF NOT EXISTS telegram_lifecycle (id INTEGER PRIMARY KEY AUTOINCREMENT,node TEXT NOT NULL,kind TEXT NOT NULL,source TEXT NOT NULL,created INTEGER NOT NULL,UNIQUE(node,kind,source))",
  "CREATE TABLE IF NOT EXISTS telegram_network_settings(id INTEGER PRIMARY KEY CHECK(id=1),ipv4 INTEGER NOT NULL DEFAULT 0,ipv6_mode TEXT NOT NULL DEFAULT 'off',wan INTEGER NOT NULL DEFAULT 0)",
  "INSERT OR IGNORE INTO telegram_network_settings(id) VALUES(1)",
  "CREATE TABLE IF NOT EXISTS telegram_ip_state(node TEXT NOT NULL,kind TEXT NOT NULL,stable TEXT NOT NULL,candidate TEXT NOT NULL,observations INTEGER NOT NULL,PRIMARY KEY(node,kind))",
  "CREATE INDEX IF NOT EXISTS telegram_deliveries_due ON telegram_deliveries(state,next_attempt,id)",
 }{if _,e:=db.Exec(q);e!=nil{return e}}
 rows,e:=db.Query("PRAGMA table_info(telegram_network_settings)");if e!=nil{return e}
 cols:=map[string]bool{}
 for rows.Next(){var cid,nn,pk int;var name,typ string;var def sql.NullString;if e=rows.Scan(&cid,&name,&typ,&nn,&def,&pk);e!=nil{rows.Close();return e};cols[name]=true}
 e=rows.Err();rows.Close();if e!=nil{return e}
 for _,col:=range []string{"wan_ipv4","ipv6_pd"}{if !cols[col]{if _,e=db.Exec("ALTER TABLE telegram_network_settings ADD COLUMN "+col+" INTEGER NOT NULL DEFAULT 0");e!=nil{return e}}}
 return nil
}

func readTelegramSettings(ctx context.Context,db *sql.DB)(telegramConfig,int64,error){
 var c telegramConfig;var rev int64
 e:=db.QueryRowContext(ctx,"SELECT enabled,token,chat_id,revision FROM telegram_settings WHERE id=1").Scan(&c.Enabled,&c.Token,&c.ChatID,&rev)
 if errors.Is(e,sql.ErrNoRows){return c,0,nil};return c,rev,e
}

// Call in the same transaction as the alert transition. A bounded queue
// avoids unbounded disk usage during prolonged notification outages.
func enqueueTelegramTx(ctx context.Context,tx *sql.Tx,eventID int64,node,kind,phase string,now int64)error{
 if eventID<=0||(phase!="firing"&&phase!="resolved"){return errors.New("invalid telegram event")}
 _,e:=tx.ExecContext(ctx,`INSERT INTO telegram_deliveries(event_id,node,kind,phase,revision,created,next_attempt,state,finished)
 SELECT ?,?,?,?,revision,?,?,
 CASE WHEN (SELECT COUNT(*) FROM telegram_deliveries WHERE state='pending')>=1000 THEN 'dropped' ELSE 'pending' END,
 CASE WHEN (SELECT COUNT(*) FROM telegram_deliveries WHERE state='pending')>=1000 THEN ? ELSE 0 END
 FROM telegram_settings WHERE id=1 AND enabled=1
 ON CONFLICT(event_id,phase,revision) DO NOTHING`,eventID,node,kind,phase,now,now,now)
 return e
}

type telegramDelivery struct{
 ID,EventID,Revision,Created int64
 Node,Kind,Phase string
 Attempts int
}

func nextTelegramDelivery(ctx context.Context,db *sql.DB,now int64)(telegramDelivery,bool,error){
 var d telegramDelivery
 e:=db.QueryRowContext(ctx,`SELECT id,event_id,node,kind,phase,revision,created,attempts FROM telegram_deliveries
 WHERE state='pending' AND next_attempt<=?
 AND (phase<>'resolved' OR NOT EXISTS (SELECT 1 FROM telegram_deliveries f WHERE f.event_id=telegram_deliveries.event_id AND f.revision=telegram_deliveries.revision AND f.phase='firing' AND f.state='pending'))
 ORDER BY next_attempt,id LIMIT 1`,now).Scan(&d.ID,&d.EventID,&d.Node,&d.Kind,&d.Phase,&d.Revision,&d.Created,&d.Attempts)
 if errors.Is(e,sql.ErrNoRows){return d,false,nil};return d,e==nil,e
}

func finishTelegramDelivery(ctx context.Context,db *sql.DB,d telegramDelivery,r telegramResult,now int64)error{
 state:="failed";next:=now;finished:=now
 if r.Delivered{state="sent"}else if r.Retry&&d.Attempts<5&&now-d.Created<86400{
  state="pending";finished=0
  delay:=time.Duration(15<<d.Attempts)*time.Second
  if r.RetryAfter>delay{delay=r.RetryAfter}
  next=now+int64(delay/time.Second)
  if next>=d.Created+86400{state="failed";finished=now;next=now}
 }
 _,e:=db.ExecContext(ctx,"UPDATE telegram_deliveries SET state=?,attempts=attempts+1,next_attempt=?,http_status=?,finished=? WHERE id=? AND state='pending' AND attempts=?",state,next,r.Code,finished,d.ID,d.Attempts)
 return e
}

func pruneTelegramDeliveries(ctx context.Context,db *sql.DB,now int64)error{
 _,e:=db.ExecContext(ctx,"UPDATE telegram_deliveries SET state='cancelled',finished=? WHERE state='pending' AND created<=?",now,now-86400)
 if e!=nil{return e}
 _,e=db.ExecContext(ctx,`DELETE FROM telegram_deliveries WHERE state<>'pending' AND (finished<? OR id NOT IN (SELECT id FROM telegram_deliveries WHERE state<>'pending' ORDER BY id DESC LIMIT 1000))`,now-30*86400)
 if e!=nil{return e}
 _,e=db.ExecContext(ctx,"DELETE FROM telegram_lifecycle WHERE created<? AND id NOT IN (SELECT event_id FROM telegram_deliveries WHERE phase='lifecycle')",now-30*86400)
 return e
}
