# Worldline Design Specification: Organized Crime Syndicates, Cartels, Mafias & Underground Operations (`v0.17.1`)

- **Target Document Path:** `docs/design/ORGANIZED_CRIME_SPEC.md`
- **Target Release:** `v0.17.1` (RTM #65 in [`docs/architecture/ROADMAP.md`](../architecture/ROADMAP.md); upstream dependencies: `v0.10.2` Stress/Bandwidth Envelopes, `v0.13.3` Succession & `HeirGMID`, `v0.14.0` Visa Criminal Inadmissibility, `v0.17.0` Criminal Paths, Trial/Prison Loop & Prison Networking Addendum; downstream integration: `v0.17.2` Civic Office & Electoral Politics, `v0.19.0–v0.19.1` `worlddata.sqlite` Schema v3 & `ComputeLogOdds` / `AnnualToTickHazard` CI Gate)
- **Status:** Draft Design Specification — Pending User Alignment on Section 10 Questions
- **Codebase Baseline Audited:** `internal/domain/modern/{components,defs,events}.go`, `internal/kernel/{graph,state,contracts,ledger}.go`, `internal/storage/{fullearth,worlddata}.go`, `internal/systems/{legal,business,social,politics,household}/system.go`, `internal/sim/{commands_legal,commands_business,commands_politics,queries_actions}.go`, `docs/design/{CRIME_JUSTICE_HAZARDS_SPEC,GLOBAL_186_LEGAL_CIVIC_LANG_SPEC,NETWORKING_AND_SOCIAL_CAPITAL_SPEC,ROMANCE_AND_SOCIAL_SPEC}.md`
- **Engineering Invariants:** Zero kernel rewrites; strict `AGENTS.md` acyclic package DAG (`internal/domain/modern` imports only `internal/kernel`; `internal/systems/*` never import each other); 100% bit-exact determinism (`kernel.SplitRNG`, ID-sorted iteration, `TestDeterminism -count=5`); 100% Stock-Flow Consistency (`VerifyConservation() == nil`); two-phase `Plan() == Execute()` parity; `O(1)` graph and entity bounds; bilingual `en`/`ru` `packcheck` parity.

---

## 1. Codebase Audit & Empirical Anchors

### 1.1 Audited Baseline Gaps (`internal/storage/fullearth.go` & `systems/*`)

An inspection of the live repository confirms the exact foundation and missing structural fields required for `v0.17.1`:
1. **`internal/storage/fullearth.go` (`WorldCountryRecord` L23–56, `applyEmpiricalCountryBaselines` L367–415):** Currently exposes `CrimeRatePer100K` and `RegimeType`, while **`CorruptionIndex` and `RuleOfLaw` do not yet exist** in `WorldCountryRecord`, `CountryComponent`, or `SimLODCountry`. Meanwhile, `SentencingTier` (`SentencingPunitiveness`: `rehabilitative 0.65x`, `standard 1.00x`, `punitive 1.60x`) and `VisaCrimStrict` (`strict`/`moderate`/`lenient`) are already specified for all 186 countries in [`GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`](GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md) §5.3 & §6. `v0.17.1` wires `CorruptionIndex` and `RuleOfLaw` into `WorldCountryRecord` / `CountryComponent` / `SimLODCountry` (with deterministic offline fallback in `fullearth.go` and full Schema v3 ETL columns in `v0.19.0`).
2. **`internal/systems/business/system.go` (`tickBusinesses` L133–308):** Computes `MonthlyRevenue`, `MonthlyPayroll`, `TrailingEBITDA`, and `business:corp_tax` on `KindBusiness` entities, providing an exact legitimate revenue anchor for `launder_proceeds` throughput caps (`business.System` executes before `crime.System` inside `PhasePlayer`).
3. **`internal/systems/politics/system.go` & `commands_politics.go`:** Exposes `LobbyInfluence`, `NextElectionTick`, `RulingCoalition`, and `CmdLobbyPolicy`, while `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md` §4 defines `v0.17.2` `CivicOfficeState` (`CampaignWarChestLocal`, `political_scandal_hearing`, `CmdEnactPolicy`). Bidirectional corruption and anti-crime policy hooks connect `crime.System` and `politics.System` solely via `CountryComponent`, `PersonComponent`, `ws.Graph`, `ws.Ledger`, and `EventBus` (zero cross-system imports).
4. **`internal/systems/legal/system.go` & `CRIME_JUSTICE_HAZARDS_SPEC.md`:** Provides `LegalStatus`, `ComplianceRisk`, `IllicitHeat`, `DirtyProceedsUSD`, `UnderworldRep`, `PendingCase`, trial/plea sentencing, and `v0.17.0` prison networking bridges (`RelFixer`, `RelSyndicateContact`).

### 1.2 Verified Primary Empirical Anchors

| Domain | Authoritative Empirical Benchmark | Worldline `v0.17.1` Parameter Translation |
| :--- | :--- | :--- |
| **Organized Crime Violence & Turf Lethality** | [UNODC *Global Study on Homicide 2023*](https://www.unodc.org/unodc/data-and-analysis/global-study-on-homicide.html) & [UNODC Open Data](https://dataunodc.un.org/): Organized crime & gangs account for **~22%** of intentional homicides globally, rising to **~50%** in the Americas vs. small shares in East Asia and localized drug-corridor spikes in Europe. | `TurfViolenceHazard` scales by `RegionalViolenceMult` (`cartel 2.20x`, `bratva_eurasian 1.25x`, `mafia_camorra 1.00x`, `triad_yakuza 0.45x`, `cyber_syndicate 0.15x`, `white_collar_ring 0.05x`). |
| **Legal Business Fronts & Official Corruption** | [Europol *EU-SOCTA 2025*](https://www.europol.europa.eu/publications-events/main-reports/eu-serious-and-organised-crime-threat-assessment-eu-socta) & [Europol *IOCTA*](https://www.europol.europa.eu/activities-services/main-reports/internet-organised-crime-threat-assessment-iocta): **86%** of the EU's most threatening criminal networks infiltrate or exploit **Legal Business Structures (LBS)** (construction, hospitality, transport/logistics, waste management, retail); corruption of officials, customs/port insiders, and judiciary acts as the core horizontal enabler alongside BEC/cyber fraud. | Recurring `v0.17.1` rackets & laundering **strictly bind** to owned `KindBusiness` fronts (`consumer`, `real_estate`, `tech`, `finance`, `energy`); official bribery directly counters `p_det` and wiretap growth. |
| **Illicit Financial Flows, Laundering Fees & Asset Recovery** | [UNODC *Estimating Illicit Financial Flows* (2011)](https://www.unodc.org/documents/data-and-analysis/Studies/Illicit_financial_flows_2011_web.pdf) & [FATF *Professional Money Laundering* (2018)](https://www.fatf-gafi.org/en/publications/Methodsandtrends/Professional-money-laundering.html): Global laundering estimated at **2%–5% of GDP** (~1.5% GDP from transnational organized crime); empirical third-party laundering fees run **5%–10%** (median ~9%) for cash/drug pipelines up to **20%–25%+** for complex shell/cyber layering; **>80%** of FATF-assessed jurisdictions score low/moderate on asset recovery (~1% global confiscation). | `launder_proceeds` throughput capped at `0.15x–0.45x` bound front `MonthlyRevenue`, applying **12%–26%** FATF-calibrated structuring haircuts plus corporate tax on declared front dividends; full `DirtyProceedsUSD` + `50%–100%` tainted front equity forfeited on conviction. |
| **Public Corruption & Institutional Integrity** | [Transparency International *CPI*](https://www.transparency.org) (`0–100`, 2024–2025: `SGP 84`, `DEU 77`, `JPN 71`, `USA 64`, `ITA 53`, `CHN 43`, `BRA 35`, `TUR 33`, `MEX 26`, `NGA 26`, `RUS 22`) & [World Bank *WGI* (Control of Corruption & Rule of Law)](https://www.worldbank.org/en/publication/worldwide-governance-indicators). | Country `CorruptionIndex` (`0..100`) & `RuleOfLaw` (`0..100`) drive `BriberyEfficacyMult`, `BribeDetectionRisk`, `WiretapAccumulationRate`, and `ProsecutionQualityMult`. |
| **RICO Conspiracy Convictions, Sentences & Cooperators** | [BJS *RICO Cases in Federal Courts, 2012–2022*](https://bjs.ojp.gov/library/publications/racketeer-influenced-and-corrupt-organizations-rico-cases-federal-courts-2012): **1,357 convictions out of 1,392 adjudicated defendants (97.5%)**, median **87 months** prison term (FY 2018–2022 range `57–120m`); [USSC §2E1.1](https://www.ussc.gov/guidelines/2e11) (base offense `19` or predicate act) & [USSC §5K1.1](https://www.ussc.gov/guidelines/5k11) substantial assistance median **47%–52% (~50%) sentence reduction**. | Multi-count `rico_conspiracy_indictment` yields **75%–92%** conviction risk when wiretaps + cooperating witness align, **`48m–180m`** guideline scaling (+USSG §3B1.1 organizer multiplier), and **`50%` off** for §5K1.1 state testimony. |
| **Witness Protection Outcomes** | [U.S. Marshals Service *WITSEC Fact Sheet*](https://www.usmarshals.gov/sites/default/files/media/document/2026-Witness-Security.pdf) & [Program Overview](https://www.usmarshals.gov/what-we-do/witness-security): **19,250+** witnesses & family members relocated/re-identified since 1971; **zero** compliant active participants harmed while following program guidelines. | `CmdAcceptWitnessProtection` relocates & re-identifies actor, severs underworld graph edges, sets **`0%` retaliation hazard** while honoring protocol, and applies **`18%/yr` ambush hazard** only upon breaking relocation/contact rules. |

---

## 2. Country Governance Coupling (`fullearth.go`) & 6 Regional Syndicate Archetypes

### 2.1 Country Risk Vector (`CorruptionIndex`, `RuleOfLaw`, `SentencingPunitiveness`)

Extend `WorldCountryRecord` (`internal/storage/worlddata.go`), `CountryComponent`, and `SimLODCountry` (`internal/domain/modern/components.go`) with two additive `[0, 100]` indices (`omitempty` JSON tags; ingested via Schema v3 ETL in `v0.19.0`, computed deterministically offline in `internal/storage/fullearth.go` `applyEmpiricalCountryBaselines` from `GDPPerCapitaUSD`, `RegimeType`, `IncomeGini`, and `Region` with curated overrides):

- `CorruptionIndex` (`float64`, `0..100` TI CPI scale — higher = cleaner public sector)
- `RuleOfLaw` (`float64`, `0..100` WGI percentile — higher = stronger courts/police/forensic accounting)
- Consumes `SentencingTier` (`SentencingPunitiveness` from `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md` §5.3: `rehabilitative = 0.65x`, `standard = 1.00x`, `punitive = 1.60x`).

**Derived Systemic Multipliers (`internal/systems/crime/governance.go`):**
- `BriberyEfficacyMult = clamp(1.45 - 0.011 * CorruptionIndex, 0.30, 1.40)`
- `BribeDetectionRisk = clamp(0.03 + 0.0025 * RuleOfLaw, 0.04, 0.28)`
- `ProsecutionQualityMult = clamp(0.60 + 0.0060 * RuleOfLaw, 0.65, 1.25)`
- `WiretapGrowthMult = clamp(0.55 + 0.0075 * RuleOfLaw, 0.60, 1.30)`

| Country (`ISO3`) | `CorruptionIndex` (TI CPI) | `RuleOfLaw` (WGI Pct) | `SentencingPunitiveness` | `BriberyEfficacyMult` | `BribeDetectionRisk` | Dominant Local Syndicate Archetype(s) |
| :--- | :---: | :---: | :---: | :---: | :---: | :--- |
| **`SGP`** *(Core-6)* | `84` | `98` | `punitive` (`1.60x`) | `0.53x` | `27.5%` | `white_collar_ring`, `cyber_syndicate` |
| **`DEU`** *(Core-6)* | `77` | `91` | `rehabilitative` (`0.65x`) | `0.60x` | `25.8%` | `mafia_camorra`, `bratva_eurasian`, `white_collar_ring` |
| **`JPN`** *(Core-6)* | `71` | `90` | `rehabilitative` (`0.65x`) | `0.67x` | `25.5%` | `triad_yakuza`, `white_collar_ring` |
| **`USA`** *(Core-6)* | `64` | `86` | `punitive` (`1.60x`) | `0.75x` | `24.5%` | `mafia_camorra`, `cartel`, `cyber_syndicate`, `white_collar_ring` |
| **`TUR`** *(Core-6)* | `33` | `40` | `punitive` (`1.60x`) | `1.09x` | `13.0%` | `bratva_eurasian`, `mafia_camorra` |
| **`NGA`** *(Core-6)* | `26` | `24` | `standard` (`1.00x`) | `1.16x` | `9.0%` | `cyber_syndicate`, `cartel` *(smuggling/transit)* |
| **`ITA`** *(Regional)* | `53` | `64` | `rehabilitative` (`0.65x`) | `0.87x` | `19.0%` | `mafia_camorra` |
| **`MEX`** *(Regional)* | `26` | `22` | `standard` (`1.00x`) | `1.16x` | `8.5%` | `cartel` |
| **`RUS`** *(Regional)* | `22` | `18` | `punitive` (`1.60x`) | `1.21x` | `7.5%` | `bratva_eurasian`, `cyber_syndicate` |
| **`BRA`** *(Regional)* | `35` | `43` | `punitive` (`1.60x`) | `1.07x` | `13.8%` | `cartel`, `cyber_syndicate` |

### 2.2 Six Regional Syndicate Archetypes

| Archetype ID | Geographic Footprint & Eligibility | Preferred Front Sectors | Dominant Rackets | Violence Mult | Laundering Fee | Signature Statutory & Operational Dynamics |
| :--- | :--- | :--- | :--- | :---: | :---: | :--- |
| **`mafia_camorra`** | Europe (`ITA`, `ESP`, `DEU`, `FRA`, `NLD`, `BEL`) & North America (`USA`, `CAN`); open to `UnderworldRep >= 25` or prison sponsor. | `real_estate`, `consumer` | `protection_extortion`, `bid_rigging_waste`, `smuggling_corridor` | `1.00x` | `14%` | Strong *omertà* (`+10` base `Loyalty`), deep municipal/construction bid-rigging, severe RICO / *41-bis* anti-mafia wiretap exposure (`1.15x` predicate focus). |
| **`cartel`** | Latin America (`MEX`, `COL`, `BRA`, `ECU`, `PER`, Central America) & transit hubs (`USA` SW, West Africa ports, `ESP`). | `consumer`, `real_estate`, `energy` | `smuggling_corridor`, `protection_extortion` | **`2.20x`** | `12%` | Highest illicit smuggling margin (`+25%`) paired with intense lethal turf conflict (`UNODC` Americas `50%` homicide share) and cross-border U.S./foreign extradition risk. |
| **`triad_yakuza`** | East & Southeast Asia (`JPN`, `TWN`, `HKG`, `MAC`, `THA`, `MYS`, `IDN`, `VNM`, `PHL`). | `real_estate`, `consumer`, `finance` | `protection_extortion`, `illicit_finance_skim`, `smuggling_corridor` | `0.45x` | `15%` | Strict hierarchical seniority (`+12` `BossTrust` weight); in high-`RuleOfLaw` Asian states (`JPN`/`HKG`), rank `>= Capo` imposes anti-gang banking/mortgage blacklist (`ComplianceRisk +10` floor). |
| **`bratva_eurasian`** | Eurasia (`RUS`, `UKR`, `BLR`, `KAZ`, `UZB`, `GEO`, `ARM`, `AZE`, `TUR`) & European/Gulf diaspora hubs (`DEU`, `GBR`, `ARE`, `CYP`). | `energy`, `real_estate`, `consumer` | `smuggling_corridor`, `bid_rigging_waste`, `protection_extortion` | `1.25x` | `16%` | High corrupt-official synergy (`1.25x` bribe discount in `CorruptionIndex < 35` states) and state-contract skimming; sudden political-patron purge risk if `RulingCoalition` shifts. |
| **`cyber_syndicate`** | Global / Remote (`USA`, `DEU`, `RUS`, `UKR`, `NGA`, `ROU`, `BRA`, `SGP`, `EST`, `KOR`); requires `Edu >= 50` OR `INT >= 11` OR `tech`/`finance` career/prison blueprint. | `tech`, `finance` | `cyber_fraud_ops`, `illicit_finance_skim` | `0.15x` | **`24%`** | Zero local turf-war street presence; executes BEC/ransomware/payment-fraud globally; steepest FATF laundering haircut (`22%–26%`) and cross-border MLAT wiretap exposure. |
| **`white_collar_ring`** | Global Financial Centers (`USA`, `GBR`, `DEU`, `CHE`, `SGP`, `HKG`, `ARE`, `LUX`, `CYP`); requires `Rung >= 3` (`finance`/`legal`/`real_estate`) OR `prison_inmate_white_collar_cellmate` intro. | `finance`, `legal`, `real_estate` | `illicit_finance_skim`, `bid_rigging_waste` | `0.05x` | `20%` | Highest single-cycle yield (`2.5x–6.0x` median wage) via procurement collusion, VAT carousels & insider syndication; triggers intense forensic AML/SAR `ComplianceRisk` accrual. |

---

## 3. Hierarchy Progression, Crew Founding & SFC Tribute Flows

### 3.1 Entry Channels & Independent Crew Founding

1. **Prison Warm Sponsorship (`v0.17.0` Bridge):** Holding an active `RelSyndicateContact` (`tag:syndicate_sponsor:*`) from `prison_inmate_syndicate_lieutenant` or `prison_inmate_white_collar_cellmate` immediately unlocks `syndicate_post_release_welcome` (or `CmdJoinSyndicate{SponsorID}`), bypassing cold `Associate` probation (`+0.45` log-odds, starting directly at **Rank 2 `Soldier`** with `+10 BossTrust` or unlocking `white_collar_ring` entry).
2. **Cold Underworld Pitch (`CmdJoinSyndicate`):** Requires `Age >= 18`, not incarcerated, `UnderworldRep >= 30` (or `Rung >= 3` in `finance`/`legal` for `white_collar_ring`), and `>= 1` completed `v0.17.0` `T2`/`T3` operation. Evaluated via `ComputeLogOdds` (`p0 = 0.48`, shifted by `UnderworldRep`, `CHA`, `INT`, `ActiveCriminalRecord`, `RuleOfLaw`).
3. **Found Independent Crew (`CmdFoundSyndicateCrew`):** Requires `Age >= 23`, `UnderworldRep >= 50`, not currently bound to another syndicate (`Rank == 0`), liquid startup escrow `>= 8x` city median monthly wage (`actor.ID -> cc.HouseholdPoolID` equipment/safe-house capitalization), and **`>= 1` owned `KindBusiness` front** (or `>= 2` living `RelSyndicateContact`/`RelFixer` edges with `Trust >= 60`). Enters directly as **Rank 3 (`Capo` / Crew Boss)** with `CrewSize = 3`, retaining `100%` of downstream crew net revenue while immediately drawing rival turf pressure.

### 3.2 Five-Tier Rank Ladder, Bandwidth (`BW`) & Tribute Matrix

| Rank | Canonical Code | Promotion Gates (`CmdPromoteSyndicateRank`) | `CrimeBW` | Crew Cap | Upstream Tribute Paid (`Actor -> HouseholdPoolID`) | Downstream Crew Kickback (`HouseholdPoolID -> Actor`) | USSG §3B1.1 Sentencing Mult |
| :---: | :--- | :--- | :---: | :---: | :---: | :---: | :---: |
| **1** | **`associate`** | Entry rank via `CmdJoinSyndicate` | `8 BW` | `0` | **`25%`** of gross racket flow | `0` | `1.00x` |
| **2** | **`soldier`** | `MonthsInRank >= 6`, `BossTrust >= 55`, `UnderworldRep >= 40` *(or instant via `v0.17.0` prison sponsor)* | `16 BW` | `0` | **`20%`** of gross racket flow | `0` | `1.15x` |
| **3** | **`capo`** | `MonthsInRank >= 12`, `BossTrust >= 70`, `UnderworldRep >= 60`, owns `>= 1` bound `KindBusiness` front *(or `CmdFoundSyndicateCrew`)* | `26 BW` | `6` | **`15%`** *(or `0%` if independent crew)* | `15%` of each loyal crew member's monthly take (`0.45x–0.90x` wage/member) | `1.35x` |
| **4** | **`underboss`** | `MonthsInRank >= 18`, `BossTrust >= 82`, `UnderworldRep >= 78`, `CrewLoyalty >= 65`, `>= 2` bound fronts (or `>= 1` bribed official) | `34 BW` | `10` | **`10%`** *(or `0%` if independent)* | `18%` per crew member (`0.60x–1.20x` wage/member) | `1.60x` |
| **5** | **`boss`** | `MonthsInRank >= 24`, `UnderworldRep >= 90`, `CrewLoyalty >= 75` via Boss succession or internal takeover (`CmdSyndicateTakeover`) | `42 BW` | `12` | **`0%`** (top of ladder) | `20%` per crew member + regional capo tribute (`1.0x–2.2x` wage/slot) | `1.85x` |

- **Bandwidth Coupling (`household.System.computeBandwidth`):** Adding `CrimeBW` (`8..42 BW`) alongside a formal `45 BW` job + `11–14 BW` social circles pushes total BW over `BandwidthCap (100)`, forcing high-rank operators to quit formal jobs, hire a `HasGM` manager on their `KindBusiness` fronts (`-22 BW`), or absorb `ChronicBurnout` stress penalties.
- **Loyalty & Suspicion Dynamics:**
  - `BossTrust` (`0..100`) increases `+1.5/mo` when upstream tribute settles cleanly without missed payments (`MissedTributeStreak == 0`) and drops `-12` on skipped tribute, `-15` on `WiretapEvidence >= 55` linked to player rackets, and `-> 0` on cooperation.
  - `CrewLoyalty` (`0..100`) increases with regular crew profit-sharing / `CmdPayCrewBonus` (`0.35x` city median wage -> `HouseholdPoolID`, `+8 Loyalty`) and erodes `-2.0/mo` during `WiretapEvidence >= 45` panic, unpaid crew arrears, or violent turf setbacks (`-8 Loyalty`).
  - `HeatSuspicion` (`0..100`, internal counter-rat suspicion) spikes if the player cuts plea deals, suffers repeated unexplained busts while avoiding arrest (`+18`), or fires crew erratically; at `HeatSuspicion >= 75`, triggers `syndicate_internal_audit` (loyalty test / expulsion or internal hit risk).

### 3.3 Stock-Flow Ledger Conservation (`VerifyConservation() == nil`)

Zero unbacked cash creation or deletion occurs at any syndicate rank:

| Financial Flow | Source Ledger Account | Destination Ledger Account | Ledger Category Tag | Conservation Guard |
| :--- | :--- | :--- | :--- | :--- |
| **Solo / Associate Racket Payout** | `cc.HouseholdPoolID` | `actor.ID` | `crime:racket_payout` | Tracked in `DirtyProceedsUSD`; `allowOverdraft: true` on canonical `HouseholdPoolID` |
| **Front-Bound Racket Inflow** | `cc.HouseholdPoolID` | `frontFirmID` | `crime:front_racket_inflow` | Credited separately from legit `MonthlyRevenue`; subject to `SectorWashRatio` cap |
| **Downstream Crew Kickbacks** | `cc.HouseholdPoolID` | `actor.ID` | `crime:crew_kickback` | Derived strictly from active loyal non-jailed `CrewMembers`; increments `DirtyProceedsUSD` |
| **Upstream Boss Tribute** | `actor.ID` | `cc.HouseholdPoolID` | `crime:syndicate_tribute` | Settled in `crime.System`; unpaid tribute increments `MissedTributeStreak` (`-12 BossTrust`) |
| **Money Laundering (`launder_proceeds`)** | `actor.ID` (or `frontFirmID`) | `frontFirmID` (net clean) + `cc.HouseholdPoolID` (haircut) + `cc.TreasuryID` (corp tax) | `crime:launder_wash` / `crime:launder_haircut` | Haircut (`12%–26%`) exits to `HouseholdPoolID`; clean proceeds face `business:corp_tax` before dividend payout |
| **Official Bribe Retainer** | `actor.ID` | `officialID` *(if living NPC)* or `cc.HouseholdPoolID` | `crime:bribe_payment` | Uses `PayWithAutoFX` in actor currency |
| **RICO Forfeiture & Front Seizure** | `actor.ID` / `frontFirmID` / `e.CapPoolID` | `cc.TreasuryID` | `legal:rico_forfeiture` | Sweeps `DirtyProceedsUSD` + `50%–100%` tainted front firm cash |

---

## 4. Rackets & `KindBusiness` Money-Laundering Fronts (Anti-Exploit Model)

### 4.1 Binding Rackets Strictly to `KindBusiness` Fronts

Per [Europol EU-SOCTA 2025](https://www.europol.europa.eu/publications-events/main-reports/eu-serious-and-organised-crime-threat-assessment-eu-socta) (`86%` reliance on Legal Business Structures), every recurring `v0.17.1` racket (`CmdManageSyndicateRacket`) **requires binding to a player-owned `KindBusiness` entity** (`RelOwns`, `fc.PlayerOwned == true`, non-bankrupt, matching city & eligible sector):

| Racket ID | Required Front Sector(s) | Min Rank | Monthly Gross Yield (2026 Wage Mult) | Base Annualized Heat / Wiretap Delta | Special Operational Hook |
| :--- | :--- | :---: | :---: | :--- | :--- |
| **`protection_extortion`** | `consumer`, `real_estate` | `Soldier` (`2`) | `1.1x–2.2x` median wage *(scales `+0.15x` per `Headcount/10`)* | `+4.5 Heat/mo`, `+2.5 Wiretap/mo` | Unlocks local turf share conflict; mitigated `-35%` wiretap by `police_chief` bribe. |
| **`smuggling_corridor`** | `consumer`, `energy`, `real_estate` | `Soldier` (`2`) | `1.6x–3.2x` median wage $\times (1 + 1.5 \cdot \text{CapCtrlRate})$ | `+5.5 Heat/mo`, `+3.0 Wiretap/mo` | Boosted `+28%` margin & `-50%` seizure by `customs_port` bribe; highest `cartel`/`bratva` affinity. |
| **`bid_rigging_waste`** | `real_estate`, `energy` | `Capo` (`3`) | `2.0x–4.0x` median wage | `+3.0 Heat/mo`, `+3.5 Wiretap/mo` | Boosted `+30%` by `civic_politician` bribe or `v0.17.2` Mayor/Councilor link. |
| **`cyber_fraud_ops`** | `tech`, `finance` | `Soldier` (`2`) + `Edu>=50` | `1.8x–3.8x` median wage | `+4.0 Heat/mo`, `+3.2 Wiretap/mo` | Operates remotely across borders (`0` street turf war); high MLAT detection in `RuleOfLaw >= 75`. |
| **`illicit_finance_skim`** | `finance`, `legal`, `real_estate` | `Capo` (`3`) | `2.4x–5.2x` median wage | `+2.5 Heat/mo`, `+4.2 Wiretap/mo` | Feeds directly into AML SAR & forensic audit scrutiny (`ComplianceRisk +3.5/mo`). |

### 4.2 Revenue-Capped Laundering & Zero Infinite Money-Printer Controls

To eliminate infinite money-printer exploits while making business ownership strategically meaningful:
1. **Legitimate Revenue Throughput Ceiling (`MaxLaunderLocal`):**
   - Executed in `crime.System` (`PhasePlayer`, strictly **after** `business.System` updates `fc.MonthlyRevenue`):
     $$\text{MaxLaunderLocal} = \lfloor \text{fc.MonthlyRevenue} \times \text{SectorWashRatio}(\text{fc.SectorID}) \times (1 + \text{LaunderEfficiencyBonus}) \rfloor$$
   - `SectorWashRatio`: `consumer = 0.45`, `real_estate = 0.35`, `tech = 0.25`, `finance = 0.25`, `energy = 0.15`, `legal = 0.20`, `healthcare/defense = 0.10`.
   - `LaunderEfficiencyBonus`: `+0.15` if unlocked via `prison_inmate_white_collar_cellmate` (`inmate_wc_shell_blueprint`), `0.00` otherwise.
   - A tiny `$5,000/mo` shop (`Headcount = 4`) can only clean at most `$2,250/mo`; laundering `$1M/mo` requires building a genuine multi-hundred-headcount legitimate enterprise with real payroll and macro exposure!
2. **FATF Structuring Haircut & Corporate Tax Drag:**
   - Every laundered batch deducts an explicit FATF-grounded structuring fee (`12%` `consumer`, `16%` `real_estate`, `20%` `white_collar_ring`, `24%` `cyber_syndicate`) transferred `actor.ID -> cc.HouseholdPoolID` (`crime:launder_haircut`) and posts the net washed amount through the front firm's taxed margin (`business:corp_tax` -> `cc.TreasuryID`) before paying clean owner dividends.
3. **GM Insider Leak Risk on Front Firms:**
   - Setting `HasGM = true` on a `IsSyndicateFront = true` business relieves `-22 BW` at the cost of **`+12%/yr` insider whistleblower hazard** unless `BossTrust >= 75` or `prosecutor_judge` protection is active.
4. **Tainted Front Forfeiture Lock (`CmdExitBusiness` & Conviction):**
   - Attempting `CmdExitBusiness` while `fc.TaintedProceedsUSD > 0` flags AML suspicious liquidation (`ComplianceRisk +15`) until `12m` of clean un-bound operation dilutes taint (`-10%/mo` clean decay). On RICO conviction, **`50%–100%` of tainted front firm cash and forced equity seizure** settles to `cc.TreasuryID`.

---

## 5. Turf Rivalry, Informants, Wiretaps & Federal/National RICO

### 5.1 Turf Rivalry & Crew Attrition (`O(1)` Scalar Crew Model)

Instead of spawning dozens of full `KindPerson` entities per crew, `SyndicateProfileComponent.Crew` maintains a compact sorted slice `[]CrewMemberRecord` (`max 12` slots, `O(1)` serialization), while only `<= 2` key promoted Lieutenants / Sponsors occupy `RelationGraph` Bucket `B6` (`RelSyndicateContact`):
- Each `CrewMemberRecord` stores `{ID, NameEN, NameRU, Role, Loyalty (0..100), Competence (0.5..1.5), HeatExposure (0..100), Arrested bool, SuspectedRat bool}`.
- **Turf Conflict (`syndicate_turf_conflict`):** Fires via `AnnualToTickHazard(p_yr, 12)` where `p_yr = clamp((0.14 + 0.08 * ActiveRackets) * RegionalViolenceMult * (1 - PoliceBribe*0.35), 0.02, 0.55)` (`cooldown 18m`).
  - **1. Negotiate Territory Split (`$0` safe):** Cedes `-15%` racket revenue for `12m`, `BossTrust -3`, `0` violence/wiretap spike.
  - **2. Pay Off Rival / Enforcers (`0.8x` median wage -> `HouseholdPoolID`):** Keeps full revenue, `CrewLoyalty +4`, `ComplianceRisk +5`.
  - **3. Armed / Coercive Enforcement (`$0`):** `ComputeLogOdds` (`PHY`, `WIL`, `CrewSize`, `CrewLoyalty`) -> Win adds `+12%` racket revenue (`12m`), `UnderworldRep +8`, **`WiretapEvidence +15`**, `IllicitHeat +20`, injury risk (`-8 Health`); Loss injures `-15 Health`, kills/incapacitates `1` crew slot, `-10 CrewLoyalty`.

### 5.2 Informants, Wiretaps & RICO Conspiracy Escalation

1. **Wiretap & Electronic Surveillance Meter (`WiretapEvidence 0..100`):**
   - Accumulates monthly from active rackets (`+1.5..+4.2/mo`), turf clashes (`+15`), failed laundering checks (`+10`), and high `IllicitHeat >= 65` (`+2.0/mo`), scaled by `WiretapGrowthMult(RuleOfLaw)` and damped `-35%` by an active `prosecutor_judge` bribe (`-40%` street `p_det` from `police_chief`). Decays `-2.0/mo` only when all rackets are paused (`ActiveRackets == 0`).
2. **Cooperating Witness / Informant Mechanics (`syndicate_informant_suspicion`):**
   - Monthly `AnnualToTickHazard` flip check per `CrewMemberRecord`: elevated sharply when `WiretapEvidence >= 35`, `CrewLoyalty < 45`, `RuleOfLaw >= 60`, or `Arrested == true` (`ComputeLogOdds` flips member into a confidential informant `SuspectedRat` probe).
   - If undetected for `3m–6m`, informant feeds `+6.0/mo` `WiretapEvidence` and locks in **`InformantTestifying = true`** on indictment.
   - When suspected (`syndicate_informant_suspicion` interrupt): **Wait & Cut Ties (`$0` safe)** (shuts down affected racket for `6m`, stops further wiretap bleed), **Counter-Surveil & Confront (`CHA`/`INT` roll)** (neutralizes leak or triggers early indictment if botched), or **Silence / Force Flight** (high `WiretapEvidence +22` & homicide exposure if caught!).
3. **National / Federal RICO Conspiracy Indictment (`rico_conspiracy_indictment`):**
   - Triggers in `legal.System` (`PhaseEvents`) when **`WiretapEvidence >= 75 && PredicateCount >= 2`** (or `WiretapEvidence >= 90`).
   - Populates `PendingCase` with `Class: "felony_rico"` and **4-way choices** (`CanAffordInterruptChoice` enforced upfront; Choice 4 guarantees `$0` fallback):
     - **Choice 1 — Post RICO Bail & Contest Multi-Count Trial (`25%` of `IllicitUSD` capped at `$500K` -> `cc.TreasuryID` escrow):** Trial acquittal roll (`ComputeLogOdds`: `12% / 22% / 35%` counsel base minus `-0.12 * PredicateCount` and `-0.85` if `InformantTestifying == true`, yielding **8%–25% acquittal / 75%–92% conviction** matching [BJS RICO 2012–2022](https://bjs.ojp.gov/library/publications/racketeer-influenced-and-corrupt-organizations-rico-cases-federal-courts-2012)). Conviction applies `BaseMonths(48..120m) * RankRoleMult(1.0..1.85) * SentencingPunitiveness`, `100%` `DirtyProceedsUSD` + `75%` tainted front forfeiture.
     - **Choice 2 — Standard Plea Bargain (`$0` upfront / fine & asset forfeiture):** Deterministic `-40%` custodial discount, `100%` `DirtyProceedsUSD` + `50%` tainted front forfeiture, clean bail status if bail posted.
     - **Choice 3 — Substantial Assistance Cooperation (§5K1.1 State's Evidence, `$0`):** Available when `Rank <= Underboss` (or `Boss` testifying on transnational supplier). Grants **`-50%` custodial sentence** (median [USSC §5K1.1](https://www.ussc.gov/guidelines/5k11)), severs all syndicate contacts (`CrewLoyalty -> 0`, `MarkedTraitor = true`), and automatically queues **`witness_protection_offer`** (Section 7.1).
     - **Choice 4 — Pretrial Detention & Public Defender (`$0` safe fallback):** Enters custody immediately (1:1 time-served credit toward trial/plea).

---

## 6. Corrupt-Official Bribery & Bidirectional `v0.17.2` Civic Politics Hooks

Both directions execute strictly via `ws.Components`, `ws.Graph`, `ws.Ledger`, and `EventBus` — **zero imports between `crime` and `politics` packages**:

### 6.1 Player Syndicate Capturing Public Officials (`CmdBribeOfficial`)

Players at `Rank >= Soldier` (or `UnderworldRep >= 35`) can cultivate and retain up to `<= 2` corrupt officials (`RelCorruptOfficial`, counted inside Bucket `B6` or dedicated `CorruptHooks` slice) across 4 institutional roles:

| Bribe Target Role | Monthly Retainer (`PayWithAutoFX` -> `officialID` / `HouseholdPoolID`) | Operational Protection Effect | Detection & Scandal Risk (`RuleOfLaw`-Scaled) |
| :--- | :---: | :--- | :--- |
| **`police_chief`** | `1.2x` median wage $\times (2 - \text{BriberyEfficacyMult})$ | `-40%` `p_det` on street/smuggling/extortion ops; suppresses `-50%` turf-conflict heat spikes. | `BribeDetectionRisk` (`4%–28%/yr`); caught = `+25` `WiretapEvidence` + immediate bribery predicate. |
| **`prosecutor_judge`** | `2.0x` median wage $\times (2 - \text{BriberyEfficacyMult})$ | `-35%` monthly `WiretapEvidence` growth; `+0.25` acquittal/bail/expungement log-odds (`+0.35` if `RuleOfLaw < 40`). | `BribeDetectionRisk * 1.25`; caught = mandatory recusal + `PredicateCount +2`. |
| **`customs_port`** | `1.5x` median wage $\times (2 - \text{BriberyEfficacyMult})$ | `+28%` `smuggling_corridor` net margin; cuts contraband seizure hazard `-50%`. | `BribeDetectionRisk * 0.90`; caught = border alert (`VisaCrimStrict` escalation). |
| **`civic_politician`** | `1.8x` median wage $\times (2 - \text{BriberyEfficacyMult})$ | Shields bound `KindBusiness` fronts from municipal audits (`-45%` AML inspection weight); boosts `bid_rigging_waste` yield `+30%`; links directly to `v0.17.2` local officeholders! | `BribeDetectionRisk * 1.15`; triggers `v0.17.2` **`political_scandal_hearing`** on exposure. |

### 6.2 Bidirectional Integration with `v0.17.2` `CivicOfficeState`

1. **Corrupt Officeholder Path (`politics` + `crime`):** When the protagonist holds an active `CivicOfficeState` (`Rung 1..4` Mayor / MP / Senator / Minister in [`GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`](GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md) §4):
   - Unlocks **`CmdAcceptIllicitCampaignFunds`** (`12m` CD): routes underground syndicate backing (`cc.HouseholdPoolID -> cc.TreasuryID` flagged as `CampaignWarChestLocal` or personal kickback -> `DirtyProceedsUSD`), granting `+0.30` election log-odds and `LobbyInfluence +0.15` while triggering `1.8x` `ComplianceRisk` scrutiny, `+18 IllicitHeat`, and cross-coupling `political_scandal_hearing` with `rico_conspiracy_indictment` if exposed (`OPB`/`MDP`/`MJA` regimes replace electoral scandal with anti-corruption purge + asset seizure).
2. **Clean Officeholder Crackdown Path (`CmdEnactPolicy` in `v0.17.2`):**
   - A clean `Mayor` (`Rung 2`) or `Cabinet Minister / PM / President` (`Rung 4`) with zero active syndicate membership can enact **`anti_corruption_taskforce`**, temporarily raising effective `RuleOfLaw` (`+8`, up to `100`) and reducing city `IllicitRacketYield` by `-20%` (`12m` duration, `24m` cooldown).

---

## 7. Exit Ramps: Witness Protection, Quiet Retirement & Dynastic Succession

1. **Witness Protection (`CmdAcceptWitnessProtection` — USMS WITSEC Model):**
   - *Unlock:* Post-§5K1.1 cooperation verdict (`MarkedTraitor == true`) against a Tier-3+ syndicate (`Capo`/`Underboss`/`Boss` or high retaliation risk).
   - *Execution:*
     - Liquidates remaining tainted `KindBusiness` fronts & non-portable illicit holdings at `65%` distress valuation (`frontCash -> actor.ID` minus `100%` `DirtyProceedsUSD` forfeiture -> `cc.TreasuryID`).
     - Relocates actor (and consenting `RelSpouse` / minor `RelChild` via `G3` family toggle) to a distinct safe city inside citizenship/allied bloc (`ResidenceCityID` updates; zero Exit Tax).
     - Resets `FullNameEN/RU` via identity alias (`Reputation = 0`, `UnderworldRep = 0`, clears active `IllicitHeat` to `0`, keeps sealed government reference).
     - Severs ALL `RelSyndicateContact`, `RelFixer`, `RelCorruptOfficial`, and non-family `RelFriend` edges (`MarkedTraitor` active; `InWitnessProtection = true`).
     - Grants `18m` government resettlement stipend (`cc.TreasuryID -> actor.ID`, `1.0x` target city modest wage).
     - **Protocol Discipline vs. Retaliation Hazard:** While following WITSEC rules (`0` contact with origin underworld, `0` new offenses, stays outside origin city), **`RetaliationHazard = 0.0%`** (matching [USMS](https://www.usmarshals.gov/what-we-do/witness-security) record). Breaking protocol (returning to origin city or committing a new crime) cancels protection and activates **`AnnualToTickHazard(0.18)`** retaliation ambush interrupts (`-25..-45 Health`, `DeathCauseSyndicateRetaliation` if `Health <= 25`).
2. **Quiet Retirement / Buying Out Clean (`CmdSyndicateBuyoutClean`):**
   - *Unlock:* `Rank >= Capo`, `CaseStage == "none"`, `WiretapEvidence < 30`, and `DirtyProceedsUSD == 0` (must finish laundering or surrender remaining dirty cash first).
   - *Cost:* Pays severance tribute (`12x` median wage at `Capo`, `20x` at `Underboss`, or **`$0`** if `Rank == Boss && BossTrust/CrewLoyalty >= 75` delegating leadership to top loyal `CrewMemberRecord`).
   - *Effect:* Clears `SyndicateArchetype`/`Rank`, removes `CrimeBW`, clears `IsSyndicateFront = false` on clean businesses (keeping legitimate equity intact!), leaves a **`24m` Legacy Cold-Case Tail** (`10%/yr` audit/wiretap check if `PredicateCount >= 3`, dropping to `0%` permanently after `24` clean months).
3. **Dynastic Succession (`v0.13.3` `pass_to_heir` & `HeirGMID`):**
   - *Minor Heirs (`Age < 18`):* NEVER inherit criminal status, rackets, or `IllicitHeat`; clean non-forfeited estate flows strictly into the `v0.13.3` locked **Minor-Heir Guardianship Trust**.
   - *Adult Heirs (`Age >= 18`):* On founder death (when `Rank >= Capo` and `CaseStage < "indicted"`), `DirtyProceedsUSD` faces `50%` estate compliance seizure if `WiretapEvidence >= 40`. For remaining syndicate front firms (`HeirGMID`), the adult heir receives **`inherit_syndicate_crossroads`** (`1` interrupt):
     - **Dismantle & Go Clean (`$0` safe):** Closes all rackets, forfeits remaining dirty cash, clears `IsSyndicateFront`, preserves clean `KindBusiness` equity & `Reputation`.
     - **Claim Syndicate Mantle (`$0`):** Heir assumes `Rank = Soldier` (or `Capo` if `Boss` legacy & `CHA >= 11`), inherits `50%` of former `CrewMembers` (`Loyalty -15`), bound front firms, and `+25` starting `IllicitHeat`.

---

## 8. Concrete Go Schema (`omitempty`), Systems DAG, Probability Tables & Locale Keys

### 8.1 Strictly Acyclic Package DAG (`AGENTS.md` Compliant)

```mermaid
flowchart TD
    Kernel["internal/kernel\n(Zero internal imports:\nGraph, Ledger, Contracts, RNG, SplitRNG)"]
    Modern["internal/domain/modern\n(Imports ONLY internal/kernel:\nSyndicateProfile, CrewMemberRecord, Events)"]
    StatsDB["internal/statsdb\n(Imports ONLY internal/kernel:\nComputeLogOdds, AnnualToTickHazard)"]
    Storage["internal/storage\n(fullearth.go / worlddata.go:\nCorruptionIndex, RuleOfLaw, SentencingTier)"]

    BizSys["internal/systems/business\n(PhasePlayer #1: MonthlyRevenue, EBITDA)"]
    CrimeSys["internal/systems/crime\n(PhasePlayer #2: Rackets, Laundering, Wiretaps, Bribes)"]
    SocialSys["internal/systems/social\n(PhasePlayer #3: B6 Graph Decay & Pruning)"]
    HouseSys["internal/systems/household\n(PhasePlayer #4: CrimeBW, Stress, Upkeep)"]
    LegalSys["internal/systems/legal\n(PhaseEvents #1: RICO, Prison Networking, WITSEC)"]
    PolSys["internal/systems/politics\n(PhaseWorldMacro: Elections, CivicOffice, Scandals)"]

    Sim["internal/sim\n(Orchestrator: Commands, Preview, ActionsHub)"]

    Kernel --> Modern
    Kernel --> StatsDB
    Kernel --> Storage
    Modern --> BizSys
    Modern --> CrimeSys
    Modern --> SocialSys
    Modern --> HouseSys
    Modern --> LegalSys
    Modern --> PolSys
    StatsDB --> CrimeSys
    StatsDB --> LegalSys
    StatsDB --> PolSys
    BizSys --> Sim
    CrimeSys --> Sim
    SocialSys --> Sim
    HouseSys --> Sim
    LegalSys --> Sim
    PolSys --> Sim
    Storage --> Sim
```

*(Note: `internal/systems/*` NEVER import each other; `business.System -> crime.System -> household.System -> legal.System` communicate exclusively via `WorldState` components, `ws.Graph`, `ws.Ledger`, and `kernel.EventBus`.)*

### 8.2 Additive Go Schemas (`omitempty` Backward-Compatible)

```go
// internal/kernel/graph.go (additive constants only)
const (
	RelFixer           = "fixer"            // corrupt/sympathetic guard or inside facilitator
	RelSyndicateContact = "syndicate_contact" // prison ally, lieutenant, or syndicate sponsor
	RelCorruptOfficial = "corrupt_official" // bribed police chief, prosecutor/judge, customs, or civic official
)
```

```go
// internal/domain/modern/components.go (CompSyndicate = "modern:syndicate")
const (
	CompSyndicate = "modern:syndicate"

	SyndicateMafiaCamorra  = "mafia_camorra"
	SyndicateCartel        = "cartel"
	SyndicateTriadYakuza   = "triad_yakuza"
	SyndicateBratva        = "bratva_eurasian"
	SyndicateCyber         = "cyber_syndicate"
	SyndicateWhiteCollar   = "white_collar_ring"

	SyndRankNone      = 0
	SyndRankAssociate = 1
	SyndRankSoldier   = 2
	SyndRankCapo      = 3
	SyndRankUnderboss = 4
	SyndRankBoss      = 5
)

type CrewMemberRecord struct {
	ID           string  `json:"id"`
	NameEN       string  `json:"name_en"`
	NameRU       string  `json:"name_ru"`
	Role         string  `json:"role"`                    // "enforcer", "smuggler", "hacker", "accountant"
	Loyalty      float64 `json:"loyalty"`                 // 0..100
	Competence   float64 `json:"competence"`              // 0.60..1.50
	HeatExposure float64 `json:"heat_exposure,omitempty"` // 0..100
	Arrested     bool    `json:"arrested,omitempty"`
	SuspectedRat bool    `json:"suspected_rat,omitempty"`
	IsInformant  bool    `json:"is_informant,omitempty"`
}

type ActiveRacket struct {
	RacketID        string          `json:"racket_id"`
	FrontFirmID     kernel.EntityID `json:"front_firm_id"`
	StartedTick     kernel.Tick     `json:"started_tick"`
	PausedUntilTick kernel.Tick     `json:"paused_until_tick,omitempty"`
	TurfBonusMult   float64         `json:"turf_bonus_mult,omitempty"` // 0.85..1.20
	Active          bool            `json:"active"`
}

type BribeHook struct {
	Role              string            `json:"role"` // "police_chief", "prosecutor_judge", "customs_port", "civic_politician"
	OfficialID        kernel.EntityID   `json:"official_id,omitempty"`
	CountryISO3       string            `json:"country_iso3"`
	Currency          kernel.ResourceID `json:"currency"`
	MonthlyRetainer   kernel.Amount     `json:"monthly_retainer"`
	EstablishedTick   kernel.Tick       `json:"established_tick"`
	ExposureRisk      float64           `json:"exposure_risk,omitempty"`
}

type InvestigationState struct {
	WiretapEvidence     float64     `json:"wiretap_evidence,omitempty"` // 0..100
	PredicateCount      int         `json:"predicate_count,omitempty"`
	CaseStage           string      `json:"case_stage,omitempty"` // "none", "preliminary", "wiretap_warrant", "grand_jury"
	InformantTestifying bool        `json:"informant_testifying,omitempty"`
	LegacyTailUntilTick kernel.Tick `json:"legacy_tail_until_tick,omitempty"`
}

type SyndicateProfileComponent struct {
	Archetype            string             `json:"archetype,omitempty"`
	Rank                 int                `json:"rank,omitempty"` // 0..5
	IsIndependentCrew    bool               `json:"is_independent_crew,omitempty"`
	MonthsInRank         int                `json:"months_in_rank,omitempty"`
	BossTrust            float64            `json:"boss_trust,omitempty"`      // 0..100
	CrewLoyalty          float64            `json:"crew_loyalty,omitempty"`    // 0..100
	HeatSuspicion        float64            `json:"heat_suspicion,omitempty"`  // 0..100
	MissedTributeStreak  int                `json:"missed_tribute_streak,omitempty"`
	LaunderEffBonus      float64            `json:"launder_eff_bonus,omitempty"` // +0.15 from prison WC cellmate
	Rackets              []ActiveRacket     `json:"rackets,omitempty"`
	Crew                 []CrewMemberRecord `json:"crew,omitempty"`        // capped <= 12
	Bribes               []BribeHook        `json:"bribes,omitempty"`      // capped <= 2
	Investigation        InvestigationState `json:"investigation,omitempty"`
	MarkedTraitor        bool               `json:"marked_traitor,omitempty"`
	InWitnessProtection  bool               `json:"in_witness_protection,omitempty"`
	WitnessOriginCityID  kernel.EntityID    `json:"witness_origin_city_id,omitempty"`
	WitnessStipendUntil  kernel.Tick        `json:"witness_stipend_until,omitempty"`
	SyndicateSuccessorID kernel.EntityID    `json:"syndicate_successor_id,omitempty"`
}

// Additive omitempty fields on existing components:
// - CountryComponent / SimLODCountry / WorldCountryRecord:
//     CorruptionIndex float64 `json:"corruption_index,omitempty"` // 0..100 TI CPI
//     RuleOfLaw       float64 `json:"rule_of_law,omitempty"`      // 0..100 WGI pct
// - FirmComponent:
//     IsSyndicateFront   bool          `json:"is_syndicate_front,omitempty"`
//     TaintedProceedsUSD kernel.Amount `json:"tainted_proceeds_usd,omitempty"`
// - PersonComponent:
//     WantedFugitive bool `json:"wanted_fugitive,omitempty"`
```

### 8.3 Empirical Calibration Tables (`ComputeLogOdds` & `AnnualToTickHazard`)

#### A. `ComputeLogOdds` Action & Resolution Rolls

| Mechanic / Command | Base Rate $p_0$ (`logit`) | Calibrated $\beta_i x_i$ Modifiers | Clamp $[p_{\min}, p_{\max}]$ |
| :--- | :---: | :--- | :---: |
| **`CmdJoinSyndicate`** | `0.48` (`-0.08`) | `+0.03*(UnderworldRep-30)`, `+0.08*(CHA-10)`, `+0.45` if `RelSyndicateContact` prison sponsor, `-0.25` if `RuleOfLaw >= 80`, `-0.50` if `HeatSuspicion >= 40` | `[0.12, 0.94]` |
| **`CmdPromoteSyndicateRank`** | `0.55` (`+0.20`) | `+0.03*(BossTrust-60)`, `+0.025*(UnderworldRep-45)`, `+0.06*(INT-10)`, `+0.06*(CHA-10)`, `-0.40` if `WiretapEvidence >= 45` | `[0.15, 0.92]` |
| **`syndicate_turf_conflict` (Enforce)** | `0.52` (`+0.08`) | `+0.08*(PHY-10)`, `+0.05*(WIL-10)`, `+0.07*len(Crew)`, `+0.015*(CrewLoyalty-55)`, `-0.18*RegionalViolenceMult` | `[0.15, 0.90]` |
| **`CmdBribeOfficial` (Establish)** | `0.58` (`+0.32`) | `+1.10*(BriberyEfficacyMult-1.0)`, `+0.08*(CHA-10)`, `+0.25*log10(max(1,Retainer/MedianWage))`, `-0.35` if `CaseStage != "none"` | `[0.12, 0.92]` |
| **`rico_conspiracy_indictment` (Trial Acquittal)** | Counsel `0.12`/`0.22`/`0.35` | `-0.12*PredicateCount`, `-0.85` if `InformantTestifying`, `+0.35` if active `prosecutor_judge` bribe (`RuleOfLaw<50`), `-0.01*(RuleOfLaw-50)` | `[0.04, 0.45]` |

#### B. Monthly Hazards via `AnnualToTickHazard(p_yr, 12)` (`p_tick = 1 - (1 - p_yr)^(1/12)`)

| Recurring Monthly Hazard | Annualized Formula $p_{\text{yr}}$ | Clamp $[p_{\min}, p_{\max}]$ | Effect on Trigger |
| :--- | :--- | :---: | :--- |
| **Turf Rivalry Incident** | `(0.14 + 0.08 * ActiveRackets) * RegionalViolenceMult * (1 - 0.35 * HasPoliceBribe)` | `[0.02, 0.55]` | Fires `syndicate_turf_conflict` (`18m` CD) |
| **Crew Informant Flip** | `sigmoid(logit(0.06) + 0.035*(Wiretap-35) - 0.04*(CrewLoyalty-50) + 0.015*(RuleOfLaw-50) + 1.1*Arrested)` | `[0.01, 0.65]` | Sets `IsInformant = true`, triggers `syndicate_informant_suspicion` |
| **Bribe Sting / Discovery** | `BribeDetectionRisk * (1.0 + 0.012*WiretapEvidence) * (1.3 if civic_politician)` | `[0.03, 0.42]` | Severs bribe hook, adds `PredicateCount +2`, `+25 Wiretap` (`political_scandal_hearing` if civic) |
| **Front Firm GM Leak** | `0.12 * bool(IsSyndicateFront && HasGM) * (1 - 0.50*bool(BossTrust>=75))` | `[0.00, 0.15]` | Adds `+15 WiretapEvidence`, `+10 ComplianceRisk` |
| **WITSEC Breach Retaliation** | `0.18 * bool(InWitnessProtection && ProtocolBroken)` (`0.00` while compliant!) | `[0.00, 0.25]` | Fires retaliation ambush interrupt (`-25..-45 Health`) |

### 8.4 Actions Hub Registration & EN/RU Locale Keys

Registers under `ActionCatWorldCivic` (`"world_civic"`) and `ActionCatBusinessMoney` (`"business_money"`) in `internal/sim/queries_actions.go`:
- `CmdJoinSyndicate`, `CmdFoundSyndicateCrew`, `CmdPromoteSyndicateRank`, `CmdRecruitCrew`, `CmdManageSyndicateRacket`, `CmdLaunderProceeds` (bound to selected `KindBusiness` front), `CmdBribeOfficial`, `CmdSyndicateBuyoutClean`, `CmdAcceptWitnessProtection` (when eligible).

| `TextRef` Key | English (`en.yaml`) | Russian (`ru.yaml`) |
| :--- | :--- | :--- |
| `modern.syndicate.arch.mafia_camorra` | `Traditional Crime Family` | `Традиционный преступный клан` |
| `modern.syndicate.arch.cartel` | `Transnational Smuggling Cartel` | `Транснациональный картель` |
| `modern.syndicate.arch.triad_yakuza` | `East Asian Brotherhood Syndicate` | `Восточноазиатский синдикат` |
| `modern.syndicate.arch.bratva_eurasian` | `Eurasian Criminal Network` | `Евразийское преступное сообщество` |
| `modern.syndicate.arch.cyber_syndicate` | `Distributed Cybercrime Ring` | `Трансграничный киберсиндикат` |
| `modern.syndicate.arch.white_collar_ring` | `Corporate & Financial Conspiracy` | `Беловоротничковый сговор` |
| `modern.syndicate.rank.1` .. `.5` | `Associate` / `Soldier` / `Capo` / `Underboss` / `Boss` | `Приближённый` / `Боец` / `Капо` / `Андербосс` / `Босс` |
| `modern.story.rico_indictment.title` | `Federal / National Conspiracy Indictment (RICO)` | `Обвинение в создании преступного сообщества` |
| `modern.story.rico_indictment.choice_coop` | `Cooperate & Turn State's Witness (§5K1.1)` | `Пойти на сделку и дать показания` |
| `modern.story.turf_conflict.title` | `Rival Syndicate Turf Escalation` | `Конфликт за территорию с конкурентами` |
| `modern.story.informant_suspicion.title` | `Suspected Informant Inside Crew` | `Подозрение на информатора в группе` |
| `modern.story.witness_protection.title` | `Witness Security Relocation Offer` | `Программа защиты свидетелей` |
| `modern.story.inherit_syndicate.title` | `Underworld Legacy Crossroads` | `Наследие теневой империи` |
| `modern.chron.laundered_front` | `Laundered {{.Amount}} through {{.Business}} (after {{.FeePct}}% fee)` | `Отмыто {{.Amount}} через {{.Business}} (комиссия {{.FeePct}}%)` |
| `modern.chron.witness_protection_active` | `Entered Witness Protection under alias {{.Alias}} in {{.City}}` | `Активирована защита свидетелей: новое имя {{.Alias}}, город {{.City}}` |

---

## 9. Verification Plan & CI Quality Gates

1. **Acyclic DAG & Determinism:**
   - `golangci-lint run` (`depguard` confirms zero `internal/systems/*` cross-imports and `internal/domain/modern` imports only `internal/kernel`).
   - `go test -race -count=5 ./internal/systems/crime/... ./internal/systems/legal/... ./internal/sim/... -run TestDeterminism` covering prison-to-syndicate sponsorship, front-bound rackets, `launder_proceeds`, informant flip, RICO §5K1.1 cooperation, WITSEC relocation, and `v0.13.3` heir succession.
2. **SFC Conservation & Anti-Exploit Tests:**
   - `TestSyndicateTributeAndFrontLaunderConservation`: Verifies `VerifyConservation() == nil` across multi-year racket inflows, crew kickbacks, boss tributes, laundering haircuts, corporate front tax, bribe payments, and RICO forfeitures (including currency redenomination scaling).
   - `TestLaunderFrontThroughputCapBlocksShellExploit`: Asserts a `$5K/mo` front rejects `> 0.45x` monthly wash volume in `Plan()`, preventing infinite money-printer exploits.
3. **Monte Carlo Balance & Calibration (`tools/balance -mc -seeds 1000`):**
   - Confirm syndicated crime bot net worth remains within `BALANCE_METHODOLOGY_RESEARCH.md` ceilings (`p90 < $150M`, median career earnings balanced against `> 60%` lifetime wiretap/RICO/turf disruption without `v0.17.2` corruption shielding).
   - Verify RICO trial conviction rate (`75%–92%`) and §5K1.1 reduction (`50% ± 3%`).
4. **Bilingual Parity (`packs`):** `go test ./packs/...` (`packcheck` 100% EN/RU key validation).

---

## 10. High-Leverage Open Alignment Questions (`<= 4` Before Coding)

1. **Q1 — `KindBusiness` Front Requirement Scope:**
   - **A) *(Recommended)* Strict Binding for All Recurring `v0.17.1` Rackets & Laundering:** Solo `Associate` gigs and `v0.17.0` `T1–T2` street hits work without a firm, but ongoing syndicate rackets and `launder_proceeds` require a player-owned `KindBusiness` front with revenue-capped wash limits (prevents money-printer exploits and links crime deeply to the economy).
   - **B) Laundering-Only Front Requirement:** Allow recurring rackets without owning a firm, requiring `KindBusiness` solely to wash `DirtyProceedsUSD`.
2. **Q2 — Boss Succession & Crew Management Abstraction:**
   - **A) *(Recommended)* Hybrid `O(1)` Model:** Up to `12` lightweight scalar `CrewMemberRecord` slots inside `CompSyndicate` + at most `<= 2` promoted `RelSyndicateContact` lieutenants in `RelationGraph` (keeps 90-year snapshots fast and `O(1)`).
   - **B) Full `KindPerson` NPCs for Every Crew Member:** Instantiate full person entities for all 12 crew slots (richer biographies, higher entity/snapshot bloat).
3. **Q3 — Witness Protection Asset & Family Handling:**
   - **A) *(Recommended)* Forced Tainted Liquidation + Clean Carryover + `G3` Family Choice:** On entering WITSEC, `DirtyProceedsUSD` is forfeited, tainted `KindBusiness` fronts liquidate at `65%` distress into clean escrow, non-tainted bonds/cash follow under new alias, and `RelSpouse`/minor `RelChild` choose Move Together vs Sever Contact cleanly.
   - **B) Total Zero-Asset Reset:** Strip 100% of player net worth on WITSEC entry, leaving only the `18m` government stipend.
4. **Q4 — Bidirectional `v0.17.2` Political Corruption Exposure:**
   - **A) *(Recommended)* Shared Escalation:** Corrupt `CivicOfficeState` campaign kickbacks feed BOTH `v0.17.2` `political_scandal_hearing` (impeachment/purge) AND `v0.17.1` `rico_conspiracy_indictment` when `WiretapEvidence >= 75`, creating true high-stakes political-criminal interplay.
   - **B) Segregated Domains:** Keep political scandals strictly inside `politics.System` (resignation/fine only) without escalating to RICO conspiracy indictments.

---

## Sources

- **UNODC — *Global Study on Homicide 2023* & Open Data Portal:** [https://www.unodc.org/unodc/data-and-analysis/global-study-on-homicide.html](https://www.unodc.org/unodc/data-and-analysis/global-study-on-homicide.html) | [https://dataunodc.un.org/](https://dataunodc.un.org/)
- **UNODC — *Estimating Illicit Financial Flows Resulting from Drug Trafficking and Other Transnational Organized Crimes* (2011):** [https://www.unodc.org/documents/data-and-analysis/Studies/Illicit_financial_flows_2011_web.pdf](https://www.unodc.org/documents/data-and-analysis/Studies/Illicit_financial_flows_2011_web.pdf)
- **Europol — *EU Serious and Organised Crime Threat Assessment (EU-SOCTA)* & *IOCTA*:** [https://www.europol.europa.eu/publications-events/main-reports/eu-serious-and-organised-crime-threat-assessment-eu-socta](https://www.europol.europa.eu/publications-events/main-reports/eu-serious-and-organised-crime-threat-assessment-eu-socta) | [https://www.europol.europa.eu/activities-services/main-reports/internet-organised-crime-threat-assessment-iocta](https://www.europol.europa.eu/activities-services/main-reports/internet-organised-crime-threat-assessment-iocta)
- **FATF — *Professional Money Laundering* (2018):** [https://www.fatf-gafi.org/en/publications/Methodsandtrends/Professional-money-laundering.html](https://www.fatf-gafi.org/en/publications/Methodsandtrends/Professional-money-laundering.html)
- **U.S. Bureau of Justice Statistics (BJS) — *Racketeer Influenced and Corrupt Organizations (RICO) Cases in Federal Courts, 2012–2022*:** [https://bjs.ojp.gov/library/publications/racketeer-influenced-and-corrupt-organizations-rico-cases-federal-courts-2012](https://bjs.ojp.gov/library/publications/racketeer-influenced-and-corrupt-organizations-rico-cases-federal-courts-2012)
- **U.S. Sentencing Commission — *Guidelines Manual §2E1.1 (RICO)* & *§5K1.1 (Substantial Assistance)*:** [https://www.ussc.gov/guidelines/2e11](https://www.ussc.gov/guidelines/2e11) | [https://www.ussc.gov/guidelines/5k11](https://www.ussc.gov/guidelines/5k11)
- **U.S. Marshals Service — *Witness Security Program (WITSEC)*:** [https://www.usmarshals.gov/what-we-do/witness-security](https://www.usmarshals.gov/what-we-do/witness-security) | [https://www.usmarshals.gov/sites/default/files/media/document/2026-Witness-Security.pdf](https://www.usmarshals.gov/sites/default/files/media/document/2026-Witness-Security.pdf)
- **DOJ Office of the Inspector General (OIG) — *BOP Contraband Interdiction & Staff Screening Reports*:** [https://oig.justice.gov/reports](https://oig.justice.gov/reports)
- **Transparency International — *Corruption Perceptions Index (CPI)*:** [https://www.transparency.org](https://www.transparency.org)
- **World Bank — *Worldwide Governance Indicators (WGI)*:** [https://www.worldbank.org/en/publication/worldwide-governance-indicators](https://www.worldbank.org/en/publication/worldwide-governance-indicators)
- **Bayer, P., Hjalmarsson, R., & Pozen, D. (2009) — *Building Criminal Capital behind Bars: Peer Effects in Juvenile Corrections*, *Quarterly Journal of Economics*:** [https://doi.org/10.1162/qjec.2009.124.1.105](https://doi.org/10.1162/qjec.2009.124.1.105)
