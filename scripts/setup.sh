#!/usr/bin/env bash
# First-time (and idempotent) local setup for IWillDraft:
#   1. Verifies prerequisites (git, go, node, npm, zstd)
#   2. Enables local git secret-scanning hooks
#   3. Creates .env from .env.example if missing
#   4. Clones the external GRID starter archive (lol + meta sparse checkout) if missing
#   5. Installs frontend npm packages and downloads Go module dependencies

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/env.sh
source "${SCRIPT_DIR}/env.sh"

GRID_REPO_URL="${GRID_STARTER_REPO_URL:-https://github.com/cloud9esports/stl-hackathon-2026-grid-starter.git}"
CUSTOM_DATA_DIR=""
SKIP_DATA=0
SKIP_INSTALL=0
SKIP_GO=0

usage() {
  cat <<'EOF'
Usage: ./scripts/setup.sh [options]

Options:
  --data-dir <path>   Location for the external GRID starter archive (must be outside this repo)
  --skip-data         Skip cloning or verifying the GRID starter archive
  --skip-install      Skip npm install
  --skip-go           Skip go mod download
  -h, --help          Show this help message
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --data-dir)
      if [[ $# -lt 2 || -z "$2" ]]; then
        printf 'Error: --data-dir requires a path argument.\n' >&2
        exit 2
      fi
      CUSTOM_DATA_DIR="$2"
      shift 2
      ;;
    --skip-data)
      SKIP_DATA=1
      shift
      ;;
    --skip-install)
      SKIP_INSTALL=1
      shift
      ;;
    --skip-go)
      SKIP_GO=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      printf 'Error: unknown option %q\n' "$1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

printf '[setup] Checking prerequisites...\n'
iwilldraft_check_commands git go node npm zstd

if [[ -e "${IWILLDRAFT_ROOT}/.git" && -d "${IWILLDRAFT_ROOT}/.githooks" ]]; then
  printf '[setup] Configuring local git hooks (.githooks)...\n'
  git -C "$IWILLDRAFT_ROOT" config --local core.hooksPath .githooks
fi

if [[ -n "$CUSTOM_DATA_DIR" && "$SKIP_DATA" -eq 0 ]]; then
  if iwilldraft_is_inside_repo "$CUSTOM_DATA_DIR"; then
    printf 'Error: refusing to place licensed GRID data inside this repository (%s).\n' "$(iwilldraft_resolve_path "$CUSTOM_DATA_DIR")" >&2
    printf 'Set STL_DATA_DIR to a directory outside %s (for example: ../stl-hackathon-2026-grid-starter).\n' "$IWILLDRAFT_ROOT" >&2
    exit 1
  fi
fi

ENV_FILE="${IWILLDRAFT_ENV_FILE:-${IWILLDRAFT_ROOT}/.env}"
if [[ ! -f "$ENV_FILE" ]]; then
  printf '[setup] Creating %s from .env.example...\n' "$ENV_FILE"
  cp "${IWILLDRAFT_ROOT}/.env.example" "$ENV_FILE"
  if [[ -n "$CUSTOM_DATA_DIR" ]]; then
    resolved_custom="$(iwilldraft_resolve_path "$CUSTOM_DATA_DIR")"
    tmp_env="${ENV_FILE}.tmp.$$"
    awk -v dir="$resolved_custom" '
      /^STL_DATA_DIR=/ { print "STL_DATA_DIR=" dir; next }
      { print }
    ' "$ENV_FILE" > "$tmp_env"
    mv "$tmp_env" "$ENV_FILE"
  fi
else
  printf '[setup] Keeping existing %s\n' "$ENV_FILE"
fi

if [[ -n "$CUSTOM_DATA_DIR" ]]; then
  STL_DATA_DIR="$(iwilldraft_resolve_path "$CUSTOM_DATA_DIR")"
  export STL_DATA_DIR
else
  iwilldraft_load_env
fi

if [[ "$SKIP_DATA" -eq 0 ]]; then
  if iwilldraft_is_inside_repo "$STL_DATA_DIR"; then
    printf 'Error: refusing to place licensed GRID data inside this repository (%s).\n' "$STL_DATA_DIR" >&2
    printf 'Set STL_DATA_DIR to a directory outside %s (for example: ../stl-hackathon-2026-grid-starter).\n' "$IWILLDRAFT_ROOT" >&2
    exit 1
  fi

  if iwilldraft_validate_data_dir "$STL_DATA_DIR" >/dev/null 2>&1; then
    printf '[setup] GRID starter archive already ready at %s\n' "$STL_DATA_DIR"
  elif [[ -e "$STL_DATA_DIR" ]]; then
    printf 'Error: %s already exists but is not a complete GRID starter archive.\n' "$STL_DATA_DIR" >&2
    iwilldraft_validate_data_dir "$STL_DATA_DIR"
    exit 1
  else
    printf '[setup] Cloning GRID starter archive (sparse: lol, meta) into %s...\n' "$STL_DATA_DIR"
    mkdir -p "$(dirname "$STL_DATA_DIR")"
    git clone --filter=blob:none --sparse "$GRID_REPO_URL" "$STL_DATA_DIR"
    git -C "$STL_DATA_DIR" sparse-checkout set lol meta
    iwilldraft_validate_data_dir "$STL_DATA_DIR"
  fi
fi

if [[ "$SKIP_INSTALL" -eq 0 ]]; then
  printf '[setup] Installing frontend dependencies (npm install)...\n'
  (cd "$IWILLDRAFT_ROOT" && npm install)
fi

if [[ "$SKIP_GO" -eq 0 ]]; then
  printf '[setup] Downloading Go backend dependencies...\n'
  (cd "$IWILLDRAFT_ROOT/backend" && GOWORK=off go mod download)
fi

printf '\n'
iwilldraft_print_env
printf '\nSetup complete! Start IWillDraft with:\n'
printf '  ./scripts/dev.sh   (or: npm run dev:all)\n'
