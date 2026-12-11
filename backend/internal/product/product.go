package product

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/redis/go-redis/v9"
)

const cacheTTL = 2 * time.Minute

var ErrNotFound = errors.New("product not found")
var ErrSlugConflict = errors.New("product slug already exists")

type Product struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	PriceCents  int64     `json:"price_cents"`
	ImageURL    string    `json:"image_url"`
	CreatedAt   time.Time `json:"created_at"`
}

type NewProduct struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	PriceCents  int64  `json:"price_cents"`
	ImageURL    string `json:"image_url"`
}

type Service struct {
	db    *sql.DB
	cache *redis.Client
}

func NewService(db *sql.DB, cache *redis.Client) *Service {
	return &Service{db: db, cache: cache}
}

func (s *Service) List(ctx context.Context) ([]Product, error) {
	const key = "products:list"
	var products []Product
	if s.readCache(ctx, key, &products) {
		return products, nil
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, slug, description, price_cents, image_url, created_at
		FROM products ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	products = make([]Product, 0)
	for rows.Next() {
		var item Product
		if err := rows.Scan(&item.ID, &item.Name, &item.Slug, &item.Description, &item.PriceCents, &item.ImageURL, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}
	s.writeCache(ctx, key, products)
	return products, nil
}

func (s *Service) Get(ctx context.Context, id int64) (Product, error) {
	key := fmt.Sprintf("products:%d", id)
	var item Product
	if s.readCache(ctx, key, &item) {
		return item, nil
	}

	err := s.db.QueryRowContext(ctx, `
		SELECT id, name, slug, description, price_cents, image_url, created_at
		FROM products WHERE id = $1`, id).
		Scan(&item.ID, &item.Name, &item.Slug, &item.Description, &item.PriceCents, &item.ImageURL, &item.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, fmt.Errorf("get product: %w", err)
	}
	s.writeCache(ctx, key, item)
	return item, nil
}

func (s *Service) Create(ctx context.Context, input NewProduct) (Product, error) {
	var item Product
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO products (name, slug, description, price_cents, image_url)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, slug, description, price_cents, image_url, created_at`,
		input.Name, input.Slug, input.Description, input.PriceCents, input.ImageURL).
		Scan(&item.ID, &item.Name, &item.Slug, &item.Description, &item.PriceCents, &item.ImageURL, &item.CreatedAt)
	if err != nil {
		var postgresErr *pgconn.PgError
		if errors.As(err, &postgresErr) && postgresErr.Code == "23505" && postgresErr.ConstraintName == "products_slug_key" {
			return Product{}, ErrSlugConflict
		}
		return Product{}, fmt.Errorf("create product: %w", err)
	}

	if err := s.cache.Del(ctx, "products:list").Err(); err != nil {
		log.Printf("invalidate product list cache: %v", err)
	}
	return item, nil
}

func (s *Service) readCache(ctx context.Context, key string, destination interface{}) bool {
	value, err := s.cache.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return false
	}
	if err != nil {
		log.Printf("read cache key %q: %v", key, err)
		return false
	}
	if err := json.Unmarshal(value, destination); err != nil {
		log.Printf("decode cache key %q: %v", key, err)
		return false
	}
	return true
}

func (s *Service) writeCache(ctx context.Context, key string, value interface{}) {
	encoded, err := json.Marshal(value)
	if err != nil {
		log.Printf("encode cache key %q: %v", key, err)
		return
	}
	if err := s.cache.Set(ctx, key, encoded, cacheTTL).Err(); err != nil {
		log.Printf("write cache key %q: %v", key, err)
	}
}
