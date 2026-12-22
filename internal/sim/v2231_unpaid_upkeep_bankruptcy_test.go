package sim_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// TestV2231UnpaidUpkeepDrainsCashAccruesArrearsAndForcesBankruptcy guards the playtest defect where an
// unemployed adult with no income kept a frozen positive cash balance forever once monthly upkeep
// exceeded remaining cash (the atomic upkeep transfer failed and nothing was charged). Unpaid living
// costs must drain cash to zero, accrue unsecured household arrears, push net worth negative, damage
// credit, raise stress, force eviction, and eventually trigger an insolvency bankruptcy discharge.
func TestV2231UnpaidUpkeepDrainsCashAccruesArrearsAndForcesBankruptcy(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(4949, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "CHE",
		StartingAge:     49,
		StartingCashUSD: 2_000_000, // $20,000: covers only a few months of Swiss living costs
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.ActiveActorID
	ent := ws.Entities.Get(actor)
	if car, ok, _ := kernel.GetComponent[modern.CareerComponent](ent, eng.Components, modern.CompCareer); ok && car.EmployerID != 0 {
		t.Fatalf("fixture must start unemployed, got employer %d", car.EmployerID)
	}
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](ent, eng.Components, modern.CompPerson)
	startHousing := pc0.HousingMode
	startCredit := ent.BaseStats["core:stat:credit_score"]

	var ccy kernel.ResourceID
	if cEnt := ws.Entities.Get(pc0.ResidenceCountryID); cEnt != nil {
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
		ccy = cc.Currency
	}
	if ccy == "" {
		t.Fatal("residence currency unresolved")
	}

	arrearsOf := func() kernel.Amount {
		var total kernel.Amount
		for _, c := range ws.Contracts.OutflowsForPayer(actor) {
			if c.Kind == "household_arrears" {
				total += c.ArrearsAmount
			}
		}
		return total
	}

	prevCash := ws.Ledger.Balance(actor, ccy)
	var (
		sawCashDecline, sawZeroCash, sawArrears, sawNegativeNW, sawEviction bool
		bankruptAtMonth                                                     = -1
		minCredit                                                           = startCredit
		frozenPositiveMonths                                                int
	)
	for m := 1; m <= 36; m++ {
		ws.PendingInterrupts = nil
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("advance month %d: %v", m, err)
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("ledger conservation month %d: %v", m, err)
		}
		cash := ws.Ledger.Balance(actor, ccy)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](ent, eng.Components, modern.CompPerson)
		arr := arrearsOf()
		if cash < prevCash {
			sawCashDecline = true
		}
		// The original defect: cash stuck at the same positive value while upkeep went unpaid.
		if cash > 0 && cash == prevCash && pc.UpkeepShortfallStreak > 0 {
			frozenPositiveMonths++
		}
		if cash <= 0 {
			sawZeroCash = true
		}
		if arr > 0 {
			sawArrears = true
		}
		if eng.NetWorthUSD(actor) < 0 {
			sawNegativeNW = true
		}
		if pc.HousingMode != startHousing {
			sawEviction = true
		}
		if cs := ent.BaseStats["core:stat:credit_score"]; cs < minCredit {
			minCredit = cs
		}
		if bankruptAtMonth < 0 && pc.BankruptUntilTick > ws.Clock.Tick {
			bankruptAtMonth = m
			if arr != 0 {
				t.Fatalf("bankruptcy at month %d must discharge household arrears, still %d", m, arr)
			}
		}
		prevCash = cash
	}

	if !sawCashDecline {
		t.Fatal("expected unemployed actor's cash to decline from monthly living costs")
	}
	if frozenPositiveMonths > 1 {
		t.Fatalf("cash stayed frozen at a positive balance for %d shortfall months (upkeep silently forgiven)", frozenPositiveMonths)
	}
	if !sawZeroCash {
		t.Fatal("expected unpaid upkeep to drain remaining cash to zero")
	}
	if !sawArrears {
		t.Fatal("expected unpaid upkeep to accrue household arrears debt")
	}
	if !sawNegativeNW {
		t.Fatal("expected net worth to go negative once arrears exceed assets")
	}
	if minCredit >= startCredit {
		t.Fatalf("expected credit score to fall below %.0f, min %.0f", startCredit, minCredit)
	}
	if !sawEviction {
		t.Fatalf("expected eviction from %q after sustained unpaid upkeep", startHousing)
	}
	if bankruptAtMonth < 0 {
		t.Fatal("expected insolvency bankruptcy within 36 months of unpaid upkeep")
	}

	var sawArrearsChron, sawBankruptChron bool
	for _, ce := range ws.Chronicle {
		if ce.ActorID != 0 && ce.ActorID != actor {
			continue
		}
		switch ce.Text.Key {
		case "modern.chron.household_arrears":
			sawArrearsChron = true
		case "modern.chron.bankruptcy_filed":
			sawBankruptChron = true
		}
	}
	if !sawArrearsChron || !sawBankruptChron {
		t.Fatalf("expected chronicle entries for arrears (%v) and bankruptcy (%v)", sawArrearsChron, sawBankruptChron)
	}
}

