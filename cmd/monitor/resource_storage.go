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
}
func newResourceBuffer(p StoragePolicies,path string)*resourceBuffer{return &resourceBuffer{policies:p,path:path,pending:map[string]*resourceBucket{},latest:map[string]int64{}}}
func (b *resourceBuffer)check(ctx context.Context,db *sql.DB,now time.Time){
 if !b.checked.IsZero()&&now.Sub(b.checked)<30*time.Second{return};b.checked=now
 free,total,known:=storageDisk(filepath.Dir(b.path))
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
 for name,v:=range b.pending{if all||v.ts+v.span<=now.Unix(){if e:=b.flushOne(ctx,db,name);e!=nil{return e}}}
 return nil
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
