# Worldline `v1.2.0` Design Specification: Latent Predispositions & Socioeconomic Education Events

- **Status:** Planned (`v1.2.0`, Post-`v1.0.1` QoL & `v1.1.0` Regulated Professions)
- **Target Release:** `v1.2.0`
- **Primary Packages:** `internal/domain/modern`, `internal/systems/events`, `internal/systems/opportunities`, `internal/systems/household`, `internal/sim`, `internal/tui`, `packs/modern-2026`

---

## 1. Verified Codebase Audit

Inspection of the current `v1.0.0` GA baseline confirms two structural gaps in long-run character differentiation and post-secondary education storytelling:

1. **Flat Character Talent Model (`internal/domain/modern/aptitude.go:1-140`):**
   - `InnateAttributes` currently captures only five generic attributes: `Intellect`, `Physique`, `Charisma`, `Willpower`, and `Luck`, paired with 13 congenital traits, 14 earned traits, and `SoftCapFor` ceiling logic.
   - There is no continuous, multi-axis latent predisposition layer capable of organically shaping school preferences, hobby affinity, soft-cap ceilings, burnout resistance, or autonomous career gravity without labeling a newborn with an explicit profession.
2. **Sparse University Prompting & Campus Life Content:**
   - The QBN storylet schema already exposes `RequireNotStudent bool` (`require_not_student`), `RequireEnrolledSchool bool` (`require_enrolled_school`), and `RequireEnrolledDegree bool` (`yaml:"require_enrolled_degree,omitempty"`) in `internal/domain/modern/defs.go:198-201`, enforced during storylet filtering in `internal/systems/events/system.go:815` (`if st.RequireEnrolledDegree && !c.enrolledDegree`).
   - Despite engine support, `packs/modern-2026/storylets.yaml:3773-3814` currently defines only two storylets with `require_enrolled_degree: true` (`acad_campus_study_sprint` and `acad_thesis_mentor_office_hours`), alongside one retirement-age `62+` seminar storylet (`senior_university_seminar` at `packs/modern-2026/storylets.yaml:3091-3104`).
   - `packs/modern-2026/storylets.yaml` contains zero class-stratified enrollment crossroads for school leavers (`17–22`) or working-age adults (`23–35`).
   - `internal/systems/opportunities/system.go:91-110,421-446` generates generic `OppCatUniversity` opportunities, while `internal/systems/household/wealth_family.go:31-95` (`CheckPovertyWorkPressure`) applies economic push toward immediate labor; however, opportunity prompts do not bridge directly into the interactive `[U]` Education modal, and enrollment likelihoods are not stratified by household socioeconomic tier in the storylet/event loop.

---

## 2. Latent Predispositions (`LatentAptitudes`)

### 2.1 Domain Schema & Heritability

Introduce a nested, backward-compatible struct on character aptitude state in `internal/domain/modern`:

