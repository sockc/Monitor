package main

import (
 "context"
 "crypto/sha256"
 "crypto/subtle"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "net/http"
 "path/filepath"
 "strings"
 "sync"
 "time"
)
// NodeProfile stores optional plan information shown in the dashboard.
// has_ipv4/has_ipv6 are tri-state: -1 unknown, 0 no, 1 yes.
type NodeProfile struct{
 Provider string `json:"provider"`
 CountryCode string `json:"country_code"`
 PriceValue float64 `json:"price_value"`
 PriceCurrency string `json:"price_currency"`
 BillingCycle string `json:"billing_cycle"`
 PeriodStart string `json:"period_start"`
 PortMbps int `json:"port_mbps"`
 HasIPv4 int `json:"has_ipv4"`
 HasIPv6 int `json:"has_ipv6"`
}
func defaultNodeProfile() NodeProfile {return NodeProfile{PriceCurrency:"USD",BillingCycle:"year",HasIPv4:-1,HasIPv6:-1}}
func validNodeProfile(p NodeProfile)bool{
 if len([]rune(p.Provider))>80||len(p.CountryCode)!=0&&len(p.CountryCode)!=2||p.PriceValue<0||p.PriceValue>100000000||p.PriceValue!=p.PriceValue||p.PortMbps<0||p.PortMbps>1000000||p.HasIPv4< -1||p.HasIPv4>1||p.HasIPv6< -1||p.HasIPv6>1{return false}
 for _,c:=range p.CountryCode{if c<'A'||c>'Z'{return false}}
 switch p.PriceCurrency {case "USD","CNY","EUR","GBP","HKD","JPY","SGD","TWD","AUD","CAD":default:return false}
 switch p.BillingCycle {case "month","quarter","year","one_time":default:return false}
 if p.PeriodStart!=""{d,e:=time.Parse("2006-01-02",p.PeriodStart);if e!=nil||d.Format("2006-01-02")!=p.PeriodStart{return false}}
 return true
}
func readNodeProfiles(ctx context.Context,db *sql.DB)(map[string]NodeProfile,error){
 rows,e:=db.QueryContext(ctx,"SELECT name,provider,country_code,price_value,price_currency,billing_cycle,period_start,port_mbps,has_ipv4,has_ipv6 FROM node_profile");if e!=nil{return nil,e};defer rows.Close()
 out:=map[string]NodeProfile{}
 for rows.Next(){var name string;var p NodeProfile;if e=rows.Scan(&name,&p.Provider,&p.CountryCode,&p.PriceValue,&p.PriceCurrency,&p.BillingCycle,&p.PeriodStart,&p.PortMbps,&p.HasIPv4,&p.HasIPv6);e!=nil{return nil,e};out[name]=p}
 return out,rows.Err()
}
type Point struct{Time int64 `json:"time"`;CPU float64 `json:"cpu"`; Memory float64 `json:"memory"`; Disk float64 `json:"disk"`; CPUMin float64 `json:"cpu_min"`; CPUMax float64 `json:"cpu_max"`; MemoryMin float64 `json:"memory_min"`; MemoryMax float64 `json:"memory_max"`; DiskMin float64 `json:"disk_min"`; DiskMax float64 `json:"disk_max"`; Count int64 `json:"count"`}
func openDB(path string)(*sql.DB,error){
 if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{return nil,err}
 db,err:=sql.Open("sqlite",path);if err!=nil{return nil,err}
 db.SetMaxOpenConns(1)
 // Incremental auto-vacuum is only enabled on new empty databases.
 var tables int
 if err=db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table'").Scan(&tables);err!=nil{db.Close();return nil,err}
 if tables==0{if _,err=db.Exec("PRAGMA auto_vacuum=INCREMENTAL");err!=nil{db.Close();return nil,err}}
 for _,q:=range []string{
 "PRAGMA journal_mode=WAL",
 "PRAGMA busy_timeout=5000",
 // Connection-local auto checkpoint; journal_size_limit applies after successful checkpoints.
 "PRAGMA wal_autocheckpoint=256",
 "PRAGMA journal_size_limit=67108864",
 "CREATE TABLE IF NOT EXISTS samples(name TEXT NOT NULL,ts INTEGER NOT NULL,cpu REAL NOT NULL,memory REAL NOT NULL,disk REAL NOT NULL,payload TEXT NOT NULL,PRIMARY KEY(name,ts))",
 "CREATE INDEX IF NOT EXISTS idx_samples_ts ON samples(ts)",
 "CREATE TABLE IF NOT EXISTS node_latest(name TEXT PRIMARY KEY,ts INTEGER NOT NULL,payload TEXT NOT NULL)",
 "CREATE TABLE IF NOT EXISTS traffic_baseline(name TEXT PRIMARY KEY,ts INTEGER NOT NULL,payload TEXT NOT NULL)",
 "CREATE TABLE IF NOT EXISTS heartbeat_minutes(name TEXT NOT NULL,ts INTEGER NOT NULL,PRIMARY KEY(name,ts))",
 "CREATE INDEX IF NOT EXISTS idx_heartbeat_minutes_ts ON heartbeat_minutes(ts)",
 "CREATE TABLE IF NOT EXISTS boot_cycles(name TEXT NOT NULL,id INTEGER NOT NULL,boot_estimate INTEGER NOT NULL,first_seen INTEGER NOT NULL,last_seen INTEGER NOT NULL,last_uptime INTEGER NOT NULL,ended_at INTEGER NOT NULL DEFAULT 0,close_reason TEXT NOT NULL DEFAULT '',gap_count INTEGER NOT NULL DEFAULT 0,gap_seconds INTEGER NOT NULL DEFAULT 0,longest_gap INTEGER NOT NULL DEFAULT 0,boot_id TEXT NOT NULL DEFAULT '',server_overlap_count INTEGER NOT NULL DEFAULT 0,server_overlap_seconds INTEGER NOT NULL DEFAULT 0,report_interval_seconds INTEGER NOT NULL DEFAULT 0,PRIMARY KEY(name,id))",
 "CREATE UNIQUE INDEX IF NOT EXISTS boot_cycle_active ON boot_cycles(name) WHERE close_reason=''",
 "CREATE TABLE IF NOT EXISTS server_observation_state(id INTEGER PRIMARY KEY CHECK(id=1),first_seen INTEGER NOT NULL,last_seen INTEGER NOT NULL,stopped INTEGER NOT NULL DEFAULT 0)",
 "CREATE TABLE IF NOT EXISTS server_observation_gaps(start INTEGER PRIMARY KEY,end INTEGER NOT NULL,kind TEXT NOT NULL CHECK(kind IN ('server_stopped','server_restart_unobserved','server_observation_gap')))",
 "CREATE TABLE IF NOT EXISTS boot_gaps(name TEXT NOT NULL,cycle_id INTEGER NOT NULL,start INTEGER NOT NULL,end INTEGER NOT NULL,cause TEXT NOT NULL DEFAULT 'unknown',PRIMARY KEY(name,cycle_id,start))",
 "CREATE TABLE IF NOT EXISTS agent_stability_events(name TEXT NOT NULL,id TEXT NOT NULL,credential_hash TEXT NOT NULL,boot_id TEXT NOT NULL,start INTEGER NOT NULL,end INTEGER NOT NULL,start_uptime INTEGER NOT NULL,end_uptime INTEGER NOT NULL,kind TEXT NOT NULL,interrupted INTEGER NOT NULL,received INTEGER NOT NULL,PRIMARY KEY(name,id))",
 "CREATE INDEX IF NOT EXISTS agent_stability_recent ON agent_stability_events(name,end DESC,id)",
 "CREATE TABLE IF NOT EXISTS resource_history(name TEXT NOT NULL,span INTEGER NOT NULL,ts INTEGER NOT NULL,expires INTEGER NOT NULL,n INTEGER NOT NULL,cpu_sum REAL NOT NULL,mem_sum REAL NOT NULL,disk_sum REAL NOT NULL,cpu_min REAL NOT NULL,cpu_max REAL NOT NULL,mem_min REAL NOT NULL,mem_max REAL NOT NULL,disk_min REAL NOT NULL,disk_max REAL NOT NULL,PRIMARY KEY(name,span,ts,expires))",
 "CREATE INDEX IF NOT EXISTS idx_resource_history_span_ts ON resource_history(span,ts)",
 "CREATE INDEX IF NOT EXISTS idx_resource_history_expires ON resource_history(expires)",
 "CREATE TABLE IF NOT EXISTS storage_policy(id INTEGER PRIMARY KEY CHECK(id=1),mode TEXT NOT NULL,days INTEGER NOT NULL,db_limit_mb INTEGER NOT NULL,backup_limit_mb INTEGER NOT NULL)",
 "INSERT OR IGNORE INTO storage_policy VALUES(1,'light',30,256,512)",
 "CREATE TABLE IF NOT EXISTS node_storage_policy(name TEXT PRIMARY KEY,mode TEXT NOT NULL,days INTEGER NOT NULL)",
 "CREATE TABLE IF NOT EXISTS legacy_history_baseline(name TEXT PRIMARY KEY,ts INTEGER NOT NULL,payload TEXT NOT NULL)",
 "CREATE TABLE IF NOT EXISTS legacy_history_traffic(name TEXT NOT NULL,ts INTEGER NOT NULL,rx INTEGER NOT NULL,tx INTEGER NOT NULL,PRIMARY KEY(name,ts))",
 "CREATE TABLE IF NOT EXISTS history_rollup(name TEXT NOT NULL,span INTEGER NOT NULL,ts INTEGER NOT NULL,n INTEGER NOT NULL,cpu_sum REAL NOT NULL,mem_sum REAL NOT NULL,disk_sum REAL NOT NULL,cpu_min REAL NOT NULL,cpu_max REAL NOT NULL,mem_min REAL NOT NULL,mem_max REAL NOT NULL,disk_min REAL NOT NULL,disk_max REAL NOT NULL,PRIMARY KEY(name,span,ts))",
 "CREATE INDEX IF NOT EXISTS idx_history_rollup_span_ts ON history_rollup(span,ts)",
 "CREATE TABLE IF NOT EXISTS traffic_daily(name TEXT NOT NULL, day TEXT NOT NULL, rx INTEGER NOT NULL DEFAULT 0, tx INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(name,day))",
 "CREATE TABLE IF NOT EXISTS traffic_quarter(name TEXT NOT NULL, ts INTEGER NOT NULL, rx INTEGER NOT NULL DEFAULT 0, tx INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(name,ts))",
 "CREATE INDEX IF NOT EXISTS idx_traffic_quarter_ts ON traffic_quarter(ts)",
 "CREATE TABLE IF NOT EXISTS alert_monthly(name TEXT NOT NULL, month TEXT NOT NULL, kind TEXT NOT NULL, count INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(name,month,kind))",
 "CREATE TABLE IF NOT EXISTS node_limits(name TEXT PRIMARY KEY, timezone TEXT NOT NULL DEFAULT 'UTC', quota_gb REAL NOT NULL DEFAULT 0, expires_on TEXT NOT NULL DEFAULT '', reset_day INTEGER NOT NULL DEFAULT 1 CHECK(reset_day BETWEEN 1 AND 31))",
 "CREATE TABLE IF NOT EXISTS agent_tokens(name TEXT PRIMARY KEY,hash TEXT NOT NULL)",
 "CREATE TABLE IF NOT EXISTS node_alert_policy(name TEXT PRIMARY KEY,config TEXT NOT NULL,maintenance_until INTEGER NOT NULL DEFAULT 0)",
 "CREATE TABLE IF NOT EXISTS management_audit(id INTEGER PRIMARY KEY AUTOINCREMENT,at INTEGER NOT NULL,node TEXT NOT NULL,action TEXT NOT NULL)",
 "CREATE TABLE IF NOT EXISTS agent_operation(id TEXT PRIMARY KEY,node TEXT NOT NULL,credential_hash TEXT NOT NULL,instance TEXT NOT NULL,action TEXT NOT NULL,state TEXT NOT NULL,created INTEGER NOT NULL,deadline INTEGER NOT NULL,updated INTEGER NOT NULL)",
 "CREATE INDEX IF NOT EXISTS idx_agent_operation_node ON agent_operation(node,created DESC)",
 "CREATE UNIQUE INDEX IF NOT EXISTS idx_agent_operation_active ON agent_operation(node) WHERE state IN ('queued','dispatched')",
 "CREATE TABLE IF NOT EXISTS agent_upgrade_job(id TEXT PRIMARY KEY,node TEXT NOT NULL,credential_hash TEXT NOT NULL,target TEXT NOT NULL,worker TEXT NOT NULL DEFAULT '',state TEXT NOT NULL,created INTEGER NOT NULL,deadline INTEGER NOT NULL,updated INTEGER NOT NULL)",
 "CREATE UNIQUE INDEX IF NOT EXISTS idx_agent_upgrade_active ON agent_upgrade_job(node) WHERE state IN ('queued','dispatched')",
 "CREATE INDEX IF NOT EXISTS idx_agent_upgrade_history ON agent_upgrade_job(created DESC)",
 // Node removal must be safe even before alertSchema creates its indices.
 "CREATE TABLE IF NOT EXISTS alert_events (id INTEGER PRIMARY KEY AUTOINCREMENT,node TEXT NOT NULL,kind TEXT NOT NULL,start INTEGER NOT NULL,end INTEGER NOT NULL DEFAULT 0)",
 "CREATE INDEX IF NOT EXISTS idx_alert_retention ON alert_events(end)",
 "CREATE TABLE IF NOT EXISTS node_metadata(name TEXT PRIMARY KEY,display_name TEXT NOT NULL DEFAULT '',group_name TEXT NOT NULL DEFAULT '',notes TEXT NOT NULL DEFAULT '')",
 "CREATE TABLE IF NOT EXISTS node_favorites(name TEXT PRIMARY KEY, favorite INTEGER NOT NULL DEFAULT 0 CHECK(favorite IN (0,1)))",
 "CREATE TABLE IF NOT EXISTS node_geo(name TEXT PRIMARY KEY,public_ip TEXT NOT NULL DEFAULT '',auto_location TEXT NOT NULL DEFAULT '',updated_at INTEGER NOT NULL DEFAULT 0)",
 "CREATE TABLE IF NOT EXISTS node_profile(name TEXT PRIMARY KEY,provider TEXT NOT NULL DEFAULT '',country_code TEXT NOT NULL DEFAULT '',price_value REAL NOT NULL DEFAULT 0,price_currency TEXT NOT NULL DEFAULT 'USD',billing_cycle TEXT NOT NULL DEFAULT 'year',period_start TEXT NOT NULL DEFAULT '',port_mbps INTEGER NOT NULL DEFAULT 0,has_ipv4 INTEGER NOT NULL DEFAULT -1,has_ipv6 INTEGER NOT NULL DEFAULT -1)",
 }{if _,err=db.Exec(q);err!=nil{db.Close();return nil,fmt.Errorf("schema: %w",err)}}
 if err=telegramSchema(db);err!=nil{db.Close();return nil,err}
 // Migration for existing installations: preserve all stored metadata and
 // add a user-controlled geographic location without guessing from public IP.
 rows,err:=db.Query("PRAGMA table_info(node_metadata)")
 if err!=nil{db.Close();return nil,err}
 hasLocation:=false;hasSortOrder:=false
 for rows.Next(){var cid,notnull,pk int;var name,typ string;var defaultValue sql.NullString
  if err=rows.Scan(&cid,&name,&typ,&notnull,&defaultValue,&pk);err!=nil{rows.Close();db.Close();return nil,err}
  if name=="location"{hasLocation=true};if name=="sort_order"{hasSortOrder=true}
 }
 if err=rows.Err();err!=nil{rows.Close();db.Close();return nil,err}
 rows.Close()
 if !hasLocation{if _,err=db.Exec("ALTER TABLE node_metadata ADD COLUMN location TEXT NOT NULL DEFAULT ''");err!=nil{db.Close();return nil,fmt.Errorf("location migration: %w",err)}}
 if !hasSortOrder{if _,err=db.Exec("ALTER TABLE node_metadata ADD COLUMN sort_order INTEGER NOT NULL DEFAULT 0");err!=nil{db.Close();return nil,fmt.Errorf("sort migration: %w",err)}}
 // Older IP-location tables may not have a country code for the flag.
 geoRows,eGeo:=db.Query("PRAGMA table_info(node_geo)")
 if eGeo!=nil{db.Close();return nil,eGeo}
 hasCountry,hasGeoSource:=false,false
 for geoRows.Next(){var cid,notnull,pk int;var name,typ string;var def sql.NullString;if eGeo=geoRows.Scan(&cid,&name,&typ,&notnull,&def,&pk);eGeo!=nil{geoRows.Close();db.Close();return nil,eGeo};if name=="country_code"{hasCountry=true};if name=="source"{hasGeoSource=true}}
 if eGeo=geoRows.Err();eGeo!=nil{geoRows.Close();db.Close();return nil,eGeo};geoRows.Close()
 if !hasCountry{if _,eGeo=db.Exec("ALTER TABLE node_geo ADD COLUMN country_code TEXT NOT NULL DEFAULT ''");eGeo!=nil{db.Close();return nil,fmt.Errorf("geo migration: %w",eGeo)}}

 if !hasGeoSource{if _,eGeo=db.Exec("ALTER TABLE node_geo ADD COLUMN source TEXT NOT NULL DEFAULT ''");eGeo!=nil{db.Close();return nil,fmt.Errorf("geo source migration: %w",eGeo)}}
 
 // Additive migration: preserve existing quota, expiry and all traffic.
 limitRows,eLimit:=db.Query("PRAGMA table_info(node_limits)")
 if eLimit!=nil{db.Close();return nil,eLimit}
 hasResetDay:=false
 for limitRows.Next(){var cid,notnull,pk int;var name,typ string;var def sql.NullString;if eLimit=limitRows.Scan(&cid,&name,&typ,&notnull,&def,&pk);eLimit!=nil{limitRows.Close();db.Close();return nil,eLimit};if name=="reset_day"{hasResetDay=true}}
 if eLimit=limitRows.Err();eLimit!=nil{limitRows.Close();db.Close();return nil,eLimit};limitRows.Close()
 if !hasResetDay{if _,eLimit=db.Exec("ALTER TABLE node_limits ADD COLUMN reset_day INTEGER NOT NULL DEFAULT 1 CHECK(reset_day BETWEEN 1 AND 31)");eLimit!=nil{db.Close();return nil,fmt.Errorf("traffic cycle migration: %w",eLimit)}}
 // Phase-two candidate databases may already have the boot table.
 var bootIDColumn int
 if err=db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('boot_cycles') WHERE name='boot_id'").Scan(&bootIDColumn);err!=nil{db.Close();return nil,err}
 if bootIDColumn==0{if _,err=db.Exec("ALTER TABLE boot_cycles ADD COLUMN boot_id TEXT NOT NULL DEFAULT ''");err!=nil{db.Close();return nil,fmt.Errorf("boot ID migration: %w",err)}}
 for _,column:=range []string{"server_overlap_count","server_overlap_seconds","report_interval_seconds"}{
  var exists int
  if err=db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('boot_cycles') WHERE name=?",column).Scan(&exists);err!=nil{db.Close();return nil,err}
  if exists==0{if _,err=db.Exec("ALTER TABLE boot_cycles ADD COLUMN "+column+" INTEGER NOT NULL DEFAULT 0");err!=nil{db.Close();return nil,fmt.Errorf("server overlap migration: %w",err)}}
 }
 return db,nil
}
type tokenReader interface{QueryRowContext(context.Context,string,...any)*sql.Row}
func validNodeToken(ctx context.Context,db tokenReader,name,token,legacy string)bool{
 var h string
 err:=db.QueryRowContext(ctx,"SELECT hash FROM agent_tokens WHERE name=?",name).Scan(&h)
 if err==sql.ErrNoRows{return subtle.ConstantTimeCompare([]byte(token),[]byte(legacy))==1}
 if err!=nil{return false}
 hash:=sha256.Sum256([]byte(token));return subtle.ConstantTimeCompare([]byte(hex.EncodeToString(hash[:])),[]byte(h))==1
}
func recordSample(db *sql.DB,s Sample)error{
 b,err:=json.Marshal(s);if err!=nil{return err}
 _,err=db.Exec("INSERT OR REPLACE INTO samples(name,ts,cpu,memory,disk,payload) VALUES(?,?,?,?,?,?)",s.Name,s.Timestamp.Unix(),s.CPU,s.Memory,s.Disk,string(b));return err
}
func queryHistory(ctx context.Context,db *sql.DB,name string,hours int)([]Point,error){
 step:=int64(hours*3600/240);if step<5{step=5}
 // Weighted averages and exact extrema survive tier transitions. Each source
 // observation exists in only one tier (transactional move).
 cutoff:=time.Now().Add(-time.Duration(hours)*time.Hour).Unix()
 rows,e:=db.QueryContext(ctx,`WITH observations AS (
 SELECT ts,1 AS n,cpu AS cs,memory AS ms,disk AS ds,cpu AS cmin,cpu AS cmax,memory AS mmin,memory AS mmax,disk AS dmin,disk AS dmax FROM samples WHERE name=? AND ts>=?
 UNION ALL SELECT ts,n,cpu_sum,mem_sum,disk_sum,cpu_min,cpu_max,mem_min,mem_max,disk_min,disk_max FROM history_rollup WHERE name=? AND ts+span>?
 UNION ALL SELECT ts,n,cpu_sum,mem_sum,disk_sum,cpu_min,cpu_max,mem_min,mem_max,disk_min,disk_max FROM resource_history WHERE name=? AND ts+span>?
 ) SELECT ts/?*?,SUM(cs)/SUM(n),SUM(ms)/SUM(n),SUM(ds)/SUM(n),MIN(cmin),MAX(cmax),MIN(mmin),MAX(mmax),MIN(dmin),MAX(dmax),SUM(n) FROM observations GROUP BY ts/? ORDER BY ts/? LIMIT 300`,name,cutoff,name,cutoff,name,cutoff,step,step,step,step)
 if e!=nil{return nil,e};defer rows.Close()
 out:=[]Point{};for rows.Next(){var p Point;if e=rows.Scan(&p.Time,&p.CPU,&p.Memory,&p.Disk,&p.CPUMin,&p.CPUMax,&p.MemoryMin,&p.MemoryMax,&p.DiskMin,&p.DiskMax,&p.Count);e!=nil{return nil,e};out=append(out,p)}
 return out,rows.Err()
}
func restoreNodes(s *Store)error{
 rows,err:=s.db.Query("SELECT name,payload FROM node_latest WHERE name NOT IN (SELECT name FROM agent_tokens WHERE hash='REVOKED') UNION ALL SELECT name,payload FROM samples WHERE (name,ts) IN (SELECT name,MAX(ts) FROM samples GROUP BY name) AND NOT EXISTS(SELECT 1 FROM node_latest l WHERE l.name=samples.name AND l.ts>=samples.ts) AND name NOT IN (SELECT name FROM agent_tokens WHERE hash='REVOKED')");if err!=nil{return err};defer rows.Close()
 for rows.Next(){var name,raw string;if err=rows.Scan(&name,&raw);err!=nil{return err};var p Sample;if json.Unmarshal([]byte(raw),&p)==nil{p.Name=name;if old,ok:=s.Nodes[name];!ok||!old.LastSeen.After(p.Timestamp){s.Nodes[name]=Node{Sample:p,LastSeen:p.Timestamp}}}}
 if err:=rows.Err();err!=nil{return err};rows.Close()
 tokens,err:=s.db.Query("SELECT name,hash FROM agent_tokens");if err!=nil{return err};defer tokens.Close()
 for tokens.Next(){var name,hash string;if err:=tokens.Scan(&name,&hash);err!=nil{return err}
  if hash=="REVOKED"{delete(s.Nodes,name)}else if _,ok:=s.Nodes[name];!ok{s.Nodes[name]=Node{Sample:Sample{Name:name}}}
 }
 return tokens.Err()
}

