package storage

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveOpenAndDelete(t *testing.T) {
	store := NewLocal(t.TempDir())
	ctx := context.Background()

	key := "7f3a9c21.jpg"
	content := "This is a test image."

	// Save the file.
	if err := store.Save(ctx, key, strings.NewReader(content)); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Confirm the file is in the expected shard directory.
	full, err := store.pathFor(key)
	if err != nil {
		t.Fatalf("pathFor() error = %v", err)
	}

	if filepath.Base(filepath.Dir(full)) != "7f" {
		t.Fatalf("expected shard directory 7f, got %s", filepath.Base(filepath.Dir(full)))
	}

	// Open and read the file.
	file, err := store.Open(ctx, key)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	got, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}

	if err := file.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	if string(got) != content {
		t.Fatalf("file content = %q, want %q", string(got), content)
	}

	// Delete the file.
	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Confirm that the file no longer exists.
	if _, err := os.Stat(full); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected file to be deleted, stat error = %v", err)
	}
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) {
	return 0, errors.New("simulated upload failure")
}

func TestFailedSaveDoesNotCreateFinalFile(t *testing.T) {
	store := NewLocal(t.TempDir())
	ctx := context.Background()

	key := "ab123456.jpg"

	// The reader sends partial data, then fails.
	reader := io.MultiReader(
		strings.NewReader("partial image data"),
		errorReader{},
	)

	err := store.Save(ctx, key, reader)
	if err == nil {
		t.Fatal("expected Save() to fail")
	}

	full, pathErr := store.pathFor(key)
	if pathErr != nil {
		t.Fatalf("pathFor() error = %v", pathErr)
	}

	// The final path must not exist after a failed upload.
	if _, statErr := os.Stat(full); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("expected no final file after failed save, stat error = %v", statErr)
	}
}

func TestRejectsUnsafeKeys(t *testing.T) {
	store := NewLocal(t.TempDir())

	unsafeKeys := []string{
		"",
		"a",
		"../secret.txt",
		"..secret",
		"folder/file.jpg",
		`folder\file.jpg`,
		"image name.jpg",
	}

	for _, key := range unsafeKeys {
		t.Run(key, func(t *testing.T) {
			if _, err := store.pathFor(key); err == nil {
				t.Fatalf("expected key %q to be rejected", key)
			}
		})
	}
}

func TestDeleteMissingFileSucceeds(t *testing.T) {
	store := NewLocal(t.TempDir())

	if err := store.Delete(context.Background(), "ab123456.jpg"); err != nil {
		t.Fatalf("Delete() of missing file returned error: %v", err)
	}
}

func TestSaveWithCancelledContext(t *testing.T) {
	store := NewLocal(t.TempDir())

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := store.Save(ctx, "ab123456.jpg", strings.NewReader("image"))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
