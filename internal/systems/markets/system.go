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
	return ctx.State.Modifiers.Add(kernel.Modifier{
		ID:        "sanction_gdp_" + string(rune('a'+p.ToCountryID%26)),
		EntityID:  p.ToCountryID,
		Stat:      statGDPGrowth,
		Op:        kernel.ModAdd,
		Value:     -0.02 * p.Severity,
		Source:    kernel.NewTextRef("modern.cause.taylor_rule", map[string]kernel.ParamValue{"CPI": kernel.StrParam("sanctions")}),
		ExpiresAt: ctx.State.Clock.Tick + 12,
	})
}

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	isQuarter := ws.Clock.Tick > 0 && ws.Clock.IsQuarterBoundary(ws.Clock.Tick)
	isYear := ws.Clock.Tick > 0 && ws.Clock.Tick%12 == 0
	_, mr, _ := modern.FindMacroRegime(ws, ctx.Components)

	// Draw deterministic global and per-country equity factors once per tick (sorted order).
	zGlobal := kernel.SplitRNG(ws.Seed, "mkt_glob", 0, ws.Clock.Tick).NormFloat64()
	countryZ := make(map[kernel.EntityID]float64)
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		countryZ[cid] = kernel.SplitRNG(ws.Seed, "mkt_cty", cid, ws.Clock.Tick).NormFloat64()
	}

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
		gdp := 0.024
		cpi := 0.028
		deltaRate := 0.0
		var iso3 string
		countryZVal := zGlobal
		if countryEnt != nil {
			gdp = countryEnt.BaseStats[statGDPGrowth]
			cpi = countryEnt.BaseStats[statInflation]
			rate := countryEnt.BaseStats[statPolicyRate]
			prevRate := rate
			if cc, hasCC, cErr := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry); cErr == nil && hasCC {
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

		volMult := 1.0
		if hasCredit {
			volMult += 0.75
		}
		if hasEnergy {
			volMult += 0.35
		}
		sigmaEff := vol * volMult

		zIdio := kernel.SplitRNG(ws.Seed, "mkt_idio", mid, ws.Clock.Tick).NormFloat64()
		noiseFactor := 0.45*zGlobal + 0.45*countryZVal + 0.771*zIdio
		noiseCap := 0.22
		retMin, retMax := -0.28, 0.25
		switch ac {
		case modern.AssetClassIndexETF:
			noiseFactor = 0.65*zGlobal + 0.30*countryZVal + 0.25*zIdio
			noiseCap = 0.16
		case modern.AssetClassGold:
			noiseFactor = 0.40*zGlobal + 0.65*zIdio
			noiseCap = 0.18
		case modern.AssetClassCrypto:
			noiseFactor = 0.55*zGlobal + 0.80*zIdio
			noiseCap = 0.42
			retMin, retMax = -0.45, 0.55
		}
		noise := clampFloat(sigmaEff*noiseFactor, -noiseCap, noiseCap)

		var shockDrift float64
		if hasEnergy {
			switch ac {
			case modern.AssetClassGold:
				shockDrift += 0.015
			case modern.AssetClassCommodity:
				shockDrift += 0.055
			default:
				if mc.SectorID == "energy" && modern.IsEnergyExporterISO(iso3) {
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

		// Two-factor macro return + sector/asset-class shock drift + idiosyncratic vol.
		ret := (gdp*mc.Beta)/12.0 - mc.RateSensitivity*deltaRate + (mc.InflationPassthrough*cpi)/12.0 + shockDrift + noise
		ret = clampFloat(ret, retMin, retMax)

		mc.PrevPrice = mc.Price
		scaledBps := int64(math.Round((1.0 + ret) * 10_000.0))
		nextPrice, err := kernel.MulDiv(mc.Price, scaledBps, 10_000)
		if err != nil || nextPrice < minEquityPrice {
			nextPrice = minEquityPrice
		}
		mc.Price = nextPrice

		// Quarterly dividend payout + strict ex-dividend price drop (P_ex = P_cum - D).
		if !modern.IsNonDividendAssetClass(ac) && isQuarter && mc.QuarterlyDividend > 0 && mc.LastDividendTick < ws.Clock.Tick {
			div := mc.QuarterlyDividend
			if div > mc.Price/10 {
				div = mc.Price / 10
			}
			for _, edge := range ws.Graph.Incoming(mid, kernel.RelOwns) {
				// Record-date rule: shares acquired before current tick qualify for dividend.
				if edge.CreatedAt >= ws.Clock.Tick {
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
					if tErr := ws.Ledger.Transfer(ws.Clock.Tick, s.CapitalMarketsPoolID, edge.From, mc.Currency, payout, "market:dividend", true); tErr != nil {
						return tErr
					}
				}
			}
			mc.Price = maxAmount(mc.Price-div, minEquityPrice)
			mc.LastDividendTick = ws.Clock.Tick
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

		// Quarterly corporate earnings surprise for listed IPO company stocks.
		if isQuarter && mc.IsCompanyListing && mc.LastEarningsTick < ws.Clock.Tick {
			zEarn := kernel.SplitRNG(ws.Seed, "ipo_earnings", mid, ws.Clock.Tick).NormFloat64()
			rawBps := math.Round(((gdp-0.025)*0.5 + zEarn*0.055) * 10_000.0)
			if hasCredit {
				rawBps -= 250
			}
			surpriseBps := int64(clampFloat(rawBps, -1200, 1400))
			if nextP, pErr := kernel.MulDiv(mc.Price, 10_000+surpriseBps, 10_000); pErr == nil {
				mc.Price = maxAmount(nextP, minEquityPrice)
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

	// 2. Update city real estate & rent indices reacting to CPI, policy rate gap, and Housing Boom/Bust regimes.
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

		propAnnual := gdp - 2.5*((rate-cpi)-(cc.NeutralRate-cc.TargetInflation))
		var housingRegimeDrift float64
		if _, hasBoom := modern.HasActiveShock(mr, modern.ShockHousingBoom, city.CountryID); hasBoom {
			housingRegimeDrift = 0.008
		}
		if _, hasBust := modern.HasActiveShock(mr, modern.ShockHousingBust, city.CountryID); hasBust {
			housingRegimeDrift = -0.016
		}
		propMonthly := clampFloat(propAnnual/12.0+housingRegimeDrift, -0.035, 0.040)
		city.PropertyIndex = clampFloat(city.PropertyIndex*(1.0+propMonthly), 0.25, 100.0)

		rentMonthly := clampFloat((0.5*gdp)/12.0, -0.015, 0.035)
		city.RentIndex = clampFloat(city.RentIndex*(1.0+rentMonthly), 0.25, 100.0)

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

func clampFloat(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
