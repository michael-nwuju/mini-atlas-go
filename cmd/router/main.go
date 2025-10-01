package main

import (
	"flag"
	"net/http"
	"time"

	"mini-atlas/pkg/kvstore"
	"mini-atlas/pkg/logging"
	"mini-atlas/pkg/router"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()

	mux := http.NewServeMux()
	service := router.NewService(kvstore.NewStore())
	service.RegisterHTTP(mux)

	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	logging.Logger.Printf("router listening on %s", *addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logging.Logger.Fatalf("router failed: %v", err)
	}
}
