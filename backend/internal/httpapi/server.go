package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"shop/backend/internal/backoffice"
	"shop/backend/internal/product"
)

type productService interface {
	List(ctx context.Context) ([]product.Product, error)
	Get(ctx context.Context, id int64) (product.Product, error)
	Create(ctx context.Context, input product.NewProduct) (product.Product, error)
}

type backofficeService interface {
	ListUsers(ctx context.Context) ([]backoffice.User, error)
	SetBanned(ctx context.Context, id int64, banned bool) error
	DeleteUser(ctx context.Context, id int64) error
}

type Server struct {
	products        productService
	backoffice      backofficeService
	corsOrigin      string
	backofficeToken string
}

func New(products productService, backoffice backofficeService, corsOrigin, backofficeToken string) http.Handler {
	server := &Server{
		products:        products,
		backoffice:      backoffice,
		corsOrigin:      corsOrigin,
		backofficeToken: backofficeToken,
	}
	return server.withCORS(http.HandlerFunc(server.route))
}

func (s *Server) route(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/healthz" && r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/admin/") {
		s.adminRoute(w, r)
		return
	}
	if r.URL.Path == "/api/products" {
		switch r.Method {
		case http.MethodGet:
			items, err := s.products.List(r.Context())
			if err != nil {
				writeError(w, http.StatusInternalServerError, "could not load products")
				log.Printf("list products: %v", err)
				return
			}
			writeJSON(w, http.StatusOK, items)
		case http.MethodPost:
			s.createProduct(w, r)
		default:
			w.Header().Set("Allow", "GET, POST, OPTIONS")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	const prefix = "/api/products/"
	if strings.HasPrefix(r.URL.Path, prefix) && r.Method == http.MethodGet {
		rawID := strings.TrimPrefix(r.URL.Path, prefix)
		id, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil || id < 1 || strings.Contains(rawID, "/") {
			writeError(w, http.StatusBadRequest, "invalid product ID")
			return
		}
		item, err := s.products.Get(r.Context(), id)
		if errors.Is(err, product.ErrNotFound) {
			writeError(w, http.StatusNotFound, "product not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not load product")
			log.Printf("get product %d: %v", id, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}

	writeError(w, http.StatusNotFound, "not found")
}

func (s *Server) adminRoute(w http.ResponseWriter, r *http.Request) {
	if s.backofficeToken == "" {
		writeError(w, http.StatusServiceUnavailable, "backoffice is not configured")
		return
	}
	if r.Header.Get("Authorization") != "Bearer "+s.backofficeToken {
		w.Header().Set("WWW-Authenticate", `Bearer realm="backoffice"`)
		writeError(w, http.StatusUnauthorized, "staff access required")
		return
	}

	if r.URL.Path == "/api/admin/users" && r.Method == http.MethodGet {
		users, err := s.backoffice.ListUsers(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not load users")
			log.Printf("list backoffice users: %v", err)
			return
		}
		writeJSON(w, http.StatusOK, users)
		return
	}

	const prefix = "/api/admin/users/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	rawID := strings.TrimPrefix(r.URL.Path, prefix)
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id < 1 || strings.Contains(rawID, "/") {
		writeError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	switch r.Method {
	case http.MethodPatch:
		s.updateUserBan(w, r, id)
	case http.MethodDelete:
		if err := s.backoffice.DeleteUser(r.Context(), id); errors.Is(err, backoffice.ErrNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, "could not delete user")
			log.Printf("delete backoffice user %d: %v", id, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "PATCH, DELETE, OPTIONS")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) updateUserBan(w http.ResponseWriter, r *http.Request, id int64) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input struct {
		Banned *bool `json:"banned"`
	}
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "request body must contain one JSON object")
		return
	}
	if input.Banned == nil {
		writeError(w, http.StatusBadRequest, "banned must be provided")
		return
	}
	if err := s.backoffice.SetBanned(r.Context(), id, *input.Banned); errors.Is(err, backoffice.ErrNotFound) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update user")
		log.Printf("update ban status for user %d: %v", id, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"banned": *input.Banned})
}

func (s *Server) createProduct(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input product.NewProduct
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "request body must contain one JSON object")
		return
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.TrimSpace(input.Slug)
	if input.Name == "" || len(input.Name) > 160 || input.Slug == "" || len(input.Slug) > 160 || input.PriceCents < 1 {
		writeError(w, http.StatusBadRequest, "name and slug are required, and price_cents must be positive")
		return
	}
	if strings.ContainsAny(input.Slug, " /\\") {
		writeError(w, http.StatusBadRequest, "slug must not contain spaces or slashes")
		return
	}

	item, err := s.products.Create(r.Context(), input)
	if errors.Is(err, product.ErrSlugConflict) {
		writeError(w, http.StatusConflict, "a product with that slug already exists")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create product")
		log.Printf("create product: %v", err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && origin == s.corsOrigin {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
