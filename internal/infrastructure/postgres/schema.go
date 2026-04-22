package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func EnsureSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const query = `
		ALTER TABLE tasks
		ADD COLUMN IF NOT EXISTS frequency JSONB;
	`

	_, err := pool.Exec(ctx, query)
	return err
}
