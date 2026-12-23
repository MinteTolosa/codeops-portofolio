package upload

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/MinteTolosa/addis-eats-backend/internal/validator"
)

func makePNG(t *testing.T, width, height int) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})

	var buf bytes.Buffer

	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode() error = %v", err)
	}

	return buf.Bytes()
}

func TestValidateAcceptsPNG(t *testing.T) {
	data := makePNG(t, 100, 80)

	reader := bytes.NewReader(data)
	v := validator.New()

	got, err := Validate(reader, v)
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}

	if !v.Valid() {
		t.Fatalf("unexpected validation errors: %v", v.Errors)
	}

	if got.ContentType != "image/png" {
		t.Errorf("ContentType = %q, want image/png", got.ContentType)
	}

	if got.Width != 100 || got.Height != 80 {
		t.Errorf(
			"dimensions = %dx%d, want 100x80",
			got.Width,
			got.Height,
		)
	}

	if !strings.HasSuffix(got.Key, ".png") {
		t.Errorf("Key = %q, want .png extension", got.Key)
	}

	// The reader must be reset to the beginning.
	if reader.Len() != len(data) {
		t.Errorf(
			"reader has %d bytes remaining, want %d",
			reader.Len(),
			len(data),
		)
	}
}

func TestValidateRejectsNonImage(t *testing.T) {
	data := []byte("<script>alert('hello')</script>")

	reader := bytes.NewReader(data)
	v := validator.New()

	_, err := Validate(reader, v)
	if err != nil {
		t.Fatalf("Validate() unexpected error = %v", err)
	}

	if v.Valid() {
		t.Fatal("expected non-image content to be rejected")
	}

	if _, ok := v.Errors["image"]; !ok {
		t.Fatalf("expected image validation error, got %v", v.Errors)
	}
}

func TestValidateRejectsEmptyFile(t *testing.T) {
	reader := bytes.NewReader(nil)
	v := validator.New()

	_, err := Validate(reader, v)
	if err != nil {
		t.Fatalf("Validate() unexpected error = %v", err)
	}

	if v.Valid() {
		t.Fatal("expected empty file to be rejected")
	}
}

func TestValidateRejectsOversizedDimensions(t *testing.T) {
	data := makePNG(t, 4001, 100)

	reader := bytes.NewReader(data)
	v := validator.New()

	_, err := Validate(reader, v)
	if err != nil {
		t.Fatalf("Validate() unexpected error = %v", err)
	}

	if v.Valid() {
		t.Fatal("expected oversized dimensions to be rejected")
	}
}

func TestValidateRejectsInvalidImageData(t *testing.T) {
	// PNG signature followed by invalid image data.
	data := []byte{
		0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x01, 0x02, 0x03,
	}

	reader := bytes.NewReader(data)
	v := validator.New()

	_, err := Validate(reader, v)
	if err != nil {
		t.Fatalf("Validate() unexpected error = %v", err)
	}

	if v.Valid() {
		t.Fatal("expected invalid image data to be rejected")
	}
}

func TestValidateGeneratesUniqueKeys(t *testing.T) {
	first, err := newKey(".jpg")
	if err != nil {
		t.Fatalf("first newKey() error = %v", err)
	}

	second, err := newKey(".jpg")
	if err != nil {
		t.Fatalf("second newKey() error = %v", err)
	}

	if first == second {
		t.Fatal("expected unique keys, got identical keys")
	}

	if !strings.HasSuffix(first, ".jpg") {
		t.Errorf("first key = %q, want .jpg", first)
	}
}

func TestValidateRequiresValidator(t *testing.T) {
	reader := bytes.NewReader(makePNG(t, 10, 10))

	_, err := Validate(reader, nil)
	if !errors.Is(err, errors.New("validator is nil")) &&
		(err == nil || err.Error() != "validator is nil") {
		t.Fatalf("expected validator nil error, got %v", err)
	}
}
