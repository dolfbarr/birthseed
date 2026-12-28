# TUI ↔ Desktop Feature Parity Audit & Playtest Master Log (`v2.23.1` → `v2.23.2`)

> **Status (`2026-12-28` — Superseded / Historical):** Playtest defects logged here were remediated across `v2.23.2`–`v4.8.0`. The legacy strict 1:1 TUI ↔ Desktop parity policy is **superseded** by accepted [`ADR-0010: Focused Companion TUI & Explicit Desktop-Only Command Allowlist Policy`](../architecture/ADR-0010-v5x-tui-parity-and-desktop-allowlist-policy.md).

- **Date:** 2026-12-22
- **Scope:** Complete consolidated record of every defect, UX complaint, simulation bug, and feature-parity gap identified from Playtest #1 through Playtest #4, plus the full file-by-file TUI (`internal/tui/`) vs Desktop/WebUI (`internal/webui/`, `internal/server/`, `desktop/electron/`) parity audit.
- **Target Remediation:** Items 1–15 shipped/verified in `v2.23.1` (`feat/js-80-and-big-electron-e2e`); full bidirectional TUI ↔ Desktop synchronization, Actions Hub preview/JSON cleanup, and machine-enforced CI parity tests queued as **`v2.23.2`** immediately before Wave O (`v2.24.0`).

---

## Part A — Consolidated Playtest Master Ledger (Playtest #1 → Playtest #4)

