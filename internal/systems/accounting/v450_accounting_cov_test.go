package accounting

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func setupV450AccountingWorld(seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, *kernel.EventBus, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.90},
		{ID: "nok", Symbol: "kr", BaseFX: 10.0},
	}, 1, 2, 3)
	ws.RedenomFactor["usd"] = 1.0
	ws.RedenomFactor["eur"] = 1.0
	ws.RedenomFactor["nok"] = 1.0
	ws.Ledger.FXRates["eur"] = 0.90
	ws.Ledger.FXRates["nok"] = 10.0

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	treas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	fxPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	fxRev := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	ws.Ledger.FXPoolID = fxPool.ID
	ws.Ledger.FXSpreadRevID = fxRev.ID
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 2_000_000_000, "init")
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 2_000_000_000, "init")
	_ = ws.Ledger.Mint(0, treas.ID, "usd", 2_000_000_000, "init")
	_ = ws.Ledger.Mint(0, fxPool.ID, "usd", 2_000_000_000, "init")
	_ = ws.Ledger.Mint(0, fxPool.ID, "eur", 2_000_000_000, "init")
	_ = ws.Ledger.Mint(0, fxPool.ID, "nok", 2_000_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			statPolicyRate:           0.05,
			statInflation:            0.03,
			"modern:stat:gdp_growth": 0.02,
		},
	})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:                 "USA",
		Currency:             "usd",
		CPIIndex:             1.0,
		IncomeTaxRate:        0.30,
		CapGainsTaxRate:      0.20,
		AccountOwnershipRate: 0.95,
		HouseholdPoolID:      hh.ID,
		TreasuryID:           treas.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID:        country.ID,
		MedianFormalWage: 500_000,
		MonthlyDepthUSD:  1_000_000_000,
	})
	return ws, reg, kernel.NewEventBus(), hh.ID, capPool.ID, treas.ID, country.ID, city.ID
}

func TestV450AccountingRedenomTrustYieldCDFrozenAndOffshoreUSResidual(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, capPoolID, treasID, countryID, _ := setupV450AccountingWorld(4560)
	sys := New()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// 1. onRedenominate across ReverseMortgage fields, Bonds, Deposits, and SavingsAccount!
	loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(loanEnt, reg, modern.CompLoan, modern.LoanComponent{
		Currency:            "usd",
		OriginalPrincipal:   1_000_000,
		RemainingPrincipal:  800_000,
		CreditLimit:         500_000,
		ReverseMonthlyDraw:  20_000,
		ReverseMaxPrincipal: 900_000,
	})
	bondEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bondEnt, reg, modern.CompBond, modern.BondHoldingComponent{
		Currency: "usd", Principal: 500_000, OriginalPrincipal: 500_000, PurchaseCost: 480_000,
	})
	depEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(depEnt, reg, modern.CompDeposit, modern.DepositComponent{
		Currency: "usd", Principal: 300_000, AccruedInterest: 10_000, AnnualRate: 0.04, CountryID: countryID, FrozenByCountryID: countryID, MaturityTick: 5,
	})
	savEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(savEnt, reg, modern.CompSavings, modern.SavingsAccountComponent{
		Currency: "usd", Balance: 200_000, AccruedInterest: 5_000, CountryID: countryID,
	})
	if err := sys.onRedenominate(ctx, kernel.Event{Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10}}); err != nil {
		t.Fatalf("onRedenominate failed: %v", err)
	}
	lcR, _, _ := kernel.GetComponent[modern.LoanComponent](loanEnt, reg, modern.CompLoan)
	if lcR.ReverseMonthlyDraw != 2_000 || lcR.ReverseMaxPrincipal != 90_000 || lcR.CreditLimit != 50_000 {
		t.Fatalf("unexpected redenominated loan: %+v", lcR)
	}
	bR, _, _ := kernel.GetComponent[modern.BondHoldingComponent](bondEnt, reg, modern.CompBond)
	if bR.Principal != 50_000 || bR.OriginalPrincipal != 50_000 || bR.PurchaseCost != 48_000 {
		t.Fatalf("unexpected redenominated bond: %+v", bR)
	}

	// 2. settleTrustFundYield clamping (low <0.015 and high >0.055 + capRate < policyRate) + frozen CD escrow!
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	escrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, escrow.ID, "usd", 1_000_000, "trust_corpus")
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: depEnt.ID, Kind: kernel.RelOwns})

	// High policy rate country (15% policy, 10% inflation -> raw=0.125 -> annual=0.10 -> clamped to 0.055)
	cEnt := ws.Entities.Get(countryID)
	cEnt.BaseStats[statPolicyRate] = 0.15
	cEnt.BaseStats[statInflation] = 0.10
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           40,
		ResidenceCountryID: countryID,
		TrustFunds: []modern.TrustFundAccount{
			{ID: "tf1", EscrowEntityID: escrow.ID, Currency: "usd", Status: modern.TrustStatusLocked},
			{ID: "tf_empty", EscrowEntityID: 0, Status: modern.TrustStatusLocked},
		},
	})
	ws.Clock.Tick = 12
	if err := sys.settleTrustFundYield(ctx); err != nil {
		t.Fatalf("settleTrustFundYield high failed: %v", err)
	}
	if ws.Ledger.Balance(escrow.ID, "usd") <= 1_000_000 {
		t.Fatalf("expected positive trust fund yield credited to escrow")
	}
	// Low policy rate (<0.015 clamp)
	cEnt.BaseStats[statPolicyRate] = 0.005
	cEnt.BaseStats[statInflation] = 0.005
	if err := sys.settleTrustFundYield(ctx); err != nil {
		t.Fatalf("settleTrustFundYield low failed: %v", err)
	}

	// Frozen CD routes interest to escrowFrozenIncome & skips maturity while frozen!
	if err := sys.settleFixedDeposits(ctx); err != nil {
		t.Fatalf("settleFixedDeposits frozen failed: %v", err)
	}
	if !depEnt.Alive {
		t.Fatalf("expected frozen CD to stay alive past MaturityTick")
	}
	pcFrozen, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcFrozen.FrozenEscrowByCcy["usd"] <= 0 {
		t.Fatalf("expected frozen CD interest accrued to FrozenEscrowByCcy")
	}
	// escrowFrozenIncome zero/nil guard
	if err := escrowFrozenIncome(ctx, 0, actor.ID, "usd", 0); err != nil {
		t.Fatalf("expected nil on zero escrowFrozenIncome")
	}

	// 3. settleOffshorePrivateBankYield with US citizen residing in low-tax foreign country -> triggers both HostPITLocal & USResidualLocal!
	lowTaxTreas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, lowTaxTreas.ID, "usd", 500_000_000, "init")
	lowTaxCty := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statPolicyRate: 0.06},
	})
	_ = kernel.SetComponent(lowTaxCty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:          "SGP",
		Currency:      "usd",
		IncomeTaxRate: 0.10,
		TreasuryID:    lowTaxTreas.ID,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:              45,
		ResidenceCountryID:    lowTaxCty.ID,
		TaxResidencyCountryID: lowTaxCty.ID,
		CitizenshipCountryID:  countryID, // USA citizen -> US residual tax!
		CitizenshipISO3s:      []string{"USA"},
		OffshoreJurisdiction:  "SGP",
		OffshoreBalanceUSD:    modern.OffshorePrivateBankMinUSD * 4,
	})
	usTreasBefore := ws.Ledger.Balance(treasID, "usd")
	if err := sys.settleOffshorePrivateBankYield(ctx); err != nil {
		t.Fatalf("settleOffshorePrivateBankYield failed: %v", err)
	}
	if ws.Ledger.Balance(treasID, "usd") <= usTreasBefore {
		t.Fatalf("expected US residual passive tax transferred to US treasury")
	}
	_ = capPoolID
}

