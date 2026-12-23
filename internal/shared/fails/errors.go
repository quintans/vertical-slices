package fails

import "errors"

// Generic error categories. Business errors belong to the domain of each slice,
// which assigns them to a category with New.
var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrConflict      = errors.New("conflict")
	ErrInvalid       = errors.New("invalid")
)

// Error is a business error with a message that is safe to show to API clients.
type Error struct {
	category error
	message  string
}

// New creates a business error belonging to the given category.
func New(category error, message string) *Error {
	return &Error{category: category, message: message}
}

func (e *Error) Error() string {
	return e.message
}

// Unwrap allows matching the category with errors.Is.
func (e *Error) Unwrap() error {
	return e.category
}
