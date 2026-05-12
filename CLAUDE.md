# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Microservices-based XKCD comic search engine written in Go. Part of YADRO Go course. The system uses NATS event bus for real-time index rebuilds when the update service modifies the database, and includes a separate Go frontend service for the public search UI and admin UI.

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

# Run frontend locally against the composed API
cd search-services/frontend
FRONTEND_ADDRESS=:28084 API_BASE_URL=http://localhost:28080 go run .

# Lint all Go modules
make lint

# Install protobuf/gRPC toolchain
make tools

# Generate protobuf code
make proto
```

Uses podman (preferred) or docker, auto-detected.

## Architecture

Five Go services: four backend microservices communicating via gRPC, plus a frontend HTTP service. NATS is used for event-driven index updates and PostgreSQL for persistence.

```
Browser --> frontend (HTTP UI, configurable address; default :8080)
              |--reverse proxy /api/*--> api (REST gateway, :28080)
                                           |--gRPC--> words (:28081)   -- text normalization
                                           |--gRPC--> update (:28082)  -- fetches xkcd.com, stores in DB, publishes NATS events
                                           |--gRPC--> search (:28083)  -- DB search + in-memory index
```

Infrastructure: PostgreSQL 18 (:5432), NATS (:4222), pgAdmin (:18888).

### Key Data Flow

1. `update` fetches comics from xkcd.com, normalizes via `words`, stores in PostgreSQL
2. `update` publishes `{"signal":"update","ids":[...]}` to NATS topic `xkcd.db.updated`
3. `search` subscribes to the topic, incrementally updates in-memory inverted index
4. `api` exposes REST endpoints: `/api/search` (DB) and `/api/isearch` (index)
5. `frontend` serves `/`, `/admin`, `/assets/*`, `/admin-assets/*`, proxies `/api/*`, and stores login tokens in an HttpOnly `api_token` cookie

### Service Structure (shared pattern)

Each service in `search-services/` follows hexagonal/clean architecture:
- `core/` -- domain layer (ports/interfaces, service logic, models)
- `adapters/` -- infrastructure (gRPC, DB, HTTP clients, message broker)
- Proto files are duplicated per service in their own `proto/` directory

### Module Layout

```
search-services/
  api/      -- REST gateway (config, logger, REST/gRPC adapters, middleware chain)
  frontend/ -- Embedded public/admin UI, API reverse proxy, cookie auth, xkcd recommendations
  words/    -- Normalization service (snowball stemming, internal/service/normalize)
  update/   -- Comic fetcher (adapters: xkcd, db/sqlc, broker/NATS, words/gRPC)
  search/   -- Search service (adapters: db/sqlc, index/in-memory, brocker/NATS)
tests/      -- Integration tests (external container, hits api at :28080)
```

Frontend-specific layout:
- `frontend/internal/handlers/` -- routes, reverse proxy, login cookie handling, dynamic recommendations
- `frontend/internal/view/` -- `embed.FS` static files for public and admin pages
- `frontend/internal/config/` -- `FRONTEND_ADDRESS` and `API_BASE_URL`

## Tech Stack

- Go 1.25, gRPC/protobuf, PostgreSQL (pgx/v5 driver)
- sqlc for SQL codegen, golang-migrate for DB migrations
- NATS messaging, VictoriaMetrics for HTTP metrics
- cleanenv for config, golang-jwt for auth, snowball for stemming
- Go `embed` and `net/http/httputil.ReverseProxy` for the frontend service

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
- Frontend is not currently wired into `compose.yaml`; run it manually with `API_BASE_URL=http://localhost:28080` when needed
- Frontend converts successful `POST /api/login` responses into an HttpOnly `api_token` cookie and forwards it to API as `Authorization: Token <token>`
- `GET /assets/search.js` is dynamically generated on each request by replacing `__RECOMMENDATIONS__` with random xkcd recommendations; it uses `Cache-Control: no-store`
