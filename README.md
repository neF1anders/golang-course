# repo-stat

A microservice system that tracks GitHub repositories: you subscribe to repositories through a REST API, and the system keeps collecting their statistics (stars, forks, description, creation date) in the background.

The project is a playground for production patterns in Go: an API gateway with Redis caching and distributed rate limiting, gRPC between services, asynchronous data collection through Kafka, Clean Architecture inside every service and consistent error mapping across all transport boundaries.

**Stack:** Go 1.26, gRPC + Protobuf, Kafka, PostgreSQL (pgx, sqlc, golang-migrate), Redis, Docker Compose, GitHub Actions, golangci-lint, Swagger.

## Architecture

```mermaid
flowchart LR
    client([Client])

    subgraph gateway[API gateway]
        api[api<br/>REST, cache, rate limit]
    end

    redis[(Redis<br/>cache + limiter state)]

    subgraph services[Services]
        subscribe[subscribe<br/>subscriptions]
        processor[processor<br/>repository stats]
        collector[collector<br/>GitHub crawler]
    end

    pg_subs[(PostgreSQL<br/>subscriptions)]
    pg_info[(PostgreSQL<br/>info)]
    kafka{{Kafka}}
    github([GitHub])

    client -- HTTP --> api
    api <--> redis
    api -- gRPC --> subscribe
    api -- gRPC --> processor
    subscribe --> pg_subs
    subscribe -- check repository --> github
    processor --> pg_info
    processor -- collect-commands --> kafka
    kafka -- collect-commands --> collector
    collector -- collect-results --> kafka
    kafka -- collect-results --> processor
    collector -- gRPC: list subscriptions --> subscribe
    collector -- REST API --> github
```

| Service | Role | Talks to |
|---|---|---|
| **api** | Public REST gateway. Validates requests, applies per-client rate limiting, caches repository statistics in Redis, maps domain errors to HTTP responses, exposes Swagger UI. | subscribe, processor (gRPC), Redis |
| **subscribe** | Owns the list of subscriptions. Checks that a repository exists on GitHub before storing it. | PostgreSQL, GitHub |
| **processor** | Owns collected statistics. Serves them over gRPC, asks the collector for a fresh crawl when it has no data, and replaces the stored snapshot atomically when results arrive. | PostgreSQL, Kafka |
| **collector** | Background worker. On a schedule or on command, reads subscriptions, fetches every repository from the GitHub API concurrently and publishes the result. | subscribe (gRPC), GitHub, Kafka |

All gRPC services expose the standard `grpc.health.v1` health check, which the gateway aggregates in `GET /api/ping`.

## Request flows

### Reading statistics

```mermaid
sequenceDiagram
    autonumber
    actor C as Client
    participant A as api
    participant R as Redis
    participant P as processor
    participant K as Kafka
    participant CO as collector

    C->>A: GET /subscriptions/info
    A->>R: token bucket for client IP
    alt limit exceeded
        A-->>C: 429 {"error": "rate limit exceeded"}
    end
    A->>R: GET api:subscriptions:info
    alt cache hit
        A-->>C: 200 cached repositories
    else cache miss
        A->>P: GetSubInfo (gRPC, with deadline)
        P->>P: read snapshot from PostgreSQL
        opt snapshot is empty
            P->>K: collect-commands
            K->>CO: collect_all
            CO->>K: collect-results
            K->>P: replace snapshot in one transaction
            P->>P: poll snapshot until data appears or attempts run out
        end
        P-->>A: repositories
        A->>R: SET with TTL (non-empty results only)
        A-->>C: 200 repositories
    end
```

The collector also runs on a timer (`collect_interval`, 15s by default), so the snapshot stays fresh without client traffic. Data is **eventually consistent**: a new subscription shows up in `/subscriptions/info` after the next collection.

### Subscribing

```mermaid
sequenceDiagram
    autonumber
    actor C as Client
    participant A as api
    participant S as subscribe
    participant G as GitHub
    participant DB as PostgreSQL
    participant R as Redis

    C->>A: POST /subscriptions?owner=golang&repo=go
    A->>A: validate owner and repo
    A->>S: Subscribe (gRPC)
    S->>G: HEAD github.com/golang/go
    alt repository does not exist
        S-->>A: NotFound
        A-->>C: 404 {"error": "repository not found on GitHub"}
    end
    S->>DB: INSERT ... ON CONFLICT DO NOTHING
    alt already subscribed
        S-->>A: AlreadyExists
        A-->>C: 409 {"error": "subscription already exists"}
    end
    S-->>A: OK
    A->>R: DEL api:subscriptions:info
    A-->>C: 200 {"status": "subscribed", ...}
```

