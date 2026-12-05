package main

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
	"github.com/MinteTolosa/addis-eats-backend/internal/order"
)

type createOrderRequest struct {
	Area    string   `json:"area"`
	Phone   string   `json:"phone"`
	DishIDs []string `json:"dish_ids"`
}

type updateOrderRequest struct {
	Status *string `json:"status"`
}

func (app *application) showOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "the requested resource was not found")
		return
	}

	o, err := app.orders.ByID(id)
	if errors.Is(err, order.ErrNotFound) {
		app.notFound(w, "the requested resource was not found")
		return
	}

	if err != nil {
		app.serverError(w, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": o})
}

func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in createOrderRequest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	if len(in.DishIDs) == 0 {
		app.badRequest(w, "dish_ids must not be empty")
		return
	}

	items := make([]menu.Dish, 0, len(in.DishIDs))

	for _, id := range in.DishIDs {
		d, err := app.dishes.ByID(id)

		if errors.Is(err, menu.ErrNotFound) {
			app.badRequest(w, "unknown dish "+id)
			return
		} else if err != nil {
			app.serverError(w, err)
			return
		}

		items = append(items, d)
	}

	o := order.New(in.Area, in.Phone, items)

	if _, err := o.TotalSantim(); err != nil {
		app.badRequest(w, err.Error())
		return
	}

	if err := app.orders.Create(&o); err != nil {
		app.serverError(w, err)
		return
	}

	w.Header().Set("Location", "/v1/orders/"+o.ID)
	writeJSON(w, http.StatusOK, envelope{"data": o})
}

func (app *application) updateOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "the requested resource was not found")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in updateOrderRequest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	if in.Status == nil {
		app.badRequest(w, "status is required")
		return
	}

	newStatus, err := order.ParseStatus(*in.Status)
	if err != nil {
		app.badRequest(w, "invalid order status")
		return
	}

	updatedOrder, err := app.orders.UpdateStatus(id, newStatus)

	switch {
	case errors.Is(err, order.ErrNotFound):
		app.notFound(w, "the requested resource was not found")

	case errors.Is(err, order.ErrInvalidTransition):
		writeError(w, http.StatusConflict, "invalid order status transition")

	case err != nil:
		app.serverError(w, err)

	default:
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, envelope{"data": updatedOrder})
	}
}
