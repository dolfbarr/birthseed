package kernel

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"strings"
	"testing"
)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, io.ErrUnexpectedEOF
}

type sampleComp struct {
	Level int `json:"level"`
}

func TestV450ClockAndCadenceEdgeCases(t *testing.T) {
	var zero Clock
	if zero.TicksPerYearInt() != 12 {
		t.Fatalf("zero.TicksPerYearInt() = %d, want 12", zero.TicksPerYearInt())
	}
	if zero.Year(12) != 1 || zero.SubUnit(13) != 2 {
		t.Fatalf("zero Year/SubUnit = (%d, %d)", zero.Year(12), zero.SubUnit(13))
	}

	tiny := Clock{Calendar: CalendarDef{StartYear: 100, TicksPerYear: 2, TicksPerQuarter: 0}}
	if tiny.TicksPerQuarterInt() != 1 {
		t.Fatalf("tiny.TicksPerQuarterInt() = %d, want 1", tiny.TicksPerQuarterInt())
	}
	zeroTPY := Clock{Calendar: CalendarDef{StartYear: 2026, TicksPerYear: 0, TicksPerQuarter: 3}}
	if zeroTPY.Quarter(3) != 2 {
		t.Fatalf("zeroTPY.Quarter(3) = %d, want 2", zeroTPY.Quarter(3))
	}
	if got := tiny.FormatLang(0, "en"); got != "0100 tick 1" {
		t.Fatalf("tiny.FormatLang(0) = %q, want '0100 tick 1'", got)
	}

	// ParseCadenceForCalendar with zero CalendarDef and invalid tokens.
	if cad, err := ParseCadenceForCalendar("quarter", CalendarDef{}); err != nil || cad != 3 {
		t.Fatalf("ParseCadenceForCalendar default quarter = (%d, %v)", cad, err)
	}
	if _, err := ParseCadenceForCalendar("0t", DefaultMonthlyCalendar()); err == nil {
		t.Fatal("0t cadence must error")
	}
	if _, err := ParseCadenceForCalendar("abct", DefaultMonthlyCalendar()); err == nil {
		t.Fatal("abct cadence must error")
	}

	// MulDiv exact MinInt64 negative boundary.
	got, err := MulDiv(Amount(math.MinInt64), 1, 1)
	if err != nil || got != Amount(math.MinInt64) {
		t.Fatalf("MulDiv(MinInt64, 1, 1) = (%d, %v)", got, err)
	}
}

