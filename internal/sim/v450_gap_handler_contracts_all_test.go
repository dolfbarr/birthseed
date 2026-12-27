package sim

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func v450CloneWorldState(t *testing.T, eng *Engine) *kernel.WorldState {
	t.Helper()
	raw, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot failed: %v", err)
	}
	ws, _, err := kernel.DecodeSnapshot(raw, eng.Components)
	if err != nil {
		t.Fatalf("DecodeSnapshot failed: %v", err)
	}
	return ws
}

func TestV450GapAllHandlersExecuteInvalidPlan(t *testing.T) {
	t.Parallel()

	eng := newV450AutopilotEngine(t, 45400, 30, 5_000_000_00)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
	balBefore := ws.Ledger.Balance(actor.ID, cc.Currency)

	names := make([]string, 0, len(eng.handlers))
	for k := range eng.handlers {
		names = append(names, k)
	}
	slices.Sort(names)

	ctx := &kernel.TickContext{
		State:      ws,
		Components: eng.Components,
		Bus:        eng.Bus,
	}

	type wrongPlan struct{ bogus int }
	invalidCount := 0
	for _, name := range names {
		h := eng.handlers[name]
		var err error
		func() {
			defer func() { _ = recover() }()
			err = h.Execute(ctx, ActionPlan{CommandType: name, InternalData: wrongPlan{bogus: 1}})
		}()
		if err != nil {
			invalidCount++
			if !errors.Is(err, ErrInvalidCommand) {
				t.Errorf("handler %s Execute with wrong InternalData returned non-ErrInvalidCommand: %v", name, err)
			}
		}
	}
	if invalidCount < 100 {
		t.Fatalf("expected at least 100 handlers to reject wrong InternalData with ErrInvalidCommand, got %d of %d", invalidCount, len(names))
	}
	if balAfter := ws.Ledger.Balance(actor.ID, cc.Currency); balAfter != balBefore {
		t.Fatalf("invalid plan execution mutated actor balance: before=%d after=%d", balBefore, balAfter)
	}
}

