package main

import (
	"net/http"
)

func (app *application) standarizeHandler(customHandler func(http.ResponseWriter, *http.Request) *customError) http.Handler {
	return http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		if err := customHandler(responseWriter, request); err != nil {
			// log error
			app.logError(err)
		}
	})
}
