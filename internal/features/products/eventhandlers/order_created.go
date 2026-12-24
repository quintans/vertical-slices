package eventhandlers

import (
	"context"
	"fmt"

	"uuid"

	"github.com/quintans/vertical-slices/internal/features/products/domain"
	"github.com/quintans/vertical-slices/internal/lib/eventbus"
	"github.com/quintans/vertical-slices/internal/shared/events"
	"github.com/quintans/vertical-slices/internal/shared/values"
)

type Updater interface {
	Update(ctx context.Context, id uuid.UUID, handler func(context.Context, *domain.Product) error) error
}

func NewOrderCreatedHandler(repo Updater) eventbus.Listener[events.OrderCreated] {
	return func(ctx context.Context, m events.OrderCreated) error {
		quantity, err := values.NewPositive(m.Quantity)
		if err != nil {
			return fmt.Errorf("order created handler: %w", err)
		}

		err = repo.Update(ctx, m.ProductID, func(ctx context.Context, p *domain.Product) error {
			return p.DecreaseStock(quantity)
		})
		if err != nil {
			return fmt.Errorf("order created handler: %w", err)
		}
		return nil
	}
}