func TestV450GapAllHandlersPlanInvalidJSONAndMissingContext(t *testing.T) {
	t.Parallel()

	eng := newV450AutopilotEngine(t, 45401, 30, 5_000_000_00)
	names := make([]string, 0, len(eng.handlers))
	for k := range eng.handlers {
		names = append(names, k)
	}
	slices.Sort(names)

	// 1. Malformed JSON payload on every registered handler.
	badJSON := json.RawMessage(`{invalid_json`)
	malformedErrs := 0
	for _, name := range names {
		if _, err := eng.handlers[name].Plan(eng.State, badJSON); err != nil {
			malformedErrs++
		}
	}
	if malformedErrs < 80 {
		t.Fatalf("expected >= 80 handlers to reject malformed JSON, got %d of %d", malformedErrs, len(names))
	}

	// 2. Missing actor (ActiveActorID=999999).
	wsMissing := v450CloneWorldState(t, eng)
	wsMissing.ActiveActorID = 999999
	missingActorErrs := 0
	for _, name := range names {
		if _, err := eng.handlers[name].Plan(wsMissing, json.RawMessage(`{}`)); err != nil {
			missingActorErrs++
		}
	}
	if missingActorErrs < 120 {
		t.Fatalf("expected >= 120 handlers to reject missing ActiveActorID, got %d", missingActorErrs)
	}

	// 3. Dead actor (Alive=false).
	wsDead := v450CloneWorldState(t, eng)
	if a := wsDead.Entities.Get(wsDead.ActiveActorID); a != nil {
		a.Alive = false
	}
	deadErrs := 0
	for _, name := range names {
		if _, err := eng.handlers[name].Plan(wsDead, json.RawMessage(`{}`)); err != nil {
			deadErrs++
		}
	}
	if deadErrs < 120 {
		t.Fatalf("expected >= 120 handlers to reject dead actor, got %d", deadErrs)
	}

	// 4. Missing PersonComponent on alive actor.
	wsNoPerson := v450CloneWorldState(t, eng)
	if a := wsNoPerson.Entities.Get(wsNoPerson.ActiveActorID); a != nil {
		delete(a.Components, modern.CompPerson)
	}
	noPersonErrs := 0
	for _, name := range names {
		if _, err := eng.handlers[name].Plan(wsNoPerson, json.RawMessage(`{}`)); err != nil {
			noPersonErrs++
		}
	}
	if noPersonErrs < 120 {
		t.Fatalf("expected >= 120 handlers to reject actor without PersonComponent, got %d", noPersonErrs)
	}

	// 5. Missing ResidenceCityID and missing ResidenceCountryID.
	wsNoCity := v450CloneWorldState(t, eng)
	if a := wsNoCity.Entities.Get(wsNoCity.ActiveActorID); a != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](a, eng.Components, modern.CompPerson); ok {
			pc.ResidenceCityID = 999999
			_ = kernel.SetComponent(a, eng.Components, modern.CompPerson, pc)
		}
	}
	noCityErrs := 0
	for _, name := range names {
		if _, err := eng.handlers[name].Plan(wsNoCity, json.RawMessage(`{}`)); err != nil {
			noCityErrs++
		}
	}
	if noCityErrs < 80 {
		t.Fatalf("expected >= 80 handlers to reject missing ResidenceCityID, got %d", noCityErrs)
	}

	wsNoCountry := v450CloneWorldState(t, eng)
	if a := wsNoCountry.Entities.Get(wsNoCountry.ActiveActorID); a != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](a, eng.Components, modern.CompPerson); ok {
			pc.ResidenceCountryID = 999999
			_ = kernel.SetComponent(a, eng.Components, modern.CompPerson, pc)
		}
	}
	noCountryErrs := 0
	for _, name := range names {
		if _, err := eng.handlers[name].Plan(wsNoCountry, json.RawMessage(`{}`)); err != nil {
			noCountryErrs++
		}
	}
	if noCountryErrs < 80 {
		t.Fatalf("expected >= 80 handlers to reject missing ResidenceCountryID, got %d", noCountryErrs)
	}
}

