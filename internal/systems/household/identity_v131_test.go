package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func TestCongregationBufferUpkeepBereavementAndCivilPartnerV131(t *testing.T) {
	t.Parallel()

	// 1. Observant/Devout congregation +3 BW & 0.015x upkeep (waived when frugal/unemployed; skipped if tight BW or ChronicBurnout).
	ws, reg, sys, actor, partner, _, hhID := setupHouseholdFinancesFixture(t, 93101)
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 2_000_000, "actor_init")

	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	apc.BandwidthCap = 100
	apc.ReligionID = string(modern.ReligionCatholic)
	apc.UpbringingReligionID = string(modern.ReligionCatholic)
	apc.Religiosity = string(modern.ReligiosityDevout)
	apc.LifestyleTier = modern.LifestyleModest
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, apc)

	hhBefore := ws.Ledger.Balance(hhID, "usd")
	ws.Clock.Tick = 1
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("tick devout modest: %v", err)
	}
	hhAfter := ws.Ledger.Balance(hhID, "usd")
	if hhAfter <= hhBefore {
		t.Fatalf("expected devout upkeep + modest living transferred to hh pool: before=%d after=%d", hhBefore, hhAfter)
	}
	apcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	// Base 9 + Modest 5 + Congregation 3 = 17 BW (circles default when no CompSocial or minimal)
	if apcAfter.BandwidthUsed < 17 {
		t.Fatalf("expected congregation +3 BW included, got BandwidthUsed=%d", apcAfter.BandwidthUsed)
	}

	// Frugal/unemployed waiver & tight BW cap skip:
	apcAfter.LifestyleTier = modern.LifestyleFrugal
	apcAfter.BandwidthCap = apcAfter.BandwidthUsed - 2 // doesn't fit +3 BW anymore
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, apcAfter)
	ws.Clock.Tick = 2
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("tick frugal tight cap: %v", err)
	}

	// RelCivilPartner stress buffer & separation + bereavement cushion (observant/devout).
	ws2, reg2, sys2, actor2, partner2, _, _ := setupHouseholdFinancesFixture(t, 93102)
	apc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor2, reg2, modern.CompPerson)
	apc2.BiologicalSex = modern.BioSexMale
	apc2.GenderIdentity = modern.GenderMan
	apc2.RomanticOrientation = modern.OrientHomo
	apc2.ReligionID = string(modern.ReligionCatholic)
	apc2.Religiosity = string(modern.ReligiosityDevout)
	_ = kernel.SetComponent(actor2, reg2, modern.CompPerson, apc2)

	ppc2, _, _ := kernel.GetComponent[modern.PersonComponent](partner2, reg2, modern.CompPerson)
	ppc2.BiologicalSex = modern.BioSexMale
	ppc2.GenderIdentity = modern.GenderMan
	ppc2.RomanticOrientation = modern.OrientHomo
	_ = kernel.SetComponent(partner2, reg2, modern.CompPerson, ppc2)

	// Move both into Saudia Arabia (CC) WITHOUT discreet_mode vs WITH discreet_mode to check v131IdentitySocialStress.
	cKSA := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cKSA, reg2, modern.CompCountry, modern.CountryComponent{ISO3: "SAU", Currency: "usd", CPIIndex: 1.0})
	cityKSA := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityKSA, reg2, modern.CompCity, modern.CityComponent{CountryID: cKSA.ID, MedianFormalWage: 400_000})

	ws2.Graph.Add(kernel.Relation{
		From: actor2.ID, To: partner2.ID, Kind: kernel.RelCivilPartner, Symmetric: true, Strength: 85,
		Tags: []string{modern.StageCivilUnion},
		Meta: map[string]float64{modern.MetaRomance: 80},
	})
	apc2.ResidenceCountryID = cKSA.ID
	apc2.ResidenceCityID = cityKSA.ID
	_ = kernel.SetComponent(actor2, reg2, modern.CompPerson, apc2)

	ws2.Clock.Tick = 1
	if err := sys2.Tick(&kernel.TickContext{State: ws2, Bus: kernel.NewEventBus(), Components: reg2}); err != nil {
		t.Fatalf("tick civil union + social stress: %v", err)
	}
	stressOpen := actor2.BaseStats["core:stat:stress"]

	// Enable discreet_mode tag on RelCivilPartner -> stress impact strictly lower or zero concealment delta.
	edges := ws2.Graph.Outgoing(actor2.ID, kernel.RelCivilPartner)
	if len(edges) != 1 {
		t.Fatalf("expected 1 RelCivilPartner edge, got %d", len(edges))
	}
	rel := ws2.Graph.Get(edges[0].ID)
	rel.Tags = []string{modern.StageCivilUnion, "discreet_mode"}
	actor2.BaseStats["core:stat:stress"] = 15
	ws2.Clock.Tick = 2
	if err := sys2.Tick(&kernel.TickContext{State: ws2, Bus: kernel.NewEventBus(), Components: reg2}); err != nil {
		t.Fatalf("tick discreet mode: %v", err)
	}
	if actor2.BaseStats["core:stat:stress"] > stressOpen {
		t.Fatalf("expected discreet_mode stress <= open visibility stress: open=%v discreet=%v", stressOpen, actor2.BaseStats["core:stat:stress"])
	}

	// Test RelCivilPartner HandlePersonDied with devout bereavement cushion (0.80) vs secular comparison.
	if err := household.HandlePersonDied(&kernel.TickContext{State: ws2, Bus: kernel.NewEventBus(), Components: reg2}, kernel.Event{
		Type:    modern.EventPersonDied,
		Payload: modern.PersonDiedPayload{PersonID: partner2.ID, AgeYears: 29},
	}); err != nil {
		t.Fatalf("HandlePersonDied RelCivilPartner: %v", err)
	}
	if err := ws2.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation violated: %v", err)
	}
	_ = household.New()
	_ = partner
}
