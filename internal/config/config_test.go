package config_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/quintans/vertical-slices/internal/config"
)

const unknownID = "11111111-1111-4111-8111-111111111111"

func newApp() (http.Handler, *config.Config) {
	router := chi.NewMux()
	api := humachi.New(router, huma.DefaultConfig("test", "1.0.0"))
	c := &config.Config{}
	config.WireInfra(c)
	config.WireRepositories(c)
	config.WireProductEventHandlers(c)
	config.WireProductAPI(c, api)
	config.WireOrderAPI(c, api)
	return router, c
}

func call(h http.Handler, method, path, body string) (int, string) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

func expect(t *testing.T, h http.Handler, method, path, body string, status int) string {
	t.Helper()
	code, res := call(h, method, path, body)
	if code != status {
		t.Fatalf("%s %s %s: got status %d, want %d: %s", method, path, body, code, status, res)
	}
	return res
}

func createProduct(t *testing.T, h http.Handler, quantity int) string {
	t.Helper()
	res := expect(t, h, http.MethodPost, "/products",
		fmt.Sprintf(`{"sku":"P001","name":"Product 1","price":10.99,"quantity":%d}`, quantity), http.StatusOK)
	var out struct{ ID string }
	if err := json.Unmarshal([]byte(res), &out); err != nil {
		t.Fatal(err)
	}
	return out.ID
}

func orderBody(productID string, quantity int) string {
	return fmt.Sprintf(`{"productId":%q,"quantity":%d}`, productID, quantity)
}

func countOrders(t *testing.T, h http.Handler) int {
	t.Helper()
	var out struct{ Orders []any }
	if err := json.Unmarshal([]byte(expect(t, h, http.MethodGet, "/orders", "", http.StatusOK)), &out); err != nil {
		t.Fatal(err)
	}
	return len(out.Orders)
}

func TestCreateProductStoresBody(t *testing.T) {
	h, _ := newApp()
	id := createProduct(t, h, 1)
	res := expect(t, h, http.MethodGet, "/products/"+id, "", http.StatusOK)
	if !strings.Contains(res, `"sku":"P001"`) || !strings.Contains(res, `"price":10.99`) {
		t.Fatalf("product was not stored as sent: %s", res)
	}
}

func TestCreateProductQuantityIsOptional(t *testing.T) {
	h, _ := newApp()
	expect(t, h, http.MethodPost, "/products", `{"sku":"P001","name":"Product 1","price":1}`, http.StatusOK)
}

func TestCreateOrderDecrementsStock(t *testing.T) {
	h, _ := newApp()
	id := createProduct(t, h, 5)
	expect(t, h, http.MethodPost, "/orders", orderBody(id, 3), http.StatusOK)
	res := expect(t, h, http.MethodPost, "/orders", orderBody(id, 3), http.StatusConflict)
	if !strings.Contains(res, `"detail":"insufficient stock"`) {
		t.Errorf("conflict does not explain the reason: %s", res)
	}
	expect(t, h, http.MethodPost, "/orders", orderBody(id, 2), http.StatusOK)
	if n := countOrders(t, h); n != 2 {
		t.Fatalf("got %d orders, want 2", n)
	}
}

func TestCreateOrderRejectsNonPositiveQuantity(t *testing.T) {
	h, _ := newApp()
	id := createProduct(t, h, 5)
	for _, q := range []int{0, -3} {
		expect(t, h, http.MethodPost, "/orders", orderBody(id, q), http.StatusUnprocessableEntity)
	}
}

func TestUnknownIDsReturnNotFound(t *testing.T) {
	h, _ := newApp()
	expect(t, h, http.MethodGet, "/products/"+unknownID, "", http.StatusNotFound)
	expect(t, h, http.MethodGet, "/orders/"+unknownID, "", http.StatusNotFound)
	expect(t, h, http.MethodPost, "/orders", orderBody(unknownID, 1), http.StatusNotFound)
}

func TestEmptyListsAreArrays(t *testing.T) {
	h, _ := newApp()
	for _, name := range []string{"products", "orders"} {
		res := expect(t, h, http.MethodGet, "/"+name, "", http.StatusOK)
		if !strings.Contains(res, `"`+name+`":[]`) {
			t.Errorf("empty %s list: %s", name, res)
		}
	}
}

// Run with -race: readers must not observe aggregates while they are being updated.
func TestConcurrentOrdersDoNotOversell(t *testing.T) {
	h, _ := newApp()
	id := createProduct(t, h, 10)
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if code, res := call(h, http.MethodPost, "/orders", orderBody(id, 1)); code != http.StatusOK && code != http.StatusConflict {
				t.Errorf("unexpected status %d: %s", code, res)
			}
		})
		wg.Go(func() { call(h, http.MethodGet, "/products", "") })
	}
	wg.Wait()
	if n := countOrders(t, h); n != 10 {
		t.Fatalf("got %d orders, want 10", n)
	}
}
