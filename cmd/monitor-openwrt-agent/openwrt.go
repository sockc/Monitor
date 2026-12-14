package main

import (
 "context"
 "encoding/json"
 "math"
 "os"
 "os/exec"
 "strconv"
 "strings"
 "sync"
 "time"
)

// OpenWrt netifd is authoritative for WAN identity. A default route may
// lead through a VPN/TUN device and must not be used as the first choice.
type ifStatus struct {
 Up bool `json:"up"`
 Device string `json:"device"`
 L3Device string `json:"l3_device"`
 Uptime *uint64 `json:"uptime,omitempty"`
}
func parseIfStatus(raw []byte) (string, bool) {
 var s ifStatus
 if json.Unmarshal(raw, &s) != nil || !s.Up { return "", false }
 for _, name := range []string{s.L3Device, s.Device} {
  if validNetworkDevice(name) { return name, true }
 }
 return "", false
}
func validNetworkDevice(name string) bool {
 if name == "" || name=="." || name==".." || name=="unavailable" || len(name) > 32 { return false }
 for _, c := range name {
  if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '_' && c != '-' && c != '.' { return false }
 }
 return name != "lo"
}
func netifdState(logical string) (string,*uint64) {
 ctx, cancel := context.WithTimeout(context.Background(), 1200*time.Millisecond)
 defer cancel()
 output, err := exec.CommandContext(ctx, "ubus", "call", "network.interface."+logical, "status").Output()
 if err != nil || len(output) > 32*1024 { return "",nil }
 name, ok := parseIfStatus(output)
 if !ok { return "",nil }
 if _, err := os.Stat("/sys/class/net/"+name); err != nil { return "",nil }
 var status ifStatus; if json.Unmarshal(output,&status)!=nil{return name,nil}
 return name,status.Uptime
}
func fallbackDefaultWAN(data string) string {
 for index, line := range strings.Split(data, "\n") {
  if index == 0 { continue }
  f := strings.Fields(line)
  if len(f) < 4 || f[1] != "00000000" || !validNetworkDevice(f[0]) { continue }
  flags, err := strconv.ParseUint(f[3], 16, 32)
  if err != nil || flags&1 == 0 { continue }
  lower := strings.ToLower(f[0])
  if strings.HasPrefix(lower, "tun") || strings.HasPrefix(lower, "wg") ||
    strings.HasPrefix(lower, "tailscale") || strings.HasPrefix(lower, "clash") ||
    strings.HasPrefix(lower, "utun") || strings.HasPrefix(lower, "tap") { continue }
  return f[0]
 }
 return ""
}
func findWAN(override string) (string,string,*uint64) {
 wan,uptime := netifdState("wan")
 wan6,uptime6 := netifdState("wan6")
 if override!=""{
  if _,err:=os.Stat("/sys/class/net/"+override);err!=nil{return "",wan6,nil}
  if override==wan{return override,wan6,uptime}
  if override==wan6{return override,wan6,uptime6}
  return override,wan6,nil
 }
 if wan == "" {
  if wan6 != "" { wan = wan6;uptime=uptime6
  } else if raw, err := os.ReadFile("/proc/net/route"); err == nil {
   wan = fallbackDefaultWAN(string(raw))
  }
 }
 return wan,wan6,uptime
}
type wanCache struct {
 mu sync.Mutex
 device, wan6, override, lan string
 uptime *uint64
 next time.Time
 observed time.Time
}
func (c *wanCache) get() (string,string,*uint64) {
 c.mu.Lock()
 defer c.mu.Unlock()
 if now:=time.Now(); now.Before(c.next) { return c.device,c.wan6,estimatedWANUptime(c.uptime,c.observed,now) }
 c.device,c.wan6,c.uptime=findWAN(c.override)
 c.observed=time.Now()
 c.next=c.observed.Add(60*time.Second)
 if c.device==""{c.next=time.Now().Add(10*time.Second)}
 return c.device,c.wan6,c.uptime
}
func (c *wanCache) invalidate(){
 c.mu.Lock();defer c.mu.Unlock()
 // A failed counter read triggers re-discovery, but do not invoke ubus more often than one retry per report.
 c.device,c.wan6,c.uptime="", "", nil
 c.observed=time.Time{}
 // Preserve the discovery deadline to avoid repeated subprocesses on missing interfaces.
}
// Extrapolate only within the cache lifetime; the next netifd read is authoritative.
func estimatedWANUptime(base *uint64, observed, now time.Time) *uint64 {
 if base==nil || observed.IsZero() || now.Before(observed) {return nil}
 elapsed:=uint64(now.Sub(observed)/time.Second)
 if elapsed>60 || *base > ^uint64(0)-elapsed {return nil}
 value:=*base+elapsed
 return &value
}
func readCounter(path string)*uint64{
 raw,e:=os.ReadFile(path);if e!=nil{return nil}
 n,e:=strconv.ParseUint(strings.TrimSpace(string(raw)),10,64);if e!=nil{return nil};return &n
}
// ARP only describes recently resolved IPv4 neighbours; it is not an online-device census.
func countLANNeighbors(raw,device string) uint64 {
 seen:=map[string]bool{}
 for _,line:=range strings.Split(raw,"\n"){
  v:=strings.Fields(line);if len(v)<6||v[5]!=device{continue}
  flags,e:=strconv.ParseUint(v[2],0,32);if e!=nil||flags&2==0{continue}
  mac:=strings.ToLower(v[3]);if len(mac)!=17||mac=="00:00:00:00:00:00"{continue}
  seen[mac]=true
 }
 return uint64(len(seen))
}
func lanNeighborCount(device string)*uint64{
 if !validNetworkDevice(device){return nil}
 if _,e:=os.Stat("/sys/class/net/"+device);e!=nil{return nil}
 raw,e:=os.ReadFile("/proc/net/arp");if e!=nil{return nil}
 count:=countLANNeighbors(string(raw),device);return &count
}

