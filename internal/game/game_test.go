package game

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateMove(t *testing.T) {
	type testCase struct {
		name                   string
		moveInput              string
		expectedStartingCoords Coords
		expectedEndingCoords   Coords
		expectedError          bool
	}

	testCases := []testCase{
		{name: "Invalid Row", moveInput: "a10-b2", expectedStartingCoords: Coords{}, expectedEndingCoords: Coords{}, expectedError: true},
		{name: "Invalid Col", moveInput: "a2-p2", expectedStartingCoords: Coords{}, expectedEndingCoords: Coords{}, expectedError: true},
		{name: "Valid With Spaces", moveInput: "        b2      -     c3", expectedStartingCoords: Coords{Row: 6, Col: 1}, expectedEndingCoords: Coords{Row: 5, Col: 2}, expectedError: false},
		{name: "Valid With No Spaces", moveInput: "h4-a1", expectedStartingCoords: Coords{Row: 4, Col: 7}, expectedEndingCoords: Coords{Row: 7, Col: 0}, expectedError: false},
		{name: "Valid Edges", moveInput: "a8-h1", expectedStartingCoords: Coords{Row: 0, Col: 0}, expectedEndingCoords: Coords{Row: 7, Col: 7}, expectedError: false},
		{name: "All Spaces", moveInput: "         ", expectedStartingCoords: Coords{}, expectedEndingCoords: Coords{}, expectedError: true},
		{name: "Blank", moveInput: "", expectedStartingCoords: Coords{}, expectedEndingCoords: Coords{}, expectedError: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			game, err := New("")
			if err != nil {
				t.Fatal(err)
			}
			gotStartingCoords, gotEndingCoords, _, err := game.validateMove(tc.moveInput)

			if tc.expectedError {
				assert.Error(t, err, "expected an error, but got nil")
			} else {
				assert.NoError(t, err, "expected a nil error")
				assert.Equal(t, tc.expectedStartingCoords, gotStartingCoords, fmt.Sprintf("expected starting Coords: %v, but got: %v", tc.expectedStartingCoords, gotStartingCoords))
				assert.Equal(t, tc.expectedEndingCoords, gotEndingCoords, fmt.Sprintf("expected ending Coords: %v, but got: %v", tc.expectedEndingCoords, gotEndingCoords))
			}
		})
	}
}

func TestParseFENRank(t *testing.T) {
	type testCase struct {
		name         string
		inputFENRank string
		expectedRank []Square
		expectedErr  bool
	}

	testCases := []testCase{
		{
			name:         "initial Board, black",
			inputFENRank: "rnbqkbnr",
			expectedRank: []Square{
				{PieceAt: newRook(black), IsOccupied: true},
				{PieceAt: newKnight(black), IsOccupied: true},
				{PieceAt: newBishop(black), IsOccupied: true},
				{PieceAt: newQueen(black), IsOccupied: true},
				{PieceAt: newKing(black), IsOccupied: true},
				{PieceAt: newBishop(black), IsOccupied: true},
				{PieceAt: newKnight(black), IsOccupied: true},
				{PieceAt: newRook(black), IsOccupied: true},
			},
			expectedErr: false,
		},
		{
			name:         "initial Board, white",
			inputFENRank: "RNBQKBNR",
			expectedRank: []Square{
				{PieceAt: newRook(white), IsOccupied: true},
				{PieceAt: newKnight(white), IsOccupied: true},
				{PieceAt: newBishop(white), IsOccupied: true},
				{PieceAt: newQueen(white), IsOccupied: true},
				{PieceAt: newKing(white), IsOccupied: true},
				{PieceAt: newBishop(white), IsOccupied: true},
				{PieceAt: newKnight(white), IsOccupied: true},
				{PieceAt: newRook(white), IsOccupied: true},
			},
			expectedErr: false,
		},
		{
			name:         "all empty",
			inputFENRank: "8",
			expectedRank: []Square{
				{PieceAt: newEmpty(), IsOccupied: false},
				{PieceAt: newEmpty(), IsOccupied: false},
				{PieceAt: newEmpty(), IsOccupied: false},
				{PieceAt: newEmpty(), IsOccupied: false},
				{PieceAt: newEmpty(), IsOccupied: false},
				{PieceAt: newEmpty(), IsOccupied: false},
				{PieceAt: newEmpty(), IsOccupied: false},
				{PieceAt: newEmpty(), IsOccupied: false},
			},
			expectedErr: false,
		},
		{
			name:         "invalid Pieces",
			inputFENRank: "rnbqktlo",
			expectedRank: []Square{},
			expectedErr:  true,
		},
		{
			name:         "row too short",
			inputFENRank: "RNB",
			expectedRank: []Square{},
			expectedErr:  true,
		},
		{
			name:         "row too long",
			inputFENRank: "RNB8",
			expectedRank: []Square{},
			expectedErr:  true,
		},
		{
			name:         "valid row, rand position",
			inputFENRank: "pQ1r1nPP",
			expectedRank: []Square{
				{PieceAt: newPawn(black), IsOccupied: true},
				{PieceAt: newQueen(white), IsOccupied: true},
				{PieceAt: newEmpty(), IsOccupied: false},
				{PieceAt: newRook(black), IsOccupied: true},
				{PieceAt: newEmpty(), IsOccupied: false},
				{PieceAt: newKnight(black), IsOccupied: true},
				{PieceAt: newPawn(white), IsOccupied: true},
				{PieceAt: newPawn(white), IsOccupied: true},
			},
			expectedErr: false,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseFENRank(tc.inputFENRank)
			if tc.expectedErr {
				assert.Error(t, err, "expected an error, but got nil")
			} else {
				assert.NoError(t, err, "expected a nil error")
				assert.Equal(t, got, tc.expectedRank)
			}
		})
	}
}

func TestParseFENBoard(t *testing.T) {
	type testCase struct {
		name            string
		inputFENBoard   string
		expectedSquares [][]Square
		expectedErr     bool
	}

	testCases := []testCase{
		{
			name:          "starting Board",
			inputFENBoard: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR",
			expectedSquares: [][]Square{
				{{newRook(black), true}, {newKnight(black), true}, {newBishop(black), true}, {newQueen(black), true}, {newKing(black), true}, {newBishop(black), true}, {newKnight(black), true}, {newRook(black), true}},
				{{newPawn(black), true}, {newPawn(black), true}, {newPawn(black), true}, {newPawn(black), true}, {newPawn(black), true}, {newPawn(black), true}, {newPawn(black), true}, {newPawn(black), true}},
				{{newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}},
				{{newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}},
				{{newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}},
				{{newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}},
				{{newPawn(white), true}, {newPawn(white), true}, {newPawn(white), true}, {newPawn(white), true}, {newPawn(white), true}, {newPawn(white), true}, {newPawn(white), true}, {newPawn(white), true}},
				{{newRook(white), true}, {newKnight(white), true}, {newBishop(white), true}, {newQueen(white), true}, {newKing(white), true}, {newBishop(white), true}, {newKnight(white), true}, {newRook(white), true}},
			},
			expectedErr: false,
		},
		{
			name:          "random valid position",
			inputFENBoard: "rp3pk1/8/npq3br/1n1pb3/K1R2PPR/2N2Q2/P4B1N/B2P4",
			expectedSquares: [][]Square{
				{{newRook(black), true}, {newPawn(black), true}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newPawn(black), true}, {newKing(black), true}, {newEmpty(), false}},
				{{newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}},
				{{newKnight(black), true}, {newPawn(black), true}, {newQueen(black), true}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newBishop(black), true}, {newRook(black), true}},
				{{newEmpty(), false}, {newKnight(black), true}, {newEmpty(), false}, {newPawn(black), true}, {newBishop(black), true}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}},
				{{newKing(white), true}, {newEmpty(), false}, {newRook(white), true}, {newEmpty(), false}, {newEmpty(), false}, {newPawn(white), true}, {newPawn(white), true}, {newRook(white), true}},
				{{newEmpty(), false}, {newEmpty(), false}, {newKnight(white), true}, {newEmpty(), false}, {newEmpty(), false}, {newQueen(white), true}, {newEmpty(), false}, {newEmpty(), false}},
				{{newPawn(white), true}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newBishop(white), true}, {newEmpty(), false}, {newKnight(white), true}},
				{{newBishop(white), true}, {newEmpty(), false}, {newEmpty(), false}, {newPawn(white), true}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}},
			},
			expectedErr: false,
		},
		{
			name:          "random invalid position",
			inputFENBoard: "rp3pk1/8/npq3br/1n1pb/K1R2PPR/2N2Q2/P4B1N/B2P4",
			expectedSquares: [][]Square{
				{{newRook(black), true}, {newPawn(black), true}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newPawn(black), true}, {newKing(black), true}, {newEmpty(), false}},
				{{newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}},
				{{newKnight(black), true}, {newPawn(black), true}, {newQueen(black), true}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newBishop(black), true}, {newRook(black), true}},
				{{newEmpty(), false}, {newKnight(black), true}, {newEmpty(), false}, {newPawn(black), true}, {newBishop(black), true}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}},
				{{newKing(white), true}, {newEmpty(), false}, {newRook(white), true}, {newEmpty(), false}, {newEmpty(), false}, {newPawn(white), true}, {newPawn(white), true}, {newRook(white), true}},
				{{newEmpty(), false}, {newEmpty(), false}, {newKnight(white), true}, {newEmpty(), false}, {newEmpty(), false}, {newQueen(white), true}, {newEmpty(), false}, {newEmpty(), false}},
				{{newPawn(white), true}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newBishop(white), true}, {newEmpty(), false}, {newKnight(black), true}},
				{{newBishop(white), true}, {newEmpty(), false}, {newEmpty(), false}, {newPawn(white), true}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}, {newEmpty(), false}},
			},
			expectedErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseFENBoard(tc.inputFENBoard)
			if tc.expectedErr {
				assert.Error(t, err, "expected an error, but got nil")
			} else {
				assert.NoError(t, err, "expected a nil error")
				assert.Equal(t, got, tc.expectedSquares)
			}
		})
	}
}

func TestParseFENCastling(t *testing.T) {
	type testCase struct {
		name          string
		inputCastling string
		expectedWhite castlingRights
		expectedBlack castlingRights
		expectedError bool
	}

	testCases := []testCase{
		{
			name:          "initial rights",
			inputCastling: "KQkq",
			expectedWhite: castlingRights{canKingSide: true, canQueenSide: true},
			expectedBlack: castlingRights{canKingSide: true, canQueenSide: true},
			expectedError: false,
		},
		{
			name:          "only white, queen side",
			inputCastling: "Q",
			expectedWhite: castlingRights{canKingSide: false, canQueenSide: true},
			expectedBlack: castlingRights{canKingSide: false, canQueenSide: false},
			expectedError: false,
		},
		{
			name:          "white king side, black queen side",
			inputCastling: "Kq",
			expectedWhite: castlingRights{canKingSide: true, canQueenSide: false},
			expectedBlack: castlingRights{canKingSide: false, canQueenSide: true},
			expectedError: false,
		},
		{
			name:          "invalid castling",
			inputCastling: "KKKKKKq",
			expectedWhite: castlingRights{},
			expectedBlack: castlingRights{},
			expectedError: true,
		},
		{
			name:          "invalid castling symbol",
			inputCastling: "Kl",
			expectedWhite: castlingRights{},
			expectedBlack: castlingRights{},
			expectedError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gotWhite, gotBlack, err := parseFENCastling(tc.inputCastling)
			if tc.expectedError {
				assert.Error(t, err, "expected an error but got nil")
			} else {
				assert.NoError(t, err, "expected a nil error")
				assert.Equal(t, gotWhite, tc.expectedWhite)
				assert.Equal(t, gotBlack, tc.expectedBlack)
			}
		})
	}
}

