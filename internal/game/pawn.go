package game

import (
	"fmt"
)

const (
	PawnVal = 1
)

type pawn struct {
	color     color
	val       int
	PieceRune rune
}

func newPawn(color color) *pawn {
	var PieceRune rune
	switch color {
	case white:
		PieceRune = '\u2659'
	case black:
		PieceRune = '\u265F'
	}
	return &pawn{
		color:     color,
		val:       PawnVal,
		PieceRune: PieceRune,
	}
}

func (p *pawn) GetAvailableMoves(pos Coords, game *Game) []Coords {
	verticalOffset := -1
	horizontalOffset := 1

	if p.color == black {
		verticalOffset = 1
	}

	// upper and lower boundries
	if pos.Row+verticalOffset < 0 || pos.Row+verticalOffset > 7 {
		return []Coords{}
	}

	moves := []Coords{}
	upByOneSquare := game.Board.Squares[pos.Row+verticalOffset][pos.Col]
	upByOneRow := pos.Row + verticalOffset

	if !upByOneSquare.IsOccupied {
		moves = append(moves, Coords{Row: upByOneRow, Col: pos.Col})
	}

	// if white and in rank 6 (in the grid, not the Board notation) , this the pawn's first move, if black, check rank 1
	if p.color == white {
		if pos.Row == 6 {
			upByTwoSquare := game.Board.Squares[pos.Row+2*verticalOffset][pos.Col]
			upByTwoRow := pos.Row + 2*verticalOffset
			if !upByTwoSquare.IsOccupied && !upByOneSquare.IsOccupied {
				moves = append(moves, Coords{Row: upByTwoRow, Col: pos.Col})
			}
		}
	} else {
		if pos.Row == 1 {
			upByTwoSquare := game.Board.Squares[pos.Row+2*verticalOffset][pos.Col]
			upByTwoRow := pos.Row + 2*verticalOffset
			if !upByTwoSquare.IsOccupied && !upByOneSquare.IsOccupied {
				moves = append(moves, Coords{Row: upByTwoRow, Col: pos.Col})
			}

		}
	}

	enPassantCoords := game.Board.Coords[game.enPassantSquare]
	if pos.Col+horizontalOffset <= 7 {
		upRightSquare := game.Board.Squares[pos.Row+verticalOffset][pos.Col+horizontalOffset]
		upRightCoords := Coords{Row: pos.Row + verticalOffset, Col: pos.Col + horizontalOffset}
		if upRightSquare.IsOccupied && upRightSquare.PieceAt.GetPieceColor() != p.GetPieceColor() {
			moves = append(moves, Coords{Row: pos.Row + verticalOffset, Col: pos.Col + horizontalOffset})
		} else if game.enPassantSquare != "" && enPassantCoords == upRightCoords {
			moves = append(moves, Coords{Row: pos.Row + verticalOffset, Col: pos.Col + horizontalOffset})
		}
	}

	if pos.Col-horizontalOffset >= 0 {
		upLeftSquare := game.Board.Squares[pos.Row+verticalOffset][pos.Col-horizontalOffset]
		upLeftCoords := Coords{Row: pos.Row + verticalOffset, Col: pos.Col - horizontalOffset}
		if upLeftSquare.IsOccupied && upLeftSquare.PieceAt.GetPieceColor() != p.GetPieceColor() {
			moves = append(moves, Coords{Row: pos.Row + verticalOffset, Col: pos.Col - horizontalOffset})
		} else if game.enPassantSquare != "" && enPassantCoords == upLeftCoords {
			moves = append(moves, Coords{Row: pos.Row + verticalOffset, Col: pos.Col - horizontalOffset})
		}
	}

	// TODO: promote when row + 1 == 0 or 7 depending on color

	return moves
}

func (p *pawn) getPieceVal() int {
	return p.val
}

func (p *pawn) GetPieceColor() color {
	return p.color
}

func (p *pawn) GetPieceRune() rune {
	return p.PieceRune
}

func (p *pawn) String() string {
	return fmt.Sprintf("Pawn{color: %v}", p.color)
}
