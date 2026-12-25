# Birthseed Stitch Design System Lock & Canonical Screen Registry

**Effective Version:** `v2.24.0` (Phase 3A Lock)  
**Canonical Stitch Project:** `projects/14809272388822417453`  
**Single Source of Truth Tokens:** [tokens.json](../../design/tokens.json)  
**Design System Spec:** [DESIGN.md](../../design/DESIGN.md)  
**Machine-Readable Manifest:** [stitch_manifest.json](../../design/stitch_manifest.json)

---

## 1. Locked Stitch Design Systems (Project `14809272388822417453`)

Phase 3B and all subsequent Stitch screen edits/generations MUST strictly target these two locked design system assets and NEVER attach the deprecated legacy asset.

| Status | Display Name | Stitch Asset ID | Mode | Core Palette Lock | Typography |
| :--- | :--- | :--- | :---: | :--- | :--- |
| **LOCKED (USE)** | **`Birthseed Editorial Light (Locked)`** | `assets/2546299769070478067` | `LIGHT` | Paper `#F7F5F0` · Surface `#FFFFFF` · Ink `#141413` · Forest Green `#1B5E3C` · Terracotta `#B44B2A` · Chart-1 `#0F5C8C` | `Newsreader` / `Inter` / `JetBrains Mono` |
| **LOCKED (USE)** | **`Birthseed Obsidian Dark (Locked)`** | `assets/16308837595582255673` | `DARK` | Obsidian `#0D1117` · Elevated `#161B22` · Ink `#E6EDF3` · Emerald `#3FB978` · Amber `#E3A008` · Chart-1 `#58A6FF` | `Newsreader` / `Inter` / `JetBrains Mono` |
| **DEPRECATED (DO NOT USE)** | `Birthseed Editorial-Analytics` (v3 legacy) | `assets/14065964392971690118` | `LIGHT` | Legacy `#0369A1` cerulean, contains Light-hex-in-Dark bug (`tokens.surface.dark` has `#FAF9F6`), stale v2.23.1 topbar/Resilience rules | Legacy `Inter` / `JetBrains Mono` |

---

## 2. Canonical Existing Screens Registry (`projects/14809272388822417453`)

To prevent screen proliferation and shell drift (`UP-19`), Phase 3B MUST use `edit_screens` on the canonical master screen IDs listed below for existing flows, and only invoke `generate_screen_from_text` for genuinely net-new flows (e.g., Main Menu `UP-05`, Controls Spec Sheet `UP-01`, Save & Load Manager `UP-59`, Person Dossier `UP-39`, Vitals Breakdown Modal `UP-31`, Conscription/Incarceration Panels `UP-53`).

### 2.1 Canonical Master Edit Targets (Active Baselines)

