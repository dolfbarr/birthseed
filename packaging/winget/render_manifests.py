#!/usr/bin/env python3
"""Render Winget schema v1.12.0 multi-file manifests from SHA256SUMS.txt."""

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
    p.add_argument("--out-dir", required=True, type=Path)
    p.add_argument("--publisher", default="DolfBarr")
    p.add_argument("--package-id", default="DolfBarr.Birthseed")
    p.add_argument("--repo", default="dolfbarr/birthseed")
    args = p.parse_args()

    ver = args.version.lstrip("v")
    sums = parse_checksums(args.checksums)

    def req(suffix: str) -> str:
        name = f"birthseed_v{ver}_{suffix}"
        if name not in sums:
            raise SystemExit(f"missing checksum for {name}")
        return sums[name].upper()

    args.out_dir.mkdir(parents=True, exist_ok=True)
    base = f"https://github.com/{args.repo}/releases/download/v{ver}"

    version_yaml = f"""# yaml-language-server: $schema=https://aka.ms/winget-manifest.version.1.12.0.schema.json
PackageIdentifier: {args.package_id}
PackageVersion: {ver}
DefaultLocale: en-US
ManifestType: version
ManifestVersion: 1.12.0
"""

    locale_yaml = f"""# yaml-language-server: $schema=https://aka.ms/winget-manifest.defaultLocale.1.12.0.schema.json
PackageIdentifier: {args.package_id}
PackageVersion: {ver}
PackageLocale: en-US
Publisher: {args.publisher}
PublisherUrl: https://github.com/{args.repo}
PackageName: Birthseed
PackageUrl: https://dolfbarr.github.io/birthseed/
License: Proprietary
LicenseUrl: https://github.com/{args.repo}/blob/main/EULA.txt
ShortDescription: Deterministic, Stock-Flow Consistent global life and economic simulator
ManifestType: defaultLocale
ManifestVersion: 1.12.0
"""

    installer_yaml = f"""# yaml-language-server: $schema=https://aka.ms/winget-manifest.installer.1.12.0.schema.json
PackageIdentifier: {args.package_id}
PackageVersion: {ver}
InstallerType: zip
NestedInstallerType: portable
Installers:
  - Architecture: x64
    InstallerUrl: {base}/birthseed_v{ver}_windows_amd64.zip
    InstallerSha256: {req("windows_amd64.zip")}
    NestedInstallerFiles:
      - RelativeFilePath: birthseed_v{ver}_windows_amd64\\birthseed.exe
        PortableCommandAlias: birthseed
  - Architecture: arm64
    InstallerUrl: {base}/birthseed_v{ver}_windows_arm64.zip
    InstallerSha256: {req("windows_arm64.zip")}
    NestedInstallerFiles:
      - RelativeFilePath: birthseed_v{ver}_windows_arm64\\birthseed.exe
        PortableCommandAlias: birthseed
ManifestType: installer
ManifestVersion: 1.12.0
"""

    (args.out_dir / f"{args.package_id}.yaml").write_text(version_yaml, encoding="utf-8")
    (args.out_dir / f"{args.package_id}.locale.en-US.yaml").write_text(locale_yaml, encoding="utf-8")
    (args.out_dir / f"{args.package_id}.installer.yaml").write_text(installer_yaml, encoding="utf-8")


if __name__ == "__main__":
    main()
