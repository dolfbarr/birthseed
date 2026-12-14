# Worldline `v1.0.2`–`v1.0.4` Technical Specification: Dead Hooks, Unreachable Payloads & UX Parity

- **Status:** Audited & Scheduled across `v1.0.2` (UX/input/focus parity -> see [`TUI_UI_KIT_UNIFICATION_SPEC.md`](TUI_UI_KIT_UNIFICATION_SPEC.md)) and `v1.0.4` (QoL upgrades, Vital Inspector & `v1.0.0` Dead Hooks, following `v1.0.3` [`STITCH_DESIGN_SYSTEM_ANALYSIS.md`](STITCH_DESIGN_SYSTEM_ANALYSIS.md))
- **Target Releases:** `v1.0.2` (UX Contract Parity) & `v1.0.4` (Dead Hooks, Predicates, Items & Custom Launch Identity)
- **Scope Boundary:** Covers ONLY `v1.0.0` broken/unwired mechanics, hardcoded TUI payloads, and UX parity items not governed by `v1.1.0+` vertical specs (`MEDICINE_AND_LAW_OVERHAUL_SPEC.md`, `APTITUDES_AND_UNIVERSITY_EVENTS_SPEC.md`, `V130`–`V210`).
- **Primary Packages:** `internal/tui`, `internal/domain/modern`, `internal/systems/career`, `internal/systems/health`, `packs/modern-2026`

---

## 1. Summary of Scope Split (`v1.0.2` vs `v1.0.4` vs `v1.1.0+`)

| Track | Release | Scope |
|-------|---------|-------|
| **UI/UX Contract & Input Parity** | `v1.0.2` | Modal Z-order, hitbox leaks, HUD pill padding, wheel-vs-cursor snap, `maybeResumeAutoPlay`, ЙЦУКЕН `/` alias, `<18` `viewCareerMoney` guard, `Pro Markets` focus, non-destructive `Toast` (`StatusMsg` at `120x36`), Accessibility ([`TUI_UI_KIT_UNIFICATION_SPEC.md`](TUI_UI_KIT_UNIFICATION_SPEC.md)) |
| **QoL + Vital Inspector + `v1.0.0` Dead Hooks** | `v1.0.4` | Portfolio liquidate-all & configurable Auto-Invest ([`V101`](V101_QOL_PORTFOLIO_MEMORIAL_LIFESTYLE_SPEC.md)), Vital Causality `[W]` ([`V102`](V102_VITAL_STATUS_DIAGNOSTICS_SPEC.md)), plus Sections 2–4 below |
| **Vertical Expansions (Excluded here)** | `v1.1.0`–`v2.1.0` | Med/Law reform (`v1.1.0`), Predispositions/Uni events (`v1.2.0`), Parenting/Elder/Literary Saga (`V130`), Business Endgame/FO/Geopolitics (`V140`), Secrets/Espionage (`V150`), Scenarios/Planners/Ironman (`V160`), Wire/ModSDK/Era (`V200`), Desktop Companion (`v2.1.0`) |

---

## 2. Unreachable & Hardcoded Command Payloads in TUI (`v1.0.4`)

1. **Pet Training & Adoption Origin (`train_therapy_pet` Bucket List Blocked):**
   - `TrainPetPayload.Mode` (`commands_v0211.go:46-49`) supports `obedience`, `therapy_cert`, and `enter_show`, and `AdoptPetPayload.Origin` (`commands_health.go:58-61`) supports `shelter` and `breeder`, yet `queries_actions.go:882-946` hardcodes defaults — making the `train_therapy_pet` Bucket List goal impossible to complete via UI.
   - **Fix:** Expose Pet Training mode selector (`obedience`, `therapy_cert`, `enter_show`) and Adoption origin selector (`shelter`, `breeder`) in the `Pets` Actions Hub entries / picker modal.
