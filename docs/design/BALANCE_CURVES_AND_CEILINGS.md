# Birthseed Balance Curves & Ceilings

Auto-generated from live `packs/modern-2026` YAML definitions and simulation formulas via `make balance` (`tools/balance/main.go`).
Edit any parameter in the [Tweakable Balance Knobs Index](#7-tweakable-balance-knobs-index) and rerun `make balance` to refresh all charts and tables.

- **Pack SimHash**: `c5fa856bed0f0cb3`
- **Scope**: 6 countries, 8 cities, 241 careers, 8 sectors, 19 faculties, 85 durable items, 441 storylets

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
| New York | USA | 28% | $6,800 | $4,412 | $8,567 | $31.5K | $789.8K | $501.9K | $31.5K |
| Austin | USA | 28% | $5,600 | $3,634 | $7,056 | $26.0K | $650.4K | $413.3K | $26.0K |
| Frankfurt | DEU | 36% | $5,326 | $3,348 | $6,376 | $21.1K | $618.6K | $328.6K | $8,429 |
| Singapore | SGP | 14% | $4,627 | $3,167 | $6,339 | $26.9K | $537.4K | $439.4K | $9,352 |
| Berlin | DEU | 36% | $4,457 | $2,801 | $5,335 | $17.6K | $517.6K | $275.0K | $7,403 |
| Tokyo | JPN | 30% | $2,533 | $1,631 | $3,152 | $11.3K | $294.2K | $179.3K | $5,330 |
| Istanbul | TUR | 24% | $914 | $603 | $1,181 | $4,546 | $106.2K | $73.0K | $5,011 |
| Lagos | NGA | 19% | $290 | $195 | $386 | $1,566 | $33.7K | $25.4K | $5,170 |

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
| Bartender & Mixologist | `hospitality` | Entry | `-` | 18 | 0.82x | 44 | `onsite` | $5,576 | $3,654 | $238 |
| Pro Esports Starter | `esports` | Middle | `-` | 18 | 1.95x | 52 | `global` | $13.3K | $8,690 | $566 |
| Idol Agency Trainee | `creative` | Entry | `-` | 18 | 0.78x | 48 | `onsite` | $5,304 | $3,476 | $226 |
| Enlisted Military Specialist | `military` | Entry | `-` | 20 | 0.86x | 48 | `onsite` | $5,848 | $3,833 | $250 |
| Esports World Finalist | `esports` | IC · Senior | `-` | 20 | 2.80x | 54 | `global` | $19.0K | $12.5K | $813 |
| Leasing Coordinator | `real_estate` | Entry | `-` | 20 | 0.80x | 40 | `onsite` | $5,440 | $3,565 | $232 |
| Stage & Screen Extra | `creative` | Entry | `-` | 22 | 0.92x | 42 | `onsite` | $6,256 | $4,100 | $267 |
| Retail Bank Specialist | `finance` | Entry | `-` | 22 | 0.82x | 42 | `onsite` | $5,576 | $3,654 | $238 |
| Corps de Ballet Dancer | `creative` | Entry | `-` | 22 | 0.95x | 46 | `onsite` | $6,460 | $4,234 | $276 |
| Esports Hall of Famer | `esports` | IC · Lead | `-` | 22 | 3.60x | 52 | `regional` | $24.5K | $16.0K | $1,045 |
| AgriTech Field Technician | `agritech` | Entry | `vocational` | 22 | 0.86x | 46 | `onsite` | $5,848 | $3,833 | $250 |
| Debuted Idol Group Member | `creative` | Middle | `-` | 22 | 1.85x | 52 | `regional` | $12.6K | $8,245 | $537 |
| Indie Creator / Artist | `creative` | Entry | `-` | 22 | 0.95x | 40 | `global` | $6,460 | $4,234 | $276 |
| Session Musician | `creative` | Entry | `-` | 22 | 1.00x | 42 | `domestic` | $6,800 | $4,457 | $290 |
| Gallery Exhibitor | `creative` | Entry | `-` | 24 | 0.95x | 40 | `global` | $6,460 | $4,234 | $276 |
| IT Support Technician | `tech` | Entry | `vocational` | 24 | 0.85x | 42 | `onsite` | $5,780 | $3,788 | $247 |
| Mine Technician | `mining` | Entry | `vocational` | 24 | 1.06x | 48 | `onsite` | $7,208 | $4,724 | $308 |
| Youth & Academy Coach | `coaching` | Entry | `-` | 25 | 1.05x | 42 | `onsite` | $7,140 | $4,679 | $305 |
| Company Soloist | `creative` | Middle | `-` | 26 | 1.55x | 48 | `domestic` | $10.5K | $6,908 | $450 |
| Pro Go 1–3 Dan (Insei Graduate) | `strategy` | Entry | `-` | 26 | 1.15x | 42 | `global` | $7,820 | $5,125 | $334 |
| Chart-Topping Idol Star | `creative` | IC · Senior | `-` | 26 | 3.10x | 50 | `global` | $21.1K | $13.8K | $900 |
| Paramedic & EMT Responder | `public_safety` | Entry | `vocational` | 26 | 0.92x | 48 | `onsite` | $6,256 | $4,100 | $267 |
| Supporting Cast Actor | `creative` | Middle | `-` | 28 | 1.75x | 46 | `domestic` | $11.9K | $7,799 | $508 |
| Indie Short Filmmaker | `creative` | Entry | `-` | 28 | 1.05x | 44 | `domestic` | $7,140 | $4,679 | $305 |
| Energy Field Technician | `energy` | Entry | `vocational` | 28 | 1.05x | 45 | `onsite` | $7,140 | $4,679 | $305 |
| Touring Recording Artist | `creative` | Middle | `-` | 28 | 1.70x | 46 | `regional` | $11.6K | $7,576 | $494 |
| Freelance Essayist | `creative` | Entry | `-` | 28 | 0.95x | 40 | `global` | $6,460 | $4,234 | $276 |
| Represented Fine Artist | `creative` | Middle | `-` | 30 | 1.65x | 44 | `global` | $11.2K | $7,353 | $479 |
| Principal Dancer | `creative` | IC · Senior | `-` | 30 | 2.30x | 48 | `regional` | $15.6K | $10.2K | $668 |
| Deck Cadet | `transport` | Entry | `vocational` | 30 | 0.95x | 46 | `onsite` | $6,460 | $4,234 | $276 |
| Defense Systems Technician | `defense` | Entry | `vocational` | 30 | 0.98x | 44 | `onsite` | $6,664 | $4,367 | $285 |
| Firefighter & Rescue Specialist | `public_safety` | Middle | `vocational` | 30 | 1.06x | 48 | `onsite` | $7,208 | $4,724 | $308 |
| Hotel Front Desk Lead | `hospitality` | Mgmt · Middle | `vocational` | 30 | 0.96x | 44 | `onsite` | $6,528 | $4,278 | $279 |
| Library Assistant | `education` | Entry | `-` | 30 | 0.82x | 40 | `onsite` | $5,576 | $3,654 | $238 |
| National Chess Master | `strategy` | Entry | `-` | 30 | 1.15x | 42 | `global` | $7,820 | $5,125 | $334 |
| Published Author / Touring Musician | `creative` | Middle | `-` | 30 | 1.65x | 44 | `global` | $11.2K | $7,353 | $479 |
| Sous Chef | `hospitality` | IC · Middle | `vocational` | 30 | 1.04x | 48 | `onsite` | $7,072 | $4,635 | $302 |
| Registered Clinical Nurse | `allied_health` | Entry | `vocational` | 32 | 0.98x | 46 | `onsite` | $6,664 | $4,367 | $285 |
| Club Head Coach | `coaching` | Mgmt · Middle | `-` | 32 | 1.75x | 48 | `onsite` | $11.9K | $7,799 | $508 |
| Solo Artist & Executive Producer | `creative` | Mgmt · Lead | `-` | 32 | 3.60x | 46 | `global` | $24.5K | $16.0K | $1,045 |
| Licensed Master Electrician | `trades` | IC · Middle | `vocational` | 32 | 1.18x | 46 | `onsite` | $8,024 | $5,259 | $343 |
| Paralegal Specialist | `law` | Entry | `vocational` | 32 | 0.92x | 44 | `onsite` | $6,256 | $4,100 | $267 |
| Police Patrol Officer | `public_safety` | Middle | `vocational` | 32 | 1.14x | 48 | `onsite` | $7,752 | $5,080 | $331 |
| Store Manager | `consumer` | Mgmt · Middle | `-` | 32 | 1.15x | 46 | `onsite` | $7,820 | $5,125 | $334 |
| Lead Stage / Screen Actor | `creative` | IC · Senior | `-` | 34 | 2.80x | 48 | `global` | $19.0K | $12.5K | $813 |
| CNC Precision Machinist | `trades` | IC · Middle | `vocational` | 34 | 1.22x | 46 | `onsite` | $8,296 | $5,437 | $354 |
| Feature Film Director | `creative` | Middle | `-` | 34 | 1.90x | 48 | `regional` | $12.9K | $8,467 | $552 |
| Pro Go 4–7 Dan Master | `strategy` | IC · Middle | `-` | 34 | 1.85x | 46 | `global` | $12.6K | $8,245 | $537 |
| Head Sommelier & Bar Manager | `hospitality` | Mgmt · Middle | `vocational` | 34 | 1.24x | 48 | `onsite` | $8,432 | $5,526 | $360 |
| Recording Headliner | `creative` | IC · Senior | `-` | 34 | 2.65x | 48 | `global` | $18.0K | $11.8K | $769 |
| Non-Commissioned Officer | `military` | Middle | `vocational` | 34 | 1.18x | 50 | `onsite` | $8,024 | $5,259 | $343 |
| Open Source Maintainer | `tech` | IC · Middle | `-` | 34 | 1.38x | 44 | `global` | $9,384 | $6,150 | $401 |
| Rail Operations Dispatcher | `transport` | Entry | `vocational` | 34 | 1.04x | 46 | `onsite` | $7,072 | $4,635 | $302 |
| Debut Novelist | `creative` | Middle | `-` | 34 | 1.65x | 42 | `global` | $11.2K | $7,353 | $479 |
| Property Manager | `real_estate` | Middle | `-` | 35 | 1.18x | 40 | `onsite` | $8,024 | $5,259 | $343 |
| Museum Retrospective Artist | `creative` | IC · Senior | `-` | 36 | 2.50x | 46 | `global` | $17.0K | $11.1K | $726 |
| Civic Policy Coordinator | `policy` | Entry | `bachelors` | 36 | 0.94x | 42 | `onsite` | $6,392 | $4,189 | $273 |
| Choreographer & Artistic Director | `creative` | Mgmt · Lead | `-` | 36 | 2.95x | 46 | `global` | $20.1K | $13.1K | $856 |
| Junior Educator | `education` | Entry | `bachelors` | 36 | 0.90x | 42 | `onsite` | $6,120 | $4,011 | $261 |
| Junior News Reporter | `media` | Entry | `bachelors` | 36 | 0.90x | 44 | `domestic` | $6,120 | $4,011 | $261 |
| Symphony Section Musician | `creative` | Entry | `-` | 36 | 1.25x | 44 | `onsite` | $8,500 | $5,571 | $363 |
| Train Driver | `transport` | IC · Middle | `vocational` | 36 | 1.32x | 46 | `onsite` | $8,976 | $5,883 | $383 |
| Acclaimed Creative Director | `creative` | IC · Senior | `-` | 38 | 2.45x | 48 | `global` | $16.7K | $10.9K | $711 |
| Junior Software Developer | `tech` | Middle | `bachelors` | 38 | 1.15x | 44 | `domestic` | $7,820 | $5,125 | $334 |
| National Team Head Coach | `coaching` | Mgmt · Senior | `-` | 38 | 2.50x | 52 | `domestic` | $17.0K | $11.1K | $726 |
| Acclaimed Screen & Stage Icon | `creative` | IC · Lead | `-` | 40 | 3.80x | 46 | `global` | $25.8K | $16.9K | $1,103 |
| Chess Grandmaster (GM) | `strategy` | IC · Middle | `-` | 40 | 1.85x | 46 | `global` | $12.6K | $8,245 | $537 |
| Festival Auteur | `creative` | IC · Senior | `-` | 40 | 2.95x | 50 | `global` | $20.1K | $13.1K | $856 |
| Flight Cadet / Second Officer | `transport` | Middle | `vocational` | 40 | 1.15x | 46 | `onsite` | $7,820 | $5,125 | $334 |
| Go 9-Dan Title Holder | `strategy` | IC · Senior | `-` | 40 | 2.50x | 48 | `global` | $17.0K | $11.1K | $726 |
| Junior Financial Analyst | `finance` | Middle | `bachelors` | 40 | 1.22x | 48 | `domestic` | $8,296 | $5,437 | $354 |
| Brand & Media Strategist | `consumer` | IC · Middle | `bachelors` | 40 | 1.22x | 44 | `regional` | $8,296 | $5,437 | $354 |
| Hall-of-Fame Virtuoso | `creative` | IC · Lead | `-` | 40 | 3.60x | 46 | `global` | $24.5K | $16.0K | $1,045 |
| Bestselling Author | `creative` | IC · Senior | `-` | 40 | 2.60x | 44 | `global` | $17.7K | $11.6K | $755 |
| Master Painter / Sculptor | `creative` | IC · Lead | `-` | 42 | 3.35x | 44 | `global` | $22.8K | $14.9K | $973 |
| Bug Bounty Security Researcher | `tech` | IC · Senior | `-` | 42 | 1.95x | 46 | `global` | $13.3K | $8,690 | $566 |
| Cultural Icon | `creative` | IC · Lead | `-` | 42 | 3.40x | 46 | `global` | $23.1K | $15.2K | $987 |
| Data Analyst | `tech` | Middle | `bachelors` | 42 | 1.24x | 44 | `regional` | $8,432 | $5,526 | $360 |
| Staff Accountant | `finance` | Middle | `bachelors` | 42 | 1.18x | 46 | `domestic` | $8,024 | $5,259 | $343 |
| Orchestra Principal Chair | `creative` | Middle | `-` | 42 | 1.85x | 46 | `onsite` | $12.6K | $8,245 | $537 |
| Product UX Designer | `tech` | Middle | `bachelors` | 42 | 1.26x | 44 | `regional` | $8,568 | $5,615 | $366 |
| Compliance & Legal Analyst | `law` | Middle | `bachelors` | 44 | 1.24x | 46 | `domestic` | $8,432 | $5,526 | $360 |
| Studio Visionary Director | `creative` | Mgmt · Lead | `-` | 44 | 3.95x | 50 | `global` | $26.9K | $17.6K | $1,147 |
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
| Concertmaster / Touring Soloist | `creative` | IC · Senior | `-` | 46 | 2.55x | 48 | `regional` | $17.3K | $11.4K | $740 |
| Literary Laureate | `creative` | IC · Lead | `-` | 46 | 3.45x | 42 | `global` | $23.5K | $15.4K | $1,002 |
| Air Traffic Controller | `transport` | Middle | `vocational` | 48 | 1.88x | 52 | `onsite` | $12.8K | $8,378 | $546 |
| Business Analyst Consultant | `finance` | Middle | `bachelors` | 48 | 1.36x | 50 | `regional` | $9,248 | $6,061 | $395 |
| Criminal Investigator | `public_safety` | IC · Senior | `bachelors` | 48 | 1.54x | 50 | `onsite` | $10.5K | $6,863 | $447 |
| Librarian | `education` | IC · Middle | `bachelors` | 48 | 1.12x | 42 | `onsite` | $7,616 | $4,991 | $325 |
| Mining Engineer | `mining` | IC · Middle | `bachelors` | 48 | 1.56x | 50 | `onsite` | $10.6K | $6,952 | $453 |
| Senior Clinical Nurse Specialist | `allied_health` | IC · Middle | `bachelors` | 48 | 1.38x | 46 | `onsite` | $9,384 | $6,150 | $401 |
| Software Engineer | `tech` | Senior | `bachelors` | 48 | 1.48x | 46 | `regional` | $10.1K | $6,596 | $430 |
| Broadcast & Video Producer | `media` | IC · Senior | `bachelors` | 48 | 1.46x | 48 | `regional` | $9,928 | $6,507 | $424 |
| Commissioned Officer | `military` | Mgmt · Senior | `bachelors` | 50 | 1.68x | 52 | `onsite` | $11.4K | $7,487 | $488 |
| Symphony Music Director & Conductor | `creative` | Mgmt · Lead | `-` | 50 | 3.30x | 48 | `global` | $22.4K | $14.7K | $958 |
| Commercial First Officer | `transport` | Senior | `vocational` | 52 | 1.80x | 48 | `onsite` | $12.2K | $8,022 | $523 |
| Environmental Systems Engineer | `agritech` | IC · Senior | `bachelors` | 52 | 1.52x | 46 | `domestic` | $10.3K | $6,774 | $441 |
| Financial Associate | `finance` | Senior | `bachelors` | 52 | 1.58x | 50 | `domestic` | $10.7K | $7,041 | $459 |
| Industrial Plant Superintendent | `trades` | Mgmt · Lead | `vocational` | 52 | 1.92x | 50 | `onsite` | $13.1K | $8,557 | $557 |
| Junior Legal Associate | `law` | Middle | `professional` | 52 | 1.32x | 50 | `domestic` | $8,976 | $5,883 | $383 |
| Military Aviator | `military` | IC · Senior | `bachelors` | 52 | 1.84x | 52 | `onsite` | $12.5K | $8,200 | $534 |
| Rail Operations Manager | `transport` | Mgmt · Senior | `bachelors` | 52 | 1.78x | 50 | `onsite` | $12.1K | $7,933 | $517 |
| Site Reliability Engineer | `tech` | IC · Senior | `bachelors` | 52 | 1.66x | 48 | `global` | $11.3K | $7,398 | $482 |
| Data Scientist | `tech` | IC · Senior | `bachelors` | 54 | 1.62x | 48 | `global` | $11.0K | $7,220 | $470 |
| Emergency Battalion Chief | `public_safety` | Mgmt · Lead | `bachelors` | 54 | 1.88x | 52 | `onsite` | $12.8K | $8,378 | $546 |
| Legal Trainee / Articling Clerk | `law` | Middle | `professional` | 54 | 1.28x | 50 | `onsite` | $8,704 | $5,704 | $372 |
| Product Manager | `tech` | Mgmt · Senior | `bachelors` | 54 | 1.68x | 48 | `regional` | $11.4K | $7,487 | $488 |
| Research Associate | `science` | Middle | `masters` | 54 | 1.22x | 45 | `domestic` | $8,296 | $5,437 | $354 |
| Principal Property Appraiser | `real_estate` | IC · Senior | `bachelors` | 54 | 1.75x | 44 | `domestic` | $11.9K | $7,799 | $508 |
| Chartered Structural Engineer | `real_estate` | IC · Senior | `bachelors` | 54 | 1.72x | 48 | `domestic` | $11.7K | $7,665 | $499 |
| Film Director & Showrunner | `media` | IC · Lead | `bachelors` | 56 | 2.18x | 52 | `global` | $14.8K | $9,715 | $633 |
| Hotel General Manager | `hospitality` | Mgmt · Lead | `bachelors` | 56 | 1.88x | 52 | `onsite` | $12.8K | $8,378 | $546 |
| Licensed Clinical Pharmacist | `allied_health` | Senior | `bachelors` | 56 | 1.62x | 46 | `onsite` | $11.0K | $7,220 | $470 |
| Real Estate Director | `real_estate` | Mgmt · Lead | `mba` | 56 | 1.95x | 48 | `domestic` | $13.3K | $8,690 | $566 |
| Senior Educator & Curriculum Lead | `education` | IC · Senior | `bachelors` | 56 | 1.48x | 45 | `domestic` | $10.1K | $6,596 | $430 |
| Mine Site Superintendent | `mining` | Mgmt · Senior | `bachelors` | 56 | 2.02x | 52 | `onsite` | $13.7K | $9,002 | $586 |
| Tech Team Lead | `tech` | Mgmt · Lead | `bachelors` | 56 | 1.85x | 50 | `regional` | $12.6K | $8,245 | $537 |
| Construction Director | `trades` | Mgmt · Executive | `bachelors` | 58 | 2.24x | 52 | `onsite` | $15.2K | $9,983 | $650 |
| Defense Systems Engineer | `defense` | Senior | `bachelors` | 58 | 1.70x | 50 | `domestic` | $11.6K | $7,576 | $494 |
| Foreign Service Officer | `policy` | Senior | `bachelors` | 58 | 1.65x | 48 | `regional` | $11.2K | $7,353 | $479 |
| In-House Corporate Counsel | `law` | IC · Senior | `professional` | 58 | 1.68x | 48 | `domestic` | $11.4K | $7,487 | $488 |
| Licensed Registered Architect | `real_estate` | Senior | `bachelors` | 58 | 1.74x | 48 | `domestic` | $11.8K | $7,754 | $505 |
| Medical Resident | `medicine` | Middle | `professional` | 58 | 1.18x | 54 | `onsite` | $8,024 | $5,259 | $343 |
| Merchant Marine Captain | `transport` | Mgmt · Lead | `bachelors` | 58 | 2.12x | 52 | `onsite` | $14.4K | $9,448 | $615 |
| Principal Brand Architect | `consumer` | IC · Senior | `bachelors` | 58 | 1.95x | 48 | `global` | $13.3K | $8,690 | $566 |
| VP of Regional Operations | `consumer` | Mgmt · Senior | `mba` | 58 | 1.98x | 52 | `domestic` | $13.5K | $8,824 | $575 |
| Senior Air Traffic Supervisor | `transport` | IC · Senior | `bachelors` | 58 | 2.28x | 52 | `onsite` | $15.5K | $10.2K | $662 |
| Senior Managing Editor | `media` | Mgmt · Lead | `bachelors` | 58 | 1.82x | 50 | `regional` | $12.4K | $8,111 | $528 |
| Senior Software Engineer | `tech` | IC · Lead | `bachelors` | 58 | 1.82x | 48 | `regional` | $12.4K | $8,111 | $528 |
| Licensed Clinical Psychologist | `allied_health` | IC · Senior | `masters` | 60 | 1.68x | 44 | `domestic` | $11.4K | $7,487 | $488 |
| Corporate Finance Manager | `finance` | Mgmt · Lead | `bachelors` | 60 | 1.92x | 52 | `domestic` | $13.1K | $8,557 | $557 |
| Judicial Law Clerk | `law` | Middle | `professional` | 60 | 1.25x | 48 | `onsite` | $8,500 | $5,571 | $363 |
| Licensed Attorney / Associate | `law` | Senior | `professional` | 60 | 1.90x | 52 | `domestic` | $12.9K | $8,467 | $552 |
| Nurse Practitioner | `allied_health` | IC · Senior | `masters` | 60 | 1.94x | 48 | `onsite` | $13.2K | $8,646 | $563 |
| Public Defender | `law` | IC · Senior | `professional` | 60 | 1.52x | 52 | `onsite` | $10.3K | $6,774 | $441 |
| Senior CPA Auditor | `finance` | IC · Lead | `bachelors` | 60 | 1.78x | 50 | `domestic` | $12.1K | $7,933 | $517 |
| University Lecturer | `education` | IC · Senior | `masters` | 60 | 1.56x | 46 | `domestic` | $10.6K | $6,952 | $453 |
| Veterinary Surgeon | `allied_health` | Senior | `masters` | 60 | 1.65x | 48 | `onsite` | $11.2K | $7,353 | $479 |
| Airline Captain | `transport` | IC · Lead | `vocational` | 62 | 2.55x | 50 | `onsite` | $17.3K | $11.4K | $740 |
| Assistant Prosecutor | `law` | IC · Senior | `professional` | 62 | 1.64x | 52 | `onsite` | $11.2K | $7,309 | $476 |
| Chief Archivist | `education` | Mgmt · Senior | `masters` | 62 | 1.52x | 44 | `onsite` | $10.3K | $6,774 | $441 |
| General Dentist | `allied_health` | Senior | `professional` | 62 | 1.92x | 48 | `onsite` | $13.1K | $8,557 | $557 |
| Indie Technology Fellow | `tech` | IC · Lead | `-` | 62 | 2.45x | 46 | `global` | $16.7K | $10.9K | $711 |
| Public Notary | `law` | IC · Senior | `professional` | 62 | 1.88x | 44 | `onsite` | $12.8K | $8,378 | $546 |
| Security Architect | `tech` | IC · Lead | `bachelors` | 62 | 1.92x | 50 | `global` | $13.1K | $8,557 | $557 |
| Senior Quantitative Analyst | `finance` | IC · Lead | `masters` | 62 | 1.95x | 50 | `regional` | $13.3K | $8,690 | $566 |
| Surgical Resident | `medicine` | Middle | `professional` | 62 | 1.24x | 58 | `onsite` | $8,432 | $5,526 | $360 |
| Biotech Crop Scientist | `agritech` | IC · Lead | `masters` | 64 | 1.92x | 48 | `domestic` | $13.1K | $8,557 | $557 |
| Energy Operations Director | `energy` | Mgmt · Senior | `bachelors` | 64 | 2.25x | 52 | `domestic` | $15.3K | $10.0K | $653 |
| Engineering Manager | `tech` | Mgmt · Executive | `bachelors` | 64 | 2.20x | 54 | `regional` | $15.0K | $9,804 | $639 |
| Management Consultant | `finance` | IC · Lead | `mba` | 64 | 1.96x | 54 | `regional` | $13.3K | $8,735 | $569 |
| Machine Learning Engineer | `tech` | IC · Lead | `masters` | 64 | 2.05x | 50 | `global` | $13.9K | $9,136 | $595 |
| Postdoctoral Researcher | `science` | Senior | `phd` | 64 | 1.45x | 46 | `regional` | $9,860 | $6,462 | $421 |
| Principal Grid Architect | `energy` | IC · Senior | `bachelors` | 64 | 2.10x | 48 | `domestic` | $14.3K | $9,359 | $610 |
| Attending Physician | `medicine` | Senior | `professional` | 66 | 2.65x | 50 | `onsite` | $18.0K | $11.8K | $769 |
| Emergency Medicine Physician | `medicine` | IC · Senior | `professional` | 66 | 2.80x | 54 | `onsite` | $19.0K | $12.5K | $813 |
| Finance Director | `finance` | Mgmt · Executive | `mba` | 66 | 2.28x | 54 | `regional` | $15.5K | $10.2K | $662 |
| VP of Hospitality Group | `hospitality` | Mgmt · Executive | `masters` | 66 | 2.38x | 54 | `regional` | $16.2K | $10.6K | $691 |
| Mining Operations Director | `mining` | Mgmt · Lead | `masters` | 66 | 2.58x | 54 | `regional` | $17.5K | $11.5K | $749 |
| Director of Pharmacy | `allied_health` | Mgmt · Lead | `masters` | 66 | 2.18x | 50 | `onsite` | $14.8K | $9,715 | $633 |
| Police Commissioner | `public_safety` | Mgmt · Executive | `masters` | 66 | 2.28x | 54 | `onsite` | $15.5K | $10.2K | $662 |
| Principal Product Designer | `tech` | IC · Executive | `bachelors` | 66 | 2.18x | 50 | `global` | $14.8K | $9,715 | $633 |
| School Principal | `education` | Mgmt · Lead | `masters` | 66 | 1.88x | 50 | `onsite` | $12.8K | $8,378 | $546 |
| Staff Software Engineer | `tech` | IC · Executive | `bachelors` | 66 | 2.15x | 50 | `global` | $14.6K | $9,582 | $624 |
| Chief Media Officer | `media` | Mgmt · Executive | `masters` | 68 | 2.52x | 54 | `global` | $17.1K | $11.2K | $732 |
| Cloud Platform Architect | `tech` | IC · Executive | `bachelors` | 68 | 2.25x | 50 | `global` | $15.3K | $10.0K | $653 |
| Dental Surgeon | `allied_health` | IC · Lead | `professional` | 68 | 2.25x | 48 | `onsite` | $15.3K | $10.0K | $653 |
| Director of Nursing | `allied_health` | Mgmt · Lead | `masters` | 68 | 2.28x | 52 | `onsite` | $15.5K | $10.2K | $662 |
| Fleet Operations Director | `transport` | Mgmt · Executive | `bachelors` | 68 | 2.70x | 52 | `domestic` | $18.4K | $12.0K | $784 |
| Head of Legal Practice | `law` | Mgmt · Lead | `professional` | 68 | 2.30x | 54 | `domestic` | $15.6K | $10.2K | $668 |
| Principal Building Architect | `real_estate` | IC · Lead | `bachelors` | 68 | 2.25x | 50 | `regional` | $15.3K | $10.0K | $653 |
| Senior Clinical Psychologist | `allied_health` | IC · Lead | `masters` | 68 | 2.05x | 46 | `domestic` | $13.9K | $9,136 | $595 |
| Senior Command Officer | `military` | Mgmt · Executive | `masters` | 68 | 2.38x | 56 | `onsite` | $16.2K | $10.6K | $691 |
| Senior Diplomat | `policy` | IC · Lead | `masters` | 68 | 2.15x | 50 | `regional` | $14.6K | $9,582 | $624 |
| Senior Trial Counsel | `law` | IC · Lead | `professional` | 68 | 2.45x | 52 | `domestic` | $16.7K | $10.9K | $711 |
| Attending Surgeon | `medicine` | IC · Senior | `professional` | 70 | 3.15x | 56 | `onsite` | $21.4K | $14.0K | $915 |
| Chief Commercial Officer | `consumer` | Mgmt · Lead | `mba` | 70 | 2.55x | 56 | `regional` | $17.3K | $11.4K | $740 |
| Chief Veterinary Officer | `allied_health` | Mgmt · Lead | `masters` | 70 | 2.15x | 50 | `onsite` | $14.6K | $9,582 | $624 |
| Defense Program Director | `defense` | Mgmt · Lead | `masters` | 70 | 2.40x | 56 | `domestic` | $16.3K | $10.7K | $697 |
| Director of Engineering | `tech` | Mgmt · Executive | `bachelors` | 70 | 2.55x | 56 | `global` | $17.3K | $11.4K | $740 |
| National Transit Director | `transport` | Mgmt · Executive | `masters` | 70 | 2.52x | 54 | `domestic` | $17.1K | $11.2K | $732 |
| Senior Corporate / M&A Counsel | `law` | IC · Lead | `professional` | 70 | 2.65x | 54 | `domestic` | $18.0K | $11.8K | $769 |
| Senior Prosecutor | `law` | IC · Lead | `professional` | 70 | 2.15x | 52 | `onsite` | $14.6K | $9,582 | $624 |
| AgriTech & Sustainability Director | `agritech` | Mgmt · Executive | `masters` | 72 | 2.46x | 52 | `regional` | $16.7K | $11.0K | $714 |
| CPA Audit Partner | `finance` | Mgmt · Executive | `masters` | 72 | 2.68x | 56 | `regional` | $18.2K | $11.9K | $778 |
| Chief Grid Engineer | `energy` | IC · Lead | `masters` | 72 | 2.45x | 50 | `domestic` | $16.7K | $10.9K | $711 |
| Head of Clinical Department | `medicine` | Mgmt · Lead | `professional` | 72 | 3.10x | 54 | `onsite` | $21.1K | $13.8K | $900 |
| Principal Investigator | `science` | Mgmt · Lead | `phd` | 72 | 2.28x | 50 | `global` | $15.5K | $10.2K | $662 |
| Principal Investment Strategist | `finance` | IC · Executive | `masters` | 72 | 2.45x | 52 | `global` | $16.7K | $10.9K | $711 |
| Staff Research Scientist | `science` | IC · Lead | `phd` | 72 | 2.20x | 48 | `global` | $15.0K | $9,804 | $639 |
| Trial Court Judge | `law` | IC · Lead | `professional` | 72 | 2.30x | 50 | `onsite` | $15.6K | $10.2K | $668 |
| University Professor | `education` | IC · Lead | `phd` | 72 | 2.35x | 48 | `domestic` | $16.0K | $10.5K | $682 |
| Urban Planning Director | `real_estate` | Mgmt · Executive | `masters` | 72 | 2.48x | 52 | `domestic` | $16.9K | $11.1K | $720 |
| Behavioral Health Director | `allied_health` | Mgmt · Executive | `phd` | 74 | 2.45x | 50 | `domestic` | $16.7K | $10.9K | $711 |
| Chief Defense Architect | `defense` | IC · Lead | `masters` | 74 | 2.45x | 54 | `domestic` | $16.7K | $10.9K | $711 |
| Chief Information Security Officer | `tech` | Mgmt · Executive | `masters` | 74 | 2.72x | 56 | `global` | $18.5K | $12.1K | $790 |
| Dental Practice Director | `allied_health` | Mgmt · Executive | `professional` | 74 | 2.65x | 52 | `onsite` | $18.0K | $11.8K | $769 |
| Principal Systems Architect | `tech` | IC · Executive | `bachelors` | 74 | 2.50x | 52 | `global` | $17.0K | $11.1K | $726 |
| Senior Consultant Physician | `medicine` | IC · Lead | `professional` | 74 | 3.30x | 50 | `onsite` | $22.4K | $14.7K | $958 |
| VP Energy Transition | `energy` | Mgmt · Lead | `masters` | 74 | 2.62x | 54 | `regional` | $17.8K | $11.7K | $761 |
| VP of Corporate Finance | `finance` | Mgmt · Executive | `mba` | 74 | 2.75x | 56 | `regional` | $18.7K | $12.3K | $798 |
| AI Research Lead | `tech` | IC · Executive | `phd` | 76 | 2.75x | 54 | `global` | $18.7K | $12.3K | $798 |
| Ambassador / Policy Director | `policy` | Mgmt · Executive | `masters` | 76 | 2.65x | 54 | `global` | $18.0K | $11.8K | $769 |
| Senior Consulting Partner | `finance` | Mgmt · Executive | `mba` | 76 | 2.88x | 58 | `global` | $19.6K | $12.8K | $836 |
| Managing Law Partner | `law` | Mgmt · Executive | `professional` | 76 | 3.60x | 58 | `regional` | $24.5K | $16.0K | $1,045 |
| Principal Appellate Counsel | `law` | IC · Executive | `professional` | 76 | 2.95x | 52 | `regional` | $20.1K | $13.1K | $856 |
| VP of Engineering | `tech` | Mgmt · Executive | `bachelors` | 76 | 2.85x | 58 | `global` | $19.4K | $12.7K | $827 |
| Aerospace Systems Director | `defense` | Mgmt · Executive | `masters` | 78 | 2.78x | 56 | `domestic` | $18.9K | $12.4K | $807 |
| Appellate Court Judge | `law` | IC · Executive | `professional` | 78 | 2.72x | 50 | `onsite` | $18.5K | $12.1K | $790 |
| Attorney General / Chief Prosecutor | `law` | Mgmt · Executive | `professional` | 78 | 2.65x | 56 | `onsite` | $18.0K | $11.8K | $769 |
| Chief Medical Officer | `medicine` | Mgmt · Executive | `professional` | 78 | 3.85x | 56 | `domestic` | $26.2K | $17.2K | $1,118 |
| General Counsel (CLO) | `law` | Mgmt · Executive | `professional` | 78 | 3.45x | 54 | `regional` | $23.5K | $15.4K | $1,002 |
| Senior Attending Surgeon | `medicine` | IC · Lead | `professional` | 78 | 3.65x | 56 | `onsite` | $24.8K | $16.3K | $1,060 |
| University Dean | `education` | Mgmt · Executive | `phd` | 78 | 2.75x | 52 | `domestic` | $18.7K | $12.3K | $798 |
| Principal Clinical Specialist | `medicine` | IC · Executive | `professional` | 80 | 3.70x | 52 | `onsite` | $25.2K | $16.5K | $1,074 |
| Research Lab Director | `science` | Mgmt · Executive | `phd` | 80 | 3.05x | 54 | `global` | $20.7K | $13.6K | $885 |
| Distinguished Research Fellow | `science` | IC · Executive | `phd` | 82 | 2.95x | 48 | `global` | $20.1K | $13.1K | $856 |
| Chief of Surgery | `medicine` | IC · Executive | `professional` | 84 | 4.10x | 56 | `onsite` | $27.9K | $18.3K | $1,190 |
| Supreme Court Justice | `law` | IC · Executive | `professional` | 84 | 3.15x | 52 | `onsite` | $21.4K | $14.0K | $915 |

## 2. Living Costs vs Net Income by City & Lifestyle

Computed directly via `household.EstimateMonthlyLivingCost` (`internal/systems/household/system.go`): `Rent = 0.34 * clamp(RentIndex, 0.70, 1.85) * HouseTier * MedianWage`, `Living = 0.28 * clamp(CoL, 0.70, 1.85) * FoodTier * MedianWage`. Owning a primary home reduces the housing factor by `75%` (`HouseTier *= 0.25`).

```mermaid
xychart-beta
    title "Monthly Living Expenses vs Mid-Career Net Income (USD)"
    x-axis ["NYC", "Austin", "FRA", "SG", "Berlin", "Tokyo", "IST", "Lagos"]
    y-axis "USD per Month" 0 --> 18000
    bar [6650, 3646, 3897, 4238, 2901, 1685, 397, 126]
    line [16331, 8949, 9565, 10408, 7122, 4134, 974, 309]
    line [8567, 7056, 6376, 6339, 5335, 3152, 1181, 386]
```

*Series*: **Bars** = Modest Monthly Living Cost (renter); **Line 1** = Luxury Monthly Living Cost; **Line 2** = Software Engineer (`1.55x`) After-Tax Net Monthly Income.

| City | Frugal / mo | Modest / mo | Modest (Owner) / mo | Comfortable / mo | Luxury / mo | Entry Net - Frugal | Mid Net - Modest | Max Net - Luxury |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| New York | $3,857 | $6,650 | $3,876 | $9,828 | $16.3K | +$555 | +$1,917 | +$15.2K |
| Austin | $2,114 | $3,646 | $2,146 | $5,386 | $8,949 | +$1,519 | +$3,410 | +$17.0K |
| Frankfurt | $2,260 | $3,897 | $2,294 | $5,757 | $9,565 | +$1,088 | +$2,479 | +$11.5K |
| Singapore | $2,458 | $4,238 | $2,468 | $6,263 | $10.4K | +$709 | +$2,100 | +$16.5K |
| Berlin | $1,683 | $2,901 | $1,708 | $4,286 | $7,122 | +$1,119 | +$2,433 | +$10.5K |
| Tokyo | $977 | $1,685 | $1,006 | $2,488 | $4,134 | +$654 | +$1,467 | +$7,178 |
| Istanbul | $230 | $397 | $234 | $586 | $974 | +$372 | +$784 | +$3,572 |
| Lagos | $73 | $126 | $74 | $186 | $309 | +$122 | +$260 | +$1,257 |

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

Deterministic monthly Education gains from birth (`Age 0`, `Edu = 0`, OECD/Eurostat/NCES calibrated):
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
| Paperback & Study Shelf | `store` | `regional_indexed` | $75 | $3 | +4% Study |
| Sketchpad & Practice Pack | `store` | `regional_indexed` | $85 | $3 | -0.5 AmbientStress |
| Kick Scooter / Skateboard | `store` | `regional_indexed` | $90 | $2 | -0.5 AmbientStress |
| Heavyweight Martial Arts Gi & Mats | `store` | `regional_indexed` | $180 | $2 | Tags: fitness_gear |
| Pocket Handheld Console | `store` | `global_hardware` | $180 | $5 | -0.8 AmbientStress |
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
| Project Management Certification | `credential` | `exam_fee` | $550 | $0 | +3 Rep |
| Pharmacy / Dental / RN Board License | `credential` | `exam_fee` | $600 | $0 | +4 Rep |
| Mid-Range Smartphone | `store` | `global_hardware` | $600 | $25 | Tags: connected_mobile |
| Kitchen Appliance Set | `store` | `regional_indexed` | $650 | $8 | Tags: home_cooking |
| Clinical Psychologist License | `credential` | `exam_fee` | $900 | $0 | +4 Rep |
| Veterinary Board License | `credential` | `exam_fee` | $900 | $0 | +4 Rep |
| Full-Frame Mirror Camera Kit | `store` | `global_hardware` | $950 | $12 | Tags: arts_gear |
| Home Desktop PC | `store` | `global_hardware` | $950 | $5 | +9% Study, +0.30/mo Perf, +10% Freelance, -2 BW Remote |
| Chartered / PE / Meister License | `credential` | `exam_fee` | $950 | $0 | +4 Rep |
| Public Notary Commission | `credential` | `exam_fee` | $1,100 | $0 | +4 Rep |
| Tailored Business Wardrobe | `store` | `local_ppp` | $1,100 | $25 | +2 Rep |
| CPA / Chartered Accountant | `credential` | `exam_fee` | $1,200 | $0 | +4 Rep |
| Flagship Smartphone Pro | `store` | `global_hardware` | $1,200 | $35 | +2 Rep |
| Manual Lightweight Wheelchair | `store` | `global_hardware` | $1,200 | $15 | -2 BW Commute, -0.5 AmbientStress |
| Bar Admission / Legal License | `credential` | `exam_fee` | $1,350 | $0 | +5 Rep |
| Registered Architect License | `credential` | `exam_fee` | $1,600 | $0 | +5 Rep |
| Judicial Qualification Exam & Commission | `credential` | `exam_fee` | $1,650 | $0 | +8 Rep |
| Clinical Board Sub-Specialty | `credential` | `exam_fee` | $1,800 | $0 | +5 Rep |
| Solar Inverter Kit | `store` | `global_hardware` | $1,800 | $10 | -5% Util, -2.5 AmbientStress |
| Home Diagnostics Monitor | `store` | `global_hardware` | $2,200 | $40 | Tags: home_medical, health_wellness |
| Medical Board License | `credential` | `exam_fee` | $2,200 | $0 | +5 Rep |
| Coastal Racing Dinghy Sailboat | `store` | `asset_tier` | $2,200 | $85 | -0.9 AmbientStress |
| Smart HVAC Climate Kit | `store` | `regional_indexed` | $2,200 | $20 | -1.0 AmbientStress |
| Digital Hearing Aid | `store` | `global_hardware` | $2,400 | $25 | -0.5 AmbientStress |
| Electric Commuter Bike | `store` | `global_hardware` | $2,500 | $20 | -2 BW Commute |
| Pro Workstation | `store` | `global_hardware` | $2,600 | $15 | +4 Rep, +12% Study, +0.60/mo Perf, +20% Freelance, -2 BW Remote |
| AAC Speech Communicator | `store` | `global_hardware` | $2,900 | $20 | -0.6 AmbientStress |
| Whole-Home Air & Water Filter | `store` | `global_hardware` | $3,200 | $55 | Tags: health_wellness |
| Chartered Investment Analyst | `credential` | `exam_fee` | $3,400 | $0 | +5 Rep |
| Screen Reader & Braille Display | `store` | `global_hardware` | $3,400 | $20 | +8% Study, +0.25/mo Perf |
| Commercial Pilot ATPL / Maritime License | `credential` | `exam_fee` | $4,200 | $0 | +5 Rep |
| Biometric Sleep Recovery Bed | `store` | `global_hardware` | $4,800 | $45 | -0.7 AmbientStress |
| Smart Home Security Suite | `store` | `global_hardware` | $5,500 | $90 | Tags: home_security |
| City Motor Scooter | `store` | `global_hardware` | $6,000 | $110 | -3 BW Commute |
| Motorized Power Wheelchair | `store` | `global_hardware` | $6,800 | $55 | -4 BW Commute, -0.8 AmbientStress |
| Used Economy Sedan | `store` | `regional_indexed` | $7,500 | $210 | -3 BW Commute, -1.0 AmbientStress |
| Home Strength & Cardio Studio | `store` | `global_hardware` | $8,500 | $65 | -0.8 AmbientStress |
| Luxury Watch | `store` | `asset_tier` | $11.5K | $25 | +4 Rep |
| Home Charger & Wall Battery | `store` | `global_hardware` | $14.0K | $35 | -4% Util |
| Commuter Car | `store` | `global_hardware` | $17.5K | $240 | -4 BW Commute, -1.5 AmbientStress |
| Cochlear Implant System | `store` | `global_hardware` | $18.0K | $45 | -0.7 AmbientStress |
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
| **All Items Stacked** | **Total (85)** | — | **$81.39M** | **$583.0K** | **+0 Edu, +211 Rep, +0 Health, +0 Stress** |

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

Calibrated offline from OECD Education / Eurostat / U.S. NCES (enrollment), ILOSTAT (child labour & informal employment), UN WPP 2024 / OECD Health / U.S. CDC (morbidity/life expectancy), USGS/NOAA/WRI (multi-hazard), and Eurostat / U.S. BJS & FBI UCR (intentional homicide) via `make ingest` (`tools/ingest`):

| Country | ISO3 | Primary School | Secondary School | Tertiary | Child Labour | Informal Emp | Health Risk | Homicide / 100k |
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

## 9. Monte Carlo 8-Archetype Calibration Summary

- **Sample Size**: `40` seeds × `8` archetypes (`320` total full lives) in `37.34s` (`workers=8`)
- **SFC Conservation / NaN Errors**: `0` / `0`

### Archetype Outcome Envelopes (`p10 / p50 / p90`)

| Archetype | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Death NW p50 | Burnout% | Bankrupt% | Max Rung p50 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `grinder` | 32.2 / 47.7 / 64.2 | $6,102 / $16.0K / $94.7K | $8,496 | 97.5% | 2.5% | 3.0 |
| `balanced` | 60.9 / 83.2 / 89.7 | $8,378 / $33.2K / $650.6K | $16.7K | 12.5% | 0.0% | 3.0 |
| `hedonist` | 23.8 / 79.2 / 90.1 | $2,052 / $25.8K / $73.7K | $2,866 | 17.5% | 42.5% | 2.0 |
| `risk_founder` | 32.7 / 57.2 / 77.6 | $2,559 / $34.0K / $382.3K | $13.4K | 95.0% | 5.0% | 2.0 |
| `frugal_investor` | 50.8 / 69.4 / 83.1 | $10.7K / $35.6K / $5.75M | $12.4K | 57.5% | 0.0% | 3.0 |
| `disadvantaged_birth` | 43.2 / 60.3 / 72.2 | $13.2K / $23.0K / $36.5K | $5,210 | 15.0% | 0.0% | 3.0 |
| `adversarial_exploit_bot` | 55.8 / 74.7 / 92.8 | $4,315 / $15.3K / $5.60M | $1,851 | 27.5% | 0.0% | 2.0 |
| `optimizer_bot` | 35.2 / 60.7 / 84.8 | $6,321 / $124.7K / $3.28M | $110.4K | 77.5% | 0.0% | 2.0 |

### Balanced Archetype Life-Stage Calibration (`p10 / p50 / p90`)

| Milestone | Stress (p10/p50/p90) | Net Worth USD (p10/p50/p90) |
| --- | ---: | ---: |
| Age 18 | 4.5 / 27.5 / 34.8 | $98 / $461 / $4,034 |
| Age 30 | 7.5 / 22.9 / 38.8 | $4,737 / $18.3K / $255.5K |
| Age 45 | 14.8 / 41.6 / 45.4 | $3,716 / $20.0K / $422.8K |
| Age 65 | 34.3 / 41.0 / 46.1 | $5,733 / $24.4K / $340.5K |


## 10. Whole-Character Autopilot 5-Preset Monte Carlo Summary

- **Sample Size**: `40` seeds × `5` presets (`200` total full lives) in `2m10.99s` (`workers=8`)
- **SFC Conservation / NaN Errors**: `0` / `0`

| Preset | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Burnout% | Bankrupt% | Max Rung p50 | Degree% | Biz% |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `personality_driven` | 37.4 / 65.3 / 87.0 | $850 / $72.3K / $46.69M | 37.5% | 12.5% | 6.0 | 60.0% | 5.0% |
| `cautious` | 39.9 / 67.3 / 84.1 | $635 / $23.2K / $13.92M | 20.0% | 0.0% | 5.0 | 60.0% | 0.0% |
| `ambitious` | 49.4 / 68.6 / 87.5 | $1,637 / $308.8K / $188.00M | 72.5% | 22.5% | 6.0 | 70.0% | 37.5% |
| `balanced` | 52.8 / 68.8 / 93.8 | $3,404 / $887.9K / $164.78M | 55.0% | 25.0% | 6.0 | 72.5% | 15.0% |
| `underworld` | 45.2 / 69.7 / 84.0 | $1,527 / $141.7K / $14.83M | 65.0% | 20.0% | 5.0 | 80.0% | 30.0% |


## 11. Empirical Population-Moment Calibration Gate (N = 10,000)

- **Sample Size**: `N = 10000` cohorts/workers per check in `4.1s` (`workers=8`)

| Moment | Primary Source | Measured | Target Band | Status | Detail |
| --- | --- | ---: | --- | :---: | --- |
| `startup_survival_1y` | BLS BED | 76.15% | [72.00, 85.00]% | PASS | 12m cohort survival 76.15% |
| `startup_survival_5y` | BLS BED | 47.37% | [42.00, 56.00]% | PASS | 60m cohort survival 47.37% |
| `us_healthy_annual_layoffs` | BLS JOLTS | 11.33% | [8.00, 16.00]% | PASS | USA epl=0.45 annual incidence 11.33% |
| `oecd_epl_layoff_ordering` | OECD EPL | 8.55pp | [0.01, 30.00]pp | PASS | DEU=3.63% < JPN=3.98% < GBR=7.17% < USA=12.19% |
| `bachelors_4y_completion` | NCES / OECD | 68.79% | [58.00, 75.00]% | PASS | BS 4y cohort completion 68.79% |
| `phd_4y_completion` | CGS | 63.73% | [50.00, 65.00]% | PASS | PhD 4y cohort completion 63.73% |
| `promotion_monotonic_decay` | BLS / LinkedIn | 29.66pp | [0.01, 90.00]pp | PASS | L1=40.54% > L2=29.29% > L3=21.07% > L4=10.88% |
| `oecd_low_wealth_primary` | OECD / Eurostat / NCES | 98.62% | [95.00, 100.00]% | PASS | USA/DEU/JPN/SGP extreme-poverty public 98.62% |
| `nga_primary_wealth_gradient` | World Bank WDI / DHS | 63.91pp | [40.00, 90.00]pp | PASS | NGA ext_pov=27.49% (<45%) vs affluent=91.40% (>85%) |
| `core6_wpp_lifespan` | UN WPP 2024 | 1.41y | [0.00, 2.00]y | PASS | USA=77.7(79.1y) DEU=81.3(81.4y) JPN=83.7(84.8y) SGP=83.2(84.1y) TUR=76.9(78.2y) NGA=55.6(55.4y) |
| `us_rental_vacancy_rate` | US Census HVS | 6.59% | [5.50, 8.50]% | PASS | 10y steady-state rental vacancy 6.59% |
| `irs_tiered_audit_rates` | IRS TY2021 | 6.21% | [5.50, 7.80]% | PASS | $1M=1.07% [0.5-1.5], $5M=4.03% [3.0-5.0], $10M=6.21% [5.5-7.8] |
| `us_job_finding_cyclicality` | BLS CPS / Shimer | 23.02pp | [15.00, 35.00]pp | PASS | exp(4%)=44.02% [40-46], rec(10.5%)=21.00% [10-25], gap=23.02pp |
| `equity_over_bond_erp` | DMS / Shiller ERP | 4.50pp | [1.50, 7.50]pp | PASS | US500 30y geom=9.45%/yr vs US10Y=4.95%/yr (ERP=+4.50pp) |
| `urban_entry_frugal_solvency` | OECD Taxing Wages / CoL | 555.15$/mo | [20.00, 2000.00]$/mo | PASS | NYC=+555, FRA=+1088, SG=+709, Berlin=+1118 |


## 12. Stratified Non-Core-6 Regional Income-Tier Monte Carlo Summary

- **Sample Size**: `20` seeds × `4` WB income tiers (`80` lives), 7 macro-regions, and 7 `BaseFX > 10,000` nations in `28.13s` (`workers=8`)
- **SFC Conservation / NaN Errors**: `0` / `0`

| Income Stratum (Non-Core-6) | Countries | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Burnout% | Bankrupt% |
| --- | ---: | ---: | ---: | ---: | ---: |
| `low` | 18 | 48.6 / 68.6 / 85.1 | $3,282 / $18.9K / $37.8K | 25.0% | 0.0% |
| `lower_middle` | 20 | 53.7 / 73.5 / 86.9 | $12.7K / $26.7K / $40.0K | 15.0% | 0.0% |
| `upper_middle` | 20 | 53.8 / 76.1 / 88.1 | $19.5K / $62.5K / $146.1K | 15.0% | 0.0% |
| `high` | 20 | 65.1 / 84.8 / 100.2 | $231.2K / $10.77M / $59.18M | 5.0% | 0.0% |

### 12.1 7-Macro-Region Non-Core-6 Stratification

| Macro-Region | Countries | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Burnout% | Bankrupt% |
| --- | ---: | ---: | ---: | ---: | ---: |
| `north_america` | 3 | 45.1 / 85.8 / 91.5 | $311.4K / $8.76M / $56.97M | 8.3% | 0.0% |
| `europe` | 12 | 60.9 / 86.0 / 92.8 | $37.7K / $7.08M / $26.25M | 16.7% | 0.0% |
| `east_asia` | 12 | 64.2 / 83.0 / 97.0 | $21.3K / $102.9K / $10.56M | 41.7% | 0.0% |
| `south_southeast_asia` | 12 | 56.8 / 82.0 / 91.2 | $22.2K / $69.3K / $1.65M | 16.7% | 0.0% |
| `mena` | 12 | 42.7 / 73.9 / 87.0 | $14.3K / $33.9K / $29.07M | 8.3% | 0.0% |
| `sub_saharan_africa` | 12 | 31.2 / 64.4 / 84.2 | $8,519 / $18.7K / $38.4K | 0.0% | 0.0% |
| `latin_america_oceania` | 12 | 60.8 / 84.9 / 93.6 | $27.6K / $237.4K / $2.75M | 0.0% | 0.0% |

### 12.2 `BaseFX > 10,000` Sovereign Currency Stress Cohort

| Cohort | Countries | Seeds | Lifespan (p10/p50/p90) | Peak NW USD (p10/p50/p90) | Burnout% | Bankrupt% |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `BaseFX > 10,000` (`IDN/VNM/UZB/LBN/IRN/SYR/LAO`) | 7 | 14 | 48.9 / 68.8 / 85.6 | $7,718 / $53.8K / $639.4K | 21.4% | 0.0% |

