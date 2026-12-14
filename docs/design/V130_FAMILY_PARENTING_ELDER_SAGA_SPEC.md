# Worldline `v1.3.0` Technical Specification: Active Family, Parenting, Elder Care & Literary Dynasty Saga

- **Target Release:** `v1.3.0` *(Note: `internal/systems/secrets` originally drafted as a `v1.3.0` placeholder is re-anchored to [`v1.5.0`](V150_SECRETS_ESPIONAGE_SPEC.md).)*
- **Baseline:** `v1.0.0` (`SimVersion = "1.0.0"` in `internal/sim/engine.go:18`)
- **Upstream Alignment:** Integrates cleanly with `v1.2.0` `LatentAptitudes` ([`APTITUDES_AND_UNIVERSITY_EVENTS_SPEC.md`](APTITUDES_AND_UNIVERSITY_EVENTS_SPEC.md)), `v1.0.1` SQLite `TimelineStore` & golden save migration ([`GOLDEN_SAVE_MIGRATION_SPEC.md`](GOLDEN_SAVE_MIGRATION_SPEC.md)), and `v1.0.2` unified TUI UI-Kit ([`TUI_UI_KIT_UNIFICATION_SPEC.md`](TUI_UI_KIT_UNIFICATION_SPEC.md)).
- **Architectural Invariants:** 11-tier acyclic package DAG (`AGENTS.md`), zero unsorted map iteration, `kernel.SplitRNG` exclusively, 128-bit `kernel.MulDiv`, `Ledger.VerifyConservation()`, language-agnostic `kernel.TextRef` state, strict `omitempty` snapshot backward compatibility with `v1.0.0` saves.

---

## 1. Verified Current Gaps in `v1.0.0`

### 1.1 Passive Minor Children (`0–17`)
- **Zero minor relationship or autonomy ticks:**
  - `internal/systems/social/system.go:176-180` explicitly skips `kernel.RelChild` whenever `childPC.AgeYears < 18` (`if kind == kernel.RelChild { if childPC.AgeYears < 18 { continue } }`). Minor children undergo zero trust progression, neglect decay, or relational evolution until age 18.
  - `internal/systems/social/system.go:85` skips all `pc.AgeYears < 18` in quarterly `runSimpleActorPolicy`.
- **Passive-only schooling math & silent milestones:**
  - `internal/systems/household/system.go:347-372` only adds passive monthly education `0.18 + modern.ChildSchoolPlanEduBonus(pc.ChildSchoolPlan)*0.65` (`public=0.0`, `tutored=0.08`, `private=0.16` in `internal/domain/modern/education.go:192-201`).
  - `internal/systems/household/system.go:1997-2022` reveals Fog-of-Birth congenital traits silently for children because chronicle emission is gated on `if ent.ID == ws.ActiveActorID` (`line 2004`).
  - Age 12 (`household/system.go:2061-2098`) auto-assigns `SecondaryTrack` via `defaultSecondaryTrack` (`2079-2081`, `2421-2435`) with zero parental choice. Age 15 (`2099-2105`) records high-school exams only for `ent.ID == ws.ActiveActorID`. Age 18 (`2106-2144`) rolls a single binary `child_uni_admit` into generic `modern.DegreeBachelors` without setting `EnrolledMajor`, `EnrolledUniTier`, or offering parental co-funding/track counsel.
- **Zero contact actions for minors in `[3] People`:**
  - `internal/sim/queries.go:1978-1981` (`buildContactActionHints`) returns `nil` immediately if `actorPC.AgeYears < 18 || row.AgeYears < 18`.
  - Adult `RelChild` and `RelParent` have no dedicated `switch rel.Kind` branches in `buildContactActionHints` (`queries.go:1997-2108`) and fall through to `default:`, exposing only generic `CmdNetworkGive` (`GiveHelpProject`, `queries.go:2111-2122`).
- **Generic social action & global childcare toggle only:**
  - Only `CmdSetChildCare` (`internal/sim/commands_social.go:1588-1702`, global `actorPC.ChildCareTier`), `CmdSetChildSchool` (`internal/sim/commands_education.go:1385-1515`), and `CmdCreateChildTrust` (`internal/sim/commands_wealth_v0205.go:491-698`) target parenting. `CmdSocialAction` (`commands_social.go:49-281`) `deepen_bond` adds only `+8` Trust and `-4` stress with zero child developmental impact.
- **Near-zero parenting storylets:**
  - Across all 4,677 lines of `packs/modern-2026/storylets.yaml`, `require_has_children: true` occurs **once** (`storylets.yaml:3056`, `senior_grandfamily_sunday` gated to `min_age: 62`). All `child_*` (`411`, `462`, `515`) and `teen_*` (`675`, `727`, `781`, `832`, `884`) storylets apply when the protagonist is a child/teen, not when parenting one.

### 1.2 Action Hub `CmdSetChildSchool` First-Child-Only Trap
- `internal/sim/queries_actions.go:1203-1207`:
  ```go
  if c.Relation == kernel.RelChild && c.AgeYears < 18 && minorChildID == 0 {
      minorChildID = c.PersonID
      minorChildName = c.Name
      minorChildPlan = c.ChildSchoolPlan
  }
  ```
- `internal/sim/queries_actions.go:1609-1638` emits exactly **one** `people:child_school` Action Hub entry cycling `public -> tutored -> private` for `minorChildID`. A 2nd, 3rd, or Nth minor child cannot have their `ChildSchoolPlan` changed from Actions Hub, `[3] People` (`internal/tui/views_v01b.go`), or `FamilyTreeModal` (`internal/tui/family_tree_modal.go`).

### 1.3 Adult Child Career Fallback & Frozen Display Titles
- `internal/systems/social/system.go:305-344`: when an adult child (`AgeYears >= 18`, `isFamilyOfActive` at `line 88`) or peer is unemployed, `runSimpleActorPolicy` iterates `ws.Entities.ByKind(kernel.KindFirm)`, selects the **first** alive firm matching `pc.ResidenceCityID` (`break` at `line 342`), completely ignores `pc.EarnedDegrees`, `pc.SecondaryTrack`, `pc.Innate`, `pc.Traits`, and `v1.2.0` `LatentAptitudes`, and assigns `CareerDefID: modern.DefaultCareerIDForSector(fc.SectorID)` (`line 330`).
- `internal/domain/modern/education.go:588-607`: `DefaultCareerIDForSector` maps 7 sectors to fixed rung 1–2 entry roles (`junior_developer`, `junior_analyst`, `clinical_nurse`, `paralegal_specialist`, `field_technician`, `property_manager`, `junior_defense_analyst`) and all others to `"retail_associate"`. Because `ByKind(KindFirm)` is EntityID-sorted, nearly all adult children in the same city converge to the identical entry-level role at the identical firm.
- `internal/systems/social/npc_autonomy_v0212.go:210-226`: autonomous promotion increments `car.Rung++` (up to 5) and `+8%` salary **without updating `car.CareerDefID`**, so promoted Rung 5 adult children still render as `"Junior Developer"` or `"Retail Associate"` in `QueryFamilyTree` (`internal/sim/queries_v0212.go:177`) and `QuerySocial` (`internal/sim/queries.go:1616`).

### 1.4 Missing Pet Custody / Inheritance on `CmdPassToHeir`
- Pets reside on `HealthComponent.Pets []PetRecord` (`internal/domain/modern/health.go:115-139`), not as `KindItem` entities linked via `RelOwns`.
- `passToHeirHandler.Execute` (`internal/sim/commands_social.go:1910-2646`) transfers cash, `RelOwns` assets, `Foundation`, `AngelInvestments`, `LPFundCommitments`, `OffshoreBalanceUSD`, `DynastyLineage`, and `CompSyndicate`, but **never reads `CompHealth` on `p.FromID` and never transfers `Pets`**.
- On predecessor death, `internal/systems/health/system.go:40` skips `!ent.Alive`, causing living pets to disappear silently with zero handover or mourning. On living retirement transfer, pets remain stranded on the retired NPC entity.

