package main

import "testing"

func TestFixedDiskValidation(t *testing.T){
 good:=FixedDisk{Drive:"C:",Total:100,Used:30}
 if !validFixedDisks(nil)||!validFixedDisks([]FixedDisk{good}){t.Fatal("valid or legacy disks rejected")}
 for _,bad:=range [][]FixedDisk{{good,good},{{Drive:"../",Total:100}},{{Drive:"D:",Total:1,Used:2}},{{Drive:"E:"}}}{
  if validFixedDisks(bad){t.Fatal("invalid disks accepted")}
 }
}