2. **`WeddingModal` Bypass (`model.go:3653-3684`):**
   - Pressing `[M: Marry]` on `[3] People` executes direct marriage logic instead of invoking `OpenWeddingModal` (`travel_wedding_modal.go:50`), making prenup / ceremony tier / surname / guest choices unreachable from the People tab.
   - **Fix:** Route `[M: Marry]` on `[3] People` directly to `OpenWeddingModal`.
3. **Unwired Partner Relocation Plan (`PartnerPlan`):**
   - `commands_modern.go:2610,2754,2862` accepts `PartnerPlan` (`move_together`, `long_distance`, `split_up`), with `0` references in `internal/tui/`.
   - `model.go:2016-2075` only toggles cross-border `AccompanyFamily`, leaving domestic relocations with `PartnerPlan: ""` (silently applying the `ldr` relationship tag) and skipping `ComputePartnerRelocateOdds` on cross-border moves.
   - **Fix:** Wire a `PartnerPlan` selector into relocation `ActionPreview` / confirm flow for both domestic and cross-border moves and display `ComputePartnerRelocateOdds`.
4. **Hardcoded Business & Executive Pickers (`model.go:3270-3340`):**
   - `[K]` CoFounder always picks `cands[0]` at fixed `2500` bps (`25%`); `[B]` M&A always picks `targets[0]` at `50%` LBO; `[U]`/`[O]` hardcode `10%` secondary share trades; `[T]` Debt issues unscaled `500_000` ($5K) regardless of local PPP/currency; `[G]` toggles only GM while operational levers sit buried in Actions Hub.
   - **Fix:** Add interactive candidate/target pickers and equity/debt sizing controls inside `views_v01b.go` / Business action modals, and scale default debt sizing via `ScaleUSDReal2026ToLocal`.
5. **Other Hardcoded Command Options & Missing Entry Points:**
   - `CmdOffshoreTransfer` (`queries_actions.go:2695`): hardcoded `CHE` jurisdiction and minimum amount -> expose destination & transfer amount picker (complemented by `V140` remittance corridors).
   - `CmdStartSabbatical` (`queries_actions.go:856`): hardcoded `3m`, `Abroad: false` vs supported `3|6|12` months and `Abroad: bool` (`commands_health.go:49-52`) -> add duration/abroad selector.
   - `CmdRehabProgram` (`queries_actions.go:1002`): hardcoded outpatient-only vs inpatient option -> expose inpatient vs outpatient choice.
   - `CmdPrepayLoan` (`credit_modal.go:118`): hardcoded `10%` only -> allow partial presets (`10%`, `25%`, `50%`, `100%` payoff).
   - `CmdWithdrawRetirement` (`retirement_modal.go:98`): hardcoded `25%` only -> expose `10%`, `25%`, `50%`, `100%` presets.
   - Charity / Foundation / Child Trust / Angel / LP sizing (`estate_modal.go:263-288`, `model.go:2977`): add tier/amount picker beyond single fixed preset.
   - `CmdSetParentCare` (`commands_v0211.go:89-103`): add sibling existence precondition check before allowing `sibling_split` option selection.
   - Dossier Export (`diff.go:122-146`): bind `[S]` export hotkey directly (`ExportLifeReviewMarkdown` / `ExportDossierMarkdown` already exist in `lifereview.go:187,542`).
   - Direct UI/Tab Entry Points: Add explicit entry point for `CmdLobbyPolicy` from `[3] World` / `CivicModal`, plus dedicated discoverable buttons/entries for Hobbies, Research/IP, and Foreign Subsidiaries.
6. **Misleading `"Wealth Curve"` (`endscreen.go:299`, `journal_graph.go:75-81`):**
   - `JournalPoint` (`components.go:413-420`) records single-currency `CashUSD` only. Buying equities, funds, or real estate causes the `"Wealth Curve"` graph to plunge toward `$0`.
   - **Fix:** Add `NetWorthUSD int64` (`json:"net_worth_usd,omitempty"`) to `JournalPoint` with clean fallback (`if NetWorthUSD == 0 && CashUSD > 0` for legacy pre-`v1.0.4` timelines), and display Net Worth vs Liquid Cash clearly in `EndScreen` and `JournalGraph`.

