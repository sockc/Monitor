// Package publicip measures the Agent's HTTPS egress addresses, not the
// reverse proxy address observed by the Monitor Server.
package publicip

import (
 "context"
 "io"
 "net"
 "net/http"
 "net/netip"
 "strings"
 "sync"
 "time"
)

const Interval=2*time.Minute

type Snapshot struct{IPv4,IPv6 string}
type Sampler struct{mu sync.RWMutex;value Snapshot;once sync.Once}
func NewSampler()*Sampler{return &Sampler{}}
func(s *Sampler) Snapshot()Snapshot{s.mu.RLock();defer s.mu.RUnlock();return s.value}
func(s *Sampler) Start(ctx context.Context,version string){
 s.once.Do(func(){go s.run(ctx,version)})
}
func(s *Sampler) run(ctx context.Context,version string){
 c4,c6:=client("4"),client("6");defer c4.CloseIdleConnections();defer c6.CloseIdleConnections()
 for ctx.Err()==nil{
  v:=Snapshot{IPv4:lookup(ctx,c4,"4",version),IPv6:lookup(ctx,c6,"6",version)}
  if ctx.Err()!=nil{return}
  s.mu.Lock();s.value=v;s.mu.Unlock()
  timer:=time.NewTimer(Interval)
  select{case <-ctx.Done():timer.Stop();return;case <-timer.C:}
 }
}
func client(family string)*http.Client{
 t:=&http.Transport{Proxy:nil,DisableKeepAlives:true,TLSHandshakeTimeout:3*time.Second,DialContext:func(ctx context.Context,network,address string)(net.Conn,error){
  d:=net.Dialer{Timeout:3*time.Second};return d.DialContext(ctx,"tcp"+family,address)
 }}
 return &http.Client{Transport:t,Timeout:4*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
}
func lookup(ctx context.Context,c *http.Client,family,version string)string{
 if family!="4"&&family!="6"{return ""}
 url:="https://api.ipify.org";if family=="6"{url="https://api6.ipify.org"}
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,url,nil);if e!=nil{return ""}
 req.Header.Set("User-Agent","Monitor-Agent/"+version)
 resp,e:=c.Do(req);if e!=nil{return ""};defer resp.Body.Close()
 if resp.StatusCode!=http.StatusOK{return ""}
 b,e:=io.ReadAll(io.LimitReader(resp.Body,129));if e!=nil||len(b)>128{return ""}
 return canonical(string(b),family)
}
func canonical(raw,family string)string{
 a,e:=netip.ParseAddr(strings.TrimSpace(raw))
 if e!=nil||a.Zone()!=""||a.Is4In6()||!a.IsGlobalUnicast()||a.IsPrivate(){return ""}
 if family=="4"&&!a.Is4()||family=="6"&&!a.Is6(){return ""}
 if netip.MustParsePrefix("100.64.0.0/10").Contains(a)||netip.MustParsePrefix("192.0.2.0/24").Contains(a)||netip.MustParsePrefix("198.51.100.0/24").Contains(a)||netip.MustParsePrefix("203.0.113.0/24").Contains(a)||netip.MustParsePrefix("2001:db8::/32").Contains(a){return ""}
 return a.String()
}
