package game

import (
	"errors"
)

var (
	ErrUnknownPieceCode = errors.New("unknown Piece")
	ErrInvalidMove      = errors.New("invalid Move")
)

type color int

const (
	black color = iota
	white
	noColor
)

type Piece interface {
	GetAvailableMoves(pos Coords, game *Game) []Coords
	GetPieceColor() color
	getPieceVal() int
	GetPieceRune() rune
	String() string
}
