package auth

import (
	"testing"
	"time"

	"github.com/MinteTolosa/addis-eats-backend/internal/user"
	"github.com/golang-jwt/jwt/v5"
)

func TestNewAccessToken(t *testing.T) {
	secret := []byte("test-secret-for-addis-eats")

	tokenString, err := NewAccessToken(
		"u-almaz",
		user.RoleCustomer,
		secret,
	)
	if err != nil {
		t.Fatalf("NewAccessToken() error = %v", err)
	}

	claims := &AccessClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			return secret, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(Issuer),
		jwt.WithAudience(Audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		t.Fatalf("ParseWithClaims() error = %v", err)
	}

	if !token.Valid {
		t.Fatal("expected token to be valid")
	}

	if claims.Subject != "u-almaz" {
		t.Errorf("expected subject u-almaz, got %s", claims.Subject)
	}

	if claims.Role != user.RoleCustomer {
		t.Errorf("expected customer role, got %s", claims.Role)
	}

	if claims.Issuer != Issuer {
		t.Errorf("expected issuer %s, got %s", Issuer, claims.Issuer)
	}

	if len(claims.Audience) != 1 || claims.Audience[0] != Audience {
		t.Errorf("unexpected audience: %v", claims.Audience)
	}

	if claims.ExpiresAt == nil {
		t.Fatal("expected expiration claim")
	}

	expectedExpiry := time.Now().Add(AccessTokenTTL)
	if claims.ExpiresAt.Time.Before(expectedExpiry.Add(-time.Minute)) ||
		claims.ExpiresAt.Time.After(expectedExpiry.Add(time.Minute)) {
		t.Errorf("unexpected expiration: %v", claims.ExpiresAt.Time)
	}
}

func TestNewAccessTokenRejectsEmptyInputs(t *testing.T) {
	tests := []struct {
		name   string
		userID string
		role   user.Role
		secret []byte
	}{
		{
			name:   "empty user ID",
			userID: "",
			role:   user.RoleCustomer,
			secret: []byte("secret"),
		},
		{
			name:   "empty role",
			userID: "u-almaz",
			role:   "",
			secret: []byte("secret"),
		},
		{
			name:   "empty secret",
			userID: "u-almaz",
			role:   user.RoleCustomer,
			secret: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewAccessToken(tt.userID, tt.role, tt.secret)
			if err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestNewAccessTokenRejectsWrongSecret(t *testing.T) {
	tokenString, err := NewAccessToken(
		"u-almaz",
		user.RoleCustomer,
		[]byte("correct-secret"),
	)
	if err != nil {
		t.Fatal(err)
	}

	claims := &AccessClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			return []byte("wrong-secret"), nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
	)

	if err == nil || token.Valid {
		t.Fatal("expected token verification to fail with wrong secret")
	}
}
