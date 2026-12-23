package domain

import (
	"context"
	"fmt"

	"uuid"

	"github.com/quintans/vertical-slices/internal/lib/eventbus"
	"github.com/quintans/vertical-slices/internal/shared/events"
	"github.com/quintans/vertical-slices/internal/shared/fails"
)

var (
	ErrInsufficientStock = fails.New(fails.ErrConflict, "insufficient stock")
	ErrInvalidQuantity   = fails.New(fails.ErrInvalid, "quantity must be greater than zero")
)

type Order struct {
	id        uuid.UUID
	productId uuid.UUID
	quantity  int

	events []eventbus.Event
}

type CreateOrderPolicy interface {
	GetProductQuantity(ctx context.Context, id uuid.UUID) (int, error)
}

func NewOrder(ctx context.Context, productId uuid.UUID, quantity int, policy CreateOrderPolicy) (*Order, error) {
	if quantity <= 0 {
		return nil, fmt.Errorf("creating order: %w", ErrInvalidQuantity)
	}

	qty, err := policy.GetProductQuantity(ctx, productId)
	if err != nil {
		return nil, fmt.Errorf("getting stock quantity: %w", err)
	}

	if qty < quantity {
		return nil, fmt.Errorf("creating order: %w", ErrInsufficientStock)
	}

	id := uuid.New()
	return &Order{
		id:        id,
		productId: productId,
		quantity:  quantity,

		events: []eventbus.Event{
			events.OrderCreated{
				OrderID:   id,
				ProductID: productId,
				Quantity:  quantity,
			},
		},
	}, nil
}

func (p *Order) ID() uuid.UUID {
	return p.id
}

func (p *Order) ProductID() uuid.UUID {
	return p.productId
}

func (p *Order) Quantity() int {
	return p.quantity
}

func (p *Order) Events() []eventbus.Event {
	return p.events
}

func HydrateOrder(id, product uuid.UUID, quantity int) *Order {
	return &Order{
		id:        id,
		productId: product,
		quantity:  quantity,
	}
}
