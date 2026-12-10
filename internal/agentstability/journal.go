// Package agentstability stores observed report failures, not confirmed
// Internet outages.
package agentstability

import (
 "bytes"
 "context"
 "crypto/rand"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "io"
 "log"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "time"
)
const MaxQueue=64
const MaxBatch=16
const MaxFile=65536
type Event struct{
 ID string `json:"id"`
 BootID string `json:"boot_id,omitempty"`
 Start int64 `json:"start"`
 End int64 `json:"end"`
 StartUptime uint64 `json:"start_uptime"`
 EndUptime uint64 `json:"end_uptime"`
 Kind string `json:"kind"`
 Interrupted bool `json:"interrupted"`
}
type Batch struct{Name string `json:"name"`;Events []Event `json:"events"`}
type state struct{Scope string `json:"scope"`;Open *Event `json:"open,omitempty"`;Pending []Event `json:"pending"`}
type Journal struct{state state;path,boot string;retry time.Time;client *http.Client;warned bool}
func ValidBootID(id string)bool{
 if len(id)!=36{return false}
 for i,c:=range id{if i==8||i==13||i==18||i==23{if c!='-'{return false}}else if !(c>='0'&&c<='9'||c>='a'&&c<='f'){return false}}
 return id!="00000000-0000-0000-0000-000000000000"
}
func ValidEvent(e Event)bool{
 if len(e.ID)!=32{return false}
 if _,err:=hex.DecodeString(e.ID);err!=nil||strings.ToLower(e.ID)!=e.ID{return false}
 if e.BootID!=""&&!ValidBootID(e.BootID){return false}
 if e.Start<=0||e.End<e.Start||e.End-e.Start>366*86400||e.EndUptime<e.StartUptime||e.EndUptime>150*365*86400{return false}
 return e.Kind=="transport"||e.Kind=="http"||e.Kind=="mixed"
}
func SystemBootID()string{
 b,e:=os.ReadFile("/proc/sys/kernel/random/boot_id");if e!=nil{return ""}
 id:=strings.TrimSpace(string(b));if ValidBootID(id){return id};return ""
}
func DefaultDir()string{
 if runtime.GOOS=="windows"{if p:=os.Getenv("ProgramData");p!=""{return filepath.Join(p,"Monitor")};return ""}
 return "/var/lib/monitor-agent"
}
func NewJournal(dir,server,name,token,boot string)*Journal{
 if !ValidBootID(boot){boot=""}
 hash:=sha256.Sum256([]byte(strings.TrimRight(server,"/")+"\x00"+name+"\x00"+token))
 j:=&Journal{boot:boot,state:state{Scope:hex.EncodeToString(hash[:])},client:&http.Client{Timeout:3*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}}
 if dir==""{return j}
 if dir=="/tmp/monitor-agent-stability"{_ = os.Mkdir(dir,0700)}
 info,e:=os.Lstat(dir)
 if e!=nil||!info.IsDir()||info.Mode()&os.ModeSymlink!=0||(runtime.GOOS!="windows"&&info.Mode().Perm()&0077!=0){log.Print("Agent stability journal unavailable; using memory only");return j}
 j.path=filepath.Join(dir,"stability-v1.json")
 info,e=os.Lstat(j.path)
 if os.IsNotExist(e){return j}
 if e!=nil||!info.Mode().IsRegular()||info.Size()>MaxFile||(runtime.GOOS!="windows"&&info.Mode().Perm()&0077!=0){j.path="";log.Print("Agent stability journal unsafe; using memory only");return j}
 f,e:=os.Open(j.path);if e!=nil{j.path="";return j};defer f.Close()
 var old state
 if e=json.NewDecoder(io.LimitReader(f,MaxFile)).Decode(&old);e!=nil||len(old.Pending)>MaxQueue{j.path="";log.Print("Agent stability journal invalid; using memory only");return j}
 if old.Scope!=j.state.Scope{return j}
 for _,event:=range old.Pending{if !ValidEvent(event){j.path="";log.Print("Agent stability journal invalid event; using memory only");return j}}
 j.state.Pending=old.Pending
 if old.Open!=nil&&boot!=""&&old.Open.BootID==boot{
  probe:=*old.Open;probe.End=probe.Start;probe.EndUptime=probe.StartUptime
  if ValidEvent(probe){j.state.Open=old.Open;j.state.Open.Interrupted=true}
 }
 return j
}
func (j *Journal)BootID()string{return j.boot}
func (j *Journal)save(){
 if j.path==""{return}
 b,e:=json.Marshal(j.state);if e!=nil||len(b)>MaxFile{return}
 f,e:=os.CreateTemp(filepath.Dir(j.path),".stability-*")
 if e==nil{
  name:=f.Name();defer os.Remove(name)
  if e=f.Chmod(0600);e==nil{_,e=f.Write(b)}
  if e==nil{e=f.Sync()}
  if ce:=f.Close();e==nil{e=ce}
  if e==nil{e=os.Rename(name,j.path)}
 }
 if e!=nil&&!j.warned{j.warned=true;log.Print("Agent stability journal write failed; pending events remain in memory")}
 if e==nil{j.warned=false}
}
func (j *Journal)Failure(at time.Time,uptime uint64,kind string){
 if kind!="transport"&&kind!="http"{return}
 if j.state.Open!=nil{
  if j.state.Open.Kind!=kind&&j.state.Open.Kind!="mixed"{j.state.Open.Kind="mixed";j.save()}
  return
 }
 b:=make([]byte,16);if _,e:=rand.Read(b);e!=nil{return}
 j.state.Open=&Event{ID:hex.EncodeToString(b),BootID:j.boot,Start:at.Unix(),StartUptime:uptime,Kind:kind}
 j.save()
}
func (j *Journal)Recovery(at time.Time,uptime uint64){
 if j.state.Open==nil{return}
 e:=*j.state.Open;j.state.Open=nil;e.End=at.Unix();e.EndUptime=uptime
 if ValidEvent(e){
  delta:=e.End-e.Start-int64(e.EndUptime-e.StartUptime)
  if delta>15||delta< -15{e.Interrupted=true}
  if len(j.state.Pending)>=MaxQueue{j.state.Pending=j.state.Pending[1:];log.Print("Agent stability pending limit reached; oldest event discarded")}
  j.state.Pending=append(j.state.Pending,e)
 }else{log.Print("Agent stability invalid or cross-boot interval discarded")}
 j.save()
}
func (j *Journal)Flush(ctx context.Context,server,name,token string){
 if len(j.state.Pending)==0||time.Now().Before(j.retry)||ctx.Err()!=nil{return}
 u,e:=url.Parse(server)
 if e!=nil||u.User!=nil||u.Hostname()==""||u.RawQuery!=""||u.Fragment!=""||(u.Scheme!="https"&&!(u.Scheme=="http"&&u.Hostname()=="127.0.0.1")){return}
 count:=len(j.state.Pending);if count>MaxBatch{count=MaxBatch}
 body,e:=json.Marshal(Batch{Name:name,Events:j.state.Pending[:count]});if e!=nil{return}
 req,e:=http.NewRequestWithContext(ctx,"POST",strings.TrimRight(server,"/")+"/api/v1/agent-stability",bytes.NewReader(body));if e!=nil{return}
 req.Header.Set("Authorization","Bearer "+token);req.Header.Set("Content-Type","application/json")
 j.retry=time.Now().Add(time.Minute)
 res,e:=j.client.Do(req);if e!=nil{return}
 defer res.Body.Close();io.Copy(io.Discard,io.LimitReader(res.Body,512))
 if res.StatusCode==204&&res.Header.Get("X-Monitor-Stability-Ack")=="1"{j.state.Pending=j.state.Pending[count:];j.save()}else if res.StatusCode!=404{log.Printf("Agent stability upload not acknowledged: HTTP %d",res.StatusCode)}
}
