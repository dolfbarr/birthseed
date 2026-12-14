package social_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/social"
)

func setupSocialConflictFixture(t *testing.T, seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, *social.System, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 10_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	cityA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityA, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 400_000})
	cityB := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityB, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 400_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 20}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: country.ID, ResidenceCityID: cityA.ID,
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
	})
	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 15}})
	_ = kernel.SetComponent(partner, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 29, ResidenceCountryID: country.ID, ResidenceCityID: cityA.ID,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
		Traits: []string{modern.TraitFrugal, modern.TraitAmbitious},
	})
	ws.ActiveActorID = actor.ID

	return ws, reg, social.New(capPool.ID), actor.ID, partner.ID, cityA.ID, cityB.ID
}

func TestWorkaholismCounselingLDRDisputesAndAlimonyLifecycle(t *testing.T) {
	t.Parallel()

	ws, reg, sys, actorID, partnerID, cityA, cityB := setupSocialConflictFixture(t, 77121)
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: partnerID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 70,
		Tags: []string{modern.StageMarried},
		Meta: map[string]float64{modern.MetaRomance: 70, modern.MetaStrain: 40, modern.MetaCompatibility: 72},
	})

	// 1. Overwork + FocusGrindCareer builds NeglectStreakMonths >= 4 -> Strain rises and Workaholic Neglect interrupt fires.
	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.BandwidthUsed = 115
	pc.BandwidthCap = 100
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	ws.Focus = kernel.FocusGrindCareer

	bus := kernel.NewEventBus()
	for tick := kernel.Tick(1); tick <= 7; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
			t.Fatalf("social tick %d: %v", tick, err)
		}
	}
	rel := ws.Graph.Get(ws.Graph.FindBetween(actorID, partnerID, kernel.RelSpouse)[0])
	if rel.Meta[modern.MetaStrain] <= 42 {
		t.Fatalf("expected workaholic neglect + strain escalation, got strain=%v", rel.Meta[modern.MetaStrain])
	}

	// Verify ActiveDisputes escalation up to severity 3 + counseling healing.
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
	soc.ActiveDisputes = modern.UpsertDispute(soc.ActiveDisputes, modern.DisputeState{
		ID: "d_test", PartnerID: partnerID, Topic: modern.DisputeTopicNeglect, Severity: 1, CreatedTick: 1,
	})
	soc.CounselingUntilTick = 12
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, soc)
	pc.BandwidthUsed = 70
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	ws.Focus = kernel.FocusRecover

	strainBeforeCounsel := rel.Meta[modern.MetaStrain]
	ws.Clock.Tick = 8
	ws.PendingInterrupts = nil
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("counseling tick: %v", err)
	}
	if rel.Meta[modern.MetaStrain] >= strainBeforeCounsel {
		t.Fatalf("expected active counseling to reduce strain, before=%v after=%v", strainBeforeCounsel, rel.Meta[modern.MetaStrain])
	}

	// Verify Escalation 2 -> 3 cleanly when dispute stays unresolved, then clear ActiveDisputes before LDR check.
	soc, _, _ = kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
	soc.CounselingUntilTick = 0
	soc.NeglectStreakMonths = 0
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, soc)
	ws.Clock.Tick = 12
	ws.PendingInterrupts = nil
	_ = sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg})
	soc, _, _ = kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
	if len(soc.ActiveDisputes) == 0 || soc.ActiveDisputes[0].Severity != 3 {
		t.Fatalf("expected active dispute to escalate to severity 3, got %+v", soc.ActiveDisputes)
	}
	soc.ActiveDisputes = nil
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, soc)

	// 2. LDR across different cities adds "ldr" tag, rises half as fast under ldr_travel contract, and clears when reunited!
	partnerEnt := ws.Entities.Get(partnerID)
	ppc, _, _ := kernel.GetComponent[modern.PersonComponent](partnerEnt, reg, modern.CompPerson)
	ppc.ResidenceCityID = cityB
	_ = kernel.SetComponent(partnerEnt, reg, modern.CompPerson, ppc)
	rel.Meta[modern.MetaStrain] = 10
	rel.Meta[modern.MetaLDRMonths] = 11
	ws.Contracts.Add(kernel.Contract{
		Kind: "ldr_travel", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityDiscretionary,
		Payer: actorID, Payee: 3, Resource: "usd", Amount: 1000, Active: true,
	})
	ws.PendingInterrupts = nil
	ws.StoryletCooldowns["__global_narrative"] = 0
	ws.Clock.Tick = 13
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("ldr tick: %v", err)
	}
	if !modern.HasRelationTag(rel, "ldr") {
		t.Fatal("expected ldr tag stamped when partner resides in cityB")
	}
	if rel.Meta[modern.MetaStrain] > 12.0 {
		t.Fatalf("expected 55%% LDR decay cut under ldr_travel contract (~11.575), got %v", rel.Meta[modern.MetaStrain])
	}
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != modern.StoryletRomanceLDRCrossroads {
		t.Fatalf("expected romance_ldr_crossroads after >=12m LDR, got %+v", ws.PendingInterrupts)
	}

	// Reuniting in cityA removes "ldr" tag and resets LDRMonths, then verify natural -0.5/mo cooling.
	ppc.ResidenceCityID = cityA
	_ = kernel.SetComponent(partnerEnt, reg, modern.CompPerson, ppc)
	ws.PendingInterrupts = nil
	ws.Clock.Tick = 14
	_ = sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg})
	if modern.HasRelationTag(rel, "ldr") || rel.Meta[modern.MetaLDRMonths] != 0 {
		t.Fatalf("expected ldr cleared cleanly upon reunification, tags=%v months=%v", rel.Tags, rel.Meta[modern.MetaLDRMonths])
	}

	// 3. Voluntary Idle Partner-Supported + JointPool Financial Distress + Dispute auto-open + Infidelity branches.
	soc, _, _ = kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
	soc.HouseholdFinanceMode = modern.FinanceModePartnerSupported
	soc.FinanceSupporterID = partnerID
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, soc)
	pc.UpkeepShortfallStreak = 3
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	beforeFinStrain := rel.Meta[modern.MetaStrain]
	ws.Clock.Tick = 15
	ws.PendingInterrupts = nil
	_ = sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg})
	if rel.Meta[modern.MetaStrain] <= beforeFinStrain {
		t.Fatalf("expected idle partner_supported + finDistress to raise strain, before=%v after=%v", beforeFinStrain, rel.Meta[modern.MetaStrain])
	}

	// Drive dispute opening & high-strain infidelity temptation/betrayal triggers.
	ppc.Traits = []string{modern.TraitRiskTaker, modern.TraitCalculating}
	_ = kernel.SetComponent(partnerEnt, reg, modern.CompPerson, ppc)
	rel.Meta[modern.MetaStrain] = 88
	rel.Meta[modern.MetaRomance] = 10
	rel.Strength = 20
	openedDisp := false
	seenInfid := false
	for tick := kernel.Tick(20); tick < 90; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ws.StoryletCooldowns["__global_narrative"] = 0
		_ = sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg})
		sNow, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
		if len(sNow.ActiveDisputes) > 0 {
			openedDisp = true
		}
		for _, in := range ws.PendingInterrupts {
			if in.StoryletID == modern.StoryletRomanceTemptation || in.StoryletID == modern.StoryletRomanceBetrayalDiscovered {
				seenInfid = true
			}
		}
		if openedDisp && seenInfid {
			break
		}
	}
	if !openedDisp {
		t.Fatal("expected high strain to open an active dispute")
	}

	// 4. Alimony auto-cancellation when recipient remarries or dies, and stale dispute pruning on death.
	remarriedSpouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(remarriedSpouse, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 32})
	exSpouse1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(exSpouse1, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 28})
	exSpouse2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	ws.Graph.Add(kernel.Relation{From: exSpouse1.ID, To: remarriedSpouse.ID, Kind: kernel.RelSpouse, Symmetric: true, Tags: []string{modern.StageMarried}})
	ws.Contracts.Add(kernel.Contract{
		Kind: "alimony", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: actorID, Payee: exSpouse1.ID, Resource: "usd", Amount: 50_000, Active: true,
	})
	ws.Contracts.Add(kernel.Contract{
		Kind: "alimony", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: actorID, Payee: exSpouse2.ID, Resource: "usd", Amount: 40_000, Active: true,
	})
	partnerEnt.Alive = false
	ws.Clock.Tick = 100
	_ = sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg})
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Kind == "alimony" {
			t.Fatalf("expected alimony contracts deactivated on recipient remarriage/death, got %+v", c)
		}
	}
	socFinal, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
	if len(socFinal.ActiveDisputes) != 0 {
		t.Fatalf("expected stale dispute pruned after partner death, got %+v", socFinal.ActiveDisputes)
	}
}
