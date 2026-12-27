package sim

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (e *Engine) queryMarketEquities(lang string, offset, limit int) []EquityRow {
	ws := e.State
	actorID := ws.ActiveActorID

	rawMkts := ws.Entities.ByKind(kernel.KindMarket)
	// Prioritize 1. company IPO listings, 2. global/regional benchmarks (ETFs/Gold/Commodities/Crypto), 3. country sector indices.
	allMkts := make([]kernel.EntityID, 0, len(rawMkts))
	var ipoMkts, benchMkts, secMkts []kernel.EntityID
	for _, mid := range rawMkts {
		if mEnt := ws.Entities.Get(mid); mEnt != nil {
			if mc, okM, _ := kernel.BorrowComponent[modern.MarketComponent](mEnt, e.Components, modern.CompMarket); okM {
				if mc.IsCompanyListing {
					ipoMkts = append(ipoMkts, mid)
					continue
				}
				if modern.NormalizeMarketAssetClass(*mc) != modern.AssetClassSectorEquity {
					benchMkts = append(benchMkts, mid)
					continue
				}
			}
		}
		secMkts = append(secMkts, mid)
	}
	allMkts = append(allMkts, ipoMkts...)
	allMkts = append(allMkts, benchMkts...)
	allMkts = append(allMkts, secMkts...)

	if offset < 0 {
		offset = 0
	}
	if offset > len(allMkts) {
		offset = len(allMkts)
	}
	end := len(allMkts)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}

	equities := make([]EquityRow, 0, end-offset)
	for _, mid := range allMkts[offset:end] {
		ent := ws.Entities.Get(mid)
		mc, ok, _ := kernel.BorrowComponent[modern.MarketComponent](ent, e.Components, modern.CompMarket)
		if !ok {
			continue
		}
		iso3 := ""
		if mc.CountryID == 0 {
			iso3 = "GLB"
		} else if cEnt := ws.Entities.Get(mc.CountryID); cEnt != nil {
			if cc, hasC, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); hasC {
				iso3 = cc.ISO3
			}
		}
		var deltaPct float64
		if mc.PrevPrice > 0 {
			deltaPct = (float64(mc.Price-mc.PrevPrice) / float64(mc.PrevPrice)) * 100.0
		}
		var ownedMillis int64
		var costBasisLocal kernel.Amount
		var frozenBy kernel.EntityID
		if actorID != 0 {
			for _, rid := range ws.Graph.FindBetween(actorID, mid, kernel.RelOwns) {
				rel := ws.Graph.Get(rid)
				m := int64(math.Round(rel.Meta["qty_millis"]))
				if m <= 0 {
					m = int64(math.Round(rel.Meta["qty"])) * 1000
				}
				ownedMillis += m
				costBasisLocal += kernel.Amount(math.Round(rel.Meta["cost_basis"]))
				if fb := kernel.EntityID(rel.Meta["frozen_by"]); fb != 0 {
					frozenBy = fb
				}
			}
		}
		var unrealizedPnL kernel.Amount
		var unrealizedPct float64
		if ownedMillis > 0 && mc.Price > 0 {
			if mktVal, mErr := kernel.MulDiv(mc.Price, ownedMillis, 1000); mErr == nil {
				unrealizedPnL = mktVal - costBasisLocal
				if costBasisLocal > 0 {
					unrealizedPct = (float64(unrealizedPnL) / float64(costBasisLocal)) * 100.0
				}
			}
		}
		cls := modern.NormalizeMarketAssetClass(*mc)
		clsText := e.RenderTextRef(lang, kernel.NewTextRef("modern.asset_class."+cls, nil))
		defVol, defDiv := modern.DefaultSectorVolAndDiv(mc.SectorID)
		vol := mc.Volatility
		if vol <= 0 {
			vol = defVol
		}
		var divYieldPct float64
		if !modern.IsNonDividendAssetClass(cls) {
			divYieldPct = defDiv * 100.0
			if mc.Price > 0 && mc.QuarterlyDividend > 0 {
				divYieldPct = (float64(mc.QuarterlyDividend*4) / float64(mc.Price)) * 100.0
			}
		}
		var lockLeft int
		if mc.IsCompanyListing && mc.FounderID == actorID && ws.Clock.Tick < mc.FounderLockupUntil {
			lockLeft = int(mc.FounderLockupUntil - ws.Clock.Tick)
		}
		var peRatio float64
		if !modern.IsNonDividendAssetClass(cls) {
			if divYieldPct > 0 {
				earnMult := 1.0 + clampFloat(float64(mc.LastEarningsSurpriseBps)/10_000.0, -0.35, 0.50)
				peRatio = clampFloat(40.0/(divYieldPct*earnMult), 6.0, 95.0)
			} else {
				peRatio = clampFloat(mc.Beta*18.0, 10.0, 80.0)
			}
		}
		equities = append(equities, EquityRow{
			MarketID:                mid,
			Name:                    e.RenderTextRef(lang, ent.NameRef),
			SectorID:                mc.SectorID,
			CountryISO3:             iso3,
			Currency:                mc.Currency,
			Symbol:                  e.currencySymbol(mc.Currency),
			Price:                   mc.Price,
			PrevPrice:               mc.PrevPrice,
			DeltaPct:                deltaPct,
			History:                 slices.Clone(mc.History),
			OwnedMillis:             ownedMillis,
			QuarterlyDividend:       mc.QuarterlyDividend,
			Beta:                    mc.Beta,
			Volatility:              vol,
			DividendYieldPct:        divYieldPct,
			PE:                      peRatio,
			RateSensitivity:         mc.RateSensitivity,
			MarketDepthUSD:          mc.MarketDepthUSD,
			IsCompanyListing:        mc.IsCompanyListing,
			Ticker:                  mc.Ticker,
			AssetClass:              cls,
			AssetClassText:          clsText,
			FounderLockupLeft:       lockLeft,
			LastEarningsSurpriseBps: mc.LastEarningsSurpriseBps,
			CostBasisLocal:          costBasisLocal,
			UnrealizedPnLLocal:      unrealizedPnL,
			UnrealizedPnLPct:        unrealizedPct,
			FrozenByCountryID:       frozenBy,
		})
	}
	return equities
}