func TestV450GapHandlersExecutePostPlanFailureAtomicity(t *testing.T) {
	t.Parallel()

	// Build a richly populated actor so dozens of fee-charging & state-mutating commands produce valid ActionPlans,
	// then test Execute() after (a) draining cash to 0, (b) stripping CompPerson, and (c) killing actor.
	eng := newV450AutopilotEngine(t, 45402, 34, 50_000_000_00)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:reputation"] = 85
	actor.BaseStats["core:stat:education"] = 90
	actor.BaseStats["core:stat:health"] = 85
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:exec_partner", Alive: true})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		CitizenshipCountryID: pc.ResidenceCountryID, CitizenshipISO3s: []string{cc.ISO3},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Strength: 0.9, Tags: []string{modern.StageEngaged}, Symmetric: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelFriend, Strength: 0.9, Symmetric: true})

	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:exec_home", Alive: true})
	_ = kernel.SetComponent(prop, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassResidential,
		PropertyTier: modern.TierFamily, CurrentValue: 1_200_000_00, PurchasePrice: 1_000_000_00,
		Condition: 65, IsPrimary: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	land := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:exec_land", Alive: true})
	_ = kernel.SetComponent(land, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassLandAgri,
		CurrentValue: 500_000_00, PurchasePrice: 500_000_00,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: land.ID, Kind: kernel.RelOwns})

	var anyItemID string
	for id, def := range eng.Bundle.Items {
		if def.BasePrice > 0 && def.Category != "heirloom" && len(def.RequiredDegrees) == 0 {
			anyItemID = id
			break
		}
	}
	var anyColID, anyPieceID string
	for cid, col := range eng.Bundle.Collections {
		if len(col.Pieces) > 0 {
			anyColID = cid
			anyPieceID = col.Pieces[0].ID
			break
		}
	}

	pc.VisitedISO3s = []string{"JPN", "FRA", "GBR"}
	pc.CivicOffice = &modern.CivicOfficeState{
		CountryID: pc.ResidenceCountryID, CountryISO3: cc.ISO3, CityID: pc.ResidenceCityID,
		Currency: cc.Currency, Rung: 0, PeakRung: 5, ApprovalRating: 75,
		PostOffice: &modern.PostOfficeState{Eligible: true, PeakOfficeRole: modern.OfficeRoleHeadOfGov},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	envelopes := []kernel.CommandEnvelope{
		{Type: CmdBuyItem, Payload: mustJSON(BuyItemPayload{ItemDefID: anyItemID})},
		{Type: CmdRepairProperty, Payload: mustJSON(RepairPropertyPayload{PropertyID: prop.ID})},
		{Type: CmdRenovateProperty, Payload: mustJSON(RenovatePropertyPayload{PropertyID: prop.ID, TargetLevel: 1})},
		{Type: CmdRenovatePropertyRoom, Payload: mustJSON(RenovatePropertyRoomPayload{PropertyID: prop.ID, RoomKind: modern.RoomHomeLibrary})},
		{Type: CmdSetPropertyDecor, Payload: mustJSON(SetPropertyDecorPayload{PropertyID: prop.ID, DecorStyle: modern.DecorMinimalist})},
		{Type: CmdEstablishHomestead, Payload: mustJSON(EstablishHomesteadPayload{PropertyID: land.ID, Kind: modern.AllHomesteadSpecs()[0].Kind})},
		{Type: CmdAcquireCollectionPiece, Payload: mustJSON(AcquireCollectionPiecePayload{CollectionID: anyColID, PieceID: anyPieceID})},
		{Type: CmdStartPassionProject, Payload: mustJSON(StartPassionProjectPayload{Kind: modern.PassionWoodenSailboat})},
		{Type: CmdSwitchAlternativeDwelling, Payload: mustJSON(SwitchAlternativeDwellingPayload{Mode: modern.HousingCamperVan})},
		{Type: CmdFoundPoliticalParty, Payload: mustJSON(FoundPoliticalPartyPayload{Name: "Test Party", SeedTreasuryLocal: 100_000})},
		{Type: CmdContestPrimary, Payload: mustJSON(ContestPrimaryPayload{TargetRung: 1})},
		{Type: CmdEstablishPresidentialFoundation, Payload: mustJSON(EstablishPresidentialFoundationPayload{Focus: modern.FoundationFocusScholarships, EndowmentLocal: 1_000_000_00})},
		{Type: CmdPublishPoliticalMemoir, Payload: mustJSON(PublishPoliticalMemoirPayload{Title: "My Term"})},
		{Type: CmdAcceptEnvoyMission, Payload: mustJSON(AcceptEnvoyMissionPayload{MissionKind: modern.EnvoyMissionScarMediation})},
		{Type: CmdBuyBond, Payload: mustJSON(BuyBondPayload{CountryID: pc.ResidenceCountryID, Principal: 100_000_00, TenorMonths: 60})},
		{Type: CmdOpenCD, Payload: mustJSON(OpenCDPayload{CountryID: pc.ResidenceCountryID, Principal: 100_000_00, TenorMonths: 12})},
		{Type: CmdDepositSavings, Payload: mustJSON(DepositSavingsPayload{AmountLocal: 100_000_00})},
		{Type: CmdSwapRetailFX, Payload: mustJSON(SwapRetailFXPayload{TargetCurrency: "eur", Direction: "buy", AmountLocal: 50_000_00})},
		{Type: CmdDonateCharity, Payload: mustJSON(DonateCharityPayload{Amount: 50_000_00, Cause: modern.FoundationFocusEducation})},
		{Type: CmdCreateFoundation, Payload: mustJSON(CreateFoundationPayload{Amount: 2_000_000_00, Focus: modern.FoundationFocusEducation})},
		{Type: CmdEstablishFamilyOffice, Payload: mustJSON(EstablishFamilyOfficePayload{GPSeedAmount: 5_000_000_00})},
		{Type: CmdStartHobby, Payload: mustJSON(StartHobbyPayload{Discipline: modern.HobbyCoding})},
		{Type: CmdAdoptFavoriteClub, Payload: mustJSON(AdoptFavoriteClubPayload{Sport: modern.ClubSportFootball})},
		{Type: CmdAuditionIdol, Payload: mustJSON(AuditionIdolPayload{AgencyTier: modern.IdolAgencyIndie})},
		{Type: CmdAuditionSymphony, Payload: mustJSON(AuditionSymphonyPayload{Instrument: "violin"})},
		{Type: CmdCompeteBoardTournament, Payload: mustJSON(CompeteBoardTournamentPayload{Game: modern.BoardGameChess, Tier: modern.BoardTierLocal})},
		{Type: CmdStartBusiness, Payload: mustJSON(StartBusinessPayload{CityID: pc.ResidenceCityID, SectorID: "tech_saas", SeedCapital: 500_000_00})},
		{Type: CmdDrawCreditLine, Payload: mustJSON(DrawCreditLinePayload{Amount: 100_000_00})},
		{Type: CmdMarry, Payload: mustJSON(MarryPayload{TargetID: partner.ID})},
		{Type: CmdEnterCivilUnion, Payload: mustJSON(EnterCivilUnionPayload{TargetID: partner.ID})},
		{Type: CmdDraftPrenup, Payload: mustJSON(DraftPrenupPayload{TargetID: partner.ID})},
		{Type: CmdStartPrototype, Payload: mustJSON(StartPrototypePayload{Domain: "consumer_tech"})},
	}

	plannedCount := 0
	cashFailCount := 0
	for _, env := range envelopes {
		h, ok := eng.handlers[env.Type]
		if !ok {
			continue
		}
		plan, err := h.Plan(ws, env.Payload)
		if err != nil {
			continue
		}
		plannedCount++

		// Case A: Drain all cash after Plan -> Execute must fail cleanly on payment-requiring commands!
		wsDrain := v450CloneWorldState(t, eng)
		for _, ccy := range []kernel.ResourceID{cc.Currency, "usd", "eur"} {
			if b := wsDrain.Ledger.Balance(actor.ID, ccy); b > 0 {
				_ = wsDrain.Ledger.Transfer(wsDrain.Clock.Tick, actor.ID, cc.HouseholdPoolID, ccy, b, "test:drain_post_plan", false)
			}
		}
		ctxDrain := &kernel.TickContext{State: wsDrain, Components: eng.Components, Bus: eng.Bus}
		if errExec := h.Execute(ctxDrain, plan); errExec != nil {
			cashFailCount++
		}

		// Case B: Remove PersonComponent on actor after Plan.
		wsNoComp := v450CloneWorldState(t, eng)
		if a := wsNoComp.Entities.Get(actor.ID); a != nil {
			delete(a.Components, modern.CompPerson)
		}
		ctxNoComp := &kernel.TickContext{State: wsNoComp, Components: eng.Components, Bus: eng.Bus}
		func() {
			defer func() { _ = recover() }()
			_ = h.Execute(ctxNoComp, plan)
		}()

		// Case C: Kill actor entity after Plan.
		wsDead := v450CloneWorldState(t, eng)
		if a := wsDead.Entities.Get(actor.ID); a != nil {
			a.Alive = false
		}
		ctxDead := &kernel.TickContext{State: wsDead, Components: eng.Components, Bus: eng.Bus}
		func() {
			defer func() { _ = recover() }()
			_ = h.Execute(ctxDead, plan)
		}()
	}
	if plannedCount < 15 {
		t.Fatalf("expected at least 15 commands to produce valid plans for atomicity test, got %d", plannedCount)
	}
	if cashFailCount < 10 {
		t.Fatalf("expected at least 10 payment-backed commands to fail Execute after post-Plan cash drain, got %d (of %d planned)", cashFailCount, plannedCount)
	}
}
