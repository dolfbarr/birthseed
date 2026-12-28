# Birthseed v3.2.0 Adversarial QA Master Audit (Engine, Economy, Logic, Security, Parity, Desktop/Electron, TUI & CLI)

> **Status (`2026-12-28` — Historical / Substantially Remediated):** Point-in-time `v3.2.0`–`v3.2.1` adversarial audit. P0/P1 findings were remediated across `v3.2.2`–`v4.8.0` (with TUI/Desktop parity policy superseded by [`ADR-0010`](../architecture/ADR-0010-v5x-tui-parity-and-desktop-allowlist-policy.md)); any residual tracked items are reconciled in [`ROADMAP.md` §1e](../architecture/ROADMAP.md#1e-engineering-qa-uiux--code-audits-reconciliation-docsengineering).

- **Date:** 2026-12-27
- **Audited Revisions:** Live binary/Chromium/Electron/TUI testing started on `b7f9751c` (`v3.2.0`); static, gameplay-logic, security, and UI/UX findings re-verified against `main` `HEAD` (`60f678f2`, `v3.2.1` playtest polish).
- **Companion Reports Saved in Repo:**
  - Desktop / WebUI UI/UX Research Audit: [V320_DESKTOP_UI_UX_RESEARCH.md](./V320_DESKTOP_UI_UX_RESEARCH.md)
  - TUI UI/UX Research Audit: [V320_TUI_UI_UX_RESEARCH.md](./V320_TUI_UI_UX_RESEARCH.md)
- **Test Methodology:**
  1. Exhaustive Go simulation, economy, exploit, and absurd corner-case break-tests across `internal/sim` & `internal/server` (`200+` commands x infant/child/teen/adult/elder/prison/dead/ironman/non-sandbox + 24 multi-seed/multi-era/cradle-to-grave runs + `cmd/playthrough` 19 scenarios + `tools/balance` calibration).
  2. Live headless Chromium CDP sweep across all 5 tabs, 22+ subtabs, enabled-button clicker, EN/RU, Light/Obsidian Dark, `1280x800` / `1024x768` / `960x700` + visual inspection of 36 PNG captures.
  3. Real Electron `v35.7.5` Desktop E2E runs (official 13-test suite + custom adversarial shell/scenario/corrupt-userdata/destructive suites across curated scenarios, JPY/EUR/IDR/USD, resize, IPC PDF guard, elder-to-death modal).
  4. Exhaustive TUI modal/viewport torture across 47 canonical modals, 8 tabs, 9 viewports (`0x0`..`240x80`), Cyrillic ЙЦУКЕН, 375 real `tools/tuishot` PNG captures, and CLI flag/subcommand fuzzing.
  5. Security, `-race` HTTP/WS concurrency, RFC 6455 framing, hostile YAML mod packs, SQLite save/load round-trip & corruption resilience, replay tamper verification, challenge code fuzzing, and `GOOS=js GOARCH=wasm` WASM build/bridge audit.
  6. Static TUI ↔ Desktop feature parity, `LaunchOptions` / `SessionPrefsDTO` parity, EN/RU localization, and Gameplay Logic / Engine↔UI formula coherence audit.

---

## Executive Dashboard (Verified Unique Defects)

| Domain | P0 (Critical) | P1 (High) | P2 (Medium) | P3 (Low) |
| :--- | ---: | ---: | ---: | ---: |
| **1. Simulation, Economy, Exploits & Absurd Cases** | 3 | 5 | 4 | 1 |
| **2. Gameplay Logic, Formulas & Engine↔UI Coherence** | 2 | 10 | 3 | 0 |
| **3. Security, Concurrency, SQLite, Packs, Replay & WASM** | 1 | 6 | 5 | 2 |
| **4. Desktop / WebUI Broken Commands, Parity & Electron** | 7 | 11 | 6 | 3 |
| **5. TUI Layout, Mouse, Hotkeys & CLI** | 8 | 11 | 10 | 5 |
| **6. Desktop UI/UX Research** *(see companion doc)* | 12 | 16 | 13 | 3 |
| **7. TUI UI/UX Research** *(see companion doc)* | *(included in #5 + companion doc)* | | | |

---

## Section 1 — Simulation, Economy, Exploits & Absurd Corner Cases

### P0 — Critical Exploits & Broken Determinism

1. **[P0] Same-Tick Risk-Free Treasury Money Printer (`contribute_retirement` + `withdraw_retirement`) & Unverified Singapore CPF Carve-Out**
   - **Code:** `internal/sim/commands_retirement.go#L206-L214`, `#L446-L464`.
   - **Repro (A):** Unemployed age-65 USA actor with `$0` income and `$100k` cash executes `contribute_retirement(2000000)` then `withdraw_retirement(2000000)` in the **same tick (0 ticks)**.
   - **Observed (A):** Cash increases `$100,000 -> $101,960` (**+$1,960 / +9.8% risk-free cash minted straight from Treasury**; up to **+19.25%** in 55%-tax countries). `Plan()` pays an immediate EET cash rebate from `TreasuryID` with zero taxable income check, while withdrawals at `AgeYears >= UnlockAge` are taxed at `0.65 * IncomeTaxRate`.
   - **Repro (B):** Age-25 actor in `SGP` (`WrapperMandatoryProvident`) executes `contribute_retirement` + `withdraw_retirement(..., reason: "housing")` in the same tick without buying housing or incurring medical costs -> **0% early-withdrawal penalty**, converting locked CPF into unrestricted cash.

2. **[P0] Infinite Same-Tick Health Potion Exploit (`visit_clinic_workup`)**
   - **Code:** `internal/sim/commands_v2190.go#L67-L157`.
   - **Repro:** Set adult Health to `5.0`, invoke `visit_clinic_workup({mode: "symptom_workup"})` 50 times in **0 ticks**.
   - **Observed:** Health heals `5.0 -> 100.0` instantaneously (`+2.0` HP per call; `dental_checkup` adds `+1.5` HP per call) with zero cooldown, zero symptom/neglect check, zero age gate (works at Age 0), and zero incarceration gate (works in prison).

3. **[P0] `replay.export` → `replay.verify` Fails on Real Runs & Forked Timelines**
   - **Code:** `internal/sim/replay.go#L158-L185`, `#L224-L246`, `internal/sim/engine.go#L473-L489`.
   - **Observed:** Exporting a run containing opportunities/interrupts or a forked timeline and passing it to `replay.verify` returns `verified: false` (`resolve_interrupt apply failed: no pending interrupts` or `digest mismatch`).
   - **Root Cause:** `VerifyReplay` calls `eng.Advance(delta)` once instead of looping until `Clock.Tick == rec.Tick` (early returns on `opportunity`/`coming_of_age` desync tick alignment); forked timelines omit pre-fork ancestor commands; custom-birth `LaunchOptions` (`CountryISO3`, `CityDefID`, `StartingCashUSD`, `BirthRegion`) are not persisted for replay reconstruction.

### P1 — Gate Bypasses, Infinite Stress Wipe & Missing Locale Keys

4. **[P1] Infinite Same-Tick Stress Wipe (`elect_palliative_care`)**
   - **Code:** `internal/sim/commands_v2190.go#L369-L407`.
   - **Observed:** Calling `elect_palliative_care({elect_hospice: true, advance_directive_dnr: true})` 10 times in 0 ticks wipes Stress `100.0 -> 0.0` for `$0` because `Plan()` never checks `ElectedHospice == true`.

5. **[P1] Incarcerated Prisoner Border Escape & Outside-World Bypasses**
   - **Code:** `internal/sim/commands_v2190.go#L846-L942` (`attempt_irregular_crossing`), `#L1035-L1154` (`attempt_defection`), `commands_romance.go#L612-L635`, `commands_v2230.go#L723-L750` (`start_passion_project`), `commands_v2180.go#L1011-L1030` (`start_self_build`), `commands_v2190.go#L1168-L1190` (`donate_blood`).
   - **Observed:** An incarcerated US prisoner (60 months left) executes `attempt_irregular_crossing({target_iso3: "DEU"})` and teleports to Germany while simultaneously remaining `LegalStatusIncarcerated`. Incarcerated PRK prisoners can spam `attempt_defection` 6x in 0 ticks. Prisoners can also go on dates (`romance_action`), start building wooden sailboats (`start_passion_project`), start self-build home construction (`start_self_build`), donate blood (`donate_blood`), and trade equities/bonds/real estate.

6. **[P1] Age-0 Infant & Age-8 Child Financial, Covert & Legal Bypasses**
   - **Code:** `commands_equities.go#L147-L166` (`buy_asset`), `commands_bonds.go#L34-L54` (`buy_bond`), `commands_secrets.go#L843-L860` (`counter_intel`), `commands_migration_v140.go#L57-L75,L225` (remittances), `commands_v2130.go#L1377-L1410` (`toggle_gambling_self_exclusion`), `commands_v2140.go#L231-L265` (`write_heir_letter`), `commands_v2180.go#L1424-L1475` (`co_own_property` at Age 8).
   - **Observed:** Age-0 newborns with cash can buy stocks & sovereign bonds, run covert counter-intel leak sweeps, send international remittances, toggle gambling self-exclusion, write heir letters, retain legal defense, set `grind_career` focus, and mutate inherited businesses/properties; Age-8 children can co-own property.

7. **[P1] Missing Locale Keys Rendered Verbatim (`[missing:...]`) in Live EN & RU Runs**
   - **`[missing:modern.stage.primary]`**: `internal/systems/social/networking_v130.go#L392` / `queries_social.go#L286` / `wire_bridge.go#L1325` (reproduced across 8 seeds on schoolmates in both EN and RU).
   - **`[missing:modern.vital.relief.nature_retreat]` & `[missing:modern.vital.relief.community_bond]`**: `internal/sim/queries_vitals.go#L662` synthesizes `"modern.vital.relief." + ru.Channel` instead of rendering `ru.Source` (`modern.relief.story_*`).

8. **[P1] `UP-71` Raw English & `snake_case` Error Leaks in `internal/server`**
   - 18+ hardcoded `&wire.RPCError{Message: "..."}` paths bypass `s.rpcError()` in `dispatcher.go` (`L347, L583, L943, L1075, L1085, L1088, L1142, L1151, L1179, L1209, L1223, L1227, L1332, L1359, L1386`), `v2160_studio.go` (`L89, L126`), and `v260_parity.go` (`L248, L263`), leaking raw English (`"cannot fork an ironman timeline"`, `"unknown method: ..."`, `"timeline_id does not match active timeline"`) in Russian UI.

### P2 / P3 — Post-Mortem Zombies, Overflow & Schema Drift

9. **[P2] Post-Mortem Zombie Actions (`write_heir_letter`, `set_focus`)**: Dead actors (`Alive == false`) can author heir letters and switch monthly focus (`commands_v2140.go#L241-L246`, `commands.go#L439-L465`).
10. **[P2] `sandbox_grant_cash` Plan vs Execute Int64 Overflow**: `math.MaxInt64` / `math.MinInt64` preview as `Valid: true` (wrapping negative in `GuaranteedDeltas`), then fail on apply with raw kernel errors (`commands_v2110.go#L159-L195`).
11. **[P2] Unbounded Action Queue Flooding**: `QueuePlannedAction` (`planned_actions.go#L180-L234`) has no max queue cap and allows 40+ conflicting actions per tick.
12. **[P2] `commands.catalog` Wire Schema Type Mismatches**: `toggle_autopilot.milestones` advertised as `string` while Go expects `*MilestoneGuardrails` struct; `take_mortgage.term_months` advertised as `int` with string enum literals (`command_schema_gen.go#L1019-L1027`).
13. **[P3] Out-of-Range Extreme Inputs Silently Accepted**: `-1e9` / `1e18` floats in `set_business_levers`, `set_household_finance`, `update_routine_habits`, and `math.MaxInt64` / `-1_000_000` in `manage_dating_profile` / `add_journal_note`.

---

## Section 2 — Gameplay Logic, Formulas & Engine↔UI Coherence

### P0 — Misleading / Corrupted Core HUD Formulas

14. **[P0] Stress Monthly Drift Displays Equilibrium Target Sum (`+2.5/mo`, `+12.3/mo`, `+48.3/mo`) Instead of Net Monthly Change**
    - **Code:** `internal/sim/wire_bridge.go#L901-L910`, `internal/webui/assets/js/render_hud.js#L363-L380,L570-L573`.
    - **Observed:** Even when `Stress == Target` (actual drift `0.0/mo`) or `Stress > Target` (negative drift), the sidebar sums `StressDrivers` (`unit = "stress_eq"`) and appends `"/mo"`, displaying `+12.3/mo` or `+48.3/mo` in warning amber.

15. **[P0] Sidebar Net Worth Delta (`#cf-delta-badge`) Corrupts `>= $1M` Deltas by `FX` Factor (150x JPY / 16,000x IDR) + Phantom FX Loss**
    - **Code:** `internal/webui/assets/js/render_hud.js#L216-L227`, `format.js#L80-L91`, `internal/systems/household/system.go#L791`.
    - **Observed:** When `|dNw| >= $1M` USD, `render_hud.js` attaches the local currency symbol (`¥`, `Rp`, `₽`) to the **unconverted USD** magnitude (`+¥1.2M` instead of `+¥180.0M`). Additionally, a `0.6%` JPY/USD FX move on an ¥860M balance renders `3m: -¥5,313,710` despite only `-¥430k` in actual JPY spending.

### P1 — Contradictory State, Accounting Leaks, QBN Holes & Business Exploit

16. **[P1] `Target < Minimum` Contradiction & Recovery Mode Floor Trap**
    - **Code:** `internal/domain/modern/stress.go#L454-L479`, `queries_vitals.go#L350`, `internal/systems/household/stress_strain.go#L89-L95`.
    - **Observed:** Newborns show `Target 3 · Minimum 4` (`EffectiveTarget = 2.5 < RecoveryFloor = 4.0`). Switching to `Recover` focus traps stress at the higher `RecoveryFloor` instead of letting it settle to the lower normal equilibrium.

17. **[P1] Health Wear Formula Drift Between Simulation & Vitals Inspector**
    - **Code:** `stress_strain.go#L113-L146` & `household/system.go#L2495-L2505` vs `queries_vitals.go#L941-L959,L1014-L1020`.
    - **Observed:** Vitals Inspector projects stale stress-wear rates (`2.6/+1.0` with no 25 HP floor) and stale emergency-housing wear (`12 HP` floor, missing `healthStageMult`) that disagree with actual tick math.

18. **[P1] `Net Worth > Total Assets` With 0 Debt & Sidebar Cash ≠ Asset Donut Cash**
    - **Code:** `world_helpers.go#L232-L370`, `wire_v270.go#L163-L260`, `kernel/ledger.go#L212-L225`.
    - **Observed:** Live IDR (`Rp761,740.19` NW vs `Rp761,740.02` Assets; `Rp2,863.84` vs `Rp2,863.70` Cash) and JPY (`¥859,392,085.55` NW vs `¥859,392,081.05` Cash) screens disagree on the same tick due to `ConvertToReserve` floor truncation vs `math.Round` in `EstimateNetWorthUSD`. Worse, `query.balance_sheet` completely omits **Savings Accounts (`CompSavings`)**, **Offshore Balance**, **Family Office GP Equity**, and **Co-owned Properties**.

19. **[P1] Cashflow Sankey Labels Unpaid Debt Deficit as `"Savings Draw"` (`Из сбережений`)**
    - **Code:** `internal/webui/assets/js/render_viz.js#L294,L305,L391`.
    - **Observed:** Characters with `$0.00` Liquid Cash and `-$15.2k` Net Worth show `"Savings Draw $328"` funding monthly expenses instead of unpaid arrears / debt accrual.

20. **[P1] Life Book & Saved Lives Display USD (`$`) in `display_currency = local` Mode**
    - **Code:** `chronicle_bridge.go#L140-L142`, `timeline_preview.go#L48`, `currency_display.go#L454-L463`.
    - **Observed:** Semarang (IDR) Life Book shows `КАПИТАЛ Δ: -$95,543`; Tokyo (JPY) `#dlg-save-load` shows `$5.73M`.

21. **[P1] Detained / Pretrial-Custody Actors Still Receive Job Offers, Free-World Storylets & Enabled `Enter Political Career`**
    - **Code:** `opportunities/system.go#L71`, `events/system.go#L789`, `render_power.js#L524-L529`, `commands_politics_v2200.go#L1933`, `commands_politics.go#L67`.

22. **[P1] Employed Actors Receive Offers for Their Exact Current Role + Duplicate Offers Simultaneously**
    - **Code:** `commands_education.go#L1774-L1885`, `career_experience.go#L1163-L1190`, `opportunities/system.go#L390-L445`.
    - **Observed:** Live RU run showed an employed `Управляющий магазином` receiving `Вакансия: Управляющий магазином (Семаранг)` + two duplicate `Ученик-подмастерье` offers at once.

23. **[P1] 100x Cents/Dollars Unit Bug & Missing Preconditions in Storylets (`storylets_v290.yaml`, `storylets_v2120.yaml`, `storylets_v2170.yaml`, `storylets_v2180.yaml`, `storylets_v2190.yaml`, `storylets_v2200.yaml`, `storylets.yaml`)**
    - `storylets_v290.yaml#L118-L208` and `storylets_v2120.yaml#L14,L42,L61` specify `cost_usd`/`cash_delta_usd` in dollars instead of cents (`$5.00` tour, `$6.00` food stall, `$12.00` air freight, `$220.00` album advance), and creative storylets lack career/studio checks.
    - Missing domain preconditions: billionaires receive `v2180_moneylender_debt_trap`; only children receive `v217_sibling_rivalry_alliance`; orphans receive `practice_slowly_with_parent`; non-politicians receive `v2200_party_convention_speech` / `v2200_constitutional_court_ruling`; renters receive `elder_downsize_family_home`; childless-of-grandchildren seniors receive `elder_grandchild_mentorship`; 1-child parents receive `parent_sibling_rivalry`; any adult receives `v2190_neuro_late_diagnosis`.

24. **[P1] `Assist on Project` Defaulted onto 90yo Retired Grandmothers, Toddlers & Retail Aunts**
    - **Code:** `queries_social.go#L661-L672`, `commands_networking_v130.go#L345-L374`.

25. **[P1] Menopause & Surgical Menopause Bypassed in IVF (`CanCarryIVF`)**
    - **Code:** `internal/domain/modern/reproduction_v132.go#L118-L139`. Characters after hysterectomy/oophorectomy can still initiate and carry IVF pregnancies.

26. **[P1] Election Cycle `< 1 month` Phantom Ballot on Tick 0 / Fresh SimLOD Countries**
    - **Code:** `politics/system.go#L136-L140`, `queries_civic.go#L234-L237`, `wire_bridge.go#L2582`, `commands_politics_v2200.go#L1258-L1278`. `NextElectionTick == 0` displays `< 1 month` and allows voting when no election exists for 24–60 months.

27. **[P1] Business Scaling Exploit (`$0 -> $250M+` in 15–25y) + Unpaid OpEx Free-Ride + Pre-Tax Public Dividends**
    - **Code:** `commands_business.go#L632-L645` (zero-cooldown exponential hiring `max(12, Headcount)`), `business/system.go#L305,L471-L505` (unpaid marketing/compliance/rent silently skipped *after* `mktBoost` revenue credit), `#L720-L725` (dividends computed from pre-tax EBITDA).

### P2 — Minor Coherence & Formatting Bugs

28. **[P2] 27–28yo Shows `Biological Aging Wear (45+) -0.0`**: `SmoothStrehlerMildvanWear` starts at age 25 (`~0.0026 HP/mo`), emits `>= 1e-6` drivers, locale says `(45+)`, and `.toFixed(1)` renders `-0.0` (`first_principles_v2190.go#L214-L225`, `queries_vitals.go#L912`, `en.yaml#L7697`).
29. **[P2] Age-0 Newborn Shows `Childhood & School Load +10.0`**: `household/system.go#L1192-L1199` assigns `youthBase = 10` to ages 0–5 mapped to `"Childhood & School Load"`.
30. **[P2] Zero-Decimal Currencies (`JPY`, `IDR`, `KRW`, `VND`) Render `.55`/`.84` Cents** (`kernel/types.go#L195-L216`) + 61yo fathers generated as `"Junior Software Developer"` (`bootstrap.go#L2227-L2270`).

---

## Section 3 — Security, Concurrency, SQLite Storage, Mod Packs, Replays & WASM

### P0 — Critical Data Loss

31. **[P0] `sim.queue_action` & `sim.cancel_queued_action` Not Persisted to SQLite `command_log`**
    - **Code:** `internal/server/dispatcher.go#L1324-L1376`, `internal/sim/planned_actions.go#L243-L313`.
    - **Observed:** Both pending queued actions AND already-executed planned actions (prior to the 12-tick keyframe interval) **silently vanish** on `timeline.load` or replay, diverging snapshot state (`425406` -> `424826` bytes). Critical under `v3.2.1` which routes gameplay actions through the planned queue.

### P1 — DoS, Integrity, Isolation & Enforcement Bypasses

32. **[P1] `replay.verify` AUD-15 Tick Cap (`MaxReplayVerifyTicks = 2400`) Bypassed via `TargetTick` / `cmd.Tick` — Locks Global `Server.mu`**
    - **Code:** `internal/server/v260_parity.go#L229-L243`, `internal/sim/replay.go#L211-L238`. Passing `target_tick: 999999999` bypasses `totalTicks` summation and locks the entire server indefinitely.
33. **[P1] `VerifyReplay` Misses 6 Tamper Vectors**: Empty `SimPackHash` skips pack check; `ExpectedDigest.FinalAge`, `Alive`, `ScenarioID` are unchecked; `+1` `TargetTick` at interrupt passes; negative `TicksAdvance` silently ignored (`replay.go#L205-L254`).
34. **[P1] `timeline.fork` With `parent_id != activeTimelineID` Corrupts SQLite Lineage** (`dispatcher.go#L1150-L1197`): splices active engine's seed/snapshot onto an unrelated parent timeline metadata record.
35. **[P1] WASM `DemoBridge` 10-Year Tick Cap (`DemoMaxTicks = 120`) Bypassed via 3 RPCs**: `sim.step_until_boundary`, `sim.advance` with `{cadence: "yearly"}`, and `timeline.evolved_world` (`cmd/birthseed-wasm/bridge.go#L103-L128`).
36. **[P1] Slowloris & WebSocket 32-Slot Starvation DoS + 128 MiB RAM Allocation From 14-Byte Frames**: Zero `ReadTimeout`/`IdleTimeout` on `http.Server`, zero WS read/write deadlines or ping keepalive, and pre-read 4 MiB buffer allocation per frame (`ws_http.go#L129-L132`, `ws_rfc6455.go#L115-L212`, `handler.go#L167-L170`).
37. **[P1] `packs.Check()` Lacks Numeric Domain Bounds on `sectors.yaml`, `careers.yaml` & Standalone `geography.yaml`**: Disk packs with `base_price_usd: 9e18`, `wage_mult: 1e9`, `volatility: -5.0`, or negative tax rates pass `packs.Check()` with 0 diagnostics (`packs/packcheck.go#L303-L450`).

### P2 / P3 — Protocol, Lifecycle & Wire Bugs

38. **[P2] Tick-0 SQLite Save/Load Mutates `launch:parent_property` Checksum**: `bootstrap.go#L2088-L2097` omits `modern.NormalizePropertyDefaults`, mutating 7 fields on first reload.
39. **[P2] RFC 6455 WS Framing & Upgrade Violations**: Accepts orphan `wsOpContinuation`, interleaved `wsOpText` mid-fragmentation, non-zero `RSV1`, and `POST /ws` upgrade (`ws_rfc6455.go#L41-L207`).
40. **[P2] Cross-Host Loopback `Origin` Allowed Remotely + Wildcard `*` Reflected in CSP `connect-src`** (`ws_http.go#L279-L319`, `handler.go#L118-L137`).
41. **[P2] `Server.Close()` Leaves `s.archive` Non-Nil**: Post-close RPCs mutate RAM then fail SQLite commit & rollback (`dispatcher.go#L167-L178`).
42. **[P2] WebUI Pack Manager JSON Field Mismatch (`p.builtin` vs Go's `built_in`)**: Exposes `[Disable]` on core packs (`packs/discover.go#L27` vs `render_launch.js#L342`).
43. **[P3] `DecodeChallengeCode` Unbounded Payload + Unknown `ScenarioID` Returns `-32603` + Ignores `PackHashPrefix` Mismatch** (`challenge.go#L130-L163`); raw `"timeline archive not configured"` error leaks; `GET /js/` serves HTML directory listing (`handler.go#L66`).

---

## Section 4 — Desktop / WebUI Broken Commands, TUI↔Desktop Parity & Electron Shell

### P0 — Guaranteed 100%-Failure Desktop Commands (Live-Confirmed in Electron)

44. **[P0] `legal_defense` Always Fails JSON Unmarshaling**: Sends string `"private_counsel"` / `"public_defender"` to Go `Tier int` (`render_power.js#L338,L444,L799-L800` vs `commands_legal.go#L342`). **Live-confirmed in Electron** with red toast `"Invalid or incomplete parameters for this action."`.
45. **[P0] `file_civil_lawsuit` Sends Non-Existent Lawsuit Kinds**: Both enabled buttons send `"contract_dispute"` / `"defamation"` while Go only accepts `wrongful_termination`, `landlord_tenant_breach`, `ip_patent_infringement`, `defamation_nda`, `medical_malpractice` (`render_power.js#L442-L443,L829` vs `commands_v0213.go#L93-L150`).
46. **[P0] `rename_pet` Always Fails (`pet not found`)**: Hardcodes `pet_id: "active"` while Go only matches `""` or exact `pet.ID` (`render_profile.js#L1296` vs `commands_v2140.go#L414-L431`).
47. **[P0] `toggle_psych_med` Cannot Be Turned OFF**: Hardcodes `{enable: true}` (`render_profile.js#L978`).
48. **[P0] `cancer_screening` Enabled Button Fails for 30–44yo Eligible Actors**: Hardcodes `{program: "colonoscopy"}` (45+) even when `actions_hub` enabled it for `cervical_pap` (`render_profile.js#L780-L785,L990`).
49. **[P0] `apply_semester_exchange` & `start_gap_year` Hardcode `FRA` / `AUS`**: Fail for FRA/AUS residents and offer no destination picker (`render_center.js#L2139-L2140`).
50. **[P0] `renovate_property` Hardcodes `target_level: 1`**: Impossible to renovate past Level 1 in Desktop (`render_center.js#L2334-L2335`).

### P1 — Parity Gaps (`AGENTS.md §6 & §8`), Cache Corruption, Keyboard & Units

51. **[P1] Command Palette `change_name` Dead End**: Opens `#dlg-identity` which has zero `change_name`, `enter_civil_union`, or `toggle_discreet_mode` controls (`actions.js#L3578`, `index.html#L1158-L1197`).
52. **[P1] Major Direct-UI Parity Drift**:
    - **13 TUI Direct-UI commands missing in Desktop:** `change_name`, `toggle_discreet_mode`, `enter_civil_union`, `assign_business_heir`, `assign_business_premises`, `request_ict`, `recruit_crew`, `bribe_official`, `syndicate_buyout_clean`, `accept_witness_protection`, `cancel_covert_op`, `respond_reciprocal_care`, `set_contact_pin`.
    - **42 Desktop Direct-UI commands missing in TUI:** Retail banking (6), clinical healthcare (6), v2.170 education (5), creative/inventor/sports/leagues/clubs (17), gambling/appeals (3), housing/life QoL (5).
    - **Settings & Launch parity drift:** Desktop omits 4 TUI prefs (`default_birth_region`, `pro_markets_mode`, `autopilot_default`, `autopilot_milestone_mode`) + `LaunchEvolved2070` + Random-Birth `QuickStartPreset`; TUI omits 3 Desktop prefs + 7 Custom Birth fields; Desktop's `Break Reminder` setting (`#set-break-reminder`) has **zero timer implementation anywhere in the codebase**.
53. **[P1] `#dlg-actions` Schema Form Strips All `int`/`float`/`money_minor`/`*_id` Fields** (`render_panels.js#L393,L413-L418`), leaving non-preset commands unexecutable from Command Palette.
54. **[P1] `resetTimelineCaches()` Called BEFORE RPCs + Typo + Bookmark Leak Across Lives** (`actions.js#L2308,L2360,L2383,L2406,L2801`, `state.js#L420-L436`): Failed `timeline.load`/`challenge.start` wipes active session caches; `selectedAtlasISO` typo never clears `mapSelectedIso`; `bookmarkedSeqs` leaks across all lives; `startEvolvedWorld()` reads `res.id` instead of `res.timeline_id` (`actions.js#L1503-L1514`).
55. **[P1] Russian ЙЦУКЕН `/` Advances Simulation +1m Instead of Opening Actions Palette** (`main.js#L1041-L1053`: `e.key === '.'` precedes `/` and lacks `e.code === 'Slash'`).
56. **[P1] Imperial Units Setting Ignored (Live-Confirmed in Electron)**: HUD weather hardcodes `°C` (`v2140_analytics.go#L368`) and Desktop Housing hardcodes `m²`/`м²` (`render_center.js#L2228`).

### P2 / P3 — Async Races, Electron Shell Resilience & L10n Polish

57. **[P2] Async Race Conditions & Gating Holes**: Coalesced `refreshBundle()` drops post-command updates (`actions.js#L1942-L1962`); out-of-order preview/tab races + `openAmountPickerModal` keeps invalid submit enabled (`ui_kit.js#L658-L667`); `create_foundation` compares USD reserve against local minor units (`render_center.js#L3543-L3568`); `draft_legislation`/`lobby_policy` enabled for private citizens; `night_school` enabled for graduates; Credit Repay defaults to `$0` credit line; `confirmDialog()` stacks duplicate listeners on double-click.
58. **[P2] Electron Shell Edge Cases (`desktop/electron/src/main.ts`, `security.ts`, `preload.ts`)**:
    - `exportPDF` accepts empty HTML `''` (opening native Save dialog for blank PDF) and never clamps `defaultName` length (throwing unhandled `ENAMETOOLONG` on `>255`-byte filenames); `writeFileSync`/`renderBoundedHtmlToPdfBuffer` lack `try/catch`; each PDF allocates a new session partition; `render-process-gone` reloads infinitely without retry cap.
    - `boot_prepaint.js#L10-L17` overwrites server-injected `data-theme` on every launch because Electron's ephemeral port (`127.0.0.1:0`) has empty `localStorage` (theme FOUC).
    - First-boot OS Russian locale not forwarded to `SidecarSupervisor` (`main.ts#L747`).
    - `onSidecarStatus` and `onMaximizedChange` IPC events have **zero WebUI subscribers** (silent sidecar crashes; maximize/restore icon never updates).
    - Canceling native `saveTextFile()` dialog still shows a green `"Exported"` success toast (`actions.js#L2877`, `render_center.js#L4065`).
59. **[P3] Russian Grammar & Raw Currency Symbol**: Fractional years render `25.3 лет` instead of `25.3 года` (`format.js#L158`); `modern.err.age_max_detail` renders `до 21 лет` instead of `до 21 года` (`v320_errors_ru.yaml#L4-L6`); `BIST` ETF renders raw `₺` symbol (`elec_08_markets_jpy.png`); `set_organ_donor_status` hardcodes `opt_in` (cannot opt out).

---

## Section 5 — TUI & CLI Specific Defects (Summary; Full 32-Item Breakdown in [V320_TUI_UI_UX_RESEARCH.md](./V320_TUI_UI_UX_RESEARCH.md))

- **[P0]** Launch Screen mouse hitboxes shift onto wrong actions when saved timelines exist (`modals.go#L593-L726`); End Screen `[N: New Life]` mouse click skips Hall of Fame archival (`endscreen.go#L708-L710`); 23/40 modals have broken/frozen mouse-wheel scrolling; 5 modals chop right borders at `80x24`/`100x30`; `life_review`/`Interrupt`/`Opportunity` clip choices/footers; 12 raw `err.Error()` UI leaks; `business_levers`/`agency_rhythm`/`sanctuary` `minimizable` mismatch; Cyrillic `/`→`.` & `ж`→`:` bugs.
- **[P1]** Live TTY corruption from `os.Stderr` `[birthseed:error_contract:raw]` spam (47–68 lines/sweep via bare `&Engine{}` in `internal/sim/diff.go#L237-L249` and no-actor Launch Screen); CLI `pack init` (`cli_v200.go#L156`) and `verify-replay` (`cli_v250.go#L147`) silently ignore trailing flags (`--kind`, `--dir`, `--json`) because they omit `reorderFlagsFirst`.
- **[P2]** CLI `--lang xx` and negative `--headless-sim`/`--sim-batch`/`--ticks` accepted silently (`cmd/birthseed/main.go#L135-L178,L396-L399`); `export-replay` omits `sanitizeCLIPath` and unsafe `[:12]`/`[:16]` SHA slices (`cli_v250.go#L82-L164`); stale mouse hitboxes persist across `WindowSizeMsg`; `visa_matrix` search lacks mouse-escape filter/`Alt` guard/`Ctrl+H`; Russian gender bugs (`Элеонора · Дедушка`, `Эмили · Сын`, `София · Племянник`); Inspect Drawer offers `[Z] Детектив` (hire PI) on deceased relatives; raw `[boss]` in RU timeline diff (`internal/sim/diff.go#L608`).

---

## Section 6 — Verified-Clean Controls & Hardened Areas

- **Accounting Conservation:** 0 `Ledger.VerifyConservation()` failures across all fuzzing, economy, and 24 multi-seed/multi-era/cradle-to-grave runs + all 19 `cmd/playthrough` scenarios + 15/15 `tools/balance -calibrate-ci` checks.
- **Core Concurrency & Security Hardening:** 0 Go `-race` data races or deadlocks under parallel HTTP/WS RPC stress; Bearer auth `401`, external `Origin` `403`, 5 MiB HTTP body cap `413`, HTTP traversal probes `404`, unmasked/oversized/malformed basic WS frames, YAML alias bombs, symlink escapes outside `os.OpenRoot`, SQLite corruption/gzip-bomb/concurrent-handle writes, and `GOOS=js GOARCH=wasm` compilation all passed.
- **Absurd Corner-Case Defenses Working Today:** First-degree incest, minor/adult romance, necro-marriage/divorce, self-targeting, bigamy, sex-mismatched cancer screenings, unlicensed formal regulated hiring (`meetsRegulatedCareerGate`), infinite full-time job stacking, underage PhD/reverse mortgage, millionaire shelter claims, relocating to current city, non-citizen voting/candidacy, and non-sandbox/Ironman locks all held cleanly.

---

## Section 7 — Product Design Decisions Recorded During QA Review

1. **First-Degree Blood Incest vs Cousin Marriage (`RelCousin`):**
   - **Decision:** Keep first-degree / direct-line incest strictly prohibited (Steam/platform compliance, DAG family-tree & estate integrity). **Allow first-cousin romance & marriage (`RelCousin`) with jurisdiction-aware consequences** (update `HasForbiddenRomanticEdge` in `internal/domain/modern/dynasty_v0212.go#L72-L82` and `findAnySocialEdge` in `internal/sim/commands_romance.go#L641-L645`):
     - In jurisdictions where cousin marriage is legal: standard legal marriage + modest empirical autosomal recessive risk modifier (`+2–3 pp`) on offspring.
     - In jurisdictions where cousin marriage is legally restricted: do **not** hard-block — offer player choices with explicit consequences (informal/unregistered union without tax/inheritance protections, marriage abroad with non-recognition risk at home, social stigma / family trust penalties).
2. **Unlicensed Practice in Regulated Professions:**
   - **Decision:** Keep formal salaried hiring gate (`meetsRegulatedCareerGate`) strict; expose unlicensed practice exclusively as an intentional high-risk underground/gray-market mechanic (forged credential in `Underground` creating an active `Secret` + `Rule of Law`-scaled audit/fraud/malpractice prosecution risk, and expanding `SideHustleLicensedAdvisory` with explicit legal/inspection risk).
3. **Multi-Job Stacking / Overemployment:**
   - **Decision:** Keep unbounded 5–10 job stacking banned; optionally support a bounded 2nd job / remote overemployment slot gated by hard `Bandwidth/Mental Load` penalties, burnout/health wear, `Secrets` discovery & dual-firing risk, institutional incompatibilities (prison/military/public office/residency), and combined marginal tax brackets.
