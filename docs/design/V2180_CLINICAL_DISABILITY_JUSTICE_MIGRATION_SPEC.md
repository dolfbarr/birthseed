# Birthseed `v2.19.0` Specification: Clinical Medicine, Comprehensive Disability & Assistive Tech, Justice/Safety & Irregular Migration

**Status:** Approved Roadmap Specification (`2026-12-21`; Wave J = `v2.19.0`, consolidating all Neurodivergence, Disability, Para-Sports & Justice/Secrets Integrity)  
**Target Release:** `v2.19.0` (Wave J)  
**Predecessor:** [`V2170_FINANCE_INCLUSION_HOUSING_BENEFITS_SPEC.md`](./V2170_FINANCE_INCLUSION_HOUSING_BENEFITS_SPEC.md)  
**Architectural Constraints:** Strict acyclic package DAG (`golangci-lint` `depguard`), 128-bit SFC ledger conservation (`VerifyConservation`), two-phase `Plan == Execute` commands, `omitempty` backward snapshot compatibility with `v1.0.0`/`v2.0.0`, full `classroom` & `LeaveOutFrighteningScenes` safety parity, and full TUI + WebUI/Electron parity.

---

## 1. Deep Clinical Medicine & End-of-Life Care (`I1`)

Upgrades `internal/systems/health/` beyond the 4 silent-until-screened NCDs (`hypertension`, `cardiovascular`, `diabetes_t2`, `copd`) and generic `burnout_cardiac_flare`:
- **Symptom-First Diagnostic Triage**:
  - Replace strictly silent onset with progressive symptom cues (`fatigue`, `chest_tightness`, `pelvic_pain`, `visual_blur`, `unexplained_weight_loss`) triggering targeted clinical workup options (`visit_clinic_workup` vs `ignore_symptoms`) alongside annual `CmdPreventiveScreening`.
- **Heart Attack (MI) Survival, Emergency PCI Stent & Cardiac Rehab**:
  - Dedicated acute myocardial infarction survival curve scaled by country emergency-care tier (`healthcare_tier`) and time-to-care; emergency PCI/stent procedure, 6-month cardiac rehabilitation, and secondary-prevention medication adherence reducing recurrence.
- **Endometriosis, PCOS & Sickle Cell Disease**:
  - **Endometriosis** & **PCOS** (sex-stratified clinical prevalence on `BioSexFemale`): symptom-first diagnostic delay, pain/fatigue bandwidth friction, fertility/conception probability modifiers, and hormonal/surgical clinical management.
  - **Sickle Cell Disease** (ancestry/heritage-calibrated congenital trait/condition): intermittent vaso-occlusive pain crises, hydration/hydroxyurea management, and country care disparity.
- **Age-/Sex-Gated Cancer Screening & Oncology Survivorship**:
  - Add age-/sex-gated screening programs (mammography, cervical Pap, colorectal colonoscopy, PSA, LDCT for heavy smokers) detecting early-stage oncology tracks (`stage_1` -> `stage_4`), treatment modalities (surgery/chemo/radiation), remission/5-year survivorship, and relapse surveillance.
- **Organ Donation Registry & Transplants**:
  - Country opt-in vs opt-out donor registration (`CmdSetOrganDonorStatus`), end-stage organ failure / dialysis burden, transplant waitlist & living-kin donor match, and lifelong post-transplant immunosuppression upkeep.
- **Hospice, Palliative Care, Advance Directives & Everyday Routine Health (Dental, Vision, Sleep & Diet)**:
  - Terminal-prognosis state allowing explicit **Hospice / Palliative Care Election (`CmdElectPalliativeCare`)** vs aggressive life-prolonging intervention, advance directive / DNR preference, comfort/stress relief, and direct integration into Death-Screen `Farewells`.
  - Add **Routine Dental, Vision (Myopia/Presbyopia Glasses & LASIK), Sleep & Diet Habits** linking everyday preventive care and sleep/nutrition patterns to chronic NCD risks & surprise dental/optical expenses.

---

## 2. Comprehensive Disability, Neurodivergence, Assistive Gear & Adult *Hikikomori* (`I2`)

