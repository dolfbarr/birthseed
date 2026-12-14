# Worldline `v1.4.0` Technical Specification: Business Endgame, Family Office, Living Geopolitics & Diaspora Networks

- **Target Release:** `v1.4.0`
- **Baseline:** Verified against `/home/dolf/Projects/dolfbarr/worldline` (`SimVersion = "1.0.0"`, `internal/sim/engine.go:18`; `SnapshotFormatVersion = 3`, `internal/kernel/snapshot.go:11`).
- **Architectural Invariants:** Acyclic 11-layer package DAG (`kernel` -> `domain/modern` -> `systems/*` [zero cross-system imports] -> `sim` -> `tui`), strict double-entry Stock-Flow Consistency (`Ledger.VerifyConservation()`), 128-bit integer `kernel.MulDiv` arithmetic, deterministic sorted iteration with `kernel.SplitRNG`, two-phase `Plan`/`Execute` commands, `TextRef` language-agnostic state, and locked wealth ceilings (`$1M-$4M` salaried, `$2M-$10M` investor, `$10M-$50M` business, rare `$100M+`, [`ROADMAP.md`](../architecture/ROADMAP.md)).

---

## 1. Verified Current Gaps & Dead Hooks in `v1.0.0`

### 1.1 Post-IPO Corporate Lifecycle Cutoff
- **Hard corporate kill on IPO:** `internal/sim/commands_business_v0202.go:1040-1044` sweeps 100% of `p.BusinessCash` from `KindBusiness` to `CapitalMarketsPoolID` (`"business:ipo_sweep"`). Lines `1125-1147` deactivate every `Payer == p.BusinessID` contract, unlink `PremisesPropertyID`, remove the owner's `RelOwns` edge (`p.RelID`), set `fc.PublicMarketID = mktEnt.ID`, `fc.FundingStage = modern.FundingStagePublic`, and terminate the firm with `bizEnt.Alive = false` (`line 1147`).
- **Simulation skip:** `internal/systems/business/system.go:106` skips `!ent.Alive`; `maybeEnqueueBusinessInterrupts` (`internal/systems/business/system.go:876`) skips `fc.PublicMarketID != 0`.
- **Disconnected IPO stock pricing:** `internal/systems/markets/system.go:275-298` drives quarterly IPO stock earnings solely from a synthetic macro draw `(gdp - 0.025)*0.5 + zEarn*0.055` (`SplitRNG(..., "ipo_earnings")`), ignoring `mc.IssuerBusinessID` fundamentals, margins, R&D, buybacks, or debt.
- **Command & equity cutoffs:** `internal/sim/commands_business_v0202.go:250` (`CmdRecruitCofounder`), `:611` (`CmdAcquireFirm`), and `internal/domain/modern/business_equity.go:496` (`NextFundingRoundSpec`) hard-block `PublicMarketID != 0`. `ComputeOwnerFirmEquityValue` (`internal/domain/modern/business_equity.go:485-492`) returns `0` when public to avoid double-counting `KindMarket` shares.

### 1.2 Missing Business Debt Repayment & `CapTable` Single-Index Limitations
- **Permanent unpayable business debt:** `CmdTakeBusinessDebt` (`internal/sim/commands_business.go:658-774`) and LBO acquisition debt in `CmdAcquireFirm` (`internal/sim/commands_business_v0202.go:762-778`) increment `fc.DebtPrincipal` and add a 60-tick interest-only `kernel.Contract{Kind: "corp_interest", ExpiresAt: ws.Clock.Tick + 60}`. Zero commands or systems ever decrement `fc.DebtPrincipal` or settle principal at maturity: after 60 ticks, `ContractStore.Expire` (`internal/kernel/contracts.go:119`) silently stops interest while `fc.DebtPrincipal` remains permanently frozen, depressing `ComputeFirmEquityValue` (`internal/domain/modern/world_helpers.go:116`) and sustaining debt stress in `internal/systems/household/system.go:768` indefinitely.
- **Legacy single-index `CapTable` bottlenecks:**
  - `syncLegacyInvestorFields` (`internal/domain/modern/business_equity.go:181-211`) collapses all external investors into one `fc.InvestorID = firstInvID` and summed `InvestorEquityBps`/`InvestorPrincipal`/`maxLock`.
  - `NormalizeCapTable` (`:142-177`) and `ApplyDilution` (`:342-363`) track a single `founderIdx` slot (`if founderIdx < 0`) with no voting class, option pool, or treasury share representation.
  - `tickBusinesses` (`internal/systems/business/system.go:142-149`) picks only the first living incoming `RelOwns` edge (`break`) as `ownerID`; co-founder disputes (`:906-907`) inspect only `cofounderIDs[0]`.
  - `distributeBusinessDividend` (`internal/systems/business/system.go:854-863`) routes all non-founder/non-cofounder dividends to `CapitalMarketsPoolID` (`"business:investor_dividend"`), blocking entity-level holders (such as a Family Office or NPC angel).
  - `ComputeExitWaterfall` (`internal/domain/modern/business_equity.go:381-432`) treats all investors pari passu with 1x non-participating preference (no seniority tranches), and `executeBusinessExitCore` / `takeCompanyPublicHandler` (`internal/sim/commands_business_v0202.go:105-114, 1056-1063`) pay only `EquityRoleCofounder` individually.
  - **100% forced dividend sweep & scalar R&D cap:** `internal/systems/business/system.go:451-480` distributes 100% of monthly net profit (`ebitda - actualReinv - taxAmt`) automatically with no retained-earnings lever; `ReinvestLever` (`0..0.50`) drives only a single scalar `fc.Productivity` hard-capped at `2.5` (`:464`).

### 1.3 Estate Tax, Bankruptcy Liquidation, Tax-Loss & Real-Estate Gaps
- **Estate tax omits non-cash assets and multiplies exemptions (`internal/sim/commands_social.go`):**
  - Lines `2276-2374` compute estate tax (`modern.ComputeEstateTaxLocal`, `:2328`) and probate fee (`:2336`) exclusively on liquid cash (`ws.Ledger.Balance(p.FromID, ccy)`), liquidated `RetirementAccounts` (`:2098-2109`), `OffshoreBalanceUSD` on death (`:2136-2154`), and 36-month `TrustKindChildTrust` clawbacks (`:2160-2214`).
  - Step 4 (`:2380-2477`) transfers `KindMarket` equities/ETFs/crypto, `KindItem` sovereign bonds/CDs/collectibles, `KindProperty`, `KindBusiness`, and `AngelInvestments`/`LPFundCommitments` (`:2237-2256`) 100% tax-free and probate-free.
  - Line `2328` applies `EstateExemptionUSDForISO` inside the `for _, ccy := range ccys` loop, granting a separate full exemption per currency held.
  - Living succession (`p.FromAlive == true`) transfers `OffshoreBalanceUSD` (`:2144`) and all cash (`:2281-2283`) with 0% gift/estate tax.
  - On death (`:2011-2051`), non-SBLOC `KindLoan` debts (mortgages, auto loans, credit lines) are silently zeroed (`lc.RemainingPrincipal = 0` at `:2034`, `prop.LoanEntityID = 0` at `:2041`) without settling lenders from estate assets, gifting debt-free properties to heirs; SBLOC (`:2014-2026`) only attempts partial payoff from same-currency cash with no collateral liquidation.
  - NPC parent death (`internal/systems/household/stress_strain.go:533-595`) taxes and distributes only liquid cash, ignoring equities, properties, businesses, offshore balances, bonds, and loans.
- **Bankruptcy omits businesses, offshore, private funds & clawbacks (`internal/domain/modern/bankruptcy.go`):**
  - Lines `429-431` explicitly leave `KindBusiness` outside the liquidation sweep (`default: // Remaining entity kinds (e.g. active firms/businesses) stay outside liquidation sweep`).
  - `pc.OffshoreBalanceUSD`, `pc.AngelInvestments`, and `pc.LPFundCommitments` are completely untouched by `ExecuteDeepBankruptcy`.
  - `pc.RetirementAccounts` lack a statutory exemption cap, and `TrustKindChildTrust` lacks a bankruptcy fraudulent-conveyance lookback.
- **Discarded capital losses:** `SellAsset` (`internal/sim/commands_modern.go:974-989`), `SellProperty` (`internal/sim/commands_housing.go:677-702`), and `settleAngelAndLPFunds` (`internal/systems/accounting/wealth_v0205.go:132, 231, 257`) tax realized gains (`gross > costBasisPortion`) but discard realized losses (`gross < costBasisPortion`) with zero loss carryforward, annual realized P&L tracking, or wash-sale rule.
- **Missing land development, HELOC, and Family Office:** `internal/sim/commands_housing.go:1101-1103` blocks `PropClassLandAgri` from renovation with no ground-up development pipeline; `internal/domain/modern/components.go:1190-1193` defines only `mortgage`, `auto`, `credit_line`, `sbloc` (no `heloc`); `internal/domain/modern/wealth_v0205.go` has no Family Office / GP fund entity.

### 1.4 Unread Geopolitical Hooks & Missing Sovereign Debt/GDP
- **Dead `RelTradePact`:** Defined at `internal/kernel/graph.go:17`, populated from `packs/modern-2026/geography.yaml:265-277` (`usa-deu 0.6`, `usa-jpn 0.7`, `usa-sgp 0.75`) in `internal/sim/bootstrap.go:272-286`, and read by **zero** systems in production code.
- **Unemitted `RelSanctions` / `EventSanctionsImposed` + broken handler:** Defined at `internal/kernel/graph.go:16` and `internal/domain/modern/events.go:8, 43`; read by `internal/systems/macro/system.go:86-88` (`sanctionDrag`) and subscribed by `internal/systems/markets/system.go:38, 73-87`. Zero production systems ever create `RelSanctions` edges or emit `EventSanctionsImposed` (only unit tests do). Furthermore, `markets/system.go:79, 84` builds a colliding modifier ID `"sanction_gdp_" + string(rune('a'+p.ToCountryID%26))` and attributes it to `modern.cause.taylor_rule`. `CountryComponent.SanctionRisk` (`components.go:245`, drifted by `internal/systems/politics/system.go:200, 217`) never spawns bilateral sanctions or freezes assets.
- **Hardcoded trade war:** `internal/systems/macro/shocks.go:206-222` (`pickTradeWarPair`) creates `RelTariffs` only between `USA` and `CHN` (or `countryIDs[0]/[1]`) during `ShockTradeWar`, ignoring coalition shifts and trade blocs.
- **Missing sovereign Debt/GDP:** `CountryComponent` (`internal/domain/modern/components.go:218-296`) lacks `DebtToGDP` and fiscal deficit state; `SovereignBondYield` (`internal/domain/modern/bonds.go:33-51`) prices yields solely from policy rate, stability, inflation, and tenor; `ShockSovereignHaircut` (`internal/systems/macro/shocks.go:122-146`) checks only `stab < 45 && cpi > 0.22`.

