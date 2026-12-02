package kernel_test

import (
	"encoding/json"
	"errors"
	"math"
	"testing"

	"worldline/internal/kernel"
)

func TestKernelBusContractsAndInterruptEdgeCases(t *testing.T) {
	t.Parallel()

	// Normal EventBus drain + Pending() + handler error propagation.
	bus := kernel.NewEventBus()
	var seen []string
	bus.Subscribe("ok", func(_ *kernel.TickContext, e kernel.Event) error {
		seen = append(seen, e.Type)
		return nil
	})
	bus.Emit(kernel.Event{Type: "ok", Tick: 1})
	if bus.Pending() != 1 {
		t.Fatalf("expected 1 pending event, got %d", bus.Pending())
	}
	if err := bus.Drain(nil); err != nil || len(seen) != 1 || bus.Pending() != 0 {
		t.Fatalf("normal drain failed: err=%v seen=%v pending=%d", err, seen, bus.Pending())
	}

	boom := errors.New("handler boom")
	bus.Subscribe("fail", func(_ *kernel.TickContext, _ kernel.Event) error { return boom })
	bus.Emit(kernel.Event{Type: "fail", Tick: 1})
	if err := bus.Drain(nil); !errors.Is(err, boom) {
		t.Fatalf("expected handler error, got %v", err)
	}

	// ContractStore tie-breaking, Remove, Vesting sorting, and RescaleCurrency guards.
	cs := kernel.NewContractStore()
	c1 := cs.Add(kernel.Contract{ID: 5, Kind: "tax", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityTax, CreatedAt: 1, Resource: "usd", Amount: 1000, Active: true})
	c2 := cs.Add(kernel.Contract{ID: 2, Kind: "tax", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityTax, CreatedAt: 1, Resource: "eur", Amount: 2000, Active: true})
	cs.Vesting = []kernel.VestingSchedule{{ID: 9}, {ID: 3}}
	cs.RebuildIndexes()
	if cs.Vesting[0].ID != 3 {
		t.Fatalf("expected sorted vesting ID 3 first, got %d", cs.Vesting[0].ID)
	}
	out := cs.ActiveOutflows()
	if out[0].ID != c2.ID || out[1].ID != c1.ID {
		t.Fatalf("expected ID tie-break [2 5], got [%d %d]", out[0].ID, out[1].ID)
	}
	if err := cs.RescaleCurrency("usd", 0); !errors.Is(err, kernel.ErrDivisionByZero) {
		t.Fatalf("expected ErrDivisionByZero, got %v", err)
	}
	if err := cs.RescaleCurrency("usd", 10); err != nil {
		t.Fatalf("rescale usd failed: %v", err)
	}
	if cs.Get(c2.ID).Amount != 2000 || cs.Get(c1.ID).Amount != 100 {
		t.Fatalf("unexpected rescaled amounts: usd=%d eur=%d", cs.Get(c1.ID).Amount, cs.Get(c2.ID).Amount)
	}
	cs.Remove(999) // missing no-op
	cs.Remove(c1.ID)
	if cs.Get(c1.ID) != nil {
		t.Fatal("expected contract 5 removed")
	}

	// WorldState Chronicle ring truncation, zero-value RebuildIndexes, and full Interrupt tie-breakers.
	emptyWS := &kernel.WorldState{}
	emptyWS.RebuildIndexes()
	emptyWS.MaxChronicle = 2
	for i := 1; i <= 4; i++ {
		emptyWS.AppendChronicle(kernel.ChronicleEntry{Tick: kernel.Tick(i), Seq: uint64(i)})
	}
	if len(emptyWS.Chronicle) != 2 || emptyWS.Chronicle[0].Seq != 3 {
		t.Fatalf("chronicle ring buffer failed: %+v", emptyWS.Chronicle)
	}
	emptyWS.EnqueueInterrupt(kernel.PendingInterrupt{ID: "b", StoryletID: "s1", Tick: 2, PhaseOrder: 1, EventSeq: 1})
	emptyWS.EnqueueInterrupt(kernel.PendingInterrupt{ID: "a", StoryletID: "s1", Tick: 2, PhaseOrder: 1, EventSeq: 1})
	emptyWS.EnqueueInterrupt(kernel.PendingInterrupt{ID: "c", StoryletID: "s0", Tick: 2, PhaseOrder: 1, EventSeq: 1})
	emptyWS.EnqueueInterrupt(kernel.PendingInterrupt{ID: "d", StoryletID: "s9", Tick: 2, PhaseOrder: 1, EventSeq: 0})
	emptyWS.EnqueueInterrupt(kernel.PendingInterrupt{ID: "e", StoryletID: "s9", Tick: 1, PhaseOrder: 9, EventSeq: 9})
	if emptyWS.PendingInterrupts[0].ID != "e" || emptyWS.PendingInterrupts[1].ID != "d" || emptyWS.PendingInterrupts[2].ID != "c" || emptyWS.PendingInterrupts[3].ID != "a" {
		t.Fatalf("unexpected interrupt sort order: %+v", emptyWS.PendingInterrupts)
	}
}

