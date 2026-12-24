package infra

import (
	"context"
	"errors"
	"maps"
	"sync"

	"uuid"
)

var (
	ErrDoesNotExist        = errors.New("does not exist")
	ErrUniquenessViolation = errors.New("uniqueness violation")
)

// FakeDB is an in-memory table of records of type T.
//
// Like in a real database, what is read or written is a copy of the stored record.
// For this to hold, T must be a plain struct, without pointers, slices or maps.
type FakeDB[T any] struct {
	data  map[uuid.UUID]T
	mutex sync.RWMutex
}

func NewFakeDB[T any]() *FakeDB[T] {
	return &FakeDB[T]{
		data: make(map[uuid.UUID]T),
	}
}

func (r *FakeDB[T]) GetByID(ctx context.Context, id uuid.UUID) (T, error) {
	if !r.isLocked(ctx) {
		r.mutex.RLock()
		defer r.mutex.RUnlock()
	}

	if p, ok := r.data[id]; ok {
		return p, nil
	}

	var zero T
	return zero, ErrDoesNotExist
}

func (r *FakeDB[T]) ListAll(ctx context.Context) []T {
	if !r.isLocked(ctx) {
		r.mutex.RLock()
		defer r.mutex.RUnlock()
	}

	list := make([]T, 0, len(r.data))
	for _, v := range r.data {
		list = append(list, v)
	}
	return list
}

func (r *FakeDB[T]) Create(ctx context.Context, id uuid.UUID, p T) error {
	if !r.isLocked(ctx) {
		r.mutex.Lock()
		defer r.mutex.Unlock()
	}

	if _, ok := r.data[id]; ok {
		return ErrUniquenessViolation
	}

	r.data[id] = p
	return nil
}

func (r *FakeDB[T]) Delete(ctx context.Context, id uuid.UUID) {
	if !r.isLocked(ctx) {
		r.mutex.Lock()
		defer r.mutex.Unlock()
	}

	delete(r.data, id)
}

func (r *FakeDB[T]) Update(ctx context.Context, id uuid.UUID, fn func(p T) (T, error)) error {
	if !r.isLocked(ctx) {
		r.mutex.Lock()
		defer r.mutex.Unlock()
	}

	p, ok := r.data[id]
	if !ok {
		return ErrDoesNotExist
	}

	var err error
	p, err = fn(p)
	if err != nil {
		return err
	}

	r.data[id] = p
	return nil
}

func (r *FakeDB[T]) Tx(ctx context.Context, fn func(ctx context.Context) error) error {
	if r.isLocked(ctx) {
		// already in a transaction
		return fn(ctx)
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()
	ctx = r.withLock(ctx)

	// copy data to simulate transaction
	originalData := make(map[uuid.UUID]T, len(r.data))
	maps.Copy(originalData, r.data)

	err := fn(ctx)
	if err != nil {
		// rollback
		r.data = originalData
		return err
	}

	return nil
}

// lockKey identifies the DB whose lock is held by the running transaction.
// It is specific to a DB because a transaction only locks its own DB.
type lockKey struct {
	db any
}

func (r *FakeDB[T]) withLock(ctx context.Context) context.Context {
	return context.WithValue(ctx, lockKey{db: r}, struct{}{})
}

func (r *FakeDB[T]) isLocked(ctx context.Context) bool {
	_, ok := ctx.Value(lockKey{db: r}).(struct{})
	return ok
}
