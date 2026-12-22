package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2210IdolAndSymphonyBandwidthAggregation(t *testing.T) {
	t.Parallel()

	ws, reg, sys, actor, _, _, _ := setupHouseholdFinancesFixture(t, 22105)
	ws.ActiveActorID = actor.ID
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.IdolCareer = &modern.IdolCareerState{Active: true, Stage: modern.IdolStageTrainee}
	pc.Symphony = &modern.SymphonyCareerState{Active: true, ChairRank: modern.SymphonyChairSection}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("household Tick: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcAfter.BandwidthUsed < modern.IdolTraineeBWCost+modern.SymphonyActiveBWCost {
		t.Fatalf("expected Idol + Symphony bandwidth aggregated into BandwidthUsed, got %d", pcAfter.BandwidthUsed)
	}
}
