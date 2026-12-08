package main

import (
	"testing"

	"github.com/MinteTolosa/addis-eats-backend/internal/validator"
)

func TestPhoneNormalisationAndValidation(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		want      string
		wantValid bool
	}{
		{"local number", "0911223344", "0911223344", true},
		{"international plus format", "+251911223344", "0911223344", true},
		{"international format", "251911223344", "0911223344", true},
		{"number with spaces", "0911 22 33 44", "0911223344", true},
		{"missing leading zero", "911223344", "911223344", false},
		{"too many digits", "09112233445", "09112233445", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := createOrderRequest{
				Area:    "Bole",
				Phone:   tt.input,
				DishIDs: []string{"dish-1"},
			}

			req.Normalise()

			if req.Phone != tt.want {
				t.Errorf("Normalise() = %q, want %q", req.Phone, tt.want)
			}

			v := validator.New()
			req.Validate(v)

			if v.Valid() != tt.wantValid {
				t.Errorf("validation result = %v, want %v; errors: %v",
					v.Valid(), tt.wantValid, v.Errors)
			}
		})
	}
}
