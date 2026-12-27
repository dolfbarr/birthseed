package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapCrimeStoryletsAndExpandedRomance(t *testing.T) {
	t.Parallel()

	t.Run("crime_expunge_attorney_boost_and_storylet_choice_branches", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45270, 30, 3_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. ExpungeRecord with wait time remaining -> blocked; then eligible with attorney tier 2 -> succeeds/rolls!
		ws.Clock.Tick = 10
		pc.CriminalRecord = []modern.ConvictionRecord{{
			ID:            "conv_1",
			OffenseID:     modern.OffensePettyTheft,
			Class:         "misdemeanor",
			ConvictedTick: 5,
			CompletedTick: 10,
			CountryISO3:   "USA",
		}}
		pc.LegalDefenseTier = 2
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		rawExp, _ := MarshalPayload(ExpungeRecordPayload{ConvictionID: "conv_1"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdExpungeRecord, Payload: rawExp}); err == nil {
			t.Fatal("expected expunge wait-period error immediately after completion")
		}

		// Advance clock past wait period and test insufficient cash then valid expunge with attorney tier 2!
		ws.Clock.Tick = 160
		bal := ws.Ledger.Balance(actor.ID, cc.Currency)
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test:drain_exp", false)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdExpungeRecord, Payload: rawExp}); err == nil {
			t.Fatal("expected insufficient funds error for expungement")
		}
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 2_000_000_00, "test:fund_exp")
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdExpungeRecord, Payload: rawExp}); err != nil {
			t.Fatalf("ExpungeRecord with tier-2 attorney failed: %v", err)
		}

		// 2. resolveCrimeStoryletChoice branches: nil guards, visa revocation, syndicate informant/front cleansing, crew loss.
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: eng.Components}
		eng.resolveCrimeStoryletChoice(&kernel.TickContext{State: ws, Components: eng.Components}, kernel.PendingInterrupt{}, "x")

		pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc2.ActiveVisas = []modern.VisaRecord{{CountryISO3: "USA", Kind: modern.VisaSkilledWork, ExpiresAtTick: ws.Clock.Tick + 36}}
		pc2.LegalStatus = modern.LegalStatusIndicted
		pc2.PendingCase = &modern.LegalCase{
			CaseID: "case_1", OffenseID: modern.OffensePettyTheft, Class: "felony_white_collar",
			CountryISO3: "USA", IllicitUSD: 500_000, EvidenceStrength: "strong", BailUSD: 50_000,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc2)

		syn := modern.SyndicateProfileComponent{
			Archetype: modern.SyndicateWhiteCollar,
			Rank:      modern.SyndRankCapo,
			Crew: []modern.CrewMemberRecord{
				{ID: "c1", Role: "enforcer", Loyalty: 70, Competence: 1.0, IsInformant: false},
				{ID: "c2", Role: "accountant", Loyalty: 30, Competence: 1.0, IsInformant: true},
			},
			Investigation: modern.InvestigationState{WiretapEvidence: 70, PredicateCount: 3},
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, syn)

		bizFront := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:crime_front", Alive: true})
		_ = kernel.SetComponent(bizFront, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc2.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true, IsSyndicateFront: true,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizFront.ID, Kind: kernel.RelOwns})

		storyletCalls := []struct {
			storyID  string
			choiceID string
		}{
			{modern.StoryletCriminalArrestBooking, "post_bail"},
			{modern.StoryletCriminalArrestBooking, "use_bondsman"},
			{modern.StoryletCriminalCourtHearing, "fight_trial"},
			{modern.StoryletCriminalCourtHearing, "plead_guilty"},
			{modern.StoryletSyndicateTurfConflict, "retaliate"},
			{modern.StoryletSyndicateTurfConflict, "negotiate_truce"},
			{modern.StoryletSyndicateInternalAudit, "purge_informant"},
			{modern.StoryletSyndicateInternalAudit, "ignore_audit"},
			{modern.StoryletRICOIndictment, "flip_witsec"},
			{modern.StoryletRICOIndictment, "fight_rico"},
			{modern.StoryletPrisonYardConflict, "stand_ground"},
			{modern.StoryletPrisonYardConflict, "pay_tribute"},
			{modern.StoryletPrisonYardConflict, "report_guards"},
			{modern.StoryletPrisonLegalClinic, "file_appeal"},
			{modern.StoryletPrisonInfirmaryCheck, "specialist_care"},
			{modern.StoryletGuardParolePull, "bribe_escape"},
		}
		for idx, sc := range storyletCalls {
			ws.Clock.Tick = kernel.Tick(220 + idx)
			actor.Alive = true
			pcReset, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			if pcReset.PendingCase == nil {
				pcReset.PendingCase = &modern.LegalCase{
					CaseID: "case_r", OffenseID: modern.OffensePettyTheft, Class: "felony_white_collar",
					CountryISO3: "USA", IllicitUSD: 500_000, EvidenceStrength: "strong", BailUSD: 50_000,
				}
				_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcReset)
			}
			eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{
				ID: "intr_crime", StoryletID: sc.storyID, TargetID: actor.ID,
			}, sc.choiceID)
		}
	})

	t.Run("expanded_v122_romance_guards_and_storylet_choices", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45271, 30, 1_500_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.RomanticOrientation = modern.OrientBi
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		sibling := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:sib", Alive: true})
		_ = kernel.SetComponent(sibling, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 28, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientBi,
			ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: sibling.ID, Kind: kernel.RelSibling, Strength: 75})

		spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:exp_sp", Alive: true})
		_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 30, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientBi,
			ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		relSp := kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 75}
		modern.SetRelationStage(&relSp, modern.StageMarried, 1)
		ws.Graph.Add(relSp)

		lover := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:exp_lov", Alive: true})
		_ = kernel.SetComponent(lover, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 27, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientBi,
			ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: lover.ID, Kind: kernel.RelFriend, Strength: 70})

		// Guards: secret affair with blood relative or primary spouse must fail.
		for _, badID := range []kernel.EntityID{sibling.ID, spouse.ID} {
			rawAff, _ := MarshalPayload(StartAffairPayload{TargetID: badID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartAffair, Payload: rawAff}); err == nil {
				t.Fatalf("expected StartAffair rejection for target %d", badID)
			}
		}

		// Valid secret affair with lover, then duplicate secret affair blocked!
		rawAffOK, _ := MarshalPayload(StartAffairPayload{TargetID: lover.ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartAffair, Payload: rawAffOK}); err != nil {
			t.Fatalf("StartAffair with lover failed: %v", err)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartAffair, Payload: rawAffOK}); err == nil {
			t.Fatal("expected already-maintaining-affair rejection")
		}

		// AddPolyPartner on already-spouse must reject.
		rawPolySp, _ := MarshalPayload(AddPolyPartnerPayload{TargetID: spouse.ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAddPolyPartner, Payload: rawPolySp}); err == nil {
			t.Fatal("expected AddPolyPartner rejection for existing spouse")
		}

		// ProposeOpenRel custody & underage guards.
		pc.AgeYears = 16
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		rawOpen, _ := MarshalPayload(ProposeOpenRelPayload{TargetID: spouse.ID, TargetMode: modern.RelModeOpen})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdProposeOpenRelationship, Payload: rawOpen}); err == nil {
			t.Fatal("expected age 18+ guard on ProposeOpenRelationship")
		}
		pc.AgeYears = 30
		pc.LegalStatus = modern.LegalStatusIncarcerated
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdProposeOpenRelationship, Payload: rawOpen}); err == nil {
			t.Fatal("expected custody guard on ProposeOpenRelationship")
		}
		pc.LegalStatus = modern.LegalStatusClean
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// Exercise resolveV0122RomanceStoryletChoice across ALL canonical v1.2.2 romance storylets!
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: eng.Components}
		spEdges := ws.Graph.FindBetween(actor.ID, spouse.ID, kernel.RelSpouse)
		if len(spEdges) == 0 {
			t.Fatal("missing spouse edge")
		}
		spRelPtr := ws.Graph.Get(spEdges[0])
		choices := []struct {
			storyID string
			choice  string
		}{
			{modern.StoryletAffairDiscovery, "confess_apologize"},
			{modern.StoryletAffairDiscovery, "negotiate_open_relationship"},
			{modern.StoryletAffairDiscovery, "deny_cover_up"},
			{modern.StoryletAffairDiscovery, "end_marriage_choose_lover"},
			{modern.StoryletCivicAffairScandal, "hold_press_apology"},
			{modern.StoryletCivicAffairScandal, "step_down_publicly"},
			{modern.StoryletCasualPregnancyCrossroads, "propose_family_marriage"},
			{modern.StoryletCasualPregnancyCrossroads, "committed_coparenting"},
			{modern.StoryletPolyJealousyCheckin, "dedicated_quality_time"},
			{modern.StoryletPolyJealousyCheckin, "joint_checkin_reassure"},
			{modern.StoryletRomanceEarlyMarriageFriction, "embrace_counseling"},
			{modern.StoryletRomanceEarlyMarriageFriction, "set_patient_boundaries"},
		}
		for idx, ch := range choices {
			ws.Clock.Tick = kernel.Tick(100 + idx)
			if modern.FindActiveAffairEdge(ws, actor.ID) == nil {
				ws.Graph.Add(kernel.Relation{From: actor.ID, To: lover.ID, Kind: kernel.RelPartner, Strength: 65, Tags: []string{modern.StageExclusive, "rel_mode:affair_secret"}})
			}
			eng.resolveV0122RomanceStoryletChoice(ctx, actor, spouse.ID, spRelPtr, ch.storyID, ch.choice, kernel.PendingInterrupt{
				ID: "intr_aff", StoryletID: ch.storyID, TargetID: spouse.ID,
			})
		}
	})
}
