package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "strconv"
 "strings"
)

// Only compare consecutive accepted reports from the same interface and
// continuous host boot. An outage with missing WAN data is not proof of a
// redial. The WAN anchor is measured relative to host uptime rather than UTC.
func telegramWANReset(old,current Sample,elapsed int64)bool{
 if elapsed<=0||elapsed>600||old.WANUptime==nil||current.WANUptime==nil{return false}
 if old.WANInterface==""||old.WANInterface=="unavailable"||old.WANInterface!=current.WANInterface||old.WAN6Interface!=current.WAN6Interface{return false}
 if old.Uptime==0||current.Uptime<old.Uptime||current.Uptime-old.Uptime>uint64(elapsed+15){return false}
 hostDelta:=int64(current.Uptime-old.Uptime)
 if hostDelta<elapsed-15{return false}
 if *old.WANUptime>old.Uptime||*current.WANUptime>current.Uptime{return false}
 oldAnchor:=old.Uptime-*old.WANUptime
 newAnchor:=current.Uptime-*current.WANUptime
 // Allow clock/collection jitter; use the changed connection anchor to also
 // recognize a reset whose new uptime has already exceeded the old uptime.
 return newAnchor>oldAnchor&&newAnchor-oldAnchor>15
}

func observeTelegramWANTx(ctx context.Context,tx *sql.Tx,s Sample)error{
 if !strings.HasPrefix(strings.ToLower(s.OS),"openwrt")||s.WANUptime==nil||s.WANInterface==""||s.WANInterface=="unavailable"{return nil}
 var enabled bool
 if e:=tx.QueryRowContext(ctx,"SELECT wan FROM telegram_network_settings WHERE id=1").Scan(&enabled);e!=nil{return e}
 if !enabled{return nil}
 var ts int64;var payload string
 e:=tx.QueryRowContext(ctx,"SELECT ts,payload FROM traffic_baseline WHERE name=?",s.Name).Scan(&ts,&payload)
 if e==sql.ErrNoRows{return nil};if e!=nil{return e}
 var old Sample
 if json.Unmarshal([]byte(payload),&old)!=nil||!telegramWANReset(old,s,s.Timestamp.Unix()-ts){return nil}
 // The active boot cycle belongs to the previous sample because this hook
 // runs before observeBootCycleTx. A known changed boot ID always wins.
 var bootID string;var lastSeen int64
 e=tx.QueryRowContext(ctx,"SELECT boot_id,last_seen FROM boot_cycles WHERE name=? AND close_reason=''",s.Name).Scan(&bootID,&lastSeen)
 if e==sql.ErrNoRows{return nil};if e!=nil{return e}
 if lastSeen!=ts||(bootID!=""&&s.BootID!=""&&bootID!=s.BootID){return nil}
 return enqueueLifecycleTelegramTx(ctx,tx,s.Name,"wan_reconnected",strconv.FormatInt(s.Timestamp.Unix(),10),s.Timestamp.Unix())
}
