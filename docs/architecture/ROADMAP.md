# Worldline Multi-Version Product Roadmap (`v0.4.0` – `v0.16.0`)

- **Status:** Active Master Plan (focused exclusively on modern-world simulation depth & TUI craft; multi-client Web/Godot, historical, and Sci-Fi packs are explicitly out of scope for now)
- **Versioning Policy:** Strictly atomic dotted SemVer (`v0.7.0`, `v0.8.0`, …, `v0.16.0`; sub-releases use dotted patches `v0.8.1`, `v0.8.2` — no letter suffixes).
- **Current Baseline:** `v0.7.0` complete (`SimVersion = "0.7.0"` — deterministic 128-bit SFC kernel, 186-country/1,080-city SimLOD + `worlddata.sqlite` v2, Age 0–Succession + Cause of Death, Visual Guidelines & Nerd Font icons, hidden RPG attributes & soft caps, UNESCO/ILO education & 24 multi-rung careers, Birth Family Tree & organic friendships, dynamic positive & negative earned traits, Reputation HUD gauge, hard degree & rung-capped job progression, stress core loop foundation & paid storylet gating).
- **Design Principle:** Zero kernel rewrites. Every milestone preserves 100% bit-exact determinism (`TestDeterminism -count=5`), SFC ledger conservation (`VerifyConservation()`), bilingual `en`/`ru` `packcheck` parity, per-package coverage gates, and user-approved balance envelopes ([`BALANCE_METHODOLOGY_RESEARCH.md`](../design/BALANCE_METHODOLOGY_RESEARCH.md)).

---

## 1. Atomic SemVer Release Sequence

