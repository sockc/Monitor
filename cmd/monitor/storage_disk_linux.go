//go:build linux

package main
import "syscall"
func storageDisk(path string)(free,total uint64,known bool){
 var s syscall.Statfs_t;if e:=syscall.Statfs(path,&s);e!=nil||s.Bsize<=0||s.Blocks==0{return 0,0,false}
 return uint64(s.Bavail)*uint64(s.Bsize),uint64(s.Blocks)*uint64(s.Bsize),true
}
