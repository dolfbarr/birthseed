#!/usr/bin/env python3
"""Render Arch AUR birthseed-bin PKGBUILD from SHA256SUMS.txt."""

import argparse
from pathlib import Path


def parse_checksums(path: Path) -> dict[str, str]:
    out: dict[str, str] = {}
    for line in path.read_text(encoding="utf-8").splitlines():
        parts = line.strip().split()
        if len(parts) >= 2:
            out[Path(parts[1]).name] = parts[0]
    return out


def main() -> None:
    p = argparse.ArgumentParser()
    p.add_argument("--version", required=True)
    p.add_argument("--checksums", required=True, type=Path)
    p.add_argument("--out", required=True, type=Path)
    p.add_argument("--repo", default="dolfbarr/birthseed")
    args = p.parse_args()

    ver = args.version.lstrip("v")
    if "-" in ver:
        raise SystemExit(f"Arch PKGBUILD pkgver must not contain hyphens: {ver}")
    sums = parse_checksums(args.checksums)

    def req(suffix: str) -> str:
        name = f"birthseed_v{ver}_{suffix}"
        if name not in sums:
            raise SystemExit(f"missing checksum for {name}")
        return sums[name]

    base = f"https://github.com/{args.repo}/releases/download/v{ver}"
    pkgbuild = f'''pkgname=birthseed-bin
pkgver={ver}
pkgrel=1
pkgdesc="Deterministic, Stock-Flow Consistent global life and economic simulator"
arch=('x86_64' 'aarch64')
url="https://dolfbarr.github.io/birthseed/"
license=('LicenseRef-Birthseed-EULA')
provides=('birthseed')
conflicts=('birthseed')
depends=()
source_x86_64=("birthseed_${{pkgver}}_amd64.tar.gz::{base}/birthseed_v${{pkgver}}_linux_amd64.tar.gz")
sha256sums_x86_64=('{req("linux_amd64.tar.gz")}')
source_aarch64=("birthseed_${{pkgver}}_arm64.tar.gz::{base}/birthseed_v${{pkgver}}_linux_arm64.tar.gz")
sha256sums_aarch64=('{req("linux_arm64.tar.gz")}')

package() {{
  local _arch="amd64"
  if [[ "$CARCH" == "aarch64" ]]; then
    _arch="arm64"
  fi
  local _dir="${{srcdir}}/birthseed_v${{pkgver}}_linux_${{_arch}}"
  install -Dm755 "${{_dir}}/birthseed" "${{pkgdir}}/usr/bin/birthseed"
  for _doc in LICENSE EULA.txt NOTICE PRIVACY.md THIRD_PARTY_NOTICES.md; do
    install -Dm644 "${{_dir}}/${{_doc}}" "${{pkgdir}}/usr/share/licenses/${{pkgname}}/${{_doc}}"
  done
}}
'''
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(pkgbuild, encoding="utf-8")


if __name__ == "__main__":
    main()