| # | Playtest Issue / User Report | Root Cause | Status | Target / Evidence |
|---|---|---|---|---|
| 1 | Schematic 6-polygon World Map unacceptable | Placeholder SVG polygons + `WireWorldCountries` returning only core hubs | **Fixed (`v2.23.1`)** | Offline Natural Earth 110m 186-country vector atlas (`world_geo_data.js`, `render_viz.js`), `WireWorldCountries` returns all 186 countries |
| 2 | Footer shortcuts not clickable, missing currency glyphs, Random Birth vertical void, duplicate version badges, missing labels | Static `<kbd>` text, missing Linux font fallback for 5 currencies, uncollapsed launch grid, dual version badges | **Fixed (`v2.23.1`)** | Clickable `#foot-btn-*`, ASCII/ISO fallback for `AFN`/`BDT`/`IRR`/`KHR`/`AMD`, single `#footer-version`, tightened Random Birth layout |
| 3 | 2-year-old knowing 27 languages; child `<13` seeing orientation & `<18` unlocked actions | `CEFRBand(0)` emitted A0 for all languages; missing age gates in UI & `query.actions_hub` | **Fixed (`v2.23.1`)** | `CEFRBand` skips zero-proficiency languages; `<13`/`<16`/`<18` gates enforced in `render_profile.js`, `render_power.js`, `render_center.js`, `age_gates_profile_hotkeys.spec.mjs` |
| 4 | Start/Auto-Play broken (`-32002`), auto-resume after interrupt broken, Chronicle `☆` star broken, useless `Load Older Entries`, inline Notes, backdrop click not closing modals, PDF button misplaced | `expected_seq` drift, missing `paused_by_interrupt` resume, unpersisted star toggle, manual pagination, non-modal notes | **Fixed (`v2.23.1`)** | `res.new_seq` + resync retry, auto-resume on resolve, backend `toggle_star_chronicle` + infinite scroll, `#dlg-note` modal, backdrop click handler, PDF moved to Life Book & Death Modal |
| 5 | Settings double scrollbars, `<select>` closing Settings on click, Settings not pausing Auto-Play, global hotkeys broken, raw `"Loading…"` text, dingbat icons, `(parens)` clutter, duplicate topbar stats, `WS: LIVE`, cryptic `BW` | `<dialog>` backdrop handler catching native `<select>` clicks; missing `Menu.setApplicationMenu(null)` in Electron; ununified chrome | **Fixed (`v2.23.1`)** | 5-tab `760px` zero-double-scrollbar Settings, `<select>` click fix, auto-pause on modal open, `Space`/`/`/`B`/`F2`/`F5`/`F6` hotkeys, Skeleton Loaders, `1.5px` SVG `icons.svg`, `Load` replacing `BW`, decluttered Topbar |
| 6 | Visual mismatch vs Stitch design & Promo Site mismatch | Wireframe borders (`#8b877d`), beige chrome, outdated site screenshots | **Fixed (`v2.23.1`)** | Stitch 1:1 `Birthseed Editorial-Analytics` tokens (`styles.css`), refreshed `site/` + 12 paired Light/Dark screenshots |
| 7 | Event stat spoilers, unaffordable choices clickable with blurred background errors, cannot minimize interrupt modal, missing Education Student Loan & Housing Mortgage UI | `#dlg-interrupt` lacked minimize + top-layer toast host; Education/Housing studios incomplete | **Fixed (`v2.23.1`)** | Hidden stat spoilers, disabled unaffordable choices, minimizable `#dlg-interrupt` + parked banner, top-layer `.modal-toast-host`, full Education Studio (Deferred Student Loan/ICL/Parents Pay) & Housing Lease/Mortgage Studio |
| 8 | Unemployed healthy character's net worth rising with `$0` income | `IsEligibleForDisabilityBenefit` triggered on mild chronic conditions (`Severity < 0.55`); `QueryCashflow` omitted named benefits & youth/student allowances | **Fixed (`v2.23.1`)** | `Severity >= 0.55` threshold; `named_child_benefit`, `named_disability_benefit`, `edu_stipend`, `youth_allowance`, `student_allowance` itemized in `queries_cashflow.go` + `v2231_unpaid_upkeep_bankruptcy_test.go` |
| 9 | Negative cashflow with zero assets/liabilities kept positive cash frozen forever; could not go negative or bankrupt | Atomic `PayWithAutoFX` failed when cash < upkeep, silently forgiving unpaid living costs | **Fixed (`v2.23.1`)** | `internal/systems/household/arrears_v2231.go`: drains remaining cash, accrues unsecured `household_arrears`, drives net worth negative, damages credit, raises stress, evicts, triggers insolvency bankruptcy + regression test |
| 10 | Fresh-boot `replay.export` → `replay.verify` reported `VERIFICATION MISMATCH` | SimLOD-promoted countries omitted `DebtToGDP`/`ForeignDebtShare`/`SovereignRating` until `LoadSnapshot` reconciliation | **Fixed (`v2.23.1`)** | Hydrated fiscal fields in `internal/sim/simlod.go` + `TestTick0FreshBootReplayExportVerify` |
| 11 | Autopilot stalls permanently and cannot choose anything once paused | `actions.js` never stopped auto-play on `paused_by_milestone`, never called `toggle_autopilot { resume_after_pause: true }`, and `hideDecisionCardsAuto` hid pausing interrupts | **Fixed (`v2.23.1`)** | `actions.js` stops auto-play on milestone pause, auto-resumes non-interrupt pause on next `Start`/`+1m`, and `render_center.js` always shows pausing `#dlg-interrupt` |
| 12 | Missing Relationships / Partners / Dating / Matchmaking panel in Desktop | `People & Power` only had `kinship` (Family Tree/Parenting/Elder Care) and never rendered `QuerySocial` contacts/dating/romance actions | **Fixed (`v2.23.1`)** | Added `query.social_hub` (`wire_v270.go`) + `Relationships & Dating` first subtab (`renderRelationshipsDatingView` in `render_profile.js`) |
| 13 | Left Sidebar character name wraps 1 letter per line (`Э\nм\nи\nл\nь`); Topbar & Right Sidebar clip at `1280px` RU; 4-across squish in Profile | `.dossier-name-row` put name & timeline pill on one flex row; `.card-grid-2` used `auto-fit 280px`; `.topbar` overflowed in RU | **Fixed (`v2.23.1`)** | Stacked `.dossier-name-row`, strict 2-col `.card-grid-2`, compact non-clipping `.topbar` (`styles.css`) + Electron `1280×800` bounding-box assertions |
| 14 | Monthly Auto-Invest (DCA) missing from Desktop | Implemented only inside TUI (`internal/tui/items_view.go`, `autoinvest_modal.go`) | **Fixed (`v2.23.1`)** | `internal/sim/auto_invest.go` + `wire.SessionPrefsDTO` + `server/dispatcher.go` + Desktop `Money -> Markets` `#auto-invest-card` + Go & Electron tests |
| 15 | JS/TS test coverage `< 80%` and small Electron E2E suite | No JS V8 coverage gate in CI; only 3 Electron tests | **Fixed (`v2.23.1`)** | `scripts/check_js_coverage.mjs` (`>= 80%` gate in CI `webui-e2e` & `electron-e2e`, `make check-js-cov`) + 12-test real-Electron E2E suite (`desktop/electron/e2e/`) |
| 16 | Actions Command Center (`#dlg-actions`): redundant `"Проверить эффект"` button, verbose preview table & raw `{}` JSON — user wants the entire developer command-runner panel retired in favor of direct domain-tab controls | Commands dumped into generic `#dlg-actions` instead of native controls inside domain tabs | **Queued (`v2.23.2` P0)** | Retire `#dlg-actions` (`Центр действий`) from primary UI once 100% of domain actions are wired directly inside their respective domain tabs |
| 17 | Age-0 newborn showing `Фокус месяца: Школа/Учёба/Друзья/Хобби` and adult-style 10-pair Aspiration Reflection quiz | Missing age gate on Monthly Focus (`<6`) and Aspiration Reflection (`<13`) | **Queued (`v2.23.2` P0)** | Gate Monthly Focus presets by age stage (`0–5` Early Childhood vs `6–17` School vs `18+` Adult) and lock Aspiration Reflection quiz until age 13+ |
| 18 | Unconditional giant Sports/Olympics/Go/Chess/Club card on Career tab; Education tab did not show active enrollment or earned degrees; unemployed adults labeled `"Учёба / свободный график"` | `#sports-career-panel` always expanded; `query.education` omitted `enrolled_degrees`/`earned_degrees`; misleading RU `dossier.independent` label | **Fixed (`v2.23.1`)** | Collapsed `#sports-career-panel` into `<details>` unless engaged; added `#education-academic-status` showing active degree(s) + remaining months + earned degrees; fixed `dossier.independent` to `Без работы / свободный график` |

