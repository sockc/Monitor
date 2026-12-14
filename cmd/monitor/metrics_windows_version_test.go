//go:build windows

package main

import (
 "testing"
 "unsafe"
)

func TestWindowsVersionInfo(t *testing.T){
 if unsafe.Sizeof(windowsVersionInfo{})!=284 {t.Fatal("version ABI mismatch")}
 for _,tc:=range []struct{v windowsVersionInfo;want string}{
  {windowsVersionInfo{},"Windows"},
  {windowsVersionInfo{Major:10,Build:22631,ProductType:1},"Windows 11 10.0 (build 22631)"},
  {windowsVersionInfo{Major:10,Build:20348,ProductType:3},"Windows Server 10.0 (build 20348)"},
  {windowsVersionInfo{Major:10,Build:19045,ProductType:1},"Windows 10 10.0 (build 19045)"},
 } {if got:=formatWindowsVersion(tc.v);got!=tc.want{t.Fatalf("got %q want %q",got,tc.want)}}
}
