# Worldline Storylets & Life Events Catalog (`v0.6.0`)

Complete reference of every narrative event in [`packs/modern-2026/storylets.yaml`](../../packs/modern-2026/storylets.yaml) and hardcoded system events, showing exact triggers, cooldowns, choices, stat deltas, cash flows, and trait modifiers for balance review.

> **Trait Stress Modifier Rule (`EffectiveChoiceStressDelta`, `v0.6.0`)**
> - Each matching `trait_affinity` softens stress by `-4` (max `-8`); each matching `trait_conflict` adds `+6` (max `+12`).
> - **Hard Floor Invariant**: Inherently stressful choices (`base stress > 0`, such as exam cramming or pushing through exhaustion) are floored at `max(1, ceil(base * 0.40))` so trait affinity can NEVER invert a stressful decision into stress relief.

---

## 1. Health & Stress Progression Events

| Event ID | Category | Critical | Triggers | Cooldown | Weight | Choices & Exact Effects | Trait Affinity / Conflict |
| :--- | :--- | :---: | :--- | :---: | :---: | :--- | :--- |
| `stress_insomnia` | `health` | Yes | Age `18–100`, `Stress >= 65` | `18m` | `0.70` | 1. `scale_back`: Stress `-12`, Health `+3`, Rep `-1`<br>2. `push_through`: Stress `+6`, Health `-2`, Rep `+2` | 1. Aff: `content, cautious, relaxed`; Conf: `ambitious`<br>2. Aff: `ambitious, diligent`; Conf: `relaxed, content` |
| `burnout_warning` | `health` | Yes | Age `18–100`, `Stress >= 82` | `18m` | `1.00` | 1. `rest_unpaid`: Stress `-12`, Health `+4`, Rep `-2`<br>2. `clinic_retreat`: Cost `$1,500`, Stress `-24`, Health `+10`<br>3. `ignore_push_on`: Stress `+6`, Health `-3`, Rep `+2` | 1. Aff: `content, relaxed`; Conf: `ambitious`<br>2. None<br>3. Aff: `ambitious, diligent`; Conf: `relaxed, content` |
| `stress_overwork_crisis` | `health` | Yes | Age `18–100`, `Stress >= 88` | `24m` | `0.85` | 1. `delegate_sabbatical`: Stress `-14`, Health `+4`, Rep `-2`<br>2. `medical_retreat`: Cost `$1,200`, Stress `-24`, Health `+10`<br>3. `push_through_crisis`: Stress `+8`, Health `-4`, Rep `+3` | 1. Aff: `content, cautious`; Conf: `ambitious`<br>2. None<br>3. Aff: `ambitious, diligent`; Conf: `relaxed, content` |
| `health_scare` | `health` | Yes | Age `20–105`, `Health <= 38` | `18m` | `1.00` | 1. `public_care`: Stress `-8`, Health `+12`<br>2. `private_specialist`: Cost `$2,200`, Stress `-12`, Health `+25` | *(Planned `v0.7`: add 3rd "ignore symptoms" reckless choice)* |

---

## 2. Finance & Legal Events

| Event ID | Category | Critical | Triggers | Cooldown | Weight | Choices & Exact Effects | Notes / Audit |
| :--- | :--- | :---: | :--- | :---: | :---: | :--- | :--- |
| `tax_audit_notice` | `finance` | Yes | Age `22–105`, `NetWorth >= $2,000,000` | `24m` | `0.60` | 1. `self_file`: Stress `+14`, Health `-2`, Edu `+1`, Rep `-3`, Credit `-10`<br>2. `hire_tax_counsel`: Cost `$5,000`, Stress `+2`, Rep `+2`, Credit `+5` | *(Planned `v0.7`: add 3rd "delay / stonewall" risky choice)* |
| `bankruptcy_restructure` | `finance` | Yes | Age `18–105`, `Bankrupt == true` | `36m` | `1.00` | 1. `court_plan`: Stress `-10`, Health `+2`, Edu `+2`, Rep `-2`, Credit `+15` | Single-choice restructuring notice *(expand in `v0.7`)* |
| `tax_enforcement_hearing` *(system)* | `legal` | Yes | Offshore/compliance indictment (`legal.System`) | — | — | 1. `settle_fine`: Pay `max(25% offshore, $25,000)` -> Clear charges<br>2. `contest_trial`: Odds roll -> Acquittal or `12m` incarceration | System interrupt in `internal/systems/legal` |

