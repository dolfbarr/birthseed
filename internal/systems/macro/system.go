package macro

import (
	"fmt"
	"math"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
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
type System struct{}

func New() *System { return &System{} }

func (*System) Name() string        { return "macro" }
func (*System) Phase() kernel.Phase { return kernel.PhaseWorldMacro }

func (*System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	countryIDs := ws.Entities.ByKind(kernel.KindCountry)

	// Locate US reserve benchmark CPI and policy rate for parity FX differentials.
	usCPI := 0.025
	usRate := 0.04
	for _, cid := range countryIDs {
		ent := ws.Entities.Get(cid)
		cc, ok, err := kernel.GetComponent[modern.CountryComponent](ent, ctx.Components, modern.CompCountry)
		if err != nil || !ok {
			continue
		}
		if cc.Currency == kernel.ReserveCurrency {
			usCPI = ent.BaseStats[StatInflation]
			usRate = ent.BaseStats[StatPolicyRate]
			break
		}
	}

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

		// Sanctions drag from active RelationGraph edges.
		var sanctionDrag float64
		for _, edge := range ws.Graph.Incoming(cid, kernel.RelSanctions) {
			sanctionDrag += edge.Strength * 0.03
		}

		// Smooth business-cycle wave + mean reversion + real-rate drag + bounded noise.
		// cc.NeutralRate is the nominal neutral policy rate (r* + TargetInflation), so realNeutral = i* - pi*.
		cycle := 0.008 * math.Sin((float64(ws.Clock.Tick)+float64(cid)*7)/18.0)
		realRate := rate - cpi
		realNeutral := cc.NeutralRate - cc.TargetInflation
		gdpShock := clamp(ws.RNG.NormFloat64()*0.003, -0.012, 0.012)
		nextGDP := gdp + 0.12*(cc.PotentialGDP+cycle-gdp) - 0.18*(realRate-realNeutral) - sanctionDrag + gdpShock
		nextGDP = clamp(nextGDP, -0.12, 0.15)

		// CPI inflation with demand pressure, policy dampening, and ZLB downward rigidity stabilizer.
		demandGap := nextGDP - cc.PotentialGDP
		cpiShock := clamp(ws.RNG.NormFloat64()*0.003, -0.012, 0.012)
		zlbFloorPush := 0.0
		if cpi < 0.005 && rate <= 0.005 {
			// Fiscal/QE ZLB stabilizer prevents permanent Japan-style deflation traps.
			zlbFloorPush = 0.0035
		}
		nextCPI := cpi + 0.08*(cc.TargetInflation-cpi) + 0.25*demandGap - 0.12*(realRate-realNeutral) + 0.35*sanctionDrag + zlbFloorPush + cpiShock
		nextCPI = clamp(nextCPI, -0.04, 0.45)

		// Okun's law unemployment response.
		nextUnemp := unemp + 0.10*(cc.NaturalUnemp-unemp) - 0.30*demandGap + clamp(ws.RNG.NormFloat64()*0.001, -0.004, 0.004)
		nextUnemp = clamp(nextUnemp, 0.015, 0.35)

		// Update CPI Index safely; normalize ratio if both CPI and RedenomFactor grow huge.
		if cc.CPIIndex <= 0 {
			cc.CPIIndex = 1.0
		}
		cc.CPIIndex *= (1.0 + nextCPI/12.0)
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

		// Parity-coupled FX update (USD = 1.0 reserve currency).
		if cc.Currency != kernel.ReserveCurrency {
			fx := ws.Ledger.FXRates[cc.Currency]
			if fx <= 0 {
				fx = 1.0
			}
			pppDrift := (nextCPI - usCPI) / 12.0
			uipCarry := -0.35 * (rate - usRate) / 12.0
			riskPremium := 0.0
			if stab < 65 {
				riskPremium += (65.0 - stab) * 0.00015
			}
			if nextCPI > 0.15 {
				riskPremium += (nextCPI - 0.15) * 0.015
			}
			var flowPressure float64
			if st := ws.Ledger.FXFlows[cc.Currency]; st != nil && st.DecayedNetFlowUSD != 0 {
				// Normalized against $10B baseline monthly FX depth; bounded per tick.
				flowPressure = clamp(float64(st.DecayedNetFlowUSD)/1e12, -0.02, 0.02)
			}
			fxNoise := clamp(ws.RNG.NormFloat64()*0.006, -0.02, 0.02)
			logRet := clamp(pppDrift+uipCarry+riskPremium+0.25*sanctionDrag+flowPressure+fxNoise, -0.06, 0.08)
			nextFX := fx * math.Exp(logRet)
			if nextFX < 0.01 {
				nextFX = 0.01
			}
			ws.Ledger.FXRates[cc.Currency] = nextFX

			// Atomic 1,000:1 Currency Redenomination barrier preventing int64 overflow.
			if nextFX > RedenominationFXTrigger {
				if err := ws.RedenominateAll(cc.Currency, RedenominationFactor); err != nil {
					return fmt.Errorf("redenominate %s: %w", cc.Currency, err)
				}
				cause := kernel.NewTextRef("modern.cause.hyperinflation", nil)
				ctx.RecordChronicle("fx", kernel.NewTextRef("modern.chron.redenom", map[string]kernel.ParamValue{
					"Currency": kernel.StrParam(string(cc.Currency)),
				}), &cause)
				ctx.Bus.Emit(kernel.Event{
					Type:     modern.EventCurrencyRedenominated,
					Tick:     ws.Clock.Tick,
					Seq:      ws.NextEventSeq(),
					SourceID: cid,
					Payload: modern.CurrencyRedenominatedPayload{
						Currency: cc.Currency,
						Factor:   RedenominationFactor,
						Epoch:    ws.CurrencyEpoch[cc.Currency],
					},
				})
			}
		}
	}
	return nil
}

func clamp(v, lo, hi float64) float64 {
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
