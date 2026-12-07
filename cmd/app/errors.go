package main

import (
	"log/slog"
	"net/http"
)

type customError struct {
	status int
	msg    string
	path   string
}

func (c *customError) Error() string {
	return c.msg
}

var ErrBadRendering = &customError{status: http.StatusInternalServerError, msg: "couldn't render template"}

func (app *application) logError(err *customError) {
	app.logger.Info("error", slog.Any("msg", err.msg), slog.Any("status", err.status), slog.Any("path", err.path))
}