## API

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/ping` | Health of downstream services: `{"status": "ok" \| "degraded", "services": [...]}` |
| `GET` | `/subscriptions` | List subscriptions |
| `POST` | `/subscriptions?owner=&repo=` | Subscribe to a repository |
| `DELETE` | `/subscriptions?owner=&repo=` | Unsubscribe (`204`) |
| `GET` | `/subscriptions/info` | Statistics of all subscribed repositories |
| `GET` | `/swagger/` | Swagger UI |

Every error response has the same shape: `{"error": "<message>"}`.

## Error handling

Each service defines its own domain errors. Adapters translate external failures into them, and every transport boundary maps them explicitly instead of parsing strings:

```
GitHub / PostgreSQL / Kafka ──► domain error ──► gRPC status ──► domain error of the caller ──► HTTP status
```

| Situation | Domain error (subscribe) | gRPC code | Gateway HTTP |
|---|---|---|---|
| Missing `owner` or `repo` | `ErrInvalidSlug` | `InvalidArgument` | `400` |
| Repository does not exist on GitHub | `ErrRepositoryNotFound` | `NotFound` | `404` |
| Unsubscribing from an unknown repository | `ErrSubscriptionNotFound` | `NotFound` | `404` |
| Duplicate subscription | `ErrSubscriptionExists` | `AlreadyExists` | `409` |
| GitHub rate limit | `ErrGitHubRateLimited` | `ResourceExhausted` | `503` |
| GitHub, Kafka or a service is down | `ErrGitHubUnavailable`, `ErrCollectorUnavailable` | `Unavailable` | `503` |
| Deadline exceeded | `context.DeadlineExceeded` | `DeadlineExceeded` | `504` |
| Client went away | `context.Canceled` | `Canceled` | nothing is written |
| Anything unexpected | — | `Internal` (details stay in logs) | `502` from upstream, `500` in the gateway |

The shared pieces live in [`platform/grpcerr`](platform/grpcerr): `ToStatus` on the server side and `FromStatus` on the client side, both treating context cancellation and deadlines first.

## Design decisions

- **Clean Architecture.** Every service is split into `domain` (entities, errors, ports), `usecase`, `adapter` (PostgreSQL, gRPC clients, GitHub, Kafka, Redis) and `controller` (gRPC/HTTP handlers, Kafka consumers, scheduler). Dependencies point inwards; wiring happens only in `cmd/app/main.go`.
- **Rate limiting.** A token bucket per client IP, stored in Redis and updated atomically by a Lua script that uses Redis server time, so the limit is shared by all gateway replicas. If Redis is unavailable, the gateway falls back to an in-memory `golang.org/x/time/rate` limiter instead of failing open or rejecting everything. The limiter wraps the whole router, so rejected requests never reach the cache or other services.
- **Caching.** `GET /subscriptions/info` has no parameters and the same answer for every client, so it is cached under one key `api:subscriptions:info` with a TTL from config. Successful subscribe and unsubscribe calls invalidate it. Empty results are not cached because they usually mean the first collection has not finished yet. Redis errors never fail a request: the gateway logs a warning and goes to the processor.
- **Consistency of collected data.** The processor replaces its snapshot with `DELETE` + `INSERT` in a single transaction, so readers never see a half-written table. A malformed Kafka message is logged and skipped and never wipes stored data. The collector publishes only complete results: a repository deleted from GitHub is skipped, any other failure aborts the run.
- **Context and shutdown.** Every outgoing call (gRPC, GitHub, Redis, PostgreSQL, Kafka) carries the request context and a deadline. Services stop on `SIGINT`/`SIGTERM`, drain in-flight gRPC and HTTP requests with a timeout and close their connections.

## Running

Requirements: Docker with Compose, `make`, `curl`.

```bash
make up
```

The gateway listens on `http://localhost:28080`, Swagger UI is at `http://localhost:28080/swagger/`.

```bash
curl -X POST "http://localhost:28080/subscriptions?owner=golang&repo=go"
curl "http://localhost:28080/subscriptions/info"
```

| Command | What it does |
|---|---|
| `make up` / `make down` | Build and start / stop the whole stack |
| `make test` | Start a clean stack, wait until it is ready and run the integration tests in [`tests/`](tests) |
| `make rate-limit-test` | Send a burst of parallel requests to a running stack and expect `429` |
| `make unit` | Unit tests with the race detector and an HTML coverage report |
| `make lint` | protolint, goimports and golangci-lint |
| `make proto` | Regenerate gRPC code |

Configuration lives in `<service>/config/config.yaml`; every value can be overridden with an environment variable (see the `env` tags in `<service>/config/config.go`). The compose file uses a 5s cache TTL and a higher rate limit than the defaults so that the integration tests can poll freely.

## Project layout

```
api/                  REST gateway: cache, rate limiter, HTTP handlers, Swagger docs
subscribe/            subscriptions service + migrations and sqlc queries
processor/            statistics service + migrations and sqlc queries
collector/            GitHub crawler (Kafka consumer + scheduler)
contracts/events/     Kafka message contracts shared by collector and processor
proto/                gRPC definitions and generated code
platform/             shared infrastructure: app runner, config loading, logger,
                      gRPC/HTTP servers, gRPC clients and error mapping, Kafka, PostgreSQL
tests/                black-box integration tests against the running stack
scripts/              rate limit load script
build/Dockerfile      one multi-stage Dockerfile for every service
```