func TestV450AccountingFamilyOfficeHELOCRemittanceAndTaxRollover(t *testing.T) {
	t.Parallel()
	ws, reg, bus, hhID, capPoolID, _, countryID, cityID := setupV450AccountingWorld(4561)
	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// 1. settleFamilyOffices: LP carry with 0 liquid cash -> AccruedCarry, LP redemption with >10% drawdown + illiquid RaiseEstateLiquidityUSD, ExternalLPCapital==0 zeroing!
	owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = owner.ID
	_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           50,
		ResidenceCountryID: countryID,
		ResidenceCityID:    cityID,
		ComplianceRisk:     60.0, // >= 50 triggers LP redemption post-lockup
		TaxLedger:          &modern.CapitalTaxLedger{TaxYear: 2026, YTDRealizedLoss: map[kernel.ResourceID]kernel.Amount{"usd": 1_000_000}},
	})
	foEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true})
	// Hold equity asset inside FO so NAV > 0 while liquid cash = 0 -> triggers AccruedCarry & RaiseEstateLiquidityUSD!
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{Currency: "usd", Price: 1_000_000, SectorID: "tech"})
	ws.Graph.Add(kernel.Relation{From: foEnt.ID, To: mkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 100_000}})
	opexContract := ws.Contracts.Add(kernel.Contract{
		Kind: "fo_opex", Direction: kernel.DirectionOutflow, Payer: foEnt.ID, Payee: hhID, Resource: "usd", Amount: 25_000, Active: true,
	})
	_ = kernel.SetComponent(foEnt, reg, modern.CompFamilyOffice, modern.FamilyOfficeComponent{
		OwnerID:           owner.ID,
		CountryID:         countryID,
		Currency:          "usd",
		GPCapital:         20_000_000,
		ExternalLPCapital: 20_000_000,
		ExternalLPNAV:     50_000_000,
		PriorYearLPNAV:    80_000_000,
		HighWaterMark:     0, // triggers HWM init
		LastFundraiseTick: 1,
		OpExContractID:    opexContract.ID,
		TaxLedger:         &modern.CapitalTaxLedger{TaxYear: 2026, YTDRealizedLoss: map[kernel.ResourceID]kernel.Amount{"usd": 500_000}},
	})
	// Second FO with ExternalLPCapital == 0 to hit zeroing branch.
	foZero := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true})
	_ = kernel.SetComponent(foZero, reg, modern.CompFamilyOffice, modern.FamilyOfficeComponent{
		OwnerID: owner.ID, CountryID: countryID, Currency: "usd", ExternalLPCapital: 0, ExternalLPNAV: 999,
	})
	ws.Clock.Tick = 48 // quarter + year + post-36m lockup!
	if err := sys.settleFamilyOffices(ctx); err != nil {
		t.Fatalf("settleFamilyOffices failed: %v", err)
	}
	foAfter, _, _ := kernel.GetComponent[modern.FamilyOfficeComponent](foEnt, reg, modern.CompFamilyOffice)
	if foAfter.AccruedCarry <= 0 {
		t.Fatalf("expected AccruedCarry > 0 when FO had 0 cash at carry calculation, got %d", foAfter.AccruedCarry)
	}
	foZeroAfter, _, _ := kernel.GetComponent[modern.FamilyOfficeComponent](foZero, reg, modern.CompFamilyOffice)
	if foZeroAfter.ExternalLPNAV != 0 {
		t.Fatalf("expected ExternalLPNAV zeroed when ExternalLPCapital==0, got %d", foZeroAfter.ExternalLPNAV)
	}

	// 2. rolloverCapitalTaxLedgers on month 12 for both Person (USA $3k ordinary offset rebate) & FO!
	if err := sys.rolloverCapitalTaxLedgers(ctx); err != nil {
		t.Fatalf("rolloverCapitalTaxLedgers failed: %v", err)
	}
	if ws.Ledger.Balance(owner.ID, "usd") <= 0 {
		t.Fatalf("expected USA $3,000 capital-loss ordinary income rebate credited to owner")
	}

	// 3. syncHELOCLimits with senior mortgage debt attached to property + borrower credit score!
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	seniorLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(seniorLoan, reg, modern.CompLoan, modern.LoanComponent{Currency: "usd", RemainingPrincipal: 30_000_000})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{CurrentValue: 80_000_000, IsPrimary: true, LoanEntityID: seniorLoan.ID})
	heloc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(heloc, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindHELOC, Currency: "usd", CountryID: countryID, CollateralEntityID: prop.ID, RemainingPrincipal: 5_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: heloc.ID, Kind: kernel.RelOwes})
	if err := sys.syncHELOCLimits(ctx); err != nil {
		t.Fatalf("syncHELOCLimits failed: %v", err)
	}
	helocAfter, _, _ := kernel.GetComponent[modern.LoanComponent](heloc, reg, modern.CompLoan)
	if helocAfter.CreditLimit <= 0 {
		t.Fatalf("expected positive HELOC credit limit computed net of senior mortgage, got %d", helocAfter.CreditLimit)
	}

	// 4. settleRemittanceContract: dead entity cancel, sanctions block, insufficient funds DefaultCancel, and cross-currency sibling bond lift!
	cDead := &kernel.Contract{Payer: 99999, Payee: owner.ID, Resource: "usd", Amount: 10_000, Active: true}
	_ = sys.settleRemittanceContract(ctx, cDead, 1_000_000)
	if cDead.Active {
		t.Fatalf("expected remittance with missing payer deactivated")
	}
	cEU := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cEU, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "eur", CPIIndex: 1.0})
	sib := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(sib, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 32, ResidenceCountryID: cEU.ID})
	sibRel := ws.Graph.Add(kernel.Relation{From: owner.ID, To: sib.ID, Kind: kernel.RelSibling, Strength: 50})

	// Sanctions block first.
	sancRel := ws.Graph.Add(kernel.Relation{From: countryID, To: cEU.ID, Kind: kernel.RelSanctions, Strength: 95})
	cRem := &kernel.Contract{Payer: owner.ID, Payee: sib.ID, Resource: "usd", Amount: 100_000, OnDefault: kernel.DefaultCancel, Active: true}
	_ = sys.settleRemittanceContract(ctx, cRem, 1_000_000_000)
	if cRem.MissedStreak != 1 {
		t.Fatalf("expected sanctioned remittance to accrue MissedStreak=1, got %d", cRem.MissedStreak)
	}
	ws.Graph.Remove(sancRel.ID)

	// Insufficient funds -> DefaultCancel at MissedStreak >= 2.
	cBig := &kernel.Contract{Payer: owner.ID, Payee: sib.ID, Resource: "usd", Amount: 999_999_999, MissedStreak: 1, OnDefault: kernel.DefaultCancel, Active: true}
	_ = sys.settleRemittanceContract(ctx, cBig, 1_000_000_000)
	if cBig.Active {
		t.Fatalf("expected DefaultCancel remittance deactivated on 2nd missed streak")
	}

	// Funded cross-currency USD->EUR remittance boosts sibling bond strength!
	_ = ws.Ledger.Mint(ws.Clock.Tick, owner.ID, "usd", 1_000_000, "remit_fund")
	if err := sys.settleRemittanceContract(ctx, cRem, 1_000_000_000); err != nil {
		t.Fatalf("funded remittance failed: %v", err)
	}
	if ws.Graph.Get(sibRel.ID).Strength <= 50 || ws.Ledger.Balance(sib.ID, "eur") <= 0 {
		t.Fatalf("expected EUR remittance delivered and sibling bond strengthened")
	}
	_ = capPoolID
}

