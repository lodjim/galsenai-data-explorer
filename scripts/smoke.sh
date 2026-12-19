#!/usr/bin/env bash
# Smoke-tests a running stack (`make up` or `make dev`): API probes, database
# readiness, error envelopes, admin auth, and the Vite proxy when it is running.
#
#   API_URL       default http://localhost:${API_PORT:-8080}
#   FRONTEND_URL  default http://localhost:${FRONTEND_PORT:-5173}; set to "" to skip
#   WAIT_SECONDS  how long to wait for /readyz (default 60)
set -euo pipefail

API_URL="${API_URL:-http://localhost:${API_PORT:-8080}}"
FRONTEND_URL="${FRONTEND_URL-http://localhost:${FRONTEND_PORT:-5173}}"
WAIT_SECONDS="${WAIT_SECONDS:-60}"

failures=0
pass() { printf '  \033[32mok\033[0m   %s\n' "$1"; }
fail() { printf '  \033[31mFAIL\033[0m %s\n' "$1"; failures=$((failures + 1)); }

# expect_status NAME URL STATUS [BODY_PATTERN]
expect_status() {
  local name="$1" url="$2" want="$3" pattern="${4:-}" body status
  body="$(mktemp)"
  status="$(curl -sS -o "$body" -w '%{http_code}' --max-time 10 "$url" || echo 000)"
  if [[ "$status" != "$want" ]]; then
    fail "$name: GET $url returned $status, want $want"
  elif [[ -n "$pattern" ]] && ! grep -Eq "$pattern" "$body"; then
    fail "$name: body of $url does not match /$pattern/"
  else
    pass "$name"
  fi
  rm -f "$body"
}

echo "Waiting up to ${WAIT_SECONDS}s for ${API_URL}/readyz ..."
deadline=$((SECONDS + WAIT_SECONDS))
until curl -fsS --max-time 3 -o /dev/null "${API_URL}/readyz" 2>/dev/null; do
  if (( SECONDS >= deadline )); then
    echo "API did not become ready in time." >&2
    exit 1
  fi
  sleep 2
done

echo "API (${API_URL})"
expect_status "liveness probe" "${API_URL}/healthz" 200 '"status": ?"ok"'
expect_status "readiness probe includes postgres" "${API_URL}/readyz" 200 'postgres'
expect_status "unknown route returns error envelope" "${API_URL}/api/v1/does-not-exist" 404 '"code": ?"not_found"'
expect_status "admin sync status requires a session" "${API_URL}/api/v1/admin/sync/status" 401 '"error"'

if [[ -n "$FRONTEND_URL" ]]; then
  if curl -fsS --max-time 3 -o /dev/null "$FRONTEND_URL" 2>/dev/null; then
    echo "Frontend (${FRONTEND_URL})"
    expect_status "SPA index is served" "$FRONTEND_URL/" 200 '<div id="root">'
    expect_status "SPA fallback for client routes" "$FRONTEND_URL/datasets" 200 '<div id="root">'
    expect_status "Vite proxies /healthz to the API" "$FRONTEND_URL/healthz" 200 '"status": ?"ok"'
  else
    echo "Frontend not reachable at ${FRONTEND_URL}; skipping SPA checks (start it with 'make dev')."
  fi
fi

if (( failures > 0 )); then
  echo "${failures} smoke check(s) failed." >&2
  exit 1
fi
echo "All smoke checks passed."
