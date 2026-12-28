#!/usr/bin/env python3
"""Verify compiled CycloneDX SBOM contains zero copyleft (GPL/LGPL/AGPL/MPL) licenses."""

import json
import re
import sys
from pathlib import Path

FORBIDDEN_RE = re.compile(r"\b(A?L?GPL|MPL)\b", re.IGNORECASE)

# Modules present only in go.sum / *_test.go via test/tooling dependencies and verified NOT compiled
# into cmd/birthseed or cmd/birthseed-wasm (see THIRD_PARTY_NOTICES.md §1.2 and `go mod why -m`).
UNCOMPILED_GO_SUM_ONLY = {
    "github.com/hashicorp/golang-lru/v2",
    "pgregory.net/rapid",
}


def main() -> None:
    if len(sys.argv) != 2:
        raise SystemExit("usage: check_sbom_licenses.py <sbom.cdx.json>")
    path = Path(sys.argv[1])
    doc = json.loads(path.read_text(encoding="utf-8"))
    violations: list[str] = []
    for comp in doc.get("components", []):
        name = comp.get("name", "<unknown>")
        version = comp.get("version", "")
        if name in UNCOMPILED_GO_SUM_ONLY:
            continue
        for lic in comp.get("licenses", []):
            expr = ""
            if "expression" in lic:
                expr = str(lic["expression"])
            elif "license" in lic:
                expr = str(lic["license"].get("id") or lic["license"].get("name") or "")
            if FORBIDDEN_RE.search(expr):
                violations.append(f"{name}@{version}: {expr}")
    if violations:
        print("FORBIDDEN COPYLEFT LICENSES IN COMPILED SBOM:", file=sys.stderr)
        for v in violations:
            print(f"  - {v}", file=sys.stderr)
        raise SystemExit(1)
    print(f"SBOM license check PASS ({len(doc.get('components', []))} components audited, 0 copyleft)")


if __name__ == "__main__":
    main()
