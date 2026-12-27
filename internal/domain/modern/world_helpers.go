package modern

import (
	"math"
	"slices"
	"strings"
	"sync/atomic"

	"birthseed/internal/kernel"
)

var fallbackFXRegistry atomic.Pointer[map[kernel.ResourceID]float64]

var defaultFallbackFXPerUSD = map[kernel.ResourceID]float64{
	"usd": 1.0, "eur": 0.92, "gbp": 0.79, "chf": 0.88, "jpy": 150.0, "cny": 7.22,
	"rub": 92.0, "cad": 1.36, "aud": 1.53, "nzd": 1.66, "sgd": 1.34, "hkd": 7.82,
	"krw": 1350.0, "twd": 32.0, "inr": 83.5, "brl": 5.05, "mxn": 17.2, "zar": 18.6,
	"try": 32.5, "ngn": 1550.0, "huf": 365.0, "isk": 138.0, "czk": 23.5, "dkk": 6.88,
	"pln": 4.02, "sek": 10.6, "nok": 10.8, "ron": 4.58, "bgn": 1.80, "uah": 39.5,
	"ils": 3.70, "sar": 3.75, "aed": 3.67, "qar": 3.64, "kwd": 0.31, "omr": 0.385,
	"egp": 47.5, "kes": 132.0, "mad": 10.0, "idr": 15800.0, "thb": 36.2, "vnd": 25000.0,
	"php": 56.5, "myr": 4.72, "cop": 3950.0, "clp": 950.0, "pen": 3.75, "ars": 880.0,
	"pkr": 278.0, "bdt": 110.0,
}

// SetFallbackFXRates installs the read-only 186-country SimLOD baseline FX rates (units per 1 USD)
// so ConvertCurrencyFX can convert unpromoted currencies cleanly (SYS-04).
func SetFallbackFXRates(rates map[kernel.ResourceID]float64) {
	if len(rates) == 0 {
		return
	}
	cp := make(map[kernel.ResourceID]float64, len(rates)+len(defaultFallbackFXPerUSD))
	for k, v := range defaultFallbackFXPerUSD {
		cp[k] = v
	}
	for k, v := range rates {
		norm := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(k))))
		if norm != "" && v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
			cp[norm] = v
		}
	}
	fallbackFXRegistry.Store(&cp)
}

// FallbackFXPerUSD returns the baseline local-per-USD FX rate for unpromoted SimLOD currencies.
func FallbackFXPerUSD(ccy kernel.ResourceID) float64 {
	norm := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(ccy))))
	if norm == "" {
		return 0
	}
	if snap := fallbackFXRegistry.Load(); snap != nil {
		if v := (*snap)[norm]; v > 0 {
			return v
		}
	}
	return defaultFallbackFXPerUSD[norm]
}

// Storyteller pacing preset constants controlling narrative gaps, cooldowns, and opportunity cadence.
const (
	PresetCalm     = "calm"
	PresetBalanced = "balanced"
	PresetIntense  = "intense"
)

// StorytellerConfig captures deterministic wave-pacing multipliers for events and opportunities.
type StorytellerConfig struct {
	Preset               string
	NarrativeGapTicks    kernel.Tick
	StoryletCooldownMult float64
	StoryletWeightMult   float64
	OppNormalSpawnChance float64
	OppScoutSpawnChance  float64
	OppScoutSecondChance float64
	OppYouthSpawnChance  float64
	MacroShockFreqMult   float64
}

// StorytellerConfigFor maps config StorytellerPreset values ("calm" | "balanced" | "intense") to
// deterministic pacing multipliers. Unset/unknown defaults to "balanced" preserving baseline pacing.
func StorytellerConfigFor(preset string) StorytellerConfig {
	switch preset {
	case PresetCalm:
		return StorytellerConfig{
			Preset:               PresetCalm,
			NarrativeGapTicks:    12,
			StoryletCooldownMult: 1.35,
			StoryletWeightMult:   0.75,
			OppNormalSpawnChance: 0.09,
			OppScoutSpawnChance:  0.45,
			OppScoutSecondChance: 0.10,
			OppYouthSpawnChance:  0.12,
			MacroShockFreqMult:   0.65,
		}
	case PresetIntense:
		return StorytellerConfig{
			Preset:               PresetIntense,
			NarrativeGapTicks:    4,
			StoryletCooldownMult: 0.70,
			StoryletWeightMult:   1.35,
			OppNormalSpawnChance: 0.24,
			OppScoutSpawnChance:  0.85,
			OppScoutSecondChance: 0.35,
			OppYouthSpawnChance:  0.28,
			MacroShockFreqMult:   1.45,
		}
	default:
		return StorytellerConfig{
			Preset:               PresetBalanced,
			NarrativeGapTicks:    6,
			StoryletCooldownMult: 1.0,
			StoryletWeightMult:   1.0,
			OppNormalSpawnChance: 0.15,
			OppScoutSpawnChance:  0.65,
			OppScoutSecondChance: 0.20,
			OppYouthSpawnChance:  0.18,
			MacroShockFreqMult:   1.0,
		}
	}
}

