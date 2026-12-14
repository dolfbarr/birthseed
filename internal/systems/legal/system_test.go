package legal_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/legal"
)

func TestLegalComplianceRiskIndictmentAndIncarcerationRelease(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	cal := kernel.CalendarDef{StartYear: 2026, TicksPerYear: 12}
	res := []kernel.ResourceDef{{ID: kernel.ReserveCurrency, Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0}}
	ws := kernel.NewWorldState(1901, cal, res, 1, 2, 3)
	ws.Entities.Add(kernel.Entity{ID: 1, Kind: kernel.KindPool, Alive: true})
	ws.Entities.Add(kernel.Entity{ID: 2, Kind: kernel.KindPool, Alive: true})
	ws.Entities.Add(kernel.Entity{ID: 3, Kind: kernel.KindPool, Alive: true})

	cEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:usa", Alive: true})
	_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:           "USA",
		Currency:       kernel.ReserveCurrency,
		LobbyInfluence: 0.40,
	})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:1", Alive: true})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		DefID:     "modern:person:player",
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:stress": 20, "core:stat:reputation": 40},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, kernel.ReserveCurrency, 300_000_000, "test:seed") // $3M
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           30,
		ResidenceCountryID: cEnt.ID,
		OffshoreBalanceUSD: 100_000_000, // $1M offshore -> high visibility
		ComplianceRisk:     55.0,
		LegalStatus:        modern.LegalStatusClean,
	})

	sys := legal.New()
	if sys.Name() != "modern:legal" || sys.Phase() != kernel.PhaseEvents {
		t.Fatalf("unexpected metadata: %s %v", sys.Name(), sys.Phase())
	}
	if odds := legal.ComputeTrialAcquittalOdds(2, 50); odds < 0.85 || odds > 0.90 {
		t.Fatalf("expected high elite-defense acquittal odds, got %.2f", odds)
	}

	bus := kernel.NewEventBus()
	for tick := kernel.Tick(1); tick <= 6; tick++ {
		ws.Clock.Tick = tick
		ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d: %v", tick, err)
		}
	}
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != legal.StoryletTaxEnforcement || len(ws.PendingInterrupts[0].Choices) != 3 {
		t.Fatalf("expected 1 tax_enforcement_hearing interrupt with 3 choices, got %+v", ws.PendingInterrupts)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pc.LegalStatus != modern.LegalStatusIndicted || pc.FineOwedUSD <= 0 {
		t.Fatalf("expected indicted status with positive fine, got %+v", pc)
	}

	// Simulate incarceration arc: verify employment is suspended and actor is released on IncarceratedUntilTick.
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: firm.ID, MonthlySalary: 500_000})
	pc.LegalStatus = modern.LegalStatusIncarcerated
	pc.IncarceratedUntilTick = ws.Clock.Tick + 3
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	for i := 0; i < 3; i++ {
		ws.Clock.Tick++
		ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("incarceration tick %d: %v", i, err)
		}
		if i == 0 {
			if len(ws.Graph.Outgoing(actor.ID, kernel.RelEmployedBy)) != 0 {
				t.Fatal("expected employment suspended during incarceration")
			}
		}
	}
	after, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if after.LegalStatus != modern.LegalStatusClean || after.IncarceratedUntilTick != 0 {
		t.Fatalf("expected clean release on target tick, got %+v", after)
	}

	// Verify clean decay clears under_audit when offshore=0 and liquid<$2M.
	_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cEnt.ID, kernel.ReserveCurrency, 295_000_000, "test:drain", false)
	after.OffshoreBalanceUSD = 0
	after.ComplianceRisk = 25.5
	after.LegalStatus = modern.LegalStatusUnderAudit
	after.LegalDefenseTier = 1
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, after)
	ws.Clock.Tick++
	_ = sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg})
	decayed, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if decayed.LegalStatus != modern.LegalStatusClean {
		t.Fatalf("expected audit status cleared on low risk decay, got %+v", decayed)
	}

	// Verify minors (< 18) never accumulate adult tax compliance risk or receive enforcement hearings.
	ws.PendingInterrupts = nil
	ws.StoryletCooldowns = map[string]kernel.Tick{}
	minor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(minor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           16,
		ResidenceCountryID: cEnt.ID,
		OffshoreBalanceUSD: 50_000_000,
		ComplianceRisk:     60.0,
		LegalStatus:        modern.LegalStatusClean,
	})
	ws.ActiveActorID = minor.ID
	for i := 0; i < 4; i++ {
		ws.Clock.Tick++
		_ = sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg})
	}
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected 0 tax enforcement interrupts for age 16 minor, got %+v", ws.PendingInterrupts)
	}

	// Verify Permanent Establishment (+0.8/mo) applies only for non-GM foreign PlayerOwned business after >= 6m in non-territorial country.
	fr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(fr, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "usd"})
	frCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(frCity, reg, modern.CompCity, modern.CityComponent{CountryID: fr.ID, MedianFormalWage: 400_000})
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{CityID: frCity.ID, PlayerOwned: true, HasGM: false})

	peOwner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(peOwner, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 34, ResidenceCountryID: cEnt.ID, ResidencyMonths: 8, ComplianceRisk: 10.0, LegalStatus: modern.LegalStatusClean,
	})
	ws.Graph.Add(kernel.Relation{From: peOwner.ID, To: biz.ID, Kind: kernel.RelOwns, CreatedAt: 1})
	ws.ActiveActorID = peOwner.ID
	ws.Clock.Tick++
	_ = sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg})
	peAfter, _, _ := kernel.GetComponent[modern.PersonComponent](peOwner, reg, modern.CompPerson)
	// Base clean decay (-0.85) + lobby (+0.35) + PE risk (+0.80) = +0.30 net drift -> ComplianceRisk ~10.30.
	if peAfter.ComplianceRisk < 10.25 {
		t.Fatalf("expected PE +0.8/mo risk offset (~10.30), got %.2f", peAfter.ComplianceRisk)
	}
	// Assigning HasGM=true clears PE risk -> -0.50 net drift (~9.80).
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{CityID: frCity.ID, PlayerOwned: true, HasGM: true})
	ws.Clock.Tick++
	_ = sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg})
	gmAfter, _, _ := kernel.GetComponent[modern.PersonComponent](peOwner, reg, modern.CompPerson)
	if gmAfter.ComplianceRisk > peAfter.ComplianceRisk-0.45 {
		t.Fatalf("expected HasGM=true to remove PE risk (drop ~0.50 from %.2f), got %.2f", peAfter.ComplianceRisk, gmAfter.ComplianceRisk)
	}
}
