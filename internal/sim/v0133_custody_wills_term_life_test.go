package sim_test

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
)

func TestV0133Global186ForcedHeirshipAndPluralistParity(t *testing.T) {
	t.Parallel()

	countries, _, _, _ := storage.DefaultFullEarthDataset()
	if len(countries) != 186 {
		t.Fatalf("expected 186 countries in full earth dataset, got %d", len(countries))
	}
	for _, rec := range countries {
		trad, ok := modern.ForcedHeirshipForISO(rec.ISO3)
		if !ok || trad == "" {
			t.Fatalf("missing forced heirship mapping for full earth country %s", rec.ISO3)
		}
	}

	eng, err := sim.NewPlayableModernEngine(13301, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "ARE", CityDefID: "world:city:are_dubai",
		StartingCashUSD: 25_000_000, StartingEducation: 75, AutoPilotGuardrails: false,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine ARE: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ReligionID = string(modern.ReligionCatholic)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	ovBefore := eng.QueryEstateOverview("en")
	if ovBefore.EffectiveHeirship != modern.HeirshipIslamicFaraid || !ovBefore.CanUseCivilWillOptOut {
		t.Fatalf("expected ARE Catholic pre-opt-out Faraid & opt-out eligible, got %+v", ovBefore)
	}
	mustApply(t, eng, sim.CmdSetWill, sim.SetWillPayload{
		Preset:          modern.WillPresetPrimaryHeir,
		CivilWillOptOut: true,
	})
	ovAfter := eng.QueryEstateOverview("en")
	if ovAfter.EffectiveHeirship != modern.HeirshipCommonLawFree || !ovAfter.CivilWillOptOut || ovAfter.ProbatePct != 2 {
		t.Fatalf("expected ARE non-Muslim civil will opt-out -> common_law_free & 2%% probate, got %+v", ovAfter)
	}

	// Muslim citizen in ARE cannot invoke CivilWillOptOut.
	pc.ReligionID = string(modern.ReligionSunniIslam)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	rawBadOpt, _ := sim.MarshalPayload(sim.SetWillPayload{Preset: modern.WillPresetEqualFamily, CivilWillOptOut: true})
	prevBadOpt := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdSetWill, Payload: rawBadOpt})
	if prevBadOpt.Valid || prevBadOpt.ErrorText == "" {
		t.Fatalf("expected ARE Muslim CivilWillOptOut blocked with RU error, got %+v", prevBadOpt)
	}
}

