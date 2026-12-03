# Worldline Game Balance Audit & Methodology Research

> Audited against `SimVersion = 0.6.0` (Pack SimHash `2197cbe566569a03`). User-approved binding decisions recorded in Part 5.

---

## Part 1 — Current Worldline Balance Audit

### 1.1 Resource Faucets vs. Sinks Matrix

| Resource | Primary Faucets (Inflows) | Primary Sinks (Outflows) | Observed Equilibrium / Failure Mode |
| --- | --- | --- | --- |
| **Stress** (`0–100`) | Overload (`BW > Cap`: `+1.5 + 0.12*min(excess,60)/mo`), Focus (`Grind +1.1`, `Upskill +0.8/0.85`, `Network +0.6`, `Scout +0.8`), School/Uni exams (`+8..+12`), Upkeep shortfall (`+1.2`), Storylet conflict choices | Passive decay when `BW <= Cap` (`-(1.2 + 0.03*(S-ambient))/mo`), `FocusRecover` (`-(3.5 + 0.04*S)/mo`), Lifestyle (`Comfortable -0.5`, `Luxury -0.9`), Social support (`-0.4` per contact `>=60` strength, cap `-2.0/mo`), Opportunity `pass` (`-3`), `deepen_bond` (`-4`), positive storylets (`-3..-24`) | **Collapses to `0–15` for employed adults** in `v0.6.0` (`v0.7.0` starts correcting passive/`FocusRecover` decay; full ambient stress + CK3 breaks scheduled for `v0.9.0`). |
| **Health** (`0–100`) | Birth (`95` / `88`), Youth passive (`+0.3/mo`), `FocusRecover` (`+1.2/mo`), Comfortable/Luxury (`+0.2/+0.3/mo`), Biotech cushion (`+0.2..2.0` per 6m), Biotech lump (`+8`), Storylets (`+1..+25`) | Sustained high stress (`>=70: -0.4`, `>=85: -1.0`, `>=95: -1.8/mo`), Aging decay only when `Age > effectiveLifeExp - 15` (`0.15 + 0.04*yearsOver`), rare storylet penalties (`-2..-4`) | **Caps at `100` from Age ~6 through Age 60+.** No morbidity, illness, injury, crime, or seismic shocks exist despite `worlddata.sqlite` v2 columns. |
| **Education** (`0–100`) | Passive schooling (`+0.18/mo`), `FocusUpskill` (`+0.16` youth / `+0.55` adult), Degrees (`+0.50..0.60/mo` + `+12..22` grad bonus), Opportunities (`+2..+10`), Storylets (`+1..+8`), Failed business (`+4`), `secondary_track` toggle (`+2`), Items (`+26` stacked) | **Zero sinks.** No skill decay, no tech-wave obsolescence (`world_tech_disrupt` grants `+2.0 Edu`). | **Monotonic climb to `100`.** Lump-sum Opportunity, Storylet, Failed Business, and `secondary_track` grants bypass `ApplySoftCapGain`. |
| **Reputation** (`-100..100`) | `FocusNetwork` (`+0.60/mo`), Opportunities (`+1..+10`), Storylets (`+2..+9`), Social actions (`gift_support +3`, `mentor_intro +4`), Degree graduation (`+4..+14`), Items (`+22` stacked) | Burnout rest (`-1..-2`), Self-file audit (`-3`), Failed lobby (`-3`), Prison (`-0.5/mo` + `-15` conviction) | **Trivially caps at `100` by mid-career.** Almost no recurring decay or reputational risk from layoffs/price wars. |
| **Cash / Net Worth** | Salaries (`0.72x..2.45x` median wage, `1.65x` merit cap), Businesses (up to `$3.13M/mo` per firm), Equities, Sovereign Bonds (`up to 36%/yr`), Rental properties (`~5.4%–8.6%/yr`), Opportunities | Living expenses (`$92–$16.3K/mo`), Taxes, Items (`$39.6K` total), Tuition (`$3.5K–$32K`), Biotech (`$250K` max), Capital visibility (`0.075%/yr` expected on liquid cash only), Audits (`$5K` flat) | **Bimodal distortion:** Unpaid Luxury exploit at `$0` vs `$10M–$1B+` founder/campaign snowball with zero late-game sinks. |
| **Bandwidth** (`80–115` cap) | Base (`15`), Job (`40–56`), Degree (`14–20`), Lifestyle (`5–12`), Focus (`5–25`), Unmanaged property (`10` each), Self-managed business (`22` each, max 2) | Hiring GM (`-22 BW`), Agency property management (`-10 BW`), Switching to `FocusRecover` (`-20 BW` instantly) | **Binary non-constraint.** Single job + any Focus stays `<100`; unlimited GM-managed businesses consume `0 BW`. |

