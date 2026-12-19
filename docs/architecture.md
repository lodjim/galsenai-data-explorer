# Architecture

This document is the working map for the GalsenAI Data Explorer. It is intentionally short and links to the
decisions that lock in details. The HTTP contract lives in [`backend/api/openapi.yaml`](../backend/api/openapi.yaml)
and the frontend's typed client is generated from it.

## System context

```mermaid
flowchart LR
    visitor[Visitor / contributor / moderator]
    subgraph browser[Browser]
        spa[React 19 SPA<br/>Vite build + TanStack Query]
    end
    subgraph origin[Single origin]
        caddy[Caddy<br/>TLS + static + reverse proxy]
        api[Go API<br/>chi + pgx/sqlc]
        worker[Go worker<br/>catalog sync + maintenance]
    end
    pg[(PostgreSQL 16)]
    hf[Hugging Face<br/>Hub API + raw README]
    ds[HF datasets-server<br/>splits, rows, filter, statistics]
    backup[(S3-compatible backup bucket)]

    visitor --> browser
    browser -->|HTTPS: static assets| caddy
    browser -->|/api/v1 JSON, media, redirects| caddy
    caddy -->|/api/* /healthz /readyz| api
    caddy -->|fallback index.html| spa
    api -->|pgx pool| pg
    worker -->|pgx pool, advisory lock| pg
    worker -->|catalog metadata, README| hf
    api -->|preview proxy, SSRF-guarded| ds
    worker -.->|optional media/detail fetch| hf
    pg -.->|nightly pg_dump| backup
```

In local development the Caddy box is replaced by two dev servers: Vite on `:5173` proxies `/api` to the Go
API on `:8080`; Postgres runs in Docker (GAL-6/GAL-7).

## Components

| Component | Responsibility | Ticket boundary |
| --- | --- | --- |
| `frontend/` | Vite + React 19 SPA, typed env config, router shell, error boundary, 404, loading states, generated API client | GAL-3; screens in M1–M3 |
| `backend/cmd/api` | HTTP API: health probes, middleware, JSON helpers; later catalog, proxy, auth, reviews, submissions, admin | GAL-2, GAL-10+ |
| `backend/cmd/worker` | Scheduled catalog sync every 6h under a Postgres advisory lock; nightly quality recompute; cleanup jobs | GAL-9, GAL-23 |
| `backend/api/openapi.yaml` | Source of truth for routes, schemas, errors, auth, pagination | GAL-1 |
| `docs/adr/` | Architecture decision records | GAL-1 |
| `deploy/` | Production/staging deployment assets (reverse proxy, Compose) | GAL-7/GAL-38 |

## Cross-cutting conventions

- **API base path:** `/api/v1`; probes at `/healthz` and `/readyz`. All JSON responses carry `X-Request-ID`.
- **Errors:** `{ "error": { "code", "message", "details"?, "request_id"? } }`. No stack traces or upstream
  bodies reach clients. `429`/`503` include `Retry-After` where meaningful.
- **IDs and time:** UUIDs for entity ids; UTC ISO-8601 timestamps; Hugging Face repos use `namespace/name`.
- **Pagination:** catalog browse uses `page`/`per_page` (max 100) and returns total pages; all other lists use
  `offset`/`limit` and return `total`. Data proxy rows are bounded to 100 rows per call.
- **Auth:** opaque session cookie + per-session CSRF header (ADR-0002). Roles: `user`, `moderator`, `admin`.
- **Logging:** structured JSON via `slog`, request id attached to every log line. Redact tokens/passwords.
- **Security headers:** set by both Caddy and API; CORS only for local Vite in development.

## Request flows

### 1. Catalog sync (worker, GAL-9)

```mermaid
sequenceDiagram
    participant Cron as worker cron (6h) / admin trigger
    participant W as worker
    participant PG as Postgres
    participant HF as Hugging Face Hub API
    W->>PG: pg_try_advisory_lock('catalog-sync')
    alt lock not acquired
        W-->>W: skip run (another worker holds lock)
    else lock acquired
        W->>HF: GET /api/datasets?author=galsenai&full=true
        W->>HF: GET each repo detail + README.md
        loop each repo (partial failures isolated)
            W->>PG: upsert dataset, configs, splits, files, FTS row
            Note over W,PG: changed revision invalidates rows cache via key; quality kept
        end
        W->>PG: hide repos no longer returned (never hard delete)
        W->>PG: persist sync_run stats (added/updated/unchanged/hidden/failed)
    end
```

### 2. Browse and dataset detail (public, GAL-10/GAL-13)

1. Browser requests `/api/v1/datasets?...` through Caddy/Vite proxy.
2. API validates query params, builds a parameterized SQL query (FTS + filter indexes), joins
   `dataset_quality`, and returns `PaginatedDatasets`.
3. Detail request merges catalog metadata with sanitized README HTML, configs/splits/features, files, and
   quality summary. Hidden/removed datasets return 404. With HF unavailable, this read path still works from
   Postgres and marks sync freshness.

### 3. Rows and media proxy (public, GAL-11/GAL-14/GAL-15)

