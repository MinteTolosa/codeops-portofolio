// @title			Addis Eats API
// @version		1.0
// @description	REST API for the Addis Eats food delivery application.
// @host			localhost:8080
// @BasePath		/
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter "Bearer" followed by a space and your JWT access token.
package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/time/rate"

	"github.com/MinteTolosa/addis-eats-backend/internal/auth"
	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
	"github.com/MinteTolosa/addis-eats-backend/internal/notify"
	"github.com/MinteTolosa/addis-eats-backend/internal/order"
	"github.com/MinteTolosa/addis-eats-backend/internal/storage"
	"github.com/MinteTolosa/addis-eats-backend/internal/user"
)

type config struct {
	origins []string
}

type application struct {
	config              config
	logger              *slog.Logger
	dishes              menu.DishStore
	orders              order.Store
	files               storage.Store
	authService         *auth.Service
	users               *user.Store
	globalLimiter       *rate.Limiter
	loginLimiter        *ipRateLimiter
	notifier            notify.Notifier
	backgroundWG        sync.WaitGroup
	notificationMu      sync.Mutex
	activeNotifications map[string]struct{}
	sentNotifications   map[string]struct{}
	outbox              *notify.Outbox
	workerOnce          sync.Once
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

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "uploads"
	}

	fileStore := storage.NewLocal(uploadDir)

	jwtSecret := os.Getenv("JWT_SECRET")

	if jwtSecret == "" {
		log.Fatal("JWT_SECRET environment variable is required")
	}

	seedUsers, err := user.SeedUsers()
	if err != nil {
		log.Fatal(err)
	}

	userStore := user.NewStore(seedUsers)

	authService, err := auth.NewService(
		userStore,
		[]byte(jwtSecret),
	)

	if err != nil {
		log.Fatal(err)
	}

	app := &application{
		config:        config{origins: origins},
		logger:        logger,
		dishes:        dishStore,
		orders:        order.NewMemoryStore(),
		files:         fileStore,
		authService:   authService,
		users:         userStore,
		globalLimiter: rate.NewLimiter(2, 4),
		loginLimiter:  newIPRateLimiter(rate.Limit(5.0/60.0), 5),
		notifier:      notify.NewLogNotifier(logger),
		outbox:        notify.NewOutbox(),
	}
	app.cleanupRateLimiters()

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

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- srv.ListenAndServe()
	}()

	shutdownSignal, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped unexpectedly", "error", err)
		}

	case <-shutdownSignal.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)

		if closeErr := srv.Close(); closeErr != nil {
			logger.Error("force close failed", "error", closeErr)
		}
	}

	app.waitForNotifications()

	logger.Info("server stopped")
}
