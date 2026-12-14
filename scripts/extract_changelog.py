#!/usr/bin/env python3
"""Extract release notes for a specific version section from CHANGELOG.md."""

import re
import sys
from pathlib import Path


def extract_version_notes(version: str, changelog_text: str) -> str:
    clean = version.strip().lstrip("vV")
    if not clean:
        return ""
    header_re = re.compile(rf"^##\s+\[{re.escape(clean)}\](?:\s*-.*)?\s*$")
    next_header_re = re.compile(r"^##\s+")

    capturing = False
    collected: list[str] = []
    for line in changelog_text.splitlines():
        if not capturing:
            if header_re.match(line):
                capturing = True
            continue
        if next_header_re.match(line):
            break
        collected.append(line)

    while collected and not collected[0].strip():
        collected.pop(0)
    while collected and not collected[-1].strip():
        collected.pop()
    return "\n".join(collected) + ("\n" if collected else "")


def main() -> int:
    if len(sys.argv) != 4:
        print(
            "Usage: extract_changelog.py <version> <changelog_path> <out_path>",
            file=sys.stderr,
        )
        return 2
    version, changelog_path, out_path = sys.argv[1], Path(sys.argv[2]), Path(sys.argv[3])
    if not changelog_path.is_file():
        out_path.write_text("", encoding="utf-8")
        return 0
    notes = extract_version_notes(version, changelog_path.read_text(encoding="utf-8"))
    out_path.write_text(notes, encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