func (e *Engine) QueryMarkets(lang string, offset, limit int) MarketsView {
	ws := e.State
	actorID := ws.ActiveActorID
	equities := e.queryMarketEquities(lang, offset, limit)

	// Sovereign bonds by country + actor holdings (duration PV, term yields, moratorium & haircut state).
	type aggBondHold struct {
		id         kernel.EntityID
		principal  kernel.Amount
		mv         kernel.Amount
		couponRate float64
		tenorMo    int
		matTick    kernel.Tick
		morUntil   kernel.Tick
		haircuts   int
	}
	bondByCountry := make(map[kernel.EntityID]aggBondHold)
	var deposits []DepositRow
	if actorID != 0 {
		for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
			itEnt := ws.Entities.Get(edge.To)
			if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
				continue
			}
			if dep, okD, _ := kernel.GetComponent[modern.DepositComponent](itEnt, e.Components, modern.CompDeposit); okD && dep.Principal > 0 {
				var dISO3, dName string
				if dcEnt := ws.Entities.Get(dep.CountryID); dcEnt != nil {
					dName = e.RenderTextRef(lang, dcEnt.NameRef)
					if dcc, hasDC, _ := kernel.GetComponent[modern.CountryComponent](dcEnt, e.Components, modern.CompCountry); hasDC {
						dISO3 = dcc.ISO3
					}
				}
				deposits = append(deposits, DepositRow{
					DepositID:       itEnt.ID,
					CountryID:       dep.CountryID,
					CountryName:     dName,
					ISO3:            dISO3,
					Currency:        dep.Currency,
					Symbol:          e.currencySymbol(dep.Currency),
					Principal:       dep.Principal,
					AccruedInterest: dep.AccruedInterest,
					AnnualRate:      dep.AnnualRate,
					TenorMonths:     dep.TenorMonths,
					MaturityTick:    dep.MaturityTick,
					EarlyPenaltyBps: dep.EarlyPenaltyBps,
				})
				continue
			}
			if bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](itEnt, e.Components, modern.CompBond); ok && bc.Principal > 0 {
				cur := bondByCountry[bc.CountryID]
				cur.id = itEnt.ID
				cur.principal += bc.Principal
				cur.mv += modern.EstimateBondMarketValue(ws, e.Components, bc)
				if bc.CouponRate > 0 {
					cur.couponRate = bc.CouponRate
				} else if cur.couponRate <= 0 && bc.YieldRate > 0 {
					cur.couponRate = bc.YieldRate
				}
				cur.tenorMo = modern.NormalizeBondTenor(bc.TenorMonths)
				cur.matTick = bc.MaturityTick
				if bc.MoratoriumUntilTick > cur.morUntil {
					cur.morUntil = bc.MoratoriumUntilTick
				}
				cur.haircuts += bc.HaircutCount
				bondByCountry[bc.CountryID] = cur
			}
		}
	}
	bonds := make([]BondRow, 0, 6)
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
		if !ok {
			continue
		}
		pRate := cEnt.BaseStats["modern:stat:policy_rate"]
		held := bondByCountry[cid]
		bonds = append(bonds, BondRow{
			CountryID:           cid,
			CountryName:         e.RenderTextRef(lang, cEnt.NameRef),
			ISO3:                cc.ISO3,
			Currency:            cc.Currency,
			Symbol:              e.currencySymbol(cc.Currency),
			PolicyRate:          pRate,
			LiveYield1Y:         modern.LiveSovereignBondYield(ws, e.Components, cid, 12),
			LiveYield5Y:         modern.LiveSovereignBondYield(ws, e.Components, cid, 60),
			LiveYield10Y:        modern.LiveSovereignBondYield(ws, e.Components, cid, 120),
			OwnedPrincipal:      held.principal,
			OwnedMarketValue:    held.mv,
			CouponRate:          held.couponRate,
			TenorMonths:         held.tenorMo,
			MaturityTick:        held.matTick,
			MoratoriumUntilTick: held.morUntil,
			HaircutCount:        held.haircuts,
			BondEntityID:        held.id,
		})
	}

	// Active debt contracts.
	var debts []DebtRow
	if actorID != 0 {
		for _, c := range ws.Contracts.ActiveOutflows() {
			if c.Payer == actorID && (c.Priority == kernel.PrioritySecuredDebt || c.Priority == kernel.PriorityUnsecuredDebt) {
				kindLabel := debtKindLabel(lang, c.Kind)
				if strings.HasPrefix(c.Kind, "student_loan") {
					if lbl := e.lookupLocaleFirst(lang, "modern.loan.kind.student"); lbl != "" {
						kindLabel = lbl
					}
				} else if c.Kind == "personal_loan" {
					if lbl := e.lookupLocaleFirst(lang, "modern.loan.kind.personal"); lbl != "" {
						kindLabel = lbl
					}
				}
				debts = append(debts, DebtRow{
					ContractID:   c.ID,
					Kind:         c.Kind,
					KindLabel:    kindLabel,
					MonthlyAmt:   c.Amount,
					Arrears:      c.ArrearsAmount,
					Currency:     c.Resource,
					Symbol:       e.currencySymbol(c.Resource),
					MissedStreak: c.MissedStreak,
				})
			}
		}
	}

	var cdQuotes []CDQuoteRow
	var offshoreUSD kernel.Amount
	var offshoreRate float64
	var offshoreEligible bool
	var angelOffers []AngelOfferDTO
	var lpOffers []LPFundOfferDTO
	var activeAngels []AngelHoldingDTO
	var activeLPs []LPFundHoldingDTO
	var angelAccredited, lpQualified bool
	var investorContacts int
	if actorEnt := ws.Entities.Get(actorID); actorEnt != nil {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actorEnt, e.Components, modern.CompPerson); okPC {
			var resCity *modern.CityComponent
			if ciEnt := ws.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
				if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](ciEnt, e.Components, modern.CompCity); okCi {
					resCity = &ci
				}
			}
			var resCC *modern.CountryComponent
			policyRate := 0.04
			localCcy := kernel.ReserveCurrency
			if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
				policyRate = cEnt.BaseStats["modern:stat:policy_rate"]
				if rcc, okRC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okRC {
					resCC = &rcc
					if rcc.Currency != "" {
						localCcy = rcc.Currency
					}
				}
			}
			var carPtr *modern.CareerComponent
			if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actorEnt, e.Components, modern.CompCareer); okCar {
				carPtr = &car
			}
			agg := modern.AggregateActorItemEffects(ws, e.Components, e.Bundle, actorID, resCity, resCC, &pc, carPtr)
			for _, tenor := range []int{3, 12, 36} {
				cdQuotes = append(cdQuotes, CDQuoteRow{
					TenorMonths:     tenor,
					AnnualRate:      modern.ComputeCDAnnualRate(policyRate, tenor, agg.WealthYieldBonusBps),
					EarlyPenaltyPct: float64(modern.CDEarlyPenaltyBps(tenor)) / 100.0,
				})
			}
			offshoreUSD = pc.OffshoreBalanceUSD
			offshoreEligible = pc.OffshoreBalanceUSD >= modern.OffshorePrivateBankMinUSD
			offshoreRate = modern.OffshorePrivateBankYieldRate(pc.OffshoreJurisdiction, agg.WealthYieldBonusBps)

			_, hasAngel, hasVC, invCnt := modern.ComputeInvestorEdge(ws, actorID)
			investorContacts = invCnt
			nwUSD := e.NetWorthUSD(actorID)
			rs := modern.ActiveRuleset(e.Bundle)
			angelAccredited = nwUSD >= rs.EffectiveAngelMinNetWorth() || hasAngel
			lpQualified = nwUSD >= rs.EffectiveLPMinNetWorth() || hasVC
			for _, o := range modern.GenerateDeterministicAngelOffers(ws, e.Components, actorID, ws.Clock.Tick) {
				minLoc := modern.ConvertCurrencyFX(ws, o.MinTicketUSD, kernel.ReserveCurrency, localCcy)
				maxLoc := modern.ConvertCurrencyFX(ws, o.MaxTicketUSD, kernel.ReserveCurrency, localCcy)
				dealName := pickLangLocal(lang, o.DealNameEN, o.DealNameRU)
				if o.DealNameKey != "" {
					dealName = e.RenderTextRef(lang, kernel.NewTextRef(o.DealNameKey, nil))
				}
				angelOffers = append(angelOffers, AngelOfferDTO{
					Slot:           o.Slot,
					DealName:       dealName,
					SectorID:       o.SectorID,
					SectorText:     e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+o.SectorID, nil)),
					MaturityMonths: o.MaturityMonths,
					MinTicketLocal: minLoc,
					MinTicketText:  e.FormatDisplayMoney(minLoc, localCcy),
					MaxTicketLocal: maxLoc,
					MaxTicketText:  e.FormatDisplayMoney(maxLoc, localCcy),
					MinTicketUSD:   o.MinTicketUSD,
					MaxTicketUSD:   o.MaxTicketUSD,
					TechWaveBonus:  o.TechWaveBonus,
					InvestorEdge:   o.InvestorEdge,
				})
			}
			for _, o := range modern.GenerateDeterministicLPOffers(ws, e.Components, actorID, ws.Clock.Tick) {
				minLoc := modern.ConvertCurrencyFX(ws, o.MinCommitUSD, kernel.ReserveCurrency, localCcy)
				maxLoc := modern.ConvertCurrencyFX(ws, o.MaxCommitUSD, kernel.ReserveCurrency, localCcy)
				fundName := pickLangLocal(lang, o.FundNameEN, o.FundNameRU)
				if o.FundNameKey != "" {
					fundName = e.RenderTextRef(lang, kernel.NewTextRef(o.FundNameKey, nil))
				}
				lpOffers = append(lpOffers, LPFundOfferDTO{
					Slot:           o.Slot,
					FundName:       fundName,
					Strategy:       o.Strategy,
					StrategyText:   e.RenderTextRef(lang, kernel.NewTextRef("modern.lp.strategy."+o.Strategy, nil)),
					SectorID:       o.SectorID,
					SectorText:     e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+o.SectorID, nil)),
					LockupMonths:   o.LockupMonths,
					MinCommitLocal: minLoc,
					MinCommitText:  e.FormatDisplayMoney(minLoc, localCcy),
					MaxCommitLocal: maxLoc,
					MaxCommitText:  e.FormatDisplayMoney(maxLoc, localCcy),
					MinCommitUSD:   o.MinCommitUSD,
					MaxCommitUSD:   o.MaxCommitUSD,
					InitialCallPct: int(modern.LPInitialCallBps / 100),
					TechWaveBonus:  o.TechWaveBonus,
				})
			}
			for _, a := range pc.AngelInvestments {
				mLeft := 0
				if a.Status == modern.PrivateWealthStatusActive && a.MaturityTick > ws.Clock.Tick {
					mLeft = int(a.MaturityTick - ws.Clock.Tick)
				}
				stText := pickLangLocal(lang, "Locked", "В работе")
				switch a.Status {
				case modern.PrivateWealthStatusExited:
					stText = pickLangLocal(lang, "Exited", "Выход")
				case modern.PrivateWealthStatusWrittenOff:
					stText = pickLangLocal(lang, "Written off", "Списано")
				}
				dealName := pickLangLocal(lang, a.DealNameEN, a.DealNameRU)
				if a.DealNameKey != "" {
					dealName = e.RenderTextRef(lang, kernel.NewTextRef(a.DealNameKey, nil))
				}
				activeAngels = append(activeAngels, AngelHoldingDTO{
					ID:            a.ID,
					DealName:      dealName,
					SectorID:      a.SectorID,
					SectorText:    e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+a.SectorID, nil)),
					Currency:      a.Currency,
					InvestedLocal: a.InvestedLocal,
					InvestedText:  e.FormatDisplayMoney(a.InvestedLocal, a.Currency),
					PayoutText:    e.FormatDisplayMoney(a.ExitPayoutLocal, a.Currency),
					Status:        a.Status,
					StatusText:    stText,
					MonthsLeft:    mLeft,
					ExitMultiple:  a.ExitMultiple,
				})
			}
			for _, lp := range pc.LPFundCommitments {
				mLeft := 0
				if lp.Status == modern.PrivateWealthStatusActive && lp.MaturityTick > ws.Clock.Tick {
					mLeft = int(lp.MaturityTick - ws.Clock.Tick)
				}
				stText := pickLangLocal(lang, "Active", "Активен")
				if lp.Status == modern.PrivateWealthStatusMatured {
					stText = pickLangLocal(lang, "Matured", "Погашен")
				}
				fundName := pickLangLocal(lang, lp.FundNameEN, lp.FundNameRU)
				if lp.FundNameKey != "" {
					fundName = e.RenderTextRef(lang, kernel.NewTextRef(lp.FundNameKey, nil))
				}
				activeLPs = append(activeLPs, LPFundHoldingDTO{
					ID:                 lp.ID,
					FundName:           fundName,
					Strategy:           lp.Strategy,
					StrategyText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.lp.strategy."+lp.Strategy, nil)),
					SectorID:           lp.SectorID,
					Currency:           lp.Currency,
					CommittedText:      e.FormatDisplayMoney(lp.CommittedLocal, lp.Currency),
					CalledText:         e.FormatDisplayMoney(lp.CalledLocal, lp.Currency),
					NAVText:            e.FormatDisplayMoney(lp.CurrentNAVLocal, lp.Currency),
					DistributedText:    e.FormatDisplayMoney(lp.DistributedLocal, lp.Currency),
					Status:             lp.Status,
					StatusText:         stText,
					MonthsLeft:         mLeft,
					RemainingCalls:     lp.RemainingCalls,
					DilutionPenaltyPct: float64(lp.DilutionPenaltyBps) / 100.0,
				})
			}
		}
	}

	var ytdRealizedPnL, lossCF kernel.Amount
	var foID kernel.EntityID
	var ytdGain, ytdLoss kernel.Amount
	var taxYear, washLocks int
	if actorID != 0 {
		if actorEnt := ws.Entities.Get(actorID); actorEnt != nil {
			if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actorEnt, e.Components, modern.CompPerson); okP {
				foID = pc.FamilyOfficeID
				localCcy := ws.ReserveCurrency()
				if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
					if cc, okC, _ := kernel.BorrowComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okC && cc.Currency != "" {
						localCcy = cc.Currency
					}
				}
				if pc.TaxLedger != nil {
					taxYear = pc.TaxLedger.TaxYear
					washLocks = len(pc.TaxLedger.WashSaleLocks)
					sumTaxMap := func(m map[kernel.ResourceID]kernel.Amount) kernel.Amount {
						keys := make([]kernel.ResourceID, 0, len(m))
						for ccy := range m {
							keys = append(keys, ccy)
						}
						slices.Sort(keys)
						var total kernel.Amount
						for _, ccy := range keys {
							total += modern.ConvertCurrencyFX(ws, m[ccy], ccy, localCcy)
						}
						return total
					}
					ytdGain = sumTaxMap(pc.TaxLedger.YTDRealizedGain)
					ytdLoss = sumTaxMap(pc.TaxLedger.YTDRealizedLoss)
					ytdRealizedPnL += ytdGain - ytdLoss
					lossCF += sumTaxMap(pc.TaxLedger.LossCarryforward)
				}
			}
		}
	}

	return MarketsView{
		Equities:                    equities,
		Bonds:                       bonds,
		Debts:                       debts,
		Deposits:                    deposits,
		CDQuotes:                    cdQuotes,
		OffshoreBalanceUSD:          offshoreUSD,
		OffshoreAnnualRate:          offshoreRate,
		OffshorePrivateBankEligible: offshoreEligible,
		AngelOffers:                 angelOffers,
		LPOffers:                    lpOffers,
		ActiveAngels:                activeAngels,
		ActiveLPs:                   activeLPs,
		AngelAccredited:             angelAccredited,
		LPQualified:                 lpQualified,
		InvestorContactCount:        investorContacts,
		YTDRealizedPnLLocal:         ytdRealizedPnL,
		YTDRealizedGainLocal:        ytdGain,
		YTDRealizedLossLocal:        ytdLoss,
		TaxYear:                     taxYear,
		WashSaleLocksCount:          washLocks,
		LossCarryforwardLocal:       lossCF,
		FamilyOfficeID:              foID,
	}
}

