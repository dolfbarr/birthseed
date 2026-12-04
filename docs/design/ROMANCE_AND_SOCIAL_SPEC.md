# Worldline Romantic Relationships, Family & Priority Social Loop Specification (`v0.12.0`–`v0.13.3`)

- **Target Document Path:** `docs/design/ROMANCE_AND_SOCIAL_SPEC.md`
- **Target Releases:** `v0.12.0`–`v0.13.3` *(upstream hooks: `v0.10.2` Balance Envelopes, `v0.11.2` Hobbies; downstream hooks: `v0.14.0`–`v0.14.1` Visas & International Marriage, `v0.18.0` Russian 6-Case Grammar)*
- **Status:** Signed-Off Design Specification (Locked `R1`–`R5` Decisions; Aligned with [`docs/architecture/ROADMAP.md`](../architecture/ROADMAP.md))
- **Codebase Baseline Audited:** `v0.7.0` (`internal/systems/social/system.go`, `internal/sim/commands_social.go`, `internal/sim/commands_modern.go`, `internal/sim/queries.go`, `internal/domain/modern/{components,aptitude,defs}.go`, `internal/kernel/{graph,state,contracts}.go`, `internal/systems/{household,events,opportunities}/system.go`, `internal/statsdb/names.go`, `internal/sim/bootstrap.go`, `internal/tui/{views_v01b,model}.go`, `packs/modern-2026/storylets.yaml`)
- **Engineering Invariants:** Zero kernel rewrites; 100% bit-exact determinism (`kernel.SplitRNG`, sorted graph/currency iteration, `TestDeterminism -count=5`); 100% Stock-Flow Consistency (`VerifyConservation()`); `Preview()` / `Execute()` two-phase parity; bilingual `en`/`ru` `packcheck` parity; compliance with [`docs/design/VISUAL_GUIDELINES.md`](../design/VISUAL_GUIDELINES.md) and [`docs/engineering/PROBABILITY_CALIBRATION.md`](../engineering/PROBABILITY_CALIBRATION.md).

---

## 0. Executive Summary, Baseline Audit & Release Sequencing (`v0.12.0`–`v0.13.3`)

### 0.1 Verified Gaps in the Current `v0.7.0` Implementation

| Area | Current Code Location | Verified Defect / Limitation |
| :--- | :--- | :--- |
| **Marriage** | `internal/sim/commands_social.go:174-286` (`marryHandler`) | `TargetID == 0` spawns a stranger out of thin air; marrying an existing adult contact has `0` courtship/trust gate, `100%` deterministic acceptance, no orientation/compatibility check, and writes unused `Meta["co_ownership"] = 1`. |
| **Divorce** | `internal/sim/commands_social.go:304-368` (`divorceHandler`) | Splits only `ActorID`'s residence-currency cash 50/50 (ignoring spouse balances, equities, bonds, real estate, businesses, alimony, custody, child support); deletes `RelSpouse` without leaving an `ex_spouse` edge; has no button in `RenderSocialTab`. |
| **Relocation** | `internal/sim/commands_modern.go:1265-1316` (`relocateHandler`) | Moves only `ActiveActorID`'s `ResidenceCityID`/`ResidenceCountryID`, stranding spouse and minor children silently in the prior city with zero long-distance strain or move-together negotiation. |
| **Childbearing** | `internal/sim/commands_social.go:386-511` (`haveChildHandler`) | Flat `100%` deterministic roll for ages `18–58`; requires no partner; attaches `RelChild`/`RelParent` only to `ActorID` (not the spouse); lacks biological fertility decline, IVF/surrogacy, and adoption. |
| **Inheritance & Minor Heirs** | `internal/sim/commands_social.go:594-713` (`passToHeirHandler`), `internal/sim/queries.go:457-505` | Single-heir only; rejects all minor children (`Age < 18`) with no guardianship or minor trust path; lacks wills, spousal share, country forced-heirship rules, and pre-estate debt settlement. |
| **Social Graph & Anti-Micro** | `internal/systems/social/system.go:83-244`, `internal/tui/views_v01b.go:244-320` | Flat `-0.25/mo` decay on `RelFriend`/`RelMentor`; `growOrganicFriends` only spawns generic `RelFriend` (cap `8`); zero workplace colleagues/bosses, hobby contacts, or dating pool; forces repetitive 1-on-1 `[G: Spend Time]` clicks with zero cooldown or bandwidth cost. |
| **Identity & Naming** | `internal/domain/modern/components.go:143-196`, `internal/statsdb/names.go:526-618` | `PersonComponent` has no `BiologicalSex`, `GenderIdentity`, or `RomanticOrientation`. `culturePools` already alternates even=male / odd=female first names (`GenerateRelativeIdentity`), but `GenerateIdentity` ignores sex and East Slavic surnames/nationalities lack feminine forms (`Алина Соколов` instead of `Алина Соколова`). |
| **Romance Storylets** | `packs/modern-2026/storylets.yaml:540-575`, `internal/kernel/state.go:64-75` | Single `personal_relationship_spark` grants stats only without touching `RelationGraph`; `PendingInterrupt` lacks `TargetID` for binding narrative modals to specific NPCs. |

### 0.2 Six-Release Atomic SemVer Breakdown (`v0.12.0`–`v0.13.3`)

Aligned with [`docs/architecture/ROADMAP.md`](../architecture/ROADMAP.md), this specification delivers across six independently playable, independently testable atomic SemVer releases (`v0.12.0`–`v0.13.3`, with `v0.12.2` Expanded Relationships & `v0.13.0` Networking archived separately), consuming `v0.11.2` hobbies and feeding downstream `v0.14.0`–`v0.14.1` international visas and `v0.18.0` Russian 6-case grammar:

```mermaid
flowchart LR
    V112["v0.11.2 Health, Habits & Hobbies"] --> V120["v0.12.0 Categorized Contacts, Online Dating & Courtship"]
    V120 --> V121["v0.12.1 Strain, Finances, Prenups & Contested Divorce"]
    V121 --> V130["v0.13.0 Priority Social Circles & VIP Pins"]
    V130 --> V131["v0.13.1 Identity, Transition & Family Law"]
    V131 --> V132["v0.13.2 Biological Fertility, 9m Pregnancy, IVF & Adoption"]
    V132 --> V133["v0.13.3 Custody, Wills, Forced Heirship, Business Handover & Term Life"]
    V133 --> V140["v0.14.0-v0.14.1 Visas & International Marriage"]
    V133 --> V180["v0.18.0 RU 6-Case Grammar"]
```

