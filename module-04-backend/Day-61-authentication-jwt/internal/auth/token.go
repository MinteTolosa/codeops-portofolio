package auth

import (
	"errors"
	"fmt"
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

func (s *Service) ParseAccessToken(rawToken string) (*AccessClaims, error) {
	claims := &AccessClaims{}

	token, err := jwt.ParseWithClaims(
		rawToken,
		claims,
		func(token *jwt.Token) (any, error) {
			return s.secret, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(Issuer),
		jwt.WithAudience(Audience),
		jwt.WithExpirationRequired(),
	)

	// if err != nil || token == nil || !token.Valid {
	// 	return nil, errors.New("invalid access token")
	// }
	if err != nil {
		return nil, fmt.Errorf("parse access token: %w", err)
	}

	if token == nil || !token.Valid {
		return nil, errors.New("invalid access token")
	}

	if claims.Subject == "" || claims.Role == "" {
		return nil, errors.New("invalid access token claims")
	}

	return claims, nil
}
