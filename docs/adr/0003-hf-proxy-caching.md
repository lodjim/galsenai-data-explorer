# ADR-0003: Hugging Face proxy with validation, caching, and singleflight

- **Status:** Accepted
- **Date:** 2026-12-19
- **Deciders:** GalsenAI Data Explorer maintainers
- **Related:** GAL-1, GAL-8, GAL-11, GAL-14, GAL-15, GAL-42

## Context

Catalog metadata and data previews originate from Hugging Face: the Hub API, raw README files, and the
`datasets-server` preview API (`/splits`, `/size`, `/first-rows`, `/rows`, `/filter`, `/statistics`). The browser
must not call Hugging Face directly:

- browser CORS and rate limits are outside our control;
- an optional `HF_TOKEN` must remain server-side;
- Hugging Face error shapes differ from our error envelope;
- user-supplied URLs or filter expressions could become SSRF or injection vectors;
- popular dataset rows are requested repeatedly and should not hammer upstream.

## Decision

1. **Server-only client.** `internal/hf` (GAL-8) is the only code allowed to issue requests to Hugging Face.
   Base URLs and allowed hosts are constants/config, never derived from request input. The optional `HF_TOKEN`
   is redacted from logs and error messages.
2. **Catalog-gated routes.** Every `/api/v1/datasets/{namespace}/{name}/...` proxy request first confirms the
   repo exists and is visible in our catalog. `config` and `split` are validated against the stored metadata;
   unknown combinations return 400, not an upstream call.
3. **Bounded reads.** `offset` is non-negative; `length` is capped at 100. `/filter` accepts only a parser-validated
   `where` grammar: allowlisted scalar columns, allowlisted comparison operators joined by `AND`, and literal
   values. SQL keywords, comments, semicolons, unknown columns, and nested expressions are rejected with 400.
   `orderby` is `column ASC|DESC` with the same column allowlist.
4. **No arbitrary URL fetching (SSRF guard).** Media cells are rewritten by the proxy to same-origin
   `/api/v1/datasets/{namespace}/{name}/media?...` URLs. The media handler re-resolves the asset URL from the
   cached upstream row, permits only HTTPS URLs on an allowlist of Hugging Face asset hosts, rejects private IP
   literals, redirects to other hosts, and non-HTTP schemes, and forwards only safe headers plus `Range`. The
   browser never supplies a target URL. Download redirects use only paths stored in `dataset_files`.
5. **Caching.** An in-process TTL cache stores normalized responses keyed by dataset id, revision SHA, endpoint,
   config/split, and normalized query parameters:
   - splits/configs: 15 minutes (or until revision changes)
   - first rows, rows, filter, statistics: 5 minutes for hits; negative/outage responses are not cached as success
   - size: 30 minutes
   - media: streamed with `Cache-Control` and `ETag` passed through where safe, not buffered in memory
   Every entry stores the revision SHA; a catalog sync that observes a new revision invalidates that dataset's
   entries.
6. **Singleflight.** Concurrent identical misses share one upstream call (`singleflight`). Different offsets or
   configs are independent keys. The cache and singleflight are per API process; with multiple API replicas each
   process keeps its own hot cache, which is acceptable for launch scale. If hit ratio or origin load requires
   it, the cache interface can be backed by a shared store without changing handlers.
7. **Resilience.** Upstream requests use a 10-second timeout (configurable), retry only idempotent GETs on 429,
   502, 503, 504, and transient network errors with exponential backoff + jitter and a cap (honoring
   `Retry-After`), and open a per-upstream circuit breaker after repeated failures. An open circuit or exhausted
   retries return `503` with code `hf_unavailable` and a `Retry-After` header, never a stack trace. A 429 from
   upstream is normalized to our 429 envelope with `Retry-After`. Cached catalog data and datasets whose preview
   data is already cached continue to work during an outage; uncached explorer requests show a clear degraded
   state.
8. **Normalization and logging.** Upstream payloads become typed models (features, rows, statistics) in
   `internal/hf`; rows include a stable `row_hash` computed over canonicalized content and the dataset revision.
   Handlers log cache hit/miss, upstream latency, retry count, and circuit state with the request id. Tokens and
   full upstream headers are never logged.

## Consequences

- **Positive:** browser talks only to our origin; filters cannot inject expressions; upstream rate limits are
  absorbed by cache/singleflight; consistent error handling; one place to change when Hugging Face evolves.
- **Negative:** preview data can be up to one TTL stale after an upstream change; media streaming adds API load
  but avoids CORS and leaking tokens; per-process cache means replica-level hit ratio variance.
- **Testing:** fixture-based `httptest` tests cover parsing, cache keys, singleflight, retry/429 handling, the
  circuit breaker, and rejection of SSRF/`where` payloads. No CI test calls live Hugging Face (GAL-8, GAL-11,
  GAL-35).

## References

- [Architecture request flows](../architecture.md#request-flows)
- [ADR-0004: Review and vote data model](0004-review-vote-data-model.md)
