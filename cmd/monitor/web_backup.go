package main

import (
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "log"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "regexp"
 "runtime"
 "strings"
 "sync"
 "time"
)

// Independent, opt-in service-account snapshots. Never expose or touch the
// root-owned /var/backups/monitor directory or a caller-supplied path.
const webBackupLimit int64=256*1024*1024
const webBackupCount=3
var webBackupID=regexp.MustCompile("^web-[0-9]{8}-[0-9]{6}-[0-9a-f]{16}$")
var webBackupHash=regexp.MustCompile("^[0-9a-f]{64}$")
var errWebBackupLimit=errors.New("web backup limit or free space guard")
var errWebBackupInvalid=errors.New("invalid web backup")
type webBackupEntry struct{
 ID string `json:"id"`
 Created int64 `json:"created"`
 Bytes int64 `json:"bytes"`
 SHA256 string `json:"sha256"`
}
type webBackups struct{db *sql.DB;source,dir string;enabled bool;mu sync.Mutex}
func newWebBackups(db *sql.DB,path string,enabled bool)*webBackups{
 return &webBackups{db:db,source:path,dir:filepath.Join(filepath.Dir(path),"web-backups"),enabled:enabled&&runtime.GOOS=="linux"}
}
func(b *webBackups) ensureDir()error{
 if e:=os.Mkdir(b.dir,0700);e!=nil&&!os.IsExist(e){return e}
 st,e:=os.Lstat(b.dir);if e!=nil{return e}
 if !st.IsDir()||st.Mode()&os.ModeSymlink!=0||(runtime.GOOS!="windows"&&st.Mode().Perm()&0077!=0){return errWebBackupInvalid}
 return nil
}
func backupRegular(path string)(*os.File,os.FileInfo,error){
 st,e:=os.Lstat(path);if e!=nil{return nil,nil,e};if !st.Mode().IsRegular(){return nil,nil,errWebBackupInvalid}
 f,e:=os.Open(path);if e!=nil{return nil,nil,e}
 actual,e:=f.Stat();if e!=nil||!os.SameFile(st,actual)||!actual.Mode().IsRegular(){f.Close();return nil,nil,errWebBackupInvalid}
 return f,actual,nil
}
func(b *webBackups) entry(id string)(webBackupEntry,error){
 var v webBackupEntry
 if !webBackupID.MatchString(id){return v,errWebBackupInvalid}
 dir:=filepath.Join(b.dir,id);st,e:=os.Lstat(dir);if e!=nil{return v,e}
 if !st.IsDir()||st.Mode()&os.ModeSymlink!=0||(runtime.GOOS!="windows"&&st.Mode().Perm()&0077!=0){return v,errWebBackupInvalid}
 f,info,e:=backupRegular(filepath.Join(dir,"manifest.json"));if e!=nil{return v,e};defer f.Close()
 if info.Size()>4096{return v,errWebBackupInvalid}
 if e=json.NewDecoder(io.LimitReader(f,4096)).Decode(&v);e!=nil{return v,errWebBackupInvalid}
 if v.ID!=id||v.Created<=0||v.Bytes<1||v.Bytes>webBackupLimit||!webBackupHash.MatchString(v.SHA256){return v,errWebBackupInvalid}
 return v,nil
}
func(b *webBackups) list()([]webBackupEntry,int64,error){
 out:=[]webBackupEntry{};var used int64
 if e:=b.ensureDir();e!=nil{return nil,0,e}
 entries,e:=os.ReadDir(b.dir);if e!=nil{return nil,0,e}
 // Unrecognized files, interrupted private snapshots and corrupt manifests
 // prevent new backups until locally inspected; never silently ignore disk use.
 for _,d:=range entries{
  if !webBackupID.MatchString(d.Name()){return nil,0,errWebBackupInvalid}
  v,e:=b.entry(d.Name());if e!=nil{return nil,0,e}
  f,st,e:=backupRegular(filepath.Join(b.dir,d.Name(),"monitor.db"));if e!=nil{return nil,0,e};f.Close()
  if st.Size()!=v.Bytes{return nil,0,errWebBackupInvalid}
  used+=v.Bytes;out=append(out,v)
 }
 // ReadDir is name-sorted (UTC timestamp). Latest first.
 for i,j:=0,len(out)-1;i<j;i,j=i+1,j-1{out[i],out[j]=out[j],out[i]}
 return out,used,nil
}
func backupReadDB(path string,immutable bool)(*sql.DB,error){
 abs,e:=filepath.Abs(path);if e!=nil{return nil,e};abs=filepath.ToSlash(abs)
 if runtime.GOOS=="windows"&&!strings.HasPrefix(abs,"/"){abs="/"+abs}
 q:="mode=ro";if immutable{q+="&immutable=1"}
 u:=url.URL{Scheme:"file",Path:abs,RawQuery:q}
 db,e:=sql.Open("sqlite",u.String());if e!=nil{return nil,e};db.SetMaxOpenConns(1);return db,nil
}
func backupDigest(ctx context.Context,f *os.File)(string,error){
 h:=sha256.New();buf:=make([]byte,128*1024)
 for{if e:=ctx.Err();e!=nil{return "",e};n,e:=f.Read(buf);if n>0{h.Write(buf[:n])};if e==io.EOF{break};if e!=nil{return "",e}}
 return hex.EncodeToString(h.Sum(nil)),nil
}
func backupQuickCheck(ctx context.Context,path string)error{
 db,e:=backupReadDB(path,true);if e!=nil{return e};defer db.Close()
 rows,e:=db.QueryContext(ctx,"PRAGMA quick_check");if e!=nil{return e};defer rows.Close()
 var n int
 for rows.Next(){var v string;if e=rows.Scan(&v);e!=nil{return e};n++;if v!="ok"||n>1{return errWebBackupInvalid}}
 if e=rows.Err();e!=nil{return e};if n!=1{return errWebBackupInvalid};return nil
}
func(b *webBackups) verifiedFile(ctx context.Context,id string)(webBackupEntry,*os.File,error){
 v,e:=b.entry(id);if e!=nil{return v,nil,e}
 path:=filepath.Join(b.dir,id,"monitor.db");f,st,e:=backupRegular(path);if e!=nil{return v,nil,e}
 success:=false;defer func(){if !success{f.Close()}}()
 if st.Size()!=v.Bytes{return v,nil,errWebBackupInvalid}
 hash,e:=backupDigest(ctx,f);if e!=nil{return v,nil,e};if hash!=v.SHA256{return v,nil,errWebBackupInvalid}
 if _,e=f.Seek(0,io.SeekStart);e!=nil{return v,nil,e}
 success=true;return v,f,nil
}
func(b *webBackups) create(ctx context.Context)(webBackupEntry,error){
 var v webBackupEntry
 entries,used,e:=b.list();if e!=nil{return v,e}
 if len(entries)>=webBackupCount||used>=webBackupLimit{return v,errWebBackupLimit}
 // Separate read-only connection: avoid holding Store lock or consuming the
 // sole ingest connection. VACUUM INTO is a consistent compact SQLite snapshot.
 db,e:=backupReadDB(b.source,false);if e!=nil{return v,e};defer db.Close()
 if _,e=db.ExecContext(ctx,"PRAGMA busy_timeout=3000");e!=nil{return v,e}
 var pages,size int64
 if e=db.QueryRowContext(ctx,"PRAGMA page_count").Scan(&pages);e!=nil{return v,e}
 if e=db.QueryRowContext(ctx,"PRAGMA page_size").Scan(&size);e!=nil{return v,e}
 // Conservative preflight: refuse large physical sources rather than cause
 // unexpectedly expensive I/O; CLI backup remains available for those.
 if pages<=0||size<=0||pages>webBackupLimit/size{return v,errWebBackupLimit}
 sourceBytes:=pages*size
 if sourceBytes>webBackupLimit-used{return v,errWebBackupLimit}
 free,total,known:=storageDisk(b.dir);if !known||diskLow(free,total)||free<uint64(sourceBytes*2+64*1024*1024){return v,errWebBackupLimit}
 stamp:=time.Now().UTC();secret,e:=randomSecret();if e!=nil{return v,e}
 id:="web-"+stamp.Format("20060102-150405")+"-"+secret[:16]
 tmp,e:=os.MkdirTemp(b.dir,".partial-");if e!=nil{return v,e}
 defer os.RemoveAll(tmp)
 path:=filepath.Join(tmp,"monitor.db")
 if _,e=db.ExecContext(ctx,"VACUUM INTO ?",path);e!=nil{return v,e}
 if e=os.Chmod(path,0600);e!=nil{return v,e}
 if e=sanitizeTelegramBackup(ctx,path,stamp.Unix());e!=nil{return v,e}
 if e=backupQuickCheck(ctx,path);e!=nil{return v,e}
 f,st,e:=backupRegular(path);if e!=nil{return v,e}
 if st.Size()<=0||st.Size()>webBackupLimit-used{f.Close();return v,errWebBackupLimit}
 hash,e:=backupDigest(ctx,f);if e==nil{e=f.Sync()};f.Close();if e!=nil{return v,e}
 v=webBackupEntry{ID:id,Created:stamp.Unix(),Bytes:st.Size(),SHA256:hash}
 raw,e:=json.Marshal(v);if e!=nil{return v,e}
 mf,e:=os.OpenFile(filepath.Join(tmp,"manifest.json"),os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return v,e}
 if _,e=mf.Write(raw);e==nil{e=mf.Sync()};if closeErr:=mf.Close();e==nil{e=closeErr};if e!=nil{return v,e}
 if e=ctx.Err();e!=nil{return v,e}
 // Directory rename publishes the database and manifest together. A crash
 // before publication leaves only a private partial, never a downloadable file.
 if e=syncBackupDir(tmp);e!=nil{return v,e}
 if e=os.Rename(tmp,filepath.Join(b.dir,id));e!=nil{return v,e}
 if e=syncBackupDir(b.dir);e!=nil{return v,e}
 return v,nil
}
func syncBackupDir(path string)error{
 if runtime.GOOS=="windows"{return nil}
 f,e:=os.Open(path);if e!=nil{return e};defer f.Close();return f.Sync()
}
func(b *webBackups) remove(id string)error{
 if _,e:=b.entry(id);e!=nil{return e}
 path:=filepath.Join(b.dir,id);entries,e:=os.ReadDir(path);if e!=nil{return e}
 if len(entries)!=2{return errWebBackupInvalid}
 for _,d:=range entries{if !d.Type().IsRegular()||(d.Name()!="monitor.db"&&d.Name()!="manifest.json"){return errWebBackupInvalid}}
 // Hide from the list atomically, then remove only our two known files.
 tomb:=filepath.Join(b.dir,".deleted-"+id)
 if e=os.Rename(path,tomb);e!=nil{return e}
 if e=os.Remove(filepath.Join(tomb,"monitor.db"));e!=nil{return e}
 if e=os.Remove(filepath.Join(tomb,"manifest.json"));e!=nil{return e}
 if e=os.Remove(tomb);e!=nil{return e};return syncBackupDir(b.dir)
}
func appendManagementAudit(ctx context.Context,db *sql.DB,subject,action string)error{
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback();now:=time.Now()
 if e=appendManagementAuditTx(ctx,tx,subject,action,now);e!=nil{return e}
 return tx.Commit()
}
func appendManagementAuditTx(ctx context.Context,tx *sql.Tx,subject,action string,now time.Time)error{
 if _,e:=tx.ExecContext(ctx,"INSERT INTO management_audit(at,node,action) VALUES(?,?,?)",now.Unix(),subject,action);e!=nil{return e}
 _,e:=tx.ExecContext(ctx,"DELETE FROM management_audit WHERE id NOT IN (SELECT id FROM management_audit ORDER BY id DESC LIMIT 1000) OR at<?",now.Add(-180*24*time.Hour).Unix())
 return e
}
func registerWebBackups(mux *http.ServeMux,db *sql.DB,path string,authorized func(http.ResponseWriter,*http.Request)bool){
 b:=newWebBackups(db,path,os.Getenv("MONITOR_WEB_BACKUP_ENABLED")=="1")
 mux.HandleFunc("/api/v1/web-backups",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return}
  w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
  write:=func(v any){w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(v)}
  if r.Method=="GET"&&!b.enabled{write(map[string]any{"enabled":false,"entries":[]webBackupEntry{},"limit_bytes":webBackupLimit,"limit_count":webBackupCount});return}
  if !b.enabled{http.Error(w,"web backups disabled",403);return}
  if r.Method!="GET"&&r.Method!="POST"{http.Error(w,"method",405);return}
  if r.Method=="POST"&&(r.Header.Get("Origin")==""||!sameOrigin(r)){http.Error(w,"origin",403);return}
  if !b.mu.TryLock(){http.Error(w,"backup busy",409);return};defer b.mu.Unlock()
  if r.Method=="GET"{entries,used,e:=b.list();if e!=nil{http.Error(w,"backup directory requires local inspection",503);return};write(map[string]any{"enabled":true,"entries":entries,"used_bytes":used,"limit_bytes":webBackupLimit,"limit_count":webBackupCount});return}
  r.Body=http.MaxBytesReader(w,r.Body,4096);defer r.Body.Close()
  var in struct{Action string `json:"action"`;ID string `json:"id"`}
  if strings.HasPrefix(r.Header.Get("Content-Type"),"application/x-www-form-urlencoded"){
   if e:=r.ParseForm();e!=nil{http.Error(w,"invalid request",400);return};in.Action=r.PostForm.Get("action");in.ID=r.PostForm.Get("id")
   if in.Action!="download"{http.Error(w,"invalid form action",400);return}
  }else{d:=json.NewDecoder(r.Body);d.DisallowUnknownFields();if d.Decode(&in)!=nil{http.Error(w,"invalid request",400);return}}
  switch in.Action{case "create":if in.ID!=""{http.Error(w,"invalid id",400);return}
  case "verify","download","delete":if !webBackupID.MatchString(in.ID){http.Error(w,"invalid id",400);return}
  default:http.Error(w,"invalid action",400);return}
  // Extend only this endpoint's response deadline; all telemetry HTTP limits
  // remain unchanged. The reverse proxy may still impose a shorter timeout.
  _=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(90*time.Second))
  ctx,cancel:=context.WithTimeout(r.Context(),60*time.Second);defer cancel()
  subject:=in.ID;if subject==""{subject="web-backup"}
  if e:=appendManagementAudit(ctx,db,subject,"web_backup_"+in.Action+"_requested");e!=nil{http.Error(w,"audit unavailable",503);return}
  fail:=func(e error){log.Printf("web backup %s: %v",in.Action,e);if errors.Is(e,errWebBackupLimit){http.Error(w,"backup limit or disk guard",409)}else{http.Error(w,"backup failed; refresh status or inspect locally",503)}}
  switch in.Action{
  case "create":
   v,e:=b.create(ctx);if e!=nil{fail(e);return}
   if e=appendManagementAudit(ctx,db,v.ID,"web_backup_created");e!=nil{fail(e);return};write(v)
  case "verify","download":
   v,f,e:=b.verifiedFile(ctx,in.ID);if e!=nil{fail(e);return};defer f.Close()
   if in.Action=="verify"{if e=backupQuickCheck(ctx,filepath.Join(b.dir,v.ID,"monitor.db"));e!=nil{fail(e);return};if e=appendManagementAudit(ctx,db,v.ID,"web_backup_verified");e!=nil{fail(e);return};write(v);return}
   // A database that has stored a Bot credential is server-only. Even a
   // deleted token can persist in SQLite pages. Do not export such snapshots.
   private,e:=backupContainsTelegramSettings(ctx,filepath.Join(b.dir,v.ID,"monitor.db"))
   if e!=nil{fail(e);return};if private{http.Error(w,"backup contains server-only Telegram settings; use local backup",403);return}
   // No cache, no arbitrary path, no inline display. Contains credential
   // hashes and configuration: administrator must protect the downloaded file.
   if e=appendManagementAudit(ctx,db,v.ID,"web_backup_download_authorized");e!=nil{fail(e);return}
   w.Header().Set("Content-Type","application/octet-stream");w.Header().Set("Content-Disposition",fmt.Sprintf("attachment; filename=%q",v.ID+".db"));w.Header().Set("Content-Length",fmt.Sprint(v.Bytes));w.Header().Set("X-Backup-SHA256",v.SHA256)
   if _,e=io.CopyN(w,f,v.Bytes);e!=nil{log.Print("web backup download interrupted")}
  case "delete":
   if e:=b.remove(in.ID);e!=nil{fail(e);return}
   if e:=appendManagementAudit(ctx,db,in.ID,"web_backup_deleted");e!=nil{fail(e);return};w.WriteHeader(204)
  }
 })
}
