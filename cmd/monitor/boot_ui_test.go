package main
import("context";"strings";"testing")
func TestBootCardSummary(t *testing.T){
 db:=bootTestDB(t);ctx:=context.Background();base:=int64(1796860800)
 bootCycleIngest(t,db,"node",base,1000,"legacy",true)
 bootCycleIngest(t,db,"first",base,1000,"legacy",true)
 observeServerTest(t,db,base,"start")
 observeServerTest(t,db,base+5,"stop")
 observeServerTest(t,db,base+65,"start")
 bootCycleIngest(t,db,"node",base+70,1070,"legacy",true)
 out,e:=readBootCardSummaries(ctx,db)
 if e!=nil||len(out)!=1||out["node"]==nil||out["node"].GapCount!=1||out["node"].ServerOverlapCount!=1||out["first"]!=nil{t.Fatal(out,e)}
 bootCycleIngest(t,db,"node",base+200,5,"legacy",true)
 out,e=readBootCardSummaries(ctx,db);if e!=nil||len(out)!=0{t.Fatal(out,e)}
 bootCycleIngest(t,db,"node",base+205,10,"legacy",true)
 out,e=readBootCardSummaries(ctx,db);if e!=nil||out["node"]==nil||out["node"].GapCount!=0{t.Fatal(out,e)}
 if e=revokeNode(ctx,db,"node");e!=nil{t.Fatal(e)}
 out,e=readBootCardSummaries(ctx,db);if e!=nil||len(out)!=0{t.Fatal(out,e)}
}
func TestBootUIContracts(t *testing.T){
 for _,id:=range []string{"boot-stability-current","boot-stability-history","boot-stability-agent","boot-stability-events","boot-stability-cycles","boot-stability-refresh"}{if strings.Count(dashboardHTML,`id="`+id+`"`)!=1{t.Fatal(id)}}
 for _,s:=range []string{"renderBootCard","Promise.allSettled([get('boot-cycles'),get('boot-stability'),get('agent-stability')])","bootStabilityTicket","暂无统计","不是完整开机历史","不相加"}{if !strings.Contains(appJS,s){t.Fatal(s)}}
 if strings.Count(appJS,"+stabilityLine+")!=3{t.Fatal("card layouts missing optional field")}
}
