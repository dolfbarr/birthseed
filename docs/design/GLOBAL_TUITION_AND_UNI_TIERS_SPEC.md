# Worldline Global Tuition Tiers, Free Higher Education & University Choice Specification

- **Target Document Path:** `docs/design/GLOBAL_TUITION_AND_UNI_TIERS_SPEC.md`
- **Audit Baseline:** `SimVersion = "0.9.0"` (`main`, `internal/domain/modern/education_v08.go`, `internal/sim/commands_education.go`, `internal/sim/queries_education.go`, `internal/tui/education_modal.go`, `internal/storage/fullearth.go`)
- **Target Releases:**
  - **`v0.10.2`:** Domestic tuition realism (`$0`/`€0` statutory free public regimes + separated nominal semester admin fees, `FamilyWealthClass` income-tested waivers, Merit Budget vs. Contract seats, monthly state stipends, and Domestic `InstitutionTier` choice in `[U]` Modal alongside `FAMILY_WEALTH_AND_SUPPORT_SPEC.md`)
  - **`v0.13.0`:** Professor & Alumni network prestige hooks scaled by `EarnedDegree.InstitutionTier`
  - **`v0.14.1`:** Study Abroad foreign university admissions in `[U]` Modal (`[W: Apply Abroad]`), Bloc vs. Non-Bloc tuition, Local-Language Free vs. English-Taught Paid tracks, SFC Blocked Account (*Sperrkonto*) escrow, international merit fellowships, service-bonded tuition grants, and `Tier 1 Global Elite` high-potential visa fast-track
  - **`v0.19.2`:** Full 186-country `CountryTuitionProfile` & `MaxUniTier` rollout, exact Income-Contingent Loan (`ICL`) payroll repayment, and `TestAll186CountriesTuitionAndQualityCoverage` zero-fallback CI gate
- **Reconciled Counterpart Specs:** [`GLOBAL_186_EDU_CONSCRIPTION_SPEC.md`](./GLOBAL_186_EDU_CONSCRIPTION_SPEC.md), [`GLOBAL_MOBILITY_NOMAD_SPEC.md`](./GLOBAL_MOBILITY_NOMAD_SPEC.md), [`FAMILY_WEALTH_AND_SUPPORT_SPEC.md`](./FAMILY_WEALTH_AND_SUPPORT_SPEC.md), [`BALANCE_METHODOLOGY_RESEARCH.md`](./BALANCE_METHODOLOGY_RESEARCH.md), [`V08_EDUCATION_CAREERS_SPEC.md`](./V08_EDUCATION_CAREERS_SPEC.md), [`ROADMAP.md`](../architecture/ROADMAP.md)
- **Hard Invariants:** 100% bit-exact determinism (`kernel.SplitRNG`, zero RNG in `Plan()` / `QueryEducationCatalog`), strict double-entry Stock-Flow Consistent accounting (`ws.Ledger.VerifyConservation()`), backward-compatible `omitempty` JSON schema, `80×24`..`120×36` TUI fit, bilingual `en`/`ru` `packcheck` parity, locked `BALANCE_METHODOLOGY_RESEARCH.md` KPI envelopes, and strictly trademark-safe generic institutional tier names.

---

## 1. Live Codebase & Roadmap Audit (`v0.9.0` Baseline)

### 1.1 Root-Cause Audit: Why Every Country Is Paid and Homogeneous in `v0.9.0`

Inspection of `internal/domain/modern/{education,education_v08,components}.go`, `internal/sim/{commands_education,queries_education}.go`, and `internal/tui/education_modal.go` isolates **seven structural defects** in the live higher-education economy:

| # | Defect | Exact Live Location (`v0.9.0`) | Runtime Consequence |
| ---: | :--- | :--- | :--- |
| 1 | **Strictly Positive Flat Country Multipliers (Zero `$0` Public Tuition)** | `internal/domain/modern/education_v08.go:77-122` (`CountryTuitionMultiplier`) | Every country returns a strictly positive scalar: `DEU = 0.12`, `TUR = 0.15`, `NGA = 0.20`, `RUS = 0.25`, `bologna_eu` (`ITA`, `NOR`, `SWE`, `FIN`, `DNK`, `AUT`, `CZE`, `POL`, `FRA`, `ESP`) = `0.22`, `cis = 0.28`, `global = 0.45`, `SGP = 0.50`, `JPN = 0.55`, `commonwealth = 0.65`, `north_america = 1.15`, `USA = 1.35`. No country exposes `$0`/`€0` statutory tuition or separates nominal semester admin contributions from tuition. |
| 2 | **USD-Anchored Tuition Overprices Developing Public Systems & Scales Free Degrees by Faculty** | `internal/domain/modern/education.go:83-157`; `internal/sim/commands_education.go:267-310` | `tuitionLocal = round(spec.TuitionUSD * facTuitionMult * countryTuitionMult * minorMult * fx * scale * (1 - discount))`. Because `spec.TuitionUSD` is fixed in 2026 USD (`$18,000` BA, `$36,000` Prof), a German medical *Staatsexamen* (`1.85x * 0.12x * $36,000`) charges `€7,352` instead of `€0` tuition + fixed semester admin fees; an Italian BA charges `€4,190` even for extreme-poverty students; an Indian, Brazilian, Argentine, or Egyptian BA falls into `EduRegionGlobal = 0.45` (`$9,315` for `cs_ict` — `>350%` of formal annual wages in `IND` and `EGY`, despite statutory free or ultra-low public tuition). |
| 3 | **Zero Household-Income / Need-Based Tuition Waivers** | `internal/domain/modern/education.go:256-265` (`ScholarshipDiscount`) | `ScholarshipDiscount` grants `50%` or `100%` strictly on congenital traits (`CongProdigy`, `CongQuick`, `CongSportsTalent`), `INT >= 14/16`, or excess `Edu`. Household socioeconomic standing (`FamilyWealthClass` in `v0.10.2`) has zero effect, omitting Italian ISEE *No-Tax Area* (`<= €22,000`), Chilean *Gratuidad* (bottom 60%), South African NSFAS (`<= R350,000`), US Pell Grants & elite need-based aid, French CROUS fee waivers, Indian central-institute `< ₹1 lakh` waivers, and German *BAföG*. |
| 4 | **Zero Merit Budget vs. Paid Contract Seat Architecture** | `internal/sim/commands_education.go:31-39, 325-360` | Systems built around competitive exam-allocated free state seats vs. accessible paid contract seats (`RUS`/CIS, `TUR`, `BRA`, `IND`, `IRN`, `EGY`, `HUN`) collapse into a single paid probability roll with no player choice between high-cutoff free seats and lower-cutoff contract seats, and zero state student stipends. |
| 5 | **Zero University Quality / Prestige Differentiation (`EarnedDegree` Is Institution-Blind)** | `internal/domain/modern/components.go:143-150`; `internal/sim/commands_research.go`; `internal/domain/modern/education_v08.go:405-491` | `EarnedDegree` stores only `Tier`, `MajorID`, `SpecializationID`, `MinorMajorID`, `CountryISO3`, and `GradTick`. A degree from an under-resourced institution in a fragile developing country yields identical `MonthlyEduGain`, `GradEduBonus`, career invite/promotion odds, research publication odds, and cross-border employer recognition as a degree from a global top-50 research institution. |
| 6 | **Single Domestic City Lock & No Institution Choice in `[U]` Modal** | `internal/sim/commands_education.go:420`; `internal/sim/queries_education.go:31-59`; `internal/tui/education_modal.go:19-48, 220-405` | Enrollment always binds to `pc.ResidenceCityID` and `cc.ISO3`. `[U]` Modal offers 3 steps (`Degree Tier -> Faculty -> Spec + Minor + Loan`) with no domestic university tier selector, no inter-city domestic move option, and no foreign Study Abroad flow. |
| 7 | **Single Fixed-Term 120-Month Loan Model** | `internal/sim/commands_education.go:311-320, 485-500`; `internal/systems/household/system.go:210-247` | Requires `CreditScore >= 620` and amortizes identically over 120 months at `NeutralRate + 0.02`, omitting Income-Contingent Loans (`AUS` HECS-HELP, `GBR` Plan 5, `NZL` StudyLink) and `0%` sovereign student schemes (`NGA` NELFUND, `DEU` BAföG loan half). |

### 1.2 Reconciliation with Existing Specs & Roadmap Phasing

This specification **upgrades and reconciles** three active specs without contradicting locked user decisions:

1. **Reconciliation with [`GLOBAL_186_EDU_CONSCRIPTION_SPEC.md`](./GLOBAL_186_EDU_CONSCRIPTION_SPEC.md):**
   - Preserves all **7 `EduFamily` classifications** (`40 + 3 + 54 + 10 + 16 + 21 + 42 = 186`), all **5 `LoanRegime` enums**, and the **11-tier licensing reciprocity matrix** unchanged.
   - Upgrades `CountryEduProfile.TuitionMult` from a single positive scalar (`0.08–1.35`) into a structured `CountryTuitionProfile` separating `DomesticPublicAnnualUSD` (true `$0` where statutory), `AdminFeeAnnualUSD`, `IncomeWaiverRule`, `BudgetSeatDelta`, `ContractAnnualUSD`, `ElitePrivateAnnualUSD`, `BlocForeignRule`, `NonBlocLocalLangUSD`, `NonBlocEnglishTrackUSD`, `BlockedAccountMonths`, and `MaxUniTier` (`UniQualityCeiling`).
   - Resolves Open Alignment Question #2 in `GLOBAL_186_EDU_CONSCRIPTION_SPEC.md` §5 by delivering Merit Budget vs. Contract seats and GCC/Nordic/CIS stipends cleanly inside balanced `v0.10.2` / `v0.19.2` envelopes.
