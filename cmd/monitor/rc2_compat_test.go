package main
import("context";"testing";"time";"path/filepath")
func TestRC2RestorePendingAndRevoke(t *testing.T){
 path:=filepath.Join(t.TempDir(),"monitor.db");db,e:=openDB(path);if e!=nil{t.Fatal(e)}
 ctx:=context.Background();name,secret,e:=createRandomNodeCredential(ctx,db);if e!=nil{t.Fatal(e)}
 revoked,_,e:=createRandomNodeCredential(ctx,db);if e!=nil{t.Fatal(e)}
 if e=revokeNode(ctx,db,revoked);e!=nil{t.Fatal(e)}
 if e=db.Close();e!=nil{t.Fatal(e)}
 db,e=openDB(path);if e!=nil{t.Fatal(e)};defer db.Close()
 s:=&Store{db:db,Nodes:map[string]Node{revoked:{Sample:Sample{Name:revoked}}}}
 if e=restoreNodes(s);e!=nil{t.Fatal(e)}
 if len(s.Nodes)!=1||s.Nodes[name].Name!=name||!s.Nodes[name].LastSeen.IsZero(){t.Fatalf("roster %+v",s.Nodes)}
 if !validNodeToken(ctx,db,name,secret,"legacy"){t.Fatal("credential lost")}
 sample:=Sample{Name:name,Timestamp:time.Now(),RxBytes:1}
 if a,w,e:=ingestSample(ctx,db,sample,secret,"legacy");e!=nil||!a||!w{t.Fatalf("ingest %v %v %v",a,w,e)}
}
func TestRC2RevokedSummaryHidden(t *testing.T){
 db:=testUptimeDB(t);ctx:=context.Background()
 if e:=setNodeLimits(ctx,db,NodeLimits{Name:"node",Timezone:"UTC",QuotaGB:1});e!=nil{t.Fatal(e)}
 if _,e:=db.Exec("INSERT INTO traffic_quarter(name,ts,rx,tx) VALUES(?,?,1,2)","node",time.Now().Unix()/900*900);e!=nil{t.Fatal(e)}
 if e:=revokeNode(ctx,db,"node");e!=nil{t.Fatal(e)}
 if m,e:=periodTraffic(ctx,db);e!=nil||len(m)!=0{t.Fatalf("revoked summary %v %v",m,e)}
 var n int;if e:=db.QueryRow("SELECT COUNT(*) FROM traffic_quarter").Scan(&n);e!=nil||n!=1{t.Fatalf("history lost %d %v",n,e)}
}
