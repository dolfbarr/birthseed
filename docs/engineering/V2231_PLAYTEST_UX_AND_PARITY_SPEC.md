# Birthseed `v2.23.1` Playtest Remediation, Editorial-Analytics UX Overhaul, Test Parity & Promo Site Alignment Specification

- **Status:** Active — P0 Priority (blocks Waves O–R `v2.24.0`–`v2.27.0`)
- **Target Release:** `v2.23.1`
- **Active Branch / Worktree:** `fix/v2231-proper-world-map` (`.worktrees/fix-v2231-world-map`)
- **Stitch Design System:** Clean Unified Project `14809272388822417453` (`Birthseed v2.23.1 — Final Unified Design & Promo Site`, design system `assets/14065964392971690118`, 8 canonical unified desktop + promo screens; supersedes earlier exploratory draft project `7381111679083399760`)
- **Origin:** Live Electron playtest of `v2.23.0` (`birthseed_v2.23.0_linux_x86_64.AppImage`) — 39 user-annotated screenshots and direct UX review feedback across gameplay logic, localization, layout, iconography, information architecture, testing, and storefront alignment.

---

## 1. Root-Cause Bug Inventory (Gameplay, RPC, Eligibility & Data)

### 1.1 Broken Simulation Transport, Auto-Play, Auto-Resume & Autopilot
| Defect | Root Cause | Fix Contract |
| :--- | :--- | :--- |
| **`Start` / Play fails immediately with `expected_seq X != head_seq Y (-32002)`** | `actions.js` read non-existent `res.head_seq` instead of `CommandReceiptDTO.NewSeq` (`res.new_seq`); `rpc.js` WS rejection threw bare `new Error(...)` stripping `e.code`; `actions.js` checked `-32004` instead of `-32002` (`CodeSeqMismatch`); `sim.step_until_boundary` drifted `headSeq` when `TicksExecuted == 0`. | Preserve `e.code` via `makeRPCError(frame.error)`; update `state.headSeq = res.new_seq ?? res.head_seq ?? state.headSeq`; guard `step_until_boundary` `headSeq` increment; auto-resync + transparent retry on `-32002`/`-32004`; never display raw RPC error codes (`-32001`, `-32002`, `expected_seq`) in user toasts. |
| **Unreadable `[missing:] (-32001)` toast errors** | `dispatcher.go` rendered empty `TextRef` keys on `ActionBlockedError`. | Centralize human-readable localized error formatting in `internal/sim/error_l10n.go`, `internal/server/dispatcher.go`, and `rpc.js` (`formatRPCError`). |
| **Auto-Play does not resume after resolving an event** | `actions.js` read `delta.stopped_by_interrupt` instead of `delta.paused_by_interrupt` and cleared auto-play permanently on interrupt. | Track `state.resumePlayAfterInterrupt`: set `true` when Auto-Play pauses for a decision modal, automatically resume Play immediately after `resolve_event` succeeds; clear on explicit manual Pause. |
| **Autopilot toggle does nothing** | `toggleAutopilot()` never started Play, and `stepLoop` aborted before `advanceTicks(1)` whenever pending interrupts existed, preventing backend autopilot interrupt resolution from running. | Toggling Autopilot ON starts Play automatically; `stepLoop` passes through to `advanceTicks(1)` while Autopilot is enabled so engine-side autopilot resolves interrupts cleanly. |

