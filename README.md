# GalsenAI Data Explorer

A shared workspace for open West African language datasets: **discover** data from Hugging Face, **verify** it row by row with community review, and **contribute** new datasets through a transparent moderation flow.

The repository is a monorepo with a Go API, a React SPA, a single OpenAPI 3.1 contract, and architecture decision records. The M0 foundation (contract, backend service scaffold, frontend SPA scaffold) is in place; feature endpoints and screens plug into these seams in the following milestones.

## Repository layout

```text
.
├── backend/                 Go 1.24 API module
│   ├── api/openapi.yaml     Source of truth for the HTTP contract
│   ├── cmd/api/             API server entrypoint
│   ├── cmd/worker/          Catalog sync worker entrypoint
│   ├── migrations/          goose SQL migrations (PostgreSQL 16)
│   ├── db/queries/          sqlc query files; db/seed.sql local sample data
│   ├── internal/            config, httpapi, health, logging, generated db code
│   ├── Dockerfile           api, worker, and migrate image targets
│   └── Makefile             build/test/lint, migrate-*, seed, sqlc, tools
├── frontend/                Vite 7 + React 19 + TypeScript strict SPA
│   ├── src/api/             Generated OpenAPI types + typed openapi-fetch client
│   ├── src/app/             Router, providers, query client, error boundaries
│   ├── src/components/      Layout, UI primitives, shared states
│   ├── src/features/        Feature pages and query hooks
│   └── src/config/          Validated build-time environment config
├── deploy/                  Single-origin deployment notes and future manifests
├── scripts/smoke.sh         Stack smoke test used by `make e2e` and CI
├── compose.yaml             Local dev stack (Postgres, migrate, API, worker, SPA, Mailpit)
├── Makefile                 Root task runner (`make help`)
├── .github/workflows/       CI pipeline
└── docs/
    ├── architecture.md      Deep-dive architecture and request-flow diagrams
    ├── data-model.md        ER diagram, tables, constraints, indexes, seed, sqlc workflow
    └── adr/                 Architecture decision records (ADR-0001 … ADR-0005)
```

## Architecture

```mermaid
flowchart LR
    visitor[Visitor / contributor / moderator]
    subgraph browser[Browser]
        spa[React 19 SPA<br/>Vite build + TanStack Query]
    end
    subgraph origin[Single origin]
        caddy[Caddy<br/>TLS + static assets + reverse proxy]
        api[Go API<br/>chi + pgx/sqlc]
        worker[Go worker<br/>catalog sync + maintenance]
    end
    pg[(PostgreSQL 16)]
    hf[Hugging Face<br/>Hub API + READMEs]
    ds[HF datasets-server<br/>splits, rows, filter, stats]
    backup[(S3-compatible backups)]

    visitor --> browser
    browser -->|HTTPS: static assets| caddy
    browser -->|/api/v1 JSON, media, redirects| caddy
    caddy -->|/api/* /healthz /readyz| api
    caddy -->|SPA fallback| spa
    api -->|pgx pool| pg
    worker -->|advisory lock + pgx| pg
    worker -->|6-hourly metadata sync| hf
    api -->|SSRF-guarded proxy + cache| ds
    pg -.->|nightly pg_dump| backup
```

In local development, Vite on `:5173` serves the SPA and proxies `/api`, `/healthz`, and `/readyz` to the Go API on `:8080`, so the browser still talks to one origin. See [docs/architecture.md](docs/architecture.md) for the component breakdown and security boundaries.

### Request flows

