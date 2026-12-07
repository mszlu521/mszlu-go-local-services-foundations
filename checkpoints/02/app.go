package main

import (
	"encoding/json"
	"net/http"
)

func newApplication(cfg config) (http.Handler, error) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]string{"name": cfg.Name, "status": "ready"})
	})
	return mux, nil
}