### 1.2 Broken Controls, Queries & Domain Logic
1. **2-year-old toddler showing 27 `A1` languages**: `CEFRBand(0)` returned `"A1"` and `query.identity` returned the full language catalog. Fixed: `CEFRBand(0) == ""` (`internal/domain/modern/languages_v140.go`), `query.identity` returns strictly acquired/native/active languages (`fluency > 0 || is_native || is_active`).
2. **Child able to change adult gender/orientation identity**: Added `age_years`, `birth_registered`, `can_edit_identity`, `show_adult_identity` on `query.identity`; hide adult romantic/sexual orientation completely below age 13 and gate identity edits below eligible age.
3. **Chronicle `☆` bookmark button non-functional & awkward `"Load Older Entries"` button**: Wire delegated click handler on `#chronicle-list` for `.chron-star-btn` with persistence & Bookmarked filter sync; replace `"Load Older Entries"` button with automatic `IntersectionObserver` infinite scroll.
4. **Politics tab permanently stuck / broken**: `actions.js` queried non-existent `query.civic_office` instead of `query.civic`. Fixed both frontend (`query.civic`) and server alias (`query.civic_office -> query.civic`).
5. **17 broken/mismatched buttons & payloads**: Fixed `timeline.fork` (activate forked branch cleanly), `timeline.diff` (`branch_a_id`/`branch_b_id` + `delta_ba`), `renderStructuredPreview` (`error_text`), `change_gender_identity -> transition_step`, `church_tax_opt_out`, `preventive_screening`, `family_plan` (`kind: 'toggle_ttc'`), `target_iso3` visa/migration params, `refinance_loan`, `draw_sbloc`/`draw_heloc`, `buy_bond` (`principal`), `manage_term_life` (`action: 'enroll'`), `survival_curve` in `renderLegacyHub`, `buyout_value.minor_units`, and light-theme check (`resolveEffectiveTheme()`) for emblem/village SVG rendering.
6. **Backend age/cash gates**: Enforced `set_lifestyle < 18` (`ActionStatusAgeLocked`), `church_tax_opt_out < 16`, `toggle_ritual` cash check + `min_age`/`available`/`lock_reason` on `RitualRowView` and `query.items`.
7. **New Life incorrectly listed as a Timeline Branch**: Strictly separate **Current Life Branches** (`rootOf(tl) === activeRoot` via `parent_id`) from **Other Saved Lives** (`rootOf(tl) !== activeRoot`) and display human parent names instead of raw `tl-...` IDs.
8. **Remittances listing local relatives**: Filter `QueryRemittances` strictly to kin actually living abroad (`r.Abroad == true`) with localized `relation_label` / `sponsorship_label`.

---

## 2. World Map Overhaul (Natural Earth 110m Vector Choropleth)

- Replace placeholder schematic map with authentic **Natural Earth 110m Admin-0** geometry (`Public Domain / CC0`, Šavrič 2011 Equal Earth / Robinson-style projection via `tools/ingest/world_map_geo.go` -> `internal/webui/assets/js/world_geo_data.js`, `114.9 KiB`: `186` Birthseed ISOs, `174` real country polygons, `31` clickable microstate/island markers, globe silhouette + graticules).
- `WireWorldCountries` returns all **186** catalog countries (active SimLOD + full world catalog, bilingual EN/RU).
- Interactive zoom, pan, region quick-jump chips, crisp hover pill, **1-line localized overlay gameplay-impact explainer**, dynamic numeric color-ramp legend, and clear labeled actions (`Inspect Country`, `Check Visa`, `Relocate`).

---

## 3. Editorial-Analytics Stitch Design System & UX Refinements

All desktop screens conform consistently to **`Birthseed Editorial-Analytics`** (`projects/7381111679083399760`, 13 screens): Light Editorial (`#FAF9F6` canvas, `#FFFFFF` `1px`-bordered cards, `#0369A1` cerulean accent) and Obsidian Dark (`#090E1A` canvas, `#0F172A` cards, `#38BDF8` accent), plus Parchment, Nordic, and High-Contrast themes with OS `prefers-color-scheme` auto-sync.

