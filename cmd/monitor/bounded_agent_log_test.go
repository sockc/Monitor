package main

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func TestBoundedAgentLog(t *testing.T){
 path:=filepath.Join(t.TempDir(),"agent.log")
 w,e:=openBoundedAgentLog(path,32);if e!=nil{t.Fatal(e)}
 for i:=0;i<5;i++{if _,e=w.Write([]byte(strings.Repeat("x",20)));e!=nil{t.Fatal(e)}}
 if n,e:=w.Write([]byte(strings.Repeat("z",80)));e!=nil||n!=80{t.Fatalf("oversized: %d %v",n,e)}
 if e=w.Close();e!=nil{t.Fatal(e)}
 for _,p:=range []string{path,path+".1"}{st,e:=os.Stat(p);if e!=nil||st.Size()>32{t.Fatalf("limit failed: %s %v",p,e)}}
 if _,e=w.Write([]byte("closed"));e==nil{t.Fatal("closed writer accepted")}
 if e=os.WriteFile(path,[]byte(strings.Repeat("a",80)),0600);e!=nil{t.Fatal(e)}
 w,e=openBoundedAgentLog(path,32);if e!=nil{t.Fatal(e)};defer w.Close()
 if st,e:=os.Stat(path);e!=nil||st.Size()>32{t.Fatal("oversized existing log not bounded")}
}
