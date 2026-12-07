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

func (e *empty) getAvailableMoves(pos coords, game *Game) []coords {
	return []coords{}
}

func (e *empty) getPieceVal() int {
	return e.val
}

func (e *empty) getPieceColor() color {
	return e.color
}

func (e *empty) getPieceRune() rune {
	return e.PieceRune
}

func (e *empty) String() string {
	return "Empty{}"
}
