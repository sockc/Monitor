package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "time"
)

var errTelegramInvalid=errors.New("invalid telegram settings")
var errTelegramBusy=errors.New("telegram test rate limit or queue full")

type telegramSettingsInput struct {
 Enabled bool `json:"enabled"`
 Token string `json:"token"`
 ChatID string `json:"chat_id"`
 ClearToken bool `json:"clear_token"`
 Network *telegramNetworkSettings `json:"network,omitempty"`
}
type telegramPublicSettings struct {
 Enabled bool `json:"enabled"`
 Configured bool `json:"configured"`
 Network telegramNetworkSettings `json:"network"`
 ChatID string `json:"chat_id"`
}
type telegramPublicDelivery struct {
 ID int64 `json:"id"`
 Node string `json:"node"`
 DisplayName string `json:"display_name,omitempty"`
 Kind string `json:"kind"`
 Phase string `json:"phase"`
 State string `json:"state"`
 Created int64 `json:"created"`
 Finished int64 `json:"finished"`
 Attempts int `json:"attempts"`
 HTTPStatus int `json:"http_status"`
}

func saveTelegramSettings(ctx context.Context,db *sql.DB,in telegramSettingsInput,now time.Time)error{
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 var old telegramConfig;var rev int64
 e=tx.QueryRowContext(ctx,"SELECT enabled,token,chat_id,revision FROM telegram_settings WHERE id=1").Scan(&old.Enabled,&old.Token,&old.ChatID,&rev)
 if e!=nil&&!errors.Is(e,sql.ErrNoRows){return e}
 c:=telegramConfig{Enabled:in.Enabled,Token:in.Token,ChatID:in.ChatID}
 if in.ClearToken{
  if in.Enabled||in.Token!=""{return errTelegramInvalid}
  c=telegramConfig{}
 }else if c.Token==""{c.Token=old.Token}
 if !validTelegramConfig(c){return errTelegramInvalid}
 if in.Network!=nil&&!validTelegramNetworkSettings(*in.Network){return errTelegramInvalid}
 if in.ClearToken{in.Network=&telegramNetworkSettings{IPv6Mode:"off"}}
 networkChanged:=false
 if in.Network!=nil{
  var oldNetwork telegramNetworkSettings
  if e=tx.QueryRowContext(ctx,"SELECT ipv4,ipv6_mode,wan,wan_ipv4,ipv6_pd FROM telegram_network_settings WHERE id=1").Scan(&oldNetwork.IPv4,&oldNetwork.IPv6Mode,&oldNetwork.WAN,&oldNetwork.WANIPv4,&oldNetwork.IPv6PD);e!=nil{return e}
  if oldNetwork!=*in.Network{
   networkChanged=true
   if _,e=tx.ExecContext(ctx,"UPDATE telegram_network_settings SET ipv4=?,ipv6_mode=?,wan=?,wan_ipv4=?,ipv6_pd=? WHERE id=1",in.Network.IPv4,in.Network.IPv6Mode,in.Network.WAN,in.Network.WANIPv4,in.Network.IPv6PD);e!=nil{return e}
   if _,e=tx.ExecContext(ctx,`UPDATE telegram_deliveries SET state='cancelled',finished=? WHERE phase='lifecycle' AND state='pending' AND ((kind='ipv4_changed' AND ?=0) OR (kind='ipv6_changed' AND ?<>'address') OR (kind='ipv6_prefix_changed' AND ?<>'prefix') OR (kind='wan_reconnected' AND ?=0) OR (kind='wan_ipv4_changed' AND ?=0) OR (kind='ipv6_pd_changed' AND ?=0))`,now.Unix(),in.Network.IPv4,in.Network.IPv6Mode,in.Network.IPv6Mode,in.Network.WAN,in.Network.WANIPv4,in.Network.IPv6PD);e!=nil{return e}
  }
 }
 if c==old{
  if !networkChanged{return nil}
  if e=appendManagementAuditTx(ctx,tx,"global","telegram_settings_saved",now);e!=nil{return e}
  return tx.Commit()
 }
 if _,e=tx.ExecContext(ctx,"INSERT INTO telegram_settings(id,enabled,token,chat_id,revision) VALUES(1,?,?,?,?) ON CONFLICT(id) DO UPDATE SET enabled=excluded.enabled,token=excluded.token,chat_id=excluded.chat_id,revision=excluded.revision",c.Enabled,c.Token,c.ChatID,rev+1);e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"UPDATE telegram_deliveries SET state='cancelled',finished=? WHERE state='pending' AND revision<>?",now.Unix(),rev+1);e!=nil{return e}
 if e=appendManagementAuditTx(ctx,tx,"global","telegram_settings_saved",now);e!=nil{return e}
 return tx.Commit()
}

