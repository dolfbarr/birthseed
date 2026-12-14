# Pre-`v1.0.0` Stabilization & Expansion Specification (`v0.19.3` – `v0.21.4`)

- **Status:** Approved Design Specification (`/grill-me` aligned `2026-12-07`, pending implementation)
- **Baseline:** `v0.19.2` (`main` `164d19a`, `SimVersion = "0.19.2"`, `SnapshotFormatVersion = 1`)
- **Primary Sources:** 8-stream read-only audit of `HEAD main` (`164d19a`) across core simulation, specs vs runtime, TUI/UX, content/chronicle/`rumorph`, balance/telemetry, careers/business, items/property/assets, and storylets/hobbies/pets/travel.
- **Supersedes / Modifies:** Resolves stale open items in `docs/architecture/ROADMAP.md` §3 (`A6`) and §5 (`#1`, `#2`, `#4`), promoting Life Milestones (`v0.21.1`), Philanthropy & Trusts (`v0.20.5`), and Schema v3 Natural Disasters (`v0.21.0`) into the pre-`v1.0.0` release train while preserving `Secrets, Fog-of-War & Espionage` (`internal/systems/secrets`) in Post-`v1.0.0`.

---

## 1. Context & Audit Baseline

An exhaustive audit of `v0.19.2` established four empirical categories of gaps blocking `v1.0.0`:

1. **Simulation State-Machine & Limited-Liability Defects (`P0`/`P1`)**:
   - Civic impeachment leaves actors permanently stuck in `LegalStatusIndicted` (`commands_civic.go:1298-1307`, `legal/system.go:79-120`).
   - Prison escape recapture -> `accept_plea` wipes multi-year custodial terms for `$0 / 0` months (`commands_crime.go:1443-1452, 1186-1193`).
   - `CmdPassToHeir` transfers live `KindLoan` entities to heirs, destroys `OffshoreBalanceUSD`, creates duplicate equity `RelOwns` edges, traps `CampaignWarChestLocal`, and orphans living-succession contract billing (`commands_social.go:1628-1820`).
   - `TransitionLegalComplete` clears `TransitionMedical` fertility lock (`commands_identity_v131.go:482-508`, `relationships_v122.go:264`).
   - `RelCivilPartner` is omitted from bigamy, single-edge, and poly-cap checks (`relationships_v122.go:145-223`).
   - `SocialAcceptanceBandForISO` still executes a hardcoded 39-ISO pre-`v0.13.1` stub contradicting `IdentityFamilyLawFor` in 11 countries (`relationships_v122.go:226-241`).
   - `EvaluateLicenseReciprocity` leaves `ReciprocityBlocMercosur` unhandled, while `global_186_i18n_v0192_test.go:227-232` passes bogus `"med_license"`/`"law_license"` IDs into the `cls == ""` fallback (`reciprocity_v192.go:102-123, 152-237`).
   - WITSEC stipends and breach checks are skipped during `LegalStatusParole` (`legal/system.go:100-112`), WITSEC relocation leaks old leases/jobs/`PatronymicRU` (`commands_syndicate.go:1341-1395`), syndicate interrupt displays underquote charges 2.5x–3x (`syndicate.go:430-449` vs `commands_crime.go:1106-1125`), RICO acquittal displays disagree with execution (`legal/system.go:947` vs `commands_crime.go:1675`), RICO double-bills `forfUSD`, and incarceration/retirement guards are missing across business, social, side-hustle, union, and job-search paths.
2. **FX, Inflation, Redenomination & Economic Imbalances (`P0`/`P1`)**:
   - 7 nations (`IDN`, `VNM`, `UZB`, `LBN`, `IRN`, `SYR`, `LAO`) start with `BaseFX > 10,000` and redenominate `1000:1` at Tick 0 (`scale ≈ 0.001003`), where 11 runtime `scale < 0.001` guards snap `scale` to `1.0` (`1,000x` price/wage spike).
   - Four additional FX/CPI bugs distort pricing: double-dividing `FXRate / redenom`, multiplying USD by `fx * CPIIndex`, applying `ScaledNominalAmount` to USD figures before `* fx`, and unscaled `city.MedianFormalWage` in crime/syndicates (`1,000x` post-redenomination payouts plus `<$1,000 -> $2,500` floor).
   - Macro `uipCarry` suppresses FX depreciation below PPP inflation (`macro/system.go:194-214`), inflating Lagos real-USD wages `~9x` over a lifespan (`disadvantaged_birth` peak NW `$276.5K` > `balanced` `$158.5K`); rent/property indices double-count `CPIIndex` (`housing_credit.go:187-276`); pension monthly yield cap `0.0075/mo` erodes high-CPI provident funds; business `Headcount = 250` scales for `$0` working capital with tax-free retained `reinvAmt` yielding `+$3.11M/mo` from a `$13.6K` seed (`BALANCE_CURVES_AND_CEILINGS.md:195-219`).
3. **TUI, Localization, Chronicle & Telemetry Regressions (`P0`/`P1`)**:
   - 19 verified TUI bugs (broken Actions Hub wheel scroll, broken `MemoirReader` wheel + `"pgdn"`, wheel leak through blocking modals, missing `Ctrl+C` in Settings/Autopilot, broken `MortgageModal` bar hitboxes, `80x24` clipping in `CivicModal`/`CrimeModal` and 5 top bars, missing ЙЦУКЕН `'х'`/`'ъ'`, no-op `[C]` Cadence, 18 modals breaking auto-play resume, 15 leaked flags in `RestartNewLife`, unreachable commands/hobbies/trades/levers, unscaled bond principal / hardcoded `"$0"` / metric `m²`, zero `v0.19` or `80x24` `tuishot` captures).
   - Autopilot exhibits `92.5%–97.5%` burnout (`BandwidthDelta: 0` on FocusModes + `needJobApply` ignoring `EnrolledDegree`), `0%–2.5%` businesses (`AxAmb`/`AxRisk` filter + `Hysteresis 1.6-2.5`), `0%` bankruptcies across all 440 MC/Autopilot runs, excluded `AutopilotPresetUnderworld`, and 4 broken bots in `tools/balance/mc_archetypes.go` (`MajorID: "tech"`).
   - `rumorph` breaks 11 two-adjective career titles (`tables_roles.go:159-163`), feminine roles (`GenderMasc`), `"Управляющего магазинома"`, `"врачем"`, Turkish surnames (`"Шахин"`), `50+` female / `11` male names, and patronymics; `"Q%d"` and ~40 hardcoded `"$0"` leak into Russian text; `PronounPolicy` is unreachable in UI.
   - Life Book styles only `24/439` (`~5.5%`) chronicle keys, omits `divorced_settlement`/`child_born_v122`/`v0.17` sentences/`witness_protection_active`/`state_pension_started`, ingests foreign elections into personal chapters, drops `biotech_therapy`/`equity_trade`/`world_*` as noise, and substitutes end-of-life city/role into early chapters.
   - `525/1,116` cities (`47%`) retain synthetic directional placeholder names (`internal/storage/fullearth.go:376-410`).
