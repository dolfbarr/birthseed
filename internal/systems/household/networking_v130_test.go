package household_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestSocialCirclesBWUpkeepAndRivalStressV130(t *testing.T) {
	t.Parallel()

	ws, reg, sys, actor, _, _, hhID := setupHouseholdFinancesFixture(t, 89130)
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 5_000_000, "actor_init")

	rival := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(rival, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: rival.ID, Kind: kernel.RelRival, Symmetric: true, Strength: 25,
		Meta: map[string]float64{modern.MetaRivalry: 60},
	})
	vip := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(vip, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 45})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: vip.ID, Kind: kernel.RelBoss, Strength: 70})

	// High Work + High Useful + 1 VIP Pin + Apprenticeship (38 BW).
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		CirclePriorities: map[string]string{
			modern.CircleFamily:  modern.PrioLow,
			modern.CirclePartner: modern.PrioOff,
			modern.CircleFriends: modern.PrioLow,
			modern.CircleWork:    modern.PrioHigh,
			modern.CircleUseful:  modern.PrioHigh,
		},
		ContactPins: map[kernel.EntityID]string{vip.ID: modern.PinHigh},
		Apprenticeship: &modern.ApprenticeshipState{
			TradeSpec: modern.TradeElecHVAC, MasterID: vip.ID, MonthsRemaining: 12, BandwidthCost: 38,
		},
	})

	hhBefore := ws.Ledger.Balance(hhID, "usd")
	ws.Clock.Tick = 1
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("tick: %v", err)
	}
	hhAfter := ws.Ledger.Balance(hhID, "usd")
	if hhAfter <= hhBefore {
		t.Fatalf("expected high circle upkeep & living costs credited to HH pool, before=%d after=%d", hhBefore, hhAfter)
	}

	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	// Base admin 9 + Circle(2+0+2+10+10=24) + VIP(3) + Apprentice(38) + Modest lifestyle(5) = 79 BW.
	if pcAfter.BandwidthUsed < 75 {
		t.Fatalf("expected high BW accounting circles+VIP+apprenticeship (>=75), got %d", pcAfter.BandwidthUsed)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation: %v", err)
	}
}

func TestPartneredDefaultCirclesPreserve15BWParityV130(t *testing.T) {
	t.Parallel()

	// Single default: 9 base + 6 circles + 5 modest lifestyle = 20 BW.
	wsSingle, regSingle, sysSingle, actorSingle, _, _, _ := setupHouseholdFinancesFixture(t, 89131)
	wsSingle.Focus = ""
	_ = wsSingle.Ledger.Mint(0, actorSingle.ID, "usd", 2_000_000, "actor_init")
	wsSingle.Clock.Tick = 1
	if err := sysSingle.Tick(&kernel.TickContext{State: wsSingle, Bus: kernel.NewEventBus(), Components: regSingle}); err != nil {
		t.Fatalf("single tick: %v", err)
	}
	pcSingle, _, _ := kernel.GetComponent[modern.PersonComponent](actorSingle, regSingle, modern.CompPerson)

	// Partnered default: 7 shared base + 8 circles + 5 modest lifestyle = 20 BW (15 BW parity).
	wsPart, regPart, sysPart, actorPart, partner, _, _ := setupHouseholdFinancesFixture(t, 89132)
	wsPart.Focus = ""
	_ = wsPart.Ledger.Mint(0, actorPart.ID, "usd", 2_000_000, "actor_init")
	_ = wsPart.Ledger.Mint(0, partner.ID, "usd", 2_000_000, "partner_init")
	wsPart.Graph.Add(kernel.Relation{
		From: actorPart.ID, To: partner.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 75,
		Tags: []string{modern.StageMarried},
		Meta: map[string]float64{modern.MetaRomance: 70, modern.MetaStrain: 10},
	})
	wsPart.Clock.Tick = 1
	if err := sysPart.Tick(&kernel.TickContext{State: wsPart, Bus: kernel.NewEventBus(), Components: regPart}); err != nil {
		t.Fatalf("partnered tick: %v", err)
	}
	pcPart, _, _ := kernel.GetComponent[modern.PersonComponent](actorPart, regPart, modern.CompPerson)

	if pcSingle.BandwidthUsed != 20 || pcPart.BandwidthUsed != pcSingle.BandwidthUsed {
		t.Fatalf("expected 15 BW parity (20 with modest lifestyle), got single=%d partnered=%d", pcSingle.BandwidthUsed, pcPart.BandwidthUsed)
	}

	// Verify ActiveLanguageCourse adds +6 BW on tick.
	apcLang, _, _ := kernel.GetComponent[modern.PersonComponent](actorPart, regPart, modern.CompPerson)
	apcLang.ActiveLanguageCourse = modern.LangSpanish
	_ = kernel.SetComponent(actorPart, regPart, modern.CompPerson, apcLang)
	wsPart.Clock.Tick = 2
	if err := sysPart.Tick(&kernel.TickContext{State: wsPart, Bus: kernel.NewEventBus(), Components: regPart}); err != nil {
		t.Fatalf("lang course bw tick: %v", err)
	}
	apcLangAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actorPart, regPart, modern.CompPerson)
	if apcLangAfter.BandwidthUsed != 26 {
		t.Fatalf("expected ActiveLanguageCourse to add +6 BW (26), got %d", apcLangAfter.BandwidthUsed)
	}
}
