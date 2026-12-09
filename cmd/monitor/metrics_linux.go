//go:build linux

package main

import (
 "bufio"
 "os"
 "fmt"
 "runtime"
 "strconv"
 "strings"
 "sync"
 "syscall"
 "time"
)
type cpuTimes struct{idle,total uint64}
var linuxStaticOnce sync.Once
var linuxHost,linuxOS,linuxCPU string
func linuxStaticInfo()(string,string,string){linuxStaticOnce.Do(func(){linuxHost,_=os.Hostname();linuxOS=linuxDistribution();linuxCPU=cpuModel()});return linuxHost,linuxOS,linuxCPU}
func readCPU()cpuTimes{
 b,e:=os.ReadFile("/proc/stat");if e!=nil{return cpuTimes{}}
 line:=strings.SplitN(string(b),"\n",2)[0];f:=strings.Fields(line);if len(f)<5{return cpuTimes{}}
 var t cpuTimes
 for i,x:=range f[1:]{if i>=8{break};v,_:=strconv.ParseUint(x,10,64);t.total+=v;if i==3||i==4{t.idle+=v}}
 return t
}
func percent(used,total uint64)float64{if total==0{return 0};return float64(used)*100/float64(total)}
func collect(name string,prev cpuTimes)(Sample,cpuTimes){
 now:=readCPU();var cpu float64
 if now.total>prev.total&&now.idle>=prev.idle&&now.idle-prev.idle<=now.total-prev.total{cpu=percent(now.total-prev.total-(now.idle-prev.idle),now.total-prev.total)}
 host,osName,model:=linuxStaticInfo()
 s:=Sample{Name:name,Hostname:host,OS:osName,Arch:runtime.GOARCH,CPUCores:runtime.NumCPU(),CPU:cpu,Timestamp:time.Now().UTC(),CPUModel:model} 
 if b,e:=os.ReadFile("/proc/loadavg");e==nil{f:=strings.Fields(string(b));if len(f)>=3{s.Load1,_=strconv.ParseFloat(f[0],64);s.Load5,_=strconv.ParseFloat(f[1],64);s.Load15,_=strconv.ParseFloat(f[2],64)}}
 if b,e:=os.ReadFile("/proc/diskstats");e==nil{var read,write uint64;for _,line:=range strings.Split(string(b),"\n"){f:=strings.Fields(line);if len(f)<14{continue};dev:=f[2];if strings.HasPrefix(dev,"loop")||strings.HasPrefix(dev,"ram")||strings.HasPrefix(dev,"dm-"){continue};if !strings.HasPrefix(dev,"sd")&&!strings.HasPrefix(dev,"vd")&&!strings.HasPrefix(dev,"xvd")&&!strings.HasPrefix(dev,"nvme"){continue};if strings.HasPrefix(dev,"nvme")&&strings.Contains(dev,"p"){continue};if _,e:=strconv.Atoi(string(dev[len(dev)-1]));e==nil&&!strings.HasPrefix(dev,"nvme"){continue};sectorsRead,_:=strconv.ParseUint(f[5],10,64);sectorsWritten,_:=strconv.ParseUint(f[9],10,64);read+=sectorsRead*512;write+=sectorsWritten*512};s.DiskReadBytes=read;s.DiskWriteBytes=write}
 f,e:=os.Open("/proc/meminfo");if e==nil{
  m:=map[string]uint64{};sc:=bufio.NewScanner(f)
  for sc.Scan(){parts:=strings.Fields(sc.Text());if len(parts)>=2{v,_:=strconv.ParseUint(parts[1],10,64);m[strings.TrimSuffix(parts[0],":")]=v}}
  f.Close();if m["SwapTotal"]>0{s.SwapTotal=m["SwapTotal"]*1024;if m["SwapFree"]<=m["SwapTotal"]{s.SwapUsed=(m["SwapTotal"]-m["SwapFree"])*1024}};if m["MemTotal"]>0{total:=m["MemTotal"]*1024;available:=m["MemAvailable"]*1024;if available>total{available=total};s.MemoryTotal=total;s.MemoryUsed=total-available;s.Memory=percent(s.MemoryUsed,total)}
 }
 var st syscall.Statfs_t
 if syscall.Statfs("/",&st)==nil&&st.Blocks>0{total:=st.Blocks*uint64(st.Bsize);free:=st.Bavail*uint64(st.Bsize);if free>total{free=total};s.DiskTotal=total;s.DiskUsed=total-free;s.Disk=percent(s.DiskUsed,total)}
 // Use one routed interface, never sum bridges, VPN and their parent.
 s.WANInterface="unavailable"
 if raw,e:=os.ReadFile("/proc/net/dev");e==nil{
  v4,_:=os.ReadFile("/proc/net/route");v6,_:=os.ReadFile("/proc/net/ipv6_route")
  dev:=strings.TrimSpace(os.Getenv("MONITOR_NETWORK_INTERFACE"))
  if dev==""{dev=linuxDefaultIPv4(string(v4));if dev==""{dev=linuxDefaultIPv6(string(v6))}}
  if rx,tx,ok:=linuxInterfaceCounters(string(raw),dev);ok{s.WANInterface=dev;s.RxBytes=rx;s.TxBytes=tx}
 }
 b,e:=os.ReadFile("/proc/uptime");if e==nil{v:=strings.Fields(string(b));if len(v)>0{n,_:=strconv.ParseFloat(v[0],64);s.Uptime=uint64(n)}}
 return s,now
}

