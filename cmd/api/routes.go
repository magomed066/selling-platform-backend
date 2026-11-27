package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func initRoutes(r *chi.Mux) *chi.Mux {
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hi"))
	})

	return r
}