| Domain / Flow | Canonical Screen ID | Current Title | Phase 3B Target Scope |
| :--- | :--- | :--- | :--- |
| **Main Workstation (Light) — Story & Chronicle** | `7a82e79f2a734dfbb0b22d3d5ac9c045` | Main Story & Chronicle View (Emerald Semantic & Compact Polish) | Unified 48px Header (`UP-03`/`UP-07`/`UP-08`), Clean 32px Footer + Notifications + In Progress (`UP-44`/`UP-68`), Character Card (`UP-62`), Top Opportunities (`UP-63`), 3-Bar Vitals (`UP-06`/`UP-31`/`UP-45`), 12-Cell Chronicle (`UP-56`/`UP-58`) |
| **Main Workstation (Obsidian Dark)** | `1d1a9fbc05614d72b09f9168922d063a` | Obsidian Dark Theme Design System & Main Workstation Showcase | Apply `assets/16308837595582255673`, mirror exact unified Light shell + 12-Cell Chronicle & 3-Bar Vitals in Obsidian Dark |
| **Story — Life Book & World News** | `aed3140ab5bd4eb1b68b560d31bcdfd2` | Story Tab: Life Book & World News | Multi-column chapter header summary strip (`UP-54`), `Newsreader` editorial prose, personal-only Chronicle separation (`UP-55`) |
| **Life — Profile, Health & Lifestyle** | `ea1887e4c22b4691b88d8612338f2759` | Life Tab: Profile, Identity & Health/Lifestyle (Header Alignment Polish) | Split `Health` vs `Lifestyle` subtabs (`UP-66`), Trait/Hobby `(i)` tooltips (`UP-57`/`UP-75`), unified Living Standard CTA, remove inline forms (`UP-72`) |
| **Life — Career, Education & Housing** | `850a1e36ac9444f1ba2fd08b135504f1` | Life Tab: Career, Education & Housing | Display-First Housing + Mortgage Modal trigger (`UP-72`), Career Job Board filters + Promotion tracker, Creative/Specialty Studio cards (`UP-64`) |
| **Life — Education Enrollment & Licenses** | `af7bc856b6ec4c9c9c01f71815927506` | Life Tab: Education Enrollment Studio & Licenses | Simplified Education Overview + Modal Enrollment Flow + Career Roadmap (`UP-13`), 3-tab Licenses card (`Earned` / `Eligible Now` / `Browse All`, `UP-14`) |
| **Money — Cashflow, Taxes & Portfolio** | `4402f45977b14c6891a94f50d62a8871` | Money Tab: Cashflow, Taxes & Portfolio (Polish & Emerald Semantic) | Offline SVG Sankey (`Earned -> Spent -> Saved`, `UP-18`/`UP-80`), `1M/YTD/1Y/5Y/Birth/Inheritance` horizons (`UP-22`/`UP-23`), hide `$0` Debt (`UP-81`), Donut fix (`UP-24`), Credit Borrowing/Repay UX (`UP-78`), remove Planners/Audit subtabs (`UP-28`/`UP-29`) |
| **Money — Markets, Banking & Businesses** | `1015d31bc5194048b94d6c6aebb75c1f` | Money Tab: Markets, Banking & Businesses | Exchange / Brokerage Workstation (`UP-26`), first-class Auto-Invest (`UP-30`), Modal Business Launch & Levers (`P0-1`/`P0-2`/`UP-72`) |
| **World — Atlas, Countries & Visas** | `a11c02e6aa5140d588c5cae6fa319130` | World Tab: Vector Map, Visas & Remittances (Spec Note & Inspector Fit) | Unified Interactive World Atlas merging Map + 186 Countries + Visas + 1,116-City Search (`UP-32`), folded Geopolitics lens (`UP-33`), relocated Planners (`UP-28`) |
| **People & Power — Relationships, Family Tree & Politics** | `27fdd36988fa4594bd386dcb74d89cdb` | People & Power Tab: Family Tree, Politics & Progressive Disclosure | Grouped/filtered Relationships (`UP-36`/`UP-37`), SVG Genealogical Family Tree (`UP-40`), Citizen vs Officeholder Politics (`UP-47`), Card-based Acquisitions Catalog (`UP-48`), Legacy & Will (`UP-49`), Achievements & Goals (`UP-50`), Stage-Aware Pension (`UP-51`), Display-First Dating/Joint Budget & Social Circle Priority (`UP-77`) |
| **Core Gameplay Modals Showcase** | `2f17e451ee4e4a8399179c6e514254ed` | Core Gameplay Modals Showcase | Fixed modal geometry (`UP-70`), Display-First form modals (`UP-72`) |
| **Decision Interrupt Modal** | `028894872fc6453f850f5eb364f41ff1` | Decision Interrupt Modal with Minimize/Park & Top-Layer Alert State | Reserved 32px auto-resume slot (zero CLS `UP-10`), `1–9` hotkey hints (`UP-08`) |
| **Action Command Center / Palette** | `61d3810c436940a8b762d6dc03f135bd` | Action Command Center Modal (`#dlg-actions`) & Property Picker | Global `Ctrl+K` / `/` Command Palette (`UP-09`), remove delta table & raw JSON `Advanced Parameters` (`UP-52`) |
| **System Modals (Settings, Launch Studio, Memorial)** | `4f9a89b011674ec2b6119a0bc7046463` | System Modals: Settings, New Life Studio & End-of-Life Memorial | Fixed `780×620` Settings across all tabs (`UP-70`, Audio hidden `UP-02`), Random Birth default + Progressive Life Constructor (`UP-04`/`UP-76`) |
| **Legacy Hall of Fame & Village** | `335acffe09aa44058d0fc925dafe3c6c` | Legacy Hall of Fame, Village of Past Lives & Timelines Modal | Align with Main Menu (`UP-05`), Save & Load Manager (`UP-59`), Hall of Achievements (`UP-50`) |
| **Loading States & Dark Parity Showcase** | `98c48c76b22f4ea380bb63e0c70316eb` | Loading States System & Obsidian Dark Theme Parity Showcase | Update to locked Paper Light + Obsidian Dark palettes, zero-CLS button spinner (`UP-10`) |
| **TUI-Parity Interactive Panels** | `440f87fbd0f343498cb4b7e72d4e5ba8` | TUI-Parity Interactive Panels Showcase | Align with `UP-65`/`UP-68`/`UP-69` |
| **Public Promo Site (Light)** | `a2f551547dc44f038049649252ce417d` | Public Promo Site Landing Page (Spec Note & Emerald Trust Badges) | Phase 8 promo refresh with Editorial Forest Green `#1B5E3C` + Paper `#F7F5F0` |
| **Public Promo Site (Obsidian Dark)** | `19f813ed12da499fad3579f263e63cd3` | Public Promo Site Landing Page (Obsidian Dark Theme) | Phase 8 promo refresh with Obsidian `#0D1117` + Emerald `#3FB978` |