// ComputeFirmEquityValue values a firm/business deterministically at 4x outlier-winsorized TTM EBITDA
// ComputeFirmEquityValue computes enterprise value using live macro WACC DCF (baseline macro fallback)
// plus cash minus debt principal, matching simulation valuation across systems and queries.
func ComputeFirmEquityValue(fc FirmComponent, cashBalance kernel.Amount) kernel.Amount {
	return ComputeFirmEquityValueWithMacro(fc, cashBalance, 0.04, 0.025, 0.02, 0.01)
}

// ComputeFirmEquityValueWithMacro computes private firm equity value using live WACC DCF multiple (v2.18.0 H5).
func ComputeFirmEquityValueWithMacro(fc FirmComponent, cashBalance kernel.Amount, policyRate, cpi, gdpGrowth, creditSpread float64) kernel.Amount {
	var ttmEBITDA kernel.Amount
	n := len(fc.TrailingEBITDA)
	if n > 0 {
		win := fc.TrailingEBITDA
		if n > 12 {
			win = win[n-12:]
		}
		sorted := slices.Clone(win)
		slices.Sort(sorted)
		median := sorted[len(sorted)/2]
		capVal := median * 2
		if capVal < 0 {
			capVal = 0
		}
		for _, v := range win {
			if v > capVal && len(win) >= 3 {
				v = capVal
			}
			if sum, err := kernel.SafeAdd(ttmEBITDA, v); err == nil {
				ttmEBITDA = sum
			}
		}
		if len(win) < 12 && ttmEBITDA > 0 {
			if ann, err := kernel.MulDiv(ttmEBITDA, 12, int64(len(win))); err == nil {
				ttmEBITDA = ann
			}
		}
	}
	var ev kernel.Amount
	if ttmEBITDA > 0 {
		multBps := ComputeWACCDCFMultipleBps(fc, policyRate, cpi, gdpGrowth, creditSpread)
		if v, err := kernel.MulDiv(ttmEBITDA, multBps, 10_000); err == nil {
			ev = v
		}
	}
	total, err := kernel.SafeAdd(ev, cashBalance)
	if err != nil {
		total = ev
	}
	eq, err := kernel.SafeSub(total, fc.DebtPrincipal)
	if err != nil || eq < 0 {
		return 0
	}
	return eq
}

// ComputeLiquidUSD returns total non-negative liquid ledger cash across all currencies converted
// to real/nominal USD using canonical sorted currency order for strict determinism.
func ComputeLiquidUSD(ws *kernel.WorldState, actorID kernel.EntityID) kernel.Amount {
	if ws == nil || ws.Ledger == nil {
		return 0
	}
	acc := ws.Ledger.Accounts[actorID]
	if len(acc) == 0 {
		return 0
	}
	if len(acc) == 1 {
		for ccy, bal := range acc {
			if bal <= 0 {
				return 0
			}
			fx := ws.Ledger.FXRates[ccy]
			if fx <= 0 {
				return 0
			}
			return kernel.Amount(math.Round(float64(bal) / fx))
		}
	}
	ccys := make([]kernel.ResourceID, 0, len(acc))
	for ccy, bal := range acc {
		if bal > 0 {
			ccys = append(ccys, ccy)
		}
	}
	if len(ccys) == 0 {
		return 0
	}
	slices.Sort(ccys)
	var total kernel.Amount
	for _, ccy := range ccys {
		fx := ws.Ledger.FXRates[ccy]
		if fx <= 0 {
			continue
		}
		bal := acc[ccy]
		usdAmt := kernel.Amount(math.Round(float64(bal) / fx))
		if sum, err := kernel.SafeAdd(total, usdAmt); err == nil {
			total = sum
		}
	}
	return total
}

// EstimateNetWorthUSD computes composite character Net Worth in USD minor units
// NetWorthBreakdownUSD holds the single-source-of-truth reserve-currency balance sheet breakdown
// guaranteeing TotalAssetsUSD - TotalDebtUSD == NetWorthUSD and exact cash parity (QA-18).
type NetWorthBreakdownUSD struct {
	CashUSD           kernel.Amount // Positive liquid wallet balances across Ledger.Accounts
	SavingsUSD        kernel.Amount // Bank savings accounts (CompSavings)
	EquitiesUSD       kernel.Amount // Listed equities & ETFs
	BondsUSD          kernel.Amount // Sovereign & inflation-linked bonds
	DepositsUSD       kernel.Amount // Certificates of Deposit (CompDeposit)
	RealEstateUSD     kernel.Amount // Owned & co-owned property shares
	BusinessesUSD     kernel.Amount // Private firm owner equity
	RetirementUSD     kernel.Amount // Tax-advantaged retirement wrapper accounts
	OffshoreUSD       kernel.Amount // Offshore custody balance
	FamilyOfficeGPUSD kernel.Amount // Family Office GP equity
	PrivateWealthUSD  kernel.Amount // Active Angel & VC/PE LP commitments
	CollectiblesUSD   kernel.Amount // Durable items resale value
	TotalAssetsUSD    kernel.Amount // Exact sum of all asset buckets
	TotalDebtUSD      kernel.Amount // Overdrafts + primary/co-borrower loans + arrears + student loans
	NetWorthUSD       kernel.Amount // Exact TotalAssetsUSD - TotalDebtUSD
}

