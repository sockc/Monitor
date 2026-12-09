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
