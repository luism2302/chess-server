package main

import "net/http"

type customError struct {
	status int
	msg    string
}

func (c *customError) Error() string {
	return c.msg
}

var ErrBadRendering = &customError{status: http.StatusInternalServerError, msg: "couldn't render template"}
