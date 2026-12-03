# Worldline Multi-Version Product Roadmap (`v0.4` – `v0.8`)

- **Status:** Active Master Plan (focused exclusively on modern-world simulation depth & TUI craft; multi-client Web/Godot, historical, and Sci-Fi packs are explicitly out of scope for now)
- **Baseline:** `v0.4` complete on `main` (deterministic 128-bit SFC kernel, 186-country/1,080-city SimLOD + `worlddata.sqlite` v2, Age 0–Succession + Cause of Death, Visual Guidelines & Nerd Font icons, run debug logs, post-redenomination scaling, BLS/OECD tapered raises & UNESCO education calibration).
- **Design Principle:** Zero kernel rewrites. Every milestone preserves 100% bit-exact determinism (`TestDeterminism -count=5`), SFC ledger conservation (`VerifyConservation()`), bilingual `en`/`ru` `packcheck` parity, and per-package coverage gates.

---

## 1. Release Split Overview

| Release | Codename | Primary Goal | Key Deliverables |
| :--- | :--- | :--- | :--- |
| **`v0.4` (Done)** | **Clarity, Craft & Empirical Data** | Visual polish, transparent mortality, real open-data calibration | Visual Guidelines, optional Nerd Font icons (`--nerd-fonts` / `[V]`), explicit Cause of Death, run debug logs, post-redenomination wage scaling fix, empirical open-data calibration ETL (`worlddata.sqlite` v2, BLS/OECD raise decay, UNESCO education speeds) |
| **`v0.5`** | **Hidden RPG Core, Birth Speeds & Soft Caps** | Individual character variability & anti-snowball curves | 5 hidden birth-seeded RPG attributes (`INT`/`PHY`/`CHA`/`WIL`/`LCK`), continuous birth stat speeds, smooth soft-cap diminishing returns & over-cap decision friction, congenital talents/flaws/fortunes (`Sports Talent`, `Charming`, `Lame`, `Lucky`/`Unlucky`, etc.), childhood discovery reveals, opposing personality axes & trait-aligned stress |
| **`v0.6`** | **Education, Career Ladders & Categorized Opportunities** | Deep, probabilistic progression | Multi-stage education (non-guaranteed per-country schooling, stochastic exams, Vocational/BS/MBA/PhD, scholarships, stochastic child education), multi-rung career ladders (`Junior -> Executive` + **Path of the Scientist**) with data-tuned salary ceilings & raise curves, distinct Opportunity pools (Career / University / Business / Life) & Likely/Stretch/Dream campaigns |
| **`v0.7`** | **Migration/Visas, Relationships, Traits, Housing & Health** | Realistic life constraints, family & property depth | Reason-gated relocation (`Work`/`Student`/`Marriage`/`Investor`/`Citizenship`/`Asylum`), multi-generational birth family tree & organic friendships, relationship-gated stochastic marriage, WHO-calibrated illnesses/injuries & wellness actions, dynamic earned personal traits (e.g. `Scholar`, `Athletic`, `Sociable`), and residential housing deepening (parents/roommates, rent tiers, mortgages, landlord leasing) |
| **`v0.8`** | **Global Macro Shocks, Commercial Real Estate, Crime/Jail & Disasters** | High-stakes macro, commercial property & world realism | Global economic regimes & cross-border contagion (inflation COLA / real-wage erosion, energy/commodity shocks, financial/credit crises, tariff wars, sovereign debt haircuts, housing boom/bust cycles); commercial & non-residential real estate (offices, retail, warehouses, industrial); street & white-collar criminal paths + full Justice/Jail system; geo-calibrated natural disasters & regional social shocks; Russian 6-case grammatical inflection |

```mermaid
flowchart LR
    V04["v0.4 Clarity & Open Data (Done)"] --> V05["v0.5 Hidden RPG Stats & Soft Caps"]
    V05 --> V06["v0.6 Education, Ladders & Opp Pools"]
    V06 --> V07["v0.7 Visas, Marriage & Health Arcs"]
    V07 --> V08["v0.8 Global Macro, Crime/Jail & Disasters"]
```

---

## 2. Requirements Traceability Matrix (Zero-Drop Guarantee)

Every requested feature is assigned to an exact milestone, package boundary, and verification gate:

