# Sprint 1 - Foundation Detail Documentation

This document describes in detail the architectural foundation and code components implemented in **Sprint 1 — Foundation**.

---

## 1. Directory Structure Scaffolding

We configured the standard Go modular monolith directory layout:
* **`cmd/server/main.go`**: The entrypoint of the application. Responsible for loading configs, connecting databases, registering routers, and managing graceful shutdown.
* **`internal/platform/`**: Houses all shared components that act as boundaries to external systems (DB client, Redis connection, configuration reader, middleware, logger, router).
* **`internal/core/`**: Bounded business contexts representing the **Base Module** (common assets, models, and interfaces).
* **`pkg/`**: Low-level utility helpers that are decoupled from POS-specific business logic (JSON API envelopes, UUIDv7 utility).

---

## 2. Infrastructure Setup & Development Tools

* **[docker-compose.yml](file:///Users/aselahemantha/GolandProjects/posSystem/docker-compose.yml)**:
  Runs local instances of PostgreSQL (port `5432`) and Redis (port `6379`) utilizing Alpine-based images for a lightweight footprint.
* **[Makefile](file:///Users/aselahemantha/GolandProjects/posSystem/Makefile)**:
  Provides quick commands for developer ergonomics:
  * `make docker-up` / `make docker-down`: Controls database and Redis runtime lifecycles.
  * `make dev`: Launches local docker instances and starts the API server locally with reload capability.
  * `make test`: Run Go tests.
  * `make deps`: Resolves dependency imports.

---

## 3. Platform Configurations and Utilities

### Config Loader (`internal/platform/config`)
Uses `github.com/spf13/viper` to load configuration items in a specific order:
1. System environment variables (e.g. `DB_HOST`).
2. Local `.env` file (copied from [.env.example](file:///Users/aselahemantha/GolandProjects/posSystem/.env.example)).
This matches AWS deployment where configurations are injected directly via environment variables.

### Structured Logging (`internal/platform/logger`)
Uses `github.com/rs/zerolog` for fast JSON logging. In development mode (`APP_ENV=development`), it overrides standard output using a console colorizer for ease of debugging. In production, logs are standard raw JSON to be easily captured by AWS CloudWatch.

### GORM & Postgres Client (`internal/platform/database`)
Uses `gorm.io/driver/postgres` to initialize connection pools.
* Configures sensible defaults for DB parameters: max open connections (`100`), max idle connections (`10`), connection max lifetime (`1h`).
* Implements ping checks during initialization to prevent half-connected system launches.

### Cache Client (`internal/platform/cache`)
Establishes a connection to the Redis instances via `go-redis`. Used to store API rate-limiting trackers and cache query parameters.

---

## 4. API Envelopes & Response Standard

All API endpoints return standard wrappers to enable predictable consumption by the frontend client:

### Success Wrapper (`pkg/response`)
```json
{
  "success": true,
  "data": { ... },
  "meta": { "page": 1, "total": 150 },
  "error": null
}
```

### Error Wrapper (`pkg/apierror`)
```json
{
  "success": false,
  "data": null,
  "meta": null,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Validation failed",
    "details": {
      "email": "must be a valid email format"
    }
  }
}
```

---

## 5. Bounded Common Models & UUIDv7

* **UUIDv7 (`pkg/uuidv7`)**:
  Offline syncing POS requires UUIDs generated client-side to ensure uniqueness without server synchronization. We use time-ordered UUIDv7 via `github.com/google/uuid`, enabling Postgres index-friendly B-tree ordering.
* **Base Model (`internal/core/common`)**:
  Every entity saved in the system inherits GORM options:
  * `ID`: Primary key, auto-generated UUIDv7 if empty.
  * `StoreID`: Scopes records to individual branches.
  * `CreatedAt` / `UpdatedAt`: Track record age.
  * `DeletedAt`: Soft delete tracking to preserve offline sync references.
  * `SyncVersion`: Incremental counter used by the delta push/pull endpoints to determine synchronization differences.
  * `ClientID`: Maps which local terminal generated the action.

---

## 6. Routing & Middleware Layer

Configured in `internal/platform/router` and `internal/platform/middleware`:
* **CORS**: Opens allowed routes and maps headers supporting multi-origin clients.
* **RequestID**: Automatically generates tracking trace IDs to map request lifecycles.
* **RequestLogger**: Custom middleware measuring route latencies and outputting them via the structured logger.
* **Health Endpoint**: Exposes `/health` mapping active system parameters.
