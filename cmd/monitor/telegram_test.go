package main

import (
 "context"
 "errors"
 "io"
 "net/http"
 "strings"
 "testing"
 "time"
)

type telegramTestTransport func(*http.Request)(*http.Response,error)
func(f telegramTestTransport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}

func TestTelegramTransport(t *testing.T){
 c:=telegramConfig{Enabled:true,Token:"123456:abcdefghijklmnopqrstuv",ChatID:"-100123456789"}
 client:=&http.Client{Transport:telegramTestTransport(func(r *http.Request)(*http.Response,error){
  if r.URL.Scheme!="https"||r.URL.Host!="api.telegram.org"||r.URL.Path!="/bot"+c.Token+"/sendMessage"||r.Method!="POST"{t.Fatal("wrong endpoint")}
  b,_:=io.ReadAll(r.Body);if !strings.Contains(string(b),c.ChatID)||!strings.Contains(string(b),"test message"){t.Fatal("missing message")}
  return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(`{"ok":true}`)),Header:make(http.Header)},nil
 })}
 if r:=sendTelegram(context.Background(),client,c,"test message");!r.Delivered||r.Retry{t.Fatal("success not recognized")}
 client.Transport=telegramTestTransport(func(*http.Request)(*http.Response,error){return nil,errors.New(c.Token)})
 if r:=sendTelegram(context.Background(),client,c,"test");!r.Retry||r.Delivered{t.Fatal("transport retry missing")}
 c.Token="bad/path";if r:=sendTelegram(context.Background(),client,c,"test");r.Retry||r.Delivered{t.Fatal("invalid credentials accepted")}
}
func TestTelegramResponsePolicy(t *testing.T){
 for _,x:=range []struct{status int;body string;ok,retry bool;delay time.Duration}{
  {200,`{"ok":true}`,true,false,0},
  {200,`{"ok":false}`,false,false,0},
  {200,"invalid",false,true,0},
  {401,`{"ok":false}`,false,false,0},
  {429,`{"ok":false,"parameters":{"retry_after":45}}`,false,true,45*time.Second},
  {500,"",false,true,0},
 }{r:=parseTelegramResponse(x.status,strings.NewReader(x.body));if r.Delivered!=x.ok||r.Retry!=x.retry||r.RetryAfter!=x.delay{t.Fatalf("status %d: %+v",x.status,r)}}
}