// ConvertAmountToReserve converts amt from ccy to ws.ReserveCurrency() using exact float64 FX
// rounding (matching legacy golden snapshots and ConvertCurrencyFX), falling back to SimLOD FX
// baselines when ccy is unpromoted (QA-18).
func ConvertAmountToReserve(ws *kernel.WorldState, amt kernel.Amount, ccy kernel.ResourceID) kernel.Amount {
	if amt == 0 || ws == nil || ws.Ledger == nil {
		return amt
	}
	resCur := ws.ReserveCurrency()
	if ccy == "" || ccy == resCur {
		return amt
	}
	fx := ws.Ledger.FXRates[ccy]
	if fx <= 0 || math.IsNaN(fx) || math.IsInf(fx, 0) {
		fx = FallbackFXPerUSD(ccy)
	}
	if fx <= 0 {
		fx = 1.0
	}
	return kernel.Amount(math.Round(float64(amt) / fx))
}

func safeAddAmt(dst *kernel.Amount, add kernel.Amount) {
	if add == 0 {
		return
	}
	if s, err := kernel.SafeAdd(*dst, add); err == nil {
		*dst = s
	}
}

// EstimateNetWorthBreakdownUSD computes the canonical reserve-currency asset, liability, and net worth
// breakdown for actorID using unified rounding across all buckets (QA-18).
func EstimateNetWorthBreakdownUSD(ws *kernel.WorldState, reg *kernel.ComponentRegistry, actorID kernel.EntityID) NetWorthBreakdownUSD {
	var bd NetWorthBreakdownUSD
	if ws == nil || ws.Ledger == nil || actorID == 0 {
		return bd
	}

	toRes := func(amt kernel.Amount, ccy kernel.ResourceID) kernel.Amount {
		return ConvertAmountToReserve(ws, amt, ccy)
	}

	if actor := ws.Entities.Get(actorID); actor != nil && reg != nil {
		if pc, ok, _ := kernel.BorrowComponent[PersonComponent](actor, reg, CompPerson); ok {
			if pc.OffshoreBalanceUSD > 0 {
				safeAddAmt(&bd.OffshoreUSD, pc.OffshoreBalanceUSD)
			}
			for _, acct := range pc.RetirementAccounts {
				if acct.Balance > 0 {
					safeAddAmt(&bd.RetirementUSD, toRes(acct.Balance, acct.Currency))
				}
			}
			for _, a := range pc.AngelInvestments {
				if a.Status == PrivateWealthStatusActive && a.InvestedLocal > 0 {
					safeAddAmt(&bd.PrivateWealthUSD, toRes(a.InvestedLocal, a.Currency))
				}
			}
			for _, lp := range pc.LPFundCommitments {
				if lp.Status != PrivateWealthStatusActive {
					continue
				}
				val := lp.CurrentNAVLocal
				if val <= 0 {
					val = lp.CalledLocal
				}
				if val > 0 {
					safeAddAmt(&bd.PrivateWealthUSD, toRes(val, lp.Currency))
				}
			}
			for _, sl := range pc.PendingStudentLoans {
				if sl.Principal > 0 {
					safeAddAmt(&bd.TotalDebtUSD, toRes(sl.Principal, sl.Currency))
				}
			}
			for _, icl := range pc.ActiveICLLoans {
				if icl.RemainingPrincipal > 0 {
					safeAddAmt(&bd.TotalDebtUSD, toRes(icl.RemainingPrincipal, icl.Currency))
				}
			}
		}
	}

	if acc := ws.Ledger.Accounts[actorID]; len(acc) > 0 {
		ccys := make([]kernel.ResourceID, 0, len(acc))
		for ccy, bal := range acc {
			if bal != 0 {
				ccys = append(ccys, ccy)
			}
		}
		if len(ccys) > 1 {
			slices.Sort(ccys)
		}
		for _, ccy := range ccys {
			bal := acc[ccy]
			if bal > 0 {
				safeAddAmt(&bd.CashUSD, toRes(bal, ccy))
			} else if bal < 0 {
				safeAddAmt(&bd.TotalDebtUSD, toRes(-bal, ccy))
			}
		}
	}

	if reg != nil && ws.Graph != nil {
		ws.Graph.ForEachOutgoing(actorID, kernel.RelOwns, func(edge *kernel.Relation) bool {
			target := ws.Entities.Get(edge.To)
			if target == nil || !target.Alive {
				return true
			}
			switch target.Kind {
			case kernel.KindMarket:
				mc, ok, _ := kernel.BorrowComponent[MarketComponent](target, reg, CompMarket)
				if !ok {
					return true
				}
				millis := int64(edge.Meta["qty_millis"])
				if millis <= 0 {
					millis = int64(edge.Meta["qty"]) * 1000
				}
				if val, err := kernel.MulDiv(mc.Price, millis, 1000); err == nil && val > 0 {
					safeAddAmt(&bd.EquitiesUSD, toRes(val, mc.Currency))
				}
			case kernel.KindItem:
				if sav, okS, _ := kernel.BorrowComponent[SavingsAccountComponent](target, reg, CompSavings); okS && sav.Balance > 0 {
					safeAddAmt(&bd.SavingsUSD, toRes(sav.Balance, sav.Currency))
				} else if dep, okD, _ := kernel.BorrowComponent[DepositComponent](target, reg, CompDeposit); okD && dep.Principal > 0 {
					safeAddAmt(&bd.DepositsUSD, toRes(dep.Principal, dep.Currency))
				} else if bond, ok, _ := kernel.BorrowComponent[BondHoldingComponent](target, reg, CompBond); ok && bond.Principal > 0 {
					mktVal := EstimateBondMarketValue(ws, reg, *bond)
					safeAddAmt(&bd.BondsUSD, toRes(mktVal, bond.Currency))
				} else if item, ok, _ := kernel.BorrowComponent[ItemComponent](target, reg, CompItem); ok && item.PurchasePrice > 0 {
					resale := EstimateItemResaleValue(*item, ws.Clock.Tick)
					safeAddAmt(&bd.CollectiblesUSD, toRes(resale, item.Currency))
				}
			case kernel.KindProperty:
				if prop, ok, _ := kernel.BorrowComponent[PropertyComponent](target, reg, CompProperty); ok && prop.CurrentValue > 0 {
					ownerVal := prop.CurrentValue
					if shareBps := PropertyOwnerShareBps(*prop); shareBps < 10_000 {
						if shVal, mErr := kernel.MulDiv(prop.CurrentValue, shareBps, 10_000); mErr == nil {
							ownerVal = shVal
						}
					}
					safeAddAmt(&bd.RealEstateUSD, toRes(ownerVal, prop.Currency))
				}
			case kernel.KindBusiness:
				if fc, ok, _ := kernel.BorrowComponent[FirmComponent](target, reg, CompFirm); ok {
					eq := ComputeOwnerFirmEquityValue(*fc, ws.Ledger.Balance(target.ID, fc.Currency), actorID, ws.Clock.Tick)
					if eq > 0 {
						safeAddAmt(&bd.BusinessesUSD, toRes(eq, fc.Currency))
					}
				}
			case kernel.KindFamilyOffice:
				if fo, ok, _ := kernel.BorrowComponent[FamilyOfficeComponent](target, reg, CompFamilyOffice); ok {
					nav, _ := ComputeFamilyOfficeNAV(ws, reg, target.ID, fo.Currency)
					gp := ComputeFamilyOfficeGPEquity(nav, *fo)
					if gp > 0 {
						safeAddAmt(&bd.FamilyOfficeGPUSD, toRes(gp, fo.Currency))
					}
				}
			default:
			}
			return true
		})
		sumCoPartyShare := func(kind kernel.EntityKind, relKind string, extract func(*kernel.Entity) (kernel.Amount, int64, kernel.ResourceID, bool)) kernel.Amount {
			var sum kernel.Amount
			for _, id := range ws.Entities.ByKind(kind) {
				ent := ws.Entities.Get(id)
				if ent == nil || !ent.Alive || len(ws.Graph.FindBetween(actorID, id, relKind)) > 0 {
					continue
				}
				if baseAmt, shareBps, ccy, ok := extract(ent); ok && baseAmt > 0 && shareBps > 0 && shareBps < 10_000 {
					if sh, mErr := kernel.MulDiv(baseAmt, shareBps, 10_000); mErr == nil && sh > 0 {
						safeAddAmt(&sum, toRes(sh, ccy))
					}
				}
			}
			return sum
		}
		safeAddAmt(&bd.RealEstateUSD, sumCoPartyShare(kernel.KindProperty, kernel.RelOwns, func(ent *kernel.Entity) (kernel.Amount, int64, kernel.ResourceID, bool) {
			prop, ok, _ := kernel.BorrowComponent[PropertyComponent](ent, reg, CompProperty)
			if !ok || prop.CoOwnerID != actorID {
				return 0, 0, "", false
			}
			return prop.CurrentValue, prop.CoOwnerShareBps, prop.Currency, true
		}))
		ws.Graph.ForEachOutgoing(actorID, kernel.RelOwes, func(debtEdge *kernel.Relation) bool {
			loanEnt := ws.Entities.Get(debtEdge.To)
			if loanEnt == nil || !loanEnt.Alive || loanEnt.Kind != kernel.KindLoan {
				return true
			}
			if lc, ok, _ := kernel.BorrowComponent[LoanComponent](loanEnt, reg, CompLoan); ok && lc.RemainingPrincipal > 0 {
				debtShare := lc.RemainingPrincipal
				if shareBps := LoanPrimaryBorrowerShareBps(*lc); shareBps < 10_000 {
					if shDebt, mErr := kernel.MulDiv(lc.RemainingPrincipal, shareBps, 10_000); mErr == nil {
						debtShare = shDebt
					}
				}
				safeAddAmt(&bd.TotalDebtUSD, toRes(debtShare, lc.Currency))
			}
			return true
		})
		safeAddAmt(&bd.TotalDebtUSD, sumCoPartyShare(kernel.KindLoan, kernel.RelOwes, func(ent *kernel.Entity) (kernel.Amount, int64, kernel.ResourceID, bool) {
			lc, ok, _ := kernel.BorrowComponent[LoanComponent](ent, reg, CompLoan)
			if !ok || lc.CoBorrowerID != actorID {
				return 0, 0, "", false
			}
			return lc.RemainingPrincipal, lc.CoBorrowerShareBps, lc.Currency, true
		}))
	}
	if ws.Contracts != nil {
		for _, c := range ws.Contracts.OutflowsForPayer(actorID) {
			if c.ArrearsAmount > 0 {
				safeAddAmt(&bd.TotalDebtUSD, toRes(c.ArrearsAmount, c.Resource))
			}
		}
	}

	safeAddAmt(&bd.TotalAssetsUSD, bd.CashUSD)
	safeAddAmt(&bd.TotalAssetsUSD, bd.SavingsUSD)
	safeAddAmt(&bd.TotalAssetsUSD, bd.EquitiesUSD)
	safeAddAmt(&bd.TotalAssetsUSD, bd.BondsUSD)
	safeAddAmt(&bd.TotalAssetsUSD, bd.DepositsUSD)
	safeAddAmt(&bd.TotalAssetsUSD, bd.RealEstateUSD)
	safeAddAmt(&bd.TotalAssetsUSD, bd.BusinessesUSD)
	safeAddAmt(&bd.TotalAssetsUSD, bd.RetirementUSD)
	safeAddAmt(&bd.TotalAssetsUSD, bd.OffshoreUSD)
	safeAddAmt(&bd.TotalAssetsUSD, bd.FamilyOfficeGPUSD)
	safeAddAmt(&bd.TotalAssetsUSD, bd.PrivateWealthUSD)
	safeAddAmt(&bd.TotalAssetsUSD, bd.CollectiblesUSD)

	if nw, err := kernel.SafeSub(bd.TotalAssetsUSD, bd.TotalDebtUSD); err == nil {
		bd.NetWorthUSD = nw
	} else {
		bd.NetWorthUSD = bd.TotalAssetsUSD - bd.TotalDebtUSD
	}
	return bd
}