| # | User Requirement | Target Milestone | Primary Modules | Verification Gate |
| ---: | :--- | :---: | :--- | :--- |
| 1 | Explicit death reasons shown to player | **`v0.4a`** | `internal/domain/modern`, `internal/systems/household`, `internal/sim/queries.go`, `internal/tui/endscreen.go` | Unit test per death cause + `en`/`ru` `packcheck` + End-Screen screenshot |
| 2 | Visual guidelines + optional Nerd Font icons (`--nerd-fonts` / in-game toggle) | **`v0.4b`** | `docs/design/VISUAL_GUIDELINES.md`, `internal/tui/{styles,icons,model,hud,desk}.go`, `cmd/worldline` | `layout_test.go` across ASCII/Unicode/Nerd + `tuishot` visual inspection |
| 3 | Tune salaries, raises, education speeds & initial talents from open data | **`v0.4c`** | `tools/ingest`, `tools/balance`, `packs/modern-2026/*.yaml`, `docs/engineering/DATA_SOURCES.md` | Offline ETL parser tests + `make balance` curves + license attribution check |
| 4 | Birth-seeded stat/chance speeds (`Sports Talent`, `Lame`, `Unlucky`, `Charming`, etc.) | **`v0.5a`** | `internal/domain/modern`, `internal/statsdb`, `internal/systems/{household,career,events}` | Distribution chi-square/bounds tests + childhood discovery playthrough |
| 5 | Hidden RPG core stats + per-character soft caps & diminishing returns | **`v0.5b`** | `internal/domain/modern`, `internal/statsdb/softcap.go`, `internal/systems/{career,household}` | Soft-cap monotonicity test (`INT=5` vs `INT=16`) + `make balance` envelope chart |
| 6 | Opposing personality axes & trait-aligned stress | **`v0.5c`** | `internal/systems/events`, `packs/modern-2026/storylets.yaml` | Trait conflict/affinity stress tests + 100y soak |
| 7 | Structured education, per-country stochastic school attendance & child education odds | **`v0.6a`** | `internal/systems/education`, `internal/sim/commands_education.go`, `packs/modern-2026/geography.yaml` | Country enrollment, exam & admission odds parity tests + Scenario 6 update |
| 8 | Multi-rung career ladders with data-tuned promotion/raise chances & Scientist path | **`v0.6b`** | `packs/modern-2026/careers.yaml`, `internal/systems/career`, `internal/sim/commands_modern.go` | Ladder promotion/demotion/raise tests + `make balance` ceiling audit |
| 9 | Distinct Career, University, Business & Life Opportunity pools + Likely/Stretch/Dream campaigns | **`v0.6c`** | `internal/systems/opportunities`, `internal/sim/commands_modern.go` | Pool diversity & pacing tests + playthrough telemetry |
| 10 | Universal stochasticity ("almost everything has a chance") | **`v0.6`–`v0.7`** | `internal/statsdb/odds.go`, all `Plan/Execute` handlers | `Plan.Odds` transparency audit + zero-exploit clamp tests |
| 11 | Reason-gated relocation & visa system (work, study, marriage, investor, citizenship, asylum) | **`v0.7a`** | `internal/systems/migration`, `internal/sim/commands_modern.go` | Eligibility rejection & visa approval odds tests |
| 12 | Birth family tree (parents, siblings, grandparents, aunts/uncles), organic friendships & relationship-gated stochastic marriage | **`v0.7b`** | `internal/systems/social`, `internal/sim/{bootstrap,commands_social}.go` | Family graph generation, classmate/coworker growth & marriage odds tests |
| 13 | Health events, illnesses, injuries, wellness actions & 3-way consequential event rebalance (constructive / neutral / reckless + burnout ignore -> health wear cascade) | **`v0.7c`** | `internal/systems/{health,events}`, `packs/modern-2026/storylets.yaml`, `docs/design/EVENTS_CATALOG.md` | WHO morbidity incidence, burnout cascade & 3-way storylet audit tests |
| 14 | Dynamic earned personal traits driven by character development & habits (`Scholar`, `Athletic`, `Sociable`, etc.) | **`v0.7d`** | `internal/domain/modern`, `internal/systems/{household,events,social}`, `packs/modern-2026/locale/*.yaml` | Developmental trait unlock/evolution tests + modifier provenance audit |
| 15 | Housing, real estate, consumer credit & durable assets lifecycle: parents/roommates, rent, mortgages, auto/electronics installment loans, landlord/commercial property, item trade-ins/upgrades/repairs/renovation, leasing & expanded everyday catalog | **`v0.7e`–`v0.8a`** | `internal/systems/{housing,household,business}`, `internal/sim/commands_housing.go`, `packs/modern-2026/items.yaml` | Lease/mortgage/loan/landlord/commercial/trade-in SFC conservation & 100y soak tests |
| 16 | Global macro shocks, inflation COLA / real-wage erosion, financial crises, trade wars & housing cycles | **`v0.8a`** | `internal/systems/{macro,policy,markets,career}`, `internal/sim/queries.go` | Contagion/energy-shock/COLA conservation & 100y soak tests |
| 17 | Criminal paths & expanded Justice/Jail system (offenses, arrest, prison events, record) | **`v0.8b`** | `internal/systems/legal`, `internal/systems/crime`, `internal/sim/commands_crime.go` | Crime risk/sentencing/record-bar tests + 100y soak |
| 18 | Geo-calibrated natural disasters (earthquakes, tsunamis, floods) & regional social events (child labor, strikes) | **`v0.8c`** | `internal/systems/hazards`, `packs/modern-2026/{geography,storylets}.yaml` | Hazard-zone weighting test + regional social event trigger tests |
| 19 | Russian 6-case grammatical inflection (`nom`/`gen`/`dat`/`acc`/`ins`/`pre`) for toponyms & names | **`v0.8d`** | `internal/i18n`, `packs/modern-2026/locale/ru.yaml` | Russian declension table & irregular toponym unit tests |
| 20 | Book-style literary narrative Life Chronicle (chaptered prose biography instead of flat computer log) | **`v0.8e`** | `internal/sim/narrative.go`, `internal/tui/{desk,lifereview}.go`, `packs/modern-2026/locale/*.yaml` | Multi-chapter biography coherence & EN/RU parity tests |

