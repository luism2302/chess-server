package main

import (
	"bytes"
	"net/http"

	"github.com/a-h/templ"
)

func renderTemplate(responseWriter http.ResponseWriter, request *http.Request, template templ.Component, status int) *customError {
	var buffer bytes.Buffer
	err := template.Render(request.Context(), &buffer)
	if err != nil {
		return ErrBadRendering
	}
	responseWriter.Header().Set("Content-Type", "text/html; charset=utf-8")
	responseWriter.WriteHeader(status)
	_, _ = buffer.WriteTo(responseWriter)
	return nil
}
