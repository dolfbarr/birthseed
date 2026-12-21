package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV211ComplianceRiskHelpers(t *testing.T) {
	t.Parallel()
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)

	if got := modern.GetComplianceRisk(nil, reg); got != 0 {
		t.Fatalf("nil entity expected 0, got %v", got)
	}
	if got := modern.AddComplianceRisk(nil, reg, 10); got != 0 {
		t.Fatalf("nil entity add expected 0, got %v", got)
	}

	ws := kernel.NewWorldState(11, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	entNoPC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})

	if got := modern.GetComplianceRisk(entNoPC, reg); got != 0 {
		t.Fatalf("missing PersonComponent expected 0, got %v", got)
	}
	if got := modern.AddComplianceRisk(entNoPC, reg, 15); got != 0 {
		t.Fatalf("missing PersonComponent add expected 0, got %v", got)
	}
	if err := kernel.SetComponent(entNoPC, reg, modern.CompPerson, modern.PersonComponent{ComplianceRisk: 12.5}); err != nil {
		t.Fatalf("SetComponent: %v", err)
	}
	if got := modern.GetComplianceRisk(entNoPC, reg); got != 12.5 {
		t.Fatalf("expected 12.5, got %v", got)
	}
	if got := modern.AddComplianceRisk(entNoPC, reg, 200); got != 100 {
		t.Fatalf("expected clamp to 100, got %v", got)
	}
	if got := modern.GetComplianceRisk(entNoPC, reg); got != 100 {
		t.Fatalf("expected persisted 100, got %v", got)
	}
	if got := modern.AddComplianceRisk(entNoPC, reg, -250); got != 0 {
		t.Fatalf("expected clamp to 0, got %v", got)
	}
	if got := modern.GetComplianceRisk(entNoPC, nil); got != 0 {
		t.Fatalf("nil registry expected 0, got %v", got)
	}
}

func TestV211EstimateTotalDebtReserve(t *testing.T) {
	t.Parallel()
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)

	if got := modern.EstimateTotalDebtReserve(nil, reg, 1); got != 0 {
		t.Fatalf("nil ws expected 0, got %d", got)
	}

	ws := kernel.NewWorldState(42, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.5}, // 1 EUR = 2 USD (FXRates is units per 1 USD)
	}, 1, 2, 3)

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	coOwner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	lender := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})

	if err := kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		PendingStudentLoans: []modern.DeferredStudentLoan{
			{Principal: 100_000, Currency: "usd"},
			{Principal: 0, Currency: "usd"},
		},
		ActiveICLLoans: []modern.ActiveICLLoan{
			{RemainingPrincipal: 50_000, Currency: "eur"}, // 100_000 USD
		},
	}); err != nil {
		t.Fatalf("SetComponent person: %v", err)
	}

	// Negative overdrafts across two currencies (tests sorted currency path + FX conversion).
	ws.Ledger.Accounts[actor.ID] = map[kernel.ResourceID]kernel.Amount{
		"usd": -25_000,
		"eur": -10_000, // 20_000 USD
		"gbp": 50_000,  // positive balance ignored
	}

	// Primary loan where actor holds 60% share (co-borrower holds 40%).
	primaryLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(primaryLoan, reg, modern.CompLoan, modern.LoanComponent{
		Currency:           "usd",
		RemainingPrincipal: 200_000,
		CoBorrowerID:       coOwner.ID,
		CoBorrowerShareBps: 4000, // actor share = 60% = 120_000
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: primaryLoan.ID, Kind: kernel.RelOwes})

	// Secondary loan where coOwner is primary and actor is 30% co-borrower.
	coLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(coLoan, reg, modern.CompLoan, modern.LoanComponent{
		Currency:           "eur",
		RemainingPrincipal: 100_000, // 30% = 30_000 EUR = 60_000 USD
		CoBorrowerID:       actor.ID,
		CoBorrowerShareBps: 3000,
	})
	ws.Graph.Add(kernel.Relation{From: coOwner.ID, To: coLoan.ID, Kind: kernel.RelOwes})

	// Dead loan should be ignored.
	deadLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: false})
	_ = kernel.SetComponent(deadLoan, reg, modern.CompLoan, modern.LoanComponent{
		Currency:           "usd",
		RemainingPrincipal: 999_999,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadLoan.ID, Kind: kernel.RelOwes})

	// Contract arrears in unknown currency falls back to raw amount.
	_ = ws.Contracts.Add(kernel.Contract{
		Kind:          "loan",
		Direction:     kernel.DirectionOutflow,
		Priority:      kernel.PriorityUnsecuredDebt,
		Payer:         actor.ID,
		Payee:         lender.ID,
		Resource:      "xyz",
		Amount:        10_000,
		ArrearsAmount: 15_000,
		Active:        true,
	})

	// Total expected:
	// overdrafts: 25_000 + 20_000 = 45_000
	// primaryLoan: 120_000
	// coLoan: 60_000
	// arrears: 15_000
	// student pending: 100_000
	// student ICL: 100_000
	// sum = 440_000
	got := modern.EstimateTotalDebtReserve(ws, reg, actor.ID)
	if got != 440_000 {
		t.Fatalf("expected total debt reserve 440000, got %d", got)
	}
}
