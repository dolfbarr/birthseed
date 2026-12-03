# Worldline `v0.4` Architecture Plan: Birth Aptitudes, Genetics, Personality Traits, Education/Scientist Path & Narrative Decisions

- **Status:** Proposed Design Plan (pending alignment before implementation)
- **Scope:** Next major milestone (`v0.4`) following the `v0.3` UX Redesign, Decision Queue, Balance Curve Generator, and Binary Build Pipeline.

---

## 1. Birth Aptitudes, Genetics & Personality Traits

### 1.1 Three-Layer Character Foundation (`PersonComponent`)
Separate innate biology/fortune from acquired character cleanly into three deterministic layers stored in `PersonComponent`:

| Layer | Acquisition | Inheritance | Gameplay Role |
| :--- | :--- | :--- | :--- |
| **1. Birth Growth-Rate Vector (`BirthRates`)** | Seeded continuously at birth (`Age 0`) via deterministic `SplitRNG` | Noisy mid-parent regression to the mean (`0.75 * avg(parents) + 0.25 * 1.0 + Normal(0, 0.12)`) | Sets individual speed multipliers (`[0.60x, 1.50x]`) for how fast stats grow, stress accumulates/recovers, and domain events appear |
| **2. Congenital Traits, Talents & Conditions** | Seeded at birth (`Age 0`) from regional/parental probability tables (or acquired via rare injury/illness) | Dominant/recessive probability tables for hereditary traits; independent roll for non-hereditary sparks & fortunes | Grants distinct character archetypes (`Sports Talent`, `Charming`, `Prodigy`, `Lucky`, `Unlucky`, `Lame`, `Frail`, `Robust`) that shape odds, event weights, and career unlocks |
| **3. Personality Traits (Max 3–4)** | Forged by Childhood & Teen Life Events (`Age 2–17`) | Not genetically inherited; shaped by upbringing & player choices | Governs **Trait-Aligned Stress**: acting in line with your traits reduces stress; acting against them adds stress |

### 1.2 Birth-Seeded Stat Speeds & Chance Biases (`BirthRates`)
Every character rolls an immutable birth-speed profile (with optional override in Sandbox Custom Birth). Each multiplier scales the corresponding system tick or probability weight:

| Dimension | Field | Hard Clamp | What It Controls |
| :--- | :--- | :---: | :--- |
| **Learning Speed** | `EduRateMult` | `[0.65, 1.45]` | Scales monthly schooling (`+0.35/mo`), `Study & Learn`, exam prep, and research progress |
| **Physical / Athletic Speed** | `PhysRateMult` | `[0.60, 1.45]` | Scales sports/fitness skill growth, natural health recovery, and physical longevity wear |
| **Social / Charisma Speed** | `SocialRateMult` | `[0.65, 1.45]` | Scales `Build Relationships` reputation gain, friend/romance bond velocity, and networking odds |
| **Stress Sensitivity** | `StressGainMult` / `StressRecovMult` | `[0.70, 1.35]` | Scales overload stress build-up rate and rest recovery speed |
| **Fortune / Chance Bias** | `LuckBias` | `[-0.12, +0.12]` | Flat odds shift applied inside `statsdb.ComputeOdds` (interviews, startup survival, deal negotiations) and positive vs setback storylet weight ratio |
| **Domain Spark Weights** | `DomainAffinity[domain]` | `[0.50, 2.00]` | Multiplies spawn probability of matching Opportunities, childhood discovery storylets, and Dream Career offers (`sports`, `arts`, `stem`, `commerce`, `social`) |

### 1.3 Congenital Talents, Flaws & Fortune Archetypes
Discrete birth traits layer qualitative hooks, event gates, and flavor on top of `BirthRates`:

