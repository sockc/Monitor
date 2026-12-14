//go:build windows

package main

import (
 "syscall"
 "unsafe"
 "time"
)

var getLogicalDrives=kernel32.NewProc("GetLogicalDrives")
var getDriveTypeW=kernel32.NewProc("GetDriveTypeW")
var fixedDiskCache []FixedDisk
var fixedDiskNext time.Time

func windowsFixedDisks() []FixedDisk {
 if time.Now().Before(fixedDiskNext){return fixedDiskCache}
 fixedDiskNext=time.Now().Add(time.Minute)
 fixedDiskCache=nil
 if getLogicalDrives.Find()!=nil||getDriveTypeW.Find()!=nil{return nil}
 mask,_,_:=getLogicalDrives.Call()
 for i:=0;i<26;i++{
  if mask&(uintptr(1)<<i)==0{continue}
  drive:=string(rune('A'+i))+":"
  root,e:=syscall.UTF16PtrFromString(drive+"\\");if e!=nil{continue}
  kind,_,_:=getDriveTypeW.Call(uintptr(unsafe.Pointer(root)))
  if kind!=3{continue}
  var available,total,free uint64
  ok,_,_:=getDiskFreeSpaceExW.Call(uintptr(unsafe.Pointer(root)),uintptr(unsafe.Pointer(&available)),uintptr(unsafe.Pointer(&total)),uintptr(unsafe.Pointer(&free)))
  if ok==0||total==0||free>total{continue}
  fixedDiskCache=append(fixedDiskCache,FixedDisk{Drive:drive,Total:total,Used:total-free})
 }
 return fixedDiskCache
}
