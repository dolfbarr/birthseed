package sim_test

import (
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/systems/legal"
)

func TestLegalOffshoreDefenseEnforcementAndIncarcerationArc(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1909, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     100_000_000, // $1M
		StartingEducation:   80,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Reject invalid direction, jurisdiction, small amount, insufficient offshore, bad JSON, and bad defense tier.
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOffshoreTransfer, Payload: []byte("{bad")}); prev.Valid {
		t.Fatal("expected malformed JSON to fail offshore Plan")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLegalDefense, Payload: []byte("{bad")}); prev.Valid {
		t.Fatal("expected malformed JSON to fail legal_defense Plan")
	}
	badAmt, _ := sim.MarshalPayload(sim.OffshoreTransferPayload{Direction: sim.OffshoreDeposit, AmountUSD: 100, Jurisdiction: "CHE"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOffshoreTransfer, Payload: badAmt}); prev.Valid {
		t.Fatal("expected amount below $10K to fail Plan")
	}
	tooMuch, _ := sim.MarshalPayload(sim.OffshoreTransferPayload{Direction: sim.OffshoreDeposit, AmountUSD: 500_000_000, Jurisdiction: ""})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOffshoreTransfer, Payload: tooMuch}); prev.Valid {
		t.Fatal("expected insufficient funds deposit to fail Plan")
	}
	noOffshore, _ := sim.MarshalPayload(sim.OffshoreTransferPayload{Direction: sim.OffshoreRepatriate, AmountUSD: 5_000_000, Jurisdiction: ""})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOffshoreTransfer, Payload: noOffshore}); prev.Valid {
		t.Fatal("expected insufficient offshore balance to fail Plan")
	}
	badDir, _ := sim.MarshalPayload(sim.OffshoreTransferPayload{Direction: "vanish", AmountUSD: 5_000_000, Jurisdiction: "CHE"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOffshoreTransfer, Payload: badDir}); prev.Valid {
		t.Fatal("expected invalid direction to fail Plan")
	}
	badJur, _ := sim.MarshalPayload(sim.OffshoreTransferPayload{Direction: sim.OffshoreDeposit, AmountUSD: 5_000_000, Jurisdiction: "MARS"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOffshoreTransfer, Payload: badJur}); prev.Valid {
		t.Fatal("expected invalid jurisdiction to fail Plan")
	}
	badTier, _ := sim.MarshalPayload(sim.LegalDefensePayload{Tier: 3})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLegalDefense, Payload: badTier}); prev.Valid {
		t.Fatal("expected invalid legal defense tier to fail Plan")
	}

	// Deposit $400K to Switzerland (CHE) and verify NetWorthUSD preserves offshore value & ledger stays conserved.
	nwBefore := eng.NetWorthUSD(eng.State.ActiveActorID)
	depRaw, _ := sim.MarshalPayload(sim.OffshoreTransferPayload{Direction: sim.OffshoreDeposit, AmountUSD: 40_000_000, Jurisdiction: "CHE"})
	prevDep := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOffshoreTransfer, Payload: depRaw})
	if !prevDep.Valid || len(prevDep.GuaranteedDeltas) != 2 {
		t.Fatalf("expected valid deposit preview, got %+v", prevDep)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdOffshoreTransfer, Payload: depRaw}); err != nil {
		t.Fatalf("offshore deposit failed: %v", err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation failed post-deposit: %v", err)
	}
	nwAfter := eng.NetWorthUSD(eng.State.ActiveActorID)
	if nwBefore-nwAfter > 2_000_000 { // only 1.5% structuring fee ($6K) lost
		t.Fatalf("expected NetWorthUSD to retain offshore custody balance: before=%d after=%d", nwBefore, nwAfter)
	}

	// Repatriate $100K using default (previously saved CHE) jurisdiction.
	repRaw, _ := sim.MarshalPayload(sim.OffshoreTransferPayload{Direction: sim.OffshoreRepatriate, AmountUSD: 10_000_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdOffshoreTransfer, Payload: repRaw}); err != nil {
		t.Fatalf("offshore repatriate failed: %v", err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation failed post-repatriate: %v", err)
	}

	// Retain Tier 1 then Tier 2 legal defense.
	def1, _ := sim.MarshalPayload(sim.LegalDefensePayload{Tier: 1})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdLegalDefense, Payload: def1}); err != nil {
		t.Fatalf("tier 1 legal defense failed: %v", err)
	}
	def2, _ := sim.MarshalPayload(sim.LegalDefensePayload{Tier: 2})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdLegalDefense, Payload: def2}); err != nil {
		t.Fatalf("tier 2 legal defense failed: %v", err)
	}
	// Re-retaining active Tier 2 while risk < 30 and downgrading to Tier 1 must both fail Plan.
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLegalDefense, Payload: def2}); prev.Valid {
		t.Fatal("expected duplicate tier 2 under low risk to fail Plan")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLegalDefense, Payload: def1}); prev.Valid {
		t.Fatal("expected downgrading defense tier to fail Plan")
	}

	// Trigger tax enforcement hearing by raising ComplianceRisk above 65 and stepping.
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ComplianceRisk = 72.0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick enforcement: %v", err)
	}
	var enfIntr *kernel.PendingInterrupt
	for len(eng.State.PendingInterrupts) > 0 {
		head := eng.State.PendingInterrupts[0]
		if head.StoryletID == legal.StoryletTaxEnforcement {
			cp := head
			enfIntr = &cp
			break
		}
		// Resolve any earlier FIFO life storylet before enforcement hearing.
		r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: head.ID, ChoiceID: head.Choices[0].ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r}); err != nil {
			t.Fatalf("resolve preceding FIFO interrupt %s: %v", head.ID, err)
		}
	}
	if enfIntr == nil {
		t.Fatalf("expected tax_enforcement_hearing interrupt, got %+v", eng.State.PendingInterrupts)
	}

	// Resolve with settle_fine first and check clean state.
	settleRaw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: enfIntr.ID, ChoiceID: legal.ChoiceSettleFine})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: settleRaw}); err != nil {
		t.Fatalf("resolve settle_fine failed: %v", err)
	}
	ch := eng.QueryCharacter("ru")
	if ch.LegalStatus != modern.LegalStatusClean || ch.LegalStatusText == "" || ch.OffshoreBalanceUSD != 30_000_000 {
		t.Fatalf("unexpected CharacterView after settle_fine: %+v", ch)
	}

	// Test Contest Trial covering BOTH acquittal and incarceration + offshore seizure fallback.
	var jailed, acquitted bool
	for seed := uint64(2000); seed < 2040 && (!jailed || !acquitted); seed++ {
		e2, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:            modern.LaunchModeCustomBirth,
			StartingAge:     18,
			CountryISO3:     "USA",
			CityDefID:       "modern:city:nyc",
			StartingCashUSD: 50_000, // low domestic cash forces offshore seizure fallback on conviction
		})
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		a2 := e2.State.Entities.Get(e2.State.ActiveActorID)
		p2, _, _ := kernel.GetComponent[modern.PersonComponent](a2, e2.Components, modern.CompPerson)
		p2.OffshoreBalanceUSD = 40_000_000
		p2.ComplianceRisk = 80.0
		if !acquitted {
			a2.BaseStats["core:stat:reputation"] = 60
			p2.LegalDefenseTier = 2
		} else {
			a2.BaseStats["core:stat:reputation"] = -40
			p2.LegalDefenseTier = 0
		}
		_ = kernel.SetComponent(a2, e2.Components, modern.CompPerson, p2)
		_, _ = e2.StepOneTick()
		if len(e2.State.PendingInterrupts) == 0 {
			continue
		}
		intr := e2.State.PendingInterrupts[0]
		contestRaw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: legal.ChoiceContestTrial})
		_, _ = e2.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: contestRaw})

		hud := e2.QueryHUD("en", "main")
		if hud.LegalStatus == modern.LegalStatusClean && !acquitted {
			acquitted = true
			continue
		}
		if hud.LegalStatus == modern.LegalStatusIncarcerated && !jailed {
			jailed = true
			// Confirm offshore transfer, job apply, mortgage, and relocate are blocked while incarcerated.
			if prev := e2.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOffshoreTransfer, Payload: depRaw}); prev.Valid {
				t.Fatal("expected offshore_transfer to be blocked while incarcerated")
			}
			jobRaw, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "software_engineer"})
			if prev := e2.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: jobRaw}); prev.Valid {
				t.Fatal("expected apply_job to be blocked while incarcerated")
			}
			mortRaw, _ := sim.MarshalPayload(sim.TakeMortgagePayload{})
			if prev := e2.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: mortRaw}); prev.Valid {
				t.Fatal("expected take_mortgage to be blocked while incarcerated")
			}
			for _, cid := range e2.State.Entities.ByKind(kernel.KindCity) {
				if cid != p2.ResidenceCityID {
					relRaw, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: cid})
					if prev := e2.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: relRaw}); prev.Valid {
						t.Fatal("expected relocate to be blocked while incarcerated")
					}
					break
				}
			}
			// Also verify insufficient funds fails legal_defense Plan.
			if prev := e2.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLegalDefense, Payload: def2}); prev.Valid {
				t.Fatal("expected low-cash actor to fail Tier 2 legal_defense Plan")
			}
			// Step 12 months through custody and confirm clean release + zero unresolved TextRefs!
			for m := 0; m < 13; m++ {
				for len(e2.State.PendingInterrupts) > 0 {
					pi := e2.State.PendingInterrupts[0]
					rr, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: pi.ID, ChoiceID: pi.Choices[0].ID})
					_, _ = e2.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rr})
				}
				if _, err := e2.StepOneTick(); err != nil {
					t.Fatalf("incarceration step %d: %v", m, err)
				}
			}
			afterHUD := e2.QueryHUD("en", "main")
			if afterHUD.LegalStatus != modern.LegalStatusClean {
				t.Fatalf("expected clean legal status after 12m sentence, got %s", afterHUD.LegalStatus)
			}
			for _, entry := range e2.State.Chronicle {
				for _, lang := range []string{"en", "ru"} {
					if txt := e2.RenderTextRef(lang, entry.Text); strings.Contains(txt, "{{") || strings.Contains(txt, "modern.") {
						t.Fatalf("unresolved legal chronicle TextRef (%s): %q", lang, txt)
					}
				}
			}
		}
	}
	if !jailed || !acquitted {
		t.Fatalf("expected both acquittal (%v) and incarceration (%v) trial outcomes exercised", acquitted, jailed)
	}
}

