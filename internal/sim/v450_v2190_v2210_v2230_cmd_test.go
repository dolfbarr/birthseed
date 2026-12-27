package sim

import (
	"errors"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450CommandsV2190V2210AndV2230(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45061, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 30_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	apply := func(cmdType string, payload any) error {
		var raw []byte
		if payload != nil {
			raw, _ = MarshalPayload(payload)
		}
		return eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
	}
	ctx := &kernel.TickContext{State: ws}

	// --- 1. commands_v2190.go (Clinical, Cancer Screening, Routine Habits, Accommodations, Special Needs, Appeals, Deportation, Irregular Crossing, Regularization, Blood) ---
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.RoutineHabits = &modern.RoutineHealthHabits{SleepQuality: 80, DietQuality: 95, DentalNeglectMonths: 6}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

	_ = apply(CmdVisitClinicWorkup, VisitClinicWorkupPayload{Mode: "dental_checkup"})
	_ = apply(CmdVisitClinicWorkup, VisitClinicWorkupPayload{Mode: "glasses"})
	_ = apply(CmdVisitClinicWorkup, VisitClinicWorkupPayload{Mode: "glasses"}) // already corrected
	_ = apply(CmdVisitClinicWorkup, VisitClinicWorkupPayload{Mode: "lasik"})
	_ = apply(CmdVisitClinicWorkup, VisitClinicWorkupPayload{Mode: "lasik"}) // already lasik

	// Lower DietQuality from 95 -> 25 to hit negative food cost delta branch.
	_ = apply(CmdUpdateRoutineHabits, UpdateRoutineHabitsPayload{SleepQuality: 70, DietQuality: 25})
	_ = apply(CmdSetOrganDonorStatus, SetOrganDonorStatusPayload{Status: "opt_in"})
	_ = apply(CmdElectPalliativeCare, ElectPalliativeCarePayload{ElectHospice: true, AdvanceDirectiveDNR: true})
	_ = apply(CmdDonateBlood, DonateBloodPayload{})

	// Cancer screening sweep to trigger early cancer detection (< 0.025).
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 55
	pc.BiologicalSex = modern.BioSexMale
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = apply(CmdCancerScreening, CancerScreeningPayload{Program: "mammography"}) // ineligible for male
	for tick := kernel.Tick(1); tick <= 80; tick++ {
		ws.Clock.Tick = tick
		hcTmp, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		hcTmp.Oncology = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hcTmp)
		pcTmp, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcTmp.CommandCooldowns = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcTmp)
		_ = apply(CmdCancerScreening, CancerScreeningPayload{Program: "psa"})
	}

	// RequestAccommodation (ADHD, Dyslexia, youth IEP) + ManageSpecialNeedsCare.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 16
	pc.Disability = &modern.DisabilityProfile{ADHD: true, Dyslexia: true, HikikomoriActive: true, HikikomoriReentryStage: 2}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = apply(CmdRequestAccommodation, RequestAccommodationPayload{Mode: "late_diagnosis"})
	_ = apply(CmdRequestAccommodation, RequestAccommodationPayload{Mode: "workplace_iep"})
	_ = apply(CmdManageSpecialNeedsCare, ManageSpecialNeedsCarePayload{Plan: "bogus"})
	_ = apply(CmdManageSpecialNeedsCare, ManageSpecialNeedsCarePayload{HikikomoriReentry: true})

	// Wrongful conviction appeal (incarcerated exoneration win & denied sweep).
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 30
	pc.LegalStatus = modern.LegalStatusIncarcerated
	pc.IncarceratedUntilTick = ws.Clock.Tick + 60
	pc.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineWorkshop}
	pc.CriminalRecord = []modern.ConvictionRecord{{ID: "wc1", OffenseID: "fraud", Class: "felony_white_collar", ConvictedTick: 1}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	for tick := kernel.Tick(81); tick <= 95; tick++ {
		ws.Clock.Tick = tick
		pcTmp, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcTmp.LegalStatus = modern.LegalStatusIncarcerated
		pcTmp.CommandCooldowns = nil
		pcTmp.CriminalRecord = []modern.ConvictionRecord{{ID: "wc1", OffenseID: "fraud", Class: "felony_white_collar", ConvictedTick: 1}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcTmp)
		_ = apply(CmdAppealWrongfulConviction, AppealWrongfulConvictionPayload{ConvictionID: "wc1"})
	}

	// Deportation appeal + executeDeportationRemoval + irregular crossing (with active lease) + regularization.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LegalStatus = modern.LegalStatusClean
	pc.PrisonState = nil
	pc.DeportationPendingISO3 = "DEU"
	pc.ResidencyMonths = 72
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	for tick := kernel.Tick(96); tick <= 105; tick++ {
		ws.Clock.Tick = tick
		pcTmp, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcTmp.DeportationPendingISO3 = "DEU"
		pcTmp.CommandCooldowns = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcTmp)
		_ = apply(CmdAppealDeportation, AppealDeportationPayload{})
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.BirthCityID = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	eng.executeDeportationRemoval(ws, actor, &pc)

	leaseC := ws.Contracts.Add(kernel.Contract{Kind: "rent", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 100_000, Active: true})
	pc.PrimaryLeaseContractID = leaseC.ID
	pc.IrregularOverstayISO3 = "DEU"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = apply(CmdAttemptIrregularCrossing, AttemptIrregularCrossingPayload{TargetISO3: "DEU"})
	for tick := kernel.Tick(106); tick <= 120; tick++ {
		ws.Clock.Tick = tick
		pcTmp, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcTmp.IrregularOverstayISO3 = "DEU"
		pcTmp.CommandCooldowns = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcTmp)
		_ = apply(CmdApplyRegularization, ApplyRegularizationPayload{})
	}
	_ = apply(CmdAttemptDefection, AttemptDefectionPayload{UseBroker: true})

	// Programmatic interrupts v2190 (Hikikomori outreach stage 2->3, deportation notice, acute MI).
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Disability = &modern.DisabilityProfile{HikikomoriActive: true, HikikomoriReentryStage: 2}
	pc.DeportationPendingISO3 = "DEU"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	eng.resolveV2190ProgrammaticInterrupt(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletHikikomoriOutreach}, "community_outreach")
	eng.resolveV2190ProgrammaticInterrupt(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletDeportationOrderNotice}, "appeal_hardship")

	// --- 2. commands_v2210.go (Idol, Symphony, Pro Draft, Sports Contract, Olympics/Paralympics, Board Games, Favorite Club) ---
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 21
	pc.LegalStatus = modern.LegalStatusClean
	pc.CommandCooldowns = nil
	pc.IdolCareer = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = apply(CmdAuditionIdol, AuditionIdolPayload{AgencyTier: ""})
	// Force Idol state through all IdolLifecycleAction guards & execute paths.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.IdolCareer = &modern.IdolCareerState{Active: true, Stage: modern.IdolStageTrainee, TraineeMonths: 6, VocalSkill: 65, DanceSkill: 65}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = apply(CmdIdolLifecycleAction, IdolLifecycleActionPayload{Mode: "bogus"})
	_ = apply(CmdIdolLifecycleAction, IdolLifecycleActionPayload{Mode: "comeback_tour"}) // trainee prereq
	_ = apply(CmdIdolLifecycleAction, IdolLifecycleActionPayload{Mode: "renew_contract"})
	_ = apply(CmdIdolLifecycleAction, IdolLifecycleActionPayload{Mode: "solo_pivot"})
	_ = apply(CmdIdolLifecycleAction, IdolLifecycleActionPayload{Mode: ""}) // debut_eval
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.IdolCareer != nil {
		pc.IdolCareer.Stage = modern.IdolStageGroupActive
		pc.IdolCareer.ComebacksCount = 2
		pc.IdolCareer.FanclubSize = 50_000
		pc.IdolCareer.ContractMonthsLeft = 6
		pc.IdolCareer.LastActionTick = 0
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	}
	_ = apply(CmdIdolLifecycleAction, IdolLifecycleActionPayload{Mode: "comeback_tour"})
	_ = apply(CmdIdolLifecycleAction, IdolLifecycleActionPayload{Mode: "renew_contract"})
	_ = apply(CmdIdolLifecycleAction, IdolLifecycleActionPayload{Mode: "solo_pivot"})
	_ = apply(CmdIdolLifecycleAction, IdolLifecycleActionPayload{Mode: "disband_transition", PostIdolTrack: "bogus"})
	_ = apply(CmdIdolLifecycleAction, IdolLifecycleActionPayload{Mode: "disband_transition", PostIdolTrack: modern.IdolPostProducing})

	// Symphony, Pro Draft, Negotiate Sports Contract (rank<=10, transfer, legend), Olympics & Paralympics, Board Tournaments, Favorite Club.
	_ = apply(CmdAuditionSymphony, AuditionSymphonyPayload{Instrument: "violin"})
	_ = apply(CmdEnterProDraft, EnterProDraftPayload{LeagueID: "nba"})
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.SportsProfile == nil {
		pc.SportsProfile = &modern.SportsCareerState{}
	}
	pc.SportsProfile.Active = true
	pc.SportsProfile.ProTeamLeagueID = "nba"
	pc.SportsProfile.DivisionRank = 5
	pc.SportsProfile.PlayoffRuns = 3
	pc.SportsProfile.Wins = 10
	pc.SportsProfile.FranchiseLegend = false
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = apply(CmdNegotiateSportsContract, NegotiateSportsContractPayload{Mode: "transfer"})
	_ = apply(CmdCompeteOlympics, CompeteOlympicsPayload{DisciplineID: "not_olympic"})
	for tick := kernel.Tick(125); tick <= 140; tick++ {
		ws.Clock.Tick = tick
		pcO, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcO.CommandCooldowns = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcO)
		_ = apply(CmdCompeteOlympics, CompeteOlympicsPayload{DisciplineID: "athletics_track", Paralympic: true})
	}
	_ = apply(CmdCompeteBoardTournament, CompeteBoardTournamentPayload{Game: "bogus", Tier: "local"})
	_ = apply(CmdCompeteBoardTournament, CompeteBoardTournamentPayload{Game: "chess", Tier: "bogus"})
	_ = apply(CmdCompeteBoardTournament, CompeteBoardTournamentPayload{Game: "chess", Tier: "local"})
	_ = apply(CmdCompeteBoardTournament, CompeteBoardTournamentPayload{Game: "go_baduk", Tier: "local"})
	bFalse := false
	_ = apply(CmdAdoptFavoriteClub, AdoptFavoriteClubPayload{Sport: "football", InheritedFromFamily: true, SeasonTicket: &bFalse})
	_ = apply(CmdAttendClubMatch, AttendClubMatchPayload{WithFriends: true, MatchKind: ""})

	// --- 3. commands_v2230.go (Whims, Fears, Custom Goals, Life Vows + Interrupt, Life Rhythm, Rituals, Passion Projects, Renovate Room, Decor, Collections, Homestead, Alt Dwelling) ---
	_ = apply(CmdDismissWhim, DismissWhimPayload{WhimID: "missing"})
	_ = apply(CmdConfrontFear, ConfrontFearPayload{WhimID: "missing"})
	_ = apply(CmdAddCustomGoal, AddCustomGoalPayload{Title: "", MetricKind: "net_worth", TargetValue: 1_000_000, DeadlineMonths: 999})

	vowIDs := modern.AllLifeVowIDs()
	if len(vowIDs) > 0 {
		_ = apply(CmdTakeLifeVow, TakeLifeVowPayload{VowID: vowIDs[0]})
		_ = apply(CmdTakeLifeVow, TakeLifeVowPayload{VowID: vowIDs[0]}) // duplicate
		// resolveV2230VowCrossroadsInterrupt (empty vowID, make_amends, renounce).
		eng.resolveV2230VowCrossroadsInterrupt(ctx, "v2230_vow_crossroads:", "make_amends")
		eng.resolveV2230VowCrossroadsInterrupt(ctx, "v2230_vow_crossroads:"+vowIDs[0], "make_amends")
		eng.resolveV2230VowCrossroadsInterrupt(ctx, "v2230_vow_crossroads:"+vowIDs[0], "renounce")
	}
	_ = apply(CmdResolveVowCrossroads, ResolveVowCrossroadsPayload{VowID: "missing_vow", Resolution: "renounce"})

	_ = apply(CmdSetLifeRhythm, SetLifeRhythmPayload{PresetFocus: string(kernel.FocusGrindCareer)})
	_ = apply(CmdSetLifeRhythm, SetLifeRhythmPayload{ResetLegacy: true})
	_ = apply(CmdToggleRitual, ToggleRitualPayload{RitualID: "bogus_ritual"})
	if eng.Bundle != nil {
		if rits := eng.Bundle.RitualList(); len(rits) > 0 {
			_ = apply(CmdToggleRitual, ToggleRitualPayload{RitualID: rits[0].ID})
		}
	}

	// Passion projects (start 2, duplicate guard, invalid co-builder, advance 2nd).
	_ = apply(CmdStartPassionProject, StartPassionProjectPayload{Kind: "novel", Title: "Book 1", CoBuilderID: actor.ID})
	_ = apply(CmdStartPassionProject, StartPassionProjectPayload{Kind: "novel", Title: "Book 1"})
	_ = apply(CmdStartPassionProject, StartPassionProjectPayload{Kind: "novel", Title: "Dup Book"})
	_ = apply(CmdStartPassionProject, StartPassionProjectPayload{Kind: "indie_game", Title: "Game 1"})
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pc.PassionProjects) >= 2 {
		_ = apply(CmdAdvancePassionProject, AdvancePassionProjectPayload{ProjectID: pc.PassionProjects[1].ID, Inscription: "For posterity"})
	}
	_ = apply(CmdAdvancePassionProject, AdvancePassionProjectPayload{ProjectID: "missing_proj"})

	// Property room renovation, decor, homestead.
	propH := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:house2230", Alive: true})
	_ = kernel.SetComponent(propH, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassResidential,
		PropertyTier: modern.TierSuburban, PurchasePrice: 30_000_000, CurrentValue: 35_000_000, Condition: 95, IsPrimary: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: propH.ID, Kind: kernel.RelOwns})
	_ = apply(CmdRenovatePropertyRoom, RenovatePropertyRoomPayload{PropertyID: 999999, RoomKind: "home_library"})
	_ = apply(CmdRenovatePropertyRoom, RenovatePropertyRoomPayload{PropertyID: propH.ID, RoomKind: "home_library"})
	_ = apply(CmdRenovatePropertyRoom, RenovatePropertyRoomPayload{PropertyID: propH.ID, RoomKind: "home_library"}) // duplicate
	_ = apply(CmdSetPropertyDecor, SetPropertyDecorPayload{PropertyID: 999999, DecorStyle: "minimalist"})
	_ = apply(CmdSetPropertyDecor, SetPropertyDecorPayload{PropertyID: propH.ID, DecorStyle: "minimalist"})
	_ = apply(CmdEstablishHomestead, EstablishHomesteadPayload{PropertyID: propH.ID, Kind: "garden_apiary"})
	_ = apply(CmdTendHomestead, TendHomesteadPayload{})

	// Collections: acquire piece (bad piece, valid), loan incomplete -> prereq.
	if err := apply(CmdAcquireCollectionPiece, AcquireCollectionPiecePayload{CollectionID: "bogus", PieceID: "bogus"}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bogus piece expected ErrInvalidCommand, got %v", err)
	}
	_ = apply(CmdLoanCollectionToMuseum, LoanCollectionToMuseumPayload{CollectionID: "fine_watches"})

	// Switch alternative dwelling with active lease & high LeaseDepositHeld (> costLocal -> triggers positive refund & signedMoneyDeltaStr > 0!).
	leaseAlt := ws.Contracts.Add(kernel.Contract{Kind: "rent", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 100_000, Active: true})
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.PrimaryLeaseContractID = leaseAlt.ID
	pc.LeaseDepositHeld = 50_000_000
	pc.LeaseLockUntilTick = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = apply(CmdSwitchAlternativeDwelling, SwitchAlternativeDwellingPayload{Mode: "camper_van", Name: "Nomad Van"})
}
