package main

import("context";"database/sql";"time";"fmt";"log")

// UTC daily totals already exist. Only discard complete old quarter-day groups
// if their sums match the durable daily row exactly. Never touch current-month
// buckets, and never invent totals for an inconsistent historical day.
func archiveOldTraffic(ctx context.Context,db *sql.DB,now time.Time)error{
 cutoff:=now.UTC().Truncate(24*time.Hour).AddDate(0,0,-90).Unix()
 var cursor int64=0
 for {
  var first int64
  e:=db.QueryRowContext(ctx,"SELECT ts FROM traffic_quarter WHERE ts>=? AND ts<? ORDER BY ts LIMIT 1",cursor,cutoff).Scan(&first)
  if e==sql.ErrNoRows{return nil};if e!=nil{return e}
  day:=first/86400*86400
  // Limit the grouping to one UTC day; do not repeatedly scan years of rows.
  var last string
  for{
  tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e}
  var node string;var rx,txBytes int64
  e=tx.QueryRowContext(ctx,"SELECT name,SUM(rx),SUM(tx) FROM traffic_quarter WHERE ts>=? AND ts<? AND name>? GROUP BY name ORDER BY name LIMIT 1",day,day+86400,last).Scan(&node,&rx,&txBytes)
  if e==sql.ErrNoRows{tx.Rollback();break};if e!=nil{tx.Rollback();return e}
  var a,b int64
  e=tx.QueryRowContext(ctx,"SELECT rx,tx FROM traffic_daily WHERE name=? AND day=?",node,time.Unix(day,0).UTC().Format("2006-01-02")).Scan(&a,&b)
  if e!=nil&&e!=sql.ErrNoRows{tx.Rollback();return e}
  if e==nil&&a==rx&&b==txBytes{
   if _,e=tx.ExecContext(ctx,"DELETE FROM traffic_quarter WHERE name=? AND ts>=? AND ts<?",node,day,day+86400);e!=nil{tx.Rollback();return e}
  }else{log.Printf("traffic retention preserved unmatched daily group: %s %s",node,time.Unix(day,0).UTC().Format("2006-01-02"))}
  if e=tx.Commit();e!=nil{return e}
  last=node
  timer:=time.NewTimer(2*time.Millisecond);select{case <-ctx.Done():timer.Stop();return ctx.Err();case <-timer.C:}
  }
  cursor=day+86400
 }
}
// Resolved details older than 180 days become monthly counts. Active alerts
// are never archived. Each insert+delete batch is atomic and retry-safe.
func archiveOldAlerts(ctx context.Context,db *sql.DB,now time.Time)error{
 cutoff:=now.AddDate(0,0,-180).Unix()
 for {
  tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e}
  _,e=tx.ExecContext(ctx,"CREATE TEMP TABLE IF NOT EXISTS archive_alert_ids(id INTEGER PRIMARY KEY)");if e!=nil{tx.Rollback();return e}
  if _,e=tx.ExecContext(ctx,"DELETE FROM archive_alert_ids");e!=nil{tx.Rollback();return e}
  r,e:=tx.ExecContext(ctx,"INSERT INTO archive_alert_ids SELECT id FROM alert_events WHERE end>0 AND end<? AND strftime('%Y-%m',start,'unixepoch') IS NOT NULL ORDER BY end LIMIT 1000",cutoff);if e!=nil{tx.Rollback();return e}
  n,e:=r.RowsAffected();if e!=nil{tx.Rollback();return e}
  if n==0{tx.Rollback();return nil}
  if _,e=tx.ExecContext(ctx,`INSERT INTO alert_monthly(name,month,kind,count) SELECT node,strftime('%Y-%m',start,'unixepoch'),kind,COUNT(*) FROM alert_events WHERE id IN (SELECT id FROM archive_alert_ids) AND strftime('%Y-%m',start,'unixepoch') IS NOT NULL GROUP BY node,strftime('%Y-%m',start,'unixepoch'),kind ON CONFLICT(name,month,kind) DO UPDATE SET count=count+excluded.count`);e!=nil{tx.Rollback();return e}
  // Keep malformed historical timestamps rather than discard them.
  if _,e=tx.ExecContext(ctx,"DELETE FROM alert_events WHERE id IN (SELECT id FROM archive_alert_ids) AND strftime('%Y-%m',start,'unixepoch') IS NOT NULL");e!=nil{tx.Rollback();return e}
  if e=tx.Commit();e!=nil{return e}
  if n<1000{return nil}
  if e=ctx.Err();e!=nil{return fmt.Errorf("alert archive interrupted: %w",e)}
 }
}
