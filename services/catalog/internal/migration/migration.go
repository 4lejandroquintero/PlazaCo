package migration

import (
	"context"
	"database/sql"
)

func Up(ctx context.Context, db *sql.DB) error {
	const ddl = `
	CREATE TABLE IF NOT EXISTS products (
		id BIGSERIAL PRIMARY KEY,
		seller_id BIGINT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		price_cents BIGINT NOT NULL,
		currency TEXT NOT NULL DEFAULT 'COP',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	CREATE INDEX IF NOT EXISTS idx_products_seller ON products(seller_id);
	`
	_, err := db.ExecContext(ctx, ddl)
	return err
}
