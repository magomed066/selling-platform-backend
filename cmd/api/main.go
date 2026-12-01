package main

import (
	"errors"
	"selling-app/internal/db"
	"selling-app/internal/env"
	"selling-app/internal/handlers"

	"charm.land/log/v2"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	err := initApp()
	if err != nil {
		log.Fatal(err)
	}
}

func initApp() error {
	err := godotenv.Load()
	if err != nil {
		return errors.New("Error loading .env file")
	}

	cfg := config{
		db: dbConfig{
			addr:         env.GetString("DB_ADDR"),
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			maxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
	}

	db, err := db.New(
		cfg.db.addr,
		cfg.db.maxOpenConns,
		cfg.db.maxIdleConns,
		cfg.db.maxIdleTime,
	)
	if err != nil {
		return err
	}
	defer db.Close()
	log.Info("db connection pool established")

	appHandlers := handlers.NewHandlers(db)

	app := application{
		addr:     env.GetString("ADDR", ":8080"),
		config:   cfg,
		handlers: appHandlers,
	}

	return app.run(app.mount())
}
