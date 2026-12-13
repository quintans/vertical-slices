package config

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/quintans/vertical-slices/internal/lib/eventbus"

	"github.com/quintans/vertical-slices/internal/features/orders"
	ordCmd "github.com/quintans/vertical-slices/internal/features/orders/commands"
	ordQry "github.com/quintans/vertical-slices/internal/features/orders/queries"
	"github.com/quintans/vertical-slices/internal/features/products"
	prdCmd "github.com/quintans/vertical-slices/internal/features/products/commands"
	"github.com/quintans/vertical-slices/internal/features/products/eventhandlers"
	prdQry "github.com/quintans/vertical-slices/internal/features/products/queries"
)

type Config struct {
	Infra
	Repositories
}

type Infra struct {
	EventBus *eventbus.Bus
}

type Repositories struct {
	ProductsRepo *products.Repo
	OrdersRepo   *orders.Repo
}

func WireInfra(c *Config) {
	eb := eventbus.New()
	c.Infra = Infra{
		EventBus: eb,
	}
}

func WireRepositories(c *Config) {
	c.Repositories = Repositories{
		ProductsRepo: products.NewRepository(),
		OrdersRepo:   orders.NewRepository(c.EventBus),
	}
}

func WireProductEventHandlers(c *Config) {
	c.EventBus.Listen(eventhandlers.NewOrderCreatedHandler(c.ProductsRepo))

	// register a fake MQ sender
	type Message struct {
		Subject string // NATS subject
		Content string
	}

	c.EventBus.ListenAll(func(ctx context.Context, e eventbus.Event) error {
		content, err := json.Marshal(e)
		if err != nil {
			return err
		}
		msg := Message{
			Subject: strings.Replace(e.Kind(), ".", "."+e.AggregateID().String()+".", 1),
			Content: string(content),
		}

		fmt.Printf("fake send to a MQ: %v\n", msg)
		return nil
	})
}

func WireProductAPI(c *Config, api huma.API) {
	prdCmd.RegisterCreateProductController(api, prdCmd.NewCreateProductHandler(c.ProductsRepo))
	prdCmd.RegisterDeleteProductController(api, prdCmd.NewDeleteProductHandler(c.ProductsRepo))
	prdQry.RegisterGetProductController(api, prdQry.NewGetProductHandler(c.ProductsRepo))
	prdQry.RegisterListProductsController(api, prdQry.NewListProductsHandler(c.ProductsRepo))
}

func WireOrderAPI(c *Config, api huma.API) {
	ordCmd.RegisterCreateOrderController(api, ordCmd.NewCreateOrderHandler(c.OrdersRepo, c.ProductsRepo))
	ordCmd.RegisterDeleteOrderController(api, ordCmd.NewDeleteOrderHandler(c.OrdersRepo))
	ordQry.RegisterGetOrderController(api, ordQry.NewGetOrderHandler(c.OrdersRepo))
	ordQry.RegisterListOrdersController(api, ordQry.NewListOrdersHandler(c.OrdersRepo))
}