### 3.1 Top-Priority User Design Review Directives
1. **Zero Duplicate Stats in Topbar (Single Source of Truth)**: NEVER display `Health`, `Stress`, `Load`, or `Net Worth` pills in the Topbar — they duplicate the Right Sidebar (`Vital Causes`) and Left Sidebar (`Finances & 24m Delta`) and cause horizontal collisions. Topbar Left holds ONLY `Name · Age · City, Country` and `Current Date`; Topbar Center holds ONLY simulation transport (`Play`, speed, `+1m`/`+3m`/`+12m`, `Next Event`, `Autopilot`); Topbar Right holds ONLY `Actions`, **`Save`**, quiet `New Life`, and `Settings`.
2. **Personal Notes as Button + Modal**: Remove inline note text input and `Add Note` button from the Chronicle toolbar; provide a compact secondary **`+ Note` / `+ Заметка`** button (`#btn-add-note`) that opens a lightweight `#dlg-note` modal (textarea, Save/Cancel, Escape & backdrop-click close).
3. **Topbar CTA Hierarchy (`Save` > `New Life`)**: Keep `Play` as the primary transport CTA; in the right cluster place **`Save` / `Сохранить`** (`#btn-save`, backed by `timeline.save` SQLite snapshot flush + inline spinner + localized confirmation toast) as the prominent button, while demoting **`New Life`** (`#btn-launch`) to a quiet secondary/ghost control.
4. **Zero Visual-Noise Parentheses (`(...)`) Everywhere**: Strip redundant parentheses around explanatory/secondary metadata across the entire UI (Close Bonds `Паола Греко · Мать` or muted sub-label instead of `(Мать)`, Eligible Heirs, Family Tree, Remittances, Vital Causes, Moodlets, Wishes, Goals, Hobbies, Countries/Cities, Settings labels). Rely on font size, muted ink color, spacing, and subtle `·` separators.
5. **Remove Timelines / Branches from Main Right Sidebar**: Timelines/branching is an advanced feature and does NOT belong on the main workstation screen. Remove the Right Sidebar Timelines card cleanly; keep `#dlg-timelines` accessible via **Settings -> Tools & Branches**, `F6`, and `"What If? Fork Here"` in the Decision Interrupt Modal.
6. **Prominent Monthly Focus Selector (`set_focus`)**: Keep the interactive **Monthly Focus** selector (Study/Career, Family, Rest, Social/Connections, Health, Projects — age-adapted for youth vs adult) front-and-center in the main workstation Left Sidebar with `1.5px` SVG icons and active highlight, clearly distinct from Living Standard in Health & Lifestyle.
7. **Compact Single-Line Buttons & Non-Crushing Card Headers**: Card-header action buttons stay compact and single-line (`height: 28px`, `padding: 4px 10px`, `white-space: nowrap`, never tall 2-line boxes); `.card-head` wraps cleanly (`flex-wrap: wrap; gap: 6px 10px`) so wide status pills never crush card titles into narrow multi-line stacks.
8. **Visible Semantic Emerald Green (`#15803D` / `#34D399`)**: Use crisp accessible editorial emerald green consistently across the design system (Light `#15803D` / `#ECFDF5`, Dark `#34D399`) for Health bars, Positive Net Surplus / 24m Growth, Active/Verified banking pills, and Strong Close Bonds.
9. **Authentic Natural Earth 110m Vector Map**: Render real Natural Earth 110m coastlines (`world_geo_data.js`, 174 country polygons + 31 microstates) in the production Desktop app and Promo Site screenshots — never low-poly schematic placeholders.

