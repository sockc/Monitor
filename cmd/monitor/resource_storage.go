package main

import (
 "context"
 "database/sql"
 "fmt"
 "log"
 "path/filepath"
 "time"
)

type StoragePolicy struct{
 Mode string `json:"mode"`
 Days int `json:"days"`
 DBLimitMB int `json:"db_limit_mb"`
 BackupLimitMB int `json:"backup_limit_mb"`
}
type NodeStoragePolicy struct{Mode string `json:"mode"`;Days int `json:"days"`}
type StoragePolicies struct{
 Global StoragePolicy `json:"global"`
 Nodes map[string]NodeStoragePolicy `json:"nodes"`
}
func validHistoryPolicy(mode string,days int)bool{
 return (mode=="minimal"||mode=="light"||mode=="full")&&days>=1&&days<=365
}
func validStoragePolicy(p StoragePolicy)bool{
 return validHistoryPolicy(p.Mode,p.Days)&&p.DBLimitMB>=32&&p.DBLimitMB<=1048576&&p.BackupLimitMB>=32&&p.BackupLimitMB<=1048576
}
func readStoragePolicies(ctx context.Context,db *sql.DB)(StoragePolicies,error){
 p:=StoragePolicies{Nodes:map[string]NodeStoragePolicy{}}
 if e:=db.QueryRowContext(ctx,"SELECT mode,days,db_limit_mb,backup_limit_mb FROM storage_policy WHERE id=1").Scan(&p.Global.Mode,&p.Global.Days,&p.Global.DBLimitMB,&p.Global.BackupLimitMB);e!=nil{return p,e}
 if !validStoragePolicy(p.Global){return p,fmt.Errorf("invalid stored global policy")}
 rows,e:=db.QueryContext(ctx,"SELECT name,mode,days FROM node_storage_policy");if e!=nil{return p,e};defer rows.Close()
 for rows.Next(){var name string;var v NodeStoragePolicy;if e=rows.Scan(&name,&v.Mode,&v.Days);e!=nil{return p,e};if !validHistoryPolicy(v.Mode,v.Days){return p,fmt.Errorf("invalid stored node policy")};p.Nodes[name]=v}
 return p,rows.Err()
}
func (p StoragePolicies) forNode(name string)NodeStoragePolicy{
 if v,ok:=p.Nodes[name];ok{return v};return NodeStoragePolicy{p.Global.Mode,p.Global.Days}
}
type resourceBucket struct{
 name string
 span,ts,expires,n int64
 cs,ms,ds,cmin,cmax,mmin,mmax,dmin,dmax float64
}
func (b *resourceBucket)add(s Sample){
 if b.n==0{b.cmin=s.CPU;b.cmax=s.CPU;b.mmin=s.Memory;b.mmax=s.Memory;b.dmin=s.Disk;b.dmax=s.Disk}
 b.n++;b.cs+=s.CPU;b.ms+=s.Memory;b.ds+=s.Disk
 if s.CPU<b.cmin{b.cmin=s.CPU};if s.CPU>b.cmax{b.cmax=s.CPU}
 if s.Memory<b.mmin{b.mmin=s.Memory};if s.Memory>b.mmax{b.mmax=s.Memory}
 if s.Disk<b.dmin{b.dmin=s.Disk};if s.Disk>b.dmax{b.dmax=s.Disk}
}
const resourceUpsert=` ON CONFLICT(name,span,ts,expires) DO UPDATE SET n=n+excluded.n,cpu_sum=cpu_sum+excluded.cpu_sum,mem_sum=mem_sum+excluded.mem_sum,disk_sum=disk_sum+excluded.disk_sum,cpu_min=MIN(cpu_min,excluded.cpu_min),cpu_max=MAX(cpu_max,excluded.cpu_max),mem_min=MIN(mem_min,excluded.mem_min),mem_max=MAX(mem_max,excluded.mem_max),disk_min=MIN(disk_min,excluded.disk_min),disk_max=MAX(disk_max,excluded.disk_max)`
func (b resourceBucket)write(ctx context.Context,db *sql.DB)error{
 _,e:=db.ExecContext(ctx,`INSERT INTO resource_history(name,span,ts,expires,n,cpu_sum,mem_sum,disk_sum,cpu_min,cpu_max,mem_min,mem_max,disk_min,disk_max) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`+resourceUpsert,b.name,b.span,b.ts,b.expires,b.n,b.cs,b.ms,b.ds,b.cmin,b.cmax,b.mmin,b.mmax,b.dmin,b.dmax)
 return e
}
// All methods below run under Store.Lock. A bounded bucket per node; essential
// traffic is committed before optional history, never lost with a memory flush.
type resourceBuffer struct{
 policies StoragePolicies
 pending map[string]*resourceBucket
 latest map[string]int64
 paused bool
 reason string
 path string
 checked time.Time
 diskProbe func(string)(uint64,uint64,bool)
}
func newResourceBuffer(p StoragePolicies,path string)*resourceBuffer{return &resourceBuffer{policies:p,path:path,pending:map[string]*resourceBucket{},latest:map[string]int64{},diskProbe:storageDisk}}
func (b *resourceBuffer)check(ctx context.Context,db *sql.DB,now time.Time){
 if !b.checked.IsZero()&&now.Sub(b.checked)<30*time.Second{return};b.checked=now
 free,total,known:=b.diskProbe(filepath.Dir(b.path))
 reason:=""
 if known&&diskLow(free,total){reason="disk_low"}
 var pages,unused,size uint64
 e:=db.QueryRowContext(ctx,"SELECT page_count,freelist_count,page_size FROM pragma_page_count(),pragma_freelist_count(),pragma_page_size()").Scan(&pages,&unused,&size)
 if e!=nil{reason="storage_check_failed"}else if pages>=unused&&(pages-unused)*size+fileBytes(b.path+"-wal")>=uint64(b.policies.Global.DBLimitMB)<<20{if reason==""{reason="database_budget"}}
 if reason!=b.reason{log.Printf("resource storage pause reason=%q",reason)}
 b.reason=reason;b.paused=reason!=""
 // Discard optional, uncommitted resource points on pressure; traffic and
 // previously committed history remain untouched.
 if b.paused{clear(b.pending)}
}
func (b *resourceBuffer)flushOne(ctx context.Context,db *sql.DB,name string)error{
 v:=b.pending[name];if v==nil{return nil}
 if b.paused{delete(b.pending,name);return nil}
 if e:=v.write(ctx,db);e!=nil{return e}
 delete(b.pending,name);return nil
}
func (b *resourceBuffer)flush(ctx context.Context,db *sql.DB,now time.Time,all bool)error{
 b.check(ctx,db,now)
 var first error
 for name,v:=range b.pending{if all||v.ts+v.span<=now.Unix(){if e:=b.flushOne(ctx,db,name);e!=nil&&first==nil{first=e}}}
 return first
}
func (b *resourceBuffer)add(ctx context.Context,db *sql.DB,s Sample){
 b.check(ctx,db,s.Timestamp)
 p:=b.policies.forNode(s.Name);if b.paused||p.Mode=="minimal"{return}
 span:=int64(300);if p.Mode=="full"{span=5}
 ts:=s.Timestamp.Unix()/span*span
 expires:=(ts/86400+1+int64(p.Days))*86400
 if old:=b.pending[s.Name];old!=nil&&(old.ts!=ts||old.span!=span||old.expires!=expires){
  if e:=b.flushOne(ctx,db,s.Name);e!=nil{log.Printf("resource history flush failed: %v",e);return}
 }
 if b.pending[s.Name]==nil{b.pending[s.Name]=&resourceBucket{name:s.Name,span:span,ts:ts,expires:expires}}
 b.pending[s.Name].add(s)
 if p.Mode=="full"{if e:=b.flushOne(ctx,db,s.Name);e!=nil{log.Printf("resource history flush failed: %v",e)}}
}
func (b *resourceBuffer)ingest(ctx context.Context,db *sql.DB,s Sample,token,legacy string)(bool,bool,error){
 save:=b.latest[s.Name]==0||s.Timestamp.Unix()-b.latest[s.Name]>=60
 a,w,e:=ingestWithPolicy(ctx,db,s,token,legacy,false,save)
 if e!=nil||!a||!w{return a,w,e}
 if save{b.latest[s.Name]=s.Timestamp.Unix()}
 // Use an independent, bounded context after essential commit. An HTTP
 // disconnect must not reverse a successfully committed traffic delta.
 hc,cancel:=context.WithTimeout(context.Background(),2*time.Second);defer cancel()
 b.add(hc,db,s)
 return a,w,nil
}

