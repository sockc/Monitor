package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "log"
 "net/http"
 "time"
)

const serverObservationInterval=30*time.Second
const serverObservationGapThreshold int64=90
const serverObservationLimit=512

type ServerObservationGap struct{
 Start int64 `json:"start"`
 End int64 `json:"end"`
 Kind string `json:"kind"`
}
type ServerObservation struct{
 FirstSeen int64 `json:"first_seen,omitempty"`
 LastSeen int64 `json:"last_seen,omitempty"`
 Stopped bool `json:"stopped"`
 Recent []ServerObservationGap `json:"recent"`
}

// Server-local observation, independent of Agent heartbeat and alert policy.
// A clean stop has a known start; crash/timer gaps are only observation gaps.
// No claim about external reachability, reverse proxy health or planned cause.
func observeServerRuntime(ctx context.Context,db *sql.DB,now time.Time,mode string)error{
 ts:=now.Unix()
 if ts<=0{return nil}
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 var last int64;var stopped bool
 e=tx.QueryRowContext(ctx,"SELECT last_seen,stopped FROM server_observation_state WHERE id=1").Scan(&last,&stopped)
 if e==sql.ErrNoRows{
  if mode=="stop"{return nil}
  if _,e=tx.ExecContext(ctx,"INSERT INTO server_observation_state(id,first_seen,last_seen,stopped) VALUES(1,?,?,0)",ts,ts);e!=nil{return e}
  return tx.Commit()
 }
 if e!=nil{return e}
 // Never create negative, overlapping or retroactive intervals if the clock
 // moves backward. Once it catches up a later observation can continue.
 if ts<last{
  // A final in-flight pulse can commit just after listener closure.
  // Do not move the checkpoint backward; still mark the stop boundary.
  if mode!="stop"{return nil}
  ts=last
 }
 if stopped&&mode=="stop"{return nil}
 kind:=""
 if ts>last{
  switch{
  case stopped:kind="server_stopped"
  case mode=="start":kind="server_restart_unobserved"
  case ts-last>=serverObservationGapThreshold:kind="server_observation_gap"
  }
 }
 if kind!=""{
  if _,e=tx.ExecContext(ctx,"INSERT INTO server_observation_gaps(start,end,kind) VALUES(?,?,?)",last,ts,kind);e!=nil{return e}
  if _,e=tx.ExecContext(ctx,"DELETE FROM server_observation_gaps WHERE start NOT IN (SELECT start FROM server_observation_gaps ORDER BY start DESC LIMIT ?)",serverObservationLimit);e!=nil{return e}
 }
 if _,e=tx.ExecContext(ctx,"UPDATE server_observation_state SET last_seen=?,stopped=? WHERE id=1",ts,mode=="stop");e!=nil{return e}
 return tx.Commit()
}

func runServerObservation(ctx context.Context,db *sql.DB){
 ticker:=time.NewTicker(serverObservationInterval);defer ticker.Stop()
 for{
  select{
  case <-ctx.Done():return
  case <-ticker.C:
   c,cancel:=context.WithTimeout(ctx,4*time.Second)
   e:=observeServerRuntime(c,db,time.Now(),"pulse");cancel()
   if e!=nil&&ctx.Err()==nil{log.Printf("server observation checkpoint: %v",e)}
  }
 }
}

// Intervals are nonoverlapping by construction. Union clipping also defends
// against an older/corrupt duplicate interval inflating the measured overlap.
// This is used once per recovered >=60s Agent gap, never on every heartbeat.
func serverOverlapTx(ctx context.Context,tx *sql.Tx,start,end int64)(int64,error){
 if end<=start{return 0,nil}
 rows,e:=tx.QueryContext(ctx,"SELECT MAX(start,?),MIN(end,?) FROM server_observation_gaps WHERE start<? AND end>? ORDER BY start",start,end,end,start)
 if e!=nil{return 0,e};defer rows.Close()
 var total,right int64
 for rows.Next(){
  var l,r int64;if e=rows.Scan(&l,&r);e!=nil{return 0,e}
  if l<right{l=right};if r>l{total+=r-l;right=r}
 }
 if e=rows.Err();e!=nil{return 0,e}
 return total,nil
}

func queryServerObservation(ctx context.Context,db *sql.DB)(ServerObservation,error){
 out:=ServerObservation{Recent:[]ServerObservationGap{}}
 tx,e:=db.BeginTx(ctx,&sql.TxOptions{ReadOnly:true});if e!=nil{return out,e};defer tx.Rollback()
 e=tx.QueryRowContext(ctx,"SELECT first_seen,last_seen,stopped FROM server_observation_state WHERE id=1").Scan(&out.FirstSeen,&out.LastSeen,&out.Stopped)
 if e!=nil&&e!=sql.ErrNoRows{return out,e}
 rows,e:=tx.QueryContext(ctx,"SELECT start,end,kind FROM server_observation_gaps ORDER BY start DESC LIMIT 50");if e!=nil{return out,e}
 for rows.Next(){var g ServerObservationGap;if e=rows.Scan(&g.Start,&g.End,&g.Kind);e!=nil{rows.Close();return out,e};out.Recent=append(out.Recent,g)}
 if e=rows.Err();e!=nil{rows.Close();return out,e};if e=rows.Close();e!=nil{return out,e}
 if e=tx.Commit();e!=nil{return out,e};return out,nil
}
func registerServerObservation(mux *http.ServeMux,s *Store,authorized func(http.ResponseWriter,*http.Request)bool){
 mux.HandleFunc("/api/v1/server-observation",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return};w.Header().Set("Cache-Control","no-store")
  if r.Method!=http.MethodGet{http.Error(w,"method",405);return}
  ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel()
  out,e:=queryServerObservation(ctx,s.db)
  if e!=nil{http.Error(w,"database error",500);return}
  w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(out)
 })
}
