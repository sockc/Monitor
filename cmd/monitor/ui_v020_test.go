package main

import (
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func TestV020UIContracts(t *testing.T){
 for _,id:=range []string{"overview-refresh","history-legend","traffic-kpis","storage-kpis","storage-budget-bars","storage-mode-choices","storage-policy-node","storage-mode","storage-days","storage-db-limit","storage-backup-limit","storage-policy-save","storage-table-refresh","storage-daily-list"}{
  if strings.Count(dashboardHTML,`id="`+id+`"`)!=1{t.Errorf("missing or duplicate %s",id)}
 }
 for _,part:=range []string{"paintResourceChart","devicePixelRatio","chartGeometry","updateStorageModeCards","budgetLine","historyChartPoints=data","data-storage-mode","/api/v1/storage-policy","hours==='8760'?'720':hours"}{if !strings.Contains(appJS,part){t.Errorf("missing JS: %s",part)}}
 for _,route:=range []string{"/static/style.css","/static/auth.css","/static/app.js"}{
  w:=httptest.NewRecorder();staticHandler().ServeHTTP(w,httptest.NewRequest("GET",route,nil))
  if w.Code!=200||w.Body.Len()==0{t.Errorf("missing static asset %s",route)}
  if route=="/static/style.css"&&!strings.HasSuffix(w.Body.String(),uiV021CSS+monitorBrandCSS+systemDetailsCSS){t.Error("wrong final CSS cascade")}
 }
}
func TestV020BrowserFixture(t *testing.T){
 dir:=os.Getenv("MONITOR_UI_FIXTURE");if dir==""{t.Skip("only used for browser fixture export")}
 if e:=os.MkdirAll(dir,0700);e!=nil{t.Fatal(e)}
 write:=func(name,value string){t.Helper();if e:=os.WriteFile(filepath.Join(dir,name),[]byte(value),0600);e!=nil{t.Fatal(e)}}
 write("index.html",dashboardHTML)
 w:=httptest.NewRecorder();authPage(w,false);write("login.html",w.Body.String())
 w=httptest.NewRecorder();authPage(w,true);write("setup.html",w.Body.String())
 for _,name:=range []string{"style.css","app.js","auth.css","monitor.svg","monitor-touch.png"}{w=httptest.NewRecorder();staticHandler().ServeHTTP(w,httptest.NewRequest("GET","/static/"+name,nil));if w.Code!=200{t.Fatal(w.Code)};write(name,w.Body.String())}
}
