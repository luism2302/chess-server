package main

import "net/http"

func (app *application) routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("/", app.standarizeHandler(app.handleRenderBoard))

	return mux
}
