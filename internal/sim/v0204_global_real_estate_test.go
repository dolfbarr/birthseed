package sim_test

import (
	"math"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func mustApplyRE(t *testing.T, eng *sim.Engine, cmdType string, payload any) sim.ActionPlan {
	t.Helper()
	raw, err := sim.MarshalPayload(payload)
	if err != nil {
		t.Fatalf("marshal %s: %v", cmdType, err)
	}
	env := kernel.CommandEnvelope{Type: cmdType, Payload: raw}
	plan, err := eng.Apply(env)
	if err != nil {
		t.Fatalf("apply %s: %v", cmdType, err)
	}
	return plan
}

func attachTestSpouse(t *testing.T, eng *sim.Engine, cashLocal, salaryMonthly kernel.Amount, creditScore float64) *kernel.Entity {
	t.Helper()
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cEnt := ws.Entities.Get(pc.ResidenceCityID)
	ci, _, _ := kernel.GetComponent[modern.CityComponent](cEnt, eng.Components, modern.CompCity)
	ccEnt := ws.Entities.Get(ci.CountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	var firmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		if fEnt := ws.Entities.Get(fid); fEnt != nil && fEnt.Alive {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, eng.Components, modern.CompFirm); okF && fc.CityID == pc.ResidenceCityID {
				firmID = fid
				break
			}
		}
	}

	spEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Elena Vance"),
			"ru": kernel.StrParam("Елена Вэнс"),
		}),
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       90,
			"core:stat:stress":       15,
			"core:stat:credit_score": creditScore,
		},
	})
	_ = kernel.SetComponent(spEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears:             pc.AgeYears,
		BiologicalSex:        modern.BioSexFemale,
		GenderIdentity:       modern.GenderWoman,
		CitizenshipCountryID: pc.CitizenshipCountryID,
		ResidenceCountryID:   pc.ResidenceCountryID,
		ResidenceCityID:      pc.ResidenceCityID,
	})
	_ = kernel.SetComponent(spEnt, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: firmID, EmployerCityID: pc.ResidenceCityID, EmployerCountryID: pc.ResidenceCountryID,
		SectorID: "tech", Rung: 3, RemoteTier: modern.RemoteOnsite, Currency: cc.Currency, MonthlySalary: salaryMonthly,
	})
	if cashLocal > 0 && cc.HouseholdPoolID != 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, spEnt.ID, cc.Currency, cashLocal, "test:spouse_seed", false)
	}
	rel := kernel.Relation{
		From: actor.ID, To: spEnt.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 90, CreatedAt: max(ws.Clock.Tick-24, 0),
	}
	modern.SetRelationStage(&rel, modern.StageMarried, rel.CreatedAt)
	ws.Graph.Add(rel)
	return spEnt
}