---

## 3. Childhood & Adolescence Events (Ages `2–17`)

| Event ID | Category | Critical | Triggers | Cooldown | Weight | Choices & Exact Effects | Trait Grants & Affinity / Conflict |
| :--- | :--- | :---: | :--- | :---: | :---: | :--- | :--- |
| `child_curiosity` | `life` | Yes | Age `2–6` | `48m` | `0.45` | 1. `explore_books`: Stress `0`, Health `+1`, Edu `+2`, Rep `+2`<br>2. `outdoor_play`: Stress `-3`, Health `+6`, Edu `+1`, Rep `+3` | 1. Grants `curious` (Aff: `curious`)<br>2. Grants `gregarious` (Aff: `gregarious`) |
| `child_talent` | `life` | Yes | Age `6–11` | `48m` | `0.40` | 1. `science_club`: Stress `+3`, Edu `+3`, Rep `+2`<br>2. `sports_team`: Stress `-3`, Health `+7`, Edu `+1`, Rep `+5` | 1. Grants `diligent` (Aff: `curious, diligent`)<br>2. Grants `risk_taker` (Aff: `gregarious, risk_taker`) |
| `school_friendship` | `social` | Yes | Age `8–14` | `48m` | `0.35` | 1. `help_classmate`: Stress `0`, Health `+1`, Edu `+2`, Rep `+7`<br>2. `solo_study`: Stress `+4`, Edu `+3`, Rep `0` | 1. Grants `empathetic` (Aff: `empathetic`, Conf: `calculating`)<br>2. Grants `calculating` (Aff: `ambitious, diligent`, Conf: `empathetic`) |
| `teen_project` | `life` | Yes | Age `13–17` | `42m` | `0.45` | 1. `build_project`: Cash `+$150`, Stress `+5`, Edu `+3`, Rep `+5`<br>2. `hang_out`: Stress `-5`, Health `+4`, Edu `+1`, Rep `+4` | 1. Grants `ambitious` (Aff: `ambitious, risk_taker`, Conf: `relaxed`)<br>2. Grants `relaxed` (Aff: `gregarious, relaxed`, Conf: `ambitious`) |
| `teen_exams` | `life` | Yes | Age `15–17` | `48m` | `0.50` | 1. `balanced_prep`: Stress `+4` (floor `+2`), Edu `+2`, Rep `+2`<br>2. `intensive_prep`: Stress `+12` (floor `+5`), Health `-2`, Edu `+4`, Rep `+3` | 1. Grants `cautious` (Aff: `cautious, content`)<br>2. Grants `diligent` (Aff: `diligent, ambitious`, Conf: `relaxed`) |

---

## 4. Adulthood, Career & Midlife/Elder Events (Ages `18+`)

