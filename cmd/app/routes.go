package main

import (
	"net/http"

	embed "github.com/luism2302/chess-server"
)

func (app *application) routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("/static/", http.FileServerFS(embed.StaticFS))
	mux.Handle("/", app.standarizeHandler(app.handleRenderBoard))
	mux.Handle("POST /moves", app.standarizeHandler(app.handleGetAvailableMoves))
	mux.Handle("POST /move", app.standarizeHandler(app.handleMovePiece))
	mux.Handle("POST /reset", app.standarizeHandler(app.handleResetGame))

	return mux
}
