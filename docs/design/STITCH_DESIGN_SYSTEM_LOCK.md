# Birthseed Stitch Design System Lock & Canonical Screen Registry

**Effective Version:** `v2.24.0` (Phase 3A + Phase 3B Complete)  
**Canonical Stitch Project:** `projects/14809272388822417453`  
**Single Source of Truth Tokens:** [tokens.json](../../design/tokens.json)  
**Design System Spec:** [DESIGN.md](../../design/DESIGN.md)  
**Machine-Readable Manifest:** [stitch_manifest.json](../../design/stitch_manifest.json)  
**Offline HTML Structural References:** `design/stitch_refs/` (10 core HTML specs, all 25–57 KiB)

---

## 1. Locked Stitch Design Systems (Project `14809272388822417453`)

All Phase 3B screens and future Stitch edits strictly target these two locked design system assets and NEVER attach the deprecated legacy asset.

| Status | Display Name | Stitch Asset ID | Mode | Core Palette Lock | Typography |
| :--- | :--- | :--- | :---: | :--- | :--- |
| **LOCKED (USE)** | **`Birthseed Editorial Light (Locked)`** | `assets/2546299769070478067` | `LIGHT` | Paper `#F7F5F0` · Surface `#FFFFFF` · Ink `#141413` · Forest Green `#1B5E3C` · Terracotta `#B44B2A` · Chart-1 `#0F5C8C` | `Newsreader` / `Inter` / `JetBrains Mono` |
| **LOCKED (USE)** | **`Birthseed Obsidian Dark (Locked)`** | `assets/16308837595582255673` | `DARK` | Obsidian `#0D1117` · Elevated `#161B22` · Ink `#E6EDF3` · Emerald `#3FB978` · Amber `#E3A008` · Chart-1 `#58A6FF` | `Newsreader` / `Inter` / `JetBrains Mono` |
| **DEPRECATED (DO NOT USE)** | `Birthseed Editorial-Analytics` (v3 legacy) | `assets/14065964392971690118` | `LIGHT` | Legacy `#0369A1` cerulean, contains Light-hex-in-Dark bug (`tokens.surface.dark` has `#FAF9F6`), stale v2.23.1 topbar/Resilience rules | Legacy `Inter` / `JetBrains Mono` |

---

## 2. Phase 3B Canonical `v2.24.0` Screen Registry (18 Locked Screens)

Phase 4 & Phase 5 engineers implement 1:1 against these 18 locked Stitch screens (14 Light Editorial + 4 Obsidian Dark pairs covering all primary shells, overlays, entry flows, and world atlas).

### 2.1 Shell, Controls & Entry (8 Screens)

