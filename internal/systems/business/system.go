package business

import (
	"math"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

const (
	statGDPGrowth    kernel.StatID = "modern:stat:gdp_growth"
	statUnemployment kernel.StatID = "modern:stat:unemployment"

	RivalPriceWar        = "price_war"
	RivalTalentPoach     = "talent_poach"
	RivalLobbyRegulation = "lobby_regulation"
)

// System simulates player-owned KindBusiness entities (4 levers, GM delegation, 3 deterministic rival
// reactions when market share > 20%, anti-spike TTM Equity-Value valuation) and investment real-estate
// rental cashflows with vacancy shocks.
type System struct {
	CapitalMarketsPoolID kernel.EntityID
}

func New(capitalMarketsPoolID kernel.EntityID) *System {
	return &System{CapitalMarketsPoolID: capitalMarketsPoolID}
}

func (*System) Name() string        { return "business" }
func (*System) Phase() kernel.Phase { return kernel.PhasePlayer }

// Subscribe wires atomic currency redenomination rescaling for player businesses.
func (s *System) Subscribe(bus *kernel.EventBus) {
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
}

func (*System) onRedenominate(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.CurrencyRedenominatedPayload)
	if !ok || p.Factor <= 1 {
		return nil
	}
	for _, bid := range ctx.State.Entities.ByKind(kernel.KindBusiness) {
		ent := ctx.State.Entities.Get(bid)
		if ent == nil {
			continue
		}
		fc, has, err := kernel.GetComponent[modern.FirmComponent](ent, ctx.Components, modern.CompFirm)
		if err != nil || !has || fc.Currency != p.Currency {
			continue
		}
		if v, mErr := kernel.MulDiv(fc.MonthlyRevenue, 1, p.Factor); mErr == nil {
			fc.MonthlyRevenue = v
		}
		if v, mErr := kernel.MulDiv(fc.MonthlyPayroll, 1, p.Factor); mErr == nil {
			fc.MonthlyPayroll = v
		}
		if v, mErr := kernel.MulDiv(fc.DebtPrincipal, 1, p.Factor); mErr == nil {
			fc.DebtPrincipal = v
		}
		if v, mErr := kernel.MulDiv(fc.SeedCapital, 1, p.Factor); mErr == nil {
			fc.SeedCapital = v
		}
		for i := range fc.TrailingEBITDA {
			if v, mErr := kernel.MulDiv(fc.TrailingEBITDA[i], 1, p.Factor); mErr == nil {
				fc.TrailingEBITDA[i] = v
			}
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompFirm, fc); err != nil {
			return err
		}
	}
	return nil
}