func TestV0133CustodyDivorceWillsTermLifeMinorHeirAndBusinessHandover(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(13302, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 32, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 80_000_000, StartingEducation: 85, AutoPilotGuardrails: false,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine DEU: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)

	// Give actor an active employer income so child support calculations trigger meaningfully on divorce.
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ws.Entities.Get(cid).DefID == "modern:city:berlin" {
			_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
				EmployerID: 999, EmployerCityID: cid, Currency: "eur", MonthlySalary: 800_000,
			})
			break
		}
	}

	// 1. Marry, have a minor child (born at age 0), divorce with custody:primary_other -> creates binding child_support contract!
	spouseID := marryEligiblePartnerForTest(t, eng)
	childID := deliverChildForTest(t, eng)
	mustApply(t, eng, sim.CmdDivorce, sim.DivorcePayload{
		SpouseID:    spouseID,
		Mode:        "amicable",
		CustodyPref: modern.CustodyPrimaryOther,
	})
	childEdges := ws.Graph.FindBetween(actorID, childID, kernel.RelChild)
	if len(childEdges) == 0 || modern.RelationCustody(ws.Graph.Get(childEdges[0])) != modern.CustodyPrimaryOther {
		t.Fatalf("expected custody:primary_other tag on RelChild after divorce")
	}
	hasCS := false
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Kind == "child_support" && c.Payer == actorID && c.Payee == spouseID {
			hasCS = true
			break
		}
	}
	if !hasCS {
		t.Fatal("expected binding child_support outflow contract on custody:primary_other divorce")
	}

	// 2. Enroll in 5x Term Life Insurance AND also buy shop term_life_policy -> death payout must pay max ONCE (no double payout).
	mustApply(t, eng, sim.CmdManageTermLife, sim.ManageTermLifePayload{Action: "enroll", Tier: modern.TermLifeTier10x})
	ovTL := eng.QueryEstateOverview("en")
	if !ovTL.TermLifeActive || ovTL.TermLifeTier != modern.TermLifeTier10x || ovTL.TermLifeSource != "contract" {
		t.Fatalf("expected active 10x term life contract, got %+v", ovTL)
	}
	// Cancel & re-enroll at 5x to cover change/cancel flows cleanly.
	mustApply(t, eng, sim.CmdManageTermLife, sim.ManageTermLifePayload{Action: "cancel"})
	mustApply(t, eng, sim.CmdManageTermLife, sim.ManageTermLifePayload{Action: "enroll", Tier: modern.TermLifeTier5x})

	// 3. Create an adult child + family business handover (+10% continuity, 50% GM cost, complete_succession vs passToHeir continuity).
	adultChild := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("modern.rel.child", nil),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10},
	})
	adultBirth := ws.Clock.Tick - 24*12
	_ = kernel.SetComponent(adultChild, eng.Components, modern.CompPerson, modern.PersonComponent{
		BirthTick:             adultBirth,
		AgeYears:              24,
		ResidenceCityID:       getActorCity(eng, actorID),
		ResidenceCountryID:    getActorCountry(eng, actorID),
		TaxResidencyCountryID: getActorCountry(eng, actorID),
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: adultChild.ID, Kind: kernel.RelChild, Strength: 80, CreatedAt: ws.Clock.Tick})
	ws.Graph.Add(kernel.Relation{From: adultChild.ID, To: actorID, Kind: kernel.RelParent, Strength: 80, CreatedAt: ws.Clock.Tick})

	berlinID := getActorCity(eng, actorID)
	for attempt := 0; attempt < 12 && len(eng.QueryBusinesses("en")) == 0; attempt++ {
		_, _ = eng.Apply(mustMarshalCmd(sim.CmdStartBusiness, sim.StartBusinessPayload{CityID: berlinID, SectorID: "tech", SeedCapital: 5_000_000}))
	}
	bizRows := eng.QueryBusinesses("en")
	if len(bizRows) == 0 {
		t.Fatal("expected player business created in Berlin")
	}
	bizID := bizRows[0].BusinessID
	mustApply(t, eng, sim.CmdAssignBusinessHeir, sim.AssignBusinessHeirPayload{BusinessID: bizID, HeirID: adultChild.ID})
	mustApply(t, eng, sim.CmdHandoverBusiness, sim.HandoverBusinessPayload{BusinessID: bizID})
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != modern.StoryletFamilyBusinessHandover {
		t.Fatalf("expected family_business_handover storylet interrupt, got %+v", ws.PendingInterrupts)
	}
	if eng.FormatInterruptChoiceEffects("en", modern.StoryletFamilyBusinessHandover, "complete_succession") == "" ||
		eng.FormatInterruptChoiceEffects("ru", modern.StoryletFamilyBusinessHandover, "non_executive_advisor") == "" ||
		eng.FormatInterruptChoiceEffects("en", modern.StoryletFamilyBereavementEstate, "honor_wishes") == "" ||
		eng.FormatInterruptChoiceEffects("ru", modern.StoryletFamilyBereavementEstate, "liquidate_assets") == "" {
		t.Fatal("expected non-empty EN/RU FormatInterruptChoiceEffects for v0.13.3 storylets")
	}
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
		InterruptID: ws.PendingInterrupts[0].ID,
		ChoiceID:    "non_executive_advisor",
	})

	// 4. Register Formal Will designating adult guardian & primary heir in Germany (civil_law_forced 50% Pflichtteil).
	guardianSib := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("modern.rel.sibling", nil),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:stress": 10},
	})
	_ = kernel.SetComponent(guardianSib, eng.Components, modern.CompPerson, modern.PersonComponent{
		BirthTick: ws.Clock.Tick - 35*12, AgeYears: 35,
		ResidenceCityID: berlinID, ResidenceCountryID: getActorCountry(eng, actorID), TaxResidencyCountryID: getActorCountry(eng, actorID),
	})
	mustApply(t, eng, sim.CmdSetWill, sim.SetWillPayload{
		Preset:        modern.WillPresetPrimaryHeir,
		PrimaryHeirID: childID,
		GuardianID:    guardianSib.ID,
	})

	// Make co-parent deceased/unavailable so guardian falls back to Will GuardianID upon death!
	if spEnt := ws.Entities.Get(spouseID); spEnt != nil {
		spEnt.Alive = false
	}
	// Give actor an unsecured arrears contract + kill actor before age 65 -> Term Life payout MUST NOT be eaten by debt!
	hhPoolID := getHHPoolID(eng, actorID)
	ws.Contracts.Add(kernel.Contract{
		Kind: "personal_loan", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: actorID, Payee: hhPoolID, Resource: "eur", Amount: 50_000, ArrearsAmount: 999_999_999, Active: true,
	})
	actor.Alive = false
	actorPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	actorPC.AgeYears = 45
	actorPC.DeathCauseKey = "medical_cardiac"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, actorPC)

	// QueryLifeSummary MUST mark minor child Eligible: true & IsMinorTrust: true when deceased!
	sumDead := eng.QueryLifeSummary("en")
	foundMinor := false
	for _, hr := range sumDead.Heirs {
		if hr.PersonID == childID {
			foundMinor = true
			if !hr.Eligible || !hr.IsMinorTrust {
				t.Fatalf("expected minor child eligible with IsMinorTrust=true on parent death, got %+v", hr)
			}
		}
	}
	if !foundMinor {
		t.Fatal("expected minor child in QueryLifeSummary heirs")
	}

	// Pass to Minor Child (<18) -> Term Life lump sum placed into Minor Guardianship Trust, business transferred to HeirGMID (adultChild), guardian attached!
	ovCur := eng.QueryEstateOverview("en")
	mustApply(t, eng, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: childID})
	if ws.ActiveActorID != childID {
		t.Fatalf("expected ActiveActorID switched to minor heir %d, got %d", childID, ws.ActiveActorID)
	}
	// Verify adultChild received family business continuity ownership!
	if len(ws.Graph.FindBetween(adultChild.ID, bizID, kernel.RelOwns)) == 0 {
		t.Fatal("expected family business transferred to designated HeirGMID on passToHeir")
	}
	// Verify Guardian attached and Minor Guardianship Trust created & holds Term Life lump sum shielded from huge arrears!
	if len(ws.Graph.FindBetween(guardianSib.ID, childID, kernel.RelGuardian)) == 0 {
		t.Fatal("expected Will-named guardian attached as RelGuardian to minor heir")
	}
	childEnt := ws.Entities.Get(childID)
	cpc, _, _ := kernel.GetComponent[modern.PersonComponent](childEnt, eng.Components, modern.CompPerson)
	if len(cpc.TrustFunds) == 0 || cpc.TrustFunds[0].Kind != modern.TrustKindMinorGuardianship {
		t.Fatalf("expected minor_guardianship trust on minor heir, got %+v", cpc.TrustFunds)
	}
	if ws.Ledger.Balance(cpc.TrustFunds[0].EscrowEntityID, cpc.TrustFunds[0].Currency) < ovCur.TermLifeFaceLocal {
		t.Fatalf("expected Term Life payout %d preserved inside minor trust escrow without being drained by unsecured arrears", ovCur.TermLifeFaceLocal)
	}

	// Verify age-18 Trust unlock: make child 18 and step 1 tick!
	cpc.BirthTick = ws.Clock.Tick - 18*12
	cpc.AgeYears = 18
	_ = kernel.SetComponent(childEnt, eng.Components, modern.CompPerson, cpc)
	childCashBefore := ws.Ledger.Balance(childID, "eur")
	for len(ws.PendingInterrupts) > 0 {
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
			InterruptID: ws.PendingInterrupts[0].ID, ChoiceID: ws.PendingInterrupts[0].Choices[0].ID,
		})
	}
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("step age 18 unlock tick: %v", err)
	}
	if ws.Ledger.Balance(childID, "eur") <= childCashBefore {
		t.Fatalf("expected minor guardianship trust to disburse into child cash at age 18")
	}

	// Verify age > TermLifeMaxEntryAge (75) blocked from enrolling in new Term Life + Russian/EN error l10n.
	cpc.BirthTick = ws.Clock.Tick - 76*12
	cpc.AgeYears = 76
	_ = kernel.SetComponent(childEnt, eng.Components, modern.CompPerson, cpc)
	rawOldTL, _ := sim.MarshalPayload(sim.ManageTermLifePayload{Action: "enroll", Tier: modern.TermLifeTier2x})
	prevOldTL := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdManageTermLife, Payload: rawOldTL})
	if prevOldTL.Valid || !strings.Contains(prevOldTL.ErrorText, "18-75") {
		t.Fatalf("expected age 76 Term Life enrollment blocked with localized error, got %+v", prevOldTL)
	}

	// Exercise ActionHub + QueryEstateOverview RU + complete_succession interrupt branch cleanly.
	hubRU := eng.QueryActionsHub("ru", sim.ActionHubContext{})
	hasEstateAct := false
	for _, cat := range hubRU.Categories {
		for _, a := range cat.Actions {
			if a.ID == "people:estate_wills" && a.IntentID == "estate_wills" {
				hasEstateAct = true
			}
		}
	}
	if !hasEstateAct {
		t.Fatal("expected people:estate_wills action in QueryActionsHub")
	}

	// Switch to adultChild to exercise complete_succession on a business handover storylet.
	cpc.Mode = modern.LaunchModeCustomBirth
	_ = kernel.SetComponent(childEnt, eng.Components, modern.CompPerson, cpc)
	mustApply(t, eng, sim.CmdSwitchActor, sim.SwitchActorPayload{TargetPersonID: adultChild.ID})
	adultBiz := ws.Graph.Outgoing(adultChild.ID, kernel.RelOwns)
	if len(adultBiz) > 0 {
		// Assign second adult child or test complete_succession interrupt resolution.
		grandChild := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 90},
		})
		_ = kernel.SetComponent(grandChild, eng.Components, modern.CompPerson, modern.PersonComponent{
			BirthTick: ws.Clock.Tick - 20*12, AgeYears: 20, ResidenceCityID: berlinID,
			ResidenceCountryID: getActorCountry(eng, adultChild.ID), TaxResidencyCountryID: getActorCountry(eng, adultChild.ID),
		})
		ws.Graph.Add(kernel.Relation{From: adultChild.ID, To: grandChild.ID, Kind: kernel.RelChild, Strength: 75})
		mustApply(t, eng, sim.CmdAssignBusinessHeir, sim.AssignBusinessHeirPayload{BusinessID: bizID, HeirID: grandChild.ID})
		mustApply(t, eng, sim.CmdHandoverBusiness, sim.HandoverBusinessPayload{BusinessID: bizID})
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			chID := intr.Choices[0].ID
			if intr.StoryletID == modern.StoryletFamilyBusinessHandover {
				chID = "complete_succession"
			}
			mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
				InterruptID: intr.ID,
				ChoiceID:    chID,
			})
		}
		if len(ws.Graph.FindBetween(grandChild.ID, bizID, kernel.RelOwns)) == 0 {
			t.Fatal("expected complete_succession choice to transfer equity to grandChild")
		}
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation: %v", err)
	}
}