func TestEnPassantFromFEN(t *testing.T) {
	type testCase struct {
		name               string
		initialFEN         string
		captureMove        string
		takeSquare         string
		defenderPawnSquare string
		attackerPawnSquare string
		validEnPassant     bool
		turnAfterEnPassant color // true white false black
	}

	testCases := []testCase{
		{
			name:               "enPassant in f6, to the right, white",
			initialFEN:         "rnbqkbnr/pppp2pp/8/4Pp2/8/8/PPP1PPPP/RNBQKBNR w KQkq f6 0 1",
			captureMove:        "e5-f6",
			takeSquare:         "f6",
			defenderPawnSquare: "f5",
			attackerPawnSquare: "e5",
			validEnPassant:     true,
			turnAfterEnPassant: black,
		},
		{
			name:               "enPassant in a6, to the left, white",
			initialFEN:         "rnbqkbnr/1p1ppppp/8/pPp5/8/8/P1PPPPPP/RNBQKBNR w KQkq a6 0 1",
			captureMove:        "b5-a6",
			takeSquare:         "a6",
			defenderPawnSquare: "a5",
			attackerPawnSquare: "b5",
			validEnPassant:     true,
			turnAfterEnPassant: black,
		},
		{
			name:               "enPassant in e3, to the right, black",
			initialFEN:         "rnbqkbnr/ppp1pppp/8/2P5/3pP3/8/PP1P1PPP/RNBQKBNR b KQkq e3 0 1",
			captureMove:        "d4-e3",
			takeSquare:         "e3",
			defenderPawnSquare: "e4",
			attackerPawnSquare: "d4",
			validEnPassant:     true,
			turnAfterEnPassant: white,
		},
		{
			name:               "enPassant in a3, to the left, black",
			initialFEN:         "rnbqkbnr/pp1ppppp/8/8/PpP5/8/3PPPPP/RNBQKBNR b KQkq a3 0 1",
			captureMove:        "b4-a3",
			takeSquare:         "a3",
			defenderPawnSquare: "a4",
			attackerPawnSquare: "b4",
			validEnPassant:     true,
			turnAfterEnPassant: white,
		},
		{
			name:               "enPassant in a3, to the left, black, but not performed",
			initialFEN:         "rnbqkbnr/pp1ppppp/8/8/PpP5/8/3PPPPP/RNBQKBNR b KQkq a3 0 1",
			captureMove:        "b4-b3",
			takeSquare:         "a3",
			defenderPawnSquare: "a4",
			attackerPawnSquare: "b4",
			validEnPassant:     false,
			turnAfterEnPassant: white,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			game, err := New(tc.initialFEN)
			if err != nil {
				t.Fatalf("error creating game: %s", err.Error())
			}

			if err := callMoves(t, game, tc.captureMove); err != nil {
				t.Fatal(err.Error())
			}

			takeToSquareCoords := game.Board.Coords[tc.takeSquare]
			attackerSquareCoords := game.Board.Coords[tc.attackerPawnSquare]
			defenderSquareCoords := game.Board.Coords[tc.defenderPawnSquare]

			takeToSquare := game.Board.Squares[takeToSquareCoords.Row][takeToSquareCoords.Col]
			attackerSquare := game.Board.Squares[attackerSquareCoords.Row][attackerSquareCoords.Col]
			defenderSquare := game.Board.Squares[defenderSquareCoords.Row][defenderSquareCoords.Col]

			if !tc.validEnPassant { // nothing should happen
				// Square where attacker pawn will end up
				assert.Equal(t, newEmpty(), takeToSquare.PieceAt, "no enpassant, expected en passant Square to be an empty Square")
				assert.False(t, takeToSquare.IsOccupied, "no enpassant, expected enpassant sSquare to not be occupied")
				// Square where attacker starts
				assert.Equal(t, newPawn(tc.turnAfterEnPassant), defenderSquare.PieceAt, "no enpasant, expected defender Square to be the same")
				assert.True(t, defenderSquare.IsOccupied, "no enpassant, expected defender Square to not be occupied")

			} else {
				// Square where attacker pawn will end up
				testColor := white
				if tc.turnAfterEnPassant == white {
					testColor = black
				}
				assert.Equal(t, newPawn(testColor), takeToSquare.PieceAt)
				assert.True(t, takeToSquare.IsOccupied)
				// Square where attacker starts
				assert.Equal(t, newEmpty(), attackerSquare.PieceAt)
				assert.False(t, attackerSquare.IsOccupied)
				// Square where defender starts
				assert.Equal(t, newEmpty(), defenderSquare.PieceAt)
				assert.False(t, defenderSquare.IsOccupied)
				assert.True(t, game.enPassantSquare == "")
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	type testCase struct {
		name                    string
		startingFEN             string
		moveToTest              string
		expectedEmptySquareErr  bool
		expectedWrongTurnErr    bool
		expectedInvalidMoveErr  bool
		expectedPass            bool
		PieceMoved              Piece
		expectedEnPassantSquare string
	}

	testCases := []testCase{
		{
			name:                   "starting empty Square",
			startingFEN:            "rnbqkbnr/pppp2pp/8/5p2/2PQ4/8/PP2PPPP/RNB1KBNR w KQkq f6 0 1",
			moveToTest:             "e3-e4",
			expectedEmptySquareErr: true,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: false,
			expectedPass:           false,
		},
		{
			name:                   "not blacks turn",
			startingFEN:            "rnbqk2r/ppp2ppp/5n2/2bPp3/2P5/P4N2/1P1P1PPP/RNBQKB1R w KQkq - 0 1",
			moveToTest:             "e5-e4",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   true,
			expectedInvalidMoveErr: false,
			expectedPass:           false,
		},
		{
			name:                   "not whites turn",
			startingFEN:            "rnbqkbnr/pppp1ppp/8/4p3/3P1P2/8/PPP1P1PP/RNBQKBNR b KQkq f3 0 1",
			moveToTest:             "d4-e5",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   true,
			expectedInvalidMoveErr: false,
			expectedPass:           false,
		},
		{
			name:                   "white tries to caputre same color Piece",
			startingFEN:            "rnbqkbnr/ppp3pp/3p1p2/4P3/5P2/8/PPP1P1PP/RNBQKBNR w KQkq - 0 1",
			moveToTest:             "f4-e5",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			expectedPass:           false,
		},
		{
			name:                   "invalid move from black",
			startingFEN:            "rnbqkbnr/ppp2ppp/8/3pP3/2P5/8/PP2PPPP/RNBQKBNR b KQkq c3 0 1",
			moveToTest:             "d5-c5",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			expectedPass:           false,
		},
		{
			name:                   "pawn move to an occupied Square",
			startingFEN:            "rnbqkbnr/ppp1pppp/8/3p4/3P4/8/PPP1PPPP/RNBQKBNR w KQkq d6 0 1",
			moveToTest:             "d4-d5",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			expectedPass:           false,
		},
		{
			name:                   "invalid opening move, left",
			startingFEN:            "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			moveToTest:             "e2-d3",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			expectedPass:           false,
		},
		{
			name:                   "invalid opening move, right",
			startingFEN:            "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			moveToTest:             "e2-f3",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			expectedPass:           false,
		},
		{
			name:                   "invalid two Square move",
			startingFEN:            "rnbqkbnr/pppppppp/8/8/8/4P3/PPPP1PPP/RNBQKBNR w KQkq - 0 1",
			moveToTest:             "e3-e5",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			expectedPass:           false,
		},
		{
			name:                   "wrong formatted move",
			startingFEN:            "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			moveToTest:             "e2e4",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			expectedPass:           false,
		},
		{
			name:                    "valid white take move, right",
			startingFEN:             "rnbqkbnr/pppp2pp/8/4pp2/2PP4/8/PP2PPPP/RNBQKBNR w KQkq f6 0 1",
			moveToTest:              "d4-e5",
			expectedEmptySquareErr:  false,
			expectedWrongTurnErr:    false,
			expectedInvalidMoveErr:  false,
			PieceMoved:              newPawn(white),
			expectedPass:            true,
			expectedEnPassantSquare: "",
		},
		{
			name:                    "valid white take move, left",
			startingFEN:             "rnbqkbnr/1ppppppp/8/p7/1P6/8/P1PPPPPP/RNBQKBNR w KQkq a6 0 1",
			moveToTest:              "b4-a5",
			expectedEmptySquareErr:  false,
			expectedWrongTurnErr:    false,
			expectedInvalidMoveErr:  false,
			PieceMoved:              newPawn(white),
			expectedPass:            true,
			expectedEnPassantSquare: "",
		},
		{
			name:                    "valid black move",
			startingFEN:             "rnbqkbnr/ppppp1pp/8/5p2/3PP3/8/PPP2PPP/RNBQKBNR b KQkq d3 0 1",
			moveToTest:              "f5-f4",
			expectedEmptySquareErr:  false,
			expectedWrongTurnErr:    false,
			expectedInvalidMoveErr:  false,
			PieceMoved:              newPawn(black),
			expectedPass:            true,
			expectedEnPassantSquare: "",
		},
		{
			name:                    "valid white 2 Square move",
			startingFEN:             "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			moveToTest:              "a2-a4",
			expectedEmptySquareErr:  false,
			expectedWrongTurnErr:    false,
			expectedInvalidMoveErr:  false,
			PieceMoved:              newPawn(white),
			expectedPass:            true,
			expectedEnPassantSquare: "a3",
		},
		{
			name:                    "valid black 2 Square move",
			startingFEN:             "rnbqkbnr/pppppppp/8/8/3P4/8/PPP1PPPP/RNBQKBNR b KQkq d3 0 1",
			moveToTest:              "e7-e5",
			expectedEmptySquareErr:  false,
			expectedWrongTurnErr:    false,
			expectedInvalidMoveErr:  false,
			PieceMoved:              newPawn(black),
			expectedPass:            true,
			expectedEnPassantSquare: "e6",
		},
		{
			name:                   "invalid two Square move from white, Piece in the middle",
			startingFEN:            "rnbqkbnr/ppp1pppp/8/8/5P2/2Pp4/PP1PP1PP/RNBQKBNR w KQkq - 0 1",
			moveToTest:             "d2-d4",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			PieceMoved:             newPawn(white),
			expectedPass:           false,
		},
		{
			name:                   "invalid two Square move from white, Piece at the end",
			startingFEN:            "rnbqkbnr/pppp1ppp/8/3P4/4p3/8/PPP1PPPP/RNBQKBNR w KQkq - 0 1",
			moveToTest:             "e2-e4",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			PieceMoved:             newPawn(white),
			expectedPass:           false,
		},
		{
			name:                   "invalid two Square move from black, already moved",
			startingFEN:            "rnbqkbnr/ppppp2p/6p1/4Pp2/3P4/8/PPP2PPP/RNBQKBNR b KQkq d3 0 1",
			moveToTest:             "g6-g4",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			PieceMoved:             newPawn(black),
			expectedPass:           false,
		},
		{
			name:                   "pawn cant take, its pinned",
			startingFEN:            "rnb1kbnr/ppp1p1pp/3pq3/5p2/4P3/2N3PN/PPPP1P1P/R1BQKB1R w KQkq - 0 1",
			moveToTest:             "e4-f5",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			PieceMoved:             newPawn(white),
			expectedPass:           false,
		},
		{
			name:                   "tries en passant, but cant because of pin",
			startingFEN:            "rn1qkbnr/p2p1ppp/bp6/1Pp1P3/8/4PN2/P1P1KPPP/RNBQ1B1R w kq c6 0 1",
			moveToTest:             "b5-c6",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			PieceMoved:             newPawn(white),
			expectedPass:           false,
		},
		{
			name:                   "white pawn pinned diagonally, cant move one Square",
			startingFEN:            "4k3/8/8/8/8/2b5/3P4/4K3 w - - 0 1",
			moveToTest:             "d2-d3",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			PieceMoved:             newPawn(white),
			expectedPass:           false,
		},
		{
			name:                   "white pawn pinned diagonally, cant move two Squares",
			startingFEN:            "4k3/8/8/8/8/2b5/3P4/4K3 w - - 0 1",
			moveToTest:             "d2-d4",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			PieceMoved:             newPawn(white),
			expectedPass:           false,
		},
		{
			name:                    "white pawn pinned diagonally, captures the pinning bishop",
			startingFEN:             "4k3/8/8/8/8/2b5/3P4/4K3 w - - 0 1",
			moveToTest:              "d2-c3",
			expectedEmptySquareErr:  false,
			expectedWrongTurnErr:    false,
			expectedInvalidMoveErr:  false,
			PieceMoved:              newPawn(white),
			expectedPass:            true,
			expectedEnPassantSquare: "",
		},
		{
			name:                   "white en passant exposes king to rook on the rank",
			startingFEN:            "4k3/8/8/KPp4r/8/8/8/8 w - c6 0 1",
			moveToTest:             "b5-c6",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			PieceMoved:             newPawn(white),
			expectedPass:           false,
		},
		{
			name:                   "black en passant exposes king to rook on the rank",
			startingFEN:            "8/8/8/8/R2Pp2k/8/8/4K3 b - d3 0 1",
			moveToTest:             "e4-d3",
			expectedEmptySquareErr: false,
			expectedWrongTurnErr:   false,
			expectedInvalidMoveErr: true,
			PieceMoved:             newPawn(black),
			expectedPass:           false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gameToUpdate, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error creating game: %s", err.Error())
			}
			gameToCheckAgainst, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error creating game: %s", err.Error())
			}

			err = gameToUpdate.Update(tc.moveToTest)
			if tc.expectedPass {
				assert.NoError(t, err, "expected a nil error")
				moveParts := strings.Split(tc.moveToTest, "-")
				startingCoords := gameToUpdate.Board.Coords[moveParts[0]]
				endingCoords := gameToUpdate.Board.Coords[moveParts[1]]

				// Piece is at ending
				assert.Equal(t, gameToUpdate.Board.Squares[endingCoords.Row][endingCoords.Col].PieceAt, tc.PieceMoved, "Piece moved not at ending Coords")
				assert.True(t, gameToUpdate.Board.Squares[endingCoords.Row][endingCoords.Col].IsOccupied, "ending Coords are empty")
				// starting Square is empty
				assert.Equal(t, gameToUpdate.Board.Squares[startingCoords.Row][startingCoords.Col].PieceAt, newEmpty(), "starting Square is not empty")
				assert.False(t, gameToUpdate.Board.Squares[startingCoords.Row][startingCoords.Col].IsOccupied, "starting Square is occupied")
				// turn changed
				assert.NotEqual(t, tc.PieceMoved.GetPieceColor(), gameToUpdate.ColorTurn, "turn didnt change")
				// chech enPassant Square
				assert.Equal(t, tc.expectedEnPassantSquare, gameToUpdate.enPassantSquare, "expected different enpassant Square")

			} else {
				assert.Error(t, err, "expected a non nil error")
				if tc.expectedEmptySquareErr {
					assert.ErrorIs(t, err, ErrSelectedEmpty, "expected an empty Square error")
					assert.Equal(t, gameToUpdate, gameToCheckAgainst, "expected games to be the same")
				} else if tc.expectedWrongTurnErr {
					assert.ErrorIs(t, err, ErrInvalidTurn, "expected a wrong turn error")
					assert.Equal(t, gameToUpdate, gameToCheckAgainst, "expected games to be the same")
				} else if tc.expectedInvalidMoveErr {
					assert.ErrorIs(t, err, ErrInvalidMove, "expected an invalid move error")
					assert.Equal(t, gameToUpdate, gameToCheckAgainst, "expected games to be the same")
				}
			}
		})
	}
}

