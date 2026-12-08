package game

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	InitialFen = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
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
	ColorTurn           color
	isWhiteInCheck      bool
	isBlackInCheck      bool
}

func New(fen string) (*Game, error) {
	game := &Game{
		Board: Board{
			Coords: initializeCoordsMap(),
		},
	}

	if fen == "" {
		fen = InitialFen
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
			repr := Square.PieceAt.GetPieceRune()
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

	PieceAtStart := g.GetPieceAtCoords(startingCoords)
	PieceAtEnd := g.GetPieceAtCoords(endingCoords)

	if PieceAtStart.getPieceVal() == EmptyVal {
		return ErrSelectedEmpty
	}

	if PieceAtStart.GetPieceColor() != g.ColorTurn {
		return ErrInvalidTurn
	}

	if PieceAtEnd.GetPieceColor() == PieceAtStart.GetPieceColor() && PieceAtEnd.getPieceVal() != EmptyVal {
		return ErrInvalidMove
	}

	availableMoves := PieceAtStart.GetAvailableMoves(startingCoords, g)

	if slices.Contains(availableMoves, endingCoords) {
		updatedSquares, err := g.updateBoard(PieceAtStart, startingCoords, endingCoords)
		if err != nil {
			return err
		}

		g.Board.Squares = updatedSquares
		if g.ColorTurn == white {
			g.ColorTurn = black
		} else {
			g.ColorTurn = white
		}

		a1RookCoords := Coords{Row: 7, Col: 0}
		h1RookCoords := Coords{Row: 7, Col: 7}
		a8RookCoords := Coords{Row: 0, Col: 0}
		h8RookCoords := Coords{Row: 0, Col: 7}

		switch v := PieceAtStart.(type) {
		case *pawn:
			if distance(startingCoords.Row, endingCoords.Row) == 2 {
				verticalOffset := -1
				if v.GetPieceColor() == white {
					verticalOffset = 1
				}
				enPassantSquareCoords := Coords{Row: endingCoords.Row + verticalOffset, Col: endingCoords.Col}
				g.CoordsToSquareName(enPassantSquareCoords)
				return nil
			}
		case *rook:
			if v.GetPieceColor() == white {
				if startingCoords == a1RookCoords {
					g.whiteCastlingRights.canQueenSide = false
				} else if startingCoords == h1RookCoords {
					g.whiteCastlingRights.canKingSide = false
				}
			}

			if v.GetPieceColor() == black {
				if startingCoords == a8RookCoords {
					g.blackCastlingRights.canQueenSide = false
				} else if startingCoords == h8RookCoords {
					g.blackCastlingRights.canKingSide = false
				}
			}
		case *king:
			if v.GetPieceColor() == white {
				g.whiteCastlingRights.canKingSide = false
				g.whiteCastlingRights.canQueenSide = false
			} else if v.GetPieceColor() == black {
				g.blackCastlingRights.canKingSide = false
				g.blackCastlingRights.canQueenSide = false
			}
		}

		g.enPassantSquare = ""

		switch v := PieceAtEnd.(type) {
		case *rook:
			if endingCoords == a1RookCoords && v.GetPieceColor() == white {
				g.whiteCastlingRights.canQueenSide = false
			} else if endingCoords == h1RookCoords && v.GetPieceColor() == white {
				g.whiteCastlingRights.canKingSide = false
			} else if endingCoords == a8RookCoords && v.GetPieceColor() == black {
				g.blackCastlingRights.canQueenSide = false
			} else if endingCoords == h8RookCoords && v.GetPieceColor() == black {
				g.blackCastlingRights.canKingSide = false
			}
		}

	} else {
		return ErrInvalidMove
	}

	return nil
}

func (g *Game) validateMove(move string) (Coords, Coords, error) {
	trimmed := strings.ReplaceAll(move, " ", "")

	if len(trimmed) != 5 {
		return Coords{}, Coords{}, ErrInvalidMove
	}

	parts := strings.Split(trimmed, "-")

	if len(parts) != 2 {
		return Coords{}, Coords{}, ErrInvalidMove
	}

	startingPos, endingPos := parts[0], parts[1]
	if len(startingPos) != 2 || len(endingPos) != 2 {
		return Coords{}, Coords{}, ErrInvalidMove
	}

	startingPosCoords, ok := g.Board.Coords[startingPos]
	if !ok {
		return Coords{}, Coords{}, ErrInvalidMove
	}

	endingPosCoords, ok := g.Board.Coords[endingPos]
	if !ok {
		return Coords{}, Coords{}, ErrInvalidMove
	}

	return startingPosCoords, endingPosCoords, nil
}

func (g *Game) GetPieceAtCoords(startCoords Coords) Piece {
	Piece := g.Board.Squares[startCoords.Row][startCoords.Col].PieceAt
	return Piece
}

func (g *Game) updateBoard(PieceMoved Piece, startAt Coords, endAt Coords) ([][]Square, error) {
	originalSquares := make([][]Square, 0, len(g.Board.Squares))
	for _, r := range g.Board.Squares {
		originalSquares = append(originalSquares, slices.Clone(r))
	}

	updatedStartSquare := Square{PieceAt: newEmpty(), IsOccupied: false}
	g.Board.Squares[startAt.Row][startAt.Col] = updatedStartSquare

	updatedEndSquare := Square{PieceAt: PieceMoved, IsOccupied: true}
	g.Board.Squares[endAt.Row][endAt.Col] = updatedEndSquare

	switch v := PieceMoved.(type) {
	case *pawn:
		if g.enPassantSquare != "" && endAt == g.Board.Coords[g.enPassantSquare] {
			updatedEnPassantSquare := Square{PieceAt: newEmpty(), IsOccupied: false}
			updateCoords := g.updatePassantCoords(v, endAt)
			g.Board.Squares[updateCoords.Row][updateCoords.Col] = updatedEnPassantSquare

		}
	case *king:
		if distance(startAt.Col, endAt.Col) == 2 {
			err := g.validateCastling(endAt, v)
			if err != nil {
				g.Board.Squares = originalSquares
				return originalSquares, ErrInvalidMove
			}
			// starting rook Coords
			a1RookCoords := Coords{Row: 7, Col: 0}
			h1RookCoords := Coords{Row: 7, Col: 7}
			a8RookCoords := Coords{Row: 0, Col: 0}
			h8RookCoords := Coords{Row: 0, Col: 7}

			// ending king Coords
			c1Coords := Coords{Row: 7, Col: 2}
			g1Coords := Coords{Row: 7, Col: 6}
			c8Coords := Coords{Row: 0, Col: 2}
			g8Coords := Coords{Row: 0, Col: 6}

			// ending rook Coords
			d1Coords := Coords{Row: 7, Col: 3}
			f1Coords := Coords{Row: 7, Col: 5}
			d8Coords := Coords{Row: 0, Col: 3}
			f8Coords := Coords{Row: 0, Col: 5}

			// starting king Coords
			e1Coords := Coords{Row: 7, Col: 4}
			e8Coords := Coords{Row: 0, Col: 4}

			switch v.GetPieceColor() {
			case white:
				if endAt == c1Coords {
					updatedEmptyRookSquare := Square{PieceAt: newEmpty(), IsOccupied: false}
					updatedRookSquare := Square{PieceAt: newRook(white), IsOccupied: true}
					updatedKingSquare := Square{PieceAt: newKing(white), IsOccupied: true}
					g.Board.Squares[a1RookCoords.Row][a1RookCoords.Col] = updatedEmptyRookSquare
					g.Board.Squares[c1Coords.Row][c1Coords.Col] = updatedKingSquare
					g.Board.Squares[d1Coords.Row][d1Coords.Col] = updatedRookSquare
				} else if endAt == g1Coords {
					updatedEmptyRookSquare := Square{PieceAt: newEmpty(), IsOccupied: false}
					updatedRookSquare := Square{PieceAt: newRook(white), IsOccupied: true}
					updatedKingSquare := Square{PieceAt: newKing(white), IsOccupied: true}
					g.Board.Squares[h1RookCoords.Row][h1RookCoords.Col] = updatedEmptyRookSquare
					g.Board.Squares[g1Coords.Row][g1Coords.Col] = updatedKingSquare
					g.Board.Squares[f1Coords.Row][f1Coords.Col] = updatedRookSquare
				}
				updatedEmptyKingSquare := Square{PieceAt: newEmpty(), IsOccupied: false}
				g.Board.Squares[e1Coords.Row][e1Coords.Col] = updatedEmptyKingSquare
			case black:
				if endAt == c8Coords {
					updatedEmptyRookSquare := Square{PieceAt: newEmpty(), IsOccupied: false}
					updatedRookSquare := Square{PieceAt: newRook(black), IsOccupied: true}
					updatedKingSquare := Square{PieceAt: newKing(black), IsOccupied: true}
					g.Board.Squares[a8RookCoords.Row][a8RookCoords.Col] = updatedEmptyRookSquare
					g.Board.Squares[c8Coords.Row][c8Coords.Col] = updatedKingSquare
					g.Board.Squares[d8Coords.Row][d8Coords.Col] = updatedRookSquare
				} else if endAt == g8Coords {
					updatedEmptyRookSquare := Square{PieceAt: newEmpty(), IsOccupied: false}
					updatedRookSquare := Square{PieceAt: newRook(black), IsOccupied: true}
					updatedKingSquare := Square{PieceAt: newKing(black), IsOccupied: true}
					g.Board.Squares[h8RookCoords.Row][h8RookCoords.Col] = updatedEmptyRookSquare
					g.Board.Squares[g8Coords.Row][g8Coords.Col] = updatedKingSquare
					g.Board.Squares[f8Coords.Row][f8Coords.Col] = updatedRookSquare
				}
				updatedEmptyKingSquare := Square{PieceAt: newEmpty(), IsOccupied: false}
				g.Board.Squares[e8Coords.Row][e8Coords.Col] = updatedEmptyKingSquare

			}
		}
	}

	// check if move leaves own king in check
	for r, row := range g.Board.Squares {
		for c, Square := range row {
			Piece := Square.PieceAt
			if Piece.GetPieceColor() == PieceMoved.GetPieceColor() {
				continue
			}
			availableMoves := Piece.GetAvailableMoves(Coords{Row: r, Col: c}, g)
			for _, move := range availableMoves {
				PieceAtPossibleMove := g.Board.Squares[move.Row][move.Col].PieceAt
				switch v := PieceAtPossibleMove.(type) {
				case *king:
					if v.GetPieceColor() != Piece.GetPieceColor() {
						g.Board.Squares = originalSquares
						return originalSquares, ErrInvalidMove
					}
				}
			}
		}
	}

	return g.Board.Squares, nil
}

func (g *Game) CoordsToNotation(c Coords) string {
	for SquareName, coord := range g.Board.Coords {
		if c == coord {
			return SquareName
		}
	}
	return ""
}

func (g *Game) CoordsToSquareName(c Coords) {
	for SquareName, coord := range g.Board.Coords {
		if c == coord {
			g.enPassantSquare = SquareName
			return
		}
	}
}

func (g *Game) updatePassantCoords(pawn *pawn, endingCoords Coords) Coords {
	verticalOffset := -1
	if pawn.GetPieceColor() == black {
		verticalOffset = 1
	}

	return Coords{Row: endingCoords.Row - verticalOffset, Col: endingCoords.Col}
}

func (g *Game) validateCastling(endAt Coords, king *king) error {
	// ending Squares after castle
	c1Coords := Coords{Row: 7, Col: 2}
	g1Coords := Coords{Row: 7, Col: 6}
	c8Coords := Coords{Row: 0, Col: 2}
	g8Coords := Coords{Row: 0, Col: 6}
	// goes through check
	d1Coords := Coords{Row: 7, Col: 3}
	f1Coords := Coords{Row: 7, Col: 5}
	d8Coords := Coords{Row: 0, Col: 3}
	f8Coords := Coords{Row: 0, Col: 5}
	// starting king Coords
	e1Coords := Coords{Row: 7, Col: 4}
	e8Coords := Coords{Row: 0, Col: 4}

	for r, row := range g.Board.Squares {
		for c, Square := range row {
			PieceAtSquare := Square.PieceAt
			if PieceAtSquare.GetPieceColor() == king.GetPieceColor() {
				continue
			}
			SquaresAttacked := PieceAtSquare.GetAvailableMoves(Coords{Row: r, Col: c}, g)
			switch PieceAtSquare.(type) {
			case *pawn:
				if PieceAtSquare.GetPieceColor() == white {
					if r-1 < 0 {
						break
					}
					if c-1 >= 0 {
						SquaresAttacked = append(SquaresAttacked, Coords{Row: r - 1, Col: c - 1})
					}
					if c+1 <= 7 {
						SquaresAttacked = append(SquaresAttacked, Coords{Row: r - 1, Col: c + 1})
					}
				} else if PieceAtSquare.GetPieceColor() == black {
					if r+1 > 7 {
						break
					}
					if c-1 >= 0 {
						SquaresAttacked = append(SquaresAttacked, Coords{Row: r + 1, Col: c - 1})
					}
					if c+1 <= 7 {
						SquaresAttacked = append(SquaresAttacked, Coords{Row: r + 1, Col: c + 1})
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