4. **Content, Late-Game Sinks & Pre-`v1.0.0` Pillar Gaps**:
   - Thin career sub-ladders and orphaned specs (`maritime`, `cyber`, `ai`, `product`, `accounting`, `hospitality`, `trades`, `media`, `public_safety`/`military`, `agritech`), broken `nurse -> pharmacist -> dentist` promotion chain, inactive `SpecializationID` and `IsEquityEligibleRole` sector/track bug.
   - No private practice for 8 existing licenses, uniform `revMult * payroll` business model, flat `4x EBITDA` exits, 4 static hustles, no co-founders/VC rounds/M&A/IPO.
   - Total store cap `~$183K–$208K`, no appreciating collectibles/ultra-luxury marine & aviation sinks (despite `atpl_pilot_license`), no index ETFs/gold/crypto/CDs, UI lock blocking cross-city/foreign real estate (`GoldenVisaAllowRealEstate` unread), no vacation homes/multi-family/land/joint mortgages/flipping, no philanthropy/trusts/Angel-VC LP/SBLOC.
   - `0` active consumers of all 6 Schema v3 city disaster columns (`1,116` cities), `0` QBN storylets for macro/housing/academic/regional flavor, only `1` QBN retiree beat, thin pets/hobbies/vacation systems, and no Bucket List, Autonomous NPCs/3-gen dynasties, civil lawsuits, or granular mental health.

---

## 2. Locked `/grill-me` Architectural Decisions (6/6)

1. **Two-Phase Release Strategy (`v0.19.3`–`v0.21.4` -> `v1.0.0`)**:
   - **Phase 1 — Stabilization (`v0.19.3`–`v0.19.5`)**: Fix all `P0`/`P1` core sim, FX/CPI/economic, TUI/Autopilot, CI, city-data, `rumorph`, and Book Chronicle defects before adding new content.
   - **Phase 2 — Careers, Entrepreneurship, Property & Wealth (`v0.20.0`–`v0.20.5`)**: Complete profession trees, private practices, differentiated businesses, M&A/IPO, ultra-luxury collectibles/assets, ETFs/commodities/crypto/CDs, global real estate, philanthropy/trusts, Angel/VC LP, and SBLOC.
   - **Phase 3 — Living World, Disasters, Culture & Dynasties (`v0.21.0`–`v0.21.4`)**: Ship extensible QBN predicates, Schema v3 natural disasters, 60–75 domain/regional storylets, life milestones, expanded hobbies/pets/tourism, autonomous NPCs + 3-generation dynasties, Bucket List, civil lawsuits, granular mental health, and Balance Lock #6.
2. **Economic & Fiscal Sanitation (`v0.19.3`)**:
   - Centralize dual nominal/FX helpers (`ScaleLocalReal2026` and `ScaleUSDReal2026ToLocal`), fix housing double-CPI, fix `macro` `uipCarry` real-USD drift, index pension return caps to local CPI/policy rate, eliminate `1,000x` crime scaling and developing-country `$2,500` cliff, close `Headcount=250` zero-working-capital & unspent `reinvAmt` exploits, wire `PropCGTExemptMonths`/`EqCGTExemptMonths` holding exemptions, add 0% penalty housing/medical early withdrawal on `WrapperMandatoryProvident`, and align `NGA` estate tax to `0%` while holding other Core-6 PIT rates stable. Recalibrate MC envelopes accordingly.
3. **Full TUI, Cadence & Autopilot Remediation (`v0.19.4`)**:
   - Resolve all 19 audited TUI defects and ЙЦУКЕН `'х'`/`'ъ'` bindings; make `[C]` (`1m`/`3m`/`12m`) execute real multi-month progression via `Engine.AdvanceTurn` with milestone auto-pause; surface all unreachable commands/hobbies/trades/business levers/target pickers; add inline explanations (ICL terms, licensing reciprocity blocs, expat/worldwide tax regimes, current vs cap DTI and BW); capture `80x24` and `v0.19.x` `tuishot` gates; fix Autopilot focus/job burnout and business launch gating + `tools/balance/mc_archetypes.go`.
4. **Full 525-City Data, `rumorph` & Book Parity (`v0.19.5`)**:
   - Replace all 525 synthetic directional city names across 105 extended countries with real EN/RU city names and coordinates in `internal/storage/fullearth.go` (regenerating pack sync & `worlddata` hashes); fix all `rumorph`/`statsdb`/`ru.yaml` defects (`"(Q%d)"`, hardcoded `"$0"`, expose `PronounPolicy` toggle); fix Book Chronicle bugs and expand `chronicle_{en,ru}.yaml` coverage to `~70+` major `v0.15`–`v0.19` milestones.
