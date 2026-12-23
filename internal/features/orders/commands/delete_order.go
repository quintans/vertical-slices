package commands

import (
	"context"
	"fmt"
	"net/http"

	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/quintans/vertical-slices/internal/shared"
)

type DeleteOrderHandler func(ctx context.Context, id uuid.UUID) error

type DeleteOrderCommand struct {
	ID uuid.UUID `path:"id" doc:"Order ID"`
}

func RegisterDeleteOrderController(api huma.API, handler DeleteOrderHandler) {
	huma.Register(
		api,
		huma.Operation{
			OperationID: "deleteOrder",
			Method:      http.MethodDelete,
			Path:        "/orders/{id}",
			Summary:     "Delete Order",
			Description: "Delete an order by ID",
			Tags:        []string{"orders"},
		},
		func(ctx context.Context, cmd *DeleteOrderCommand) (*struct{}, error) {
			err := handler(ctx, cmd.ID)
			if err != nil {
				return nil, shared.APIError(fmt.Errorf("deleting order controller: %w", err))
			}

			return nil, nil
		},
	)
}

type Deleter interface {
	Delete(ctx context.Context, id uuid.UUID) error
}

func NewDeleteOrderHandler(repo Deleter) DeleteOrderHandler {
	return func(ctx context.Context, id uuid.UUID) error {
		err := repo.Delete(ctx, id)
		if err != nil {
			return fmt.Errorf("deleting order handler: %w", err)
		}

		return nil
	}
}