### 1.5 Shallow Elder Aging (`65+`) & Caregiving
- **No progressive autonomy/cognitive/mobility model:** `internal/domain/modern/health.go:133-161` tracks only trauma-acquired `AcquiredMobilityImpaired bool` and congenital `CongLame`. `internal/systems/health/system.go:582-606` applies only flat post-45 `MonthlyAgingHealthWear` and Gompertz-Makeham mortality, with no age `65+/75+/85+` mobility or cognitive autonomy tiers and no personal elder-care system for an aging protagonist.
- **Global, parent-blind caregiving scalar:**
  - `PersonComponent.ParentCareMode` (`internal/domain/modern/components.go:874`) is a single global string (`none` | `family_hands_on` | `assisted_facility` | `sibling_split` in `internal/domain/modern/milestones_v0211.go:109-183`), not per-parent, lacks an `in_home_aide` tier, and is only cycled sequentially via Actions Hub (`internal/sim/queries_actions.go:1672-1709`).
  - Triggered by a single one-shot prompt `StoryletSandwichCaregiving` (`internal/systems/household/system.go:2233-2254`) when any living parent hits age `>= 74` (`elderlyLivingParentID`, `line 2283`).
  - `household/system.go:923, 1196, 1475-1499` applies BW (`8/2/4`), stress (`+1.5/-1.5/-0.5`), and monthly cost (`38%`/`18%` median wage) **exclusively to the active actor**, exerting **zero effect** on the aging parent's own health wear, mortality risk, autonomy, or `RelParent` relationship strength.
  - Only **one** parent-care storylet exists (`packs/modern-2026/storylets.yaml:3133-3162`, `senior_parent_care_check`).
  - **Zero reciprocal elder care:** When the active actor reaches `65+`, adult children never offer hands-on care, co-residence, or cost-sharing regardless of relationship strength or wealth.

### 1.6 Literary Chronicle & Dynasty Saga Exact Verified Counts
| Metric | Verified `v1.0.0` Count | Exact Source Citation |
|---|---|---|
| Total `modern.chron.*` keys in `en.yaml` & `ru.yaml` | **521** (EN/RU parity) | `packs/modern-2026/locale/{en,ru}.yaml` |
| Classified keys in `beatRules` | **236** (`33` Tier0, `35` Tier1, `111` Tier2, `57` Tier3; **203** non-Tier0) | `internal/chronicle/beats.go:17-261` |
| **Unclassified `modern.chron.*` keys** | **285** (`521 - 236`) | Fall through `classifyBeat` (`beats.go:294-304`) to `Tier2Milestone` + `RenderFallback` raw log text (`prose.go:319-325`) unless dropped by `IsWorldNewsEntry`/`autopilot` (`beats.go:280`) |
| Total `chron.book.*` keys in `chronicle_{en,ru}.yaml` | **275** (`55` structural + `220` event-beat variants) | `packs/modern-2026/locale/chronicle_{en,ru}.yaml:1-608` |
| Unique event slugs with `chron.book.<slug>.v0` | **185** (`155` single-variant `v0` only; **30** multi-variant: `25` `v0..v1`, `5` `v0..v2`) | `chronicle_en.yaml:145-608` (`183` live + `2` legacy `divorced`/`child_born` per `v0195_parity_test.go:254`) |
| Classified non-Tier0 `beats.go` slugs missing `chron.book.<slug>.v0` | **18** (all `Tier1Routine`: `uni_exam_passed`, `exam_passed`, `exam_honors`, `night_school_enrolled`, `business_levers`, `business_trip_completed`, `license_passed`, `paper_published`, `patent_granted`, `loan_refinanced`, `credit_line_drawn`, `welfare_ended`, `ttc_started`, `ttc_paused`, `prenatal_prep`, `adoption_prep`, `parental_leave_started`, `parental_leave_ended`) | `beats.go:205-213, 217-218, 221-227` — single occurrences fall back to raw log text via `RenderFallback` |
| Missing `chron.book.agg.<group>.v0` templates | **2** referenced groups (`"crisis"`, `"legal"` at `beats.go:228-230, 253-256`) | `chronicle_en.yaml:110-143` defines 8 groups only (`study`, `career`, `finance`, `social`, `lifestyle`, `migration`, `legacy`, `health`) |
| Trait/wealth/strain-conditioned literary variants | **0** | `prose.go:189-195` selects uniformly via `rng.IntN(len(keys))` |
| Single-actor filter blocking Dynasty Saga | Hardcoded `entry.ActorID != input.Actor.ID` | `internal/chronicle/chapters.go:204-206`; `internal/sim/chronicle_bridge.go:58, 141-165` ignores `PersonComponent.DynastyLineage` (`components.go:897-911`) and never synthesizes adult-heir pre-history |
| Unused `VoiceFirstPerson` / `VoiceSecondPerson` | Implemented & tested in `chronicle`, **hardcoded to `VoiceThirdPerson`** in `sim`/`tui` | Implemented: `internal/chronicle/types.go:14-29`, `prose.go:41-46, 90-168`, `v0195_parity_test.go:207-245`. Hardcoded: `internal/sim/chronicle_bridge.go:168-169, 227-228`. Unexposed in `internal/tui/memoir.go:16-45, 61-66, 115-392` (also exports `"md"` only) |
| Stub `buildChapterHighlights` | Emits only static `Ages`, `Setting`, `Passages` count; unrendered in TUI & exports | `internal/chronicle/chapters.go:165, 609-628` ignores `JournalHistory` (`components.go:413-420, 702`); `memoir.go:202-231`, `export_md.go:80-92`, `export_html.go:48-65` never render `Highlights` |

---

## 2. Domain & Data Model Extensions

All new fields use `omitempty` JSON tags so `v1.0.0` snapshots deserialize with zero migration errors and deterministic default semantics. Package DAG remains strictly acyclic:
- `internal/domain/modern` imports `internal/kernel` only.
- `internal/chronicle` imports `internal/kernel` and `internal/i18n` only (never `internal/domain/modern`).
- `internal/systems/{social,household,health,events}` import `kernel`, `domain/modern`, `statsdb` only.

### 2.1 Active Parenting (`0–17`) & Organic Adult-Child Divergence

#### New Domain Types (`internal/domain/modern/parenting_v130.go`)
```go
const (
	ChildFocusBalanced         = "balanced"          // default zero-value normalization
	ChildFocusAcademics        = "academics"         // Analytical + Verbal bias
	ChildFocusSTEMCraft        = "stem_craft"        // Analytical + Practical bias
	ChildFocusArtsCulture      = "arts_culture"      // Aesthetic + Verbal bias
	ChildFocusAthletics        = "athletics"         // Kinesthetic + Health bias
	ChildFocusSocialLeadership = "social_leadership" // Empathic + Strategic bias
	ChildFocusPracticalTrade   = "practical_trade"   // Practical + Kinesthetic bias
)

const (
	ExtraRoboticsCoding = "robotics_coding" // Analytical/Practical
	ExtraMusicArts      = "music_arts"      // Aesthetic/Verbal
	ExtraYouthSports    = "youth_sports"    // Kinesthetic/Health
	ExtraDebateModelUN  = "debate_mun"      // Verbal/Strategic
	ExtraCommunityScout = "community_scout" // Empathic/Practical
	ExtraLanguageClub   = "language_club"   // Verbal/Cosmopolitan
)

const (
	CrossroadsUndecided  = ""
	CrossroadsUniPrep    = "uni_prep"
	CrossroadsTradeApp   = "apprenticeship"
	CrossroadsGapYear    = "gap_year"
	CrossroadsWorkforce  = "workforce_entry"
)

const (
	ParentMentorHomework    = "homework_tutor"   // +Edu, probes Analytical/Verbal
	ParentMentorHobbyCraft  = "shared_hobby"     // +Trust, probes Aesthetic/Practical/Kinesthetic
	ParentMentorLifeCounsel = "life_counsel"     // -Child stress/rebellion, probes Empathic/Strategic
	ParentMentorFamilyTrip  = "weekend_outing"   // +Trust, -Parent stress, broad bond
)

// ChildDevState tracks active developmental choices, extracurriculars, and parental engagement
// for a minor child (ages 0-17). Persisted on the child's PersonComponent with omitempty.
type ChildDevState struct {
	Focus                string        `json:"focus,omitempty"`                   // ChildFocus*
	Extracurriculars     []string      `json:"extracurriculars,omitempty"`        // sorted, max 2 Extra* IDs
	ParentInvolvement    float64       `json:"parent_involvement,omitempty"`      // 0..100 EMA updated monthly
	LastMentoredTick     kernel.Tick   `json:"last_mentored_tick,omitempty"`      // cooldown: 3 ticks per child
	MentorSessionsCount  int           `json:"mentor_sessions_count,omitempty"`   // cumulative mentoring beats
	SecondaryTrackChosen bool          `json:"secondary_track_chosen,omitempty"`  // true once Age 12 prompt resolved
	CrossroadsChoice     string        `json:"crossroads_choice,omitempty"`       // Age 16-17 Crossroads*
	CrossroadsPrompted   bool          `json:"crossroads_prompted,omitempty"`
	CoFundUniMode        string        `json:"cofund_uni_mode,omitempty"`         // "none" | "partial" | "full"
	CoFundCapLocal       kernel.Amount `json:"cofund_cap_local,omitempty"`        // optional tuition contribution cap
}
```
Attach to `PersonComponent` (`internal/domain/modern/components.go` after `ChildSchoolPlan`):
```go
	ChildDev *ChildDevState `json:"child_dev,omitempty"`
```

