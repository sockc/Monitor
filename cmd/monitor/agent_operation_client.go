package main
import(
 "bytes"
 "context"
 "encoding/json"
 "io"
 "log"
 "net/http"
 "net/url"
 "os"
 "runtime"
 "strings"
 "time"
)
func agentRestartOptIn()bool{
 return runtime.GOOS=="linux"&&os.Getenv("MONITOR_REMOTE_RESTART")=="1"&&os.Getenv("INVOCATION_ID")!=""
}
// Local operator explicitly enables this for a Restart=on-failure systemd unit.
// The only executable effect is terminating this Agent process with a nonzero
// status. No downloaded script, root helper, shell, or host reboot.
func runAgentOperations(ctx context.Context,server,name,token string){
 u,e:=url.Parse(server);if e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""{return}
 instance,e:=randomSecret();if e!=nil{return}
 client:=&http.Client{Timeout:5*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 defer client.CloseIdleConnections()
 poll:=func()bool{
  body,_:=json.Marshal(operationPoll{Name:name,Instance:instance,Capability:"restart-v1"})
  req,e:=http.NewRequestWithContext(ctx,http.MethodPost,strings.TrimRight(server,"/")+"/api/v1/agent-operation/poll",bytes.NewReader(body));if e!=nil{return false}
  req.Header.Set("Authorization","Bearer "+token);req.Header.Set("Content-Type","application/json")
  res,e:=client.Do(req);if e!=nil{return false};defer res.Body.Close()
  if res.StatusCode!=200{return false}
  var a AgentOperation;dec:=json.NewDecoder(io.LimitReader(res.Body,4096));dec.DisallowUnknownFields()
  if dec.Decode(&a)!=nil||!validInstance(a.ID)||a.Node!=name||a.Action!="restart"||a.State!="dispatched"||a.Deadline<=time.Now().Unix(){return false}
  return true
 }
 // Delay until the first normal telemetry report has established identity.
 ticker:=time.NewTicker(10*time.Second);defer ticker.Stop()
 for{select{case <-ctx.Done():return;case <-ticker.C:if poll(){log.Print("authorized Agent restart requested");os.Exit(75)}}}
}