func TestV450ContractStoreEdgeCases(t *testing.T) {
	cs := NewContractStore()
	// Add inactive contract and replace an existing contract.
	c1 := cs.Add(Contract{ID: 1, Direction: DirectionOutflow, Payer: 10, Payee: 20, Resource: "usd", Amount: 500, Priority: 2, CreatedAt: 1, ExpiresAt: 5, Active: true})
	cs.Add(Contract{ID: c1.ID, Direction: DirectionOutflow, Payer: 10, Payee: 20, Resource: "usd", Amount: 600, Priority: 2, CreatedAt: 1, ExpiresAt: 5, Active: true})
	cs.Add(Contract{ID: 2, Direction: DirectionOutflow, Payer: 10, Payee: 20, Resource: "usd", Amount: 100, Priority: 1, CreatedAt: 2, ExpiresAt: 10, Active: true})
	cs.Add(Contract{ID: 3, Direction: DirectionInflow, Payer: 20, Payee: 10, Resource: "usd", Amount: 300, Priority: 1, CreatedAt: 1, Active: true})
	cs.Add(Contract{ID: 4, Direction: DirectionInflow, Payer: 20, Payee: 10, Resource: "usd", Amount: 400, Priority: 1, CreatedAt: 2, Active: true})
	cs.Add(Contract{ID: 5, Direction: DirectionInflow, Payer: 20, Payee: 10, Resource: "usd", Amount: 50, Active: false})

	// Expire before minExpiry -> no-op; expire at tick 5 -> deactivates c1 and updates minExpiry to 10.
	cs.Expire(4)
	if !cs.Get(1).Active || cs.minExpiry != 5 {
		t.Fatalf("premature Expire(4) altered contract 1: active=%v minExpiry=%d", cs.Get(1).Active, cs.minExpiry)
	}
	cs.Expire(5)
	if cs.Get(1).Active || !cs.Get(2).Active || cs.minExpiry != 10 {
		t.Fatalf("Expire(5) mismatch: c1=%v c2=%v minExpiry=%d", cs.Get(1).Active, cs.Get(2).Active, cs.minExpiry)
	}

	// Removing one of two inflows for payee 10 preserves the remaining entry in inflowsByPayee.
	cs.Remove(3)
	if len(cs.InflowsForPayee(10)) != 1 || cs.InflowsForPayee(10)[0].ID != 4 {
		t.Fatalf("InflowsForPayee(10) after removing 3 = %+v", cs.InflowsForPayee(10))
	}

	// Internal helper edge cases: missing item compare, duplicate insert, missing remove, nil map init.
	if cs.compareOutflowIDs(999, 2) <= 0 {
		t.Fatal("compareOutflowIDs missing key should compare by ID")
	}
	if len(cs.insertSortedOutflow([]ContractID{2}, 2)) != 1 {
		t.Fatal("insertSortedOutflow duplicate should not grow slice")
	}
	if len(cs.removeSortedOutflow([]ContractID{2}, 999)) != 1 {
		t.Fatal("removeSortedOutflow missing should leave slice intact")
	}
	if len(insertSortedContractID([]ContractID{2}, 2)) != 1 {
		t.Fatal("insertSortedContractID duplicate should not grow slice")
	}
	if len(removeSortedContractID([]ContractID{2}, 999)) != 1 {
		t.Fatal("removeSortedContractID missing should leave slice intact")
	}

	bare := &ContractStore{Items: make(map[ContractID]*Contract), NextID: 1}
	bare.Add(Contract{Direction: DirectionInflow, Payee: 1, Active: true})
	bare.Add(Contract{Direction: DirectionOutflow, Payer: 1, Active: true})
	if len(bare.InflowsForPayee(1)) != 1 || len(bare.OutflowsForPayer(1)) != 1 {
		t.Fatal("indexContract must lazily initialize payee/payer maps")
	}

	// RescaleCurrency invalid factor.
	if err := cs.RescaleCurrency("usd", 0); !errors.Is(err, ErrDivisionByZero) {
		t.Fatalf("RescaleCurrency(0) = %v, want ErrDivisionByZero", err)
	}

	// RebuildIndexes tie-breaking and MarshalJSON with stale allIDs + UnmarshalJSON error.
	cs.Add(Contract{ID: 6, Direction: DirectionOutflow, Payer: 10, Resource: "usd", Amount: 200, Priority: 1, CreatedAt: 1, Active: true})
	cs.Add(Contract{ID: 7, Direction: DirectionOutflow, Payer: 10, Resource: "usd", Amount: 200, Priority: 1, CreatedAt: 1, Active: true})
	cs.allIDs = nil
	raw, err := json.Marshal(cs)
	if err != nil {
		t.Fatalf("MarshalJSON stale allIDs: %v", err)
	}
	var decoded ContractStore
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("UnmarshalJSON valid: %v", err)
	}
	if err := json.Unmarshal([]byte("{bad"), &decoded); err == nil {
		t.Fatal("UnmarshalJSON invalid JSON must error")
	}
}

