package game

import (
	"errors"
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

type Status int

const (
	InProgress Status = iota
	Check
	CheckMate
	StaleMate
)

type Game struct {
	Board               Board
	blackCastlingRights castlingRights
	whiteCastlingRights castlingRights
	enPassantSquare     string
	ColorTurn           color
	Status              Status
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
	game.Status = InProgress
	return game, nil
}

func (g *Game) Update(move string) error {
	startingCoords, endingCoords, pieceToPromoteTo, err := g.validateMove(move)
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

	legalMoves := g.LegalMoves(startingCoords, pieceToPromoteTo)

	if slices.Contains(legalMoves, endingCoords) {
		g.applyMove(PieceAtStart, startingCoords, endingCoords, pieceToPromoteTo)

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

	if !g.hasLegalMoves(g.ColorTurn) {
		if g.isInCheck(g.ColorTurn) {
			g.Status = CheckMate
		} else {
			g.Status = StaleMate
		}
	}
	return nil
}

func (g *Game) hasLegalMoves(clr color) bool {
	for r, row := range g.Board.Squares {
		for c, square := range row {
			if !square.IsOccupied || square.PieceAt.GetPieceColor() != clr {
				continue
			}
			moves := g.LegalMoves(Coords{Row: r, Col: c}, square.PieceAt)
			if len(moves) > 0 {
				return true
			}
		}
	}

	return false
}

func (g *Game) validateMove(move string) (Coords, Coords, Piece, error) {
	trimmed := strings.ReplaceAll(move, " ", "")

	if len(trimmed) > 6 || len(trimmed) < 5 {
		return Coords{}, Coords{}, nil, ErrInvalidMove
	}

	parts := strings.Split(trimmed, "-")

	if len(parts) != 2 {
		return Coords{}, Coords{}, nil, ErrInvalidMove
	}

	startingPos, endingPos := parts[0], parts[1]
	if len(startingPos) != 2 || len(endingPos) > 3 || len(endingPos) < 2 {
		return Coords{}, Coords{}, nil, ErrInvalidMove
	}

	startingPosCoords, ok := g.Board.Coords[startingPos]
	if !ok {
		return Coords{}, Coords{}, nil, ErrInvalidMove
	}

	var pieceToPromoteTo rune
	if len(endingPos) == 3 {
		pieceToPromoteTo = []rune(endingPos)[len(endingPos)-1]
		endingPos = endingPos[:len(endingPos)-1]
	}

	endingPosCoords, ok := g.Board.Coords[endingPos]
	if !ok {
		return Coords{}, Coords{}, nil, ErrInvalidMove
	}

	var piece Piece
	colorPromotion := g.ColorTurn
	switch pieceToPromoteTo {
	case 'q':
		piece = newQueen(colorPromotion)
	case 'r':
		piece = newRook(colorPromotion)
	case 'k':
		piece = newKnight(colorPromotion)
	case 'b':
		piece = newBishop(colorPromotion)
	}
	return startingPosCoords, endingPosCoords, piece, nil
}

func (g *Game) GetPieceAtCoords(startCoords Coords) Piece {
	Piece := g.Board.Squares[startCoords.Row][startCoords.Col].PieceAt
	return Piece
}

func (g *Game) applyMove(PieceMoved Piece, startAt Coords, endAt Coords, pieceToPromoteTo Piece) {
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

		// promotion
		if v.GetPieceColor() == white && endAt.Row == 0 && pieceToPromoteTo != nil {
			updatedPromotionSquare := Square{PieceAt: pieceToPromoteTo, IsOccupied: true}
			g.Board.Squares[endAt.Row][endAt.Col] = updatedPromotionSquare
			break
		} else if v.GetPieceColor() == black && endAt.Row == 7 && pieceToPromoteTo != nil {
			updatedPromotionSquare := Square{PieceAt: pieceToPromoteTo, IsOccupied: true}
			g.Board.Squares[endAt.Row][endAt.Col] = updatedPromotionSquare
			break
		}
	case *king:
		if distance(startAt.Col, endAt.Col) == 2 {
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
}

func (g *Game) isSquareAttacked(squareCoords Coords, byColor color) bool {
	for r, row := range g.Board.Squares {
		for c, square := range row {
			piece := square.PieceAt
			if piece.GetPieceColor() != byColor || !square.IsOccupied {
				continue
			}
			squaresAttacked := []Coords{}
			switch piece.(type) {
			case *pawn:
				if piece.GetPieceColor() == white {
					if r-1 < 0 {
						break
					}
					if c-1 >= 0 {
						squaresAttacked = append(squaresAttacked, Coords{Row: r - 1, Col: c - 1})
					}
					if c+1 <= 7 {
						squaresAttacked = append(squaresAttacked, Coords{Row: r - 1, Col: c + 1})
					}
				} else if piece.GetPieceColor() == black {
					if r+1 > 7 {
						break
					}
					if c-1 >= 0 {
						squaresAttacked = append(squaresAttacked, Coords{Row: r + 1, Col: c - 1})
					}
					if c+1 <= 7 {
						squaresAttacked = append(squaresAttacked, Coords{Row: r + 1, Col: c + 1})
					}
				}
			default:
				squaresAttacked = piece.GetAvailableMoves(Coords{Row: r, Col: c}, g)
			}

			if slices.Contains(squaresAttacked, squareCoords) {
				return true
			}
		}
	}

	return false
}

func (g *Game) LegalMoves(startingCoords Coords, pieceToPromoteTo Piece) []Coords {
	startingSquare := g.Board.Squares[startingCoords.Row][startingCoords.Col]
	if !startingSquare.IsOccupied {
		return nil
	}

	pieceToMove := startingSquare.PieceAt
	pseudoMoves := pieceToMove.GetAvailableMoves(startingCoords, g)
	legalMoves := []Coords{}

	for _, move := range pseudoMoves {
		switch v := pieceToMove.(type) {
		case *king:
			if distance(startingCoords.Col, move.Col) == 2 {
				// castle move
				if err := g.validateCastling(move, v); err != nil {
					continue
				}
			}
		}

		simulatedGame := g.clone()
		simulatedGame.applyMove(pieceToMove, startingCoords, move, pieceToPromoteTo)
		if !simulatedGame.isInCheck(pieceToMove.GetPieceColor()) {
			legalMoves = append(legalMoves, move)
		}

	}
	return legalMoves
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
	if g.isInCheck(king.GetPieceColor()) {
		return ErrInvalidMove
	}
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

	var attackedBy color
	if king.GetPieceColor() == white {
		attackedBy = black
	} else {
		attackedBy = white
	}

	switch endAt {
	case c1Coords:
		if g.isSquareAttacked(d1Coords, attackedBy) {
			return ErrInvalidMove
		}
		if g.isSquareAttacked(c1Coords, attackedBy) {
			return ErrInvalidMove
		}
	case g1Coords:
		if g.isSquareAttacked(f1Coords, attackedBy) {
			return ErrInvalidMove
		}
		if g.isSquareAttacked(g1Coords, attackedBy) {
			return ErrInvalidMove
		}
	case c8Coords:
		if g.isSquareAttacked(d8Coords, attackedBy) {
			return ErrInvalidMove
		}
		if g.isSquareAttacked(c8Coords, attackedBy) {
			return ErrInvalidMove
		}
	case g8Coords:
		if g.isSquareAttacked(f8Coords, attackedBy) {
			return ErrInvalidMove
		}
		if g.isSquareAttacked(g8Coords, attackedBy) {
			return ErrInvalidMove
		}

	}

	return nil
}

func (g *Game) findKing(clr color) Coords {
	for r, row := range g.Board.Squares {
		for c, square := range row {
			if k, ok := square.PieceAt.(*king); ok {
				if k.GetPieceColor() == clr {
					return Coords{Row: r, Col: c}
				}
			}
		}
	}
	return Coords{}
}

func (g *Game) isInCheck(clr color) bool {
	kingCoords := g.findKing(clr)
	var attackedBy color
	if clr == white {
		attackedBy = black
	} else {
		attackedBy = white
	}

	if g.isSquareAttacked(kingCoords, attackedBy) {
		return true
	}

	return false
}

func (g *Game) IsPromotion(startingCoords, endingCoords Coords) bool {
	startingSquare := g.Board.Squares[startingCoords.Row][startingCoords.Col]

	if !startingSquare.IsOccupied {
		return false
	}

	pieceAtStart := startingSquare.PieceAt
	if _, ok := pieceAtStart.(*pawn); !ok {
		return false
	}

	switch pieceAtStart.GetPieceColor() {
	case white:
		if endingCoords.Row == 0 {
			return true
		}
	case black:
		if endingCoords.Row == 7 {
			return true
		}
	}

	return false
}

func (g *Game) clone() *Game {
	c := *g

	c.Board.Squares = make([][]Square, len(g.Board.Squares))
	for i, row := range g.Board.Squares {
		c.Board.Squares[i] = slices.Clone(row)
	}

	return &c
}
