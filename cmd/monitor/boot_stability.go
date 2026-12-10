package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "math"
 "net/http"
 "time"
)

// Historical inference only: the retained minute table records successful
// reports, not whether the host or the Monitor server was running. Never
// label a missing minute as a confirmed Internet outage or machine failure.
const bootHistoryDays = 31
const bootGapDetailLimit = 20

type BootHeartbeatGap struct {
 Start int64 `json:"start"`
 End int64 `json:"end"`
 MissingMinutes int64 `json:"missing_minutes"`
 Cause string `json:"cause"`
}

type BootStability struct {
 Scope string `json:"scope"`
 BootTime int64 `json:"boot_time,omitempty"`
 LastSeen int64 `json:"last_seen,omitempty"`
 Available bool `json:"available"`
 CoverageStart int64 `json:"coverage_start,omitempty"`
 CoverageEnd int64 `json:"coverage_end,omitempty"`
 HistoryLimited bool `json:"history_limited"`
 LeadingUnknown bool `json:"leading_unknown"`
 BootEstimated bool `json:"boot_estimated"`
 ObservedMinutes int64 `json:"observed_minutes"`
 ExpectedMinutes int64 `json:"expected_minutes"`
 HeartbeatPercent *float64 `json:"heartbeat_percent"`
 GapCount int64 `json:"gap_count"`
 MissingMinutes int64 `json:"missing_minutes"`
 LongestGapMinutes int64 `json:"longest_gap_minutes"`
 RecentGaps []BootHeartbeatGap `json:"recent_gaps"`
 UnconfirmedSince int64 `json:"unconfirmed_since,omitempty"`
 UnconfirmedSeconds int64 `json:"unconfirmed_seconds,omitempty"`
 RecordedNetworkAlerts *int64 `json:"recorded_network_alerts"`
}

func queryBootStability(ctx context.Context,db *sql.DB,node Node,now time.Time)(BootStability,error){
 out:=BootStability{Scope:"retained_heartbeat_minutes",RecentGaps:[]BootHeartbeatGap{}}
 // Timestamp is stamped by the server at ingestion; system uptime is
 // supplied by the Agent. This is an estimate, not a stable boot identifier.
 boot,e:=time.Parse(time.RFC3339,bootTimeFromSample(node.Sample))
 if e!=nil||node.LastSeen.IsZero()||node.LastSeen.After(now)||boot.After(node.LastSeen){return out,nil}
 out.BootTime=boot.Unix()
 out.BootEstimated=true
 out.LastSeen=node.LastSeen.Unix()
 if age:=now.Sub(node.LastSeen);age>=time.Minute{
  // No later heartbeat proves that this gap belongs to the last-known
  // boot. Keep the open interval separate from completed historical gaps.
  out.UnconfirmedSince=out.LastSeen
  out.UnconfirmedSeconds=int64(age/time.Second)
 }
 current:=now.Unix()/60*60
 // The minute containing the estimated boot could contain prior-boot
 // samples. Exclude it unless boot was exactly at the minute boundary.
 first:=(boot.Unix()+59)/60*60
 cutoff:=current-bootHistoryDays*86400
 out.HistoryLimited=first<cutoff
 if first<cutoff{first=cutoff}
 last:=out.LastSeen/60*60
 if first>last{return out,nil}
 tx,e:=db.BeginTx(ctx,&sql.TxOptions{ReadOnly:true})
 if e!=nil{return out,e}
 defer tx.Rollback()
 // Indexed per-node range, at most 44,641 buckets. Do not scan raw samples
 // or extrapolate monthly archived alert counts across a boot boundary.
 rows,e:=tx.QueryContext(ctx,"SELECT ts FROM heartbeat_minutes WHERE name=? AND ts>=? AND ts<=? ORDER BY ts",node.Name,first,last)
 if e!=nil{return out,e}
 var previous int64
 have:=false
 for rows.Next(){
  var stamp int64
  if e=rows.Scan(&stamp);e!=nil{rows.Close();return out,e}
  if stamp%60!=0{continue}
  if !have{
   out.CoverageStart=stamp
   out.LeadingUnknown=stamp>first||out.HistoryLimited
   have=true
  }else if stamp>previous+60{
   gap:=BootHeartbeatGap{Start:previous+60,End:stamp,MissingMinutes:(stamp-previous)/60-1,Cause:"unknown"}
   out.GapCount++
   out.MissingMinutes+=gap.MissingMinutes
   if gap.MissingMinutes>out.LongestGapMinutes{out.LongestGapMinutes=gap.MissingMinutes}
   if len(out.RecentGaps)==bootGapDetailLimit{copy(out.RecentGaps,out.RecentGaps[1:]);out.RecentGaps=out.RecentGaps[:bootGapDetailLimit-1]}
   out.RecentGaps=append(out.RecentGaps,gap)
  }
  if stamp<current{out.ObservedMinutes++}
  previous=stamp
 }
 if e=rows.Err();e!=nil{rows.Close();return out,e}
 if e=rows.Close();e!=nil{return out,e}
 if !have||out.ObservedMinutes==0{
  out.CoverageStart=0
  out.LeadingUnknown=true
  return out,nil
 }
 out.CoverageEnd=previous+60
 if out.CoverageEnd>current{out.CoverageEnd=current}
 out.ExpectedMinutes=(out.CoverageEnd-out.CoverageStart)/60
 if out.ExpectedMinutes<out.ObservedMinutes||out.ExpectedMinutes-out.ObservedMinutes!=out.MissingMinutes{
  // Corrupt or inconsistent coverage must not produce a fabricated ratio.
  return BootStability{},sql.ErrNoRows
 }
 out.Available=true
 if out.ExpectedMinutes>=3{
  v:=math.Round(float64(out.ObservedMinutes)/float64(out.ExpectedMinutes)*10000)/100
  out.HeartbeatPercent=&v
 }
 // Count recorded network alert starts inside the same observed interval.
 // This is a count of existing policy-driven alarms, not a count of all
 // actual network interruptions. Maintenance and probe support may hide events.
 var count int64
 if e=tx.QueryRowContext(ctx,"SELECT COUNT(*) FROM alert_events WHERE node=? AND kind='network' AND start>=? AND start<?",node.Name,out.CoverageStart,out.CoverageEnd).Scan(&count);e!=nil{return out,e}
 out.RecordedNetworkAlerts=&count
 for i,j:=0,len(out.RecentGaps)-1;i<j;i,j=i+1,j-1{out.RecentGaps[i],out.RecentGaps[j]=out.RecentGaps[j],out.RecentGaps[i]}
 if e=tx.Commit();e!=nil{return out,e}
 return out,nil
}

func registerBootStability(mux *http.ServeMux,s *Store,authorized func(http.ResponseWriter,*http.Request)bool){
 mux.HandleFunc("/api/v1/boot-stability",func(w http.ResponseWriter,r *http.Request){
  if !authorized(w,r){return}
  w.Header().Set("Cache-Control","no-store")
  if r.Method!=http.MethodGet{http.Error(w,"method",405);return}
  name:=r.URL.Query().Get("name")
  if !validNodeName(name){http.Error(w,"invalid node",400);return}
  s.RLock();node,ok:=s.Nodes[name];now:=time.Now();s.RUnlock()
  if !ok{http.Error(w,"unknown node",404);return}
  node.Name=name
  ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel()
  out,e:=queryBootStability(ctx,s.db,node,now)
  if e!=nil{http.Error(w,"database error",500);return}
  w.Header().Set("Content-Type","application/json")
  json.NewEncoder(w).Encode(out)
 })
}
