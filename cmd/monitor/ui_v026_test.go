package main
import ("strings";"testing")
func TestV026OverviewConsolidation(t *testing.T){
 for _,old:=range []string{"overview-ratio","overview-online-ratio","overview-quick-filters","data-node-filter=","overview-alert-filter",`id="add-node"`}{if strings.Contains(dashboardHTML,old){t.Errorf("obsolete overview control %s",old)}}
 for _,key:=range []string{"all","online","offline","alert"}{if strings.Count(dashboardHTML,`data-summary-filter="`+key+`"`)!=1{t.Errorf("expected one summary filter %s",key)}}
 if strings.Count(dashboardHTML,`id="show-add-node"`)!=1{t.Error("settings enrollment missing")}
 if strings.Contains(appJS,`class="metric-five resource-stack"`){t.Error("resource rows must not inherit old metric grid")}
 if !strings.Contains(appJS,`class="resource-stack"`){t.Error("resource stack missing")}
 if !strings.Contains(uiV021CSS,".glass-node>.resource-stack{display:flex!important;flex-direction:column!important"){t.Error("resource stack must be vertical")}
}
