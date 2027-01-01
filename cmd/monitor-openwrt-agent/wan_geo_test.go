package main

import (
 "context"
 "io"
 "net/http"
 "strings"
 "testing"
)
type wanGeoTestTransport func(*http.Request)(*http.Response,error)
func(f wanGeoTestTransport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestWANGeoExplicitAddress(t *testing.T){
 ip:="2408:8256:1234:1::9"
 responseIP:=ip
 calls:=0
 client:=&http.Client{Transport:wanGeoTestTransport(func(r *http.Request)(*http.Response,error){
  calls++
  if r.URL.Host!="ipwho.is"||r.URL.Path!="/"+ip||r.URL.Query().Get("lang")!="zh-CN"{t.Fatal(r.URL)}
  return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(`{"success":true,"ip":"`+responseIP+`","country":"中国","city":"广州","country_code":"CN"}`)),Header:make(http.Header)},nil
 })}
 g,e:=lookupWANGeo(context.Background(),client,ip);if e!=nil||g.IP!=ip||g.Location!="中国 · 广州"||g.CountryCode!="CN"{t.Fatal(g,e)}
 responseIP="8.8.8.8"
 if _,e=lookupWANGeo(context.Background(),client,ip);e==nil{t.Fatal("accepted proxy IP")}
 if _,e=lookupWANGeo(context.Background(),client,"10.1.2.3");e==nil||calls!=2{t.Fatal("queried private address",calls,e)}
}
