package kernel_test

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestSelectiveChronicleRetentionAndActorStamp(t *testing.T) {
	t.Parallel()

	ws := kernel.NewWorldState(
		42,
		kernel.CalendarDef{TicksPerYear: 12, StartYear: 2026},
		[]kernel.ResourceDef{{ID: "usd", Name: "US Dollar", Symbol: "$", Kind: "currency", BaseFX: 1.0}},
		9001, 9002, 9003,
	)
	ws.ActiveActorID = 77
	if ws.MaxWorldNews != 200 || ws.MaxChronicle != 0 {
		t.Fatalf("unexpected defaults: MaxWorldNews=%d MaxChronicle=%d", ws.MaxWorldNews, ws.MaxChronicle)
	}

	bus := kernel.NewEventBus()
	ctx := &kernel.TickContext{State: ws, Bus: bus}

	for i := range 50 {
		ctx.RecordChronicle("life", kernel.NewTextRef("personal.beat", map[string]kernel.ParamValue{
			"n": kernel.IntParam(int64(i)),
		}), nil)
	}
	for i := range 250 {
		cat := "macro"
		switch i % 3 {
		case 1:
			cat = "market"
		case 2:
			cat = "fx"
		}
		ctx.RecordWorldChronicle(cat, kernel.NewTextRef("world.beat", map[string]kernel.ParamValue{
			"n": kernel.IntParam(int64(i)),
		}), nil)
	}

	if !kernel.IsWorldNewsChronicle("macro") || !kernel.IsWorldNewsChronicle("world") || !kernel.IsWorldNewsChronicle("tech") {
		t.Fatal("expected global news categories to classify as world news")
	}
	if kernel.IsWorldNewsChronicle("life") || kernel.IsWorldNewsChronicle("career") || kernel.IsWorldNewsChronicle("autopilot") {
		t.Fatal("personal or autopilot category misclassified as world news")
	}

	personalCount := 0
	worldCount := 0
	firstWorldN := int64(-1)
	var prevSeq uint64
	for _, entry := range ws.Chronicle {
		if entry.Seq <= prevSeq {
			t.Fatalf("chronicle out of chronological seq order: prev=%d cur=%d", prevSeq, entry.Seq)
		}
		prevSeq = entry.Seq
		if kernel.IsWorldNewsEntry(entry) {
			if entry.ActorID != 0 || !entry.WorldNews {
				t.Fatalf("expected ActorID=0 & WorldNews=true stamped by RecordWorldChronicle, got %+v", entry)
			}
			worldCount++
			if firstWorldN == -1 {
				firstWorldN = entry.Text.Params["n"].Int
			}
		} else {
			if entry.ActorID != 77 {
				t.Fatalf("expected ActorID=77 stamped by RecordChronicle, got %d", entry.ActorID)
			}
			personalCount++
		}
	}

	if personalCount != 50 {
		t.Fatalf("expected all 50 personal entries preserved unbounded, got %d", personalCount)
	}
	if worldCount < 200 || worldCount > 216 {
		t.Fatalf("expected world news entries within hysteresis window [200..216], got %d", worldCount)
	}
	if firstWorldN < 34 || firstWorldN > 50 {
		t.Fatalf("expected oldest world news kept in [34..50], got n=%d", firstWorldN)
	}

	// Zero-value WorldState (MaxWorldNews==0 && MaxChronicle==0) still caps world news at 200 (compacting once > 200+slack=216) while retaining personal history.
	zeroWS := &kernel.WorldState{}
	for i := range 217 {
		zeroWS.AppendChronicle(kernel.ChronicleEntry{
			Tick:     kernel.Tick(i),
			Seq:      uint64(i + 1),
			Category: "world",
			Text:     kernel.NewTextRef("w", nil),
		})
	}
	zeroWS.AppendChronicle(kernel.ChronicleEntry{
		Tick:     300,
		Seq:      218,
		Category: "career",
		Text:     kernel.NewTextRef("p", nil),
	})
	if len(zeroWS.Chronicle) != 201 {
		t.Fatalf("expected 200 world + 1 personal on zero-value WorldState after hysteresis compaction, got %d", len(zeroWS.Chronicle))
	}
}
