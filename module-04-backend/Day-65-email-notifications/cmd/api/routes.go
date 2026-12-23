package main

import (
	"net/http"

	_ "github.com/MinteTolosa/addis-eats-backend/docs"
	"github.com/MinteTolosa/addis-eats-backend/internal/user"
	httpSwagger "github.com/swaggo/http-swagger"
)

type middleware func(http.Handler) http.Handler

func chain(h http.Handler, m ...middleware) http.Handler {
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	return h
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	role := func(h http.HandlerFunc, roles ...user.Role) http.Handler {
		return app.requireAuth(
			app.requireRole(roles...)(h),
		)
	}

	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	mux.HandleFunc("GET /v1/health", app.health)
	mux.Handle("POST /v1/auth/login", app.loginRateLimit(http.HandlerFunc(app.login)))
	mux.HandleFunc("POST /v1/auth/refresh", app.refresh)

	mux.HandleFunc("GET /v1/dishes", app.listDishes)
	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)
	mux.Handle("POST /v1/dishes", role(app.createDish, user.RoleRestaurant))
	mux.Handle("PATCH /v1/dishes/{id}", role(app.updateDish, user.RoleRestaurant))
	mux.Handle("POST /v1/dishes/{id}/image", role(app.uploadDishImage, user.RoleRestaurant))
	mux.HandleFunc("GET /v1/dishes/{id}/image", app.serveDishImage)

	mux.Handle("POST /v1/orders", role(app.createOrder, user.RoleCustomer))

	mux.Handle("GET /v1/orders", role(
		app.listOrders,
		user.RoleCustomer,
		user.RoleCourier,
		user.RoleRestaurant,
	))

	mux.Handle("GET /v1/orders/{id}",
		role(
			app.showOrder,
			user.RoleCustomer,
			user.RoleCourier,
			user.RoleRestaurant,
		))

	mux.Handle("PATCH /v1/orders/{id}",
		role(
			app.updateOrder,
			user.RoleCustomer,
			user.RoleCourier,
			user.RoleRestaurant,
		))

	mux.HandleFunc("/", app.notFoundRoute)

	return chain(
		mux,
		app.recoverPanic,
		app.requestID,
		app.logRequest,
		app.secureHeaders,
		app.enableCORS,
		app.rateLimit,
	)
}
