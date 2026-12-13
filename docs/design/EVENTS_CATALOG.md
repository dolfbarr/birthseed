# Worldline Storylets & Life Events Catalog (`v0.10.1` Baseline — Live Pack `v0.19.5`: 68 Storylets)

> **Sync Note (`v0.19.5`):** The tables below document the core `v0.10.1` starter storylet cohort; the live `packs/modern-2026/storylets.yaml` pack now defines **68 storylets** across childhood, hobbies, romance/fertility, custody, migration/conscription, emergency housing, prison/syndicate, civic scandals, and retirement.

All narrative storylets live under `packs/modern-2026/storylets.yaml` with full bilingual EN/RU localization in `packs/modern-2026/locale/{en,ru}.yaml` and automated structural enforcement via `packs/packcheck.go`.

## Core Event & Storyteller Invariants (`v0.10.1`)

- **Strict 3-Way Parity (`packcheck`)**: Every interactive `critical: true` storylet provides 3 distinct choices (`Constructive / Safe`, `Paid / Mitigated`, `Reckless / High-Strain`) with at least one `$0` cost choice. Fixed-USD costs and rewards scale dynamically by local `CPIIndex`, currency `RedenomFactor`, and `FXRates` at both preview (`CanAffordInterruptChoice`) and resolution (`resolveInterruptHandler.Plan`).
- **Hidden Trait Spoilers & Probabilistic Grants**: Choice previews (`Engine.FormatInterruptChoiceEffects`) omit `grant_trait` outcomes so players pick by character values rather than min-maxing hidden traits. Resolution rolls `trait_grant_chance` (`[0.0, 1.0]`, fallback `0.40`) on `ws.RNG`, grants via `modern.AddPersonalityTrait(..., 4)`, and records `modern.chron.trait_gained`.
- **Congenital Choice Guards & Affordability Locks**: `RenderInterruptModal` and `resolveInterruptHandler.Plan` dim and reject choices failing `CanAffordInterruptChoice` (`[Need cash]` / `[Нет средств]`) or matching `blocks_congenital_traits` (`[Condition locked]` / `[Недоступно по состоянию]`).
- **Non-Repeating `OneShot` Deck**: Childhood and adolescence formative storylets (`Ages 2–17`) set `one_shot: true` and persist in `PersonComponent.FiredOneShotStorylets` across snapshots, heirs, and actor switches.
- **Wave-Paced Storyteller Director (`StorytellerPreset`)**: Configured via `LaunchOptions` and persisted on `WorldState.StorytellerPreset` (`internal/domain/modern/world_helpers.go`):
  - `calm`: `18` months minimum gap between non-crisis critical events, `1.35x` cooldown multiplier, `0.09` base opportunity spawn rate, max `2` active opportunities.
  - `balanced` (default): `12` months minimum gap, `1.0x` cooldown multiplier, `0.15` base opportunity rate, max `3` active opportunities.
  - `intense`: `7` months minimum gap, `0.75x` cooldown multiplier, `0.24` base opportunity rate, max `4` active opportunities.

## Eligibility Predicates (`StoryletDef`)

Evaluated deterministically in `internal/systems/events/system.go`:

| Predicate Field | Meaning |
| --- | --- |
| `one_shot` | Fires at most once per `PersonComponent` (`FiredOneShotStorylets`) |
| `min_age` / `max_age` | Inclusive actor age bounds; `max_age: 0` removes upper cap (supports biotech longevity) |
| `min_stress` / `max_health` | Health/stress crisis thresholds (`max_health: 0` disables health upper cap) |
| `min_education` / `max_education` / `min_reputation` | Base stat bounds |
| `min_residency_months` | Minimum consecutive months in current residence country |
| `min_net_worth_usd` | True `EstimateNetWorthUSD` floor |
| `require_bankrupt` / `require_not_bankrupt` | Active bankruptcy state predicates |
| `require_employed` | Requires active `CareerComponent.EmployerID != 0` |
| `min_career_rung` / `max_career_rung` | Active job rung bounds |
| `require_not_student` / `require_enrolled_school` / `require_enrolled_degree` | School and university enrollment exclusivity |
| `require_business_owner` | Requires owning >= 1 living `KindBusiness` |
| `allow_retired` / `allow_incarcerated` | Defaults `false` unless explicitly enabled |
| `require_marital_status` | Exact `"single"` or `"married"` check via living `RelSpouse` edge |
| `required_owned_items` | Requires every listed item/tag (owned `KindItem` or active jurisdiction-valid credential tag) |
| `blocks_congenital_traits` | Per-choice blocker evaluated against `PersonComponent.CongenitalTraits` |

