package sim

import (
	"context"
	"encoding/json"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func runAllEngineQueries(t *testing.T, e *Engine, lang string, isNil bool) {
	t.Helper()
	call := func(fn func()) {
		if isNil {
			defer func() { _ = recover() }()
		}
		fn()
	}
	call(func() { _ = e.QueryActiveProcesses(lang) })
	call(func() { _ = e.QueryLifeBook(lang) })
	call(func() { _ = e.QueryLifeBookWithOptions(lang, "memoir", "lifetime") })
	call(func() { _ = e.QueryLifeBookWithOptions(lang, "chronicle", "recent") })
	call(func() { _ = e.QueryBusinessSetupDefaults(lang, modern.BizArchetypeSaaSDigital, "tech") })
	call(func() { _ = e.QueryBusinessSetupDefaults(lang, modern.BizArchetypeHospitalityVenue, "") })
	call(func() { _ = e.QueryJournalWindowChronicle(lang, 10, 6) })
	call(func() { _ = e.QueryPartnerRelocatePreview(lang, 0, "") })
	call(func() { _ = e.QueryAcquirableFirms(lang, 0) })
	call(func() { _ = e.QueryEligibleCofounders(lang, 0) })
	call(func() { _ = e.QueryCreativeStudio(lang) })
	call(func() { _, _ = e.QueryTechWaves(lang) })
	call(func() { _ = e.QueryInventorLab(lang) })
	call(func() { _ = e.QuerySportsCareer(lang) })
	call(func() { _ = e.QueryGambling(lang) })
	call(func() { _ = e.QueryGarage(lang) })
	call(func() { _ = e.QueryHallOfFameSummary("all", "net_worth", "", 0, 10) })
	call(func() { _ = e.QueryPlannedActions(lang) })
	call(func() {
		_ = e.QueryActionsHub(lang, ActionHubContext{SelectedSectorID: "tech", SelectedArchetype: modern.BizArchetypeSaaSDigital})
		_ = e.QueryActionsHub(lang, ActionHubContext{})
	})
	call(func() { _ = e.QueryCharacterBenchmarks(lang) })
	call(func() {
		_ = e.QueryCashflow(lang)
		for _, hz := range []string{"1m", "12m", "ytd", "annual", "monthly", ""} {
			_ = e.QueryCashflowForHorizon(lang, hz)
		}
	})
	call(func() { _ = e.QueryCharacter(lang) })
	call(func() { _ = e.QueryCivicOffice(lang) })
	call(func() { _ = e.QueryCrimeLegal(lang) })
	call(func() { _ = e.QueryChroniclePage(lang, "", 0, 20); _ = e.QueryChroniclePage(lang, "finance", 0, 10) })
	call(func() { _ = e.QueryDesk(lang, 15) })
	call(func() { _ = e.QueryDomesticUniOptions(lang, modern.DegreeBachelors, "cs_ict", "") })
	call(func() { _ = e.QueryEducationCatalog(lang); _ = e.QueryEducationCatalogForCountry(lang, "DEU") })
	call(func() { _ = e.QueryParentTuitionSupport(lang, modern.DegreeBachelors, 500_000) })
	call(func() { _ = e.QueryStudyAbroadDestinations(lang) })
	call(func() { _ = e.QueryUniOptionsForCountry(lang, "DEU", modern.DegreeMasters, "cs_ict", "") })
	call(func() { _ = e.QueryEstateOverview(lang) })
	call(func() { _ = e.QueryHousingSummary(lang) })
	call(func() { _ = e.QueryLoans(lang) })
	call(func() { _ = e.QueryRealEstateCities(lang) })
	call(func() { _ = e.QueryBusinesses(lang) })
	call(func() { _ = e.QueryHUD(lang, "tl_main") })
	call(func() { _ = e.QueryLifeSummary(lang) })
	call(func() { _ = e.QueryIdentityOverview(lang) })
	call(func() { _ = e.QueryLifestyleOptions(lang) })
	call(func() { _ = e.QueryTravelCatalog(lang) })
	call(func() { _ = e.QueryAssetLiquidationOptions(lang, 0) })
	call(func() { _ = e.QueryMarkets(lang, 0, 20) })
	call(func() { _ = e.QueryMobilityOverview(lang, "DEU"); _ = e.QueryMobilityOverview(lang, "") })
	call(func() { _ = e.QueryCityComparison(lang, []string{"modern:city:nyc", "modern:city:lon"}) })
	call(func() { _ = e.QueryTaxFIRESimulation(lang, TaxFIRESimParams{}) })
	call(func() {
		_ = e.QueryVisaMatrix(lang, VisaMatrixFilter{Region: "europe"})
		_ = e.QueryVisaMatrix(lang, VisaMatrixFilter{})
	})
	call(func() { _ = e.QueryFamilyPlanOverview(lang) })
	call(func() { _ = e.QueryRetirement(lang) })
	call(func() { _ = e.QuerySecrets(lang) })
	call(func() { _ = e.QuerySocial(lang) })
	call(func() { _ = e.QueryCredentials(lang, true); _ = e.QueryCredentials(lang, false) })
	call(func() { _ = e.QueryItems(lang) })
	call(func() { _ = e.QuerySubscriptions(lang) })
	call(func() { _ = e.QueryFamilyTree(lang) })
	call(func() { _ = e.QueryBucketList(lang) })
	call(func() { _ = e.QueryCivilLegal(lang) })
	call(func() { _ = e.QueryElderCareOverview(lang) })
	call(func() { _ = e.QueryParentingOverview(lang) })
	call(func() { _ = e.QueryFamilyOffice(lang) })
	call(func() { _ = e.QueryGeopolitics(lang) })
	call(func() { _ = e.QueryRemittances(lang) })
	call(func() { _ = e.QueryAgencyRhythm(lang) })
	call(func() { _ = e.QuerySanctuary(lang) })
	call(func() { _ = e.QueryVitalStatus(lang) })
	call(func() { _ = e.QueryWorld(lang) })
	call(func() { _ = e.QueryLifeReflection(lang) })
	call(func() { _ = e.QueryActiveScenario(lang) })
	call(func() { _ = e.QueryScenarios(lang) })
	call(func() { _ = e.QueryBirthRegions() })
	call(func() { _ = e.QueryLaunchSandboxCities(lang, "new", 10) })
	call(func() { _ = e.QuerySimLODSummary() })
	call(func() { _ = e.QueryTrophyWall(lang) })
	call(func() { _ = e.QueryAspirationPairs(lang) })
	call(func() { _ = e.QueryLifeAlbum(lang); _ = e.QueryLifeAlbumWithArchive(context.Background(), nil, lang) })
	call(func() { _ = e.QueryMyGrain(context.Background(), nil, lang, 0, 10) })
	call(func() { _ = e.QueryTypology(lang); _ = e.QueryTypologyWithArchive(context.Background(), nil, lang) })
	call(func() {
		_ = e.QueryUIVisibility("")
		_ = e.QueryUIVisibility("classroom")
		_ = e.QueryUIVisibilityWithSeen("", []string{"markets", "business", "crime", "politics", "family_office"})
	})
	call(func() { _ = e.QueryGompertzSurvivalCurve(lang) })
	call(func() { _ = e.QueryMigrationArcs(lang) })
	call(func() { _ = e.QueryMultiCountryPensions() })
	call(func() { _ = e.QueryOnThisDay(lang) })
	call(func() { _ = e.QuerySeasonalWeather(lang) })

	if !isNil && e != nil && e.State != nil {
		// Also probe v2.7.0+ generic wire views.
		v270Views := []string{
			"query.identity", "query.reproduction", "query.estate", "query.parenting",
			"query.elder_care", "query.hobbies", "query.research", "query.creative",
			"query.inventor", "query.sports", "query.gambling", "query.garage",
			"query.trophies", "query.life_reflection", "query.typology", "query.life_album",
			"query.agency_rhythm", "query.sanctuary", "query.civil_legal", "query.family_tree",
			"query.mobility", "query.analytics_survival", "query.analytics_migration",
			"query.analytics_pensions", "query.analytics_onthisday", "query.analytics_weather",
			"query.active_processes", "query.planned_actions", "query.ui_visibility",
		}
		for _, vn := range v270Views {
			_, _ = e.WireQueryGenericView(lang, vn, json.RawMessage(`{}`))
		}
	}
}

func TestV450GapKitchenSinkQuerySweeps(t *testing.T) {
	t.Parallel()

	t.Run("nil_and_empty_engine_queries", func(t *testing.T) {
		t.Parallel()
		var nilEng *Engine
		runAllEngineQueries(t, nilEng, "en", true)
		runAllEngineQueries(t, &Engine{}, "ru", true)
	})

	t.Run("rich_uhnw_multi_asset_archetype_en_and_ru", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45280, 44, 30_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Populate rich life state across every domain.
		pc.SchoolStatus = modern.SchoolStatusCompleted
		pc.EarnedDegrees = []modern.EarnedDegree{
			{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA", InstitutionTier: modern.UniTier1GlobalElite},
			{Tier: modern.DegreeMBA, MajorID: "economics_finance", CountryISO3: "USA", InstitutionTier: modern.UniTier1GlobalElite},
		}
		pc.EnrolledDegree = modern.DegreePhD
		pc.EnrolledMajor = "cs_ict"
		pc.DegreeMonthsLeft = 24
		pc.CitizenshipISO3s = []string{"USA", "DEU"}
		pc.ActiveVisas = []modern.VisaRecord{{CountryISO3: "GBR", Kind: modern.VisaSkilledWork, ExpiresAtTick: ws.Clock.Tick + 36}}
		pc.OffshoreBalanceUSD = 5_000_000_00
		pc.OffshoreJurisdiction = "CHE"
		pc.TaxRetainerActive = true
		pc.ActiveSideHustle = modern.SideHustleFreelanceConsulting
		pc.SideHustleMonths = 15
		pc.DirtyProceedsUSD = 1_200_000
		pc.IllicitHeat = 35
		pc.UnderworldRep = 65
		pc.LegalStatus = modern.LegalStatusUnderAudit
		pc.PendingCase = &modern.LegalCase{
			CaseID: "c_ks", OffenseID: modern.OffensePettyTheft, Class: "felony_white_collar",
			CountryISO3: "USA", IllicitUSD: 250_000, EvidenceStrength: "moderate", BailUSD: 50_000,
		}
		pc.CriminalRecord = []modern.ConvictionRecord{{
			ID: "cr_ks", OffenseID: modern.OffensePettyTheft, Class: "misdemeanor",
			CountryISO3: "USA", ConvictedTick: 10, CompletedTick: 16,
		}}
		pc.JournalHistory = []modern.JournalPoint{
			{Tick: 1, Health: 82, Stress: 28, CashUSD: 5_000_000_00, NetWorthUSD: 8_000_000_00},
			{Tick: 12, Health: 78, Stress: 35, CashUSD: 15_000_000_00, NetWorthUSD: 28_000_000_00},
		}
		pc.PendingStoryletChains = []modern.ScheduledStoryletChain{{StoryletID: "test_chain", TriggerTick: ws.Clock.Tick + 3}}
		pc.LicenseAdaptations = []modern.LicenseAdaptationState{{ItemDefID: "bar_exam", TargetISO3: "GBR", MonthsLeft: 6}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// Career + owned business + equities + property + mortgage + HELOC + SBLOC + contracts.
		var firmID kernel.EntityID
		for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
			if f := ws.Entities.Get(fid); f != nil && f.Alive {
				firmID = fid
				break
			}
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: firmID, CareerDefID: "staff_engineer", SectorID: "tech", Rung: 5,
			MonthlySalary: 2_500_000, Currency: cc.Currency, TenureMonths: 48, BandwidthCost: 45,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: firmID, Kind: kernel.RelEmployedBy})

		rawBiz, _ := MarshalPayload(StartBusinessPayload{
			CityID: pc.ResidenceCityID, SectorID: "tech", Archetype: modern.BizArchetypeSaaSDigital, SeedCapital: 200_000_00,
		})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdStartBusiness, Payload: rawBiz})

		for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
			rawBuy, _ := MarshalPayload(BuyAssetPayload{MarketID: mid, Qty: 50})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: rawBuy}); err == nil {
				break
			}
		}

		// Property with mortgage + HELOC + rental contract.
		propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:ks", Alive: true})
		mortEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:ks_m", Alive: true})
		_ = kernel.SetComponent(mortEnt, eng.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind: "mortgage", LenderID: cc.HouseholdPoolID, CollateralEntityID: propEnt.ID,
			RemainingPrincipal: 400_000_00, OriginalPrincipal: 600_000_00, Currency: cc.Currency,
		})
		_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, CurrentValue: 1_800_000_00, PurchasePrice: 1_200_000_00,
			MonthlyRent: 600_000, Currency: cc.Currency, IsPrimary: true, LoanEntityID: mortEnt.ID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: mortEnt.ID, Kind: kernel.RelOwes})

		// Spouse, child, elder parent, friend, syndicate, health chronics/habits/pets, hobbies, secrets, chronicles.
		spEnt := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, DefID: "modern:person:ks_sp", Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Claire"), "ru": kernel.StrParam("Клэр")}),
		})
		_ = kernel.SetComponent(spEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 42, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
			ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		relSp := kernel.Relation{From: actor.ID, To: spEnt.ID, Kind: kernel.RelSpouse, Strength: 84}
		modern.SetRelationStage(&relSp, modern.StageMarried, 1)
		ws.Graph.Add(relSp)

		chEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ks_ch", Alive: true})
		_ = kernel.SetComponent(chEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 10, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
			ChildSchoolPlan: modern.ChildSchoolPrivate,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: chEnt.ID, Kind: kernel.RelChild, Strength: 90})

		parEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ks_par", Alive: true})
		_ = kernel.SetComponent(parEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 76, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: parEnt.ID, Kind: kernel.RelParent, Strength: 85})

		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		hc.Chronics = []modern.ChronicCondition{
			{Kind: modern.MHKindDepression, Stage: "active"},
			{Kind: modern.MHKindAnxiety, Stage: "managed"},
		}
		hc.Habits = []modern.HabitTrackState{{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent}}
		hc.Pets = []modern.PetRecord{{ID: "p_ks", Species: modern.PetSpeciesDog, CustomName: "Bolt", Health: 90, AgeMonths: 18}}
		hc.TherapyActive = true
		hc.PsychMedActive = true
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

		_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
			Archetype: modern.SyndicateWhiteCollar, Rank: modern.SyndRankCapo,
			Crew: []modern.CrewMemberRecord{{ID: "c1", Role: "enforcer", Loyalty: 80, Competence: 1.1}},
		})
		storeEnt, secComp := modern.FindOrCreateSecretsStore(ws, eng.Components)
		modern.UpsertSecret(&secComp, modern.SecretRecord{
			SubjectID: actor.ID, Kind: modern.SecretKindAccountingFraud, Severity: 75, EvidenceStrength: 60, CreatedTick: ws.Clock.Tick,
		})
		_ = kernel.SetComponent(storeEnt, eng.Components, modern.CompSecrets, secComp)

		// Add 25 chronicle entries to cover lifereview truncation (>20 entries) & chronicle pagination.
		for i := 0; i < 25; i++ {
			ws.Chronicle = append(ws.Chronicle, kernel.ChronicleEntry{
				Tick: kernel.Tick(i + 1), Category: "life",
				Text: kernel.NewTextRef("ui.ok", nil),
			})
		}

		runAllEngineQueries(t, eng, "en", false)
		runAllEngineQueries(t, eng, "ru", false)

		// Exercise wireQuerySocialPersonDetail on spouse, child, parent, and invalid target.
		for _, pid := range []kernel.EntityID{spEnt.ID, chEnt.ID, parEnt.ID, 999999} {
			rawP, _ := json.Marshal(map[string]any{"person_id": wire.NewEntityIDStr(pid)})
			_, _ = eng.WireQueryGenericView("en", "query.social_person_detail", rawP)
			_, _ = eng.WireQueryGenericView("ru", "query.social_person_detail", rawP)
		}
	})

	t.Run("distressed_incarcerated_youth_and_deceased_archetypes", func(t *testing.T) {
		t.Parallel()
		// 1. Incarcerated, bankrupt, homeless, stressed adult.
		engDist := newV450AutopilotEngine(t, 45281, 31, 500)
		wsD := engDist.State
		actD := wsD.Entities.Get(wsD.ActiveActorID)
		pcD, _, _ := kernel.GetComponent[modern.PersonComponent](actD, engDist.Components, modern.CompPerson)
		pcD.LegalStatus = modern.LegalStatusIncarcerated
		pcD.IncarceratedUntilTick = wsD.Clock.Tick + 36
		pcD.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineWorkshop}
		pcD.HousingMode = modern.HousingEmergency
		pcD.BankruptUntilTick = wsD.Clock.Tick + 48
		pcD.ChronicBurnout = true
		pcD.StrainLevel = 3
		actD.BaseStats["core:stat:stress"] = 92
		actD.BaseStats["core:stat:health"] = 35
		_ = kernel.SetComponent(actD, engDist.Components, modern.CompPerson, pcD)
		runAllEngineQueries(t, engDist, "en", false)

		// 2. Youth age 15 with childhood activity & school enrollment.
		engY := newV450AutopilotEngine(t, 45282, 15, 2_000)
		runAllEngineQueries(t, engY, "en", false)
		runAllEngineQueries(t, engY, "ru", false)

		// 3. Deceased retired senior (Age 82).
		engDead := newV450AutopilotEngine(t, 45283, 82, 1_000_000_00)
		actDead := engDead.State.Entities.Get(engDead.State.ActiveActorID)
		pcDead, _, _ := kernel.GetComponent[modern.PersonComponent](actDead, engDead.Components, modern.CompPerson)
		pcDead.Retired = true
		_ = kernel.SetComponent(actDead, engDead.Components, modern.CompPerson, pcDead)
		actDead.Alive = false
		runAllEngineQueries(t, engDead, "en", false)
	})
}
