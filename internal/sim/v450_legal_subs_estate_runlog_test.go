package sim

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/systems/legal"
)

func TestV450LegalSubsEstateAndRunLog(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(4587, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     32,
		StartingCashUSD: 60_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	ws.Clock.Tick = 24
	actor := ws.Entities.Get(ws.ActiveActorID)

	setPC := func(fn func(*modern.PersonComponent)) {
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		fn(&pc)
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	}

	// --- 1. commands_legal.go: OffshoreTransfer, LegalDefense, SetTaxRetainer, resolveTaxEnforcementChoice ---
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdOffshoreTransfer, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad offshore JSON must fail")
	}
	depRaw, _ := MarshalPayload(OffshoreTransferPayload{Direction: OffshoreDeposit, AmountUSD: 2_000_000, Jurisdiction: "CHE"})
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 16 })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdOffshoreTransfer, Payload: depRaw}); p.Valid || p.Status != wire.ActionStatusAgeLocked {
		t.Fatalf("underage offshore preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 32; pc.LegalStatus = modern.LegalStatusIncarcerated })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdOffshoreTransfer, Payload: depRaw}); p.Valid || p.Status != wire.ActionStatusBlocked {
		t.Fatalf("incarcerated offshore preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) { pc.LegalStatus = modern.LegalStatusClean })
	smallDep, _ := MarshalPayload(OffshoreTransferPayload{Direction: OffshoreDeposit, AmountUSD: 100})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdOffshoreTransfer, Payload: smallDep}); err == nil {
		t.Fatal("below-min offshore transfer must fail")
	}
	badJur, _ := MarshalPayload(OffshoreTransferPayload{Direction: OffshoreDeposit, AmountUSD: 2_000_000, Jurisdiction: "ZZZ"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdOffshoreTransfer, Payload: badJur}); err == nil {
		t.Fatal("unsupported jurisdiction must fail")
	}
	badDir, _ := MarshalPayload(OffshoreTransferPayload{Direction: "bogus", AmountUSD: 2_000_000, Jurisdiction: "CHE"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdOffshoreTransfer, Payload: badDir}); err == nil {
		t.Fatal("unknown direction must fail")
	}
	repTooMuch, _ := MarshalPayload(OffshoreTransferPayload{Direction: OffshoreRepatriate, AmountUSD: 2_000_000, Jurisdiction: "CHE"})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdOffshoreTransfer, Payload: repTooMuch}); p.Valid || p.Status != wire.ActionStatusNeedCash {
		t.Fatalf("repatriate exceeding offshore balance preview = %+v", p)
	}
	// Deposit then repatriate.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdOffshoreTransfer, Payload: depRaw}); err != nil {
		t.Fatalf("offshore deposit: %v", err)
	}
	repRaw, _ := MarshalPayload(OffshoreTransferPayload{Direction: OffshoreRepatriate, AmountUSD: 1_000_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdOffshoreTransfer, Payload: repRaw}); err != nil {
		t.Fatalf("offshore repatriate: %v", err)
	}

	// LegalDefense: bad JSON, bad tier, age<18, retain tier 2, already higher tier 1 blocked, same tier low risk blocked.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdLegalDefense, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad legal_defense JSON must fail")
	}
	badTier, _ := MarshalPayload(LegalDefensePayload{Tier: 9})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdLegalDefense, Payload: badTier}); err == nil {
		t.Fatal("invalid tier must fail")
	}
	t2Raw, _ := MarshalPayload(LegalDefensePayload{Tier: 2})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdLegalDefense, Payload: t2Raw}); err != nil {
		t.Fatalf("retain tier 2 defense: %v", err)
	}
	t1Raw, _ := MarshalPayload(LegalDefensePayload{Tier: 1})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdLegalDefense, Payload: t1Raw}); p.Valid || p.Status != wire.ActionStatusCompleted {
		t.Fatalf("downgrade defense tier preview = %+v", p)
	}
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdLegalDefense, Payload: t2Raw}); p.Valid || p.Status != wire.ActionStatusCompleted {
		t.Fatalf("same tier low risk preview = %+v", p)
	}

	// SetTaxRetainer: bad JSON, already inactive completed, enable (creates item), enable again completed, disable (removes item & legacy contract).
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetTaxRetainer, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad tax retainer JSON must fail")
	}
	retOff, _ := MarshalPayload(SetTaxRetainerPayload{Enable: false})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSetTaxRetainer, Payload: retOff}); p.Valid || p.Status != wire.ActionStatusCompleted {
		t.Fatalf("disable inactive retainer preview = %+v", p)
	}
	retOn, _ := MarshalPayload(SetTaxRetainerPayload{Enable: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetTaxRetainer, Payload: retOn}); err != nil {
		t.Fatalf("enable tax retainer: %v", err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetTaxRetainer, Payload: retOff}); err != nil {
		t.Fatalf("disable tax retainer: %v", err)
	}

	// resolveTaxEnforcementChoice across contest_trial, deferred_plan, and settle_fine (with offshore fallback).
	tctx := &kernel.TickContext{State: ws, Components: eng.Components, Bus: eng.Bus}
	setPC(func(pc *modern.PersonComponent) { pc.FineOwedUSD = 200_000 })
	eng.resolveTaxEnforcementChoice(tctx, legal.ChoiceContestTrial)
	setPC(func(pc *modern.PersonComponent) { pc.LegalStatus = modern.LegalStatusClean; pc.FineOwedUSD = 200_000 })
	eng.resolveTaxEnforcementChoice(tctx, legal.ChoiceDeferredPlan)
	setPC(func(pc *modern.PersonComponent) { pc.LegalStatus = modern.LegalStatusClean; pc.FineOwedUSD = 200_000 })
	eng.resolveTaxEnforcementChoice(tctx, legal.ChoiceSettleFine)

	// --- 2. commands_lifestyle_subs.go: applyPercentDiscountAmount, reconcileOwnedItemsOnLoad, CancelSubscription, SetLifestyle ---
	if applyPercentDiscountAmount(0, 0.2) != 0 || applyPercentDiscountAmount(100_000, 0.99) != 15_000 {
		t.Fatal("applyPercentDiscountAmount clamp mismatch")
	}
	// Enable tax retainer again, add a legacy tax_retainer contract & pre-0.10.5 bare item, run reconcileOwnedItemsOnLoad, then cancel via CmdCancelSubscription.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetTaxRetainer, Payload: retOn}); err != nil {
		t.Fatalf("re-enable tax retainer: %v", err)
	}
	bareItem := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "laptop_basic", Alive: true, CreatedAt: 5})
	_ = kernel.SetComponent(bareItem, eng.Components, modern.CompItem, modern.ItemComponent{DefID: "laptop_basic"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bareItem.ID, Kind: kernel.RelOwns})
	ws.Contracts.Add(kernel.Contract{Kind: "tax_retainer", Payer: actor.ID, Active: true, Direction: kernel.DirectionOutflow})
	eng.reconcileOwnedItemsOnLoad("0.10.0")

	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCancelSubscription, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad cancel_subscription JSON must fail")
	}
	canSubRaw, _ := MarshalPayload(CancelSubscriptionPayload{DefID: "tax_legal_retainer"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCancelSubscription, Payload: canSubRaw}); err != nil {
		t.Fatalf("CancelSubscription: %v", err)
	}
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdCancelSubscription, Payload: canSubRaw}); p.Valid || p.Status != wire.ActionStatusCompleted {
		t.Fatalf("already-canceled subscription preview = %+v", p)
	}

	// SetLifestyle: bad JSON, unknown tier, underage, happy path.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetLifestyle, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad lifestyle JSON must fail")
	}
	badLS, _ := MarshalPayload(SetLifestylePayload{Tier: "bogus"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetLifestyle, Payload: badLS}); err == nil {
		t.Fatal("unknown lifestyle must fail")
	}
	luxLS, _ := MarshalPayload(SetLifestylePayload{Tier: modern.LifestyleLuxury})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetLifestyle, Payload: luxLS}); err != nil {
		t.Fatalf("SetLifestyle luxury: %v", err)
	}

	// --- 3. commands_estate_v133.go: SetWill, AssignBusinessHeir, HandoverBusiness, ManageTermLife, personTermLifeRiskFactors ---
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetWill, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad set_will JSON must fail")
	}
	badWill, _ := MarshalPayload(SetWillPayload{Preset: "invalid_preset"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetWill, Payload: badWill}); err == nil {
		t.Fatal("invalid will preset must fail")
	}
	badHeirWill, _ := MarshalPayload(SetWillPayload{Preset: modern.WillPresetPrimaryHeir, PrimaryHeirID: actor.ID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetWill, Payload: badHeirWill}); err == nil {
		t.Fatal("self primary heir must fail")
	}
	badGuardWill, _ := MarshalPayload(SetWillPayload{Preset: modern.WillPresetEqualFamily, GuardianID: 999999})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetWill, Payload: badGuardWill}); err == nil {
		t.Fatal("invalid guardian must fail")
	}
	badOptOut, _ := MarshalPayload(SetWillPayload{Preset: modern.WillPresetEqualFamily, CivilWillOptOut: true})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSetWill, Payload: badOptOut}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("non-GCC civil will opt-out preview = %+v", p)
	}
	// Valid charity legacy will.
	charWill, _ := MarshalPayload(SetWillPayload{Preset: modern.WillPresetCharityLegacy, CharityShareBps: 6000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetWill, Payload: charWill}); err != nil {
		t.Fatalf("SetWill charity_legacy: %v", err)
	}

	// Business heir + handover.
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{PlayerOwned: true, Currency: kernel.ReserveCurrency})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})
	adultChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(adultChild, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 22})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: adultChild.ID, Kind: kernel.RelChild})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAssignBusinessHeir, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad assign_business_heir JSON must fail")
	}
	hoNoHeir, _ := MarshalPayload(HandoverBusinessPayload{BusinessID: biz.ID})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdHandoverBusiness, Payload: hoNoHeir}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("handover without heir preview = %+v", p)
	}
	inEligHeir, _ := MarshalPayload(AssignBusinessHeirPayload{BusinessID: biz.ID, HeirID: actor.ID})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdAssignBusinessHeir, Payload: inEligHeir}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("ineligible business heir preview = %+v", p)
	}
	assignHeir, _ := MarshalPayload(AssignBusinessHeirPayload{BusinessID: biz.ID, HeirID: adultChild.ID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAssignBusinessHeir, Payload: assignHeir}); err != nil {
		t.Fatalf("AssignBusinessHeir: %v", err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdHandoverBusiness, Payload: hoNoHeir}); err != nil {
		t.Fatalf("HandoverBusiness: %v", err)
	}
	ws.PendingInterrupts = nil

	// ManageTermLife + personTermLifeRiskFactors.
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Habits = []modern.HabitTrackState{{Kind: modern.HabitSmoking, Stage: modern.HabitStageCasual}}
	hc.Chronics = []modern.ChronicCondition{{Kind: "hypertension", Stage: "uncontrolled"}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
	sm, chUn := personTermLifeRiskFactors(ws, eng.Components, actor)
	if !sm || !chUn {
		t.Fatalf("personTermLifeRiskFactors = (%v,%v) want (true,true)", sm, chUn)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdManageTermLife, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad term_life JSON must fail")
	}
	tlBadAct, _ := MarshalPayload(ManageTermLifePayload{Action: "bogus"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdManageTermLife, Payload: tlBadAct}); err == nil {
		t.Fatal("unknown term life action must fail")
	}
	tlCancelEmpty, _ := MarshalPayload(ManageTermLifePayload{Action: "cancel"})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdManageTermLife, Payload: tlCancelEmpty}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("cancel inactive term life preview = %+v", p)
	}
	tlEnroll, _ := MarshalPayload(ManageTermLifePayload{Action: "enroll", Tier: modern.TermLifeTier5x})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdManageTermLife, Payload: tlEnroll}); err != nil {
		t.Fatalf("enroll term life: %v", err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdManageTermLife, Payload: tlCancelEmpty}); err != nil {
		t.Fatalf("cancel term life: %v", err)
	}

	// --- 4. runlog.go: Default dirs, MigrateLegacyTimelineStoreIfNeeded, OpenRunLogger, LogCommand, LogTickSnapshot, LogInterruptResolution ---
	if DefaultDataDir() == "" || LegacyDefaultDataDir() == "" || DefaultRunLogPath() == "" || DefaultPacksDir() == "" {
		t.Fatal("default XDG dirs must not be empty")
	}
	tmpRoot := t.TempDir()
	legDir := filepath.Join(tmpRoot, "legacy")
	priDir := filepath.Join(tmpRoot, "primary")
	if err := os.MkdirAll(filepath.Join(legDir, "state"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legDir, "state", "timelines.sqlite"), []byte("sqlite-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legDir, "state", "timelines.sqlite-wal"), []byte("wal-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	migrated, err := MigrateLegacyTimelineStoreIfNeeded(priDir, legDir)
	if err != nil || !migrated {
		t.Fatalf("MigrateLegacyTimelineStoreIfNeeded = (%v, %v)", migrated, err)
	}
	// Second migration call must be idempotent no-op.
	if migrated2, err := MigrateLegacyTimelineStoreIfNeeded(priDir, legDir); err != nil || migrated2 {
		t.Fatalf("second migration = (%v, %v)", migrated2, err)
	}
	logPath := filepath.Join(tmpRoot, "logs", "test.log")
	fl, err := OpenRunLogger(logPath)
	if err != nil {
		t.Fatalf("OpenRunLogger: %v", err)
	}
	if fl.Path() != logPath {
		t.Fatalf("RunLogger.Path = %q want %q", fl.Path(), logPath)
	}
	fl.LogCommand(1, "cmd_ok", nil)
	fl.LogCommand(1, "cmd_err", errors.New("boom"))
	if err := fl.Close(); err != nil {
		t.Fatalf("fl.Close: %v", err)
	}
	var buf bytes.Buffer
	wl := NewWriterRunLogger(&buf)
	ws.CurrencyEpoch = map[kernel.ResourceID]int{"usd": 1}
	wl.LogTickSnapshot(eng)
	ws.CurrencyEpoch["usd"] = 2 // trigger REDENOM log line
	setPC(func(pc *modern.PersonComponent) {
		pc.PendingLayoff = &modern.LayoffContext{CareerDefID: "junior_developer", SeveranceMonthly: 100_000, SeveranceMonths: 3, Currency: "usd"}
		pc.SeveranceMonthsLeft = 2
		pc.SeveranceMonthlyAmt = 100_000
		pc.SeveranceCurrency = "usd"
	})
	ws.PendingInterrupts = []kernel.PendingInterrupt{{StoryletID: "test_intr", Amount: 50_000, Resource: "usd"}}
	wl.LogTickSnapshot(eng)
	wl.LogInterruptResolution(eng, ws.PendingInterrupts[0], "choice_1")
	actor.Alive = false
	wl.LogTickSnapshot(eng)
	out := buf.String()
	if !strings.Contains(out, "[REDENOM]") || !strings.Contains(out, "[DEATH]") || !strings.Contains(out, "[INTR]") {
		t.Fatalf("expected REDENOM/DEATH/INTR in run log, got:\n%s", out)
	}
}