- **Field:** `LatentAptitudes` (serialized with `omitempty` so `v1.0.0` saves load with zero migration failure and backfill deterministically from the character's seed when first evaluated).
- **Seven Continuous Axes (`uint8` / integer range `1..20`, zero direct profession labels):**
  1. `Analytical` — formal reasoning, quantitative pattern recognition, systems decomposition.
  2. `Verbal` — rhetoric, linguistic precision, narrative framing, argumentation.
  3. `Aesthetic` — visual/spatial composition, musicality, craft sensitivity, form.
  4. `Kinesthetic` — fine/gross motor coordination, physical timing, endurance recovery.
  5. `Empathic` — emotional attunement, caregiving patience, active listening, conflict mediation.
  6. `Strategic` — coalition building, long-horizon negotiation, institutional leverage, risk framing.
  7. `Practical` — mechanical intuition, hands-on troubleshooting, material execution.

- **Design Constraint — No Career Labels:**
  - `WorldState`, `Modifier.Source`, `TextRef`, and chronicle entries never stamp labels like `"Politician"`, `"Athlete"`, or `"Humanities Scholar"` onto childhood predispositions.
  - Instead, predispositions manifest strictly as continuous qualities (`1..20`) that bias velocities, ceilings, psychological alignment, and emergent choices. Career trajectories (humanities, arts, athletics, politics, engineering, medicine, skilled trades) emerge downstream from combinations of these seven axes plus `InnateAttributes` and chosen education/work.

- **Heritability & Deterministic Generation:**
  - Derived deterministically via `kernel.SplitRNG` / `kernel.RNG` (zero global `math/rand`, zero unsorted `map` iteration):
    - Parent-child inheritance blends weighted parental mid-value + controlled Mendelian/environmental variance so family dynasties exhibit recognizable tendencies without cloning parents.
    - Founder / sandbox characters sample around neutral baseline distributions with optional Sandbox inspector overrides.

### 2.2 Fog-of-Discovery (Qualitative in Play, Exact in Sandbox)

- **Play Mode:** Raw numeric `LatentAptitudes` (`1..20`) stay hidden at birth. As a character reaches school, teenage extracurriculars, hobbies, early jobs, and mentoring storylets, high (`>= 15`) and low (`<= 6`) axes progressively transition through discovery states (`Undiscovered` -> `Hinted` -> `Observed`).
  - Surface qualitative `TextRef`-backed temperament clues in Character Inspector / Chronicle (e.g., EN/RU localized observations about spatial precision, rhetorical fluency, steady hands under pressure, or discomfort in rigid repetitive drills).
- **Sandbox Mode:** Players running in Sandbox can inspect and optionally adjust raw `1..20` `LatentAptitudes` axes directly in the character configuration/inspector UI.

### 2.3 Organic Life-Path Gravity (No Hard Locks)

Predispositions bend likelihoods and psychological fit while keeping every career legally and mechanically open to player agency:

1. **Skill & Education Velocity + Soft-Cap Expansion (`SoftCapFor`):**
   - Education tracks, hobbies, and profession families map weighted affinity profiles across the 7 axes (e.g., performing/visual arts weight `Aesthetic`; clinical/surgical tracks combine `Analytical`, `Kinesthetic`, and `Empathic`; law/public office combine `Verbal` and `Strategic`).
   - Strong alignment yields faster study/hobby XP gain and a `+4..+8` soft-cap bonus in `SoftCapFor` (`internal/domain/modern/aptitude.go`).
2. **Vocation Alignment Flow vs. Misaligned Vocation Drag:**
   - **Flow:** Working in a strongly aligned role softens monthly burnout accumulation and grants modest mood/fulfillment stability.
   - **Drag (No Hard Locks):** Working long-term in a sharply mismatched role adds manageable chronic strain (`+2..+4` monthly stress) without blocking promotion triggers or forbidding player career changes. Determined high-Willpower players can deliberately push against low natural affinity.
3. **Emergent Opportunities, Desires & NPC/Autopilot Weighting:**
   - `internal/systems/opportunities` weights surfaced hobby, scholarship, audition, apprenticeship, and leadership leads by discovered/active aptitude profiles.
   - Character desires and NPC / Autopilot (`Autopilot` career/major selector) evaluate composite aptitude affinity alongside socioeconomic feasibility rather than picking uniformly at random.

---

## 3. Socioeconomic University Prompts & Campus Life Deck

### 3.1 Class-Stratified Post-Secondary Crossroads

Replace passive, uniform higher-education uptake with explicit life-stage prompt storylets and coordinated opportunity cards in `internal/systems/events`, `internal/systems/opportunities`, and `internal/systems/household`:

- **Target Cohorts:**
  1. **School-Leaver Crossroads (Ages `17–22`):** Fires on secondary-school completion window when `enrolledDegree == false` and household/eligibility thresholds apply.
  2. **Adult Second-Chance & Upskilling Prompts (Ages `23–35`):** Lower-frequency working-adult prompts offering evening university, vocational credentialing, employer tuition sponsorship, or scholarship bridge pathways for uncredentialed workers.
- **Socioeconomic Stratification Bands (Proportional Class Gradients):**
  - Initial simulation prompt/acceptance-pathway target probabilities stratify across household wealth tiers and reinforce `CheckPovertyWorkPressure` (`internal/systems/household/wealth_family.go:31-95`):
    - `Ultra-Wealthy` / `Affluent`: `~85–95%` likelihood of structured family-backed university prompt / direct admission expectation.
    - `Middle Class`: `~60–75%` prompt rate balancing tuition savings, student loans, and merit aid.
    - `Working Class`: `~35–50%` prompt rate competing directly with immediate labor pressure (`CheckPovertyWorkPressure`) and commute/work-study trade-offs.
    - `Extreme Poverty`: `~15–25%` prompt rate driven primarily by targeted need/merit scholarships, NGO grants, or military/employer sponsorship breakthroughs.
  - **Empirical Calibration Commitment (`AGENTS.md` §5):** Exact country-group weights and progression elasticities will be calibrated against OECD *Education at a Glance* and UNESCO tertiary socioeconomic attainment gradients and recorded with exact table citations or gameplay-deviation rationale in `docs/engineering/PROBABILITY_CALIBRATION.md` prior to merging `v1.2.0`.
- **Actionable TUI Choice Bridge (`[U]` EducationModal Launch):**
  - Storylet choices inside post-secondary crossroads ("Apply now / Review degree tracks", "Defer and enter full-time workforce", "Seek work-study or scholarship bridge") bridge straight from event resolution into the interactive `[U]` `EducationModal` (passing pre-selected affordability/track hints when applicable) and coordinate with `OppCatUniversity` spawns in `internal/systems/opportunities/system.go` so prompts and opportunities never contradict each other.

### 3.2 Campus Life QBN Storylet Deck (`require_enrolled_degree: true`)

Expand the current 2-card enrolled-student storylet pool (`acad_campus_study_sprint`, `acad_thesis_mentor_office_hours` at `packs/modern-2026/storylets.yaml:3773-3814`) with **16–20 bilingual (`en`/`ru`) storylets** strictly gated with `require_enrolled_degree: true` (`internal/domain/modern/defs.go:200`, evaluated at `internal/systems/events/system.go:815`):

- **Academic & Research Arcs:** Midterm crunch vs. sleep health, faculty lab/clinic assistantship (high `Analytical`/`Practical` discovery trigger), peer study coalitions, academic integrity dilemma.
- **Financial & Class Friction Arcs:** Working-class shift-work vs. seminar conflict (tied to `CheckPovertyWorkPressure` / low liquidity), first-generation impostor syndrome vs. mentor breakthrough, emergency scholarship appeal, commuter fatigue.
- **Social & Aptitude-Discovery Arcs:** Debate union / student senate (`Verbal` + `Strategic` discovery), campus studio/theater ensemble (`Aesthetic`), varsity tryouts / intramural injury (`Kinesthetic`), peer counseling / volunteer hotline (`Empathic`).
- **Country & Locale Safety:** All storylets emit domain-neutral `TextRef` keys with full EN/RU localization in `packs/modern-2026` locales, respecting country-specific tuition/stipend contexts without hardcoded prose in `WorldState`.

---

## 4. Verification Contract & Open Design Decisions (`/grill-me`)

### 4.1 Verification Gate (`v1.2.0` Implementation)

Every PR contributing to `v1.2.0` must satisfy:

1. **DAG Compliance (`golangci-lint` `depguard`):** `internal/domain/modern` imports only `internal/kernel`; `internal/systems/*` never import each other, `i18n`, `storage`, or `sim`.
2. **Save & Determinism Parity:**
   - `omitempty` round-trip tests prove pre-`v1.2.0` (`v1.0.0` / `v1.1.0`) snapshots deserialize cleanly and assign deterministic `LatentAptitudes` without panics or zero-division.
   - Replay determinism tests (`make determinism`) pass across multi-decade runs with heritability, discovery updates, and enrolled-degree storylet draws.
   - Zero unsorted `map` iteration across aptitude axes and affinity tables (iterate fixed ordered slice of the 7 axis IDs).
3. **Pack & L10n Gates:**
   - `packcheck` validates all 16–20+ new `require_enrolled_degree: true` storylets and EN/RU `TextRef` / prompt parameters (zero missing keys or untranslated tokens).
4. **Statistical & Playability Checks (Blind TDD / Monte Carlo):**
   - Multi-seed family cohort simulation verifies heritability correlation, monotonic class-stratified university prompt distributions (`Affluent > Middle > Working > Extreme Poverty`), and zero hard career locks (low-aptitude players can still enter and finish target professions when forced by player decisions).
5. **Coverage Thresholds:** `make check` passes (`internal/domain/modern`, `internal/systems/*`, `packs`, `internal/sim` `>= 85%`; `internal/tui` `>= 75%`).

### 4.2 Open Design Questions for `/grill-me` Before Implementation

1. **Discoverability Timing:** Should unexercised low/high predispositions surface primarily via active storylets/school feedback, or also allow a deliberate parent/player "aptitude assessment / career counseling" paid action?
2. **Adult Class Mobility:** For ages `23–35` in `Working Class` / `Extreme Poverty`, should evening/employer-funded prompts trigger automatically on sustained high job performance/savings, or require holding specific employment stability?
3. **Respecialization Drift:** Should `LatentAptitudes` remain strictly fixed from birth (`1..20`) while trained skills/earned traits shift effectiveness, or allow slow +/-1..2 lifetime plasticity from sustained decades of deliberate practice?
