package validator

import (
	"slices"

	"github.com/luism2302/chess-server/internal/views"
)

type Validator struct {
	Errors map[string]string
}

func New() *Validator {
	return &Validator{
		Errors: make(map[string]string),
	}
}

func (v *Validator) IsValid() bool {
	return len(v.Errors) == 0
}

func (v *Validator) AddError(key, msg string) {
	v.Errors[key] = msg
}

func (v *Validator) Check(key, msg string, condition bool) {
	if !condition {
		v.AddError(key, msg)
	}
}

func IsInSet(values []string, value string) bool {
	return slices.Contains(values, value)
}

func (v *Validator) ValidateAvailableMovesForm(form views.AvailableMovesFormValues) {
	row := form.Row
	col := form.Col
	v.Check("row", "must be 0 or greater", row >= 0)
	v.Check("row", "must be 7 or less", row <= 7)
	v.Check("col", "must be 0 or greater", col >= 0)
	v.Check("col", "must be 7 or less", col <= 7)
}

func (v *Validator) ValidateMoveForm(form views.MoveFormValues) {
	fromRow := form.FromRow
	fromCol := form.FromCol
	toRow := form.ToRow
	toCol := form.ToCol
	piece := form.Piece

	v.Check("fromRow", "must be 0 or greater", fromRow >= 0)
	v.Check("fromRow", "must be 7 or less", fromRow <= 7)
	v.Check("fromCol", "must be 0 or greater", fromCol >= 0)
	v.Check("fromCol", "must be 7 or less", fromRow <= 7)

	v.Check("toRow", "must be 0 or greater", toRow >= 0)
	v.Check("toRow", "must be 7 or less", toRow <= 7)
	v.Check("toCol", "must be 0 or greater", toCol >= 0)
	v.Check("toCol", "must be 7 or less", toRow <= 7)

	v.Check("piece", "must be a valid piece or an empty one", IsInSet([]string{"", "q", "r", "k", "b"}, piece))
}
