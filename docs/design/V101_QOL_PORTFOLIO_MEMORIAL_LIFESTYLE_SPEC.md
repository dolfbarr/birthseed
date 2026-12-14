# Worldline Post-GA QoL Technical Specification: Portfolio Controls, Configurable Auto-Invest, Deceased Contact Causes & Direct Lifestyle Picker

- **Status:** Planned (`v1.0.4` — Post-GA QoL Patch; re-sequenced behind `v1.0.1` Golden/SQLite Foundation, `v1.0.2` TUI UI-Kit Unification & `v1.0.3` Stitch Design System Overhaul)
- **Target Release:** `v1.0.4` (`QoL Upgrades, Vital Causality Inspector & v1.0.0 Dead Hooks` — originally drafted under `V101` identifier)
- **Codebase Anchors:**
  - `internal/tui/{model,items_view,settings_modal,views_v01b,drawer,desk,modals}.go`
  - `internal/config/config.go`
  - `internal/systems/household/stress_strain.go`, `internal/systems/health/system.go`
  - `internal/sim/{queries,queries_actions,commands_modern}.go`
  - `packs/modern-2026/locale/{en,ru,chronicle_en,chronicle_ru}.yaml`
- **Hard Invariants:**
  - Strict acyclic package DAG (`internal/config` never imports simulation packages; `internal/systems/*` never import `i18n`, `sim`, or each other).
  - 100% deterministic simulation (`Ledger.VerifyConservation()`, sorted ID iteration).
  - Additive YAML schema compatibility for `~/.config/worldline/config.yaml` (zero breakage for `v1.0.0` configs).
  - Bilingual EN/RU `packcheck` + `l10n_audit_test` + `l10n_ast_test` parity.
  - Per-package statement coverage thresholds (`domain`/`systems/*`/`sim`/`packs` `>= 85%`, `tui >= 75%`).

---

## 1. Batch / Full Share Liquidation (`Sell All`) & Trade Sizing

