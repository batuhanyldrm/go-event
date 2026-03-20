package postgres

import (
	"batuhan/internal/config"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(cfg *config.Config) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("db url parse error: %w", err)
	}

	poolCfg.MaxConns = int32(cfg.MaxConns)
	poolCfg.MinConns = int32(cfg.MinConns)
	poolCfg.MaxConnLifetime = 30 * time.Minute
	poolCfg.MaxConnIdleTime = 5 * time.Minute
	poolCfg.HealthCheckPeriod = 1 * time.Minute

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("pool couldn't be created: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("db ping error: %w", err)
	}

	return pool, nil
}

func Migrate(pool *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, err := pool.Exec(ctx, schema)
	return err
}

const schema = `
CREATE TABLE IF NOT EXISTS events (
    id              BIGSERIAL    PRIMARY KEY,
    idempotency_key VARCHAR(64)  NOT NULL,
    event_name      VARCHAR(255) NOT NULL,
    user_id         VARCHAR(255) NOT NULL,
    channel         VARCHAR(100) NOT NULL DEFAULT '',
    campaign_id     VARCHAR(255) NOT NULL DEFAULT '',
    timestamp       TIMESTAMPTZ  NOT NULL,
    tags            TEXT[]       NOT NULL DEFAULT '{}',
    metadata        JSONB        NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_events_idempotency_key
    ON events (idempotency_key);

CREATE INDEX IF NOT EXISTS idx_events_event_name_ts
    ON events (event_name, timestamp DESC);

CREATE INDEX IF NOT EXISTS idx_events_channel
    ON events (channel)
    WHERE channel <> '';

CREATE INDEX IF NOT EXISTS idx_events_timestamp
    ON events (timestamp DESC);
`
