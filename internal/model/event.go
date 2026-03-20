package model

import (
	"encoding/json"
	"time"
)

type EventRequest struct {
	EventName  string         `json:"event_name"`
	UserID     string         `json:"user_id"`
	Timestamp  int64          `json:"timestamp"`
	Channel    string         `json:"channel"`
	CampaignID string         `json:"campaign_id"`
	Tags       []string       `json:"tags"`
	Metadata   map[string]any `json:"metadata"`
}

type Event struct {
	ID             int64
	IdempotencyKey string
	EventName      string
	UserID         string
	Channel        string
	CampaignID     string
	Timestamp      time.Time
	Tags           []string
	Metadata       json.RawMessage
	CreatedAt      time.Time
}

type MetricsQuery struct {
	EventName string
	From      time.Time
	To        time.Time
	Channel   string
	GroupBy   string
}

type MetricsBucket struct {
	Bucket      *time.Time `json:"bucket,omitempty"`
	Channel     *string    `json:"channel,omitempty"`
	TotalCount  int64      `json:"total_count"`
	UniqueUsers int64      `json:"unique_users"`
}

type MetricsResponse struct {
	EventName   string          `json:"event_name"`
	From        time.Time       `json:"from"`
	To          time.Time       `json:"to"`
	TotalCount  int64           `json:"total_count"`
	UniqueUsers int64           `json:"unique_users"`
	Buckets     []MetricsBucket `json:"buckets,omitempty"`
}