type TrafficBucket struct {Time int64 `json:"time"`;RX uint64 `json:"rx"`;TX uint64 `json:"tx"`}
type TrafficSummary struct {RX uint64 `json:"rx"`;TX uint64 `json:"tx"`;Buckets []TrafficBucket `json:"buckets"`}
func validNodeName(n string)bool{if len(n)<1||len(n)>64{return false};for _,r:=range n{if !((r>='a'&&r<='z')||(r>='A'&&r<='Z')||(r>='0'&&r<='9')||r=='-'||r=='_'){return false}};return true}
func queryTraffic(ctx context.Context,db *sql.DB,name string,hours int)(TrafficSummary,error){
 // Project only network fields and aggregate in SQLite. Preserve the existing
 // historical window (first sample is a baseline) and do not rewrite stored
 // quota totals. Use the same delta policy as live ingestion.
 out:=TrafficSummary{Buckets:[]TrafficBucket{}}
 // Keep the legacy raw-only chart path even if other quarter buckets exist.
 // A single SQLite snapshot prevents double-counting during tier migration.
 cutoff:=time.Now().Add(-time.Duration(hours)*time.Hour).Unix()
 const merged=`WITH raw AS (
 SELECT ts, CASE WHEN json_valid(payload) THEN payload ELSE NULL END AS p FROM samples WHERE name=? AND ts>=?
 UNION ALL SELECT ts, CASE WHEN json_valid(payload) THEN payload ELSE NULL END FROM legacy_history_baseline WHERE name=? AND ts>=? AND ts<(SELECT COALESCE(MIN(ts),9223372036854775807) FROM samples WHERE name=?)
 ), valid AS (
 SELECT ts,COALESCE(json_extract(p,'$.uptime'),0) AS uptime,COALESCE(json_extract(p,'$.rx_bytes'),0) AS rx,COALESCE(json_extract(p,'$.tx_bytes'),0) AS tx,COALESCE(json_extract(p,'$.wan_interface'),'') AS wan,COALESCE(json_extract(p,'$.wan6_interface'),'') AS wan6,json_extract(p,'$.wan_uptime') AS wu FROM raw WHERE json_type(p)='object'
 ), delta AS (
 SELECT ts,ts-lag(ts) OVER w AS dt,uptime-lag(uptime) OVER w AS du,rx-lag(rx) OVER w AS dr,tx-lag(tx) OVER w AS dw,wan,lag(wan) OVER w AS oldwan,wan6,lag(wan6) OVER w AS oldwan6,wu,lag(wu) OVER w AS oldwu FROM valid WINDOW w AS (ORDER BY ts)
 ), fallback AS (
 SELECT ts/900*900 AS ts,SUM(CASE WHEN dt BETWEEN 1 AND 600 AND du>=0 AND dr>=0 AND dw>=0 AND dr<=dt*3200000000 AND dw<=dt*3200000000 AND wan=oldwan AND wan6=oldwan6 AND wan<>'unavailable' AND (wu IS NULL OR oldwu IS NULL OR wu>=oldwu) THEN dr ELSE 0 END) AS rx,SUM(CASE WHEN dt BETWEEN 1 AND 600 AND du>=0 AND dr>=0 AND dw>=0 AND dr<=dt*3200000000 AND dw<=dt*3200000000 AND wan=oldwan AND wan6=oldwan6 AND wan<>'unavailable' AND (wu IS NULL OR oldwu IS NULL OR wu>=oldwu) THEN dw ELSE 0 END) AS tx FROM delta WHERE dt IS NOT NULL GROUP BY ts/900
 UNION ALL SELECT ts,rx,tx FROM legacy_history_traffic WHERE name=? AND ts>=?
 ), ledger AS (SELECT ts,rx,tx FROM traffic_quarter WHERE name=? AND ts>=?),
 combined AS (SELECT ts,rx,tx FROM ledger UNION ALL SELECT f.ts,f.rx,f.tx FROM fallback f WHERE NOT EXISTS(SELECT 1 FROM ledger l WHERE l.ts=f.ts))
 SELECT ts/3600*3600,SUM(rx),SUM(tx) FROM combined GROUP BY ts/3600 ORDER BY ts/3600`
 rows,err:=db.QueryContext(ctx,merged,name,cutoff,name,cutoff,name,name,cutoff/900*900,name,cutoff/900*900);if err!=nil{return out,err};defer rows.Close()
 for rows.Next(){var b TrafficBucket;if err=rows.Scan(&b.Time,&b.RX,&b.TX);err!=nil{return out,err};out.RX+=b.RX;out.TX+=b.TX;out.Buckets=append(out.Buckets,b)}
 return out,rows.Err()
}