5. **Maximum Domain Expansion & Deferred Boundary (`v0.20.0`–`v0.21.4`)**:
   - Include full careers + business + M&A/IPO suite (`v0.20.0`–`v0.20.2`), full store/ultra-luxury/ETFs/CDs/global RE/co-ownership/flipping/philanthropy/trusts/Angel-VC/SBLOC suite (`v0.20.3`–`v0.20.5`), full QBN/disasters/60–75 storylets/milestones/hobbies/pets/tourism suite (`v0.21.0`–`v0.21.1`), and 4 major life-sim pillars (`v0.21.2`–`v0.21.3`: Autonomous NPCs & 3-Gen Dynasties, Bucket List, Non-Criminal Civil Lawsuits, Granular Mental Health). Explicitly defer `internal/systems/secrets` (fog-of-war/espionage) to **Post-`v1.0.0`**.
6. **Compatibility, Runtime Dataset & Strict CI Contract**:
   - **Save Compatibility**: Bump `kernel.SnapshotFormatVersion` cleanly (`1 -> 2` in `v0.19.3` on FX/economy/struct stabilization; `2 -> 3` in `v0.19.5` when 525 synthetic city `DefID`s are replaced) so incompatible pre-stabilization and legacy-city snapshots return `kernel.ErrUnsupportedSnapshotVersion` instead of maintaining brittle legacy city remapping tables. All new component struct fields carry `json:"...,omitempty"`.
   - **Runtime WorldData**: Keep `storage.DefaultFullEarthDataset()` as the autonomous single-binary runtime source of truth; retain `worlddata.sqlite` as the strictly verified ETL artifact built and checked via `tools/ingest --verify --strict-sync` and `packs.CheckWithWorldData`.
   - **CI Contract**: Add `TestRedenominationInvariance` (1000:1 parity), add regional stratification to `tools/balance`, include `AutopilotPresetUnderworld` in `AllAutopilotPresetsMC`, expand `cmd/playthrough` from `6` to `12` scripted scenarios (pensions, bankruptcy, crime/RICO/WITSEC, civic office, natural disasters, `BaseFX > 10,000`, business/IPO, 3-gen dynasty), and run `calibrate-ci`, `playthrough`, `-mc -strict`, and `-autopilot-mc -strict` in `.github/workflows/ci.yml`.

---

## 3. Atomic Release Blueprints (`v0.19.3` – `v0.21.4`)

### Phase 1: Stabilization (`v0.19.3` – `v0.19.5`)

#### `v0.19.3` — Core Sim `P0`/`P1`, FX/Redenomination & Economy Sanitation (`M/L`)
- **Snapshot Gate**: Bump `kernel.SnapshotFormatVersion` from `1` to `2` (`internal/kernel/snapshot.go:11`).
- **State Machine & Legal Fixes**:
  - Handle `LegalStatusIndicted` in `systems/legal/system.go:79-120` (route through `tickPretrialArrested` / transition cleanly on booking in `commands_crime.go:1262`).
  - Populate non-zero `PleaMonths`, `PleaFineUSD`, `TrialFineUSD`, and `EvidenceStrength` via `BuildLegalCase` on prison escape (`commands_crime.go:1443-1452`).
  - Separate `tickWitnessProtectionAndRICO` from the `LegalStatusParole` early `continue` (`systems/legal/system.go:100-112`); share relocation cleanup across `executeWitnessProtectionTransfer` (`commands_syndicate.go:1341-1395`) to close leases, demote primary residence, sever onsite jobs, clear `RacketCityID` and `PatronymicRU`, and append `IdentityHistory`.
  - Unify displayed vs charged syndicate interrupt fees (`syndicate.go:430-449` vs `commands_crime.go:1106-1125`), unify RICO acquittal odds (`CivicEffectiveRuleOfLaw` on both preview and resolution), and stop double-charging `forfUSD` against personal cash (`commands_crime.go:1684-1695`).
  - Add `LegalStatusIncarcerated` and `pc.Retired` preflight gates across `commands_business.go`, `commands_social.go`, `commands_politics.go`, `commands_techwaves.go`, `lifereview.go`, `commands_expanded_v122.go`, `commands_reproduction_v132.go`, `career/system.go:284-333`, and `career/job_search.go:394`; clean up `JobSearchActive`, `ActiveInterview`, `ActiveSideHustle`, and `UnionActive` on `CmdRetire`.
  - Harden `CmdPassToHeir` (`commands_social.go:1628-1820`): close `KindLoan` on `!FromAlive`, reconcile living-succession contracts, merge duplicate `KindMarket` edges, transfer `OffshoreBalanceUSD`, and refund `CampaignWarChestLocal`.
  - Fix `TransitionMedical` permanent fertility lock across `TransitionLegalComplete` (`commands_identity_v131.go:482-508`, `relationships_v122.go:264`, `reproduction_v132.go:137`), include `kernel.RelCivilPartner` in all bigamy/pair/poly invariants (`relationships_v122.go:145-223`), replace the 39-ISO `SocialAcceptanceBandForISO` stub with `IdentityFamilyLawFor`, handle `ReciprocityBlocMercosur`, and fix `"medical_board_license"`/`"bar_exam_license"` in `global_186_i18n_v0192_test.go:227-232`.
  - Fix `CmdTogglePropertyRental` lease/deposit settlement (`commands_business.go:888`, `housing/system.go:90`), reorder `PayWithAutoFX` before mutation in `CmdOpenForeignSubsidiary` (`commands_migration.go:2548-2576`), gate `CmdBiotechTherapy` on active `biotech_longevity` wave unlock (`commands_techwaves.go:83`), fix `VisaICT` grace on layoff & `RenewableLeft` checks (`migration/system.go:70, 478`), decrement `TickSignedFlowUSD` on `CmdSellAsset` (`commands_modern.go:972`), check `Alive` on accounting outflows (`accounting/system.go:150`), track property tax/insurance arrears cleanly, and block fugitive officeholders (`politics/civic.go:38`).
