package shared_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/quintans/vertical-slices/internal/shared"
	"github.com/quintans/vertical-slices/internal/shared/fails"
)

func TestAPIError(t *testing.T) {
	tests := []struct {
		err     error
		status  int
		message string
	}{
		{fails.ErrNotFound, 404, "not found"},
		{fails.ErrAlreadyExists, 409, "already exists"},
		{fails.New(fails.ErrConflict, "insufficient stock"), 409, "insufficient stock"},
		{fails.New(fails.ErrInvalid, "bad quantity"), 422, "bad quantity"},
	}
	for _, tt := range tests {
		got := shared.APIError(fmt.Errorf("internal detail: %w", tt.err))
		var se huma.StatusError
		if !errors.As(got, &se) || se.GetStatus() != tt.status || se.Error() != tt.message {
			t.Errorf("%v: got %v, want %d %q", tt.err, got, tt.status, tt.message)
		}
	}

	unknown := errors.New("boom")
	if got := shared.APIError(unknown); got != unknown {
		t.Errorf("unknown error was changed: %v", got)
	}
}
