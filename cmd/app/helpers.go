package main

import (
	"net/http"

	"github.com/a-h/templ"
)

type customError struct {
	status int
	msg    string
}

func (c *customError) Error() string {
	return c.msg
}

var ErrBadRendering = customError{}

func renderTemplate(responseWriter http.ResponseWriter, request *http.Request, template templ.Component) error {
	return template.Render(request.Context(), responseWriter)
}
