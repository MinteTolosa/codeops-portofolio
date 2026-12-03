package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
	"github.com/MinteTolosa/addis-eats-backend/internal/order"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)

	dishStore, err := menu.NewFileStore("data/dishes.json")
	if err != nil {
		log.Fatal(err)
	}

	app := &application{
		logger: logger,
		dishes: dishStore,
		orders: order.NewMemoryStore(),
	}

	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	srv := &http.Server{
		Addr:         addr,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	logger.Printf("Starting server on %s", addr)

	log.Fatal(srv.ListenAndServe())
}