#### Behavioral Mechanics & `v1.2.0` `LatentAptitudes` Integration
1. **Minor Relationship Lifecycle (`internal/systems/social/system.go:176-180`):**
   - Replace the blanket `if childPC.AgeYears < 18 { continue }` skip with active minor bond dynamics:
     - Monthly `ParentInvolvement` EMA (`0..100`, initialized to `55` on legacy saves if `ChildDev == nil`):
       - Baseline `+1.2/mo` if `ChildCareTier == "family"` or parent has `FreeBandwidth >= 15`, `+0.6/mo` for `"nanny"`, `+0.3/mo` for `"daycare"`, `-1.0/mo` if parent is incarcerated or living in a different city (`pc.ResidenceCityID != childPC.ResidenceCityID`) without `ParentMentorLifeCounsel` within 6 months.
       - Active `CmdMentorChild` adds `+12` to `ParentInvolvement`, `+6..+10` to `RelChild.Strength` (and symmetric `RelParent.Strength`), `-3` parent stress, costs `4` BW for 1 tick (3-tick per-child cooldown).
     - `RelChild.Strength` for minors drifts gently (`+0.35/mo` when `ParentInvolvement >= 60`; `-0.45/mo` when `< 30` and age `>= 6`), never dropping below `25` solely from passive play unless incarcerated/estranged.
