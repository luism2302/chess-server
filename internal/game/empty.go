package game

const (
	EmptyVal = 0
)

type empty struct {
	color     color
	val       int
	PieceRune rune
}

func newEmpty() *empty {
	return &empty{
		color:     noColor,
		val:       EmptyVal,
		PieceRune: '\u25AA',
	}
}

func (e *empty) GetAvailableMoves(pos Coords, game *Game) []Coords {
	return []Coords{}
}

func (e *empty) getPieceVal() int {
	return e.val
}

func (e *empty) GetPieceColor() color {
	return e.color
}

func (e *empty) GetPieceRune() rune {
	return e.PieceRune
}

func (e *empty) String() string {
	return "Empty{}"
}