---

## 3. Detailed Milestone Specifications

### `v0.4` — Clarity, Craft & Empirical Open-Data Calibration
- **`v0.4a` Cause of Death & Mortality Clarity**:
  - Add `DeathCauseKey string` and `DeathCauseDetail string` to `PersonComponent` (`internal/domain/modern/components.go`).
  - Attribute concrete causes in `household.System` (and future `health`/`hazards` systems): `natural_old_age`, `chronic_burnout`, `health_failure` (extended in `v0.7`/`v0.8` with `cardiovascular`, `acute_illness`, `accident`, `earthquake`, `tsunami`).
  - Surface localized Cause of Death prominently in `LifeStory` chronicle, `QueryLifeSummary`, `RenderEndScreen`, and Markdown `LifeReview`.
- **`v0.4b` Visual Guidelines & Optional Nerd Font Icon Mode**:
  - Codify layout, typography, frame, color-token, and icon rules in [`docs/design/VISUAL_GUIDELINES.md`](../design/VISUAL_GUIDELINES.md).
  - Add `--nerd-fonts` CLI flag (`cmd/worldline`) and live in-game icon mode toggle (`Unicode` default, `Nerd Fonts` opt-in, `ASCII` fallback), respecting 2-cell Nerd Font trailing space invariant and `ansi.StringWidth` cell-width accuracy.
- **`v0.4c` Empirical Open-Data Calibration**:
  - Extend `tools/ingest` with offline parsers for verified open datasets documented in [`docs/engineering/DATA_SOURCES.md`](../engineering/DATA_SOURCES.md):
    - **Wages & Raises**: ILOSTAT (`COND` / `SDG_0851` ISCO-08 wages, CC BY 4.0) + BLS OEWS (U.S. Public Domain) + Eurostat SES -> recalibrate `packs/modern-2026/careers.yaml` wage bands, ladder ceilings, and age/tenure raise decay (front-loaded early career `+5–8%/yr`, tapering to `+1–3%/yr` near ceiling).
    - **Education Speeds & Talent Dispersion**: UNESCO UIS API (CC BY 4.0) + OECD PISA score dispersion (`mean=500, SD=100` mapped onto latent cognitive distributions) -> calibrate schooling velocity, tertiary completion rates, and birth attribute standard deviations.
    - **Health, Disasters & Social Baselines**: WHO GHO OData API (CC BY 4.0), USGS Earthquake / NOAA Tsunami (Public Domain), UNODC Justice Statistics, ILO Child Labour (CC BY 4.0) -> store country/city hazard and demographic parameters in `worlddata.sqlite`.

