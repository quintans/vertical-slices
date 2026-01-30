package infra

import (
	"context"
	"errors"
	"maps"
	"sync"

	"github.com/google/uuid"
)

var (
	ErrDoesNotExist        = errors.New("does not exist")
	ErrUniquenessViolation = errors.New("uniqueness violation")
)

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
	if IsLocked(ctx) {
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
	if IsLocked(ctx) {
		r.mutex.RLock()
		defer r.mutex.RUnlock()
	}

	var list []T
	for _, v := range r.data {
		list = append(list, v)
	}
	return list
}

func (r *FakeDB[T]) Create(ctx context.Context, id uuid.UUID, p T) error {
	if IsLocked(ctx) {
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
	if IsLocked(ctx) {
		r.mutex.Lock()
		defer r.mutex.Unlock()
	}

	delete(r.data, id)
}

func (r *FakeDB[T]) Update(ctx context.Context, id uuid.UUID, fn func(p T) (T, error)) error {
	if IsLocked(ctx) {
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
	if IsLocked(ctx) {
		// already in a transaction
		return fn(ctx)
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()
	ctx = WithLock(ctx)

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

type lockKey struct{}

func WithLock(ctx context.Context) context.Context {
	return context.WithValue(ctx, lockKey{}, struct{}{})
}

func IsLocked(ctx context.Context) bool {
	_, ok := ctx.Value(lockKey{}).(struct{})
	return ok
}
