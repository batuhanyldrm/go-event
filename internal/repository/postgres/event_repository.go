package postgres

import (
	"batuhan/internal/model"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EventRepository struct {
	pool *pgxpool.Pool
}

func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

func (r *EventRepository) BatchInsert(ctx context.Context, events []*model.Event) (int64, error) {
	if len(events) == 0 {
		return 0, nil
	}

	rows := make([][]any, 0, len(events))
	for _, event := range events {
		rows = append(rows, []any{
			event.IdempotencyKey,
			event.EventName,
			event.UserID,
			event.Channel,
			event.CampaignID,
			event.Timestamp,
			event.Tags,
			event.Metadata,
		})
	}

	cols := []string{
		"idempotency_key", "event_name", "user_id",
		"channel", "campaign_id", "timestamp", "tags", "metadata",
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("The transaction couldn't be started: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		CREATE TEMP TABLE tmp_events (
			idempotency_key VARCHAR(64),
			event_name      VARCHAR(255),
			user_id         VARCHAR(255),
			channel         VARCHAR(100),
			campaign_id     VARCHAR(255),
			timestamp       TIMESTAMPTZ,
			tags            TEXT[],
			metadata        JSONB
		) ON COMMIT DROP
	`)
	if err != nil {
		return 0, fmt.Errorf("The temporary table couldn't be created: %w", err)
	}

	_, err = tx.CopyFrom(
		ctx,
		pgx.Identifier{"tmp_events"},
		cols,
		pgx.CopyFromRows(rows),
	)
	if err != nil {
		return 0, fmt.Errorf("COPY error: %w", err)
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO events
			(idempotency_key, event_name, user_id, channel, campaign_id, timestamp, tags, metadata)
		SELECT
			idempotency_key, event_name, user_id, channel, campaign_id, timestamp, tags, metadata
		FROM tmp_events
		ON CONFLICT (idempotency_key) DO NOTHING
	`)
	if err != nil {
		return 0, fmt.Errorf("Insert error: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("Commit error: %w", err)
	}

	return tag.RowsAffected(), nil
}
