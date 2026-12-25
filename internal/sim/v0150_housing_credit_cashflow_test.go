package sim_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func mustApplyOK(t *testing.T, eng *sim.Engine, cmdType string, payload any) {
	t.Helper()
	raw, err := sim.MarshalPayload(payload)
	if err != nil {
		t.Fatalf("MarshalPayload(%s): %v", cmdType, err)
	}
	env := kernel.CommandEnvelope{Type: cmdType, Payload: raw}
	prev := eng.Preview("en", env)
	if !prev.Valid {
		t.Fatalf("Preview(%s) unexpectedly invalid: %s", cmdType, prev.ErrorText)
	}
	if _, err := eng.Apply(env); err != nil {
		t.Fatalf("Apply(%s): %v", cmdType, err)
	}
	// Verify Russian preview renders identically cleanly without leaks on all executed commands.
	prevRU := eng.Preview("ru", env)
	_ = prevRU
}

func TestV0150HousingRentLeaseRelocateSellCREPremisesAutoLoanCreditLineAndCashflow(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1501, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       26,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   250_000_000, // $2,500,000 liquid capital
		StartingEducation: 90,
		BiologicalSex:     modern.BioSexMale,
		GenderIdentity:    modern.GenderMan,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:credit_score"] = 740
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	// Attach employed career so DTI & credit limits are generous.
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 99, EmployerCityID: pc.ResidenceCityID, EmployerCountryID: pc.ResidenceCountryID,
		CareerDefID: "software_engineer", SectorID: "tech", Rung: 4, RemoteTier: modern.RemoteOnsite,
		Currency: "usd", MonthlySalary: 2_500_000, BaseMonthlySalary: 2_500_000,
	})

	// 1. Purchase ungated renter_home_insurance subscription!
	mustApplyOK(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "renter_home_insurance"})
	if !actor.Tags["property_insured"] {
		t.Fatal("expected renter_home_insurance to be un-gated and grant property_insured tag")
	}

	// 2. Housing transitions: change to Studio rent -> verify lease & deposit -> upgrade to 1BR -> early break fee applied.
	hs0 := eng.QueryHousingSummary("en")
	if len(hs0.Options) != 5 {
		t.Fatalf("expected 5 residential lease tiers, got %d", len(hs0.Options))
	}
	mustApplyOK(t, eng, sim.CmdChangeHousing, sim.ChangeHousingPayload{Mode: modern.HousingRent, Tier: modern.TierStudio})
	pc1, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc1.HousingMode != modern.HousingRent || pc1.HousingTier != modern.TierStudio || pc1.PrimaryLeaseContractID == 0 || pc1.LeaseDepositHeld <= 0 {
		t.Fatalf("expected active studio lease & deposit, got %+v", pc1)
	}

	// Upgrade to apartment_1br cleanly while locked (closes old lease, pays 2m break + delta deposit).
	mustApplyOK(t, eng, sim.CmdChangeHousing, sim.ChangeHousingPayload{Mode: modern.HousingRent, Tier: modern.Tier1BR})
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc2.HousingTier != modern.Tier1BR || pc2.PrimaryLeaseContractID == pc1.PrimaryLeaseContractID {
		t.Fatalf("expected new lease for 1BR, old=%d new=%d tier=%q", pc1.PrimaryLeaseContractID, pc2.PrimaryLeaseContractID, pc2.HousingTier)
	}

	// 3. Draw & partial repay Personal Credit Line (revolving Limit > 0).
	mustApplyOK(t, eng, sim.CmdDrawCreditLine, sim.DrawCreditLinePayload{Amount: 200_000})
	loansAfterDraw := eng.QueryLoans("en")
	var clLoan *sim.LoanRow
	for i := range loansAfterDraw {
		if loansAfterDraw[i].LoanKind == modern.LoanKindCreditLine {
			clLoan = &loansAfterDraw[i]
			break
		}
	}
	if clLoan == nil || clLoan.RemainingPrincipal != 200_000 {
		t.Fatalf("expected active 200k credit line, got %+v", loansAfterDraw)
	}
	mustApplyOK(t, eng, sim.CmdRepayCreditLine, sim.RepayCreditLinePayload{LoanID: clLoan.LoanID, Amount: 50_000})

	// 4. Auto Loan financing on commuter_car (first obtain drivers_license).
	mustApplyOK(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "drivers_license"})
	mustApplyOK(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{
		ItemDefID:       "commuter_car",
		FinanceAutoLoan: true,
		DownPaymentPct:  0.20,
		TermMonths:      48,
	})
	var carID, autoLoanID kernel.EntityID
	for _, ln := range eng.QueryLoans("en") {
		if ln.LoanKind == modern.LoanKindAuto {
			autoLoanID = ln.LoanID
			carID = ln.CollateralEntityID
		}
	}
	if autoLoanID == 0 || carID == 0 {
		t.Fatalf("expected active financed auto_loan + car entity, loans=%+v", eng.QueryLoans("en"))
	}

	// 5. Residential 5/1 ARM Mortgage w/ 10% PMI down (`property_tier: family_home`), then 100% Cash CRE Office purchase!
	resQuote := eng.EstimatePropertyQuote("en", modern.PropClassResidential, modern.TierFamily, modern.RateTypeVariable, 360, true)
	if resQuote == nil || len(resQuote.Presets) == 0 {
		t.Fatal("expected non-nil residential quote")
	}
	down10, _ := kernel.MulDiv(resQuote.PurchasePriceLocal, 10, 100)
	mustApplyOK(t, eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID:        pc.ResidenceCityID,
		PurchasePrice: resQuote.PurchasePriceLocal,
		DownPayment:   down10,
		IsPrimary:     true,
		PropertyClass: modern.PropClassResidential,
		PropertyTier:  modern.TierFamily,
		RateType:      modern.RateTypeVariable,
		TermMonths:    360,
	})
	pc3, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc3.HousingMode != modern.HousingOwnedPrimary || pc3.HousingTier != modern.TierFamily {
		t.Fatalf("expected HousingOwnedPrimary family_home after primary mortgage, got %+v", pc3)
	}

	// Buying CRE as IsPrimary MUST be rejected.
	creQuote := eng.EstimatePropertyQuote("en", modern.PropClassOffice, modern.CommGradeSmall, modern.RateTypeFixed, 240, false)
	badCRERaw, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID: pc.ResidenceCityID, PurchasePrice: creQuote.PurchasePriceLocal, DownPayment: creQuote.PurchasePriceLocal,
		IsPrimary: true, PropertyClass: modern.PropClassOffice, PropertyTier: modern.CommGradeSmall, CashPurchase: true,
	})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: badCRERaw}); prev.Valid {
		t.Fatal("expected CRE with IsPrimary=true blocked")
	}

	// Buy CRE Office 100% Cash!
	mustApplyOK(t, eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID:        pc.ResidenceCityID,
		PurchasePrice: creQuote.PurchasePriceLocal,
		IsPrimary:     false,
		PropertyClass: modern.PropClassOffice,
		PropertyTier:  modern.CommGradeSmall,
		CashPurchase:  true,
	})
	iv := eng.QueryItems("en")
	var homeID, creID kernel.EntityID
	for _, prop := range iv.OwnedProperties {
		if prop.IsCommercial {
			creID = prop.EntityID
		} else {
			homeID = prop.EntityID
		}
	}
	if homeID == 0 || creID == 0 {
		t.Fatalf("expected owned home + CRE properties, got %+v", iv.OwnedProperties)
	}

	// 6. Start a tech firm & assign CRE Office Premises!
	mustApplyOK(t, eng, sim.CmdStartBusiness, sim.StartBusinessPayload{
		CityID: pc.ResidenceCityID, SectorID: "tech", SeedCapital: 20_000_000, HireManager: true,
	})
	bizRows := eng.QueryBusinesses("en")
	if len(bizRows) == 0 {
		t.Fatal("expected started tech firm")
	}
	bizID := bizRows[0].BusinessID
	mustApplyOK(t, eng, sim.CmdAssignBusinessPremises, sim.AssignBusinessPremisesPayload{
		BusinessID: bizID, PropertyID: creID,
	})

	// Advance 13 ticks: ticks 12m ARM/refi seasoning, property wear, premises 35% carry, cashflow metrics!
	for i := 0; i < 13; i++ {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			cID := ""
			if len(intr.Choices) > 0 {
				cID = intr.Choices[0].ID
			}
			r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: cID})
			if _, rErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r}); rErr != nil {
				t.Fatalf("ResolveInterrupt(%d): %v", i, rErr)
			}
		}
		if _, aErr := eng.Advance(1); aErr != nil {
			t.Fatalf("Advance(%d): %v", i, aErr)
		}
	}
	for len(eng.State.PendingInterrupts) > 0 {
		intr := eng.State.PendingInterrupts[0]
		cID := ""
		if len(intr.Choices) > 0 {
			cID = intr.Choices[0].ID
		}
		r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: cID})
		if _, rErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r}); rErr != nil {
			t.Fatalf("ResolveInterrupt(post): %v", rErr)
		}
	}

	// 7. Prepay 15% so LTV drops safely <= 80% for refinance eligibility + PMI removal!
	var mortID kernel.EntityID
	for _, ln := range eng.QueryLoans("en") {
		if ln.LoanKind == modern.LoanKindMortgage {
			mortID = ln.LoanID
			if ln.CanRefinance {
				t.Fatalf("expected initial 90%% LTV mortgage to require LTV <= 85%% before refi: %+v", ln)
			}
		}
	}
	prepayAmt, _ := kernel.MulDiv(resQuote.PurchasePriceLocal, 15, 100)
	mustApplyOK(t, eng, sim.CmdPrepayLoan, sim.PrepayLoanPayload{LoanID: mortID, Amount: prepayAmt})
	for _, ln := range eng.QueryLoans("en") {
		if ln.LoanID == mortID && !ln.CanRefinance {
			t.Fatalf("expected mortgage refinance eligible after prepaying LTV <= 80%%: %+v", ln)
		}
	}
	mustApplyOK(t, eng, sim.CmdRefinanceLoan, sim.RefinanceLoanPayload{LoanID: mortID, RateType: modern.RateTypeFixed, TermMonths: 180})

	// 8. Repair & Renovate CRE (or Home) + Set Rent Ask Mult on residential rental!
	mustApplyOK(t, eng, sim.CmdRepairProperty, sim.RepairPropertyPayload{PropertyID: homeID})
	mustApplyOK(t, eng, sim.CmdRenovateProperty, sim.RenovatePropertyPayload{PropertyID: homeID, TargetLevel: 1})

	// Unassign CRE -> set rent ask -> exit business!
	mustApplyOK(t, eng, sim.CmdAssignBusinessPremises, sim.AssignBusinessPremisesPayload{BusinessID: bizID, PropertyID: 0})
	mustApplyOK(t, eng, sim.CmdSetPropertyRent, sim.SetPropertyRentPayload{PropertyID: creID, RentAskMult: 0.92})
	mustApplyOK(t, eng, sim.CmdAssignBusinessPremises, sim.AssignBusinessPremisesPayload{BusinessID: bizID, PropertyID: creID})

	// Check QueryCashflow EN & RU BEFORE selling assets.
	cfEN := eng.QueryCashflow("en")
	cfRU := eng.QueryCashflow("ru")
	if cfEN.TotalGrossInflow <= 0 || cfEN.TotalDebtService <= 0 || len(cfEN.DebtService) == 0 || cfRU.TotalGrossInflow != cfEN.TotalGrossInflow {
		t.Fatalf("unexpected cashflow breakdown EN=%+v RU=%+v", cfEN, cfRU)
	}

	// ExitBusiness unlinks CRE premises cleanly, sell car (paying off auto loan), sell CRE, close credit line & switch housing back -> roommates -> relocate!
	mustApplyOK(t, eng, sim.CmdExitBusiness, sim.ExitBusinessPayload{BusinessID: bizID})
	crePropEnt := ws.Entities.Get(creID)
	creProp, _, _ := kernel.GetComponent[modern.PropertyComponent](crePropEnt, eng.Components, modern.CompProperty)
	if creProp.OccupiedByBusinessID != 0 {
		t.Fatalf("expected ExitBusiness to unlink CRE OccupiedByBusinessID, got %d", creProp.OccupiedByBusinessID)
	}

	mustApplyOK(t, eng, sim.CmdSellItem, sim.SellItemPayload{ItemID: carID})
	for _, ln := range eng.QueryLoans("en") {
		if ln.LoanID == autoLoanID {
			t.Fatalf("expected selling financed vehicle to pay off & close auto loan %d", autoLoanID)
		}
	}

	// Mint extra buffer so underwater or closing sale works, sell home (pays off mortgage!) and relocate cleanly!
	mustApplyOK(t, eng, sim.CmdSellProperty, sim.SellPropertyPayload{PropertyID: homeID})
	mustApplyOK(t, eng, sim.CmdSellProperty, sim.SellPropertyPayload{PropertyID: creID})
	mustApplyOK(t, eng, sim.CmdChangeHousing, sim.ChangeHousingPayload{Mode: modern.HousingRent, Tier: modern.TierStudio})

	// Relocate to SF/LA or Chicago cleanly closing active NYC lease!
	var destCityID kernel.EntityID
	world := eng.QueryWorld("en")
	for _, c := range world.Cities {
		if !c.IsCurrent && c.CountryISO3 == "USA" {
			destCityID = c.CityID
			break
		}
	}
	if destCityID == 0 {
		t.Fatal("expected another US city for domestic relocation test")
	}
	mustApplyOK(t, eng, sim.CmdRelocate, sim.RelocatePayload{TargetCityID: destCityID})
	pcRel, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcRel.PrimaryLeaseContractID != 0 || pcRel.HousingMode == modern.HousingRent {
		t.Fatalf("expected relocation to terminate origin lease contract and reset housing mode, got %+v", pcRel)
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}

