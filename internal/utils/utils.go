package utils

import (
	"batuhan/internal/model"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

func FromRequest(r *model.EventRequest) (*model.Event, error) {
	meta := json.RawMessage("{}")
	if r.Metadata != nil {
		b, err := json.Marshal(r.Metadata)
		if err != nil {
			return nil, fmt.Errorf("Metadata couldn't be converted: %w", err)
		}
		meta = b
	}

	tags := r.Tags
	if tags == nil {
		tags = []string{}
	}

	return &model.Event{
		IdempotencyKey: buildIdempotencyKey(r.EventName, r.UserID, r.Timestamp),
		EventName:      strings.TrimSpace(r.EventName),
		UserID:         strings.TrimSpace(r.UserID),
		Channel:        strings.TrimSpace(r.Channel),
		CampaignID:     strings.TrimSpace(r.CampaignID),
		Timestamp:      time.Unix(r.Timestamp, 0).UTC(),
		Tags:           tags,
		Metadata:       meta,
	}, nil
}

func Validator(r *model.EventRequest) error {
	var errs []string

	if strings.TrimSpace(r.EventName) == "" {
		errs = append(errs, "event_name is required")
	}
	if strings.TrimSpace(r.UserID) == "" {
		errs = append(errs, "user_id is required")
	}
	if r.Timestamp <= 0 {
		errs = append(errs, "The timestamp must be a positive Unix epoch (second)")
	} else {
		ts := time.Unix(r.Timestamp, 0)
		now := time.Now()
		if ts.After(now.Add(24 * time.Hour)) {
			errs = append(errs, "timestamp is very far in the future (maximum +24h)")
		}
		if ts.Before(now.Add(-30 * 24 * time.Hour)) {
			errs = append(errs, "The timestamp is very old (maximum -30 days)")
		}
	}

	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func buildIdempotencyKey(eventName, userID string, timestamp int64) string {
	raw := fmt.Sprintf("%s|%s|%d", eventName, userID, timestamp)
	sum := sha256.Sum256([]byte(raw))
	return fmt.Sprintf("%x", sum)
}
