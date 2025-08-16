package main

// 2 package main files so run :
// go run ./cmd/api   OR
// go run cmd/api/*.go - bash

import (
	"log"
	"myapp/internal/env"
)

func main() {

	cfg := config{
		addr: env.GetString("ADDR",":8080"),
	}
	app := &application{
		config: cfg,
	}
	mux := app.mount();
	log.Fatal(app.run(mux))
}