---

## 3. Dead Sector, Track, Faculty, Item & Predicate Logic Bugs (`v1.0.4`)

1. **Dead Occupational Injury Hazard (`internal/systems/health/system.go:489`):**
   - Checks `SectorID == "manufacturing" || "trades" || "logistics"` — `0` such sectors exist in `sectors.yaml`, making physical workplace injury risk completely dead.
   - **Fix:** Match against `car.TrackID == "trades" || car.TrackID == "public_safety" || car.TrackID == "transport"`.
2. **`sectorID == "science"` Felony Bypass & Redundant Checks:**
   - `internal/domain/modern/crime.go:500` checks `sectorID == "science"`, whereas the `science` track belongs to `sector_id: "tech"`, allowing Rung 3+ scientists to bypass felony blocks.
   - **Fix:** Check `car.TrackID == "science"` (or explicit track set) in `crime.go:500` and clean up redundant/dead `sectorID == "science"` checks in `mobility_v142.go:195`, `mobility_v140.go:579`, `languages_v140.go:525`, and `internal/systems/career/system.go:385`.
3. **Stale Track/Sector IDs in Career, Side Hustles, Networking & Crime (`internal/systems/career/system.go:1149,1172`):**
   - `AcademicTutoring` checks `"medicine"`, `"math_stats"`, `"engineering_manufacturing"` — must include `"medicine_clinical"` and active STEM/clinical track IDs.
   - `SkilledHandyman` checks non-existent `TrackID == "engineering"` — update to `"trades"` / `"engineering_tech"`.
   - Update stale `"consulting"` check (`networking_v130.go:377`) and legacy `"retail"` references (`syndicate.go:93..332`) to match canonical `tracks.yaml`/`sectors.yaml` IDs.
4. **Broken `trades` Promotion Forks (`packs/modern-2026/careers.yaml:2317-2420`):**
   - `cnc_machinist` (an `ic` role) is miswired onto `next_mgmt_career_id`, while `industrial_plant_superintendent` (a `management` role) is miswired onto `next_ic_career_id`.
   - **Fix:** Swap the `next_ic_career_id` / `next_mgmt_career_id` graph links and add a CI graph-validation test asserting track/role-kind consistency on all `careers.yaml` edges.
5. **Ignored `SpecializationDef.{BonusTag, OddsBonus}` & Orphaned Specializations (`packs/modern-2026/faculties.yaml`):**
   - `SpecializationDef.{BonusTag, OddsBonus}` (`defs.go:89-90`) is populated on all `57` specializations yet ignored by `EvaluateCareerMajorMatch` (`education_v08.go:464-509`), which hardcodes `+0.05`.
   - `5` non-med/law specializations (`macroeconomics`, `chem_materials`, `stem_teaching`, `higher_ed_admin`, `philosophy_ethics`) have `0` matching `preferred_specs` in `careers.yaml`.
   - **Fix:** Wire `SpecializationDef.OddsBonus` & `BonusTag` into `EvaluateCareerMajorMatch` and attach the `5` orphaned specializations to matching tracks in `careers.yaml`.
6. **Item Slot Collisions, Dead Item Booleans & Unused Credential Tags (`internal/domain/modern/pricing.go:450-459`):**
   - **4 silent item slot collisions:** `athletic_training_kit` shadows `martial_arts_gi` (`fitness_gear`); `dslr_camera_kit` shadows `studio_instrument_kit` (`arts_gear`); `solar_backup` shadows `garden_greenhouse_kit` (`utility`); yachts shadow `sailboat_dinghy` (`marine_vessel`).
   - Over-broad `hobby_domains` matching allows `robotics_maker_kit` to boost `chess`/`esports`.
   - `3` dead aggregate booleans (`HasEVDrivetrain`, `HasArtsGear`, `HasMakerGear` at `pricing.go:50,57-58`) have zero gameplay consumers; `home_medical_monitor` is passive-only; `cfa_charter` and `pmp_cert` have `0` `required_cred_tag` gates.
   - **Fix:** Differentiate slots or compose per-item modifiers cleanly without shadowing, tighten `hobby_domains` matching, wire the `3` dead aggregate flags + `home_medical_monitor` diagnostic bonus (linking cleanly with `V102`), and bind `cfa_charter` / `pmp_cert` gates on senior finance/PM roles.