### 3.2 Information Architecture, Decluttering & Progressive Disclosure
- **Single-Row Decluttered Topbar**: Remove `WS: LIVE`, cryptic `Int$`/`Nom`/`2026` pills, and inline Theme/Lang/Audio/Tools/Timelines toggles (moved into the 5-Tab Settings Modal). Replace bare `»` with labeled **`Next Event` / `До события`**.
- **Single Version Indicator**: Show version in ONE place (`#footer-version`); remove duplicate version strings from Left Sidebar and Electron titlebar.
- **Clickable `<kbd>` Footer & Consistent Hotkeys**: Convert `#footer-hotkeys` into 5 clickable action pills with styled `<kbd>` badges (`Space` +1m, `/` Actions, `F5` New Life, `B` Book/Log, `F2` Settings). Remove stray `[W]` badges and duplicate `All Actions` buttons.
- **Focused Decision Interrupt Modal (`#dlg-interrupt`)**: Move pending event choices out of inline Chronicle cards into a centered decision modal (`1–9` hotkeys, auto-resume indicator pill, `"What If? Fork Here"`).
- **Context-Aware Action Command Center (`#dlg-actions`)**: Powered by live `query.actions_hub` (refreshed on open and execution), defaulting to **`Available Now (N)`** with a **`Show Locked (M)`** toggle showing human lock reasons, 8 localized category tabs, sticky non-overlapping search, upfront preview, and zero raw JSON in normal play.
- **5-Tab Settings Modal (`760px`, Zero Double Scrollbars)**: Tabs: *Appearance & Language*, *Money & Units* (clear radio cards for Nominal vs 2026 Constant Prices replacing `Int$`), *Gameplay & Pacing*, *Audio*, and *Tools & Branches*. Enforce `dialog.modal-dialog { overflow: hidden; }` with single internal scroll container and universal backdrop-click close (`e.target === dlg`) on all non-mandatory modals.
- **Life & Lifestyle Overhaul**: Elevate **Living Standard** and **Weekly Life Rhythm** to the top of `Health & Lifestyle`; purge all `BW` jargon -> **`Load` / `Нагрузка`** with `(i)` tooltip; replace static `5000` custom goal input with a dynamic, self-explanatory **10-Metric Custom Goal Builder**.
- **PDF Life Album Relocation**: Move PDF export out of Typology into a unified **Export (`PDF / Markdown / JSON`)** menu in `Story -> Life Book` (plus `#dlg-death`).
- **3-Tier Progressive Disclosure**: Hide or lock minor-ineligible actions/panels (`<18` lifestyle/estate/politics/business/banking/romance, `<13` orientation, `<16` church tax); replace cluttered empty tables on opt-in verticals (Garage/Motorsport, Street Racing, Gambling, Crime, Family Office, Businesses, Hospitality, Creative Studio, Inventor Lab, Pro Sports, Idol/Symphony, Politics, Remittances) with tasteful **Discover / Unlock** invitation cards while preserving all existing test DOM IDs.
- **Meaningful Sidebar Telemetry & Compact Modals**: Replace flatline toddler wealth graph with an informative **24-Month Net Worth & Vital Delta** card; fix `.chron-row` 3-column full-width layout; fix `.launch-main-col > .center-tabs { flex: 0 0 auto; }` eliminating empty vertical void on Random Birth; widen `#dlg-death` to `min(880px, 94vw)`; wrap all 10 previously unwrapped tables in `.data-table-wrap`; fix `1024×768` responsive split, `.card-grid-2`, `.select-input`, Electron titlebar tokens, and `rem`-based UI Font Scale.
- **Loading States System**: Replace every raw `"Loading operations telemetry..."` / `"Loading..."` string with content-shaped animated **Skeleton Loaders** (`kpi-table`, `profile`, `cards`, `map`, reduced-motion-safe) and **Inline Button Spinners** (`aria-busy="true"`).
- **SVG Icon System & Explained Codes**: Upgrade `icons.svg` to crisp `stroke-width="1.5"` geometric icons (+31 new symbols); eliminate all raw Unicode dingbats (`✦`, `◇`, `✎`, `★`, `☆`, `♪`, `»`, `■`, `†`, `□`) and legacy terminal `[Bracket]` button labels; explain 4-letter typology codes (`RSKM`/`GBKC`) with an interactive tooltip; localize Russian age pluralization (`72 года`, `9 лет`).
- **100% EN/RU Localization & Zero-Tofu Currency Glyphs**: Zero English leaks in RU and zero raw `snake_case` tokens across all tabs, subtabs, modals, tooltips, and toasts (`packs/modern-2026/locale/v2231_ui_{en,ru}.yaml` + `i18n_ui.js`); expand monospace/sans font fallback stacks and sanitize the 5 Linux zero-coverage currency symbols (`؋ -> AFN `, `৳ -> BDT `, `﷼ -> IRR `, `៛ -> KHR `, `֏ -> AMD `) in `format.js` without modifying `world_earth.yaml` (`WorldDataHash` preserved).

---

