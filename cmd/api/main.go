package main

import "charm.land/log/v2"

func main() {
	app := application{
		addr: ":3000",
	}

	err := app.run(app.mount())
	if err != nil {
		log.Fatal("Failed to run the app...")
	}
}
