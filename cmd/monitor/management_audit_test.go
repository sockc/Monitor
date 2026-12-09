package main
import("context";"path/filepath";"testing";"time")
func TestManagementAuditAtomicCredentialRotation(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"audit.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 name,secret,e:=createRandomNodeCredential(ctx,db);if e!=nil{t.Fatal(e)}
 now:=time.Now().Unix();h:=digest(secret)
 if _,e=db.Exec("INSERT INTO agent_operation(id,node,credential_hash,instance,action,state,created,deadline,updated) VALUES('task',?,?,'instance','restart','dispatched',?,?,?)",name,h,now,now+120,now);e!=nil{t.Fatal(e)}
 if _,e=db.Exec("CREATE TRIGGER reject_audit BEFORE INSERT ON management_audit BEGIN SELECT RAISE(ABORT,'injected'); END");e!=nil{t.Fatal(e)}
 if _,e=rotateNodeCredential(ctx,db,name);e==nil{t.Fatal("audit failure ignored")}
 if _,ok:=exactOperationCredential(ctx,db,name,secret);!ok{t.Fatal("credential rotated despite rollback")}
 var state string;if e=db.QueryRow("SELECT state FROM agent_operation WHERE id='task'").Scan(&state);e!=nil||state!="dispatched"{t.Fatal(state,e)}
 if _,e=db.Exec("DROP TRIGGER reject_audit");e!=nil{t.Fatal(e)}
 replacement,e:=rotateNodeCredential(ctx,db,name);if e!=nil||replacement==secret{t.Fatal("rotation failed",e)}
 if _,ok:=exactOperationCredential(ctx,db,name,secret);ok{t.Fatal("old token accepted")}
 if e=db.QueryRow("SELECT state FROM agent_operation WHERE id='task'").Scan(&state);e!=nil||state!="unknown"{t.Fatal(state,e)}
 audit,e:=readManagementAudit(ctx,db);if e!=nil||len(audit)!=2||audit[0].Action!="node_credential_rotated"||audit[1].Action!="node_created"{t.Fatal(audit,e)}
}
