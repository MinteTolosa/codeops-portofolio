package main

import (
	"errors"
	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
	"net/http"
)

func (app *application) health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}

func (app *application) listDishes(w http.ResponseWriter, r *http.Request) {
	dishes, err := app.dishes.All()
	if err != nil {
		app.logger.Println(err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	fastingOnly := r.URL.Query().Get("fasting") == "true"
	sortBy := r.URL.Query().Get("sort")

	dishes, err = menu.FilterAndSort(dishes, fastingOnly, sortBy)
	if errors.Is(err, menu.ErrInvalidSort) {
		writeError(w, http.StatusBadRequest, "invalid sort option")
		return
	}

	if err != nil {
		app.logger.Println(err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, dishes)
}

func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	dish, err := app.dishes.ByID(id)

	switch {
	case err == menu.ErrNotFound:
		writeError(w, http.StatusNotFound, "dish not found")
		return

	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal error")
		return

	default:
		writeJSON(w, http.StatusOK, dish)
	}
}
