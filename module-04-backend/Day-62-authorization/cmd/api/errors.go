package main

import (
	"errors"
	"net/http"

	"github.com/MinteTolosa/addis-eats-backend/internal/delivery"
	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
	"github.com/MinteTolosa/addis-eats-backend/internal/order"
	"github.com/MinteTolosa/addis-eats-backend/internal/validator"
)

func (app *application) failedValidation(
	w http.ResponseWriter,
	fields map[string]string,
) {
	writeJSON(w, http.StatusUnprocessableEntity,
		envelope{
			"error": map[string]any{
				"message": "the request was not valid",
				"fields":  fields,
			},
		},
	)
}

func (app *application) forbidden(w http.ResponseWriter) {
	writeJSON(w, http.StatusForbidden, envelope{
		"error": map[string]string{
			"message": "you do not have permission to access this resource",
		},
	})
}

func (app *application) handleError(w http.ResponseWriter, r *http.Request, err error) {
	var vErr *validator.Error

	switch {
	case errors.As(err, &vErr):
		app.failedValidation(w, vErr.Fields)

	case errors.Is(err, delivery.ErrUnservedArea):
		app.failedValidation(w, map[string]string{
			"area": "must be a served delivery area",
		})

	case errors.Is(err, menu.ErrNotFound):
		app.notFound(w, "resource not found")

	case errors.Is(err, order.ErrNotFound):
		app.notFound(w, "the requested resource was not found")

	case errors.Is(err, order.ErrInvalidTransition):
		app.conflict(w, "that transition is not allowed")

	default:
		app.serverError(w, r, err)
	}
}
