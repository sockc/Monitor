package main

import("net/http/httptest";"strings";"testing")
func TestMonitorBrandAsset(t *testing.T){
 w:=httptest.NewRecorder();staticHandler().ServeHTTP(w,httptest.NewRequest("GET","/static/monitor.svg",nil))
 if w.Code!=200||w.Header().Get("Content-Type")!="image/svg+xml"||!strings.Contains(w.Body.String(),"<svg"){t.Fatal("brand asset unavailable")}
 for _,page:=range []string{dashboardHTML,authHTML,loginHTML}{
 if !strings.Contains(page,"/static/monitor.svg"){t.Fatal("missing page icon")}
 }
}