### 2.2 Earlier Iterations / Superseded Reference Screens (Do Not Edit Directly)

These 7 screens remain in project `14809272388822417453` as historical iterations superseded by the polished masters in §2.1:
- `afdccca688c44df78e5ad9ef456290fd` — Main Story & Chronicle View (superseded by `7a82e79f2a734dfbb0b22d3d5ac9c045`)
- `27eb9190f3814860b6d58b7ef3984d7d` — Life Tab initial pass (superseded by `ea1887e4c22b4691b88d8612338f2759`)
- `d5eae417c0b240a592c0eab2552b8f6d` — Life Tab second pass (superseded by `ea1887e4c22b4691b88d8612338f2759`)
- `e52a584a9e63469fb4fd6b39b7e229c5` — World Tab initial pass (superseded by `a11c02e6aa5140d588c5cae6fa319130`)
- `c7ae9780fefd4212b9edd2aa57734f55` — World Tab second pass (superseded by `a11c02e6aa5140d588c5cae6fa319130`)
- `f41d744e4074419985e4be47fa253e6a` — Money Tab initial pass (superseded by `4402f45977b14c6891a94f50d62a8871`)
- `3e2fa79b434746fea843f4e54116e6c7` — Promo Site initial pass (superseded by `a2f551547dc44f038049649252ce417d`)

---

## 3. Mandatory Locked Shell Preamble (Paste Verbatim in Phase 3B Prompts)

### 3.1 Light Mode Shell Lock (`assets/2546299769070478067`)

```text
LOCKED DESIGN SYSTEM: Birthseed Editorial Light (Locked) — assets/2546299769070478067
PALETTE LOCK (STRICTLY LIGHT, ZERO DARK HEXES): Canvas #F7F5F0, Surface #FFFFFF, Surface-2 #EFECE4, Surface-3 #E5E1D6, Ink #141413, Muted #4A4944, Primary Accent #1B5E3C (Forest Green), Secondary Accent #B44B2A (Warm Terracotta), Positive #166534, Warning #92400E, Negative #B91C1C, Calm Stress Bar #4D5D6E, Chart-1 #0F5C8C (distinct from Primary).
TYPOGRAPHY LOCK: Newsreader (display/editorial titles & prose), Inter (UI chrome & labels), JetBrains Mono with tabular-nums (numbers, currency, dates, kbd).
SHELL LOCK (DO NOT MODIFY CHROME STRUCTURE):
- Single unified 48px header bar (NO stacked Electron titlebar, NO duplicate Birthseed title, NO vitals/net-worth pills, NO Audio/Theme/Lang/WS/Int$ toggles, NO New Life button). Left: Name · Age · City/Country · YYYY-MM. Center: Play/Pause (Space), Speed 1x–16x, +1m/+3m/+12m, Next Event, constant-width Autopilot chip. Right: Command Palette (Ctrl+K), Save (F5), Settings gear, subtle window controls.
- Left Sidebar (272px): Spacious Character Identity Card (avatar hidden), Finances & 24m Sparkline, Monthly Focus 2x3 grid.
- Right Sidebar (272px): Active Opportunities at top (when present), Tier-1 Vitals (EXACTLY 3 bars: Health, Stress with resting target tick & calm #4D5D6E bar, Load BW — NO Resilience bar, NO auto-popping Switch Focus button), Close Bonds.
- Clean 32px footer: Clickable <kbd> shortcuts left; conditional In Progress (N) pill, Notifications bell + badge, and ONE quiet "Birthseed v2.24.0" stamp right. NO Refresh button.
- Controls: 1.5px stroke Lucide-style SVG icons only (ZERO Unicode/ASCII dingbats), <select> dropdowns with 32px right padding and 14px SVG chevron inset 10px, accessible (i) info tooltip icons, 6px #166534 green unlock dots on newly unlocked tabs, Display-First Canvas (multi-field forms open in fixed-size modals).
```

