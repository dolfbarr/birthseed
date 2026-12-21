package legal_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/legal"
)

func TestV150LegalSecretExposedCascade(t *testing.T) {
	ws := kernel.NewWorldState(1502, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	bus := kernel.NewEventBus()

	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, CPIIndex: 1.0, RuleOfLaw: 85, GDPPerCapitaUSD: 75_000, TreasuryID: treasury.ID,
	})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: cty.ID, ComplianceRisk: 10})
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{InWitnessProtection: false})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Transfer(0, treasury.ID, actor.ID, kernel.ReserveCurrency, 1_000_000, "seed", true)

	sys := legal.New()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	var audits int
	bus.Subscribe(modern.EventTaxAudit, func(_ *kernel.TickContext, _ kernel.Event) error {
		audits++
		return nil
	})
	// 1. Offshore -> EventTaxAudit
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 10, Payload: modern.SecretExposedPayload{
		SecretID: "s1", SubjectID: actor.ID, Category: modern.SecretCatFinancial, Kind: modern.SecretKindUndeclaredOffshore,
		Severity: 80, EvidenceStrength: 75, IllicitAmountUSD: 20_000_000,
	}})
	// 2. Insider trading -> SEC fine + installment + indictment
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 10, Payload: modern.SecretExposedPayload{
		SecretID: "s2", SubjectID: actor.ID, Category: modern.SecretCatFinancial, Kind: modern.SecretKindInsiderTrading,
		Severity: 85, EvidenceStrength: 75, IllicitAmountUSD: 10_000_000,
	}})
	// 3. Trade secret theft -> CivilKindIPPatent
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 10, Payload: modern.SecretExposedPayload{
		SecretID: "s3", SubjectID: actor.ID, RelatedEntityID: 99, Category: modern.SecretCatFinancial, Kind: modern.SecretKindTradeSecretTheft,
		Severity: 70, EvidenceStrength: 55,
	}})
	// 4. Informant identity -> MarkedTraitor
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 10, Payload: modern.SecretExposedPayload{
		SecretID: "s4", SubjectID: actor.ID, Category: modern.SecretCatCriminal, Kind: modern.SecretKindInformantIdentity,
		Severity: 90, EvidenceStrength: 80,
	}})
	// 5. Statute expired ignored
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 10, Payload: modern.SecretExposedPayload{
		SecretID: "s5", SubjectID: actor.ID, Category: modern.SecretCatFinancial, Kind: modern.SecretKindAccountingFraud,
		Severity: 80, EvidenceStrength: 80, StatuteExpired: true,
	}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain: %v", err)
	}
	if audits != 1 {
		t.Fatalf("expected 1 tax audit, got %d", audits)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pc.ComplianceRisk <= 10 {
		t.Fatalf("expected ComplianceRisk raised on PersonComponent after offshore+insider exposure, got %.2f", pc.ComplianceRisk)
	}
	if pc.PendingCase == nil || len(pc.ActiveCivilCases) != 1 {
		t.Fatalf("expected PendingCase + 1 CivilCase, got pending=%v civil=%d", pc.PendingCase != nil, len(pc.ActiveCivilCases))
	}
	syn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
	if !syn.MarkedTraitor {
		t.Fatal("expected MarkedTraitor set")
	}

	// 6. Unsolved offense + WITSEC protocol broken + preemptive discount.
	pc.PendingCase = nil
	pc.LegalStatus = modern.LegalStatusClean
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	syn.InWitnessProtection = true
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, syn)
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 11, Payload: modern.SecretExposedPayload{
		SecretID: "s6", SubjectID: actor.ID, Category: modern.SecretCatCriminal, Kind: modern.SecretKindUnsolvedOffense,
		Severity: 75, EvidenceStrength: 40, Preemptive: true, IllicitAmountUSD: 5_000_000,
	}})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Tick: 11, Payload: modern.SecretExposedPayload{
		SecretID: "s7", SubjectID: actor.ID, Category: modern.SecretCatCriminal, Kind: modern.SecretKindInformantIdentity,
		Severity: 90, EvidenceStrength: 80,
	}})
	_ = bus.Drain(ctx)
	syn2, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
	if !syn2.ProtocolBroken {
		t.Fatal("expected WITSEC ProtocolBroken")
	}
}
