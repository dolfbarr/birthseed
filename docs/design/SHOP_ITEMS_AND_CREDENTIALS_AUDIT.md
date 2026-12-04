# Worldline Shop Catalog, Consumer Gear & Credentials Overhaul Specification (v0.10.5)

- **Target Path:** `docs/design/SHOP_ITEMS_AND_CREDENTIALS_AUDIT.md`
- **Target Release:** `v0.10.5` (Sizing: `S/M`, ~12–16 files; depends on `v0.10.0` Actions Hub, `v0.10.2` Stress/Relief Balance Pass, and `v0.10.4` TUI Craft Pass)
- **Downstream Roadmap Hooks:** `v0.11.0` (WHO Health Regimes & Insurance Copays), `v0.11.2` (Hobbies & Hobby Gear), `v0.13.3` (Term Life Insurance), `v0.15.1` (Consumer Credit, Installments, `drivers_license` Gate & Age-12+ Youth Shop), `v0.15.2` (Condition Wear, Repairs, Direct Trade-In & Idle Leasing), `v0.19.2` (186-Country 11-Tier Licensing Reciprocity)
- **Codebase Baseline Audited:** `SimVersion = "0.9.0"` (`packs/modern-2026/items.yaml`, `packs/packcheck.go`, `packs/packcheck_test.go`, `internal/kernel/entity.go`, `internal/domain/modern/{components,career_experience,education_v08}.go`, `internal/sim/{commands_modern,commands_career_v08,queries,bootstrap}.go`, `internal/systems/{career,household,macro}/system.go`, `internal/tui/{items_view,views,model,palette}.go`)
- **Counterpart Specifications Reconciled:**
  - `docs/design/STRESS_RELIEF_AND_JOY_SPEC.md` (strict `BufferMult >= 0.65` [`<= 35%` attenuation], `MaxMonthlyPassiveMainEffect <= 1.00/mo`, `item_stress_cap = -5.0`)
  - `docs/design/HEALTH_HABITS_HOBBIES_SPEC.md` (`v0.11.0` `HealthcareRegime` & `health_plan_plus` wiring; `v0.11.2` hobby gear)
  - `docs/design/HOUSING_CREDIT_MACRO_SPEC.md` (`v0.15.1`–`v0.15.2` consumer credit, slot exclusivity, Youth Shop, asset wear/trade-in — Section 2.2 baseline catalog superseded by this spec's pricing model and functional-utility design)
  - `docs/design/GLOBAL_186_EDU_CONSCRIPTION_SPEC.md` (`v0.19.2` 11-tier licensing reciprocity matrix)
  - `docs/design/V010_ACTIONS_HUB_CONFIG_SPEC.md` (`[/]` 8-category Actions Hub & structured `ActionBlockedError` badges)
- **Hard Invariants:** Zero kernel rewrites (additive `omitempty` fields on `kernel.ItemDef` only); 100% bit-exact determinism (`TestDeterminism -count=5`); strict Stock-Flow Consistency (`VerifyConservation() == nil`); two-phase `Plan == Execute` parity; `v0.9.0` save & test ID compatibility; bilingual `en`/`ru` `packcheck` parity.

---

## 1. Live Codebase Audit & Complete Item-by-Item Verdict (`v0.9.0`)

### 1.1 Ten Structural Engine Defects Verified in Live Code

An exhaustive audit of `packs/modern-2026/items.yaml` and all callers across `internal/` confirms that the `v0.1` item subsystem is largely un-wired placeholder code with severe economic, UX, and anti-exploit flaws:

| # | Defect | Exact File & Line Citation | Observed Failure Mode |
| ---: | :--- | :--- | :--- |
| 1 | **100% Dead `depreciation_per_month`** | `internal/kernel/entity.go:44`; `internal/sim/commands_modern.go:894`; `internal/sim/bootstrap.go:1080` | `DepreciationPerMonth` is parsed from YAML but never copied to `ItemComponent` or evaluated anywhere. A 30-year-old `used_laptop` or `commuter_car` resells at static `PurchasePrice * Liquidity` (`55%`/`70%`) forever. |
| 2 | **Permanent `actor.Tags` Leak on `CmdSellItem`** | `internal/sim/commands_modern.go:825-829, 918-935` | `buyItemHandler.Execute` writes `actor.Tags[t] = true` for non-jurisdictional items, but `sellItemHandler.Execute` only strips `ws.Modifiers` and sets `ent.Alive = false`. Selling an item leaves `remote_ready`, `vehicle`, `insured`, `status`, and `grid_resilient` permanently stuck on `actor.Tags`. |
| 3 | **Unpaid Upkeep Free-Rider Exploit** | `internal/systems/household/system.go:664-674` | `payMonthlyUpkeep` ignores the error from `_ = ws.Ledger.PayWithAutoFX(..., "item:upkeep")`. A `$0`-cash actor retains permanent `health_plan_plus` (`+8 Health`), `exec_coaching` (`+8 Rep`, `+3 Edu`), `commuter_car`, and `luxury_watch` benefits for free with zero cancellation or arrears. |
| 4 | **Non-Cancellable Lifetime Upkeep Trap (`exec_coaching`)** | `packs/modern-2026/items.yaml:53-60`; `internal/sim/commands_modern.go:891-893` | `exec_coaching` has `upkeep_per_month: 15000` (`$150/mo`) and `liquidity: 0.0`. `sellItemHandler.Plan` rejects `ic.Liquidity <= 0`, trapping the actor in a mandatory `$150/mo` charge until death with no cancel command. |
| 5 | **Raw `BasePrice * fx` Pricing (Zero CPI, Zero VAT/Import, Zero PPP)** | `internal/sim/commands_modern.go:664-671`; `internal/sim/queries.go:1222-1237` | Every item multiplies 2026 USD `BasePrice` by raw `FXRates[ccy]`, ignoring `CPIIndex` inflation, consumer VAT/import duties on traded hardware, and local PPP on domestic exams/services. In Lagos (`$290/mo` median wage), a domestic `teaching_license` costs `$750` (2.6x gross salary) and `health_plan_plus` costs `$1,200 + $350/mo`. |
| 6 | **6 of 8 Non-License Tags & All Stress Modifiers Are Dead Code** | `internal/sim/queries.go`, `internal/systems/*` (`Modifiers.EvalValue` audit) | Zero production readers exist for `remote_ready`, `pro_gear`, `vehicle`, `insured`, `status`, or `grid_resilient`. `core:stat:stress` has **0** `Modifiers.EvalValue` call sites across `internal/` (`commuter_car -4` and `solar_backup -6` do nothing). `core:stat:health` has only **1** call site (`atpl_pilot_license` medical check, `commands_career_v08.go:101`). |
| 7 | **Magic Stat Inflation Bypassing `SoftCapFor(Intellect)`** | `packs/modern-2026/items.yaml:10-28, 66-72, 97-100, 145-151`; `internal/sim/queries.go:477` | Buying `used_laptop` (`+3`), `workstation_pro` (`+8`), `cyber_cert` (`+6`), `cfa_charter` (`+6`), and `exec_coaching` (`+3`) injects up to `+26` permanent `core:stat:education` directly onto `ModifierStack`, bypassing innate `SoftCapFor(Intellect)`. |
| 8 | **Engine vs. UI Duplicate-Purchase Mismatch & Zero Age Gate** | `internal/sim/commands_career_v08.go:84-97`; `internal/sim/commands_modern.go:643-660` | `evaluateItemEligibility` blocks duplicates only when `def.Category == "credential"`. Non-credentials (`gear`, `transport`, `utility`, `luxury`) can be bought repeatedly via raw command to stack modifiers, and `buyItemHandler.Plan` enforces no `AgeYears` minimum. |
| 9 | **Over-Broad `OR`-Pathway Bloating Non-Domain Credentials** | `internal/sim/commands_career_v08.go:176-226`; `packs/modern-2026/items.yaml:59-64, 92-95` | `cyber_cert` includes `required_min_edu: 48` as an `OR` bypass, making a tech cert purchasable by every doctor, lawyer, and teacher for `+6 Edu`. `exec_coaching` includes `required_majors: [economics_finance, business_management]` as an `OR` bypass, letting unemployed 21-year-old graduates buy executive coaching. |
| 10 | **Conflated Single-Surface `"Shop Catalog"`** | `internal/tui/items_view.go:142-221`; `internal/sim/queries.go:1178-1262` | All 18 entries—including 9 statutory government board licenses, 1 health policy, 1 coaching retainer, and 6 retail goods—are dumped into one flat list labeled `"Shop Catalog"`. An 18-year-old CS undergrad sees 11 locked/irrelevant licensing & coaching rows beside laptops and watches. |

> **Critical Engine Constraint Verified (`internal/systems/career/system.go:235-240`):** `modern:stat:efficiency` directly multiplies `career.MonthlySalary` (`grossSalary = MulDiv(career.MonthlySalary, effBps, 10_000)`). Consumer hardware **must never** attach positive `ModAdd` values to `modern:stat:efficiency`, or a `$380` laptop would grant a `$200K` executive an arbitrary permanent salary raise. Hardware productivity bonuses must route through study rate (`ApplySoftCapGain`), `career.Performance` drift, freelancing yield, research odds, and commute bandwidth instead.

---

### 1.2 Exhaustive Item-by-Item Audit of All 18 Current `packs/modern-2026/items.yaml` Entries

*Note on exact live YAML IDs:* The live pack uses `workstation_pro` (conceptual workstation) and `commuter_car` (conceptual city car). All 18 live IDs are audited below and preserved for `v0.9.0` save and test compatibility.

| # | Live Item ID (`items.yaml`) | Current Price / Upkeep / Liq | Current Tags & Modifiers | Live Wiring Status (`v0.9.0`) | Exact Diagnosis of Bugs / Anachronisms | Verdict (`v0.10.5`) |
| ---: | :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | `used_laptop` | `$450` / `$0` / `0.55` | `remote_ready`; `Edu +3` | `Edu +3` live; `remote_ready` **DEAD**; `depr 0.02` **DEAD**; hardcoded in `model.go:1298`, `palette.go:290` | Buying a `$450` laptop grants permanent `+3 Education` bypassing intelligence soft cap; `remote_ready` does nothing; no slot cap vs `workstation_pro`; no age floor; no depreciation or VAT. | **Rework** -> Surface 1 (`Tech & Home Office`, `Slot: computer`, `global_hardware`, `$380`). Remove `+3 Edu`; wire `remote_ready` + `+6%` study rate + freelancing/`coding` hobby enabler. |
| 2 | `workstation_pro` | `$2,800` / `$25/mo` / `0.65` | `remote_ready`, `pro_gear`; `Edu +8`, `Rep +4` | `Edu +8`, `Rep +4` live; both tags **DEAD**; `depr 0.025` **DEAD** | Severe magic stat injection (`+8 Edu`, `+4 Rep` from a desktop PC); stacks with `used_laptop` for `+11 Edu`; `$25/mo` flat USD upkeep ignores local electricity/service costs. | **Rework** -> Surface 1 (`Tech & Home Office`, `Slot: computer`, `global_hardware`, `$2,600`, `$15/mo` local upkeep). Remove `+8 Edu`/`+4 Rep`; wire `+12%` study rate, `+0.6/mo` knowledge-role Perf, `+20%` freelance yield, `+5%` paper/patent odds. |
| 3 | `commuter_car` | `$16,000` / `$280/mo` / `0.70` | `vehicle`; `Stress -4` | **100% DEAD** (`vehicle` & `Stress -4` never read; `depr 0.015` dead) | Zero mechanical effect for `$16K + $280/mo`; raw `-4 Stress` would be unrealistic in transit hubs (Tokyo/Singapore) and risks stress-loop exploits; no `drivers_license` (`v0.15.1`) or age gate; `$280/mo` flat USD upkeep bankrupts Lagos workers. | **Rework** -> Surface 1 (`Mobility & Vehicles`, `Slot: transport`, `global_hardware`, `$17,500`, `$240/mo` blended upkeep). Remove static `-4 Stress`; wire `-4 BW` onsite commute (`-2 BW` dense transit hubs), `-1.5` onsite commute ambient stress, gig-driving hook (`v0.10.2`), `-0.15` injury safety (`v0.11.0`). |
| 4 | `health_plan_plus` | `$1,200` / `$350/mo` / `0.25` | `insured`; `Health +8` | Nearly **DEAD** (`insured` 0 readers; `Health +8` read only by `atpl_pilot_license` gate) | Health insurance modeled as a `$1,200` retail good resellable for `$300`; unpaid `$350/mo` silently retains `+8 Health`; ignores `HealthcareRegime` (universal EU/JPN/SGP vs US mixed vs NGA HMO) and PPP. | **Move & Rework** -> Surface 3 (`Recurring Plans & Policies`, `Slot: health_plan`, `local_ppp`, `$0` upfront, `$380/mo` US base x `HealthcareRegime` mult, cancellable, 2m auto-lapse). Remove `+8 Health`; wire `-70%` medical storylet bills (`v0.10.5`) and `v0.11.0` copay/leave subsidies. |
| 5 | `exec_coaching` | `$4,500` / `$150/mo` / `0.00` | `leadership`; `Rep +8`, `Edu +3` | `leadership` **WIRED** (`career_experience.go:82`, `+12%` mgmt interview); `Rep +8`, `Edu +3` live | Misclassified as `"credential"`; `$4,500` upfront + **non-cancellable `$150/mo` lifetime tax** (`liquidity: 0` blocks sell); `required_majors` OR-gate lets unemployed 21yo Econ grads enroll; unpaid upkeep never cancels. | **Move & Rework** -> Surface 3 (`Recurring Plans & Policies`, `Slot: coaching`, `local_ppp`, `$0` upfront, `$650/mo` US base, cancellable, 2m auto-lapse). Gate strictly to `Rung >= 4` OR (`Branch == management && Rung >= 3`) OR (`Business HC >= 3`). Remove `+3 Edu`; `+4 Rep` + `+10%` mgmt odds + `+0.5/mo` mgmt Perf while active. |
| 6 | `luxury_watch` | `$12,000` / `$50/mo` / `0.80` | `status`; `Rep +8` | `Rep +8` live; `status` **DEAD**; `depr 0.002` **DEAD** | Unconditional `+8 Rep` equals an MBA/medical license regardless of context; `$50/mo` (`$600/yr`) overcharges real mechanical watch servicing+insurance (`~$25/mo`); dead `status` tag. | **Rework** -> Surface 1 (`Personal & Luxury`, `Slot: luxury_watch`, `global_hardware`, `$11,500`, `$25/mo` upkeep, `0.78` liq). Tone raw Rep to `+4`; wire `status` tag (`+4%` networking/venture pitch/affluent dating odds) + inflation-resilient store of value. |
| 7 | `cyber_cert` | `$900` / `$0` / `0.00` | `certified_tech`, `remote_ready`; `Edu +6` | `certified_tech` **WIRED** (`career_experience.go:79`, `+10%` tech IC); `Edu +6` live; `remote_ready` **DEAD** | Overpriced ~2.5x vs 2025–2026 associate/security exams (`$150–$439`); bizarrely grants `remote_ready` without hardware; `required_min_edu: 48` OR-bypass lets doctors/lawyers farm `+6 Edu` in Retail Shop. | **Move & Rework** -> Surface 2 (`Industry Certifications`, `exam_fee`, `global` scope, **`$350`**). Remove `remote_ready`, `+6 Edu` mod, and `required_min_edu: 48` loophole. Gate strictly to `cs_ict`/`elec_energy_eng` majors, `tech`/`defense` workers, or `coding` hobby `>= 40`. Keep `+10%` `tech`/`defense` IC odds + one-shot soft-capped `+2` base Edu + `+2 Rep`. |
| 8 | `solar_backup` | `$1,800` / `$30/mo` / `0.45` | `grid_resilient`; `Stress -6` | **100% DEAD** (`grid_resilient` & `Stress -6` never read; `depr 0.008` dead) | Universal `-6 Stress` makes no sense in Zurich/Tokyo/Singapore (99.99% grid uptime); `$30/mo` upkeep overcharges solar inverter maintenance (`~$10/mo`, battery aging belongs in depreciation). | **Rework** -> Surface 1 (`Home & Appliances`, `Slot: utility`, `global_hardware`, `$1,800`, `$10/mo` local upkeep). Remove static `-6 Stress`; activate `-2.5` ambient stress & outage-shielding strictly in high-outage grids (`Stability < 62 || GDPPerCapitaUSD < 10_000`) or during `v0.16.0` Energy Shocks / `v0.17.1` blackouts (`-5%..-12%` utility living cost globally). |
| 9 | `medical_board_license` | `$1,800` / `$0` / `0.00` | `licensed_md`; `Rep +6` | **WIRED** (`careers.yaml:352-418`, 5 roles; `packcheck.go`) | Mixed into Retail Shop next to cars/watches; raw FX charges `$1,800` in Nigeria (vs real MDCN ~`$430`) while underpricing US USMLE Steps 1–3 (`$2,345` + state fees). | **Move & Reprice** -> Surface 2 (`Statutory Board Licenses`, `exam_fee`, `domestic` scope, `$2,200` US base -> PPP-scaled `$720` NGA / `€1,765` DEU / `$2,725` NYC; `+5 Rep`). |
| 10 | `bar_exam_license` | `$1,500` / `$0` / `0.00` | `bar_admitted`; `Rep +6` | **WIRED** (`careers.yaml:568-634`, 5 roles; `DirectLLB` works in `education_v08.go:349`) | Mixed into Retail Shop; raw FX overcharges developing jurisdictions vs domestic bar fees. | **Move & Reprice** -> Surface 2 (`Statutory Board Licenses`, `exam_fee`, `domestic` scope, `$1,350` US base; `+5 Rep`). |
| 11 | `cfa_charter` | `$2,200` / `$0` / `0.00` | `finance_certified`; `Edu +6`, `Rep +6` | **WIRED** (`career_experience.go:85`, `+12%` finance interview) | Mixed into Retail Shop; locale conflates CFA and CPA (`locale/en.yaml:952`); underpriced vs 2026 CFA Institute 3-level fees (`$3,520` early / `$4,570` std); grants permanent magic `+6 Edu`. | **Move & Rework** -> Surface 2 (`Industry Certifications`, `exam_fee`, `global` scope, `$3,400`, `ExamBaseOdds: 0.52`). Rename cleanly to `"CFA Investment Charter"` (split out `cpa_charter`). Remove `+6 Edu` mod; grant one-shot soft-capped `+3` base Edu + `+5 Rep` + `+12%` finance odds. |
| 12 | `pe_engineering_license` | `$1,200` / `$0` / `0.00` | `licensed_engineer`; `Rep +5` | **WIRED** (`careers.yaml:954`, `career_experience.go:88`, `education_v08.go:297` Meister parity) | Mixed into Retail Shop; slightly overpriced for US NCEES FE+PE (`~$850` total) and severely overpriced via raw FX in emerging markets. | **Move & Reprice** -> Surface 2 (`Statutory Board Licenses`, `exam_fee`, `domestic` scope, `$950` US base; `+4 Rep`; preserves German *Meister* parity). |
| 13 | `allied_health_license` | `$1,100` / `$0` / `0.00` | `allied_health_licensed`; `Rep +5` | **WIRED** (`careers.yaml:435, 451`, 2 roles; `packcheck_test.go:49`) | Mixed into Retail Shop; nearly 2x overpriced vs 2026 NCLEX-RN (`$200`)/NAPLEX (`$620`)/INBDE (`$860`) composite (`~$600` US base); raw FX punishes developing markets. | **Move & Reprice** -> Surface 2 (`Statutory Board Licenses`, `exam_fee`, `domestic` scope, `$600` US base; `+4 Rep`). |
| 14 | `architect_license` | `$1,400` / `$0` / `0.00` | `licensed_architect`; `Rep +6` | **WIRED** (`careers.yaml:988, 1005`, 2 roles; `packcheck_test.go:49`) | Mixed into Retail Shop; US NCARB ARE 5.0 is `$1,542` (6 x `$257`) + `$105` record (`$1,647`), while developing countries overpay via raw FX. | **Move & Reprice** -> Surface 2 (`Statutory Board Licenses`, `exam_fee`, `domestic` scope, `$1,600` US base; `+5 Rep`). |
| 15 | `clinical_psych_license` | `$1,300` / `$0` / `0.00` | `clinical_psych_licensed`; `Rep +5` | **WIRED** (`careers.yaml:467`, 1 role; `packcheck_test.go:49`) | Mixed into Retail Shop; overpriced vs US EPPP Part 1 (`$687.50` + `~$200` state filing = `~$900`); raw FX breaks non-OECD pricing. | **Move & Reprice** -> Surface 2 (`Statutory Board Licenses`, `exam_fee`, `domestic` scope, `$900` US base; `+4 Rep`). |
| 16 | `teaching_license` | `$750` / `$0` / `0.00` | `teaching_licensed`; `Rep +4` | **WIRED** (`careers.yaml:1120-1155`, 3 roles; `packcheck_test.go:50`) | Mixed into Retail Shop; **2x overpriced** vs US Praxis Core (`$150`) + Subject (`$130–$209`) = `~$380`; raw FX makes Lagos teaching cert cost 2.6 months of gross salary. | **Move & Reprice** -> Surface 2 (`Statutory Board Licenses`, `exam_fee`, `domestic` scope, `$380` US base; `+3 Rep`). |
| 17 | `vet_board_license` | `$1,300` / `$0` / `0.00` | `vet_licensed`; `Rep +5` | **WIRED** (`careers.yaml:484, 500`, 2 roles; `packcheck_test.go:50`) | Mixed into Retail Shop; overpriced vs 2025–2026 NAVLE (`$800–$825` + `$55` ICVA = `~$900`); raw FX breaks non-OECD pricing. | **Move & Reprice** -> Surface 2 (`Statutory Board Licenses`, `exam_fee`, `domestic` scope, `$900` US base; `+4 Rep`). |
| 18 | `atpl_pilot_license` | `$3,800` / `$0` / `0.00` | `atpl_pilot`; `Rep +6`, `RequiredMinHealth: 65` | **WIRED** (`careers.yaml:1205-1238`, 3 roles; `packcheck_test.go:57`; hardcoded `CongLame` check `commands_career_v08.go:110`) | Mixed into Retail Shop; raw FX overprices developing-market flight boards while slightly underpricing FAA ATP-CTP + checkride (`$4,000–$5,500`); hardcoded `CongLame` check should be data-driven (`blocks_mobility_impaired: true`). | **Move & Reprice** -> Surface 2 (`Statutory Board Licenses`, `exam_fee`, `domestic` scope, `$4,200` US base; preserve `RequiredMinHealth: 65`; add `blocks_mobility_impaired: true`; `+5 Rep`). |

**Audit Summary:** `0` items Kept unmodified, `0` legacy IDs Removed (100% save/test compatibility), `5` Consumer Durables Reworked in-place (`Surface 1`), `11` Licenses & Industry Certs Moved to `Surface 2` and Repriced/Rebalanced, `2` Recurring Services (`health_plan_plus`, `exec_coaching`) Moved to `Surface 3` as cancellable monthly policies.

---

## 2. Clean Architectural Separation — Three Distinct Gameplay & UI Surfaces

Replacing the flat 18-row `"Shop Catalog"` with three semantically pure surfaces eliminates non-domain clutter, separates one-time physical asset ownership from career credentials and recurring subscriptions, and introduces zero new top-level tabs (`VISUAL_GUIDELINES.md`, `80×24` safe, bilingual `en`/`ru`):

```mermaid
flowchart TD
    ItemsYAML["packs/modern-2026/items.yaml (Unified Data Source)"] --> S1["Surface 1: Consumer Store ([5] Items -> Store)"]
    ItemsYAML --> S2["Surface 2: Licensing & Certifications ([2] Career -> [L] & [/] Hub)"]
    ItemsYAML --> S3["Surface 3: Recurring Plans & Policies ([5] Items -> [P] & [/] Hub)"]
    S1 --> Own["Owned Gear & Homes (Slot Exclusivity, Depreciation, Sell/Trade-In)"]
    S2 --> Lic["Statutory Board Licenses (Jurisdiction-Scoped, Reciprocity)"]
    S2 --> Cert["Industry Certifications (Domain-Filtered by Default, [A] All Roadmap)"]
    S3 --> Pol["Cancellable Monthly Subscriptions (2m Auto-Lapse, Zero Upfront Traps)"]
```

### 2.1 Surface 1: Consumer Store (`[2] Career & Money -> [5] Items -> Store` & `[/]` Hub `housing_credit`)

- **Scope:** Strictly physical durable goods (`Surface: "store"`). Zero exams, zero board licenses, zero health insurance policies, and zero coaching retainers appear here.
- **Left Pane (`Your Owned Assets`):**
  1. **Owned Durable Gear:** Grouped concisely with `[Slot]` badge, real depreciated resale value, monthly upkeep (if `> 0`), active functional utility summary (e.g., `Remote-ready · +12% Study · +20% Freelance`), and `[S: Sell Owned]`.
  2. **Active Plans & Policies Strip (compact summary):** Shows active count & monthly total (e.g., `Plans: Private Health (€104/mo) · [P: Manage]`) without consuming full store space.
  3. **Homes & Real Estate:** Preserves `★ Home` / `Rented Out` rows, `[R: Toggle Home Rent]`, and `v0.10.0` on-demand mortgage trigger.
- **Right Pane (`Consumer Store` with Aisle Filter `[Tab]` / clickable pills):**
  1. **`tech_office` (`Tech & Office` / `Техника и офис`):** `used_laptop`, `home_pc`, `workstation_pro`, `ergonomic_desk`, `smartphone_mid` *(+ `budget_phone`, `flagship_phone` in `v0.15.1`)*.
  2. **`mobility` (`Mobility & Vehicles` / `Транспорт`):** `city_bicycle`, `used_economy_car`, `commuter_car`, `ev_crossover` *(+ `e_scooter`, `luxury_suv`, Auto Loans & `drivers_license` hard gate in `v0.15.1`)*.
  3. **`home_appliances` (`Home & Appliances` / `Дом и быт`):** `kitchen_appliance_set`, `solar_backup`, `smart_hvac_kit`.
  4. **`personal_luxury` (`Personal & Luxury` / `Стиль и статус`):** `tailored_wardrobe`, `luxury_watch`, `collector_art_piece`.
  5. **`hobby_fitness` (`Hobby & Fitness` / `Хобби и спорт` — activates `v0.11.2`):** Reserved aisle for `athletic_training_kit`, `studio_instrument_kit`, `robotics_maker_kit` (hidden until `v0.11.2` `hobbies.System` ships so zero dead items appear in `v0.10.5`).
  6. **`youth_shop` (`Youth Pocket-Money` / `Подросткам 12+` — activates `v0.15.1`):** Unlocks `TabItems` at Age `12–17` showing only `MinAge <= pc.AgeYears` items (`study_bundle`, `sports_gear`, `music_art_kit`, `game_console`, `budget_phone`, `city_bicycle`, `used_laptop`) with all credit/installment options hard-locked `< 18`.
- **Slot Exclusivity Rule (`v0.10.5`, upgraded to `CmdTradeInItem` in `v0.15.2`):** Buying a second item in an occupied single-occupancy `Slot` (`computer`, `phone`, `transport`, `utility`, `furniture`, `appliance`, `wardrobe`, `luxury_watch`) returns a structured `*ActionBlockedError{Status: ActionStatusCompleted}` explaining `"Sell current item in this slot first (or upgrade via Trade-In in v0.15.2)"` — closing the raw-command stacking exploit and establishing clean slot parity for `v0.15.2`.

### 2.2 Surface 2: Professional Licensing & Certifications (`[2] Career -> [L: Licenses & Certs]` & `[/]` Hub `education` / `career`)

- **Entry Points:**
  1. Dedicated button **`[L: Licenses & Certs]`** (`[L: Лицензии]`) in `[2] Career` action bar (`internal/tui/views.go:389-401`) opening a clean `RenderCredentialsModal` (Layer 1 modal compatible with `v0.10.0` Modal Minimize Dock).
  2. Registered inside `[/]` Actions Hub under Category `education` (`Education & Skills`) and Category `career` (`Career & Hustles`) via `queries_actions.go`.
  3. **Mandatory Hotkey Conflict Guard (`internal/tui/model.go:569`):** Live code intercepts `case "l":` globally to call `m.ToggleLang()` (and omits `return m, nil`). `v0.10.5` MUST mirror the exact `v0.8.0` `case "v"` tab-scoped pattern (`model.go:571-574`):
     ```go
     case "l":
         if m.normalizedView() == viewCareerMoney && m.ActiveTab == TabCareer && hud.AgeYears >= 18 {
             return m.handleJobsKey("l")
         }
         m.ToggleLang()
         return m, nil
     ```
     Language toggle remains one click away via the top-right `[EN]/[RU]` HUD pill, `[F2]` Settings, `[/]` Actions Hub, and `[L]` on every other tab.
- **Two Structured Sections Inside Surface 2:**
  1. **Statutory Board Licenses (`credential_license`):** All 9 jurisdiction-scoped national board licenses (`medical_board_license`, `bar_exam_license`, `pe_engineering_license`, `allied_health_license`, `architect_license`, `clinical_psych_license`, `teaching_license`, `vet_board_license`, `atpl_pilot_license`) plus civic permits (`drivers_license` from `v0.10.1`). Each row shows live `ComputeOdds` pass probability, domestic `exam_fee` price, jurisdiction status badge (`[Valid: DEU]` / `[Recert in USA: 35%]` -> `v0.19.2` reciprocity badge `[EU Auto 0%]` / `[USMLE 50%]`), and retake cooldown (`3m`).
  2. **Industry Certifications (`credential_cert`):** Optional career-accelerating certifications (`cyber_cert`, `cfa_charter`, `cpa_charter`, `pmp_cert`, `trade_master_cert`, `clinical_specialty_cert`).
- **Default Relevance Filtering (`ShowAllRoadmap = false` default, `[A: Show All Paths]` toggle):**
  - By default, `QueryCredentials(lang, false)` returns **only** credentials matching at least one relevance predicate:
    1. Already owned (active, or flagged `NeedsRecert` after emigration);
    2. Currently eligible (`elig.Eligible == true`);
    3. Domain-relevant to the player's **enrolled/earned `MajorID`** (`slices.Contains(def.RequiredMajors, deg.MajorID)`) OR **active/historical `SectorID`/`TrackID`** (`slices.Contains(def.RequiredSectors, sec)`).
  - Result: A Medicine student sees `Medical Board License` (upcoming prerequisite indicator) and later `Clinical Sub-Specialty Fellowship`; a CS student sees `Cloud & Cybersecurity Certification`; a Finance student sees `CFA Investment Charter` and `CPA / Chartered Accountant`; a Retail worker sees zero unrelated board clutter. Toggling **`[A: All Career Paths]`** displays the full 15-credential directory grouped by sector so players can plan future pivots transparently.
- **Remove Legacy `TabCareer` `case "b"` Laptop Shortcut:** Retires the hidden hardcoded `used_laptop` buy shortcut on `TabCareer` (`model.go:1296-1309`), routing gear purchases cleanly through `[5] Items -> Store` and `[/]` Actions Hub.

### 2.3 Surface 3: Recurring Plans & Policies (`[5] Items -> [P: Plans & Policies]` & `[/]` Hub `wellness` / `housing_credit` / `world_civic`)

- **Scope:** Cancellable monthly contracts (`Surface: "subscription"`, `Liquidity: 0.0`, `BasePrice: 0` upfront signup fee; enrollment charges exactly `1` month of live `UpkeepLocal` via `PayWithAutoFX` and activates ongoing coverage).
- **Clean Lifecycle (`CmdEnrollSubscription` / `CmdCancelSubscription` — with `CmdBuyItem` / `CmdSellItem` compatibility shims):**
  - **Enrolling:** Transfers 1st month's premium (`Actor -> Country.HouseholdPoolID`, `"subscription:enroll"`), spawns `KindItem` entity with `SubscriptionActive: true`, `UpkeepMonthly: monthlyLocal`, and attaches active tags/modifiers.
  - **Monthly Renewal (`household/system.go:payMonthlyUpkeep`):** Recomputes CPI/PPP-indexed monthly premium (`ComputeItemPricing`) each tick and attempts `PayWithAutoFX(..., "subscription:premium")`.
    - **First missed month (`MissedUpkeepMonths == 1`):** Logs a non-blocking Chronicle warning (`modern.chron.policy_grace`) and suspends non-critical bonuses for that tick.
    - **Second consecutive missed month (`MissedUpkeepMonths >= 2`):** **Auto-lapses** policy (`SubscriptionActive = false`, `ent.Alive = false`, removes `RelOwns`, strips `ws.Modifiers`, recomputes `actor.Tags`), emitting `modern.chron.policy_lapsed`. Permanently closes the unpaid-upkeep exploit!
  - **Voluntary Cancellation (`CmdCancelSubscription`, or `CmdSellItem` targeting a subscription):** Immediately terminates policy with `$0` resale value, strips modifiers and tags cleanly, and records Chronicle notice (`modern.chron.policy_canceled`). Permanently fixes the `exec_coaching` non-cancellable lifetime trap!
- **Portfolio Hosted in Surface 3:**
  1. **`health_plan_plus`** (`Private Health Insurance` — `v0.10.5` -> `v0.11.0` `HealthcareRegime` copays/leave).
  2. **`basic_health_plan`** (`Basic Catastrophic Health Plan` — visible in `mixed_employer` and `out_of_pocket` regimes only; omitted in `universal` countries where public care already covers baseline!).
  3. **`exec_coaching`** (`Executive Coaching Retainer` — `Rung >= 4` / `BranchManagement Rung >= 3` / `Business Owner HC >= 3`).
  4. **`tax_legal_retainer`** (`Tax & Legal Counsel Retainer` — `v0.10.2` hook: automated background handling of routine high-capital tax audits; `v0.16.1` Family Office tier).
  5. **`renter_home_insurance`** (`Home & Contents Insurance` — protects against property/theft/disaster events in `v0.15.1`/`v0.15.2`/`v0.17.1`).
  6. **`term_life_policy`** (`Term Life Insurance` — `v0.13.3` hook: Age `18–64`, pays lump-sum `60x` monthly local median wage to heirs upon premature death `< 65`).

---

## 3. Empirical Pricing Engine & Redesigned 2026 Catalog Blueprint

### 3.1 Three-Tier Empirical Pricing Engine (`global_hardware` vs. `local_ppp` vs. `exam_fee`)

Grounded in the **World Bank International Comparison Program (ICP)** Price Level Index divergence between traded machinery/electronics and non-traded services (Balassa-Samuelson effect; [World Bank ICP](https://www.worldbank.org/en/programs/icp)) and **OECD VAT/consumption tax spreads** (`17%–27%` EU/OECD VAT, `7.5%–18%` emerging-market VAT + import/logistics markups; [OECD Consumption Taxes](https://www.oecd.org/en/topics/consumption-taxes.html)):

Let:
- `USCPIIndex` = `usaCC.CPIIndex` (global USD real-to-nominal deflator, `1.0` in 2026; fallback `1.0` if USA absent).
- `FX` = `ws.Ledger.FXRates[cc.Currency]` (`1.0` for USD; automatically tracks bilateral inflation differentials and currency redenomination in `internal/systems/macro/system.go:113-145`).
- `WageRatioUSD` = `clamp((ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, redenom) / max(FX, 0.01)) / (600_000 * USCPIIndex), 0.08, 1.45)`.
- `PPPScale(city, cc)` = `clamp(0.65 * WageRatioUSD + 0.35 * clamp(city.CostOfLivingMult, 0.30, 1.80), 0.12, 1.40)`.

| `PricingModel` | Scope / Applicability | Deterministic Nominal Local Price Formula | Upkeep Pricing Formula | Empirical Rationale |
| :--- | :--- | :--- | :--- | :--- |
| **`global_hardware`** | Electronics, vehicles, solar kits, appliances, furniture, luxury goods, hobby gear | `round(BasePrice * USCPIIndex * FX * HardwareImportMult(cc, slot) * TariffShockMult(cc))` | **Vehicles (`transport`):** `round(Upkeep * USCPIIndex * FX * (0.50 * PPPScale + 0.50 * HardwareImportMult))` *(global fuel/parts + local labor/ins)*<br>**Other hardware:** `round(Upkeep * USCPIIndex * FX * PPPScale)` | Traded hardware converges globally in USD and carries *higher* local prices in VAT/tariff regimes (a laptop costs `~$410–$470` in NYC, Berlin, Tokyo, and Lagos—never `$40` in Lagos). |
| **`local_ppp`** | Subscriptions, health plans, coaching retainers, legal/tax retainers, contents/life insurance | `round(BasePrice * USCPIIndex * FX * PPPScale * RegimeMult)` *(for subscriptions, `BasePrice == 0` and 1st month `UpkeepLocal` is billed upfront)* | `round(Upkeep * USCPIIndex * FX * PPPScale * RegimeMult)` | Labor-intensive domestic services scale with local wages and healthcare/service regimes (Balassa-Samuelson effect). |
| **`exam_fee`** | Statutory board licenses (`ExamFeeScope: "domestic"`) & international certs (`ExamFeeScope: "global"`) | **Domestic (`JurisdictionScoped` or `domestic`):** `round(BasePrice * USCPIIndex * FX * (0.85 * PPPScale + 0.15))`<br>**Global (`global`):** `round(BasePrice * USCPIIndex * FX * (0.85 + 0.15 * PPPScale))`<br>*(Cross-border recert applies `RecertFeeMult`: `0.35` in `v0.10.5`, upgraded to 11-tier `0.00..0.50` in `v0.19.2`)* | `$0` (one-time exam attempt; retake cooldown `3m` on failure) | Domestic state boards (MDCN, state bars, Praxis, HWK *Meister*) scale tightly with local admin costs (`0.25x–1.34x`), whereas global testing bodies (CFA Institute, PMI, global cloud/security exams) bill in USD worldwide (`0.87x–1.06x`). |

#### Country Hardware Import/VAT Multipliers (`HardwareImportMult`)
- **Core-6 exact anchors** (extended deterministically across all 186 countries via region + GDP/tariff profile in `internal/domain/modern/pricing.go`):
  - `USA`: `1.08` (avg state/local sales tax).
  - `DEU`: `1.19` (19% standard *Mehrwertsteuer*).
  - `JPN`: `1.10` (10% consumption tax).
  - `SGP`: `1.09` (9% GST) for general hardware; **`2.40`** for motor vehicles (`vehicle`-tagged `transport` items, reflecting Certificate of Entitlement / ARF vehicle taxation while keeping `city_bicycle` at `1.09`).
  - `TUR`: `1.24` (20% KDV + customs/FX buffer); **`1.55`** for motor vehicles (ÖTV excise tax).
  - `NGA`: `1.18` (7.5% VAT + ~10% import logistics/clearing/FX hedging spread; solar hardware `1.12` reflecting partial clean-energy tariff relief).
  - **186-Country Fallback:** High-income EU/EEA `1.21`, High-income non-EU `1.10`, Upper-Middle Income `1.18` (vehicles `1.32`), Lower-Middle / Low Income `1.20` (import logistics + customs). Active `v0.16.0` `trade_war` / `RelTariffs` adds `+18%` (`TariffShockMult = 1.18`).

#### Cross-City 2026 Price Calibration Verification Table (Tick 0, Displayed in USD Equivalent / Local Currency)

| Representative Item (`PricingModel`) | Base (2026 USD) | NYC (`USA`, `PPP 1.28`) | Berlin (`DEU`, `PPP 0.85`) | Tokyo (`JPN`, `PPP 0.66`) | Singapore (`SGP`, `PPP 1.01`) | Istanbul (`TUR`, `PPP 0.31`) | Lagos (`NGA`, `PPP 0.21`) |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `used_laptop` (`global_hardware`) | `$380` | `$410` | `€416` (`$452`) | `¥62,700` (`$418`) | `S$555` (`$414`) | `₺16,492` (`$471`) | `₦695K` (`$448`) |
| `workstation_pro` (`global_hardware`) | `$2,600` | `$2,808` | `€2,846` (`$3,094`) | `¥429K` (`$2,860`) | `S$3,798` (`$2,834`) | `₺112.8K` (`$3,224`) | `₦4.76M` (`$3,068`) |
| `commuter_car` (`global_hardware`) | `$17,500` | `$18,900` (`$283/mo`) | `€19,159` (`€225/mo`) | `¥2.89M` (`¥31.7K/mo`) | `S$56,280` (`S$548/mo`*) | `₺949K` (`₺7,812/mo`) | `₦32.0M` (`₦258K/mo`) |
| `solar_backup` (`global_hardware`) | `$1,800` | `$1,944` | `€1,971` | `¥297K` | `S$2,629` | `₺78.1K` | `₦3.12M` (`$2,016`) |
| `health_plan_plus` (`local_ppp` + regime) | `$380/mo` | `$486/mo` (`$204` emp) | `€104/mo` (supp) | `¥13.2K/mo` (supp) | `S$180/mo` (supp) | `₺4,123/mo` (`$118`) | `₦111K/mo` (`$72`) |
| `exec_coaching` (`local_ppp`) | `$650/mo` | `$832/mo` | `€508/mo` | `¥64.4K/mo` (`$429`) | `S$880/mo` | `₺7,053/mo` (`$202`) | `₦212K/mo` (`$137`) |
| `medical_board_license` (`exam_fee` dom.) | `$2,200` | `$2,724` | `€1,765` (`$1,919`) | `¥235K` (`$1,564`) | `S$2,973` (`$2,219`) | `₺31.8K` (`$910`) | `₦1.12M` (`$723`) |
| `teaching_license` (`exam_fee` dom.) | `$380` | `$470` | `€305` (`$331`) | `¥40.5K` (`$270`) | `S$514` (`$383`) | `₺5,500` (`$157`) | `₦193K` (`$125`) |
| `cyber_cert` (`exam_fee` global) | `$350` | `$365` | `€315` (`$342`) | `¥49.8K` (`$332`) | `S$470` (`$351`) | `₺11.0K` (`$314`) | `₦478K` (`$308`) |
| `cfa_charter` (`exam_fee` global) | `$3,400` | `$3,543` | `€3,058` (`$3,324`) | `¥484K` (`$3,227`) | `S$4,563` (`$3,405`) | `₺106.7K` (`$3,048`) | `₦4.65M` (`$2,998`) |

*\*Singapore car purchase reflects COE/ARF vehicle taxation, authentically favoring public transit or `city_bicycle` unless high-income.*

---

### 3.2 Surface 1 Catalog Blueprint: Consumer Store (`packs/modern-2026/items.yaml`)

All raw magic `+Education` and universal `-Stress` injections are eliminated. Every item provides grounded **functional utility** strictly bounded inside `v0.10.2` stress ceilings (`item_stress_cap = -5.0`) and `SoftCapFor(Intellect)`.

#### A. Core Adult Store Catalog Shipping in `v0.10.5` (14 Durable Goods)

| ID | Aisle (`store_aisle`) | `Slot` | `MinAge` | `PricingModel` | 2026 USD Base | Upkeep / mo (USD Base) | Depr / mo | Liq | Functional Utility & Mechanical Hooks (Zero Magic `+Edu` / Zero Free `-Stress`) |
| :--- | :--- | :--- | :---: | :--- | ---: | ---: | :---: | :---: | :--- |
| **`used_laptop`** | `tech_office` | `computer` | `12`* | `global_hardware` | `$380` | `$0` | `0.022` | `0.50` | `remote_ready`: `+4%` remote interview odds; `+6%` study/upskill speed (`ApplySoftCapGain`); unlocks `v0.10.2` digital freelancing & `v0.11.2` adult `coding` hobby; `-1 BW` on remote roles. *(Starts `Condition: 70` in `v0.15.2`.)* |
| **`home_pc`** | `tech_office` | `computer` | `14`* | `global_hardware` | `$950` | `$5` | `0.020` | `0.55` | `remote_ready`: `+5%` remote interview odds; `+9%` study/upskill speed; `+0.3/mo` knowledge-job Perf; `+10%` digital freelance yield (`v0.10.2`); `-2 BW` on remote roles. |
| **`workstation_pro`** | `tech_office` | `computer` | `18` | `global_hardware` | `$2,600` | `$15` | `0.022` | `0.62` | `remote_ready`, `pro_gear`: `+6%` remote interview odds; `+12%` study/upskill speed; `+0.6/mo` knowledge-job Perf; `+20%` digital freelance yield; `+5%` `publish_paper`/`file_patent` odds; `+12%` `coding`/`design`/`music` hobby speed (`v0.11.2`). `Leaseable` (`v0.15.2`). |
| **`ergonomic_desk`** | `tech_office` | `furniture` | `16`* | `global_hardware` | `$480` | `$0` | `0.006` | `0.45` | `ergonomic_setup`: `-2 BW` on remote work or active degree study; `-1.5` ambient stress **only while employed or enrolled with `BW >= 50`** (inside `-5.0` item cap). |
| **`smartphone_mid`** | `tech_office` | `phone` | `14`* | `global_hardware` | `$600` | `$25` | `0.025` | `0.50` | `connected_mobile`: `-20%` passive friend/partner `Strength` decay (`social/system.go`); `+2%` job-search & networking callback odds (`v0.12.0` online dating prerequisite). |
| **`city_bicycle`** | `mobility` | `transport` | `12`* | `global_hardware` | `$350` | `$5` | `0.012` | `0.55` | `active_commute`: `-2 BW` onsite commute; `+0.15 Health/mo` (soft-capped, blocked if `HasMobilityLimitation`); `0%` fuel/Energy Shock exposure; requires no `drivers_license`. |
| **`used_economy_car`** | `mobility` | `transport` | `18` | `global_hardware` | `$7,500` | `$210` | `0.016` | `0.62` | `vehicle`: `-3 BW` onsite commute (`-1 BW` dense transit hubs); `-1.0` onsite commute ambient stress; enables delivery/rideshare side hustle (`v0.10.2`); gated by `drivers_license` (`v0.15.1`). *(Starts `Condition: 65` in `v0.15.2`.)* |
| **`commuter_car`** | `mobility` | `transport` | `18` | `global_hardware` | `$17,500` | `$240` | `0.013` | `0.68` | `vehicle`: `-4 BW` onsite commute (`-2 BW` dense transit hubs); `-1.5` onsite commute ambient stress; `-0.15` injury log-odds (`v0.11.0`); enables rideshare side hustle (`v0.10.2`); `Leaseable` & Auto-Loan (`v0.15.1`–`v0.15.2`). |
| **`ev_crossover`** | `mobility` | `transport` | `18` | `global_hardware` | `$34,000` | `$155` | `0.012` | `0.66` | `vehicle`, `ev_drivetrain`: `-4 BW` onsite commute (`-2 BW` dense hubs); `-1.5` onsite commute ambient stress; `+2 Rep`; **shields `70%` of `v0.16.0` Energy Shock fuel upkeep spikes**; `-0.20` injury log-odds (`v0.11.0`); `Leaseable` & Auto-Loan (`v0.15.1`–`v0.15.2`). |
| **`kitchen_appliance_set`** | `home_appliances` | `appliance` | `18` | `global_hardware` | `$650` | `$8` | `0.010` | `0.40` | `home_cooking`: Reduces monthly food/daily living expenditure by **`-8%`** (`household/system.go:EstimateMonthlyLivingCost`); `+0.10 Health/mo` nutrition cushion (soft-capped). |
| **`solar_backup`** | `home_appliances` | `utility` | `18` | `global_hardware` | `$1,800` | `$10` | `0.008` | `0.45` | `grid_resilient`: **In high-outage grids (`Stability < 62 || GDPPerCapitaUSD < 10_000`) or active Energy Shock/Blackout:** `-2.5` ambient stress, prevents `-8%` outage work disruption, `-12%` utility living cost. **In stable OECD grids:** `0` routine stress; `-5%` utility cost (`-10%` if `OwnedPrimary`) + shields `75%` of `v0.16.0` Energy Shock / `v0.17.1` blackout spikes. |
| **`smart_hvac_kit`** | `home_appliances` | `climate` | `18` | `global_hardware` | `$2,200` | `$20` | `0.008` | `0.42` | `climate_controlled`: `-1.0` ambient stress in extreme-climate/heatwave ticks (`v0.17.1` heatwave health shield `60%`); `+0.10 Health/mo` indoor air cushion (`OwnedPrimary` or Solo Rent only). |
| **`tailored_wardrobe`** | `personal_luxury` | `wardrobe` | `18` | `local_ppp` | `$1,100` | `$25` | `0.018` | `0.25` | `executive_polish`: `+2 Reputation`; `+4%` interview odds on `finance`, `legal`, `policy`, and `BranchManagement` (`Rung >= 3`) roles; `+3%` `FocusNetwork` gain. |
| **`luxury_watch`** | `personal_luxury` | `luxury_watch` | `18` | `global_hardware` | `$11,500` | `$25` | `0.002` | `0.78` | `status`: `+4 Reputation`; `+4%` client/investor pitch (`venture_pitch`, `v0.13.0` high-tier contacts) & affluent dating appeal (`v0.12.0`); low-depreciation liquid store of value (`Leaseable` in `v0.15.2`). |

*\*Items with `MinAge < 18` are adult-purchasable in `v0.10.5` and automatically unlock for Ages `12–17` when `v0.15.1` opens the Youth Pocket-Money Store view.*

#### B. Reserved Downstream Store Hooks (`v0.11.2` Hobby Gear & `v0.15.1` Youth / Late-Game Expansion)

Defined in schema now with `FeatureGate` (hidden from Store until their owning subsystem activates—zero dead items):
- **`v0.11.2` (`hobby_fitness` aisle):** `athletic_training_kit` (`$180`, `global_hardware`, `+10%` sports hobby skill speed), `studio_instrument_kit` (`$450`, `global_hardware`, `+10%` arts/music hobby speed & publish odds), `robotics_maker_kit` (`$320`, `global_hardware`, unlocks/boosts `robotics` hobby `+12%`).
- **`v0.15.1` (`youth_shop` & credit tiers):** `study_bundle` (`$65`, `local_ppp`, `MinAge 12`, `+4%` school study speed), `sports_gear` (`$110`, `MinAge 12`, `+0.10 Health/mo`), `music_art_kit` (`$220`, `MinAge 12`, `-1.0` youth ambient stress), `game_console` (`$450`, `global_hardware`, `MinAge 12`, `+10%` `FocusRecover` effectiveness), `budget_phone` (`$220`, `MinAge 12`, `-12%` friend decay), `flagship_phone` (`$1,200`, `MinAge 16`, `-28%` friend decay + `+2 Rep`), `e_scooter` (`$1,100`, `MinAge 16`, `-3 BW` commute), `luxury_suv` (`$68,000`, `MinAge 18`, `vehicle` + `status` + `+5 Rep`), `collector_art_piece` (`$35,000`, `MinAge 18`, `status` + `+7 Rep`, `0.0005` wear, `0.82` liq).

---

### 3.3 Surface 2 Catalog Blueprint: Professional Licenses & Industry Certifications

#### A. Statutory Jurisdiction-Scoped Board Licenses (9 Existing + `v0.10.1` Driver's License Hook)

All 9 existing `v0.9.0` statutory license IDs and career gates (`careers.yaml`, `packcheck.go:289-301`) remain 100% preserved, repriced onto `PricingModel: "exam_fee"` (`ExamFeeScope: "domestic"`) anchored to verified 2025–2026 board fees:

| ID | 2026 Empirical Benchmark Anchor | New 2026 USD Base | Old Price | `ExamBaseOdds` | Eligibility Gate | Active Modifiers & Functional Tags |
| :--- | :--- | ---: | ---: | :---: | :--- | :--- |
| `medical_board_license` | USMLE Steps 1–3 (`$2,345`) + state filing; DEU *Approbation* (`€1.8–2.5K`); NGA MDCN (`₦665K`) | **`$2,200`** | `$1,800` | `0.68` | `professional` (`medicine_clinical`) | `licensed_md` (5 roles); `+5 Rep` |
| `bar_exam_license` | UBE avg app (`$654`) + MPRE (`$185`) + C&F (`$400`) + software (`$125`) = `~$1,364` | **`$1,350`** | `$1,500` | `0.62` | `professional` / Direct-LL.B. (`law_jurisprudence`) | `bar_admitted` (5 roles); `+5 Rep` |
| `pe_engineering_license` | NCEES FE (`$225`) + PE (`$400`) + state board (`~$250`); DEU HWK *Meister* (`€900–€1,300`) | **`$950`** | `$1,200` | `0.72` | `vocational`+ (`elec_energy_eng`, `civil_mech_eng`, `applied_trades`) | `licensed_engineer` (1 gated + `+12%` eng/def/RE + DEU *Meister* parity); `+4 Rep` |
| `allied_health_license` | NCLEX-RN (`$200`->`$350`) / NAPLEX (`$620`) / INBDE (`$860`) composite | **`$600`** | `$1,100` | `0.72` | `bachelors`+ (`pharmacy_nursing`) | `allied_health_licensed` (2 roles); `+4 Rep` |
| `architect_license` | NCARB ARE 5.0 (`6 x $257 = $1,542`) + Record (`$105`) = `$1,647` | **`$1,600`** | `$1,400` | `0.66` | `bachelors`+ (`architecture_design`) | `licensed_architect` (2 roles); `+5 Rep` |
| `clinical_psych_license` | EPPP Part 1 (`$687.50`) + state licensing filing (`~$200`) | **`$900`** | `$1,300` | `0.70` | `masters`+ (`psychology_social`) | `clinical_psych_licensed` (1 role); `+4 Rep` |
| `teaching_license` | Praxis Core (`$150`) + Subject (`$130–$209`) + state certificate (`~$75`) | **`$380`** | `$750` | `0.80` | `bachelors`+ (`education_pedagogy`) | `teaching_licensed` (3 roles); `+3 Rep` |
| `vet_board_license` | NAVLE (`$800–$825`) + ICVA (`$55`) + state registration | **`$900`** | `$1,300` | `0.70` | `professional`/`masters` (`agri_biotech_vet`) | `vet_licensed` (2 roles); `+4 Rep` |
| `atpl_pilot_license` | FAA ATP-CTP (`$3K–$5K`) + test/checkride; EASA 13 theory (`€1–1.4K`) + skill check | **`$4,200`** | `$3,800` | `0.64` | `vocational`+ (`aviation_maritime`), `Health >= 65`, `!HasMobilityLimitation` (`blocks_mobility_impaired: true`) | `atpl_pilot` (3 roles); `+5 Rep` |
| `drivers_license` *(v0.10.1 hook)* | US state licensing (`$50–$150`) / DEU *Führerschein* (`€2,200–€3,500`) / JPN (`¥250K–¥350K`) | **`$350`** *(country mult in v0.10.1)* | *(new v0.10.1)* | `0.82` | `MinAge: 16/18` by country (`CivicPermit: true`, non-career-gated) | `drivers_license` (gates motor vehicles in `v0.15.1` + avoids driving fines) |

#### B. Rebalanced Optional Industry Certifications (2 Reworked + 4 High-Value Domain Additions = 6 Total)

Strictly domain-gated (`JurisdictionScoped: false`) with zero universal `Edu`-farming loopholes. Passing grants a modest one-shot soft-capped `BaseStats["core:stat:education"]` gain (`ApplySoftCapGain`) instead of permanent `ModifierStack` inflation:

| ID | Generic Display Name | `ExamFeeScope` | 2026 USD Base | `ExamBaseOdds` | Strict Eligibility Gate (Zero Non-Domain Bloat) | Functional Mechanical Value |
| :--- | :--- | :---: | ---: | :---: | :--- | :--- |
| **`cyber_cert`** *(reworked)* | Cloud & Cybersecurity Certification | `global` | **`$350`** *(was `$900`)* | `0.76` | Major in `["cs_ict", "elec_energy_eng"]` OR work/history in `["tech", "defense"]` OR `coding` hobby `Skill >= 40` (`v0.11.2`). *(Removed `required_min_edu: 48` & `remote_ready`!)* | `certified_tech`: `+10%` `tech`/`defense` IC interview odds; `+10%` tech freelance yield (`v0.10.2`); `+2 Rep`; one-shot soft-capped `+2` base Edu on pass. |
| **`cfa_charter`** *(reworked)* | CFA Investment Charter | `global` | **`$3,400`** *(was `$2,200`)* | `0.52` | `bachelors`+ AND (Major in `["economics_finance", "natural_sciences", "business_management"]` OR work/history in `["finance"]`). | `finance_certified`: `+12%` `finance` interview odds (`career_experience.go:85`); `+5 Rep`; one-shot soft-capped `+3` base Edu on pass; `+4%` wealth/investment advisory yield hook. |
| **`cpa_charter`** *(new)* | CPA / Chartered Accountant | `domestic` | **`$1,200`** *(4 sections `$1,050–$1,130` + state `$150`)* | `0.60` | `bachelors`+ AND (Major in `["economics_finance", "business_management", "law_jurisprudence"]` OR work/history in `["finance", "real_estate"]`). | `cpa_certified`: `+10%` `finance`/`real_estate` interview odds; `-20%` business/personal tax audit penalty exposure (`v0.10.2`/`v0.16.1`); `+4 Rep`; one-shot soft-capped `+2` base Edu on pass. |
| **`pmp_cert`** *(new)* | Project Management Certification | `global` | **`$550`** *(PMI member `$405` + `$145` dues vs `$675` non-member)* | `0.72` | (`Current/Peak Rung >= 2` across any formal track) OR (`bachelors`+ in `["business_management", "civil_mech_eng", "cs_ict", "elec_energy_eng"]`). | `pmp_certified`: `+8%` interview odds on `BranchManagement` & `Rung 2–4` engineering/ops roles; `-10%` business startup overhead (`commands_business.go`); `+3 Rep`; one-shot soft-capped `+1.5` base Edu on pass. |
| **`trade_master_cert`** *(new)* | Commercial Trade & Safety Ticket | `domestic` | **`$450`** | `0.80` | Major in `["applied_trades", "civil_mech_eng", "elec_energy_eng"]` OR work/history in `["energy", "real_estate"]` (vocational-friendly; zero BA required). | `trade_certified`: `+10%` interview odds on `field_technician`, `plant_engineer`, `property_manager`, `it_support_tech`; `-25%` occupational injury hazard (`v0.11.0`); `+15%` trades side-hustle yield (`v0.10.2`); `+2 Rep`. |
| **`clinical_specialty_cert`** *(new)* | Clinical Board Sub-Specialty | `domestic` | **`$1,800`** | `0.65` | Holds active `licensed_md` AND (`Current/Peak Rung >= 3` in `medicine`). | `board_specialist`: `+12%` interview & promotion odds on `Rung 4–6` senior surgical/medical director roles; `+5 Rep`; one-shot soft-capped `+2` base Edu on pass. |

---

### 3.4 Surface 3 Catalog Blueprint: Recurring Plans & Policies (`Surface: "subscription"`)

All recurring plans have **`BasePrice: 0`** (charge 1 month upfront upon enrollment), **`Liquidity: 0.0`**, explicit voluntary cancellation (`$0` refund), and deterministic **2-month auto-lapse** on unpaid renewal:

| ID | Display Name | `Slot` | `PricingModel` | 2026 Monthly USD Base | Eligibility & Regime Rules | Functional Utility & Downstream Wiring |
| :--- | :--- | :--- | :--- | ---: | :--- | :--- |
| **`health_plan_plus`** *(moved & reworked)* | Private Health Insurance | `health_plan` | `local_ppp` | **`$380/mo`** *(USA `mixed_employer` `1.0x` [`0.42x` if employed `Rung >= 2`]; `universal` `0.35x` private supplemental; `out_of_pocket` `0.90x`)* | `Age >= 18` | `insured`: Cuts paid medical storylet fees (`health_scare`, `burnout_warning`, `stress_overwork_crisis`) by **70%** in `v0.10.5`; `+0.15 Health/mo` preventive care recovery cushion (soft-capped, zero flat `+8` inflation); drives `70%–85%` hospital/chronic-med/therapy/rehab copays & `70%` paid `MedicalLeave` in `v0.11.0` (`HEALTH_HABITS_HOBBIES_SPEC.md:312-316`). |
| **`basic_health_plan`** *(new)* | Basic Catastrophic Health Plan | `health_plan` | `local_ppp` | **`$160/mo`** *(visible only in `mixed_employer` & `out_of_pocket` regimes; hidden in `universal`)* | `Age >= 18`, non-`universal` regime | `basic_insured`: Cuts catastrophic medical storylet / hospitalization costs by **40%** (`v0.10.5` & `v0.11.0`), protecting lower-income US/TUR/NGA actors without forcing `$380–$486/mo` premiums. |
| **`exec_coaching`** *(moved & reworked)* | Executive Coaching Retainer | `coaching` | `local_ppp` | **`$650/mo`** *(ICF 2025 executive coaching benchmark scaled by local PPP)* | `Age >= 18` AND (`Current/Peak Rung >= 4` OR (`Branch == management && Rung >= 3`) OR (`OwnsBusiness && Headcount >= 3`)) | `leadership`: While active & paid (plus 12m post-completion tail if subscribed `>= 6m`), grants `+10%` Management/Exec interview odds (`career_experience.go:82`), `+0.5/mo` management `career.Performance`, `+4 Rep` while active, and `-8%` executive burnout/stress-break severity (within `BufferMult >= 0.65`). |
| **`tax_legal_retainer`** *(`v0.10.2` hook)* | Tax & Legal Counsel Retainer | `legal_retainer` | `local_ppp` | **`$320/mo`** *(scales `2.5x` for `v0.16.1` Family Office tier at `NW >= $10M`)* | `Age >= 18` (`NW >= $250K` OR `OwnsBusiness` OR `OffshoreBalance > 0`) | `retained_counsel`: Auto-resolves routine high-capital tax audits in background with Chronicle summary & zero modal spam (`v0.10.2`), `-35%` audit settlement penalties, `+10%` contract/legal defense odds (`v0.17.0`). |
| **`renter_home_insurance`** *(new)* | Home & Contents Insurance | `property_ins` | `local_ppp` | **`$45/mo`** | `Age >= 18` (housed; blocked if homeless in `v0.16.1`) | `property_insured`: Covers `80%` of theft, asset damage, idle-lease incidents (`v0.15.2`), and urban disaster property losses (`v0.17.1`). |
| **`term_life_policy`** *(`v0.13.3` hook)* | Term Life Insurance | `life_ins` | `local_ppp` | **`$55/mo`** *(age-banded `1.0x` 18–39, `1.8x` 40–54, `3.2x` 55–64)* | `Age 18–64` (locked `>= 65`; requires living dependent/heir or spouse) | `term_life_insured`: Pays tax-exempt lump sum (`60x` monthly local median wage) from `HouseholdPool -> Estate/Heir` upon premature death `< 65` (`v0.13.3` Minor-Heir Guardianship Trust). |

---

## 4. Go Schema, Backward-Compatibility Migration, Pre-Mortem Guardrails & Verification Contract

### 4.1 Additive Go Schema (`internal/kernel/entity.go` & `internal/domain/modern/`)

Zero breaking changes to `internal/kernel`: all new YAML/JSON fields use `omitempty` with deterministic defaults so existing packs and snapshots decode cleanly.

```go
// internal/kernel/entity.go (additive fields on kernel.ItemDef)

type PricingModel string

const (
	PricingGlobalHardware PricingModel = "global_hardware" // USD-anchored + country VAT/import duty + global CPI
	PricingLocalPPP       PricingModel = "local_ppp"       // Local wage/CoL PPP + regime mult + local CPI
	PricingExamFee        PricingModel = "exam_fee"        // Domestic regulatory PPP-blend vs Global USD exam anchor
)

type ItemSurface string

const (
	SurfaceStore        ItemSurface = "store"        // Surface 1: Physical durable goods ([5] Items -> Store)
	SurfaceCredential   ItemSurface = "credential"   // Surface 2: Statutory licenses & industry certs ([2] Career -> [L])
	SurfaceSubscription ItemSurface = "subscription" // Surface 3: Cancellable monthly policies & retainers ([5] Items -> [P])
)

// ItemFunctionalEffects encodes real mechanical capabilities without magic stat inflation.
type ItemFunctionalEffects struct {
	StudyRateBonus      float64  `yaml:"study_rate_bonus,omitempty" json:"study_rate_bonus,omitempty"`           // e.g. 0.06..0.12 inside ApplySoftCapGain
	WorkPerfMonthly     float64  `yaml:"work_perf_monthly,omitempty" json:"work_perf_monthly,omitempty"`         // e.g. 0.3..0.6 on knowledge/mgmt roles
	FreelanceYieldBonus float64  `yaml:"freelance_yield_bonus,omitempty" json:"freelance_yield_bonus,omitempty"` // v0.10.2 side-hustle multiplier
	RemoteInterviewAdd  float64  `yaml:"remote_interview_add,omitempty" json:"remote_interview_add,omitempty"`   // e.g. 0.04..0.06 on remote roles
	CommuteBWSave       int      `yaml:"commute_bw_save,omitempty" json:"commute_bw_save,omitempty"`             // onsite commute BW relief (halved in dense transit hubs)
	RemoteBWSave        int      `yaml:"remote_bw_save,omitempty" json:"remote_bw_save,omitempty"`               // home-office ergonomics BW relief
	AmbientStressOffset float64  `yaml:"ambient_stress_offset,omitempty" json:"ambient_stress_offset,omitempty"` // conditional ambient stress offset (hard-capped at -5.0 total)
	AmbientStressCond   string   `yaml:"ambient_stress_cond,omitempty" json:"ambient_stress_cond,omitempty"`     // "onsite_job", "high_outage_grid", "high_bw_work", "extreme_climate"
	FoodLivingDiscount  float64  `yaml:"food_living_discount,omitempty" json:"food_living_discount,omitempty"`   // e.g. 0.08 kitchen_appliance_set
	UtilLivingDiscount  float64  `yaml:"util_living_discount,omitempty" json:"util_living_discount,omitempty"`   // e.g. 0.05..0.12 solar_backup
	MedicalCostDiscount float64  `yaml:"medical_cost_discount,omitempty" json:"medical_cost_discount,omitempty"` // e.g. 0.40 basic / 0.70 plus
	HealthRegenMonthly  float64  `yaml:"health_regen_monthly,omitempty" json:"health_regen_monthly,omitempty"`   // e.g. 0.10..0.15 soft-capped cushion
	FriendDecayDiscount float64  `yaml:"friend_decay_discount,omitempty" json:"friend_decay_discount,omitempty"` // e.g. 0.20 smartphone_mid
	ResearchOddsBonus   float64  `yaml:"research_odds_bonus,omitempty" json:"research_odds_bonus,omitempty"`     // e.g. 0.05 workstation_pro
	ExamPassOneShotEdu  float64  `yaml:"exam_pass_one_shot_edu,omitempty" json:"exam_pass_one_shot_edu,omitempty"` // soft-capped base Edu awarded once on exam pass
	HobbySpeedBonus     float64  `yaml:"hobby_speed_bonus,omitempty" json:"hobby_speed_bonus,omitempty"`         // v0.11.2 hook
	HobbyDomains        []string `yaml:"hobby_domains,omitempty" json:"hobby_domains,omitempty"`                 // e.g. ["coding","design","music"]
}

// Additive optional fields on kernel.ItemDef (lines 38-60):
//   Surface                ItemSurface           `yaml:"surface,omitempty" json:"surface,omitempty"`
//   StoreAisle             string                `yaml:"store_aisle,omitempty" json:"store_aisle,omitempty"`           // tech_office, mobility, home_appliances, personal_luxury, hobby_fitness, youth_shop
//   Slot                   string                `yaml:"slot,omitempty" json:"slot,omitempty"`                         // single-occupancy slot for non-stacking & v0.15.2 trade-in
//   PricingModel           PricingModel          `yaml:"pricing_model,omitempty" json:"pricing_model,omitempty"`       // global_hardware | local_ppp | exam_fee
//   ExamFeeScope           string                `yaml:"exam_fee_scope,omitempty" json:"exam_fee_scope,omitempty"`     // "domestic" | "global" (defaults to "domestic" iff JurisdictionScoped)
//   MinAge                 int                   `yaml:"min_age,omitempty" json:"min_age,omitempty"`                   // default 18 if 0
//   MaxAge                 int                   `yaml:"max_age,omitempty" json:"max_age,omitempty"`                   // e.g. 64 for term_life_policy
//   RequireAllPathways     bool                  `yaml:"require_all_pathways,omitempty" json:"require_all_pathways,omitempty"` // AND vs OR pathway evaluation
//   RequiredCredTags       []string              `yaml:"required_cred_tags,omitempty" json:"required_cred_tags,omitempty"`     // e.g. licensed_md for clinical_specialty_cert; drivers_license in v0.15.1
//   MinBusinessHeadcount   int                   `yaml:"min_business_headcount,omitempty" json:"min_business_headcount,omitempty"` // e.g. 3 for exec_coaching founder gate
//   BlocksMobilityImpaired bool                  `yaml:"blocks_mobility_impaired,omitempty" json:"blocks_mobility_impaired,omitempty"` // replaces hardcoded atpl_pilot_license CongLame check
//   CivicPermit            bool                  `yaml:"civic_permit,omitempty" json:"civic_permit,omitempty"`         // exempts drivers_license from career required_cred_tag packcheck
//   FeatureGate            string                `yaml:"feature_gate,omitempty" json:"feature_gate,omitempty"`         // "", "v0.11.0", "v0.11.2", "v0.13.3", "v0.15.1"
//   FinanceableKind        string                `yaml:"financeable_kind,omitempty" json:"financeable_kind,omitempty"` // "", "auto", "installment" (v0.15.1 hook)
//   Leaseable              bool                  `yaml:"leaseable,omitempty" json:"leaseable,omitempty"`               // v0.15.2 idle asset leasing hook
//   LeaseYieldMonthly      float64               `yaml:"lease_yield_monthly,omitempty" json:"lease_yield_monthly,omitempty"`
//   Effects                ItemFunctionalEffects `yaml:"effects,omitempty" json:"effects,omitempty"`
```

#### Component Schema `v2` (`internal/domain/modern/components.go`, Registered with `v1 -> v2` Upcaster)

```go
// ItemComponent (SchemaVersion = 2; v1 snapshots upcast losslessly with zero data drop).
type ItemComponent struct {
	DefID                string            `json:"def_id"`
	Surface              string            `json:"surface,omitempty"`               // "store" | "credential" | "subscription"
	Slot                 string            `json:"slot,omitempty"`                  // copied from ItemDef.Slot
	Currency             kernel.ResourceID `json:"currency"`
	PurchasePrice        kernel.Amount     `json:"purchase_price"`
	UpkeepMonthly        kernel.Amount     `json:"upkeep_monthly"`
	Liquidity            float64           `json:"liquidity"`
	DepreciationPerMonth float64           `json:"depreciation_per_month,omitempty"` // wired in v0.10.5 resale & NW!
	AcquiredTick         kernel.Tick       `json:"acquired_tick,omitempty"`          // drives real age-based depreciation until v0.15.2 Condition wear
	Condition            float64           `json:"condition,omitempty"`              // 0..100 (default 100; 70 used_laptop / 65 used_economy_car in v0.15.2)
	JurisdictionISO3     string            `json:"jurisdiction_iso3,omitempty"`
	SubscriptionActive   bool              `json:"subscription_active,omitempty"`    // true for Surface 3 policies
	SubscribedMonths     int               `json:"subscribed_months,omitempty"`      // tracks >=6m coaching retention tail
	MissedUpkeepMonths   int               `json:"missed_upkeep_months,omitempty"`   // 2 consecutive missed -> auto-lapse!
}
```

#### Deterministic Depreciated Resale Formula (`v0.10.5`, Seamless Upgrade to `Condition` in `v0.15.2`)
For any alive physical durable item (`Surface == "store"`, `Liquidity > 0`) owned for $m = \max(0, \text{Tick} - \text{AcquiredTick})$ months:
$$\text{ResaleValue}(m) = \text{round}\!\Big(\text{PurchasePrice} \cdot \text{Liquidity} \cdot \max\!\big(0.15,\; (1 - d_{\text{mo}})^m\big)\Big)$$
Shared identically across `sellItemHandler.Plan` (`commands_modern.go`), `Engine.EstimateNetWorthUSD` (`bootstrap.go:1080`), and `QueryItems` (`queries.go`) so Preview, Resale, and Net Worth never drift. In `v0.15.2`, `Condition` wear multiplies cleanly onto the same single helper (`modern.EstimateItemResaleValue`).

#### Dedicated Query Projections (`internal/sim/queries.go`)
- **`QueryItems(lang string) ItemsView`:** Preserves existing `OwnedItems`, `OwnedProperties`, and `Catalog` fields (populated with Surface 1 Consumer Store goods + active subscriptions summary so existing callers/tests compile cleanly), AND adds `StoreByAisle`, `ActiveSubscriptions`, and `SubscriptionCatalog` for the clean Surface 1 / Surface 3 UX.
- **`QueryCredentials(lang string, showAll bool) CredentialsView`:** Dedicated Surface 2 projection returning `Licenses []CredentialRow` (statutory jurisdiction-scoped boards + civic permits), `Certifications []CredentialRow` (optional industry certs), `HiddenCount int` (number of irrelevant out-of-domain credentials hidden when `showAll == false`), and `ReciprocityNote` per foreign license.
- **Localized Utility Descriptions (`itemBonusesText`):** Synthesizes concise human-readable bilingual functional effect summaries from `def.Effects`, `def.GrantedTags`, and `def.GrantedModifiers` (e.g., `"Remote-ready · +12% Study · +20% Freelance"`), preserving non-empty `BonusesText` (`queries_test.go:263`) even when `GrantedModifiers` is empty.

---

### 4.2 Backward-Compatibility Migration & `packcheck` Invariants

1. **Zero Broken `v0.9.0` Save IDs & Tests:**
   - Every single one of the 18 existing `ItemDef.ID` keys (`used_laptop`, `workstation_pro`, `commuter_car`, `health_plan_plus`, `exec_coaching`, `luxury_watch`, `cyber_cert`, `solar_backup`, and all 10 licenses/charters) remains a valid key in `packs/modern-2026/items.yaml`.
   - `CmdBuyItem` continues to accept any valid `ItemDefID` across all 3 surfaces (routing subscriptions through the subscription-enrollment path inside `buyItemHandler` so existing tests `queries_test.go:249`, `v08_careers_degrees_test.go`, `v090_faculties_research_test.go`, `plan_parity_test.go`, and `layout_test.go` keep passing without brittle rewrites).
   - `CmdCancelSubscription` is added as the canonical Surface 3 cancel command, while `CmdSellItem` targeting an owned `Surface == "subscription"` item delegates cleanly to cancellation (`$0` resale, strips modifiers & tags) instead of throwing `"this credential cannot be sold"`.
2. **Deterministic `v0.9.0 -> v0.10.5` Snapshot Migration (`reconcileOwnedItemsOnLoad`):**
   - Runs automatically on `v1 -> v2` `ItemComponent` upcast (`SimVersion < "0.10.5"`):
     1. Backfills `Surface`, `Slot`, `DepreciationPerMonth`, `AcquiredTick` (from `itemEnt.CreatedAt`), and `SubscriptionActive = (def.Surface == SurfaceSubscription)`.
     2. Converts legacy owned `health_plan_plus` and `exec_coaching` into cancellable active subscriptions (`SubscriptionActive = true`) and recalculates `UpkeepMonthly` under `local_ppp` so legacy players are never trapped with obsolete USD upkeep.
     3. Removes legacy `item:<entityID>:*` entries from `ws.Modifiers` and re-emits them from current `v0.10.5` `ItemDef.GrantedModifiers` (eliminating obsolete `+3/+8/+6` magic Education buffs cleanly without corrupting `BaseStats`).
     4. **Rebuilds `actor.Tags` from scratch** from alive owned non-jurisdictional `KindItem` entities (`RebuildActorItemTags`), immediately purging any tags leaked by pre-`v0.10.5` `CmdSellItem` calls.
     5. Never deletes duplicate legacy slot items from an old save; instead evaluates only the highest-tier owned item per `Slot` and enforces slot exclusivity on all new purchases.
3. **Hardened `packs/packcheck.go` Invariants:**
   - Validate `PricingModel` ∈ `{"global_hardware", "local_ppp", "exam_fee"}` (default-checked on all `modern-2026` items).
   - Validate `Surface` ∈ `{"store", "credential", "subscription"}`.
   - Enforce **`Surface == "store"` items MUST specify non-empty `StoreAisle`, `Slot`, and `MinAge >= 12`**, and **MUST NOT attach positive `core:stat:education` or positive `modern:stat:efficiency` modifiers** (compile-time ban against magic stat inflation and salary-multiplier exploits!).
   - Enforce **`Surface == "subscription"` items MUST have `BasePrice == 0`, `UpkeepPerMonth > 0`, and `Liquidity == 0`** (compile-time ban against upfront retail fees on subscriptions).
   - Preserve existing `packcheck.go:289-301` rule (`JurisdictionScoped: true` licenses must be consumed by at least one career `required_cred_tag`), adding an explicit bypass only when `it.CivicPermit == true` (`drivers_license` in `v0.10.1`).
   - Enforce `packcheck_test.go:57` (`atpl_pilot_license.RequiredMinHealth == 65`) and 100% `en`/`ru` locale parity for all new item names, aisle headers, surface labels, and functional effect strings.

---

### 4.3 Pre-Mortem Balance Guardrails & Failure-Mode Analysis

| # | Potential Failure Mode | Root Cause If Unchecked | Baked-In Guardrail |
| ---: | :--- | :--- | :--- |
| 1 | **Passive Stress Relief Exploit Re-Entry** | Stacking `commuter_car` + `solar_backup` + `ergonomic_desk` + `smart_hvac_kit` + hobbies + pets pushes stress permanently to `0`. | **Zero** unconditional `core:stat:stress` modifiers on items. Every item stress effect is context-gated (`onsite_job`, `high_outage_grid`, `high_bw_work`, `extreme_climate`), flows exclusively into the `STRESS_RELIEF_AND_JOY_SPEC.md` `item_stress_cap = -5.0` ambient offset, and **never** increases `MaxMonthlyPassiveMainEffect` (`1.00/mo`) or reduces `BufferMult` below `0.65`. |
| 2 | **Hardware Salary-Multiplier Exploit** | Wiring `workstation_pro` to `modern:stat:efficiency +0.12` multiplies a `$200K` salary by `1.12x` (`+$24K/yr` from a `$2,600` PC). | `packcheck.go` forbids positive `modern:stat:efficiency` on `SurfaceStore` items. Computers instead boost `StudyRateBonus` (inside `ApplySoftCapGain`), `career.Performance` drift (`+0.3..+0.6/mo`), freelancing yield, and research odds. |
| 3 | **Buy-Then-Sell Tag Farming Exploit** | Buying `used_laptop` or `health_plan_plus` and selling immediately retains `remote_ready`/`insured` on `actor.Tags`. | `sellItemHandler.Execute`, `cancelSubscriptionHandler.Execute`, and `payMonthlyUpkeep` auto-lapse all invoke a single deterministic `RebuildActorItemTags(ws, comps, bundle, actor)` recomputing tags exclusively from currently alive, paid items. |
| 4 | **Unpaid Policy Free-Riding** | `$0`-cash actor enrolls in `health_plan_plus` or `exec_coaching` and ignores failed monthly upkeep. | `payMonthlyUpkeep` tracks `MissedUpkeepMonths`: Month 1 suspends benefits + emits warning; Month 2 auto-lapses policy, removes `RelOwns`, strips `ws.Modifiers`, and rebuilds `actor.Tags`. |
| 5 | **Lagos/Emerging-Market Price Distortion** | Scaling hardware by PPP makes a workstation `$300` in Lagos (breaking global trade arbitrage), while pricing exams by raw FX makes a Lagos teaching license `$750` (soft-locking teachers). | Strict separation: `global_hardware` stays USD-anchored + VAT/import (`$448` laptop in Lagos, `$2,016` solar kit), `exam_fee (domestic)` scales by `0.85 * PPPScale + 0.15` (`$125` Lagos teaching license), and `local_ppp` scales services (`$72/mo` Lagos HMO). |
| 6 | **Existing Automated Tests Broken by Remote Hard-Gating** | Making `remote_ready` a hard reject on `ApplyJob(RemoteGlobal)` breaks `character_test.go:124` and `v082_resume_job_matching_test.go:196`. | Corporate salaried remote jobs remain accessible without personal hardware (employer-issued machine), while owning a personal `remote_ready` computer grants `+4%..+6%` remote interview odds, `-1..-2 BW` remote ergonomics, and hard-enables independent digital freelancing (`v0.10.2`) and adult `coding` hobby (`v0.11.2`). |
| 7 | **Hotkey Collision on `[2] Career` (`L` vs Language)** | Adding `[L: Licenses & Certs]` without guarding global `case "l"` in `model.go:569` toggles UI language instead of opening Licenses. | Tab-scoped guard in `model.go:569` (`viewCareerMoney && TabCareer && Age >= 18` -> opens Credentials modal; returns immediately on all other tabs after `ToggleLang()`). |

---

### 4.4 Release Verification Contract (`v0.10.5`)

1. **Pack & Static Invariants (`packs/packcheck_test.go`):**
   - `TestEmbeddedCorePackPassesPackcheck` passes with `0` warnings; unit tests verify `packcheck` rejects store items with positive `core:stat:education`/`modern:stat:efficiency`, subscriptions with `BasePrice > 0` or `Liquidity > 0`, invalid `PricingModel`/`Surface`, and unconsumed non-civic `JurisdictionScoped` tags.
2. **Pricing & Cross-City Calibration Tests (`internal/domain/modern/pricing_test.go`):**
   - Assert exact Core-6 price brackets for `global_hardware`, `local_ppp`, `exam_fee (domestic)`, and `exam_fee (global)` (including Lagos laptop `>= $400` USD equiv, Lagos teaching license `<= $160` USD equiv, Singapore car COE surcharge, and `CPIIndex`/redenomination stability across 30-year hyperinflation runs).
3. **Lifecycle, Anti-Exploit & Migration Tests (`internal/sim/v0105_shop_credentials_test.go`):**
   - **Tag cleanup:** Buy `used_laptop` -> verify `remote_ready` active -> Sell -> verify `remote_ready` removed from `actor.Tags` and `ActiveCredTags`.
   - **Real depreciation:** Buy `commuter_car`, advance `36` ticks -> assert `ResaleValue` and `EstimateNetWorthUSD` decline by `(1 - 0.013)^36` (`~62.4%` of base liquidity) and match `CmdSellItem` Preview bit-for-bit (`plan_parity_test.go`).
   - **Slot exclusivity:** Attempt buying `workstation_pro` while owning `used_laptop` -> rejected with structured `ActionStatusCompleted`; sell `used_laptop` -> purchase succeeds.
   - **Subscription cancel & 2m auto-lapse:** Enroll `health_plan_plus` & `exec_coaching` -> verify `$0` signup surcharge, voluntary cancel strips modifiers/tags with `$0` refund, and `$0`-cash actor auto-lapses cleanly after `2` ticks.
   - **Domain gating:** Verify physician with `Edu = 90` is blocked from `cyber_cert` and unemployed 21yo Econ grad is blocked from `exec_coaching`, while CS/Tech actor passes `cyber_cert` for `~$350` and R4 manager (or R4 `CareerHistory`) qualifies for `exec_coaching`.
   - **Conditional `solar_backup`:** Verify `-2.5` ambient stress applies in Lagos (`NGA`), while Tokyo (`JPN`) and Berlin (`DEU`) get `0` routine stress relief and `-5%` utility discount.
   - **`v0.9.0` snapshot upcast:** Load a `v0.9.0` fixture owning `used_laptop`, `health_plan_plus`, `exec_coaching`, and `medical_board_license` -> verify zero lost entities, stripped legacy `+Edu`/`+Health` modifiers, active cancellable subscriptions, and clean `VerifyConservation() == nil`.
4. **Determinism, Coverage & Visual Gate (`AGENTS.md`):**
   - `go test ./internal/sim -run TestDeterminism -count=5` passes bit-identically.
   - `make check` (`0` linter issues, `>= 85%` coverage on `internal/domain/modern`, `internal/sim`, `internal/systems/{career,household}`, `packs`; `>= 75%` on `internal/tui`).
   - Headless `internal/tui/layout_test.go` at `80×24` and `120×40` (both EN and RU) verifying `[5] Items` aisles, `[2] Career -> [L]` Credentials modal (default filtered vs `[A: All Paths]`), and `[P]` Plans & Policies view, plus fresh `make shots` PNG inspection before merge.

---

## Sources

- World Bank International Comparison Program (ICP) — Price Level Indices for Machinery/Equipment vs. Services (Balassa-Samuelson Effect): https://www.worldbank.org/en/programs/icp
- Organisation for Economic Co-operation and Development (OECD) — Consumption Tax Trends & Standard VAT/GST Rates: https://www.oecd.org/en/topics/consumption-taxes.html
- National Board of Medical Examiners (NBME) & USMLE — 2025–2026 USMLE Step 1, Step 2 CK & Step 3 Examination Fee Schedule: https://www.nbme.org and https://www.usmle.org
- CFA Institute — 2026 CFA Program Registration & Level I–III Fee Structure: https://www.cfainstitute.org
- National Association of State Boards of Accountancy (NASBA) — Uniform CPA Examination Section & Jurisdiction Fee Structure: https://nasba.org
- National Council of Examiners for Engineering and Surveying (NCEES) — FE & PE Examination Fees (2025–2026): https://ncees.org
- National Council of Architectural Registration Boards (NCARB) — ARE 5.0 Division & Record Fees (August 2025 Schedule): https://www.ncarb.org
- National Council of State Boards of Nursing (NCSBN) — NCLEX Registration & Scheduling Fee Schedule (2025–2027): https://www.nclex.com
- International Council for Veterinary Assessment (ICVA) — NAVLE 2025–2026 & 2026–2027 Examination Fees: https://www.icva.net
- Project Management Institute (PMI) — PMP Certification Member & Non-Member Exam Fees (2025–2026): https://www.pmi.org
- National Conference of Bar Examiners (NCBE) — Uniform Bar Examination (UBE) & MPRE Fee Benchmarks: https://www.ncbex.org
- Association of State and Provincial Psychology Boards (ASPPB) — EPPP Part 1 & Part 2 Examination Fees: https://www.asppb.net
- Educational Testing Service (ETS) — Praxis Core & Subject Assessment Fee Schedule: https://www.ets.org/praxis
- Federal Aviation Administration (FAA) & European Union Aviation Safety Agency (EASA) — ATP-CTP & ATPL Theoretical Examination Regulatory Frameworks: https://www.faa.gov and https://www.easa.europa.eu
- Kaiser Family Foundation (KFF) — 2025–2026 ACA Marketplace Benchmark Premiums & Employer Health Benefits Survey: https://www.kff.org
- International Coaching Federation (ICF) — 2025 Global Coaching Study Fee Benchmarks: https://coachingfederation.org
- American Automobile Association (AAA) — 2025–2026 Your Driving Costs Study: https://newsroom.aaa.com
- Medical and Dental Council of Nigeria (MDCN) & German Chambers of Skilled Crafts (*Handwerkskammer*) / State Medical Boards (*Landesärztekammer*) — Domestic Licensing & *Meisterprüfung* Fee Schedules (2025–2026).
