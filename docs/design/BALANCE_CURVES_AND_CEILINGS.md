# Worldline Balance Curves & Ceilings

Auto-generated from live `packs/modern-2026` YAML definitions and simulation formulas via `make balance` (`tools/balance/main.go`).
Edit any parameter in the [Tweakable Balance Knobs Index](#7-tweakable-balance-knobs-index) and rerun `make balance` to refresh all charts and tables.

- **Pack SimHash**: `2f2f4f6e79e173cc`
- **Scope**: 6 countries, 8 cities, 175 careers, 8 sectors, 19 faculties, 73 durable items, 152 storylets

## 1. Career Income Ceilings by City (USD)

Job salary formula (`internal/sim/commands_modern.go`): `MonthlySalary = MedianFormalWage * WageMult * COLA * (CPI / Redenom)`, with BLS/OECD-calibrated seniority-tapered annual merit raises (`+5%` yrs 1–3, `+3%` yrs 4–7, `+2%` yrs 8+, hard-capped at `1.65x` role starting wage) when `Performance >= 70` (`internal/systems/career/system.go`).
Cross-border `Global Remote` roles apply a `0.85x` geo-COLA adjustment and are taxed at the character's tax residency country.

```mermaid
xychart-beta
    title "Monthly Gross Career Income by City (USD)"
    x-axis ["NYC", "Austin", "FRA", "SG", "Berlin", "Tokyo", "IST", "Lagos"]
    y-axis "Monthly Gross USD" 0 --> 70000
    bar [47600, 39200, 37283, 32388, 31196, 17733, 6400, 2032]
    line [65815, 54201, 51549, 44782, 43133, 24519, 8849, 2810]
    line [10064, 8288, 7883, 6848, 6596, 3749, 1353, 430]
    line [4896, 4032, 3835, 3331, 3209, 1824, 658, 209]
```

*Series*: **Bars** = Max Hiring Salary (`2.40x` Principal Architect); **Top line** = 10-Year Tapered Merit Peak (`2.40x * 1.384 = 3.32x`, role cap `1.65x = 3.96x`); **Middle line** = Mid-Career (`1.55x` Software Engineer); **Bottom line** = Entry (`0.72x` Retail Associate).

### City Salary & After-Tax Ceiling Table

| City | Country | Income Tax | Median Wage / mo | Entry Net / mo | Mid Net / mo | Max Hire Net / mo | 10y Peak Gross / yr | 10y Peak Net / yr | NYC Global Remote Net / mo |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| New York | USA | 28% | $6,800 | $3,525 | $7,246 | $34.3K | $789.8K | $568.6K | $34.3K |
| Austin | USA | 28% | $5,600 | $2,903 | $5,967 | $28.2K | $650.4K | $468.3K | $28.2K |
| Frankfurt | DEU | 36% | $5,326 | $2,454 | $5,045 | $23.9K | $618.6K | $395.9K | $25.9K |
| Singapore | SGP | 14% | $4,627 | $2,865 | $5,889 | $27.9K | $537.4K | $462.1K | $34.8K |
| Berlin | DEU | 36% | $4,457 | $2,054 | $4,221 | $20.0K | $517.6K | $331.3K | $25.9K |
| Tokyo | JPN | 30% | $2,533 | $1,277 | $2,625 | $12.4K | $294.2K | $206.0K | $28.3K |
| Istanbul | TUR | 24% | $914 | $500 | $1,028 | $4,864 | $106.2K | $80.7K | $30.7K |
| Lagos | NGA | 19% | $290 | $169 | $348 | $1,646 | $33.7K | $27.3K | $32.8K |

### Career Ladder Specifications (`packs/modern-2026/careers.yaml`)

| Career | Track | Grade | Degree | Min Edu | Wage Mult | Bandwidth | Remote Tier | NYC Gross / mo | Berlin Gross / mo | Lagos Gross / mo |
| --- | --- | --- | --- | ---: | ---: | ---: | --- | ---: | ---: | ---: |
| Pro Esports Rookie | `esports` | Entry | `-` | 15 | 1.05x | 50 | `global` | $7,140 | $4,679 | $305 |
| Pro Athlete (All-Star) | `sports` | IC · Senior | `-` | 15 | 4.50x | 56 | `onsite` | $30.6K | $20.1K | $1,306 |
| Generational Sports Legend | `sports` | IC · Lead | `-` | 15 | 7.00x | 56 | `onsite` | $47.6K | $31.2K | $2,032 |
| Pro Athlete (Rookie / League Trial) | `sports` | Entry | `-` | 15 | 1.40x | 52 | `onsite` | $9,520 | $6,239 | $406 |
| Pro Athlete (Starter) | `sports` | Middle | `-` | 15 | 2.60x | 54 | `onsite` | $17.7K | $11.6K | $755 |
| Retail Associate | `consumer` | Entry | `-` | 15 | 0.72x | 42 | `onsite` | $4,896 | $3,209 | $209 |
| Line Cook / Barista | `hospitality` | Entry | `-` | 16 | 0.74x | 44 | `onsite` | $5,032 | $3,298 | $215 |
| Apprentice Tradesperson | `trades` | Entry | `-` | 18 | 0.86x | 45 | `onsite` | $5,848 | $3,833 | $250 |
| Pro Esports Starter | `esports` | Middle | `-` | 18 | 1.95x | 52 | `global` | $13.3K | $8,690 | $566 |
| Enlisted Military Specialist | `military` | Entry | `-` | 20 | 0.86x | 48 | `onsite` | $5,848 | $3,833 | $250 |
| Esports World Finalist | `esports` | IC · Senior | `-` | 20 | 3.40x | 54 | `global` | $23.1K | $15.2K | $987 |
| Leasing Coordinator | `real_estate` | Entry | `-` | 20 | 0.80x | 40 | `onsite` | $5,440 | $3,565 | $232 |
| Retail Bank Specialist | `finance` | Entry | `-` | 22 | 0.82x | 42 | `onsite` | $5,576 | $3,654 | $238 |
| Esports Hall of Famer | `esports` | IC · Lead | `-` | 22 | 5.20x | 52 | `global` | $35.4K | $23.2K | $1,510 |
| AgriTech Field Technician | `agritech` | Entry | `vocational` | 22 | 0.86x | 46 | `onsite` | $5,848 | $3,833 | $250 |
| Indie Creator / Artist | `creative` | Entry | `-` | 22 | 0.95x | 40 | `global` | $6,460 | $4,234 | $276 |
| IT Support Technician | `tech` | Entry | `vocational` | 24 | 0.85x | 42 | `onsite` | $5,780 | $3,788 | $247 |
| Youth & Academy Coach | `coaching` | Entry | `-` | 25 | 1.05x | 42 | `onsite` | $7,140 | $4,679 | $305 |
| Paramedic & EMT Responder | `public_safety` | Entry | `vocational` | 26 | 0.92x | 48 | `onsite` | $6,256 | $4,100 | $267 |
| Energy Field Technician | `energy` | Entry | `vocational` | 28 | 1.05x | 45 | `onsite` | $7,140 | $4,679 | $305 |
| Deck Cadet | `transport` | Entry | `vocational` | 30 | 0.95x | 46 | `onsite` | $6,460 | $4,234 | $276 |
| Defense Systems Technician | `defense` | Entry | `vocational` | 30 | 0.98x | 44 | `onsite` | $6,664 | $4,367 | $285 |
| Firefighter & Rescue Specialist | `public_safety` | Middle | `vocational` | 30 | 1.06x | 48 | `onsite` | $7,208 | $4,724 | $308 |
| Hotel Front Desk Lead | `hospitality` | Middle | `vocational` | 30 | 0.96x | 44 | `onsite` | $6,528 | $4,278 | $279 |
| National Chess Master | `strategy` | Entry | `-` | 30 | 1.15x | 42 | `global` | $7,820 | $5,125 | $334 |
| Published Author / Touring Musician | `creative` | Middle | `-` | 30 | 1.65x | 44 | `global` | $11.2K | $7,353 | $479 |
| Sous Chef | `hospitality` | IC · Middle | `vocational` | 30 | 1.04x | 48 | `onsite` | $7,072 | $4,635 | $302 |
| Registered Clinical Nurse | `medicine` | Entry | `vocational` | 32 | 0.98x | 46 | `onsite` | $6,664 | $4,367 | $285 |
| Club Head Coach | `coaching` | Mgmt · Middle | `-` | 32 | 1.75x | 48 | `onsite` | $11.9K | $7,799 | $508 |
| Licensed Master Electrician | `trades` | IC · Middle | `vocational` | 32 | 1.18x | 46 | `onsite` | $8,024 | $5,259 | $343 |
| Paralegal Specialist | `law` | Entry | `vocational` | 32 | 0.92x | 44 | `onsite` | $6,256 | $4,100 | $267 |
| Police Patrol Officer | `public_safety` | Middle | `vocational` | 32 | 1.14x | 48 | `onsite` | $7,752 | $5,080 | $331 |
| Store Manager | `consumer` | Mgmt · Middle | `-` | 32 | 1.15x | 46 | `onsite` | $7,820 | $5,125 | $334 |
| CNC Precision Machinist | `trades` | IC · Middle | `vocational` | 34 | 1.22x | 46 | `onsite` | $8,296 | $5,437 | $354 |
| Non-Commissioned Officer | `military` | Middle | `vocational` | 34 | 1.18x | 50 | `onsite` | $8,024 | $5,259 | $343 |
| Open Source Maintainer | `tech` | IC · Middle | `-` | 34 | 1.38x | 44 | `global` | $9,384 | $6,150 | $401 |
| Rail Operations Dispatcher | `transport` | Entry | `vocational` | 34 | 1.04x | 46 | `onsite` | $7,072 | $4,635 | $302 |
| Property Manager | `real_estate` | Middle | `-` | 35 | 1.18x | 40 | `onsite` | $8,024 | $5,259 | $343 |
| Civic Policy Coordinator | `policy` | Entry | `bachelors` | 36 | 0.94x | 42 | `onsite` | $6,392 | $4,189 | $273 |
| Junior Educator | `education` | Entry | `bachelors` | 36 | 0.90x | 42 | `onsite` | $6,120 | $4,011 | $261 |
| Junior News Reporter | `media` | Entry | `bachelors` | 36 | 0.90x | 44 | `domestic` | $6,120 | $4,011 | $261 |
| Acclaimed Creative Director | `creative` | IC · Senior | `-` | 38 | 2.45x | 48 | `global` | $16.7K | $10.9K | $711 |
| Junior Software Developer | `tech` | Middle | `bachelors` | 38 | 1.15x | 44 | `domestic` | $7,820 | $5,125 | $334 |
| National Team Head Coach | `coaching` | Mgmt · Senior | `-` | 38 | 2.50x | 52 | `domestic` | $17.0K | $11.1K | $726 |
| Chess Grandmaster (GM) | `strategy` | IC · Middle | `-` | 40 | 1.85x | 46 | `global` | $12.6K | $8,245 | $537 |
| Flight Cadet / Second Officer | `transport` | Middle | `vocational` | 40 | 1.15x | 46 | `onsite` | $7,820 | $5,125 | $334 |
| Junior Financial Analyst | `finance` | Middle | `bachelors` | 40 | 1.22x | 48 | `domestic` | $8,296 | $5,437 | $354 |
| Brand & Media Strategist | `consumer` | IC · Middle | `bachelors` | 40 | 1.22x | 44 | `regional` | $8,296 | $5,437 | $354 |
| Bug Bounty Security Researcher | `tech` | IC · Senior | `-` | 42 | 1.95x | 46 | `global` | $13.3K | $8,690 | $566 |
| Cultural Icon | `creative` | IC · Lead | `-` | 42 | 3.40x | 46 | `global` | $23.1K | $15.2K | $987 |
| Data Analyst | `tech` | Middle | `bachelors` | 42 | 1.24x | 44 | `regional` | $8,432 | $5,526 | $360 |
| Staff Accountant | `finance` | Middle | `bachelors` | 42 | 1.18x | 46 | `domestic` | $8,024 | $5,259 | $343 |
| Product UX Designer | `tech` | Middle | `bachelors` | 42 | 1.26x | 44 | `regional` | $8,568 | $5,615 | $366 |
| Compliance & Legal Analyst | `law` | Middle | `bachelors` | 44 | 1.24x | 46 | `domestic` | $8,432 | $5,526 | $360 |
| Event Operations Manager | `hospitality` | Mgmt · Senior | `bachelors` | 44 | 1.34x | 48 | `domestic` | $9,112 | $5,972 | $389 |
| Master Trades Specialist | `trades` | IC · Senior | `vocational` | 44 | 1.56x | 48 | `onsite` | $10.6K | $6,952 | $453 |
| Precision Agronomist | `agritech` | Middle | `bachelors` | 44 | 1.28x | 46 | `onsite` | $8,704 | $5,704 | $372 |
| Research Assistant | `science` | Entry | `bachelors` | 44 | 0.95x | 44 | `onsite` | $6,460 | $4,234 | $276 |
| Cybersecurity Analyst | `tech` | Middle | `bachelors` | 44 | 1.38x | 46 | `regional` | $9,384 | $6,150 | $401 |
| Ship Navigation Officer | `transport` | Middle | `vocational` | 44 | 1.36x | 48 | `onsite` | $9,248 | $6,061 | $395 |
| World Chess Championship Contender | `strategy` | IC · Senior | `-` | 45 | 2.40x | 48 | `global` | $16.3K | $10.7K | $697 |
| Executive Chef | `hospitality` | IC · Lead | `vocational` | 46 | 1.64x | 52 | `onsite` | $11.2K | $7,309 | $476 |
| Journalist & Correspondent | `media` | Middle | `bachelors` | 46 | 1.24x | 46 | `regional` | $8,432 | $5,526 | $360 |
| Junior Defense Systems Analyst | `defense` | Middle | `bachelors` | 46 | 1.28x | 46 | `domestic` | $8,704 | $5,704 | $372 |
| Power Plant Engineer | `energy` | Middle | `bachelors` | 46 | 1.50x | 46 | `onsite` | $10.2K | $6,685 | $435 |
| Public Policy Analyst | `policy` | Middle | `bachelors` | 46 | 1.25x | 44 | `domestic` | $8,500 | $5,571 | $363 |
| Project Architect | `real_estate` | Middle | `bachelors` | 46 | 1.28x | 46 | `domestic` | $8,704 | $5,704 | $372 |
| Licensed School Teacher | `education` | Middle | `bachelors` | 46 | 1.18x | 44 | `onsite` | $8,024 | $5,259 | $343 |
| Air Traffic Controller | `transport` | Middle | `vocational` | 48 | 1.88x | 52 | `onsite` | $12.8K | $8,378 | $546 |
| Business Analyst Consultant | `finance` | Middle | `bachelors` | 48 | 1.36x | 50 | `regional` | $9,248 | $6,061 | $395 |
| Criminal Investigator | `public_safety` | IC · Senior | `bachelors` | 48 | 1.54x | 50 | `onsite` | $10.5K | $6,863 | $447 |
| Senior Clinical Nurse Specialist | `medicine` | IC · Middle | `bachelors` | 48 | 1.38x | 46 | `onsite` | $9,384 | $6,150 | $401 |
| Software Engineer | `tech` | Senior | `bachelors` | 48 | 1.48x | 46 | `regional` | $10.1K | $6,596 | $430 |
| Broadcast & Video Producer | `media` | IC · Senior | `bachelors` | 48 | 1.46x | 48 | `regional` | $9,928 | $6,507 | $424 |
| Commissioned Officer | `military` | Mgmt · Senior | `bachelors` | 50 | 1.68x | 52 | `onsite` | $11.4K | $7,487 | $488 |
| Indie Technology Fellow | `tech` | IC · Lead | `-` | 50 | 2.85x | 46 | `global` | $19.4K | $12.7K | $827 |
| Commercial First Officer | `transport` | Senior | `vocational` | 52 | 1.80x | 48 | `onsite` | $12.2K | $8,022 | $523 |
| Environmental Systems Engineer | `agritech` | IC · Senior | `bachelors` | 52 | 1.52x | 46 | `domestic` | $10.3K | $6,774 | $441 |
| Financial Associate | `finance` | Senior | `bachelors` | 52 | 1.58x | 50 | `domestic` | $10.7K | $7,041 | $459 |
| Industrial Plant Superintendent | `trades` | Mgmt · Lead | `vocational` | 52 | 1.92x | 50 | `onsite` | $13.1K | $8,557 | $557 |
| Junior Legal Associate | `law` | Middle | `professional` | 52 | 1.32x | 50 | `domestic` | $8,976 | $5,883 | $383 |
| Site Reliability Engineer | `tech` | IC · Senior | `bachelors` | 52 | 1.66x | 48 | `global` | $11.3K | $7,398 | $482 |
| Data Scientist | `tech` | IC · Senior | `bachelors` | 54 | 1.62x | 48 | `global` | $11.0K | $7,220 | $470 |
| Emergency Battalion Chief | `public_safety` | Mgmt · Lead | `bachelors` | 54 | 1.88x | 52 | `onsite` | $12.8K | $8,378 | $546 |
| Product Manager | `tech` | Mgmt · Senior | `bachelors` | 54 | 1.68x | 48 | `regional` | $11.4K | $7,487 | $488 |
| Research Associate | `science` | Middle | `masters` | 54 | 1.22x | 45 | `domestic` | $8,296 | $5,437 | $354 |
| Principal Property Appraiser | `real_estate` | IC · Senior | `bachelors` | 54 | 1.75x | 44 | `domestic` | $11.9K | $7,799 | $508 |
| Chartered Structural Engineer | `real_estate` | IC · Senior | `bachelors` | 54 | 1.72x | 48 | `domestic` | $11.7K | $7,665 | $499 |
| Film Director & Showrunner | `media` | IC · Lead | `bachelors` | 56 | 2.18x | 52 | `global` | $14.8K | $9,715 | $633 |
| Hotel General Manager | `hospitality` | Mgmt · Lead | `bachelors` | 56 | 1.88x | 52 | `onsite` | $12.8K | $8,378 | $546 |
| Licensed Clinical Pharmacist | `medicine` | Senior | `bachelors` | 56 | 1.62x | 46 | `onsite` | $11.0K | $7,220 | $470 |
| Real Estate Director | `real_estate` | Mgmt · Lead | `mba` | 56 | 1.95x | 48 | `domestic` | $13.3K | $8,690 | $566 |
| Senior Educator & Curriculum Lead | `education` | IC · Senior | `bachelors` | 56 | 1.48x | 45 | `domestic` | $10.1K | $6,596 | $430 |
| Tech Team Lead | `tech` | Mgmt · Lead | `bachelors` | 56 | 1.85x | 50 | `regional` | $12.6K | $8,245 | $537 |
| Construction Director | `trades` | Mgmt · Executive | `bachelors` | 58 | 2.24x | 52 | `onsite` | $15.2K | $9,983 | $650 |
| Defense Systems Engineer | `defense` | Senior | `bachelors` | 58 | 1.70x | 50 | `domestic` | $11.6K | $7,576 | $494 |
| Foreign Service Officer | `policy` | Senior | `bachelors` | 58 | 1.65x | 48 | `regional` | $11.2K | $7,353 | $479 |
| Licensed Registered Architect | `real_estate` | Senior | `bachelors` | 58 | 1.74x | 48 | `domestic` | $11.8K | $7,754 | $505 |
| Medical Resident | `medicine` | Middle | `professional` | 58 | 1.18x | 54 | `onsite` | $8,024 | $5,259 | $343 |
| Merchant Marine Captain | `transport` | Mgmt · Lead | `bachelors` | 58 | 2.12x | 52 | `onsite` | $14.4K | $9,448 | $615 |
| Principal Brand Architect | `consumer` | IC · Senior | `bachelors` | 58 | 1.95x | 48 | `global` | $13.3K | $8,690 | $566 |
| VP of Regional Operations | `consumer` | Mgmt · Senior | `mba` | 58 | 1.98x | 52 | `domestic` | $13.5K | $8,824 | $575 |
| Senior Air Traffic Supervisor | `transport` | IC · Senior | `bachelors` | 58 | 2.28x | 52 | `onsite` | $15.5K | $10.2K | $662 |
| Senior Managing Editor | `media` | Mgmt · Lead | `bachelors` | 58 | 1.82x | 50 | `regional` | $12.4K | $8,111 | $528 |
| Senior Software Engineer | `tech` | IC · Lead | `bachelors` | 58 | 1.82x | 48 | `regional` | $12.4K | $8,111 | $528 |
| Licensed Clinical Psychologist | `medicine` | IC · Senior | `masters` | 60 | 1.68x | 44 | `domestic` | $11.4K | $7,487 | $488 |
| Corporate Finance Manager | `finance` | Mgmt · Lead | `bachelors` | 60 | 1.92x | 52 | `domestic` | $13.1K | $8,557 | $557 |
| Licensed Attorney / Associate | `law` | Senior | `professional` | 60 | 1.75x | 52 | `domestic` | $11.9K | $7,799 | $508 |
| Nurse Practitioner | `medicine` | IC · Senior | `masters` | 60 | 1.94x | 48 | `onsite` | $13.2K | $8,646 | $563 |
| Senior CPA Auditor | `finance` | IC · Lead | `bachelors` | 60 | 1.78x | 50 | `domestic` | $12.1K | $7,933 | $517 |
| University Lecturer | `education` | IC · Senior | `masters` | 60 | 1.56x | 46 | `domestic` | $10.6K | $6,952 | $453 |
| Veterinary Surgeon | `medicine` | Senior | `masters` | 60 | 1.65x | 48 | `onsite` | $11.2K | $7,353 | $479 |
| Airline Captain | `transport` | IC · Lead | `vocational` | 62 | 2.55x | 50 | `onsite` | $17.3K | $11.4K | $740 |
| Security Architect | `tech` | IC · Lead | `bachelors` | 62 | 1.92x | 50 | `global` | $13.1K | $8,557 | $557 |
| Senior Quantitative Analyst | `finance` | IC · Lead | `masters` | 62 | 1.95x | 50 | `regional` | $13.3K | $8,690 | $566 |
| Biotech Crop Scientist | `agritech` | IC · Lead | `masters` | 64 | 1.92x | 48 | `domestic` | $13.1K | $8,557 | $557 |
| Energy Operations Director | `energy` | Mgmt · Senior | `bachelors` | 64 | 2.25x | 52 | `domestic` | $15.3K | $10.0K | $653 |
| Engineering Manager | `tech` | Mgmt · Executive | `bachelors` | 64 | 2.20x | 54 | `regional` | $15.0K | $9,804 | $639 |
| Management Consultant | `finance` | IC · Lead | `mba` | 64 | 1.96x | 54 | `regional` | $13.3K | $8,735 | $569 |
| Machine Learning Engineer | `tech` | IC · Lead | `masters` | 64 | 2.05x | 50 | `global` | $13.9K | $9,136 | $595 |
| Postdoctoral Researcher | `science` | Senior | `phd` | 64 | 1.45x | 46 | `regional` | $9,860 | $6,462 | $421 |
| Principal Grid Architect | `energy` | IC · Senior | `bachelors` | 64 | 2.10x | 48 | `domestic` | $14.3K | $9,359 | $610 |
| Attending Physician | `medicine` | Senior | `professional` | 66 | 1.95x | 50 | `onsite` | $13.3K | $8,690 | $566 |
| Finance Director | `finance` | Mgmt · Executive | `mba` | 66 | 2.28x | 54 | `regional` | $15.5K | $10.2K | $662 |
| VP of Hospitality Group | `hospitality` | Mgmt · Executive | `masters` | 66 | 2.38x | 54 | `regional` | $16.2K | $10.6K | $691 |
| Director of Pharmacy | `medicine` | Mgmt · Lead | `masters` | 66 | 2.18x | 50 | `onsite` | $14.8K | $9,715 | $633 |
| Police Commissioner | `public_safety` | Mgmt · Executive | `masters` | 66 | 2.28x | 54 | `onsite` | $15.5K | $10.2K | $662 |
| Principal Product Designer | `tech` | IC · Executive | `bachelors` | 66 | 2.18x | 50 | `global` | $14.8K | $9,715 | $633 |
| School Principal | `education` | Mgmt · Lead | `masters` | 66 | 1.88x | 50 | `onsite` | $12.8K | $8,378 | $546 |
| Staff Software Engineer | `tech` | IC · Executive | `bachelors` | 66 | 2.15x | 50 | `global` | $14.6K | $9,582 | $624 |
| Chief Media Officer | `media` | Mgmt · Executive | `masters` | 68 | 2.52x | 54 | `global` | $17.1K | $11.2K | $732 |
| Cloud Platform Architect | `tech` | IC · Executive | `bachelors` | 68 | 2.25x | 50 | `global` | $15.3K | $10.0K | $653 |
| Dental Surgeon | `medicine` | IC · Lead | `professional` | 68 | 2.25x | 48 | `onsite` | $15.3K | $10.0K | $653 |
| Director of Nursing | `medicine` | Mgmt · Lead | `masters` | 68 | 2.28x | 52 | `onsite` | $15.5K | $10.2K | $662 |
| Fleet Operations Director | `transport` | Mgmt · Executive | `bachelors` | 68 | 2.70x | 52 | `domestic` | $18.4K | $12.0K | $784 |
| Head of Legal Practice | `law` | Mgmt · Lead | `professional` | 68 | 2.30x | 54 | `domestic` | $15.6K | $10.2K | $668 |
| Principal Building Architect | `real_estate` | IC · Lead | `bachelors` | 68 | 2.25x | 50 | `regional` | $15.3K | $10.0K | $653 |
| Senior Clinical Psychologist | `medicine` | IC · Lead | `masters` | 68 | 2.05x | 46 | `domestic` | $13.9K | $9,136 | $595 |
| Senior Command Officer | `military` | Mgmt · Executive | `masters` | 68 | 2.38x | 56 | `onsite` | $16.2K | $10.6K | $691 |
| Senior Diplomat | `policy` | IC · Lead | `masters` | 68 | 2.15x | 50 | `regional` | $14.6K | $9,582 | $624 |
| Senior Trial Counsel | `law` | IC · Lead | `professional` | 68 | 2.22x | 52 | `domestic` | $15.1K | $9,893 | $645 |
| Chief Commercial Officer | `consumer` | Mgmt · Lead | `mba` | 70 | 2.55x | 56 | `regional` | $17.3K | $11.4K | $740 |
| Chief Veterinary Officer | `medicine` | Mgmt · Lead | `masters` | 70 | 2.15x | 50 | `onsite` | $14.6K | $9,582 | $624 |
| Defense Program Director | `defense` | Mgmt · Lead | `masters` | 70 | 2.40x | 56 | `domestic` | $16.3K | $10.7K | $697 |
| Director of Engineering | `tech` | Mgmt · Executive | `bachelors` | 70 | 2.55x | 56 | `global` | $17.3K | $11.4K | $740 |
| Head of Clinical Department | `medicine` | Mgmt · Lead | `professional` | 70 | 2.40x | 54 | `onsite` | $16.3K | $10.7K | $697 |
| National Transit Director | `transport` | Mgmt · Executive | `masters` | 70 | 2.52x | 54 | `domestic` | $17.1K | $11.2K | $732 |
| AgriTech & Sustainability Director | `agritech` | Mgmt · Executive | `masters` | 72 | 2.46x | 52 | `regional` | $16.7K | $11.0K | $714 |
| CPA Audit Partner | `finance` | Mgmt · Executive | `masters` | 72 | 2.68x | 56 | `regional` | $18.2K | $11.9K | $778 |
| Chief Grid Engineer | `energy` | IC · Lead | `masters` | 72 | 2.45x | 50 | `domestic` | $16.7K | $10.9K | $711 |
| Principal Investigator | `science` | Mgmt · Lead | `phd` | 72 | 1.95x | 50 | `global` | $13.3K | $8,690 | $566 |
| Principal Investment Strategist | `finance` | IC · Executive | `masters` | 72 | 2.45x | 52 | `global` | $16.7K | $10.9K | $711 |
| Staff Research Scientist | `science` | IC · Lead | `phd` | 72 | 1.92x | 48 | `global` | $13.1K | $8,557 | $557 |
| University Professor | `education` | IC · Lead | `phd` | 72 | 2.02x | 48 | `domestic` | $13.7K | $9,002 | $586 |
| Urban Planning Director | `real_estate` | Mgmt · Executive | `masters` | 72 | 2.48x | 52 | `domestic` | $16.9K | $11.1K | $720 |
| Behavioral Health Director | `medicine` | Mgmt · Executive | `phd` | 74 | 2.45x | 50 | `domestic` | $16.7K | $10.9K | $711 |
| Chief Defense Architect | `defense` | IC · Lead | `masters` | 74 | 2.45x | 54 | `domestic` | $16.7K | $10.9K | $711 |
| Chief Information Security Officer | `tech` | Mgmt · Executive | `masters` | 74 | 2.72x | 56 | `global` | $18.5K | $12.1K | $790 |
| Dental Practice Director | `medicine` | Mgmt · Executive | `professional` | 74 | 2.65x | 52 | `onsite` | $18.0K | $11.8K | $769 |
| Principal Systems Architect | `tech` | IC · Executive | `bachelors` | 74 | 2.50x | 52 | `global` | $17.0K | $11.1K | $726 |
| Senior Consultant Physician | `medicine` | IC · Lead | `professional` | 74 | 2.45x | 52 | `onsite` | $16.7K | $10.9K | $711 |
| VP Energy Transition | `energy` | Mgmt · Lead | `masters` | 74 | 2.62x | 54 | `regional` | $17.8K | $11.7K | $761 |
| VP of Corporate Finance | `finance` | Mgmt · Executive | `mba` | 74 | 2.75x | 56 | `regional` | $18.7K | $12.3K | $798 |
| AI Research Lead | `tech` | IC · Executive | `phd` | 76 | 2.75x | 54 | `global` | $18.7K | $12.3K | $798 |
| Ambassador / Policy Director | `policy` | Mgmt · Executive | `masters` | 76 | 2.65x | 54 | `global` | $18.0K | $11.8K | $769 |
| Senior Consulting Partner | `finance` | Mgmt · Executive | `mba` | 76 | 2.88x | 58 | `global` | $19.6K | $12.8K | $836 |
| Managing Law Partner | `law` | Mgmt · Executive | `professional` | 76 | 2.95x | 58 | `regional` | $20.1K | $13.1K | $856 |
| Principal Appellate Counsel | `law` | IC · Executive | `professional` | 76 | 2.60x | 52 | `regional` | $17.7K | $11.6K | $755 |
| VP of Engineering | `tech` | Mgmt · Executive | `bachelors` | 76 | 2.85x | 58 | `global` | $19.4K | $12.7K | $827 |
| Aerospace Systems Director | `defense` | Mgmt · Executive | `masters` | 78 | 2.78x | 56 | `domestic` | $18.9K | $12.4K | $807 |
| Chief Medical Officer | `medicine` | Mgmt · Executive | `professional` | 78 | 2.90x | 56 | `domestic` | $19.7K | $12.9K | $842 |
| University Dean | `education` | Mgmt · Executive | `phd` | 78 | 2.38x | 52 | `domestic` | $16.2K | $10.6K | $691 |
| Principal Clinical Specialist | `medicine` | IC · Executive | `professional` | 80 | 2.80x | 52 | `onsite` | $19.0K | $12.5K | $813 |
| Research Lab Director | `science` | Mgmt · Executive | `phd` | 80 | 2.55x | 54 | `global` | $17.3K | $11.4K | $740 |
| Distinguished Research Fellow | `science` | IC · Executive | `phd` | 82 | 2.45x | 48 | `global` | $16.7K | $10.9K | $711 |

## 2. Living Costs vs Net Income by City & Lifestyle

Computed directly via `household.EstimateMonthlyLivingCost` (`internal/systems/household/system.go`): `Rent = 0.34 * clamp(RentIndex, 0.70, 1.85) * HouseTier * MedianWage`, `Living = 0.28 * clamp(CoL, 0.70, 1.85) * FoodTier * MedianWage`. Owning a primary home reduces the housing factor by `75%` (`HouseTier *= 0.25`).

```mermaid
xychart-beta
    title "Monthly Living Expenses vs Mid-Career Net Income (USD)"
    x-axis ["NYC", "Austin", "FRA", "SG", "Berlin", "Tokyo", "IST", "Lagos"]
    y-axis "USD per Month" 0 --> 18000
    bar [6650, 3646, 3897, 4238, 2901, 1685, 397, 126]
    line [16331, 8949, 9565, 10408, 7122, 4134, 974, 309]
    line [7246, 5967, 5045, 5889, 4221, 2625, 1028, 348]
```

*Series*: **Bars** = Modest Monthly Living Cost (renter); **Line 1** = Luxury Monthly Living Cost; **Line 2** = Software Engineer (`1.55x`) After-Tax Net Monthly Income.

| City | Frugal / mo | Modest / mo | Modest (Owner) / mo | Comfortable / mo | Luxury / mo | Entry Net - Frugal | Mid Net - Modest | Max Net - Luxury |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| New York | $4,877 | $6,650 | $3,876 | $9,828 | $16.3K | -$1,352 | +$596 | +$17.9K |
| Austin | $2,674 | $3,646 | $2,146 | $5,386 | $8,949 | +$229 | +$2,322 | +$19.3K |
| Frankfurt | $2,858 | $3,897 | $2,294 | $5,757 | $9,565 | -$404 | +$1,148 | +$14.3K |
| Singapore | $3,108 | $4,238 | $2,468 | $6,263 | $10.4K | -$243 | +$1,651 | +$17.4K |
| Berlin | $2,128 | $2,901 | $1,708 | $4,286 | $7,122 | -$75 | +$1,320 | +$12.8K |
| Tokyo | $1,236 | $1,685 | $1,006 | $2,488 | $4,134 | +$40 | +$940 | +$8,280 |
| Istanbul | $291 | $397 | $234 | $586 | $974 | +$209 | +$632 | +$3,890 |
| Lagos | $92 | $126 | $74 | $186 | $309 | +$77 | +$222 | +$1,337 |

## 3. Business Cashflow & Equity Exit Ceilings (`4x TTM EBITDA`)

Simulated from exact `internal/systems/business/system.go` formulas: `Payroll = Headcount * MedianWage + (1.6 * MedianWage if GM)`, `RevMult = clamp((1.15 + 2*GDP + SectorBonus) * Productivity * PriceMult * MktBoost - 0.0005*Headcount, 0.40, 3.20)`, corporate tax `= 0.60 * Country.IncomeTaxRate`, and anti-spike `EquityValue = 4 * CappedTTM_EBITDA + Cash - Debt` (`business.ComputeEquityValue`).
Hard limits: Headcount `1..250`, Productivity `0.50..2.50`, max `2` self-managed businesses (`!HasGM`), unlimited GM-managed businesses, launch success odds clamped `[25%, 92%]`.

```mermaid
xychart-beta
    title "Mature Business Monthly Owner Dividend Ceiling (USD Thousands, Prod=2.5, GM Hired)"
    x-axis ["4 emp", "10 emp", "25 emp", "50 emp", "100 emp", "250 emp"]
    y-axis "Monthly Dividend ($K USD)" 0 --> 3500
    bar [41, 115, 302, 613, 1236, 3103]
    line [25, 71, 187, 379, 763, 1916]
    line [2, 5, 14, 28, 56, 141]
```

*Series*: **Bars** = NYC Tech; **Upper Line** = Berlin Tech; **Lower Line** = Lagos Energy (all at max `Productivity=2.5`, `Reinvest=0%` harvest mode, `HasGM=true`).

```mermaid
xychart-beta
    title "Mature Business Exit Valuation Ceiling (4x TTM EBITDA, $M USD)"
    x-axis ["4 emp", "10 emp", "25 emp", "50 emp", "100 emp", "250 emp"]
    y-axis "Exit Value ($M USD)" 0 --> 200
    bar [2.4, 6.7, 17.4, 35.4, 71.3, 179.0]
    line [1.5, 4.4, 11.4, 23.2, 46.7, 117.3]
```

*Series*: **Bars** = NYC Tech Exit (`$M USD`); **Line** = Berlin Tech Exit (`$M USD`).

### Business Scaling Table (GM Hired, 0% Reinvest Harvest, Neutral Pricing/Marketing)

| Benchmark | Seed Floor (`2x`) | GM Pay / mo | Headcount | Base Net / mo (`P=1.0`) | Base Exit (`4x`) | Peak Net / mo (`P=2.5`) | Peak Exit (`4x`) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| NYC Tech | $13.6K | $10.9K | 4 | $0 | $0 | $40.7K | $2.35M |
| NYC Tech | $13.6K | $10.9K | 10 | $10.6K | $610.4K | $115.4K | $6.66M |
| NYC Tech | $13.6K | $10.9K | 25 | $39.0K | $2.25M | $302.1K | $17.43M |
| NYC Tech | $13.6K | $10.9K | 50 | $83.4K | $4.81M | $613.3K | $35.38M |
| NYC Tech | $13.6K | $10.9K | 100 | $161.8K | $9.34M | $1.24M | $71.29M |
| NYC Tech | $13.6K | $10.9K | 250 | $312.0K | $18.00M | $3.10M | $179.00M |
| Berlin Tech | $8,913 | $7,130 | 4 | $0 | $0 | $25.2K | $1.54M |
| Berlin Tech | $8,913 | $7,130 | 10 | $6,604 | $404.3K | $71.3K | $4.36M |
| Berlin Tech | $8,913 | $7,130 | 25 | $24.2K | $1.48M | $186.6K | $11.42M |
| Berlin Tech | $8,913 | $7,130 | 50 | $51.9K | $3.18M | $378.7K | $23.19M |
| Berlin Tech | $8,913 | $7,130 | 100 | $100.6K | $6.16M | $763.1K | $46.72M |
| Berlin Tech | $8,913 | $7,130 | 250 | $194.4K | $11.90M | $1.92M | $117.31M |
| Lagos Energy | $581 | $465 | 4 | $0 | $0 | $1,852 | $100.3K |
| Lagos Energy | $581 | $465 | 10 | $604 | $32.7K | $5,247 | $284.3K |
| Lagos Energy | $581 | $465 | 25 | $2,080 | $112.7K | $13.7K | $744.2K |
| Lagos Energy | $581 | $465 | 50 | $4,411 | $239.0K | $27.9K | $1.51M |
| Lagos Energy | $581 | $465 | 100 | $8,591 | $465.4K | $56.2K | $3.04M |
| Lagos Energy | $581 | $465 | 250 | $17.3K | $935.8K | $141.1K | $7.64M |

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

### Durable Item, Credential & Plan Matrix (`packs/modern-2026/items.yaml`)

| Item | Surface | Pricing | Price (USD) | Monthly Upkeep | Functional Effects & Stat Modifiers |
| --- | --- | --- | ---: | ---: | --- |
| Basic Catastrophic Health Plan | `subscription` | `local_ppp` | $0 | $160 | -40% MedCost |
| Concierge Physician Retainer | `subscription` | `local_ppp` | $0 | $2,800 | -78% MedCost |
| Executive Coaching | `subscription` | `local_ppp` | $0 | $650 | +4 Rep, +0.50/mo Perf |
| Athletic & Recovery Club | `subscription` | `local_ppp` | $0 | $350 | -0.6 AmbientStress |
| Health Plan Plus | `subscription` | `local_ppp` | $0 | $380 | -70% MedCost |
| Personal Trainer & Nutritionist | `subscription` | `local_ppp` | $0 | $1,400 | Tags: personal_trainer, health_wellness |
| Private Chef & Housekeeper | `subscription` | `local_ppp` | $0 | $6,500 | -0.9 AmbientStress |
| Executive Security Detail | `subscription` | `local_ppp` | $0 | $12.0K | -0.7 AmbientStress |
| Private Wealth Management | `subscription` | `local_ppp` | $0 | $5,500 | Tags: wealth_manager |
| Home & Contents Insurance | `subscription` | `local_ppp` | $0 | $45 | Tags: property_insured |
| Tax & Legal Counsel Retainer | `subscription` | `local_ppp` | $0 | $320 | Tags: retained_counsel |
| Term Life Insurance | `subscription` | `local_ppp` | $0 | $55 | Tags: term_life_insured |
| Monthly City Transit Pass | `subscription` | `local_ppp` | $0 | $95 | -3 BW Commute, -1.0 AmbientStress |
| Heavyweight Martial Arts Gi & Mats | `store` | `regional_indexed` | $180 | $2 | Tags: fitness_gear |
| Athletic Training Kit | `store` | `regional_indexed` | $220 | $8 | -1.0 AmbientStress |
| City Commuter Bicycle | `store` | `regional_indexed` | $350 | $5 | -2 BW Commute |
| Cloud & Security Cert | `credential` | `exam_fee` | $350 | $0 | +2 Rep, +10% Freelance |
| Driver's License | `credential` | `exam_fee` | $350 | $0 | +1 Rep |
| Robotics & Maker Kit | `store` | `global_hardware` | $360 | $10 | +4% Study |
| State Teaching Certification | `credential` | `exam_fee` | $380 | $0 | +3 Rep |
| Used Laptop | `store` | `global_hardware` | $380 | $0 | +6% Study, -1 BW Remote |
| Commercial Trade & Safety Ticket | `credential` | `exam_fee` | $450 | $0 | +2 Rep, +15% Freelance |
| Ergonomic Desk & Chair | `store` | `regional_indexed` | $480 | $0 | -2 BW Remote, -1.5 AmbientStress |
| Studio Instrument & Audio Kit | `store` | `regional_indexed` | $480 | $6 | Tags: arts_gear |
| Backyard Cedar Greenhouse & Trail Kit | `store` | `regional_indexed` | $520 | $15 | -0.8 AmbientStress |
| Project Management Cert (PMP) | `credential` | `exam_fee` | $550 | $0 | +3 Rep |
| Pharmacy / Dental / RN Board License | `credential` | `exam_fee` | $600 | $0 | +4 Rep |
| Mid-Range Smartphone | `store` | `global_hardware` | $600 | $25 | Tags: connected_mobile |
| Kitchen Appliance Set | `store` | `regional_indexed` | $650 | $8 | Tags: home_cooking |
| Clinical Psychologist License | `credential` | `exam_fee` | $900 | $0 | +4 Rep |
| Veterinary Board License (NAVLE) | `credential` | `exam_fee` | $900 | $0 | +4 Rep |
| Full-Frame Mirror Camera Kit | `store` | `global_hardware` | $950 | $12 | Tags: arts_gear |
| Home Desktop PC | `store` | `global_hardware` | $950 | $5 | +9% Study, +0.30/mo Perf, +10% Freelance, -2 BW Remote |
| Chartered / PE / Meister License | `credential` | `exam_fee` | $950 | $0 | +4 Rep |
| Tailored Business Wardrobe | `store` | `local_ppp` | $1,100 | $25 | +2 Rep |
| CPA / Chartered Accountant | `credential` | `exam_fee` | $1,200 | $0 | +4 Rep |
| Flagship Smartphone Pro | `store` | `global_hardware` | $1,200 | $35 | +2 Rep |
| Bar Admission / Legal License | `credential` | `exam_fee` | $1,350 | $0 | +5 Rep |
| Registered Architect License (ARB / NCARB) | `credential` | `exam_fee` | $1,600 | $0 | +5 Rep |
| Clinical Board Sub-Specialty | `credential` | `exam_fee` | $1,800 | $0 | +5 Rep |
| Solar Inverter Kit | `store` | `global_hardware` | $1,800 | $10 | -5% Util, -2.5 AmbientStress |
| Home Diagnostics Monitor | `store` | `global_hardware` | $2,200 | $40 | Tags: home_medical, health_wellness |
| Medical Board License | `credential` | `exam_fee` | $2,200 | $0 | +5 Rep |
| Coastal Racing Dinghy Sailboat | `store` | `asset_tier` | $2,200 | $85 | -0.9 AmbientStress |
| Smart HVAC Climate Kit | `store` | `regional_indexed` | $2,200 | $20 | -1.0 AmbientStress |
| Electric Commuter Bike | `store` | `global_hardware` | $2,500 | $20 | -2 BW Commute |
| Pro Workstation | `store` | `global_hardware` | $2,600 | $15 | +4 Rep, +12% Study, +0.60/mo Perf, +20% Freelance, -2 BW Remote |
| Whole-Home Air & Water Filter | `store` | `global_hardware` | $3,200 | $55 | Tags: health_wellness |
| CFA Investment Charter | `credential` | `exam_fee` | $3,400 | $0 | +5 Rep |
| Commercial Pilot ATPL / Maritime License | `credential` | `exam_fee` | $4,200 | $0 | +5 Rep |
| Biometric Sleep Recovery Bed | `store` | `global_hardware` | $4,800 | $45 | -0.7 AmbientStress |
| Smart Home Security Suite | `store` | `global_hardware` | $5,500 | $90 | Tags: home_security |
| City Motor Scooter | `store` | `global_hardware` | $6,000 | $110 | -3 BW Commute |
| Used Economy Sedan | `store` | `regional_indexed` | $7,500 | $210 | -3 BW Commute, -1.0 AmbientStress |
| Home Strength & Cardio Studio | `store` | `global_hardware` | $8,500 | $65 | -0.8 AmbientStress |
| Luxury Watch | `store` | `asset_tier` | $11.5K | $25 | +4 Rep |
| Home Charger & Wall Battery | `store` | `global_hardware` | $14.0K | $35 | -4% Util |
| Commuter Car | `store` | `global_hardware` | $17.5K | $240 | -4 BW Commute, -1.5 AmbientStress |
| Electric Crossover EV | `store` | `global_hardware` | $34.0K | $155 | +2 Rep, -4 BW Commute, -1.5 AmbientStress |
| Collector Contemporary Art Piece | `store` | `asset_tier` | $35.0K | $40 | +6 Rep |
| Luxury Executive SUV | `store` | `asset_tier` | $68.0K | $360 | +4 Rep, -4 BW Commute, -1.5 AmbientStress |
| Sports Coupe | `store` | `asset_tier` | $120.0K | $1,100 | +4 Rep, -4 BW Commute, -1.5 AmbientStress |
| Grand Complication Tourbillon | `store` | `asset_tier` | $180.0K | $300 | +7 Rep |
| Chauffeured Executive Sedan | `store` | `asset_tier` | $240.0K | $4,200 | +6 Rep, -5 BW Commute, -2.0 AmbientStress |
| Investment Fine Wine Cellar | `store` | `asset_tier` | $250.0K | $650 | +7 Rep |
| Coastal Cabin Cruiser | `store` | `asset_tier` | $650.0K | $5,500 | +7 Rep, -0.9 AmbientStress |
| Concours Classic Collector Car | `store` | `asset_tier` | $950.0K | $2,800 | +8 Rep |
| Private Light Aircraft | `store` | `global_hardware` | $1.20M | $12.0K | +9 Rep |
| Blue-Chip Contemporary Art | `store` | `asset_tier` | $1.50M | $2,200 | +10 Rep |
| Limited-Edition Hypercar | `store` | `asset_tier` | $2.50M | $14.0K | +10 Rep, -4 BW Commute |
| Ocean Motor Yacht | `store` | `asset_tier` | $6.50M | $48.0K | +11 Rep, -1.4 AmbientStress |
| Long-Range Private Jet | `store` | `global_hardware` | $22.00M | $140.0K | +15 Rep, -5 BW Commute |
| Custom Explorer Superyacht | `store` | `asset_tier` | $45.00M | $320.0K | +16 Rep, -2.0 AmbientStress |
| **All Items Stacked** | **Total (73)** | — | **$81.35M** | **$582.8K** | **+0 Edu, +199 Rep, +0 Health, +0 Stress** |

## 5. Stress Accumulation, Recovery & Health Wear Curves

Calibrated v0.10.2 formulas from `internal/domain/modern/stress.go` and `internal/systems/household/stress_strain.go` (`BandwidthCap = 100`):
- **Convex Overload (`BW > Cap`)**: `Stress += min(14.5, 1.4 + 0.11*e + 0.0018*e^2) * (1 - 0.5*CrisisAdaptation)` (`e = min(BW-Cap, 75)`). Three-tier Stress Breaks trigger at `55 / 78 / 95` with persistent Coping Traits.
- **OU Recovery (`BW <= Cap`)**: `Rest & Recharge` relieves up to `<= 4.5 / mo` toward ambient floor (`>= 4.0`, `<= 28.0`) and heals `+0.5 Health / mo` iff `Stress < 70`; passive protective buffers attenuate up to `35%`.
- **Cardiovascular Health Wear**: `-0.6 / mo` at `Stress >= 70`, `-1.8 / mo` at `>= 85`, `-2.6 / mo` (`-3.6` with Chronic Burnout) at `>= 95` (plus `-25%` efficiency debuff).

```mermaid
xychart-beta
    title "Overload Stress Escalation & Health Erosion (Starting Stress=0, Health=100)"
    x-axis ["M0", "M2", "M4", "M6", "M8", "M10", "M12", "M16", "M20", "M24"]
    y-axis "Stat Level (0-100)" 0 --> 100
    line [0, 29, 58, 87, 100, 100, 100, 100, 100, 100]
    line [0, 13, 25, 38, 51, 63, 76, 100, 100, 100]
    line [0, 5, 11, 16, 21, 27, 32, 43, 54, 64]
    line [100, 100, 100, 98, 92, 87, 82, 72, 61, 51]
```

*Series*: **Line 1** = Stress at `BW=160` (`+8.7/mo` cap); **Line 2** = Stress at `BW=130` (`+5.1/mo`); **Line 3** = Stress at `BW=110` (`+2.7/mo`); **Line 4** = Health under continuous `BW=160` overload (still `51` after 2 full years — burnout unfolds over years, never instant death).

```mermaid
xychart-beta
    title "Stress Recovery Trajectories from Severe Burnout (Starting Stress=90, BW<=100)"
    x-axis ["M0", "M2", "M4", "M6", "M8", "M10", "M12", "M16", "M20", "M24"]
    y-axis "Stress (0-100)" 0 --> 100
    line [90, 85, 80, 76, 72, 68, 64, 57, 50, 44]
    line [90, 84, 79, 74, 69, 65, 60, 52, 45, 38]
    line [90, 82, 75, 69, 62, 56, 50, 39, 30, 21]
```

*Series (top to bottom)*: **Line 1** = Balanced Modest (`Stress < 40` in 28m); **Line 2** = Balanced Luxury (`Stress < 40` in 23m); **Line 3** = Rest & Recharge (`Stress < 40` in 16m, `0` in 120m).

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
| Career Ladder | `packs/modern-2026/careers.yaml` | `min_education`, `wage_mult`, `bandwidth_cost`, `branch`, `grade_key`, `required_majors`, `major_gate_mode` | `15..82` Edu, `0.72x..7.00x` Wage, 175 roles across 8 sectors & 23 tracks |
| Durable Items & Credentials | `packs/modern-2026/items.yaml` | `base_price`, `upkeep_per_month`, `granted_modifiers`, `exam_base_odds`, `jurisdiction_scoped` | 20 store items across 5 aisles + 16 gated credentials + 7 subscriptions |
| Merit Raises & Focus | `internal/systems/career/system.go` | Tapered raises `+5%`/`+3%`/`+2%` (`1.65x` role cap), `FocusUpskill` `+0.35/+0.75`, `FocusNetwork` `+0.60` | BLS/OECD calibrated |
| Living Costs & Stress | `internal/systems/household/system.go` | `0.34` rent / `0.28` food base, lifestyle tiers, `1.5 + 0.12*overload`, recovery rates, schooling `+0.30/mo` | `Frugal 0.72x..Luxury 2.50x`, `BWCap 100` |
| Business Scaling | `internal/systems/business/system.go` | `revMult` `[0.40, 3.20]`, GM `1.6x`, `headcount <= 250`, `Productivity [0.5, 2.5]`, `4x TTM EBITDA` | Corp tax `0.60 * income_tax` |
| Launch Risk & Cap | `internal/sim/commands_business.go` | `minSeed = 2x` wage, self-managed cap `2`, launch odds `[0.25, 0.92]`, `35%` sunk loss | Never 100% deterministic |
| Opportunity Pacing | `internal/systems/opportunities/system.go` | `normalSpawnChance`, `scoutSpawnChance`, `scoutSecondChance`, `youthSpawnChance`, `defaultExpiryTicks` | `0.35 / 0.75 / 0.20 / 0.30 / 4m` |
| Hidden RPG & Soft Caps | `internal/domain/modern/aptitude.go`, `internal/statsdb/aptitude.go` | `SoftCapFor`, `SoftCapGainMultiplier`, `EduRateMult`, `LuckOddsBias`, `PersonalBandwidthCap`, `TraitStressDelta` | `INT/PHY/CHA/WIL/LCK 1..20`, SoftCap `35..94`, floor `0.08` |
| Education, Faculties & Ladders | `internal/domain/modern/education_v08.go`, `packs/modern-2026/faculties.yaml`, `packs/modern-2026/careers.yaml` | `NationalDegreeSystemFor`, `SatisfiesDegree`, `EvaluateCareerMajorMatch`, `ComputeLayoffPackage`, 175-role dual IC/Mgmt ladders | ISCED 2011 6 degree tiers, 19 faculties (57 specs), 3-stage interview loop & Garden Leave |

## 8. Open-Data Country Calibration Baselines (`worlddata.sqlite` v3)

Calibrated offline from UNESCO UIS (enrollment), ILOSTAT (child labour & informal employment), WHO GHO (morbidity/life expectancy), USGS/NOAA/WRI (multi-hazard), and UNODC (intentional homicide) via `make ingest` (`tools/ingest`):

| Country | ISO3 | Primary School | Secondary School | Tertiary | Child Labour | Informal Emp | WHO Illness Risk | UNODC Homicide / 100k |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| United States | USA | 99.0% | 97.0% | 78.0% | 1.0% | 10.0% | 0.92x | 5.80 |
| Germany | DEU | 99.0% | 98.0% | 72.0% | 1.0% | 10.0% | 0.78x | 0.80 |
| Japan | JPN | 99.5% | 99.0% | 65.0% | 1.0% | 8.0% | 0.68x | 0.23 |
| Singapore | SGP | 99.5% | 99.0% | 88.0% | 1.0% | 9.0% | 0.70x | 0.12 |
| Turkey | TUR | 95.0% | 88.0% | 56.0% | 5.0% | 28.0% | 0.98x | 2.60 |
| Nigeria | NGA | 68.0% | 54.0% | 14.0% | 31.0% | 88.0% | 1.85x | 17.50 |

### Per-Country School Attendance Odds by Household Wealth (`PrimaryEnrollChance` / `SecondaryEnrollChance`)

| Country | Primary (Low-Income) | Primary (Middle) | Primary (Affluent) | Secondary (Low-Income) | Secondary (Middle) | Secondary (Private Plan) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| United States | 98.1% | 99.2% | 99.5% | 94.4% | 97.8% | 98.6% |
| Germany | 98.1% | 99.2% | 99.5% | 96.3% | 98.5% | 99.0% |
| Japan | 99.1% | 99.5% | 99.5% | 98.1% | 99.0% | 99.0% |
| Singapore | 99.1% | 99.5% | 99.5% | 98.1% | 99.0% | 99.0% |
| Turkey | 90.4% | 96.2% | 98.6% | 77.0% | 91.0% | 94.2% |
| Nigeria | 26.9% | 76.0% | 91.0% | 15.0% | 65.5% | 73.7% |

## 9. Monte Carlo 7-Archetype Calibration Summary

- **Sample Size**: `40` seeds × `7` archetypes (`280` total full lives) in `36.883s` (`workers=8`)
- **SFC Conservation / NaN Errors**: `0` / `0`

### Archetype Outcome Envelopes (`p10 / p50 / p90`)

| Archetype | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Death NW p50 | Burnout% | Bankrupt% | Max Rung p50 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `grinder` | 23.4 / 24.8 / 28.8 | $6,233 / $12.7K / $71.5K | $12.7K | 97.5% | 0.0% | 3.0 |
| `balanced` | 59.0 / 75.8 / 86.2 | $22.9K / $186.2K / $2.37M | $186.2K | 10.0% | 0.0% | 3.0 |
| `hedonist` | 56.7 / 76.3 / 91.3 | $19.0K / $71.2K / $270.5K | $60.8K | 10.0% | 0.0% | 2.0 |
| `risk_founder` | 25.1 / 27.2 / 29.7 | $3,413 / $12.2K / $23.1K | $7,976 | 97.5% | 0.0% | 2.0 |
| `frugal_investor` | 40.8 / 52.7 / 83.2 | $26.7K / $131.1K / $1.38M | $131.1K | 65.0% | 0.0% | 3.0 |
| `disadvantaged_birth` | 42.0 / 60.3 / 68.8 | $97.3K / $195.0K / $283.5K | $195.0K | 17.5% | 0.0% | 3.0 |
| `adversarial_exploit_bot` | 45.2 / 76.7 / 85.4 | $8,542 / $31.7K / $286.1K | $10.7K | 20.0% | 0.0% | 2.0 |

### Balanced Archetype Life-Stage Calibration (`p10 / p50 / p90`)

| Milestone | Stress (p10/p50/p90) | Net Worth USD (p10/p50/p90) |
| --- | ---: | ---: |
| Age 18 | 8.3 / 30.0 / 35.3 | $309 / $799 / $2,780 |
| Age 30 | 10.4 / 21.5 / 41.3 | $11.2K / $34.2K / $192.2K |
| Age 45 | 0.8 / 27.4 / 43.7 | $14.2K / $87.9K / $589.3K |
| Age 65 | 33.0 / 38.8 / 45.5 | $21.9K / $191.2K / $1.31M |


## 10. Whole-Character Autopilot 5-Preset Monte Carlo Summary

- **Sample Size**: `40` seeds × `5` presets (`200` total full lives) in `1m7.697s` (`workers=8`)
- **SFC Conservation / NaN Errors**: `0` / `0`

| Preset | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Burnout% | Bankrupt% | Max Rung p50 | Degree% | Biz% |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `personality_driven` | 38.3 / 70.8 / 85.0 | $7,220 / $1.12M / $8.28M | 45.0% | 0.0% | 6.0 | 97.5% | 10.0% |
| `cautious` | 41.2 / 63.6 / 81.2 | $2,532 / $52.9K / $7.44M | 25.0% | 0.0% | 6.0 | 77.5% | 0.0% |
| `ambitious` | 28.2 / 55.4 / 86.6 | $1,700 / $91.0K / $7.18M | 77.5% | 0.0% | 6.0 | 87.5% | 22.5% |
| `balanced` | 32.1 / 73.9 / 90.8 | $1,887 / $1.38M / $8.55M | 62.5% | 0.0% | 6.0 | 95.0% | 20.0% |
| `underworld` | 28.5 / 62.2 / 86.0 | $1,252 / $60.6K / $1.51M | 82.5% | 0.0% | 6.0 | 92.5% | 25.0% |


## 11. Empirical Population-Moment Calibration Gate (N = 10,000)

- **Sample Size**: `N = 10000` cohorts/workers per check in `3.399s` (`workers=8`)

| Moment | Primary Source | Measured | Target Band | Status | Detail |
| --- | --- | ---: | --- | :---: | --- |
| `startup_survival_1y` | BLS BED | 76.15% | [72.00, 85.00]% | PASS | 12m cohort survival 76.15% |
| `startup_survival_5y` | BLS BED | 47.37% | [42.00, 56.00]% | PASS | 60m cohort survival 47.37% |
| `us_healthy_annual_layoffs` | BLS JOLTS | 11.33% | [8.00, 16.00]% | PASS | USA epl=0.45 annual incidence 11.33% |
| `oecd_epl_layoff_ordering` | OECD EPL | 8.55pp | [0.01, 30.00]pp | PASS | DEU=3.63% < JPN=3.98% < GBR=7.17% < USA=12.19% |
| `bachelors_4y_completion` | NCES / OECD | 68.79% | [58.00, 75.00]% | PASS | BS 4y cohort completion 68.79% |
| `phd_4y_completion` | CGS | 63.73% | [50.00, 65.00]% | PASS | PhD 4y cohort completion 63.73% |
| `promotion_monotonic_decay` | BLS / LinkedIn | 35.89pp | [0.01, 90.00]pp | PASS | L1=48.82% > L2=35.71% > L3=25.27% > L4=12.93% |
| `oecd_low_wealth_primary` | UNESCO / OECD | 98.62% | [95.00, 100.00]% | PASS | USA/DEU/JPN/SGP extreme-poverty public 98.62% |
| `nga_primary_wealth_gradient` | UNESCO | 63.91pp | [40.00, 90.00]pp | PASS | NGA ext_pov=27.49% (<45%) vs affluent=91.40% (>85%) |
| `core6_who_lifespan` | WHO WPP | 1.01y | [0.00, 2.00]y | PASS | USA=78.1(79.1y) DEU=81.8(81.4y) JPN=84.1(84.8y) SGP=83.8(84.1y) TUR=77.4(78.2y) NGA=55.7(55.4y) |
| `us_rental_vacancy_rate` | US Census HVS | 6.59% | [5.50, 8.50]% | PASS | 10y steady-state rental vacancy 6.59% |
| `irs_tiered_audit_rates` | IRS TY2021 | 6.21% | [5.50, 7.80]% | PASS | $1M=1.07% [0.5-1.5], $5M=4.03% [3.0-5.0], $10M=6.21% [5.5-7.8] |
| `us_job_finding_cyclicality` | BLS CPS / Shimer | 23.02pp | [15.00, 35.00]pp | PASS | exp(4%)=44.02% [40-46], rec(10.5%)=21.00% [10-25], gap=23.02pp |


## 12. Stratified Non-Core-6 Regional Income-Tier Monte Carlo Summary

- **Sample Size**: `20` seeds × `4` WB income tiers (`80` lives), 7 macro-regions, and 7 `BaseFX > 10,000` nations in `33.909s` (`workers=8`)
- **SFC Conservation / NaN Errors**: `0` / `0`

| Income Stratum (Non-Core-6) | Countries | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Burnout% | Bankrupt% |
| --- | ---: | ---: | ---: | ---: | ---: |
| `low` | 18 | 51.6 / 70.6 / 82.2 | $10.4K / $52.5K / $76.6K | 15.0% | 0.0% |
| `lower_middle` | 20 | 51.9 / 71.5 / 82.2 | $14.7K / $59.4K / $115.0K | 15.0% | 0.0% |
| `upper_middle` | 20 | 65.9 / 84.2 / 92.6 | $62.7K / $251.8K / $720.3K | 20.0% | 0.0% |
| `high` | 20 | 47.6 / 79.2 / 94.2 | $814.7K / $2.74M / $9.90M | 5.0% | 0.0% |

### 12.1 7-Macro-Region Non-Core-6 Stratification

| Macro-Region | Countries | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Burnout% | Bankrupt% |
| --- | ---: | ---: | ---: | ---: | ---: |
| `north_america` | 3 | 72.5 / 86.1 / 90.4 | $2.01M / $2.76M / $3.13M | 0.0% | 0.0% |
| `europe` | 12 | 66.6 / 76.3 / 99.7 | $188.8K / $1.08M / $5.61M | 33.3% | 0.0% |
| `east_asia` | 12 | 60.5 / 78.1 / 92.3 | $58.8K / $1.05M / $8.05M | 50.0% | 0.0% |
| `south_southeast_asia` | 12 | 45.6 / 77.2 / 89.8 | $41.7K / $249.6K / $11.10M | 16.7% | 0.0% |
| `mena` | 12 | 67.7 / 78.8 / 95.2 | $19.7K / $134.8K / $17.13M | 16.7% | 0.0% |
| `sub_saharan_africa` | 12 | 43.8 / 64.0 / 75.7 | $22.0K / $56.1K / $110.7K | 0.0% | 0.0% |
| `latin_america_oceania` | 12 | 66.1 / 80.8 / 86.3 | $53.6K / $1.14M / $11.00M | 8.3% | 0.0% |

### 12.2 `BaseFX > 10,000` Sovereign Currency Stress Cohort

| Cohort | Countries | Seeds | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Burnout% | Bankrupt% |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `BaseFX > 10,000` (`IDN/VNM/UZB/LBN/IRN/SYR/LAO`) | 7 | 14 | 44.2 / 74.5 / 88.0 | $14.0K / $39.6K / $336.1K | 21.4% | 0.0% |

