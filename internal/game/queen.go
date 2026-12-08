package game

import "fmt"

const (
	QueenVal = 9
)

type queen struct {
	color     color
	val       int
	PieceRune rune
}

func newQueen(color color) *queen {
	var PieceRune rune
	switch color {
	case white:
		PieceRune = '\u2655'
	case black:
		PieceRune = '\u265B'
	}
	return &queen{
		color:     color,
		val:       QueenVal,
		PieceRune: PieceRune,
	}
}

func (q *queen) GetAvailableMoves(pos Coords, game *Game) []Coords {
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
			if targetSquare.PieceAt.GetPieceColor() != q.GetPieceColor() {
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
			if targetSquare.PieceAt.GetPieceColor() != q.GetPieceColor() {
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
			if targetSquare.PieceAt.GetPieceColor() != q.GetPieceColor() {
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
			if targetSquare.PieceAt.GetPieceColor() != q.GetPieceColor() {
				moves = append(moves, Coords{Row: pos.Row, Col: targetCol})
			}
			break
		}
		moves = append(moves, Coords{Row: pos.Row, Col: targetCol})
	}

	for i := 1; i < lenBoard; i++ {
		targetRow := pos.Row + i*upOffset
		targetCol := pos.Col + i*rightOffset

		if targetRow < 0 || targetCol > 7 {
			break
		}
		targetSquare := game.Board.Squares[targetRow][targetCol]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != q.GetPieceColor() {
				moves = append(moves, Coords{Row: targetRow, Col: targetCol})
			}
			break
		}
		moves = append(moves, Coords{Row: targetRow, Col: targetCol})
	}

	// downRight diag
	for i := 1; i < lenBoard; i++ {
		targetRow := pos.Row + i*downOffset
		targetCol := pos.Col + i*rightOffset

		if targetRow > 7 || targetCol > 7 {
			break
		}
		targetSquare := game.Board.Squares[targetRow][targetCol]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != q.GetPieceColor() {
				moves = append(moves, Coords{Row: targetRow, Col: targetCol})
			}
			break
		}
		moves = append(moves, Coords{Row: targetRow, Col: targetCol})
	}

	// upLeft diag
	for i := 1; i < lenBoard; i++ {
		targetRow := pos.Row + i*upOffset
		targetCol := pos.Col + i*leftOffset

		if targetRow < 0 || targetCol < 0 {
			break
		}
		targetSquare := game.Board.Squares[targetRow][targetCol]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != q.GetPieceColor() {
				moves = append(moves, Coords{Row: targetRow, Col: targetCol})
			}
			break
		}
		moves = append(moves, Coords{Row: targetRow, Col: targetCol})
	}

	// downLeft diag
	for i := 1; i < lenBoard; i++ {
		targetRow := pos.Row + i*downOffset
		targetCol := pos.Col + i*leftOffset

		if targetRow > 7 || targetCol < 0 {
			break
		}
		targetSquare := game.Board.Squares[targetRow][targetCol]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != q.GetPieceColor() {
				moves = append(moves, Coords{Row: targetRow, Col: targetCol})
			}
			break
		}
		moves = append(moves, Coords{Row: targetRow, Col: targetCol})
	}

	return moves
}

func (q *queen) getPieceVal() int {
	return q.val
}

func (q *queen) GetPieceColor() color {
	return q.color
}

func (q *queen) GetPieceRune() rune {
	return q.PieceRune
}

func (q *queen) String() string {
	return fmt.Sprintf("Queen{color: %v}", q.color)
}
