package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
)

func (app *application) serveDishImage(w http.ResponseWriter, r *http.Request) {
	if app.files == nil {
		app.serverError(w, r, errors.New("file storage is not configured"))
		return
	}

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

	if dish.ImageKey == "" || dish.ImageContentType == "" {
		app.notFound(w, "dish image not found")
		return
	}

	// Only serve the image formats accepted by our upload validator.
	switch dish.ImageContentType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		app.serverError(w, r, fmt.Errorf(
			"unsupported stored image content type: %s",
			dish.ImageContentType,
		))
		return
	}

	file, err := app.files.Open(r.Context(), dish.ImageKey)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			app.notFound(w, "dish image not found")
			return
		}

		app.serverError(w, r, fmt.Errorf("open dish image: %w", err))
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", dish.ImageContentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("Content-Disposition", "inline")

	w.WriteHeader(http.StatusOK)

	if _, err := io.Copy(w, file); err != nil {
		loggerFrom(r).Error(
			"failed to stream dish image",
			"dish_id", dish.ID,
			"err", err,
		)
	}
}