| Key | Screen ID | Theme | Covered UP Items | Offline HTML Ref / Stitch Files |
| :--- | :--- | :---: | :--- | :--- |
| `controls_primitives_light` | `041cd1877d9042c0bebea84ebbf89cb7` | Light (`2546299769070478067`) | `UP-01`, `UP-10`, `UP-25`, `UP-38`, `UP-46`, `UP-56`, `UP-57`, `UP-70`, `UP-72` | [controls_primitives_light.html](../../design/stitch_refs/controls_primitives_light.html) · img `files/6c6266e8e2f24841910a665e6207ae90` |
| `main_menu_save_load_light` | `7dedcf5040084eafbac4fec321683471` | Light (`2546299769070478067`) | `UP-05`, `UP-59` | [main_menu_save_load_light.html](../../design/stitch_refs/main_menu_save_load_light.html) · img `files/92e40d7e8ae24f19926d79a55b81f529` |
| `main_menu_save_load_obsidian` | `bb3038bb9ea941d9aab8ce270605c981` | Obsidian (`16308837595582255673`) | `UP-05`, `UP-59` | html `files/091db7e1f9664d9692abd020d924b846` · img `files/6d59d0a4ec054e9fbfcf1fb750af7b92` |
| `system_modals_launch_settings_light` | `230171a587b24c49a110b18658bf79ab` | Light (`2546299769070478067`) | `UP-02`, `UP-04`, `UP-29`, `UP-70`, `UP-76` | html `files/b16879032b8749c3b18518e87e4f0415` · img `files/1a69c7c5004942d0b689400a5f14ef40` |
| `workstation_shell_light` | `dbe18902cc7e4a9780dbde59cbd1d656` | Light (`2546299769070478067`) | `UP-03`, `UP-06`, `UP-07`, `UP-08`, `UP-20`, `UP-31`, `UP-44`, `UP-45`, `UP-46`, `UP-56`, `UP-58`, `UP-62`, `UP-63`, `UP-68` | [workstation_shell_light.html](../../design/stitch_refs/workstation_shell_light.html) · img `files/03e456c7d4ef429c8e4bab58758f76ba` |
| `workstation_shell_obsidian` | `41023c241b564d16b99e7f0e24b53ac3` | Obsidian (`16308837595582255673`) | `UP-03`, `UP-06`, `UP-07`, `UP-08`, `UP-20`, `UP-31`, `UP-44`, `UP-45`, `UP-46`, `UP-56`, `UP-58`, `UP-62`, `UP-63`, `UP-68` | [workstation_shell_obsidian.html](../../design/stitch_refs/workstation_shell_obsidian.html) · img `files/74755566fdbc4c878f23b1b5e3b26d21` |
| `overlays_vitals_palette_regime_light` | `248108d63f614cc2a9d76f609e5215d6` | Light (`2546299769070478067`) | `UP-06`, `UP-09`, `UP-31`, `UP-52`, `UP-53` | [overlays_vitals_palette_regime_light.html](../../design/stitch_refs/overlays_vitals_palette_regime_light.html) · img `files/a2a0b5a4eadf464e8a2d563001347b00` |
| `overlays_vitals_palette_regime_obsidian` | `39dfb48edeb2422f87340ccb44ec0bab` | Obsidian (`16308837595582255673`) | `UP-06`, `UP-09`, `UP-31`, `UP-52`, `UP-53` | html `files/5221d18260724eb5a8a2ef9c261e3254` · img `files/905d6b43ad48466dbaaa3cbb1c2de78e` |

### 2.2 Story & Life Panels (4 Screens)

| Key | Screen ID | Theme | Covered UP Items | Offline HTML Ref / Stitch Files |
| :--- | :--- | :---: | :--- | :--- |
| `story_book_of_life_and_news_light` | `ed73480ca3f242518c0038e1f9a8a220` | Light (`2546299769070478067`) | `UP-54`, `UP-55`, `UP-56`, `UP-58` | html `files/950335a344724f3caf21dd718f28fc8c` · img `files/10041b3b014a4806ad8e987eaae33aa9` |
| `life_education_roadmap_licenses_light` | `177f941cbfd74db698c655857785b350` | Light (`2546299769070478067`) | `UP-13`, `UP-14`, `UP-72` | html `files/704af061aa2a407d8abd2a4134d58692` · img `files/21f7f841c8e742b690700448decc7340` |
| `life_health_lifestyle_split_light` | `4156e9d49fcf46e1bea6311364b6167a` | Light (`2546299769070478067`) | `UP-57`, `UP-66`, `UP-69`, `UP-72`, `UP-75` | [life_health_lifestyle_split_light.html](../../design/stitch_refs/life_health_lifestyle_split_light.html) · img `files/6047d3bd38a14d3db1e257ded6465e15` |
| `life_housing_mortgage_creative_studios_light` | `f72f6364591e45d0b6a8949d958bd9cd` | Light (`2546299769070478067`) | `UP-64`, `UP-72`, `UP-74` | html `files/1d0461e7089e4ff391e6d4bb7ff25c23` · img `files/6d2ad1937cc54f83a0bb5dcebc3e6701` |

### 2.3 Money, World & People Panels (6 Screens)

