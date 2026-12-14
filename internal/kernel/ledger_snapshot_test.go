package kernel_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"birthseed/internal/kernel"
)

func newTestResources() []kernel.ResourceDef {
	return []kernel.ResourceDef{
		{ID: "usd", Name: "US Dollar", Symbol: "$", Kind: "currency", BaseFX: 1.0},
		{ID: "eur", Name: "Euro", Symbol: "€", Kind: "currency", BaseFX: 0.92},
		{ID: "try", Name: "Turkish Lira", Symbol: "₺", Kind: "currency", BaseFX: 35.0},
	}
}

func TestLedgerFXSwapDepthSlippageAndPayWithAutoFX(t *testing.T) {
	t.Parallel()

	const (
		fxPool  kernel.EntityID = 9001
		fxRev   kernel.EntityID = 9002
		roundID kernel.EntityID = 9003
		alice   kernel.EntityID = 10
		bob     kernel.EntityID = 20
	)
	l := kernel.NewResourceLedger(newTestResources(), fxPool, fxRev, roundID)
	if err := l.Mint(0, alice, "usd", 1_000_000, "init"); err != nil { // $10,000
		t.Fatalf("mint: %v", err)
	}
	if err := l.Mint(0, alice, "eur", 100_000, "init"); err != nil { // €1,000
		t.Fatalf("mint eur: %v", err)
	}

	// Cumulative depth slippage: two sequential $2,000 swaps in one tick must pay higher spread on swap #2.
	out1, err := l.SwapFX(1, alice, "usd", "try", 200_000, 1_000_000)
	if err != nil || out1 <= 0 {
		t.Fatalf("swap 1 failed: out=%d err=%v", out1, err)
	}
	out2, err := l.SwapFX(1, alice, "usd", "try", 200_000, 1_000_000)
	if err != nil || out2 <= 0 {
		t.Fatalf("swap 2 failed: out=%d err=%v", out2, err)
	}
	if out2 >= out1 {
		t.Fatalf("expected cumulative per-tick depth slippage (out2=%d < out1=%d)", out2, out1)
	}
	if l.Balance(fxRev, "usd") <= 0 {
		t.Fatal("expected FX spread revenue booked to FXSpreadRevID")
	}
	if err := l.VerifyConservation(); err != nil {
		t.Fatalf("conservation violated after FX swaps: %v", err)
	}

	// DecayFXFlows must decay net flow and reset tick volume.
	prevFlow := l.FXFlows["usd"].DecayedNetFlowUSD
	l.DecayFXFlows()
	if l.FXFlows["usd"].TickVolumeUSD != 0 || l.FXFlows["usd"].DecayedNetFlowUSD >= prevFlow {
		t.Fatalf("expected decayed flow < %d and zero tick volume, got %+v", prevFlow, l.FXFlows["usd"])
	}

	// PayWithAutoFX atomic failure: requesting €50,000 must fail WITHOUT touching Alice's balances.
	usdBefore := l.Balance(alice, "usd")
	eurBefore := l.Balance(alice, "eur")
	err = l.PayWithAutoFX(2, alice, bob, "eur", "eur", 5_000_000, 10_000_000, "rent")
	if !errors.Is(err, kernel.ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}
	if l.Balance(alice, "usd") != usdBefore || l.Balance(alice, "eur") != eurBefore {
		t.Fatal("failed PayWithAutoFX mutated balances / burned FX spread")
	}

	// PayWithAutoFX atomic success: €2,000 uses Alice's €1,000 + exact USD deficit converted.
	if err := l.PayWithAutoFX(2, alice, bob, "eur", "eur", 200_000, 10_000_000, "rent"); err != nil {
		t.Fatalf("PayWithAutoFX failed: %v", err)
	}
	if l.Balance(bob, "eur") != 200_000 {
		t.Fatalf("expected bob to receive 200_000 eur, got %d", l.Balance(bob, "eur"))
	}
	if err := l.VerifyConservation(); err != nil {
		t.Fatalf("conservation violated after PayWithAutoFX: %v", err)
	}
}

