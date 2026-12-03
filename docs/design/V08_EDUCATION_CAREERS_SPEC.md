# Worldline `v0.8.0` + Dedicated Faculties Expansion Specification: National Degree Systems, ISCED-F 2013 Academic Faculties, Dual IC/Management Career Ladders & Event-Driven Job Search

- **Target Document Path:** `docs/design/V08_EDUCATION_CAREERS_SPEC.md`
- **Status:** Approved (`v0.8.0` Implementation — User Approved Option A on Decisions 1–4 and F1–F3: Authentic National Durations & Subsidies, 8 Core Faculties + 24 Sub-Specializations in `v0.8.0` with `faculties.yaml` ready for 18-Faculty expansion, Hybrid Gating + `healthcare`/`legal` sectors, Interactive `career_promotion_fork` + Lateral Switch, Hybrid Active Job Search + 3-Stage Interview Loop + `career_layoff_notice`, Tiered Safety-Critical Licensing Exams, Optional Minor + 24m Conversion Master's)
- **Baseline Codebase:** `packs/modern-2026/{careers,items,geography,sectors}.yaml`, `internal/domain/modern/{components,defs,education}.go`, `internal/sim/{commands_education,commands_modern,queries}.go`, `internal/systems/{career,household,opportunities,events}/system.go`, `internal/tui/{views,desk,model}.go`
- **Hard Invariants:** Bit-exact determinism (`SplitRNG` domain tags, sorted map iteration), strict Stock-Flow Consistent ledger conservation (`VerifyConservation()`), `100%` EN/RU `packcheck` parity, zero soft-lock critical interrupts (`>= 1` choice with `CostUSD == 0`), and `80×24` terminal cell-width compliance (`ansi.StringWidth`).

---

## 1. National Higher-Education Degree Systems (ISCED 2011 Aligned)

### 1.1 Canonical Internal Engine Tiers

All simulation rules (career prerequisites, promotion weights, admission prerequisites, credential portability, and save-state indexing) operate on **6 canonical internal degree tiers** anchored to [UNESCO ISCED 2011](https://www.uis.unesco.org/en/methods-and-tools/isced). Existing `v0.6` tier keys (`vocational`, `bachelors`, `mba`, `phd`) remain intact; two tiers (`masters`, `professional`) are added for second-cycle academic master's degrees and regulated long-cycle / first-professional practice degrees (German *Staatsexamen*, Russian *Специалитет*, US *MD*/*JD*, Commonwealth *MBBS*).

Per [U.S. NCES / UNESCO ISCED 2011](https://nces.ed.gov/) and [German KMK / DQR](https://www.dqr.de/) mappings, first-professional clinical/legal degrees (*MD*, *JD*, *Staatsexamen*, Russian *Специалитет*) map to **ISCED Level 7** (long first-cycle or professional master's equivalent), while **ISCED Level 8** is strictly reserved for original-research doctorates (*PhD*, *Doktor*, Russian *Аспирантура / Кандидат наук*, Japanese *Hakushi*).

| Engine Tier Constant | YAML / JSON Key | ISCED 2011 | Baseline Duration | Baseline Tuition (2026 USD) | Min Edu Floor | Bandwidth | Grad Bonuses (Edu / Rep) | Prerequisite Tier (Default) |
| :--- | :--- | :---: | :---: | ---: | :---: | :---: | :---: | :--- |
| `DegreeVocational` | `vocational` | **4 / 5** | `24m` | `$4,000` | `24` | `14` | `+12 / +4` | None (Age `17+`) |
| `DegreeBachelors` | `bachelors` | **6** | `36–48m` | `$18,000` | `40` | `18` | `+18 / +8` | None (Secondary preferred) |
| `DegreeMasters` | `masters` | **7A** | `24m` | `$20,000` | `54` | `18` | `+14 / +9` | `bachelors` |
| `DegreeMBA` | `mba` | **7B** | `24m` | `$34,000` | `56` | `18` | `+12 / +13` | `bachelors` (+work exp bonus) |
| `DegreeProfessional` | `professional` | **7P** | `36–72m` | `$36,000` | `58` | `22` | `+22 / +12` | Country-dependent (see §1.2) |
| `DegreePhD` | `phd` | **8** | `48m` | `$10,000` *(net of stipend)* | `64` | `20` | `+22 / +15` | `masters` or `professional` *(USA/SGP allow `bachelors`)* |

**Tier Equivalence Rule (`SatisfiesDegree(earned, required)`):**
- `vocational` satisfied by: `vocational`, `bachelors`, `masters`, `mba`, `professional`, `phd`.
- `bachelors` satisfied by: `bachelors`, `masters`, `mba`, `professional`, `phd`.
- `masters` satisfied by: `masters`, `professional` *(same faculty)*, `phd`.
- `mba` satisfied by: `mba` *(exact match for executive finance/ops roles; `masters` in `economics_finance` or `business_management` grants partial `+6%` credit)*.
- `professional` satisfied by: `professional` *(exact faculty match required for regulated tracks)*; `bachelors` in `law_jurisprudence` satisfies `professional` for entry legal practice in direct-LL.B. jurisdictions (`SGP`, `TUR`, `NGA`, `GBR`).
- `phd` satisfied by: `phd`.

### 1.2 Country-Localized Degree Matrix (EN & RU)

Country profiles are resolved by ISO3 (`CountryComponent.ISO3`), covering all 6 Tier-1 pack countries (`USA`, `DEU`, `JPN`, `SGP`, `TUR`, `NGA`), explicit `RUS` support for SimLOD / Russian-locale players, and regional fallbacks for the remaining 180+ SimLOD countries in `internal/storage/fullearth.go`.

Each tier entry defines a **Full Label** (Profile / Enrollment modal) and a **Compact Short Label** (`<= 18` cells for `80×24` Desk/Career rows), plus authentic country-level tuition subsidy multipliers and `professional` entry structure (`direct` from age 17–18 vs `post_bachelors`).

| Country / Group | Tuition Mult | `vocational` (ISCED 4–5) | `bachelors` (ISCED 6) | `masters` (ISCED 7A) | `mba` (ISCED 7B) | `professional` (ISCED 7P) — Med / Law / Spec / Pharm / Arch | `phd` (ISCED 8) |
| :--- | :---: | :--- | :--- | :--- | :--- | :--- | :--- |
| **`USA`** | `1.35x` | **EN:** Associate / Trade Cert (`Associate`)<br>**RU:** Диплом Associate / Проф. сертификат (`Associate`)<br>*24m* | **EN:** Bachelor's Degree (`B.A./B.S.`)<br>**RU:** Бакалавриат США (`BA / BS`)<br>*48m* | **EN:** Master's Degree (`M.A./M.S.`)<br>**RU:** Магистратура (`MA / MS`)<br>*24m* | **EN:** MBA (`MBA`)<br>**RU:** MBA (`MBA`)<br>*24m* | **Post-Bachelors (`requires: bachelors`)**<br>Med: **MD** / **Доктор медицины (MD)** *48m*<br>Law: **JD** / **Доктор права (JD)** *36m*<br>Pharm/Vet: **PharmD / DVM** *48m* | **EN:** PhD Doctorate (`PhD`)<br>**RU:** Докторантура (`PhD`)<br>*48m (accepts BS)* |
| **`DEU`** | `0.12x` *(MBA `0.80x`)* | **EN:** Ausbildung (Dual VET) (`Ausbildung`)<br>**RU:** Аусбильдунг (дуальное СПО) (`Ausbildung`)<br>*30m* | **EN:** Bachelor (`Bachelor`)<br>**RU:** Бакалавр (`Bachelor`)<br>*36m (180 ECTS)* | **EN:** Master / Diplom (`Master`)<br>**RU:** Магистр / Диплом (`Master`)<br>*24m (120 ECTS)* | **EN:** Executive MBA (`MBA`)<br>**RU:** Магистр MBA (`MBA`)<br>*24m* | **Direct-Entry (`no prior BA`)**<br>Med/Law/Pharm/Teach: **Staatsexamen** / **Госэкзамен (Staatsexamen)**<br>*Med 72m, Law/Pharm/Lehramt 60m* | **EN:** Doktor (Dr.) (`Doktor`)<br>**RU:** Доктор наук (`Doktor`)<br>*48m (req. Master/StEx)* |
| **`RUS`** | `0.25x` *(MBA `0.70x`)* | **EN:** Vocational College (SPO) (`College SPO`)<br>**RU:** Колледж / Техникум (СПО) (`Колледж`)<br>*24m* | **EN:** Bakalavr (Bachelor's) (`Bakalavr`)<br>**RU:** Бакалавриат (`Бакалавр`)<br>*48m* | **EN:** Magistr (Master's) (`Magistr`)<br>**RU:** Магистратура (`Магистр`)<br>*24m* | **EN:** MBA / Mgmt Master (`MBA`)<br>**RU:** MBA / Магистр менеджмента (`MBA`)<br>*24m* | **Direct-Entry (`no prior BA`)**<br>**EN:** Specialist Degree (`Spetsialitet`)<br>**RU:** Специалитет (`Специалитет`)<br>*Med 72m (+Ординатура lic.), Eng/Law/Vet/Arch 60m* | **EN:** Aspirantura (Cand. Sci.) (`Aspirantura`)<br>**RU:** Аспирантура (Кандидат наук) (`Аспирантура`)<br>*48m (req. Магистр/Спец.)* |
| **`JPN`** | `0.55x` | **EN:** Senmonshi / Tanki Daigaku (`Senmonshi`)<br>**RU:** Сэммонси / Мл. колледж (`Сэммонси`)<br>*24m* | **EN:** Gakushi (Bachelor's) (`Gakushi`)<br>**RU:** Гакуси (бакалавр) (`Гакуси`)<br>*48m* | **EN:** Shūshi (Master's) (`Shūshi`)<br>**RU:** Сюси (магистр) (`Сюси`)<br>*24m* | **EN:** MBA (`MBA`)<br>**RU:** MBA (`MBA`)<br>*24m* | Med/Pharm/Vet: **Direct 6-yr Igakushi** / **Игакуси (6 л.)** *72m*<br>Law: **Post-BA Hōka Daigakuin (JD)** / **Школа права (JD)** *36m* | **EN:** Hakushi (PhD) (`Hakushi`)<br>**RU:** Хакуси (доктор наук) (`Хакуси`)<br>*36m (req. Shūshi)* |
| **`SGP`** | `0.50x` | **EN:** Polytechnic Diploma (`Poly Diploma`)<br>**RU:** Политехнический диплом (`Политех`)<br>*30m* | **EN:** Bachelor's (Honours) (`B.Sc./B.A.`)<br>**RU:** Бакалавр с отличием (`Бакалавр`)<br>*48m* | **EN:** Master's Degree (`M.Sc./M.A.`)<br>**RU:** Магистратура (`Магистр`)<br>*24m* | **EN:** MBA (`MBA`)<br>**RU:** MBA (`MBA`)<br>*24m* | **Direct-Entry**<br>Med: **MBBS** / **Врач (MBBS)** *60m*<br>Law: **LL.B. (Honours)** / **Юрист (LL.B.)** *48m* | **EN:** PhD Doctorate (`PhD`)<br>**RU:** Докторантура (`PhD`)<br>*48m* |
| **`TUR`** | `0.15x` *(MBA `0.50x`)* | **EN:** Ön Lisans (Associate) (`Ön Lisans`)<br>**RU:** Ён-лисанс (колледж) (`Ён-лисанс`)<br>*24m* | **EN:** Lisans (Bachelor's) (`Lisans`)<br>**RU:** Лисанс (бакалавриат) (`Лисанс`)<br>*48m* | **EN:** Yüksek Lisans (`Yüksek Lisans`)<br>**RU:** Магистратура (`Yüksek Lisans`)<br>*24m* | **EN:** MBA (`MBA`)<br>**RU:** MBA (`MBA`)<br>*24m* | **Direct-Entry**<br>Med: **Tıp Doktorluğu** / **Диплом врача (Tıp)** *72m*<br>Law: **Hukuk Lisansı** / **Диплом юриста (Hukuk)** *48m* | **EN:** Doktora (Dr.) (`Doktora`)<br>**RU:** Докторантура (`Doktora`)<br>*48m* |
| **`NGA`** | `0.20x` | **EN:** ND / HND (Polytechnic) (`ND / HND`)<br>**RU:** Диплом политехникума (`ND / HND`)<br>*24m* | **EN:** Bachelor's Degree (`B.Sc./B.A.`)<br>**RU:** Бакалавриат (`Бакалавр`)<br>*48m* | **EN:** Master's Degree (`M.Sc./M.A.`)<br>**RU:** Магистратура (`Магистр`)<br>*24m* | **EN:** MBA (`MBA`)<br>**RU:** MBA (`MBA`)<br>*24m* | **Direct-Entry**<br>Med: **MBBS** / **Врач (MBBS)** *72m*<br>Law: **LL.B. + Law School (BL)** / **Юрист (LL.B. / BL)** *60m* | **EN:** PhD Doctorate (`PhD`)<br>**RU:** Докторантура (`PhD`)<br>*48m* |
| **SimLOD Fallbacks** | By region (`0.15–1.00x`) | **Bologna/EU:** Higher VET (`VET`)<br>**CIS:** Колледж (`СПО`)<br>**Commonwealth:** Diploma (`HND`)<br>**Global:** Vocational Diploma / Проф. диплом | **Bologna/EU:** Bachelor (`36m`)<br>**CIS:** Бакалавриат (`48m`)<br>**Global:** Bachelor's Degree / Бакалавриат (`48m`) | **Bologna/EU:** Master (`24m`)<br>**CIS:** Магистратура (`24m`)<br>**Global:** Master's Degree / Магистратура (`24m`) | **Global:** MBA / MBA (`24m`) | **Bologna/EU:** Long-Cycle State Exam (`60m`, direct)<br>**CIS:** Специалитет (`60m`, direct)<br>**Commonwealth:** MBBS / LL.B. (`60m`, direct)<br>**North America:** MD / JD (`36–48m`, post-BA)<br>**Global:** Professional Degree / Проф. степень (`60m`, direct) | **Bologna/EU:** Doctorate (`Dr.`)<br>**CIS:** Аспирантура (`Канд. наук`)<br>**Global:** Doctorate (`PhD`) / Докторантура (`PhD`) |

> **German *Meister / Techniker* (DQR 6):** In `DEU`, earning `pe_engineering_license` on top of an `Ausbildung` (`applied_trades`) renders as *Meister / Staatlich geprüfter Techniker* and grants ISCED 6 parity for `plant_engineer` and technical operations roles.

### 1.3 Data Model & Save Migration (`internal/domain/modern`)

```go
// internal/domain/modern/education.go
const (
    DegreeVocational   = "vocational"   // ISCED 4/5
    DegreeBachelors    = "bachelors"    // ISCED 6
    DegreeMasters      = "masters"      // ISCED 7A
    DegreeMBA          = "mba"          // ISCED 7B
    DegreeProfessional = "professional" // ISCED 7P: Staatsexamen / Специалитет / MD / JD / MBBS
    DegreePhD          = "phd"          // ISCED 8
)

type EarnedDegree struct {
    Tier             string      `json:"tier"`                        // canonical engine tier
    MajorID          string      `json:"major_id"`                    // canonical ISCED-F faculty ID (§2)
    SpecializationID string      `json:"specialization_id,omitempty"` // optional narrow sub-specialization (§2)
    MinorMajorID     string      `json:"minor_major_id,omitempty"`    // optional interdisciplinary minor/double-major
    CountryISO3      string      `json:"country_iso3"`                // awarding country ISO3
    GradTick         kernel.Tick `json:"grad_tick"`
}
```

**`PersonComponent` additions (`internal/domain/modern/components.go`):**
- `EnrolledMajor string` (`json:"enrolled_major,omitempty"`)
- `EnrolledSpecialization string` (`json:"enrolled_specialization,omitempty"`)
- `EnrolledMinorMajor string` (`json:"enrolled_minor_major,omitempty"`)
- `EnrolledCountryISO3 string` (`json:"enrolled_country_iso3,omitempty"`)
- `EarnedDegrees []EarnedDegree` (`json:"earned_degrees,omitempty"`)
- Legacy `Degrees []string` remains synced on every graduation for backward compatibility; older saves without `EarnedDegrees` fall back to `MajorID: "general"`.
- **Cross-Border Portability:** Academic degrees (`EarnedDegrees`) transfer globally via ISCED 2011 tier equivalence while retaining their awarding country title. Regulated practice licenses (`licensed_md`, `bar_admitted`, `atpl_pilot_license`, etc.) are jurisdiction-scoped with a `35%`-cost recertification exam upon emigration.

---

## 2. Expanded Academic Faculties & Specializations (ISCED-F 2013 Aligned)

To avoid a narrow 6–8 major bottleneck while keeping `v0.8.0` shippable on schedule, academic fields are modeled as a **data-driven YAML catalog (`packs/modern-2026/faculties.yaml`)** anchored to UNESCO's [ISCED-F 2013 Fields of Education and Training](https://www.uis.unesco.org/en/methods-and-tools/isced) (`Broad Fields 01–10`, `Narrow Fields 011–104`).

The catalog defines **18 distinct Faculties** and **54 Sub-Specializations**, cleanly split into:
- **Core Starter Pack (8 Faculties — ships in `v0.8.0`):** Immediately covers every `v0.8.0` sector (`tech`, `energy`, `finance`, `real_estate`, `consumer`, `defense`, `healthcare`, `legal`) with zero dead faculties.
- **Expanded Faculty Pack (+10 Faculties — ships in the dedicated `v0.8.5` Faculties & Specializations Release):** Expands the university system to full real-world breadth (Civil/Mechanical Engineering, Pharmacy/Nursing/Dentistry, Business/Supply Chain, Psychology/Social Sciences, Education/Pedagogy, Architecture/Design, Agriculture/Biotech/Veterinary, Public Policy/Diplomacy, Aviation/Maritime Transport, Humanities/Languages) with zero kernel rewrites.

### 2.1 Core Starter Pack (`v0.8.0` — 8 Faculties)

| # | Faculty ID | ISCED-F 2013 | EN / RU Name | Sub-Specializations (3 per Faculty) | Allowed Tiers | Dur / Tuition Mult | MinEdu Delta | Secondary Track Synergy | Mapped Career Tracks | Gated Licenses / Certs & Mode |
| ---: | :--- | :---: | :--- | :--- | :--- | :---: | :---: | :--- | :--- | :--- |
| 1 | `cs_ict` | `061` | **Computer Science & ICT**<br>Компьютерные науки и ИТ | `software_eng` (Software Eng), `ai_data` (AI & Data Science), `cybersecurity` (Cybersecurity) | `voc`, `ba`, `ma`, `prof`*(RUS)*, `phd` | `1.00x` / `1.15x` | `+4` | `stem` (`+8%`), `trades` (`+4%` voc) | `tech`, `defense`, `science` | `cyber_cert` (**Soft** `+14%` / `-12%`) |
| 2 | `elec_energy_eng` | `071` | **Electrical, Energy & Systems Eng.**<br>Электротехника, энергетика и системы | `power_grids` (Power & Grids), `aerospace_defense` (Aerospace & Defense), `robotics_ee` (Electronics & Robotics) | `voc`, `ba`, `ma`, `prof`*(RUS)*, `phd` | `1.05x` / `1.20x` | `+6` | `stem` (`+8%`), `trades` (`+5%`) | `energy`, `defense`, `tech` | `pe_engineering_license` (**Soft** `+14%` / `-12%`) |
| 3 | `medicine_clinical` | `091` | **Medicine & Clinical Surgery**<br>Медицина и клиническая хирургия | `general_med` (Internal Medicine), `surgery` (Clinical Surgery), `neuro_cardio` (Cardiology & Neurology) | `prof` *(MD/StEx/Спец/MBBS)*, `phd` | `1.25x` / `1.85x` | `+12` | `stem` (`+8%`), `athletics` (`+4%`) | `medicine` (`healthcare`), `science` | `medical_board_license` (**Hard Gate** for Physician+) |
| 4 | `law_jurisprudence` | `042` | **Law & Jurisprudence**<br>Право и юриспруденция | `corporate_ma` (Corporate & M&A), `litigation` (Litigation & Criminal), `intl_tax_law` (International & Tax Law) | `voc`*(Paralegal)*, `ba`*(LL.B./Pre)*, `prof`*(JD/StEx/Спец)*, `ma`*(LL.M.)*, `phd` | `1.00x` / `1.45x` | `+8` | `humanities` (`+8%`), `economics` (`+5%`) | `law` (`legal`), `finance` (compliance) | `bar_exam_license` (**Hard Gate** for Attorney+) |
| 5 | `economics_finance` | `031` / `041` | **Economics & Finance**<br>Экономика и финансы | `quant_finance` (Quant Finance), `corp_accounting` (Corporate Finance & Audit), `macroeconomics` (Macro & Monetary) | `voc`, `ba`, `ma`, `mba`, `phd` | `1.00x` / `1.15x` | `+4` | `economics` (`+8%`), `stem` (`+4%`) | `finance`, `real_estate`, `consumer` (mgmt) | `cfa_charter` (**Soft** `+14%` / `-10%`) |
| 6 | `natural_sciences` | `051` / `053` / `054` | **Natural Sciences & Mathematics**<br>Естественные науки и математика | `physics_math` (Physics & Math), `chem_materials` (Chemistry & Materials), `molecular_bio` (Molecular Biology) | `ba`, `ma`, `phd` | `1.00x` / `1.00x` | `+6` | `stem` (`+8%`) | `science`, `tech` (R&D/quant), `defense` | **Hard Gate** for `science` Rung `2+` *(shared with `cs_ict`/`elec_energy_eng`/`medicine_clinical`)* |
| 7 | `arts_media_journalism` | `021` / `032` | **Arts, Media & Journalism**<br>Искусство, медиа и журналистика | `journalism` (Investigative Journalism), `brand_media` (Digital Media & Brand), `film_creative` (Film & Performing Arts) | `voc`, `ba`, `ma`, `phd` | `1.00x` / `0.90x` | `-2` | `humanities` (`+8%`), `athletics` (`+3%`) | `consumer` (brand/creative), `law` (pre-law) | **Soft** (`+14%` Brand/Creative; `+8%` Reputation events) |
| 8 | `applied_trades` | `071` / `072` | **Applied Industrial Trades**<br>Прикладные профессии и технологии | `elec_hvac` (Electrical & HVAC), `industrial_cnc` (Industrial Mechanics & CNC), `it_field_ops` (Field IT & Telecom) | `voc`, `ba` *(FH / Applied)* | `0.90x` / `0.75x` | `-4` | `trades` (`+10%`), `athletics` (`+4%`) | `energy` (field/plant), `tech` (support), `real_estate` | `pe_engineering_license` / DEU *Meister* (**Soft** `+15%`) |

### 2.2 Expanded Faculty Pack (`v0.8.5` Dedicated Expansion — +10 Faculties, 18 Total)

| # | Faculty ID | ISCED-F 2013 | EN / RU Name | Sub-Specializations (3 per Faculty) | Allowed Tiers | Dur / Tuition Mult | MinEdu Delta | Secondary Track Synergy | Mapped Career Tracks & New Expansion Ladders | Gated Licenses / Certs & Mode |
| ---: | :--- | :---: | :--- | :--- | :--- | :---: | :---: | :--- | :--- | :--- |
| 9 | `civil_mech_eng` | `071` / `073` | **Civil & Mechanical Engineering**<br>Строительство и машиностроение | `structural_civil` (Civil & Structural), `mech_auto` (Mechanical & Automotive), `mining_infra` (Mining & Heavy Infra) | `voc`, `ba`, `ma`, `prof`*(RUS)*, `phd` | `1.05x` / `1.15x` | `+5` | `stem` (`+8%`), `trades` (`+6%`) | `real_estate` (Structural/Dev Eng), `energy`, `defense` | `pe_engineering_license` (**Hard Gate** for Structural Sign-Off) |
| 10 | `pharmacy_nursing` | `091` | **Pharmacy, Dentistry & Nursing**<br>Фармация, стоматология и сестринское дело | `clinical_nursing` (Clinical Nursing), `pharmacology` (Pharmacy & Pharma R&D), `dentistry` (Dental Medicine) | `voc`*(Nurse)*, `ba`, `prof`*(PharmD/DDS/StEx)*, `phd` | `1.10x` / `1.50x` | `+8` | `stem` (`+8%`) | `medicine` (`healthcare`: Nurse, Pharmacist, Dentist, Pharma R&D) | `allied_health_license` (**Hard Gate** for Pharmacist / Dentist / RN) |
| 11 | `business_management` | `041` | **Business, Management & Supply Chain**<br>Бизнес, менеджмент и логистика | `strategy_ops` (Corporate Strategy), `marketing_growth` (Marketing & Growth), `supply_chain` (Global Supply Chain) | `voc`, `ba`, `ma`, `mba`, `phd` | `1.00x` / `1.15x` | `0` | `economics` (`+8%`), `humanities` (`+4%`) | All **Management** branches (`consumer`, `finance`, `real_estate`, `tech` ops) + `+10%` Business launch odds | `exec_coaching`, `pmp_ops_cert` (**Soft** `+12%` Mgmt tracks) |
| 12 | `psychology_social` | `031` / `092` | **Psychology & Social Sciences**<br>Психология и социальные науки | `clinical_psych` (Clinical Psychology), `org_hr_psych` (Organizational & HR Psych), `sociology_data` (Sociology & Social Work) | `ba`, `ma`, `phd` | `1.00x` / `0.95x` | `+2` | `humanities` (`+8%`), `stem` (`+3%`) | `healthcare` (Psychotherapist), `consumer`/`tech` (People & HR Director), `science` | `clinical_psych_license` (**Hard Gate** for Clinical Therapist; Soft for HR) |
| 13 | `education_pedagogy` | `011` | **Education & Pedagogy**<br>Педагогика и образование | `stem_teaching` (Secondary STEM Teaching), `higher_ed_admin` (Academic Admin), `edtech_design` (EdTech & Curriculum) | `ba`, `ma`, `prof`*(DEU Lehramt)*, `phd` | `1.00x` / `0.80x` | `0` | `humanities` (`+6%`), `stem` (`+4%`) | New `education` ladder (Teacher -> Senior Educator -> School Principal / University Dean), `science` | `teaching_license` (**Hard Gate** for public-school roles; `+10%` child tutoring bonus) |
| 14 | `architecture_design` | `073` / `021` | **Architecture, Urbanism & Design**<br>Архитектура, урбанистика и дизайн | `architecture` (Building Architecture), `urban_planning` (Urban Planning), `industrial_ux` (Industrial & Product UX) | `ba`, `ma`, `prof`*(M.Arch/Спец)*, `phd` | `1.10x` / `1.20x` | `+4` | `stem` (`+5%`), `humanities` (`+5%`) | `real_estate` (Architect -> Principal Architect / Urban Dev Director), `tech` (Product/UX Design) | `architect_license` (**Hard Gate** for Lead Architect; Soft for UX) |
| 15 | `agri_biotech_vet` | `081` / `084` / `052` | **Agriculture, Biotech & Veterinary**<br>Агротехнологии, биотех и ветеринария | `agritech_genetics` (AgriTech & Crop Biotech), `veterinary` (Veterinary Medicine), `climate_env` (Climate & Environmental Eng.) | `voc`, `ba`, `ma`, `prof`*(DVM/Спец)*, `phd` | `1.05x` / `1.15x` | `+4` | `stem` (`+6%`), `trades` (`+5%`) | `healthcare` (Veterinarian / BioTech), `energy` (Climate/Renewables), `consumer` (AgriBusiness) | `vet_board_license` (**Hard Gate** for Vet; Soft for Agri/ESG) |
| 16 | `public_policy_diplomacy` | `031` / `103` | **Public Policy, Diplomacy & Security**<br>Госуправление, дипломатия и безопасность | `diplomacy_ir` (Diplomacy & IR), `public_policy` (Public Policy & Governance), `defense_security` (Security & Intelligence) | `ba`, `ma`*(MPP/MPA)*, `phd` | `1.00x` / `1.10x` | `+4` | `humanities` (`+8%`), `economics` (`+5%`) | `legal` (Regulatory Policy), `defense` (Strategic Analyst), `politics` (`+15%` lobbying/civic clout; Diplomat ladder) | Security Clearance / Foreign Service Exam (**Soft** `+14%` policy/defense) |
| 17 | `aviation_maritime` | `104` | **Aviation, Maritime & Transport**<br>Авиация, морское дело и транспорт | `commercial_pilot` (Commercial Aviation), `marine_nav` (Maritime Officer & Marine Eng.), `atc_rail_ops` (Air Traffic & Rail Ops) | `voc`*(Flight/Cadet)*, `ba`*(Aviation/Marine)*, `prof`*(RUS Спец.)* | `1.00x` / `1.70x` | `+4` | `stem` (`+6%`), `trades` (`+6%`), `athletics` (`+4%`) | New `transport` / `energy` ladder (First Officer -> Airline Captain; Second Mate -> Ship Master; Fleet Ops Director) | `atpl_pilot_license` / `stcw_maritime_license` (**Hard Gate** + Health `>= 65` medical check) |
| 18 | `humanities_languages` | `022` / `023` | **Humanities, History & Languages**<br>Гуманитарные науки, история и лингвистика | `linguistics_trans` (Applied Linguistics), `philosophy_ethics` (Philosophy & AI Ethics), `history_culture` (History & Cultural Studies) | `ba`, `ma`, `phd` | `1.00x` / `0.80x` | `-2` | `humanities` (`+10%`) | `consumer` (Publishing/Localization), `law` (Pre-Law), `public_policy_diplomacy`, `education`; `+15%` cross-border visa/relocation affinity | **Soft** (`+12%` cross-border/expat roles & international opportunities) |

### 2.3 Data-Driven Faculty Pack Schema (`packs/modern-2026/faculties.yaml`)

```go
// internal/domain/modern/education.go
type SpecializationDef struct {
    ID          string  `yaml:"id" json:"id"`
    NameKey     string  `yaml:"name_key" json:"name_key"`
    BonusTag    string  `yaml:"bonus_tag,omitempty" json:"bonus_tag,omitempty"`       // e.g., "ai_data", "surgery", "corporate_ma"
    OddsBonus   float64 `yaml:"odds_bonus,omitempty" json:"odds_bonus,omitempty"`     // +0.05 extra match on exact specialty role/opportunity
}

type FacultyDef struct {
    ID               string              `yaml:"id" json:"id"`
    ISCEDFCode       string              `yaml:"isced_f_code" json:"isced_f_code"`         // official UNESCO ISCED-F 2013 narrow code
    PackTier         string              `yaml:"pack_tier" json:"pack_tier"`               // "core" (v0.8.0) | "expanded" (v0.8.5)
    NameKey          string              `yaml:"name_key" json:"name_key"`
    ShortKey         string              `yaml:"short_key" json:"short_key"`               // <= 16 cells for 80x24 badges
    AllowedTiers     []string            `yaml:"allowed_tiers" json:"allowed_tiers"`
    DurationMult     float64             `yaml:"duration_mult" json:"duration_mult"`
    TuitionMult      float64             `yaml:"tuition_mult" json:"tuition_mult"`
    MinEduDelta      float64             `yaml:"min_edu_delta" json:"min_edu_delta"`
    SelectivityDelta float64             `yaml:"selectivity_delta" json:"selectivity_delta"`
    SecondaryTracks  map[string]float64  `yaml:"secondary_tracks,omitempty" json:"secondary_tracks,omitempty"`
    FavoredTracks    []string            `yaml:"favored_tracks" json:"favored_tracks"`
    Specializations  []SpecializationDef `yaml:"specializations,omitempty" json:"specializations,omitempty"`
}
```

### 2.4 Admission, Tuition & Licensing Rules

1. **Tuition Formula (`enrollEducationHandler.Plan`):**
   $$\text{TuitionLocal} = \text{round}\!\Big(\text{Spec.TuitionUSD} \times \text{Faculty.TuitionMult} \times \text{CountryProfile.TuitionMult} \times \text{MinorMult} \times \text{FX}_{\text{ccy}} \times \frac{\text{CPI}}{\text{Redenom}} \times (1 - \text{ScholarshipDiscount})\Big)$$
   - `MinorMult = 1.15` if taking an optional interdisciplinary minor, else `1.00`.
   - **Deferred Student Loan (`UseLoan: true`):** Available when `CreditScore >= 620` and cash is insufficient; `interest = Country.NeutralRate + 0.02`, 120-month amortization starting at graduation, strict SFC transfer `Country.HouseholdPoolID -> ActorID -> edu:tuition`.
2. **Gated Certifications & Professional Licensure (`packs/modern-2026/items.yaml` + `kernel.ItemDef`):**
   Extend `kernel.ItemDef` (`internal/kernel/entity.go`) with optional eligibility and exam fields (`RequiredDegrees`, `RequiredMajors`, `RequiredSectors`, `RequiredMinRung`, `RequiredBranch`, `AllowBusinessOwner`, `RequiredMinHealth`, `ExamBaseOdds`).

| Credential Item ID | Pack Tier | EN / RU Name | Price (USD) | Eligibility Gate | Exam Base Odds | Granted Tags & Effect |
| :--- | :---: | :--- | ---: | :--- | :---: | :--- |
| `cyber_cert` *(re-gated)* | Core | **Cloud & Security Cert** / Сертификат Cloud и ИБ | `$900` | Faculty in `[cs_ict, elec_energy_eng, natural_sciences, applied_trades]` OR `tech`/`defense` job OR `Edu >= 48` | `0.78` | `certified_tech`, `remote_ready`; `+6 Edu`; `+10%` Tech IC odds |
| `exec_coaching` *(re-gated)* | Core | **Executive Leadership Program** / Программа лидерства | `$4,500` | `Rung >= 3` OR `Branch == management` OR `business_management` degree OR Business Owner | `1.00` | `leadership`; `+8 Rep`, `+3 Edu`; `+12%` Mgmt odds |
| `medical_board_license` | Core | **Medical Board License / Residency** / Аккредитация врача (Ординатура / Approbation / USMLE) | `$1,800` | `EarnedDegree`: `professional` + `medicine_clinical` | `0.68` | `licensed_md`; **Hard-unlocks** `attending_physician`+ |
| `bar_exam_license` | Core | **Bar Admission / Legal License** / Статус адвоката (Bar / 2. Staatsexamen) | `$1,500` | `EarnedDegree`: `law_jurisprudence` + (`professional` OR direct-LL.B. `bachelors`) | `0.62` | `bar_admitted`; **Hard-unlocks** `legal_associate`+ |
| `cfa_charter` | Core | **CFA / CPA Financial Charter** / Сертификат CFA / CPA | `$2,200` | `bachelors+` AND (`economics_finance`/`natural_sciences`/`business_management` OR `finance` job) | `0.58` | `finance_certified`; `+6 Edu`, `+6 Rep`; `+12%` Finance IC/Mgmt |
| `pe_engineering_license` | Core | **Chartered / PE / Meister License** / Аттестация инженера (PE / Meister) | `$1,200` | `vocational+` AND `elec_energy_eng`/`civil_mech_eng`/`applied_trades` | `0.72` | `licensed_engineer`; `+12%` Energy/Defense/Civil; DEU `Meister` = DQR 6 |
| `allied_health_license` | Expanded | **Pharmacy / Dental / RN Board License** / Аккредитация провизора / стоматолога / медсестры | `$1,100` | `pharmacy_nursing` (`vocational+` RN; `professional` PharmD/DDS) | `0.72` | `licensed_allied_health`; **Hard-unlocks** Pharmacist / Dentist / Senior RN |
| `architect_license` | Expanded | **Registered Architect License** / Лицензия архитектора (ARB / NCARB) | `$1,400` | `architecture_design` (`bachelors+`/`professional`) | `0.66` | `licensed_architect`; **Hard-unlocks** Lead Architect / Urban Director |
| `clinical_psych_license` | Expanded | **Clinical Psychologist License** / Лицензия клинического психолога | `$1,300` | `psychology_social` (`masters+`/`phd`) | `0.70` | `licensed_psych`; **Hard-unlocks** Clinical Psychotherapist |
| `teaching_license` | Expanded | **State Teaching Certification** / Педагогическая аттестация (Lehramt / QTS) | `$750` | `education_pedagogy` (`bachelors+`/`professional`) | `0.80` | `licensed_teacher`; **Hard-unlocks** public school career track |
| `vet_board_license` | Expanded | **Veterinary Board License** / Ветеринарная лицензия (NAVLE) | `$1,300` | `agri_biotech_vet` (`professional`/`masters`) | `0.70` | `licensed_vet`; **Hard-unlocks** Veterinary Surgeon |
| `atpl_pilot_license` | Expanded | **Commercial Pilot / Maritime Master License** / Лицензия пилота ATPL / Капитана STCW | `$3,800` | `aviation_maritime` (`vocational+`) AND `Health >= 65` AND `!CongLame` | `0.64` | `licensed_transport_cmd`; **Hard-unlocks** Commercial Pilot / Ship Officer |

> **Exam Failure & Non-Resale Invariant:** Failed licensing exams retain fee payment (`ActorID -> HouseholdPoolID`), apply `+6` Stress, grant `+2 Edu`, and impose a `3-month` retake cooldown. All credentials have `liquidity: 0.0` (non-resellable).

---

## 3. Human-Readable Seniority Grades & Dual IC vs. Management Career Ladders

### 3.1 Removing Raw `[L1]..[L5]` Tokens Across the UI

All raw level strings (`[L1]..[L5]`) are eliminated from `internal/tui/views.go`, `internal/tui/desk.go`, `internal/tui/layout_test.go`, and `tools/balance/main.go`.

- **Career Profile / Desk Subtitle:** `Senior Software Engineer · IC (Regional Remote)` / `Старший разработчик · Спец. (Удалёнка, регион)`
- **Job List / Interview Card:** `[IC · Staff] Staff Software Engineer · Global · $14.6K/mo` / `[Упр. · Директор] Финансовый директор · Регион · 680K ₽/мес.`
- **Pre-Fork Core Roles:** `[Entry]`, `[Junior]`, `[Middle]`, `[Resident]` / `[Стажёр]`, `[Младший]`, `[Специалист]`, `[Ординатор]`

| `grade_key` | EN Badge | RU Badge | Branch Scope |
| :--- | :--- | :--- | :--- |
| `entry` / `apprentice` | `Entry` / `Apprentice` | `Стажёр` / `Подмастерье` | `core` |
| `junior` / `middle` / `resident` | `Junior` / `Middle` / `Resident` | `Младший` / `Специалист` / `Ординатор` | `core` |
| `senior` / `staff` / `principal` / `fellow` | `Senior` / `Staff` / `Principal` / `Fellow` | `Старший` / `Ведущий` / `Главный` / `Академик` | `ic` |
| `team_lead` / `manager` / `director` / `vp` / `partner` / `chief` | `Team Lead` / `Manager` / `Director` / `VP` / `Partner` / `Chief` | `Тимлид` / `Менеджер` / `Директор` / `Вице-президент` / `Партнёр` / `Главврач / C-Level` | `management` |

Branch prefixes: `modern.branch.ic` = `"IC"` / `"Спец."`; `modern.branch.management` = `"Mgmt"` / `"Упр."`.

### 3.2 Dual IC vs. Management Branching Mechanics

```mermaid
flowchart LR
    E["Entry / Apprentice (Rung 1)"] --> J["Junior (Rung 2)"]
    J --> M["Middle / Attending / Associate (Rung 3 — Fork)"]
    M -->|"Specialist / IC Track"| S["Senior IC (Rung 4)"]
    S --> ST["Staff / Consultant (Rung 5)"]
    ST --> P["Principal / Fellow (Rung 6)"]
    M -->|"Management Track"| TL["Team Lead / Dept Lead (Rung 4)"]
    S -.->|"Lateral Switch"| EM
    TL --> EM["Manager / Practice Lead (Rung 5)"]
    EM --> D["Director / Dept Head (Rung 6)"]
    D --> VP["VP / Partner / Chief (Rung 7)"]
```

**Schema Extension (`internal/domain/modern/defs.go` — `CareerDef`):**
- Add `Branch` (`core` | `ic` | `management`), `GradeKey`, `NextICCareerID`, `NextMgmtCareerID`, `RequiredMajors []string`, `MajorGateMode` (`hard` | `soft` | `""`), and `RequiredCredTag`.
- **IC Track Mechanics:** Scales with `INT`, `Education`, `MajorMatch`, technical certs (`cyber_cert`, `cfa_charter`, `pe_engineering_license`); lower `BandwidthCost` (`48–52`) and broader remote access (`regional`/`global`).
- **Management Track Mechanics:** Scales with `CHA`, `Reputation`, `MBA`, `leadership` (`exec_coaching`); higher `BandwidthCost` (`52–58`), highest pay ceiling (`2.45x–2.95x`), `+10%` business-launch bonus, and `+8%` political lobbying clout.
- **Interactive Promotion Fork Interrupt (`career_promotion_fork`):** Passing annual promotion (`TenureMonths >= 24 && Performance >= 72`) at any branching rung presents 3 zero-cost choices: `choose_ic`, `choose_mgmt`, or `stay_raise` (`+7%` same-rung retention raise, Stress `-3`).

### 3.3 Sector Additions & Full Proposed `packs/modern-2026/careers.yaml` Rung Table (`v0.8.0` Core)

Add 2 sectors to `packs/modern-2026/sectors.yaml` (`healthcare` and `legal`, auto-spawned across all cities/countries via `bootstrap.go` and `simlod.go`), while preserving all existing `v0.6` Career IDs for save/test compatibility.

#### A. Technology (`sector: tech`, `track: tech`)

| Career ID | EN Title | RU Title | Branch | Grade | Rung | WageMult | Req. Degree | Req. Faculties (Mode) | MinEdu | BW | Remote | Layoff | Next / Fork |
| :--- | :--- | :--- | :---: | :--- | :---: | ---: | :--- | :--- | ---: | ---: | :--- | ---: | :--- |
| `it_support_tech` | IT Support Specialist | Специалист IT-поддержки | `core` | `entry` | 1 | `0.85` | `vocational` | `cs_ict, applied_trades` (soft) | 24 | 42 | `onsite` | 0.04 | `junior_developer` |
| `junior_developer` | Junior Software Engineer | Младший инженер-программист | `core` | `junior` | 2 | `1.15` | `bachelors` | `cs_ict, natural_sciences, elec_energy_eng` (soft) | 38 | 44 | `domestic` | 0.04 | `software_engineer` |
| `software_engineer` | Software Engineer | Инженер-программист | `core` | `middle` | 3 | `1.48` | `bachelors` | `cs_ict, natural_sciences, elec_energy_eng` (soft) | 48 | 46 | `regional` | 0.03 | **IC:** `senior_software_engineer`<br>**Mgmt:** `tech_team_lead` |
| `senior_software_engineer` | Senior Software Engineer | Старший инженер-программист | `ic` | `senior` | 4 | `1.82` | `bachelors` | `cs_ict, natural_sciences` (soft) | 58 | 48 | `regional` | 0.03 | **IC:** `staff_engineer`<br>**Mgmt:** `engineering_manager` |
| `staff_engineer` | Staff Software Engineer | Ведущий инженер (Staff) | `ic` | `staff` | 5 | `2.15` | `bachelors` | `cs_ict, natural_sciences` (soft) | 66 | 50 | `global` | 0.02 | `principal_architect` |
| `principal_architect` | Principal Systems Architect | Главный системный архитектор | `ic` | `principal` | 6 | `2.50` | `masters` *(pref)* | `cs_ict, natural_sciences` (soft) | 74 | 52 | `global` | 0.02 | — |
| `tech_team_lead` | Tech Team Lead | Тимлид разработки | `management` | `team_lead` | 4 | `1.85` | `bachelors` | `cs_ict, business_management` (soft) | 56 | 50 | `regional` | 0.03 | `engineering_manager` |
| `engineering_manager` | Engineering Manager | Руководитель разработки (EM) | `management` | `manager` | 5 | `2.20` | `bachelors` | `cs_ict, business_management, economics_finance` (soft) | 64 | 54 | `regional` | 0.03 | `director_of_engineering` |
| `director_of_engineering` | Director of Engineering | Директор по разработке | `management` | `director` | 6 | `2.55` | `mba` *(pref)* | `cs_ict, business_management, economics_finance` (soft) | 70 | 56 | `global` | 0.03 | `vp_of_engineering` |
| `vp_of_engineering` | VP of Engineering | Вице-президент по инженерии | `management` | `vp` | 7 | `2.85` | `mba` *(pref)* | `cs_ict, business_management, economics_finance` (soft) | 76 | 58 | `global` | 0.03 | — |

#### B. Finance (`sector: finance`, `track: finance`)

| Career ID | EN Title | RU Title | Branch | Grade | Rung | WageMult | Req. Degree | Req. Faculties (Mode) | MinEdu | BW | Remote | Layoff | Next / Fork |
| :--- | :--- | :--- | :---: | :--- | :---: | ---: | :--- | :--- | ---: | ---: | :--- | ---: | :--- |
| `bank_teller` | Retail Bank Specialist | Специалист банка | `core` | `entry` | 1 | `0.82` | — | `economics_finance, business_management` (soft) | 22 | 42 | `onsite` | 0.04 | `junior_analyst` |
| `junior_analyst` | Junior Financial Analyst | Младший финансовый аналитик | `core` | `junior` | 2 | `1.22` | `bachelors` | `economics_finance, natural_sciences, business_management` (soft) | 40 | 48 | `domestic` | 0.04 | `financial_associate` |
| `financial_associate` | Financial Analyst | Финансовый аналитик | `core` | `middle` | 3 | `1.58` | `bachelors` | `economics_finance, natural_sciences` (soft) | 52 | 50 | `domestic` | 0.04 | **IC:** `senior_quant_analyst`<br>**Mgmt:** `finance_manager` |
| `senior_quant_analyst` | Senior Quantitative Analyst | Старший квантовый аналитик | `ic` | `senior` | 4 | `1.95` | `masters` | `economics_finance, natural_sciences, cs_ict` (soft) | 62 | 50 | `regional` | 0.03 | `principal_strategist` |
| `principal_strategist` | Principal Investment Strategist | Главный инвестиционный стратег | `ic` | `principal` | 5 | `2.45` | `masters` | `economics_finance, natural_sciences` (soft) | 72 | 52 | `global` | 0.02 | — |
| `finance_manager` | Corporate Finance Manager | Менеджер корпоративных финансов | `management` | `manager` | 4 | `1.92` | `bachelors` | `economics_finance, business_management` (soft) | 60 | 52 | `domestic` | 0.04 | `finance_director` |
| `finance_director` | Finance Director | Финансовый директор | `management` | `director` | 5 | `2.28` | `mba` | `economics_finance, business_management` (soft) | 66 | 54 | `regional` | 0.03 | `vp_finance` |
| `vp_finance` | VP of Corporate Finance | Вице-президент по финансам | `management` | `vp` | 6 | `2.75` | `mba` | `economics_finance, business_management` (soft) | 74 | 56 | `regional` | 0.03 | — |

#### C. Medicine & Clinical Health (`sector: healthcare`, `track: medicine`)

| Career ID | EN Title | RU Title | Branch | Grade | Rung | WageMult | Req. Degree | Req. Faculties (Mode) | Cred Tag | MinEdu | BW | Remote | Layoff | Next / Fork |
| :--- | :--- | :--- | :---: | :--- | :---: | ---: | :--- | :--- | :--- | ---: | ---: | :--- | ---: | :--- |
| `clinical_nurse` | Registered Clinical Nurse | Медицинская сестра / Медбрат | `core` | `entry` | 1 | `0.98` | `vocational` | `medicine_clinical, pharmacy_nursing` (**hard**) | — | 32 | 46 | `onsite` | 0.01 | `senior_clinical_nurse` |
| `senior_clinical_nurse` | Senior Clinical Nurse Specialist | Старшая медсестра / Медбрат | `ic` | `senior` | 2 | `1.38` | `bachelors` | `medicine_clinical, pharmacy_nursing` (**hard**) | — | 48 | 46 | `onsite` | 0.01 | — |
| `medical_resident` | Medical Resident | Врач-ординатор | `core` | `resident` | 2 | `1.18` | `professional` | `medicine_clinical` (**hard**) | — | 58 | 54 | `onsite` | 0.01 | `attending_physician` |
| `attending_physician` | Attending Physician | Врач-специалист | `core` | `middle` | 3 | `1.95` | `professional` | `medicine_clinical` (**hard**) | `licensed_md` | 66 | 50 | `onsite` | 0.01 | **IC:** `senior_surgeon`<br>**Mgmt:** `medical_dept_head` |
| `senior_surgeon` | Senior Consultant Physician | Ведущий врач-хирург / Консультант | `ic` | `staff` | 4 | `2.45` | `professional` | `medicine_clinical` (**hard**) | `licensed_md` | 74 | 52 | `onsite` | 0.01 | `chief_clinical_specialist` |
| `chief_clinical_specialist` | Principal Clinical Specialist | Главный профильный специалист | `ic` | `principal` | 5 | `2.80` | `professional` | `medicine_clinical` (**hard**) | `licensed_md` | 80 | 52 | `onsite` | 0.01 | — |
| `medical_dept_head` | Head of Clinical Department | Заведующий отделением | `management` | `director` | 4 | `2.40` | `professional` | `medicine_clinical` (**hard**) | `licensed_md` | 70 | 54 | `onsite` | 0.01 | `chief_medical_officer` |
| `chief_medical_officer` | Chief Medical Officer | Главный врач (CMO) | `management` | `chief` | 5 | `2.90` | `professional` | `medicine_clinical` (**hard**) | `licensed_md` | 78 | 56 | `domestic` | 0.01 | — |

#### D. Law & Jurisprudence (`sector: legal`, `track: law`)

| Career ID | EN Title | RU Title | Branch | Grade | Rung | WageMult | Req. Degree | Req. Faculties (Mode) | Cred Tag | MinEdu | BW | Remote | Layoff | Next / Fork |
| :--- | :--- | :--- | :---: | :--- | :---: | ---: | :--- | :--- | :--- | ---: | ---: | :--- | ---: | :--- |
| `paralegal_specialist` | Paralegal Specialist | Помощник юриста | `core` | `entry` | 1 | `0.92` | `vocational` | `law_jurisprudence, public_policy_diplomacy, humanities_languages` (soft) | — | 32 | 44 | `onsite` | 0.03 | `junior_legal_associate` |
| `junior_legal_associate` | Junior Legal Associate | Младший юрист | `core` | `junior` | 2 | `1.32` | `professional` *(or direct LL.B.)* | `law_jurisprudence` (**hard**) | — | 52 | 50 | `domestic` | 0.03 | `legal_associate` |
| `legal_associate` | Licensed Attorney / Associate | Юрист / Адвокат | `core` | `middle` | 3 | `1.75` | `professional` *(or direct LL.B.)* | `law_jurisprudence` (**hard**) | `bar_admitted` | 60 | 52 | `domestic` | 0.02 | **IC:** `senior_litigation_counsel`<br>**Mgmt:** `legal_practice_lead` |
| `senior_litigation_counsel` | Senior Trial Counsel | Старший судебный адвокат | `ic` | `senior` | 4 | `2.22` | `professional` | `law_jurisprudence` (**hard**) | `bar_admitted` | 68 | 52 | `domestic` | 0.02 | `principal_counsel` |
| `principal_counsel` | Principal Appellate Counsel | Главный советник по праву | `ic` | `principal` | 5 | `2.60` | `professional` | `law_jurisprudence` (**hard**) | `bar_admitted` | 76 | 52 | `regional` | 0.02 | — |
| `legal_practice_lead` | Head of Legal Practice | Руководитель юр. практики | `management` | `director` | 4 | `2.30` | `professional` | `law_jurisprudence` (**hard**) | `bar_admitted` | 68 | 54 | `domestic` | 0.02 | `managing_law_partner` |
| `managing_law_partner` | Managing Law Partner | Управляющий партнёр юрфирмы | `management` | `partner` | 5 | `2.95` | `professional` | `law_jurisprudence` (**hard**) | `bar_admitted` | 76 | 58 | `regional` | 0.02 | — |

#### E. Science, Energy, Consumer & Media, Real Estate, Defense

| Track / Sector | Career ID | EN Title | RU Title | Branch | Grade | Rung | WageMult | Req. Degree | Req. Faculties (Mode) | MinEdu | BW | Remote | Layoff | Next / Fork |
| :--- | :--- | :--- | :--- | :---: | :--- | :---: | ---: | :--- | :--- | ---: | ---: | :--- | ---: | :--- |
| `science` / `tech` | `research_assistant` | Junior Research Assistant | Младший научный сотрудник | `core` | `junior` | 1 | `0.95` | `bachelors` | `natural_sciences, cs_ict, medicine_clinical, agri_biotech_vet` (soft) | 44 | 44 | `onsite` | 0.02 | `research_associate` |
| `science` / `tech` | `research_associate` | Research Associate | Научный сотрудник | `core` | `middle` | 2 | `1.22` | `masters` | `natural_sciences, cs_ict, elec_energy_eng, medicine_clinical, agri_biotech_vet` (**hard**) | 54 | 45 | `domestic` | 0.02 | `postdoc_researcher` |
| `science` / `tech` | `postdoc_researcher` | Postdoctoral Researcher | Постдок-исследователь | `core` | `senior` | 3 | `1.45` | `phd` | Same as above (**hard**) | 64 | 46 | `regional` | 0.02 | **IC:** `senior_research_scientist`<br>**Mgmt:** `principal_investigator` |
| `science` / `tech` | `senior_research_scientist` | Staff Research Scientist | Ведущий научный сотрудник | `ic` | `staff` | 4 | `1.92` | `phd` | Same as above (**hard**) | 72 | 48 | `global` | 0.02 | `distinguished_fellow` |
| `science` / `tech` | `distinguished_fellow` | Distinguished Research Fellow | Главный научный сотрудник | `ic` | `fellow` | 5 | `2.45` | `phd` | Same as above (**hard**) | 82 | 48 | `global` | 0.01 | — |
| `science` / `tech` | `principal_investigator` | Principal Investigator (PI) | Руководитель научной группы | `management` | `team_lead` | 4 | `1.95` | `phd` | Same as above (**hard**) | 72 | 50 | `global` | 0.02 | `lab_director` |
| `science` / `tech` | `lab_director` | Research Lab Director | Директор научной лаборатории | `management` | `director` | 5 | `2.55` | `phd` | Same as above (**hard**) | 80 | 54 | `global` | 0.01 | — |
| `energy` / `energy` | `field_technician` | Energy Field Technician | Полевой техник энергетики | `core` | `apprentice` | 1 | `1.05` | `vocational` | `applied_trades, elec_energy_eng, civil_mech_eng` (soft) | 28 | 45 | `onsite` | 0.03 | `plant_engineer` |
| `energy` / `energy` | `plant_engineer` | Power Plant Engineer | Инженер энергостанции | `core` | `middle` | 2 | `1.50` | `bachelors` *(or DEU Meister)* | `elec_energy_eng, civil_mech_eng, applied_trades` (soft) | 46 | 46 | `onsite` | 0.03 | **IC:** `senior_grid_engineer`<br>**Mgmt:** `energy_operations_director` |
| `energy` / `energy` | `senior_grid_engineer` | Principal Grid Architect | Главный инженер энергосетей | `ic` | `principal` | 3 | `2.10` | `bachelors` | `elec_energy_eng, civil_mech_eng` (soft) | 64 | 48 | `domestic` | 0.02 | — |
| `energy` / `energy` | `energy_operations_director` | Energy Operations Director | Директор энергоопераций | `management` | `director` | 3 | `2.25` | `bachelors` | `elec_energy_eng, business_management, economics_finance` (soft) | 64 | 52 | `domestic` | 0.02 | — |
| `consumer` / `consumer` | `retail_associate` | Retail Associate | Специалист розницы | `core` | `entry` | 1 | `0.72` | — | Any | 15 | 42 | `onsite` | 0.05 | **IC:** `marketing_specialist`<br>**Mgmt:** `store_manager` |
| `consumer` / `consumer` | `marketing_specialist` | Brand & Media Strategist | Бренд- и медиа-стратег | `ic` | `middle` | 2 | `1.22` | `bachelors` | `arts_media_journalism, business_management, humanities_languages` (soft) | 40 | 44 | `regional` | 0.04 | `principal_creative_director` |
| `consumer` / `consumer` | `principal_creative_director` | Principal Brand Architect | Главный бренд-директор (IC) | `ic` | `principal` | 3 | `1.95` | `bachelors` | `arts_media_journalism, business_management, architecture_design` (soft) | 58 | 48 | `global` | 0.03 | — |
| `consumer` / `consumer` | `store_manager` | Store Operations Manager | Управляющий магазином | `management` | `manager` | 2 | `1.15` | — | Any (`business_management` soft) | 32 | 46 | `onsite` | 0.04 | `regional_ops_vp` |
| `consumer` / `consumer` | `regional_ops_vp` | VP of Regional Operations | Региональный операционный вице-президент | `management` | `vp` | 3 | `1.98` | `mba` | `business_management, economics_finance` (soft) | 58 | 52 | `domestic` | 0.03 | — |
| `real_estate` / `real_estate` | `property_manager` | Property Manager | Управляющий недвижимостью | `core` | `middle` | 2 | `1.18` | — | `economics_finance, business_management, architecture_design, civil_mech_eng` (soft) | 35 | 40 | `onsite` | 0.03 | **IC:** `senior_valuation_specialist`<br>**Mgmt:** `real_estate_director` |
| `real_estate` / `real_estate` | `senior_valuation_specialist` | Principal Property Appraiser | Ведущий оценщик недвижимости | `ic` | `principal` | 3 | `1.75` | `bachelors` | `economics_finance, architecture_design, law_jurisprudence` (soft) | 54 | 44 | `domestic` | 0.02 | — |
| `real_estate` / `real_estate` | `real_estate_director` | Real Estate Director | Директор по недвижимости | `management` | `director` | 4 | `1.95` | `mba` | `economics_finance, business_management, architecture_design` (soft) | 56 | 48 | `domestic` | 0.03 | — |
| `defense` / `defense` | `defense_engineer` | Defense Systems Engineer | Инженер оборонных систем | `core` | `middle` | 3 | `1.70` | `bachelors` | `elec_energy_eng, cs_ict, civil_mech_eng, natural_sciences` (soft) | 58 | 50 | `domestic` | 0.02 | **IC:** `chief_defense_architect`<br>**Mgmt:** `defense_program_director` |
| `defense` / `defense` | `chief_defense_architect` | Chief Defense Architect | Главный конструктор обороны | `ic` | `principal` | 5 | `2.45` | `phd` *(or `masters`)* | `elec_energy_eng, cs_ict, natural_sciences` (soft) | 74 | 54 | `domestic` | 0.01 | — |
| `defense` / `defense` | `defense_program_director` | Defense Program Director | Директор оборонных программ | `management` | `director` | 5 | `2.40` | `mba` *(or `masters`)* | `elec_energy_eng, public_policy_diplomacy, business_management` (soft) | 70 | 56 | `domestic` | 0.01 | — |

*(The `v0.8.5` Faculties Expansion appends dedicated career sub-tracks for `education`, `aviation_maritime`, `architecture_design`, `pharmacy_nursing`, `psychology_social`, `agri_biotech_vet`, and `public_policy_diplomacy` directly via `careers.yaml` with zero engine code changes.)*

---

## 4. Event-Driven Active Job-Search Toggle, Interview Loop & Interactive Layoff Event

### 4.1 Complete State Machine

```mermaid
stateDiagram-v2
    [*] --> Idle: "Employed or Unemployed (JobSearchActive=false)"
    Idle --> Searching: "CmdToggleJobSearch(Active=true)"
    Searching --> Idle: "CmdToggleJobSearch(Active=false)"

    Searching --> Stage1_Screen: "Monthly P_invite roll succeeds -> PendingInterrupt"
    Stage1_Screen --> Searching: "decline_invite (2m cooldown)"
    Stage1_Screen --> Stage2_Panel: "prepare_thoroughly (+12% bonus, +6 stress) / wing_it (+2 stress) -> next tick"

    Stage2_Panel --> Searching: "Panel roll fails (+1 Edu, bottleneck feedback)"
    Stage2_Panel --> Stage3_Offer: "Panel roll succeeds (same tick boundary)"

    Stage3_Offer --> Employed: "accept_offer (hired 1.00x, JobSearchActive=false)"
    Stage3_Offer --> Employed: "negotiate_comp wins (hired 1.12x) or holds (1.00x)"
    Stage3_Offer --> Searching: "decline_offer (+1 Rep) or negotiate rescinded"

    Employed --> Layoff_Interrupt: "LayoffHazard roll or EventFirmBankrupt -> career_layoff_notice"
    Layoff_Interrupt --> Employed: "negotiate_transfer wins internal transfer (-10% pay)"
    Layoff_Interrupt --> GardenLeave_Searching: "accept_severance_hunt (Severance/Garden Leave + JobSearchActive=true)"
    Layoff_Interrupt --> Idle: "take_lump_sum (85% PV cash) or paid_recovery_break (FocusRecover)"
    GardenLeave_Searching --> Employed: "Hired via Interview Loop (ends Garden Leave)"
```

**Persistent State Fields (`internal/domain/modern/components.go`):**
- `PersonComponent` adds `JobSearchActive`, `JobSearchTargetTrack`, `JobSearchTargetBranch`, `JobSearchRemotePref`, `JobSearchMonthsActive`, `JobSearchCooldownTick`, `ActiveInterview *InterviewState`, `SeveranceMonthsLeft`, `SeveranceMonthlyAmt`, `SeveranceCurrency`, `SeverancePayerID`, and `PendingLayoff *LayoffContext`.

### 4.2 Active Job-Search Toggle (`CmdToggleJobSearch`) & Bandwidth Cost

- **Command:** `CmdToggleJobSearch = "toggle_job_search"` (bound to `[H]` on Career Tab). Age `18+`, not incarcerated, deterministic (`0` cash cost).
- **Bandwidth Cost (`household.System.computeBandwidth`):**
  - `JobSearchActive && Employed`: **`+12` Bandwidth** (stealth job search while working; `+1.5` ambient stress/mo).
  - `JobSearchActive && !Employed`: **`+8` Bandwidth** (full-time search while unemployed; `+0.8` ambient stress/mo).
- **Auto-Pilot Integration:** During `CadenceYearly` auto-pilot, any triggered interview invite pauses cleanly via blocking `PendingInterrupt`.

### 4.3 Monthly Interview Invite Probability Formula

Evaluated once per monthly tick in `career.System.Tick` when `pc.JobSearchActive && pc.ActiveInterview == nil && ws.Clock.Tick >= pc.JobSearchCooldownTick`:

$$P_{\text{invite}} = \text{clamp}\!\Big(P_{\text{base}} + \Delta_{\text{unemp}} + \Delta_{\text{edu}} + \Delta_{\text{major}} + \Delta_{\text{rep}} + \Delta_{\text{network}} + \Delta_{\text{remote}} + \Delta_{\text{burnout}} + \Delta_{\text{pity}} + \Delta_{\text{luck}},\ 0.08,\ 0.85\Big)$$

- $P_{\text{base}} = 0.28$ (`+0.07` if unemployed; `+0.10` if `FocusGrindCareer` or `FocusNetwork`).
- $\Delta_{\text{unemp}} = \text{clamp}(-(U_{\text{country}} - 0.05) \times 1.8,\ -0.18,\ +0.08)$.
- $\Delta_{\text{edu}} = \text{clamp}((\text{Edu} - \text{Candidate.MinEducation}) \times 0.008,\ -0.15,\ +0.16)$.
- $\Delta_{\text{major}}$: `+0.14` exact faculty + degree match (`+0.05` additional if exact sub-specialization matches); `+0.07` matching minor; `+0.04` degree match with unrelated soft faculty; `-0.12` missing soft faculty/degree. Hard-gated roles (`medicine`/`law`/licensed tracks) are excluded from the invite pool unless prerequisites are satisfied.
- $\Delta_{\text{rep}} = \text{clamp}(\text{Reputation} \times 0.0025,\ -0.10,\ +0.12)$; $\Delta_{\text{network}} = +0.06$ if `>= 1` Mentor/Friend/Peer in target city with `Trust >= 65`.
- $\Delta_{\text{remote}}$: `onsite: 0.00`, `domestic: -0.04`, `regional: -0.10`, `global: -0.16`.
- $\Delta_{\text{burnout}} = -0.12$ if `ChronicBurnout`; $\Delta_{\text{pity}} = \min(\text{JobSearchMonthsActive} \times 0.05,\ +0.25)$; $\Delta_{\text{luck}} = \text{LuckOddsBias} \times 0.50$.

### 4.4 Multi-Stage Interview Storylet Loop

Dispatched via `applyStoryletChoice` (`internal/sim/commands_modern.go`):
1. **Stage 1 — Recruiter Screen (`job_interview_screen`, Tick $T$):** Displays Role + Grade/Branch pill, Employer Firm, City, Remote Tier, Est. Salary Band.
   - `prepare_thoroughly`: Stress `+6`, advances to Tick $T+1$ with `PrepBonus = +0.12`.
   - `wing_it`: Stress `+2`, advances to Tick $T+1$ with `PrepBonus = 0.0`.
   - `decline_invite`: Stress `0`, clears interview, sets `2-month` cooldown.
2. **Stage 2 — Panel / Case Interview (`job_interview_panel`, Tick $T+1$):** `statsdb.ComputeOdds` (base `0.54` + `PrepBonus`, `Edu`, `MajorMatch`, `DegreeMatch`, `CredMatch`, `CharismaBias`, `LuckBias`, `OverCap`, `Burnout`).
   - `deep_dive_pitch` (`+5` Stress, `+8%` for IC/`INT >= 13`, `-4%` for Mgmt).
   - `leadership_pitch` (`+4` Stress, `+8%` for Mgmt/`CHA >= 13`, `-4%` for IC).
   - `steady_textbook` (`+2` Stress, `-3%` ceiling, low strain).
   - **Fail:** `+1 Edu`, bottleneck feedback in Chronicle, returns to `JobSearchActive = true`.
   - **Pass:** Immediately enqueues Stage 3 (`job_interview_offer`) on the same tick boundary (total cycle = **1–2 months**).
3. **Stage 3 — Formal Offer & Negotiation (`job_interview_offer`):**
   - `accept_offer`: Deterministic hire at `1.00x EstSalary`, sets `JobSearchActive = false`, zeroes Garden Leave.
   - `negotiate_comp`: 3-outcome roll (`P_win` up to `85%`, boosted `+15%` if currently employed): **Win** = hired at `1.12x` (`+2 Rep`); **Hold** = hired at `1.00x`; **Rescinded** (`3–25%`) = offer pulled (`+5 Stress`), resumes search.
   - `decline_offer`: `+1 Rep`, resumes search.

### 4.5 Interactive Layoff, Severance & Garden-Leave Event (`career_layoff_notice`)

Replaces silent layoffs in both `career.System.Tick` (restructuring) and `career.System.onFirmBankrupt` (bankruptcy) for `ws.ActiveActorID`.

| Country Protection Tier | Restructuring Garden Leave | Bankruptcy Fallback | Statutory Basis |
| :--- | :--- | :--- | :--- |
| **High (`DEU`, `JPN`, Bologna/EU)** | `clamp(2 + TenureMonths/18, 2, 6)` mo @ `100%` | `3m` unemployment benefit @ `60%` | German *KSchG* / *Freistellung*; Japanese notice norms |
| **Moderate (`RUS`, `TUR`, `SGP`, CIS)** | `clamp(2 + TenureMonths/24, 2, 4)` mo @ `100%` | `3m` unemployment benefit @ `45%` | Russian Labor Code Art. 178; Turkish *Kıdem Tazminatı* |
| **At-Will (`USA`, `NGA`, Global)** | `clamp(1 + TenureMonths/24, 1, 3)` mo @ `100%` | `3m` unemployment stipend @ `35%` | US WARN / corporate severance baseline |

**Blocking Interrupt `career_layoff_notice` Choices (all `CostUSD == 0`):**
1. `accept_severance_hunt` *(safe default)*: Ends job (`BW = 0`), starts monthly Garden Leave payouts, activates `JobSearchActive = true`, Stress `+8`.
2. `take_lump_sum` *(restructuring & `>= 2m` severance)*: Pays `85%` PV upfront as one atomic SFC transfer, activates `JobSearchActive = true`, Stress `+9`.
3. `negotiate_transfer` *(restructuring)*: Stochastic roll weighted by `Performance`, `Tenure`, `CHA`, `Reputation`, `-Distress` -> High win saves job via internal transfer (`-10%` pay, Stress `+6`); Moderate win adds `+2m` Garden Leave (`+2 Rep`); Fail yields standard severance (`+12 Stress`, `-2 Rep`).
4. `paid_recovery_break`: Starts Garden Leave, sets `Focus = FocusRecover`, `JobSearchActive = false`, Stress `+3`.

**SFC Conservation & Anti-Double-Dip:** Monthly payouts transfer `SeverancePayerID` (fallback Country `HouseholdPoolID`, `allowOD = true`) `-> ActorID` (`"career:severance"`), taxed normally; signing any new job offer zeroes `SeveranceMonthsLeft = 0`.

---

## 5. Verification Contracts & Pre-Mortem

- **Verification Gates:** `go test ./packs/...` (`packcheck` EN/RU parity + valid `faculties.yaml` / `careers.yaml` cross-refs), `go test ./internal/sim -run TestDeterminism -count=5`, `VerifyConservation()` 100-year soak across Tier-1 countries + promoted `RUS`, `go test ./internal/tui -run TestLayout` at `80×24` & `120×36` (zero `[L1..L5]` tokens, zero overflows), and `make balance` regeneration.
- **Pre-Mortem Mitigations:** (1) USA Med/Law cost soft-lock mitigated by Deferred Student Loan + scholarships + paid Resident/Nurse/Paralegal tiers; (2) Auto-pilot interrupt fatigue mitigated by single active interview cap + `2m` decline cooldown; (3) Cross-border degree recognition automated via ISCED 2011 with jurisdiction-scoped `35%` license recertification; (4) `80×24` truncation prevented via `<= 18`-cell `ShortKey` labels; (5) Garden Leave double-dipping blocked on new contract sign.

---

## 6. Approved Design Decisions (All Option A)

1. **Decision 1 (Option A):** Authentic country durations & tuition subsidies (`DEU` 36m BA / `0.12x`, `USA`/`RUS`/`JPN` 48m BA, direct-entry `Staatsexamen`/`Специалитет` 60–72m vs post-BA `USA` `MD`/`JD` + Deferred Student Loan).
2. **Decision 2 (Option A):** Hybrid major/license gating + 2 new sectors (`healthcare`, `legal`) in `sectors.yaml`.
3. **Decision 3 (Option A):** Interactive `career_promotion_fork` interrupt + lateral branch switch via Job Search target filter.
4. **Decision 4 (Option A):** Hybrid Job Search (`[H]` active toggle + `Enter` targeted application queues Stage 1 interview into unified 3-stage loop).
5. **Decision F1 (Option A):** Phased 8 Core Faculties + 24 Sub-Specializations in `v0.8.0` via data-driven `faculties.yaml` (expansion-ready for 18 faculties in `v0.8.5`/`v0.9.0`).
6. **Decision F2 (Option A):** Tiered safety-critical licensing exams (`ExamBaseOdds` + `3m` retake cooldown + `35%` recertification on emigration).
7. **Decision F3 (Option A):** Optional Minor (`+4 BW` / `+15%` tuition, half soft-match bonus) + fast-track `24m` Conversion Master's for adjacent non-medical fields.

---

## Sources
1. UNESCO Institute for Statistics (UIS), *International Standard Classification of Education (ISCED 2011 & ISCED-F 2013 Fields of Education and Training)*: [https://www.uis.unesco.org/en/methods-and-tools/isced](https://www.uis.unesco.org/en/methods-and-tools/isced)
2. U.S. National Center for Education Statistics (NCES), *ISCED 2011 Operational Mapping for the United States (IPEDS / First-Professional MD & JD -> ISCED 7)*: [https://nces.ed.gov/](https://nces.ed.gov/)
3. Deutscher Qualifikationsrahmen (DQR / EQF), *Alignment of Ausbildung (DQR 4), Meister/Techniker & Bachelor (DQR 6), Master/Diplom/Staatsexamen (DQR 7), Doktor (DQR 8)*: [https://www.dqr.de/](https://www.dqr.de/)
4. Standing Conference of the Ministers of Education and Cultural Affairs (KMK, Germany), *Bologna Process & Higher Education Qualifications*: [https://www.kmk.org/](https://www.kmk.org/)
5. National Information Center on Academic Recognition and Mobility (NIC, Russian Federation), *Higher Education Tiers under Federal Law No. 273-FZ (СПО/Колледж, Бакалавриат, Специалитет, Магистратура, Ординатура, Аспирантура)*: [https://nic.gov.ru/](https://nic.gov.ru/)
6. National Institution for Academic Degrees and Quality Enhancement of Higher Education (NIAD-QE, Japan), *Higher Education Qualification Framework (Senmonshi, Gakushi, Shūshi, Hakushi)*: [https://www.niad.ac.jp/english/](https://www.niad.ac.jp/english/)
7. Nuffic, *Country Education System Comparisons (Germany, Russia, Japan, Singapore, Turkey, Nigeria — ISCED 2011 equivalencies)*: [https://www.nuffic.nl/en/education-systems](https://www.nuffic.nl/en/education-systems)
