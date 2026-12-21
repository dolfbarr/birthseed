package sim_test

import (
	"encoding/json"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func newV211TestEngine(t *testing.T, seed uint64, age int) *sim.Engine {
	t.Helper()
	opts := sim.DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeCustomBirth
	opts.CountryISO3 = "USA"
	opts.StartingAge = age
	eng, err := sim.NewPlayableEngineFromPackConfig(sim.PackLoadConfig{}, seed, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableEngineFromPackConfig: %v", err)
	}
	return eng
}

func TestV211UnifiedComplianceRiskCrossSystemAndLegacyLoad(t *testing.T) {
	eng := newV211TestEngine(t, 21101, 30)
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	if actor == nil {
		t.Fatal("missing active actor")
	}

	got := modern.AddComplianceRisk(actor, eng.Components, 42.5)
	if got < 42.4 || got > 42.6 {
		t.Fatalf("expected AddComplianceRisk=42.5, got %.2f", got)
	}
	if modern.GetComplianceRisk(actor, eng.Components) != got {
		t.Fatalf("GetComplianceRisk mismatch")
	}
	if hud := eng.QueryHUD("en", "main"); hud.ComplianceRisk < 42.4 {
		t.Fatalf("expected HUD ComplianceRisk >= 42.5, got %.2f", hud.ComplianceRisk)
	}

	// Simulate legacy snapshot carrying higher compliance risk only in BaseStats.
	if actor.BaseStats == nil {
		actor.BaseStats = map[kernel.StatID]float64{}
	}
	actor.BaseStats["core:stat:compliance_risk"] = 68.0
	raw, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	eng2 := newV211TestEngine(t, 21101, 30)
	if _, err := eng2.LoadSnapshot(raw); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	actor2 := eng2.State.Entities.Get(eng2.State.ActiveActorID)
	if got2 := modern.GetComplianceRisk(actor2, eng2.Components); got2 < 67.9 {
		t.Fatalf("expected legacy BaseStats compliance_risk reconciled to 68.0, got %.2f", got2)
	}
	if _, exists := actor2.BaseStats["core:stat:compliance_risk"]; exists {
		t.Fatal("expected legacy BaseStats compliance_risk key deleted after reconciliation")
	}
}

func TestV211PassToHeirTransfersFamilyOfficeAndPreservesAssumedMortgage(t *testing.T) {
	eng := newV211TestEngine(t, 21102, 55)
	ws := eng.State
	fromID := ws.ActiveActorID
	fromEnt := ws.Entities.Get(fromID)
	fromPC, _, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, eng.Components, modern.CompPerson)

	// Create adult child heir in same country/city.
	heirEnt := ws.Entities.Add(kernel.Entity{
		Kind:    kernel.KindPerson,
		Alive:   true,
		NameRef: kernel.NewTextRef("modern.name.placeholder", nil),
	})
	_ = kernel.SetComponent(heirEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears:              28,
		FullNameEN:            "Alex Heir",
		FullNameRU:            "Алекс Наследник",
		ResidenceCountryID:    fromPC.ResidenceCountryID,
		ResidenceCityID:       fromPC.ResidenceCityID,
		CitizenshipCountryID:  fromPC.CitizenshipCountryID,
		TaxResidencyCountryID: fromPC.TaxResidencyCountryID,
		BirthCityID:           fromPC.BirthCityID,
	})
	ws.Graph.Add(kernel.Relation{From: fromID, To: heirEnt.ID, Kind: kernel.RelChild, Strength: 90, CreatedAt: ws.Clock.Tick})

	// Attach a Family Office owned by protagonist.
	foEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true})
	_ = kernel.SetComponent(foEnt, eng.Components, modern.CompFamilyOffice, modern.FamilyOfficeComponent{
		OwnerID:   fromID,
		CountryID: fromPC.ResidenceCountryID,
		Currency:  kernel.ReserveCurrency,
		Tier:      modern.FOTierSFO,
		GPCapital: 200_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: fromID, To: foEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	fromPC.FamilyOfficeID = foEnt.ID

	// Attach a property with a <= 85% CLTV mortgage that the adult heir can assume on death.
	ctyEnt := ws.Entities.Get(fromPC.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ctyEnt, eng.Components, modern.CompCountry)
	propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	loanContract := ws.Contracts.Add(kernel.Contract{
		Kind:      "mortgage",
		Direction: kernel.DirectionOutflow,
		Priority:  kernel.PrioritySecuredDebt,
		Payer:     fromID,
		Payee:     cc.HouseholdPoolID,
		Resource:  kernel.ReserveCurrency,
		Amount:    250_000,
		Active:    true,
		CreatedAt: ws.Clock.Tick,
		ExpiresAt: ws.Clock.Tick + 240,
	})
	_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID:       fromPC.ResidenceCityID,
		Currency:     kernel.ReserveCurrency,
		CurrentValue: 100_000_000, // $1,000,000
		LoanEntityID: loanEnt.ID,
		IsPrimary:    true,
		Condition:    90,
	})
	_ = kernel.SetComponent(loanEnt, eng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind:           modern.LoanKindMortgage,
		CountryID:          fromPC.ResidenceCountryID,
		Currency:           kernel.ReserveCurrency,
		LenderID:           cc.HouseholdPoolID,
		CollateralEntityID: propEnt.ID,
		ContractID:         loanContract.ID,
		RemainingPrincipal: 50_000_000, // 50% CLTV <= 85%
		RemainingMonths:    240,
		AnnualRate:         0.05,
	})
	ws.Graph.Add(kernel.Relation{From: fromID, To: propEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	ws.Graph.Add(kernel.Relation{From: fromID, To: loanEnt.ID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})

	// Kill protagonist to exercise deceased estate succession.
	fromEnt.Alive = false
	_ = kernel.SetComponent(fromEnt, eng.Components, modern.CompPerson, fromPC)

	payload, err := json.Marshal(sim.PassToHeirPayload{HeirID: heirEnt.ID})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{
		Type:    sim.CmdPassToHeir,
		Payload: payload,
	}); err != nil {
		t.Fatalf("CmdPassToHeir failed: %v", err)
	}

	// Verify Family Office ownership transferred cleanly to heir.
	foAfter, okFO, _ := kernel.GetComponent[modern.FamilyOfficeComponent](foEnt, eng.Components, modern.CompFamilyOffice)
	if !okFO || foAfter.OwnerID != heirEnt.ID {
		t.Fatalf("expected FO OwnerID=%d after succession, got %d (ok=%v)", heirEnt.ID, foAfter.OwnerID, okFO)
	}
	heirPCAfter, _, _ := kernel.GetComponent[modern.PersonComponent](heirEnt, eng.Components, modern.CompPerson)
	if heirPCAfter.FamilyOfficeID != foEnt.ID {
		t.Fatalf("expected heir FamilyOfficeID=%d, got %d", foEnt.ID, heirPCAfter.FamilyOfficeID)
	}
	fromPCAfter, _, _ := kernel.GetComponent[modern.PersonComponent](fromEnt, eng.Components, modern.CompPerson)
	if fromPCAfter.FamilyOfficeID != 0 {
		t.Fatalf("expected deceased FamilyOfficeID cleared to 0, got %d", fromPCAfter.FamilyOfficeID)
	}

	// Verify assumed mortgage collateral link is preserved on the inherited property.
	propAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, eng.Components, modern.CompProperty)
	if propAfter.LoanEntityID != loanEnt.ID {
		t.Fatalf("expected assumed mortgage LoanEntityID=%d preserved on property, got %d", loanEnt.ID, propAfter.LoanEntityID)
	}
	if len(ws.Graph.FindBetween(heirEnt.ID, loanEnt.ID, kernel.RelOwes)) == 0 {
		t.Fatal("expected heir to hold RelOwes edge to assumed mortgage")
	}
}

