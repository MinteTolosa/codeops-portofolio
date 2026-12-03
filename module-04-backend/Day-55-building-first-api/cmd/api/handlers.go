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
		app.serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{"data": dishes})
}

func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	dish, err := app.dishes.ByID(id)

	switch {
	case errors.Is(err, menu.ErrNotFound):
		app.notFound(w, "dish not found")

	case err != nil:
		app.serverError(w, err)

	default:
		writeJSON(w, http.StatusOK, envelope{"data": dish})
	}
}
