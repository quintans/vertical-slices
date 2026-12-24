package products_test

import (
	"context"
	"errors"
	"testing"

	"github.com/quintans/vertical-slices/internal/features/products"
	"github.com/quintans/vertical-slices/internal/features/products/domain"
	"github.com/quintans/vertical-slices/internal/shared/values"
)

func TestOnlySuccessfulUpdatesChangeStoredProduct(t *testing.T) {
	ctx := context.Background()
	repo := products.NewRepository()
	one, err := values.NewPositive(1)
	if err != nil {
		t.Fatal(err)
	}
	p := domain.NewProduct("P001", "Product 1", 10.99, 5)
	if err := repo.Create(ctx, p); err != nil {
		t.Fatal(err)
	}

	check := func(step string, want int) {
		t.Helper()
		got, err := repo.GetByID(ctx, p.ID())
		if err != nil {
			t.Fatal(err)
		}
		if got.Quantity() != want {
			t.Fatalf("%s: got quantity %d, want %d", step, got.Quantity(), want)
		}
		if got.SKU() != "P001" || got.Name() != "Product 1" || got.Price() != 10.99 {
			t.Fatalf("%s: product fields were not preserved: %+v", step, got)
		}
	}

	p.IncreaseStock(one)
	check("changing the created instance", 5)

	read, err := repo.GetByID(ctx, p.ID())
	if err != nil {
		t.Fatal(err)
	}
	read.IncreaseStock(one)
	check("changing a read instance", 5)

	boom := errors.New("boom")
	err = repo.Update(ctx, p.ID(), func(_ context.Context, p *domain.Product) error {
		p.IncreaseStock(one)
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("got %v, want %v", err, boom)
	}
	check("failed update", 5)

	err = repo.Update(ctx, p.ID(), func(_ context.Context, p *domain.Product) error {
		p.IncreaseStock(one)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	check("successful update", 6)
}