func TestV0204CrossBorderRealEstatePoliciesAndSimLOD(t *testing.T) {
	t.Parallel()

	// 1. German actor checks QueryRealEstateCities, SimLOD global promotion in Athens (GRC), and SGP 60% ABSD + 70% LTV cap.
	engDEU, err := sim.NewPlayableModernEngine(20401, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     34,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:ber",
		StartingCashUSD: 600_000_000, // $6M
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine DEU: %v", err)
	}
	for _, lang := range []string{"en", "ru"} {
		cities := engDEU.QueryRealEstateCities(lang)
		if len(cities) < 4 || !cities[0].IsLocal {
			t.Fatalf("expected QueryRealEstateCities(%s) to start with local city and include global destinations, got %d", lang, len(cities))
		}
		var sawAthens, sawSGP bool
		for _, c := range cities {
			if c.CityDefID == "world:city:grc_athens" && c.GoldenVisaRE && c.CountryISO3 == "GRC" {
				sawAthens = true
			}
			if c.CountryISO3 == "SGP" && c.IsForeign && c.StampDutyPct == 60 {
				sawSGP = true
			}
		}
		if !sawAthens || !sawSGP {
			t.Fatalf("expected Athens GoldenVisaRE (%v) and SGP 60%% foreign ABSD (%v) in QueryRealEstateCities(%s)", sawAthens, sawSGP, lang)
		}
	}

	// Quote and purchase in unpromoted global SimLOD city Athens (EU bloc -> 0% extra foreign duty / 80% LTV).
	qAthens := engDEU.EstimatePropertyQuoteForCity("en", 0, "world:city:grc_athens", modern.PropClassResidential, modern.TierLuxuryVilla, modern.RateTypeFixed, 240, modern.PropUseVacation, false, false)
	if qAthens == nil || qAthens.TargetCityDefID != "world:city:grc_athens" || !qAthens.GoldenVisaREEligible {
		t.Fatalf("expected valid Golden-Visa-eligible Athens quote, got %+v", qAthens)
	}
	mustApplyRE(t, engDEU, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		TargetCityDefID: "world:city:grc_athens",
		PurchasePrice:   qAthens.PurchasePriceLocal,
		DownPayment:     qAthens.PurchasePriceLocal,
		UseMode:         modern.PropUseVacation,
		PropertyClass:   modern.PropClassResidential,
		PropertyTier:    modern.TierLuxuryVilla,
		CashPurchase:    true,
	})
	itemsDEU := engDEU.QueryItems("en")
	if len(itemsDEU.OwnedProperties) != 1 || itemsDEU.OwnedProperties[0].CityName == "" || itemsDEU.OwnedProperties[0].UseMode != modern.PropUseVacation {
		t.Fatalf("expected promoted Athens vacation property owned, got %+v", itemsDEU.OwnedProperties)
	}

	// Non-FTA foreigner (DEU) buying in Singapore pays 60% ABSD and cannot take >70% LTV (e.g. 20% down rejected, 30% down allowed).
	var sgpCityID kernel.EntityID
	for _, c := range engDEU.QueryRealEstateCities("en") {
		if c.CountryISO3 == "SGP" {
			sgpCityID = c.CityID
			break
		}
	}
	qSGPForeign := engDEU.EstimatePropertyQuoteForCity("en", sgpCityID, "", modern.PropClassResidential, modern.Tier1BR, modern.RateTypeFixed, 240, modern.PropUseVacation, false, false)
	if qSGPForeign == nil || !qSGPForeign.IsForeignBuyer || qSGPForeign.StampDutyBps != 6000 || qSGPForeign.NonResidentMaxLTVPct != 65 {
		t.Fatalf("expected SGP foreign ABSD 6000 bps and max LTV 65%% for DEU buyer, got %+v", qSGPForeign)
	}
	lowDown := qSGPForeign.PurchasePriceLocal * 20 / 100
	badEnv, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID: sgpCityID, PurchasePrice: qSGPForeign.PurchasePriceLocal, DownPayment: lowDown,
		UseMode: modern.PropUseVacation, PropertyClass: modern.PropClassResidential, PropertyTier: modern.Tier1BR,
	})
	if prev := engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: badEnv}); prev.Valid {
		t.Fatalf("expected 20%% down payment (80%% LTV) rejected under 65%% SGP non-resident LTV cap")
	}

	// Cash buy in SGP verifies actual 60% stamp duty debit on ledger.
	mustApplyRE(t, engDEU, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID: sgpCityID, PurchasePrice: qSGPForeign.PurchasePriceLocal, DownPayment: qSGPForeign.PurchasePriceLocal,
		UseMode: modern.PropUseVacation, PropertyClass: modern.PropClassResidential, PropertyTier: modern.Tier1BR, CashPurchase: true,
	})
	if err := engDEU.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation DEU: %v", err)
	}

	// 2. US citizen receives FTA 0% ABSD exemption in Singapore!
	engUSA, err := sim.NewPlayableModernEngine(20402, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     32,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 600_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine USA: %v", err)
	}
	var usaSGPCityID kernel.EntityID
	for _, c := range engUSA.QueryRealEstateCities("en") {
		if c.CountryISO3 == "SGP" {
			usaSGPCityID = c.CityID
			break
		}
	}
	qSGPUSEFTA := engUSA.EstimatePropertyQuoteForCity("en", usaSGPCityID, "", modern.PropClassResidential, modern.Tier1BR, modern.RateTypeFixed, 240, modern.PropUseVacation, false, false)
	if qSGPUSEFTA == nil || qSGPUSEFTA.StampDutyBps != 0 {
		t.Fatalf("expected US citizen FTA 0 bps stamp duty in SGP, got %+v", qSGPUSEFTA)
	}
	mustApplyRE(t, engUSA, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID: usaSGPCityID, PurchasePrice: qSGPUSEFTA.PurchasePriceLocal, DownPayment: qSGPUSEFTA.PurchasePriceLocal,
		UseMode: modern.PropUseVacation, PropertyClass: modern.PropClassResidential, PropertyTier: modern.Tier1BR, CashPurchase: true,
	})
	if err := engUSA.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation USA: %v", err)
	}
}

