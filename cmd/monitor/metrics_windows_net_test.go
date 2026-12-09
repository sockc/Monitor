//go:build windows

package main
import "testing"
func TestParseWindowsNetwork(t *testing.T){
 for _,raw:=range []string{"Interface Statistics\r\n Received Sent\r\n Bytes 100 200\r\n","接口统计\r\n 接收 发送\r\n 字节 100 200\r\n"}{
  rx,tx,ok:=parseWindowsNetwork(raw);if !ok||rx!=100||tx!=200{t.Fatalf("%d %d %v",rx,tx,ok)}
 }
 if _,_,ok:=parseWindowsNetwork("command failed");ok{t.Fatal("failed collection marked valid")}
}
