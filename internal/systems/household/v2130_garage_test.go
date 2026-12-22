package household

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2130TickGarageMonthlyWearAppreciationAndSFC(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(21301, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = ws.Ledger.Transfer(0, hhPool.ID, actor.ID, "usd", 500_000, "test:seed", true)

	_ = kernel.SetComponent(actor, reg, modern.CompGarage, modern.GarageComponent{
		Vehicles: []modern.VehicleRecord{
			{ID: "veh_1", ItemID: "commuter_car", Kind: modern.VehicleKindCar, Condition: 95, BaseValueUSD: 1_750_000},
			{ID: "veh_2", ItemID: "commuter_scooter_moto", Kind: modern.VehicleKindMotorbike, Condition: 90, BaseValueUSD: 600_000},
			{ID: "veh_3", ItemID: "classic_collector_car", Kind: modern.VehicleKindCollector, Condition: 92, BaseValueUSD: 95_000_000},
		},
	})
	cc := modern.CountryComponent{ISO3: "USA", Currency: "usd", HouseholdPoolID: hhPool.ID}
	ctx := &kernel.TickContext{State: ws, Components: reg}

	balBefore := ws.Ledger.Balance(actor.ID, "usd")
	tickGarageMonthly(ctx, actor, cc, 1_000_000_000)
	balAfter := ws.Ledger.Balance(actor.ID, "usd")
	if balAfter >= balBefore {
		t.Fatalf("expected multi-vehicle storage upkeep deducted: before=%d after=%d", balBefore, balAfter)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after garage tick: %v", err)
	}
	gc, _, _ := kernel.GetComponent[modern.GarageComponent](actor, reg, modern.CompGarage)
	if gc.Vehicles[0].Condition >= 95 || gc.Vehicles[1].Condition >= 90 {
		t.Fatalf("expected condition wear on car/motorbike: %+v", gc.Vehicles)
	}
	if gc.Vehicles[2].ClassicAppreciation <= 0 {
		t.Fatalf("expected collector car classic appreciation > 0, got %+v", gc.Vehicles[2])
	}

	// Unpaid storage upkeep degrades condition faster without crashing or violating conservation.
	_ = ws.Ledger.Transfer(0, actor.ID, hhPool.ID, "usd", ws.Ledger.Balance(actor.ID, "usd"), "test:drain", false)
	condBefore := gc.Vehicles[0].Condition
	tickGarageMonthly(ctx, actor, cc, 1_000_000_000)
	gc2, _, _ := kernel.GetComponent[modern.GarageComponent](actor, reg, modern.CompGarage)
	if gc2.Vehicles[0].Condition >= condBefore-1.5 {
		t.Fatalf("expected accelerated wear when storage unpaid: before=%v after=%v", condBefore, gc2.Vehicles[0].Condition)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after unpaid garage tick: %v", err)
	}
}