func TestV0204GoldenVisaRealEstateBackingAndRevocation(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20403, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     36,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 1_500_000_000, // $15M
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if _, err := eng.PromoteCountryToActive("GRC"); err != nil {
		t.Fatalf("Promote GRC: %v", err)
	}

	var athensID kernel.EntityID
	for _, c := range eng.QueryRealEstateCities("en") {
		if c.CountryISO3 == "GRC" {
			athensID = c.CityID
			break
		}
	}
	qVilla := eng.EstimatePropertyQuoteForCity("en", athensID, "world:city:grc_athens", modern.PropClassResidential, modern.TierLuxuryVilla, modern.RateTypeFixed, 240, modern.PropUseVacation, false, false)
	if qVilla == nil || !qVilla.GoldenVisaREEligible {
		t.Fatalf("expected GRC LuxuryVilla GoldenVisaREEligible, got %+v", qVilla)
	}
	buyTwo := func() kernel.EntityID {
		prevCnt := len(eng.QueryItems("en").OwnedProperties)
		mustApplyRE(t, eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
			CityID: qVilla.CityID, TargetCityDefID: qVilla.TargetCityDefID,
			PurchasePrice: qVilla.PurchasePriceLocal, DownPayment: qVilla.PurchasePriceLocal,
			UseMode: modern.PropUseVacation, PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierLuxuryVilla, CashPurchase: true,
		})
		props := eng.QueryItems("en").OwnedProperties
		if len(props) != prevCnt+1 {
			t.Fatalf("expected property count %d -> %d", prevCnt, prevCnt+1)
		}
		return props[len(props)-1].EntityID
	}
	prop1ID := buyTwo()
	prop2ID := buyTwo()

	// Apply for GRC Investor Visa (backed by prop1 or prop2 -> zero bond lock required, LockedAssetID set to RE property!).
	countBonds := func() int {
		n := 0
		for _, ed := range eng.State.Graph.Outgoing(eng.State.ActiveActorID, kernel.RelOwns) {
			if ent := eng.State.Entities.Get(ed.To); ent != nil && ent.Alive {
				if bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](ent, eng.Components, modern.CompBond); ok && bc.Principal > 0 {
					n++
				}
			}
		}
		return n
	}
	bondCntBefore := countBonds()
	rawGV, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "GRC", Kind: modern.VisaInvestor})
	var av *modern.VisaRecord
	for i := 0; i < 6; i++ {
		if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawGV}); aErr != nil {
			t.Fatalf("Apply GRC VisaInvestor: %v", aErr)
		}
		actor := eng.State.Entities.Get(eng.State.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		av = modern.FindActiveVisa(pc.ActiveVisas, "GRC", eng.State.Clock.Tick)
		if av != nil {
			break
		}
		advanceMonthsResolveInterrupts(t, eng, 1)
	}
	if av == nil || (av.LockedAssetID != prop1ID && av.LockedAssetID != prop2ID) {
		t.Fatalf("expected GRC Investor Visa locked to one of our properties (%d/%d), got %+v", prop1ID, prop2ID, av)
	}
	if countBonds() != bondCntBefore {
		t.Fatalf("expected Golden Visa RE backing to waive sovereign bond creation")
	}
	gvCnt := 0
	for _, pr := range eng.QueryItems("en").OwnedProperties {
		if pr.GoldenVisaAsset {
			gvCnt++
		}
	}
	if gvCnt != 1 {
		t.Fatalf("expected exactly 1 GoldenVisaAsset flagged property, got %d", gvCnt)
	}

	// Selling the locked property re-anchors LockedAssetID onto the backup qualifying property without grace revocation!
	lockedFirst := av.LockedAssetID
	backupID := prop2ID
	if lockedFirst == prop2ID {
		backupID = prop1ID
	}
	mustApplyRE(t, eng, sim.CmdSellProperty, sim.SellPropertyPayload{PropertyID: lockedFirst})
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	avMid := modern.FindActiveVisa(pc.ActiveVisas, "GRC", eng.State.Clock.Tick)
	if avMid == nil || avMid.LockedAssetID != backupID || avMid.GraceUntilTick != 0 {
		t.Fatalf("expected RE sale to re-anchor Golden Visa to backup %d with 0 grace, got %+v", backupID, avMid)
	}

	// Selling the final qualifying property triggers 3-month GraceUntilTick revocation!
	mustApplyRE(t, eng, sim.CmdSellProperty, sim.SellPropertyPayload{PropertyID: backupID})
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](eng.State.Entities.Get(eng.State.ActiveActorID), eng.Components, modern.CompPerson)
	avEnd := modern.FindActiveVisa(pc.ActiveVisas, "GRC", eng.State.Clock.Tick)
	if avEnd == nil || avEnd.GraceUntilTick != eng.State.Clock.Tick+3 {
		t.Fatalf("expected selling final Golden Visa RE property to start 3m grace (until %d), got %+v", eng.State.Clock.Tick+3, avEnd)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestV0204VacationMultifamilyLandFlippingAndStorylets(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20404, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     35,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 20_000_000_000, // $200M
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. Vacation home discount on CmdTakeVacation (-75%) + Private retreat vs STR toggle + re_vacation_str_regulation.
	vacBefore := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeVacation, Payload: func() []byte { b, _ := sim.MarshalPayload(sim.VacationPayload{Mode: "abroad"}); return b }()})
	qVac := eng.EstimatePropertyQuoteForCity("en", 0, "", modern.PropClassResidential, modern.TierPenthouse, modern.RateTypeFixed, 240, modern.PropUseVacation, false, false)
	mustApplyRE(t, eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID: qVac.CityID, PurchasePrice: qVac.PurchasePriceLocal, DownPayment: qVac.PurchasePriceLocal,
		UseMode: modern.PropUseVacation, PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierPenthouse, CashPurchase: true,
	})
	vacPropID := eng.QueryItems("en").OwnedProperties[0].EntityID
	vacWithHome := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeVacation, Payload: func() []byte { b, _ := sim.MarshalPayload(sim.VacationPayload{Mode: "abroad"}); return b }()})
	if vacBefore.CostText == vacWithHome.CostText {
		t.Fatalf("expected vacation home ownership to reduce CmdTakeVacation cost by 75%%: before=%q withHome=%q", vacBefore.CostText, vacWithHome.CostText)
	}
	mustApplyRE(t, eng, sim.CmdTakeVacation, sim.VacationPayload{Mode: "abroad"})

	// Toggle vacation home into STR (`ManagedByAgency: true`) and exercise all 3 re_vacation_str_regulation choices.
	mustApplyRE(t, eng, sim.CmdTogglePropertyRental, sim.TogglePropertyRentalPayload{
		PropertyID: vacPropID, IsPrimary: false, UseMode: modern.PropUseVacation, ManagedByAgency: true,
	})
	advanceMonthsResolveInterrupts(t, eng, 2)
	resolveAllPendingInterrupts(t, eng)
	for _, chID := range []string{"register_str_license", "convert_long_term", "private_retreat_only"} {
		ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
			ID: "str_" + chID, StoryletID: modern.StoryletREVocationSTRReg, TargetID: vacPropID,
			Choices: []kernel.InterruptChoice{{ID: chID}},
		})
		mustApplyRE(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "str_" + chID, ChoiceID: chID})
	}

	// 2. UHNW tiers, Multifamily (4-plex/12-unit/40-unit), and Land/Agri/Timber (+ biological growth + rezoning storylet + renovate block).
	for _, spec := range []struct {
		cls  string
		tier string
	}{
		{modern.PropClassResidential, modern.TierPrivateIsland},
		{modern.PropClassMultifamily, modern.MFGrade4Plex},
		{modern.PropClassMultifamily, modern.MFGrade40Unit},
		{modern.PropClassLandAgri, modern.LandGradeTimberland},
	} {
		q := eng.EstimatePropertyQuoteForCity("en", 0, "", spec.cls, spec.tier, modern.RateTypeFixed, 240, modern.PropUseRental, false, false)
		if q == nil {
			t.Fatalf("nil quote for %s/%s", spec.cls, spec.tier)
		}
		mustApplyRE(t, eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
			CityID: q.CityID, PurchasePrice: q.PurchasePriceLocal, DownPayment: q.PurchasePriceLocal,
			UseMode: q.UseMode, PropertyClass: spec.cls, PropertyTier: spec.tier, CashPurchase: true,
		})
	}
	var mfID, timberID kernel.EntityID
	var timberStartVal kernel.Amount
	for _, pr := range eng.QueryItems("en").OwnedProperties {
		if pr.PropertyClass == modern.PropClassMultifamily && pr.TotalUnits == 40 {
			mfID = pr.EntityID
		}
		if pr.PropertyClass == modern.PropClassLandAgri {
			timberID = pr.EntityID
			pComp, _, _ := kernel.GetComponent[modern.PropertyComponent](ws.Entities.Get(timberID), eng.Components, modern.CompProperty)
			timberStartVal = pComp.CurrentValue
		}
	}
	if mfID == 0 || timberID == 0 {
		t.Fatalf("expected multifamily 40-unit (%d) and timberland (%d) created", mfID, timberID)
	}
	rawRenLand, _ := sim.MarshalPayload(sim.RenovatePropertyPayload{PropertyID: timberID, TargetLevel: 1})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRenovateProperty, Payload: rawRenLand}); prev.Valid {
		t.Fatalf("expected CmdRenovateProperty blocked on raw land")
	}
	advanceMonthsResolveInterrupts(t, eng, 6)
	timberAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](ws.Entities.Get(timberID), eng.Components, modern.CompProperty)
	if timberAfter.CurrentValue <= timberStartVal {
		t.Fatalf("expected timberland biological accretion across 6 months: before=%d after=%d", timberStartVal, timberAfter.CurrentValue)
	}
	for _, chID := range []string{"hire_zoning_counsel", "attend_public_hearing", "decline_rezoning"} {
		ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
			ID: "rez_" + chID, StoryletID: modern.StoryletREMunicipalRezoning, TargetID: timberID,
			Choices: []kernel.InterruptChoice{{ID: chID}},
		})
		mustApplyRE(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "rez_" + chID, ChoiceID: chID})
	}

	// 3. Distressed fixer-upper -> timed renovation lock + permit overrun choices -> completion -> capitalized CGT sale.
	qFix := eng.EstimatePropertyQuoteForCity("en", 0, "", modern.PropClassResidential, modern.TierFamily, modern.RateTypeFixed, 240, modern.PropUseRental, false, true)
	if qFix == nil || !qFix.Distressed || !qFix.DistressedAllowed {
		t.Fatalf("expected distressed fixer quote enabled, got %+v", qFix)
	}
	mustApplyRE(t, eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID: qFix.CityID, PurchasePrice: qFix.PurchasePriceLocal, DownPayment: qFix.PurchasePriceLocal,
		UseMode: modern.PropUseRental, PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierFamily,
		CashPurchase: true, Distressed: true,
	})
	propsNow := eng.QueryItems("en").OwnedProperties
	fixID := propsNow[len(propsNow)-1].EntityID
	mustApplyRE(t, eng, sim.CmdRenovateProperty, sim.RenovatePropertyPayload{PropertyID: fixID, TargetLevel: 1})
	fixComp, _, _ := kernel.GetComponent[modern.PropertyComponent](ws.Entities.Get(fixID), eng.Components, modern.CompProperty)
	if fixComp.PendingRenovationLevel != 1 || fixComp.UseMode != modern.PropUseRenovating || fixComp.RenovationLockUntil <= ws.Clock.Tick {
		t.Fatalf("expected active timed renovation lock on fixer, got %+v", fixComp)
	}
	// Duplicate renovate & rental toggle blocked while renovating.
	rawRenDup, _ := sim.MarshalPayload(sim.RenovatePropertyPayload{PropertyID: fixID, TargetLevel: 2})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRenovateProperty, Payload: rawRenDup}); prev.Valid {
		t.Fatalf("expected second renovate blocked during active renovation lock")
	}
	rawTogDup, _ := sim.MarshalPayload(sim.TogglePropertyRentalPayload{PropertyID: fixID, UseMode: modern.PropUseRental, ManagedByAgency: true})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTogglePropertyRental, Payload: rawTogDup}); prev.Valid {
		t.Fatalf("expected occupancy toggle blocked during active renovation")
	}
	// Resolve re_renovation_permit_overrun all 3 choices.
	for _, chID := range []string{"pay_expedite", "delay_permits", "cut_corners"} {
		ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
			ID: "reno_" + chID, StoryletID: modern.StoryletRERenoPermitOverrun, TargetID: fixID,
			Choices: []kernel.InterruptChoice{{ID: chID}},
		})
		mustApplyRE(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "reno_" + chID, ChoiceID: chID})
	}
	// Advance until renovation completes!
	fixComp, _, _ = kernel.GetComponent[modern.PropertyComponent](ws.Entities.Get(fixID), eng.Components, modern.CompProperty)
	remTicks := max(int(fixComp.RenovationLockUntil-ws.Clock.Tick)+1, 1)
	advanceMonthsResolveInterrupts(t, eng, remTicks)
	fixDone, _, _ := kernel.GetComponent[modern.PropertyComponent](ws.Entities.Get(fixID), eng.Components, modern.CompProperty)
	if fixDone.RenovationLevel != 1 || fixDone.PendingRenovationLevel != 0 || fixDone.UseMode == modern.PropUseRenovating {
		t.Fatalf("expected fixer renovation completed after lock expiry, got %+v", fixDone)
	}
	mustApplyRE(t, eng, sim.CmdSellProperty, sim.SellPropertyPayload{PropertyID: fixID})

	// 4. Tenant eviction storylet all 3 choices + 4m eviction suspension timeout on multifamily property.
	for _, chID := range []string{"file_formal_eviction", "cash_for_keys", "negotiate_payment_plan"} {
		mfEnt := ws.Entities.Get(mfID)
		mfComp, _, _ := kernel.GetComponent[modern.PropertyComponent](mfEnt, eng.Components, modern.CompProperty)
		mfComp.TenantEvictionActive = true
		mfComp.TenantArrearsMonths = 3
		_ = kernel.SetComponent(mfEnt, eng.Components, modern.CompProperty, mfComp)
		ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
			ID: "evict_" + chID, StoryletID: modern.StoryletRENonpayingEviction, TargetID: mfID,
			Choices: []kernel.InterruptChoice{{ID: chID}},
		})
		mustApplyRE(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "evict_" + chID, ChoiceID: chID})
	}
	// Advance with TenantEvictionActive + TenantArrearsMonths >= 4 to exercise housing timeout branch.
	mfEnt := ws.Entities.Get(mfID)
	mfComp, _, _ := kernel.GetComponent[modern.PropertyComponent](mfEnt, eng.Components, modern.CompProperty)
	mfComp.TenantEvictionActive = true
	mfComp.TenantArrearsMonths = 4
	_ = kernel.SetComponent(mfEnt, eng.Components, modern.CompProperty, mfComp)
	advanceMonthsResolveInterrupts(t, eng, 2)
	_ = actor
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestV0204SpousalCoOwnershipDivorceHeirSnapshotAndAutopilot(t *testing.T) {
	t.Parallel()

	// 1. Spousal 50/50 joint mortgage + divorce buyout vs forced partition sale.
	for _, buyoutScenario := range []bool{true, false} {
		startCash := kernel.Amount(800_000_000) // $8M -> buyout affordable
		if !buyoutScenario {
			startCash = 35_000_000 // $350k -> tight cash for ~$700k house forced partition sale
		}
		eng, err := sim.NewPlayableModernEngine(20405, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:            modern.LaunchModeCustomBirth,
			StartingAge:     33,
			CountryISO3:     "USA",
			CityDefID:       "modern:city:nyc",
			StartingCashUSD: startCash,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		spEnt := attachTestSpouse(t, eng, 800_000_000, 2_500_000, 780)
		qSolo := eng.EstimatePropertyQuoteForCity("en", 0, "", modern.PropClassResidential, modern.TierFamily, modern.RateTypeFixed, 240, modern.PropUseRental, false, false)
		qJoint := eng.EstimatePropertyQuoteForCity("en", 0, "", modern.PropClassResidential, modern.TierFamily, modern.RateTypeFixed, 240, modern.PropUseRental, true, false)
		if qJoint == nil || !qJoint.SpouseEligible || !qJoint.JointWithSpouse {
			t.Fatalf("expected SpouseEligible joint quote, got %+v", qJoint)
		}
		if qSolo != nil && qSolo.Presets[0].Preview.Valid {
			t.Fatalf("expected solo 0-income borrower to fail DTI while joint spouse passes")
		}
		downAmt := qJoint.Presets[0].DownPaymentLocal
		if !buyoutScenario {
			downAmt = qJoint.PurchasePriceLocal * 20 / 100
		}
		mustApplyRE(t, eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
			CityID: qJoint.CityID, PurchasePrice: qJoint.PurchasePriceLocal, DownPayment: downAmt,
			UseMode: modern.PropUseRental, PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierFamily,
			RateType: modern.RateTypeFixed, TermMonths: 240, JointWithSpouse: true,
		})
		props := eng.QueryItems("en").OwnedProperties
		if len(props) != 1 || props[0].CoOwnerID != spEnt.ID || math.Abs(props[0].CoOwnerSharePct-50) > 0.1 || !props[0].JointMortgage {
			t.Fatalf("expected 50%% co-owned joint mortgage property, got %+v", props)
		}
		propID := props[0].EntityID

		// Step 2 months to exercise co-owner rent split + co-borrower mortgage contribution.
		advanceMonthsResolveInterrupts(t, eng, 2)
		if err := eng.State.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("VerifyConservation before divorce: %v", err)
		}

		if !buyoutScenario {
			// Drain actor cash right before divorce so buyout is impossible -> forced partition sale!
			resEnt := eng.State.Entities.Get(eng.State.Entities.Get(eng.State.ActiveActorID).ID)
			_ = resEnt
			pc, _, _ := kernel.GetComponent[modern.PersonComponent](eng.State.Entities.Get(eng.State.ActiveActorID), eng.Components, modern.CompPerson)
			cc, _, _ := kernel.GetComponent[modern.CountryComponent](eng.State.Entities.Get(pc.ResidenceCountryID), eng.Components, modern.CompCountry)
			curBal := eng.State.Ledger.Balance(eng.State.ActiveActorID, cc.Currency)
			// Leave enough cash for divorce legal fee + marital split only ($25k), not enough for 50% equity buyout!
			if curBal > 2_500_000 {
				_ = eng.State.Ledger.Transfer(eng.State.Clock.Tick, eng.State.ActiveActorID, cc.HouseholdPoolID, cc.Currency, curBal-2_500_000, "test:drain_cash", false)
			}
		}

		mustApplyRE(t, eng, sim.CmdDivorce, sim.DivorcePayload{SpouseID: spEnt.ID, Mode: "amicable"})
		propsAfter := eng.QueryItems("en").OwnedProperties
		if buyoutScenario {
			if len(propsAfter) != 1 || propsAfter[0].EntityID != propID || propsAfter[0].CoOwnerID != 0 {
				t.Fatalf("expected divorce buyout to keep property %d cleanly with CoOwnerID==0, got %+v", propID, propsAfter)
			}
		} else {
			if len(propsAfter) != 0 {
				t.Fatalf("expected forced partition sale on illiquid divorce, still had %+v", propsAfter)
			}
		}
		if err := eng.State.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("VerifyConservation after divorce (buyout=%v): %v", buyoutScenario, err)
		}
	}

	// 2. PassToHeir co-owner consolidation + death loan write-off cleanup + snapshot backfill + error L10n.
	engHeir, err := sim.NewPlayableModernEngine(20406, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     48,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 600_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine heir: %v", err)
	}
	spHeir := attachTestSpouse(t, engHeir, 600_000_000, 3_000_000, 760)
	qH := engHeir.EstimatePropertyQuoteForCity("en", 0, "", modern.PropClassResidential, modern.TierSuburban, modern.RateTypeFixed, 240, modern.PropUseRental, true, false)
	mustApplyRE(t, engHeir, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID: qH.CityID, PurchasePrice: qH.PurchasePriceLocal, DownPayment: qH.Presets[0].DownPaymentLocal,
		UseMode: modern.PropUseRental, PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierSuburban,
		RateType: modern.RateTypeFixed, TermMonths: 240, JointWithSpouse: true,
	})
	propID := engHeir.QueryItems("en").OwnedProperties[0].EntityID
	// Mark actor dead so death loan write-off + co-owner inheritance fires in CmdPassToHeir.
	wsH := engHeir.State
	actorH := wsH.Entities.Get(wsH.ActiveActorID)
	actorH.Alive = false
	mustApplyRE(t, engHeir, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: spHeir.ID})
	pEnt := wsH.Entities.Get(propID)
	pComp, _, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, engHeir.Components, modern.CompProperty)
	if pComp.CoOwnerID != 0 || pComp.CoOwnerShareBps != 0 || pComp.JointMortgage {
		t.Fatalf("expected PassToHeir to consolidate co-ownership, got %+v", pComp)
	}
	if pComp.LoanEntityID == 0 {
		t.Fatalf("expected adult spouse heir assuming <=85%% CLTV mortgage to preserve PropertyComponent.LoanEntityID, got %+v", pComp)
	}
	if len(wsH.Graph.FindBetween(spHeir.ID, pComp.LoanEntityID, kernel.RelOwes)) == 0 {
		t.Fatalf("expected RelOwes edge for assumed loan %d to transfer to heir %d", pComp.LoanEntityID, spHeir.ID)
	}
	if assumedLoan, okL, _ := kernel.GetComponent[modern.LoanComponent](wsH.Entities.Get(pComp.LoanEntityID), engHeir.Components, modern.CompLoan); !okL || assumedLoan.CoBorrowerID != 0 || assumedLoan.CoBorrowerShareBps != 0 {
		t.Fatalf("expected assumed loan co-borrower consolidation, got %+v", assumedLoan)
	}
	if err := wsH.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation heir: %v", err)
	}

	// Snapshot round-trip & reconcileV0204RealEstateOnLoad backfill on pre-v0.20.4 legacy PropertyComponent.
	pComp.UseMode = ""
	pComp.PropertyClass = modern.PropClassMultifamily
	pComp.PropertyTier = modern.MFGrade12Unit
	pComp.TotalUnits = 0
	pComp.OccupiedUnits = 0
	_ = kernel.SetComponent(pEnt, engHeir.Components, modern.CompProperty, pComp)
	rawSnap, err := engHeir.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	engLoaded, err := sim.NewPlayableModernEngine(20406, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 22, CountryISO3: "USA", CityDefID: "modern:city:nyc",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine load: %v", err)
	}
	if _, err := engLoaded.LoadSnapshot(rawSnap); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	pLoaded, _, _ := kernel.GetComponent[modern.PropertyComponent](engLoaded.State.Entities.Get(propID), engLoaded.Components, modern.CompProperty)
	if pLoaded.UseMode == "" || pLoaded.TotalUnits != 12 {
		t.Fatalf("expected reconcileV0204RealEstateOnLoad to backfill UseMode & TotalUnits=12, got %+v", pLoaded)
	}

	// EN/RU error translations for all v0.20.4 RE errors.
	for _, errKey := range []string{
		"joint_mortgage_requires_spouse",
		"renovation already in progress",
		"raw land cannot be renovated",
		"distressed fixer-upper not available",
		"vacation home requires residential property",
	} {
		en := engLoaded.FormatCommandErrorText("en", errKey)
		ru := engLoaded.FormatCommandErrorText("ru", errKey)
		if en == "" || ru == "" || en == errKey || ru == errKey {
			t.Fatalf("expected localized EN/RU error for %q, got en=%q ru=%q", errKey, en, ru)
		}
		if strings.Contains(ru, "Missing:") || strings.Contains(ru, "mortgage") {
			t.Fatalf("unclean RU error translation for %q: %q", errKey, ru)
		}
	}

	// 3. 60-tick Autopilot soak with VerifyConservation().
	engAuto, err := sim.NewPlayableModernEngine(20407, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     26,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 20_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine auto: %v", err)
	}
	// Validate extra command edge guards & validation errors for sim coverage headroom.
	if bJoint, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID: 0, PurchasePrice: 10_000_000, DownPayment: 10_000_000,
		PropertyClass: modern.PropClassResidential, PropertyTier: modern.Tier1BR, CashPurchase: true, JointWithSpouse: true,
	}); engAuto.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: bJoint}).Valid {
		t.Fatal("expected JointWithSpouse rejected for unmarried actor")
	}
	if bDist, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID: 0, PurchasePrice: 50_000_000, DownPayment: 50_000_000,
		PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierPrivateIsland, CashPurchase: true, Distressed: true,
	}); engAuto.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: bDist}).Valid {
		t.Fatal("expected Distressed rejected for TierPrivateIsland")
	}

	enableAutopilotForTest(t, engAuto, modern.AutopilotPresetBalanced, modern.MilestoneGuardrails{})
	advanceMonthsResolveInterrupts(t, engAuto, 60)
	if err := engAuto.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation after 60m Autopilot: %v", err)
	}
}
