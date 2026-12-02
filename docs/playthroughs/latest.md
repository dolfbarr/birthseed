# Worldline Automated Playthrough QA Report

| Scenario | Status | Ticks | Final Age | Start NW (USD) | Final NW (USD) | Peak Stress | Opps | Interrupts | Unresolved i18n |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| 1. Lagos Bootstrap Survival (10y) | PASS | 120 | 27 | $250 | $7917 | 64 | 24 | 0 | 0 |
| 2. Berlin-NYC Remote Geo-Arbitrage & Mortgage Stress (6y) | PASS | 72 | 23 | $150000 | $746295 | 74 | 0 | 0 | 0 |
| 3. Istanbul High-Inflation & Redenomination (5y) | PASS | 60 | 22 | $40000 | $64606 | 83 | 0 | 1 | 0 |
| 4. Fork & Divergence + Retroactive EN/RU Parity (6y) | PASS | 72 | 23 | $100000 | $2765 | 100 | 0 | 3 | 0 |

## Scenario Notes

### 1. Lagos Bootstrap Survival (10y)
- Low-wealth Lagos bootstrap stayed solvent and playable across 10 simulated years.

### 2. Berlin-NYC Remote Geo-Arbitrage & Mortgage Stress (6y)
- Injected 11% EUR inflation shock at Year 2 to stress Taylor-rule policy & Auto-FX.

### 3. Istanbul High-Inflation & Redenomination (5y)
- TRY atomic 1,000:1 redenomination completed (epoch=1, final FX=23.26).

### 4. Fork & Divergence + Retroactive EN/RU Parity (6y)
- LCA=main verified; Branch A NetWorth=$2765 vs Branch B NetWorth=$4554; retroactive EN/RU chronicle parity 100%.