func TestAtomicRedenominationPreservesExactConservation(t *testing.T) {
	t.Parallel()

	const (
		fxPool  kernel.EntityID = 9001
		fxRev   kernel.EntityID = 9002
		roundID kernel.EntityID = 9003
	)
	ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), newTestResources(), fxPool, fxRev, roundID)
	ws.Ledger.FXRates["try"] = 12_500.0

	// Deliberately indivisible balances (creating truncation dust on /1000).
	_ = ws.Ledger.Mint(0, 1, "try", 600, "init")
	_ = ws.Ledger.Mint(0, 2, "try", 405, "init")
	_ = ws.Ledger.Mint(0, 3, "try", 999_999, "init")
	_ = ws.Ledger.Transfer(1, 3, 4, "try", 333, "tx", false)
	_ = ws.Ledger.Burn(1, 3, "try", 123, "sink", false)

	c := ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: 1, Payee: 2, Resource: "try", Amount: 500_000, ArrearsAmount: 150_000, Active: true,
	})
	ws.Opportunities = append(ws.Opportunities, kernel.Opportunity{
		ID: "opp1", Resource: "try", Price: 2_500_000,
	})
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "i1", StoryletID: "s1", Tick: 1, Resource: "try", Amount: 750_000,
	})

	if err := ws.RedenominateAll("try", 1000); err != nil {
		t.Fatalf("RedenominateAll failed: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation broken after redenomination: %v", err)
	}
	if ws.CurrencyEpoch["try"] != 1 || ws.RedenomFactor["try"] != 1000.0 {
		t.Fatalf("epoch/factor not updated: epoch=%d factor=%f", ws.CurrencyEpoch["try"], ws.RedenomFactor["try"])
	}
	if ws.Ledger.FXRates["try"] != 12.5 {
		t.Fatalf("expected FX rate 12.5, got %f", ws.Ledger.FXRates["try"])
	}
	if got := ws.Contracts.Get(c.ID); got.Amount != 500 || got.ArrearsAmount != 150 {
		t.Fatalf("contract not rescaled: %+v", got)
	}
	if ws.Opportunities[0].Price != 2500 || ws.PendingInterrupts[0].Amount != 750 {
		t.Fatalf("opportunity/interrupt not rescaled: opp=%d intr=%d", ws.Opportunities[0].Price, ws.PendingInterrupts[0].Amount)
	}
}

