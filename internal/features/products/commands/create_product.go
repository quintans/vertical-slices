package commands

import (
	"context"
	"fmt"
	"net/http"

	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/quintans/vertical-slices/internal/features/products/domain"
	"github.com/quintans/vertical-slices/internal/shared"
)

type CreateProductHandler func(ctx context.Context, cmd *CreateProductCommand) (uuid.UUID, error)

// CreateProductCommand is a command for creating a product.
type CreateProductCommand struct {
	SKU      string  `json:"sku" maxLength:"15" example:"P001" doc:"Product SKU"`
	Name     string  `json:"name" maxLength:"30" example:"Product 1" doc:"Product name"`
	Price    float64 `json:"price" example:"10.99" doc:"Product price"`
	Quantity int     `json:"quantity,omitempty" minimum:"0" example:"10" doc:"Initial stock quantity"`
}

type CreateProductRequest struct {
	Body CreateProductCommand
}

type CreateProductResponse struct {
	Body struct {
		ID uuid.UUID `json:"id" example:"00000000-0000-0000-0000-000000000000" doc:"Product ID"`
	}
}

func RegisterCreateProductController(api huma.API, handler CreateProductHandler) {
	huma.Register(
		api,
		huma.Operation{
			OperationID: "createProduct",
			Method:      http.MethodPost,
			Path:        "/products",
			Summary:     "Create Product",
			Description: "Create a new product",
			Tags:        []string{"products"},
		},
		func(ctx context.Context, input *CreateProductRequest) (*CreateProductResponse, error) {
			id, err := handler(ctx, &input.Body)
			if err != nil {
				return nil, shared.APIError(fmt.Errorf("creating product controller: %w", err))
			}

			r := &CreateProductResponse{}
			r.Body.ID = id
			return r, nil
		},
	)
}

type Creater interface {
	Create(ctx context.Context, product *domain.Product) error
}

func NewCreateProductHandler(repo Creater) CreateProductHandler {
	return func(ctx context.Context, cmd *CreateProductCommand) (uuid.UUID, error) {
		p := domain.NewProduct(cmd.SKU, cmd.Name, cmd.Price, cmd.Quantity)

		err := repo.Create(ctx, p)
		if err != nil {
			return uuid.Nil(), fmt.Errorf("creating product handler: %w", err)
		}

		return p.ID(), nil
	}
}
