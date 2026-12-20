package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/MinteTolosa/addis-eats-backend/internal/auth"
	"github.com/MinteTolosa/addis-eats-backend/internal/user"
)

type LoginRequest struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type LoginTokenData struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

type LoginResponse struct {
	Data LoginTokenData `json:"data"`
}

// @Summary Login
// @Description Authenticates a user and returns a JWT access token.
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} LoginResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /v1/auth/login [post]
func (app *application) login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in LoginRequest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	phone := normaliseLoginPhone(in.Phone)

	accessToken, refreshToken, err :=
		app.authService.LoginWithRefresh(user.Phone(phone), in.Password)

	if err != nil {
		writeJSON(w, http.StatusUnauthorized, envelope{
			"error": "invalid phone or password",
		})
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": LoginTokenData{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			TokenType:    "Bearer",
			ExpiresIn:    int(auth.AccessTokenTTL.Seconds()),
		},
	})
}

func normaliseLoginPhone(phone string) string {
	phone = strings.NewReplacer(" ", "", "-", "").Replace(phone)

	if strings.HasPrefix(phone, "+251") {
		phone = "0" + strings.TrimPrefix(phone, "+251")
	} else if strings.HasPrefix(phone, "251") {
		phone = "0" + strings.TrimPrefix(phone, "251")
	}

	return phone
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// @Summary Refresh authentication tokens
// @Description Exchanges a refresh token for a new access and refresh token pair.
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body RefreshRequest true "Refresh token"
// @Success 200 {object} LoginResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /v1/auth/refresh [post]
func (app *application) refresh(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in RefreshRequest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	if in.RefreshToken == "" {
		app.badRequest(w, "refresh_token is required")
		return
	}

	accessToken, refreshToken, err :=
		app.authService.Refresh(in.RefreshToken)

	if err != nil {
		writeJSON(w, http.StatusUnauthorized, envelope{
			"error": "invalid or expired refresh token",
		})
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": LoginTokenData{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			TokenType:    "Bearer",
			ExpiresIn:    int(auth.AccessTokenTTL.Seconds()),
		},
	})
}
