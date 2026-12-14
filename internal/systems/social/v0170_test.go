package social_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV0170B6aCirclePriorityAndIdlePrisonContactPruning(t *testing.T) {
	t.Parallel()

	ws, reg, sys, actorID, _, cityA, _ := setupSocialConflictFixture(t, 91700)
	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.AgeYears = 30
	pc.LegalStatus = modern.LegalStatusClean
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		CirclePriorities: map[string]string{
			modern.CircleUseful: modern.PrioLow,
		},
	})

	// Idle prison-origin fixer below 25 strength with >= 24 ticks idle gets pruned on quarter boundary.
	idleFixer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(idleFixer, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 38, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: cityA})
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: idleFixer.ID, Kind: kernel.RelFixer, Strength: 20,
		Tags: []string{"origin:prison", "role:corrupt_guard"},
		Meta: map[string]float64{modern.MetaLastActionTick: 0},
	})

	// Pinned syndicate contact stays alive even when low strength / old tick.
	pinnedSyn := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pinnedSyn, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: cityA})
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: pinnedSyn.ID, Kind: kernel.RelSyndicateContact, Strength: 22,
		Tags: []string{"origin:prison", "role:syndicate_lieutenant"},
		Meta: map[string]float64{modern.MetaLastActionTick: 0},
	})
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
	soc.ContactPins = map[kernel.EntityID]string{pinnedSyn.ID: modern.PinHigh}
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, soc)

	ws.Clock.Tick = 24
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("quarter prune tick: %v", err)
	}
	tot, fix, syn := modern.CountUnderworldB6aContacts(ws, actorID)
	if tot != 1 || fix != 0 || syn != 1 {
		t.Fatalf("expected idle prison fixer pruned and pinned syndicate kept, got tot=%d fix=%d syn=%d", tot, fix, syn)
	}
}
