#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "$0")" && pwd)"
THRESHOLDS_FILE="$SCRIPT_DIR/coverage_thresholds.json"

MODE="single"
if [ "${1:-}" = "--merge" ]; then
  MODE="merge"
  shift
  if [ "$#" -lt 2 ]; then
    echo "Usage: $0 --merge <out_coverage_file> <shard1.out> [shard2.out ...]" >&2
    exit 2
  fi
  COVER_FILE="$1"
  shift
  SHARD_FILES=("$@")
else
  COVER_FILE="${1:-coverage.out}"
  SHARD_FILES=()
  go test -race -timeout=20m -covermode=atomic -coverprofile="$COVER_FILE" ./...
fi

python3 - "$MODE" "$COVER_FILE" "$THRESHOLDS_FILE" "${SHARD_FILES[@]}" <<'PY'
import json
import re
import subprocess
import sys

mode = sys.argv[1]
cover_file = sys.argv[2]
thresholds_file = sys.argv[3]
shard_files = sys.argv[4:]

if mode == "merge":
    merged_mode = "atomic"
    # Keyed by (file_range, num_stmts) -> total_count
    blocks = {}
    for path in shard_files:
        with open(path, "r", encoding="utf-8") as fh:
            first = fh.readline()
            if first.startswith("mode:"):
                merged_mode = first.split(":", 1)[1].strip() or merged_mode
            else:
                fh.seek(0)
            for raw in fh:
                line = raw.strip()
                if not line:
                    continue
                if line.startswith("mode:"):
                    continue
                pos, stmts_s, count_s = line.rsplit(" ", 2)
                key = (pos, int(stmts_s))
                cnt = int(count_s)
                if merged_mode == "set":
                    blocks[key] = 1 if (blocks.get(key, 0) > 0 or cnt > 0) else 0
                else:
                    blocks[key] = min(blocks.get(key, 0) + cnt, 2_000_000_000)

    with open(cover_file, "w", encoding="utf-8") as out_fh:
        out_fh.write(f"mode: {merged_mode}\n")
        for (pos, stmts), cnt in sorted(blocks.items()):
            out_fh.write(f"{pos} {stmts} {cnt}\n")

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

expected_pkgs = [
    p.strip()
    for p in subprocess.check_output(["go", "list", "./..."], text=True).splitlines()
    if p.strip()
]
missing_pkgs = sorted(set(expected_pkgs) - set(pkg_total.keys()))
if missing_pkgs:
    print(
        f"ERROR: Missing coverage data for packages: {', '.join(missing_pkgs)}",
        file=sys.stderr,
    )
    sys.exit(1)

with open(thresholds_file, "r", encoding="utf-8") as tfh:
    thresholds_cfg = json.load(tfh)


def threshold_for(pkg: str) -> float:
    exact = thresholds_cfg.get("exact", {})
    if pkg in exact:
        return float(exact[pkg])
    for rule in thresholds_cfg.get("prefixes", []):
        if pkg.startswith(rule["prefix"]):
            return float(rule["min"])
    return float(thresholds_cfg.get("default", 85.0))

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
