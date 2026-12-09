package main
import("testing";"strings")
func TestV0919PollingAndCards(t *testing.T){
 for _,s:=range []string{"renderedCardHTML","existingByKey","visibilitychange","function stopPolling","$('view-statistics').hidden","$('detail-performance').hidden","等待首次上报"}{if !strings.Contains(appJS,s){t.Errorf("missing %s",s)}}
}
