package game

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	initialFen = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
)

var (
	ErrInvalidTurn   = errors.New("other player's turn")
	ErrSelectedEmpty = errors.New("selected an empty Square")
)

type castlingRights struct {
	canKingSide  bool
	canQueenSide bool
}
type Game struct {
	Board               Board
	blackCastlingRights castlingRights
	whiteCastlingRights castlingRights
	enPassantSquare     string
	colorTurn           color
	isWhiteInCheck      bool
	isBlackInCheck      bool
}

func New(fen string) (*Game, error) {
	game := &Game{
		Board: Board{
			coords: initializeCoordsMap(),
		},
	}

	if fen == "" {
		fen = initialFen
	}

	if err := game.parseFENPosition(fen); err != nil {
		return nil, err
	}
	return game, nil
}

func (g *Game) BoardRepr() string {
	var builder strings.Builder
	builder.WriteString(border)
	for i, row := range g.Board.Squares {
		builder.WriteString(fmt.Sprintf("%d | ", 8-i))
		for _, Square := range row {
			builder.WriteString(" ")
			repr := Square.PieceAt.getPieceRune()
			builder.WriteRune(repr)
			builder.WriteString(" ")
		}
		builder.WriteString(" |")
		builder.WriteString("\n\n")
	}
	builder.WriteString(border)
	builder.WriteString(cols)
	builder.WriteString("\n\n")
	return builder.String()
}

func (g *Game) Update(move string) error {
	startingCoords, endingCoords, err := g.validateMove(move)
	if err != nil {
		return err
	}

	PieceAtStart := g.getPieceAtCoords(startingCoords)
	PieceAtEnd := g.getPieceAtCoords(endingCoords)

	if PieceAtStart.getPieceVal() == EmptyVal {
		return ErrSelectedEmpty
	}

	if PieceAtStart.getPieceColor() != g.colorTurn {
		return ErrInvalidTurn
	}

	if PieceAtEnd.getPieceColor() == PieceAtStart.getPieceColor() && PieceAtEnd.getPieceVal() != EmptyVal {
		return ErrInvalidMove
	}

	availableMoves := PieceAtStart.getAvailableMoves(startingCoords, g)

	if slices.Contains(availableMoves, endingCoords) {
		updatedSquares, err := g.updateBoard(PieceAtStart, startingCoords, endingCoords)
		if err != nil {
			return err
		}

		g.Board.Squares = updatedSquares
		if g.colorTurn == white {
			g.colorTurn = black
		} else {
			g.colorTurn = white
		}

		a1RookCoords := coords{row: 7, col: 0}
		h1RookCoords := coords{row: 7, col: 7}
		a8RookCoords := coords{row: 0, col: 0}
		h8RookCoords := coords{row: 0, col: 7}

		switch v := PieceAtStart.(type) {
		case *pawn:
			if distance(startingCoords.row, endingCoords.row) == 2 {
				verticalOffset := -1
				if v.getPieceColor() == white {
					verticalOffset = 1
				}
				enPassantSquareCoords := coords{row: endingCoords.row + verticalOffset, col: endingCoords.col}
				g.coordsToSquareName(enPassantSquareCoords)
				return nil
			}
		case *rook:
			if v.getPieceColor() == white {
				if startingCoords == a1RookCoords {
					g.whiteCastlingRights.canQueenSide = false
				} else if startingCoords == h1RookCoords {
					g.whiteCastlingRights.canKingSide = false
				}
			}

			if v.getPieceColor() == black {
				if startingCoords == a8RookCoords {
					g.blackCastlingRights.canQueenSide = false
				} else if startingCoords == h8RookCoords {
					g.blackCastlingRights.canKingSide = false
				}
			}
		case *king:
			if v.getPieceColor() == white {
				g.whiteCastlingRights.canKingSide = false
				g.whiteCastlingRights.canQueenSide = false
			} else if v.getPieceColor() == black {
				g.blackCastlingRights.canKingSide = false
				g.blackCastlingRights.canQueenSide = false
			}
		}

		g.enPassantSquare = ""

		switch v := PieceAtEnd.(type) {
		case *rook:
			if endingCoords == a1RookCoords && v.getPieceColor() == white {
				g.whiteCastlingRights.canQueenSide = false
			} else if endingCoords == h1RookCoords && v.getPieceColor() == white {
				g.whiteCastlingRights.canKingSide = false
			} else if endingCoords == a8RookCoords && v.getPieceColor() == black {
				g.blackCastlingRights.canQueenSide = false
			} else if endingCoords == h8RookCoords && v.getPieceColor() == black {
				g.blackCastlingRights.canKingSide = false
			}
		}

	} else {
		return ErrInvalidMove
	}

	return nil
}

