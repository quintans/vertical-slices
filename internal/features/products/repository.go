package products

import (
	"context"
	"errors"
	"fmt"

	"uuid"

	"github.com/quintans/vertical-slices/internal/features/products/domain"
	"github.com/quintans/vertical-slices/internal/infra"
	"github.com/quintans/vertical-slices/internal/shared/fails"
)

// productRecord is how a product is stored in the DB, the equivalent to a table row.
type productRecord struct {
	id       uuid.UUID
	sku      string
	name     string
	price    float64
	quantity int
}

func newProductRecord(p *domain.Product) productRecord {
	return productRecord{
		id:       p.ID(),
		sku:      p.SKU(),
		name:     p.Name(),
		price:    p.Price(),
		quantity: p.Quantity(),
	}
}

func (r productRecord) toDomain() *domain.Product {
	return domain.HydrateProduct(r.id, r.sku, r.name, r.price, r.quantity)
}

type Repo struct {
	db *infra.FakeDB[productRecord]
}

func NewRepository() *Repo {
	return &Repo{
		db: infra.NewFakeDB[productRecord](),
	}
}

func (r *Repo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	rec, err := r.db.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, infra.ErrDoesNotExist) {
			err = fails.ErrNotFound
		}
		return nil, fmt.Errorf("[products repository] getting product by id '%s': %w", id, err)
	}

	return rec.toDomain(), nil
}

func (r *Repo) ListAll(ctx context.Context) ([]*domain.Product, error) {
	records := r.db.ListAll(ctx)
	list := make([]*domain.Product, 0, len(records))
	for _, rec := range records {
		list = append(list, rec.toDomain())
	}
	return list, nil
}

func (r *Repo) Create(ctx context.Context, p *domain.Product) error {
	err := r.db.Create(ctx, p.ID(), newProductRecord(p))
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
	err := r.db.Update(ctx, id, func(rec productRecord) (productRecord, error) {
		p := rec.toDomain()
		if err := handler(ctx, p); err != nil {
			return productRecord{}, err
		}
		return newProductRecord(p), nil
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
	rec, err := r.db.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, infra.ErrDoesNotExist) {
			err = fails.ErrNotFound
		}
		return 0, fmt.Errorf("[products repository] getting product quantity by id '%s': %w", id, err)
	}

	return rec.quantity, nil
}