---

## 1. Health & Stress Progression Events

| Event ID | Category | Critical | Triggers | Cooldown | Weight | Choices & Exact Effects | Trait Affinity / Conflict |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `stress_insomnia` | `health` | Yes | Age `18+`, Stress `>= 65`, not bankrupt, `allow_retired: true` | `18m` | `0.70` | `scale_back` (`$0`, `-12` Stress, `+3` Health, `-2` Rep); `sleep_therapy` (`-$450`, `-18` Stress, `+5` Health); `push_through` (`$0`, `+6` Stress, `-3` Health, `+2` Rep) | Aff: `content`/`cautious`/`relaxed` (scale), `ambitious`/`diligent` (push) |
| `stress_overwork_crisis` | `health` | Yes | Age `18+`, Stress `>= 88`, not bankrupt | `24m` | `0.85` | `delegate_sabbatical` (`$0`, `-12` Stress, `+4` Health, `-3` Rep, Focus -> `recover`); `medical_retreat` (`-$1,200`, `-24` Stress, `+10` Health); `push_through_crisis` (`$0`, `+8` Stress, `-5` Health, `+2` Rep, `set_chronic_burnout: true`) | Aff: `content`/`cautious` (sabbatical), `ambitious` (push) |
| `burnout_warning` | `health` | Yes | Age `18+`, Stress `>= 82`, not bankrupt | `18m` | `1.00` | `rest_unpaid` (`$0`, `-12` Stress, `+4` Health, `-2` Rep, Focus -> `recover`); `clinic_retreat` (`-$1,500`, `-24` Stress, `+10` Health); `ignore_push_on` (`$0`, `+6` Stress, `-3` Health, `+2` Rep) | Aff: `content`/`relaxed` (rest), `ambitious`/`diligent` (push) |
| `health_scare` | `health` | Yes | Age `20+`, Health shock / low health, not bankrupt, `allow_retired: true` | `18m` | `0.75` | `public_care` (`$0`, `+2` Stress, `+10` Health); `private_specialist` (`-$2,200`, `-12` Stress, `+25` Health); `ignore_symptoms` (`$0`, `+4` Stress, `-8` Health, `12m` health-wear penalty) | Aff: `cautious` (specialist), `risk_taker` (ignore) |

## 2. Finance, Compliance & Legal Events

| Event ID | Category | Critical | Triggers | Cooldown | Weight | Choices & Exact Effects | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `tax_audit_notice` | `finance` | Yes | Age `18+`, `NetWorthUSD >= $2M` or high compliance risk, not bankrupt, `allow_retired: true` | `24m` | `0.005` *(CALIBRATED)* | `self_file` (`$0`, `+14` Stress, `-2` Health, `+1` Edu, `-3` Rep, `-10` Credit); `hire_tax_counsel` (`-$5,000`, `+2` Stress, `+2` Rep, `+5` Credit, `-15` Risk); `delay_filing` (`$0`, `+6` Stress, `-5` Rep, `-20` Credit, `+12` Risk) | Deduplicated with `household.checkCapitalVisibility` via shared `ws.StoryletCooldowns` |
| `bankruptcy_restructure` | `finance` | Yes | Age `18+`, `require_bankrupt: true`, `allow_retired: true` | `36m` | `0.85` | `court_plan` (`$0`, `+4` Stress, `+2` Health, `+2` Edu, `-2` Rep, `+15` Credit); `restructure_counsel` (`-$500`, `-4` Stress, `+3` Health, `+2` Edu, `+2` Rep, `+25` Credit); `conceal_assets` (`+$250`, `+8` Stress, `-8` Rep, `-15` Credit, `+18` Risk) | Uses true multi-currency `EstimateLiquidUSD` |
| `traffic_citation` | `finance` | Yes | Age `18+`, not bankrupt, `allow_retired: true`, `required_owned_items: ["commuter_car", "drivers_license"]` | `24m` | `0.25` | `traffic_school` (`$0`, `+6` Stress, `+1` Edu, `-1` Rep); `pay_ticket` (`-$250`, `+2` Stress); `ignore_summons` (`$0`, `+4` Stress, `-5` Rep, `-8` Credit, `+8` Risk) | Requires both owned car and valid driver's license |
| `tax_enforcement_hearing` | `legal` | Yes | `legal.System` audit escalation (`Age 18+`) | — | Legal FIFO | `settle_fine` (`12%` liquid + `1.5%` Net Worth or `$15k` min -> Clean); `contest_trial` (legal defense roll -> acquittal or 12m sentence); `deferred_plan` (`+15` Risk, `+4` Stress, `-3` Rep) | Suppresses all actions/triggers under Age `18` |

