package user

import (
	"log/slog"
	"testing"
)

func TestSetPasswordAndPasswordMatches(t *testing.T) {
	var u User

	err := u.SetPassword("MySecret123!")
	if err != nil {
		t.Fatalf("SetPassword() error = %v", err)
	}

	if string(u.PasswordHash) == "MySecret123!" {
		t.Fatal("password was stored as plain text")
	}

	if !u.PasswordMatches("MySecret123!") {
		t.Fatal("correct password was rejected")
	}

	if u.PasswordMatches("WrongPassword") {
		t.Fatal("incorrect password was accepted")
	}
}

func TestSamePasswordProducesDifferentHashes(t *testing.T) {
	var first, second User

	if err := first.SetPassword("MySecret123!"); err != nil {
		t.Fatal(err)
	}

	if err := second.SetPassword("MySecret123!"); err != nil {
		t.Fatal(err)
	}

	if string(first.PasswordHash) == string(second.PasswordHash) {
		t.Fatal("expected different hashes because bcrypt uses unique salts")
	}
}

func TestSeedUsers(t *testing.T) {
	users, err := SeedUsers()
	if err != nil {
		t.Fatalf("SeedUsers() error = %v", err)
	}

	if len(users) != 3 {
		t.Fatalf("expected 3 users, got %d", len(users))
	}

	expectedRoles := []Role{
		RoleCustomer,
		RoleCourier,
		RoleRestaurant,
	}

	for i, u := range users {
		if u.Role != expectedRoles[i] {
			t.Errorf("user %d: expected role %q, got %q", i, expectedRoles[i], u.Role)
		}

		if !u.PasswordMatches("DemoPass123!") {
			t.Errorf("user %d: seeded password did not match", i)
		}
	}
}

func TestPhoneLogValueRedactsNumber(t *testing.T) {
	got := Phone("0911223344").LogValue().String()

	if got != slog.StringValue("******44").String() {
		t.Fatalf("unexpected redacted phone: %s", got)
	}
}
