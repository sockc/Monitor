//go:build windows

package main

import (
 "testing"
 "unsafe"
)

func TestWindowsIfRow2ABI(t *testing.T){
 var row windowsIfRow2
 if unsafe.Sizeof(row)!=1352||unsafe.Offsetof(row.Index)!=8||unsafe.Offsetof(row.TransmitLinkSpeed)!=1192||unsafe.Offsetof(row.InOctets)!=1208||unsafe.Offsetof(row.OutOctets)!=1280{t.Fatal("MIB_IF_ROW2 ABI mismatch")}
}
