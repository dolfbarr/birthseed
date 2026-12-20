package accounting

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV140FamilyOffice220HELOCRemittanceAndTaxRollover(t *testing.T) {
	ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.92},
	}, 1, 2, 3)
	comps := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(comps); err != nil {
		t.Fatal(err)
	}
	bus := kernel.NewEventBus()

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	fxPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	fxRev := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	ws.Ledger.FXPoolID = fxPool.ID
	ws.Ledger.FXSpreadRevID = fxRev.ID
	ws.Ledger.FXRates = map[kernel.ResourceID]float64{kernel.ReserveCurrency: 1.0, "eur": 0.92}

	country := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindCountry, Alive: true,
		BaseStats: map[kernel.StatID]float64{statPolicyRate: 0.04, statInflation: 0.025},
	})
	_ = kernel.SetComponent(country, comps, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, CPIIndex: 1.0,
		IncomeTaxRate: 0.30, CapGainsTaxRate: 0.20, TreasuryID: treasury.ID, HouseholdPoolID: hhPool.ID, PassportTier: 1,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, comps, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, MonthlyDepthUSD: 10_000_000_000,
	})

	owner := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:credit_score": 760, "core:stat:compliance_risk": 5},
	})
	ws.ActiveActorID = owner.ID
	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, comps, modern.CompPerson, modern.PersonComponent{
		ResidenceCountryID: country.ID, ResidenceCityID: city.ID, AgeYears: 70,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 60})

	// Seed capital for FO, owner, and pools.
	_ = ws.Ledger.Mint(0, capPool.ID, kernel.ReserveCurrency, 10_000_000_000, "test:seed")
	_ = ws.Ledger.Mint(0, treasury.ID, kernel.ReserveCurrency, 10_000_000_000, "test:seed")
	_ = ws.Ledger.Mint(0, fxPool.ID, kernel.ReserveCurrency, 10_000_000_000, "test:seed")
	_ = ws.Ledger.Mint(0, fxPool.ID, "eur", 10_000_000_000, "test:seed")
	_ = ws.Ledger.Mint(0, owner.ID, kernel.ReserveCurrency, 5_000_000, "test:seed")

	foEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true})
	_ = ws.Ledger.Mint(0, foEnt.ID, kernel.ReserveCurrency, 240_000_000, "test:seed") // $2.4M NAV vs $1M GP + $1M LP = 20% gain!
	_ = kernel.SetComponent(foEnt, comps, modern.CompFamilyOffice, modern.FamilyOfficeComponent{
		OwnerID: owner.ID, CountryID: country.ID, Currency: kernel.ReserveCurrency,
		Tier: modern.FOTierMFO, GPCapital: 100_000_000, ExternalLPCapital: 100_000_000,
		ExternalLPNAV: 120_000_000, HighWaterMark: 100_000_000, PriorYearLPNAV: 100_000_000,
	})

	// Property + HELOC.
	propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(propEnt, comps, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: kernel.ReserveCurrency, CurrentValue: 100_000_000, IsPrimary: true, Condition: 90,
	})
	helocEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	hContract := ws.Contracts.Add(kernel.Contract{
		Kind: "heloc", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt,
		Payer: owner.ID, Payee: hhPool.ID, Resource: kernel.ReserveCurrency, Amount: 100_000, Active: true,
	})
	_ = kernel.SetComponent(helocEnt, comps, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindHELOC, CountryID: country.ID, Currency: kernel.ReserveCurrency,
		LenderID: hhPool.ID, CollateralEntityID: propEnt.ID, ContractID: hContract.ID,
		RemainingPrincipal: 10_000_000, RemainingMonths: 200, AnnualRate: 0.06, LienRank: 2,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: helocEnt.ID, Kind: kernel.RelOwes})

	// Standing remittance + YTD capital loss for month-12 rollover.
	remContract := ws.Contracts.Add(kernel.Contract{
		Kind: "remittance", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityDiscretionary,
		Payer: owner.ID, Payee: parent.ID, Resource: kernel.ReserveCurrency, Amount: 200_000, OnDefault: kernel.DefaultCancel, Active: true,
	})
	var tl *modern.CapitalTaxLedger
	modern.BookCapitalGainOrLoss(&tl, 2026, 6, kernel.ReserveCurrency, 1, 100_000, 600_000)
	_ = kernel.SetComponent(owner, comps, modern.CompPerson, modern.PersonComponent{
		ResidenceCountryID: country.ID, ResidenceCityID: city.ID, FamilyOfficeID: foEnt.ID,
		TaxLedger: tl,
		Remittances: []modern.RemittanceOrder{{
			ID: "r1", RecipientID: parent.ID, ContractID: remContract.ID,
			SendCurrency: kernel.ReserveCurrency, ReceiveCurrency: kernel.ReserveCurrency,
			MonthlyAmountMinor: 200_000, Active: true,
		}},
	})

	ws.Clock.Tick = 12 // Quarter + Year + Month-12 boundary!
	sys := New()
	ctx := &kernel.TickContext{State: ws, Components: comps, Bus: bus}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("accounting tick 12: %v", err)
	}

	if ws.Ledger.Balance(parent.ID, kernel.ReserveCurrency) != 200_000 {
		t.Fatalf("expected 200000 domestic remittance received by parent, got %d", ws.Ledger.Balance(parent.ID, kernel.ReserveCurrency))
	}
	foAfter, _, _ := kernel.GetComponent[modern.FamilyOfficeComponent](foEnt, comps, modern.CompFamilyOffice)
	if foAfter.HighWaterMark <= 100_000_000 {
		t.Fatalf("expected FO HWM raised after 20%% carry, got %d", foAfter.HighWaterMark)
	}
	ownerAfter, _, _ := kernel.GetComponent[modern.PersonComponent](owner, comps, modern.CompPerson)
	if ownerAfter.TaxLedger.LossCarryforward[kernel.ReserveCurrency] <= 0 {
		t.Fatalf("expected unused loss rolled into LossCarryforward on month 12")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed: %v", err)
	}

	// Second pass: cross-currency remittance (USD -> EUR), LP drawdown redemption post-36m lockup, and frozen bond/CD escrow.
	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(deu, comps, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", CPIIndex: 1.0, TreasuryID: treasury.ID, HouseholdPoolID: hhPool.ID, PassportTier: 1,
	})
	ber := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(ber, comps, modern.CompCity, modern.CityComponent{CountryID: deu.ID, MedianFormalWage: 400_000})
	sib := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(sib, comps, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: deu.ID, ResidenceCityID: ber.ID})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: sib.ID, Kind: kernel.RelSibling, Strength: 60})
	ws.Contracts.Add(kernel.Contract{
		Kind: "remittance", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityDiscretionary,
		Payer: owner.ID, Payee: sib.ID, Resource: kernel.ReserveCurrency, Amount: 100_000, OnDefault: kernel.DefaultCancel, Active: true,
	})

	// Frozen bond & CD -> coupons/interest must escrow into FrozenEscrowByCcy.
	fb := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(fb, comps, modern.CompBond, modern.BondHoldingComponent{
		CountryID: country.ID, Currency: kernel.ReserveCurrency, Principal: 1_000_000, CouponRate: 0.06, YieldRate: 0.06, MaturityTick: 100, FrozenByCountryID: deu.ID,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: fb.ID, Kind: kernel.RelOwns})
	fd := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(fd, comps, modern.CompDeposit, modern.DepositComponent{
		CountryID: country.ID, Currency: kernel.ReserveCurrency, Principal: 1_000_000, AnnualRate: 0.06, MaturityTick: 100, FrozenByCountryID: deu.ID,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: fd.ID, Kind: kernel.RelOwns})

	// Trigger LP drawdown redemption (>10% loss post 36m lockup) + FO OpEx contract sync + FO TaxLedger rollover.
	opexC := ws.Contracts.Add(kernel.Contract{
		Kind: "fo_opex", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityDiscretionary,
		Payer: foEnt.ID, Payee: hhPool.ID, Resource: kernel.ReserveCurrency, Amount: 2_500_000, Active: true,
	})
	var foTL *modern.CapitalTaxLedger
	modern.BookCapitalGainOrLoss(&foTL, 2026, 40, kernel.ReserveCurrency, 2, 50_000, 150_000)
	foAfter.OpExContractID = opexC.ID
	foAfter.TaxLedger = foTL
	foAfter.PriorYearLPNAV = 200_000_000
	foAfter.LastFundraiseTick = 0
	foAfter.LastCarryTick = 0
	_ = kernel.SetComponent(foEnt, comps, modern.CompFamilyOffice, foAfter)

	// Embargo-blocked remittance contract to cover blocked branch.
	ws.Graph.Add(kernel.Relation{From: country.ID, To: deu.ID, Kind: kernel.RelSanctions, Strength: 0.90})
	ws.Clock.Tick = 48
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("accounting tick 48: %v", err)
	}
	// Remove embargo and tick again so cross-currency USD->EUR remittance settles cleanly.
	for _, rid := range ws.Graph.FindBetween(country.ID, deu.ID, kernel.RelSanctions) {
		ws.Graph.Remove(rid)
	}
	ws.Clock.Tick = 49
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("accounting tick 49: %v", err)
	}
	if ws.Ledger.Balance(sib.ID, "eur") <= 0 {
		t.Fatal("expected EUR received from cross-currency USD->EUR remittance")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed after tick 49: %v", err)
	}
}
