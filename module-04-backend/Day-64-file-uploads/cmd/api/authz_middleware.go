package main

import (
	"net/http"
	"slices"

	"github.com/MinteTolosa/addis-eats-backend/internal/user"
)

func (app *application) requireRole(roles ...user.Role,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authenticated := currentUser(r)

			if authenticated.ID == "" {
				writeJSON(w, http.StatusForbidden, envelope{
					"error": "forbidden",
				})
				return
			}

			if !slices.Contains(roles, authenticated.Role) {
				writeJSON(w, http.StatusForbidden, envelope{
					"error": "forbidden",
				})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
