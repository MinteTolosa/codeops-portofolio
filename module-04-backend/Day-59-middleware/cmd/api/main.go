package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
	"github.com/MinteTolosa/addis-eats-backend/internal/order"
)

type config struct {
	origins []string
}

type application struct {
	config config
	logger *log.Logger
	dishes menu.DishReader
	orders order.Store
}

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)

	rawOrigins := os.Getenv("CORS_ORIGINS")
	if rawOrigins == "" {
		rawOrigins = "http://localhost:3000"
	}
	origins := strings.Split(rawOrigins, ",")

	dishStore, err := menu.NewFileStore("data/dishes.json")
	if err != nil {
		log.Fatal(err)
	}

	app := &application{
		config: config{origins: origins},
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