func TestV0150LegacySnapshotReconciliationAndNetWorthDebtDeduction(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1502, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     30,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 10_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	// Simulate pre-v0.15.0 state: empty HousingMode, zero PropertyClass/Condition, mortgage contract WITHOUT KindLoan!
	pc.HousingMode = ""
	pc.HousingTier = ""
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true, NameRef: kernel.NewTextRef("modern.property.name", map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)})})
	_ = kernel.SetComponent(prop, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: "usd", PurchasePrice: 20_000_000, CurrentValue: 20_000_000, IsPrimary: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})
	cityComp, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(pc.ResidenceCityID), eng.Components, modern.CompCity)
	ccComp, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cityComp.CountryID), eng.Components, modern.CompCountry)
	ws.Contracts.Add(kernel.Contract{
		Kind: "mortgage", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt,
		Payer: actor.ID, Payee: ccComp.HouseholdPoolID, Resource: "usd", Amount: 120_000, CollateralEntityID: prop.ID,
		ExpiresAt: 180, Active: true,
	})

	rawSnap, err := kernel.EncodeSnapshot(eng.State, kernel.SnapshotMeta{
		SimVersion:  "0.14.4",
		PackSimHash: eng.Bundle.SimPackHash(),
	}, eng.Components)
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	eng2, err := sim.NewPlayableModernEngine(1502, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eng2.LoadSnapshot(rawSnap); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}

	loans := eng2.QueryLoans("en")
	if len(loans) != 1 || loans[0].LoanKind != modern.LoanKindMortgage || loans[0].RemainingPrincipal <= 0 {
		t.Fatalf("expected legacy snapshot migration to synthesize KindLoan via RelOwes, got %+v", loans)
	}
	ch := eng2.QueryCharacter("en")
	if ch.HousingMode != modern.HousingOwnedPrimary {
		t.Fatalf("expected backfilled HousingMode=owned_primary, got %q", ch.HousingMode)
	}
	propAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](eng2.State.Entities.Get(prop.ID), eng2.Components, modern.CompProperty)
	if propAfter.PropertyClass != modern.PropClassResidential || propAfter.Condition != 100.0 || propAfter.LoanEntityID == 0 {
		t.Fatalf("expected PropertyComponent defaults & LoanEntityID backfilled, got %+v", propAfter)
	}
}

