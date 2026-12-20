package validator

import (
	"testing"
)

func TestPhoneRx(t *testing.T) {
	tests := []struct {
		name  string
		phone string
		valid bool
	}{
		// Accepted numbers
		{"valid 09 number", "0911223344", true},
		{"valid 07 number", "0711223344", true},
		{"another valid 09 number", "0912345678", true},
		{"another valid 07 number", "0798765432", true},
		{"valid 09 number with zeros", "0900000000", true},
		{"valid 07 number with zeros", "0700000000", true},

		// Rejected numbers
		{"missing first zero", "911223344", false},
		{"too many digits", "09112233445", false},
		{"invalid prefix", "0611223344", false},
		{"international format not normalised", "+251911223344", false},
		{"contains spaces", "0911 22 33 44", false},
		{"contains letters", "09abc12345", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PhoneRx.MatchString(tt.phone)

			if got != tt.valid {
				t.Errorf("PhoneRx.MatchString(%q) = %v, want %v",
					tt.phone, got, tt.valid)
			}
		})
	}
}

func TestMatches(t *testing.T) {
	if !Matches("0911223344", PhoneRx) {
		t.Error("Matches should accept a valid phone number")
	}

	if Matches("911223344", PhoneRx) {
		t.Error("Matches should reject an invalid phone number")
	}
}

func TestIn(t *testing.T) {
	areas := []string{"Bole", "Kazanchis", "Piassa"}

	if !In("Bole", areas...) {
		t.Error("In should accept an area that exists in the list")
	}

	if In("Adama", areas...) {
		t.Error("In should reject an area that does not exist in the list")
	}
}

func TestUnique(t *testing.T) {
	if !Unique([]string{"dish-1", "dish-2", "dish-3"}) {
		t.Error("Unique should accept a list without duplicates")
	}

	if Unique([]string{"dish-1", "dish-2", "dish-1"}) {
		t.Error("Unique should reject a list containing duplicates")
	}
}

func TestValidator(t *testing.T) {
	v := New()

	if !v.Valid() {
		t.Error("a new Validator should be valid")
	}

	v.Check(true, "phone", "must be valid")

	if !v.Valid() {
		t.Error("Check should not add an error when the condition is true")
	}

	v.Check(false, "area", "must be a served delivery area")

	if v.Valid() {
		t.Error("Check should add an error when the condition is false")
	}

	if got := v.Errors["area"]; got != "must be a served delivery area" {
		t.Errorf("unexpected area error: got %q", got)
	}
}

func TestAddErrorKeepsFirstError(t *testing.T) {
	v := New()

	v.AddError("phone", "first message")
	v.AddError("phone", "second message")

	if got := v.Errors["phone"]; got != "first message" {
		t.Errorf("AddError should keep the first message, got %q", got)
	}
}