- **Centralized FX / CPI / Redenomination & Economy Sanitation**:
  - Replace ad-hoc scaling across ~30 files with two canonical primitives in `internal/domain/modern/scale.go`: `ScaleLocalReal2026(baseLocal2026, cpi, redenom)` (with `1e-12` clamp removing all 11 `< 0.001 => 1.0` cliff bugs) and `ScaleUSDReal2026ToLocal(baseUSD2026, usCPI, localFX)`.
  - Fix macro `uipCarry` real-USD appreciation drift (`macro/system.go:194-214`), remove `RentIndex`/`PropertyIndex` double-CPI drift (`housing_credit.go:187-276`), index retirement wrapper return caps (`pension.go:407-421`) and `AnnualWrapperCapLocal` (`:382`) accurately, remove `1000x` & `<$1,000 -> $2,500` developing-country crime cliffs (`commands_crime.go:268`), enforce progressive hiring ramp / working-capital escrow and real cash deduction on `reinvAmt` in `business/system.go:296-398` (adding personal dividend withholding alignment), populate & enforce `PropCGTExemptMonths`/`EqCGTExemptMonths`, add `Reason` housing/medical 0% penalty withdrawal to `WithdrawRetirementPayload` (`commands_retirement.go:28`), set `NGA` estate tax to `0%` (`fullearth_v3.go:12-58`), and wire `TestRedenominationInvariance` + recalibrated MC bounds.

#### `v0.19.4` — TUI/UX 19-Bug Pass, Real Cadence, Autopilot & Hard CI (`M`)
- **All 19 Audited TUI Bugs & Input Parity**:
  - Wire `m.PaneScroll["actions_hub_list"]` (`actions_hub.go`, `mouse.go:61`), fix `"pgdown"` & `memoir_body` scroll sync (`memoir.go:133, 252`), guard wheel events behind all open modals (`mouse.go:61-278`), propagate `"ctrl+c"` into `Settings` & `AutopilotModal`, split `MortgageModal` config bar into 4 independent hitboxes, add scrollable viewports/windowing to `CivicModal` Tab 1 and `CrimeModal` Syndicate, add `BondCursor` keyboard nav & FX-scaled principal, enable `[H: Child]` top-bar for all 18+, fix `CreditModal` Fixed/ARM & 180/240/360m terms, fix top-bar clipping at `80x24` & `120x36` across 5 tabs, add keyboard scroll to `TimelineDiff`, click hitboxes to `GlobalSearch` & `EducationModal` Step 4 `[M]`/`[F]`, compact save notice in `AutopilotModal`, full flag cleanup in `RestartNewLife`, and preserve `ResumeAfterModal` across all ~18 modals.
  - Fix ЙЦУКЕН parity (`'х': '['`, `'ъ': ']'`, resolve `','/'?'`/`'/'` clash), resolve `[L]`/`[V]` tab hijacking, fix Store focus/wheel vs Enter mismatch, add target selection in `CrimeModal` (launder source, expunge conviction, crew hire/dismiss, bribed official role), and unify all raw `"$0"` / `"m²"` / `"DirtyProceedsUSD"` display bypasses.
  - Wire `[C]` Cadence (`1m`/`3m`/`12m`) & `DefaultCadence` to real `Engine.AdvanceTurn` stepping with milestone/interrupt auto-pause.
  - Expose `CmdChangeName`, `CmdOpenForeignSubsidiary`, all 10 hobbies, all 3 trades, `RelModePolyPrimary`, full business levers, 1Y/10Y bonds in Actions Hub, `IdentityModal` tab entry, and `LifeDossier` Crime/Civic/Pension sections; fix stale shortcut labels (`help.go`, `drawer.go`, `queries_actions.go`); audit all 28 modals in `l10n_audit_test.go` at `80x24` & `120x36`; add `v0.19.x` and `80x24` captures to `tools/tuishot`.
  - Add inline contextual explanations for ICL repayment rules, licensing reciprocity blocs, expat/DTT tax rules, DTI ratio, social bandwidth formulas, and crime/RICO thresholds.
- **Autopilot, Balance Bots & CI Gate**:
  - Pass real `BandwidthDelta` on all FocusModes (`autopilot_surfaces.go:1200-1246`), guard `needJobApply` on `pc.EnrolledDegree == ""`, fix `extraBW` & `bwSafePreset`, tune business launch gating (`AxAmb`/`AxRisk`, annual check, hysteresis) so Autopilot launches sustainable firms without `92%–97%` burnout, include `AutopilotPresetUnderworld` in `AllAutopilotPresetsMC` (`tools/balance/mc_autopilot.go:15`), add regional income-tier stratification in `tools/balance`, and fix `tools/balance/mc_archetypes.go` (`"cs_ict"`, scaled `SeedCapital`, `"choose_ic"`/`"choose_mgmt"`, `"smartphone_mid"`, job upgrade loop).
  - Update `.github/workflows/ci.yml` to enforce `make calibrate-ci` (`N = 10,000`), `-mc -strict`, `-autopilot-mc -strict`, and `make playthrough` (fixing `t3/test` runtime budgets via `-workers`).

