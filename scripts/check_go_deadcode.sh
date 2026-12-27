#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

if [ -n "${GO:-}" ]; then
  GO_BIN="$GO"
  RUN_PREFIX=()
elif command -v go >/dev/null 2>&1; then
  GO_BIN="go"
  RUN_PREFIX=()
elif command -v mise >/dev/null 2>&1; then
  GO_BIN="go"
  RUN_PREFIX=(mise x go@1.27.5 --)
else
  echo "ERROR: go toolchain not found in PATH or via mise." >&2
  exit 1
fi

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/birthseed-deadcode-XXXXXX")"
trap 'rm -rf "$TMP_DIR"' EXIT

DEADCODE_BIN="$TMP_DIR/deadcode"
"${RUN_PREFIX[@]}" "$GO_BIN" build -modfile=tools.mod -o "$DEADCODE_BIN" golang.org/x/tools/cmd/deadcode

# Pass 1: Native host analysis across every main binary and test executable in the module.
# Including ./... with -test resolves all cmd/*, tools/*, internal/*, and packs/* entrypoints
# while preserving exported library APIs covered by package tests.
NATIVE_OUT="$("${RUN_PREFIX[@]}" "$DEADCODE_BIN" -test ./...)"

# Pass 2: js/wasm build-tagged entrypoint (cmd/birthseed-wasm/main_js.go).
WASM_OUT="$(GOOS=js GOARCH=wasm "${RUN_PREFIX[@]}" "$DEADCODE_BIN" -test -filter='^birthseed/cmd/birthseed-wasm$' ./cmd/birthseed-wasm)"

FAILED=0
if [ -n "$NATIVE_OUT" ]; then
  echo "ERROR: unreachable Go functions detected (native build):" >&2
  printf '%s\n' "$NATIVE_OUT" >&2
  FAILED=1
fi

if [ -n "$WASM_OUT" ]; then
  echo "ERROR: unreachable Go functions detected (js/wasm build):" >&2
  printf '%s\n' "$WASM_OUT" >&2
  FAILED=1
fi

if [ "$FAILED" -ne 0 ]; then
  exit 1
fi

echo "PASS: 0 unreachable Go functions across native (./...) and js/wasm (./cmd/birthseed-wasm) entrypoints."