### Verified Root Cause
- [`sellAssetEnvelope`](../../internal/tui/model.go#L2770-L2779) hardcodes `Qty: 1` for any holding where `OwnedMillis >= 1000` (selling only fractional shares in full when `0 < OwnedMillis < 1000`).
- Easy Mode `[S]` ([`model.go:2851-2860`](../../internal/tui/model.go#L2851-L2860), [`items_view.go:761-787`](../../internal/tui/items_view.go#L761-L787)) sells `1` share of only the first holding in `mkts.Equities`, forcing dozens or hundreds of repetitive confirmations when liquidating large positions.

### Target Design
1. **Trade Quantity / Liquidation Modal (`[S]` on Easy & Pro Markets):**
   - Replace instant `1`-share preview on `[S]` with a dedicated liquidation picker modal offering explicit presets:
     - `1 share` (or exact fractional remainder if `< 1.000` share)
     - `25%` of holding (`Floor` to whole shares or millis)
     - `50%` of holding
     - **`Max Sellable (100% of unlocked position)`**: automatically clamps to `v0.20.2` 6-month IPO founder share lockup (`FounderLockUntilTick`) and `v0.20.5` SBLOC `50%` LTV collateral headroom so max-sell previews never fail unnecessarily.
   - **Easy & Pro `Sell All Holdings` Action:** Batch-liquidate all unlocked equity positions above the SBLOC collateral floor cleanly with an itemized `Preview()` showing gross proceeds, Capital Gains Tax withholding, and net cash credited.
2. **Pro Markets Buy Sizing Presets:**
   - Support cycleable buy sizing presets (`1`, `5`, `10`, `25% Cash`, `50% Cash`) on `[B]` / `Enter` in Pro Markets alongside existing single-share execution.

---

## 2. Configurable Auto-Invest Engine (Eliminate Cash-Drain Compounding)

### Verified Root Cause
- [`runMonthlyAutoInvest`](../../internal/tui/items_view.go#L1168-L1206) currently calculates `surplus := hud.CashLocal - reserve` and allocates `budgetLocal := surplus * 15 / 100` on **total excess cash balance** every month against a fixed `reserve = max(3 * (MonthlyRentLocal + MonthlyLivingLocal), $3,000 FX-scaled)`.
- Compounding `15%/mo` against *total cash surplus* instead of *monthly net income* leaves `0.85^12 = 14.2%` of excess cash after 12 months (~`85.8%` swept out into assets), causing players to see ~`85%` of their cash invested while believing "15% auto-invest" only leaves ~`15%`.
- [`Config.AutoInvestMode`](../../internal/config/config.go#L52) currently persists only the target bucket (`off | bonds | index | tech`) with zero configuration for calculation basis, contribution rate, or cash reserve threshold.

### Target Design
1. **Additive `config.Config` Schema Extensions (`internal/config/config.go`):**
   - `AutoInvestMode string` (`"off" | "bonds" | "index" | "tech" | "balanced_50_50"`)
   - `AutoInvestBasis string` (`"net_income"` default | `"cash_surplus"`):
     - **`net_income` (default):** Invests `AutoInvestPct%` strictly of **positive monthly net cashflow** (`MonthlyIncome - MonthlyExpenses > 0`) *only when post-purchase cash stays `>= reserve`*. Never drains existing cash savings during zero-income or deficit months.
     - **`cash_surplus` (Sweep mode):** Opt-in sweeper investing `AutoInvestPct%` of cash strictly above the configured reserve floor.
   - `AutoInvestPct int` (`5 | 10 | 15 | 25 | 50 | 75`, normalized safely; default `15`).
   - `AutoInvestReserveMonths int` (`3 | 6 | 12 | 24` months of `(MonthlyRentLocal + MonthlyLivingLocal)`, floored to `$3,000` FX-scaled; default `6`).
2. **Markets `[A]` Config Modal & `[F2]` Settings Parity (`internal/tui/{items_view,settings_modal,model}.go`):**
   - Pressing `[A]` (or clicking `[A: Auto-Invest]` on Markets) opens a compact interactive Auto-Invest Configuration modal cycling Target Asset, Basis (`Net Income` vs `Cash Surplus`), Rate (`%`), and Reserve Floor (`Months`), persisting via `config.Save`.
   - Mirror the same 4 fields in `[F2]` Settings modal (`settings_modal.go`).
   - Render a live normalized rule summary directly in Easy & Pro Markets (e.g., `Auto-Invest: 15% of net income -> Index ETF (keep 6m reserve)` / `Автоинвест: 15% от чист. дохода -> Индексный фонд (резерв 6 мес.)`).

---

## 3. Deceased Contact Cause of Death

### Verified Root Cause
- [`internal/systems/health/system.go:601-603`](../../internal/systems/health/system.go#L601-L603) and [`343-353`](../../internal/systems/health/system.go#L343-L353) already assign `pc.DeathCauseKey` (`PickDeathCauseKey`) and emit `modern.EventPersonDied` with `PersonDiedPayload{PersonID, AgeYears, DeathCauseKey}` for every dying NPC (plus overdose attribution in `commands_habits.go:639` and syndicate ambush in `DeathCauseSyndicateRetaliation`).
- However, three downstream consumers discard or omit `DeathCauseKey`:
  1. [`HandlePersonDied`](../../internal/systems/household/stress_strain.go#L383-L408) omits `Cause` / `DeathCauseKey` when recording `modern.chron.relative_died` and building `modern.story.bereavement.body`.
  2. [`SocialContactRow`](../../internal/sim/queries.go#L1104-L1179) in `QuerySocial` has no `DeathCauseKey`, `DeathCauseText`, or `DeathYear` fields.
  3. [`views_v01b.go:973-976`](../../internal/tui/views_v01b.go#L973-L976) (`[3] People -> Memorial`) and [`drawer.go:483-560`](../../internal/tui/drawer.go#L483-L560) (`[i]` Inspect Person Drawer) display only `(Deceased)` / `(Умер)` with zero cause of death.

### Target Design
1. **Query & Event Payload Propagation (`internal/sim/queries.go`, `internal/systems/household/stress_strain.go`):**
   - Add `DeathCauseKey`, `DeathCauseText`, and `DeathYear` (when `DeathTick > 0`) on `SocialContactRow`. Resolve `modern.death_cause.<key>` with clean fallback (`"unknown"` when pre-existing deceased contacts lack a stored key).
   - Ensure `DeathTick` is persisted/populated reliably for all NPC deaths and `PersonDiedPayload.DeathCauseKey` is forwarded as a `Cause` `TextRef` parameter (with safe fallback `"unknown"` when omitted in legacy/synthetic tests) into `modern.chron.relative_died` and `modern.story.bereavement.body`.
2. **Bilingual Memorial, Drawer & Chronicle Templates (`internal/tui`, `packs/modern-2026/locale`):**
   - Render concise cause of death directly on Memorial rows in `[3] People` (e.g., `† Elena Sokolova · Mother · Age 74 (Deceased · Cardiovascular)` / `† Елена Соколова · Мать · Возр. 74 (Умерла · Сердечно-сосудистое)`).
   - Add `Cause of Death` / `Причина смерти` (and `Year Died` / `Год смерти` when available) inside `InspectPerson` in `[i]` Drawer.
   - Update `modern.chron.relative_died`, `chron.book.relative_died.*`, and `modern.story.bereavement.body` in `en.yaml`, `ru.yaml`, `chronicle_en.yaml`, and `chronicle_ru.yaml` to surface `{{.Cause}}` naturally with full `rumorph` gender/case parity.

---

## 4. Direct 5-Tier Lifestyle Picker Modal

### Verified Root Cause
- Desk `[S]` (`"s"`, [`model.go:2654-2657`](../../internal/tui/model.go#L2654-L2657)), Desk Lifestyle click ([`desk.go:436-438`](../../internal/tui/desk.go#L436-L438)), and Actions Hub `wellness:set_lifestyle` ([`queries_actions.go:724-770`](../../internal/sim/queries_actions.go#L724-L770)) rely on single-step `nextLifestyle(ch.LifestyleTier)` cycling (`Frugal -> Modest -> Comfortable -> Luxury -> Ultra -> Frugal`), requiring up to 4 separate preview confirmations to switch directly to a chosen tier.

### Target Design
1. **`LifestyleModal` Direct Tier Selector (`internal/tui/lifestyle_modal.go`, `model.go`, `desk.go`):**
   - Triggered by `[S]` on `[1] Life` Desk, clicking `Lifestyle: [...]` on Desk, or `wellness:set_lifestyle` in Actions Hub (`[/]`).
   - Lists all `5` tiers (`frugal`, `modest`, `comfortable`, `luxury`, `ultra`) with:
     - Active `[Current]` / `[Текущий]` badge and cursor pre-positioned on current tier.
     - Upfront localized monthly cost (`FormatDisplayMoney` in configured display currency), Bandwidth impact, monthly Stress/Health/Reputation effects, and clear affordability indicator (`Cash Runway < 1m` warning if unaffordable).
     - `Enter` / Click on any tier closes `LifestyleModal` and opens `CmdSetLifestyle` confirmation `Preview()` directly for that tier (keeping `ActionsHub` / direct commands intact for automated scripts).
     - Supports `Tab` Minimize to Dock, `Esc` Cancel, `Up/Down`/`1-5` hotkeys, mouse click/wheel, Cyrillic ЙЦУКЕН normalization, and `80x24`–`120x36` viewports.

---

## 5. Verification Contract

- **Unit & Integration Tests:**
  - `sell_asset` batch/max-sell/sell-all tests (incl. IPO 6m lockup & SBLOC 50% LTV clamp parity).
  - Auto-Invest unit + config round-trip tests verifying `net_income` basis leaves cash reserves intact while investing `%` of monthly net surplus, plus `cash_surplus` sweep parity.
  - NPC `DeathCauseKey` propagation tests across `HandlePersonDied` -> Chronicle/Bereavement -> `QuerySocial.Memorial` -> `[3] People` / `[i]` Drawer rendering (`en`/`ru`).
  - `LifestyleModal` direct 1-step jump tests across all 5 tiers, minimize dock, and `80x24` layout geometry.
- **Gates:** Zero `packcheck` / `l10n_audit_test` / `l10n_ast_test` violations, `make check` passing (`kernel >= 90%`, `domain`/`sim`/`systems/*`/`config` `>= 85%`, `tui >= 75%`), and fresh `tuishot` PNGs visually verified via `read_file`.
