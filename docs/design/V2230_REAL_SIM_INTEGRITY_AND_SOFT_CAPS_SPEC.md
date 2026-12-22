# Birthseed `v2.11.0` (+ `v2.17`–`v2.19`) Specification: Real-Simulation Integrity, Organic Soft-Caps, High-ROI Expansions & Mod Future-Proofing

**Status:** Approved Roadmap Specification (`2026-12-22`; re-ordered into **`v2.11.0` Wave B Foundation** + targeted plumbing/integrity couplings in `v2.17.0`/`v2.18.0`/`v2.19.0` to eliminate double-touch churn)  
**Target Releases:** `v2.11.0` (Wave B — Bugfixes, Soft-Caps, Core NPC/Payroll Plumbing & Mod Readiness; plus macOS CI `timeout-minutes: 35`), with Gap Year/Sabbaticals in `v2.17.0`, market/vacancy/STR/Foundation couplings in `v2.18.0`, and organic secrets/syndicate crew/local institutions in `v2.19.0`.  
**Predecessor:** [`V2100_V2120_VERTICAL_DEPTH_SPEC.md`](./V2100_V2120_VERTICAL_DEPTH_SPEC.md) (`v2.10.0` Wave A)  
**Architectural Constraints:** Strict acyclic package DAG (`golangci-lint` `depguard`), 128-bit SFC ledger conservation (`VerifyConservation`), two-phase `Plan == Execute` commands, `omitempty` backward snapshot compatibility with `v1.0.0`/`v2.0.0`, `ArchOptimizerBot` balance lock, and full TUI + WebUI/Electron parity.

---

## 1. Organic Soft-Cap Overhaul (`N1`)

Eliminates 20 arbitrary gameplay hard caps across `internal/domain/modern/` and `internal/sim/` so player freedom is governed naturally by **Bandwidth (`BW`)**, **Monthly Money Upkeep**, **Convex `BandwidthOverloadStress` (`stress.go:93`)**, and **Diminishing Returns (`DR`)**, retaining only generous anti-OOM safety ceilings (`8–32`) and true biological/legal/snapshot invariants:
- **Hobbies & Pets**: Remove `MaxActiveHobbies = 2` (`hobbies.go:43`) -> rank-indexed BW `6*(1+0.25*(k-1))` + skill DR `1/(1+0.35*(k-1))` (anti-OOM ceiling `16`); remove `len(hc.Pets) >= 2` (`commands_health.go:909`) -> per-pet food/vet upkeep + convex care BW + rental surcharge `>2` (ceiling `16`).
- **Businesses, Side Hustles, Degrees, Languages & Creative Projects**:
  - Remove `totalOwned >= 5` / `selfManaged >= 2` (`commands_business.go:1551-1584`) -> governed by existing convex `SelfManagedBusinessBW` + GM payroll + board drag (ceiling `32`).
  - Convert single-slot `ActiveSideHustle`, `EnrolledDegree`, `ActiveLanguageCourse`, and `*CreativeProject` into slices (`omitempty` backward-compatible with legacy scalar fields) with stacking BW/tuition/burn and earnings/quality/interference DR (ceilings `4–8`).
- **Social, Parenting, Venture, Legal & Underworld**:
  - Convert `MaxDatingQueue = 3`, `MaxVIPPins = 3`, `pinnedCount >= 2` opportunities, `MaxChildExtracurriculars = 2`, `R&D >= 3`, `MaxActiveCofounders = 2`, Angel/LP/Child Trusts (`6/4/2`), `MaxActiveCivilCases = 2`, `MaxActiveCovertOps = 4`, `MaxSyndicateCrew = 12` / `MaxCorruptOfficials = 2`, and `BucketListMaxSelection = 5` into organic BW/upkeep/dilution/heat/wiretap-risk soft caps (ceilings `6–32`).
- **Store Durables & Unified BW Overload**:
  - Lift 1-per-slot lock (`commands_career_v08.go:165-194`) for `SurfaceStore` durables/collectibles/vehicles (keeping 1-per-slot for `SurfaceSubscription` only), bounded by upkeep + existing `MaxItemStressModifier = -5.0` DR.
  - Replace 5 inconsistent hard `BandwidthUsed + delta > BandwidthCap` command blocks (`commands_v0211.go:152`, `commands_parenting_elder_v130.go:245,371`, `commands_cola_union.go:183`, `commands_identity_v131.go:806`) with overload warnings + soft stress, enforcing a hard physical ceiling only at `BandwidthCap + 75`.
