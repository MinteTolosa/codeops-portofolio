package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
	"github.com/MinteTolosa/addis-eats-backend/internal/upload"
	"github.com/MinteTolosa/addis-eats-backend/internal/validator"
)

const (
	maxDishImageSize   = 5 << 20 // 5 MiB
	dishImageMemBudget = 2 << 20 // 2 MiB
)

// uploadDishImage replaces the image belonging to a dish.
//
// Only the restaurant that owns the dish can upload its image.
func (app *application) uploadDishImage(
	w http.ResponseWriter,
	r *http.Request,
) {
	if app.files == nil {
		app.serverError(w, r, errors.New("file storage is not configured"))
		return
	}

	// Step 1: Find the dish.
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "dish not found")
		return
	}

	dish, err := app.dishes.ByID(id)
	if err != nil {
		if errors.Is(err, menu.ErrNotFound) {
			app.notFound(w, "dish not found")
			return
		}

		app.serverError(w, r, err)
		return
	}

	// Step 2: Check ownership.
	// A restaurant must not change another restaurant's dish.
	if dish.RestaurantID != currentUser(r).ID {
		app.notFound(w, "dish not found")
		return
	}

	// Step 3: Limit the complete request size.
	r.Body = http.MaxBytesReader(w, r.Body, maxDishImageSize)

	// Step 4: Parse the multipart request.
	if err := r.ParseMultipartForm(dishImageMemBudget); err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			writeError(w, http.StatusRequestEntityTooLarge,
				"image upload exceeds the 5 MiB limit")
			return
		}

		app.badRequest(w, "invalid multipart upload")
		return
	}

	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	// Accept exactly one file, under the "image" field.
	if r.MultipartForm == nil ||
		len(r.MultipartForm.File) != 1 ||
		len(r.MultipartForm.File["image"]) != 1 {
		v := validator.New()
		v.AddError("image", "must upload exactly one image file")
		app.failedValidation(w, v.Errors)
		return
	}

	// Step 5: Retrieve the uploaded file.
	file, _, err := r.FormFile("image")
	if err != nil {
		v := validator.New()
		v.AddError("image", "must provide an image file")
		app.failedValidation(w, v.Errors)
		return
	}
	defer file.Close()

	// Step 6: Validate the actual image content.
	v := validator.New()

	imageInfo, err := upload.Validate(file, v)
	if err != nil {
		app.serverError(w, r, fmt.Errorf("validate uploaded image: %w", err))
		return
	}

	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	// Step 7: Save the new image.
	//
	// Validate resets the file reader to its beginning.
	// Therefore Save receives the complete image.
	if err := app.files.Save(r.Context(), imageInfo.Key, file); err != nil {
		app.serverError(w, r, fmt.Errorf("save uploaded image: %w", err))
		return
	}

	// Remember the old key so we can delete it after
	// the dish record has been updated successfully.
	oldImageKey := dish.ImageKey

	// Step 8: Update the dish metadata.
	dish.ImageKey = imageInfo.Key
	dish.ImageContentType = imageInfo.ContentType

	if err := app.dishes.Update(dish); err != nil {
		// The new file is no longer needed because the
		// dish record could not be updated.
		_ = app.files.Delete(context.Background(), imageInfo.Key)

		if errors.Is(err, menu.ErrNotFound) {
			app.notFound(w, "dish not found")
			return
		}

		app.serverError(w, r, fmt.Errorf("update dish image metadata: %w", err))
		return
	}

	// Step 9: Delete the old image only after the new
	// image and its metadata have been saved successfully.
	if oldImageKey != "" {
		if err := app.files.Delete(context.Background(), oldImageKey); err != nil {
			if app.logger != nil {
				app.logger.Error(
					"could not delete previous dish image",
					"dish_id", dish.ID,
					"image_key", oldImageKey,
					"err", err,
				)
			}
		}
	}

	// Step 10: Return the updated dish.
	writeJSON(w, http.StatusOK, envelope{
		"data": dish,
	})
}