### `v0.5` — Hidden RPG Core Stats, Birth Speeds, Soft Caps & Personality
Full specification in [`V04_CHARACTER_GENETICS_EDUCATION_EVENTS_PLAN.md`](./V04_CHARACTER_GENETICS_EDUCATION_EVENTS_PLAN.md) (Sections 1 & 2):
- **5 Hidden Birth-Seeded RPG Attributes (`1–20`, mean `10`, SD `3`, birth clamp `[3, 18]`, congenital range `[1, 20]`)**:
  - `INT` (Intellect): Education & research soft cap + learning rate.
  - `PHY` (Physique): Athletic/fitness soft cap + health wear resilience + sports track eligibility.
  - `CHA` (Charisma): Reputation & social bond soft cap + interview/marriage/negotiation odds.
  - `WIL` (Willpower): Personal `BandwidthCap` (`85–115`) + stress gain/recovery speed.
  - `LCK` (Fortune): `LuckBias` (`[-0.12, +0.12]`) + windfall vs setback storylet weight ratio.
- **Per-Character Soft-Cap Diminishing Returns**:
  - `SoftCap_edu = clamp(30 + 3.2 * INT, 35, 94)` (e.g., `INT=5 -> 46`, `INT=10 -> 62`, `INT=16 -> 81`).
  - For `S > SoftCap`, positive stat gains scale by `GainMult = max(0.08, 1 / (1 + ((S - SoftCap) / 10)^1.6))`: `50%` speed at `+10` over cap, `25%` at `+20`, `15%` at `+30`, `8%` floor at `+45+`.
  - **Over-Cap Decision Friction**: Attempting roles, degrees, or breakthroughs above your soft cap adds `+1–2m` Decision Queue preparation time, `+3–6` extra Stress, and a `-0.005 * (Req - SoftCap)` odds penalty (clamped `-0.18`).
- **Visibility**: Hidden in Normal mode (inferred via childhood discovery events & `"Progress slowing"` inspect hints); fully exposed & editable in Sandbox mode and `tools/balance`.
- **Congenital Archetypes & Inheritance**: `Sports Talent`, `Charming`, `Prodigy`, `Quick`, `Robust`, `Calm`, `Lucky` vs `Frail`, `Lame`, `Slow Learner`, `Socially Awkward`, `High-Strung`, `Unlucky`, with mean-reverting parental inheritance (`0.75 * avg(parents) + 0.25 * 10 + Normal(0, 2.2)`).

### `v0.6` — Structured Education, Career Ladders & Categorized Opportunities
- **Structured Education, Per-Country School Attendance & Child Schooling Odds**:
  - **Non-Guaranteed School Enrollment**: Attending Primary (`Age 6`) and Secondary (`Age 12`) school is probabilistic per country using UNESCO UIS net enrollment baselines (e.g., ~99% DEU/JPN/USA/SGP, ~92% TUR, ~65–72% NGA), shifted by household wealth decile (`wealthy` `+18%`, `working_class` `0%`, `struggling` `-15%`) and regional child-labor pressure — with night-school, community-grant, and adult catch-up options so non-enrolled youth are never soft-locked.
  - Secondary focus (`STEM`, `Economics`, `Humanities`, `Trades`, `Athletics`), stochastic graduation exams, Vocational/BS/MBA/PhD admissions & merit/athletic scholarships.
  - **Child Education Outcomes**: Parents choose funding/tutoring/public vs private school; child enrollment, academic progression, and university admission run genuine stochastic rolls weighted by child's hidden `INT`, family support, and regional school access.
- **Multi-Rung Career Ladders**:
  - Replace flat roles with 5-rung ladders per sector (`Entry -> Junior -> Mid -> Senior -> Lead/VP/Executive`) plus the **Scientist Track** (`Research Assistant -> Postdoc -> Principal Investigator -> Lab Director`), each rung defining empirical `wage_mult` range, soft-cap requirement, promotion chance (weighted by performance, tenure, `CHA`/`INT`, firm health, `LuckBias`), and layoff/restructuring hazard.
- **Categorized Opportunity Pools & Narrative Campaigns**:
  - Separate generators with independent pacing budgets: **Career** (headhunters, internal promotions, fellowships), **University** (scholarships, exchange programs, lab seats), **Business** (co-founder pitches, distressed buyouts, franchises), and **Life/Migration** (expat postings, cultural grants, community leadership).
  - Job Hunt & New Venture campaigns present **Likely / Stretch / Dream** options tailored to personality traits and hidden talents.

