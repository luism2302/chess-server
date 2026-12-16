package main

import (
	"bytes"
	"fmt"
	"net/http"
	"strconv"

	"github.com/a-h/templ"
	"github.com/luism2302/chess-server/internal/validator"
	"github.com/luism2302/chess-server/internal/views"
)

func parseAvailableMovesForm(request *http.Request) (views.AvailableMovesFormValues, *customError) {
	err := request.ParseForm()
	if err != nil {
		return views.AvailableMovesFormValues{}, &ErrInvalidAvMovesForm
	}
	row := request.PostForm.Get("row")
	col := request.PostForm.Get("col")

	rowNum, err := strconv.Atoi(row)
	if err != nil {
		return views.AvailableMovesFormValues{}, &ErrInvalidAvMovesForm
	}

	colNum, err := strconv.Atoi(col)
	if err != nil {
		return views.AvailableMovesFormValues{}, &ErrInvalidAvMovesForm
	}

	v := validator.New()
	form := views.AvailableMovesFormValues{Row: rowNum, Col: colNum}

	v.ValidateAvailableMovesForm(form)

	if !v.IsValid() {
		return views.AvailableMovesFormValues{}, &ErrInvalidAvMovesForm
	}

	return form, nil
}

func parseMoveForm(request *http.Request) (views.MoveFormValues, *customError) {
	err := request.ParseForm()
	if err != nil {
		return views.MoveFormValues{}, &ErrInvalidMoveForm
	}

	fromRow := request.PostForm.Get("fromRow")
	fromCol := request.PostForm.Get("fromCol")
	toRow := request.PostForm.Get("toRow")
	toCol := request.PostForm.Get("toCol")
	pieceToPromoteTo := request.PostForm.Get("piece")

	fromRowNum, err := strconv.Atoi(fromRow)
	if err != nil {
		return views.MoveFormValues{}, &ErrInvalidMoveForm
	}

	fromColNum, err := strconv.Atoi(fromCol)
	if err != nil {
		return views.MoveFormValues{}, &ErrInvalidMoveForm
	}

	toRowNum, err := strconv.Atoi(toRow)
	if err != nil {
		return views.MoveFormValues{}, &ErrInvalidMoveForm
	}

	toColNum, err := strconv.Atoi(toCol)
	if err != nil {
		return views.MoveFormValues{}, &ErrInvalidMoveForm
	}

	v := validator.New()
	form := views.MoveFormValues{FromRow: fromRowNum, FromCol: fromColNum, ToRow: toRowNum, ToCol: toColNum, Piece: pieceToPromoteTo}

	v.ValidateMoveForm(form)

	if !v.IsValid() {
		return views.MoveFormValues{}, &ErrInvalidMoveForm
	}

	return form, nil
}

func renderTemplate(responseWriter http.ResponseWriter, request *http.Request, template templ.Component, status int) *customError {
	var buffer bytes.Buffer
	err := template.Render(request.Context(), &buffer)
	if err != nil {
		return &customError{}
	}
	responseWriter.Header().Set("Content-Type", "text/html; charset=utf-8")
	responseWriter.WriteHeader(status)
	_, _ = buffer.WriteTo(responseWriter)
	return nil
}

func encodeMove(fromSquare, toSquare, pieceToPromoteTo string) string {
	return fmt.Sprintf("%s-%s%s", fromSquare, toSquare, pieceToPromoteTo)
}
