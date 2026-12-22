# Birthseed `v2.17.0` Specification: School Tracking, Lifelong Higher-Ed, National Exams, Commodity Careers & Military Academies

**Status:** Approved Roadmap Specification (`2026-12-21`; Wave H = `v2.17.0`)  
**Target Release:** `v2.17.0` (Wave H)  
**Predecessor:** [`V2150_ONOMASTICS_BIOLOGY_MULTIPLES_SPEC.md`](./V2150_ONOMASTICS_BIOLOGY_MULTIPLES_SPEC.md)  
**Architectural Constraints:** Strict acyclic package DAG (`golangci-lint` `depguard`), 128-bit SFC ledger conservation, two-phase `Plan == Execute` commands, `omitempty` backward snapshot compatibility with `v1.0.0`/`v2.0.0`, `ArchOptimizerBot` balance envelope compliance, and full TUI + WebUI/Electron parity.

---

## 1. Primary & Secondary School Tracking, Cutoffs & Entrance Exams (`G1`)

Closes verified gaps in `internal/domain/modern/education.go` and `internal/systems/household/system.go:2365-2535` while keeping childhood fast-paced and engaging:
- **Country Birth-Month School-Entry Cutoffs**:
  - Replace birthday-only school-entry transitions with country academic-calendar cutoffs (`Sep 1` US/EU/RU/CN, `Apr 1` JP, `Mar 1` KR, `Jan 1` Southern Hemisphere) + optional holdback (*redshirting*) / early-entry choice for border birth months affecting peer relative-age advantage.
- **Country-Authentic Secondary School Tracking**:
  - Map existing 5 generic tracks to country-authentic secondary pathways (`SecondaryTrackID`, `omitempty`):
    - **Germany / Austria / Switzerland**: *Gymnasium* (`Abitur` -> direct university) vs *Realschule* (*Mittlere Reife* -> dual apprenticeship / *Fachhochschule*) vs *Hauptschule* (vocational trades), with late-bridge *Abendgymnasium* / *Fachabitur*.
    - **UK**: State Comprehensive / Grammar School -> `GCSE` -> `A-Levels` vs `BTEC`/Apprenticeship.
    - **France**: *Lycée Général* (*Baccalauréat*) vs *Technologique* vs *Professionnel*.
    - **East Asia (`CHN`/`JPN`/`KOR`)**: Academic Prep High School vs Vocational High School (`CN Zhongkao` cutoff at age 15).
- **Selective Magnet / Specialized High Schools**:
  - Optional competitive entry at ages `12–15` into **Gifted/Science**, **Arts**, or **Sports** specialized high schools granting targeted aptitude/hobby XP velocity and university admissions weight.
- **High-Stakes National Entrance Exams & Retake Years**:
  - Named country exams (`CN Gaokao`, `KR Suneung`, `JP Kyōtsū`, `RUS ЕГЭ`, `FRA Bac`, `GBR A-Levels`, `USA SAT/ACT`) determining domestic university tier eligibility (`Tier 1–4`).
  - **Structured Cram-School Retake Year (`CmdEnterExamRetakeYear`)**: Authentic *rōnin* (JP) / *jaesu* & *bansu* (KR) / *fùdú* (CN) 12-month cram-school loop (`+16 BW`, stress vs score uplift) allowing a second shot at Tier 1/2 universities.
- **High-School Club Tournaments**:
  - Multi-stage seasonal club bracket arc (`JP Koshien / Inter-High`, regional Varsity Nationals, Academic Olympiad Finals) wired into existing `ChildhoodActivity` and `hobbies` tracks for scholarships & `MemoryAnchors`.