Expands existing binary mobility (`CongLame` / `AcquiredMobilityImpaired`) and consolidates all positive-capability neurodivergence, disability, and para-sports mechanics into a respectful, capability-aware system with zero stereotyping:
- **Sensory, Graded Mobility & Developmental Conditions (`omitempty` on `PersonComponent`/`HealthComponent`)**:
  - **Vision**: congenital or acquired low-vision / blindness.
  - **Hearing**: congenital or acquired hard-of-hearing / deaf.
  - **Graded Mobility & Cerebral Palsy (CP) Subtypes**: spastic / dyskinetic / ataxic GMFCS grades replacing binary mobility lock.
  - **Down Syndrome** (maternal-age-calibrated incidence + cardiac/thyroid clinical surveillance) & **Intellectual Disability (ID ~2%, 3 Support Tiers)**: independent-with-support / supported-employment / residential-guardianship tiers.
  - **Autism (~1/127), ADHD (~5%), Dyslexia (~7%) & Para-Sports (Consolidated)**: Positive-capability neurodivergence profiles (`omitempty`, balanced `+3..+4` aptitude ceilings, country-dependent diagnosis, adult late-diagnosis assessment, sensory/masking burnout, IEP/workplace accommodation `CmdRequestAccommodation`), **Para-Sports branch** in `internal/systems/hobbies/`, and progressive **Disability/Neurodivergence picker** inside Custom Birth Studio.
- **Assistive Gear & Regional Sign Languages (`packs/modern-2026/items.yaml`, `languages_v140.go`)**:
  - Add assistive devices offsetting bandwidth/career/mobility/accessibility friction: manual & power wheelchair, hearing aid, cochlear implant, screen reader & Braille display, AAC communicator (country health-system subsidy / insurance coverage).
  - Add regional sign languages (`ASL`, `BSL`, `RSL`, `DGS`, `JSL`, `KSL`, `LSF`, `ISL`) to `languages_v140.go` learnable by deaf/HoH characters and their families/interpreters.
- **Disabled Children Parenting & Special-Needs Caregiving (`internal/systems/household/parenting_elder_v130.go`)**:
  - Diagnosis/disclosure milestone, country-subsidized early intervention/therapy costs, IEP advocacy, respite care, and adult guardianship / special-needs trust planning.
- **Adult *Hikikomori* (`KR` *eundun-hyeong oetori* / `JP` *hikikomori* + global tail)**:
  - Prolonged homebound social withdrawal triggered by sustained severe isolation/burnout/rejection; aging-parent ("8050") household dependency dynamics and graded community-outreach / part-time re-entry recovery path.

---

## 3. Crime Realism, Wrongful Convictions, Criminal Deportation, Scams & Workplace Harassment (`I3`)

- **Everyday Minor Offenses, Upper-Wealth Guards & Income-Scaled Day-Fines**:
  - Add realistic minor infractions (DUI/reckless driving, transit fare evasion, noise/trespass, modest tax underreporting below `$100K` NW) and Nordic/German **income-indexed day-fines**.
  - Add upper-wealth realism guard preventing billionaires from casually executing T1 street robbery/petty theft (substituting white-collar/regulatory pathways instead).
  - Upgrade prison library & vocational trade certification from a one-off event into a standing custodial routine alongside GED/Workshop, and hydrate spawned prison contacts (`legal/system.go:519-559`) with real careers/balances rather than hollow stubs.
- **Organic Secrets, Real Syndicate Crew & Persistent Local Institutions *(cross-ref [`V2230` §2.8–2.10](./V2230_REAL_SIM_INTEGRITY_AND_SOFT_CAPS_SPEC.md))***: Sync real NPC affairs, distressed firm accounting fraud, and syndicate bribes into `SecretsStoreComponent`; upgrade `[]CrewMemberRecord` to real `KindPerson` graph entities; track lightweight named local universities, hospitals, and courts on `CityComponent`.
- **Wrongful Convictions & Exoneration**:
  - Low-probability false-arrest / wrongful criminal conviction hazard scaled by low `RuleOfLaw` / high corruption; innocence-project appeal path overturning conviction, expunging `CriminalRecord`, and paying statutory wrongful-imprisonment compensation via `TreasuryID`.
- **Non-Citizen Criminal Deportation**:
  - Wire felony / aggravated convictions inside `imposeCustodialSentence` (`commands_crime.go:1165`) and prison release (`systems/legal/system.go:167`) to revoke host visas/PR for non-citizens, triggering post-sentence immigration removal (`repatriatePerson`), jurisdiction-calibrated re-entry ban, and optional hardship appeal.
- **Scams, MLM Traps & Overseas Labor-Trafficking Traps**:
  - Add consumer/phishing/crypto/elder fraud scam storylets, MLM/pyramid-scheme recruitment traps (negative-EV inventory sunk costs + social strain), and fraudulent overseas job-offer / passport-seizure / recruitment-debt bondage traps with consular/NGO escape paths (suppressed in `classroom`).
- **Role-Tailored Workplace Harassment Card**:
  - Sector- and role-tailored workplace harassment interrupt (corporate, clinical/hospital, academic, hospitality, trades, military power-imbalance variants) with explicit HR, union, regulator, civil-lawsuit (`CivilKindWrongfulTerm`), or quiet-exit paths, retaliation risk, and classroom-safe non-graphic framing.

---

## 4. Deep Migration Edge Cases & Irregular Mobility (`I4`)