// EstimateNetWorthUSD computes actorID's canonical reserve-currency net worth
// (TotalAssetsUSD - TotalDebtUSD) from EstimateNetWorthBreakdownUSD.
func EstimateNetWorthUSD(ws *kernel.WorldState, reg *kernel.ComponentRegistry, actorID kernel.EntityID) kernel.Amount {
	return EstimateNetWorthBreakdownUSD(ws, reg, actorID).NetWorthUSD
}

// EstimateTotalDebtReserve sums all active liabilities for actorID in the world's reserve currency:
// negative cash overdrafts, primary & co-borrower KindLoan principals, contract arrears, and
// pending/active student loans.
func EstimateTotalDebtReserve(ws *kernel.WorldState, reg *kernel.ComponentRegistry, actorID kernel.EntityID) kernel.Amount {
	if reg == nil {
		return 0
	}
	return EstimateNetWorthBreakdownUSD(ws, reg, actorID).TotalDebtUSD
}

// GetComplianceRisk returns the canonical ComplianceRisk (0..100) stored on PersonComponent.
func GetComplianceRisk(ent *kernel.Entity, reg *kernel.ComponentRegistry) float64 {
	if ent == nil || reg == nil {
		return 0
	}
	if pc, ok, _ := kernel.BorrowComponent[PersonComponent](ent, reg, CompPerson); ok {
		return pc.ComplianceRisk
	}
	return 0
}

