#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

VER="$(sed -n 's/^const SimVersion = "\([^"]*\)"$/\1/p' "$ROOT_DIR/internal/sim/engine.go" | head -n 1)"
if [[ -z "$VER" ]]; then
  echo "error: could not resolve SimVersion" >&2
  exit 1
fi

DUMMY_HASH="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
cat > "$TMP_DIR/SHA256SUMS.txt" <<EOF
${DUMMY_HASH}  birthseed_v${VER}_linux_amd64.tar.gz
${DUMMY_HASH}  birthseed_v${VER}_linux_arm64.tar.gz
${DUMMY_HASH}  birthseed_v${VER}_darwin_amd64.tar.gz
${DUMMY_HASH}  birthseed_v${VER}_darwin_arm64.tar.gz
${DUMMY_HASH}  birthseed_v${VER}_windows_amd64.zip
${DUMMY_HASH}  birthseed_v${VER}_windows_arm64.zip
${DUMMY_HASH}  birthseed_v${VER}.cdx.json
EOF

python3 "$ROOT_DIR/packaging/homebrew/render_formula.py" \
  --version "$VER" --checksums "$TMP_DIR/SHA256SUMS.txt" --out "$TMP_DIR/birthseed.rb"
grep -q 'assert_match "birthseed #{version}"' "$TMP_DIR/birthseed.rb"
if command -v ruby >/dev/null 2>&1; then
  ruby -c "$TMP_DIR/birthseed.rb"
fi

python3 "$ROOT_DIR/packaging/scoop/render_manifest.py" \
  --version "$VER" --checksums "$TMP_DIR/SHA256SUMS.txt" --out "$TMP_DIR/birthseed.json"
python3 -m json.tool "$TMP_DIR/birthseed.json" >/dev/null

python3 "$ROOT_DIR/packaging/winget/render_manifests.py" \
  --version "$VER" --checksums "$TMP_DIR/SHA256SUMS.txt" --out-dir "$TMP_DIR/winget"
test -s "$TMP_DIR/winget/DolfBarr.Birthseed.yaml"
test -s "$TMP_DIR/winget/DolfBarr.Birthseed.locale.en-US.yaml"
test -s "$TMP_DIR/winget/DolfBarr.Birthseed.installer.yaml"

python3 "$ROOT_DIR/packaging/aur/render_pkgbuild.py" \
  --version "$VER" --checksums "$TMP_DIR/SHA256SUMS.txt" --out "$TMP_DIR/PKGBUILD"
bash -n "$TMP_DIR/PKGBUILD"
bash -n "$ROOT_DIR/packaging/steam/run_birthseed.sh"

python3 -c 'import tomllib, pathlib; tomllib.loads(pathlib.Path("'"$ROOT_DIR"'/packaging/itch/.itch.toml").read_text())'
python3 -c 'import xml.etree.ElementTree as ET, pathlib; ET.fromstring(pathlib.Path("'"$ROOT_DIR"'/packaging/flatpak/io.github.dolfbarr.Birthseed.metainfo.xml").read_text())'
test -s "$ROOT_DIR/packaging/flatpak/io.github.dolfbarr.Birthseed.yml"
test -s "$ROOT_DIR/packaging/flatpak/io.github.dolfbarr.Birthseed.desktop"
python3 -m json.tool "$ROOT_DIR/desktop/electron/package.json" >/dev/null
python3 -m json.tool "$ROOT_DIR/desktop/electron/tsconfig.json" >/dev/null
test -s "$ROOT_DIR/desktop/electron/electron-builder.yml"
if command -v node >/dev/null 2>&1; then
  node --test "$ROOT_DIR/desktop/electron/test/sidecar.test.mjs"
fi
python3 "$ROOT_DIR/packaging/steam/render_vdf.py" \
  --version "$VER" --branch staging --preview 1 --out-dir "$TMP_DIR/steam"

echo "packaging dry-run PASS for Birthseed v${VER}"
