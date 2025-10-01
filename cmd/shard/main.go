package main

import (
	"flag"
	"net"
	"net/http"
	"time"

	"google.golang.org/grpc"

	"mini-atlas/pkg/kvstore"
	"mini-atlas/pkg/logging"
)

// TODO: Define gRPC service and register here for inter-node communication.

func main() {
	httpAddr := flag.String("http", ":8081", "HTTP listen address")
	grpcAddr := flag.String("grpc", ":9091", "gRPC listen address")
	flag.Parse()

	// HTTP health endpoint
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	go func() {
		srv := &http.Server{Addr: *httpAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
		logging.Logger.Printf("shard http listening on %s", *httpAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logging.Logger.Fatalf("shard http failed: %v", err)
		}
	}()

	// gRPC server
	_ = kvstore.NewStore() // placeholder to avoid unused for now
	lis, err := net.Listen("tcp", *grpcAddr)
	if err != nil {
		logging.Logger.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	logging.Logger.Printf("shard grpc listening on %s", *grpcAddr)
	if err := s.Serve(lis); err != nil {
		logging.Logger.Fatalf("failed to serve grpc: %v", err)
	}
}