func TestGetMovesKnight(t *testing.T) {
	type testCase struct {
		name                   string
		startingFen            string
		startingCoords         Coords
		expectedAvailableMoves []Coords
	}

	testCases := []testCase{
		{
			name:                   "b1 white knight starting moves",
			startingFen:            "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			startingCoords:         Coords{Row: 7, Col: 1},
			expectedAvailableMoves: []Coords{{Row: 5, Col: 0}, {Row: 5, Col: 2}},
		},
		{
			name:                   "g1 white knight starting moves",
			startingFen:            "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			startingCoords:         Coords{Row: 7, Col: 6},
			expectedAvailableMoves: []Coords{{Row: 5, Col: 5}, {Row: 5, Col: 7}},
		},
		{
			name:                   "b8 knight starting moves",
			startingFen:            "rnbqkbnr/pppppppp/8/8/3P4/8/PPP1PPPP/RNBQKBNR b KQkq d3 0 1",
			startingCoords:         Coords{Row: 0, Col: 1},
			expectedAvailableMoves: []Coords{{Row: 2, Col: 0}, {Row: 2, Col: 2}},
		},
		{
			name:                   "g8 knight starting moves",
			startingFen:            "rnbqkbnr/pppppppp/8/8/3P4/8/PPP1PPPP/RNBQKBNR b KQkq d3 0 1",
			startingCoords:         Coords{Row: 0, Col: 6},
			expectedAvailableMoves: []Coords{{Row: 2, Col: 5}, {Row: 2, Col: 7}},
		},
		{
			name:                   "white knight in the middle, all moves available",
			startingFen:            "rnbqkbnr/pppppp2/8/3N2pp/8/8/PPPPPPPP/R1BQKBNR w KQkq g6 0 1",
			startingCoords:         Coords{Row: 3, Col: 3},
			expectedAvailableMoves: []Coords{{Row: 1, Col: 2}, {Row: 2, Col: 1}, {Row: 1, Col: 4}, {Row: 4, Col: 1}, {Row: 5, Col: 2}, {Row: 5, Col: 4}, {Row: 4, Col: 5}, {Row: 2, Col: 5}},
		},
		{
			name:                   "black knight in the middle, some moves available",
			startingFen:            "rnbqkbr1/pppp1p1p/5n2/8/2P1p1p1/1PNPP3/PBQ2PPP/R3KBNR b KQq - 0 1",
			startingCoords:         Coords{Row: 2, Col: 5},
			expectedAvailableMoves: []Coords{{Row: 3, Col: 3}, {Row: 3, Col: 7}},
		},
		{
			name:                   "black knight at the edge of Board",
			startingFen:            "rnbqkb1r/pppppppp/7n/8/5P2/8/PPPPP1PP/RNBQKBNR w KQkq - 0 1",
			startingCoords:         Coords{Row: 2, Col: 7},
			expectedAvailableMoves: []Coords{{Row: 0, Col: 6}, {Row: 3, Col: 5}, {Row: 4, Col: 6}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			game, err := New(tc.startingFen)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}

			knight := game.GetPieceAtCoords(tc.startingCoords)
			moves := knight.GetAvailableMoves(tc.startingCoords, game)

			assert.ElementsMatch(t, tc.expectedAvailableMoves, moves, "expected different moves...")
		})
	}
}

func TestKnightUpdateGame(t *testing.T) {
	type expectedErr struct {
		expected bool
		errType  error
	}

	type testCase struct {
		name        string
		startingFEN string
		move        string
		expectedErr expectedErr
		PieceMoved  Piece
	}

	testCases := []testCase{
		{
			name:        "invalid white knight move, starting pos",
			move:        "b1-d2",
			startingFEN: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:  newKnight(white),
		},
		{
			name:        "black knight opening move, valid",
			move:        "g8-f6",
			startingFEN: "rnbqkbnr/pppppppp/8/8/3P4/8/PPP1PPPP/RNBQKBNR b KQkq d3 0 1",
			expectedErr: expectedErr{expected: false},
			PieceMoved:  newKnight(black),
		},
		{
			name:        "white knight takes pawn at d5, valid",
			move:        "c3-d5",
			startingFEN: "rnbqkb1r/ppp1pppp/5n2/3p4/2P5/2N5/PP1PPPPP/R1BQKBNR w KQkq d6 0 1",
			expectedErr: expectedErr{expected: false},
			PieceMoved:  newKnight(white),
		},
		{
			name:        "invalid turn",
			move:        "c3-d5",
			startingFEN: "r1bqkb1r/ppppppp1/2n2n2/7p/2PP4/2N2N2/PP2PPPP/R1BQKB1R b KQkq - 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidTurn},
			PieceMoved:  newKnight(white),
		},
		{
			name:        "wrong formatted move",
			move:        "f3e4",
			startingFEN: "rnbqkbnr/ppp2ppp/8/3pp3/8/2N2N2/PPPPPPPP/R1BQKB1R w KQkq e6 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:  newKnight(white),
		},
		{
			name:        "black knight takes pawn at d4",
			move:        "c6-d4",
			startingFEN: "r1bqkbnr/pppppppp/2n5/8/3P4/8/PPP1PPPP/RNBQKBNR b KQkq - 0 1",
			expectedErr: expectedErr{expected: false},
			PieceMoved:  newKnight(black),
		},
		{
			name:        "white knight takes pawn at f3",
			move:        "e5-f3",
			startingFEN: "rnbqkbnr/pppp2pp/8/4N3/8/2N1Pp2/PPPP1PPP/R1BQKB1R w KQkq - 0 1",
			expectedErr: expectedErr{expected: false},
			PieceMoved:  newKnight(white),
		},
		{
			name:        "white knight has no moves",
			move:        "f3-d2",
			startingFEN: "5b1r/prqkppp1/b1np1n1p/4B1P1/3P3N/1P3N2/P2KPP1P/R4BR1 w - - 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:  newKnight(white),
		},
		{
			name:        "black knight at edege of Board",
			move:        "a1-b3",
			startingFEN: "r1bqkbnr/pppppppp/8/3P4/8/1P3N2/P2QPPPP/nNB1KB1R b Kkq - 0 1",
			expectedErr: expectedErr{expected: false},
			PieceMoved:  newKnight(black),
		},
		{
			name:        "black knight takes at h1",
			move:        "f2-h1",
			startingFEN: "rnbqkb1r/pppppppp/8/8/4P3/2N2N2/PPPPBnPP/R1BQK2R b KQkq - 0 1",
			expectedErr: expectedErr{expected: false},
			PieceMoved:  newKnight(black),
		},
		{
			name:        "white knight takes at h8",
			move:        "f7-h8",
			startingFEN: "r1q1kbnr/pppb1Npp/2np4/4p2Q/4P3/8/PPPP1PPP/RNB1KB1R w KQkq - 0 1",
			expectedErr: expectedErr{expected: false},
			PieceMoved:  newKnight(white),
		},
		{
			name:        "white knight surrounded",
			move:        "d5-c3",
			startingFEN: "rnb4r/p1k1pp2/1p3np1/2pN4/1q3b2/1Pp1p2P/P1PPPPP1/R1BQKBNR w KQ - 0 1",
			expectedErr: expectedErr{expected: false},
			PieceMoved:  newKnight(white),
		},
		{
			name:        "black knight surrounded",
			move:        "e4-g3",
			startingFEN: "rnbqkb1r/pppppppp/3Q1P2/2B3N1/1P2n3/2P3N1/P2PPP1P/R3KB1R b KQkq - 0 1",
			expectedErr: expectedErr{expected: false},
			PieceMoved:  newKnight(black),
		},
		{
			name:        "white knight surrounded by own Pieces",
			move:        "d3-b4",
			startingFEN: "rnbqkbnr/pppppp2/6pp/2P1P3/1Q3N2/3N4/PP1P1PPP/1RB1KB1R w Kkq - 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:  newKnight(white),
		},
		{
			name:        "invalid white starting move",
			move:        "g1-g3",
			startingFEN: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:  newKnight(white),
		},
		{
			name:        "white knight pinned on the file",
			move:        "e2-c3",
			startingFEN: "4k3/4r3/8/8/8/8/4N3/4K3 w - - 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:  newKnight(white),
		},
		{
			name:        "white knight move doesnt resolve check",
			move:        "h1-g3",
			startingFEN: "4k3/8/8/8/8/8/8/r3K2N w - - 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:  newKnight(white),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gameToUpdate, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}
			gameToCompareAgainst, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}

			err = gameToUpdate.Update(tc.move)

			if tc.expectedErr.expected {
				assert.Error(t, err, "expected a non nil error")
				assert.ErrorIs(t, err, tc.expectedErr.errType, "expected a different error...")
				assert.Equal(t, gameToCompareAgainst, gameToUpdate, "expected both games to be the same")
			} else {
				assert.NoError(t, err, "expected a nil error")
				moveParts := strings.Split(tc.move, "-")
				startingCoords := gameToUpdate.Board.Coords[moveParts[0]]
				endingCoords := gameToUpdate.Board.Coords[moveParts[1]]
				// knight is at ending Coords
				endingSquare := gameToUpdate.Board.Squares[endingCoords.Row][endingCoords.Col]
				assert.True(t, endingSquare.IsOccupied, "expected ending Square to be occupied")
				assert.Equal(t, tc.PieceMoved, endingSquare.PieceAt, "expected ending Square to contain the knight moved")
				// starting Square is empty
				startingSquare := gameToUpdate.Board.Squares[startingCoords.Row][startingCoords.Col]
				assert.False(t, startingSquare.IsOccupied, "expected starting Square to be empty")
				assert.Equal(t, newEmpty(), startingSquare.PieceAt, "expected starting Square to be an empty Square")
				// turn changed
				assert.NotEqual(t, tc.PieceMoved.GetPieceColor(), gameToUpdate.ColorTurn, "turn didn't change")

				// knight moves always clear enpassant Square
				assert.Equal(t, "", gameToUpdate.enPassantSquare, "enpassant Square didn't clear")
			}
		})
	}
}

func TestKnightTriesEnPassant(t *testing.T) {
	type expectedErr struct {
		expected bool
		errType  error
	}

	type testCase struct {
		name        string
		startingFEN string
		move        string
		PieceMoved  Piece
	}

	testCases := []testCase{
		{
			name:        "black knight tries capturing enpassant Square at b3, invalid",
			move:        "d4-b3",
			startingFEN: "r1bqkb1r/pppppppp/5n2/8/1PPn4/2N2N2/P2PPPPP/R1BQKB1R b KQkq b3 0 1",
			PieceMoved:  newKnight(black),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gameToUpdate, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}
			gameToUpdate.Update(tc.move)

			moveParts := strings.Split(tc.move, "-")
			startingCoords := gameToUpdate.Board.Coords[moveParts[0]]
			endingCoords := gameToUpdate.Board.Coords[moveParts[1]]
			// knight is at ending Coords
			endingSquare := gameToUpdate.Board.Squares[endingCoords.Row][endingCoords.Col]
			assert.True(t, endingSquare.IsOccupied, "expected ending Square to be occupied")
			assert.Equal(t, tc.PieceMoved, endingSquare.PieceAt, "expected ending Square to contain the knight moved")
			// starting Square is empty
			startingSquare := gameToUpdate.Board.Squares[startingCoords.Row][startingCoords.Col]
			assert.False(t, startingSquare.IsOccupied, "expected starting Square to be empty")
			assert.Equal(t, newEmpty(), startingSquare.PieceAt, "expected starting Square to be an empty Square")
			// turn changed
			assert.NotEqual(t, tc.PieceMoved.GetPieceColor(), gameToUpdate.ColorTurn, "turn didn't change")

			// knight moves always clear enpassant Square
			assert.Equal(t, "", gameToUpdate.enPassantSquare, "enpassant Square didn't clear")
			// pawn still is at enpassant Square
			pawnSquareCoords := gameToUpdate.Board.Coords["b4"]
			pawnSquare := gameToUpdate.Board.Squares[pawnSquareCoords.Row][pawnSquareCoords.Col]
			assert.True(t, pawnSquare.IsOccupied, "expected pawn Square to be occupied")
			assert.Equal(t, newPawn(white), pawnSquare.PieceAt, "expeted pawn Square to contain a pawn")
		})
	}
}