- **Hard Invariants Explicitly Preserved**: Max `1` active pregnancy per gestator, legal marriage limits, statutory LTV/leverage/tax/term limits, and snapshot/entity OOM bounds (`MaxSnapshotBytes`, `MaxAutonomousLivingPersons`, `MaxNonFamilyLivingContacts`, `MaxMemoryAnchors`).

---

## 2. Real-Simulation Integrity Upgrades (`N2`)

Closes the 11 remaining simulation "imitations" and live wiring bugs verified during the codebase truth audit (the 12th, political parties/candidates, ships in `v2.20.0`):

### Economy, Markets & Firms
0. **`[v2.11.0]` Upfront Live Bugfixes & CI Hardening**: Fix `birth_era_v290.go:103-110` (`"core:stat:*"` -> `"modern:stat:*"`), `commands_migration.go:1374` (origin-country dual-citizenship auto-loss check), `items.yaml:278,930` (age-16 scooter vs age-18 `drivers_license`), and raise macOS runner `timeout-minutes` to `35` in `.github/workflows/release.yml`.
1. **`[v2.11.0]` Fix Live Bond Yield V140 Mismatch (`commands_bonds.go:63`, `accounting/system.go:421`)**: Switch bond issuance & monthly tick from legacy `SovereignBondYield()` to `SovereignBondYieldV140()` so `DebtToGDP`, `ForeignDebtShare`, and sanctions govern both primary coupons and secondary MTM identically.
2. **`[v2.11.0]` Fix Dead R&D Market-Share Wire & Employer Payroll Integrity (`business/system.go:358`, `commands_apply_job.go:220`, `career/system.go:1138`)**: Wire computed `rdShareAdd` into `fc.MarketShare` growth; track vacancies & increment `FirmComponent.Headcount` on hire; trigger real employer payroll arrears/distress when an employer runs out of cash instead of silently draining `HouseholdPoolID`.
3. **`[v2.18.0]` Couple Sector Equities to Live AI Firm Fundamentals & Order Flow (`markets/system.go:177-286,474`)**: Aggregate per-`(Country, Sector)` AI firm EBITDA growth, distress rate, and bankruptcies into sector equity drift + dividends, and apply `mc.TickSignedFlowUSD / mc.MarketDepthUSD` price impact before tick-end reset.
4. **`[v2.18.0]` Couple Angel / VC LP & Retirement Accounts to Live Markets (`wealth_v0205.go:512-613`, `household/system.go:2206-2218`)**: Tie Angel exit odds and LP J-curve NAV/DPI to live sector `MarketComponent` returns and `ShockCreditCrisis`; back `RetirementAccounts` returns with live equity/bond index performance and explicit ledger escrow transfers.
5. **`[v2.18.0]` Sovereign-Anchored Offshore Yields (`housing_credit.go:465-478`, `accounting/system.go:667`)**: Replace hardcoded `4.2%/4.6%/5.2%` offshore yields paid from US Treasury overdraft with host-jurisdiction live policy/bond yields paid from `CapPool` yield.
6. **`[v2.18.0]` Endogenous Urban Housing Vacancy & Supply Feedback (`markets/system.go:500-520`, `housing/system.go:315-380`)**: Track per-city `HousingVacancyRate` driven by local unemployment, population growth, and completed construction developments feeding directly into `PropertyIndex`, `RentIndex`, and landlord fill rates.

### People, NPCs, Institutions & Secrets
7. **`[v2.11.0]` Real Careers & Ledger Balances for Spawned Social-Graph Contacts (`social/networking_v130.go:270-310`)**: Assign real `KindFirm` employers, `CareerComponent`, and seeded ledger balances to bosses, mentors, rivals, investors, and clients instead of hollow `MetaNpcRung` floats.
8. **`[v2.19.0]` Organic NPC/Firm Secrets & 1-Hop Witness Gossip (`secrets/system.go:100-260,311-415`)**: Sync real NPC affairs, distressed firm accounting fraud, and syndicate bribes into `SecretsStoreComponent` + 1-hop witness-to-close-contact propagation along `ws.Graph` so PIs and journalists uncover real simulated wrongdoing instead of fabricating records on roll success.
9. **`[v2.19.0]` Real `KindPerson` Syndicate Crew & Counterparties (`components.go:1722`, `crime/syndicate.go:320-380`)**: Replace scalar `[]CrewMemberRecord` structs with real `KindPerson` graph entities and route rackets/civil-suit settlements against real target firms/NPCs where available.
10. **`[v2.19.0]` Lightweight Persistent Local Institutions on `CityComponent`**: Track named local universities, hospitals, and courts whose capacity and quality drift with `EducationFundingMult` / `HealthcareOOPShare`, generating authentic shared-alumni edges.
11. **`[v2.11.0]` NPC-to-NPC Mini-Graph Edges**: Allow close contacts in the player's circle to form real bilateral edges (friendships, dating, business partnerships, rivalries) across ticks.