#### `v0.19.5` — 525 Real Cities, `rumorph` & Book Chronicle Parity (`M`)
- **Snapshot Gate**: Bump `kernel.SnapshotFormatVersion` from `2` to `3` (`internal/kernel/snapshot.go:11`) because canonical city `DefID` slugs for 525 extended-cohort cities transition from synthetic placeholders (`world:city:*_north`) to authentic EN/RU cities.
- **525 Authentic Bilingual Cities (`internal/storage/fullearth.go`)**: Populate real EN/RU top-6 cities and accurate `(lat, lon)` coordinates across all 105 remaining sovereigns (expanding `extNamedCities` to 100% coverage of all 186 nations; eliminating `"Bulgaria North"`/`"Болгария Север"` and synthetic coordinates), add `packcheck_sync` + `TestNoSyntheticCityNames` guard, and re-verify USGS/NOAA/WRI hazard derivations via `tools/ingest --verify --strict-sync`.
- **`rumorph`, `statsdb` & `ru.yaml` Parity**: Fix 2-adjective freeze on 11 roles (`tables_roles.go:159-163`), female-role `GenderMasc` forcing, participle+instrumental pairs, slash/abbrev/hyphen/fleeting-vowel/`"врачем"` bugs, `Лиепая`/`Познань`/`Джинджа`/`Тахуа`/3-part city inflection, `TON` conflict (`names.go:1302`), culture-scoped Slavic surname inflection (avoiding Turkish `-а`/`-ым`), `knownFemNames`/`knownMascVowelNames` (60+ entries, removing `"мин"`/`"ади"`), deduplicate `"Grace"`/`"Chiara"`, unify `PatronymicFromFather` (`Юрьевич`/`Евгеньевич`/`Витальевич`), localize `(Q%d)` (`"кв."`) in HUD/Chronicle/Exports, remove ~40 hardcoded `"$0"` in `ru.yaml`/`en.yaml`, unify `EmergencyHousing`/`Bandwidth`/`Months` terminology, wire `PronounPolicy` toggle into Identity/Settings UI, and prune orphaned locale keys.
- **Book Chronicle Parity**: Filter non-personal foreign `election`/`capital_controls` out of personal memoirs (`ActorID = 0` or `IsWorldNewsChronicle`), classify personal `biotech_therapy`/`equity_trade`/`bond_*`/`world_*` appropriately, fix dead slugs (`divorced_settlement`, `child_born_v122`, `v0.17` sentences, emit `state_pension_started`, `witness_protection_active`), fix `baseParams` historical location/role snapshots, fix RU/EN first/second-person & capitalization helpers, expand `chronicle_{en,ru}.yaml` to `~70+` slugs covering `v0.15`–`v0.19` domains, and sync `README.md` + stale spec docs.

---

### Phase 2: Careers, Entrepreneurship, Property & Wealth (`v0.20.0` – `v0.20.5`)

#### `v0.20.0` — Careers Expansion, 5 New Tracks & Pro-Hobbies (`M`) *(Shipped)*
- Close 14+ orphaned faculty specializations with ~30 Pure-YAML roles (`transport` maritime/ATC/rail, `tech` cybersecurity/AI/product/UX, `finance` CPA accounting & management consulting, R1/R4–R5 fills across `real_estate`/`policy`/`defense`/`energy`/`consumer`).
- Fix `medicine` allied-health chain (`nurse -> NP -> director` separated from pharmacist & dentist, extending clinical psych; `careers.yaml:315,431`), fix `IsEquityEligibleRole` sector-vs-track bug (`career_experience.go:1157`), and implement real `SpecializationID` + `preferred_specs` matching in `EvaluateCareerMajorMatch` (`education_v08.go:464`).
- Add 5 new career tracks in `CanonicalCareerTracks` / `AdjacentTracks`: `hospitality` (+ new `hospitality_culinary` ISCED-F `101` faculty with 3 specs), `trades`, `media`, `public_safety`, `military` (linking `veteran_service`), and `agritech` (paired with `careers.yaml` + EN/RU locales).
- Expand Pro-Hobbies (`esports` [Tech/Sports peak-age track], `filmmaking_streaming` / creator track, `open_source_maintainer -> indie_tech_fellow` pro path for `coding`/`robotics`, plus `culinary` hobby synergy).

#### `v0.20.1` — Private Practice, Business Archetypes & Side Hustles (`M`) *(Shipped)*
- Wire **Private Practice (`Archetype: "private_practice"`)** unlocking boutique 1–2 person clinics/firms for 8 existing active licenses (`licensed_md`, `bar_admitted`, `licensed_architect`, `vet_licensed`, `allied_health_licensed`, `clinical_psych_licensed`, `cpa_certified`, `trade_master_cert`) with 0.5x seed, owner-skill margin scaling, CRE premises discount, and malpractice/audit ties.
- Replace uniform `revMult * payroll` scaling (`business/system.go:263, 293`) with 4 differentiated business archetypes (`saas_digital` [non-linear `TechWaves`/`Productivity` + 6x–8x EBITDA exit + auto-DNV], `agency_consultancy` [`Reputation`/`RelClient` margin], `hospitality_venue` [premises-bound cashflow], `trades_contractor` [infra-resilient]).
- Implement real **Franchising**: `franchise_unit` (`-40%` failure hazard, brand pricing lock, `7%` gross royalty) plus **Franchisor Expansion (`CmdLaunchFranchiseNetwork`)** once an eligible firm reaches `Headcount >= 30, Productivity >= 1.5`.
- Add 6 specialized side hustles (`academic_tutoring`, `rideshare_driver`, `skilled_handyman`, `creator_channel`, `licensed_advisory`, `indie_app_sideproject`) and **`CmdIncorporateSideHustle`** converting >=12m seasoned hustles into `KindBusiness` entities at `-50%` seed cost.

#### `v0.20.2` — Deep Entrepreneurship: Co-Founders, `CapTable`, M&A & IPO (`M/L`) *(Shipped)*
- Convert `cofounder_pitch` into persistent **Co-Founder Partnerships** (`RelColleague`/`RelFriend`/`RelMentor`/`RelSpouse` sharing seed, BW relief, vesting cliffs, and co-founder dispute interrupts).
- Replace scalar `InvestorID` (`components.go:350`) with `CapTable []EquityHolder` and **`CmdRaiseFundingRound`** (Seed -> Series A -> Series B with valuation step-ups, dilution, board pressure, and secondary liquidity).
- Add **M&A & Strategic Exits**: `CmdAcquireFirm` (leveraged acquisition of existing `KindFirm`s inheriting market share & headcount), strategic 5x–9x EBITDA acquisition interrupt offers at `MarketShare >= 25%`, and **`CmdTakeCompanyPublic` (IPO)** above `$50M` EV & `24m` positive EBITDA listing shares on `KindMarket` under quarterly earnings reporting.

