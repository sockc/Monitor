package main

import (
 "context"
 "strconv"
 "database/sql"
 "encoding/json"
 "net/http"
 "time"
)

const (
 bootGapThresholdSeconds int64 = 60
 bootCycleHistoryLimit = 16
 bootCycleGapLimit = 100
 bootEstimateAnchorTolerance int64 = 120
 bootStepTolerance int64 = 15
)

// All times are server-observed UTC seconds. Until a stable boot identifier
// is available, continuity is inferred from successive uptime counters.
// These gaps are missing successful reports, not confirmed Internet outages.
type PersistentBootCycle struct {
 ID int64 `json:"id"`
 BootID string `json:"boot_id,omitempty"`
 BootEstimate int64 `json:"boot_estimate"`
 FirstSeen int64 `json:"first_seen"`
 LastSeen int64 `json:"last_seen"`
 LastUptime int64 `json:"last_uptime"`
 EndedAt int64 `json:"ended_at,omitempty"`
 CloseReason string `json:"close_reason,omitempty"`
 GapCount int64 `json:"gap_count"`
 GapSeconds int64 `json:"gap_seconds"`
 LongestGap int64 `json:"longest_gap_seconds"`
 ServerOverlapCount int64 `json:"server_overlap_count"`
 ServerOverlapSeconds int64 `json:"server_overlap_seconds"`
 ReportIntervalSeconds int64 `json:"report_interval_seconds,omitempty"`
}
type PersistentBootGap struct {
 Start int64 `json:"start"`
 End int64 `json:"end"`
 Seconds int64 `json:"seconds"`
 Cause string `json:"cause"`
}
type PersistentBootStats struct {
 Scope string `json:"scope"`
 ServerObservedSince int64 `json:"server_observed_since,omitempty"`
 ThresholdSeconds int64 `json:"threshold_seconds"`
 Current *PersistentBootCycle `json:"current"`
 Previous []PersistentBootCycle `json:"previous"`
 RecentGaps []PersistentBootGap `json:"recent_gaps"`
 UnconfirmedSince int64 `json:"unconfirmed_since,omitempty"`
 UnconfirmedSeconds int64 `json:"unconfirmed_seconds,omitempty"`
}

const bootCycleColumns="id,boot_estimate,first_seen,last_seen,last_uptime,ended_at,close_reason,gap_count,gap_seconds,longest_gap,boot_id,server_overlap_count,server_overlap_seconds,report_interval_seconds"

type bootCycleScanner interface { Scan(...any) error }
func scanBootCycle(row bootCycleScanner)(PersistentBootCycle,error){
 var c PersistentBootCycle
 e:=row.Scan(&c.ID,&c.BootEstimate,&c.FirstSeen,&c.LastSeen,&c.LastUptime,&c.EndedAt,&c.CloseReason,&c.GapCount,&c.GapSeconds,&c.LongestGap,&c.BootID,&c.ServerOverlapCount,&c.ServerOverlapSeconds,&c.ReportIntervalSeconds)
 return c,e
}
func bootAbs(x int64)int64{if x<0{return -x};return x}
// Accommodate intentionally slow reporting and normal request latency.
// Missing legacy metadata retains the historic 60-second rule.
func bootThreshold(interval int64)int64{if interval<1||interval>86400{return bootGapThresholdSeconds};return max(bootGapThresholdSeconds,2*interval+15)}

func closeBootCycleTx(ctx context.Context,tx *sql.Tx,name,reason string)error{
 // The exact shutdown/reboot instant is unknown. End coverage at the
 // last accepted report, not the time the server noticed the change.
 _,e:=tx.ExecContext(ctx,"UPDATE boot_cycles SET ended_at=last_seen,close_reason=? WHERE name=? AND close_reason=''",reason,name)
 return e
}

