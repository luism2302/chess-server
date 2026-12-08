package game

import "fmt"

const (
	KnightVal = 2
)

type knight struct {
	color     color
	val       int
	PieceRune rune
}

func newKnight(color color) *knight {
	var PieceRune rune
	switch color {
	case white:
		PieceRune = '\u2658'
	case black:
		PieceRune = '\u265E'
	}

	return &knight{
		color:     color,
		val:       KnightVal,
		PieceRune: PieceRune,
	}
}

func (k *knight) GetAvailableMoves(pos Coords, game *Game) []Coords {
	// two up one left
	moves := []Coords{}
	if pos.Row-2 >= 0 && pos.Col-1 >= 0 {
		targetSquare := game.Board.Squares[pos.Row-2][pos.Col-1]
		if !targetSquare.IsOccupied || targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
			moves = append(moves, Coords{Row: pos.Row - 2, Col: pos.Col - 1})
		}
	}
	// two up one right
	if pos.Row-2 >= 0 && pos.Col+1 <= 7 {
		targetSquare := game.Board.Squares[pos.Row-2][pos.Col+1]
		if !targetSquare.IsOccupied || targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
			moves = append(moves, Coords{Row: pos.Row - 2, Col: pos.Col + 1})
		}
	}
	// two down one left
	if pos.Row+2 <= 7 && pos.Col-1 >= 0 {
		targetSquare := game.Board.Squares[pos.Row+2][pos.Col-1]
		if !targetSquare.IsOccupied || targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
			moves = append(moves, Coords{Row: pos.Row + 2, Col: pos.Col - 1})
		}
	}
	// two down one right
	if pos.Row+2 <= 7 && pos.Col+1 <= 7 {
		targetSquare := game.Board.Squares[pos.Row+2][pos.Col+1]
		if !targetSquare.IsOccupied || targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
			moves = append(moves, Coords{Row: pos.Row + 2, Col: pos.Col + 1})
		}
	}
	// one up two left
	if pos.Row-1 >= 0 && pos.Col-2 >= 0 {
		targetSquare := game.Board.Squares[pos.Row-1][pos.Col-2]
		if !targetSquare.IsOccupied || targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
			moves = append(moves, Coords{Row: pos.Row - 1, Col: pos.Col - 2})
		}
	}
	// one up two right
	if pos.Row-1 >= 0 && pos.Col+2 <= 7 {
		targetSquare := game.Board.Squares[pos.Row-1][pos.Col+2]
		if !targetSquare.IsOccupied || targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
			moves = append(moves, Coords{Row: pos.Row - 1, Col: pos.Col + 2})
		}
	}
	// one down two left
	if pos.Row+1 <= 7 && pos.Col-2 >= 0 {
		targetSquare := game.Board.Squares[pos.Row+1][pos.Col-2]
		if !targetSquare.IsOccupied || targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
			moves = append(moves, Coords{Row: pos.Row + 1, Col: pos.Col - 2})
		}
	}
	// one down two right
	if pos.Row+1 <= 7 && pos.Col+2 <= 7 {
		targetSquare := game.Board.Squares[pos.Row+1][pos.Col+2]
		if !targetSquare.IsOccupied || targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
			moves = append(moves, Coords{Row: pos.Row + 1, Col: pos.Col + 2})
		}
	}

	return moves
}

func (k *knight) getPieceVal() int {
	return k.val
}

func (k *knight) GetPieceColor() color {
	return k.color
}

func (k *knight) GetPieceRune() rune {
	return k.PieceRune
}

func (k *knight) String() string {
	return fmt.Sprintf("Knight{color: %v}", k.color)
}
