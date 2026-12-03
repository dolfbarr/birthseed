# Worldline Balance Curves & Ceilings

Auto-generated from live `packs/modern-2026` YAML definitions and simulation formulas via `make balance` (`tools/balance/main.go`).
Edit any parameter in the [Tweakable Balance Knobs Index](#7-tweakable-balance-knobs-index) and rerun `make balance` to refresh all charts and tables.

- **Pack SimHash**: `2197cbe566569a03`
- **Scope**: 6 countries, 8 cities, 24 careers, 6 sectors, 8 durable items, 18 storylets

## 1. Career Income Ceilings by City (USD)

Job salary formula (`internal/sim/commands_modern.go`): `MonthlySalary = MedianFormalWage * WageMult * COLA * (CPI / Redenom)`, with BLS/OECD-calibrated seniority-tapered annual merit raises (`+5%` yrs 1–3, `+3%` yrs 4–7, `+2%` yrs 8+, hard-capped at `1.65x` role starting wage) when `Performance >= 70` (`internal/systems/career/system.go`).
Cross-border `Global Remote` roles apply a `0.85x` geo-COLA adjustment and are taxed at the character's tax residency country.

```mermaid
xychart-beta
    title "Monthly Gross Career Income by City (USD)"
    x-axis ["NYC", "Austin", "FRA", "SG", "Berlin", "Tokyo", "IST", "Lagos"]
    y-axis "Monthly Gross USD" 0 --> 25000
    bar [16660, 13720, 13049, 11336, 10918, 6207, 2240, 711]
    line [23035, 18970, 18042, 15674, 15097, 8582, 3097, 983]
    line [10540, 8680, 8255, 7172, 6908, 3927, 1417, 450]
    line [4896, 4032, 3835, 3331, 3209, 1824, 658, 209]
```

*Series*: **Bars** = Max Hiring Salary (`2.40x` Principal Architect); **Top line** = 10-Year Tapered Merit Peak (`2.40x * 1.384 = 3.32x`, role cap `1.65x = 3.96x`); **Middle line** = Mid-Career (`1.55x` Software Engineer); **Bottom line** = Entry (`0.72x` Retail Associate).

### City Salary & After-Tax Ceiling Table

| City | Country | Income Tax | Median Wage / mo | Entry Net / mo | Mid Net / mo | Max Hire Net / mo | 10y Peak Gross / yr | 10y Peak Net / yr | NYC Global Remote Net / mo |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| New York | USA | 28% | $6,800 | $3,525 | $7,589 | $12.0K | $276.4K | $199.0K | $12.0K |
| Austin | USA | 28% | $5,600 | $2,903 | $6,250 | $9,878 | $227.6K | $163.9K | $9,878 |
| Frankfurt | DEU | 36% | $5,326 | $2,454 | $5,283 | $8,351 | $216.5K | $138.6K | $9,063 |
| Singapore | SGP | 14% | $4,627 | $2,865 | $6,168 | $9,749 | $188.1K | $161.8K | $12.2K |
| Berlin | DEU | 36% | $4,457 | $2,054 | $4,421 | $6,988 | $181.2K | $115.9K | $9,063 |
| Tokyo | JPN | 30% | $2,533 | $1,277 | $2,749 | $4,345 | $103.0K | $72.1K | $9,913 |
| Istanbul | TUR | 24% | $914 | $500 | $1,077 | $1,702 | $37.2K | $28.2K | $10.8K |
| Lagos | NGA | 19% | $290 | $169 | $365 | $576 | $11.8K | $9,559 | $11.5K |

### Career Ladder Specifications (`packs/modern-2026/careers.yaml`)

| Career | Track | Rung | Degree | Min Edu | Wage Mult | Bandwidth | Remote Tier | NYC Gross / mo | Berlin Gross / mo | Lagos Gross / mo |
| --- | --- | ---: | --- | ---: | ---: | ---: | --- | ---: | ---: | ---: |
| Retail Associate | `consumer` | L1 | `-` | 15 | 0.72x | 42 | `onsite` | $4,896 | $3,209 | $209 |
| Retail Bank Specialist | `finance` | L1 | `-` | 22 | 0.82x | 42 | `onsite` | $5,576 | $3,654 | $238 |
| IT Support Technician | `tech` | L1 | `vocational` | 24 | 0.85x | 42 | `onsite` | $5,780 | $3,788 | $247 |
| Energy Field Technician | `energy` | L1 | `vocational` | 28 | 1.05x | 45 | `onsite` | $7,140 | $4,679 | $305 |
| Store Manager | `consumer` | L2 | `-` | 32 | 1.12x | 46 | `onsite` | $7,616 | $4,991 | $325 |
| Property Manager | `real_estate` | L2 | `-` | 35 | 1.15x | 40 | `onsite` | $7,820 | $5,125 | $334 |
| Junior Software Developer | `tech` | L2 | `bachelors` | 38 | 1.18x | 44 | `domestic` | $8,024 | $5,259 | $343 |
| Junior Financial Analyst | `finance` | L2 | `bachelors` | 40 | 1.25x | 48 | `domestic` | $8,500 | $5,571 | $363 |
| Research Assistant | `science` | L1 | `bachelors` | 44 | 0.95x | 44 | `onsite` | $6,460 | $4,234 | $276 |
| Power Plant Engineer | `energy` | L2 | `bachelors` | 46 | 1.48x | 46 | `onsite` | $10.1K | $6,596 | $430 |
| Software Engineer | `tech` | L3 | `bachelors` | 48 | 1.55x | 46 | `regional` | $10.5K | $6,908 | $450 |
| Financial Associate | `finance` | L3 | `bachelors` | 52 | 1.60x | 50 | `domestic` | $10.9K | $7,130 | $465 |
| Real Estate Director | `real_estate` | L4 | `mba` | 56 | 1.82x | 48 | `domestic` | $12.4K | $8,111 | $528 |
| Defense Systems Engineer | `defense` | L3 | `bachelors` | 58 | 1.70x | 50 | `domestic` | $11.6K | $7,576 | $494 |
| VP of Regional Operations | `consumer` | L3 | `mba` | 58 | 1.85x | 52 | `domestic` | $12.6K | $8,245 | $537 |
| Postdoctoral Researcher | `science` | L2 | `phd` | 60 | 1.35x | 46 | `regional` | $9,180 | $6,016 | $392 |
| Staff Software Engineer | `tech` | L4 | `bachelors` | 62 | 2.00x | 50 | `global` | $13.6K | $8,913 | $581 |
| Energy Operations Director | `energy` | L3 | `bachelors` | 64 | 2.05x | 52 | `domestic` | $13.9K | $9,136 | $595 |
| Finance Director | `finance` | L4 | `mba` | 64 | 1.98x | 54 | `regional` | $13.5K | $8,824 | $575 |
| VP of Corporate Finance | `finance` | L5 | `mba` | 70 | 2.30x | 56 | `regional` | $15.6K | $10.2K | $668 |
| Principal Systems Architect | `tech` | L5 | `bachelors` | 72 | 2.40x | 52 | `global` | $16.3K | $10.7K | $697 |
| Principal Investigator | `science` | L3 | `phd` | 72 | 1.88x | 48 | `global` | $12.8K | $8,378 | $546 |
| Chief Defense Architect | `defense` | L5 | `phd` | 74 | 2.35x | 54 | `domestic` | $16.0K | $10.5K | $682 |
| Research Lab Director | `science` | L4 | `phd` | 80 | 2.45x | 52 | `global` | $16.7K | $10.9K | $711 |

## 2. Living Costs vs Net Income by City & Lifestyle

Computed directly via `household.EstimateMonthlyLivingCost` (`internal/systems/household/system.go`): `Rent = 0.34 * clamp(RentIndex, 0.70, 1.85) * HouseTier * MedianWage`, `Living = 0.28 * clamp(CoL, 0.70, 1.85) * FoodTier * MedianWage`. Owning a primary home reduces the housing factor by `75%` (`HouseTier *= 0.25`).

```mermaid
xychart-beta
    title "Monthly Living Expenses vs Mid-Career Net Income (USD)"
    x-axis ["NYC", "Austin", "FRA", "SG", "Berlin", "Tokyo", "IST", "Lagos"]
    y-axis "USD per Month" 0 --> 18000
    bar [6650, 3646, 3897, 4238, 2901, 1685, 397, 126]
    line [16331, 8949, 9566, 10408, 7122, 4134, 974, 309]
    line [7589, 6250, 5283, 6168, 4421, 2749, 1077, 365]
```

*Series*: **Bars** = Modest Monthly Living Cost (renter); **Line 1** = Luxury Monthly Living Cost; **Line 2** = Software Engineer (`1.55x`) After-Tax Net Monthly Income.

| City | Frugal / mo | Modest / mo | Modest (Owner) / mo | Comfortable / mo | Luxury / mo | Entry Net - Frugal | Mid Net - Modest | Max Net - Luxury |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| New York | $4,877 | $6,650 | $3,876 | $9,828 | $16.3K | -$1,352 | +$938 | -$4,336 |
| Austin | $2,674 | $3,646 | $2,146 | $5,386 | $8,949 | +$229 | +$2,604 | +$929 |
| Frankfurt | $2,859 | $3,897 | $2,294 | $5,757 | $9,566 | -$404 | +$1,387 | -$1,214 |
| Singapore | $3,108 | $4,238 | $2,468 | $6,263 | $10.4K | -$243 | +$1,929 | -$659 |
| Berlin | $2,128 | $2,901 | $1,708 | $4,286 | $7,122 | -$74 | +$1,520 | -$134 |
| Tokyo | $1,236 | $1,685 | $1,006 | $2,488 | $4,134 | +$41 | +$1,064 | +$211 |
| Istanbul | $291 | $397 | $234 | $586 | $974 | +$209 | +$680 | +$728 |
| Lagos | $92 | $126 | $74 | $186 | $309 | +$77 | +$239 | +$267 |

## 3. Business Cashflow & Equity Exit Ceilings (`4x TTM EBITDA`)

Simulated from exact `internal/systems/business/system.go` formulas: `Payroll = Headcount * MedianWage + (1.6 * MedianWage if GM)`, `RevMult = clamp((1.15 + 2*GDP + SectorBonus) * Productivity * PriceMult * MktBoost - 0.0005*Headcount, 0.40, 3.20)`, corporate tax `= 0.60 * Country.IncomeTaxRate`, and anti-spike `EquityValue = 4 * CappedTTM_EBITDA + Cash - Debt` (`business.ComputeEquityValue`).
Hard limits: Headcount `1..250`, Productivity `0.50..2.50`, max `2` self-managed businesses (`!HasGM`), unlimited GM-managed businesses, launch success odds clamped `[25%, 92%]`.

```mermaid
xychart-beta
    title "Mature Business Monthly Owner Dividend Ceiling (USD Thousands, Prod=2.5, GM Hired)"
    x-axis ["4 emp", "10 emp", "25 emp", "50 emp", "100 emp", "250 emp"]
    y-axis "Monthly Dividend ($K USD)" 0 --> 3500
    bar [70, 144, 331, 642, 1265, 3132]
    line [43, 89, 204, 397, 781, 1934]
    line [3, 7, 15, 29, 57, 142]
```

*Series*: **Bars** = NYC Tech; **Upper Line** = Berlin Tech; **Lower Line** = Lagos Energy (all at max `Productivity=2.5`, `Reinvest=0%` harvest mode, `HasGM=true`).

```mermaid
xychart-beta
    title "Mature Business Exit Valuation Ceiling (4x TTM EBITDA, $M USD)"
    x-axis ["4 emp", "10 emp", "25 emp", "50 emp", "100 emp", "250 emp"]
    y-axis "Exit Value ($M USD)" 0 --> 200
    bar [4.0, 8.3, 19.1, 37.1, 73.0, 180.7]
    line [2.6, 5.5, 12.5, 24.3, 47.8, 118.4]
```

*Series*: **Bars** = NYC Tech Exit (`$M USD`); **Line** = Berlin Tech Exit (`$M USD`).

### Business Scaling Table (GM Hired, 0% Reinvest Harvest, Neutral Pricing/Marketing)

| Benchmark | Seed Floor (`2x`) | GM Pay / mo | Headcount | Base Net / mo (`P=1.0`) | Base Exit (`4x`) | Peak Net / mo (`P=2.5`) | Peak Exit (`4x`) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| NYC Tech | $13.6K | $10.9K | 4 | $11.1K | $639.7K | $69.7K | $4.02M |
| NYC Tech | $13.6K | $10.9K | 10 | $22.8K | $1.31M | $144.4K | $8.33M |
| NYC Tech | $13.6K | $10.9K | 25 | $51.1K | $2.95M | $331.1K | $19.10M |
| NYC Tech | $13.6K | $10.9K | 50 | $95.5K | $5.51M | $642.3K | $37.05M |
| NYC Tech | $13.6K | $10.9K | 100 | $173.6K | $10.01M | $1.26M | $72.96M |
| NYC Tech | $13.6K | $10.9K | 250 | $323.1K | $18.64M | $3.13M | $180.67M |
| Berlin Tech | $8,913 | $7,130 | 4 | $6,887 | $421.7K | $43.0K | $2.64M |
| Berlin Tech | $8,913 | $7,130 | 10 | $14.1K | $866.0K | $89.2K | $5.46M |
| Berlin Tech | $8,913 | $7,130 | 25 | $31.7K | $1.94M | $204.5K | $12.52M |
| Berlin Tech | $8,913 | $7,130 | 50 | $59.3K | $3.63M | $396.6K | $24.28M |
| Berlin Tech | $8,913 | $7,130 | 100 | $107.9K | $6.61M | $781.0K | $47.81M |
| Berlin Tech | $8,913 | $7,130 | 250 | $201.3K | $12.32M | $1.93M | $118.41M |
| Lagos Energy | $581 | $465 | 4 | $573 | $31.1K | $3,169 | $171.7K |
| Lagos Energy | $581 | $465 | 10 | $1,179 | $63.9K | $6,564 | $355.6K |
| Lagos Energy | $581 | $465 | 25 | $2,651 | $143.6K | $15.1K | $815.5K |
| Lagos Energy | $581 | $465 | 50 | $4,977 | $269.7K | $29.2K | $1.58M |
| Lagos Energy | $581 | $465 | 100 | $9,147 | $495.5K | $57.5K | $3.11M |
| Lagos Energy | $581 | $465 | 250 | $17.8K | $964.2K | $142.4K | $7.71M |

## 4. Education Progression (`0-100`) & Gear Modifier Ceiling

Deterministic monthly Education gains from birth (`Age 0`, `Edu = 0`, UNESCO/OECD calibrated):
- **Schooling** (`internal/systems/household/system.go`): `+0.18 / month` for ages `6..17` (`+2.16 / yr` = `25.9` by Age 18 passively).
- **Focus: Work Hard** (`age < 18`): `+0.10 / month` extra (`+0.28 / mo` total with school).
- **Focus: Study & Learn**: `+0.16 / month` youth (`+0.34 / mo` with school = `~49` by Age 18, never 100 in high school), `+0.55 / month` adult (`+6.6 / yr`).

```mermaid
xychart-beta
    title "Base Education Stat Trajectory from Birth (Age 0 to 30, Cap 100)"
    x-axis ["Age 0", "Age 6", "Age 8", "Age 10", "Age 12", "Age 14", "Age 16", "Age 18", "Age 20", "Age 22", "Age 25", "Age 30"]
    y-axis "Education Stat (0-100)" 0 --> 100
    line [0, 0, 8, 16, 24, 33, 41, 49, 62, 75, 95, 100]
    line [0, 0, 7, 13, 20, 27, 34, 40, 40, 40, 40, 40]
    line [0, 0, 4, 9, 13, 17, 22, 26, 39, 52, 72, 100]
    line [0, 0, 4, 9, 13, 17, 22, 26, 26, 26, 26, 26]
```

*Series (top to bottom)*: **Line 1** = Study & Learn from Age 6 (`Age 25y 9m` for 100); **Line 2** = Youth Work Hard from Age 6 (`40` by Age 18); **Line 3** = Passive Schooling until 18, then Adult Study & Learn (`Age 25` for Principal `72`, `Age 29y 3m` for 100); **Line 4** = Passive Schooling only (`26` flat from Age 18).

### Education Milestones & Career Unlocks

| Track | Age 12 | Age 16 | Age 18 | Age 20 | Age 22 | Unlocks SWE (`48`) | Unlocks Principal (`72`) | Hits `100` Cap |
| --- | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Passive Schooling Only | 13.0 | 21.6 | 25.9 | 25.9 | 25.9 | Never | Never | Never |
| Passive -> Adult Study (18+) | 13.0 | 21.6 | 25.9 | 39.1 | 52.3 | Age 21y 5m | Age 25 | Age 29y 3m |
| Youth Work Hard (6-17) | 20.2 | 33.6 | 40.3 | 40.3 | 40.3 | Never | Never | Never |
| Study & Learn Continuous (6+) | 24.5 | 40.8 | 49.0 | 62.2 | 75.4 | Age 17y 10m | Age 21y 6m | Age 25y 9m |

### Hidden RPG Aptitude & Soft-Cap Diminishing-Returns Envelope (`Age 6` to `Age 45`)

Every character rolls 5 hidden birth attributes (`INT/PHY/CHA/WIL/LCK`, mean `10`, range `1..20`) plus `0..2` congenital traits (`internal/domain/modern/aptitude.go`, `internal/statsdb/aptitude.go`).
Above personal `SoftCap = clamp(30 + 3.2*Attr, 35, 94)`, monthly gains smoothly decay via `1 / (1 + ((S - SoftCap) / 10)^1.6)` down to a `0.08` floor — preserving natural variance without ever soft-locking `100`.

```mermaid
xychart-beta
    title "Soft-Cap Education Envelope Under Continuous Study (INT=5 vs INT=10 vs INT=16)"
    x-axis ["Age 6", "Age 10", "Age 14", "Age 18", "Age 22", "Age 26", "Age 30", "Age 35", "Age 40", "Age 45"]
    y-axis "Education Stat (0-100)" 0 --> 100
    line [0, 21, 42, 63, 92, 100, 100, 100, 100, 100]
    line [0, 16, 33, 49, 72, 81, 87, 92, 97, 100]
    line [0, 11, 22, 33, 50, 60, 65, 70, 74, 78]
```

*Series (top to bottom)*: **Line 1** = `INT=16 + Quick Learner` (`SoftCap 81.2`, `1.29x` speed); **Line 2** = `INT=10` Baseline (`SoftCap 62.0`, `1.00x`); **Line 3** = `INT=5 + Deliberate Learner` (`SoftCap 46.0`, `0.68x` speed — slower above `46`, never soft-locked).

| Aptitude Profile | Edu SoftCap | Learning Mult | Age 18 | Age 25 | Age 35 | Age 45 | Unlocks Principal (`72`) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| INT=5 + Deliberate Learner | 46.0 | 0.67x | 33.0 | 58.1 | 70.3 | 77.5 | Age 37y 1m |
| INT=10 Baseline | 62.0 | 1.00x | 49.0 | 79.4 | 92.4 | 100.0 | Age 22y 1m |
| INT=16 + Quick Learner | 81.2 | 1.29x | 63.2 | 100.0 | 100.0 | 100.0 | Age 19y 1m |

### Durable Item & Credential Stacking Ceiling (`packs/modern-2026/items.yaml`)

| Item | Category | Price (USD) | Monthly Upkeep | Stat Modifiers |
| --- | --- | ---: | ---: | --- |
| Used Laptop | `gear` | $450 | $0 | +3 Edu |
| Cloud & Security Cert | `credential` | $900 | $0 | +10 Edu |
| Health Plan Plus | `health` | $1,200 | $350 | +8 Health |
| Solar Inverter Kit | `utility` | $1,800 | $30 | -6 Stress |
| Pro Workstation | `gear` | $2,800 | $25 | +8 Edu, +4 Rep |
| Executive Coaching | `credential` | $4,500 | $150 | +10 Rep, +5 Edu |
| Luxury Watch | `luxury` | $12.0K | $50 | +8 Rep |
| Commuter Car | `transport` | $16.0K | $280 | -4 Stress |
| **All Items Stacked** | **Total (8)** | **$39.6K** | **$885** | **+26 Edu, +22 Rep, +8 Health, -10 Stress** |

## 5. Stress Accumulation, Recovery & Health Wear Curves

Exact formulas from `internal/systems/household/system.go` (`BandwidthCap = 100`):
- **Overload (`BW > 100`)**: `Stress += 1.5 + 0.12 * min(BW - 100, 60)` (hard-capped at `+8.7 / month`). Chronic Burnout triggers after 3 overloaded months (`-25%` efficiency) and clears when `Stress < 40` and `BW <= 90`.
- **Recovery (`BW <= 100`)**: `Rest & Recharge` = `-(3.5 + 0.04 * Stress)` and `+1.2 Health / mo`; Balanced Modest = `-(1.2 + 0.03 * Stress)`; Comfortable extra `-0.5`, Luxury extra `-0.9`.
- **Health Wear**: `-0.4 / mo` at `Stress >= 70`, `-1.0 / mo` at `>= 85`, `-1.8 / mo` at `>= 95` (plus `-25%` efficiency debuff).

```mermaid
xychart-beta
    title "Overload Stress Escalation & Health Erosion (Starting Stress=0, Health=100)"
    x-axis ["M0", "M2", "M4", "M6", "M8", "M10", "M12", "M16", "M20", "M24"]
    y-axis "Stat Level (0-100)" 0 --> 100
    line [0, 17, 35, 52, 70, 87, 100, 100, 100, 100]
    line [0, 10, 20, 31, 41, 51, 61, 82, 100, 100]
    line [0, 5, 11, 16, 22, 27, 32, 43, 54, 65]
    line [100, 100, 100, 100, 100, 99, 95, 88, 81, 73]
```

*Series*: **Line 1** = Stress at `BW=160` (`+8.7/mo` cap); **Line 2** = Stress at `BW=130` (`+5.1/mo`); **Line 3** = Stress at `BW=110` (`+2.7/mo`); **Line 4** = Health under continuous `BW=160` overload (still `73` after 2 full years — burnout unfolds over years, never instant death).

```mermaid
xychart-beta
    title "Stress Recovery Trajectories from Severe Burnout (Starting Stress=90, BW<=100)"
    x-axis ["M0", "M2", "M4", "M6", "M8", "M10", "M12", "M16", "M20", "M24"]
    y-axis "Stress (0-100)" 0 --> 100
    line [90, 82, 75, 68, 62, 56, 50, 40, 31, 23]
    line [90, 81, 72, 63, 55, 48, 41, 28, 17, 7]
    line [90, 76, 63, 51, 41, 31, 21, 5, 0, 0]
```

*Series (top to bottom)*: **Line 1** = Balanced Modest (`Stress < 40` in 16m); **Line 2** = Balanced Luxury (`Stress < 40` in 13m); **Line 3** = Rest & Recharge (`Stress < 40` in 9m, `0` in 18m).

## 6. Opportunity & Event Pacing Summary

Calibrated in `internal/systems/opportunities/system.go` so Opportunities surface as meaningful decisions rather than constant noise:

| Regime | Spawn Chance / Quarter | Expected / Year | Active Queue Cap | Expiry |
| --- | ---: | ---: | ---: | ---: |
| Adult — Normal Focus | `35%` | `~1.4 / yr` (~1 every 8-9 months) | `< 2` (max 3 total) | `4 months` |
| Adult — Explore Opportunities (`FocusScoutDeals`) | `75%` (+`20%` 2nd lead) | `~3.0–3.8 / yr` | `3` | `4 months` |
| Youth (`Age 10–17`, free Learning Grants) | `30%` | `~1.2 / yr` | `1` | `4 months` |
| Initial Adult Start (`Tick 0`) | `100%` (1 lead) | bootstrap | `3` | `4 months` |

## 7. Tweakable Balance Knobs Index

Edit any file below and run `make balance` to regenerate all charts and tables:

| System | File | Knobs / Constants | Current Values |
| --- | --- | --- | --- |
| City Wages & CoL | `packs/modern-2026/geography.yaml` | `median_formal_wage`, `cost_of_living_mult`, `rent_index`, `income_tax_rate`, `sector_bonuses` | NYC `$6,800` / Berlin `€4,100` / Lagos `₦450k` |
| Career Ladder | `packs/modern-2026/careers.yaml` | `min_education`, `wage_mult`, `bandwidth_cost`, `remote_tier` | `15..72` Edu, `0.72x..2.40x` Wage |
| Durable Items | `packs/modern-2026/items.yaml` | `base_price`, `upkeep_per_month`, `granted_modifiers` | 8 items, max `+26` Edu stacked |
| Merit Raises & Focus | `internal/systems/career/system.go` | Tapered raises `+5%`/`+3%`/`+2%` (`1.65x` role cap), `FocusUpskill` `+0.35/+0.75`, `FocusNetwork` `+0.60` | BLS/OECD calibrated |
| Living Costs & Stress | `internal/systems/household/system.go` | `0.34` rent / `0.28` food base, lifestyle tiers, `1.5 + 0.12*overload`, recovery rates, schooling `+0.30/mo` | `Frugal 0.72x..Luxury 2.50x`, `BWCap 100` |
| Business Scaling | `internal/systems/business/system.go` | `revMult` `[0.40, 3.20]`, GM `1.6x`, `headcount <= 250`, `Productivity [0.5, 2.5]`, `4x TTM EBITDA` | Corp tax `0.60 * income_tax` |
| Launch Risk & Cap | `internal/sim/commands_business.go` | `minSeed = 2x` wage, self-managed cap `2`, launch odds `[0.25, 0.92]`, `35%` sunk loss | Never 100% deterministic |
| Opportunity Pacing | `internal/systems/opportunities/system.go` | `normalSpawnChance`, `scoutSpawnChance`, `scoutSecondChance`, `youthSpawnChance`, `defaultExpiryTicks` | `0.35 / 0.75 / 0.20 / 0.30 / 4m` |
| Hidden RPG & Soft Caps | `internal/domain/modern/aptitude.go`, `internal/statsdb/aptitude.go` | `SoftCapFor`, `SoftCapGainMultiplier`, `EduRateMult`, `LuckOddsBias`, `PersonalBandwidthCap`, `TraitStressDelta` | `INT/PHY/CHA/WIL/LCK 1..20`, SoftCap `35..94`, floor `0.08` |
| Education, School Odds & Ladders | `internal/domain/modern/education.go`, `packs/modern-2026/careers.yaml` | `PrimaryEnrollChance`, `SecondaryEnrollChance`, `DegreeSpecFor`, `PromotionChance`, `LayoffHazard`, 24-role ladders + Scientist Track | UNESCO/ILO baselines, 4 degree tiers, 4 categorized Opportunity pools |

## 8. Open-Data Country Calibration Baselines (`worlddata.sqlite` v2)

Calibrated offline from UNESCO UIS (enrollment), ILOSTAT (child labour), WHO GHO (morbidity/life expectancy), USGS/NOAA (seismic hazard), and UNODC (violent crime) via `make ingest` (`tools/ingest`):

| Country | ISO3 | Primary School | Secondary School | Tertiary | Child Labour | WHO Illness Risk | USGS Seismic | UNODC Crime / 100k |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| United States | USA | 98.5% | 95.0% | 85.0% | 0.5% | 0.92x | 0.35 | 6.2 |
| Germany | DEU | 99.2% | 97.0% | 74.0% | 0.4% | 0.78x | 0.08 | 0.9 |
| Japan | JPN | 99.5% | 98.5% | 65.0% | 0.3% | 0.68x | 0.92 | 0.3 |
| Singapore | SGP | 99.5% | 99.0% | 90.0% | 0.2% | 0.70x | 0.10 | 0.2 |
| Turkey | TUR | 95.5% | 86.0% | 78.0% | 4.5% | 0.98x | 0.85 | 2.7 |
| Nigeria | NGA | 68.0% | 46.0% | 12.0% | 31.0% | 1.85x | 0.05 | 19.5 |

### Per-Country School Attendance Odds by Household Wealth (`PrimaryEnrollChance` / `SecondaryEnrollChance`)

| Country | Primary (Low-Income) | Primary (Middle) | Primary (Affluent) | Secondary (Low-Income) | Secondary (Middle) | Secondary (Private Plan) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| United States | 86.3% | 99.5% | 99.5% | 80.8% | 99.0% | 99.0% |
| Germany | 87.1% | 99.5% | 99.5% | 82.9% | 99.0% | 99.0% |
| Japan | 87.4% | 99.5% | 99.5% | 84.4% | 99.0% | 99.0% |
| Singapore | 87.4% | 99.5% | 99.5% | 84.9% | 99.0% | 99.0% |
| Turkey | 81.9% | 99.5% | 99.5% | 70.4% | 90.0% | 94.4% |
| Nigeria | 45.2% | 72.0% | 86.0% | 21.2% | 50.0% | 45.1% |
