package postgres

import (
	"batuhan/internal/model"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type MetricsRepository struct {
	pool *pgxpool.Pool
}

func NewMetricsRepository(pool *pgxpool.Pool) *MetricsRepository {
	return &MetricsRepository{pool: pool}
}

func (r *MetricsRepository) QueryMetrics(ctx context.Context, query *model.MetricsQuery) (*model.MetricsResponse, error) {
	to := query.To
	if to.IsZero() {
		to = time.Now().UTC()
	}
	from := query.From
	if from.IsZero() {
		from = to.Add(-24 * time.Hour)
	}

	resp := &model.MetricsResponse{
		EventName: query.EventName,
		From:      from,
		To:        to,
	}

	totalSQL, totalArgs := buildTotalsSQL(query.EventName, query.Channel, from, to)
	row := r.pool.QueryRow(ctx, totalSQL, totalArgs...)
	if err := row.Scan(&resp.TotalCount, &resp.UniqueUsers); err != nil {
		return nil, fmt.Errorf("Total query error: %w", err)
	}

	if query.GroupBy != "" {
		buckets, err := r.queryBuckets(ctx, query, from, to)
		if err != nil {
			return nil, err
		}
		resp.Buckets = buckets
	}

	return resp, nil
}

func buildTotalsSQL(eventName, channel string, from, to time.Time) (string, []any) {
	args := []any{eventName, from, to}
	where := "WHERE event_name = $1 AND timestamp >= $2 AND timestamp <= $3"

	if channel != "" {
		args = append(args, channel)
		where += fmt.Sprintf(" AND channel = $%d", len(args))
	}

	sql := fmt.Sprintf(`
		SELECT COUNT(*) AS total_count,
		       COUNT(DISTINCT user_id) AS unique_users
		FROM   events
		%s
	`, where)

	return strings.TrimSpace(sql), args
}

func (r *MetricsRepository) queryBuckets(
	ctx context.Context,
	query *model.MetricsQuery,
	from, to time.Time,
) ([]model.MetricsBucket, error) {

	var selectClause, groupClause, orderClause string

	switch query.GroupBy {
	case "hour":
		selectClause = "date_trunc('hour', timestamp) AS bucket, NULL::text AS channel"
		groupClause = "date_trunc('hour', timestamp)"
		orderClause = "bucket ASC"
	case "day":
		selectClause = "date_trunc('day', timestamp) AS bucket, NULL::text AS channel"
		groupClause = "date_trunc('day', timestamp)"
		orderClause = "bucket ASC"
	case "channel":
		selectClause = "NULL::timestamptz AS bucket, channel"
		groupClause = "channel"
		orderClause = "channel ASC"
	default:
		return nil, fmt.Errorf("geçersiz group_by değeri %q; 'hour', 'day' veya 'channel' kullanın", query.GroupBy)
	}

	args := []any{query.EventName, from, to}
	where := "WHERE event_name = $1 AND timestamp >= $2 AND timestamp <= $3"
	if query.Channel != "" {
		args = append(args, query.Channel)
		where += fmt.Sprintf(" AND channel = $%d", len(args))
	}

	sql := fmt.Sprintf(`
		SELECT %s,
		       COUNT(*)               AS total_count,
		       COUNT(DISTINCT user_id) AS unique_users
		FROM   events
		%s
		GROUP  BY %s
		ORDER  BY %s
	`, selectClause, where, groupClause, orderClause)

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("bucket query error: %w", err)
	}
	defer rows.Close()

	var buckets []model.MetricsBucket
	for rows.Next() {
		var bucket model.MetricsBucket
		var bucketTS *time.Time
		var channel *string

		if err := rows.Scan(&bucketTS, &channel, &bucket.TotalCount, &bucket.UniqueUsers); err != nil {
			return nil, fmt.Errorf("bucket line couldn't be read: %w", err)
		}
		bucket.Bucket = bucketTS
		bucket.Channel = channel
		buckets = append(buckets, bucket)
	}

	return buckets, rows.Err()
}
