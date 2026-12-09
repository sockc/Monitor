//go:build !windows

package main

import ("time";"context";"os";"os/signal";"syscall")

func runAgentPlatform(server,name,token string,interval time.Duration){
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop();runAgentContext(ctx,server,name,token,interval)
}
