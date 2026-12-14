package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "strings"
)

// The internal node ID remains the event identity. Resolve the display
// name at delivery time so queued notices follow the latest saved name.
func telegramNodeLabel(node,display,payload string)string{
 if v:=strings.TrimSpace(display);v!=""{return v}
 var sample struct{Hostname string `json:"hostname"`}
 if json.Unmarshal([]byte(payload),&sample)==nil{
  if v:=strings.TrimSpace(sample.Hostname);v!=""{return v}
 }
 return node
}
func readTelegramNodeName(ctx context.Context,db *sql.DB,node string)(string,error){
 var display,payload string
 e:=db.QueryRowContext(ctx,"SELECT COALESCE((SELECT display_name FROM node_metadata WHERE name=?),''),COALESCE((SELECT payload FROM node_latest WHERE name=?),'')",node,node).Scan(&display,&payload)
 if e!=nil{return "",e}
 return telegramNodeLabel(node,display,payload),nil
}
