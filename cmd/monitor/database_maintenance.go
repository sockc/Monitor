package main

import (
 "context"
 "database/sql"
 "fmt"
 "log"
 "os"
 "time"
)

const (
 walWarningBytes int64 = 256 << 20
 walCriticalBytes int64 = 1 << 30
)

// pruneOldSamples keeps the existing 30-day retention policy but runs daily,
// rather than issuing a DELETE every 30 seconds.
func pruneOldSamples(ctx context.Context, db *sql.DB, now time.Time) (int64,error) {
 var total int64
 cutoff:=now.Add(-30*24*time.Hour).Unix()
 for{
  result,err:=db.ExecContext(ctx,"DELETE FROM samples WHERE rowid IN (SELECT rowid FROM samples WHERE ts < ? ORDER BY ts LIMIT 2000)",cutoff)
  if err!=nil{return total,err}
  n,err:=result.RowsAffected();if err!=nil{return total,err};total+=n
  if n<2000{return total,nil}
  // Yield the single database connection to ingestion between batches.
  timer:=time.NewTimer(20*time.Millisecond)
  select{case <-ctx.Done():timer.Stop();return total,ctx.Err();case <-timer.C:}
 }
}

// A successful SQLite checkpoint has busy==0. Never silently delete a WAL.
func checkpointWAL(ctx context.Context, db *sql.DB)(busy,frames,checkpointed int,err error){
 err=db.QueryRowContext(ctx,"PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy,&frames,&checkpointed)
 return
}
func walSize(path string)(int64,error){
 st,err:=os.Stat(path+"-wal")
 if os.IsNotExist(err){return 0,nil}
 if err!=nil{return 0,err}
 return st.Size(),nil
}
func maybeCheckpointWAL(ctx context.Context,db *sql.DB,path string,threshold int64) error{
 before,err:=walSize(path);if err!=nil{return err}
 if before<threshold{return nil}
 if before>=walCriticalBytes{log.Printf("database WAL CRITICAL: %d MiB; checkpoint attempt",before>>20)}else{log.Printf("database WAL warning: %d MiB; checkpoint attempt",before>>20)}
 checkCtx,cancel:=context.WithTimeout(ctx,30*time.Second);defer cancel()
 busy,frames,checkpointed,err:=checkpointWAL(checkCtx,db)
 if err!=nil{return fmt.Errorf("SQLite WAL checkpoint: %w",err)}
 if busy!=0{return fmt.Errorf("SQLite WAL checkpoint busy=%d frames=%d checkpointed=%d",busy,frames,checkpointed)}
 after,err:=walSize(path);if err!=nil{return err}
 log.Printf("database WAL checkpoint OK: before=%d MiB after=%d MiB frames=%d checkpointed=%d",before>>20,after>>20,frames,checkpointed)
 return nil
}
// Resume interrupted work promptly. Each committed batch is safe to repeat.
func runDatabaseMaintenance(ctx context.Context,db *sql.DB,path string){
 clean:=func()bool{
  cleanCtx,cancel:=context.WithTimeout(ctx,60*time.Second);defer cancel()
  now:=time.Now()
  if err:=compactHistory(cleanCtx,db,now);err!=nil{if ctx.Err()==nil{log.Printf("history compaction interrupted: %v",err)};return false}
  if err:=compactNewResources(cleanCtx,db,now);err!=nil{if ctx.Err()==nil{log.Printf("resource retention: %v",err)};return false}
  var err error
  if err=archiveOldTraffic(cleanCtx,db,now);err!=nil{if ctx.Err()==nil{log.Printf("traffic retention: %v",err)};return false}
  if err=archiveOldAlerts(cleanCtx,db,now);err!=nil{if ctx.Err()==nil{log.Printf("alert retention: %v",err)};return false}
  var mode int
  if err=db.QueryRowContext(cleanCtx,"PRAGMA auto_vacuum").Scan(&mode);err!=nil{return false}
  if mode==2{if _,err=db.ExecContext(cleanCtx,"PRAGMA incremental_vacuum(256)");err!=nil{if ctx.Err()==nil{log.Printf("incremental vacuum: %v",err)};return false}}
  return true
 }
 check:=func()bool{
  if err:=maybeCheckpointWAL(ctx,db,path,walWarningBytes);err!=nil{if ctx.Err()==nil{log.Printf("database maintenance: %v",err)};return false};return true
 }
 // Check oversized WAL immediately, rather than waiting ten minutes.
 checkpointDelay:=10*time.Minute;if !check(){checkpointDelay=time.Minute}
 // Delay first destructive tier move until after the upgrade health check.
 retentionDelay:=time.Minute
 checkpointTimer:=time.NewTimer(checkpointDelay);defer checkpointTimer.Stop()
 retentionTimer:=time.NewTimer(retentionDelay);defer retentionTimer.Stop()
 storageTicker:=time.NewTicker(time.Minute);defer storageTicker.Stop()
 var diskState diskAlertState
 checkStorageAlert(ctx,db,path,&diskState)
 for{
  select {
  case <-ctx.Done():return
  case <-checkpointTimer.C:
   delay:=10*time.Minute;if !check(){delay=time.Minute};checkpointTimer.Reset(delay)
  case <-retentionTimer.C:
   delay:=time.Hour;if !clean(){delay=time.Minute};retentionTimer.Reset(delay)
  case <-storageTicker.C:checkStorageAlert(ctx,db,path,&diskState)
  }
 }
}