func TestGetAvailableMovesBishop(t *testing.T) {
	type testCase struct {
		name           string
		startingFEN    string
		startingSquare string
		expectedMoves  []Coords
	}

	testCases := []testCase{
		{
			name:           "c1 bishop starting moves",
			startingFEN:    "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			startingSquare: "c1",
			expectedMoves:  []Coords{},
		},
		{
			name:           "c1 bishop with d2 not occupied",
			startingFEN:    "rnbqkbnr/ppp1pppp/3p4/8/8/3P4/PPP1PPPP/RNBQKBNR w KQkq - 0 1",
			startingSquare: "c1",
			expectedMoves:  []Coords{{Row: 6, Col: 3}, {Row: 5, Col: 4}, {Row: 4, Col: 5}, {Row: 3, Col: 6}, {Row: 2, Col: 7}},
		},
		{
			name:           "c1 bishop with d2 not occupied, but own pawn blocking at f4",
			startingFEN:    "rnbqkbnr/pppp2p1/4p2p/5p2/5P2/2PP4/PP2P1PP/RNBQKBNR w KQkq - 0 1",
			startingSquare: "c1",
			expectedMoves:  []Coords{{Row: 6, Col: 3}, {Row: 5, Col: 4}},
		},
		{
			name:           "c1 bishop with d2 not occupied, can take black pawn at g5",
			startingFEN:    "rnbqkbnr/ppp2pp1/8/3p2p1/4p3/3P1N1P/PPP1PP2/RNBQKB1R w KQkq - 0 1",
			startingSquare: "c1",
			expectedMoves:  []Coords{{Row: 6, Col: 3}, {Row: 5, Col: 4}, {Row: 4, Col: 5}, {Row: 3, Col: 6}},
		},
		{
			name:           "c8 bishop starting moves",
			startingFEN:    "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1",
			startingSquare: "c8",
			expectedMoves:  []Coords{},
		},
		{
			name:           "c8 bishop starting moves with d7 not occupied",
			startingFEN:    "rnbqkbnr/ppp1pppp/3p4/8/3PP3/8/PPP2PPP/RNBQKBNR b KQkq d3 0 1",
			startingSquare: "c8",
			expectedMoves:  []Coords{{Row: 1, Col: 3}, {Row: 2, Col: 4}, {Row: 3, Col: 5}, {Row: 4, Col: 6}, {Row: 5, Col: 7}},
		},
		{
			name:           "c8 bishop starting moves with d7 not occupied, but own pawn blocking at g4",
			startingFEN:    "rnbqkbnr/ppp1pp1p/3p4/8/3P2p1/4P3/PPPN1PPP/RNBQKB1R b KQkq - 0 1",
			startingSquare: "c8",
			expectedMoves:  []Coords{{Row: 1, Col: 3}, {Row: 2, Col: 4}, {Row: 3, Col: 5}},
		},
		{
			name:           "c8 bishop starting moves with d7 not occupied, can take at g4",
			startingFEN:    "rnbqkbnr/ppp1pp1p/3p4/8/3P2P1/P3P3/1PPN1PP1/RNBQKB1R b KQkq - 0 1",
			startingSquare: "c8",
			expectedMoves:  []Coords{{Row: 1, Col: 3}, {Row: 2, Col: 4}, {Row: 3, Col: 5}, {Row: 4, Col: 6}},
		},
		{
			name:           "f1 bishop starting moves with e2 not occuppied",
			startingFEN:    "rnbqkbnr/pppppppp/8/8/8/4P3/PPPP1PPP/RNBQKBNR b KQkq - 0 1",
			startingSquare: "f1",
			expectedMoves:  []Coords{{Row: 6, Col: 4}, {Row: 5, Col: 3}, {Row: 4, Col: 2}, {Row: 3, Col: 1}, {Row: 2, Col: 0}},
		},
		{
			name:           "f8 bishop starting moves with e7 not occuppied",
			startingFEN:    "rnbqkbnr/pppp1ppp/4p3/8/3PP3/8/PPP2PPP/RNBQKBNR b KQkq d3 0 1",
			startingSquare: "f8",
			expectedMoves:  []Coords{{Row: 1, Col: 4}, {Row: 2, Col: 3}, {Row: 3, Col: 2}, {Row: 4, Col: 1}, {Row: 5, Col: 0}},
		},
		{
			name:           "white bishop at c4, lots many moves available",
			startingFEN:    "rnbqkb1r/ppp1p2p/3p1ppn/8/2B5/P3P2P/1PPP1PP1/RNBQK1NR w KQkq - 0 1",
			startingSquare: "c4",
			expectedMoves:  []Coords{{Row: 6, Col: 0}, {Row: 5, Col: 1}, {Row: 3, Col: 3}, {Row: 2, Col: 4}, {Row: 1, Col: 5}, {Row: 0, Col: 6}, {Row: 2, Col: 0}, {Row: 3, Col: 1}, {Row: 5, Col: 3}, {Row: 6, Col: 4}, {Row: 7, Col: 5}},
		},
		{
			name:           "black bishop at f5, lots many moves available",
			startingFEN:    "rn1qkb1r/ppp1p2p/3p1ppn/5b2/2B3P1/P3P2P/1PPP1P2/RNBQK1NR b KQkq g3 0 1",
			startingSquare: "f5",
			expectedMoves:  []Coords{{Row: 6, Col: 2}, {Row: 5, Col: 3}, {Row: 4, Col: 4}, {Row: 0, Col: 2}, {Row: 1, Col: 3}, {Row: 2, Col: 4}, {Row: 4, Col: 6}},
		},
		{
			name:           "white bishop at d4, lots of moves available",
			startingFEN:    "rnbqkbnr/p1pppppp/1p6/8/3B4/8/PPPPPPPP/RN1QKBNR w KQkq - 0 1",
			startingSquare: "d4",
			expectedMoves:  []Coords{{Row: 5, Col: 2}, {Row: 3, Col: 4}, {Row: 2, Col: 5}, {Row: 5, Col: 4}, {Row: 1, Col: 6}, {Row: 3, Col: 2}, {Row: 2, Col: 1}},
		},
		{
			name:           "white bishop at a1, whole diagonal free",
			startingFEN:    "rnbqkbn1/p2ppp1r/1pp3pp/8/1P6/P7/R1PPPPPP/BN1QKBNR w Kq - 0 1",
			startingSquare: "a1",
			expectedMoves:  []Coords{{Row: 6, Col: 1}, {Row: 5, Col: 2}, {Row: 4, Col: 3}, {Row: 3, Col: 4}, {Row: 2, Col: 5}, {Row: 1, Col: 6}, {Row: 0, Col: 7}},
		},
		{
			name:           "white bishop at h1, whole diagonal free",
			startingFEN:    "1nbqkbnr/r1pppppp/8/p7/1p6/6PP/PPPPPP1R/RNBQK1NB w Qk - 0 1",
			startingSquare: "h1",
			expectedMoves:  []Coords{{Row: 6, Col: 6}, {Row: 5, Col: 5}, {Row: 4, Col: 4}, {Row: 3, Col: 3}, {Row: 2, Col: 2}, {Row: 1, Col: 1}, {Row: 0, Col: 0}},
		},
		{
			name:           "black bishop at a8, whole diagonal free",
			startingFEN:    "bn1qkbnr/2pppppp/rp6/p7/7P/2PP2P1/PP2PP1R/RNBQKBN1 w Qk - 0 1",
			startingSquare: "a8",
			expectedMoves:  []Coords{{Row: 6, Col: 6}, {Row: 5, Col: 5}, {Row: 4, Col: 4}, {Row: 3, Col: 3}, {Row: 2, Col: 2}, {Row: 1, Col: 1}, {Row: 7, Col: 7}},
		},
		{
			name:           "white bishop at h8, whole diagonal free",
			startingFEN:    "rnbqk1nb/pppppp2/6pr/7p/P7/RP1P1P2/2P1P1PP/1NBQKBNR w Kq - 0 1",
			startingSquare: "h8",
			expectedMoves:  []Coords{{Row: 6, Col: 1}, {Row: 5, Col: 2}, {Row: 4, Col: 3}, {Row: 3, Col: 4}, {Row: 2, Col: 5}, {Row: 1, Col: 6}, {Row: 7, Col: 0}},
		},
		{
			name:           "white bishop in the middle, 4 moves available",
			startingFEN:    "4k3/8/1P3P2/8/3B4/8/1P3P2/4K3 w - - 0 1",
			startingSquare: "d4",
			expectedMoves:  []Coords{{Row: 3, Col: 2}, {Row: 3, Col: 4}, {Row: 5, Col: 2}, {Row: 5, Col: 4}},
		},
		{
			name:           "black bishop in the middle, 4 moves available",
			startingFEN:    "3k4/8/1p3p2/8/3b4/6N1/1p3p2/3K4 b - - 0 1",
			startingSquare: "d4",
			expectedMoves:  []Coords{{Row: 3, Col: 2}, {Row: 3, Col: 4}, {Row: 5, Col: 2}, {Row: 5, Col: 4}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			game, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}

			startingCoords := game.Board.Coords[tc.startingSquare]
			bishop := game.GetPieceAtCoords(startingCoords)
			gotMoves := bishop.GetAvailableMoves(startingCoords, game)

			assert.ElementsMatch(t, tc.expectedMoves, gotMoves, "expected different moves")
		})
	}
}

func TestBishopUpdateGame(t *testing.T) {
	type expectedErr struct {
		expected bool
		errType  error
	}

	type testCase struct {
		name        string
		startingFEN string
		move        string
		expectedErr expectedErr
		PieceMoved  Piece
	}

	testCases := []testCase{
		{
			name:        "invalid white bishop move, no moves available",
			move:        "c1-f4",
			startingFEN: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:  newBishop(white),
		},
		{
			name:        "invalid white bishop move, Square is occupied by ally",
			move:        "c3-b2",
			startingFEN: "3K4/8/3b1N2/8/8/2B5/1P6/3k4 w - - 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:  newBishop(white),
		},
		{
			name:        "invalid white bishop move, illegal move",
			move:        "c1-d3",
			startingFEN: "rnbqkbnr/pppp1ppp/4p3/8/3P4/8/PPP1PPPP/RNBQKBNR w KQkq - 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:  newBishop(white),
		},
		{
			name:        "valid white bishop move, takes at f6",
			move:        "c3-f6",
			startingFEN: "3k4/8/5n2/8/8/2B5/8/3K4 w - - 0 1",
			expectedErr: expectedErr{expected: false},
			PieceMoved:  newBishop(white),
		},
		{
			name:        "invalid black bishop move, no Squares available",
			move:        "f8-b4",
			startingFEN: "rnbqkbnr/pppppppp/8/8/3P4/8/PPP1PPPP/RNBQKBNR b KQkq d3 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:  newBishop(black),
		},
		{
			name:        "invalid black bishop move, Square is occuppied by ally",
			move:        "e8-a4",
			startingFEN: "4b2k/8/8/8/n7/4B3/8/2K5 b - - 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:  newBishop(black),
		},
		{
			name:        "invalid black bishop move, illegal move",
			move:        "e6-d4",
			startingFEN: "rn1qkb1r/ppp1pp1p/4bn2/3p2p1/8/1PP2N1P/PB1PPPP1/RN1QKB1R b KQkq - 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:  newBishop(black),
		},
		{
			name:        "valid black bishop move, takes at a1",
			move:        "g7-a1",
			startingFEN: "rnbqk1nr/ppppppbp/6p1/8/8/1P3N1P/P1PPPPP1/RNBQKB1R b KQkq - 0 1",
			expectedErr: expectedErr{expected: false},
			PieceMoved:  newBishop(black),
		},
		{
			name:        "white bishop pinned, leaves the pin diagonal",
			move:        "d2-e3",
			startingFEN: "4k3/8/8/b7/8/8/3B4/4K3 w - - 0 1",
			expectedErr: expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:  newBishop(white),
		},
		{
			name:        "white bishop pinned, moves along the pin diagonal",
			move:        "d2-c3",
			startingFEN: "4k3/8/8/b7/8/8/3B4/4K3 w - - 0 1",
			expectedErr: expectedErr{expected: false},
			PieceMoved:  newBishop(white),
		},
		{
			name:        "white bishop pinned, captures the pinning bishop",
			move:        "d2-a5",
			startingFEN: "4k3/8/8/b7/8/8/3B4/4K3 w - - 0 1",
			expectedErr: expectedErr{expected: false},
			PieceMoved:  newBishop(white),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gameToUpdate, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}
			gameToCompareAgainst, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}

			moveParts := strings.Split(tc.move, "-")
			startingCoords := gameToUpdate.Board.Coords[moveParts[0]]
			startingSquare := gameToUpdate.Board.Squares[startingCoords.Row][startingCoords.Col]
			endingCoords := gameToUpdate.Board.Coords[moveParts[1]]
			endingSquare := gameToUpdate.Board.Squares[endingCoords.Row][endingCoords.Col]

			assert.IsType(t, &bishop{}, startingSquare.PieceAt, "expected a bishop at starting Square, before moving")
			assert.Equal(t, tc.PieceMoved.GetPieceColor(), startingSquare.PieceAt.GetPieceColor())
			err = gameToUpdate.Update(tc.move)

			startingCoords = gameToUpdate.Board.Coords[moveParts[0]]
			startingSquare = gameToUpdate.Board.Squares[startingCoords.Row][startingCoords.Col]
			endingCoords = gameToUpdate.Board.Coords[moveParts[1]]
			endingSquare = gameToUpdate.Board.Squares[endingCoords.Row][endingCoords.Col]

			if tc.expectedErr.expected {
				assert.Error(t, err, "expected a non nil error")
				assert.ErrorIs(t, err, tc.expectedErr.errType, "expected a different error...")
				assert.Equal(t, gameToCompareAgainst, gameToUpdate, "expected both games to be the same")
			} else {
				assert.NoError(t, err, "expected a nil error")
				// knight is at ending Coords
				assert.True(t, endingSquare.IsOccupied, "expected ending Square to be occupied")
				assert.Equal(t, tc.PieceMoved, endingSquare.PieceAt, "expected ending Square to contain the bishop moved")
				// starting Square is empty
				assert.False(t, startingSquare.IsOccupied, "expected starting Square to be empty")
				assert.Equal(t, newEmpty(), startingSquare.PieceAt, "expected starting Square to be an empty Square")
				// turn changed
				assert.NotEqual(t, tc.PieceMoved.GetPieceColor(), gameToUpdate.ColorTurn, "turn didn't change")

				// bishop moves always clear enpassant Square
				assert.Equal(t, "", gameToUpdate.enPassantSquare, "enpassant Square didn't clear")
			}
		})
	}
}

