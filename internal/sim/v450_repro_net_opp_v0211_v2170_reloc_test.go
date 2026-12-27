package sim

import (
	"errors"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450ReproNetworkingOpportunitiesV0211V2170AndRelocate(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45085, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     30,
		StartingCashUSD: 25_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
	nycID := pc.ResidenceCityID

	apply := func(cmdType string, payload any) error {
		var raw []byte
		if payload != nil {
			raw, _ = MarshalPayload(payload)
		}
		return eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
	}
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: eng.Components}

	// --- 1. commands_reproduction_v132.go ---
	pc.BiologicalSex = modern.BioSexMale
	pc.GenderIdentity = modern.GenderMan
	pc.RomanticOrientation = "bisexual"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	exSpouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ex", Alive: true})
	_ = kernel.SetComponent(exSpouse, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 29, ResidenceCityID: nycID, ResidenceCountryID: pc.ResidenceCountryID, BiologicalSex: modern.BioSexFemale,
	})
	exRel := kernel.Relation{From: actor.ID, To: exSpouse.ID, Kind: kernel.RelSpouse, Strength: 50}
	modern.SetRelationStage(&exRel, modern.StageDivorced, ws.Clock.Tick)
	ws.Graph.Add(exRel)
	// Ex-spouse skipped by resolveFamilyPartner.
	_ = apply(CmdFamilyPlan, FamilyPlanPayload{Kind: "toggle_ttc", PartnerID: exSpouse.ID})
	_ = apply(CmdFamilyPlan, FamilyPlanPayload{Kind: "toggle_ttc"})

	// Active female partner: test postpartum/menopause/medical transition guards, prenatal prep tiers, IVF w/ donor egg, adoption storylets.
	wife := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:wife_r", Alive: true})
	_ = kernel.SetComponent(wife, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCityID: nycID, ResidenceCountryID: pc.ResidenceCountryID,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: "bisexual",
		PostpartumCooldownUntilTick: ws.Clock.Tick + 6,
		PregnancyMonthsLeft:         5,
		PregnancyPartnerID:          actor.ID,
	})
	wRel := kernel.Relation{From: actor.ID, To: wife.ID, Kind: kernel.RelSpouse, Strength: 85}
	modern.SetRelationStage(&wRel, modern.StageMarried, ws.Clock.Tick)
	ws.Graph.Add(wRel)

	_ = apply(CmdFamilyPlan, FamilyPlanPayload{Kind: "toggle_ttc", PartnerID: wife.ID}) // postpartum
	_ = apply(CmdFamilyPlan, FamilyPlanPayload{Kind: "start_ivf", PartnerID: wife.ID})  // postpartum
	_ = apply(CmdFamilyPlan, FamilyPlanPayload{Kind: "set_prenatal_prep", PrepTier: modern.PrenatalPrepStandard})
	_ = apply(CmdFamilyPlan, FamilyPlanPayload{Kind: "set_prenatal_prep", PrepTier: modern.PrenatalPrepStandard})      // completed
	_ = apply(CmdFamilyPlan, FamilyPlanPayload{Kind: "set_prenatal_prep", PrepTier: modern.PrenatalPrepComprehensive}) // upgrade
	_ = apply(CmdFamilyPlan, FamilyPlanPayload{Kind: "set_prenatal_prep", PrepTier: modern.PrenatalPrepComprehensive}) // completed

	// Clear pregnancy & postpartum -> test surgical menopause, menopause, then donor egg IVF & surrogacy & adoption.
	wPC, _, _ := kernel.GetComponent[modern.PersonComponent](wife, eng.Components, modern.CompPerson)
	wPC.PostpartumCooldownUntilTick = 0
	wPC.PregnancyMonthsLeft = 0
	wPC.SurgicalMenopause = true
	_ = kernel.SetComponent(wife, eng.Components, modern.CompPerson, wPC)
	_ = apply(CmdFamilyPlan, FamilyPlanPayload{Kind: "start_ivf", PartnerID: wife.ID})
	wPC.SurgicalMenopause = false
	wPC.MenopauseOccurred = true
	_ = kernel.SetComponent(wife, eng.Components, modern.CompPerson, wPC)
	_ = apply(CmdFamilyPlan, FamilyPlanPayload{Kind: "start_ivf", PartnerID: wife.ID})
	wPC.MenopauseOccurred = false
	_ = kernel.SetComponent(wife, eng.Components, modern.CompPerson, wPC)
	_ = apply(CmdFamilyPlan, FamilyPlanPayload{Kind: "start_ivf", PartnerID: wife.ID, UseDonorEgg: true})

	// Reproduction storylets: prenatal screening + adoption match (older bracket + partner + withdraw refund).
	wPC.PregnancyMonthsLeft = 5
	wPC.PregnancyPartnerID = actor.ID
	_ = kernel.SetComponent(wife, eng.Components, modern.CompPerson, wPC)
	eng.resolveV0132ReproductionStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletPrenatalScreening35}, "standard_screening")

	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	soc.ActiveAdoption = &modern.AdoptionState{Bracket: modern.AdoptBracketOlder, PartnerID: wife.ID, CostPaid: 500_000}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, soc)
	eng.resolveV0132ReproductionStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletFamilyAdoptionMatch}, "welcome_child_home")

	soc, _, _ = kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	soc.ActiveAdoption = &modern.AdoptionState{Bracket: modern.AdoptBracketInfant, CostPaid: 500_000, Currency: ""}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, soc)
	eng.resolveV0132ReproductionStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletFamilyAdoptionMatch}, "withdraw_match")

	// --- 2. commands_networking_v130.go ---
	stranger := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:stranger", Alive: true})
	_ = kernel.SetComponent(stranger, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCityID: nycID, ResidenceCountryID: pc.ResidenceCountryID})
	if findAnyLivingOutgoingRel(ws, actor.ID, stranger.ID) != nil {
		t.Fatal("expected nil rel for stranger")
	}
	_ = hasLivingPartnerInState(ws, stranger.ID)

	// SetSocialPriority & SetContactPin guards (including 4th VIP pin cap).
	_ = apply(CmdSetSocialPriority, SetSocialPriorityPayload{Circle: modern.CircleWork, Priority: "bogus"})
	_ = apply(CmdSetContactPin, SetContactPinPayload{TargetID: wife.ID, Pin: "bogus"})
	for i := 0; i < 4; i++ {
		fEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:vip", Alive: true})
		_ = kernel.SetComponent(fEnt, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCityID: nycID, ResidenceCountryID: pc.ResidenceCountryID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: fEnt.ID, Kind: kernel.RelFriend, Strength: 70})
		_ = apply(CmdSetContactPin, SetContactPinPayload{TargetID: fEnt.ID, Pin: modern.PinHigh})
	}
	// NetworkGive, AskRecommendation, RequestIntro, PitchInvestor, EnrollApprenticeship, Rival storylet with nil Meta.
	_ = apply(CmdNetworkGive, NetworkGivePayload{TargetID: wife.ID, Kind: "bogus"})
	_ = apply(CmdNetworkGive, NetworkGivePayload{TargetID: wife.ID, Kind: modern.GiveGiftSupport})
	boss := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:boss", Alive: true})
	_ = kernel.SetComponent(boss, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 45, ResidenceCityID: nycID, ResidenceCountryID: pc.ResidenceCountryID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: boss.ID, Kind: kernel.RelBoss, Strength: 60, Meta: map[string]float64{modern.MetaFavor: 5}})
	_ = apply(CmdAskRecommendation, AskRecommendationPayload{TargetID: boss.ID, Category: "career"})
	_ = apply(CmdRequestIntro, RequestIntroPayload{BrokerID: boss.ID, TargetKind: kernel.RelInvestor})
	_ = apply(CmdRequestIntro, RequestIntroPayload{BrokerID: boss.ID, TargetKind: kernel.RelClient})
	inv := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:inv", Alive: true})
	_ = kernel.SetComponent(inv, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 45, ResidenceCityID: nycID, ResidenceCountryID: pc.ResidenceCountryID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: inv.ID, Kind: kernel.RelInvestor, Strength: 65})
	_ = apply(CmdPitchInvestor, PitchInvestorPayload{InvestorID: inv.ID, SectorID: "tech"})
	_ = apply(CmdEnrollApprenticeship, EnrollApprenticeshipPayload{TradeSpec: "electrician"})

	rival := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:riv", Alive: true})
	_ = kernel.SetComponent(rival, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 32, ResidenceCityID: nycID, ResidenceCountryID: pc.ResidenceCountryID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: rival.ID, Kind: kernel.RelRival, Strength: -30}) // nil Meta
	eng.resolveV0130RivalStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletRivalCreditTheft, TargetID: rival.ID}, "document_to_boss")

	// --- 3. commands_opportunities_exec.go ---
	addAndAcceptOpp := func(o kernel.Opportunity, choiceID string, accomp bool) {
		ws.Opportunities = append(ws.Opportunities, o)
		_ = apply(CmdAcceptOpportunity, OpportunityPayload{OpportunityID: o.ID, ChoiceID: choiceID, AccompanyFamily: accomp})
	}
	addAndAcceptOpp(kernel.Opportunity{ID: "opp_ba_full", Kind: "board_advisory", TargetID: nycID, Resource: cc.Currency, ExpiresAt: ws.Clock.Tick + 6}, "full", false)
	addAndAcceptOpp(kernel.Opportunity{ID: "opp_ba_light", Kind: "board_advisory", TargetID: nycID, Resource: cc.Currency, ExpiresAt: ws.Clock.Tick + 6}, "light", false)
	addAndAcceptOpp(kernel.Opportunity{ID: "opp_fb_light", Kind: "franchise_buyout", TargetID: nycID, Price: 200_000, Resource: cc.Currency, ExpiresAt: ws.Clock.Tick + 6}, "light", false)
	addAndAcceptOpp(kernel.Opportunity{ID: "opp_hh_light", Kind: "headhunter_pitch", TargetID: nycID, Resource: cc.Currency, ExpiresAt: ws.Clock.Tick + 6}, "light", false)
	addAndAcceptOpp(kernel.Opportunity{ID: "opp_cof_light", Kind: "cofounder_pitch", TargetID: boss.ID, Price: 100_000, Resource: cc.Currency, ExpiresAt: ws.Clock.Tick + 6}, "light", false)
	addAndAcceptOpp(kernel.Opportunity{ID: "opp_cof_full", Kind: "cofounder_pitch", TargetID: boss.ID, Price: 100_000, Resource: cc.Currency, ExpiresAt: ws.Clock.Tick + 6}, "full", false)
	addAndAcceptOpp(kernel.Opportunity{ID: "opp_uni_light", Kind: "uni_scholarship", TargetID: nycID, Resource: cc.Currency, ExpiresAt: ws.Clock.Tick + 6}, "light", false)
	addAndAcceptOpp(kernel.Opportunity{ID: "opp_rf_light", Kind: "research_fellowship", TargetID: nycID, Resource: cc.Currency, ExpiresAt: ws.Clock.Tick + 6}, "light", false)
	addAndAcceptOpp(kernel.Opportunity{ID: "opp_bt_light", Kind: "business_trip", TargetID: nycID, Resource: cc.Currency, ExpiresAt: ws.Clock.Tick + 6}, "light", false)
	addAndAcceptOpp(kernel.Opportunity{ID: "opp_ce_light", Kind: "cultural_exchange", TargetID: nycID, Resource: cc.Currency, ExpiresAt: ws.Clock.Tick + 6}, "light", false)
	addAndAcceptOpp(kernel.Opportunity{ID: "opp_dp_full", Kind: "discount_property", TargetID: nycID, Price: 1_000, Resource: cc.Currency, ExpiresAt: ws.Clock.Tick + 6}, "full", false)

	// --- 4. commands_v0211.go (ParentCare, HobbyClub, TrainPet, Storylets, Helpers) ---
	if iso, cid := pickGapYearDestinationISO3(nil, nil, "USA", 0); iso != "" || cid != 0 {
		t.Fatalf("nil pickGapYearDestinationISO3 = (%q, %d)", iso, cid)
	}
	if hasPendingStoryletSim(nil, "") || lowestLivingRelID(nil, 1, kernel.RelSibling) != 0 {
		t.Fatal("nil v0211 helpers failed")
	}
	// Elder parent in different city -> hands_on prereq error.
	var otherCityID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if cid != nycID {
			otherCityID = cid
			break
		}
	}
	elderPar := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:epar", Alive: true})
	_ = kernel.SetComponent(elderPar, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 72, ResidenceCityID: otherCityID, ResidenceCountryID: pc.ResidenceCountryID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: elderPar.ID, Kind: kernel.RelParent, Strength: 75})
	_ = apply(CmdSetParentCare, SetParentCarePayload{Mode: "bogus"})
	_ = apply(CmdSetParentCare, SetParentCarePayload{Mode: modern.ParentCareHandsOn, ParentID: elderPar.ID})

	// AttendHobbyClub with 2 hobbies + TrainPet guards (bird therapy ineligible, low skill show, enter_show win/loss).
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyRobotics, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierCasual, Active: true, Skill: 50},
			{Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCasual, Active: true, Skill: 60},
		},
	})
	_ = apply(CmdAttendHobbyClub, AttendHobbyClubPayload{Discipline: modern.HobbyBasketball})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, modern.HealthComponent{
		Pets: []modern.PetRecord{
			{ID: "bird1", Species: modern.PetSpeciesBird, AgeMonths: 12},
			{ID: "dog1", Species: modern.PetSpeciesDog, AgeMonths: 24, TrainingSkill: 20, TherapyCertified: true},
			{ID: "dog2", Species: modern.PetSpeciesDog, AgeMonths: 24, TrainingSkill: 55},
		},
	})
	_ = apply(CmdTrainPet, TrainPetPayload{PetID: "missing", Mode: "basic"})
	_ = apply(CmdTrainPet, TrainPetPayload{PetID: "bird1", Mode: "therapy_cert"})
	_ = apply(CmdTrainPet, TrainPetPayload{PetID: "dog1", Mode: "therapy_cert"})
	_ = apply(CmdTrainPet, TrainPetPayload{PetID: "dog1", Mode: "enter_show"})
	for tick := kernel.Tick(1); tick <= 12; tick++ {
		ws.Clock.Tick = tick
		_ = apply(CmdTrainPet, TrainPetPayload{PetID: "dog2", Mode: "enter_show"})
	}
	// v0211 storylets: milestone birthday (Amount=0), sibling dispute litigate_probate, gap year working_holiday_year with active lease.
	sib := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:sib", Alive: true})
	_ = kernel.SetComponent(sib, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 31, ResidenceCityID: nycID, ResidenceCountryID: pc.ResidenceCountryID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: sib.ID, Kind: kernel.RelSibling, Strength: 40})
	eng.resolveV0211StoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletMilestoneBirthday, Amount: 0}, "celebrate")
	for tick := kernel.Tick(20); tick <= 32; tick++ {
		ws.Clock.Tick = tick
		eng.resolveV0211StoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletEstateSiblingDispute, TargetID: sib.ID}, "litigate_probate")
	}
	leaseGY := ws.Contracts.Add(kernel.Contract{Kind: "rent", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 100_000, Active: true})
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.PrimaryLeaseContractID = leaseGY.ID
	pc.LeaseLockUntilTick = ws.Clock.Tick + 12
	pc.LanguageFluencies = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	eng.resolveV0211StoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletGapYearCrossroads}, "working_holiday_year")

	// --- 5. commands_v2170.go (ExamRetake, SchoolOption, SemesterExchange, GapYear, CivilService, MilitaryAcademy) ---
	_ = apply(CmdEnterExamRetakeYear, EnterExamRetakeYearPayload{})
	_ = apply(CmdSetSchoolOption, SetSchoolOptionPayload{Action: "entry_timing", ChildID: stranger.ID})
	_ = apply(CmdSetSchoolOption, SetSchoolOptionPayload{Action: "entry_timing", Kind: "bogus"})
	_ = apply(CmdSetSchoolOption, SetSchoolOptionPayload{Action: "futoko_recovery", Kind: ""})
	_ = apply(CmdSetSchoolOption, SetSchoolOptionPayload{Action: "club_tournament"})
	_ = apply(CmdApplySemesterExchange, ApplySemesterExchangePayload{TargetISO3: "DEU", Months: 6})
	_ = apply(CmdStartGapYear, StartGapYearPayload{TargetISO3: "DEU"})
	actor.Tags = nil
	for tick := kernel.Tick(40); tick <= 50; tick++ {
		ws.Clock.Tick = tick
		pcTmp, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcTmp.CommandCooldowns = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcTmp)
		_ = apply(CmdTakeCivilServiceExam, TakeCivilServiceExamPayload{})
	}
	_ = apply(CmdApplyMilitaryAcademy, ApplyMilitaryAcademyPayload{Branch: "aviator"})

	// --- 6. commands_relocate.go (invalid PartnerPlan, vehicle cost, JobSearch refresh, move_together domestic w/ partner onsite job sever + child, split_up on RelPartner, clearOtherPrimaryResidences) ---
	if err := apply(CmdRelocate, RelocatePayload{TargetCityID: otherCityID, PartnerPlan: "invalid_plan"}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("invalid PartnerPlan expected ErrInvalidCommand, got %v", err)
	}
	// Promote a 2nd USA city so we can do a clean domestic relocate with move_together + partner onsite job!
	var domCityID kernel.EntityID
	if poolEnt := eng.findSimLODPool(); poolEnt != nil {
		if lod, okL, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, eng.Components, modern.CompSimLOD); okL {
			for _, ci := range lod.Cities {
				if ci.CountryISO3 == "USA" && ci.ID != "modern:city:nyc" {
					_, cID, pErr := eng.PromoteCityToActive(ci.ID)
					if pErr == nil && cID != 0 {
						domCityID = cID
						break
					}
				}
			}
		}
	}
	if domCityID != 0 {
		// Give partner an onsite job + actor owns a vehicle + active job search + existing primary home in domCityID.
		var firmID kernel.EntityID
		for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
			if fEnt := ws.Entities.Get(fid); fEnt != nil && fEnt.Alive {
				firmID = fid
				break
			}
		}
		if firmID != 0 {
			_ = kernel.SetComponent(wife, eng.Components, modern.CompCareer, modern.CareerComponent{
				EmployerID: firmID, CareerDefID: "junior_developer", SectorID: "tech", RemoteTier: modern.RemoteOnsite,
				MonthlySalary: 500_000, Currency: cc.Currency,
			})
			ws.Graph.Add(kernel.Relation{From: wife.ID, To: firmID, Kind: kernel.RelEmployedBy})
		}
		veh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "used_economy_car", Alive: true})
		_ = kernel.SetComponent(veh, eng.Components, modern.CompItem, modern.ItemComponent{DefID: "used_economy_car", Slot: "vehicle"})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: veh.ID, Kind: kernel.RelOwns})

		homeDest := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:dest", Alive: true})
		_ = kernel.SetComponent(homeDest, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: domCityID, Currency: cc.Currency, PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierFamily, IsPrimary: true,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: homeDest.ID, Kind: kernel.RelOwns})

		pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.JobSearchActive = true
		pc.LegalStatus = modern.LegalStatusClean
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		_ = apply(CmdRelocate, RelocatePayload{TargetCityID: domCityID, PartnerPlan: "move_together", AccompanyFamily: false})

		// Move back to NYC with PartnerPlan: "split_up" on an unmarried RelPartner.
		clearOtherPrimaryResidences(ws, eng.Components, actor.ID, 0, domCityID)
		_ = apply(CmdRelocate, RelocatePayload{TargetCityID: nycID, PartnerPlan: "split_up"})
	}
}
