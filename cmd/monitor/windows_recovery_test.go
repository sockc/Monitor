package main

import (
 "os"
 "strings"
 "testing"
)

func TestWindowsInstallerRecoveryContract(t *testing.T){
 raw,e:=os.ReadFile("../../scripts/install-windows.ps1");if e!=nil{t.Fatal(e)}
 s:=strings.ReplaceAll(string(raw),"\r\n","\n")
 for _,p:=range []string{"restart/5000/restart/15000/restart/60000","failureflag $service 1","$replaced=$true\n Copy-Item","$preserveBackup=$true","if (-not $preserveBackup)","$wasRunning -and ($replaced -or $stoppedForUpgrade)","Set-ServiceRecovery\n Start-Service"}{if !strings.Contains(s,p){t.Errorf("missing recovery guard: %s",p)}}
}
