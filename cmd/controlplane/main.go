package main

import (
	"flag"
	"net/http"
	"time"

	"mini-atlas/pkg/logging"
)

func main() {
	addr := flag.String("addr", ":8082", "HTTP listen address")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// TODO: Add endpoints for shard registry and topology management.

	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	logging.Logger.Printf("control-plane listening on %s", *addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logging.Logger.Fatalf("control-plane failed: %v", err)
	}
}