func TestKernelEntityComponentModifierAndGraphErrorPaths(t *testing.T) {
	t.Parallel()

	type dummyComp struct {
		X int `json:"x"`
	}
	reg := kernel.NewComponentRegistry()
	if err := kernel.RegisterComponent[dummyComp](reg, "badver", 0, nil); err == nil {
		t.Fatal("expected error for schemaVersion <= 0")
	}
	_ = kernel.RegisterComponent[dummyComp](reg, "no_upcast", 2, nil)
	_ = kernel.RegisterComponent[dummyComp](reg, "stall_upcast", 2, func(v int, raw json.RawMessage) (int, json.RawMessage, error) {
		return v, raw, nil
	})
	_ = kernel.RegisterComponent[dummyComp](reg, "err_upcast", 2, func(v int, _ json.RawMessage) (int, json.RawMessage, error) {
		return v, nil, errors.New("boom")
	})

	var nilReg *kernel.ComponentRegistry
	if nilReg.Has("x") {
		t.Fatal("nil registry should not have component")
	}
	if _, err := nilReg.ValidateEnvelope("x", kernel.ComponentEnvelope{}); err == nil {
		t.Fatal("expected error validating against nil registry")
	}
	if _, err := reg.ValidateEnvelope("missing", kernel.ComponentEnvelope{}); err == nil {
		t.Fatal("expected error for unregistered component")
	}
	if _, err := reg.ValidateEnvelope("no_upcast", kernel.ComponentEnvelope{SchemaVersion: 99}); err == nil {
		t.Fatal("expected error for future component version")
	}
	if _, err := reg.ValidateEnvelope("no_upcast", kernel.ComponentEnvelope{SchemaVersion: 1, Payload: json.RawMessage(`{}`)}); err == nil {
		t.Fatal("expected error for missing upcaster")
	}
	if _, err := reg.ValidateEnvelope("stall_upcast", kernel.ComponentEnvelope{SchemaVersion: 1, Payload: json.RawMessage(`{}`)}); err == nil {
		t.Fatal("expected error for non-advancing upcaster")
	}
	if _, err := reg.ValidateEnvelope("err_upcast", kernel.ComponentEnvelope{SchemaVersion: 1, Payload: json.RawMessage(`{}`)}); err == nil {
		t.Fatal("expected error from failing upcaster")
	}
	if _, err := reg.ValidateEnvelope("no_upcast", kernel.ComponentEnvelope{SchemaVersion: 2, Payload: json.RawMessage(`{bad`)}); err == nil {
		t.Fatal("expected validation error for malformed JSON payload")
	}

	if err := kernel.SetComponent(nil, reg, "no_upcast", dummyComp{}); err == nil {
		t.Fatal("expected error on nil entity")
	}
	e := &kernel.Entity{ID: 1}
	if err := kernel.SetComponent(e, nil, "no_upcast", dummyComp{}); err == nil {
		t.Fatal("expected error on nil registry")
	}
	if err := kernel.SetComponent(e, reg, "unknown", dummyComp{}); err == nil {
		t.Fatal("expected error on unregistered component")
	}
	if _, ok, err := kernel.GetComponent[dummyComp](nil, reg, "no_upcast"); ok || err != nil {
		t.Fatalf("expected (zero, false, nil) on nil entity, got ok=%v err=%v", ok, err)
	}
	if _, ok, err := kernel.GetComponent[dummyComp](e, reg, "no_upcast"); ok || err != nil {
		t.Fatalf("expected missing component false/nil, got ok=%v err=%v", ok, err)
	}

	// EntityStore overwrite and delete-missing.
	es := kernel.NewEntityStore()
	es.Add(kernel.Entity{ID: 5, Kind: kernel.KindPerson, DefID: "p1", Alive: true})
	es.Add(kernel.Entity{ID: 5, Kind: kernel.KindFirm, DefID: "f1", Alive: true})
	if len(es.ByKind(kernel.KindPerson)) != 0 || len(es.ByKind(kernel.KindFirm)) != 1 {
		t.Fatal("entity overwrite did not update kind index")
	}
	es.Delete(999)

	// RelationGraph overwrite, delete-missing, and expiry rebuild.
	rg := kernel.NewRelationGraph()
	rg.Add(kernel.Relation{ID: 1, From: 1, To: 2, Kind: kernel.RelFriend, ExpiresAt: 5})
	rg.Add(kernel.Relation{ID: 1, From: 1, To: 3, Kind: kernel.RelRival, ExpiresAt: 8})
	rg.RebuildIndexes()
	if len(rg.ByKind(kernel.RelFriend)) != 0 || len(rg.ByKind(kernel.RelRival)) != 1 {
		t.Fatal("relation overwrite did not clean old kind index")
	}
	rg.Remove(999)

	// ModifierStack empty ID, missing remove, floor/ceil/bounds clamping, and RebuildIndexes w/ SourceTag.
	ms := kernel.NewModifierStack()
	if err := ms.Add(kernel.Modifier{ID: ""}); err == nil {
		t.Fatal("expected error for empty modifier ID")
	}
	ms.RemoveByID("missing")
	_ = ms.Add(kernel.Modifier{ID: "f", EntityID: 1, Stat: "s", Op: kernel.ModFloor, Value: 50, SourceTag: "src1"})
	_ = ms.Add(kernel.Modifier{ID: "c", EntityID: 1, Stat: "s", Op: kernel.ModCeil, Value: 60})
	ms.RebuildIndexes()
	if v := ms.EvalValue([]kernel.EntityID{1}, "s", 10, 0, 100, true); v != 50 {
		t.Fatalf("expected floor clamp 50, got %f", v)
	}
	if v := ms.EvalValue([]kernel.EntityID{1}, "s", 90, 0, 100, true); v != 60 {
		t.Fatalf("expected ceil clamp 60, got %f", v)
	}
	if v := ms.EvalValue([]kernel.EntityID{2}, "s", -10, 0, 100, true); v != 0 {
		t.Fatalf("expected min bound 0, got %f", v)
	}
	if v := ms.EvalValue([]kernel.EntityID{2}, "s", 200, 0, 100, true); v != 100 {
		t.Fatalf("expected max bound 100, got %f", v)
	}
}

