package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"plazaco/services/orders/internal/domain"
)

var ErrNotFound = errors.New("resource not found")

type OrderRepository interface {
	Create(ctx context.Context, o domain.Order) (domain.Order, error)
	GetByID(ctx context.Context, id int64) (domain.Order, error)
}

type PostgresOrderRepository struct {
	db *sql.DB
}

func NewPostgresOrderRepository(db *sql.DB) *PostgresOrderRepository {
	return &PostgresOrderRepository{db: db}
}

func (r *PostgresOrderRepository) Create(ctx context.Context, o domain.Order) (domain.Order, error) {
	const q = `
		INSERT INTO orders (buyer_id, product_id, quantity, total_cents, currency)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, buyer_id, product_id, quantity, total_cents, currency, created_at
	`
	var out domain.Order
	err := r.db.QueryRowContext(ctx, q,
		o.BuyerID, o.ProductID, o.Quantity, o.TotalCents, o.Currency,
	).Scan(&out.ID, &out.BuyerID, &out.ProductID, &out.Quantity, &out.TotalCents, &out.Currency, &out.CreatedAt)
	if err != nil {
		return domain.Order{}, fmt.Errorf("insert order: %w", err)
	}
	return out, nil
}

func (r *PostgresOrderRepository) GetByID(ctx context.Context, id int64) (domain.Order, error) {
	const q = `
		SELECT id, buyer_id, product_id, quantity, total_cents, currency, created_at
		FROM orders WHERE id = $1
	`
	var o domain.Order
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&o.ID, &o.BuyerID, &o.ProductID, &o.Quantity, &o.TotalCents, &o.Currency, &o.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Order{}, ErrNotFound
	}
	if err != nil {
		return domain.Order{}, fmt.Errorf("get order: %w", err)
	}
	return o, nil
}
