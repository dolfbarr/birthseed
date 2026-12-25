#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'EOF'
Usage: scripts/tag_release.sh <vX.Y.Z> [--dry-run] [--push] [--repo owner/repo]

CI-first release tagging guard for Birthseed:
  1. Verifies SemVer tag format, clean main checkout, and HEAD == origin/main
  2. Verifies internal/sim/engine.go SimVersion, site/app.js DEFAULT_TAG, site/index.html version, desktop/electron/package.json version, and CHANGELOG.md section match <X.Y.Z>
  3. Verifies GitHub Actions CI (ci.yml) completed with conclusion=success on exact HEAD SHA
  4. Creates signed annotated tag (and pushes only if --push is set)
EOF
}

if [ $# -lt 1 ]; then
  usage >&2
  exit 2
fi

TAG=""
DRY_RUN=0
DO_PUSH=0
REPO="dolfbarr/birthseed"

while [ $# -gt 0 ]; do
  case "$1" in
    -h|--help)
      usage
      exit 0
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    --push)
      DO_PUSH=1
      shift
      ;;
    --repo)
      if [ $# -lt 2 ]; then
        echo "ERROR: --repo requires owner/repo argument" >&2
        exit 2
      fi
      REPO="$2"
      shift 2
      ;;
    v*)
      if [ -n "$TAG" ]; then
        echo "ERROR: unexpected extra argument: $1" >&2
        exit 2
      fi
      TAG="$1"
      shift
      ;;
    *)
      echo "ERROR: unknown argument: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

if [[ ! "$TAG" =~ ^v([0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?)$ ]]; then
  echo "ERROR: invalid SemVer tag '$TAG' (expected vMAJOR.MINOR.PATCH[-prerelease])" >&2
  exit 2
fi
VERSION="${BASH_REMATCH[1]}"

if ! command -v gh >/dev/null 2>&1; then
  echo "ERROR: GitHub CLI (gh) is required to verify remote CI status" >&2
  exit 1
fi

if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
  echo "ERROR: tracked files have uncommitted changes; commit or clean before tagging" >&2
  exit 1
fi

BRANCH="$(git rev-parse --abbrev-ref HEAD)"
if [ "$BRANCH" != "main" ]; then
  echo "ERROR: must tag from 'main' branch (currently on '$BRANCH')" >&2
  exit 1
fi

HEAD_SHA="$(git rev-parse HEAD)"
ORIGIN_SHA="$(git rev-parse origin/main 2>/dev/null || true)"
if [ -z "$ORIGIN_SHA" ] || [ "$HEAD_SHA" != "$ORIGIN_SHA" ]; then
  echo "ERROR: HEAD ($HEAD_SHA) does not match origin/main ($ORIGIN_SHA). Run 'git push origin main' first and wait for CI." >&2
  exit 1
fi

SIM_VERSION="$(sed -n 's/^const SimVersion = "\([^"]*\)"/\1/p' internal/sim/engine.go)"
if [ "$SIM_VERSION" != "$VERSION" ]; then
  echo "ERROR: internal/sim/engine.go SimVersion='$SIM_VERSION' does not match tag version '$VERSION'" >&2
  exit 1
fi

SITE_TAG="$(sed -n "s/.*DEFAULT_TAG = '\([^']*\)'.*/\1/p" site/app.js | head -n 1)"
if [ "$SITE_TAG" != "$TAG" ]; then
  echo "ERROR: site/app.js DEFAULT_TAG='$SITE_TAG' does not match tag '$TAG'" >&2
  exit 1
fi

SITE_HTML_VERSION="$(sed -n 's/.*"softwareVersion":[[:space:]]*"\([^"]*\)".*/\1/p' site/index.html | head -n 1)"
if [ "$SITE_HTML_VERSION" != "$VERSION" ]; then
  echo "ERROR: site/index.html softwareVersion='$SITE_HTML_VERSION' does not match tag version '$VERSION'" >&2
  exit 1
fi

SITE_NAV_TAG="$(sed -n 's/.*id="nav-version-pill">\([^<]*\)<.*/\1/p' site/index.html | head -n 1)"
if [ "$SITE_NAV_TAG" != "$TAG" ]; then
  echo "ERROR: site/index.html nav-version-pill='$SITE_NAV_TAG' does not match tag '$TAG'" >&2
  exit 1
fi

ELECTRON_VERSION="$(sed -n 's/^[[:space:]]*"version":[[:space:]]*"\([^"]*\)".*/\1/p' desktop/electron/package.json | head -n 1)"
if [ "$ELECTRON_VERSION" != "$VERSION" ]; then
  echo "ERROR: desktop/electron/package.json version='$ELECTRON_VERSION' does not match tag version '$VERSION'" >&2
  exit 1
fi

TMP_NOTES="$(mktemp)"
trap 'rm -f "$TMP_NOTES"' EXIT
python3 scripts/extract_changelog.py "$VERSION" CHANGELOG.md "$TMP_NOTES"

if [ "$DRY_RUN" -eq 0 ]; then
  if git rev-parse -q --verify "refs/tags/$TAG" >/dev/null; then
    echo "ERROR: local tag '$TAG' already exists" >&2
    exit 1
  fi
  if [ -n "$(git ls-remote --tags origin "refs/tags/$TAG")" ]; then
    echo "ERROR: remote tag '$TAG' already exists on origin (never rewrite published tags)" >&2
    exit 1
  fi
fi

CI_PASS_ID="$(gh run list -R "$REPO" --workflow ci.yml --commit "$HEAD_SHA" --limit 10 \
  --json databaseId,status,conclusion \
  --jq '[.[] | select(.status == "completed" and .conclusion == "success")][0].databaseId // empty')"

if [ -z "$CI_PASS_ID" ]; then
  echo "ERROR: no completed green CI (ci.yml) run found on $REPO for commit $HEAD_SHA" >&2
  echo "Wait for 'CI (main)' to complete with conclusion=success before tagging $TAG." >&2
  exit 1
fi

if [ "$DRY_RUN" -eq 1 ]; then
  echo "OK (dry-run): tag=$TAG version=$VERSION head=$HEAD_SHA ci_run=$CI_PASS_ID repo=$REPO"
  exit 0
fi

git tag -s "$TAG" -m "Birthseed $TAG"
echo "Created signed annotated tag $TAG at $HEAD_SHA (verified by CI run $CI_PASS_ID)"

if [ "$DO_PUSH" -eq 1 ]; then
  git push origin "$TAG"
  echo "Pushed $TAG to origin; monitor Release workflow with: gh run list -R $REPO -L 3"
fi
