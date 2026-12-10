//go:build linux

package agentstability

import("os";"syscall")
func privateOwned(info os.FileInfo)bool{
 st,ok:=info.Sys().(*syscall.Stat_t)
 return ok&&int(st.Uid)==os.Geteuid()&&info.Mode().Perm()&0077==0
}
func syncParent(path string)error{
 f,e:=os.Open(path);if e!=nil{return e};defer f.Close();return f.Sync()
}