func sameOrigin(r *http.Request)bool{origin:=r.Header.Get("Origin");return origin==""||origin=="https://"+r.Host||origin=="http://"+r.Host}
// Queued operations can be cancelled; an already dispatched task may still
// be executing on a node. Mark it unknown rather than claim cancellation.
func cancelNodeOperations(ctx context.Context,tx *sql.Tx,name string,now time.Time)error{
 for _,q:=range []string{"UPDATE agent_operation SET state=CASE WHEN state='queued' THEN 'cancelled' ELSE 'unknown' END,updated=? WHERE node=? AND state IN ('queued','dispatched')","UPDATE agent_upgrade_job SET state=CASE WHEN state='queued' THEN 'cancelled' ELSE 'unknown' END,updated=? WHERE node=? AND state IN ('queued','dispatched')"}{
  if _,e:=tx.ExecContext(ctx,q,now.Unix(),name);e!=nil{return e}
 };return nil
}
func revokeNode(ctx context.Context,db *sql.DB,name string)error{
 // Retain the existing sample history for a revoked identity, but remove
 // all its alert records in the same transaction as its authentication tombstone.
 tx,err:=db.BeginTx(ctx,nil);if err!=nil{return err};defer tx.Rollback()
 if _,err=tx.ExecContext(ctx,"INSERT INTO agent_tokens(name,hash) VALUES(?,?) ON CONFLICT(name) DO UPDATE SET hash=excluded.hash",name,"REVOKED");err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM telegram_ip_state WHERE node=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE telegram_deliveries SET state='cancelled',finished=? WHERE node=? AND state='pending'",time.Now().Unix(),name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM alert_events WHERE node=?",name);err!=nil{return err}
 now:=time.Now()
 if err=cancelNodeOperations(ctx,tx,name,now);err!=nil{return err}
 if err=closeBootCycleTx(ctx,tx,name,"identity_revoked");err!=nil{return err}
 if err=appendManagementAuditTx(ctx,tx,name,"node_revoked",now);err!=nil{return err}
 return tx.Commit()
}
func removeNode(ctx context.Context,db *sql.DB,name string)error{
 tx,err:=db.BeginTx(ctx,nil);if err!=nil{return err};defer tx.Rollback()
 if _,err=tx.ExecContext(ctx,"DELETE FROM samples WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM node_latest WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM node_storage_policy WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM resource_history WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM heartbeat_minutes WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM boot_gaps WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM boot_cycles WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM agent_stability_events WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM traffic_baseline WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM legacy_history_traffic WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM legacy_history_baseline WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM history_rollup WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM node_metadata WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM node_favorites WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM node_geo WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM node_profile WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM traffic_daily WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM alert_monthly WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM traffic_quarter WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM node_limits WHERE name=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM node_alert_policy WHERE name=?",name);err!=nil{return err}
 // A deleted node must never leave active or recovered alarms behind.
 if _,err=tx.ExecContext(ctx,"DELETE FROM telegram_ip_state WHERE node=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE telegram_deliveries SET state='cancelled',finished=? WHERE node=? AND state='pending'",time.Now().Unix(),name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM alert_events WHERE node=?",name);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"INSERT INTO agent_tokens(name,hash) VALUES(?,?) ON CONFLICT(name) DO UPDATE SET hash=excluded.hash",name,"REVOKED");err!=nil{return err}
 now:=time.Now()
 if err=cancelNodeOperations(ctx,tx,name,now);err!=nil{return err}
 if err=appendManagementAuditTx(ctx,tx,name,"node_deleted",now);err!=nil{return err}
 return tx.Commit()
}
func renameNode(ctx context.Context,db *sql.DB,old,new string)error{
 // The old identity is revoked. A renamed node needs a new credential and agent configuration.
 tx,err:=db.BeginTx(ctx,nil);if err!=nil{return err};defer tx.Rollback()
 var exists int
 if err=tx.QueryRowContext(ctx,"SELECT COUNT(*) FROM agent_tokens WHERE name=?",new).Scan(&exists);err!=nil{return err};if exists>0{return fmt.Errorf("target already registered")}
 if _,err=tx.ExecContext(ctx,"UPDATE samples SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE node_latest SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE node_storage_policy SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE resource_history SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE heartbeat_minutes SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM telegram_ip_state WHERE node=?",old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE telegram_deliveries SET state='cancelled',finished=? WHERE node=? AND state='pending'",time.Now().Unix(),old);err!=nil{return err}
 if err=closeBootCycleTx(ctx,tx,old,"identity_renamed");err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE boot_gaps SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE boot_cycles SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE agent_stability_events SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE traffic_baseline SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE legacy_history_traffic SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE legacy_history_baseline SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE history_rollup SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE node_metadata SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE node_favorites SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE node_geo SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE node_profile SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE traffic_daily SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE alert_monthly SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE traffic_quarter SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE node_limits SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"UPDATE node_alert_policy SET name=? WHERE name=?",new,old);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"INSERT INTO agent_tokens(name,hash) VALUES(?,?) ON CONFLICT(name) DO UPDATE SET hash=excluded.hash",old,"REVOKED");err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"INSERT INTO agent_tokens(name,hash) VALUES(?,?)",new,"REVOKED");err!=nil{return err}
 now:=time.Now();if err=cancelNodeOperations(ctx,tx,old,now);err!=nil{return err}
 if err=appendManagementAuditTx(ctx,tx,old,"node_identity_renamed",now);err!=nil{return err}
 return tx.Commit()
}

