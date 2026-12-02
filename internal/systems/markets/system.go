package markets

import (
	"math"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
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
		countryEnt := ws.Entities.Get(mc.CountryID)
		if countryEnt == nil {
			continue
		}
		gdp := countryEnt.BaseStats[statGDPGrowth]
		cpi := countryEnt.BaseStats[statInflation]
		rate := countryEnt.BaseStats[statPolicyRate]
		prevRate := rate
		if cc, hasCC, cErr := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry); cErr == nil && hasCC {
			if cc.PrevPolicyRate > 0 {
				prevRate = cc.PrevPolicyRate
			}
		}
		deltaRate := rate - prevRate

		// Fundamental return + rate sensitivity + inflation passthrough + bounded noise.
		noise := clampFloat(ws.RNG.NormFloat64()*0.022, -0.07, 0.07)
		ret := (gdp*mc.Beta)/12.0 - mc.RateSensitivity*deltaRate + (mc.InflationPassthrough*cpi)/12.0 + noise
		ret = clampFloat(ret, -0.18, 0.20)

		mc.PrevPrice = mc.Price
		scaledBps := int64(math.Round((1.0 + ret) * 10_000.0))
		nextPrice, err := kernel.MulDiv(mc.Price, scaledBps, 10_000)
		if err != nil || nextPrice < minEquityPrice {
			nextPrice = minEquityPrice
		}
		mc.Price = nextPrice

		// Quarterly dividend payout + strict ex-dividend price drop (P_ex = P_cum - D).
		if isQuarter && mc.QuarterlyDividend > 0 && mc.LastDividendTick < ws.Clock.Tick {
			div := mc.QuarterlyDividend
			if div > mc.Price/10 {
				div = mc.Price / 10
			}
			for _, edge := range ws.Graph.Incoming(mid, kernel.RelOwns) {
				// Record-date rule: shares acquired before current tick qualify for dividend.
				if edge.CreatedAt >= ws.Clock.Tick {
					continue
				}
				qty := int64(edge.Meta["qty"])
				if qty <= 0 {
					continue
				}
				payout, mErr := kernel.MulDiv(div, qty, 1)
				if mErr == nil && payout > 0 && s.CapitalMarketsPoolID > 0 {
					if tErr := ws.Ledger.Transfer(ws.Clock.Tick, s.CapitalMarketsPoolID, edge.From, mc.Currency, payout, "market:dividend", true); tErr != nil {
						return tErr
					}
				}
			}
			mc.Price = maxAmount(mc.Price-div, minEquityPrice)
			mc.LastDividendTick = ws.Clock.Tick
		}

		// Keep quarterly dividend roughly aligned with price (nominal inflation tracking).
		if mc.QuarterlyDividend <= 0 {
			mc.QuarterlyDividend = maxAmount(mc.Price/200, 1)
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

	// 2. Update city real estate & rent indices reacting to CPI and policy rate gap.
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

		propAnnual := gdp + 0.70*cpi - 2.5*(rate-cc.NeutralRate)
		propMonthly := clampFloat(propAnnual/12.0, -0.025, 0.035)
		city.PropertyIndex = clampFloat(city.PropertyIndex*(1.0+propMonthly), 0.25, 100.0)

		rentMonthly := clampFloat((0.5*gdp+0.85*cpi)/12.0, -0.015, 0.035)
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
