package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (app *application) initRoutes(r *chi.Mux) *chi.Mux {
	r.Route("/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)

			w.Write([]byte(`{"success": true}`))
		})

		// Auth
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", app.handlers.Users.Register)
			r.Post("/login", app.handlers.Users.Login)
		})
	})

	return r
}
