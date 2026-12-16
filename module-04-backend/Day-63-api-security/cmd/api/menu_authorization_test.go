package main

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
)

func TestCreateDish_HTTPAuthorization(t *testing.T) {
	f := newOrderHTTPFixture(t)

	tests := []struct {
		name       string
		token      string
		wantStatus int
	}{
		{"restaurant can create", f.tokens["restaurant-a"], http.StatusCreated},
		{"customer cannot create", f.tokens["customer-a"], http.StatusForbidden},
		{"courier cannot create", f.tokens["courier-a"], http.StatusForbidden},
		{"missing token", "", http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := f.request(
				http.MethodPost,
				"/v1/dishes",
				tt.token,
				`{"name":"Special Tibs","price_santim":45000,"is_fasting":false,"restaurant_id":"restaurant-b"}`,
			)

			if response.Code != tt.wantStatus {
				t.Fatalf(
					"got status %d, want %d; body: %s",
					response.Code,
					tt.wantStatus,
					response.Body.String(),
				)
			}

			if tt.wantStatus == http.StatusCreated {
				var result struct {
					Data menu.Dish `json:"data"`
				}

				if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
					t.Fatal(err)
				}

				if result.Data.RestaurantID != "restaurant-a" {
					t.Errorf(
						"restaurant ID = %q, want restaurant-a",
						result.Data.RestaurantID,
					)
				}
			}
		})
	}
}

func TestUpdateDish_HTTPOwnership(t *testing.T) {
	f := newOrderHTTPFixture(t)

	err := f.dishes.Create(menu.Dish{
		ID:           "restaurant-a-dish",
		Name:         "Special Tibs",
		PriceSantim:  45000,
		RestaurantID: "restaurant-a",
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		token      string
		path       string
		wantStatus int
	}{
		{
			name:       "owner can update",
			token:      f.tokens["restaurant-a"],
			path:       "/v1/dishes/restaurant-a-dish",
			wantStatus: http.StatusOK,
		},
		{
			name:       "another restaurant cannot update",
			token:      f.tokens["restaurant-b"],
			path:       "/v1/dishes/restaurant-a-dish",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "customer cannot update",
			token:      f.tokens["customer-a"],
			path:       "/v1/dishes/restaurant-a-dish",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "courier cannot update",
			token:      f.tokens["courier-a"],
			path:       "/v1/dishes/restaurant-a-dish",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "missing dish returns not found",
			token:      f.tokens["restaurant-a"],
			path:       "/v1/dishes/does-not-exist",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "missing token",
			path:       "/v1/dishes/restaurant-a-dish",
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := f.request(
				http.MethodPatch,
				tt.path,
				tt.token,
				`{"name":"Updated Tibs"}`,
			)

			if response.Code != tt.wantStatus {
				t.Fatalf(
					"got status %d, want %d; body: %s",
					response.Code,
					tt.wantStatus,
					response.Body.String(),
				)
			}
		})
	}
}