### `v0.7` — Reason-Gated Relocation, Stochastic Relationships & Health Arcs
- **Visa & Relocation Eligibility (`internal/systems/migration`)**:
  - Cross-border `CmdRelocate` requires at least one verified legal pathway:
    1. **Citizenship / Free-Movement Bloc** (e.g., domestic city or EU/Schengen intra-bloc — automatic, no visa roll).
    2. **Work Sponsorship** (accepted job offer in target country with sponsorship odds).
    3. **Student Visa** (active admission to target-country university).
    4. **Family / Marriage Visa** (married to citizen/resident of target country).
    5. **Investor / Golden Visa** (liquid capital or property threshold in target country).
    6. **Humanitarian / Asylum** (triggered by war, acute political instability, or severe natural disaster in home country).
  - Visa applications queue in Decision Queue (`2–4 months`) with transparent approval odds (`statsdb.ComputeOdds`) penalized by criminal records or bilateral tension.
- **Multi-Generational Birth Family Tree & Organic Friendship Circle (`v0.7.0` + `v0.7b` — `internal/systems/social`, `internal/sim/bootstrap.go`)**:
  - **Extended Birth Family**: Spawn realistic living birth family at character creation (Mother, Father, `0–2` Siblings, `1–3` Grandparents, `1–2` Aunts & Uncles) with shared surnames in EN/RU, country-calibrated generational ages, zero-decay family bonds, blood-relative marriage blocks, parental financial support, bereavement & inheritance events, and family reunion/conflict interactions.
  - **Organic Friendship Formation**: Expand social circles naturally across life stages — childhood classmates (Ages `6–17`), university/degree peers, workplace colleagues, and neighborhood/community contacts (up to 8 living friends) — replacing the sparse static 2-contact start.
- **Higher Education Degree Systems & Event-Driven Job Search (`v0.7b` — `internal/domain/modern`, `internal/systems/{education,career,opportunities}`, `packs/modern-2026/`)**:
  - **Country-Specific Degree Tiers**: Model authentic national higher-education structures (`High School`, `Vocational`, `Associate's`, `Bachelor's`, `Master's`, Russian `Специалитет`, German `Diplom`/`Staatsexamen`, `PhD`) mapped directly to each country's professional licensing and job requirements.
  - **Event-Driven Job Search + Field-of-Study Matching**: Clicking `[H: Job Hunt]` resolves into a structured Job Search Results event listing current openings strictly filtered by BOTH **country-specific degree tier** and **academic major / specialization** (e.g., Engineering graduates receive engineering/tech openings rather than medical or unrelated executive roles), building on `v0.7.0`'s strict rung-progression and hard degree-prerequisite gates.
- **Categorized Character Actions Hub (`v0.7` UI — `internal/tui/`)**:
  - Visible, categorized, mouse-clickable menu of everything the character can do right now across broad life domains: **Education**, **Career & Job Search**, **Relationships & Dating**, **Finance & Credit**, **Business & Investing**, **Shopping & Housing**, **Wellness & Rest**, and **Travel & Relocation** — with live upfront `Preview()` availability/affordability gating (`available` vs `locked` with explicit unlock reasons).
- **Relationship-Gated Stochastic Marriage (`internal/systems/social`)**:
  - Remove automatic stranger-spawning marriage. Requires an existing living adult contact with `Trust >= 65` (and courtship/dating stage).
  - Proposal runs through `statsdb.ComputeOdds` (Trust, `CHA`, shared city, trait compatibility, financial stability, `LuckBias`, clamped `[0.15, 0.92]`); rejection causes temporary trust/stress hit rather than hard lock.
