package router

// Package router provides request routing and simple HTTP handlers.
// TODO: Add sharding logic and forward to shard nodes via gRPC.

import (
	"encoding/json"
	"io"
	"net/http"

	"mini-atlas/pkg/kvstore"
	"mini-atlas/pkg/logging"
)

type Service struct {
	store *kvstore.Store
}

func NewService(store *kvstore.Store) *Service {
	return &Service{store: store}
}

func (s *Service) RegisterHTTP(mux *http.ServeMux) {
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Minimal demo API
	mux.HandleFunc("/kv/", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Path[len("/kv/"):]
		switch r.Method {
		case http.MethodPut:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			s.store.Put(key, body)
			logging.Logger.Printf("PUT key=%s size=%d", key, len(body))
			w.WriteHeader(http.StatusNoContent)
		case http.MethodGet:
			val, ok := s.store.Get(key)
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"key": key, "value": string(val)})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}
