package main

import (
	"net/http"

	"github.com/luism2302/chess-server/internal/views"
)

func (app *application) handleRenderBoard(responseWriter http.ResponseWriter, request *http.Request) *customError {
	err := renderTemplate(responseWriter, request, views.BoardPage(app.game), http.StatusOK)
	if err != nil {
		return ErrBadRendering
	}

	return nil
}
