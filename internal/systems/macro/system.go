package macro

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const (
	StatGDPGrowth    kernel.StatID = "modern:stat:gdp_growth"
	StatInflation    kernel.StatID = "modern:stat:inflation"
	StatPolicyRate   kernel.StatID = "modern:stat:policy_rate"
	StatUnemployment kernel.StatID = "modern:stat:unemployment"
	StatStability    kernel.StatID = "modern:stat:stability"

	RedenominationFXTrigger = 10_000.0
	RedenominationFactor    = int64(1000)
)

// System updates country GDP, CPI inflation, unemployment, parity-coupled FX, and atomic currency redenomination.
type System struct {
	contentFilter       string
	leaveOutFrightening bool
}

// SetContentFilter configures non-serialized classroom mode (gates kinetic war shocks).
func (s *System) SetContentFilter(mode string) {
	if s == nil {
		return
	}
	if mode == "classroom" {
		s.contentFilter = "classroom"
	} else {
		s.contentFilter = "standard"
	}
}

// SetLeaveOutFrightening configures non-serialized suppression of frightening scenes (gates kinetic war shocks).
func (s *System) SetLeaveOutFrightening(v bool) {
	if s != nil {
		s.leaveOutFrightening = v
	}
}

func New() *System { return &System{} }

func (*System) Name() string        { return "macro" }
func (*System) Phase() kernel.Phase { return kernel.PhaseWorldMacro }

