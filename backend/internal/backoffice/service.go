package backoffice

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

var ErrNotFound = errors.New("user not found")

type User struct {
	ID        int64          `json:"id"`
	Name      string         `json:"name"`
	Email     string         `json:"email"`
	Banned    bool           `json:"banned"`
	CreatedAt time.Time      `json:"created_at"`
	Cart      []CartItem     `json:"cart"`
	Favorites []FavoriteItem `json:"favorites"`
}

type CartItem struct {
	ProductID  int64  `json:"product_id"`
	Name       string `json:"name"`
	Quantity   int    `json:"quantity"`
	PriceCents int64  `json:"price_cents"`
}

type FavoriteItem struct {
	ProductID  int64  `json:"product_id"`
	Name       string `json:"name"`
	PriceCents int64  `json:"price_cents"`
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT u.id, u.name, u.email, u.is_banned, u.created_at,
			COALESCE((
				SELECT json_agg(json_build_object(
					'product_id', p.id,
					'name', p.name,
					'quantity', ci.quantity,
					'price_cents', p.price_cents
				) ORDER BY p.name)
				FROM cart_items ci
				JOIN products p ON p.id = ci.product_id
				WHERE ci.user_id = u.id
			), '[]'::json)::text,
			COALESCE((
				SELECT json_agg(json_build_object(
					'product_id', p.id,
					'name', p.name,
					'price_cents', p.price_cents
				) ORDER BY p.name)
				FROM favorites f
				JOIN products p ON p.id = f.product_id
				WHERE f.user_id = u.id
			), '[]'::json)::text
		FROM users u
		ORDER BY u.id`)
	if err != nil {
		return nil, fmt.Errorf("list backoffice users: %w", err)
	}
	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		var user User
		var cartJSON, favoritesJSON string
		if err := rows.Scan(
			&user.ID, &user.Name, &user.Email, &user.Banned, &user.CreatedAt,
			&cartJSON, &favoritesJSON,
		); err != nil {
			return nil, fmt.Errorf("scan backoffice user: %w", err)
		}
		if err := json.Unmarshal([]byte(cartJSON), &user.Cart); err != nil {
			return nil, fmt.Errorf("decode user cart: %w", err)
		}
		if err := json.Unmarshal([]byte(favoritesJSON), &user.Favorites); err != nil {
			return nil, fmt.Errorf("decode user favorites: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate backoffice users: %w", err)
	}
	return users, nil
}

func (s *Service) SetBanned(ctx context.Context, id int64, banned bool) error {
	result, err := s.db.ExecContext(ctx, `UPDATE users SET is_banned = $2 WHERE id = $1`, id, banned)
	if err != nil {
		return fmt.Errorf("update user ban status: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check user ban update: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) DeleteUser(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete backoffice user: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check user deletion: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
