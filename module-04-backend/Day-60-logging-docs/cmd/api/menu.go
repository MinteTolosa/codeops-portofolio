package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
)

// @Summary		List dishes
// @Description	Returns a paginated list of dishes, with optional fasting and sorting filters.
// @Tags			dishes
// @Produce		json
// @Param			page	query		int		false	"Page number"								default(1)	minimum(1)
// @Param			limit	query		int		false	"Number of dishes per page; maximum 100"	default(20)	minimum(1)	maximum(100)
// @Param			fasting	query		bool	false	"Filter by fasting status"
// @Param			sort	query		string	false	"Sort field"	Enums(name,price,-price)	default(name)
// @Success		200		{object}	DishListResponse
// @Success		304		"Not modified"
// @Failure		400		{object}	ErrorResponse
// @Failure		500		{object}	ErrorResponse
// @Router			/v1/dishes [get]
func (app *application) listDishes(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()

	page := 1

	if value := qs.Get("page"); value != "" {
		parsedPage, err := strconv.Atoi(value)
		if err != nil || parsedPage < 1 {
			app.badRequest(w, "page must be a positive integer")
			return
		}

		page = parsedPage
	}

	limit := 20

	if value := qs.Get("limit"); value != "" {
		parsedLimit, err := strconv.Atoi(value)
		if err != nil || parsedLimit < 1 {
			app.badRequest(w, "limit must be a positive integer")
			return
		}

		limit = parsedLimit
	}

	if limit > 100 {
		limit = 100
	}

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

	dishes, total, err := app.dishes.Page(query, page, limit)
	if err != nil {
		if errors.Is(err, menu.ErrInvalidSort) {
			app.badRequest(w, "invalid sort option")
			return
		}

		app.serverError(w, r, err)
		return
	}

	pages := (total + limit - 1) / limit

	meta := map[string]any{
		"page":  page,
		"limit": limit,
		"total": total,
		"pages": pages,
		"sort":  sortBy,
	}

	filters := map[string]any{}

	if fasting != nil {
		filters["fasting"] = *fasting
	}

	meta["filters"] = filters

	response := envelope{
		"data": dishes,
		"meta": meta,
	}

	writeJSONWithETag(w, r, http.StatusOK, response)
}

// @Summary		Get a dish
// @Description	Returns one dish using its ID.
// @Tags			dishes
// @Produce		json
// @Param			id	path		string	true	"Dish ID"
// @Success		200	{object}	DishResponse
// @Failure		404	{object}	ErrorResponse
// @Failure		500	{object}	ErrorResponse
// @Router			/v1/dishes/{id} [get]
func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	dish, err := app.dishes.ByID(id)

	switch {
	case errors.Is(err, menu.ErrNotFound):
		app.notFound(w, "dish not found")

	case err != nil:
		app.serverError(w, r, err)

	default:
		writeJSONWithETag(w, r, http.StatusOK, envelope{"data": dish})
	}
}