- **Catalog browse (`GET /api/v1/datasets`)** — the SPA calls the typed client; the API validates filters, queries Postgres (catalog metadata joined with `dataset_quality`), and returns a `PaginatedDatasets` payload using `page` / `per_page`. The public read path keeps working from Postgres when Hugging Face is unavailable.
- **Dataset workspace** — `GET /api/v1/datasets/{namespace}/{name}` merges catalog metadata, sanitized README HTML, configs/splits/features, files, and the quality summary. A background worker refreshes the metadata every six hours behind a Postgres advisory lock ([ADR-0001](docs/adr/0001-go-stack.md)).
- **Rows and media proxy** — `GET /api/v1/datasets/{namespace}/{name}/rows` validates the catalog entry and bounded pagination (`length <= 100`), then checks a TTL cache keyed by dataset revision and normalized query parameters. Misses share one upstream call via singleflight; `/media` re-resolves asset URLs from cached rows, enforces a host allowlist, and streams bytes with `Range` support. Upstream failures return `429`/`503` error envelopes with `Retry-After` ([ADR-0003](docs/adr/0003-hf-proxy-caching.md)).
- **Review and vote** — after authentication, `GET /api/v1/review/next` returns candidate rows with revision, `row_hash`, and media URLs. `POST /api/v1/reviews` verifies the current revision/hash (stale rows return `409`), upserts one vote per user/row/revision, recomputes row and dataset quality aggregates (Wilson lower bound, status precedence), and records contribution events in the same Postgres transaction ([ADR-0004](docs/adr/0004-review-vote-data-model.md)).
- **Authentication** — register/login issue an opaque 32-byte token in an `HttpOnly; Secure; SameSite=Lax` cookie while only its SHA-256 hash is stored. Session responses include a per-session CSRF token sent as `X-CSRF-Token` on state-changing requests. Password reset revokes all sessions ([ADR-0002](docs/adr/0002-opaque-session-auth.md)).
- **Dataset submission** — `POST /api/v1/submissions` snapshots public Hugging Face metadata; admins request changes, approve, or reject with a required note. Contributors can edit and resubmit `changes_requested` submissions or withdraw their own pending ones. Every admin transition is written to the audit log. Full sequence diagrams are in [docs/architecture.md#request-flows](docs/architecture.md#request-flows).

## Quick start

**Prerequisites:** Docker Engine 24+ with the Compose v2 plugin, GNU `make`, and `git`. That is all the Docker workflow needs. Running the services on the host or running the linters also needs Go 1.24+ (1.26+ to install the pinned `goose`/`sqlc`), Node.js 22+ with npm 10+, and `golangci-lint` v2.

### Fresh clone to a running app (Docker)

```bash
git clone <repo-url> galsenai-data-explorer && cd galsenai-data-explorer
make setup   # optional: copies .env.example files; every value has a working default
make dev     # Postgres -> migrations -> API + worker + Vite SPA + Mailpit
make seed    # deterministic sample admin, datasets, reviews, submissions
make e2e     # smoke-test the running stack
```

| Service                | URL                             | Notes                                                                     |
| ---------------------- | ------------------------------- | ------------------------------------------------------------------------- |
| SPA (Vite, hot reload) | <http://localhost:5173>         | Bind-mounts `frontend/`; proxies `/api`, `/healthz`, `/readyz` to the API |
| API                    | <http://localhost:8080/healthz> | `/readyz` also checks Postgres                                            |
| Mailpit                | <http://localhost:8025>         | SMTP on `localhost:1025` for upcoming email features                      |
| PostgreSQL 16          | `localhost:5432`                | `galsenai` / `galsenai`, database `galsenai`; `make psql` opens a shell   |

The first `make dev` builds the Go images and installs npm packages in the container. On a typical connection it takes a few minutes; later starts take seconds. If any of these ports are already in use, change `POSTGRES_PORT`, `API_PORT`, `FRONTEND_PORT`, `MAILPIT_SMTP_PORT`, or `MAILPIT_UI_PORT` in the root `.env`.

The worker starts with `SYNC_RUN_ON_START=false`, so a dev stack makes no Hugging Face calls until the six-hourly schedule fires. Set `SYNC_RUN_ON_START=true` (and optionally `HF_TOKEN`) in `.env` and rerun `make dev` to import the live GalsenAI catalog right away.

`make down` stops the stack and keeps the database; `make reset` also deletes the database and the container's `node_modules` and npm cache volumes. `make up` starts everything except the SPA so you can run `npm run dev` on the host instead.

### Make targets

Run `make help` for the full list. The main ones:

| Target                                              | What it does                                                                                  |
| --------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| `make dev` / `make up` / `make down` / `make reset` | Start the full stack / start without the SPA / stop / stop and delete volumes                 |
| `make logs SERVICE=api`, `make ps`                  | Follow logs, show status                                                                      |
| `make migrate`, `make migrate-status`               | Run goose migrations against the Compose database (in a container)                            |
| `make seed`, `make psql`                            | Migrate and load `backend/db/seed.sql`; open a psql shell                                     |
| `make test`                                         | Go tests with `-race` and Vitest (Postgres-backed Go tests skip)                              |
| `make test-integration`                             | Go tests including the Postgres integration tests, against the Compose database               |
| `make lint`                                         | golangci-lint, sqlc drift check, ESLint, `tsc`, Prettier, OpenAPI validation                  |
| `make build` / `make docker-build`                  | Go binaries + production SPA / `api`, `worker`, `migrate` images                              |
| `make e2e`                                          | Smoke test (`scripts/smoke.sh`) against the running stack; browser E2E tests land with GAL-37 |
| `make ci`                                           | The CI checks, run locally                                                                    |

### Running services on the host

The Compose Postgres works for host processes too. Copy `backend/.env.example` for the full variable list. Configuration is read from the process environment, and `.env` files are not loaded automatically.

```bash
make up                                      # or any PostgreSQL 16 with the URL below
cd backend
export DATABASE_URL=postgres://galsenai:galsenai@localhost:5432/galsenai?sslmode=disable
make tools migrate-up seed                   # pinned goose/sqlc into bin/tools; seed needs psql
go run ./cmd/api                             # :8080 (stop the Compose api first)
make run-worker                              # catalog sync worker

cd ../frontend && npm install && npm run dev # :5173, proxies to API_PROXY_TARGET (default :8080)
```

Useful database targets in `backend/`: `make migrate-down` (roll back the most recent migration), `make migrate-reset` (roll back all migrations), and `make sqlc` (regenerate typed Go queries from `db/queries/*.sql`). See [`docs/data-model.md`](docs/data-model.md) for the ER diagram, constraints, indexes, seed credentials, and query workflow.

## Continuous integration

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) runs on every pull request and on pushes to `main`. A new push to the same branch or PR cancels the run in progress. Go modules, npm packages, golangci-lint, and Docker layers are cached. No job reads repository or production secrets; the integration tests use a throwaway Postgres service container.