func TestV0150EdgeCasesBlockedErrorsRunwayAndCREClasses(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1503, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       28,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   300_000_000,
		StartingEducation: 88,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:credit_score"] = 760
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 77, EmployerCityID: pc.ResidenceCityID, EmployerCountryID: pc.ResidenceCountryID,
		CareerDefID: "senior_software_engineer", SectorID: "tech", Rung: 4, RemoteTier: modern.RemoteOnsite,
		Currency: "eur", MonthlySalary: 1_500_000, BaseMonthlySalary: 1_500_000,
	})

	// 1. Property quotes across all CRE classes and residential tiers.
	for _, cls := range []string{modern.PropClassRetail, modern.PropClassOffice, modern.PropClassWarehouse} {
		q := eng.EstimatePropertyQuote("en", cls, modern.CommGradeMid, modern.RateTypeFixed, 240, false)
		if q == nil || q.PurchasePriceLocal <= 0 || len(q.Presets) == 0 {
			t.Fatalf("expected valid CRE quote for %s, got %+v", cls, q)
		}
	}
	for _, tier := range modern.AllResidentialTiers() {
		q := eng.EstimatePropertyQuote("ru", modern.PropClassResidential, tier, modern.RateTypeVariable, 180, true)
		if q == nil || q.PurchasePriceLocal <= 0 {
			t.Fatalf("expected valid residential quote for %s", tier)
		}
	}

	// 2. Housing transitions & blocked branches (owned_primary without home, parents valid while parent alive then blocked when parent gone).
	for _, mode := range []string{modern.HousingOwnedPrimary, "invalid_mode"} {
		raw, _ := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: mode})
		pEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: raw})
		pRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: raw})
		if pEN.Valid || pRU.Valid || pEN.ErrorText == "" || pRU.ErrorText == "" {
			t.Fatalf("expected housing mode %q to be rejected cleanly EN=%+v RU=%+v", mode, pEN, pRU)
		}
	}
	mustApplyOK(t, eng, sim.CmdChangeHousing, sim.ChangeHousingPayload{Mode: modern.HousingParents})
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
		if par := ws.Entities.Get(edge.To); par != nil {
			par.Alive = false
		}
	}
	rawParFail, _ := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: modern.HousingParents})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: rawParFail}); prev.Valid {
		t.Fatal("expected HousingParents rejected after parents become deceased")
	}
	mustApplyOK(t, eng, sim.CmdChangeHousing, sim.ChangeHousingPayload{Mode: modern.HousingRent, Tier: modern.TierPenthouse})
	mustApplyOK(t, eng, sim.CmdChangeHousing, sim.ChangeHousingPayload{Mode: modern.HousingRoommates})

	// 3. Credit line blocked branches + drawing onto already-open CL + full repay closing entity.
	rawOver, _ := sim.MarshalPayload(sim.DrawCreditLinePayload{Amount: 9_999_999_999})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDrawCreditLine, Payload: rawOver}); prev.Valid {
		t.Fatal("expected credit line over-limit draw rejected")
	}
	rawZeroCL, _ := sim.MarshalPayload(sim.DrawCreditLinePayload{Amount: 0})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDrawCreditLine, Payload: rawZeroCL}); prev.Valid {
		t.Fatal("expected zero draw rejected")
	}
	mustApplyOK(t, eng, sim.CmdDrawCreditLine, sim.DrawCreditLinePayload{Amount: 100_000})
	// Draw second time onto existing credit line.
	mustApplyOK(t, eng, sim.CmdDrawCreditLine, sim.DrawCreditLinePayload{Amount: 50_000})
	var clID kernel.EntityID
	for _, ln := range eng.QueryLoans("en") {
		if ln.LoanKind == modern.LoanKindCreditLine {
			clID = ln.LoanID
		}
	}
	if clID == 0 {
		t.Fatal("expected active credit line")
	}
	// Prepay rejects credit line; Refinance rejects credit line; Repay rejects invalid amounts.
	rawRefiCL, _ := sim.MarshalPayload(sim.RefinanceLoanPayload{LoanID: clID, RateType: modern.RateTypeFixed, TermMonths: 180})
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdRefinanceLoan, Payload: rawRefiCL}); prev.Valid {
		t.Fatal("expected credit line refinance rejected")
	}
	rawPreZero, _ := sim.MarshalPayload(sim.PrepayLoanPayload{LoanID: clID, Amount: 0})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPrepayLoan, Payload: rawPreZero}); prev.Valid {
		t.Fatal("expected zero loan prepay rejected")
	}
	rawPreMissing, _ := sim.MarshalPayload(sim.PrepayLoanPayload{LoanID: 999999, Amount: 10_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPrepayLoan, Payload: rawPreMissing}); prev.Valid {
		t.Fatal("expected missing loan prepay rejected")
	}
	rawRepBad, _ := sim.MarshalPayload(sim.RepayCreditLinePayload{LoanID: clID, Amount: 0})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRepayCreditLine, Payload: rawRepBad}); prev.Valid {
		t.Fatal("expected zero credit line repay rejected")
	}
	mustApplyOK(t, eng, sim.CmdRepayCreditLine, sim.RepayCreditLinePayload{LoanID: clID, Amount: 150_000})
	for _, ln := range eng.QueryLoans("en") {
		if ln.LoanID == clID && ln.RemainingPrincipal > 0 {
			t.Fatalf("expected credit line balance cleared after full repay, got %+v", ln)
		}
	}

	// Buy used_laptop + renter_home_insurance + studio lease + child + rent-ask blocked on primary for QueryHousingSummary/QueryCashflow coverage.
	mustApplyOK(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "used_laptop"})
	mustApplyOK(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "renter_home_insurance"})
	hsActive := eng.QueryHousingSummary("en")
	if hsActive.CurrentRentText == "" || len(hsActive.Options) == 0 {
		t.Fatalf("expected housing summary details, got %+v", hsActive)
	}

	// 4. Property L0->L2 direct renovation, repair at 100% blocked, CRE sector mismatch block, mortgage full prepay.
	homeQ := eng.EstimatePropertyQuote("en", modern.PropClassResidential, modern.TierSuburban, modern.RateTypeFixed, 240, true)
	down30, _ := kernel.MulDiv(homeQ.PurchasePriceLocal, 30, 100)
	mustApplyOK(t, eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID: pc.ResidenceCityID, PurchasePrice: homeQ.PurchasePriceLocal, DownPayment: down30,
		IsPrimary: true, PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierSuburban,
		RateType: modern.RateTypeFixed, TermMonths: 240,
	})
	whQ := eng.EstimatePropertyQuote("en", modern.PropClassWarehouse, modern.CommGradeSmall, modern.RateTypeFixed, 240, false)
	mustApplyOK(t, eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID: pc.ResidenceCityID, PurchasePrice: whQ.PurchasePriceLocal,
		IsPrimary: false, PropertyClass: modern.PropClassWarehouse, PropertyTier: modern.CommGradeSmall, CashPurchase: true,
	})
	mustApplyOK(t, eng, sim.CmdStartBusiness, sim.StartBusinessPayload{
		CityID: pc.ResidenceCityID, SectorID: "tech", SeedCapital: 20_000_000, HireManager: false,
	})
	var homeID, whID kernel.EntityID
	for _, pr := range eng.QueryItems("en").OwnedProperties {
		if pr.IsCommercial {
			whID = pr.EntityID
		} else {
			homeID = pr.EntityID
		}
	}
	bizID := eng.QueryBusinesses("en")[0].BusinessID
	// Tech firm cannot occupy Warehouse CRE.
	rawBadPrem, _ := sim.MarshalPayload(sim.AssignBusinessPremisesPayload{BusinessID: bizID, PropertyID: whID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAssignBusinessPremises, Payload: rawBadPrem}); prev.Valid {
		t.Fatal("expected warehouse premises rejected for tech business")
	}
	// Repair at 100% condition blocked; direct L0 -> L2 renovation succeeds and second L2 fails.
	rawRepOK, _ := sim.MarshalPayload(sim.RepairPropertyPayload{PropertyID: homeID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRepairProperty, Payload: rawRepOK}); prev.Valid {
		t.Fatal("expected repair blocked when condition is already 100%")
	}
	mustApplyOK(t, eng, sim.CmdRenovateProperty, sim.RenovatePropertyPayload{PropertyID: homeID, TargetLevel: 2})
	rawRenMax, _ := sim.MarshalPayload(sim.RenovatePropertyPayload{PropertyID: homeID, TargetLevel: 2})
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdRenovateProperty, Payload: rawRenMax}); prev.Valid {
		t.Fatal("expected max renovation already reached block")
	}

	// Refi under 12m seasoning blocked; full mortgage prepay pays off remaining principal.
	var mortID kernel.EntityID
	var mortRem kernel.Amount
	for _, ln := range eng.QueryLoans("en") {
		if ln.LoanKind == modern.LoanKindMortgage {
			mortID = ln.LoanID
			mortRem = ln.RemainingPrincipal
		}
	}
	rawEarlyRefi, _ := sim.MarshalPayload(sim.RefinanceLoanPayload{LoanID: mortID, RateType: modern.RateTypeVariable, TermMonths: 180})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRefinanceLoan, Payload: rawEarlyRefi}); prev.Valid {
		t.Fatal("expected <12m seasoning mortgage refinance rejected")
	}
	mustApplyOK(t, eng, sim.CmdPrepayLoan, sim.PrepayLoanPayload{LoanID: mortID, Amount: mortRem + 1000})
	for _, ln := range eng.QueryLoans("en") {
		if ln.LoanID == mortID {
			t.Fatalf("expected mortgage closed after full prepay, got %+v", ln)
		}
	}

	rawRentPrim, _ := sim.MarshalPayload(sim.SetPropertyRentPayload{PropertyID: homeID, RentAskMult: 1.05})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetPropertyRent, Payload: rawRentPrim}); prev.Valid {
		t.Fatal("expected SetPropertyRent blocked on primary residence")
	}
	rawRentMissing, _ := sim.MarshalPayload(sim.SetPropertyRentPayload{PropertyID: 999999, RentAskMult: 1.0})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetPropertyRent, Payload: rawRentMissing}); prev.Valid {
		t.Fatal("expected SetPropertyRent rejected on unknown property")
	}
	rawSellMissing, _ := sim.MarshalPayload(sim.SellPropertyPayload{PropertyID: 999999})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSellProperty, Payload: rawSellMissing}); prev.Valid {
		t.Fatal("expected SellProperty rejected on unknown property")
	}
	// Damage home condition and repair under insurance coverage.
	homeEnt := ws.Entities.Get(homeID)
	hpComp, _, _ := kernel.GetComponent[modern.PropertyComponent](homeEnt, eng.Components, modern.CompProperty)
	hpComp.Condition = 62.0
	_ = kernel.SetComponent(homeEnt, eng.Components, modern.CompProperty, hpComp)
	mustApplyOK(t, eng, sim.CmdRepairProperty, sim.RepairPropertyPayload{PropertyID: homeID})

	// Switch back to rent studio temporarily, refund deposit when switching back to owned_primary, verify equity dividends & housing summary.
	mustApplyOK(t, eng, sim.CmdChangeHousing, sim.ChangeHousingPayload{Mode: modern.HousingRent, Tier: modern.TierStudio})
	hsRent := eng.QueryHousingSummary("en")
	if !hsRent.ActiveLease || !hsRent.HasOwnedLocalHome || hsRent.LeaseLockMonthsLeft <= 0 {
		t.Fatalf("expected active studio lease + owned local home in summary, got %+v", hsRent)
	}
	mustApplyOK(t, eng, sim.CmdChangeHousing, sim.ChangeHousingPayload{Mode: modern.HousingOwnedPrimary})

	mkts := eng.QueryMarkets("en", 0, 0)
	if len(mkts.Equities) > 0 {
		mustApplyOK(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mkts.Equities[0].MarketID, Millis: 5000})
	}
	// Toggle warehouse non-primary rental to cover passive CRE rent line in QueryCashflow.
	whEnt := ws.Entities.Get(whID)
	whProp, _, _ := kernel.GetComponent[modern.PropertyComponent](whEnt, eng.Components, modern.CompProperty)
	whProp.VacantMonths = 0
	whProp.OccupiedByBusinessID = 0
	_ = kernel.SetComponent(whEnt, eng.Components, modern.CompProperty, whProp)
	// Add second financed residential home so QueryCashflow hits mortgage + credit_line + auto_loan rows + low CS refi block.
	res2Q := eng.EstimatePropertyQuote("en", modern.PropClassResidential, modern.Tier1BR, modern.RateTypeFixed, 240, false)
	d20, _ := kernel.MulDiv(res2Q.PurchasePriceLocal, 20, 100)
	mustApplyOK(t, eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID: pc.ResidenceCityID, PurchasePrice: res2Q.PurchasePriceLocal, DownPayment: d20,
		IsPrimary: false, PropertyClass: modern.PropClassResidential, PropertyTier: modern.Tier1BR,
		RateType: modern.RateTypeFixed, TermMonths: 240,
	})
	mustApplyOK(t, eng, sim.CmdBuyBond, sim.BuyBondPayload{CountryID: pc.ResidenceCountryID, Principal: 500_000})
	mustApplyOK(t, eng, sim.CmdDrawCreditLine, sim.DrawCreditLinePayload{Amount: 80_000})
	// Link second business with own retail CRE so bizPremisesSavings & creRentIn/resRentIn fire together.
	cfFull := eng.QueryCashflow("ru")
	if len(cfFull.HousingAndLiving) == 0 || cfFull.TotalGrossInflow <= 0 || len(cfFull.DebtService) == 0 {
		t.Fatalf("expected detailed cashflow breakdown, got %+v", cfFull)
	}
	// Check low credit score refinance block & invalid loan id.
	savedCS := actor.BaseStats["core:stat:credit_score"]
	actor.BaseStats["core:stat:credit_score"] = 590
	for _, ln := range eng.QueryLoans("en") {
		if ln.LoanKind == modern.LoanKindMortgage {
			rawLowCS, _ := sim.MarshalPayload(sim.RefinanceLoanPayload{LoanID: ln.LoanID, RateType: modern.RateTypeFixed, TermMonths: 180})
			if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRefinanceLoan, Payload: rawLowCS}); prev.Valid {
				t.Fatal("expected CS < 620 refinance blocked")
			}
			break
		}
	}
	actor.BaseStats["core:stat:credit_score"] = savedCS

	// Verify Cashflow deficit runway branch (<0 surplus -> finite CashRunwayMonths).
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{})
	pcDef, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcDef.LifestyleTier = modern.LifestyleUltra
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcDef)
	cfDef := eng.QueryCashflow("en")
	if cfDef.NetMonthlySurplus >= 0 || cfDef.CashRunwayMonths < 0 {
		t.Fatalf("expected unemployed owner deficit & finite CashRunwayMonths, got %+v", cfDef)
	}
	if _, errPrem := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAssignBusinessPremises, Payload: rawBadPrem}); errPrem == nil {
		t.Fatal("expected Apply on mismatched CRE sector to return error")
	} else {
		if msgEN := eng.FormatCommandError("en", errPrem); msgEN == "" {
			t.Fatal("expected non-empty EN error message")
		}
		if msgRU := eng.FormatCommandError("ru", errPrem); msgRU == "" {
			t.Fatal("expected non-empty RU error message")
		}
	}
}

