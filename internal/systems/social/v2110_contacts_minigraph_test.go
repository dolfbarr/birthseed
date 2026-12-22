package social_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/social"
)

func TestV2110SpawnedContactsRealCareersAndNPCMiniGraphEdges(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(202611, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: us.ID, MedianFormalWage: 500_000, Population: 5_000_000,
	})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 25,
	})

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 15, "core:stat:education": 80, "core:stat:reputation": 60},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, CitizenshipCountryID: us.ID, ResidenceCountryID: us.ID, ResidenceCityID: city.ID,
		EnrolledDegree: modern.DegreeMasters, DegreeMonthsLeft: 12,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID, SectorID: "tech", Rung: 2, Currency: "usd", MonthlySalary: 600_000,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{})

	// Seed 6 living circle contacts in the same city to test deterministic NPC-to-NPC mini-graph edges.
	var circleIDs []kernel.EntityID
	for i := 0; i < 6; i++ {
		npc := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true,
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:education": 65},
		})
		_ = kernel.SetComponent(npc, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 27 + i, ResidenceCountryID: us.ID, ResidenceCityID: city.ID,
		})
		_ = kernel.SetComponent(npc, reg, modern.CompCareer, modern.CareerComponent{
			EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID, SectorID: "tech", Rung: 1, Currency: "usd", MonthlySalary: 500_000,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: npc.ID, Kind: kernel.RelFriend, Symmetric: true, Strength: 65})
		circleIDs = append(circleIDs, npc.ID)
	}

	sys := social.New(hh.ID)
	bus := kernel.NewEventBus()
	for tick := kernel.Tick(1); tick <= 36; tick++ {
		ws.Clock.Tick = tick
		ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("social tick %d: %v", tick, err)
		}
	}

	// 1. Verify newly spawned Boss/Professor/Mentor/Colleague/Rival contacts have real CareerComponent + RelEmployedBy + seeded cash.
	foundRealContact := false
	for _, kind := range []string{kernel.RelBoss, kernel.RelColleague, kernel.RelProfessor, kernel.RelMentor, kernel.RelRival, kernel.RelProtege} {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kind) {
			other := ws.Entities.Get(edge.OtherEnd(actor.ID))
			if other == nil || !other.Alive {
				continue
			}
			car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](other, reg, modern.CompCareer)
			if hasCar && car.EmployerID != 0 && car.MonthlySalary > 0 && ws.Ledger.Balance(other.ID, "usd") > 0 && len(ws.Graph.Outgoing(other.ID, kernel.RelEmployedBy)) > 0 {
				foundRealContact = true
				break
			}
		}
	}
	if !foundRealContact {
		t.Fatal("expected spawned social contacts to have real CareerComponent, RelEmployedBy, and seeded ledger balance")
	}

	// 2. Verify NPC-to-NPC mini-graph formed at least one real bilateral edge among the actor's circle.
	npcToNpcEdges := 0
	for _, cid := range circleIDs {
		for _, k := range []string{kernel.RelFriend, kernel.RelColleague, kernel.RelPartner, kernel.RelRival} {
			for _, e := range ws.Graph.Outgoing(cid, k) {
				if e.OtherEnd(cid) != actor.ID {
					npcToNpcEdges++
				}
			}
		}
	}
	if npcToNpcEdges == 0 {
		t.Fatal("expected deterministic NPC-to-NPC mini-graph edges among living contacts over 36 ticks")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}
