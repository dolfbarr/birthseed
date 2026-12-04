# Worldline Positive Life Events, Stress Relief & Resilience Buffers Specification

- **Target Path:** `docs/design/STRESS_RELIEF_AND_JOY_SPEC.md`
- **Audit Baseline:** `SimVersion = "0.8.1"` (`main` branch, `packs/modern-2026/`)
- **Counterpart Document:** Worldline Stressors Audit & [`BALANCE_METHODOLOGY_RESEARCH.md`](./BALANCE_METHODOLOGY_RESEARCH.md) (Locked Career Tension Envelope: active career `Stress ~35–60`, 3-tier stress breaks at `55 / 78 / 95`)
- **Roadmap Scope:** `v0.8.2` – `v0.19.2` ([`docs/architecture/ROADMAP.md`](../architecture/ROADMAP.md))
- **Architectural Constraints:** Strict acyclic package DAG (`AGENTS.md`), zero unsorted map iteration, bit-exact `TestDeterminism -count=5`, two-phase `Plan == Execute` parity, language-agnostic `kernel.TextRef` provenance in `ModifierStack`.

---

## 1. Live Codebase Audit of Current Stress Relief (`v0.8.1`)

An exhaustive inspection of `internal/systems/*`, `internal/sim/*`, `internal/domain/modern/*`, `internal/kernel/*`, and `packs/modern-2026/*` shows an asymmetric stress architecture: stressors are scattered across commands and systems, while stress relief is split between **zero-cost infinite spam exploits**, **dead item modifiers**, **zero-cost passive decay**, and **12 missing major positive life milestones**.

### 1.1 Complete Inventory of Active & Dead Stress-Reduction Paths (`v0.8.1`)

| # | Mechanism | File & Exact Line Citations | Current Formula / Effect | Status & Audit Finding |
| ---: | :--- | :--- | :--- | :--- |
| 1 | **`FocusRecover` ("Rest & Recharge")** | `internal/systems/household/system.go:347-349, 441-443`; `internal/systems/career/system.go:455-457` | `BW = 5`; `stress -= (1.5 + 0.015*stress) * stressRecMult`; `health += 0.8/mo`. Ignores `ambientStress` (drives `Stress -> 0`). | **Under-priced.** Zero `career.Performance` decay or promotion penalty in `career/system.go:455-457`. |
| 2 | **Passive Under-Cap Homeostasis** | `internal/systems/household/system.go:418-459` | When `BW <= Cap` and `stress > ambientStress`: `stress -= (0.4 + 0.01*(stress - ambientStress)) * stressRecMult`. | **Broken adult floor.** `ambientStress = 0.0` for all non-student adults (`L418-429`), so employed adults drift toward `0`. |
| 3 | **Lifestyle Tier Passive Relief** | `internal/systems/household/system.go:460-471, 594-610` | When `BW <= Cap` and `stress > ambientStress`: `Comfortable -0.20/mo` (`+0.2 HP`), `Luxury -0.35/mo` (`+0.3 HP`). | **Exploit.** Upkeep shortfall (`L605-609`) adds `+1.2` stress without downgrading `LifestyleTier`; unpaid `Luxury` retains benefits. |
| 4 | **Social Network Support Buffer** | `internal/systems/social/system.go:83-120` | Each living contact (`Parent`, `Sibling`, `Grandparent`, `AuntUncle`, `Spouse`, `Child`, `Friend`, `Mentor`) with `Strength >= 60` adds `0.15`, capped at `-0.60/mo` flat drain on `BaseStats[statStress]`. | **Unweighted free drain.** Birth family (`Strength >= 60`, zero decay at `L109-111`) grants the full `-0.60/mo` cap from Tick 0 with zero upkeep; treats a loving spouse identically to a distant aunt/uncle; provides no shock-attenuation buffering. |
| 5 | **Social Action: `deepen_bond`** | `internal/sim/commands_social.go:90-92, 136`; `internal/tui/model.go:1548-1556` | `StressDiff = -4`, `TrustDelta = +8`, `$0` cost, `0 BW`, zero engine or UI cooldown. | **Critical Exploit #1.** Repeatable infinitely on the same tick (`25` calls = `Stress 100 -> 0` in `0` months for `$0`). |
| 6 | **Opportunity `pass` Choice** | `internal/sim/commands_modern.go:1577-1588, 1639-1649` | Declining any desk Opportunity grants `-3 Stress` (`-4` for `community_project`). | **Critical Exploit #2.** Combined with zero-cooldown `CmdRunCampaign(job_hunt)` (`+5 Stress`, spawns 3 cards, `commands_education.go:670-895`), net stress per same-tick cycle is `+5 - 9 = -4` infinitely. |
| 7 | **Positive Opportunity Outcomes** | `internal/sim/commands_modern.go:1714, 1849-1857, 1878-1880` | `cultural_exchange` (`full: -6`, `light: -3`), `lab_exchange` (`full: -2`), `job_offer` (`light: -1`). | **Inconsistent.** Full job acceptance, fellowships, and venture wins give `0` relief (`headhunter_pitch` full adds `+3`). |
| 8 | **Promotion Fork `stay_raise`** | `internal/sim/commands_career_v08.go:591-598` | Declining IC/Mgmt promotion for `+7%` retention raise gives `-3 Stress`. | **Inverted incentive.** Declining promotion relieves stress, while accepting a promotion gives `0`. |
| 9 | **Crisis & Recovery Storylets** | `packs/modern-2026/storylets.yaml:2-236`; `internal/sim/commands_modern.go:88-93` | `stress_insomnia` (`-12`), `stress_overwork_crisis` (`-14` / `-24` for `$1,200`), `burnout_warning` (`-12` / `-24` for `$1,500`), `health_scare` (`-8` / `-12` for `$2,200`), `bankruptcy_restructure` (`-10`). | **Emergency reset exploit.** `burnout_warning` (`min_stress: 82`, `weight: 1.0`) and `stress_overwork_crisis` (`min_stress: 88`, `weight: 0.85`) can fire back-to-back and erase `-48` stress instantly for `$2,700`. |
| 10 | **Life & Youth Storylets** | `packs/modern-2026/storylets.yaml:237-669`; `internal/systems/events/system.go:318-325` | `mentor_referral` (`-2`), `child_curiosity` (`-3`), `child_talent` (`-4`), `teen_project` (`-5`), `teen_exam_prep` (`-4`), `young_adult_crossroads` (`-6`), `personal_relationship_spark` (`-5`), `midlife_reflection` (`-4`), `community_recognition` (`-3`), `elder_legacy` (`-8 / -4`). | **Trait-amplification asymmetry.** `applyStoryletChoice` (`commands_modern.go:91`) applies `TraitStressDelta` (`[-8, +12]`, `aptitude.go:330-343`) to negative base deltas (amplifying `-8` to `-16`), while `applyAmbientChoice` (`events/system.go:320`) skips `EffectiveChoiceStressDelta`. |
| 11 | **Durable Item Stress Modifiers** | `packs/modern-2026/items.yaml:29-40, 168-179`; `internal/sim/commands_modern.go:829-840`; `internal/sim/queries.go:777-778`; `internal/systems/household/system.go:381-382` | `commuter_car` (`$16K + $280/mo`, `-4` on `core:stat:stress`) and `solar_backup` (`$1.8K + $30/mo`, `-6` on `core:stat:stress`) write into `ws.Modifiers`. | **100% DEAD + Latent Stacking Exploit.** Zero simulation systems or HUD queries call `ws.Modifiers.EvalValue` on `core:stat:stress`. Moreover, `evaluateItemEligibility` (`commands_career_v08.go:116-123`) blocks duplicates ONLY for `category == "credential"`, so wiring `EvalValue` naively would let players buy 17 `solar_backup` kits for `-102` permanent stress. |
| 12 | **Innate Aptitude & Congenital** | `internal/domain/modern/aptitude.go:151-175` | `StressRecoverMult = clamp(1.0 + (WIL-10)*0.025 + calm(+0.15) + high_strung(-0.12), 0.75, 1.35)`. | **Incomplete.** Earned traits (`disciplined`, `athletic`, `sociable`, `anxious`) have zero effect on stress recovery or buffering (`aptitude.go:439-505` only modifies job/edu/biz odds). |

### 1.2 Catalog of 7 Verified Exploits & Structural Failure Modes

1. **Exploit E1 — Same-Tick Infinite `deepen_bond` Wipe (`commands_social.go:90-92, 136`, `model.go:1548-1556`):** Zero cooldown, `$0` cost, `0 BW`, `-4 Stress` per call. Calling `social_action(deepen_bond)` 25 times on one tick resets `Stress 100 -> 0` and maxes contact trust to `100`.
2. **Exploit E2 — Same-Tick `run_campaign` + `pass` Infinite Relief Loop (`commands_education.go:670-895`, `commands_modern.go:1639-1649`):** `CmdRunCampaign(job_hunt)` costs `$0`, has zero cooldown, adds `+5 Stress`, and creates `3` opportunities. Declining all `3` cards (`choice_id = "pass"`) subtracts `3 * 3 = 9 Stress`, netting `-4 Stress` per same-tick cycle indefinitely.
3. **Exploit E3 — Unpaid `Luxury` Living at `$0` Cash (`household/system.go:466-470, 594-610`):** Shortfall adds `+1.2` stress without downgrading `LifestyleTier`. Combined with under-cap decay (`-0.4 - 0.01*S`), free family support (`-0.6`), and unpaid `Luxury` (`-0.35`), a `$0`-cash actor still nets negative stress and `+0.3 Health/mo` at `Stress >= 20`.
4. **Exploit E4 — Zero-Opportunity-Cost `FocusRecover` + Zero Adult Ambient Floor (`household/system.go:418-443`, `career/system.go:455-457`):** Adults outside university have `ambientStress = 0.0`, and `FocusRecover` carries zero `career.Performance` penalty, driving employed adult stress down to `0–15` (`BALANCE_METHODOLOGY_RESEARCH.md:13`).
5. **Exploit E5 — Crisis Storylet Instant Burnout Reset (`packs/modern-2026/storylets.yaml:38-127`):** `burnout_warning` (`-24`) and `stress_overwork_crisis` (`-24`) turn chronic burnout into a cheap `$1,200–$1,500` one-click reset instead of a multi-month recovery arc.
6. **Exploit E6 — Dead Stress Items & Uncapped Non-Credential Stacking Trap (`items.yaml:29-40, 168-179`, `commands_career_v08.go:116-123`):** Players pay `$17,800` + `$310/mo` for zero effect today, while duplicate ownership is unblocked for non-credential categories.
7. **Exploit E7 — Unconditional Birth-Family `-0.60/mo` Drain (`social/system.go:95-119`):** Birth family edges start `>= 60` with zero decay, saturating the `-0.60/mo` cap at 4 living relatives from Tick 0 regardless of relationship investment or strain.

### 1.3 Audit of 12 Missing Positive Life Event Relief Hooks (`v0.8.1`)

Every major negative shock in `v0.8.1` inflicts explicit stress (divorce `+18`, layoff `+8..+12`, exam failure `+6`, university finals `+12`, conviction `+15`, recession `+2.5`), whereas almost none of their positive counterparts grant stress relief:

| # | Positive Milestone Currently Implemented | Exact Code Location (`v0.8.1`) | Current Stress Delta | Empirical Expectation |
| ---: | :--- | :--- | :---: | :--- |
| 1 | **Marriage (`CmdMarry`)** | `internal/sim/commands_social.go:230-294` | `0` | Honeymoon boost + incomplete adaptation buffer ([Clark et al., 2008](https://doi.org/10.1111/j.1468-0297.2008.02150.x); [Luhmann et al., 2012](https://doi.org/10.1037/a0025948)) |
| 2 | **Birth of a Child (`CmdHaveChild`)** | `internal/sim/commands_social.go:433-523` | `0` | Dual-valence: acute joy surge + short afterglow offset by infant care/sleep load ([Myrskylä & Margolis, 2014](https://doi.org/10.1007/s13524-014-0321-x)) |
| 3 | **University Degree Graduation** | `internal/systems/household/system.go:165-241` | `0` | Major milestone relief following `+12 * StressGainMult` annual exam spikes (`L156-158`) |
| 4 | **High School Graduation / Exam Honors** | `internal/systems/household/system.go:865-879, 958-965` | `0` | Honors recognition offsets `+12` final exam spike |
| 5 | **Passing High-Stakes Licensing Exam** (`Bar`, `Medical Board`, `CFA`, `PE`, `Cyber`) | `internal/sim/commands_modern.go:772-850` | `0` | Failure adds `+6` (`L774`); passing removes exam anxiety & unlocks licensed tier |
| 6 | **Landing a Job After Unemployment** (`accept_offer` / `negotiate_comp`) | `internal/sim/commands_career_v08.go:488-524`, `commands_modern.go:1888-1936` | `0` | Re-employment is one of the strongest mental health recovery events ([Paul & Moser, 2009](https://doi.org/10.1016/j.jvb.2009.01.001); [Luhmann et al., 2012](https://doi.org/10.1037/a0025948)) |
| 7 | **Promotion / Annual Merit Raise** | `internal/systems/career/job_search.go:205-259`; `career/system.go:330-358`; `commands_career_v08.go:562-590` | `0` | Acute status/income lift adapting over 6–12m ([Di Tella et al., 2010](https://doi.org/10.1016/j.jebo.2010.01.003)) |
| 8 | **Student Loan / Mortgage Paid Off in Full** | `internal/kernel/contracts.go:119-131`; `internal/systems/accounting/system.go:50-63` | `0` *(silent expire)* | Eliminating debt accounts measurably lowers anxiety and cognitive bandwidth tax ([Ong et al., 2019](https://doi.org/10.1073/pnas.1821297116)) |
| 9 | **Profitable Business Exit (`CmdExitBusiness`)** | `internal/sim/commands_business.go:537-574` | `0` | Major entrepreneurial closure + liquidity relief (`start_business` adds `+3` at `L206`) |
| 10 | **Voluntary Retirement (`CmdRetire`)** | `internal/sim/lifereview.go:71-107` | `0` | Positive cognitive/affective well-being transition when financially prepared ([Luhmann et al., 2012](https://doi.org/10.1037/a0025948)) |
| 11 | **Trial Acquittal (`ChoiceContestTrial` win)** | `internal/sim/commands_legal.go:367-375` | `0` | Conviction adds `+15` (`L381`); acquittal removes indictment dread |
| 12 | **Macro Boom / Tech Tailwind / Organic New Friend** | `internal/systems/events/system.go:195-203, 248-257`; `internal/systems/social/system.go:232-242` | `0` | Counterparts (`world_recession_hit`, `world_tech_disrupt`) add `+2.5` / `+1.5` |

---

## 2. Empirical Grounding & Dual-Mechanism Architecture

Empirical psychology and occupational health literature shows that positive events and protective resources do **not** act as interchangeable flat subtractions from a single stress meter. Worldline separates stress relief into **three distinct, empirically grounded channels**:

1. **Channel 1 — Permanent Physiological / Stressor-Removal Delta (`ImmediateDelta`):**
   Applied directly to `BaseStats["core:stat:stress"]` when an actual chronic stressor is removed (re-employment, debt payoff, sabbatical exhaustion recovery, CBT skill acquisition) or an acute celebratory cortisol drop occurs. Strictly capped per month.
2. **Channel 2 — Decaying Hedonic Afterglow (`ActiveAfterglow`):**
   Grounded in [Brickman, Coates, & Janoff-Bulman (1978)](https://doi.org/10.1037/0022-3514.36.8.917), [Clark et al. (2008)](https://doi.org/10.1111/j.1468-0297.2008.02150.x), [Luhmann et al. (2012)](https://doi.org/10.1037/a0025948), [Sheldon & Lyubomirsky (2012)](https://doi.org/10.1177/0146167212436400), [de Bloom et al. (2009)](https://doi.org/10.1539/joh.K8004), [Davidson et al. (2010)](https://doi.org/10.1037/a0020068), and [Grant, Buchanan, & Shockley (2025)](https://doi.org/10.1037/apl0001262).
   Major life events and vacations produce a temporary negative stress offset (`Afterglow`) projected transparently via `ws.Modifiers` on `core:stat:stress` (hard-capped at `-16.0` stacked across all active afterglows). Each tick, `val_next = val * decayFactor`, fading out smoothly over empirically calibrated half-lives (1–4 months for vacations/sabbaticals, 6–18 months for marriage/promotions/childbirth) so the player experiences authentic joy and temporary protection without permanently zeroing career tension.
3. **Channel 3 — Stress-Buffering & Passive Homeostasis (`PassiveStressBuffer`):**
   Grounded in [Cohen & Wills (1985)](https://doi.org/10.1037/0033-2909.98.2.310) (*buffering model* vs. *main-effect model*), [Holt-Lunstad et al. (2010)](https://doi.org/10.1371/journal.pmed.1000316), [WHO (2020)](https://www.who.int/publications/i/item/9789240015128), [Singh et al. (2023)](https://doi.org/10.1136/bjsports-2022-106195), [Beetz et al. (2012)](https://doi.org/10.3389/fpsyg.2012.00234), [Pressman et al. (2009)](https://doi.org/10.1097/PSY.0b013e3181ad7978), [Mak et al. (2023)](https://doi.org/10.1038/s41591-023-02506-1), and [Pevalin et al. (2017)](https://doi.org/10.1016/j.ypmed.2017.09.020).
   Ongoing protective structures (supportive partner, close friends, regular exercise/hobby, pet companionship, quality owned housing, healthy coping traits) contribute:
   - **Stressor Attenuation (`BufferMult` in `[0.65, 1.00]`):** Multiplies incoming stress gains and negative shock magnitudes (`max 35%` total reduction).
   - **Capped Passive Main-Effect Drain (`MainEffectDrain <= 1.00/mo`):** Gently aids homeostasis ONLY while `BaseStress > max(0, AmbientStress - 10)`.

### 2.1 Empirical Benchmark Summary Table

| Empirical Domain | Primary Authoritative Source | Observed Empirical Effect / Timeline | Worldline Parameter Translation |
| :--- | :--- | :--- | :--- |
| **Vacations & Fade-Out** | [de Bloom et al. (2009)](https://doi.org/10.1539/joh.K8004); [Sonnentag & Fritz (2007)](https://doi.org/10.1037/1076-8998.12.3.204); [Grant et al. (2025)](https://doi.org/10.1037/apl0001262) (`k=32`, `256` effects) | Robust immediate well-being lift; older studies found ~1-week fade-out, updated 2025 meta-analysis finds retention averaging ~3 weeks and up to 43 days; detachment & active/social travel extend durability. | Short trip (`1w`): `-3` perm + `-6` afterglow (`2m` fade). Extended detached international travel (`3–4w`): `-5` perm + `-10` afterglow (`3–4m` fade). |
| **Sabbatical Leave (`6–12m`)** | [Davidson et al. (2010)](https://doi.org/10.1037/a0020068) (`N=129` vs `129` controls) | Resource loss drops, well-being & resource reserves rise significantly during leave; stronger when spent abroad with high detachment/control; COR post-respite fade-out resumes on return. | `6–12m` unpaid sabbatical (`v0.11.0`): removes job `BW` (`40–58`), `S_amb -> 12`, `-2.8/mo` recovery (`-3.4/mo` abroad), plus `-8` 4m post-return afterglow; preserves job rung/tenure. |
| **Marriage & Partner Support** | [Clark et al. (2008)](https://doi.org/10.1111/j.1468-0297.2008.02150.x); [Luhmann et al. (2012)](https://doi.org/10.1037/a0025948) (`N>65,000`); [Cohen & Wills (1985)](https://doi.org/10.1037/0033-2909.98.2.310); [Holt-Lunstad et al. (2010)](https://doi.org/10.1371/journal.pmed.1000316) (`OR=1.50` survival) | Honeymoon surge + adaptation over ~1–2 years with small persistent net well-being gain; perceived social support buffers incoming stress. | Marriage shock: `-6` perm + `-8` afterglow (`12m` half-life, `24m` max). Supportive spouse (`Strength >= 60`, `Strain < 40`): `-10%` incoming stress buffer + `-0.25/mo` main effect. |
| **Childbirth / Adoption (Dual-Valence)** | [Myrskylä & Margolis (2014)](https://doi.org/10.1007/s13524-014-0321-x); [Luhmann et al. (2012)](https://doi.org/10.1037/a0025948) | Well-being rises around birth (strongest for 1st/2nd child and older/educated parents; muted for 3rd+), then reverts toward baseline amid sleep/care demands. | Birth/Adoption: `-8` perm + `-10` afterglow (`6m` half-life, `12m` max; `0.5x` on 3rd+ child) **paired with** infant care load (`+10 BW`, `+1.4/mo` stress ages `0–2`, tapering to `+0.5/mo` ages `3–5`). |
| **Re-Employment After Unemployment** | [Paul & Moser (2009)](https://doi.org/10.1016/j.jvb.2009.01.001); [Clark et al. (2008)](https://doi.org/10.1111/j.1468-0297.2008.02150.x); [Luhmann et al. (2012)](https://doi.org/10.1037/a0025948) | Unemployment causes persistent mental-health scarring; re-employment delivers major psychological recovery proportional to spell severity. | Landing job when unemployed: `-(4 + min(unempMonths, 12) * 0.75)` perm (`-4` to `-13`) + `-6` afterglow (`4m` max); drops `S_amb` from unemployed `42` back to role baseline. |
| **Income / Status / Promotion Adaptation** | [Di Tella, Haisken-De New, & MacCulloch (2010)](https://doi.org/10.1016/j.jebo.2010.01.003); [Brickman et al. (1978)](https://doi.org/10.1037/0022-3514.36.8.917) | Majority of happiness lift from income raises adapts within ~1–4 years; status gains adapt slower than pure pay bumps. | Promotion: `-5` perm + `-6` afterglow (`6m` half-life, `12m` max). Merit raise / bonus: `-2..-4` perm + `-3` afterglow (`4m` max). |
| **Debt Elimination** | [Ong, Theseira, & Ng (2019)](https://doi.org/10.1073/pnas.1821297116) (*PNAS*) | Clearing distinct debt accounts sharply reduces anxiety, relieves cognitive bandwidth taxes, and improves decision-making. | Student loan payoff: `-8` perm + `-5` afterglow (`6m`). Mortgage payoff: `-12` perm + `-8` afterglow (`12m`). Removes monthly debt-pressure stressor permanently. |
| **Physical Activity & Active Hobbies** | [WHO (2020)](https://doi.org/10.1136/bjsports-2020-102955); [Singh et al. (2023)](https://doi.org/10.1136/bjsports-2022-106195) (`97` reviews, `128,119` participants); [Pressman et al. (2009)](https://doi.org/10.1097/PSY.0b013e3181ad7978); [Mak et al. (2023)](https://doi.org/10.1038/s41591-023-02506-1) (`N>93,000`, `16` countries) | Exercise yields `d = -0.60` on psychological distress, `-0.43` depression, `-0.42` anxiety (`150–300 min/wk` WHO target); leisure lowers cortisol & blood pressure; elder hobbies protect mental well-being cross-culturally. | Active Exercise / Sport hobby (`+6 BW`): `-0.35/mo` main effect + `-6%` stressor buffer + `+0.25 Health/mo`. Creative / Flow hobby (`+5 BW`): `-0.25/mo` main effect + `-5%` buffer (stacks up to 1 active + 1 creative, capped). |
| **Psychotherapy & Couples Counseling** | [Richardson & Rothstein (2008)](https://doi.org/10.1037/1076-8998.13.1.69) (`d=0.526`, CBT strongest); [Khoury et al. (2015)](https://doi.org/10.1016/j.jpsychores.2015.03.009) (MBSR `g=0.53–0.55`, stable 19w); [Hofmann et al. (2012)](https://doi.org/10.1007/s10608-012-9476-1); [Roddy et al. (2020)](https://doi.org/10.1037/ccp0000514) (couples `g=1.12`) | CBT and MBSR produce robust medium-to-large stress reductions maintained for months; couples therapy produces large gains in marital satisfaction (`g=1.12`), strongest under high baseline distress. | Individual CBT/MBSR course (`3m`, paid + `4 BW`): `-2.5/mo` perm + `-10%` stressor buffer for `6m` post-completion + unlocks healthy coping trait swap. Couples counseling (`3m`): `-18..28` `Strain` + `-6` stress. |
| **Pet Companionship** | [Beetz et al. (2012)](https://doi.org/10.3389/fpsyg.2012.00234); [Scoresby et al. (2021)](https://doi.org/10.3390/vetsci8120332) | Tactile HAI stimulates oxytocin and down-regulates HPA cortisol reactivity; real-world net effect is nuanced (positive for loneliness/buffering, tempered by vet cost, care burden, and bereavement). | Pet owned (`v0.11.0`, `$60–$180/mo` upkeep, `+3 BW`): `-0.20/mo` main effect + `-5%` stressor buffer (`+0.10 HP/mo` for dog walking); counterbalanced by vet bills & `+10` mourning shock at age 10–16. |
| **Housing Stability & Quality** | [Pevalin et al. (2017)](https://doi.org/10.1016/j.ypmed.2017.09.020) | Persistent poor/precarious housing measurably degrades mental health over time; stable, adequate housing removes chronic environmental stress. | Owned Primary Home (`v0.15.0`, good condition `>= 70%`): `-0.15/mo` main effect + `-4%` buffer; upgrading housing tier grants `-5` afterglow (`6m`). Poor condition (`< 40%`) or eviction risk adds stress. |
| **Coping Strategies** | [Carver, Scheier, & Weintraub (1989)](https://doi.org/10.1037/0022-3514.56.2.267); [Sheldon & Lyubomirsky (2012)](https://doi.org/10.1177/0146167212436400) | Problem-focused / active reframing / social coping build durable resilience; avoidant / substance / denial coping yield transient relief with worsening downstream pathology. | Healthy coping traits boost `StressRecoverMult` (`+8%..+12%`) or `BufferMult`; maladaptive coping gives quick `-8..-12` relief with cash/health/strain side effects and escalating tolerance decay. |

---

## 3. Complete Taxonomy of Positive Life Events & Relief Shocks (`v0.8.2` – `v0.19.2`)

All `ImmediateDelta` values below are **pre-cap base values** (negative = stress reduction). All `Afterglow` values decay exponentially via `val *= 0.5^(1/HalfLifeMonths)` and terminate at `MaxMonths`. Repeatable channels pass through Diminishing Returns (`Section 4.1`).

### 3.1 Relationships & Family Milestones

| Event ID | Release | Trigger / Command | Immediate Base Delta | Afterglow Peak / Half-Life / Max | Passive / Ongoing Interaction | Guardrail / Cooldown |
| :--- | :---: | :--- | :---: | :---: | :--- | :--- |
| `rel_fall_in_love` | `v0.12.0` | Transition `Dating -> Exclusive` (`Compatibility >= 55`) | `-5.0` | `-6.0` / `4m` / `8m` | Opens partner support progression | `12m` cooldown per actor (prevents date/breakup farming) |
| `rel_cohabit` | `v0.12.0` | Move in together (`Cohabiting`) | `-3.0` | `-4.0` / `3m` / `6m` | Splits housing upkeep (`v0.15.0`) | `18m` cooldown |
| `rel_marriage` | `v0.10.2` / `v0.12.0` | `CmdMarry` (`commands_social.go:230`) | `-6.0` | `-8.0` / `12m` / `24m` | Activates `SupportivePartner` buffer (`-10%` stressor attenuation + `-0.25/mo` when `Strength >= 60 && Strain < 40`) | `24m` cooldown; `0.5x` on remarriage within 36m |
| `rel_child_birth_adopt` | `v0.10.2` / `v0.13.2` | `CmdHaveChild` (`commands_social.go:433`) / `CmdAdoptChild` | `-8.0` (`-4.0` for 3rd+ child) | `-10.0` (`-5.0` 3rd+) / `6m` / `12m` | **Dual-valence counterbalance:** Infant care adds `+10 BW` & `+1.4/mo` sleep/care stress (ages `0–2`), tapering to `+6 BW` & `+0.5/mo` (ages `3–5`); parental leave halves infant stress | One-shot per child entity; `+18%` childcare contract (`L407`) |
| `rel_child_milestone` | `v0.10.2` / `v0.13.x` | Child school honors, university admission (`household/system.go:892`), or Age-18 graduation/independence | `-4.0` (uni/grad) / `-2.0` (honors) | `-4.0` / `3m` / `6m` | Age-18 completion ends `childcare` contract (`216m`) & child `BW` overhead | One-shot per `(ChildID, MilestoneKind)` |
| `rel_anniversary` | `v0.12.0` | Married `5y / 10y / 25y / 50y` (`Strain < 45`) | `-3.0` (`5y`) to `-7.0` (`25y+`) | `-4.0` / `2m` / `4m` | `+6` Spouse `Strength`, `-8` `Strain` | Milestone-gated (once per tier per marriage) |
| `rel_friend_reunion` | `v0.12.0` / `v0.13.0` | Planned reunion milestone or new close friend (`Strength` crosses `70` first time) | `-3.5` | `-3.0` / `2m` / `4m` | Contributes to Close Friends passive buffer (`max 3` counted) | `6m` global cooldown; `24m` per target |
| `rel_supportive_partner` *(passive)* | `v0.10.2` / `v0.12.1` | Continuous while Spouse/Exclusive partner alive, `Strength >= 60`, `Strain < 40` | `0` (passive) | — | `-10%` incoming stress attenuation (`BufferMult`) + `-0.25/mo` main-effect drain (drops to `0%` if `Strain >= 50` or LDR without visits) | Evaluated in `household.System` |

### 3.2 Career, Academic & Business Wins

| Event ID | Release | Trigger / Command | Immediate Base Delta | Afterglow Peak / Half-Life / Max | Scaling & Empirical Calibration | Guardrail / Cooldown |
| :--- | :---: | :--- | :---: | :---: | :--- | :--- |
| `career_land_job_unemp` | `v0.10.2` | `hireActorIntoCareer` (`commands_career_v08.go:260`) or `job_offer` full (`commands_modern.go:1888`) when previously unemployed | `-(4.0 + min(unempMo, 12)*0.75)` (`-4.0` to `-13.0`) | `-6.0` / `3m` / `6m` | Proportional to unemployment spell ([Paul & Moser, 2009](https://doi.org/10.1016/j.jvb.2009.01.001)); drops `S_amb` from `42` (unemployed) to `24 + 3*Rung`. Job switch while already employed: `-2.0` perm / `-3.0` afterglow (`3m`). | Requires `unempMo >= 1` for full spell bonus; `6m` cooldown (prevents resign->rehire loop!) |
| `career_promotion` | `v0.10.2` | `applyDirectPromotion` (`job_search.go:242`) or `choose_ic` / `choose_mgmt` (`commands_career_v08.go:587-590`) | `-5.0` | `-6.0` / `6m` / `12m` | Offsets higher rung `BandwidthCost` & `S_amb` jump during onboarding; adapts per [Di Tella et al. (2010)](https://doi.org/10.1016/j.jebo.2010.01.003). | Once per rung jump (`12m` min gap) |
| `career_merit_raise_bonus` | `v0.10.2` | Annual merit raise (`career/system.go:348`), offer negotiation win (`commands_career_v08.go:507`), or RSU cliff / annual bonus (`v0.10.2`) | `-2.5` (raise) / `-4.0` (major bonus/RSU cliff `>= 2x` monthly wage) | `-3.0` / `2m` / `4m` | Adapts quickly (4m fade-out); prevents permanent bliss from routine annual raises. | `12m` per channel |
| `edu_degree_graduated` | `v0.10.2` | `DegreeMonthsLeft == 0` (`household/system.go:165`) | `-6.0` (`Voc`/`BS`) / `-8.0` (`MS`/`MBA`/`Prof`) / `-10.0` (`PhD`) | `-6.0` / `4m` / `8m` | Frees `14–20` degree `BW` + removes `+12` annual exam spikes; balances immediate deferred student loan start (`L191`). | One-shot per `EarnedDegree` |
| `edu_school_honors_grad` | `v0.10.2` | High school graduation (`household/system.go:870`) & Exam Honors (`L958`) | `-5.0` (HS grad) / `-3.0` (Honors) | `-4.0` / `2m` / `4m` | Offsets `+8/+10/+12` exam spikes so Age-18 `Stress` lands near `p50 = 28`. | One-shot per exam milestone |
| `edu_license_passed` | `v0.10.2` / `v0.9.0` | Passing exam in `buyItemHandler` (`commands_modern.go:841`): `Bar`, `Medical Board`, `PE`, `CFA`, `Cyber`, + `v0.9.0` `ATPL`/`Architect`/`Psych`/`Vet` | `-7.0` (`Bar`/`MD`/`CFA`/`ATPL`) / `-5.0` (`PE`/`Cyber`/other) | `-5.0` / `3m` / `6m` | Exact inverse of exam failure (`+6`, `L774`); `0.5x` on cross-border recertification (`NeedsRecert`). | One-shot per `(DefID, CountryISO3)` |
| `edu_paper_patent` | `v0.9.0` | Publishing peer-reviewed paper or granting TechWaves-aligned patent | `-3.0` (paper) / `-6.0` (patent) | `-4.0` / `4m` / `8m` | Creative mastery & recognition reward; DR applies to repeated papers within 12m. | Channel `academic_pub` (`alpha=0.50`) |
| `biz_profitability_milestone` | `v0.10.2` | Player business achieves 3 consecutive positive-EBITDA months (`business/system.go:279`) | `-6.0` | `-6.0` / `4m` / `8m` | One-time per business entity; reduces founder survival anxiety. | One-shot flag `ProfitMilestoneAwarded` on `FirmComponent` |
| `biz_successful_exit` | `v0.10.2` | `CmdExitBusiness` (`commands_business.go:537`) with net proceeds `>= 1.5x SeedCapital` | `-10.0` (`>= 5x`: `-14.0`) | `-8.0` / `6m` / `12m` | Frees `22 BW` (if self-managed) + drops founder `S_amb`; distressed exits (`< 1.0x`) grant `0` relief. | `12m` cooldown |
| `fin_debt_paid_off` | `v0.10.2` / `v0.15.0` | Final payment / early payoff of `student_loan:*` or `mortgage` (`accounting/system.go` emits `EventContractPaidOff`) | `-8.0` (student loan) / `-12.0` (mortgage) | `-5.0` / `4m` / `8m` (loan); `-8.0` / `6m` / `12m` (mortgage) | Grounded in [Ong et al. (2019)](https://doi.org/10.1073/pnas.1821297116); eliminates monthly debt stress permanently. | One-shot per contract (`MissedStreak == 0` on final settlement, not bankruptcy discharge!) |
| `fin_retirement_fire` | `v0.10.2` / `v0.16.2` | `CmdRetire` (`lifereview.go:71`) when financially prepared (`NW >= 10x` annual living cost OR state pension `>= 75%` living cost) | `-8.0` (prepared) / `-2.0` (underfunded) | `-8.0` / `6m` / `12m` | Lowers `S_amb` to `18` (secure) vs `30` (underfunded); reflects [Luhmann et al. (2012)](https://doi.org/10.1037/a0025948) retirement heterogeneity. | One-shot lifetime (`pc.Retired` guard) |
| `legal_acquittal_discharge` | `v0.10.2` / `v0.17.0` | Trial acquittal (`commands_legal.go:370`) or clean completion of 36m bankruptcy term (`household/system.go:651`) | `-8.0` (acquittal) / `-6.0` (bankruptcy end) | `-4.0` / `3m` / `6m` | Removes indictment / garnishment dread cleanly. | Event-triggered once per case |

### 3.3 Active Recovery, Lifestyle, Pets, Housing & Hobbies

| Event / Action ID | Release | Command / System | Cost & BW | Immediate / Monthly Relief | Afterglow / Fade-Out | Empirical & Anti-Exploit Guardrail |
| :--- | :---: | :--- | :--- | :--- | :--- | :--- |
| `rec_vacation_short` | `v0.11.0` | `CmdTakeVacation(tier="domestic")` (`internal/sim/commands_health.go`) | `0.35x` median wage; `0` job loss | `-3.0` perm (DR-scaled) | `-6.0` / `1.2m` / `2m` (`-6 -> -3 -> 0`) | Grounded in [Grant et al. (2025)](https://doi.org/10.1037/apl0001262): ~3–6 week retention. `3m` cooldown; `alpha=0.45` DR; detachment penalty (`0.5x`) if `FocusGrindCareer` or self-managing `>= 2` businesses without GM. |
| `rec_vacation_intl` | `v0.11.0` | `CmdTakeVacation(tier="international")` | `1.10x` median wage (`+0.45x` per accompanying family member) | `-5.0` perm (DR-scaled), `+2 Health` | `-10.0` / `1.8m` / `4m` (`-10 -> -6.8 -> -4.6 -> -3.1 -> 0`) | Grounded in [Davidson et al. (2010)](https://doi.org/10.1037/a0020068) abroad detachment + [Grant et al. (2025)](https://doi.org/10.1037/apl0001262) active/social travel (`+20%` if traveling with partner/close friend). `6m` cooldown; `alpha=0.45` DR. |
| `rec_therapy_cbt` | `v0.11.0` | `CmdStartTherapy(kind="cbt_mbsr")` (`3m` program) | `0.25x` median wage/mo (`0.08x` with `health_plan_plus` or universal healthcare); `+4 BW` | `-2.5/mo` perm during 3m course | Post-course `-10%` stressor attenuation (`BufferMult`) for `6m` (`19w+` stability, [Khoury et al., 2015](https://doi.org/10.1016/j.jpsychores.2015.03.009)) | Grounded in [Richardson & Rothstein (2008)](https://doi.org/10.1037/1076-8998.13.1.69) (`d=0.526`). Completion can replace 1 maladaptive `v0.10.2` coping trait with a healthy coping trait. `6m` cooldown post-completion. |
| `rec_couples_counseling` | `v0.12.1` | `CmdStartTherapy(kind="couples")` (`3m` program) | `0.30x` median wage/mo; `+4 BW` | `-2.0/mo` stress + `-8.0/mo` relationship `Strain` (`-24` total) | Restores `SupportivePartner` buffer (`-10%`) once `Strain < 40` | Grounded in [Roddy et al. (2020)](https://doi.org/10.1037/ccp0000514) (`g=1.12`, stronger gain when baseline `Strain >= 50`). `12m` cooldown. |
| `rec_sabbatical` | `v0.11.0` | `CmdStartSabbatical(months=6..12)` | Unpaid (`$0` salary; preserves rung, employer, tenure); frees full job `BW` | `S_amb -> 12`, `-2.8/mo` recovery (`-3.4/mo` if abroad), `+1.0 HP/mo`, clears `ChronicBurnout` | `-8.0` / `2.0m` / `4m` post-return afterglow ([Davidson et al., 2010](https://doi.org/10.1037/a0020068)) | Requires `TenureMonths >= 24` and `Stress >= 55 || ChronicBurnout`; `36m` cooldown; employer approval roll (`base 75%` in EU/DEU/SGP, `55%` in USA). |
| `rec_voluntary_resign` | `v0.8.2` | `CmdResignJob` (`V082` spec) | `$0` severance; frees job `BW` | `-4.0` immediate (only if `Stress >= 40`) | None (if unemployed without savings, `S_amb` rises toward `42` after `2m` grace) | `6m` cooldown on resign-relief (`0` relief if `TenureMonths < 6` to block hire-resign cycling). |
| `rec_hobby_exercise` | `v0.11.2` | Active Sport / Fitness hobby (`WHO 150–300m/wk`) | Low club/gear upkeep (`0.04x` wage); `+6 BW` | Passive `-0.35/mo` main effect + `+0.25 HP/mo` | Passive `-6%` stressor attenuation (`BufferMult`) | Grounded in [WHO (2020)](https://doi.org/10.1136/bjsports-2020-102955) & [Singh et al. (2023)](https://doi.org/10.1136/bjsports-2022-106195) (`d=-0.60` distress). Max `1` physical slot counts toward stress relief. |
| `rec_hobby_creative` | `v0.11.2` | Creative / Mastery / Flow hobby (Music, Writing, Chess, Arts) | `0.03x` wage; `+5 BW` | Passive `-0.25/mo` main effect (`-0.35/mo` at Age `65+`, [Mak et al., 2023](https://doi.org/10.1038/s41591-023-02506-1)) | Passive `-5%` stressor attenuation; skill milestone awards `-4.0` one-shot | Grounded in [Pressman et al. (2009)](https://doi.org/10.1097/PSY.0b013e3181ad7978) & [Sonnentag & Fritz (2007)](https://doi.org/10.1037/1076-8998.12.3.204) mastery recovery. Max `1` creative slot counts. |
| `rec_pet_companion` | `v0.11.0` | `CmdAdoptPet` (Dog / Cat) | Upkeep `0.04x–0.07x` wage/mo + periodic vet bills; `+3 BW` | Passive `-0.20/mo` main effect (`+0.10 HP/mo` dog) | Passive `-5%` cortisol/stressor attenuation ([Beetz et al., 2012](https://doi.org/10.3389/fpsyg.2012.00234)) | Non-stacking (`1` pet buffer max regardless of pet count); balanced by vet costs & `+10` mourning shock at age 10–16 ([Scoresby et al., 2021](https://doi.org/10.3390/vetsci8120332)). |
| `rec_housing_upgrade` | `v0.15.0` | Buy Primary Home or upgrade `HousingQuality` (`condition >= 70%`) | Down payment / mortgage / maintenance | Passive `-0.15/mo` main effect (owned primary) + `-4%` buffer | `-5.0` / `3m` / `6m` one-time afterglow on home purchase or tier upgrade | Grounded in [Pevalin et al. (2017)](https://doi.org/10.1016/j.ypmed.2017.09.020). Condition `< 40%` cancels buffer and inflicts `+0.6/mo` stress. `24m` upgrade afterglow cooldown. |
| `rec_cultural_civic_win` | `v0.14.1` / `v0.17.2` | Work & Travel / Cultural Exchange abroad stay (`v0.14.1`); Winning elected Civic Office (`v0.17.2`) | Travel / campaign escrow | `-6.0` (exchange) / `-7.0` (election victory) | `-5.0` / `3m` / `6m` (exchange); `-6.0` / `3m` / `6m` (election win, quickly balanced by office `BW` & scrutiny) | Exchange `18–35` once per host country; election aligned to 48m `NextElectionTick`. |

### 3.4 Trait, Attribute & Coping Synergies (`v0.10.2`+)

Extending `internal/domain/modern/aptitude.go:151-175, 389-435`:

| Trait / Attribute Category | Trait ID | Release | Effect on `StressRecoverMult` | Effect on `BufferMult` (Incoming Stressors) | Trade-Off / Side Effect |
| :--- | :--- | :---: | :---: | :---: | :--- |
| **Innate Attribute** | `WIL` (`1..20`) | Live (`v0.5.0`) | `+(WIL - 10) * 0.025` | `-(WIL - 10) * 0.010` *(new `v0.10.2`, via `StressGainMult`)* | Also sets `PersonalBandwidthCap` (`80..115`, `aptitude.go:194`) |
| **Congenital** | `calm` / `high_strung` | Live (`v0.5.0`) | `+0.15` / `-0.12` | `-0.15` / `+0.18` (in `StressGainMult`) | Birth-seeded; `calm` lowers peak ambition spikes |
| **Earned Positive** | `disciplined` (`EarnedDisciplined`) | Live (`v0.7.0`), wired `v0.10.2` | `+0.06` | `-0.04` | Requires sustained tenure/rung or 2+ degrees (`aptitude.go:420`) |
| **Earned Positive** | `athletic` (`EarnedAthletic`) | Live (`v0.7.0`), wired `v0.10.2` | `+0.08` | `-0.04` | Lost if `Health < 85` or `ChronicBurnout` (`aptitude.go:404`) |
| **Earned Positive** | `resilient` *(new)* | `v0.10.2` | `+0.10` | `-0.07` | Earned by recovering cleanly from Tier-2+ Stress Break or bankruptcy without maladaptive coping |
| **Earned Positive** | `community_pillar` *(new)* | `v0.13.0` / `v0.17.2` | `+0.05` | `-0.05` | Earned at `Reputation >= 60` + `>= 4` strong contacts (`Strength >= 70`) or civic/community service |
| **Earned Negative** | `anxious` (`EarnedAnxious`) | Live (`v0.7.0`), wired `v0.10.2` | `-0.12` | `+0.08` (`StressGainMult` penalty) | Triggered by `Stress >= 68` or `ChronicBurnout` (`aptitude.go:427`); curable via `rec_therapy_cbt` |
| **Coping — Healthy** *(3-tier Break `55/78/95`)* | `coping_journaling` | `v0.10.2` | `+0.08` | `-0.03` | `+2 BW` active reflection habit; unlocks `-4` quarterly reflection action |
| **Coping — Healthy** | `coping_exercise_outlet` | `v0.10.2` | `+0.10` | `-0.04` | `+4 BW`, `+0.15 Health/mo`; requires `Health >= 40` and non-`lame` |
| **Coping — Healthy** | `coping_confidant` | `v0.10.2` | `+0.06` | `-0.06` (only if `>= 1` contact `Strength >= 70`) | Boosts social interaction relief by `+25%`; nullified if isolated |
| **Coping — Maladaptive** *(3-tier Break `55/78/95`)* | `coping_comfort_spending` | `v0.10.2` | `0` | `0` | Instant `-9` relief button (`6m` CD) costing `0.60x` monthly median wage + DR (`alpha=0.65`) |
| **Coping — Maladaptive** | `coping_workaholic_numbing` | `v0.10.2` | `-0.10` | `-0.05` (short-term work suppression) | `+1.5` `career.Performance/mo`, but `+12` relationship `Strain/yr` and `+0.35/mo` hidden health wear |
| **Coping — Maladaptive** | `coping_substance_use` | `v0.10.2` -> `v0.11.1` | `-0.08` | `0` | Instant `-11` relief on first use, rapid tolerance decay (`f_DR` with `alpha=0.85, floor=0.10`), hooks directly into `v0.11.1` addiction/relapse & WHO health erosion |
| **Coping — Maladaptive** | `coping_cynical_detachment` | `v0.10.2` | `+0.04` | `-0.04` | `-0.40/mo` friend/partner `Strength` decay & `-4` `Reputation` on break; erodes social buffers over time |

*Hard Clamps (`aptitude.go`):* Combined `EffectiveStressRecoverMult` is clamped to `[0.65, 1.50]`; combined `BufferMult` across all traits + social + hobby + pet + housing + therapy is hard-floored at **`0.65`** (maximum `35%` total stressor attenuation).

---

## 4. Anti-Exploit Guardrails, Core Formulas & Equilibrium Proof

### 4.1 Four-Layer Anti-Exploit Guardrail Architecture

1. **Engine-Level Command Cooldowns (`internal/sim`):**
   Persist `CommandCooldowns map[string]kernel.Tick` on `PersonComponent` (iterated only via sorted keys during serialization, checked inside `Plan()` for full TUI/bot/headless parity):
   - `social_action:deepen_bond:<targetID>`: **`1` tick** per target; **global `social_relief` cap `-4.0 Stress/month`** across ALL contacts (a 2nd `deepen_bond` on a different contact in the same month still raises `Trust`, but grants **`0` Stress relief**!).
   - `run_campaign:job_hunt` / `run_campaign:venture_pitch`: **`6` ticks** (`commands_education.go:671`).
   - `opportunity:pass`: reduce pass relief from `-3` (`-4`) to **`-1.0`** ONLY on organically spawned opportunities; **`0.0` relief** on `camp_*` campaign-generated cards! This turns Exploit E2 from `-4` net gain into `+5` net stress cost.
   - `buy_item` non-credential duplicate guard (`commands_career_v08.go:116`): reject duplicate purchase of any owned durable item across ALL categories (`gear`, `transport`, `health`, `utility`, `luxury`, `credential`).
   - **Durable Item Stress Modifier Cap:** Wiring `ws.Modifiers.EvalValue` on `core:stat:stress` evaluates durable item modifiers under a dedicated `item_stress_cap = -5.0` ceiling (e.g., `commuter_car` `-2.5` + `solar_backup` `-2.5` = `-5.0` max, down from dead `-4` + `-6`), preventing item stacking from trivializing stress.
   - **Auto-Downgrade on Upkeep Shortfall (`household/system.go:605`, `v0.10.2`):** Failed monthly upkeep immediately skips Lifestyle stress/health bonuses AND triggers automatic lifestyle downgrade (`Luxury -> Comfortable -> Modest -> Frugal`) on 2nd consecutive shortfall, closing Exploit E3.
   - **Crisis Storylet Rebalance (`packs/modern-2026/storylets.yaml`, `v0.10.1`/`v0.10.2`):** Replace one-click `-24` retreat wipes (`burnout_warning`, `stress_overwork_crisis`) with `-8` immediate + `-6` `3m` afterglow + mandatory `FocusRecover` switch (or `rec_sabbatical` offer), closing Exploit E5.
   - **`FocusRecover` Career Opportunity Cost (`career/system.go:455`, `v0.10.2`):** While employed under `FocusRecover`, `career.Performance = clamp(career.Performance - 1.2, 0, 100)` per month (zero layoff if `Performance >= 40`, but blocks `>= 70` annual merit raises and slows promotions).

2. **Channel Diminishing Returns (`Hedonic Habituation`):**
   Every repeatable relief channel $c$ tracks rolling habituation load $u_c \ge 0$ (decays monthly via $u_c \leftarrow u_c \cdot \lambda_c$ with $\lambda_c = 0.80$, i.e., `~3.1m` half-life; increments by $+1.0$ on each activation):
   $$f_{\text{DR}}(u_c) = \max\!\left(f_{\min}, \; \frac{1}{1 + \alpha_c \cdot u_c^{\gamma_c}}\right)$$
   Default calibration ($\alpha_c = 0.45$, $\gamma_c = 1.25$, $f_{\min} = 0.15$):
   - Fresh use ($u_c = 0$): `100%`
   - 2nd use quickly ($u_c = 1.0$): `69.0%`
   - 3rd use ($u_c = 2.0$): `48.3%`
   - 4th use ($u_c = 3.0$): `36.0%`
   - Chronic overuse ($u_c \ge 6.0$): `15.0%` floor (`10.0%` for maladaptive coping).

3. **Per-Tick Relief Ceilings:**
   - **Repeatable Active Channels Cap:** `MaxMonthlyRepeatableRelief = 10.0` points/tick (sum across `social_action`, `opportunity_pass`, `hobby_burst`, `coping_action`, `therapy`).
   - **Global Single-Tick Relief Cap:** `MaxMonthlyTotalRelief = 22.0` points/tick (including simultaneous one-time milestones like graduation + marriage + job offer).
   - **Active Afterglow Cap:** `MaxStackedAfterglow = -16.0` points (`ws.Modifiers` total across all active afterglows).
   - **Passive Main-Effect Cap:** `MaxMonthlyPassiveMainEffect = 1.00` point/tick (sum across lifestyle, social network, hobbies, pet, housing), active ONLY while `BaseStress > max(0, AmbientStress - 10)`.

4. **Realistic Adult Ambient Stress Baseline (`ComputeAmbientStress`):**
   Fixes `ambientStress = 0.0` in `household/system.go:418-429`:
   - Age `0–5`: `4.0`
   - Age `6–11` / `12–17` enrolled: `10.0` / `16.0` (`+4.0` if non-recover Focus)
   - University student (`18+`): `22.0` (`+6.0` if simultaneously employed)
   - Employed adult (`Rung r` in `1..7`): `24.0 + 3.0 * float64(r)` (`27` Entry -> `33` Mid/Senior -> `39` Lead/Dir -> `45` Exec)
   - Self-managed Business Founder (`k` self-managed firms): `38.0 + 6.0 * float64(k - 1)` (takes `max` with employment if both)
   - Unemployed adult (seeking work / no severance): `42.0` (`28.0` while on Garden Leave / paid severance)
   - Burnout Sabbatical (`v0.11.0`): `12.0`
   - Retired (`pc.Retired`): `18.0` if financially secure (`NW >= 10x` annual living cost or pension `>= 75%` living cost), else `30.0`
   - Incarcerated: `55.0`

### 4.2 Closed-Form Equilibrium Proof Across All 7 Archetypes

Let $S_b$ be `BaseStats["core:stat:stress"]`, $S_{\text{amb}}$ be ambient stress, $M_{\text{buf}} \in [0.65, 1.00]$ be the resilience attenuation multiplier, $M_{\text{rec}} \in [0.65, 1.50]$ be `EffectiveStressRecoverMult`, and $D_{\text{main}} \in [0, 1.00]$ be capped passive main-effect drain.

Monthly tick update for `BaseStress` (when `BW <= Cap` and not `FocusRecover`):
- **Ornstein-Uhlenbeck Homeostasis:**
  - If $S_b > S_{\text{amb}}$: $\Delta S_{\text{OU}} = -0.045 \cdot (S_b - S_{\text{amb}}) \cdot M_{\text{rec}}$
  - If $S_b < S_{\text{amb}}$: $\Delta S_{\text{OU}} = +0.060 \cdot (S_{\text{amb}} - S_b) \cdot M_{\text{gain}}$
- **Active `FocusRecover` (`BW <= Cap`):**
  - $\Delta S_{\text{rec}} = -(2.2 + 0.025 \cdot S_b) \cdot M_{\text{rec}}$ (can push below $S_{\text{amb}}$, down to `max(0, S_amb * 0.25)` while employed, or `0` on sabbatical/retired) + `-1.2/mo` `career.Performance`.
- **Effective Stress (HUD, Burnout Wear & 3-Tier Stress Breaks):**
  $$S_{\text{eff}} = \text{clamp}_{[0, 100]}\!\Big(S_b + \max\!\big(-16.0, \sum A_i(t)\big) + \max\!\big(-5.0, \Delta_{\text{items}}\big)\Big)$$

At steady state ($S_b^* > S_{\text{amb}}$), setting net monthly inflow $I_{\text{net}} = I_{\text{raw}} \cdot M_{\text{buf}} - R_{\text{ep}}$ (where $R_{\text{ep}}$ is annualized episodic permanent relief from vacations/milestones) equal to passive drainage $D_{\text{main}} + 0.045 \cdot (S_b^* - S_{\text{amb}}) \cdot M_{\text{rec}}$ gives:

$$S_b^* = S_{\text{amb}} + \frac{I_{\text{net}} - D_{\text{main}}}{0.045 \cdot M_{\text{rec}}}, \qquad S_{\text{eff}}^* = S_b^* + \bar{A} + \Delta_{\text{items}}$$

#### Equilibrium Verification Table (`WIL = 10`, $M_{\text{rec}} = 1.0$)

| Archetype (Mid-Career Age 30–45) | $S_{\text{amb}}$ | Raw Inflow $I_{\text{raw}}/m$ | $M_{\text{buf}}$ | $I_{\text{net}}/m$ (post-ep.) | $D_{\text{main}}/m$ | $S_b^*$ | $\bar{A} + \Delta_{\text{items}}$ | **$S_{\text{eff}}^*$ Steady-State** | Locked `BALANCE_METHODOLOGY_RESEARCH.md` Target |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: | :---: |
| **1. Balanced Salaried** (Rung 3, married, friends, exercise, 1 vac/yr) | `33.0` | `2.40` | `0.80` | `1.42` | `0.85` | `45.7` | `-4.0` | **`41.7`** (`34–54` wave) | `p50 = 40–48` (`[35, 60]` envelope) |
| **2. Max-Buffered Exec** (Rung 4, spouse+friends+pet+home+hobby+4 vac/yr+items) | `36.0` | `2.50` | `0.65` *(floor)* | `0.93` | `1.00` *(cap)* | `34.8` | `-8.5` | **`26.3`** *(cannot hit 0!)* | `p10 = 22–28` (zero triviality) |
| **3. Career Grinder** (Rung 5, `BW=112` overload, `FocusGrind`, thin social) | `39.0` | `5.44` | `0.94` | `5.01` | `0.25` | `100` *(breaks at 55/78/95)* | `-2.0` | **Hits Tier-2 in `11m`; recovers `80->48` in `5m` via `FocusRecover`+CBT+vac** | `55–75%` burnout rate, non-lethal spiral |
| **4. Risk-Taking Founder** (1 self-managed biz, volatile rivals) | `38.0` | `3.70` | `0.88` | `2.85` | `0.55` | `89` *(without GM)* / `52` *(with GM)* | `-3.0` | **`62–76` scaling -> `~46` post-GM** | `40–60%` burnout rate |
| **5. Frugal Investor** (Rung 2–3, low BW, disciplined, steady habits) | `30.0` | `1.85` | `0.82` | `1.18` | `0.70` | `40.7` | `-3.5` | **`37.2`** | `5–15%` burnout rate |
| **6. Hedonist / Slacker** (Rung 1, `FocusRecover` frequent, low saving) | `27.0` | `1.30` | `0.90` | `0.95` | `0.45` | `24.0` | `-2.0` | **`22.0`** *(spikes to `52` on arrears/bankruptcy)* | `< 5%` burnout, `25–45%` bankruptcy |
| **7. Adversarial Exploit Bot** (attempts E1–E6 while maxing wealth) | `39.0` | `4.60` | `0.85` | `3.50` | `0.60` | `95+` | `-5.0` | **Breaks triggered (`>25%` burnout)** | `> 20%` burnout sanity ceiling |
| **8. Secure Retiree (Age 65)** (Retired, hobby, partner/friends) | `18.0` | `1.10` | `0.78` | `0.75` | `0.65` | `20.2` | `-2.5` | **`17.7`** (`24–38` w/ health/bereavement) | Age 65 `p10/p50/p90 = 18 / 34 / 56` |

**Recovery Time Proof (No Unrecoverable `100`-Stress Spirals):**
An actor at `BaseStress = 95` with `ChronicBurnout` who switches to `FocusRecover` (`BW <= Cap - 10`) + takes 1 domestic vacation (`-3` perm, `-6` afterglow) + starts 3m CBT (`-2.5/mo`):
- Month 1: `Base 95 -> 95 - (2.2 + 0.025*95) - 3.0 - 2.5 = 84.9`; `Effective = 78.9` (exits Tier-3 immediately!).
- Month 2: `Base 84.9 -> 78.1`; `Effective = 75.1`.
- Month 3: `Base 78.1 -> 71.4`; `Effective = 71.4`.
- Month 4–6 (with CBT `-10%` buffer or `rec_sabbatical`): `Base` drops below `40` by Month 6–8, clearing `ChronicBurnout` (`household/system.go:481`) while incurring realistic `3–6` months of career/income opportunity cost.

---

## 5. Compact Go Data Model & Pure Functions (DAG-Compliant)

All structs and pure functions reside in `internal/domain/modern/stress_relief.go` (importing ONLY `internal/kernel`), honoring `AGENTS.md` §1 (`internal/systems/*` never import each other; cross-system milestones communicate via `kernel.EventBus`).

```go
package modern

import (
	"cmp"
	"math"
	"slices"

	"cmp"
	"math"
	"slices"

	"worldline/internal/kernel"
)

const (
	MaxMonthlyRepeatableRelief  = 10.0
	MaxMonthlyTotalRelief       = 22.0
	MaxStackedAfterglow         = -16.0 // negative offset cap on core:stat:stress
	MaxItemStressModifier       = -5.0  // negative offset cap across durable items
	MaxMonthlyPassiveMainEffect = 1.00
	MinStressorBufferMult       = 0.65  // max 35% attenuation of incoming stressors
)

// ReliefEventShock describes a discrete positive life event or recovery action shock.
// All delta magnitudes are negative (stress reduction) or zero.
type ReliefEventShock struct {
	ID              string         `json:"id"`
	Channel         string         `json:"channel"`          // "" = one-shot milestone (no DR), else e.g. "vacation", "social_bond"
	ImmediateDelta  float64        `json:"immediate_delta"`  // permanent BaseStats["core:stat:stress"] shift (<= 0)
	AfterglowPeak   float64        `json:"afterglow_peak"`   // initial decaying Modifier offset (<= 0)
	HalfLifeMonths  float64        `json:"half_life_months"` // exponential decay half-life in ticks
	MaxMonths       int            `json:"max_months"`       // hard cutoff tick horizon
	DRAlpha         float64        `json:"dr_alpha"`         // default 0.45 for repeatable channels
	DRGamma         float64        `json:"dr_gamma"`         // default 1.25
	DRFloor         float64        `json:"dr_floor"`         // default 0.15 (0.10 maladaptive)
	Source          kernel.TextRef `json:"source"`
}

// ActiveAfterglow stores one decaying hedonic adaptation / vacation fade-out entry on PersonComponent.
// Maintained strictly sorted by ID for bit-exact JSON snapshots and determinism.
type ActiveAfterglow struct {
	ID             string         `json:"id"`
	CurrentOffset  float64        `json:"current_offset"` // strictly <= 0
	HalfLifeMonths float64        `json:"half_life_months"`
	ExpiresAt      kernel.Tick    `json:"expires_at"`
	Source         kernel.TextRef `json:"source"`
}

// ReliefChannelUsage tracks habituation load for one repeatable channel (sorted slice on PersonComponent).
type ReliefChannelUsage struct {
	Channel string  `json:"channel"`
	Load    float64 `json:"load"` // decays monthly by 0.80; +1.0 per activation
}

// PassiveStressBuffer summarizes ongoing monthly protective factors evaluated by household.System.
type PassiveStressBuffer struct {
	PartnerAtten  float64 // up to 0.10 (Spouse/Exclusive Strength>=60 && Strain<40)
	SocialAtten   float64 // up to 0.08 (Close friends/family, capped)
	HobbyAtten    float64 // up to 0.11 (max 1 exercise 0.06 + 1 creative 0.05)
	PetAtten      float64 // up to 0.05 (max 1 pet)
	HousingAtten  float64 // up to 0.04 (Owned Primary condition>=70%)
	TherapyAtten  float64 // up to 0.10 (6m post-CBT residual buffer)
	TraitAtten    float64 // net from disciplined/athletic/resilient/community_pillar/coping
	MainEffectSum float64 // raw monthly passive relief before MaxMonthlyPassiveMainEffect cap
}

// BufferMult returns the bounded incoming stressor multiplier in [MinStressorBufferMult, 1.00].
func (b PassiveStressBuffer) BufferMult() float64 {
	total := b.PartnerAtten + b.SocialAtten + b.HobbyAtten + b.PetAtten + b.HousingAtten + b.TherapyAtten + b.TraitAtten
	return clampApt(1.0-total, MinStressorBufferMult, 1.0)
}

// CappedMainEffect returns passive monthly relief bounded by MaxMonthlyPassiveMainEffect.
func (b PassiveStressBuffer) CappedMainEffect() float64 {
	return clampApt(b.MainEffectSum, 0.0, MaxMonthlyPassiveMainEffect)
}

// DiminishingReturnsFactor computes hedonic habituation scaling for repeatable channel load u >= 0.
func DiminishingReturnsFactor(load, alpha, gamma, floor float64) float64 {
	if load <= 0 || alpha <= 0 {
		return 1.0
	}
	if gamma <= 0 {
		gamma = 1.25
	}
	if floor <= 0 {
		floor = 0.15
	}
	f := 1.0 / (1.0 + alpha*math.Pow(load, gamma))
	return clampApt(f, floor, 1.0)
}

// EffectiveReliefResult is the pure read-only output consumed identically by Plan() and Execute().
type EffectiveReliefResult struct {
	AppliedImmediate float64 // <= 0, post-DR and post-monthly-cap
	AppliedAfterglow float64 // <= 0, post-DR
	DRFactor         float64 // [floor, 1.0] for transparent Action Preview provenance
}

// ComputeEffectiveRelief computes exact deterministic immediate and afterglow relief without mutating state.
func ComputeEffectiveRelief(
	shock ReliefEventShock,
	channelLoad float64,
	monthlyRepeatableUsed float64,
	monthlyTotalUsed float64,
) EffectiveReliefResult {
	dr := 1.0
	isRepeatable := shock.Channel != ""
	if isRepeatable {
		alpha := shock.DRAlpha
		if alpha <= 0 {
			alpha = 0.45
		}
		dr = DiminishingReturnsFactor(channelLoad, alpha, shock.DRGamma, shock.DRFloor)
	}
	rawImm := math.Abs(shock.ImmediateDelta) * dr
	remGlobal := math.Max(0, MaxMonthlyTotalRelief-monthlyTotalUsed)
	if isRepeatable {
		remRep := math.Max(0, MaxMonthlyRepeatableRelief-monthlyRepeatableUsed)
		if remRep < remGlobal {
			remGlobal = remRep
		}
	}
	appliedImm := math.Min(rawImm, remGlobal)
	appliedGlow := -math.Abs(shock.AfterglowPeak) * dr
	return EffectiveReliefResult{
		AppliedImmediate: -appliedImm,
		AppliedAfterglow: appliedGlow,
		DRFactor:         dr,
	}
}

// DecayAfterglows advances all active afterglows by 1 tick, prunes expired/negligible entries,
// and returns the remaining sorted slice plus the capped total ModifierStack offset in [MaxStackedAfterglow, 0].
func DecayAfterglows(glows []ActiveAfterglow, now kernel.Tick) ([]ActiveAfterglow, float64) {
	kept := make([]ActiveAfterglow, 0, len(glows))
	sum := 0.0
	for _, g := range glows {
		if g.ExpiresAt > 0 && now >= g.ExpiresAt {
			continue
		}
		hl := g.HalfLifeMonths
		if hl <= 0 {
			hl = 2.0
		}
		nextVal := g.CurrentOffset * math.Pow(0.5, 1.0/hl)
		if nextVal > -0.25 { // prune negligible tail (< 0.25 stress pts)
			continue
		}
		g.CurrentOffset = nextVal
		kept = append(kept, g)
		sum += nextVal
	}
	slices.SortFunc(kept, func(a, b ActiveAfterglow) int { return cmp.Compare(a.ID, b.ID) })
	return kept, math.Max(MaxStackedAfterglow, sum)
}
```

### 5.1 `PersonComponent` & `EventBus` Integration Summary

- **New Fields on `modern.PersonComponent` (`internal/domain/modern/components.go`):**
  - `CommandCooldowns map[string]kernel.Tick` *(or sorted `[]CommandCooldownEntry` for canonical JSON)*
  - `ActiveAfterglows []ActiveAfterglow`
  - `ReliefUsage []ReliefChannelUsage`
  - `MonthlyRepeatableReliefUsed float64` / `MonthlyTotalReliefUsed float64` *(zeroed at start of each `household.System.Tick`)*
  - `UnemployedMonths int` *(incremented monthly when adult without job/enrollment; reset on hire)*
  - `CopingTraits []string` *(max 2 active coping traits from 3-tier breaks / therapy)*
  - `TherapyBufferUntilTick kernel.Tick`
- **New `EventBus` Payloads (`internal/domain/modern/events.go`):**
  - `EventContractPaidOff` (emitted by `accounting.System` when `student_loan:*` or `mortgage` reaches `ExpiresAt` with `MissedStreak == 0` and `ArrearsAmount == 0`, replacing silent deactivation in `kernel.ContractStore.Expire`)
  - `EventReliefShock` (generic cross-system relief event consumed by `household.System` so `career`, `business`, `social`, `accounting`, `health`, and `hobbies` systems never import `household`)
- **ModifierStack Projection (`internal/sim/queries.go:778` & `internal/systems/household/system.go:381`):**
  - `household.System` publishes two capped aggregate modifiers on `core:stat:stress`: `afterglow:<actorID>` (clamped `[MaxStackedAfterglow, 0]`) and `item_stress_cap:<actorID>` (replaces raw unbounded item modifiers or clamps item sum to `[MaxItemStressModifier, 0]`).
  - `QueryHUD`, `household.System` burnout/wear checks, and `events.System` storylet thresholds all evaluate `EffectiveStress = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:stress", actor.BaseStats["core:stat:stress"], 0, 100, true)`.

---

## 6. Exact Phased Release Mapping (`v0.8.2` – `v0.19.1`)

| Release | Scope Delivered from This Specification | Target Packages / Files |
| :--- | :--- | :--- |
| **`v0.8.2`** *(In Progress)* | `CmdResignJob` voluntary exit relief (`-4` if `Stress >= 40 && Tenure >= 6m`) with `6m` resign-relief cooldown. | `internal/sim/commands_career_v08.go` |
| **`v0.9.0`** | Academic paper (`-3`) & TechWaves patent (`-6` + `8m` afterglow) relief shocks; expanded 6 safety-critical license pass shocks (`ATPL`, `Architect`, `Clinical Psych`, `Vet`, `Allied Health`, `Teaching`). | `internal/sim/commands_modern.go`, `internal/domain/modern/stress_relief.go` |
| **`v0.10.1`** | Rebalance crisis storylets (`burnout_warning`, `stress_overwork_crisis`: cap instant relief to `-8` + afterglow); fix `applyAmbientChoice` trait-stress parity; add negative/balanced youth storylet outcomes. | `packs/modern-2026/storylets.yaml`, `internal/systems/events/system.go` |
| **`v0.10.2`** *(Core Foundation — Balance Pass #1)* | **Ship full `stress_relief.go` engine:** `ReliefEventShock`, `ActiveAfterglow`, `PassiveStressBuffer`, `DiminishingReturnsFactor`, `ComputeAmbientStress`, OU homeostasis, `EffectiveStressRecoverMult`; **close all 7 exploits (E1–E7)** (`CommandCooldowns`, `deepen_bond` cap, `run_campaign` 6m CD, `opportunity:pass` fix, unpaid `Luxury` auto-downgrade, `FocusRecover` `-1.2/mo` performance cost, non-credential duplicate item block + `-5.0` item stress cap wired into `EvalValue`); **wire all 12 missing positive milestones** (marriage, birth dual-valence, graduation, honors, license pass, re-employment duration scaling, promotion/raise/RSU, debt payoff via `EventContractPaidOff`, business profitability & exit, retirement, trial acquittal); **3-tier Stress Break (`55/78/95`) Healthy vs. Maladaptive Coping Traits** + earned trait stress hooks (`disciplined`, `athletic`, `resilient`, `anxious`). | `internal/domain/modern/{stress_relief,aptitude,components,events}.go`, `internal/systems/{household,career,social,business,accounting}/system.go`, `internal/sim/{commands_modern,commands_social,commands_career_v08,commands_education,commands_business,commands_legal,lifereview,queries}.go` |
| **`v0.11.0`** | `CmdTakeVacation` (domestic `2m` fade / international `4m` fade), `CmdStartTherapy` (CBT/MBSR 3m course + `6m` residual buffer + coping swap), `CmdStartSabbatical` (`6–12m` unpaid, rung-preserving), `CmdAdoptPet` (companionship buffer + vet cost + age 10–16 mourning). | `internal/systems/health`, `internal/sim/commands_health.go`, `packs/modern-2026/` |
| **`v0.11.1`** | Wire maladaptive `coping_substance_use` directly into smoking/alcohol/substance tolerance-capped relief and exponential relapse mechanics. | `internal/systems/{health,events}` |
| **`v0.11.2`** | Active Sport/Fitness (`-0.35/mo`, `-6%` buffer) & Creative/Flow (`-0.25/mo`, `-5%` buffer, elder boost) hobbies + hobby milestone bursts; **Balance Checkpoint #2** soak verification. | `internal/systems/hobbies`, `tools/balance` |
| **`v0.12.0` – `v0.12.1`** | Courtship milestones (`rel_fall_in_love`, `rel_cohabit`, `rel_anniversary`, `rel_friend_reunion`); `Strain`-gated `SupportivePartner` buffer (`Strain < 40`); Couples Counseling (`-24` `Strain`, `g=1.12`). | `internal/systems/social`, `internal/sim/commands_social.go` |
| **`v0.13.0` – `v0.13.1`** | Priority Social Circles replacing manual `deepen_bond` spam; `community_pillar` earned trait; Adoption (`rel_child_birth_adopt`) & parental-leave infant-stress mitigation. | `internal/systems/{social,household}` |
| **`v0.14.1`** | Wire `cultural_exchange` abroad stay relief + cross-border travel detachment bonus. | `internal/systems/migration`, `internal/sim/commands_migration.go` |
| **`v0.15.0` – `v0.15.1`** | Housing quality/ownership buffer (`Pevalin et al. 2017`) + condition `< 40%` stress penalty + home-upgrade afterglow (`-5.0`, `6m`); expanded shop items sharing the `-5.0` item stress cap. | `internal/systems/housing`, `packs/modern-2026/items.yaml` |
| **`v0.16.2`** | State pension / retirement wrapper adequacy feeding `fin_retirement_fire` (`S_amb = 18` secure vs `30` underfunded). | `internal/systems/{career,accounting}`, `internal/sim/lifereview.go` |
| **`v0.17.2`** | Electoral / civic victory relief shock (`-7.0` + `6m` afterglow) balanced against civic office `BW` & media scrutiny. | `internal/systems/politics`, `internal/sim/commands_politics.go` |
| **`v0.19.1`** | Final `N = 10,000` Monte Carlo empirical lock verifying full-lifespan `p10/p50/p90` Stress & Burnout envelopes across all 7 archetypes. | `tools/balance` |

---

## 7. Pre-Mortem Failure-Mode Stress Test

| Failure Mode | Trigger Scenario | Quantitative Risk | Mitigation Embedded in Spec |
| :--- | :--- | :--- | :--- |
| **F1: Buffer Saturation Collapse (`Stress -> 0`)** | Late-game wealthy player stacks spouse + friends + pet + home + exercise + creative hobby + luxury + items + vacations. | Without caps, combined passive drains reach `-2.5/mo` and buffers `-60%`, collapsing Stress to `0`. | Hard `MinStressorBufferMult = 0.65`, hard `MaxMonthlyPassiveMainEffect = 1.00`, `MaxItemStressModifier = -5.0`, upward OU pull toward `S_amb` (`24 + 3*Rung`), and vacation DR (`alpha=0.45`). Verified steady-state `>= 26.3`. |
| **F2: Dual-Valence Childbirth Inversion** | Infant care stress (`+1.4/mo` + `+10 BW`) overwhelms a low-income single parent immediately at Tick 0 of birth. | Player hits Tier-2 break within 2 months of having a child, feeling punitive rather than joyful. | `-8.0` immediate + `-10.0` `12m` afterglow cushions Year 1 while infant care ramps up; parental leave (`v0.13.1`) halves infant stress; `3rd+` child scales down joy burst (`0.5x`) matching [Myrskylä & Margolis (2014)](https://doi.org/10.1007/s13524-014-0321-x). |
| **F3: Resign -> Rehire Relief Farming** | Player repeatedly resigns (`-4`) and takes entry-level job (`-4..-13`) to farm stress relief. | Would turn employment churn into a free recovery loop. | `CmdResignJob` relief requires `TenureMonths >= 6` + `6m` cooldown; `career_land_job_unemp` requires `UnemployedMonths >= 1` + `6m` cooldown (`job_switch` gives `-2` max). |
| **F4: Plan vs. Execute Preview Desync** | Action Preview shows `-6 Stress` on a vacation, but DR or monthly cap reduces actual execution to `-2.1`. | Breaks `AGENTS.md` two-phase contract (`Plan.GuaranteedDeltas == Execute`). | `ComputeEffectiveRelief()` is pure and read-only; called identically in `Plan()` and `Execute()`, displaying `DRFactor` directly in preview (e.g., `-3 Stress (69% habituated)`). |
| **F5: Afterglow Decay Surprise Break** | Player sits at `Base = 62, Afterglow = -10 (Eff = 52)`, vacation fades over 2 months, `Eff` crosses `55` triggering Tier-1 Stress Break. | Feels unfair if invisible to player. | Every `ActiveAfterglow` publishes an expiring `kernel.BreakdownItem` in `[i]` Inspect Drawer showing exact remaining offset & expiry tick (`Vacation Afterglow: -6, 2m left`). |

---

## 8. Verification & Test Contract

Every release implementing components of this specification MUST ship with deterministic tests meeting `AGENTS.md` coverage gates (`>= 90%` kernel, `>= 85%` systems/sim):

1. **Exploit Regression Tests (`internal/sim/stress_relief_exploit_test.go`):**
   - `TestDeepenBondSameTickSpamBlocked`: Verify 2nd `deepen_bond` on same target fails `Plan()` (`cooldown`); verify 2nd `deepen_bond` on a *different* target in same tick yields `0` additional stress relief once `social_relief` hits `-4.0/mo`.
   - `TestRunCampaignPassLoopNetPositiveStress`: Verify `CmdRunCampaign(job_hunt)` + passing all 3 cards nets `+5.0` Stress (never negative) and rejects a 2nd campaign within `6` ticks.
   - `TestUnpaidLuxuryAutoDowngradeAndZeroRelief`: Verify `$0`-cash actor on `Luxury` receives `0` lifestyle stress/health bonus and auto-downgrades after consecutive shortfalls.
   - `TestNonCredentialDuplicateItemBlockedAndCapped`: Verify purchasing a 2nd `solar_backup` or `commuter_car` fails `Plan()`, and owning both caps item stress reduction at `MaxItemStressModifier` (`-5.0`) in both `QueryHUD` and `household.System`.
   - `TestResignRehireFarmingBlocked`: Verify resigning with `TenureMonths < 6` grants `0` stress relief and rapid resign/rehire cannot yield net stress reduction.
2. **Domain Unit & Determinism Tests (`internal/domain/modern/stress_relief_test.go`, `internal/systems/household/stress_relief_test.go`):**
   - `TestDiminishingReturnsMonotonicAndFloored`: Assert `f_DR(0) == 1.0`, monotonic decrease for `load = 1..10`, hard floor `0.15`.
   - `TestAfterglowExponentialFadeOutAndCap`: Verify vacation `-10` afterglow decays cleanly to `0` by Month 4, prunes `< 0.25`, and stacking 5 simultaneous afterglows clamps at `MaxStackedAfterglow` (`-16.0`).
   - `TestBufferMultHardFloor`: Verify stacking maximum partner, social, hobby, pet, housing, therapy, and trait buffers never drops `BufferMult` below `0.65`.
   - `TestPlanExecuteParityWithDRAndCaps`: Verify `Plan.GuaranteedDeltas` matches exact post-`Execute` `EffectiveStress` across fresh, habituated, and cap-saturated states.
   - `TestContractPayoffEmitsDebtFreeRelief`: Verify completing final mortgage/student loan payment emits `EventContractPaidOff` and applies debt-free relief (whereas bankruptcy discharge does NOT).
   - `TestDeterminism -count=5`: Bit-exact state hash parity across 600-tick runs with sorted `ActiveAfterglows` and `ReliefUsage`.
3. **Closed-Loop Monte Carlo Balance Gate (`tools/balance -mc -seeds 200 -strict` in `v0.10.2`, `N = 10,000` in `v0.19.1`):**
   - Balanced Archetype `Stress p10/p50/p90` within `±4` pts of locked `BALANCE_METHODOLOGY_RESEARCH.md` envelopes at Ages `18` (`15/28/48`), `30` (`22/40/62`), `45` (`28/48/72`), `65` (`18/34/56`).
   - Max-buffered employed adult `p10 Stress >= 20` (zero `0`-stress triviality).
   - Grinder burnout rate `55–75%`, Balanced `12–25%`, Founder `40–60%`, Exploit Bot `> 20%`.
   - Burnout recovery soak test: `>= 95%` of `Stress = 95` actors switching to `FocusRecover + Vacation/Therapy` clear `ChronicBurnout` within `<= 9` months without dying.

---

## Sources

### Empirical Literature & Public Health Guidelines
- Beetz, A., Uvnäs-Moberg, K., Julius, H., & Kotrschal, K. (2012). *Psychosocial and psychophysiological effects of human-animal interactions: The possible role of oxytocin.* **Frontiers in Psychology**, 3, 234. https://doi.org/10.3389/fpsyg.2012.00234
- Brickman, P., Coates, D., & Janoff-Bulman, R. (1978). *Lottery winners and accident victims: Is happiness relative?* **Journal of Personality and Social Psychology**, 36(8), 917–927. https://doi.org/10.1037/0022-3514.36.8.917
- Bull, F. C., Al-Ansari, S. S., Biddle, S., et al. (2020). *World Health Organization 2020 guidelines on physical activity and sedentary behaviour.* **British Journal of Sports Medicine**, 54(24), 1451–1462. https://doi.org/10.1136/bjsports-2020-102955 | WHO Publication: https://www.who.int/publications/i/item/9789240015128
- Carver, C. S., Scheier, M. F., & Weintraub, J. K. (1989). *Assessing coping strategies: A theoretically based approach.* **Journal of Personality and Social Psychology**, 56(2), 267–283. https://doi.org/10.1037/0022-3514.56.2.267
- Clark, A. E., Diener, E., Georgellis, Y., & Lucas, R. E. (2008). *Lags and leads in life satisfaction: A test of the baseline hypothesis.* **The Economic Journal**, 118(529), F222–F243. https://doi.org/10.1111/j.1468-0297.2008.02150.x
- Cohen, S., & Wills, T. A. (1985). *Stress, social support, and the buffering hypothesis.* **Psychological Bulletin**, 98(2), 310–357. https://doi.org/10.1037/0033-2909.98.2.310
- Davidson, O. B., Eden, D., Westman, M., Cohen-Charash, Y., Hammer, L. B., Kluger, A. N., Krausz, M., Maslach, C., O'Driscoll, M., Perrewé, P. L., Quick, J. C., Rosenblatt, Z., & Spector, P. E. (2010). *Sabbatical leave: Who gains and how much?* **Journal of Applied Psychology**, 95(5), 953–964. https://doi.org/10.1037/a0020068
- de Bloom, J., Kompier, M., Geurts, S., de Weerth, C., Taris, T., & Sonnentag, S. (2009). *Do we recover from vacation? Meta-analysis of vacation effects on health and well-being.* **Journal of Occupational Health**, 51(1), 13–25. https://doi.org/10.1539/joh.K8004
- Di Tella, R., Haisken-De New, J., & MacCulloch, R. (2010). *Happiness adaptation to income and to status in an individual panel.* **Journal of Economic Behavior & Organization**, 76(3), 834–852. https://doi.org/10.1016/j.jebo.2010.01.003
- Grant, R. S., Buchanan, B. E., & Shockley, K. M. (2025). *I need a vacation: A meta-analysis of vacation and employee well-being.* **Journal of Applied Psychology**, 110(7), 887–905. https://doi.org/10.1037/apl0001262
- Hofmann, S. G., Asnaani, A., Vonk, I. J. J., Sawyer, A. T., & Fang, A. (2012). *The efficacy of cognitive behavioral therapy: A review of meta-analyses.* **Cognitive Therapy and Research**, 36(5), 427–440. https://doi.org/10.1007/s10608-012-9476-1
- Holt-Lunstad, J., Smith, T. B., & Layton, J. B. (2010). *Social relationships and mortality risk: A meta-analytic review.* **PLoS Medicine**, 7(7), e1000316. https://doi.org/10.1371/journal.pmed.1000316
- Khoury, B., Sharma, M., Rush, S. E., & Fournier, C. (2015). *Mindfulness-based stress reduction for healthy individuals: A meta-analysis.* **Journal of Psychosomatic Research**, 78(6), 519–528. https://doi.org/10.1016/j.jpsychores.2015.03.009
- Luhmann, M., Hofmann, W., Eid, M., & Lucas, R. E. (2012). *Subjective well-being and adaptation to life events: A meta-analysis.* **Journal of Personality and Social Psychology**, 102(3), 592–615. https://doi.org/10.1037/a0025948
- Mak, H. W., Noguchi, T., Bone, J. K., Wels, J., Gao, K., Kondo, T., Saito, T., & Fancourt, D. (2023). *Hobby engagement and mental wellbeing among people aged 65 years and older in 16 countries.* **Nature Medicine**, 29(9), 2233–2240. https://doi.org/10.1038/s41591-023-02506-1
- Myrskylä, M., & Margolis, R. (2014). *Happiness: Before and after the kids.* **Demography**, 51(5), 1843–1866. https://doi.org/10.1007/s13524-014-0321-x
- Ong, Q., Theseira, W., & Ng, I. Y. H. (2019). *Reducing debt improves psychological functioning and changes decision-making in the poor.* **Proceedings of the National Academy of Sciences (PNAS)**, 116(15), 7244–7249. https://doi.org/10.1073/pnas.1821297116
- Paul, K. I., & Moser, K. (2009). *Unemployment impairs mental health: Meta-analyses.* **Journal of Vocational Behavior**, 74(3), 264–282. https://doi.org/10.1016/j.jvb.2009.01.001
- Pevalin, D. J., Reeves, A., Baker, E., & Bentley, R. (2017). *The impact of persistent poor housing conditions on mental health: A longitudinal population-based study.* **Preventive Medicine**, 105, 304–310. https://doi.org/10.1016/j.ypmed.2017.09.020
- Pressman, S. D., Matthews, K. A., Cohen, S., Martire, L. M., Scheier, M., Baum, A., & Schulz, R. (2009). *Association of enjoyable leisure activities with psychological and physical well-being.* **Psychosomatic Medicine**, 71(7), 725–732. https://doi.org/10.1097/PSY.0b013e3181ad7978
- Richardson, K. M., & Rothstein, H. R. (2008). *Effects of occupational stress management intervention programs: A meta-analysis.* **Journal of Occupational Health Psychology**, 13(1), 69–93. https://doi.org/10.1037/1076-8998.13.1.69
- Roddy, M. K., Walsh, L. M., Rothman, K., Hatch, S. G., & Doss, B. D. (2020). *Meta-analysis of couple therapy: Effects across outcomes, designs, timeframes, and other moderators.* **Journal of Consulting and Clinical Psychology**, 88(7), 583–596. https://doi.org/10.1037/ccp0000514
- Scoresby, K. J., Strand, E. B., Ng, Z., Brown, K. C., Stilz, C. R., Strobel, K., Barroso, C. S., & Souza, M. (2021). *Pet ownership and quality of life: A systematic review of the literature.* **Veterinary Sciences**, 8(12), 332. https://doi.org/10.3390/vetsci8120332
- Sheldon, K. M., & Lyubomirsky, S. (2012). *The challenge of staying happier: Testing the Hedonic Adaptation Prevention model.* **Personality and Social Psychology Bulletin**, 38(5), 670–680. https://doi.org/10.1177/0146167212436400
- Singh, B., Olds, T., Curtis, R., Dumuid, D., Virgara, R., Watson, A., Szeto, K., O'Connor, E., Ferguson, T., Eglitis, E., Miatke, A., Simpson, C. E. M., & Maher, C. (2023). *Effectiveness of physical activity interventions for improving depression, anxiety and distress: an overview of systematic reviews.* **British Journal of Sports Medicine**, 57(18), 1203–1209. https://doi.org/10.1136/bjsports-2022-106195
- Sonnentag, S., & Fritz, C. (2007). *The Recovery Experience Questionnaire: Development and validation of a measure for assessing recuperation and unwinding from work.* **Journal of Occupational Health Psychology**, 12(3), 204–221. https://doi.org/10.1037/1076-8998.12.3.204

### Audited Worldline Codebase & Design References
- [`internal/systems/household/system.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/systems/household/system.go) (`L144-243`, `L347-349`, `L379-525`, `L594-610`, `L820-879`, `L948-969`)
- [`internal/systems/social/system.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/systems/social/system.go) (`L83-120`, `L122-244`)
- [`internal/systems/career/system.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/systems/career/system.go) (`L330-358`, `L415-458`) & [`internal/systems/career/job_search.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/systems/career/job_search.go) (`L205-259`)
- [`internal/systems/events/system.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/systems/events/system.go) (`L170-271`, `L318-340`)
- [`internal/systems/business/system.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/systems/business/system.go) (`L279-301`)
- [`internal/systems/accounting/system.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/systems/accounting/system.go) (`L50-65`) & [`internal/kernel/contracts.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/kernel/contracts.go) (`L118-131`)
- [`internal/domain/modern/aptitude.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/domain/modern/aptitude.go) (`L151-175`, `L328-357`, `L389-505`)
- [`internal/sim/commands_modern.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/sim/commands_modern.go) (`L88-98`, `L772-850`, `L1577-1588`, `L1639-1649`, `L1714`, `L1849-1936`)
- [`internal/sim/commands_social.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/sim/commands_social.go) (`L55-160`, `L230-294`, `L375`, `L433-523`)
- [`internal/sim/commands_career_v08.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/sim/commands_career_v08.go) (`L111-124`, `L260-304`, `L488-599`)
- [`internal/sim/commands_education.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/sim/commands_education.go) (`L670-895`)
- [`internal/sim/commands_business.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/sim/commands_business.go) (`L206`, `L537-574`)
- [`internal/sim/commands_legal.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/sim/commands_legal.go) (`L367-394`)
- [`internal/sim/lifereview.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/sim/lifereview.go) (`L71-107`)
- [`internal/sim/queries.go`](file:///home/dolf/Projects/dolfbarr/worldline/internal/sim/queries.go) (`L777-780`)
- [`packs/modern-2026/items.yaml`](file:///home/dolf/Projects/dolfbarr/worldline/packs/modern-2026/items.yaml) (`L29-52`, `L168-179`)
- [`packs/modern-2026/storylets.yaml`](file:///home/dolf/Projects/dolfbarr/worldline/packs/modern-2026/storylets.yaml) (`L1-669`)
- [`docs/design/BALANCE_METHODOLOGY_RESEARCH.md`](file:///home/dolf/Projects/dolfbarr/worldline/docs/design/BALANCE_METHODOLOGY_RESEARCH.md) & [`docs/architecture/ROADMAP.md`](file:///home/dolf/Projects/dolfbarr/worldline/docs/architecture/ROADMAP.md)