// TestWholeGraphSnapshotFixedPoint is the Commit-2 Hard Gate:
// Encode -> Decode -> RebuildIndexes -> Encode must produce byte-identical JSON,
// preserve exact RNG continuation, validate typed Components, and reject tampering.
func TestWholeGraphSnapshotFixedPoint(t *testing.T) {
	t.Parallel()

	type marketComp struct {
		Prices []kernel.Amount `json:"prices"`
	}
	reg := kernel.NewComponentRegistry()
	if err := kernel.RegisterComponent[marketComp](reg, "modern:market_hist", 1, nil); err != nil {
		t.Fatalf("register component: %v", err)
	}

	const (
		fxPool  kernel.EntityID = 9001
		fxRev   kernel.EntityID = 9002
		roundID kernel.EntityID = 9003
	)
	ws := kernel.NewWorldState(1337, kernel.DefaultMonthlyCalendar(), newTestResources(), fxPool, fxRev, roundID)
	ws.Clock.Tick = 18
	ws.ActiveActorID = 10
	ws.StorytellerPreset = "calm"
	for i := 0; i < 37; i++ {
		_ = ws.RNG.Uint64()
	}

	// Populate entities in non-sorted ID order to stress canonical ordering.
	eCity := ws.Entities.Add(kernel.Entity{ID: 30, Kind: kernel.KindCity, DefID: "modern:city:berlin", NameRef: kernel.NewTextRef("city.berlin", nil), Alive: true})
	ePlayer := ws.Entities.Add(kernel.Entity{ID: 10, Kind: kernel.KindPerson, DefID: "core:person", NameRef: kernel.NewTextRef("person.player", nil), BaseStats: map[kernel.StatID]float64{"core:stat:health": 88}, Tags: map[string]bool{"insured": true}, Alive: true})
	if err := kernel.SetComponent(eCity, reg, "modern:market_hist", marketComp{Prices: []kernel.Amount{10000, 10450, 9950}}); err != nil {
		t.Fatalf("set component: %v", err)
	}
	_ = ePlayer

	ws.Graph.Add(kernel.Relation{ID: 9, From: 30, To: 10, Kind: kernel.RelFriend, Symmetric: true, Strength: 50, CreatedAt: 2})
	ws.Graph.Add(kernel.Relation{ID: 3, From: 10, To: 30, Kind: kernel.RelLocatedIn, CreatedAt: 0})
	_ = ws.Modifiers.Add(kernel.Modifier{ID: "z_mod", EntityID: 10, Stat: "core:stat:stress", Op: kernel.ModAdd, Value: 5, Source: kernel.NewTextRef("focus.grind", nil), ExpiresAt: 24})
	_ = ws.Modifiers.Add(kernel.Modifier{ID: "a_mod", EntityID: 30, Stat: "modern:stat:rent", Op: kernel.ModMul, Value: 0.1, Source: kernel.NewTextRef("macro.boom", nil)})
	ws.Contracts.Add(kernel.Contract{ID: 7, Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential, Payer: 10, Payee: 30, Resource: "eur", Amount: 120_000, Active: true})
	ws.Contracts.Add(kernel.Contract{ID: 2, Kind: "payroll", Direction: kernel.DirectionInflow, Priority: kernel.PriorityEssential, Payer: 30, Payee: 10, Resource: "eur", Amount: 450_000, Active: true})

	_ = ws.Ledger.Mint(0, 10, "usd", 500_000, "init")
	_, _ = ws.Ledger.SwapFX(5, 10, "usd", "eur", 100_000, 5_000_000)

	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	cause := kernel.NewTextRef("cause.hike", nil)
	ctx.RecordChronicle("macro", kernel.NewTextRef("chron.cpi", map[string]kernel.ParamValue{"pct": kernel.FloatParam(4.2)}), &cause)
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr-b", StoryletID: "s.b", Tick: 18, PhaseOrder: 5, EventSeq: ws.NextEventSeq(),
		Title: kernel.NewTextRef("intr.title", nil), Body: kernel.NewTextRef("intr.body", nil),
	})
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr-a", StoryletID: "s.a", Tick: 18, PhaseOrder: 2, EventSeq: ws.NextEventSeq(),
		Title: kernel.NewTextRef("intr.title2", nil), Body: kernel.NewTextRef("intr.body2", nil),
	})

	meta := kernel.SnapshotMeta{SimVersion: "0.1.0-dev", PackSimHash: "abc123", WorldDataHash: "wd0"}
	b1, err := kernel.EncodeSnapshot(ws, meta, reg)
	if err != nil {
		t.Fatalf("EncodeSnapshot #1: %v", err)
	}

	wsDecoded, env, err := kernel.DecodeSnapshot(b1, reg)
	if err != nil {
		t.Fatalf("DecodeSnapshot: %v", err)
	}
	if env.PackSimHash != "abc123" || env.Tick != 18 {
		t.Fatalf("unexpected envelope metadata: %+v", env)
	}
	if wsDecoded.StorytellerPreset != "calm" {
		t.Fatalf("expected StorytellerPreset calm after decode, got %q", wsDecoded.StorytellerPreset)
	}

	// Re-encode immediately after Decode + RebuildIndexes and assert byte-for-byte fixed point.
	b2, err := kernel.EncodeSnapshot(wsDecoded, meta, reg)
	if err != nil {
		t.Fatalf("EncodeSnapshot #2: %v", err)
	}
	if !bytes.Equal(b1, b2) {
		t.Fatalf("snapshot round-trip is NOT byte-identical:\nb1=%s\nb2=%s", string(b1), string(b2))
	}

	// Verify exact RNG continuation parity after reload.
	for i := 0; i < 50; i++ {
		if a, b := ws.RNG.Uint64(), wsDecoded.RNG.Uint64(); a != b {
			t.Fatalf("post-decode RNG diverged at draw %d: %d != %d", i, a, b)
		}
	}

	// Verify tamper detection.
	tampered := bytes.Replace(b1, []byte(`"active_actor_id":10`), []byte(`"active_actor_id":99`), 1)
	if _, _, err := kernel.DecodeSnapshot(tampered, reg); !errors.Is(err, kernel.ErrSnapshotChecksumMismatch) {
		t.Fatalf("expected ErrSnapshotChecksumMismatch on tampered snapshot, got %v", err)
	}

	// Verify unsupported format version rejection (pre-v0.19.3 v1, v0.19.3/v0.19.4 v2, and future v99).
	for _, legacyOrFuture := range []string{`"format_version":1`, `"format_version":2`, `"format_version":99`} {
		badVer := bytes.Replace(b1, []byte(`"format_version":3`), []byte(legacyOrFuture), 1)
		if _, _, err := kernel.DecodeSnapshot(badVer, reg); !errors.Is(err, kernel.ErrUnsupportedSnapshotVersion) {
			t.Fatalf("expected ErrUnsupportedSnapshotVersion for %s, got %v", legacyOrFuture, err)
		}
	}
}