#### `v0.20.3` — Consumer Store, Ultra-Luxury Collectibles, UHNW Subs & Markets/CDs (`M`) *(Shipped)*
- Add mobility gap-fillers (`e_bike`, `commuter_scooter_moto`, `sports_coupe`, `chauffeur_limo`, `hypercar`) and 6 home/medical items (`home_gym_studio`, `water_air_filtration`, `smart_home_security_suite`, `biometric_sleep_recovery`, `home_medical_monitor`, `ev_home_charger_battery`) in `packs/modern-2026/items.yaml`.
- Implement **Appreciating Collectibles** (`AppreciationPerMonth` in `pricing.go:335`) and **6th Store Aisle (`ultra_luxury`)**: tourbillon watches, wine cellars, blue-chip art, classic cars, marine/aviation sinks (`cabin_cruiser`, `motor_yacht`, `superyacht`, `light_aircraft`, `private_jet` linking `atpl_pilot_license` and travel/LDR stress elimination).
- Add 6 Affluent/UHNW subscriptions (`gym_recovery_club`, `personal_trainer_nutritionist`, `private_chef_housekeeper` [+6 BW], `concierge_medicine`, `private_security_detail` [-70% crime hazard], `private_wealth_manager`) plus `LifestyleUltra` / `LifestyleOpulent` tier (`housing_credit.go:159`).
- Fix Easy Investing (`items_view.go:736, 958, 1067` — diversified index ETFs & remove 36-market truncation), add **Global/Regional Index ETFs, Gold Bullion, Commodities Basket & Crypto Majors** (`KindMarket` `AssetClass` in `markets/system.go`), and add **3m/12m/36m Fixed-Term Deposits (CDs)** + UHNW offshore private-banking yield in `accounting/system.go`.

#### `v0.20.4` — Global Real Estate, Vacation Homes, Co-Ownership & Flipping (`M`) *(Shipped)*
- Unlock **Cross-City & Foreign Property Ownership** across `EstimatePropertyQuote` (`commands_modern.go:4250`) and `tui/mortgage_modal.go` with foreign-buyer stamp duties, non-resident LTV caps, and active **`GoldenVisaAllowRealEstate`** enforcement (`commands_migration.go`).
- Add `UseMode = "vacation"` on `PropertyComponent`, luxury estate/island tiers (`luxury_villa_estate`, `private_compound_island`), `residential_multifamily` (4-plex/12-unit/40-unit), and `land_agri_timber` classes (`housing_credit.go:33-156`).
- Add **Spousal Co-Ownership & Joint Mortgages** (`CoOwnerID`/`CoOwnerShareBps`, combined DTI underwriting, clean divorce/estate equity split) and **Active RE Flipping & Landlord Loop** (distressed fixer-uppers, 3–6m timed construction locks with permit/cost-overrun storylets, non-paying tenant eviction & rezoning beats).

#### `v0.20.5` — Philanthropy, Family Trusts, Angel/VC LP & SBLOC (`M`) *(Shipped)*
- Add **`CmdDonateCharity`** (tax-deductible charitable giving, `philanthropist` earned trait), **Endowed Private Foundations** (5%/yr grant legacy, reputation & elite circle prestige), **`CmdCreateChildTrust`** (`TrustKindChildTrust` with age/degree lock & 36m clawback), and the `charity_legacy` 4th will preset (`ROADMAP.md` §5 `#2`, `FAMILY_WEALTH_AND_SUPPORT_SPEC.md:378`).
- Add **Angel Investing (`CmdInvestAngel`) & VC/PE LP Funds (`CmdCommitLPFund`)** tied to `TechWaves` and `networking_v130` (`RelInvestor`), featuring 4–8y lockups, capital calls, and power-law exits.
- Add **Securities-Backed Credit Lines (`LoanKindSBLOC`)** up to 50% liquid portfolio LTV at `policy_rate + 1.5%` with automated forced liquidation above 70% drawdown LTV (`accounting/system.go`).

---

### Phase 3: Living World, Disasters, Culture & Dynasties (`v0.21.0` – `v0.21.4`)

#### `v0.21.0` — QBN Predicates, Schema v3 Disasters & 60+ Domain/Regional Storylets (`M`)
- Extend `StoryletDef` / `storyletEvalCtx` (`defs.go`, `events/system.go`) with `require_retired`, `require_regions`, `require_iso3s`, `require_month_in`, `require_macro_shocks`, `min_inflation`, `max_gdp_growth`, `require_living_parents`, `min_parent_age`, `require_has_children`, `require_owns_rental_property`, `require_sector_ids`, `min_publications`, `require_civic_office`, `min_syndicate_rank`, `require_active_hobby`, `min_hobby_skill`, and choice hooks (`rel_strength_delta`, `emit_relief_shock`, `property_condition_delta`, `business_prod_delta`). Clean dead constants (`StoryletMoonlightingConflict`), fix `personal_relationship_spark` orphan, fix `desire_fitness_kick` `"lame"` + `AcquiredMobilityImpaired`, remove `burnout_warning` alphabetical shadowing, and reclassify `tax_audit_notice` out of `isCrisisOrHealthStorylet`.
- Activate **Schema v3 Natural Disasters** (`events` disaster tick consuming all 6 hydrated `CityComponent` probabilities across 1,116 cities): scaling damage/injury by `(1 - BuildingCodeResilience)`, linking `renter_home_insurance` (75–80% coverage), `solar_backup`, `smart_hvac_kit`, tsunami evacuation follow-ups, and 12m climate TPS asylum eligibility (`CRIME_JUSTICE_HAZARDS_SPEC.md` §3–4).
- Author **60–75 bilingual QBN & regional storylets** across empty domains (Senior/Retiree 62+, Macro Crisis/Inflation, Landlord/Tenant, Business/Co-Founder, Academic/Research, Civic/Syndicate, plus 21–28 regional cultural/holiday storylets across all 7 world regions).

