package main

import "net/http"

// @Summary		Health check
// @Description	Checks whether the Addis Eats API is running.
// @Tags			system
// @Produce		plain
// @Success		200	{string}	string	"ok"
// @Router			/v1/health [get]
func (app *application) health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}

func (app *application) notFoundRoute(w http.ResponseWriter, r *http.Request) {
	app.notFound(w, "the requested resource was not found")
}
