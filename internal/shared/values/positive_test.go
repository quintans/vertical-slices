package values_test

import (
	"errors"
	"testing"

	"github.com/quintans/vertical-slices/internal/shared/fails"
	"github.com/quintans/vertical-slices/internal/shared/values"
)

func TestNewPositive(t *testing.T) {
	for _, v := range []int{0, -1} {
		if _, err := values.NewPositive(v); !errors.Is(err, values.ErrNotPositive) || !errors.Is(err, fails.ErrInvalid) {
			t.Errorf("NewPositive(%d): got error %v", v, err)
		}
	}
	if q, err := values.NewPositive(3); err != nil || q.Int() != 3 {
		t.Errorf("NewPositive(3): got %v, %v", q.Int(), err)
	}
}
