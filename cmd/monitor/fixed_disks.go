package main

type FixedDisk struct {
 Drive string `json:"drive"`
 Total uint64 `json:"total"`
 Used uint64 `json:"used"`
}

func validFixedDisks(disks []FixedDisk) bool {
 if len(disks)>26{return false}
 var seen uint32
 for _,d:=range disks {
  if len(d.Drive)!=2||d.Drive[0]<'A'||d.Drive[0]>'Z'||d.Drive[1]!=':'||d.Total==0||d.Used>d.Total{return false}
  bit:=uint32(1)<<(d.Drive[0]-'A')
  if seen&bit!=0{return false};seen|=bit
 }
 return true
}
