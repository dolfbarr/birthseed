package simlod

import (
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const (
	// PoolDefID identifies the canonical KindPool entity storing SimLODComponent.
	PoolDefID = "modern:pool:simlod"
)

// System advances lightweight statistical macro & urban cohorts across 180+ countries and 1,080+ cities
// while mirroring active SFC entities for promoted economies.
type System struct{}

// New creates the stateless SimLOD cohort simulation system.
func New() *System { return &System{} }

func (s *System) Name() string        { return "modern:simlod" }
func (s *System) Phase() kernel.Phase { return kernel.PhaseWorldMacro }

// Tick evolves all non-promoted country & city statistical cohorts deterministically in <0.5 ms/tick.
func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	poolEnt := findSimLODPool(ws)
	if poolEnt == nil {
		return nil
	}
	comp, ok, err := kernel.GetComponent[modern.SimLODComponent](poolEnt, ctx.Components, modern.CompSimLOD)
	if err != nil || !ok || len(comp.Countries) == 0 {
		return err
	}
	_, mr, _ := modern.FindMacroRegime(ws, ctx.Components)
	_, globEnergy := modern.HasActiveShock(mr, modern.ShockEnergy, 0)
	_, globCredit := modern.HasActiveShock(mr, modern.ShockCreditCrisis, 0)
	_, globTrade := modern.HasActiveShock(mr, modern.ShockTradeWar, 0)

	isQuarter := ws.Clock.IsQuarterBoundary(ws.Clock.Tick)
	tpy := ws.Clock.TicksPerYearFloat()
	rs := modern.ActiveRuleset(ctx.Catalog)
	baseInf, _ := rs.EffectiveReserveBaseline()
	resCode := strings.ToUpper(string(ws.ReserveCurrency()))

	// Build fast index of country macro lookup by ISO3 only on quarter boundaries when cities update.
	var byISO map[string]*modern.SimLODCountry
	if isQuarter {
		byISO = make(map[string]*modern.SimLODCountry, len(comp.Countries))
	}
	rng := kernel.NewRNG(1, 1)
	for i := range comp.Countries {
		c := &comp.Countries[i]
		if !modern.IsValidWelfareTier(c.WelfareTier) {
			c.WelfareTier = modern.WelfareTierForISO(c.ISO3, c.GDPPerCapitaUSD)
		}
		if c.StatRetireAge <= 0 || c.WrapperArch == "" {
			modern.HydrateSimLODPension(c)
		}
		if c.CorruptionIndex <= 0 || c.RuleOfLaw <= 0 || c.EnforcementClearanceMult <= 0 || c.SentencingTier == "" {
			modern.HydrateSimLODGovernance(c)
		}
		if isQuarter {
			byISO[c.ISO3] = c
		}
		if c.Promoted && c.EntityID != 0 {
			if ent := ws.Entities.Get(c.EntityID); ent != nil && ent.Alive {
				if cc, hasCC, _ := kernel.BorrowComponent[modern.CountryComponent](ent, ctx.Components, modern.CompCountry); hasCC {
					c.GDPGrowth = ent.BaseStats["modern:stat:gdp_growth"]
					c.Inflation = ent.BaseStats["modern:stat:inflation"]
					c.PolicyRate = ent.BaseStats["modern:stat:policy_rate"]
					c.Unemployment = ent.BaseStats["modern:stat:unemployment"]
					c.Stability = ent.BaseStats["modern:stat:stability"]
					c.CPIIndex = cc.CPIIndex
					if fx := ws.Ledger.FXRates[cc.Currency]; fx > 0 {
						c.FXRate = fx
					}
					continue
				}
			}
		}

		// Deterministic statistical mean-reversion for cohort countries (zero heavy allocations).
		kernel.SplitRNGInto(rng, ws.Seed, "simlod_macro", kernel.EntityID(i+1), ws.Clock.Tick) // #nosec G115 -- loop index non-negative
		shockGDP := rng.NormFloat64() * 0.0045
		shockCPI := rng.NormFloat64() * 0.0035
		if globEnergy && !modern.ActiveRuleset(ctx.Catalog).IsEnergyExporter(c.ISO3) {
			shockGDP -= 0.0015
			shockCPI += 0.0028
		}
		if globCredit {
			shockGDP -= 0.0032
		}
		if globTrade {
			shockGDP -= 0.0012
			shockCPI += 0.0015
		}

		c.GDPGrowth = kernel.Clamp(c.GDPGrowth+0.12*(c.PotentialGDP-c.GDPGrowth)+shockGDP, -0.08, 0.12)
		targetInf := kernel.Clamp(c.Inflation*0.92+0.025*0.08, 0.015, 0.25)
		c.Inflation = kernel.Clamp(c.Inflation+0.10*(targetInf-c.Inflation)+0.15*(c.GDPGrowth-c.PotentialGDP)+shockCPI, -0.02, 0.45)

		// Taylor-rule cohort policy rate clamped to [0, 0.48].
		taylor := 0.02 + 1.3*c.Inflation + 0.4*(c.GDPGrowth-c.PotentialGDP)
		c.PolicyRate = kernel.Clamp(c.PolicyRate+0.18*(taylor-c.PolicyRate), 0.0, 0.48)

		// Okun's law cohort unemployment drift.
		c.Unemployment = kernel.Clamp(c.Unemployment-0.25*(c.GDPGrowth-c.PotentialGDP)/tpy, 0.015, 0.38)
		c.Stability = kernel.Clamp(c.Stability+0.04*(70.0-c.Stability)-0.3*math.Max(0, c.Inflation-0.08)*100.0/tpy, 15, 98)

		if c.CPIIndex <= 0 {
			c.CPIIndex = 1.0
		}
		c.CPIIndex = kernel.Clamp(c.CPIIndex*(1.0+c.Inflation/tpy), 0.5, 50.0)

		// Purchasing-power FX drift relative to reserve baseline inflation.
		if c.FXRate <= 0 {
			c.FXRate = math.Max(c.BaseFX, 0.1)
		}
		if !strings.EqualFold(c.CurrencyCode, resCode) {
			fxDrift := (c.Inflation - baseInf) / tpy
			c.FXRate = kernel.Clamp(c.FXRate*(1.0+fxDrift), c.BaseFX*0.40, c.BaseFX*8.0)
		}
		c.GDPPerCapitaUSD = kernel.Clamp(c.GDPPerCapitaUSD*(1.0+c.GDPGrowth/tpy), 250, 350_000)
	}

	// Update urban cohort property & rent indices every quarter to keep hot-path minimal.
	if isQuarter {
		qFrac := float64(ws.Clock.TicksPerQuarterInt()) / tpy
		for i := range comp.Cities {
			ci := &comp.Cities[i]
			if ci.Promoted && ci.EntityID != 0 {
				if ent := ws.Entities.Get(ci.EntityID); ent != nil && ent.Alive {
					if cc, hasC, _ := kernel.BorrowComponent[modern.CityComponent](ent, ctx.Components, modern.CompCity); hasC {
						ci.PropertyIndex = cc.PropertyIndex
						ci.RentIndex = cc.RentIndex
						ci.MedianFormalWage = cc.MedianFormalWage
						continue
					}
				}
			}
			c := byISO[ci.CountryISO3]
			if c == nil {
				continue
			}
			qGrowth := c.GDPGrowth * qFrac
			ci.PropertyIndex = kernel.Clamp(ci.PropertyIndex*(1.0+qGrowth*0.6), 0.20, 6.0)
			ci.RentIndex = kernel.Clamp(ci.RentIndex*(1.0+qGrowth*0.5), 0.20, 5.5)
		}
	}

	return kernel.SetComponent(poolEnt, ctx.Components, modern.CompSimLOD, comp)
}

func findSimLODPool(ws *kernel.WorldState) *kernel.Entity {
	for _, id := range ws.Entities.ByKind(kernel.KindPool) {
		ent := ws.Entities.Get(id)
		if ent != nil && ent.Alive && ent.DefID == PoolDefID {
			return ent
		}
	}
	return nil
}
