package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Store interface {
	Save(ctx context.Context, key string, r io.Reader) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

type LocalStore struct {
	dir string
}

func NewLocal(dir string) *LocalStore {
	return &LocalStore{dir: dir}
}

func (s *LocalStore) pathFor(key string) (string, error) {
	if err := validateKey(key); err != nil {
		return "", err
	}

	root, err := filepath.Abs(s.dir)
	if err != nil {
		return "", fmt.Errorf("resolve storage directory: %w", err)
	}

	full := filepath.Join(root, key[:2], key)

	rel, err := filepath.Rel(root, full)
	if err != nil {
		return "", fmt.Errorf("check storage path: %w", err)
	}

	if rel == ".." ||
		strings.HasPrefix(rel, ".."+string(os.PathSeparator)) ||
		filepath.IsAbs(rel) {
		return "", errors.New("unsafe storage path")
	}

	return full, nil
}

func validateKey(key string) error {
	if len(key) < 3 {
		return errors.New("invalid storage key")
	}

	for i, char := range key {
		allowed := (char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '.' ||
			char == '_' ||
			char == '-'

		if !allowed {
			return errors.New("invalid storage key")
		}

		if i == 0 && !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9')) {
			return errors.New("invalid storage key")
		}
	}

	if key[:2] == ".." {
		return errors.New("invalid storage key")
	}

	return nil
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}

	return r.r.Read(p)
}

func (s *LocalStore) Save(
	ctx context.Context,
	key string,
	r io.Reader,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	full, err := s.pathFor(key)
	if err != nil {
		return err
	}

	dir := filepath.Dir(full)

	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create storage directory: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return fmt.Errorf("create temporary upload: %w", err)
	}

	tmpName := tmp.Name()

	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}()

	if _, err := io.Copy(tmp, contextReader{ctx: ctx, r: r}); err != nil {
		return fmt.Errorf("write temporary upload: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("sync temporary upload: %w", err)
	}

	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temporary upload: %w", err)
	}

	if err := os.Rename(tmpName, full); err != nil {
		return fmt.Errorf("finish upload: %w", err)
	}

	return nil
}

func (s *LocalStore) Open(
	ctx context.Context,
	key string,
) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	full, err := s.pathFor(key)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(full)
	if err != nil {
		return nil, err
	}

	return file, nil
}

func (s *LocalStore) Delete(
	ctx context.Context,
	key string,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	full, err := s.pathFor(key)
	if err != nil {
		return err
	}

	err = os.Remove(full)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("delete stored file: %w", err)
	}

	return nil
}

var _ Store = (*LocalStore)(nil)
