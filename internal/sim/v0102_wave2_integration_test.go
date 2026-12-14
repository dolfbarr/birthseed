package sim_test

import (
	"bytes"
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func mustResolveInterrupt(t *testing.T, eng *sim.Engine, choiceID string) {
	t.Helper()
	if len(eng.State.PendingInterrupts) == 0 {
		t.Fatal("expected pending interrupt")
	}
	intr := eng.State.PendingInterrupts[0]
	raw, err := sim.MarshalPayload(sim.ResolveInterruptPayload{
		InterruptID: intr.ID,
		ChoiceID:    choiceID,
	})
	if err != nil {
		t.Fatalf("MarshalPayload(%s): %v", choiceID, err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
		t.Fatalf("Apply(resolve_interrupt %s/%s): %v", intr.StoryletID, choiceID, err)
	}
}

func TestV0102Wave2InterruptResolversEventsAndActionsHub(t *testing.T) {
	t.Parallel()

	// 1. Teen Sandbox (Age 17, StartingCashUSD: 0) retains realistic sampled family wealth class and receives Age-18 gift.
	engMinor, err := sim.NewPlayableModernEngine(9701, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingAge:     17,
		StartingCashUSD: 0,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine minor DEU: %v", err)
	}
	wsMinor := engMinor.State
	minor := wsMinor.Entities.Get(wsMinor.ActiveActorID)
	pcMinor, _, _ := kernel.GetComponent[modern.PersonComponent](minor, engMinor.Components, modern.CompPerson)
	if pcMinor.FamilyWealthClass == "" {
		t.Fatal("expected non-empty sampled FamilyWealthClass on Age-17 Sandbox spawn with StartingCashUSD=0")
	}
	// Verify parental OccupationText on QuerySocial before parenting/retirement checks.
	socMinor := engMinor.QuerySocial("en")
	foundParentOcc := false
	for _, c := range socMinor.Contacts {
		if c.Relation == kernel.RelParent && c.OccupationText != "" {
			foundParentOcc = true
			break
		}
	}
	if !foundParentOcc {
		t.Fatalf("expected at least one living parent with OccupationText in QuerySocial, got %+v", socMinor.Contacts)
	}

	// Verify poverty work pressure manual storylet never fires from random QBN roll when not triggered by household.
	wsMinor.PendingInterrupts = nil
	wsMinor.StoryletCooldowns[modern.StoryletFamilyPovertyWorkPressure] = wsMinor.Clock.Tick + 200
	pcMinor.FamilyWealthClass = modern.FamilyClassExtremePoverty
	_ = kernel.SetComponent(minor, engMinor.Components, modern.CompPerson, pcMinor)
	for i := 0; i < 6; i++ {
		if _, err := engMinor.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick teen %d: %v", i, err)
		}
		for _, intr := range wsMinor.PendingInterrupts {
			if intr.StoryletID == modern.StoryletFamilyPovertyWorkPressure {
				t.Fatalf("manual_trigger storylet %q should not fire while on household cooldown", intr.StoryletID)
			}
		}
		wsMinor.PendingInterrupts = nil
	}

	// Test all 3 family_poverty_work_pressure interrupt choices.
	wsMinor.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_pov_work", StoryletID: modern.StoryletFamilyPovertyWorkPressure, Tick: wsMinor.Clock.Tick, PhaseOrder: int(kernel.PhaseEvents),
		EventSeq: wsMinor.NextEventSeq(),
		Choices:  []kernel.InterruptChoice{{ID: "take_teen_work"}},
	})
	mustResolveInterrupt(t, engMinor, "take_teen_work")
	chMinor := engMinor.QueryCharacter("en")
	if chMinor.ActiveSideHustle != modern.SideHustleTeenPartTime || chMinor.ActiveSideHustleText == "" {
		t.Fatalf("expected take_teen_work to activate %q, got %+v", modern.SideHustleTeenPartTime, chMinor)
	}

	wsMinor.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_pov_school", StoryletID: modern.StoryletFamilyPovertyWorkPressure, Tick: wsMinor.Clock.Tick, PhaseOrder: int(kernel.PhaseEvents),
		EventSeq: wsMinor.NextEventSeq(),
		Choices:  []kernel.InterruptChoice{{ID: "refuse_stay_school"}},
	})
	eduBefore := minor.BaseStats["core:stat:education"]
	mustResolveInterrupt(t, engMinor, "refuse_stay_school")
	if minor.BaseStats["core:stat:education"] <= eduBefore {
		t.Fatalf("expected refuse_stay_school to boost education: before=%.2f after=%.2f", eduBefore, minor.BaseStats["core:stat:education"])
	}

	wsMinor.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_pov_aid", StoryletID: modern.StoryletFamilyPovertyWorkPressure, Tick: wsMinor.Clock.Tick, PhaseOrder: int(kernel.PhaseEvents),
		EventSeq: wsMinor.NextEventSeq(),
		Choices:  []kernel.InterruptChoice{{ID: "seek_aid_stipend"}},
	})
	cashBeforeAid := engMinor.QueryCharacter("en").CashLocal
	mustResolveInterrupt(t, engMinor, "seek_aid_stipend")
	if engMinor.QueryCharacter("en").CashLocal <= cashBeforeAid {
		t.Fatalf("expected seek_aid_stipend grant to increase local cash: before=%d after=%d", cashBeforeAid, engMinor.QueryCharacter("en").CashLocal)
	}

	// Check Actions Hub contains career:side_hustle for teen.
	hubMinor := engMinor.QueryActionsHub("en", sim.ActionHubContext{})
	hasSideHustleAction := false
	for _, cat := range hubMinor.Categories {
		for _, act := range cat.Actions {
			if act.ID == "career:side_hustle" {
				hasSideHustleAction = true
				break
			}
		}
	}
	if !hasSideHustleAction {
		t.Fatal("expected career:side_hustle action in Actions Hub")
	}

	// Step Age-17 teen to Age 18 -> verify Coming-of-Age gift triggers cleanly!
	for i := 0; i < 14; i++ {
		wsMinor.PendingInterrupts = nil
		if _, err := engMinor.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick to age 18 (%d): %v", i, err)
		}
		pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](minor, engMinor.Components, modern.CompPerson)
		if pcCur.AgeYears >= 18 {
			break
		}
	}
	pcAge18, _, _ := kernel.GetComponent[modern.PersonComponent](minor, engMinor.Components, modern.CompPerson)
	if pcAge18.AgeYears < 18 || !pcAge18.ComingOfAgeGiftPaid {
		t.Fatalf("expected Age 18 ComingOfAgeGiftPaid=true on Berlin teen, age=%d paid=%v", pcAge18.AgeYears, pcAge18.ComingOfAgeGiftPaid)
	}

	// 2. Ultra-wealthy Age 18 character: parent death EventPersonDied -> mourning choices, trust reveal, Stress Break Tiers 1..3, Actions Hub entries.
	engAdult, err := sim.NewPlayableModernEngine(9702, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       18,
		StartingCashUSD:   30_000_000,
		FamilyWealthClass: modern.FamilyClassUltraWealthy,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine adult USA: %v", err)
	}
	wsAdult := engAdult.State
	actor := wsAdult.Entities.Get(wsAdult.ActiveActorID)
	pcAdult, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engAdult.Components, modern.CompPerson)

	// Ensure a locked Age-25 trust fund is attached so QueryCharacter projects TrustFundRevealed at Age 18.
	if len(pcAdult.TrustFunds) == 0 {
		escrow := wsAdult.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		_ = wsAdult.Ledger.Mint(wsAdult.Clock.Tick, escrow.ID, "usd", 25_000_000, "test_trust")
		pcAdult.TrustFunds = []modern.TrustFundAccount{{
			ID: "tf_test", Kind: "family", EscrowEntityID: escrow.ID, Currency: "usd",
			InitialPrincipal: 25_000_000, UnlockAge: 25, Status: modern.TrustStatusLocked,
		}}
		_ = kernel.SetComponent(actor, engAdult.Components, modern.CompPerson, pcAdult)
	}
	chAdult := engAdult.QueryCharacter("en")
	if !chAdult.TrustFundRevealed || chAdult.TrustFundLockedUSD <= 0 || chAdult.TrustFundUnlockAge <= 0 || chAdult.FamilyWealthClassText == "" {
		t.Fatalf("expected TrustFundRevealed + FamilyWealthClassText on Age-18 ultra_wealthy char, got %+v", chAdult)
	}

	// Trigger EventPersonDied for a parent during StepOneTick!
	var parentID kernel.EntityID
	for _, edge := range wsAdult.Graph.Outgoing(actor.ID, kernel.RelParent) {
		parentID = edge.To
		break
	}
	if parentID == 0 {
		t.Fatal("expected parent entity on Age-18 actor")
	}
	parentEnt := wsAdult.Entities.Get(parentID)
	parentEnt.BaseStats["core:stat:health"] = 0
	if _, err := engAdult.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick parent death: %v", err)
	}
	foundMourning := false
	for _, intr := range wsAdult.PendingInterrupts {
		if intr.StoryletID == modern.StoryletBereavementMourning {
			foundMourning = true
		}
	}
	if !foundMourning {
		t.Fatalf("expected StoryletBereavementMourning enqueued on parent death, interrupts=%+v", wsAdult.PendingInterrupts)
	}
	for _, cid := range []string{"leave", "family", "work"} {
		hasMourning := len(wsAdult.PendingInterrupts) > 0 && wsAdult.PendingInterrupts[0].StoryletID == modern.StoryletBereavementMourning
		if !hasMourning {
			wsAdult.PendingInterrupts = nil
			wsAdult.EnqueueInterrupt(kernel.PendingInterrupt{
				ID: "intr_mourn_" + cid, StoryletID: modern.StoryletBereavementMourning, Tick: wsAdult.Clock.Tick,
				PhaseOrder: int(kernel.PhasePlayer), EventSeq: wsAdult.NextEventSeq(),
				Choices: []kernel.InterruptChoice{{ID: cid}},
			})
		}
		mustResolveInterrupt(t, engAdult, cid)
		_, _ = engAdult.StepOneTick()
	}
	pcAdult, _, _ = kernel.GetComponent[modern.PersonComponent](actor, engAdult.Components, modern.CompPerson)
	if !slices.Contains(pcAdult.CopingTraits, modern.CopingWorkaholicNumbing) {
		t.Fatalf("expected work mourning choice to add CopingWorkaholicNumbing, got %v", pcAdult.CopingTraits)
	}

	// Exercise all Stress Break Tiers 1..3 choice resolvers cleanly.
	cases := []struct {
		storylet string
		choice   string
	}{
		{modern.StoryletStressBreakTier1, "adaptive"},
		{modern.StoryletStressBreakTier1, "maladaptive"},
		{modern.StoryletStressBreakTier1, "stoic"},
		{modern.StoryletStressBreakTier2, "leave"},
		{modern.StoryletStressBreakTier2, "retreat"},
		{modern.StoryletStressBreakTier2, "push"},
		{modern.StoryletStressBreakTier3, "stabilize"},
	}
	for i, tc := range cases {
		actor.BaseStats["core:stat:stress"] = 80
		wsAdult.PendingInterrupts = nil
		wsAdult.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         "intr_sb_" + tc.choice,
			StoryletID: tc.storylet,
			Tick:       wsAdult.Clock.Tick + kernel.Tick(i),
			PhaseOrder: int(kernel.PhasePlayer),
			EventSeq:   wsAdult.NextEventSeq(),
			Choices:    []kernel.InterruptChoice{{ID: tc.choice}},
		})
		mustResolveInterrupt(t, engAdult, tc.choice)
	}

	// Verify Actions Hub exposes biz:tax_retainer and people:child_care, and retired parent OccupationText!
	parent2ID := kernel.EntityID(0)
	for _, edge := range wsAdult.Graph.Outgoing(actor.ID, kernel.RelParent) {
		if edge.To != parentID {
			parent2ID = edge.To
			break
		}
	}
	if parent2ID != 0 {
		p2Ent := wsAdult.Entities.Get(parent2ID)
		p2pc, _, _ := kernel.GetComponent[modern.PersonComponent](p2Ent, engAdult.Components, modern.CompPerson)
		p2pc.Retired = true
		_ = kernel.SetComponent(p2Ent, engAdult.Components, modern.CompPerson, p2pc)
		socEN := engAdult.QuerySocial("en")
		socRU := engAdult.QuerySocial("ru")
		foundRetEN, foundRetRU := false, false
		for _, c := range socEN.Contacts {
			if c.PersonID == parent2ID && c.OccupationText == "Retired" {
				foundRetEN = true
			}
		}
		for _, c := range socRU.Contacts {
			if c.PersonID == parent2ID && c.OccupationText == "На пенсии" {
				foundRetRU = true
			}
		}
		if !foundRetEN || !foundRetRU {
			t.Fatalf("expected retired parent OccupationText in EN & RU, got en=%v ru=%v", foundRetEN, foundRetRU)
		}
	}

	// Verify Action Hub IDs and Tax Retainer enable command.
	wsAdult.PendingInterrupts = nil
	hub := engAdult.QueryActionsHub("en", sim.ActionHubContext{})
	seen := make(map[string]sim.ActionRowView)
	for _, cat := range hub.Categories {
		for _, a := range cat.Actions {
			seen[a.ID] = a
		}
	}
	for _, reqID := range []string{"career:side_hustle", "biz:tax_retainer", "people:child_care"} {
		if _, ok := seen[reqID]; !ok {
			t.Fatalf("expected Actions Hub item %q", reqID)
		}
	}
	if seen["people:child_care"].Status != wire.ActionStatusPrereq {
		t.Fatalf("expected people:child_care prereq-blocked without minor child, got status=%v reason=%q",
			seen["people:child_care"].Status, seen["people:child_care"].BlockReason)
	}

	// Activate Tax Retainer and check CharacterView.TaxRetainerActive!
	taxCmd := kernel.CommandEnvelope{
		Type:    seen["biz:tax_retainer"].Command.Type,
		Payload: bytes.TrimSpace(seen["biz:tax_retainer"].Command.Payload),
	}
	if prevTax := engAdult.Preview("en", taxCmd); !prevTax.Valid {
		t.Fatalf("expected valid biz:tax_retainer preview, got %+v", prevTax)
	}
	if _, err := engAdult.Apply(taxCmd); err != nil {
		t.Fatalf("Apply(biz:tax_retainer): %v", err)
	}
	if !engAdult.QueryCharacter("en").TaxRetainerActive {
		t.Fatal("expected QueryCharacter().TaxRetainerActive == true after activation")
	}
}
