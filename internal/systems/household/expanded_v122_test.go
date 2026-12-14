package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestExpandedRelationshipBWStressAndUpkeepV122(t *testing.T) {
	t.Parallel()

	ws, reg, sys, actor, partner, _, hhID := setupHouseholdFinancesFixture(t, 89122)
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 5_000_000, "actor_init")
	_ = ws.Ledger.Mint(0, partner.ID, "usd", 5_000_000, "partner_init")
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		HouseholdFinanceMode: modern.FinanceModeSeparate,
	})

	// Baseline: healthy married spouse -> SupportivePartner buffer active, low stress.
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: partner.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 85,
		Tags: []string{modern.StageMarried},
		Meta: map[string]float64{modern.MetaRomance: 85, modern.MetaStrain: 5},
	})
	bus := kernel.NewEventBus()
	ws.Clock.Tick = 1
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("baseline tick: %v", err)
	}
	apcBase, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	stressBase := actor.BaseStats["core:stat:stress"]
	hhBeforeAffair := ws.Ledger.Balance(hhID, "usd")

	// Add secret affair + TraitLoyal -> suspends SupportivePartner buffer, adds +12 BW, raises stress, deducts social:affair_cover!
	apcLoyal := apcBase
	apcLoyal.Traits = []string{modern.TraitLoyal}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, apcLoyal)

	lover := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(lover, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 26, ResidenceCountryID: apcBase.ResidenceCountryID, ResidenceCityID: apcBase.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: lover.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 60,
		Tags: []string{modern.StageSteadyNonMarital, "rel_mode:" + modern.RelModeAffairSecret},
		Meta: map[string]float64{modern.MetaRomance: 70},
	})

	ws.Clock.Tick = 2
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("affair tick: %v", err)
	}
	apcAffair, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if apcAffair.BandwidthUsed < apcBase.BandwidthUsed+12 {
		t.Fatalf("expected +12 BW load for married affair, base=%d affair=%d", apcBase.BandwidthUsed, apcAffair.BandwidthUsed)
	}
	if actor.BaseStats["core:stat:stress"] <= stressBase {
		t.Fatalf("expected higher stress with secret affair & suspended buffer, base=%v affair=%v", stressBase, actor.BaseStats["core:stat:stress"])
	}
	if ws.Ledger.Balance(hhID, "usd") <= hhBeforeAffair {
		t.Fatalf("expected affair cover upkeep paid to household pool")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation after affair upkeep: %v", err)
	}

	// Replace with open/poly relationship + committed 2nd partner + open fling + trimester pregnancy + BarrierPill across Band 1 ("SAU") & UTF ("GBR").
	ws.Graph.Remove(ws.Graph.FindBetween(actor.ID, lover.ID, kernel.RelPartner)[0])
	spRel := ws.Graph.Get(ws.Graph.FindBetween(actor.ID, partner.ID, kernel.RelSpouse)[0])
	modern.SetRelationMode(spRel, modern.RelModePolyPrimary)
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: lover.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 65,
		Tags: []string{modern.StageCohabitingCommon, "rel_mode:" + modern.RelModePolyPartner},
	})
	fling := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(fling, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 25, ResidenceCountryID: apcBase.ResidenceCountryID, ResidenceCityID: apcBase.ResidenceCityID,
	})
	modern.SetRelationMode(spRel, modern.RelModeOpen)
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: fling.ID, Kind: kernel.RelFling, Symmetric: true, Strength: 40,
		Tags: []string{modern.StageCasual},
	})

	apcPoly := apcAffair
	apcPoly.Traits = nil
	apcPoly.ContraceptionStance = modern.ContraceptionBarrierPill
	apcPoly.PregnancyMonthsLeft = 2
	apcPoly.PregnancyFetusCount = 2
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, apcPoly)

	// Country Band 1 ("SAU") -> adds open/poly stress friction + USI contraception cost check via GBR/DEU/USA.
	coEnt := ws.Entities.Get(apcPoly.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](coEnt, reg, modern.CompCountry)
	for _, iso := range []string{"SAU", "DEU", "GBR"} {
		cc.ISO3 = iso
		_ = kernel.SetComponent(coEnt, reg, modern.CompCountry, cc)
		ws.Clock.Tick++
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
			t.Fatalf("poly/contraception tick %s: %v", iso, err)
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("conservation violation for %s: %v", iso, err)
		}
	}
	apcEnd, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if apcEnd.BandwidthUsed <= apcBase.BandwidthUsed {
		t.Fatalf("expected poly + open + pregnancy BW higher than baseline, base=%d end=%d", apcBase.BandwidthUsed, apcEnd.BandwidthUsed)
	}
}