// Temperature is optional. Reporting an unsupported sensor as 0C would
// incorrectly imply a healthy, meaningful measurement.
func parseTemp(raw string) (float64,bool) {
 v,err:=strconv.ParseFloat(strings.TrimSpace(raw),64)
 if err!=nil || math.IsNaN(v) || math.IsInf(v,0) {return 0,false}
 if v>1000 {v/=1000}
 if v<=0||v>125 {return 0,false}
 return v,true
}
func cpuThermal() *float64 {
 zones,_:=os.ReadDir("/sys/class/thermal")
 for _,z:=range zones {
  if !strings.HasPrefix(z.Name(),"thermal_zone") {continue}
  path:="/sys/class/thermal/"+z.Name()
  kind,_:=os.ReadFile(path+"/type")
  name:=strings.ToLower(strings.TrimSpace(string(kind)))
  if !strings.Contains(name,"cpu")&&!strings.Contains(name,"soc")&&!strings.Contains(name,"package")&&!strings.Contains(name,"processor") {continue}
  b,e:=os.ReadFile(path+"/temp");if e!=nil {continue}
  if v,ok:=parseTemp(string(b));ok{return &v}
 }
 hwmons,_:=os.ReadDir("/sys/class/hwmon")
 for _,h:=range hwmons{
  if !strings.HasPrefix(h.Name(),"hwmon"){continue}
  path:="/sys/class/hwmon/"+h.Name()
  kind,_:=os.ReadFile(path+"/name")
  label,_:=os.ReadFile(path+"/temp1_label")
  desc:=strings.ToLower(string(kind)+" "+string(label))
  if !strings.Contains(desc,"cpu")&&!strings.Contains(desc,"soc")&&!strings.Contains(desc,"coretemp"){continue}
  b,e:=os.ReadFile(path+"/temp1_input");if e!=nil {continue}
  if v,ok:=parseTemp(string(b));ok{return &v}
 }
 return nil
}
