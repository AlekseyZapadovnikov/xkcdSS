# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Microservices-based XKCD comic search engine written in Go. Part of YADRO Go course (task 8). The task added NATS event bus for real-time index rebuilds when the update service modifies the database.

## Commands

```bash
# Full test cycle (clean -> up -> sleep 10s -> run tests -> clean)
make test

# Start/stop all services
make up
make down
make clean          # stop + remove volumes

# Run integration tests (services must be running)
make run-tests

# Lint all Go modules
make lint

# Install protobuf/gRPC toolchain
make tools

# Generate protobuf code
make proto
```

Uses podman (preferred) or docker, auto-detected.

## Architecture

Four Go microservices communicating via gRPC, with NATS for event-driven index updates and PostgreSQL for persistence.

```
User --> api (REST gateway, :28080)
          |--gRPC--> words (:28081)     -- text normalization (stemming, stop-words)
          |--gRPC--> update (:28082)    -- fetches xkcd.com, stores in DB, publishes NATS events
          |--gRPC--> search (:28083)    -- DB search + in-memory inverted index (subscribes to NATS)
```

Infrastructure: PostgreSQL 18 (:5432), NATS (:4222), pgAdmin (:18888).

### Key Data Flow

1. `update` fetches comics from xkcd.com, normalizes via `words`, stores in PostgreSQL
2. `update` publishes `{"signal":"update","ids":[...]}` to NATS topic `xkcd.db.updated`
3. `search` subscribes to the topic, incrementally updates in-memory inverted index
4. `api` exposes REST endpoints: `/api/search` (DB) and `/api/isearch` (index)

### Service Structure (shared pattern)

Each service in `search-services/` follows hexagonal/clean architecture:
- `core/` -- domain layer (ports/interfaces, service logic, models)
- `adapters/` -- infrastructure (gRPC, DB, HTTP clients, message broker)
- Proto files are duplicated per service in their own `proto/` directory

### Module Layout

```
search-services/
  api/      -- REST gateway (config, logger, REST/gRPC adapters, middleware chain)
  words/    -- Normalization service (snowball stemming, internal/service/normalize)
  update/   -- Comic fetcher (adapters: xkcd, db/sqlc, broker/NATS, words/gRPC)
  search/   -- Search service (adapters: db/sqlc, index/in-memory, brocker/NATS)
tests/      -- Integration tests (external container, hits api at :28080)
```

## Tech Stack

- Go 1.25, gRPC/protobuf, PostgreSQL (pgx/v5 driver)
- sqlc for SQL codegen, golang-migrate for DB migrations
- NATS messaging, VictoriaMetrics for HTTP metrics
- cleanenv for config, golang-jwt for auth, snowball for stemming

## Testing

Integration tests only, in `tests/` directory. No unit tests within services.
Tests run with `go test -race -v ./...` against `http://localhost:28080`.

Test files: `common_test.go` (ping/preflight), `search_test.go`, `update_test.go`, `middleware_test.go`.

## Database Schema

```sql
CREATE TABLE comics (
    id    int PRIMARY KEY,
    url   text NOT NULL,
    words text[] NOT NULL DEFAULT '{}'
);
```

## Notable Details

- Package `search/adapters/brocker` has a typo (should be `broker`) -- avoid "fixing" this without coordination as it's widely referenced
- Proto files are duplicated across services, not shared from a common directory
- `update` service config uses `MustLoad()` (panics), others use `-config` flag pattern
- API middleware chain: Timeout -> Logging -> Metrics -> Concurrency/RateLimit -> JWT Auth
- Protected endpoints require JWT: `POST /api/db/update`, `DELETE /api/db`