# Worldline `v0.5`–`v0.6` Deep Design Spec: Hidden RPG Core Stats, Soft Caps, Birth Aptitudes, Education & Career Ladders

- **Status:** Active Detailed Specification (part of the split multi-version roadmap in [`ROADMAP.md`](./ROADMAP.md))
- **Target Releases:**
  - **`v0.5`**: Section 1 (Hidden RPG Core Stats, Soft-Cap Diminishing Returns, Birth Aptitudes, Congenital Traits & Opposing Personality Axes).
  - **`v0.6`**: Sections 2–3 (Structured Education, Stochastic Child Schooling, Multi-Rung Career Ladders, Scientist Path & Categorized Opportunity Campaigns).

---

## 1. Hidden RPG Core Stats, Soft Caps & Birth Aptitudes (`v0.5`)

### 1.1 Four-Layer Character Architecture (`PersonComponent`)

| Layer | Visibility | Acquisition & Inheritance | Gameplay Role |
| :--- | :--- | :--- | :--- |
| **1. Hidden RPG Core Attributes (`InnateStats`)** | Hidden in Normal mode (inferred via events/hints); visible & editable in Sandbox mode & `tools/balance` | 5 birth-seeded integers (`1–20`, mean `10`, SD `3`, birth clamp `[3, 18]`). Inherited via mean-reverting mid-parent blend: `clamp(round(0.75*avg(pA, pB) + 0.25*10 + Normal(0, 2.2)), 1, 20)` | Drives personal **Soft Caps**, base stat growth velocities, safe bandwidth cap, and chance bias |
| **2. Birth Growth-Rate Vector (`BirthRates`)** | Derived deterministically from `InnateStats` + congenital traits | Immutable from birth (modified only by major injury/illness events) | Scales monthly stat progression (`[0.60x, 1.50x]`), `LuckBias` (`[-0.12, +0.12]`), and domain event spawn weights (`[0.50x, 2.00x]`) |
| **3. Congenital Traits, Talents & Conditions** | Obvious physical traits visible Age `0–3`; latent talents/fortunes discovered via Age `3–14` childhood events | Dominant/recessive tables for hereditary conditions; independent birth rolls for non-hereditary sparks & fortunes | Grants narrative hooks, career/scholarship unlocks, and positive/negative poles (`Sports Talent`, `Charming`, `Prodigy`, `Lucky`, `Unlucky`, `Lame`, `Frail`, `Robust`) |
| **4. Personality Traits (Max 3–4)** | Always visible once acquired | Forged by Childhood & Teen Life Events (`Age 2–17`); not genetically inherited | Governs **Trait-Aligned Stress**: choices matching personality relieve stress; conflicting choices add stress |

### 1.2 The 5 Hidden RPG Core Attributes (`1–20` Scale)

| Attr | Name | Derived Soft Cap / Limit | Growth / Odds Scaling |
| :--- | :--- | :--- | :--- |
| **`INT`** | Intellect | `SoftCap_edu = clamp(30 + 3.2 * INT, 35, 94)` | `EduRateMult = clamp(0.65 + 0.04 * (INT - 1), 0.65, 1.45)` |
| **`PHY`** | Physique | `SoftCap_phys = clamp(30 + 3.2 * PHY, 35, 94)` | `PhysRateMult = clamp(0.60 + 0.045 * (PHY - 1), 0.60, 1.45)`; scales health erosion & sports ceiling |
| **`CHA`** | Charisma | `SoftCap_social = clamp(30 + 3.2 * CHA, 35, 94)` | `SocialRateMult = clamp(0.65 + 0.04 * (CHA - 1), 0.65, 1.45)`; shifts interview, marriage & fundraising odds |
| **`WIL`** | Willpower | `BandwidthCap = clamp(85 + round(1.6 * WIL), 85, 115)` | Scales stress build-up (`StressGainMult`) & recovery speed (`StressRecovMult`) |
| **`LCK`** | Fortune | Global odds clamps remain sovereign (`[0.05, 0.95]` / `[0.25, 0.92]`) | `LuckBias = clamp((LCK - 10) * 0.012, -0.12, +0.12)`; shifts positive windfall vs setback storylet weight |

### 1.3 Per-Character Soft Caps & Smooth Diminishing Returns
Every trainable skill/stat $S \in [0, 100]$ (`Education`, `Reputation`, `Athletic/Physical`, `Domain Mastery`) advances at normal birth-weighted speed up to the character's personal `SoftCap`, then enters smooth diminishing returns:

