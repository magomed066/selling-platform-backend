package main

import (
	"selling-app/internal/env"

	"charm.land/log/v2"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	app := application{
		addr: env.GetString("ADDR", ":8080"),
	}

	if err := app.run(app.mount()); err != nil {
		log.Fatal("Failed to run the app...")
	}
}
