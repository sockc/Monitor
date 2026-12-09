package main
import("context";"testing";"time")
func TestPeriodSummaryCacheInvalidation(t *testing.T){
 db:=testUptimeDB(t);ctx:=context.Background();var cache periodSummaryCache
 if _,e:=cache.get(ctx,db);e!=nil{t.Fatal(e)}
 if e:=setNodeLimits(ctx,db,NodeLimits{Name:"node",Timezone:"UTC",QuotaGB:100});e!=nil{t.Fatal(e)}
 if m,e:=cache.get(ctx,db);e!=nil||len(m)!=0{t.Fatalf("unexpected cached data %v %v",m,e)}
 cache.invalidate()
 if m,e:=cache.get(ctx,db);e!=nil||m["node"].QuotaGB!=100{t.Fatalf("invalidation %v %v",m,e)}
}
func TestReportBackoff(t *testing.T){
 if reportDelay(5*time.Second,0)!=5*time.Second||reportDelay(5*time.Second,3)!=20*time.Second||reportDelay(5*time.Second,30)!=120*time.Second||reportDelay(300*time.Second,30)!=300*time.Second{t.Fatal("bad backoff")}
}