$$\text{GainMult}(S, \text{SoftCap}) = \begin{cases} 1.0 & \text{if } S \le \text{SoftCap} \\[4pt] \max\!\left(0.08,\; \dfrac{1}{1 + \left(\dfrac{S - \text{SoftCap}}{10}\right)^{1.6}}\right) & \text{if } S > \text{SoftCap} \end{cases}$$

- **Concrete Behavior (`Education` example)**:
  - **Low Intellect (`INT = 5`, `SoftCap = 46`)**: Normal speed to `46` (solid trades/service/junior roles). Above `46`, progress slows to `50%` at `56`, `25%` at `66`, `15%` at `76`, and `8%` floor above `91`. Reaching `100` remains possible with decades of sustained effort, coaching, and credentials, never soft-locked.
  - **Average (`INT = 10`, `SoftCap = 62`)**: Smoothly unlocks mid-career roles (`48–58`); pushing into elite `72–90+` territory requires deliberate university/adult investment.
  - **Prodigy (`INT = 16`, `SoftCap = 81`)**: Reaches PhD and Principal tiers smoothly, with gentle drag above `81` so `100` stays earned.
- **Over-Cap Decision Friction**:
  - Decisions targeting a threshold `Req > SoftCap` (e.g., PhD admission, Principal/Executive promotion, elite sports contract, deep-tech breakthrough) incur:
    1. **Extra Queue Duration**: `+1` to `+2` months preparation time in the Decision Queue.
    2. **Extra Effort Stress**: `+3` to `+6` Stress per attempt.
    3. **Transparent Odds Penalty**: `-0.005 * (Req - SoftCap)` (clamped `-0.18`), offsettable by experience, reputation, mentorship, or gear.
- **UX Cue in Normal Mode**: When a character trains above their hidden soft cap, the `[i]` Inspect Drawer displays a qualitative cue (*"Mastery resistance: progress is slowing — coaching, credentials, or sustained focus required"*) without leaking raw hidden integers.

### 1.4 Congenital Talents, Flaws & Fortune Archetypes

| Axis | Positive Pole(s) | Negative Pole(s) | Gameplay & Event Impact |
| :--- | :--- | :--- | :--- |
| **Physical & Mobility** | `Sports Talent` (`+3 PHY`, `sports` event weight `2.0x`), `Robust` (`-20%` stress health wear, `+3y` longevity) | `Frail` (`-2 PHY`, `+20%` health wear), `Lame` (mobility impairment: blocks pro-sports/heavy-field roles, `+5` base bandwidth load, zero penalty to cognitive/social/business tracks, unlocks adaptive resilience events) | Differentiates physical viability, athletic scholarship paths, and adaptive accessibility arcs |
| **Cognitive** | `Prodigy` (`+4 INT`, early scholarship events), `Quick` (`+2 INT`) | `Slow Learner` (`-3 INT`, lowers `SoftCap_edu` and boosts value of hands-on trades & mentors) | Directly calibrated against UNESCO/PISA cognitive dispersion |
| **Charisma & Presence** | `Charming` (`+3 CHA`, `+8%` interview/marriage/negotiation odds, `1.6x` mentor/romance events) | `Socially Awkward` (`-3 CHA`, `-6%` interview/marriage odds, slower passive trust gain) | Governs social velocity, marriage success, and executive/sales paths |
| **Fortune & Chance** | `Lucky` (`+4 LCK`, `+35%` windfall/opportunity weight, `-25%` mishap weight) | `Unlucky` (`-4 LCK`, `+35%` setback/friction storylet weight, higher underdog grit events) | Alters roll variance while strictly respecting global probability clamps |
| **Temperament** | `Calm` (`+3 WIL`, `0.78x` stress gain, `1.20x` recovery) | `High-Strung` (`-3 WIL`, `1.25x` stress gain, earlier stress-coping storylets) | Changes safe workload ceiling and burnout pacing |
| **Domain Sparks** | `Artistic Spark`, `Mathematical Mind`, `Natural Deal-Maker` | *(neutral baseline)* | Multiplies appearance rate (`1.5x–2.0x`) of matching Opportunities and Dream offers |