func TestGetAvailableMovesRook(t *testing.T) {
	type testCase struct {
		name           string
		startingFEN    string
		startingSquare string
		expectedMoves  []Coords
	}

	testCases := []testCase{
		{
			name:           "a1 white rook starting moves",
			startingFEN:    "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			startingSquare: "a1",
			expectedMoves:  []Coords{},
		},
		{
			name:           "h1 white rook starting moves",
			startingFEN:    "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			startingSquare: "h1",
			expectedMoves:  []Coords{},
		},
		{
			name:           "a8 white rook starting moves",
			startingFEN:    "rnbqkbnr/pppppppp/8/8/3P4/8/PPP1PPPP/RNBQKBNR b KQkq d3 0 1",
			startingSquare: "a8",
			expectedMoves:  []Coords{},
		},
		{
			name:           "h8 white rook starting moves",
			startingFEN:    "rnbqkbnr/pppppppp/8/8/3P4/8/PPP1PPPP/RNBQKBNR b KQkq d3 0 1",
			startingSquare: "h8",
			expectedMoves:  []Coords{},
		},
		{
			name:           "white rook in the middle, many moves available",
			startingFEN:    "4k3/8/8/8/3R4/8/8/1K6 w - - 0 1",
			startingSquare: "d4",
			expectedMoves:  []Coords{{Row: 7, Col: 3}, {Row: 6, Col: 3}, {Row: 5, Col: 3}, {Row: 3, Col: 3}, {Row: 2, Col: 3}, {Row: 1, Col: 3}, {Row: 0, Col: 3}, {Row: 4, Col: 0}, {Row: 4, Col: 1}, {Row: 4, Col: 2}, {Row: 4, Col: 4}, {Row: 4, Col: 5}, {Row: 4, Col: 6}, {Row: 4, Col: 7}},
		},
		{
			name:           "black rook in the middle, many moves available",
			startingFEN:    "4k3/8/8/8/3r4/5R2/8/1K6 b - - 0 1",
			startingSquare: "d4",
			expectedMoves:  []Coords{{Row: 7, Col: 3}, {Row: 6, Col: 3}, {Row: 5, Col: 3}, {Row: 3, Col: 3}, {Row: 2, Col: 3}, {Row: 1, Col: 3}, {Row: 0, Col: 3}, {Row: 4, Col: 0}, {Row: 4, Col: 1}, {Row: 4, Col: 2}, {Row: 4, Col: 4}, {Row: 4, Col: 5}, {Row: 4, Col: 6}, {Row: 4, Col: 7}},
		},
		{
			name:           "white rook at h8, all edges available",
			startingFEN:    "7R/4k3/8/8/3r4/8/1K6/8 w - - 0 1",
			startingSquare: "h8",
			expectedMoves:  []Coords{{Row: 0, Col: 0}, {Row: 0, Col: 1}, {Row: 0, Col: 2}, {Row: 0, Col: 3}, {Row: 0, Col: 4}, {Row: 0, Col: 5}, {Row: 0, Col: 6}, {Row: 1, Col: 7}, {Row: 2, Col: 7}, {Row: 3, Col: 7}, {Row: 4, Col: 7}, {Row: 5, Col: 7}, {Row: 6, Col: 7}, {Row: 7, Col: 7}},
		},
		{
			name:           "white rook at a8, all edges available",
			startingFEN:    "R7/4k3/8/8/8/3r4/1K6/8 w - - 0 1",
			startingSquare: "a8",
			expectedMoves:  []Coords{{Row: 0, Col: 7}, {Row: 0, Col: 1}, {Row: 0, Col: 2}, {Row: 0, Col: 3}, {Row: 0, Col: 4}, {Row: 0, Col: 5}, {Row: 0, Col: 6}, {Row: 1, Col: 0}, {Row: 2, Col: 0}, {Row: 3, Col: 0}, {Row: 4, Col: 0}, {Row: 5, Col: 0}, {Row: 6, Col: 0}, {Row: 7, Col: 0}},
		},
		{
			name:           "black rook at a1, all edges available",
			startingFEN:    "8/4k3/6R1/8/8/8/1K6/r7 b - - 0 1",
			startingSquare: "a1",
			expectedMoves:  []Coords{{Row: 7, Col: 7}, {Row: 7, Col: 1}, {Row: 7, Col: 2}, {Row: 7, Col: 3}, {Row: 7, Col: 4}, {Row: 7, Col: 5}, {Row: 7, Col: 6}, {Row: 1, Col: 0}, {Row: 2, Col: 0}, {Row: 3, Col: 0}, {Row: 4, Col: 0}, {Row: 5, Col: 0}, {Row: 6, Col: 0}, {Row: 0, Col: 0}},
		},
		{
			name:           "white rook in the middle, take available in four directions",
			startingFEN:    "8/4k3/4p3/8/2n1R1b1/8/1K2pr2/8 w - - 0 1",
			startingSquare: "e4",
			expectedMoves:  []Coords{{Row: 2, Col: 4}, {Row: 3, Col: 4}, {Row: 5, Col: 4}, {Row: 6, Col: 4}, {Row: 4, Col: 2}, {Row: 4, Col: 3}, {Row: 4, Col: 5}, {Row: 4, Col: 6}},
		},
		{
			name:           "black rook in the middle, take available in four directions",
			startingFEN:    "8/1k6/5P2/8/3P1r1P/8/1K3P2/8 b - - 0 1",
			startingSquare: "f4",
			expectedMoves:  []Coords{{Row: 4, Col: 3}, {Row: 4, Col: 4}, {Row: 4, Col: 6}, {Row: 4, Col: 7}, {Row: 2, Col: 5}, {Row: 3, Col: 5}, {Row: 5, Col: 5}, {Row: 6, Col: 5}},
		},
		{
			name:           "white rook in the middle, surrounded by allies",
			startingFEN:    "8/3P1K2/8/1P1R3P/8/8/1k1P4/8 w - - 0 1",
			startingSquare: "d5",
			expectedMoves:  []Coords{{Row: 3, Col: 2}, {Row: 3, Col: 4}, {Row: 3, Col: 5}, {Row: 3, Col: 6}, {Row: 2, Col: 3}, {Row: 4, Col: 3}, {Row: 5, Col: 3}},
		},
		{
			name:           "black rook in the middle, surrounded by allies",
			startingFEN:    "8/5k2/4b3/8/2q1r2n/8/1K6/4n3 b - - 0 1",
			startingSquare: "e4",
			expectedMoves:  []Coords{{Row: 4, Col: 3}, {Row: 4, Col: 5}, {Row: 4, Col: 6}, {Row: 3, Col: 4}, {Row: 5, Col: 4}, {Row: 6, Col: 4}},
		},
		{
			name:           "white rook surrounded by enemy pawns",
			startingFEN:    "2k5/8/8/4p3/3pRp2/4p3/1K6/8 w - - 0 1",
			startingSquare: "e4",
			expectedMoves:  []Coords{{Row: 4, Col: 3}, {Row: 4, Col: 5}, {Row: 3, Col: 4}, {Row: 5, Col: 4}},
		},
		{
			name:           "black rook surrounded by enemy pawns",
			startingFEN:    "2k5/5P2/4PrP1/5P2/8/8/1K6/8 b - - 0 1",
			startingSquare: "f6",
			expectedMoves:  []Coords{{Row: 2, Col: 4}, {Row: 2, Col: 6}, {Row: 1, Col: 5}, {Row: 3, Col: 5}},
		},
		{
			name:           "white rook in the middle, with ally pawn at the right",
			startingFEN:    "4k3/8/8/8/3RP3/8/8/1K6 w - - 0 1",
			startingSquare: "d4",
			expectedMoves:  []Coords{{Row: 0, Col: 3}, {Row: 1, Col: 3}, {Row: 2, Col: 3}, {Row: 3, Col: 3}, {Row: 5, Col: 3}, {Row: 6, Col: 3}, {Row: 7, Col: 3}, {Row: 4, Col: 0}, {Row: 4, Col: 1}, {Row: 4, Col: 2}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			game, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}

			startingCoords := game.Board.Coords[tc.startingSquare]
			r := game.GetPieceAtCoords(startingCoords)

			assert.IsType(t, &rook{}, r, "expected a rook as Piece in starting Square")
			gotMoves := r.GetAvailableMoves(startingCoords, game)

			assert.ElementsMatch(t, tc.expectedMoves, gotMoves, "expected different moves")
		})
	}
}

