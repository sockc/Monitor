//go:build windows

package main

import (
 "fmt"
 "syscall"
 "unsafe"
)

var (
 ipHelper = syscall.NewLazyDLL("iphlpapi.dll")
 bestInterfaceEx = ipHelper.NewProc("GetBestInterfaceEx")
 ifEntry2 = ipHelper.NewProc("GetIfEntry2")
)

// MIB_IF_ROW2 uses Windows SDK fixed-width fields and 8-byte counter alignment.
// The opaque prefix includes GUIDs, WCHAR arrays and interface metadata.
type windowsIfRow2 struct {
 Luid uint64
 Index uint32
 Prefix [1192-12]byte
 TransmitLinkSpeed uint64
 ReceiveLinkSpeed uint64
 InOctets uint64
 InCounters [8]uint64
 OutOctets uint64
 OutCounters [8]uint64
}

func windowsNetwork()(uint64,uint64,string,bool){
 if unsafe.Sizeof(windowsIfRow2{})!=1352 || unsafe.Offsetof(windowsIfRow2{}.InOctets)!=1208 || unsafe.Offsetof(windowsIfRow2{}.OutOctets)!=1280{return 0,0,"",false}
 if bestInterfaceEx.Find()!=nil||ifEntry2.Find()!=nil{return 0,0,"",false}
 // Route lookup only; no packets are sent. Prefer IPv4, fall back to IPv6.
 ipv4:=[16]byte{2,0,0,0,1,1,1,1}
 ipv6:=[28]byte{23,0,0,0,0,0,0,0,0x26,0x06,0x47,0,0x47,0,0,0,0,0,0,0,0,0,0x11,0x11}
 var index uint32
 status,_,_:=bestInterfaceEx.Call(uintptr(unsafe.Pointer(&ipv4[0])),uintptr(unsafe.Pointer(&index)))
 if status!=0||index==0{
  index=0
  status,_,_=bestInterfaceEx.Call(uintptr(unsafe.Pointer(&ipv6[0])),uintptr(unsafe.Pointer(&index)))
 }
 if status!=0||index==0{return 0,0,"",false}
 row:=windowsIfRow2{Index:index}
 status,_,_=ifEntry2.Call(uintptr(unsafe.Pointer(&row)))
 if status!=0||row.Luid==0||row.Index!=index{return 0,0,"",false}
 return row.InOctets,row.OutOctets,fmt.Sprintf("win-%016x",row.Luid),true
}
