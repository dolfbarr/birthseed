#!/usr/bin/env bash
set -euo pipefail

COVER_FILE="${1:-coverage.out}"

go test -race -covermode=atomic -coverprofile="$COVER_FILE" ./...

python3 - "$COVER_FILE" <<'PY'
import re
import subprocess
import sys

cover_file = sys.argv[1]
out = subprocess.check_output(["go", "tool", "cover", "-func", cover_file], text=True)

# Aggregate statement coverage per package from coverage.out directly for exact accuracy.
pkg_total = {}
pkg_covered = {}

with open(cover_file, "r", encoding="utf-8") as fh:
    next(fh, None)  # skip mode header
    for line in fh:
        line = line.strip()
        if not line:
            continue
        file_part, rest = line.split(":", 1)
        fields = rest.split()
        stmts = int(fields[1])
        count = int(fields[2])
        pkg = file_part.rsplit("/", 1)[0]
        pkg_total[pkg] = pkg_total.get(pkg, 0) + stmts
        if count > 0:
            pkg_covered[pkg] = pkg_covered.get(pkg, 0) + stmts

def threshold_for(pkg: str) -> float:
    if pkg == "worldline/internal/kernel":
        return 90.0
    if pkg == "worldline/internal/config":
        return 85.0
    if pkg.startswith("worldline/internal/tui"):
        return 75.0
    if pkg.startswith("worldline/cmd/"):
        return 70.0
    if pkg.startswith("worldline/tools/"):
        return 60.0
    return 85.0

failed = False
print(f"{'PACKAGE':<45} {'COV':>7} {'MIN':>7}  STATUS")
print("-" * 72)
for pkg in sorted(pkg_total):
    tot = pkg_total[pkg]
    cov = pkg_covered.get(pkg, 0)
    pct = (100.0 * cov / tot) if tot > 0 else 100.0
    req = threshold_for(pkg)
    status = "PASS" if pct >= req else "FAIL"
    if status == "FAIL":
        failed = True
    print(f"{pkg:<45} {pct:6.1f}% {req:6.1f}%  {status}")

m = re.search(r"total:\s+\(statements\)\s+([0-9.]+)%", out)
if m:
    print("-" * 72)
    print(f"TOTAL STATEMENT COVERAGE: {m.group(1)}%")

if failed:
    print("ERROR: One or more packages failed minimum coverage threshold.", file=sys.stderr)
    sys.exit(1)
PY