---

### 1.2 Verified Exploits, Dead Mechanics & Dominant Strategies

1. **Infinite Business Scaling at Zero Hiring Cost (`internal/systems/business/system.go:206-265`, `internal/sim/commands_business.go:289-333`)**: `Headcount` jumps `4 -> 250` for `$0` hiring cost, `revenue` settles before `payroll` from overdrafted `HouseholdPool`, unlimited GM firms consume `0 BW`, player firms never go bankrupt, and corporate debt never amortizes principal.
2. **Dead Item & Biotech Modifiers on Health and Stress (`packs/modern-2026/items.yaml`, `internal/sim/queries.go:735-736`)**: `health_plan_plus`, `commuter_car`, `solar_backup`, and `biotech_therapy` write `ModifierStack` entries on `core:stat:health`/`core:stat:stress` that zero simulation systems or HUD queries evaluate; headless `buyItemHandler.Plan` also lacks duplicate-ownership checks.
3. **Free Luxury Living at `$0` Cash & Unreachable Bankruptcy (`internal/systems/household/system.go:357-391, 510-551`)**: Failed upkeep keeps current `LifestyleTier` for only `+1.2` Stress, while unpaid `Luxury` + passive decay subtracts `-2.1/mo` Stress; `checkBankruptcy` requires `arrearsCount >= 2` active contracts.
4. **Campaign + Opportunity Cash/Reputation Printer & `discount_property` 5x Jump (`internal/sim/commands_education.go:470-690`, `internal/sim/commands_modern.go:1462-1811`)**: `CmdRunCampaign` has zero cooldown, `light` choices print tax-free cash, and `discount_property` converts `12x` wage into a debt-free `60x` wage home.
5. **Risk-Free Sovereign Bond Carry & Under-Volatile Equities (`internal/systems/accounting/system.go:68-109`, `internal/systems/markets/system.go:118-120`)**: Instant par redemption on high-rate `TUR`/`NGA` bonds with zero duration/default risk; equities hardcoded to `N(0, 0.022)` (`~7.6%/yr` vol).
6. **Headless Action-Economy Bypass & `secondary_track` Infinite Stat Toggle (`internal/sim/commands_education.go:96-128`, `internal/sim/commands_social.go:55-157`)**: No engine-level cooldowns on `RunCampaign`/`SocialAction`; toggling `secondary_track` grants unbounded `+2` stats bypassing soft caps.
7. **Hidden Age-18 Coming-of-Age Penalty Bug & Cash-Only Wealth Checks (`internal/systems/household/system.go:580-605, 807-810`, `internal/systems/events/system.go:304-322`)**: Earning `$150` in `teen_project` makes `Balance != 0`, silently forfeiting the `$13,600` NYC Age-18 gift; wealth audits ignore equities, bonds, properties, and businesses.
8. **Unwired Open-Data Hazards (`internal/storage/worlddata.go:53-55`)**: `IllnessRiskMult`, `SeismicHazard`, and `CrimeRatePer100K` are ingested in `worlddata.sqlite` v2 without active consumers.

---

### 1.3 Core Gameplay Loop, Tension & Tooling Audit

- **Ages `0–5`**: 72 ticks with only 1 storylet -> fast-forward formative beats needed.
- **Ages `6–17`**: Positive-sum safe choices in childhood storylets (`v0.7.0` began 3-way rebalancing).
- **Ages `30–54`**: Salaried L5 plateau + repeated storylets (`personal_relationship_spark`, `midlife_reflection`) vs. uncapped business wealth singularity.
- **Ages `55–80+`**: `FocusRecover` (`+1.2 Health/mo`) out-heals early aging decay (`0.15–0.75/mo`).
- **`tools/balance/main.go`**: Hardcoded stale constants drifted from `opportunities/system.go` (`0.35/4m` vs live) and `career`/`household`; zero closed-loop engine runs.
- **`cmd/playthrough/main.go`**: Single-seed (`N = 1`), max 25 years, no full-lifespan `p10/p50/p90` percentiles or exploit bots.

---

## Part 2 — External Literature & Industry Methodologies

