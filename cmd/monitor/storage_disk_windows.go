//go:build windows

package main
import("syscall";"unsafe")
func storageDisk(path string)(free,total uint64,known bool){
 p,e:=syscall.UTF16PtrFromString(path);if e!=nil{return 0,0,false}
 var available,capacity,unused uint64
 ok,_,_:=getDiskFreeSpaceExW.Call(uintptr(unsafe.Pointer(p)),uintptr(unsafe.Pointer(&available)),uintptr(unsafe.Pointer(&capacity)),uintptr(unsafe.Pointer(&unused)))
 return available,capacity,ok!=0&&capacity>0
}
