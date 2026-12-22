package household

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// tickGarageMonthly advances vehicle wear, collector classic appreciation, and soft-capped
// multi-vehicle storage/insurance upkeep via SFC (Actor -> Country HouseholdPoolID).
func tickGarageMonthly(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	cc modern.CountryComponent,
	depth kernel.Amount,
) {
	ws := ctx.State
	if ws == nil || ent == nil {
		return
	}
	gc, hasGC, err := kernel.GetComponent[modern.GarageComponent](ent, ctx.Components, modern.CompGarage)
	if err != nil || !hasGC || len(gc.Vehicles) == 0 {
		return
	}

	// 1. Soft-capped multi-vehicle storage & climate-bay insurance upkeep (SFC).
	storagePaid := true
	upkeepUSD := modern.GarageMonthlyStorageUpkeepUSD(gc)
	if upkeepUSD > 0 && cc.HouseholdPoolID != 0 {
		resCcy := ws.ReserveCurrency()
		upkeepLocal := modern.ConvertCurrencyFX(ws, upkeepUSD, resCcy, cc.Currency)
		if upkeepLocal > 0 {
			if payErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, upkeepLocal, depth, "garage:storage_upkeep"); payErr != nil {
				storagePaid = false
			}
		}
	}

	// 2. Deterministic monthly condition wear & collector appreciation.
	for i := range gc.Vehicles {
		v := &gc.Vehicles[i]
		wear := 0.65
		switch v.Kind {
		case modern.VehicleKindMotorbike:
			wear = 0.80
		case modern.VehicleKindCollector:
			wear = 0.25
		}
		if !storagePaid {
			wear += 1.50
		}
		v.Condition = kernel.Clamp(v.Condition-wear, 5.0, 100.0)
		if v.Kind == modern.VehicleKindCollector && v.Condition >= 75.0 && storagePaid {
			v.ClassicAppreciation = kernel.Clamp(v.ClassicAppreciation+0.003, 0, 1.50)
		}
	}
	_ = kernel.SetComponent(ent, ctx.Components, modern.CompGarage, gc)
}