| Milestone | Scope | Schema / Architectural Contract |
| :--- | :--- | :--- |
| **`v0.12.0` — Categorized Contacts, Online Dating Sites/Apps & Courtship Lifecycle** | Categorized Contacts Panel (`Family`, `Partner / Dating`, `Friends`, `Work & Boss`, `Useful / Hobby`, `Memorial`); 6 organic partner discovery funnels + expanded **Online Dating Sites & Apps (Locked R5)** (profile creation, match queue, messaging, ghosting/catfishing, subscription boost, compatibility scoring); trait/hobby/lifestyle Compatibility & Chemistry engine (consuming `v0.11.2` `HobbiesComponent`); courtship lifecycle (`Acquaintance -> Dating -> Exclusive -> Cohabiting -> Engaged -> Married`) + dates, trips & cohabitation; hard removal of stranger-spawning `Marry(TargetID: 0)`. | Lands lightweight `BiologicalSex`, `GenderIdentity`, `RomanticOrientation` fields on `PersonComponent`, `DatingProfileConfig` on `CompSocial`, and `TargetID` on `PendingInterrupt` immediately so `v0.12.0` attraction matching and gendered naming work cleanly with zero breaking migration in `v0.13.1`. *(Wedding Ceremony Tiers deferred to `ROADMAP.md` Section 5 Deferred Backlog #1.)* |
| **`v0.12.1` — Relationship Strain, Marriage Finances, Prenups & Contested Divorce** | Household Finance Modes (`Separate / Proportional Split / Joint Pool`), Prenuptial Agreements, visible `Strain` gauge & Couples Counseling; state-driven marital crises (workaholic neglect, relocation/LDR strain, financial stress, strain-gated infidelity); Amicable vs Contested Divorce (`Separated / Divorced / Widowed`: 100% SFC marital-gain equity split, prenups, custody hooks, time-limited alimony on `>2.5x` income gap). | Extends `Relation.Meta`/`Tags` (`strain`, `ldr_months`, `marital_start_nw_usd`, `prenup`, `betrayal_scar`), `RelExSpouse`, and `alimony` contracts inside `internal/systems/{social,events,accounting}`. |
| **`v0.13.0` — Priority Social Circles, Focus Synergies & Manual VIP Pins** | Anti-Micromanagement Priority Social Loop: 5 Social Circles (`Off/Low/Norm/High = 0/2/5/10 BW`), automatic Focus synergies (`FocusNetwork`, `FocusGrindCareer`, `FocusUpskill`, `FocusRecover`, `FocusScoutDeals`), up to 3 manual `★ High` VIP pins (`+3 BW` each), and cooldown-gated milestones replacing repetitive `[G: Spend Time]` clicking. | Wires `CirclePriorities` & `ContactPins` on `CompSocial` (`modern:social`) into `household.System.computeBandwidth` (offsetting base life admin `15 -> 8 BW` to preserve `v0.10.2` balance envelopes) and adds `[3] People & Family` Line 4 Social Priority Bar. |
| **`v0.13.1` — Sex/Gender/Orientation, 186-Country Family/Identity Law & Transition Rules** | Full country-gated legal & medical gender transition paths (`Self-ID / Medical-Gated / Restricted`), bilingual naming & feminine Slavic surname inflection (single canonical grammatical gender source for `v0.18.0` `rumorph` Russian 6-case grammar), plus 186-country same-sex recognition & parenting law gates (`GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC.md`). | Populates `worlddata.sqlite` / `CountryComponent` legal-tier attributes (`GenderLGRTier`, `GenderMedTier`, `SameSexUnionTier`, `SameSexParentingTier`, `SurrogacyRegime`). |
| **`v0.13.2` — Biological Fertility, 9-Month Pregnancy Lifecycle, IVF/Surrogacy & Adoption** | Strict `BioSexFemale` max-1 active pregnancy lock + `3m` postpartum cooldown, `ACOG/ASRM` biological fertility curves, 9-month pregnancy & parental leave, IVF/Surrogacy, and Domestic/International Adoption gated by `v0.13.1` country law. | Populates pregnancy fields on `PersonComponent`, gestation/prenatal mechanics, and dual-parent `RelChild` links. |
| **`v0.13.3` — Child Custody, Formal Wills, Forced Heirship, Family Business Handover & Term Life** | Child Custody & Minor Guardianship transfer on divorce/bereavement; Playable Minor-Heir Guardianship Trust unlocking at Age 18; Formal Wills (`intestate`, `equal_family`, `primary_heir`; `2%` vs `5%` probate) + country Forced Heirship (`Pflichtteil`); **Family Business Handover (`FirmComponent.HeirGMID`)**; **Term Life Insurance (`<65` lump-sum payout to heirs upon premature death)**. | Adds `WillConfig`, `CustodyTag` / `RelGuardian`, `TrustLockedUntilTick`, `FirmComponent.HeirGMID`, and `term_life` insurance contracts. *(Philanthropy / Charity Legacy Will deferred to `ROADMAP.md` Section 5 Deferred Backlog #2.)* |

---

## 1. Dedicated Romantic Relationships Lifecycle & Online Dating (`v0.12.0`–`v0.12.1`)

### 1.1 Organic Partner Discovery Funnels & Categorized Contacts (`v0.12.0`)

- **Hard Removal of Stranger Marriage:** `marryHandler.Plan` (`internal/sim/commands_social.go`) rejects `TargetID == 0` with localized error `modern.err.marry_requires_partner`. Marriage strictly requires an existing living adult entity currently in stage `Engaged` (or `Cohabiting`/`Exclusive` with `Trust >= 75` for direct civil elopement).
- **Categorized Contacts Panel (`v0.12.0`):** Replaces the flat contact list in `[3] People & Family` with six structured categories (`Family`, `Partner / Dating`, `Friends`, `Work & Boss`, `Useful / Hobby`, `Memorial`) so romantic prospects, family, and workplace contacts remain scannable without clutter.
- **Six Context-Gated Meeting Funnels:** Evaluated on quarter boundaries (or via player-triggered low-cooldown discovery toggles) inside `social.System`. All spawned prospects match the protagonist's `ResidenceCityID` (unless cross-border dating is enabled), age envelope, and mutual `RomanticOrientation` / `GenderIdentity` compatibility (for dating channels), while platonic channels (`workplace`, `university`, `hobby_club`) spawn mixed-gender contacts who may become friends, colleagues, mentors, or romantic interests organically.

| Channel Key | Unlock Condition | Quarterly Base Rate (`AnnualToTickHazard`-ready) | Prospect Age Distribution | Initial Relation & Chemistry Bias | Gameplay Trade-Off / Flavor |
| :--- | :--- | :---: | :--- | :--- | :--- |
| **`workplace`** | `CareerComponent.EmployerID != 0` or owns active `KindBusiness` | `0.18` (boosted by `Work & Boss` priority / `FocusGrindCareer`) | `max(18, Age + [-6, +12])` | `RelColleague` (`Trust 38–52`) or `RelBoss` | Shared sector/education alignment (`+8` compat); dating direct `RelBoss` adds HR/reputation risk (`-5 Rep` on messy breakup). |
| **`university`** | `EnrolledDegree != "" && DegreeMonthsLeft > 0` | `0.24` (boosted by `FocusUpskill`) | `max(18, Age + [-3, +6])` | `RelAcquaintance` / `RelFriend` (`Trust 42–58`) | Shared academic major (`v0.8.0`) gives `+10` compatibility; highest organic meeting rate for young adults (`18–26`). |
| **`mutual_intro`** | `>= 1` living `RelFriend`, `RelSibling`, or `RelPeer` in same city with `Trust >= 55` | `0.14` (scales with count of close friends) | `max(18, Age + [-5, +5])` | `RelAcquaintance` (`Trust 45–55`, `origin:mutual`) | Pre-vetted by friend's traits (`+10` compatibility floor, lower infidelity/mismatch variance). |
| **`hobby_club`** | `>= 1` active hobby (`v0.11.2` `HobbiesComponent.Hobbies`) or `school_club` | `0.20` (boosted by `Hobby/Club` priority / `FocusNetwork`) | `max(18, Age + [-7, +8])` | `RelAcquaintance` (`Trust 42–56`, shares `>= 1` hobby) | Automatic `+12` shared-hobby chemistry bonus; reliable meeting funnel across all adult ages (`18–75`). |
| **`dating_app`** | Opt-in profile via `CmdManageDatingProfile` (`Age >= 18`, not `Exclusive/Married`, `4 BW` active cost; **see Section 1.1.1**) | `0.45` base (`+45%` with Subscription Boost; populates Match Queue, max `3` active) | Player-configured `AgeBracket` (default `Age ± 6`) | `RelAppMatch` / `RelAcquaintance` (`Trust 30–40`, `origin:app`) | Fast access even for introverts/new movers; full profile, messaging, compatibility scoring, ghosting/catfishing, and optional subscription boost loop (Section 1.1.1). |
| **`nightlife`** | `Age >= 18`, `LifestyleTier >= Modest` or `gregarious` / `risk_taker`, city `Population >= 250k` | `0.12` (x`1.35` in high-density cities like NYC/Tokyo/Berlin) | `max(18, Age + [-5, +7])` | `RelAcquaintance` (`Trust 28–42`, `origin:nightlife`) | High spark variance (can roll instant `Magnetic` chemistry or short incompatible fling); mild cash/stress cost. |

- **Graph Entity Budget & O(1) Hygiene:** To keep snapshots compact and simulation tick cost bounded:
  - Hard living non-family caps per protagonist: `<= 8` `RelFriend`, `<= 4` `RelColleague`/`RelBoss`/`RelMentor`, `<= 4` `RelAcquaintance` / active romantic prospects, and `<= 3` uncontacted `RelAppMatch` queue slots.
  - Non-family acquaintances with `Trust < 15`, no romantic/ex-partner tag, and `>= 24` months without interaction are deterministically pruned from the active graph (keeping `RelExSpouse`, co-parents, and birth family forever).

#### 1.1.1 Online Dating Sites & Apps (`v0.12.0` — Locked R5)

Online dating operates as a dedicated, structured discovery and screening subsystem inside `social.System` and `[3] People & Family -> Partner / Dating` (and `[/]` Actions Hub), using trademark-safe generic platform archetypes (zero real-world brand names):

1. **Profile Creation & Configuration (`CmdManageDatingProfile`):**
   - **Eligibility & Upkeep:** Available from `Age >= 18` whenever the active character is not `Exclusive`, `Cohabiting`, `Engaged`, or `Married` (`4 BW` persistent social attention while active; auto-pauses cleanly upon entering `stage:exclusive` or disabling profile).
   - **Configurable Profile Settings (`DatingProfileConfig`):**
     - `PlatformStyle`: `"casual_app"` (high-volume swipe feed: `1.25x` match rate, wider compatibility variance `±15`, higher baseline ghosting) vs `"serious_site"` (long-term matchmaking portal: `0.80x` match rate, `+8` compatibility floor, lower ghosting, stronger intent alignment).
     - `Intent`: `"casual" | "long_term" | "marriage_minded"` (shapes match scoring, `Ask Out` / `Become Exclusive` odds, and ghosting risk).
     - `AgeBracket`: Player-selectable `[MinAge, MaxAge]` (`min >= 18`, default `max(18, Age-6)` to `Age+6`).
     - `SearchRadius`: `"local_city"` (default) or `"cross_border"` (connects directly into `v0.14.1` international marriage / cross-border LDR hooks).
     - `BioPresentation`: `"authentic"` (baseline match rate, truthful trait signaling, `0%` self-misrepresentation penalty), `"polished"` (`+18%` match rate, `-4` first-date trust if lifestyle/traits diverge), or `"exaggerated"` (`+35%` match rate, high first-date backfire `-15` Trust / walkout risk if exposed).
2. **Matches & Compatibility Scoring (`Dating Match Queue`):**
   - Evaluated deterministically on tick cadence via `SplitRNG(ws.Seed, "dating_match", actorID, tick)`, maintaining up to `3` active uncontacted candidates (`RelAppMatch`, auto-expiring after `3m` untouched to maintain O(1) graph size).
   - **Dating Compatibility Score (`0..100`):** Extends Section 1.3's 6-factor engine (personality axes, shared `v0.11.2` `HobbiesComponent.Hobbies`, age gap, lifestyle/financial alignment, `CharismaOddsBias`, orientation/gender gate) with:
     - **Intent Alignment:** `+10` exact match (`marriage_minded + marriage_minded`, etc.), `0` adjacent (`long_term + marriage_minded`), `-14` opposing (`casual` vs `marriage_minded`).
     - **Profile Fog-of-War:** Before messaging, match cards show age, occupation/education, stated intent, and a coarse estimated compatibility band (`±12` noise). Messaging narrows the uncertainty band and reveals true traits before spending cash on a date.
3. **Messaging & Pre-Date Screening (`CmdDatingMessage`):**
   - Players interact with up to `3` active app matches (`stage:app_match`, `1m` cooldown per match) before committing to `Ask Out`:
     - **`Casual Chat`** (`0` cash): Light rapport (`+4..8 Trust`, `+3..6 Romance`), reveals `1` trait or hobby.
     - **`Deep Values Check`** (`0` cash): Reveals `2` traits/lifestyle/intent indicators, narrows compatibility uncertainty to `±3`, cuts catfishing surprise risk by `-60%`, and yields `+8..12 Trust` when compatible (or fast clean incompatibility signal if values clash).
     - **`Verify Video Call`** (`0` cash, one-time): Eliminates profile catfishing ambiguity (`-80%` catfish risk) and verifies age/presentation before meeting in person.
     - **`Ask Out`** (transitions to `stage:dating` via `ComputeLogOdds` with transparent `ActionPreviewDTO`) or **`Unmatch`** (instant cleanup, frees queue slot).
4. **Ghosting & Catfishing Mechanics (Telegraphed & Fair):**
   - **Ghosting:** Evaluated via `ComputeLogOdds` during `stage:app_match` and early `stage:dating` (`< 3m`). Baseline per-month fade risk is `~24%–34%` on `casual_app` and `~10%–16%` on `serious_site`, reduced `-50%` when `Compatibility >= 70` or `Intent` aligns, and elevated by `exaggerated` bio or `Low`/`Off` `Partner` priority. Ghosted chats close cleanly (`+2..3` Stress, Chronicle entry, match pruned without polluting permanent contacts).
   - **Catfishing & Misrepresentation (`romance_dating_catfish`):** Low-probability event (`~4%–7%` base, mitigated `-60%` by `Deep Values Check` and `-80%` by `Verify Video Call`, elevated on `casual_app` and `cross_border`) firing either at first meeting (harmless age/trait/lifestyle exaggeration) or as an unsolicited financial wire request (`scam` variant). Always offers a zero-loss **`Report & Block`** choice (removes match safely), alongside `Confront & Walk Away` (`+3` Stress), `Give Real Person a Chance` (non-scam variant: reveals true traits and preserves contact), or `Send Requested Money` (scam variant: SFC transfer to `HouseholdPoolID`, financial loss + `+8` Stress).
5. **Optional Subscription Boost (`DatingBoostActive`):**
   - Opt-in monthly recurring contract (`Kind: "dating_subscription"`, `PriorityDiscretionary`, `0.025x` city median monthly wage via SFC `PayWithAutoFX` -> `HouseholdPoolID`; cancelable anytime with `0` fee).
   - Effects: `+45%` match generation cadence, unlocks targeted preference filters (`Intent`, `Shared Hobby`, `Education Tier`, `Family Plans`), lifts candidate compatibility floor by `+8`, and halves ghosting/catfishing incidence via verified-profile filtering. Preserves balance: boosts discovery throughput and filter precision without overriding real trait, charisma, or lifestyle compatibility rolls.

### 1.2 Structured Relationship Stage State Machine (`v0.12.0` Courtship; `v0.12.1` Separation & Divorce)

```mermaid
stateDiagram-v2
    [*] --> AppMatch: "Online Dating Match (v0.12.0)"
    AppMatch --> Dating: "Messaging -> Ask Out (odds roll)"
    AppMatch --> [*]: "Unmatch / Ghost / Expire (3m)"
    [*] --> Acquaintance: "Organic Funnel"
    Acquaintance --> Dating: "Ask Out (odds roll)"
    Acquaintance --> [*]: "Fades (<15 Trust, 24m)"
    Dating --> Exclusive: "Become Exclusive (>=3m, Trust>=45, Rom>=45)"
    Dating --> ExPartner: "Break Up / Ghost"
    Exclusive --> Cohabiting: "Move In Together (>=6m, same city, Trust>=60)"
    Exclusive --> Engaged: "Propose (skip cohabit, >=12m, Trust>=72)"
    Exclusive --> ExPartner: "Break Up"
    Cohabiting --> Engaged: "Propose (>=9m total, Trust>=70, Rom>=68)"
    Cohabiting --> ExPartner: "Break Up (unravel lease)"
    Engaged --> Married: "Standard Marriage / Civil Ceremony (optional Prenup v0.12.1)"
    Engaged --> ExPartner: "Call Off Engagement"
    Married --> Separated: "Trial Separation / Crisis (v0.12.1)"
    Married --> Divorced: "File Direct Divorce (v0.12.1)"
    Married --> Widowed: "Spouse Death"
    Separated --> Married: "Reconcile (Counseling / Choice)"
    Separated --> Divorced: "Finalize Divorce (Amicable / Contested)"
    Separated --> Widowed: "Spouse Death"
    ExPartner --> Dating: "Rekindle (rare, Trust>=40)"
```

#### Stage Thresholds, Multipliers & Mechanical Effects

| Stage Code (`Tag`) | Graph `Kind` | Min Duration in Prior Stage | Entry Gates | Monthly Passive Stress Buffer | Household & Legal Mechanics |
| :--- | :--- | :---: | :--- | :---: | :--- |
| `stage:app_match` | `app_match` | `0m` | Online Dating match (`v0.12.0`) | `0` | Pre-date messaging queue (`<= 3` active, `3m` expiry); supports trait reveal, video verify, `Ask Out`, or `Unmatch`. |
| `stage:acquaintance` | `acquaintance` / `friend` / `colleague` | `0m` | Organic funnel spawn | `0` | Eligible for `Ask Out` if adult, non-blood-relative, orientation-compatible. |
| `stage:dating` | `partner` | `0m` | `Ask Out` succeeds | `-0.15/mo` | Non-exclusive by default (can casually date up to 2 people without infidelity flag); `Date Night` unlocked. |
| `stage:exclusive` | `partner` | `3m` | `Trust >= 45`, `Romance >= 45`, mutual consent roll | `-0.30/mo` | Fidelity rule active; auto-pauses active dating profile; partner meets birth family; `Shared Trip` unlocked; relocation triggers `PartnerPlan` prompt (`v0.12.1`). |
| `stage:cohabiting` | `partner` | `6m` (excl.) | Same `ResidenceCityID`, `Trust >= 60`, `Romance >= 55` | `-0.45/mo` | Shared housing cost (`-35%` rent/housing burden per person via `household.EstimateMonthlyLivingCost`); unlocks `FinanceMode` (`Separate / Split / Joint` in `v0.12.1`); partner runs `runSimpleActorPolicy`. |
| `stage:engaged` | `partner` | `9m` (cohab) or `12m` (excl) | `Trust >= 70`, `Romance >= 68`, proposal odds roll | `-0.50/mo` | Unlocks standard marriage registration (`CmdMarry`, `1m`) & optional Prenuptial Agreement (`v0.12.1`) if net worth ratio `> 3x`. *(Budgeted Wedding Ceremony Tiers deferred — see note below.)* |
| `stage:married` | `spouse` | `0m` | Marriage executed (`CmdMarry`) | `-0.60/mo` (when `Strain < 35`) | Records `marital_start_nw_usd` snapshot on edge `Meta`; legal spousal inheritance (`v0.13.3`), tax/visa eligibility (`v0.14.0`–`v0.14.1`), co-parenting defaults, formal divorce required to dissolve. |
| `stage:separated` | `spouse` | `0m` | Crisis or `CmdSeparate` (`v0.12.1`) | `+0.80/mo` stress | Restores full solo housing cost; pauses marital gain accrual; 6m–12m window for `Couples Counseling` reconciliation vs `CmdDivorce`. |
| `stage:divorced` | `ex_spouse` | — | `CmdDivorce` settled (`v0.12.1`) | `0` | Permanent graph edge (`ex_spouse`) preserving co-parenting custody (`v0.13.3`), child support/alimony contracts, and family tree history. |
| `stage:widowed` | `spouse` (target `Alive=false`) | — | Partner death (`household.System` / `health.System`) | `+12` initial stress + 12m bereavement modifier | Triggers immediate estate & custody settlement (`v0.13.3`); protagonist eligible to date again cleanly without bigamy lock. |

> **Deferred Scope Annotation — Wedding Ceremony Tiers:** Multi-tier budgeted **Wedding Ceremony Tiers** (`Courthouse / Elope / Modest / Grand / Lavish` with ceremony prep duration and variable guest/venue spending) are explicitly **deferred to [`docs/architecture/ROADMAP.md`](../architecture/ROADMAP.md) Section 5 Deferred Backlog (#1: Life Milestones & Wedding Ceremony Tiers)**. `v0.12.0` ships a single clean standard marriage registration via `CmdMarry` (`1m`), with optional Prenuptial Agreements landing in `v0.12.1`.

### 1.3 Chemistry & Compatibility Engine (`v0.12.0`)

Every pair `(A, B)` has a deterministic `BaseChemistry` (`0..100`) seeded at first encounter plus a dynamically updated `Compatibility` score (`0..100`) recalculated annually and on trait/lifestyle shifts. All stochastic relationship rolls (`Ask Out`, `Become Exclusive`, `Propose`, `Partner Relocate`) use the `ComputeLogOdds` sigmoid structure from [`docs/engineering/PROBABILITY_CALIBRATION.md`](../engineering/PROBABILITY_CALIBRATION.md) with transparent `OddsFactorDTO` breakdowns in `ActionPreviewDTO`.

| Factor | Weight / Formula | Anchored Codebase Source |
| :--- | :--- | :--- |
| **1. Personality Trait Axes (6 opposing pairs)** | `+10` per shared trait (`curious+curious`, `empathetic+empathetic`, etc.); `+6` per complementary pair (`ambitious+empathetic`, `curious+practical`); `-12` per opposing-axis conflict (`diligent` vs `relaxed`, `gregarious` vs `introverted`, `ambitious` vs `content`, `risk_taker` vs `cautious`, `empathetic` vs `calculating`, `curious` vs `practical`). Clamped `[-28, +28]`. | `modern.OpposingTrait` (`internal/domain/modern/aptitude.go:269-298`) |
| **2. Shared Hobbies & Interests** | `+12` for 1 matching hobby; `+20` for `>= 2` matching hobbies. Fallback when neither party has active hobbies: `+8` shared career sector or secondary/uni track. | `HobbiesComponent.Hobbies` (`v0.11.2`, `CompHobbies`) / `CareerComponent.SectorID` |
| **3. Age Gap Alignment** | Let `tol = max(4, 0.15 * min(ageA, ageB))`. If `|ageA - ageB| <= tol`: `+4`. Else penalty `-2.0 * (|Δage| - tol)` (x`1.5` when younger partner `< 24`), clamped `[-25, +4]`. | `PersonComponent.AgeYears` |
| **4. Lifestyle & Financial Alignment** | `|tierIndex(A) - tierIndex(B)| == 0`: `+6`; gap `1`: `0`; gap `2`: `-8`; gap `3` (`Frugal` vs `Luxury`): `-16`. Additional `-8` if one has `frugal` trait and the other lives `Luxury` or is `Bankrupt`. | `PersonComponent.LifestyleTier`, `BankruptUntilTick` |
| **5. Innate Charisma & Irreducible Spark** | `CharismaOddsBias(A) * 60 + CharismaOddsBias(B) * 40` plus deterministic pair jitter `U(-10, +10)` from `SplitRNG(seed, "pair_spark", min(A,B), max(A,B))`. | `modern.CharismaOddsBias` (`internal/domain/modern/aptitude.go:223-233`) |
| **6. Orientation & Gender Match** | Hard gate (`0` romantic eligibility if either party's `RomanticOrientation` excludes the other's `GenderIdentity`; `aromantic` characters bypass romantic funnels cleanly). | Section 2.1 |

- **UI Readability (`VISUAL_GUIDELINES.md`):** Never dump raw formulas into the main list. Render a compact compatibility tier (`Low <35`, `Moderate 35–59`, `Strong 60–79`, `Magnetic 80+`) in the contact row and show the itemized factor breakdown (`+Shared Hobbies`, `-Lifestyle Gap`, `+Trait Harmony`, plus `+Intent Alignment` for Online Dating matches) inside the Relationship Detail pane and `ActionPreviewDTO`.

### 1.4 Courtship Milestones (`v0.12.0`) vs. Marital Finances, Strain, Crises & Contested Divorce (`v0.12.1`)

#### Strengthening & Household Mechanics (Cooldown-Gated, Meaningful Milestones)

| Action / Setting | Release | Command | Cooldown / Cadence | Cost & Bandwidth | Mechanical Effect |
| :--- | :---: | :--- | :---: | :--- | :--- |
| **Date Night** | `v0.12.0` | `CmdRomanceAction{kind:"date_night"}` | `3m` | `0.06x` city median wage (`Modest`), `0` persistent BW | `+6..10` Romance (scaled by compatibility), `-4` Stress, `-5` Strain. |
| **Shared Trip / Getaway** | `v0.12.0` | `CmdRomanceAction{kind:"shared_trip"}` | `6m` | `0.35x` city median wage (auto-gated if unaffordable) | `+12` Romance, `+8` Trust, `-12` Stress, `-12` Strain, Chronicle memory entry. |
| **Move In Together** | `v0.12.0` | `CmdRomanceAction{kind:"cohabit"}` | One-time per partner | `0.15x` moving setup cost | Transitions to `Cohabiting`, enables `-35%` housing cost sharing, prompts `FinanceMode` (`v0.12.1`). |
| **Prenuptial Agreement** | `v0.12.1` | `CmdMarry{Prenup:true}` / `CmdDraftPrenup` | Pre-marriage (`stage:engaged`) | `0.20x` city median wage legal drafting fee | Available when net worth ratio `> 3x` or business/property owned; sets `prenup` tag on `RelSpouse` (caps marital-gain split at `25%` on divorce); may trigger partner negotiation check (`-6` Trust if low trust). |
| **Couples Counseling** | `v0.12.1` | `CmdRomanceAction{kind:"counseling"}` | `6m` | `0.25x` median wage (`6m` clinic sessions) | Unlocked at `Strain >= 35` or `Separated`; `-25` Strain, `+8` Trust, halves spontaneous divorce/breakup hazard for `12m`. |
| **Household Finance Mode** | `v0.12.1` | `CmdSetHouseholdFinance` | `6m` change cooldown | `$0` | **`Separate`**: independent ledgers, low money-friction sensitivity, `-2` max trust ceiling.<br>**`Proportional Split`**: shared rent & childcare split proportionally by monthly income (SFC transfer between partner & `HouseholdPoolID`).<br>**`Joint Pool`**: monthly net savings buffer shared across household, `+5` trust stability, but high financial-strain multiplier (`1.6x`) if either partner overspends, hides offshore funds, or enters bankruptcy. |

#### Realistic Friction & Crisis Drivers (`v0.12.1` — State-Driven, Zero Random Cheap-Shots)

All relationship crises accumulate visible **`Strain` (`0..100`)** monthly rather than triggering out of nowhere, giving the player clear telegraphing and time to course-correct:

1. **Neglect Under Workaholism:**
   - Trigger: `BandwidthUsed > BandwidthCap` OR (`Focus == FocusGrindCareer` AND `Partner` circle priority is `Off`/`Low` AND partner not VIP-pinned) for `>= 4` consecutive months.
   - Effect: `Strain += 4.5/mo`, `Romance -= 1.8/mo`. At `Strain >= 50`, fires `romance_workaholic_neglect` interrupt (`Rebalance Priorities & Cut Hours` / `Plan Compensatory Getaway` / `Insist Career Comes First`).
2. **Relocation & Long-Distance (`LDR`) Strain:**
   - Upgrading `relocateHandler` (`internal/sim/commands_modern.go`): `RelocatePayload` gains `PartnerPlan string` (`"move_together" | "long_distance" | "split_up"`).
   - If `"move_together"`: Evaluates partner acceptance odds (stage weight + `Trust` + target city wage ratio + partner's career rung penalty + `loyal` vs `ambitious`). On success, partner's `ResidenceCityID`/`ResidenceCountryID` and minor co-residing children relocate atomically (if partner's job was `onsite`, partner resigns cleanly and seeks a new job via `runSimpleActorPolicy`, adding temporary `+12` adjustment strain).
   - If `"long_distance"` (or partner declines): Relationship tagged `ldr:true`. Adds `+3.5 Strain/mo` and `-1.5 Romance/mo`. Player can activate optional `LDR Travel Visits` contract (`0.12x` median wage/mo) to cut decay by `55%`. After `12–18m` of LDR, triggers `romance_ldr_crossroads` interrupt (`Relocate to Partner`, `Persuade Partner Again`, or `Part Ways Amicably`).
3. **Financial Stress:**
   - Trigger: `BankruptUntilTick > Tick`, involuntary unemployment `>= 6m` with `< 2m` cash runway, or forced `LifestyleTier` downgrade.
   - Effect: `Strain += 5.0/mo` (x`1.5` under `Joint Pool` or when partner has `ambitious`/`Luxury` preference; x`0.6` when partner has `loyal`/`frugal`). Fires `romance_financial_strain` interrupt.
4. **Infidelity & Trust Rupture:**
   - Never fires when `Strain < 45 && Romance > 45 && Trust > 60`.
   - Annualized hazard (`AnnualToTickHazard`) scales with `Strain >= 55`, `LDR >= 9m`, low `Romance <= 35`, and traits (`risk_taker`/`calculating` increase hazard; `loyal`/`empathetic` apply `-70%` odds damper).
   - Two directions with full player agency:
     - *Player Temptation Storylet (`romance_temptation`):* Always provides a zero-cost `Stay Faithful` choice (`+4 Trust`, `-4 Strain`), plus `Confess Struggles & Seek Counseling` or `Cross the Line` (sets `affair_secret` tag, risk of later discovery).
     - *Partner Betrayal Discovery (`romance_betrayal_discovered`):* Choices: `End Relationship / File Divorce`, `Couples Counseling & Attempt Repair` (adds 24m `betrayal_scar` tag lowering max trust to `75`), or `Stay Together for Stability` (`-25 Romance`, `+10 Stress`).
5. **Amicable vs. Contested Divorce (`CmdDivorce` Overhaul):**
   - **Pre-Condition:** Active `RelSpouse`.
   - **Track Selection (`DivorceMode`: `"amicable" | "contested"`):**
     - `Amicable` allowed when `Trust >= 30` and no unresolved `betrayal_scar` (or partner accepts mediation roll). Duration: `2m` queue; Legal fee: `0.5x` city median wage; Stress: `+12`; leaves `RelExSpouse` at `Trust ~35`.
     - `Contested` mandatory when `Trust < 30`, betrayal fault, or disputed custody/estate. Duration: `4m` queue; Legal fee: `clamp(3%–7% of marital net worth, 1.5x wage, $150K)` (mitigated by `LegalDefenseTier`); Stress: `+26`; leaves `RelExSpouse` at `Trust ~10`.
   - **100% SFC Asset & Equity Division:**
     - Computes **Marital Gains** = `max(0, CurrentNetWorthUSD - MaritalStartNWUSD)` (if `prenup:true` tag exists, only `25%` of marital gains or pre-agreed share splits; without prenup, `50%` of combined marital estate deltas across liquid currencies, equities, bonds, and primary home equity buyout, settled via `ws.Ledger.PayWithAutoFX` and `RelOwns` transfers — zero money creation or destruction!).
     - **Spousal Alimony Contract (`Kind: "alimony"`):** Created only if marriage lasted `>= 5` years AND income gap `> 2.5x` (or one spouse paused career for childcare). Amount = `15%–22%` of monthly income differential, `PriorityEssential`, duration `min(60m, marriageMonths / 3)`, cancels automatically on recipient remarriage or death.
     - **Child Custody & Child Support:** Handled directly via Section 2.4 (`v0.13.3`).

---

## 2. Character Identity, Fertility, Adoption, Custody, Wills & Legacy Protection (`v0.13.1`–`v0.13.3`)

### 2.1 Identity Data Model & Bilingual Naming Bridge (`v0.13.1`; lightweight fields landed in `v0.12.0`)

Stored directly on `modern.PersonComponent` (`internal/domain/modern/components.go`) using closed string enums with deterministic defaults for pre-`v0.12.0` snapshot compatibility:

```go
const (
    BioSexFemale = "female"
    BioSexMale   = "male"

    GenderWoman     = "woman"
    GenderMan       = "man"
    GenderNonBinary = "non_binary"

    OrientHetero = "heteroromantic"
    OrientHomo   = "homoromantic"
    OrientBi     = "biromantic"
    OrientAro    = "aromantic"

    TransitionNone          = "none"
    TransitionSocial        = "social"
    TransitionMedical       = "medical"
    TransitionLegalComplete = "legal_complete"
)
```

- **Birth Sampling (`SpawnCharacter` / NPC Spawners):**
  - `BiologicalSex`: `51.2%` male / `48.8%` female (`SplitRNG`, matching UN/WHO global sex ratio at birth ~105:100), freely overridable in `LaunchOptions` (Custom / Sandbox Launch Screen).
  - `GenderIdentity`: Defaults to match `BiologicalSex` (`female -> woman`, `male -> man`); customizable at Launch or via optional adolescent/adult self-discovery event / Character Profile action.
  - `RomanticOrientation`: Empirically weighted baseline (`~88%` heteroromantic, `~7%` biromantic, `~4%` homoromantic, `~1%` aromantic), freely overridable in Launch Screen / Settings. `aromantic` characters never get dating pressure and unlock enhanced `Close Friends` / `Platonic Co-Living` stress buffers.
- **Bilingual Naming & Morphology Bridge (`internal/statsdb/names.go`):**
  - Upgrade `GenerateIdentity(rng, iso3, sex)` to select even (male) or odd (female) indices from existing `culturePools` (neutral/full pool for `non_binary`).
  - Add East/West Slavic feminine surname inflection (`InflectSurnameEN/RU`: `Sokolov -> Sokolova`, `Соколов -> Соколова`, `Kowalski -> Kowalska`, `Ковальский -> Ковальская`) and feminine Russian demonyms (`Американец -> Американка`, `Немец -> Немка`, `Россиянин -> Россиянка`).
  - Add `CmdChangeName` (`1m` action, small administrative fee) supporting marriage surname adoption/hyphenation, divorce surname restoration, and gender-transition renaming.
  - Forward compatibility with `v0.18.0` Russian 6-case grammar (`rumorph`): `PersonComponent.GenderIdentity` serves as the single canonical grammatical gender source (`m` / `f` / `n`) for past-tense verb and adjective agreement (`окончил` / `окончила`) and feminine Slavic surname declension (`Иванов -> Иванова`).

### 2.2 Country-Gated Legal & Medical Gender Transition Paths (`v0.13.1`)

Each country carries a factual 3-tier `LegalGenderTier` attribute in `CountryComponent` / `geography.yaml` / `worlddata.sqlite` (grounded in ILGA global legal mapping, neutral and descriptive):

| Legal Tier | Example Countries (Core-6 & Major SimLOD) | Social Expression | Medical Transition (`HRT / Clinical`) | Legal Gender Marker & ID Change | Strategic Gameplay Impact |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`self_id`** | `DEU`, `ESP`, `ARG`, `DNK`, `NOR`, `CHE`, `NZL`, `CAN`, `IRL` | Unrestricted (`0` legal penalty) | Covered/subsidized (`0.4x` median wage setup + low upkeep); optional fertility preservation (`0.8x` wage) | Administrative filing (`1m`, `0.05x` wage fee, `100%` approval) | Smooth local transition; zero career/legal friction. |
| **`medical_gated`** | `USA` *(state-averaged)*, `JPN`, `SGP`, `GBR`, `FRA`, `AUS`, `KOR` | Permitted (mild local stress variance) | Private/mixed cost (`1.2x–2.5x` median wage over `6m–12m` clinic queue); optional fertility preservation | Requires `TransitionMedical` + `6m–12m` clinical/court review (`0.3x` fee); in `JPN`/`SGP` historically stricter surgical/clinical gates reflected in higher waiting time & cost | Meaningful financial & time planning; clear requirements surfaced in `Preview()`. |
| **`restricted`** | `NGA`, `TUR`, `RUS`, `SAU`, `IRN`, `EGY` | Elevated local social stress (`+2..4/mo`) and reputation risk (`-5` on visibility) | Unavailable domestically (`NGA`/`RUS`) or court-restricted with sterilization mandate (`TUR`) | Blocked or legally prohibitive (`Preview()` explains exact local legal barrier) | Makes international relocation (`v0.14.0`–`v0.14.1` Work/Student/Asylum visas to `self_id` or `medical_gated` countries) a tangible, grounded life goal. |

- **Opt-In Discipline:** Transition actions live cleanly under Character Profile -> Identity (and optional rare adolescent/young-adult reflection storylet with an explicit free dismiss option). Completing transition removes any active `gender_dysphoria` stress modifier (`-8..12` sustained stress relief).

### 2.3 Family Building: Biological Fertility, IVF/Surrogacy & Adoption (`v0.13.2`)

Replaces the deterministic `18–58` `CmdHaveChild` button with four distinct, realistic pathways unified under a `Family Planning` modal:

| Pathway | Eligibility & Country Gate | Mechanics & Empirical Calibration | Cost (SFC) & Timeline | Child Graph & Genetics |
| :--- | :--- | :--- | :--- | :--- |
| **1. Natural Biological Conception** | Gestational parent (`BioSexFemale`, not post-sterilizing transition) + fertile `BioSexMale` partner (or committed co-parent). | Toggle **`TryingToConceive`** (zero spam-clicking). Monthly conception roll anchored to **ACOG/ASRM clinical fecundability**:<br>• Age `18–29`: `22%/mo` (~`95%`/yr)<br>• Age `30–34`: `17%/mo` (~`89%`/yr)<br>• Age `35–39`: `11%/mo` (~`75%`/yr)<br>• Age `40–44`: `5%/mo` (~`46%`/yr, elevated complication risk)<br>• Age `45–48`: `1%/mo`; `>= 49`: `0%`.<br>Health `< 50` or `Stress >= 80` applies `-35%` log-odds drag. Conception triggers **9-month Pregnancy** (`-8 BW` on gestational parent, birth/leave storylet at month 9). | Hospital/delivery fee scaled by country public healthcare (`0.05x` DEU/JPN to `0.8x` USA uninsured); `18y` `childcare` contract. | `RelChild`/`RelParent` linked to **BOTH** parents; inherits `Innate` + `CongenitalTraits` via `statsdb.InheritBirthAptitude`. |
| **2. IVF / Donor Conception** | Ages `20–48`; available to single women, same-sex female couples, fertility-challenged couples, or cryopreserved gametes. Country `ReproTier` (`full` / `married_only` / `restricted`). | `CmdAssistedConception` (`3m` clinic cycle). Success per cycle: `48%` (`< 35`), `36%` (`35–39`), `22%` (`40–44`), `12%` (`45–48`, or `45%` with donor egg). Uses `Preview()` transparent odds breakdown. | `2.5x–3.5x` city median monthly wage per cycle (`HouseholdPoolID` SFC transfer). | Biological inheritance from genetic parent(s) (or donor neutral profile); `RelChild` to legal parent(s). |
| **3. Surrogacy** | Ages `22–58`; available in permitting jurisdictions (`USA`, `CAN`, `UKR`, `GEO`; blocked domestically in `DEU`/`FRA`/`JPN`, optional cross-border surrogacy at `1.5x` cost if net worth permits). | `CmdSurrogacy` (`12m–15m` matching + gestation, `85%` first-attempt completion). | `12x–18x` city median monthly wage (major wealth sink for single fathers / male couples / medical infertility). | Biological inheritance from intended parent(s) via `InheritBirthAptitude`; `RelChild` to intended parent(s). |
| **4. Domestic / International Adoption** | Ages `21–62` (married, cohabiting where legal, or single adult); `LegalStatus == clean`; solvency check (`cash + income >= threshold`); stable housing. | `CmdAdoptChild{AgeBracket: "infant" | "young" | "older"}`. Waitlist queue (`Infant 0–2`: `14–22m`; `Young 3–7`: `8–14m`; `Older 8–13`: `4–8m`) with home-study approval check (`85%–95%`). Older children arrive with existing traits, `SchoolStatus`, and initial `Trust 55–68` (bonding ramp over `12–24m`). | Domestic: `0.8x–2.5x` median wage; International: `3.5x–6.0x` median wage (lower for older-child foster adoption). | Full legal `RelChild`/`RelParent` (`Tag: "adopted"`), full heir/custody rights; independent `SampleBirthAptitude` genetics. |

### 2.4 Child Custody & Minor Guardianship Transfer (`v0.13.3`)

Custody is modeled explicitly via `Tags` on `RelChild` (`custody:joint`, `custody:primary_actor`, `custody:primary_other`) and a dedicated `RelGuardian` edge when a non-parent legal guardian assumes care:

1. **Intact Union:** Joint custody (`custody:joint`). Monthly `childcare` contract (`18%` median wage per minor child) is split across cohabiting/married parents under `Proportional Split` or `Joint Pool` (instead of charging 100% solely to `ActiveActorID` while spouse keeps 100% of salary!).
2. **Divorce / Unmarried Co-Parent Breakup:**
   - **Amicable:** Player chooses `Shared 50/50` (`childcare` split 50/50, `$0` child support transfer, `-4` child stress), `Primary Custody` (player keeps child in residence city + receives `child_support` inflow from ex-partner), or `Ex Primary` (player pays `child_support` outflow, reduced `Family` BW cost).
   - **Contested:** Deterministic court ruling via `ComputeLogOdds` weighted by `LegalStatus` (incarceration/indictment heavy penalty), `Bankrupt`, `ChronicBurnout`, income/housing stability, and `LegalDefenseTier`. Creates binding `Kind: "child_support"` contract (`PriorityEssential`, `10%–18%` of non-custodial parent's monthly income per child, `ExpiresAt: child.BirthTick + 216`, `DefaultAccrueArrears` inflicting `-40` credit score & `-10` reputation on `MissedStreak >= 3`).
3. **Bereavement & Minor Guardianship Transfer:**
   - **Co-Parent Dies:** Surviving parent assumes sole custody automatically; active `child_support` contracts involving deceased parent terminate cleanly.
   - **Active Actor Dies Leaving Minor Children (`Age < 18`):**
     - Priority transfer chain: **(1) Living Legal Co-Parent** -> **(2) Testamentary Guardian named in Will** (living grandparent, adult sibling, or `Trust >= 70` friend) -> **(3) Next Living Adult Kin** -> **(4) Municipal Foster Guardianship**.
     - **Playable Minor-Heir Succession (`Guardianship Trust`):** Removes the dead-end `Age >= 18` lock in `passToHeirHandler` (`internal/sim/commands_social.go:615`). If the player selects a minor child on the End-of-Life screen:
       - Minor child receives `RelGuardian -> GuardianID` and moves to Guardian's `ResidenceCityID` (zero personal living upkeep until Age 18).
       - Inherited liquid/investment assets are placed in a locked **Minor Trust** (`TrustLockedUntilTick = child.BirthTick + 216`, compounding passively in sovereign bonds/equities with zero premature spending) and unlock automatically on the child's 18th birthday!

### 2.5 Wills, Estate Planning, Forced Heirship, Family Business Handover & Term Life (`v0.13.3`)

Configurable at any time from Age `18+` via `CmdSetWill` (stored in `SocialProfileComponent.Will`):

| Will Preset | Distribution Rule | Forced Heirship Guard (`DEU`/`FRA`/`JPN` etc.) | Probate Fee |
| :--- | :--- | :--- | :---: |
| **`intestate`** *(default if no Will)* | Surviving spouse `50%` (`100%` if no children); living children split remaining `50%` equally; if none -> parents -> siblings -> Treasury escheat. | Satisfies statutory law automatically. | `5.0%` |
| **`equal_family`** | After spousal share (`33%` or statutory floor), all biological & adopted children receive equal `MulDiv` shares. | Always compliant. | `2.0%` *(formal Will)* |
| **`primary_heir`** | Designates 1 primary beneficiary (`HeirID`) + optional `GuardianID` for minors. | In `testamentary_freedom` countries (`USA`/`GBR`/`CAN`/`SGP`), up to `100%` goes to primary heir; in `forced_heirship` countries (`DEU`/`FRA`/`JPN`/`TUR`), statutory `Pflichtteil` reserves `25%–50%` for spouse/other children (shown explicitly in `Preview()`!). | `2.0%` *(formal Will)* |
| ~~**`charity_legacy`**~~ *(Deferred)* | **[DEFERRED -> [`ROADMAP.md`](../architecture/ROADMAP.md) Section 5 Deferred Backlog #2]** Philanthropy / Charity Legacy Will (directing `25% / 50% / 100%` of net estate to a tax-exempt named scholarship/civic endowment) is deferred out of `v0.13.3` to ship with the full Philanthropy & Tax-Deductible Charity backlog item. | Respects statutory forced-heirship floor when implemented. | *Deferred* |

> **Deferred Scope Annotation — Philanthropy / Charity Legacy Will:** **`charity_legacy`** and named charitable/scholarship endowments are explicitly **deferred to [`docs/architecture/ROADMAP.md`](../architecture/ROADMAP.md) Section 5 Deferred Backlog (#2: Philanthropy, Tax-Deductible Charity & Named Endowments)**. `v0.13.3` ships `intestate`, `equal_family`, and `primary_heir` (with `WillConfig` enum slot reserved for future additive expansion).

- **SFC Estate Settlement Pipeline (4 Atomic Steps in `Execute`):**
  1. **Term Life & Liability Clearance:** If the deceased held an active `term_life` policy and died at `AgeYears < 65`, execute the tax-exempt lump-sum Term Life payout first (shielded from estate creditors, routed directly to designated beneficiaries / Minor-Heir Guardianship Trust). Then settle unpaid arrears and active mortgage/unsecured debts up to estate value (`limited liability` — heirs never inherit negative debt; insolvent estates liquidate remaining holdings to creditors and hand `$0` cleanly).
  2. **Tax & Probate:** Apply `CountryComponent.InheritanceTaxRate` (with spousal exemption in `USA`/`DEU`/`GBR`, `0%` in `SGP`) + probate fee (`2%` with formal Will / `5%` intestate) via exact `kernel.MulDiv` transfers to `TreasuryID` / `HouseholdPoolID`.
  3. **Indivisible Asset Assignment, Business Handover & Cash Equalization:** Properties, player-owned businesses (honoring `FirmComponent.HeirGMID` if designated), and durable items transfer via `RelOwns` to the surviving spouse or primary heir, with liquid cash adjusted so multi-heir net shares stay balanced without fractional property bugs.
  4. **Continuation:** Player picks any living beneficiary (Spouse, Adult Child, or Minor Child under Guardianship Trust) to continue the dynasty.

#### 2.5.1 Family Business Handover (`FirmComponent.HeirGMID` — `v0.13.3`)

- **Data Model:** Adds optional `HeirGMID kernel.EntityID \`json:"heir_gm_id,omitempty"\`` to `modern.FirmComponent` (`internal/domain/modern/components.go`).
- **Designation (`CmdAssignBusinessHeir`):** Any owner of an active player-owned `KindBusiness` (`PlayerOwned == true`) can appoint a living adult child (`RelChild`, `Age >= 18`, clean legal status / not incarcerated) as successor General Manager. `Preview()` surfaces eligibility, sector/education fit, and continuity impact.
- **Handover Triggers & Mechanics:**
  - **Voluntary Retirement Handover (`CmdHandoverBusiness`):** Founder steps back cleanly without liquidating the firm; sets `HasGM = true`, relieves founder self-management bandwidth, and transitions leadership to `HeirGMID` with a management continuity bonus (avoiding abrupt revenue/productivity shock).
  - **Estate Settlement Succession:** On founder death, any player-owned firm with a living eligible `HeirGMID` transfers operational continuity (`HasGM = true`) alongside `RelOwns` estate assignment (preserving Forced Heirship cash equalization and `VerifyConservation() == nil`).

#### 2.5.2 Term Life Insurance (`<65` Lump-Sum Payout — `v0.13.3`)

- **Purpose:** Gives households with mortgages or minor dependents a grounded financial safeguard against premature mortality (`v0.11.0` raw Gompertz-Makeham risk) without distorting retirement wealth ceilings.
- **Contract & Eligibility (`CmdManageTermLife`):** Opt-in personal contract (`Kind: "term_life"`, `PriorityDiscretionary`, purchasable ages `18–60`, auto-expires cleanly at `AgeYears == 65`). Face value selectable across grounded tiers (`2x`, `5x`, or `10x` city median annual wage, capped at insurer underwriting ceiling).
- **Actuarial Monthly Premium (100% SFC):** Monthly premium paid via `ws.Ledger.PayWithAutoFX` -> `HouseholdPoolID`, scaled deterministically by coverage face value, age bracket (`18–34`, `35–44`, `45–54`, `55–64`), and `v0.11.0`–`v0.11.1` health/chronic/smoking risk factors. Cancelable anytime with `0` surrender fee (`term` pure-protection policy, zero cash-value exploit).
- **Premature Death Payout (`Age < 65`):** If the insured protagonist dies strictly before Age `65` while the policy is active and not in arrears, `household.System` / estate settlement triggers an immediate tax-exempt lump-sum SFC transfer from `HouseholdPoolID` to the designated heirs (`WillConfig` beneficiaries, placed directly into the locked Minor-Heir Guardianship Trust for minor heirs `< 18`), shielded from unsecured estate creditor clawback.

---

## 3. Anti-Micromanagement Priority-Driven Social Loop (`v0.13.0`, hooks in `v0.12.0`–`v0.12.1`)

### 3.1 Design Objective: Zero Repetitive `[G: Spend Time]` Clicking

Replace manual per-month relationship grinding with a **3-layer declarative priority system** that runs automatically every monthly tick inside `social.System` and `household.System`, reserving 1-on-1 player actions strictly for meaningful life milestones.

### 3.2 Layer 1 — Five Social Circle Priorities (With Real Bandwidth & Cost Trade-Offs)

Every contact in the active actor's social graph maps deterministically to one primary circle:

| Social Circle | Member Relations | `Off` (`0 BW`) | `Low` (`2 BW`) | `Normal` (`5 BW`) | `High` (`10 BW`) | Monthly Social Cost (`High`) | Gameplay Payoff |
| :--- | :--- | :--- | :--- | :--- | :--- | :---: | :--- |
| **1. `Family`** | `RelParent`, `RelSibling`, `RelChild`, `RelGrandparent`, `RelAuntUncle` | `-0.4/mo` drift | `0.0/mo` hold | `+0.6/mo` (cap `80`) | `+1.6/mo` (cap `95`) | `0.03x` wage | Stronger stress buffer, better child school/bonding outcomes, family emergency support & inheritance harmony. |
| **2. `Partner`** *(or `Dating` if single)* | `RelPartner`, `RelSpouse` (or dating funnel if single) | `-2.5` Rom, `+3.5` Strain | `-0.6` Rom, `+0.8` Strain | `+0.5` Rom, `-0.5` Strain | `+1.8` Rom, `-2.0` Strain, `+1.2` Trust | `0.06x` wage | Protects marriage/relationship from neglect; when single + `Normal/High`, boosts organic romantic discovery by `+30%/+70%`. |
| **3. `Close Friends`** | `RelFriend`, `RelPeer` | `-0.8/mo` drift | `-0.2/mo` drift | `+0.6/mo` (cap `75`) | `+1.8/mo` (cap `92`) | `0.04x` wage | Unlocks `mutual_intro` dating leads, `EarnedSociable`, emotional resilience during divorce/layoff. |
| **4. `Work & Boss`** | `RelBoss`, `RelColleague`, `RelMentor` | `-0.6/mo`, `-1.0` Perf | `0.0/mo` hold | `+0.6/mo`, `+0.5` Perf | `+1.6/mo`, `+1.4` Perf, `+0.4` Rep | `0.03x` wage | Boosts annual promotion/raise odds (`career.System`), protects against layoffs, triggers `headhunter_pitch` referrals. |
| **5. `Hobby / Club`** | Hobby peers, club contacts (`tag:hobby`) | `-0.8/mo` | `0.0/mo` | `+0.7/mo`, hobby XP x`1.15` | `+1.8/mo`, hobby XP x`1.35`, `-1.5` Stress | `0.04x` wage | Feeds `v0.11.2` Hobbies-to-Pro tracks (`HobbiesComponent`), top organic partner funnel for compatible long-term matches, healthy stress sink. |

- **Bandwidth Integration (`household.System.computeBandwidth`):**
  - Base life admin shifts from `15 -> 8 BW` so the default balanced social preset (`Family: Normal (5)`, `Partner: Normal (5)` or `Low (2)`, `Friends: Low (2)`, `Work: Low (2)`, `Hobby: Off (0)` = `11–14 BW`) preserves `v0.10.2` balance envelopes cleanly (`<= +6 BW` net delta).
  - Setting all 5 circles to `High` costs `50 BW`, making it mathematically impossible to max Career Grind (`+25`) + Full-Time Job (`+45`) + All Social Circles (`+50`) without hitting `BandwidthUsed > BandwidthCap` burnout — creating genuine life-balance strategy!

### 3.3 Layer 2 — Automatic Focus-Driven Socialization

The active global `ws.Focus` (`internal/kernel/state.go:30-38`) dynamically modifies effective circle priority at `0` extra BW:

| Active `FocusMode` | Free Effective Boost (`+1` Tier) | Natural Opportunity-Cost Friction |
| :--- | :--- | :--- |
| **`FocusNetwork`** | `Close Friends`, `Partner`, `Hobby/Club` (`+25%` organic meeting odds) | None on social circles (career performance stays neutral). |
| **`FocusGrindCareer`** | `Work & Boss` | `-1` effective tier pressure on `Partner` & `Close Friends` (requires setting `Partner: High` or VIP Pin to avoid workaholic neglect). |
| **`FocusUpskill`** | Campus/university peers (when enrolled) | `-0.3/mo` mild drift on `Close Friends`. |
| **`FocusRecover`** | `Family`, `Partner` (quiet home time) | `0` boost on `Work & Boss`. |
| **`FocusScoutDeals`** | `Work & Boss`, `RelMentor` | `-0.5/mo` romance drift if `Partner` priority `< Normal`. |

### 3.4 Layer 3 — Manual Per-Person Priority Pins (`★ High / Normal / ▽ Low`)

Any living contact can be pinned individually via `CmdSetContactPin{TargetID, Pin}` (`[P]` hotkey or click on badge):

| Pin Level | Icon (`ASCII / Uni / NF`) | Cap & Cost | Exact Monthly Effect |
| :--- | :---: | :--- | :--- |
| **`pin_high`** | `[*] / ★ /  ` | Max **`3`** active VIPs (`+3 BW` each) | Overrides circle priority to `High+` (`+2.0 Trust/mo`, `+1.5 Romance/mo` if partner, `0` decay); prioritizes this NPC in dynamic life storylets and milestone events. |
| **`pin_normal`** *(default)* | `[·] / · / ·` | Unlimited (`0 BW`) | Governed automatically by the contact's Social Circle + Focus rules. |
| **`pin_low`** | `[v] / ▽ /  ` | Unlimited (`0 BW`) | Intentionally cools contact (`-1.5 Trust/mo`, suppresses unsolicited favors/events, lets unwanted acquaintances fade gracefully). |

### 3.5 Reserved 1-on-1 Manual Actions (Milestones Only)

Repetitive `[G: Spend Time]` is replaced by a context-filtered **`[Enter: Milestones & Actions]`** menu on the selected contact (all cooldown-enforced inside `internal/sim`):
- **Romantic & Online Dating (`v0.12.0`–`v0.12.1`):** `Manage Dating Profile / Boost`, `Message / Verify Match`, `Ask Out`, `Date Night (3m cd)`, `Shared Trip (6m cd)`, `Become Exclusive`, `Move In Together`, `Propose Marriage`, `Marry / Civil Ceremony` *(optional Prenup `v0.12.1`; Wedding Ceremony Tiers deferred to `ROADMAP.md` Section 5 #1)*, `Couples Counseling (6m cd)`, `Separate / Divorce`, `Break Up`.
- **Family & Legacy (`v0.13.2`–`v0.13.3`):** `Family Planning (Try / IVF / Surrogacy / Adopt)`, `Set Child School Plan`, `Financial Support (3m cd, upfront cash gate)`, `Edit Will & Guardian`, `Assign Business Heir (HeirGMID)`, `Term Life Insurance (<65)`.
- **Career / Networking (`v0.13.0`):** `Ask for Career Referral (6m cd, Trust >= 65)`, `Mentor Introduction (6m cd)`.

### 3.6 TUI Architecture (`internal/tui/views_v01b.go` — `VISUAL_GUIDELINES.md` Compliant)

- Strictly **`<= 2` top-level rounded borders** (`PanelBox`); zero nested boxes.
- **Categorized Contacts Panel (`v0.12.0`):** Left Pane (`People & Family`) groups contacts under subtle typographic category headers (`── Family`, `── Partner & Dating`, `── Friends`, `── Work & Boss`, `── Useful & Hobby`, `── Memorial`), showing fixed-width pin glyph (`★ ` / `  ` / `▽ ` in `v0.13.0`), name, localized stage/relation badge, city (`[LDR]` warning badge if different city), and compact `Trust` / `Romance` + `Compat` indicator. Active Online Dating Match Queue cards surface cleanly inside `── Partner & Dating` with direct `[Enter]` messaging actions.
- **Line 4 Inline Social Priority Bar (`v0.13.0`):** Clickable chips + live BW meter, wraps cleanly or compacts on `80x24`:
  `Circles: [Fam:Norm] [Part:High] [Frnd:Low] [Work:Norm] [Hobb:Off]  ·  Social BW: 19/100  ·  VIPs: 1/3`
- **Right Pane (`Detail & Milestones` / `[T]` toggle to `Cohort Peers`):** Selected NPC's profile (`Age`, `Gender`, `Occupation`, `Compatibility Breakdown`, active `Contracts`), followed by upfront-gated clickable milestone buttons (`[Enter]` / `[1..5]`) and `[P: Pin ★/·/▽]` (`v0.13.0`), `[W: Switch]` (Sandbox only).

---

## 4. Technical Schema, Command & Storylet Integration Plan

### 4.1 Component & Graph Extensions (Zero Kernel Rewrites)

1. **`internal/kernel/graph.go` (Additive Constants Only):**
   - Add `RelAppMatch = "app_match"` (`v0.12.0`), `RelAcquaintance = "acquaintance"`, `RelColleague = "colleague"`, `RelBoss = "boss"`, `RelPartner = "partner"`, `RelExPartner = "ex_partner"`, `RelExSpouse = "ex_spouse"`, `RelGuardian = "guardian"`.
   - Use existing `Relation.Meta` keys (`romance`, `chemistry`, `compatibility`, `compat_uncertainty`, `strain`, `stage_since`, `ldr_months`, `marital_start_nw_usd`) and sorted `Relation.Tags` (`stage:*`, `origin:*`, `finance:*`, `custody:*`, `prenup`, `ldr`, `betrayal_scar`, `adopted`, `verified_video`).
2. **`internal/kernel/state.go` (Additive Optional Field Only):**
   - Add `TargetID EntityID \`json:"target_id,omitempty"\`` on `PendingInterrupt` (mirroring `Opportunity.TargetID`) so relationship storylets reference and mutate a specific NPC deterministically.
3. **`internal/domain/modern/components.go`:**
   - Extend `PersonComponent` with `omitempty` fields: `BiologicalSex`, `GenderIdentity`, `RomanticOrientation` (`v0.12.0` baseline, full transition UX `v0.13.1`), `TransitionState`, `FertilityPreserved`, `TryingToConceive`, `PregnancyMonthsLeft`, `PregnancyPartnerID` (`v0.13.2`), and `TrustLockedUntilTick` (`v0.13.3`).
   - Register new `CompSocial = "modern:social"` (`SocialProfileComponent`): `DatingProfile DatingProfileConfig` (`PlatformStyle`, `Intent`, `MinAge`, `MaxAge`, `SearchRadius`, `BioPresentation`, `Active`, `BoostActive` — `v0.12.0`), `HouseholdFinanceMode string` (`v0.12.1`), `CirclePriorities map[string]string` & `ContactPins map[kernel.EntityID]string` (`v0.13.0`), `Will WillConfig` & `TermLifeCoverageUSD kernel.Amount` (`v0.13.3`), `ActionCooldowns map[string]kernel.Tick`.
   - Extend `FirmComponent` with `HeirGMID kernel.EntityID \`json:"heir_gm_id,omitempty"\`` (`v0.13.3` Family Business Handover).
   - Extend `CountryComponent` & `SimLODCountry` with `LegalGenderTier`, `ReproPolicyTier`, `ForcedHeirshipRate`, `SameSexMarriageLegal` (`v0.13.1`–`v0.13.3`).

### 4.2 New & Upgraded Two-Phase Commands (`internal/sim/commands_social.go`)

| Command | Release | Duration | Risk Model | Key Invariants |
| :--- | :---: | :---: | :--- | :--- |
| `CmdManageDatingProfile` (`toggle`, `configure`, `toggle_boost`) | `v0.12.0` | Instant | Deterministic | Enforces `Age >= 18`, not `Exclusive/Married`; manages `4 BW` active upkeep & optional `dating_subscription` SFC contract (`0.025x` wage). |
| `CmdDatingMessage` (`casual_chat`, `values_check`, `verify_video`, `unmatch`) | `v0.12.0` | Instant (`1m` cd) | Deterministic reveal / Ghosting check | Capped at `<= 3` active `RelAppMatch` threads; narrows compatibility fog-of-war & mitigates catfishing risk before `Ask Out`. |
| `CmdRomanceAction` (`ask_out`, `date_night`, `shared_trip`, `exclusive`, `cohabit`, `propose`, `counseling`, `breakup`) | `v0.12.0`–`v0.12.1` | `1m` (instant for `breakup`) | Logistic odds (`ask_out`, `exclusive`, `propose`) / Deterministic (`date_night`, `trip`, `counseling`) | Cooldown-enforced in `Plan()`; `Preview()` shows exact `OddsFactorDTO` breakdown; all spend via `PayWithAutoFX`. |
| `CmdMarry` *(upgraded)* | `v0.12.0` (`Prenup` `v0.12.1`) | `1m` | Deterministic (post-engagement) | Hard-rejects `TargetID == 0` & non-engaged/blood-relative targets; records `marital_start_nw_usd` & optional `prenup` tag. *(Budgeted Wedding Ceremony Tiers deferred to `ROADMAP.md` Section 5 Deferred Backlog #1.)* |
| `CmdSeparate` / `CmdDivorce` *(upgraded)* | `v0.12.1` | `1m` / `2m–4m` | Deterministic (`Amicable`) / Court odds (`Contested` custody) | Full SFC marital-gain split, `ex_spouse` retention, custody assignment (`v0.13.3`), `child_support` & `alimony` contracts. |
| `CmdSetHouseholdFinance` | `v0.12.1` | Instant (`6m` cd) | Deterministic | Switches `Separate / Proportional Split / Joint Pool` with zero ledger leak. |
| `CmdSetSocialPriority` / `CmdSetContactPin` | `v0.13.0` | Instant | Deterministic | Enforces max `3` VIP pins (`+3 BW` each); recalculates `BandwidthUsed` cleanly in `household.System`. |
| `CmdFamilyPlan` (`toggle_ttc`, `ivf`, `surrogacy`, `adopt`) | `v0.13.2` | Instant (`toggle_ttc`) / `2m–3m` | ACOG/ASRM fecundability / IVF odds / Adoption approval | Country-gated legality (`v0.13.1`); links `RelChild` to **both** legal parents; splits childcare contract fairly. |
| `CmdChangeName` / `CmdTransitionStep` | `v0.13.1` | `1m–2m` | Deterministic | Validates country `LegalGenderTier` upfront in `Preview()`; maintains canonical gender source for `v0.18.0` RU morphology. |
| `CmdSetWill` | `v0.13.3` | Instant | Deterministic | Supports `intestate`, `equal_family`, `primary_heir` + `GuardianID`; validates `ForcedHeirshipRate` (`Pflichtteil`) upfront in `Preview()`. *(`charity_legacy` Philanthropy Will deferred to `ROADMAP.md` Section 5 Deferred Backlog #2.)* |
| `CmdAssignBusinessHeir` / `CmdHandoverBusiness` | `v0.13.3` | Instant / `1m` | Deterministic | Sets `FirmComponent.HeirGMID` to eligible adult `RelChild`; preserves `HasGM` continuity & SFC ownership on retirement or death. |
| `CmdManageTermLife` (`enroll`, `change_tier`, `cancel`) | `v0.13.3` | Instant | Deterministic (actuarial pricing) | Ages `18–60` entry, auto-expires at `65`; monthly SFC premium to `HouseholdPoolID`; tax-exempt `<65` lump-sum payout on premature death. |

### 4.3 Person-Bound Storylets (`packs/modern-2026/storylets.yaml`)

Extend `StoryletDef` (`internal/domain/modern/defs.go`) with optional predicates: `require_partner_stage`, `min_rel_strain`, `require_ldr`, `require_pregnant`, `target_role`.

| Storylet ID | Release | Trigger | Choices (Always >= 1 Free Safe Choice) |
| :--- | :---: | :--- | :--- |
| `romance_first_spark` | `v0.12.0` | Replaces generic `personal_relationship_spark`; binds to existing high-compat `Acquaintance`/`Friend` | `Ask on a Date` (advances graph to `Dating`) / `Keep It Platonic` / `Stay Focused on Goals` |
| `romance_dating_catfish` | `v0.12.0` | Low-rate misrepresentation or scam wire check on `origin:app` match (cut `-60%`/`-80%` by messaging/video verify) | `Report & Block (free, safe)` / `Confront & Walk Away` / `Give Real Person a Chance` *(non-scam)* or `Wire Funds` *(scam trap)* |
| `romance_cohabit_habits` | `v0.12.0` | `Cohabiting` `3m–9m`, `Compat < 65` or lifestyle gap | `Compromise & Set House Rules` / `Hire Cleaning Help (paid)` / `Defend Your Routine (+Strain)` |
| `romance_workaholic_neglect` | `v0.12.1` | `Strain >= 50` + workaholic neglect streak `>= 4m` | `Cut Back & Pin Partner ★` / `Book Shared Getaway (paid)` / `Prioritize Career (+12 Strain, risk separation)` |
| `romance_ldr_crossroads` | `v0.12.1` | `LDR >= 12m` | `Plan Relocation Together` / `Commit to Travel Visits (contract)` / `End Amicably` |
| `romance_financial_strain` | `v0.12.1` | Partnered + bankruptcy / `>= 6m` unemployment / forced downgrade | `Switch to Frugal Budget Together` / `Draw Savings Cushion` / `Argue Over Spending (+15 Strain)` |
| `romance_temptation` / `romance_betrayal_discovered` | `v0.12.1` | High `Strain >= 55` or `Romance <= 35` (trait-gated) | `Stay Faithful / End Immediately` / `Couples Counseling` / `Risk Secrecy / Pragmatic Stay` |
| `family_adoption_match` | `v0.13.2` | Active adoption waitlist completes | `Welcome Child Home` / `Request More Prep Time (+3m)` |
| `family_bereavement_estate` | `v0.13.3` | Parent or spouse death | `Hold Quiet Memorial` / `Honor Their Wishes & Settle Estate` |
| `family_business_handover` | `v0.13.3` | Adult `RelChild` appointed via `HeirGMID` assumes firm leadership | `Complete Formal Succession` / `Stay On as Non-Executive Advisor` |

---

## 5. Pre-Mortem & Risk Mitigation

| Failure Mode | Likelihood | Impact | Mitigation Built Into Spec |
| :--- | :---: | :---: | :--- |
| **Bandwidth Double-Counting Breaks `v0.10.2` Balance Envelopes** | High | High | Offset base life admin `15 -> 8 BW` in `v0.13.0` so default Social Circle preset (`11–14 BW`) keeps typical adult `BandwidthUsed` within `±4 BW` of baseline; validate via `tools/balance -mc` 7-archetype gate. |
| **Save-File Breakage on Pre-`v0.12.0` Snapshots** | Medium | High | All new fields use `omitempty`; missing `BiologicalSex`/`GenderIdentity` lazily infer deterministically from `SplitRNG(seed, "legacy_sex", pid, 0)`; missing `CompSocial` returns default balanced circles; legacy `RelSpouse` maps to `stage:married` with `Trust = Strength`. |
| **SFC Conservation Drift on Divorce, Joint Accounts, Term Life & Multi-Heir Estates** | Medium | Critical | Zero new money minted: marital splits, alimony, child support, dating subscriptions, term-life premiums/payouts, probate fees, inheritance tax, and estate distributions strictly execute via `ws.Ledger.Transfer` / `PayWithAutoFX` in sorted currency order using `kernel.MulDiv`, asserted by `VerifyConservation()` on every tick and unit test. |
| **NPC Entity Bloat Over 100-Year Multi-Generational Dynasties** | Medium | Medium | Hard non-family living caps (`<= 16` + `<= 3` `RelAppMatch` queue slots), automatic `3m` expiry of untouched dating matches and `24m` pruning of faded `<15` trust acquaintances, and Focus-only evaluation for dating/storylet funnels (background NPCs never spawn dating pools). |
| **Online Dating Spam or Pay-to-Win Imbalance** | Medium | Medium | Cap active match queue at `3`, enforce `4 BW` active profile cost & `1m` per-match messaging cooldown, always include a free safe `Report & Block` choice on catfishing events, and restrict Subscription Boost to discovery rate/filter precision without bypassing compatibility or `Ask Out` rolls. |
| **Term Life Adverse-Selection or Immortal-Wealth Exploit** | Low | Medium | Restrict enrollment to ages `18–60`, auto-expire policies strictly at `AgeYears == 65` (zero whole-life cash value), scale premiums actuarially by age & `v0.11.0`–`v0.11.1` health/smoking state, and cap coverage at `10x` local median annual wage. |

---

## 6. Locked Decisions (`R1`–`R5`) & Deferred Scope Cross-Reference

| Lock / Tracking ID | Target Release | Locked Scope Summary |
| :--- | :---: | :--- |
| **`R1` — Categorized Contacts & Courtship** | `v0.12.0` | Categorized Contacts Panel (`Family`, `Partner / Dating`, `Friends`, `Work & Boss`, `Useful / Hobby`, `Memorial`), 6 organic meeting funnels, Compatibility/Chemistry engine (`v0.11.2` hobbies), 8-stage romantic lifecycle, hard removal of stranger marriage. |
| **`R5` — Online Dating Sites & Apps** | `v0.12.0` | Full trademark-safe Online Dating loop: profile creation (`PlatformStyle`, `Intent`, `AgeBracket`, `SearchRadius`, `BioPresentation`), bounded Match Queue, compatibility scoring with intent & fog-of-war, pre-date messaging/verification, telegraphed ghosting/catfishing, and optional SFC subscription boost. |
| **`R2` — Strain, Finances, Prenups & Divorce** | `v0.12.1` | `Separate / Proportional Split / Joint Pool` household finances, Prenuptial Agreements, visible `Strain` gauge & Couples Counseling, state-driven marital crises, Amicable vs Contested Divorce with marital-gain split & time-limited alimony (`>2.5x` income gap). |
| **`R4` — Priority Social Circles & VIP Pins** | `v0.13.0` | 5 Social Circles (`0/2/5/10 BW`), Focus synergies, up to 3 manual `★ High` VIP pins (`+3 BW` each), cooldown-gated milestone menu replacing `[G: Spend Time]` spam. |
| **`R3` — Identity, Transition & 186-Country Family Law** | `v0.13.1` | `BiologicalSex`/`GenderIdentity`/`RomanticOrientation` + factual 3-tier country transition rules (`Self-ID / Medical-Gated / Restricted`), bilingual naming & `v0.18.0` RU grammar hook, 186-country marriage/civil-union/parenting/surrogacy rules (`GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC.md`). |
| **`v0.13.2` — Biological Fertility, 9m Pregnancy & Adoption** | `v0.13.2` | Strict `BioSexFemale` max-1 active pregnancy lock + `3m` postpartum cooldown, `ACOG/ASRM` fertility curves, 9m gestation/leave, IVF/Surrogacy & Adoption gated by `v0.13.1` law. |
| **`v0.13.3` — Custody, Wills, Business Handover & Term Life** | `v0.13.3` | Child custody & Minor Guardianship transfer, Playable Minor-Heir Trust (`<18`), Formal Wills (`intestate`, `equal_family`, `primary_heir`; `2%` vs `5%` probate) + Forced Heirship (`Pflichtteil`), **Family Business Handover (`FirmComponent.HeirGMID`)**, and **Term Life Insurance (`<65` lump-sum payout to heirs)**. |
| **Deferred #1 — Wedding Ceremony Tiers** | *Deferred* | Explicitly deferred to [`docs/architecture/ROADMAP.md`](../architecture/ROADMAP.md) Section 5 Deferred Backlog (#1: Life Milestones & Wedding Ceremony Tiers). |
| **Deferred #2 — Philanthropy / Charity Legacy Will** | *Deferred* | Explicitly deferred to [`docs/architecture/ROADMAP.md`](../architecture/ROADMAP.md) Section 5 Deferred Backlog (#2: Philanthropy, Tax-Deductible Charity & Named Endowments). |
