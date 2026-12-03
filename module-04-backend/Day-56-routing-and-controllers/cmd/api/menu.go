package main

import (
	"errors"
	"net/http"

	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
)

func (app *application) listDishes(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()

	var fasting *bool

	if qs.Has("fasting") {
		value, ok := readBool(qs, "fasting")
		if !ok {
			app.badRequest(w, "fasting must be true or false")
			return
		}
		fasting = &value
	}

	sortBy, valid := readSort(qs, menu.SortFields, "name")
	if !valid {
		app.badRequest(w, "unknown sort: "+sortBy)
		return
	}

	query := menu.Query{
		Fasting: fasting,
		Sort:    sortBy,
	}

	dishes, err := app.dishes.All()
	if err != nil {
		app.serverError(w, err)
		return
	}

	dishes, err = menu.FilterAndSort(dishes, query)
	if err != nil {
		app.serverError(w, err)
		return
	}

	meta := map[string]any{
		"count": len(dishes),
		"sort":  sortBy,
	}

	filters := map[string]any{}
	if fasting != nil {
		filters["fasting"] = *fasting
	}

	meta["filters"] = filters

	writeJSON(w, http.StatusOK, envelope{
		"data": dishes,
		"meta": meta,
	})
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
