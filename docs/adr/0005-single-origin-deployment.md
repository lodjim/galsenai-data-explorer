# ADR-0005: Single-origin deployment

- **Status:** Accepted
- **Date:** 2026-12-19
- **Deciders:** GalsenAI Data Explorer maintainers
- **Related:** GAL-1, GAL-2, GAL-7, GAL-38, GAL-40, GAL-42

## Context

The platform is a public good maintained by a small volunteer team with a limited budget. We need TLS,
predictable costs, simple rollbacks, and secure cookies without operating a fleet of services. The SPA (Vite
static build) and Go API must appear under one origin so cookies are first-party, CSRF/CORS behavior is simple,
and one certificate covers everything. Public catalog and cached previews should stay available if Hugging
Face is degraded.

## Decision

1. **One public origin, one TLS terminator.** Caddy sits at the edge with automatic HTTPS (Let's Encrypt),
   HSTS, and security headers. It serves the built frontend static files and reverse-proxies `/api/*`,
   `/healthz`, and `/readyz` to the Go API over the private Docker network. Media and download routes are under
   `/api/v1` and therefore also proxied.
2. **Static SPA delivery.** `frontend/dist` is produced in CI and copied into the Caddy image (or a static
   volume). Hashed assets get `Cache-Control: public, max-age=31536000, immutable`; `index.html` is
   `no-cache`. Unknown non-API routes fall back to `index.html` for React Router. API routes never fall back.
3. **Runtime topology.**
   - `caddy`: public ports 80/443, TLS, static assets, reverse proxy.
   - `api`: stateless Go HTTP server (can scale horizontally; sessions live in Postgres).
   - `worker`: catalog sync and scheduled maintenance, one active sync at a time via Postgres advisory lock.
   - `postgres`: managed Postgres in production (or a persistent volume for small self-hosted installs).
   - No Mailpit or dev services in production; SMTP is configured to a production provider.
   Local development uses Vite's `/api` proxy to `http://localhost:8080` and does not require Caddy.
4. **Deploys and migrations.** CI builds versioned, multi-stage images for API and worker, tags them with the
   release version and git SHA, and deploys through the documented release script/CI job. Before switching
   traffic, the deploy runs `goose` migrations as a one-off release step (backward-compatible, expand/contract
   pattern) and waits for `/readyz` on the new API task. Caddy then reloads to the new release. Rollback points
   the proxy back to the previous tagged images; schema rollback is avoided by forward-compatible migrations.
5. **Configuration and secrets.** All configuration comes from environment variables validated at startup
   (`internal/config`). Secrets (`DATABASE_URL` credentials, `HF_TOKEN`, SMTP credentials, session/encryption
   keys) are injected from the platform secret store; none are baked into images or committed. `.env.example`
   documents names only. Rotation and recovery procedures live in the runbook (GAL-43).
6. **Backups.** A nightly job runs `pg_dump` to an S3-compatible bucket (Cloudflare R2 or Backblaze B2) with
   30-day retention. A restore drill is performed in staging before launch and after major schema changes
   (GAL-38, GAL-43). Hugging Face remains the source of truth for dataset files; we store metadata, votes,
   accounts, and audit history.
7. **Security headers and caching.** Caddy sets CSP (no inline scripts except documented hashes), HSTS,
   `X-Content-Type-Options`, `Referrer-Policy`, and `Permissions-Policy`. The API also sets its own headers so
   direct/proxied responses are safe. The API enables credentialed CORS only for the local Vite origin in
   development; production is same-origin and needs no cross-origin allowance.

## Consequences

- **Positive:** one origin and certificate; cookies stay first-party; no CORS in production; one deployable
  artifact; simple rollback; cheap to host; static assets served efficiently.
- **Negative:** Caddy becomes the single ingress (mitigated by managed platform or restart policy); a global CDN
  needs extra configuration later; deployment requires Caddy reload coordination.
- **Out of scope for M0:** actual Caddyfile/Compose production manifests land in GAL-7/GAL-38; this ADR fixes the
  layout and invariants so feature work does not assume separate API/frontend origins.

## Alternatives considered

- **Separate `api.example.org` and `www.example.org`:** requires cross-site cookies (`SameSite=None`), CORS
  credentials on every call, two certificates, and more CSRF risk.
- **Serverless functions per endpoint:** cold starts and connection pooling complicate the Go API/worker model
  and local parity; not worth the operational trade-off at this scale.
- **Kubernetes from day one:** unnecessary operational overhead for launch; Compose on a small VM or a container
  platform is sufficient and can be revisited after GAL-42 capacity data exists.

## References

- [Architecture overview](../architecture.md)
- [ADR-0002: Opaque session authentication](0002-opaque-session-auth.md)