func TestV450EntityGraphModifierAndRNGEdgeCases(t *testing.T) {
	reg := NewComponentRegistry()
	if err := RegisterComponent[sampleComp](reg, "sample", 2, nil); err != nil {
		t.Fatalf("RegisterComponent: %v", err)
	}

	es := NewEntityStore()
	e := es.Add(Entity{Kind: KindPerson, DefID: "p1"})

	// SetComponent type mismatch & overwrite non-pointer cache entry.
	if err := SetComponent[int](e, reg, "sample", 1); err == nil {
		t.Fatal("SetComponent type mismatch must fail")
	}
	e.compCache = append(e.compCache, cachedComponent{id: "sample", schemaVersion: 1, value: sampleComp{Level: 3}, dirty: false})
	// BorrowComponent handles value-typed cache entries.
	gotVal, ok, err := BorrowComponent[sampleComp](e, reg, "sample")
	if err != nil || !ok || gotVal.Level != 3 {
		t.Fatalf("BorrowComponent value-typed = (%+v, %v, %v)", gotVal, ok, err)
	}
	// Overwrite non-pointer cache entry via SetComponent.
	if err := SetComponent(e, reg, "sample", sampleComp{Level: 5}); err != nil {
		t.Fatalf("SetComponent overwrite non-ptr: %v", err)
	}
	// Add a clean component alongside dirty component and flush.
	e.compCache = append(e.compCache, cachedComponent{id: "clean_other", schemaVersion: 1, value: &sampleComp{Level: 1}, dirty: false})
	if err := e.FlushComponents(); err != nil {
		t.Fatalf("FlushComponents: %v", err)
	}

	// FlushAndValidate with version mismatch triggering ValidateEnvelope error and success.
	e2 := es.Add(Entity{Kind: KindPerson})
	e2.compCache = append(e2.compCache, cachedComponent{id: "sample", schemaVersion: 1, value: &sampleComp{Level: -1}, dirty: true})
	e2.compDirty = true
	if err := e2.FlushAndValidate(reg); err == nil {
		t.Fatal("FlushAndValidate invalid component must error")
	}

	// BorrowComponent with corrupt payload / validation error.
	e3 := &Entity{
		ID: 99,
		Components: map[string]ComponentEnvelope{
			"sample":  {SchemaVersion: 2, Payload: json.RawMessage(`{"level":"not_an_int"}`)},
			"badjson": {SchemaVersion: 1, Payload: json.RawMessage(`{invalid`)},
		},
	}
	if _, _, err := BorrowComponent[sampleComp](e3, reg, "sample"); err == nil {
		t.Fatal("BorrowComponent validation error expected")
	}
	if _, _, err := BorrowComponent[sampleComp](e3, nil, "badjson"); err == nil {
		t.Fatal("BorrowComponent unmarshal error expected")
	}

	// EntityStore MarshalJSON stale allIDs + unmarshalable component error + UnmarshalJSON bad JSON / nil item.
	esBad := NewEntityStore()
	eb := esBad.Add(Entity{Kind: KindPerson})
	eb.compCache = append(eb.compCache, cachedComponent{id: "bad", schemaVersion: 1, value: make(chan int), dirty: true})
	eb.compDirty = true
	esBad.allIDs = nil
	if _, err := json.Marshal(esBad); err == nil {
		t.Fatal("EntityStore MarshalJSON with unmarshalable component must fail")
	}
	var esDec EntityStore
	if err := json.Unmarshal([]byte(`{"next_id":2,"entities":[null,{"id":1,"kind":"person"}]}`), &esDec); err != nil {
		t.Fatalf("EntityStore UnmarshalJSON with null item: %v", err)
	}
	if err := json.Unmarshal([]byte(`{bad`), &esDec); err == nil {
		t.Fatal("EntityStore UnmarshalJSON invalid JSON must error")
	}
	if len(insertSortedEntityID([]EntityID{1}, 1)) != 1 || len(removeSortedEntityID([]EntityID{1}, 9)) != 1 {
		t.Fatal("sorted entity ID helper edge cases failed")
	}

	// RelationGraph edge cases.
	g := NewRelationGraph()
	g.Add(Relation{From: 1, To: 2, Kind: "friend", ExpiresAt: 10})
	g.Add(Relation{From: 1, To: 3, Kind: "coworker", ExpiresAt: 20})
	g.Expire(5) // early return (< minExpiry)
	if len(g.Edges) != 2 {
		t.Fatalf("premature Graph.Expire removed edges: %d", len(g.Edges))
	}
	seen := 0
	g.ForEachOutgoing(999, "", func(*Relation) bool { seen++; return true })
	g.ForEachOutgoing(1, "", func(*Relation) bool { seen++; return false })
	if seen != 1 {
		t.Fatalf("ForEachOutgoing early stop seen = %d, want 1", seen)
	}
	if g.HasOutgoingKind(999, "friend") || !g.HasOutgoingKind(1, "") || g.HasOutgoingKind(1, "missing") {
		t.Fatal("HasOutgoingKind edge cases failed")
	}
	if len(g.Incoming(999, "")) != 0 {
		t.Fatal("Incoming missing entity should be empty")
	}
	if len(g.FindBetween(1, 2, "other")) != 0 {
		t.Fatal("FindBetween wrong kind should be empty")
	}
	g.allIDs = nil
	rawG, err := json.Marshal(g)
	if err != nil {
		t.Fatalf("Graph MarshalJSON stale allIDs: %v", err)
	}
	var gDec RelationGraph
	if err := json.Unmarshal(rawG, &gDec); err != nil {
		t.Fatalf("Graph UnmarshalJSON: %v", err)
	}
	if err := json.Unmarshal([]byte(`{"next_id":2,"edges":[null]}`), &gDec); err != nil {
		t.Fatalf("Graph UnmarshalJSON null edge: %v", err)
	}
	if err := json.Unmarshal([]byte(`{bad`), &gDec); err == nil {
		t.Fatal("Graph UnmarshalJSON invalid JSON must fail")
	}
	if len(insertSortedRelID([]RelationID{1}, 1)) != 1 {
		t.Fatal("insertSortedRelID duplicate should not grow slice")
	}

	// ModifierStack edge cases.
	ms := NewModifierStack()
	if err := ms.Add(Modifier{ID: "m1", EntityID: 1, Stat: "health", Op: ModAdd, Value: 1, ExpiresAt: 10}); err != nil {
		t.Fatalf("ModifierStack.Add: %v", err)
	}
	ms.Expire(5) // early return
	if len(ms.Items) != 1 {
		t.Fatal("premature ModifierStack.Expire removed modifier")
	}
	if err := json.Unmarshal([]byte(`{bad`), ms); err == nil {
		t.Fatal("ModifierStack UnmarshalJSON invalid JSON must fail")
	}
	if len(insertSortedString([]string{"a"}, "a")) != 1 {
		t.Fatal("insertSortedString duplicate should not grow slice")
	}

	// RNG edge cases: nil dst, >40 byte domainTag heap path, invalid binary/JSON.
	SplitRNGInto(nil, 1, "tag", 1, 1)
	var r1, r2 RNG
	longTag := strings.Repeat("domain_tag_segment_", 4)
	SplitRNGInto(&r1, 42, longTag, 7, 9)
	SplitRNGInto(&r2, 42, longTag, 7, 9)
	if r1.Uint64() != r2.Uint64() {
		t.Fatal("SplitRNGInto long tag not deterministic")
	}
	if err := r1.UnmarshalBinary([]byte("short")); err == nil {
		t.Fatal("RNG.UnmarshalBinary short data must fail")
	}
	if err := r1.UnmarshalJSON([]byte(`"not-valid-base64!!!"`)); err == nil {
		t.Fatal("RNG.UnmarshalJSON invalid base64 must fail")
	}
}

