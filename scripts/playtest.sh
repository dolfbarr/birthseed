#!/usr/bin/env bash
set -euo pipefail

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
BIN="$ROOT/bin/birthseed"
REBUILD=0
HELP=0
STOP_WRAPPER_PARSE=0
ARGS=()

for arg in "$@"; do
  if [[ "$STOP_WRAPPER_PARSE" -eq 0 ]]; then
    case "$arg" in
      --)
        STOP_WRAPPER_PARSE=1
        continue
        ;;
      --rebuild)
        REBUILD=1
        continue
        ;;
      en|ru)
        ARGS+=("--lang" "$arg")
        continue
        ;;
      -h|--help)
        HELP=1
        continue
        ;;
    esac
  fi
  ARGS+=("$arg")
done

if [[ "$HELP" -eq 1 ]]; then
  cat <<'EOF'
Usage:
  .worktrees/playtest-v0105-v0143/scripts/playtest.sh [en|ru] [--rebuild] [birthseed flags...]
  ./scripts/playtest.sh [en|ru] [--rebuild] [birthseed flags...]

Wrapper options:
  en | ru     Shorthand for --lang en | --lang ru (before --)
  --rebuild   Force rebuild of bin/birthseed via make build
  -h, --help  Show this wrapper help and binary flags
EOF
  if [[ -x "$BIN" ]]; then
    echo ""
    "$BIN" --help 2>&1 || true
  fi
  exit 0
fi

if [[ "$REBUILD" -eq 1 || ! -x "$BIN" ]]; then
  make -C "$ROOT" build
fi

cd "$ROOT"
exec "$BIN" ${ARGS[@]+"${ARGS[@]}"}