func TestV211MultiCurrencyCapitalTaxLedgerFXConversion(t *testing.T) {
	eng := newV211TestEngine(t, 21103, 30)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ws.Ledger.FXRates["jpy"] = 150.0
	pc.TaxLedger = &modern.CapitalTaxLedger{
		TaxYear: 2026,
		YTDRealizedGain: map[kernel.ResourceID]kernel.Amount{
			kernel.ReserveCurrency: 100_000,    // $1,000
			"jpy":                  15_000_000, // 150,000 JPY = $1,000 at 150 FX
		},
		LossCarryforward: map[kernel.ResourceID]kernel.Amount{
			"jpy": 7_500_000, // 75,000 JPY = $500 at 150 FX
		},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	mv := eng.QueryMarkets("en", 0, 20)
	// Raw sum without FX would be 15,100,000; FX-converted must be ~200,000 ($2,000).
	if mv.YTDRealizedPnLLocal < 195_000 || mv.YTDRealizedPnLLocal > 205_000 {
		t.Fatalf("expected FX-converted YTDRealizedPnLLocal ~200000, got %d", mv.YTDRealizedPnLLocal)
	}
	if mv.LossCarryforwardLocal < 48_000 || mv.LossCarryforwardLocal > 52_000 {
		t.Fatalf("expected FX-converted LossCarryforwardLocal ~50000, got %d", mv.LossCarryforwardLocal)
	}
}

func TestV211LifeSummaryPeakNetWorthAndWirePortfolioDebt(t *testing.T) {
	eng := newV211TestEngine(t, 21104, 35)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.JournalHistory = []modern.JournalPoint{
		{Tick: 12, AgeYears: 36, CashUSD: 500_000, NetWorthUSD: 120_000_000},
		{Tick: 24, AgeYears: 37, CashUSD: 400_000, NetWorthUSD: 90_000_000},
	}
	pc.PendingStudentLoans = []modern.DeferredStudentLoan{
		{Currency: kernel.ReserveCurrency, Principal: 2_500_000},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Attach a $400k mortgage loan.
	loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(loanEnt, eng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind:           modern.LoanKindMortgage,
		CountryID:          pc.ResidenceCountryID,
		Currency:           kernel.ReserveCurrency,
		RemainingPrincipal: 40_000_000,
		RemainingMonths:    300,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: loanEnt.ID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})

	sum := eng.QueryLifeSummary("en")
	if sum.PeakNetWorthUSD < 120_000_000 {
		t.Fatalf("expected PeakNetWorthUSD >= 120_000_000, got %d", sum.PeakNetWorthUSD)
	}
	if sum.PeakCashUSD != 500_000 {
		t.Fatalf("expected PeakCashUSD = 500_000, got %d", sum.PeakCashUSD)
	}

	pf := eng.WirePortfolio("en")
	// TotalDebtReserve must include both $400k mortgage and $25k student loan = 42,500,000 minor units.
	if pf.TotalDebtReserve.MinorUnits != "42500000" {
		t.Fatalf("expected WirePortfolio TotalDebtReserve=42500000, got %s", pf.TotalDebtReserve.MinorUnits)
	}
	if len(pf.WealthTrajectory) != 2 {
		t.Fatalf("expected 2 WealthTrajectory points hydrated from JournalHistory, got %d", len(pf.WealthTrajectory))
	}
}
