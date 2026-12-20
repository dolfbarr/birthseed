package secrets_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/secrets"
)

func newTestSecretsWorld(t *testing.T) (*kernel.WorldState, *kernel.ComponentRegistry, *kernel.EventBus, *secrets.System, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	ws := kernel.NewWorldState(1501, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
		{ID: "TRY", Symbol: "₺", BaseFX: 35.0},
	}, 1, 2, 3)
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	bus := kernel.NewEventBus()

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:usa", Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, CPIIndex: 1.0,
		RuleOfLaw: 80, CivicTrack: modern.CivicTrackCPRES,
		HouseholdPoolID: hhPool.ID, TreasuryID: treasury.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:nyc", Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:reputation": 75, "core:stat:compliance_risk": 10}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 38, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		CitizenshipCountryID: country.ID, OffshoreBalanceUSD: 60_000_000,
		CivicOffice:           &modern.CivicOfficeState{Rung: 2, IllicitFundsTaken: 1, IllicitFundsUSD: 2_000_000},
		DelayedInvestigations: []modern.DelayedInvestigation{{ID: "inv1", OffenseID: modern.OffenseShellTaxFraud, Class: modern.OffenseClassFelWhiteCol, ExpiresTick: 50, IllicitUSD: 1_000_000, AnnualHazard: 0.2}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{Rung: 4})
	ws.ActiveActorID = actor.ID

	sys := secrets.New(capPool.ID)
	sys.Subscribe(bus)
	return ws, reg, bus, sys, actor.ID, country.ID, capPool.ID
}

