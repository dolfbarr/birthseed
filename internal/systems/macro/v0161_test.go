package macro_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/macro"
)

func TestV0161SovereignHaircutBumpsBondOwnerCrisisAdaptation(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(1616, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cc := modern.CountryComponent{ISO3: "ARG", Currency: "usd", CPIIndex: 1.0}
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, cc)

	holder := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(holder, reg, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: cty.ID})

	bond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bond, reg, modern.CompBond, modern.BondHoldingComponent{
		CountryID: cty.ID, Currency: "usd", Principal: 1_000_000, CouponRate: 0.08,
	})
	ws.Graph.Add(kernel.Relation{From: holder.ID, To: bond.ID, Kind: kernel.RelOwns})

	ws.Clock.Tick = 12
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	if err := macro.ApplySovereignHaircut(ctx, cty, &cc, 0.30, 12); err != nil {
		t.Fatalf("ApplySovereignHaircut: %v", err)
	}

	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](holder, reg, modern.CompPerson)
	if pcAfter.CrisisAdaptation < 0.29 || pcAfter.CrisisAdaptation > 0.31 {
		t.Fatalf("expected CrisisAdaptation=0.30 after sovereign haircut, got %.3f", pcAfter.CrisisAdaptation)
	}
}