1. **Machinations & Stock-Flow Balance**: Ernest Adams & Joris Dormans (*Game Mechanics: Advanced Game Design*, ISBN 978-0321820273) and Ian Schreiber & Brenda Romero (*Game Balance*, ISBN 978-1032034003; [Game Balance Concepts](https://gamebalanceconcepts.wordpress.com/)) — every positive feedback loop requires proportional stock-scaled sinks and negative feedback dampers.
2. **Procedural Personas & Monte Carlo Telemetry**: Holmgård, Green, Liapis, & Togelius (*IEEE Transactions on Games*, [arXiv:1802.06881](https://arxiv.org/abs/1802.06881)), Square Enix GDC automated RPG balancing, and Paradox *Victoria 3* observer runs — evaluate `p10/p50/p90` percentile envelopes across distinct behavioral personas plus an adversarial Exploit Bot.
3. **Stress, Storylet & Pacing Directors**:
   - *Crusader Kings III* Dev Diary #31: 3 escalating stress thresholds triggering Mental Breaks with lasting Coping Traits.
   - *RimWorld* (Tynan Sylvester GDC 2017): Cassandra wave tension-release pacing, Total-Wealth threat points, and post-crisis Adaptation Factor recovery crutch.
   - *Darkest Dungeon* (Sigman & Bourassa): peak-stress Resolution Check (~75% Affliction / ~25% rare Virtue breakthrough).
   - *Fallen London* / Emily Short ([*"Storylets: You Want Them"*](https://emshort.blog/2019/11/29/storylets-you-want-them/)): OneShot milestone bottlenecks, non-repeating montage decks, and Menaces as recoverable detour states.

---

## Part 3 — Actionable Balance Framework & Monte Carlo Harness (`v0.9.0`)

### 3.1 Target KPI Envelopes (`p10 / p50 / p90`, `N >= 200` seeds, real 2026 USD)

#### Life-Stage Envelopes (Balanced Archetype, Global Cohort)

| Life Stage (Age) | Stress (`p10/p50/p90`) | Health (`p10/p50/p90`) | Education (`p10/p50/p90`) | Reputation (`p10/p50/p90`) | Real Net Worth USD (`p10/p50/p90`) |
| --- | --- | --- | --- | --- | --- |
| **Age 18** | `15 / 28 / 48` | `78 / 88 / 96` | `20 / 38 / 58` | `5 / 18 / 35` | `$500 / $6K / $25K` |
| **Age 30** | `22 / 40 / 62` | `70 / 82 / 92` | `35 / 56 / 76` | `15 / 35 / 58` | `$2K / $45K / $220K` |
| **Age 45** | `28 / 48 / 72` | `58 / 72 / 84` | `42 / 64 / 84` | `25 / 50 / 74` | `$18K / $240K / $1.8M` |
| **Age 65** | `18 / 34 / 56` | `38 / 55 / 72` | `44 / 66 / 86` | `30 / 56 / 80` | `$40K / $650K / $4.5M` |
| **Death** | `10 / 26 / 50` | `0 / 0 / 12` | `44 / 66 / 86` | `28 / 55 / 80` | `$25K / $550K / $5.0M` |

#### Archetype Full-Lifespan Envelopes (`Age 0 -> Death`)

| Archetype | Lifespan (`p10/p50/p90`) | Peak Net Worth (`p10/p50/p90`) | Burnout Rate | Bankruptcy Rate | Max Rung (`p50`) |
| --- | --- | --- | ---: | ---: | :---: |
| **1. Grinder** | `58 / 69 / 79` | `$180K / $1.4M / $6.5M` | `55–75%` | `2–6%` | `L4–L5` |
| **2. Balanced** | `72 / 80 / 88` | `$80K / $650K / $3.2M` | `12–25%` | `1–4%` | `L3–L4` |
| **3. Hedonist / Slacker** | `66 / 75 / 84` | `$0 / $18K / $95K` | `< 5%` | `25–45%` | `L1–L2` |
| **4. Risk-Taking Founder** | `62 / 74 / 85` | `$5K / $2.8M / $45M` | `40–60%` | `20–38%` | Founder / `L3` |
| **5. Frugal Investor** | `74 / 82 / 90` | `$220K / $1.9M / $9.5M` | `5–15%` | `< 2%` | `L3` |
| **6. Disadvantaged Birth** | `54 / 66 / 77` | `$4K / $42K / $380K` | `25–40%` | `10–22%` | `L2–L3` |
| **7. Adversarial Exploit Bot** | `<= 98` (p90) | `< $150M` (p90) | `> 20%` | `N/A` | Sanity ceiling |

### 3.2 `tools/balance -mc` Harness & Top 10 Fixes
- Extend `tools/balance` with `-mc -seeds 200 -workers 8 -strict` implementing `BotPolicy` across all 7 personas, parallel seed fan-out (~4–8s for 1,400 lifetimes), per-decade `p10/p50/p90` telemetry, Wealth Gini, storylet histograms, and exported live simulation constants (zero formula drift).
- Top 10 fixes mapped into `v0.9.0`–`v0.14.0`: (1) Business hiring ramp, cash buffer & insolvency, (2) Adult ambient stress + `FocusRecover` performance trade-off, (3) Auto-downgrade lifestyle & arrears insolvency, (4) Engine-level cooldowns & opportunity/track exploit closure, (5) Wire Health/Stress `ModifierStack` + universal `ApplySoftCapGain`, (6) Duration-priced bonds & realistic equity vol, (7) CK3 3-tier stress breaks + coping traits + rare breakthroughs, (8) Age-18 coming-of-age bug fix + fast childhood montage, (9) Total-net-worth audits & late-game sinks, (10) Configurable Wave Storyteller Director + `OneShot` milestones + `worlddata.sqlite` v2 hazards.

---

## Part 4 — Locked Balance Decisions (User-Approved)

Binding for `v0.8.0`–`v0.16.0` implementation and `tools/balance -mc` CI envelopes:

1. **Stress & Workload Philosophy:** Realistic Career Tension — active career drives `Stress ~35–60`, CK3-style 3 stress-break thresholds (`55 / 78 / 95`) with lasting coping habits, and real career opportunity cost on `FocusRecover`.
2. **Economy & Wealth Pacing:** Grounded Macroeconomic Realism — top salaried `$1M–$4M`, disciplined investors `$2M–$10M`, businesses with hiring ramp, working-capital gate, and `20–35%` bankruptcy risk scaling to `$10M–$50M` (rare `$100M+` exits).
3. **Childhood-to-Adulthood Pacing (`0–17`):** Fast-Paced Formative Montage — Ages `0–5` covered in 1–2 concise temperament/family beats; Ages `6–17` deliver 8–10 non-repeating 3-way trade-off dilemmas (~2–3 minutes to Age 18).
4. **Failure Severity (Custom: Realistic, Slightly Softened):** Real mechanical consequences (auto-downgrade lifestyle -> arrears contract -> playable 3-year bankruptcy; tiered stress breaks & unpaid leave; real health/asset friction) paired with a slightly stronger RimWorld-style post-crisis adaptation damper and non-instant-death guardrails so setbacks sting authentically without cheap unavoidable game-overs.
5. **Storyteller Cadence (Custom: Configurable Wave Director):** Wave-paced Cassandra-style Storyteller Director (`2–3` non-repeating critical storylets + `1–2` opportunities/year default) exposed as a configurable pacing profile (`Calm / Balanced Wave / Intense`) in Launch Screen / Settings.
6. **Action Economy & Geographic Hazards:** Enforce command cooldowns and exploit guards inside `internal/sim` (full parity across TUI, bots, and future clients), and wire WHO (`IllnessRiskMult`), USGS (`SeismicHazard`), and UNODC (`CrimeRatePer100K`) hazards into mitigatable regional events (insurance, items, lifestyle, relocation).

---

## Sources

- Adams, Ernest, & Dormans, Joris. *Game Mechanics: Advanced Game Design*. New Riders / Pearson, ISBN 978-0321820273.
- Schreiber, Ian, & Romero, Brenda. *Game Balance*. CRC Press / Routledge, ISBN 978-1032034003.
- Schreiber, Ian. *Game Balance Concepts*: https://gamebalanceconcepts.wordpress.com/
- Holmgård, C., Green, M. C., Liapis, A., & Togelius, J. *"Automated Playtesting with Procedural Personas through MCTS with Evolved Heuristics"*, *IEEE Transactions on Games*: https://arxiv.org/abs/1802.06881
- Paradox Interactive. *Crusader Kings III* Dev Diary #31 (*"A Stressful Situation"*) & *Victoria 3* Dev Diaries: https://forum.paradoxplaza.com/forum/forums/victoria-3.1079/
- Sylvester, Tynan (GDC 2017). *"RimWorld: Contrarian, Ridiculous, and Impossible Game Design Methods"*: https://www.youtube.com/watch?v=VdqhHKjepiE
- Short, Emily. *"Storylets: You Want Them"* (2019): https://emshort.blog/2019/11/29/storylets-you-want-them/
