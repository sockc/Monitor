package main
import("context";"database/sql";"path/filepath";"testing";"time")
func TestTrafficCycleBounds(t *testing.T){
 loc,e:=time.LoadLocation("Asia/Shanghai");if e!=nil{t.Fatal(e)}
 for _,c:=range []struct{now string;day int;start,end string}{
 {"2026-12-10",15,"2026-11-15","2026-12-15"},{"2026-12-15",15,"2026-12-15","2027-01-15"},
 {"2027-02-27",31,"2027-01-31","2027-02-28"},{"2027-02-28",31,"2027-02-28","2027-03-31"},
 {"2028-02-29",31,"2028-02-29","2028-03-31"},{"2026-12-10",1,"2026-12-01","2027-01-01"},
 }{now,e:=time.ParseInLocation("2006-01-02",c.now,loc);if e!=nil{t.Fatal(e)};a,b:=trafficCycleBounds(now,loc,c.day);if a.Format("2006-01-02")!=c.start||b.Format("2006-01-02")!=c.end||a.After(now)||!b.After(now){t.Fatal(c,a,b)}}
 ny,e:=time.LoadLocation("America/New_York");if e!=nil{t.Fatal(e)};a,b:=trafficCycleBounds(time.Date(2026,3,9,12,0,0,0,ny),ny,1);if b.Sub(a)!=31*24*time.Hour-time.Hour{t.Fatal("DST",a,b)}
}
func TestTrafficCycleMigrationAndAccounting(t *testing.T){
 ctx:=context.Background();path:=filepath.Join(t.TempDir(),"legacy.db")
 old,e:=sql.Open("sqlite",path);if e!=nil{t.Fatal(e)}
 if _,e=old.Exec("CREATE TABLE node_limits(name TEXT PRIMARY KEY,timezone TEXT NOT NULL,quota_gb REAL NOT NULL,expires_on TEXT NOT NULL);INSERT INTO node_limits VALUES('node','Asia/Shanghai',10,'2027-01-10')");e!=nil{t.Fatal(e)};old.Close()
 db,e:=openDB(path);if e!=nil{t.Fatal(e)};defer db.Close()
 cfg,e:=readNodeLimits(ctx,db);if e!=nil||cfg["node"].ResetDay!=1||cfg["node"].QuotaGB!=10{t.Fatal(cfg,e)}
 v:=cfg["node"];v.ResetDay=15;if e=setNodeLimits(ctx,db,v);e!=nil{t.Fatal(e)}
 v.ResetDay=0;if e=setNodeLimits(ctx,db,v);e!=nil{t.Fatal(e)}
 cfg,e=readNodeLimits(ctx,db);if e!=nil||cfg["node"].ResetDay!=15{t.Fatal(cfg,e)}
 loc,_:=time.LoadLocation(v.Timezone)
 insert:=func(date string,rx int64){d,e:=time.ParseInLocation("2006-01-02 15:04",date,loc);if e!=nil{t.Fatal(e)};if _,e=db.Exec("INSERT INTO traffic_quarter(name,ts,rx,tx) VALUES('node',?,?,0)",d.Unix(),rx);e!=nil{t.Fatal(e)}}
 insert("2026-11-14 23:45",9000000000);insert("2026-11-15 00:00",4000000000);insert("2026-12-01 00:00",3000000000);insert("2026-12-10 00:00",2000000000);insert("2026-12-15 00:00",1000000000)
 now:=time.Date(2026,12,10,12,0,0,0,loc)
 periods,e:=periodTrafficAt(ctx,db,now);if e!=nil{t.Fatal(e)};p:=periods["node"]
 if p.MonthRX!=6000000000||p.CycleRX!=9000000000||p.CycleObservedBuckets!=3||!p.CycleHasSamples||quotaKind(p)!="quota_90"{t.Fatal(p,quotaKind(p))}
 periods,e=periodTrafficAt(ctx,db,time.Date(2026,12,15,0,0,0,0,loc));if e!=nil{t.Fatal(e)};p=periods["node"];if p.CycleRX!=1000000000||quotaKind(p)!=""{t.Fatal(p)}
 var count int;if e=db.QueryRow("SELECT COUNT(*) FROM traffic_quarter").Scan(&count);e!=nil||count!=5{t.Fatal(count,e)}
 v.ResetDay=1;if e=setNodeLimits(ctx,db,v);e!=nil{t.Fatal(e)};periods,e=periodTrafficAt(ctx,db,now);if e!=nil{t.Fatal(e)};p=periods["node"];if p.ResetDay!=1||p.CycleRX!=p.MonthRX||p.CycleHasSamples!=p.HasSamples{t.Fatal(p)}
 v.ResetDay=32;if validNodeLimits(v){t.Fatal("invalid day accepted")}
}
