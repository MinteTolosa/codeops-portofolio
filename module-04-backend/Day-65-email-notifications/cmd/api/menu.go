package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
)

type dishResponse struct {
	menu.Dish
	ImageURL string `json:"image_url,omitempty"`
}

func newDishResponse(dish menu.Dish) dishResponse {
	response := dishResponse{
		Dish: dish,
	}

	if dish.ImageKey != "" {
		response.ImageURL = "/v1/dishes/" + dish.ID + "/image"
	}

	return response
}

func newDishResponses(dishes []menu.Dish) []dishResponse {
	responses := make([]dishResponse, 0, len(dishes))

	for _, dish := range dishes {
		responses = append(responses, newDishResponse(dish))
	}

	return responses
}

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
		"data": newDishResponses(dishes),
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
		writeJSONWithETag(w, r, http.StatusOK, envelope{"data": newDishResponse(dish)})
	}
}

// @Summary Create a dish
// @Description Creates a dish belonging to the authenticated restaurant.
// @Tags dishes
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 201 {object} DishResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /v1/dishes [post]
func (app *application) createDish(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name        string `json:"name"`
		PriceSantim int    `json:"price_santim"`
		IsFasting   bool   `json:"is_fasting"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		app.badRequest(w, "invalid dish data")
		return
	}

	input.Name = strings.TrimSpace(input.Name)

	if input.Name == "" || input.PriceSantim <= 0 {
		app.badRequest(w, "name and a positive price are required")
		return
	}

	dish := menu.Dish{
		ID:           newID(),
		Name:         input.Name,
		PriceSantim:  input.PriceSantim,
		IsFasting:    input.IsFasting,
		RestaurantID: currentUser(r).ID,
	}

	if err := app.dishes.Create(dish); err != nil {
		if errors.Is(err, menu.ErrAlreadyExists) {
			app.serverError(w, r, err)
			return
		}

		app.serverError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, envelope{"data": dish})
}

// @Summary Update a dish
// @Description Updates a dish belonging to the authenticated restaurant.
// @Tags dishes
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Dish ID"
// @Success 200 {object} DishResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /v1/dishes/{id} [patch]
func (app *application) updateDish(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	dish, err := app.dishes.ByID(id)
	if err != nil {
		if errors.Is(err, menu.ErrNotFound) {
			app.notFound(w, "dish not found")
			return
		}

		app.serverError(w, r, err)
		return
	}

	// Object-level authorization: only the owning restaurant can edit.
	if dish.RestaurantID != currentUser(r).ID {
		app.notFound(w, "dish not found")
		return
	}

	var input struct {
		Name        *string `json:"name"`
		PriceSantim *int    `json:"price_santim"`
		IsFasting   *bool   `json:"is_fasting"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		app.badRequest(w, "invalid dish data")
		return
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			app.badRequest(w, "name cannot be empty")
			return
		}
		dish.Name = name
	}

	if input.PriceSantim != nil {
		if *input.PriceSantim <= 0 {
			app.badRequest(w, "price must be positive")
			return
		}
		dish.PriceSantim = *input.PriceSantim
	}

	if input.IsFasting != nil {
		dish.IsFasting = *input.IsFasting
	}

	if err := app.dishes.Update(dish); err != nil {
		if errors.Is(err, menu.ErrNotFound) {
			app.notFound(w, "dish not found")
			return
		}

		app.serverError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{"data": dish})
}