func observeBootCycleTx(ctx context.Context,tx *sql.Tx,s Sample)error{
 // Called only after authentication and the existing monotonic report fence,
 // in the same transaction as heartbeat, traffic baseline and latest sample.
 if s.Uptime==0||s.Timestamp.IsZero()||s.Uptime>uint64(150*365*86400)||s.Timestamp.Unix()<=int64(s.Uptime){
  return closeBootCycleTx(ctx,tx,s.Name,"uptime_unavailable")
 }
 ts,u:=s.Timestamp.Unix(),int64(s.Uptime)
 estimate:=ts-u
 reboot:=false
 interval:=s.ReportIntervalSeconds
 if interval<0||interval>86400{interval=0}
 prev,e:=scanBootCycle(tx.QueryRowContext(ctx,"SELECT "+bootCycleColumns+" FROM boot_cycles WHERE name=? AND close_reason=''",s.Name))
 if e!=nil&&e!=sql.ErrNoRows{return e}
 if e==nil{
  if ts<=prev.LastSeen{return nil}
  // A counter decrease or inconsistent elapsed time implies a new or
  // uncertain boot boundary. Never count the interval across that boundary.
  dt,du:=ts-prev.LastSeen,u-prev.LastUptime
  reason:=""
  if prev.BootID!=""&&s.BootID!=""&&prev.BootID!=s.BootID{reason="boot_id_changed"}else if du< -2{reason="uptime_reset"}else if bootAbs(dt-du)>bootStepTolerance||bootAbs(estimate-prev.BootEstimate)>bootEstimateAnchorTolerance{reason="continuity_uncertain"}
  if reason==""{
   gap,serverSeconds,serverCount:=int64(0),int64(0),int64(0)
   if interval==0{interval=prev.ReportIntervalSeconds}
   if dt>=max(bootThreshold(interval),bootThreshold(prev.ReportIntervalSeconds)){
    gap=dt
    cause:="unknown"
    serverSeconds,e=serverOverlapTx(ctx,tx,prev.LastSeen,ts)
    if e!=nil{return e}
    // Overlap means possible Server involvement, not proven cause.
    if serverSeconds>0{cause="server_overlap";serverCount=1}
    if _,e=tx.ExecContext(ctx,"INSERT INTO boot_gaps(name,cycle_id,start,end,cause) VALUES(?,?,?,?,?)",s.Name,prev.ID,prev.LastSeen,ts,cause);e!=nil{return e}
    // Bounded details; lifetime cycle totals survive detail pruning.
    if _,e=tx.ExecContext(ctx,"DELETE FROM boot_gaps WHERE name=? AND cycle_id=? AND start NOT IN (SELECT start FROM boot_gaps WHERE name=? AND cycle_id=? ORDER BY start DESC LIMIT ?)",s.Name,prev.ID,s.Name,prev.ID,bootCycleGapLimit);e!=nil{return e}
   }
   _,e=tx.ExecContext(ctx,"UPDATE boot_cycles SET last_seen=?,last_uptime=?,boot_id=CASE WHEN boot_id='' THEN ? ELSE boot_id END,gap_count=gap_count+CASE WHEN ?>0 THEN 1 ELSE 0 END,gap_seconds=gap_seconds+?,longest_gap=MAX(longest_gap,?),server_overlap_count=server_overlap_count+?,server_overlap_seconds=server_overlap_seconds+?,report_interval_seconds=? WHERE name=? AND id=?",ts,u,s.BootID,gap,gap,gap,serverCount,serverSeconds,interval,s.Name,prev.ID)
   return e
  }
  reboot=reason=="boot_id_changed"||reason=="uptime_reset"
  if e=closeBootCycleTx(ctx,tx,s.Name,reason);e!=nil{return e}
 }
 // No retrospective seed: existing minute-derived history has different
 // precision and may include an uncertain prefix. Keep it separate.
 if _,e=tx.ExecContext(ctx,"INSERT INTO boot_cycles(name,id,boot_estimate,first_seen,last_seen,last_uptime,boot_id,report_interval_seconds) VALUES(?,?,?,?,?,?,?,?)",s.Name,ts,estimate,ts,ts,u,s.BootID,interval);e!=nil{return e}
 if reboot{if e=enqueueLifecycleTelegramTx(ctx,tx,s.Name,"reboot",strconv.FormatInt(ts,10),ts);e!=nil{return e}}
 // Keep the latest 16 observed periods including the active period.
 if _,e=tx.ExecContext(ctx,"DELETE FROM boot_gaps WHERE name=? AND cycle_id IN (SELECT id FROM boot_cycles WHERE name=? ORDER BY id DESC LIMIT -1 OFFSET ?)",s.Name,s.Name,bootCycleHistoryLimit);e!=nil{return e}
 _,e=tx.ExecContext(ctx,"DELETE FROM boot_cycles WHERE name=? AND id IN (SELECT id FROM boot_cycles WHERE name=? ORDER BY id DESC LIMIT -1 OFFSET ?)",s.Name,s.Name,bootCycleHistoryLimit)
 return e
}

