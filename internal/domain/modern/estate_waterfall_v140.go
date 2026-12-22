package modern

import (
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// Unified Estate & Bankruptcy statutory caps (v1.4.0).
const (
	AnnualGiftExclusionUSD      kernel.Amount = 1_800_000   // $18,000 real 2026 USD
	USARetirementExemptionUSD   kernel.Amount = 150_000_000 // $1,500,000 real 2026 USD (11 U.S.C. § 522(n))
	BankruptcyTrustClawbackTick kernel.Tick   = 24          // 24m fraudulent-conveyance lookback
)

// RetirementExemptionUSDForISO returns the statutory retirement account exemption cap in 2026 USD minor units.
func RetirementExemptionUSDForISO(iso3 string, gdpPerCapitaUSD float64) kernel.Amount {
	if iso3 == "USA" {
		return USARetirementExemptionUSD
	}
	if gdpPerCapitaUSD <= 0 {
		gdpPerCapitaUSD = 40_000
	}
	scale := math.Max(0.10, math.Min(1.25, gdpPerCapitaUSD/80_000.0))
	return kernel.Amount(math.Round(float64(USARetirementExemptionUSD) * scale))
}

// EstateValuationSummary breaks down a decedent's or living grantor's gross estate across all 10 asset classes (USD minor units).
type EstateValuationSummary struct {
	CashUSD           kernel.Amount
	EquitiesUSD       kernel.Amount
	BondsAndCDsUSD    kernel.Amount
	CollectiblesUSD   kernel.Amount
	PropertiesUSD     kernel.Amount
	PrivateBizUSD     kernel.Amount
	FamilyOfficeGPUSD kernel.Amount
	RetirementUSD     kernel.Amount
	OffshoreUSD       kernel.Amount
	PrivateWealthUSD  kernel.Amount
	ClawbackTrustsUSD kernel.Amount
	GrossEstateUSD    kernel.Amount
	TotalDebtsUSD     kernel.Amount
}

// ComputeUnifiedEstateValuationUSD computes a single-USD-aggregated Gross Estate across all 10 asset classes
// and all active liabilities (loans + contract arrears) for ownerID.
func ComputeUnifiedEstateValuationUSD(ws *kernel.WorldState, comps *kernel.ComponentRegistry, ownerID kernel.EntityID) EstateValuationSummary {
	var out EstateValuationSummary
	if ws == nil || ownerID == 0 {
		return out
	}
	ent := ws.Entities.Get(ownerID)
	if ent == nil {
		return out
	}
	pc, okP, _ := kernel.GetComponent[PersonComponent](ent, comps, CompPerson)
	if okP {
		out.OffshoreUSD = max(0, pc.OffshoreBalanceUSD)
		out.RetirementUSD = EstimateTotalRetirementBalanceUSD(ws, pc)
		out.PrivateWealthUSD = ComputePrivateWealthPortfolioUSD(ws, pc)
		for _, tf := range pc.TrustFunds {
			if tf.Kind == TrustKindChildTrust && tf.Status == "locked" && ws.Clock.Tick-tf.CreatedTick <= ChildTrustClawbackTicks {
				bal := ws.Ledger.Balance(tf.EscrowEntityID, tf.Currency)
				if bal > 0 {
					out.ClawbackTrustsUSD += ConvertCurrencyFX(ws, bal, tf.Currency, kernel.ReserveCurrency)
				}
			}
		}
	}

	// Multi-currency liquid cash.
	if acc := ws.Ledger.Accounts[ownerID]; len(acc) > 0 {
		ccys := make([]kernel.ResourceID, 0, len(acc))
		for r := range acc {
			ccys = append(ccys, r)
		}
		slices.Sort(ccys)
		for _, ccy := range ccys {
			if bal := ws.Ledger.Balance(ownerID, ccy); bal > 0 {
				out.CashUSD += ConvertCurrencyFX(ws, bal, ccy, kernel.ReserveCurrency)
			}
		}
	}

	// Owned entities via RelOwns.
	for _, edge := range ws.Graph.Outgoing(ownerID, kernel.RelOwns) {
		target := ws.Entities.Get(edge.To)
		if target == nil || !target.Alive {
			continue
		}
		switch target.Kind {
		case kernel.KindMarket:
			qty := int64(edge.Meta["qty_millis"])
			if qty <= 0 {
				continue
			}
			if mc, ok, _ := kernel.GetComponent[MarketComponent](target, comps, CompMarket); ok && mc.Price > 0 {
				if val, err := kernel.MulDiv(mc.Price, qty, 1000); err == nil && val > 0 {
					out.EquitiesUSD += ConvertCurrencyFX(ws, val, mc.Currency, kernel.ReserveCurrency)
				}
			}
		case kernel.KindItem:
			if sav, okS, _ := kernel.GetComponent[SavingsAccountComponent](target, comps, CompSavings); okS && sav.Balance > 0 {
				out.BondsAndCDsUSD += ConvertCurrencyFX(ws, sav.Balance, sav.Currency, kernel.ReserveCurrency)
			} else if dc, ok, _ := kernel.GetComponent[DepositComponent](target, comps, CompDeposit); ok && dc.Principal > 0 {
				out.BondsAndCDsUSD += ConvertCurrencyFX(ws, dc.Principal+dc.AccruedInterest, dc.Currency, kernel.ReserveCurrency)
			} else if bc, ok, _ := kernel.GetComponent[BondHoldingComponent](target, comps, CompBond); ok && bc.Principal > 0 {
				val := EstimateBondMarketValue(ws, comps, bc)
				out.BondsAndCDsUSD += ConvertCurrencyFX(ws, val, bc.Currency, kernel.ReserveCurrency)
			} else if ic, ok, _ := kernel.GetComponent[ItemComponent](target, comps, CompItem); ok && ic.Surface != "credential" && ic.Surface != "subscription" && ic.PurchasePrice > 0 {
				liq := ic.Liquidity
				if liq <= 0 || liq > 1 {
					liq = 0.65
				}
				val := kernel.Amount(math.Round(float64(ic.PurchasePrice) * liq))
				out.CollectiblesUSD += ConvertCurrencyFX(ws, val, ic.Currency, kernel.ReserveCurrency)
			}
		case kernel.KindProperty:
			if prop, ok, _ := kernel.GetComponent[PropertyComponent](target, comps, CompProperty); ok && prop.CurrentValue > 0 {
				shareBps := int64(10_000)
				if prop.CoOwnerID != 0 && prop.CoOwnerShareBps > 0 && prop.CoOwnerShareBps < 10_000 {
					shareBps = 10_000 - prop.CoOwnerShareBps
				}
				if share, err := kernel.MulDiv(prop.CurrentValue, shareBps, 10_000); err == nil && share > 0 {
					out.PropertiesUSD += ConvertCurrencyFX(ws, share, prop.Currency, kernel.ReserveCurrency)
				}
			}
		case kernel.KindBusiness:
			if fc, ok, _ := kernel.GetComponent[FirmComponent](target, comps, CompFirm); ok {
				bizCash := ws.Ledger.Balance(target.ID, fc.Currency)
				eq := ComputeOwnerFirmEquityValue(fc, bizCash, ownerID, ws.Clock.Tick)
				if eq > 0 {
					out.PrivateBizUSD += ConvertCurrencyFX(ws, eq, fc.Currency, kernel.ReserveCurrency)
				}
			}
		case kernel.KindFamilyOffice:
			if fo, ok, _ := kernel.GetComponent[FamilyOfficeComponent](target, comps, CompFamilyOffice); ok {
				nav, _ := ComputeFamilyOfficeNAV(ws, comps, target.ID, fo.Currency)
				gp := ComputeFamilyOfficeGPEquity(nav, fo)
				if gp > 0 {
					out.FamilyOfficeGPUSD += ConvertCurrencyFX(ws, gp, fo.Currency, kernel.ReserveCurrency)
				}
			}
		default:
		}
	}

	// Active loans + contract arrears.
	for _, edge := range ws.Graph.Outgoing(ownerID, kernel.RelOwes) {
		lEnt := ws.Entities.Get(edge.To)
		if lEnt == nil || !lEnt.Alive || lEnt.Kind != kernel.KindLoan {
			continue
		}
		if lc, ok, _ := kernel.GetComponent[LoanComponent](lEnt, comps, CompLoan); ok && lc.RemainingPrincipal > 0 {
			out.TotalDebtsUSD += ConvertCurrencyFX(ws, lc.RemainingPrincipal, lc.Currency, kernel.ReserveCurrency)
		}
	}
	if ws.Contracts != nil {
		for _, c := range ws.Contracts.Items {
			if c != nil && c.Payer == ownerID && c.ArrearsAmount > 0 {
				out.TotalDebtsUSD += ConvertCurrencyFX(ws, c.ArrearsAmount, c.Resource, kernel.ReserveCurrency)
			}
		}
	}

	out.GrossEstateUSD = out.CashUSD + out.EquitiesUSD + out.BondsAndCDsUSD + out.CollectiblesUSD +
		out.PropertiesUSD + out.PrivateBizUSD + out.FamilyOfficeGPUSD + out.RetirementUSD +
		out.OffshoreUSD + out.PrivateWealthUSD + out.ClawbackTrustsUSD
	return out
}

// ComputeUnifiedEstateOrGiftTaxUSD applies EstateExemptionUSDForISO exactly ONCE in USD (minus LifetimeGiftUsedUSD)
// instead of multiplying exemptions across held currencies.
func ComputeUnifiedEstateOrGiftTaxUSD(netEstateUSD kernel.Amount, taxRate float64, iso3 string, lifetimeGiftUsedUSD kernel.Amount, livingTransfer bool, cpiIndex float64) (taxUSD kernel.Amount, newLifetimeGiftUsedUSD kernel.Amount) {
	if netEstateUSD <= 0 || taxRate <= 0 {
		return 0, lifetimeGiftUsedUSD
	}
	scale := cpiIndex
	if scale <= 0 {
		scale = 1.0
	}
	exemption := kernel.Amount(math.Round(float64(EstateExemptionUSDForISO(iso3)) * scale))
	remExemption := exemption - lifetimeGiftUsedUSD
	if remExemption < 0 {
		remExemption = 0
	}

	if livingTransfer {
		annualExcl := kernel.Amount(math.Round(float64(AnnualGiftExclusionUSD) * scale))
		if netEstateUSD <= annualExcl {
			return 0, lifetimeGiftUsedUSD
		}
		aboveAnnual := netEstateUSD - annualExcl
		if aboveAnnual <= remExemption {
			return 0, lifetimeGiftUsedUSD + aboveAnnual
		}
		taxable := aboveAnnual - remExemption
		tax := kernel.Amount(math.Round(float64(taxable) * taxRate))
		return max(0, tax), lifetimeGiftUsedUSD + remExemption
	}

	if netEstateUSD <= remExemption {
		return 0, lifetimeGiftUsedUSD
	}
	taxable := netEstateUSD - remExemption
	tax := kernel.Amount(math.Round(float64(taxable) * taxRate))
	return max(0, tax), lifetimeGiftUsedUSD
}

// EstateWaterfallResult reports exact SFC-conserved debt settlement, forced asset liquidations, and tax paid.
type EstateWaterfallResult struct {
	Valuation          EstateValuationSummary
	DebtsSettledUSD    kernel.Amount
	DebtsAssumedUSD    kernel.Amount
	DebtsWrittenOffUSD kernel.Amount
	EstateTaxPaidUSD   kernel.Amount
	ProbateFeePaidUSD  kernel.Amount
	AssetsLiquidated   int
	PropertiesSold     int
	BusinessesSold     int
	AssumedLoanIDs     []kernel.EntityID
}

// RaiseEstateLiquidityUSD liquidates ownerID's non-cash assets in ascending-friction order
// (CDs/Bonds -> Equities -> Collectibles -> Offshore -> Non-primary RE -> Angel/LP -> Primary RE -> Private Business -> FO GP)
// until ownerID's total liquid cash across currencies covers needUSD (in USD minor units), preserving strict SFC.
func RaiseEstateLiquidityUSD(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	ownerID kernel.EntityID,
	capPoolID kernel.EntityID,
	hhPoolID kernel.EntityID,
	needUSD kernel.Amount,
	targetCcy kernel.ResourceID,
) (raisedUSD kernel.Amount, count int, propsSold int, bizSold int) {
	if ws == nil || ownerID == 0 || needUSD <= 0 {
		return 0, 0, 0, 0
	}
	cashAvailUSD := func() kernel.Amount {
		var sum kernel.Amount
		if acc := ws.Ledger.Accounts[ownerID]; len(acc) > 0 {
			ccys := make([]kernel.ResourceID, 0, len(acc))
			for r := range acc {
				ccys = append(ccys, r)
			}
			slices.Sort(ccys)
			for _, ccy := range ccys {
				if b := ws.Ledger.Balance(ownerID, ccy); b > 0 {
					sum += ConvertCurrencyFX(ws, b, ccy, kernel.ReserveCurrency)
				}
			}
		}
		return sum
	}

	have := cashAvailUSD()
	if have >= needUSD {
		return 0, 0, 0, 0
	}
	shortfall := func() kernel.Amount {
		cur := cashAvailUSD()
		if cur >= needUSD {
			return 0
		}
		return needUSD - cur
	}

	edges := ws.Graph.Outgoing(ownerID, kernel.RelOwns)
	slices.SortFunc(edges, func(a, b *kernel.Relation) int {
		if a.To < b.To {
			return -1
		}
		if a.To > b.To {
			return 1
		}
		return 0
	})

	// Tier 1: CDs & Sovereign Bonds.
	for _, edge := range edges {
		if shortfall() <= 0 {
			return raisedUSD, count, propsSold, bizSold
		}
		t := ws.Entities.Get(edge.To)
		if t == nil || !t.Alive || t.Kind != kernel.KindItem {
			continue
		}
		if sav, okS, _ := kernel.GetComponent[SavingsAccountComponent](t, comps, CompSavings); okS && sav.Balance > 0 && sav.FrozenByCountryID == 0 && capPoolID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, ownerID, sav.Currency, sav.Balance, "estate:savings_liquidation", true); err == nil {
				raisedUSD += ConvertCurrencyFX(ws, sav.Balance, sav.Currency, kernel.ReserveCurrency)
				ws.Graph.Remove(edge.ID)
				t.Alive = false
				count++
			}
			continue
		}
		if dc, ok, _ := kernel.GetComponent[DepositComponent](t, comps, CompDeposit); ok && dc.Principal > 0 && dc.FrozenByCountryID == 0 && capPoolID != 0 {
			amt := dc.Principal + dc.AccruedInterest
			if err := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, ownerID, dc.Currency, amt, "estate:cd_liquidation", true); err == nil {
				raisedUSD += ConvertCurrencyFX(ws, amt, dc.Currency, kernel.ReserveCurrency)
				ws.Graph.Remove(edge.ID)
				t.Alive = false
				count++
			}
			continue
		}
		if bc, ok, _ := kernel.GetComponent[BondHoldingComponent](t, comps, CompBond); ok && bc.Principal > 0 && bc.FrozenByCountryID == 0 && capPoolID != 0 {
			val := EstimateBondMarketValue(ws, comps, bc)
			if val > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, ownerID, bc.Currency, val, "estate:bond_liquidation", true); err == nil {
					raisedUSD += ConvertCurrencyFX(ws, val, bc.Currency, kernel.ReserveCurrency)
					ws.Graph.Remove(edge.ID)
					t.Alive = false
					count++
				}
			}
		}
	}

	// Tier 2: Equities / ETFs / Crypto (partial or full sell).
	for _, edge := range edges {
		rem := shortfall()
		if rem <= 0 {
			return raisedUSD, count, propsSold, bizSold
		}
		t := ws.Entities.Get(edge.To)
		if t == nil || !t.Alive || t.Kind != kernel.KindMarket || capPoolID == 0 {
			continue
		}
		if edge.Meta["frozen_by"] > 0 {
			continue
		}
		qty := int64(edge.Meta["qty_millis"])
		if qty <= 0 {
			continue
		}
		mc, ok, _ := kernel.GetComponent[MarketComponent](t, comps, CompMarket)
		if !ok || mc.Price <= 0 {
			continue
		}
		fullVal, err := kernel.MulDiv(mc.Price, qty, 1000)
		if err != nil || fullVal <= 0 {
			continue
		}
		remLocal := ConvertCurrencyFX(ws, rem, kernel.ReserveCurrency, mc.Currency)
		sellQty := qty
		sellVal := fullVal
		if fullVal > remLocal {
			if q, mErr := kernel.MulDiv(remLocal, 1000, int64(mc.Price)); mErr == nil {
				sellQty = min(qty, max(int64(1), int64(q)+1))
				if v, vErr := kernel.MulDiv(mc.Price, sellQty, 1000); vErr == nil {
					sellVal = v
				}
			}
		}
		if sellVal <= 0 {
			continue
		}
		if err := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, ownerID, mc.Currency, sellVal, "estate:equity_liquidation", true); err == nil {
			raisedUSD += ConvertCurrencyFX(ws, sellVal, mc.Currency, kernel.ReserveCurrency)
			if sellQty >= qty {
				ws.Graph.Remove(edge.ID)
			} else {
				oldBasis := kernel.Amount(edge.Meta["cost_basis"])
				if oldBasis > 0 {
					keptBasis, _ := kernel.MulDiv(oldBasis, qty-sellQty, qty)
					edge.Meta["cost_basis"] = float64(keptBasis)
				}
				edge.Meta["qty_millis"] = float64(qty - sellQty)
			}
			count++
		}
	}

	// Tier 3: Collectibles / Durable Items.
	for _, edge := range edges {
		if shortfall() <= 0 {
			return raisedUSD, count, propsSold, bizSold
		}
		t := ws.Entities.Get(edge.To)
		if t == nil || !t.Alive || t.Kind != kernel.KindItem || hhPoolID == 0 {
			continue
		}
		ic, ok, _ := kernel.GetComponent[ItemComponent](t, comps, CompItem)
		if !ok || ic.Surface == "credential" || ic.Surface == "subscription" || ic.PurchasePrice <= 0 {
			continue
		}
		liq := ic.Liquidity
		if liq <= 0 || liq > 1 {
			liq = 0.65
		}
		val := kernel.Amount(math.Round(float64(ic.PurchasePrice) * liq))
		if val <= 0 {
			continue
		}
		if err := ws.Ledger.Transfer(ws.Clock.Tick, hhPoolID, ownerID, ic.Currency, val, "estate:item_liquidation", true); err == nil {
			raisedUSD += ConvertCurrencyFX(ws, val, ic.Currency, kernel.ReserveCurrency)
			ws.Graph.Remove(edge.ID)
			t.Alive = false
			count++
		}
	}

	// Tier 4: Offshore repatriation.
	if rem := shortfall(); rem > 0 && capPoolID != 0 {
		if ownerEnt := ws.Entities.Get(ownerID); ownerEnt != nil {
			if pc, okP, _ := kernel.GetComponent[PersonComponent](ownerEnt, comps, CompPerson); okP {
				availOffshore := pc.OffshoreBalanceUSD - pc.FrozenOffshoreUSD
				if availOffshore > 0 {
					take := min(availOffshore, rem)
					if err := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, ownerID, kernel.ReserveCurrency, take, "estate:offshore_repatriation", true); err == nil {
						pc.OffshoreBalanceUSD -= take
						_ = kernel.SetComponent(ownerEnt, comps, CompPerson, pc)
						raisedUSD += take
						count++
					}
				}
			}
		}
	}

	// Helper for property liquidation (non-primary first, then primary).
	liquidateProps := func(primaryPass bool) {
		for _, edge := range edges {
			if shortfall() <= 0 {
				return
			}
			t := ws.Entities.Get(edge.To)
			if t == nil || !t.Alive || t.Kind != kernel.KindProperty || hhPoolID == 0 {
				continue
			}
			prop, ok, _ := kernel.GetComponent[PropertyComponent](t, comps, CompProperty)
			if !ok || prop.CurrentValue <= 0 || prop.FrozenByCountryID != 0 || prop.IsPrimary != primaryPass {
				continue
			}
			gross, _ := kernel.MulDiv(prop.CurrentValue, 9200, 10_000) // 92% estate sale FMV
			if gross <= 0 {
				continue
			}
			// Settle attached senior mortgage and HELOC out of gross proceeds first.
			var debtPaid kernel.Amount
			for _, loanID := range []kernel.EntityID{prop.LoanEntityID, prop.HELOCLoanID} {
				if loanID == 0 {
					continue
				}
				lEnt := ws.Entities.Get(loanID)
				if lEnt == nil || !lEnt.Alive {
					continue
				}
				if lc, okL, _ := kernel.GetComponent[LoanComponent](lEnt, comps, CompLoan); okL && lc.RemainingPrincipal > 0 {
					pay := min(gross-debtPaid, lc.RemainingPrincipal)
					lender := lc.LenderID
					if lender == 0 {
						lender = hhPoolID
					}
					if pay > 0 {
						_ = ws.Ledger.Transfer(ws.Clock.Tick, hhPoolID, lender, prop.Currency, pay, "estate:collateral_loan_payoff", true)
						debtPaid += pay
					}
					lc.RemainingPrincipal = 0
					if lc.ContractID != 0 && ws.Contracts != nil {
						if c := ws.Contracts.Get(lc.ContractID); c != nil {
							c.Active = false
							c.ArrearsAmount = 0
						}
					}
					_ = kernel.SetComponent(lEnt, comps, CompLoan, lc)
					lEnt.Alive = false
				}
			}
			netEq := gross - debtPaid
			if netEq > 0 {
				ownerEq := netEq
				if prop.CoOwnerID != 0 && prop.CoOwnerShareBps > 0 && prop.CoOwnerShareBps < 10_000 {
					if coEnt := ws.Entities.Get(prop.CoOwnerID); coEnt != nil && coEnt.Alive {
						if coShare, mErr := kernel.MulDiv(netEq, prop.CoOwnerShareBps, 10_000); mErr == nil && coShare > 0 {
							_ = ws.Ledger.Transfer(ws.Clock.Tick, hhPoolID, prop.CoOwnerID, prop.Currency, coShare, "estate:co_owner_proceeds", true)
							ownerEq -= coShare
						}
					}
				}
				if ownerEq > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, hhPoolID, ownerID, prop.Currency, ownerEq, "estate:property_liquidation", true)
					raisedUSD += ConvertCurrencyFX(ws, ownerEq, prop.Currency, kernel.ReserveCurrency)
				}
			}
			if prop.OccupiedByBusinessID != 0 {
				if bEnt := ws.Entities.Get(prop.OccupiedByBusinessID); bEnt != nil && bEnt.Alive {
					if fc, okF, _ := kernel.GetComponent[FirmComponent](bEnt, comps, CompFirm); okF && fc.PremisesPropertyID == t.ID {
						fc.PremisesPropertyID = 0
						_ = kernel.SetComponent(bEnt, comps, CompFirm, fc)
					}
				}
			}
			ws.Graph.Remove(edge.ID)
			t.Alive = false
			count++
			propsSold++
		}
	}

	// Tier 5: Non-primary Real Estate (92% FMV).
	liquidateProps(false)

	// Tier 6: Angel & LP secondary liquidation (75% NAV).
	if shortfall() > 0 && capPoolID != 0 {
		if ownerEnt := ws.Entities.Get(ownerID); ownerEnt != nil {
			if pc, okP, _ := kernel.GetComponent[PersonComponent](ownerEnt, comps, CompPerson); okP {
				changed := false
				for i := range pc.AngelInvestments {
					if shortfall() <= 0 {
						break
					}
					a := &pc.AngelInvestments[i]
					if a.Status != PrivateWealthStatusActive || a.InvestedLocal <= 0 {
						continue
					}
					val, _ := kernel.MulDiv(a.InvestedLocal, 7500, 10_000)
					if val > 0 {
						if err := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, ownerID, a.Currency, val, "estate:angel_secondary", true); err == nil {
							raisedUSD += ConvertCurrencyFX(ws, val, a.Currency, kernel.ReserveCurrency)
							a.Status = PrivateWealthStatusExited
							changed = true
							count++
						}
					}
				}
				for i := range pc.LPFundCommitments {
					if shortfall() <= 0 {
						break
					}
					lp := &pc.LPFundCommitments[i]
					if lp.Status != PrivateWealthStatusActive {
						continue
					}
					nav := lp.CurrentNAVLocal
					if nav <= 0 {
						nav = lp.CalledLocal
					}
					val, _ := kernel.MulDiv(nav, 7500, 10_000)
					if val > 0 {
						if err := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, ownerID, lp.Currency, val, "estate:lp_secondary", true); err == nil {
							raisedUSD += ConvertCurrencyFX(ws, val, lp.Currency, kernel.ReserveCurrency)
							lp.Status = PrivateWealthStatusExited
							changed = true
							count++
						}
					}
				}
				if changed {
					_ = kernel.SetComponent(ownerEnt, comps, CompPerson, pc)
				}
			}
		}
	}

	// Tier 7: Primary Real Estate (92% FMV).
	liquidateProps(true)

	// Tier 8: Private KindBusiness equity buyout (80% owner equity).
	for _, edge := range edges {
		if shortfall() <= 0 {
			return raisedUSD, count, propsSold, bizSold
		}
		t := ws.Entities.Get(edge.To)
		if t == nil || !t.Alive || t.Kind != kernel.KindBusiness || capPoolID == 0 {
			continue
		}
		fc, ok, _ := kernel.GetComponent[FirmComponent](t, comps, CompFirm)
		if !ok || fc.PublicMarketID != 0 || fc.FrozenByCountryID != 0 {
			continue
		}
		if fc.HeirGMID != 0 {
			if hEnt := ws.Entities.Get(fc.HeirGMID); hEnt != nil && hEnt.Alive {
				continue // Designated family-business succession heir preserves operating firm continuity
			}
		}
		bizCash := ws.Ledger.Balance(t.ID, fc.Currency)
		eq := ComputeOwnerFirmEquityValue(fc, bizCash, ownerID, ws.Clock.Tick)
		if eq <= 0 {
			continue
		}
		buyout, _ := kernel.MulDiv(eq, 8000, 10_000)
		if buyout <= 0 {
			continue
		}
		if err := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, ownerID, fc.Currency, buyout, "estate:business_buyout", true); err == nil {
			raisedUSD += ConvertCurrencyFX(ws, buyout, fc.Currency, kernel.ReserveCurrency)
			fc.PlayerOwned = false
			_ = kernel.SetComponent(t, comps, CompFirm, fc)
			ws.Graph.Remove(edge.ID)
			count++
			bizSold++
		}
	}

	// Tier 9: Family Office GP cash sweep.
	for _, edge := range edges {
		if shortfall() <= 0 {
			return raisedUSD, count, propsSold, bizSold
		}
		t := ws.Entities.Get(edge.To)
		if t == nil || !t.Alive || t.Kind != kernel.KindFamilyOffice {
			continue
		}
		fo, ok, _ := kernel.GetComponent[FamilyOfficeComponent](t, comps, CompFamilyOffice)
		if !ok {
			continue
		}
		nav, liquid := ComputeFamilyOfficeNAV(ws, comps, t.ID, fo.Currency)
		gpEq := ComputeFamilyOfficeGPEquity(nav, fo)
		sweep := min(liquid, gpEq)
		remLocal := ConvertCurrencyFX(ws, shortfall(), kernel.ReserveCurrency, fo.Currency)
		if sweep > remLocal {
			sweep = remLocal
		}
		if sweep > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, t.ID, ownerID, fo.Currency, sweep, "estate:fo_gp_distribution", true); err == nil {
				if fo.GPCapital >= sweep {
					fo.GPCapital -= sweep
				} else {
					fo.GPCapital = 0
				}
				_ = kernel.SetComponent(t, comps, CompFamilyOffice, fo)
				raisedUSD += ConvertCurrencyFX(ws, sweep, fo.Currency, kernel.ReserveCurrency)
				count++
			}
		}
	}

	_ = targetCcy
	return raisedUSD, count, propsSold, bizSold
}