| Job      | Checks                                                                                                                                              |
| -------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| Backend  | `go mod tidy` drift, golangci-lint, `sqlc diff`, `go test -race` with Postgres integration tests and coverage summary, binary build                 |
| Frontend | `npm ci`, ESLint, `tsc -b`, Prettier, Redocly OpenAPI lint, generated-types drift, Vitest with coverage, production build (uploaded as an artifact) |
| Docker   | `compose.yaml` validation, `api`/`worker`/`migrate` image builds, then boots the stack and runs `scripts/smoke.sh` and the seed                     |

## API contract and typed client

[`backend/api/openapi.yaml`](backend/api/openapi.yaml) is the source of truth for the HTTP API and covers catalog, proxy (splits, size, first rows, rows, filter, statistics, media, download), auth, reviews, reports, submissions, moderation/admin, sync, and audit log endpoints.

Conventions:

- **Base path:** `/api/v1`; probes live at `/healthz` and `/readyz`.
- **Errors:** `{ "error": { "code", "message", "details"?, "request_id"? } }`; responses also include `X-Request-ID`.
- **Pagination:** catalog browsing uses `page` / `per_page`; all other lists use `offset` / `limit`; dataset row reads are capped at 100 rows.
- **Identifiers and time:** UUID entity IDs and UTC ISO-8601 timestamps.
- **Security:** opaque session cookie plus `X-CSRF-Token` for mutations; roles are `user`, `moderator`, and `admin`.

Regenerate the typed frontend client whenever the contract changes:

```bash
cd frontend
npm run api:validate   # Redocly lint of ../backend/api/openapi.yaml
npm run api:generate   # writes src/api/schema.d.ts from the OpenAPI spec
```

The hand-written wrapper in [`frontend/src/api/client.ts`](frontend/src/api/client.ts) adds `X-Request-ID` and CSRF headers, sends credentials, and normalizes error envelopes into `ApiError`.

## Backend

