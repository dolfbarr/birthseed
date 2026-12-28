# Birthseed Desktop / WebUI UI/UX Research Audit (`v3.2.0` / `HEAD 60f678f2`)

> **Status (`2026-12-28` — Historical / Substantially Remediated):** Point-in-time `v3.2.0`–`v3.2.1` Desktop UI/UX audit. Remediated across `v3.2.2` and `v4.6.0`–`v4.8.0` (Tailwind CSS v4 `ADR-0007`, strict TypeScript `ADR-0006`, `ui_kit.ts` consolidation, and Stitch Business Command Center); residual items are tracked in [`ROADMAP.md` §1e](../architecture/ROADMAP.md#1e-engineering-qa-uiux--code-audits-reconciliation-docsengineering).

- **Date:** 2026-12-27
- **Audited Commits:** Live Chromium & Electron Desktop captures at `b7f9751c` (`v3.2.0`); all code citations and status re-verified against live `main` `HEAD` (`60f678f2`, `v3.2.1` playtest polish).
- **Scope:** `design/tokens.json`, `design/DESIGN.md`, `internal/webui/assets/styles.css`, `internal/webui/assets/index.html`, `internal/webui/assets/icons.svg`, all WebUI JS modules (`ui_kit.js`, `render_*.js`, `i18n_ui.js`, `format.js`, `tutorial.js`, `state.js`, `main.js`, `actions.js`, `desktop_chrome.js`, `boot_prepaint.js`), and 36 live Chromium + Electron PNG captures across EN/RU, Light/Obsidian Dark, and `1280x800` / `1024x768` / `960x700` / `900x650`.
- **Delta Already Fixed Between `b7f9751c` and `60f678f2` (Excluded from Open Items):**
  1. Center-pinned `#opps-card` (previously consuming ~32% of center viewport height across all tabs) was relocated into `#notif-drawer` (`render_panels.js#L139-L163`).
  2. Mixed Latin `За 11m:` badge was fixed to `За ${spanTicks}м` (`render_hud.js#L216`).
  3. `Inventory` (`Имущество`) subtab was moved from `People & Power` back to `Money` (`index.html#L293`, `actions.js#L99`).
- **Every finding below is verified STILL LIVE on `HEAD` (`60f678f2`).**

---

## Executive Summary

| Severity | Count | Core Themes |
| :--- | ---: | :--- |
| **P0** | 12 | Numeric KPI overflow on high-nominal currencies, `1024x768` RU bottombar overlap/clip, mid-word Cyrillic `.kv-row` breaks, hard-clipped `.sub-nav` pills, 47 broken modal footers (`space-between`), hardcoded `$` in non-USD runs, false-positive red "Discreet Mode Recommended" on cis-hetero actors, unwired Save Manager Rename/Delete, missing `confirmDialog()` on 9+ irreversible actions, Launch/Main Menu `data-boot-menu` race, duplicated Death Modal summary pushing Heir/Continue buttons off-screen |
| **P1** | 16 | 93 hand-rolled `.kpi-box` bypassing `ui_kit.kpi()`, 14 modals without pinned `.modal-foot`, 126 `.cmd-primary` overuse, deformed 2-line `9999px` legal pill, blank voids in Main Menu & Settings, World Atlas 4-row toolbar bloat, 5.3–6.8px Sankey micro-text, mixed card-header typography, fixed `px` font-scale bypasses, native `<select>` chevron hardcoded gray across 8 themes, green semantic overload, modal focus landing on Close `X`, keystroke DOM destruction breaking IME |
| **P2** | 13 | 24 off-scale `border-radius` violations (`5/9/10px`), duplicate SVG sprite icons, missing `tabular-nums`, unexplained financial/sim acronyms, stale `tutorial.js` copy, trailing periods, `aria-expanded` not reset on `Esc`, non-focusable clickable vitals/atlas rows |
| **P3** | 3 | Instrument FX note on Equities table, Main Menu weekly code copy button, consistent search-field icons |

---

## Pillar 1 — Component & Pattern Reuse

1. **[P1] 93 hand-rolled `.kpi-box` elements bypass `ui_kit.kpi()`**
   - `render_center.js` (30), `render_power.js` (20), `render_profile.js` (15), `render_capital.js` (15), `render_hud.js` (13). Only `render_money.js` consistently uses `ui_kit.kpi()`.
   - Causes inconsistent subline wrapping, missing `resolveText()` unwrapping, missing `.kpi-sub-text` ellipsis wrappers, and class collisions (`render_power.js#L510` puts both `kpi-val kpi-val-text` on one element).
2. **[P1] Core `ui_kit.js` primitives (`card`, `badge`, `button`, `modalShell`) are underused**
   - `render_launch.js`, `render_tools.js`, and `tutorial.js` have **zero** imports from `ui_kit.js`.
   - `render_hud.js` imports only `resolveText` and `infoPopover`; `render_panels.js` imports only `resolveText` and `emptyState`.
   - `render_center.js#L455` hand-rolls `.discover-card` instead of `emptyState()`.
3. **[P0] 47 `modal-footer-inline` instances violate `DESIGN.md §6.5` / `tokens.json` modal footer spec**
   - `design/tokens.json#L661-L662` locks `footerAlignment: "flex-end"` and `footerOrder: ["cancel-secondary", "primary-submit"]`.
   - `styles.css#L2155` sets `.modal-footer-inline { justify-content: space-between; }` across 16 `<dialog>` footers in `index.html`, `ui_kit.js#L418`, and 31 in-body footers (`render_profile.js`, `render_center.js`, `render_money.js`, `render_power.js`), stranding `[Close]` and `[Apply & Save]` across a 780px chasm.
   - In `#dlg-person-detail` (`Mother` dossier), the right footer group renders `[Spend Quality Time]` (green primary) to the **left** of `[Assist on Project]` (secondary), inverting `[Secondary] [Primary]` order.
4. **[P1] 14 `<dialog>` modals lack a pinned `.modal-foot` and place submit buttons inside scrolling `.modal-body`**
   - `index.html#L1090-L1240`: `#dlg-education-enroll`, `#dlg-custom-goal`, `#dlg-property-buy`, `#dlg-credit-action`, `#dlg-person-detail`, `#dlg-social-modal`, `#dlg-audit-ledger`, `#dlg-relocate-country`, `#dlg-city-compare`, `#dlg-trip`, `#dlg-lang-course`, `#dlg-career-guide`, `#dlg-career-modal`, `#dlg-auto-invest`. Tall forms push primary submit buttons below the scroll fold.
5. **[P0] Death Modal (`#dlg-death`) duplicates the entire summary card back-to-back, pushing Heir / Continue / New Life buttons off-screen**
   - Live Electron RU capture confirms `#dlg-death` renders the full Name + Generation + Age + Cause of Death + Final Net Worth + Peak Net Worth inside the top shareable card, followed by 3 export buttons, followed IMMEDIATELY by a second identical summary card with the exact same fields — pushing succession / continuation actions below the modal viewport with no pinned `.modal-foot`.
6. **[P1] Severe `.cmd-primary` overuse violates `DESIGN.md §6.2` ("max 1 primary CTA per modal/section")**
   - 126 `.cmd-primary` occurrences across JS/HTML.
   - Career panel stacks 5 simultaneous bright green buttons (`Start Active Job Search` + 4 `Apply` row buttons) and in RU stacks two identical green `Включить поиск работы` buttons vertically (`render_center.js#L2044`). Markets paints every `Trade` row button solid green (`render_center.js#L996`).
7. **[P2] Off-scale `border-radius` drift & SVG sprite duplication**
   - `design/DESIGN.md#L68` forbids `5px`, `9px`, `10px` radii, yet `styles.css` contains 24 violations (`5px` x6, `9px` x8, `10px` x10).
   - `icons.svg` duplicates `i-graduation` (`L45`) and `i-grad` (`L84`) with identical paths, and defines 17 symbols absent from `design/tokens.json#L753-L765`.
8. **[P2] Mixed card-level CTA styles on adjacent cards**
   - `render_profile.js#L388,L422,L429,L435`: adjacent Profile cards mix bordered `.cmd-btn`, borderless `.cmd-ghost` (`Edit Lifestyle`), and a redundant inline `.link-btn` (`Change`) firing the identical `data-jump-lifestyle="1"` handler 20px below.

---

## Pillar 2 — Spacing, Layout Rhythm & Visual Hierarchy

1. **[P0] Numeric KPI values overflow past `.kpi-box` right borders on high-nominal currencies (`IDR`, `JPY`, `VND`, `KRW`)**
   - `render_money.js#L298-L307` injects uncompressed `formatMoney()` strings (e.g., `Rp78,050,371.89`, `-Rp78,050,371.89`, `Rp2,284,040,247.00`) into 4-column `.kpi-strip-4`. `styles.css#L1401-L1409` sets `.kpi-val { white-space: nowrap; }` with no `overflow: hidden; text-overflow: ellipsis;` and no compact formatting for long values.
2. **[P0] `.bottombar` overlap and vertical clip at `1024x768` RU**
   - At `1024x768` RU with active queue/process badges, `[Запланировано 7]` physically overlaps `[? Клавиши]`, and `Birthseed v3.2.0` wraps onto a second line and gets sliced in half at the bottom viewport edge (`styles.css#L2119,L2129,L2161`).
3. **[P0] Broken mid-word Cyrillic wrapping in `.kv-row` labels & card overflow**
   - `styles.css#L1433-L1434` sets `.kv-row > :last-child { flex-shrink: 0; }` with `.kv-row > span:first-child { overflow-wrap: anywhere; }`, shattering `Налоговое резидентство` into `Налогово / е / резидент / ство`.
   - Live Electron E2E confirmed `CARD_OVERFLOW` (`scrollWidth: 392 > clientWidth: 331`, +61px) on the RU `Идентичность и происхождение` card in `Life -> Profile`.
4. **[P0] `.sub-nav` hard-clips right-most pills with zero scroll affordance**
   - `styles.css#L1308-L1318` hides scrollbars (`scrollbar-width: none`) with no edge fade or scroll buttons. In RU at `1024x768` and `1280x800`, right-most sub-tabs clip mid-word (`Наслед…`) with no visual cue that horizontal scrolling exists.
5. **[P1] Deformed 2-line red stadium capsule on Profile (`legal-pill`)**
   - `render_profile.js#L397` omits `.pill-wrap` (`border-radius: var(--radius-md)`), causing a 2-line legal status notice to render with `border-radius: 9999px`.
6. **[P1] Empty-void geometry in Main Menu & Settings Modal**
   - Main Menu `DYNASTY LEGACY` card (`styles.css#L2831`) uses `justify-content: space-between` creating a ~75px blank chasm; `Saved Lives` (`styles.css#L2848`) stretches to ~340px leaving >220px of dead void when 1 save exists.
   - `#dlg-settings` (`styles.css#L2218`) locks `height: min(620px, 84vh)`, leaving ~360px of empty canvas beneath the 3 controls on Tab 1 (`Appearance & Language`).
7. **[P1] World Atlas toolbar bloat (4 stacked rows) & clipped search placeholder**
   - 4 stacked control strips consume ~200px before the map renders; `#atlas-unified-search` (`.u-mw-340`, `render_center.js#L3470`) clips placeholder text mid-word (`Поиск по 186 странам и 1 116 г`).
8. **[P1] Cashflow Sankey SVG text micro-scaling & truncated KPI subtitles**
   - `render_viz.js#L320-L398` uses `viewBox="0 0 820 H"` with `font-size="9.5"`–`11.5`, scaling down to **5.3–6.8px** inside `1024px–1280px` center columns while crowding right-edge labels.
   - KPI subtitles truncate numeric values in both EN (`Debt-to-Income 0....`) and RU (`Пассивный доход: ...`, `Норма сбережений -3.5...`).
9. **[P1] Sidebar Finances imbalance & uneven `.contact-card` action rows**
   - When `historyPts.length < 2`, `Chart` (`btn-view-trajectory`) floats alone above `Trend appears after 2m.` (`index.html#L99-L103`).
   - At `1024px` RU, `Капитал` truncates to `Rp761.8 ты...` (`styles.css#L842`).
   - 2-column `.contact-card` grids (`render_profile.js#L2970`) misalign action rows whenever an occupation wraps to 2 lines (missing `margin-top: auto`).
10. **[P2] Topbar `Actions` collapses to unbordered floating `⌘` at `<=1120px`** (`styles.css#L2386`).

---

## Pillar 3 — Typography & Information Architecture

1. **[P1] Mixed card-header typography & casing within the same grid**
   - Adjacent cards mix `<strong class="card-title">` (Title Case, `1.04rem`, `--text`) and `<div class="section-title">` (ALL-CAPS, `0.82rem`, `--muted-2`) across `Life -> Profile` and `Life -> Career`.
   - Right sidebar `HEALTH & STRESS CAUSES` (`i18n_ui.js#L139`) wraps onto 2 lines in ALL-CAPS, misaligning `Inspect [W]`.
2. **[P1] UI Font Scale range drift & fixed `px` font-size bypasses**
   - Spec specifies `0.85x–1.25x`; `index.html#L817-L822` & `state.js#L392` implement `90/100/115/130%`.
   - `styles.css#L846,L2388,L2390,L3125-L3126` hardcode `11px`–`12px` instead of `rem`, bypassing font scaling completely.
3. **[P1] Green `.unlock-dot` noise on initial boot**
   - 3 of 5 primary tabs and 3–5 subtabs display green dots on turn 1, training players to ignore unlock badges.
4. **[P1] Identical generic flower icon repeated 6x in Close Kin** (`render_panels.js#L30`) adds visual noise without differentiating family roles.
5. **[P1] Redundant `MILESTONES: 1` box & conflicting milestone counts in Life Book** (`render_center.js#L456`: toolbar reports `81 веха` while stat box directly underneath reports `ВЕХИ: 60`).
6. **[P2] Missing `tabular-nums`** on `render_profile.js#L482`, `render_power.js#L424`, `render_center.js#L425`, `styles.css#L1687`.
7. **[P2] Unexplained `Innate Attributes & Soft Caps` dual scale** (`Intellect 11/20 Cap 65` mixes 0–20 attribute with 0–100 skill soft cap inline without explanation).

---

## Pillar 4 — Copy, Microcopy & Terminology (EN & RU)

1. **[P0] Hardcoded USD (`$`) leaking into non-USD playthroughs**
   - Life Book `КАПИТАЛ Δ: -$95,543` (`chronicle_bridge.go#L140-L142`) and Saved Lives `#dlg-save-load` `$5.73M` (`timeline_preview.go#L48`) display USD even in IDR/JPY `local` mode.
   - Creative & Media Studio displays `Load 0 · $0.00`, `Бюджет: $1,000.00` (`wire_v270.go#L999,L1033,L1355`).
   - `render_center.js#L3738,L3747,L3755` hardcode `$10,000` / `$5,000` / `$250,000`; `render_tools.js#L26` hardcodes `$`; `i18n_ui.js#L421,L819` & `render_capital.js#L162` hardcode `$0.00`.
2. **[P0] False-positive red "Discreet Mode Recommended" legal banner on cisgender heteroromantic characters** (`render_profile.js#L397`).
3. **[P1] Untranslated English / internal jargon in EN & RU UI**
   - Russian Command Palette preview pill leaks `Load` (`Языковой курс: +6 Load`).
   - Russian Career panel shows untranslated `На паузе (0 PB)`.
   - Main Menu exposes internal engine tag `186 Countries · Macro v4` (`actions.js#L827`), violating `DESIGN.md §4.3` single version stamp rule.
   - Unexplained acronyms without `(i)` popovers: `Stress Target/Minimum`, `FIRE`, `FI`, `PIT`, `CGT`, `SBLOC`, `HELOC`, `APY`, `CD`, `AUM`, `GP`, `LP`, `HWM`, `Carry`, `OpEx`, `COL`/`CoL Index`, `T0`, `P0`, `E:0.00 · I:0.00`, `R1–R5`, `20y DB`.
4. **[P1] Stale & contradictory terminology**
   - `tutorial.js#L43` points players to the hidden `Audio` settings tab; `tutorial.js#L71` references stale subtab `Balance Sheet` (`Баланс`) instead of `Balance & Credit`.
   - `index.html` static labels (`Cash`, `Ventures`, `Vital Causes`, `Close Bonds`) diverge from runtime `i18n_ui.js` labels (`Liquid Cash`, `Side Hustle`, `Health & Stress Causes`, `Close Kin`).
5. **[P2] Trailing periods, UI meta-jargon & search-input inconsistency**
   - Trailing periods on short labels (`Trend appears after 2m.`, `No active hobbies.`).
   - `render_profile.js#L2912` exposes UI meta-copy to players (`Manage dating preferences ... on demand.` / `Управляйте знакомствами ... через компактные диалоги.`).
   - Search inputs in `Relationships` & `World Atlas` omit `.search-field-wrap` magnifying-glass icons used in Chronicle & Save/Load.

---

## Pillar 5 — Color Palette, Contrast & Visual Semantics

1. **[P1] Native `<select>` chevron SVG hardcodes light-theme warm gray across all 8 themes** (`styles.css#L2185`: `rgba(125,120,108,0.92)`), failing WCAG AAA on `high_contrast` (~4.5:1) and clashing on `obsidian`/`midnight-slate` (~3.7:1). Replace with CSS `mask-image` tinted by `var(--muted)`.
2. **[P1] Green (`--positive` / `--accent`) semantic overload**
   - Fair Credit Score `650` and empty `Salary: —` render green (`render_center.js#L2013-L2015`); low innate attributes like `Luck 4/20` render green (`.bar-fill.accent`, `render_profile.js#L353`); Main Menu `.save-card.is-active` nests a `--selected-bg` `Active` pill inside a `--selected-bg` card.
3. **[P2] Tiny `0.75rem` text inside `.coalition-seg` bars** (`styles.css#L3185`) and low `<1.5:1` border contrast on recessed `--surface-2` wells in Light theme (`styles.css` border tokens).
4. **[P2] Polarity inconsistency on right-rail vital deltas** (Health `pos` green vs Stress `warn` amber vs Mental Load neutral/red).

---

## Pillar 6 — Interaction Design & Working Completeness

1. **[P0] Launch Modal vs Main Menu `data-boot-menu="1"` overlay race** (`boot_prepaint.js#L25`, `styles.css#L2762`, `actions.js#L2815`): `openLaunchModal()` does not guarantee closing `#main-menu-overlay` and clearing `data-boot-menu`, allowing Main Menu to block/obscure `#dlg-launch`.
2. **[P0] Save / Load Manager (`#dlg-save-load`) never wires `onRename` or `onDelete`** (`render_panels.js#L880-L881` vs `actions.js#L3046-L3058`): players cannot rename or delete saved lives.
3. **[P0] Missing `confirmDialog()` on 9+ irreversible financial/life actions** (`DESIGN.md §6.2` violation):
   - `Leave Religion` (`render_profile.js#L225`), `Ultimatum / Escalate` (`L2621`), `Stop Hustle` (`render_center.js#L1562`), `Retire` (`L2091`), `Sell Catalog IP Rights` (`L2101`), `Sell Bond` / `Redeem CD` / `Invest Angel` / `Commit LP Fund` (`render_money.js#L1136-L1168`), `Reverse Mortgage` (`render_money.js#L698`), `Cancel Monthly Remittance` / `Sponsor Visa` (`render_capital.js#L222-L227`), `Commit Offense` / `Gamble Session` (`render_power.js#L243,L290`).
4. **[P1] Modal focus lands on top-right Close (`X`) button & never restores trigger focus on close** across `openSettingsModal`, `openVitalsModal`, `openSaveLoadModal`, `openLaunchModal`, `openIdentityModal`.
5. **[P1] Search inputs rebuild entire panel DOM on every keystroke** (`render_center.js#L3527`, `render_profile.js#L3044`), breaking IME composition and resetting scroll positions.
6. **[P1] Persistent error toasts accumulate over `Close Kin` rail** (`state.js#L386`).
7. **[P2] Incomplete `Escape` & keyboard accessibility**:
   - `main.js#L1094-L1097` hides footer popovers on `Escape` without resetting `aria-expanded="false"`.
   - Clickable `.vital-row-clickable` (`render_hud.js#L412`) and World Atlas table rows (`render_center.js#L3436`) lack `role="button"` and `tabindex="0"`.

---

## Pillar 7 — Prioritized Redesign Plan

### Wave 1 (P0 Fixes)
1. Compact long KPI values (`>11` chars) via `formatCompactMoney()` + `title` tooltip + `.kpi-val` ellipsis; eliminate all hardcoded `$` in non-USD views (`wire_v270.go`, `chronicle_bridge.go`, `timeline_preview.go`, `render_center.js`, `render_tools.js`, `i18n_ui.js`, `render_capital.js`).
2. Fix `.bottombar` `1024x768` RU overlap (`flex-wrap: nowrap` on `.bottombar-right`, scrollable/compact `.footer-shortcuts`), `.kv-row` mid-word Cyrillic break (`overflow-wrap: break-word` + wrappable values), and `.sub-nav` horizontal overflow fade/buttons.
3. Align all 47 modal footers to right-aligned `[Cancel] [Primary]` (`DESIGN.md §6.5`), add pinned `.modal-foot` to the 14 body-footer dialogs, and remove duplicate summary card from `#dlg-death` with a pinned Heir/Continue footer.
4. Wire `onRename` & `onDelete` (with `confirmDialog()`) in `actions.js#L3046`, fix `openLaunchModal()` clearing `#main-menu-overlay`, gate `Discreet Mode Recommended` strictly to affected identities + `.pill-wrap`, and add `confirmDialog()` to all 9+ irreversible actions.

### Wave 2 (P1 Polish & Architecture)
5. Migrate remaining 93 `.kpi-box` elements to `ui_kit.kpi()`, unify card headers on `.card-title`, downgrade table-row `Apply`/`Trade` CTAs to secondary `.cmd-btn`, and remove duplicate `Start Job Search` buttons.
6. Compact World Atlas header from 4 rows to 2, scale Cashflow Sankey `viewBox` (`680px`, `13–14px` text) + shorten RU KPI subtitles, enrich/shrink `#dlg-settings` Tab 1 and Main Menu empty cards, and replace hardcoded `<select>` chevron with theme-tinted `mask-image`.
7. Fix modal initial/restored focus, update World Atlas & Relationships search lists in-place (preserving IME), decouple attribute/credit colors from `--positive`, and remove `MILESTONES: 1` lone box + empty-state `Chart` button.

### Wave 3 (P2/P3 Consistency & Accessibility)
8. Align `UI Font Scale` to `85/100/115/125%` with `rem` everywhere, add `(i)` tooltips to all financial/sim acronyms, suppress turn-0 `.unlock-dot` noise, replace 6 identical Close Kin flower icons with role/monogram icons, purge 24 off-scale `border-radius` values + duplicate `i-grad`, update stale `tutorial.js` copy, and add `role="button" tabindex="0"` + `aria-expanded` sync.
