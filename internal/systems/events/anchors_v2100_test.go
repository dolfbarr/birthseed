package events

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2100PassiveAnchorCaptureAndSafeEchoConsumption(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(777, kernel.CalendarDef{StartYear: 2026, TicksPerYear: 12}, nil, 1, 2, 3)
	ws.Clock.Tick = 240 // 20 years elapsed

	birthCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	resCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	mentorLive := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	spouseDead := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	empEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mentorLive.ID, Kind: kernel.RelMentor})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouseDead.ID, Kind: kernel.RelSpouse})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns})

	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: empEnt.ID, CareerDefID: "modern:career:swe"})
	_ = kernel.SetComponent(actor, reg, modern.CompCreative, modern.CreativeStudioComponent{
		Catalog: []modern.CreativeWorkRecord{{ID: "work_1", Medium: modern.CreativeMediumFilm}},
	})

	pc := modern.PersonComponent{
		AgeYears:        42,
		BirthCityID:     birthCity.ID,
		ResidenceCityID: resCity.ID,
		EnrolledDegree:  "bachelor",
		EnrolledMajor:   "cs",
		BankruptcyCount: 1,
		CivicOffice:     &modern.CivicOfficeState{Rung: 2, Track: "electoral"},
	}

	if !capturePassiveMemoryAnchors(ws, reg, actor, &pc) {
		t.Fatal("expected passive anchors captured")
	}
	if len(pc.MemoryAnchors) < 9 {
		t.Fatalf("expected >= 9 anchor kinds captured, got %d", len(pc.MemoryAnchors))
	}

	// Age all captured anchors back to tick 0 so they qualify as mature (>15y at tick 240).
	for i := range pc.MemoryAnchors {
		pc.MemoryAnchors[i].Tick = 0
	}

	// Live mentor target resolves to mentorLive.ID.
	stMentor := modern.StoryletDef{ID: "echo_m", RequireAnchorKind: modern.AnchorKindMentor, MinAnchorAgeYears: 15}
	tid, ok := consumeMatchedAnchor(ws, &pc, stMentor)
	if !ok || tid != mentorLive.ID {
		t.Fatalf("expected live mentor target %d, got tid=%d ok=%v", mentorLive.ID, tid, ok)
	}
	// Second consumption returns false (already echoed).
	if _, ok2 := consumeMatchedAnchor(ws, &pc, stMentor); ok2 {
		t.Fatal("expected already-echoed mentor anchor not consumed twice")
	}

	// Deceased spouse target resolves to 0 (no zombie dialogue) while still matching anchor.
	stFam := modern.StoryletDef{ID: "echo_f", RequireAnchorKind: modern.AnchorKindFamily}
	tidDead, okDead := consumeMatchedAnchor(ws, &pc, stFam)
	if !okDead || tidDead != 0 {
		t.Fatalf("expected deceased target suppressed to 0, got tid=%d ok=%v", tidDead, okDead)
	}

	// Nil guards
	if capturePassiveMemoryAnchors(nil, reg, actor, &pc) {
		t.Fatal("expected false on nil ws")
	}
	if _, okNil := consumeMatchedAnchor(nil, &pc, stMentor); okNil {
		t.Fatal("expected false on nil ws")
	}
}