// ComputeEquityValue computes anti-spike TTM Equity Value = max(0, 4 * CappedTTM_EBITDA + Cash - Debt).
// Every single-month EBITDA entry is clamped to <= 2.0x trailing median to prevent single-tick pump exploits.
func ComputeEquityValue(fc modern.FirmComponent, cashBalance kernel.Amount) kernel.Amount {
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
		// Annualize smoothly if business has fewer than 12 months of history (capped conservatively).
		if len(win) < 12 && ttmEBITDA > 0 {
			if ann, err := kernel.MulDiv(ttmEBITDA, 12, int64(len(win))); err == nil {
				ttmEBITDA = ann
			}
		}
	}
	var ev kernel.Amount
	if ttmEBITDA > 0 {
		if v, err := kernel.MulDiv(ttmEBITDA, 4, 1); err == nil {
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

func (s *System) Tick(ctx *kernel.TickContext) error {
	if err := s.tickBusinesses(ctx); err != nil {
		return err
	}
	return s.tickRentalProperties(ctx)
}

func (s *System) tickBusinesses(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, bid := range ws.Entities.ByKind(kernel.KindBusiness) {
		ent := ws.Entities.Get(bid)
		if ent == nil || !ent.Alive {
			continue
		}
		fc, has, err := kernel.GetComponent[modern.FirmComponent](ent, ctx.Components, modern.CompFirm)
		if err != nil || !has || !fc.PlayerOwned {
			continue
		}
		cityEnt := ws.Entities.Get(fc.CityID)
		if cityEnt == nil {
			continue
		}
		city, hasCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
		if !hasCi {
			continue
		}
		countryEnt := ws.Entities.Get(city.CountryID)
		if countryEnt == nil {
			continue
		}
		cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
		if !hasCC {
			continue
		}

		if fc.Headcount < 1 {
			fc.Headcount = 1
		}
		if fc.Productivity < 0.5 {
			fc.Productivity = 1.0
		}
		redenom := ws.RedenomFactor[fc.Currency]
		if redenom <= 0 {
			redenom = 1.0
		}
		scale := cc.CPIIndex / redenom
		if scale < 0.001 || math.IsNaN(scale) || math.IsInf(scale, 0) {
			scale = 1.0
		}

		// Rival reaction expiration or trigger when MarketShare > 20%.
		if fc.RivalReaction != "" && ws.Clock.Tick >= fc.RivalReactionUntil {
			fc.RivalReaction = ""
		}
		if fc.MarketShare > 0.20 && fc.RivalReaction == "" {
			reactions := [3]string{RivalPriceWar, RivalTalentPoach, RivalLobbyRegulation}
			tMod := maxInt64(int64(ws.Clock.Tick), 0) % 3
			idx := (uint64(tMod) + uint64(bid%3)) % 3 // #nosec G115 -- tMod is strictly in [0, 2]
			chosen := reactions[idx]
			fc.RivalReaction = chosen
			fc.RivalReactionUntil = ws.Clock.Tick + 6
			cause := kernel.NewTextRef("modern.cause.market_dominance", nil)
			ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.rival_reaction", map[string]kernel.ParamValue{
				"Business": kernel.EntityParam(bid),
				"Reaction": kernel.RefParam(kernel.NewTextRef("modern.rival."+chosen, nil)),
			}), &cause)
			ctx.Bus.Emit(kernel.Event{
				Type:     modern.EventRivalReaction,
				Tick:     ws.Clock.Tick,
				Seq:      ws.NextEventSeq(),
				SourceID: bid,
				Payload: modern.RivalReactionPayload{
					BusinessID: bid,
					CityID:     fc.CityID,
					SectorID:   fc.SectorID,
					Reaction:   chosen,
				},
			})
		}

		// Compute payroll (including GM salary if delegated and +10% talent_poach pressure).
		scaledWage, err := kernel.MulDiv(city.MedianFormalWage, int64(math.Round(scale*1000)), 1000)
		if err != nil || scaledWage < 100 {
			scaledWage = 100
		}
		poachMult := 1.0
		if fc.RivalReaction == RivalTalentPoach {
			poachMult = 1.10
		}
		payBps := int64(math.Round(poachMult * 10_000))
		unitWage, _ := kernel.MulDiv(scaledWage, payBps, 10_000)
		payroll, _ := kernel.MulDiv(unitWage, int64(fc.Headcount), 1)
		if fc.HasGM {
			if gmPay, gErr := kernel.MulDiv(scaledWage, 16, 10); gErr == nil {
				payroll += gmPay
			}
		}

		// Revenue driven by headcount, productivity, GDP, sector bonus, pricing elasticity, marketing, and rival price war.
		gdp := countryEnt.BaseStats[statGDPGrowth]
		secBonus := city.SectorBonuses[fc.SectorID]
		priceMult := (1.0 + fc.PricingLever) * (1.0 - 0.85*fc.PricingLever) // concave elasticity around 0
		mktBoost := 1.0 + fc.MarketingLever*1.35
		warPenalty := 1.0
		if fc.RivalReaction == RivalPriceWar {
			warPenalty = 0.88
		}
		noise := 1.0 + clampVal(ws.RNG.NormFloat64()*0.05, -0.15, 0.15)
		revMult := clampVal((1.15+gdp*2.0+secBonus)*fc.Productivity*priceMult*mktBoost*warPenalty*noise-float64(fc.Headcount)*0.0005, 0.40, 3.20)
		revBps := int64(math.Round(revMult * 10_000))
		revenue, _ := kernel.MulDiv(payroll, revBps, 10_000)

		// SFC Transfers: HouseholdPool -> Business (revenue), Business -> HouseholdPool (payroll & marketing).
		if cc.HouseholdPoolID != 0 && revenue > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, bid, fc.Currency, revenue, "business:revenue", true); err != nil {
				return err
			}
		}

		// Marketing spend & lobby regulation compliance fee.
		mktCost, _ := kernel.MulDiv(revenue, int64(math.Round(fc.MarketingLever*10_000)), 10_000)
		if mktCost > 0 && cc.HouseholdPoolID != 0 && ws.Ledger.Balance(bid, fc.Currency) >= mktCost {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, mktCost, "business:marketing", false)
		}
		var lobbyFee kernel.Amount
		if fc.RivalReaction == RivalLobbyRegulation && cc.TreasuryID != 0 {
			lobbyFee, _ = kernel.MulDiv(revenue, 500, 10_000)
			if lobbyFee > 0 && ws.Ledger.Balance(bid, fc.Currency) >= lobbyFee {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.TreasuryID, fc.Currency, lobbyFee, "business:compliance", false)
			}
		}

		payOut := minAmount(payroll, ws.Ledger.Balance(bid, fc.Currency))
		if payOut > 0 && cc.HouseholdPoolID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, payOut, "business:payroll", false)
		}

		fc.MonthlyRevenue = revenue
		fc.MonthlyPayroll = payroll
		ebitda := revenue - payroll - mktCost - lobbyFee
		fc.TrailingEBITDA = append(fc.TrailingEBITDA, ebitda)
		if len(fc.TrailingEBITDA) > 24 {
			fc.TrailingEBITDA = fc.TrailingEBITDA[len(fc.TrailingEBITDA)-24:]
		}

		// Update market share (grows with marketing & competitive pricing, decays under rival pressure).
		shareDelta := fc.MarketingLever*0.08 - fc.PricingLever*0.04 + 0.002*float64(fc.Headcount)/10.0 - 0.004
		if fc.RivalReaction != "" {
			shareDelta -= 0.008
		}
		fc.MarketShare = clampVal(fc.MarketShare+shareDelta, 0.01, 0.85)

		// Reinvestment improves productivity; remaining positive EBITDA pays tax + owner dividend.
		if ebitda > 0 {
			fc.DistressStreak = 0
			reinvBps := int64(math.Round(clampVal(fc.ReinvestLever, 0, 0.50) * 10_000))
			reinvAmt, _ := kernel.MulDiv(ebitda, reinvBps, 10_000)
			if reinvAmt > 0 {
				fc.Productivity = clampVal(fc.Productivity+0.015*fc.ReinvestLever, 0.5, 2.5)
			}
			taxable := ebitda - reinvAmt
			taxBps := int64(math.Round(cc.IncomeTaxRate * 6000))
			taxAmt, _ := kernel.MulDiv(taxable, taxBps, 10_000)
			if taxAmt > 0 && cc.TreasuryID != 0 && ws.Ledger.Balance(bid, fc.Currency) >= taxAmt {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.TreasuryID, fc.Currency, taxAmt, "business:corp_tax", false)
			}
			divAmt := taxable - taxAmt
			if divAmt > 0 && ws.Ledger.Balance(bid, fc.Currency) >= divAmt {
				for _, own := range ws.Graph.Incoming(bid, kernel.RelOwns) {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, bid, own.From, fc.Currency, divAmt, "business:dividend", false)
					break
				}
			}
		} else {
			fc.DistressStreak++
		}

		if err := kernel.SetComponent(ent, ctx.Components, modern.CompFirm, fc); err != nil {
			return err
		}
	}
	return nil
}

