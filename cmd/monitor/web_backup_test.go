package main
import("context";"encoding/json";"net/http";"net/http/httptest";"os";"path/filepath";"runtime";"strings";"testing")
func TestWebBackupLifecycle(t *testing.T){
 if runtime.GOOS!="linux"{t.Skip("web backups Linux only")}
 ctx:=context.Background();path:=filepath.Join(t.TempDir(),"main.db");db,e:=openDB(path);if e!=nil{t.Fatal(e)};defer db.Close()
 if _,e=db.Exec("CREATE TABLE backup_fixture(k TEXT PRIMARY KEY,v TEXT);INSERT INTO backup_fixture VALUES('committed','wal snapshot')");e!=nil{t.Fatal(e)}
 b:=newWebBackups(db,path,true)
 v,e:=b.create(ctx);if e!=nil{t.Fatal(e)}
 entries,used,e:=b.list();if e!=nil||len(entries)!=1||entries[0]!=v||used!=v.Bytes{t.Fatal(entries,used,e)}
 _,f,e:=b.verifiedFile(ctx,v.ID);if e!=nil{t.Fatal(e)};f.Close()
 snapshot:=filepath.Join(b.dir,v.ID,"monitor.db");copyDB,e:=backupReadDB(snapshot,true);if e!=nil{t.Fatal(e)}
 var got string;if e=copyDB.QueryRow("SELECT v FROM backup_fixture WHERE k='committed'").Scan(&got);e!=nil||got!="wal snapshot"{t.Fatal(got,e)};copyDB.Close()
 if _,e=db.Exec("UPDATE backup_fixture SET v='new'");e!=nil{t.Fatal(e)}
 if e=backupQuickCheck(ctx,snapshot);e!=nil{t.Fatal(e)}
 if _,_,e=b.verifiedFile(ctx,"../../main");e==nil{t.Fatal("path traversal")}
 corrupt,e:=os.OpenFile(snapshot,os.O_WRONLY,0600);if e!=nil{t.Fatal(e)};if _,e=corrupt.WriteAt([]byte("BAD!"),0);e!=nil{t.Fatal(e)};corrupt.Close()
 if _,_,e=b.verifiedFile(ctx,v.ID);e==nil{t.Fatal("corruption accepted")}
 if e=b.remove(v.ID);e!=nil{t.Fatal(e)}
 if _,e=os.Stat(path);e!=nil{t.Fatal("source modified",e)}
 if e=db.QueryRow("SELECT v FROM backup_fixture WHERE k='committed'").Scan(&got);e!=nil||got!="new"{t.Fatal(got,e)}
 for i:=0;i<3;i++{if _,e=b.create(ctx);e!=nil{t.Fatal(i,e)}}
 if _,e=b.create(ctx);e!=errWebBackupLimit{t.Fatal("retention cap",e)}
 entries,_,e=b.list();if e!=nil||len(entries)!=3{t.Fatal(entries,e)}
 if e=os.Symlink(path,filepath.Join(b.dir,"foreign"));e!=nil{t.Fatal(e)}
 if _,_,e=b.list();e==nil{t.Fatal("unexpected path ignored")}
}
func TestWebBackupHTTP(t *testing.T){
 path:=filepath.Join(t.TempDir(),"main.db");db,e:=openDB(path);if e!=nil{t.Fatal(e)};defer db.Close()
 auth:=func(w http.ResponseWriter,r *http.Request)bool{if r.Header.Get("X-Test")!="admin"{w.WriteHeader(401);return false};return true}
 send:=func(mux *http.ServeMux,method,body,origin string,admin bool)*httptest.ResponseRecorder{r:=httptest.NewRequest(method,"https://monitor.test/api/v1/web-backups",strings.NewReader(body));if admin{r.Header.Set("X-Test","admin")};r.Header.Set("Origin",origin);r.Header.Set("Content-Type","application/json");w:=httptest.NewRecorder();mux.ServeHTTP(w,r);return w}
 t.Setenv("MONITOR_WEB_BACKUP_ENABLED","0");mux:=http.NewServeMux();registerWebBackups(mux,db,path,auth)
 if w:=send(mux,"GET","","",false);w.Code!=401{t.Fatal(w.Code)}
 if w:=send(mux,"GET","","",true);w.Code!=200||!strings.Contains(w.Body.String(),`"enabled":false`){t.Fatal(w.Code,w.Body.String())}
 if w:=send(mux,"POST",`{"action":"create"}`,"https://monitor.test",true);w.Code!=403{t.Fatal(w.Code)}
 if runtime.GOOS!="linux"{return}
 t.Setenv("MONITOR_WEB_BACKUP_ENABLED","1");mux=http.NewServeMux();registerWebBackups(mux,db,path,auth)
 for _,origin:=range []string{"","https://other.test"}{if w:=send(mux,"POST",`{"action":"create"}`,origin,true);w.Code!=403{t.Fatal(w.Code)}}
 if w:=send(mux,"POST",`{"action":"download","id":"../../main.db"}`,"https://monitor.test",true);w.Code!=400{t.Fatal(w.Code)}
 if w:=send(mux,"POST",`{"action":"create","path":"/etc/passwd"}`,"https://monitor.test",true);w.Code!=400{t.Fatal(w.Code)}
 w:=send(mux,"POST",`{"action":"create"}`,"https://monitor.test",true);if w.Code!=200{t.Fatal(w.Code,w.Body.String())}
 var v webBackupEntry;if e=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)}
 w=send(mux,"POST",`{"action":"verify","id":"`+v.ID+`"}`,"https://monitor.test",true);if w.Code!=200{t.Fatal(w.Code,w.Body.String())}
 w=send(mux,"POST",`{"action":"download","id":"`+v.ID+`"}`,"https://monitor.test",true);if w.Code!=200||w.Header().Get("X-Backup-SHA256")!=v.SHA256||!strings.Contains(w.Header().Get("Content-Disposition"),"attachment")||int64(w.Body.Len())!=v.Bytes{t.Fatal(w.Code,w.Header(),w.Body.Len())}
 w=send(mux,"POST",`{"action":"delete","id":"`+v.ID+`"}`,"https://monitor.test",true);if w.Code!=204{t.Fatal(w.Code,w.Body.String())}
 audit,e:=readManagementAudit(context.Background(),db);if e!=nil||len(audit)!=8{t.Fatal(audit,e)}
}
