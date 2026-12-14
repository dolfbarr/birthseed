package politics_test

import (
	"reflect"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/politics"
)

func TestPoliticsElectionsDynamicTaxesCapitalControlsAndDeterminism(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	cal := kernel.CalendarDef{StartYear: 2026, TicksPerYear: 12}
	res := []kernel.ResourceDef{{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0}}

	newState := func(infl, unemp, gdp, stab, lobby float64) (*kernel.WorldState, kernel.EntityID) {
		ws := kernel.NewWorldState(101, cal, res, 1, 2, 3)
		ws.Entities.Add(kernel.Entity{ID: 1, Kind: kernel.KindPool, Alive: true})
		ws.Entities.Add(kernel.Entity{ID: 2, Kind: kernel.KindPool, Alive: true})
		ws.Entities.Add(kernel.Entity{ID: 3, Kind: kernel.KindPool, Alive: true})
		c := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindCountry, DefID: "modern:country:test", Alive: true,
			BaseStats: map[kernel.StatID]float64{
				"modern:stat:gdp_growth":   gdp,
				"modern:stat:inflation":    infl,
				"modern:stat:unemployment": unemp,
				"modern:stat:stability":    stab,
			},
		})
		_ = kernel.SetComponent(c, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: "TST", Currency: "usd", IncomeTaxRate: 0.28, CapGainsTaxRate: 0.20,
			InheritanceTaxRate: 0.10, LobbyInfluence: lobby,
		})
		return ws, c.ID
	}

	sys := politics.New()
	if sys.Name() != "modern:politics" || sys.Phase() != kernel.PhaseWorldMacro {
		t.Fatalf("unexpected politics metadata: %s %v", sys.Name(), sys.Phase())
	}

	// 1. Acute inflation crisis triggers emergency capital controls AND populist/state-cap election swing!
	wsCrisis, cidCrisis := newState(0.24, 0.16, -0.03, 35, 0.0)
	ctxCrisis := &kernel.TickContext{State: wsCrisis, Components: reg}
	for tick := kernel.Tick(0); tick <= 30; tick++ {
		wsCrisis.Clock.Tick = tick
		if err := sys.Tick(ctxCrisis); err != nil {
			t.Fatalf("crisis tick %d: %v", tick, err)
		}
	}
	ccCrisis, _, _ := kernel.GetComponent[modern.CountryComponent](wsCrisis.Entities.Get(cidCrisis), reg, modern.CompCountry)
	if ccCrisis.CapitalControlRate <= 0 {
		t.Fatalf("expected emergency capital controls under 24%% inflation, got %+v", ccCrisis)
	}
	if ccCrisis.RulingCoalition != modern.CoalitionPopulist && ccCrisis.RulingCoalition != modern.CoalitionStateCap {
		t.Fatalf("expected populist/state_cap election swing in crisis, got %s", ccCrisis.RulingCoalition)
	}
	if ccCrisis.NextElectionTick <= 30 {
		t.Fatalf("expected NextElectionTick advanced by 48 ticks, got %d", ccCrisis.NextElectionTick)
	}

	// 2. Booming economy + strong pro-market lobbying yields pro-market coalition & lower taxes!
	wsBoom, cidBoom := newState(0.02, 0.03, 0.05, 88, 0.95)
	ctxBoom := &kernel.TickContext{State: wsBoom, Components: reg}
	for tick := kernel.Tick(0); tick <= 30; tick++ {
		wsBoom.Clock.Tick = tick
		if err := sys.Tick(ctxBoom); err != nil {
			t.Fatalf("boom tick %d: %v", tick, err)
		}
	}
	ccBoom, _, _ := kernel.GetComponent[modern.CountryComponent](wsBoom.Entities.Get(cidBoom), reg, modern.CompCountry)
	if ccBoom.RulingCoalition != modern.CoalitionProMarket || ccBoom.IncomeTaxRate >= 0.28 {
		t.Fatalf("expected pro_market tax cut under boom+lobbying, got coalition=%s incTax=%.3f", ccBoom.RulingCoalition, ccBoom.IncomeTaxRate)
	}

	// 3. Centrist steady economy moderates capital controls & matches exact determinism across runs.
	wsA, cidA := newState(0.025, 0.05, 0.015, 92, 0.01)
	wsB, cidB := newState(0.025, 0.05, 0.015, 92, 0.01)
	for _, pair := range []struct {
		ws  *kernel.WorldState
		cid kernel.EntityID
	}{{wsA, cidA}, {wsB, cidB}} {
		cEnt := pair.ws.Entities.Get(pair.cid)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry)
		cc.CapitalControlRate = 0.08
		_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, cc)
		ctx := &kernel.TickContext{State: pair.ws, Components: reg}
		for tick := kernel.Tick(0); tick <= 80; tick++ {
			pair.ws.Clock.Tick = tick
			if err := sys.Tick(ctx); err != nil {
				t.Fatalf("steady tick %d: %v", tick, err)
			}
		}
	}
	ccA, _, _ := kernel.GetComponent[modern.CountryComponent](wsA.Entities.Get(cidA), reg, modern.CompCountry)
	ccB, _, _ := kernel.GetComponent[modern.CountryComponent](wsB.Entities.Get(cidB), reg, modern.CompCountry)
	if !reflect.DeepEqual(ccA, ccB) {
		t.Fatalf("non-deterministic politics result: %+v vs %+v", ccA, ccB)
	}
}