func (*System) tickRentalProperties(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, propID := range ws.Entities.ByKind(kernel.KindProperty) {
		ent := ws.Entities.Get(propID)
		if ent == nil || !ent.Alive {
			continue
		}
		prop, has, err := kernel.GetComponent[modern.PropertyComponent](ent, ctx.Components, modern.CompProperty)
		if err != nil || !has || prop.IsPrimary {
			continue
		}
		cityEnt := ws.Entities.Get(prop.CityID)
		if cityEnt == nil {
			continue
		}
		city, hasCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
		if !hasCi {
			continue
		}
		countryEnt := ws.Entities.Get(city.CountryID)
		if countryEnt == nil {
			continue
		}
		cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
		if !hasCC || cc.HouseholdPoolID == 0 {
			continue
		}

		// Sync property valuation with city PropertyIndex and check vacancy shock.
		if prop.VacantMonths > 0 {
			prop.VacantMonths--
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
				return err
			}
			continue
		}
		unemp := countryEnt.BaseStats[statUnemployment]
		if ws.RNG.Float64() < clampVal(0.03+unemp*0.35, 0.02, 0.25) {
			prop.VacantMonths = 2
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
				return err
			}
			continue
		}

		// Pay monthly rental income (0.45% of purchase price * RentIndex, minus 10% agency fee if managed).
		rent := prop.MonthlyRent
		if rent <= 0 {
			bps := int64(math.Round(45.0 * clampVal(city.RentIndex, 0.4, 5.0)))
			rent, _ = kernel.MulDiv(prop.PurchasePrice, bps, 10_000)
		}
		if prop.ManagedByAgency && rent > 0 {
			rent, _ = kernel.MulDiv(rent, 90, 100)
		}
		if rent > 0 {
			for _, own := range ws.Graph.Incoming(propID, kernel.RelOwns) {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, own.From, prop.Currency, rent, "property:rent", true)
				break
			}
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
			return err
		}
	}
	return nil
}

func clampVal(v, lo, hi float64) float64 {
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

func minAmount(a, b kernel.Amount) kernel.Amount {
	if a < b {
		return a
	}
	return b
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
