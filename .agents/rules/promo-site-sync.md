---
trigger: always_on
description: Enforce zero-drift synchronization between Birthseed WebUI/Desktop, the public promo site (site/), and the WASM browser demo (site/demo/).
---

## Birthseed Promo-Site & WASM Demo Sync Rule

The public release portal (`site/`) and browser WebAssembly demo (`site/demo/`) are first-class mirrors of the Birthseed Editorial-Analytics Workstation and MUST remain strictly synchronized on every release or visible UI change.

### Mandatory Invariants
1. **Shared Design System Tokens (`design/tailwind.theme.css`):**
   - `site/` MUST consume the exact same canonical Light Editorial (`:root, [data-theme="light"]`) and Obsidian Dark (`[data-theme="dark"], [data-theme="obsidian"]`) token definitions in `design/tailwind.theme.css` — zero duplicated hex palettes.
2. **1:1 Icon & Favicon Parity:**
   - `site/assets/icons.svg` MUST be byte-identical to `internal/webui/assets/icons.svg`.
   - `site/assets/favicon.svg` MUST be byte-identical to `internal/webui/assets/favicon.svg`.
   - Add any new `1.5px`-stroke Lucide symbols to `internal/webui/assets/icons.svg` first and copy byte-for-byte to `site/assets/icons.svg`.
3. **Pure Tailwind CSS v4 (Zero Magic Values):**
   - `design/site.tailwind.input.css` MUST stay `<= 200 LOC` with zero magic colors, lengths, durations, z-index integers, or raw data URIs.
   - Zero arbitrary Tailwind `[...]` bracket utilities, zero unregistered `(--token)` shorthands, and zero inline `style="..."` attributes in `site/{index,404,privacy}.html`, `site/demo/index.html`, and `site/app.js`.
   - Compiled `site/styles.css` MUST stay byte-identical to `./design/node_modules/.bin/tailwindcss -i design/site.tailwind.input.css -o site/styles.css`.
4. **Zero-Drift WASM Browser Demo (`site/demo/`):**
   - Never hand-edit `site/demo/index.html`. Always regenerate deterministically from `internal/webui/assets/index.html` via `make sync-site-demo` (`node scripts/sync_site_demo.mjs --write`) and verify `node scripts/sync_site_demo.mjs --check`.
5. **Bilingual Copy, Version & Real Downloadability:**
   - `EN` and `RU` copy in `site/index.html` and `site/app.js` MUST stay in 100% key parity and accurately reflect the shipped release feature set.
   - `site/app.js` `DEFAULT_TAG`, `site/index.html` `"softwareVersion"`, `#nav-version-pill`, and `#footer-version-pill` MUST match `SimVersion` (`v<SimVersion>`).
   - Desktop download cards MUST list only architectures actually built by `.github/workflows/release.yml` (`Linux x64`, `macOS arm64`, `Windows x64`), never reject a published `/releases/latest` response older than `DEFAULT_TAG`, and hide any optional asset button absent from live release assets (zero 404 download buttons).
6. **Fresh Light & Dark Screenshots (`<= 512 KiB`):**
   - Every referenced capture in `site/assets/shots/` MUST exist as paired Light Editorial / Obsidian Dark PNGs, stay `<= 512 KiB`, and be refreshed on visible workstation UI changes.

### Mandatory Verification Gate
Before merging or tagging any release or UI change touching `design/`, `internal/webui/`, or `site/`:
- `make build-css` (compiles both `internal/webui/assets/styles.css` and `site/styles.css`)
- `make check-css` (`stylelint` + `node scripts/check_css_magic_values.mjs` -> 0 violations)
- `node scripts/check_design_system.mjs` (0 violations)
- `make check-site-sync` (`node scripts/check_site_sync.mjs` -> PASS)
- `BIRTHSEED_PROMO_URL=...` Playwright `webui-tests/e2e/promo_site.spec.mjs` (100% PASS, 0 overlaps, 0 axe-core WCAG AA violations)