- **Health, Illness, Injury, Burnout Cascades & 3-Way Event Standard (`v0.7c` — `internal/systems/{health,events}`, `packs/modern-2026/storylets.yaml`, [`EVENTS_CATALOG.md`](../design/EVENTS_CATALOG.md))**:
  - WHO GHO-calibrated monthly incidence of acute illnesses (flu, pneumonia, infectious disease by regional sanitation/income), chronic conditions (hypertension, burnout-induced cardiovascular risk), and accidents/injuries (can induce temporary disability or permanent `Lame` condition).
  - **Ignoring Burnout Warnings -> Escalating Health Wear**: building on `v0.6`'s ignore/push-through choices on `burnout_warning` and `stress_overwork_crisis`, ignoring exhaustion puts the warning on cooldown so players can genuinely burn out, elevating monthly health degradation and increasing the probability of negative medical/breakdown events.
  - **Stress Management as the Core Gameplay Loop (`v0.7c`)**: comprehensive stress rebalance across EVERY storylet, opportunity, career/study grind, and life action (tracked in [`EVENTS_CATALOG.md`](../design/EVENTS_CATALOG.md)) — productive/ambitious actions (including leading civic initiatives like `community_project`, exams, overtime, scaling ventures) consistently build Stress, while deliberate rest, vacations, hobbies, delegation, and wellness actions are required to manage it, giving the game genuine turn-to-turn tension and trade-offs.
  - **3-Way Consequential Storylet Design Standard & Trade-Off Symmetry**: audit and expand all interactive storylets (tracked in `docs/design/EVENTS_CATALOG.md`) so every major event offers (1) a constructive/better option, (2) a neutral "let it ride" option, and (3) a reckless/harmful option — and even constructive/childhood choices carry real opportunity-cost trade-offs (e.g., heavy reading/study -> less physical health/stamina; heavy athletics -> less study/education time; heavy socializing -> slower academics/cash).
  - **Negative Habits, Addictions & Youth Behavioral Arcs**: dynamic start/quit/relapse mechanics for **smoking**, **alcohol/heavy drinking**, and **substance abuse** (short-term stress relief or peer approval traded against recurring cash cost, accelerating health/longevity wear, work/study penalties, and rehab/cessation challenges), plus **youth peer pressure, bad company, and truancy/skipping school** linking organically into `v0.8b` criminal paths.
  - Active **Relaxation & Wellness** decisions (`Take Vacation`, `Join Sports Club`, `Therapy / Counseling`, `Preventive Health Screening`, `Medical Leave`) providing structured stress relief, illness risk reduction, and recovery speed boosts.
- **Dynamic Earned Personal Traits (`v0.7d` — `internal/domain/modern`, `internal/systems/{household,social,events}`)**:
  - Distinct from birth-seeded innate attributes (`INT`/`PHY`/`CHA`/`WIL`/`LCK`) and childhood congenital traits: characters organically **earn, upgrade, and lose** developmental personal qualities based on sustained stats, habits, and life history:
    - **Intellectual**: high sustained education/degrees/research -> `Bookish` -> `Scholar` / `Erudite` (`Умный` / `Эрудит`) (+research/exam/interview affinity).
    - **Physical & Wellness**: sustained athletics/sports club/high health -> `Active` -> `Athletic` / `Healthy` (`Спортивный` / `Здоровый`) (-illness risk, +stamina/longevity).
    - **Social & Leadership**: heavy networking, deep friendship/family circle, high reputation -> `Sociable` -> `Charismatic` / `Well-Connected` (`Общительный` / `Харизматичный`) (+referral/promotion/marriage odds).
    - **Work & Ambition**: sustained career grind, promotions, business scaling -> `Disciplined` / `Workaholic` / `Entrepreneurial` (`Дисциплинированный` / `Трудоголик` / `Предприимчивый`).
    - **Financial & Lifestyle**: disciplined saving/frugal years -> `Thrifty` (`Бережливый`); active investing/portfolio management -> `Shrewd Investor` (`Опытный инвестор`); luxury spending -> `Bon Vivant` (`Гедонист`).
    - **Stress & Psychological Wear**: prolonged high stress or repeated burnout -> `Anxious` / `Burned Out` (`Тревожный`) — reversible via sustained recovery/wellness habits.
    - **Civic & Community**: volunteer/community leadership/mentorship -> `Altruistic` / `Mentor` (`Отзывчивый` / `Наставник`).
  - Traits evolve deterministically on annual habit counters (preventing noisy single-tick flip-flopping) and surface in `About You`, `Life Story`, and Action Preview odds factors.
- **Reputation HUD Progress Bar & Deepened Mechanical Impact (`v0.7d` — `internal/tui/{hud,desk}.go`, `internal/systems/{career,opportunities,social,politics,legal}`)**:
  - **Visible HUD & Profile Gauge**: surface Reputation (`-100..+100`) prominently with a progress bar alongside Health, Stress, and Education in the top HUD and `About You` panel (with clear negative/neutral/prestigious color states) instead of hiding it inside Career & Money.
  - **Concrete Gameplay Impacts**: deepen and surface how Reputation shapes outcomes across systems — job interview & senior promotion odds, headhunter / Dream-tier opportunity spawn rates, co-founder / business customer trust & credit underwriting, marriage & friendship acceptance, policy lobbying influence, and severe Reputation penalties from public scandals, fraud, or criminal convictions (`v0.8b`).
