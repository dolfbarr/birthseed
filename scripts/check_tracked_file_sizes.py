#!/usr/bin/env python3
"""Fail CI if any non-allowlisted Git-tracked file exceeds MAX_BYTES (512 KiB)."""

import os
import subprocess
import sys

MAX_BYTES = 512 * 1024
ALLOWLIST_PREFIXES = (
    "packs/modern-2026/",
    "testdata/golden/",
)


def main() -> int:
    tracked = subprocess.check_output(["git", "ls-files"], text=True).splitlines()
    violations: list[tuple[int, str]] = []
    for rel in tracked:
        if any(rel.startswith(prefix) for prefix in ALLOWLIST_PREFIXES):
            continue
        if not os.path.isfile(rel):
            continue
        size = os.path.getsize(rel)
        if size > MAX_BYTES:
            violations.append((size, rel))
    if violations:
        print(
            f"ERROR: Found {len(violations)} tracked file(s) exceeding {MAX_BYTES} bytes (512 KiB):",
            file=sys.stderr,
        )
        for size, rel in sorted(violations, reverse=True):
            print(f"  {size:>10d}  {rel}", file=sys.stderr)
        print(
            "Do not commit large binaries, archives, or oversized assets to Git.",
            file=sys.stderr,
        )
        return 1
    print(f"OK: all non-allowlisted tracked files are <= {MAX_BYTES} bytes ({len(tracked)} checked)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
