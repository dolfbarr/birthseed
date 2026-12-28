# Birthseed Release, Packaging & Playtest Runbook

- **Status:** Active / Canonical
- **Applies To:** `v4.8.x+` (Forward-Only SemVer)
- **Related Docs:** [GIT_AND_GH_WORKFLOW.md](./GIT_AND_GH_WORKFLOW.md), [CICD_AND_QUALITY_GATES.md](./CICD_AND_QUALITY_GATES.md), [LOCAL_SETUP.md](./LOCAL_SETUP.md)

Operational checklist for preparing, playtesting, packaging, and tagging a Birthseed release. Release history is strictly **forward-only** (never rewrite published tags or push `main` and a release tag simultaneously).

---

## 1. Version & Metadata Synchronization

Update all version-bearing files atomically in the release prep PR (enforced by `scripts/tag_release.sh`, `scripts/check_site_sync.mjs`, and `scripts/check_docs_sync.mjs`):

1. **`internal/sim/engine.go`:** Set `const SimVersion = "X.Y.Z"`.
2. **`desktop/electron/package.json`:** Set `"version": "X.Y.Z"`.
3. **`site/app.js`:** Update `DEFAULT_TAG = 'vX.Y.Z'`.
4. **`site/index.html`:** Update JSON-LD `"softwareVersion": "X.Y.Z"` and `#nav-version-pill` (`vX.Y.Z`).
5. **`CHANGELOG.md`:** Promote `[Unreleased]` entries under `## [X.Y.Z] - YYYY-MM-DD` (validated by `scripts/extract_changelog.py`).
6. **Canonical Docs:** Keep `README.md` and `SECURITY.md` aligned with the active `vX.Y` release line, and verify `docs/modding/PACK_SDK_GUIDE.md` `engine_compat` accepts `SimVersion`.

If UI, CSS, WASM demo, or icons changed, rebuild and sync the promo site before verification:

```bash
make build-css
make build-webui
make sync-site-demo
node scripts/check_site_sync.mjs
node scripts/check_docs_sync.mjs
```

---

## 2. Full Pre-Release Verification Gate

Run all automated engineering gates on the release branch before merging to `main`:

```bash
make verify                                         # Go lint/DAG/determinism/coverage + TS/CSS/deadcode/dupl/wiregen/i18n/ast-grep/site/Storybook
make vulncheck                                      # govulncheck security advisory scan
make test-property                                  # rapid + fast-check property invariants
```

Verify documentation and site drift guards explicitly:

```bash
node scripts/check_docs_sync.mjs
node scripts/check_site_sync.mjs
node scripts/check_no_js_sources.mjs
```

---

## 3. Playtest, Balance & Empirical Calibration Verification

Run deterministic simulation quality, calibration, and scripted playthrough suites:

```bash
# Regenerate 19-scenario multi-year playthrough report (docs/playthroughs/latest.md)
make playthrough

# Regenerate balance report (docs/design/BALANCE_CURVES_AND_CEILINGS.md)
make balance

# Strict N=10,000 empirical calibration + 7-archetype & 5-preset autopilot Monte Carlo
make balance-strict

# Verify WorldData SQLite Schema sync (zero drift against embedded packs)
make ingest
```

Optional interactive and visual playtest checks before major/minor releases:

```bash
make playtest                                       # Interactive launch helper (scripts/playtest.sh)
make shots                                          # Headless TUI PNG captures -> inspect docs/playthroughs/screenshots/*.png visually
```

---

## 4. Desktop Electron Packaging & Launchability Verification

Validate the real packaged Electron desktop artifact (proving the bundled pure-Go sidecar boots cleanly without `BIRTHSEED_SIDECAR_BIN` override and renders `#hud-identity` with exit code 0):

```bash
# Builds pure-Go sidecar, compiles Electron dist/, packages Linux AppImage, and runs verify_desktop_package.mjs
make package-desktop-linux

# Or verify an unpacked Linux directory directly under headless Xvfb (as in verify.yml)
pnpm --dir desktop/electron run pack:linux:dir
xvfb-run -a node scripts/verify_desktop_package.mjs --unpacked=desktop/electron/release/linux-unpacked --no-sandbox

# Validate Homebrew, Scoop, Winget, AUR, itch.io, and SteamPipe packaging generators
make packaging-dry-run
```

For manual artifact verification (`AppImage`, `.deb`, `.rpm`):

```bash
node scripts/verify_desktop_package.mjs --release-dir=desktop/electron/release
```

---

## 5. CI-First Two-Step Release Tagging (`scripts/tag_release.sh`)

Never push `main` and a release tag at the same time.

### Step 1: Merge & Push `main`, Wait for Green CI
1. Merge the verified release PR into `main` with a signed commit (`git commit -S`).
2. Push `main`:
   ```bash
   git push origin main
   ```
3. Wait for remote `CI (main)` (`ci.yml` -> `verify.yml`) to reach `status=completed` and `conclusion=success` on the exact `HEAD` commit SHA:
   ```bash
   gh run list -R dolfbarr/birthseed --workflow ci.yml -L 5
   ```

### Step 2: Dry-Run & Publish Signed Release Tag
1. Verify all preconditions (clean `main`, `HEAD == origin/main`, `SimVersion`/`site/`/`desktop/electron`/`CHANGELOG.md` exact match, green `ci.yml` run on `HEAD`):
   ```bash
   ./scripts/tag_release.sh vX.Y.Z --dry-run
   ```
2. Create the SSH/GPG-signed annotated tag and push it to trigger `.github/workflows/release.yml`:
   ```bash
   ./scripts/tag_release.sh vX.Y.Z --push
   ```
3. Monitor `release.yml` completion and verify published release artifacts (`6` static CLI platform archives, Electron desktop packages, `birthseed_<tag>_sdk.tar.gz`, `SHA256SUMS.txt`, keyless Cosign signature `SHA256SUMS.txt.sigstore.json`, CycloneDX SBOMs `*.cdx.json`, and GitHub build provenance attestations):
   ```bash
   gh run list -R dolfbarr/birthseed --workflow release.yml -L 3
   ```

### Rollback / Patch-Forward Policy
Published release tags are immutable (`overwrite_files: false` in `release.yml`). If a post-release defect is found, fix it on a new branch, bump to `vX.Y.(Z+1)`, and repeat Steps 1–2. Never delete or force-push an existing tag.
