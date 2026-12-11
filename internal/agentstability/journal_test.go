package agentstability

import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)
const bootA="11111111-1111-1111-1111-111111111111"
const bootB="22222222-2222-2222-2222-222222222222"
func privateTemp(t *testing.T)string{t.Helper();p:=t.TempDir();if e:=os.Chmod(p,0700);e!=nil{t.Fatal(e)};return p}
func TestJournalRestartReplayAndAck(t *testing.T){
 dir:=privateTemp(t)
 status,ack:=404,false
 var mu sync.Mutex
 var batches []Batch
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path!="/api/v1/agent-stability"||r.Header.Get("Authorization")!="Bearer secret"{t.Error("bad request")}
  var b Batch;if e:=json.NewDecoder(r.Body).Decode(&b);e!=nil{t.Error(e)}
  mu.Lock();defer mu.Unlock()
  batches=append(batches,b)
  if ack{w.Header().Set("X-Monitor-Stability-Ack","1")};w.WriteHeader(status)
 }));defer server.Close()
 base:=time.Unix(1796860800,0)
 j:=NewJournal(dir,server.URL,"node","secret",bootA)
 j.Failure(base,100,"transport")
 id:=j.state.Open.ID
 j.Failure(base.Add(5*time.Second),105,"http")
 j.Failure(base.Add(10*time.Second),110,"transport")
 j=NewJournal(dir,server.URL,"node","secret",bootA)
 if j.state.Open==nil||j.state.Open.ID!=id||j.state.Open.Kind!="mixed"||!j.state.Open.Interrupted{t.Fatal(j.state)}
 j.Recovery(base.Add(70*time.Second),170)
 if len(j.state.Pending)!=1||j.state.Pending[0].End-j.state.Pending[0].Start!=70{t.Fatal(j.state)}
 j.Flush(context.Background(),server.URL,"node","secret")
 mu.Lock();valid:=len(batches)==1;mu.Unlock()
 if len(j.state.Pending)!=1||!valid{t.Fatal(j.state)}
 mu.Lock();status=204;mu.Unlock();j.retry=time.Time{}
 j.Flush(context.Background(),server.URL,"node","secret")
 if len(j.state.Pending)!=1{t.Fatal("generic 204 lost event")}
 mu.Lock();ack=true;mu.Unlock();j.retry=time.Time{}
 j.Flush(context.Background(),server.URL,"node","secret")
 mu.Lock();valid=len(batches)==3&&len(batches[0].Events)==1&&len(batches[2].Events)==1&&batches[0].Events[0]==batches[2].Events[0];mu.Unlock()
 if len(j.state.Pending)!=0||!valid{t.Fatal(j.state)}
 j=NewJournal(dir,server.URL,"node","secret",bootA)
 if len(j.state.Pending)!=0||j.state.Open!=nil{t.Fatal(j.state)}
 raw,e:=os.ReadFile(filepath.Join(dir,"stability-v1.json"));if e!=nil||strings.Contains(string(raw),"secret"){t.Fatal(e)}
}
func TestJournalBootChangeCredentialAndBounds(t *testing.T){
 dir:=privateTemp(t);base:=time.Unix(1796860800,0)
 j:=NewJournal(dir,"https://monitor.test","node","secret",bootA)
 j.Failure(base,100,"http");j.Recovery(base.Add(time.Second),101)
 j.Failure(base.Add(5*time.Second),105,"transport")
 j=NewJournal(dir,"https://monitor.test","node","secret",bootB)
 if len(j.state.Pending)!=1||j.state.Open!=nil{t.Fatal(j.state)}
 j=NewJournal(dir,"https://monitor.test","node","different",bootB)
 if len(j.state.Pending)!=0||j.state.Open!=nil{t.Fatal(j.state)}
 for i:=0;i<MaxQueue+3;i++{at:=base.Add(time.Duration(i*10)*time.Second);j.Failure(at,uint64(i*10+100),"transport");j.Recovery(at.Add(time.Second),uint64(i*10+101))}
 if len(j.state.Pending)!=MaxQueue||j.state.Pending[0].Start!=base.Unix()+30{t.Fatal(j.state)}
 j.Failure(base.Add(1000*time.Second),2000,"transport");j.Recovery(base.Add(1001*time.Second),1)
 if len(j.state.Pending)!=MaxQueue{t.Fatal("cross-boot interval counted")}
}
func TestJournalNoBootIDDoesNotResumeOpenEvent(t *testing.T){
 dir:=privateTemp(t);base:=time.Unix(1796860800,0)
 j:=NewJournal(dir,"https://monitor.test","node","secret","")
 j.Failure(base,100,"http");j.Recovery(base.Add(time.Second),101);j.Failure(base.Add(5*time.Second),105,"transport")
 j=NewJournal(dir,"https://monitor.test","node","secret","")
 if len(j.state.Pending)!=1||j.state.Open!=nil{t.Fatal(j.state)}
}
func TestJournalRedirectNeverAcknowledged(t *testing.T){
 var redirected atomic.Bool
 other:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){redirected.Store(true);w.Header().Set("X-Monitor-Stability-Ack","1");w.WriteHeader(204)}));defer other.Close()
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){http.Redirect(w,r,other.URL,307)}));defer server.Close()
 j:=NewJournal("",server.URL,"node","secret",bootA);base:=time.Unix(1796860800,0)
 j.Failure(base,100,"transport");j.Recovery(base.Add(time.Second),101);j.Flush(context.Background(),server.URL,"node","secret")
 if redirected.Load()||len(j.state.Pending)!=1{t.Fatal(redirected.Load(),j.state)}
}