func TestV450LedgerOverflowFXRedenomAndConservationEdgeCases(t *testing.T) {
	// SetReserveCurrency on nil receiver.
	var nilLedger *ResourceLedger
	nilLedger.SetReserveCurrency("eur")

	defs := []ResourceDef{
		{ID: "usd", BaseFX: 1.0},
		{ID: "eur", BaseFX: 0.9},
		{ID: "gbp", BaseFX: 0.8},
		{ID: "jpy", BaseFX: 150.0},
		{ID: "tiny", BaseFX: 1e-12},
	}
	l := NewResourceLedger(defs, 100, 101, 102)
	l.MaxRecent = 3

	// Mint / Burn / Transfer overflow paths.
	if err := l.Mint(1, 1, "usd", math.MaxInt64, "m"); err != nil {
		t.Fatalf("Mint MaxInt64: %v", err)
	}
	if err := l.Mint(1, 1, "usd", 1, "m"); err == nil {
		t.Fatal("Mint balance overflow expected")
	}
	l.Accounts[1]["usd"] = 0
	if err := l.Mint(1, 1, "usd", 1, "m"); err == nil {
		t.Fatal("Mint TotalMinted overflow expected")
	}
	l.TotalMinted["usd"] = 1000
	l.Accounts[1]["usd"] = math.MinInt64
	if err := l.Burn(1, 1, "usd", 1, "b", true); err == nil {
		t.Fatal("Burn balance underflow expected")
	}
	l.Accounts[1]["usd"] = 100
	l.TotalBurned["usd"] = math.MaxInt64
	if err := l.Burn(1, 1, "usd", 1, "b", false); err == nil {
		t.Fatal("Burn TotalBurned overflow expected")
	}
	l.TotalBurned["usd"] = 0
	l.Accounts[1]["usd"] = math.MinInt64
	if err := l.Transfer(1, 1, 2, "usd", 1, "t", true); err == nil {
		t.Fatal("Transfer debit underflow expected")
	}
	l.Accounts[1]["usd"] = 100
	l.Accounts[2] = map[ResourceID]Amount{"usd": math.MaxInt64}
	if err := l.Transfer(1, 1, 2, "usd", 1, "t", false); err == nil {
		t.Fatal("Transfer credit overflow expected")
	}

	// ConvertToReserve with tiny FX (scaledFX clamped to 1).
	if v, err := l.ConvertToReserve("tiny", 10); err != nil || v <= 0 {
		t.Fatalf("ConvertToReserve tiny FX = (%d, %v)", v, err)
	}

	// mulDivRoundHalfUp edge cases.
	if _, err := mulDivRoundHalfUp(10, 1, 0); !errors.Is(err, ErrDivisionByZero) {
		t.Fatalf("mulDivRoundHalfUp div0 = %v", err)
	}
	if got, err := mulDivRoundHalfUp(5, 1, -2); err != nil || got != -3 {
		t.Fatalf("mulDivRoundHalfUp(5, 1, -2) = (%d, %v), want -3", got, err)
	}
	if _, err := mulDivRoundHalfUp(math.MaxInt64, 4, 2); !errors.Is(err, ErrAmountOverflow) {
		t.Fatalf("mulDivRoundHalfUp overflow = %v", err)
	}
	if _, err := mulDivRoundHalfUp(math.MaxInt64, math.MaxInt64, 1); !errors.Is(err, ErrAmountOverflow) {
		t.Fatalf("mulDivRoundHalfUp hi>=ud overflow = %v", err)
	}
	if got, err := mulDivRoundHalfUp(Amount(math.MinInt64), 1, 1); err != nil || got != Amount(math.MinInt64) {
		t.Fatalf("mulDivRoundHalfUp MinInt64 = (%d, %v)", got, err)
	}

	// QuoteSwapFX & SwapFX edge cases.
	if _, _, err := l.QuoteSwapFX("usd", "unknown", 100, 0); !errors.Is(err, ErrUnknownResource) {
		t.Fatalf("QuoteSwapFX unknown toCcy = %v", err)
	}
	// Tiny FX rates clamp fromScaled/toScaled to 1, and huge volume caps slippage at 2000 bps.
	if out, spread, err := l.QuoteSwapFX("tiny", "tiny", 100, 10); err != nil || out != 100 || spread != 0 {
		t.Fatalf("QuoteSwapFX same ccy = (%d, %d, %v)", out, spread, err)
	}
	if _, _, err := l.QuoteSwapFX("usd", "tiny", 10_000, 10); err != nil {
		t.Fatalf("QuoteSwapFX slippage cap: %v", err)
	}

	l2 := NewResourceLedger(defs, 0, 0, 0)
	if out, err := l2.SwapFX(1, 1, "usd", "usd", 100, 0); err != nil || out != 100 {
		t.Fatalf("SwapFX noop = (%d, %v)", out, err)
	}
	if _, err := l2.SwapFX(1, 1, "usd", "eur", 100, 0); err == nil {
		t.Fatal("SwapFX without clearing entities must error")
	}
	l2.FXPoolID, l2.FXSpreadRevID = 100, 101
	if _, err := l2.SwapFX(1, 1, "usd", "eur", 100, 0); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("SwapFX insufficient funds = %v", err)
	}
	// recordFXFlow creating new FXFlowState when absent.
	delete(l2.FXFlows, "eur")
	l2.recordFXFlow("eur", 50, 50)
	if l2.FXFlows["eur"] == nil || l2.FXFlows["eur"].TickVolumeUSD != 50 {
		t.Fatalf("recordFXFlow lazy init failed: %+v", l2.FXFlows["eur"])
	}

	// PayWithAutoFX edge cases.
	if err := l2.PayWithAutoFX(1, 1, 2, "usd", "eur", -5, 0, "c"); !errors.Is(err, ErrNegativeAmount) {
		t.Fatalf("PayWithAutoFX negative = %v", err)
	}
	if err := l2.PayWithAutoFX(1, 1, 1, "usd", "eur", 100, 0, "c"); err != nil {
		t.Fatalf("PayWithAutoFX self-transfer = %v", err)
	}
	if err := l2.PayWithAutoFX(1, 55, 2, "usd", "eur", 100, 0, "c"); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("PayWithAutoFX empty account = %v", err)
	}
	l2.Accounts[55] = map[ResourceID]Amount{"usd": 10}
	if err := l2.PayWithAutoFX(1, 55, 2, "usd", "eur", 100, 0, "c"); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("PayWithAutoFX single-currency insufficient = %v", err)
	}
	// orderedCurrencies with unknown actor and multiple extra currencies.
	if ord := l2.orderedCurrencies(999, "usd", "eur"); len(ord) != 1 || ord[0] != "eur" {
		t.Fatalf("orderedCurrencies unknown actor = %v", ord)
	}
	l2.Accounts[56] = map[ResourceID]Amount{"jpy": 100, "gbp": 100, "eur": 100}
	ord := l2.orderedCurrencies(56, "usd", "eur")
	if len(ord) != 3 || ord[0] != "eur" || ord[1] != "gbp" || ord[2] != "jpy" {
		t.Fatalf("orderedCurrencies sorted rest = %v", ord)
	}

	// Redenominate error paths.
	if err := l2.Redenominate("usd", 1); err == nil {
		t.Fatal("Redenominate factor <= 1 must error")
	}
	if err := l2.Redenominate("usd", 10); err == nil {
		t.Fatal("Redenominate without RedenomRoundID must error")
	}

	// VerifyConservation canonical fallback & violation paths.
	lc := NewResourceLedger(defs, 100, 101, 102)
	lc.TotalBurned["eur"] = 50
	if err := lc.VerifyConservation(); err == nil {
		t.Fatal("VerifyConservation burned-only mismatch must error")
	}
	lc.TotalBurned["eur"] = 0
	lc.Accounts[1] = map[ResourceID]Amount{"gbp": 42}
	if err := lc.VerifyConservation(); err == nil {
		t.Fatal("VerifyConservation unminted balance mismatch must error")
	}
	lc.Accounts[1]["gbp"] = 0
	lc.Accounts[1]["usd"] = math.MaxInt64
	lc.Accounts[2] = map[ResourceID]Amount{"usd": 10}
	if err := lc.VerifyConservation(); err == nil {
		t.Fatal("VerifyConservation sum overflow must error")
	}
	lc.Accounts[2]["usd"] = 0
	lc.Accounts[1]["usd"] = 0
	lc.TotalMinted["usd"] = math.MaxInt64
	lc.TotalBurned["usd"] = -5
	if err := lc.VerifyConservation(); err == nil {
		t.Fatal("verifyConservationCanonical SafeSub overflow must error")
	}

	// RecentEntries wrapped ring buffer + appendRecent shrinking when len > MaxRecent.
	lr := NewResourceLedger(defs, 100, 101, 102)
	lr.MaxRecent = 3
	for i := 1; i <= 5; i++ {
		_ = lr.Mint(Tick(i), 1, "usd", Amount(i), "m")
	}
	rec := lr.RecentEntries()
	if len(rec) != 3 || rec[0].Tick != 3 || rec[2].Tick != 5 {
		t.Fatalf("RecentEntries wrapped order = %+v", rec)
	}
	lr.MaxRecent = 2
	_ = lr.Mint(6, 1, "usd", 6, "m")
	rec = lr.RecentEntries()
	if len(rec) != 2 || rec[0].Tick != 5 || rec[1].Tick != 6 {
		t.Fatalf("appendRecent shrink order = %+v", rec)
	}

	// MarshalJSON omitting default ReserveCurrency and UnmarshalJSON null maps + bad JSON.
	lr.ReserveCurrency = ReserveCurrency
	raw, err := json.Marshal(lr)
	if err != nil {
		t.Fatalf("MarshalJSON ledger: %v", err)
	}
	if bytes.Contains(raw, []byte(`"reserve_currency"`)) {
		t.Fatalf("default reserve_currency should be omitted: %s", string(raw))
	}
	var dec ResourceLedger
	if err := json.Unmarshal([]byte(`{"accounts":[{"entity_id":1,"balances":null}]}`), &dec); err != nil {
		t.Fatalf("UnmarshalJSON null maps: %v", err)
	}
	if dec.Defs == nil || dec.TotalMinted == nil || dec.TotalBurned == nil || dec.FXRates == nil || dec.FXFlows == nil || dec.Accounts[1] == nil {
		t.Fatal("UnmarshalJSON must initialize all nil maps")
	}
	if err := json.Unmarshal([]byte(`{bad`), &dec); err == nil {
		t.Fatal("UnmarshalJSON invalid JSON must error")
	}
}

