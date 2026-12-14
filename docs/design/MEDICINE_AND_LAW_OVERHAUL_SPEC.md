# Worldline `v1.1.0` Technical Specification: Regulated Professions Overhaul — Medicine, Surgery & Law

- **Status:** Planned (`v1.1.0` — Pending Pre-Implementation Alignment)
- **Target Release:** `v1.1.0` (`Regulated Professions Overhaul: Medicine, Surgery & Law`)
- **Codebase Anchors:**
  - `packs/modern-2026/{faculties,careers,items,storylets}.yaml`, `packs/modern-2026/locale/{en,ru}.yaml`
  - `internal/domain/modern/{components,education,education_v08,career_experience,reciprocity_v192}.go`
  - `internal/sim/{queries,queries_education,commands_education,commands_career_v08,commands_modern}.go`
  - `internal/systems/{career,legal,events}/`
  - `internal/tui/{education_modal,credentials_modal,job_search_modal,views,modals,drawer}.go`
- **Hard Invariants:**
  - Strict acyclic package DAG enforced by `golangci-lint` (`depguard`): `internal/systems/*` must not import each other, `i18n`, `storage`, or `sim`.
  - 100% deterministic simulation (`SplitRNG`, ID-sorted slice iteration, zero global `math/rand`, zero unsorted `map` iteration).
  - Strict Stock-Flow Consistency (`Ledger.VerifyConservation()` on every tick; Treasury <-> Actor residency/tuition/stipend/buy-in/fine flows).
  - Additive `omitempty` JSON snapshot compatibility with `v1.0.0` (`SnapshotFormatVersion = 3`) saves.
  - Bilingual `en`/`ru` `packcheck` + `rumorph` 6-case morphology + CI L10n AST/UI gates.
  - Per-package statement coverage thresholds (`kernel >= 90%`, `domain`/`systems/*`/`sim`/`packs` `>= 85%`, `tui >= 75%`).

---

## 1. Verified Root-Cause Audit (`v1.0.0` Codebase Baseline)

Live inspection of the shipped `v1.0.0` codebase confirms why aspiring surgeons and foreign/civil-law attorneys currently hit dead ends or opaque progression traps:

| # | Codebase Anchor | Verified Defect in `v1.0.0` | Live Gameplay Impact | Target Wave |
| ---: | :--- | :--- | :--- | :---: |
| **1** | [`faculties.yaml:63`](../../packs/modern-2026/faculties.yaml#L63), [`education_v08.go:425-430`](../../internal/domain/modern/education_v08.go#L425-L430), [`education_modal.go:36-38`](../../internal/tui/education_modal.go#L36-L38) | `medicine_clinical` sets `allowed_tiers: ["vocational", "bachelors", "professional", "phd"]`, omitting `masters`, while `ConversionMastersEligible` rejects `medicine_clinical` and `firstEligibleDegreeIndex` defaults `[U]` Step 1 cursor directly to `DegreeBachelors`. | Players choosing `Bachelor's` -> `Medicine & Clinical Surgery` (`surgery`) graduate with a non-clinical `bachelors` degree. `Master's` does not exist, `PhD` is locked (`Requires: Master's / Specialist`), `medical_board_license` is locked (`Needs Professional Degree`), and physician/surgeon jobs remain blocked—leaving only `senior_clinical_nurse`. | **Wave 1** |
| **2** | [`queries_education.go:375-414`](../../internal/sim/queries_education.go#L375-L414), [`education_v08.go:256-269`](../../internal/domain/modern/education_v08.go#L256-L269) | `QueryEducationCatalogForCountry` hardcodes `sampleMajor = "medicine_clinical"` for Step-1 `DegreeProfessional`. | In `USA`/`CAN`/`PHL`, Step 1 displays only `Doctor of Medicine (MD)` (hiding `Juris Doctor (JD)` until clicking Medicine). In `JPN`/`KOR`, where Law `JD` requires a prior `Bachelor's` (`ProfessionalRequiresBachelors = true`) while Medicine is direct-entry (`false`), Step 1 misreports Law `JD` prerequisite eligibility. | **Wave 1** |
| **3** | [`education_v08.go:386-395`](../../internal/domain/modern/education_v08.go#L386-L395) | `SatisfiesDegree` for `DegreeProfessional` accepts `DegreeBachelors` in `law_jurisprudence` for `DirectLLBJurisdiction`s (`GBR`/`SGP`/`TUR`/Commonwealth/etc.), but **never accepts `DegreeMasters` (`LL.M.` / *Магистр права*)** when `requiredTier == DegreeProfessional`. | In Bologna EU, CIS, Latin America, and MENA jurisdictions (`RUS`, `DEU`, `FRA`, `ITA`, `ESP`, `POL`, `BRA`, etc.), completing `4y BA + 2y MA (Law)` (`Магистратура права`) instead of `Специалитет` / `Staatsexamen` hard-blocks `bar_exam_license` and `legal_associate+`. | **Wave 1** |
| **4** | [`careers.yaml:328-427`](../../packs/modern-2026/careers.yaml#L328-L427), [`items.yaml:939-958`](../../packs/modern-2026/items.yaml#L939-L958), [`items.yaml:1236-1257`](../../packs/modern-2026/items.yaml#L1236-L1257), [`career_experience.go:130-132`](../../internal/domain/modern/career_experience.go#L130-L132), [`ru.yaml:1145-1146`](../../packs/modern-2026/locale/ru.yaml#L1145-L1146) | `medical_board_license` (`Аккредитация врача (Ординатура / MD)`) conflates licensing exam with post-grad residency and needs `0m` clinical training; `attending_physician` promotes via `next_ic_career_id` exclusively to `senior_surgeon`; `senior_surgeon` lacks `preferred_specs: ["surgery"]` and `board_specialist` gating (`clinical_specialty_cert` only adds `+0.12` odds). | Becoming a surgeon does not require surgical residency or surgical specialty certification; conversely, non-surgical internists automatically become `senior_surgeon` upon IC promotion, and there is no subspecialty choice (`Surgery` vs `Cardiology` vs `Emergency` vs `Family Med` vs `Psychiatry`). | **Wave 2** |
| **5** | [`careers.yaml:295-619`](../../packs/modern-2026/careers.yaml#L295-L619) | `track_id: "medicine"` merges physicians/surgeons, nurses (`medicine_clinical` + `pharmacy_nursing`), pharmacists, dentists, veterinarians, and clinical psychologists; `dental_surgeon` enters at R4 (`pharmacy_nursing` / `dentistry`) with no R2/R3 dentist entry role. | Job Search filtering `[T: Medicine]` mixes unrelated tracks; medical students see nurse roles above residency paths, and dental graduates have no entry R2/R3 clinical dentist ladder. | **Wave 2** |
| **6** | [`careers.yaml:621-753`](../../packs/modern-2026/careers.yaml#L621-L753) | `law` contains only `8` corporate/firm roles (`paralegal_specialist` -> `managing_law_partner`). | Missing post-degree legal clerkships (`Referendariat`, `Pupillage`, `Training Contract`, `Articling`, `Стажёр адвоката`), Judiciary (`Judge` -> `Supreme Justice`), Prosecution / Public Defense, In-House `General Counsel / CLO`, Civil `Public Notary`, BigLaw Equity Partner buy-in, and formal bar-ethics disbarment. | **Wave 3** |
| **7** | [`queries.go:5432-5501`](../../internal/sim/queries.go#L5432-L5501), [`education_modal.go`](../../internal/tui/education_modal.go), [`credentials_modal.go`](../../internal/tui/credentials_modal.go) | `buildJobSearchFilterHint` checks only the first track role, ignores `RequiredMajors`, and calls `DegreeLocaleKeys(workISO3, missingDegTier, "")` with `majorID = ""` (showing `MD` in `USA` even for `law`). `[U]`/`[L]` modals show no end-to-end profession roadmap. | Players receive ambiguous or wrong degree prompts when filtering for Law or Medicine and cannot inspect the full sequential path from high school to Senior Surgeon, Judge, or Managing Partner. | **Wave 1 & 4** |

---

## 2. Wave 1 — Education UX, Degree Equivalences & Career Roadmap Visibility

1. **Disambiguate `DegreeProfessional` at `[U]` Modal Step 1 (`queries_education.go`, `education_modal.go`):**
   - Stop collapsing `DegreeProfessional` into a single `sampleMajor = "medicine_clinical"` row when presenting country rules in `QueryEducationCatalogForCountry`.
   - When `targetISO3` (or home `ISO3`) has distinct national professional degrees (`USA`/`CAN`/`PHL`/`JPN`/`KOR` Medical `MD` vs Law `JD`; `Commonwealth` `MBBS` vs `Direct LL.B.`; `RUS`/`DEU` *Специалитет*/*Staatsexamen* Med vs Law/Eng), either expose clear discipline-specific sublabels or synchronize Step-1 prerequisite checks with a discipline selector/preview (`Medicine · MD/StEx` vs `Law · JD/LL.B./LL.M.`), fixing the `JPN`/`KOR` `Law` prerequisite bug (`ProfessionalRequiresBachelors(iso3, "law_jurisprudence") == true` vs `false` for Medicine) and removing the hidden `JD` UX trap in `USA`.
2. **Eliminate the `medicine_clinical` Bachelor's Trap (`faculties.yaml`, `education_v08.go`, `education_modal.go`, `commands_education.go`):**
   - Restrict `medicine_clinical.allowed_tiers` to **`["masters", "professional", "phd"]`** (removing `"vocational"` and `"bachelors"`, moving nursing education exclusively onto `pharmacy_nursing` with `clinical_nursing` specialization while keeping `SatisfiesDegree` backward-compatible for pre-`v1.1.0` saves holding `bachelors` in `medicine_clinical`).
   - Enable **`masters` (`MPH / MSc Clinical Research`)** on `medicine_clinical` strictly for public health, clinical epidemiology, hospital management, and medical PhD preparation (allowing `ConversionMastersEligible` ONLY for healthcare/science bachelor holders when enrolling in non-clinical `masters`, while keeping clinical physician/resident/surgeon jobs hard-gated on `DegreeProfessional` *or* an explicit **Graduate-Entry Medicine (GEM) `48m` accelerated `DegreeProfessional`** credit for holders of `bachelors` in `pharmacy_nursing`, `natural_sciences`, or legacy `medicine_clinical`).
   - Stop forcing `firstEligibleDegreeIndex` onto `DegreeBachelors` when the player holds no degree and inspects Medicine, or provide a clear track-goal banner at Step 1 (`Want MD/Surgeon? Choose Professional Degree (or STEM/Nursing BA -> MD); Want Nurse/Pharmacist/Dentist? Choose Pharmacy, Dentistry & Nursing`).
3. **Civil-Law `DegreeMasters` (`LL.M.` / *Магистр права*) Equivalence (`education_v08.go`, `commands_career_v08.go`, `items.yaml`):**
   - Update `SatisfiesDegree` (and `EvaluateCareerMajorMatch`) so `DegreeMasters` in `law_jurisprudence` satisfies `DegreeProfessional` **in non-post-BA-JD jurisdictions** (`!ProfessionalRequiresBachelors(workISO3, "law_jurisprudence")` — covering `RUS`/CIS, `DEU`/`FRA`/EU Bologna, LatAm, and MENA), unlocking `bar_exam_license`, *Адвокат*, Prosecutor, and Judiciary tracks via either **`4y BA + 2y MA (Law)`** or **`5y Specialist/Staatsexamen`**.
   - Retain post-BA `DegreeProfessional` (`JD`) requirement in `USA`, `CAN`, `PRI`, `JPN`, `KOR`, `PHL` unless the jurisdiction recognizes an accredited US/host `LL.M.` bar bridge (tracked conservatively or kept strict `JD`).
4. **In-Game Regulated Career Roadmap Hints (`queries.go`, `education_modal.go`, `credentials_modal.go`, `job_search_modal.go`):**
   - Upgrade `buildJobSearchFilterHint` (`queries.go:5432`) to inspect exact `RequiredMajors` + `RequiredDegree` + `RequiredCredTag` for the active track (`DegreeLocaleKeys(workISO3, missingDegTier, primaryMajorForTrack)` so `law` in `USA` prompts for `JD` rather than `MD`), and render a structured multi-step unlock checklist (`1. Degree -> 2. Residency / Clerkship -> 3. License Exam -> 4. Specialty Board`) inside `[U]` Education, `[2]` Job Search, and `[L]` Credentials.

---

## 3. Wave 2 — Medicine, Residency (*Ординатура*) & Surgical Specialties

1. **Structured Clinical Residency & Fellowship Model (`internal/domain/modern`, `internal/systems/career`, `internal/sim`):**
   - Introduce `ClinicalTrainingComponent` (or additive `ResidencyProgress` struct on `PersonComponent` / `CareerComponent` with `omitempty` JSON tags for `v1.0.0` save safety): tracks `Track` (`surgery`, `internal_cardio`, `emergency_anesth`, `family_peds`, `psychiatry`, `dentistry`), `CompletedMonths`, `RequiredMonths`, `HostISO3`, `BudgetFunded bool` (relevant for CIS Budget vs Contract *Ординатура*), and `BoardCertifiedSpecs []string`.
   - Separate **`Primary Medical Accreditation`** (`medical_board_license` / *Первичная аккредитация* / `USMLE` / *Approbation* / `GMC`) from **`Residency / Ординатура` Completion**:
     - Upon earning `DegreeProfessional` (`MD` / `MBBS` / `Специалитет` / `Staatsexamen`) and passing the primary licensing screen (`medical_board_license`), graduates enter **NRMP / *Ординатура* / Hospital Match** (`CmdApplyResidency` + `ApplyJob` bridge into R2 `medical_resident` / `dental_resident`).
     - Country-authentic residency durations: `RUS`/CIS (`24m` standard, `36m` Surgery/Cardiosurgery, Budget merit seat + stipend vs Contract paid tuition), `USA`/`CAN` (`36m` Primary/Med/EM/Psych, `60m` General Surgery salaried PGY-1..5), `DEU`/EU (`48–60m` salaried *Assistenzarzt* -> *Facharzt*), `GBR`/Commonwealth (`24m` Foundation + `36–48m` Specialty Training).
     - Match odds driven transparently by `ComputeLogOdds`: `Edu`, `Innate.Intellect`/`Willpower`, University `InstitutionTier`, `SpecializationID == surgery`, `PublicationsCount`, and `RelProfessor` / `RelMentor` recommendation letters.
2. **Surgical & Specialist Career Ladder Refactor (`packs/modern-2026/careers.yaml`, `internal/domain/modern/education.go`):**
   - Decouple Nursing & Allied Health cleanly onto `track_id: "allied_health"` (or retain `sector_id: "healthcare"` while splitting `"medicine"` `[physicians/surgeons]` vs `"nursing_allied"` `[nurses/pharmacists/dentists/vets/psychologists]` — ensuring `clinical_nurse` & `senior_clinical_nurse` require `pharmacy_nursing`, never routing MD/Surgery graduates into nurse prompts).
   - Add dedicated specialist/surgeon ladder in `medicine`:
     - R2 (`resident`): `medical_resident` (`internal`/`gp`/`emergency` vs **Surgical Resident `surgical_resident`** with higher bandwidth `58` & shift-stress hazard).
     - R3 (`licensed_md` required): `general_practitioner` / `hospital_internist` (`wage_mult: 1.85`), `general_dentist` (entry `dental` R3 bridge feeding into `dental_surgeon` R4), `emergency_physician` (`preferred_specs: ["general_med", "neuro_cardio"]`), and **`attending_surgeon`** (`preferred_specs: ["surgery"]`, requires surgical residency completion, `wage_mult: 2.35`).
     - R4 (`licensed_md` + `board_specialist` specialty board exam `clinical_specialty_cert` required): **`senior_specialist_surgeon`** (Cardiac / Neuro / Orthopedic / Oncology Surgery, `wage_mult: 2.85`, `min_education: 78`), `senior_consultant_physician` (`Internal / Cardiology / Neurology`, `wage_mult: 2.45`), `medical_dept_head` (Mgmt).
     - R5: **`chief_of_surgery`** (IC/Mgmt apex surgeon, `wage_mult: 3.30`, `min_education: 84`), `chief_medical_officer` (Hospital CMO), and Academic Medicine joint link with `PublicationsCount >= 3`.
   - Update `NextCareerRung` and dual-branch promotion forks in `internal/domain/modern/education.go` and `internal/systems/career/job_search.go` so `attending_physician` / `general_practitioner` no longer exclusively promotes to `senior_surgeon` unless surgical residency / `board_specialist:surgery` is completed.

*(Note: verify `buildJobSearchFilterHint` at [`queries.go:5432`](../../internal/sim/queries.go#L5432) and related promotion paths during implementation so `attending_physician` promotions branch strictly by clinical specialty.)*
3. **Clinical Practice, Malpractice & Regulatory Consequences (`internal/systems/legal`, `internal/systems/events`, `internal/sim`):**
   - Wire surgical & physician `private_practice` clinics (`private_surgical_clinic`, `private_dental_practice`, `private_medical_practice`) in `v0.20.1` business archetypes with malpractice insurance scaling.
   - Connect `v0.21.3` `medical_malpractice` civil lawsuits and medical-board disciplinary hearings (habit/intoxication on shift, unlicensed practice, negligence during burnout): risk of temporary license suspension, mandatory CME probation, or permanent revocation (`licensed_md` stripped).
   - Author 10–12 bilingual clinical storylets (`residency_night_shift_triage`, `high_risk_surgical_complication`, `match_day_rejection_scramble`, `clinical_trial_breakthrough`, `surgical_innovation_patent`, `rural_shortage_bonus`, `board_disciplinary_inquiry`).

---

## 4. Wave 3 — Law, National Bar/Clerkship Tracks, Judiciary & Prosecution

1. **186-Country Legal Qualification & Clerkship Engine (`internal/domain/modern`, `internal/systems/career`, `packs/modern-2026`):**
   - Encode per-country legal pathway profile alongside `CountryTuitionProfile`:
     - **Track A (`north_america_bar`)**: `USA`, `PRI` -> `JD` -> direct `bar_exam_license` -> full `bar_admitted`; `CAN` -> `JD` -> `12m` Articling -> `bar_exam_license`.
     - **Track B (`commonwealth_split`)**: `GBR`, `AUS`, `NZL`, `SGP`, `IND`, `NGA`, `ZAF`, etc. -> `LL.B.` (+ National Law School e.g. `NGA` BL) -> branch choice into **Solicitor** (`SQE` + `24m` Qualifying Work) or **Barrister / Advocate** (`12m` Pupillage) granting `bar_admitted` with distinct litigation vs corporate specialization odds.
     - **Track C (`civil_law_referendariat`)**: `DEU`, `AUT`, EU civil-law, `JPN`, `KOR`, `TUR` -> `LL.B.+LL.M.` / `Staatsexamen` / `JD` -> salaried **`12–24m` Legal Clerkship (*Referendariat* / *Staj* / *Shūshū*)** -> 2nd State Exam (`Befähigung zum Richteramt` / National Judicial & Bar Exam), unlocking BOTH Private Bar (`bar_admitted`) AND immediate Judicial/Prosecutorial eligibility (`judicial_qualified` without requiring prior corporate partner years in `DEU`/`FRA`/`JPN`).
     - **Track D (`cis_jurist_advocate`)**: `RUS` & CIS -> `BA + MA (Law)` or `Специалитет` immediately unlocks In-House **Юрист / Legal Counsel (`jurist_role`, no bar exam required)**; accumulating **`24m` legal experience** (or `12–24m` Trainee Advocate *Стажёр адвоката*) unlocks **`Статус адвоката` (`bar_exam_license`)** for Criminal Defense & Advocacy; **`Age 25+` & `>= 60m` legal tenure + clean record** unlocks Judicial Exam (`judicial_qualified`).
2. **Four-Branch Legal Career Architecture (`packs/modern-2026/careers.yaml`):**
   - **Branch 1 — Private Practice / Law Firms (BigLaw & Advocacy)**:
     - R1 `paralegal_specialist` -> R2 `legal_trainee_clerk` (Clerkship/*Referendariat*/*Стажёр*) -> R3 `legal_associate` (`bar_admitted`) -> R4 `senior_litigation_counsel` / `senior_corporate_counsel` -> **R5 Equity Partner Buy-In** (`managing_law_partner`, optional SFC capital buy-in `$75K–$250K` real USD via `HouseholdPoolID` unlocking profit-share dividends + Up-or-Out pressure) OR `private_practice` boutique legal firm.
   - **Branch 2 — In-House Corporate Legal**:
     - R2 `compliance_legal_analyst` -> R3 `in_house_counsel` (accepts Jurisprudential MA/Specialist without needing Advocacy/Litigation Bar in CIS/EU) -> R4 `senior_corporate_counsel` -> R5 **`general_counsel_clo`** (`WageMult ~2.80`, RSUs/bonus synergy).
   - **Branch 3 — Prosecution & Public Defense**:
     - R3 `public_defender` / `assistant_prosecutor` -> R4 `senior_prosecutor` / `district_attorney` -> R5 `attorney_general` / `prosecutor_general` (cross-links with `v0.17.2` Civic Politics campaign/appointment tracks).
   - **Branch 4 — Judiciary & Civil-Law Notary (`judiciary` sector/sub-track)**:
     - R2 `judicial_clerk` (Judicial Law Clerk / *Секретарь судебного заседания* / *Помощник судьи*) -> **R4 `trial_judge`** (`judicial_qualified`, zero criminal record, `layoff_risk: 0.0`, higher reputation, strict **Separation of Powers** invariant blocking commercial firm ownership, illicit syndicate activity, and paid side-hustles) -> **R5 `appellate_judge`** -> **R6 `supreme_court_justice`**, plus **`public_notary`** (R3/R4 civil-law countries with strict quota/license yield).
3. **Legal Storylets, Ethics & Disbarment (`internal/systems/legal`, `internal/systems/events`, `packs/modern-2026/storylets.yaml`):**
   - Formal **Bar Ethics & Judicial Conduct Sanctions**: defending `v0.17.1` syndicate figures creates ethical-conflict / RICO witness-tampering temptations; disbarment strips `bar_admitted` permanently or imposes `36m` suspension; judicial bribery/misconduct triggers formal impeachment/removal (`v0.17.2` cross-hook) and criminal prosecution (`v0.17.0`).
   - Author 10–12 bilingual legal storylets (`biglaw_up_or_out`, `syndicate_retainer_temptation`, `high_stakes_ma_closing`, `judicial_docket_political_pressure`, `pro_bono_constitutional_case`, `bar_ethics_complaint`, `judge_confirmation_hearing`, `conflict_of_interest_recusal`).

---

## 5. Wave 4 — TUI Surfaces, Balance Calibration, Playthrough QA & Verification

1. **TUI Surfaces (`internal/tui`, `internal/sim`):**
   - **Regulated Career Roadmap Inspector**: Accessible from `[U]` Education Modal (`[R: Career Path]` toggle or footer card), `[2]` Job Search (`JobSearchFilterHint` exact-major fix + multi-step badge chain), and `[L]` Credentials Modal (`ShowAll` prerequisite chain e.g. `MD/Spec -> 36m Surgery Residency -> Medical License -> Surgical Board`).
   - **Residency / Clerkship Progress UI**: Live `MonthsCompleted / MonthsRequired` gauge (`RenderMeter`), specialty/branch badge (`Surgery`, `Solicitor`, `Barrister`, `Referendariat`, `Trial Judge`), and Separation-of-Powers notice on `[2] Career`, `[1] Life` Desk, and `[i]` Inspect Drawer cleanly across `120x36`, `100x30`, and `80x24` viewports (`en`/`ru` + Unicode/ASCII + Cyrillic ЙЦУКЕН parity).
   - **Disbarment / License Suspension & Match Interrupt Modals**: Structured choice modals following `zero-soft-lock` guarantees (`>= 1` `$0` choice).
2. **Empirical Balance Calibration (`tools/balance`):**
   - Ground median peak salary, working hours/`Bandwidth`, stress load, malpractice/burnout hazard, and age-at-peak-earnings in **BLS OEWS** (Surgeons `#29-1240`, Physicians `#29-1216`, Lawyers `#23-1011`, Judges `#23-1023`), **Medscape Physician Debt/Residency**, and **NALP / Federal Judicial Center** data:
     - Delayed peak earnings curve for Surgeons (`6y med + 5–6y residency` debt load until age `30–32`, followed by steep peak `WageMult 2.85–3.30` and high malpractice/burnout trade-off).
     - BigLaw vs Public Defender/Prosecutor vs In-House vs Judiciary lifetime wealth & stress envelopes (`Judges`: lower peak salary than BigLaw Partner, `layoff_risk: 0`, high Reputation/Pension, zero commercial business conflicts).
   - Add dedicated Medicine/Surgeon & Legal/Judge MC cohorts to `tools/balance -calibrate-ci -mc -strict`.
3. **E2E Playthrough QA, Screenshots & Full Gate:**
   - Extend `cmd/playthrough` with **Scenario 13 (Medical Pipeline: `RUS` & `USA` Med School -> Residency -> Surgeon / Chief of Surgery + Private Clinic)** and **Scenario 14 (Legal Pipeline: Civil-Law MA / US JD -> Clerkship/Bar -> BigLaw Equity Partner vs Judiciary Supreme Justice & Disbarment Guard)**.
   - Capture 12+ new `tuishot` real-app PNGs across `120x36`/`100x30`/`80x24` (`en`/`ru`) and inspect every image via `read_file`.
   - Pass full `make check`: `make lint` (`0 issues`), `make test` (`-race`), `make determinism` (`-count=5`), `make soak`, `make balance-strict`, `make cover` (`>= 90%` kernel, `>= 85%` domain/systems/sim/packs, `>= 75%` tui), and `v1.0.0` snapshot backward-compatibility round-trip tests.

---

## 6. Open Design Decisions for Pre-Implementation Alignment (`/grill-me`)

Before opening the implementation branch for `v1.1.0`, the following 4 architectural/gameplay branch choices require explicit alignment with the user:

1. **Release Packaging (`Single v1.1.0` vs Split `v1.1.0` Medicine + `v1.1.1` Law):**
   - **Option A (Recommended):** Ship **Wave 1** (Education UX/Equivalences) + **Wave 2** (Medicine & Surgery) first as **`v1.1.0`**, then **Wave 3** (Law, Clerkships, Judiciary & Prosecution) + Law QA as **`v1.1.1`** — keeping each milestone strictly `S/M` (`~10–18` files/step) for rapid live playtesting.
   - **Option B:** Bundle all 4 waves into a single larger `v1.1.0` drop.
2. **Representation of Residency (*Ординатура*) & Legal Clerkships (*Referendariat* / *Pupillage* / *Articling*):**
   - **Option A (Recommended — Career-Stage Model):** Model Residency and Clerkship as **salaried R2 training jobs** in `careers.yaml` with structured month-tracking (`CompletedMonths / RequiredMonths`, specialty assignment, match/contract fees where applicable such as CIS *Ординатура Contract*), preserving normal career progression, loans, and income tax flows cleanly.
   - **Option B (University-Stage Model):** Model Residency/Clerkship as a dedicated post-grad `Education` tier inside `[U]` University Modal (making residents appear unemployed in `[2] Career`).
3. **Scope of `Master's` in `medicine_clinical` (`MPH / MSc` vs Direct Surgeon Bypass):**
   - **Option A (Recommended — Grounded Realism):** Add `MPH / MSc Clinical Sciences` (`masters`) for healthcare admin/research/PhD AND add a `48m` **Graduate-Entry Medicine (GEM)** credit when holding a STEM/nursing/med Bachelor's — while keeping practicing Physicians/Surgeons gated on `DegreeProfessional` + Residency (no non-medical `2y MA` shortcut to open-heart surgeon).
   - **Option B (Pure Game Shortcut):** Allow any `bachelors` -> `24m masters` in `medicine_clinical` -> `medical_board_license` -> Surgeon.
4. **Judicial Selection & Separation-of-Powers Strictness (`trial_judge` -> `supreme_court_justice`):**
   - **Option A (Recommended):** Regime-aware via `v0.17.2` V-Dem tiers (`competitive_*`: merit + bar-exam + senate/executive appointment or state judicial election; `DEU`/`RUS`/civil-law: `2nd State Exam` / `Judicial Qualification Exam + Tenure Age 25+/60m`) AND strict Separation of Powers preventing judges from operating private firms, taking paid commercial hustles, or joining syndicates (`Event` conflict forced resignation/impeachment).
   - **Option B:** Uniform merit promotion from `legal_associate` across all countries without conflict-of-interest locks.

---

## Appendix A. Empirical Institutional Baselines & Primary Sources

All 186-country qualifications follow the `7` verified `EduFamily` groups in `internal/domain/modern/education_v08.go` (`bologna_eu`, `north_america`, `commonwealth`, `cis`, `east_se_asia`, `latin_american`, `mena_francophone_lmd`):

### A.1 Medical School -> Licensing -> Residency (*Ординатура*)

| Jurisdictional System | Representative Countries | Undergraduate / Med School Entry | Primary Medical License / Registration | Structured Postgraduate Residency / Specialty Training |
| :--- | :--- | :--- | :--- | :--- |
| **North America (ACGME / NRMP / RCPSC)** | `USA`, `CAN`, `PRI` | `4y BA/BS` (`48m`) + **`4y MD/DO`** (`48m` post-BA) | USMLE Step 1–3 / MCCQE Part I (`licensed_md`) | **NRMP Residency Match**: `36m` Internal/Family Med/Emergency/Psychiatry, **`60m` General Surgery** (+ `12–24m` subspecialty fellowship); salaried PGY-1..5 before `board_specialist` (`ABS` / `ABIM`). |
| **CIS Post-Soviet (Minzdrav RF Order No. 700н / 707н)** | `RUS`, `BLR`, `KAZ`, `UZB`, `UKR`, `ARM`, `AZE`, `KGZ`, `TJK`, `TKM` | Direct **`6y Специалитет`** (*Лечебное дело / Педиатрия*, `72m`, Budget or Contract) | Primary Accreditation (*Первичная аккредитация*) permits R2 outpatient GP supervision | **Mandatory *Ординатура* (`24m`, up to `36m` Surgery/Cardiosurgery)**, Budget (merit + stipend) or Contract (tuition), followed by *Первичная специализированная аккредитация* -> **Surgeon / Cardiologist / Anesthesiologist**. |
| **Germany / DACH / EU (ÄApprO & Dir. 2005/36/EC)** | `DEU`, `AUT`, `CHE`, EU-27 | Direct `72m` *Staatsexamen Medizin* (or Bologna long-cycle) | *Approbation als Arzt* (`licensed_md`, auto-recognized across EU/EEA/CH per Annex V) | **Salaried *Facharztweiterbildung* (`60–72m`)** in accredited hospital as *Assistenzarzt*, culminating in *Facharztprüfung* (*Facharzt für Chirurgie* / *Innere Medizin*). |
| **UK & Commonwealth (GMC / AHPRA / NMBA / MDC)** | `GBR`, `AUS`, `NZL`, `SGP`, `IND`, `NGA`, `ZAF` | Direct `60–72m` *MBBS / MBChB* (or `48m` Graduate-Entry Medicine `GEM` in `GBR`/`AUS`) | Provisional Registration -> Full GMC Registration after Foundation / Internship (`12–24m`) | Foundation (`24m`) -> Core Surgical / Specialty Training (`36–60m`) -> `CCT` / `FRACS` / `FRCS` Board Specialist (`Consultant Surgeon`). |
| **East & SE Asia / LatAm / MENA** | `JPN`, `KOR`, `CHN`, `TUR`, `BRA`, `ARG`, `SAU`, `EGY` | Direct `72m` Med (`60m` in `CHN`; post-BA `48m` in `PHL`) | National Medical Licensing Exam (*医師国家試験* / `KMLE` / *TUS*-entry / *CRM* / SCFHS) | `24m` mandatory Clinical Training (*Rinsyō Kenshū* in `JPN`) + `36–48m` Specialty Residency (*Резидентура* / *Uzmanlık*). |

### A.2 Legal Education -> Bar / Clerkship -> Practice & Judiciary

| Jurisdictional System | Representative Countries | Qualifying Law Degree(s) | Post-Degree Qualifying Apprenticeship / Bar Exam | Independent Practice & Bench Eligibility |
| :--- | :--- | :--- | :--- | :--- |
| **North America (ABA / NCBE / FLSC)** | `USA`, `CAN`, `PRI` | `4y BA/BS` + **`3y JD`** (`36m`) | `USA`: Bar Exam (`licensed`, no mandatory clerkship). `CAN`: **Articling (`10–12m`)** + Bar Exam. | `Associate` -> Equity Partner (`managing_law_partner`), Prosecutor/PD, Judge (`>= 60m` bar standing + appointment/election). |
| **England & Commonwealth Split Profession** | `GBR`, `SGP`, `IND`, `NGA`, `ZAF`, `AUS` | Direct **`36–48m` LL.B.** *(or `Conversion Master's` GDL/SQE)* | **Dual Path**: **Solicitor** (`SQE 1–2` + `24m` Qualifying Work Experience) vs **Barrister / Advocate** (`12m` **Pupillage**); `NGA` `12m` Nigerian Law School (`BL`) + Call to Bar. | Solicitor Partner / King's Counsel (`KC`) -> High Court Judiciary (`10+` years qualification). |
| **Germany & Civil Law *Referendariat* (DRiG §5)** | `DEU`, EU civil-law, `TUR`, `JPN`, `KOR` | `60m` *Erste Prüfung* (`DEU`), Bologna `36m+24m` `LL.B.+LL.M.` (`FRA`/`ITA`/`ESP`), or `36m JD` (`JPN`/`KOR`) | **Salaried `24m` Legal Clerkship** (*Referendariat* in `DEU`, *司法修習* in `JPN` `12m`, *Staj* in `TUR` `12m`, *RFPA*/*CRFPA* in `FRA`) -> 2nd State Exam (*Befähigung zum Richteramt*). | Unlocks Private Practice (`Rechtsanwalt`), Public Prosecution (*Staatsanwalt*), Civil Notary (*Notar*), **and Judiciary (`Richter`) directly upon top 2nd-exam grades**. |
| **CIS Post-Soviet (RF Federal Laws No. 63-FZ, 3132-1, 4462-1)** | `RUS`, `KAZ`, `BLR`, `UKR`, `UZB`, `ARM`, `AZE` | **Either** `48m` BA + **`24m` MA (*Магистр права*)** **OR** `60m` *Специалитет* *(BA alone barred from Advocate/Judge)* | Immediate entry as In-House Jurist (*Юрист*, R2/R3 without Bar exam) -> after **`24m` legal practice** (or `12–24m` *Стажёр адвоката*), pass Bar Qual Exam -> **`Статус адвоката`** (`bar_admitted`). | **Public Prosecutor / Investigator** (*Прокуратура*); **Notary** (*Нотариус* + license + vacancy); **Judge (`Судья`)** requiring **`Age 25+`**, **`>= 60m` legal tenure**, clean criminal record, Judicial Exam & Qualification Collegium appointment. |

**Sources:** ACGME / NRMP Residency & Fellowship Standards; General Medical Council (GMC) UK Medical Register & Specialty Training; Bundesärztekammer *(Muster-)Weiterbildungsordnung* & *ÄApprO*; Ministry of Health of the Russian Federation (Orders No. 700н / 707н); American Bar Association (ABA) / NCBE; Solicitors Regulation Authority (SRA SQE) & Bar Standards Board (BSB); *Deutsches Richtergesetz* (DRiG §5); Russian Federal Laws No. 63-FZ (*О адвокатской деятельности*), No. 3132-1 (*О статусе судей*), and No. 4462-1 (*Основы законодательства о нотариате*); UNESCO ISCED 2011; U.S. BLS Occupational Employment and Wage Statistics (OEWS); NALP / Federal Judicial Center.