| Release | Codename | Status | Primary Scope |
| :--- | :--- | :---: | :--- |
| **`v0.4.0`** | **Clarity, Craft & Empirical Data** | Done | Visual Guidelines, optional Nerd Font icons, explicit Cause of Death, run debug logs, post-redenomination scaling, `worlddata.sqlite` v2 ETL |
| **`v0.5.0`** | **Hidden RPG Core, Birth Speeds & Soft Caps** | Done | 5 hidden birth-seeded RPG attributes (`INT`/`PHY`/`CHA`/`WIL`/`LCK`), per-character soft caps, congenital talents/flaws & parental inheritance, opposing personality axes & trait-aligned stress |
| **`v0.6.0`** | **Education, Career Ladders & Opp Pools** | Done | UNESCO/ILO per-country stochastic schooling, 4 degree tiers & scholarships, 24 multi-rung careers + Scientist track, categorized Opportunity pools, proactive UI gating, `EVENTS_CATALOG.md` |
| **`v0.7.0`** | **Family Tree, Earned Traits, Career Gating & Stress Loop** | Done | Multi-generational birth family tree & organic friendships, 10 dynamic positive/negative earned traits, Reputation HUD bar & `[Sandbox]` pill, age/exposure-gated Desk news, Launch Screen UX fixes (`[V: Icons]`, single `[L: EN/RU]`), rung-capped & hard degree-gated job progression, empty Job Search Board until `[H: Job Hunt]`, slower pacing, 3-way youth storylets, stronger exam stress & nerfed `FocusRecover`, paid storylet gating & `[U: Диплом/Вуз]` tuition gating |
| **`v0.8.0`** | **Higher Education Majors, Human-Readable IC/Manager Grades & Active Job Search** | Next | Country-specific higher-ed degree systems (`Bachelor`/`Master`/`Специалитет`/`Diplom`/`Staatsexamen`/`MD`/`JD`/`PhD`), 6–8 dedicated academic majors + major-gated careers & professional certifications (`cyber_cert`, `exec_coaching`), human-readable career seniority grades & dual IC / Management tracks (replacing `[L1]..[L5]`), event-driven Active Job-Search Toggle + Interview Loop, interactive Job Loss / Layoff decision event, `young_adult_crossroads` tightened to age `<= 24` & early rungs |
| **`v0.9.0`** | **Categorized Actions Hub, Context-Locked Events, Balance & Engine Cooldowns** | Planned | Always-accessible Categorized Character Actions Hub (with live upfront `Preview()` gating & mouse clicks), persistent Settings (`~/.config/worldline/config.yaml`), strict Context-Locked Event & Opportunity Audit (zero `uni_scholarship` for non-students) + full Eligibility Matrix in `EVENTS_CATALOG.md`, full adult storylet stress rebalance (`mentor_others`, etc.), CK3-style 3-tier stress breaks (`55/78/95`) + configurable Wave Storyteller (`Calm / Balanced Wave / Intense`), proactive `[V: Подарок]` affordability gating, engine-level cooldowns & exploit fixes (business hiring ramp/insolvency, dead health/stress item modifiers, free-Luxury fix, Age-18 `$150` teen-project bug fix, `secondary_track` toggle fix), `tools/balance -mc` Monte Carlo archetype harness |
| **`v0.10.0`** | **WHO Health, Habits/Addictions & Hobbies-to-Pro Pathways** | Planned | WHO GHO illnesses/injuries/chronic disease & Gompertz-Makeham mortality curve, Wellness & Rest actions (vacations, therapy, screening, medical leave), smoking/alcohol/substance habits (start/quit/relapse) + youth truancy & bad company, childhood-to-adult Hobbies & Youth Teams (Sports -> Pro Athlete -> Coach, Arts/Writing, Tech/Chess) |
| **`v0.11.0`** | **Visas, Character Sex/Gender, Adoption, Custody & Priority Social Loop** | Planned | Reason-gated international relocation & visa pathways (Work/Student/Marriage/Investor/Citizenship/Asylum), explicit character sex & gender identity + transition options + biological fertility curves vs Adoption + Child Custody transfer + Inheritance rules, relationship-gated stochastic marriage & divorce, Focus-driven Social Circles + Manual Per-Person Priority Pins (`★ Высокий`) replacing repetitive 1-on-1 clicking |
| **`v0.12.0`** | **Housing, Consumer Credit, Personal Assets Lifecycle & Cashflow Panel** | Planned | Living arrangements (parents, roommates, solo rent tiers, mortgages, landlord leasing), commercial/non-residential real estate (retail, offices, warehouses), consumer credit & installment loans (cars, phones, PCs tied to `PolicyRate`), expanded everyday catalog + youth pocket-money shop (Age `12+`), item/property condition, repairs, renovation, trade-ins & asset leasing, Full Monthly Cashflow & Passive Income Breakdown panel |
| **`v0.13.0`** | **Global Macro Shocks, Inflation COLA, Financial Cycles & Playable Homelessness** | Planned | Synchronized global macro regimes (energy shocks, financial/credit crises, trade wars/tariffs, sovereign debt haircuts, housing boom/bust cycles), realistic equity volatility & duration-priced sovereign bonds, partial employer inflation COLA + raise negotiation, total-net-worth compliance/audits, deep bankruptcy, welfare safety net & playable Survival / Homelessness arc (slightly softened with post-crisis adaptation damper) |
| **`v0.14.0`** | **Criminal Paths, Justice/Prison, Natural Disasters & Regional Social Reality** | Planned | Street, organized & white-collar criminal paths with transparent arrest/conviction odds, full Trial/Plea/Prison gameplay loop & Criminal Record impact, city-level USGS/NOAA/EM-DAT natural disasters (earthquakes, tsunamis, floods), ILO/World Bank regional social reality events (strikes, housing squeezes, distressed-household trade-offs) |
| **`v0.15.0`** | **Literary Book-Style Life Chronicle & Russian 6-Case Grammar** | Planned | Russian 6-case grammatical inflection (`nom`/`gen`/`dat`/`acc`/`ins`/`pre`) + grammatical gender verb/adjective agreement (`окончил`/`окончила`) + Slavic pluralization, chaptered literary Life Memoir prose engine & dual Chronicle Log / Book Reader + Markdown export |
| **`v0.16.0`** | **Empirical Multi-Agent Probability Calibration Pass** | Planned | Full `worlddata.sqlite` v3 ETL + `geography.yaml` sync, `ComputeLogOdds` + `AnnualToTickHazard` migration across all 37 stochastic mechanics audited in [`PROBABILITY_CALIBRATION.md`](../engineering/PROBABILITY_CALIBRATION.md), and `N = 10,000` Monte Carlo empirical validation CI gate |

```mermaid
flowchart LR
    V07["v0.7.0 Family, Traits & Stress (Done)"] --> V08["v0.8.0 Majors, IC/Mgr & Job Search"]
    V08 --> V09["v0.9.0 Actions Hub, Events & Balance"]
    V09 --> V10["v0.10.0 Health, Habits & Hobbies"]
    V10 --> V11["v0.11.0 Visas, Gender & Priority Social"]
    V11 --> V12["v0.12.0 Housing, Credit & Assets"]
    V12 --> V13["v0.13.0 Macro Shocks & Survival Arc"]
    V13 --> V14["v0.14.0 Crime, Jail & Disasters"]
    V14 --> V15["v0.15.0 RU Grammar & Book Chronicle"]
    V15 --> V16["v0.16.0 Empirical Calibration Pass"]
```