---

## 3. High-ROI Plumbing Expansions (`N3`)

Unlocks high-leverage player freedom directly atop existing live subsystems:
- **`[v2.17.0]` Target-ISO3 Sabbaticals & Vacation-Home Synergy**: Add `TargetISO3` to `SabbaticalPayload` (updating `VisitedISO3s` + host language + `MemoryAnchor`), apply `VacationPayload.Companions` to real relation edges, and match `PropUseVacation` cost discounts strictly to owned properties in `TargetISO3`.
- **`[v2.17.0]` Player-Directed Gap Year (`CmdStartGapYear`, ages `17–25`)**: Choose any destination from `QueryTravelCatalog` under `VisaWorkingHoliday` instead of a single seed-hashed storylet.
- **`[v2.18.0]` Explicit Short-Term Rental (`PropUseShortTermRental`) & Kin/Friend Property Co-Ownership**: Expose STR toggle (seasonality + `StoryletREVocationSTRReg`) and allow non-spouse family/friend co-investment via existing `CoOwnerID`/`CoOwnerShareBps`.
- **`[v2.18.0]` Active Private Foundation Grantmaking & Heir Chairmanship**: Add `CmdDirectFoundationGrant` (endow scholarship/clinic/civic grant -> city lift + `MemoryAnchor`) and inherit Foundation Chair role on `CmdPassToHeir`.
- **`[v2.11.0]` Per-Domain Goal-Driven Autopilot**: Add per-domain enable toggles (`Career`/`Finance`/`Romance`/`Social`/`Health`) and feed active `BucketList` / custom goals into `autopilot_surfaces.go` utility scoring.
- **`[v2.11.0]` Mid-Run Sandbox God-Mode Commands (`SandboxOnly: true`)**: Add `CmdSandboxAdjustStat`, `CmdSandboxGrantCash`, `CmdSandboxTeleportCity`, and `CmdSandboxTriggerStorylet`.
- **`[v2.11.0]` Chronicle-to-MemoryAnchor Pinning & Collaborative Multi-Project Studio**: Add `CmdPinMemoryAnchor` (promote any Chronicle beat + caption into `MemoryAnchors`), local Markdown/JSON `LifeReflectionView` export, `CollaboratorID` royalty splits in `CompCreative`, and `>10k`-sub channel incorporation into `KindBusiness`.

---

## 4. Architectural Future-Proofing for External Mods & Steam Workshop (`N4`, `[v2.11.0]`)

Prepares the engine cleanly for future community mods and Steam Workshop without building a full Mod Hub IDE yet:
- Enforce via `packcheck` that all new content tables added in `v2.11.0`–`v2.26.0` (sharded names, festivals, collections, rituals, passion ventures, clubs, moonshots, parties, leagues, clinical/disability catalogs, almanac models) load strictly from YAML overlays covered by `SimPackHash` (zero hardcoded content maps in Go).
- Support ordered multi-directory `--pack-dir` overlays in `cmd/birthseed` and pass optional Steam Workshop content directories cleanly through `desktop/electron` `SidecarSupervisor` when enabled.

---

## 5. Verification & Acceptance Gate (`v2.11.0` / `v2.17`–`v2.19`)
1. `make check`, `TestDeterminism -count=5`, `v1.0.0`/`v2.0.0` golden save compat (scalar-to-slice `omitempty` upcasts verified), `packcheck` EN/RU parity.
2. Regression tests for every fixed simulation integrity bug (Bond `V140` issuance vs MTM parity, `rdShareAdd` market-share growth, employer payroll arrears, AI firm -> sector equity coupling, real contact careers, organic secret discovery) and soft-cap stress/DR curves.
3. `tools/balance -mc -seeds 200 -strict` (`ArchOptimizerBot`) confirming zero infinite-money exploits after lifting hard caps + Playwright Chromium E2E + `axe-core` + visual TUI/WebUI PNG inspection.
