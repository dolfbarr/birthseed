package secrets_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/secrets"
)

func v450SecretsWorld(t *testing.T, seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	res := []kernel.ResourceDef{
		{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0},
		{ID: "eur", Name: "EUR", Symbol: "E", Kind: "currency", BaseFX: 0.9},
	}
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), res, 1, 2, 3)
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, RuleOfLaw: 50, CivicTrack: modern.CivicTrackCPRES,
	})
	return ws, reg, capPool.ID, ctry.ID
}

func TestV450SecretsGuardsOrganicSyncAndGossip(t *testing.T) {
	t.Parallel()

	ws, reg, capPoolID, ctryID := v450SecretsWorld(t, 21)
	sys := secrets.New(capPoolID)
	sys.Subscribe(nil) // safe nil guard

	ctx := &kernel.TickContext{State: ws, Components: reg}

	// Guards: ActiveActorID == 0, dead actor, missing CompPerson, clean actor with no store.
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick no actor: %v", err)
	}
	dead := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	ws.ActiveActorID = dead.ID
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick dead actor: %v", err)
	}
	bare := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = bare.ID
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick bare actor: %v", err)
	}

	// Actor with affair, dependent alcohol habit + career Rung 3, syndicate informant + bribes, tainted business.
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:reputation": 70}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 38, ResidenceCountryID: ctryID, OffshoreBalanceUSD: 60_000_000,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent, ExposureMonths: 36}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{Rung: 3})
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Rank:   2,
		Bribes: []modern.BribeHook{{Role: modern.BribePoliceChief}},
		Crew:   []modern.CrewMemberRecord{{IsInformant: true}},
	})
	affairPartner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	gossipTarget := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: affairPartner.ID, Kind: kernel.RelFling, Tags: []string{"rel_mode:" + modern.RelModeAffairSecret}})
	ws.Graph.Add(kernel.Relation{From: affairPartner.ID, To: gossipTarget.ID, Kind: kernel.RelFriend, Strength: 85})

	actorBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(actorBiz, reg, modern.CompFirm, modern.FirmComponent{TaintedProceedsUSD: 2_000_000, PublicMarketID: 999})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: actorBiz.ID, Kind: kernel.RelOwns})

	// NPC entities: distressed NPC business, NPC affair, NPC syndicate bribe, dead NPC & dead business skipped.
	npcOwner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(npcOwner, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 45, ResidenceCountryID: ctryID})
	_ = kernel.SetComponent(npcOwner, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Rank:   2,
		Bribes: []modern.BribeHook{{Role: modern.BribeCivicPolitician}},
	})
	npcLover := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: npcOwner.ID, To: npcLover.ID, Kind: kernel.RelFling, Tags: []string{"rel_mode:" + modern.RelModeAffairSecret}})
	npcBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(npcBiz, reg, modern.CompFirm, modern.FirmComponent{DistressStreak: 4})
	ws.Graph.Add(kernel.Relation{From: npcOwner.ID, To: npcBiz.ID, Kind: kernel.RelOwns})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})

	ws.ActiveActorID = actor.ID
	for tick := kernel.Tick(1); tick <= 60; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d: %v", tick, err)
		}
	}

	_, sc, okS := modern.FindSecretsStore(ws, reg)
	if !okS {
		t.Fatal("expected secrets store created")
	}
	kinds := make(map[string]int)
	gossiped := false
	for _, sec := range sc.Secrets {
		kinds[sec.Kind]++
		if sec.Kind == modern.SecretKindHiddenAffair && sec.SubjectID == actor.ID && sec.SpreadCount > 0 {
			gossiped = true
		}
	}
	for _, want := range []string{
		modern.SecretKindHiddenAffair,
		modern.SecretKindUndisclosedAddiction,
		modern.SecretKindInformantIdentity,
		modern.SecretKindAccountingFraud,
		modern.SecretKindBribery,
	} {
		if kinds[want] == 0 {
			t.Errorf("expected organic secret kind %q synced, got kinds=%v", want, kinds)
		}
	}
	if !gossiped {
		t.Fatal("expected 1-hop gossip propagation to increment SpreadCount on actor affair secret")
	}
}

