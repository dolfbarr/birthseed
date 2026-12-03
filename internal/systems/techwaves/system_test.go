package techwaves_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/techwaves"
)

func TestTechWavesProgressionSectorShiftsLongevityAndDeterminism(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	cal := kernel.CalendarDef{StartYear: 2026, TicksPerYear: 12}
	res := []kernel.ResourceDef{{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0}}

	build := func() (*kernel.WorldState, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
		ws := kernel.NewWorldState(2026, cal, res, 1, 2, 3)
		ws.Entities.Add(kernel.Entity{ID: 1, Kind: kernel.KindPool, Alive: true})
		ws.Entities.Add(kernel.Entity{ID: 2, Kind: kernel.KindPool, Alive: true})
		ws.Entities.Add(kernel.Entity{ID: 3, Kind: kernel.KindPool, Alive: true})

		mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, DefID: "m:tech", Alive: true})
		_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{SectorID: "tech", Price: 100_000})

		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "b:tech", Alive: true})
		_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{SectorID: "tech", Productivity: 1.0})

		person := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, DefID: "p:1", Alive: true,
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 70},
		})
		_ = kernel.SetComponent(person, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 52, BioAgeOffsetYears: 8.0})
		return ws, mkt.ID, biz.ID, person.ID
	}

	ws1, mktID, bizID, personID := build()
	ws2, _, _, _ := build()
	sys := techwaves.New()
	if sys.Name() != "modern:techwaves" || sys.Phase() != kernel.PhaseWorldMacro {
		t.Fatalf("unexpected techwaves metadata: %s %v", sys.Name(), sys.Phase())
	}

	ctx1 := &kernel.TickContext{State: ws1, Components: reg}
	ctx2 := &kernel.TickContext{State: ws2, Components: reg}
	for tick := kernel.Tick(0); tick <= 180; tick++ {
		ws1.Clock.Tick = tick
		ws2.Clock.Tick = tick
		if err := sys.Tick(ctx1); err != nil {
			t.Fatalf("ws1 tick %d: %v", tick, err)
		}
		if err := sys.Tick(ctx2); err != nil {
			t.Fatalf("ws2 tick %d: %v", tick, err)
		}
	}

	mc, _, _ := kernel.GetComponent[modern.MarketComponent](ws1.Entities.Get(mktID), reg, modern.CompMarket)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](ws1.Entities.Get(bizID), reg, modern.CompFirm)
	if mc.Price <= 100_000 {
		t.Fatalf("expected tech equity price boosted by ai_automation/biotech waves, got %d", mc.Price)
	}
	if fc.Productivity <= 1.0 {
		t.Fatalf("expected tech business productivity boosted by wave, got %.3f", fc.Productivity)
	}
	if hp := ws1.Entities.Get(personID).BaseStats["core:stat:health"]; hp <= 70 {
		t.Fatalf("expected longevity therapy health cushioning > 70, got %.2f", hp)
	}

	// Verify biotech_longevity unlocked global longevity bonus and determinism across ws1 & ws2.
	var pool1, pool2 *kernel.Entity
	for _, id := range ws1.Entities.ByKind(kernel.KindPool) {
		if e := ws1.Entities.Get(id); e.DefID == techwaves.PoolDefID {
			pool1 = e
		}
	}
	for _, id := range ws2.Entities.ByKind(kernel.KindPool) {
		if e := ws2.Entities.Get(id); e.DefID == techwaves.PoolDefID {
			pool2 = e
		}
	}
	tw1, _, _ := kernel.GetComponent[modern.TechWavesComponent](pool1, reg, modern.CompTechWaves)
	tw2, _, _ := kernel.GetComponent[modern.TechWavesComponent](pool2, reg, modern.CompTechWaves)
	if tw1.GlobalLongevityYears <= 0 {
		t.Fatalf("expected biotech longevity bonus unlocked by tick 180, got %+v", tw1)
	}
	if len(tw1.Waves) != len(tw2.Waves) || tw1.GlobalLongevityYears != tw2.GlobalLongevityYears {
		t.Fatalf("non-deterministic techwaves: %+v vs %+v", tw1, tw2)
	}
	if len(ctx1.NewChronicle) == 0 {
		t.Fatal("expected chronicle phase transition announcements")
	}
}