func TestV450AccountingSavingsBenefitsFoundationsAngelLPAndSBLOCMarginCall(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, capPoolID, treasID, countryID, cityID := setupV450AccountingWorld(4562)
	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// 1. settleSavingsAccounts: tpyF<=0 fallback, unbanked skipped, non-formal HYSA skipped, zero-rate skipped.
	ws.Clock.Calendar.TicksPerYear = 0
	unbanked := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(unbanked, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 25, BankingTier: modern.BankingTierUnbanked})
	savUnb := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(savUnb, reg, modern.CompSavings, modern.SavingsAccountComponent{Currency: "usd", Balance: 100_000, CountryID: countryID})
	ws.Graph.Add(kernel.Relation{From: unbanked.ID, To: savUnb.ID, Kind: kernel.RelOwns})

	mobOnly := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(mobOnly, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 25, BankingTier: modern.BankingTierMobileMoney})
	savHYSA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(savHYSA, reg, modern.CompSavings, modern.SavingsAccountComponent{Currency: "usd", Balance: 100_000, CountryID: countryID, IsMobileMicro: false})
	ws.Graph.Add(kernel.Relation{From: mobOnly.ID, To: savHYSA.ID, Kind: kernel.RelOwns})

	// Zero policy rate country -> annualRate <= 0 branch.
	zeroCty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{statPolicyRate: 0.0}})
	_ = kernel.SetComponent(zeroCty, reg, modern.CompCountry, modern.CountryComponent{ISO3: "JPN", Currency: "usd", TreasuryID: treasID, AccountOwnershipRate: 0.95})
	formal := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(formal, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, BankingTier: modern.BankingTierFormalBank})
	savZero := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(savZero, reg, modern.CompSavings, modern.SavingsAccountComponent{Currency: "usd", Balance: 100_000, CountryID: zeroCty.ID})
	ws.Graph.Add(kernel.Relation{From: formal.ID, To: savZero.ID, Kind: kernel.RelOwns})
	if err := sys.settleSavingsAccounts(ctx); err != nil {
		t.Fatalf("settleSavingsAccounts failed: %v", err)
	}
	ws.Clock.Calendar.TicksPerYear = 12

	// 2. settleNamedBenefitsAndDividends: Tick==0 guard, clearing ActiveChildBenefitKey & ActiveDisabilityBenefitKey, and October NOR sovereign dividend via CitizenshipISO3s!
	ws.Clock.Tick = 0
	if err := sys.settleNamedBenefitsAndDividends(ctx); err != nil {
		t.Fatalf("Tick 0 benefits guard failed: %v", err)
	}
	norCty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(norCty, reg, modern.CompCountry, modern.CountryComponent{ISO3: "NOR", Currency: "nok", CPIIndex: 1.0, TreasuryID: treasID})
	norCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(norCity, reg, modern.CompCity, modern.CityComponent{CountryID: norCty.ID, MedianFormalWage: 5_000_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statStress: 20, "core:stat:reputation": 30}})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:                   35,
		ResidenceCountryID:         norCty.ID,
		ResidenceCityID:            norCity.ID,
		CitizenshipCountryID:       countryID, // != norCty.ID, so matched via CitizenshipISO3s!
		CitizenshipISO3s:           []string{"NOR"},
		ActiveChildBenefitKey:      "old_child_key",
		ActiveDisabilityBenefitKey: "old_dis_key",
	})
	ws.Clock.Tick = 9 // SubUnit(9) == 10 (October) in 0-indexed monthly calendar? Let's check SubUnit(10)!
	for tk := kernel.Tick(9); tk <= 11; tk++ {
		if ws.Clock.SubUnit(tk) == 10 {
			ws.Clock.Tick = tk
			break
		}
	}
	if err := sys.settleNamedBenefitsAndDividends(ctx); err != nil {
		t.Fatalf("settleNamedBenefitsAndDividends failed: %v", err)
	}
	pcBen, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcBen.ActiveChildBenefitKey != "" || pcBen.ActiveDisabilityBenefitKey != "" {
		t.Fatalf("expected stale child/disability benefit keys cleared, got child=%q dis=%q", pcBen.ActiveChildBenefitKey, pcBen.ActiveDisabilityBenefitKey)
	}
	if ws.Ledger.Balance(actor.ID, "nok") <= 0 {
		t.Fatalf("expected NOR October sovereign citizen dividend paid via CitizenshipISO3s")
	}

	// 3. settlePrivateFoundations (>=5x corpus repGain=2.4 + useful circle lift), Angel (DealNameKey + writeoff/unicorn), LP (loss booking + interimDist)!
	fEscrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, fEscrow.ID, "usd", modern.FoundationMinCorpusUSD*6, "big_foundation")
	useful := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: useful.ID, Kind: kernel.RelInvestor, Strength: 60, Tags: []string{"circle:useful"}})

	etfMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(etfMkt, reg, modern.CompMarket, modern.MarketComponent{
		SectorID: "etf_world", Currency: "usd", Price: 120_000, CountryID: countryID,
		History: []kernel.Amount{100_000, 102_000, 105_000, 108_000, 110_000, 112_000, 115_000, 118_000, 120_000},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           45,
		ResidenceCountryID: countryID,
		ResidenceCityID:    cityID,
		Foundation:         &modern.PrivateFoundationAccount{EscrowEntityID: fEscrow.ID, Currency: "usd", EstablishedTick: 12, Focus: "science"},
		AngelInvestments: []modern.AngelInvestment{
			{DealNameKey: "modern.angel.alpha", SectorID: "biotech", Currency: "usd", InvestedLocal: 500_000, Status: modern.PrivateWealthStatusActive, EntryTick: 1, MaturityTick: 24, TechWaveBonus: 0.3, InvestorEdge: 0.2},
			{DealNameEN: "Beta", DealNameRU: "Бета", SectorID: "consumer", Currency: "usd", InvestedLocal: 500_000, Status: modern.PrivateWealthStatusActive, EntryTick: 2, MaturityTick: 24},
		},
		LPFundCommitments: []modern.LPFundCommitment{
			{FundNameKey: "modern.lp.buyout", Strategy: modern.LPStrategyPEBuyout, Currency: "usd", CommittedLocal: 2_000_000, CalledLocal: 1_900_000, RemainingCalls: 1, NextCallTick: 24, EntryTick: 1, MaturityTick: 73, Status: modern.PrivateWealthStatusActive},
			{FundNameEN: "MatureLoss", FundNameRU: "MatureLoss", Strategy: modern.LPStrategyVCGrowth, Currency: "usd", CommittedLocal: 2_000_000, CalledLocal: 2_000_000, DilutionPenaltyBps: 9000, EntryTick: 1, MaturityTick: 24, Status: modern.PrivateWealthStatusActive},
		},
	})
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 1_000_000, "lp_call_cash")
	ws.Clock.Tick = 24
	if err := sys.settlePrivateFoundations(ctx); err != nil {
		t.Fatalf("settlePrivateFoundations failed: %v", err)
	}
	if err := sys.settleAngelAndLPFunds(ctx); err != nil {
		t.Fatalf("settleAngelAndLPFunds failed: %v", err)
	}
	if ref := angelDealTextRef(&modern.AngelInvestment{DealNameKey: "k"}); ref.Key != "k" {
		t.Fatalf("expected DealNameKey ref")
	}

	// 4. enforceSBLOCMarginCalls: full + partial equity liquidation (using qty fallback), bond liquidation, full loan payoff & contract deactivation!
	sblocBorrower := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statStress: 10}})
	ws.ActiveActorID = sblocBorrower.ID
	_ = kernel.SetComponent(sblocBorrower, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: countryID, ResidenceCityID: cityID})

	eq1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(eq1, reg, modern.CompMarket, modern.MarketComponent{Currency: "usd", Price: 100_000, CountryID: countryID})
	eq2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(eq2, reg, modern.CompMarket, modern.MarketComponent{Currency: "usd", Price: 100_000, CountryID: countryID})
	// eq1: small holding (full liquidation, uses qty fallback without qty_millis); eq2: larger holding (partial liquidation); plus bond!
	ws.Graph.Add(kernel.Relation{From: sblocBorrower.ID, To: eq1.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 1, "cost_basis": 50_000}})
	ws.Graph.Add(kernel.Relation{From: sblocBorrower.ID, To: eq2.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 10_000, "cost_basis": 400_000}})

	bondCol := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bondCol, reg, modern.CompBond, modern.BondHoldingComponent{
		Currency: "usd", CountryID: countryID, Principal: 500_000, OriginalPrincipal: 500_000, CouponRate: 0.05, MaturityTick: 100,
	})
	ws.Graph.Add(kernel.Relation{From: sblocBorrower.ID, To: bondCol.ID, Kind: kernel.RelOwns})

	sblocContract := ws.Contracts.Add(kernel.Contract{
		Kind: "loan_payment", Direction: kernel.DirectionOutflow, Payer: sblocBorrower.ID, Payee: capPoolID, Resource: "usd", Amount: 50_000, Active: true,
	})
	sblocLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(sblocLoan, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind:           modern.LoanKindSBLOC,
		Currency:           "usd",
		LenderID:           0, // fallback to capPoolID
		RemainingPrincipal: 1_500_000,
		AnnualRate:         0.08,
		ContractID:         sblocContract.ID,
	})
	ws.Graph.Add(kernel.Relation{From: sblocBorrower.ID, To: sblocLoan.ID, Kind: kernel.RelOwes})

	if err := sys.enforceSBLOCMarginCalls(ctx); err != nil {
		t.Fatalf("enforceSBLOCMarginCalls failed: %v", err)
	}
	lcSblocAfter, _, _ := kernel.GetComponent[modern.LoanComponent](sblocLoan, reg, modern.CompLoan)
	if lcSblocAfter.MarginCallCount != 1 || lcSblocAfter.RemainingPrincipal >= 1_500_000 {
		t.Fatalf("expected SBLOC margin call liquidation reducing principal: count=%d rem=%d", lcSblocAfter.MarginCallCount, lcSblocAfter.RemainingPrincipal)
	}
	if bondCol.Alive {
		t.Fatalf("expected pledged bond liquidated during SBLOC margin call")
	}
}