func (g *Game) validateMove(move string) (coords, coords, error) {
	trimmed := strings.ReplaceAll(move, " ", "")

	if len(trimmed) != 5 {
		return coords{}, coords{}, ErrInvalidMove
	}

	parts := strings.Split(trimmed, "-")

	if len(parts) != 2 {
		return coords{}, coords{}, ErrInvalidMove
	}

	startingPos, endingPos := parts[0], parts[1]
	if len(startingPos) != 2 || len(endingPos) != 2 {
		return coords{}, coords{}, ErrInvalidMove
	}

	startingPosCoords, ok := g.Board.coords[startingPos]
	if !ok {
		return coords{}, coords{}, ErrInvalidMove
	}

	endingPosCoords, ok := g.Board.coords[endingPos]
	if !ok {
		return coords{}, coords{}, ErrInvalidMove
	}

	return startingPosCoords, endingPosCoords, nil
}

func (g *Game) getPieceAtCoords(startCoords coords) Piece {
	Piece := g.Board.Squares[startCoords.row][startCoords.col].PieceAt
	return Piece
}

func (g *Game) updateBoard(PieceMoved Piece, startAt coords, endAt coords) ([][]Square, error) {
	originalSquares := make([][]Square, 0, len(g.Board.Squares))
	for _, r := range g.Board.Squares {
		originalSquares = append(originalSquares, slices.Clone(r))
	}

	updatedStartSquare := Square{PieceAt: newEmpty(), isOccupied: false}
	g.Board.Squares[startAt.row][startAt.col] = updatedStartSquare

	updatedEndSquare := Square{PieceAt: PieceMoved, isOccupied: true}
	g.Board.Squares[endAt.row][endAt.col] = updatedEndSquare

	switch v := PieceMoved.(type) {
	case *pawn:
		if g.enPassantSquare != "" && endAt == g.Board.coords[g.enPassantSquare] {
			updatedEnPassantSquare := Square{PieceAt: newEmpty(), isOccupied: false}
			updateCoords := g.updatePassantCoords(v, endAt)
			g.Board.Squares[updateCoords.row][updateCoords.col] = updatedEnPassantSquare

		}
	case *king:
		if distance(startAt.col, endAt.col) == 2 {
			err := g.validateCastling(endAt, v)
			if err != nil {
				g.Board.Squares = originalSquares
				return originalSquares, ErrInvalidMove
			}
			// starting rook coords
			a1RookCoords := coords{row: 7, col: 0}
			h1RookCoords := coords{row: 7, col: 7}
			a8RookCoords := coords{row: 0, col: 0}
			h8RookCoords := coords{row: 0, col: 7}

			// ending king coords
			c1Coords := coords{row: 7, col: 2}
			g1Coords := coords{row: 7, col: 6}
			c8Coords := coords{row: 0, col: 2}
			g8Coords := coords{row: 0, col: 6}

			// ending rook coords
			d1Coords := coords{row: 7, col: 3}
			f1Coords := coords{row: 7, col: 5}
			d8Coords := coords{row: 0, col: 3}
			f8Coords := coords{row: 0, col: 5}

			// starting king coords
			e1Coords := coords{row: 7, col: 4}
			e8Coords := coords{row: 0, col: 4}

			switch v.getPieceColor() {
			case white:
				if endAt == c1Coords {
					updatedEmptyRookSquare := Square{PieceAt: newEmpty(), isOccupied: false}
					updatedRookSquare := Square{PieceAt: newRook(white), isOccupied: true}
					updatedKingSquare := Square{PieceAt: newKing(white), isOccupied: true}
					g.Board.Squares[a1RookCoords.row][a1RookCoords.col] = updatedEmptyRookSquare
					g.Board.Squares[c1Coords.row][c1Coords.col] = updatedKingSquare
					g.Board.Squares[d1Coords.row][d1Coords.col] = updatedRookSquare
				} else if endAt == g1Coords {
					updatedEmptyRookSquare := Square{PieceAt: newEmpty(), isOccupied: false}
					updatedRookSquare := Square{PieceAt: newRook(white), isOccupied: true}
					updatedKingSquare := Square{PieceAt: newKing(white), isOccupied: true}
					g.Board.Squares[h1RookCoords.row][h1RookCoords.col] = updatedEmptyRookSquare
					g.Board.Squares[g1Coords.row][g1Coords.col] = updatedKingSquare
					g.Board.Squares[f1Coords.row][f1Coords.col] = updatedRookSquare
				}
				updatedEmptyKingSquare := Square{PieceAt: newEmpty(), isOccupied: false}
				g.Board.Squares[e1Coords.row][e1Coords.col] = updatedEmptyKingSquare
			case black:
				if endAt == c8Coords {
					updatedEmptyRookSquare := Square{PieceAt: newEmpty(), isOccupied: false}
					updatedRookSquare := Square{PieceAt: newRook(black), isOccupied: true}
					updatedKingSquare := Square{PieceAt: newKing(black), isOccupied: true}
					g.Board.Squares[a8RookCoords.row][a8RookCoords.col] = updatedEmptyRookSquare
					g.Board.Squares[c8Coords.row][c8Coords.col] = updatedKingSquare
					g.Board.Squares[d8Coords.row][d8Coords.col] = updatedRookSquare
				} else if endAt == g8Coords {
					updatedEmptyRookSquare := Square{PieceAt: newEmpty(), isOccupied: false}
					updatedRookSquare := Square{PieceAt: newRook(black), isOccupied: true}
					updatedKingSquare := Square{PieceAt: newKing(black), isOccupied: true}
					g.Board.Squares[h8RookCoords.row][h8RookCoords.col] = updatedEmptyRookSquare
					g.Board.Squares[g8Coords.row][g8Coords.col] = updatedKingSquare
					g.Board.Squares[f8Coords.row][f8Coords.col] = updatedRookSquare
				}
				updatedEmptyKingSquare := Square{PieceAt: newEmpty(), isOccupied: false}
				g.Board.Squares[e8Coords.row][e8Coords.col] = updatedEmptyKingSquare

			}
		}
	}

	// check if move leaves own king in check
	for r, row := range g.Board.Squares {
		for c, Square := range row {
			Piece := Square.PieceAt
			if Piece.getPieceColor() == PieceMoved.getPieceColor() {
				continue
			}
			availableMoves := Piece.getAvailableMoves(coords{row: r, col: c}, g)
			for _, move := range availableMoves {
				PieceAtPossibleMove := g.Board.Squares[move.row][move.col].PieceAt
				switch v := PieceAtPossibleMove.(type) {
				case *king:
					if v.getPieceColor() != Piece.getPieceColor() {
						g.Board.Squares = originalSquares
						return originalSquares, ErrInvalidMove
					}
				}
			}
		}
	}

	return g.Board.Squares, nil
}