## 4. TUI-to-Desktop & Electron Test Parity Architecture

Port full TUI testing rigor (`layout_test.go`, `i18n` parity, golden/visual checks) onto Desktop WebUI and Electron:
1. **Go Server/Wire Contract Layer (`internal/server/v2231_webui_contract_test.go`, `internal/sim/v2231_world_map_test.go`, `tools/ingest/world_map_geo_test.go`)**: Static+live scan verifying every `rpc('query.*')` call in WebUI JS resolves cleanly on live `server.Server`, plus age-gating, language filtering, `timeline.save`, `query.actions_hub`, and 186-country Natural Earth invariants.
2. **Real Executing WebUI JS Unit Layer (`webui-tests/unit/*.test.mjs`)**: Direct Node execution tests covering `rpc.js` error preservation, `new_seq` / `-32002` auto-resync, Play auto-resume after interrupt, Autopilot auto-start & interrupt pass-through, EN/RU i18n parity & zero-`snake_case`, currency glyph sanitization, Chronicle bookmarking, single version indicator, and 186-country vector map geometry.
3. **Full Playwright Chromium E2E Matrix (`webui-tests/e2e/*.spec.mjs`)**: Exhaustive automated checks across all 5 tabs, 27 subtabs, and 7 modals in **both EN and RU** asserting: zero English leaks in RU, zero raw `snake_case`, zero `-32001`/`-32002`/`expected_seq` toasts, zero double scrollbars, zero text overlap/clipping at `1280×800` & `1024×768`, zero tofu currency glyphs, working Start/Play/Auto-Resume/Autopilot/Save/Note-Modal/Star/Infinite-Scroll/Backdrop-Close/Footer-Shortcuts, and minor progressive-disclosure enforcement.
4. **Electron Runtime & CI Integration (`desktop/electron/test/sidecar_runtime.test.mjs`, `desktop/electron/e2e/electron.spec.mjs`, `.github/workflows/verify.yml`)**: Verify real sidecar launch, frameless chrome tokens, single version badge, OS theme sync, and wire `electron-e2e` into CI (`verify.yml`).
5. **Visual Verification Gate**: Capture fresh live Chromium PNG screenshots of every redesigned Desktop screen and inspect every image before release sign-off.

---

## 5. Promo Site (`site/`) Editorial-Analytics Redesign & Alignment

Align the public storefront (`site/index.html`, `site/styles.css`, `site/app.js`, `site/privacy.html`, `site/404.html`, `site/assets/`, `site/demo/`) with the new `v2.23.1` **`Birthseed Editorial-Analytics`** design language:
- **Unified Design Tokens & Auto System Theme**: Apply exact Light Editorial (`#FAF9F6`/`#FFFFFF`/`#0369A1`) and Obsidian Dark (`#090E1A`/`#0F172A`/`#38BDF8`) tokens with automatic OS `prefers-color-scheme` default + clean manual toggle, `1.5px` geometric SVG icons (zero raw dingbats), and zero visual-noise parentheses around secondary copy.
- **Primary Electron Desktop CTA & Clean Downloads UX**: Keep Electron Desktop App (`Linux AppImage / .deb / .rpm`, `macOS`, `Windows`) as the primary Hero CTA and clean 3-OS card selector, separating Terminal CLI / Mod SDK cleanly with non-confusing OS switching.
- **Fresh Theme-Synced `v2.23.1` Screenshots**: Replace stale `site/assets/` screenshots with paired Light & Dark `v2.23.1` Desktop workstation captures (showing the new Editorial-Analytics shell, Natural Earth 186-country choropleth map, Monthly Focus sidebar, Decision Modal, and 5-Tab Settings) that swap automatically with system/selected theme.
- **Refreshed Adult Interactive Demo (`site/demo/`)**: Sync the browser showcase with `v2.23.1` assets so prospective players experience the exact redesigned workstation before downloading.
- **Playwright Storefront Overlap & Theme Gate**: Verify zero layout overlap, clean responsive breakpoints, and Light/Dark image swap in Playwright.
