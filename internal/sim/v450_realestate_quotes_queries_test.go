package sim

import (
	"errors"
	"maps"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func TestV450RealEstateQuotesAndCoreQueries(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45080, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     35,
		StartingCashUSD: 10_000_000_00,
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

	// --- 1. commands_realestate_quotes.go ---
	if _, err := eng.resolveRealEstateCityContext(ws, "en", 0, ""); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("empty city expected ErrInvalidCommand, got %v", err)
	}
	if ctxLive, err := eng.resolveRealEstateCityContext(ws, "en", 0, "nyc"); err != nil || ctxLive.CityID == 0 || ctxLive.NeedsPromotion {
		t.Fatalf("live nyc resolve failed: ctx=%+v err=%v", ctxLive, err)
	}
	if _, err := eng.resolveRealEstateCityContext(ws, "en", actor.ID, ""); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("non-city entity expected ErrInvalidCommand, got %v", err)
	}
	if _, err := eng.resolveRealEstateCityContext(ws, "en", 0, "world:city:does_not_exist"); err == nil {
		t.Fatal("expected error for nonexistent SimLOD city")
	}
	// Inject custom SimLOD city with zero fields + RU names to cover SimLOD fallback defaults & RU localization.
	if poolEnt := eng.findSimLODPool(); poolEnt != nil {
		if lod, okL, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, eng.Components, modern.CompSimLOD); okL {
			lod.Countries = append(lod.Countries, modern.SimLODCountry{
				ISO3: "ZRL", NameEN: "ZeroLand", NameRU: "ЗероЛэнд", CurrencyCode: "usd",
			})
			lod.Cities = append(lod.Cities,
				modern.SimLODCity{ID: "world:city:test_zero", CountryISO3: "ZRL", NameEN: "ZeroCity", NameRU: "ЗероСити"},
				modern.SimLODCity{ID: "world:city:test_orphan", CountryISO3: "NOPE", NameEN: "Orphan"},
				modern.SimLODCity{ID: "world:city:test_prom", CountryISO3: "USA", NameEN: "PromNYC", Promoted: true, EntityID: nycID},
			)
			_ = kernel.SetComponent(poolEnt, eng.Components, modern.CompSimLOD, lod)
			if rctx, err := eng.resolveRealEstateCityContext(ws, "ru", 0, "world:city:test_zero"); err != nil || !rctx.NeedsPromotion || rctx.CityName != "ЗероСити" || rctx.CountryName != "ЗероЛэнд" {
				t.Fatalf("SimLOD zero RU resolve mismatch: %+v err=%v", rctx, err)
			}
			if rctxP, err := eng.resolveRealEstateCityContext(ws, "en", 0, "world:city:test_prom"); err != nil || rctxP.NeedsPromotion {
				t.Fatalf("SimLOD promoted recursive resolve failed: %+v err=%v", rctxP, err)
			}
			if _, err := eng.resolveRealEstateCityContext(ws, "en", 0, "world:city:test_orphan"); err == nil {
				t.Fatal("expected error for orphan SimLOD city country")
			}
		}
	}

	// EstimatePropertyQuoteForCity empty propTier defaults across all classes + bogus rateType.
	var nilEng *Engine
	if q := nilEng.EstimatePropertyQuoteForCity("en", 0, "", "", "", "", 360, "", false, false); q != nil {
		t.Fatal("nil engine quote should be nil")
	}
	if q := nilEng.EstimateCityHomeQuote("en"); q != nil {
		t.Fatal("nil engine home quote should be nil")
	}
	for _, tc := range []struct {
		cls, wantTier string
	}{
		{modern.PropClassRetail, modern.CommGradeMid},
		{modern.PropClassMultifamily, modern.MFGrade4Plex},
		{modern.PropClassLandAgri, modern.LandGradeSmallPlot},
		{modern.PropClassResidential, modern.Tier1BR},
	} {
		q := eng.EstimatePropertyQuoteForCity("en", nycID, "", tc.cls, "", "bogus_rate", 360, "", false, false)
		if q == nil || q.PropertyTier != tc.wantTier {
			t.Fatalf("quote(%s) = %+v want tier %q", tc.cls, q, tc.wantTier)
		}
	}

	// Low wage clamp on EstimateCityHomeQuote.
	nycEnt := ws.Entities.Get(nycID)
	nycComp, _, _ := kernel.GetComponent[modern.CityComponent](nycEnt, eng.Components, modern.CompCity)
	origWage, origPI := nycComp.MedianFormalWage, nycComp.PropertyIndex
	nycComp.MedianFormalWage = 0
	nycComp.PropertyIndex = 0.0001
	_ = kernel.SetComponent(nycEnt, eng.Components, modern.CompCity, nycComp)
	if hq := eng.EstimateCityHomeQuote("en"); hq == nil || hq.PurchasePriceLocal != 100 {
		t.Fatalf("low-wage EstimateCityHomeQuote = %+v", hq)
	}
	nycComp.MedianFormalWage, nycComp.PropertyIndex = origWage, origPI
	_ = kernel.SetComponent(nycEnt, eng.Components, modern.CompCity, nycComp)

	// realEstateInterruptCostLocal guards & resolveRealEstateStoryletChoice (STR license clamp + overrun insufficient cash).
	if a, _, _ := eng.realEstateInterruptCostLocal(nil, kernel.PendingInterrupt{}, "pay_expedite"); a != 0 {
		t.Fatalf("nil ws cost = %d", a)
	}
	if a, _, _ := eng.realEstateInterruptCostLocal(ws, kernel.PendingInterrupt{TargetID: actor.ID}, "pay_expedite"); a != 0 {
		t.Fatalf("non-prop cost = %d", a)
	}
	propRE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:str", Alive: true})
	_ = kernel.SetComponent(propRE, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: nycID, Currency: cc.Currency, PropertyClass: modern.PropClassResidential,
		PropertyTier: modern.Tier1BR, PurchasePrice: 20_000_000, CurrentValue: 20_000_000,
		RentAskMult: 0.85, UseMode: modern.PropUseVacation,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: propRE.ID, Kind: kernel.RelOwns})
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: eng.Components}
	eng.resolveRealEstateStoryletChoice(nil, kernel.PendingInterrupt{}, "x")
	eng.resolveRealEstateStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletREVocationSTRReg, TargetID: propRE.ID}, "register_str_license")
	if prAfter, okP, _ := kernel.GetComponent[modern.PropertyComponent](propRE, eng.Components, modern.CompProperty); !okP || prAfter.RentAskMult < 1.0 {
		t.Fatalf("expected STR license RentAskMult >= 1.0, got %+v", prAfter)
	}

	// --- 2. queries_interrupts.go ---
	for _, c := range []string{"settle_fine", "contest_trial", "deferred_plan"} {
		if got := eng.FormatInterruptChoiceEffects("ru", "tax_enforcement_hearing", c); got == "" {
			t.Fatalf("empty RU tax_enforcement_hearing(%s)", c)
		}
	}
	if got := eng.FormatInterruptChoiceEffects("en", "tax_enforcement_hearing", "contest_trial"); got == "" {
		t.Fatal("empty EN tax_enforcement_hearing contest_trial")
	}
	if got := eng.FormatInterruptChoiceEffects("en", "autopilot_guardrail", "pause"); !strings.Contains(got, "Pause") {
		t.Fatalf("autopilot_guardrail effect = %q", got)
	}
	ws.PendingInterrupts = []kernel.PendingInterrupt{{StoryletID: modern.StoryletBlackmailDemand, Amount: 50_000, Resource: ""}}
	_ = eng.FormatInterruptChoiceEffects("en", modern.StoryletBlackmailDemand, "pay_hush")
	if !eng.CanAffordInterruptChoice(modern.StoryletBlackmailDemand, "pay_hush") {
		t.Fatal("rich actor should afford blackmail pay_hush")
	}
	if !eng.CanAffordInterruptChoice(modern.StoryletBlackmailDemand, "refuse_defy") {
		t.Fatal("zero-cost refuse_defy should be affordable")
	}
	_ = eng.IsInterruptChoiceBlocked(modern.StoryletBlackmailDemand, "counter_threaten")
	ws.PendingInterrupts = nil

	// Synthetic storylet with CashDeltaUSD, FocusMode, zero-delta choice, CashDeltaWageMult (clone Bundle to avoid parallel map write race).
	bCopy := *eng.Bundle
	bCopy.Storylets = maps.Clone(eng.Bundle.Storylets)
	bCopy.Storylets["v450_test_fx"] = modern.StoryletDef{
		ID: "v450_test_fx",
		Choices: []modern.StoryletChoiceDef{
			{ID: "c_gain", CashDeltaUSD: 25_000, FocusMode: string(kernel.FocusRecover)},
			{ID: "c_empty"},
			{ID: "c_wage", CashDeltaWageMult: -0.5},
		},
	}
	eng.Bundle = &bCopy
	if got := eng.FormatInterruptChoiceEffects("en", "v450_test_fx", "c_gain"); !strings.Contains(got, "Cash +") {
		t.Fatalf("c_gain EN = %q", got)
	}
	if got := eng.FormatInterruptChoiceEffects("ru", "v450_test_fx", "c_gain"); !strings.Contains(got, "Доход +") {
		t.Fatalf("c_gain RU = %q", got)
	}
	if got := eng.FormatInterruptChoiceEffects("en", "v450_test_fx", "c_empty"); got == "" {
		t.Fatal("expected non-empty c_empty EN")
	}
	if got := eng.FormatInterruptChoiceEffects("ru", "v450_test_fx", "c_empty"); got == "" {
		t.Fatal("expected non-empty c_empty RU")
	}
	if got := eng.FormatInterruptChoiceEffects("en", "v450_test_fx", "unknown_c"); got != "" {
		t.Fatalf("unknown choice expected empty, got %q", got)
	}
	if !eng.CanAffordInterruptChoice("v450_test_fx", "c_wage") || !eng.CanAffordInterruptChoice("v450_test_fx", "c_empty") || !eng.CanAffordInterruptChoice("unknown_st", "c") {
		t.Fatal("CanAffordInterruptChoice unexpected false")
	}
	if eng.IsInterruptChoiceBlocked("v450_test_fx", "unknown_c") {
		t.Fatal("unknown choice should not be blocked")
	}
	// Disaster interrupt effects (RU + activeActorID=0 fallback).
	for _, cid := range []string{"evacuate", "shelter_rebuild", "mutual_aid"} {
		_ = eng.formatDisasterInterruptEffects("ru", modern.StoryletDisasterStrike, cid)
	}
	origActor := ws.ActiveActorID
	ws.ActiveActorID = 0
	_ = eng.formatDisasterInterruptEffects("en", modern.StoryletDisasterStrike, "evacuate")
	_ = eng.formatDisasterInterruptEffects("ru", modern.StoryletDisasterStrike, "evacuate")
	ws.ActiveActorID = origActor

	// buildOpportunityChoices skill_grant on teen.
	pc.AgeYears = 14
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if chs := eng.buildOpportunityChoices("en", kernel.Opportunity{Kind: "skill_grant", Price: 1000, Resource: "usd"}); len(chs) == 0 {
		t.Fatal("expected skill_grant opportunity choices")
	}
	pc.AgeYears = 35
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// --- 3. queries_housing.go (QueryLoans co-borrower, overdraft, ICL, nomad rent, label helpers) ---
	_ = nilEng.QueryLoans("en")
	_ = nilEng.QueryHousingSummary("en")
	_ = nilEng.QueryRealEstateCities("en")

	coLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:cobor", Alive: true})
	_ = kernel.SetComponent(coLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindMortgage, Currency: cc.Currency, RemainingPrincipal: 100_000,
		CoBorrowerID: actor.ID, CoBorrowerShareBps: 5000, AnnualRate: 0.05, RemainingMonths: 120,
	})
	zeroShareLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:cobor0", Alive: true})
	_ = kernel.SetComponent(zeroShareLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindMortgage, Currency: cc.Currency, RemainingPrincipal: 100_000,
		CoBorrowerID: actor.ID, CoBorrowerShareBps: 0,
	})
	pc.PendingStudentLoans = []modern.DeferredStudentLoan{{Principal: 0, Currency: cc.Currency}}
	pc.ActiveICLLoans = []modern.ActiveICLLoan{{
		RemainingPrincipal: 40_000, Currency: cc.Currency, AnnualRate: 0.04, RepaymentRate: 0.09,
		RepaymentThresholdLocal: 200_000, WriteOffMonthsLeft: 120,
	}}
	pc.HousingMode = modern.HousingRent
	pc.NomadBurnoutActive = true
	pc.BankruptUntilTick = ws.Clock.Tick + 10
	pc.WelfareProgram = modern.WelfareProgramBasicAid
	pc.WelfareMonthsLeft = 3
	pc.WelfareCurrency = ""
	pc.WelfareMonthlyLocal = 50_000
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	// Add negative foreign-currency overdraft account for overdraft LoanRow.
	ws.Ledger.Accounts[actor.ID]["gbp"] = -25_000

	loans := eng.QueryLoans("en")
	foundCo, foundOver, foundICL := false, false, false
	for _, l := range loans {
		if l.LoanKind == "coborrower_mortgage" && l.RemainingPrincipal == 50_000 {
			foundCo = true
		}
		if l.LoanKind == "overdraft" && l.RemainingPrincipal == 25_000 {
			foundOver = true
		}
		if l.LoanKind == "student_icl" && l.RemainingPrincipal == 40_000 {
			foundICL = true
		}
	}
	if !foundCo || !foundOver || !foundICL {
		t.Fatalf("QueryLoans missing rows: co=%v over=%v icl=%v", foundCo, foundOver, foundICL)
	}
	delete(ws.Ledger.Accounts[actor.ID], "gbp")

	_ = eng.QueryHousingSummary("en")
	_ = eng.QueryHousingSummary("ru")
	_ = eng.QueryRealEstateCities("ru")

	// Pure label helpers (EN & RU).
	for _, lang := range []string{"en", "ru"} {
		_ = housingModeLabel(lang, "unknown_mode")
		_ = housingModeLabel(lang, modern.HousingCamperVan)
		_ = propertyTierLabel(lang, modern.PropClassMultifamily, modern.MFGrade12Unit)
		_ = propertyTierLabel(lang, modern.PropClassMultifamily, modern.MFGrade40Unit)
		_ = propertyTierLabel(lang, modern.PropClassMultifamily, "other")
		_ = propertyTierLabel(lang, modern.PropClassLandAgri, modern.LandGradeCropland)
		_ = propertyTierLabel(lang, modern.PropClassLandAgri, modern.LandGradeTimberland)
		_ = propertyTierLabel(lang, modern.PropClassLandAgri, "other")
		_ = propertyUseModeLabel(lang, modern.PropUseCommercialSelf)
		_ = propertyUseModeLabel(lang, modern.PropUseCommercialRent)
		_ = propertyUseModeLabel(lang, modern.PropUseRenovating)
		_ = propertyClassLabel(lang, modern.PropClassWarehouse)
		_ = commGradeLabel(lang, modern.CommGradeSmall)
		_ = commGradeLabel(lang, modern.CommGradePrime)
		_ = loanKindLabel(lang, modern.LoanKindAuto)
	}

	// --- 4. queries_character.go (regulated training, revoked/suspended creds, direct_offer, COLA, royalty FX, resume tie-breaks) ---
	pc.ClinicalTraining = &modern.ClinicalTrainingProgress{Track: "surgery", RequiredMonths: 60, CompletedMonths: 60, Completed: true}
	pc.LegalTraining = &modern.LegalTrainingProgress{RequiredMonths: 24, CompletedMonths: 12, Completed: false}
	pc.RevokedCredTags = map[string]bool{"med_license": true}
	pc.SuspendedCredUntil = map[string]kernel.Tick{"bar_exam": ws.Clock.Tick + 6}
	pc.RetirementPursuit = modern.RetPursuitMentoring
	pc.SecondaryTrackID = "stem"
	pc.CommandCooldowns = map[string]kernel.Tick{CmdNegotiateCOLARaise: ws.Clock.Tick + 5}
	pc.CareerHistory = []modern.TrackExperience{
		{TrackID: "tech", PeakRung: 3, TotalMonths: 24},
		{TrackID: "finance", PeakRung: 3, TotalMonths: 36},
		{TrackID: "legal", PeakRung: 3, TotalMonths: 24},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	ws.Contracts.Add(kernel.Contract{Kind: "ip_royalty", Payer: cc.HouseholdPoolID, Payee: actor.ID, Resource: "eur", Amount: 50_000, Active: true})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: cc.HouseholdPoolID, CareerDefID: "direct_offer", MonthlySalary: 500_000, Currency: cc.Currency,
	})
	chEN := eng.QueryCharacter("en")
	chRU := eng.QueryCharacter("ru")
	if chEN.COLACooldownMonths != 5 || !strings.Contains(chRU.SuspendedCredentialsNote, "Аннулировано") {
		t.Fatalf("QueryCharacter mismatch: cola=%d susp=%q", chEN.COLACooldownMonths, chRU.SuspendedCredentialsNote)
	}
	pc.CommandCooldowns = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: cc.HouseholdPoolID, CareerDefID: "federal_judge", MonthlySalary: 800_000, Currency: cc.Currency, LastCOLANegotiateTick: ws.Clock.Tick,
	})
	_ = eng.QueryCharacter("ru")

	// --- 5. queries_markets.go ---
	_ = nilEng.QueryAssetLiquidationOptions("en", 0)
	_ = eng.QueryMarkets("en", -5, 2)
	_ = eng.QueryMarkets("en", 99999, 5)
	_ = eng.QueryAssetLiquidationOptions("en", 0)
	_ = eng.QueryAssetLiquidationOptions("en", 999999)
	_ = eng.QueryAssetLiquidationOptions("en", actor.ID)
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mEnt := ws.Entities.Get(mid)
		if mEnt == nil || !mEnt.Alive {
			continue
		}
		if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, eng.Components, modern.CompMarket); okM && mc.Price > 0 {
			mc.IsCompanyListing = true
			mc.FounderID = actor.ID
			mc.FounderLockupUntil = ws.Clock.Tick + 4
			_ = kernel.SetComponent(mEnt, eng.Components, modern.CompMarket, mc)
			ws.Graph.Add(kernel.Relation{
				From: actor.ID, To: mid, Kind: kernel.RelOwns,
				Meta: map[string]float64{"qty": 2, "cost_basis": 1000, "frozen_by": float64(pc.ResidenceCountryID)},
			})
			al := eng.QueryAssetLiquidationOptions("ru", mid)
			if al.OwnedSharesMillis != 2000 {
				t.Fatalf("legacy qty OwnedSharesMillis = %d want 2000", al.OwnedSharesMillis)
			}
			break
		}
	}
	ws.Contracts.Add(kernel.Contract{Kind: "student_loan_fed", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 10_000, Priority: kernel.PriorityUnsecuredDebt, Active: true})
	ws.Contracts.Add(kernel.Contract{Kind: "personal_loan", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 10_000, Priority: kernel.PriorityUnsecuredDebt, Active: true})
	_ = eng.QueryMarkets("ru", 0, 10)

	// --- 6. queries_world.go ---
	if capitalizeFirstRune("") != "" {
		t.Fatal("capitalizeFirstRune empty")
	}
	pc.GenderIdentity = modern.GenderNonBinary
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = eng.resolveDisplayNationality("ru", ws, pc)
	mncBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:mncw", Alive: true})
	_ = kernel.SetComponent(mncBiz, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: nycID, Currency: cc.Currency, PlayerOwned: true, MNCGroupID: "mnc_w", MNCFootprintISO3s: []string{"GBR"},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mncBiz.ID, Kind: kernel.RelOwns})
	causeRef := kernel.NewTextRef("modern.cause.test", nil)
	ws.Chronicle = append(ws.Chronicle, kernel.ChronicleEntry{
		Tick: ws.Clock.Tick, WorldNews: true, Category: "macro",
		Text: kernel.NewTextRef("modern.macro_shock.energy_shock", nil), Cause: &causeRef,
	})
	_ = eng.QueryWorld("ru")

	// --- 7. queries_actions.go ---
	nilEng.RegisterActionProvider("x", func(*Engine, string, ActionHubContext) []ActionSpec { return nil })
	eng.RegisterActionProvider("", func(*Engine, string, ActionHubContext) []ActionSpec { return nil })
	eng.RegisterActionProvider("x", nil)
	eng.RegisterActionProvider("v450:custom", func(*Engine, string, ActionHubContext) []ActionSpec {
		return []ActionSpec{{ID: "first_spec", Category: ActionCatCareer}}
	})
	eng.RegisterActionProvider("v450:custom", func(*Engine, string, ActionHubContext) []ActionSpec {
		return []ActionSpec{
			{ID: "bad_cat", Category: ActionCategoryID("invalid_cat")},
			{ID: "queued_spec", Category: ActionCatCareer, Kind: ActionKindCommand, Command: &kernel.CommandEnvelope{Type: CmdRunCampaign}},
		}
	})
	hubEN := eng.QueryActionsHub("en", ActionHubContext{QueuedCommandTypes: map[string]int{CmdRunCampaign: 3}})
	hubRU := eng.QueryActionsHub("ru", ActionHubContext{QueuedCommandTypes: map[string]int{CmdRunCampaign: 3}})
	foundQueued := false
	for _, cat := range hubEN.Categories {
		for _, act := range cat.Actions {
			if act.ID == "queued_spec" && act.Status == wire.ActionStatusInProgress && act.DurationMonths == 3 {
				foundQueued = true
			}
		}
	}
	if !foundQueued || len(hubRU.Categories) == 0 {
		t.Fatalf("expected queued_spec in_progress in ActionsHub")
	}

	// --- 8. queries_social.go ---
	ws.ActiveActorID = 0
	if sv0 := eng.QuerySocial("en"); len(sv0.Contacts) != 0 {
		t.Fatal("expected empty QuerySocial for ActiveActorID=0")
	}
	ws.ActiveActorID = origActor
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: nycID, Kind: kernel.RelFriend, Strength: 50}) // non-person skipped
	spEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:sp_soc", Alive: true})
	_ = kernel.SetComponent(spEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 33, ResidenceCityID: nycID, ResidenceCountryID: pc.ResidenceCountryID,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: "bisexual",
	})
	spRel := kernel.Relation{From: actor.ID, To: spEnt.ID, Kind: kernel.RelSpouse, Strength: 80, Tags: []string{"mode:" + modern.RelModeOpen}}
	modern.SetRelationStage(&spRel, modern.StageSeparated, ws.Clock.Tick)
	ws.Graph.Add(spRel)
	flEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:fl_soc", Alive: true})
	_ = kernel.SetComponent(flEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCityID: nycID, ResidenceCountryID: pc.ResidenceCountryID,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: "bisexual",
	})
	_ = ws.Ledger.Mint(ws.Clock.Tick, flEnt.ID, cc.Currency, 40_000_000, "test:affluent_npc")
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: flEnt.ID, Kind: kernel.RelFling, Strength: 55})
	ws.Contracts.Add(kernel.Contract{Kind: "alimony", Payer: actor.ID, Payee: spEnt.ID, Resource: cc.Currency, Amount: 50_000, Active: true})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, modern.SocialProfileComponent{
		ActiveIVF:       &modern.IVFCycleState{MonthsLeft: 3},
		ActiveSurrogacy: &modern.SurrogacyState{MonthsLeft: 5},
		ActiveAdoption:  &modern.AdoptionState{MonthsLeft: 4},
	})
	sv := eng.QuerySocial("en")
	if sv.ActiveIVFMonthsLeft != 3 || sv.ActiveSurrogacyMonthsLeft != 5 || sv.ActiveAdoptionMonthsLeft != 4 {
		t.Fatalf("QuerySocial IVF=%d Surr=%d Adopt=%d", sv.ActiveIVFMonthsLeft, sv.ActiveSurrogacyMonthsLeft, sv.ActiveAdoptionMonthsLeft)
	}
}
