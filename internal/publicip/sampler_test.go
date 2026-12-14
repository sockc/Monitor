package publicip

import("context";"io";"net/http";"strings";"testing")

type transport func(*http.Request)(*http.Response,error)
func(f transport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestLookup(t *testing.T){
 for _,x:=range []struct{family,body,want string;status int}{
 {"4","1.1.1.1\n","1.1.1.1",200},{"6","2606:4700:0:0::1111","2606:4700::1111",200},
 {"4","192.168.1.1","",200},{"4","100.64.0.1","",200},{"6","fe80::1","",200},{"4","2606:4700::1111","",200},
 {"6","::ffff:1.1.1.1","",200},{"4","1.1.1.1","",403},{"4",strings.Repeat("x",129),"",200},
 }{
 c:=&http.Client{Transport:transport(func(r *http.Request)(*http.Response,error){
 wantURL:="https://api.ipify.org";if x.family=="6"{wantURL="https://api6.ipify.org"}
 if r.URL.String()!=wantURL||r.Header.Get("Authorization")!=""{t.Fatal("unexpected request")}
 return &http.Response{StatusCode:x.status,Body:io.NopCloser(strings.NewReader(x.body)),Header:make(http.Header)},nil
 })}
 if got:=lookup(context.Background(),c,x.family,"test");got!=x.want{t.Fatalf("%q: got %q want %q",x.body,got,x.want)}
 }
}
