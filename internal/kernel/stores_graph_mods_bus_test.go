package kernel_test

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"testing"

	"birthseed/internal/kernel"
)

type sampleCompV2 struct {
	Score int64  `json:"score"`
	Label string `json:"label"`
}

func TestEntityStoreAndComponentCodecUpcast(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	upcast := func(fromVer int, raw json.RawMessage) (int, json.RawMessage, error) {
		if fromVer != 1 {
			return fromVer, nil, errors.New("unexpected version")
		}
		var v1 struct {
			Score int64 `json:"score"`
		}
		if err := json.Unmarshal(raw, &v1); err != nil {
			return 1, nil, err
		}
		next, err := json.Marshal(sampleCompV2{Score: v1.Score * 10, Label: "migrated"})
		return 2, next, err
	}
	if err := kernel.RegisterComponent[sampleCompV2](reg, "test:comp", 2, upcast); err != nil {
		t.Fatalf("register component: %v", err)
	}
	if err := kernel.RegisterComponent[sampleCompV2](reg, "test:comp", 2, nil); err == nil {
		t.Fatal("expected error on duplicate registration")
	}
	if err := kernel.RegisterComponent[sampleCompV2](reg, "", 1, nil); err == nil {
		t.Fatal("expected error on empty component id")
	}

	store := kernel.NewEntityStore()
	e2 := store.Add(kernel.Entity{ID: 10, Kind: kernel.KindPerson, DefID: "p", NameRef: kernel.NewTextRef("p.10", nil), Alive: true})
	e1 := store.Add(kernel.Entity{ID: 2, Kind: kernel.KindPerson, DefID: "p", NameRef: kernel.NewTextRef("p.2", nil), Alive: true})
	_ = store.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "city:ber", NameRef: kernel.NewTextRef("city.ber", nil), Alive: true})

	if !slices.Equal(store.ByKind(kernel.KindPerson), []kernel.EntityID{2, 10}) {
		t.Fatalf("expected sorted ByKind [2 10], got %v", store.ByKind(kernel.KindPerson))
	}
	if !slices.Equal(store.ByDef("p"), []kernel.EntityID{2, 10}) {
		t.Fatalf("expected sorted ByDef [2 10], got %v", store.ByDef("p"))
	}

	// Simulate an older v1 component envelope and verify transparent upcasting.
	e1.Components = map[string]kernel.ComponentEnvelope{
		"test:comp": {SchemaVersion: 1, Payload: json.RawMessage(`{"score":7}`)},
	}
	got, ok, err := kernel.GetComponent[sampleCompV2](e1, reg, "test:comp")
	if err != nil || !ok || got.Score != 70 || got.Label != "migrated" {
		t.Fatalf("upcast failed: got=%+v ok=%v err=%v", got, ok, err)
	}

	// SetComponent writes latest schema version.
	if err := kernel.SetComponent(e2, reg, "test:comp", sampleCompV2{Score: 99, Label: "v2"}); err != nil {
		t.Fatalf("set component: %v", err)
	}
	got2, ok, err := kernel.GetComponent[sampleCompV2](e2, reg, "test:comp")
	if err != nil || !ok || got2.Score != 99 {
		t.Fatalf("get component v2 failed: %+v err=%v", got2, err)
	}

	store.Delete(10)
	if store.Get(10) != nil || !slices.Equal(store.ByKind(kernel.KindPerson), []kernel.EntityID{2}) {
		t.Fatalf("delete did not clean indexes: %v", store.ByKind(kernel.KindPerson))
	}
}