// AddComplianceRisk updates PersonComponent.ComplianceRisk clamped to [0, 100] and returns the new value.
func AddComplianceRisk(ent *kernel.Entity, reg *kernel.ComponentRegistry, delta float64) float64 {
	if ent == nil || reg == nil {
		return 0
	}
	pc, ok, _ := kernel.GetComponent[PersonComponent](ent, reg, CompPerson)
	if !ok {
		return 0
	}
	pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+delta, 0, 100)
	_ = kernel.SetComponent(ent, reg, CompPerson, pc)
	return pc.ComplianceRisk
}

// ComputeLockedTrustFundsUSD sums the USD value of unvested or stipulation-pending trust escrows
// for actorID, keeping escrowed trusts cleanly separated from liquid NetWorthUSD.
func ComputeLockedTrustFundsUSD(ws *kernel.WorldState, reg *kernel.ComponentRegistry, actorID kernel.EntityID) kernel.Amount {
	if ws == nil || ws.Ledger == nil || reg == nil || actorID == 0 {
		return 0
	}
	ent := ws.Entities.Get(actorID)
	if ent == nil {
		return 0
	}
	pc, hasPC, _ := kernel.GetComponent[PersonComponent](ent, reg, CompPerson)
	if !hasPC || len(pc.TrustFunds) == 0 {
		return 0
	}
	var total kernel.Amount
	for _, tf := range pc.TrustFunds {
		if tf.EscrowEntityID == 0 {
			continue
		}
		if tf.Status != TrustStatusLocked && tf.Status != TrustStatusStipulationPending {
			continue
		}
		bal := ws.Ledger.Balance(tf.EscrowEntityID, tf.Currency)
		if bal <= 0 {
			continue
		}
		usdAmt := ConvertCurrencyFX(ws, bal, tf.Currency, ws.ReserveCurrency())
		if s, err := kernel.SafeAdd(total, usdAmt); err == nil {
			total = s
		}
	}
	return total
}

