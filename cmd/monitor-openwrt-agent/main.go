package main

import (
 "bufio"
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "flag"
 "fmt"
 "io"
 "log"
 "net/http"
 "os"
 "os/signal"
 "runtime"
 "strconv"
 "strings"
 "syscall"
 "time"

 "github.com/sockc/Monitor/internal/netprobe"
 "github.com/sockc/Monitor/internal/wanip"
 "github.com/sockc/Monitor/internal/agentstability"
)

var version = "dev"

type config struct {
 Server string `json:"server"`
 Name string `json:"name"`
 Token string `json:"token"`
 Interval int `json:"interval_seconds"`
 WANDevice string `json:"wan_device,omitempty"`
 LANDevice string `json:"lan_device,omitempty"`
}
type sample struct {
 Name string `json:"name"`
 Hostname string `json:"hostname"`
 OS string `json:"os"`
 Arch string `json:"arch"`
 AgentVersion string `json:"agent_version"`
 BootID string `json:"boot_id,omitempty"`
 ReportIntervalSeconds int64 `json:"report_interval_seconds,omitempty"`
 NetworkRTTMS *float64 `json:"network_rtt_ms,omitempty"`
 NetworkFailurePercent *float64 `json:"network_failure_percent,omitempty"`
 NetworkICMPLossPercent *float64 `json:"network_icmp_loss_percent,omitempty"`
 NetworkCheckedAt int64 `json:"network_checked_at,omitempty"`
 TemperatureC *float64 `json:"temperature_c,omitempty"`
 WANIPSource string `json:"wan_ip_source,omitempty"`
 WANIPv4 string `json:"wan_ipv4,omitempty"`
 WANIPv6 string `json:"wan_ipv6,omitempty"`
 WANIPv6PD string `json:"wan_ipv6_pd,omitempty"`
 PublicIP string `json:"public_ip,omitempty"`
 AutoLocation string `json:"auto_location,omitempty"`
 CountryCode string `json:"country_code,omitempty"`
 PublicIPv4 string `json:"public_ipv4,omitempty"`
 PublicIPv6 string `json:"public_ipv6,omitempty"`
 WANInterface string `json:"wan_interface,omitempty"`
 WAN6Interface string `json:"wan6_interface,omitempty"`
 OverlayFree uint64 `json:"overlay_free,omitempty"`
 WANUptime *uint64 `json:"wan_uptime,omitempty"`
 LANNeighbors *uint64 `json:"lan_neighbors,omitempty"`
 ConntrackCount *uint64 `json:"conntrack_count,omitempty"`
 ConntrackMax *uint64 `json:"conntrack_max,omitempty"`
 CPUCores int `json:"cpu_cores"`
 CPU float64 `json:"cpu"`
 Memory float64 `json:"memory"`
 Disk float64 `json:"disk"`
 MemoryTotal uint64 `json:"memory_total"`
 MemoryUsed uint64 `json:"memory_used"`
 DiskTotal uint64 `json:"disk_total"`
 DiskUsed uint64 `json:"disk_used"`
 RxBytes uint64 `json:"rx_bytes"`
 TxBytes uint64 `json:"tx_bytes"`
 Uptime uint64 `json:"uptime"`
 Load1 float64 `json:"load1,omitempty"`
 Load5 float64 `json:"load5,omitempty"`
 Load15 float64 `json:"load15,omitempty"`
 Timestamp time.Time `json:"timestamp"`
}
type cpuStat struct{ idle,total uint64 }
func readCPU()cpuStat {
 b,e:=os.ReadFile("/proc/stat");if e!=nil{return cpuStat{}}
 lines:=strings.SplitN(string(b),"\n",2);f:=strings.Fields(lines[0]);if len(f)<5{return cpuStat{}}
 var s cpuStat
 for i,v:=range f[1:] {n,_:=strconv.ParseUint(v,10,64);s.total+=n;if i==3||i==4{s.idle+=n}}
 return s
}
func percent(a,b uint64)float64 {if b==0{return 0};return float64(a)*100/float64(b)}
func memInfo()map[string]uint64 {
 m:=map[string]uint64{};f,e:=os.Open("/proc/meminfo");if e!=nil{return m};defer f.Close()
 sc:=bufio.NewScanner(f);for sc.Scan(){x:=strings.Fields(sc.Text());if len(x)<2{continue};n,_:=strconv.ParseUint(x[1],10,64);m[strings.TrimSuffix(x[0],":")]=n*1024};return m
}
func networkBytes(iface string)(uint64,uint64,bool){
 if iface==""{return 0,0,false}
 b,e:=os.ReadFile("/proc/net/dev");if e!=nil{return 0,0,false}
 for _,line:=range strings.Split(string(b),"\n"){a:=strings.SplitN(line,":",2);if len(a)!=2||strings.TrimSpace(a[0])!=iface{continue};v:=strings.Fields(a[1]);if len(v)<16{return 0,0,false};rx,e1:=strconv.ParseUint(v[0],10,64);tx,e2:=strconv.ParseUint(v[8],10,64);return rx,tx,e1==nil&&e2==nil}
 return 0,0,false
}
func operatingSystem()string {
 b,e:=os.ReadFile("/etc/openwrt_release");if e!=nil{return "OpenWrt"}
 for _,line:=range strings.Split(string(b),"\n"){if strings.HasPrefix(line,"DISTRIB_RELEASE="){return "OpenWrt "+strings.Trim(strings.TrimPrefix(line,"DISTRIB_RELEASE="),string([]byte{32,39,34}))}}
 return "OpenWrt"
}
var network = &wanCache{}
func collect(name string,prev cpuStat)(sample,cpuStat){
 now:=readCPU();var cpu float64;if now.total>prev.total&&now.idle>=prev.idle&&now.idle-prev.idle<=now.total-prev.total{cpu=percent(now.total-prev.total-(now.idle-prev.idle),now.total-prev.total)}
 host,_:=os.Hostname();s:=sample{Name:name,Hostname:host,OS:operatingSystem(),Arch:runtime.GOARCH,AgentVersion:version,CPUCores:runtime.NumCPU(),CPU:cpu,Timestamp:time.Now().UTC()}
 mem:=memInfo();s.MemoryTotal=mem["MemTotal"];available:=mem["MemAvailable"];if available==0{available=mem["MemFree"]+mem["Buffers"]+mem["Cached"]};if available>s.MemoryTotal{available=s.MemoryTotal};s.MemoryUsed=s.MemoryTotal-available;s.Memory=percent(s.MemoryUsed,s.MemoryTotal)
 var st syscall.Statfs_t
 if syscall.Statfs("/overlay",&st)!=nil{_ = syscall.Statfs("/",&st)}
 if st.Blocks>0{size:=uint64(st.Bsize);s.DiskTotal=uint64(st.Blocks)*size;free:=uint64(st.Bavail)*size;if free>s.DiskTotal{free=s.DiskTotal};s.DiskUsed=s.DiskTotal-free;s.Disk=percent(s.DiskUsed,s.DiskTotal)}
 device,wan6,uptime:=network.get()
 s.WANInterface=device;s.WAN6Interface=wan6;s.WANUptime=uptime
 rx,tx,ok:=networkBytes(device);if ok{s.RxBytes=rx;s.TxBytes=tx}else{s.WANInterface="unavailable";s.WANUptime=nil;network.invalidate()}
 s.LANNeighbors=lanNeighborCount(network.lan);s.ConntrackCount=readCounter("/proc/sys/net/netfilter/nf_conntrack_count");s.ConntrackMax=readCounter("/proc/sys/net/netfilter/nf_conntrack_max")
 s.TemperatureC=cpuThermal()
 if s.DiskTotal>=s.DiskUsed{s.OverlayFree=s.DiskTotal-s.DiskUsed}
 if b,e:=os.ReadFile("/proc/uptime");e==nil{p:=strings.Fields(string(b));if len(p)>0{v,_:=strconv.ParseFloat(p[0],64);s.Uptime=uint64(v)}}
 if b,e:=os.ReadFile("/proc/loadavg");e==nil{p:=strings.Fields(string(b));if len(p)>2{s.Load1,_=strconv.ParseFloat(p[0],64);s.Load5,_=strconv.ParseFloat(p[1],64);s.Load15,_=strconv.ParseFloat(p[2],64)}}
 return s,now
}
func readConfig(path string)(config,error) {
 var c config
 st,e:=os.Stat(path);if e!=nil{return c,e};if st.Mode().Perm()&0077!=0{return c,errors.New("config must be owner-only (chmod 600)")}
 f,e:=os.Open(path);if e!=nil{return c,e};defer f.Close()
 e=json.NewDecoder(io.LimitReader(f,8192)).Decode(&c);if e!=nil{return c,e}
 if !strings.HasPrefix(c.Server,"https://"){return c,errors.New("server URL must use https")}
 if c.Token==""||strings.TrimSpace(c.Name)==""{return c,errors.New("name and token required")}
 if c.WANDevice!=""&&!validNetworkDevice(c.WANDevice){return c,errors.New("invalid wan_device")};if c.LANDevice==""{c.LANDevice="br-lan"};if !validNetworkDevice(c.LANDevice){return c,errors.New("invalid lan_device")}
 if c.Interval==0{c.Interval=10};if c.Interval<5||c.Interval>300{return c,errors.New("interval_seconds must be 5..300")}
 return c,nil
}
type reportStatusError struct{status int}
func (e reportStatusError)Error()string{return fmt.Sprintf("ingest HTTP %d",e.status)}
func report(parent context.Context,client *http.Client,c config,s sample)error {
 b,e:=json.Marshal(s);if e!=nil{return e}
 ctx,cancel:=context.WithTimeout(parent,10*time.Second);defer cancel()
 req,e:=http.NewRequestWithContext(ctx,http.MethodPost,strings.TrimRight(c.Server,"/")+"/api/v1/ingest",bytes.NewReader(b));if e!=nil{return e}
 req.Header.Set("Authorization","Bearer "+c.Token);req.Header.Set("Content-Type","application/json")
 resp,e:=client.Do(req);if e!=nil{return e};defer resp.Body.Close();io.Copy(io.Discard,io.LimitReader(resp.Body,512))
 if resp.StatusCode!=http.StatusNoContent{return reportStatusError{resp.StatusCode}};return nil
}
func main(){
 file:=flag.String("config","/etc/monitor-agent.json","owner-only JSON configuration")
 showVersion:=flag.Bool("version",false,"print version")
 checkConfig:=flag.Bool("check-config",false,"validate configuration and exit")
 flag.Parse()
 if *showVersion{fmt.Println(version);return}
 c,e:=readConfig(*file);if e!=nil{log.Fatal(e)}
 if *checkConfig{fmt.Println("configuration valid");return}
 network.override=c.WANDevice;network.lan=c.LANDevice
 client:=&http.Client{Timeout:10*time.Second}
 prev:=readCPU()
 qualitySampler:=&netprobe.Sampler{}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 qualitySampler.Start(ctx,c.Server)
 ipSampler:=&wanIPSampler{}
 geoSampler:=&wanGeoSampler{}
 if os.Getenv("MONITOR_GEO_ENABLED")!="0"&&os.Getenv("MONITOR_IP_DETECTION_ENABLED")!="0"{go geoSampler.run(ctx,ipSampler)}
 if os.Getenv("MONITOR_IP_DETECTION_ENABLED")!="0"{go ipSampler.run(ctx,c.WANDevice)}
 log.Printf("OpenWrt monitor agent %s started",version)
 journal:=agentstability.NewJournal("/tmp/monitor-agent-stability",c.Server,c.Name,c.Token,agentstability.SystemBootID())
 failures:=0
 for ctx.Err()==nil {
  s,next:=collect(c.Name,prev);prev=next;s.BootID=journal.BootID();s.ReportIntervalSeconds=int64(c.Interval)
  ips:=ipSampler.snapshot();s.WANIPSource="netifd";s.WANIPv4=ips.IPv4;s.WANIPv6=ips.IPv6;s.WANIPv6PD=ips.PD
   if g:=geoSampler.snapshot();g.IP!=""&&g.IP==wanip.GeoIP(ips.IPv4,ips.IPv6){s.PublicIP=g.IP;s.AutoLocation=g.Location;s.CountryCode=g.CountryCode}
  if wanip.Public(ips.IPv4,4){s.PublicIPv4=ips.IPv4};if wanip.Public(ips.IPv6,6){s.PublicIPv6=ips.IPv6}
  quality:=qualitySampler.Snapshot();s.NetworkRTTMS=quality.RTTMS;s.NetworkFailurePercent=quality.FailurePercent;s.NetworkICMPLossPercent=quality.ICMPLossPercent;s.NetworkCheckedAt=quality.CheckedAt
  delay:=time.Duration(c.Interval)*time.Second
  attempt:=time.Now()
  if e:=report(ctx,client,c,s);e!=nil{
   if ctx.Err()==nil{kind:="transport";var rejected reportStatusError;if errors.As(e,&rejected){kind="http"};journal.Failure(attempt,s.Uptime,kind)}
   failures++
   if failures==1||failures%10==0{log.Printf("report failed (%d): %v",failures,e)}
   // Backoff avoids a request storm while the router has no Internet.
   for i:=1;i<failures&&delay<120*time.Second;i++{delay*=2}
   if delay>120*time.Second&&c.Interval<120{delay=120*time.Second}
  }else{
   if failures>0{log.Printf("connection recovered after %d failed reports",failures)}
   failures=0
   journal.Recovery(time.Now(),s.Uptime);journal.Flush(ctx,c.Server,c.Name,c.Token)
  }
  timer:=time.NewTimer(delay)
  select{case <-ctx.Done():timer.Stop();return;case <-timer.C:}
 }
}