The API uses Go 1.24, [`chi`](https://github.com/go-chi/chi) v5, structured JSON logging via `log/slog`, request IDs, panic recovery, security headers, and CORS limited to configured origins. Configuration is loaded from process environment variables (a `.env` file is not read automatically).

| Variable                                 | Default                              | Notes                                                                                                         |
| ---------------------------------------- | ------------------------------------ | ------------------------------------------------------------------------------------------------------------- |
| `APP_ENV`                                | `development`                        | `development`, `test`, `staging`, or `production`                                                             |
| `HTTP_ADDR`                              | `:8080`                              | Validated host:port                                                                                           |
| `DATABASE_URL`                           | —                                    | Optional in development/test; **required** in staging/production; must be a Postgres URL with a database name |
| `ALLOWED_ORIGINS`                        | Vite local origins                   | Comma-separated exact origins; **required** and HTTPS-only in staging/production; wildcards rejected          |
| `LOG_LEVEL`                              | `info`                               | `debug`, `info`, `warn`, `error`                                                                              |
| `HTTP_*_TIMEOUT`                         | `5s` / `15s` / `30s` / `60s` / `15s` | Read header, read, write, idle, and graceful shutdown durations                                               |
| `HF_TOKEN`                               | —                                    | Optional Hugging Face read token; server-side only and redacted from logs                                     |
| `HF_TIMEOUT`                             | `10s`                                | Per-request Hugging Face timeout (retries with backoff and `Retry-After`)                                     |
| `HF_HUB_BASE_URL` / `HF_SERVER_BASE_URL` | Hugging Face defaults                | Override only for tests or mirrors                                                                            |
| `SYNC_INTERVAL`                          | `6h`                                 | Worker catalog sync interval                                                                                  |
| `SYNC_RUN_ON_START`                      | `true`                               | Worker syncs immediately on start (the Compose stack defaults to `false`)                                     |
| `TEST_DATABASE_URL`                      | —                                    | Enables Postgres integration tests; each test creates and drops its own database                              |

```bash
cd backend
make test          # go test -race -count=1 ./...
make test-integration  # same, with TEST_DATABASE_URL (Postgres integration tests)
make lint          # golangci-lint run ./...
make build         # bin/galsenai-data-explorer-api and bin/galsenai-data-explorer-worker
make run           # go run ./cmd/api
make run-worker    # go run ./cmd/worker (needs DATABASE_URL)
make migrate-up    # apply goose migrations (DATABASE_URL overridable)
make migrate-down  # roll back one migration; make migrate-reset rolls back all
make seed          # load db/seed.sql (idempotent)
make sqlc          # regenerate internal/db from db/queries + migrations
make sqlc-check    # fail if generated code is stale (sqlc diff)
make tools         # install pinned goose and sqlc into bin/tools
make docker-build  # api, worker, and migrate images; run as non-root uid 10001
```

To try the container locally with development defaults:

```bash
docker run --rm -p 8080:8080 -e APP_ENV=development galsenai-data-explorer-api:<version>
```

The `api` and `worker` images default to `APP_ENV=production`, so production runs must supply `DATABASE_URL` (and `ALLOWED_ORIGINS` for the API) from the platform secret store. The `migrate` image runs `goose up` against `GOOSE_DBSTRING`. Graceful shutdown drains in-flight requests for `HTTP_SHUTDOWN_TIMEOUT`.

## Frontend

The SPA uses Vite 7, React 19, TypeScript strict mode, React Router v7, TanStack Query v5, Tailwind CSS v4, shadcn/ui primitives built on Radix, Lucide icons, and Sonner toasts. See [`frontend/README.md`](frontend/README.md) for the detailed folder structure and conventions.

| Script                                      | Purpose                                                         |
| ------------------------------------------- | --------------------------------------------------------------- |
| `npm run dev`                               | Start Vite on `:5173` with API proxy                            |
| `npm run build`                             | Type-check and build the production bundle into `dist/`         |
| `npm run lint`                              | ESLint with zero warnings allowed (including `no-explicit-any`) |
| `npm test` / `test:watch` / `test:coverage` | Vitest + Testing Library (jsdom) unit and component tests       |
| `npm run typecheck`                         | TypeScript project references check                             |
| `npm run format` / `format:check`           | Prettier with Tailwind class sorting                            |
| `npm run api:validate`                      | Validate `backend/api/openapi.yaml` with Redocly                |
| `npm run api:generate`                      | Regenerate `src/api/schema.d.ts` with `openapi-typescript`      |

## Architecture decision records

| ADR                                                   | Decision                                                       |
| ----------------------------------------------------- | -------------------------------------------------------------- |
| [ADR-0001](docs/adr/0001-go-stack.md)                 | Go stack: chi, pgx/sqlc, goose                                 |
| [ADR-0002](docs/adr/0002-opaque-session-auth.md)      | Opaque server-side sessions and CSRF handling                  |
| [ADR-0003](docs/adr/0003-hf-proxy-caching.md)         | Hugging Face proxy with validation, caching, and singleflight  |
| [ADR-0004](docs/adr/0004-review-vote-data-model.md)   | Review, vote, aggregate quality, and contribution points model |
| [ADR-0005](docs/adr/0005-single-origin-deployment.md) | Single-origin deployment behind Caddy                          |

## Deployment

Production runs the SPA and API behind one TLS-terminating reverse proxy with `/api/*`, `/healthz`, and `/readyz` routed to the Go API and static asset fallback to `index.html`. The topology, rollout expectations, and M0 scope are documented in [`deploy/README.md`](deploy/README.md) and [ADR-0005](docs/adr/0005-single-origin-deployment.md); the root `compose.yaml` is the local development stack only; production Caddy/Compose manifests land with GAL-38.