// PickForeignExpatCity deterministically selects a promoted living KindCity entity in a foreign country
// (CountryID != 0 && CountryID != homeCountryID). Returns ok=false if zero foreign promoted cities exist.
func PickForeignExpatCity(ws *kernel.WorldState, reg *kernel.ComponentRegistry, homeCountryID kernel.EntityID, rng *kernel.RNG) (cityID, countryID kernel.EntityID, ok bool) {
	if ws == nil || reg == nil {
		return 0, 0, false
	}
	type candidate struct {
		cityID    kernel.EntityID
		countryID kernel.EntityID
	}
	var pool []candidate
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		cityEnt := ws.Entities.Get(cid)
		if cityEnt == nil || !cityEnt.Alive {
			continue
		}
		ci, hasCi, _ := kernel.GetComponent[CityComponent](cityEnt, reg, CompCity)
		if !hasCi || ci.CountryID == 0 || ci.CountryID == homeCountryID {
			continue
		}
		countryEnt := ws.Entities.Get(ci.CountryID)
		if countryEnt == nil || !countryEnt.Alive {
			continue
		}
		pool = append(pool, candidate{cityID: cid, countryID: ci.CountryID})
	}
	if len(pool) == 0 {
		return 0, 0, false
	}
	idx := 0
	if rng != nil && len(pool) > 1 {
		idx = rng.IntN(len(pool))
	}
	return pool[idx].cityID, pool[idx].countryID, true
}

// ConvertCurrencyFX converts amt from fromCcy to toCcy using live Ledger FX rates,
// falling back to hydrated 186-country SimLOD FXPerUSD baselines for unpromoted currencies (SYS-04).
func ConvertCurrencyFX(ws *kernel.WorldState, amt kernel.Amount, fromCcy, toCcy kernel.ResourceID) kernel.Amount {
	if amt == 0 || ws == nil || ws.Ledger == nil {
		return amt
	}
	from := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(fromCcy))))
	to := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(toCcy))))
	if from == "" || to == "" || from == to {
		return amt
	}
	fromFX := ws.Ledger.FXRates[from]
	if fromFX <= 0 || math.IsNaN(fromFX) || math.IsInf(fromFX, 0) {
		fromFX = FallbackFXPerUSD(from)
	}
	toFX := ws.Ledger.FXRates[to]
	if toFX <= 0 || math.IsNaN(toFX) || math.IsInf(toFX, 0) {
		toFX = FallbackFXPerUSD(to)
	}
	if fromFX <= 0 || toFX <= 0 {
		return amt
	}
	return kernel.Amount(math.Round(float64(amt) * (toFX / fromFX)))
}

// ResolveCountryByISO deterministically finds an active Country entity matching iso3.
func ResolveCountryByISO(ws *kernel.WorldState, comps *kernel.ComponentRegistry, iso3 string) (kernel.EntityID, CountryComponent, bool) {
	if ws == nil || comps == nil {
		return 0, CountryComponent{}, false
	}
	want := strings.ToUpper(strings.TrimSpace(iso3))
	if want == "" {
		return 0, CountryComponent{}, false
	}
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[CountryComponent](cEnt, comps, CompCountry); ok && strings.EqualFold(cc.ISO3, want) {
			return cid, cc, true
		}
	}
	return 0, CountryComponent{}, false
}

// HasLivingLocalParent reports whether pid has at least one living RelParent in cityID meeting minStrength.
func HasLivingLocalParent(ws *kernel.WorldState, comps *kernel.ComponentRegistry, pid, cityID kernel.EntityID, minStrength float64) bool {
	if ws == nil || ws.Graph == nil || ws.Entities == nil || comps == nil || pid == 0 {
		return false
	}
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelParent) {
		pEnt := ws.Entities.Get(edge.To)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		if ppc, ok, _ := kernel.GetComponent[PersonComponent](pEnt, comps, CompPerson); ok && ppc.ResidenceCityID == cityID && edge.Strength >= minStrength {
			return true
		}
	}
	return false
}

