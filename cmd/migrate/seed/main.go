package main

import (
	"errors"
	"os"
	"selling-app/internal/db"
	"selling-app/internal/env"

	"charm.land/log/v2"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	conn, err := db.New(
		env.GetString("DB_ADDR"),
		1, 1, "15m",
	)
	if err != nil {
		return err
	}
	defer conn.Close()

	if err := db.Seed(conn); err != nil {
		return err
	}
	log.Info("Default admin was added!")
	return nil
}
