package politics

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const (
	// ElectionCycleTicks is the default 4-year (48-month) democratic election cadence.
	ElectionCycleTicks kernel.Tick = 48
)

// System simulates IPU Parline / constitutional national election/congress cycles, personal civic offices,
// campaign resolutions, dynamic tax regime shifts, emergency capital controls, and lobbying decay.
type System struct{}

// New constructs the stateless politics system.
func New() *System { return &System{} }

func (*System) Name() string        { return "modern:politics" }
func (*System) Phase() kernel.Phase { return kernel.PhaseWorldMacro }

// Subscribe attaches currency redenomination listeners to rescale open campaign war chests.
func (s *System) Subscribe(bus *kernel.EventBus) {
	if bus == nil {
		return
	}
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
	bus.Subscribe(modern.EventSecretExposed, s.onSecretExposed)
}

func (*System) onRedenominate(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.CurrencyRedenominatedPayload)
	if !ok || p.Factor <= 1 || ctx == nil || ctx.State == nil {
		return nil
	}
	ws := ctx.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil {
			continue
		}
		pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if !hasPC || pc.CivicOffice == nil || pc.CivicOffice.Currency != p.Currency || pc.CivicOffice.CampaignWarChestLocal <= 0 {
			continue
		}
		if scaled, err := kernel.MulDiv(pc.CivicOffice.CampaignWarChestLocal, 1, p.Factor); err == nil {
			if scaled < 100 {
				scaled = 100
			}
			pc.CivicOffice.CampaignWarChestLocal = scaled
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
		}
	}
	return nil
}

// Tick runs national political cycles and active actor civic-office salary, approval, campaign, and scandal loops.
func (s *System) Tick(ctx *kernel.TickContext) error {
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

		if cc.CivicTrack == "" || cc.ElectionCycleTicks <= 0 || cc.EducationFundingMult <= 0 {
			modern.HydrateCountryCivic(&cc)
			dirty = true
		}
		cyc := cc.ElectionCycleTicks
		if cyc <= 0 {
			cyc = ElectionCycleTicks
		}

		// Lazy initialization for legacy snapshots or freshly promoted countries.
		if cc.RulingCoalition == "" {
			if cc.CivicTrack == modern.CivicTrackOPB {
				cc.RulingCoalition = modern.CoalitionStateCap
			} else {
				cc.RulingCoalition = modern.CoalitionCentrist
			}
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
			cc.CapitalControlRate = kernel.Clamp(cc.CapitalControlRate+0.05, 0.0, 0.25)
			ctx.RecordWorldChronicle("politics", kernel.NewTextRef("modern.chron.capital_controls", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(cid),
				"Rate":    kernel.IntParam(int64(cc.CapitalControlRate * 100.0)),
			}), &kernel.TextRef{Key: "modern.cause.currency_stress"})
			dirty = true
		}

		// Scheduled national election / congress / royal-reshuffle cycle respecting constitutional CivicTrack.
		if ws.Clock.Tick >= cc.NextElectionTick {
			rng := kernel.SplitRNG(ws.Seed, "politics_election", cid, ws.Clock.Tick)
			var nextCoalition string
			switch cc.CivicTrack {
			case modern.CivicTrackOPB:
				// One-party Party Congress / Plenum: zero multi-party coalition flips.
				nextCoalition = modern.CoalitionStateCap
			case modern.CivicTrackMDP:
				// Managed dominant-party ratification cycle unless severe instability (< 30).
				nextCoalition = cc.RulingCoalition
				if stability > 0 && stability < 30 {
					nextCoalition = resolveElectionCoalition(rng, gdp, inflation, unemp, stability, cc.LobbyInfluence)
				}
			case modern.CivicTrackMJA:
				// Royal cabinet reshuffle / junta junta alignment without western party elections.
				nextCoalition = cc.RulingCoalition
				if nextCoalition == "" {
					nextCoalition = modern.CoalitionCentrist
				}
			default: // CPARM / CPRES competitive elections
				nextCoalition = resolveElectionCoalition(rng, gdp, inflation, unemp, stability, cc.LobbyInfluence)
			}
			cc.RulingCoalition = nextCoalition
			cc.NextElectionTick = ws.Clock.Tick + cyc
			if cc.CivicTrack == "" || cc.CivicTrack == modern.CivicTrackCPARM || cc.CivicTrack == modern.CivicTrackCPRES {
				applyCoalitionPolicy(&cc, inflation)
			}
			ctx.RecordWorldChronicle("politics", kernel.NewTextRef("modern.chron.election", map[string]kernel.ParamValue{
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

	return s.tickActorCivicOffice(ctx)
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
	isZeroPIT := cc.IncomeTaxRate <= 0 || modern.IsZeroPITISO(cc.ISO3)
	minPIT := 0.05
	if isZeroPIT {
		minPIT = 0.00
	}
	switch cc.RulingCoalition {
	case modern.CoalitionProMarket:
		cc.IncomeTaxRate = kernel.Clamp(cc.IncomeTaxRate-0.02, minPIT, 0.48)
		cc.CapGainsTaxRate = kernel.Clamp(cc.CapGainsTaxRate-0.02, 0.00, 0.35)
		cc.CapitalControlRate = kernel.Clamp(cc.CapitalControlRate-0.04, 0.00, 0.25)
		cc.SanctionRisk = kernel.Clamp(cc.SanctionRisk-0.05, 0.00, 1.00)
	case modern.CoalitionPopulist:
		if !isZeroPIT {
			cc.IncomeTaxRate = kernel.Clamp(cc.IncomeTaxRate+0.025, 0.05, 0.48)
			cc.CapGainsTaxRate = kernel.Clamp(cc.CapGainsTaxRate+0.03, 0.00, 0.35)
		}
		if cc.InheritanceTaxRate > 0 {
			cc.InheritanceTaxRate = kernel.Clamp(cc.InheritanceTaxRate+0.02, 0.00, 0.35)
		}
		if inflation > 0.08 {
			cc.CapitalControlRate = kernel.Clamp(cc.CapitalControlRate+0.04, 0.00, 0.25)
		}
	case modern.CoalitionStateCap:
		if !isZeroPIT {
			cc.CapGainsTaxRate = kernel.Clamp(cc.CapGainsTaxRate+0.02, 0.00, 0.35)
		}
		cc.CapitalControlRate = kernel.Clamp(cc.CapitalControlRate+0.05, 0.00, 0.25)
		cc.SanctionRisk = kernel.Clamp(cc.SanctionRisk+0.08, 0.00, 1.00)
	default: // Centrist moderates extremes gently.
		if cc.CapitalControlRate > 0.04 {
			cc.CapitalControlRate = kernel.Clamp(cc.CapitalControlRate-0.02, 0.00, 0.25)
		}
	}
}
