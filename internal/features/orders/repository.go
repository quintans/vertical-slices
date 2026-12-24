package orders

import (
	"context"
	"errors"
	"fmt"

	"uuid"

	"github.com/quintans/vertical-slices/internal/features/orders/domain"
	"github.com/quintans/vertical-slices/internal/infra"
	"github.com/quintans/vertical-slices/internal/shared"
	"github.com/quintans/vertical-slices/internal/shared/fails"
	"github.com/quintans/vertical-slices/internal/shared/values"
)

// orderRecord is how an order is stored in the DB, the equivalent to a table row.
type orderRecord struct {
	id        uuid.UUID
	productID uuid.UUID
	quantity  int
}

func newOrderRecord(o *domain.Order) orderRecord {
	return orderRecord{
		id:        o.ID(),
		productID: o.ProductID(),
		quantity:  o.Quantity().Int(),
	}
}

func (r orderRecord) toDomain() (*domain.Order, error) {
	quantity, err := values.NewPositive(r.quantity)
	if err != nil {
		// not wrapped with %w, because corrupted data is an internal error and not an invalid request
		return nil, fmt.Errorf("[orders repository] invalid stored order with id '%s': %v", r.id, err)
	}
	return domain.HydrateOrder(r.id, r.productID, quantity), nil
}

type Repo struct {
	db       *infra.FakeDB[orderRecord]
	eventBus shared.Publisher
}

func NewRepository(eb shared.Publisher) *Repo {
	return &Repo{
		db:       infra.NewFakeDB[orderRecord](),
		eventBus: eb,
	}
}

func (r *Repo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	rec, err := r.db.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, infra.ErrDoesNotExist) {
			err = fails.ErrNotFound
		}
		return nil, fmt.Errorf("[orders repository] getting order by id '%s': %w", id, err)
	}

	return rec.toDomain()
}

func (r *Repo) ListAll(ctx context.Context) ([]*domain.Order, error) {
	records := r.db.ListAll(ctx)
	list := make([]*domain.Order, 0, len(records))
	for _, rec := range records {
		o, err := rec.toDomain()
		if err != nil {
			return nil, err
		}
		list = append(list, o)
	}
	return list, nil
}

func (r *Repo) Create(ctx context.Context, o *domain.Order) error {
	return r.db.Tx(ctx, func(ctx context.Context) error {
		err := r.db.Create(ctx, o.ID(), newOrderRecord(o))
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
		if err != nil {
			return fmt.Errorf("[orders repository] publishing events for order with id '%s': %w", o.ID(), err)
		}

		return nil
	})
}

func (r *Repo) Delete(ctx context.Context, id uuid.UUID) error {
	r.db.Delete(ctx, id)
	return nil
}

func (r *Repo) Update(ctx context.Context, id uuid.UUID, handler func(context.Context, *domain.Order) error) error {
	err := r.db.Update(ctx, id, func(rec orderRecord) (orderRecord, error) {
		o, err := rec.toDomain()
		if err != nil {
			return orderRecord{}, err
		}
		if err := handler(ctx, o); err != nil {
			return orderRecord{}, err
		}
		return newOrderRecord(o), nil
	})
	if err != nil {
		if errors.Is(err, infra.ErrDoesNotExist) {
			err = fails.ErrNotFound
		}
		return fmt.Errorf("[orders repository] updating order with id '%s': %w", id, err)
	}

	return nil
}
