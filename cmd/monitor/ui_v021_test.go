package main
import("strings";"testing")
func TestV021HomeSearchAndSummary(t *testing.T){
 for _,id:=range []string{"nav-search-toggle","nav-search-panel","nav-search-close","nav-search-result","node-search","overview-rx","overview-tx","overview-month","overview-ratio","home-alert-first"}{if strings.Count(dashboardHTML,`id="`+id+`"`)!=1{t.Errorf("missing or duplicate %s",id)}}
 if strings.Contains(dashboardHTML,`id="node-group"`)||strings.Contains(dashboardHTML,`class="dashboard-filters"`){t.Fatal("old homepage filter row should be removed")}
 if !strings.Contains(dashboardHTML,`<span>设置</span></button><button type="button" id="nav-search-toggle"`){t.Fatal("search must immediately follow settings")}
 for _,s:=range []string{"homeSearchOpen","closeNodeSearch","sessionStorage.removeItem('monitor-overview-filters')","updateOverviewNetwork","recordHomeTrends","series.slice(-24)","homeAlertFirst","renderedCardHTML","patchDashboardElement"}{if !strings.Contains(appJS,s){t.Errorf("missing %s",s)}}
 if strings.Contains(appJS,"$('node-group')"){t.Fatal("removed selector still used by JS")}
 if strings.Contains(appJS,"row-group"){t.Fatal("legacy group editor still visible")}
 for _,old:=range []string{"collapsedGroups","data-group-header","dataset.groupHeader","const grouped=new Map()"}{if strings.Contains(appJS,old){t.Errorf("legacy homepage grouping remains: %s",old)}}
}

func TestV09221CardHeaderContracts(t *testing.T){
 for _,v:=range []string{"card-identity-main","card-identity-actions","if(event.kind==='offline')continue","最后在线 ","const listStat=online?parts.join(' · '):''"}{if !strings.Contains(appJS,v){t.Errorf("missing %s",v)}}
 for _,v:=range []string{"节点离线 · 最后在线","上次在线：","return cardStart+favButton+infoButton"}{if strings.Contains(appJS,v){t.Errorf("legacy duplicate/floating markup: %s",v)}}
 for _,v:=range []string{"flex-wrap:wrap!important","position:static!important","card-identity-actions button"}{if !strings.Contains(uiV021CSS,v){t.Errorf("missing hotfix CSS %s",v)}}
}

func TestV09221NarrowInfoClickOnly(t *testing.T){
 if !strings.Contains(appJS,"!quickInfoPinned&&!window.matchMedia('(max-width:779px)').matches")||!strings.Contains(appJS,"if(narrow&&!quickInfoPinned){hideNodeInfo();return}"){t.Fatal("narrow viewport hover must not intercept click with modal backdrop")}
}
