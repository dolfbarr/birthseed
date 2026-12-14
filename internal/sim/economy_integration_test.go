package sim_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/systems/macro"
)

func TestModernEconomyIntegrationFeedbackLoops(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewModernEngine(99, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	ws := eng.State

	var deuID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(cid)
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, eng.Components, modern.CompCountry)
		if ok && cc.ISO3 == "DEU" {
			deuID = cid
			break
		}
	}
	deuEnt := ws.Entities.Get(deuID)
	deuEnt.BaseStats[macro.StatInflation] = 0.14
	rateBefore := deuEnt.BaseStats[macro.StatPolicyRate]

	for i := 0; i < 6; i++ {
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
	}
	if deuEnt.BaseStats[macro.StatPolicyRate] <= rateBefore+0.02 {
		t.Fatalf("expected Taylor rule to hike rate on 14%% CPI: before=%f after=%f", rateBefore, deuEnt.BaseStats[macro.StatPolicyRate])
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation check failed: %v", err)
	}
}