| Key | Screen ID | Theme | Covered UP Items | Offline HTML Ref / Stitch Files |
| :--- | :--- | :---: | :--- | :--- |
| `money_sankey_balance_credit_light` | `1d79a7be918b42998b0730ffe31bfdeb` | Light (`2546299769070478067`) | `UP-18`, `UP-22`, `UP-23`, `UP-24`, `UP-28`, `UP-29`, `UP-78`, `UP-80`, `UP-81` | [money_sankey_balance_credit_light.html](../../design/stitch_refs/money_sankey_balance_credit_light.html) · img `files/8a82c21b580c4befa712732ebfc93bf9` |
| `money_markets_autoinvest_business_light` | `b270395c0fff48b2b2eef0950982731e` | Light (`2546299769070478067`) | `UP-26`, `UP-30`, `P0-1`, `P0-2`, `UP-72` | html `files/e654ab4c6e1e4af1bee11d685363b068` · img `files/ffd0455134d0461796104060876f72dc` |
| `world_atlas_planners_light` | `b152ba2ce6be4ab8a9de8313c4484fe6` | Light (`2546299769070478067`) | `UP-28`, `UP-32`, `UP-33` | [world_atlas_planners_light.html](../../design/stitch_refs/world_atlas_planners_light.html) · img `files/ad30150246c140ba866314265b67cc5e` |
| `world_atlas_planners_obsidian` | `6444cc81351e4e15a4b946913d7e4fb3` | Obsidian (`16308837595582255673`) | `UP-28`, `UP-32`, `UP-33` | html `files/d2ab50089b374a3eb5703455f44846e6` · img `files/6318811879ad4463ba2503d420d145f5` |
| `people_relationships_dossier_tree_light` | `570c4a0510b749ff8fde14e0e2191fad` | Light (`2546299769070478067`) | `UP-36`, `UP-37`, `UP-39`, `UP-40`, `UP-77` | [people_relationships_dossier_tree_light.html](../../design/stitch_refs/people_relationships_dossier_tree_light.html) · img `files/806e6f4436a04f28b06c40fdc3587d5a` |
| `people_power_politics_acquisitions_legacy_light` | `e2aa6786b536481789ce5273291f1013` | Light (`2546299769070478067`) | `UP-47`, `UP-48`, `UP-49`, `UP-50`, `UP-51` | [people_power_politics_acquisitions_legacy_light.html](../../design/stitch_refs/people_power_politics_acquisitions_legacy_light.html) · img `files/2cc536fc0129465799f23e39f7ae2baf` |

### 2.4 Retained `v2.23.1` Secondary Reference Screens (Not Yet Edited in Phase 3B)

- `028894872fc6453f850f5eb364f41ff1` — Decision Interrupt Modal (apply reserved 32px auto-resume slot `UP-10` + `1–9` hotkeys `UP-08` during Phase 4)
- `335acffe09aa44058d0fc925dafe3c6c` — Legacy Hall of Fame & Village of Past Lives
- `98c48c76b22f4ea380bb63e0c70316eb` — Loading States & Dark Parity Showcase
- `440f87fbd0f343498cb4b7e72d4e5ba8` — TUI-Parity Interactive Panels
- `a2f551547dc44f038049649252ce417d` / `19f813ed12da499fad3579f263e63cd3` — Public Promo Site Light & Obsidian Dark (Phase 8 refresh)

---

## 3. Phase 4 & 5 1:1 Implementation Structural Notes

- **Never paste raw Stitch HTML/Tailwind classes into `styles.css`.** Translate layout geometry and tokens into `internal/webui/assets/tokens.css` (generated from `design/tokens.json`), `styles.css`, and `internal/webui/assets/js/ui_kit.js`.
- **Unified Shell (`dbe18902cc7e4a9780dbde59cbd1d656` / `41023c241b564d16b99e7f0e24b53ac3`):**
  - Single 48px `.topbar` absorbs Electron window drag + controls; remove `#desktop-titlebar` DOM insertion completely.
  - Right sidebar order: (1) `#opportunities-top-card` (hidden when 0), (2) 3-bar Tier-1 Vitals (`Health`, `Stress` with `.bar-fill.secondary` + Resting Target vertical tick, `Load` with `(i)` + `Inspect [W]`), (3) Close Bonds.
  - Footer right cluster: `#btn-in-progress-pill` (hidden when `0`, opens anchored `#popover-in-progress`), `#btn-notifications` (bell + unread badge, opens `#drawer-notifications`), `#footer-version` (`Birthseed vX.Y.Z`). Remove `#btn-refresh`.
- **Controls (`041cd1877d9042c0bebea84ebbf89cb7`):**
  - `<select>` uses `padding: 6px 32px 6px 10px` with inline SVG chevron `right: 10px`.
  - `.btn-danger` (`--negative-bg`, `--negative`, `--negative-border`) requires confirmation modal on irreversible actions.
  - `.tip-btn` (`i-info` 14px SVG inside 22px target) MUST be a flex sibling outside `overflow: hidden` spans.