#### `v0.21.1` — Life Milestones, 6 New Hobbies, Richer Pets & Destination Travel (`M`)
- Ship **Life Milestones & Ceremonies**: exact-age birthday beats (18, 21, 30, 40, 50, 65, 80), `CmdMarry` wedding ceremony tiers & honeymoon (`ROADMAP.md` §5 `#1`), aging-parent caregiving ("Sandwich Generation" BW/facility/sibling-split choices), religious/secular funeral rites, and contested estate inheritance interrupts (`estate_sibling_dispute`).
- Add **6 New Hobbies & `civic_lifestyle` Domain**: `martial_arts`, `sailing`, `photography`, `culinary`, `gardening`, `volunteering`, matching gear items, `hobby_club` / `language_exchange` social funnels, and 10+ hobby milestone storylets.
- Upgrade **Pet Lifecycle**: add `bird`, `small_pet`, and `horse` alongside `dog`/`cat`, shelter vs breeder origin, training/obedience shows, therapy-pet buffs, and kid/partner household bonding.
- Upgrade **Travel & Gap Year**: transform `CmdTakeVacation` into destination tourism (`TargetISO3`, `TripStyle`, partner/family companions, passport-tier checks, `VisitedISO3s` chronicle log, travel vignette rolls), plus a post-secondary Age 17–22 Gap Year crossroads bridging `VisaWorkingHoliday` and nomad circuit events.

#### `v0.21.2` — Autonomous NPCs, 3-Generation Dynasties & Family Tree (`M`) *(Shipped `2026-12-14`)*
- Extended `internal/systems/social` with quarterly `tickAutonomousNPCLife` (`SplitRNG` `"npc_autonomy"`): NPC marriage/partnering (`WireInLawEdges`, SFC `HouseholdPoolID` seeding), reproduction (`WireExtendedKinEdges`, cap `2` children, global `44`-person cap), career promotions/Age-65 retirement, widowhood sync, and relocation, alongside zero-RNG reciprocal birth-family edges in `spawnBirthFamily`.
- Added `kernel.RelGrandchild`, `kernel.RelNieceNephew`, `kernel.RelCousin`, and `kernel.RelInLaw` (`kernel/graph.go`), unified incest/in-law guards (`HasForbiddenRomanticEdge`), `CmdDesignateHeirloom` sell-lock & modifier migration, `DynastyLineage` `AncestorRecord` succession across 3+ generations (including minor grandchild guardianship) in `CmdPassToHeir`, `QueryFamilyTree` (`-2..+2` tiers), and navigable TUI `FamilyTreeModal` + heirloom badges/Desk/Drawer provenance (`335` PNGs, `SimVersion = "0.21.2"`).

#### `v0.21.3` — Bucket List, Civil Lawsuits & Granular Mental Health (`M`, **Done**)
- Add **Lifetime Bucket-List & Aspirations Tracker** (3–5 player-selected milestones across Travel, Mastery, Family/Legacy, and Career/Civic driving relief shocks, Book milestones, and end-of-life Life Review evaluation).
- Add **Non-Criminal Civil Lawsuits (`internal/systems/legal`)**: wrongful termination, medical malpractice (for private practice / physicians), landlord/tenant contract breach, IP/patent infringement, and defamation/NDA disputes with settlement vs litigation mechanics.
- Replace monolithic `"mental_health"` chronic flag (`health.go:33-40`) with **Granular Mental Health States** (`chronic_burnout`, `depression`, `anxiety`, `ptsd_grief`), differentiating psychotherapy vs medication/clinic treatment, recovery trajectories, and social-isolation feedback loops.

#### `v0.21.4` — Pre-`v1.0.0` Balance Lock #6, 12 Playthroughs & Final Polish (`M`)
- Expand `cmd/playthrough` from 6 to **12 scripted E2E scenarios** covering Pensions/Retirement drawdown, Bankruptcy & Welfare recovery, Crime/RICO/WITSEC, Civic Politics, Schema v3 Natural Disasters, `BaseFX > 10,000` Redenomination start, M&A/IPO Business scaling, and 3-Gen Dynasty succession.
- Execute **Balance Checkpoint #6 (`N = 10,000` + Stratified Multi-Region MC)**: calibrate `apply_job` (`PROBABILITY_CALIBRATION.md:34`), verify regional solvency across all 7 macro-regions including `BaseFX > 10,000` & developing nations, enforce `AutopilotPresetUnderworld` in strict MC, author Book Chronicle literary templates covering all `v0.20`–`v0.21` additions, and run complete EN/RU `tuishot` visual inspection at `120x36`, `100x30`, and `80x24` before tagging `v1.0.0`.

---

## 4. Cross-Cutting Invariants & Failure-Mode Guardrails

1. **Acyclic Package DAG (`golangci-lint` `depguard`)**: Preserve strict import boundaries (`kernel`/`i18n`/`config` zero internal deps; `systems/*` never import each other, `sim`, `storage`, `tui`, `i18n`, or `yaml.v3`; `storage` never imports `sim`).
2. **Bit-Exact Determinism**: Zero unsorted map iterations in sim/serialization; zero global `math/rand`; every new RNG draw uses `SplitRNG` or state `RNG`; verified by `TestDeterminism -count=5`.
3. **128-Bit SFC Ledger Conservation & Redenomination Invariance**: Every currency mint, transfer, tax, business reinvestment, CD, SBLOC, charity gift, and estate transition maintains `VerifyConservation() == nil`; `TestRedenominationInvariance` guarantees 1,000:1 events preserve USD-equivalent purchasing power.
4. **Zero-Softlock & Fatigue Hygiene**: Every critical modal/storylet guarantees >=1 zero-cash choice (`cost_usd: 0`); non-crisis flavor/regional/disaster beats respect cooldown gates so 3m/12m cadences never spam.
5. **Snapshot & EN/RU L10n Parity**: Intentional `SnapshotFormatVersion` bumps (`1->2` in `v0.19.3`, `2->3` in `v0.19.5`), strict `omitempty` on all optional fields afterwards, symmetrical EN/RU pack keys with pure Cyrillic RU & `rumorph` verification (`packcheck` + 3-gate `l10n_*_test.go`), and `layout_test.go` + `tuishot` visual sign-off (`120x36` & `80x24`).

---

## 5. Master Implementation Checklist