func TestRelationGraphCanonicalSymmetryMultigraphAndExpiry(t *testing.T) {
	t.Parallel()

	g := kernel.NewRelationGraph()
	// Symmetric edge added with reversed endpoints must canonicalize to (min, max).
	sym := g.Add(kernel.Relation{
		From: 20, To: 5, Kind: kernel.RelSpouse, Symmetric: true, Strength: 75,
		Tags: []string{"z", "a", "a"}, CreatedAt: 1,
	})
	if sym.From != 5 || sym.To != 20 {
		t.Fatalf("expected canonical endpoints (5,20), got (%d,%d)", sym.From, sym.To)
	}
	if !slices.Equal(sym.Tags, []string{"a", "z"}) {
		t.Fatalf("expected sorted deduped tags [a z], got %v", sym.Tags)
	}
	if sym.OtherEnd(5) != 20 || sym.OtherEnd(20) != 5 {
		t.Fatal("OtherEnd symmetry mismatch")
	}

	// Multigraph: two parallel edges of same kind between same entities.
	e1 := g.Add(kernel.Relation{From: 5, To: 20, Kind: kernel.RelOwes, Meta: map[string]float64{"p": 100}, ExpiresAt: 10})
	e2 := g.Add(kernel.Relation{From: 5, To: 20, Kind: kernel.RelOwes, Meta: map[string]float64{"p": 200}, ExpiresAt: 20})

	between := g.FindBetween(5, 20, kernel.RelOwes)
	if !slices.Equal(between, []kernel.RelationID{e1.ID, e2.ID}) {
		t.Fatalf("expected multigraph sorted IDs [%d %d], got %v", e1.ID, e2.ID, between)
	}
	if len(g.Outgoing(20, kernel.RelSpouse)) != 1 || len(g.Incoming(5, kernel.RelSpouse)) != 1 {
		t.Fatal("symmetric edge not indexed on both ends")
	}
	if len(g.ByKind(kernel.RelOwes)) != 2 {
		t.Fatalf("expected 2 owes edges, got %d", len(g.ByKind(kernel.RelOwes)))
	}

	g.Expire(10)
	if g.Get(e1.ID) != nil || g.Get(e2.ID) == nil {
		t.Fatal("expected only e1 to expire at tick 10")
	}

	g.Remove(sym.ID)
	if len(g.Outgoing(20, kernel.RelSpouse)) != 0 {
		t.Fatal("symmetric removal left stale outgoing index")
	}

	// v0.21.2 3-generation directed (RelGrandchild, RelNieceNephew) and symmetric (RelCousin, RelInLaw) kin edges.
	gc := g.Add(kernel.Relation{From: 1, To: 30, Kind: kernel.RelGrandchild, Symmetric: false, Strength: 70})
	nn := g.Add(kernel.Relation{From: 2, To: 31, Kind: kernel.RelNieceNephew, Symmetric: false, Strength: 60})
	cu := g.Add(kernel.Relation{From: 30, To: 10, Kind: kernel.RelCousin, Symmetric: true, Strength: 55})
	il := g.Add(kernel.Relation{From: 40, To: 12, Kind: kernel.RelInLaw, Symmetric: true, Strength: 50})
	if gc.Symmetric || nn.Symmetric || len(g.FindBetween(1, 30, kernel.RelGrandchild)) != 1 || len(g.FindBetween(30, 1, kernel.RelGrandchild)) != 0 {
		t.Fatal("directed RelGrandchild/RelNieceNephew asymmetry mismatch")
	}
	if cu.From != 10 || cu.To != 30 || il.From != 12 || il.To != 40 || len(g.FindBetween(30, 10, kernel.RelCousin)) != 1 || len(g.FindBetween(40, 12, kernel.RelInLaw)) != 1 {
		t.Fatal("symmetric RelCousin/RelInLaw indexing mismatch")
	}
}

func TestModifierStackHierarchicalZeroAllocAndSafeOverwrite(t *testing.T) {
	// Not parallel: testing.AllocsPerRun requires exclusive execution.

	ms := kernel.NewModifierStack()
	const stat kernel.StatID = "modern:stat:tax_rate"
	scopes := []kernel.EntityID{100, 10, 1, 0} // Entity -> City -> Country -> Global

	_ = ms.Add(kernel.Modifier{ID: "m1", EntityID: 1, Stat: stat, Op: kernel.ModAdd, Value: 0.05, Source: kernel.NewTextRef("country.surcharge", nil), ExpiresAt: 12})
	_ = ms.Add(kernel.Modifier{ID: "m2", EntityID: 100, Stat: stat, Op: kernel.ModMul, Value: -0.20, Source: kernel.NewTextRef("item.shield", nil), SourceTag: "item:9"})
	_ = ms.Add(kernel.Modifier{ID: "m3", EntityID: 0, Stat: stat, Op: kernel.ModFloor, Value: 0.10, Source: kernel.NewTextRef("global.min", nil)})
	_ = ms.Add(kernel.Modifier{ID: "m4", EntityID: 10, Stat: stat, Op: kernel.ModCeil, Value: 0.50, Source: kernel.NewTextRef("city.cap", nil)})

	// Base 0.20 + 0.05 = 0.25; * (1 - 0.20) = 0.20; within [0.10, 0.50] -> 0.20.
	got := ms.EvalValue(scopes, stat, 0.20, 0.0, 1.0, true)
	if math.Abs(got-0.20) > 1e-9 {
		t.Fatalf("expected 0.20, got %f", got)
	}
	inspected, breakdown := ms.InspectStat(scopes, stat, 0.20, 0.0, 1.0, true)
	if math.Abs(inspected-0.20) > 1e-9 || len(breakdown) != 4 {
		t.Fatalf("InspectStat mismatch: val=%f breakdown=%d", inspected, len(breakdown))
	}

	// Verify EvalValue performs 0 allocations on the hot path.
	allocs := testing.AllocsPerRun(100, func() {
		_ = ms.EvalValue(scopes, stat, 0.20, 0.0, 1.0, true)
	})
	if allocs != 0 {
		t.Fatalf("expected 0 allocs in ModifierStack.EvalValue, got %.1f", allocs)
	}

	// Overwriting m1 with a new entity and expiry must evict prior target/expiry buckets.
	_ = ms.Add(kernel.Modifier{ID: "m1", EntityID: 10, Stat: stat, Op: kernel.ModAdd, Value: 0.10, Source: kernel.NewTextRef("city.surcharge", nil), ExpiresAt: 24})
	ms.Expire(12) // must NOT remove overwritten m1 (now expires at 24)
	if _, ok := ms.Items["m1"]; !ok {
		t.Fatal("overwrite left stale expiry bucket that deleted m1 prematurely")
	}
	ms.RemoveBySourceTag("item:9")
	if _, ok := ms.Items["m2"]; ok {
		t.Fatal("RemoveBySourceTag failed to delete m2")
	}
	ms.Expire(24)
	if _, ok := ms.Items["m1"]; ok {
		t.Fatal("Expire(24) failed to evict m1")
	}
}

