package migration

import (
	"context"
	"database/sql"
)

func Up(ctx context.Context, db *sql.DB) error {
	const ddl = `
	CREATE TABLE IF NOT EXISTS orders (
		id BIGSERIAL PRIMARY KEY,
		buyer_id BIGINT NOT NULL,
		product_id BIGINT NOT NULL,
		quantity INT NOT NULL,
		total_cents BIGINT NOT NULL,
		currency TEXT NOT NULL DEFAULT 'COP',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	CREATE INDEX IF NOT EXISTS idx_orders_buyer ON orders(buyer_id);
	`
	_, err := db.ExecContext(ctx, ddl)
	return err
}
