package kernel

import (
	"errors"
	"strings"
	"testing"
)

func TestV450MutationKillsKernelBoundaries(t *testing.T) {
	t.Parallel()

	// 1. Kills bus.go:55 (> -> >= on maxWaveDepth > 0) and bus.go:96 (> -> >= on processed > b.maxEvents).
	bus := NewEventBus()
	bus.SetLimits(0, 2) // maxWaveDepth=0 must be ignored (keep default 8), maxEvents=2 applied.
	bus.Emit(Event{Type: "evt.a"})
	bus.Emit(Event{Type: "evt.b"})
	if err := bus.Drain(&TickContext{}); err != nil {
		t.Fatalf("Drain with exactly maxEvents=2 and SetLimits(0, 2) must succeed, got: %v", err)
	}
	bus.Emit(Event{Type: "evt.1"})
	bus.Emit(Event{Type: "evt.2"})
	bus.Emit(Event{Type: "evt.3"})
	if err := bus.Drain(&TickContext{}); !errors.Is(err, ErrEventFloodDetected) {
		t.Fatalf("Drain with 3 > maxEvents=2 = %v, want ErrEventFloodDetected", err)
	}

	// 2. Kills clock.go:68 (<= -> < on cad <= 0 in NewClock).
	clk := NewClock(CalendarDef{TicksPerYear: 12, DefaultCadence: 0})
	if clk.Cadence != CadenceQuarterly {
		t.Fatalf("NewClock(DefaultCadence=0).Cadence = %d, want CadenceQuarterly (%d)", clk.Cadence, CadenceQuarterly)
	}

	// 3. Kills contracts.go:135 (|| -> && on nextMin == 0 || c.ExpiresAt < nextMin in Expire).
	cs := NewContractStore()
	c1 := cs.Add(Contract{Kind: "rent", Direction: DirectionOutflow, Active: true, ExpiresAt: 5})
	c2 := cs.Add(Contract{Kind: "rent", Direction: DirectionOutflow, Active: true, ExpiresAt: 10})
	cs.Expire(5)
	if cs.Items[c1.ID].Active {
		t.Fatalf("c1 should have expired at tick 5")
	}
	if !cs.Items[c2.ID].Active {
		t.Fatalf("c2 should still be active at tick 5")
	}
	cs.Expire(10)
	if cs.Items[c2.ID].Active {
		t.Fatalf("c2 should have expired at tick 10 (minExpiry must advance to 10 after c1 expires)")
	}

	// 4. Kills entity.go:139 (== -> != on d.BasePrice == 0 in EffectiveSurface).
	subItem := ItemDef{Category: "health", BasePrice: 0, UpkeepPerMonth: 500}
	if got := subItem.EffectiveSurface(); got != SurfaceSubscription {
		t.Fatalf("health item with BasePrice=0, Upkeep>0: EffectiveSurface = %q, want %q", got, SurfaceSubscription)
	}
	storeItem := ItemDef{Category: "health", BasePrice: 2500, UpkeepPerMonth: 500}
	if got := storeItem.EffectiveSurface(); got != SurfaceStore {
		t.Fatalf("health item with BasePrice>0: EffectiveSurface = %q, want %q", got, SurfaceStore)
	}

	// 5. Kills entity.go:524 (== -> != on e.Tags == nil in EntityStore.Add).
	es := NewEntityStore()
	ent := es.Add(Entity{Kind: KindPerson, Alive: true, Tags: map[string]bool{"vip": true}})
	if !ent.Tags["vip"] {
		t.Fatalf("EntityStore.Add dropped non-nil Tags map")
	}

	// 6. Kills graph.go:123 (&& -> || on r.Symmetric && r.From > r.To).
	g := NewRelationGraph()
	dirRel := g.Add(Relation{Kind: "boss", From: 20, To: 10, Symmetric: false})
	if dirRel.From != 20 || dirRel.To != 10 {
		t.Fatalf("non-symmetric relation swapped endpoints: got (%d -> %d), want (20 -> 10)", dirRel.From, dirRel.To)
	}
	// 7. Kills graph.go:279 (&& -> || on kind != "" && e.Kind != kind in FindBetween).
	if matches := g.FindBetween(20, 10, ""); len(matches) != 1 {
		t.Fatalf("FindBetween(20, 10, \"\") len = %d, want 1", len(matches))
	}
	// 8. Kills graph.go:349 (!= -> == on e.Symmetric && e.From != e.To in unindexEdge).
	symRel := g.Add(Relation{Kind: "friend", From: 1, To: 2, Symmetric: true})
	if len(g.Outgoing(2, "")) != 1 {
		t.Fatalf("expected symmetric outgoing on entity 2")
	}
	g.Remove(symRel.ID)
	if len(g.Outgoing(2, "")) != 0 || len(g.Incoming(1, "")) != 0 {
		t.Fatalf("removing symmetric relation left stale reverse indexes on entity 2/1")
	}

	// 9. Kills ledger.go:327 (<= -> < on toScaled <= 0 in QuoteSwapFX).
	// Set toFX tiny enough that math.Round(toFX * fxRateScale) == 0 so clamping toScaled to 1 is observable.
	l := NewResourceLedger([]ResourceDef{{ID: "USD"}, {ID: "TINY"}}, 1, 2, 3)
	l.FXRates["TINY"] = 1e-10
	l.FXRates["USD"] = 1.0
	netOut, _, err := l.QuoteSwapFX("USD", "TINY", 10_000_000, 0)
	if err != nil {
		t.Fatalf("QuoteSwapFX error: %v", err)
	}
	if netOut <= 0 {
		t.Fatalf("QuoteSwapFX with tiny toFX clamped toScaled=1 expected netOut > 0, got %d", netOut)
	}

	// 10. Kills modifiers.go:85 & 293 (== -> != on ms.minExpiry == 0 in Add and RebuildIndexes).
	const testStat StatID = "modern:stat:stress"
	ms := NewModifierStack()
	if err := ms.Add(Modifier{ID: "m1", EntityID: 1, Stat: testStat, Value: 5, ExpiresAt: 10}); err != nil {
		t.Fatalf("ModifierStack.Add: %v", err)
	}
	ms.Expire(10)
	if len(ms.Items) != 0 {
		t.Fatalf("ModifierStack.Expire(10) after Add failed to remove modifier (len=%d)", len(ms.Items))
	}
	if err := ms.Add(Modifier{ID: "m2", EntityID: 1, Stat: testStat, Value: 5, ExpiresAt: 12}); err != nil {
		t.Fatalf("ModifierStack.Add m2: %v", err)
	}
	ms.RebuildIndexes()
	ms.Expire(12)
	if len(ms.Items) != 0 {
		t.Fatalf("ModifierStack.Expire(12) after RebuildIndexes failed to remove modifier (len=%d)", len(ms.Items))
	}

	// 11. Kills rng.go:66 (|| -> && on g.pcg == nil || g.r == nil in ensureInit).
	baseRNG := NewRNG(7, 11)
	partialRNG := &RNG{pcg: baseRNG.pcg} // r is nil, pcg is non-nil
	_ = partialRNG.Uint64()

	// 12. Kills semver.go:39 (|| -> && on part == "" || !isASCIIDigits(part)).
	if _, err := ParseSemVer("1..0"); err == nil || !strings.Contains(err.Error(), "non-numeric segment") {
		t.Fatalf("ParseSemVer(\"1..0\") err = %v, want error containing 'non-numeric segment'", err)
	}

	// 13. Kills snapshot.go:189 (|| -> && on FormatVersion < Min || FormatVersion > Max).
	badVerJSON := []byte(`{"format_version":999,"checksum":"abc"}`)
	if _, _, err := DecodeSnapshot(badVerJSON, NewComponentRegistry()); !errors.Is(err, ErrUnsupportedSnapshotVersion) {
		t.Fatalf("DecodeSnapshot(format_version=999) err = %v, want ErrUnsupportedSnapshotVersion", err)
	}

	// 14. Kills snapshot.go:189 lower-bound check (FormatVersion < MinSupportedSnapshotFormatVersion).
	lowVerJSON := []byte(`{"format_version":1,"checksum":"abc"}`)
	if _, _, err := DecodeSnapshot(lowVerJSON, NewComponentRegistry()); !errors.Is(err, ErrUnsupportedSnapshotVersion) {
		t.Fatalf("DecodeSnapshot(format_version=1) err = %v, want ErrUnsupportedSnapshotVersion", err)
	}

	// 15. Kills types.go:216 (|| -> && on IsZeroDecimalCurrency(r) || isZeroDecimalSymbol(symbol)).
	if got := FormatMoneyForCurrency(12345, ResourceID("jpy"), "JPY "); got != "JPY 123" {
		t.Fatalf("FormatMoneyForCurrency(jpy, 'JPY ') = %q, want %q", got, "JPY 123")
	}
}
