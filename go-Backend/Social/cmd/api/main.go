package main

import (
	"log"

	"github.com/your-username/Social/internal/env"
)

func main() {
	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
	}
	app := &application{
		config: cfg,
	}
	mux := app.mount()
	log.Fatal(app.run(mux))
}

// All three files declare package main, so go compiles them as one package
// Every type and method is visible across files.

// main.goo is the entry point. It build config , creates the app, wires routes and
// starts the server