2. **Correction & Upgrade to [`GLOBAL_MOBILITY_NOMAD_SPEC.md`](./GLOBAL_MOBILITY_NOMAD_SPEC.md) (`v0.14.1`):**
   - **Empirical Correction:** `GLOBAL_MOBILITY_NOMAD_SPEC.md:117, 205` currently lists Norway (`NOR`) alongside `DEU`/`AUT` as keeping `IntlTuitionMult = 1.0`. Starting Autumn 2023, Norway abolished tuition-free higher education for students outside the EU/EEA and Switzerland ([Study in Norway / HK-dir](https://www.studyinnorway.no/tuition-fees)); non-EU students now pay full cost-recovery tuition (`NOK 130,000–500,000+/yr`). Similarly, Swiss federal institutes of technology tripled foreign non-resident tuition from `CHF 730` to `CHF 2,190/sem` (`CHF 4,380/yr`) starting Autumn 2025, and Finland initiated full-cost-recovery reforms for non-EU English tracks (`€8,000–€20,000/yr`).
   - Replaces scalar `CountryComponent.IntlTuitionMult` with explicit **Bloc Foreign** vs. **Non-Bloc Local-Language** vs. **Non-Bloc English-Taught** fee schedules plus `BlockedAccountMonths` escrow and `MaxUniTier` international portability hooks.
3. **Integration with [`FAMILY_WEALTH_AND_SUPPORT_SPEC.md`](./FAMILY_WEALTH_AND_SUPPORT_SPEC.md) (`v0.10.2`):**
   - Consumes `PersonComponent.FamilyWealthClass` (`extreme_poverty`, `working_class`, `middle_class`, `affluent`, `ultra_wealthy`) directly in `EvaluateTuitionQuote` for income-tested tuition waivers (`ITA` ISEE, `USA` Pell/Tier-1 Aid, `CHL` *Gratuidad*, `ZAF` NSFAS, `FRA` CROUS, `IND` central tech waivers, `DEU` *BAföG*).
   - Preserves `FAMILY_WEALTH_AND_SUPPORT_SPEC.md` §4.1 `Pay via Parents` (`parents_full`, `parents_copay`) unchanged: parents finance whatever net domestic or contract/elite tuition remains after statutory waivers and scholarships, and may also fund Study Abroad Year-1 tuition + blocked account deposit in `v0.14.1`.
4. **Phased Roadmap Alignment ([`ROADMAP.md`](../architecture/ROADMAP.md)):**
   - **`v0.10.2`:** Core tuition quote engine (`$0` free public + admin fee split, `FamilyWealthClass` need waivers, Merit Budget vs. Contract seats, domestic stipends, 4-tier `InstitutionTier` choice capped by `MaxUniTier`, and `EarnedDegree` quality/career/research bonuses for Core 6 + flagship overrides + family fallbacks).
   - **`v0.13.0`:** `RelProfessor` prestige and Alumni warm-introduction scaling by `EarnedDegree.InstitutionTier`.
   - **`v0.14.1`:** `[U]` Modal `[W: Apply Abroad]` destination picker, domestic inter-city university move, Bloc vs. Non-Bloc + Local vs. English-track fees, SFC Blocked Account escrow, international fellowships, Singapore 3-year work bond, and `Tier 1 Global Elite` HPI-style skilled-visa fast-track.
   - **`v0.19.2`:** Explicit per-country `CountryTuitionProfile` & `MaxUniTier` entries across all **186** ISO3 codes, full `ICL` payroll-contingent loan amortization (`AUS`/`GBR`/`NZL`), and zero-fallback CI verification.

---

## 2. Real-World Domestic & International Tuition Matrix (2024–2026)

### 2.1 Empirical Methodology & Wage Normalization

Annual undergraduate tuition benchmarks are compiled from [OECD *Education at a Glance 2024*](https://doi.org/10.1787/c00cad36-en) (Indicator C5), [OECD *Education at a Glance 2025*](https://doi.org/10.1787/1c0d9c79-en), [European Commission / Eurydice *National Student Fee and Support Systems in European Higher Education*](https://eurydice.eacea.ec.europa.eu/data-and-visuals/national-student-fees), national ministries, and official statutory schedules for academic years 2024/2025 through 2026/2027.

Each annual fee is paired with its **normalized share of local annual gross median formal wage** (`% W`, benchmarked against live `12 * City.MedianFormalWage` in `packs/modern-2026/geography.yaml` and `internal/storage/fullearth.go` reconciled to OECD/ILO full-time median earnings):
- **`0%` (Free Statutory):** Tuition is legally zero; where a mandatory student-union, transit, or regional right-to-study fee applies, it is listed explicitly as `(+admin)` and never scaled by faculty multiplier.
- **Five Student Personas Evaluated per Country:**
  1. **P1 — Domestic Low-Income (`extreme_poverty` / `working_class`)**: Statutory tuition after income-tested waivers plus primary state grant/stipend.
  2. **P2 — Domestic General (`middle_class` / `affluent`)**: Standard public statutory tuition vs. domestic private/elite tuition.
  3. **P3 — Merit Budget vs. Contract Split**: How exam selectivity separates free/subsidized public seats from paid contract or private fallback seats.
  4. **P4 — Bloc / Reciprocal Foreign**: Citizens of mutual tuition-parity blocs (`BlocEU_EEA_CH`, `BlocEAEU`, `BlocTTMRA`, `BlocCTA`, `BlocSADC`, `BlocMercosur`, `BlocGCC`).
  5. **P5 — Non-Bloc International**: Third-country students, distinguishing local-language tracks from English-taught tracks and mandatory visa financial proof.

### 2.2 Flagship 35-Country Empirical Matrix

#### A. Continental Europe & Nordics (`bologna_ehea`)

| ISO3 (Ref Annual Wage) | P1: Domestic Low-Income (`extreme_poverty` / `working_class`) | P2: Domestic General (`middle_class` / `affluent`) | P3: Merit Budget vs. Contract Mechanism | P4: Bloc Foreign (`EU/EEA/CH`) | P5: Non-Bloc International (2024–2026 Rules) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`DEU`** (`€49,200`) | **€0** + ~€600/yr *Semesterbeitrag* (`1.2% W`); **BAföG** up to `€992/mo` (`50%` grant / `50%` 0%-loan capped €10,010) | Public **€0** + €300–€700/yr admin (`1.2% W`); Private `€6,000–€15,000/yr` (`12%–30% W`) | Open statutory access; *Numerus Clausus* GPA gate for Med/Law/Psych; no public paid-contract bypass | **€0** + €600/yr admin (`1.2% W`) | **€0** + €600/yr in 14 states (`1.2% W`); **€3,000/yr** Baden-Württemberg (`6.1% W`); **€4,000–€12,000/yr** select Bavarian technical unis (`8%–24% W`); **`€11,904/yr` *Sperrkonto*** proof |
| **`ITA`** (`€31,500`) | **€0** (*No-Tax Area*, Law 232/2016 & MUR DM 1014/2021, ISEE `<= €22k`) + `€156/yr` DSU tax & stamp (`0.5% W`); DSU stipend | Progressive ISEE `€22k–€30k` (`80%->10%` off); `>€30k` public **€1,500–€3,500/yr** (`5%–11% W`); Elite private `€12,000–€17,000/yr` (`38%–54% W`) | Open/exam public (*TOLC* / national Med test); progressive income-tested sliding scale | Domestic ISEE scale (**€0–€3,500/yr** + €156) | **ISEE Parificato** consular income assessment (**€156–€3,800/yr**, `0.5%–12% W`); flat max `€2,500–€4,000/yr` without ISEE; Private `€13k–€18k/yr` |
| **`FRA`** (`€38,000`) | **€0 tuition + €0 CVEC** for *CROUS boursiers* (`0% W`) + monthly social grant (`€145–€633/mo`) | Public statutory **€175–€178/yr** BA, **€250–€254/yr** MA, **€391–€397/yr** PhD + `€105` CVEC (`0.7%–1.3% W`); Private *Grandes Écoles* `€14,000–€24,000/yr` (`37%–63% W`) | Public open (*Parcoursup*); selective public *Grandes Écoles* via *Classes Préparatoires* (low statutory fee, steep selectivity) | Domestic statutory (`€280–€360/yr` incl. CVEC, `0.8% W`) | Differentiated (*Bienvenue en France*): **€2,850/yr** BA (`7.5% W`), **€3,879/yr** MA (`10.2% W`), **€391–€397/yr** PhD (`1.0% W`) + €105 CVEC (institutional partial waivers common) |
| **`ESP`** (`€28,500`) | **€0** via *Becas MEC* general scholarship (`0% W`) + `€1,700–€4,400/yr` income & residence grant | Public credit-based **€750–€2,000/yr** BA (`2.6%–7.0% W`), `€1,200–€3,000/yr` MA; Private `€8,000–€20,000/yr` (`28%–70% W`) | National *PAU/EvAU* cutoff; uniform regional public fee | Domestic public (**€750–€2,000/yr**) | Domestic rate in select regions; up to `1.5x–4x` (**€2,500–€6,800/yr**, `9%–24% W`) in high-demand regional public systems |
| **`NLD`** (`€46,500`) | Statutory **€2,601/yr** (2025/26; `€2,694` in 2026/27, `5.6% W`), offset by DUO *basisbeurs* + means-tested *aanvullende beurs* (up to `~€457/mo`, net `<0%`) | Statutory **€2,601–€2,694/yr** (`5.6%–5.8% W`) across all public research unis + DUO *basisbeurs* (`~€302/mo`) + low-interest DUO loan | Open statutory access (except *numerus fixus* Med/CS selection); uniform statutory fee | Statutory **€2,601–€2,694/yr** (`5.6%–5.8% W`; incl. Suriname) | Institutional fee (*instellingscollegegeld*): **€9,000–€22,000/yr** (`19%–47% W`; Med up to `€32,000/yr`) |
| **`SWE`** (`SEK 445,000`) | **SEK 0** (`0% W`) + universal **CSN** grant (`~SEK 4,000/mo`) & low-interest loan (`~SEK 9,400/mo`) | **SEK 0** (`0% W`) + CSN grant/loan | Centralized *Antagning* GPA/HP cutoff; 100% free public | **SEK 0** (`0% W`) | **SEK 85,000–190,000/yr** (`19%–43% W`; Med/Arch up to `SEK 290k/yr`); PhD salaried employee (**SEK 0**) |
| **`NOR`** (`NOK 620,000`) | **NOK 0** + `~NOK 1,400/yr` welfare fee (`0.2% W`) + **Lånekassen** loan (`~40%` converts to grant on pass) | **NOK 0** + `~NOK 1,400/yr` (`0.2% W`) | Centralized GPA points; 100% free domestic public | **NOK 0** + `~NOK 1,400/yr` (`0.2% W`) | **Post-2023 Reform:** Full cost-recovery **NOK 130,000–250,000/yr** (`21%–40% W`; clinical/arts up to `NOK 500k+/yr`); PhD salaried (**NOK 0**); `NOK 151,690/yr` subsistence proof |
| **`FIN`** (`€43,000`) | **€0** + `~€100/yr` union fee (`0.2% W`) + **Kela** study grant & housing supplement | **€0** + `~€100/yr` (`0.2% W`) | Selective entrance exam / matriculation; 100% free domestic public | **€0** + `~€100/yr` (`0.2% W`) | **€0** in Finnish/Swedish-taught programs & PhDs; **€8,000–€20,000/yr** (`19%–47% W`, full-cost-recovery reform 2024–2026) in English BA/MA |
| **`DNK`** (`DKK 480,000`) | **DKK 0** (`0% W`) + universal **SU** grant (`~DKK 7,426/mo` away from home, `~18.5% W`) | **DKK 0** (`0% W`) + SU grant | Quota 1 (GPA) / Quota 2; 100% free public | **DKK 0** (`0% W`; SU grant if working `10–12h/wk`) | **DKK 45,000–120,000/yr** (`€6,000–€16,000/yr`, `9%–25% W`); PhD salaried (**DKK 0**) |
| **`AUT`** (`€48,000`) | **€0** within standard duration `+2` sem + `€49.40/yr` ÖH fee (`0.1% W`) + means-tested *Studienbeihilfe* | **€0** + `€49.40/yr` (`0.1% W`); `€726.72/yr` only if exceeding tolerance semesters | Open statutory access (entrance exams in Med/CS/Psych) | **€0** + `€49.40/yr` (`0.1% W`) | **€1,453.44/yr** (`€726.72/sem` + ÖH fee, `3.0% W`; waived for least-developed countries per OeAD) |
| **`CZE`** (`CZK 520,000`) | **CZK 0** (`0% W`) in Czech-taught public + social stipend | **CZK 0** (`0% W`) public in Czech; Private `CZK 50,000–100,000/yr` (`10%–19% W`) | Faculty entrance exams; 100% free Czech-taught public | **CZK 0** in Czech (`0% W`); English `€3k–€20k/yr` | **CZK 0 in Czech-taught public programs (all nationalities!)**; **€3,000–€20,000/yr** (`14%–95% W`, Med highest) in English-taught tracks |
| **`POL`** (`PLN 92,000`) | **PLN 0** (`0% W`) full-time Polish public + *stypendium socjalne* | **PLN 0** (`0% W`) full-time daytime public; Extramural/Private `PLN 6,000–18,000/yr` (`7%–20% W`) | *Matura* cutoff separates free daytime public from paid part-time/private | **PLN 0** full-time Polish-taught (`0% W`, incl. *Karta Polaka*) | **€2,000–€6,000/yr** (`9%–28% W`; English Med `€12k–€16k/yr`); **PLN 0** with C1 Polish certificate or NAWA scholarship |
| **`CHE`** (`CHF 82,000`) | **CHF 1,000–1,600/yr** (`1.2%–2.0% W`) + cantonal *Stipendien* covering fees & living | Federal institutes **CHF 1,460/yr** (`1.8% W`); Cantonal public `CHF 1,000–2,000/yr`; Private business `CHF 25k–50k/yr` | Swiss *Matura* guarantees entry; rigorous Year-1 exam filtering | Domestic if Swiss-resident qualification; **Non-resident foreign tripled Fall 2025 at federal institutes to CHF 4,380/yr (`5.3% W`)** | **CHF 4,380/yr** at federal institutes (`5.3% W`); **CHF 1,600–8,000/yr** cantonal (`2%–10% W`); `~CHF 21,000/yr` living-cost proof |

#### B. Anglosphere & Oceania (`north_american` & `commonwealth_honours` ICL)

| ISO3 (Ref Annual Wage) | P1: Domestic Low-Income (`extreme_poverty` / `working_class`) | P2: Domestic General (`middle_class` / `affluent`) | P3: Merit Budget vs. Contract Mechanism | P4: Bloc Foreign | P5: Non-Bloc International (2024–2026 Rules) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`GBR`** (`£37,430`) | England **£9,535/yr** (2025/26 cap, `25.5% W`), **100% deferred via SLC Plan 5 ICL** (`9%` above `£25,000`, 40y write-off, RPI) + max maintenance loan; **Scotland (SAAS): £0** | England **£9,535/yr** (`25.5% W` via Plan 5 ICL) uniformly across Tier 1–3 public institutions; Scotland **£0** (Scottish-domiciled) | Selective UCAS/A-level admissions; uniform statutory fee cap across all domestic tiers (Tier 1 charges same £9,535 domestic cap!) | **`IRL` (CTA only):** Domestic **£9,535/yr** (`25.5% W`). *(Post-Brexit EU/EEA pay international rates)* | **£18,000–£38,000/yr** (`48%–102% W`); Tier 1 STEM & clinical Med **£38,000–£60,000/yr** (`102%–160% W`) |
| **`USA`** (`$62,000` nat. / `$81,600` NYC) | Public 2-yr **$0** net (Pell Grant max **`$7,395`** covers `$3,990`); Public 4-yr in-state net **$1,500–$3,500/yr** (`2%–5% W`); **Tier 1 Elite Private: $0–$3,000/yr** (100% need-based waiver for family income `<$100k–$200k`) | Public 4-yr in-state **`$11,260–$11,950/yr`** sticker (`14%–19% W`; `$6k–$9k` net); Out-of-state **`$29,150–$31,000/yr`**; Private nonprofit **`$41,540–$45,000/yr`** (`53%–72% W`); Tier 1 Private **`$62,000–$68,000/yr`** (`76%–110% W`) | Institutional price discrimination via need/merit aid rather than state budget quota | None (PRs/citizens pay domestic in-state) | Public intl **`$32,000–$50,000/yr`** (`40%–80% W`); Private/Tier 1 **`$55,000–$70,000/yr`** (`67%–113% W`; select need-blind Tier 1 aid for top global talent) |
| **`CAN`** (`C$62,000`) | **C$7,360/yr** avg (`11.9% W`, Quebec `~C$3,500`) minus Canada Student Grant (up to `C$4,200/yr`) + provincial aid -> net **C$1,500–C$3,500/yr** (`2.5%–5.6% W`) | **C$7,360/yr** undergrad (`11.9% W`), `C$7,800/yr` grad (StatCan 2024/25); CS/Eng/Law `C$10,000–$22,000/yr` | Selective GPA admission into predominantly public research universities | None (PRs pay domestic; FR/BE partial Quebec exemption) | **C$40,115/yr** undergrad avg (StatCan 2024/25, `64.7% W`; Tier 1 `C$45k–$65k/yr`) + **`C$20,635/yr`** GIC subsistence proof |
| **`AUS`** (`A$88,000`) | Commonwealth Supported Place (**CSP**) 2025 bands: Band 1 **A$4,627** (`5.3% W`), Band 2 **A$9,314** (`10.6% W`), Band 3 **A$13,241** (`15.0% W`), Band 4 **A$16,992** (`19.3% W`) — **100% deferred via HECS-HELP ICL** (marginal repayment above **`A$67,000`** in 2025/26) + Youth Allowance | Same CSP Band 1–4 (`A$4,627–A$16,992/yr`), **100% deferred via HECS-HELP ICL** | ATAR cutoff allocates CSP places; discipline-banded statutory contribution | **`NZL` (TTMRA SCV):** Domestic CSP rates (`A$4.6k–$17k/yr`) | **A$32,000–A$55,000/yr** (`36%–63% W`; Med/Vet `A$65k–$85k/yr`) + **`A$29,710/yr`** living proof |
| **`NZL`** (`NZ$72,000`) | **NZ$7,000–$10,000/yr** (`10%–14% W`; **Final-Year Fees Free up to NZ$12,000** from Jan 2025), **100% deferred via 0%-interest StudyLink ICL** + Student Allowance | Same **NZ$7,000–$10,000/yr** via 0%-interest domestic ICL + Final-Year Fees Free | Open NCEA entry for general degrees; selective Med/Law/Eng | **`AUS` (TTMRA):** Domestic **NZ$7,000–$10,000/yr** | **NZ$32,000–NZ$48,000/yr** (`44%–67% W`; Med up to `NZ$80k/yr`) |

#### C. Russia/CIS, Turkey & East/South/Southeast Asia (`cis_postsoviet`, `east_se_asia`, `commonwealth_honours`)

| ISO3 (Ref Annual Wage) | P1: Domestic Low-Income (`extreme_poverty` / `working_class`) | P2: Domestic General (`middle_class` / `affluent`) | P3: Merit Budget vs. Contract Mechanism | P4: Bloc Foreign | P5: Non-Bloc International (2024–2026 Rules) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`RUS` & CIS** (`₽1,050,000`) | **₽0** on Budget Seat + enhanced **social stipend** (`~₽3,100–₽10,000/mo`) + preferential admission quota | **₽0** on Budget Seat (`+₽2,000–₽5,000/mo` academic stipend); **Contract Seat** avg **₽200,000–₽320,000/yr** (`19%–30% W`), capital Tier 2 flagships **₽450,000–₽900,000/yr** (`43%–86% W`) | **Canonical `merit_budget_split`:** ~620,000 annual federal budget seats (Minobrnauki RF, `~55%` of HS grads) via *ЕГЭ*/*ЕНТ*/*НМТ* (`-0.12` selectivity) vs. paid Contract Seat (`+0.08` odds) | **`BlocEAEU` (`BLR`/`KAZ`/`KGZ`/`TJK`):** Equal competition for **₽0** Budget Seats + 30k/yr federal quota | Contract **₽220,000–₽650,000/yr** (`$2,400–$7,000/yr`, `21%–62% W`) OR **₽0** via federal foreign quota scholarship |
| **`TUR`** (`₺384,000`) | **₺0** (`0% W` — public daytime tuition abolished by YÖK/Cabinet decree in 2012) + KYK grant/loan | Public daytime **₺0** (`0% W`); Private foundation (*vakıf*) **₺250,000–₺950,000/yr** (`65%–247% W`, with `100%/50%/25%` YKS merit scholarships) | Centralized **YKS** exam places top scorers in **₺0 Public** or 100%-scholarship *vakıf* seats; lower scorers pay full *vakıf* contract fees | None | Public statutory foreign fee **`$400–$3,000/yr`** (`4%–28% W`; English Med/Eng `$5k–$12k/yr`); national full scholarship track |
| **`JPN`** (`¥4,560,000`) | **¥0** to `1/3` statutory fee via **JASSO** means-tested waiver + monthly grant (expanded 2024–2025 for low-income & 3+ child households) | National public **¥535,800/yr** (`11.8% W` + `¥282k` entry; top national flagship raised to `¥642,960/yr` in 2025); Private (~75% of seats) **¥950,000–¥1,450,000/yr** (`21%–32% W`) | *Kyotsu* + university exams gate lower-cost Tier 1–2 national universities vs. wider paid private sector | None | Same standard national rate (**¥535,800–¥642,960/yr**, `12%–14% W`) at most national unis; Private `¥1.0M–¥1.6M/yr`; **MEXT** full scholarship + stipend |
| **`KOR`** (`KRW 43,000,000`) | **KRW 0** (up to 100% coverage via **KOSAF National Scholarship**, deciles 1–8; expanded to decile 9 in 2025) | National public **KRW 4.2M–4.5M/yr** (`10% W`); Private (~80% of seats) **KRW 7.5M–9.0M/yr** (`17%–21% W`; Tier 1/Med `KRW 11M–13M`) | *CSAT (Suneung)* gates national & Tier 1 research institutions; KOSAF sliding scale | None | **KRW 4.5M–12.0M/yr** (`10%–28% W`), widespread `30%–100%` institutional TOPIK/GPA waivers + **GKS** full scholarship |
| **`CHN`** (`RMB 90,000`) | Regulated public **RMB 4,500–6,000/yr** (`5%–7% W`) offset to effective **RMB 0** via National Encouragement Grants & 0%-interest Green Channel loans | Public strictly MOE-capped at **RMB 4,500–6,500/yr** (`5%–7% W`; Med/Art `RMB 7k–10k`); Private / Sino-Foreign **RMB 18,000–80,000/yr** (`20%–89% W`) | *Gaokao* allocates top scorers to low-fee Tier 1–2 public universities (`~RMB 5.5k/yr`) vs. higher-fee private/joint colleges | `HKG`/`MAC`/`TWN` pay domestic public rates | **RMB 20,000–40,000/yr** Chinese-taught (`22%–44% W`), **RMB 25,000–60,000/yr** English/Tier 1 (`28%–67% W`); **CSC** full scholarship + housing + stipend |
| **`SGP`** (`S$74,400`) | Citizen MOE Tuition Grant (**S$8,250/yr**, `11.1% W`) + Higher Education Community Bursary (up to `S$6,200/yr`) + aid -> net **S$0–S$2,000/yr** (`0%–2.7% W`) | Citizens subsidized **S$8,250–S$12,750/yr** (`11%–17% W`, Med `~S$30k`, no non-med bond); PRs **~S$11,550/yr** (`15.5% W` + **3-year work bond**) | Selective A-level/Poly GPA gates Tier 1 Autonomous Universities vs. private external degrees | PR Tier B subsidized (`+3y` work bond) | **MOE Tuition Grant Track:** **~S$17,800/yr** (`24% W`) WITH mandatory **3-year Singapore work bond**; **Unsubsidized (No Bond):** **S$32,000–S$42,000/yr** (`43%–56% W`) |
| **`IND`** (`INR 260,000`) | Central public **INR 5,000–15,000/yr** (`2%–6% W`); National Tech Flagships **INR 0** (`100%` waiver for SC/ST/PwD & family income `< ₹1 lakh`; `2/3` waiver for `₹1–5 lakh`) | Central public **INR 10,000–30,000/yr** (`4%–12% W`); National Tech Flagships **INR 200,000–250,000/yr** (`77%–96% W`); Private **INR 250,000–1,500,000/yr** (`96%–577% W`) | Hyper-selective **JEE / NEET / CUET** separates subsidized public/central seats from high-fee private/management-quota seats (`5x–15x` cost) | SAARC `50%` discount / ICCR quotas | **`$3,500–$8,000/yr`** (`115%–260%` local wage) via Study in India / DASA tracks |

#### D. Latin America, Africa & MENA/GCC (`latin_american`, `commonwealth_honours`, `mena_francophone_lmd`)

| ISO3 (Ref Annual Wage) | P1: Domestic Low-Income (`extreme_poverty` / `working_class`) | P2: Domestic General (`middle_class` / `affluent`) | P3: Merit Budget vs. Contract Mechanism | P4: Bloc Foreign | P5: Non-Bloc International (2024–2026 Rules) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`BRA`** (`R$42,000`) | **R$0** constitutional free public (`50%` *Lei de Cotas* public-school/low-income reserve) OR **R$0** private via **ProUni** 100% grant | **R$0** at elite Federal/State Public Universities (Tier 2); Private (~78% of seats) **R$12,000–R$48,000/yr** (`29%–114% W`; Med `R$100k+`, FIES loans) | **Inverted Elite Public:** Highest-prestige domestic institutions are **R$0 Public** gated by hyper-competitive *ENEM/SISU* (`-0.16` selectivity) vs. paid open private | `BlocMercosur` / PEC-G eligible for **R$0** public seats | **R$0** at public unis if passing Portuguese exam; Private `R$15,000–R$55,000/yr` |
| **`ARG`** (`ARS 12,000,000`) | **ARS 0** (`0% W` — constitutionally free national public universities) + *Becas Progresar* stipend | Public **ARS 0** (`0% W`); Private `ARS 3M–10M/yr` (`25%–83% W`) | Open public access with Year-1 preparatory filtering | `BlocMercosur` & permanent residents: **ARS 0** | Historically ARS 0; **DNU 366/2025** authorizes optional non-resident foreign tuition (**`$1,500–$4,500/yr`**, `14%–42% W`) |
| **`MEX`** (`MXN 185,000`) | Autonomous public flagships **MXN 0–5,000/yr** (`0%–2.7% W`) + federal youth scholarships | Public **MXN 0–5,000/yr** (`<3% W`); Elite Private **MXN 240,000–350,000/yr** (`130%–189% W`) | Intense public flagship entrance exam (`<15%` acceptance) vs. open paid private | None | Public symbolic/modest **`$500–$2,500/yr`** (`5%–25% W`); Private `$13,000–$20,000/yr` |
| **`CHL`** (`CLP 11,500,000`) | **CLP 0 (`0% W`)** via **Gratuidad (Law 21,091)** for bottom **60% household income** at all accredited state & participating private unis | Upper 40% pay **CLP 3.8M–8.5M/yr** (`33%–74% W`, state-backed CAE/FES loans available) | Centralized *PAES* score + statutory income-decile *Gratuidad* cutoff | Permanent residents in bottom 60% qualify for *Gratuidad* | Full *arancel* **CLP 4.5M–9.5M/yr** (`$4,800–$10,000/yr`, `39%–83% W`) |
| **`NGA`** (`₦5,400,000`) | Federal public **₦0 statutory tuition** + `₦60k–₦180k/yr` mandatory sundry charges (`1.1%–3.3% W`), 100% covered via **NELFUND** (2024 0%-interest loan + `₦20k/mo` upkeep) | Federal sundry charges **₦80k–₦250k/yr** (`1.5%–4.6% W`); State `₦150k–₦450k/yr`; Private **₦800k–₦3.5M/yr** (`15%–65% W`) | JAMB UTME gates scarce federal public seats vs. paid private universities | `ECOWAS` modest reduced foreign rate | Public **`$1,000–$3,000/yr`** (`30%–88%` formal wage); Private `$1,500–$5,000/yr` |
| **`ZAF`** (`ZAR 240,000` formal) | **ZAR 0 (`0% W`)** via **NSFAS** full-cost bursary (tuition + accommodation + stipend for household income `<= ZAR 350,000/yr`) | Above `R350k`: Public **ZAR 45,000–85,000/yr** (`19%–35% W`; "missing middle" loan `R350k–R600k`); Private `ZAR 70k–130k/yr` | NSC Matric APS score; NSFAS means-tested full bursary | **`BlocSADC` (16 states):** Domestic fee (`ZAR 45k–85k/yr`, no NSFAS) | `1.5x–2.0x` domestic (**ZAR 80,000–170,000/yr**, `$4,400–$9,300/yr`) |
| **`EGY`** (`EGP 140,000`) | Public regular track **EGP 1,000–3,500/yr** (`0.7%–2.5% W`, constitutionally near-free) | Public regular **EGP 1k–3.5k/yr**; Paid Credit-Hour public **EGP 35k–100k/yr** (`25%–71% W`); Private/National (*Ahleya*) **EGP 70k–300k/yr** (`50%–214% W`) | *Thanaweya Amma / Tansiq* score allocates near-free public seats vs. paid credit-hour & private seats | Arab/African bilateral scholarships | Statutory Ministry USD schedule: **`$3,000–$5,250/yr`** general/eng, **`$6,750–$8,000/yr`** Med (`+ $1,500` 1st-yr reg) |
| **`ARE`** (`AED 180,000`) | Emirati citizens: **AED 0 (`0% W`)** at federal public unis + national excellence/need stipends (up to `AED 3,000+/mo`) | Citizens **AED 0** federal public; Private/branch campuses `AED 70k–130k/yr` | Citizen free federal entitlement vs. private/international branch campuses | `BlocGCC` preferential access / partial waivers | Non-citizens (incl. expat residents): **AED 40,000–95,000/yr** (`22%–53% W`); branch campuses `AED 80k–130k/yr` |
| **`SAU`** (`SAR 110,000`) | Saudi citizens: **SAR 0 (`0% W`)** at all public unis + statutory monthly stipend (**SAR 850/mo** humanities, **SAR 1,000/mo** STEM/med = `9%–11% W`) | Citizens **SAR 0** + monthly stipend; Private `SAR 40,000–90,000/yr` (`36%–82% W`) | *Qudurat/Tahsili* allocates citizen free public tracks vs. paid private | `BlocGCC` citizen-equivalent public access | External *Study in Saudi* full scholarships (**SAR 0** + stipend) OR paid **SAR 25,000–75,000/yr** (`23%–68% W`) |
| **`QAT`** (`QAR 210,000`) | Qatari citizens: **QAR 0 (`0% W`)** at national public uni + national stipends & overseas scholarships | Citizens **QAR 0** national public; branch campuses `QAR 160k–240k/yr` (foundation aid available) | Citizen free public entitlement vs. international branch campuses | `BlocGCC` regional access | Expat residents & internationals: national public **QAR 24,000–36,000/yr** (`11%–17% W`); branch campuses **QAR 160k–240k/yr** (`76%–114% W`) |

### 2.3 Deterministic 186-Country Tuition Derivation Rules (Zero `global` Fallback)

The 35 flagship nations above use curated empirical overrides. For the remaining **151** nations in `internal/storage/fullearth.go`, `CountryTuitionProfileFor(iso3)` derives realistic annual domestic & international tuition **anchored to local annual formal wage `W_ann = 12 * CapitalCity.MedianFormalWage` (not fixed USD!)** combined with `EduFamily` (`GLOBAL_186_EDU_CONSCRIPTION_SPEC.md` §2.1):

| `EduFamily` Sub-Group (151 Non-Flagship Nations) | Domestic Public (`% W_ann`) | Fixed Admin (`% W_ann`) | Low-Income Waiver | Budget vs. Contract | Bloc Foreign Rule | Non-Bloc Intl (`% W_ann`) |
| :--- | :---: | :---: | :--- | :--- | :--- | :---: |
| **`bologna_ehea` Free Core** (`EST`, `GRC`, `ISL`, `LUX`, `SVK`, `SVN`) | **`0%`** | `0.4%` | `100%` (free) | Statutory open / exam | `EU/EEA/CH = 0%` | `12%–25%` (English) / `0%–4%` (Local) |
| **`bologna_ehea` Low-Fee / Mixed** (`ALB`, `AND`, `BEL`, `BIH`, `BGR`, `GEO`, `HRV`, `HUN`, `IRL`, `ISR`, `LIE`, `LTU`, `LVA`, `MCO`, `MDA`, `MKD`, `MNE`, `PRT`, `ROU`, `SMR`, `SRB`) | `4%–10%` (`HUN`/`ROU`/`HRV` `0%` merit state seat) | `0.8%` | `80%–100%` (`extreme_poverty`/`working_class`) | `HUN`/`ROU`/`SRB`/`HRV` use `merit_budget_split` (`0%` vs `18% W`) | `EU/EEA/CH = domestic` | `20%–45%` |
| **`north_american` Territory** (`PRI`) | `10%` (public) / `42%` (private) | `1.0%` | `90%` (US Pell Grant) | Need-based aid | `USA = domestic` | `35%` |
| **`commonwealth_honours` Free / High-Subsidy** (`BRN`, `BTN`, `CYP`, `LKA`, `MDV`, `MLT`, `MUS`, `SYC`, `TTO`, `BHS`, `BRB`) | **`0%–3%`** | `0.8%` | `100%` | Selective public | `CYP`/`MLT` EU parity | `22%–40%` |
| **`commonwealth_honours` Developing** (`PAK`, `BGD`, `NPL`, `MYS`, `GHA`, `KEN`, `TZA`, `UGA`, `RWA`, `ZMB`, `ZWE`, `BWA`, `NAM`, `MWI`, `SLE`, `LBR`, `GMB`, `SSD`, `SWZ`, `LSO`, `JAM`, `BLZ`, `GUY`, `LCA`, `GRD`, `ATG`, `VCT`, `DMA`, `KNA`, `PNG`, `FJI`, `SLB`, `VUT`, `WSM`, `TON`) | `4%–12%` (public) / `35%–70%` (private) | `1.5%` | `50%–80%` (`extreme_poverty`) | Exam-gated low-fee public vs. paid private | `SADC`/`CARICOM` regional parity | `45%–90%` (local wage equiv.) |
| **`cis_postsoviet` Remaining** (`BLR`, `UKR`, `KAZ`, `UZB`, `KGZ`, `TJK`, `TKM`, `AZE`, `ARM`) | **`0%`** (Budget) / `18%–28%` (Contract) | `0.0%` | `100%` Budget + social stipend | `merit_budget_split` (`-0.12` vs `+0.08`) | `BlocEAEU` budget parity | `25%–50%` |
| **`east_se_asia` Remaining** (`TWN`, `HKG`, `MAC`, `PRK`, `MNG`, `IDN`, `VNM`, `THA`, `PHL`, `MMR`, `KHM`, `LAO`, `TLS`) | `0%` (`PHL` SUCs RA 10931 / `PRK`), `5%–14%` (`TWN`/`HKG`/`IDN` UKT income-tiered/`VNM`/`THA`) | `0.8%` | `75%–100%` (`IDN` UKT Tier 1 / `PHL` free) | Competitive public vs. paid private (`25%–55%`) | `HKG`/`MAC` PRC resident tier | `30%–65%` |
| **`latin_american` Remaining** (`URY`, `ECU`, `VEN`, `CUB`, `CRI`, `PAN`, `BOL`, `PRY`, `NIC`, `HND`, `GTM`, `SLV`, `DOM`, `HTI`, `SUR`, `COL`, `PER`) | **`0%–3%`** (free public flagships + `COL` *Matrícula Cero*) / `30%–75%` (private) | `0.5%` | `100%` public | Competitive free public vs. paid private | `BlocMercosur` resident parity | `15%–45%` |
| **`mena_francophone_lmd` Remaining** (`KWT`, `OMN`, `BHR` GCC; `MAR`, `DZA`, `TUN`, `MRT`, `CAMES` 15 states; `JOR`, `LBN`, `IRQ`, `IRN`, `LBY`, `SYR`, `YEM`, `SDN`, `PSE`, `AFG`; `AGO`, `MOZ`, `CPV`, `ETH`, `SOM`) | **`0%`** (GCC + stipend `12% W`; `IRN` *Konkur* state; `DZA`/`TUN`/`MAR`/`LBN` public); `2%–8%` (`CAMES`/`ETH` graduate-tax) | `0.8%` | `100%` (GCC / Maghreb / CAMES public) | `IRN` `merit_budget_split` (`0%` state vs. paid non-state); CAMES open public | `BlocGCC` / `BlocCAMES` domestic parity | `25%–65%` |

---

## 3. Global University Quality & Prestige Tiers + Multi-Tier Choice Architecture

### 3.1 Four Trademark-Safe Global University Quality & Prestige Tiers (`InstitutionTier`)

To model realistic cross-country and domestic higher-education quality dispersion without using any trademarked real-world university brand names, every enrolled and earned degree carries a canonical `InstitutionTier` (`1..4`) and an `InstitutionQuality` score (`0..100`).

| `InstitutionTier` ID | Display Name (EN / RU) | `InstitutionQuality` Band | Empirical Anchor | Domestic Selectivity Delta | `MinEdu` Delta | Tuition Multiplier (Private / Public-Elite) |
| :--- | :--- | :---: | :--- | :---: | :---: | :---: |
| **`tier_1_global_elite`** | **Tier 1: Global Top-50 Elite**<br>*Уровень 1: Мировая элита (Топ-50)* | **`92–100`** | Multi-ranking global Top-50 density (UK HPI criteria across QS/THE/ARWU) & World Bank GERD `>= 1.8%` GDP | **`-0.22`** *(public-elite `-0.26`)* | **`+10`** | Private-elite (`USA`/`JPN`/`KOR`): **`2.4x–3.2x`** *(0%–10% net for low-income via need-based aid)*<br>Public-elite (`DEU`/`CHE`/`FRA`/`SWE`/`DNK`/`NLD`/`CHN`/`SGP`/`GBR`): **`1.0x`** *(statutory cap or `€0`)* |
| **`tier_2_national_flagship`** | **Tier 2: National Flagship / Research**<br>*Уровень 2: Национальный флагман* | **`74–88`** | National research flagship / QS-THE Top-500 cohort; strong R&D labs & accredited doctoral schools | **`-0.10`** *(budget seat `-0.14`)* | **`+4`** | Public: **`1.0x`** (`0%` in free/budget regimes)<br>Contract / Private Flagship: **`1.6x–2.2x`** |
| **`tier_3_standard_regional`** | **Tier 3: Standard Public / Regional**<br>*Уровень 3: Региональный / Стандартный вуз* | **`52–68`** | Nationally accredited regional public or standard private university | **`0.00`** *(contract `+0.08`)* | **`0`** | Public: **`1.0x`** (`0%` in free regimes)<br>Standard Private / Contract: **`1.0x–1.35x`** |
| **`tier_4_open_underresourced`** | **Tier 4: Open-Access / Under-Resourced**<br>*Уровень 4: Базовый / Открытый вуз* | **`28–45`** | Under-resourced public/open-access colleges in low-GERD (`<0.3%`) or non-selective developing tertiary sectors | **`+0.14`** *(accessible)* | **`-6`** | Public / Open: **`0.65x`** (`0%` in free regimes) |

### 3.2 186-Country Higher-Ed Quality Ceiling (`MaxUniTier`) Partition

Not every country possesses `Tier 1 Global Elite` or `Tier 2 National Flagship` research institutions. Grounded in UK Home Office High Potential Individual (`HPI`) multi-ranking eligibility ([GOV.UK HPI](https://www.gov.uk/high-potential-individual-visa)), [World Bank R&D expenditure % GDP (`GB.XPD.RSDV.GD.ZS`)](https://data.worldbank.org/indicator/GB.XPD.RSDV.GD.ZS), and UNESCO tertiary indicators, all **186** ISO3 codes in `internal/storage/fullearth.go` partition exhaustively into four domestic quality ceilings (**Sum: `16 + 56 + 71 + 43 = 186`**):

1. **Ceiling `tier_1_global_elite` (`16` countries — Global Research Hubs):**
   - Domestic menu offers `Tier 1`, `Tier 2`, and `Tier 3` (no `Tier 4`).
   - Exact ISO3s (`16`): `AUS`, `BEL`, `CAN`, `CHE`, `CHN`, `DEU`, `DNK`, `FRA`, `GBR`, `HKG`, `JPN`, `KOR`, `NLD`, `SGP`, `SWE`, `USA`.
2. **Ceiling `tier_2_national_flagship` (`56` countries — Advanced OECD & Major Emerging Flagships):**
   - Domestic menu offers `Tier 2` and `Tier 3` (plus `Tier 4` open-access in large emerging dual-tier systems: `IND`, `BRA`, `MEX`, `IDN`, `PHL`, `PAK`, `EGY`, `ZAF`, `VNM`, `COL`, `PER`).
   - Exact ISO3s (`56`): `ARE`, `ARG`, `AUT`, `BGR`, `BLR`, `BRA`, `CHL`, `COL`, `CRI`, `CYP`, `CZE`, `EGY`, `ESP`, `EST`, `FIN`, `GRC`, `HRV`, `HUN`, `IDN`, `IND`, `IRL`, `IRN`, `ISL`, `ISR`, `ITA`, `JOR`, `KAZ`, `LBN`, `LTU`, `LUX`, `LVA`, `MAC`, `MEX`, `MYS`, `NOR`, `NZL`, `PAK`, `PER`, `PHL`, `POL`, `PRI`, `PRT`, `QAT`, `ROU`, `RUS`, `SAU`, `SRB`, `SVK`, `SVN`, `THA`, `TUR`, `TWN`, `UKR`, `URY`, `VNM`, `ZAF`.
3. **Ceiling `tier_3_standard_regional` (`71` countries — Middle-Income & Accredited Regional Systems):**
   - Domestic menu offers `Tier 3` (top domestic accredited public/private) and `Tier 4` (open-access fallback in lower-middle-income states). Residents of European microstates (`AND`, `LIE`, `MCO`, `SMR`) enjoy frictionless `BlocEU_EEA_CH` access to `Tier 1`/`Tier 2` universities in neighboring states.
   - Exact ISO3s (`71`): `ALB`, `AND`, `ARM`, `ATG`, `AZE`, `BGD`, `BHR`, `BHS`, `BIH`, `BLZ`, `BOL`, `BRB`, `BRN`, `BTN`, `BWA`, `CIV`, `CMR`, `CPV`, `CUB`, `DMA`, `DOM`, `DZA`, `ECU`, `FJI`, `GAB`, `GEO`, `GHA`, `GRD`, `GTM`, `GUY`, `HND`, `IRQ`, `JAM`, `KEN`, `KGZ`, `KHM`, `KNA`, `KWT`, `LCA`, `LIE`, `LKA`, `MAR`, `MCO`, `MDA`, `MDV`, `MKD`, `MLT`, `MNE`, `MNG`, `MUS`, `NAM`, `NGA`, `NIC`, `NPL`, `OMN`, `PAN`, `PRY`, `PSE`, `RWA`, `SEN`, `SLV`, `SMR`, `SUR`, `SWZ`, `SYC`, `TKM`, `TTO`, `TUN`, `UZB`, `VCT`, `VEN`.
4. **Ceiling `tier_4_open_underresourced` (`43` countries — Fragile / Under-Resourced Tertiary Systems):**
   - Domestic menu caps at `Tier 4` (low GERD `< 0.2%`, severe lab/faculty bottlenecks, weak international recognition), creating an authentic, powerful incentive for ambitious high-`INT` characters to earn scholarships and **Study Abroad** (`v0.14.1`) for a `Tier 1`, `Tier 2`, or `Tier 3` Bachelor's or Master's degree.
   - Exact ISO3s (`43`): `AFG`, `AGO`, `BDI`, `BEN`, `BFA`, `COD`, `COG`, `DJI`, `ETH`, `GIN`, `GMB`, `HTI`, `LAO`, `LBR`, `LBY`, `LSO`, `MDG`, `MLI`, `MMR`, `MOZ`, `MRT`, `MWI`, `NER`, `PNG`, `PRK`, `SDN`, `SLB`, `SLE`, `SOM`, `SSD`, `SYR`, `TCD`, `TGO`, `TJK`, `TLS`, `TON`, `TZA`, `UGA`, `VUT`, `WSM`, `YEM`, `ZMB`, `ZWE`.

### 3.3 Concrete Mechanical Differentiation Across `InstitutionTier`

Every effect reads deterministically from the highest-tier relevant `EarnedDegree` on `PersonComponent.EarnedDegrees` (preserving legacy saves via fallback `InstitutionTier = "tier_3_standard_regional"`, `InstitutionQuality = 60`):

| Simulation Dimension | `tier_4_open_underresourced` (`Q: 28–45`) | `tier_3_standard_regional` (`Q: 52–68`) | `tier_2_national_flagship` (`Q: 74–88`) | `tier_1_global_elite` (`Q: 92–100`) |
| :--- | :---: | :---: | :---: | :---: |
| **Monthly `Edu` Gain Mult** *(still gated by `ApplySoftCapGain`)* | **`0.75x`** | `1.00x` | **`1.12x`** | **`1.25x`** |
| **Graduation `Edu` / `Rep` Bonus** | `0.80x` Edu / `-2` Rep | `1.00x` Edu / `+0` Rep | `1.10x` Edu / `+3` Rep | `1.20x` Edu / `+6` Rep |
| **Domestic Hiring & Interview Invite Odds (`JobSearchInviteChance`)** | `-0.02` | `0.00` | **`+0.05`** | **`+0.10`** (`+0.12` at MNCs / Rung 2–3) |
| **Early-Career Starting Salary Mult (`Rung 1–3`, decays linearly to `1.00x` at `60m` `TrackMonths`)** | `0.94x` | `1.00x` | **`1.05x`** | **`1.12x`** |
| **Annual Promotion Odds (`PromotionChance`)** | `0.00` | `0.00` | **`+0.03`** | **`+0.06`** *(total still capped at `0.90`)* |
| **Academic Research & Innovation (`v0.9.0` `publish_paper`, `spinout_deep_tech`, PhD Admission)** | `-0.06` | `0.00` | **`+0.05`** | **`+0.10`** |
| **Social Capital Prestige (`v0.13.0` `RelProfessor` & Alumni Network)** | Regional (`PrestigeTier 1`), `0.75x` warm-intro weight | Standard (`PrestigeTier 2`), `1.00x` | Flagship (`PrestigeTier 2–3`), `1.25x` | Global Elite (`PrestigeTier 3`), **`1.50x`** MNC/VC/lab warm-intro weight |
| **Cross-Border Employer Signal (Applying in Foreign OECD / Tier 1–2 Hub)** | **`-0.10`** (`-0.06` regional; decays to `0` after `36m` verified work or `Tier 1–3` Master's) | **`-0.04`** outside mobility bloc *(clears after `24m` work or host Master's)* | **`0.00`** (`+0.02` regional; `-0.02` cross-family) | **`+0.10`** global recognition *(zero foreign-degree discount anywhere)* |
| **Licensing Reciprocity Interaction (`GLOBAL_186_EDU_CONSCRIPTION_SPEC.md` §2.3)** | Non-bloc cross-system exam penalty **`-0.05`** odds & `+10%` prep cost | Standard reciprocity table | Standard reciprocity table | Cross-system exam prep bonus **`+0.06`** odds *(automatic bloc rules unchanged)* |
| **High-Potential Global Visa Fast-Track (`v0.14.0`/`v0.14.1` Skilled Work / HPI)** | None | None | `+0.15` log-odds on `VisaSkilledWork` | **`+0.45` log-odds on `VisaSkilledWork`** + unlocks **24-month unsponsored High-Potential Job-Seeker Visa** in OECD hubs within 5 years of graduation (modeled on UK HPI / Dutch Orientation Year) |

> **Career-Decay Guardrail (`BALANCE_METHODOLOGY_RESEARCH.md` Compliance):** Institutional prestige strongly shapes early-career entry (`Rung 1–3`, Ages `21–32`), graduate admissions, research output, and global mobility, while decaying linearly to `0%` salary multiplier by `TrackMonths >= 60` (`5` years of real career performance). Mid- and late-career executives still earn promotions through `Performance`, `TrackMonths`, `Education`, and `v0.13.0` networks, preventing `Tier 1` graduates from breaching the locked `$1M–$4M` salaried net-worth ceiling.

### 3.4 Domestic Institution & Seat Track Options in `[U]` Modal

For each degree tier in the player's country, `BuildDomesticUniOptions(state, actor, cc, tier, majorID)` synthesizes **2 to 4 crisp, empirically authentic seat rows** (never cluttering `80×24` with redundant choices):

1. **`public_free` / `public_budget` (Free Statutory, Income-Waived, or Competitive Merit Budget Seat):**
   - Rendered as **`Tier 1/2/3 Public — Tuition Free`** (`DEU`, `NOR`, `SWE`, `FIN`, `DNK`, `AUT`, `CZE`, `POL`, `TUR`, `ARG`, `BRA`, `MEX`, `GCC`), **`Public — Income Waived (ISEE / Gratuidad / NSFAS / CROUS)`** (`ITA`, `CHL`, `ZAF`, `FRA`, `ESP`, `IND`, `KOR`, `JPN`), or **`Tier 2 Flagship — Merit Budget Seat (₽0 + Stipend)`** (`RUS`, CIS, `HUN`, `IRN`).
   - In `merit_budget_split` and inverted public-elite systems (`RUS`, CIS, `BRA`, `TUR`, `IND`, `IRN`, `MEX`), carries steeper academic selectivity (`-0.10` to `-0.16`) paired with `$0` tuition and monthly state stipend where statutory.
2. **`public_standard` / `contract` (Statutory Fee Public or Paid Contract Seat):**
   - Rendered as **`Tier 2/3 Public — Standard Fee`** (`USA` in-state, `CAN`, `GBR` Plan 5 ICL, `AUS` CSP HECS-HELP, `NZL` StudyLink, `NLD` statutory, `JPN` national, `SGP` citizen/PR grant) OR **`Tier 2/3 — Paid Contract Seat`** (`RUS`, CIS, `TUR` *vakıf*, `BRA` private, `EGY` credit-hour, `IND` private).
   - In `merit_budget_split` countries, Contract Seat grants **`+0.08` admission odds** (`+0.20` easier than Budget Seat), giving players who fall short of the budget cutoff an immediate, realistic paid pathway without getting locked out of university.
3. **`elite_private` / `flagship_research` (Selective Top Domestic Tier):**
   - Present whenever `CountryMaxTier <= Tier 2` (`tier_1_global_elite` in `16` global hubs; `tier_2_national_flagship` in `56` flagship countries).
   - **High-Fee Need-Aid Variant (`USA`, `KOR`, `JPN` private, `ITA`/`FRA`/`ESP`/`MEX`/`TUR` elite private):** Sticker tuition `1.8x–3.2x`, **automatically discounted `85%–100%` for `extreme_poverty` and `65%–90%` for `working_class`** in US/top need-blind institutions when `INT >= 13 && Edu >= MinEdu + 8`, letting gifted low-income students attend `Tier 1` debt-free while `affluent`/`ultra_wealthy` families pay full sticker price or use `Pay via Parents`.
   - **Public-Elite Variant (`DEU`, `CHE`, `FRA` public *Grandes Écoles*, `SWE`, `DNK`, `NLD`, `CHN`, `SGP`, `GBR`):** Charges domestic statutory/free fee (`€0`–`£9,535/yr`), gated strictly by steep academic selectivity (`-0.22` to `-0.26`, `MinEdu +10`, plus `v0.13.0` teacher recommendation letters).
4. **Domestic Inter-City Study Option (`[C: City]` in `[U]` Modal, `v0.14.1`):**
   - If the actor lives in a secondary domestic city (e.g., Austin, Frankfurt, Osaka, Novosibirsk, Izmir, Ibadan) and selects a `Tier 1` or `Tier 2` flagship concentrated in another domestic metro (e.g., New York, Berlin, Tokyo, Moscow, Istanbul, Lagos), `[U]` displays an optional `[C: Campus City]` toggle charging standard domestic relocation cost (`0.25x` target median wage, zero visa required) and updating `pc.ResidenceCityID` cleanly upon admission.

### 3.5 Applying to a Foreign University (`v0.14.1` Study Abroad Bridge)

Extends `GLOBAL_MOBILITY_NOMAD_SPEC.md` §2.3 cleanly so players can browse and apply to foreign universities directly from `[U]` Modal (`[W: Domestic / Apply Abroad]`) — supporting Bachelor's, **Master's / Conversion Master's, MBA, Professional, and PhD upgrades** at stronger foreign institutions:

1. **Destination Selection & SimLOD Promotion:**
   - Displays a curated fast-pick list of major global study hubs (`DEU`, `USA`, `GBR`, `CAN`, `AUS`, `CHE`, `FRA`, `ITA`, `NLD`, `SWE`, `NOR`, `FIN`, `CZE`, `AUT`, `SGP`, `JPN`, `KOR`, `CHN`, `RUS`, `ESP`, `POL`, `TUR`, `ARG`, `BRA`) PLUS full 186-country search (`[G]` filter). Selecting an unpromoted SimLOD country previews deterministically from `SimLODCountry` + `CountryTuitionProfileFor(iso3)` and calls `PromoteCountryToActive` inside `Execute()` only upon admission & visa approval.
2. **Exact Upfront Cost Breakdown (Shown Before Applying):**
   - **Year-1 Tuition** computed strictly by persona:
     - *Bloc/Reciprocal Citizen (`BlocEU_EEA_CH`, `BlocTTMRA`, `BlocCTA`, `BlocEAEU`, `BlocSADC`, `BlocGCC`, `BlocMercosur`):* Pays domestic statutory/free fee!
     - *Non-Bloc Local-Language Track:* Available iff `pc.LanguageFluencies[hostLang] >= 60.0 (B2)`. Unlocks `€0` public tuition in `DEU` (14 states), `CZE` (Czech), `FIN` (Finnish/Swedish), `BRA` (Portuguese), `€1,453/yr` in `AUT`, `€2,850`/`€3,879` in `FRA`, and `ISEE Parificato` in `ITA`.
     - *Non-Bloc English-Taught Track:* Available iff `pc.LanguageFluencies["english"] >= 70.0 (B2+)` and destination `EnglishProficiencyTier != "low"` (or `Tier 1–2` international English catalog). Charges `NonBlocEnglishTrackUSD` (e.g., `NOR` `NOK 130k–250k`, `FIN` `€8k–€20k`, `SWE` `SEK 85k–190k`, `NLD` `€9k–€22k`, `CZE` `€3k–€20k`, `USA`/`GBR`/`CAN`/`AUS` full international rates; in `DEU` `€0` English programs exist but carry **`-0.14` extra admission selectivity** due to global applicant volume, while Baden-Württemberg `€3,000/yr` and Bavarian technical tracks charge tuition).
   - **Mandatory Blocked Account / Subsistence Proof (`BlockedAccountMonths`):**
     - Non-bloc student visas require `12` months of frugal host living cost (calibrated to real consular floors: `DEU €11,904`, `NOR NOK 151,690`, `CAN C$20,635`, `AUS A$29,710`, `GBR £11,360–£13,347`, `CHE CHF 21,000`, `USA` 12m frugal I-20 living cost; `0m` for `BlocEU_EEA_CH`/`BlocTTMRA` free-movement citizens).
     - **SFC Blocked Escrow (`KindPool`):** On visa approval, funds transfer `ActorID -> BlockedEscrowID` (`"edu:blocked_deposit"`, **never burned**!) and release `1/12` per month back to `ActorID` (`"edu:blocked_release"`) to pay host `EstimateMonthlyLivingCost`. Waived completely if student wins a `100%` International Fellowship or PhD research stipend.
   - **Visa Fee + International Travel Relocation Cost:** Non-refundable consular fee (`$50–$550` by destination, `ActorID -> DestTreasuryID`) + flight/relocation cost (`0.30x` origin/dest blended wage, `ActorID -> DestHHPoolID`, paid only upon admission + visa grant).
   - **Accompanying Family (`G3` Integration):** If actor has `RelSpouse` or minor `RelChild`, Action Preview exposes `[F: Family: Move Together (+35% Blocked Account) / Leave Home (LDR)]` identically to `GLOBAL_MOBILITY_NOMAD_SPEC.md` §2.4.
3. **Competitive International Scholarships & Service-Bonded Grants (Trademark-Safe Generic Equivalents):**

| Fellowship / Grant ID | Empirical Model | Eligible Scope | Admission / Award Gate | Coverage & Mechanical Terms |
| :--- | :--- | :--- | :--- | :--- |
| **`nat_academic_exchange`** (*National Academic Exchange Fellowship*) | DAAD / MEXT / CSC / GKS / NAWA / Türkiye Bursları | Foreign BA / MA / PhD (`DEU`, `JPN`, `CHN`, `KOR`, `POL`, `TUR`, `RUS` quota) | `Edu >= MinEdu+10`, `INT >= 13`, competitive roll (`12%–32%` scaled by `Edu`, `INT`, `PublicationsCount`, `v0.13.0` teacher/prof rec) | **100% Tuition Waiver** + monthly living stipend (`0.40x` host median wage, `DestTreasury -> Actor`) + **waives Blocked Account** |
| **`regional_mobility_grant`** (*Regional Exchange Stipend*) | Erasmus+ / Nordplus | `BlocEU_EEA_CH` citizens studying in another bloc state | Automatic on admission (`Age <= 30`, first cycle per ISCED) | Tuition already domestic/free + monthly mobility stipend (`~€520/mo`, `DestTreasury -> Actor`) for up to `24m` |
| **`global_excellence_fellowship`** (*Global Excellence Fellowship*) | Fulbright / Chevening / Eiffel / Swiss Excellence | Foreign **Master's / PhD** at `Tier 1–2` hubs (`USA`, `GBR`, `FRA`, `CHE`, `NLD`, `SWE`, `CAN`, `AUS`) | `DegreeBachelors` earned, `Edu >= 66`, `INT >= 14`, competitive roll (`8%–22%`; `+8%` if `PublicationsCount >= 1`) | **100% Tuition Waiver** + full living stipend (`0.55x` host median wage) + **waives Blocked Account** + `+4 Rep` |
| **`sgp_service_bond_grant`** (*National Tuition Grant — 3y Bond*) | Singapore MOE Tuition Grant Scheme | Non-citizen BA / Poly admitted to `SGP` `Tier 1` | Merit admission (`Edu >= MinEdu+6`) | Cuts international tuition by **`~50%`** (`~S$17,800/yr` vs `S$35,000/yr`), attaches **`ServiceBondMonths = 36`** in `SGP`. Leaving `SGP` before `36m` post-grad employment triggers liquidated-damages clawback (`RemainingBondFrac * GrantSubsidy`, `Actor -> SGP TreasuryID`) or permanent `SGP` visa ban. |
| **`phd_doctoral_contract`** (*Salaried Doctoral Contract*) | Nordic/DACH/US/UK funded PhD | `DegreePhD` at `Tier 1–2` (`DEU`, `CHE`, `NOR`, `SWE`, `DNK`, `FIN`, `NLD`, `USA`, `CAN`, `SGP`) | Admitted to `DegreePhD` at `Tier 1–2` | **$0 tuition** + monthly doctoral research salary (`0.48x–0.65x` host median wage, `DestTreasury/HHPool -> Actor`), **waives Blocked Account** |

---

## 4. Go Data Model (`omitempty`), UI Spec, Anti-Exploit Controls & Verification Contract

### 4.1 Backward-Compatible Go Data Model (`internal/domain/modern/`)

All additions carry `omitempty` tags so existing `v0.9.0` snapshots deserialize cleanly with zero migration failures.

```go
// internal/domain/modern/tuition_tiers.go
package modern

import "worldline/internal/kernel"

// InstitutionTier classifies global university quality & prestige (strictly trademark-safe).
type InstitutionTier string

const (
	UniTier1GlobalElite       InstitutionTier = "tier_1_global_elite"       // Quality 92..100 (16 global hubs)
	UniTier2NationalFlagship  InstitutionTier = "tier_2_national_flagship"  // Quality 74..88  (56 flagship nations)
	UniTier3StandardRegional  InstitutionTier = "tier_3_standard_regional"  // Quality 52..68  (71 regional nations)
	UniTier4OpenUnderresourced InstitutionTier = "tier_4_open_underresourced" // Quality 28..45 (43 fragile/low-GERD nations)
)

// SeatTrack distinguishes statutory free, merit-budget, contract, and private institutional seats.
type SeatTrack string

const (
	SeatPublicFree      SeatTrack = "public_free"      // Statutory €0/$0 or income-waived public
	SeatPublicBudget    SeatTrack = "public_budget"    // Competitive exam-gated $0 seat + stipend (RUS/CIS/HUN/IRN)
	SeatPublicStandard  SeatTrack = "public_standard"  // Statutory fee-bearing public (USA in-state, GBR, AUS, NLD, CAN)
	SeatContract        SeatTrack = "contract"         // Paid contract seat (RUS/CIS/EGY)
	SeatPrivateStandard SeatTrack = "private_standard" // Domestic private college
	SeatElitePrivate    SeatTrack = "elite_private"    // Selective private elite (with need-based aid where applicable)
)

// TuitionRegime summarizes the primary domestic public higher-education funding model.
type TuitionRegime string

const (
	TuitionStatutoryFree     TuitionRegime = "statutory_free"      // DEU, NOR, SWE, FIN, DNK, AUT, CZE, POL, TUR, ARG, BRA, MEX
	TuitionIncomeWaiverTier  TuitionRegime = "income_waiver_tier"  // ITA ISEE, CHL Gratuidad, ZAF NSFAS, FRA CROUS, ESP MEC, IND, KOR, JPN
	TuitionMeritBudgetSplit  TuitionRegime = "merit_budget_split"  // RUS, CIS, HUN, IRN
	TuitionSubsidizedFee     TuitionRegime = "subsidized_fee"      // NLD, CHE, CAN, CHN, SGP
	TuitionICLDeferred       TuitionRegime = "icl_deferred"        // GBR Plan 5, AUS HECS-HELP, NZL StudyLink
	TuitionHighFeeNeedAid    TuitionRegime = "high_fee_need_aid"   // USA
	TuitionCitizenStipend    TuitionRegime = "citizen_stipend"     // GCC (ARE, SAU, QAT, KWT, OMN, BHR)
)

// CountryTuitionProfile extends CountryEduProfile for all 186 countries (O(1) deterministic lookup).
type CountryTuitionProfile struct {
	ISO3                     string          `json:"iso3"`
	Regime                   TuitionRegime   `json:"regime"`
	MaxUniTier               InstitutionTier `json:"max_uni_tier"`               // domestic ceiling (16/56/71/43 = 186)
	UniQualityCeiling        int             `json:"uni_quality_ceiling"`        // 42..100
	HasTier4Fallback         bool            `json:"has_tier4_fallback,omitempty"`
	TopTierIsPublic          bool            `json:"top_tier_is_public"`         // true in DEU/CHE/FRA/GBR/CHN/BRA/RUS; false in USA/KOR/MEX
	FacultyDiffAppliesPublic bool            `json:"faculty_diff_public"`        // false on flat/free public (DEU/GBR/NLD/FRA/CHN)

	// Domestic annual base rates (real 2026 USD; 0.0 => wage-derived fallback for non-flagship cohort)
	DomesticPublicAnnualUSD  float64 `json:"dom_public_annual_usd"`
	DomesticPublicWageFrac   float64 `json:"dom_public_wage_frac,omitempty"`     // used when AnnualUSD == 0 and non-free
	AdminFeeAnnualUSD        float64 `json:"admin_fee_annual_usd"`               // Semesterbeitrag / DSU / CVEC / ÖH (never scaled by faculty)
	ContractAnnualUSD        float64 `json:"contract_annual_usd,omitempty"`      // RUS/CIS/EGY/TUR contract or private fallback
	ElitePrivateAnnualUSD    float64 `json:"elite_private_annual_usd,omitempty"` // USA/ITA/FRA/JPN/KOR/MEX elite private sticker

	// Income-tested waiver & need-based aid rules (keyed to FamilyWealthClass)
	FreeWaiverMaxClass       string  `json:"free_waiver_max_class,omitempty"`    // e.g. "working_class" (ITA/CHL/ZAF/FRA/KOR/JPN/IND)
	PartialWaiverClass       string  `json:"partial_waiver_class,omitempty"`     // e.g. "middle_class" (partial reduction)
	PartialWaiverPct         float64 `json:"partial_waiver_pct,omitempty"`       // 0.0..0.80
	EliteNeedAidMaxDiscount  float64 `json:"elite_need_aid_max_disc,omitempty"`  // e.g. 0.95 (USA Tier 1 low-income need-based aid)

	// Competitive Merit Budget vs Contract parameters
	BudgetSelectivityDelta   float64 `json:"budget_selectivity_delta,omitempty"` // e.g. -0.12 (RUS), -0.16 (BRA/IND)
	ContractSelectivityDelta float64 `json:"contract_selectivity_delta,omitempty"` // e.g. +0.08
	DomesticStipendWageFrac  float64 `json:"dom_stipend_wage_frac,omitempty"`    // DNK SU 0.18, DEU BAföG 0.22 (low-income), GCC 0.12, RUS budget 0.04
	StipendLowIncomeOnly     bool    `json:"stipend_low_income_only,omitempty"`  // true for DEU BAföG, FRA CROUS, ESP MEC, ZAF NSFAS

	// Cross-border Study Abroad tuition & visa proof rules (v0.14.1)
	BlocParityGroup          ReciprocityBloc `json:"bloc_parity_group,omitempty"` // BlocEU_EEA_CH, BlocTTMRA, BlocEAEU, etc.
	NonBlocLocalLangAnnualUSD float64        `json:"non_bloc_local_usd"`          // DEU 0 (avg 600), CZE 0, FIN 0, AUT 1580, FRA 3100, NOR 18000
	NonBlocEnglishAnnualUSD  float64         `json:"non_bloc_english_usd"`        // NOR 18000, FIN 13500, SWE 14000, CZE 8500, NLD 14500, USA 48000, GBR 34000
	EnglishTrackSelectivity  float64         `json:"english_track_selectivity,omitempty"` // e.g. -0.14 for high-demand DEU €0 English slots
	BlockedAccountMonths     int             `json:"blocked_account_months"`      // 12 for DEU/NOR/CAN/AUS/GBR/USA/CHE; 0 for bloc citizens
	ServiceBondMonths        int             `json:"service_bond_months,omitempty"` // 36 for SGP MOE Tuition Grant
	ServiceBondDiscountPct   float64         `json:"service_bond_discount_pct,omitempty"` // 0.50 for SGP

	// Income-Contingent Loan (ICL) parameters (v0.19.2: GBR Plan 5, AUS HECS-HELP, NZL StudyLink)
	ICLThresholdWageFrac     float64 `json:"icl_threshold_wage_frac,omitempty"`  // GBR 0.67, AUS 0.76, NZL 0.34
	ICLRepaymentRate         float64 `json:"icl_repayment_rate,omitempty"`       // GBR 0.09, AUS 0.15 marginal, NZL 0.12
	ICLWriteOffMonths        int     `json:"icl_write_off_months,omitempty"`     // GBR 480 (40y), 0 = lifetime
	ICLRealInterestRate      float64 `json:"icl_real_interest_rate,omitempty"`   // 0.00 (CPI-indexed or 0% nominal NZL)
}
```

#### Backward-Compatible Extensions to Existing Structs (`omitempty`)

1. **`EarnedDegree` (`internal/domain/modern/components.go:143-150`):**
   - `InstitutionTier InstitutionTier \`json:"institution_tier,omitempty"\`` *(empty defaults to `UniTier3StandardRegional`)*
   - `InstitutionQuality int \`json:"institution_quality,omitempty"\`` *(0 defaults to `60`)*
   - `SeatTrack SeatTrack \`json:"seat_track,omitempty"\``
   - `StudyAbroad bool \`json:"study_abroad,omitempty"\``
2. **`PersonComponent` (`internal/domain/modern/components.go:229-310`):**
   - `EnrolledUniTier InstitutionTier \`json:"enrolled_uni_tier,omitempty"\``
   - `EnrolledSeatTrack SeatTrack \`json:"enrolled_seat_track,omitempty"\``
   - `EnrolledLanguageTrack string \`json:"enrolled_lang_track,omitempty"\`` *(`"local"` | `"english"`)*
   - `EnrolledFellowshipID string \`json:"enrolled_fellowship_id,omitempty"\``
   - `EnrolledStipendMonthly kernel.Amount \`json:"enrolled_stipend_monthly,omitempty"\``
   - `LifetimeStipendMonthsUsed int \`json:"lifetime_stipend_months_used,omitempty"\`` *(caps state stipends at `72m`)*
   - `BlockedAccountEscrowID kernel.EntityID \`json:"blocked_account_escrow_id,omitempty"\`` *(SFC `KindPool` for Study Abroad)*
   - `BlockedAccountMonthly kernel.Amount \`json:"blocked_account_monthly,omitempty"\``
   - `ActiveServiceBond *EducationServiceBond \`json:"active_service_bond,omitempty"\`` *(e.g. `SGP` 36-month work bond)*
3. **`DeferredStudentLoan` (`internal/domain/modern/components.go:153-160`):**
   - `IncomeContingent bool \`json:"income_contingent,omitempty"\``
   - `RepaymentThresholdLocal kernel.Amount \`json:"repayment_threshold_local,omitempty"\``
   - `RepaymentRate float64 \`json:"repayment_rate,omitempty"\``
   - `WriteOffMonths int \`json:"write_off_months,omitempty"\``
4. **`EnrollEducationPayload` (`internal/sim/commands_education.go:31-39`):**
   - `InstitutionTier InstitutionTier \`json:"institution_tier,omitempty"\`` *(omitted defaults to best domestic standard public tier)*
   - `SeatTrack SeatTrack \`json:"seat_track,omitempty"\``
   - `PaymentMode string \`json:"payment_mode,omitempty"\`` *(unified with `FAMILY_WEALTH_AND_SUPPORT_SPEC.md`: `"cash"`, `"loan"`, `"parents_full"`, `"parents_copay"`, `"icl_loan"`)*
   - `TargetCountryISO3 string \`json:"target_country_iso3,omitempty"\`` *(`v0.14.1` Study Abroad)*
   - `TargetCityID string \`json:"target_city_id,omitempty"\`` *(`v0.14.1` domestic/foreign campus city)*
   - `LanguageTrack string \`json:"language_track,omitempty"\`` *(`"local"` | `"english"`)*
   - `ApplyFellowshipID string \`json:"apply_fellowship_id,omitempty"\`` *(`v0.14.1` international grant / `SGP` bond)*
   - `AccompanyFamily bool \`json:"accompany_family,omitempty"\`` *(`G3` family toggle)*

#### Exact Pure Tuition Pricing Formula (`EvaluateTuitionQuote`)

Let `years = float64(durMo) / 12.0`, `effClass = EffectiveHouseholdClass(pc, actorNW)` (for `Age <= 24` unmarried: `max(pc.FamilyWealthClass, inferredActorClass)`; for `Age >= 25` or married: actor's own household tier):

1. **Annual Base Tuition (`baseAnnualUSD`):**
   - Resolve persona: `isDomestic` (citizen/PR), `isBloc` (`citizenBlocs & dest.BlocParityGroup != 0`), or `isNonBloc`.
   - Select annual rate by `(Persona, InstitutionTier, SeatTrack, LanguageTrack)`.
   - Apply `facTuitionMult` **only if** `SeatTrack` is fee-bearing AND (`dest.FacultyDiffAppliesPublic || SeatTrack in {contract, private_standard, elite_private} || isNonBloc`). On statutory-free (`€0`) or flat-fee (`GBR`/`NLD`/`FRA` domestic) tracks, `effFacMult = 1.0`.
   - Enforce **First-Degree Free Limit:** If `isDomestic || isBloc` AND actor already holds an earned degree at the **same or higher** ISCED level (e.g., second Bachelor's), free statutory tuition disables (`secondDegreeMult = 1.0` standard contract/fee rate, mirroring German *Zweitstudium* and Russian *второе высшее* law).
2. **Waivers & Scholarships (Applied Strictly to Tuition, Never Negative):**
   - **Income Waiver (`incomeWaiverPct`):** `1.00` if `effClass <= FreeWaiverMaxClass`; `PartialWaiverPct` if `effClass == PartialWaiverClass`; for `SeatElitePrivate` in `USA`/need-blind hubs, `EliteNeedAidMaxDiscount` (`0.95` for `extreme_poverty`, `0.80` for `working_class`, `0.45` for `middle_class` when `Edu >= MinEdu+8`).
   - **Merit / Voucher Discount (`meritDisc`):** `max(ScholarshipDiscount(...), activeVoucherPct)`.
   - **Combined Tuition Discount:** `totalDisc = min(1.0, max(incomeWaiverPct, meritDisc) + 0.25*min(incomeWaiverPct, meritDisc))` (or `1.0` if `ApplyFellowshipID` succeeds).
3. **Separated Fixed Admin Fee (`adminTotalLocal`):**
   - `adminAnnual = dest.AdminFeeAnnualUSD` (`€0` if `FRA` CROUS / `100%` fellowship; unaffected by `facTuitionMult` or `minorMult`).
   - `tuitionAnnualLocal = round(baseAnnualUSD * effFacMult * minorMult * (1.0 - totalDisc) * fx * scale)`.
   - `totalProgramLocal = round((tuitionAnnualLocal + adminAnnualLocal) * years)` (for `v0.10.2` domestic atomic settlement; in `v0.14.1` Study Abroad, Year-1 due upfront + `Years 2..N` annual contracts).

---

### 4.2 `[U]` Modal UI Specification (`80×24` & `120×36` Compliant)

Upgrades the current 3-step `RenderEducationModal` (`internal/tui/education_modal.go:220-422`) to a clean **4-step wizard** keeping every screen `<= 19` lines tall so `80×24` terminals never clip:

- **Step 1/4 — Destination & Degree Tier:**
  - Top inline toggle `[W: Domestic (DEU) / Apply Abroad]` (`v0.14.1`; hidden in `v0.10.2` until Study Abroad ships).
  - Lists the 6 country-localized ISCED degree tiers with locked-prerequisite badges (`v0.8.1`), duration, and realistic minimum-to-elite tuition range (e.g., `Bachelor · 3y · €0–€600/yr public | €12K/yr private`).
- **Step 2/4 — Academic Faculty (`18` ISCED-F 2013):**
  - Unchanged scrollable list (`PgUp`/`PgDn`/mouse wheel), displaying exact faculty selectivity delta and whether faculty tuition differential applies in the chosen regime (`Flat €0` vs `1.85x Med`).
- **Step 3/4 — University Tier & Seat Track *(New Dedicated Decision Step)*:**
  - Shows 2–4 institutional rows filtered to the country's `MaxUniTier` (plus optional `[C: Campus City]` and `[L: Language: Local / English]` toggles in `v0.14.1`).
  - Each row renders **Tier Badge + Seat Track + Admission Est. + Net Cost + Key Payoff**:

```text
┌────────────────────────────────────────────────────────────────────────────┐
│ University Enrollment (RUS) — Step 3/4 · Bakalavr (CS & ICT)               │
│ ↑/↓: Choose Tier · Enter: Next · [W]: Abroad (v0.14.1) · Esc: Back         │
│                                                                            │
│ 3. Select University Tier & Seat (Country Ceiling: Tier 2 Flagship)        │
│ > [T2 Flagship · Budget Seat]   ₽0/yr + ₽4.2K/mo stipend · Odds ~52%       │
│     +12% Edu rate · +5% hiring/research · Competitive exam cutoff          │
│   [T2 Flagship · Contract Seat] ₽540K/yr (₽2.16M total)  · Odds ~74%       │
│     +12% Edu rate · +5% hiring/research · Lower admission cutoff           │
│   [T3 Regional · Budget Seat]   ₽0/yr + ₽2.5K/mo stipend · Odds ~71%       │
│     Baseline Edu & domestic career recognition                             │
│   [T3 Regional · Contract Seat] ₽240K/yr (₽960K total)   · Odds ~88%       │
│     Baseline Edu · Accessible paid seat                                    │
│                                                                            │
│ Country Note: Merit Budget seats require high Edu/INT; Contract easier.    │
└────────────────────────────────────────────────────────────────────────────┘
```

- **Step 4/4 — Specialization, Minor & Financing:**
  - Selects 1 of 3 faculty specializations, optional Bachelor's `[M]` Minor, `[F]` Financing mode cycling strictly over eligible channels (`Free / Statutory`, `Cash Upfront`, `Pay via Parents 100%`, `Parents 50% + Cash/Loan`, `Income-Contingent Loan`, `Deferred Student Loan`), and in `v0.14.1` `[S]` International Fellowship + `[A]` Accompanying Family toggle, with a 2-line itemized cost footer:
    - Domestic (`ITA` low-income): `Tuition: €0 (ISEE No-Tax Area) + Admin: €156/yr = €468 total (3y)`
    - Study Abroad (`DEU` non-EU): `Tuition: €0 + Admin: €600/yr + Blocked Acct: €11,904 (escrow) + Visa: €75`

---

### 4.3 Pre-Mortem Anti-Exploit Controls & SFC Safeguards

| Exploit / Failure Mode | Severity | Root Cause Risk | Engineered Control |
| :--- | :---: | :--- | :--- |
| **"Everyone Flies to Germany/Czechia for Free Degree with Zero Friction"** | Critical | Without consular, linguistic, and living-cost barriers, every developing-country player migrates at Age 18 to `DEU`/`CZE`/`FIN` for a `€0` `Tier 1–2` degree. | **5 Layered Real-World Gates (`v0.14.1`):** (1) **Language Gate:** `€0` local-language tracks require `HostLang >= 60 (B2)` (`14–22m` courses at `6 BW` + `0.08x` wage); English tracks charge full non-EU fees (`CZE`/`FIN`/`NOR`/`SWE`/`NLD`/Bavaria) or face `-0.14` selectivity (`DEU`). (2) **Blocked Account Escrow:** `12m` host frugal living cost (`€11,904` `DEU`, `NOK 151.7k` `NOR`, `C$20.6k` `CAN`) required liquid upfront unless winning a `12%–32%` competitive fellowship. (3) **Consular Student Visa Roll:** `ComputeLogOdds(p0=0.72)` shifted by `PassportTier`, finances, and clean record + non-refundable visa fee. (4) **Host Living Cost + `0.50x` Part-Time Work Cap:** Berlin/Zurich/Oslo monthly upkeep drains reserves quickly. (5) **`G3` Family Friction:** `+35%` blocked-account threshold or monthly LDR decay/strain. |
| **Infinite Free-Degree Stipend Farming (`DNK` SU / `DEU` BAföG / `GCC` / `RUS` Budget)** | Critical | Enrolling sequentially in multiple free Vocational/Bachelor's degrees to harvest `TreasuryID -> ActorID` monthly stipends indefinitely. | (1) **First-Degree-Per-Level Limit:** Statutory `€0` tuition and state stipends apply **once per ISCED level**; second Bachelor's/Vocational pays standard fee with `0` stipend. (2) **Lifetime Stipend Cap:** `LifetimeStipendMonthsUsed < 72` (`6` years max). (3) **Age Cap:** State living stipends stop at `Age > 30` (except `PhD` doctoral salary contracts). (4) **Employment Clawback:** Monthly stipend auto-suspends whenever actor's `MonthlySalary >= 0.55 * ScaledMedianWage`. |
| **Wealth-Hiding Income-Waiver Loophole (`ITA` ISEE / `USA` Tier-1 Aid / `CHL` *Gratuidad*)** | High | An `ultra_wealthy` 18-year-old has `$0` personal cash before trust unlock and claims `extreme_poverty` `100%` need-based aid. | `EffectiveHouseholdClass` evaluates `max(pc.FamilyWealthClass, inferredActorClass)` for all unmarried students `Age <= 24` (matching real FAFSA, Italian ISEE *nucleo familiare*, German BAföG parental-income tests, and Chilean FUAS). Independent assessment applies only at `Age >= 25`, married, or orphaned (`0` living parents). |
| **`Tier 1 Global Elite` Pay-to-Win / KPI Ceiling Breach** | High | Wealthy players buying `Tier 1` admissions or stacking permanent `+15%` salary multipliers to push Balanced/Grinder `p90` above `BALANCE_METHODOLOGY_RESEARCH.md` limits. | (1) **Hard Academic Floor:** `Tier 1` requires `Edu >= MinEdu + 8` and steep `-0.22..-0.26` selectivity; wealth confers zero admission bypass (at most `+0.03` via prior `ChildSchoolPrivate` prep). (2) **Decaying Salary Signal:** `Tier 1` `+12%` wage bonus applies only to `Rung 1–3` and decays linearly to `1.00x` by `60m` `TrackMonths`. (3) **Soft-Cap Compliance:** `1.25x` `MonthlyEduGain` still passes through `ApplySoftCapGain(curEdu, ..., SoftCapFor(INT))`. |
| **SFC Conservation Drift on Blocked Accounts, Stipends, Bond Clawbacks & Redenomination** | Critical | Minting stipend cash, losing blocked-account funds on dropout/redenomination, or rounding drift across parent + scholarship + loan splits. | Blocked account lives on a real `KindPool` entity (`BlockedAccountEscrowID`), funded `ActorID -> Escrow` and released `1/12` monthly back to `ActorID` (full remaining escrow returns to `ActorID` on graduation or early dropout/repatriation). `Ledger.Redenominate` rescales the pool atomically; `household.System.onRedenominate` rescales `BlockedAccountMonthly` & `EnrolledStipendMonthly`. All state stipends flow `Country.TreasuryID -> ActorID`; all tuition/admin/bond clawbacks flow `ActorID / ParentID -> Country.HouseholdPoolID / TreasuryID`. `VerifyConservation()` holds on every tick. |
| **Non-Deterministic Preview vs. Execute Divergence** | High | Running scholarship or visa RNG inside `Plan()` or `QueryEducationCatalog`. | `QueryEducationCatalog` and `Plan()` are 100% pure, deterministic projections exposing transparent `OddsBreakdownDTO` for admission, fellowship award, and student visa; all rolls execute exclusively inside `Execute()` using isolated `kernel.SplitRNG` domain tags (`"edu_admit"`, `"edu_fellowship"`, `"edu_visa"`). |

---

### 4.4 Concrete Phased Rollout Plan

| Release | Scope Delivered | Primary Code Touchpoints |
| :--- | :--- | :--- |
| **`v0.10.2`** *(Domestic Tuition & Tier Choice Foundation)* | Add `internal/domain/modern/tuition_tiers.go` (`InstitutionTier`, `SeatTrack`, `TuitionRegime`, `CountryTuitionProfile`, `EvaluateTuitionQuote`, 35 flagship overrides + 7-family wage-anchored fallbacks); wire `FamilyWealthClass` waivers (`ITA` ISEE, `USA` Pell/Tier-1 Aid, `CHL` *Gratuidad*, `ZAF` NSFAS, `FRA` CROUS, `IND` waivers, `DEU` BAföG), `$0` statutory free public + separated admin fees, `RUS`/CIS Merit Budget vs. Contract seats, domestic monthly stipends (`TreasuryID -> ActorID`, `72m`/age-30/work caps); extend `EarnedDegree` with `InstitutionTier`/`InstitutionQuality`; upgrade `[U]` Modal to 4 steps with Step-3 University Tier & Seat picker; wire `Edu` rate, `JobSearchInviteChance`, decaying `Rung 1–3` salary mult, `PromotionChance`, and `publish_paper`/`spinout_deep_tech` tier bonuses. | `internal/domain/modern/{tuition_tiers,components,education,education_v08}.go`, `internal/sim/{commands_education,queries_education,commands_modern,commands_research}.go`, `internal/systems/{household,career}/system.go`, `internal/tui/{education_modal,model}.go`, `packs/modern-2026/locale/{en,ru}.yaml` |
| **`v0.13.0`** *(Alumni & Professor Prestige Bridge)* | Read `EarnedDegree.InstitutionTier` in `social.System` when spawning `RelProfessor` and university alumni contacts (`PrestigeTier 1..3`, warm-intro weight `0.75x..1.50x`). | `internal/systems/social/system.go`, `internal/sim/commands_social.go` |
| **`v0.14.1`** *(Study Abroad, Multi-City & Cross-Border Portability)* | Add `[W: Apply Abroad]` & `[C: Campus City]` toggles in `[U]` Modal; wire Bloc vs. Non-Bloc and Local-Language (`>= 60 B2`) vs. English-Taught (`>= 70 B2+`) fee tracks; implement SFC Blocked Account `KindPool` escrow (`Sperrkonto` etc.), Year-1 upfront + Year `2..N` annual installment contracts, 5 International Fellowships, Singapore 36m `EducationServiceBond` + clawback, `Tier 1 Global Elite` HPI-style skilled-visa fast-track (`+0.45` log-odds + 24m unsponsored job-seeker permit), and `Tier 3/4` cross-border employer discount + experience decay. | `internal/sim/{commands_education,queries_education,commands_migration,simlod}.go`, `internal/systems/{migration,household,career}/system.go`, `internal/tui/education_modal.go`, `packs/modern-2026/locale/{en,ru}.yaml` |
| **`v0.19.2`** *(Full 186-Country Matrix & Exact ICL)* | Populate explicit per-country `CountryTuitionProfile` & `MaxUniTier` (`16 + 56 + 71 + 43 = 186`) for all 186 nations in `fullearth.go`; implement payroll-deducted Income-Contingent Loan (`ICL`) engine for `GBR` Plan 5 (`9%` above threshold, 40y write-off), `AUS` HECS-HELP (marginal above threshold), and `NZL` StudyLink (`0%` domestic interest); enforce zero-fallback CI guard. | `internal/domain/modern/tuition_tiers_186.go`, `internal/systems/{career,household}/system.go`, `internal/sim/education_186_test.go` |

---

### 4.5 Verification & CI Contract

1. **`TestAll186CountriesTuitionAndQualityCoverage` (`v0.19.2`, flagship subset in `v0.10.2`):** Iterates all `186` ISO3 records in `storage.DefaultFullEarthDataset()`, asserting non-fallback `CountryTuitionProfileFor(iso3)`, exact `MaxUniTier` partition (`16 / 56 / 71 / 43 = 186`), valid bounds (`AdminFeeAnnualUSD >= 0`, `BlockedAccountMonths in [0, 12]`, `DomesticStipendWageFrac <= 0.25`), and zero negative tuition outputs across all 5 personas and 6 degree tiers.
2. **`TestFreeAndIncomeWaivedTuitionRegimes` (`v0.10.2`):** Verifies `DEU` public BA & Medicine (`€0` tuition + fixed *Semesterbeitrag* unaffected by `1.85x` Med mult), `ITA` `extreme_poverty`/`working_class` (`€0` tuition + `€156/yr` ISEE *No-Tax Area*) vs. `affluent`, `USA` `extreme_poverty` at `Tier 1` private (`>= 90%` need-based waiver) vs. `ultra_wealthy` 18yo (`EffectiveHouseholdClass` blocks false poverty aid), `CHL` *Gratuidad*, `ZAF` NSFAS, `FRA` CROUS `€0 + €0 CVEC`, and second-Bachelor's free-tuition exclusion.
3. **`TestMeritBudgetVsContractAndStipendCaps` (`v0.10.2`):** Verifies `RUS` Budget Seat (`₽0` + monthly `TreasuryID -> ActorID` stipend, `-0.12` selectivity) vs. Contract Seat (paid, `+0.08` selectivity), `BRA`/`TUR`/`IND` competitive free public vs. private fallback, `72m` lifetime stipend cap, Age-30 stipend termination, and full-time salary (`>= 0.55x` wage) automatic stipend suspension.
4. **`TestUniTierCareerResearchAndPortabilityDeltas` (`v0.10.2` & `v0.14.1`):** Asserts `Tier 1` vs. `Tier 4` `MonthlyEduGain` (`1.25x` vs `0.75x`, both soft-cap respected), `Rung 1–3` starting-salary multiplier decaying to `1.00x` at `TrackMonths == 60`, `publish_paper` / `spinout_deep_tech` delta (`+0.10` vs `-0.06`), `Tier 1` HPI skilled-visa bonus, and `Tier 4` cross-border employer discount clearing after `36m` experience or a `Tier 1–3` Master's.
5. **`TestStudyAbroadBlockedAccountAndAntiExploit` (`v0.14.1`):** Verifies non-EU applicant to `DEU`/`CZE`/`FIN` is blocked from `€0` local-language track when `HostLang < 60`, requires `€11,904` *Sperrkonto* escrow (waived on `nat_academic_exchange` fellowship), confirms `NOR` charges non-EU full cost-recovery tuition (while `EU/EEA/CH` pays `NOK 0`), tests `SGP` 36-month `ServiceBond` early-exit clawback, and asserts `ws.Ledger.VerifyConservation() == nil` across deposit, monthly `1/12` release, graduation refund, and `EventCurrencyRedenominated`.
6. **Determinism, UI & Balance Gates:** `go test -race -count=5 ./internal/sim/... ./internal/systems/...`, `packcheck` EN/RU parity, `internal/tui` `layout_test` (`80×24` & `120×36` zero clipping on 4-step `[U]` Modal), and `tools/balance -mc -seeds 200 -strict` confirming all 7 archetypes remain inside locked `BALANCE_METHODOLOGY_RESEARCH.md` KPI envelopes.

---

## Sources

### Codebase Anchors
- `internal/domain/modern/education.go` (`DegreeSpecFor`, `ScholarshipDiscount`, `DegreeAdmissionOdds`)
- `internal/domain/modern/education_v08.go` (`CountryEducationRegion`, `CountryTuitionMultiplier`, `CountryDegreeDurationMonths`, `EvaluateCareerMajorMatch`, `JobSearchInviteChance`)
- `internal/domain/modern/components.go` (`EarnedDegree`, `DeferredStudentLoan`, `PersonComponent`, `CountryComponent`)
- `internal/sim/commands_education.go` (`EnrollEducationPayload`, `enrollEducationHandler`)
- `internal/sim/queries_education.go` (`EducationCatalogView`, `DegreeOptionRow`, `QueryEducationCatalog`)
- `internal/tui/education_modal.go` (`OpenEducationModal`, `handleEducationModalKey`, `RenderEducationModal`)
- `internal/systems/household/system.go` (degree progression, graduation, `PendingStudentLoans`, `EstimateMonthlyLivingCost`)
- `internal/storage/fullearth.go` (186-country / 1,116-city dataset) & `packs/modern-2026/geography.yaml`
- `docs/design/GLOBAL_186_EDU_CONSCRIPTION_SPEC.md`, `docs/design/GLOBAL_MOBILITY_NOMAD_SPEC.md`, `docs/design/FAMILY_WEALTH_AND_SUPPORT_SPEC.md`, `docs/design/BALANCE_METHODOLOGY_RESEARCH.md`, `docs/architecture/ROADMAP.md`

### Authoritative Empirical & Statutory Primary Sources
- **OECD (2024).** *Education at a Glance 2024: OECD Indicators* (Indicator C5: Tuition Fees and Student Support): https://doi.org/10.1787/c00cad36-en
- **OECD (2025).** *Education at a Glance 2025: OECD Indicators* (Tertiary Education Systems & Financing): https://doi.org/10.1787/1c0d9c79-en
- **European Commission / Eurydice (2024/2025).** *National Student Fee and Support Systems in European Higher Education*: https://eurydice.eacea.ec.europa.eu/data-and-visuals/national-student-fees
- **World Bank.** *Research and Development Expenditure (% of GDP) (`GB.XPD.RSDV.GD.ZS`)*: https://data.worldbank.org/indicator/GB.XPD.RSDV.GD.ZS
- **Germany — DAAD & Federal Foreign Office / BAföG:** *Semesterbeitrag*, *BAföG* (`€992/mo`), *Sperrkonto* (`€11,904/yr`), Baden-Württemberg & Bavarian non-EU tuition frameworks: https://www.daad.de
- **Italy — Ministry of University and Research (MUR):** Law No. 232/2016 & Ministerial Decree (DM) No. 1014/2021 (*No-Tax Area* ISEE `<= €22,000`, progressive brackets `€22k–€30k`, *ISEE Parificato*): https://www.mur.gov.it
- **France — Campus France & Service-Public:** National *droits d'inscription*, *Bienvenue en France* differentiated non-EU fees (`€2,850` / `€3,879`), CVEC (`€105`), & CROUS exemptions: https://www.campusfrance.org | https://www.service-public.gouv.fr
- **Norway — Directorate for Higher Education and Skills (HK-dir / Study in Norway):** Autumn 2023 non-EU/EEA/CH tuition fee introduction: https://www.studyinnorway.no/tuition-fees
- **Sweden, Finland & Denmark Official Study Portals:** *Study in Sweden* (UHR/CSN), *Study in Finland / Studyinfo* (non-EU full-cost-recovery English fees vs. free Finnish/Swedish tracks), *Study in Denmark* (SU grant `DKK 7,426/mo`): https://studyinsweden.se | https://www.studyinfinland.fi | https://opintopolku.fi | https://studyindenmark.dk | https://www.su.dk
- **Netherlands, Austria, Switzerland, Czechia, Poland & Spain:** DUO statutory fee (`€2,601` 2025/26, `€2,694` 2026/27), OeAD (`€726.72/sem` non-EU), Swiss Federal Council / ETH Domain Fall 2025 international fee adjustment (`CHF 2,190/sem`), Studyin.cz (free Czech-taught for all nationalities), Study.gov.pl / NAWA, Spain *Becas MEC*: https://www.bmfwf.gv.at | https://www.admin.ch | https://study.gov.pl | https://nawa.gov.pl
- **United Kingdom — GOV.UK, DfE, SLC & SAAS:** 2025/26 England tuition fee cap (`£9,535`), Plan 5 ICL, Scotland free tuition via SAAS, and High Potential Individual (`HPI`) Global Universities List: https://www.gov.uk/high-potential-individual-visa | https://www.saas.gov.uk
- **United States — College Board & NCES:** *Trends in College Pricing and Student Aid 2024/2025*, Federal Pell Grant (`$7,395` max), IPEDS: https://research.collegeboard.org/trends | https://nces.ed.gov/ipeds/
- **Canada — Statistics Canada:** Tuition fees for degree programs, 2024/2025 (`C$7,360` domestic / `C$40,115` international undergrad averages): https://www.statcan.gc.ca
- **Australia & New Zealand:** Australian StudyAssist 2025 CSP Student Contribution Bands (`A$4,627–A$16,992`) & HECS-HELP (`A$67,000` 2025–26 marginal threshold); New Zealand TEC & Inland Revenue Final-Year Fees Free 2025 (`NZ$12,000` cap): https://www.studyassist.gov.au | https://www.education.gov.au | https://www.ird.govt.nz/fees-free | https://www.tec.govt.nz
- **Singapore — Ministry of Education (MOE):** *MOE Tuition Grant Scheme* (Citizen Tier A, PR Tier B & International Tier C 3-year service bond): https://www.moe.gov.sg/financial-matters/tuition-grant-scheme
- **Chile, South Africa, India, Nigeria, Brazil, Argentina, Russia & GCC Statutory Sources:** Chile Law 21,091 (*Gratuidad* bottom 60%, https://portal.beneficiosestudiantiles.cl); South Africa NSFAS (`R350,000` threshold, https://www.nsfas.org.za); India PIB central technical institute income waivers (`< ₹1 lakh` / `₹1–5 lakh`, https://pib.gov.in); Nigeria Student Loans Act 2024 (`NELFUND`); Russia Minobrnauki RF federal budget-seat allocation (`~620,000/yr`) & Rosstat education cost series; Brazil Federal Constitution free public higher education & ProUni; Argentina Higher Education Law & DNU 366/2025; Turkey YÖK 2012 public daytime tuition abolition; Saudi Arabia/UAE/Qatar citizen public tuition-free & stipend frameworks.