// Traffic is retained in quarter-hour UTC buckets so per-node timezone changes
// do not modify historical data. A bucket is attributed to its ending sample.
type NodeLimits struct {
 Name string `json:"name"`
 Timezone string `json:"timezone"`
 QuotaGB float64 `json:"quota_gb"`
 ExpiresOn string `json:"expires_on"`
 ResetDay int `json:"reset_day,omitempty"` // zero means legacy client omitted the setting
}
func validNodeLimits(v NodeLimits)bool{
 if v.ResetDay<0||v.ResetDay>31||!validNodeName(v.Name)||v.QuotaGB<0||v.QuotaGB>1000000||v.QuotaGB!=v.QuotaGB{return false}
 if len(v.Timezone)<1||len(v.Timezone)>64||strings.Contains(v.Timezone,"..")||strings.HasPrefix(v.Timezone,"/"){return false}
 for _,c:=range v.Timezone{if !((c>='a'&&c<='z')||(c>='A'&&c<='Z')||(c>='0'&&c<='9')||c=='/'||c=='_'||c=='+'||c=='-'){return false}}
 if _,e:=time.LoadLocation(v.Timezone);e!=nil{return false}
 if v.ExpiresOn!=""{d,e:=time.Parse("2006-01-02",v.ExpiresOn);if e!=nil||d.Format("2006-01-02")!=v.ExpiresOn{return false}}
 return true
}
func setNodeLimits(ctx context.Context,db *sql.DB,v NodeLimits)error{
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 _,e=tx.ExecContext(ctx,"INSERT INTO node_limits(name,timezone,quota_gb,expires_on,reset_day) VALUES(?,?,?,?,CASE WHEN ?=0 THEN 1 ELSE ? END) ON CONFLICT(name) DO UPDATE SET timezone=excluded.timezone,quota_gb=excluded.quota_gb,expires_on=excluded.expires_on,reset_day=CASE WHEN ?=0 THEN node_limits.reset_day ELSE excluded.reset_day END",v.Name,v.Timezone,v.QuotaGB,v.ExpiresOn,v.ResetDay,v.ResetDay,v.ResetDay)
 if e!=nil{return e}
 if e=appendManagementAuditTx(ctx,tx,v.Name,"node_limits_saved",time.Now());e!=nil{return e}
 return tx.Commit()
}
func readNodeLimits(ctx context.Context,db *sql.DB)(map[string]NodeLimits,error){
 rows,e:=db.QueryContext(ctx,"SELECT name,timezone,quota_gb,expires_on,reset_day FROM node_limits WHERE name NOT IN (SELECT name FROM agent_tokens WHERE hash='REVOKED')");if e!=nil{return nil,e};defer rows.Close()
 out:=map[string]NodeLimits{}
 for rows.Next(){var v NodeLimits;if e=rows.Scan(&v.Name,&v.Timezone,&v.QuotaGB,&v.ExpiresOn,&v.ResetDay);e!=nil{return nil,e};out[v.Name]=v}
 return out,rows.Err()
}
type PeriodTraffic struct{
 TodayRX uint64 `json:"today_rx"`
 TodayTX uint64 `json:"today_tx"`
 MonthRX uint64 `json:"month_rx"`
 MonthTX uint64 `json:"month_tx"`
 Timezone string `json:"timezone"`
 QuotaGB float64 `json:"quota_gb"`
 ExpiresOn string `json:"expires_on"`
 HasSamples bool `json:"has_samples"`
 ObservedBuckets int `json:"observed_buckets"`
 ResetDay int `json:"reset_day"`
 CycleRX uint64 `json:"cycle_rx"`
 CycleTX uint64 `json:"cycle_tx"`
 CycleHasSamples bool `json:"cycle_has_samples"`
 CycleObservedBuckets int `json:"cycle_observed_buckets"`
 CycleStart int64 `json:"cycle_start"`
 CycleEnd int64 `json:"cycle_end"`
}
// One common delta policy for live counters and future aggregation.
func trafficDelta(old,current Sample,dt int64)(rx,tx uint64,ok bool){
 if dt<=0||dt>600||current.WANInterface=="unavailable"||old.WANInterface=="unavailable"||current.Uptime<old.Uptime||current.WANInterface!=old.WANInterface||current.WAN6Interface!=old.WAN6Interface{return 0,0,false}
 if old.WANUptime!=nil&&current.WANUptime!=nil&&*current.WANUptime<*old.WANUptime{return 0,0,false}
 if current.RxBytes<old.RxBytes||current.TxBytes<old.TxBytes{return 0,0,false}
 rx,tx=current.RxBytes-old.RxBytes,current.TxBytes-old.TxBytes
 if rx>uint64(dt)*3200000000||tx>uint64(dt)*3200000000{return 0,0,false}
 return rx,tx,true
}
func recordTrafficIncrement(db *sql.DB,current Sample)error{
 ctx:=context.Background()
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if e=recordTrafficIncrementTx(ctx,tx,current);e!=nil{return e}
 return tx.Commit()
}
func recordTrafficIncrementTx(ctx context.Context,txdb *sql.Tx,current Sample)error{
 var raw string;var ts int64
 e:=txdb.QueryRowContext(ctx,"SELECT ts,payload FROM (SELECT ts,payload,2 AS preferred FROM traffic_baseline WHERE name=? UNION ALL SELECT ts,payload,1 AS preferred FROM node_latest WHERE name=? UNION ALL SELECT ts,payload,0 AS preferred FROM (SELECT ts,payload FROM samples WHERE name=? ORDER BY ts DESC LIMIT 1)) ORDER BY ts DESC,preferred DESC LIMIT 1",current.Name,current.Name,current.Name).Scan(&ts,&raw)
 if e==sql.ErrNoRows{return nil};if e!=nil{return e}
 var old Sample;if json.Unmarshal([]byte(raw),&old)!=nil{return nil}
 rx,tx,ok:=trafficDelta(old,current,current.Timestamp.Unix()-ts);if !ok{return nil}
 bucket:=current.Timestamp.Unix()/900*900
 if _,e=txdb.ExecContext(ctx,"INSERT INTO traffic_quarter(name,ts,rx,tx) VALUES(?,?,?,?) ON CONFLICT(name,ts) DO UPDATE SET rx=rx+excluded.rx,tx=tx+excluded.tx",current.Name,bucket,rx,tx);e!=nil{return e}
 day:=current.Timestamp.UTC().Format("2006-01-02")
 if _,e=txdb.ExecContext(ctx,"INSERT INTO traffic_daily(name,day,rx,tx) VALUES(?,?,?,?) ON CONFLICT(name,day) DO UPDATE SET rx=rx+excluded.rx,tx=tx+excluded.tx",current.Name,day,rx,tx);e!=nil{return e}
 return nil
}
// Token validation, baseline lookup, traffic totals and sample are committed
// together. A duplicate or older server-second never replaces the baseline.
func ingestSample(ctx context.Context,db *sql.DB,s Sample,token,legacy string)(accepted,stored bool,err error){return ingestWithPolicy(ctx,db,s,token,legacy,true,true)}
func ingestWithPolicy(ctx context.Context,db *sql.DB,s Sample,token,legacy string,legacyRaw,saveLatest bool)(accepted,stored bool,err error){
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return false,false,e};defer tx.Rollback()
 if !validNodeToken(ctx,tx,s.Name,token,legacy){return false,false,nil}
 var latest sql.NullInt64
 e=tx.QueryRowContext(ctx,"SELECT MAX(ts) FROM (SELECT ts FROM traffic_baseline WHERE name=? UNION ALL SELECT ts FROM node_latest WHERE name=? UNION ALL SELECT ts FROM (SELECT ts FROM samples WHERE name=? ORDER BY ts DESC LIMIT 1))",s.Name,s.Name,s.Name).Scan(&latest)
 if e!=nil&&e!=sql.ErrNoRows{return true,false,e}
 if e==nil&&latest.Valid&&s.Timestamp.Unix()<=latest.Int64{return true,false,nil}
 if e=recordTrafficIncrementTx(ctx,tx,s);e!=nil{return true,false,e}
 if e=observeTelegramWANTx(ctx,tx,s);e!=nil{return true,false,e}
 if e=observeBootCycleTx(ctx,tx,s);e!=nil{return true,false,e}
 if e=resetTelegramIPSourceTx(ctx,tx,s);e!=nil{return true,false,e}
 if e=observeTelegramIPsTx(ctx,tx,s);e!=nil{return true,false,e}
 // History carries only the counters needed for legacy traffic queries.
 // Full system metadata is held once per node, not repeated in each row.
 compact,e:=json.Marshal(struct{Uptime uint64 `json:"uptime"`;RX uint64 `json:"rx_bytes"`;TX uint64 `json:"tx_bytes"`;WAN string `json:"wan_interface,omitempty"`;WAN6 string `json:"wan6_interface,omitempty"`;WANUptime *uint64 `json:"wan_uptime,omitempty"`;WANIPSource string `json:"wan_ip_source,omitempty"`}{s.Uptime,s.RxBytes,s.TxBytes,s.WANInterface,s.WAN6Interface,s.WANUptime,s.WANIPSource});if e!=nil{return true,false,e}
 if legacyRaw{if _,e=tx.ExecContext(ctx,"INSERT INTO samples(name,ts,cpu,memory,disk,payload) VALUES(?,?,?,?,?,?)",s.Name,s.Timestamp.Unix(),s.CPU,s.Memory,s.Disk,string(compact));e!=nil{return true,false,e}}
 if _,e=tx.ExecContext(ctx,"INSERT INTO traffic_baseline(name,ts,payload) VALUES(?,?,?) ON CONFLICT(name) DO UPDATE SET ts=excluded.ts,payload=excluded.payload",s.Name,s.Timestamp.Unix(),string(compact));e!=nil{return true,false,e}
 // Uptime coverage is essential, even in minimal mode. One row per observed minute.
 if _,e=tx.ExecContext(ctx,"INSERT OR IGNORE INTO heartbeat_minutes(name,ts) VALUES(?,?)",s.Name,s.Timestamp.Unix()/60*60);e!=nil{return true,false,e}
 if saveLatest{
  b,e:=json.Marshal(s);if e!=nil{return true,false,e}
  if _,e=tx.ExecContext(ctx,"INSERT INTO node_latest(name,ts,payload) VALUES(?,?,?) ON CONFLICT(name) DO UPDATE SET ts=excluded.ts,payload=excluded.payload",s.Name,s.Timestamp.Unix(),string(b));e!=nil{return true,false,e}
 }
 if s.PublicIP!=""&&s.AutoLocation!=""&&validPublicIP(s.PublicIP){
  if _,e=tx.ExecContext(ctx,"INSERT INTO node_geo(name,public_ip,auto_location,country_code,updated_at,source) VALUES(?,?,?,?,?,?) ON CONFLICT(name) DO UPDATE SET public_ip=excluded.public_ip,auto_location=excluded.auto_location,country_code=excluded.country_code,updated_at=excluded.updated_at,source=excluded.source WHERE public_ip<>excluded.public_ip OR auto_location<>excluded.auto_location OR country_code<>excluded.country_code OR source<>excluded.source",s.Name,s.PublicIP,s.AutoLocation,s.CountryCode,s.Timestamp.Unix(),wanGeoSource(s));e!=nil{return true,false,e}
 }
 if e=tx.Commit();e!=nil{return true,false,e}
 return true,true,nil
}
func periodTraffic(ctx context.Context,db *sql.DB)(map[string]PeriodTraffic,error){return periodTrafficAt(ctx,db,time.Now())}

