package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func initRoutes(r *chi.Mux) *chi.Mux {
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		w.Write([]byte(`{"success": true}`))
	})

	return r
}