func (g *Game) coordsToSquareName(c coords) {
	for SquareName, coord := range g.Board.coords {
		if c == coord {
			g.enPassantSquare = SquareName
			return
		}
	}
}

func (g *Game) updatePassantCoords(pawn *pawn, endingCoords coords) coords {
	verticalOffset := -1
	if pawn.getPieceColor() == black {
		verticalOffset = 1
	}

	return coords{row: endingCoords.row - verticalOffset, col: endingCoords.col}
}

func (g *Game) validateCastling(endAt coords, king *king) error {
	// ending Squares after castle
	c1Coords := coords{row: 7, col: 2}
	g1Coords := coords{row: 7, col: 6}
	c8Coords := coords{row: 0, col: 2}
	g8Coords := coords{row: 0, col: 6}
	// goes through check
	d1Coords := coords{row: 7, col: 3}
	f1Coords := coords{row: 7, col: 5}
	d8Coords := coords{row: 0, col: 3}
	f8Coords := coords{row: 0, col: 5}
	// starting king coords
	e1Coords := coords{row: 7, col: 4}
	e8Coords := coords{row: 0, col: 4}

	for r, row := range g.Board.Squares {
		for c, Square := range row {
			PieceAtSquare := Square.PieceAt
			if PieceAtSquare.getPieceColor() == king.getPieceColor() {
				continue
			}
			SquaresAttacked := PieceAtSquare.getAvailableMoves(coords{row: r, col: c}, g)
			switch PieceAtSquare.(type) {
			case *pawn:
				if PieceAtSquare.getPieceColor() == white {
					if r-1 < 0 {
						break
					}
					if c-1 >= 0 {
						SquaresAttacked = append(SquaresAttacked, coords{row: r - 1, col: c - 1})
					}
					if c+1 <= 7 {
						SquaresAttacked = append(SquaresAttacked, coords{row: r - 1, col: c + 1})
					}
				} else if PieceAtSquare.getPieceColor() == black {
					if r+1 > 7 {
						break
					}
					if c-1 >= 0 {
						SquaresAttacked = append(SquaresAttacked, coords{row: r + 1, col: c - 1})
					}
					if c+1 <= 7 {
						SquaresAttacked = append(SquaresAttacked, coords{row: r + 1, col: c + 1})
					}
				}
			}

			if endAt == c1Coords && slices.Contains(SquaresAttacked, d1Coords) {
				return ErrInvalidMove
			}
			if endAt == c1Coords && slices.Contains(SquaresAttacked, e1Coords) {
				return ErrInvalidMove
			}
			if endAt == g1Coords && slices.Contains(SquaresAttacked, f1Coords) {
				return ErrInvalidMove
			}
			if endAt == g1Coords && slices.Contains(SquaresAttacked, e1Coords) {
				return ErrInvalidMove
			}
			if endAt == c8Coords && slices.Contains(SquaresAttacked, d8Coords) {
				return ErrInvalidMove
			}
			if endAt == c8Coords && slices.Contains(SquaresAttacked, e8Coords) {
				return ErrInvalidMove
			}
			if endAt == g8Coords && slices.Contains(SquaresAttacked, f8Coords) {
				return ErrInvalidMove
			}
			if endAt == g8Coords && slices.Contains(SquaresAttacked, e8Coords) {
				return ErrInvalidMove
			}

		}
	}
	return nil
}
