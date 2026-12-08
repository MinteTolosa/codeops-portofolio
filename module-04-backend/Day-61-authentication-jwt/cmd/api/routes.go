package main

import (
	"net/http"

	_ "github.com/MinteTolosa/addis-eats-backend/docs"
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

	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	mux.HandleFunc("GET /v1/health", app.health)

	mux.HandleFunc("POST /v1/auth/login", app.login)
	mux.HandleFunc("POST /v1/auth/refresh", app.refresh)

	mux.HandleFunc("GET /v1/dishes", app.listDishes)
	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)

	mux.Handle("POST /v1/orders", app.requireAuth(http.HandlerFunc(app.createOrder)))
	mux.HandleFunc("GET /v1/orders/{id}", app.showOrder)
	mux.Handle("PATCH /v1/orders/{id}", app.requireAuth(http.HandlerFunc(app.updateOrder)))

	mux.HandleFunc("/", app.notFoundRoute)

	return chain(
		mux,
		app.recoverPanic,
		app.requestID,
		app.logRequest,
		app.secureHeaders,
		app.enableCORS,
	)
}
