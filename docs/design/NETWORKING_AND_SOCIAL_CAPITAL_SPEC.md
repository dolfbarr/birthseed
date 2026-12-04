# Worldline Life-Stage Networking & Social Capital Specification

- **Target Document Path:** `docs/design/NETWORKING_AND_SOCIAL_CAPITAL_SPEC.md`
- **Target Release:** `v0.13.0` *(upstream dependencies: `v0.9.0` 18 ISCED-F Faculties & Research/Patents/Spinouts, `v0.10.0` Actions Hub & removal of legacy Tick-0 starter mentor, `v0.10.2` Stress/Relief Balance Envelopes & Family Wealth/Tax Retainer, `v0.11.2` Hobbies/Youth Teams, `v0.12.0` Categorized Contacts & `RelColleague`/`RelBoss`, `GLOBAL_TUITION_AND_UNI_TIERS_SPEC.md` `InstitutionTier` 1–4; downstream hooks: `v0.14.0–v0.14.2` Visas/Study Abroad/MNCs, `v0.15.1` Trade Unions, `v0.17.2` Civic Politics, `v0.18.0` RU 6-Case Grammar, `v0.19.1` Empirical Calibration)*
- **Status:** Design Specification (Aligned with [`docs/architecture/ROADMAP.md`](../architecture/ROADMAP.md), [`docs/design/ROMANCE_AND_SOCIAL_SPEC.md`](./ROMANCE_AND_SOCIAL_SPEC.md), [`docs/design/STRESS_RELIEF_AND_JOY_SPEC.md`](./STRESS_RELIEF_AND_JOY_SPEC.md), [`docs/design/BALANCE_METHODOLOGY_RESEARCH.md`](./BALANCE_METHODOLOGY_RESEARCH.md), and [`docs/engineering/PROBABILITY_CALIBRATION.md`](../engineering/PROBABILITY_CALIBRATION.md))
- **Codebase Baseline Audited:** `v0.9.0` (`internal/kernel/graph.go`, `internal/systems/social/system.go`, `internal/systems/career/{system,job_search}.go`, `internal/systems/opportunities/system.go`, `internal/systems/household/system.go`, `internal/storage/fullearth.go`, `internal/sim/{bootstrap,commands_social,commands_education,commands_research,commands_business,commands_career_v08,commands_politics,queries}.go`, `internal/domain/modern/{components,education,education_v08}.go`, `internal/tui/views_v01b.go`, `packs/modern-2026/{faculties,careers,geography,storylets}.yaml`)
- **Engineering Invariants:** Zero kernel rewrites; 100% bit-exact determinism (`kernel.SplitRNG`, sorted graph/map/currency iteration, `TestDeterminism -count=5`); 100% Stock-Flow Consistency (`VerifyConservation()`); two-phase `Plan() == Execute()` parity; zero click-farming (maintenance via Priority Social Circles + 3 manual VIP pins + cooldown-gated milestones); strict compliance with `STRESS_RELIEF_AND_JOY_SPEC.md` (`BufferMult >= 0.65`, `MainEffectDrain <= 1.00/mo`) and [`docs/design/VISUAL_GUIDELINES.md`](./VISUAL_GUIDELINES.md).

---

## 1. Live Codebase Audit (`v0.9.0` Baseline) & Empirical Grounding

### 1.1 Verified Structural Gaps in `v0.9.0`

An audit of the live `v0.9.0` simulation reveals that interpersonal networking is currently a flat, geography-blind friendship counter decoupled from schooling, university prestige, city hubs, employers, research labs, investors, opportunity pipelines, and reciprocity:

| Subsystem | Exact Codebase Location (`v0.9.0`) | Verified Structural Defect |
| :--- | :--- | :--- |
| **Graph Relation Taxonomy** | `internal/kernel/graph.go:10-29` | Only `RelFriend`, `RelMentor`, `RelRival`, `RelPeer`, and birth/chosen family constants exist. `RelRival` (`L26`) is queried (`queries.go:726`) but **never instantiated** in production code. Missing entirely: `RelTeacher`, `RelCoach`, `RelProfessor`, `RelColleague`, `RelBoss`, `RelProtege`, `RelInvestor`, `RelClient`, `RelServicePro`. (`Relation.Meta` and auto-sorted `Relation.Tags` already exist at `L39-40`, enabling zero-rewrite additive expansion.) |
| **Artificial Tick-0 Starter Mentor** | `internal/sim/bootstrap.go:672-723` | Birth bootstrap spawns a `+28y` `RelMentor` (`traits: ["connected"]`, `Strength: 55`) and a `+1y` `RelFriend` at `Age 0` with zero employer, faculty, or shared history. (`v0.10.0` removes this starter spawn; `v0.13.0` replaces it with organic life-stage mentorship.) |
| **Geography- & Prestige-Blind Spawning** | `internal/systems/social/system.go:122-244` (`growOrganicFriends`) | Quarterly loop checks 4 contexts (`school`, `university`, `work`, `community`) with `maxLivingFriends = 8`, but **always emits a generic `RelFriend`** carrying zero `CareerComponent`, zero `Tags`, zero `FacultyID`, zero `InstitutionTier`, and zero `CityHubTier` weighting. `runSimpleActorPolicy` (`L64`) executes only for `pc.IsPeer || isFamilyOfActive`, so school/uni friends never build careers or become alumni bridges. |
| **Relationship Tick & Buffer** | `internal/systems/social/system.go:83-120` (`tickRelationships`) | Applies flat `-0.25/mo` decay solely to `RelFriend`/`RelMentor`, ignores `RelRival`, and grants unweighted `-0.15` stress drain per living contact `>= 60` (capped `-0.60/mo`). No Priority Social Circles, VIP pins, or reciprocity ledger exist. |
| **Flat Binary Job Network Bonus** | `internal/systems/career/job_search.go:351, 685-702`; `internal/domain/modern/education_v08.go:614-616` | `hasStrongCityContact` returns a flat `bool` if any `RelMentor`, `RelFriend`, or `RelPeer` in `targetCityID` has `Strength >= 65`, granting a uniform `+0.06` (`+6%`) to `JobSearchInviteChance`. Ignores contact influence, sector match, tie strength vs. weak-tie brokerage, former-boss credibility, and active referrals. `resolveJobInterviewPanel` (`commands_career_v08.go:455`) and `tryAnnualPromotion` (`job_search.go:92`) contain zero social/boss/mentor/rival inputs. |
| **Network-Blind Opportunity Pipeline** | `internal/systems/opportunities/system.go:190-371` (`buildOpportunity`) | `headhunter_pitch`, `cofounder_pitch`, `research_fellowship`, `lab_exchange`, and `expat_posting` roll on static thresholds (`rep >= 35`, `edu`, `hasHumanities`) with **zero** coupling to the protagonist's social graph, alumni founders, lab professors, investors, or city economic hub tier. |
| **Disconnected Education, Research, Business & Politics** | `internal/sim/commands_education.go:283-360`; `internal/sim/commands_research.go:202-735`; `internal/sim/commands_business.go:118-148`; `internal/sim/commands_politics.go:78-95` | `DegreeAdmissionOdds` and `ScholarshipDiscount` ignore teachers, coaches, and professors. `CmdPublishPaper`, `CmdFilePatent`, and `CmdSpinoutDeepTech` ignore `RelProfessor` co-authorship, lab tech-transfer, and `RelInvestor` warm intros; spinouts must be 100% self-funded. `CmdStartBusiness` and `CmdLobbyPolicy` ignore investor, client, and civic ties. |
| **No-Op `mentor_intro` & Spam Clicks** | `internal/sim/commands_social.go:34-160`; `internal/tui/views_v01b.go:244-360` | `social_action(mentor_intro)` (`L86-89`) does not introduce anyone; it adds `+12 Trust / +4 Stress / +4 Rep` to any existing edge (even a parent, `social_test.go:63`) with zero cooldown. `deepen_bond` (`L90-92`) has zero cooldown and `-4 Stress` (Exploit `E1` in `STRESS_RELIEF_AND_JOY_SPEC.md`). `mentor_referral` (`storylets.yaml:237`) is unbound to any graph entity. |

### 1.2 Empirical Grounding Summary

Every prestige multiplier, city-hub parameter, probability lift, network cap, and reciprocity rule is anchored to primary peer-reviewed research or institutional labor-market evaluations:

| Domain | Primary Authoritative Source | Verified Empirical Finding | Worldline Parameter Translation |
| :--- | :--- | :--- | :--- |
| **Economic Connectedness & Mobility** | [Chetty, Jackson, Kuchler, Stroebel et al. (2022)](https://doi.org/10.1038/s41586-022-04996-4), *Nature* (`21B` ties) | **Economic Connectedness** (cross-class access to high-SES contacts) is among the strongest predictors of upward income mobility (`+20%` adult earnings lift for low-SES children raised in high-EC environments), far outweighing isolated clique cohesion alone. | High-`ContactInfluence` ties earned via scholarships, Tier 1–2 universities, or migration to Tier 1–2 economic hubs materially elevate career, research, and venture odds while low-tier local cliques offer emotional cohesion without elite deal flow. |
| **Elite University Peer Networks** | [Zimmerman (2019)](https://doi.org/10.1257/aer.20171019), *American Economic Review* | Admission to elite degree programs raises top corporate leadership attainment by **44%–50%** and top-0.1% income odds by **51%**; co-management DiD indicates **80%–100%** of top-management placement gains operate through **cohort- and program-specific peer ties**. | `InstitutionTier` (`Tier 1 Global Elite` -> `Tier 4 Under-Resourced`) directly scales `alumni:uni` career drift ceiling (`Rung 4–7` & founder rate), `RelProfessor` influence, and executive/board referral pull. |
| **Urban Agglomeration & Skill Complementarity** | [Glaeser & Resseger (2010)](https://doi.org/10.1111/j.1467-9787.2009.00635.x), *Journal of Regional Science* | Urban density strongly amplifies productivity, knowledge spillovers, and wage growth **specifically in high-skill metropolitan areas**, while exhibiting near-zero agglomeration gain in low-skill cities. | `CityHubTier` (`Tier 1 Global Hub` -> `Tier 4 Local/Developing`) derives from `wageScore * popScore` interaction + `MonthlyDepthUSD` + `SectorBonuses`: multiplies high-influence executive/VC/recruiter encounters in global hubs without misclassifying low-wage megacities. |
| **Entrepreneurial Peer Screening** | [Lerner & Malmendier (2013)](https://doi.org/10.1093/rfs/hht024), *Review of Financial Studies* | Random assignment to MBA sections with experienced entrepreneurial peers reduces **unsuccessful** startup launches via peer screening/filtering while improving venture quality. | High-influence `alumni:uni` founders and `RelMentor` contacts filter and boost `cofounder_pitch` quality and reduce early startup failure risk (`CmdStartBusiness` / `CmdSpinoutDeepTech` odds lift). |
| **Weak Ties vs. Strong Ties in Job Mobility** | [Granovetter (1973)](https://doi.org/10.1086/225469), *AJS*; [Rajkumar, Saint-Jacques, Bojinov, Brynjolfsson, & Aral (2022)](https://doi.org/10.1126/science.abl4476), *Science* (`20M` users, `600K` jobs) | Inverted-U tie-strength effect: **moderately weak ties** maximize job mobility in **digital/high-IT sectors**, whereas **strong ties** outperform weak ties in **less-digital/traditional sectors**. | `alumni:uni` / `former_colleague` / `recruiter` (`Trust 45–75`) yield peak passive invite lift in `tech`/`finance`/`science`; strong ties (`Trust >= 70` `former_boss`/`RelMentor`/`trade_master`) yield peak hiring lift in `energy`/`real_estate`/`healthcare`/`legal`/`defense`/trades. |
| **Employee Referrals & Match Quality** | [Burks, Cowgill, Hoffman, & Housman (2015)](https://doi.org/10.1093/qje/qjv010), *QJE*; [Brown, Setren, & Topa (2016)](https://doi.org/10.1086/682338), *JOLE*; [Pallais & Sands (2016)](https://doi.org/10.1086/688818), *JPE*; [Dustmann et al. (2016)](https://doi.org/10.1093/restud/rdv045), *REStud* | Referred applicants convert at substantially higher interview/hire rates, receive an initial wage premium that converges with tenure, and show **10%–30% lower turnover**. | Former Boss / Mentor Career Referral (`CmdAskRecommendation`) bypasses Stage-1 cold screen, adds **`+10%..+18%`** hiring odds, `+4%..+6%` starting offer lift, and `-15%` first-year separation hazard. |
| **Teacher & Faculty Recommendation Letters** | [NACAC State of College Admission](https://www.nacacnet.org/); [Kuncel, Kochevar, & Ones (2014)](https://doi.org/10.1111/ijsa.12060), *IJSA* | `10.8%–15%` of colleges rate teacher letters of *considerable importance* (majority *moderate*); meta-analysis confirms incremental predictive validity in college and graduate admissions. | Teacher/Coach letter: **`+6%..+12%`** undergrad admission lift + scholarship threshold relief. Faculty Professor letter: **`+10%..+16%`** grad/PhD admission lift + grant odds boost. |
| **Academic Co-Authorship & STEM Mentorship** | [Sekara et al. (2018)](https://doi.org/10.1073/pnas.1800471115), *PNAS*; [Ma, Mukherjee, & Uzzi (2020)](https://doi.org/10.1073/pnas.1915516117), *PNAS* (`~40,000` STEM scientists) | Senior co-authorship acts as a venue chaperone (strongest in biomedical/clinical fields); mentorship accounts for **34%–44%** of STEM protégé trajectory variance (`2x–4x` elite outcome lift), optimized when protégés later establish independence. | High-trust `RelProfessor` co-authorship adds **`+12%`** `CmdPublishPaper` acceptance (`+14%` biomedical/clinical; scaled by professor `ContactInfluence`), tapering after 2 co-authored papers (`100% -> 50% -> 25%`). |
| **Workplace Mentorship Outcomes** | [Allen, Eby, Poteet, Lentz, & Lima (2004)](https://doi.org/10.1037/0021-9010.89.1.127), *JAP* meta-analysis | Modest objective effect sizes on compensation and promotions paired with stronger psychosocial support gains. | `RelMentor` delivers grounded `+0.25` promotion/interview log-odds and `+12%` performance gain (not an auto-win) plus counts toward capped confidant buffering. |
| **2nd-Degree Brokerage & Seed Financing** | [Burt (2004)](https://doi.org/10.1086/421787), *AJS*; [Shane & Cable (2002)](https://doi.org/10.1287/mnsc.48.3.364.7731), *Management Science* (`50` ventures, `202` seed investors) | Direct and indirect network ties act as **information-transfer conduits** that resolve seed-stage information asymmetry and drive investor funding selection. | `CmdRequestIntro` bridges structural holes (Lab PI -> Seed Investor, Elite Alum -> VC/Recruiter); warm `RelInvestor` adds `+10%..+15%` launch/spinout odds and minority SFC capital. |
| **Reciprocity Norm** | [Gouldner (1960)](https://doi.org/10.2307/2092623), *ASR* | Durable social capital depends on bidirectional obligation; unilateral extraction terminates access. | Signed `FavorBalance` (`[-10, +10]`) on `Relation.Meta["favor"]`: helping, mentoring, and vouching earn favor; asking for letters, referrals, and intros spends favor. |
| **Trade Apprenticeships** | [OECD (2018)](https://doi.org/10.1787/9789264306486-en); [Reed et al. (2012)](https://www.dol.gov/agencies/eta/research/publications/effectiveness-assessment-and-cost-benefit-analysis-registered-apprenticeship), Mathematica/U.S. DOL | Registered apprenticeship participants achieve **+8.6 pp higher employment** and **+$5,839–$6,595 higher annual earnings** 6–9 years post-entry. | Paid `Age 16–20` `CmdEnrollApprenticeship` (`24m`, `36m` in `DEU`/`AUT`/`CHE`): earns `0.42x–0.58x` stipend, binds Master Craftsperson (`RelMentor`), awards `applied_trades` credential + conversion offer. |
| **Cognitive Network Caps** | [Zhou, Sornette, Hill, & Dunbar (2005)](https://doi.org/10.1098/rspb.2004.2970), *Proc. R. Soc. B*; [Mac Carron, Kaski, & Dunbar (2016)](https://doi.org/10.1016/j.socnet.2016.06.003), *Social Networks* | Human active social networks organize into fractal layers scaled by ~3 (**~5** support clique, **~15** sympathy group, **~50** affinity band, **~150** total). | Active non-family living graph hard-capped at **`<= 28`** edges (`14–22` typical mid-career) + `<= 3` transient `RelAppMatch` + `<= 3` manual VIP pins. |

---

## 2. Complete Life-Stage Contact Taxonomy & O(1) Graph Budget

### 2.1 Additive `kernel.Relation` Kinds, Tags & Metadata Schema

Zero modifications to `kernel.Relation` or `kernel.RelationGraph` internals are required. All new roles use additive string constants in `internal/kernel/graph.go` alongside existing `Meta map[string]float64` and auto-sorted `Tags []string`:

| Constant (`internal/kernel/graph.go`) | Wire String | Direction (`Symmetric`) | Primary Role & Life Stage | Canonical `Tags` (Sorted) | Canonical `Meta` Keys (`float64`) |
| :--- | :--- | :---: | :--- | :--- | :--- |
| `RelTeacher` | `"teacher"` | Directed (`false`) | K–12 homeroom / track teacher (`Age 6–17`, then `former_teacher`) | `stage:primary\|secondary`, `track:<SecondaryTrack>`, `school_plan:<plan>`, `former_teacher` | `favor`, `influence`, `city_tier`, `last_action_tick`, `met_tick` |
| `RelCoach` | `"coach"` | Directed (`false`) | `v0.11.2` youth team, olympiad, or pro-athletics coach (`Age 6+`) | `domain:sports\|arts\|tech`, `hobby:<hobby_id>`, `tier:<tier>`, `former_coach` | `favor`, `influence`, `city_tier`, `last_action_tick` |
| `RelProfessor` | `"professor"` | Directed (`false`) | Faculty-matched university advisor / Lab PI (`v0.9.0` 18 ISCED-F faculties) | `faculty:<major_id>`, `spec:<spec_id>`, `role:faculty_advisor\|lab_pi`, `inst_tier:<1..4>`, `alumni_advisor` | `favor`, `influence`, `inst_tier`, `coauthor_count`, `last_action_tick` |
| `RelColleague` *(shared w/ `v0.12.0`)* | `"colleague"` | Symmetric (`true`) | Workplace peer at current or former employer (`Age 16+`) | `sector:<sector_id>`, `track:<track_id>`, `former_colleague`, `cofounder_fit`, `origin:work` | `favor`, `influence`, `employer_id`, `npc_rung`, `city_tier`, `last_action_tick` |
| `RelBoss` *(shared w/ `v0.12.0`)* | `"boss"` | Directed (`false`) | Direct manager / department head (`Age 16+`, then `former_boss`) | `sector:<sector_id>`, `track:<track_id>`, `former_boss` | `favor`, `influence`, `employer_id`, `npc_rung`, `city_tier`, `last_action_tick` |
| `RelMentor` *(existing)* | `"mentor"` | Directed (`false`) | Organic senior industry/academic mentor or Trade Master (`Age 16+`) | `role:industry_mentor\|academic_mentor\|trade_master`, `track:<track_id>`, `faculty:<major_id>`, `cross_border` | `favor`, `influence`, `npc_rung`, `inst_tier`, `city_tier`, `last_action_tick` |
| `RelProtege` | `"protege"` | Directed (`false`) | Junior mentee recruited at `Rung >= 4`, Master trade, or Founder | `track:<track_id>`, `sector:<sector_id>`, `graduated_protege` | `favor`, `influence`, `npc_rung`, `mentored_months`, `last_action_tick` |
| `RelRival` *(existing, newly wired)* | `"rival"` | Symmetric (`true`) | Workplace promotion rival, business competitor, or civic opponent | `domain:workplace\|business\|civic`, `sector:<sector_id>`, `track:<track_id>` | `rivalry`, `favor`, `influence`, `employer_id`, `last_event_tick` |
| `RelInvestor` | `"investor"` | Directed (`false`) | Angel investor or VC partner (gated by business/patent/spinout/`Rung >= 5`/Tier-1 uni/intro) | `tier:angel\|vc`, `sector:<sector_id>`, `intro_by:<entity_id>` | `favor`, `influence`, `check_tier`, `city_tier`, `last_action_tick` |
| `RelClient` | `"client"` | Directed (`false`) | Commercial key client, executive recruiter, union rep, or civic official | `role:key_client\|recruiter\|union_rep\|civic_official`, `sector:<sector_id>`, `track:<track_id>`, `cross_border` | `favor`, `influence`, `business_id`, `city_tier`, `last_action_tick` |
| `RelServicePro` | `"service_pro"` | Directed (`false`) | Retained Tax Counsel (`v0.10.2`), Family Physician (`v0.11.0`), Private Banker (`v0.15.0`) | `role:tax_counsel\|physician\|private_banker`, `retained` | `favor`, `influence`, `tier`, `city_tier`, `last_action_tick` |

*Compatibility Note:* `RelFriend` (`"friend"`, existing) gains additive lifecycle tags (`origin:school`, `origin:university`, `origin:hobby`, `alumni:school`, `alumni:uni`, `faculty:<major_id>`, `inst_tier:<1..4>`, `founder`, `former_rival`) and `Meta["favor"]`, `Meta["influence"]`, `Meta["npc_rung"]`, `Meta["inst_tier"]` so school and university classmates transition seamlessly into career-holding alumni without duplicating entities.

### 2.2 O(1) Graph Budget & Deterministic Pruning Contract (Aligned with `ROMANCE_AND_SOCIAL_SPEC.md` §1.1)

`ROMANCE_AND_SOCIAL_SPEC.md` §1.1 sets initial `v0.12.0` living caps (`<= 8` `RelFriend`, `<= 4` `RelColleague`/`RelBoss`/`RelMentor`, `<= 4` `RelAcquaintance`, `<= 3` `RelAppMatch`). `v0.13.0` preserves the exact Romance/Friend caps and extends the professional/academic/useful buckets under a hard global ceiling of **`<= 28` living non-family contacts** (+ `<= 3` transient `RelAppMatch` + `3` birth-cohort `RelPeer` + permanent family), keeping serialized snapshot growth strictly **O(1)** across 90-year multi-generational lives:

| Bucket | Included Relations | Living Cap | Protected (Never Auto-Pruned) | Deterministic Quarterly Pruning Rule |
| :--- | :--- | :---: | :--- | :--- |
| **B0. Family & Partners** *(permanent)* | `RelParent`, `RelSibling`, `RelChild`, `RelGrandparent`, `RelAuntUncle`, `RelGuardian`, `RelSpouse`, `RelExSpouse`, `RelPartner` | Uncapped (demographic) | Always protected (incl. co-parents & deceased Memorial) | Never pruned. |
| **B1. Dating Queue & Prospects** *(`v0.12.0`)* | `RelAppMatch` (`<= 3`), `RelAcquaintance` (`<= 4`) | **`3` + `4`** | VIP-pinned (`pin_high`), active romantic stage | `RelAppMatch` auto-expires at `3m` untouched; `RelAcquaintance` with `Trust < 15 && idle >= 24m` pruned first. |
| **B2. Friends & Alumni** *(`v0.12.0` / `v0.13.0`)* | `RelFriend` (incl. `alumni:school`, `alumni:uni`, hobby peers) | **`<= 8`** | VIP-pinned, active school/uni friends (`< 12m` post-grad) | Prune `Trust < 15 && idle >= 24m` (or `Trust < 20 && idle >= 36m` for alumni). Tie-break: lowest `Trust`, lowest `influence`, oldest `last_action_tick`, smallest `RelationID`. |
| **B3. Academic & Youth Guides** | `RelTeacher` (`<= 2`), `RelCoach` (`<= 1`), `RelProfessor` (`<= 2`) | **`<= 4`** | Active school teacher (`Age < 18`), active degree professor, active `v0.11.2` club coach, VIP-pinned, issuer of unexpired `RecommendationLetter` | Post-graduation `former_teacher` (`Trust < 55`) prunes at `Age >= 21`; `alumni_advisor` with `Trust < 25 && idle >= 48m` prunes cleanly. |
| **B4. Workplace, Mentorship & Rivalry** | `RelBoss` (`<= 1` active + `<= 1` `former_boss`), `RelColleague` (`<= 2`), `RelMentor` (`<= 2`), `RelProtege` (`<= 1`), `RelRival` (`<= 1`) | **`<= 7`** | Active current `RelBoss` / `RelRival` at current `EmployerID`, active `trade_master` during apprenticeship, VIP-pinned, issuer of unexpired letter | On job switch, prior `RelBoss` (`Trust >= 55`) becomes `former_boss` (replacing oldest if `> 1`); `Trust < 55` prunes after `12m`. Unpinned faded contacts (`Trust < 18`, `idle >= 24m`) prune deterministically. |
| **B5. Useful, Business, Service & Civic** | `RelInvestor` (`<= 1`), `RelClient` (`<= 2`: `key_client`/`recruiter`), `RelServicePro` (`<= 1`), Civic/Union (`<= 1`: `role:union_rep` or `role:civic_official`) | **`<= 5`** | Active retained `RelServicePro`, `RelInvestor` holding active equity in player firm, VIP-pinned | Unretained/inactive ties (`Trust < 20 && idle >= 24m`) prune first. Warm intro into a full bucket surfaces an explicit replacement choice in `Preview()`. |

**Total Active Non-Family Living Ceiling:** `4 + 8 + 4 + 7 + 5 = 28` living non-family edges max (+ `<= 3` transient `RelAppMatch`). Pruned non-family NPC entities without `RelOwns` or `Contract` references are marked `Alive = false` with `tag:faded` (excluded from Memorial so deceased Memorial displays only family, partners, close friends `peak_trust >= 65`, and mentors).

### 2.3 Life-Stage Spawning & Transition Pipeline

All spawning executes deterministically inside `social.System` on quarter boundaries (or synchronously on life transitions: school/uni enrollment, hiring, business launch, apprenticeship entry) via `kernel.SplitRNG(ws.Seed, "<tag>", actorID, ws.Clock.Tick)`.

1. **Childhood & School (`Age 6–17`):**
   - **`RelTeacher`:** Spawned on `PrimaryEnrolled` (`Age 6`, `tag:stage:primary`) and refreshed on `SecondaryEnrolled` (`Age 12`) / `CmdEnrollEducation(secondary_track)` matching `pc.SecondaryTrack` (`stem`, `economics`, `humanities`, `trades`, `athletics`). `ChildSchoolPrivate` / `ChildSchoolTutored` (`v0.10.2` `FAMILY_WEALTH_AND_SUPPORT_SPEC.md`) lifts starting `Trust` (`+8`) and `ContactInfluence` (`+0.15/+0.28`). `exam_honors` (`household/system.go:1012`) grants `+8 Trust, +1.5 Favor`; `v0.11.1` `TruancyScore >= 30` drains `-2.0 Trust/mo`. Transitions to `former_teacher` at Age 18 (eligible for `undergrad` letters through Age 21).
   - **`RelCoach` (`v0.11.2`):** Spawned when `HobbiesComponent` has an active hobby at tier `>= youth_team` / `competitor` (or `SecondaryTrack == athletics`), tagged `domain:<sports|arts|tech>`, `hobby:<hobby_id>`. Unlocks athletic/STEM Olympiad recommendation letters and Pro Scout warm intros (`national_youth_squad`/`varsity`).
   - **School Classmates (`RelFriend`, `origin:school` -> `alumni:school`):** Quarterly chance `0.18` (up to `3` school classmates); tagged `alumni:school` at Age 18 and enter lightweight **Alumni Career Drift** (`Section 2.4`).
2. **University & Academia (`Age 17–28+`, Bound to All 18 `v0.9.0` ISCED-F Faculties):**
   - **`RelProfessor`:** Spawned within `1` quarter of enrolling in any `bachelors`, `masters`, `mba`, `professional`, or `phd` program, bound strictly to `pc.EnrolledMajor` (all 18 faculties in `packs/modern-2026/faculties.yaml`), `pc.EnrolledSpecialization`, and **`InstitutionTier` (`1..4`, Section 3.1)**. Undergrad/MBA/Prof -> `role:faculty_advisor`; Master's/PhD or STEM/Medical/Biotech faculties -> `role:lab_pi`. `FocusUpskill` adds `+0.6 Trust/mo`; honors graduation adds `+10 Trust, +2.0 Favor` and tags `alumni_advisor`.
   - **University Classmates (`RelFriend`, `origin:university` -> `alumni:uni`, `faculty:<major_id>`, `inst_tier:<1..4>`):** Quarterly chance `0.24`; 70% share `pc.EnrolledMajor`, 30% adjacent faculty. Upon graduation (`DegreeMonthsLeft == 0`), enter **Prestige-Scaled Alumni Career Drift** inside their faculty's `favored_tracks`.
3. **Career, Business, Trades, Service & Civic (`Age 16+`):**
   - **`RelBoss` & `RelColleague` (`v0.12.0` + `v0.13.0`):** `hireActorIntoCareer` transitions prior `RelBoss` (`Trust >= 55`) to `former_boss` and spawns a new `RelBoss` (`npc_rung = min(7, actor.Rung + 1)`) bound to `EmployerID`; quarterly `0.18` workplace funnel spawns `RelColleague` (`<= 2` active). `Perf >= 75` adds `+0.8 Trust/mo` with `RelBoss`; `Perf < 45` drains `-1.0 Trust/mo`.
   - **Organic `RelMentor` (Replacing Removed Tick-0 Starter Mentor):** Zero birth spawn. Earned strictly via 4 pathways: (a) workplace sponsorship (`TenureMonths >= 12 && Perf >= 72`, Circle #4 `>= Normal`, `AnnualToTickHazard(0.28)` scaled by `CityHubTier`), (b) post-grad `RelProfessor` (`Trust >= 78`) promotion, (c) Paid Trade Apprenticeship (`Age 16–20`, `role:trade_master`), or (d) 2nd-degree `CmdRequestIntro`.
   - **`RelProtege`:** Unlocked at `Rung >= 4`, Master Craftsperson, or profitable Founder (`>= 6m` positive EBITDA); quarterly `AnnualToTickHazard(0.24)` (`<= 1` active).
   - **`RelRival`:** Spawned when employed (`Rung >= 2`, `TenureMonths >= 6`), owning a `KindBusiness` (`MarketShare >= 0.15`), or running for civic office (`v0.17.2`); `AnnualToTickHazard(0.18 + 0.04*max(0, Rung-2))`, capped `<= 1` active.
   - **Recruiters, Key Clients, Angel/VC Investors, Service Pros & Civic/Union Contacts:** Spawn rates and `ContactInfluence` directly governed by `InstitutionTier` + `CityHubTier` (Section 3.1–3.2), while `RelServicePro` (`tax_counsel` `v0.10.2`, `physician` `v0.11.0`, `private_banker` `v0.15.0`) and `role:union_rep` (`v0.15.1`) bind deterministically to their corresponding active contracts/retainers.

### 2.4 Lightweight O(1) Alumni & Protégé Career Drift

On every **annual** birthday tick (not monthly), up to `4` living `alumni:school`/`alumni:uni` friends and `1` `RelProtege` run `advanceContactCareerLite(ctx, rel, npcEnt, npcPC)`:
- Updates scalar `Meta["npc_rung"]` (`0..7`), `Meta["influence"]`, and optional `tag:founder` deterministically via `SplitRNG` using the contact's `Innate.Intellect`/`Charisma`, `faculty:<major_id>`, **`OriginInstTier` (`1..4`)**, and residence `CityHubTier`.
- Low `3%/yr` (`6%/yr` for `Tier 1` alumni) chance of relocating `npcPC.ResidenceCityID` to a Tier 1–2 economic hub in `ws.Entities.ByKind(kernel.KindCity)` — organically seeding cross-border weak ties (`tag:cross_border`) that feed `v0.14.0–v0.14.2` migration and `expat_posting` opportunities.
- Zero `ws.Ledger` transfers and zero new `KindItem`/`KindBond` entities -> **O(1) memory and `< 0.02 ms` CPU per year**.

---

## 3. Institution Prestige & Geographic Hub Coupling (`ContactInfluence` Engine)

Where a character studies (`InstitutionTier` from `GLOBAL_TUITION_AND_UNI_TIERS_SPEC.md`) and where they live (`CityHubTier`, derived deterministically from `CityComponent` across all 1,116 global cities) causally shape both **who enters their social graph** and **how much real-world leverage (`ContactInfluence` in `[0.25, 1.00]`) each contact wields** across downstream systems.

```mermaid
flowchart LR
    INST["InstitutionTier (1..4)\n& School Plan"] --> INF["Contact Quality\nContactInfluence (0.25..1.00)\n+ Alumni Rung/Founder Ceiling"]
    HUB["CityHubTier (1..4)\nWage x Pop x Depth x Sector"] --> INF
    INF --> CAR["Career\nInvites, Referrals, Rung 5+ Exec"]
    INF --> EDU["Education & Research\nLetters, Grants, Co-Authorship"]
    INF --> BIZ["Business & Opportunities\nVC Capital, Co-Founders, Opp Weights"]
    INF --> CIV["Civic & Migration\nEndorsements, Visa Warm Intros"]
```

### 3.1 University Tier Coupling (`InstitutionTier 1..4` from `GLOBAL_TUITION_AND_UNI_TIERS_SPEC.md`)

When enrolling in higher education (`enrollEducationHandler`), `pc.EnrolledInstTier` (and `EarnedDegree.InstTier`, defaulting cleanly to `2` for legacy saves without tier data) sets the caliber of every professor, classmate, and early deal-flow contact spawned during that program — grounded in [Zimmerman (2019)](https://doi.org/10.1257/aer.20171019) and [Chetty et al. (2022)](https://doi.org/10.1038/s41586-022-04996-4):

| `InstitutionTier` | Archetype | `RelProfessor` Base `ContactInfluence` | `alumni:uni` Peak Rung Cap & Founder Rate | Early Investor & Int'l Recruiter Access | Strategic Gameplay Incentive |
| :---: | :--- | :---: | :--- | :--- | :--- |
| **Tier 1 (`global_elite`)** | Global Elite Research University | **`0.82 – 0.98`** (star PIs; `+0.10` co-authorship & PhD grant pull) | Rung cap **`7`** (`+1.5x` annual climb rate); **`18%`** classmate founder incidence; `6%/yr` global hub migration | Unlocks **early campus Angel/VC discovery** (`AnnualToTickHazard(0.16)` in final year/post-grad for STEM/Econ/MBA) & global `role:recruiter` (`tag:cross_border`) | Creates massive real incentive to win merit/athletic scholarships, private prep, or **Study Abroad (`v0.14.1`)** into a Tier-1 global university rather than picking the cheapest diploma blindly. |
| **Tier 2 (`national_flagship`)** | National Flagship / Strong Public | **`0.62 – 0.80`** (strong national research/industry links) | Rung cap **`6`** (`1.15x` climb rate); **`9%`** founder incidence; `3.5%/yr` hub migration | Standard post-grad national `recruiter` access; `RelProfessor` (`lab_pi`) unlocks `tier:angel` warm intros when holding a Patent or Master's/PhD | High-ROI path in tuition-subsidized nations (`DEU`, `FRA`, `JPN`, `SGP`, Nordic) with strong domestic flagship networks. |
| **Tier 3 (`regional_public`)** | Regional University / Applied College | **`0.42 – 0.60`** (solid local/regional employer ties) | Rung cap **`4–5`** (`0.95x` climb rate); **`4%`** founder incidence; `1.5%/yr` migration | Local/regional `recruiter` and small-business `key_client` ties; VC/global recruiters require earning `Rung >= 4`, launching a business, or relocating to a Tier-1/2 hub | Grounded local mobility; rewards climbing via career performance, a Tier-1/2 Master's/MBA upgrade, or moving to a major economic city. |
| **Tier 4 (`under_resourced`)** | Under-Resourced / Developing Local | **`0.25 – 0.42`** (local teaching focus, limited lab funding) | Rung cap **`3–4`** (`0.80x` climb rate); **`2%`** formal founder incidence; strong tight-knit local trust (`+6` initial `Trust`) | Zero cold VC/global headhunter spawns on campus; requires `v0.14.1` Study Abroad, remote global work, or exceptional `Publications`/entrepreneurship to bridge out | Authentically models developing-world structural network friction while keeping upward breakout achievable through scholarships, trade mastery, or migration. |

### 3.2 Geographic City-Hub Coupling (`CityHubTier 1..4` Across All 1,116 Cities)

Rather than maintaining brittle hardcoded city lists, `ComputeCityHubScore` computes a deterministic **`CityHubScore` (`0.00..1.00`)** and **`CityHubTier` (`1..4`)** directly from existing `CityComponent` and `CountryComponent` fields (`internal/domain/modern/components.go:74-83`, `internal/storage/fullearth.go:194-210`) — encoding [Glaeser & Resseger (2010)](https://doi.org/10.1111/j.1467-9787.2009.00635.x)'s skill-city complementarity (`wageScore * popScore` interaction):

```go
// Normalized 0..1 components derived strictly from existing CityComponent / FX state:
//   wageUSD    = float64(city.MedianFormalWage) / max(fxRate, 1e-6) / 100.0
//   wageScore  = clamp((math.Log10(max(wageUSD, 100)) - 2.30) / 1.60, 0.0, 1.0)
//   popScore   = clamp((math.Log10(max(float64(city.Population), 50_000)) - 4.70) / 2.50, 0.0, 1.0)
//   depthScore = clamp((math.Log10(max(float64(city.MonthlyDepthUSD), 25_000_000)) - 7.40) / 3.30, 0.0, 1.0)
//   sectorPeak = max(city.SectorBonuses[s]) / 0.25   // fallback for SimLOD cities without SectorBonuses:
//                // wageScore * (0.65 if IsCapital else 0.45)
//
// CityHubScore = clamp(0.42*wageScore + 0.23*(wageScore*popScore) + 0.20*depthScore + 0.15*sectorPeak, 0.0, 1.0)
```

| `CityHubTier` | `CityHubScore` Band | Representative Cities (Core-6 & SimLOD) | High-Influence Contact Encounter Mult (`RelInvestor`, `Recruiter`, `Mentor`, `Exec`) | Spawned Adult Contact `ContactInfluence` Range | Authentic Local-Network Trade-Off |
| :---: | :---: | :--- | :---: | :---: | :--- |
| **Tier 1 (`global_hub`)** | **`>= 0.70`** | NYC (`0.92`), Singapore (`0.89`), Frankfurt (`0.80`), Austin (`0.78`), Berlin (`0.77`), London (`0.75`), Tokyo (`0.73`), Zurich (`0.71`), SF/Bay Area | **`1.80x – 2.20x`** (`+0.25x` extra if city `SectorBonuses[actorSector] >= 0.15`) | **`0.72 – 0.98`** (VCs, MNC executives, global headhunters, cross-border mentors) | High cost of living (`1.10x–1.65x`), steeper workplace rivalry (`1.25x` `RelRival` spawn), faster idle friend decay (`1.15x` in high-churn metros). |
| **Tier 2 (`major_metro`)** | **`0.52 – 0.69`** | Munich, Toronto, Seoul, Sydney, Amsterdam, Stockholm, Chicago, Osaka, Tel Aviv | **`1.25x – 1.55x`** | **`0.55 – 0.78`** (national executives, angel investors, strong industry recruiters) | Balanced living costs and solid domestic/regional executive & investor density. |
| **Tier 3 (`regional_center`)** | **`0.30 – 0.51`** | Istanbul (`0.49`), Warsaw, São Paulo, Kuala Lumpur, Mexico City, Lagos (`0.29–0.38` energy/fin corridor) | **`0.75x – 1.00x`** (regional clients, local managers, emerging entrepreneurs; rare `tier:vc`) | **`0.38 – 0.60`** (strong regional business & civic ties) | **Tighter social cohesion:** `+4` starting `Trust` on local contacts, `-15%` idle decay, stronger small-business `key_client` loyalty. |
| **Tier 4 (`local_developing`)** | **`< 0.30`** | Smaller provincial & low-income developing cities | **`0.35x – 0.55x`** (`0.0x` organic VC spawn; requires warm intro or relocation) | **`0.25 – 0.44`** (tight-knit local family, trade masters, community & civic elders) | **High community cohesion:** `+8` starting `Trust`, `-25%` idle decay, lower living costs (`0.28x–0.55x`), stronger informal/community mutual aid — giving real strategic weight to relocating to a Tier 1–2 hub (`v0.14.0`). |

*Sector-Specialization Bonus:* Even a smaller specialized hub (e.g., Frankfurt Finance `SectorBonuses["finance"] = 0.24`, Austin Tech `0.22`, Lagos Energy `0.18`) adds `+0.15` to `ContactInfluence` for contacts spawned in that city's specialty sector!

### 3.3 Unified `ContactInfluence` & Causal Downstream Impact Across All Subsystems (`ComputeLogOdds`)

Every professional, academic, alumni, investor, and civic edge stores **`ContactInfluence = rel.Meta["influence"]` (`0.25..1.00`)**, initialized at spawn from `(InstitutionTier, CityHubTier, npc_rung, SectorBonus)` and drifting upward smoothly as an `alumni:uni` or `RelProtege` climbs rungs.

To preserve `BALANCE_METHODOLOGY_RESEARCH.md` wealth and mobility ceilings (preventing unbounded stacking exploits), each downstream subsystem computes a **single bounded domain score** from eligible active ties (`Alive && Strength >= 60 && domainMatch`):

$$\text{DomainNetScore}_d = \min\!\left(1.0, \; \sum_{e \in \mathcal{E}_d} w(e) \cdot \text{Influence}(e) \cdot \frac{\text{Strength}(e) - 45}{55}\right)$$

Every downstream effect uses `ComputeLogOdds` with strict hard caps:

| Downstream Subsystem | Exact Hooked Code Paths | Active Contacts Contributing (`Strength >= 60`) | Exact Bounded `ComputeLogOdds` / Mechanical Impact | Hard Anti-Exploit Ceiling |
| :--- | :--- | :--- | :--- | :--- |
| **1. Career (`internal/systems/career`)** | `job_search.go` (`JobSearchInviteChance`, `tryAnnualPromotion`), `commands_career_v08.go` (`resolveJobInterviewPanel`) | `RelBoss` / `former_boss`, `RelMentor`, `RelColleague` (`former_colleague`), `alumni:uni` (`npc_rung >= 3`), `RelClient(recruiter)` | • **Passive Invite Lift:** Replaces flat binary `+0.06` with `0.00..+0.12` (`+0.50` log-odds max) scaled by `DomainNetScore_career` and Rajkumar digital/non-digital tie-strength weight $M_{\text{tie}}$.<br>• **Active Referral Voucher (`career`):** Stage-1 screen bypass + **`+0.45..+0.80` log-odds (`+10%..+18%`)** scaled by issuer `ContactInfluence` + `+4%..+6%` offer bump.<br>• **Executive / Board Sponsorship (`Rung 5–7`):** `tryAnnualPromotion` into Rung `5..7` gains up to **`+0.40` log-odds (`~+8..10%`)** from high-influence `RelBoss`/`RelMentor`/Tier-1 `alumni:uni` (`npc_rung >= 5`, grounded in [Zimmerman, 2019](https://doi.org/10.1257/aer.20171019)). | Passive invite lift hard-capped at **`+0.12`**; max `1` active referral voucher; zero bypass of `RequiredDegree`, `RequiredCredTag`, or `MajorGateHard`. |
| **2. Education & Research (`commands_education.go`, `commands_research.go`)** | `enrollEducationHandler` (`DegreeAdmissionOdds`, `ScholarshipDiscount`), `publishPaperHandler`, `filePatentHandler` | `RelTeacher`, `RelCoach`, `RelProfessor`, `RelMentor(academic)` | • **Undergrad Letter:** **`+0.28..+0.55` log-odds (`+6%..+12%`)** scaled by `ContactInfluence` (`private` prep / `Tier 1–2` hub / `RelCoach` varsity) + `4–6` pt scholarship threshold relief.<br>• **Grad / PhD Letter:** **`+0.45..+0.72` log-odds (`+10%..+16%`)** scaled by `RelProfessor` `InstitutionTier` (`Tier 1` adds top quartile of band) + `+15%..+25%` grant odds.<br>• **Co-Authorship (`CmdPublishPaper`):** **`+0.42..+0.60` log-odds (`+10%..+14%`)** scaled by `RelProfessor` `ContactInfluence` (`Tier 1` Lab PI hits full `+12%..+14%`; `Tier 4` grants `+7%..+9%`). | Max `1` active letter per category (`undergrad`, `grad_phd`); co-author taper `100% -> 50% -> 25%` after 2nd paper with same advisor. |
| **3. Business & Deal Flow (`commands_business.go`, `commands_research.go`, `business/system.go`)** | `startBusinessHandler`, `spinoutDeepTechHandler`, `CmdPitchInvestor`, `business.System` | `RelInvestor`, `alumni:uni` (`tag:founder`), `RelColleague` (`cofounder_fit`), `RelClient(key_client)`, `RelMentor` | • **Startup Peer Screening ([Lerner & Malmendier, 2013](https://doi.org/10.1093/rfs/hht024)):** `>= 1` trusted `founder` alumni / `RelMentor` (`Strength >= 65`) adds **`+0.25..+0.40` log-odds (`+6%..+9%`)** to `CmdStartBusiness` / `CmdSpinoutDeepTech` launch survival and reduces failed-launch sunk loss from `35% -> 25%`.<br>• **Investor Pre-Seed / Spinout Capital:** `RelInvestor` (`ContactInfluence`-scaled check ceiling: `Tier 1` VC up to `36x` median wage vs `Tier 3` angel up to `8x`) adds **`+0.45..+0.68` log-odds (`+10%..+15%`)** + SFC minority capital (`18%–40%` equity).<br>• **Anchor Key Client (`role:key_client`):** Adds `+6%..+12%` `FirmComponent` downturn demand cushion (`Productivity` floor during recession). | Combined business network launch lift hard-capped at **`+0.85` log-odds** (final odds clamped `[0.25, 0.92]` / `[0.30, 0.95]` spinout); `18m` VC exit lockup + 1x liquidation preference. |
| **4. Opportunities Pipeline (`internal/systems/opportunities/system.go`)** | `buildOpportunity` (`L248-370`) | High-influence `RelClient(recruiter)`, `RelInvestor`, `RelProfessor(lab_pi)`, `alumni:uni` (`founder` / `cross_border`), `CityHubTier` | Directly shifts **category/tier selection weights** (never breaks `maxActiveOpportunities = 3` or quarterly pacing!):<br>• **`headhunter_pitch`:** Rare passive referral probability (`L250`: base `0.10`) scales to **`clamp(0.10 + 0.14*NetCareer + 0.06*HubBonus, 0.08, 0.30)`**.<br>• **`cofounder_pitch`:** Weight in `OppCatBusiness` (`L335`) rises by **`+0.12 * NetFounderAlumni`** and starts with higher co-founder quality (`+8%` launch odds if accepted from an elite/hub contact).<br>• **`research_fellowship` / `lab_exchange`:** Weight in `OppCatCareer` / `OppCatUniversity` rises by **`+0.15 * ProfInfluence`** when holding a `Trust >= 65` `RelProfessor` (`Tier 1–2`).<br>• **`expat_posting`:** Weight in `OppCatLife` (`L367`) rises by **`+0.14`** when holding a `tag:cross_border` contact in a Tier 1–2 foreign hub! | Strictly respects `maxActiveOpportunities = 3`, `pc.NotSeekingJob` opt-out, and quarterly cadence — improves **relevance and ceiling of leads**, never spams extra cards. |
| **5. Civic Politics (`v0.17.2`) & Migration (`v0.14.0–v0.14.2`)** | `commands_politics.go` (`CmdLobbyPolicy`, `CmdDeclareCandidacy`), `internal/systems/migration` (`WorkVisa`, `StudyAbroad`) | `RelClient(civic_official)`, `RelClient(union_rep)`, `tag:cross_border` alumni/mentors/recruiters, `RelServicePro(tax_counsel)` | • **Civic & Lobbying:** Trusted `civic_official` (`ContactInfluence`-scaled) adds **`+0.30..+0.45` log-odds (`+8%..+12%`)** to `CmdLobbyPolicy` and `v0.17.2` election fundraising/endorsement rolls.<br>• **Migration & Work Sponsorship:** A `tag:cross_border` `RelMentor`, `alumni:uni`, or `role:recruiter` residing in target foreign country (`Trust >= 65`) unlocks a **Cross-Border Work Sponsorship Warm Intro** (`CmdRequestIntro`), adding **`+0.25..+0.40` log-odds** to foreign employer sponsorship / `JobSearchInviteChance` (`RemoteGlobal` / relocation) without bypassing statutory visa/salary/degree law. | Lobby/election network cap **`+0.45` log-odds**; foreign visa statutory floors (passport tier, degree, clean criminal record) remain strictly enforced. |

---

## 4. Concrete Gameplay Value, Reciprocity Capital (`FavorBalance`), Rivals & Trade Apprenticeships

All stochastic networking actions use `ComputeLogOdds` with transparent `OddsFactorDTO` breakdowns in `Preview()`, enforcing all cooldowns inside `internal/sim` (`SocialProfileComponent.ActionCooldowns`).

### 4.1 Reciprocity Ledger (`FavorBalance` on `Relation.Meta["favor"]`)

Every non-family professional, academic, alumni, investor, service, and civic contact tracks a signed reciprocity scalar `FavorBalance = rel.Meta["favor"]` clamped to **`[-10.0, +10.0]`** (default `0.0`):

1. **Zero-Click Passive Reciprocity Drip (Anti-Micromanagement):**
   - Contacts whose Circle priority is `High` (or pinned `★ High`) drift `FavorBalance += 0.15/quarter` up to a passive cap of **`+2.0`**.
   - `RelBoss` adds `+0.25/quarter` (cap `+3.0`) while `CareerComponent.Performance >= 75`.
   - `RelTeacher` / `RelProfessor` adds `+1.5` on `exam_honors` / honors graduation.
2. **Active Give-Side Actions (`CmdNetworkGive` — `6m` per-target CD, `3m` global CD, ZERO Stress Relief):**

| Give Action (`Kind`) | Eligible Contacts | Cost / Trade-Off | Reciprocity & Trust Gain | Anti-Exploit Guard |
| :--- | :--- | :--- | :--- | :--- |
| **`help_project`** | `RelTeacher`, `RelProfessor`, `RelColleague`, `RelBoss`, `RelFriend` (school/uni) | `+3 Stress`, `0` cash | **`+2.0 Favor`**, `+6 Trust`, `+1 Edu` (if academic) | Inflicts stress (never relieves it); `6m` target / `3m` global CD. |
| **`write_reference`** | `RelColleague`, `RelFriend` (`alumni:*`), `RelProtege` | `Age >= 22`, `Rung >= 2 \|\| Pubs >= 1`, `+2 Stress` | **`+3.0 Favor`**, `+8 Trust`, `+2 Rep` | Requires earned career/academic standing. |
| **`offer_intro`** | Any 2 living contacts (`Trust >= 55`, distinct sectors/buckets) | `+2 Stress`, `0` cash | **`+2.5 Favor`** to both, `+6 Trust`, `+3 Rep` | `12m` cooldown per ordered pair `(A, B)`. |
| **`mentor_guidance`** | `RelProtege`, or younger `RelFriend` (`Age <= actor.Age - 4`) | `Rung >= 4 \|\| Master \|\| Founder`, `+3 Stress` | **`+3.0 Favor`**, `+8 Trust`, `+2 Rep`, `+1` protégé milestone | Advances protégé toward `graduated_protege` ally state. |
| **`gift_support`** *(tightened)* | Family, `RelFriend`, `RelPartner`, `RelColleague` | `0.25x` scaled city median wage (`PayWithAutoFX`), `6m` CD | **`+1.5 Favor`**, `+12 Trust` | **Hard-blocked** on `RelTeacher`, `RelProfessor`, `RelBoss`, `RelInvestor`, `civic_official` (anti-bribery guard). |

3. **Ask-Side Reciprocity Costs & Overdraft Friction:**
   - Every ask-side action enforces `FavorBalance - cost >= -3.0` in `Plan()`; requests below `-3.0` fail upfront (`modern.err.favor_too_low`).
   - While `FavorBalance < 0`, all subsequent ask rolls incur `-0.35 * |FavorBalance|` log-odds drag and `1.5x` monthly Trust decay until repaid.

### 4.2 Recommendation Letters & Career Referrals (`CmdAskRecommendation`)

Stores active vouchers in `SocialProfileComponent.ActiveLetters` (expires `12m`, max **`1` active letter per category**: `undergrad`, `grad_phd`, `career`; `12m` target / `6m` category cooldown; costs `-2.0 Favor` academic / `-1.0` with honors teacher / `-2.5 Favor` career):

- **Issuance Roll (`ComputeLogOdds`):**
  $$z_{\text{issue}} = \text{logit}(0.60) + 0.045 \cdot (\text{Trust} - 60) + 0.35 \cdot \text{FavorBalance} + 0.25 \cdot S_{\text{merit}} + 0.30 \cdot \text{CharismaBias} - 0.80 \cdot \mathbb{I}[\text{Scandal/Indicted}]$$
  clamped `[0.10, 0.96]`.
- **Undergrad (`RelTeacher`, `RelCoach`):** $\Delta z_{\text{admit}} = 0.28 + 0.14 \cdot \frac{\text{Trust}-55}{45} + 0.13 \cdot \text{Influence}$ (`+0.08` track match -> **`+6%..+12%`** admission lift + `4–6` pt scholarship threshold relief).
- **Grad / PhD (`RelProfessor`, `RelMentor(academic)`):** $\Delta z_{\text{admit}} = 0.45 + 0.14 \cdot \frac{\text{Trust}-55}{45} + 0.13 \cdot \text{Influence}$ (`+0.10` exact faculty match -> **`+10%..+16%`** admission lift + `+15%..+25%` grant/stipend odds).
- **Career Referral (`former_boss`, `RelMentor`, `former_colleague`, `alumni:uni`, `recruiter`):** Bypasses Stage-1 cold screen (queues `panel_queued` directly), adds $\Delta z_{\text{hire}} = 0.45 + 0.15 \cdot \frac{\text{Trust}-65}{35} + 0.12 \cdot \text{Influence} + 0.08 \cdot M_{\text{tie}}$ (**`+10%..+18%`** hiring lift), grants `+4%..+6%` starting offer bump, and lowers first-year separation hazard by `-15%`.

### 4.3 Academic Co-Authorship & Lab Patent Transfer (`v0.9.0` Integration)

Extends `commands_research.go` (`PublishPaperPayload`, `FilePatentPayload`, `SpinoutDeepTechPayload`) with optional `AdvisorID kernel.EntityID`:
- **`CmdPublishPaper{AdvisorID}` (`RelProfessor`, `Trust >= 65`, `Favor >= 0`, `-2.0 Favor` with `+1.0` refund on acceptance):**
  - Chaperone lift ([Sekara et al., 2018](https://doi.org/10.1073/pnas.1800471115)): $\Delta z_{\text{pub}} = (0.36 + 0.18 \cdot \text{Influence}) \cdot \text{Taper}(k)$ (`~+12%` for `Tier 1–2` professors; `+14%` in `medicine_clinical`/`pharmacy_nursing`/`agri_biotech_vet`), waiving `50%` of out-of-pocket fees.
  - Independence taper ([Ma et al., 2020](https://doi.org/10.1073/pnas.1915516117)): `coauthor_count` `1–2` = `1.0x`, `3` = `0.5x`, `4+` = `0.25x`.
- **`CmdFilePatent{AdvisorID}` (`role:lab_pi`, `Trust >= 70`, `Favor >= 0`, `-2.0 Favor`):**
  - Adds `+0.35` log-odds (`~+8%`), cuts filing fee `-25%` (university tech-transfer), stamps `PatentRecord.LabAdvisorID`, and unlocks `CmdRequestIntro` directly to a Deep-Tech Seed `RelInvestor` for `CmdSpinoutDeepTech`.

### 4.4 2nd-Degree Warm Introductions (`CmdRequestIntro`)

Replaces the legacy `social_action(mentor_intro)` stub (`6m` broker / `6m` global CD; requires `Trust >= 65`, `Favor >= 1.0`; spends `-3.0 Favor` on success, `-1.0` on decline; `+3 Stress`):
- **Target `ContactInfluence` Inheritance:** The introduced node's `ContactInfluence` is anchored to `0.55 * Broker.Influence + 0.45 * TargetCityHubScore` — meaning a Tier-1 Professor or Tier-1 Hub Executive genuinely introduces you to higher-tier VCs, executives, and international recruiters than a local Tier-4 broker!
- **Success Formula (`ComputeLogOdds`):**
  $$z_{\text{intro}} = \text{logit}(0.55) + 0.04 \cdot (\text{BrokerTrust} - 65) + 0.28 \cdot \text{FavorBalance} + 0.015 \cdot (\text{Rep} - 20) + 0.40 \cdot \text{CharismaBias} + 0.30 \cdot \text{DomainCredibility}$$
  clamped `[0.15, 0.94]`. Spawns target deterministically via `SplitRNG(ws.Seed, "warm_intro", brokerID, ws.Clock.Tick)` at warm-start `Trust = 48..58`, `tag:intro_by:<brokerID>`.

### 4.5 Angel / VC Investor Pitch & SFC Minority Co-Investment (`CmdPitchInvestor`)

- **Preconditions:** Living `RelInvestor` (`Trust >= 60`, `Favor >= 0`), owns unbacked `KindBusiness` (`InvestorEquityBps == 0`) or preparing `CmdStartBusiness`/`CmdSpinoutDeepTech` (`6m` pre-seed voucher). Cooldown `12m` per firm; spends `-2.0 Favor`, `+5 Stress`.
- **Funding Odds (`ComputeLogOdds`):**
  $$z_{\text{fund}} = \text{logit}(0.42) + 0.035 \cdot (\text{Trust} - 60) + 0.35 \cdot \mathbb{I}[\text{Patent/Spinout}] + 0.30 \cdot \mathbb{I}[\text{PositiveEBITDA}] + 0.25 \cdot \mathbb{I}[\text{TechWave}] + 0.40 \cdot \text{CharismaBias} + 0.01 \cdot \text{Rep} - 0.60 \cdot \mathbb{I}[\text{Burnout/Indicted}]$$
  clamped `[0.10, 0.90]`.
- **100% SFC Capital & Anti-Arbitrage Conservation:**
  - `tier:angel`: `0.75x–1.25x` founder seed (cap `(6 + 8*Influence)x` median wage) for **`1800–2500 bps` (`18%–25%`)** equity.
  - `tier:vc`: `1.50x–2.50x` founder seed (cap `(18 + 20*Influence)x` median wage) for **`2500–4000 bps` (`25%–40%`)** equity.
  - Capital transfers strictly `CapitalMarketsPoolID -> BusinessID` (`investor:seed_equity`). `InvestorLockUntil = tick + 18` blocks early voluntary exits; dividends and `CmdExitBusiness` route `max(min(proceeds, InvestorPrincipal), MulDiv(proceeds, InvestorEquityBps, 10_000))` (1x liquidation preference vs. pro-rata equity) back to `CapitalMarketsPoolID` (`investor:exit_payout`).

### 4.6 Workplace Rivals (`kernel.RelRival`) & Paid Trade Apprenticeships (`Age 16–20`)

1. **Workplace Rivals (`kernel.RelRival`):**
   - Tracks `Meta["rivalry"]` (`0..100`, start `55`) and `Strength` (respect `25..50`). While unresolved (`rivalry >= 50`), applies `-0.25` promotion log-odds drag if `RelBoss.Trust < 65` and `+0.5/mo` ambient workplace stress.
   - **3 Person-Bound 3-Way Storylets (`PendingInterrupt.TargetID = rivalID`, `12m` min gap):**
     - `rival_credit_theft`: *Document to Boss* (auto-win if `RelBoss.Trust >= 65`, else `INT`/`Rep` roll) vs *Confront Privately* (`CHA`/`WIL` roll -> `-18 Rivalry, +10 Respect`) vs *Absorb* (`+3 Stress, -3 Perf`).
     - `rival_promotion_race` (`3–6m` pre-review): *Outcompete Sprint* (`+6 BW` for `3m`, `+0.45` promo log-odds) vs *Joint Pitch / Truce* (`CHA` roll -> converts `RelRival -> RelColleague` `former_rival`, clearing drag!) vs *Call In Sponsor* (`-2.0 Favor` with `RelBoss`/`RelMentor`).
     - `rival_reconcile_crossroads` (`rivalry < 30` or employer change): *Bury the Hatchet* (converts to cross-firm weak-tie `RelColleague`/`RelFriend`) vs *Keep Distance* (clean expiry).
2. **Paid Trade Apprenticeships (`Age 16–20` — `CmdEnrollApprenticeship`):**
   - Eligibility: `Age 16–20`, not in full-time degree or full-time job, non-incarcerated, non-mobility-impaired for physical `elec_hvac`/`industrial_cnc` (all eligible for `it_field_ops`).
   - Duration: `24m` (`36m` in `DEU`, `AUT`, `CHE`, `DNK`, `NLD` dual systems). Workload: `38 BW`.
   - SFC Stipend: `0.42x` Year-1 -> `0.58x` Year-2+ city median wage (`HouseholdPoolID -> ActorID`, taxed via `withholdIncomeTax`).
   - Binds Master Craftsperson (`RelMentor`, `role:trade_master`). On completion: awards `EarnedDegree{Tier: "vocational", MajorID: "applied_trades", SpecializationID: TradeSpec}` + `trade_certified` (*Meister* parity), promotes Master to `former_boss`/`RelMentor` (`+12 Trust, +2.0 Favor`), triggers `65%–95%` Rung-1 job conversion offer (`+6%` pay), and grants `+10%` independent trade-shop launch odds.

---

## 5. Seamless Integration with `v0.13.0` Priority Social Circles, `v0.12.0` Contacts UI & `[/]` Actions Hub

### 5.1 Exact 5-Circle Mapping (`0 / 2 / 5 / 10 BW` — 100% Aligned with `ROMANCE_AND_SOCIAL_SPEC.md` §3)

Preserves the exact 5-slot `CirclePriorities` budget (`0/2/5/10 BW`), the `15 -> 8 BW` base life admin offset in `household.System.computeBandwidth`, and the `<= 3` manual VIP pins (`★ High`, `+3 BW` each):

| Circle Slot & Key | `v0.13.0` Label (EN / RU) | Compact Chip (`80w`) | Mapped `kernel.Relation` Kinds | `Off (0 BW)` | `Low (2 BW)` | `Norm (5 BW)` | `High (10 BW)` | Monthly Upkeep (`High`) |
| :---: | :--- | :---: | :--- | :--- | :--- | :--- | :--- | :---: |
| **1. `family`** | **Family** / **Семья** | `Fam` | `RelParent`, `RelSibling`, `RelChild`, `RelGrandparent`, `RelAuntUncle`, `RelGuardian` | `-0.4/mo` | `0.0/mo` | `+0.6/mo` (cap `80`) | `+1.6/mo` (cap `95`) | `0.03x` wage |
| **2. `partner`** | **Partner** *(or Dating)* / **Партнёр** | `Part` | `RelPartner`, `RelSpouse`, `RelAppMatch`, romantic `RelAcquaintance` | `-2.5 Rom`, `+3.5 Strain` | `-0.6 Rom`, `+0.8 Strain` | `+0.5 Rom`, `-0.5 Strain` | `+1.8 Rom`, `-2.0 Strain`, `+1.2 Trust` | `0.06x` wage |
| **3. `friends`** | **Friends & Alumni** / **Друзья и вып.** | `Frnd` | `RelFriend` (incl. `alumni:school`, `alumni:uni`, hobby friends), `RelPeer` | `-0.8/mo` | `-0.2/mo` | `+0.6/mo` (cap `75`) | `+1.8/mo` (cap `92`), `+0.15 Favor/qtr` | `0.04x` wage |
| **4. `work`** | **Mentors, Teachers & Career** / **Наставники и карьера** | `Car` | `RelTeacher`, `RelCoach`, `RelProfessor`, `RelBoss`, `RelColleague`, `RelMentor`, `RelProtege` *(excludes `RelRival`)* | `-0.6/mo`, `-1.0 Perf` | `0.0/mo` | `+0.6/mo`, `+0.5 Perf` | `+1.6/mo`, `+1.4 Perf`, `+0.4 Rep`, `+0.15 Favor/qtr` | `0.03x` wage |
| **5. `useful`** *(unifies `v0.12.0` `hobby`/`useful`)* | **Useful & Business** / **Деловые и клубы** | `Biz` | `RelInvestor`, `RelClient` (`key_client`, `recruiter`, `union_rep`, `civic_official`), `RelServicePro`, `v0.11.2` `tag:hobby` peers | `-0.8/mo` | `0.0/mo` | `+0.7/mo`, hobby XP `x1.15` | `+1.8/mo`, hobby XP `x1.35`, `+0.15 Favor/qtr`, client stability `+4%` | `0.04x` wage |

- **Focus Synergies (`0` Extra BW):** `FocusNetwork` boosts `friends`, `partner`, `useful` (`+25%` encounter rate); `FocusGrindCareer` boosts `work` (`-1` pressure on `partner`/`friends`); `FocusUpskill` boosts `RelTeacher`, `RelProfessor`, and campus `RelFriend`; `FocusScoutDeals` boosts `useful` (`RelInvestor`/`RelClient`/`RelServicePro`) and `RelMentor`; `FocusRecover` boosts `family` & `partner`.
- **Strict `STRESS_RELIEF_AND_JOY_SPEC.md` Invariance:** Only close personal confidants (`RelSpouse`/`RelPartner`, `<= 3` close `RelFriend`/family, or `1` psychosocial `RelMentor` at `Trust >= 70`) contribute to the capped social buffer inside `BufferMult >= 0.65` (`<= 35%` attenuation) and `MainEffectDrain <= 1.00/mo`. Authority/business contacts (`RelTeacher`, `RelProfessor`, `RelBoss`, `RelInvestor`, `RelClient`, `RelServicePro`) add **`0.0`** passive stress drain and **`0%`** buffer; active `RelRival` adds `+0.5/mo` ambient workplace stress.

### 5.2 Compact `[3] People & Family` TUI Layout (`VISUAL_GUIDELINES.md` Compliant)

Strictly **`<= 2` top-level rounded `PanelBox` borders** (zero nested boxes) across `120x36` and `80x24`:

1. **Line 4 Inline Social Priority Bar:**
   - **Wide (`120x36`, 92 cells):** `Circles: [Fam:Norm] [Part:High] [Frnd:Low] [Car:Norm] [Biz:Low] · Social BW: 16/100 · VIPs: 2/3`
   - **Compact (`80x24`, 58 cells):** `[Fam:N] [Part:H] [Frnd:L] [Car:N] [Biz:L] · BW:16 · ★2/3`
2. **Left Pane (`People & Family` — 6 Typographic Headers, Empty Sections Auto-Hidden):**
   `── Family`, `── Partner & Dating`, `── Friends & Alumni`, `── Mentors, Teachers & Career`, `── Useful & Business`, `── Memorial`.
   Fixed 2-cell cursor prefix (`"> "` / `"  "`), fixed 2-cell pin glyph (`★ ` / `· ` / `▽ ` Unicode; `* ` / `. ` / `v ` ASCII; ` ` / `· ` / ` ` Nerd Fonts with trailing space), compact `Role(Domain)` badge, and fixed-width right metrics (`T:82 · F:+3` or `Riv:64`):

   ```text
   ── Mentors, Teachers & Career (58 inner cells @ 120x36) ──
   > ★ Dr. Elena Volkov · Prof(CS) · T:82 · F:+3
     · Marcus Chen · Ex-Boss(Tech) · T:74 · F:+2
     · Liam O'Connor · Mentor(Tech) · T:68 · F:+1
     ▽ Victor Kroll · Rival(Tech) · Riv:64 · F:-1
   ── Useful & Business ──
     · Sarah Park · VC(Tech) · T:62 · F:+1
     · David Ross · TaxLaw · T:70 · F:0
   ```

   - Truncation uses `ansi.Truncate(..., "…")` exclusively on the name span so right-aligned badges never wrap on `80x24` or Cyrillic labels (`Проф(ИТ)`, `Экс-босс`, `Ментор`, `Соперн.`).
3. **Right Pane (`Contact Detail & Milestones` @ `120x36`; 6-line strip @ `80x24`):**
   - Surfaces full context without cluttering list rows: Name, Age, Role & Faculty/Employer/Rung, City (`CityHubTier` badge, e.g., `Global Hub` / `[LDR]`), **Reach / Influence tier** (`Local / Regional / National / Global Elite`, derived cleanly from `ContactInfluence` — zero raw decimals!), `Trust` bar, `Favor` meter (`-10..+10`), active Letter/Voucher badge, and context-filtered upfront-gated actions (`[Enter]` / `[1..5]` -> `ActionPreviewDTO`, plus `[P: Pin ★/·/▽]`).

### 5.3 `[/]` Actions Hub Integration (`V010_ACTIONS_HUB_CONFIG_SPEC.md`)

| Actions Hub Category (`ActionCategoryID`) | Registered `v0.13.0` Actions (`internal/sim/queries_actions.go`) | Deterministic Default Target (When Opened Outside `[3] People`) |
| :--- | :--- | :--- |
| **`people` (`[4] People & Family`)** | `Set Social Circle Priorities`, `Ask Recommendation / Career Referral`, `Request 2nd-Degree Warm Intro`, `Build Reciprocity (Help / Reference / Mentor)`, `Resolve Active Rivalry` | Highest-`ContactInfluence` eligible contact (tie-break ascending `RelationID`), explicitly named in `Subtitle`. |
| **`education` (`[2] Education & Credentials`)** | `Enroll in Paid Trade Apprenticeship (Age 16–20)` | Best-fit `TradeSpec` (`elec_hvac`/`industrial_cnc`/`it_field_ops`) with upfront `[Ready]`/`[Age 16–20]` badge. |
| **`business` (`[3] Business & Ventures`)** | `Pitch Angel / VC Investor` | Highest-influence active `RelInvestor` + first eligible unbacked firm or granted patent. |

### 5.4 Contact Profile Display: Live Occupation & Labeled Financial Status (`[3] People` & `[i]` Drawer)

Eliminates bare, unlabeled dollar numbers on contact rows (`internal/tui/views_v01b.go:371`, `L420` where `$0` or raw net worth floats without context) by surfacing readable occupation and explicitly labeled financial status across both `[3] People & Family` and `[i]` Drawer:

- **`SocialContactRow` / `CohortPeerRow` Additions (`internal/sim/queries.go`, `omitempty`):**
  - `OccupationText string`: Live localized career title, student degree/faculty, `"Retired"`/`"На пенсии"`, `"Business Owner"`/`"Владелец бизнеса"`, `"Homemaker"`, or child school status (instead of only showing Age + City).
  - `WealthTierText string` + `MonthlyIncomeText string` + `NetWorthText string`: Formatted through active Display Currency settings (`v0.10.0` `config.yaml`).
- **TUI Rendering (`internal/tui/views_v01b.go`, `internal/tui/drawer.go`):**
  - Left list sub-row shows concise `OccupationText · Tier` (e.g., `Senior Engineer · Comfort.` / `Ведущий инженер · Достаток` instead of bare `$12K` or `$0`).
  - Right `Detail & Milestones` pane and `[i]` Drawer display explicitly labeled rows:
    - EN: `Occupation: ...` and `Finances: Net Worth $42K · Income $6.2K/mo (Comfortable)` (or `Student · Dependent on family`).
    - RU: `Занятие: ...` and `Финансы: Капитал $42K · Доход $6.2K/мес. (Достаток)`.
  - Pre-`18` dependents and retirees without salary render explicit status (`Зависим от семьи` / `Пенсионер`), never a confusing `$0`.

---

## 6. Go Schema (`omitempty`), Pre-Mortem Failure Modes & Verification Contract

### 6.1 Backward-Compatible Go Schema (`omitempty`, Zero Kernel Rewrites)

#### 1. `internal/kernel/graph.go` (Additive Constants Only)

```go
const (
	// v0.12.0 Romantic & Workplace constants (ROMANCE_AND_SOCIAL_SPEC.md §4.1):
	RelAppMatch     = "app_match"
	RelAcquaintance = "acquaintance"
	RelColleague    = "colleague"
	RelBoss         = "boss"
	RelPartner      = "partner"
	RelExPartner    = "ex_partner"
	RelExSpouse     = "ex_spouse"
	RelGuardian     = "guardian"

	// v0.13.0 Life-Stage Networking & Social Capital constants:
	RelTeacher    = "teacher"
	RelCoach      = "coach"
	RelProfessor  = "professor"
	RelProtege    = "protege"
	RelInvestor   = "investor"
	RelClient     = "client"
	RelServicePro = "service_pro"
)
```

#### 2. `internal/domain/modern/components.go` (Additive `omitempty` Structs & Fields)

```go
// CityHubTier classifies any of Worldline's 1,116 cities deterministically from CityComponent metrics.
const (
	CityHubGlobal     = 1 // CityHubScore >= 0.70 (NYC, Singapore, London, Tokyo, Frankfurt, Berlin, Zurich)
	CityHubMajorMetro = 2 // 0.52..0.69
	CityHubRegional   = 3 // 0.30..0.51 (Istanbul, Warsaw, Lagos corridor)
	CityHubLocal      = 4 // < 0.30
)

// RecommendationLetter records an active, single-use academic or career endorsement voucher.
type RecommendationLetter struct {
	ID            string          `json:"id"`
	Category      string          `json:"category"`                  // "undergrad", "grad_phd", "career"
	IssuerID      kernel.EntityID `json:"issuer_id"`
	IssuerKind    string          `json:"issuer_kind"`
	IssuerInf     float64         `json:"issuer_influence,omitempty"`// 0.25..1.00 snapshot at issuance
	FacultyID     string          `json:"faculty_id,omitempty"`
	TrackID       string          `json:"track_id,omitempty"`
	SectorID      string          `json:"sector_id,omitempty"`
	OddsLogDelta  float64         `json:"odds_log_delta"`
	ScholarshipPt float64         `json:"scholarship_pt,omitempty"`
	OfferBumpPct  float64         `json:"offer_bump_pct,omitempty"`
	BypassScreen  bool            `json:"bypass_screen,omitempty"`
	IssuedAt      kernel.Tick     `json:"issued_at"`
	ExpiresAt     kernel.Tick     `json:"expires_at"`
}

// ApprenticeshipState tracks an active Age 16-20 paid dual-system trade apprenticeship.
type ApprenticeshipState struct {
	TradeSpec       string            `json:"trade_spec"`                 // "elec_hvac", "industrial_cnc", "it_field_ops"
	MasterID        kernel.EntityID   `json:"master_id"`
	MonthsRemaining int               `json:"months_remaining"`
	MonthsCompleted int               `json:"months_completed"`
	CountryISO3     string            `json:"country_iso3"`
	Currency        kernel.ResourceID `json:"currency"`
	MonthlyStipend  kernel.Amount     `json:"monthly_stipend"`
	BandwidthCost   int               `json:"bandwidth_cost"`             // 38 BW
}

// InvestorTermVoucher records a 6m pre-seed investor commitment for CmdStartBusiness / CmdSpinoutDeepTech.
type InvestorTermVoucher struct {
	InvestorID     kernel.EntityID `json:"investor_id"`
	Tier           string          `json:"tier"`                       // "angel" | "vc"
	SectorID       string          `json:"sector_id"`
	MatchMult      float64         `json:"match_mult"`
	MaxCheckLocal  kernel.Amount   `json:"max_check_local,omitempty"`  // ContactInfluence-scaled check ceiling
	EquityBps      int64           `json:"equity_bps"`                 // 1800..4000 (18%..40%)
	LaunchLogDelta float64         `json:"launch_log_delta"`
	ExpiresAt      kernel.Tick     `json:"expires_at"`
}

// SocialProfileComponent (CompSocial = "modern:social") — unified v0.12.0-v0.13.3 social state.
type SocialProfileComponent struct {
	DatingProfile        DatingProfileConfig        `json:"dating_profile,omitempty"`
	HouseholdFinanceMode string                     `json:"household_finance_mode,omitempty"`
	CirclePriorities     map[string]string          `json:"circle_priorities,omitempty"` // family|partner|friends|work|useful -> off|low|norm|high
	ContactPins          map[kernel.EntityID]string `json:"contact_pins,omitempty"`      // EntityID -> pin_high|pin_normal|pin_low
	ActiveLetters        []RecommendationLetter     `json:"active_letters,omitempty"`    // max 1 per category
	ActiveInvestorOffer  *InvestorTermVoucher       `json:"active_investor_offer,omitempty"`
	Apprenticeship       *ApprenticeshipState       `json:"apprenticeship,omitempty"`
	ActionCooldowns      map[string]kernel.Tick     `json:"action_cooldowns,omitempty"`
	Will                 WillConfig                 `json:"will,omitempty"`
	TermLifeCoverageUSD  kernel.Amount              `json:"term_life_coverage_usd,omitempty"`
}
```

#### 3. Additive `omitempty` Fields on Existing Structs (`components.go` & `queries.go`)

- **`EarnedDegree` (`components.go:143`) & `PersonComponent` (`components.go:276`):** Consume `InstTier int \`json:"inst_tier,omitempty"\`` (`1..4` from `GLOBAL_TUITION_AND_UNI_TIERS_SPEC.md`; defaults cleanly to `2` if `0` on legacy saves).
- **`FirmComponent` (`components.go:103`):** `InvestorID kernel.EntityID`, `InvestorEquityBps int64`, `InvestorPrincipal kernel.Amount`, `InvestorLockUntil kernel.Tick` (all `omitempty`).
- **`InterviewState` (`components.go:163`):** `ReferredByID kernel.EntityID`, `ReferralLogDelta float64`, `OfferBumpPct float64` (all `omitempty`).
- **`PatentRecord` (`components.go:218`):** `LabAdvisorID kernel.EntityID \`json:"lab_advisor_id,omitempty"\``.
- **`SocialContactRow` (`internal/sim/queries.go:383`):** `CircleID`, `PinLevel`, `RoleBadgeText`, `DomainTag`, `FavorBalance`, `RivalryLevel`, `ContactInfluence`, `ReachTierKey` (`"local"|"regional"|"national"|"global"`), `OriginInstTier`, `OriginCityTier`, `NpcRung`, `IsLDR`, `HasActiveLetter` (all `omitempty`).

### 6.2 Determinism & SFC Invariants

1. **RNG Isolation:** Every spawn, `ComputeCityHubScore` roll, `advanceContactCareerLite`, recommendation roll, warm intro, investor pitch, and rivalry event uses `kernel.SplitRNG(ws.Seed, "<unique_salt>", entityID, ws.Clock.Tick)`. All map iterations sort keys via `slices.Sort`; all graph scans use `ws.Graph.Outgoing` (strict ascending `RelationID` order).
2. **100% Stock-Flow Conservation:** Social circle upkeep (`ActorID -> HouseholdPoolID`), apprenticeship stipends (`HouseholdPoolID -> ActorID` + income tax `ActorID -> TreasuryID`), investor co-investments (`CapitalMarketsPoolID -> BusinessID`), and pro-rata dividends/exits (`BusinessID -> CapitalMarketsPoolID`) execute strictly via `ws.Ledger.Transfer` / `PayWithAutoFX` with `kernel.MulDiv`. `VerifyConservation()` returns `nil` on every tick.

### 6.3 Pre-Mortem Failure Modes & Engineered Controls

| # | Failure Mode | Likelihood | Impact | Concrete Mitigation Built Into Specification |
| :---: | :--- | :---: | :---: | :--- |
| **PM1** | **Letter / Referral Stacking Exploit** | High | High | Max `1` active `RecommendationLetter` per category (`undergrad`, `grad_phd`, `career`), `12m` expiry, `12m` target / `6m` category cooldowns, `ComputeLogOdds` saturation `[0.05, 0.95]`. |
| **PM2** | **Investor Seed-and-Exit Arbitrage** | High | Critical | External capital transfers strictly to `BusinessID`; `18m` exit lockup (`InvestorLockUntil`); `CmdExitBusiness` enforces 1x liquidation preference vs. pro-rata `InvestorEquityBps` routed back to `CapitalMarketsPoolID`. |
| **PM3** | **Graph / Snapshot Bloat Over 90-Year Lives** | Medium | High | Hard `<= 28` non-family living cap + `<= 3` transient `RelAppMatch`; quarterly deterministic pruning; scalar-only `advanceContactCareerLite` (`<= 4` alumni, zero ledger/entity allocations). |
| **PM4** | **Favor Farming / Stress-Exploit Resurgence** | High | High | `CmdNetworkGive` always adds `+2..+3 Stress` (zero stress relief), enforces `6m`/`3m` cooldowns in `Plan()`, caps passive favor drip at `+2.0`, and hard-blocks cash `gift_support` on teachers/professors/bosses/investors/officials. |
| **PM5** | **Bandwidth & Stress Buffer Drift (`v0.10.2`)** | Medium | High | Reuses `ROMANCE_AND_SOCIAL_SPEC.md` `15 -> 8 BW` admin offset; authority/business contacts contribute `0` passive stress drain and `0%` `BufferMult` (`<= 35%` attenuation & `<= 1.00/mo` caps intact). |
| **PM6** | **Merit & License Gate Bypass via Referrals** | Medium | High | `SatisfiesDegree`, `RequiredCredTag`, `MajorGateMode == Hard`, and statutory visa requirements remain unbypassable; referrals shift odds only among qualified candidates. |
| **PM7** | **Tier-1 Hub / Elite-Uni Runaway Inequality Snowball** | Medium | High | Every subsystem enforces an explicit hard cap on `DomainNetScore` (`+0.12` passive invite, `+0.40` exec promo, `+0.85` business launch, `maxActiveOpportunities = 3`), Tier-1 hubs impose higher living costs (`1.1x–1.65x`) + `1.25x` rivalry + faster idle decay, and scholarships / Study Abroad (`v0.14.1`) / trade mastery give low-income births achievable upward paths inside `BALANCE_METHODOLOGY_RESEARCH.md` ceilings. |
| **PM8** | **SimLOD Developing Megacity Misclassification** | Medium | Medium | `ComputeCityHubScore` weights `wageScore * popScore` interaction ([Glaeser & Resseger, 2010](https://doi.org/10.1111/j.1467-9787.2009.00635.x)), keeping low-wage megacities in `Tier 3` (`Regional`) while high-wage specialized hubs (`Zurich`, `Frankfurt`, `Austin`, `London`, `NYC`, `Singapore`) classify accurately into `Tier 1–2`. |
| **PM9** | **Pre-`v0.13.0` Snapshot Breakage & `80x24` RU Overflow** | Medium | High | All new fields carry `omitempty` with deterministic defaults (`InstTier = 2`, `Favor = 0.0`, balanced circles = `11 BW`); fixed-width 2-cell pin glyphs and `ansi.Truncate` enforced by `layout_test.go`. |

### 6.4 Verification & CI Test Contract

1. **Determinism & Backward Compatibility (`internal/sim`):**
   - `go test -race -count=5 ./internal/sim -run TestDeterminism` spanning full life-stage networking (school -> teacher letter -> Tier-1/Tier-3 university -> professor co-authorship -> patent -> warm intro to VC -> spinout -> rival truce -> protégé -> 90-year soak) plus pre-`v0.13.0` snapshot round-trip parity.
2. **Location/Prestige Coupling & Opportunity Pipeline Unit Tests (`internal/systems/{social,career,opportunities}`):**
   - `TestCityHubScoreClassification`: asserts `NYC`/`Singapore`/`Frankfurt`/`London`/`Zurich`/`Tokyo` -> `Tier 1`, `Istanbul` -> `Tier 3`, `Lagos` -> `Tier 3/4`, small developing SimLOD town -> `Tier 4` (zero megacity misclassification).
   - `TestInstitutionTierNetworkDivergence`: compares `Tier 1 Global Elite` vs `Tier 4 Under-Resourced` cohorts over 20 years, verifying higher `ContactInfluence`, faster `alumni:uni` rung progression/founder rate, and bounded downstream odds lifts within hard caps.
   - `TestOpportunityNetworkWeighting`: verifies high-influence recruiters/professors/founder-alumni/cross-border ties shift `headhunter_pitch`/`cofounder_pitch`/`research_fellowship`/`expat_posting` probabilities while preserving `maxActiveOpportunities = 3` and `NotSeekingJob` opt-out.
3. **SFC Conservation, Reciprocity & Anti-Exploit Tests (`internal/sim`):**
   - `TestInvestorCoInvestExitConservation` (SFC exactness, `18m` lockup, 1x preference vs. pro-rata exit).
   - `TestApprenticeshipLifecycle` (`Age 16–20`, `38 BW`, `DEU` 36m vs `USA` 24m, SFC stipend + tax, `applied_trades` award + Master offer).
   - `TestRecommendationReciprocityAndTieGradient` (`1` letter/category cap, `FavorBalance >= -3.0`, authority anti-bribery block, Rajkumar digital weak-tie vs non-digital strong-tie gradient, unbypassable license gates).
   - `TestGraphO1BudgetAndRivalResolution` (100-year soak `<= 28` non-family living contacts, deterministic pruning, all 3 `RelRival` storylet branches).
4. **Balance & Visual TUI Verification (`tools/balance`, `packs`, `internal/tui`):**
   - `tools/balance -mc -seeds 200 -strict` confirms adult `Stress` (`35–60`), `BufferMult >= 0.65`, `MainEffectDrain <= 1.00/mo`, and wealth corridors (`$1M–$4M` salaried, `$10M–$50M` founder) across both Tier-1 hub and regional starts.
   - `go test ./packs/...` (`en`/`ru` locale parity) + `go test -race ./internal/tui/...` (`assertFrameGeometry` across `en`/`ru` × `120x36`/`100x30`/`80x24` × `Unicode`/`Nerd`/`ASCII`) + `make shots` visual inspection.

---

## Sources

- Allen, T. D., Eby, L. T., Poteet, M. L., Lentz, E., & Lima, L. (2004). *Career Benefits Associated With Mentoring for Protégés: A Meta-Analysis.* Journal of Applied Psychology, 89(1), 127–136: [https://doi.org/10.1037/0021-9010.89.1.127](https://doi.org/10.1037/0021-9010.89.1.127)
- Brown, M., Setren, E., & Topa, G. (2016). *Do Informal Referrals Lead to Better Matches? Evidence from a Firm's Employee Referral System.* Journal of Labor Economics, 34(1), 161–209: [https://doi.org/10.1086/682338](https://doi.org/10.1086/682338)
- Burks, S. V., Cowgill, B., Hoffman, M., & Housman, M. (2015). *The Value of Hiring through Employee Referrals.* Quarterly Journal of Economics, 130(2), 805–839: [https://doi.org/10.1093/qje/qjv010](https://doi.org/10.1093/qje/qjv010)
- Burt, R. S. (2004). *Structural Holes and Good Ideas.* American Journal of Sociology, 110(2), 349–399: [https://doi.org/10.1086/421787](https://doi.org/10.1086/421787)
- Chetty, R., Jackson, M. O., Kuchler, T., Stroebel, J., et al. (2022). *Social Capital I: Measurement and Associations with Economic Mobility.* Nature, 608, 108–121: [https://doi.org/10.1038/s41586-022-04996-4](https://doi.org/10.1038/s41586-022-04996-4)
- Dustmann, C., Glitz, A., Schönberg, U., & Brücker, H. (2016). *Referral-Based Job Search Networks.* The Review of Economic Studies, 83(2), 514–546: [https://doi.org/10.1093/restud/rdv045](https://doi.org/10.1093/restud/rdv045)
- Glaeser, E. L., & Resseger, M. G. (2010). *The Complementarity Between Cities and Skills.* Journal of Regional Science, 50(1), 221–244: [https://doi.org/10.1111/j.1467-9787.2009.00635.x](https://doi.org/10.1111/j.1467-9787.2009.00635.x)
- Gouldner, A. W. (1960). *The Norm of Reciprocity: A Preliminary Statement.* American Sociological Review, 25(2), 161–178: [https://doi.org/10.2307/2092623](https://doi.org/10.2307/2092623)
- Granovetter, M. S. (1973). *The Strength of Weak Ties.* American Journal of Sociology, 78(6), 1360–1380: [https://doi.org/10.1086/225469](https://doi.org/10.1086/225469)
- Kuncel, N. R., Kochevar, R. J., & Ones, D. S. (2014). *A Meta-Analysis of Letters of Recommendation in College and Graduate Admissions: Reasons for Hope.* International Journal of Selection and Assessment, 22(1), 101–107: [https://doi.org/10.1111/ijsa.12060](https://doi.org/10.1111/ijsa.12060)
- Lerner, J., & Malmendier, U. (2013). *With a Little Help from My (Random) Friends: Success and Failure in Post-Business School Entrepreneurship.* The Review of Financial Studies, 26(10), 2411–2452: [https://doi.org/10.1093/rfs/hht024](https://doi.org/10.1093/rfs/hht024)
- Ma, Y., Mukherjee, S., & Uzzi, B. (2020). *Mentorship and Protégé Success in STEM Fields.* Proceedings of the National Academy of Sciences (PNAS), 117(25), 14077–14083: [https://doi.org/10.1073/pnas.1915516117](https://doi.org/10.1073/pnas.1915516117)
- Mac Carron, P., Kaski, K., & Dunbar, R. (2016). *Calling Dunbar's Numbers.* Social Networks, 47, 151–155: [https://doi.org/10.1016/j.socnet.2016.06.003](https://doi.org/10.1016/j.socnet.2016.06.003)
- National Association for College Admission Counseling (NACAC). *Factors in College Admission / State of College Admission:* [https://www.nacacnet.org/](https://www.nacacnet.org/)
- OECD (2018). *Seven Questions about Apprenticeships: Answers from International Experience.* OECD Publishing, Paris: [https://doi.org/10.1787/9789264306486-en](https://doi.org/10.1787/9789264306486-en)
- Pallais, A., & Sands, E. G. (2016). *Why the Referential Treatment? Evidence from Field Experiments on Referrals.* Journal of Political Economy, 124(6), 1793–1828: [https://doi.org/10.1086/688818](https://doi.org/10.1086/688818)
- Rajkumar, K., Saint-Jacques, G., Bojinov, I., Brynjolfsson, E., & Aral, S. (2022). *A Causal Test of the Strength of Weak Ties.* Science, 377(6612), 1304–1310: [https://doi.org/10.1126/science.abl4476](https://doi.org/10.1126/science.abl4476)
- Reed, D., Yung-Hsu Liu, A., Kleinman, R., Mastri, A., Reed, D., Sattar, S., & Ziegler, J. (2012). *An Effectiveness Assessment and Cost-Benefit Analysis of Registered Apprenticeship in 10 States.* Mathematica Policy Research / U.S. Department of Labor ETA: [https://www.dol.gov/agencies/eta/research/publications/effectiveness-assessment-and-cost-benefit-analysis-registered-apprenticeship](https://www.dol.gov/agencies/eta/research/publications/effectiveness-assessment-and-cost-benefit-analysis-registered-apprenticeship)
- Sekara, V., Deville, P., Ahnert, S. E., Barabási, A.-L., Sinatra, R., & Lehmann, S. (2018). *The Chaperone Effect in Scientific Publishing.* Proceedings of the National Academy of Sciences (PNAS), 115(50), 12603–12607: [https://doi.org/10.1073/pnas.1800471115](https://doi.org/10.1073/pnas.1800471115)
- Shane, S., & Cable, D. (2002). *Network Ties, Reputation, and the Financing of New Ventures.* Management Science, 48(3), 364–381: [https://doi.org/10.1287/mnsc.48.3.364.7731](https://doi.org/10.1287/mnsc.48.3.364.7731)
- Zhou, W.-X., Sornette, D., Hill, R. A., & Dunbar, R. I. M. (2005). *Discrete Hierarchical Organization of Social Group Sizes.* Proceedings of the Royal Society B: Biological Sciences, 272(1561), 439–444: [https://doi.org/10.1098/rspb.2004.2970](https://doi.org/10.1098/rspb.2004.2970)
- Zimmerman, S. D. (2019). *Elite Colleges and Upward Mobility to Top Jobs and Top Incomes.* American Economic Review, 109(1), 1–47: [https://doi.org/10.1257/aer.20171019](https://doi.org/10.1257/aer.20171019)