// WithholdIncomeTax deducts personal income tax (respecting special expat flat regimes,
// territorial exemptions, and US citizenship FEIE/FTC residual) into the appropriate treasuries
// and returns the remaining net minor units.
func WithholdIncomeTax(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	pid kernel.EntityID,
	pc PersonComponent,
	ccy kernel.ResourceID,
	gross kernel.Amount,
) kernel.Amount {
	return WithholdIncomeTaxForIncome(ws, comps, pid, pc, ccy, gross, true, 0)
}

// WithholdIncomeTaxForIncome applies host personal income tax (with expat/non-dom flat rates, DNV exemptions,
// and territorial foreign-source exemptions), church tax, and US citizenship FEIE + FTC residual tax.
func WithholdIncomeTaxForIncome(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	pid kernel.EntityID,
	pc PersonComponent,
	ccy kernel.ResourceID,
	gross kernel.Amount,
	isEarned bool,
	employerCountryID kernel.EntityID,
) kernel.Amount {
	return WithholdIncomeTaxWithReason(ws, comps, pid, pc, ccy, gross, isEarned, employerCountryID, "career:income_tax")
}

// WithholdIncomeTaxWithReason applies host PIT, US FTC residual, and church tax using a custom ledger reason tag.
func WithholdIncomeTaxWithReason(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	pid kernel.EntityID,
	pc PersonComponent,
	ccy kernel.ResourceID,
	gross kernel.Amount,
	isEarned bool,
	sourceCountryID kernel.EntityID,
	reason string,
) kernel.Amount {
	net := gross
	if ws == nil || ws.Ledger == nil || comps == nil || gross <= 0 || pc.TaxResidencyCountryID == 0 {
		return net
	}
	if reason == "" {
		reason = "career:income_tax"
	}
	bd := EstimateIncomeTaxBreakdown(ws, comps, pid, pc, ccy, gross, isEarned, sourceCountryID)
	if bd.HostTreasuryID == 0 {
		return net
	}
	if bd.HostPITLocal > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, pid, bd.HostTreasuryID, ccy, bd.HostPITLocal, reason, false); err == nil {
			net -= bd.HostPITLocal
		}
	}
	if bd.USResidualLocal > 0 && bd.USTreasuryID != 0 {
		amt := bd.USResidualLocal
		if amt > net {
			amt = net
		}
		if amt > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, pid, bd.USTreasuryID, ccy, amt, "tax:us_ftc_residual", false); err == nil {
				net -= amt
			}
		}
	}
	if bd.ChurchTaxLocal > 0 && bd.ChurchPoolID != 0 && bd.ChurchTaxLocal <= net {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, pid, bd.ChurchPoolID, ccy, bd.ChurchTaxLocal, "tax:church_tax", false); err == nil {
			net -= bd.ChurchTaxLocal
		}
	}
	return net
}

// WithholdCapitalDividendTax withholds capital/dividend tax on public equity/ETF dividends using the owner's
// tax-residency CapGainsTaxRate (respecting zero-PIT, expat flat-tax, territorial foreign-source exemptions,
// and US citizenship-based residual taxation).
func WithholdCapitalDividendTax(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	pid kernel.EntityID,
	pc PersonComponent,
	ccy kernel.ResourceID,
	gross kernel.Amount,
	sourceCountryID kernel.EntityID,
) kernel.Amount {
	net := gross
	if ws == nil || ws.Ledger == nil || comps == nil || gross <= 0 || pc.TaxResidencyCountryID == 0 {
		return net
	}
	taxEnt := ws.Entities.Get(pc.TaxResidencyCountryID)
	if taxEnt == nil {
		return net
	}
	taxCC, ok, _ := kernel.GetComponent[CountryComponent](taxEnt, comps, CompCountry)
	if !ok || taxCC.TreasuryID == 0 {
		return net
	}
	isForeign := sourceCountryID != 0 && sourceCountryID != pc.TaxResidencyCountryID
	rate := taxCC.CapGainsTaxRate
	if av := FindActiveVisa(pc.ActiveVisas, taxCC.ISO3, ws.Clock.Tick); av != nil && av.ExpatTaxActiveUntil > ws.Clock.Tick {
		rate = math.Min(rate, av.ExpatFlatTaxRate)
	} else if IsTerritorialTaxISO(taxCC.ISO3) && isForeign {
		rate = 0
	} else if strings.EqualFold(taxCC.TaxRegime, "zero_pit") {
		rate = 0
	}
	if rate < 0 {
		rate = 0
	} else if rate > 0.55 {
		rate = 0.55
	}
	var hostTax kernel.Amount
	if bps := int64(math.Round(rate * 10_000)); bps > 0 {
		if amt, err := kernel.MulDiv(gross, bps, 10_000); err == nil && amt > 0 {
			if amt > net {
				amt = net
			}
			if err := ws.Ledger.Transfer(ws.Clock.Tick, pid, taxCC.TreasuryID, ccy, amt, "tax:dividend", false); err == nil {
				hostTax = amt
				net -= amt
			}
		}
	}
	// US CBT residual on foreign/zero-taxed dividends for US citizens.
	citISO := ""
	if pc.CitizenshipCountryID != 0 {
		if citEnt := ws.Entities.Get(pc.CitizenshipCountryID); citEnt != nil {
			if citCC, okCit, _ := kernel.GetComponent[CountryComponent](citEnt, comps, CompCountry); okCit {
				citISO = citCC.ISO3
			}
		}
	}
	if !strings.EqualFold(taxCC.ISO3, "USA") && HasCitizenship(pc, citISO, "USA") {
		if _, usCC, hasUS := ResolveCountryByISO(ws, comps, "USA"); hasUS && usCC.TreasuryID != 0 && usCC.CapGainsTaxRate > 0 {
			if usBps := int64(math.Round(usCC.CapGainsTaxRate * 10_000)); usBps > 0 {
				if usTax, err := kernel.MulDiv(gross, usBps, 10_000); err == nil && usTax > hostTax {
					res := usTax - hostTax
					if res > net {
						res = net
					}
					if res > 0 {
						if err := ws.Ledger.Transfer(ws.Clock.Tick, pid, usCC.TreasuryID, ccy, res, "tax:us_ftc_residual", false); err == nil {
							net -= res
						}
					}
				}
			}
		}
	}
	return net
}