## 3. Childhood & Adolescence Non-Repeating Montage (`one_shot: true`, Ages `2–17`)

| Event ID | Ages | Triggers | Cooldown | Weight | Choices, Exact Effects & Probabilistic Trait (`chance`) |
| --- | --- | --- | --- | --- | --- |
| `child_curiosity` | `2–5` | Not bankrupt | `48m` | `0.65` | `explore_books` (`+2` Stress, `-2` Health, `+3` Edu, `+1` Rep, `curious` `45%`); `outdoor_play` (`-3` Stress, `+5` Health, `-1` Edu, `+3` Rep, `gregarious` `45%`); `daydream` (`-3` Stress, `-1` Edu, `content` `40%`) |
| `child_talent` | `6–11` | `require_enrolled_school: true` | `48m` | `0.60` | `science_club` (`+4` Stress, `-2` Health, `+3` Edu, `+2` Rep, `diligent` `45%`); `sports_team` [blocked by `CongLame`] (`+1` Stress, `+6` Health, `-1` Edu, `+4` Rep, `risk_taker` `45%`); `skip_clubs` (`-4` Stress, `+1` Health, `-2` Edu, `-1` Rep, `relaxed` `40%`) |
| `child_honesty_dilemma` | `7–11` | `require_enrolled_school: true` | `48m` | `0.55` | `confess_truth` (`+4` Stress, `+1` Edu, `+5` Rep, `empathetic` `40%`); `quietly_repair` (`+2` Stress, `+2` Edu, `+1` Rep, `practical` `40%`); `dodge_blame` (`-2` Stress, `-2` Edu, `-5` Rep, `calculating` `45%`) |
| `school_friendship` | `8–14` | `require_enrolled_school: true` | `48m` | `0.55` | `help_classmate` (`$0`, `+1` Health, `+2` Edu, `+7` Rep, `empathetic` `40%`); `solo_study` (`+4` Stress, `+3` Edu, `practical` `35%`); `trade_answers` (`+$25`, `+3` Stress, `-2` Edu, `-4` Rep, `calculating` `45%`) |
| `school_competition` | `9–13` | `require_enrolled_school: true` | `48m` | `0.55` | `lead_team_entry` (`+5` Stress, `+3` Edu, `+5` Rep, `ambitious` `40%`); `safe_solo_poster` (`+1` Stress, `+2` Edu, `+1` Rep, `cautious` `40%`); `copy_old_project` (`-2` Stress, `-3` Edu, `-6` Rep, `relaxed` `40%`) |
| `teen_peer_pressure` | `12–15` | Not bankrupt | `48m` | `0.55` | `refuse_firmly` (`+3` Stress, `+2` Edu, `+2` Rep, `cautious` `40%`); `distract_crowd` (`+1` Stress, `+1` Health, `+4` Rep, `gregarious` `35%`); `join_dare` (`-1` Stress, `-5` Health, `-3` Edu, `-2` Rep, `risk_taker` `45%`) |
| `teen_project` | `13–17` | Not bankrupt | `42m` | `0.60` | `build_project` (`+$150`, `+5` Stress, `+3` Edu, `+5` Rep, `ambitious` `40%`); `hang_out` (`-5` Stress, `+4` Health, `-1` Edu, `+3` Rep, `relaxed` `40%`); `cut_and_flip` (`+$250`, `+7` Stress, `-2` Edu, `-5` Rep, `calculating` `40%`) |
| `teen_part_time_gig` | `14–17` | Not bankrupt | `48m` | `0.55` | `budget_earnings` (`+$200`, `+5` Stress, `+1` Edu, `+3` Rep, `practical` `40%`); `focus_on_studies` (`+2` Stress, `+3` Edu, `+1` Rep, `diligent` `35%`); `blow_weekend` (`-4` Stress, `-3` Health, `-3` Edu, `-2` Rep, `introverted` `30%`) |
| `teen_mentor_counsel` | `15–17` | `require_enrolled_school: true` | `48m` | `0.55` | `ask_tough_critique` (`+4` Stress, `+3` Edu, `+4` Rep, `curious` `40%`); `pick_steady_plan` (`+2` Edu, `+2` Rep, `content` `35%`); `brush_off_advice` (`-2` Stress, `-2` Edu, `-4` Rep, `introverted` `35%`) |
| `teen_exam_prep` | `16–17` | `require_enrolled_school: true` | `36m` | `0.70` | `balanced_prep` (`+5` Stress, `-1` Health, `+3` Edu, `+2` Rep, `cautious` `40%`); `intensive_prep` (`+18` Stress, `-4` Health, `+5` Edu, `+3` Rep, `diligent` `45%`); `wing_it` (`-4` Stress, `-2` Edu, `-3` Rep, `relaxed` `40%`) |

