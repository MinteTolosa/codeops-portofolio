package auth

import (
	"errors"
	"time"

	"github.com/MinteTolosa/addis-eats-backend/internal/user"
	"github.com/golang-jwt/jwt/v5"
)

const (
	Issuer         = "addis-eats-api"
	Audience       = "addis-eats-clients"
	AccessTokenTTL = 15 * time.Minute
)

type AccessClaims struct {
	Role user.Role `json:"role"`
	jwt.RegisteredClaims
}

func NewAccessToken(
	userID string,
	role user.Role,
	secret []byte,
) (string, error) {
	if userID == "" {
		return "", errors.New("user ID cannot be empty")
	}

	if role == "" {
		return "", errors.New("user role cannot be empty")
	}

	if len(secret) == 0 {
		return "", errors.New("JWT secret cannot be empty")
	}

	now := time.Now().UTC()

	claims := AccessClaims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    Issuer,
			Subject:   userID,
			Audience:  jwt.ClaimStrings{Audience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(AccessTokenTTL)),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(secret)
}
