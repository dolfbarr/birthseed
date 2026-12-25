package markets

import (
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const (
	statGDPGrowth    kernel.StatID = "modern:stat:gdp_growth"
	statInflation    kernel.StatID = "modern:stat:inflation"
	statPolicyRate   kernel.StatID = "modern:stat:policy_rate"
	maxHistoryLength               = 24
	minEquityPrice   kernel.Amount = 100
)

// System reprices sector equities, executes quarterly ex-dividend drops, updates city real-estate indices,
// and rescales market price histories atomically on currency redenomination.
// Completely stateless across reloads: previous policy rates are persisted inside CountryComponent.PrevPolicyRate.
type System struct {
	CapitalMarketsPoolID kernel.EntityID
}

func New(capitalMarketsPoolID kernel.EntityID) *System {
	return &System{
		CapitalMarketsPoolID: capitalMarketsPoolID,
	}
}

func (*System) Name() string        { return "markets" }
func (*System) Phase() kernel.Phase { return kernel.PhaseMarkets }

// Subscribe wires EventBus handlers for atomic currency redenomination and sanctions shocks.
func (s *System) Subscribe(bus *kernel.EventBus) {
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
	bus.Subscribe(modern.EventSanctionsImposed, s.onSanctions)
	bus.Subscribe(modern.EventSecretExposed, s.onSecretExposed)
}

func (s *System) onRedenominate(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.CurrencyRedenominatedPayload)
	if !ok || p.Factor <= 1 {
		return nil
	}
	for _, mid := range ctx.State.Entities.ByKind(kernel.KindMarket) {
		ent := ctx.State.Entities.Get(mid)
		mc, has, err := kernel.GetComponent[modern.MarketComponent](ent, ctx.Components, modern.CompMarket)
		if err != nil || !has || mc.Currency != p.Currency {
			continue
		}
		if v, err := kernel.MulDiv(mc.Price, 1, p.Factor); err == nil {
			mc.Price = maxAmount(v, minEquityPrice)
		}
		if v, err := kernel.MulDiv(mc.PrevPrice, 1, p.Factor); err == nil {
			mc.PrevPrice = maxAmount(v, minEquityPrice)
		}
		if v, err := kernel.MulDiv(mc.QuarterlyDividend, 1, p.Factor); err == nil {
			mc.QuarterlyDividend = v
		}
		for i := range mc.History {
			if v, err := kernel.MulDiv(mc.History[i], 1, p.Factor); err == nil {
				mc.History[i] = maxAmount(v, minEquityPrice)
			}
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompMarket, mc); err != nil {
			return err
		}
	}
	return nil
}

