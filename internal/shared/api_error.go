package shared

import (
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/quintans/vertical-slices/internal/shared/fails"
)

var statusByCategory = []struct {
	category error
	status   int
}{
	{fails.ErrNotFound, http.StatusNotFound},
	{fails.ErrAlreadyExists, http.StatusConflict},
	{fails.ErrConflict, http.StatusConflict},
	{fails.ErrInvalid, http.StatusUnprocessableEntity},
}

// APIError maps errors of a known category to their HTTP status.
// Any other error is returned untouched, which the API reports as an internal server error.
func APIError(err error) error {
	for _, c := range statusByCategory {
		if !errors.Is(err, c.category) {
			continue
		}

		// only expose the public message, not the internal wrapping
		message := c.category.Error()
		var failure *fails.Error
		if errors.As(err, &failure) {
			message = failure.Error()
		}
		return huma.NewError(c.status, message)
	}

	return err
}