- **Homeschooling, School Refusal (*Futōkō*) & Student Bullying with Reporting Paths**:
  - Country-regulated **Homeschooling** option (legal in `USA`/`GBR`/`CAN`/`RUS`/`AUS`; strictly prohibited/restricted in `DEU`/`SWE`/`JPN` except medical exemption) managed via parenting/guardian choice.
  - Clinical **School Refusal (*futōkō*)** withdrawal arc distinct from behavioral truancy: triggered by severe teen stress/bullying/anxiety -> parental support, home-study/correspondence school, or therapy recovery path (with `classroom`-safe framing).
  - **Student-Perspective School & Cyberbullying Deck (Ages `6–17`)**: Adds protagonist-as-student bullying storylets (closing the gap where only parent-perspective `parent_bullying_counsel` existed) with explicit reporting paths (`report_teacher_principal`, `tell_parents`, `school_counselor`, `bystander_solidarity`, `request_school_transfer`) whose resolution odds scale by country institutional governance & school tier.
  - **Youth Life Milestones (`5–17`) & Personal Quirk Tags**: Add **Teen First Crush & Adolescent Dating (`13–17`)** (classroom-safe romantic-only arc feeding `MemoryAnchor` -> adult reunion), **Protagonist-as-Child Sibling Rivalry/Alliance (`5–17`)**, **Childhood Physical Rites** (learn to bike/swim, parent driving lessons `15–17`, glasses/braces, summer camp), and **Personal Taste & Quirk Tags** (`quirk:coffee`/`tea`/`night_owl`/`early_bird`/`bookworm`/`thrift_hunter`).

---

## 2. Lifelong Higher Education, Credit Carryover, Exchange & Named Research (`G2`)

*(Note: `commands_education.go:395` already has zero upper age cap, so ages `17..84+` can enroll today; this block deepens adult/lifelong learning and research.)*
- **Evening / Part-Time / Open University Mode**:
  - Add `StudyMode string` (`"full_time"` | `"part_time_evening"` | `"open_university"`, `omitempty`) across Bachelor's, Master's, and PhD enrollments:
    - Lower bandwidth (`8–12 BW` vs `14–22 BW`), `1.5x` duration, halved working-student dropout penalty (eliminating the full-time work+study trap), and optional `65+` senior-auditor tuition waiver where statutory.
- **Partial Credit Carryover Ledger**:
  - Add `CompletedCreditsByFaculty map[string]int` (`omitempty`) on `PersonComponent` so dropping out mid-degree or switching majors preserves up to `50%–75%` of completed months when re-enrolling in the same or adjacent faculty (eliminating total progress wipe on `clearEnrolledDegree`).
- **Structured Semester Exchange (`Erasmus` / Bilateral `6m`–`12m`), Player-Directed Gap Year (`CmdStartGapYear`) & Target-ISO3 Sabbaticals**:
  - Player-initiated `CmdApplySemesterExchange` for enrolled university students (`6m` or `12m` host term in EU/partner country, modest grant/stipend, host language + international networking boost, automatic return to home university with zero degree reset).
  - **Player-Directed Gap Year (`CmdStartGapYear`, ages `17–25`)**: Choose any destination from `QueryTravelCatalog` under `VisaWorkingHoliday` instead of a single seed-hashed storylet *(cross-ref [`V2230` §3](./V2230_REAL_SIM_INTEGRITY_AND_SOFT_CAPS_SPEC.md))*.
  - **Target-ISO3 Sabbaticals & Vacation-Home Synergy**: Add `TargetISO3` to `SabbaticalPayload` (updating `VisitedISO3s` + host language + `MemoryAnchor`), apply `VacationPayload.Companions` to real relation edges, and match `PropUseVacation` cost discounts strictly to owned properties in `TargetISO3` *(cross-ref [`V2230` §3](./V2230_REAL_SIM_INTEGRITY_AND_SOFT_CAPS_SPEC.md))*.
- **Named Research Fields, Thesis Topics, Papers & Citations**:
  - Wire currently unused `PublishPaperPayload.Topic` (`commands_research.go:123`) into `ResearchRecord` (`Title/Field`, `JournalTier` 1–3, `Citations`, `HIndex`) + Master's/PhD thesis topic selection & dissertation defense milestone influencing academic/R&D hiring and grant odds.

---

## 3. Missing Professions, National Exams, Commodity Wages & Foreign Relicensing (`G3`)

*(Audit verified `8/11` requested jobs — firefighter, pharmacist, dentist, vet, architect, pilot, seafarer, diplomat — plus `11` reciprocity blocs already exist in `careers.yaml` and `reciprocity_v192.go`.)*
- **Add Missing Careers (`packs/modern-2026/careers.yaml`)**:
  - `train_driver` (R2, rail/transit ladder bridging `rail_operations_dispatcher` -> `train_driver` -> `rail_operations_manager`).
  - `librarian` (R2–R3, `education`/civic humanities ladder: `library_assistant` -> `librarian` -> `chief_archivist`).
  - `bartender` (R1–R2, `hospitality` ladder: `bartender_mixologist` -> `head_sommelier_bar_mgr`, linking to `v2.12.0` `HospitalityOps`).
  - Dedicated **Mining Career Track** (`mining`: `mine_technician` R1 -> `mining_engineer` R2 -> `site_superintendent` R3 -> `mining_operations_director` R4).
