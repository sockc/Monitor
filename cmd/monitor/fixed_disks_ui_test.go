package main

import (
 "strings"
 "testing"
)
func TestWindowsFixedDisksUI(t *testing.T){
 for _,s:=range []string{"detail-fixed-disks-panel","detail-fixed-disks","各盘符独立统计"}{if !strings.Contains(dashboardHTML,s){t.Errorf("missing disk detail %s",s)}}
 for _,s:=range []string{"function renderFixedDisks(n)","n.fixed_disks","panel.hidden=!disks.length","root.replaceChildren()","renderFixedDisks(n);","renderFixedDisks({});","d.total-d.used"}{if !strings.Contains(appJS,s){t.Errorf("missing disk behavior %s",s)}}
}
