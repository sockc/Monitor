package main
import("context";"testing";"time")
func TestBootCadenceThresholdAndDowngrade(t *testing.T){
 db:=bootTestDB(t);ctx:=context.Background();base:=int64(1796860800)
 ingest:=func(ts,interval int64){
  a,w,e:=ingestSample(ctx,db,Sample{Name:"slow",Timestamp:time.Unix(base+ts,0),Uptime:uint64(1000+ts),ReportIntervalSeconds:interval},"legacy","legacy")
  if !a||!w||e!=nil{t.Fatal(a,w,e)}
 }
 ingest(0,120);ingest(120,120);ingest(250,120)
 out,e:=queryPersistentBootStats(ctx,db,"slow",time.Unix(base+400,0))
 if e!=nil||out.Current==nil||out.Current.GapCount!=0||out.ThresholdSeconds!=255||out.UnconfirmedSeconds!=0{t.Fatal(out,e)}
 ingest(505,120)
 out,e=queryPersistentBootStats(ctx,db,"slow",time.Unix(base+760,0))
 if e!=nil||out.Current.GapCount!=1||out.Current.GapSeconds!=255||out.UnconfirmedSeconds!=255{t.Fatal(out,e)}
 ingest(625,0) // old client must not erase known cadence
 out,e=queryPersistentBootStats(ctx,db,"slow",time.Unix(base+626,0))
 if e!=nil||out.Current.GapCount!=1||out.Current.ReportIntervalSeconds!=120{t.Fatal(out,e)}
 ingest(745,5) // change to faster sampling; old interval protects transition
 ingest(750,5);ingest(810,5)
 out,e=queryPersistentBootStats(ctx,db,"slow",time.Unix(base+811,0))
 if e!=nil||out.Current.GapCount!=2||out.Current.GapSeconds!=315||out.ThresholdSeconds!=60{t.Fatal(out,e)}
}
