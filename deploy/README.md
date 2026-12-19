# Deployment

This directory is the home for production and staging deployment assets (Caddy configuration, Compose manifests, and release/runbook scripts). At M0 it documents the deployment shape fixed by [ADR-0005](../docs/adr/0005-single-origin-deployment.md); the concrete manifests land with the deployment tickets.

## Target topology

```text
                 ┌──────────────────────── public :80/:443 ────────────────────────┐
Visitor ────────▶│ Caddy                                                            │
                 │  ├─ /api/*, /healthz, /readyz  ──▶ api   (Go HTTP server)        │
                 │  └─ everything else            ──▶ frontend/dist (SPA fallback) │
                 └──────────────────────────────────────────────────────────────────┘
                       │                                   │
                       ▼                                   ▼
              Postgres 16 (managed)                  worker (Go)
              catalog, auth, votes,               catalog sync every 6h
              submissions, reports, audit         + scheduled maintenance
```

- **One public origin.** The SPA and API are served from the same hostname. Cookies are first-party (`HttpOnly; Secure; SameSite=Lax`), production needs no cross-origin CORS allowance, and one certificate covers everything.
- **Static SPA.** `frontend/dist` is built in CI and copied into the edge image or mounted read-only. Hashed assets are immutable; `index.html` is `no-cache`; non-API unknown paths fall back to `index.html`. Unknown `/api/*` paths never fall back.
- **API.** Stateless Go binary (`backend/Dockerfile`), runs as non-root uid `10001`. Probes: `/healthz` (liveness) and `/readyz` (readiness, returns `503` if a dependency fails). Sessions live in Postgres, so API replicas do not need sticky sessions.
- **Worker.** Single active catalog sync enforced by a Postgres advisory lock. Runs scheduled sync and nightly quality recomputation (later milestones).
- **Database.** Managed Postgres 16 in production. Migrations (goose) run as a release step before traffic switches, using backward-compatible expand/contract changes.
- **Secrets.** Supplied from the platform secret store; never baked into images. Staging and production fail fast unless `DATABASE_URL` and HTTPS `ALLOWED_ORIGINS` are set. Future secrets (`HF_TOKEN`, SMTP credentials, admin bootstrap) follow the same rule.
- **Backups.** Nightly `pg_dump` to an S3-compatible bucket with 30-day retention (Cloudflare R2 or Backblaze B2); restore drill in staging before launch and after major schema changes. Hugging Face remains the source of truth for dataset files.

## Local development equivalent

No Caddy or worker is required for local development:

- Vite dev server on `http://localhost:5173` serves the SPA and proxies `/api`, `/healthz`, and `/readyz` to `http://localhost:8080` (`API_PROXY_TARGET` overrides the target).
- The Go API boots with development defaults and no required environment variables.
- The API's CORS allowance defaults to the Vite origins only in development/test.

## Release expectations (when manifests land)

1. Build and tag versioned API and worker images with the release version and git commit SHA.
2. Run forward-compatible database migrations as a one-off release step.
3. Roll the API, wait for `/readyz` to return `200`, then reload the edge proxy to the new static bundle.
4. Roll back by pointing traffic at the previous tagged images; prefer forward fixes over destructive schema rollbacks.

## Not in M0

- Production `Caddyfile`, Compose/orchestrator manifests, and the CD (release) pipeline (GAL-38). CI and the local Compose stack live at the repository root (`.github/workflows/ci.yml`, `compose.yaml`).
- SMTP provider configuration, secret rotation, and full incident runbook.
- CDN configuration for static assets.
