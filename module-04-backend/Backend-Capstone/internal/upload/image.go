package upload

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	_ "golang.org/x/image/webp"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"

	"github.com/MinteTolosa/addis-eats-backend/internal/validator"
)

const (
	maxImageDimension = 4000
)

var allowedTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

type Image struct {
	Key         string
	ContentType string
	Width       int
	Height      int
}

func Validate(
	file io.ReadSeeker,
	v *validator.Validator,
) (Image, error) {
	if file == nil {
		return Image{}, errors.New("image file is nil")
	}

	if v == nil {
		return Image{}, errors.New("validator is nil")
	}

	sample := make([]byte, 512)

	n, err := io.ReadFull(file, sample)
	if err != nil &&
		!errors.Is(err, io.EOF) &&
		!errors.Is(err, io.ErrUnexpectedEOF) {
		return Image{}, fmt.Errorf("read image header: %w", err)
	}

	if n == 0 {
		v.AddError("image", "must be a valid image")
		return Image{}, nil
	}

	contentType := http.DetectContentType(sample[:n])

	extension, ok := allowedTypes[contentType]
	if !ok {
		v.AddError("image", "must be a JPEG, PNG or WebP image")
		return Image{}, nil
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return Image{}, fmt.Errorf("rewind uploaded image: %w", err)
	}

	config, format, err := image.DecodeConfig(file)
	if err != nil {
		v.AddError("image", "must contain a valid image")
		return Image{}, nil
	}

	expectedFormat := map[string]string{
		"image/jpeg": "jpeg",
		"image/png":  "png",
		"image/webp": "webp",
	}

	if format != expectedFormat[contentType] {
		v.AddError("image", "image content does not match its file type")
		return Image{}, nil
	}

	if config.Width <= 0 ||
		config.Height <= 0 ||
		config.Width > maxImageDimension ||
		config.Height > maxImageDimension {
		v.AddError(
			"image",
			"image dimensions must not exceed 4000 x 4000 pixels",
		)
		return Image{}, nil
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return Image{}, fmt.Errorf("rewind uploaded image: %w", err)
	}

	key, err := newKey(extension)
	if err != nil {
		return Image{}, fmt.Errorf("generate image key: %w", err)
	}

	return Image{
		Key:         key,
		ContentType: contentType,
		Width:       config.Width,
		Height:      config.Height,
	}, nil
}

func newKey(extension string) (string, error) {
	var randomBytes [16]byte

	if _, err := rand.Read(randomBytes[:]); err != nil {
		return "", err
	}

	return hex.EncodeToString(randomBytes[:]) + extension, nil
}
