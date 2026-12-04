# Worldline `v0.8.2` Specification: Career History / Resume Experience & Degree/Experience-Weighted Job Matching

- **Target Document Path:** `docs/design/V082_RESUME_EXPERIENCE_JOB_MATCHING_SPEC.md`
- **Status:** Locked (`A / A / B` User Sign-Off — Implementation Active on `feat/v082-resume-job-matching`)
- **Baseline Audited:** `v0.8.1` live tree (`/home/dolf/Projects/dolfbarr/worldline`)
- **Hard Invariants:** Zero kernel rewrites, bit-exact determinism (`SplitRNG`, sorted slices/IDs), backward-compatible `omitempty` JSON save schema, strict SFC conservation, `100%` EN/RU `packcheck` parity, and `80×24` cell-width compliance (`ansi.StringWidth`).

---

## 0. Live Codebase Audit Summary (Verified Defects & Gaps)

1. **Complete Work-History Erasure on Career Transitions:**
   - `PersonComponent` (`internal/domain/modern/components.go:203-276`) stores zero prior employment state.
   - Layoff, bankruptcy, relocation, incarceration, and retirement zero `EmployerID`, `TenureMonths`, and `Rung` (or overwrite `CareerComponent{}`) across 6 sites: `internal/systems/career/system.go:71-80` (`onFirmBankrupt`), `system.go:296-305` (NPC layoff), `internal/sim/commands_career_v08.go:620-640` (`terminateEmployment`), `internal/sim/commands_modern.go:1454-1465` (`relocateHandler`), `internal/systems/legal/system.go:63-68` (incarceration), and `internal/sim/lifereview.go:92-98` (retirement).
   - Promotions (`internal/systems/career/job_search.go:252`, `internal/sim/commands_career_v08.go:578`) reset `TenureMonths = 0` without accumulating track tenure.
   - **Collateral defects found:**
     - `evaluateItemEligibility` (`internal/sim/commands_career_v08.go:204-212`) checks live `employed && car.SectorID/Rung/Branch`, revoking `cfa_charter` / `exec_coaching` eligibility the moment a senior worker is laid off onto Garden Leave.
     - `opportunities.System` (`internal/systems/opportunities/system.go:146-151, 218, 241-268`) drops `currentRung` to `0` on layoff and calls legacy `PickRoleForProgression`, ignoring `EarnedDegrees` and prior seniority.
     - Layoff resolution (`commands_career_v08.go:668, 696, 703, 726`) enables `JobSearchActive = true` without refreshing stale `JobBoardDefIDs`. Graduation (`internal/systems/household/system.go:165-241`) also leaves an existing `JobBoardDefIDs` stale.
     - `acceptOpportunityHandler` (`commands_modern.go:1757, 1918`) writes `CompCareer` directly without setting `Branch`/`GradeKey` or clearing severance/search state.
     - `InterviewPassChance` does not exist yet in `education_v08.go`; panel odds are inline in `commands_career_v08.go:395-419` and duplicated with divergent weights in `applyJobHandler.Plan` (`commands_modern.go:1157-1196`), neither factoring in work experience.
2. **Degenerate `currentRung == 0` Prioritization Logic:**
   - `BuildJobSearchBoardCatalog` (`internal/domain/modern/education.go:701`): `if pass == 0 && !mm.ExactMajor && c.Rung < currentRung` — when `currentRung == 0`, `c.Rung < 0` is always `false`, so `pass == 0` admits all eligible roles and takes a random contiguous slice of 6. For a fresh Law JD (`Edu >= 70`, no `bar_admitted`), only `2` of `13` eligible Rung `<= 2` roles are `law` (`paralegal_specialist`, `junior_legal_associate`), yielding a **46.2% (6/13) chance of zero legal roles** on the board. For a fresh MD (no `licensed_md`), only `3` of `16` eligible roles are `medicine`.
   - `pickInterviewCandidate` (`internal/systems/career/job_search.go:436`): `if mm.ExactMajor || c.Rung >= curRung` — when `curRung == 0`, `c.Rung >= 0` is always `true`, making `preferred == pool` (15.4% recruiter invite chance in Law for a fresh JD).
