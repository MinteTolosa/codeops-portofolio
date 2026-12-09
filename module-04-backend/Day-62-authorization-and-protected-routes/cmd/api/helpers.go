package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

type envelope map[string]any

func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	b, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "encoding failure", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(b)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, envelope{
		"error": map[string]any{
			"message": message,
		},
	})
}

func (app *application) notFound(w http.ResponseWriter, message string) {
	writeError(w, http.StatusNotFound, message)
}

func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	loggerFrom(r).Error(
		"server error",
		"err", err,
		"method", r.Method,
		"path", r.URL.Path,
		"trace", string(debug.Stack()),
	)

	writeError(w, http.StatusInternalServerError, "internal server error")
}

func (app *application) badRequest(w http.ResponseWriter, message string) {
	writeError(w, http.StatusBadRequest, message)
}

func (app *application) conflict(w http.ResponseWriter, message string) {
	writeError(w, http.StatusConflict, message)
}

var errInvalidID = errors.New("invalid id")

func readID(r *http.Request) (string, error) {
	id := r.PathValue("id")

	if id == "" || len(id) > 36 {
		return "", errInvalidID
	}

	for _, c := range id {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && c != '-' {
			return "", errInvalidID
		}
	}

	return id, nil
}

func readString(qs url.Values, key, defaultValue string) string {
	if value := qs.Get(key); value != "" {
		return value
	}

	return defaultValue
}

func readBool(qs url.Values, key string) (bool, bool) {
	value := qs.Get(key)

	if value == "" {
		return false, false
	}

	result, err := strconv.ParseBool(value)
	return result, err == nil
}

func readSort(qs url.Values, allowed []string, defaultValue string) (string, bool) {
	value := readString(qs, "sort", defaultValue)
	return value, slices.Contains(allowed, value)
}

func writeJSONWithETag(w http.ResponseWriter, r *http.Request, status int, data any) {
	body, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "encoding failure", http.StatusInternalServerError)
		return
	}

	hash := sha256.Sum256(body)
	etag := `"` + hex.EncodeToString(hash[:]) + `"`

	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Header().Set("ETag", etag)

	if matches := r.Header.Get("If-None-Match"); matches != "" {
		for _, value := range strings.Split(matches, ",") {
			if strings.TrimSpace(value) == etag || strings.TrimSpace(value) == "*" {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(body)
}