---

## 2. Locked Balance & Pacing Contract (User-Approved)

All releases from `v0.8.0` through `v0.16.0` adhere to the 6 locked design decisions archived in [`docs/design/BALANCE_METHODOLOGY_RESEARCH.md`](../design/BALANCE_METHODOLOGY_RESEARCH.md):

1. **Stress & Workload Philosophy:** Realistic Career Tension (`Stress ~35–60` under active career grind, CK3-style 3 stress-break thresholds at `55 / 78 / 95` with lasting coping traits, real career opportunity cost on `FocusRecover`).
2. **Economy & Wealth Pacing:** Grounded Macroeconomic Realism (top salaried `$1M–$4M`, disciplined investors `$2M–$10M`, businesses with hiring ramp, working-capital check, and `20–35%` bankruptcy risk scaling to `$10M–$50M`, rare `$100M+` exits).
3. **Childhood-to-Adulthood Pacing (`0–17`):** Fast-Paced Formative Montage (Ages `0–5` in 1–2 concise beats; Ages `6–17` deliver 8–10 non-repeating 3-way trade-off dilemmas, ~2–3 min to Age 18).
4. **Failure Severity:** Realistic consequences, slightly softened — real auto-downgrade lifestyle -> arrears -> playable bankruptcy, stress breaks, and health/asset friction paired with a slightly stronger RimWorld-style post-crisis adaptation damper and non-instant-death guardrails.
5. **Storyteller Cadence:** Configurable Wave-Paced Storyteller Director (`Calm / Balanced Wave / Intense`, default `2–3` non-repeating critical storylets + `1–2` opportunities/year in tension-and-recovery waves).
6. **Action Economy & Geographic Hazards:** Engine-enforced cooldowns & exploit guards inside `internal/sim` (full parity across TUI/bots/clients) + active mitigatable WHO/USGS/UNODC regional hazards.

---

## 3. Requirements Traceability Matrix (Zero-Drop Guarantee)

