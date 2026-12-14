package main

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "regexp"
 "strconv"
 "time"
)

var telegramTokenPattern=regexp.MustCompile(`^[0-9]{5,20}:[A-Za-z0-9_-]{20,128}$`)
var telegramChatPattern=regexp.MustCompile(`^-?[0-9]{1,19}$`)

type telegramConfig struct {
 Enabled bool `json:"enabled"`
 Token string `json:"token"`
 ChatID string `json:"chat_id"`
}

func validTelegramConfig(c telegramConfig) bool {
 if !c.Enabled && c.Token=="" && c.ChatID=="" {return true}
 if !telegramTokenPattern.MatchString(c.Token)||!telegramChatPattern.MatchString(c.ChatID){return false}
 id,e:=strconv.ParseInt(c.ChatID,10,64)
 return e==nil&&id!=0
}

type telegramResult struct {
 Delivered bool
 Retry bool
 RetryAfter time.Duration
 Code int
}

func telegramClient() *http.Client {
 return &http.Client{
  Transport:&http.Transport{Proxy:nil,DialContext:webhookDial,TLSHandshakeTimeout:3*time.Second,DisableKeepAlives:true},
  Timeout:8*time.Second,
  CheckRedirect:func(*http.Request,[]*http.Request)error{return errors.New("telegram redirect forbidden")},
 }
}

// Only the official Bot API host is allowed. No credentials, response body,
// URL or transport error are returned to callers or written to logs.
func sendTelegram(ctx context.Context,client *http.Client,c telegramConfig,message string) telegramResult {
 if !c.Enabled||!validTelegramConfig(c)||message==""||len([]rune(message))>4096{return telegramResult{}}
 ctx,cancel:=context.WithTimeout(ctx,8*time.Second);defer cancel()
 body,e:=json.Marshal(map[string]string{"chat_id":c.ChatID,"text":message});if e!=nil{return telegramResult{}}
 req,e:=http.NewRequestWithContext(ctx,http.MethodPost,"https://api.telegram.org/bot"+c.Token+"/sendMessage",bytes.NewReader(body));if e!=nil{return telegramResult{}}
 req.Header.Set("Content-Type","application/json")
 res,e:=client.Do(req);if e!=nil{return telegramResult{Retry:true}}
 defer res.Body.Close()
 return parseTelegramResponse(res.StatusCode,res.Body)
}

func parseTelegramResponse(status int,body io.Reader) telegramResult{
 var payload struct{
  OK bool `json:"ok"`
  Parameters struct{RetryAfter int64 `json:"retry_after"`} `json:"parameters"`
 }
 raw,e:=io.ReadAll(io.LimitReader(body,16385))
 valid:=e==nil&&len(raw)<=16384&&json.Unmarshal(raw,&payload)==nil
 out:=telegramResult{Code:status}
 if status>=200&&status<300&&valid&&payload.OK{out.Delivered=true;return out}
 out.Retry=status==429||status>=500||(status>=200&&status<300&&!valid)
 if status==429&&valid&&payload.Parameters.RetryAfter>0{
  seconds:=payload.Parameters.RetryAfter;if seconds>86400{seconds=86400}
  out.RetryAfter=time.Duration(seconds)*time.Second
 }
 return out
}