func TestSecretsOrganicSyncOpsAndTipConsumption(t *testing.T) {
	ws, reg, bus, sys, actorID, countryID, capPoolID := newTestSecretsWorld(t)
	if sys.Name() != "modern:secrets" || sys.Phase() != kernel.PhasePlayer {
		t.Fatalf("unexpected metadata: %s %v", sys.Name(), sys.Phase())
	}

	// Add lover affair, informant crew + bribe, tainted business, IPO market, sector market, rival NPC.
	lover := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actorID, To: lover.ID, Kind: kernel.RelPartner, Strength: 60, Meta: map[string]float64{"rel_mode_affair": 1}})
	rival := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actorID, To: rival.ID, Kind: kernel.RelRival, Strength: 40})
	informant := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	official := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actorID, To: official.ID, Kind: kernel.RelCorruptOfficial, Strength: 65})
	_ = kernel.SetComponent(ws.Entities.Get(actorID), reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Crew:   []modern.CrewMemberRecord{{ID: "crew_1", Role: "enforcer", IsInformant: true}},
		Bribes: []modern.BribeHook{{Role: modern.BribeCivicPolitician, OfficialID: official.ID}},
	})
	_ = informant

	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{
		SectorID: "tech", Currency: kernel.ReserveCurrency, TaintedProceedsUSD: 4_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: biz.ID, Kind: kernel.RelOwns})

	rivalFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(rivalFirm, reg, modern.CompFirm, modern.FirmComponent{SectorID: "tech", Currency: kernel.ReserveCurrency})

	ipoMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(ipoMkt, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: countryID, Currency: kernel.ReserveCurrency, Price: 10_000, IsCompanyListing: true, IssuerBusinessID: biz.ID,
	})
	secMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(secMkt, reg, modern.CompMarket, modern.MarketComponent{
		CountryID: countryID, Currency: kernel.ReserveCurrency, Price: 5_000,
	})

	ws.Clock.Tick = 10
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 1: %v", err)
	}
	storeEnt, sc, ok := modern.FindSecretsStore(ws, reg)
	if !ok || len(sc.Secrets) < 5 {
		t.Fatalf("expected >=5 organic secrets synced, got ok=%v len=%d", ok, len(sc.Secrets))
	}

	// Queue matured ops across all 5 OpKinds with deterministic 1.0 success / 1.0 detect on first two to cover every branch.
	sc.ActiveOps = []modern.CovertOpRecord{
		{ID: "op_1", OperatorID: actorID, TargetID: rival.ID, OpKind: modern.CovertOpPIBasic, ResolveTick: 11, SuccessOdds: 1.0, DetectionRisk: 1.0, EscrowCostLocal: 250_000, Currency: kernel.ReserveCurrency},
		{ID: "op_2", OperatorID: actorID, TargetID: rivalFirm.ID, OpKind: modern.CovertOpPICorporate, ResolveTick: 11, SuccessOdds: 1.0, DetectionRisk: 0.0},
		{ID: "op_3", OperatorID: actorID, TargetID: rivalFirm.ID, MarketID: ipoMkt.ID, OpKind: modern.CovertOpCorpInsiderTip, ResolveTick: 11, SuccessOdds: 1.0, DetectionRisk: 1.0},
		{ID: "op_4", OperatorID: actorID, TargetID: rivalFirm.ID, MarketID: secMkt.ID, OpKind: modern.CovertOpCorpInsiderTip, ResolveTick: 11, SuccessOdds: 1.0, DetectionRisk: 0.0},
		{ID: "op_5", OperatorID: actorID, TargetID: rivalFirm.ID, BeneficiaryBizID: biz.ID, OpKind: modern.CovertOpCorpTradeSecret, ResolveTick: 11, SuccessOdds: 1.0, DetectionRisk: 0.0},
		{ID: "op_6", OperatorID: actorID, TargetID: rivalFirm.ID, OpKind: modern.CovertOpCorpDirt, ResolveTick: 11, SuccessOdds: 1.0, DetectionRisk: 0.0},
		{ID: "op_7", OperatorID: actorID, TargetID: rival.ID, OpKind: modern.CovertOpPIBasic, ResolveTick: 11, SuccessOdds: 0.0, DetectionRisk: 0.0},
		{ID: "op_8", OperatorID: actorID, TargetID: rivalFirm.ID, OpKind: modern.CovertOpCorpDirt, ResolveTick: 11, SuccessOdds: 0.0, DetectionRisk: 0.0},
	}
	_ = kernel.SetComponent(storeEnt, reg, modern.CompSecrets, sc)

	var tradeSecretEvents int
	bus.Subscribe(modern.EventTradeSecretStolen, func(_ *kernel.TickContext, _ kernel.Event) error {
		tradeSecretEvents++
		return nil
	})
	ws.Clock.Tick = 11
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 2: %v", err)
	}
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain: %v", err)
	}
	if tradeSecretEvents != 1 {
		t.Fatalf("expected 1 EventTradeSecretStolen, got %d", tradeSecretEvents)
	}

	// Own ipoMkt to trigger insider-tip consumption on Tick 12, then advance past expiry.
	ws.Graph.Add(kernel.Relation{From: actorID, To: ipoMkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 1000}})
	ws.Clock.Tick = 12
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 3: %v", err)
	}
	ws.Clock.Tick = 20
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 4: %v", err)
	}
	_ = capPoolID
}

