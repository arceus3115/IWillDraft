#!/usr/bin/env bash
# Starts the Go analytics backend (iwilldraft-api) using .env and shell overrides.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/env.sh
source "${SCRIPT_DIR}/env.sh"

iwilldraft_check_commands go zstd
iwilldraft_validate_data_dir "$STL_DATA_DIR"

BACKEND_BIN="$(mktemp "${TMPDIR:-/tmp}/iwilldraft-api.XXXXXX")"
SERVER_PID=""

cleanup() {
  trap - EXIT INT TERM
  if [[ -n "$SERVER_PID" ]] && kill -0 "$SERVER_PID" 2>/dev/null; then
    kill -TERM "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
  rm -f "$BACKEND_BIN"
}

on_signal() {
  cleanup
  exit 0
}

trap cleanup EXIT
trap on_signal INT TERM

printf '[backend] Building iwilldraft-api...\n'
(cd "${IWILLDRAFT_ROOT}/backend" && GOWORK=off go build -o "$BACKEND_BIN" ./cmd/iwilldraft-api)

printf '[backend] Starting on http://%s:%s (data: %s)\n' "$HOST" "$PORT" "$STL_DATA_DIR"
"$BACKEND_BIN" "$@" &
SERVER_PID=$!

wait "$SERVER_PID"
