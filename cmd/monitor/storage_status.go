package main

import("context";"database/sql";"os";"path/filepath";"time";"log";"fmt";"encoding/json";"net/url";"strings";"runtime")

const storageAlertKind="storage_low"
type storageStatus struct{
 DBBytes uint64 `json:"db_bytes"`
 WALBytes uint64 `json:"wal_bytes"`
 SHMBytes uint64 `json:"shm_bytes"`
 FreePageBytes uint64 `json:"free_page_bytes"`
 DiskFree uint64 `json:"disk_free"`
 DiskTotal uint64 `json:"disk_total"`
 DiskKnown bool `json:"disk_known"`
 Low bool `json:"low"`
 AutoVacuum int `json:"auto_vacuum"`
 ArchivedAlerts int64 `json:"archived_alerts"`
 BackupBytes *uint64 `json:"backup_bytes"`
 BackupCount int `json:"backup_count"`
 BackupUpdated int64 `json:"backup_updated"`
 HistoryPaused bool `json:"history_paused"`
 PauseReason string `json:"pause_reason"`
 DBLimitMB int `json:"db_limit_mb"`
 BackupLimitMB int `json:"backup_limit_mb"`
 ManagedBackupBytes *uint64 `json:"managed_backup_bytes"`
}
func fileBytes(path string)uint64{st,e:=os.Stat(path);if e!=nil||st.Size()<0{return 0};return uint64(st.Size())}
func diskLow(free,total uint64)bool{return total>0&&(free<1<<30||float64(free)/float64(total)<0.05)}
func readStorageStatus(ctx context.Context,db *sql.DB,path string)(storageStatus,error){
 s:=storageStatus{DBBytes:fileBytes(path),WALBytes:fileBytes(path+"-wal"),SHMBytes:fileBytes(path+"-shm")}
 s.DiskFree,s.DiskTotal,s.DiskKnown=storageDisk(filepath.Dir(path));s.Low=s.DiskKnown&&diskLow(s.DiskFree,s.DiskTotal)
 var pages,size uint64
 for _,p:=range []struct{q string;out any}{{"PRAGMA freelist_count",&pages},{"PRAGMA page_size",&size},{"PRAGMA auto_vacuum",&s.AutoVacuum},{"SELECT COALESCE(SUM(count),0) FROM alert_monthly",&s.ArchivedAlerts}}{
  if e:=db.QueryRowContext(ctx,p.q).Scan(p.out);e!=nil{return s,e}
 }
 s.FreePageBytes=pages*size
 // Root-only backups must not be made readable to the service account.
 if entries,e:=os.ReadDir("/var/backups/monitor");e==nil{
  var total uint64;ok:=true
  for _,entry:=range entries{if entry.Type().IsRegular(){st,e:=entry.Info();if e!=nil{ok=false;break};total+=uint64(st.Size())}}
  if ok{s.BackupBytes=&total}
 }
 if s.BackupBytes==nil{if raw,e:=os.ReadFile(filepath.Join(filepath.Dir(path),"backup-status.json"));e==nil&&len(raw)<4096{var summary struct{Bytes uint64 `json:"bytes"`;TotalBytes *uint64 `json:"total_bytes"`;Count int `json:"count"`;Updated int64 `json:"updated"`};if json.Unmarshal(raw,&summary)==nil{s.BackupBytes=&summary.Bytes;if summary.TotalBytes!=nil{s.BackupBytes=summary.TotalBytes};s.ManagedBackupBytes=&summary.Bytes;s.BackupCount=summary.Count;s.BackupUpdated=summary.Updated}}}
 return s,nil
}
type dailyTrafficRow struct{Day string `json:"day"`;RX uint64 `json:"rx"`;TX uint64 `json:"tx"`}
func readDailyTraffic(ctx context.Context,db *sql.DB,name,before string)([]dailyTrafficRow,error){
 if before==""{before="9999-12-31"}else if t,e:=time.Parse("2006-01-02",before);e!=nil||t.Format("2006-01-02")!=before{return nil,fmt.Errorf("invalid date")}
 rows,e:=db.QueryContext(ctx,"SELECT day,rx,tx FROM traffic_daily WHERE name=? AND day<? AND NOT EXISTS (SELECT 1 FROM agent_tokens WHERE name=? AND hash='REVOKED') ORDER BY day DESC LIMIT 366",name,before,name);if e!=nil{return nil,e};defer rows.Close()
 out:=[]dailyTrafficRow{};for rows.Next(){var r dailyTrafficRow;if e=rows.Scan(&r.Day,&r.RX,&r.TX);e!=nil{return nil,e};out=append(out,r)};return out,rows.Err()
}
type diskAlertState struct{notified bool}
func checkStorageAlert(parent context.Context,db *sql.DB,path string,state *diskAlertState){
 free,total,known:=storageDisk(filepath.Dir(path));if !known{return}
 bad:=diskLow(free,total)
 ctx,cancel:=context.WithTimeout(parent,5*time.Second);defer cancel()
 // Empty node is reserved for a server-wide alert; it is not an Agent ID.
 var active int
 e:=db.QueryRowContext(ctx,"SELECT COUNT(*) FROM alert_events WHERE node='' AND kind=? AND end=0",storageAlertKind).Scan(&active)
 if bad{
  if e==nil&&active==0{_,e=db.ExecContext(ctx,"INSERT INTO alert_events(node,kind,start) VALUES('',?,?) ON CONFLICT DO NOTHING",storageAlertKind,time.Now().Unix())}
  if !state.notified&&(e!=nil||active==0){
   log.Printf("storage LOW: free=%d total=%d",free,total)
   cfg:=getAlertSettings(db);go deliverWebhook(parent,cfg.Webhook,"Monitor Server",storageAlertKind,"firing")
  }
  state.notified=true
 }else if e==nil{
  if active>0{if _,e=db.ExecContext(ctx,"UPDATE alert_events SET end=? WHERE node='' AND kind=? AND end=0",time.Now().Unix(),storageAlertKind);e==nil{cfg:=getAlertSettings(db);go deliverWebhook(parent,cfg.Webhook,"Monitor Server",storageAlertKind,"resolved");log.Print("storage recovered")}}
  if e==nil{state.notified=false}
 }
}

// dbstat measures real B-tree pages, including unused bytes within those
// pages. No fabricated estimates if the SQLite build lacks dbstat.
type storageTable struct{Name string `json:"name"`;Bytes uint64 `json:"bytes"`}
func readStorageTables(ctx context.Context,path string)([]storageTable,error){
 abs,e:=filepath.Abs(path);if e!=nil{return nil,e}
 abs=filepath.ToSlash(abs);if runtime.GOOS=="windows"&&!strings.HasPrefix(abs,"/"){abs="/"+abs}
 u:=url.URL{Scheme:"file",Path:abs,RawQuery:"mode=ro"}
 db,e:=sql.Open("sqlite",u.String());if e!=nil{return nil,e};defer db.Close();db.SetMaxOpenConns(1)
 rows,e:=db.QueryContext(ctx,`SELECT COALESCE(s.tbl_name,d.name) AS table_name,SUM(d.pgsize) FROM dbstat d LEFT JOIN sqlite_schema s ON s.name=d.name GROUP BY table_name ORDER BY SUM(d.pgsize) DESC`);if e!=nil{return nil,e};defer rows.Close()
 out:=[]storageTable{};for rows.Next(){var v storageTable;if e=rows.Scan(&v.Name,&v.Bytes);e!=nil{return nil,e};out=append(out,v)};return out,rows.Err()
}