| # | Requirement | Target Release | Primary Modules | Verification Gate |
| ---: | :--- | :---: | :--- | :--- |
| 1 | Explicit Cause of Death, Visual Guidelines, Nerd Fonts & `worlddata.sqlite` v2 | **`v0.4.0`** (Done) | `internal/tui`, `internal/storage`, `tools/ingest` | Unit + `tuishot` + `make balance` |
| 2 | Hidden RPG stats (`INT`/`PHY`/`CHA`/`WIL`/`LCK`), soft caps, congenital traits & trait stress | **`v0.5.0`** (Done) | `internal/domain/modern`, `internal/statsdb`, `internal/systems/*` | Soft-cap & trait stress tests |
| 3 | Per-country stochastic schooling, 4 degrees, 24 career ladders + Scientist track, Opp pools | **`v0.6.0`** (Done) | `internal/domain/modern`, `internal/systems/{career,opportunities}` | Playthrough QA + `EVENTS_CATALOG.md` |
| 4 | Birth family tree, organic friends, positive/negative earned traits, Reputation HUD, `[Sandbox]` pill, Launch UX, hard degree & rung caps, empty Job Search Board, paid storylet & tuition gating | **`v0.7.0`** (Done) | `internal/sim`, `internal/systems/{social,household,events,opportunities}`, `internal/tui` | `make check` (`84.8%`) + 6/6 playthrough + 34 screenshots |
| 5 | Country-specific degree tiers (`Bachelor`/`Master`/`Специалитет`/`Diplom`/`MD`/`JD`/`PhD`) & 6–8 academic majors | **`v0.8.0`** | `internal/domain/modern`, `internal/sim/commands_education.go`, `packs/modern-2026/` | Major/degree prerequisite & country mapping tests |
| 6 | Education- & major-gated professional certifications (`cyber_cert`, `exec_coaching`, licenses) | **`v0.8.0`** | `packs/modern-2026/items.yaml`, `internal/sim/commands_education.go` | Credential gating & preview tests |
| 7 | Human-readable career seniority grades & dual IC / Management tracks (replacing `[L1]..[L5]`) | **`v0.8.0`** | `packs/modern-2026/careers.yaml`, `internal/domain/modern`, `internal/tui` | Career ladder branching & EN/RU parity tests |
| 8 | Event-driven Active Job-Search Toggle, Interview Loop, Interactive Layoff Event & `young_adult_crossroads` age `<= 24` gate | **`v0.8.0`** | `internal/systems/{career,events}`, `internal/sim`, `internal/tui` | Job-search state machine & layoff modal tests |
| 9 | Visible Categorized Character Actions Hub (mouse-clickable, upfront `Preview()` gating) & persistent Settings (`config.yaml`) | **`v0.9.0`** | `internal/tui`, `internal/config` | Action Hub gating & config persistence tests |
| 10 | Strict Context-Locked Event & Opportunity Audit (no `uni_scholarship` for non-students) + full Eligibility Matrix in `EVENTS_CATALOG.md` | **`v0.9.0`** | `internal/systems/{events,opportunities}`, `packs/modern-2026/storylets.yaml`, `packs/packcheck.go` | Static `packcheck` layer-gate invariants + unit tests |
| 11 | Full stress core-loop rebalance (`mentor_others`, 3-tier CK3 breaks, configurable Wave Storyteller), proactive `[V: Подарок]` gating, engine cooldowns & 8 balance exploit fixes + `tools/balance -mc` | **`v0.9.0`** | `internal/sim`, `internal/systems/{household,business,events,social}`, `tools/balance` | `tools/balance -mc` 7-archetype KPI envelope gate |
| 12 | WHO illnesses/injuries/chronic disease, Gompertz-Makeham mortality, wellness actions, habits/addictions (smoking/alcohol/drugs + truancy), Hobbies & Youth Teams -> Pro Athlete / Creative careers | **`v0.10.0`** | `internal/systems/{health,household}`, `packs/modern-2026/` | Morbidity, relapse & hobby-to-career soak tests |
| 13 | Reason-gated relocation & visas, Character sex/gender + transition + adoption + custody + inheritance, relationship-gated marriage, Focus-driven Social Circles + Manual Priority Pins (`★ Высокий`) | **`v0.11.0`** | `internal/systems/{migration,social}`, `internal/sim/{bootstrap,commands_social}.go` | Visa, fertility/adoption, custody & social-pin tests |
| 14 | Housing deepening (parents/roommates/rent/mortgages/landlord), commercial real estate, consumer credit & installment loans, expanded basic catalog + Age-12+ youth shop, item repairs/trade-in/leasing, Full Monthly Cashflow Panel | **`v0.12.0`** | `internal/systems/{housing,household,business}`, `internal/sim`, `packs/modern-2026/items.yaml` | Credit/mortgage/housing/trade-in conservation & soak tests |
| 15 | Global macro shocks (energy, credit crises, tariffs, sovereign haircuts, housing cycles), inflation COLA, realistic equity vol & duration bonds, total-NW audits, playable Bankruptcy & Survival / Homelessness arc | **`v0.13.0`** | `internal/systems/{macro,policy,markets,accounting,household}` | Macro contagion, bond duration & survival-arc soak tests |
| 16 | Criminal paths, Trial/Plea/Prison loop & Criminal Record, city-level USGS/NOAA/EM-DAT natural disasters & regional social reality events | **`v0.14.0`** | `internal/systems/{crime,legal,hazards}`, `packs/modern-2026/` | Justice sentencing, hazard weighting & regional event tests |
| 17 | Russian 6-case grammatical inflection (`nom`/`gen`/`dat`/`acc`/`ins`/`pre`) + gender verb agreement + pluralization, and Book-Style Chaptered Literary Life Chronicle | **`v0.15.0`** | `internal/i18n`, `internal/sim/narrative.go`, `packs/modern-2026/locale/ru.yaml`, `internal/tui` | Russian morphology, gender-agreement & chaptered biography tests |
| 18 | Empirical Probability Calibration Pass (`ComputeLogOdds`, `AnnualToTickHazard`, `worlddata.sqlite` v3 ETL, `geography.yaml` sync, `N = 10,000` empirical CI gate) | **`v0.16.0`** | `internal/statsdb`, `tools/ingest`, `tools/balance`, `docs/engineering/PROBABILITY_CALIBRATION.md` | `N = 10,000` population-moment calibration gate |

---

## 4. Detailed Upcoming Release Specs (`v0.8.0` – `v0.16.0`)