### 1.5 Flat Domestic Relocation Friction & Absent Diaspora Mechanics
- **Flat moving cost & incomplete upfront checks:** `EstimateCityMobilityQuote` (`internal/sim/queries_migration.go:206`) charges a flat `0.50 * targetMedianWage` regardless of domestic vs international move or distance. In `relocateHandler.Plan` (`internal/sim/commands_modern.go:2699-2745`): (a) line `2699` applies `FamilyFinancialMultiplier` only when `tCity.CountryID != pc.ResidenceCountryID` (ignored on domestic family moves); (b) line `2717` checks affordability only for `movingCost`, ignoring `leaseCloseNet` (`:2704-2715`) and `exitTaxFromLocal` (`:2702`); (c) `GuaranteedDeltas` (`:2730-2745`) omits lease break fees; (d) `cleanupActorCityRelocationHousingAndJob` (`:4760-4795`) has zero school-transfer cost, stress, or academic adaptation friction for school-age children (`Age 6..17`).
- **Missing domestic distance decay:** `social.System.tickRelationships` (`internal/systems/social/system.go:184-189`) doubles decay only when `opc.ResidenceCountryID != actorPC.ResidenceCountryID` for `RelFriend`/`RelMentor`; relocating domestically to another city (`ResidenceCityID !=`) applies `1.0x` decay. `RelParent`/`RelSibling` (`:201-204`) experience zero cross-border drift or remittance interaction.
- **Absent cross-border remittances & narrow reunification:** `internal/sim/commands_migration.go:16-22` has zero remittance commands. `VisaSpouseFamily` (`:459-524`) checks only `findSponsorSpouseInISO` — zero sponsorship path for abroad `RelParent`, `RelChild`, or `RelSibling`.
- **Missing emigrant child heritage language:** Newborn creation (`internal/systems/social/reproduction_v132.go:431-444`) leaves `LanguageFluencies: nil` and sets `CitizenshipCountryID: actorPC.ResidenceCountryID`; `migration.System.tickLanguages` (`internal/systems/migration/system.go:589-595`) lazily runs `SeedInitialLanguages(citISO, ...)`, seeding only the host language and zero parental heritage languages. Conversely, existing children migrating under age 12 retain birth language at `100.0`, which never decays due to the unconditional `score >= 95.0` guard (`:678`).

---

## 2. Pillar A — Post-IPO Corporate Governance, R&D & Business Endgame

