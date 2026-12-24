package queries

import (
	"context"
	"fmt"
	"net/http"

	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/quintans/vertical-slices/internal/features/orders/domain"
	"github.com/quintans/vertical-slices/internal/shared"
)

type GetOrderHandler func(ctx context.Context, id uuid.UUID) (*OrderDTO, error)

type GetOrderRequest struct {
	ID uuid.UUID `path:"id" doc:"Order ID"`
}

type OrderDTO struct {
	ID        uuid.UUID `json:"id" path:"id" example:"00000000-0000-0000-0000-000000000000" doc:"Order ID"`
	ProductID uuid.UUID `json:"productId" path:"productId" example:"00000000-0000-0000-0000-000000000000" doc:"Product ID"`
	Quantity  int       `json:"quantity" path:"quantity" example:"1" doc:"Quantity"`
}

type GetOrderResponse struct {
	Body struct {
		Order OrderDTO `json:"order" doc:"Order"`
	}
}

func RegisterGetOrderController(api huma.API, handler GetOrderHandler) {
	huma.Register(
		api,
		huma.Operation{
			OperationID: "getOrder",
			Method:      http.MethodGet,
			Path:        "/orders/{id}",
			Summary:     "Get an Order",
			Tags:        []string{"orders"},
		},
		func(ctx context.Context, input *GetOrderRequest) (*GetOrderResponse, error) {
			order, err := handler(ctx, input.ID)
			if err != nil {
				return nil, shared.APIError(fmt.Errorf("getting order controller: %w", err))
			}

			r := &GetOrderResponse{}
			r.Body.Order = *order
			return r, nil
		},
	)
}

type Getter interface {
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error)
}

func NewGetOrderHandler(repo Getter) GetOrderHandler {
	return func(ctx context.Context, id uuid.UUID) (*OrderDTO, error) {
		order, err := repo.GetByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("getting order handler: %w", err)
		}

		return &OrderDTO{
			ID:        order.ID(),
			ProductID: order.ProductID(),
			Quantity:  order.Quantity().Int(),
		}, nil
	}
}
