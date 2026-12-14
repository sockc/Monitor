package main

import (
 "testing"
 "time"
)

func TestTelegramEventTime(t *testing.T) {
 cases:=[]struct{utc,want string}{
  {"2026-12-14T17:27:46Z","2026-12-15 01:27:46"},
  {"2026-12-14T15:59:59Z","2026-12-14 23:59:59"},
  {"2026-12-14T16:00:00Z","2026-12-15 00:00:00"},
  {"2026-12-31T20:00:00Z","2027-01-01 04:00:00"},
  {"2028-02-28T16:00:00Z","2028-02-29 00:00:00"},
 }
 for _,c:=range cases{
  ts,err:=time.Parse(time.RFC3339,c.utc)
  if err!=nil{t.Fatal(err)}
  if got:=telegramEventTime(ts.Unix());got!=c.want{t.Errorf("%s: got %s want %s",c.utc,got,c.want)}
 }
}
