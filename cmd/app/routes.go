package main

import (
	"net/http"

	embed "github.com/luism2302/chess-server"
)

func (app *application) routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("/static/", http.FileServerFS(embed.StaticFS))
	mux.Handle("/", app.standarizeHandler(app.handleRenderBoard))

	return mux
}