| Axis | Positive Pole(s) | Negative Pole(s) | Gameplay & Event Impact |
| :--- | :--- | :--- | :--- |
| **Physical & Mobility** | `Sports Talent` (`PhysRate 1.35x`, `sports` event weight `2.0x`), `Robust` (`-20%` stress health wear, `+3y` longevity) | `Frail` (`+20%` health wear, `-15%` athletic cap), `Lame` (mobility impairment: blocks pro-sports/heavy-field careers, `+5` base bandwidth load, zero penalty to cognitive/social/business tracks, unlocks adaptive resilience events) | Differentiates physical viability and unlocks athletic scholarship / pro-sports vs accessibility & resilience narratives |
| **Cognitive** | `Prodigy` (`EduRate 1.35x`, early scholarship events), `Quick` (`EduRate 1.15x`) | `Slow Learner` (`EduRate 0.75x`, requires longer study or practical mentorship) | Governs time-to-degree, academic grants, and Scientist ladder velocity |
| **Charisma & Presence** | `Charming` (`SocialRate 1.35x`, `+8%` interview & negotiation odds, `1.6x` mentor/romance event rate) | `Socially Awkward` (`SocialRate 0.75x`, `-6%` interview odds, slower passive trust gain) | Shapes networking efficiency, fundraising/sales bonuses, and personal relationships |
| **Fortune & Chance** | `Lucky` (`LuckBias +0.08`, `+35%` favorable windfall/opportunity weight, `-25%` mishap weight) | `Unlucky` (`LuckBias -0.08`, `+35%` setback/friction storylet weight, higher grit/underdog recovery events) | Alters variance of stochastic rolls without ever overriding global clamps |
| **Temperament** | `Calm` (`StressGain 0.78x`, `StressRecov 1.20x`) | `High-Strung` (`StressGain 1.25x`, earlier stress-coping storylets) | Changes safe workload ceiling and burnout pacing |
| **Creative / Analytical Sparks** | `Artistic Spark`, `Mathematical Mind`, `Natural Deal-Maker` | *(none required; neutral baseline)* | Multiplies appearance rate (`1.5x–2.0x`) of matching Opportunities and personality-aligned Dream offers |

### 1.4 Childhood Discovery ("Fog of Birth") & Anti-Snowball Guardrails
- **Staged Reveal UX**:
  - Obvious congenital physical traits (`Lame`, `Frail`, `Robust`) are visible at birth or early childhood (`Age 0–3`).
  - Latent speeds and fortunes (`Sports Talent`, `Charming`, `Prodigy`, `Lucky` / `Unlucky`) remain hidden at Age 0 and **reveal organically via Ages 3–14 childhood discovery events** (e.g., winning a school track meet surfaces `Sports Talent`; effortlessly rallying classmates surfaces `Charming`; an improbable run of breaks or mishaps reveals `Lucky` / `Unlucky`).
  - Once revealed (or immediately in Sandbox mode), exact multipliers appear with provenance in `About You` and the `[i]` Inspect Drawer.
- **Anti-Snowball & Anti-Softlock Invariants**:
  - **Global Probability Clamps Stay Sovereign**: `LuckBias` and `Charming`/`Awkward` feed into `statsdb.ComputeOdds`, which remains strictly clamped (`[0.05, 0.95]` jobs, `[0.25, 0.92]` startups). `Lucky` never makes risky choices 100% deterministic, and `Unlucky` / `Lame` / `Slow Learner` never soft-lock progression.
  - **Zero-Mean Birth Distribution**: Random birth generation centers around neutral `1.00x` with a gentle budget curve so most characters roll balanced speeds or 1 talent + 1 flaw; extreme combinations (e.g., `Prodigy + Unlucky` or `Frail + Charming`) occur in ~5–8% of starts for high-replay variety.
  - **Mean-Reverting Inheritance**: Regression to the mean (`25%` pull toward `1.00x` each generation) prevents unbounded dynastic stat runaway over 10+ generations.
  - **Balance Verification**: `tools/balance` (`make balance`) will add a `Birth Aptitude Spread` envelope chart (`0.70x` vs `1.00x` vs `1.40x`) to verify ceilings against `docs/design/BALANCE_CURVES_AND_CEILINGS.md`.

### 1.5 Opposing Personality Axes & Trait-Aligned Stress
- Mutually exclusive pairs acquired via Ages `2–17` choices:
  - `Ambitious` <-> `Content`
  - `Risk-Taker` <-> `Cautious`
  - `Diligent` <-> `Relaxed`
  - `Curious` <-> `Practical`
  - `Empathetic` <-> `Calculating`
  - `Gregarious` <-> `Introverted`
- Every Event choice, Opportunity option, and Business/Job decision declares optional `trait_affinity` / `trait_conflict` tags in YAML packs.
- Example: Turning down a high-risk startup or staying in a stagnant role adds `+6 Stress` for an `Ambitious` character, while `Content` gains `-4 Stress`.
- Over time, chronic misalignment triggers personality-specific coping events (sabbatical, pivot, burnout, mentor talk).

---

## 2. Structured Education & Scientist Career Path

