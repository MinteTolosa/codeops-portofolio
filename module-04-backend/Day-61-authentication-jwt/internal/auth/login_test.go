package auth

import (
	"errors"
	"testing"

	"github.com/MinteTolosa/addis-eats-backend/internal/user"
)

func TestLoginSuccess(t *testing.T) {
	users, err := user.SeedUsers()
	if err != nil {
		t.Fatal(err)
	}

	store := user.NewStore(users)

	service, err := NewService(
		store,
		[]byte("test-secret-for-addis-eats"),
	)
	if err != nil {
		t.Fatal(err)
	}

	token, err := service.Login(
		user.Phone("0911000001"),
		"DemoPass123!",
	)
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}

	if token == "" {
		t.Fatal("expected an access token")
	}
}

func TestLoginFailuresAreIdentical(t *testing.T) {
	users, err := user.SeedUsers()
	if err != nil {
		t.Fatal(err)
	}

	store := user.NewStore(users)

	service, err := NewService(
		store,
		[]byte("test-secret-for-addis-eats"),
	)
	if err != nil {
		t.Fatal(err)
	}

	// Unknown phone number.
	_, unknownPhoneErr := service.Login(
		user.Phone("0999999999"),
		"SomePassword123!",
	)

	// Existing phone number with incorrect password.
	_, wrongPasswordErr := service.Login(
		user.Phone("0911000001"),
		"WrongPassword123!",
	)

	if !errors.Is(unknownPhoneErr, ErrInvalidCredentials) {
		t.Fatalf("unexpected unknown-phone error: %v", unknownPhoneErr)
	}

	if !errors.Is(wrongPasswordErr, ErrInvalidCredentials) {
		t.Fatalf("unexpected wrong-password error: %v", wrongPasswordErr)
	}

	if unknownPhoneErr.Error() != wrongPasswordErr.Error() {
		t.Fatal("login failures should have identical error messages")
	}
}

func TestNewServiceRejectsMissingDependencies(t *testing.T) {
	if _, err := NewService(nil, []byte("secret")); err == nil {
		t.Fatal("expected error for nil user store")
	}

	store := user.NewStore(nil)

	if _, err := NewService(store, nil); err == nil {
		t.Fatal("expected error for empty JWT secret")
	}
}