func queueTelegramTest(ctx context.Context,db *sql.DB,now time.Time)error{
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 var c telegramConfig;var rev int64
 e=tx.QueryRowContext(ctx,"SELECT enabled,token,chat_id,revision FROM telegram_settings WHERE id=1").Scan(&c.Enabled,&c.Token,&c.ChatID,&rev)
 if errors.Is(e,sql.ErrNoRows){return errTelegramInvalid};if e!=nil{return e}
 if !c.Enabled||!validTelegramConfig(c){return errTelegramInvalid}
 var recent,pending int
 if e=tx.QueryRowContext(ctx,"SELECT COUNT(*) FROM telegram_deliveries WHERE phase='test' AND created>?",now.Unix()-60).Scan(&recent);e!=nil{return e}
 if e=tx.QueryRowContext(ctx,"SELECT COUNT(*) FROM telegram_deliveries WHERE state='pending'").Scan(&pending);e!=nil{return e}
 if recent>0||pending>=1000{return errTelegramBusy}
 if _,e=tx.ExecContext(ctx,"INSERT INTO telegram_deliveries(event_id,node,kind,phase,revision,created,next_attempt) VALUES(?,'','test','test',?,?,?)",-now.UnixNano(),rev,now.Unix(),now.Unix());e!=nil{return e}
 return tx.Commit()
}

func readTelegramPublic(ctx context.Context,db *sql.DB)(telegramPublicSettings,[]telegramPublicDelivery,error){
 c,_,e:=readTelegramSettings(ctx,db)
 p:=telegramPublicSettings{Enabled:c.Enabled,Configured:c.Token!="",ChatID:c.ChatID}
 out:=[]telegramPublicDelivery{}
 if e!=nil{return p,out,e}
 if p.Network,e=readTelegramNetworkSettings(ctx,db);e!=nil{return p,out,e}
 rows,e:=db.QueryContext(ctx,"SELECT d.id,d.node,d.kind,d.phase,d.state,d.created,d.finished,d.attempts,d.http_status,COALESCE(m.display_name,''),COALESCE(l.payload,'') FROM telegram_deliveries d LEFT JOIN node_metadata m ON m.name=d.node LEFT JOIN node_latest l ON l.name=d.node ORDER BY d.id DESC LIMIT 100");if e!=nil{return p,out,e};defer rows.Close()
 for rows.Next(){var v telegramPublicDelivery;var display,payload string;if e=rows.Scan(&v.ID,&v.Node,&v.Kind,&v.Phase,&v.State,&v.Created,&v.Finished,&v.Attempts,&v.HTTPStatus,&display,&payload);e!=nil{return p,out,e};if v.Node!=""{v.DisplayName=telegramNodeLabel(v.Node,display,payload)};out=append(out,v)}
 return p,out,rows.Err()
}

func registerTelegram(mux *http.ServeMux,db *sql.DB,authorized func(http.ResponseWriter,*http.Request)bool){
 mux.HandleFunc("/api/v1/telegram",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return}
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("X-Content-Type-Options","nosniff")
  if r.Method=="GET"{
   p,rows,e:=readTelegramPublic(r.Context(),db);if e!=nil{http.Error(w,"database error",500);return}
   w.Header().Set("Content-Type","application/json")
   json.NewEncoder(w).Encode(struct{Settings telegramPublicSettings `json:"settings"`; Deliveries []telegramPublicDelivery `json:"deliveries"`}{p,rows});return
  }
  if r.Method!="POST"{http.Error(w,"method",405);return}
  if r.Header.Get("Origin")==""||!sameOrigin(r){http.Error(w,"origin",403);return}
  r.Body=http.MaxBytesReader(w,r.Body,4096);defer r.Body.Close()
  var in struct{Action string `json:"action"`;telegramSettingsInput}
  d:=json.NewDecoder(r.Body);d.DisallowUnknownFields()
  if d.Decode(&in)!=nil||d.Decode(new(any))!=io.EOF{http.Error(w,"invalid request",400);return}
  var e error
  switch in.Action{
  case "save":e=saveTelegramSettings(r.Context(),db,in.telegramSettingsInput,time.Now())
  case "test":e=queueTelegramTest(r.Context(),db,time.Now())
  default:http.Error(w,"invalid action",400);return
  }
  if errors.Is(e,errTelegramInvalid){http.Error(w,"invalid settings",400);return}
  if errors.Is(e,errTelegramBusy){http.Error(w,"test rate limited or queue full",429);return}
  if e!=nil{http.Error(w,"database error",500);return}
  w.WriteHeader(204)
 })
}

// A revision persists after clearing credentials, since SQLite free pages
// can retain old values. Old backups without the table remain downloadable.
func backupContainsTelegramSettings(ctx context.Context,path string)(bool,error){
 db,e:=backupReadDB(path,true);if e!=nil{return false,e};defer db.Close()
 var exists int
 if e=db.QueryRowContext(ctx,"SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='telegram_settings'").Scan(&exists);e!=nil||exists==0{return false,e}
 if e=db.QueryRowContext(ctx,"SELECT COUNT(*) FROM telegram_settings").Scan(&exists);e!=nil{return false,e}
 return exists>0,nil
}
