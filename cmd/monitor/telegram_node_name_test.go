package main

import (
 "context"
 "encoding/json"
 "io"
 "net/http"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestTelegramNodeDisplayName(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"display.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 ctx:=context.Background();now:=time.Date(2026,12,14,17,27,46,0,time.UTC)
 const node="internal-node-id"
 if _,e=db.Exec("INSERT INTO telegram_settings VALUES(1,1,'123456:abcdefghijklmnopqrstuv','123',1)");e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO node_latest(name,ts,payload) VALUES(?,?,?)",node,now.Unix(),`{"hostname":"router-host"}`);e!=nil{t.Fatal(e)}
 name,e:=readTelegramNodeName(ctx,db,node);if e!=nil||name!="router-host"{t.Fatal(name,e)}
 if _,e=db.Exec("INSERT INTO node_metadata(name,display_name) VALUES(?,?)",node,"原显示名称");e!=nil{t.Fatal(e)}
 if ok,e:=insertActiveAlert(db,node,"offline",now.Unix());e!=nil||!ok{t.Fatal(ok,e)}
 if _,e=db.Exec("UPDATE node_metadata SET display_name=? WHERE name=?","甲骨文 ARM",node);e!=nil{t.Fatal(e)}
 sent:=0
 client:=&http.Client{Transport:telegramTestTransport(func(r *http.Request)(*http.Response,error){
  var body struct{Text string `json:"text"`}
  if e:=json.NewDecoder(r.Body).Decode(&body);e!=nil{t.Fatal(e)}
  if !strings.Contains(body.Text,"节点: 甲骨文 ARM")||strings.Contains(body.Text,node){t.Fatal(body.Text)}
  expectedTitle,expectedEvent:="Monitor | 告警","事件: 节点离线"
  if sent==1{expectedTitle,expectedEvent="Monitor | 恢复通知","事件: 节点恢复在线"}
  if !strings.Contains(body.Text,expectedTitle)||!strings.Contains(body.Text,expectedEvent)||strings.Contains(body.Text,"offline")||strings.Contains(body.Text,"firing")||strings.Contains(body.Text,"resolved"){t.Fatal(body.Text)}
  expectedTime:="时间: 2026-12-15 01:27:46"
  if sent==1{expectedTime="时间: 2026-12-15 01:27:47"}
  if !strings.HasSuffix(body.Text,expectedTime){t.Fatal(body.Text)}
  sent++;return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(`{"ok":true}`)),Header:make(http.Header)},nil
 })}
 if _,e=processTelegramDelivery(ctx,db,client,now);e!=nil||sent!=1{t.Fatal(sent,e)}
 _,rows,e:=readTelegramPublic(ctx,db);if e!=nil||len(rows)!=1||rows[0].Node!=node||rows[0].DisplayName!="甲骨文 ARM"||rows[0].State!="sent"{t.Fatal(rows,e)}
 if ok,e:=resolveActiveAlert(db,node,"offline",now.Unix()+1);e!=nil||!ok{t.Fatal(ok,e)}
 if _,e=processTelegramDelivery(ctx,db,client,now.Add(time.Second));e!=nil||sent!=2{t.Fatal(sent,e)}
 if _,e=db.Exec("UPDATE node_metadata SET display_name='' WHERE name=?",node);e!=nil{t.Fatal(e)}
 name,e=readTelegramNodeName(ctx,db,node);if e!=nil||name!="router-host"{t.Fatal(name,e)}
 name,e=readTelegramNodeName(ctx,db,"unknown");if e!=nil||name!="unknown"{t.Fatal(name,e)}
}
