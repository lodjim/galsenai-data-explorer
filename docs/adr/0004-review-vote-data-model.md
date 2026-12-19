# ADR-0004: Review, vote, and quality data model

- **Status:** Accepted
- **Date:** 2026-12-19
- **Deciders:** GalsenAI Data Explorer maintainers
- **Related:** GAL-1, GAL-6, GAL-20, GAL-21, GAL-22, GAL-23, GAL-24, GAL-25

## Context

Community reviewers validate individual rows: listen to audio and check its transcription, or compare a
translation pair, and vote `good`, `bad`, or `unsure` with optional issue tags and a comment. Votes determine
row quality, public dataset badges, disputed rows, and the contributor leaderboard. Regressions here corrupt
quality signals; concurrent votes on the same row and repeat submissions by the same user are normal, not
edge cases. Dataset revisions can change row indices and content, so a vote must be tied to the exact content
the reviewer saw.

## Decision

### Row identity and votes

- A reviewable row is identified by `(dataset_id, config, split, row_idx, revision, row_hash)`.
  `revision` is the Hugging Face dataset revision SHA; `row_hash` is the proxy's SHA-256 of the canonicalized
  row content. A reviewer submits all six fields with the verdict.
- `review_votes` stores `user_id`, dataset/config/split/row_idx, `revision`, `row_hash`, `verdict`
  (`good|bad|unsure`), `issue_tags` (array of allowlisted tags), optional `comment`, `comment_hidden`,
  `voided_at`, `void_reason`, timestamps.
- Uniqueness: `UNIQUE (user_id, dataset_id, config, split, row_idx, revision)`. A repeat `POST /api/v1/reviews`
  updates the existing vote (idempotent upsert) and returns 200 rather than a duplicate-key 500.
- Stale writes: if `revision` or `row_hash` does not match the current catalog/revision content, the API returns
  `409 stale_row` before touching aggregates. A vote is never counted for a different revision than it was cast
  against.
- Issue tags come from a fixed allowlist: `bad_audio`, `wrong_transcription`, `wrong_translation`,
  `wrong_language`, `cut_off`, `noise`, `spelling`, `pii`, `other`. A `bad` verdict requires at least one tag.
  Comments are limited to 1,000 characters and rendered as sanitized Markdown.
- Deleting one's own vote removes the vote row (or, for moderation, `voided_at` is set). In both cases the
  affected aggregates are recomputed in the same transaction. Voided votes are excluded everywhere: quality,
  dispute lists, and leaderboard.

### Aggregates

- **Quorum:** `vote_count = good + bad + unsure` over non-voided votes for the current revision of the row.
- **Row quality** (`row_quality`, keyed by dataset/config/split/row_idx/revision): counts of `good`, `bad`,
  `unsure`, `approval_rate = good / (good + bad)` (null when no decided vote), and `status`.
- **Approval rate** intentionally excludes `unsure`: an unsure reviewer counts toward quorum but does not
  decide whether the content is correct. This is documented in the UI methodology help text.
- **Wilson lower bound:** computed on `good` vs `bad` at 95% confidence and stored on `dataset_quality`; it
  ranks datasets while penalizing low sample sizes. A dataset with no votes has status `unrated` and no score.
- **Dataset status precedence** (evaluated top to bottom; first match wins):
  1. `verified`: `vote_count >= 3` and `approval_rate >= 0.80`.
  2. `disputed`: `vote_count >= 4` and `0.40 <= approval_rate <= 0.60`.
  3. `needs_review`: `vote_count >= 3` and `approval_rate < 0.50` (covers small-sample low approval that did not
     meet the disputed vote threshold).
  4. `unrated`: everything else, including zero votes and low-sample/mixed results. Coverage is always shown next
     to the badge so low-sample status is never presented as certainty.
- **Coverage** is `reviewed_rows / total_rows` for the dataset. `dataset_quality` is joined into catalog queries
  as an optional summary; it stays empty/`unrated` until reviews exist.

### Transaction and recomputation

- `POST /api/v1/reviews` and `DELETE /api/v1/reviews/{id}` run in one Postgres transaction: validate row
  revision/hash, upsert/delete the vote, recompute the affected `row_quality` row, then update the
  `dataset_quality` aggregate. A unique constraint plus row-level lock (or `INSERT ... ON CONFLICT`) makes two
  concurrent votes on the same row serialize safely; tests must cover this (GAL-21/GAL-35).
- A nightly worker job recomputes aggregates from votes to heal any drift. Recompute is idempotent and is also
  used after moderation void actions.
- All moderator/admin actions (void vote, hide comment, suspend/restore user, submission decisions) append to
  `audit_log` in the same transaction as the change.

### Contribution points

- `contribution_events` is an append-only ledger with an `event_key` unique per user and reason
  (e.g. `review:<vote_id>`, `first_review:<row_key>`, `submission:<id>`). Points are always reproducible by
  summing non-voided, non-suspended events.
- Award schedule: `+1` per counted review, `+2` bonus for the first review of a row revision, `+10` per approved
  submission, plus weekly streak bonus. Re-running a recompute or retrying a vote never duplicates points.
- Exclusions: voided votes, votes on stale revisions, suspended users, and events above a daily cap are excluded
  from leaderboards. Public leaderboard rows expose only display name, avatar, and aggregate stats.

### Review classification

- `datasets.review_kind` is auto-classified during sync as `audio_transcription`, `translation`, or `none`, and
  `review_config` JSONB stores the column mapping (`audio_column`, `prompt_column`, `response_column`,
  `label_column`). Manual admin overrides are stored separately and survive subsequent syncs until cleared.
- The review queue (`GET /api/v1/review/next`) excludes rows the caller already voted on for the current revision
  and returns the revision, row hash, features, row data, same-origin media URLs, and existing aggregate.

## Consequences

- **Positive:** votes cannot be double counted; stale content cannot corrupt quality; the methodology is
  explainable and reproducible; moderation actions remain auditable after deletion/voiding; leaderboard points
  can be rebuilt offline.
- **Negative:** quality reads join aggregate tables (small, indexed); schema changes need migration tests; the
  status precedence must be documented in the UI so `unrated` with some votes is understandable.
- **Test obligations:** duplicate vote upsert, concurrent vote on one row, stale revision/hash 409, void/delete
  recomputation, Wilson reference values, classification fixtures for all 9 GalsenAI datasets.

## References

- [ADR-0002: Opaque sessions](0002-opaque-session-auth.md)
- [ADR-0003: HF proxy and caching](0003-hf-proxy-caching.md)
- [OpenAPI review schemas](../../backend/api/openapi.yaml)
