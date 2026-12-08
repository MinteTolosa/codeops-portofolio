package auth

import (
	"errors"
	"testing"

	"github.com/MinteTolosa/addis-eats-backend/internal/user"
)

func TestRefreshTokenRotation(t *testing.T) {
	store := NewRefreshStore()

	oldToken, err := store.Create("u-almaz", user.RoleCustomer)
	if err != nil {
		t.Fatal(err)
	}

	newToken, userID, role, err := store.Rotate(oldToken)
	if err != nil {
		t.Fatalf("first rotation failed: %v", err)
	}

	if userID != "u-almaz" {
		t.Errorf("got user ID %q, want u-almaz", userID)
	}

	if role != user.RoleCustomer {
		t.Errorf("got role %q, want %q", role, user.RoleCustomer)
	}

	if newToken == oldToken {
		t.Error("new refresh token must differ from old token")
	}

	// The old token not work a second time.
	_, _, _, err = store.Rotate(oldToken)
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Errorf("old token should be rejected, got: %v", err)
	}

	// The replacement token work.
	_, _, _, err = store.Rotate(newToken)
	if err != nil {
		t.Errorf("new token should work, got: %v", err)
	}
}
