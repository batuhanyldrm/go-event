package service

import (
	"batuhan/internal/model"
	"batuhan/internal/repository/postgres"
	"context"
	"fmt"
	"time"
)

type MetricsService struct {
	repository *postgres.MetricsRepository
}

func NewMetricsService(repository *postgres.MetricsRepository) *MetricsService {
	return &MetricsService{repository: repository}
}

type MetricsParams struct {
	EventName string
	From      string
	To        string
	Channel   string
	GroupBy   string
}

func (s *MetricsService) Query(ctx context.Context, params MetricsParams) (*model.MetricsResponse, error) {
	if params.EventName == "" {
		return nil, fmt.Errorf("event_name is required")
	}

	query := &model.MetricsQuery{
		EventName: params.EventName,
		Channel:   params.Channel,
		GroupBy:   params.GroupBy,
	}

	var err error
	if params.From != "" {
		if query.From, err = parseTime(params.From); err != nil {
			return nil, fmt.Errorf("invalid 'from' value: %w", err)
		}
	}
	if params.To != "" {
		if query.To, err = parseTime(params.To); err != nil {
			return nil, fmt.Errorf("invalid 'to' value: %w", err)
		}
	}
	if !query.From.IsZero() && !query.To.IsZero() && query.From.After(query.To) {
		return nil, fmt.Errorf("'from' must come before 'to'")
	}

	return s.repository.QueryMetrics(ctx, query)
}

func parseTime(s string) (time.Time, error) {
	if time, err := time.Parse(time.RFC3339, s); err == nil {
		return time.UTC(), nil
	}
	var epoch int64
	if _, err := fmt.Sscan(s, &epoch); err == nil {
		return time.Unix(epoch, 0).UTC(), nil
	}
	return time.Time{}, fmt.Errorf("%q The format is not supported (use RFC3339 or Unix epoch)", s)
}
