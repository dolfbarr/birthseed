package kernel_test

import (
	"encoding/json"
	"errors"
	"math"
	"testing"

	"birthseed/internal/kernel"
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

func TestKernelPruneArchivedPersonalChronicleAndMutationSeqs(t *testing.T) {
	t.Parallel()

	es := kernel.NewEntityStore()
	reg := kernel.NewComponentRegistry()
	if err := kernel.RegisterComponent[int](reg, "test:comp", 1, nil); err != nil {
		t.Fatalf("RegisterComponent: %v", err)
	}
	g := kernel.NewRelationGraph()

	seq0 := reg.WriteSeq()
	ent := es.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	if err := kernel.SetComponent(ent, reg, "test:comp", 42); err != nil {
		t.Fatalf("SetComponent: %v", err)
	}
	if reg.WriteSeq() <= seq0 {
		t.Fatalf("expected WriteSeq to advance after SetComponent: before=%d after=%d", seq0, reg.WriteSeq())
	}

	rev0 := g.Revision()
	rel := g.Add(kernel.Relation{From: ent.ID, To: ent.ID + 1, Kind: kernel.RelFriend, Strength: 50, CreatedAt: 1})
	rev1 := g.Revision()
	if rev1 <= rev0 {
		t.Fatalf("expected graph revision to advance on Add: before=%d after=%d", rev0, rev1)
	}
	g.Remove(rel.ID)
	if g.Revision() <= rev1 {
		t.Fatalf("expected graph revision to advance on Remove: before=%d after=%d", rev1, g.Revision())
	}
	rev2 := g.Revision()
	g.RebuildIndexes()
	if g.Revision() <= rev2 {
		t.Fatalf("expected graph revision to advance on RebuildIndexes: before=%d after=%d", rev2, g.Revision())
	}

	ws := kernel.NewWorldState(7, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd"}}, 1, 2, 3)
	for i := 0; i < 250; i++ {
		seq := ws.NextChronicleSeq()
		ws.AppendChronicle(kernel.ChronicleEntry{
			Tick:     kernel.Tick(i + 1),
			Seq:      seq,
			ActorID:  ent.ID,
			Category: "life",
			Text:     kernel.NewTextRef("modern.chron.born", nil),
		})
	}
	for i := 0; i < 50; i++ {
		seq := ws.NextChronicleSeq()
		ws.AppendChronicle(kernel.ChronicleEntry{
			Tick:     kernel.Tick(i + 1),
			Seq:      seq,
			Category: "world",
			Text:     kernel.NewTextRef("world.beat", nil),
		})
	}
	prevChronSeq := ws.ChronSeqCounter
	dropped := ws.PruneArchivedPersonalChronicle(100)
	if dropped != 150 {
		t.Fatalf("PruneArchivedPersonalChronicle(100) dropped=%d, want 150", dropped)
	}
	if len(ws.Chronicle) != 150 {
		t.Fatalf("expected 150 retained entries (100 personal + 50 world news), got %d", len(ws.Chronicle))
	}
	if ws.ChronSeqCounter != prevChronSeq {
		t.Fatalf("ChronSeqCounter mutated by prune: got=%d want=%d", ws.ChronSeqCounter, prevChronSeq)
	}
	var firstPersonalSeq uint64
	for _, entry := range ws.Chronicle {
		if !kernel.IsWorldNewsEntry(entry) {
			firstPersonalSeq = entry.Seq
			break
		}
	}
	if firstPersonalSeq != 151 {
		t.Fatalf("expected oldest retained personal entry Seq=151, got %d", firstPersonalSeq)
	}

	for i := 0; i < 180; i++ {
		seq := ws.NextChronicleSeq()
		ws.AppendChronicle(kernel.ChronicleEntry{
			Tick:     kernel.Tick(300 + i),
			Seq:      seq,
			Category: "world",
			Text:     kernel.NewTextRef("world.beat", nil),
		})
	}
	worldCount := 0
	for _, entry := range ws.Chronicle {
		if kernel.IsWorldNewsEntry(entry) {
			worldCount++
		}
	}
	if worldCount > 216 {
		t.Fatalf("expected bounded world news <= 216 (limit+slack) after prune + AppendChronicle, got %d", worldCount)
	}
}

func TestKernelCoverageAndBranchContracts(t *testing.T) {
	t.Parallel()

	// 1. ItemDef helpers (EffectiveSurface, EffectiveMinAge).
	if got := (kernel.ItemDef{Surface: kernel.SurfaceSubscription, RequiredMinAge: 25}).EffectiveSurface(); got != kernel.SurfaceSubscription {
		t.Fatalf("EffectiveSurface explicit = %q", got)
	}
	if got := (kernel.ItemDef{Category: "credential"}).EffectiveSurface(); got != kernel.SurfaceCredential {
		t.Fatalf("EffectiveSurface credential = %q", got)
	}
	if got := (kernel.ItemDef{Category: "health", BasePrice: 0, UpkeepPerMonth: 500}).EffectiveSurface(); got != kernel.SurfaceSubscription {
		t.Fatalf("EffectiveSurface health subscription = %q", got)
	}
	if got := (kernel.ItemDef{Category: "goods"}).EffectiveSurface(); got != kernel.SurfaceStore {
		t.Fatalf("EffectiveSurface default = %q", got)
	}
	if got := (kernel.ItemDef{}).EffectiveMinAge(); got != 18 {
		t.Fatalf("EffectiveMinAge default = %d, want 18", got)
	}
	if got := (kernel.ItemDef{RequiredMinAge: 21}).EffectiveMinAge(); got != 21 {
		t.Fatalf("EffectiveMinAge explicit = %d, want 21", got)
	}

	// 2. Entity & ComponentRegistry cache/flush/borrow/error paths + nil receivers.
	type badMarshaler struct {
		Fn func()
	}
	var nilReg *kernel.ComponentRegistry
	if nilReg.WriteSeq() != 0 {
		t.Fatal("nil registry WriteSeq must be 0")
	}
	var nilEnt *kernel.Entity
	_ = nilEnt.FlushComponents()
	_ = nilEnt.FlushAndValidate(nilReg)
	if err := kernel.SetComponent(nilEnt, nilReg, "c", 1); err == nil {
		t.Fatal("expected error setting component on nil entity")
	}
	reg := kernel.NewComponentRegistry()
	if err := kernel.RegisterComponent[int](reg, "num", 1, nil); err != nil {
		t.Fatalf("RegisterComponent num: %v", err)
	}
	if err := kernel.RegisterComponent[badMarshaler](reg, "bad", 1, nil); err != nil {
		t.Fatalf("RegisterComponent bad: %v", err)
	}
	if err := kernel.SetComponent(&kernel.Entity{}, nilReg, "num", 1); err == nil {
		t.Fatal("expected nil registry error in SetComponent")
	}
	if err := kernel.SetComponent(&kernel.Entity{}, reg, "missing", 1); err == nil {
		t.Fatal("expected unregistered component error in SetComponent")
	}
	ent := &kernel.Entity{ID: 7, Kind: kernel.KindPerson, Alive: true}
	if ptr, ok, err := kernel.BorrowComponent[int](nilEnt, reg, "num"); err != nil || ok || ptr != nil {
		t.Fatalf("nil BorrowComponent mismatch: ptr=%v ok=%v err=%v", ptr, ok, err)
	}
	if _, ok, err := kernel.BorrowComponent[int](ent, reg, "num"); err != nil || ok {
		t.Fatalf("empty BorrowComponent mismatch: ok=%v err=%v", ok, err)
	}
	if err := kernel.SetComponent(ent, reg, "num", 10); err != nil {
		t.Fatalf("SetComponent initial: %v", err)
	}
	// Update cached *T in place + BorrowComponent fast cache hit.
	if err := kernel.SetComponent(ent, reg, "num", 25); err != nil {
		t.Fatalf("SetComponent update: %v", err)
	}
	if err := ent.FlushComponents(); err != nil {
		t.Fatalf("FlushComponents first dirty flush: %v", err)
	}
	// Clean FlushComponents skips unchanged entries, and setting another component leaves num clean.
	if err := kernel.RegisterComponent[string](reg, "tag", 1, nil); err != nil {
		t.Fatalf("RegisterComponent tag: %v", err)
	}
	if err := kernel.SetComponent(ent, reg, "tag", "ok"); err != nil {
		t.Fatalf("SetComponent tag: %v", err)
	}
	if err := ent.FlushAndValidate(reg); err != nil {
		t.Fatalf("FlushAndValidate mixed dirty/clean failed: %v", err)
	}
	if ptr, ok, err := kernel.BorrowComponent[int](ent, reg, "num"); err != nil || !ok || *ptr != 25 {
		t.Fatalf("BorrowComponent cache hit failed: ptr=%v ok=%v err=%v", ptr, ok, err)
	}
	if err := ent.FlushAndValidate(reg); err != nil {
		t.Fatalf("FlushAndValidate failed: %v", err)
	}
	// Clean FlushComponents and FlushAndValidate skip dirty marshaling without error.
	if err := ent.FlushComponents(); err != nil || ent.FlushAndValidate(reg) != nil {
		t.Fatal("clean FlushComponents/FlushAndValidate should succeed")
	}
	// Uncached BorrowComponent decoding from JSON Components map + validation/unmarshal errors.
	uncached := &kernel.Entity{
		ID: 9,
		Components: map[string]kernel.ComponentEnvelope{
			"num": {SchemaVersion: 1, Payload: json.RawMessage(`77`)},
		},
	}
	if ptr, ok, bErr := kernel.BorrowComponent[int](uncached, reg, "num"); bErr != nil || !ok || *ptr != 77 {
		t.Fatalf("uncached BorrowComponent failed: ptr=%v ok=%v err=%v", ptr, ok, bErr)
	}
	// Pre-populated unvalidated envelope goes through sorted FlushAndValidate validation pass.
	unvalEnt := &kernel.Entity{
		ID: 11,
		Components: map[string]kernel.ComponentEnvelope{
			"num": {SchemaVersion: 1, Payload: json.RawMessage(`55`)},
		},
	}
	if fErr := unvalEnt.FlushAndValidate(reg); fErr != nil {
		t.Fatalf("FlushAndValidate valid envelope: %v", fErr)
	}
	unregEnt := &kernel.Entity{
		ID: 12,
		Components: map[string]kernel.ComponentEnvelope{
			"unknown": {SchemaVersion: 1, Payload: json.RawMessage(`1`)},
		},
	}
	if fErr := unregEnt.FlushAndValidate(reg); fErr == nil {
		t.Fatal("expected error in FlushAndValidate for unregistered component")
	}
	badJSONEnt := &kernel.Entity{
		ID: 10,
		Components: map[string]kernel.ComponentEnvelope{
			"num": {SchemaVersion: 1, Payload: json.RawMessage(`"not_int"`)},
		},
	}
	if _, _, bErr := kernel.BorrowComponent[int](badJSONEnt, reg, "num"); bErr == nil {
		t.Fatal("expected JSON unmarshal error in BorrowComponent")
	}
	badEnt := &kernel.Entity{ID: 8}
	_ = kernel.SetComponent(badEnt, reg, "bad", badMarshaler{Fn: func() {}})
	if err := badEnt.FlushComponents(); err == nil {
		t.Fatal("expected marshal error from FlushComponents for func field")
	}
	if err := badEnt.FlushAndValidate(reg); err == nil {
		t.Fatal("expected marshal error from FlushAndValidate for func field")
	}

	// 3. RelationGraph nil revision, ForEachOutgoing (complete + early stop), HasOutgoingKind.
	var nilGraph *kernel.RelationGraph
	if nilGraph.Revision() != 0 {
		t.Fatal("nil graph Revision must be 0")
	}
	g := kernel.NewRelationGraph()
	g.Add(kernel.Relation{From: 1, To: 2, Kind: kernel.RelFriend, Strength: 60})
	g.Add(kernel.Relation{From: 1, To: 3, Kind: kernel.RelFriend, Strength: 80})
	if !g.HasOutgoingKind(1, kernel.RelFriend) || g.HasOutgoingKind(1, kernel.RelSpouse) {
		t.Fatal("HasOutgoingKind mismatch")
	}
	seenEdges := 0
	g.ForEachOutgoing(1, kernel.RelFriend, func(_ *kernel.Relation) bool {
		seenEdges++
		return false // early stop after first edge
	})
	if seenEdges != 1 {
		t.Fatalf("expected early stop in ForEachOutgoing after 1 edge, got %d", seenEdges)
	}

	// 4. ModifierStack HasTarget, ForEachTarget, EvalEntity (including nil stack).
	var nilMS *kernel.ModifierStack
	if nilMS.HasTarget(1, "s") {
		t.Fatal("nil ModifierStack HasTarget must be false")
	}
	nilMS.ForEachTarget(1, "s", func(_ kernel.Modifier) bool { return true })
	ms := kernel.NewModifierStack()
	_ = ms.Add(kernel.Modifier{ID: "m1", EntityID: 1, Stat: "eff", Op: kernel.ModAdd, Value: 5})
	_ = ms.Add(kernel.Modifier{ID: "m2", EntityID: 1, Stat: "eff", Op: kernel.ModAdd, Value: 3})
	if !ms.HasTarget(1, "eff") || ms.HasTarget(2, "eff") {
		t.Fatal("ModifierStack HasTarget mismatch")
	}
	modSeen := 0
	ms.ForEachTarget(1, "eff", func(_ kernel.Modifier) bool {
		modSeen++
		return false
	})
	if modSeen != 1 {
		t.Fatalf("ForEachTarget early stop saw %d modifiers, want 1", modSeen)
	}
	if v := ms.EvalEntity(1, "eff", 10, 0, 100, true); v != 18 {
		t.Fatalf("EvalEntity = %f, want 18", v)
	}

	// 5. ContractStore OutflowsForPayer & InflowsForPayee.
	cs := kernel.NewContractStore()
	if got := cs.OutflowsForPayer(99); got != nil {
		t.Fatalf("expected nil OutflowsForPayer for absent entity, got %+v", got)
	}
	if got := cs.InflowsForPayee(99); got != nil {
		t.Fatalf("expected nil InflowsForPayee for absent entity, got %+v", got)
	}
	cs.Add(kernel.Contract{Payer: 1, Payee: 2, Direction: kernel.DirectionOutflow, Resource: "usd", Amount: 100, Priority: 1, Active: true})
	cs.Add(kernel.Contract{Payer: 3, Payee: 2, Direction: kernel.DirectionInflow, Resource: "usd", Amount: 100, Priority: 1, Active: true})
	if len(cs.OutflowsForPayer(1)) != 1 || len(cs.InflowsForPayee(2)) != 1 {
		t.Fatal("expected active contract in OutflowsForPayer/InflowsForPayee")
	}

	// 6. Bus IsWorldNewsEntry branches & State RecordWorldChronicle + Prune guards.
	if !kernel.IsWorldNewsEntry(kernel.ChronicleEntry{WorldNews: true, Category: "politics", Text: kernel.NewTextRef("modern.chron.election", nil)}) {
		t.Fatal("expected explicit WorldNews=true entry to classify as world news")
	}
	if kernel.IsWorldNewsEntry(kernel.ChronicleEntry{ActorID: 42, Category: "tech", Text: kernel.NewTextRef("modern.chron.biotech_therapy", nil)}) {
		t.Fatal("expected personal ActorID>0 entry NOT to classify as world news")
	}
	if !kernel.IsWorldNewsEntry(kernel.ChronicleEntry{Category: "macro", Text: kernel.NewTextRef("modern.chron.firm_bankrupt", nil)}) {
		t.Fatal("expected ActorID==0 macro entry to classify as world news")
	}
	if kernel.IsWorldNewsEntry(kernel.ChronicleEntry{Category: "business", Text: kernel.NewTextRef("modern.chron.firm_bankrupt", nil)}) {
		t.Fatal("expected business entry NOT to classify as world news")
	}
	if kernel.IsWorldNewsEntry(kernel.ChronicleEntry{ActorID: 42, Category: "civic", Text: kernel.NewTextRef("modern.chron.civic_vote", nil)}) {
		t.Fatal("expected personal civic entry NOT to classify as world news")
	}

	ws := kernel.NewWorldState(11, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd"}}, 1, 2, 3)
	var nilWS *kernel.WorldState
	if nilWS.PruneArchivedPersonalChronicle(10) != 0 || ws.PruneArchivedPersonalChronicle(0) != 0 || ws.PruneArchivedPersonalChronicle(10) != 0 {
		t.Fatal("PruneArchivedPersonalChronicle guards should return 0")
	}
	ws.ActiveActorID = 42
	ctx := &kernel.TickContext{State: ws, Components: reg}
	wEntry := ctx.RecordWorldChronicle("macro", kernel.NewTextRef("modern.chron.macro_shock_started", nil), nil)
	if wEntry.Seq == 0 || wEntry.ActorID != 0 {
		t.Fatalf("RecordWorldChronicle returned invalid world entry: %+v", wEntry)
	}

	// 7. Snapshot tamper / version error guards & ParseSemVer prerelease errors.
	e1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(e1, reg, "num", 99)
	rawSnap, err := kernel.EncodeSnapshot(ws, kernel.SnapshotMeta{SimVersion: "1.0.1"}, nil)
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	var env kernel.SnapshotEnvelope
	if err := json.Unmarshal(rawSnap, &env); err != nil {
		t.Fatalf("unmarshal snap env: %v", err)
	}
	tamperedEnv := env
	tamperedEnv.Tick++
	tamperedRaw, _ := json.Marshal(tamperedEnv)
	if _, _, dErr := kernel.DecodeSnapshotWithUpcasters(tamperedRaw, reg, nil); !errors.Is(dErr, kernel.ErrSnapshotChecksumMismatch) {
		t.Fatalf("expected ErrSnapshotChecksumMismatch on tampered Tick, got %v", dErr)
	}
	if kernel.MinSupportedSnapshotFormatVersion > 2 {
		oldEnv := env
		oldEnv.FormatVersion = 2
		oldRaw, _ := json.Marshal(oldEnv)
		if _, _, dErr := kernel.DecodeSnapshotWithUpcasters(oldRaw, reg, nil); !errors.Is(dErr, kernel.ErrUnsupportedSnapshotVersion) {
			t.Fatalf("expected ErrUnsupportedSnapshotVersion for v2 save, got %v", dErr)
		}
	}
	if _, _, dErr := kernel.DecodeSnapshotWithUpcasters([]byte(`{"format_version":999}`), reg, nil); !errors.Is(dErr, kernel.ErrUnsupportedSnapshotVersion) {
		t.Fatalf("expected ErrUnsupportedSnapshotVersion for format_version 999, got %v", dErr)
	}
	if _, err := kernel.ParseSemVer("1.0.0+build1"); err != nil {
		t.Fatalf("ParseSemVer build suffix: %v", err)
	}
	if _, err := kernel.ParseSemVer("999999999999999999999999999.0.0"); err == nil {
		t.Fatal("expected integer overflow error in ParseSemVer")
	}

	// Graph & EntityStore JSON round-trip and malformed input errors + Clock sub-unit checks.
	if err := json.Unmarshal([]byte(`{bad`), g); err == nil {
		t.Fatal("expected error unmarshaling malformed RelationGraph")
	}
	if rawG, mErr := json.Marshal(g); mErr != nil || len(rawG) == 0 {
		t.Fatalf("RelationGraph MarshalJSON failed: err=%v", mErr)
	}
	es2 := kernel.NewEntityStore()
	if err := json.Unmarshal([]byte(`{bad`), es2); err == nil {
		t.Fatal("expected error unmarshaling malformed EntityStore")
	}
	clk := kernel.NewClock(kernel.DefaultMonthlyCalendar())
	if clk.Year(-1) != 2025 || clk.SubUnit(-1) != 12 || clk.Quarter(-1) != 4 || clk.IsQuarterBoundary(-1) {
		t.Fatalf("negative clock helper mismatch: y=%d m=%d q=%d qb=%v",
			clk.Year(-1), clk.SubUnit(-1), clk.Quarter(-1), clk.IsQuarterBoundary(-1))
	}

	// 8. Ledger canonical overflow, appendRecent shrink, SwapFX clearing-entity error + flow, and RedenominateAll.
	noFX := kernel.NewResourceLedger([]kernel.ResourceDef{{ID: "usd", BaseFX: 1}, {ID: "eur", BaseFX: 0.9}}, 0, 0, 0)
	if _, sErr := noFX.SwapFX(1, 5, "usd", "eur", 100, 10_000); sErr == nil {
		t.Fatal("expected error on SwapFX without FX clearing entities")
	}
	ol := kernel.NewResourceLedger([]kernel.ResourceDef{{ID: "usd", BaseFX: 1}, {ID: "eur", BaseFX: 0.9}}, 1, 2, 3)
	ol.MaxRecent = 0
	_ = ol.Mint(1, 5, "usd", 50_000, "no_recent")
	if len(ol.Recent) != 0 {
		t.Fatal("expected MaxRecent=0 to record zero recent entries")
	}
	if outEUR, sErr := ol.SwapFX(1, 5, "usd", "eur", 1_000, 100_000); sErr != nil || outEUR <= 0 {
		t.Fatalf("SwapFX usd->eur failed: out=%d err=%v", outEUR, sErr)
	}
	ol.DecayFXFlows()
	ol.Recent = make([]kernel.LedgerEntry, 5)
	ol.MaxRecent = 2
	_ = ol.Mint(2, 5, "usd", 10, "shrink_recent")
	if len(ol.Recent) != 2 {
		t.Fatalf("expected Recent shrunk to MaxRecent=2, got %d", len(ol.Recent))
	}
	wsRed := kernel.NewWorldState(19, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", BaseFX: 1}}, 1, 2, 3)
	wsRed.Opportunities = []kernel.Opportunity{{ID: "op1", Resource: "usd", Price: 1_000}}
	wsRed.EnqueueInterrupt(kernel.PendingInterrupt{ID: "i1", Resource: "usd", Amount: 500})
	if rErr := wsRed.RedenominateAll("usd", 1); rErr == nil {
		t.Fatal("expected error for RedenominateAll factor 1")
	}
	if rErr := wsRed.RedenominateAll("usd", 10); rErr != nil {
		t.Fatalf("RedenominateAll failed: %v", rErr)
	}
	if wsRed.Opportunities[0].Price != 100 || wsRed.PendingInterrupts[0].Amount != 50 {
		t.Fatalf("expected opportunities & interrupts rescaled 10:1, got opp=%d intr=%d",
			wsRed.Opportunities[0].Price, wsRed.PendingInterrupts[0].Amount)
	}
	ol.Accounts[1] = map[kernel.ResourceID]kernel.Amount{"usd": math.MaxInt64}
	ol.Accounts[2] = map[kernel.ResourceID]kernel.Amount{"usd": 1}
	if err := ol.VerifyConservation(); err == nil {
		t.Fatal("expected conservation overflow error via canonical fallback path")
	}
}