func TestV2231YouthAllowanceCashflowAndAutoInvestParity(t *testing.T) {
	t.Parallel()

	// 1. Youth age 16 with qualifying affluent parents sees youth_allowance itemized in QueryCashflow (zero ghost cash).
	engYouth, err := sim.NewPlayableModernEngine(223116, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "GBR",
		StartingAge:       16,
		FamilyWealthClass: modern.FamilyClassAffluent,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine youth: %v", err)
	}
	cf := engYouth.QueryCashflow("en")
	foundYouthAllow := false
	for _, line := range cf.ActiveIncome {
		if line.Key == "youth_allowance" && line.AmountLocal > 0 {
			foundYouthAllow = true
			break
		}
	}
	if !foundYouthAllow {
		t.Fatalf("expected youth_allowance itemized in QueryCashflow for age-16 affluent teen, got %+v", cf.ActiveIncome)
	}

	// 2. Adult with surplus cash executes RunMonthlyAutoInvest cleanly for balanced_50_50 and conserves ledger.
	engAdult, err := sim.NewPlayableModernEngine(223128, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		StartingAge:     28,
		StartingCashUSD: 5_000_000, // $50,000
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine adult: %v", err)
	}
	orders := engAdult.RunMonthlyAutoInvest("en", sim.AutoInvestConfig{
		Mode:          "balanced_50_50",
		Basis:         "cash_surplus",
		Pct:           25,
		ReserveMonths: 6,
	})
	if orders < 1 {
		t.Fatalf("expected RunMonthlyAutoInvest to place >= 1 order on $50k surplus, got %d", orders)
	}
	if err := engAdult.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation after auto-invest: %v", err)
	}

	// Cover remaining AutoInvest modes/bases/guards cleanly.
	if n := engAdult.RunMonthlyAutoInvest("en", sim.AutoInvestConfig{Mode: "off"}); n != 0 {
		t.Fatalf("expected 0 orders when mode=off, got %d", n)
	}
	_ = engAdult.RunMonthlyAutoInvest("en", sim.AutoInvestConfig{Mode: "bonds", Basis: "cash_surplus", Pct: 10, ReserveMonths: 3})
	_ = engAdult.RunMonthlyAutoInvest("en", sim.AutoInvestConfig{Mode: "index", Basis: "cash_surplus", Pct: 10, ReserveMonths: 3})
	_ = engAdult.RunMonthlyAutoInvest("en", sim.AutoInvestConfig{Mode: "tech", Basis: "cash_surplus", Pct: 10, ReserveMonths: 3})
	_ = engAdult.RunMonthlyAutoInvest("en", sim.AutoInvestConfig{Mode: "index", Basis: "net_income", Pct: 15, ReserveMonths: 6})
	if n := engYouth.RunMonthlyAutoInvest("en", sim.AutoInvestConfig{Mode: "index", Basis: "cash_surplus", Pct: 25}); n != 0 {
		t.Fatalf("expected minor blocked from auto-invest, got %d", n)
	}

	// 3. Cover query.social_hub and query.education (enrolled + earned degrees) + student_allowance cashflow.
	if socView, errS := engAdult.WireQueryGenericView("en", "query.social_hub", nil); errS != nil || socView.View != "query.social_hub" {
		t.Fatalf("query.social_hub failed: %v", errS)
	}
	engStu, err := sim.NewPlayableModernEngine(223120, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "GBR",
		StartingAge:       20,
		FamilyWealthClass: modern.FamilyClassAffluent,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine student: %v", err)
	}
	stuEnt := engStu.State.Entities.Get(engStu.State.ActiveActorID)
	stuPC, _, _ := kernel.GetComponent[modern.PersonComponent](stuEnt, engStu.Components, modern.CompPerson)
	stuPC.SyncEnrolledDegrees([]modern.EnrolledDegree{{
		Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "GBR", MonthsLeft: 24, TotalMonths: 36,
	}})
	stuPC.EarnedDegrees = append(stuPC.EarnedDegrees, modern.EarnedDegree{
		Tier: modern.DegreeVocational, MajorID: "applied_trades", CountryISO3: "GBR",
	})
	_ = kernel.SetComponent(stuEnt, engStu.Components, modern.CompPerson, stuPC)
	_ = engStu.QueryCashflow("en")
	if eduView, errE := engStu.WireQueryGenericView("en", "query.education", nil); errE != nil || eduView.Meta["enrolled_degrees"] == nil || eduView.Meta["earned_degrees"] == nil {
		t.Fatalf("query.education missing enrolled/earned degrees: err=%v meta=%+v", errE, eduView.Meta)
	}
}