### 2.1 Live Post-IPO Corporate Lifecycle & Multi-Holder `CapTable`
1. **Keep `KindBusiness` Alive Post-IPO (`internal/sim/commands_business_v0202.go:1030-1155`):**
   - Remove `bizEnt.Alive = false` (`line 1147`), removal of `RelOwns` (`line 1138`), and deactivation of operational contracts (`lines 1125-1133`).
   - Instead of sweeping 100% of `BusinessCash` (`:1040-1044`), retain existing `BusinessCash` on `KindBusiness`, plus deposit **Primary IPO Proceeds** (`35%` of total IPO valuation newly issued as primary float from `CapitalMarketsPoolID -> bizEnt.ID`, category `"business:ipo_primary_proceeds"`) directly onto the corporate balance sheet so post-IPO firms begin public life with real treasury liquidity for R&D, debt retirement, and M&A. Founder secondary cash-out (`0..15%` optional via `SecondaryCashoutBps` in `TakeCompanyPublicPayload`) transfers from `CapitalMarketsPoolID -> actor.ID` net of CGT.
   - Maintain `RelOwns` (actor -> `KindBusiness`) as the insider governance link while `ComputeOwnerFirmEquityValue` (`business_equity.go:485-492`) continues returning `0` when `fc.PublicMarketID != 0` so `NetWorthUSD` counts the player's `KindMarket` shares without double-counting.
   - Link `KindMarket` bidirectionally: `MarketComponent.IssuerBusinessID = bizEnt.ID`, `FirmComponent.PublicMarketID = mktEnt.ID`, `MarketComponent.TotalSharesMillis = 100_000_000` (100,000 whole shares = `100,000,000` millis initially; actor's `RelOwns` on `KindMarket` holds `FounderEquityBps / 10_000 * TotalSharesMillis`, public float holds `PublicFloatBps`).
2. **Multi-Holder, Tranche-Aware `CapTable` (`internal/domain/modern/business_equity.go`):**
   - Extend `CapTableEntry` with `VotingMult int` (default `1`; optional dual-class `10` for Founder Class B shares chosen at IPO with a `-8%` governance multiple discount on IPO pricing), `SeniorityTier int` (`0` = Common, `1` = Seed, `2` = Series A, `3` = Series B/C; higher tier pays first in `ComputeExitWaterfall`), and `HolderKind string` (`"person" | "family_office" | "pool"`).
   - Remove reliance on `fc.InvestorID` single-index fallback; `distributeBusinessDividend` (`internal/systems/business/system.go:835-872`) iterates deterministically over sorted `CapTable` entries:
     - Private firm: pays each `HolderID` directly (`KindPerson` or `KindFamilyOffice`), routing `HolderID == 0` / institutional pool entries to `CapitalMarketsPoolID`.
     - Public firm: pays **quarterly** dividends from `bizEnt.ID` to all `KindMarket` shareholders (pro-rata by `OwnedMillis / TotalSharesMillis`, routing public float portion to `CapitalMarketsPoolID`, category `"business:public_dividend"`), bypassing `markets.System`'s synthetic dividend minting for `mc.IsCompanyListing` so 100% of public IPO dividends are SFC-funded from actual `KindBusiness` cash.

### 2.2 Board Seats, Executive Chair / CEO Separation & Proxy Governance
- **Board Composition (`BoardSize = 5` private Series A+, `7` post-IPO):**
  - Seats allocated deterministically from voting share (`VotingWeight = EquityBps * VotingMult`):
    - `FounderSeats`: `clamp(round(FounderVotingShare * BoardSize), 1 if FounderEquityBps >= 500 else 0, BoardSize - 2)` (at least 2 independent seats required post-IPO).
    - `InvestorActivistSeats`: seats held by VC/PE/activist float (`BoardSize - FounderSeats - IndependentSeats`).
  - **Executive Role Separation (`FirmComponent.ExecutiveRole`):**
    - `ExecRoleFounderCEO = "founder_ceo"` (default pre-IPO; costs founder `22` BW if `Headcount >= 25` or `15` BW if smaller; full strategic control; `+6%` execution speed if founder `Education >= 75`, `-8%` operational drag if `Headcount > 120` and founder lacks `Management` rung experience or MBA).
    - `ExecRoleExecChair = "exec_chair"` (hires external professional CEO at `3.2x` city median wage + `0.25%` annual equity grant dilution; reduces founder BW to `8`; removes scale-ceiling drag above `Headcount > 120`; keeps player control over capital allocation, M&A, R&D vectors, and dividends).
    - `ExecRoleNonExecChair = "non_exec_chair"` (`3` BW; quarterly board vote only; player can approve/veto M&A, dividends, and CEO replacement, cannot micro-manage pricing/marketing levers).
    - `ExecRoleOusted = "ousted"` (triggered when `BoardPressure >= 85` AND `FounderVotingBps < 5000` via an interactive `board_proxy_fight` interrupt; player loses control over levers/dividends until reacquiring `> 5000` voting bps or winning a subsequent activist proxy contest).
  - Command: `CmdSetCorporateGovernance` (`{business_id, executive_role, dividend_payout_bps, rd_alloc_bps}`).

### 2.3 Capital Allocation: Retained Earnings, Dividends, Buybacks & Secondary Offerings
- **Retained Earnings vs Dividend Payout Lever (Pre- and Post-IPO):**
  - Replace hardcoded 100% net-profit distribution (`internal/systems/business/system.go:467-478`) with `fc.DividendPayoutBps` (`0..8000` bps, default `5000` private, `2500` post-IPO; `0` allowed for growth compounding).
  - Retained cash stays in `ws.Ledger.Balance(bizEnt.ID, fc.Currency)` to fund R&D, debt paydown, buybacks, and M&A. Cash exceeding `36 * MonthlyOpEx` increases `BoardPressure` by `+2.0/quarter` (activist demand for buybacks/dividends).
- **Share Buybacks (`CmdCorporateBuyback`):**
  - Prereq: `fc.PublicMarketID != 0`, `fc.ExecutiveRole != ExecRoleOusted`, `bizCash >= buybackAmt + 3 * MonthlyOpEx`, cooldown 3 ticks, max `10%` of public float per quarter.
  - Math: `sharesRetiredMillis = MulDiv(buybackAmt, 1000, mc.Price)` (capped at `publicFloatMillis = TotalSharesMillis - insiderOwnedMillis`).
  - SFC flow: `bizEnt.ID -> CapitalMarketsPoolID` (`buybackAmt`, `"business:share_buyback"`).
  - State: `mc.TotalSharesMillis -= sharesRetiredMillis`; `fc.CapTable` insider `EquityBps` increases mechanically (`insiderMillis * 10000 / newTotalSharesMillis`); market price receives immediate buyback depth impact (`+min(0.06, 0.35 * buybackFrac)`).
- **Secondary Equity Offering (`CmdSecondaryOffering`):**
  - Prereq: `fc.PublicMarketID != 0`, `fc.ExecutiveRole != ExecRoleOusted`, cooldown 12 ticks, `issuanceBps` in `500..2500` (`5%..25%` new shares).
  - Issue price = `MulDiv(mc.Price, 9400, 10000)` (`6%` underwriting/placement discount; `2%` fee stays in `CapitalMarketsPoolID`, `94%` net proceeds flow `CapitalMarketsPoolID -> bizEnt.ID`, `"business:secondary_offering"`).
  - State: `mc.TotalSharesMillis += newSharesMillis`; `ApplyDilution` updates insider `EquityBps`; `mc.Price` adjusts toward issue price (`-4%..-6%`).

### 2.4 Fundamental-Linked Post-IPO Equity Pricing (`internal/systems/markets/system.go`)
- Replace synthetic `ipo_earnings` random walk (`markets/system.go:275-298`) when `mc.IsCompanyListing && mc.IssuerBusinessID != 0`:
  - Read `FirmComponent` on `ws.Entities.Get(mc.IssuerBusinessID)` (zero cross-system import; both `markets` and `business` depend only on `domain/modern` and `kernel`).
  - Compute trailing 4-quarter annualized EBITDA (`fc.Trailing12mEBITDA`), net debt (`fc.DebtPrincipal - bizCash`), active R&D moat multiple add-on (`+0.5x..+3.0x`), and sector base EV/EBITDA multiple (`6x..14x`, modulated by country real rates `PolicyRate - Inflation`).
  - Fundamental fair equity value: `fairEV = max(0, Trailing12mEBITDA * targetMult) - NetDebt`, `fairPrice = MulDiv(fairEV, 1000, mc.TotalSharesMillis)` (floor `100` minor units).
  - Monthly price step blends macro/sector factor beta (`70%`) with deterministic mean-reversion (`30%` per quarter) toward `fairPrice`, plus quarterly earnings surprise (`(ActualQtrEBITDA - ExpectedQtrEBITDA) / max(Expected, 1)` stored in `mc.LastEarningsSurpriseBps`).

### 2.5 R&D Pipeline, Product Lines & Post-IPO M&A
- **R&D Investment Vectors (`FirmComponent.RDPrograms []RDProgram`):**
  - Replace the scalar `Productivity <= 2.5` ceiling with up to 3 concurrent `ProductLine` / R&D tracks (`CmdLaunchRDProgram`):
    1. `rd_efficiency` (Process Automation): 12m duration, cost `4x` monthly payroll, permanently reduces unit OpEx by `-6%` (stacks up to `-24%`).
    2. `rd_adjacent_sku` (Adjacent Product Line): 18m duration, cost `6x` monthly payroll, increases addressable `MarketShare` cap by `+0.08` and base revenue multiplier `+12%` (decays `-1.5%/yr` after 60m unless refreshed).
    3. `rd_breakthrough_ip` (Patented Breakthrough / Platform): 24m duration, cost `12x` monthly payroll, requires `Headcount >= 20` and `RDAllocBps >= 800`; logistic completion odds (`base 55%` + `+15%` techwave alignment + `+10%` founder/CEO `Education >= 80`). On success: grants `PatentMoat` (`+25%` pricing power & `+2.0x` EV/EBITDA multiple for 60m, blocks `price_war` rival reaction).
  - Monthly R&D funding (`RDAllocBps`, `0..2500` bps of gross revenue) transfers `bizEnt.ID -> cc.HouseholdPoolID` (`"business:rd_spend"`).
- **Post-IPO M&A (`CmdAcquireFirm` extension in `internal/sim/commands_business_v0202.go`):**
  - Remove the `PublicMarketID != 0` block (`:611`). Add `FundingMix`: `"cash" | "debt" | "stock_swap"` (`StockConsiderationBps` `0..10000` for public acquirers).
  - Stock-swap mints `newShares = MulDiv(stockConsideration, 1000, mc.Price)` into `mc.TotalSharesMillis` (diluting founder bps, zero cash outflow for the stock portion; cash portion transfers `bizEnt.ID -> CapitalMarketsPoolID`).
  - Integration drag: `fc.IntegrationDragUntilTick = Tick + 12` (`-10%` EBITDA for 12m), followed by realized synergy (`+15%` revenue scale & `+0.05` `MarketShare`).

### 2.6 Explicit Business Debt Tranches, Payoff & Refinancing
- Replace opaque scalar `DebtPrincipal` with structured `FirmComponent.DebtTranches []CorpDebtTranche` (keeping `fc.DebtPrincipal` synchronized as the exact sum of active tranches for backward compatibility):
  - `CorpDebtTranche`: `{ID, Kind ("term_loan"|"senior_notes"|"lbo_facility"), Principal, OriginalPrincipal, AnnualRate, ContractID, IssuedTick, MaturityTick, Amortizing bool}`.
  - **Maturity Settlement (`internal/systems/business/system.go`):** When `ws.Clock.Tick >= tr.MaturityTick` and `tr.Principal > 0`:
    - Attempt automatic cash payoff (`bizEnt.ID -> cc.HouseholdPoolID` or `CapitalMarketsPoolID`, `"business:debt_maturity_payoff"`).
    - If insufficient cash and `EBITDA > 0` and `Debt/AnnualEBITDA <= 4.5`: auto-rollover (refinance) at live `PolicyRate + CorpSpread(Debt/EBITDA) + MacroCreditSpread` + `150 bps` rollover fee.
    - Otherwise: corporate debt distress (`DistressStreak += 2`, `BoardPressure += 20`, enqueues `corp_debt_restructuring` interrupt: inject owner cash, debt-for-equity swap diluting founder `35%`, or Chapter 7 corporate liquidation).
- **New Commands:**
  - `CmdRepayBusinessDebt` (`{business_id, tranche_id, amount, source: "business_cash"|"owner_injection"}`): pays principal directly (`bizEnt.ID` or `actor.ID` -> tranche lender, `"business:debt_repay"`), recomputes monthly `corp_interest` contract amount (or cancels contract if tranche hits `0`), decrements `fc.DebtPrincipal`.
  - `CmdRefinanceBusinessDebt` (`{business_id, tranche_id, new_term_months}`): 12m cooldown, `125 bps` fee, recalculates `AnnualRate` and contract payment.

---

## 3. Pillar B — Family Office, External Capital (`2/20`), Land Development & Tax-Aware Wealth

### 3.1 Multi-Asset Family Office Entity & `2/20` External LP Capital
- **Entity & Component Architecture:**
  - Add `KindFamilyOffice EntityKind = "family_office"` (`internal/kernel/types.go:55`) and `CompFamilyOffice = "modern:family_office"` (`internal/domain/modern/components.go`).
  - Linked to founder via `kernel.RelOwns` (`actor.ID -> foEnt.ID`). Has its own double-entry `ResourceLedger` balances and can hold `RelOwns` edges to `KindMarket`, `KindProperty`, `KindBusiness` (via `CapTable`), and `KindItem` (bonds/CDs).
  - **Unlock & Tiering (`CmdEstablishFamilyOffice`):**
    - **Single-Family Office (SFO):** Requires `NetWorthUSD >= $10,000,000` (`1_000_000_000` minor USD) and initial GP capitalization `>= $2,000,000` (`actor.ID -> foEnt.ID`, `"fo:gp_seed"`). Setup legal fee: `$150,000` (`actor.ID -> cc.HouseholdPoolID`). Operating overhead contract: `$25,000/mo` base (`foEnt.ID -> cc.HouseholdPoolID`, `"fo:opex"` — CIO/compliance/tax staff; scales by `+15 bps/yr` of total AUM).
    - **Multi-Family Office / GP Fund (`MFO` upgrade via `CmdRaiseFOLPCapital`):** Unlocks after 24m SFO track record with positive realized/unrealized IRR (`>= 6%` annualized) OR `Reputation >= 70` + `>= 2` `RelInvestor` contacts.
  - **External LP Fundraising & `2/20` Waterfall (`internal/systems/accounting/family_office_v140.go`):**
    - `CmdRaiseFOLPCapital` (`{fo_id, target_lp_usd, strategy: "multi_asset"|"growth_vc"|"real_estate_dev"}`): deterministic fundraising cap `maxRaise = min(5 * GPCapitalUSD, $250M * reputationFactor * macroLiquidityFactor)` (`0.35x` during `ShockCreditCrisis`), 24m fundraising cooldown.
    - SFC inflow: `CapitalMarketsPoolID -> foEnt.ID` (`"fo:lp_subscription"`), incrementing `fo.ExternalLPCommitted`, `fo.ExternalLPCapital`, and `fo.HighWaterMark = fo.ExternalLPCapital`.
    - **Quarterly `2%` Management Fee:** `mgmtFee = MulDiv(fo.ExternalLPCapital, 50, 10_000)` (`50 bps/quarter` = `200 bps/yr`), deducted from `fo.ExternalLPNAV` and transferred `foEnt.ID -> actor.ID` (or retained in GP fee account, taxed as ordinary income via `ComputeIncomeTaxSplit`, `"fo:mgmt_fee"`).
    - **Annual `20%` Carried Interest (European Waterfall with `8%` Hurdle & High-Water Mark):**
      - Track exact `fo.ExternalLPNAV` (LP pro-rata share of FO cash + mark-to-market securities + properties + business stakes - FO liabilities).
      - Hurdle threshold = `MulDiv(fo.HighWaterMark, 10_800, 10_000)` (8% annual preferred return).
      - If `fo.ExternalLPNAV > hurdleThreshold`: `excessGain = fo.ExternalLPNAV - hurdleThreshold`, `carry = MulDiv(excessGain, 2_000, 10_000)` (20%), payable in cash from `foEnt.ID -> actor.ID` (if liquid cash >= carry, else accrued as `fo.AccruedCarry` paid on asset realization), taxed as capital gains (long-term rate), updating `fo.HighWaterMark = fo.ExternalLPNAV - carry`.
    - **LP Redemption & Clawback Protection:** After 36m lockup, if 12m trailing return `< -10%` or `ComplianceRisk >= 50`, LPs redeem `25%` of `ExternalLPNAV` per quarter (`foEnt.ID -> CapitalMarketsPoolID`, `"fo:lp_redemption"`), triggering orderly liquidation if cash is short.
    - **Balance-Ceiling Guardrail:** Operating overhead (`$300K/yr` floor), strict `5x` GP-to-LP leverage cap, `8%` hurdle, and LP redemptions during drawdowns ensure typical business/FO lifecycles land in `$10M-$50M` and elite multi-cycle runs hit `$100M+` without runaway exponential inflation.
  - Commands: `CmdEstablishFamilyOffice`, `CmdFundFamilyOffice` (GP deposit/withdrawal), `CmdRaiseFOLPCapital`, `CmdFOAllocate` (execute market/bond/property/business trades on behalf of `foEnt.ID` using existing valuation & SFC paths).

### 3.2 Real-Estate Ground-Up Land Development & HELOC
- **Ground-Up Land Development (`internal/domain/modern/housing_credit.go`, `internal/systems/housing/system.go`, `internal/sim/commands_housing.go`):**
  - Command: `CmdStartLandDevelopment` (`{property_id, target_class, target_tier, use_construction_loan bool}`).
  - Eligible on owned, unencumbered (or loan-refinanced) `PropClassLandAgri` (`land_small_plot` -> `residential`/`multifamily_4plex`/`commercial_retail`; `land_cropland`/`land_timberland` -> `multifamily_midrise`/`commercial_office`/`commercial_warehouse`).
  - **Phased Construction State (`PropertyComponent.Development *LandDevState`):**
    - `Phase 1 (Permitting, 3..6m)`: `10%` of hard budget (`PermitFee -> cc.TreasuryID`), zoning approval odds boosted by existing `RezonedBonusBps` (`housing/system.go:623-654`).
    - `Phase 2 (Construction, 12..24m)`: monthly milestone draw (`HardBudget / BuildMonths`, transfers `actor.ID` or `foEnt.ID` -> `cc.HouseholdPoolID`, `"property:construction_draw"`). Construction inflation overrun risk: if `cc.Inflation > 0.06` or `ShockEnergy` active, `20%` chance per half-year of `+12%` budget overrun (`dev_overrun` interrupt: fund overrun, pause 6m, or sell unfinished shell at 70% basis).
    - **Optional Construction Loan:** Up to `65% LTC` (`LoanKindConstruction = "construction"`, `PolicyRate + 3.5% + MacroCreditSpread`, interest-only draws from `cc.HouseholdPoolID`, auto-converts to permanent 20y mortgage or repays on completion).
    - **Phase 3 (Completion):** Converts `prop.PropertyClass = dev.TargetClass`, `prop.PropertyTier = dev.TargetTier`, `prop.PurchasePrice += dev.TotalSpend`, `prop.MarketValueBasis = MulDiv(landBasis + hardSpend, targetDevMarginBps, 10_000)` (`118%..132%` development yield spread calibrated to NAHB/CBRE developer margins, reduced in oversupplied/recession regimes), `prop.Condition = 100.0`, `prop.Development = nil`, `prop.VacantMonths = 2` (lease-up).
- **Home Equity Line of Credit (`LoanKindHELOC = "heloc"`):**
  - Add `LoanKindHELOC = "heloc"` to `internal/domain/modern/components.go:1190-1194` and `LoanComponent.LienRank int` (`1` = senior mortgage, `2` = HELOC).
  - Commands: `CmdDrawHELOC` (`{property_id, amount}`), `CmdRepayHELOC` (`{loan_id, amount}`).
  - **Underwriting:** Actor `Age >= 18`, `CreditScore >= 660`, not bankrupt/incarcerated, property `Condition >= 60`, not `PropClassLandAgri` / under active development.
  - **CLTV Cap:** Combined Loan-to-Value `(SeniorMortgageRemaining + HELOCRemaining + Draw) / prop.CurrentValue <= 0.80` (`0.85` for `IsPrimary` with `CreditScore >= 720`). Limit recalculated monthly in `accounting.System`.
  - **Pricing & Servicing:** Variable APR `PolicyRate + 0.0225 + CreditScoreRateSpread(cs) + macroCreditSpread`, monthly reset. 120-month draw period (interest-only min payment, `PrioritySecuredDebt`), then 120-month amortizing repayment. If property value drops and `CLTV > 0.90`, HELOC draw privileges freeze (`lc.CreditLimit = lc.RemainingPrincipal`).
  - **Sale & Foreclosure Linkage:** `SellProperty` (`internal/sim/commands_housing.go:640-818`) MUST pay off BOTH senior mortgage (`prop.LoanEntityID`) AND any second-lien HELOC (`lc.CollateralEntityID == propID`) out of gross sale proceeds before computing net cash to seller.

### 3.3 Realized vs Unrealized P&L & Tax-Loss Harvesting (TLH)
- **State (`PersonComponent.TaxLedger *CapitalTaxLedger` and `FamilyOfficeComponent.TaxLedger`):**
  - `TaxYear int`, `YTDRealizedGain map[kernel.ResourceID]kernel.Amount`, `YTDRealizedLoss map[kernel.ResourceID]kernel.Amount`, `LossCarryforward map[kernel.ResourceID]kernel.Amount`, `WashSaleLocks map[kernel.EntityID]kernel.Tick` (maps `MarketID -> LastLossSaleTick`).
  - **Realized Loss Booking (all realization paths):**
    - `SellAsset` (`commands_modern.go:974-989`), `SellProperty` (`commands_housing.go:677-702`), `ExitBusiness` (`commands_business.go:839-846`), `settleAngelAndLPFunds` (`wealth_v0205.go:132, 231, 257`):
      - If `gross < costBasisPortion`: `loss = costBasisPortion - gross`; credit `TaxLedger.YTDRealizedLoss[ccy] += loss` and set `WashSaleLocks[marketID] = ws.Clock.Tick`.
      - If `gross > costBasisPortion`: `gain = gross - costBasisPortion`; offset sequentially against `YTDRealizedLoss[ccy]` then `LossCarryforward[ccy]` before computing `ComputeCapitalGainsTaxSplitWithHolding(netTaxableGain)`.
  - **Wash-Sale Enforcement (`BuyAsset`, `commands_modern.go:858-885`):**
    - If buying `MarketID` within `ws.Clock.Tick <= WashSaleLocks[MarketID] + 1` (30-day window = 1 monthly tick) after a loss sale: disallow `min(buyCost, recentLoss)` from `YTDRealizedLoss`, shift that disallowed amount into `rel.Meta["cost_basis"]` of the newly purchased lot, and record a wash-sale notice in Chronicle.
  - **Annual Tax-Year Rollover (`accounting.System`, month == 12):**
    - Net unused `YTDRealizedLoss[ccy]` rolls into `LossCarryforward[ccy]`. In jurisdictions permitting ordinary-income capital loss offset (e.g., `USA` up to `$3,000` real USD equiv/yr), deduct up to cap against annual income tax bill.
  - **Dedicated Command (`CmdHarvestTaxLoss`):**
    - Payload: `{market_id, millis, swap_target_market_id (optional)}`.
    - Validates `currentValue < costBasisPortion` (strictly underwater) and `swap_target_market_id != market_id` (prevents wash-sale while rotating into a correlated peer ETF/sector in a single atomic SFC transaction).
  - **Query Projection (`EquityRow` & `MarketsView`):** Add `CostBasisLocal`, `UnrealizedPnLLocal`, `UnrealizedPnLPct`, `YTDRealizedPnLLocal`, `LossCarryforwardLocal`, `WashSaleLockedUntilTick`.

### 3.4 Complete SFC-Conserved Estate & Bankruptcy Liquidation Waterfalls
1. **Unified Estate Settlement Engine (`internal/domain/modern/estate_waterfall_v140.go`, invoked by BOTH `CmdPassToHeir` in `commands_social.go` AND NPC parent death in `household/stress_strain.go:533-595`):**
   - **Step 1 — Gross Estate Valuation (All Asset Classes, Single USD Aggregation):**
     - Sum FMV across: (1) multi-currency liquid cash, (2) `KindMarket` positions (`MulDiv(Price, Millis, 1000)`), (3) `KindItem` bonds/CDs/collectibles, (4) `KindProperty` FMV pro-rata `(10000 - CoOwnerShareBps)/10000`, (5) private `KindBusiness` owner equity (`ComputeOwnerFirmEquityValue`), (6) `KindFamilyOffice` GP equity + accrued carry, (7) `RetirementAccounts`, (8) `OffshoreBalanceUSD`, (9) `AngelInvestments` & `LPFundCommitments` current NAV, (10) `TrustKindChildTrust` transfers within 36-month clawback window.
   - **Step 2 — Mandatory Creditor Settlement Waterfall (Death Only):**
     - Collect all active `KindLoan` debts (`SBLOC`, `HELOC`, `Mortgage`, `Construction`, `Auto`, `CreditLine`) and contract arrears.
     - **Heir Mortgage Assumption Option:** If `HeirAge >= 18` and property `CLTV <= 0.85` and heir has qualifying income (or liquid estate cash >= 12m payments), senior mortgage + HELOC may transfer (`RelOwes` + `Contract.Payer = destOwnerID`) rather than force-liquidating the home; the assumed principal is deducted cleanly from Gross Estate -> Net Taxable Estate.
     - **Otherwise, Mandatory SFC Payoff Cascade:**
       1. Liquid cash in loan currency (then AutoFX from other currencies).
       2. Collateral liquidation: mortgaged/HELOC property sold to `cc.HouseholdPoolID` at `92%` FMV (`"estate:collateral_liquidation"`); SBLOC securities sold to `CapitalMarketsPoolID` (`"estate:sbloc_liquidation"`).
       3. Unsecured deficiency cascade (ascending friction): `CDs/Bonds` -> `Equities/ETFs` -> `Collectibles` -> `Offshore sweep` -> `Non-primary properties (92%)` -> `Angel/LP secondary (75% NAV)` -> `Private business equity (80% FMV)` -> `FO GP equity`.
       4. Only if all estate assets reach `0` is any residual deficiency written off (limited liability). Eliminates the `commands_social.go:2034` debt-free mansion exploit.
   - **Step 3 — Unified Statutory Exemption & Living Gift Tax:**
     - Compute `NetTaxableEstateUSD = max(0, GrossEstateUSD - TotalDebtsSettledOrAssumedUSD - CharityBequestUSD)`.
     - Apply `EstateExemptionUSDForISO(iso3)` **once** (minus `pc.LifetimeGiftUsedUSD`) — eliminating the per-currency exemption loop bug at `commands_social.go:2328`.
     - **Living Transfers (`p.FromAlive == true`):** Transfers above annual gift exclusion (`$18,000` real USD equiv) draw down `LifetimeGiftUsedUSD`; excess over lifetime exemption pays statutory gift/estate tax (`p.InheritanceTaxRate`) to `p.TreasuryID`.
     - **Tax Liquidity Waterfall:** If estate liquid cash `< EstateTax + ProbateFee`, automatically liquidate estate assets in the same ascending-friction cascade (`CDs/Bonds -> Equities -> Collectibles -> Offshore -> Non-primary RE -> LP/Angel -> Primary RE / Business`) to `CapitalMarketsPoolID` / `HouseholdPoolID`, paying `TreasuryID` and `HHPoolID` with exact conservation before transferring remaining assets (`RelOwns`) to heirs.
2. **Complete Deep Bankruptcy Liquidation (`internal/domain/modern/bankruptcy.go:176-638`):**
   - Extend `ExecuteDeepBankruptcy` asset sweep (after cash, equities, bonds, collectibles, non-exempt property) with 5 missing classes:
     1. **`OffshoreBalanceUSD`:** Full sweep `CapitalMarketsPoolID` -> debtor -> creditors (`"bankruptcy:offshore_repatriation"`).
     2. **`TrustKindChildTrust` (24m lookback):** Fraudulent-conveyance clawback from `EscrowEntityID` -> debtor -> creditors.
     3. **`RetirementAccounts` Cap:** Protect up to `RetirementExemptionUSDForISO(iso)` (`$1,500,000` real USD in USA, scaled by `GDPPerCapita` elsewhere); sweep excess to creditors.
     4. **`AngelInvestments` & `LPFundCommitments`:** Trustee secondary liquidation at `65%` NAV paid by `CapitalMarketsPoolID -> debtor -> creditors`, marking positions `PrivateWealthStatusLiquidated` and halting future capital calls.
     5. **`KindBusiness` & `KindFamilyOffice` Equity:** Replace the `bankruptcy.go:429-431` skip. For every player-owned private `KindBusiness` (with positive `ComputeOwnerFirmEquityValue`), execute distressed trustee buyout at `70%` owner equity value (`CapitalMarketsPoolID -> debtor -> creditors`, `"bankruptcy:business_liquidation"`), remove `RelOwns`, set `fc.PlayerOwned = false` (firm continues as AI firm or closes if distressed). For `KindFamilyOffice`, return `ExternalLPNAV` to `CapitalMarketsPoolID` and sweep residual GP equity to creditors.

---

## 4. Pillar C — Living Geopolitics & Macro Shocks

### 4.1 Bilateral Sanctions State Machine (`internal/systems/macro/geopolitics.go`)
- Runs inside `macro.System.Tick` (Phase `PhaseMacro`, deterministic sorted country pair iteration using `SplitRNG(ws.Seed, "geopolitics", pairHash, ws.Clock.Tick)`).
- **Dynamic Imposition & Escalation:**
  - Evaluates all `(sanctionerID, targetID)` pairs quarterly (`ws.Clock.IsQuarterBoundary`):
  - Eligible sanctioners: Tier-1/major bloc economies (`USA`, `DEU`, `GBR`, `JPN`, `SGP`, `FRA`, `CAN`, `AUS`) with `RulingCoalition != CoalitionStateCap` and `Stability >= 55`.
  - Monthly trigger probability on target `j` when `j.SanctionRisk >= 0.45` (driven by `politics.System`: `CoalitionStateCap`, low `Stability < 50`, or `ShockConflict` / geopolitical flashpoint):
    - `pQuarterly = clamp((j.SanctionRisk - 0.40) * 0.35 + (55 - j.Stability) * 0.004, 0.02, 0.35)`.
  - Creates or escalates `kernel.Relation{From: sanctionerID, To: targetID, Kind: kernel.RelSanctions, Strength: tierStrength, ExpiresAt: Tick + 36}`:
    - **Tier 1 (`Strength = 0.30`):** Targeted export/tech sanctions (`-0.9%` GDP drag, `+1.5%` sovereign yield spread, blocks `tech`/`defense` MNC subsidiaries).
    - **Tier 2 (`Strength = 0.60`):** Financial / SWIFT restrictions (triggers cross-border asset freezes, `+4.0%` remittance surcharge, `-1.8%` GDP drag).
    - **Tier 3 (`Strength = 0.90`):** Comprehensive embargo (freezes all cross-border assets/dividends, hard-blocks remittances and visas, `-2.7%` GDP drag).
  - Emits `modern.EventSanctionsImposed` (`SanctionsImposedPayload{FromCountryID, ToCountryID, Severity}`) and records Chronicle (`"modern.chron.sanctions_imposed"`).
  - **De-escalation & Lifting:** When `target.SanctionRisk < 0.30` and `target.Stability >= 60` (e.g., after election shifts to `CoalitionProMarket`/`CoalitionCentrist`), sanctions step down one tier at renewal or expire, emitting new `modern.EventSanctionsLifted`.
- **Fix `markets.System.onSanctions` (`internal/systems/markets/system.go:73-87`):**
  - Replace colliding `string(rune('a'+p.ToCountryID%26))` with `fmt.Sprintf("sanction_gdp_%d_%d", p.FromCountryID, p.ToCountryID)`.
  - Replace `modern.cause.taylor_rule` with `modern.cause.sanctions`.
  - Apply one-time valuation shock (`-8% * p.Severity`) to `KindMarket` equities domiciled in `p.ToCountryID`.

### 4.2 Cross-Border Asset Freezes, Sanctions Escrow & Unfreezing
- **Freeze Trigger (Event-Driven + Quarterly Audit):**
  - When a Tier 2+ `RelSanctions` (`Strength >= 0.50`) exists from `SanctionerID` -> `TargetID`:
    - Any actor whose `CitizenshipCountryID == TargetID` (without dual citizenship in `SanctionerID` or a shared mobility bloc) OR `ResidenceCountryID == TargetID` has assets domiciled in `SanctionerID` frozen:
      - `KindMarket` `RelOwns` edge: `edge.Meta["frozen_by"] = float64(SanctionerID)`.
      - `KindProperty`: `prop.FrozenByCountryID = SanctionerID`.
      - `KindItem` (Bond/CD): `bc.FrozenByCountryID = SanctionerID` / `dc.FrozenByCountryID = SanctionerID`.
      - `KindBusiness` (subsidiary in `SanctionerID`): `fc.FrozenByCountryID = SanctionerID`.
      - `OffshoreBalanceUSD`: if actor's primary country is sanctioned by Tier-2+ western bloc (`USA`/`DEU`/`CHE`), freeze `pc.FrozenOffshoreUSD = pc.OffshoreBalanceUSD` (proportionally if partial).
    - Symmetrically, actors domiciled in `SanctionerID` holding assets inside `TargetID` suffer retaliatory counter-freezes (`CapitalControl` lock).
- **Strict SFC Escrow Accounting While Frozen:**
  - `CmdSellAsset`, `CmdSellProperty`, `CmdWithdrawOffshore`, `CmdRedeemCD`, `CmdExitBusiness` reject frozen assets with `ActionBlockedError{Status: ActionStatusBlocked, Detail: "sanctions_asset_frozen"}`.
  - Dividends (`markets.System`), bond coupons (`accounting.System`), and rental net inflows (`housing.System`) generated by frozen assets DO NOT vanish and DO NOT credit the owner's spendable balance; instead they transfer into `CapitalMarketsPoolID` (or country `TreasuryID` escrow) with category `"sanctions:escrow_accrual"` and increment `FrozenAccruedMinor` on the corresponding component/edge (or `PersonComponent.FrozenEscrowByCcy[ccy]`).
- **Unfreeze Paths:**
  1. **Automatic:** On `EventSanctionsLifted`, clear `FrozenByCountryID`, reset `edge.Meta["frozen_by"] = 0`, and release `FrozenEscrowByCcy[ccy]` from `CapitalMarketsPoolID -> actor.ID` (`"sanctions:escrow_release"`).
  2. **Legal License Petition (`CmdApplySanctionsLicense`):** Available when actor holds secondary non-sanctioned citizenship/PR or relocates out of `TargetID` for `>= 12m`; fee `$25,000` real USD equiv (`actor.ID -> cc.HouseholdPoolID`, `"legal:sanctions_license"`), 12m cooldown, logistic odds (`45%` base + `+20%` legal retainer item + `+15%` non-sanctioned residency - `ComplianceRisk*0.5%`). Success unfreezes assets and releases escrow.

### 4.3 Living Trade-Bloc & Tariff Shifts (Activating `RelTradePact` & `RelTariffs`)
- **Activating `RelTradePact` Across 3 Systems (Zero Cross-System Imports):**
  - `internal/systems/macro/system.go:85-115`: Read `ws.Graph.Incoming(cid, kernel.RelTradePact)` + `Outgoing` (symmetric edges): compute `tradeBoost = min(0.012, sum(edge.Strength) * 0.0035)`; add `+tradeBoost` to `nextGDP` and `-tradeBoost * 0.40` to `nextCPI` (import disinflation).
  - `internal/systems/business/system.go`: For `FirmComponent` in `countryID` with active `RelTradePact` partners (especially MNCs with `MNCGroupID != ""` spanning pact members), apply `+0.04..+0.10` revenue multiplier; if `RelTariffs` exists against key partners, apply `-0.05..-0.14` margin/export drag on `industrial`, `tech`, and `consumer` archetypes.
  - `internal/systems/markets/system.go`: Apply quarterly export-sector earnings tilt (`+1.2% * tradeBoost` / `-1.8% * tariffDrag`) on `tech`, `industrial`, `energy`, and `consumer` markets.
- **Dynamic Coalition-Driven Tariff & Pact Shifts (`internal/systems/macro/geopolitics.go`):**
  - Replace hardcoded `USA-CHN` `pickTradeWarPair` (`internal/systems/macro/shocks.go:206-222`) with dynamic election-reactive diplomacy:
    - When `CoalitionPopulist` or `CoalitionStateCap` rules a country, quarterly roll (`10%`) can degrade an existing `RelTradePact` (`Strength -= 0.25`, removing at `<= 0`) or impose bilateral `RelTariffs` (`Strength 0.15..0.40`, `ExpiresAt: Tick + 48`) against a top trade partner.
    - When two countries both hold `CoalitionProMarket` or `CoalitionCentrist` with `Stability >= 65` and no sanctions, quarterly roll (`8%`) negotiates a new `RelTradePact` (`Strength = 0.55`, symmetric), emitting Chronicle `"modern.chron.trade_pact_signed"`.

### 4.4 Sovereign Debt/GDP Dynamics, Bond Yields & Default Risk
- **Data Model (`CountryComponent` in `internal/domain/modern/components.go:218-296`):**
  - Add `DebtToGDP float64` (`json:"debt_to_gdp,omitempty"`), `FiscalDeficitPct float64` (`json:"fiscal_deficit_pct,omitempty"`), `ForeignDebtShare float64` (`json:"foreign_debt_share,omitempty"`), `SovereignRating string` (`json:"sovereign_rating,omitempty"`).
  - Empirical 2026 baselines (`DefaultSovereignFiscalForISO(iso3)` in `internal/domain/modern/bonds.go` for core 6 + 180 SimLOD countries): `USA` (`1.24`, `0.00` FX-debt), `DEU` (`0.63`, `0.00`), `JPN` (`2.45`, `0.00`), `SGP` (`0.95` net-adjusted fiscal anchor, `0.00`), `TUR` (`0.32`, `0.58` FX-debt), `NGA` (`0.48`, `0.45` FX-debt).
- **Monthly Fiscal Snowball (`internal/systems/macro/system.go`):**
  - Primary balance `primaryDeficit` driven by `RulingCoalition` (`ProMarket -0.005`, `Centrist +0.010`, `Populist +0.028`, `StateCap +0.020`) + automatic stabilizers (`+0.35 * max(0, unemp - 0.05)`) + active macro shock stimulus (`+0.035` during `ShockPandemic`/`ShockCreditCrisis`).
  - Monthly debt evolution (1/12th annual):
    - `effRate = SovereignBondYield(policyRate, stab, cpi, 60, debtToGDP, foreignDebtShare, sanctionDrag)` (5Y blended refinancing rate).
    - `dDebt = (primaryDeficit + (effRate - (gdp + cpi)) * debtToGDP) / 12.0`
    - `cc.DebtToGDP = clamp(cc.DebtToGDP + dDebt, 0.05, 3.20)`.
    - If `cc.Currency` depreciates sharply (`FXRate` rises `> 10%` in quarter), foreign-currency debt revalues: `cc.DebtToGDP += cc.DebtToGDP * cc.ForeignDebtShare * fxDevalFrac`.
- **Yield Pricing (`internal/domain/modern/bonds.go:33-51`):**
  - Keep `SovereignBondYield` backward-compatible via wrapper and add `SovereignBondYieldV140(policyRate, stability, inflation float64, tenorMonths int, debtToGDP, foreignDebtShare, sanctionDrag float64, isReserveCcy bool) float64`:
    - Reserve-currency threshold (`USD/EUR/JPY/GBP/CHF/SGD`): fiscal risk kicks in above `DebtToGDP > 1.20` (`+0.015 * max(0, debtToGDP - 1.20)^1.4`, dampened `0.35x` for Japan-style domestic-held debt).
    - Non-reserve / EM threshold: kicks in above `DebtToGDP > 0.55` (`+0.045 * (1 + foreignDebtShare) * max(0, debtToGDP - 0.55)^1.6`).
    - Sanctions premium: `+sanctionDrag * 1.25`.
    - Derive `SovereignRating` (`AAA`, `AA`, `A`, `BBB`, `BB`, `B`, `CCC`, `D`) deterministically from total risk spread.
- **Sovereign Default / Haircut Trigger (`internal/systems/macro/shocks.go:122-146`):**
  - Replace narrow `stab < 45 && cpi > 0.22` check with composite fiscal stress score:
    - `fiscalStress = max(0, debtToGDP - threshold)*1.5 + max(0, effRate - 0.12)*2.0 + foreignDebtShare*max(0, cpi - 0.15)*2.0 + sanctionDrag*1.5 + max(0, 50 - stab)*0.02`.
    - When `fiscalStress >= 1.15` (and `!isReserveCcy` or `debtToGDP > 2.80`), monthly haircut hazard `clamp((fiscalStress - 1.10) * 0.04, 0.01, 0.15)` triggers `ShockSovereignHaircut` (15%..45% principal haircut, 6..18m coupon moratorium, reducing `cc.DebtToGDP *= (1 - haircutFrac)` post-restructuring so sovereigns recover).

---

## 5. Pillar D — Diaspora Networks, Remittances & Domestic Mobility Realism

### 5.1 SFC-Conserved Cross-Border Remittances
- **Standing Orders & One-Off Transfers:**
  - State: `PersonComponent.Remittances []RemittanceOrder` (`{ID, RecipientID, ContractID, TargetCountryID, SendCurrency, ReceiveCurrency, MonthlyAmountMinor, CorridorFeeBps, CreatedTick, TotalSentUSD, Active}`).
  - Commands:
    - `CmdSetRemittance` (`{recipient_id, monthly_amount_minor, cancel bool}`): creates/updates/cancels a `kernel.Contract{Kind: "remittance", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityDiscretionary, Payer: actor.ID, Payee: recipientID, Resource: sendCcy, Amount: monthlyAmount, OnDefault: kernel.DefaultCancel}`.
    - `CmdSendRemittanceOneOff` (`{recipient_id, amount_minor}`): immediate one-off remittance.
  - Eligible recipients: living `RelParent`, `RelSibling`, `RelSpouse`, `RelChild`, `RelGrandparent` (cross-border or domestic; domestic has `0` corridor FX fee).
- **Empirical Corridor Fee Schedule (`internal/domain/modern/remittances_v140.go`, calibrated to World Bank RPW 2025/2026 ~6.4% global avg, 1.5–3% digital hubs, 6–8% SSA):**
  - `ComputeRemittanceCorridorFeeBps(fromISO, toISO string, fromCcy, toCcy kernel.ResourceID, sanctionStrength float64) (feeBps int64, blocked bool)`:
    - Same country (`fromISO == toISO`): `0 bps`.
    - Tier 3 `RelSanctions` (`sanctionStrength >= 0.85`): `blocked = true` (`"remittance_sanctions_embargo"`).
    - Same currency (e.g., SEPA `EUR->EUR`): `50 bps` (`0.5%`).
    - Tier 1 digital corridor (both `PassportTier == 1`): `180 bps` (`1.8%`).
    - Tier 2 emerging corridor (target `PassportTier == 2` or `3`): `350 bps` (`3.5%`).
    - Tier 3 frontier/SSA corridor (target `PassportTier == 4`, e.g., `NGA`): `650 bps` (`6.5%`).
    - Tier 1–2 sanctions (`0.25..0.84`) or target `CapitalControlRate > 0.05`: add `+350 bps` compliance/correspondent-bank surcharge.
- **Strict SFC Settlement (`internal/systems/accounting/system.go` remittance handler):**
  - For each active `"remittance"` contract (settled after `PriorityTax`, `PriorityEssential`, `PrioritySecuredDebt`, `PriorityUnsecuredDebt`):
    1. Compute `fee = MulDiv(grossAmt, feeBps, 10_000)`, `netSend = grossAmt - fee`.
    2. Transfer `fee`: `payerID -> ws.Ledger.FXSpreadRevID` (`sendCcy`, `"remittance:corridor_fee"`).
    3. If `sendCcy == recvCcy`: transfer `netSend` `payerID -> recipientID` (`"remittance:transfer"`).
    4. If `sendCcy != recvCcy`: swap `netSend` via `ws.Ledger.SwapFX(tick, payerID, sendCcy, recvCcy, netSend, depth, 0)` (passing `0` extra base FX spread since `feeBps` already covers total corridor cost, or deducting `DefaultBaseFXSpreadBps` from `feeBps` so player is never double-charged) and transfer converted `recvAmt` `payerID -> recipientID` (`"remittance:transfer"`). Every minor unit conserved across `FXPoolID` and `FXSpreadRevID`.
- **Recipient Welfare & Relationship Effects (`internal/systems/social/system.go` & `household/wealth_family.go`):**
  - Credited `recvAmt` directly builds the `RelParent`/`RelSibling` entity's ledger balance, lifting them out of `isDistressedWork` / elderly care distress and granting `+0.15/mo` health resilience for elderly parents (`Age >= 65`) when monthly remittance `>= 25%` of recipient city's median wage.
  - Relationship strength: `rel.Strength += clamp(0.6 + 1.4 * (recvAmt / (0.30 * recipientMedianWage)), 0.6, 2.0)` per month; sets `rel.Meta["last_remit_tick"] = float64(tick)`.
  - Diaspora filial pressure: if actor emigrated (`ResidenceCountryID != parent.ResidenceCountryID`), earns `>= 2.0x` parent's city median wage (FX-adjusted), and parent is `FamilyClassExtremePoverty`/`FamilyClassWorkingClass` or `Age >= 65` with low cash (`< 2m` median wage) while receiving `0` remittances for `>= 6m`, actor suffers `+0.5` ambient stress/mo and `-0.25/mo` bond drift (eliminated once remitting `>= 10%` of parent's city median wage).

