package products

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/quintans/vertical-slices/internal/features/products/domain"
	"github.com/quintans/vertical-slices/internal/infra"
	"github.com/quintans/vertical-slices/internal/shared/fails"
)

type Repo struct {
	db *infra.FakeDB[*domain.Product]
}

func NewRepository() *Repo {
	return &Repo{
		db: infra.NewFakeDB[*domain.Product](),
	}
}

func (r *Repo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	p, err := r.db.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, infra.ErrDoesNotExist) {
			err = fails.ErrNotFound
		}
		return nil, fmt.Errorf("[products repository] getting product by id '%s': %w", id, err)
	}

	return p, nil
}

func (r *Repo) ListAll(ctx context.Context) ([]*domain.Product, error) {
	data := r.db.ListAll(ctx)
	return data, nil
}

func (r *Repo) Create(ctx context.Context, p *domain.Product) error {
	err := r.db.Create(ctx, p.ID(), p)
	if err != nil {
		if errors.Is(err, infra.ErrUniquenessViolation) {
			err = fails.ErrAlreadyExists
		}
		return fmt.Errorf("[products repository] creating product: %w", err)
	}
	return nil
}

func (r *Repo) Delete(ctx context.Context, id uuid.UUID) error {
	r.db.Delete(ctx, id)
	return nil
}

func (r *Repo) Update(ctx context.Context, id uuid.UUID, handler func(context.Context, *domain.Product) error) error {
	err := r.db.Update(ctx, id, func(p *domain.Product) (*domain.Product, error) {
		return p, handler(ctx, p)
	})
	if err != nil {
		if errors.Is(err, infra.ErrDoesNotExist) {
			err = fails.ErrNotFound
		}
		return fmt.Errorf("[products repository] updating product by id '%s': %w", id, err)
	}

	return nil
}

func (r *Repo) GetProductQuantity(ctx context.Context, id uuid.UUID) (int, error) {
	p, err := r.db.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, infra.ErrDoesNotExist) {
			err = fails.ErrNotFound
		}
		return 0, fmt.Errorf("[products repository] getting product quantity by id '%s': %w", id, err)
	}

	return p.Quantity(), nil
}
