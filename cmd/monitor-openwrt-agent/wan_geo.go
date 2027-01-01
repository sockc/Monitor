package main

import (
 "context"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/netip"
 "strings"
 "sync"
 "time"

 "github.com/sockc/Monitor/internal/wanip"
)

type wanGeo struct{IP,Location,CountryCode string}

// The provider queries the explicit assigned address, not the HTTPS path.
// A proxy can carry the request but cannot become the queried IP.
func lookupWANGeo(ctx context.Context,client *http.Client,ip string)(wanGeo,error){
 if !wanip.Public(ip,4)&&!wanip.Public(ip,6){return wanGeo{},errors.New("not a public WAN IP")}
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,"https://ipwho.is/"+ip+"?lang=zh-CN",nil);if e!=nil{return wanGeo{},e}
 req.Header.Set("User-Agent","Monitor-OpenWrt-Agent")
 resp,e:=client.Do(req);if e!=nil{return wanGeo{},e};defer resp.Body.Close()
 if resp.StatusCode!=http.StatusOK{return wanGeo{},errors.New("location HTTP failure")}
 var r struct{Success bool `json:"success"`;IP string `json:"ip"`;Country string `json:"country"`;City string `json:"city"`;Region string `json:"region"`;CountryCode string `json:"country_code"`}
 if e=json.NewDecoder(io.LimitReader(resp.Body,16*1024)).Decode(&r);e!=nil{return wanGeo{},e}
 a,e:=netip.ParseAddr(r.IP);if e!=nil||!r.Success||a.String()!=ip{return wanGeo{},errors.New("location response IP mismatch")}
 country,area:=strings.TrimSpace(r.Country),strings.TrimSpace(r.City)
 if area==""{area=strings.TrimSpace(r.Region)}
 if len([]rune(country))>60||len([]rune(area))>60{return wanGeo{},errors.New("location too long")}
 loc:=country;if area!=""&&area!=country{if loc!=""{loc+=" · "};loc+=area}
 if loc==""{return wanGeo{},errors.New("empty location")}
 code:=strings.ToUpper(strings.TrimSpace(r.CountryCode));if len(code)!=2||code[0]<'A'||code[0]>'Z'||code[1]<'A'||code[1]>'Z'{code=""}
 return wanGeo{ip,loc,code},nil
}

type wanGeoSampler struct{mu sync.RWMutex;value wanGeo}
func(s *wanGeoSampler)snapshot()wanGeo{s.mu.RLock();defer s.mu.RUnlock();return s.value}
func(s *wanGeoSampler)run(ctx context.Context,ips *wanIPSampler){
 client:=&http.Client{Timeout:5*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 defer client.CloseIdleConnections()
 var attempted string;var next,minimum time.Time
 ticker:=time.NewTicker(15*time.Second);defer ticker.Stop()
 for ctx.Err()==nil{
  now:=time.Now();v:=ips.snapshot();ip:=wanip.GeoIP(v.IPv4,v.IPv6)
  if ip!=""&&!now.Before(minimum)&&(ip!=attempted||!now.Before(next)){
   attempted=ip;minimum=now.Add(time.Minute);next=now.Add(5*time.Minute)
   if g,e:=lookupWANGeo(ctx,client,ip);e==nil{
    current:=ips.snapshot();if wanip.GeoIP(current.IPv4,current.IPv6)==ip{s.mu.Lock();s.value=g;s.mu.Unlock();next=now.Add(24*time.Hour)}
   }
  }
  select{case <-ctx.Done():return;case <-ticker.C:}
 }
}