func TestV450AccountingTickContractsCoBorrowerBondsReverseAndErrorPropagation(t *testing.T) {
	t.Parallel()
	ws, reg, bus, hhID, capPoolID, treasID, countryID, cityID := setupV450AccountingWorld(4563)
	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// 1. Tick outflow edge cases: dead payer contract deactivation, mortgage CoBorrower share, partial arrears step,
	// PMI drop at <=80% LTV with remMo==0 -> 1, TIPS bond (OriginalPrincipal<=0, ratio<1.0, CouponRate<=0, Frozen),
	// Reverse mortgage (no borrower, dead borrower, unowned collateral, CreditLimit fallback), and moneylender guards!
	deadPayer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	cDeadOut := ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Direction: kernel.DirectionOutflow, Payer: deadPayer.ID, Payee: hhID, Resource: "usd", Amount: 50_000, ArrearsAmount: 10_000, Active: true,
	})

	borrower := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statStress: 15, "core:stat:credit_score": 700}})
	coBorrower := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = borrower.ID
	_ = kernel.SetComponent(borrower, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: countryID, ResidenceCityID: cityID})
	_ = kernel.SetComponent(coBorrower, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: countryID, ResidenceCityID: cityID})
	_ = ws.Ledger.Mint(0, borrower.ID, "usd", 1_000_000, "borrower_cash")
	_ = ws.Ledger.Mint(0, coBorrower.ID, "usd", 1_000_000, "coborrower_cash")

	home := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(home, reg, modern.CompProperty, modern.PropertyComponent{CurrentValue: 1_000_000, IsPrimary: true})
	ws.Graph.Add(kernel.Relation{From: borrower.ID, To: home.ID, Kind: kernel.RelOwns})

	mortContract := ws.Contracts.Add(kernel.Contract{
		Kind: "mortgage", Direction: kernel.DirectionOutflow, Payer: borrower.ID, Payee: hhID, Resource: "usd", Amount: 200_000, ArrearsAmount: 1_500_000, Active: true,
	})
	mortLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(mortLoan, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind:           modern.LoanKindMortgage,
		Currency:           "usd",
		RemainingPrincipal: 500_000,
		AnnualRate:         0.06,
		PMISpread:          0.01,
		RemainingMonths:    0, // triggers remMo < 1 -> 1 when PMI drops!
		CollateralEntityID: home.ID,
		CoBorrowerID:       coBorrower.ID,
		CoBorrowerShareBps: 5000,
		ContractID:         mortContract.ID,
	})
	ws.Graph.Add(kernel.Relation{From: borrower.ID, To: mortLoan.ID, Kind: kernel.RelOwes})

	// TIPS bond with OriginalPrincipal=0, IndexBaseCPI=2.0 (ratio < 1.0), CouponRate=0, FrozenByCountryID!=0 + unowned bond + missing country bond.
	tipsBond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(tipsBond, reg, modern.CompBond, modern.BondHoldingComponent{
		Currency: "usd", CountryID: countryID, Principal: 500_000, IsInflationLinked: true, IndexBaseCPI: 2.0, CouponRate: 0, FrozenByCountryID: countryID,
	})
	ws.Graph.Add(kernel.Relation{From: borrower.ID, To: tipsBond.ID, Kind: kernel.RelOwns})
	badCtyBond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(badCtyBond, reg, modern.CompBond, modern.BondHoldingComponent{Currency: "usd", CountryID: 99999, Principal: 100_000})
	unownedBond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(unownedBond, reg, modern.CompBond, modern.BondHoldingComponent{Currency: "usd", CountryID: countryID, Principal: 100_000})

	// Reverse mortgages: no borrower, dead borrower, unowned collateral, and active with ReverseMaxPrincipal=0 (CreditLimit fallback).
	rmNoBor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(rmNoBor, reg, modern.CompLoan, modern.LoanComponent{LoanKind: modern.LoanKindReverseMortgage, Currency: "usd"})
	rmDeadBor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(rmDeadBor, reg, modern.CompLoan, modern.LoanComponent{LoanKind: modern.LoanKindReverseMortgage, Currency: "usd"})
	ws.Graph.Add(kernel.Relation{From: deadPayer.ID, To: rmDeadBor.ID, Kind: kernel.RelOwes})
	rmUnownedProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(rmUnownedProp, reg, modern.CompLoan, modern.LoanComponent{LoanKind: modern.LoanKindReverseMortgage, Currency: "usd", CollateralEntityID: 99999})
	ws.Graph.Add(kernel.Relation{From: borrower.ID, To: rmUnownedProp.ID, Kind: kernel.RelOwes})
	rmLive := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(rmLive, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindReverseMortgage, Currency: "usd", LenderID: hhID, CollateralEntityID: home.ID,
		CreditLimit: 300_000, ReverseMonthlyDraw: 50_000, RemainingPrincipal: 100_000, AnnualRate: 0.05,
	})
	ws.Graph.Add(kernel.Relation{From: borrower.ID, To: rmLive.ID, Kind: kernel.RelOwes})

	// Moneylender guards (no borrower & dead borrower).
	mlNoBor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(mlNoBor, reg, modern.CompLoan, modern.LoanComponent{LoanKind: modern.LoanKindMoneylender, RemainingPrincipal: 10_000})
	mlDead := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(mlDead, reg, modern.CompLoan, modern.LoanComponent{LoanKind: modern.LoanKindMoneylender, RemainingPrincipal: 10_000})
	ws.Graph.Add(kernel.Relation{From: deadPayer.ID, To: mlDead.ID, Kind: kernel.RelOwes})

	// SBLOC zero-balance skip + full payoff & contract deactivation + partial cash fallback!
	sblocZero := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(sblocZero, reg, modern.CompLoan, modern.LoanComponent{LoanKind: modern.LoanKindSBLOC, Currency: "usd", RemainingPrincipal: 0})
	ws.Graph.Add(kernel.Relation{From: borrower.ID, To: sblocZero.ID, Kind: kernel.RelOwes})

	sblocPayoffC := ws.Contracts.Add(kernel.Contract{
		Kind: "sbloc", Direction: kernel.DirectionOutflow, Payer: coBorrower.ID, Payee: capPoolID, Resource: "usd", Amount: 5_000, Active: true,
	})
	sblocPayoff := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(sblocPayoff, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindSBLOC, Currency: "usd", LenderID: capPoolID, RemainingPrincipal: 100_000, AnnualRate: 0.08, ContractID: sblocPayoffC.ID,
	})
	ws.Graph.Add(kernel.Relation{From: coBorrower.ID, To: sblocPayoff.ID, Kind: kernel.RelOwes})

	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick failed: %v", err)
	}
	if cDeadOut.Active || cDeadOut.ArrearsAmount != 0 {
		t.Fatalf("expected dead payer contract deactivated with zero arrears")
	}
	mortAfter, _, _ := kernel.GetComponent[modern.LoanComponent](mortLoan, reg, modern.CompLoan)
	if mortAfter.PMISpread != 0 {
		t.Fatalf("expected PMI dropped to 0 at <=80%% LTV, got %.4f", mortAfter.PMISpread)
	}
	if sblocPayoffC.Active {
		t.Fatalf("expected SBLOC payoff contract deactivated when RemainingPrincipal reached 0")
	}

	// 2. Cover withholdCapitalGainsTax US residual path directly + LP interimDist taxable gain + remittance FX swap failure!
	lowTaxTreas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	lowTaxCty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(lowTaxCty, reg, modern.CompCountry, modern.CountryComponent{ISO3: "SGP", Currency: "usd", CapGainsTaxRate: 0.0, TreasuryID: lowTaxTreas.ID})
	usExpat := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = ws.Ledger.Mint(ws.Clock.Tick, usExpat.ID, "usd", 1_000_000, "cash")
	expatPC := modern.PersonComponent{
		AgeYears:              40,
		ResidenceCountryID:    lowTaxCty.ID,
		TaxResidencyCountryID: lowTaxCty.ID,
		CitizenshipCountryID:  countryID,
		CitizenshipISO3s:      []string{"USA"},
	}
	usTreasBefore := ws.Ledger.Balance(treasID, "usd")
	withholdCapitalGainsTax(ctx, ws, usExpat.ID, expatPC, lowTaxCty.ID, "usd", 500_000, 500_000, 6, "tax:test_cgt")
	if ws.Ledger.Balance(treasID, "usd") <= usTreasBefore {
		t.Fatalf("expected US residual CGT paid to US treasury")
	}

	// LP interimDist with net gain > 0 triggering tax:lp_cgt!
	lpActor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = lpActor.ID
	_ = kernel.SetComponent(lpActor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           45,
		ResidenceCountryID: countryID,
		ResidenceCityID:    cityID,
		LPFundCommitments: []modern.LPFundCommitment{
			{
				FundNameEN: "GainFund", FundNameRU: "GainFund", Strategy: modern.LPStrategyVCGrowth,
				Currency: "usd", CommittedLocal: 1_000_000, CalledLocal: 1_000_000, DistributedLocal: 1_200_000,
				EntryTick: 1, MaturityTick: 120, TechWaveBonus: 0.4, Status: modern.PrivateWealthStatusActive,
			},
		},
	})
	for tick := kernel.Tick(49); tick <= 109; tick += 12 {
		ws.Clock.Tick = tick
		if err := sys.settleAngelAndLPFunds(ctx); err != nil {
			t.Fatalf("LP interim tick %d failed: %v", tick, err)
		}
	}

	// Remittance SwapFX shortfall (empty FXPool for "nok" -> SwapFX fails -> MissedStreak++ without aborting).
	nokCty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(nokCty, reg, modern.CompCountry, modern.CountryComponent{ISO3: "NOR", Currency: "nok"})
	nokRecip := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(nokRecip, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: nokCty.ID})
	// Temporarily zero FXPoolID so SwapFX fails cleanly without aborting Tick.
	origFXPool := ws.Ledger.FXPoolID
	ws.Ledger.FXPoolID = 0
	cSwapFail := &kernel.Contract{Payer: borrower.ID, Payee: nokRecip.ID, Resource: "usd", Amount: 50_000, Active: true}
	if err := sys.settleRemittanceContract(ctx, cSwapFail, 1_000_000); err != nil {
		t.Fatalf("expected non-fatal SwapFX shortfall, got %v", err)
	}
	ws.Ledger.FXPoolID = origFXPool
	if cSwapFail.MissedStreak != 1 {
		t.Fatalf("expected MissedStreak=1 on SwapFX shortfall, got %d", cSwapFail.MissedStreak)
	}

	// Savings/Benefits/Foundation/FO guard sweeps (dead entities, missing components, missing owners, zero corpus).
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true}) // missing CompFO
	foDeadOwner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true})
	_ = kernel.SetComponent(foDeadOwner, reg, modern.CompFamilyOffice, modern.FamilyOfficeComponent{OwnerID: deadPayer.ID, Currency: "usd"})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: false})
	savNoOwner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(savNoOwner, reg, modern.CompSavings, modern.SavingsAccountComponent{Currency: "usd", Balance: 1000, CountryID: countryID})
	savDeadOwner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(savDeadOwner, reg, modern.CompSavings, modern.SavingsAccountComponent{Currency: "usd", Balance: 1000, CountryID: countryID})
	ws.Graph.Add(kernel.Relation{From: deadPayer.ID, To: savDeadOwner.ID, Kind: kernel.RelOwns})
	savBadCty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(savBadCty, reg, modern.CompSavings, modern.SavingsAccountComponent{Currency: "usd", Balance: 1000, CountryID: 99999})
	ws.Graph.Add(kernel.Relation{From: borrower.ID, To: savBadCty.ID, Kind: kernel.RelOwns})
	_ = sys.settleFamilyOffices(ctx)
	_ = sys.settleSavingsAccounts(ctx)
}

