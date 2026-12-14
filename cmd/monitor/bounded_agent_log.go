package main

import (
 "errors"
 "os"
 "sync"
)

// Keep one current log and one previous generation. Never buffer unbounded
// messages or delete the previous generation until rotation is necessary.
type boundedAgentLog struct {
 mu sync.Mutex
 path string
 limit,size int64
 file *os.File
}

func openBoundedAgentLog(path string,limit int64)(*boundedAgentLog,error){
 if limit<=0{return nil,errors.New("invalid log limit")}
 w:=&boundedAgentLog{path:path,limit:limit}
 if err:=w.open();err!=nil{return nil,err}
 return w,nil
}
func(w *boundedAgentLog)open()error{
 f,e:=os.OpenFile(w.path,os.O_CREATE|os.O_WRONLY|os.O_APPEND,0600);if e!=nil{return e}
 st,e:=f.Stat();if e!=nil{f.Close();return e}
 w.file=f;w.size=st.Size()
 if w.size>w.limit{
  if e=f.Close();e!=nil{w.file=nil;return e};w.file=nil
  // On Windows an append-only handle lacks the access needed for Truncate.
  f,e=os.OpenFile(w.path,os.O_CREATE|os.O_WRONLY|os.O_TRUNC,0600);if e!=nil{return e}
  if e=f.Close();e!=nil{return e}
  f,e=os.OpenFile(w.path,os.O_WRONLY|os.O_APPEND,0600);if e!=nil{return e}
  w.file=f;w.size=0
 }
 return nil
}
func(w *boundedAgentLog)Write(p []byte)(int,error){
 w.mu.Lock();defer w.mu.Unlock()
 if w.file==nil{return 0,os.ErrClosed}
 original:=len(p)
 if int64(len(p))>w.limit{p=p[:int(w.limit)]}
 if int64(len(p))>w.limit-w.size{
  if e:=w.file.Close();e!=nil{w.file=nil;return 0,e};w.file=nil
  // Windows cannot rename over an existing destination reliably.
  if e:=os.Remove(w.path+".1");e!=nil&&!os.IsNotExist(e){_ = w.open();return 0,e}
  if e:=os.Rename(w.path,w.path+".1");e!=nil{_ = w.open();return 0,e}
  if e:=w.open();e!=nil{return 0,e}
 }
 n,e:=w.file.Write(p);w.size+=int64(n)
 if e!=nil{return n,e};return original,nil
}
func(w *boundedAgentLog)Close()error{
 w.mu.Lock();defer w.mu.Unlock()
 if w.file==nil{return nil}
 e:=w.file.Close();w.file=nil;return e
}
