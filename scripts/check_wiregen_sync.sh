#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

GO_BIN="${GO:-go}"
TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/birthseed-wiregen-XXXXXX")"
trap 'rm -rf "$TMP_DIR"' EXIT

TMP_TS="$TMP_DIR/birthseed-wire.d.ts"
TMP_SCHEMA="$TMP_DIR/command_schema_gen.go"

"$GO_BIN" run ./tools/wiregen -out "$TMP_TS" -cmd-schema-out "$TMP_SCHEMA"

DRIFT=0
if ! diff -u sdk/ts/birthseed-wire.d.ts "$TMP_TS"; then
  echo "ERROR: sdk/ts/birthseed-wire.d.ts is out of sync with tools/wiregen." >&2
  echo "Run: go run ./tools/wiregen -out sdk/ts/birthseed-wire.d.ts -cmd-schema-out internal/sim/command_schema_gen.go" >&2
  DRIFT=1
fi

if ! diff -u internal/sim/command_schema_gen.go "$TMP_SCHEMA"; then
  echo "ERROR: internal/sim/command_schema_gen.go is out of sync with tools/wiregen." >&2
  echo "Run: go run ./tools/wiregen -out sdk/ts/birthseed-wire.d.ts -cmd-schema-out internal/sim/command_schema_gen.go" >&2
  DRIFT=1
fi

if [ "$DRIFT" -ne 0 ]; then
  exit 1
fi

echo "PASS: sdk/ts/birthseed-wire.d.ts and internal/sim/command_schema_gen.go are in zero-drift sync with tools/wiregen."
