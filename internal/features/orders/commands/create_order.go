package commands

import (
	"context"
	"fmt"
	"net/http"

	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/quintans/vertical-slices/internal/features/orders/domain"
	"github.com/quintans/vertical-slices/internal/shared"
	"github.com/quintans/vertical-slices/internal/shared/values"
)

type CreateOrderHandler func(ctx context.Context, cmd *CreateOrderCommand) (uuid.UUID, error)

type CreateOrderCommand struct {
	ProductID uuid.UUID `json:"productId" example:"00000000-0000-0000-0000-000000000000" doc:"Product ID"`
	Quantity  int       `json:"quantity" minimum:"1" example:"1" doc:"Quantity"`
}

type CreateOrderRequest struct {
	Body CreateOrderCommand
}

type CreateOrderResponse struct {
	Body struct {
		ID uuid.UUID `json:"id" example:"00000000-0000-0000-0000-000000000000" doc:"Order ID"`
	}
}

func RegisterCreateOrderController(api huma.API, handler CreateOrderHandler) {
	huma.Register(
		api,
		huma.Operation{
			OperationID: "createOrder",
			Method:      http.MethodPost,
			Path:        "/orders",
			Summary:     "Create Order",
			Description: "Create a new Order for a given product ID and quantity",
			Tags:        []string{"orders"},
		},
		func(ctx context.Context, input *CreateOrderRequest) (*CreateOrderResponse, error) {
			id, err := handler(ctx, &input.Body)
			if err != nil {
				return nil, shared.APIError(fmt.Errorf("creating order controller: %w", err))
			}

			r := &CreateOrderResponse{}
			r.Body.ID = id
			return r, nil
		},
	)
}

type Creater interface {
	Create(ctx context.Context, order *domain.Order) error
}

type ProductRepo interface {
	GetProductQuantity(ctx context.Context, id uuid.UUID) (int, error)
}

// createOrderPolicy implements domain.CreateOrderPolicy
// to enforce business rules during order creation.
// We could have passed directly the ProductRepo to the domain layer,
// but this demonstrates that this is the place to implement policies.
type createOrderPolicy struct {
	productRepo ProductRepo
}

func (p createOrderPolicy) GetProductQuantity(ctx context.Context, id uuid.UUID) (int, error) {
	return p.productRepo.GetProductQuantity(ctx, id)
}

func NewCreateOrderHandler(repo Creater, productRepo ProductRepo) CreateOrderHandler {
	policy := createOrderPolicy{productRepo: productRepo}

	return func(ctx context.Context, cmd *CreateOrderCommand) (uuid.UUID, error) {
		quantity, err := values.NewPositive(cmd.Quantity)
		if err != nil {
			return uuid.Nil(), fmt.Errorf("creating order handler: %w", err)
		}

		order, err := domain.NewOrder(ctx, cmd.ProductID, quantity, policy)
		if err != nil {
			return uuid.Nil(), fmt.Errorf("creating order handler: %w", err)
		}

		err = repo.Create(ctx, order)
		if err != nil {
			return uuid.Nil(), fmt.Errorf("saving order handler: %w", err)
		}

		return order.ID(), nil
	}
}