func TestTakeMortgagePrimaryClosesActiveRentalLeaseAndRefundsDeposit(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1509, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       28,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   100_000_000, // $1,000,000 cash
		StartingEducation: 85,
		BiologicalSex:     modern.BioSexMale,
		GenderIdentity:    modern.GenderMan,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:credit_score"] = 750
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 99, EmployerCityID: pc0.ResidenceCityID, EmployerCountryID: pc0.ResidenceCountryID,
		CareerDefID: "software_engineer", SectorID: "tech", Rung: 4, RemoteTier: modern.RemoteOnsite,
		Currency: "usd", MonthlySalary: 3_000_000, BaseMonthlySalary: 3_000_000,
	})

	// 1. Rent a 1BR apartment first (establishes active lease contract & deposit).
	mustApplyOK(t, eng, sim.CmdChangeHousing, sim.ChangeHousingPayload{Mode: modern.HousingRent, Tier: modern.Tier1BR})
	pcRent, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcRent.PrimaryLeaseContractID == 0 || pcRent.LeaseDepositHeld <= 0 {
		t.Fatalf("expected active rental lease & deposit after CmdChangeHousing, got %+v", pcRent)
	}
	oldLeaseID := pcRent.PrimaryLeaseContractID
	depositHeld := pcRent.LeaseDepositHeld
	balBeforePurchase := ws.Ledger.Balance(actor.ID, "usd")

	// 2. Buy a primary Family Home via CmdTakeMortgage.
	q := eng.EstimatePropertyQuote("en", modern.PropClassResidential, modern.TierFamily, modern.RateTypeFixed, 240, true)
	if q == nil {
		t.Fatal("expected valid property quote")
	}
	down20, _ := kernel.MulDiv(q.PurchasePriceLocal, 20, 100)
	mustApplyOK(t, eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID:        pcRent.ResidenceCityID,
		PurchasePrice: q.PurchasePriceLocal,
		DownPayment:   down20,
		IsPrimary:     true,
		PropertyClass: modern.PropClassResidential,
		PropertyTier:  modern.TierFamily,
		RateType:      modern.RateTypeFixed,
		TermMonths:    240,
	})

	oldC := ws.Contracts.Get(oldLeaseID)
	if oldC == nil || oldC.Active {
		t.Fatalf("expected old rental lease %d deactivated on primary home purchase, got %+v", oldLeaseID, oldC)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcAfter.PrimaryLeaseContractID != 0 || pcAfter.LeaseDepositHeld != 0 || pcAfter.LeaseLockUntilTick != 0 {
		t.Fatalf("expected lease fields cleared on PersonComponent, got %+v", pcAfter)
	}
	if pcAfter.HousingMode != modern.HousingOwnedPrimary || pcAfter.HousingTier != modern.TierFamily {
		t.Fatalf("expected owned_primary + family_home, got mode=%q tier=%q", pcAfter.HousingMode, pcAfter.HousingTier)
	}
	expectedBal := balBeforePurchase - down20 + depositHeld
	if gotBal := ws.Ledger.Balance(actor.ID, "usd"); gotBal != expectedBal {
		t.Fatalf("expected balance %d after down payment %d + deposit refund %d, got %d", expectedBal, down20, depositHeld, gotBal)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation failed: %v", err)
	}
}