func (s *System) Tick(ctx *kernel.TickContext) error {
	if err := stepMacroRegime(ctx); err != nil {
		return err
	}
	if err := tickGeopoliticsWithSafety(ctx, s.contentFilter == "classroom" || s.leaveOutFrightening); err != nil {
		return err
	}
	ws := ctx.State
	rs := modern.ActiveRuleset(ctx.Catalog)
	resCcy := ws.ReserveCurrency()
	tpy := ws.Clock.TicksPerYearFloat()
	_, mr, _ := modern.FindMacroRegime(ws, ctx.Components)
	countryIDs := ws.Entities.ByKind(kernel.KindCountry)

	// Locate reserve benchmark CPI and policy rate for parity FX differentials.
	usCPI, usRate := rs.EffectiveReserveBaseline()
	for _, cid := range countryIDs {
		ent := ws.Entities.Get(cid)
		cc, ok, err := kernel.GetComponent[modern.CountryComponent](ent, ctx.Components, modern.CompCountry)
		if err != nil || !ok {
			continue
		}
		if (rs.ReserveAnchorISO3 != "" && cc.ISO3 == rs.ReserveAnchorISO3) || cc.Currency == resCcy {
			usCPI = ent.BaseStats[StatInflation]
			usRate = ent.BaseStats[StatPolicyRate]
			break
		}
	}

	type currencyFXAgg struct {
		primaryCID kernel.EntityID
		maxWeight  float64
		weightSum  float64
		cpiSum     float64
		rateSum    float64
		stabSum    float64
		sancSum    float64
		maxCPI     float64
	}
	fxAggs := make(map[kernel.ResourceID]*currencyFXAgg)

	for _, cid := range countryIDs {
		ent := ws.Entities.Get(cid)
		if ent == nil || !ent.Alive {
			continue
		}
		cc, ok, err := kernel.GetComponent[modern.CountryComponent](ent, ctx.Components, modern.CompCountry)
		if err != nil || !ok {
			continue
		}

		scopes := []kernel.EntityID{cid, 0}
		gdp := ws.Modifiers.EvalValue(scopes, StatGDPGrowth, ent.BaseStats[StatGDPGrowth], -0.12, 0.15, true)
		cpi := ws.Modifiers.EvalValue(scopes, StatInflation, ent.BaseStats[StatInflation], -0.04, 0.45, true)
		rate := ws.Modifiers.EvalValue(scopes, StatPolicyRate, ent.BaseStats[StatPolicyRate], 0.0, 0.40, true)
		unemp := ws.Modifiers.EvalValue(scopes, StatUnemployment, ent.BaseStats[StatUnemployment], 0.015, 0.35, true)
		stab := ws.Modifiers.EvalValue(scopes, StatStability, ent.BaseStats[StatStability], 0, 100, true)

		// Sanctions, tariffs, and trade-pact boosts from active RelationGraph edges (v1.4.0).
		var sanctionDrag, tariffDrag, tradeBoost float64
		for _, edge := range ws.Graph.Incoming(cid, kernel.RelSanctions) {
			sanctionDrag += edge.Strength * 0.03
		}
		for _, edge := range ws.Graph.Incoming(cid, kernel.RelTariffs) {
			tariffDrag += edge.Strength * 0.015
		}
		for _, edge := range ws.Graph.Incoming(cid, kernel.RelTradePact) {
			tradeBoost += edge.Strength * 0.0035
		}
		for _, edge := range ws.Graph.Outgoing(cid, kernel.RelTradePact) {
			if !edge.Symmetric {
				tradeBoost += edge.Strength * 0.0035
			}
		}
		if tradeBoost > 0.012 {
			tradeBoost = 0.012
		}

		var shockGDP, shockCPI, shockUnemp float64
		if _, hasE := modern.HasActiveShock(mr, modern.ShockEnergy, cid); hasE && !modern.ActiveRuleset(ctx.Catalog).IsEnergyExporter(cc.ISO3) {
			shockGDP -= 0.0017
			shockCPI += 0.0033
		}
		if _, hasC := modern.HasActiveShock(mr, modern.ShockCreditCrisis, cid); hasC {
			shockGDP -= 0.0035
			shockUnemp += 0.0025
		}

		// Smooth business-cycle wave + mean reversion + real-rate drag + bounded noise.
		// cc.NeutralRate is the nominal neutral policy rate (r* + TargetInflation), so realNeutral = i* - pi*.
		// Coefficients keep ZLB steady-state feedback (0.12 * 0.08 / 0.16 = 0.06 < 0.14) strongly mean-reverting.
		histOv := modern.HistoricalMacroOverlay(ws.Clock.Year(ws.Clock.Tick), ws.Clock.Calendar.StartYear)
		cycle := 0.008 * math.Sin((float64(ws.Clock.Tick)+float64(cid)*7)/18.0)
		realRate := rate - cpi
		realNeutral := cc.NeutralRate - cc.TargetInflation
		gdpShock := kernel.Clamp(ws.RNG.NormFloat64()*0.003, -0.012, 0.012)
		nextGDP := gdp + 0.16*(cc.PotentialGDP+histOv.GDPAnnualDelta+cycle-gdp) - 0.08*(realRate-realNeutral) - sanctionDrag - tariffDrag + tradeBoost + shockGDP + gdpShock
		nextGDP = kernel.Clamp(nextGDP, -0.12, 0.15)

		// CPI inflation with demand pressure and ZLB downward rigidity / QE stabilizer.
		demandGap := nextGDP - cc.PotentialGDP
		cpiShock := kernel.Clamp(ws.RNG.NormFloat64()*0.003, -0.012, 0.012)
		zlbFloorPush := 0.0
		if cpi < 0.005 && rate <= 0.02 {
			// Fiscal/QE ZLB stabilizer engages before lagging rate inertia locks in deflation traps.
			zlbFloorPush = 0.003 * kernel.Clamp((0.008-cpi)/0.02, 0.25, 1.5)
		}
		nextCPI := cpi + 0.14*(cc.TargetInflation+histOv.CPIAnnualDelta-cpi) + 0.12*demandGap + 0.35*sanctionDrag + 0.60*tariffDrag - 0.40*tradeBoost + shockCPI + zlbFloorPush + cpiShock
		nextCPI = kernel.Clamp(nextCPI, -0.04, 0.45)

		// Okun's law unemployment response + Mortensen-Pissarides DMP labor market tightness (v2.18.0 H5).
		nextUnemp := unemp + 0.10*(cc.NaturalUnemp-unemp) - 0.30*demandGap + shockUnemp + kernel.Clamp(ws.RNG.NormFloat64()*0.001, -0.004, 0.004)
		nextUnemp = kernel.Clamp(nextUnemp, 0.015, 0.35)
		dmp := modern.ComputeDMPLaborMetrics(nextUnemp, cc.NaturalUnemp, nextGDP, cc.LaborMarketTightness)
		cc.LaborMarketTightness = dmp.Tightness

		// v1.4.0 Sovereign Debt/GDP fiscal snowball & rating update.
		if cc.DebtToGDP <= 0 {
			defDebt, defFX, _ := modern.DefaultSovereignFiscalForISO(cc.ISO3)
			cc.DebtToGDP = defDebt
			cc.ForeignDebtShare = defFX
		}
		var primaryDef float64
		switch cc.RulingCoalition {
		case modern.CoalitionProMarket:
			primaryDef = -0.005
		case modern.CoalitionPopulist:
			primaryDef = 0.028
		case modern.CoalitionStateCap:
			primaryDef = 0.020
		default:
			primaryDef = 0.010
		}
		if nextUnemp > 0.05 {
			primaryDef += 0.35 * (nextUnemp - 0.05)
		}
		if _, hasC := modern.HasActiveShock(mr, modern.ShockCreditCrisis, cid); hasC {
			primaryDef += 0.035
		}
		// v2.20.0 J3: Wire endogenous governance tax leakage & enacted annual NationalBudget fiscal stance.
		primaryDef += modern.GovernanceTaxLeakageDrag(cc.CorruptionIndex, cc.RuleOfLaw)
		if cc.NationalBudget != nil && cc.NationalBudget.LastEnactedTick > 0 {
			primaryDef = -cc.NationalBudget.FiscalBalancePct + modern.GovernanceTaxLeakageDrag(cc.CorruptionIndex, cc.RuleOfLaw)
			if nextUnemp > 0.05 {
				primaryDef += 0.35 * (nextUnemp - 0.05)
			}
		}
		isRes := modern.IsReserveCurrencyISO(cc.ISO3)
		effYield := modern.SovereignBondYieldV140(rate, stab, nextCPI, 60, cc.DebtToGDP, cc.ForeignDebtShare, sanctionDrag, isRes, cc.ISO3)
		effYield = kernel.Clamp(effYield+modern.SovereignGovernanceSpread(cc.RuleOfLaw, cc.CorruptionIndex), 0.0025, 0.55)
		cc.FiscalDeficitPct = primaryDef + effYield*cc.DebtToGDP
		dDebt := (primaryDef + (effYield-(nextGDP+nextCPI))*cc.DebtToGDP) / tpy
		cc.DebtToGDP = kernel.Clamp(cc.DebtToGDP+dDebt, 0.05, 3.20)
		_, inHaircut := modern.HasActiveShock(mr, modern.ShockSovereignHaircut, cid)
		cc.SovereignRating = modern.SovereignRatingFromSpread(effYield-rate, inHaircut)

		// Update CPI Index safely; clamp runaway collapse and normalize ratio if CPI & Redenom grow huge.
		if cc.CPIIndex <= 0 {
			cc.CPIIndex = 1.0
		}
		cc.CPIIndex *= (1.0 + nextCPI/tpy)
		if cc.CPIIndex < 0.50 && ws.RedenomFactor[cc.Currency] <= 1.0 {
			cc.CPIIndex = 0.50
		}
		if cc.CPIIndex > 1e9 && ws.RedenomFactor[cc.Currency] > 1e9 {
			cc.CPIIndex /= 1e6
			ws.RedenomFactor[cc.Currency] /= 1e6
		}

		ent.BaseStats[StatGDPGrowth] = nextGDP
		ent.BaseStats[StatInflation] = nextCPI
		ent.BaseStats[StatUnemployment] = nextUnemp
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompCountry, cc); err != nil {
			return err
		}

		if cc.Currency != "" && cc.Currency != resCcy {
			w := cc.GDPPerCapitaUSD * math.Max(float64(cc.AnnualBirths), 1000.0)
			if w <= 0 {
				w = 1.0
			}
			agg, exists := fxAggs[cc.Currency]
			if !exists {
				agg = &currencyFXAgg{maxCPI: -1.0}
				fxAggs[cc.Currency] = agg
			}
			if w > agg.maxWeight {
				agg.maxWeight = w
				agg.primaryCID = cid
			}
			agg.weightSum += w
			agg.cpiSum += nextCPI * w
			agg.rateSum += rate * w
			agg.stabSum += stab * w
			agg.sancSum += sanctionDrag * w
			if nextCPI > agg.maxCPI {
				agg.maxCPI = nextCPI
			}
		}
	}

	// Parity-coupled FX update executed strictly ONCE per unique currency bloc per tick.
	currencies := make([]kernel.ResourceID, 0, len(fxAggs))
	for ccy := range fxAggs {
		currencies = append(currencies, ccy)
	}
	slices.Sort(currencies)
	for _, ccy := range currencies {
		agg := fxAggs[ccy]
		w := agg.weightSum
		if w <= 0 {
			w = 1.0
		}
		blocCPI := agg.cpiSum / w
		blocRate := agg.rateSum / w
		blocStab := agg.stabSum / w
		blocSanc := agg.sancSum / w

		fx := ws.Ledger.FXRates[ccy]
		if fx <= 0 {
			fx = 1.0
		}
		pppDrift := (blocCPI - usCPI) / tpy
		uipCarry := -0.35 * ((blocRate - blocCPI) - (usRate - usCPI)) / tpy
		riskPremium := 0.0
		if blocStab < 65 {
			riskPremium += (65.0 - blocStab) * 0.00015
		}
		if blocCPI > 0.15 {
			riskPremium += (blocCPI - 0.15) * 0.015
		}
		var flowPressure float64
		if st := ws.Ledger.FXFlows[ccy]; st != nil && st.DecayedNetFlowUSD != 0 {
			// Normalized against $10B baseline monthly FX depth; bounded per tick.
			flowPressure = kernel.Clamp(float64(st.DecayedNetFlowUSD)/1e12, -0.02, 0.02)
		}
		fxNoise := kernel.Clamp(ws.RNG.NormFloat64()*0.006, -0.02, 0.02)
		logRet := kernel.Clamp(pppDrift+uipCarry+riskPremium+0.25*blocSanc+flowPressure+fxNoise, -0.06, 0.08)
		nextFX := fx * math.Exp(logRet)
		if nextFX < 0.01 {
			nextFX = 0.01
		}
		ws.Ledger.FXRates[ccy] = nextFX

		// Atomic 1,000:1 Currency Redenomination barrier preventing int64 overflow.
		if nextFX > RedenominationFXTrigger {
			if err := ws.RedenominateAll(ccy, RedenominationFactor); err != nil {
				return fmt.Errorf("redenominate %s: %w", ccy, err)
			}
			cause := kernel.NewTextRef("modern.cause.hyperinflation", nil)
			ctx.RecordWorldChronicle("fx", kernel.NewTextRef("modern.chron.redenom", map[string]kernel.ParamValue{
				"Currency": kernel.StrParam(string(ccy)),
			}), &cause)
			ctx.Bus.Emit(kernel.Event{
				Type:     modern.EventCurrencyRedenominated,
				Tick:     ws.Clock.Tick,
				Seq:      ws.NextEventSeq(),
				SourceID: agg.primaryCID,
				Payload: modern.CurrencyRedenominatedPayload{
					Currency: ccy,
					Factor:   RedenominationFactor,
					Epoch:    ws.CurrencyEpoch[ccy],
				},
			})
		}
	}
	// v2.19.0 V2230 §2.10: Drift persistent local city institutions (universities, hospitals, courts)
	// with live national EducationFundingMult, HealthcareOOPShare & RuleOfLaw.
	for _, cityID := range ws.Entities.ByKind(kernel.KindCity) {
		cityEnt := ws.Entities.Get(cityID)
		if cityEnt == nil || !cityEnt.Alive {
			continue
		}
		city, okCity, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
		if !okCity || city.CountryID == 0 {
			continue
		}
		cEnt := ws.Entities.Get(city.CountryID)
		if cEnt == nil {
			continue
		}
		cc, okCC, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
		if !okCC {
			continue
		}
		eduMult := cc.EducationFundingMult
		if eduMult <= 0 {
			eduMult = 1.0
		}
		if len(city.Institutions) == 0 {
			city.Institutions = modern.SeedCityInstitutions(cityEnt.DefID, cc.ISO3, eduMult, cc.HealthcareOOPShare, cc.RuleOfLaw)
		} else {
			city.Institutions = modern.TickCityInstitutions(city.Institutions, eduMult, cc.HealthcareOOPShare, cc.RuleOfLaw)
		}
		_ = kernel.SetComponent(cityEnt, ctx.Components, modern.CompCity, city)
	}
	return nil
}
