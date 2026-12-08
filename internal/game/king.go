package game

import "fmt"

const (
	KingVal = 20
)

type king struct {
	color     color
	val       int
	PieceRune rune
}

func newKing(color color) *king {
	var PieceRune rune
	switch color {
	case white:
		PieceRune = '\u2654'
	case black:
		PieceRune = '\u265A'
	}

	return &king{
		color:     color,
		val:       KingVal,
		PieceRune: PieceRune,
	}
}

func (k *king) GetAvailableMoves(pos Coords, game *Game) []Coords {
	upOffset := -1
	downOffset := 1
	leftOffset := -1
	rightOffset := 1

	moves := []Coords{}

	// up
	if pos.Row+upOffset >= 0 {
		targetSquare := game.Board.Squares[pos.Row+upOffset][pos.Col]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
				moves = append(moves, Coords{Row: pos.Row + upOffset, Col: pos.Col})
			}
		} else {
			moves = append(moves, Coords{Row: pos.Row + upOffset, Col: pos.Col})
		}
	}

	// down
	if pos.Row+downOffset <= 7 {
		targetSquare := game.Board.Squares[pos.Row+downOffset][pos.Col]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
				moves = append(moves, Coords{Row: pos.Row + downOffset, Col: pos.Col})
			}
		} else {
			moves = append(moves, Coords{Row: pos.Row + downOffset, Col: pos.Col})
		}
	}

	// left
	if pos.Col+leftOffset >= 0 {
		targetSquare := game.Board.Squares[pos.Row][pos.Col+leftOffset]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
				moves = append(moves, Coords{Row: pos.Row, Col: pos.Col + leftOffset})
			}
		} else {
			moves = append(moves, Coords{Row: pos.Row, Col: pos.Col + leftOffset})
		}
	}

	// right
	if pos.Col+rightOffset <= 7 {
		targetSquare := game.Board.Squares[pos.Row][pos.Col+rightOffset]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
				moves = append(moves, Coords{Row: pos.Row, Col: pos.Col + rightOffset})
			}
		} else {
			moves = append(moves, Coords{Row: pos.Row, Col: pos.Col + rightOffset})
		}
	}

	// upRight diag
	if pos.Col+rightOffset <= 7 && pos.Row+upOffset >= 0 {
		targetSquare := game.Board.Squares[pos.Row+upOffset][pos.Col+rightOffset]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
				moves = append(moves, Coords{Row: pos.Row + upOffset, Col: pos.Col + rightOffset})
			}
		} else {
			moves = append(moves, Coords{Row: pos.Row + upOffset, Col: pos.Col + rightOffset})
		}
	}

	// downRight diag
	if pos.Col+rightOffset <= 7 && pos.Row+downOffset <= 7 {
		targetSquare := game.Board.Squares[pos.Row+downOffset][pos.Col+rightOffset]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
				moves = append(moves, Coords{Row: pos.Row + downOffset, Col: pos.Col + rightOffset})
			}
		} else {
			moves = append(moves, Coords{Row: pos.Row + downOffset, Col: pos.Col + rightOffset})
		}
	}

	// upLeft diag
	if pos.Col+leftOffset >= 0 && pos.Row+upOffset >= 0 {
		targetSquare := game.Board.Squares[pos.Row+upOffset][pos.Col+leftOffset]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
				moves = append(moves, Coords{Row: pos.Row + upOffset, Col: pos.Col + leftOffset})
			}
		} else {
			moves = append(moves, Coords{Row: pos.Row + upOffset, Col: pos.Col + leftOffset})
		}
	}

	// downLeft diag
	if pos.Col+leftOffset >= 0 && pos.Row+downOffset <= 7 {
		targetSquare := game.Board.Squares[pos.Row+downOffset][pos.Col+leftOffset]
		if targetSquare.IsOccupied {
			if targetSquare.PieceAt.GetPieceColor() != k.GetPieceColor() {
				moves = append(moves, Coords{Row: pos.Row + downOffset, Col: pos.Col + leftOffset})
			}
		} else {
			moves = append(moves, Coords{Row: pos.Row + downOffset, Col: pos.Col + leftOffset})
		}
	}

	// castling
	switch k.GetPieceColor() {
	case white:
		if game.whiteCastlingRights.canQueenSide {
			if pos.Col+2*leftOffset >= 0 && !game.Board.Squares[pos.Row][pos.Col+leftOffset].IsOccupied && !game.Board.Squares[pos.Row][pos.Col+2*leftOffset].IsOccupied && !game.Board.Squares[pos.Row][pos.Col+3*leftOffset].IsOccupied {
				moves = append(moves, Coords{Row: 7, Col: 2})
			}
		}
		if game.whiteCastlingRights.canKingSide {
			if pos.Col+2*rightOffset >= 0 && !game.Board.Squares[pos.Row][pos.Col+rightOffset].IsOccupied && !game.Board.Squares[pos.Row][pos.Col+2*rightOffset].IsOccupied {
				moves = append(moves, Coords{Row: 7, Col: 6})
			}
		}
	case black:
		if game.blackCastlingRights.canQueenSide {
			if pos.Col+2*leftOffset >= 0 && !game.Board.Squares[pos.Row][pos.Col+leftOffset].IsOccupied && !game.Board.Squares[pos.Row][pos.Col+2*leftOffset].IsOccupied && !game.Board.Squares[pos.Row][pos.Col+3*leftOffset].IsOccupied {
				moves = append(moves, Coords{Row: 0, Col: 2})
			}
		}
		if game.blackCastlingRights.canKingSide {
			if pos.Col+2*rightOffset >= 0 && !game.Board.Squares[pos.Row][pos.Col+rightOffset].IsOccupied && !game.Board.Squares[pos.Row][pos.Col+2*rightOffset].IsOccupied {
				moves = append(moves, Coords{Row: 0, Col: 6})
			}
		}

	}

	return moves
}

func (k *king) getPieceVal() int {
	return k.val
}

func (k *king) GetPieceColor() color {
	return k.color
}

func (k *king) GetPieceRune() rune {
	return k.PieceRune
}

func (k *king) String() string {
	return fmt.Sprintf("King{color: %v}", k.color)
}
