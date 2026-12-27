package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave2BQueriesCashflowVitalsEduMigrationPlanners(t *testing.T) {
	t.Parallel()

	t.Run("cashflow_vitals_character_active_processes_and_people_actions", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45530, 38, 12_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		actor.BaseStats["core:stat:health"] = 35
		actor.BaseStats["core:stat:stress"] = 88
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Seed rich Cashflow + Vitals + Character + ActiveProcesses state!
		pc.ReligionID = "christian_catholic"
		pc.Religiosity = string(modern.ReligiosityObservant)
		pc.WelfareProgram = "child_benefit"
		pc.LifestyleTier = modern.LifestyleLuxury
		alloc := [6]uint8{4, 16, 6, 6, 4, 4}
		pc.RoutineAlloc = &alloc
		pc.ChildhoodDreamTrack = "tech"
		pc.SocialStratum = "professional"
		pc.MagnetSchool = "stem_academy"
		pc.LegalTraining = &modern.LegalTrainingProgress{CountryISO3: cc.ISO3, RequiredMonths: 12, CompletedMonths: 12, Completed: true}
		pc.Conscription = modern.ConscriptionState{Status: modern.ConscriptionStatusActive, CountryISO3: cc.ISO3}
		pc.ParentalLeaveUntilTick = ws.Clock.Tick + 3
		pc.USPriorityDateTick = 1
		pc.RetirementPursuit = modern.RetPursuitWellness
		pc.ActiveAfterglows = []modern.ActiveAfterglow{{ID: "test_glow", CurrentOffset: -2.0, HalfLifeMonths: 2, ExpiresAt: ws.Clock.Tick + 6}}
		pc.ActiveVisas = []modern.VisaRecord{{CountryISO3: "FRA", Kind: modern.VisaSkilledWork, ExpiresAtTick: ws.Clock.Tick + 24}}
		pc.Disability = &modern.DisabilityProfile{MobilityGMFCS: 2}
		pc.IdolCareer = &modern.IdolCareerState{Active: true, Stage: modern.IdolStageSoloActive}
		pc.Symphony = &modern.SymphonyCareerState{Active: true, Instrument: "violin"}
		pc.CivicOffice = &modern.CivicOfficeState{
			CountryID: pc.ResidenceCountryID, CountryISO3: cc.ISO3, Rung: 3, ApprovalRating: 66,
			CampaignRivalIDs: []kernel.EntityID{},
		}
		pc.SelfBuild = &modern.SelfBuildProject{CityID: pc.ResidenceCityID, Stage: 2}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
			Hobbies: []modern.HobbyRecord{
				{Discipline: modern.HobbyHikingOutdoors, Active: true, Skill: 50},
				{Discipline: modern.HobbyGardening, Active: true, Skill: 40},
			},
		})

		// COPD + cardiac rehab + smoking habit + sabbatical on HealthComponent.
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		hc.Chronics = append(hc.Chronics, modern.ChronicCondition{Kind: "copd", Stage: "uncontrolled"})
		hc.Habits = modern.UpsertHabit(hc.Habits, modern.HabitTrackState{Kind: modern.HabitSmoking, Stage: modern.HabitStageDependent, ExposureMonths: 24})
		hc.CardiacRehab = &modern.CardiacRehabState{EventsCount: 1, Active: true}
		hc.SabbaticalUntilTick = ws.Clock.Tick + 6
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

		// Contracts: primary rent, secondary rent, statutory tax, royalty in EUR, other active income.
		primLease := ws.Contracts.Add(kernel.Contract{
			Kind: "rent", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 250_000, Active: true,
		})
		ws.Contracts.Add(kernel.Contract{
			Kind: "rent", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 80_000, Active: true,
		})
		ws.Contracts.Add(kernel.Contract{
			Kind: "tax", Payer: actor.ID, Payee: cc.TreasuryID, Resource: cc.Currency, Amount: 50_000, Active: true,
		})
		ws.Contracts.Add(kernel.Contract{
			Kind: "royalty", Payer: cc.HouseholdPoolID, Payee: actor.ID, Resource: "eur", Amount: 120_000, Active: true,
		})
		ws.Contracts.Add(kernel.Contract{
			Kind: "stipend", Payer: cc.HouseholdPoolID, Payee: actor.ID, Resource: cc.Currency, Amount: 40_000, Active: true,
		})
		pc.PrimaryLeaseContractID = primLease.ID
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// Legacy Meta["qty"] equity holding + sovereign bond + owned business + owned item!
		if markets := ws.Entities.ByKind(kernel.KindMarket); len(markets) > 0 {
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: markets[0], Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 10}})
		}
		bond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:bond:cf_test", Alive: true})
		_ = kernel.SetComponent(bond, eng.Components, modern.CompBond, modern.BondHoldingComponent{
			CountryID: pc.ResidenceCountryID, Currency: cc.Currency, Principal: 500_000_00, CouponRate: 0.04, MaturityTick: ws.Clock.Tick + 60,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: bond.ID, Kind: kernel.RelOwns})

		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:cf_biz", Alive: true})
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

		// Career with COLA cooldown!
		for cID := range eng.Bundle.Careers {
			_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
				CareerDefID: cID, MonthlySalary: 800_000, LastCOLANegotiateTick: ws.Clock.Tick,
			})
			break
		}

		// Run Cashflow across all horizons + Vitals + Character (EN & RU) + ActiveProcesses!
		ws.Clock.Tick = 12
		for _, h := range []string{modern.HorizonMonth, modern.HorizonYear, "quarter", "unknown_horizon"} {
			cf := eng.QueryCashflowForHorizon("en", h)
			if cf.Currency == "" {
				t.Fatalf("empty currency on cashflow horizon %s", h)
			}
		}
		_ = eng.QueryCashflowForHorizon("ru", modern.HorizonMonth)
		vitEN := eng.QueryVitalStatus("en")
		if vitEN.HealthEffective <= 0 {
			t.Fatal("expected positive vitals health")
		}
		_ = eng.QueryVitalStatus("ru")
		_ = eng.QueryCharacter("en")
		_ = eng.QueryCharacter("ru")
		_ = eng.QueryActiveProcesses("en")

		// Check all retirement pursuits & activity modes in Vitals!
		for _, rp := range []string{modern.RetPursuitBoard, modern.RetPursuitMentoring, modern.RetPursuitVolunteer, modern.RetPursuitMemoir, modern.RetPursuitWellness} {
			pc.RetirementPursuit = rp
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
			_ = eng.QueryVitalStatus("en")
		}

		// PeopleActions with NO social contacts -> triggers OverrideBlocked on spend/gift/intro!
		for _, kind := range []string{kernel.RelFriend, kernel.RelPartner, kernel.RelChild, kernel.RelParent} {
			for _, ed := range ws.Graph.Outgoing(actor.ID, kind) {
				ws.Graph.Remove(ed.ID)
			}
		}
		_ = eng.QueryActionsHub("en", ActionHubContext{})
		_ = eng.QueryActionsHub("ru", ActionHubContext{})

		// Add engaged partner, child, aging parent, active dating boost -> covers marry/prenup/boost-cancel/childcare/parentcare!
		partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:pa_p", Alive: true})
		_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 34, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Strength: 0.95, Tags: []string{modern.StageEngaged}, Symmetric: true})

		child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:pa_c", Alive: true})
		_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 4, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild})
		ws.Graph.Add(kernel.Relation{From: child.ID, To: actor.ID, Kind: kernel.RelParent})

		elder := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:pa_e", Alive: true})
		_ = kernel.SetComponent(elder, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 80, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: elder.ID, Kind: kernel.RelParent})
		ws.Graph.Add(kernel.Relation{From: elder.ID, To: actor.ID, Kind: kernel.RelChild})

		// Peer + deceased memorial contact so wire_v270 contacts view covers peer & memorial branches!
		peerC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:pa_peer", Alive: true})
		_ = kernel.SetComponent(peerC, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 38, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID, IsPeer: true,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: peerC.ID, Kind: kernel.RelFriend, Strength: 0.6, Symmetric: true})
		deadC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:pa_dead", Alive: false})
		_ = kernel.SetComponent(deadC, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 70, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadC.ID, Kind: kernel.RelFriend, Strength: 0.7, Symmetric: true})

		sp, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		sp.DatingProfile.Active = true
		sp.DatingProfile.BoostActive = true
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, sp)

		for _, ccTier := range []string{modern.ChildCareFamily, modern.ChildCareDaycare, modern.ChildCareNanny} {
			pc.ChildCareTier = ccTier
			pc.ParentCareMode = modern.ParentCareInHomeAide
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
			_ = eng.QueryActionsHub("en", ActionHubContext{})
			_ = eng.QueryActionsHub("ru", ActionHubContext{})
		}

		// WireOverview + WireVitalStatus + WireQueryGenericView across v2.70 rich views!
		for i := 0; i < 65; i++ {
			ws.AppendChronicle(kernel.ChronicleEntry{
				Tick: kernel.Tick(i), Category: "macro", WorldNews: true, Text: kernel.NewTextRef("modern.news.macro", nil),
			})
		}
		_ = eng.WireOverview("en", "tl-1")
		_ = eng.WireOverview("ru", "tl-1")
		_ = eng.WireVitalStatus("en")
		_ = eng.WireVitalStatus("ru")
		_ = eng.WireWorldCountries("en")
		for _, view := range []string{"tax_breakdown", "dynasty", "career", "contacts", "credentials", "world_news", "civic", "assets", "family_office", "vitals", "cashflow", "education", "migration"} {
			_, _ = eng.WireQueryGenericView("en", view, nil)
			_, _ = eng.WireQueryGenericView("ru", view, nil)
		}
	})

	t.Run("education_migration_and_planners_all_regimes", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45531, 24, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.SecondaryTrack = "stem"
		pc.ScholarshipVoucherPct = 0.50
		pc.Conscription = modern.ConscriptionState{Status: modern.ConscriptionStatusActive, CountryISO3: "USA"}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// Education & Migration queries in EN and RU across multiple active countries (different tuition models)!
		_ = eng.QueryEducationCatalog("en")
		_ = eng.QueryEducationCatalog("ru")
		_ = eng.QueryStudyAbroadDestinations("en")
		_ = eng.QueryStudyAbroadDestinations("ru")
		_ = eng.QueryDomesticUniOptions("en", "bachelor", "cs_ict", "economics_finance")
		_ = eng.QueryDomesticUniOptions("ru", "bachelor", "cs_ict", "economics_finance")
		_ = eng.QueryParentTuitionSupport("en", "bachelor", 5_000_000)
		for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
			ce := ws.Entities.Get(cid)
			if ce == nil {
				continue
			}
			cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ce, eng.Components, modern.CompCountry)
			if !ok {
				continue
			}
			for _, cityID := range ws.Entities.ByKind(kernel.KindCity) {
				cityEnt := ws.Entities.Get(cityID)
				city, okC, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity)
				if okC && city.CountryID == cid {
					pc.ResidenceCountryID = cid
					pc.ResidenceCityID = cityID
					_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
					_ = eng.QueryEducationCatalog("en")
					_ = eng.QueryEducationCatalog("ru")
					_ = eng.QueryUniOptionsForCountry("ru", cc.ISO3, "bachelor", "cs_ict", "")
					_ = eng.QueryMobilityOverview("en", "DEU")
					_ = eng.QueryMobilityOverview("ru", "HRV")
					break
				}
			}
		}

		// Planners: VisaMatrix, CityComparison, TaxFIRESimulation across multiple global cities (ARE 0% PIT, SGP Territorial, NLD/ITA/HRV expat)!
		_ = eng.QueryVisaMatrix("en", VisaMatrixFilter{})
		_ = eng.QueryVisaMatrix("ru", VisaMatrixFilter{Region: "europe"})
		var cityIDs []string
		for _, row := range eng.QueryLaunchSandboxCities("en", "", 80) {
			if row.CountryISO3 == "ARE" || row.CountryISO3 == "SGP" || row.CountryISO3 == "NLD" || row.CountryISO3 == "HRV" || row.CountryISO3 == "ITA" || row.CountryISO3 == "USA" {
				cityIDs = append(cityIDs, row.CityID)
				if len(cityIDs) >= 6 {
					break
				}
			}
		}
		if len(cityIDs) > 0 {
			_ = eng.QueryCityComparison("en", cityIDs)
			_ = eng.QueryTaxFIRESimulation("en", TaxFIRESimParams{
				TargetAnnualSpendUSD: 0, // tests default 600_000 floor!
				SafeWithdrawalPct:    4.0,
				IncludeStatePension:  true,
				AssumeExpatRegime:    true,
				CompareISO3s:         []string{"ARE", "SGP"},
			})
		}

		// Empty-state engine guards on Education, Migration, Planners.
		emptyEng := &Engine{}
		_ = emptyEng.QueryEducationCatalog("en")
		_ = emptyEng.QueryStudyAbroadDestinations("en")
		_ = emptyEng.QueryDomesticUniOptions("en", "bachelor", "cs_ict", "")
		_ = emptyEng.QueryParentTuitionSupport("en", "bachelor", 100_000)
		_ = emptyEng.QueryMobilityOverview("en", "DEU")
		_ = emptyEng.QueryVisaMatrix("en", VisaMatrixFilter{})
		_ = emptyEng.QueryCityComparison("en", cityIDs)
		_ = emptyEng.QueryTaxFIRESimulation("en", TaxFIRESimParams{})
	})

	t.Run("autopilot_guardrails_pauses_and_proactive_surfaces", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45532, 30, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Enable autopilot with all milestone guardrails enabled!
		apOn := true
		ms := modern.MilestoneGuardrails{
			MarriageOrProposal:      true,
			ChildBirthOrAdoption:    true,
			LayoffOrTermination:     true,
			InternationalRelocation: true,
			ChronicIllnessOrCrisis:  true,
		}
		rawOn, _ := MarshalPayload(ToggleAutopilotPayload{
			Enabled:    &apOn,
			Preset:     modern.AutopilotPresetBalanced,
			Milestones: &ms,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleAutopilot, Payload: rawOn}); err != nil {
			t.Fatalf("ToggleAutopilot failed: %v", err)
		}

		// Test checkPostTickMilestones: child born, layoff, arrears crisis!
		pre := eng.captureMilestoneSnap()
		child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ap_c", Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild})
		if paused, key := eng.checkPostTickMilestones(pre); !paused || key != "modern.autopilot.pause.child" {
			t.Fatalf("expected child milestone pause, got paused=%v key=%q", paused, key)
		}

		// Reset pause & test arrears crisis (requires cashUSD == 0 && hasArrears)!
		pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcNow.Autopilot.PausedReasonKey = ""
		pcNow.Autopilot.LastMilestoneTicks = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
		pre2 := eng.captureMilestoneSnap()
		if b := ws.Ledger.Balance(actor.ID, cc.Currency); b > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, b, "test:drain_crisis", false)
		}
		ws.Contracts.Add(kernel.Contract{
			Kind: "rent", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 100_000, ArrearsAmount: 50_000, Active: true,
		})
		if paused, key := eng.checkPostTickMilestones(pre2); !paused || key != "modern.autopilot.pause.crisis" {
			t.Fatalf("expected crisis milestone pause, got paused=%v key=%q", paused, key)
		}
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 2_000_000_00, "test:refund_crisis")

		// Run proactive surfaces directly across multiple presets (health/habits, social/family, finance/legal, career/business)!
		pcNow.Autopilot.PausedReasonKey = ""
		pcNow.HousingMode = modern.HousingEmergency
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
		hcAP, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		hcAP.Habits = modern.UpsertHabit(hcAP.Habits, modern.HabitTrackState{Kind: modern.HabitSmoking, Stage: modern.HabitStageDependent, ExposureMonths: 18})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hcAP)

		// Add CD with Principal > 0 so runProactiveFinanceAndLegal exercises CD redemption when cash is low!
		cdEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:cd:ap_cd", Alive: true})
		_ = kernel.SetComponent(cdEnt, eng.Components, modern.CompDeposit, modern.DepositComponent{
			CountryID: pc.ResidenceCountryID, Currency: cc.Currency, Principal: 500_000, MaturityTick: ws.Clock.Tick + 12,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: cdEnt.ID, Kind: kernel.RelOwns})

		// Run autopilot ticks across Balanced, Cautious, Ambitious, Underworld presets.
		for _, preset := range []modern.AutopilotPreset{modern.AutopilotPresetBalanced, modern.AutopilotPresetCautious, modern.AutopilotPresetAmbitious, modern.AutopilotPresetUnderworld} {
			rawP, _ := MarshalPayload(ToggleAutopilotPayload{Enabled: &apOn, Preset: preset})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdToggleAutopilot, Payload: rawP})
			_, _ = eng.Advance(1)
		}

		// Test Autopilot disabled when scenario forbids autopilot.
		for scID, scDef := range eng.Bundle.Scenarios {
			if scDef.Start.DisableAutopilot {
				var scEnt *kernel.Entity
				if ids := ws.Entities.ByDef("modern:pool:scenario"); len(ids) > 0 {
					scEnt = ws.Entities.Get(ids[0])
				} else {
					scEnt = ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:scenario", Alive: true})
				}
				_ = kernel.SetComponent(scEnt, eng.Components, modern.CompScenario, modern.ScenarioRuntimeComponent{ScenarioID: scID, Status: modern.ScenarioStatusActive})
				if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleAutopilot, Payload: rawOn}); err == nil {
					t.Fatal("expected autopilot disabled in scenario error")
				}
				break
			}
		}
	})
}
