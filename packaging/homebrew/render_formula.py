#!/usr/bin/env python3
"""Render Homebrew Formula/birthseed.rb from SHA256SUMS.txt."""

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
    sums = parse_checksums(args.checksums)

    def req(suffix: str) -> str:
        name = f"birthseed_v{ver}_{suffix}"
        if name not in sums:
            raise SystemExit(f"missing checksum for {name}")
        return sums[name]

    base = f"https://github.com/{args.repo}/releases/download/v{ver}"
    formula = f'''class Birthseed < Formula
  desc "Deterministic, Stock-Flow Consistent global life and economic simulator"
  homepage "https://dolfbarr.github.io/birthseed/"
  version "{ver}"
  license :cannot_represent

  on_macos do
    on_arm do
      url "{base}/birthseed_v{ver}_darwin_arm64.tar.gz"
      sha256 "{req("darwin_arm64.tar.gz")}"
    end
    on_intel do
      url "{base}/birthseed_v{ver}_darwin_amd64.tar.gz"
      sha256 "{req("darwin_amd64.tar.gz")}"
    end
  end

  on_linux do
    on_arm do
      url "{base}/birthseed_v{ver}_linux_arm64.tar.gz"
      sha256 "{req("linux_arm64.tar.gz")}"
    end
    on_intel do
      url "{base}/birthseed_v{ver}_linux_amd64.tar.gz"
      sha256 "{req("linux_amd64.tar.gz")}"
    end
  end

  def install
    bin.install "birthseed"
    prefix.install "README.md", "CHANGELOG.md", "EULA.txt", "LICENSE", "NOTICE", "PRIVACY.md", "THIRD_PARTY_NOTICES.md"
  end

  test do
    assert_match "birthseed v#{{version}}", shell_output("#{{bin}}/birthseed --version")
    system "#{{bin}}/birthseed", "--headless-sim=6", "--no-config", "--log-file=off"
  end
end
'''
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(formula, encoding="utf-8")


if __name__ == "__main__":
    main()
