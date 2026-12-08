package main

import (
	"log/slog"
	"net/http"
)

var (
	ErrInvalidAvMovesForm = customError{status: http.StatusUnprocessableEntity, msg: "couldn't parse available moves form", path: "/available_moves"}
	ErrInvalidMoveForm    = customError{status: http.StatusUnprocessableEntity, msg: "couldn't parse move form", path: "/move"}
	ErrNewGame            = customError{status: http.StatusInternalServerError, msg: "couldn't create new game", path: "N/A"}
)

type customError struct {
	status int
	msg    string
	path   string
}

func (c *customError) Error() string {
	return c.msg
}

func (app *application) logError(err *customError) {
	app.logger.Info("error", slog.Any("msg", err.msg), slog.Any("status", err.status), slog.Any("path", err.path))
}