func TestSecretsEventBusSubscribersAndPassiveLeaks(t *testing.T) {
	ws, reg, bus, sys, actorID, countryID, _ := newTestSecretsWorld(t)
	storeEnt, sc := modern.FindOrCreateSecretsStore(ws, reg)
	witness := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})

	ndaContract := ws.Contracts.Add(kernel.Contract{
		Kind: modern.ContractKindNDAHushMoney, Direction: kernel.DirectionOutflow,
		Priority: kernel.PriorityUnsecuredDebt, Payer: actorID, Payee: witness.ID,
		Resource: "TRY", Amount: 1_000_000, Active: true,
	})
	s1 := modern.UpsertSecret(&sc, modern.SecretRecord{
		SubjectID: actorID, RelatedEntityID: firm.ID, Kind: modern.SecretKindAccountingFraud,
		Severity: 82, EvidenceStrength: 45, WitnessIDs: []kernel.EntityID{witness.ID},
		SilencedWitnessIDs: []kernel.EntityID{witness.ID}, NDAContractID: ndaContract.ID,
		DemandAmountLocal: 5_000_000, DemandCurrency: "TRY", IllicitAmountUSD: 10_000_000, CreatedTick: 1,
	})
	s2 := modern.UpsertSecret(&sc, modern.SecretRecord{
		SubjectID: actorID, Kind: modern.SecretKindUndeclaredOffshore,
		Severity: 90, EvidenceStrength: 88, HolderIDs: []kernel.EntityID{witness.ID}, CreatedTick: 1,
	})
	sc.ActiveOps = append(sc.ActiveOps, modern.CovertOpRecord{
		ID: "op_r", OperatorID: actorID, TargetID: firm.ID, OpKind: modern.CovertOpCorpDirt,
		ResolveTick: 99, EscrowCostLocal: 2_000_000, Currency: "TRY",
	})
	_ = kernel.SetComponent(storeEnt, reg, modern.CompSecrets, sc)

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// 1. TaxAudit elevates EvidenceStrength +20.
	bus.Emit(kernel.Event{Type: modern.EventTaxAudit, Tick: 5, Payload: modern.TaxAuditPayload{PersonID: actorID, CountryID: countryID}})
	// 2. Redenomination rescales TRY DemandAmountLocal & EscrowCostLocal + USD IllicitAmountUSD.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Tick: 5, Payload: modern.CurrencyRedenominatedPayload{Currency: "TRY", Factor: 1000}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Tick: 5, Payload: modern.CurrencyRedenominatedPayload{Currency: kernel.ReserveCurrency, Factor: 1000}})
	// 3. NDA ContractDefault revokes NDA and enqueues StoryletNDABreachNotice.
	bus.Emit(kernel.Event{Type: modern.EventContractDefault, Tick: 5, Payload: modern.ContractDefaultPayload{ContractID: ndaContract.ID, PayerID: actorID, PayeeID: witness.ID, Kind: modern.ContractKindNDAHushMoney}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain 1: %v", err)
	}

	_, scAfter, _ := modern.FindSecretsStore(ws, reg)
	rec1 := modern.FindSecretByID(&scAfter, s1.ID)
	if rec1 == nil || rec1.NDAContractID != 0 || rec1.DemandAmountLocal != 5_000 || rec1.IllicitAmountUSD != 10_000 {
		t.Fatalf("unexpected rec1 after audit/redenom/nda-default: %+v", rec1)
	}
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != modern.StoryletNDABreachNotice {
		t.Fatalf("expected StoryletNDABreachNotice interrupt, got %+v", ws.PendingInterrupts)
	}
	ws.PendingInterrupts = nil

	// 4. FirmBankrupt cancels active op targeting firm and exposes accounting_fraud.
	var exposedCount int
	bus.Subscribe(modern.EventSecretExposed, func(_ *kernel.TickContext, _ kernel.Event) error {
		exposedCount++
		return nil
	})
	bus.Emit(kernel.Event{Type: modern.EventFirmBankrupt, Tick: 6, Payload: modern.FirmBankruptPayload{FirmID: firm.ID}})
	// 5. PersonDied strips witness from s2 and may trigger dead-man's switch.
	bus.Emit(kernel.Event{Type: modern.EventPersonDied, Tick: 6, Payload: modern.PersonDiedPayload{PersonID: witness.ID}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain 2: %v", err)
	}
	if exposedCount != 1 {
		t.Fatalf("expected 1 EventSecretExposed from bankrupt firm fraud, got %d", exposedCount)
	}
	_, scAfter2, _ := modern.FindSecretsStore(ws, reg)
	if len(scAfter2.ActiveOps) != 0 {
		t.Fatalf("expected firm op cancelled on bankruptcy, got %d", len(scAfter2.ActiveOps))
	}
	rec2 := modern.FindSecretByID(&scAfter2, s2.ID)
	if rec2 == nil || len(rec2.HolderIDs) != 0 {
		t.Fatalf("expected dead holder removed from s2, got %+v", rec2)
	}

	// 6. Passive leak dawn-raid & interactive interrupts over 120 ticks.
	hostile := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	rec2.HolderIDs = []kernel.EntityID{hostile.ID}
	rec2.EvidenceStrength = 60
	modern.UpsertSecret(&scAfter2, modern.SecretRecord{
		SubjectID: actorID, Kind: modern.SecretKindBribery, Severity: 85, EvidenceStrength: 90, CreatedTick: 6,
	})
	_ = kernel.SetComponent(storeEnt, reg, modern.CompSecrets, scAfter2)
	sawInterrupt := false
	for tick := kernel.Tick(7); tick < 180; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d: %v", tick, err)
		}
		if err := bus.Drain(ctx); err != nil {
			t.Fatalf("Drain %d: %v", tick, err)
		}
		if len(ws.PendingInterrupts) > 0 {
			sawInterrupt = true
		}
	}
	if !sawInterrupt && exposedCount < 2 {
		t.Fatal("expected passive leak or dawn-raid exposure over 170 ticks")
	}

	// 7. Archive pruning (> MaxArchivedSecrets older than 60 ticks) + expired NDA cleanup + CounterIntel/Bribe shield + deadman trigger.
	storeEnt, sc3, _ := modern.FindSecretsStore(ws, reg)
	for i := 0; i < modern.MaxArchivedSecrets+3; i++ {
		sc3.Secrets = append(sc3.Secrets, modern.SecretRecord{
			ID:          modern.NextSecretID(&sc3, "arch"),
			SubjectID:   actorID,
			Kind:        modern.SecretKindHiddenAffair,
			Severity:    50,
			ExposedTick: 1,
		})
	}
	// Expired NDA link cleanup.
	sc3.Secrets = append(sc3.Secrets, modern.SecretRecord{
		ID:                 modern.NextSecretID(&sc3, "expnda"),
		SubjectID:          actorID,
		Kind:               modern.SecretKindHiddenAffair,
		Severity:           65,
		EvidenceStrength:   50,
		WitnessIDs:         []kernel.EntityID{hostile.ID},
		NDAContractID:      999999,
		NDAExpiresTick:     5,
		SilencedWitnessIDs: []kernel.EntityID{hostile.ID},
	})
	sc3.CounterIntelActorID = actorID
	sc3.CounterIntelUntilTick = 500
	_ = kernel.SetComponent(storeEnt, reg, modern.CompSecrets, sc3)
	// Lower country RuleOfLaw < 60 to hit bribe shield path.
	cEnt := ws.Entities.Get(countryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry)
	cc.RuleOfLaw = 45
	_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, cc)
	_ = kernel.SetComponent(ws.Entities.Get(actorID), reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Bribes: []modern.BribeHook{{Role: modern.BribePoliceChief}},
	})
	ws.Clock.Tick = 200
	ws.PendingInterrupts = nil
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 200: %v", err)
	}
	// Trigger dead-man's switch deterministically across several witness deaths.
	for k := 0; k < 12; k++ {
		w := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		storeEnt, scD, _ := modern.FindSecretsStore(ws, reg)
		modern.UpsertSecret(&scD, modern.SecretRecord{
			ID:        modern.NextSecretID(&scD, "dm"),
			SubjectID: actorID, Kind: modern.SecretKindKompromat,
			Severity: 85, EvidenceStrength: 60, HolderIDs: []kernel.EntityID{w.ID}, CreatedTick: 200,
		})
		_ = kernel.SetComponent(storeEnt, reg, modern.CompSecrets, scD)
		ws.PendingInterrupts = nil
		ws.Clock.Tick = kernel.Tick(201 + k)
		bus.Emit(kernel.Event{Type: modern.EventPersonDied, Tick: ws.Clock.Tick, Payload: modern.PersonDiedPayload{PersonID: w.ID}})
		_ = bus.Drain(ctx)
		if len(ws.PendingInterrupts) > 0 && ws.PendingInterrupts[0].StoryletID == modern.StoryletDeadMansSwitch {
			break
		}
	}
}
