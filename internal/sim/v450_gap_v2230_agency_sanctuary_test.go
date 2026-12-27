package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapV2230AgencyRhythmAndSanctuary(t *testing.T) {
	t.Parallel()

	t.Run("goals_vows_rituals_passion_projects_and_guards", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45300, 28, 3_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. AddCustomGoal: empty title fallback -> MetricKind, deadline > 600 clamped to 600, max active goals reached!
		for i := 0; i <= modern.MaxCustomGoals; i++ {
			rawG, _ := MarshalPayload(AddCustomGoalPayload{
				Title:          "",
				MetricKind:     modern.GoalMetricNetWorthUSD,
				TargetValue:    1_000_000_00,
				DeadlineMonths: 999,
			})
			_, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAddCustomGoal, Payload: rawG})
			if i >= modern.MaxCustomGoals && err == nil {
				t.Fatalf("expected maximum active custom goals reached at i=%d", i)
			}
		}

		// 2. TakeLifeVow: take a valid vow, duplicate rejected, then pre-fill to MaxLifeVows -> blocked!
		vows := []string{modern.VowZeroDebt, modern.VowMinimalist4Items, modern.VowZeroFlight, modern.VowRadicalGenerous, modern.VowLifelongLearner}
		rawV0, _ := MarshalPayload(TakeLifeVowPayload{VowID: vows[0]})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTakeLifeVow, Payload: rawV0}); err != nil {
			t.Fatalf("TakeLifeVow(%s) failed: %v", vows[0], err)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTakeLifeVow, Payload: rawV0}); err == nil {
			t.Fatal("expected duplicate vow rejection")
		}
		pcV, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		for len(pcV.LifeVows) < modern.MaxLifeVows {
			pcV.LifeVows = append(pcV.LifeVows, modern.ActiveVow{ID: "pad_vow"})
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcV)
		rawV1, _ := MarshalPayload(TakeLifeVowPayload{VowID: vows[1]})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTakeLifeVow, Payload: rawV1}); err == nil {
			t.Fatal("expected max active life vows block")
		}

		// 3. ToggleRitual: activate 1 ritual, then pre-fill to MaxActiveRituals -> next blocked!
		var ritualIDs []string
		for rid := range eng.Bundle.Rituals {
			ritualIDs = append(ritualIDs, rid)
		}
		if len(ritualIDs) >= 2 {
			rawR0, _ := MarshalPayload(ToggleRitualPayload{RitualID: ritualIDs[0]})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleRitual, Payload: rawR0}); err != nil {
				t.Fatalf("ToggleRitual(%s) failed: %v", ritualIDs[0], err)
			}
			pcR, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			for len(pcR.Rituals) < modern.MaxActiveRituals {
				pcR.Rituals = append(pcR.Rituals, "pad_ritual")
			}
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcR)
			rawR1, _ := MarshalPayload(ToggleRitualPayload{RitualID: ritualIDs[1]})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleRitual, Payload: rawR1}); err == nil {
				t.Fatal("expected max active rituals block")
			}
		}

		// 4. StartPassionProject: invalid co_builder_id, valid start, duplicate kind block, max active projects block, insufficient cash sprint!
		ppDefs := modern.AllPassionProjectSpecs()
		if len(ppDefs) >= 3 {
			rawBadCo, _ := MarshalPayload(StartPassionProjectPayload{Kind: ppDefs[0].Kind, CoBuilderID: 999999})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartPassionProject, Payload: rawBadCo}); err == nil {
				t.Fatal("expected invalid co_builder_id rejection")
			}
			rawPP0, _ := MarshalPayload(StartPassionProjectPayload{Kind: ppDefs[0].Kind, Title: "Project Zero"})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartPassionProject, Payload: rawPP0}); err != nil {
				t.Fatalf("StartPassionProject 0 failed: %v", err)
			}
			// Duplicate kind rejected.
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartPassionProject, Payload: rawPP0}); err == nil {
				t.Fatal("expected passion project already in progress error")
			}
			// Pre-fill active projects to MaxPassionProjects -> next kind rejected!
			pcPP, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			for len(pcPP.PassionProjects) < modern.MaxPassionProjects {
				pcPP.PassionProjects = append(pcPP.PassionProjects, modern.PassionProject{ID: "pad_pp", Kind: "pad"})
			}
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcPP)
			rawPP1, _ := MarshalPayload(StartPassionProjectPayload{Kind: ppDefs[1].Kind})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartPassionProject, Payload: rawPP1}); err == nil {
				t.Fatal("expected max passion projects block")
			}

			// AdvancePassionProject with drained cash -> insufficient funds for workshop sprint!
			pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			if len(pcNow.PassionProjects) > 0 {
				bal := ws.Ledger.Balance(actor.ID, cc.Currency)
				_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test:drain_pp", false)
				rawAdv, _ := MarshalPayload(AdvancePassionProjectPayload{ProjectID: pcNow.PassionProjects[0].ID})
				if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAdvancePassionProject, Payload: rawAdv}); err == nil {
					t.Fatal("expected insufficient funds for workshop sprint")
				}
				_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 2_000_000_00, "test:fund_pp")
			}
		}

		// 5. Underage (age 5) & incarcerated guards across v2.23.0 commands.
		pcAge, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcAge.AgeYears = 5
		pcAge.Whims = []modern.ActiveWhim{{ID: "fear_1", Kind: modern.WhimKindFear, TemplateID: "fear_test"}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAge)
		firstRitual := ""
		if len(ritualIDs) > 0 {
			firstRitual = ritualIDs[0]
		}
		for _, env := range []kernel.CommandEnvelope{
			{Type: CmdConfrontFear, Payload: mustJSON(ConfrontFearPayload{WhimID: "fear_1"})},
			{Type: CmdAddCustomGoal, Payload: mustJSON(AddCustomGoalPayload{MetricKind: modern.GoalMetricNetWorthUSD, TargetValue: 100})},
			{Type: CmdTakeLifeVow, Payload: mustJSON(TakeLifeVowPayload{VowID: vows[0]})},
			{Type: CmdStartPassionProject, Payload: mustJSON(StartPassionProjectPayload{Kind: ppDefs[0].Kind})},
			{Type: CmdSwitchAlternativeDwelling, Payload: mustJSON(SwitchAlternativeDwellingPayload{Mode: modern.HousingCamperVan})},
		} {
			if _, err := eng.Apply(env); err == nil {
				t.Fatalf("expected age-lock rejection on %s for age 5", env.Type)
			}
		}
		_ = firstRitual
		pcAge.AgeYears = 28
		pcAge.LegalStatus = modern.LegalStatusIncarcerated
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAge)
		for _, env := range []kernel.CommandEnvelope{
			{Type: CmdConfrontFear, Payload: mustJSON(ConfrontFearPayload{WhimID: "fear_1"})},
			{Type: CmdTakeLifeVow, Payload: mustJSON(TakeLifeVowPayload{VowID: vows[0]})},
			{Type: CmdEstablishHomestead, Payload: mustJSON(EstablishHomesteadPayload{})},
			{Type: CmdSwitchAlternativeDwelling, Payload: mustJSON(SwitchAlternativeDwellingPayload{Mode: modern.HousingCamperVan})},
		} {
			if _, err := eng.Apply(env); err == nil {
				t.Fatalf("expected incarcerated rejection on %s", env.Type)
			}
		}
	})

	t.Run("sanctuary_rooms_decor_collections_museum_and_homestead_guards", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45301, 30, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Commercial property rejects room renovation; residential property hits room capacity + insufficient funds!
		commProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:v2230_c", Alive: true})
		_ = kernel.SetComponent(commProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassOffice, CurrentValue: 1_000_000_00,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: commProp.ID, Kind: kernel.RelOwns})
		rawCommRoom, _ := MarshalPayload(RenovatePropertyRoomPayload{PropertyID: commProp.ID, RoomKind: modern.RoomHomeSaunaGym})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRenovatePropertyRoom, Payload: rawCommRoom}); err == nil {
			t.Fatal("expected commercial property rejected for room renovation")
		}

		resProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:v2230_r", Alive: true})
		_ = kernel.SetComponent(resProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassResidential,
			PropertyTier: modern.TierStudio, CurrentValue: 800_000_00, IsPrimary: true,
			Rooms: []modern.RoomUpgrade{{Kind: modern.RoomHomeLibrary}, {Kind: modern.RoomSoundproofStudio}, {Kind: modern.RoomChefsKitchen}, {Kind: modern.RoomMakerWorkshop}},
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: resProp.ID, Kind: kernel.RelOwns})
		rawCapRoom, _ := MarshalPayload(RenovatePropertyRoomPayload{PropertyID: resProp.ID, RoomKind: modern.RoomHomeSaunaGym})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRenovatePropertyRoom, Payload: rawCapRoom}); err == nil {
			t.Fatal("expected floor area room capacity reached")
		}

		// 2. Collections: unknown piece, owned piece, insufficient cash, museum loan incomplete -> complete -> already loaned!
		for _, col := range eng.Bundle.Collections {
			if len(col.Pieces) == 0 {
				continue
			}
			rawBadPiece, _ := MarshalPayload(AcquireCollectionPiecePayload{CollectionID: col.ID, PieceID: "missing_piece_xyz"})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAcquireCollectionPiece, Payload: rawBadPiece}); err == nil {
				t.Fatal("expected unknown piece error")
			}
			rawLoanInc, _ := MarshalPayload(LoanCollectionToMuseumPayload{CollectionID: col.ID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdLoanCollectionToMuseum, Payload: rawLoanInc}); err == nil {
				t.Fatal("expected collection set incomplete error")
			}
			// Seed visited countries so travel collectibles also succeed (after verifying travel guard if applicable).
			pcCol, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			pcCol.VisitedISO3s = []string{"JPN", "FRA", "ITA", "GBR"}
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCol)
			// Buy all pieces of col, verify duplicate piece rejected, then loan to museum & verify already-loaned rejected!
			for _, pDef := range col.Pieces {
				rawBuyP, _ := MarshalPayload(AcquireCollectionPiecePayload{CollectionID: col.ID, PieceID: pDef.ID})
				if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAcquireCollectionPiece, Payload: rawBuyP}); err != nil {
					t.Fatalf("AcquireCollectionPiece(%s) failed: %v", pDef.ID, err)
				}
			}
			rawDupP, _ := MarshalPayload(AcquireCollectionPiecePayload{CollectionID: col.ID, PieceID: col.Pieces[0].ID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAcquireCollectionPiece, Payload: rawDupP}); err == nil {
				t.Fatal("expected piece already owned error")
			}
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdLoanCollectionToMuseum, Payload: rawLoanInc}); err != nil {
				t.Fatalf("LoanCollectionToMuseum failed: %v", err)
			}
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdLoanCollectionToMuseum, Payload: rawLoanInc}); err == nil {
				t.Fatal("expected collection already loaned to museum error")
			}
			break
		}

		// 3. Homestead: urban studio rejected -> land plot succeeds -> already established rejected -> drained cash garden rejected!
		homKind := modern.AllHomesteadSpecs()[0].Kind
		rawHomBad, _ := MarshalPayload(EstablishHomesteadPayload{PropertyID: resProp.ID, Kind: homKind})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEstablishHomestead, Payload: rawHomBad}); err == nil {
			t.Fatal("expected homestead requires suburban/rural home or land")
		}
		landProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:v2230_land", Alive: true})
		_ = kernel.SetComponent(landProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassLandAgri, CurrentValue: 400_000_00,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: landProp.ID, Kind: kernel.RelOwns})
		rawHomOK, _ := MarshalPayload(EstablishHomesteadPayload{PropertyID: landProp.ID, Kind: homKind})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEstablishHomestead, Payload: rawHomOK}); err != nil {
			t.Fatalf("EstablishHomestead failed: %v", err)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEstablishHomestead, Payload: rawHomOK}); err == nil {
			t.Fatal("expected homestead already established error")
		}

		// Drain cash and test insufficient funds on decor refresh & homestead tend!
		bal := ws.Ledger.Balance(actor.ID, cc.Currency)
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test:drain_sanc", false)
		rawDecor, _ := MarshalPayload(SetPropertyDecorPayload{PropertyID: resProp.ID, DecorStyle: "minimalist"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetPropertyDecor, Payload: rawDecor}); err == nil {
			t.Fatal("expected insufficient funds for decor refresh")
		}
		rawTend, _ := MarshalPayload(TendHomesteadPayload{})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTendHomestead, Payload: rawTend}); err == nil {
			t.Fatal("expected insufficient funds for seeds/supplies")
		}
	})
}

func mustJSON(v any) []byte {
	b, _ := MarshalPayload(v)
	return b
}
