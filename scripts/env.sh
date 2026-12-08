#!/usr/bin/env bash
# Shared environment loader and validator for IWillDraft scripts.
#
# Usage:
#   source scripts/env.sh        # Load .env, apply defaults, and export variables
#   ./scripts/env.sh [--print]   # Print resolved configuration (secrets redacted)
#   ./scripts/env.sh --check     # Validate prerequisites and GRID starter data directory

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  set -euo pipefail
fi

_iwilldraft_init_root() {
  if [[ -z "${IWILLDRAFT_ROOT:-}" ]]; then
    local script_dir
    script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
    IWILLDRAFT_ROOT="$(cd "${script_dir}/.." && pwd -P)"
  else
    IWILLDRAFT_ROOT="$(cd "${IWILLDRAFT_ROOT}" && pwd -P)"
  fi
  export IWILLDRAFT_ROOT
}

_iwilldraft_trim() {
  local s="$1"
  s="${s#"${s%%[![:space:]]*}"}"
  s="${s%"${s##*[![:space:]]}"}"
  printf '%s' "$s"
}

# Resolves a path relative to IWILLDRAFT_ROOT (expanding leading ~/) into an
# absolute path without requiring the target directory to exist yet.
iwilldraft_resolve_path() {
  local input="$1"
  if [[ -z "$input" ]]; then
    printf ''
    return 0
  fi

  case "$input" in
    "~") input="${HOME}" ;;
    "~/"*) input="${HOME}/${input#~/}" ;;
  esac

  local full="$input"
  if [[ "$full" != /* ]]; then
    full="${IWILLDRAFT_ROOT}/${full}"
  fi

  if [[ -d "$full" ]]; then
    (cd "$full" && pwd -P)
    return 0
  fi

  local probe="$full"
  local tail=""
  while [[ "$probe" != "/" && ! -d "$probe" ]]; do
    local seg
    seg="$(basename "$probe")"
    if [[ -z "$tail" ]]; then
      tail="$seg"
    else
      tail="${seg}/${tail}"
    fi
    probe="$(dirname "$probe")"
  done

  local resolved_base
  resolved_base="$(cd "$probe" && pwd -P)"
  if [[ -z "$tail" ]]; then
    printf '%s\n' "$resolved_base"
  elif [[ "$resolved_base" == "/" ]]; then
    printf '/%s\n' "$tail"
  else
    printf '%s/%s\n' "$resolved_base" "$tail"
  fi
}

# Returns 0 if the resolved path is inside (or equal to) IWILLDRAFT_ROOT.
iwilldraft_is_inside_repo() {
  local resolved
  resolved="$(iwilldraft_resolve_path "$1")"
  [[ "$resolved" == "$IWILLDRAFT_ROOT" || "$resolved" == "$IWILLDRAFT_ROOT/"* ]]
}

# Safely parses a .env file without executing shell code or clobbering
# already-exported non-empty environment variables.
iwilldraft_load_env_file() {
  local env_file="$1"
  if [[ ! -f "$env_file" ]]; then
    return 0
  fi

  local line_no=0
  local line key raw_val val existing
  while IFS= read -r line || [[ -n "$line" ]]; do
    line_no=$((line_no + 1))
    line="${line%$'\r'}"
    line="$(_iwilldraft_trim "$line")"

    if [[ -z "$line" || "$line" == \#* ]]; then
      continue
    fi

    if [[ "$line" == export[[:space:]]* ]]; then
      line="${line#export}"
      line="$(_iwilldraft_trim "$line")"
    fi

    if [[ "$line" != *=* ]]; then
      printf 'Error: invalid entry in %s:%d (expected KEY=VALUE)\n' "$env_file" "$line_no" >&2
      return 1
    fi

    key="$(_iwilldraft_trim "${line%%=*}")"
    raw_val="${line#*=}"

    if [[ ! "$key" =~ ^[A-Za-z_][A-Za-z0-9_]*$ ]]; then
      printf 'Error: invalid variable name %q in %s:%d\n' "$key" "$env_file" "$line_no" >&2
      return 1
    fi

    val="$(_iwilldraft_trim "$raw_val")"
    if [[ ${#val} -ge 2 && "$val" == \'*\' ]]; then
      val="${val#\'}"
      val="${val%\'}"
    elif [[ ${#val} -ge 2 && "$val" == \"*\" ]]; then
      val="${val#\"}"
      val="${val%\"}"
    fi

    existing="${!key-}"
    if [[ -z "$existing" && -n "$val" ]]; then
      printf -v "$key" '%s' "$val"
      export "$key"
    fi
  done < "$env_file"
}

iwilldraft_load_env() {
  _iwilldraft_init_root

  local env_file="${IWILLDRAFT_ENV_FILE:-${IWILLDRAFT_ROOT}/.env}"
  iwilldraft_load_env_file "$env_file"

  HOST="${HOST:-127.0.0.1}"
  PORT="${PORT:-8080}"
  FRONTEND_PORT="${FRONTEND_PORT:-3000}"
  IWILLDRAFT_API_URL="${IWILLDRAFT_API_URL:-http://${HOST}:${PORT}}"
  DEFAULT_EVENT_PREFIX="${DEFAULT_EVENT_PREFIX:-LCS - Split}"
  DEFAULT_YEAR="${DEFAULT_YEAR:-2026}"
  STL_DATA_DIR="${STL_DATA_DIR:-../stl-hackathon-2026-grid-starter}"
  STL_DATA_DIR="$(iwilldraft_resolve_path "$STL_DATA_DIR")"

  export HOST PORT FRONTEND_PORT IWILLDRAFT_API_URL DEFAULT_EVENT_PREFIX DEFAULT_YEAR STL_DATA_DIR
  if [[ -n "${GRID_API_KEY:-}" ]]; then
    export GRID_API_KEY
  fi
}

iwilldraft_check_commands() {
  local missing=()
  local cmd
  for cmd in "$@"; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
      missing+=("$cmd")
    fi
  done

  if [[ ${#missing[@]} -gt 0 ]]; then
    printf 'Error: missing required command(s): %s\n' "${missing[*]}" >&2
    printf 'Install Go 1.25+, Node.js 22+ (with npm), git, and zstd, then retry.\n' >&2
    return 1
  fi
}

iwilldraft_validate_data_dir() {
  local dir="${1:-${STL_DATA_DIR:-}}"
  if [[ -z "$dir" ]]; then
    printf 'Error: STL_DATA_DIR is not set.\n' >&2
    printf 'Run ./scripts/setup.sh or set STL_DATA_DIR in .env.\n' >&2
    return 1
  fi

  if [[ ! -d "$dir" ]]; then
    printf 'Error: GRID starter data directory not found: %s\n' "$dir" >&2
    printf 'Run ./scripts/setup.sh to clone it, or set STL_DATA_DIR in .env.\n' >&2
    return 1
  fi

  local required=(
    "lol/series.csv"
    "meta/teams.csv"
    "meta/characters.csv"
    "meta/rosters.csv"
    "meta/games.csv"
  )
  local missing=()
  local rel
  for rel in "${required[@]}"; do
    if [[ ! -f "${dir}/${rel}" ]]; then
      missing+=("$rel")
    fi
  done

  if [[ ${#missing[@]} -gt 0 ]]; then
    printf 'Error: GRID starter data directory %s is incomplete (missing: %s)\n' "$dir" "${missing[*]}" >&2
    printf 'Ensure sparse checkout includes "lol" and "meta", or run ./scripts/setup.sh.\n' >&2
    return 1
  fi
}

iwilldraft_print_env() {
  local env_file="${IWILLDRAFT_ENV_FILE:-${IWILLDRAFT_ROOT}/.env}"
  local env_status="not found (using defaults/shell)"
  if [[ -f "$env_file" ]]; then
    env_status="$env_file"
  fi

  local grid_status="not set (archive-only mode)"
  if [[ -n "${GRID_API_KEY:-}" ]]; then
    grid_status="configured (redacted)"
  fi

  printf 'IWillDraft environment:\n'
  printf '  Env file:             %s\n' "$env_status"
  printf '  STL_DATA_DIR:         %s\n' "${STL_DATA_DIR:-}"
  printf '  HOST / PORT:          %s:%s\n' "${HOST:-}" "${PORT:-}"
  printf '  IWILLDRAFT_API_URL:   %s\n' "${IWILLDRAFT_API_URL:-}"
  printf '  FRONTEND_PORT:        %s\n' "${FRONTEND_PORT:-}"
  printf '  DEFAULT_EVENT_PREFIX: %s\n' "${DEFAULT_EVENT_PREFIX:-}"
  printf '  DEFAULT_YEAR:         %s\n' "${DEFAULT_YEAR:-}"
  printf '  GRID_API_KEY:         %s\n' "$grid_status"
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  case "${1:-}" in
    ""|--print)
      iwilldraft_load_env
      iwilldraft_print_env
      ;;
    --check)
      iwilldraft_load_env
      iwilldraft_check_commands go node npm zstd
      iwilldraft_validate_data_dir "$STL_DATA_DIR"
      iwilldraft_print_env
      printf 'Environment check passed.\n'
      ;;
    -h|--help)
      printf 'Usage: %s [--print | --check]\n' "$0"
      printf 'Or source it from another shell/script: source scripts/env.sh\n'
      ;;
    *)
      printf 'Unknown option: %s\nUsage: %s [--print | --check]\n' "$1" "$0" >&2
      exit 2
      ;;
  esac
else
  iwilldraft_load_env
fi