- **Country-Named Competitive Professional & Civil-Service Exams**:
  - Localize existing license exams by jurisdiction (`USMLE`/`MCCQE`/`PLAB` medicine, `1./2. Staatsexamen`/`SQE`/`Shihō Shiken`/`UBE` law, national teacher certification tracks).
  - Add **Competitive National Civil-Service Exam (`CmdTakeCivilServiceExam`)** (`CN Guokao`, `IND UPSC`, `KR Grade 5/9`, `FRA INSP`, `USA FSO`, `JPN Kokka Kōmuin`) unlocking fast-track senior public-sector & diplomatic appointments alongside existing appointive paths.
- **Cash-Crop Farming & Commodity-Indexed Pay**:
  - Link `agritech`, `mining`, and `energy` career wages & `LandGradeCropland` farm revenues dynamically (`±15%–25%`) to live `AssetClassCommodity` / `ShockEnergy` market prices so resource booms and busts propagate authentically into household income.
- **Foreign Relicensing Adaptation & Host-Language Gate**:
  - Enhance cross-system (`AutomaticRecognition == false`) foreign medical/legal relicensing (`reciprocity_v192.go`) with a host-language fluency requirement (`>= B2`) and a `3–12m` supervised adaptation/bridging residency window before full foreign practice restoration.

---

## 4. Military Academies, Officer Promotion Boards, Aviator->Airline & Military Pensions (`G4`)

Builds cleanly on the existing 4-rung `military` career track (`careers.yaml:2999-3064`) and 186-country `conscription_v143.go`:
- **Military Academies (`CmdApplyMilitaryAcademy`)**:
  - Country-authentic service academies (`USA` USMA/USNA/USAFA, `KOR` KMA, `JPN` NDA, `CHN` NUDT, `RUS` military institutes, `GBR` Sandhurst, `FRA` Saint-Cyr, plus generic national academies for remaining countries).
  - Competitive age `17–22` admission (`INT`+`PHY`+clean record), `$0` tuition, monthly SFC cadet stipend, and mandatory `5–8` year active-duty officer service obligation (`commissioned_officer` R3 upon graduation; early buyout/penalty if broken).
- **Officer Promotion Boards & Up-or-Out Discharge**:
  - Replace generic layoff/promotion rolls for commissioned officers with periodic **Promotion Board Reviews** (`36–60m` windows): advancing through O-1..O-6+ grades or triggering mandatory honorable **Up-or-Out Separation** after 2 non-selections (with veteran severance & transition support).
- **Military Aviator -> Commercial Airline Transition**:
  - Add `military_aviator` specialization/role inside the `military` track; completing `>= 60m` active flight duty grants `ATPL` flight-hour credit (`-60%` licensing fee, `+30%` pass odds, direct eligibility for `commercial_first_officer` R3 / `airline_captain` R4 upon separation).
- **20-Year Defined-Benefit Military Pension, Veteran Benefits & Survivor Gratuity**:
  - Track `MilitaryServiceMonths` (`omitempty`) on `PersonComponent`: reaching `240` months (`20` years) vests an immediate defined-benefit **Military Retirement Pension** (`40%–50%` of final base pay, CPI-indexed, 100% SFC via `TreasuryID`) payable immediately upon military retirement regardless of civilian age!
  - Add **Veteran Education Stipend** (GI-Bill / national equivalent tuition & housing grant after `>= 36m` honorable service) and **Line-of-Duty Survivor Gratuity** (SFC lump-sum + surviving spouse/minor-child stipend on active-duty death).

---

## 5. Verification & Acceptance Gate (`v2.17.0`)
1. `make check`, `TestDeterminism -count=5`, `v1.0.0`/`v2.0.0` golden save compatibility, `packcheck` EN/RU parity (zero hardcoded Cyrillic Go literals).
2. `ArchOptimizerBot` strict Monte Carlo verification confirming zero infinite-money exploits across military pensions, commodity pay cycles, or civil-service fast-tracks, and `Ledger.VerifyConservation() == 0`.
3. Playwright Chromium E2E + `axe-core` + visual TUI/WebUI PNG inspection.
