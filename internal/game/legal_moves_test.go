package game

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// coordsOf convierte notación ("e4") en Coords y falla si la casilla no existe,
// para no caer en el {0, 0} (a8) que devuelve el mapa con una clave inválida.
func coordsOf(t *testing.T, g *Game, squares ...string) []Coords {
	t.Helper()

	result := make([]Coords, 0, len(squares))
	for _, sq := range squares {
		c, ok := g.Board.Coords[sq]
		require.True(t, ok, "unknown square %q", sq)
		result = append(result, c)
	}

	return result
}

func TestUpdateRejectsIllegalMoves(t *testing.T) {
	type testCase struct {
		name        string
		startingFEN string
		move        string
	}

	testCases := []testCase{
		// Enroque estando en jaque: el rey termina en una casilla no atacada,
		// así que solo la comprobación de jaque previo lo rechaza.
		{
			name:        "white king side castle while in check",
			startingFEN: "4r2k/8/8/8/8/8/8/R3K2R w KQ - 0 1",
			move:        "e1-g1",
		},
		{
			name:        "white queen side castle while in check",
			startingFEN: "4r2k/8/8/8/8/8/8/R3K2R w KQ - 0 1",
			move:        "e1-c1",
		},
		{
			name:        "black king side castle while in check",
			startingFEN: "r3k2r/8/8/8/8/8/8/K3R3 b kq - 0 1",
			move:        "e8-g8",
		},
		{
			name:        "black queen side castle while in check",
			startingFEN: "r3k2r/8/8/8/8/8/8/K3R3 b kq - 0 1",
			move:        "e8-c8",
		},

		// Enroque a través de una casilla vacía atacada solo por un peón. El peón está
		// en la columna e para que su avance no apunte al destino del rey (g1, c1...):
		// así solo cuenta el ataque en diagonal sobre una casilla vacía.
		{
			name:        "white king side castle through f1 attacked by black pawn on e2",
			startingFEN: "4k3/8/8/8/8/8/4p3/4K2R w K - 0 1",
			move:        "e1-g1",
		},
		{
			name:        "white queen side castle through d1 attacked by black pawn on e2",
			startingFEN: "4k3/8/8/8/8/8/4p3/R3K3 w Q - 0 1",
			move:        "e1-c1",
		},
		{
			name:        "black king side castle through f8 attacked by white pawn on e7",
			startingFEN: "4k2r/4P3/8/8/8/8/8/4K3 b k - 0 1",
			move:        "e8-g8",
		},
		{
			name:        "black queen side castle through d8 attacked by white pawn on e7",
			startingFEN: "r3k3/4P3/8/8/8/8/8/4K3 b q - 0 1",
			move:        "e8-c8",
		},

		// Ataque de peón por la diagonal izquierda (columna - 1).
		{
			name:        "black king moves to e7 attacked by white pawn on f6 (left diagonal)",
			startingFEN: "4k3/8/5P2/8/8/8/8/4K3 b - - 0 1",
			move:        "e8-e7",
		},
		{
			name:        "white king moves to e2 attacked by black pawn on f3 (left diagonal)",
			startingFEN: "4k3/8/8/8/8/5p2/8/4K3 w - - 0 1",
			move:        "e1-e2",
		},

		// Sin casilla al paso, el mapa devuelve {0, 0} (a8) para la clave "".
		{
			name:        "white pawn on b7 cannot move to empty a8 without en passant square",
			startingFEN: "4k3/1P6/8/8/8/8/8/4K3 w - - 0 1",
			move:        "b7-a8",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			g, err := New(tc.startingFEN)
			require.NoError(t, err, "error starting game")

			before := g.clone()

			err = g.Update(tc.move)
			assert.ErrorIs(t, err, ErrInvalidMove, "expected move %s to be rejected", tc.move)
			assert.Equal(t, before, g, "game state changed after a rejected move")
		})
	}
}

