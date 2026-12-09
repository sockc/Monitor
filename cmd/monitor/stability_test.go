package main

import (
 "context"
 "net"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)

func TestWebhookPublicAddresses(t *testing.T){
 for _,raw:=range []string{"127.0.0.1","10.0.0.1","169.254.169.254","100.64.1.2","::1","::ffff:127.0.0.1","fc00::1","fe80::1","64:ff9b::a00:1"}{
  if publicWebhookIP(net.ParseIP(raw)){t.Errorf("accepted non-public address %s",raw)}
 }
 for _,raw:=range []string{"8.8.8.8","2606:4700:4700::1111"}{
  if !publicWebhookIP(net.ParseIP(raw)){t.Errorf("rejected public address %s",raw)}
 }
 if _,err:=webhookDial(context.Background(),"tcp","127.0.0.1:443");err==nil{t.Fatal("dialed non-public address")}
}
func TestAuthAttemptExpiry(t *testing.T){
 now:=time.Now()
 a:=&Auth{tries:map[string]attempt{
  "old":{failures:3,updated:now.Add(-time.Hour)},
  "new":{failures:1,updated:now.Add(-time.Minute)},
  "blocked":{blocked:now.Add(time.Minute),updated:now.Add(-time.Hour)},
 }}
 a.pruneAttempts(now)
 if len(a.tries)!=2||a.tries["new"].failures!=1||a.tries["blocked"].blocked.IsZero(){t.Fatalf("unexpected attempts %+v",a.tries)}
 for i:=0;i<5;i++{a.failed("test")}
 if !a.limited("test"){t.Fatal("five failures did not block login")}
}
func TestSessionIssuePrunesExpired(t *testing.T){
 db:=testUptimeDB(t)
 a,err:=newAuth(db,"");if err!=nil{t.Fatal(err)}
 now:=time.Now().Unix()
 if _,err=db.Exec("INSERT INTO admin_sessions(token_hash,expires) VALUES('expired',?),('active',?)",now-1,now+3600);err!=nil{t.Fatal(err)}
 if err=a.issue(httptest.NewRecorder(),httptest.NewRequest(http.MethodGet,"https://monitor.example.com/",nil));err!=nil{t.Fatal(err)}
 var count int
 if err=db.QueryRow("SELECT COUNT(*) FROM admin_sessions").Scan(&count);err!=nil||count!=2{t.Fatalf("session count %d err %v",count,err)}
 if err=db.QueryRow("SELECT COUNT(*) FROM admin_sessions WHERE token_hash='active'").Scan(&count);err!=nil||count!=1{t.Fatalf("active session missing %d %v",count,err)}
}
func TestAlertLoopStops(t *testing.T){
 db:=testUptimeDB(t)
 ctx,cancel:=context.WithCancel(context.Background())
 done:=make(chan struct{})
 go func(){startAlertLoop(ctx,&Store{db:db});close(done)}()
 cancel()
 select{case <-done:case <-time.After(time.Second):t.Fatal("alert loop did not stop")}
}
