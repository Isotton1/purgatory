package server

import (
	"context"
	"net"
	"net/http"
)

func Init(addr string, ctx context.Context) http.Server {
	mux := http.ServeMux{}
	mux.Handle("/", http.FileServer(http.Dir("./assets/")))
	mux.HandleFunc("GET /challenge", New_chall)
	//mux.HandleFunc("POST /challenge", server.Check_chall(ctx))
	//mux.Handler.HandleFunc("POST /credentials", server.Check_cred(ctx))
	
	serv := http.Server{
		Addr: addr,
		BaseContext: func (l net.Listener) context.Context {
			return ctx
		},
		Handler: &mux,
	}

	return serv
}