func TestV450SecretsCovertOpsTipsArchiveAndHandlers(t *testing.T) {
	t.Parallel()

	ws, reg, capPoolID, ctryID := v450SecretsWorld(t, 44)
	sys := secrets.New(capPoolID)
	bus := kernel.NewEventBus()
	sys.Subscribe(bus)

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:reputation": 75}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: ctryID,
	})
	ws.ActiveActorID = actor.ID

	rival := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	witness := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	targetFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(targetFirm, reg, modern.CompFirm, modern.FirmComponent{SectorID: "tech"})
	deadMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: false})
	noCompMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	sectorMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(sectorMkt, reg, modern.CompMarket, modern.MarketComponent{CountryID: ctryID, SectorID: "tech", Price: 10_000})
	ipoMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(ipoMkt, reg, modern.CompMarket, modern.MarketComponent{CountryID: ctryID, SectorID: "tech", Price: 20_000, IsCompanyListing: true})

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Test all event handlers when store does not yet exist & with bad payloads (clean no-ops).
	bus.Emit(kernel.Event{Type: modern.EventContractDefault, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventContractDefault, Payload: modern.ContractDefaultPayload{Kind: modern.ContractKindNDAHushMoney, ContractID: 1}})
	bus.Emit(kernel.Event{Type: modern.EventPersonDied, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventPersonDied, Payload: modern.PersonDiedPayload{PersonID: rival.ID}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10}})
	bus.Emit(kernel.Event{Type: modern.EventFirmBankrupt, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventFirmBankrupt, Payload: modern.FirmBankruptPayload{FirmID: targetFirm.ID}})
	bus.Emit(kernel.Event{Type: modern.EventTaxAudit, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventTaxAudit, Payload: modern.TaxAuditPayload{PersonID: actor.ID}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain pre-store: %v", err)
	}

	// Create store with matured ops (success, failure, detection, insider tips for IPO/non-IPO/dead/noComp, trade secret, corp dirt, PI upgrade & fail),
	// plus archived exposed secrets exceeding MaxArchivedSecrets to exercise pruning.
	storeEnt, sc := modern.FindOrCreateSecretsStore(ws, reg)
	sc.CounterIntelActorID = actor.ID
	sc.CounterIntelUntilTick = 500
	sc.Secrets = []modern.SecretRecord{
		{
			ID: "sec_rival", SubjectID: rival.ID, Category: modern.SecretCatCivic, Kind: modern.SecretKindBribery,
			Severity: 60, EvidenceStrength: 40,
		},
		{
			ID: "sec_statute", SubjectID: actor.ID, Category: modern.SecretCatPersonal, Kind: modern.SecretKindHiddenAffair,
			Severity: 50, EvidenceStrength: 40, StatuteExpiryTick: 50,
		},
		{
			ID: "sec_witness", SubjectID: actor.ID, Category: modern.SecretCatFinancial, Kind: modern.SecretKindUndeclaredOffshore,
			Severity: 82, EvidenceStrength: 65, WitnessIDs: []kernel.EntityID{witness.ID},
			DemandCurrency: "usd", DemandAmountLocal: 100_000, IllicitAmountUSD: 500_000,
		},
		{
			ID: "sec_press", SubjectID: actor.ID, Category: modern.SecretCatFinancial, Kind: modern.SecretKindAccountingFraud,
			RelatedEntityID: targetFirm.ID, Severity: 78, EvidenceStrength: 55,
		},
	}
	for i := 0; i < modern.MaxArchivedSecrets+3; i++ {
		sc.Secrets = append(sc.Secrets, modern.SecretRecord{
			ID: "arch_" + string(rune('a'+i)), SubjectID: rival.ID, Category: modern.SecretCatPersonal,
			Kind: modern.SecretKindHiddenAffair, ExposedTick: 1,
		})
	}
	// Pre-fill InsiderTips to MaxInsiderTips to hit eviction cap when grantInsiderTip appends.
	for i := 0; i < modern.MaxInsiderTips; i++ {
		sc.InsiderTips = append(sc.InsiderTips, modern.InsiderTipRecord{
			ID: "old_tip", HolderID: actor.ID, MarketID: sectorMkt.ID, ExpiresTick: 100,
		})
	}
	sc.ActiveOps = []modern.CovertOpRecord{
		{ID: "op1", OperatorID: actor.ID, TargetID: rival.ID, OpKind: modern.CovertOpPIBasic, ResolveTick: 100, SuccessOdds: 1.0, DetectionRisk: 0.0, Currency: "usd", EscrowCostLocal: 10_000},
		{ID: "op2", OperatorID: actor.ID, TargetID: targetFirm.ID, OpKind: modern.CovertOpPICorporate, ResolveTick: 100, SuccessOdds: 0.0, DetectionRisk: 1.0},
		{ID: "op3", OperatorID: actor.ID, TargetID: targetFirm.ID, OpKind: modern.CovertOpCorpTradeSecret, ResolveTick: 100, SuccessOdds: 1.0, DetectionRisk: 1.0},
		{ID: "op4", OperatorID: actor.ID, TargetID: targetFirm.ID, OpKind: modern.CovertOpCorpDirt, ResolveTick: 100, SuccessOdds: 0.0, DetectionRisk: 0.0},
		{ID: "op5", OperatorID: actor.ID, TargetID: sectorMkt.ID, MarketID: sectorMkt.ID, OpKind: modern.CovertOpCorpInsiderTip, ResolveTick: 100, SuccessOdds: 1.0, DetectionRisk: 0.0},
		{ID: "op6", OperatorID: actor.ID, TargetID: ipoMkt.ID, MarketID: ipoMkt.ID, OpKind: modern.CovertOpCorpInsiderTip, ResolveTick: 100, SuccessOdds: 1.0, DetectionRisk: 0.0},
		{ID: "op7", OperatorID: actor.ID, TargetID: deadMkt.ID, OpKind: modern.CovertOpCorpInsiderTip, ResolveTick: 100, SuccessOdds: 1.0, DetectionRisk: 0.0},
		{ID: "op8", OperatorID: actor.ID, TargetID: noCompMkt.ID, OpKind: modern.CovertOpCorpInsiderTip, ResolveTick: 100, SuccessOdds: 1.0, DetectionRisk: 0.0},
		{ID: "op9", OperatorID: actor.ID, TargetID: targetFirm.ID, OpKind: modern.CovertOpCorpDirt, ResolveTick: 200, SuccessOdds: 1.0, DetectionRisk: 0.0, Currency: "usd", EscrowCostLocal: 20_000},
	}
	_ = kernel.SetComponent(storeEnt, reg, modern.CompSecrets, sc)

	var tradeSecretEvents int
	bus.Subscribe(modern.EventTradeSecretStolen, func(_ *kernel.TickContext, _ kernel.Event) error {
		tradeSecretEvents++
		return nil
	})

	ws.Clock.Tick = 100
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 100: %v", err)
	}
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain 100: %v", err)
	}

	if tradeSecretEvents != 1 {
		t.Fatalf("expected 1 EventTradeSecretStolen, got %d", tradeSecretEvents)
	}
	_, scAfter, _ := modern.FindSecretsStore(ws, reg)
	if len(scAfter.ActiveOps) != 1 || scAfter.ActiveOps[0].ID != "op9" {
		t.Fatalf("expected only op9 remaining, got %+v", scAfter.ActiveOps)
	}
	// Verify archived exposed secrets were pruned down to MaxArchivedSecrets.
	archCount := 0
	for _, sec := range scAfter.Secrets {
		if sec.ExposedTick > 0 {
			archCount++
		}
	}
	if archCount > modern.MaxArchivedSecrets {
		t.Fatalf("expected archived secrets pruned to <= %d, got %d", modern.MaxArchivedSecrets, archCount)
	}

	// Verify corporate espionage detection fallout added DelayedInvestigation on actor.
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if len(apc.DelayedInvestigations) == 0 || apc.ComplianceRisk < 18 {
		t.Fatalf("expected corporate espionage detection fallout on actor, got %+v", apc)
	}

	// Test redenomination, tax audit, firm bankruptcy, and person died (dead man's switch) handlers with populated store.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10}})
	bus.Emit(kernel.Event{Type: modern.EventTaxAudit, Payload: modern.TaxAuditPayload{PersonID: actor.ID}})
	bus.Emit(kernel.Event{Type: modern.EventFirmBankrupt, Payload: modern.FirmBankruptPayload{FirmID: targetFirm.ID}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain post-store: %v", err)
	}
	_, scPost, _ := modern.FindSecretsStore(ws, reg)
	if len(scPost.ActiveOps) != 0 {
		t.Fatalf("expected op9 targeting bankrupt firm cancelled, got %+v", scPost.ActiveOps)
	}
	var wSec *modern.SecretRecord
	for i := range scPost.Secrets {
		if scPost.Secrets[i].ID == "sec_witness" {
			wSec = &scPost.Secrets[i]
		}
	}
	if wSec == nil || wSec.DemandAmountLocal != 10_000 || wSec.IllicitAmountUSD != 50_000 || wSec.EvidenceStrength < 85 {
		t.Fatalf("expected redenom + tax audit applied to sec_witness, got %+v", wSec)
	}

	// Exercise whistleblower warning & press inquiry interrupts across passive leak rolls.
	sawWarning := false
	sawPress := false
	for tick := kernel.Tick(101); tick <= 180; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		// Keep sec_witness unexposed with evidence 62 (<85 dawn raid) and add a no-witness press secret.
		_, curSC, _ := modern.FindSecretsStore(ws, reg)
		for i := range curSC.Secrets {
			if curSC.Secrets[i].ID == "sec_witness" {
				curSC.Secrets[i].ExposedTick = 0
				curSC.Secrets[i].EvidenceStrength = 62
				curSC.Secrets[i].WitnessIDs = []kernel.EntityID{witness.ID}
			}
		}
		if modern.FindSecretByID(&curSC, "sec_press_only") == nil {
			curSC.Secrets = append(curSC.Secrets, modern.SecretRecord{
				ID: "sec_press_only", SubjectID: actor.ID, Category: modern.SecretCatFinancial,
				Kind: modern.SecretKindUndeclaredOffshore, Severity: 80, EvidenceStrength: 75,
			})
		} else {
			modern.FindSecretByID(&curSC, "sec_press_only").ExposedTick = 0
		}
		_ = kernel.SetComponent(storeEnt, reg, modern.CompSecrets, curSC)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Leak roll tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			switch intr.StoryletID {
			case modern.StoryletWhistleblowerWarning:
				sawWarning = true
			case modern.StoryletPressInquiry:
				sawPress = true
			}
		}
		if sawWarning && sawPress {
			break
		}
	}
	if !sawWarning {
		t.Error("expected whistleblower warning interrupt during leak sweep")
	}
	if !sawPress {
		t.Error("expected press inquiry interrupt during leak sweep")
	}
}
