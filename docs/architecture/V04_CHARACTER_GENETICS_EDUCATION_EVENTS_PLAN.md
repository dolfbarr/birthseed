# Worldline `v0.4` Architecture Plan: Genetics, Personality Traits, Education/Scientist Path & Narrative Decisions

- **Status:** Proposed Design Plan (pending alignment before implementation)
- **Scope:** Next major milestone (`v0.4`) following the `v0.3` UX Redesign, Decision Queue, and Binary Build Pipeline.

---

## 1. dynastic-sim-Style Genetics & Personality Traits

### 1.1 Two-Layer Trait Model (`PersonComponent`)
Separate traits cleanly into two distinct layers stored deterministically in `PersonComponent`:

| Layer | Acquisition | Inheritance | Gameplay Role |
| :--- | :--- | :--- | :--- |
| **Genetic / Congenital Traits** | Seeded at birth (`Age 0`) from parents' genetics (or regional base probabilities for founders) | Inherited with dominant/recessive probability tables (`Genius`/`Quick`/`Robust`/`Hale`/`Frail`/`Sickly`/`Artistic`) | Modifies base stat growth ceilings, health longevity curve, learning rate, and childhood talent events |
| **Personality Traits (Max 3–4)** | Forged by Childhood & Teen Life Events (`Age 2–17`) | Not genetically inherited; shaped by upbringing & player choices | Governs **Trait-Aligned Stress**: acting in line with your traits reduces stress; acting against them adds stress |

### 1.2 Opposing Personality Axes (Mutually Exclusive Pairs)
- `Ambitious` <-> `Content`
- `Risk-Taker` <-> `Cautious`
- `Diligent` <-> `Relaxed`
- `Curious` <-> `Practical`
- `Empathetic` <-> `Calculating`
- `Gregarious` <-> `Introverted`

### 1.3 Trait-Aligned Stress Mechanics
- Every Event choice, Opportunity option, and Business/Job decision declares optional `trait_affinity` / `trait_conflict` tags in YAML packs.
- Example: Turning down a high-risk startup or staying in a stagnant role adds `+6 Stress` for an `Ambitious` character, while `Content` gains `-4 Stress`.
- Over time, chronic misalignment triggers personality-specific coping events (sabbatical, pivot, burnout, mentor talk).

---

## 2. Structured Education & Scientist Career Path

Currently `Education` is a single `0–100` scalar (`core:stat:education`). `v0.4` replaces the flat scalar with a structured credential and research track while preserving backward compatibility with `core:stat:education` as an aggregate competence score:

### 2.1 Educational Stages & Tracks
1. **Primary & Secondary School (`Age 6–17`)**:
   - Focus tracks chosen at Age 14: `STEM`, `Economics & Business`, `Humanities & Law`, `Trades & Engineering`.
   - Graduation Exam score determines admission & scholarship tiers for higher education.
2. **Post-Secondary Paths (`Age 18+`)**:
   - **Vocational / Trade Certification** (1–2 years, low tuition, fast entry to technical & local business sectors).
   - **Bachelor's Degree** (3–4 years, major-specific bonuses + student loan or merit scholarship options).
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
   - Matched to your current city, education track, and work history with high acceptance/survival probability (`65%–85%`).
2. **Stretch Option (1 choice)**:
   - Higher salary or faster-growing sector with moderate risk (`40%–60%`) and greater upfront effort.
3. **Dream Option (1 choice, Personality-Aligned)**:
   - Dynamically generated from your **Personality Traits + Education** (e.g., `Curious + STEM` -> *Join an early-stage AI research lab*; `Ambitious + Risk-Taker` -> *Bootstrap a disruptive deep-tech spinout*; `Empathetic` -> *Lead a regional healthcare initiative*).
   - Higher failure risk (`20%–35%`), higher stress if it fails, transformative upside & major stress relief if it succeeds.

---

## 4. Planned Delivery Sequence (Atomic `v0.4` Iterations)

1. `v0.4a`: Congenital Genetics + Opposing Personality Traits + Inheritance + Trait-Aligned Stress engine & tests.
2. `v0.4b`: Structured Education Tracks (Vocational/BS/MBA/PhD), Tuition/Scholarships, and Degree-gated Jobs & Businesses.
3. `v0.4c`: Scientist Career Ladder, Research Grants, Patents, and Tech-Wave Breakthrough events.
4. `v0.4d`: Narrative Job-Hunt & Venture-Creation Campaign Events with Likely / Stretch / Dream options + TUI modals & playthrough QA.