func TestQueenSideCastleAllowedWithB1B8Attacked(t *testing.T) {
	type testCase struct {
		name          string
		startingFEN   string
		move          string
		kingSquare    string
		rookSquare    string
		expectedEmpty []string
		kingColor     color
		expectedTurn  color
	}

	testCases := []testCase{
		{
			name:          "white queen side castle with b1 attacked by black rook on b8",
			startingFEN:   "1r2k3/8/8/8/8/8/8/R3K3 w Q - 0 1",
			move:          "e1-c1",
			kingSquare:    "c1",
			rookSquare:    "d1",
			expectedEmpty: []string{"a1", "b1", "e1"},
			kingColor:     white,
			expectedTurn:  black,
		},
		{
			name:          "black queen side castle with b8 attacked by white rook on b1",
			startingFEN:   "r3k3/8/8/8/8/8/8/1R2K3 b q - 0 1",
			move:          "e8-c8",
			kingSquare:    "c8",
			rookSquare:    "d8",
			expectedEmpty: []string{"a8", "b8", "e8"},
			kingColor:     black,
			expectedTurn:  white,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			g, err := New(tc.startingFEN)
			require.NoError(t, err, "error starting game")

			err = g.Update(tc.move)
			require.NoError(t, err, "expected castle %s to be accepted", tc.move)

			kingCoords := coordsOf(t, g, tc.kingSquare)[0]
			rookCoords := coordsOf(t, g, tc.rookSquare)[0]

			assert.Equal(t, newKing(tc.kingColor), g.GetPieceAtCoords(kingCoords), "expected king on %s", tc.kingSquare)
			assert.Equal(t, newRook(tc.kingColor), g.GetPieceAtCoords(rookCoords), "expected rook on %s", tc.rookSquare)
			for _, sq := range coordsOf(t, g, tc.expectedEmpty...) {
				assert.False(t, g.Board.Squares[sq.Row][sq.Col].IsOccupied, "expected %s to be empty", g.CoordsToNotation(sq))
			}
			assert.Equal(t, tc.expectedTurn, g.ColorTurn, "expected turn to change")
		})
	}
}

func TestLegalMovesExactList(t *testing.T) {
	type testCase struct {
		name          string
		startingFEN   string
		from          string
		expectedMoves []string
	}

	testCases := []testCase{
		{
			name:          "white pawn on e2 does not capture own knight on f3",
			startingFEN:   "4k3/8/8/8/8/5N2/4P3/4K3 w - - 0 1",
			from:          "e2",
			expectedMoves: []string{"e3", "e4"},
		},
		// Rey blanco en jaque por la torre de a1 a lo largo de la fila 1.
		{
			name:        "king in check only steps off the attacked rank",
			startingFEN: "4k3/8/8/8/8/8/3N4/r3K3 w - - 0 1",
			from:        "e1",
			// d1 está atacada por la torre; f1 queda atacada en cuanto el rey
			// sale de e1 (rayos x); d2 está ocupada por el caballo propio.
			expectedMoves: []string{"e2", "f2"},
		},
		{
			name:        "knight can only block the check on b1",
			startingFEN: "4k3/8/8/8/8/8/3N4/r3K3 w - - 0 1",
			from:        "d2",
			// b3, c4, e4, f3 y f1 no resuelven el jaque.
			expectedMoves: []string{"b1"},
		},
		{
			name:        "piece that can capture the checking piece",
			startingFEN: "4k3/8/8/8/8/1N6/8/r3K3 w - - 0 1",
			from:        "b3",
			// Capturar en a1 o bloquear en c1 resuelven el jaque; el resto no.
			expectedMoves: []string{"a1", "c1"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			g, err := New(tc.startingFEN)
			require.NoError(t, err, "error starting game")

			from := coordsOf(t, g, tc.from)[0]
			before := g.clone()

			got := g.LegalMoves(from, nil)

			assert.ElementsMatch(t, coordsOf(t, g, tc.expectedMoves...), got, "unexpected legal moves from %s", tc.from)
			assert.Equal(t, before, g, "legalMoves must not change the game")
		})
	}
}