// ResolveSeverancePayer selects the severance funding entity, falling back to employer country
// HouseholdPoolID before residence country HouseholdPoolID when the firm is illiquid.
func ResolveSeverancePayer(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	payerID kernel.EntityID,
	employerCountryID kernel.EntityID,
	pc PersonComponent,
	ccy kernel.ResourceID,
	amt kernel.Amount,
) (kernel.EntityID, bool) {
	if ws == nil || ws.Ledger == nil || comps == nil {
		return payerID, false
	}
	if payerID != 0 && ws.Ledger.Balance(payerID, ccy) >= amt {
		if pEnt := ws.Entities.Get(payerID); pEnt != nil && pEnt.Kind == kernel.KindPool {
			return payerID, true
		}
		return payerID, false
	}
	for _, cid := range []kernel.EntityID{employerCountryID, pc.ResidenceCountryID} {
		if cid == 0 {
			continue
		}
		if cEnt := ws.Entities.Get(cid); cEnt != nil {
			if cc, ok, _ := kernel.GetComponent[CountryComponent](cEnt, comps, CompCountry); ok && cc.HouseholdPoolID != 0 {
				return cc.HouseholdPoolID, true
			}
		}
	}
	return 0, false
}

// ResolvePayerFXContext resolves a person's residence currency and city monthly FX liquidity depth,
// falling back to fallback currency and 1e9 minor-unit depth when residence metadata is unavailable.
func ResolvePayerFXContext(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	payerID kernel.EntityID,
	fallback kernel.ResourceID,
) (kernel.ResourceID, kernel.Amount) {
	if ws != nil && comps != nil {
		if ent := ws.Entities.Get(payerID); ent != nil && ent.Kind == kernel.KindPerson {
			if pc, ok, err := kernel.GetComponent[PersonComponent](ent, comps, CompPerson); err == nil && ok {
				if countryEnt := ws.Entities.Get(pc.ResidenceCountryID); countryEnt != nil {
					if cc, hasCC, cErr := kernel.GetComponent[CountryComponent](countryEnt, comps, CompCountry); cErr == nil && hasCC {
						var depth kernel.Amount = 1_000_000_000
						if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
							if ci, hasCi, ciErr := kernel.GetComponent[CityComponent](cityEnt, comps, CompCity); ciErr == nil && hasCi && ci.MonthlyDepthUSD > 0 {
								depth = ci.MonthlyDepthUSD
							}
						}
						return cc.Currency, depth
					}
				}
			}
		}
	}
	return fallback, 1_000_000_000
}

// MarketHoldingValueInCurrency computes the mark-to-market value of an owned market holding edge
// converted into targetCcy. Returns 0 when qty_millis or market price is non-positive.
func MarketHoldingValueInCurrency(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	edge *kernel.Relation,
	target *kernel.Entity,
	targetCcy kernel.ResourceID,
) kernel.Amount {
	if ws == nil || comps == nil || edge == nil || target == nil {
		return 0
	}
	qty := int64(edge.Meta["qty_millis"])
	if qty <= 0 {
		return 0
	}
	mc, ok, _ := kernel.GetComponent[MarketComponent](target, comps, CompMarket)
	if !ok || mc.Price <= 0 {
		return 0
	}
	val, err := kernel.MulDiv(mc.Price, qty, 1000)
	if err != nil || val <= 0 {
		return 0
	}
	return ConvertCurrencyFX(ws, val, mc.Currency, targetCcy)
}