func linuxDistribution()string{
 b,e:=os.ReadFile("/etc/os-release");if e!=nil{return "Linux"}
 name,version,pretty:="","",""
 for _,line:=range strings.Split(string(b),"\n"){
  if !strings.Contains(line,"="){continue}
  pair:=strings.SplitN(line,"=",2);value:=strings.Trim(pair[1], " \"'")
  switch pair[0]{
  case "NAME":name=value
  case "VERSION_ID":version=value
  case "PRETTY_NAME":pretty=value
  }
 }
 if name!=""{if version!=""{return name+" "+version};return name}
 if pretty!=""{return pretty}
 return "Linux"
}

func cpuModel()string{b,e:=os.ReadFile("/proc/cpuinfo");if e!=nil{return ""};for _,line:=range strings.Split(string(b),"\n"){parts:=strings.SplitN(line,":",2);if len(parts)==2&&(strings.TrimSpace(parts[0])=="model name"||strings.TrimSpace(parts[0])=="Hardware"){return fmt.Sprintf("%.120s",strings.TrimSpace(parts[1]))}};return ""}

func linuxDefaultIPv4(raw string)string{
 var best string;var metric uint64
 for _,line:=range strings.Split(raw,"\n"){f:=strings.Fields(line);if len(f)<8||f[1]!="00000000"||f[7]!="00000000"||f[0]=="lo"{continue}
  flags,e:=strconv.ParseUint(f[3],16,32);if e!=nil||flags&1==0||flags&0x200!=0{continue}
  m,e:=strconv.ParseUint(f[6],10,64);if e!=nil{continue}
  if best==""||m<metric{best=f[0];metric=m}
 };return best
}
func linuxDefaultIPv6(raw string)string{
 var best string;var metric uint64
 for _,line:=range strings.Split(raw,"\n"){f:=strings.Fields(line);if len(f)<10||f[0]!=strings.Repeat("0",32)||f[1]!="00"||f[3]!="00"||f[9]=="lo"{continue}
  flags,e:=strconv.ParseUint(f[8],16,32);if e!=nil||flags&1==0||flags&0x200!=0{continue}
  m,e:=strconv.ParseUint(f[5],16,64);if e!=nil{continue}
  if best==""||m<metric{best=f[9];metric=m}
 };return best
}
func linuxInterfaceCounters(raw,dev string)(uint64,uint64,bool){
 if dev==""||dev=="lo"{return 0,0,false}
 for _,line:=range strings.Split(raw,"\n"){p:=strings.SplitN(line,":",2);if len(p)!=2||strings.TrimSpace(p[0])!=dev{continue}
  v:=strings.Fields(p[1]);if len(v)<16{return 0,0,false};rx,e:=strconv.ParseUint(v[0],10,64);tx,e2:=strconv.ParseUint(v[8],10,64);return rx,tx,e==nil&&e2==nil
 };return 0,0,false
}
