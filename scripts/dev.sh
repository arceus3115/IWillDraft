#!/usr/bin/env bash
# Launches both the Go analytics backend and Next.js frontend in one terminal.
# Loads .env automatically, waits for backend readiness, and shuts down cleanly on Ctrl+C.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/env.sh
source "${SCRIPT_DIR}/env.sh"

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" ]]; then
  cat <<'EOF'
Usage: ./scripts/dev.sh

Starts the Go analytics backend and Next.js dev server together using .env
(with shell environment variables taking precedence). Press Ctrl+C to stop both.
EOF
  exit 0
fi

iwilldraft_check_commands go node npm zstd
iwilldraft_validate_data_dir "$STL_DATA_DIR"

NEXT_BIN="${IWILLDRAFT_ROOT}/node_modules/.bin/next"
if [[ ! -x "$NEXT_BIN" ]]; then
  printf 'Error: frontend dependencies are not installed (%s not found).\n' "$NEXT_BIN" >&2
  printf 'Run ./scripts/setup.sh (or npm install) first.\n' >&2
  exit 1
fi

BACKEND_BIN="$(mktemp "${TMPDIR:-/tmp}/iwilldraft-api.XXXXXX")"
BACKEND_PID=""
FRONTEND_PID=""
STOPPING=0

stop_process() {
  local pid="$1"
  if [[ -z "$pid" ]] || ! kill -0 "$pid" 2>/dev/null; then
    return 0
  fi
  kill -TERM "$pid" 2>/dev/null || true
  local i=0
  while kill -0 "$pid" 2>/dev/null && [[ $i -lt 25 ]]; do
    sleep 0.2
    i=$((i + 1))
  done
  if kill -0 "$pid" 2>/dev/null; then
    kill -KILL "$pid" 2>/dev/null || true
  fi
  wait "$pid" 2>/dev/null || true
}

cleanup() {
  trap - EXIT INT TERM
  stop_process "$FRONTEND_PID"
  stop_process "$BACKEND_PID"
  rm -f "$BACKEND_BIN"
}

on_signal() {
  STOPPING=1
  printf '\n[dev] Shutting down backend and frontend...\n'
  cleanup
  exit 0
}

trap cleanup EXIT
trap on_signal INT TERM

wait_for_backend() {
  local health_url="http://${HOST}:${PORT}/api/health"
  local attempts=120
  local i=0

  while [[ $i -lt $attempts ]]; do
    if ! kill -0 "$BACKEND_PID" 2>/dev/null; then
      printf 'Error: Go backend exited before becoming ready.\n' >&2
      return 1
    fi

    if node -e '
      const url = process.argv[1];
      fetch(url, { signal: AbortSignal.timeout(1000) })
        .then((res) => process.exit(res.ok ? 0 : 1))
        .catch(() => process.exit(1));
    ' "$health_url" >/dev/null 2>&1; then
      return 0
    fi

    sleep 0.25
    i=$((i + 1))
  done

  printf 'Error: timed out waiting for Go backend at %s\n' "$health_url" >&2
  return 1
}

printf '[dev] Building Go analytics backend...\n'
(cd "${IWILLDRAFT_ROOT}/backend" && GOWORK=off go build -o "$BACKEND_BIN" ./cmd/iwilldraft-api)

printf '[dev] Starting Go analytics backend on http://%s:%s...\n' "$HOST" "$PORT"
"$BACKEND_BIN" &
BACKEND_PID=$!

wait_for_backend

printf '\n'
printf 'IWillDraft is starting:\n'
printf '  Pre-Match Prep:  http://localhost:%s\n' "$FRONTEND_PORT"
printf '  Example Huddle:  http://localhost:%s/series/2953533\n' "$FRONTEND_PORT"
printf '  Backend Health:  http://localhost:%s/api/health\n' "$FRONTEND_PORT"
printf '  Backend Direct:  %s/api/health\n' "$IWILLDRAFT_API_URL"
printf '  Press Ctrl+C to stop both services.\n\n'

(cd "$IWILLDRAFT_ROOT" && exec "$NEXT_BIN" dev --port "$FRONTEND_PORT") &
FRONTEND_PID=$!

while true; do
  if ! kill -0 "$BACKEND_PID" 2>/dev/null; then
    if [[ "$STOPPING" -eq 0 ]]; then
      printf 'Error: Go backend exited unexpectedly.\n' >&2
      exit 1
    fi
    break
  fi
  if ! kill -0 "$FRONTEND_PID" 2>/dev/null; then
    if [[ "$STOPPING" -eq 0 ]]; then
      printf 'Error: Next.js frontend exited unexpectedly.\n' >&2
      exit 1
    fi
    break
  fi
  sleep 1
done