| Event ID | Category | Critical | Triggers | Cooldown | Weight | Choices & Exact Effects | Trait Affinity / Conflict |
| :--- | :--- | :---: | :--- | :---: | :---: | :--- | :--- |
| `mentor_referral` | `career` | No *(auto-feed)* | Age `18–65` | `24m` | `0.40` | 1. `accept_advice`: Stress `-2`, Edu `+3`, Rep `+4` | Non-blocking chronicle note |
| `windfall_consulting` | `career` | No *(auto-feed)* | Age `20–70` | `18m` | `0.35` | 1. `take_gig`: Cash `+$1,800`, Stress `+4`, Edu `+1`, Rep `+2` | Non-blocking chronicle note |
| `young_adult_crossroads` | `career` | Yes | Age `19–29` | `48m` | `0.25` | 1. `protect_balance`: Stress `-6`, Health `+5`, Edu `+2`, Rep `+2`<br>2. `stretch_role`: Cash `+$800`, Stress `+5` (floor `+2`), Edu `+4`, Rep `+6` | 1. Aff: `content, cautious, relaxed`; Conf: `ambitious`<br>2. Aff: `ambitious, risk_taker`; Conf: `cautious, content` |
| `personal_relationship_spark` | `social` | Yes | Age `20–45` | `60m` | `0.20` | 1. `invest_time`: Stress `-5`, Health `+3`, Rep `+7`<br>2. `stay_independent`: Stress `+1`, Edu `+4`, Rep `+1` | 1. Aff: `empathetic, gregarious`; Conf: `introverted`<br>2. Aff: `introverted, practical`; Conf: `gregarious` |
| `community_recognition` | `social` | No *(auto-feed)* | Age `26–80` | `48m` | `0.35` | 1. `accept_honor`: Stress `-3`, Health `+2`, Rep `+6` | Non-blocking chronicle note |
| `midlife_reflection` | `life` | Yes | Age `36–56` | `72m` | `0.22` | 1. `mentor_others`: Stress `-4`, Health `+2`, Edu `+1`, Rep `+8`<br>2. `reinvent_skills`: Stress `+3` (floor `+2`), Edu `+8`, Rep `+2` | 1. Aff: `empathetic, gregarious`; Conf: `calculating`<br>2. Aff: `curious, ambitious`; Conf: `content` |
| `elder_legacy` | `life` | Yes | Age `62–98` | `60m` | `0.28` | 1. `quiet_retreat`: Stress `-8`, Health `+8`, Rep `+2`<br>2. `write_memoirs`: Stress `-4`, Health `+2`, Edu `+3`, Rep `+9` | 1. Aff: `content, introverted`<br>2. Aff: `curious, empathetic` |

---

## 5. Automatic Milestone & Examination Stress Events (`household.System`, `v0.6.0`)

| Trigger | Timing | Stress Impact | Outcomes |
| :--- | :--- | :---: | :--- |
| Primary School Assessment | Age `12` (enrolled) | `+8` | Honors (`Edu +2, Rep +2`), Pass (`Edu +1`), or Struggled (`Stress +3`) |
| Mid-Secondary Exams | Age `15` (enrolled) | `+10` | Honors (`Edu +2, Rep +2`), Pass (`Edu +1`), or Struggled (`Stress +3`) |
| High School Graduation Exams | Age `18` (enrolled) | `+12` | Honors (`Edu +2, Rep +2`), Pass (`Edu +1`), or Struggled (`Stress +3`) |
| University Annual Final Exams | Every `12m` while enrolled in degree | `+12` | Pass (`Edu +2`), weighted by `INT` + `WIL` + `LuckBias` |

---

## 6. Planned `v0.7` Balance Audit — 3-Way Choice Standard & Opportunity Stress Rebalance

Per the updated roadmap (`ROADMAP.md`), all interactive critical storylets and Opportunity choices are scheduled for a full balance pass in `v0.7`:
1. **Constructive / Disciplined Choice**: meaningful reward or stabilization with clear cost (time, money, reputation, health, or stress — e.g., heavy reading costs Health, sports costs Education time, leading a `community_project` increases Stress `+5` rather than reducing it).
2. **Neutral / "Let It Ride" Choice**: go with the flow without forcing a major shift, carrying mild drift/opportunity cost.
3. **Reckless / Self-Destructive Choice**: ignore warnings, cut corners, or overextend — offering short-term cash/rep/inertia at real cost to Health, Stress, Burnout escalation, or negative-event hazard rates.
4. **Proactive Choice Gating**: extend `v0.6.0`'s upfront affordability/eligibility disabling (live on Shop, Opportunities, Career, Business, Markets, Social, World, Palette) to paid Storylet choices (e.g., `clinic_retreat`, `private_specialist`, `hire_tax_counsel`) so no unaffordable option is ever selectable.