func TestKernelLedgerSnapshotAndRNGErrorPaths(t *testing.T) {
	t.Parallel()

	l := kernel.NewResourceLedger([]kernel.ResourceDef{
		{ID: "usd", BaseFX: 0}, // defaults to 1.0
		{ID: "eur", BaseFX: 0.9},
	}, 9001, 9002, 9003)
	l.MaxRecent = 2

	if l.Balance(999, "usd") != 0 {
		t.Fatal("expected 0 balance for absent account")
	}
	if err := l.Mint(0, 1, "usd", -1, "neg"); !errors.Is(err, kernel.ErrNegativeAmount) {
		t.Fatalf("expected ErrNegativeAmount on mint, got %v", err)
	}
	if err := l.Mint(0, 1, "usd", 0, "zero"); err != nil {
		t.Fatalf("zero mint should be no-op: %v", err)
	}
	if err := l.Burn(0, 1, "usd", -1, "neg", false); !errors.Is(err, kernel.ErrNegativeAmount) {
		t.Fatalf("expected ErrNegativeAmount on burn, got %v", err)
	}
	if err := l.Burn(0, 1, "usd", 0, "zero", false); err != nil {
		t.Fatalf("zero burn should be no-op: %v", err)
	}
	if err := l.Burn(0, 1, "usd", 10, "short", false); !errors.Is(err, kernel.ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds on burn, got %v", err)
	}
	if err := l.Transfer(0, 1, 2, "usd", -1, "neg", false); !errors.Is(err, kernel.ErrNegativeAmount) {
		t.Fatalf("expected ErrNegativeAmount on transfer, got %v", err)
	}
	if err := l.Transfer(0, 1, 1, "usd", 10, "self", false); err != nil {
		t.Fatalf("self transfer should be no-op: %v", err)
	}
	if err := l.Transfer(0, 1, 2, "usd", 10, "short", false); !errors.Is(err, kernel.ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds on transfer, got %v", err)
	}

	// Direct-balance PayWithAutoFX fast path + Recent ring truncation.
	_ = l.Mint(0, 1, "usd", 500, "m1")
	_ = l.Mint(0, 1, "usd", 500, "m2")
	_ = l.PayWithAutoFX(1, 1, 2, "usd", "usd", 200, 0, "direct")
	if len(l.Recent) != 2 {
		t.Fatalf("expected Recent capped at 2, got %d", len(l.Recent))
	}
	if err := l.PayWithAutoFX(1, 1, 2, "usd", "usd", -5, 0, "neg"); !errors.Is(err, kernel.ErrNegativeAmount) {
		t.Fatalf("expected ErrNegativeAmount on PayWithAutoFX, got %v", err)
	}
	if err := l.PayWithAutoFX(1, 1, 2, "usd", "usd", 0, 0, "zero"); err != nil {
		t.Fatalf("zero PayWithAutoFX should be no-op: %v", err)
	}

	// QuoteSwapFX / SwapFX / ConvertToUSD / Redenominate guards.
	if _, err := l.ConvertToUSD("zzz", 100); !errors.Is(err, kernel.ErrUnknownResource) {
		t.Fatalf("expected ErrUnknownResource, got %v", err)
	}
	if _, _, err := l.QuoteSwapFX("usd", "eur", -1, 0); !errors.Is(err, kernel.ErrNegativeAmount) {
		t.Fatalf("expected ErrNegativeAmount, got %v", err)
	}
	if out, spread, err := l.QuoteSwapFX("usd", "usd", 100, 0); err != nil || out != 100 || spread != 0 {
		t.Fatalf("same-currency quote mismatch: out=%d spread=%d err=%v", out, spread, err)
	}
	if _, _, err := l.QuoteSwapFX("zzz", "usd", 100, 0); !errors.Is(err, kernel.ErrUnknownResource) {
		t.Fatalf("expected unknown from currency error, got %v", err)
	}
	if _, _, err := l.QuoteSwapFX("usd", "zzz", 100, 0); !errors.Is(err, kernel.ErrUnknownResource) {
		t.Fatalf("expected unknown to currency error, got %v", err)
	}
	// Huge trade relative to depth hits 2000 bps cap cleanly.
	if out, spread, err := l.QuoteSwapFX("usd", "eur", 100_000, 100); err != nil || out <= 0 || spread <= 0 {
		t.Fatalf("capped slippage quote failed: out=%d spread=%d err=%v", out, spread, err)
	}
	if out, err := l.SwapFX(1, 1, "usd", "usd", 50, 0); err != nil || out != 50 {
		t.Fatalf("same-currency swap failed: out=%d err=%v", out, err)
	}
	if _, err := l.SwapFX(1, 1, "usd", "eur", 999_999, 0); !errors.Is(err, kernel.ErrInsufficientFunds) {
		t.Fatalf("expected insufficient funds on swap, got %v", err)
	}
	if err := l.Redenominate("usd", 1); err == nil {
		t.Fatal("expected error for redenom factor <= 1")
	}

	// Deliberately tamper with balance to verify VerifyConservation catches leaks.
	l.Accounts[1]["usd"] += 7
	if err := l.VerifyConservation(); err == nil {
		t.Fatal("expected VerifyConservation to detect balance tampering")
	}

	// MulDiv 128-bit overflow (hi >= ud) and negative overflow.
	if _, err := kernel.MulDiv(math.MaxInt64, math.MaxInt64, 2); !errors.Is(err, kernel.ErrAmountOverflow) {
		t.Fatalf("expected ErrAmountOverflow for hi>=ud, got %v", err)
	}
	if _, err := kernel.MulDiv(math.MinInt64, 2, 1); !errors.Is(err, kernel.ErrAmountOverflow) {
		t.Fatalf("expected ErrAmountOverflow for MinInt64*2, got %v", err)
	}

	// RNG zero-value lazy init & invalid JSON/base64 errors.
	var zeroRNG kernel.RNG
	_ = zeroRNG.Uint64()
	if err := json.Unmarshal([]byte(`123`), &zeroRNG); err == nil {
		t.Fatal("expected error unmarshaling non-string RNG JSON")
	}
	if err := json.Unmarshal([]byte(`"!!!not-base64"`), &zeroRNG); err == nil {
		t.Fatal("expected error unmarshaling bad base64 RNG")
	}

	// Snapshot error paths.
	if _, err := kernel.EncodeSnapshot(nil, kernel.SnapshotMeta{}, nil); err == nil {
		t.Fatal("expected error encoding nil WorldState")
	}
	if _, _, err := kernel.DecodeSnapshot([]byte(`{bad`), nil); err == nil {
		t.Fatal("expected error decoding malformed snapshot JSON")
	}
}