### 3.2 Obsidian Dark Shell Lock (`assets/16308837595582255673`)

```text
LOCKED DESIGN SYSTEM: Birthseed Obsidian Dark (Locked) — assets/16308837595582255673
PALETTE LOCK (STRICTLY DARK, ZERO LIGHT HEXES): Canvas #0D1117, Elevated Surface #161B22, Surface-2 #1E252F, Surface-3 #28313E, Ink #E6EDF3, Muted #9BA7B4, Primary Accent #3FB978 (Emerald, button ink #0D1117), Secondary Accent #E3A008 (Amber), Positive #3FB978, Warning #E3A008, Negative #F87171, Calm Stress Bar #7C8FA6, Chart-1 #58A6FF (distinct from Primary).
TYPOGRAPHY LOCK: Newsreader (display/editorial titles & prose), Inter (UI chrome & labels), JetBrains Mono with tabular-nums (numbers, currency, dates, kbd).
SHELL LOCK (DO NOT MODIFY CHROME STRUCTURE): Identical unified 48px header, 272px sidebars (avatar hidden, 3-bar Vitals with no Resilience/Switch-Focus spam, top Opportunities), Display-First center canvas, 32px clean footer (no Refresh button, In Progress + Notifications bell + single version stamp), 1.5px Lucide SVGs, 32px right-padded select chevrons, 6px #3FB978 unlock dots.
```

---

## 4. Automated Design-System Gate Baseline (Phase 3A)

Run `node scripts/check_design_system.mjs --report` (non-blocking baseline) or `node scripts/check_design_system.mjs` (strict CI gate once Phase 4 burns violations to `0`).

### Verified Baseline Snapshot (`feat/v2240-phase3a-stitch-design-lock`)
- **`design/tokens.json` Schema & WCAG 2.1 Audit:** **PASS** across all 6 canonical themes + 2 accessibility light variants (`light` 5.28:1/3.84:1, `obsidian` 5.03:1/3.77:1, `warm-sepia` 5.88:1/4.02:1, `midnight-slate` 4.67:1/4.14:1, `okabe-ito` 5.20:1/4.10:1, `high_contrast` AAA 8.51:1/8.58:1, `okabe-ito-light` 5.03:1/4.41:1, `high_contrast_light` AAA 7.30:1/6.41:1).
- **WebUI Codebase Baseline Violations (Phase 4 burn-down target = `0`):** **159 total**
  - `1` hardcoded hex outside theme blocks in `styles.css` (`.desktop-win-close:hover` L1929 `#ffffff`)
  - `6` missing CSS primitives/tokens in `styles.css` (`.bar-fill.secondary`, `.unlock-dot`, `--warning-bg`, `--warning-border`, `--negative-border`, `<select>` `padding-right >= 28px`)
  - `1` z-index collision in `styles.css` (`z-index: 950` on `.toast-stack` L439 & `.tutorial-overlay` L1945)
  - `127` hardcoded hex colors in `internal/webui/assets/js/` (`render_viz.js` 124, `render_profile.js` 3)
  - `23` avoidable static inline `style=` attributes (`+12` dynamic runtime geometry bindings tracked separately)
  - `1` raw ASCII/Unicode UI dingbat (`internal/webui/assets/js/format.js:84` `█` / `░` block meter)
