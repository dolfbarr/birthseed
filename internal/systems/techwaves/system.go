package techwaves

import (
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// PoolDefID identifies the canonical KindPool entity holding TechWavesComponent.
const PoolDefID = "modern:pool:techwaves"

// System simulates multi-decade structural tech waves, sector equity/productivity shifts,
// automation pressures, and biotech longevity health cushioning.
type System struct{}

// New constructs the stateless techwaves system.
func New() *System { return &System{} }

func (*System) Name() string        { return "modern:techwaves" }
func (*System) Phase() kernel.Phase { return kernel.PhaseWorldMacro }

// DefaultWaves returns the canonical 4 multi-decade structural tech waves for modern-2026.
func DefaultWaves() []modern.TechWaveRecord {
	return []modern.TechWaveRecord{
		{
			ID:                 "ai_automation",
			Phase:              modern.WavePhaseEmerging,
			ActivateTick:       0,
			Maturity:           0.15,
			BoostSectorID:      "tech",
			DisruptSectorID:    "finance",
			AutomationPressure: 0.25,
		},
		{
			ID:                 "clean_energy",
			Phase:              modern.WavePhaseDormant,
			ActivateTick:       60,
			Maturity:           0.0,
			BoostSectorID:      "energy",
			DisruptSectorID:    "consumer",
			AutomationPressure: 0.10,
		},
		{
			ID:                 "biotech_longevity",
			Phase:              modern.WavePhaseDormant,
			ActivateTick:       120,
			Maturity:           0.0,
			BoostSectorID:      "tech",
			DisruptSectorID:    "real_estate",
			AutomationPressure: 0.08,
			LongevityUnlock:    true,
		},
		{
			ID:                 "orbital_defense",
			Phase:              modern.WavePhaseDormant,
			ActivateTick:       216,
			Maturity:           0.0,
			BoostSectorID:      "defense",
			DisruptSectorID:    "energy",
			AutomationPressure: 0.15,
		},
	}
}

func (*System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	rs := modern.ActiveRuleset(ctx.Catalog)
	poolEnt := findOrCreatePool(ws, ctx.Components, rs)
	comp, ok, err := kernel.GetComponent[modern.TechWavesComponent](poolEnt, ctx.Components, modern.CompTechWaves)
	if err != nil || !ok {
		return err
	}
	if len(comp.Waves) == 0 && rs.InheritModern2026 {
		comp.Waves = DefaultWaves()
	}

	boostBySector := make(map[string]float64)
	for i := range comp.Waves {
		w := &comp.Waves[i]
		prevPhase := w.Phase

		if ws.Clock.Tick < w.ActivateTick {
			w.Phase = modern.WavePhaseDormant
			continue
		}
		// Advance maturity deterministically (~10 years to full maturity with small seed jitter).
		rng := kernel.SplitRNG(ws.Seed, "techwave", kernel.EntityID(i+1), ws.Clock.Tick) // #nosec G115 -- loop index non-negative
		step := 0.0085 + rng.Float64()*0.0035
		w.Maturity = kernel.Clamp(w.Maturity+step, 0.0, 1.0)

		switch {
		case w.Maturity >= 0.80:
			w.Phase = modern.WavePhaseMature
		case w.Maturity >= 0.30:
			w.Phase = modern.WavePhaseBoom
		default:
			w.Phase = modern.WavePhaseEmerging
		}

		if w.Phase != prevPhase && w.Phase != modern.WavePhaseDormant {
			ctx.RecordWorldChronicle("tech", kernel.NewTextRef("modern.chron.tech_wave_phase", map[string]kernel.ParamValue{
				"Wave":  kernel.RefParam(kernel.NewTextRef("modern.techwave."+w.ID, nil)),
				"Phase": kernel.RefParam(kernel.NewTextRef("modern.wavephase."+w.Phase, nil)),
			}), nil)
		}

		switch w.Phase {
		case modern.WavePhaseBoom:
			boostBySector[w.BoostSectorID] += 0.0030
			boostBySector[w.DisruptSectorID] -= 0.0015
		case modern.WavePhaseEmerging:
			boostBySector[w.BoostSectorID] += 0.0012
		}

		if w.LongevityUnlock && w.Maturity >= 0.30 {
			comp.GlobalLongevityYears = kernel.Clamp(w.Maturity*12.0, 0, 12.0)
		}
	}

	// Apply structural sector shifts quarterly to active equity markets & firm productivity.
	if ws.Clock.IsQuarterBoundary(ws.Clock.Tick) && len(boostBySector) > 0 {
		for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
			ent := ws.Entities.Get(mid)
			if ent == nil || !ent.Alive {
				continue
			}
			mc, hasM, _ := kernel.GetComponent[modern.MarketComponent](ent, ctx.Components, modern.CompMarket)
			if !hasM {
				continue
			}
			if shift := boostBySector[mc.SectorID]; shift != 0 {
				nextPrice := kernel.Amount(math.Round(float64(mc.Price) * (1.0 + shift)))
				if nextPrice < 100 {
					nextPrice = 100
				}
				mc.Price = nextPrice
				_ = kernel.SetComponent(ent, ctx.Components, modern.CompMarket, mc)
			}
		}
		for _, bid := range ws.Entities.ByKind(kernel.KindBusiness) {
			ent := ws.Entities.Get(bid)
			if ent == nil || !ent.Alive {
				continue
			}
			fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](ent, ctx.Components, modern.CompFirm)
			if !hasF {
				continue
			}
			if shift := boostBySector[fc.SectorID]; shift > 0 {
				fc.Productivity = kernel.Clamp(fc.Productivity+shift*1.5, 0.5, 2.5)
				_ = kernel.SetComponent(ent, ctx.Components, modern.CompFirm, fc)
			}
		}
	}

	// Apply biotech longevity health cushioning every half-year for actors with longevity therapy or global longevity breakthroughs.
	halfYear := max(kernel.Tick(ws.Clock.TicksPerYearInt()/2), 1)
	if ws.Clock.Tick > 0 && ws.Clock.Tick%halfYear == 0 {
		for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
			pEnt := ws.Entities.Get(pid)
			if pEnt == nil || !pEnt.Alive {
				continue
			}
			pc, hasP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson)
			if !hasP {
				continue
			}
			if pc.BioAgeOffsetYears > 0 && pc.AgeYears >= 40 {
				cushion := kernel.Clamp(pc.BioAgeOffsetYears*0.08, 0.2, 2.0)
				pEnt.BaseStats["core:stat:health"] = kernel.Clamp(pEnt.BaseStats["core:stat:health"]+cushion, 0, 100)
			}
		}
	}

	return kernel.SetComponent(poolEnt, ctx.Components, modern.CompTechWaves, comp)
}

func findOrCreatePool(ws *kernel.WorldState, reg *kernel.ComponentRegistry, rs *modern.WorldRuleset) *kernel.Entity {
	for _, id := range ws.Entities.ByKind(kernel.KindPool) {
		ent := ws.Entities.Get(id)
		if ent != nil && ent.Alive && modern.IsCanonicalPoolDefID(ent.DefID, "techwaves") {
			return ent
		}
	}
	var initWaves []modern.TechWaveRecord
	if rs != nil && len(rs.TechWaves) > 0 {
		initWaves = append(initWaves, rs.TechWaves...)
	} else if rs == nil || rs.InheritModern2026 {
		initWaves = DefaultWaves()
	}
	ent := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPool,
		DefID:     PoolDefID,
		NameRef:   kernel.NewTextRef("modern.pool.techwaves", nil),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(ent, reg, modern.CompTechWaves, modern.TechWavesComponent{Waves: initWaves})
	return ent
}
