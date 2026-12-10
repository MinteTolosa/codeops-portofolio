package main

import (
	"context"
	"net/http"
	"strings"

	"github.com/MinteTolosa/addis-eats-backend/internal/user"
)

type authenticatedUser struct {
	ID   string
	Role user.Role
}

type authenticatedUserKey struct{}

func currentUser(r *http.Request) authenticatedUser {
	u, _ := r.Context().Value(authenticatedUserKey{}).(authenticatedUser)
	return u
}

func (app *application) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Add("Vary", "Authorization")

		header := r.Header.Get("Authorization")
		parts := strings.Fields(header)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeJSON(w, http.StatusUnauthorized, envelope{
				"error": "authentication required",
			})
			return
		}

		// claims, err := app.authService.ParseAccessToken(parts[1])
		// if err != nil {
		// 	writeJSON(w, http.StatusUnauthorized, envelope{"error": "invalid or expired access token"})
		// 	return
		// }
		claims, err := app.authService.ParseAccessToken(parts[1])
		if err != nil {
			app.logger.Warn("access token validation failed", "error", err)
			writeJSON(w, http.StatusUnauthorized, envelope{"error": "invalid or expired access token"})
			return
		}

		u := authenticatedUser{
			ID:   claims.Subject,
			Role: claims.Role,
		}

		ctx := context.WithValue(
			r.Context(),
			authenticatedUserKey{},
			u,
		)
		if metadata, ok := r.Context().Value(requestLogMetadataKey{}).(*requestLogMetadata); ok {
			metadata.Role = string(u.Role)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