func TestSetTaxRetainerLifecycleAndTrialBonus(t *testing.T) {
	t.Parallel()

	// Verify low net worth without business/offshore fails retainer eligibility gate.
	poorEng, err := sim.NewPlayableModernEngine(1920, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     25,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 500_000, // $5,000 < $250K
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine poor: %v", err)
	}
	enRaw, _ := sim.MarshalPayload(sim.SetTaxRetainerPayload{Enable: true})
	if prev := poorEng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetTaxRetainer, Payload: enRaw}); prev.Valid {
		t.Fatal("expected set_tax_retainer blocked under $250K NW without business or offshore")
	}

	// Eligible wealthy actor enables tax retainer ($2,500 setup + $320/mo contract), sees Plan == Execute, and cancels cleanly.
	eng, err := sim.NewPlayableModernEngine(1921, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     25,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 50_000_000, // $500,000 >= $250K
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine wealthy: %v", err)
	}

	prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetTaxRetainer, Payload: enRaw})
	if !prev.Valid || len(prev.GuaranteedDeltas) != 1 || prev.GuaranteedDeltas[0].After != "Active" {
		t.Fatalf("expected valid set_tax_retainer enable preview, got %+v", prev)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetTaxRetainer, Payload: enRaw}); err != nil {
		t.Fatalf("enable tax retainer: %v", err)
	}
	// Enabling twice must be rejected cleanly.
	if prevDup := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetTaxRetainer, Payload: enRaw}); prevDup.Valid {
		t.Fatal("expected duplicate enable set_tax_retainer blocked")
	}

	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !pc.TaxRetainerActive {
		t.Fatal("expected TaxRetainerActive == true after enable")
	}
	// Canonical tax_legal_retainer subscription entity exists and NO duplicate legacy Kind=="tax_retainer" outflow contract exists.
	for _, c := range eng.State.Contracts.ActiveOutflows() {
		if c.Payer == actor.ID && c.Kind == "tax_retainer" {
			t.Fatalf("unexpected legacy duplicate tax_retainer contract alongside canonical subscription: %+v", c)
		}
	}
	subs := eng.QuerySubscriptions("en")
	var retainerItemID kernel.EntityID
	for _, p := range subs.ActivePlans {
		if p.DefID == "tax_legal_retainer" {
			retainerItemID = p.EntityID
			break
		}
	}
	if retainerItemID == 0 {
		t.Fatalf("expected canonical tax_legal_retainer subscription entity in ActivePlans, got %+v", subs.ActivePlans)
	}
	if !actor.Tags["retained_counsel"] {
		t.Fatal("expected retained_counsel tag active after enable")
	}

	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("step with active tax retainer: %v", err)
	}

	disRaw, _ := sim.MarshalPayload(sim.SetTaxRetainerPayload{Enable: false})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetTaxRetainer, Payload: disRaw}); err != nil {
		t.Fatalf("disable tax retainer: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	retEnt := eng.State.Entities.Get(retainerItemID)
	icAfter, _, _ := kernel.GetComponent[modern.ItemComponent](retEnt, eng.Components, modern.CompItem)
	if pcAfter.TaxRetainerActive || icAfter.SubscriptionActive || actor.Tags["retained_counsel"] {
		t.Fatalf("expected TaxRetainerActive=false, SubscriptionActive=false, and retained_counsel removed; pc=%v ic=%v tags=%v",
			pcAfter.TaxRetainerActive, icAfter.SubscriptionActive, actor.Tags)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed after tax retainer lifecycle: %v", err)
	}
}