type storagePolicyUpdate struct{
 Name string `json:"name"`
 Mode string `json:"mode"`
 Days int `json:"days"`
 DBLimitMB int `json:"db_limit_mb"`
 BackupLimitMB int `json:"backup_limit_mb"`
 Inherit bool `json:"inherit"`
}
// Policy changes affect NEW observations only. Flush old in-memory
// buckets before a switch; no historical deletion occurs on POST.
func (b *resourceBuffer)update(ctx context.Context,db *sql.DB,v storagePolicyUpdate)error{
 if v.Name==""{
  p:=StoragePolicy{v.Mode,v.Days,v.DBLimitMB,v.BackupLimitMB};if v.Inherit||!validStoragePolicy(p){return fmt.Errorf("invalid global policy")}
  if e:=b.flush(ctx,db,time.Now(),true);e!=nil{return e}
  tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
  if _,e=tx.ExecContext(ctx,"UPDATE storage_policy SET mode=?,days=?,db_limit_mb=?,backup_limit_mb=? WHERE id=1",p.Mode,p.Days,p.DBLimitMB,p.BackupLimitMB);e!=nil{return e}
  if e=appendManagementAuditTx(ctx,tx,"global","storage_policy_saved",time.Now());e!=nil{return e}
  if e=tx.Commit();e!=nil{return e};b.policies.Global=p
 }else{
  if !validNodeName(v.Name)||(!v.Inherit&&!validHistoryPolicy(v.Mode,v.Days)){return fmt.Errorf("invalid node policy")}
  if e:=b.flushOne(ctx,db,v.Name);e!=nil{return e}
  tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
  if v.Inherit{_,e=tx.ExecContext(ctx,"DELETE FROM node_storage_policy WHERE name=?",v.Name)
  }else{_,e=tx.ExecContext(ctx,"INSERT INTO node_storage_policy(name,mode,days) VALUES(?,?,?) ON CONFLICT(name) DO UPDATE SET mode=excluded.mode,days=excluded.days",v.Name,v.Mode,v.Days)}
  if e!=nil{return e}
  if e=appendManagementAuditTx(ctx,tx,v.Name,"storage_policy_saved",time.Now());e!=nil{return e}
  if e=tx.Commit();e!=nil{return e}
  if v.Inherit{delete(b.policies.Nodes,v.Name)}else{b.policies.Nodes[v.Name]=NodeStoragePolicy{v.Mode,v.Days}}
 }
 b.checked=time.Time{};b.check(ctx,db,time.Now());return nil
}
// New data has an explicit expiration chosen when recorded. Grouping by
// expiration prevents a later policy change from deleting protected history.
func compactNewResources(ctx context.Context,db *sql.DB,now time.Time)error{
 for _,v:=range []struct{from,to,age int64}{{5,60,86400},{60,300,7*86400},{300,3600,30*86400}}{
  cutoff:=(now.Unix()-v.age)/v.to*v.to
  for{
   n,e:=moveResourceBatch(ctx,db,v.from,v.to,cutoff);if e!=nil{return e};if n==0{break}
   if e=resourceYield(ctx);e!=nil{return e}
  }
 }
 for _,q:=range []struct{table,where string;cutoff int64}{
  {"resource_history","expires<=?",now.Unix()},
  {"heartbeat_minutes","ts<?",(now.Unix()-31*86400)/60*60},
 }{
  for{
   r,e:=db.ExecContext(ctx,"DELETE FROM "+q.table+" WHERE rowid IN (SELECT rowid FROM "+q.table+" WHERE "+q.where+" LIMIT 4000)",q.cutoff);if e!=nil{return e};n,e:=r.RowsAffected();if e!=nil{return e};if n==0{break};if e=resourceYield(ctx);e!=nil{return e}
  }
 }
 return nil
}
func resourceYield(ctx context.Context)error{t:=time.NewTimer(10*time.Millisecond);defer t.Stop();select{case <-ctx.Done():return ctx.Err();case <-t.C:return nil}}
func moveResourceBatch(ctx context.Context,db *sql.DB,from,to,cutoff int64)(int64,error){
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return 0,e};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"CREATE TEMP TABLE IF NOT EXISTS resource_move_ids(id INTEGER PRIMARY KEY)");e!=nil{return 0,e}
 if _,e=tx.ExecContext(ctx,"DELETE FROM resource_move_ids");e!=nil{return 0,e}
 r,e:=tx.ExecContext(ctx,"INSERT INTO resource_move_ids SELECT rowid FROM resource_history WHERE span=? AND ts<? ORDER BY ts LIMIT 4000",from,cutoff);if e!=nil{return 0,e};n,e:=r.RowsAffected();if e!=nil||n==0{return n,e}
 q:=`INSERT INTO resource_history(name,span,ts,expires,n,cpu_sum,mem_sum,disk_sum,cpu_min,cpu_max,mem_min,mem_max,disk_min,disk_max)
 SELECT name,?,ts/?*?,expires,SUM(n),SUM(cpu_sum),SUM(mem_sum),SUM(disk_sum),MIN(cpu_min),MAX(cpu_max),MIN(mem_min),MAX(mem_max),MIN(disk_min),MAX(disk_max)
 FROM resource_history WHERE rowid IN (SELECT id FROM resource_move_ids) GROUP BY name,ts/?,expires`+resourceUpsert
 if _,e=tx.ExecContext(ctx,q,to,to,to,to);e!=nil{return 0,e}
 if _,e=tx.ExecContext(ctx,"DELETE FROM resource_history WHERE rowid IN (SELECT id FROM resource_move_ids)");e!=nil{return 0,e}
 if e=tx.Commit();e!=nil{return 0,e};return n,nil
}