- **Housing & Residential Real Estate Deepening (`v0.7e` — `internal/systems/housing`, `internal/sim/commands_housing.go`)**:
  - **Living Arrangements**:
    1. **Living with Parents / Family Home**: default for minors and optional low-cost arrangement for young adults (saves rent at a mild independence/social trade-off).
    2. **Shared Housing / Roommates**: split urban rent (`45%–60%` of solo lease) with organic roommate contacts, mild stress variance, and social networking upside.
    3. **Solo Renting (Leases)**: tiered rental apartments/houses (`Studio` / `1BR` / `Family Flat` / `Penthouse`) with fixed-term lease renewals, security deposits, and city `RentIndex` adjustments.
  - **Home Ownership, Mortgages & Consumer Credit / Installment Loans**:
    - Buy primary residences or additional residential units either in cash or via **fixed-rate / variable-rate mortgages** (down payment `10%–25%`, DTI/credit underwriting, monthly amortization, early payoff, refinancing on rate cuts, property taxes & maintenance upkeep).
    - **Consumer Credit & Installment Financing**: allow buying items you cannot afford upfront in cash via **auto loans** (vehicles), **installment loans** (smartphones, laptops, workstations, appliances), and **personal cash loans** — priced directly off the country's Central Bank `PolicyRate` + personal `CreditScore` with strict DTI checks and credit-history impact (directly linking central bank rate news to everyday borrowing costs!).
  - **Landlord Leasing (Renting Out Owned Units)**:
    - Convert any owned non-primary unit into a **rental property** (tenant search & vacancy risk, lease yield tracking city `RentIndex`, self-managed bandwidth cost vs property-management agency fee, tenant default/repair events).
- **Commercial & Non-Residential Real Estate (`v0.8a` expansion — paired with Macro Housing Cycles)**:
  - Purchasable & leasable **non-residential assets**: small retail storefronts, office suites, logistics warehouses, and industrial/mixed-use plots with distinct **cap rates**, multi-year commercial NNN leases, GDP/recession vacancy sensitivity, commercial mortgages, and direct cost-reduction synergy when housing the player's own businesses (`FirmComponent`).
- **Personal Assets, Durable Goods Lifecycle & Expanded Everyday Catalog (`v0.7e` — `packs/modern-2026/items.yaml`, `internal/sim/commands_modern.go`, `internal/tui/items_view.go`)**:
  - **Expanded Everyday Basic Goods & Youth Pocket-Money Spending (Age `12+`)**: add accessible everyday tiers beyond `used_laptop` — entry/flagship smartphones, bicycle / e-bike, transit pass, basic work wardrobe, home workstation/appliances, used vs new cars, and gym/wellness gear — and allow teens age `12+` to earn/receive pocket money and buy age-appropriate everyday items (phones, bikes, books, hobby/sports gear, transit passes) rather than gating the entire shop behind age `18`.
  - **Condition, Maintenance, Repair & Renovation**: durable items and properties accrue realistic wear over time; players can repair electronics/vehicles, upgrade phones/PCs/cars, and renovate owned apartments/homes to restore condition, increase comfort, and raise resale/rental value.
  - **Trade-In & Tier Upgrades**: direct upgrade/swap workflow (e.g., trading in an older phone, laptop, car, or apartment toward a newer tier with automatic residual trade-in credit alongside existing `[S]` resale).
  - **Asset Leasing / Sharing**: allow renting out eligible idle personal assets (e.g., vehicle leasing/car-sharing, spare studio/pro equipment) alongside residential and commercial property rentals.
- **Full Monthly Cashflow & Passive Income Breakdown Panel (`v0.7e` — `internal/sim/queries.go`, `internal/tui/{desk,views,items_view}.go`)**:
  - Dedicated itemized **Total Monthly Cashflow** breakdown showing every active income stream in real time (Career Salary, Residential & Commercial Rental Income per property, Business Distributions/Profits, Equity Dividends, Sovereign Bond Coupons, Asset Leasing) alongside every outflow (Income Tax, Rent/Mortgages, Daily Living, Item/Property Upkeep, Debt Service) and exact Net Monthly Cashflow.

