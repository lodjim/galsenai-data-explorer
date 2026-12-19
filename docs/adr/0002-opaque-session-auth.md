# ADR-0002: Opaque server-side sessions for authentication

- **Status:** Accepted
- **Date:** 2026-12-19
- **Deciders:** GalsenAI Data Explorer maintainers
- **Related:** GAL-1, GAL-17, GAL-26, GAL-40

## Context

Voting and dataset submissions require accountable accounts. The frontend is a static SPA served from the same
origin as the API. We need login, logout (including revocation after password reset), roles, CSRF protection, and
a low abuse surface without storing credentials or bearer tokens in JavaScript-accessible storage. A contributor
may use a shared or mid-range phone, so session handling must degrade gracefully and survive refreshes.

## Decision

1. **Credentials:** email + password. Passwords are hashed with Argon2id using a per-user random salt and
   parameters calibrated on deployment hardware (minimum: 64 MiB memory, 3 iterations, 2 lanes; revisit in
   GAL-40). Passwords and hashes are never logged. Password reset and email-verification tokens are random,
   single-use, hashed at rest, and time-limited.
2. **Session token:** on register/login, generate 32 random bytes from `crypto/rand`, encode as base64url, and
   send it as an opaque token. Only `SHA-256(token)` is stored in `sessions`; the raw token is never persisted or
   logged.
3. **Transport:** the token travels only in the `galsenai_session` cookie:
   `HttpOnly; Secure; SameSite=Lax; Path=/` (`Secure` may be omitted only when explicitly running local HTTP
   development). It is not readable by JavaScript and is never placed in `localStorage`, `sessionStorage`, a URL,
   or a response body.
4. **Lifetime and rotation:** an absolute 30-day expiry is stored with the session. `POST /api/v1/auth/refresh`
   rotates the token and invalidates the previous hash. Logout revokes the current session; password reset
   revokes all sessions for that user. A scheduled cleanup deletes expired/revoked rows.
5. **CSRF:** every session has a second random token (the CSRF token) returned only in `SessionInfo`
   (`/auth/*`, `/me`) and held in frontend memory. Every state-changing request authenticated by cookie
   (`POST`, `PUT`, `PATCH`, `DELETE`, except the public auth endpoints) must send `X-CSRF-Token`. The server
   compares its hash in constant time, and also rejects cross-site `Origin` values that are not allowlisted.
   `SameSite=Lax` is defense in depth, not the only control.
6. **Authorization:** roles are `user`, `moderator`, `admin`, checked by middleware from the database session
   on every request. Emails are verified before voting or submitting. Admin bootstrap is controlled by
   `ADMIN_EMAILS` and is audited.
7. **API behavior:** unauthenticated requests return 401; authenticated requests without permission return 403;
   CSRF failures return 403 with code `csrf_invalid`. Login and password-reset requests return generic messages
   to prevent account enumeration.

## Consequences

- **Positive:** sessions can be revoked immediately (password reset, suspension, logout everywhere); cookies are
  inaccessible to XSS; no JWT signing-key rotation or token parsing bugs; CSRF is explicitly handled.
- **Negative:** every authenticated request performs a session lookup (indexed primary key, negligible at our
  scale); horizontally scaled deployments share the same Postgres, so no sticky sessions are required.
- **Operational:** cookie flags require HTTPS in staging/production (terminated at Caddy). Running the API on a
  different origin from the SPA would require CORS credentials configuration and cookie `SameSite=None`; the
  single-origin deployment (ADR-0005) avoids that.

## Rejected alternatives

- **JWT in `localStorage`:** exposed to XSS and cannot be revoked before expiry without a denylist.
- **Signed stateless cookies:** same revocation problem and key-management overhead for little benefit.
- **Server-rendered session forms with no JSON API:** incompatible with the SPA explorer and mobile UX.

## References

- [OpenAPI security schemes](../../backend/api/openapi.yaml)
- [ADR-0005: Single-origin deployment](0005-single-origin-deployment.md)