func TestRookUpdateGame(t *testing.T) {
	type expectedErr struct {
		expected bool
		errType  error
	}

	type testCase struct {
		name                        string
		startingFEN                 string
		move                        string
		expectedErr                 expectedErr
		PieceMoved                  Piece
		expectedWhiteCastlingRights castlingRights
		expectedBlackCastlingRights castlingRights
	}

	testCases := []testCase{
		{
			name:                        "white rook, right caputre",
			startingFEN:                 "2b5/8/4k3/8/p1R3n1/2r5/8/1K6 w - - 0 1",
			move:                        "c4-g4",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newRook(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white rook, left caputre",
			startingFEN:                 "2b5/8/4k3/8/p1R3n1/2r5/8/1K6 w - - 0 1",
			move:                        "c4-a4",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newRook(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white rook, up capture",
			startingFEN:                 "2b5/8/4k3/8/p1R3n1/2r5/8/1K6 w - - 0 1",
			move:                        "c4-c8",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newRook(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white rook, down capture",
			startingFEN:                 "2b5/8/4k3/8/p1R3n1/2r5/8/1K6 w - - 0 1",
			move:                        "c4-c3",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newRook(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black rook, right capture",
			startingFEN:                 "2P4k/Q1r4N/8/8/8/8/2P5/K7 b - - 0 1",
			move:                        "c7-h7",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newRook(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black rook, left capture",
			startingFEN:                 "2P4k/Q1r4N/8/8/8/8/2P5/K7 b - - 0 1",
			move:                        "c7-a7",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newRook(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black rook, up capture",
			startingFEN:                 "2P4k/Q1r4N/8/8/8/8/2P5/K7 b - - 0 1",
			move:                        "c7-c8",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newRook(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black rook, down capture",
			startingFEN:                 "2P4k/Q1r4N/8/8/8/8/2P5/K7 b - - 0 1",
			move:                        "c7-c2",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newRook(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white rook, invalid move",
			startingFEN:                 "8/8/4k3/2n5/8/3R4/1K6/8 w - - 0 1",
			move:                        "d3-c5",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newRook(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black rook, tries to jump over Piece",
			startingFEN:                 "8/8/4k3/2n3r1/8/3R2B1/1K6/8 b - - 0 1",
			move:                        "g5-g2",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newRook(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white rook, valid move with enpassant active and updates white queen side castling",
			startingFEN:                 "r1bqkbnr/pppp3p/2n1ppp1/8/1P1P4/4P3/P1PN1PPP/R1BQKBNR w KQkq - 0 1",
			move:                        "a1-b1",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newRook(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:                        "black rook, valid move with enpassant active and updates white queen side castling",
			startingFEN:                 "r1bqkb1r/ppppn3/2n1ppp1/7p/1P1P4/4PN1P/P1PNBPP1/1RBQK2R b Kkq - 0 1",
			move:                        "h8-g8",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newRook(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: true},
		},
		{
			name:                        "white rook, valid move with enpassant active",
			startingFEN:                 "rnbqkbnr/pppp1ppp/8/4p3/8/7P/PPPPPPP1/RNBQKBNR w KQkq e6 0 2",
			move:                        "h1-h2",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newRook(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:                        "white rook, pinned",
			startingFEN:                 "8/3r4/8/8/3R1q2/3K4/8/k7 w - - 0 1",
			move:                        "d4-f4",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newRook(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:                        "black rook, pinned, leaves the file",
			startingFEN:                 "4k3/4r3/8/8/8/8/8/4RK2 b - - 0 1",
			move:                        "e7-d7",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newRook(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black rook, pinned, moves along the file",
			startingFEN:                 "4k3/4r3/8/8/8/8/8/4RK2 b - - 0 1",
			move:                        "e7-e4",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newRook(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black rook, pinned, captures the pinning rook",
			startingFEN:                 "4k3/4r3/8/8/8/8/8/4RK2 b - - 0 1",
			move:                        "e7-e1",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newRook(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black rook leaves a8, black loses queen side castling",
			startingFEN:                 "r3k3/8/8/8/8/8/8/4K3 b q - 0 1",
			move:                        "a8-a5",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newRook(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gameToUpdate, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}
			gameToCompareAgainst, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}

			moveParts := strings.Split(tc.move, "-")
			startingCoords := gameToUpdate.Board.Coords[moveParts[0]]
			startingSquare := gameToUpdate.Board.Squares[startingCoords.Row][startingCoords.Col]
			endingCoords := gameToUpdate.Board.Coords[moveParts[1]]
			endingSquare := gameToUpdate.Board.Squares[endingCoords.Row][endingCoords.Col]

			assert.IsType(t, &rook{}, startingSquare.PieceAt, "expected a rook at starting Square, before moving")
			assert.Equal(t, tc.PieceMoved.GetPieceColor(), startingSquare.PieceAt.GetPieceColor())
			err = gameToUpdate.Update(tc.move)

			startingCoords = gameToUpdate.Board.Coords[moveParts[0]]
			startingSquare = gameToUpdate.Board.Squares[startingCoords.Row][startingCoords.Col]
			endingCoords = gameToUpdate.Board.Coords[moveParts[1]]
			endingSquare = gameToUpdate.Board.Squares[endingCoords.Row][endingCoords.Col]

			if tc.expectedErr.expected {
				assert.Error(t, err, "expected a non nil error")
				assert.ErrorIs(t, err, tc.expectedErr.errType, "expected a different error...")
				assert.Equal(t, gameToCompareAgainst, gameToUpdate, "expected both games to be the same")
			} else {
				assert.NoError(t, err, "expected a nil error")
				// knight is at ending Coords
				assert.True(t, endingSquare.IsOccupied, "expected ending Square to be occupied")
				assert.Equal(t, tc.PieceMoved, endingSquare.PieceAt, "expected ending Square to contain the rook moved")
				// starting Square is empty
				assert.False(t, startingSquare.IsOccupied, "expected starting Square to be empty")
				assert.Equal(t, newEmpty(), startingSquare.PieceAt, "expected starting Square to be an empty Square")
				// turn changed
				assert.NotEqual(t, tc.PieceMoved.GetPieceColor(), gameToUpdate.ColorTurn, "turn didn't change")

				// rook moves always clear enpassant Square
				assert.Equal(t, "", gameToUpdate.enPassantSquare, "enpassant Square didn't clear")
				// check castling rights
				assert.Equal(t, tc.expectedWhiteCastlingRights, gameToUpdate.whiteCastlingRights, "expected white castling right to be different")
				assert.Equal(t, tc.expectedBlackCastlingRights, gameToUpdate.blackCastlingRights, "expected black castling right to be different")

			}
		})
	}
}

func TestGetAvailableMovesQueen(t *testing.T) {
	type testCase struct {
		name           string
		startingFEN    string
		startingSquare string
		expectedMoves  []Coords
	}

	testCases := []testCase{
		{
			name:           "white queen in the middle, surrounded by enemies",
			startingFEN:    "6k1/8/2npp3/2pQp3/2ppn3/8/8/K7 w - - 0 1",
			startingSquare: "d5",
			expectedMoves:  []Coords{{Row: 2, Col: 2}, {Row: 2, Col: 3}, {Row: 2, Col: 4}, {Row: 3, Col: 2}, {Row: 3, Col: 4}, {Row: 4, Col: 2}, {Row: 4, Col: 3}, {Row: 4, Col: 4}},
		},
		{
			name:           "black queen in the middle, surrounded by enemies",
			startingFEN:    "6k1/8/2NPN3/2RqR3/2PBP3/8/8/K7 b - - 0 1",
			startingSquare: "d5",
			expectedMoves:  []Coords{{Row: 2, Col: 2}, {Row: 2, Col: 3}, {Row: 2, Col: 4}, {Row: 3, Col: 2}, {Row: 3, Col: 4}, {Row: 4, Col: 2}, {Row: 4, Col: 3}, {Row: 4, Col: 4}},
		},
		{
			name:           "white queen at a1, all moves available",
			startingFEN:    "8/8/8/8/8/1k6/4K3/Q7 w - - 0 1",
			startingSquare: "a1",
			expectedMoves: []Coords{
				{Row: 7, Col: 1},
				{Row: 7, Col: 2},
				{Row: 7, Col: 3},
				{Row: 7, Col: 4},
				{Row: 7, Col: 5},
				{Row: 7, Col: 6},
				{Row: 7, Col: 7},
				{Row: 0, Col: 0},
				{Row: 1, Col: 0},
				{Row: 2, Col: 0},
				{Row: 3, Col: 0},
				{Row: 4, Col: 0},
				{Row: 5, Col: 0},
				{Row: 6, Col: 0},
				{Row: 6, Col: 1},
				{Row: 5, Col: 2},
				{Row: 4, Col: 3},
				{Row: 3, Col: 4},
				{Row: 2, Col: 5},
				{Row: 1, Col: 6},
				{Row: 0, Col: 7},
			},
		},
		{
			name:           "black queen at a8, all moves available",
			startingFEN:    "q7/8/8/8/8/1k6/4K3/8 b - - 0 1",
			startingSquare: "a8",
			expectedMoves: []Coords{
				{Row: 0, Col: 1},
				{Row: 0, Col: 2},
				{Row: 0, Col: 3},
				{Row: 0, Col: 4},
				{Row: 0, Col: 5},
				{Row: 0, Col: 6},
				{Row: 0, Col: 7},
				{Row: 1, Col: 0},
				{Row: 2, Col: 0},
				{Row: 3, Col: 0},
				{Row: 4, Col: 0},
				{Row: 5, Col: 0},
				{Row: 6, Col: 0},
				{Row: 7, Col: 0},
				{Row: 1, Col: 1},
				{Row: 2, Col: 2},
				{Row: 3, Col: 3},
				{Row: 4, Col: 4},
				{Row: 5, Col: 5},
				{Row: 6, Col: 6},
				{Row: 7, Col: 7},
			},
		},
		{
			name:           "white queen at h8, all moves available",
			startingFEN:    "7Q/8/8/8/8/1k6/4K3/8 w - - 0 1",
			startingSquare: "h8",
			expectedMoves: []Coords{
				{Row: 0, Col: 0},
				{Row: 0, Col: 1},
				{Row: 0, Col: 2},
				{Row: 0, Col: 3},
				{Row: 0, Col: 4},
				{Row: 0, Col: 5},
				{Row: 0, Col: 6},
				{Row: 1, Col: 7},
				{Row: 2, Col: 7},
				{Row: 3, Col: 7},
				{Row: 4, Col: 7},
				{Row: 5, Col: 7},
				{Row: 6, Col: 7},
				{Row: 7, Col: 7},
				{Row: 1, Col: 6},
				{Row: 2, Col: 5},
				{Row: 3, Col: 4},
				{Row: 4, Col: 3},
				{Row: 5, Col: 2},
				{Row: 6, Col: 1},
				{Row: 7, Col: 0},
			},
		},
		{
			name:           "black queen at h1, all moves available",
			startingFEN:    "8/8/8/8/8/1k6/4K3/7q b - - 0 1",
			startingSquare: "h1",
			expectedMoves: []Coords{
				{Row: 7, Col: 0},
				{Row: 7, Col: 1},
				{Row: 7, Col: 2},
				{Row: 7, Col: 3},
				{Row: 7, Col: 4},
				{Row: 7, Col: 5},
				{Row: 7, Col: 6},
				{Row: 0, Col: 7},
				{Row: 1, Col: 7},
				{Row: 2, Col: 7},
				{Row: 3, Col: 7},
				{Row: 4, Col: 7},
				{Row: 5, Col: 7},
				{Row: 6, Col: 7},
				{Row: 0, Col: 0},
				{Row: 1, Col: 1},
				{Row: 2, Col: 2},
				{Row: 3, Col: 3},
				{Row: 4, Col: 4},
				{Row: 5, Col: 5},
				{Row: 6, Col: 6},
			},
		},
		{
			name:           "white queen in the middle, with allies one Square in each direction",
			startingFEN:    "8/7k/1N1B1N2/8/1R1Q1R2/8/1N1B1N2/7K w - - 0 1",
			startingSquare: "d4",
			expectedMoves: []Coords{
				{Row: 3, Col: 2},
				{Row: 3, Col: 3},
				{Row: 3, Col: 4},
				{Row: 4, Col: 2},
				{Row: 4, Col: 4},
				{Row: 5, Col: 2},
				{Row: 5, Col: 3},
				{Row: 5, Col: 4},
			},
		},
		{
			name:           "black queen in the middle, with allies one Square in each direction",
			startingFEN:    "8/7K/1n1b1n2/8/1r1q1r2/8/1n1b1n2/7k b - - 0 1",
			startingSquare: "d4",
			expectedMoves: []Coords{
				{Row: 3, Col: 2},
				{Row: 3, Col: 3},
				{Row: 3, Col: 4},
				{Row: 4, Col: 2},
				{Row: 4, Col: 4},
				{Row: 5, Col: 2},
				{Row: 5, Col: 3},
				{Row: 5, Col: 4},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			game, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}

			startingCoords := game.Board.Coords[tc.startingSquare]
			q := game.GetPieceAtCoords(startingCoords)

			assert.IsType(t, &queen{}, q, "expected a queen as Piece in starting Square")
			gotMoves := q.GetAvailableMoves(startingCoords, game)

			assert.ElementsMatch(t, tc.expectedMoves, gotMoves, "expected different moves")
		})
	}
}

func TestQueenUpdateGame(t *testing.T) {
	type expectedErr struct {
		expected bool
		errType  error
	}

	type testCase struct {
		name                        string
		startingFEN                 string
		move                        string
		expectedErr                 expectedErr
		PieceMoved                  Piece
		expectedWhiteCastlingRights castlingRights
		expectedBlackCastlingRights castlingRights
	}

	testCases := []testCase{
		{
			name:                        "white queen, right capture",
			startingFEN:                 "8/2k5/8/8/3Q2n1/8/8/1K6 w - - 0 1",
			move:                        "d4-g4",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white queen, down capture",
			startingFEN:                 "8/2k5/8/8/3Q2n1/3r4/8/1K6 w - - 0 1",
			move:                        "d4-d3",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white queen, left capture",
			startingFEN:                 "8/2k5/8/8/1p1Q2n1/3r4/8/1K6 w - - 0 1",
			move:                        "d4-b4",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white queen, up capture",
			startingFEN:                 "3b4/1k6/8/8/1p1Q2n1/3r4/8/1K6 w - - 0 1",
			move:                        "d4-d8",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white queen, right up capture",
			startingFEN:                 "3b3r/1k6/8/8/1p1Q2n1/3r4/8/1K6 w - - 0 1",
			move:                        "d4-h8",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white queen, left up capture",
			startingFEN:                 "3b3r/qk6/8/8/1p1Q2n1/3r4/8/1K6 w - - 0 1",
			move:                        "d4-a7",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white queen, down left, capture",
			startingFEN:                 "3b3r/qk6/8/8/1p1Q2n1/2pr4/8/1K6 w - - 0 1",
			move:                        "d4-c3",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white queen, down right, capture",
			startingFEN:                 "3b3r/qk6/8/8/1p1Q2n1/2pr4/8/1K4n1 w - - 0 1",
			move:                        "d4-g1",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white queen, ilegal move",
			startingFEN:                 "3b3r/qk6/8/8/1p1Q2n1/2pr4/8/1K4n1 w - - 0 1",
			move:                        "d4-f5",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newQueen(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen, right capture",
			startingFEN:                 "3BQ2R/1k6/8/8/1P1q2N1/2PN4/8/1K4N1 b - - 0 1",
			move:                        "d4-g4",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen, up capture",
			startingFEN:                 "3B1Q1R/1k6/8/8/1P1q2N1/2PN4/8/1K4N1 b - - 0 1",
			move:                        "d4-d8",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen, left capture",
			startingFEN:                 "3B1Q1R/1k6/8/8/1P1q2N1/2PN4/8/1K4N1 b - - 0 1",
			move:                        "d4-b4",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen, down capture",
			startingFEN:                 "3B1Q1R/1k6/8/8/1P1q2N1/2PN4/8/1K4N1 b - - 0 1",
			move:                        "d4-d3",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen, right up, capture",
			startingFEN:                 "3B1Q1R/1k6/8/8/1P1q2N1/2PN4/8/1K4N1 b - - 0 1",
			move:                        "d4-h8",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen, left up, capture",
			startingFEN:                 "3B1Q1R/1k6/8/8/1P1q2N1/2PN4/8/1K4N1 b - - 0 1",
			move:                        "d4-a7",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen, left down, capture",
			startingFEN:                 "3B1Q1R/1k6/8/8/1P1q2N1/2PN4/8/1K4N1 b - - 0 1",
			move:                        "d4-c3",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen, right down, capture",
			startingFEN:                 "3B1Q1R/1k6/8/8/1P1q2N1/2PN4/8/1K4N1 b - - 0 1",
			move:                        "d4-g1",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen, illegal move",
			startingFEN:                 "3B1Q1R/1k6/8/8/1P1q2N1/2PN4/8/1K4N1 b - - 0 1",
			move:                        "d4-b3",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen, illegal move, tries to jump over Piece",
			startingFEN:                 "3B3R/Qk6/8/8/1P1q2N1/2PN4/8/1K4N1 b - - 0 1",
			move:                        "d4-h4",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white queen, legal move, check if castling rights are preserved",
			startingFEN:                 "r2qk2r/8/8/8/8/8/8/R2QK2R w KQkq - 0 1",
			move:                        "d1-d4",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:                        "black queen, legal move, check if castling rights are preserved",
			startingFEN:                 "r2qk2r/8/8/8/8/8/8/R2QK2R b KQkq - 0 1",
			move:                        "d8-d5",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:                        "white queen takes king side black rook",
			startingFEN:                 "4k2r/8/8/8/3Q4/8/4K3/8 w k - 0 1",
			move:                        "d4-h8",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen takes queen side white rook",
			startingFEN:                 "r3k2r/8/8/8/8/2q5/3P3P/R3K2R b KQkq - 0 1",
			move:                        "c3-a1",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:                        "white queen valid move with enpassant active",
			startingFEN:                 "4k3/8/8/3pP3/8/8/8/3QK3 w - d6 0 1",
			move:                        "d1-a4",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen caputres rook at h1, white loses king side castling",
			startingFEN:                 "r3k2r/8/8/8/4q3/8/4P3/R3K2R b KQkq - 0 1",
			move:                        "e4-h1",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:                        "white queen caputres rook at a8, black loses queen side castling",
			startingFEN:                 "r3k2r/4p3/8/8/4Q3/8/8/R3K2R w KQkq - 0 1",
			move:                        "e4-a8",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: false},
		},
		{
			name:                        "white queen caputres rook at h8, black loses queen side castling",
			startingFEN:                 "r3k2r/8/8/8/3Q4/8/8/R3K2R w KQkq - 0 1",
			move:                        "d4-h8",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: true},
		},
		{
			name:                        "black queen, pinned, leaves the file",
			startingFEN:                 "4k3/8/4q3/8/8/8/8/4RK2 b - - 0 1",
			move:                        "e6-d5",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen, pinned, moves along the file",
			startingFEN:                 "4k3/8/4q3/8/8/8/8/4RK2 b - - 0 1",
			move:                        "e6-e2",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newQueen(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gameToUpdate, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}
			gameToCompareAgainst, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}

			moveParts := strings.Split(tc.move, "-")
			startingCoords := gameToUpdate.Board.Coords[moveParts[0]]
			startingSquare := gameToUpdate.Board.Squares[startingCoords.Row][startingCoords.Col]
			endingCoords := gameToUpdate.Board.Coords[moveParts[1]]
			endingSquare := gameToUpdate.Board.Squares[endingCoords.Row][endingCoords.Col]

			assert.IsType(t, &queen{}, startingSquare.PieceAt, "expected a queen at starting Square, before moving")
			assert.Equal(t, tc.PieceMoved.GetPieceColor(), startingSquare.PieceAt.GetPieceColor())
			err = gameToUpdate.Update(tc.move)

			startingCoords = gameToUpdate.Board.Coords[moveParts[0]]
			startingSquare = gameToUpdate.Board.Squares[startingCoords.Row][startingCoords.Col]
			endingCoords = gameToUpdate.Board.Coords[moveParts[1]]
			endingSquare = gameToUpdate.Board.Squares[endingCoords.Row][endingCoords.Col]

			if tc.expectedErr.expected {
				assert.Error(t, err, "expected a non nil error")
				assert.ErrorIs(t, err, tc.expectedErr.errType, "expected a different error...")
				assert.Equal(t, gameToCompareAgainst, gameToUpdate, "expected both games to be the same")
			} else {
				assert.NoError(t, err, "expected a nil error")
				// knight is at ending Coords
				assert.True(t, endingSquare.IsOccupied, "expected ending Square to be occupied")
				assert.Equal(t, tc.PieceMoved, endingSquare.PieceAt, "expected ending Square to contain the queen moved")
				// starting Square is empty
				assert.False(t, startingSquare.IsOccupied, "expected starting Square to be empty")
				assert.Equal(t, newEmpty(), startingSquare.PieceAt, "expected starting Square to be an empty Square")
				// turn changed
				assert.NotEqual(t, tc.PieceMoved.GetPieceColor(), gameToUpdate.ColorTurn, "turn didn't change")

				// queen moves always clear enpassant Square
				assert.Equal(t, "", gameToUpdate.enPassantSquare, "enpassant Square didn't clear")
				// check castling rights
				assert.Equal(t, tc.expectedWhiteCastlingRights, gameToUpdate.whiteCastlingRights, "expected white castling right to be different")
				assert.Equal(t, tc.expectedBlackCastlingRights, gameToUpdate.blackCastlingRights, "expected black castling right to be different")

			}
		})
	}
}

func TestGetAvailableMovesKing(t *testing.T) {
	type testCase struct {
		name           string
		startingFEN    string
		startingSquare string
		expectedMoves  []Coords
	}

	testCases := []testCase{
		{
			name:           "white king in the middle, all available moves",
			startingFEN:    "8/8/5k2/8/2K5/8/8/r6R w - - 0 1",
			startingSquare: "c4",
			expectedMoves:  []Coords{{Row: 3, Col: 1}, {Row: 3, Col: 2}, {Row: 3, Col: 3}, {Row: 4, Col: 1}, {Row: 4, Col: 3}, {Row: 5, Col: 1}, {Row: 5, Col: 2}, {Row: 5, Col: 3}},
		},
		{
			name:           "black king in the middle, all available moves",
			startingFEN:    "8/8/5k2/8/2K5/8/8/r6R b - - 0 1",
			startingSquare: "f6",
			expectedMoves:  []Coords{{Row: 1, Col: 4}, {Row: 1, Col: 5}, {Row: 1, Col: 6}, {Row: 2, Col: 4}, {Row: 2, Col: 6}, {Row: 3, Col: 4}, {Row: 3, Col: 5}, {Row: 3, Col: 6}},
		},
		{
			name:           "white king starting moves",
			startingFEN:    "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			startingSquare: "e1",
			expectedMoves:  []Coords{},
		},
		{
			name:           "black king starting moves",
			startingFEN:    "rnbqkbnr/pppppppp/8/8/8/2N5/PPPPPPPP/R1BQKBNR b KQkq - 0 1",
			startingSquare: "e8",
			expectedMoves:  []Coords{},
		},
		{
			name:           "white king with queen side castle available",
			startingFEN:    "r3kbnr/pbpqpppp/1pnp4/8/8/1PNP1N2/PBPQPPPP/R3KB1R w KQkq - 0 1",
			startingSquare: "e1",
			expectedMoves:  []Coords{{Row: 7, Col: 3}, {Row: 7, Col: 2}},
		},
		{
			name:           "black king with queen side castle available",
			startingFEN:    "r3kbnr/pbpqpppp/1pnp4/8/8/1PNP1NP1/PBPQPP1P/R3KB1R b KQkq - 0 1",
			startingSquare: "e8",
			expectedMoves:  []Coords{{Row: 0, Col: 3}, {Row: 0, Col: 2}},
		},
		{
			name:           "black king with both sides castle available",
			startingFEN:    "r3k2r/pbpqppbp/1pnp1np1/8/4P3/1PNP1NPP/PBPQ1PB1/R3K2R b KQkq - 0 1",
			startingSquare: "e8",
			expectedMoves:  []Coords{{Row: 0, Col: 3}, {Row: 0, Col: 2}, {Row: 0, Col: 5}, {Row: 0, Col: 6}},
		},
		{
			name:           "black king with both sides castle available",
			startingFEN:    "r3k2r/pbpqppbp/1p1p1np1/4n3/4P3/1PNP1NPP/PBPQ1PB1/R3K2R w KQkq - 0 1",
			startingSquare: "e1",
			expectedMoves:  []Coords{{Row: 7, Col: 3}, {Row: 7, Col: 2}, {Row: 7, Col: 5}, {Row: 7, Col: 6}, {Row: 6, Col: 4}},
		},
		{
			name:           "white king with only king side available",
			startingFEN:    "1r2k2r/pbpqppbp/1p1p1np1/4n3/4P3/1PNP1NPP/PBPQ1PB1/1R2K2R w Kk - 0 1",
			startingSquare: "e1",
			expectedMoves:  []Coords{{Row: 7, Col: 3}, {Row: 7, Col: 5}, {Row: 7, Col: 6}, {Row: 6, Col: 4}},
		},
		{
			name:           "black king with only king side available",
			startingFEN:    "1r2k2r/pbpqppbp/1p1p1np1/3Nn3/4P3/1P1P1NPP/PBPQ1PB1/1R2K2R b Kk - 0 1",
			startingSquare: "e8",
			expectedMoves:  []Coords{{Row: 0, Col: 3}, {Row: 0, Col: 5}, {Row: 0, Col: 6}},
		},
		{
			name:           "black king with enemies up, down, right, left",
			startingFEN:    "8/8/3pNp2/3BkB2/3pNp2/8/8/K7 b - - 0 1",
			startingSquare: "e5",
			expectedMoves:  []Coords{{Row: 2, Col: 4}, {Row: 4, Col: 4}, {Row: 3, Col: 3}, {Row: 3, Col: 5}},
		},
		{
			name:           "white king with enemies up, down, right, left",
			startingFEN:    "8/8/3PnP2/3bKb2/3PnP2/8/8/k7 w - - 0 1",
			startingSquare: "e5",
			expectedMoves:  []Coords{{Row: 2, Col: 4}, {Row: 4, Col: 4}, {Row: 3, Col: 3}, {Row: 3, Col: 5}},
		},
		{
			name:           "black king with enemies in all diagonals",
			startingFEN:    "8/8/3PpP2/3pkp2/3PpP2/8/8/K7 b - - 0 1",
			startingSquare: "e5",
			expectedMoves:  []Coords{{Row: 2, Col: 3}, {Row: 2, Col: 5}, {Row: 4, Col: 3}, {Row: 4, Col: 5}},
		},
		{
			name:           "white king at h1, only 2 pseudo legal moves",
			startingFEN:    "k7/8/8/8/8/8/6Pp/7K w - - 0 1",
			startingSquare: "h1",
			expectedMoves:  []Coords{{Row: 7, Col: 6}, {Row: 6, Col: 7}},
		},
		{
			name:           "white king at a1, only 2 pseudo legal moves",
			startingFEN:    "k7/8/8/8/8/8/pP6/K7 w - - 0 1",
			startingSquare: "a1",
			expectedMoves:  []Coords{{Row: 6, Col: 0}, {Row: 7, Col: 1}},
		},
		{
			name:           "black king at a8, only 2 pseudo legal moves",
			startingFEN:    "k7/Pp6/8/8/8/8/8/K7 b - - 0 1",
			startingSquare: "a8",
			expectedMoves:  []Coords{{Row: 1, Col: 0}, {Row: 0, Col: 1}},
		},
		{
			name:           "black king at h8, only 2 pseudo legal moves",
			startingFEN:    "7k/6pP/8/8/8/8/8/K7 b - - 0 1",
			startingSquare: "h8",
			expectedMoves:  []Coords{{Row: 1, Col: 7}, {Row: 0, Col: 6}},
		},
		{
			name:           "black king at g7, all moves available",
			startingFEN:    "8/6k1/8/8/8/8/1K6/8 b - - 0 1",
			startingSquare: "g7",
			expectedMoves:  []Coords{{Row: 0, Col: 5}, {Row: 0, Col: 6}, {Row: 0, Col: 7}, {Row: 1, Col: 5}, {Row: 1, Col: 7}, {Row: 2, Col: 5}, {Row: 2, Col: 6}, {Row: 2, Col: 7}},
		},
		{
			name:           "white king at g7, all moves available",
			startingFEN:    "8/6k1/8/8/8/8/1K6/8 w - - 0 1",
			startingSquare: "b2",
			expectedMoves:  []Coords{{Row: 5, Col: 0}, {Row: 5, Col: 1}, {Row: 5, Col: 2}, {Row: 6, Col: 0}, {Row: 6, Col: 2}, {Row: 7, Col: 0}, {Row: 7, Col: 1}, {Row: 7, Col: 2}},
		},
		{
			name:           "white king at a5",
			startingFEN:    "8/8/8/K6k/8/8/8/8 w - - 0 1",
			startingSquare: "a5",
			expectedMoves:  []Coords{{Row: 2, Col: 0}, {Row: 2, Col: 1}, {Row: 3, Col: 1}, {Row: 4, Col: 0}, {Row: 4, Col: 1}},
		},
		{
			name:           "black king at h5",
			startingFEN:    "8/8/8/K6k/8/8/8/8 b - - 0 1",
			startingSquare: "h5",
			expectedMoves:  []Coords{{Row: 2, Col: 7}, {Row: 2, Col: 6}, {Row: 3, Col: 6}, {Row: 4, Col: 7}, {Row: 4, Col: 6}},
		},
		{
			name:           "white king at e1, with queen at d1. king side castle available",
			startingFEN:    "r3k2r/8/8/8/8/8/8/R2QK2R w KQkq - 0 1",
			startingSquare: "e1",
			expectedMoves:  []Coords{{Row: 6, Col: 3}, {Row: 6, Col: 4}, {Row: 6, Col: 5}, {Row: 7, Col: 5}, {Row: 7, Col: 6}},
		},
		{
			name:           "white king at e1, with queen at c1. king side castle available",
			startingFEN:    "r3k2r/8/8/8/8/8/8/R1Q1K2R w KQkq - 0 1",
			startingSquare: "e1",
			expectedMoves:  []Coords{{Row: 6, Col: 3}, {Row: 6, Col: 4}, {Row: 6, Col: 5}, {Row: 7, Col: 5}, {Row: 7, Col: 6}, {Row: 7, Col: 3}},
		},
		{
			name:           "white king at e1, with queen at g1. queen side castle available",
			startingFEN:    "r3k2r/8/8/8/8/8/8/R3K1QR w KQkq - 0 1",
			startingSquare: "e1",
			expectedMoves:  []Coords{{Row: 6, Col: 3}, {Row: 6, Col: 4}, {Row: 6, Col: 5}, {Row: 7, Col: 2}, {Row: 7, Col: 3}, {Row: 7, Col: 5}},
		},
		{
			name:           "black king at e8, with queen at d8. king side castle available",
			startingFEN:    "r2qk2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			startingSquare: "e8",
			expectedMoves:  []Coords{{Row: 1, Col: 3}, {Row: 1, Col: 4}, {Row: 1, Col: 5}, {Row: 0, Col: 5}, {Row: 0, Col: 6}},
		},
		{
			name:           "black king at e8, with queen at c8. king side castle available",
			startingFEN:    "r1q1k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			startingSquare: "e8",
			expectedMoves:  []Coords{{Row: 1, Col: 3}, {Row: 1, Col: 4}, {Row: 1, Col: 5}, {Row: 0, Col: 5}, {Row: 0, Col: 6}, {Row: 0, Col: 3}},
		},
		{
			name:           "black king at e8, with queen at g8. queen side castle available",
			startingFEN:    "r3k1qr/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			startingSquare: "e8",
			expectedMoves:  []Coords{{Row: 1, Col: 3}, {Row: 1, Col: 4}, {Row: 1, Col: 5}, {Row: 0, Col: 2}, {Row: 0, Col: 3}, {Row: 0, Col: 5}},
		},
		{
			name:           "white king, no castling",
			startingFEN:    "r3k2r/8/8/8/8/8/8/R3K2R w kq - 0 1",
			startingSquare: "e1",
			expectedMoves:  []Coords{{Row: 7, Col: 3}, {Row: 7, Col: 5}, {Row: 6, Col: 3}, {Row: 6, Col: 4}, {Row: 6, Col: 5}},
		},
		{
			name:           "black king, no castling",
			startingFEN:    "r3k2r/8/8/8/8/8/8/R3K2R b KQ - 0 1",
			startingSquare: "e8",
			expectedMoves:  []Coords{{Row: 0, Col: 3}, {Row: 0, Col: 5}, {Row: 1, Col: 3}, {Row: 1, Col: 4}, {Row: 1, Col: 5}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			game, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}

			startingCoords := game.Board.Coords[tc.startingSquare]
			k := game.GetPieceAtCoords(startingCoords)

			assert.IsType(t, &king{}, k, "expected a king as Piece in starting Square")
			gotMoves := k.GetAvailableMoves(startingCoords, game)

			assert.ElementsMatch(t, tc.expectedMoves, gotMoves, "expected different moves")
		})
	}
}

func TestKingUpdateGame(t *testing.T) {
	type expectedErr struct {
		expected bool
		errType  error
	}

	type testCase struct {
		name                        string
		startingFEN                 string
		move                        string
		expectedErr                 expectedErr
		PieceMoved                  Piece
		expectedWhiteCastlingRights castlingRights
		expectedBlackCastlingRights castlingRights
	}

	testCases := []testCase{
		{
			name:                        "white queen side castle",
			startingFEN:                 "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			move:                        "e1-c1",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:                        "white king side castle",
			startingFEN:                 "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			move:                        "e1-g1",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:                        "black king side castle",
			startingFEN:                 "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			move:                        "e8-g8",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newKing(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen side castle",
			startingFEN:                 "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			move:                        "e8-c8",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newKing(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white king tries to walk into check",
			startingFEN:                 "2k5/8/8/8/8/8/r7/3K4 w - - 0 1",
			move:                        "d1-d2",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white king tries to step next to black pawn",
			startingFEN:                 "4k3/8/8/8/8/3p4/8/4K3 w - - 0 1",
			move:                        "e1-e2",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white king steps in front of black pawn",
			startingFEN:                 "4k3/8/8/8/8/3p4/8/4K3 w - - 0 1",
			move:                        "e1-d2",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black king tries to step next to white pawn",
			startingFEN:                 "4k3/8/3P4/8/8/8/8/4K3 b - - 0 1",
			move:                        "e8-e7",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black king steps in front of white pawn",
			startingFEN:                 "4k3/8/3P4/8/8/8/8/4K3 b - - 0 1",
			move:                        "e8-d7",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newKing(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white king tries to step into knight attack, right",
			startingFEN:                 "4k3/8/8/8/8/5n2/8/3K4 w - - 0 1",
			move:                        "d1-e1",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white king tries to step into knight attack, up",
			startingFEN:                 "4k3/8/8/8/8/5n2/8/3K4 w - - 0 1",
			move:                        "d1-d2",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white king avoids knight attack",
			startingFEN:                 "4k3/8/8/8/8/5n2/8/3K4 w - - 0 1",
			move:                        "d1-c1",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white king tries to step next to black king",
			startingFEN:                 "8/8/8/3k4/8/3K4/8/8 w - - 0 1",
			move:                        "d3-d4",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white king steps away from black king",
			startingFEN:                 "8/8/8/3k4/8/3K4/8/8 w - - 0 1",
			move:                        "d3-c2",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white king tries to capture protected rook",
			startingFEN:                 "4k3/8/8/8/8/2b5/3r4/4K3 w - - 0 1",
			move:                        "e1-d2",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white king side castle into attacked Square",
			startingFEN:                 "4k3/8/8/8/8/8/6r1/4K2R w K - 0 1",
			move:                        "e1-g1",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black king side castle into attacked Square",
			startingFEN:                 "4k2r/6R1/8/8/8/8/8/4K3 b k - 0 1",
			move:                        "e8-g8",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: false},
		},
		{
			name:                        "white queen side castle blocked by knight at b1",
			startingFEN:                 "4k3/8/8/8/8/8/8/RN2K3 w Q - 0 1",
			move:                        "e1-c1",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black queen side castle blocked by knight at b8",
			startingFEN:                 "rn2k3/8/8/8/8/8/8/4K3 b q - 0 1",
			move:                        "e8-c8",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: true},
		},
		{
			name:                        "black king side castle blocked by bishop at f8",
			startingFEN:                 "4kb1r/8/8/8/8/8/8/4K3 b k - 0 1",
			move:                        "e8-g8",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: false},
		},
		{
			name:                        "white king normal move",
			startingFEN:                 "4k3/8/8/8/3K4/8/8/8 w - - 0 1",
			move:                        "d4-d5",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black king normal move",
			startingFEN:                 "8/8/8/4k3/8/8/8/4K3 b - - 0 1",
			move:                        "e5-e6",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newKing(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white king captures knight",
			startingFEN:                 "4k3/8/8/8/8/8/3n4/4K3 w - - 0 1",
			move:                        "e1-d2",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "black king captures knight",
			startingFEN:                 "4k3/3N4/8/8/8/8/8/4K3 b - - 0 1",
			move:                        "e8-d7",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newKing(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white king moves on blacks turn",
			startingFEN:                 "4k3/8/8/8/8/8/8/4K3 b - - 0 1",
			move:                        "e1-e2",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidTurn},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white king moves without castling, loses both castling rights",
			startingFEN:                 "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			move:                        "e1-e2",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:                        "black king moves without castling, loses both castling rights",
			startingFEN:                 "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			move:                        "e8-e7",
			expectedErr:                 expectedErr{expected: false},
			PieceMoved:                  newKing(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:                        "white king tries to castle king side, but cant because goes through check",
			startingFEN:                 "r3k2r/8/8/8/2b5/8/8/R3K2R w KQkq - 0 1",
			move:                        "e1-g1",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:                        "white king tries to castle queen side, but cant because goes through check",
			startingFEN:                 "r3k2r/8/8/8/6b1/8/8/R3K2R w KQkq - 0 1",
			move:                        "e1-c1",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(white),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:                        "black king tries to castle king side, but cant because goes through check",
			startingFEN:                 "r3k2r/8/8/8/1B6/8/8/R3K2R b KQkq - 0 1",
			move:                        "e8-g8",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:                        "black king tries to castle queen side, but cant because goes through check",
			startingFEN:                 "r3k2r/8/8/6B1/8/8/8/R3K2R b KQkq - 0 1",
			move:                        "e8-c8",
			expectedErr:                 expectedErr{expected: true, errType: ErrInvalidMove},
			PieceMoved:                  newKing(black),
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gameToUpdate, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}
			gameToCompareAgainst, err := New(tc.startingFEN)
			if err != nil {
				t.Fatalf("error starting game: %s", err.Error())
			}

			moveParts := strings.Split(tc.move, "-")
			startingCoords := gameToUpdate.Board.Coords[moveParts[0]]
			startingSquare := gameToUpdate.Board.Squares[startingCoords.Row][startingCoords.Col]
			endingCoords := gameToUpdate.Board.Coords[moveParts[1]]
			endingSquare := gameToUpdate.Board.Squares[endingCoords.Row][endingCoords.Col]

			assert.IsType(t, &king{}, startingSquare.PieceAt, "expected a king at starting Square, before moving")
			assert.Equal(t, tc.PieceMoved.GetPieceColor(), startingSquare.PieceAt.GetPieceColor())
			err = gameToUpdate.Update(tc.move)

			startingCoords = gameToUpdate.Board.Coords[moveParts[0]]
			startingSquare = gameToUpdate.Board.Squares[startingCoords.Row][startingCoords.Col]
			endingCoords = gameToUpdate.Board.Coords[moveParts[1]]
			endingSquare = gameToUpdate.Board.Squares[endingCoords.Row][endingCoords.Col]

			if tc.expectedErr.expected {
				assert.Error(t, err, "expected a non nil error")
				assert.ErrorIs(t, err, tc.expectedErr.errType, "expected a different error...")
				assert.Equal(t, gameToCompareAgainst, gameToUpdate, "expected both games to be the same")
			} else {
				assert.NoError(t, err, "expected a nil error")
				// knight is at ending Coords
				assert.True(t, endingSquare.IsOccupied, "expected ending Square to be occupied")
				assert.Equal(t, tc.PieceMoved, endingSquare.PieceAt, "expected ending Square to contain the king moved")
				// starting Square is empty
				assert.False(t, startingSquare.IsOccupied, "expected starting Square to be empty")
				assert.Equal(t, newEmpty(), startingSquare.PieceAt, "expected starting Square to be an empty Square")
				// turn changed
				assert.NotEqual(t, tc.PieceMoved.GetPieceColor(), gameToUpdate.ColorTurn, "turn didn't change")

				// king moves always clear enpassant Square
				assert.Equal(t, "", gameToUpdate.enPassantSquare, "enpassant Square didn't clear")
				// check castling rights
				assert.Equal(t, tc.expectedWhiteCastlingRights, gameToUpdate.whiteCastlingRights, "expected white castling right to be different")
				assert.Equal(t, tc.expectedBlackCastlingRights, gameToUpdate.blackCastlingRights, "expected black castling right to be different")

			}
		})
	}
}

func callMoves(t *testing.T, game *Game, moves ...string) error {
	t.Helper()

	for _, move := range moves {
		err := game.Update(move)
		if err != nil {
			return fmt.Errorf("failed in move: %s. error: %w", move, err)
		}
	}

	return nil
}

func TestCastlingMovesRook(t *testing.T) {
	type testCase struct {
		name                        string
		startingFEN                 string
		move                        string
		expectedOccupied            map[string]Piece
		expectedEmpty               []string
		expectedTurn                color
		expectedWhiteCastlingRights castlingRights
		expectedBlackCastlingRights castlingRights
	}

	testCases := []testCase{
		{
			name:        "white king side castle moves h1 rook to f1",
			startingFEN: "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			move:        "e1-g1",
			expectedOccupied: map[string]Piece{
				"g1": newKing(white),
				"f1": newRook(white),
				"a1": newRook(white),
			},
			expectedEmpty:               []string{"e1", "h1"},
			expectedTurn:                black,
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:        "white queen side castle moves a1 rook to d1",
			startingFEN: "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			move:        "e1-c1",
			expectedOccupied: map[string]Piece{
				"c1": newKing(white),
				"d1": newRook(white),
				"h1": newRook(white),
			},
			expectedEmpty:               []string{"e1", "a1", "b1"},
			expectedTurn:                black,
			expectedWhiteCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
			expectedBlackCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
		},
		{
			name:        "black king side castle moves h8 rook to f8",
			startingFEN: "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			move:        "e8-g8",
			expectedOccupied: map[string]Piece{
				"g8": newKing(black),
				"f8": newRook(black),
				"a8": newRook(black),
			},
			expectedEmpty:               []string{"e8", "h8"},
			expectedTurn:                white,
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
		{
			name:        "black queen side castle moves a8 rook to d8",
			startingFEN: "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			move:        "e8-c8",
			expectedOccupied: map[string]Piece{
				"c8": newKing(black),
				"d8": newRook(black),
				"h8": newRook(black),
			},
			expectedEmpty:               []string{"e8", "a8", "b8"},
			expectedTurn:                white,
			expectedWhiteCastlingRights: castlingRights{canKingSide: true, canQueenSide: true},
			expectedBlackCastlingRights: castlingRights{canKingSide: false, canQueenSide: false},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gameToUpdate, err := New(tc.startingFEN)
			require.NoError(t, err, "error starting game")

			err = gameToUpdate.Update(tc.move)
			require.NoError(t, err, "expected a nil error")

			// Board is read after Update, Squares are copied by value
			for SquareName, expectedPiece := range tc.expectedOccupied {
				SquareCoords, ok := gameToUpdate.Board.Coords[SquareName]
				require.True(t, ok, "Square %s doesn't exist", SquareName)
				Square := gameToUpdate.Board.Squares[SquareCoords.Row][SquareCoords.Col]
				assert.True(t, Square.IsOccupied, "expected %s to be occupied", SquareName)
				assert.Equal(t, expectedPiece, Square.PieceAt, "expected a different Piece at %s", SquareName)
			}

			for _, SquareName := range tc.expectedEmpty {
				SquareCoords, ok := gameToUpdate.Board.Coords[SquareName]
				require.True(t, ok, "Square %s doesn't exist", SquareName)
				Square := gameToUpdate.Board.Squares[SquareCoords.Row][SquareCoords.Col]
				assert.False(t, Square.IsOccupied, "expected %s to be empty", SquareName)
				assert.Equal(t, newEmpty(), Square.PieceAt, "expected an empty Square at %s", SquareName)
			}

			assert.Equal(t, tc.expectedTurn, gameToUpdate.ColorTurn, "turn didn't change")
			assert.Equal(t, "", gameToUpdate.enPassantSquare, "enpassant Square didn't clear")
			assert.Equal(t, tc.expectedWhiteCastlingRights, gameToUpdate.whiteCastlingRights, "expected white castling rights to be different")
			assert.Equal(t, tc.expectedBlackCastlingRights, gameToUpdate.blackCastlingRights, "expected black castling rights to be different")
		})
	}
}
