package game

import "fmt"

const (
	BishopVal = 3
)

type bishop struct {
	color     color
	val       int
	PieceRune rune
}

func newBishop(color color) *bishop {
	var PieceRune rune
	switch color {
	case white:
		PieceRune = '\u2657'
	case black:
		PieceRune = '\u265D'
	}

	return &bishop{
		color:     color,
		val:       BishopVal,
		PieceRune: PieceRune,
	}
}

func (b *bishop) GetAvailableMoves(pos Coords, game *Game) []Coords {
	lenBoard := 8
	upOffset := -1
	downOffset := 1
	leftOffset := -1
	rightOffset := 1

	moves := []Coords{}

	// rightUp diag
	for i := 1; i < lenBoard; i++ {
		targetRow := pos.Row + i*upOffset
		targetCol := pos.Col + i*rightOffset

		if targetRow < 0 || targetCol > 7 {
			break
		}
		targetSquare := game.Board.Squares[targetRow][targetCol]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != b.GetPieceColor() {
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
			if targetSquare.PieceAt.GetPieceColor() != b.GetPieceColor() {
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
			if targetSquare.PieceAt.GetPieceColor() != b.GetPieceColor() {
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
			if targetSquare.PieceAt.GetPieceColor() != b.GetPieceColor() {
				moves = append(moves, Coords{Row: targetRow, Col: targetCol})
			}
			break
		}
		moves = append(moves, Coords{Row: targetRow, Col: targetCol})
	}

	return moves
}

func (b *bishop) getPieceVal() int {
	return b.val
}

func (b *bishop) GetPieceColor() color {
	return b.color
}

func (b *bishop) GetPieceRune() rune {
	return b.PieceRune
}

func (b *bishop) String() string {
	return fmt.Sprintf("Bishop{color: %v}", b.color)
}
