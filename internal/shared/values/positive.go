// Package values holds the value objects shared by all slices.
package values

import "github.com/quintans/vertical-slices/internal/shared/fails"

var ErrNotPositive = fails.New(fails.ErrInvalid, "value must be greater than zero")

// Positive is an integer that is always greater than zero.
// It must be created with NewPositive.
type Positive struct {
	value int
}

func NewPositive(value int) (Positive, error) {
	if value <= 0 {
		return Positive{}, ErrNotPositive
	}
	return Positive{value: value}, nil
}

func (p Positive) Int() int {
	return p.value
}
