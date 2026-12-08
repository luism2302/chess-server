package game

import (
	"fmt"
	"strconv"
	"strings"
)

type Board struct {
	Squares [][]Square
	Coords  map[string]Coords
}

type Square struct {
	PieceAt    Piece
	IsOccupied bool
}

type Coords struct {
	Row int
	Col int
}

var (
	border = "+  -  -  -  -  -  -  -  -  +\n"
	cols   = "   a   b  c  d  e  f  g  h  "
)

var letterToCol = map[rune]int{
	'a': 0,
	'b': 1,
	'c': 2,
	'd': 3,
	'e': 4,
	'f': 5,
	'g': 6,
	'h': 7,
}

func initializeCoordsMap() map[string]Coords {
	m := make(map[string]Coords)
	var builder strings.Builder
	for ch := 'a'; ch <= 'h'; ch++ {
		colCoord := letterToCol[ch]
		for rowCoord := 8; rowCoord >= 1; rowCoord-- {
			row := strconv.Itoa(rowCoord)
			builder.WriteRune(ch)
			builder.WriteString(row)
			key := builder.String()
			m[key] = Coords{Row: 8 - rowCoord, Col: colCoord}
			builder.Reset()
		}
	}
	return m
}

func (s Square) String() string {
	return fmt.Sprintf("Square{PieceAt: %s, IsOccupied: %t}", s.PieceAt.String(), s.IsOccupied)
}
