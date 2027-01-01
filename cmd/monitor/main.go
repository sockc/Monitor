package main

import (
 "context"
 "crypto/subtle"
 "errors"
 
 "encoding/json"
 "database/sql"
 _ "modernc.org/sqlite"
 _ "time/tzdata"
 "flag"
 "fmt"
 "html/template"
 "log"
 "net"
 "net/http"
 "os"
 "os/signal"
 "path/filepath"
 "runtime"
 "strconv"
 "strings"
 "sync"
 "syscall"
 "time"
)


func validIPFamily(raw string,family int)bool{
 if !validPublicIP(raw){return false}
 parsed:=net.ParseIP(raw)
 if parsed==nil{return false}
 if family==4{return parsed.To4()!=nil}
 if family==6{return parsed.To4()==nil && parsed.To16()!=nil}
 return false
}

const monitorVersion="v0.9.33"
type Sample struct {
 Name string `json:"name"`
 Hostname string `json:"hostname"`
 OS string `json:"os"`
 Arch string `json:"arch"`
 AgentVersion string `json:"agent_version,omitempty"`
 BootID string `json:"boot_id,omitempty"`
 ReportIntervalSeconds int64 `json:"report_interval_seconds,omitempty"`
 NetworkRTTMS *float64 `json:"network_rtt_ms,omitempty"`
 NetworkFailurePercent *float64 `json:"network_failure_percent,omitempty"`
 NetworkICMPLossPercent *float64 `json:"network_icmp_loss_percent,omitempty"`
 NetworkCheckedAt int64 `json:"network_checked_at,omitempty"`
 TemperatureC *float64 `json:"temperature_c,omitempty"`
 WANInterface string `json:"wan_interface,omitempty"`
 WAN6Interface string `json:"wan6_interface,omitempty"`
 OverlayFree uint64 `json:"overlay_free,omitempty"`
 WANUptime *uint64 `json:"wan_uptime,omitempty"`
 LANNeighbors *uint64 `json:"lan_neighbors,omitempty"`
 ConntrackCount *uint64 `json:"conntrack_count,omitempty"`
 ConntrackMax *uint64 `json:"conntrack_max,omitempty"`
 PublicIP string `json:"public_ip,omitempty"`
 AutoLocation string `json:"auto_location,omitempty"`
 CountryCode string `json:"country_code,omitempty"`
 WANIPSource string `json:"wan_ip_source,omitempty"`
 WANIPv4 string `json:"wan_ipv4,omitempty"`
 WANIPv6 string `json:"wan_ipv6,omitempty"`
 WANIPv6PD string `json:"wan_ipv6_pd,omitempty"`
 PublicIPv4 string `json:"public_ipv4,omitempty"`
 PublicIPv6 string `json:"public_ipv6,omitempty"`
 CPUCores int `json:"cpu_cores,omitempty"`
 CPUModel string `json:"cpu_model,omitempty"`
 Load1 float64 `json:"load1,omitempty"`
 Load5 float64 `json:"load5,omitempty"`
 Load15 float64 `json:"load15,omitempty"`
 SwapTotal uint64 `json:"swap_total,omitempty"`
 SwapUsed uint64 `json:"swap_used,omitempty"`
 DiskReadBytes uint64 `json:"disk_read_bytes,omitempty"`
 DiskWriteBytes uint64 `json:"disk_write_bytes,omitempty"`
 MemoryTotal uint64 `json:"memory_total,omitempty"`
 MemoryUsed uint64 `json:"memory_used,omitempty"`
 FixedDisks []FixedDisk `json:"fixed_disks,omitempty"`
 DiskTotal uint64 `json:"disk_total,omitempty"`
 DiskUsed uint64 `json:"disk_used,omitempty"`
 CPU float64 `json:"cpu"`
 Memory float64 `json:"memory"`
 Disk float64 `json:"disk"`
 RxBytes uint64 `json:"rx_bytes"`
 TxBytes uint64 `json:"tx_bytes"`
 Uptime uint64 `json:"uptime"`
 Timestamp time.Time `json:"timestamp"`
}
type Node struct { Sample; LastSeen time.Time `json:"last_seen"`; RxSpeed float64 `json:"rx_speed"`; TxSpeed float64 `json:"tx_speed"`;DiskReadSpeed float64 `json:"disk_read_speed"`;DiskWriteSpeed float64 `json:"disk_write_speed"` }
type Store struct { sync.RWMutex; Nodes map[string]Node `json:"nodes"`; file string; db *sql.DB; periodCache periodSummaryCache; resources *resourceBuffer }
func (s *Store) save() error {
 s.RLock(); b,e:=json.MarshalIndent(s.Nodes,"","  ");s.RUnlock();if e!=nil{return e}
 if e=os.MkdirAll(filepath.Dir(s.file),0700);e!=nil{return e}
 f,e:=os.CreateTemp(filepath.Dir(s.file),".monitor-*");if e!=nil{return e}
 defer os.Remove(f.Name())
 if e=f.Chmod(0600);e!=nil{f.Close();return e}
 if _,e=f.Write(b);e!=nil{f.Close();return e}
 if e=f.Sync();e!=nil{f.Close();return e}
 if e=f.Close();e!=nil{return e}
 return os.Rename(f.Name(),s.file)
}
func env(k, fallback string)string {if x:=os.Getenv(k);x!=""{return x};return fallback}
func equal(a,b string)bool{return subtle.ConstantTimeCompare([]byte(a),[]byte(b))==1}
// loadAgentConfig accepts a tightly scoped, administrator-protected file.
// The credentials are deliberately not supplied in the Windows service command line.
func loadAgentConfig(path string)error{
 data,err:=os.ReadFile(path);if err!=nil{return fmt.Errorf("read Agent config: %w",err)}
 if len(data)>8192{return fmt.Errorf("Agent config exceeds 8 KiB")}
 for _,line:=range strings.Split(string(data),"\n"){
  line=strings.TrimSuffix(line,"\r")
  if line==""||strings.HasPrefix(line,"#"){continue}
  key,value,found:=strings.Cut(line,"=")
  if !found||value==""||strings.ContainsRune(value,'\x00'){return fmt.Errorf("invalid Agent config line")}
  switch key{
  case "MONITOR_SERVER","MONITOR_NODE_NAME","MONITOR_AGENT_TOKEN":
   if err:=os.Setenv(key,value);err!=nil{return err}
  default:return fmt.Errorf("unexpected Agent config key %q",key)
  }
 }
 return nil
}
func main(){
 versionFlag:=flag.Bool("version",false,"print Monitor version")
 mode:=flag.String("mode","server","server or agent")
 listen:=flag.String("listen",env("MONITOR_LISTEN","127.0.0.1:8090"),"HTTP listen address")
 server:=flag.String("server","","agent server URL, e.g. https://monitor.example.com")
 name:=flag.String("name","","agent display name")
 token:=flag.String("token","","shared ingestion token (or MONITOR_AGENT_TOKEN)")
 interval:=flag.Duration("interval",5*time.Second,"agent report interval")
 configFile:=flag.String("config","","Agent credentials file (restricted to Administrators and SYSTEM)")
 file:=flag.String("data","/var/lib/monitor/nodes.json","legacy snapshot file")
 dbpath:=flag.String("db","/var/lib/monitor/monitor.db","SQLite database file")
 flag.Parse()
 if *versionFlag{fmt.Println(monitorVersion);return}
 if *mode=="agent"&&*configFile!=""{if err:=loadAgentConfig(*configFile);err!=nil{log.Fatal(err)}}
 key:=*token;if key==""{key=os.Getenv("MONITOR_AGENT_TOKEN")}
 if key==""{log.Fatal("set -token or MONITOR_AGENT_TOKEN")}
 if *mode=="agent" {runAgentPlatform(*server,*name,key,*interval);return}
 if *mode!="server"{log.Fatal("unknown mode")}
 admin:=os.Getenv("MONITOR_ADMIN_TOKEN")
 s:=&Store{Nodes:map[string]Node{},file:*file}
 db,e:=openDB(*dbpath);if e!=nil{log.Fatal(e)};defer db.Close();s.db=db
 if e:=alertSchema(db);e!=nil{log.Fatal(e)}
 if removed,e:=purgeRevokedAlerts(context.Background(),db);e!=nil{log.Fatalf("cleanup revoked-node alerts: %v",e)}else if removed>0{log.Printf("cleaned %d legacy alerts from deleted nodes",removed)}
 if b,e:=os.ReadFile(*file);e==nil{if e=json.Unmarshal(b,&s.Nodes);e!=nil{log.Printf("invalid data file: %v",e)}}
 if e:=restoreNodes(s);e!=nil{log.Fatalf("restore nodes: %v",e)}
 policies,e:=readStoragePolicies(context.Background(),db);if e!=nil{log.Fatalf("storage policy: %v",e)};s.resources=newResourceBuffer(policies,*dbpath)
 s.resources.check(context.Background(),db,time.Now())
 auth,err:=newAuth(db,admin);if err!=nil{log.Fatal(err)}
 mux:=http.NewServeMux()
 mux.Handle("/static/",staticHandler())
 mux.HandleFunc("/healthz",func(w http.ResponseWriter,r *http.Request){w.Write([]byte("ok"))})
 mux.HandleFunc("/api/v1/ingest",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST"{http.Error(w,"method",405);return}
  if !strings.HasPrefix(r.Header.Get("Authorization"),"Bearer "){http.Error(w,"unauthorized",401);return}
  r.Body=http.MaxBytesReader(w,r.Body,16*1024)
  defer r.Body.Close()
  var sample Sample
  if e:=json.NewDecoder(r.Body).Decode(&sample);e!=nil{http.Error(w,"invalid JSON",400);return}
  if len(sample.Name)<1||len(sample.Name)>100||sample.CPU<0||sample.CPU>100||sample.Memory<0||sample.Memory>100||sample.Disk<0||sample.Disk>100||sample.CPUCores<0||sample.CPUCores>4096||sample.MemoryUsed>sample.MemoryTotal||sample.DiskUsed>sample.DiskTotal||sample.SwapUsed>sample.SwapTotal||(sample.TemperatureC!=nil&&(*sample.TemperatureC<=0||*sample.TemperatureC>125))||len(sample.WANInterface)>32||len(sample.WAN6Interface)>32||(sample.NetworkRTTMS!=nil&&(*sample.NetworkRTTMS<0||*sample.NetworkRTTMS>5000))||(sample.NetworkFailurePercent!=nil&&(*sample.NetworkFailurePercent<0||*sample.NetworkFailurePercent>100))||(sample.NetworkICMPLossPercent!=nil&&(*sample.NetworkICMPLossPercent<0||*sample.NetworkICMPLossPercent>100))||len(sample.CPUModel)>256||len(sample.AgentVersion)>32||len([]rune(sample.AutoLocation))>140||len(sample.PublicIP)>45||len(sample.CountryCode)>2||len(sample.PublicIPv4)>15||len(sample.PublicIPv6)>45||(sample.PublicIPv4!=""&&!validIPFamily(sample.PublicIPv4,4))||(sample.PublicIPv6!=""&&!validIPFamily(sample.PublicIPv6,6)){http.Error(w,"invalid sample",400);return}
  if !validWANIPSample(sample){http.Error(w,"invalid WAN address sample",400);return}
  if !validFixedDisks(sample.FixedDisks){http.Error(w,"invalid fixed disks",400);return}
  if sample.BootID!=""&&!validStabilityBootID(sample.BootID){http.Error(w,"invalid boot id",400);return}
  if sample.ReportIntervalSeconds<0||sample.ReportIntervalSeconds>86400{sample.ReportIntervalSeconds=0}
  // Keep deletion/rebinding and publication of the committed sample ordered.
  s.Lock();defer s.Unlock()
  sample.Timestamp=time.Now().UTC()
  accepted,stored,e:=s.resources.ingest(r.Context(),s.db,sample,strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer "),key)
  if e!=nil{log.Printf("ingest: %v",e);http.Error(w,"db write failed",500);return}
  if !accepted{http.Error(w,"unauthorized",401);return}
  if !stored{w.WriteHeader(204);return}
  previous,exists:=s.Nodes[sample.Name];node:=Node{Sample:sample,LastSeen:sample.Timestamp};if exists {dt:=sample.Timestamp.Sub(previous.LastSeen).Seconds();if dt>0&&dt<120&&sample.Uptime>=previous.Uptime&&sample.WANInterface==previous.WANInterface&&sample.WAN6Interface==previous.WAN6Interface {if rx,tx,ok:=trafficDelta(previous.Sample,sample,sample.Timestamp.Unix()-previous.LastSeen.Unix());ok{node.RxSpeed=float64(rx)/dt;node.TxSpeed=float64(tx)/dt};if sample.DiskReadBytes>=previous.DiskReadBytes{node.DiskReadSpeed=float64(sample.DiskReadBytes-previous.DiskReadBytes)/dt};if sample.DiskWriteBytes>=previous.DiskWriteBytes{node.DiskWriteSpeed=float64(sample.DiskWriteBytes-previous.DiskWriteBytes)/dt}}};s.Nodes[sample.Name]=node
  w.WriteHeader(204)
 })
 authorized:=auth.require
 registerBootStability(mux,s,authorized)
 registerBootCycles(mux,s,authorized)
 registerServerObservation(mux,s,authorized)
 registerAgentStability(mux,s,key,authorized)
 registerManagementPolicy(mux,s,authorized)
 registerTelegram(mux,s.db,authorized)
 registerAgentOperations(mux,s,authorized)
 registerAgentUpgrades(mux,s,authorized)
 registerWebBackups(mux,s.db,*dbpath,authorized)
 auth.routes(mux)
 mux.HandleFunc("/api/v1/tokens",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return}
  if r.Method!="POST"{http.Error(w,"method",405);return}
  if !sameOrigin(r){http.Error(w,"origin",403);return}
  // Allocate immutable, cryptographically random IDs server-side.
  // A node's human-facing name is separate metadata and can be changed safely.
  s.Lock();defer s.Unlock()
  name,secret,e:=createRandomNodeCredential(r.Context(),s.db)
  if e!=nil{log.Printf("create node credential: %v",e);http.Error(w,"create node failed",500);return}
  s.Nodes[name]=Node{Sample:Sample{Name:name}}
  w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store")
  json.NewEncoder(w).Encode(map[string]string{"name":name,"token":secret})
 })
 mux.HandleFunc("/api/v1/node-rebind",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return}
  if r.Method!="POST"{http.Error(w,"method",405);return}
  if !sameOrigin(r){http.Error(w,"origin",403);return}
  r.Body=http.MaxBytesReader(w,r.Body,2048);defer r.Body.Close()
  var request struct{Name string `json:"name"`}
  if json.NewDecoder(r.Body).Decode(&request)!=nil||!validNodeName(request.Name){http.Error(w,"invalid node",400);return}
  s.Lock();defer s.Unlock();_,exists:=s.Nodes[request.Name]
  if !exists{http.Error(w,"unknown node",404);return}
  token,e:=rotateNodeCredential(r.Context(),s.db,request.Name)
  if e!=nil{log.Printf("rotate node credential: %v",e);http.Error(w,"rebind failed",500);return}
  w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store")
  json.NewEncoder(w).Encode(map[string]string{"name":request.Name,"token":token})
 })
 mux.HandleFunc("/api/v1/uptime",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return}
  if r.Method!=http.MethodGet{http.Error(w,"method",405);return}
  name:=r.URL.Query().Get("name")
  if !validNodeName(name){http.Error(w,"invalid node",400);return}
  ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel()
  result,e:=queryUptime(ctx,s.db,name,time.Now())
  if e!=nil{http.Error(w,"database error",500);return}
  w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store")
  json.NewEncoder(w).Encode(result)
 })
 mux.HandleFunc("/api/v1/history",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return}; name:=r.URL.Query().Get("name");hours,_:=strconv.Atoi(r.URL.Query().Get("hours"));if hours!=24&&hours!=168&&hours!=720&&hours!=8760{hours=24};if len(name)==0||len(name)>100{http.Error(w,"invalid name",400);return}
  points,e:=queryHistory(r.Context(),s.db,name,hours);if e!=nil{http.Error(w,"database error",500);return};w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");json.NewEncoder(w).Encode(points)
 })
 mux.HandleFunc("/api/v1/node-manage",func(w http.ResponseWriter,r *http.Request){
 if !authorized(w,r){return};if r.Method!="POST"{http.Error(w,"method",405);return};if !sameOrigin(r){http.Error(w,"origin",403);return}
 r.Body=http.MaxBytesReader(w,r.Body,4096);var x struct{Action string `json:"action"`;Name string `json:"name"`;NewName string `json:"new_name"`};if json.NewDecoder(r.Body).Decode(&x)!=nil||!validNodeName(x.Name){http.Error(w,"invalid input",400);return}
 s.Lock();defer s.Unlock();
 if _,exists:=s.Nodes[x.Name];!exists{http.Error(w,"unknown node",404);return}
 switch x.Action {
 case "delete":
   if e:=removeNode(r.Context(),s.db,x.Name);e!=nil{http.Error(w,e.Error(),500);return};delete(s.Nodes,x.Name);delete(s.resources.pending,x.Name);delete(s.resources.latest,x.Name);delete(s.resources.policies.Nodes,x.Name)
 case "revoke":
   if e:=revokeNode(r.Context(),s.db,x.Name);e!=nil{http.Error(w,e.Error(),500);return};delete(s.Nodes,x.Name);delete(s.resources.pending,x.Name);delete(s.resources.latest,x.Name)
 default:http.Error(w,"invalid action",400);return
 };s.periodCache.invalidate();w.WriteHeader(204)
 })
 mux.HandleFunc("/api/v1/node-metadata",func(w http.ResponseWriter,r *http.Request){
 if !authorized(w,r){return}
 if r.Method!="POST"{http.Error(w,"method",405);return}
 if !sameOrigin(r){http.Error(w,"origin",403);return}
 r.Body=http.MaxBytesReader(w,r.Body,8192);defer r.Body.Close()
 var in struct{
  Name string `json:"name"`
  DisplayName string `json:"display_name"`
  Group string `json:"group"`
  Location string `json:"location"`
  Notes string `json:"notes"`
  SortOrder *int `json:"sort_order"`
  Profile *NodeProfile `json:"profile"`
  QuotaGB *float64 `json:"quota_gb"`
  ExpiresOn *string `json:"expires_on"`
 }
 if json.NewDecoder(r.Body).Decode(&in)!=nil||!validNodeName(in.Name)||len([]rune(in.DisplayName))>60||len([]rune(in.Group))>40||len([]rune(in.Location))>80||len([]rune(in.Notes))>500{
  http.Error(w,"invalid metadata",400);return
 }
 in.DisplayName=strings.TrimSpace(in.DisplayName);in.Group=strings.TrimSpace(in.Group);in.Location=strings.TrimSpace(in.Location);in.Notes=strings.TrimSpace(in.Notes)
 if in.Profile!=nil{
  in.Profile.Provider=strings.TrimSpace(in.Profile.Provider)
  in.Profile.CountryCode=strings.ToUpper(strings.TrimSpace(in.Profile.CountryCode))
  if !validNodeProfile(*in.Profile){http.Error(w,"invalid server plan",400);return}
 }
 if in.SortOrder!=nil&&(*in.SortOrder<0||*in.SortOrder>9999){http.Error(w,"sort order must be 0..9999",400);return}
 if (in.QuotaGB==nil)!=(in.ExpiresOn==nil){http.Error(w,"quota and expiry must be supplied together",400);return}
 s.Lock();defer s.Unlock();_,found:=s.Nodes[in.Name];if !found{http.Error(w,"unknown node",404);return}
 tx,e:=s.db.BeginTx(r.Context(),nil);if e!=nil{http.Error(w,"database error",500);return};defer tx.Rollback()
 if _,e=tx.ExecContext(r.Context(),"INSERT INTO node_metadata(name,display_name,group_name,location,notes) VALUES(?,?,?,?,?) ON CONFLICT(name) DO UPDATE SET display_name=excluded.display_name,group_name=excluded.group_name,location=excluded.location,notes=excluded.notes",in.Name,in.DisplayName,in.Group,in.Location,in.Notes);e!=nil{http.Error(w,"database error",500);return}
 if in.SortOrder!=nil{if _,e=tx.ExecContext(r.Context(),"UPDATE node_metadata SET sort_order=? WHERE name=?",*in.SortOrder,in.Name);e!=nil{http.Error(w,"database error",500);return}}
 if in.Profile!=nil{
  p:=in.Profile
  _,e=tx.ExecContext(r.Context(),"INSERT INTO node_profile(name,provider,country_code,price_value,price_currency,billing_cycle,period_start,port_mbps,has_ipv4,has_ipv6) VALUES(?,?,?,?,?,?,?,?,?,?) ON CONFLICT(name) DO UPDATE SET provider=excluded.provider,country_code=excluded.country_code,price_value=excluded.price_value,price_currency=excluded.price_currency,billing_cycle=excluded.billing_cycle,period_start=excluded.period_start,port_mbps=excluded.port_mbps,has_ipv4=excluded.has_ipv4,has_ipv6=excluded.has_ipv6",in.Name,p.Provider,p.CountryCode,p.PriceValue,p.PriceCurrency,p.BillingCycle,p.PeriodStart,p.PortMbps,p.HasIPv4,p.HasIPv6)
  if e!=nil{http.Error(w,"database error",500);return}
 }
 if in.QuotaGB!=nil{
  var zone string
  e=tx.QueryRowContext(r.Context(),"SELECT timezone FROM node_limits WHERE name=?",in.Name).Scan(&zone)
  if e==sql.ErrNoRows{zone="UTC"}else if e!=nil{http.Error(w,"database error",500);return}
  limits:=NodeLimits{Name:in.Name,Timezone:zone,QuotaGB:*in.QuotaGB,ExpiresOn:*in.ExpiresOn}
  if !validNodeLimits(limits){http.Error(w,"invalid quota or expiry",400);return}
  _,e=tx.ExecContext(r.Context(),"INSERT INTO node_limits(name,timezone,quota_gb,expires_on) VALUES(?,?,?,?) ON CONFLICT(name) DO UPDATE SET quota_gb=excluded.quota_gb,expires_on=excluded.expires_on",in.Name,zone,*in.QuotaGB,*in.ExpiresOn)
  if e!=nil{http.Error(w,"database error",500);return}
 }
 if e=appendManagementAuditTx(r.Context(),tx,in.Name,"node_metadata_saved",time.Now());e!=nil{http.Error(w,"audit unavailable",503);return}
 if e=tx.Commit();e!=nil{http.Error(w,"database error",500);return}
 s.periodCache.invalidate()
 w.WriteHeader(http.StatusNoContent)
 })
 mux.HandleFunc("/api/v1/node-limits",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return}
  if r.Method=="GET"{
   settings,e:=readNodeLimits(r.Context(),s.db);if e!=nil{http.Error(w,"database error",500);return}
   w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");json.NewEncoder(w).Encode(settings);return
  }
  if r.Method!="POST"||!sameOrigin(r){http.Error(w,"invalid method or origin",403);return}
  r.Body=http.MaxBytesReader(w,r.Body,4096);defer r.Body.Close()
  var v NodeLimits
  if json.NewDecoder(r.Body).Decode(&v)!=nil||!validNodeLimits(v){http.Error(w,"invalid timezone, quota, reset day or expiry",400);return}
  s.Lock();defer s.Unlock();_,ok:=s.Nodes[v.Name];if !ok{http.Error(w,"unknown node",404);return}
  if e:=setNodeLimits(r.Context(),s.db,v);e!=nil{http.Error(w,"database error",500);return}
  s.periodCache.invalidate()
  w.WriteHeader(http.StatusNoContent)
 })
 mux.HandleFunc("/api/v1/storage",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return};if r.Method!="GET"{http.Error(w,"method",405);return}
  ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
  info,e:=readStorageStatus(ctx,s.db,*dbpath);if e!=nil{http.Error(w,"storage status unavailable",503);return}
  s.RLock();info.HistoryPaused=s.resources.paused;info.PauseReason=s.resources.reason;info.DBLimitMB=s.resources.policies.Global.DBLimitMB;info.BackupLimitMB=s.resources.policies.Global.BackupLimitMB;s.RUnlock()
  w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");json.NewEncoder(w).Encode(info)
 })
 mux.HandleFunc("/api/v1/storage-policy",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return}
  if r.Method=="GET"{
   s.RLock();defer s.RUnlock()
   w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store")
   json.NewEncoder(w).Encode(s.resources.policies);return
  }
  if r.Method!="POST"{http.Error(w,"method",405);return}
  if !sameOrigin(r){http.Error(w,"origin",403);return}
  r.Body=http.MaxBytesReader(w,r.Body,4096);defer r.Body.Close()
  var v storagePolicyUpdate;dec:=json.NewDecoder(r.Body);dec.DisallowUnknownFields()
  if dec.Decode(&v)!=nil{http.Error(w,"invalid storage policy",400);return}
  if v.Name==""{if v.Inherit||!validStoragePolicy(StoragePolicy{v.Mode,v.Days,v.DBLimitMB,v.BackupLimitMB}){http.Error(w,"invalid global storage policy",400);return}}else if !validNodeName(v.Name)||(!v.Inherit&&!validHistoryPolicy(v.Mode,v.Days)){http.Error(w,"invalid node storage policy",400);return}
  s.Lock();defer s.Unlock()
  if v.Name!=""{if _,ok:=s.Nodes[v.Name];!ok{http.Error(w,"unknown node",404);return}}
  if e:=s.resources.update(r.Context(),s.db,v);e!=nil{log.Printf("storage policy update: %v",e);http.Error(w,"storage policy update failed",503);return}
  w.WriteHeader(204)
 })
 mux.HandleFunc("/api/v1/storage-tables",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return};if r.Method!="GET"{http.Error(w,"method",405);return}
  ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel()
  rows,e:=readStorageTables(ctx,*dbpath);if e!=nil{log.Printf("storage tables: %v",e);http.Error(w,"table statistics unavailable",503);return}
  w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");json.NewEncoder(w).Encode(rows)
 })
 mux.HandleFunc("/api/v1/traffic-daily",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return};if r.Method!="GET"{http.Error(w,"method",405);return}
  name:=r.URL.Query().Get("name");if !validNodeName(name){http.Error(w,"invalid node",400);return}
  ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
  rows,e:=readDailyTraffic(ctx,s.db,name,r.URL.Query().Get("before"));if e!=nil{http.Error(w,"daily traffic unavailable",400);return}
  w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");json.NewEncoder(w).Encode(rows)
 })
 mux.HandleFunc("/api/v1/traffic-summary",func(w http.ResponseWriter,r *http.Request){
 if !authorized(w,r){return}
 sums,e:=s.periodCache.get(r.Context(),s.db);if e!=nil{http.Error(w,"database error",500);return}
 w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");json.NewEncoder(w).Encode(sums)
 })
 mux.HandleFunc("/api/v1/traffic",func(w http.ResponseWriter,r *http.Request){
 if !authorized(w,r){return};name:=r.URL.Query().Get("name");hours,_:=strconv.Atoi(r.URL.Query().Get("hours"));if hours!=24&&hours!=168&&hours!=720{hours=24};if !validNodeName(name){http.Error(w,"invalid name",400);return}
 result,e:=queryTraffic(r.Context(),s.db,name,hours);if e!=nil{http.Error(w,"database error",500);return};w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");json.NewEncoder(w).Encode(result)
 })
 mux.HandleFunc("/api/v1/alerts",func(w http.ResponseWriter,r *http.Request){
 if !authorized(w,r){return}
 w.Header().Set("Cache-Control","no-store");w.Header().Set("Content-Type","application/json")
 if r.Method=="GET"{items,e:=readAlerts(r.Context(),s.db);if e!=nil{http.Error(w,"database error",500);return};json.NewEncoder(w).Encode(items);return}
 if r.Method!="POST"||!sameOrigin(r){http.Error(w,"invalid method or origin",403);return}
 r.Body=http.MaxBytesReader(w,r.Body,4096)
 var cfg AlertSettings
 if json.NewDecoder(r.Body).Decode(&cfg)!=nil||cfg.OfflineSeconds<30||cfg.OfflineSeconds>3600||cfg.CPUThreshold<1||cfg.CPUThreshold>100||cfg.MemoryThreshold<1||cfg.MemoryThreshold>100||cfg.DiskThreshold<1||cfg.DiskThreshold>100||cfg.DurationSeconds<30||cfg.DurationSeconds>3600||len(cfg.Webhook)>512 {http.Error(w,"invalid settings",400);return}
 if cfg.Webhook!=""&&!validWebhook(cfg.Webhook){http.Error(w,"webhook must be HTTPS without credentials",400);return}
 if e:=writeAlertSettings(s.db,cfg);e!=nil{http.Error(w,"database error",500);return};w.WriteHeader(204)
 })
 mux.HandleFunc("/api/v1/node-ui",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return}
  if r.Method!="POST"{http.Error(w,"method",405);return}
  if !sameOrigin(r){http.Error(w,"origin",403);return}
  r.Body=http.MaxBytesReader(w,r.Body,65536);defer r.Body.Close()
  var in struct{Action string `json:"action"`;Names []string `json:"names"`}
  if json.NewDecoder(r.Body).Decode(&in)!=nil{http.Error(w,"invalid input",400);return}
  s.Lock();defer s.Unlock()
  switch in.Action {
  case "reorder":
   // Every currently monitored node must be included exactly once.
   roster:=make(map[string]bool,len(s.Nodes));for name:=range s.Nodes{roster[name]=true}
   if len(in.Names)!=len(roster)||len(in.Names)>9999{http.Error(w,"invalid node order",400);return}
   seen:=map[string]bool{}
   for _,name:=range in.Names{if !validNodeName(name)||!roster[name]||seen[name]{http.Error(w,"invalid or duplicate node",400);return};seen[name]=true}
   tx,e:=s.db.BeginTx(r.Context(),nil);if e!=nil{http.Error(w,"database error",500);return};defer tx.Rollback()
   for i,name:=range in.Names{
    if _,e=tx.ExecContext(r.Context(),"INSERT INTO node_metadata(name,sort_order) VALUES(?,?) ON CONFLICT(name) DO UPDATE SET sort_order=excluded.sort_order",name,i+1);e!=nil{http.Error(w,"database error",500);return}
   }
   if e=appendManagementAuditTx(r.Context(),tx,"all-nodes","node_order_saved",time.Now());e!=nil{http.Error(w,"audit unavailable",503);return}
   if e=tx.Commit();e!=nil{http.Error(w,"database error",500);return}
  default:http.Error(w,"invalid action",400);return
  }
  w.WriteHeader(http.StatusNoContent)
 })
 mux.HandleFunc("/api/v1/nodes",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return}
  geo:=map[string][4]string{};gr,e:=s.db.QueryContext(r.Context(),"SELECT name,public_ip,auto_location,country_code,source FROM node_geo");if e!=nil{http.Error(w,"database error",500);return};for gr.Next(){var name,ip,location,country,source string;if gr.Scan(&name,&ip,&location,&country,&source)==nil{geo[name]=[4]string{ip,location,country,source}}};if e=gr.Err();e!=nil{gr.Close();http.Error(w,"database error",500);return};gr.Close()
  meta:=map[string][4]string{};sortOrders:=map[string]int{};rows,e:=s.db.QueryContext(r.Context(),"SELECT name,display_name,group_name,location,notes,sort_order FROM node_metadata");if e!=nil{http.Error(w,"database error",500);return};for rows.Next(){var name,display,group,location,notes string;var sortOrder int;if rows.Scan(&name,&display,&group,&location,&notes,&sortOrder)==nil{meta[name]=[4]string{display,group,location,notes};sortOrders[name]=sortOrder}};if e=rows.Err();e!=nil{rows.Close();http.Error(w,"database error",500);return};rows.Close()
  profiles,e:=readNodeProfiles(r.Context(),s.db);if e!=nil{http.Error(w,"database error",500);return}
  s.RLock();out:=make([]map[string]any,0,len(s.Nodes))
  bootCards,bootErr:=readBootCardSummaries(r.Context(),s.db)
  if bootErr!=nil{bootCards=nil;log.Printf("boot card summary: %v",bootErr)}
  for _,n:=range s.Nodes{p,exists:=profiles[n.Name];if !exists{p=defaultNodeProfile()};g,geoSource:=nodeGeoForSample(n.Sample,geo[n.Name]);country:=p.CountryCode;if country==""{country=g[2]};out=append(out,map[string]any{"profile":p,"country_code":country,"name":n.Name,"display_name":meta[n.Name][0],"sort_order":sortOrders[n.Name],"group":meta[n.Name][1],"location":func()string{if meta[n.Name][2]!=""{return meta[n.Name][2]};return g[1]}(),"manual_location":meta[n.Name][2],"auto_location":g[1],"public_ip":g[0],"public_ipv4":n.PublicIPv4,"public_ipv6":n.PublicIPv6,"wan_ip_source":n.WANIPSource,"wan_ipv4":n.WANIPv4,"wan_ipv6":n.WANIPv6,"wan_ipv6_pd":n.WANIPv6PD,"location_source":func()string{if meta[n.Name][2]!=""{return "manual"};return geoSource}(),"notes":meta[n.Name][3],"hostname":n.Hostname,"os":n.OS,"arch":n.Arch,"cpu":n.CPU,"cpu_cores":n.CPUCores,"cpu_model":n.CPUModel,"agent_version":n.AgentVersion,"load1":n.Load1,"load5":n.Load5,"load15":n.Load15,"swap_total":n.SwapTotal,"swap_used":n.SwapUsed,"disk_read_speed":n.DiskReadSpeed,"disk_write_speed":n.DiskWriteSpeed,"memory_total":n.MemoryTotal,"memory_used":n.MemoryUsed,"fixed_disks":n.FixedDisks,"disk_total":n.DiskTotal,"disk_used":n.DiskUsed,"memory":n.Memory,"disk":n.Disk,"rx_bytes":n.RxBytes,"tx_bytes":n.TxBytes,"uptime":n.Uptime,"boot_stability":bootCards[n.Name],"rx_speed":n.RxSpeed,"tx_speed":n.TxSpeed,"boot_time":bootTimeFromSample(n.Sample),"network_rtt_ms":n.NetworkRTTMS,"network_failure_percent":n.NetworkFailurePercent,"network_icmp_loss_percent":n.NetworkICMPLossPercent,"network_checked_at":n.NetworkCheckedAt,"temperature_c":n.TemperatureC,"wan_interface":n.WANInterface,"wan6_interface":n.WAN6Interface,"overlay_free":n.OverlayFree,"wan_uptime":n.WANUptime,"lan_neighbors":n.LANNeighbors,"conntrack_count":n.ConntrackCount,"conntrack_max":n.ConntrackMax,"last_seen":n.LastSeen,"online":time.Since(n.LastSeen)<30*time.Second})};s.RUnlock()
  w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");json.NewEncoder(w).Encode(out)
 })
 mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path!="/"{http.NotFound(w,r);return}
  if !authorized(w,r){http.Redirect(w,r,"/login",303);return}
  w.Header().Set("Content-Type","text/html; charset=utf-8")
  w.Header().Set("Content-Security-Policy","default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'")
  dashboard.Execute(w,nil)
 })
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM)
 defer stop()
 // Bind before recording startup: a failed bind is not an observed running server.
 listener,e:=net.Listen("tcp",*listen)
 if e!=nil{log.Fatalf("server bind: %v",e)}
 defer listener.Close()
 runtimeCtx,runtimeCancel:=context.WithTimeout(context.Background(),4*time.Second)
 if e=observeServerRuntime(runtimeCtx,db,time.Now(),"start");e!=nil{log.Printf("server observation start: %v",e)}
 runtimeCancel()
 var background sync.WaitGroup
 background.Add(6)
 go func(){defer background.Done();runServerObservation(ctx,db)}()
 go func(){defer background.Done();t:=time.NewTicker(15*time.Second);defer t.Stop();for{select{case <-ctx.Done():return;case now:=<-t.C:s.Lock();fc,cancel:=context.WithTimeout(ctx,5*time.Second);if e:=s.resources.flush(fc,s.db,now,false);e!=nil&&ctx.Err()==nil{log.Printf("resource history flush: %v",e)};cancel();s.Unlock()}}}()
 go func(){defer background.Done();startAlertLoop(ctx,s)}()
 go func(){defer background.Done();runTelegramQueue(ctx,s.db)}()
 // Full snapshots are only a compatibility fallback; normal current state is memory-first.
 go func(){defer background.Done();t:=time.NewTicker(5*time.Minute);defer t.Stop();for {
  select {case <-ctx.Done():return;case <-t.C:if e:=s.save();e!=nil{log.Printf("save: %v",e)}}
 }}()
 go func(){defer background.Done();runDatabaseMaintenance(ctx,s.db,*dbpath)}()
 log.Printf("Monitor %s server listening on %s (%s)",runtime.Version(),*listen,*file)
 srv:=&http.Server{Addr:*listen,Handler:mux,ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:15*time.Second,IdleTimeout:60*time.Second}
 shutdownDone:=make(chan struct{})
 go func(){
  <-ctx.Done()
  shutdownCtx,cancel:=context.WithTimeout(context.Background(),20*time.Second)
  defer cancel()
  if err:=srv.Shutdown(shutdownCtx);err!=nil{log.Printf("http shutdown: %v",err);_ = srv.Close()}
  close(shutdownDone)
 }()
 serveErr:=srv.Serve(listener)
 stoppedAt:=time.Now()
 if serveErr!=nil&&!errors.Is(serveErr,http.ErrServerClosed){log.Printf("server: %v",serveErr)}
 stop()
 <-shutdownDone
 background.Wait()
 // Record the listener stop, not the later completion of resource flushing.
 runtimeCtx,runtimeCancel=context.WithTimeout(context.Background(),4*time.Second)
 if e=observeServerRuntime(runtimeCtx,db,stoppedAt,"stop");e!=nil{log.Printf("server observation stop: %v",e)}
 runtimeCancel()
 s.Lock();fc,cancel:=context.WithTimeout(context.Background(),10*time.Second);if e:=s.resources.flush(fc,s.db,time.Now(),true);e!=nil{log.Printf("final optional resource flush: %v",e)};cancel();s.Unlock()
 if e:=s.save();e!=nil{log.Printf("final snapshot: %v",e)}
 if serveErr!=nil&&!errors.Is(serveErr,http.ErrServerClosed){os.Exit(1)}
}
var dashboard=template.Must(template.New("dash").Parse(dashboardHTML))
var _=fmt.Sprintf
var _=strconv.Itoa