func TestContractStorePriorityOrderingAndEventBusCycleGuard(t *testing.T) {
	t.Parallel()

	cs := kernel.NewContractStore()
	cOutLow := cs.Add(kernel.Contract{Kind: "sub", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityDiscretionary, Payer: 1, Payee: 2, Resource: "usd", Amount: 5000, CreatedAt: 1, Active: true})
	cOutTaxLater := cs.Add(kernel.Contract{Kind: "tax", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityTax, Payer: 1, Payee: 3, Resource: "usd", Amount: 2000, CreatedAt: 5, Active: true})
	cOutTaxEarlier := cs.Add(kernel.Contract{Kind: "tax", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityTax, Payer: 1, Payee: 3, Resource: "usd", Amount: 1000, CreatedAt: 2, Active: true})
	cIn := cs.Add(kernel.Contract{Kind: "payroll", Direction: kernel.DirectionInflow, Priority: kernel.PriorityEssential, Payer: 4, Payee: 1, Resource: "usd", Amount: 9000, CreatedAt: 1, ExpiresAt: 10, Active: true})

	inflows := cs.ActiveInflows()
	if len(inflows) != 1 || inflows[0].ID != cIn.ID {
		t.Fatalf("unexpected inflows: %+v", inflows)
	}
	outflows := cs.ActiveOutflows()
	wantOut := []kernel.ContractID{cOutTaxEarlier.ID, cOutTaxLater.ID, cOutLow.ID}
	gotOut := []kernel.ContractID{outflows[0].ID, outflows[1].ID, outflows[2].ID}
	if !slices.Equal(gotOut, wantOut) {
		t.Fatalf("outflow priority order mismatch: got %v, want %v", gotOut, wantOut)
	}
	cs.Expire(10)
	if len(cs.ActiveInflows()) != 0 {
		t.Fatal("expected expired inflow to deactivate")
	}

	// EventBus BFS wave cycle guard.
	bus := kernel.NewEventBus()
	bus.SetLimits(4, 100)
	bus.Subscribe("ping", func(_ *kernel.TickContext, e kernel.Event) error {
		bus.Emit(kernel.Event{Type: "pong", Tick: e.Tick})
		return nil
	})
	bus.Subscribe("pong", func(_ *kernel.TickContext, e kernel.Event) error {
		bus.Emit(kernel.Event{Type: "ping", Tick: e.Tick})
		return nil
	})
	bus.Emit(kernel.Event{Type: "ping", Tick: 1})
	if err := bus.Drain(nil); !errors.Is(err, kernel.ErrEventCycleDetected) {
		t.Fatalf("expected ErrEventCycleDetected, got %v", err)
	}

	// EventBus flood guard.
	bus2 := kernel.NewEventBus()
	bus2.SetLimits(10, 5)
	bus2.Subscribe("fan", func(_ *kernel.TickContext, e kernel.Event) error {
		for i := 0; i < 6; i++ {
			bus2.Emit(kernel.Event{Type: "leaf", Tick: e.Tick})
		}
		return nil
	})
	bus2.Emit(kernel.Event{Type: "fan", Tick: 1})
	if err := bus2.Drain(nil); !errors.Is(err, kernel.ErrEventFloodDetected) {
		t.Fatalf("expected ErrEventFloodDetected, got %v", err)
	}
}