// QueryCharacter projects Tab 3 (Character, Career, and Items).
type AssetLiquidationPreset struct {
	PresetKey   string
	Label       string
	Millis      int64
	GrossLocal  kernel.Amount
	GrossText   string
	LockedClamp bool
}

// AssetLiquidationView projects sellable shares, IPO/collateral locks, and batch-liquidation totals.
type AssetLiquidationView struct {
	MarketID                 kernel.EntityID
	AssetName                string
	Ticker                   string
	Currency                 kernel.ResourceID
	OwnedSharesMillis        int64
	MaxSellableMillis        int64
	LockReason               string
	LockMonthsLeft           int
	LockBadgeText            string
	Presets                  []AssetLiquidationPreset
	AllHoldingsSellableCount int
	AllHoldingsGrossLocal    kernel.Amount
	AllHoldingsGrossText     string
}

// QueryAssetLiquidationOptions computes safe selling presets (1 share/remainder, 25%, 50%, Max Sellable)
// clamped against 6m IPO founder lockups and SBLOC 50% LTV collateral floors, plus Sell All totals.
func (e *Engine) QueryAssetLiquidationOptions(lang string, marketID kernel.EntityID) AssetLiquidationView {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	v := AssetLiquidationView{
		MarketID: marketID,
		Currency: kernel.ReserveCurrency,
	}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return v
	}
	ws := e.State
	actorID := ws.ActiveActorID

	// Compute portfolio-wide sellable holdings above lockups/collateral floors.
	_, _, _, resCC, geoErr := e.activeActorContext(ws)
	portCcy := kernel.ReserveCurrency
	if geoErr == nil && resCC.Currency != "" {
		portCcy = resCC.Currency
	}
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mEnt := ws.Entities.Get(mid)
		if mEnt == nil || !mEnt.Alive {
			continue
		}
		mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, e.Components, modern.CompMarket)
		if !okM || mc.Price <= 0 {
			continue
		}
		maxM, _, _ := ComputeMaxSellableAssetMillis(ws, e.Components, actorID, mid)
		if maxM <= 0 {
			continue
		}
		if gross, gErr := kernel.MulDiv(mc.Price, maxM, 1000); gErr == nil && gross > 0 {
			v.AllHoldingsSellableCount++
			v.AllHoldingsGrossLocal += modern.ConvertCurrencyFX(ws, gross, mc.Currency, portCcy)
		}
	}
	v.AllHoldingsGrossText = e.FormatDisplayMoney(v.AllHoldingsGrossLocal, portCcy)

	if marketID == 0 {
		return v
	}
	mEnt := ws.Entities.Get(marketID)
	if mEnt == nil || !mEnt.Alive {
		return v
	}
	mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, e.Components, modern.CompMarket)
	if !okM {
		return v
	}
	v.AssetName = e.RenderTextRef(lang, mEnt.NameRef)
	v.Ticker = mc.Ticker
	v.Currency = mc.Currency

	var ownedMillis int64
	for _, rid := range ws.Graph.FindBetween(actorID, marketID, kernel.RelOwns) {
		rel := ws.Graph.Get(rid)
		if rel == nil {
			continue
		}
		m := int64(math.Round(rel.Meta["qty_millis"]))
		if m <= 0 {
			m = int64(math.Round(rel.Meta["qty"])) * 1000
		}
		ownedMillis += m
	}
	v.OwnedSharesMillis = ownedMillis

	maxSell, lockReason, lockMo := ComputeMaxSellableAssetMillis(ws, e.Components, actorID, marketID)
	v.MaxSellableMillis = maxSell
	v.LockReason = lockReason
	v.LockMonthsLeft = lockMo
	switch lockReason {
	case "ipo_lockup":
		v.LockBadgeText = pick(
			fmt.Sprintf("IPO Lockup (%dm left)", lockMo),
			fmt.Sprintf("Блокировка IPO (ещё %d мес.)", lockMo),
		)
	case "sbloc_collateral":
		v.LockBadgeText = pick(
			"Clamped to SBLOC 50% LTV collateral headroom",
			"Ограничено залогом портфеля (макс. 50% LTV)",
		)
	}

	if ownedMillis <= 0 {
		return v
	}
	makePreset := func(key, label string, rawMillis int64, clamped bool) AssetLiquidationPreset {
		m := rawMillis
		if m > maxSell {
			m = maxSell
			clamped = true
		}
		if m < 0 {
			m = 0
		}
		var gross kernel.Amount
		if mc.Price > 0 && m > 0 {
			if g, errG := kernel.MulDiv(mc.Price, m, 1000); errG == nil {
				gross = g
			}
		}
		return AssetLiquidationPreset{
			PresetKey:   key,
			Label:       label,
			Millis:      m,
			GrossLocal:  gross,
			GrossText:   e.FormatDisplayMoney(gross, mc.Currency),
			LockedClamp: clamped || (maxSell < ownedMillis && m == maxSell),
		}
	}

	if ownedMillis < 1000 {
		remLabel := fmt.Sprintf("Remainder (%.3f sh.)", float64(ownedMillis)/1000.0)
		if ru {
			remLabel = fmt.Sprintf("Остаток (%.3f шт.)", float64(ownedMillis)/1000.0)
		}
		v.Presets = append(v.Presets, makePreset("remainder", remLabel, ownedMillis, false))
	} else {
		oneLabel := pick("1 share", "1 акция")
		v.Presets = append(v.Presets, makePreset("1_share", oneLabel, 1000, false))
		p25 := max((ownedMillis*25)/100, 1)
		p50 := max((ownedMillis*50)/100, 1)
		v.Presets = append(v.Presets, makePreset("25_pct", "25%", p25, false))
		v.Presets = append(v.Presets, makePreset("50_pct", "50%", p50, false))
		maxLabel := fmt.Sprintf("Max Sellable (%.2f sh.)", float64(maxSell)/1000.0)
		if ru {
			maxLabel = fmt.Sprintf("Макс. к продаже (%.2f шт.)", float64(maxSell)/1000.0)
		}
		v.Presets = append(v.Presets, makePreset("max_sellable", maxLabel, maxSell, maxSell < ownedMillis))
	}
	return v
}

// LifestyleOptionRow projects one selectable tier inside LifestyleModal [S].