3. **`packs/modern-2026/careers.yaml` (55 Roles / 9 Tracks) & Rung-3 Credential Audit:**
   - **`law` (`sector: legal`, 7 roles):** Pre-Bar roles exist for JD / Staatsexamen / Direct-LL.B. (`paralegal_specialist` R1 soft, `junior_legal_associate` R2 hard `professional`). **Verified Gap:** `faculties.yaml:91` allows `bachelors` and `masters` (including 24m Conversion Master's) in `law_jurisprudence`, yet `DirectLLBJurisdiction` (`education_v08.go:236`) is `false` for `USA`/`DEU`/`RUS`/`JPN` — leaving Law BA / LL.M. grads hard-blocked from `junior_legal_associate` (R2) and `bar_exam_license`, with only `paralegal_specialist` (R1). Also `faculties.yaml:99` declares `favored_tracks: ["law", "finance"]`, yet `0` finance roles list `law_jurisprudence`.
   - **`medicine` (`sector: healthcare`, 8 roles):** 3 pre-license roles (`clinical_nurse` R1, `senior_clinical_nurse` R2, `medical_resident` R2) plus `science` R1–R2 (`research_assistant`, `research_associate`). No bridge role missing; visibility failure is 100% due to Bug #2.
   - **`defense` (`sector: defense`, 3 roles):** **Verified Gap:** Lowest role is Rung 3 (`defense_engineer`), then jumps to Rung 5 (`chief_defense_architect`, `defense_program_director`). Unemployed graduates (`maxRung = 2`) can never enter `defense`, and Rung 3 `defense_engineer` (`maxRung = 4`) can never see Rung 5 defense roles on the board.
   - **Post-License / PhD Rung-3 Dead-End:** `attending_physician` (R3, `licensed_md`), `legal_associate` (R3, `bar_admitted`), and `postdoc_researcher` (R3, `phd`) are all Rung 3. A newly licensed MD/Attorney or fresh PhD with `currentRung == 0` is currently capped at `maxRung = 2` and locked out of Rung 3 practice roles until working a lower rung first.
4. **Live TUI Filter Disconnect & Missing Voluntary Resignation:**
   - `internal/tui/views.go:286` renders `[K: Track: All / IC / Mgmt]`, while `internal/tui/model.go:1147-1160` only cycles `JobSearchTargetBranch`. `JobSearchTargetTrack` is wired in domain/sim/queries but has **no TUI keybind or selector**.
   - Voluntary resignation (`CmdResignJob`) does not yet exist in `internal/sim`.

---

## 1. Structured Career History / Resume on `PersonComponent`

### 1.1 Data Schema (`internal/domain/modern/components.go`)

Add a deterministic, `TrackID`-sorted slice on `PersonComponent` (avoiding maps to guarantee deterministic JSON and iteration):

```go
// TrackExperience aggregates a character's cumulative career history within one canonical career track.
// Maintained sorted lexicographically by TrackID on PersonComponent.
type TrackExperience struct {
	TrackID         string      `json:"track_id"`                   // CareerDef.TrackID ("tech", "finance", "medicine", "law", ...)
	SectorID        string      `json:"sector_id"`                  // latest CareerDef.SectorID
	TotalMonths     int         `json:"total_months"`               // cumulative months worked across all roles in this track
	PeakRung        int         `json:"peak_rung"`                  // highest rung held in this track (1..7)
	PeakBranch      string      `json:"peak_branch,omitempty"`      // "core" | "ic" | "management" at PeakRung
	PeakRoleDefID   string      `json:"peak_role_def_id,omitempty"` // CareerDef.ID at PeakRung (for Resume UI / Dossier)
	PeakRungTick    kernel.Tick `json:"peak_rung_tick,omitempty"`   // last tick proving PeakRung currency (decay reference)
	LastWorkedTick  kernel.Tick `json:"last_worked_tick"`           // most recent tick employed in this track
	LastCareerDefID string      `json:"last_career_def_id"`         // latest CareerDef.ID held in this track
	LastGradeKey    string      `json:"last_grade_key,omitempty"`   // latest GradeKey for compact badge rendering
}
```

On `PersonComponent`:
```go
CareerHistory []TrackExperience `json:"career_history,omitempty"`
```

### 1.2 Pure Lifecycle Update & Save-Migration Helpers (`internal/domain/modern/career_experience.go`)

- **`RecordCareerHistoryTick(history []TrackExperience, car CareerComponent, tick kernel.Tick, addMonths int) []TrackExperience`**
  - Ignores empty `EmployerID == 0` or synthetic `peer_role`; resolves `trackID = car.TrackID` (fallback `car.SectorID`).
  - Upserts entry in `TrackID`-sorted slice:
    - `entry.TotalMonths += max(0, addMonths)`
    - Updates `SectorID`, `LastWorkedTick = tick`, `LastCareerDefID = car.CareerDefID`, `LastGradeKey = car.GradeKey`.
    - If `car.Rung > entry.PeakRung || (car.Rung == entry.PeakRung && entry.PeakRoleDefID == "")`: sets `PeakRung`, `PeakBranch`, `PeakRoleDefID`, `PeakRungTick = tick`.
    - Else if `car.Rung == entry.PeakRung`: updates `PeakRungTick = tick`; if `car.Branch != "" && car.Branch != BranchCore`, updates `PeakBranch = car.Branch`.
    - **Re-entry Currency Restoration:** If returning after a long gap at a lower rung (`car.Rung < entry.PeakRung`), once `car.TenureMonths >= 12` (1 year back in field), refreshes `PeakRungTick = tick` to restore full prior seniority (prevents 1-month lower-rung gap reset exploit).
- **`EffectiveCareerHistory(history []TrackExperience, active CareerComponent, currentTick kernel.Tick) []TrackExperience`**
  - Read-only merger for zero-migration backward compatibility with `v0.8.0`/`v0.8.1` saves: if `active.EmployerID != 0` and its track is missing or behind `active.Rung`/`active.TenureMonths` in `history`, merges a non-mutating snapshot into the returned slice.

### 1.3 Lifecycle Mutation Call Sites (Zero Double-Counting)

| Trigger | File / Function | Call |
| :--- | :--- | :--- |
| Monthly employment tick | `internal/systems/career/system.go` (after `career.TenureMonths++`, line 267) | `RecordCareerHistoryTick(..., career, tick, 1)` + persist `CompPerson` |
| Direct / fallback promotion | `internal/systems/career/job_search.go:221, 242` | `RecordCareerHistoryTick(..., *career, tick, 0)` after updating rung |
| Promotion fork (`ic`/`mgmt`) | `internal/sim/commands_career_v08.go:562` | `RecordCareerHistoryTick(..., car, tick, 0)` after updating rung |
| Hire / job switch | `commands_career_v08.go:260` (`hireActorIntoCareer`), `commands_modern.go:1757, 1918` (`headhunter_pitch`/`job_offer`) | Snapshot old `CompCareer` (`addMonths=0`) before overwrite, then record new `CompCareer` (`addMonths=0`) |
| Layoff / Bankruptcy / Voluntary Resign | `career/system.go:71, 296`, `commands_career_v08.go:620` (`terminateEmployment`), `CmdResignJob` | Snapshot old `CompCareer` (`addMonths=0`) before zeroing; on `JobSearchActive=true`, immediately refresh `pc.JobBoardDefIDs` |
| Relocation / Incarceration / Retirement | `commands_modern.go:1454`, `legal/system.go:63`, `lifereview.go:92` | Snapshot old `CompCareer` (`addMonths=0`) before zeroing |
| Graduation | `internal/systems/household/system.go:165-241` | If `pc.JobSearchActive || len(pc.JobBoardDefIDs) > 0`, refresh `pc.JobBoardDefIDs` (Age-18 coming-of-age stays empty per `household/system_test.go:461`) |
| Credential eligibility | `commands_career_v08.go:204-212` (`evaluateItemEligibility`) | Check `EffectiveCareerHistory` (sector, `PeakRung >= RequiredMinRung`, `PeakBranch == RequiredBranch`) in addition to active job |

### 1.4 Long-Gap Skill Decay (Never Wipes to 0)

Reference tick: `refTick = entry.PeakRungTick` (fallback `entry.LastWorkedTick` if `0`). If currently employed in `entry.TrackID` at `car.Rung >= entry.PeakRung`, `gapMonths = 0`. Otherwise `gapMonths = max(0, int(currentTick - refTick))`:

| Gap Out of Track (`gapMonths`) | Effective Rung (`effRung`) | Effective Track Months (`effMonths`) | Additional Rustiness Odds Delta |
| :--- | :--- | :--- | ---: |
| `0..36m` (`<= 3y` — covers degrees, Garden Leave, sabbaticals) | `PeakRung` | `100%` of `TotalMonths` | `0.00` |
| `37..84m` (`> 3..7y`) | `max(1, PeakRung - 1)` | `75%` of `TotalMonths` | `-0.04` |
| `> 84m` (`> 7y`) | `max(1, PeakRung - 2)` | `50%` of `TotalMonths` | `-0.08` |

---

## 2. Experience-Driven Rung Ceiling & Deterministic Hiring/Interview Bonuses

### 2.1 Per-Candidate-Track Effective Rung Ceiling (`EffectiveMaxRungForRole`)

Evaluated per candidate `CareerDef` `c` (preserving all hard degree, regulated faculty, license, and `CongLame` gates):

1. **Same-Track Experience (`entry` exists for `c.TrackID`):**
   - If `entry.TotalMonths >= 12` (anti-rung-hopping safeguard: must work `>= 12m` in track to unlock external `+1` rung stretch):
     $$\text{MaxRung}(c) = \min(\text{effRung} + 1,\ 7)$$
   - Else (`< 12m` worked in track):
     $$\text{MaxRung}(c) = \max(\text{effRung},\ 2)$$
2. **Transferable Management Ceiling (`c.Branch == BranchManagement`, `c.MajorGateMode != MajorGateHard`, `c.RequiredCredTag == ""`):**
   - If actor has `PeakBranch == BranchManagement && effRung >= 4` in *any* track:
     $$\text{MaxRung}_{\text{mgmt}} = \min(\max(\text{mgmtEffRung}) - 1,\ 5)$$
3. **Adjacent Track Transfer (`c.MajorGateMode != MajorGateHard`):**
   - Static pure adjacency map (`AdjacentTracks`):
     - `tech` <-> `science`, `defense`, `energy`
     - `energy` <-> `defense`, `tech`, `real_estate`
     - `finance` <-> `real_estate`, `consumer`
     - `law` <-> `finance`, `real_estate`
     - `medicine` <-> `science`
   - If actor has `effRung >= 3 && TotalMonths >= 24` in an adjacent track:
     $$\text{MaxRung}_{\text{adj}} = \max(2,\ \min(\text{adjEffRung} - 1,\ 4))$$
4. **Regulated License / Doctorate Entry Unlock (Fixes Rung-3 Dead-End):**
   - If `c.Rung == 3` AND `((c.RequiredCredTag != "" && hasActiveTag(c.RequiredCredTag)) || (c.RequiredDegree == DegreePhD && hasPhD))`:
     $$\text{MaxRung}(c) \ge 3$$
   - Immediately unlocks `attending_physician` (after `licensed_md`), `legal_associate` (after `bar_admitted`), and `postdoc_researcher` (after PhD) even at `0m` prior experience.
5. **Unrelated Track Pivot (Default Floor):** `MaxRung(c) = 2` (Entry / Junior).
6. Final `MaxAllowedRung = max(2, sameTrack, mgmtTransfer, adjacentTransfer, licenseOrPhDUnlock)`.

### 2.2 Deterministic Experience Odds (`EvaluateCareerExperienceMatch`)

Single pure domain evaluator in `internal/domain/modern/career_experience.go`:

| Case | Invite Delta (`JobSearchInviteChance`) | Interview & `apply_job` Delta (`InterviewPassChance`) |
| :--- | :--- | :--- |
| **Same-Track Years** | `+0.025 * min(effMonths/12, 6)` (up to `+0.15`) | `+0.025 * min(effMonths/12, 6)` (up to `+0.15`) |
| **Same-Track Seniority Fit** | `effRung >= c.Rung`: `+0.05`; `effRung == c.Rung-1`: `0.00`; gap `>= 2`: `-0.08/rung` | Same (`+0.05` / `0.00` / `-0.08/rung`) |
| **Same-Track Branch Continuity** (`Mgmt` -> `Mgmt`, `effRung >= 4`) | `+0.03` | `+0.03` |
| **Long-Gap Rustiness** (`>36m` / `>84m`) | `-0.04` / `-0.08` | `-0.04` / `-0.08` |
| **Transferable Management** (no same-track) | `+0.025 * min(effMonths/24, 3)` + (`+0.025` if `effRung >= c.Rung`), cap `+0.10` | Same, cap `+0.10` |
| **Adjacent Track** (no same-track) | `+0.02 * min(effMonths/24, 4)`, cap `+0.08` | Same, cap `+0.08` |
| **Fresh Graduate (`ExactMajor`, `tick - gradTick <= 24`, `c.Rung <= 2` or licensed R3)** | `+0.06` *(campus/grad pipeline)* | `+0.04` |
| **Zero Relevant Experience on `c.Rung >= 3`** (non-licensed/non-PhD) | `-0.06 * (c.Rung - 2)`, cap `-0.12` | `-0.06 * (c.Rung - 2)`, cap `-0.12` |
| **Final Clamped Range** | **`[-0.10, +0.20]`** | **`[-0.12, +0.20]`** |

### 2.3 Unified Odds & Transparent `Preview()` Parity

1. **Extract `ComputeInterviewOdds(params InterviewOddsInput) statsdb.OddsResult`** in `internal/domain/modern/career_experience.go`:
   - Unifies `applyJobHandler.Plan` (`commands_modern.go:1157-1196`) and `resolveJobInterviewPanel` (`commands_career_v08.go:395-419`).
   - Adds explicit `statsdb.OddsFactor` rows:
     - `modern.odds.experience` (`"Work Experience"` / `"Опыт работы"`) when `exp.InterviewDelta != 0`
     - `modern.odds.recent_grad` (`"Recent Graduate"` / `"Свежий диплом"`) when `exp.RecentGradBoost` applies
   - `apply_job.Preview()` calls `ComputeInterviewOdds` with `PrepBonus: 0, PitchDelta: 0`; Stage 2 Panel calls the exact same function with `PrepBonus: iv.PrepBonus, PitchDelta: pitchDelta`. Eliminates preview-vs-panel drift.
2. **Update `JobSearchInviteChance` (`education_v08.go:587`):** Add `expInviteDelta float64` directly into `p` before clamping `[0.08, 0.85]`.
3. **MBA Work-Experience Admission Bonus (`commands_education.go:319`):** When `spec.Tier == DegreeMBA`, add `modern.odds.experience` factor `+0.02 * min(totalCareerMonths/12, 5)` (up to `+0.10`), fulfilling `V08_EDUCATION_CAREERS_SPEC.md:23`.

---

## 3. Scored & Stratified Job Board + Recruiter Matching Algorithm

### 3.1 Deterministic Relevance Scorer (`ScoreCareerRelevance`)

Replaces `education.go:701` (`pass == 0`) and `job_search.go:436` (`c.Rung >= curRung`). Candidates are sorted by `c.ID` prior to scoring so catalog slice order is never an input.

| Signal | Rule | Points |
| :--- | :--- | ---: |
| **Same-Track Experience** | `exp.TrackMatch`: `+40 + min(effMonths/6, 15)` | `+40..+55` |
| **Seniority Fit (Same Track)** | `c.Rung == effRung+1` (`+28` if `effMonths >= 18`, else `+20`); `c.Rung == effRung` (`+25`); `c.Rung == effRung-1` (`+10`); `c.Rung <= effRung-2` (`-15`) | `-15..+28` |
| **Branch Continuity** | `exp.TrackMatch && c.Branch == entry.PeakBranch && c.Branch != core` | `+8` |
| **Lateral Pivot Fit** | `exp.MgmtTransfer` (`+22`) or `exp.AdjacentMatch` (`+18`) | `+18..+22` |
| **Exact Academic Major** | `mm.ExactMajor` (`+35`) + `MajorGateHard` (`+15`) + `mm.SpecMatch` (`+8`) | `+35..+58` |
| **Recent Grad Surge** | `mm.ExactMajor && (currentTick - gradTick <= 24) && otherTrackMonths < 24` | `+25` |
| **Minor / Faculty Affinity** | `mm.MinorMatch` (`+16`); else `c.TrackID` in `FacultyDef.FavoredTracks` (`+12`) | `+12..+16` |
| **Degree Tier Utilization** | `c.RequiredDegree == highestEarnedTier` (`+12`); 1 tier below (`+6`) | `+6..+12` |
| **Active License / Cert Match** | `c.RequiredCredTag != ""` held (`+20`); `careerCredentialBonus > 0` (`+10`) | `+10..+20` |
| **Education Band Fit** | `0 <= edu - c.MinEducation <= 18` (`+10`); overqualified `edu - c.MinEducation > 30` (`-8`) | `-8..+10` |
| **Controlled Seeded Jitter** | Board only: `rng.Float64() * 6.0` (strictly `< 6`, rotates peer roles on `[H]` without ever inverting tiers) | `[0.0, 6.0)` |

### 3.2 Stratified 6-Slot Job Board (`BuildJobSearchBoardCatalog`)

Sort eligible candidates descending by `(Score, c.Rung desc, c.ID asc)`:
- **When `targetTrack != ""` (Explicit Track Filter — Locked Option A):** Return top `min(len(matching), 6)` strictly from `matching` with a 1-line license/degree unlock hint when `< 6` roles unlocked (only fall back to unfiltered pool if `len(matching) == 0`).
- **When `targetTrack == ""` (Auto / All Fields):**
  - Partition into **Primary Fit** (`Score >= 45`: matching career track, exact major, or active regulated license) and **Adjacent / Discovery** (remaining eligible roles, preferring distinct `TrackID`s outside the dominant primary track).
  - Fill **Slots 1–4** from **Primary Fit** (guarantees 3–4 direct experience/degree/license matches).
  - Fill **Slots 5–6** from **Adjacent / Discovery** (guarantees 1–2 lateral/pivot/adjacent options without burying the primary field).
  - Backfill cleanly from whichever bucket still has candidates up to 6 unique openings.

### 3.3 Relevance-Weighted Recruiter Matching (`pickInterviewCandidate`)

- Compute deterministic `ScoreCareerRelevance` (zero jitter) over eligible candidates (using `ent.ID` in `SplitRNG` instead of `ws.ActiveActorID`).
- Take top `K = min(len(scored), 5)` candidates within `topScore - 25` points (minimum 1).
- Sample with weights `w_i = max(1.0, score_i - minTopScore + 10.0)` via `kernel.SplitRNG(ws.Seed, "job_search_pick", ent.ID, ws.Clock.Tick)`.

### 3.4 `packs/modern-2026/careers.yaml` Bridge Additions (Locked Option A — 57 Roles)

| Track | Current Roles | Pre-License / Entry Audit | Locked `v0.8.2` Pack Adjustment |
| :--- | :---: | :--- | :--- |
| `law` (`legal`) | 7 -> 8 | JD/Direct-LL.B. has R1 `paralegal_specialist` + R2 `junior_legal_associate`; BA/LL.M. Law in USA/DEU/RUS/JPN locked to R1 only | Add **`compliance_legal_analyst`** (R2, `core`, `junior`, `required_degree: bachelors`, soft `law_jurisprudence, economics_finance`, no cred tag, `min_edu: 44`, `wage_mult: 1.24`, `next: legal_associate`); add `law_jurisprudence` to `financial_associate` soft majors |
| `medicine` (`healthcare`) | 8 | 3 pre-license roles (`clinical_nurse` R1, `senior_clinical_nurse` R2, `medical_resident` R2) + `science` R1–R2 | None required (fixed by §3.1–3.2 + Rung-3 license unlock) |
| `defense` (`defense`) | 3 -> 4 | Starts at R3 (`defense_engineer`), jumps +2 to R5 (`chief_defense_architect`, `defense_program_director`) | Add **`junior_defense_analyst`** (R2, `core`, `junior`, `bachelors`, soft `elec_energy_eng, cs_ict, natural_sciences`, `min_edu: 46`, `wage_mult: 1.28`, `next: defense_engineer`) and normalize Defense top roles `rung: 5 -> 4` for contiguous progression |
| `tech`, `finance`, `science`, `energy`, `consumer`, `real_estate` | 37 | Contiguous ladders, valid R1–R2 entry | None required |

### 3.5 Voluntary Resignation Command (`CmdResignJob` — Locked Option B)

- **Command ID:** `CmdResignJob = "resign_job"` in `internal/sim/commands_career_v08.go`.
- **Preconditions (`Plan`):** Active actor is alive, not incarcerated, currently employed (`car.EmployerID != 0`), and not in an active unresolved layoff notice.
- **Effects (`Execute`):**
  1. Snapshots current `CompCareer` into `pc.CareerHistory` via `RecordCareerHistoryTick(..., car, tick, 0)` (preserving full track tenure & peak rung).
  2. Clears employment cleanly (no severance payout, no reputation stigma, small `-4` stress relief on voluntary exit) and decrements firm headcount (`max(1, headcount-1)`).
  3. Refreshes `pc.JobBoardDefIDs` if `pc.JobSearchActive || len(pc.JobBoardDefIDs) > 0`.
  4. Emits bilingual Chronicle entry (`modern.chron.resigned_job`).
- **TUI & Palette Access:** Accessible through Action Preview modal via `[2] Career` action bar (`[Q: Quit]` / `[Q: Уволиться]` or `[Z: Resign]` — checking for zero global hotkey collision, since `q` quits app! Use a non-colliding keybind such as `[W: Resign]` / `[W: Уволиться]` or `[E: Resign]` / `[E: Уволиться]` with Cyrillic parity, plus Command Palette `[/]`).

---

## 4. Compact Resume / Experience UI Projection (`[2] Career` & `[i]` Drawer)

### 4.1 Query DTO Additions (`internal/sim/queries.go`)

- Add `ResumeTrackRow`: `TrackID`, `TrackText`, `TotalMonths`, `DurationText`, `PeakRung`, `EffectiveRung`, `PeakBranch`, `PeakGradeBadge`, `PeakRoleName`, `GapMonths`, `IsStale`.
- Add to `CharacterView`: `Resume []ResumeTrackRow` (sorted by `EffectiveRung desc`, `TotalMonths desc`, `TrackID asc`), `TotalWorkMonths int`, `JobSearchTargetTrackText string`, `JobSearchFilterHint string`.
- Add to `CareerOptionRow`: `MatchBadge string` (`"Match"`/`"Опыт"`, `"Degree"`/`"Диплом"`, `"Pivot"`/`"Смена"`, `"Licensed"`/`"Лицензия"`), `ExpOddsDelta float64`.
- Locale keys (`en.yaml` & `ru.yaml`): `modern.career_track.<9 tracks>`, `modern.odds.experience`, `modern.odds.recent_grad`, `modern.match.{track,degree,pivot,licensed}`, `modern.chron.resigned_job`, `modern.cmd.resign_job.*`.

### 4.2 `[2] Career` Tab & Keybind Wiring (`internal/tui/views.go`, `internal/tui/model.go`)

- **`[T]`** cycles `JobSearchTargetTrack` (`Auto` -> character's resume & degree tracks -> remaining tracks), dispatching `CmdToggleJobSearch(Active: true, TargetTrack: next, TargetBranch: cur)`.
- **`[K]`** cycles `JobSearchTargetBranch` (`All -> IC -> Mgmt -> All`), relabeled `Branch` / `Ветка`.
- **Voluntary Resign hotkey:** Non-colliding keybind on `TabCareer` (when employed, routed strictly through Action Preview modal; check `model.go` global bindings before selecting letter, with Cyrillic parity) + Command Palette entry.
- **Cell-width budgets:** Must fit cleanly at both `80×24` and `120×36` (`ansi.StringWidth` verified).
- **Left Panel (`Profile`):** 1 compact line directly below Employment/Unemployed when `len(ch.Resume) > 0`:
  - EN: `Resume: Tech Senior (5y 2m) · Finance Entry (1y)` (stale `>36m` appends `*`).
  - RU: `Опыт: Технологии Старший (5 л. 2 м.) · Финансы (1 г.)`
- **Right Panel (`Job Search Results`):** Keep compact `80×24` rows intact; on Wide (`>= 100`), append short `[Match]` / `[Degree]` / `[Pivot]` cue before salary; when explicit `[T: Field]` filter yields `< 6` roles, render 1-line unlock hint below rows.

### 4.3 `[i]` Inspector Drawer (`internal/tui/drawer.go`) & Life Review (`internal/sim/lifereview.go`)

- **`InspectCareer`:** Show role fit breakdown + compact `Resume` list (up to top 3 tracks with duration, peak title, and gap decay note if `GapMonths > 36`).
- **`ExportDossierMarkdown` (`lifereview.go:218-235`):** Emit `ch.Resume` track summary bullets under `## Career & Lifestyle`.

---

## 5. Verification Plan

1. **Deterministic Unit Tests (`internal/domain/modern/career_experience_test.go`):**
   - `RecordCareerHistoryTick` monthly accumulation, promotion peak update, anti-1m-reentry-reset guard, `>36m` (`-1`) and `>84m` (`-2`, floor `1`) decay.
   - `BuildJobSearchBoardCatalog` across 20 seeds proving: (a) fresh Law JD (no Bar) gets Legal roles on **100%** of boards; (b) fresh MD (no `licensed_md`) gets `medical_resident` in top slots; (c) laid-off R4 `tech` engineer (`60m`) sees R4–R5 `tech` roles, R3 adjacent `defense`, and `<= R2` unrelated roles; (d) licensed Attorney / MD / PhD unlocks R3 immediately; (e) explicit `targetTrack` returns strictly matching roles.
2. **Sim & Integration Tests (`internal/sim/v082_resume_job_matching_test.go`, `internal/systems/career/system_test.go`):**
   - Layoff & voluntary `CmdResignJob` preserve `CareerHistory`, refresh `JobBoardDefIDs`, and preserve `cfa_charter` / `exec_coaching` eligibility.
   - `apply_job.Preview()` displays `modern.odds.experience` and matches Stage 2 panel base calculation.
   - `TestDeterminism -count=5`, `VerifyConservation()`, `go test ./packs/...` (`packcheck` EN/RU 100%, 57 roles), and `go test ./internal/tui -run TestLayout` at `80×24` & `120×36`.

---

## 6. Locked Alignment Decisions (`2026-12-03`)

1. **`careers.yaml` Bridge Roles — Option A (Locked):** Add `compliance_legal_analyst` (R2, `law`, open to BA/LL.M. without Bar) + `junior_defense_analyst` (R2, `defense`) and normalize Defense top roles `R5 -> R4` (`57` total roles, zero dead-end faculties).
2. **Explicit `[T: Field]` Filter When `< 6` Roles Unlocked — Option A (Locked):** Show strictly matching unlocked roles in that track with a 1-line license/degree unlock hint (falling back only on 0 matches).
3. **Voluntary `resign_job` Command — Option B (Locked):** Implement `CmdResignJob` directly in `v0.8.2` (routed through Action Preview, preserving full `CareerHistory`, zero severance, refreshing Job Board).
