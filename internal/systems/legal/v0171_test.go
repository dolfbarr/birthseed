package legal_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/legal"
)

func TestV0171WitnessProtectionStipendBreachAndRICOIndictment(t *testing.T) {
	t.Parallel()

	// 1. WITSEC compliant character receives Treasury stipend with ZERO retaliation hazard,
	// while returning to origin city breaks protocol and arms retaliation ambush checks.
	ws, reg, cEnt, actor := newLegalV0170World(t, "USA")
	sys := legal.New()

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	safeCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(safeCity, reg, modern.CompCity, modern.CityComponent{CountryID: cEnt.ID, MedianFormalWage: 400_000})
	originCityID := pc.ResidenceCityID
	pc.ResidenceCityID = safeCity.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
		InWitnessProtection: true,
		WitnessOriginCityID: originCityID,
		WitnessStipendUntil: 20,
	})

	cashBefore := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency)
	for tk := 1; tk <= 6; tk++ {
		ws.Clock.Tick = kernel.Tick(tk)
		if err := sys.Tick(&kernel.TickContext{State: ws, Components: reg}); err != nil {
			t.Fatalf("compliant WITSEC Tick %d: %v", tk, err)
		}
	}
	if got := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency); got <= cashBefore {
		t.Fatalf("expected WITSEC monthly stipend transferred from Treasury, before=%d after=%d", cashBefore, got)
	}
	if modern.HasPendingInterruptStorylet(ws, modern.StoryletWITSECRetaliation) {
		t.Fatal("compliant WITSEC participant must have 0% retaliation hazard")
	}

	// Returning to WitnessOriginCityID breaches protocol.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.ResidenceCityID = originCityID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	ws.Clock.Tick = 7
	if err := sys.Tick(&kernel.TickContext{State: ws, Components: reg}); err != nil {
		t.Fatalf("breach tick: %v", err)
	}
	synPost, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
	if synPost.InWitnessProtection || !synPost.ProtocolBroken {
		t.Fatalf("expected returning to origin city to revoke WITSEC & set ProtocolBroken, got %+v", synPost)
	}
	for tk := 8; tk <= 96; tk++ {
		ws.Clock.Tick = kernel.Tick(tk)
		_ = sys.Tick(&kernel.TickContext{State: ws, Components: reg})
		if modern.HasPendingInterruptStorylet(ws, modern.StoryletWITSECRetaliation) {
			break
		}
	}
	if !modern.HasPendingInterruptStorylet(ws, modern.StoryletWITSECRetaliation) {
		t.Fatal("expected breached WITSEC protocol to eventually trigger retaliation ambush")
	}

	// 2. RICO Conspiracy Indictment trigger when WiretapEvidence >= 75 && PredicateCount >= 2.
	wsR, regR, _, actorR := newLegalV0170World(t, "USA")
	_ = kernel.SetComponent(actorR, regR, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Archetype: modern.SyndicateMafiaCamorra,
		Rank:      modern.SyndRankUnderboss,
		Investigation: modern.InvestigationState{
			WiretapEvidence:     82,
			PredicateCount:      3,
			InformantTestifying: true,
		},
	})
	wsR.Clock.Tick = 5
	if err := sys.Tick(&kernel.TickContext{State: wsR, Components: regR}); err != nil {
		t.Fatalf("RICO tick: %v", err)
	}
	pcR, _, _ := kernel.GetComponent[modern.PersonComponent](actorR, regR, modern.CompPerson)
	if pcR.LegalStatus != modern.LegalStatusArrested || pcR.PendingCase == nil || pcR.PendingCase.Class != modern.OffenseClassFelOrganized {
		t.Fatalf("expected RICO arrest & organized felony case, got status=%q case=%+v", pcR.LegalStatus, pcR.PendingCase)
	}
	if !modern.HasPendingInterruptStorylet(wsR, modern.StoryletRICOIndictment) {
		t.Fatal("expected StoryletRICOIndictment queued")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC error: %v", err)
	}
}