## 4. Adulthood, Career & Midlife/Elder Events (Ages `18+`)

| Event ID | Category | Critical | Triggers | Cooldown | Weight | Choices & Exact Effects | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `mentor_referral` | `career` | Yes | Age `18–68`, `require_not_bankrupt: true`, `require_not_student: true` | `24m` | `0.45` | `accept_advice` (`+3` Stress, `+3` Edu, `+4` Rep); `sponsor_dinner` (`-$400`, `+3` Edu, `+8` Rep); `poach_contact` (`+$600`, `+7` Stress, `-5` Rep, `calculating` `30%`) | Blocked while enrolled in school/degree |
| `windfall_consulting` | `finance` | Yes | Age `20+`, `min_education: 45`, `require_employed: true`, `require_not_bankrupt: true` | `18m` | `0.45` | `take_gig` (`+$1,800`, `+6` Stress, `+1` Edu, `+2` Rep); `subcontract_prep` (`-$450` cost / `+$1,950` payout, `+2` Stress, `+2` Edu, `+5` Rep); `cut_corners_rush` (`+$2,200`, `+9` Stress, `-2` Health, `-6` Rep, `+5` Risk) | Requires active employment & Edu >= 45 |
| `young_adult_crossroads` | `career` | Yes | Age `19–26`, `require_employed: true`, not bankrupt | `48m` | `0.40` | `protect_balance` (`+4` Health, `+1` Edu, `-2` Rep); `invest_training` (`-$600`, `-4` Stress, `+2` Health, `+5` Edu, `+2` Rep); `stretch_role` (`+$800`, `+8` Stress, `-2` Health, `+4` Edu, `+6` Rep) | Zero free negative-stress exploit |
| `personal_relationship_spark` | `social` | Yes | Age `20+`, `require_marital_status: "single"`, `allow_retired: true` | `60m` | `0.20` | `invest_time` (`+2` Stress, `+2` Health, `+6` Rep, `spawn_friend: true`); `host_outing` (`-$350`, `-5` Stress, `+3` Health, `+8` Rep, `spawn_friend: true`); `stay_independent` (`+1` Stress, `+4` Edu, `-3` Rep) | `spawn_friend: true` forms a living `RelFriend` contact |
| `midlife_reflection` | `life` | Yes | Age `38–58`, `allow_retired: true`, not bankrupt | `72m` | `0.25` | `mentor_others` (`+2` Stress, `+1` Health, `+1` Edu, `+7` Rep); `executive_retreat` (`-$900`, `-10` Stress, `+6` Health, `+4` Edu, `+3` Rep); `reinvent_skills` (`+9` Stress, `-3` Health, `+8` Edu, `-2` Rep) | Supports employed, owners & retirees |
| `community_recognition` | `social` | Yes | Age `26+`, `min_reputation: 20`, `min_residency_months: 6`, `allow_retired: true` | `48m` | `0.30` | `accept_honor` (`+2` Stress, `+6` Rep); `sponsor_charity` (`-$750`, `-4` Stress, `+2` Health, `+10` Rep); `leveraged_publicity` (`+$500`, `+6` Stress, `-4` Rep, `+2` Credit) | Requires local residency & reputation |
| `elder_legacy` | `life` | Yes | Age `62+` (`max_age: 0` longevity-safe), `allow_retired: true`, not bankrupt | `60m` | `0.30` | `quiet_retreat` (`+6` Health, `-1` Rep); `endow_scholarship` (`-$1,500`, `-6` Stress, `+4` Health, `+10` Rep); `write_memoirs` (`+6` Stress, `-3` Health, `+3` Edu, `+9` Rep) | Supports extended biotech lifespans cleanly |

## 5. Automatic Milestone & Examination Stress Events (`household.System`)

