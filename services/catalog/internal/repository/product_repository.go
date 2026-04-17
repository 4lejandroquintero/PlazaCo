package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"plazaco/services/catalog/internal/domain"
)

var ErrNotFound = errors.New("resource not found")

type ProductRepository interface {
	Create(ctx context.Context, in domain.CreateProductInput) (domain.Product, error)
	List(ctx context.Context, limit, offset int) ([]domain.Product, error)
	GetByID(ctx context.Context, id int64) (domain.Product, error)
}

type PostgresProductRepository struct {
	db *sql.DB
}

func NewPostgresProductRepository(db *sql.DB) *PostgresProductRepository {
	return &PostgresProductRepository{db: db}
}

func (r *PostgresProductRepository) Create(ctx context.Context, in domain.CreateProductInput) (domain.Product, error) {
	const q = `
		INSERT INTO products (seller_id, title, description, price_cents, currency)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, seller_id, title, description, price_cents, currency, created_at
	`
	var p domain.Product
	err := r.db.QueryRowContext(ctx, q,
		in.SellerID, in.Title, in.Description, in.PriceCents, in.Currency,
	).Scan(&p.ID, &p.SellerID, &p.Title, &p.Description, &p.PriceCents, &p.Currency, &p.CreatedAt)
	if err != nil {
		return domain.Product{}, fmt.Errorf("insert product: %w", err)
	}
	return p, nil
}

func (r *PostgresProductRepository) List(ctx context.Context, limit, offset int) ([]domain.Product, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	const q = `
		SELECT id, seller_id, title, description, price_cents, currency, created_at
		FROM products
		ORDER BY id DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	var out []domain.Product
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.SellerID, &p.Title, &p.Description, &p.PriceCents, &p.Currency, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *PostgresProductRepository) GetByID(ctx context.Context, id int64) (domain.Product, error) {
	const q = `
		SELECT id, seller_id, title, description, price_cents, currency, created_at
		FROM products WHERE id = $1
	`
	var p domain.Product
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&p.ID, &p.SellerID, &p.Title, &p.Description, &p.PriceCents, &p.Currency, &p.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Product{}, ErrNotFound
	}
	if err != nil {
		return domain.Product{}, fmt.Errorf("get product: %w", err)
	}
	return p, nil
}
