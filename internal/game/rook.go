package game

import "fmt"

const (
	RookVal = 5
)

type rook struct {
	color     color
	val       int
	PieceRune rune
}

func newRook(color color) *rook {
	var PieceRune rune
	switch color {
	case white:
		PieceRune = '\u2656'
	case black:
		PieceRune = '\u265C'
	}
	return &rook{
		color:     color,
		val:       RookVal,
		PieceRune: PieceRune,
	}
}

func (r *rook) GetAvailableMoves(pos Coords, game *Game) []Coords {
	lenBoard := 8
	upOffset := -1
	downOffset := 1
	leftOffset := -1
	rightOffset := 1

	moves := []Coords{}

	// up
	for i := 1; i < lenBoard; i++ {
		targetRow := pos.Row + i*upOffset

		if targetRow < 0 {
			break
		}

		targetSquare := game.Board.Squares[targetRow][pos.Col]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != r.GetPieceColor() {
				moves = append(moves, Coords{Row: targetRow, Col: pos.Col})
			}
			break
		}
		moves = append(moves, Coords{Row: targetRow, Col: pos.Col})
	}

	// down
	for i := 1; i < lenBoard; i++ {
		targetRow := pos.Row + i*downOffset

		if targetRow > 7 {
			break
		}

		targetSquare := game.Board.Squares[targetRow][pos.Col]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != r.GetPieceColor() {
				moves = append(moves, Coords{Row: targetRow, Col: pos.Col})
			}
			break
		}
		moves = append(moves, Coords{Row: targetRow, Col: pos.Col})
	}

	// left
	for i := 1; i < lenBoard; i++ {
		targetCol := pos.Col + i*leftOffset

		if targetCol < 0 {
			break
		}
		targetSquare := game.Board.Squares[pos.Row][targetCol]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != r.GetPieceColor() {
				moves = append(moves, Coords{Row: pos.Row, Col: targetCol})
			}
			break
		}
		moves = append(moves, Coords{Row: pos.Row, Col: targetCol})
	}

	// right
	for i := 1; i < lenBoard; i++ {
		targetCol := pos.Col + i*rightOffset

		if targetCol > 7 {
			break
		}
		targetSquare := game.Board.Squares[pos.Row][targetCol]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != r.GetPieceColor() {
				moves = append(moves, Coords{Row: pos.Row, Col: targetCol})
			}
			break
		}
		moves = append(moves, Coords{Row: pos.Row, Col: targetCol})
	}

	return moves
}

func (r *rook) getPieceVal() int {
	return r.val
}

func (r *rook) GetPieceColor() color {
	return r.color
}

func (r *rook) GetPieceRune() rune {
	return r.PieceRune
}

func (r *rook) String() string {
	return fmt.Sprintf("Rook{color: %v}", r.color)
}
