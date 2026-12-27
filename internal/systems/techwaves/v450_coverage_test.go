package techwaves_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/techwaves"
)

type v450RulesetCatalog struct {
	rs *modern.WorldRuleset
}

func (v450RulesetCatalog) StatDef(kernel.StatID) (kernel.StatDef, bool) {
	return kernel.StatDef{}, false
}

func (v450RulesetCatalog) ItemDef(string) (kernel.ItemDef, bool) { return kernel.ItemDef{}, false }

func (v450RulesetCatalog) ResourceDef(kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}

func (v450RulesetCatalog) SimPackHash() string { return "test" }
func (c v450RulesetCatalog) Ruleset() any      { return c.rs }

func TestV450TechWavesCustomCatalogEmptyPoolAndGuards(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	cal := kernel.CalendarDef{StartYear: 2026, TicksPerYear: 12}

	t.Run("custom ruleset waves and quarter/halfyear entity guards", func(t *testing.T) {
		t.Parallel()

		ws := kernel.NewWorldState(77, cal, nil, 1, 2, 3)
		ws.Clock.Tick = 6 // both quarter boundary (6%3==0) and half-year boundary (6%6==0)

		cat := v450RulesetCatalog{
			rs: &modern.WorldRuleset{
				InheritModern2026: false,
				TechWaves: []modern.TechWaveRecord{
					{
						ID:                 "quantum_compute",
						Phase:              modern.WavePhaseBoom,
						ActivateTick:       0,
						Maturity:           0.50,
						BoostSectorID:      "tech",
						DisruptSectorID:    "finance",
						AutomationPressure: 0.20,
					},
				},
			},
		}

		// Dead market & market missing CompMarket must be skipped.
		deadMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: false})
		_ = kernel.SetComponent(deadMkt, reg, modern.CompMarket, modern.MarketComponent{SectorID: "tech", Price: 10_000})
		noCompMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
		_ = noCompMkt

		// Disrupted market at floor price 100 must clamp at 100 rather than dropping below floor.
		floorMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
		_ = kernel.SetComponent(floorMkt, reg, modern.CompMarket, modern.MarketComponent{SectorID: "finance", Price: 100})

		// Dead business & business missing CompFirm must be skipped.
		deadBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: false})
		_ = kernel.SetComponent(deadBiz, reg, modern.CompFirm, modern.FirmComponent{SectorID: "tech", Productivity: 1.0})
		_ = ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})

		// Dead person & person missing CompPerson must be skipped; young person (<40) unaffected.
		deadPerson := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPerson,
			Alive:     false,
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 60},
		})
		_ = kernel.SetComponent(deadPerson, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 55, BioAgeOffsetYears: 10})
		_ = ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPerson,
			Alive:     true,
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 60},
		})
		youngPerson := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPerson,
			Alive:     true,
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 65},
		})
		_ = kernel.SetComponent(youngPerson, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 32, BioAgeOffsetYears: 10})

		sys := techwaves.New()
		ctx := &kernel.TickContext{State: ws, Components: reg, Catalog: cat}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick: %v", err)
		}

		// Verify custom wave seeded into pool rather than 4 default waves.
		var foundPool *kernel.Entity
		for _, id := range ws.Entities.ByKind(kernel.KindPool) {
			if e := ws.Entities.Get(id); e != nil && e.DefID == techwaves.PoolDefID {
				foundPool = e
			}
		}
		if foundPool == nil {
			t.Fatal("expected techwaves pool to be created")
		}
		tw, ok, _ := kernel.GetComponent[modern.TechWavesComponent](foundPool, reg, modern.CompTechWaves)
		if !ok || len(tw.Waves) != 1 || tw.Waves[0].ID != "quantum_compute" {
			t.Fatalf("expected 1 custom wave quantum_compute, got %+v", tw.Waves)
		}

		fmc, _, _ := kernel.GetComponent[modern.MarketComponent](floorMkt, reg, modern.CompMarket)
		if fmc.Price != 100 {
			t.Fatalf("expected disrupted floor market clamped at 100, got %d", fmc.Price)
		}
		dmc, _, _ := kernel.GetComponent[modern.MarketComponent](deadMkt, reg, modern.CompMarket)
		if dmc.Price != 10_000 {
			t.Fatalf("dead market price mutated: %d", dmc.Price)
		}
		dfc, _, _ := kernel.GetComponent[modern.FirmComponent](deadBiz, reg, modern.CompFirm)
		if dfc.Productivity != 1.0 {
			t.Fatalf("dead business productivity mutated: %f", dfc.Productivity)
		}
		if deadPerson.BaseStats["core:stat:health"] != 60 {
			t.Fatalf("dead person health mutated: %f", deadPerson.BaseStats["core:stat:health"])
		}
		if youngPerson.BaseStats["core:stat:health"] != 65 {
			t.Fatalf("under-40 person should not get longevity health cushion: %f", youngPerson.BaseStats["core:stat:health"])
		}
	})

	t.Run("empty waves pool backfills defaults and missing component returns nil", func(t *testing.T) {
		t.Parallel()

		// 1. Existing pool with empty Waves slice and InheritModern2026=true populates DefaultWaves.
		ws1 := kernel.NewWorldState(11, cal, nil, 1, 2, 3)
		pool1 := ws1.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: techwaves.PoolDefID, Alive: true})
		_ = kernel.SetComponent(pool1, reg, modern.CompTechWaves, modern.TechWavesComponent{})

		sys := techwaves.New()
		if err := sys.Tick(&kernel.TickContext{State: ws1, Components: reg}); err != nil {
			t.Fatalf("Tick empty waves: %v", err)
		}
		tw1, ok1, _ := kernel.GetComponent[modern.TechWavesComponent](pool1, reg, modern.CompTechWaves)
		if !ok1 || len(tw1.Waves) != len(techwaves.DefaultWaves()) {
			t.Fatalf("expected %d default waves backfilled, got %d", len(techwaves.DefaultWaves()), len(tw1.Waves))
		}

		// 2. Existing pool missing CompTechWaves exits cleanly without error.
		ws2 := kernel.NewWorldState(12, cal, nil, 1, 2, 3)
		ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: techwaves.PoolDefID, Alive: true})
		if err := sys.Tick(&kernel.TickContext{State: ws2, Components: reg}); err != nil {
			t.Fatalf("expected nil error when pool lacks CompTechWaves, got %v", err)
		}
	})
}
