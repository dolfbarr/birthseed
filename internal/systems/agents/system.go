package agents

import (
	"fmt"
	"math"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

const (
	statGDPGrowth    kernel.StatID = "modern:stat:gdp_growth"
	statUnemployment kernel.StatID = "modern:stat:unemployment"
)

// System simulates 48-64 lightweight autonomous AI firms with SFC circular money flows,
// layoffs, bankruptcies, synchronous employed_by cleanup, and endogenous firm birth.
type System struct {
	CapitalMarketsPoolID kernel.EntityID
	Sectors              []string
}

func New(capitalMarketsPoolID kernel.EntityID, sectors []string) *System {
	cp := slices.Clone(sectors)
	slices.Sort(cp)
	return &System{
		CapitalMarketsPoolID: capitalMarketsPoolID,
		Sectors:              cp,
	}
}

func (*System) Name() string        { return "agents" }
func (*System) Phase() kernel.Phase { return kernel.PhaseAIAgents }

// Subscribe registers atomic redenomination rescaling for AI firms.
func (s *System) Subscribe(bus *kernel.EventBus) {
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
}

func (*System) onRedenominate(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.CurrencyRedenominatedPayload)
	if !ok || p.Factor <= 1 {
		return nil
	}
	for _, fid := range ctx.State.Entities.ByKind(kernel.KindFirm) {
		ent := ctx.State.Entities.Get(fid)
		fc, has, err := kernel.GetComponent[modern.FirmComponent](ent, ctx.Components, modern.CompFirm)
		if err != nil || !has || fc.Currency != p.Currency {
			continue
		}
		if v, err := kernel.MulDiv(fc.MonthlyRevenue, 1, p.Factor); err == nil {
			fc.MonthlyRevenue = v
		}
		if v, err := kernel.MulDiv(fc.MonthlyPayroll, 1, p.Factor); err == nil {
			fc.MonthlyPayroll = v
		}
		for i := range fc.TrailingEBITDA {
			if v, err := kernel.MulDiv(fc.TrailingEBITDA[i], 1, p.Factor); err == nil {
				fc.TrailingEBITDA[i] = v
			}
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompFirm, fc); err != nil {
			return err
		}
	}
	return nil
}

