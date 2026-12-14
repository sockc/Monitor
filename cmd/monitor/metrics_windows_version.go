//go:build windows

package main

import (
 "fmt"
 "sync"
 "syscall"
 "unsafe"
)

type windowsVersionInfo struct {
 Size, Major, Minor, Build, Platform uint32
 ServicePack [128]uint16
 ServicePackMajor, ServicePackMinor, SuiteMask uint16
 ProductType, Reserved uint8
}

var windowsVersionOnce sync.Once
var windowsVersionName = "Windows"

func formatWindowsVersion(v windowsVersionInfo) string {
 if v.Major==0 || v.Build==0 {return "Windows"}
 name:="Windows"
 if v.ProductType!=1 && v.ProductType!=0 {name="Windows Server"} else if v.Major==10 && v.Build>=22000 {name="Windows 11"} else if v.Major==10 {name="Windows 10"}
 return fmt.Sprintf("%s %d.%d (build %d)",name,v.Major,v.Minor,v.Build)
}

func windowsOSVersion() string {
 windowsVersionOnce.Do(func(){
  proc:=syscall.NewLazyDLL("ntdll.dll").NewProc("RtlGetVersion")
  if proc.Find()!=nil{return}
  var v windowsVersionInfo
  v.Size=uint32(unsafe.Sizeof(v))
  if v.Size!=284{return}
  status,_,_:=proc.Call(uintptr(unsafe.Pointer(&v)))
  if status==0 {windowsVersionName=formatWindowsVersion(v)}
 })
 return windowsVersionName
}
