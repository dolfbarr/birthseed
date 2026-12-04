# Worldline Expanded Relationship Structures, Infidelity, Polyamory & Casual-Encounter Pregnancy Specification (`v0.12.2`)

- **Target Document Path:** `docs/design/EXPANDED_RELATIONSHIPS_SPEC.md`
- **Target Release:** `v0.12.2` *(RTM #56; reconciles `v0.12.1` Audit #2 gaps [RTM #15] and locks shared reproduction contracts with `v0.13.2` [RTM #63]; downstream hooks: `v0.13.0` Social Circles, `v0.13.1` Identity/Family Law & Religion, `v0.13.3` Wills/Custody, `v0.14.1` International Marriage/Visas, `v0.17.2` Civic Scandal)*
- **Status:** Design Specification (Empirically Grounded & Cross-Spec Reconciled)
- **Codebase & Spec Baseline Audited:** `internal/kernel/{graph,state,contracts}.go`, `internal/domain/modern/{components,aptitude,defs}.go`, `internal/sim/{commands,commands_social,commands_modern,commands_politics,queries,error_l10n,engine}.go`, `internal/systems/{social,household,career,accounting,events}/system.go`, `internal/statsdb/samplers.go`, `packs/modern-2026/{storylets,locale/*}.yaml`, [`ROMANCE_AND_SOCIAL_SPEC.md`](./ROMANCE_AND_SOCIAL_SPEC.md), [`GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC.md`](./GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC.md), [`RELIGION_BELIEF_SPEC.md`](./RELIGION_BELIEF_SPEC.md), [`STRESSORS_AND_BURDEN_AUDIT.md`](./STRESSORS_AND_BURDEN_AUDIT.md), [`STRESS_RELIEF_AND_JOY_SPEC.md`](./STRESS_RELIEF_AND_JOY_SPEC.md), [`GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`](./GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md), [`PROBABILITY_CALIBRATION.md`](../engineering/PROBABILITY_CALIBRATION.md), and [`VISUAL_GUIDELINES.md`](./VISUAL_GUIDELINES.md)
- **Hard Engineering Invariants:** Zero kernel rewrites; strict acyclic package DAG (`internal/domain/modern` imports only `internal/kernel`); 100% bit-exact determinism (`kernel.SplitRNG`, sorted graph/map/currency iteration, `TestDeterminism -count=5`); 100% Stock-Flow Consistency (`VerifyConservation() == nil`); strict two-phase `Plan()`/`Execute()` parity; backward-compatible `omitempty` JSON schemas; pre-calibrated `ComputeLogOdds` + `AnnualToTickHazard`; 100% EN/RU `packcheck` parity.

---

## 0. Executive Summary, Empirical Anchors & Cross-Release Reconciliation

### 0.1 Scope & Cross-Spec Reconciliation Matrix

`v0.12.2` expands Worldline's romantic and household architecture beyond monogamous marriage (`v0.12.0`–`v0.12.1`) while closing three documented audit gaps between [`docs/architecture/ROADMAP.md`](../architecture/ROADMAP.md) and [`ROMANCE_AND_SOCIAL_SPEC.md`](./ROMANCE_AND_SOCIAL_SPEC.md):

| Module / Track | Release | Scope Delivered & Reconciled | Upstream / Downstream Contract |
| :--- | :---: | :--- | :--- |
| **1. Non-Marital Taxonomy & Zero-Bigamy Graph** | `v0.12.2` | `RelFling` (`stage:casual`), `stage:steady_nonmarital`, `stage:cohabiting_common_law` (*гражданский брак*), single-romantic-edge-per-pair & `<= 1` legal marriage invariants. | Consumes `v0.12.0` compatibility engine; respects `v0.13.3` inheritance & `v0.14.1` spousal visa marriage boundary. |
| **2. Secret Lovers & Infidelity (`CmdStartAffair`)** | `v0.12.2` | Double-life `BW`/concealment stress load, `ComputeLogOdds` discovery hazard, 4-way confrontation interrupt (`Confess`/`Deny`/`End Affair`/`Leave for Lover`), contested divorce & `v0.17.2` civic scandal. | Hooks `v0.12.1` `Strain` / `betrayal_scar`, `v0.17.2` `CivicOfficeRung` scrutiny, and `v0.13.1` country public-morality guardrails. |
| **3. Open Relationships & Polyamory** | `v0.12.2` | `CmdProposeOpenRelationship`, `CmdAddPolyPartner`, `CmdCloseRelationship`; trait/religiosity/law consent negotiation; multi-partner `BW` & jealousy/`Strain` equilibrium; single-marriage law constraint. | Respects `STRESS_RELIEF_AND_JOY_SPEC.md` `BufferMult >= 0.65` non-stacking cap & `GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC.md` `Band 1–5` / `PublicExpressionRestricted`. |
| **4. Casual-Encounter Unplanned Pregnancy** | `v0.12.2` | `CmdFlingEncounter` & monthly unplanned conception across `none` / `barrier_pill` / `larc`; strict `BioSexFemale` max-1 pregnancy lock + `3m` postpartum cooldown. | Shares identical `CanConceive` & `PersonComponent` pregnancy contract with `v0.13.2` planned TTC / IVF. |
| **5. Post-Pregnancy Proposal Crossroads** | `v0.12.2` | `casual_pregnancy_crossroads` interrupt: Propose marriage (`origin:mid_pregnancy` + early friction), Committed co-parenting (`custody:joint`), or Single-parent + `child_support` contract. | Feeds `v0.12.1` Active Disputes / Reconciliation Loop and `v0.13.3` custody / child support contracts. |
| **6. Audit #2 Addendum (`v0.12.1` Gaps)** | `v0.12.1` / `v0.12.2` | Formally specifies **`Partner-Supported / Dependent`** (4th household finance scheme) and the **6-action Active Disputes & Reconciliation Loop** (`CmdResolveDispute`). | Harmonizes `ROMANCE_AND_SOCIAL_SPEC.md` §1.4 with `ROADMAP.md` RTM #15. |
| **7. Audit #2 Addendum (`v0.13.2` Lock)** | `v0.12.2` / `v0.13.2` | Locks `BioSexFemale` single-pregnancy concurrency guard, `3m` postpartum cooldown, rare single-conception twin roll (`1.4%–2.1%`), `T1/T2/T3` gestation `BW`/stress, and prenatal prep. | Ensures zero divergence between casual conception (`v0.12.2`) and clinical reproduction (`v0.13.2`). |

### 0.2 Empirical Calibration Benchmarks

| Domain | Primary Authoritative Benchmark | Empirical Finding | Worldline Parameter Translation |
| :--- | :--- | :--- | :--- |
| **Single-Act & Cycle Fecundability** | [Wilcox et al. (2001), *Contraception*](https://doi.org/10.1016/S0010-7824(01)00191-3) (PMID `11376648`); [Wilcox et al. (1995), *NEJM*](https://doi.org/10.1056/NEJM199512073332301) | Average conception risk across random cycle days is **`3.1%`** per single unprotected act (peaking `10%–33%` in the 6-day fertile window; elevated slightly with fertile coital timing). | Per-encounter unprotected baseline at ages `18–29`: **`3.50%`** (`22.0%/mo` monthly cycle rate), age-curved down to `0.16%` (`1.0%/mo`) at `45–48`. |
| **Contraceptive Typical-Use Failure** | [Trussell (2011), *Contraception*](https://doi.org/10.1016/j.contraception.2011.01.021) (PMID `21477680`); [CDC NSFG](https://www.cdc.gov/); [Guttmacher Institute](https://www.guttmacher.org/); [WHO](https://www.who.int/) | 12-month typical-use pregnancy rates: **No method `85%`**; **Male Condom `13%–18%`**, **Oral Pill `7%–9%`**; **Copper/Hormonal IUD & Implant `0.05%–0.8%` (`< 1%`)**. | Three stances: `none` (`85%/yr`), `barrier_pill` (`12%/yr` blended typical = `1.06%/mo` / `0.49%` per encounter at `18–29`), `larc` (`0.8%/yr` = `0.067%/mo` / `0.033%` per encounter). |
| **Spontaneous Twin Conception** | [CDC NVSS](https://www.cdc.gov/) & Human Embryology Literature | Monozygotic twinning is constant at `3–4 / 1,000` (`0.35%`); natural dizygotic twinning averages `8–16 / 1,000`, peaking around maternal age `35–39` (`~2%` spontaneous total). | Single-conception twin roll only at initial conception: **`1.4%`** (`<35`), **`2.1%`** (`35–42`), **`1.2%`** (`43+`). Zero stacked separate pregnancies. |
| **Infidelity Prevalence & Correlates** | [NORC General Social Survey (GSS)](https://gss.norc.org/) | Lifetime marital infidelity `16%–18%` (`~3%/yr` annual rate), `~40%` higher odds in premarital cohabitation, and markedly lower among actively observant/frequent-worship individuals. | Base annualized discovery hazard `24%/yr` (`~2.26%/mo`), gated by `ComputeLogOdds` across personality, city density, shared social/work circles, `Stress`, `Strain`, `Joint Pool`, and `CivicOfficeRung`. |
| **Consensual Non-Monogamy (CNM)** | [Haupert, Moors, et al. (2017), *J. Sex & Marital Ther.*](https://doi.org/10.1080/0092623X.2016.1178675) (PMID `27096488`) | `21.2%–21.9%` lifetime CNM experience in national samples; higher among men and bisexual/gay respondents; independent of income/education but constrained by social stigma. | `open` / `polyamorous` consent roll (`p0 = 0.22 / 0.16`) boosted by `curious`/`risk_taker`/`biromantic` and penalized by `loyal`/`observant`/`devout`/`Strain >= 45` & `Band 1–2`. |
| **Non-Marital Births & Cohabitation** | [OECD Family Database SF2.4](https://www.oecd.org/en/data/datasets/oecd-family-database.html); [CDC NCHS](https://www.cdc.gov/) | Out-of-marriage births vary widely globally (`~58.5%` France, `~57.5%` Sweden, `~40%` USA, `~20%–30%` Russia, `~2.4%` Japan), shifting heavily into cohabiting unions. | Non-marital cohabitation & casual pregnancy family stigma scales directly with `SocialAcceptanceBand`, parent `Religiosity`, and East Asian / conservative marriage norms. |
| **Post-Conception Marriage & Stability** | [Gibson-Davis, Ananat, & Gassman-Pines (2016), *Demography*](https://doi.org/10.1007/s13524-016-0510-x) (PMID `27804061`) | ~10% of married first births occur via mid-pregnancy marriage; hurried unions face elevated early adjustment strain among advantaged/incompatible pairs while remaining durable when commitment holds. | `casual_pregnancy_crossroads` marriage (`origin:mid_pregnancy`) launches with elevated early `Strain = 28..42` (if `Compat < 60`) and `Trust` cap `68`, requiring active `v0.12.1` dispute repair. |
| **Couples Therapy Efficacy** | [Roddy et al. (2020)](https://doi.org/10.1037/ccp0000514) | Behavioral couples counseling yields large relationship satisfaction gains (`g = 1.12`), strongest under high baseline distress. | `couples_counseling` (`0.30x` wage, `3m` cadence) reduces `Strain` `-24` and restores `SupportivePartner` buffering once `Strain < 40`. |

---

## 1. Full Non-Marital Relationship Taxonomy & Graph Invariants

### 1.1 Extended Relationship State Machine (`v0.12.0` – `v0.12.2`)

```mermaid
stateDiagram-v2
    [*] --> CasualFling: "RelFling (stage:casual)"
    CasualFling --> Dating: "Upgrade via Ask Out / Spark"
    CasualFling --> SteadyNonMarital: "Committed Co-Parenting (post-pregnancy)"
    CasualFling --> ExPartner: "Fade (6m idle) / End Cleanly"

    Dating --> Exclusive: "Exclusive Monogamous (v0.12.0)"
    Dating --> SteadyNonMarital: "Committed Non-Marital (no marriage path)"
    Dating --> PolyPartner: "Add under Consensual Polyamory"

    Exclusive --> CohabitingCommonLaw: "Move In Together -> Long-Term Cohabitant (гражданский брак)"
    SteadyNonMarital --> CohabitingCommonLaw: "Move In Together (>=12m common-law)"
    Exclusive --> Engaged: "Propose Marriage (v0.12.0)"
    CohabitingCommonLaw --> Engaged: "Propose Marriage"

    Exclusive --> OpenOrPoly: "CmdProposeOpenRelationship (Mutual Consent)"
    CohabitingCommonLaw --> OpenOrPoly: "CmdProposeOpenRelationship (Mutual Consent)"
    Married --> OpenOrPoly: "CmdProposeOpenRelationship (Spouse stays RelSpouse; extra partners RelPartner)"

    Engaged --> Married: "CmdMarry / CmdEnterCivilUnion (<=1 legal union)"
    Married --> Separated: "Trial Separation (v0.12.1 Dispute Loop)"
    Separated --> Married: "Reconcile"
    Separated --> Divorced: "CmdDivorce -> RelExSpouse"
```

### 1.2 Relationship Kinds, Stage Tags, Metadata & Legal Boundaries

All edges reside in `kernel.RelationGraph` (`internal/kernel/graph.go`) using additive constants and auto-sorted `Tags []string`.

| `Relation.Kind` | Canonical `stage:*` Tag | `rel_mode:*` Tag | `Symmetric` | Legal Marriage / Union? | Housing & Economic Rule | Legal / Inheritance (`v0.13.3`) & Visa (`v0.14.1`) Boundary |
| :--- | :--- | :--- | :---: | :---: | :--- | :--- |
| **`RelFling`** (`"fling"`) | `stage:casual` | `monogamous` / `open` / `affair_secret` | `true` | No | `$0` shared living cost; optional date/encounter spend via `PayWithAutoFX`; `0` extra `BW` (unless `affair_secret`: `+10 BW`). | Zero spousal tax, inheritance, or visa rights. Preserves `RelChild` if unplanned conception occurs. |
| **`RelPartner`** (`"partner"`) | `stage:dating` | `monogamous` / `open` / `poly_partner` | `true` | No | `0` extra `BW` for partner #1; `+8 BW` per additional poly partner (`#2`, `#3`). `Separate` finances by default. | Zero spousal tax, inheritance, or visa rights. |
| **`RelPartner`** (`"partner"`) | `stage:steady_nonmarital` | `monogamous` / `open` / `poly_partner` | `true` | No | Living-apart committed partner (or non-marital co-parent). Can hold `Proportional Split` childcare or `custody:joint`; `+8 BW` if secondary poly partner. | Zero statutory spousal intestacy or `VisaSpouseFamily`; can be named manually in `WillConfig` (`v0.13.3` non-`Pflichtteil` share). |
| **`RelPartner`** (`"partner"`) | `stage:cohabiting_common_law` | `monogamous` / `open` / `poly_partner` | `true` | No (*гражданский брак* / common-law) | `-35%` housing cost sharing (`household.EstimateMonthlyLivingCost`); unlocks all 4 `HouseholdFinanceMode`s (incl. `Partner-Supported`); runs `runSimpleActorPolicy`. | Distinct from formal marriage: zero automatic statutory marital-gain split or `VisaSpouseFamily` (except optional `WillConfig` naming and `custody:joint` parental rights). |
| **`RelSpouse`** / **`RelCivilPartner`** | `stage:married` / `stage:civil_union` / `stage:separated` | `monogamous` / `open` / `poly_primary` | `true` | **Yes (`<= 1` active)** | Full marital finances (4 modes), `marital_start_nw_usd`, optional `prenup`, `-0.60/mo` buffer when `Strain < 35 && !has_active_affair`. | Full statutory spousal inheritance, forced-heirship floor (`Pflichtteil`), alimony (`>2.5x` income gap), and `VisaSpouseFamily` (`v0.14.1`). |
| **`RelExPartner`** / **`RelExSpouse`** | `stage:broken_up` / `stage:divorced` | — | `true` | Former | `0` shared housing; preserves co-parenting (`RelChild`) and active `child_support` / `alimony` contracts cleanly. | Retained permanently when co-parenting or post-divorce; childless flings prune after `6m` idle. |

### 1.3 Hard Graph Invariants & Country Cohabitation Rules

1. **Zero-Bigamy Invariant (`ValidateNoBigamyInvariant`):**
   - A living `KindPerson` may hold **at most ONE active living edge** across the union of `RelSpouse` and `RelCivilPartner` (`v0.13.1`).
   - Enforced unconditionally inside `marryHandler.Plan` and `enterCivilUnionHandler.Plan` (`ActionStatusBlocked`, `modern.err.already_married`). Consensual polyamory and secret affairs NEVER create a second `RelSpouse` or `RelCivilPartner` edge.
2. **Single Active Romantic Edge Per Pair (`ValidateSingleRomanticEdgePerPair`):**
   - For any unordered pair `(A, B)`, at most **1** edge among `{RelFling, RelPartner, RelSpouse, RelCivilPartner}` may exist at any tick. Upgrades (`RelFling -> RelPartner -> RelSpouse`) mutate or replace the existing edge atomically while carrying forward `Meta["chemistry"]`, `Meta["compatibility"]`, `Meta["strain"]`, and `Meta["stage_since"]`.
3. **O(1) Graph Entity Caps (`social.System` Quarterly Pruning):**
   - `<= 3` active `RelFling` edges (`stage:casual`, pruned deterministically after `6m` without encounter unless sharing a `RelChild` or active pregnancy).
   - `<= 3` concurrent committed partners (`RelSpouse`/`RelCivilPartner` + `RelPartner` at `steady_nonmarital`/`cohabiting_common_law`/`exclusive`/`cohabiting`/`engaged`).
   - `<= 1` ongoing `affair_secret` relationship at a time (prevents UI bloat and double-life math degeneration).
4. **Cross-Country Non-Marital Cohabitation & Stigma Norms (`GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC.md` + `RELIGION_BELIEF_SPEC.md`):**
   - **`Band 4–5` / Secular & Nordic/Western/LatAm/Post-Soviet Norms:** `stage:cohabiting_common_law` (*гражданский брак*) carries `0.00/mo` social stress; in `SWE`/`FRA`/`NOR`/`CAN`/`AUS`/`NLD`, `>= 24m` cohabitation tags `common_law_recognized` (surfaces cohabitation breakup property-settlement fairness prompt on split if `Joint Pool` was active).
   - **Conservative East Asian & High-Religiosity Norms (`JPN`, `KOR`, `Band 2` + `observant`/`devout` parents):** Living cohabitation (`cohabiting_common_law`) triggers a one-time parental opinion check (`-6` Trust with `observant`/`devout` `RelParent`) and adds `+15%` social pressure toward marriage if unplanned pregnancy occurs.
   - **Restrictive Morality / KUHP 2026 Regimes (`IDN` KUHP extramarital cohabitation on family complaint; `Band 1` `CP`/`CC` states):** `stage:cohabiting_common_law` and non-marital `affair_secret` default to `discreet_mode = true` (`+0.35..+0.45/mo` discretion load, `0.00%` passive legal exposure while discreet). Opting out of `discreet_mode` surfaces the exact telegraphed `identity_expression_citation` / `identity_police_investigation_warning` safe exit protocol (`GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC.md` §4.3).

---

## 2. Secret Lovers & Active Infidelity (`CmdStartAffair`)

### 2.1 Initiation & Mutual Acceptance (`CmdStartAffair`)

- **Command:** `CmdStartAffair` (`start_affair`), target `TargetID kernel.EntityID`, optional `InitialStance string` (`"casual" | "steady_secret"`).
- **Pre-Conditions (`Plan()`):**
  - Protagonist `Age >= 18`, not `Incarcerated`.
  - Protagonist currently holds an active **monogamous** primary union (`RelSpouse`, `RelCivilPartner`, `stage:exclusive`, `stage:cohabiting`, `stage:cohabiting_common_law`, or `stage:steady_nonmarital` where `rel_mode == "monogamous"`). If primary union is already `rel_mode:open` or `rel_mode:poly_primary`, `Plan()` rejects with `ActionStatusBlocked` pointing to open dating/poly commands instead.
  - Protagonist has **`0`** currently active `affair_secret` edges (hard cap `1` active secret affair) and is outside any `24m` post-confession cooldown lock (`ActionCooldowns["start_affair"]`).
  - `TargetID` is a living adult (`Age >= 18`), non-blood-relative, orientation/gender-compatible, currently in `RelFling`, `RelAcquaintance`, `RelFriend`, `RelColleague`, `RelBoss`, or `RelAppMatch`, and NOT already the primary spouse/partner.
- **Target Mutual Acceptance Odds (`ComputeLogOdds`, clamped `[0.06, 0.85]`):**
  - Base `p0 = 0.28` (`logit = -0.944`).
  - **Factors (`OddsFactorDTO`):**
    - Compatibility (`(Compat - 50) * 0.028`) & `CharismaOddsBias` (`* 4.5`).
    - Target traits: `risk_taker` (`+0.45`), `calculating` (`+0.30`), `loyal` (`-1.25`), `empathetic` (`-0.45`), `cautious` (`-0.55`).
    - Target `Religiosity`: `observant` (`-0.65`), `devout` (`-1.35`).
    - Target single vs partnered: target already partnered (`-0.40`).
    - Actor married disclosure friction: `-0.55` if actor is `RelSpouse` and target holds `loyal`/`empathetic`.

### 2.2 Double-Life Bandwidth, Stress & Economic Load

While an edge tagged `rel_mode:affair_secret` is active on `ActiveActorID`:
1. **Bandwidth Cost (`household.System.computeBandwidth`):** **`+10 BW`** (`+12 BW` if actor is `RelSpouse` or `stage:cohabiting*` — alibis, hidden scheduling, dual communication).
2. **Ambient Stress Load (`modern.OngoingStressLoad`):** **`+4.5`** ambient stress (`+6.5` if actor holds trait `loyal` or `empathetic` — cognitive guilt load).
3. **Resilience Buffer Penalty:** Immediately suspends the `-10%` `SupportivePartner` stressor attenuation and `-0.25/mo` main-effect drain on the betrayed primary union (`STRESS_RELIEF_AND_JOY_SPEC.md` §3.1) until the affair ends or resolves cleanly.
4. **Covert Upkeep (`payMonthlyUpkeep`):** **`0.06x`** city median monthly wage transferred `ActorID -> HouseholdPoolID` (`reason: "social:affair_cover"`, hotel/travel/gift cover).

### 2.3 Calibrated Monthly Discovery & Secrecy Hazard (`ComputeLogOdds` + `AnnualToTickHazard`)

Every monthly tick (`social.System`), an active `affair_secret` evaluates discovery using **`ComputeLogOdds`** on annualized discovery rate (`p0_yr = 0.24`, clamped annualized `[0.06, 0.95]`) converted via `AnnualToTickHazard(pAnnual, TicksPerYear)` (yielding monthly hazard `[0.005, 0.22]`):

| Discovery Risk Factor | Domain Condition | Annualized Logit Beta ($\beta_i$) | Narrative / Empirical Basis |
| :--- | :--- | :---: | :--- |
| **Actor Discretion Traits** | `cautious` or `calculating` | **`-0.45`** | Careful compartmentalization & operational security. |
| **Actor Reckless Traits** | `risk_taker` or `gregarious` | **`+0.35`** | Impulsive scheduling, bragging, lower digital hygiene. |
| **Betrayed Partner Alertness** | Primary partner has `curious` or `calculating` | **`+0.30`** | Notices schedule gaps, receipts, and behavioral shifts. |
| **Lover Volatility** | Affair lover has `high_strung` or `ambitious` | **`+0.25`** | Pressure for visibility or emotional slips. |
| **City Size & Density** | `City.Population < 250,000` | **`+0.55`** | Small-town visibility & overlapping social circles. |
| **Megacity Anonymity** | `City.Population >= 3,000,000` | **`-0.35`** | Urban anonymity reduces accidental sightings. |
| **Workplace / Mutual Circle** | Lover is `RelColleague`, `RelBoss`, `RelProtege`, or `origin:mutual` | **`+0.50`** | Shared colleagues, office events, and mutual friends leak fast. |
| **Burnout & Stress Sloppiness** | `EffectiveStress >= 65` (`>= 85`) OR `BWUsed > BWCap` | **`+0.45`** (`+0.75` if `>=85`) | Exhausted actors leave unlocked messages and miss alibis. |
| **Primary Relationship Strain** | Primary union `Strain >= 45` | **`+0.30`** | Existing marital conflict heightens mutual suspicion. |
| **Lifestyle Privacy vs Joint Pool** | `Comfortable` / `Luxury` (`-0.25` / `-0.45`), **OR** `Joint Pool` finance (`+0.45`) | **`-0.25..-0.45`** / **`+0.45`** | Separate funds buy privacy; `Joint Pool` exposes anomalous bank charges. |
| **Public / Civic Scrutiny (`v0.17.2`)** | `Reputation >= 60` OR `CivicOfficeRung >= 1` | **`+0.60`** | Media scrutiny, political opposition research, and public visibility. |
| **Unplanned Affair Pregnancy** | Affair lover currently pregnant with actor's child (`Month >= 3`) | **`+1.25`** | Escalating logistical/financial impossibility of long-term concealment. |

### 2.4 Interactive Confrontation Interrupt (`affair_discovery_confrontation`)

When the monthly discovery roll hits (or when the player initiates a pre-emptive confession via `CmdRomanceAction{kind:"end_affair"}`), `social.System` enqueues blocking interrupt `affair_discovery_confrontation` (`TargetID = PrimaryPartnerID`, `SecondaryTargetID = LoverID`):

| Choice ID | Label (EN / RU) | Cost | Mechanics, `ComputeLogOdds` & Fallout |
| :--- | :--- | :---: | :--- |
| **`confess_apologize`** | `Confess & Seek Forgiveness` / `Признаться и просить прощения` | `$0` *(always free)* | Immediately ends `affair_secret` (lover -> `RelExPartner`, `Trust 15`). Primary union: `Trust -28`, `Romance -20`, `Strain +28`, sets `betrayal_scar` (`24m`, trust cap `75`). Evaluates partner stay check (`ComputeLogOdds` `p0=0.45`: `loyal/empathetic +0.55`, `married/children +0.45`, `observant/devout -0.50`, `Strain>=60 -0.60`). **Stay:** enters `v0.12.1` Active Dispute / Counseling repair (`+14` acute Stress, `L_0=+10, H=3m`). **Reject:** triggers breakup or `Contested` divorce (`-6 Rep`). |
| **`deny_cover_up`** | `Deny & Cover Up` / `Отрицать и скрывать` | `$0` | Evaluates credibility roll (`ComputeLogOdds` `p0=0.35`: `CHA +0.06*(CHA-10)`, `calculating +0.45`, `Joint Pool -0.55`, `Reputation>=60 -0.40`). **Success:** affair remains active (`Strain +12`, `Stress +6`, adds `+0.50` permanent discovery logit tag `suspicion_active`). **Failure (Caught Lying):** `Trust -42`, `Romance -35`, `Strain +40`, `0%` immediate stay -> forced breakup or `Contested` fault divorce (`-8 Rep`, `Stress +24`). |
| **`end_affair_repair`** | `Cut Off Lover & Commit to Counseling` / `Порвать связь и пойти на терапию` | `0.25x` wage *(or `$0` if broke)* | Available when confessing early or agreeing unconditionally to counseling: ends affair immediately, `Trust -20`, `Strain +18`, locks out `CmdStartAffair` for `24m`, auto-enrolls `3m` `Couples Counseling` (`v0.12.1` `-24 Strain` trajectory), highest retention rate (`+0.40` stay logit). |
| **`leave_for_lover`** | `Leave Partner for Lover` / `Уйти к любовнику(це)` | `$0` *(divorce fees via estate if married)* | Ends primary union immediately (`RelExSpouse` + `CmdDivorce{Mode:"contested"}` if married, applying marital-gain split + alimony + custody; or `RelExPartner` if unmarried). Promotes affair lover from `affair_secret` to open `RelPartner` (`stage:steady_nonmarital` or `stage:dating`) carrying `Strain +15` and `trust_fragility` (`cap 80` for `24m`). Actor suffers `-10 Rep` (`-6` if unmarried) and `+18 Stress`. |

### 2.5 Workplace HR & `v0.17.2` Civic Scandal Fallout

- **Workplace Romance Exposure (`RelBoss` / `RelProtege` / `RelColleague`):** If exposed affair involves a direct supervisor (`RelBoss`) or subordinate (`RelProtege`), `career.System` applies `-12 Reputation` (`-6` for `RelColleague`), `-15` `career.Performance`, and logs a HR disciplinary warning (`-10%` promotion odds for `12m`).
- **Civic Officeholder Scandal (`civic_affair_scandal` — `v0.17.2` Hook into `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md` §4.2):**
  - Triggers automatically upon affair exposure whenever `CivicOfficeRung >= 1` OR `Reputation >= 60`:
  - **Competitive Democracies (`CPARM`, `CPRES`):** `-15` to `-25 Reputation`, `-0.45` election/polling log-odds penalty for `24m`. Enqueues `civic_affair_scandal` interrupt (`Hold Press Apology & Keep Seat` -> retain office with `-0.55` primary/coalition support, vs `Resign Civic Office` -> `-10` smaller Rep drop, exits office cleanly without trial).
  - **Dominant-Party / Cadre / Appointive (`MDP`, `OPB`, `MJA`):** Reprimand & party/patronage review (`-14 Rep`, jeopardizes `Reputation >= 55` appointive threshold).
  - **Clean Separation of Scandal vs Crime:** Consensual adult infidelity NEVER creates a false white-collar felony `PendingCase` in `UL`/`ME`/`CU` states; only explicit statutory adultery-criminalizing contexts (`IDN` KUHP family-complaint / `CC` Sharia states when `!discreet_mode`) route safely through `GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC.md` §4.3's telegraphed `identity_police_investigation_warning` escape protocol.

---

## 3. Consensual Open Relationships & Polyamory

### 3.1 Consent Negotiation (`CmdProposeOpenRelationship`, `CmdAddPolyPartner`, `CmdCloseRelationship`)

Consensual Non-Monogamy (CNM) requires **explicit mutual agreement** recorded via `rel_mode:open` (emotionally primary partnership permitting outside casual `RelFling`s) or `rel_mode:poly_primary` / `rel_mode:poly_partner` (up to `3` concurrent committed partners).

1. **`CmdProposeOpenRelationship{TargetID, RequestedMode: "open" | "polyamorous"}` (`12m` per-target cooldown, `0` cash, `2 BW`):**
   - Eligible when `TargetID` is `RelSpouse`, `RelCivilPartner`, or `RelPartner` (`stage:exclusive`, `stage:cohabiting`, `stage:cohabiting_common_law`, or `stage:steady_nonmarital`).
   - **Partner Consent Roll (`ComputeLogOdds`, clamped `[0.03, 0.88]`):**
     - Base `p0`: `0.22` (`"open"`), `0.16` (`"polyamorous"`).
     - Partner traits: `curious` (`+0.55`), `risk_taker` (`+0.45`), `gregarious` (`+0.35`), `content` (`-0.25`), `cautious` (`-0.65`), `loyal` (`-0.85`).
     - `RomanticOrientation`: `biromantic` (`+0.35`, per [Haupert et al. 2017](https://doi.org/10.1080/0092623X.2016.1178675)).
     - `Trust` & `CharismaOddsBias`: `Trust >= 70` (`+0.35`), `Trust < 45` (`-0.70`), `CharismaOddsBias * 4.0`.
     - **Religiosity (`RELIGION_BELIEF_SPEC.md`):** Partner `secular` (`+0.25`), `cultural` (`0.00`), `observant` (`-0.95`), `devout` (`-1.85`).
     - **Strain & Betrayal Guardrail:** `Strain >= 45` (`-0.80`), `betrayal_scar` (`-1.20`) — proposing non-monogamy to patch a failing relationship is overwhelmingly rejected.
     - **Host Cultural Norm (`SocialAcceptanceBand`):** `Band 5` (`+0.30`), `Band 4` (`+0.10`), `Band 3` (`-0.25`), `Band 2` (`-0.75`), `Band 1` (`-1.35`).
   - **On Acceptance:** Sets `rel_mode:open` or `rel_mode:poly_primary` on the existing edge, sets `Meta["poly_comfort"]` (`50..90` proportional to acceptance margin), logs Chronicle entry.
   - **On Rejection:** `-4 Trust`, `+8 Strain` (`-12 Trust`, `+16 Strain` if `observant`/`devout` or `Strain >= 45`); `12m` cooldown.
2. **`CmdAddPolyPartner{TargetID, TargetStage}` (`1m`):**
   - Requires actor's existing committed union(s) to hold `rel_mode:poly_primary` (or actor has `<= 2` committed partners and proposes polyamorous structure to both new target AND existing committed partner(s)).
   - Hard cap: `<= 3` total concurrent committed partners. Runs target consent check + existing primary partner `poly_comfort` boundary check (`+0.40` if `Compat` with polycule structure is high, `-0.75` if existing partner has `Strain >= 35`).
3. **`CmdCloseRelationship{}`:**
   - Returns primary partnership to `rel_mode:monogamous`. If additional `poly_partner`s or `RelFling`s exist, `Plan()` requires either cleanly ending secondary edges first (`CmdRomanceAction{kind:"breakup"}`) or surfacing an explicit choice in `Preview()`.

### 3.2 Multi-Partner Bandwidth, Jealousy & Strain Equilibrium

- **Bandwidth Scaling (`household.System.computeBandwidth`):**
  - Partner #1: **`0` extra `BW`** (covered inside baseline/Partner circle, preserving `v0.10.2` equilibrium).
  - Partner #2 (`stage:steady_nonmarital` / `stage:cohabiting_common_law`): **`+8 BW`** (`+0.04x` city median monthly wage shared activity upkeep).
  - Partner #3: **`+8 BW`** (`+0.04x` wage upkeep).
  - Active `open` casual dating (`RelFling >= 1` or `DatingProfile.Active` while open): **`+4 BW`**.
  - Holding 3 committed partners + Full-Time Job (`45`) + `FocusGrindCareer` (`25`) reaches `101+ BW`, creating realistic time-budget boundaries!
- **Jealousy & Equity `Strain` Mechanics (`social.System` Monthly):**
  - Each partner independently tracks `Trust`, `Romance`, `Strain`, `Meta["last_quality_tick"]`, and `Meta["poly_comfort"]`.
  - **Attention Disparity Check:** If `count(committedPartners) >= 2`, compute `maxLastTick - partner.last_quality_tick`. If any partner goes `>= 4` months without `Date Night`, `Shared Trip`, or VIP Pin while another partner received recent attention (or has `Meta["poly_comfort"] < 55`), that partner accrues `Strain += 2.2/mo` (x`1.4` if `poly_comfort < 50`).
  - **Jealousy Check-In Interrupt (`poly_jealousy_checkin`):** Fires when any poly partner crosses `Strain >= 45`:
    1. **`Schedule Dedicated Quality Time`** (`0.06x` wage or `$0` at-home evening, `+4 BW` this tick): `-12 Strain`, `+6 Romance`, refreshes `last_quality_tick`.
    2. **`Joint Poly Check-In & Reassurance`** (`$0`, `2 BW`): `ComputeLogOdds` (`CHA`, `empathetic`, `Trust`) -> `-8 Strain`, `+5 Trust` (`+4 Strain` on awkward failure).
    3. **`De-Escalate / Transition to Exclusive`** (`$0`): Resolves by ending secondary poly partner (`RelExPartner`) or breaking up with the strained partner (`-10 Strain` / `+12 Stress`).
- **Non-Stacking Resilience Cap (`STRESS_RELIEF_AND_JOY_SPEC.md`):**
  - Supportive partner stress buffering NEVER multiplies per partner (`-10%` primary buffer + at most `+4%` secondary polycule support if all partners `Trust >= 70 && Strain < 30`, strictly bounded inside the global `BufferMult >= 0.65` and `MainEffectDrain <= 1.00/mo` ceilings!).

### 3.3 Legal Single-Marriage Constraint & Host-Country Legal/Social Friction

- Even in `Band 5` (`ME`) nations, `RelSpouse`/`RelCivilPartner` remains strictly `<= 1` legal partner. Unmarried poly partners (`stage:steady_nonmarital` / `stage:cohabiting_common_law`) never automatically split a `RelSpouse`'s statutory forced-heirship estate (`v0.13.3`) or qualify for `VisaSpouseFamily` (`v0.14.1`).
- **Host Country Friction (`GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC.md` §2.5):**
  - `Band 5` (`GAI >= 7.5`): `0.00/mo` social stress; full social expression.
  - `Band 4`: `+0.10/mo` (`0.00/mo` in metros `Pop >= 1M`).
  - `Band 3`: `+0.35/mo` open stress; optional `discreet_mode`.
  - `Band 1–2` or `PublicExpressionRestricted`: Auto-enables `discreet_mode = true` (`+0.45/mo` concealment stress, `0.00%` legal risk while discreet). Public exposure when `discreet_mode == false` carries `6%/yr` administrative/morality citation risk (`identity_expression_citation` / `identity_police_investigation_warning` safe exit protocol).

---

## 4. Accidental / Unplanned Pregnancy from Casual Encounters

### 4.1 Empirically Calibrated Contraception Stances & Conception Matrix

Players configure personal contraception via **`CmdSetContraception{Stance}`** (`"none" | "barrier_pill" | "larc"`, `$0` / `0 BW` for `"none"`, `0.01x` median monthly wage/mo for `"barrier_pill"` [waived under `UTF`, `0.5x` under `USI`], `0.15x * max(0.25, OOPShare)` one-time 36-month setup for `"larc"`).

Every natural encounter (`CmdFlingEncounter`) and ongoing fertile non-TTC relationship (`RelFling`, `stage:casual`, `stage:dating`, `stage:steady_nonmarital`, `stage:cohabiting_common_law`, `affair_secret`) evaluates unplanned conception strictly using **Wilcox et al. (2001)** single-act odds (`3.50%` at `18–29`), **ACOG/ASRM** age fecundability, and **Guttmacher / CDC NSFG / Trussell (2011) / WHO** typical-use contraceptive failure rates (`None = 85%/yr`, `Barrier/Pill = 12%/yr` blended `7%–9%` pill / `13%–18%` condom, `LARC = 0.8%/yr` IUD/implant):

| Gestational Parent Age | Age Factor $f_{\text{age}}$ | `none` (`85%/yr`) Per-Encounter / Monthly | `barrier_pill` (`12%/yr` Typical) Per-Encounter / Monthly | `larc` (`0.8%/yr` Typical) Per-Encounter / Monthly |
| :---: | :---: | :---: | :---: | :---: |
| **`18–29`** *(peak)* | `1.000` | **`3.50%`** / **`22.00%`** | **`0.49%`** / **`1.06%`** | **`0.033%`** / **`0.067%`** |
| **`30–34`** | `0.773` | **`2.70%`** / **`17.00%`** | **`0.38%`** / **`0.82%`** | **`0.025%`** / **`0.052%`** |
| **`35–39`** | `0.500` | **`1.75%`** / **`11.00%`** | **`0.25%`** / **`0.53%`** | **`0.016%`** / **`0.034%`** |
| **`40–44`** | `0.227` | **`0.80%`** / **`5.00%`** | **`0.11%`** / **`0.24%`** | **`0.007%`** / **`0.015%`** |
| **`45–48`** | `0.045` | **`0.16%`** / **`1.00%`** | **`0.02%`** / **`0.05%`** | **`0.002%`** / **`0.003%`** |
| **`>= 49`** *(or sterile)* | `0.000` | **`0.00%`** / **`0.00%`** | **`0.00%`** / **`0.00%`** | **`0.000%`** / **`0.000%`** |

- **Stress & Health Modifier (ACOG Alignment):** If gestational parent has `Health < 50` OR `EffectiveStress >= 80`, multiply raw conception odds by `0.65` (`-35%` fecundability drag).
- **NPC Partner Contraception Sampling (`none` vs `barrier_pill` vs `larc`):** When protagonist is `BioSexMale` in a casual encounter with an NPC, effective encounter stance uses the **safer** of actor's `"barrier_pill"`/`"none"` and NPC's sampled stance (NPC defaults to `barrier_pill` `72%`, `larc` `16%`, `none` `12%` in `Band 4–5` / urban metros; weighted by country contraceptive prevalence; overridden when actor explicitly chooses `"none"` on `CmdFlingEncounter{UseProtection: false}` -> forces unprotected `none` risk unless NPC holds `larc`).
- **Clinical Confirmation Beat:** Conception sets `PregnancyMonthsLeft = 9`, `PregnancyPartnerID = otherParentID`, `PregnancyConfirmed = false` immediately (silent in Month 1 so pregnancy cannot stack!), and flips `PregnancyConfirmed = true` at `Month +1` (~5–6 weeks gestation) firing `casual_pregnancy_crossroads`.

### 4.2 Strict Enforcement of `v0.13.2` `BioSexFemale` Concurrency Lock & `3m` Postpartum Cooldown

All conception pathways (`v0.12.2` `CmdFlingEncounter`, monthly casual/affair/non-marital checks, AND `v0.13.2` `TryingToConceive` / `IVF`) MUST pass one shared pure domain guard **`modern.CanConceive(gestPC, otherPC, currentTick)`**:

1. **Biological Compatibility Gate:** Exactly one party has `BiologicalSex == BioSexFemale` (not post-sterilizing `TransitionMedical`/`FertilityPreserved`-only) and one has `BiologicalSex == BioSexMale` (not post-sterilizing surgical transition); both alive; both `AgeYears >= 18`; gestational parent `AgeYears <= 48`.
2. **Strict Max-1 Active Pregnancy Lock:** `gestPC.PregnancyMonthsLeft == 0` (**ZERO stacked pregnancies** across spouses, poly partners, secret lovers, and casual flings).
3. **`3m` Postpartum Cooldown:** `currentTick >= gestPC.PostpartumCooldownUntilTick` (set to `BirthTick + 3` upon every live birth).
4. **Asymmetric Multi-Partner Rule:**
   - If the **active actor is `BioSexFemale`** and already pregnant (or within `3m` postpartum), **every** encounter across spouse, poly partners, affair lovers, and casual flings has **`0.00%`** conception chance.
   - If the **active actor is `BioSexMale`** with multiple partners (e.g., a pregnant spouse + a non-pregnant casual lover), the spouse is locked at `0.00%`, while the non-pregnant casual lover independently checks **her own** `PregnancyMonthsLeft == 0 && PostpartumCooldownUntilTick <= currentTick`!
5. **Rare Single-Conception Twin Roll (`PregnancyFetusCount = 2`):** Evaluated strictly once at initial conception (`1.4%` gestational age `< 35`, `2.1%` ages `35–42`, `1.2%` `43+`). Never modifies pregnancy count mid-gestation.

---

## 5. Post-Pregnancy Marriage Proposal & Escalation Crossroads (`casual_pregnancy_crossroads`)

Upon `Month +1` confirmation (`PregnancyConfirmed: false -> true`) of an unplanned pregnancy with a `RelFling` (`stage:casual`), `stage:dating`, `stage:steady_nonmarital`, or `affair_secret` partner, `social.System` enqueues blocking interrupt **`casual_pregnancy_crossroads`** (`TargetID = otherParentID`). *(If either party is currently legally married to someone else, Choice A dynamically presents `Confess/Leave Spouse & Propose` vs `Secret Co-Parenting + Support` vs `Disclose & Mediate`, gating bigamy unconditionally.)*

| Choice ID | Label (EN / RU) | Cost | Eligibility & `ComputeLogOdds` Acceptance | Outcome, `v0.12.1` Conflict Hook & Contracts |
| :--- | :--- | :---: | :--- | :--- |
| **`propose_family_marriage`** | `Propose Marriage & Try to Build a Family` / `Предложить брак и создать семью` | `$0` *(optional `0.15x` move)* | Requires both parties currently unmarried (`!hasLivingSpouseOrCivil`) and host law permitting union (`v0.13.1`). **Acceptance Roll (`ComputeLogOdds`, `p0 = 0.42`, `[0.08, 0.90]`):** `Compat` (`(Compat-50)*0.028`), `Trust` (`(Trust-45)*0.022`), `CharismaOddsBias*4`, partner `Religiosity` (`observant +0.75`, `devout +1.20`), `Band <= 2` (`+0.55`), partner `ambitious` + big wealth gap (`-0.25`), partner `cautious` (`-0.20`). | **If Accepted:** Transitions edge to `RelSpouse` (`stage:married`, tag `origin:mid_pregnancy`, `marital_start_nw_usd` snapshot, `-4` immediate Stress relief). **Early-Friction Hook (`Gibson-Davis et al. 2016`):** If `Compat < 65` or prior stage was `stage:casual`, initializes **`Strain = clamp(55 - Compat*0.45, 22, 44)`** and caps initial `Trust` at **`68`**, triggering **`romance_early_marriage_friction`** inside the first `12–18m` so the couple must actively navigate `v0.12.1` **Active Disputes & Reconciliation** (compromise/counseling vs contested divorce)!<br>**If Declined:** Partner prefers not to rush into marriage -> transitions cleanly into `committed_coparenting` (`+6 Stress`, `+10 Strain`, `-5 Trust`, zero soft-lock). |
| **`committed_coparenting`** | `Commit as Non-Marital Co-Parents` / `Растить ребёнка вместе без брака` | `$0` *(always available if unmarried or poly)* | Requires partner `Trust >= 25` (`p0 = 0.72` acceptance via `ComputeLogOdds`; auto-succeeds for `stage:steady_nonmarital`). | Upgrades `RelFling` -> `RelPartner` (`stage:steady_nonmarital` or `stage:cohabiting_common_law` if player opts to move in), tags child **`custody:joint`** on birth, splits childcare costs cleanly under `Proportional Split`, zero forced marriage stress. |
| **`single_parent_support`** | `Co-Parent Separately + Child Support` / `Воспитывать раздельно (алименты)` | `$0` *(always free)* | Always available (`100%` deterministic). | Ends romantic expectation (`RelExPartner` at `Trust 35–45`), assigns `custody:primary_actor` or `custody:primary_other` (if `BioSexMale` protagonist wants primary custody and other parent consents, else gestational primary), and upon birth at Month 9 creates a binding **`kernel.Contract`** (`Kind: "child_support"`, `Priority: PriorityEssential`, `14%` of non-custodial parent's monthly income per child, `ExpiresAt: birthTick + 216`, `OnDefault: DefaultAccrueArrears` inflicting `-40 CreditScore` & `-10 Rep` at `MissedStreak >= 3`). |

---

## 6. Mandatory Reconciliation Addendum Closing Audit #2 Gaps (`v0.12.1` & `v0.13.2`)

This addendum closes the exact gaps between [`ROADMAP.md`](../architecture/ROADMAP.md) (RTM #15, #63) and [`ROMANCE_AND_SOCIAL_SPEC.md`](./ROMANCE_AND_SOCIAL_SPEC.md) so `v0.12.1`, `v0.12.2`, and `v0.13.2` execute against **one** canonical data contract.

### 6.1 `v0.12.1` Gap 1 — 4th Household Finance Scheme: `Partner-Supported / Dependent`

Extends `SocialProfileComponent.HouseholdFinanceMode` from `3` schemes (`Separate`, `Proportional Split`, `Joint Pool`) to **`4`**:

- **Constant:** `FinanceModePartnerSupported = "partner_supported"` (alongside `FinanceModeSeparate = "separate"`, `FinanceModeProportional = "proportional_split"`, `FinanceModeJointPool = "joint_pool"`).
- **Eligibility & Mutual Consent (`CmdSetHouseholdFinance`):**
  - Requires active `RelSpouse`, `RelCivilPartner`, `stage:cohabiting`, or `stage:cohabiting_common_law`, `Trust >= 55`, and designated `SupporterID` (either protagonist or partner) earning `>= 1.2x` combined household monthly upkeep (or holding `>= 12x` upkeep in liquid cash/investments).
  - When requesting to be supported by an NPC partner (`DependentID == ActiveActorID`), evaluates `ComputeLogOdds` (`p0 = 0.45`): `Trust` (`+0.02*(Trust-55)`), supporter `empathetic`/`loyal` (`+0.55`), supporter `calculating`/`frugal` (`-0.65`), justified need (`EnrolledDegree != ""` OR caring for `Age < 6` child OR `< 12m` unemployed: `+0.65`), voluntary idle opt-out (`-0.45`).
- **Exact 100% SFC Ledger Settlement (`household.System.payMonthlyUpkeep`):**
  1. **Living & Childcare Coverage:** `DependentID`'s monthly `EstimateMonthlyLivingCost` (using `-35%` shared housing when cohabiting) + household share of `child_upkeep` + acute medical co-pays are settled **from `SupporterID` -> `HouseholdPoolID`** via `PayWithAutoFX` (`reason: "household:partner_support"`). `DependentID` is skipped for standard self-paid upkeep while active.
  2. **Discretionary Allowance (`DependentAllowanceFrac` in `[0.0, 0.20]`, default `0.10`):** Monthly transfer **`SupporterID` -> `DependentID`** (`min(SupporterNetIncome * frac, 0.50 * ScaledMedianWage)`, `reason: "household:dependent_allowance"`). Zero money created or destroyed (`VerifyConservation() == nil`).
  3. **Insolvency / Shortfall Guardrail:** If `SupporterID` loses employment and fails `PayWithAutoFX` on `household:partner_support`, `household.System` does **not** loop infinitely: it reverts `HouseholdFinanceMode -> FinanceModeSeparate`, logs Chronicle notice, and opens an active `"finances"` dispute (`Strain +14`).
- **`Strain` & Autonomy Trade-Offs:**
  - **Justified Support** (`EnrolledDegree != ""` OR `Age 0–5` child in custody OR `< 12m` active job search / medical leave): `0.0/mo` strain (`+0.3/mo` if supporter `calculating`).
  - **Voluntary Idle Dependency** (`Employed == false && OwnedBiz == 0 && EnrolledDegree == "" && !hasChildUnder6`): adds **`+2.0 Strain/mo`** (`+3.5/mo` if supporter `frugal`/`ambitious`), caps dependent `LifestyleTier <= Supporter.LifestyleTier`, and applies **`-15%` asset-split weight** in contested non-caregiving divorce (`equitable_distribution` / `common_law`).

### 6.2 `v0.12.1` Gap 2 — Active Disputes & Reconciliation Loop (`CmdResolveDispute`)

Replaces passive crisis popups with a continuous, agency-rich **`ActiveDisputes []DisputeState`** loop inside `SocialProfileComponent` and `romance_active_dispute`:

1. **Canonical Dispute Topics (`DisputeTopic`):** `"finances"`, `"neglect"`, `"values_traits"`, `"parenting"`, `"poly_jealousy"`, `"rushed_marriage"`, `"infidelity_aftermath"`.
2. **Trigger & Escalation (`social.System`):** Whenever any active partner edge has `Strain >= 38` and no open dispute for that partner within `6m`, roll `AnnualToTickHazard(0.35 + (Strain-38)*0.015)` (or trigger immediately on acute infidelity confession, supporter shortfall, or `origin:mid_pregnancy` friction). Severity escalates `1 -> 2 -> 3` every `4m` unresolved (`Strain +3.0/mo`).
3. **Six Interactive Resolution Actions (`CmdResolveDispute{PartnerID, ActionKind}` & `romance_active_dispute` choices):**

| Resolution Action (`ActionKind`) | Cost / BW | Resolution Odds (`ComputeLogOdds`) | Mechanical & Relationship Effects |
| :--- | :---: | :--- | :--- |
| **`talk_it_out`** | `$0` / `2 BW` | `p0 = 0.52` (`Trust`, `CHA`, `empathetic +0.45`, `calculating -0.35`) | **Success:** `-12 Strain`, `+4 Trust`, closes dispute (`Severity 1–2`). **Failure:** `+5 Strain`, `-3 Trust` (escalates next tier). |
| **`compromise`** | `$0` / `2 BW` *(shifts lifestyle/circle/finance setting)* | Deterministic (`100%`) | Guarantees **`-16 Strain`**, **`+6 Trust`**, closes dispute permanently for `12m`; sets player commitment (e.g., raises `Partner` circle to `Normal` or steps `LifestyleTier` to align). `+4` personal Stress. |
| **`apologize`** | `$0` / `0 BW` | `p0 = 0.60` (`+0.30` if `Trust >= 55`; `-0.35` if repeated same topic) | Best for `"neglect"` / `"finances"` / `"infidelity_aftermath"`: `-10 Strain`, `+5 Trust` (`-18 Strain` if paired with gift). |
| **`couples_counseling`** | `0.30x` wage/mo (`3m` clinic, `12m` CD) | Deterministic ([Roddy et al. 2020](https://doi.org/10.1037/ccp0000514) `g=1.12`) | **`-24 Strain`**, **`+8 Trust`**, clears `Severity` escalation, halves breakup/divorce hazard for `12m`, restores `SupportivePartner` buffer once `Strain < 40`. |
| **`trial_separation`** | `$0` (restores solo rent) | Deterministic (`100%`) | Moves union to `stage:separated` (`6m–12m` window), halts marital-gain accrual, freezes dispute escalation (`+0.80/mo` solo stress), opens `Reconcile` vs `CmdDivorce` / `Break Up`. |
| **`ultimatum_or_escalate`** | `$0` | `p0 = 0.40` (weighted by partner attachment vs `Strain`) | **Success:** partner yields (`-8 Strain`, `-6 Trust`). **Failure:** immediate partner breakup (`RelExPartner`) or `Contested` divorce (`RelExSpouse`, `+22 Stress`). |

### 6.3 `v0.13.2` Gap 3 — Unified Pregnancy Concurrency Lock, Gestation `BW`/Stress & Prenatal Prep

Shared identically by `v0.12.2` casual/non-marital pregnancy and `v0.13.2` planned TTC / IVF / Surrogacy:

1. **Unified Fields on `modern.PersonComponent`:**
   - `TryingToConceive bool`, `ContraceptionStance string` (`"none" | "barrier_pill" | "larc"`), `ContraceptionExpiresTick kernel.Tick`
   - `PregnancyMonthsLeft int` (`0` = none, `1..9` active; hard max `1` active pregnancy per `BioSexFemale`), `PregnancyPartnerID kernel.EntityID`, `PregnancyFetusCount int` (`1` or rare `2` twin roll at initial conception only), `PregnancyConfirmed bool` (`false` in Month 1, flips `true` at Month 2 / `PregnancyMonthsLeft == 8`), `PrenatalPrepTier string` (`"none" | "standard" | "comprehensive"`), `PostpartumCooldownUntilTick kernel.Tick` (`BirthTick + 3`), `ParentalLeaveUntilTick kernel.Tick`.
2. **Progressive Trimester `BW` & Ambient Stress Load (`household.System` & `health.System`):**
   - **T1 (`PregnancyMonthsLeft` `9..7`):** `+4 BW` (`+5` twins), `+2.5` ambient stress.
   - **T2 (`PregnancyMonthsLeft` `6..4`):** `+6 BW` (`+8` twins), `+3.5` ambient stress; unlocks `CmdFamilyPlan{kind:"prenatal_prep"}` (`"standard"` `0.25x` wage or `"comprehensive"` `0.60x` wage scaled by healthcare `OOPShare`, cutting delivery complication risk & birth acute stress by `-45%`, plus age `35+` prenatal screening).
   - **T3 (`PregnancyMonthsLeft` `3..1`):** `+10 BW` (`+14` twins), `+5.5` ambient stress, `-5%` onsite efficiency unless on leave; at `PregnancyMonthsLeft == 0`, executes delivery (`1` or `2` `RelChild` entities linked to **both** legal/biological parents, hospital fee scaled by `HealthcareRegime`/`OOPShare`, sets `PostpartumCooldownUntilTick = tick + 3`, activates statutory Maternity/Paternity Leave preserving career rung & tenure!).

---

## 7. Go `omitempty` Schema, Commands, Storylets, EN/RU Locale & CI Tests

### 7.1 Additive Kernel & Pure Domain Go Schema

#### A. Additive Kernel Extensions (Zero Breaking Changes)

```go
// internal/kernel/graph.go (additive relation constant):
const (
	RelFling = "fling" // symmetric casual/temporary intimate or affair edge
)

// internal/kernel/state.go (additive omitempty fields on PendingInterrupt):
type PendingInterrupt struct {
	// ... existing fields ...
	TargetID          EntityID `json:"target_id,omitempty"`           // primary NPC bound to storylet
	SecondaryTargetID EntityID `json:"secondary_target_id,omitempty"` // e.g. affair lover in confrontation interrupt
}
```

#### B. Pure Domain Schema (`internal/domain/modern/relationships_v122.go`)

Imports **only** `internal/kernel` (preserving `AGENTS.md` acyclic DAG):

```go
package modern

import "worldline/internal/kernel"

// Closed relationship mode constants stored in Relation.Tags as "rel_mode:<mode>".
const (
	RelModeMonogamous   = "monogamous"
	RelModeOpen         = "open"
	RelModePolyPrimary  = "poly_primary"
	RelModePolyPartner  = "poly_partner"
	RelModeAffairSecret = "affair_secret"
)

// Closed relationship stages added in v0.12.2 (stored in Relation.Tags as "stage:<stage>").
const (
	StageCasual             = "casual"
	StageSteadyNonMarital   = "steady_nonmarital"
	StageCohabitingCommon   = "cohabiting_common_law"
)

// Closed 4 Household Finance schemes (reconciled v0.12.1 + v0.12.2).
const (
	FinanceModeSeparate         = "separate"
	FinanceModeProportional     = "proportional_split"
	FinanceModeJointPool        = "joint_pool"
	FinanceModePartnerSupported = "partner_supported" // Audit #2 4th scheme
)

// Closed contraception stances (v0.12.2 + v0.13.2).
const (
	ContraceptionNone        = "none"
	ContraceptionBarrierPill = "barrier_pill"
	ContraceptionLARC        = "larc"
)

// DisputeState tracks one active relationship dispute for v0.12.1 reconciliation loop.
type DisputeState struct {
	ID                string          `json:"id"`
	PartnerID         kernel.EntityID `json:"partner_id"`
	Topic             string          `json:"topic"` // finances, neglect, values_traits, parenting, poly_jealousy, rushed_marriage, infidelity_aftermath
	Severity          int             `json:"severity"` // 1..3
	CreatedTick       kernel.Tick     `json:"created_tick"`
	LastEscalatedTick kernel.Tick     `json:"last_escalated_tick,omitempty"`
}

// Additive omitempty fields on PersonComponent (internal/domain/modern/components.go):
// BiologicalSex              string          `json:"biological_sex,omitempty"`
// GenderIdentity             string          `json:"gender_identity,omitempty"`
// RomanticOrientation        string          `json:"romantic_orientation,omitempty"`
// TryingToConceive           bool            `json:"trying_to_conceive,omitempty"`
// ContraceptionStance        string          `json:"contraception_stance,omitempty"`
// ContraceptionExpiresTick   kernel.Tick     `json:"contraception_expires_tick,omitempty"`
// PregnancyMonthsLeft        int             `json:"pregnancy_months_left,omitempty"`
// PregnancyPartnerID         kernel.EntityID `json:"pregnancy_partner_id,omitempty"`
// PregnancyFetusCount        int             `json:"pregnancy_fetus_count,omitempty"`
// PregnancyConfirmed         bool            `json:"pregnancy_confirmed,omitempty"`
// PrenatalPrepTier           string          `json:"prenatal_prep_tier,omitempty"`
// PostpartumCooldownUntilTick kernel.Tick    `json:"postpartum_cooldown_until_tick,omitempty"`
// ParentalLeaveUntilTick     kernel.Tick     `json:"parental_leave_until_tick,omitempty"`

// Additive omitempty fields on SocialProfileComponent (CompSocial = "modern:social"):
// HouseholdFinanceMode   string          `json:"household_finance_mode,omitempty"`
// FinanceSupporterID     kernel.EntityID `json:"finance_supporter_id,omitempty"`
// DependentAllowanceFrac float64         `json:"dependent_allowance_frac,omitempty"`
// ActiveDisputes         []DisputeState  `json:"active_disputes,omitempty"`
// ActionCooldowns        map[string]kernel.Tick `json:"action_cooldowns,omitempty"`

// Pure deterministic domain guards & probability kernels (zero side-effects):
// func CanConceive(gestPC, otherPC PersonComponent, gestAlive, otherAlive bool, currentTick kernel.Tick) (bool, string)
// func CasualEncounterConceptionProb(ageYears int, stance string, health, stress float64) float64
// func MonthlyUnplannedConceptionProb(ageYears int, stance string, health, stress float64) float64
// func ValidateNoBigamyInvariant(ws *kernel.WorldState, actorID kernel.EntityID) error
// func ValidateSingleRomanticEdgePerPair(ws *kernel.WorldState, a, b kernel.EntityID) error
```

### 7.2 Two-Phase `Plan()`/`Execute()` Commands & Actions Hub Registration

All commands reside in `internal/sim/commands_social.go`, enforce cooldowns and gating via `*ActionBlockedError`, execute strictly read-only in `Plan()`, mutate deterministically in `Execute()`, and register under `ActionCategoryID = "people"` in `internal/sim/queries_actions.go` (`[/]` Actions Hub):

| Command Name | Payload Fields (`json`) | Cooldown & Pre-Check | `OddsBreakdownDTO` / Deterministic | Primary `Execute()` Mutations & SFC |
| :--- | :--- | :--- | :--- | :--- |
| **`CmdStartAffair`** (`start_affair`) | `TargetID`, `InitialStance` | `24m` post-confession lock; active monogamous union; `0` active affairs | `ComputeLogOdds` acceptance (`p0 = 0.28`) | Creates `RelFling` (`rel_mode:affair_secret`); sets `has_active_affair` on primary union; `+10 BW` / `+4.5` ambient load. |
| **`CmdFlingEncounter`** (`fling_encounter`) | `TargetID`, `UseProtection` | `1m` per-target; target is `RelFling` / `stage:casual` / `affair_secret` | Deterministic intimacy + hidden `SplitRNG` conception roll | `0.03x` wage date spend (`PayWithAutoFX`); `+5 Romance, -2 Stress`; calls `CanConceive` + `CasualEncounterConceptionProb` (`0%` if `PregnancyMonthsLeft > 0` or postpartum cooldown!). |
| **`CmdProposeOpenRelationship`** (`propose_open_rel`) | `TargetID`, `RequestedMode` | `12m` per-target; primary partner `Trust`/`Strain` check | `ComputeLogOdds` consent (`p0 = 0.22 / 0.16`) | Sets `rel_mode:open` or `rel_mode:poly_primary`; computes `Meta["poly_comfort"]`. |
| **`CmdAddPolyPartner`** (`add_poly_partner`) | `TargetID`, `TargetStage` | `< 3` committed partners; active `poly_primary` | `ComputeLogOdds` target + polycule check | Upgrades edge to `RelPartner` (`stage:steady_nonmarital` / `cohabiting_common_law`, `rel_mode:poly_partner`). |
| **`CmdCloseRelationship`** (`close_relationship`) | `TargetID` | Requires `<= 1` active committed partner | Mutual `ComputeLogOdds` | Restores `rel_mode:monogamous`. |
| **`CmdSetContraception`** (`set_contraception`) | `Stance` (`none`/`barrier_pill`/`larc`) | `0m` (`36m` expiry for LARC) | Deterministic | Updates `ContraceptionStance`; LARC charges `0.15x * max(0.25, OOPShare)` (`Actor -> HouseholdPoolID`). |
| **`CmdSetHouseholdFinance`** (`set_household_finance`) | `Mode`, `SupporterID`, `AllowanceFrac` | `6m` cooldown; `Trust >= 55` for `partner_supported` | Deterministic (`separate`/`split`/`joint`) or `ComputeLogOdds` (`partner_supported`) | Sets `HouseholdFinanceMode` across all `4` modes cleanly with `PayWithAutoFX` conservation. |
| **`CmdResolveDispute`** (`resolve_dispute`) | `PartnerID`, `ActionKind` | Active `DisputeState` present | `ComputeLogOdds` (`talk`/`ultimatum`) or Deterministic (`compromise`/`counseling`/`separate`) | Adjusts `Strain`, `Trust`, `ActiveDisputes`, or initiates `stage:separated` / `CmdDivorce`. |

### 7.3 Storylets (`packs/modern-2026/storylets.yaml`) & Compact UI (`VISUAL_GUIDELINES.md`)

- **Storylet Predicate Extensions (`StoryletDef` in `internal/domain/modern/defs.go`):** Add optional `RequirePartnerStage string`, `RequireHasAffair bool`, `RequirePolyActive bool`, `RequirePregnant bool`.
- **Storylets Added:** `affair_discovery_confrontation` (`critical: true`, 4 choices), `civic_affair_scandal` (`critical: true`, `v0.17.2` civic/public hook), `casual_pregnancy_crossroads` (`critical: true`, 3 core paths + affair variant), `poly_jealousy_checkin` (`critical: true`, 3 choices), `romance_active_dispute` (`critical: true`, 6 choices mapped to `CmdResolveDispute`), `romance_early_marriage_friction` (`critical: true`, triggers on `origin:mid_pregnancy`), and `common_law_recognition_note` (`critical: false` ambient milestone). Every critical storylet guarantees `>= 1` `$0` free choice (`CanAffordInterruptChoice`).
- **TUI (`internal/tui/views_v01b.go` — Strictly `<= 2` Rounded Borders, `<= 18` Cell Badges):**
  - `[3] People & Family -> ── Partner & Dating` renders concise relation tags (`Casual Fling`, `Non-Marital`, `Cohabiting`, `Open`, `Poly`, `Secret Affair` [masked/highlighted only on player's own private detail pane], `[Expecting]` badge with `PregnancyMonthsLeft` countdown, `[Dispute]` badge when `ActiveDisputes > 0`, and `Finance: Partner-Supported` summary row).
  - Detail pane surfaces `ActionPreviewDTO` odds factors before confirming `CmdStartAffair`, `CmdProposeOpenRelationship`, `CmdFlingEncounter`, `CmdSetHouseholdFinance`, or `CmdResolveDispute`.

### 7.4 Bilingual EN / RU Locale Keys (`packs/modern-2026/locale/{en,ru}.yaml`)

All labels respect `<= 18` display cells in badges, sentence case, and zero trailing periods on buttons/labels:

| Locale Key | English (`en.yaml`) | Russian (`ru.yaml`) |
| :--- | :--- | :--- |
| `modern.rel.fling` | `Casual Fling` | `Свободная связь` |
| `modern.rel.stage.casual` | `Casual` | `Без обязательств` |
| `modern.rel.stage.steady_nonmarital` | `Partner` | `Постоянный партнёр` |
| `modern.rel.stage.cohabiting_common_law` | `Cohabiting` | `Гражданский брак` |
| `modern.rel.mode.open` | `Open` | `Открытый союз` |
| `modern.rel.mode.poly_primary` | `Polyamorous` | `Полиамория` |
| `modern.rel.mode.affair_secret` | `Secret Affair` | `Тайная связь` |
| `modern.finance.partner_supported` | `Partner-Supported` | `На обеспечении партнёра` |
| `modern.cmd.start_affair` | `Start Secret Affair` | `Начать тайный роман` |
| `modern.cmd.fling_encounter` | `Meet Intimately` | `Близкая встреча` |
| `modern.cmd.propose_open_rel` | `Propose Open / Poly` | `Открытые отношения` |
| `modern.cmd.add_poly_partner` | `Add Poly Partner` | `Добавить партнёра` |
| `modern.cmd.close_relationship` | `Return to Monogamy` | `Вернуться к моногамии` |
| `modern.cmd.set_contraception` | `Contraception Stance` | `Метод контрацепции` |
| `modern.cmd.resolve_dispute` | `Resolve Dispute` | `Урегулировать конфликт` |
| `modern.contraception.none` | `None (Unprotected)` | `Без защиты` |
| `modern.contraception.barrier_pill` | `Condom / Pill` | `Презерватив / Таблетки` |
| `modern.contraception.larc` | `IUD / Implant (LARC)` | `ВМС / Имплант` |
| `modern.dispute.topic.finances` | `Financial Disagreement` | `Споры о финансах` |
| `modern.dispute.topic.rushed_marriage` | `Early Marriage Friction` | `Кризис раннего брака` |
| `modern.dispute.topic.poly_jealousy` | `Jealousy & Time Balance` | `Ревность и внимание` |
| `modern.story.casual_preg.title` | `Unexpected Pregnancy` | `Незапланированная беременность` |
| `modern.story.affair_disc.title` | `Secret Discovered` | `Тайная связь раскрыта` |
| `modern.story.civic_scandal.title` | `Public & Political Scandal` | `Публичный скандал` |
| `modern.err.already_pregnant` | `Already pregnant or in 3m postpartum cooldown` | `Беременность уже идёт или 3 мес. восстановление` |
| `modern.err.already_married` | `Already legally married (max 1 legal spouse)` | `Брак уже оформлен (макс. 1 законный супруг)` |

### 7.5 Pre-Mortem Risk Mitigation & Automated CI Verification Suite

#### Pre-Mortem Matrix

| Failure Mode | Impact | Structural Safeguard Built Into Spec |
| :--- | :---: | :--- |
| **Stacked Pregnancies Across Partner + Fling** | Critical | Single shared `modern.CanConceive` enforces `PregnancyMonthsLeft == 0 && tick >= PostpartumCooldownUntilTick` for the gestational parent across every command and monthly roll. |
| **Bigamy Corrupting Estate / Visa / Tax Code** | Critical | `ValidateNoBigamyInvariant` limits living `RelSpouse`/`RelCivilPartner` to `<= 1`; poly/non-marital partners stay cleanly on `RelPartner` / `RelFling`. |
| **Partner-Supported Infinite Money or Soft-Lock** | High | `PayWithAutoFX` draws real ledger balances from `SupporterID -> HouseholdPoolID`; shortfall cleanly reverts to `Separate` + dispute rather than minting cash or soft-locking dependent actors. |
| **Multi-Partner Stress Immunity Exploit** | Medium | Non-stacking `SupportivePartner` buffer strictly bounded inside global `BufferMult >= 0.65` and `MainEffectDrain <= 1.00/mo`; partners `#2/#3` cost `+8 BW` + jealousy checks. |

#### Mandatory CI Test Contract (`internal/domain/modern`, `internal/sim`, `internal/systems/social`, `internal/tui`)

1. **`TestNoBigamyAndSingleRomanticEdgeInvariant`:** Attempts `CmdMarry` while married, `CmdAddPolyPartner` above cap 3, and `CmdStartAffair` while in an `open` union; asserts deterministic rejection and `<= 1` romantic edge per pair.
2. **`TestAffairDiscoveryLogOddsAndConfrontationParity`:** Verifies `ComputeLogOdds` + `AnnualToTickHazard` ordering (megacity vs small town, `Joint Pool` vs `Luxury`, `Stress >= 85`, `CivicOfficeRung >= 1`), tests all 4 confrontation interrupt choices (`Confess`, `Deny`, `End Affair`, `Leave for Lover`), and checks `Plan == Execute` + `VerifyConservation() == nil`.
3. **`TestCivicScandalHookDoesNotTriggerFalseCriminalArrest`:** Exposes affair on `CivicOfficeRung >= 1` in `CPARM`/`CPRES` and verifies `civic_affair_scandal` reputation/polling fallout fires cleanly with `LegalStatus == clean` (zero spurious felony indictment).
4. **`TestOpenPolyConsentBandwidthAndCountryFriction`:** Tests `ComputeLogOdds` consent across `curious/secular/Band 5` vs `loyal/devout/Band 1`, asserts `+8 BW` per additional poly partner, jealousy disparity accumulation, `discreet_mode` protection in `Band 1–2` / `PublicExpressionRestricted`, and non-stacking `BufferMult >= 0.65`.
5. **`TestContraceptionFailureCalibrationAndPregnancyConcurrencyLock`:** Runs Monte Carlo `N = 5,000` simulations for `none` / `barrier_pill` / `larc` verifying empirical conception bands (`~3.5%` vs `~0.49%` vs `~0.033%` encounter; `~85%` vs `~12%` vs `~0.8%` annualized), AND asserts **zero** stacked pregnancies across spouse + affair + casual fling while pregnant + `3m` postpartum lock + `1.4%–2.1%` single-conception twin flag.
6. **`TestPostPregnancyMarriageProposalAndEarlyFriction`:** Verifies `casual_pregnancy_crossroads` at Month 2 (`propose_family_marriage` accept vs decline fallback, `committed_coparenting` `custody:joint`, `single_parent_support` binding `child_support` SFC contract) and verifies `origin:mid_pregnancy` initiates elevated `Strain` + `romance_early_marriage_friction` dispute hook.
7. **`TestPartnerSupportedFinanceSFCConservationAndShortfallFallback`:** Verifies `SupporterID -> HouseholdPoolID` + `SupporterID -> DependentID` transfers satisfy `VerifyConservation() == nil`, tests voluntary idle `+Strain` / `-15%` split trade-off, and verifies clean auto-fallback to `Separate` on supporter insolvency.
8. **`TestActiveDisputesReconciliationLoop`:** Exercises all 6 `CmdResolveDispute` actions (`talk_it_out`, `compromise`, `apologize`, `couples_counseling`, `trial_separation`, `ultimatum_or_escalate`) and verifies `TestDeterminism -count=5`, `packs.Check` EN/RU parity, and `internal/tui/layout_test.go` (`120x36`, `100x30`, `80x24`, `en`/`ru`).

---

## Sources:

- [Wilcox, A. J., Dunson, D. B., Weinberg, C. R., Trussell, J., & Baird, D. D. (2001) — *Likelihood of conception with a single act of intercourse: providing benchmark rates for assessment of post-coital contraceptives*, Contraception (PMID 11376648)](https://doi.org/10.1016/S0010-7824(01)00191-3)
- [Wilcox, A. J., Weinberg, C. R., & Baird, D. D. (1995) — *Timing of sexual intercourse in relation to ovulation*, NEJM (PMID 7477165)](https://doi.org/10.1056/NEJM199512073332301)
- [Trussell, J. (2011) — *Contraceptive failure in the United States*, Contraception (PMID 21477680)](https://doi.org/10.1016/j.contraception.2011.01.021)
- [Guttmacher Institute — *Contraceptive Use and Unintended Pregnancy / Typical-Use Failure Estimates*](https://www.guttmacher.org/)
- [Centers for Disease Control and Prevention (CDC / NCHS) — *National Survey of Family Growth (NSFG), Contraceptive Effectiveness & NVSS Twin Birth Data*](https://www.cdc.gov/)
- [World Health Organization (WHO) — *Family Planning / Contraception Methods & Unintended Pregnancy Benchmarks*](https://www.who.int/)
- [OECD Family Database — *Indicator SF2.4: Share of Births Outside of Marriage*](https://www.oecd.org/en/data/datasets/oecd-family-database.html)
- [NORC at the University of Chicago — *General Social Survey (GSS) Extramarital Infidelity & Demographic Correlates*](https://gss.norc.org/)
- [Haupert, M. L., Gesselman, A. N., Moors, A. C., Fisher, H. E., & Garcia, J. R. (2017) — *Prevalence of experiences with consensual nonmonogamous relationships: Findings from two national samples of single Americans*, Journal of Sex & Marital Therapy (PMID 27096488)](https://doi.org/10.1080/0092623X.2016.1178675)
- [Gibson-Davis, C. M., Ananat, E. O., & Gassman-Pines, A. (2016) — *Midpregnancy Marriage and Divorce: Why the Death of Shotgun Marriage Has Been Greatly Exaggerated*, Demography (PMID 27804061)](https://doi.org/10.1007/s13524-016-0510-x)
- [Roddy, M. K., Walsh, L. M., Rothman, K., Hatch, S. G., & Doss, B. D. (2020) — *Meta-analysis of couple therapy: Effects on outcomes across distressed couples*, Journal of Consulting and Clinical Psychology](https://doi.org/10.1037/ccp0000514)
