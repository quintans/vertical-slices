package orders

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/quintans/vertical-slices/internal/features/orders/domain"
	"github.com/quintans/vertical-slices/internal/infra"
	"github.com/quintans/vertical-slices/internal/shared"
	"github.com/quintans/vertical-slices/internal/shared/fails"
)

type Repo struct {
	db       *infra.FakeDB[*domain.Order]
	eventBus shared.Publisher
}

func NewRepository(eb shared.Publisher) *Repo {
	return &Repo{
		db:       infra.NewFakeDB[*domain.Order](),
		eventBus: eb,
	}
}

func (r *Repo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	o, err := r.db.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, infra.ErrDoesNotExist) {
			err = fails.ErrNotFound
		}
		return nil, fmt.Errorf("[orders repository] getting order by id '%s': %w", id, err)
	}

	return o, nil
}

func (r *Repo) ListAll(ctx context.Context) ([]*domain.Order, error) {
	data := r.db.ListAll(ctx)
	return data, nil
}

func (r *Repo) Create(ctx context.Context, o *domain.Order) error {
	return r.db.Tx(ctx, func(ctx context.Context) error {
		err := r.db.Create(ctx, o.ID(), o)
		if err != nil {
			if errors.Is(err, infra.ErrUniquenessViolation) {
				err = fails.ErrAlreadyExists
			}
			return fmt.Errorf("[orders repository] creating order with id '%s': %w", o.ID(), err)
		}

		// publish event
		// This event can be consumed by an in process subscriber or by a message broker.
		// In either case, in a real application, a transaction is needed to guarantee that the event is published only if the save is successful.
		// In the case of a message broker, to guarantee consistency between the save and the publish, we would use the outbox pattern.
		// Note: The context would be the carrier of the transaction.
		err = r.eventBus.Publish(ctx, o.Events()...)
		return fmt.Errorf("[orders repository] publishing events for order with id '%s': %w", o.ID(), err)
	})
}

func (r *Repo) Delete(ctx context.Context, id uuid.UUID) error {
	r.db.Delete(ctx, id)
	return nil
}

func (r *Repo) Update(ctx context.Context, id uuid.UUID, handler func(context.Context, *domain.Order) error) error {
	err := r.db.Update(ctx, id, func(p *domain.Order) (*domain.Order, error) {
		return p, handler(ctx, p)
	})
	if err != nil {
		if errors.Is(err, infra.ErrDoesNotExist) {
			err = fails.ErrNotFound
		}
		return fmt.Errorf("[orders repository] updating order with id '%s': %w", id, err)
	}

	return nil
}
