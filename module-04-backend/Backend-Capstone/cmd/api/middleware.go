package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"
)

type contextKey string

const (
	requestIDKey contextKey = "requestID"
	loggerKey    contextKey = "logger"
)

type requestLogMetadata struct {
	Role string
}

type requestLogMetadataKey struct{}

func requestRoleFrom(r *http.Request) string {
	metadata, ok := r.Context().Value(requestLogMetadataKey{}).(*requestLogMetadata)
	if !ok || metadata == nil || metadata.Role == "" {
		return "anonymous"
	}

	return metadata.Role
}

func requestIDFrom(r *http.Request) string {
	id, ok := r.Context().Value(requestIDKey).(string)
	if !ok {
		return "unknown"
	}

	return id
}

func loggerFrom(r *http.Request) *slog.Logger {
	logger, ok := r.Context().Value(loggerKey).(*slog.Logger)
	if !ok {
		return slog.Default()
	}

	return logger
}

type statusWriter struct {
	http.ResponseWriter
	status  int
	written int
}

func (sw *statusWriter) WriteHeader(code int) {
	sw.status = code
	sw.ResponseWriter.WriteHeader(code)
}

func (sw *statusWriter) Write(b []byte) (int, error) {
	n, err := sw.ResponseWriter.Write(b)
	sw.written += n
	return n, err
}

func (app *application) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				w.Header().Set("Connection", "close")
				app.serverError(w, r, fmt.Errorf("panic: %v", rec))
			}
		}()

		next.ServeHTTP(w, r)
	})
}

func (app *application) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = newID()
		} else if len(id) > 64 {
			id = id[:64]
		}

		w.Header().Set("X-Request-Id", id)

		ctx := context.WithValue(r.Context(), requestIDKey, id)

		requestLogger := app.logger.With("request_id", id)
		ctx = context.WithValue(ctx, loggerKey, requestLogger)
		metadata := &requestLogMetadata{
			Role: "anonymous",
		}
		ctx = context.WithValue(ctx, requestLogMetadataKey{}, metadata)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (app *application) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		sw := &statusWriter{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(sw, r)

		if r.URL.Path == "/v1/health" {
			return
		}

		loggerFrom(r).Info(
			"request completed",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration_ms", time.Since(start).Milliseconds(),
			"bytes", sw.written,
			"role", requestRoleFrom(r),
		)
	})
}

func (app *application) secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")

		next.ServeHTTP(w, r)
	})
}

func (app *application) enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")

		origin := r.Header.Get("Origin")

		if origin != "" && app.config.origins != nil &&
			slices.Contains(app.config.origins, origin) {

			w.Header().Set("Access-Control-Allow-Origin", origin)

			if r.Method == http.MethodOptions &&
				r.Header.Get("Access-Control-Request-Method") != "" {

				w.Header().Set(
					"Access-Control-Allow-Methods",
					"GET, POST, PATCH, DELETE",
				)

				w.Header().Set(
					"Access-Control-Allow-Headers",
					"Authorization, Content-Type, X-Request-Id",
				)

				w.Header().Set("Access-Control-Max-Age", "600")

				w.WriteHeader(http.StatusNoContent)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