```mermaid
sequenceDiagram
    participant B as Browser
    participant A as Go API
    participant C as TTL cache + singleflight
    participant DS as datasets-server
    B->>A: GET /datasets/ns/name/rows?config&split&offset&length
    A->>A: repo exists & visible? config/split known? offset>=0, 1<=length<=100?
    A->>C: key = repo + revision + config + split + params
    alt cache hit
        C-->>A: normalized rows (with row_hash, media URLs)
    else miss
        A->>C: singleflight do()
        C->>DS: GET /rows (10s timeout, retries w/ Retry-After, breaker)
        DS-->>C: raw rows + features
        C-->>A: normalized rows; store TTL 5m
    end
    A-->>B: DatasetRowsResponse (media url = /api/v1/datasets/.../media?...)
    B->>A: GET /api/v1/datasets/ns/name/media?... (Range)
    A->>A: re-resolve asset from cached row; host allowlist; no user URL accepted
    A->>DS: streaming GET with Range
    A-->>B: 200/206 media bytes
```

On `/filter`, the `where`/`orderby` grammar is parsed and validated against scalar feature columns before any
upstream call. HF 429 or circuit-open failures become our `429`/`503` error envelope; the frontend shows a
degraded retry state.

### 4. Review and vote (authenticated, GAL-21/GAL-23/GAL-24)

```mermaid
sequenceDiagram
    participant R as Reviewer
    participant A as API
    participant PG as Postgres
    R->>A: GET /review/next?dataset&language&kind&count
    A->>PG: select classified datasets, random candidate rows not voted by user for revision
    A->>A: fetch row via proxy/cache, compute row_hash, attach aggregate
    A-->>R: candidates (revision, row_hash, media URL, review_config, quality)
    R->>A: POST /reviews {row ref, revision, row_hash, verdict, tags?, comment?}
    A->>A: auth + verified email + CSRF + rate limit + validation (bad requires tag)
    A->>PG: BEGIN
    A->>PG: lock/validate current revision + row_hash (409 stale_row if mismatch)
    A->>PG: upsert vote ON CONFLICT (user,row,revision)
    A->>PG: recompute row_quality
    A->>PG: update dataset_quality (Wilson lower bound, status precedence)
    A->>PG: append contribution_events (idempotent event_key) + audit if moderation
    A->>PG: COMMIT
    A-->>R: vote + row_quality + dataset_quality
```

Deletion and moderation voiding use the same recompute path in one transaction; the leaderboard reads the
ledger (or its cached projection rebuilt from it). Details: ADR-0004.

### 5. Submission lifecycle (authenticated, GAL-27/GAL-31)

```mermaid
stateDiagram-v2
    [*] --> pending: contributor submits HF URL + metadata + consent
    pending --> changes_requested: admin requests changes (note required)
    changes_requested --> pending: contributor edits + resubmits
    pending --> approved: admin approves (source + optional featured)
    pending --> rejected: admin rejects (reason required)
    pending --> withdrawn: contributor withdraws
    changes_requested --> withdrawn: contributor withdraws
    approved --> [*]: catalog entry published/synced, contributor notified
    rejected --> [*]
    withdrawn --> [*]
```

- Creation validates HF URL shape, fetches repo metadata, rejects private/gated/nonexistent/duplicate repos,
  and stores a metadata snapshot for the admin diff.
- Every transition is server-enforced, appends a timeline event, writes `audit_log` where admin-initiated, and
  triggers exactly one notification email (GAL-33). Rejected/withdrawn submissions never appear publicly.
- Admin approval creates/links a catalog dataset with `source = galsenai | community`, sets visibility/featured
  flags, triggers a detail/sync fetch, and returns the published dataset summary.

### 6. Authentication (GAL-17)

Register/login create a random 32-byte session token, store only its SHA-256 hash, and set an httpOnly cookie.
`SessionInfo` returns the user and per-session CSRF token. Protected mutations require cookie + `X-CSRF-Token`.
Password reset revokes all sessions. See ADR-0002.

## Data ownership and failure modes

- **Postgres is the system of record** for catalog metadata (synced from HF), accounts, sessions, votes,
  submissions, reports, and audit logs. HF is the source of record for dataset files.
- **HF outage:** catalog browse/detail, cached previews, auth, reviews, and submissions continue; uncached
  previews return a clear 503 degraded state with `Retry-After`. Sync marks a failed run and retries next cycle.
- **Postgres outage:** `/readyz` fails; API returns 503 for data routes; `/healthz` remains live so orchestrators
  do not restart-loop on dependency failure.
- **Backup/restore:** nightly `pg_dump` to object storage, 30-day retention, restore drill in staging (GAL-38).

## Security boundaries

| Boundary | Control |
| --- | --- |
| Browser → API | Same-origin cookies, CSRF header on mutations, CSP/HSTS/security headers, input validation |
| API → Hugging Face | Fixed allowlisted hosts, catalog-gated params, `where` allowlist, no user-supplied URLs, timeouts/breaker |
| API → Postgres | Parameterized queries via pgx/sqlc, least-privilege DB user, transactions for vote/aggregate/submission state |
| Public content | Sanitized README/comment Markdown (no raw HTML/scripts); public profiles/leaderboard exclude emails |
| Admin/moderation | Role-gated routes, audit log for every action, destructive actions require confirmation |

## Open questions / follow-ups

- GAL-7/GAL-38 will finalize Compose/Caddy manifests and the exact reverse-proxy header policy.
- GAL-42 will validate cache sizes, singleflight behavior under load, and whether a shared cache is needed.
- GAL-40 will review CSP hashes, dependency scanning, and Argon2id calibration.