- **Display-First Modals (`UP-72` / `UP-70`):**
  - `#dlg-settings` locked `780×620` across all 4 tabs (`Appearance`, `Gameplay`, `Tools & Diagnostics`, `Mods & Packs` — Audio hidden).
  - University Enrollment (`177f941cbfd74db698c655857785b350`), Property/Mortgage (`f72f6364591e45d0b6a8949d958bd9cd`), Custom Goals (`4156e9d49fcf46e1bea6311364b6167a`), Business Levers/Launch (`b270395c0fff48b2b2eef0950982731e`), Borrow/Repay (`1d79a7be918b42998b0730ffe31bfdeb`), and Person Dossier (`570c4a0510b749ff8fde14e0e2191fad`) all open via CTA buttons with `scrollbar-gutter: stable` and right-aligned `[Cancel] [Primary]` footers.

---

## 4. Mandatory Locked Shell Preamble (For Future Stitch Edits)

### 4.1 Light Mode Shell Lock (`assets/2546299769070478067`)

```text
LOCKED DESIGN SYSTEM: Birthseed Editorial Light (Locked) — assets/2546299769070478067
PALETTE LOCK (STRICTLY LIGHT, ZERO DARK HEXES): Canvas #F7F5F0, Surface #FFFFFF, Surface-2 #EFECE4, Surface-3 #E5E1D6, Ink #141413, Muted #4A4944, Primary Accent #1B5E3C (Forest Green), Secondary Accent #B44B2A (Warm Terracotta), Positive #166534, Warning #92400E, Negative #B91C1C, Calm Stress Bar #4D5D6E, Chart-1 #0F5C8C (distinct from Primary).
TYPOGRAPHY LOCK: Newsreader (display/editorial titles & prose), Inter (UI chrome & labels), JetBrains Mono with tabular-nums (numbers, currency, dates, kbd).
SHELL LOCK: Single unified 48px header bar, 272px sidebars (avatar hidden, 3-bar Vitals with no Resilience/Switch-Focus button, top Opportunities), Display-First center canvas, 32px clean footer (In Progress + Notifications bell + single Birthseed v2.24.0 stamp, no Refresh button), 1.5px Lucide SVGs, 32px right-padded select chevrons, 6px #166534 unlock dots.
```

### 4.2 Obsidian Dark Shell Lock (`assets/16308837595582255673`)

```text
LOCKED DESIGN SYSTEM: Birthseed Obsidian Dark (Locked) — assets/16308837595582255673
PALETTE LOCK (STRICTLY DARK, ZERO LIGHT HEXES): Canvas #0D1117, Elevated Surface #161B22, Surface-2 #1E252F, Surface-3 #28313E, Ink #E6EDF3, Muted #9BA7B4, Primary Accent #3FB978 (Emerald, button ink #0D1117), Secondary Accent #E3A008 (Amber), Positive #3FB978, Warning #E3A008, Negative #F87171, Calm Stress Bar #7C8FA6, Chart-1 #58A6FF (distinct from Primary).
TYPOGRAPHY LOCK: Newsreader (display/editorial titles & prose), Inter (UI chrome & labels), JetBrains Mono with tabular-nums (numbers, currency, dates, kbd).
SHELL LOCK: Identical unified 48px header, 272px sidebars (avatar hidden, 3-bar Vitals with no Resilience/Switch-Focus button, top Opportunities), Display-First center canvas, 32px clean footer (In Progress + Notifications bell + single version stamp, no Refresh), 1.5px Lucide SVGs, 32px right-padded select chevrons, 6px #3FB978 unlock dots.
```

---

## 5. Automated Design-System Gate Baseline

Run `node scripts/check_design_system.mjs --report` (non-blocking baseline) or `node scripts/check_design_system.mjs` (strict CI gate once Phase 4 burns violations to `0`).

- **`design/tokens.json` Schema & WCAG 2.1 Audit:** **PASS** across all 6 canonical themes + 2 light accessibility variants.
- **WebUI Codebase Baseline Violations (Phase 4 burn-down target = `0`):** **159 total** (`1` CSS hex leak, `6` missing CSS primitives/tokens, `1` `z-index: 950` collision, `127` JS hex colors, `23` avoidable inline `style=`, `1` ASCII/Unicode dingbat `█`/`░`).