### 1.5 Opposing Personality Axes & Trait-Aligned Stress
- Mutually exclusive pairs acquired via Ages `2–17` choices: `Ambitious <-> Content`, `Risk-Taker <-> Cautious`, `Diligent <-> Relaxed`, `Curious <-> Practical`, `Empathetic <-> Calculating`, `Gregarious <-> Introverted`.
- Every Event choice, Opportunity option, and Business/Job decision declares optional `trait_affinity` / `trait_conflict` tags in YAML packs. Acting with traits relieves stress; acting against them accumulates stress and triggers coping/pivot events.

---

## 2. Structured Education & Multi-Rung Career Ladders (`v0.6`)

### 2.1 Educational Stages, Per-Country Attendance Odds & Stochastic Child Schooling
1. **Primary & Secondary School (`Age 6–17`, Non-Guaranteed Per Country)**:
   - **Country-Calibrated School Access**: Enrollment at Age 6 (Primary) and transition at Age 12 (Secondary) roll against UNESCO UIS country net-enrollment rates (`~99%` DEU/JPN/USA/SGP, `~92%` TUR, `~65–72%` NGA) shifted by household wealth tier and regional child-labor poverty pressures. Youth who miss formal schooling can recover later through community literacy grants, apprenticeships, or adult night school (never soft-locked).
   - Focus tracks chosen at Age 14: `STEM`, `Economics & Business`, `Humanities & Law`, `Trades & Engineering`, `Athletics & Sports Science` (boosted by `Sports Talent`).
   - Graduation Exam runs a transparent stochastic score roll weighted by `Education`, hidden `INT`, study focus, and family support — determining university admissions and merit/athletic scholarships.
   - **Child Education Chances**: Parents fund public vs private school, tutoring, or extracurriculars; each child rolls genuine enrollment, exam, graduation, and university admission odds rather than guaranteed outcomes.
2. **Post-Secondary Paths (`Age 18+`, all with admission & graduation odds)**:
   - **Vocational / Trade Certification** (1–2 years, low tuition, fast entry to technical/local business roles).
   - **Bachelor's Degree** (3–4 years, major-specific bonuses + student loans or scholarships).
   - **Master's / MBA** (2 years, unlocks executive rungs & cuts startup failure risk).
   - **PhD / Doctorate** (4–5 years, stipend-funded, unlocks **Scientist** ladder and deep-tech spinouts).

### 2.2 Multi-Rung Career Ladders & Empirical Ceilings
- Replace flat careers with 5-rung sector ladders (`Entry -> Junior -> Mid -> Senior -> Director/VP/Principal`) calibrated from ILOSTAT/BLS OEWS/Eurostat percentile wage distributions.
- **Promotion & Raise Mechanics**:
  - Promotions are stochastic (`statsdb.ComputeOdds`: Performance, Tenure, `INT`/`CHA`, Over-Cap friction, Firm Health, `LuckBias`), never automatic.
  - Annual raises taper realistically by rung (`+6–8%` Entry/Junior -> `+3–5%` Mid/Senior -> `+1–3%` Executive) toward empirical occupation ceilings audited in `make balance`.
- **The Path of the Scientist**:
  - Dedicated progression (`Research Assistant -> Postdoctoral Fellow -> Principal Investigator -> Lab Director`), multi-quarter grant-funded projects tied to active Global Tech Waves, peer-reviewed publications, passive patent royalties, and deep-tech spinouts.

---

## 3. Categorized Opportunities & Likely/Stretch/Dream Campaigns (`v0.6`)

- **Four Independent Opportunity Pools**:
  1. **Career Opportunities**: Headhunter outreach, internal promotions, fellowships, international postings (unlocking work visas in `v0.7`).
  2. **University & Academic Opportunities**: Scholarships, exchange semesters (unlocking student visas in `v0.7`), research lab assistantships.
  3. **Business & Investment Opportunities**: Co-founder pitches, distressed buyouts, franchises, angel syndicates.
  4. **Life & Community Opportunities**: Cultural exchanges, civic boards, athletic leagues, mentorship circles.
- **Active Job Hunt & Venture Launch Campaigns**:
  - Initiating a search schedules a multi-month campaign culminating in a tailored decision modal presenting **1–2 Likely Options (`65–85%`)**, **1 Stretch Option (`40–60%`)**, and **1 Dream Option (`20–35%`)** dynamically generated from the character's **Birth Talents + Personality Traits + Education**.