type citySectorKey struct {
	cityID   kernel.EntityID
	sectorID string
}

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	aliveCount := make(map[citySectorKey]int)

	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		ent := ws.Entities.Get(fid)
		if ent == nil || !ent.Alive {
			continue
		}
		fc, ok, err := kernel.GetComponent[modern.FirmComponent](ent, ctx.Components, modern.CompFirm)
		if err != nil || !ok {
			continue
		}
		cityEnt := ws.Entities.Get(fc.CityID)
		if cityEnt == nil {
			continue
		}
		city, hasCity, err := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
		if err != nil || !hasCity {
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

		// Scale 2026 real wage by CPI_Index / RedenomFactor.
		redenom := ws.RedenomFactor[fc.Currency]
		if redenom <= 0 {
			redenom = 1.0
		}
		scale := cc.CPIIndex / redenom
		if scale < 0.001 || math.IsNaN(scale) || math.IsInf(scale, 0) {
			scale = 1.0
		}

		gdp := countryEnt.BaseStats[statGDPGrowth]
		bonus := city.SectorBonuses[fc.SectorID]
		noise := 1.0 + clampVal(ws.RNG.NormFloat64()*0.045, -0.15, 0.15)

		// Per-head nominal wage & convex scaling overhead.
		scaledWage, err := kernel.MulDiv(city.MedianFormalWage, int64(math.Round(scale*1000)), 1000)
		if err != nil || scaledWage < 100 {
			scaledWage = 100
		}
		if fc.Headcount < 1 {
			fc.Headcount = 1
		}
		payroll, err := kernel.MulDiv(scaledWage, int64(fc.Headcount), 1)
		if err != nil {
			payroll = scaledWage
		}
		// Convex administrative overhead grows mildly with headcount; healthy sectors retain steady margin.
		_, mr, _ := modern.FindMacroRegime(ws, ctx.Components)
		revMult := (1.12 + gdp*2.2 + bonus - float64(fc.Headcount)*0.0004) * noise
		if _, hasE := modern.HasActiveShock(mr, modern.ShockEnergy, city.CountryID); hasE && fc.SectorID == "energy" && modern.IsEnergyExporterISO(cc.ISO3) {
			revMult *= 1.15
		}
		if _, hasC := modern.HasActiveShock(mr, modern.ShockCreditCrisis, city.CountryID); hasC {
			revMult *= 0.88
		}
		if _, hasTW := modern.HasActiveShock(mr, modern.ShockTradeWar, city.CountryID); hasTW {
			if fc.SectorID == "consumer" {
				revMult *= 0.95
			} else if fc.SectorID == "defense" {
				revMult *= 1.08
			}
		}
		revBps := int64(math.Round(clampVal(revMult, 0.55, 1.85) * 10_000))
		revenue, err := kernel.MulDiv(payroll, revBps, 10_000)
		if err != nil {
			revenue = payroll
		}

		// Stock-Flow Consistent transfers: HouseholdPool -> Firm (revenue), Firm -> HouseholdPool (payroll).
		if cc.HouseholdPoolID > 0 && revenue > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, fid, fc.Currency, revenue, "firm:revenue", true); err != nil {
				return err
			}
		}
		fc.MonthlyRevenue = revenue
		fc.MonthlyPayroll = payroll

		ebitda, _ := kernel.SafeSub(revenue, payroll)
		fc.TrailingEBITDA = append(fc.TrailingEBITDA, ebitda)
		if len(fc.TrailingEBITDA) > 24 {
			fc.TrailingEBITDA = fc.TrailingEBITDA[len(fc.TrailingEBITDA)-24:]
		}

		avail := ws.Ledger.Balance(fid, fc.Currency)
		payOut := payroll
		if avail < payOut {
			payOut = avail
		}
		if cc.HouseholdPoolID > 0 && payOut > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, fid, cc.HouseholdPoolID, fc.Currency, payOut, "firm:payroll", false); err != nil {
				return err
			}
		}

		// Corporate tax on positive EBITDA transferred to GovernmentTreasury.
		if ebitda > 0 && cc.TreasuryID > 0 {
			taxBps := int64(math.Round(cc.IncomeTaxRate * 6000)) // ~60% of personal top rate
			if taxAmt, tErr := kernel.MulDiv(ebitda, taxBps, 10_000); tErr == nil && taxAmt > 0 && ws.Ledger.Balance(fid, fc.Currency) >= taxAmt {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, fid, cc.TreasuryID, fc.Currency, taxAmt, "firm:tax", false); err != nil {
					return err
				}
			}
		}

		if ebitda > 0 {
			fc.PositiveEBITDAStreak++
		} else {
			fc.PositiveEBITDAStreak = 0
		}

		if ebitda < 0 || avail < payroll {
			fc.DistressStreak++
			if fc.DistressStreak >= 2 && fc.Headcount > 2 {
				fc.Headcount--
				countryEnt.BaseStats[statUnemployment] = clampVal(countryEnt.BaseStats[statUnemployment]+0.0005, 0.015, 0.35)
			}
		} else {
			fc.DistressStreak = 0
			if fc.Headcount < 250 && ebitda > payroll/8 {
				fc.Headcount++
			}
		}

		// Bankruptcy after 6 consecutive distress months (non-player AI firms).
		if !fc.PlayerOwned && fc.DistressStreak >= 6 {
			ent.Alive = false
			// Synchronous referential cleanup of all employed_by edges pointing to this firm.
			for _, empEdge := range ws.Graph.Incoming(fid, kernel.RelEmployedBy) {
				ws.Graph.Remove(empEdge.ID)
			}
			// Return residual cash to CapitalMarketsPool so no funds are stranded.
			if rem := ws.Ledger.Balance(fid, fc.Currency); rem > 0 && s.CapitalMarketsPoolID > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, fid, s.CapitalMarketsPoolID, fc.Currency, rem, "firm:liquidate", false); err != nil {
					return err
				}
			}
			cause := kernel.NewTextRef("modern.cause.distress", nil)
			ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.firm_bankrupt", map[string]kernel.ParamValue{
				"Firm": kernel.EntityParam(fid),
			}), &cause)
			ctx.Bus.Emit(kernel.Event{
				Type:     modern.EventFirmBankrupt,
				Tick:     ws.Clock.Tick,
				Seq:      ws.NextEventSeq(),
				SourceID: fid,
				Payload: modern.FirmBankruptPayload{
					FirmID:   fid,
					CityID:   fc.CityID,
					SectorID: fc.SectorID,
				},
			})
		} else {
			aliveCount[citySectorKey{cityID: fc.CityID, sectorID: fc.SectorID}]++
		}

		if err := kernel.SetComponent(ent, ctx.Components, modern.CompFirm, fc); err != nil {
			return err
		}
	}

	// Endogenous Firm Birth: guarantee every (City, Sector) retains >= 1 alive firm over 100 years.
	if len(s.Sectors) > 0 && s.CapitalMarketsPoolID > 0 {
		for _, cityID := range ws.Entities.ByKind(kernel.KindCity) {
			cityEnt := ws.Entities.Get(cityID)
			if cityEnt == nil || !cityEnt.Alive {
				continue
			}
			city, hasCity, err := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
			if err != nil || !hasCity {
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
			for _, sec := range s.Sectors {
				if aliveCount[citySectorKey{cityID: cityID, sectorID: sec}] > 0 {
					continue
				}
				if err := s.spawnReplacementFirm(ctx, cityID, city, cc, sec); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (s *System) spawnReplacementFirm(ctx *kernel.TickContext, cityID kernel.EntityID, city modern.CityComponent, cc modern.CountryComponent, sectorID string) error {
	ws := ctx.State
	num := int64(ws.Entities.NextID & 0x7fffffffffffffff) // #nosec G115 -- masked to non-negative int64
	ent := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindFirm,
		DefID: fmt.Sprintf("modern:firm:%s:%s", sectorID, cc.ISO3),
		NameRef: kernel.NewTextRef("modern.firm.name", map[string]kernel.ParamValue{
			"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector."+sectorID, nil)),
			"Num":    kernel.IntParam(num),
			"City":   kernel.EntityParam(cityID),
		}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	redenom := ws.RedenomFactor[cc.Currency]
	if redenom <= 0 {
		redenom = 1.0
	}
	scale := cc.CPIIndex / redenom
	if scale < 0.001 {
		scale = 1.0
	}
	seedCap, err := kernel.MulDiv(city.MedianFormalWage, int64(math.Round(scale*30_000)), 1000) // ~30 monthly wages
	if err != nil || seedCap < 10_000 {
		seedCap = 10_000
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, s.CapitalMarketsPoolID, ent.ID, cc.Currency, seedCap, "firm:birth_seed", true); err != nil {
		return err
	}
	ws.Graph.Add(kernel.Relation{
		From:      ent.ID,
		To:        cityID,
		Kind:      kernel.RelLocatedIn,
		CreatedAt: ws.Clock.Tick,
	})
	return kernel.SetComponent(ent, ctx.Components, modern.CompFirm, modern.FirmComponent{
		CityID:    cityID,
		SectorID:  sectorID,
		Currency:  cc.Currency,
		Headcount: 10,
	})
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
