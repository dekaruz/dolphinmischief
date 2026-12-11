package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"shop/backend/internal/backoffice"
	"shop/backend/internal/product"
)

type fakeProductService struct {
	created product.NewProduct
	calls   int
}

func (f *fakeProductService) List(context.Context) ([]product.Product, error) {
	return []product.Product{}, nil
}

func (f *fakeProductService) Get(context.Context, int64) (product.Product, error) {
	return product.Product{}, product.ErrNotFound
}

func (f *fakeProductService) Create(_ context.Context, input product.NewProduct) (product.Product, error) {
	f.calls++
	f.created = input
	return product.Product{ID: 1, Name: input.Name, Slug: input.Slug, PriceCents: input.PriceCents}, nil
}

type fakeBackofficeService struct {
	users     []backoffice.User
	updatedID int64
	banned    bool
	deletedID int64
}

func (f *fakeBackofficeService) ListUsers(context.Context) ([]backoffice.User, error) {
	return f.users, nil
}

func (f *fakeBackofficeService) SetBanned(_ context.Context, id int64, banned bool) error {
	f.updatedID = id
	f.banned = banned
	return nil
}

func (f *fakeBackofficeService) DeleteUser(_ context.Context, id int64) error {
	f.deletedID = id
	return nil
}

func newTestHandler(products productService) http.Handler {
	return New(products, &fakeBackofficeService{}, "http://localhost:5173", "test-backoffice-token")
}

func TestCreateProductRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "invalid JSON", body: `{"name":`},
		{name: "unknown field", body: `{"name":"Mug","slug":"mug","price_cents":1200,"extra":true}`},
		{name: "non-positive price", body: `{"name":"Mug","slug":"mug","price_cents":0}`},
		{name: "invalid slug", body: `{"name":"Mug","slug":"two words","price_cents":1200}`},
		{name: "multiple values", body: `{"name":"Mug","slug":"mug","price_cents":1200} {}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &fakeProductService{}
			handler := newTestHandler(service)
			request := httptest.NewRequest(http.MethodPost, "/api/products", strings.NewReader(test.body))
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
			if service.calls != 0 {
				t.Fatal("invalid product was sent to the service")
			}
		})
	}
}

func TestCreateProductTrimsNameAndReturnsCreatedProduct(t *testing.T) {
	service := &fakeProductService{}
	handler := newTestHandler(service)
	request := httptest.NewRequest(http.MethodPost, "/api/products",
		strings.NewReader(`{"name":"  Ceramic Mug  ","slug":"ceramic-mug","price_cents":1200}`))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if service.created.Name != "Ceramic Mug" {
		t.Fatalf("created name = %q, want trimmed name", service.created.Name)
	}

	var created product.Product
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if created.ID != 1 || created.Slug != "ceramic-mug" {
		t.Fatalf("created product = %+v, want ID 1 and slug ceramic-mug", created)
	}
}

func TestGetProductHandlesInvalidAndMissingIDs(t *testing.T) {
	handler := newTestHandler(&fakeProductService{})
	for _, test := range []struct {
		path string
		want int
	}{
		{path: "/api/products/0", want: http.StatusBadRequest},
		{path: "/api/products/not-a-number", want: http.StatusBadRequest},
		{path: "/api/products/123", want: http.StatusNotFound},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != test.want {
			t.Errorf("GET %s status = %d, want %d", test.path, response.Code, test.want)
		}
	}
}

func TestAdminUsersRequireTokenAndIncludeCartAndFavorites(t *testing.T) {
	admin := &fakeBackofficeService{
		users: []backoffice.User{{
			ID:        7,
			Name:      "Milo Splash",
			Email:     "milo@example.com",
			Cart:      []backoffice.CartItem{{ProductID: 2, Name: "Mug", Quantity: 2}},
			Favorites: []backoffice.FavoriteItem{{ProductID: 3, Name: "Watch"}},
		}},
	}
	handler := New(&fakeProductService{}, admin, "http://localhost:5173", "test-backoffice-token")

	unauthorized := httptest.NewRecorder()
	handler.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/api/admin/users", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d, want %d", unauthorized.Code, http.StatusUnauthorized)
	}

	request := httptest.NewRequest(http.MethodGet, "/api/admin/users", nil)
	request.Header.Set("Authorization", "Bearer test-backoffice-token")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("authorized status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}

	var users []backoffice.User
	if err := json.Unmarshal(response.Body.Bytes(), &users); err != nil {
		t.Fatalf("decode users: %v", err)
	}
	if len(users) != 1 || len(users[0].Cart) != 1 || len(users[0].Favorites) != 1 {
		t.Fatalf("user details = %+v, want one user with a cart and favorite", users)
	}
}

func TestAdminCanBanAndDeleteUser(t *testing.T) {
	admin := &fakeBackofficeService{}
	handler := New(&fakeProductService{}, admin, "http://localhost:5173", "test-backoffice-token")

	request := httptest.NewRequest(http.MethodPatch, "/api/admin/users/9", strings.NewReader(`{"banned":true}`))
	request.Header.Set("Authorization", "Bearer test-backoffice-token")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || admin.updatedID != 9 || !admin.banned {
		t.Fatalf("ban response = %d, updated user = %d banned = %t", response.Code, admin.updatedID, admin.banned)
	}

	request = httptest.NewRequest(http.MethodDelete, "/api/admin/users/9", nil)
	request.Header.Set("Authorization", "Bearer test-backoffice-token")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || admin.deletedID != 9 {
		t.Fatalf("delete response = %d, deleted user = %d", response.Code, admin.deletedID)
	}
}

func TestAdminRejectsUnconfiguredOrMissingBanValue(t *testing.T) {
	disabled := New(&fakeProductService{}, &fakeBackofficeService{}, "http://localhost:5173", "")
	response := httptest.NewRecorder()
	disabled.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/admin/users", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("disabled backoffice status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}

	handler := New(&fakeProductService{}, &fakeBackofficeService{}, "http://localhost:5173", "test-backoffice-token")
	request := httptest.NewRequest(http.MethodPatch, "/api/admin/users/9", strings.NewReader(`{}`))
	request.Header.Set("Authorization", "Bearer test-backoffice-token")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("missing ban status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}