| Trigger | Timing | Stress Impact | Outcomes |
| --- | --- | --- | --- |
| Primary School Assessment | Age `12` (enrolled) | `+8` | Honors (`Edu +2, Rep +2`), Pass (`Edu +1`), or Struggled (`Stress +3`) |
| Mid-Secondary Exams | Age `15` (enrolled) | `+10` | Honors (`Edu +2, Rep +2`), Pass (`Edu +1`), or Struggled (`Stress +3`) |
| High School Graduation Exams & Gift | Age `18` | `+12` (if enrolled) | Graduation honors/pass; coming-of-age family gift tracked via `ComingOfAgeGiftPaid` (unaffected by `teen_project` income) |
| University Annual Final Exams | Every `12m` while enrolled in degree (paused if `Incarcerated`) | `+12` | Pass (`Edu +2`), weighted by `INT` + `WIL` + `LuckBias` |

## 6. Opportunities Eligibility, Cross-Currency Routing & Pacing (`v0.10.1`)

- All `+Education` and `+Reputation` gains from both storylets and opportunities pass through `modern.ApplySoftCapGain`.
- `run_campaign` enforces a `6`-month `CampaignCooldownUntil` per character, rejects retired actors (`Retired == true`) and bankrupt `venture_pitch` campaigns, and applies strict role/eligibility predicates across all generated leads.
- Accepting or declining (`pass`) any opportunity yields zero free negative stress relief (`0` stress on `pass`); rest remains intentional via `FocusRecover` or paid recovery actions.

| Opportunity Kind | Strict Eligibility / Target Currency | Full Choice | Light Choice | Pass Choice |
| --- | --- | --- | --- | --- |
| `job_offer` / `headhunter_pitch` | Adult `!Retired`, strict rung progression (`!hasCareer -> Rung <= 2`, `headhunter_pitch` preserves >= current rung), hard degree prerequisite check; pays target city scaled `MedianFormalWage` in target `CountryComponent.Currency` | Full-time role (`targetCountryID`) / stretch interview | Advisory consult (`0.4x` / `0.33x` wage) | `0` Stress |
| `research_fellowship` | `!Retired`, academic prereq (`Edu >= 60`, earned/active degree, or publications) | Roll for grant (`+10` Edu, `+6` Rep, `0.8x` stipend) | `+4` Edu, `+3` Rep | `0` Stress |
| `skill_grant` | `!Retired`, Age `<= 58`, `Edu <= 75` | Paid/free workshop (`+5` Edu, youth `+3`) | `+2.5` Edu (youth `+1.5`) | `0` Stress |
| `uni_scholarship` | `!Retired`, adult uni candidate or currently enrolled (`!VoucherActive`) | Full voucher / stipend (`+6` Edu, `+3` Rep) | `+4` Edu | `0` Stress |
| `lab_exchange` | `!Retired`, enrolled in degree or `Edu >= 65` / publications | Full lab placement (`+10` Edu, `+8` Rep, `-2` Stress) | `+4` Edu, `+4` Rep | `0` Stress |
| `micro_venture` / `cofounder_pitch` | `!Retired && !Bankrupt`, `cofounder_pitch` `!EnrolledUni && (Edu >= 45 || Rep >= 15)` | Venture launch / co-founder equity roll | Lean research (`+3` Edu, `+2` Stress) | `0` Stress |
| `franchise_buyout` | `!Bankrupt && Cash >= 5x ScaledWage` | Seeded GM-run `KindBusiness` with `RelLocatedIn` + funded pool (`+5` Rep) | Risky silent share (`50%` capital, `1.2x` / `0.7x` payout roll, `+3` Stress, `+4` Rep, `+3` Edu) | `0` Stress |
| `discount_property` | `!Bankrupt && Cash >= 6x ScaledWage` | Discounted `PropertyComponent` (`IsPrimary: false` if primary home already owned) | Minority REIT co-invest property (`+4` Rep, `+2` Edu) | `0` Stress |
| `community_project` | Age `>= 18`, `ResidencyMonths >= 6` | Full community initiative (`+6` Stress, `+6` Rep) | Light volunteer (`+3` Stress, `+3` Rep) | `0` Stress |
| `cultural_exchange` | `!Bankrupt` (allows low-cash discovery) | Immersion program (`+5` Edu, `+4` Rep) | Showcase (`+3` Rep, `-3` Stress) | `0` Stress |
| `expat_posting` | Age `23–60`, `!Retired`, `!EnrolledUni`, `Employed` (`Rung >= 2`), foreign city `CountryID != ResidenceCountryID` with target `tCC.Currency` & `tCC.HouseholdPoolID` | Foreign stipend (`1.2x` target city wage in target currency, `+10` Rep, `+5` Edu) | Remote taskforce (`0.4x` target wage, `+5` Rep) | `0` Stress |