func TestV450AccountingTickErrorPropagationAndOverflowSafety(t *testing.T) {
	t.Parallel()

	// Verify Tick propagates ledger credit-overflow errors cleanly from every financial settlement sub-step
	// instead of silently swallowing conservation failures.
	cases := []struct {
		name  string
		setup func(ws *kernel.WorldState, reg *kernel.ComponentRegistry, hhID, capPoolID, treasID, countryID, cityID kernel.EntityID)
	}{
		{
			name: "sovereign_bond_coupon_overflow",
			setup: func(ws *kernel.WorldState, reg *kernel.ComponentRegistry, hhID, _, _, countryID, _ kernel.EntityID) {
				p := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
				_ = ws.Ledger.Transfer(0, hhID, p.ID, "usd", math.MaxInt64-10, "near_max", true)
				b := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
				_ = kernel.SetComponent(b, reg, modern.CompBond, modern.BondHoldingComponent{Currency: "usd", CountryID: countryID, Principal: 500_000, CouponRate: 0.06})
				ws.Graph.Add(kernel.Relation{From: p.ID, To: b.ID, Kind: kernel.RelOwns})
			},
		},
		{
			name: "fixed_deposit_interest_overflow",
			setup: func(ws *kernel.WorldState, reg *kernel.ComponentRegistry, hhID, _, _, countryID, _ kernel.EntityID) {
				p := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
				_ = ws.Ledger.Transfer(0, hhID, p.ID, "usd", math.MaxInt64-10, "near_max", true)
				d := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
				_ = kernel.SetComponent(d, reg, modern.CompDeposit, modern.DepositComponent{Currency: "usd", CountryID: countryID, Principal: 500_000, AnnualRate: 0.06})
				ws.Graph.Add(kernel.Relation{From: p.ID, To: d.ID, Kind: kernel.RelOwns})
			},
		},
		{
			name: "savings_interest_overflow",
			setup: func(ws *kernel.WorldState, reg *kernel.ComponentRegistry, hhID, _, _, countryID, _ kernel.EntityID) {
				p := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
				_ = kernel.SetComponent(p, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, BankingTier: modern.BankingTierFormalBank})
				_ = ws.Ledger.Transfer(0, hhID, p.ID, "usd", math.MaxInt64-10, "near_max", true)
				sv := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
				_ = kernel.SetComponent(sv, reg, modern.CompSavings, modern.SavingsAccountComponent{Currency: "usd", CountryID: countryID, Balance: 500_000})
				ws.Graph.Add(kernel.Relation{From: p.ID, To: sv.ID, Kind: kernel.RelOwns})
			},
		},
		{
			name: "named_child_benefit_overflow",
			setup: func(ws *kernel.WorldState, reg *kernel.ComponentRegistry, hhID, _, _, countryID, cityID kernel.EntityID) {
				ws.Clock.Tick = 12
				p := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
				ws.ActiveActorID = p.ID
				_ = kernel.SetComponent(p, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: countryID, ResidenceCityID: cityID})
				ch := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
				_ = kernel.SetComponent(ch, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 5})
				ws.Graph.Add(kernel.Relation{From: p.ID, To: ch.ID, Kind: kernel.RelChild})
				_ = ws.Ledger.Transfer(0, hhID, p.ID, "usd", math.MaxInt64-10, "near_max", true)
			},
		},
		{
			name: "trust_fund_yield_overflow",
			setup: func(ws *kernel.WorldState, reg *kernel.ComponentRegistry, hhID, _, _, countryID, _ kernel.EntityID) {
				p := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
				esc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
				_ = ws.Ledger.Transfer(0, hhID, esc.ID, "usd", math.MaxInt64-10, "near_max", true)
				_ = kernel.SetComponent(p, reg, modern.CompPerson, modern.PersonComponent{
					AgeYears: 30, ResidenceCountryID: countryID,
					TrustFunds: []modern.TrustFundAccount{{ID: "tf", EscrowEntityID: esc.ID, Currency: "usd", Status: modern.TrustStatusLocked}},
				})
			},
		},
		{
			name: "offshore_yield_overflow",
			setup: func(ws *kernel.WorldState, reg *kernel.ComponentRegistry, hhID, capPoolID, _, countryID, _ kernel.EntityID) {
				p := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
				_ = kernel.SetComponent(p, reg, modern.CompPerson, modern.PersonComponent{
					AgeYears: 40, ResidenceCountryID: countryID, OffshoreJurisdiction: "CHE", OffshoreBalanceUSD: modern.OffshorePrivateBankMinUSD * 2,
				})
				_ = ws.Ledger.Transfer(0, hhID, capPoolID, "usd", math.MaxInt64-ws.Ledger.Balance(capPoolID, "usd")-10, "near_max", true)
			},
		},
		{
			name: "private_foundation_yield_overflow",
			setup: func(ws *kernel.WorldState, reg *kernel.ComponentRegistry, hhID, _, _, countryID, _ kernel.EntityID) {
				p := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
				esc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
				_ = ws.Ledger.Transfer(0, hhID, esc.ID, "usd", math.MaxInt64-10, "near_max", true)
				_ = kernel.SetComponent(p, reg, modern.CompPerson, modern.PersonComponent{
					AgeYears: 40, ResidenceCountryID: countryID,
					Foundation: &modern.PrivateFoundationAccount{EscrowEntityID: esc.ID, Currency: "usd", EstablishedTick: 1},
				})
			},
		},
		{
			name: "angel_exit_overflow",
			setup: func(ws *kernel.WorldState, reg *kernel.ComponentRegistry, hhID, _, _, countryID, _ kernel.EntityID) {
				ws.Clock.Tick = 24
				p := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
				_ = ws.Ledger.Transfer(0, hhID, p.ID, "usd", math.MaxInt64-10, "near_max", true)
				invs := make([]modern.AngelInvestment, 12)
				for i := range invs {
					invs[i] = modern.AngelInvestment{
						DealNameEN: "A", SectorID: "tech", Currency: "usd", InvestedLocal: 1_000_000,
						Status: modern.PrivateWealthStatusActive, EntryTick: kernel.Tick(i + 1), MaturityTick: 24, TechWaveBonus: 0.5, InvestorEdge: 0.5,
					}
				}
				_ = kernel.SetComponent(p, reg, modern.CompPerson, modern.PersonComponent{
					AgeYears: 40, ResidenceCountryID: countryID, AngelInvestments: invs,
				})
			},
		},
		{
			name: "sbloc_liquidation_overflow",
			setup: func(ws *kernel.WorldState, reg *kernel.ComponentRegistry, hhID, capPoolID, _, countryID, _ kernel.EntityID) {
				p := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
				_ = ws.Ledger.Transfer(0, hhID, p.ID, "usd", math.MaxInt64-10, "near_max", true)
				eq := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
				_ = kernel.SetComponent(eq, reg, modern.CompMarket, modern.MarketComponent{Currency: "usd", Price: 100_000, CountryID: countryID})
				ws.Graph.Add(kernel.Relation{From: p.ID, To: eq.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 1_000}})
				l := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
				_ = kernel.SetComponent(l, reg, modern.CompLoan, modern.LoanComponent{LoanKind: modern.LoanKindSBLOC, Currency: "usd", LenderID: capPoolID, RemainingPrincipal: 500_000})
				ws.Graph.Add(kernel.Relation{From: p.ID, To: l.ID, Kind: kernel.RelOwes})
			},
		},
		{
			name: "remittance_transfer_overflow",
			setup: func(ws *kernel.WorldState, reg *kernel.ComponentRegistry, hhID, _, _, countryID, _ kernel.EntityID) {
				sender := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
				recip := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
				_ = kernel.SetComponent(sender, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: countryID})
				_ = kernel.SetComponent(recip, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: countryID})
				_ = ws.Ledger.Mint(0, sender.ID, "usd", 500_000, "sender")
				_ = ws.Ledger.Transfer(0, hhID, recip.ID, "usd", math.MaxInt64-10, "near_max", true)
				ws.Contracts.Add(kernel.Contract{
					Kind: "remittance", Direction: kernel.DirectionOutflow, Payer: sender.ID, Payee: recip.ID, Resource: "usd", Amount: 100_000, Active: true,
				})
			},
		},
	}

	for i, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ws, reg, bus, hhID, capPoolID, treasID, countryID, cityID := setupV450AccountingWorld(uint64(4570 + i))
			tc.setup(ws, reg, hhID, capPoolID, treasID, countryID, cityID)
			sys := New()
			ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
			if err := sys.Tick(ctx); err == nil {
				t.Fatalf("%s: expected Tick to return ledger overflow error", tc.name)
			}
		})
	}
}

