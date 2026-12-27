package social

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV321NPCMiniGraphKinshipAndInLawGuard(t *testing.T) {
	t.Parallel()

	comps := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(comps)

	makeWorld := func(seed uint64, relA, relB string) (*kernel.WorldState, *kernel.Entity, *kernel.Entity, modern.PersonComponent) {
		ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
		city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		active := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		ws.ActiveActorID = active.ID
		_ = kernel.SetComponent(active, comps, modern.CompPerson, modern.PersonComponent{
			AgeYears:        18,
			ResidenceCityID: city.ID,
		})

		entA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		pcA := modern.PersonComponent{
			AgeYears:            65,
			BiologicalSex:       modern.BioSexFemale,
			ResidenceCityID:     city.ID,
			RomanticOrientation: modern.OrientHetero,
		}
		_ = kernel.SetComponent(entA, comps, modern.CompPerson, pcA)

		entB := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		pcB := modern.PersonComponent{
			AgeYears:            66,
			BiologicalSex:       modern.BioSexMale,
			ResidenceCityID:     city.ID,
			RomanticOrientation: modern.OrientHetero,
		}
		_ = kernel.SetComponent(entB, comps, modern.CompPerson, pcB)

		ws.Graph.Add(kernel.Relation{
			From:      active.ID,
			To:        entA.ID,
			Kind:      relA,
			Symmetric: relA == kernel.RelFriend || relA == kernel.RelPartner || relA == kernel.RelInLaw || relA == kernel.RelSibling || relA == kernel.RelSpouse,
			Strength:  72,
		})
		ws.Graph.Add(kernel.Relation{
			From:      active.ID,
			To:        entB.ID,
			Kind:      relB,
			Symmetric: relB == kernel.RelFriend || relB == kernel.RelPartner || relB == kernel.RelInLaw || relB == kernel.RelSibling || relB == kernel.RelSpouse,
			Strength:  72,
		})
		return ws, entA, entB, pcA
	}

	sys := &System{}

	// 1. Maternal grandmother & paternal grandfather (both RelGrandparent of active actor)
	// plus other family/in-law/partner pairs MUST NEVER form RelPartner across 400 seeds/ticks.
	forbiddenPairs := [][2]string{
		{kernel.RelGrandparent, kernel.RelGrandparent},
		{kernel.RelParent, kernel.RelAuntUncle},
		{kernel.RelSibling, kernel.RelInLaw},
		{kernel.RelPartner, kernel.RelAuntUncle},
		{kernel.RelSpouse, kernel.RelGrandparent},
		{kernel.RelChild, kernel.RelInLaw},
	}
	for _, pair := range forbiddenPairs {
		for seed := uint64(321001); seed < 321401; seed++ {
			ws, entA, entB, pcA := makeWorld(seed, pair[0], pair[1])
			ws.Clock.Tick = kernel.Tick(seed % 120)
			ctx := &kernel.TickContext{State: ws, Components: comps}
			sys.maybeFormNPCMiniGraphEdge(ctx, ws, entA, &pcA, modern.CareerComponent{}, false)
			if len(ws.Graph.FindBetween(entA.ID, entB.ID, kernel.RelPartner)) > 0 {
				t.Fatalf("forbidden RelPartner formed between active actor's %s and %s at seed=%d", pair[0], pair[1], seed)
			}
		}
	}

	// 2. Positive control: two non-kin friends of active actor CAN still form RelPartner so we prove the path is active.
	formedPartner := false
	for seed := uint64(321001); seed < 321501; seed++ {
		ws, entA, entB, pcA := makeWorld(seed, kernel.RelFriend, kernel.RelFriend)
		ws.Clock.Tick = kernel.Tick(seed % 120)
		ctx := &kernel.TickContext{State: ws, Components: comps}
		sys.maybeFormNPCMiniGraphEdge(ctx, ws, entA, &pcA, modern.CareerComponent{}, false)
		if len(ws.Graph.FindBetween(entA.ID, entB.ID, kernel.RelPartner)) > 0 {
			formedPartner = true
			break
		}
	}
	if !formedPartner {
		t.Fatal("expected non-kin friends to be able to form RelPartner in maybeFormNPCMiniGraphEdge")
	}
}