### `v0.8` — Global Macro Shocks, Criminal Paths/Jail & Nature/Regional Social Events
- **`v0.8a` Global Economic Cycles, Inflation Realism & Cross-Border Contagion (`internal/systems/{macro,policy,markets,career}`)**:
  - *(Builds directly on live `v0.1`–`v0.4` CPI compounding, inertial Taylor-rule central banks, PPP/UIP FX, atomic 1,000:1 redenomination, and sovereign bonds.)*
  - **Inflation & Real-Wage Mechanics**: Partial employer annual inflation COLA pass-through (`55%–80%` of annual CPI depending on firm health/sector), player `Negotiate COLA Raise` action, and real vs nominal purchasing-power readout in Budget & Portfolio views so players actively feel cash erosion and inflation hedges.
  - **Synchronized Global Macro Regimes & Shocks**:
    1. **Global Energy / Commodity Shocks**: Spikes oil/gas prices — energy exporters (`NGA`) experience export booms while net importers (`DEU`, `JPN`, `TUR`) absorb stagflation shocks.
    2. **Global Financial & Credit Crises**: Cross-border equity drawdown, widened bank lending spreads, tighter DTI/DSCR credit standards, and synchronized layoff waves across trade-linked countries.
    3. **Trade Wars, Dynamic Tariffs & Supply-Chain Disruptions**: Escalating bilateral tariffs and sanctions hitting corporate margins, consumer goods CPI, and export-heavy sectors.
    4. **Sovereign Debt Crises & Currency Runs**: Extreme instability/inflation triggers IMF austerity packages, sovereign bond haircut risk, rapid FX devaluation, and capital controls.
    5. **Real-Estate Boom/Bust & Rent Cycles**: Interest-rate sensitivity on `PropertyIndex` and `RentIndex` (housing crunches push urban rents above headline CPI; rate hikes cool property valuations and variable-rate refinancing).
    6. **Global Supply / Pandemic Shocks**: Integrates with `v0.7c` Health — sudden GDP contraction, remote-work expansion, temporary border/visa freezes, and post-stimulus inflation waves.
- **`v0.8b` Criminal Paths & Full Justice System (`internal/systems/crime` + `internal/systems/legal`)**:
  - Optional illicit paths across risk tiers: street/opportunistic crime (low capital, high arrest odds), organized smuggling/fencing, and white-collar fraud/insider trading/embezzlement (high payout, compliance audit + indictment risk).
  - Every illicit action displays transparent **Success Odds** and **Detection/Arrest Risk**. Arrest triggers booking -> bail/counsel -> plea bargain vs trial -> scaled sentence (`6 months` to `15 years`).
  - **Prison Gameplay Loop**: Incarcerated characters experience dedicated prison events (study/GED, workshop labor, yard conflict, health wear, parole hearings) and exit with a **Criminal Record** flag affecting visa eligibility and formal career background checks (expungeable after clean years or legal counsel).
- **`v0.8c` Geo-Calibrated Natural Disasters (`internal/systems/hazards`) & Regional Social Reality Events**:
  - City hazard profiles calibrated from USGS/NOAA/EM-DAT: seismic zones (`Tokyo`, `Istanbul`), coastal tsunami risk, river/monsoon floods, severe heatwaves/droughts.
  - Events affect property values, business uptime, infrastructure, personal injury/mortality odds, insurance payouts, and asylum/relocation triggers.
- **Regional Social Reality Events (`packs/modern-2026/storylets.yaml`)**:
  - Calibrated from ILO Child Labour & World Bank poverty indicators: distressed low-income households in high-informality regions face tough trade-offs (e.g., child work vs keeping youth in school with severe cash crunch), alongside general strikes, transit shutdowns, housing squeezes, and community mutual-aid events.
- **Russian Grammatical Case Inflection & Localization Polish (`v0.8d` — `internal/i18n`, `packs/modern-2026/locale/ru.yaml`)**:
  - Add 6-case Russian declension support (`nom`/`gen`/`dat`/`acc`/`ins`/`pre`, e.g., `{{.Country|pre}}` -> `"в Германии"`, `{{.City|pre}}` -> `"в Берлине"`, `{{.Target|ins}}` -> `"с Анной"`) backed by explicit pack/worlddata overrides for irregular toponyms/names (e.g., `США`, `Токио`, `Осло` indeclinable) plus deterministic morphological fallback rules, eliminating nominative-case templates like `"в Германия"` / `"в Берлин"`.
- **Literary Book-Style Life Chronicle (`v0.8e` — `internal/sim/narrative.go`, `internal/tui/{desk,lifereview}.go`)**:
  - Transform the Life Story feed from a flat computer event log (`YYYY-MM (Q#) · Category — Event`) into a readable, chaptered literary biography organized by life chapters (*Early Years*, *School & Youth*, *Building a Career*, *Family & Ambition*, *Prime Years*, *Legacy*), weaving consecutive events into cohesive prose paragraphs with varied phrasings, emotional/consequence continuity, and a dedicated Book / Memoir reader & export mode.