- [x] **`v0.19.3`:** Core Sim P0/P1 fixes (impeachment, escape plea, `CmdPassToHeir`, `TransitionMedical`, `RelCivilPartner`, `SocialAcceptanceBand`, `Mercosur` + license test, WITSEC, incarceration/retirement guards, FX/CPI/redenom primitives, housing/pension/crime/business sanitation, CGT/provident/NGA estate, `SnapshotFormatVersion = 2`)
- [x] **`v0.19.4`:** TUI 19-bug pass + ЙЦУКЕН `'х'`/`'ъ'` + real `[C]` Cadence + unreachable commands/hobbies/trades/levers + inline explanations + `tuishot` `80x24`/`v0.19` + Autopilot burnout/biz/underworld MC fixes + `mc_archetypes.go` + `ci.yml` strict gates
- [x] **`v0.19.5`:** 525 authentic EN/RU cities + coordinates + `SnapshotFormatVersion = 3` + `rumorph`/`statsdb`/`ru.yaml` fixes + `PronounPolicy` UI + Book Chronicle ~70+ templates & bugfixes + `README.md`/spec sync
- [x] **`v0.20.0`:** ~30 YAML career roles for orphaned specs + `medicine` ladder fix + `SpecializationID`/`IsEquityEligibleRole` fixes + 5 new tracks (`hospitality` + faculty, `trades`, `media`, `public_safety`/`military`, `agritech`) + pro-hobbies (`esports`, `streaming`, `coding`/`robotics`)
- [x] **`v0.20.1`:** Private Practice (`8` licenses) + 4 business archetypes + Franchisee/Franchisor + 6 side hustles & `CmdIncorporateSideHustle`
- [x] **`v0.20.2`:** Co-founder partnerships + Seed/A/B `CapTable` rounds + `CmdAcquireFirm` M&A + Strategic buyouts + `CmdTakeCompanyPublic` IPO
- [x] **`v0.20.3`:** Mobility/home/med store additions + Appreciating collectibles & 6th `ultra_luxury` yacht/jet aisle + UHNW subscriptions + `LifestyleUltra` + ETFs/Gold/Crypto/CDs
- [x] **`v0.20.4`:** Cross-city/foreign RE + `GoldenVisaAllowRealEstate` + Vacation homes + Villas/Multi-family/Agri land + Spousal co-ownership/joint mortgages + Flipping/renovations/landlord drama
- [x] **`v0.20.5`:** `CmdDonateCharity` + Endowed foundations + `CmdCreateChildTrust` + `charity_legacy` will + Angel/VC LP investing + SBLOC margin lending
- [x] **`v0.21.0`:** QBN predicate/hook extension + Schema v3 6-channel Natural Disaster engine + insurance/climate TPS asylum + 60–75 domain & regional storylets
- [x] **`v0.21.1`:** Milestone birthdays + Wedding tiers + Aging-parent care + Funerals/inheritance disputes + 6 new hobbies (`civic_lifestyle`) & clubs + 5-species pets/shelter/training + Destination tourism & Gap Year
- [x] **`v0.21.2`:** Autonomous NPC marriages/births/careers/moves + `RelGrandchild`/`RelNieceNephew`/`RelCousin`/`RelInLaw` + Generation tracking/heirlooms + TUI Family Tree
- [x] **`v0.21.3`:** Lifetime Bucket List & Aspirations + Non-criminal Civil Lawsuits + Granular Mental Health states
  - Added 16 canonical Bucket List goals (`BucketListMinSelection = 3`..`5`) with `CmdToggleBucketGoal`, non-criminal civil litigation engine (`CivilCase`, `CmdFileCivilLawsuit`, `CmdSettleCivilLawsuit`, `$0` pro-se fallback, criminal `LegalStatus` isolation), 4 granular mental health tracks (`chronic_burnout`, `depression`, `anxiety`, `ptsd_grief`) + `CmdTogglePsychMed`, TUI `BucketListModal` (`[G]`), Civil Litigation Docket tab (`[C]`), Psychiatric Rx/Social-Isolation HUD/Drawer/EndScreen parity, and `347` PNGs (`SimVersion = "0.21.3"`).
- [x] **`v0.21.4`:** 12-scenario `cmd/playthrough` (`12/12 PASS`, `unresolved=0`) + Stratified Balance Checkpoint #6 (`13/13` Empirical CI, 7 macro-regions + `BaseFX > 10,000` + Underworld MC PASS, `0` conservation/NaN errors) + `v0.20`–`v0.21` Book templates & IPO earnings compounding fix + `100x30` TUI viewport matrix & `361` PNGs (`SimVersion = "0.21.4"`)

---

## 6. Verification & CI Acceptance Contract

Every release `v0.19.3` through `v0.21.4` ships from an isolated `.worktrees/<branch>` only after passing all gates on HEAD:

1. **Core Quality & Determinism**: `make check` (`gofumpt -l` empty, `go vet ./...` clean, `golangci-lint run ./...` = `0 issues`, `go test -race ./...` PASS across all packages, `TestDeterminism -count=5` PASS, `scripts/check_coverage.sh` PASS: `kernel >= 90%`, `config/statsdb/i18n/storage/packs/systems/*/sim/domain/modern >= 85%`, `tui >= 75%`, `cmd >= 70%`, `tools >= 60%`).
2. **Data & Pack Parity**: `go run ./tools/ingest --out /tmp/worlddata_smoke.sqlite --verify --strict-sync` (`exit 0`, zero drift via `packs.CheckWithWorldData`).
3. **Empirical Calibration & Balance**: `go run ./tools/balance -calibrate-ci -n 10000 -mc -seeds 40 -autopilot-mc -workers 8 -strict` (`exit 0`, `13/13` moments PASS, `conservationErr=0`, `nanErr=0`, stratified 7-region & `BaseFX > 10,000` checks PASS).
4. **Headless Playthrough & Visual Verification**: `make playthrough` (`6/6 PASS` through `v0.21.3`, `12/12 PASS` from `v0.21.4`, `unresolved=0`) plus `make shots` visually inspected at both `120x36` and `80x24` across EN/RU locales whenever TUI views change.
5. **Continuous Integration (`.github/workflows/ci.yml`, starting `v0.19.4`)**: Executes `lint`, `test-and-coverage`, `determinism-and-soak`, `tui-visual-shots`, `build-binaries`, and strict `calibrate-ci` + `mc` + `playthrough` jobs on every push/PR to `main`.
