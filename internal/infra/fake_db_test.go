package infra

import (
	"context"
	"errors"
	"testing"

	"uuid"
)

func TestTxRollsBackOnError(t *testing.T) {
	db := NewFakeDB[int]()
	id := uuid.New()
	boom := errors.New("boom")
	err := db.Tx(context.Background(), func(ctx context.Context) error {
		if err := db.Create(ctx, id, 1); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("got %v, want %v", err, boom)
	}
	if _, err := db.GetByID(context.Background(), id); !errors.Is(err, ErrDoesNotExist) {
		t.Fatalf("got %v, want %v", err, ErrDoesNotExist)
	}
}

// A transaction only holds the lock of its own DB.
func TestTxDoesNotMarkOtherDBsAsLocked(t *testing.T) {
	a, b := NewFakeDB[int](), NewFakeDB[int]()
	_ = a.Tx(context.Background(), func(ctx context.Context) error {
		return b.Tx(ctx, func(context.Context) error {
			if b.mutex.TryLock() {
				b.mutex.Unlock()
				t.Error("nested transaction on another DB did not take its lock")
			}
			return nil
		})
	})
}
