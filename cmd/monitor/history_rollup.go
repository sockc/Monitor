package main
import("context";"database/sql";"time";"encoding/json";"fmt")

// Only complete buckets move. A batch's aggregate and deletion commit together.
// First preserve the most recent legacy full payload for each node, even if
// that node has not reported since upgrade.
func compactHistory(ctx context.Context,db *sql.DB,now time.Time)error{
 if _,e:=db.ExecContext(ctx,`INSERT INTO node_latest(name,ts,payload) SELECT s.name,s.ts,s.payload FROM samples s WHERE (s.name,s.ts) IN (SELECT name,MAX(ts) FROM samples GROUP BY name) AND NOT EXISTS(SELECT 1 FROM node_latest l WHERE l.name=s.name AND l.ts>=s.ts) ON CONFLICT(name) DO UPDATE SET ts=excluded.ts,payload=excluded.payload WHERE excluded.ts>node_latest.ts`);e!=nil{return e}
 // 24h raw, 7d minute, 30d five-minute, 365d hourly.
 for _,v:=range []struct{from,to int64;age time.Duration}{{0,60,24*time.Hour},{60,300,7*24*time.Hour},{300,3600,30*24*time.Hour}}{
  cutoff:=now.Add(-v.age).Unix()/v.to*v.to
  if v.from==0{cutoff=cutoff/900*900}
  for{
   n,e:=moveHistoryBatch(ctx,db,v.from,v.to,cutoff);if e!=nil{return e};if n==0{break}
   timer:=time.NewTimer(10*time.Millisecond);select{case <-ctx.Done():timer.Stop();return ctx.Err();case <-timer.C:}
  }
 }
 // Expire only long-term aggregate data; current raw and quota rows untouched.
 cutoff:=now.Add(-365*24*time.Hour).Unix()/3600*3600
 for{
  r,e:=db.ExecContext(ctx,"DELETE FROM history_rollup WHERE rowid IN (SELECT rowid FROM history_rollup WHERE span=3600 AND ts<? LIMIT 2000)",cutoff);if e!=nil{return e};n,e:=r.RowsAffected();if e!=nil{return e};if n==0{break}
  timer:=time.NewTimer(10*time.Millisecond);select{case <-ctx.Done():timer.Stop();return ctx.Err();case <-timer.C:}
 }
 _,e:=db.ExecContext(ctx,"DELETE FROM legacy_history_traffic WHERE ts<?",cutoff);return e
}
func moveHistoryBatch(ctx context.Context,db *sql.DB,from,to,cutoff int64)(int64,error){
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return 0,e};defer tx.Rollback()
 // Limit selection by source rowid; the aggregate may be partial for a target
 // bucket, so the upsert combines counts/sums/min/max exactly.
 table:="history_rollup";where:="span=? AND ts<?";args:=[]any{from,cutoff}
 selectCols:="name,ts,n,cpu_sum,mem_sum,disk_sum,cpu_min,cpu_max,mem_min,mem_max,disk_min,disk_max"
 if from==0{table="samples";where="ts<?";args=[]any{cutoff};selectCols="name,ts,1,cpu,memory,disk,cpu,cpu,memory,memory,disk,disk"}
 if _,e=tx.ExecContext(ctx,"CREATE TEMP TABLE IF NOT EXISTS history_move_ids(id INTEGER PRIMARY KEY)");e!=nil{return 0,e}
 if _,e=tx.ExecContext(ctx,"DELETE FROM history_move_ids");e!=nil{return 0,e}
 r,e:=tx.ExecContext(ctx,"INSERT INTO history_move_ids SELECT rowid FROM "+table+" WHERE "+where+" ORDER BY ts LIMIT 4000",args...);if e!=nil{return 0,e}
 n,e:=r.RowsAffected();if e!=nil||n==0{return n,e}
 // Legacy installations can contain raw-only traffic. Preserve per-hour
 // estimates for hours with no authoritative quarter ledger, before deleting.
 if from==0{if e=archiveLegacyTraffic(ctx,tx);e!=nil{return 0,e};if _,e=tx.ExecContext(ctx,"INSERT OR IGNORE INTO heartbeat_minutes(name,ts) SELECT name,ts/60*60 FROM samples WHERE rowid IN (SELECT id FROM history_move_ids) GROUP BY name,ts/60");e!=nil{return 0,e}}
 q:=`WITH source(name,ts,n,cs,ms,ds,cmin,cmax,mmin,mmax,dmin,dmax) AS (SELECT `+selectCols+` FROM `+table+` WHERE rowid IN (SELECT id FROM history_move_ids))
 INSERT INTO history_rollup(name,span,ts,n,cpu_sum,mem_sum,disk_sum,cpu_min,cpu_max,mem_min,mem_max,disk_min,disk_max)
 SELECT name,?,ts/?*?,SUM(n),SUM(cs),SUM(ms),SUM(ds),MIN(cmin),MAX(cmax),MIN(mmin),MAX(mmax),MIN(dmin),MAX(dmax) FROM source GROUP BY name,ts/?
 ON CONFLICT(name,span,ts) DO UPDATE SET n=n+excluded.n,cpu_sum=cpu_sum+excluded.cpu_sum,mem_sum=mem_sum+excluded.mem_sum,disk_sum=disk_sum+excluded.disk_sum,cpu_min=MIN(cpu_min,excluded.cpu_min),cpu_max=MAX(cpu_max,excluded.cpu_max),mem_min=MIN(mem_min,excluded.mem_min),mem_max=MAX(mem_max,excluded.mem_max),disk_min=MIN(disk_min,excluded.disk_min),disk_max=MAX(disk_max,excluded.disk_max)`
 if _,e=tx.ExecContext(ctx,q,to,to,to,to);e!=nil{return 0,e}
 if _,e=tx.ExecContext(ctx,"DELETE FROM "+table+" WHERE rowid IN (SELECT id FROM history_move_ids)");e!=nil{return 0,e}
 if e=tx.Commit();e!=nil{return 0,e};return n,nil
}
// Never synthesize billing totals from legacy history. Raw-only legacy charts
// are archived separately. The earliest unprocessed row is kept as baseline
// in a dedicated table so each valid delta is accumulated exactly once.
func archiveLegacyTraffic(ctx context.Context,tx *sql.Tx)error{
 // New installations have an authoritative traffic ledger. For legacy raw
 // rows lacking it, preserve the hourly estimate without altering quotas.
 rows,e:=tx.QueryContext(ctx,"SELECT name,ts,payload FROM samples WHERE rowid IN (SELECT id FROM history_move_ids) AND CASE WHEN json_valid(payload) THEN json_type(payload,'$.name') IS NOT NULL ELSE 0 END ORDER BY name,ts");if e!=nil{return e}
 type rec struct{name string;ts int64;raw string};var batch []rec
 for rows.Next(){var r rec;if e=rows.Scan(&r.name,&r.ts,&r.raw);e!=nil{rows.Close();return e};batch=append(batch,r)}
 e=rows.Err();rows.Close();if e!=nil{return e}
 var lastName string;var prev Sample;var prevTS int64
 for _,r:=range batch{
  if r.name!=lastName{
   prev=Sample{};prevTS=0;var raw string
   e=tx.QueryRowContext(ctx,"SELECT ts,payload FROM legacy_history_baseline WHERE name=?",r.name).Scan(&prevTS,&raw);if e!=nil&&e!=sql.ErrNoRows{return e};if e==nil&&json.Unmarshal([]byte(raw),&prev)!=nil{prevTS=0};lastName=r.name
  }
  var current Sample;if json.Unmarshal([]byte(r.raw),&current)!=nil{prevTS=0;continue}
  if prevTS>0{if rx,txb,ok:=trafficDelta(prev,current,r.ts-prevTS);ok{
   if _,e=tx.ExecContext(ctx,"INSERT INTO legacy_history_traffic(name,ts,rx,tx) SELECT ?,?,?,? WHERE NOT EXISTS(SELECT 1 FROM traffic_quarter WHERE name=? AND ts=?) ON CONFLICT(name,ts) DO UPDATE SET rx=rx+excluded.rx,tx=tx+excluded.tx",r.name,r.ts/900*900,rx,txb,r.name,r.ts/900*900);e!=nil{return fmt.Errorf("legacy history: %w",e)}
  }}
  prev=current;prevTS=r.ts
  if _,e=tx.ExecContext(ctx,"INSERT INTO legacy_history_baseline(name,ts,payload) VALUES(?,?,?) ON CONFLICT(name) DO UPDATE SET ts=excluded.ts,payload=excluded.payload",r.name,r.ts,r.raw);e!=nil{return e}
 }
 return nil
}
