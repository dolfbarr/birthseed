#!/usr/bin/env bash
set -euo pipefail

# Build a self-contained static HTML5 WebAssembly demo bundle for itch.io or local static hosting.
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
OUT_DIR="${1:-${ROOT_DIR}/dist/itch-html5}"
ZIP_OUT="${2:-${ROOT_DIR}/dist/birthseed-wasm-demo-html5.zip}"

rm -rf "${OUT_DIR}"
mkdir -p "${OUT_DIR}/js"

echo "Building birthseed.wasm (GOOS=js GOARCH=wasm)..."
(cd "${ROOT_DIR}" && GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "${OUT_DIR}/birthseed.wasm" ./cmd/birthseed-wasm)

GOROOT_DIR="$(go env GOROOT)"
if [ -f "${GOROOT_DIR}/lib/wasm/wasm_exec.js" ]; then
  cp "${GOROOT_DIR}/lib/wasm/wasm_exec.js" "${OUT_DIR}/wasm_exec.js"
elif [ -f "${GOROOT_DIR}/misc/wasm/wasm_exec.js" ]; then
  cp "${GOROOT_DIR}/misc/wasm/wasm_exec.js" "${OUT_DIR}/wasm_exec.js"
else
  echo "ERROR: wasm_exec.js not found under GOROOT (${GOROOT_DIR})" >&2
  exit 1
fi

cp "${ROOT_DIR}/site/demo/index.html" "${OUT_DIR}/index.html"
cp "${ROOT_DIR}/site/demo/demo_boot.js" "${OUT_DIR}/demo_boot.js"
cp "${ROOT_DIR}/internal/webui/assets/styles.css" "${OUT_DIR}/styles.css"
cp "${ROOT_DIR}/internal/webui/assets/icons.svg" "${OUT_DIR}/icons.svg"
cp "${ROOT_DIR}/internal/webui/assets/favicon.svg" "${OUT_DIR}/favicon.svg"
cp -r "${ROOT_DIR}/internal/webui/assets/js/." "${OUT_DIR}/js/"

if command -v zip >/dev/null 2>&1; then
  rm -f "${ZIP_OUT}"
  (cd "${OUT_DIR}" && zip -rq "${ZIP_OUT}" .)
  echo "Packaged itch.io HTML5 demo archive: ${ZIP_OUT}"
else
  echo "Prepared static HTML5 demo directory (zip not installed): ${OUT_DIR}"
fi