*(Verified origin-country dual-citizenship auto-loss bugfix at `commands_migration.go:1374` already promoted upfront to `v2.11.0` Foundation.)*
- **US Green-Card India / China EB-2 / EB-3 Per-Country Backlog**:
  - Replace flat `prYears: 5` in `mobility_top60_v240.go:18` for `USA` employment-based PR with birth-country priority-date backlog queues (`IND`/`CHN` multi-year wait vs ROW, bypassable via `EB-1` extraordinary ability / PhD+citations / MNC executive `L-1A` or spousal sponsorship).
- **Low-Skill / Seasonal Guest-Worker Visas & Irregular Entry / Regularization**:
  - Add sponsor-tied seasonal/construction/domestic guest-worker visas (GCC *kafala* / seasonal ag corridors) linking to recruitment-debt risk and sponsor-transfer reform.
  - Add **Undocumented Border Crossing** entry option alongside visa overstay, plus country-specific **Regularization / Amnesty** pathways (long-term residence, family ties, or statutory amnesty clearing `IrregularOverstayISO3`).
- **North Korea (`PRK`) Defection, Naturalization Oath & Everyday Civic Duties**:
  - Dedicated multi-stage `PRK` exit arc (`CmdAttemptDefection`): border crossing risk -> third-country transit & broker debt -> arrival in `KOR` granting automatic constitutional citizenship + Hanawon resettlement stipend/training and adaptation storylets (respecting `LeaveOutFrighteningScenes` & `classroom`).
  - Add a **Naturalization Oath Ceremony** milestone beat (`MemoryAnchor` + pride/belonging) and everyday civic duties (**Jury Duty**, **Blood Donation**).

---

## 5. First-Principles Physiology, SEIR Epidemics, Mincer Human Capital & Social/Secret Graph Dynamics (`I5`)

Replaces remaining flat probability cliffs & integer countdowns across `health`, `career`, `social`, `secrets`, and `events` (`~0.20 ms/tick` added):
- **Health, Aging & Epidemics**: **Vaupel (1979) Gamma Frailty** ($Z_i$) + **McEwen (1998) Allostatic Load** on Gompertz–Makeham mortality; **City-Level SEIR Epidemic Waves** (`SEIRState{S,E,I,R}`, 4 weekly RK2 substeps feeding morbidity, consumer demand & remote-work shocks); physiological illness/injury recovery hazard (replacing flat `MonthsLeft`); smooth Strehler–Mildvan HP/senescence curves (replacing Age-45/HP-50 cliffs); live actuarial Term-Life pricing integrating Birthseed's own `ComputeMonthlyMortalityHazard`; Weibull/logistic MH & smooth SART/ASRM fertility/IVF + **smooth delivery-complications age curve** (`reproduction_v132.go:75-165`); continuous Pareto disaster intensity coupled to `PropertyComponent.Condition`.
- **Human Capital & Learning**: **Mincer (1974) Concave Earnings + `TechWave` Skill Obsolescence**, smooth Compa-Ratio merit raises + **sigmoid promotion curves** (`education.go:478-503`, replacing promotion zero-cliffs) + Phillips-curve COLA (wiring `UnionActive`), bio-age/performance athlete & esports roster-cut hazard (replacing hard age `37`/`29` cliffs), and cognitive learning efficiency multiplier on study/hobby XP (closing the `95` stress / `140%` BW grind exploit).
- **Social Networks, Autonomy & Secret Diffusion**: **Jackson–Rogers (2007) Triadic Closure** (`45%` 2-hop spawns), **Granovetter (1973) Strength of Weak Ties** (`2.2x` cross-firm job referral lift vs strong-tie mutual aid), **Discrete-Time SIR Rumor/Secret Diffusion** over `WitnessIDs` & graph edges (replacing flat passive leak rolls), Dunbar silence-duration friendship decay + smooth infidelity log-odds, and **demographic NPC autonomy probability curves** (`npc_autonomy_v0212.go:205-577`, replacing flat `6%` marriage, `5.5%` birth, and `12%` promotion rolls with age/fertility/skill-derived hazards).

---

## 6. Verification & Acceptance Gate (`v2.19.0`)
1. `make check`, `TestDeterminism -count=5`, `v1.0.0`/`v2.0.0` golden compat, `packcheck` EN/RU parity (zero hardcoded Cyrillic Go literals).
2. Regression tests for US EB-2/EB-3 backlog, non-citizen criminal deportation, wrongful conviction exoneration, assistive-gear offsets, Vaupel/SEIR/Mincer/SIR/Granovetter/organic secrets, and `classroom` / `LeaveOutFrighteningScenes` suppression.
3. `tools/balance -mc -seeds 200 -strict` (`ArchOptimizerBot`) + Playwright Chromium E2E + `axe-core` + visual TUI/WebUI PNG inspection.
