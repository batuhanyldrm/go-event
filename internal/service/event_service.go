package service

import (
	"batuhan/internal/config"
	"batuhan/internal/model"
	"batuhan/internal/repository/postgres"
	"batuhan/internal/utils"
	"context"
	"log"
	"time"
)

type EventService struct {
	repo    *postgres.EventRepository
	cfg     *config.Config
	eventCh chan *model.Event

	enqueued  int64
	dropped   int64
	persisted int64
}

func NewEventService(repo *postgres.EventRepository, cfg *config.Config) *EventService {
	return &EventService{
		repo:    repo,
		cfg:     cfg,
		eventCh: make(chan *model.Event, cfg.ChannelBuffer),
	}
}

func (s *EventService) Enqueue(req *model.EventRequest) error {
	if err := utils.Validator(req); err != nil {
		return err
	}

	event, err := utils.FromRequest(req)
	if err != nil {
		return err
	}

	select {
	case s.eventCh <- event:
		s.enqueued++
	default:
		s.dropped++
		log.Printf("[event-service] WARNING: Channel is full, event dropped. (total: %d)", s.dropped)
	}

	return nil
}

func (s *EventService) EnqueueBulk(reqs []model.EventRequest) (enqueued int, errs []BulkItemError) {
	for i := range reqs {
		if err := s.Enqueue(&reqs[i]); err != nil {
			errs = append(errs, BulkItemError{Index: i, Error: err.Error()})
			continue
		}
		enqueued++
	}
	return
}

func (s *EventService) StartBatchWriter(ctx context.Context) {
	batchSize := s.cfg.BatchSize
	interval := time.Duration(s.cfg.BatchIntervalMs) * time.Millisecond

	batch := make([]*model.Event, 0, batchSize)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	flush := func() {
		if len(batch) == 0 {
			return
		}
		n, err := s.repo.BatchInsert(context.Background(), batch)
		if err != nil {
			log.Printf("[batch-writer] ERROR: %d event couldn't write: %v", len(batch), err)
		} else {
			s.persisted += n
			log.Printf("[batch-writer] flush: %d event send (%d new, %d duplicate skipped)",
				len(batch), n, int64(len(batch))-n)
		}
		batch = batch[:0]
	}

	for {
		select {
		case event := <-s.eventCh:
			batch = append(batch, event)
			if len(batch) >= batchSize {
				flush()
			}

		case <-ticker.C:
			flush()

		case <-ctx.Done():
			for {
				select {
				case event := <-s.eventCh:
					batch = append(batch, event)
				default:
					flush()
					log.Printf("[batch-writer] closed (total persisted: %d)", s.persisted)
					return
				}
			}
		}
	}
}

type BulkItemError struct {
	Index int    `json:"index"`
	Error string `json:"error"`
}
