#!/usr/bin/env python3
"""Render Scoop bucket/birthseed.json from SHA256SUMS.txt."""

import argparse
import json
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
    manifest = {
        "version": ver,
        "description": "Deterministic, Stock-Flow Consistent global life and economic simulator",
        "homepage": "https://dolfbarr.github.io/birthseed/",
        "license": {
            "identifier": "Proprietary",
            "url": f"https://github.com/{args.repo}/blob/main/EULA.txt",
        },
        "architecture": {
            "64bit": {
                "url": f"{base}/birthseed_v{ver}_windows_amd64.zip",
                "hash": req("windows_amd64.zip"),
                "extract_dir": f"birthseed_v{ver}_windows_amd64",
            },
            "arm64": {
                "url": f"{base}/birthseed_v{ver}_windows_arm64.zip",
                "hash": req("windows_arm64.zip"),
                "extract_dir": f"birthseed_v{ver}_windows_arm64",
            },
        },
        "bin": "birthseed.exe",
        "checkver": "github",
        "autoupdate": {
            "architecture": {
                "64bit": {
                    "url": f"https://github.com/{args.repo}/releases/download/v$version/birthseed_v$version_windows_amd64.zip",
                    "extract_dir": "birthseed_v$version_windows_amd64",
                },
                "arm64": {
                    "url": f"https://github.com/{args.repo}/releases/download/v$version/birthseed_v$version_windows_arm64.zip",
                    "extract_dir": "birthseed_v$version_windows_arm64",
                },
            },
            "hash": {"url": "$baseurl/SHA256SUMS.txt"},
        },
    }
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
