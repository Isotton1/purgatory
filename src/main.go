package main

import (
	"context"
//	"log"
	"os"
	"os/signal"
	"syscall"

	"purgatory/server"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	
	go func() {
		chnl := make(chan os.Signal, 1)
		signal.Notify(chnl, syscall.SIGINT, syscall.SIGTERM)
		<-chnl
		cancel()
	}()
	
	srv := server.Init(":8080", ctx)
	go srv.ListenAndServe()
	
	<-ctx.Done()
	
	//Gives 1 second for srv to shutdown
	timeout_ctx, to_cancel := context.WithTimeout(context.Background(), 1000000000)
	defer to_cancel()

	srv.Shutdown(timeout_ctx)
}
