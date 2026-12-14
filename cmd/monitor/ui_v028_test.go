package main

import("strings";"testing")
func TestV028SettingsLayout(t *testing.T){
 if strings.Contains(dashboardHTML,"overview-month-coverage")||strings.Contains(appJS,"overview-month-coverage"){t.Fatal("removed coverage still rendered")}
 for _,s:=range []string{"settings-check","management-override","telegram-enabled"}{if !strings.Contains(dashboardHTML,s){t.Fatal("missing settings control",s)}}
 for _,s:=range []string{"min-height:16px!important","max-height:16px!important","grid-template-columns:repeat(6,minmax(0,1fr))","height:34px!important"}{if !strings.Contains(uiV021CSS,s){t.Fatal("missing settings layout",s)}}
}
