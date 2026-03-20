# Event Ingestion Service

A highly efficient event ingestion and analytics backend written in Go, Fiber, and PostgreSQL.

---

## Contents

1. [Architecture](#architecture)
2. [Design Decisions](#design-decisions)
3. [Operating](#operating)
4. [API Referance](#api-referance)
5. [Configuration](#configuration)
6. [TODO / Future Works](#todo--future-works)

---

## Architecture

HTTP Client
      │
      ▼
┌─────────────────────────────────────────────────┐
│          Fiber HTTP Server                      │
│  POST /events      → EventHandler.IngestOne     │
│  POST /events/bulk → EventHandler.IngestBulk    │
│  GET  /metrics     → MetricsHandler.GetMetrics  │
└──────────────┬──────────────────┬───────────────┘
               │ Enqueue()        │ Query()
               ▼                  ▼
       ┌──────────────┐   ┌───────────────────┐
       │ EventService │   │  MetricsService   │
       │              │   └────────┬──────────┘
       │  buffered    │            │
       │  channel     │            │
       └──────┬───────┘            │
              │                    │
    StartBatchWriter()             │
              │                    │
              ▼                    ▼
     ┌──────────────────────────────────┐
     │          PostgreSQL              │
     │  EventRepository   (write)       │
     │  MetricsRepository (read)        │
     └──────────────────────────────────┘

### Project Architecture

```
event-ingestion/
├── cmd/
│   └── server/
│       └── main.go                          ← Entry point, graceful shutdown
├── internal/
│   ├── config/
│   │   └── config.go                        ← Env-based configuration
│   ├── model/
│   │   └── event.go                         ← Domain models
│   ├── repository/
│   │   └── postgres/
│   │       ├── pool.go                      ← DB connection + automatic migration
│   │       ├── event_repository.go          ← COPY protocol with batch insert
│   │       └── metrics_repository.go        ← Aggregation SQL queries
│   ├── service/
│   │   ├── event_service.go                 ← Async batch writer (basic logic)
│   │   └── metrics_service.go               ← Metric query orchestration
|   ├── utils/
|   |   ├── utils.go                         ← validation, idempotency key
│   └── api/
│       ├── router.go                        ← Fiber route definitions
│       ├── handler/
│       │   ├── event_handler.go             ← POST /events, POST /events/bulk
│       │   └── metrics_handler.go           ← GET /metrics
│       └── middleware/
│           └── logger.go                    ← Request logging
├── scripts/
│   └── seed.sh                              ← Test data loader
├── .env
└── README.md
```

---

## Design Decisions

### 1. Fiber (fasthttp)

Fiber uses `fasthttp` instead of Go's standard `net/http` packet:
- It doesn't **allocate** a new struct for every request; it gets objects from the pool → GC pressure is reduced.
- This difference becomes noticeable at a peak load of 20,000 events/second.

### 2. PostgreSQL — ClickHouse

| Criterion | PostgreSQL | ClickHouse |
|--------|-----------|-----------|
| Write speed (batch) | COPY works perfect | Perfect |
| Operational ease | Widespread, well-known | Requires expertise |
| ACID / idempotency | UNIQUE + ON CONFLICT | ReplacingMergeTree is ultimately consistent |
| Target scale (2–20k/s) | Batch insert | Over-engineering |

### 3. Async Batch Writer — How is low latency achieved?

```
HTTP Handler → channel.push() → 202 Accepted return  (< 0.1 ms)
                    │
            [50.000 capacity buffer]
                    │
        BatchWriter goroutine
        (each 100ms or 500 event)
                    │
        PostgreSQL COPY protocol
```

The HTTP handler never waits for the database. When the channel is full, the event is dropped (drop policy) — it is not blocked.

### 4. İdempotency

```
key = SHA256(event_name + "|" + user_id + "|" + unix_timestamp)
INSERT ... ON CONFLICT (idempotency_key) DO NOTHING
```

When the same combination (event, user, second) occurs a second time, it is silently skipped.
**Trade-off:** The same event_name is duplicated from the same user at the same second. 
Solution: Timestamp accuracy can be increased to milliseconds.

### 5. Temporary Table + COPY Strategy

`COPY` is extremely fast, but it doesn't support `ON CONFLICT`. Solution:
1. `COPY` → Write to temporary table (no index, fastest way)
2. `INSERT ... SELECT ... ON CONFLICT DO NOTHING` → move to the actual table

This approach ensures both copy speed and idempotency.

---

## Operating

### Local (Go 1.22+ ve PostgreSQL necessary)

# Start PostgreSQL
  PASSWORD=postgres \
  POSTGRES_DB=events \
  port 5432:5432 postgres:16-alpine

# .env create
cp .env.example .env

# Download addictions
go mod tidy

# run
go run ./cmd/server

---

## API Referance

### POST /events — Single event ingestion

```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d "{
    \"event_name\":  \"product_view\",
    \"user_id\":     \"user_988\",
    \"timestamp\":   $(date +%s),
    \"channel\":     \"web\",
    \"campaign_id\": \"cmp_123\",
    \"tags\":        [\"electronics\", \"flash_sale\"],
    \"metadata\": {
      \"product_id\": \"prod-789\",
      \"price\":      129.99,
      \"currency\":   \"TRY\",
      \"referrer\":   \"google\"
    }
  }"
# HTTP 202 → {"status":"accepted"}
```

**Verification rules:**

| Area | Rule |
|------|-------|
| `event_name` | Mandatory, cannot be empty. |
| `user_id` | Mandatory, cannot be empty. |
| `timestamp` | Mandatory Unix epoch; −30 day … +24 between hour |

---

### POST /events/bulk — Group event ingestion

```bash
curl -X POST http://localhost:8080/events/bulk \
  -H "Content-Type: application/json" \
  -d "{
    \"events\": [
      {\"event_name\":\"page_view\",\"user_id\":\"u1\",\"timestamp\":$(date +%s),\"channel\":\"mobile\",\"tags\":[\"t1\"]},
      {\"event_name\":\"product_view\",\"user_id\":\"u2\",\"timestamp\":$(date +%s),\"channel\":\"web\",\"tags\":[\"t2\"]},
      {\"event_name\":\"\",\"user_id\":\"u3\",\"timestamp\":$(date +%s),\"tags\":[\"t3\"]}
    ]
  }"
# HTTP 202 → {"accepted":2,"rejected":1,"errors":[{"index":2,"error":"event_name is required"}]}
```

---

### GET /metrics — Aggregated analytic

#### Basic requirement

```bash
curl "http://localhost:8080/metrics?event_name=product_view"
```

#### All Parameter

```bash
curl "http://localhost:8080/metrics?\
event_name=product_view\
&from=2024-08-01T00:00:00Z\
&to=2024-08-15T23:59:59Z\
&channel=web\
&group_by=day"
```
Adjust the start and end dates for your query according to your needs.

**Query Parameter:**

| Parameter | Mandatory | Desscription |
|-----------|---------|----------|
| `event_name` | yes | Filter event name |
| `from` | no | Start time — RFC3339 or Unix epoch (default: 24s ago) |
| `to` | no | End time — RFC3339 or Unix epoch (default: now) |
| `channel` | no | Channel filter |
| `group_by` | no | `hour`, `day` or `channel` |

---

## Configuration

All settings are made using the environment variable (see `.env`):

| Variable | Default | Description |
|----------|------------|----------|
| `SERVER_ADDR` | `:8080` | HTTP listen port |
| `DATABASE_URL` | `postgres://...` | PostgreSQL DSN |
| `BATCH_SIZE` | `500` | How many events need to accumulate before a flush is triggered |
| `BATCH_INTERVAL_MS` | `100` | How many milliseconds will the flush be |
| `CHANNEL_BUFFER` | `50000` | In-memory channel capacity |
| `DB_MAX_CONNS` | `20` | Connection pool maximum connection |
| `DB_MIN_CONNS` | `4` | Connection pool minimum connection |

---

## TODO / Future Works

### Security
- **WAL / pre-write log**: If the in-memory buffer is moved to disk or Redis Streams, event loss in case of process crashes is prevented.
- **Retry**: Exponential backoff for failed batch inserts.

### Performance
- **Horizontal scaling**: For multiple replicas, the channel buffer should be migrated to Kafka or Redis Streams.
- **Read replica**: Metrics queries can be routed to a separate read replica.
- **Table partitioning**: The `events` table can be partitioned by month to manage index size.

### API
- **Swagger UI**: Can be automatically generated from swaggoer UI annotations in handlers.
- **Rate limiting**: Speed ​​limiting per client using `gofiber/limiter` middleware.
- **Authentication**: API key or JWT middleware.

### Production
- Docker / Docker-compose.yml files
- Kubernetes manifest / Helm chart
- `golang-migrate` ile migration management
- CI/CD pipeline (GitHub Actions)
