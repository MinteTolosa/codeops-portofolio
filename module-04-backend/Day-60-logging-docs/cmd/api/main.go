// @title			Addis Eats API
// @version		1.0
// @description	REST API for the Addis Eats food delivery application.
// @host			localhost:8080
// @BasePath		/

package main

import (
	"log"
	"log/slog"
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
	logger *slog.Logger
	dishes menu.DishReader
	orders order.Store
}

func main() {
	var handler slog.Handler

	if os.Getenv("APP_ENV") == "development" {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	}

	logger := slog.New(handler)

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

	logger.Info("starting server", "addr", addr)

	log.Fatal(srv.ListenAndServe())
}