### `v0.8.0` — Higher Education Majors, Human-Readable IC/Manager Grades & Active Job Search
- **National Higher-Education Degree Systems:** Authentic country-localized degree tiers (`Bachelor`/`Master`/`Специалитет`/`Diplom`/`Staatsexamen`/`MD`/`JD`/`PhD`/`Vocational`) mapped to unified ISCED-aligned internal levels.
- **Dedicated Academic Majors & Major-Gated Credentials:** 6–8 faculties (Medicine, Engineering & CS, Economics & Finance, Law, Natural Sciences, Humanities & Arts, Applied Trades) gating both careers and professional certifications (`cyber_cert`, `exec_coaching`, medical/bar licenses).
- **Human-Readable Seniority Grades & Dual IC / Management Tracks:** Replace `[L1]..[L5]` tags across all careers with clear EN/RU titles and explicit Senior branching into **IC Track** (`Junior -> Middle -> Senior -> Staff -> Principal`) vs. **Management Track** (`Team Lead -> Manager -> Director -> VP`).
- **Event-Driven Job Search & Layoff Events:** Persistent `JobSearchActive` toggle discovering degree- & major-matched openings via interactive Interview events; interactive Job Loss / Layoff pause modal with concrete next-step choices; tighten `young_adult_crossroads` to `Age <= 24` and early career rungs.

### `v0.9.0` — Categorized Actions Hub, Context-Locked Events, Balance & Engine Cooldowns
- **Categorized Character Actions Hub & Persistent Settings:** Always-accessible clickable domain menu (`Career`, `Education`, `Relationships`, `Shopping/Housing/Credit`, `Business/Finance`, `Wellness`, `Relocation`) with upfront `Preview()` gating and persisted user settings (`~/.config/worldline/config.yaml`).
- **Strict Context-Locked Events & Opportunities:** Audit every storylet and opportunity with compile-time `packcheck` layer/predicate enforcement (zero `uni_scholarship` for non-students) and complete Eligibility Matrix in [`docs/design/EVENTS_CATALOG.md`](../design/EVENTS_CATALOG.md).
- **Balance & Exploit Remediation + Monte Carlo Harness:** Close all 8 verified balance exploits from [`BALANCE_METHODOLOGY_RESEARCH.md`](../design/BALANCE_METHODOLOGY_RESEARCH.md) (business hiring ramp & insolvency, dead Health/Stress item modifiers, free-Luxury exploit, Age-18 `$150` teen-project bug, `secondary_track` toggle, `discount_property` 5x jump, engine-level cooldowns, adult storylet stress rebalance including `mentor_others`), implement CK3-style 3-tier stress breaks (`55 / 78 / 95`) + configurable Wave Storyteller (`Calm / Balanced Wave / Intense`), proactive `[V: Подарок]` gating, and add `tools/balance -mc` 7-archetype KPI verification.

### `v0.10.0` – `v0.16.0` Summary
- **`v0.10.0`:** WHO illnesses/injuries/chronic conditions, Gompertz-Makeham mortality, wellness actions, smoking/alcohol/substance habits (start/quit/relapse), youth truancy/bad company, and Hobbies & Youth Teams -> Pro Athlete / Creative career tracks.
- **`v0.11.0`:** Reason-gated international visas, explicit sex/gender + transition + biological fertility curves vs Adoption + Child Custody + Inheritance, relationship-gated stochastic marriage/divorce, Focus-driven Social Circles + Manual Per-Person Priority Pins (`★ Высокий`).
- **`v0.12.0`:** Housing deepening (parents, roommates, rent tiers, mortgages, landlord leasing), commercial real estate, consumer credit & installment loans, expanded basic catalog + Age-12+ pocket-money shop, item/property wear/repairs/renovation/trade-in/leasing, Full Monthly Cashflow panel.
- **`v0.13.0`:** Global macro shocks, inflation COLA, duration-priced bonds & realistic equity volatility, total-NW compliance audits, deep bankruptcy, welfare safety net & playable Survival / Homelessness arc (with slightly softened post-crisis adaptation damping).
- **`v0.14.0`:** Street/organized/white-collar criminal paths, realistic Trial/Plea/Prison loop & Criminal Record, city-level USGS/NOAA/EM-DAT disasters, regional social reality events.
- **`v0.15.0`:** Russian 6-case grammatical inflection + gender verb agreement + Slavic pluralization, Book-Style Chaptered Literary Life Chronicle & Memoir export.
- **`v0.16.0`:** `ComputeLogOdds`, `AnnualToTickHazard`, `worlddata.sqlite` v3 ETL, `geography.yaml` sync, and `N = 10,000` empirical calibration CI suite per [`PROBABILITY_CALIBRATION.md`](../engineering/PROBABILITY_CALIBRATION.md).