func TestV450SnapshotAndWorldStateEdgeCases(t *testing.T) {
	// EncodeSnapshot nil state.
	if _, err := EncodeSnapshot(nil, SnapshotMeta{}, nil); err == nil {
		t.Fatal("EncodeSnapshot(nil) must error")
	}

	// DecodeSnapshotReader error paths.
	if _, _, err := DecodeSnapshotReader(nil, nil, nil); err == nil {
		t.Fatal("DecodeSnapshotReader(nil) must error")
	}
	if _, _, err := DecodeSnapshotReader(failingReader{}, nil, nil); err == nil {
		t.Fatal("DecodeSnapshotReader read error expected")
	}
	oversized := bytes.NewReader(make([]byte, MaxSnapshotBytes+1))
	if _, _, err := DecodeSnapshotReader(oversized, nil, nil); !errors.Is(err, ErrSnapshotTooLarge) {
		t.Fatalf("DecodeSnapshotReader oversized = %v, want ErrSnapshotTooLarge", err)
	}

	// Encode valid snapshot then test DecodeSnapshotWithUpcasters failure paths.
	reg := NewComponentRegistry()
	if err := RegisterComponent[sampleComp](reg, "sample", 1, nil); err != nil {
		t.Fatalf("RegisterComponent: %v", err)
	}

	ws := NewWorldState(42, DefaultMonthlyCalendar(), []ResourceDef{{ID: "usd", BaseFX: 1.0}}, 100, 101, 102)
	e := ws.Entities.Add(Entity{Kind: KindPerson})
	if err := SetComponent(e, reg, "sample", sampleComp{Level: 1}); err != nil {
		t.Fatalf("SetComponent: %v", err)
	}
	// Mark cached schema version mismatched (0) so FlushAndValidate calls ValidateEnvelope and errors.
	e.compCache[0].schemaVersion = 0
	if _, err := EncodeSnapshot(ws, SnapshotMeta{SimVersion: "test"}, reg); err == nil {
		t.Fatal("EncodeSnapshot with invalid entity component must error")
	}

	// Encode a valid snapshot, then corrupt state payload / PRNG payload with recomputed checksum.
	if err := SetComponent(e, reg, "sample", sampleComp{Level: 1}); err != nil {
		t.Fatalf("SetComponent valid: %v", err)
	}
	snapBytes, err := EncodeSnapshot(ws, SnapshotMeta{SimVersion: "test"}, reg)
	if err != nil {
		t.Fatalf("EncodeSnapshot valid: %v", err)
	}
	var env SnapshotEnvelope
	if err := json.Unmarshal(snapBytes, &env); err != nil {
		t.Fatalf("unmarshal envelope: %v", err)
	}
	badStateEnv := env
	badStateEnv.StatePayload = json.RawMessage(`"not_an_object"`)
	badStateEnv.Checksum = computeSnapshotChecksum(badStateEnv)
	rawBadState, _ := json.Marshal(badStateEnv)
	if _, _, err := DecodeSnapshot(rawBadState, reg); err == nil {
		t.Fatal("DecodeSnapshot bad state payload must error")
	}

	badPRNGEnv := env
	badPRNGEnv.PRNGState = json.RawMessage(`123`)
	badPRNGEnv.Checksum = computeSnapshotChecksum(badPRNGEnv)
	rawBadPRNG, _ := json.Marshal(badPRNGEnv)
	if _, _, err := DecodeSnapshot(rawBadPRNG, reg); err == nil {
		t.Fatal("DecodeSnapshot bad PRNG payload must error")
	}

	// DecodeSnapshot failing component validation on decode (version > supported).
	e.Components["sample"] = ComponentEnvelope{SchemaVersion: 9, Payload: json.RawMessage(`{"level":1}`)}
	e.compCache = nil
	e.compDirty = false
	badCompSnap, err := EncodeSnapshot(ws, SnapshotMeta{SimVersion: "test"}, nil)
	if err != nil {
		t.Fatalf("EncodeSnapshot without reg: %v", err)
	}
	if _, _, err := DecodeSnapshot(badCompSnap, reg); err == nil {
		t.Fatal("DecodeSnapshot with failing component validation must error")
	}

	// PruneArchivedPersonalChronicle when personalTotal <= keepPersonal.
	ws2 := NewWorldState(7, DefaultMonthlyCalendar(), []ResourceDef{{ID: "usd", BaseFX: 1.0}}, 100, 101, 102)
	ws2.Chronicle = []ChronicleEntry{
		{Tick: 1, Category: "world", Text: NewTextRef("modern.chron.election", nil)},
		{Tick: 2, Category: "world", Text: NewTextRef("modern.chron.policy_rate", nil)},
		{Tick: 3, ActorID: 1, Category: "life", Text: NewTextRef("modern.chron.born", nil)},
	}
	if dropped := ws2.PruneArchivedPersonalChronicle(2); dropped != 0 {
		t.Fatalf("PruneArchivedPersonalChronicle dropped = %d, want 0", dropped)
	}

	// RedenominateAll error paths and rescaling of Opportunities & PendingInterrupts.
	if err := ws2.RedenominateAll("usd", 1); err == nil {
		t.Fatal("RedenominateAll factor <= 1 must error")
	}
	ws2.Ledger.RedenomRoundID = 0
	if err := ws2.RedenominateAll("usd", 10); err == nil {
		t.Fatal("RedenominateAll missing RedenomRoundID must error")
	}
	ws2.Ledger.RedenomRoundID = 102
	ws2.Opportunities = []Opportunity{{ID: "o1", Resource: "usd", Price: 1000}}
	ws2.PendingInterrupts = []PendingInterrupt{{ID: "i1", Resource: "usd", Amount: 2500}}
	if err := ws2.RedenominateAll("usd", 10); err != nil {
		t.Fatalf("RedenominateAll valid: %v", err)
	}
	if ws2.Opportunities[0].Price != 100 || ws2.PendingInterrupts[0].Amount != 250 || ws2.CurrencyEpoch["usd"] != 1 || ws2.RedenomFactor["usd"] != 10 {
		t.Fatalf("RedenominateAll state mismatch: opp=%+v intr=%+v epoch=%d factor=%v",
			ws2.Opportunities[0], ws2.PendingInterrupts[0], ws2.CurrencyEpoch["usd"], ws2.RedenomFactor["usd"])
	}
}
