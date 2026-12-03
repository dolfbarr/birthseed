package politics

import (
	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

const (
	// ElectionCycleTicks is the standard 4-year (48-month) democratic election cadence.
	ElectionCycleTicks kernel.Tick = 48
)

// System simulates staggered national election cycles, dynamic tax regime shifts,
// emergency capital controls under acute inflation, and lobbying decay.
type System struct{}

// New constructs the stateless politics system.
func New() *System { return &System{} }

func (*System) Name() string        { return "modern:politics" }
func (*System) Phase() kernel.Phase { return kernel.PhaseWorldMacro }

func (*System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	countryIDs := ws.Entities.ByKind(kernel.KindCountry)

	for idx, cid := range countryIDs {
		ent := ws.Entities.Get(cid)
		if ent == nil || !ent.Alive {
			continue
		}
		cc, ok, err := kernel.GetComponent[modern.CountryComponent](ent, ctx.Components, modern.CompCountry)
		if err != nil || !ok {
			continue
		}
		dirty := false

		// Lazy initialization for legacy snapshots or freshly promoted countries.
		if cc.RulingCoalition == "" {
			cc.RulingCoalition = modern.CoalitionCentrist
			dirty = true
		}
		if cc.NextElectionTick <= 0 {
			stagger := kernel.Tick((idx % 4) * 12)
			cc.NextElectionTick = ws.Clock.Tick + 24 + stagger
			dirty = true
		}

		// Quarterly lobbying influence decay so influence requires active reinvestment.
		if ws.Clock.Tick > 0 && ws.Clock.Tick%3 == 0 && cc.LobbyInfluence != 0 {
			cc.LobbyInfluence *= 0.92
			if cc.LobbyInfluence > -0.005 && cc.LobbyInfluence < 0.005 {
				cc.LobbyInfluence = 0
			}
			dirty = true
		}

		inflation := ent.BaseStats["modern:stat:inflation"]
		unemp := ent.BaseStats["modern:stat:unemployment"]
		gdp := ent.BaseStats["modern:stat:gdp_growth"]
		stability := ent.BaseStats["modern:stat:stability"]

		// Emergency capital controls trigger on acute inflationary/currency pressure.
		if inflation > 0.18 && cc.CapitalControlRate < 0.10 && ws.Clock.Tick%6 == 0 {
			cc.CapitalControlRate = clamp(cc.CapitalControlRate+0.05, 0.0, 0.25)
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.capital_controls", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(cid),
				"Rate":    kernel.IntParam(int64(cc.CapitalControlRate * 100.0)),
			}), &kernel.TextRef{Key: "modern.cause.currency_stress"})
			dirty = true
		}

		// Scheduled national election cycle.
		if ws.Clock.Tick >= cc.NextElectionTick {
			rng := kernel.SplitRNG(ws.Seed, "politics_election", cid, ws.Clock.Tick)
			nextCoalition := resolveElectionCoalition(rng, gdp, inflation, unemp, stability, cc.LobbyInfluence)
			cc.RulingCoalition = nextCoalition
			cc.NextElectionTick = ws.Clock.Tick + ElectionCycleTicks
			applyCoalitionPolicy(&cc, inflation)
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.election", map[string]kernel.ParamValue{
				"Country":   kernel.EntityParam(cid),
				"Coalition": kernel.RefParam(kernel.NewTextRef("modern.coalition."+nextCoalition, nil)),
			}), &kernel.TextRef{Key: "modern.cause.election_cycle"})
			dirty = true
		}

		if dirty {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompCountry, cc); err != nil {
				return err
			}
		}
	}
	return nil
}

func resolveElectionCoalition(rng *kernel.RNG, gdp, inflation, unemp, stability, lobby float64) string {
	// Score 4 political coalitions deterministically from macro voter mood + lobbying + stochastic campaign noise.
	proMarket := 0.30 + gdp*4.0 + lobby*0.45 - unemp*1.5 + rng.NormFloat64()*0.12
	centrist := 0.34 + (stability/100.0)*0.25 - inflation*1.2 + rng.NormFloat64()*0.12
	populist := 0.20 + inflation*2.5 + unemp*2.2 - gdp*3.0 - lobby*0.20 + rng.NormFloat64()*0.12
	stateCap := 0.16 + inflation*1.4 + (100.0-stability)/180.0 - lobby*0.15 + rng.NormFloat64()*0.12

	best := modern.CoalitionCentrist
	bestScore := centrist
	if proMarket > bestScore {
		best = modern.CoalitionProMarket
		bestScore = proMarket
	}
	if populist > bestScore {
		best = modern.CoalitionPopulist
		bestScore = populist
	}
	if stateCap > bestScore {
		best = modern.CoalitionStateCap
	}
	return best
}

func applyCoalitionPolicy(cc *modern.CountryComponent, inflation float64) {
	switch cc.RulingCoalition {
	case modern.CoalitionProMarket:
		cc.IncomeTaxRate = clamp(cc.IncomeTaxRate-0.02, 0.05, 0.48)
		cc.CapGainsTaxRate = clamp(cc.CapGainsTaxRate-0.02, 0.00, 0.35)
		cc.CapitalControlRate = clamp(cc.CapitalControlRate-0.04, 0.00, 0.25)
		cc.SanctionRisk = clamp(cc.SanctionRisk-0.05, 0.00, 1.00)
	case modern.CoalitionPopulist:
		cc.IncomeTaxRate = clamp(cc.IncomeTaxRate+0.025, 0.05, 0.48)
		cc.CapGainsTaxRate = clamp(cc.CapGainsTaxRate+0.03, 0.00, 0.35)
		cc.InheritanceTaxRate = clamp(cc.InheritanceTaxRate+0.02, 0.00, 0.35)
		if inflation > 0.08 {
			cc.CapitalControlRate = clamp(cc.CapitalControlRate+0.04, 0.00, 0.25)
		}
	case modern.CoalitionStateCap:
		cc.CapGainsTaxRate = clamp(cc.CapGainsTaxRate+0.02, 0.00, 0.35)
		cc.CapitalControlRate = clamp(cc.CapitalControlRate+0.05, 0.00, 0.25)
		cc.SanctionRisk = clamp(cc.SanctionRisk+0.08, 0.00, 1.00)
	default: // Centrist moderates extremes gently.
		if cc.CapitalControlRate > 0.04 {
			cc.CapitalControlRate = clamp(cc.CapitalControlRate-0.02, 0.00, 0.25)
		}
	}
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