func (*System) onSanctions(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.SanctionsImposedPayload)
	if !ok {
		return nil
	}
	// One-time valuation shock (-8% * Severity) to equities domiciled in the sanctioned country (v1.4.0).
	if p.Severity > 0 {
		shockBps := int64(math.Round(kernel.Clamp(p.Severity*0.08, 0.0, 0.15) * 10_000.0))
		if shockBps > 0 {
			for _, mid := range ctx.State.Entities.ByKind(kernel.KindMarket) {
				mEnt := ctx.State.Entities.Get(mid)
				if mEnt == nil || !mEnt.Alive {
					continue
				}
				mc, has, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket)
				if !has || mc.CountryID != p.ToCountryID || mc.Price <= minEquityPrice {
					continue
				}
				if np, err := kernel.MulDiv(mc.Price, 10_000-shockBps, 10_000); err == nil {
					mc.Price = maxAmount(np, minEquityPrice)
					_ = kernel.SetComponent(mEnt, ctx.Components, modern.CompMarket, mc)
				}
			}
		}
	}
	return ctx.State.Modifiers.Add(kernel.Modifier{
		ID:        fmt.Sprintf("sanction_gdp_%d_%d", p.FromCountryID, p.ToCountryID),
		EntityID:  p.ToCountryID,
		Stat:      statGDPGrowth,
		Op:        kernel.ModAdd,
		Value:     -0.02 * p.Severity,
		Source:    kernel.NewTextRef("modern.cause.sanctions", map[string]kernel.ParamValue{"From": kernel.EntityParam(p.FromCountryID)}),
		ExpiresAt: ctx.State.Clock.Tick + 12,
	})
}

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	isQuarter := ws.Clock.Tick > 0 && ws.Clock.IsQuarterBoundary(ws.Clock.Tick)
	isYear := ws.Clock.Tick > 0 && ws.Clock.Tick%12 == 0
	_, mr, _ := modern.FindMacroRegime(ws, ctx.Components)

	// Draw deterministic global and per-country equity factors once per tick (sorted order).
	mktRNG := kernel.NewRNG(1, 1)
	kernel.SplitRNGInto(mktRNG, ws.Seed, "mkt_glob", 0, ws.Clock.Tick)
	zGlobal := mktRNG.NormFloat64()
	countryIDs := ws.Entities.ByKind(kernel.KindCountry)
	popByCountry := make(map[kernel.EntityID]int64, len(countryIDs))
	for _, cityID := range ws.Entities.ByKind(kernel.KindCity) {
		if cEnt := ws.Entities.Get(cityID); cEnt != nil && cEnt.Alive {
			if ci, hasCI, _ := kernel.BorrowComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); hasCI && ci.Population > 0 {
				popByCountry[ci.CountryID] += ci.Population
			}
		}
	}
	countryZ := make(map[kernel.EntityID]float64, len(countryIDs))
	var globalGDPSum, globalCPISum, globalDeltaRateSum float64
	var globalMacroWeight float64
	var euGDPSum, euCPISum, euDeltaRateSum, euMacroWeight float64
	for _, cid := range countryIDs {
		kernel.SplitRNGInto(mktRNG, ws.Seed, "mkt_cty", cid, ws.Clock.Tick)
		countryZ[cid] = mktRNG.NormFloat64()
		if cEnt := ws.Entities.Get(cid); cEnt != nil && cEnt.Alive {
			if cc, hasCC, cErr := kernel.BorrowComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); cErr == nil && hasCC {
				pop := float64(popByCountry[cid])
				if pop <= 0 {
					pop = float64(max(cc.AnnualBirths*60, 1_000_000))
				}
				gdpPC := cc.GDPPerCapitaUSD
				if gdpPC <= 0 {
					gdpPC = 5_000.0
				}
				w := math.Max(1.0, (gdpPC*pop)/1e9)
				cGDP := cEnt.BaseStats[statGDPGrowth]
				cCPI := cEnt.BaseStats[statInflation]
				cRate := cEnt.BaseStats[statPolicyRate]
				cPrev := cRate
				if cc.PrevPolicyRate > 0 {
					cPrev = cc.PrevPolicyRate
				}
				cDelta := cRate - cPrev
				globalGDPSum += cGDP * w
				globalCPISum += cCPI * w
				globalDeltaRateSum += cDelta * w
				globalMacroWeight += w
				if cc.Currency == "eur" {
					euGDPSum += cGDP * w
					euCPISum += cCPI * w
					euDeltaRateSum += cDelta * w
					euMacroWeight += w
				}
			}
		}
	}
	globalGDP, globalCPI, globalDeltaRate := 0.024, 0.028, 0.0
	if globalMacroWeight > 0 {
		globalGDP = globalGDPSum / globalMacroWeight
		globalCPI = globalCPISum / globalMacroWeight
		globalDeltaRate = globalDeltaRateSum / globalMacroWeight
	}
	euGDP, euCPI, euDeltaRate := globalGDP, globalCPI, globalDeltaRate
	if euMacroWeight > 0 {
		euGDP = euGDPSum / euMacroWeight
		euCPI = euCPISum / euMacroWeight
		euDeltaRate = euDeltaRateSum / euMacroWeight
	}

	// Pre-aggregate per-(CountryID, SectorID) live AI firm fundamentals for sector equity coupling (v2.18.0 V2230 §2.3).
	type sectorFundAgg struct {
		firmCount     int
		distressCount int
		ebitdaSum     float64
		prevEBITDASum float64
	}
	type sectorKey struct {
		countryID kernel.EntityID
		sectorID  string
	}
	firmAgg := make(map[sectorKey]*sectorFundAgg)
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fEnt := ws.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		fc, okF, _ := kernel.BorrowComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
		if !okF || fc.SectorID == "" || fc.CityID == 0 {
			continue
		}
		var fCountryID kernel.EntityID
		if cEnt := ws.Entities.Get(fc.CityID); cEnt != nil {
			if ci, okCi, _ := kernel.BorrowComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); okCi {
				fCountryID = ci.CountryID
			}
		}
		if fCountryID == 0 {
			continue
		}
		k := sectorKey{countryID: fCountryID, sectorID: fc.SectorID}
		agg := firmAgg[k]
		if agg == nil {
			agg = &sectorFundAgg{}
			firmAgg[k] = agg
		}
		agg.firmCount++
		if fc.DistressStreak > 0 {
			agg.distressCount++
		}
		if n := len(fc.TrailingEBITDA); n >= 1 {
			agg.ebitdaSum += float64(fc.TrailingEBITDA[n-1])
			if n >= 2 {
				agg.prevEBITDASum += float64(fc.TrailingEBITDA[n-2])
			} else {
				agg.prevEBITDASum += float64(fc.TrailingEBITDA[n-1])
			}
		}
	}
	var twBoosts [8]float64
	if twIDs := ws.Entities.ByDef("modern:pool:techwaves"); len(twIDs) > 0 {
		if twEnt := ws.Entities.Get(twIDs[0]); twEnt != nil && twEnt.Alive {
			if tw, okTW, _ := kernel.BorrowComponent[modern.TechWavesComponent](twEnt, ctx.Components, modern.CompTechWaves); okTW {
				for _, w := range tw.Waves {
					if w.Phase != modern.WavePhaseBoom && w.Phase != modern.WavePhaseEmerging {
						continue
					}
					mag := 0.012
					if w.Phase == modern.WavePhaseBoom {
						mag = 0.025
					}
					if idx := modern.SectorIndex(w.BoostSectorID); idx >= 0 {
						twBoosts[idx] += mag
					}
					if idx := modern.SectorIndex(w.DisruptSectorID); idx >= 0 {
						twBoosts[idx] -= mag * 0.50
					}
				}
			}
		}
	}
	histOv := modern.HistoricalMacroOverlay(ws.Clock.Year(ws.Clock.Tick), ws.Clock.Calendar.StartYear)

	// 1. Reprice sector equities & handle quarterly ex-dividend drop.
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		ent := ws.Entities.Get(mid)
		if ent == nil || !ent.Alive {
			continue
		}
		mc, ok, err := kernel.GetComponent[modern.MarketComponent](ent, ctx.Components, modern.CompMarket)
		if err != nil || !ok {
			continue
		}
		ac := modern.NormalizeMarketAssetClass(mc)
		countryEnt := ws.Entities.Get(mc.CountryID)
		gdp := globalGDP
		cpi := globalCPI
		deltaRate := globalDeltaRate
		if countryEnt == nil && mc.Currency == "eur" {
			gdp = euGDP
			cpi = euCPI
			deltaRate = euDeltaRate
		}
		var iso3 string
		countryZVal := zGlobal
		if countryEnt != nil {
			gdp = countryEnt.BaseStats[statGDPGrowth]
			cpi = countryEnt.BaseStats[statInflation]
			rate := countryEnt.BaseStats[statPolicyRate]
			prevRate := rate
			if cc, hasCC, cErr := kernel.BorrowComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry); cErr == nil && hasCC {
				iso3 = cc.ISO3
				if cc.PrevPolicyRate > 0 {
					prevRate = cc.PrevPolicyRate
				}
			}
			deltaRate = rate - prevRate
			countryZVal = countryZ[mc.CountryID]
		} else if ac == modern.AssetClassSectorEquity || ac == modern.AssetClassCompanyIPO {
			continue
		}

		defVol, defDiv := modern.DefaultSectorVolAndDiv(mc.SectorID)
		vol := mc.Volatility
		if vol <= 0 {
			vol = defVol
		}
		divYieldBase := mc.DividendYieldBase
		if divYieldBase <= 0 && !modern.IsNonDividendAssetClass(ac) {
			divYieldBase = defDiv
		}
		if modern.IsNonDividendAssetClass(ac) {
			divYieldBase = 0
			mc.QuarterlyDividend = 0
		}

		_, hasEnergy := modern.HasActiveShock(mr, modern.ShockEnergy, mc.CountryID)
		_, hasCredit := modern.HasActiveShock(mr, modern.ShockCreditCrisis, mc.CountryID)
		_, hasTradeWar := modern.HasActiveShock(mr, modern.ShockTradeWar, mc.CountryID)

		volMult := histOv.VolatilityMult
		if volMult <= 0 {
			volMult = 1.0
		}
		if hasCredit {
			volMult += 0.75
		}
		if hasEnergy {
			volMult += 0.35
		}
		sigmaEff := vol * volMult

		kernel.SplitRNGInto(mktRNG, ws.Seed, "mkt_idio", mid, ws.Clock.Tick)
		zIdio := mktRNG.NormFloat64()
		noiseFactor := 0.45*zGlobal + 0.45*countryZVal + 0.771*zIdio
		noiseCap := 0.22
		retMin, retMax := -0.28, 0.25
		switch ac {
		case modern.AssetClassIndexETF:
			noiseFactor = 0.65*zGlobal + 0.30*countryZVal + 0.25*zIdio
			noiseCap = 0.16
		case modern.AssetClassBalancedFund:
			noiseFactor = 0.50*zGlobal + 0.25*countryZVal + 0.18*zIdio
			noiseCap = 0.10
		case modern.AssetClassTargetDate:
			noiseFactor = 0.55*zGlobal + 0.25*countryZVal + 0.20*zIdio
			noiseCap = 0.12
		case modern.AssetClassREIT:
			noiseFactor = 0.35*zGlobal + 0.50*countryZVal + 0.40*zIdio
			noiseCap = 0.16
		case modern.AssetClassCompanyStock:
			noiseFactor = 0.35*zGlobal + 0.35*countryZVal + 0.95*zIdio
			noiseCap = 0.26
		case modern.AssetClassGold:
			noiseFactor = 0.40*zGlobal + 0.65*zIdio
			noiseCap = 0.18
		case modern.AssetClassCrypto:
			noiseFactor = 0.55*zGlobal + 0.80*zIdio
			noiseCap = 0.42
			retMin, retMax = -0.55, 0.55
		}
		noise := kernel.Clamp(sigmaEff*noiseFactor, -noiseCap, noiseCap)

		var shockDrift float64
		if hasEnergy {
			switch ac {
			case modern.AssetClassGold:
				shockDrift += 0.015
			case modern.AssetClassCommodity:
				shockDrift += 0.055
			default:
				if mc.SectorID == "energy" && modern.ActiveRuleset(ctx.Catalog).IsEnergyExporter(iso3) {
					shockDrift += 0.015
				}
			}
		}
		if hasCredit {
			switch ac {
			case modern.AssetClassGold:
				shockDrift += 0.030
			case modern.AssetClassCrypto:
				shockDrift -= 0.075
			default:
				if mc.SectorID == "finance" {
					shockDrift -= 0.018
				} else {
					shockDrift -= 0.012
				}
			}
		}
		if hasTradeWar {
			switch {
			case ac == modern.AssetClassCommodity:
				shockDrift += 0.015
			case mc.SectorID == "defense":
				shockDrift += 0.008
			case mc.SectorID == "consumer":
				shockDrift -= 0.004
			}
		}

		// v2.18.0 H5: 8x8 Leontief I-O sector output shock propagation + AI firm fundamentals + Order-Flow price impact.
		var leontiefDrift, firmFundDrift, flowImpact, eraDrift float64
		if ac != modern.AssetClassGold && ac != modern.AssetClassCommodity && ac != modern.AssetClassCrypto {
			eraDrift = histOv.EquityAnnualDelta / 12.0
			switch ac {
			case modern.AssetClassBalancedFund:
				eraDrift *= 0.60
			case modern.AssetClassTargetDate:
				yrsElapsed := float64(ws.Clock.Tick) / 12.0
				eqWeight := kernel.Clamp(0.85-yrsElapsed*0.015, 0.40, 0.85)
				eraDrift *= eqWeight
			}
		}
		if secIdx := modern.SectorIndex(mc.SectorID); secIdx >= 0 {
			_, hasHBoom := modern.HasActiveShock(mr, modern.ShockHousingBoom, mc.CountryID)
			_, hasHBust := modern.HasActiveShock(mr, modern.ShockHousingBust, mc.CountryID)
			ioOut := modern.PropagateLeontiefSectorShocks(
				hasEnergy, modern.ActiveRuleset(ctx.Catalog).IsEnergyExporter(iso3),
				hasTradeWar, hasCredit, hasHBoom, hasHBust, 0.0, twBoosts,
			)
			leontiefDrift = kernel.Clamp(ioOut[secIdx]/12.0, -0.012, 0.012)
		}
		if mc.CountryID != 0 && (ac == modern.AssetClassSectorEquity || ac == modern.AssetClassCompanyStock) {
			if agg := firmAgg[sectorKey{countryID: mc.CountryID, sectorID: mc.SectorID}]; agg != nil && agg.firmCount > 0 {
				distressFrac := float64(agg.distressCount) / float64(agg.firmCount)
				ebitdaGrowth := 0.0
				if math.Abs(agg.prevEBITDASum) > 1000 {
					ebitdaGrowth = kernel.Clamp((agg.ebitdaSum-agg.prevEBITDASum)/math.Abs(agg.prevEBITDASum), -0.30, 0.30)
				}
				firmFundDrift = kernel.Clamp(ebitdaGrowth*0.035-distressFrac*0.012, -0.015, 0.015)
			}
		}
		if ac == modern.AssetClassREIT {
			_, hasHBoom := modern.HasActiveShock(mr, modern.ShockHousingBoom, mc.CountryID)
			_, hasHBust := modern.HasActiveShock(mr, modern.ShockHousingBust, mc.CountryID)
			if hasHBoom {
				shockDrift += 0.008
			}
			if hasHBust {
				shockDrift -= 0.014
			}
		}
		if mc.TickSignedFlowUSD != 0 && mc.MarketDepthUSD > 0 {
			flowRatio := float64(mc.TickSignedFlowUSD) / float64(mc.MarketDepthUSD)
			flowImpact = kernel.Clamp(flowRatio*0.08, -0.04, 0.04)
		}

		// Two-factor macro return + asset-class ERP + Leontief/firm/flow/era couplings + idiosyncratic vol.
		erpMonthly := modern.AssetClassAnnualERP(ac) / 12.0
		ret := erpMonthly + (gdp*mc.Beta)/12.0 - mc.RateSensitivity*deltaRate + (mc.InflationPassthrough*cpi)/12.0 + shockDrift + leontiefDrift + firmFundDrift + flowImpact + eraDrift + noise
		ret = kernel.Clamp(ret, retMin, retMax)

		mc.PrevPrice = mc.Price
		scaledBps := int64(math.Round((1.0 + ret) * 10_000.0))
		nextPrice, err := kernel.MulDiv(mc.Price, scaledBps, 10_000)
		if err != nil || nextPrice < minEquityPrice {
			nextPrice = minEquityPrice
		}
		mc.Price = nextPrice

		// Quarterly dividend payout + strict ex-dividend price drop (P_ex = P_cum - D).
		// Skip synthetic dividend minting for live post-IPO KindBusiness listings (business.System pays real SFC corporate dividends).
		issuerAlive := false
		if mc.IsCompanyListing && mc.IssuerBusinessID != 0 {
			if bEnt := ws.Entities.Get(mc.IssuerBusinessID); bEnt != nil && bEnt.Alive {
				issuerAlive = true
			}
		}
		if !modern.IsNonDividendAssetClass(ac) && !issuerAlive && isQuarter && mc.QuarterlyDividend > 0 && mc.LastDividendTick < ws.Clock.Tick && mc.Price > minEquityPrice {
			div := mc.QuarterlyDividend
			if div > mc.Price/10 {
				div = mc.Price / 10
			}
			// AUD-11: Never pay dividends that cannot drop ex-dividend price below minEquityPrice (prevents floor free-lunch).
			if maxDroppable := mc.Price - minEquityPrice; div > maxDroppable {
				div = maxDroppable
			}
			if div <= 0 {
				mc.LastDividendTick = ws.Clock.Tick
			} else {
				for _, edge := range ws.Graph.Incoming(mid, kernel.RelOwns) {
					// Record-date rule: shares (including add-on lots) acquired on the current tick do not qualify.
					if edge.CreatedAt >= ws.Clock.Tick || kernel.Tick(math.Round(edge.Meta["last_buy_tick"])) >= ws.Clock.Tick {
						continue
					}
					millis := int64(edge.Meta["qty_millis"])
					if millis <= 0 {
						millis = int64(edge.Meta["qty"]) * 1000
					}
					if millis <= 0 {
						continue
					}
					payout, mErr := kernel.MulDiv(div, millis, 1000)
					if mErr == nil && payout > 0 && s.CapitalMarketsPoolID > 0 {
						if edge.Meta["frozen_by"] > 0 {
							// v1.4.0: Frozen dividends stay escrowed in CapitalMarketsPoolID and accrue on PersonComponent.
							if ownerEnt := ws.Entities.Get(edge.From); ownerEnt != nil && ownerEnt.Alive {
								if opc, okP, _ := kernel.GetComponent[modern.PersonComponent](ownerEnt, ctx.Components, modern.CompPerson); okP {
									if opc.FrozenEscrowByCcy == nil {
										opc.FrozenEscrowByCcy = make(map[kernel.ResourceID]kernel.Amount)
									}
									opc.FrozenEscrowByCcy[mc.Currency] += payout
									_ = kernel.SetComponent(ownerEnt, ctx.Components, modern.CompPerson, opc)
								}
							}
							continue
						}
						// Guard against multi-century compounding int64 overflow on CapitalMarketsPoolID/owner balances while preserving strict SFC conservation.
						const maxSafeAbs = kernel.Amount(math.MaxInt64 / 4)
						poolBal := ws.Ledger.Balance(s.CapitalMarketsPoolID, mc.Currency)
						ownerBal := ws.Ledger.Balance(edge.From, mc.Currency)
						if poolBal <= -maxSafeAbs || ownerBal >= maxSafeAbs {
							continue
						}
						if maxDebit := poolBal + maxSafeAbs; payout > maxDebit {
							payout = maxDebit
						}
						if maxCredit := maxSafeAbs - ownerBal; payout > maxCredit {
							payout = maxCredit
						}
						if payout <= 0 {
							continue
						}
						if tErr := ws.Ledger.Transfer(ws.Clock.Tick, s.CapitalMarketsPoolID, edge.From, mc.Currency, payout, "market:dividend", true); tErr != nil {
							return tErr
						}
						if ownerEnt := ws.Entities.Get(edge.From); ownerEnt != nil && ownerEnt.Alive && ownerEnt.Kind == kernel.KindPerson {
							if opc, okP, _ := kernel.BorrowComponent[modern.PersonComponent](ownerEnt, ctx.Components, modern.CompPerson); okP {
								modern.WithholdCapitalDividendTax(ws, ctx.Components, edge.From, *opc, mc.Currency, payout, mc.CountryID)
							}
						}
					}
				}
				mc.Price = maxAmount(mc.Price-div, minEquityPrice)
				mc.LastDividendTick = ws.Clock.Tick
			}
		}

		// Re-anchor annual dividend yield (cut 40% during contraction or Credit Crisis).
		if modern.IsNonDividendAssetClass(ac) {
			mc.QuarterlyDividend = 0
		} else if isYear || mc.QuarterlyDividend <= 0 {
			divScale := divYieldBase / 4.0
			if gdp < 0.0 || hasCredit {
				divScale *= 0.60
			}
			divBps := int64(math.Round(divScale * 100_000.0))
			if nextDiv, dErr := kernel.MulDiv(mc.Price, divBps, 100_000); dErr == nil {
				mc.QuarterlyDividend = maxAmount(nextDiv, 1)
			}
		}

		// v1.4.0 Trade-pact & tariff export-sector quarterly tilt on trade-exposed sectors.
		if isQuarter && (mc.SectorID == "tech" || mc.SectorID == "industrial" || mc.SectorID == "energy" || mc.SectorID == "consumer") {
			var pactStr, tarStr float64
			for _, e := range ws.Graph.Incoming(mc.CountryID, kernel.RelTradePact) {
				pactStr += e.Strength
			}
			for _, e := range ws.Graph.Incoming(mc.CountryID, kernel.RelTariffs) {
				tarStr += e.Strength
			}
			tilt := kernel.Clamp(math.Min(0.012, pactStr*0.0035)*1.2-math.Min(0.03, tarStr*0.015)*1.8, -0.04, 0.03)
			if math.Abs(tilt) > 0.0005 {
				tiltBps := int64(math.Round(tilt * 10_000.0))
				if np, tErr := kernel.MulDiv(mc.Price, 10_000+tiltBps, 10_000); tErr == nil {
					mc.Price = maxAmount(np, minEquityPrice)
				}
			}
		}

		// Quarterly corporate earnings surprise for listed IPO company stocks.
		// v1.4.0: When IssuerBusinessID is alive, anchor price 30% per quarter toward live EBITDA/net-debt fundamentals.
		if isQuarter && mc.IsCompanyListing && mc.LastEarningsTick < ws.Clock.Tick {
			var surpriseBps int64
			usedFundamentals := false
			if issuerAlive {
				if bEnt := ws.Entities.Get(mc.IssuerBusinessID); bEnt != nil {
					if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, ctx.Components, modern.CompFirm); okF {
						usedFundamentals = true
						var annEBITDA kernel.Amount
						for _, q := range fc.Trailing4QtrEBITDA {
							annEBITDA += q
						}
						if annEBITDA == 0 && len(fc.TrailingEBITDA) > 0 {
							var sum kernel.Amount
							for _, v := range fc.TrailingEBITDA {
								sum += v
							}
							annEBITDA = (sum * 12) / kernel.Amount(len(fc.TrailingEBITDA))
						}
						bizCash := ws.Ledger.Balance(bEnt.ID, fc.Currency)
						netDebt := fc.DebtPrincipal - bizCash
						_, _, _, evMultAdd, _ := modern.ComputeRDMoatEffects(fc, ws.Clock.Tick)
						baseMult := float64(modern.ArchetypeExitMultipleBps(fc)) / 10_000.0
						if baseMult < 6.0 {
							baseMult = 6.0
						}
						polRate := 0.03
						if countryEnt != nil {
							polRate = countryEnt.BaseStats[statPolicyRate]
						}
						realRate := polRate - cpi
						rateAdj := kernel.Clamp(1.0-(realRate-0.02)*2.0, 0.70, 1.25)
						targetMult := kernel.Clamp((baseMult+evMultAdd)*rateAdj, 4.0, 18.0)
						fairEV := kernel.Amount(math.Round(math.Max(0, float64(annEBITDA)*targetMult))) - netDebt
						if fairEV < 100_000 {
							fairEV = 100_000
						}
						totShares := mc.TotalSharesMillis
						if totShares <= 0 {
							totShares = 100_000_000
						}
						fairPrice, _ := kernel.MulDiv(fairEV, 1000, totShares)
						if fairPrice < minEquityPrice {
							fairPrice = minEquityPrice
						}
						blended := mc.Price + (fairPrice-mc.Price)*3/10
						if blended < minEquityPrice {
							blended = minEquityPrice
						}
						if mc.Price > 0 {
							surpriseBps = int64(kernel.Clamp(math.Round(float64(blended-mc.Price)/float64(mc.Price)*10_000.0), -1800, 1800))
						}
						mc.Price = blended
					}
				}
			}
			if !usedFundamentals {
				zEarn := kernel.SplitRNG(ws.Seed, "ipo_earnings", mid, ws.Clock.Tick).NormFloat64()
				rawBps := math.Round(((gdp-0.025)*0.5 + zEarn*0.055) * 10_000.0)
				if hasCredit {
					rawBps -= 250
				}
				surpriseBps = int64(kernel.Clamp(rawBps, -1200, 1400))
				if nextP, pErr := kernel.MulDiv(mc.Price, 10_000+surpriseBps, 10_000); pErr == nil {
					mc.Price = maxAmount(nextP, minEquityPrice)
				}
			}
			mc.LastEarningsTick = ws.Clock.Tick
			mc.LastEarningsSurpriseBps = surpriseBps
			if ws.ActiveActorID != 0 && len(ws.Graph.FindBetween(ws.ActiveActorID, mid, kernel.RelOwns)) > 0 {
				sign := "+"
				if surpriseBps < 0 {
					sign = ""
				}
				ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.ipo_quarterly_earnings", map[string]kernel.ParamValue{
					"Ticker":   kernel.StrParam(mc.Ticker),
					"Surprise": kernel.StrParam(fmt.Sprintf("%s%.1f%%", sign, float64(surpriseBps)/100.0)),
					"Price":    kernel.MoneyValParam(mc.Price, mc.Currency),
				}), nil)
			}
		}

		mc.History = append(mc.History, mc.Price)
		if len(mc.History) > maxHistoryLength {
			mc.History = mc.History[len(mc.History)-maxHistoryLength:]
		}
		mc.TickSignedFlowUSD = 0

		if err := kernel.SetComponent(ent, ctx.Components, modern.CompMarket, mc); err != nil {
			return err
		}
	}

	// 2. Update city real estate & rent indices via Poterba (1984) user cost, 18m Tobin's-q construction pipeline,
	// endogenous HousingVacancyRate (V2230 §2.6), and GentrificationWave cycles (H4 & H5).
	for _, cityID := range ws.Entities.ByKind(kernel.KindCity) {
		cityEnt := ws.Entities.Get(cityID)
		if cityEnt == nil || !cityEnt.Alive {
			continue
		}
		city, ok, err := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
		if err != nil || !ok {
			continue
		}
		countryEnt := ws.Entities.Get(city.CountryID)
		if countryEnt == nil {
			continue
		}
		cc, hasCC, err := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
		if err != nil || !hasCC {
			continue
		}
		gdp := countryEnt.BaseStats[statGDPGrowth]
		cpi := countryEnt.BaseStats[statInflation]
		rate := countryEnt.BaseStats[statPolicyRate]
		unemp := countryEnt.BaseStats["modern:stat:unemployment"]

		// 18-month Tobin's-q construction pipeline & endogenous HousingVacancyRate update.
		newStarts := modern.ComputeTobinsQNewStarts(city.PropertyIndex, cc.CPIIndex, city.HousingVacancyRate, city.Population)
		city.ConstructionQueue = append(city.ConstructionQueue, newStarts)
		var completed int64
		if len(city.ConstructionQueue) > 18 {
			completed = city.ConstructionQueue[0]
			city.ConstructionQueue = city.ConstructionQueue[1:]
		} else {
			completed = newStarts
		}
		var pipeSum int64
		for _, q := range city.ConstructionQueue {
			pipeSum += q
		}
		city.HousingPipelineUnits = pipeSum
		city.HousingVacancyRate = modern.UpdateCityHousingVacancy(city.HousingVacancyRate, unemp, cc.NaturalUnemp, gdp, completed, city.Population)

		// Poterba (1984) user-cost housing valuation u_t >= 0.025 coupled with vacancy slack.
		// Anchor expected real appreciation primarily to structural PotentialGDP (avoiding pro-cyclical GDP double-counting).
		realRate := rate - cpi
		expApprec := kernel.Clamp(0.50*cc.PotentialGDP+0.15*gdp, -0.015, 0.030)
		expApprecNeutral := kernel.Clamp(0.65*cc.PotentialGDP, -0.015, 0.030)
		uCost := modern.ComputePoterbaUserCost(realRate, 0.012, 0.015, 0.020, expApprec)
		uNeutral := modern.ComputePoterbaUserCost(cc.NeutralRate-cc.TargetInflation, 0.012, 0.015, 0.020, expApprecNeutral)
		vacPressure := (0.06 - city.HousingVacancyRate) * 0.35
		propAnnual := 0.50*gdp - 2.2*(uCost-uNeutral) + vacPressure*0.40
		var housingRegimeDrift float64
		if _, hasBoom := modern.HasActiveShock(mr, modern.ShockHousingBoom, city.CountryID); hasBoom {
			housingRegimeDrift = 0.008
		}
		if _, hasBust := modern.HasActiveShock(mr, modern.ShockHousingBust, city.CountryID); hasBust {
			housingRegimeDrift = -0.016
		}
		// Urban GentrificationWave cycle (+6%..+12%/yr above CPI while active; expires cleanly at EndTick).
		var gentPropMo, gentRentMo float64
		if city.GentrificationWave != nil && city.GentrificationWave.Active {
			if ws.Clock.Tick >= city.GentrificationWave.EndTick {
				city.GentrificationWave.Active = false
			} else {
				gentPropMo = city.GentrificationWave.AnnualPropSurge / 12.0
				gentRentMo = city.GentrificationWave.AnnualRentSurge / 12.0
			}
		} else if ws.Clock.Tick > 0 && ws.Clock.Tick%12 == 0 && (city.SettlementTier == "" || city.SettlementTier == "metro" || city.SettlementTier == "urban") {
			if gdp > cc.PotentialGDP+0.004 && city.HousingVacancyRate < 0.055 {
				gRNG := kernel.SplitRNG(ws.Seed, "gentrification_v2180", cityID, ws.Clock.Tick)
				if gRNG.Float64() < 0.035 {
					surge := 0.06 + gRNG.Float64()*0.06
					city.GentrificationWave = &modern.GentrificationWave{
						Active:          true,
						StartTick:       ws.Clock.Tick,
						EndTick:         ws.Clock.Tick + kernel.Tick(36+gRNG.IntN(25)),
						AnnualRentSurge: surge,
						AnnualPropSurge: surge * 0.95,
						DistrictTag:     "creative_tech_corridor",
					}
				}
			}
		}
		propMonthly := kernel.Clamp(propAnnual/12.0+housingRegimeDrift+gentPropMo, -0.035, 0.045)
		city.PropertyIndex = kernel.Clamp(city.PropertyIndex*(1.0+propMonthly), 0.25, 100.0)

		// Error-correcting RentIndex toward Poterba user-cost shift + vacancy slack + gentrification (zero CPI double-count).
		ecTerm := kernel.Clamp((uCost-uNeutral)*0.12, -0.002, 0.002)
		rentMonthly := kernel.Clamp((0.5*gdp)/12.0+ecTerm+vacPressure/24.0+gentRentMo, -0.015, 0.035)
		city.RentIndex = kernel.Clamp(city.RentIndex*(1.0+rentMonthly), 0.25, 100.0)

		if err := kernel.SetComponent(cityEnt, ctx.Components, modern.CompCity, city); err != nil {
			return err
		}
	}

	// Persist policy rates into WorldState (CountryComponent.PrevPolicyRate) for reload-exact deltaRate.
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(cid)
		if ent == nil {
			continue
		}
		if cc, hasCC, cErr := kernel.GetComponent[modern.CountryComponent](ent, ctx.Components, modern.CompCountry); cErr == nil && hasCC {
			cc.PrevPolicyRate = ent.BaseStats[statPolicyRate]
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompCountry, cc); err != nil {
				return err
			}
		}
	}
	return nil
}

func maxAmount(a, b kernel.Amount) kernel.Amount {
	if a > b {
		return a
	}
	return b
}
