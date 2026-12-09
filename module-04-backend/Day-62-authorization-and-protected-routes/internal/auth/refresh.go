package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"sync"
	"time"

	"github.com/MinteTolosa/addis-eats-backend/internal/user"
)

const RefreshTokenTTL = 7 * 24 * time.Hour

var (
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrRefreshTokenExpired = errors.New("refresh token expired")
)

type refreshRecord struct {
	UserID    string
	Role      user.Role
	ExpiresAt time.Time
}

type RefreshStore struct {
	mu      sync.Mutex
	records map[[32]byte]refreshRecord
}

func NewRefreshStore() *RefreshStore {
	return &RefreshStore{
		records: make(map[[32]byte]refreshRecord),
	}
}

func generateRefreshToken() (string, error) {
	randomBytes := make([]byte, 32)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(randomBytes), nil
}

func hashRefreshToken(token string) [32]byte {
	return sha256.Sum256([]byte(token))
}

func (s *RefreshStore) Create(userID string, role user.Role) (string, error) {
	token, err := generateRefreshToken()
	if err != nil {
		return "", err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.records[hashRefreshToken(token)] = refreshRecord{
		UserID:    userID,
		Role:      role,
		ExpiresAt: time.Now().Add(RefreshTokenTTL),
	}

	return token, nil
}

func (s *RefreshStore) Rotate(token string) (string, string, user.Role, error) {
	hash := hashRefreshToken(token)

	s.mu.Lock()
	defer s.mu.Unlock()

	record, exists := s.records[hash]
	if !exists {
		return "", "", "", ErrInvalidRefreshToken
	}

	if time.Now().After(record.ExpiresAt) {
		delete(s.records, hash)
		return "", "", "", ErrRefreshTokenExpired
	}

	newToken, err := generateRefreshToken()
	if err != nil {
		return "", "", "", err
	}

	delete(s.records, hash)

	s.records[hashRefreshToken(newToken)] = refreshRecord{
		UserID:    record.UserID,
		Role:      record.Role,
		ExpiresAt: time.Now().Add(RefreshTokenTTL),
	}

	return newToken, record.UserID, record.Role, nil
}