### 5.2 Family-Reunification Sponsorship Visas
- **Domain Extension (`internal/domain/modern/mobility_v140.go`, `internal/domain/modern/remittances_v140.go`):**
  - Add `VisaFamilyReunification = "family_reunification"` and `PersonComponent.SponsoredRelatives []SponsorshipRecord` (`{RelativeID, TargetCountryID, TargetISO3, RelationKind, FiledTick, ApproveTick, SponsorshipUntilTick, Status: "queued"|"approved"|"arrived"|"denied"}`).
  - **Eligibility & Wait Queue (`FamilyReunificationPolicyForISO(iso3, relKind)`):**
    - Sponsor must hold Citizenship or `VisaPermanentRes` in `TargetISO3` (or `VisaSkilledWork` for minor `RelChild` / `RelSpouse`).
    - Income floor: sponsor `qualifyingMonthlyIncomeLocal >= (1.25 + 0.35*activeSponsoredCount) * targetMedianWage` (or liquid assets `>= 36 * floor`).
    - Queue latency:
      - Minor `RelChild` / `RelSpouse`: `3..9` months.
      - `RelParent` (sponsor must be Citizen in `USA`/`CAN`/`AUS`/`GBR`; PR allowed in EU with dependency proof): `12..24` months (`USA` IR-5: `15m`; `SGP`/`JPN` restricted unless `NetWorthUSD >= $500K` + parent `Age >= 65`).
      - `RelSibling` / Adult `RelChild`: `36..72` months (`USA` F4-style quota queue; unavailable in `DEU`/`JPN`/`SGP` except exceptional wealth).
    - Filing fee: `$650-$1,800` real USD equiv (`actor.ID -> cc.TreasuryID`, `"migration:family_reunification_fee"`).
  - **Command & Lifecycle:**
    - `CmdSponsorRelativeVisa` (`{relative_id}`): validates relation (`RelParent`/`RelSibling`/`RelChild` abroad), checks sanctions embargo & sponsor income floor, charges filing fee, appends `SponsorshipRecord` with `ApproveTick = Tick + queueMonths`.
    - `migration.System.Tick`: when `ws.Clock.Tick >= rec.ApproveTick`, rolls deterministic approval (`ComputeFamilyReunificationOdds`: base `0.88`, penalized by criminal record/compliance/sanctions), grants `VisaFamilyReunification` to relative, relocates relative to actor's `ResidenceCityID` (updating `RelLocatedIn`, severing relative's foreign onsite job, auto-pausing cross-border remittance contract), and sets `SponsorshipUntilTick = Tick + 60` (5-year Affidavit of Support: if relative's cash drops below `0.5m` local living costs, `household.System` bills sponsor `actor.ID -> relativeID` up to `0.5m` median wage).

### 5.3 Heritage-Language Retention for Emigrant Children
- **Newborn & Emigrant Child Seeding (`internal/systems/social/reproduction_v132.go:431-444` & `npc_autonomy_v0212.go`):**
  - Add `HeritageLangIDs []string` and `HeritageLangPlan string` (`"none"|"home_only"|"weekend_school"|"bilingual_immersion"`) and `EmigratedUnderAge12 bool` to `PersonComponent` (`omitempty`).
  - At birth, inspect both parents' native languages (`score >= 95.0` or `CountryLanguageProfileForISO(parentCitISO).PrimaryLangs`). Any parental language not matching `birthCountryPrimaryLangs` is added to `child.HeritageLangIDs`, seeded at `25.0` initial exposure (`child.LanguageFluencies[hLang] = 25.0`), with default `HeritageLangPlan = "home_only"`.
  - When a child (`Age < 12`) relocates internationally with parents (`moveAccompanyingFamily` / `relocateHandler.Execute`), record origin native languages into `child.HeritageLangIDs`, set `EmigratedUnderAge12 = true`, and default `HeritageLangPlan = "home_only"`.
- **Monthly Progression & Critical-Period Attrition (`internal/systems/migration/system.go:579-692`):**
  - For each `hLang` in `pc.HeritageLangIDs` while `pc.AgeYears < 18` and `!matchesAnyLang(hLang, resLangs)`:
    - `"none"`: decays `-0.50/mo` down to floor `10.0` (bypassing the `>= 95.0` immunity whenever `pc.AgeYears < 12` or `pc.EmigratedUnderAge12 && pc.AgeYears < 14`).
    - `"home_only"` (`0` cash, `0` BW): converges at `+0.55/mo` toward ceiling `65.0` (B2 conversational; prevents decay below `65.0` if already higher).
    - `"weekend_school"` (`3%` city median wage/mo `parent -> cc.HouseholdPoolID`, `"education:heritage_school"`, `+2` child BW): converges at `+0.80/mo` toward ceiling `85.0` (C1 literate).
    - `"bilingual_immersion"` (`9%` city median wage/mo `parent -> cc.HouseholdPoolID`, `"education:bilingual_immersion"`, `+3` child BW): converges at `+1.15/mo` toward ceiling `98.0` (C2 native bilingual; grants `+0.08/mo` child `Education` bonus).
  - Once `pc.AgeYears >= 12 && score >= 95.0`, critical-period native lock engages permanently.
  - Command: `CmdSetChildHeritagePlan` (`{child_id, plan}`).

### 5.4 Domestic City Relocation Friction
- **Distance- & Household-Scaled Moving Costs (`internal/domain/modern/mobility_v140.go`, `internal/sim/queries_migration.go:206`, `internal/sim/commands_modern.go:2690-2745`):**
  - Replace flat `0.50 * baseWage` with `ComputeRelocationCostLocal(isDomestic bool, distKm float64, fromWageLocal, toWageLocal kernel.Amount, hasPartner bool, minorChildCount int, ownsFurnitureOrCar bool) kernel.Amount`:
    - Anchor wage: `max(fromWageLocal, toWageLocal)` converted to target currency.
    - **Domestic (`isDomestic == true`):** `baseMult = 0.28 + 0.22 * clamp(distKm/2500.0, 0.0, 1.2)` (`0.28x` short inter-city hop -> `0.54x` coast-to-coast cross-country).
    - **International (`isDomestic == false`):** `baseMult = 0.65 + 0.35 * clamp(distKm/8000.0, 0.0, 1.5)` (`0.65x` regional -> `1.18x` intercontinental).
    - **Household multiplier (applies to BOTH domestic and international, fixing `commands_modern.go:2699`):** `hhMult = 1.0 + (0.25 if hasPartner) + 0.15*float64(minorChildCount) + (0.10 if ownsFurnitureOrCar)`.
- **Lease Break & Total Upfront Affordability (`internal/sim/commands_modern.go:2704-2745`):**
  - Compute `totalUpfrontTarget = movingCost + convert(max(leaseCloseNet, 0) + exitTaxFromLocal) + schoolTransferFeeTarget`.
  - Check `canAffordWithAutoFX(..., totalUpfrontTarget)` in `Plan` (blocking moves that would overdraft lease break or exit tax) and emit dedicated `PlanDelta` rows for `modern.delta.lease_break` and `modern.delta.school_transfer`.
- **School Transfer Friction (`Age 6..17`, `SchoolStatus == SchoolStatusEnrolled`):**
  - For each accompanying school-age child (domestic OR international move):
    - Mid-term check: `month := ws.Clock.MonthOfYear()` (`month != 7 && month != 8` northern / `month != 1 && month != 12` southern hemisphere).
    - Registration/uniform/transfer fee: `10%` of target city median wage (`25%` if `ChildSchoolPrivate`), paid `actor.ID -> targetHHPool` (`"education:school_transfer"`).
    - Mid-term transition penalty: sets `childPC.SchoolTransitionMonths = 3` (reduces child monthly school `Education` gain by `-30%` in `household/system.go:348-370` for 3m), adds `+6` child stress (`+3` during summer break) and `+4` parent stress.
- **Local Distance Decay on Domestic Move (`internal/systems/social/system.go:181-205`):**
  - Upgrade `tickRelationships`:
    - `opc.ResidenceCountryID != actorPC.ResidenceCountryID`: `dec *= 2.0` (`RelFriend`, `RelMentor`, `RelColleague`, `RelAcquaintance`).
    - `opc.ResidenceCountryID == actorPC.ResidenceCountryID && opc.ResidenceCityID != actorPC.ResidenceCityID`: `dec *= 1.45` (domestic inter-city distance decay).
    - On domestic city change in `relocateHandler.Execute`: apply one-time `-4.0` transition drop to non-VIP `RelAcquaintance` and `RelColleague` left in old city, and add temporary `domestic_relocation_stress` modifier (`+3.0` stress for 3 ticks).

---

## 6. Data Model (`v1.0.0` Save Compat), Command/System/TUI Map & Verification Contract

### 6.1 Additive `omitempty` Data Model (`SnapshotFormatVersion = 3` Preserved)
All fields use `json:"...,omitempty"` on existing components so `v1.0.0` JSON snapshots decode cleanly without schema version bumps. A single load-time normalizer `Engine.reconcileV140OnLoad()` (invoked next to `reconcileV0205WealthOnLoad()`, `internal/sim/commands_wealth_v0205.go:1319`) backfills `CountryComponent.DebtToGDP` via `DefaultSovereignFiscalForISO`, converts legacy `FirmComponent.DebtPrincipal > 0` into one `CorpDebtTranche`, and initializes zeroed `CapTableEntry.VotingMult = 1`.

```go
// internal/kernel/types.go (line 54+)
const KindFamilyOffice EntityKind = "family_office"

// internal/domain/modern/components.go — additive fields only
const CompFamilyOffice = "modern:family_office" // registered in RegisterAll at schema v1

type CorpDebtTranche struct {
    ID                string            `json:"id"`
    Kind              string            `json:"kind"` // term_loan | senior_notes | lbo_facility
    Principal         kernel.Amount     `json:"principal"`
    OriginalPrincipal kernel.Amount     `json:"original_principal"`
    AnnualRate        float64           `json:"annual_rate"`
    ContractID        kernel.ContractID `json:"contract_id,omitempty"`
    LenderID          kernel.EntityID   `json:"lender_id,omitempty"`
    IssuedTick        kernel.Tick       `json:"issued_tick"`
    MaturityTick      kernel.Tick       `json:"maturity_tick"`
    Amortizing        bool              `json:"amortizing,omitempty"`
}

type RDProgram struct {
    ID            string        `json:"id"`
    Kind          string        `json:"kind"` // rd_efficiency | rd_adjacent_sku | rd_breakthrough_ip
    StartTick     kernel.Tick   `json:"start_tick"`
    TargetTicks   int           `json:"target_ticks"`
    ProgressTicks int           `json:"progress_ticks"`
    MonthlyBudget kernel.Amount `json:"monthly_budget"`
    Completed     bool          `json:"completed,omitempty"`
    MoatUntilTick kernel.Tick   `json:"moat_until_tick,omitempty"`
}

// CapTableEntry additions (internal/domain/modern/components.go:462)
//   VotingMult    int    `json:"voting_mult,omitempty"`    // 0 treated as 1
//   SeniorityTier int    `json:"seniority_tier,omitempty"` // 0=common, 1=seed, 2=series_a, 3=series_b
//   HolderKind    string `json:"holder_kind,omitempty"`    // person | family_office | pool

// FirmComponent additions (internal/domain/modern/components.go:472)
//   ExecutiveRole            string            `json:"executive_role,omitempty"` // founder_ceo | exec_chair | non_exec_chair | ousted
//   ExternalCEOSalary        kernel.Amount     `json:"external_ceo_salary,omitempty"`
//   DividendPayoutBps        int64             `json:"dividend_payout_bps,omitempty"` // default 5000 private / 2500 public
//   RDAllocBps               int64             `json:"rd_alloc_bps,omitempty"`
//   RDPrograms               []RDProgram       `json:"rd_programs,omitempty"`
//   DebtTranches             []CorpDebtTranche `json:"debt_tranches,omitempty"`
//   Trailing4QtrEBITDA       [4]kernel.Amount  `json:"trailing_4qtr_ebitda,omitempty"`
//   IntegrationDragUntilTick kernel.Tick       `json:"integration_drag_until_tick,omitempty"`
//   LastBuybackTick          kernel.Tick       `json:"last_buyback_tick,omitempty"`
//   LastSecondaryTick        kernel.Tick       `json:"last_secondary_tick,omitempty"`
//   FrozenByCountryID        kernel.EntityID   `json:"frozen_by_country_id,omitempty"`

type FamilyOfficeComponent struct {
    OwnerID             kernel.EntityID   `json:"owner_id"`
    CountryID           kernel.EntityID   `json:"country_id"`
    Currency            kernel.ResourceID `json:"currency"`
    Tier                string            `json:"tier"` // sfo | mfo
    FoundedTick         kernel.Tick       `json:"founded_tick"`
    GPCapital           kernel.Amount     `json:"gp_capital"`
    ExternalLPCommitted kernel.Amount     `json:"external_lp_committed,omitempty"`
    ExternalLPCapital   kernel.Amount     `json:"external_lp_capital,omitempty"`
    ExternalLPNAV       kernel.Amount     `json:"external_lp_nav,omitempty"`
    HighWaterMark       kernel.Amount     `json:"high_water_mark,omitempty"`
    AccruedCarry        kernel.Amount     `json:"accrued_carry,omitempty"`
    OpExContractID      kernel.ContractID `json:"opex_contract_id,omitempty"`
    LastFundraiseTick   kernel.Tick       `json:"last_fundraise_tick,omitempty"`
    Strategy            string            `json:"strategy,omitempty"`
    TaxLedger           *CapitalTaxLedger `json:"tax_ledger,omitempty"`
}

type CapitalTaxLedger struct {
    TaxYear          int                                `json:"tax_year"`
    YTDRealizedGain  map[kernel.ResourceID]kernel.Amount `json:"ytd_realized_gain,omitempty"`
    YTDRealizedLoss  map[kernel.ResourceID]kernel.Amount `json:"ytd_realized_loss,omitempty"`
    LossCarryforward map[kernel.ResourceID]kernel.Amount `json:"loss_carryforward,omitempty"`
    WashSaleLocks    map[kernel.EntityID]kernel.Tick     `json:"wash_sale_locks,omitempty"`
}

type LandDevState struct {
    TargetClass      string          `json:"target_class"`
    TargetTier       string          `json:"target_tier"`
    Phase            string          `json:"phase"` // permitting | construction
    StartTick        kernel.Tick     `json:"start_tick"`
    PhaseEndTick     kernel.Tick     `json:"phase_end_tick"`
    HardBudget       kernel.Amount   `json:"hard_budget"`
    SpentSoFar       kernel.Amount   `json:"spent_so_far"`
    MonthlyDraw      kernel.Amount   `json:"monthly_draw"`
    ConstructionLoan kernel.EntityID `json:"construction_loan,omitempty"`
    OverrunCount     int             `json:"overrun_count,omitempty"`
}

type RemittanceOrder struct {
    ID                 string            `json:"id"`
    RecipientID        kernel.EntityID   `json:"recipient_id"`
    ContractID         kernel.ContractID `json:"contract_id,omitempty"`
    TargetCountryID    kernel.EntityID   `json:"target_country_id"`
    SendCurrency       kernel.ResourceID `json:"send_currency"`
    ReceiveCurrency    kernel.ResourceID `json:"receive_currency"`
    MonthlyAmountMinor kernel.Amount     `json:"monthly_amount_minor"`
    CorridorFeeBps     int64             `json:"corridor_fee_bps"`
    CreatedTick        kernel.Tick       `json:"created_tick"`
    TotalSentUSD       kernel.Amount     `json:"total_sent_usd,omitempty"`
    Active             bool              `json:"active"`
}

type SponsorshipRecord struct {
    RelativeID           kernel.EntityID `json:"relative_id"`
    TargetCountryID      kernel.EntityID `json:"target_country_id"`
    TargetISO3           string          `json:"target_iso3"`
    RelationKind         string          `json:"relation_kind"`
    FiledTick            kernel.Tick     `json:"filed_tick"`
    ApproveTick          kernel.Tick     `json:"approve_tick"`
    SponsorshipUntilTick kernel.Tick     `json:"sponsorship_until_tick,omitempty"`
    Status               string          `json:"status"` // queued | approved | arrived | denied
}

// PropertyComponent additions:
//   Development       *LandDevState   `json:"development,omitempty"`
//   HELOCLoanID       kernel.EntityID `json:"heloc_loan_id,omitempty"`
//   FrozenByCountryID kernel.EntityID `json:"frozen_by_country_id,omitempty"`
// LoanComponent additions:
//   LoanKindHELOC = "heloc", LoanKindConstruction = "construction"
//   LienRank int `json:"lien_rank,omitempty"` // 1=senior, 2=heloc
// CountryComponent additions:
//   DebtToGDP        float64 `json:"debt_to_gdp,omitempty"`
//   FiscalDeficitPct float64 `json:"fiscal_deficit_pct,omitempty"`
//   ForeignDebtShare float64 `json:"foreign_debt_share,omitempty"`
//   SovereignRating  string  `json:"sovereign_rating,omitempty"`
// MarketComponent additions:
//   TotalSharesMillis int64 `json:"total_shares_millis,omitempty"` // default 100_000_000 for IPOs
// BondComponent & DepositComponent additions:
//   FrozenByCountryID kernel.EntityID `json:"frozen_by_country_id,omitempty"`
// PersonComponent additions:
//   FamilyOfficeID         kernel.EntityID                     `json:"family_office_id,omitempty"`
//   TaxLedger              *CapitalTaxLedger                   `json:"tax_ledger,omitempty"`
//   LifetimeGiftUsedUSD    kernel.Amount                       `json:"lifetime_gift_used_usd,omitempty"`
//   FrozenOffshoreUSD      kernel.Amount                       `json:"frozen_offshore_usd,omitempty"`
//   FrozenEscrowByCcy      map[kernel.ResourceID]kernel.Amount `json:"frozen_escrow_by_ccy,omitempty"`
//   LastSanctionsLicTick   kernel.Tick                         `json:"last_sanctions_lic_tick,omitempty"`
//   Remittances            []RemittanceOrder                   `json:"remittances,omitempty"`
//   SponsoredRelatives     []SponsorshipRecord                 `json:"sponsored_relatives,omitempty"`
//   HeritageLangIDs        []string                            `json:"heritage_lang_ids,omitempty"`
//   HeritageLangPlan       string                              `json:"heritage_lang_plan,omitempty"`
//   EmigratedUnderAge12    bool                                `json:"emigrated_under_age_12,omitempty"`
//   SchoolTransitionMonths int                                 `json:"school_transition_months,omitempty"`
```

### 6.2 Command, System & TUI Integration Map

| Pillar | New / Modified Commands (`internal/sim/`) | Domain & System Touchpoints | SFC Source / Sink Pools | TUI Surface & Hotkeys (`internal/tui/`) |
| :--- | :--- | :--- | :--- | :--- |
| **A** | `CmdSetCorporateGovernance`, `CmdCorporateBuyback`, `CmdSecondaryOffering`, `CmdLaunchRDProgram`, `CmdRepayBusinessDebt`, `CmdRefinanceBusinessDebt`, modify `CmdTakeCompanyPublic` & `CmdAcquireFirm` (`commands_business_v140.go`, `commands_business_v0202.go`) | `domain/modern/business_equity.go`, `systems/business/system.go`, `systems/markets/system.go` | `KindBusiness <-> CapitalMarketsPoolID` (IPO primary, buybacks, secondaries, public dividends), `KindBusiness -> HHPoolID` (R&D, debt payoff) | `views_v01b.go` Business Tab + Inspect Drawer: add `[B]` Buyback, `[O]` Secondary, `[D]` Pay Debt, `[R]` R&D Program, `[C]` Chair/CEO role & Dividend % toggle |
| **B** | `CmdEstablishFamilyOffice`, `CmdFundFamilyOffice`, `CmdRaiseFOLPCapital`, `CmdFOAllocate`, `CmdStartLandDevelopment`, `CmdDrawHELOC`, `CmdRepayHELOC`, `CmdHarvestTaxLoss`, modify `CmdPassToHeir`, `CmdSellAsset`, `CmdBuyAsset`, `CmdSellProperty` (`commands_wealth_v140.go`, `commands_housing.go`, `commands_social.go`) | `domain/modern/{family_office_v140,estate_waterfall_v140,bankruptcy,housing_credit}.go`, `systems/accounting/family_office_v140.go`, `systems/housing/system.go`, `systems/household/stress_strain.go` | `actor <-> foEnt <-> CapitalMarketsPoolID/HHPoolID`; `HHPoolID <-> actor` (HELOC/dev draws); `actor -> TreasuryID` (gift/unified estate tax) | New `family_office_modal.go` (`[F]` from Markets/Wealth Tab), `housing_modal.go` (`[V]` Develop Land, `[H]` HELOC Draw/Repay), `credit_modal.go` (HELOC row), `views.go` Markets Pro Tab (Unrealized/Realized P&L + `[L]` Harvest Tax Loss) |
| **C** | `CmdApplySanctionsLicense` (`commands_geopolitics_v140.go`) | `domain/modern/{bonds,macro_shocks,events}.go`, `systems/macro/{system,shocks,geopolitics}.go`, `systems/markets/system.go`, `systems/business/system.go` | `actor -> HHPoolID` (license fee); frozen flows -> `CapitalMarketsPoolID` escrow -> `actor` on unfreeze | `views.go` `RenderWorldTab`: add `Debt/GDP` & `Rating` columns to `CountryRow`, Geopolitics sub-panel (active `RelSanctions`, `RelTradePact`, `RelTariffs`), Frozen Asset badge + `[U]` Petition License |
| **D** | `CmdSetRemittance`, `CmdSendRemittanceOneOff`, `CmdSponsorRelativeVisa`, `CmdSetChildHeritagePlan`, modify `CmdRelocate` (`commands_migration_v140.go`, `commands_modern.go`) | `domain/modern/{remittances_v140,mobility_v140,languages_v140}.go`, `systems/accounting/system.go`, `systems/migration/system.go`, `systems/social/{system,reproduction_v132}.go`, `systems/household/system.go` | `actor -> FXSpreadRevID` (corridor fee) & `actor -> FXPoolID -> recipient` (net remittance); `actor -> TreasuryID` (sponsorship fee); `actor -> HHPoolID` (heritage school, school transfer, lease break) | New `remittance_modal.go` (`[M]` from Family/Social Tab), `mobility_modal.go` (distance/lease-break/school-transfer cost breakdown + `[S]` Sponsor Relative Visa), Family Child Drawer (`[H]` Heritage Language Plan) |

- **System Pipeline Registration Order (`internal/sim/bootstrap.go:472-493` — Unchanged DAG, Zero New Cross-System Imports):**
  1. `PhaseMacro`: `macro` (now runs `tickGeopolitics` & fiscal `DebtToGDP` snowball, emits `EventSanctionsImposed` / `EventSanctionsLifted`) -> `simlod` -> `techwaves` -> `policy` -> `politics`.
  2. `PhaseMarket`: `markets` (fixed `onSanctions`, reads `IssuerBusinessID` `CompFirm` fundamentals, reads `RelTradePact`/`RelTariffs`, routes frozen dividends to escrow) -> `agents`.
  3. `PhasePlayer`: `migration` (family reunification queue arrival, child heritage language progression & `< 12` attrition) -> `career` -> `business` (alive post-IPO firms, R&D ticks, debt tranche maturity, quarterly public dividends, `RelTradePact`/`RelTariffs` effects) -> `crime` -> `housing` (land development construction ticks, HELOC CLTV check, frozen rent escrow) -> `social` (domestic `1.45x` inter-city distance decay, diaspora filial pressure & remittance bond lift, newborn heritage seeding) -> `hobbies` -> `household` (affidavit of support billing, `SchoolTransitionMonths` drag, unified NPC parent estate settlement) -> `health` -> `opportunities`.
  4. `PhaseEvents`: `events` -> `legal`.
  5. `PhaseAccounting`: `accounting` (standing `"remittance"` contract SFC clearing, Family Office `2/20` quarterly fee & annual carry waterfall, HELOC limit sync, annual `CapitalTaxLedger` rollover, frozen coupon escrow).

### 6.3 Verification Contract (Mandatory Release Gates)
1. **Strict SFC Conservation:** Every new command handler, liquidation waterfall, remittance swap, escrow release, buyback, secondary, and Family Office `2/20` distribution MUST pass `ws.Ledger.VerifyConservation()` on every tick in unit tests, soak tests, and playthroughs.
2. **Determinism Gate (`make determinism`):**
   - `go test -race -timeout=20m -count=5 ./internal/sim -run TestDeterminism` — identical SHA-256 snapshot hash across 5 runs exercising post-IPO governance, Family Office `2/20`, land development, HELOC, TLH, dynamic sanctions freeze/unfreeze, remittances, and family reunification.
3. **100-Year Macro & Solvency Soak (`make soak`):**
   - `go test -race -timeout=20m -v ./internal/sim -run TestSoak` (10 seeds x 1,200 ticks): verify bounded `DebtToGDP` (`[0.05, 3.20]`), finite sovereign yields, zero NaN/Inf, >= 48 alive AI firms, non-zero dynamic `RelSanctions`/`RelTradePact`/`RelTariffs` lifecycle events without permanent global trade collapse.
4. **Monte Carlo Wealth-Ceiling & Solvency Invariants (`make balance-strict`):**
   - `go run ./tools/balance -calibrate-ci -n 10000 -mc -seeds 40 -autopilot-mc -workers 8 -strict`
   - Extend `tools/balance/mc_archetypes.go` (`ArchRiskFounder`, `ArchFrugalInvestor`, `ArchAdversarialExpl`) to exercise: (a) post-IPO founder + Family Office `2/20` (must hold `$10M-$50M` p50-p90 business ceiling, rare `$100M+` < 5% tail), (b) adversarial exploit bot attempting living-gift estate-tax evasion, multi-currency exemption splitting, business-shell bankruptcy hiding, wash-sale TLH loops, and infinite HELOC/SBLOC leverage (assert `ConservationFailed == false`, `NaNDetected == false`, effective estate/gift tax > 0 above exemption, zero unliquidated business shelter on bankruptcy).
5. **`v1.0.0` Golden Save Compatibility (`internal/sim/save_compat_v140_test.go`):**
   - Commit a frozen `v1.0.0` `SnapshotEnvelope` (`FormatVersion: 3`, containing an active private business with `DebtPrincipal > 0`, a legacy IPO market, mortgage, equities, and `RelTradePact` edges).
   - `TestSaveCompatV100ToV140`: decode via `kernel.DecodeSnapshot` -> run `reconcileV140OnLoad()` -> assert `DebtToGDP > 0` on all countries, `DebtTranches` backfilled, `VotingMult == 1` default -> advance 120 ticks -> assert `VerifyConservation()`, zero panics/NaNs, and clean re-encode/decode fixed point.
6. **Playthrough Scenario & Coverage Floors (`make check`, `make playthrough`):**
   - Add Scenario 11 in `cmd/playthrough/scenarios_v140.go` (`"11. Post-IPO Governance, Family Office 2/20, Sanctions Freeze & Diaspora Network (25y)"`): founds tech firm -> raises Series A -> takes public (`bizEnt.Alive == true`) -> hires external CEO (`ExecRoleExecChair`) -> launches `rd_breakthrough_ip`, repays debt tranche, executes share buyback -> establishes SFO & raises MFO LP capital (`2/20` carry) -> buys raw land & completes multifamily ground-up development with HELOC -> harvests tax loss with wash-sale check -> survives Tier-2 bilateral sanction asset freeze & petitions license unfreeze -> sends monthly cross-border remittances to abroad `RelParent` -> sponsors `RelParent` via `VisaFamilyReunification` -> sets child `weekend_school` heritage language -> passes estate via unified multi-asset waterfall with strict conservation.
   - Enforce `make check` (`lint`, `test`, `determinism`, `cover`: `kernel >= 90%`, `domain/modern`, `systems/*`, `sim`, `storage >= 85%`, `tui >= 75%`).
