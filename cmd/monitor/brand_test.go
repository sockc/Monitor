package main

import("image/png";"net/http/httptest";"strings";"testing")
func TestMonitorBrandAsset(t *testing.T){
 w:=httptest.NewRecorder();staticHandler().ServeHTTP(w,httptest.NewRequest("GET","/static/monitor.svg",nil))
 if w.Code!=200||w.Header().Get("Content-Type")!="image/svg+xml"||!strings.Contains(w.Body.String(),"<svg"){t.Fatal("brand asset unavailable")}
 w=httptest.NewRecorder();staticHandler().ServeHTTP(w,httptest.NewRequest("GET","/static/monitor-touch.png",nil))
 img,e:=png.Decode(w.Body);if e!=nil||w.Code!=200||w.Header().Get("Content-Type")!="image/png"{t.Fatal("invalid touch icon",e)};if img.Bounds().Dx()!=180||img.Bounds().Dy()!=180{t.Fatal("invalid dimensions",img.Bounds())}
 for _,page:=range []string{dashboardHTML,authHTML,loginHTML}{
 if !strings.Contains(page,"/static/monitor.svg")||!strings.Contains(page,"/static/monitor-touch.png"){t.Fatal("missing page icon")}
 }
}