7. **Hobby Gaps (`hobbies.go:306-324` & `commands_hobbies.go`):**
   - `martial_arts` and `sailing` are missing from `HobbyRecordScholarshipFrac`.
   - `photography` lacks career synergy; `gardening` has `0` passive wellness/produce tick, while `CmdEnterCompetition` permits non-competitive hobbies (`volunteering`, `gardening`, `hiking_outdoors`) to enter cash competitions.
   - **Fix:** Add `martial_arts`/`sailing` scholarship fractions, wire `photography` career synergy and `gardening` passive stress/nutrition benefit, and restrict cash competitions to competitive hobbies.
8. **Global MNC Footprint & Dead Storylet Predicates (`mncs.yaml`, `storylets.yaml`):**
   - `mncs.yaml` `footprint_cities` only lists the legacy `8` Core-6 cities despite `v0.14`–`v0.17` global expansion -> expand `footprint_cities` across regional hubs (aligning with `V140` regional hubs).
   - `storylets.yaml` contains unused `TargetRole` (`defs.go:225`) and `6` wired predicates that have zero active storylet consumers -> add data-pack validator checks and author/prune dead predicates cleanly.

---

## 4. Chronicle/List Filtering & Custom Birth Identity Overrides (`v1.0.4`)

1. **Chronicle Pagination & Filtering (`[1] Life`):**
   - Chronicle view currently truncates past `40` lines with no scrollback or category filtering.
   - **Fix:** Add full scrollable Chronicle history pagination + filter toggles (`All`, `Career`, `Finance`, `Family`, `Health`, `World`).
2. **Contacts, Markets, JobSearch & GlobalSearch Sort/Filter:**
   - Add sort/filter controls (`Relationship`, `Role`, `Alive/Deceased`; `Sector`, `Yield`, `P/E`; `Salary`, `Eligibility`; entity category) using shared UI-Kit `SelectableList` helpers.
3. **Custom Birth Identity Overrides (`LaunchOptions`):**
   - Expose existing engine overrides (`EthnicityOverride`, `ReligionOverride`, `ReligiosityOverride`, `RomanticOrientation`, `StartingCashUSD`) in the Custom Birth / Sandbox launch wizard. *(Full adult Quick-Starts, curated Scenarios, and Ironman remain in `v1.6.0` per [`V160_SCENARIOS_PLANNERS_DISTRIBUTION_SPEC.md`](V160_SCENARIOS_PLANNERS_DISTRIBUTION_SPEC.md).)*

---

## 5. Verification Plan (`v1.0.4`)

- **Pack Integrity Tests:** Assert zero missing `SectorID`/`TrackID` references in Go systems and packs, zero `trades` IC/MGMT fork inversions in `careers.yaml`, zero orphaned specializations, and zero silent item-slot collisions in `pricing.go`.
- **Golden Compatibility:** Because `NetWorthUSD` uses `omitempty` and legacy fallbacks, existing `v1.0.0` golden fixtures continue loading cleanly (validated via [`GOLDEN_SAVE_MIGRATION_SPEC.md`](GOLDEN_SAVE_MIGRATION_SPEC.md) contract).
- **TUI Flow Tests:** Verify `train_therapy_pet` completion end-to-end via UI commands, `WeddingModal` trigger from `[3] People` `[M]`, `PartnerPlan` selector in relocation preview, scaled business debt sizing, `[S]` dossier export in `diff.go`, and Chronicle/Custom Birth controls.