func TestV450AccountingGuardBranchesAndEdgeClamps(t *testing.T) {
	t.Parallel()
	ws, reg, bus, hhID, capPoolID, treasID, countryID, cityID := setupV450AccountingWorld(4590)
	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// 1. borrowerPolicyRate & payerScaledWage fallback guards (missing country/city).
	if r := sys.borrowerPolicyRate(ctx, 99999, "zzz"); r != 0.04 {
		t.Fatalf("expected fallback borrowerPolicyRate 0.04, got %.4f", r)
	}
	noGeoPerson := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(noGeoPerson, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCityID: 99999, ResidenceCountryID: 99999})
	if w := sys.payerScaledWage(ctx, noGeoPerson.ID); w != 0 {
		t.Fatalf("expected 0 payerScaledWage for missing city, got %d", w)
	}
	cityNoCC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityNoCC, reg, modern.CompCity, modern.CityComponent{CountryID: 99999, MedianFormalWage: 400_000})
	pBadCty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pBadCty, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCityID: cityNoCC.ID, ResidenceCountryID: 99999})
	if w := sys.payerScaledWage(ctx, pBadCty.ID); w != 0 {
		t.Fatalf("expected 0 payerScaledWage when country missing, got %d", w)
	}

	// 2. resolveHostOffshoreYieldAndPayer with dead country & dead pool, plus settleOffshorePrivateBankYield non-reserve treasury fallback!
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: false})
	_, _ = sys.resolveHostOffshoreYieldAndPayer(ctx, "ZZZ", 0, treasID)

	// World with only a non-reserve currency (EUR) country treasury -> hits non-reserve usdTreasuryID fallback!
	wsEUR, regEUR, busEUR, _, _, treasEUR, countryEUR, _ := setupV450AccountingWorld(4591)
	_ = kernel.SetComponent(wsEUR.Entities.Get(countryEUR), regEUR, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", TreasuryID: treasEUR,
	})
	_ = sys.settleOffshorePrivateBankYield(&kernel.TickContext{State: wsEUR, Bus: busEUR, Components: regEUR})

	// 3. Trust fund yield guards (dead person, missing country, zero treasury, zero escrow balance) + Fixed deposit guards (unowned, no payer).
	deadP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	emptyCty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(emptyCty, reg, modern.CompCountry, modern.CountryComponent{ISO3: "ZZZ", Currency: "usd", TreasuryID: 0})
	pTrustNoCty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pTrustNoCty, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: 99999,
		TrustFunds: []modern.TrustFundAccount{{ID: "t1", EscrowEntityID: hhID, Currency: "usd", Status: modern.TrustStatusLocked}},
	})
	pTrustNoTreas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pTrustNoTreas, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: emptyCty.ID,
		TrustFunds: []modern.TrustFundAccount{{ID: "t2", EscrowEntityID: hhID, Currency: "usd", Status: modern.TrustStatusLocked}},
	})
	emptyEsc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	pTrustZeroBal := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pTrustZeroBal, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: countryID,
		TrustFunds: []modern.TrustFundAccount{{ID: "t3", EscrowEntityID: emptyEsc.ID, Currency: "usd", Status: modern.TrustStatusLocked}},
	})
	_ = sys.settleTrustFundYield(ctx)

	// Unowned CD + CD with no capPool and no treasury.
	unownedCD := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(unownedCD, reg, modern.CompDeposit, modern.DepositComponent{Currency: "usd", Principal: 50_000, AnnualRate: 0.05})
	_ = sys.settleFixedDeposits(ctx)

	// 4. Savings account country without treasury; NamedBenefits guards (dead country, no treasury, dead city, zero wage, dead child, high income clearing ActiveChildBenefitKey).
	savNoTreas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(savNoTreas, reg, modern.CompSavings, modern.SavingsAccountComponent{Currency: "usd", Balance: 50_000, CountryID: emptyCty.ID})
	pFormal := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pFormal, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, BankingTier: modern.BankingTierFormalBank})
	ws.Graph.Add(kernel.Relation{From: pFormal.ID, To: savNoTreas.ID, Kind: kernel.RelOwns})
	_ = sys.settleSavingsAccounts(ctx)

	ws.Clock.Tick = 12
	deadCty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: false})
	deadCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: false})
	zeroWageCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(zeroWageCity, reg, modern.CompCity, modern.CityComponent{CountryID: countryID, MedianFormalWage: 0})
	noCompCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})

	for _, testPC := range []modern.PersonComponent{
		{AgeYears: 30, ResidenceCountryID: deadCty.ID},
		{AgeYears: 30, ResidenceCountryID: emptyCty.ID},
		{AgeYears: 30, ResidenceCountryID: countryID, ResidenceCityID: deadCity.ID},
		{AgeYears: 30, ResidenceCountryID: countryID, ResidenceCityID: noCompCity.ID},
		{AgeYears: 30, ResidenceCountryID: countryID, ResidenceCityID: zeroWageCity.ID},
	} {
		pBen := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		ws.ActiveActorID = pBen.ID
		_ = kernel.SetComponent(pBen, reg, modern.CompPerson, testPC)
		_ = sys.settleNamedBenefitsAndDividends(ctx)
	}
	// High-income actor with living minor child + dead child -> childAmt == 0 clears ActiveChildBenefitKey!
	richParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = richParent.ID
	_ = kernel.SetComponent(richParent, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, ResidenceCountryID: countryID, ResidenceCityID: cityID, ActiveChildBenefitKey: "stale_child_key",
	})
	_ = kernel.SetComponent(richParent, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: 1, Currency: "usd", MonthlySalary: 500_000_000, // phases out means-tested child benefit
	})
	liveKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(liveKid, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 6})
	ws.Graph.Add(kernel.Relation{From: richParent.ID, To: liveKid.ID, Kind: kernel.RelChild})
	ws.Graph.Add(kernel.Relation{From: richParent.ID, To: deadP.ID, Kind: kernel.RelChild})
	_ = sys.settleNamedBenefitsAndDividends(ctx)

	// 5. PrivateFoundation guards (missing treasury, zero balance, non-useful relation, nil rel.Meta) & Angel/LP dead/empty markets & SBLOC partial-cash fallback + invalid collateral skips!
	pFoundNoTreas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pFoundNoTreas, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: emptyCty.ID, Foundation: &modern.PrivateFoundationAccount{EscrowEntityID: hhID, Currency: "usd"},
	})
	pFoundZero := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pFoundZero, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: countryID, Foundation: &modern.PrivateFoundationAccount{EscrowEntityID: emptyEsc.ID, Currency: "usd"},
	})
	fBigEsc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, fBigEsc.ID, "usd", modern.FoundationMinCorpusUSD*2, "f_esc")
	pFoundMeta := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:reputation": 20}})
	_ = kernel.SetComponent(pFoundMeta, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: countryID, Foundation: &modern.PrivateFoundationAccount{EscrowEntityID: fBigEsc.ID, Currency: "usd", EstablishedTick: 0},
	})
	ws.Graph.Add(kernel.Relation{From: pFoundMeta.ID, To: pFormal.ID, Kind: kernel.RelColleague, Strength: 50}) // non-useful circle skipped
	ws.Graph.Add(kernel.Relation{From: pFoundMeta.ID, To: richParent.ID, Kind: kernel.RelMentor, Strength: 50, Tags: []string{"circle:useful"}})
	ws.Clock.Tick = 12
	_ = sys.settlePrivateFoundations(ctx)

	// Angel/LP dead market & 1-entry history market skipped.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: false})
	shortMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(shortMkt, reg, modern.CompMarket, modern.MarketComponent{SectorID: "tech", Price: 100, History: []kernel.Amount{100}})
	_ = sys.settleAngelAndLPFunds(ctx)

	// SBLOC margin call partial-cash fallback (bal > 0 < payWant, no FX pool) + no-borrower loan + dead loan!
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: false})
	sbNoBor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(sbNoBor, reg, modern.CompLoan, modern.LoanComponent{LoanKind: modern.LoanKindSBLOC, Currency: "usd", RemainingPrincipal: 100_000})

	sbPartBor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statStress: 10}})
	_ = ws.Ledger.Mint(0, sbPartBor.ID, "usd", 50_000, "small_cash")
	sbPartLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(sbPartLoan, reg, modern.CompLoan, modern.LoanComponent{LoanKind: modern.LoanKindSBLOC, Currency: "usd", LenderID: capPoolID, RemainingPrincipal: 500_000})
	ws.Graph.Add(kernel.Relation{From: sbPartBor.ID, To: sbPartLoan.ID, Kind: kernel.RelOwes})
	if err := sys.enforceSBLOCMarginCalls(ctx); err != nil {
		t.Fatalf("enforceSBLOCMarginCalls partial fallback failed: %v", err)
	}
	sbAfter, _, _ := kernel.GetComponent[modern.LoanComponent](sbPartLoan, reg, modern.CompLoan)
	if sbAfter.RemainingPrincipal != 450_000 {
		t.Fatalf("expected partial cash repay 500k->450k, got %d", sbAfter.RemainingPrincipal)
	}

	// 6. FamilyOffice cpi<=0, mgmtFee/carry/redeem clamps + Remittance missing PersonComponent + RelParent bond lift + escrowFrozenIncome without capPool!
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: false})
	badHELOC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(badHELOC, reg, modern.CompLoan, modern.LoanComponent{LoanKind: modern.LoanKindHELOC, CollateralEntityID: 99999})
	_ = sys.syncHELOCLimits(ctx)

	noPC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = sys.settleRemittanceContract(ctx, &kernel.Contract{Payer: noPC.ID, Payee: pFormal.ID, Resource: "usd", Amount: 1000, Active: true}, 1_000_000)

	// RelParent remittance bond lift + empty toCC.Currency fallback!
	pChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	pMom := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pChild, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 28, ResidenceCountryID: countryID})
	_ = kernel.SetComponent(pMom, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 58, ResidenceCountryID: 99999}) // triggers recvCcy == "" -> sendCcy
	_ = ws.Ledger.Mint(0, pChild.ID, "usd", 500_000, "remit")
	momRel := ws.Graph.Add(kernel.Relation{From: pChild.ID, To: pMom.ID, Kind: kernel.RelParent, Strength: 60})
	_ = sys.settleRemittanceContract(ctx, &kernel.Contract{Payer: pChild.ID, Payee: pMom.ID, Resource: "usd", Amount: 50_000, Active: true}, 1_000_000)
	if ws.Graph.Get(momRel.ID).Strength <= 60 {
		t.Fatalf("expected RelParent bond strength lifted by remittance")
	}

	// escrowFrozenIncome without capPoolID falls back to payerID cleanly.
	wsNoCap := kernel.NewWorldState(4592, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
	oEnt := wsNoCap.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(oEnt, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30})
	if err := escrowFrozenIncome(&kernel.TickContext{State: wsNoCap, Components: reg}, oEnt.ID, oEnt.ID, "usd", 10_000); err != nil {
		t.Fatalf("escrowFrozenIncome fallback failed: %v", err)
	}

	// 7. Final edge clamps: FO/rollover cpi<=0, remittance fee overflow, escrowFrozenIncome overflow,
	// arrears step clamp, dueAmount < interest & > principal, CD no-payer, frozen/matured bond/CD overflow,
	// disability/PFD/sovereign benefit overflow, and SBLOC cross-currency PayWithAutoFX!
	zeroCPICty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(zeroCPICty, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 0, TreasuryID: treasID, HouseholdPoolID: hhID})
	foCPI := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true})
	foOpexC := ws.Contracts.Add(kernel.Contract{Kind: "fo_opex", Direction: kernel.DirectionOutflow, Payer: foCPI.ID, Payee: hhID, Resource: "usd", Amount: 1000, Active: true})
	_ = kernel.SetComponent(foCPI, reg, modern.CompFamilyOffice, modern.FamilyOfficeComponent{OwnerID: pFormal.ID, CountryID: zeroCPICty.ID, Currency: "usd", OpExContractID: foOpexC.ID})
	pRollCPI := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pRollCPI, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: zeroCPICty.ID,
		TaxLedger: &modern.CapitalTaxLedger{TaxYear: 2026, YTDRealizedLoss: map[kernel.ResourceID]kernel.Amount{"usd": 100_000}},
	})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: false})
	ws.Clock.Tick = 12
	_ = sys.settleFamilyOffices(ctx)
	_ = sys.rolloverCapitalTaxLedgers(ctx)

	// Arrears step < Amount + dueAmount < interest (principalPaid<0->0) + SBLOC cross-currency PayWithAutoFX!
	pEdge := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statStress: 10}})
	_ = kernel.SetComponent(pEdge, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 35, ResidenceCountryID: countryID, ResidenceCityID: cityID})
	_ = ws.Ledger.Mint(ws.Clock.Tick, pEdge.ID, "usd", 100_000, "exact_due")
	// Contract Amount=100k, Arrears=40k, balance=100k -> pays 100k, full arrears fails, step=min(100k,40k)=40k!
	ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Direction: kernel.DirectionOutflow, Payer: pEdge.ID, Payee: hhID, Resource: "usd", Amount: 100_000, ArrearsAmount: 40_000, Active: true,
	})
	// Loan with high interest (40k/mo) and tiny contract Amount=5k -> dueAmount < interest -> principalPaid < 0 -> 0!
	pInt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = ws.Ledger.Mint(ws.Clock.Tick, pInt.ID, "usd", 50_000, "int_cash")
	cInt := ws.Contracts.Add(kernel.Contract{
		Kind: "auto_loan", Direction: kernel.DirectionOutflow, Payer: pInt.ID, Payee: hhID, Resource: "usd", Amount: 5_000, Active: true,
	})
	lInt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(lInt, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindAuto, Currency: "usd", RemainingPrincipal: 1_000_000, AnnualRate: 0.48, ContractID: cInt.ID,
	})
	ws.Graph.Add(kernel.Relation{From: pInt.ID, To: lInt.ID, Kind: kernel.RelOwes})

	// SBLOC cross-currency PayWithAutoFX (USD loan paid using EUR balance!).
	pFX := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statStress: 10}})
	_ = kernel.SetComponent(pFX, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 35, ResidenceCountryID: countryID, ResidenceCityID: cityID})
	_ = ws.Ledger.Mint(ws.Clock.Tick, pFX.ID, "eur", 2_000_000, "eur_cash")
	lFX := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(lFX, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindSBLOC, Currency: "usd", LenderID: capPoolID, RemainingPrincipal: 100_000, AnnualRate: 0.08,
	})
	ws.Graph.Add(kernel.Relation{From: pFX.ID, To: lFX.ID, Kind: kernel.RelOwes})

	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("edge Tick failed: %v", err)
	}
	lFXAfter, _, _ := kernel.GetComponent[modern.LoanComponent](lFX, reg, modern.CompLoan)
	if lFXAfter.RemainingPrincipal != 0 {
		t.Fatalf("expected SBLOC paid off via cross-currency PayWithAutoFX, got rem=%d", lFXAfter.RemainingPrincipal)
	}

	// CD with payerID == 0 (world with no capPool and no treasury).
	cdNoPayer := wsNoCap.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(cdNoPayer, reg, modern.CompDeposit, modern.DepositComponent{Currency: "usd", Principal: 50_000, AnnualRate: 0.05})
	wsNoCap.Graph.Add(kernel.Relation{From: oEnt.ID, To: cdNoPayer.ID, Kind: kernel.RelOwns})
	_ = sys.settleFixedDeposits(&kernel.TickContext{State: wsNoCap, Components: reg})

	// Remittance corridor fee overflow + escrowFrozenIncome overflow + disability/Alaska/sovereign benefit overflow.
	wsErr, regErr, busErr, hhErr, capErr, _, ctyErr, cityErr := setupV450AccountingWorld(4593)
	ctxErr := &kernel.TickContext{State: wsErr, Bus: busErr, Components: regErr}
	_ = wsErr.Ledger.Transfer(0, hhErr, wsErr.Ledger.FXSpreadRevID, "usd", math.MaxInt64-10, "max_fxrev", true)
	ctyRecv := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ctyRecv, regErr, modern.CompCountry, modern.CountryComponent{ISO3: "MEX", Currency: "usd"})
	pS := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	pR := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(pS, regErr, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: ctyErr})
	_ = kernel.SetComponent(pR, regErr, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: ctyRecv.ID})
	_ = wsErr.Ledger.Mint(0, pS.ID, "usd", 500_000, "s")
	if err := sys.settleRemittanceContract(ctxErr, &kernel.Contract{Payer: pS.ID, Payee: pR.ID, Resource: "usd", Amount: 100_000, Active: true}, 1_000_000); err == nil {
		t.Fatalf("expected corridor fee overflow error")
	}
	src1 := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = wsErr.Ledger.Transfer(0, src1.ID, capErr, "usd", math.MaxInt64-wsErr.Ledger.Balance(capErr, "usd")-10, "max_cap", true)
	if err := escrowFrozenIncome(ctxErr, hhErr, pS.ID, "usd", 1_000); err == nil {
		t.Fatalf("expected escrowFrozenIncome overflow error")
	}
	// Frozen bond & frozen CD escrow overflow!
	fBond := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(fBond, regErr, modern.CompBond, modern.BondHoldingComponent{Currency: "usd", CountryID: ctyErr, Principal: 500_000, CouponRate: 0.06, FrozenByCountryID: ctyErr})
	wsErr.Graph.Add(kernel.Relation{From: pS.ID, To: fBond.ID, Kind: kernel.RelOwns})
	if err := sys.settleSovereignBonds(ctxErr); err == nil {
		t.Fatalf("expected frozen bond escrow overflow error")
	}
	fBond.Alive = false

	fCD := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(fCD, regErr, modern.CompDeposit, modern.DepositComponent{Currency: "usd", CountryID: ctyErr, Principal: 500_000, AnnualRate: 0.06, FrozenByCountryID: ctyErr})
	wsErr.Graph.Add(kernel.Relation{From: pS.ID, To: fCD.ID, Kind: kernel.RelOwns})
	if err := sys.settleFixedDeposits(ctxErr); err == nil {
		t.Fatalf("expected frozen CD escrow overflow error")
	}
	fCD.Alive = false

	// Matured bond & matured CD principal overflow (coupon/interest rate 0 so only maturity transfer fires)!
	src2 := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	pMat := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = wsErr.Ledger.Transfer(0, src2.ID, pMat.ID, "usd", math.MaxInt64-10, "max_mat", true)
	wsErr.Clock.Tick = 12
	mCD := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(mCD, regErr, modern.CompDeposit, modern.DepositComponent{Currency: "usd", CountryID: ctyErr, Principal: 500_000, AnnualRate: 0.0, MaturityTick: 12})
	wsErr.Graph.Add(kernel.Relation{From: pMat.ID, To: mCD.ID, Kind: kernel.RelOwns})
	if err := sys.settleFixedDeposits(ctxErr); err == nil {
		t.Fatalf("expected matured CD principal overflow error")
	}
	mCD.Alive = false

	// Disability benefit overflow!
	src3 := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	pDis := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	wsErr.ActiveActorID = pDis.ID
	_ = kernel.SetComponent(pDis, regErr, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, ResidenceCountryID: ctyErr, ResidenceCityID: cityErr,
	})
	_ = kernel.SetComponent(pDis, regErr, modern.CompHealth, modern.HealthComponent{
		Injury: &modern.InjuryCondition{Kind: "spinal", Severity: "severe", MonthsLeft: 6},
	})
	_ = wsErr.Ledger.Transfer(0, src3.ID, pDis.ID, "usd", math.MaxInt64-10, "max_dis", true)
	if err := sys.settleNamedBenefitsAndDividends(ctxErr); err == nil {
		t.Fatalf("expected disability benefit overflow error")
	}

	// Alaska PFD overflow & NOR sovereign dividend overflow in October!
	for tk := kernel.Tick(9); tk <= 11; tk++ {
		if wsErr.Clock.SubUnit(tk) == 10 {
			wsErr.Clock.Tick = tk
			break
		}
	}
	pDis.Alive = false
	akCity := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:usa:anchorage", Alive: true})
	_ = kernel.SetComponent(akCity, regErr, modern.CompCity, modern.CityComponent{CountryID: ctyErr, MedianFormalWage: 500_000})
	pAK := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	wsErr.ActiveActorID = pAK.ID
	_ = kernel.SetComponent(pAK, regErr, modern.CompPerson, modern.PersonComponent{AgeYears: 35, ResidenceCountryID: ctyErr, ResidenceCityID: akCity.ID})
	src4 := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = wsErr.Ledger.Transfer(0, src4.ID, pAK.ID, "usd", math.MaxInt64-10, "max_ak", true)
	if err := sys.settleNamedBenefitsAndDividends(ctxErr); err == nil {
		t.Fatalf("expected Alaska PFD overflow error")
	}
	pAK.Alive = false

	norErrCty := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(norErrCty, regErr, modern.CompCountry, modern.CountryComponent{ISO3: "NOR", Currency: "nok", CPIIndex: 1.0, TreasuryID: capErr})
	norErrCity := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(norErrCity, regErr, modern.CompCity, modern.CityComponent{CountryID: norErrCty.ID, MedianFormalWage: 5_000_000})
	pNOR := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	wsErr.ActiveActorID = pNOR.ID
	_ = kernel.SetComponent(pNOR, regErr, modern.CompPerson, modern.PersonComponent{AgeYears: 35, ResidenceCountryID: norErrCty.ID, ResidenceCityID: norErrCity.ID, CitizenshipCountryID: norErrCty.ID})
	src5 := wsErr.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = wsErr.Ledger.Transfer(0, src5.ID, pNOR.ID, "nok", math.MaxInt64-10, "max_nor", true)
	if err := sys.settleNamedBenefitsAndDividends(ctxErr); err == nil {
		t.Fatalf("expected NOR sovereign dividend overflow error")
	}

	_ = deadP
	_ = sys.rolloverCapitalTaxLedgers(ctx)
	sys.processQuarterlyCreditScore(ctx, map[kernel.EntityID]int{})
}
