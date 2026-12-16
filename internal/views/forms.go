package views

type AvailableMovesFormValues struct {
	Row int
	Col int
}

type MoveFormValues struct {
	FromRow int
	FromCol int
	ToRow   int
	ToCol   int
	Piece   string
}
