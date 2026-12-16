package main

import (
	"net/http"

	"github.com/luism2302/chess-server/internal/game"
	"github.com/luism2302/chess-server/internal/views"
)

func (app *application) handleRenderBoard(responseWriter http.ResponseWriter, request *http.Request) *customError {
	err := renderTemplate(responseWriter, request, views.BoardPage(app.game, nil, game.Coords{}), http.StatusOK)
	if err != nil {
		return err
	}

	return nil
}

func (app *application) handleGetAvailableMoves(responseWriter http.ResponseWriter, request *http.Request) *customError {
	form, err := parseAvailableMovesForm(request)
	if err != nil {
		return err
	}

	pieceClicked := app.game.GetPieceAtCoords(game.Coords{Row: form.Row, Col: form.Col})

	if pieceClicked.GetPieceColor() != app.game.ColorTurn {
		err = renderTemplate(responseWriter, request, views.Board(app.game, nil, game.Coords{}), http.StatusOK)
		return err
	}

	moves := app.game.LegalMoves(game.Coords{Row: form.Row, Col: form.Col}, pieceClicked)

	err = renderTemplate(responseWriter, request, views.Board(app.game, moves, game.Coords{Row: form.Row, Col: form.Col}), http.StatusOK)

	return err
}

func (app *application) handleMovePiece(responseWriter http.ResponseWriter, request *http.Request) *customError {
	form, err := parseMoveForm(request)
	if err != nil {
		return err
	}

	fromCoords := game.Coords{Row: form.FromRow, Col: form.FromCol}
	toCoords := game.Coords{Row: form.ToRow, Col: form.ToCol}

	startingPiece := app.game.GetPieceAtCoords(fromCoords)

	if startingPiece.GetPieceColor() != app.game.ColorTurn {
		err = renderTemplate(responseWriter, request, views.Board(app.game, nil, game.Coords{}), http.StatusOK)
		return err
	}

	startingSquare := app.game.CoordsToNotation(fromCoords)
	endingSquare := app.game.CoordsToNotation(toCoords)
	pieceToPromoteTo := form.Piece

	move := encodeMove(startingSquare, endingSquare, pieceToPromoteTo)

	if err := app.game.Update(move); err != nil {
		err := renderTemplate(responseWriter, request, views.Board(app.game, []game.Coords{}, game.Coords{}), http.StatusOK)
		return err
	}

	err = renderTemplate(responseWriter, request, views.Board(app.game, nil, fromCoords), http.StatusOK)

	return err
}

func (app *application) handleResetGame(responseWriter http.ResponseWriter, request *http.Request) *customError {
	freshGame, err := game.New(game.InitialFen)
	if err != nil {
		return &ErrNewGame
	}

	app.game = freshGame

	customErr := renderTemplate(responseWriter, request, views.Board(app.game, nil, game.Coords{}), http.StatusOK)
	return customErr
}