func queryPersistentBootStats(ctx context.Context,db *sql.DB,name string,now time.Time)(PersistentBootStats,error){
 out:=PersistentBootStats{Scope:"observed_boot_cycles",ThresholdSeconds:bootGapThresholdSeconds,Previous:[]PersistentBootCycle{},RecentGaps:[]PersistentBootGap{}}
 tx,e:=db.BeginTx(ctx,&sql.TxOptions{ReadOnly:true});if e!=nil{return out,e};defer tx.Rollback()
 var revoked int
 if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM agent_tokens WHERE name=? AND hash='REVOKED')",name).Scan(&revoked);e!=nil{return out,e}
 if revoked!=0{return out,sql.ErrNoRows}
 if e=tx.QueryRowContext(ctx,"SELECT first_seen FROM server_observation_state WHERE id=1").Scan(&out.ServerObservedSince);e!=nil&&e!=sql.ErrNoRows{return out,e}
 rows,e:=tx.QueryContext(ctx,"SELECT "+bootCycleColumns+" FROM boot_cycles WHERE name=? ORDER BY id DESC LIMIT ?",name,bootCycleHistoryLimit);if e!=nil{return out,e}
 for rows.Next(){
  c,e:=scanBootCycle(rows);if e!=nil{rows.Close();return out,e}
  if c.CloseReason==""{out.Current=&c}else{out.Previous=append(out.Previous,c)}
 }
 if e=rows.Err();e!=nil{rows.Close();return out,e}
 if e=rows.Close();e!=nil{return out,e}
 if out.Current!=nil{
  c:=out.Current
  out.ThresholdSeconds=bootThreshold(c.ReportIntervalSeconds)
  if age:=now.Unix()-c.LastSeen;age>=out.ThresholdSeconds{out.UnconfirmedSince=c.LastSeen;out.UnconfirmedSeconds=age}
  rows,e=tx.QueryContext(ctx,"SELECT start,end,end-start,cause FROM boot_gaps WHERE name=? AND cycle_id=? ORDER BY start DESC LIMIT ?",name,c.ID,bootGapDetailLimit);if e!=nil{return out,e}
  for rows.Next(){var g PersistentBootGap;if e=rows.Scan(&g.Start,&g.End,&g.Seconds,&g.Cause);e!=nil{rows.Close();return out,e};out.RecentGaps=append(out.RecentGaps,g)}
  if e=rows.Err();e!=nil{rows.Close();return out,e};if e=rows.Close();e!=nil{return out,e}
 }
 if e=tx.Commit();e!=nil{return out,e}
 return out,nil
}

func registerBootCycles(mux *http.ServeMux,s *Store,authorized func(http.ResponseWriter,*http.Request)bool){
 mux.HandleFunc("/api/v1/boot-cycles",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return}
  w.Header().Set("Cache-Control","no-store")
  if r.Method!=http.MethodGet{http.Error(w,"method",405);return}
  name:=r.URL.Query().Get("name");if !validNodeName(name){http.Error(w,"invalid node",400);return}
  s.RLock();_,ok:=s.Nodes[name];s.RUnlock()
  if !ok{http.Error(w,"unknown node",404);return}
  ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel()
  result,e:=queryPersistentBootStats(ctx,s.db,name,time.Now())
  if e==sql.ErrNoRows{http.Error(w,"unknown node",404);return}
  if e!=nil{http.Error(w,"database error",500);return}
  w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(result)
 })
}


// One bounded indexed roster query for the homepage; no per-card history scans.
// A nil summary represents an unobserved cycle, not zero interruptions.
type BootCardSummary struct{
 FirstSeen int64 `json:"first_seen"`
 LastSeen int64 `json:"last_seen"`
 GapCount int64 `json:"gap_count"`
 ServerOverlapCount int64 `json:"server_overlap_count"`
}
func readBootCardSummaries(ctx context.Context,db *sql.DB)(map[string]*BootCardSummary,error){
 rows,e:=db.QueryContext(ctx,"SELECT name,first_seen,last_seen,gap_count,server_overlap_count FROM boot_cycles WHERE close_reason='' AND last_seen>first_seen AND NOT EXISTS(SELECT 1 FROM agent_tokens WHERE agent_tokens.name=boot_cycles.name AND hash='REVOKED')")
 if e!=nil{return nil,e};defer rows.Close()
 out:=map[string]*BootCardSummary{}
 for rows.Next(){var name string;var v BootCardSummary;if e=rows.Scan(&name,&v.FirstSeen,&v.LastSeen,&v.GapCount,&v.ServerOverlapCount);e!=nil{return nil,e};out[name]=&v}
 return out,rows.Err()
}
