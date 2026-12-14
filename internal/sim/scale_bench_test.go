package sim_test

import (
	"context"
	"fmt"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
	"birthseed/internal/systems/macro"
)

// BenchmarkScale100RegionsWithSQLite validates the Day-1 scaling target (< 10ms/tick) with:
//   - 100 countries/regions (with clearing pools & macro/policy systems active)
//   - 1,000 person entities
//   - 10,000 active modifiers in ModifierStack
//   - Real SQLite TimelineStore batched RecordTurn commits + async gzip.BestSpeed keyframes every 60 ticks.
func BenchmarkScale100RegionsWithSQLite(b *testing.B) {
	eng, err := sim.NewPlayableModernEngine(2026, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		b.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	baseCountries := ws.Entities.ByKind(kernel.KindCountry)
	baseCities := ws.Entities.ByKind(kernel.KindCity)
	templateCityEnt := ws.Entities.Get(baseCities[0])
	templateCity, _, _ := kernel.GetComponent[modern.CityComponent](templateCityEnt, eng.Components, modern.CompCity)
	templateCountryEnt := ws.Entities.Get(baseCountries[0])
	templateCountry, _, _ := kernel.GetComponent[modern.CountryComponent](templateCountryEnt, eng.Components, modern.CompCountry)

	// Scale up to 100 total countries and 100 cities.
	allCities := append([]kernel.EntityID(nil), baseCities...)
	for i := len(baseCountries); i < 100; i++ {
		cEnt := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindCountry,
			DefID: fmt.Sprintf("bench:country:%03d", i),
			BaseStats: map[kernel.StatID]float64{
				macro.StatGDPGrowth:    0.025,
				macro.StatInflation:    0.03,
				macro.StatPolicyRate:   0.04,
				macro.StatUnemployment: 0.05,
				macro.StatStability:    75,
			},
			Alive: true,
		})
		cc := templateCountry
		cc.ISO3 = fmt.Sprintf("R%02d", i)
		_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, cc)

		cityEnt := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindCity,
			DefID: fmt.Sprintf("bench:city:%03d", i),
			Alive: true,
		})
		ci := templateCity
		ci.CountryID = cEnt.ID
		_ = kernel.SetComponent(cityEnt, eng.Components, modern.CompCity, ci)
		allCities = append(allCities, cityEnt.ID)
	}

	// Scale up to 1,000 person entities distributed across the 100 regions.
	allPeople := ws.Entities.ByKind(kernel.KindPerson)
	for i := len(allPeople); i < 1000; i++ {
		cityID := allCities[i%len(allCities)]
		ci, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), eng.Components, modern.CompCity)
		pEnt := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			DefID: fmt.Sprintf("bench:person:%04d", i),
			BaseStats: map[kernel.StatID]float64{
				"core:stat:health":       85,
				"core:stat:stress":       25,
				"core:stat:education":    50,
				"core:stat:credit_score": 680,
			},
			Alive: true,
		})
		_ = ws.Ledger.Mint(0, pEnt.ID, templateCountry.Currency, 5_000_000, "bench_seed")
		_ = kernel.SetComponent(pEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
			BirthTick:             -216,
			AgeYears:              18,
			ResidenceCountryID:    ci.CountryID,
			ResidenceCityID:       cityID,
			TaxResidencyCountryID: ci.CountryID,
			LifestyleTier:         modern.LifestyleModest,
			BandwidthCap:          100,
		})
		allPeople = append(allPeople, pEnt.ID)
	}

	// Populate 10,000 active modifiers across actors & regions.
	for i := 0; i < 10_000; i++ {
		targetID := allPeople[i%len(allPeople)]
		_ = ws.Modifiers.Add(kernel.Modifier{
			ID:       fmt.Sprintf("bench_mod_%05d", i),
			EntityID: targetID,
			Stat:     "core:stat:education",
			Op:       kernel.ModAdd,
			Value:    0.01,
		})
	}

	ctx := context.Background()
	store, err := storage.OpenTimelineStore(ctx, b.TempDir())
	if err != nil {
		b.Fatalf("OpenTimelineStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	initSnap, err := eng.EncodeSnapshot()
	if err != nil {
		b.Fatalf("EncodeSnapshot: %v", err)
	}
	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID:          "bench",
		Name:        "Scale Bench",
		Seed:        ws.Seed,
		PackSimHash: eng.Bundle.SimPackHash(),
		Packs:       eng.Bundle.Order,
	}, initSnap); err != nil {
		b.Fatalf("CreateTimeline: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			choiceID := ""
			if len(intr.Choices) > 0 {
				choiceID = intr.Choices[0].ID
			}
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choiceID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
		}
		tr, sErr := eng.StepOneTick()
		if sErr != nil {
			b.Fatalf("StepOneTick %d: %v", i, sErr)
		}
		if err := store.RecordTurn(ctx, "bench", storage.TurnBatch{
			HeadTick:     ws.Clock.Tick,
			HeadChronSeq: ws.ChronSeqCounter,
			NewChronicle: tr.NewChronicle,
			Telemetry: []storage.TelemetryPoint{{
				Tick:     ws.Clock.Tick,
				EntityID: ws.ActiveActorID,
				Metric:   "net_worth_usd",
				Value:    float64(eng.NetWorthUSD(ws.ActiveActorID)),
			}},
		}); err != nil {
			b.Fatalf("RecordTurn %d: %v", i, err)
		}
		if ws.Clock.Tick%60 == 0 {
			if raw, eErr := eng.EncodeSnapshot(); eErr == nil {
				store.SaveKeyframeAsync("bench", ws.Clock.Tick, 0, raw)
			}
		}
	}
	b.StopTimer()
}
