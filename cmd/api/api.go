package main

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"selling-app/internal/handlers"
	"syscall"
	"time"

	"charm.land/log/v2"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type application struct {
	addr     string
	config   config
	handlers handlers.Handlers
}

type config struct {
	db dbConfig
}

type dbConfig struct {
	addr         string
	maxOpenConns int
	maxIdleConns int
	maxIdleTime  string
}

func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	// A good base middleware stack
	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr) // pick one ClientIPFrom* based on your infra, see below
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Set a timeout value on the request context (ctx), that will signal
	// through ctx.Done() that the request has timed out and further
	// processing should be stopped.
	r.Use(middleware.Timeout(60 * time.Second))

	return app.initRoutes(r)
}

func (app *application) run(h http.Handler) error {
	server := http.Server{
		Addr:         app.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errorCh := make(chan error)

	go func() {
		err := server.ListenAndServe()

		errorCh <- err
	}()

	log.Infof("Server is running on port %s", app.addr)

	select {
	case err := <-errorCh:
		return err

	case <-ctx.Done():
		ctx, cancel := context.WithTimeout(
			context.Background(),
			time.Second*25,
		)
		defer cancel()

		shutdownErr := server.Shutdown(ctx)
		if shutdownErr != nil {
			log.Error("graceful shutdown failed", "error", shutdownErr)

			if err := server.Close(); err != nil {
				log.Error("failed to force close HTTP server", "error", err)
			}
		}

		serverErr := <-errorCh

		if errors.Is(serverErr, http.ErrServerClosed) {
			return nil
		}

		if serverErr != nil {
			log.Error("HTTP server failed during shutdown", "error", serverErr)
		}

		return errors.Join(shutdownErr, serverErr)
	}
}