// Independently clamp each month's reset day to month end, avoiding February drift.
func trafficCycleBounds(now time.Time,loc *time.Location,day int)(time.Time,time.Time){
 if day<1||day>31{day=1};local:=now.In(loc)
 boundary:=func(offset int)time.Time{first:=time.Date(local.Year(),local.Month()+time.Month(offset),1,0,0,0,0,loc);last:=time.Date(first.Year(),first.Month()+1,0,0,0,0,0,loc).Day();d:=day;if d>last{d=last};return time.Date(first.Year(),first.Month(),d,0,0,0,0,loc)}
 start:=boundary(0);if local.Before(start){return boundary(-1),start};return start,boundary(1)
}
func periodTrafficAt(ctx context.Context,db *sql.DB,now time.Time)(map[string]PeriodTraffic,error){
 cfg,e:=readNodeLimits(ctx,db);if e!=nil{return nil,e}
 rows,e:=db.QueryContext(ctx,"SELECT name FROM (SELECT name FROM traffic_quarter UNION SELECT name FROM traffic_daily) WHERE name NOT IN (SELECT name FROM agent_tokens WHERE hash='REVOKED')");if e!=nil{return nil,e}
 names:=map[string]bool{};for name:=range cfg{names[name]=true}
 for rows.Next(){var name string;if e=rows.Scan(&name);e!=nil{rows.Close();return nil,e};names[name]=true}
 if e=rows.Err();e!=nil{rows.Close();return nil,e};rows.Close()
 out:=map[string]PeriodTraffic{}
 for name:=range names{
  v:=cfg[name];if v.Timezone==""{v.Timezone="UTC"}
  loc,e:=time.LoadLocation(v.Timezone);if e!=nil{loc=time.UTC;v.Timezone="UTC"}
  local:=now.In(loc)
  startToday:=time.Date(local.Year(),local.Month(),local.Day(),0,0,0,0,loc).Unix()
  startMonth:=time.Date(local.Year(),local.Month(),1,0,0,0,0,loc).Unix()
  nextMonth:=time.Date(local.Year(),local.Month()+1,1,0,0,0,0,loc).Unix()
  reset:=v.ResetDay;if reset<1||reset>31{reset=1};begin,end:=trafficCycleBounds(now,loc,reset)
  p:=PeriodTraffic{Timezone:v.Timezone,QuotaGB:v.QuotaGB,ExpiresOn:v.ExpiresOn,ResetDay:reset,CycleStart:begin.Unix(),CycleEnd:end.Unix()}
  e=db.QueryRowContext(ctx,"SELECT COALESCE(SUM(rx),0),COALESCE(SUM(tx),0),COUNT(*),COALESCE(SUM(CASE WHEN ts>=? THEN rx ELSE 0 END),0),COALESCE(SUM(CASE WHEN ts>=? THEN tx ELSE 0 END),0) FROM traffic_quarter WHERE name=? AND ts>=? AND ts<?",startToday,startToday,name,startMonth,nextMonth).Scan(&p.MonthRX,&p.MonthTX,&p.ObservedBuckets,&p.TodayRX,&p.TodayTX)
  if e!=nil{return nil,e};p.HasSamples=p.ObservedBuckets>0
  // Existing calendar fields remain unchanged; cycles fit within quarter retention.
  if reset==1{p.CycleRX=p.MonthRX;p.CycleTX=p.MonthTX;p.CycleObservedBuckets=p.ObservedBuckets}else{
   e=db.QueryRowContext(ctx,"SELECT COALESCE(SUM(rx),0),COALESCE(SUM(tx),0),COUNT(*) FROM traffic_quarter WHERE name=? AND ts>=? AND ts<?",name,p.CycleStart,p.CycleEnd).Scan(&p.CycleRX,&p.CycleTX,&p.CycleObservedBuckets)
   if e!=nil{return nil,e}
  }
  p.CycleHasSamples=p.CycleObservedBuckets>0
  out[name]=p
 }
 return out,nil
}

// Share recent summaries between dashboard clients and the alert loop.
// Returned maps are read-only; replace instead of mutating cached maps.
type periodSummaryCache struct{
 mu sync.Mutex
 until time.Time
 data map[string]PeriodTraffic
}
func(c *periodSummaryCache)get(ctx context.Context,db *sql.DB)(map[string]PeriodTraffic,error){
 c.mu.Lock();defer c.mu.Unlock()
 if err:=ctx.Err();err!=nil{return nil,err}
 if time.Now().Before(c.until)&&c.data!=nil{return c.data,nil}
 data,err:=periodTraffic(ctx,db);if err!=nil{return nil,err}
 c.data=data;c.until=time.Now().Add(8*time.Second);return data,nil
}
func(c *periodSummaryCache)invalidate(){c.mu.Lock();c.until=time.Time{};c.mu.Unlock()}
