package main

import (
 "context"
 "encoding/json"
 "net/netip"
 "os"
 "os/exec"
 "strconv"
 "strings"
 "sync"
 "time"

 "github.com/sockc/Monitor/internal/wanip"
)

// Only netifd-assigned addresses are eligible. In particular, a delegated
// IPv6 prefix is not itself a WAN interface address, and neither a TUN
// default route nor a successful HTTPS query establishes WAN identity.
type wanAddress struct {
 Address string `json:"address"`
 Mask *int `json:"mask"`
 Temporary bool `json:"temporary"`
 Preferred *uint64 `json:"preferred"`
 Valid *uint64 `json:"valid"`
}
type wanAddressStatus struct {
 ifStatus
 IPv4 []wanAddress `json:"ipv4-address"`
 IPv6 []wanAddress `json:"ipv6-address"`
 PD []wanAddress `json:"ipv6-prefix"`
}
type wanAddressSnapshot struct { IPv4,IPv6,PD string }
func wanAddressDevice(s wanAddressStatus)string{
 if !s.Up{return ""}
 dev:=s.L3Device;if dev==""{dev=s.Device}
 if !validNetworkDevice(dev){return ""}
 lower:=strings.ToLower(dev)
 for _,p:=range []string{"tun","tap","utun","wg","tailscale","clash","nikki","mihomo","sing-box","homeproxy","passwall"}{
  if strings.HasPrefix(lower,p){return ""}
 }
 return dev
}
func readWANAddressStatus(ctx context.Context,logical string)(wanAddressStatus,bool){
 timeout,cancel:=context.WithTimeout(ctx,1200*time.Millisecond);defer cancel()
 raw,e:=exec.CommandContext(timeout,"ubus","call","network.interface."+logical,"status").Output()
 var s wanAddressStatus
 if e!=nil||len(raw)>48*1024||json.Unmarshal(raw,&s)!=nil{return s,false}
 dev:=wanAddressDevice(s)
 if dev==""{return s,false}
 if _,e=os.Stat("/sys/class/net/"+dev);e!=nil{return s,false}
 // A custom-named TUN/TAP interface must not become a WAN IP source.
 if _,e=os.Stat("/sys/class/net/"+dev+"/tun_flags");e==nil{return s,false}
 return s,true
}
func selectWANAddress(statuses []wanAddressStatus,override,previous string,family int)string{
 var public,local []netip.Addr
 for _,s:=range statuses{
  dev:=wanAddressDevice(s);if dev==""||(override!=""&&dev!=override){continue}
  values:=s.IPv4;if family==6{values=s.IPv6}
  for _,v:=range values{
   if v.Temporary||(v.Valid!=nil&&*v.Valid==0)||(v.Preferred!=nil&&*v.Preferred==0){continue}
   a,ok:=wanip.Address(v.Address,family);if !ok{continue}
   if wanip.Public(a.String(),family){public=append(public,a)}else{local=append(local,a)}
  }
 }
 candidates:=public;if len(candidates)==0{candidates=local}
 // Retain a still-assigned address through changes in array order and
 // additional addresses. Do not retain it when no longer authoritative.
 for _,a:=range candidates{if a.String()==previous{return previous}}
 if len(candidates)==0{return ""}
 best:=candidates[0];for _,a:=range candidates[1:]{if a.Less(best){best=a}}
 return best.String()
}
func selectWANPD(statuses []wanAddressStatus,override string)string{
 var prefixes []string;seen:=map[string]bool{}
 for _,s:=range statuses{
  dev:=wanAddressDevice(s);if dev==""||(override!=""&&dev!=override){continue}
  for _,v:=range s.PD{
   if v.Mask==nil||(v.Valid!=nil&&*v.Valid==0)||(v.Preferred!=nil&&*v.Preferred==0){continue}
   p,ok:=wanip.CanonicalPD(v.Address+"/"+strconv.Itoa(*v.Mask));if ok&&p!=""&&!seen[p]{seen[p]=true;prefixes=append(prefixes,p)}
  }
 }
 p,ok:=wanip.CanonicalPD(strings.Join(prefixes,","));if !ok{return ""};return p
}
type wanIPSampler struct{mu sync.RWMutex;value wanAddressSnapshot}
func(s *wanIPSampler)snapshot()wanAddressSnapshot{s.mu.RLock();defer s.mu.RUnlock();return s.value}
func(s *wanIPSampler)run(ctx context.Context,override string){
 for ctx.Err()==nil{
  var statuses []wanAddressStatus
  for _,logical:=range []string{"wan","wan6","wan_6"}{
   if state,ok:=readWANAddressStatus(ctx,logical);ok{statuses=append(statuses,state)}
  }
  previous:=s.snapshot()
  next:=wanAddressSnapshot{
   IPv4:selectWANAddress(statuses,override,previous.IPv4,4),
   IPv6:selectWANAddress(statuses,override,previous.IPv6,6),
   PD:selectWANPD(statuses,override),
  }
  if ctx.Err()!=nil{return}
  s.mu.Lock();s.value=next;s.mu.Unlock()
  timer:=time.NewTimer(60*time.Second)
  select{case <-ctx.Done():timer.Stop();return;case <-timer.C:}
 }
}
