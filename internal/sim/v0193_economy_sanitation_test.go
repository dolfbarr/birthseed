package sim_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
	"birthseed/internal/storage"
)

func TestV0193EconomySanitationMacroHousingPensionBusinessTaxAndProvident(t *testing.T) {
	t.Parallel()

	// 1. NGA estate tax is 0.00 in DefaultFullEarthDataset and active WorldState.
	countries, _, _, _ := storage.DefaultFullEarthDataset()
	foundNGA := false
	foundDEU := false
	foundRUS := false
	for _, c := range countries {
		switch c.ISO3 {
		case "NGA":
			foundNGA = true
			if c.InheritanceTaxRate != 0.00 {
				t.Fatalf("expected NGA InheritanceTaxRate=0.00 in DefaultFullEarthDataset, got %.4f", c.InheritanceTaxRate)
			}
		case "DEU":
			foundDEU = true
			if c.PropCGTExemptMonths != 120 {
				t.Fatalf("expected DEU PropCGTExemptMonths=120, got %d", c.PropCGTExemptMonths)
			}
		case "RUS":
			foundRUS = true
			if c.PropCGTExemptMonths != 60 || c.EqCGTExemptMonths != 60 {
				t.Fatalf("expected RUS Prop/Eq CGT exempt=60/60, got %d/%d", c.PropCGTExemptMonths, c.EqCGTExemptMonths)
			}
		}
	}
	if !foundNGA || !foundDEU || !foundRUS {
		t.Fatalf("missing expected sovereign records: NGA=%v DEU=%v RUS=%v", foundNGA, foundDEU, foundRUS)
	}

	// 2. Real-rate UIP FX carry: high-inflation economy depreciates vs low-inflation US even when nominal rate matches inflation.
	engFX, err := sim.NewPlayableModernEngine(19340, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "TUR",
		StartingAge:     28,
		StartingCashUSD: 25_000_000,
	})
	if err != nil {
		t.Fatalf("engFX: %v", err)
	}
	wsFX := engFX.State
	var turEnt *kernel.Entity
	for _, cid := range wsFX.Entities.ByKind(kernel.KindCountry) {
		e := wsFX.Entities.Get(cid)
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](e, engFX.Components, modern.CompCountry); ok && cc.ISO3 == "TUR" {
			turEnt = e
			break
		}
	}
	// Hold TUR real rate below US real rate with high TUR CPI so UIP+PPP both depreciate TRY -> FX increases on net over 12 ticks.
	turEnt.BaseStats["modern:stat:inflation"] = 0.36
	turEnt.BaseStats["modern:stat:policy_rate"] = 0.34
	fxStart := wsFX.Ledger.FXRates["try"]
	propStart := wsFX.Entities.Get(wsFX.Entities.ByKind(kernel.KindCity)[0]).ID
	_ = propStart
	var istCityEnt *kernel.Entity
	for _, cid := range wsFX.Entities.ByKind(kernel.KindCity) {
		e := wsFX.Entities.Get(cid)
		if ci, ok, _ := kernel.GetComponent[modern.CityComponent](e, engFX.Components, modern.CompCity); ok && ci.CountryID == turEnt.ID {
			istCityEnt = e
			break
		}
	}
	istPre, _, _ := kernel.GetComponent[modern.CityComponent](istCityEnt, engFX.Components, modern.CompCity)
	rentIdxStart := istPre.RentIndex
	for i := 0; i < 12; i++ {
		for len(wsFX.PendingInterrupts) > 0 {
			intr := wsFX.PendingInterrupts[0]
			rInt, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = engFX.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rInt})
		}
		if _, err := engFX.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick TUR FX %d: %v", i, err)
		}
	}
	if wsFX.Ledger.FXRates["try"] <= fxStart {
		t.Fatalf("expected high-inflation TUR FX to depreciate (increase) via PPP+real UIP, start=%.4f end=%.4f", fxStart, wsFX.Ledger.FXRates["try"])
	}
	// RentIndex grows with real GDP rather than 0.85*CPI (36% CPI should NOT inflate RentIndex by 30%+ in 1 year).
	istPost, _, _ := kernel.GetComponent[modern.CityComponent](istCityEnt, engFX.Components, modern.CompCity)
	if istPost.RentIndex > rentIdxStart*1.12 {
		t.Fatalf("expected RentIndex free of +0.85*CPI double-count drift, start=%.4f end=%.4f", rentIdxStart, istPost.RentIndex)
	}

	// 3. ComputePropertyCurrentValueWithCPI scales cleanly with CPI growth without double-counting BaselineCPIIndex.
	pVal := modern.ComputePropertyCurrentValueWithCPI(modern.PropertyComponent{
		PurchasePrice:         10_000_000,
		BaselinePropertyIndex: 1.0,
		BaselineCPIIndex:      2.0,
		Condition:             100,
	}, 1.0, 4.0)
	if pVal != 20_000_000 {
		t.Fatalf("expected 2x CPI relative to BaselineCPIIndex=2.0 to double property value to 20,000,000, got %d", pVal)
	}

	// 4. Pension wrapper non-USD cap does NOT double-scale on host CPI & FX, and high-inflation return ceiling scales above 0.0075/mo.
	turCC, _, _ := kernel.GetComponent[modern.CountryComponent](turEnt, engFX.Components, modern.CompCountry)
	polTUR := modern.PensionPolicyForISO("TUR", turCC.GDPPerCapitaUSD)
	if polTUR.WrapperAnnualCapUSD > 0 {
		usCPI := modern.USCPIIndex(wsFX, engFX.Components)
		capTRY := modern.AnnualWrapperCapLocalWithCPI(wsFX, turCC, polTUR, usCPI)
		gotCapUSD := float64(capTRY) / wsFX.Ledger.FXRates[turCC.Currency]
		wantCapUSD := float64(polTUR.WrapperAnnualCapUSD) * usCPI
		if math.Abs(gotCapUSD-wantCapUSD)/wantCapUSD > 0.02 {
			t.Fatalf("expected non-USD AnnualWrapperCapLocalWithCPI to track USD cap %.0f, got %.0f", wantCapUSD, gotCapUSD)
		}
	}
	turRetRate := modern.ComputeRetirementMonthlyReturnRate(wsFX, engFX.Components, modern.RetirementAccount{CountryISO3: "TUR", TaxTreatment: modern.RetirementTaxEET})
	if turRetRate <= 0.0075 {
		t.Fatalf("expected high-inflation TUR monthly retirement return cap above legacy 0.0075 floor, got %.5f", turRetRate)
	}

	// 5. Business sanitation: hiring ramp cap, hiring onboarding cash transfer, capex cash transfer + productivity, and dividend withholding.
	engBiz, err := sim.NewPlayableModernEngine(19341, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:austin",
		StartingAge:       28,
		StartingCashUSD:   80_000_000,
		StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("engBiz: %v", err)
	}
	wsB := engBiz.State
	actorB := wsB.Entities.Get(wsB.ActiveActorID)
	pcB, _, _ := kernel.GetComponent[modern.PersonComponent](actorB, engBiz.Components, modern.CompPerson)
	bizEnt := wsB.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(bizEnt, engBiz.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pcB.ResidenceCityID, SectorID: "tech", Currency: "usd", Headcount: 2, PlayerOwned: true, HasGM: true, Productivity: 1.0,
	})
	wsB.Graph.Add(kernel.Relation{From: actorB.ID, To: bizEnt.ID, Kind: kernel.RelOwns})
	_ = wsB.Ledger.Mint(wsB.Clock.Tick, bizEnt.ID, "usd", 20_000_000, "test:biz_seed")

	// Reject > +max(12, Headcount) single-step jump (from 2 -> 50 exceeds +12).
	rJump, _ := sim.MarshalPayload(sim.SetBusinessLeversPayload{BusinessID: bizEnt.ID, Headcount: 50, HasGM: true})
	if prev := engBiz.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: rJump}); prev.Valid || prev.Status != wire.ActionStatusBlocked {
		t.Fatalf("expected >+12 headcount jump blocked, got %+v", prev)
	}
	// Reject when business cash is insufficient for onboarding fee.
	_ = wsB.Ledger.Transfer(wsB.Clock.Tick, bizEnt.ID, 1, "usd", 19_990_000, "test:drain_biz", true)
	rHireOK, _ := sim.MarshalPayload(sim.SetBusinessLeversPayload{BusinessID: bizEnt.ID, Headcount: 6, HasGM: true})
	if prev := engBiz.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: rHireOK}); prev.Valid || prev.Status != wire.ActionStatusNeedCash {
		t.Fatalf("expected hiring with insufficient business cash rejected with need_cash, got %+v", prev)
	}
	// Fund business and confirm Apply transfers onboarding cost from biz balance.
	_ = wsB.Ledger.Transfer(wsB.Clock.Tick, 1, bizEnt.ID, "usd", 5_000_000, "test:fund_biz", true)
	bizCashPre := wsB.Ledger.Balance(bizEnt.ID, "usd")
	if _, err := engBiz.Apply(kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: rHireOK}); err != nil {
		t.Fatalf("valid SetBusinessLevers hire: %v", err)
	}
	if wsB.Ledger.Balance(bizEnt.ID, "usd") >= bizCashPre {
		t.Fatalf("expected onboarding cash deducted from business, pre=%d post=%d", bizCashPre, wsB.Ledger.Balance(bizEnt.ID, "usd"))
	}

	// Verify tickBusinesses deducts real reinvest_capex cash to HouseholdPool, boosts Productivity, and withholds tax:dividend.
	fcTick, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, engBiz.Components, modern.CompFirm)
	fcTick.Productivity = 1.8
	fcTick.ReinvestLever = 0.30
	fcTick.PricingLever = 0.05
	_ = kernel.SetComponent(bizEnt, engBiz.Components, modern.CompFirm, fcTick)
	usaCC, _, _ := kernel.GetComponent[modern.CountryComponent](wsB.Entities.Get(pcB.ResidenceCountryID), engBiz.Components, modern.CompCountry)
	for len(wsB.PendingInterrupts) > 0 {
		intr := wsB.PendingInterrupts[0]
		rInt, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
		_, _ = engBiz.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rInt})
	}
	if _, err := engBiz.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick engBiz capex/dividend: %v", err)
	}
	fcPost, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, engBiz.Components, modern.CompFirm)
	if len(fcPost.TrailingEBITDA) == 0 || fcPost.TrailingEBITDA[len(fcPost.TrailingEBITDA)-1] <= 0 {
		t.Fatalf("expected positive EBITDA on seeded high-productivity firm, got %+v", fcPost.TrailingEBITDA)
	}
	if fcPost.Productivity <= 1.8 {
		t.Fatalf("expected Productivity boost from funded reinvestment, got %.4f", fcPost.Productivity)
	}
	var sawReinvest, sawDivTax bool
	for _, entry := range wsB.Ledger.RecentEntries() {
		if entry.Category == "business:reinvest_capex" && entry.From == bizEnt.ID && entry.To == usaCC.HouseholdPoolID && entry.Amount > 0 {
			sawReinvest = true
		}
		if entry.Category == "tax:dividend" && entry.From == actorB.ID && entry.To == usaCC.TreasuryID && entry.Amount > 0 {
			sawDivTax = true
		}
	}
	if !sawReinvest || !sawDivTax {
		t.Fatalf("expected business:reinvest_capex (%v) and tax:dividend (%v) ledger transfers", sawReinvest, sawDivTax)
	}
	if err := wsB.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("wsB VerifyConservation: %v", err)
	}

	// 6. Equity holding exemption (RUS 60m) + Property holding exemption (DEU 120m) + Provident housing/medical withdrawal 0% penalty.
	// 6a. Equity holding exemption in RUS (59m taxes host CGT; 60m waives host CGT).
	engRUS, err := sim.NewPlayableModernEngine(19342, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "RUS", StartingAge: 28, StartingCashUSD: 30_000_000,
	})
	if err != nil {
		t.Fatalf("engRUS: %v", err)
	}
	wsR := engRUS.State
	actR := wsR.Entities.Get(wsR.ActiveActorID)
	pcR, _, _ := kernel.GetComponent[modern.PersonComponent](actR, engRUS.Components, modern.CompPerson)
	mktR := wsR.Entities.ByKind(kernel.KindMarket)[0]
	mcR, _, _ := kernel.GetComponent[modern.MarketComponent](wsR.Entities.Get(mktR), engRUS.Components, modern.CompMarket)
	// Seed profitable position: 1000 millis acquired at tick 1, sold at tick 60 (59m held -> taxed) vs tick 61 (60m held -> exempt).
	wsR.Graph.Add(kernel.Relation{
		From: actR.ID, To: mktR, Kind: kernel.RelOwns, CreatedAt: 1,
		Meta: map[string]float64{"qty_millis": 2000, "qty": 2, "cost_basis": float64(mcR.Price)},
	})
	rSellEq, _ := sim.MarshalPayload(sim.SellAssetPayload{MarketID: mktR, Millis: 1000})
	rusEnt := wsR.Entities.Get(pcR.TaxResidencyCountryID)
	rusCC, _, _ := kernel.GetComponent[modern.CountryComponent](rusEnt, engRUS.Components, modern.CompCountry)
	wsR.Clock.Tick = 60 // 59m held < 60m
	trBefore59 := wsR.Ledger.Balance(rusCC.TreasuryID, mcR.Currency)
	if _, err := engRUS.Apply(kernel.CommandEnvelope{Type: sim.CmdSellAsset, Payload: rSellEq}); err != nil {
		t.Fatalf("CmdSellAsset 59m RUS: %v", err)
	}
	if wsR.Ledger.Balance(rusCC.TreasuryID, mcR.Currency) <= trBefore59 {
		t.Fatal("expected RUS equity CGT charged when held 59m (< 60m)")
	}
	wsR.Clock.Tick = 61 // 60m held >= 60m
	trBefore60 := wsR.Ledger.Balance(rusCC.TreasuryID, mcR.Currency)
	if _, err := engRUS.Apply(kernel.CommandEnvelope{Type: sim.CmdSellAsset, Payload: rSellEq}); err != nil {
		t.Fatalf("CmdSellAsset 60m RUS: %v", err)
	}
	if wsR.Ledger.Balance(rusCC.TreasuryID, mcR.Currency) != trBefore60 {
		t.Fatalf("expected 0 host CGT on RUS equity held >= 60m, trBefore=%d trAfter=%d", trBefore60, wsR.Ledger.Balance(rusCC.TreasuryID, mcR.Currency))
	}

	// 6b. Property holding exemption in DEU (120m): investment property sold at gain pays CGT < 120m and 0 host CGT >= 120m.
	engDEU, err := sim.NewPlayableModernEngine(19343, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "DEU", CityDefID: "modern:city:berlin", StartingAge: 30, StartingCashUSD: 30_000_000,
	})
	if err != nil {
		t.Fatalf("engDEU: %v", err)
	}
	wsD := engDEU.State
	actD := wsD.Entities.Get(wsD.ActiveActorID)
	pcD, _, _ := kernel.GetComponent[modern.PersonComponent](actD, engDEU.Components, modern.CompPerson)
	deuCC, _, _ := kernel.GetComponent[modern.CountryComponent](wsD.Entities.Get(pcD.ResidenceCountryID), engDEU.Components, modern.CompCountry)

	prop1 := wsD.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop1, engDEU.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pcD.ResidenceCityID, Currency: deuCC.Currency, PurchasePrice: 10_000_000, CurrentValue: 20_000_000, IsPrimary: false, AcquiredTick: 0,
	})
	wsD.Graph.Add(kernel.Relation{From: actD.ID, To: prop1.ID, Kind: kernel.RelOwns})
	prop2 := wsD.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop2, engDEU.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pcD.ResidenceCityID, Currency: deuCC.Currency, PurchasePrice: 10_000_000, CurrentValue: 20_000_000, IsPrimary: false, AcquiredTick: 0,
	})
	wsD.Graph.Add(kernel.Relation{From: actD.ID, To: prop2.ID, Kind: kernel.RelOwns})

	wsD.Clock.Tick = 119 // < 120m held
	trD1 := wsD.Ledger.Balance(deuCC.TreasuryID, deuCC.Currency)
	rSellP1, _ := sim.MarshalPayload(sim.SellPropertyPayload{PropertyID: prop1.ID})
	if _, err := engDEU.Apply(kernel.CommandEnvelope{Type: sim.CmdSellProperty, Payload: rSellP1}); err != nil {
		t.Fatalf("CmdSellProperty 119m DEU: %v", err)
	}
	if wsD.Ledger.Balance(deuCC.TreasuryID, deuCC.Currency) <= trD1 {
		t.Fatal("expected DEU property CGT charged at 119m (< 120m)")
	}
	wsD.Clock.Tick = 120 // >= 120m Speculationsfrist exempt
	trD2 := wsD.Ledger.Balance(deuCC.TreasuryID, deuCC.Currency)
	rSellP2, _ := sim.MarshalPayload(sim.SellPropertyPayload{PropertyID: prop2.ID})
	if _, err := engDEU.Apply(kernel.CommandEnvelope{Type: sim.CmdSellProperty, Payload: rSellP2}); err != nil {
		t.Fatalf("CmdSellProperty 120m DEU: %v", err)
	}
	if wsD.Ledger.Balance(deuCC.TreasuryID, deuCC.Currency) != trD2 {
		t.Fatalf("expected DEU Speculationsfrist 0 CGT at 120m, trBefore=%d trAfter=%d", trD2, wsD.Ledger.Balance(deuCC.TreasuryID, deuCC.Currency))
	}

	// 6c. Mandatory provident ("housing" / "medical") waives early withdrawal penalty.
	sgpID, err := engDEU.PromoteCountryToActive("SGP")
	if err != nil || sgpID == 0 {
		t.Fatalf("PromoteCountryToActive(SGP): %v", err)
	}
	sgpCC, _, _ := kernel.GetComponent[modern.CountryComponent](wsD.Entities.Get(sgpID), engDEU.Components, modern.CompCountry)
	pcProv, _, _ := kernel.GetComponent[modern.PersonComponent](actD, engDEU.Components, modern.CompPerson)
	pcProv.RetirementAccounts = []modern.RetirementAccount{{
		CountryISO3:      "SGP",
		WrapperKey:       "modern.ret.sgp_cpf",
		Currency:         sgpCC.Currency,
		TaxTreatment:     modern.RetirementTaxTEE,
		Balance:          2_000_000,
		CostBasis:        2_000_000,
		UnlockAge:        55,
		EarlyPenaltyRate: 0.15,
	}}
	_ = kernel.SetComponent(actD, engDEU.Components, modern.CompPerson, pcProv)
	_ = wsD.Ledger.Mint(wsD.Clock.Tick, modern.FindCapitalMarketsPoolID(wsD), sgpCC.Currency, 2_000_000, "test:cpf_custody")
	_ = sgpCC

	balSGPBefore := wsD.Ledger.Balance(actD.ID, sgpCC.Currency)
	// QA-01: Verified medical need qualifies for penalty-free CPF medical carve-out.
	actD.BaseStats["core:stat:health"] = 65.0
	rMedW, _ := sim.MarshalPayload(sim.WithdrawRetirementPayload{CountryISO3: "SGP", Amount: 500_000, Reason: "medical"})
	if _, err := engDEU.Apply(kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: rMedW}); err != nil {
		t.Fatalf("WithdrawRetirement medical carve-out: %v", err)
	}
	if wsD.Ledger.Balance(actD.ID, sgpCC.Currency) != balSGPBefore+500_000 {
		t.Fatalf("expected 0 penalty on mandatory_provident medical withdrawal, got +%d", wsD.Ledger.Balance(actD.ID, sgpCC.Currency)-balSGPBefore)
	}
	// General withdrawal without carve-out still incurs 15% penalty.
	balSGPMid := wsD.Ledger.Balance(actD.ID, sgpCC.Currency)
	rGenW, _ := sim.MarshalPayload(sim.WithdrawRetirementPayload{CountryISO3: "SGP", Amount: 500_000})
	if _, err := engDEU.Apply(kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: rGenW}); err != nil {
		t.Fatalf("WithdrawRetirement general: %v", err)
	}
	if wsD.Ledger.Balance(actD.ID, sgpCC.Currency) != balSGPMid+425_000 {
		t.Fatalf("expected 15%% penalty (+425,000) on general provident withdrawal, got +%d", wsD.Ledger.Balance(actD.ID, sgpCC.Currency)-balSGPMid)
	}

	if err := wsD.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}