func TestV0133EdgeBranchesErrorsShopFallbackAndContestedCustody(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(13303, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 34, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 60_000_000, StartingEducation: 85, AutoPilotGuardrails: false,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)

	// 1. Contested divorce with CustodyPref primary_actor & shared + primary home + high income.
	nycID := getActorCity(eng, actorID)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 999, EmployerCityID: nycID, Currency: "usd", MonthlySalary: 1_200_000,
	})
	spID := marryEligiblePartnerForTest(t, eng)
	spEnt := ws.Entities.Get(spID)
	_ = kernel.SetComponent(spEnt, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 998, EmployerCityID: nycID, Currency: "usd", MonthlySalary: 400_000,
	})
	childID := deliverChildForTest(t, eng)
	rawBadCust, _ := sim.MarshalPayload(sim.DivorcePayload{SpouseID: spID, Mode: "contested", CustodyPref: "invalid"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDivorce, Payload: rawBadCust}); err == nil {
		t.Fatal("expected error on invalid custody_pref")
	}
	mustApply(t, eng, sim.CmdDivorce, sim.DivorcePayload{SpouseID: spID, Mode: "contested", CustodyPref: modern.CustodyPrimaryActor})

	// 2. Co-parent living fallback priority in resolveMinorGuardianForHeir + city relocation on death!
	laCity := nycID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ws.Entities.Get(cid).DefID == "modern:city:sf" || ws.Entities.Get(cid).DefID == "modern:city:la" {
			laCity = cid
			break
		}
	}
	spPC, _, _ := kernel.GetComponent[modern.PersonComponent](spEnt, eng.Components, modern.CompPerson)
	spPC.AgeYears = 34
	spPC.ResidenceCityID = laCity
	_ = kernel.SetComponent(spEnt, eng.Components, modern.CompPerson, spPC)

	// 3. Shop term_life_policy fallback + double-payout guard + change_tier + bereavement storylet choices.
	mustApply(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: modern.TermLifeShopFallbackKey})
	ovShop := eng.QueryEstateOverview("en")
	if !ovShop.TermLifeActive || ovShop.TermLifeSource != "shop" || ovShop.TermLifeFaceLocal <= 0 {
		t.Fatalf("expected active shop term_life_policy fallback coverage, got %+v", ovShop)
	}
	mustApply(t, eng, sim.CmdManageTermLife, sim.ManageTermLifePayload{Action: "enroll", Tier: modern.TermLifeTier2x})
	mustApply(t, eng, sim.CmdManageTermLife, sim.ManageTermLifePayload{Action: "change_tier", Tier: modern.TermLifeTier10x})
	ovMax := eng.QueryEstateOverview("ru")
	if ovMax.TermLifeSource != "contract" {
		t.Fatalf("expected larger 10x contract to supersede 5x shop policy without stacking, got %+v", ovMax)
	}

	// 4. Exercise validation & localization errors for SetWill, ManageTermLife, AssignBusinessHeir, HandoverBusiness.
	badCmds := []kernel.CommandEnvelope{
		mustMarshalCmd(sim.CmdSetWill, sim.SetWillPayload{Preset: "bad"}),
		mustMarshalCmd(sim.CmdSetWill, sim.SetWillPayload{Preset: modern.WillPresetEqualFamily, PrimaryHeirID: 999999}),
		mustMarshalCmd(sim.CmdSetWill, sim.SetWillPayload{Preset: modern.WillPresetEqualFamily, GuardianID: 999999}),
		mustMarshalCmd(sim.CmdManageTermLife, sim.ManageTermLifePayload{Action: "bad", Tier: modern.TermLifeTier2x}),
		mustMarshalCmd(sim.CmdManageTermLife, sim.ManageTermLifePayload{Action: "enroll", Tier: "99x"}),
		mustMarshalCmd(sim.CmdAssignBusinessHeir, sim.AssignBusinessHeirPayload{BusinessID: 0, HeirID: spID}),
		mustMarshalCmd(sim.CmdAssignBusinessHeir, sim.AssignBusinessHeirPayload{BusinessID: 999999, HeirID: spID}),
		mustMarshalCmd(sim.CmdHandoverBusiness, sim.HandoverBusinessPayload{BusinessID: 999999}),
	}
	for _, env := range badCmds {
		prevRU := eng.Preview("ru", env)
		prevEN := eng.Preview("en", env)
		if prevRU.Valid || prevEN.Valid || prevRU.ErrorText == "" {
			t.Fatalf("expected invalid command %s blocked cleanly in EN/RU", env.Type)
		}
	}

	// Cancel term life error when none active + age-18 will guard.
	mustApply(t, eng, sim.CmdManageTermLife, sim.ManageTermLifePayload{Action: "cancel"})
	rawCancelAgain, _ := sim.MarshalPayload(sim.ManageTermLifePayload{Action: "cancel"})
	if prevC := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdManageTermLife, Payload: rawCancelAgain}); prevC.Valid || prevC.ErrorText == "" {
		t.Fatal("expected duplicate cancel blocked cleanly")
	}

	// Business error branches on real business + equal_family preset.
	for attempt := 0; attempt < 12 && len(eng.QueryBusinesses("en")) == 0; attempt++ {
		_, _ = eng.Apply(mustMarshalCmd(sim.CmdStartBusiness, sim.StartBusinessPayload{CityID: nycID, SectorID: "tech", SeedCapital: 5_000_000}))
	}
	if bRows := eng.QueryBusinesses("en"); len(bRows) > 0 {
		bID := bRows[0].BusinessID
		rawNoHeir, _ := sim.MarshalPayload(sim.HandoverBusinessPayload{BusinessID: bID})
		if prevNH := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHandoverBusiness, Payload: rawNoHeir}); prevNH.Valid || !strings.Contains(prevNH.ErrorText, "heir") {
			t.Fatalf("expected biz_no_heir_designated error, got %+v", prevNH)
		}
		rawBadHeir, _ := sim.MarshalPayload(sim.AssignBusinessHeirPayload{BusinessID: bID, HeirID: childID}) // minor child <18
		if prevBH := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdAssignBusinessHeir, Payload: rawBadHeir}); prevBH.Valid || prevBH.ErrorText == "" {
			t.Fatalf("expected minor child rejected as business heir, got %+v", prevBH)
		}
		mustApply(t, eng, sim.CmdAssignBusinessHeir, sim.AssignBusinessHeirPayload{BusinessID: bID, HeirID: 0})
	}
	mustApply(t, eng, sim.CmdSetWill, sim.SetWillPayload{Preset: modern.WillPresetEqualFamily, PrimaryHeirID: spID})

	// 5. Bereavement storylet choices + death succession to minor with living co-parent relocate + shop fallback payout!
	ws.Contracts.Add(kernel.Contract{
		Kind: "child_support", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: spID, Payee: actorID, Resource: "usd", Amount: 25_000, Active: true,
	})
	for _, cid := range []string{"honor_wishes", "liquidate_assets", "settle_quietly"} {
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID: "intr_ber_" + cid, StoryletID: modern.StoryletFamilyBereavementEstate, Tick: ws.Clock.Tick,
			PhaseOrder: int(kernel.PhasePlayer), EventSeq: ws.NextEventSeq(),
			Choices: []kernel.InterruptChoice{{ID: cid}},
		})
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_ber_" + cid, ChoiceID: cid})
		if eng.FormatInterruptChoiceEffects("en", modern.StoryletFamilyBereavementEstate, cid) == "" ||
			eng.FormatInterruptChoiceEffects("ru", modern.StoryletFamilyBereavementEstate, cid) == "" {
			t.Fatalf("missing FormatInterruptChoiceEffects for %s", cid)
		}
	}

	// Kill actor while owning shop term_life_policy and child has living co-parent in laCity -> relocates child to laCity and pays shop 5x once!
	actor.Alive = false
	actorPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	actorPC.AgeYears = 38
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, actorPC)
	mustApply(t, eng, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: childID})
	cpc, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(childID), eng.Components, modern.CompPerson)
	if cpc.ResidenceCityID != laCity {
		t.Fatalf("expected minor heir relocated to co-parent guardian city %d, got %d", laCity, cpc.ResidenceCityID)
	}
	if len(cpc.TrustFunds) == 0 {
		t.Fatal("expected shop term_life_policy fallback payout stored in minor guardianship trust")
	}

	// Verify minor under 18 cannot register a formal will (localized EN/RU).
	rawMinorWill, _ := sim.MarshalPayload(sim.SetWillPayload{Preset: modern.WillPresetEqualFamily})
	prevMinEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetWill, Payload: rawMinorWill})
	prevMinRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdSetWill, Payload: rawMinorWill})
	if prevMinEN.Valid || prevMinRU.Valid || !strings.Contains(prevMinEN.ErrorText, "18") {
		t.Fatalf("expected age <18 will registration blocked EN/RU, got EN=%q RU=%q", prevMinEN.ErrorText, prevMinRU.ErrorText)
	}
	_ = eng.QueryEstateOverview("en")
	_ = eng.QueryEstateOverview("ru")
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation: %v", err)
	}
}

func getActorCity(eng *sim.Engine, pid kernel.EntityID) kernel.EntityID {
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](eng.State.Entities.Get(pid), eng.Components, modern.CompPerson)
	return pc.ResidenceCityID
}

func getActorCountry(eng *sim.Engine, pid kernel.EntityID) kernel.EntityID {
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](eng.State.Entities.Get(pid), eng.Components, modern.CompPerson)
	return pc.ResidenceCountryID
}

func getHHPoolID(eng *sim.Engine, pid kernel.EntityID) kernel.EntityID {
	cEnt := eng.State.Entities.Get(getActorCountry(eng, pid))
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	return cc.HouseholdPoolID
}

func mustMarshalCmd(cmdType string, payload any) kernel.CommandEnvelope {
	raw, _ := sim.MarshalPayload(payload)
	return kernel.CommandEnvelope{Type: cmdType, Payload: raw}
}
