#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

GO_BIN="${GO:-go}"
TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/birthseed-wiregen-XXXXXX")"
trap 'rm -rf "$TMP_DIR"' EXIT

TMP_TS="$TMP_DIR/birthseed-wire.d.ts"
TMP_SCHEMA="$TMP_DIR/command_schema_gen.go"
TMP_ERRORS="$TMP_DIR/birthseed-errors.ts"
TMP_ELECTRON_ERRORS="$TMP_DIR/birthseed_errors_gen.ts"

"$GO_BIN" run ./tools/wiregen \
  -out "$TMP_TS" \
  -cmd-schema-out "$TMP_SCHEMA" \
  -errors-out "$TMP_ERRORS" \
  -electron-errors-out "$TMP_ELECTRON_ERRORS"

DRIFT=0
REGEN_CMD="go run ./tools/wiregen -out sdk/ts/birthseed-wire.d.ts -cmd-schema-out internal/sim/command_schema_gen.go -errors-out sdk/ts/birthseed-errors.ts -electron-errors-out desktop/electron/src/birthseed_errors_gen.ts"

if ! diff -u sdk/ts/birthseed-wire.d.ts "$TMP_TS"; then
  echo "ERROR: sdk/ts/birthseed-wire.d.ts is out of sync with tools/wiregen." >&2
  echo "Run: $REGEN_CMD" >&2
  DRIFT=1
fi

if ! diff -u internal/sim/command_schema_gen.go "$TMP_SCHEMA"; then
  echo "ERROR: internal/sim/command_schema_gen.go is out of sync with tools/wiregen." >&2
  echo "Run: $REGEN_CMD" >&2
  DRIFT=1
fi

if ! diff -u sdk/ts/birthseed-errors.ts "$TMP_ERRORS"; then
  echo "ERROR: sdk/ts/birthseed-errors.ts is out of sync with tools/wiregen." >&2
  echo "Run: $REGEN_CMD" >&2
  DRIFT=1
fi

if ! diff -u desktop/electron/src/birthseed_errors_gen.ts "$TMP_ELECTRON_ERRORS"; then
  echo "ERROR: desktop/electron/src/birthseed_errors_gen.ts is out of sync with tools/wiregen." >&2
  echo "Run: $REGEN_CMD" >&2
  DRIFT=1
fi

if [ "$DRIFT" -ne 0 ]; then
  exit 1
fi

echo "PASS: sdk/ts/birthseed-wire.d.ts, sdk/ts/birthseed-errors.ts, desktop/electron/src/birthseed_errors_gen.ts, and internal/sim/command_schema_gen.go are in zero-drift sync with tools/wiregen."
