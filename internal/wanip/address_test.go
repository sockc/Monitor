package wanip

import "testing"

func TestWANPublicClassification(t *testing.T){
 for _,tc:=range []struct{ip string;family int;want bool}{
  {"10.14.217.180",4,false},{"100.64.0.1",4,false},{"192.168.1.2",4,false},{"198.18.0.1",4,false},{"192.0.2.1",4,false},{"127.0.0.1",4,false},{"240.0.0.1",4,false},{"8.8.8.8",4,true},
  {"2408:8256:87a:3dec::1",6,true},{"fdfe:dcba:9876::1",6,false},{"fe80::1",6,false},{"2001:db8::1",6,false},{"3fff::1",6,false},{"::ffff:8.8.8.8",6,false},{"8.8.8.8",6,false},
 }{if got:=Public(tc.ip,tc.family);got!=tc.want{t.Errorf("%s got %v",tc.ip,got)}}
}