Currently `Education` is a single `0–100` scalar (`core:stat:education`). `v0.4` replaces the flat scalar with a structured credential and research track while preserving backward compatibility with `core:stat:education` as an aggregate competence score:

### 2.1 Educational Stages & Tracks
1. **Primary & Secondary School (`Age 6–17`)**:
   - Focus tracks chosen at Age 14: `STEM`, `Economics & Business`, `Humanities & Law`, `Trades & Engineering`, `Athletics & Sports Science` (unlocked/boosted by `Sports Talent`).
   - Graduation Exam score (scaled by `EduRateMult` and study history) determines admission & scholarship tiers for higher education.
2. **Post-Secondary Paths (`Age 18+`)**:
   - **Vocational / Trade Certification** (1–2 years, low tuition, fast entry to technical & local business sectors).
   - **Bachelor's Degree** (3–4 years, major-specific bonuses + student loan or merit/athletic scholarship options).
   - **Master's / MBA** (2 years, unlocks executive corporate roles & higher business management efficiency + lower failure risk).
   - **PhD / Doctorate** (4–5 years, stipend-funded, unlocks **Scientist / Researcher** track and deep-tech startups).
3. **Concrete Gameplay Effects**:
   - **Jobs**: Roles require or reward matching degrees (`Field Technician` -> Vocational; `Software/Defense Engineer` -> STEM BS; `VP Finance` -> MBA; `Principal Scientist` -> PhD).
   - **Businesses**: Matching degree reduces startup launch failure risk (`+8%` to `+15%`) and improves operating productivity.

### 2.2 The Path of the Scientist
- Dedicated progression ladder (`Research Assistant` -> `Postdoctoral Fellow` -> `Principal Investigator` -> `Lab Director / Nobel Laureate`).
- **Research Projects & Grants**: Multi-quarter projects funded by universities, governments, or corporate R&D tied directly to active **Global Tech Waves** (`AI & Autonomous Agents`, `Clean Energy`, `Cellular Biotech`, `Orbital Systems`).
- **Outcomes**: Peer-reviewed publications (Reputation + grant odds), patent licensing royalties (passive income without managing a full firm), spin-out deep-tech startups, and historic breakthrough chronicle entries.

---

## 3. Event-Driven Job Search & Venture Launch ("Likely vs Dream" Options)

Instead of static menu picks, initiating a **Job Search** or **New Venture** schedules an active multi-month campaign that culminates in a tailored decision modal presenting **3–4 contextual offers**:

1. **Likely / Realistic Options (1–2 choices)**:
   - Matched to your current city, education track, physical eligibility, and work history with high acceptance/survival probability (`65%–85%`).
2. **Stretch Option (1 choice)**:
   - Higher salary or faster-growing sector with moderate risk (`40%–60%`) and greater upfront effort.
3. **Dream Option (1 choice, Personality- & Talent-Aligned)**:
   - Dynamically generated from your **Birth Talents + Personality Traits + Education** (e.g., `Sports Talent + Ambitious` -> *Semi-pro athletic academy contract*; `Curious + STEM` -> *Join an early-stage AI research lab*; `Ambitious + Risk-Taker` -> *Bootstrap a disruptive deep-tech spinout*; `Charming + Empathetic` -> *Lead a regional healthcare initiative*).
   - Higher failure risk (`20%–35%`), higher stress if it fails, transformative upside & major stress relief if it succeeds.

---

## 4. Planned Delivery Sequence (Atomic `v0.4` Iterations)

1. `v0.4a`: Birth Growth-Rate Vector (`BirthRates`), Congenital Talents/Flaws/Fortune (`Sports Talent`, `Charming`, `Lucky`/`Unlucky`, `Lame`, `Prodigy`, etc.), Staged Childhood Discovery Events, Mean-Reverting Inheritance, Opposing Personality Traits, Trait-Aligned Stress engine, `tools/balance` aptitude spread curves & tests.
2. `v0.4b`: Structured Education Tracks (Vocational/BS/MBA/PhD + Athletic/Merit Scholarships), Tuition/Loans, and Degree-gated Jobs & Businesses.
3. `v0.4c`: Scientist Career Ladder, Research Grants, Patents, and Tech-Wave Breakthrough events.
4. `v0.4d`: Narrative Job-Hunt & Venture-Creation Campaign Events with Likely / Stretch / Dream options + TUI modals & playthrough QA.