---

## Part B — File-by-File TUI ↔ Desktop Feature Parity Audit

### 1. TUI-Only Features Missing or Degraded in Desktop (`internal/tui/` → `internal/webui/`)

1. **Parenting Controls Read-Only in Desktop**: TUI `internal/tui/parenting_modal.go:16-105` wires `set_child_school`, `set_child_focus`, `toggle_child_extra`, `mentor_child`; Desktop `render_profile.js:601-606` is read-only.
2. **Elder Care & Age 65+ Self-Care Missing in Desktop**: TUI `internal/tui/elder_care_modal.go:15-85` wires `set_parent_care` (5 modes) and Age 65+ `set_self_elder_care` (4 modes + physio + adaptive); Desktop `render_profile.js:617-628` only shows `Estrange`.
3. **Social/Romance Depth Missing in Desktop**:
   - Contraception (`internal/tui/contraception_modal.go:15-75` → `set_contraception`)
   - Social Circles & BW Priorities (`internal/tui/social_circles_modal.go:15-105` → `set_social_priority`)
   - Household Disputes / Mediation (`internal/tui/dispute_modal.go:70, 206` → `resolve_dispute`)
   - Wedding Planner (tier/honeymoon/prenup in `internal/tui/travel_wedding_modal.go:142`)
   - Dating Profile fine filters (min/max age, radius, bio, hobby/edu/family filters in `internal/tui/dating_modal.go:99`)
   - Family Planning surrogacy, fertility prep & `end_parental_leave_early` (`internal/tui/family_plan_modal.go:68-96`)
4. **Autopilot Preset & 8 Individual Milestone Guardrails**: TUI `internal/tui/autopilot_modal.go:15-120` configures preset + 8 guardrails; Desktop only toggles on/off with hardcoded `balanced`.
5. **Evolved World Continuation (`StartNewLifeInEvolvedWorld`)**: TUI `hall_of_fame_modal.go:63`, `endscreen.go:41`, `model_launch.go:106`; absent from Desktop & `internal/server/`.
6. **Pet Custody Override on Death/Succession**: TUI `endscreen.go:54-60, 432`; Desktop `actions.js:680` sends only `{ heir_id }`.
7. **Markets & Private Deals Depth**: TUI `model_keys_markets_items.go:229-382`, `liquidation_modal.go:57` have Easy/Pro toggle, sector filter/sort, Bond tenor + `sell_bond`, CD open/redeem, actionable `invest_angel`/`commit_lp_fund`, and `sell_all_assets`; Desktop `render_money.js:244-294` hardcodes 5Y bonds and renders CDs/Angel/LP read-only.
8. **Credit & Loans Depth**: TUI `credit_modal.go:102-234` wires configurable refi, prepay presets, credit line draw/repay, SBLOC repay, and voluntary bankruptcy; Desktop `render_money.js:215-228` hardcodes refi/SBLOC and omits prepay/credit-line/bankruptcy buttons.
9. **Business Lifecycle Actions**: TUI `model_keys_biz_social.go:83-244` wires levers, debt, cofounder, funding rounds, franchise, M&A, IPO, foreign subsidiary, premises, exit directly on businesses; Desktop `render_center.js:1126-1201` shows a read-only table + hospitality/expansion only.
10. **Estate, Secrets, Crime, Remittances & Owned Real Estate Depth**:
    - Estate (`estate_modal.go:188-290`): primary heir/guardian pickers, business heir/handover, child trusts, charity, foundation.
    - Secrets (`secrets_modal.go:74-141`): `counter_intel`, `preemptive_confess`, `hire_pi`, `corporate_espionage`, `cancel_covert_op`.
    - Crime (`crime_modal.go`): laundering modes, crew roles, bribery, expungement, civil counsel.
    - Remittances (`remittance_modal.go:48-69`): recurring `set_remittance` (Desktop only sends hardcoded `$500` one-off).
    - Inventory/Real Estate (`model_keys_markets_items.go:485-626`): `designate_heirloom`, `sell_property`, `repair_property`, `renovate_property`, `set_property_rent`, `toggle_property_rental`.