2. **Fog-of-Discovery Integration with `v1.2.0` `LatentAptitudes`:**
   - Every `CmdMentorChild` and every 6 months of an active `Extracurricular` runs a deterministic discovery check (`SplitRNG(seed, "parenting.aptitude_probe", child.ID, tick)`) against the 2 primary `LatentAptitudes` axes mapped to that `Focus`/`Extracurricular`/`MentorKind` (`Undiscovered -> Hinted -> Observed` on the child's `LatentAptitudes` component; if `v1.2.0` `LatentAptitudes` is not yet populated on a `v1.0.0` save, gracefully fall back to `childPC.Innate` scores without error).
   - **Fog-of-Birth Parental Chronicle (`internal/systems/household/system.go:2004`):** Extend congenital reveal emission so if `isActiveChild(ws, ent.ID)` is true, a `modern.chron.child_trait_revealed` entry is emitted for `ws.ActiveActorID` informing the parent.
   - **Extracurricular Monthly Upkeep (SFC-Conserved):** Each active extracurricular creates a `PriorityDiscretionary`, `OnDefault: DefaultCancel` contract `child_extra:<childID>:<extraID>` paying `0.025 * city.MedianFormalWage` (scaled by `cpiIndex`, clamped `>= 100` minor units) from parent to `CountryComponent.HouseholdPoolID`. Max 2 extracurriculars per child; each grants `+0.08` monthly education/skill accrual and `+0.6/mo` `ParentInvolvement`, plus `2` parent BW per active extracurricular (shuttle/coordination load; waived if `ChildCareTier == "nanny"`).
3. **Age 12 Secondary Track & Age 16–17 Teenage Crossroads Interrupts (`internal/systems/household/system.go`):**
   - **Age 12 (`household/system.go:2061-2098`):** When `isActiveChild` turns 12 and `!ChildDev.SecondaryTrackChosen`, queue a non-fatal decision interrupt `child_secondary_track:<childID>` letting the parent advise `academic`, `vocational`, or `arts_stem` (showing observed/hinted aptitudes and school plan). If Autopilot is armed or player chooses `"Let child decide"`, deterministically pick via weighted child `LatentAptitudes` + `Innate` (`SplitRNG(seed, "parenting.age12_track", child.ID, tick)`).
   - **Age 16–17 Teenage Crossroads:** At Age 16 month 6 (or Age 17 month 0 for late-loaded saves), queue interrupt `child_teen_crossroads:<childID>` choosing counsel (`uni_prep` with `CoFundUniMode`: `none`/`partial`/`full`, `apprenticeship`, `gap_year`, or `workforce_entry`). Child compliance probability depends on `RelChild.Strength` (`>= 70`: 90%; `45–69`: 65%; `< 45`: 35% — low-trust teens assert their own aptitude-driven preference, emitting `modern.chron.child_crossroads_chosen`).
4. **Organic Adult-Child University & Career Divergence (`18+`):**
   - **Age 18 University Admission (`household/system.go:2106-2144`):**
     - Instead of rolling a flat binary `DegreeBachelors` with empty major, compute admission tier (`top_national`, `standard_public`, `private_selective`, or vocational/workforce) from `childPC.Education`, `ChildSchoolPlan`, `SecondaryTrack`, `ChildDev.CrossroadsChoice`, and `CoFundUniMode`.
     - If `CoFundUniMode != "none"` and parent has funds, execute an SFC-conserved tuition transfer from parent to `CountryComponent.TreasuryID`/`HouseholdPoolID` (`modern.chron.child_uni_cofunded`).
     - Select `EnrolledMajor` (`stem`, `finance_econ`, `medicine`, `law`, `arts_humanities`, `engineering`, `public_policy`) deterministically by scoring each major against `child.LatentAptitudes` (weight `0.55`, or `childPC.Innate` fallback), `ChildDev.Focus` + `Extracurriculars` (`0.30`), and `SplitRNG(seed, "parenting.major_pick", child.ID, tick)` noise (`0.15`).
   - **Adult Child Career Placement (`internal/systems/social/system.go:305-344`):**
     - Replace the first-firm `break` loop with `selectAdultChildCareer(ws, reg, childEnt, childPC, rng)`:
       1. Score all `CareerDef` tracks in `ctx.Catalog` matching `childPC.EarnedDegrees` / `EnrolledMajor` / `SecondaryTrack` / `LatentAptitudes` / `Innate` (filtering out tracks blocked by `BlocksCongenitalTraits` or missing required degree/license).
       2. Deterministically pick from the top-3 scored tracks via softmax over `SplitRNG(seed, "social.child_career_track", childEnt.ID, tick)`.
       3. Select an alive `KindFirm` in `childPC.ResidenceCityID` matching that track's `SectorID` (deterministic sorted selection; fallback to city sector pool only if no matching firm exists).
       4. Set `CareerDefID` to the matched track's entry `CareerDef.ID` (rung 1 or rung 2 if graduated from selective university), NEVER collapsing all children onto `"retail_associate"` or the city's ID-first firm.
   - **Autonomous Promotion Title Advancement (`internal/systems/social/npc_autonomy_v0212.go:210-226`):**
     - When `car.Rung` increments (`Rung < 5`), resolve the next rung's `CareerDef.ID` in the same `TrackID` via `modern.NextCareerRungDef(ctx.Catalog, car.CareerDefID, car.Rung+1)` and update `car.CareerDefID` alongside `car.Rung` and `car.MonthlySalary`. Displays accurate titles (`Senior Engineer`, `Attending Physician`, `VP Finance`) in `FamilyTreeModal` and `[3] People`.

---

### 2.2 Elder Care & Aging Depth (`65+`) + Pet Custody / Inheritance

#### New Domain Types (`internal/domain/modern/elder_care_v130.go`)
1. **Clinical Autonomy State on `HealthComponent` (`internal/domain/modern/health.go`):**
```go
const (
	MobilityIndependent = 0 // full ADL mobility
	MobilityAssisted    = 1 // cane/walker/transit assist; -10% max BW, +0.15 stress/mo if unsupported
	MobilityHomebound   = 2 // requires daily aide or facility; -25% max BW, blocks travel/physical jobs

	CognitiveSharp      = 0 // intact executive function
	CognitiveMild       = 1 // mild decline; -15% investment/business edge unless GM/wealth manager
	CognitiveMemoryCare = 2 // requires supervised care; blocks solo high-stakes contracts without POA/aide
)

const (
	CareNeedNone      = "none"
	CareNeedLight     = "light_support"    // Mobility>=1 or Cognitive>=1
	CareNeedDaily     = "daily_assistance" // Mobility==1 && Cognitive==1, or either ==2
	CareNeedFullTime  = "full_time_care"   // Mobility==2 && Cognitive==2
)

type ElderAutonomyState struct {
	MobilityTier       int         `json:"mobility_tier,omitempty"`        // 0..2
	CognitiveTier      int         `json:"cognitive_tier,omitempty"`       // 0..2
	LastAssessedTick   kernel.Tick `json:"last_assessed_tick,omitempty"`
	PhysioActive       bool        `json:"physio_active,omitempty"`        // ongoing PT/cognitive rehab
	ActiveCareQuality  float64     `json:"active_care_quality,omitempty"`  // 0.0..1.0 computed each tick from care plan
}
```
Attach `ElderAutonomy *ElderAutonomyState` (`json:"elder_autonomy,omitempty"`) to `HealthComponent` (`internal/domain/modern/health.go`).

2. **Per-Parent Care Map & Protagonist Self-Care on `PersonComponent` (`internal/domain/modern/components.go`):**
```go
const (
	ParentCareInHomeAide = "in_home_aide" // new tier alongside none, family_hands_on, sibling_split, assisted_facility

	SelfElderCareIndependent = "independent"
	SelfElderCareInHomeAide  = "in_home_aide"
	SelfElderCareAssisted    = "assisted_living"
	SelfElderCareFamilyHome  = "family_co_residence" // reciprocal care hosted by adult child
)

type ParentCarePlan struct {
	ParentID        kernel.EntityID `json:"parent_id"`
	Mode            string          `json:"mode"`                       // none | family_hands_on | sibling_split | in_home_aide | assisted_facility
	SinceTick       kernel.Tick     `json:"since_tick,omitempty"`
	MonthlyCostHint kernel.Amount   `json:"monthly_cost_hint,omitempty"`
}

type ReciprocalCareOffer struct {
	ChildID         kernel.EntityID `json:"child_id"`
	Mode            string          `json:"mode"`                       // "family_co_residence" | "cost_share_aide" | "cost_share_facility"
	CostSharePct    int             `json:"cost_share_pct,omitempty"`   // 0..60% paid by adult child (SFC-conserved)
	OfferedAtTick   kernel.Tick     `json:"offered_at_tick,omitempty"`
	Accepted        bool            `json:"accepted,omitempty"`
}
```
Attach to `PersonComponent`:
```go
	ParentCarePlans    []ParentCarePlan     `json:"parent_care_plans,omitempty"`    // sorted by ParentID (deterministic slice, not map!)
	SelfElderCareMode  string               `json:"self_elder_care_mode,omitempty"` // SelfElderCare*
	ReciprocalCare     *ReciprocalCareOffer `json:"reciprocal_care,omitempty"`      // active adult-child support when actor >= 65
```
*Design Note:* Storing `ParentCarePlans` as a **ParentID-sorted slice** instead of a Go `map` guarantees deterministic JSON serialization and zero map-iteration risk. Legacy `v1.0.0` saves with non-empty `ParentCareMode` (`!= ""`, `!= "none"`) and empty `ParentCarePlans` are transparently mapped at runtime to all living `RelParent` entities with `AgeYears >= 74` (and `ParentCareMode` remains populated as a read-only summary string for legacy compatibility).

#### Geriatric Progression & Bidirectional Care Math
- **Annual Autonomy Assessment (`internal/systems/health/system.go`):** For every alive `KindPerson` with `AgeYears >= 65` (active actor, `RelParent`, `RelSpouse`), run an annual birthday check (`SplitRNG(seed, "health.elder_autonomy", ent.ID, tick)`):
  - Base annual hazard for +1 `MobilityTier`: `0.012` (ages 65–74), `0.035` (75–84), `0.085` (85+).
  - Base annual hazard for +1 `CognitiveTier`: `0.008` (65–74), `0.028` (75–84), `0.075` (85+).
  - Multipliers: `Health < 55` (`×1.6`), uncontrolled chronic condition (`×1.45`), active `PhysioActive` / fitness hobby (`×0.65`), `ActiveCareQuality >= 0.7` (`×0.60`), prior biotech longevity therapy (`×0.75`).
  - Mild tiers (`MobilityAssisted`, `CognitiveMild`) have a small recovery/stabilization chance (`0.08/yr`) when `PhysioActive && Health >= 70`.
- **Per-Parent Care Effects (`internal/systems/household/system.go` & `health/system.go`):**

| Care Mode (`ParentCarePlan.Mode`) | Cost (% City Median Wage, SFC -> `HouseholdPoolID`) | Caregiver BW | Caregiver Stress/mo | Parent `ActiveCareQuality` | Parent Health Wear Mult | Parent Mortality Hazard Mult | `RelParent` Trust/mo |
|---|---:|---:|---:|---:|---:|---:|---:|
| `none` | `0%` | `0` | `+0.4` if parent `CareNeed != none` (guilt) | `0.10` | `1.20×` (if `CareNeed >= daily`) | `1.18×` | `-0.35` if `CareNeed != none` |
| `family_hands_on` | `0%` | `10` (`14` if `full_time`) | `+1.4` (`+2.2` if `full_time`) | `0.70` | `0.78×` | `0.86×` | `+0.55` |
| `sibling_split` (requires living sibling) | `16%` | `4` | `-0.3` | `0.75` | `0.76×` | `0.84×` | `+0.35` |
| `in_home_aide` | `26%` | `3` | `-0.8` | `0.85` | `0.70×` | `0.80×` | `+0.40` |
| `assisted_facility` | `40%` (`48%` if `memory_care`) | `2` | `-1.3` | `0.95` | `0.62×` | `0.74×` | `+0.25` |

  - **Same-City Requirement:** `family_hands_on` requires `actor.ResidenceCityID == parent.ResidenceCityID`; cross-city caregivers must select `in_home_aide`, `assisted_facility`, or `sibling_split` (if a sibling lives in the parent's city).
  - **Graceful Shortfall Fallback:** If an SFC transfer for `assisted_facility` / `in_home_aide` / `sibling_split` fails due to insufficient cash, automatically downgrade to `family_hands_on` (if same city) or `none` (if cross-city) and emit `modern.chron.parent_care_shortfall`.
- **Self Elder Care (`65+`) & Reciprocal Adult-Child Caregiving:**
  - Once active actor reaches `AgeYears >= 65` with `CareNeedTier != CareNeedNone` (or proactively at `Age >= 70`), `CmdSetSelfElderCare` lets the player choose `independent`, `in_home_aide` (`26%` median wage), `assisted_living` (`40%` median wage, replaces housing rent contract cleanly), or `family_co_residence` (requires accepted `ReciprocalCareOffer`).
  - **Reciprocal Offer Trigger (`internal/systems/social/npc_autonomy_v0212.go`):** When active actor has `AgeYears >= 68` and `CareNeedTier != CareNeedNone` (or `Health < 55`), evaluate living adult children (`Age >= 25`, `RelChild.Strength >= 60`, sorted by descending Strength then EntityID). The highest-affinity eligible child queues interrupt `elder_reciprocal_care_offer`:
    - If `RelChild.Strength >= 75` and child lives in same city: offers `family_co_residence` (`0` housing cost, `ActiveCareQuality = 0.80`, `+0.4` monthly bond).
    - Else if child cash > `6 × monthlyAideCost`: offers `cost_share_aide` or `cost_share_facility` covering `30%–50%` of monthly fees via real SFC ledger transfer from child's account to `HouseholdPoolID` (falling back cleanly if child balance drops below threshold).

#### Pet Custody & Inheritance on `CmdPassToHeir`
- Extend `modern.EstateWill` (`internal/domain/modern/components.go` / `wealth_family.go`) and `PassToHeirPayload` (`internal/sim/commands_social.go:1775`):
```go
const (
	PetCustodyTransferHeir = "transfer_to_heir" // default
	PetCustodyRehome       = "rehome_shelter"
	PetCustodyStayRetiree  = "keep_with_retiree" // valid only when predecessor is alive (retirement handover)
)
```
Add `PetCustodyPolicy string` (`json:"pet_custody_policy,omitempty"`) to `EstateWill` and `PetCustodyOverride string` (`json:"pet_custody_override,omitempty"`) to `PassToHeirPayload`.
- In `passToHeirHandler.Execute` (`internal/sim/commands_social.go:1910-2646`):
  1. Read `fromHC, okH, _ := kernel.GetComponent[modern.HealthComponent](fromEnt, e.Components, modern.CompHealth)` and iterate living `fromHC.Pets`.
  2. Determine policy: `PetCustodyOverride` > `fromPC.Will.PetCustodyPolicy` > `PetCustodyTransferHeir`.
  3. **`transfer_to_heir`**: Append each living `PetRecord` onto `heirHC.Pets` (up to cap `maxPets = 4`; excess deterministically rehomed), clamping `Bond` to `max(35, pet.Bond - 15)` on death succession (or preserving `pet.Bond` on living retirement), clearing `fromHC.Pets`, recreating monthly pet upkeep contracts on `heir.ID`, and emitting `modern.chron.pet_inherited` (`{PetName, Species, FromName, Count}`).
  4. **`rehome_shelter`**: Clear `fromHC.Pets`, cancel pet upkeep contracts, emit `modern.chron.pet_rehomed`.
  5. **`keep_with_retiree`** (only when `fromEnt.Alive`): retain `fromHC.Pets` on the retired predecessor; `health/system.go` continues aging their pets naturally.

---

### 2.3 Literary Memoir v2 & Multi-Generational Dynasty Saga

#### A. Complete Beat Classification (`internal/chronicle/beats.go`)
Audit and classify all **285** previously unclassified `modern.chron.*` keys plus **14** new `v1.3.0` keys (`535` total):
- **New `Tier0Noise` additions (~98 keys):** macro/world ticks (`policy_rate`, `redenom`, `country_promoted`, `tech_wave_phase`, `macro_shock_started/ended`), UI/status toggles (`autopilot_*`, `job_search_*`, `dating_match_new`, `dating_ghosted`, `side_hustle_changed/stopped`, `policy_enrolled/canceled/grace`, `lang_course_started/stopped`, `residency_pr_eligible/nat_eligible`, `switched_actor`, `opportunity`, `storylet`, `screening_clear`, `catfish_chance`, `conscription_tier3_registered`).
- **New `Tier1Routine` additions (~65 keys):** mapped into existing + 4 new `aggGroup`s (`"crisis"`, `"legal"`, `"parenting"`, `"elder"`), e.g., `social_action`, `network_give`, `new_friend`, `organic_contact`, `romance_date_night`, `romance_shared_trip`, `hobby_started/upgraded/dropped`, `interview_passed/failed/declined`, `offer_negotiated_win/hold`, `license_failed/recertified`, `paper_rejected`, `patent_rejected`, `therapy_started/stopped/paused_funds`, `vacation`, `housing_changed`, `item_trade`, `rsu_vested`, `tax_retainer_resolved`, `student_loan_started`, `icl_activated`, `scholarship_stipend`, `child_mentored`, `child_focus_changed`, `child_extra_enrolled`.
- **New `Tier2Milestone` additions (~92 keys):** `child_school_enrolled`, `child_school_missed`, `child_school_plan`, `child_uni_admitted`, `child_uni_dropped_out`, `child_uni_cofunded`, `child_crossroads_chosen`, `child_trait_revealed`, `parent_care_shortfall`, `self_elder_care_changed`, `elder_autonomy_shift`, `elder_reciprocal_care`, `pet_inherited`, `pet_rehomed`, `talent_discovered`, `earned_trait`, `trait_gained`, `burnout_recovered`, `stress_break`, `romance_started`, `romance_exclusive`, `romance_cohabit`, `romance_breakup`, `romance_rekindled`, `spouse_separated`, `spouse_reconciled`, `counseling_started`, `prenup_drafted`, `dispute_resolved`, `affair_started/confessed/exposed_split`, `open_rel_agreed`, `poly_partner_added`, `pregnancy_conceived`, `pregnancy_confirmed`, `ttc_conceived`, `ivf_started/success/failed`, `surrogacy_started`, `adoption_started/homestudy_passed`, `delivery_complication`, `acute_onset/recovered`, `injury_onset/recovered`, `screening_diagnosed`, `therapy_remission`, `sabbatical_started/ended`, `medical_leave_started/ended`, `habit_started/escalated/quit_started/relapsed/rehab_started`, `degree_parent_funded`, `scholarship_awarded`, `trust_revealed/unlocked`, `study_abroad_enrolled`, `post_study_work_granted`, `family_relocated_together`, `spouse_host_job_found`, `visa_granted/denied`, `lang_milestone`, `apprenticeship_started/graduated`, `minor_guardian_assigned`, `term_life_payout`, `business_heir_assigned`, `biz_profit_milestone`, `crime_success/botched`, `bail_posted`, `offshore_deposit/repatriate`, `tax_audit/settled`.
- **New `Tier3TurningPoint` additions (~30 keys):** `bankruptcy`, `laid_off`, `uni_dropped_out`, `youth_expelled`, `pro_athlete_aging_cut`, `citizenship_renounced`, `asylum_denied`, `conscription_evaded`, `conscription_arrest_border/domestic`, `sovereign_haircut`, `emergency_outreach_rescue`, `trial_acquitted`, `civic_vacated`, `civic_illicit_taken`, `civic_reshuffle_purged`, `custody_sole_transferred`, `divorce_custody_order`, `affair_exposed_split`, `global_operator_earned`, `whv_cosmopolitan_earned`.
- **Result:** **0 unclassified live personal `modern.chron.*` keys** (enforced by unit test).

#### B. Literary `chron.book.*` Template Expansion & Conditioned Variant Selection
- **Fill all missing base templates (`chronicle_{en,ru}.yaml`):**
  1. Add `chron.book.<slug>.v0` for all **18** classified `Tier1Routine` slugs currently missing templates (`beats.go:205-213, 217-218, 221-227`).
  2. Add `chron.book.agg.{crisis,legal,parenting,elder}.v0` (pluralized `one`/`other` in EN; `one`/`few`/`many`/`other` in RU via `i18n.PluralForm`).
  3. Add `chron.book.<slug>.v0` (and `v1` for all `Tier3TurningPoint` + parenting/elder-care milestones) for every newly classified non-Tier0 key in both EN and RU.
- **Conditioned Variant Selection (`internal/chronicle/prose.go:175-196`):**
  Extend `proseRenderer.pickVariant` to accept a deterministic `NarrativeContext` snapshot for the event's tick:
  ```go
  type NarrativeContext struct {
      Traits     []string // sorted active trait IDs
      WealthTier string   // "distressed" (<$5k) | "modest" (<$100k) | "affluent" (<$1M) | "ultra" (>=$1M)
      StrainBand string   // "calm" (<35) | "strained" (35..69) | "burnout" (>=70)
  }
  ```
  - Resolution order (strictly deterministic via `SplitRNG(seed, "chronicle.book:"+domainKey, actorID, tick)`):
    1. Check conditioned candidate pools present in catalog for the slug:
       - `chron.book.<slug>.strain_<band>.v<0..3>` (when `StrainBand == "burnout"` or `"calm"`)
       - `chron.book.<slug>.wealth_<tier>.v<0..3>` (when `WealthTier == "distressed"` or `"ultra"`)
       - `chron.book.<slug>.trait_<id>.v<0..3>` (sorted trait match, e.g., `ambitious`, `frugal`, `stoic`, `family_oriented`, `rebellious`)
    2. If one or more conditioned keys exist, blend them into a prioritized pool (`75%` deterministic weight to conditioned pool, `25%` to base pool to preserve variety across repeats).
    3. Otherwise fall back cleanly to `chron.book.<slug>.v<0..7>`.
  - Ship **>= 60** conditioned literary variants across high-frequency turning points (`hired`, `promoted`, `layoff_severance`, `married`, `divorced_settlement`, `child_born_marital`, `child_born_solo`, `business_started`, `relocated`, `retired`, `death`, `parent_care_changed`, `child_crossroads_chosen`, `elder_reciprocal_care`) in both EN and RU, with full 1st/2nd/3rd person grammatical transformation support.

#### C. Real `buildChapterHighlights` Metric Deltas
- Keep `internal/chronicle` decoupled from `internal/domain/modern` by defining a lightweight struct in `internal/chronicle/types.go`:
  ```go
  type JournalSnapshot struct {
      Tick      kernel.Tick
      AgeYears  int
      Health    float64
      Stress    float64
      Education float64
      CashUSD   kernel.Amount
  }
  ```
- Populate `BuildInput.Journal []JournalSnapshot` directly from `pc.JournalHistory` (`internal/domain/modern/components.go:413-420, 702`) in `internal/sim/chronicle_bridge.go`.
- Replace stub `buildChapterHighlights` (`internal/chronicle/chapters.go:609-628`) with real chapter boundary computations between the nearest `JournalSnapshot` at `StartTick` and `EndTick`:
  1. `Net Worth / Liquid Δ` (formatted signed currency delta, e.g., `+$142.5K` / `-18.4K $`, using `FormatAmountFn` callback on `BuildInput` so display currency matches HUD settings).
  2. `Health Δ` (e.g., `88 -> 79 (-9)` when `|Δ| >= 2`).
  3. `Education Δ` (e.g., `42 -> 76 (+34)` when `Δ >= 2`).
  4. `Peak Stress` / `Stress Δ` (e.g., `Peak 74 · End 41`).
  5. `Milestones` (count of Tier 2 + Tier 3 events in chapter, e.g., `4 milestones`).
  6. Retain `Setting` (`chapterCity`) when city changed or in first chapter.
- Render `ch.Highlights` as a compact styled badge bar beneath each chapter header in `internal/tui/memoir.go`, as a Markdown metadata table/blockquote in `internal/chronicle/export_md.go:80-92`, and as a `<dl class="highlights">` strip in `internal/chronicle/export_html.go:48-65`.

#### D. Multi-Generational Dynasty Saga & Heir Pre-History Synthesis
- **New `chronicle` Types (`internal/chronicle/types.go`):**
  ```go
  type MemoirScope string
  const (
      ScopeCurrentLife  MemoirScope = "current_life"
      ScopeDynastySaga  MemoirScope = "dynasty_saga"
  )

  type DynastyMemberInput struct {
      Generation     int
      Actor          ActorProfile
      Entries        []kernel.ChronicleEntry
      Journal        []JournalSnapshot
      PreSuccession  *HeirPreHistoryProfile // non-nil for Generation >= 2
      InheritedFrom  string                 // predecessor FullName
      SuccessionTick kernel.Tick            // tick when control passed to this heir
  }

  type HeirPreHistoryProfile struct {
      BirthYear          int
      SuccessionAge      int
      BirthCity          string
      SchoolPlan         string // localized text
      SecondaryTrack     string // localized text
      DevFocus           string // localized text
      EarnedDegrees      []string
      InitialRole        string
      SpouseName         string
      ChildrenNames      []string
      ParentMentions     []kernel.ChronicleEntry // predecessor chronicle entries referencing this heir
  }
  ```
- Extend `Chapter` (`internal/chronicle/types.go`) with `omitempty` fields:
  ```go
  Generation   int    `json:"generation,omitempty"`
  ActorName    string `json:"actor_name,omitempty"`
  IsPreHistory bool   `json:"is_pre_history,omitempty"`
  ```
- Extend `LifeBook` with `Scope MemoirScope` (`json:"scope,omitempty"`) and `Generations int` (`json:"generations,omitempty"`).
- **Heir Pre-History Synthesizer (`internal/chronicle/dynasty.go`):**
  - When `Generation >= 2` and `PreSuccession != nil && PreSuccession.SuccessionAge > 0`:
    - Synthesize a dedicated `"Chapter I — Before the Mantle (Ages 0–A)"` (`IsPreHistory: true`) before the heir's playable chapters by combining:
      1. Birthplace & upbringing summary (`chron.book.prehistory.upbringing.v0..v1`, incorporating `SchoolPlan`, `DevFocus`, `SecondaryTrack`).
      2. Extracted predecessor chronicle beats mentioning the heir's `FullName`/`FirstName` or `EntityID` (e.g., `child_school_plan`, `child_uni_admitted`, `child_crossroads_chosen`, `npc_married`, `npc_child_born`), rendered smoothly in the active `VoiceMode`.
      3. Pre-succession adulthood recap (`chron.book.prehistory.adulthood.v0..v1`: `EarnedDegrees`, `InitialRole`, `SpouseName`, `ChildrenNames`) concluding with the torch-passing bridge (`chron.book.prehistory.mantle.v0`).
- **Dynasty Aggregator (`chronicle.BuildDynastySaga`):**
  - Iterates `DynastyMembers` in ascending `Generation` (`1..N`), runs `Build()` for each generation using that generation's own `ActorProfile`, `Entries` (merged from `TimelineStore.QueryActorChronicle` + live `ws.Chronicle` in `chronicle_bridge.go` for every `AncestorRecord.EntityID` in `pc.DynastyLineage`), and `Journal`, numbers chapters sequentially across generations with `Generation` & `ActorName` metadata, and inserts generational epigraph bridges between generations.
  - Works seamlessly for `v1.0.0` multi-generation saves: for ancestors whose `EntityID` no longer has live `JournalHistory`, falls back cleanly to `AncestorRecord` summary facts (`FullName`, `DeathAge`, `PeakRole`, `FinalNetWorthUSD`, `BirthCity`, `DeathCity`) via `chron.book.ancestor.summary.v0`.
- **Voice & Scope Plumbing (`internal/sim/chronicle_bridge.go`, `internal/config/config.go`):**
  - Add `MemoirVoice string` (`yaml:"memoir_voice,omitempty"`, `"third_person"` default | `"first_person"` | `"second_person"`) to `config.Config` (`internal/config/config.go:41-59`), normalized in `Config.Normalized()`.
  - Keep existing `QueryLifeBook(lang)` and `ExportBiography(lang, format)` signatures intact for backward compatibility; add:
    - `QueryLifeBookWithOptions(lang string, voice chronicle.VoiceMode, scope chronicle.MemoirScope) wire.LifeBookDTO`
    - `ExportBiographyWithOptions(lang, format string, voice chronicle.VoiceMode, scope chronicle.MemoirScope) ([]byte, string, error)`
  - Update `wire.LifeBookDTO` and `wire.LifeBookChapterDTO` (`internal/sim/wire/dto.go`) with `omitempty` `Scope`, `Generations`, `Generation`, `ActorName`, `IsPreHistory`.

---

## 3. Command, System & TUI Surface Map

### 3.1 Commands & Two-Phase Payloads (`internal/sim/`)
All new commands follow two-phase `Plan(ctx, env)` -> `Execute(ctx, env)`, enforce `Ledger.VerifyConservation()`, have localized EN/RU titles in `internal/tui/humanCommandTitle`, and register in `Engine.registerBuiltinCommands()`.

| Command Constant | File | Payload Struct (JSON fields) | Validation & Effects |
|---|---|---|---|
| `CmdSetChildSchool` (upgraded) | `commands_education.go:1385` | `SetChildSchoolPayload{ChildID, Plan}` | Existing contract unchanged; now invoked per-child from `ParentingModal`, `[3] People` detail pane, `FamilyTreeModal`, and Actions Hub (which opens `ParentingModal` when `>= 2` minor children exist). |
| `CmdSetChildFocus` (new) | `commands_parenting_v130.go` | `SetChildFocusPayload{ChildID EntityID, Focus string}` | Validates alive `RelChild`, `AgeYears < 18`, valid `ChildFocus*`. Updates `childPC.ChildDev.Focus`; emits `modern.chron.child_focus_changed`. `0` cost, `0` BW. |
| `CmdToggleChildExtra` (new) | `commands_parenting_v130.go` | `ToggleChildExtraPayload{ChildID EntityID, ExtraID string, Enroll bool}` | Validates alive `RelChild`, `AgeYears 5..17`, max 2 active extras. Creates/cancels `child_extra:<childID>:<extraID>` (`PriorityDiscretionary`, SFC -> `HouseholdPoolID`, `0.025 × city.MedianFormalWage`). Emits `modern.chron.child_extra_enrolled` / `child_extra_dropped`. |
| `CmdMentorChild` (new) | `commands_parenting_v130.go` | `MentorChildPayload{ChildID EntityID, Kind string}` | Validates alive `RelChild`, `AgeYears 2..17`, cooldown `tick - LastMentoredTick >= 3`, actor `FreeBW >= 4`. Adds `+12` `ParentInvolvement`, `+6..10` `RelChild`/`RelParent` Strength, `-3` parent stress, probes 2 `LatentAptitudes` axes (`Undiscovered -> Hinted -> Observed`), emits `modern.chron.child_mentored`. |
| `CmdResolveChildMilestone` (new) | `commands_parenting_v130.go` | `ResolveChildMilestonePayload{ChildID EntityID, Milestone string, Choice string, CoFundMode string}` | Resolves Age 12 `child_secondary_track` (`academic`/`vocational`/`arts_stem`/`child_choice`) and Age 16–17 `child_teen_crossroads` (`uni_prep`/`apprenticeship`/`gap_year`/`workforce_entry` + `CoFundMode`: `none`/`partial`/`full`). |
| `CmdSetParentCare` (upgraded) | `commands_v0211.go:35` | `SetParentCarePayload{Mode string, ParentID EntityID}` (`ParentID` `omitempty`; `0` = apply to all elderly parents for legacy compat) | Adds `ParentCareInHomeAide` (`"in_home_aide"`). Writes per-parent entry into sorted `pc.ParentCarePlans`, enforces same-city check for `family_hands_on` and living-sibling check for `sibling_split`, updates summary `pc.ParentCareMode`. |
| `CmdSetSelfElderCare` (new) | `commands_elder_v130.go` | `SetSelfElderCarePayload{Mode string, TogglePhysio bool}` | Validates actor `AgeYears >= 65` (or `CareNeedTier != none`). Sets `pc.SelfElderCareMode` (`independent`/`in_home_aide`/`assisted_living`/`family_co_residence`) and/or toggles `hc.ElderAutonomy.PhysioActive` (`8%` median wage/mo SFC -> `HouseholdPoolID`). Emits `modern.chron.self_elder_care_changed`. |
| `CmdRespondReciprocalCare` (new) | `commands_elder_v130.go` | `RespondReciprocalCarePayload{ChildID EntityID, Accept bool}` | Accepts or declines an adult child's `ReciprocalCareOffer` (`family_co_residence` or `cost_share_*`), wiring SFC split-pay contract if accepted. Emits `modern.chron.elder_reciprocal_care`. |
| `CmdPassToHeir` (upgraded) | `commands_social.go:1775` | `PassToHeirPayload{HeirID EntityID, PetCustodyOverride string}` (`omitempty`) | Transfers living `HealthComponent.Pets` per custody policy (`transfer_to_heir` default), recreates pet upkeep contracts on heir, and records `PreSuccession` metadata for Dynasty Saga pre-history synthesis. |

### 3.2 System Execution Phases (`internal/sim/bootstrap.go:472-493`)
All hooks execute strictly within existing deterministic phases (no new system phase required):
1. **`kernel.PhasePlayer` — `social` (`internal/systems/social/`):**
   - `system.go`: minor child `ParentInvolvement` EMA & `RelChild`/`RelParent` bond tick; adult child `selectAdultChildCareer` replacing first-firm fallback.
   - `npc_autonomy_v0212.go`: advance `car.CareerDefID` on autonomous promotion; evaluate adult-child `ReciprocalCareOffer` when active actor `Age >= 68` and `CareNeed != none`.
2. **`kernel.PhasePlayer` — `household` (`internal/systems/household/system.go`):**
   - Apply `ChildDev` focus & extracurricular education/aptitude accrual for minors; emit `child_trait_revealed` to active parent; trigger Age 12 `child_secondary_track` and Age 16–17 `child_teen_crossroads` interrupts; execute Age 18 major-matched admission & co-funding transfer.
   - Deduct per-parent `ParentCarePlans` fees & actor `SelfElderCareMode` + `PhysioActive` fees (SFC -> `HouseholdPoolID`, split with `ReciprocalCare.ChildID` when active); apply caregiver BW/stress and write computed `ActiveCareQuality` onto target parent's/actor's `ElderAutonomy`.
3. **`kernel.PhasePlayer` — `health` (`internal/systems/health/system.go`):**
   - Annual birthday `ElderAutonomy` (`MobilityTier` / `CognitiveTier`) assessment for `Age >= 65`; apply `ActiveCareQuality` multipliers to monthly aging wear and Gompertz-Makeham mortality for both active actor and aging `RelParent`s.
4. **`kernel.PhaseEvents` — `events` (`internal/systems/events/system.go` + `internal/domain/modern/defs.go`):**
   - Add 3 `omitempty` storylet predicates to `StoryletDef` (`defs.go:211-214`):
     - `RequireMinorChild bool` (`yaml:"require_minor_child,omitempty"`)
     - `MinChildAge int` / `MaxChildAge int` (`omitempty`)
     - `MinElderCareNeed string` (`yaml:"min_elder_care_need,omitempty"`)
   - Ship **12** new QBN storylets in `packs/modern-2026/storylets.yaml`: 8 active parenting storylets across ages `3–17` (`parent_school_science_fair`, `parent_music_recital_or_overtime`, `parent_teen_curfew_trust`, `parent_bullying_counsel`, `parent_summer_camp_budget`, `parent_teen_first_job`, `parent_college_tour_debt`, `parent_sibling_rivalry`) and 4 elder-care/aging storylets (`elder_driving_keys_talk`, `elder_memory_clinic_visit`, `elder_downsize_family_home`, `elder_grandchild_mentorship`).
5. **`kernel.PhaseAccounting` — `accounting`:**
   - Unchanged; `Ledger.VerifyConservation()` validates every new SFC fee & split-pay flow automatically every tick.

### 3.3 Unified UI-Kit TUI Surface (`internal/tui/`)
All new and upgraded views use `internal/tui/widgets.go` primitives (`NewBorderlessTable`, `RenderMeter`, `RenderRailCard`, `RenderScrollablePane`, `ClampLine`, `TruncateTail`, `WrapStyledLines`), support `MinimizedModalKind` dock minimization (`[Tab]` in `model.go:102-135, 679-1016`), and preserve full Russian ЙЦУКЕН parity (`internal/tui/keymap.go`).

1. **New `ParentingModal` (`internal/tui/parenting_modal.go`, `MinimizedParenting`):**
   - **Entry points:** `[P]` from `[3] People` (when minor children exist), Actions Hub `people:parenting_hub` (replaces single-child `people:child_school` trap), and `[Enter]` on any minor child in `FamilyTreeModal` (`internal/tui/family_tree_modal.go`).
   - **Layout (responsive `80×24` & `120×36`):**
     - Left/Top child selector rail (`NewBorderlessTable`): lists **ALL** living minor children (`Name`, `Age`, `SchoolPlan`, `Focus`, `Involvement` meter, `Observed Aptitudes` chips). `[Up]/[Down]` selects child.
     - Right/Bottom per-child action pane (`RenderScrollablePane`):
       - `[S]` Cycle `ChildSchoolPlan` (`public`/`tutored`/`private`) for selected child (shows exact monthly cost & preview).
       - `[F]` Cycle `ChildDev.Focus` (7 tracks) for selected child.
       - `[X]` Toggle up to 2 `Extracurriculars` (shows cost, BW, mapped aptitude axes).
       - `[M]` Dispatch `CmdMentorChild` (cycle 4 mentoring modes with `[Left]/[Right]`, shows cooldown & aptitude discovery target).
       - `[T]` Jump to `EstateModal` Child Trust pre-selected for this child.
2. **New `ElderCareModal` (`internal/tui/elder_care_modal.go`, `MinimizedElderCare`):**
   - **Entry points:** `[C]` from `[3] People` (when living parents `>= 65` or actor `>= 65`), Actions Hub `people:elder_care_hub` (replaces flat sequential `CmdSetParentCare` cycling), and `[Enter]` on an aging parent in `FamilyTreeModal`.
   - **Two sections (tabbed at `80×24`, split-pane at `120×36`):**
     - **Aging Parents:** Per-parent rows (`Name`, `Age`, `City/Same-City`, `Mobility` & `Cognitive` tiers, `CareNeed` badge, current `Mode`, `Care Quality` meter, monthly cost). `[Left]/[Right]` selects mode (`none`/`family_hands_on`/`sibling_split`/`in_home_aide`/`assisted_facility`), `[Enter]` queues previewed `CmdSetParentCare{ParentID, Mode}`.
     - **Self Elder Care (`Age >= 65`):** Actor's own `MobilityTier`, `CognitiveTier`, `CareNeed`, `PhysioActive` toggle (`[R]`), `SelfElderCareMode` selector, and any pending/active adult-child `ReciprocalCareOffer` (`[A]` accept / `[D]` decline).
3. **Upgraded `[3] People` Detail Pane (`internal/tui/views_v01b.go`) & `buildContactActionHints` (`internal/sim/queries.go:1978`):**
   - Remove the blanket `row.AgeYears < 18` early `return nil` in `buildContactActionHints`; emit safe minor-child action hints (`CmdSetChildSchool`, `CmdMentorChild`, `CmdSetChildFocus`) for `RelChild` (`Age < 18`), and emit `CmdSetParentCare` hint for `RelParent` (`Age >= 65` or `CareNeed != none`).
   - Show per-child `Focus`, `Extracurriculars`, `Involvement` bar, and `ParentingModal [P]` shortcut on minor `RelChild` rows; show `Mobility/Cognitive` autonomy badge and `ElderCareModal [C]` shortcut on `RelParent` rows.
4. **Upgraded `MemoirReaderModal` (`internal/tui/memoir.go`) & `EndScreen` (`internal/tui/endscreen.go`):**
   - Header toolbar adds 3 interactive controls (clickable hitboxes + ЙЦУКЕН-mapped keys):
     - **`[V]` Voice Cycle:** `3rd Person` (`third_person`) -> `1st Person` (`first_person`) -> `2nd Person` (`second_person`), persisting choice to `config.Config.MemoirVoice` and re-querying `QueryLifeBookWithOptions`.
     - **`[G]` Scope Toggle:** `This Life` (`current_life`) <-> `Dynasty Saga` (`dynasty_saga`, enabled when `DynastyGeneration > 1`), displaying generation badges (`Gen 1`, `Gen 2 · Pre-History`) in the chapter TOC.
     - **`[F]` Format Cycle + `[E]` Export:** Cycles `MD` / `HTML` / `JSON` and exports via `ExportBiographyWithOptions(lang, fmt, voice, scope)`.
   - Renders `sel.Highlights` (`Net Worth Δ`, `Health Δ`, `Education Δ`, `Stress`, `Milestones`) as a wrapped metric strip directly under the chapter title (`memoir.go:202-231`).
   - **EndScreen Pet Custody Line (`endscreen.go:320-360`):** When predecessor has living pets, display pet count and `[P]` toggle (`Transfer to Heir` / `Rehome` / `Keep on Retiree`) passing `PetCustodyOverride` into `PassToHeirPayload`.

---

## 4. Balance, Determinism, L10n & Verification Contract

### 4.1 Quantitative Balance Guardrails
- **Parenting Cost & Education Ceilings:**
  - Maximum combined monthly spend per child (`private` school `22%` + 2 extracurriculars `5%` = `27%` city median wage) remains sustainable for upper-middle-income households while forcing real trade-offs with `>= 2` children.
  - Cumulative age-18 `Education` gain from active parenting (`private` + `academics` focus + 2 extras + regular mentoring) adds `+8..+14` points over passive `public` baseline, clamped to `[0, 100]` — meaningful advantage without guaranteeing `100` education or trivializing university admissions.
- **Elder Care Economic & Mortality Balance:**
  - `in_home_aide` (`26%` median wage) bridges the steep cliff between free `family_hands_on` (`10–14` BW) and `assisted_facility` (`40–48%` median wage).
  - Mortality reduction from top-tier care (`0.74×` hazard) extends mean parent survival post-75 by ~2.5–4.0 years without breaking Gompertz-Makeham age ceilings (`tools/balance` calibration bounds must stay green).
  - Reciprocal adult-child cost sharing is strictly bounded by `<= 25%` of the child's monthly net income and never drives an NPC child into negative balance.
- **SFC Conservation:** Every new cash flow (`child_extra:*`, `child_uni_cofunded`, `parent_care:*`, `self_elder_care:*`, `physio:*`, `reciprocal_care:*` split) transfers between live entities and country clearing pools (`HouseholdPoolID` / `TreasuryID`); zero money created or destroyed.

### 4.2 Determinism & `v1.0.0` Backward Compatibility Contract
- **Explicit `SplitRNG` Domain Registry:**
  - `"parenting.aptitude_probe"`, `"parenting.age12_track"`, `"parenting.crossroads_comply"`, `"parenting.major_pick"`
  - `"social.child_career_track"`, `"social.reciprocal_care_offer"`
  - `"health.elder_autonomy"`
  - `"chronicle.book:<slug>"` (existing domain; conditioned pool selection consumes from this same deterministic stream)
- **Zero Map Iteration Non-Determinism:** `ParentCarePlans` stored as sorted slice; `Extracurriculars` kept canonically sorted; trait-conditioned lookup iterates sorted `Traits`.
- **Golden Save Verification:**
  - Load all frozen `v1.0.0` snapshots (including multi-child household, age-75 parent, pet-owning retiree, and 2-generation dynasty), verify zero decode errors, advance 24 ticks with `Ledger.VerifyConservation()`, verify legacy `ParentCareMode` backfill into `ParentCarePlans`, verify `CmdPassToHeir` preserves pets, and verify full save -> reload -> continue bit-identical determinism (`make determinism`: `go test -race -timeout=20m -count=5 ./internal/sim -run TestDeterminism`).

### 4.3 L10n, Packcheck & Literary Parity Gates
- **`packs/packcheck_test.go` & `packs/packcheck_sync_test.go`:**
  - Every new storylet, choice, `modern.chron.*`, `modern.cmd.*`, `modern.child_focus.*`, `modern.child_extra.*`, `modern.parent_care.in_home_aide`, `modern.elder_care.*`, `modern.elder_autonomy.*`, and `ui.*` key must exist in BOTH `packs/modern-2026/locale/en.yaml` and `ru.yaml` with zero unused/missing keys.
- **`internal/chronicle/v0195_parity_test.go` (extended for `v1.3.0`):**
  - Assert **0 unclassified** `modern.chron.*` keys across `packs/modern-2026/locale/en.yaml`.
  - Assert **100%** of non-Tier0 `beatRules` slugs have `chron.book.<slug>.v0` in BOTH `chronicle_en.yaml` and `chronicle_ru.yaml`.
  - Assert **100%** of `aggGroup` strings referenced in `beatRules` have `chron.book.agg.<group>.v0` in both locales.
  - Assert all 3 voices (`VoiceThirdPerson`, `VoiceFirstPerson`, `VoiceSecondPerson`) render grammatically valid EN and RU (including Russian masculine/feminine/non-binary past-tense verb agreement and zero `(а)` slash hacks) across single-life and 3-generation Dynasty Saga fixtures.
- **`internal/sim/l10n_audit_test.go` (`TestGate2SimRuntimeL10nAudit`):**
  - Add new raw enum fields (`Focus`, `ExtraID`, `CrossroadsChoice`, `SelfElderCareMode`, `PetCustodyPolicy`, `Scope`) to `skipFieldNames` ONLY where raw IDs are accompanied by localized `*Text` fields; assert zero raw snake_case or `[missing:]` leaks in `QueryParentingOverview`, `QueryElderCareOverview`, `QueryLifeBookWithOptions`.
- **`internal/tui/l10n_audit_test.go` (`TestGate3TUIL10nAndCommandTitleParityAudit`):**
  - Add `ParentingModal`, `ElderCareModal`, and `MemoirReaderModal` (in all 3 voices + `DynastySaga` scope) to the `openers` matrix audited in both EN and RU at `120×36` and `80×24`, plus verify `humanCommandTitle` EN/RU parity for every new `Cmd*`.

### 4.4 Coverage, Balance & E2E Playthrough Verification Gates
1. **Unit, Race, Lint & Coverage Gate (`make check` -> `scripts/check_coverage.sh`):**
   - `worldline/internal/kernel >= 90.0%`
   - `worldline/internal/domain/modern >= 85.0%`
   - `worldline/internal/chronicle >= 85.0%`
   - `worldline/internal/systems/{social,household,health,events} >= 85.0%`
   - `worldline/internal/sim >= 85.0%`
   - `worldline/internal/config >= 85.0%`
   - `worldline/packs >= 85.0%`
   - `worldline/internal/tui >= 75.0%`
2. **Macro/Monte-Carlo Balance Gate:** `make calibrate-ci` (`go run ./tools/balance -calibrate-ci -n 10000 -workers 8 -strict`) passes with zero mortality, wealth, or education drift regressions.
3. **3-Generation Dynasty Playthrough Scenario (`cmd/playthrough/scenarios_v130.go`):**
   - Deterministic scripted 3-generation run verifying end-to-end:
     - **Gen 1:** Has 2 minor children + 1 pet; sets distinct `ChildSchoolPlan` (`private` vs `tutored`), distinct `ChildFocus` (`stem_craft` vs `arts_culture`), distinct `Extracurriculars`, runs `CmdMentorChild` to reveal child `LatentAptitudes`, resolves Age 12 & Age 16–17 crossroads, cares for aging Gen 0 parent via `in_home_aide`, transitions into `Age 70+` receiving `ReciprocalCareOffer`, passes estate + pet via `CmdPassToHeir` (`PetCustodyTransferHeir`).
     - **Gen 2:** Verifies pet custody transferred intact, verifies 2 adult siblings diverged onto distinct non-fallback career tracks and updated `CareerDefID` titles on promotion, verifies synthesized `"Before the Mantle"` pre-history chapter in Memoir.
     - **Gen 3:** Exports full 3-generation `DynastySaga` in `1st`, `2nd`, and `3rd` person across `md`/`html`/`json` in both EN and RU, verifying real `JournalHistory`-derived chapter `Highlights`, zero `RenderFallback` hits on personal events, and `Ledger.VerifyConservation()` == `nil` at every tick.
4. **Visual Viewport Matrix (`make shots` + `internal/tui/v0214_viewport_matrix_test.go`):**
   - Capture & inspect `ParentingModal`, `ElderCareModal`, and `MemoirReaderModal` (Voice + Dynasty Saga + Highlights) across `80×24`, `100×30`, `120×36`, and `160×44` in both Unicode and ASCII modes, verifying zero wrapping corruption, zero column clipping, and functional mouse hitboxes.