func TestValidateEnvelopeBoundsAndUpcasterPipeline(t *testing.T) {
	t.Parallel()

	type v2Comp struct {
		Value int `json:"value"`
	}
	reg := kernel.NewComponentRegistry()
	if err := kernel.RegisterComponent[v2Comp](reg, "test:up", 2, func(from int, raw json.RawMessage) (int, json.RawMessage, error) {
		if from == 1 {
			return 2, json.RawMessage(`{"value":42}`), nil
		}
		return from + 1, raw, nil
	}); err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := reg.ValidateEnvelope("test:up", kernel.ComponentEnvelope{SchemaVersion: 0, Payload: json.RawMessage(`{}`)}); err == nil {
		t.Fatal("expected error for component SchemaVersion <= 0")
	}
	regBadJump := kernel.NewComponentRegistry()
	_ = kernel.RegisterComponent[v2Comp](regBadJump, "test:jump", 2, func(_ int, raw json.RawMessage) (int, json.RawMessage, error) {
		return 5, raw, nil
	})
	if _, err := regBadJump.ValidateEnvelope("test:jump", kernel.ComponentEnvelope{SchemaVersion: 1, Payload: json.RawMessage(`{}`)}); err == nil {
		t.Fatal("expected error when component upcaster jumps beyond registered SchemaVersion")
	}
	up, err := reg.ValidateEnvelope("test:up", kernel.ComponentEnvelope{SchemaVersion: 1, Payload: json.RawMessage(`{"legacy":true}`)})
	if err != nil || up.SchemaVersion != 2 {
		t.Fatalf("expected clean v1->v2 component upcast, got %+v err=%v", up, err)
	}
}

func TestDecodeSnapshotReaderAndMaxSnapshotBytesCap(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), newTestResources(), 9001, 9002, 9003)
	meta := kernel.SnapshotMeta{SimVersion: "1.0.5", PackSimHash: "h", WorldDataHash: "wd"}
	raw, err := kernel.EncodeSnapshot(ws, meta, reg)
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}

	gotWS, gotEnv, err := kernel.DecodeSnapshotReader(bytes.NewReader(raw), reg, nil)
	if err != nil || gotEnv.SimVersion != "1.0.5" || gotWS.RNG == nil {
		t.Fatalf("DecodeSnapshotReader failed: env=%+v err=%v", gotEnv, err)
	}

	oversized := make([]byte, kernel.MaxSnapshotBytes+1)
	if _, _, err := kernel.DecodeSnapshotReader(bytes.NewReader(oversized), reg, nil); !errors.Is(err, kernel.ErrSnapshotTooLarge) {
		t.Fatalf("expected ErrSnapshotTooLarge from DecodeSnapshotReader, got %v", err)
	}
	if _, _, err := kernel.DecodeSnapshotWithUpcasters(oversized, reg, nil); !errors.Is(err, kernel.ErrSnapshotTooLarge) {
		t.Fatalf("expected ErrSnapshotTooLarge from DecodeSnapshotWithUpcasters, got %v", err)
	}
}