11. **Settings Missing in Desktop (`dlg-settings` vs `settings_modal.go`)**: Default Cadence (`1m`/`3m`/`12m`), Storyteller Pacing Preset, Default Birth Region, Pro Markets Default, Autopilot on Start / Preset / Milestone Mode, Chronicle Pronoun Policy.
12. **Global 1,116-City Search & Promote**: TUI `global_search.go:41-106` (`promote_and_relocate`); Desktop only lists up to 14 already-promoted cities.
13. **Cashflow `monthly`/`annual`/`ytd` Period Switcher** & **Dedicated Keyboard Shortcut Help Overlay (`?`)**.

### 2. Desktop-Only Features Missing or Degraded in TUI (`internal/webui/` → `internal/tui/`)

1. **Custom Birth Studio Enhancements**: Saved Character Presets, Innate Attribute Point-Buy (55) & Sandbox (1–20) sliders, Birth Era selector, Secondary Ethnicity, Social Stratum, Traditional Livelihood, Birth Registration, and manual `BS25-…` Challenge Code entry (`model_launch.go:175-295`).
2. **Aspiration Profile Quiz & Printable Life Album Export**: Interactive 10-pair `"The Life I Wish For"` quiz (`sim.save_aspiration_profile`) & Life Album export (`query.life_album`).
3. **Interactive Weekly Life Rhythm / Goals / Vows / Rituals / Passion Projects / Collections / Sanctuary Editors**: TUI `desk.go:541` & `housing_modal.go:259` only show read-only summaries.
4. **Interactive Operational Verticals Panels**: Creative Studio, Inventor Lab, Sports/Idol/Symphony/Olympics/Board Games/Clubs, and Regulated Gambling (`views.go:1060-1074` is summary-only).
5. **Hall of Fame Trophy Wall & Side-by-Side Life Comparison**: `hall_of_fame_modal.go` lacks Trophy Wall and Compare Two Lives.
6. **Personal Memoir Notes (`add_journal_note`), Chronicle Starring (`toggle_star_chronicle`), On This Day, and Death Birth-Cohort Reflection / AI Prompt Copy**.
7. **In-TUI Replay Export/Verify & Open-Data Licenses Viewer** (currently CLI-only flags).

---

## Part C — `v2.23.2` Synchronization Plan & Machine-Enforced Parity Contract

1. **Wave P0 (Core Gameplay, Social, Finance, Succession & Actions Hub Cleanup)**:
   - Actions Hub UX cleanup (Item 16) + Age-0 Focus/Aspiration gating (Item 17).
   - Desktop interactive Parenting, Elder Care + Age-65 Self-Care, Contraception, Social Circles, Disputes, Wedding Planner, full Dating Filters, Surrogacy/Parental Leave.
   - Desktop interactive Markets (Bond tenor + sell, CDs, Angel/LP, Easy/Pro, sector filter/sort), Credit (prepay, credit line, SBLOC repay, voluntary bankruptcy), Business lifecycle actions, Estate (trusts/charity/foundation/guardian), recurring Remittances, Real Estate management, Pet Custody Override, and Evolved World continuation.
2. **Wave P1 (Autopilot, Settings & TUI Studio/Verticals Catch-Up)**:
   - Desktop Autopilot Configurator (preset + 8 milestone guardrails) + unified `SessionPrefsDTO` & `dlg-settings` sync (cadence, storyteller, birth region, pronoun policy, autopilot defaults).
   - TUI Launch Studio catch-up (Saved Presets, Point-Buy/Sandbox sliders, Birth Era, `BS25-…` Challenge Code) + TUI modals for Weekly Rhythm/Goals/Vows/Sanctuary and Creative/Inventor/Sports/Gambling verticals.
3. **Wave P2 (Discovery, Tools & Secondary Views)**:
   - Desktop Global 1,116-City Search & Promote, Secrets covert ops, Crime laundering/bribery/counsel, Cashflow period switcher, `?` shortcut cheat sheet.
   - TUI Hall of Fame Trophy Wall + Compare Lives, Personal Notes + Chronicle Starring, Death Birth-Cohort Reflection, and in-TUI Replay Export/Verify.
4. **Automated Parity Contract (`internal/server/parity_contract_test.go`)**:
   - `TestTUIAndDesktopCommandParity`: fails CI if any new `sim.Cmd*` is wired in only one client without an explicit reviewed allowlist entry.
   - `TestSettingsPrefsParity`: asserts 1:1 mapping across `config.Config`, `wire.SessionPrefsDTO`, `dispatcher.go`, `settings_modal.go`, and `dlg-settings`.
   - `TestGenericQueryViewCoverage` & `TestLaunchOptionsFieldParity`: prevents any new query view or `LaunchOptions` field from shipping single-client.
