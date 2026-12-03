package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"unicode"
)

type envelope map[string]any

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

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{
		"error": msg,
	})
}

func (app *application) notFound(w http.ResponseWriter, message string) {
	writeError(w, http.StatusNotFound, message)
}

func (app *application) serverError(w http.ResponseWriter, err error) {
	app.logger.Println(err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func (app *application) badRequest(w http.ResponseWriter, message string) {
	writeError(w, http.StatusBadRequest, message)
}

var errInvalidID = errors.New("invalid id")

func readID(r *http.Request) (string, error) {
	id := r.PathValue("id")

	if id == "" || len(id) > 32 {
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
