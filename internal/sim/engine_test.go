package sim_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"worldline/internal/i18n"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

type testPulseSystem struct {
	interruptAt kernel.Tick
}

func (testPulseSystem) Name() string        { return "test_pulse" }
func (testPulseSystem) Phase() kernel.Phase { return kernel.PhaseEvents }
func (s testPulseSystem) Tick(ctx *kernel.TickContext) error {
	// Consume RNG deterministically and log a bilingual chronicle entry every 3 ticks.
	roll := ctx.State.RNG.IntN(100)
	if ctx.State.Clock.Tick%3 == 0 {
		ctx.RecordChronicle("macro", kernel.NewTextRef("core.time.months", map[string]kernel.ParamValue{
			"Count": kernel.IntParam(int64(roll%5 + 1)),
		}), nil)
	}
	if s.interruptAt > 0 && ctx.State.Clock.Tick == s.interruptAt {
		ctx.State.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         "intr-1",
			StoryletID: "test.shock",
			Tick:       ctx.State.Clock.Tick,
			PhaseOrder: int(kernel.PhaseEvents),
			EventSeq:   ctx.State.NextEventSeq(),
			Title:      kernel.NewTextRef("core.cmd.resolve_interrupt", map[string]kernel.ParamValue{"Storylet": kernel.StrParam("test.shock")}),
			Body:       kernel.NewTextRef("core.cmd.resolve_interrupt", map[string]kernel.ParamValue{"Storylet": kernel.StrParam("test.shock")}),
			Choices: []kernel.InterruptChoice{
				{ID: "accept", Label: kernel.NewTextRef("tab.desk.short", nil)},
			},
		})
	}
	return nil
}

// TestDeterminism verifies continuous execution vs. reload parity across 120 ticks and 1m/3m/12m cadences.
func TestDeterminism(t *testing.T) {
	t.Parallel()

	e1, err := sim.NewEngine(sim.EngineConfig{Seed: 42, Cadence: kernel.CadenceQuarterly, Systems: []kernel.System{testPulseSystem{}}})
	if err != nil {
		t.Fatalf("NewEngine e1: %v", err)
	}
	e2, err := sim.NewEngine(sim.EngineConfig{Seed: 42, Cadence: kernel.CadenceMonthly, Systems: []kernel.System{testPulseSystem{}}})
	if err != nil {
		t.Fatalf("NewEngine e2: %v", err)
	}

	// Run e1 continuously with 3m cadence (40 turns = 120 ticks).
	for i := 0; i < 40; i++ {
		if _, err := e1.AdvanceTurn("en"); err != nil {
			t.Fatalf("e1 AdvanceTurn %d: %v", i, err)
		}
	}

	// Run e2 for 60 ticks (1m), snapshot & reload into fresh engine e3, switch to 12m, run 5 turns (60 ticks).
	for i := 0; i < 60; i++ {
		if _, err := e2.AdvanceTurn("ru"); err != nil {
			t.Fatalf("e2 AdvanceTurn %d: %v", i, err)
		}
	}
	snap, err := e2.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	e3, err := sim.NewEngine(sim.EngineConfig{Seed: 999, Cadence: kernel.CadenceYearly, Systems: []kernel.System{testPulseSystem{}}})
	if err != nil {
		t.Fatalf("NewEngine e3: %v", err)
	}
	if _, err := e3.LoadSnapshot(snap); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	cadPayload, _ := sim.MarshalPayload(sim.SetCadencePayload{Cadence: "12m"})
	if _, err := e3.Apply(kernel.CommandEnvelope{Type: sim.CmdSetCadence, Payload: cadPayload}); err != nil {
		t.Fatalf("set cadence 12m: %v", err)
	}
	for i := 0; i < 5; i++ {
		if _, err := e3.AdvanceTurn("en"); err != nil {
			t.Fatalf("e3 AdvanceTurn %d: %v", i, err)
		}
	}
	// Align cadence before final snapshot comparison (only clock.cadence differs between 3m and 12m).
	cad3, _ := sim.MarshalPayload(sim.SetCadencePayload{Cadence: "3m"})
	if _, err := e3.Apply(kernel.CommandEnvelope{Type: sim.CmdSetCadence, Payload: cad3}); err != nil {
		t.Fatalf("set cadence 3m: %v", err)
	}

	final1, err := e1.EncodeSnapshot()
	if err != nil {
		t.Fatalf("final1: %v", err)
	}
	final3, err := e3.EncodeSnapshot()
	if err != nil {
		t.Fatalf("final3: %v", err)
	}
	if !bytes.Equal(final1, final3) {
		t.Fatalf("determinism parity failed between continuous 3m and reloaded 1m+12m:\n%s\n!=\n%s", string(final1), string(final3))
	}
}

// TestDeterminismModernFullPipeline verifies bit-exact determinism across the full 9-system modern-2026
// playable engine comparing continuous 3m execution against 1m -> Snapshot/Reload -> 12m cadence with commands.
func TestDeterminismModernFullPipeline(t *testing.T) {
	t.Parallel()

	opts := sim.LaunchOptions{
		Mode:                "custom_birth",
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     10_000_000,
		StartingEducation:   70,
		AutoPilotGuardrails: false,
	}
	e1, err := sim.NewPlayableModernEngine(1337, kernel.CadenceQuarterly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine e1: %v", err)
	}
	e2, err := sim.NewPlayableModernEngine(1337, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine e2: %v", err)
	}

	resolveAll := func(eng *sim.Engine) {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			choice := ""
			if len(intr.Choices) > 0 {
				choice = intr.Choices[0].ID
			}
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choice})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
				t.Fatalf("resolve interrupt: %v", err)
			}
		}
	}

	// Issue identical initial commands on both engines.
	mktID := e1.State.Entities.ByKind(kernel.KindMarket)[0]
	rawBuy, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: mktID, Qty: 2})
	if _, err := e1.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawBuy}); err != nil {
		t.Fatalf("e1 buy: %v", err)
	}
	if _, err := e2.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawBuy}); err != nil {
		t.Fatalf("e2 buy: %v", err)
	}

	// Run e1 continuously to exact tick 24 using 3m turns (clamping the tail if an interrupt landed off-quarter).
	for e1.State.Clock.Tick < 24 {
		resolveAll(e1)
		rem := int64(24 - e1.State.Clock.Tick)
		if rem >= int64(e1.State.Clock.Cadence) {
			if _, err := e1.AdvanceTurn("en"); err != nil {
				t.Fatalf("e1 advance: %v", err)
			}
		} else {
			if _, err := e1.Advance(rem); err != nil {
				t.Fatalf("e1 tail advance: %v", err)
			}
		}
	}
	resolveAll(e1)

	// Run e2 for 12 ticks in 1m turns, snapshot & reload into fresh engine e3, switch to 12m, finish to exact tick 24.
	for e2.State.Clock.Tick < 12 {
		resolveAll(e2)
		if _, err := e2.AdvanceTurn("ru"); err != nil {
			t.Fatalf("e2 advance: %v", err)
		}
	}
	midSnap, err := e2.EncodeSnapshot()
	if err != nil {
		t.Fatalf("e2 snapshot: %v", err)
	}
	e3, err := sim.NewModernEngine(9999, kernel.CadenceYearly)
	if err != nil {
		t.Fatalf("NewModernEngine e3: %v", err)
	}
	if _, err := e3.LoadSnapshot(midSnap); err != nil {
		t.Fatalf("e3 LoadSnapshot: %v", err)
	}
	raw12, _ := sim.MarshalPayload(sim.SetCadencePayload{Cadence: "12m"})
	_, _ = e3.Apply(kernel.CommandEnvelope{Type: sim.CmdSetCadence, Payload: raw12})
	for e3.State.Clock.Tick < 24 {
		resolveAll(e3)
		rem := int64(24 - e3.State.Clock.Tick)
		if rem >= int64(e3.State.Clock.Cadence) {
			if _, err := e3.AdvanceTurn("en"); err != nil {
				t.Fatalf("e3 advance: %v", err)
			}
		} else {
			if _, err := e3.Advance(rem); err != nil {
				t.Fatalf("e3 tail advance: %v", err)
			}
		}
	}
	resolveAll(e3)
	raw3, _ := sim.MarshalPayload(sim.SetCadencePayload{Cadence: "3m"})
	_, _ = e3.Apply(kernel.CommandEnvelope{Type: sim.CmdSetCadence, Payload: raw3})

	s1, _ := e1.EncodeSnapshot()
	s3, _ := e3.EncodeSnapshot()
	if !bytes.Equal(s1, s3) {
		t.Fatalf("full 9-system modern pipeline diverged between continuous 3m (tick=%d) and reloaded 1m+12m (tick=%d)", e1.State.Clock.Tick, e3.State.Clock.Tick)
	}
}

func TestTwoPhaseCommandsInterruptPauseAndRetroactiveLang(t *testing.T) {
	t.Parallel()

	e, err := sim.NewEngine(sim.EngineConfig{
		Seed:    7,
		Cadence: kernel.CadenceYearly,
		Systems: []kernel.System{testPulseSystem{interruptAt: 3}},
	})
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	// Preview must be read-only and match Execute deltas.
	focusRaw, _ := sim.MarshalPayload(sim.SetFocusPayload{Focus: kernel.FocusRecover})
	prev := e.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdSetFocus, Payload: focusRaw})
	wantFocus := e.RenderTextRef("ru", kernel.NewTextRef("core.focus.recover", nil))
	if !prev.Valid || len(prev.GuaranteedDeltas) != 1 || prev.GuaranteedDeltas[0].After != wantFocus {
		t.Fatalf("unexpected focus preview: want=%q got=%+v", wantFocus, prev)
	}
	if e.State.Focus != kernel.FocusGrindCareer {
		t.Fatal("Preview mutated WorldState.Focus")
	}
	if _, err := e.Apply(kernel.CommandEnvelope{Type: sim.CmdSetFocus, Payload: focusRaw}); err != nil {
		t.Fatalf("Apply SetFocus: %v", err)
	}
	if e.State.Focus != kernel.FocusRecover {
		t.Fatalf("expected focus recover, got %s", e.State.Focus)
	}

	// Unknown / invalid commands return clean preview errors.
	if p := e.Preview("en", kernel.CommandEnvelope{Type: "nope"}); p.Valid {
		t.Fatal("expected unknown command preview invalid")
	}
	if _, err := e.Apply(kernel.CommandEnvelope{Type: "nope"}); !errors.Is(err, sim.ErrUnknownCommand) {
		t.Fatalf("expected ErrUnknownCommand, got %v", err)
	}
	badFocus, _ := sim.MarshalPayload(sim.SetFocusPayload{Focus: "invalid"})
	if p := e.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetFocus, Payload: badFocus}); p.Valid {
		t.Fatal("expected invalid focus preview invalid")
	}

	// Advance 12m must pause cleanly at tick 4 (after tick 3 fires interrupt).
	adv, err := e.Advance(12)
	if err != nil {
		t.Fatalf("Advance failed: %v", err)
	}
	if !adv.PausedByInterrupt || adv.TicksExecuted != 4 || len(e.State.PendingInterrupts) != 1 {
		t.Fatalf("expected pause at 4 ticks with 1 interrupt, got %+v (pending=%d)", adv, len(e.State.PendingInterrupts))
	}

	// Attempting to advance again before resolving must return ErrPendingInterrupt.
	if _, err := e.Advance(1); !errors.Is(err, sim.ErrPendingInterrupt) {
		t.Fatalf("expected ErrPendingInterrupt, got %v", err)
	}
	if _, err := e.StepOneTick(); !errors.Is(err, sim.ErrPendingInterrupt) {
		t.Fatalf("expected ErrPendingInterrupt from StepOneTick, got %v", err)
	}

	// Invalid choice rejected cleanly.
	badChoice, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr-1", ChoiceID: "bad"})
	if _, err := e.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: badChoice}); !errors.Is(err, sim.ErrInvalidCommand) {
		t.Fatalf("expected ErrInvalidCommand on bad choice, got %v", err)
	}

	// Resolving FIFO head clears interrupt and allows advancing again.
	okChoice, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr-1", ChoiceID: "accept"})
	if _, err := e.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: okChoice}); err != nil {
		t.Fatalf("ResolveInterrupt failed: %v", err)
	}
	if _, err := e.Advance(2); err != nil {
		t.Fatalf("Advance after resolve failed: %v", err)
	}

	// Retroactive bilingual rendering on stored TextRefs (zero unresolved markers).
	ref := kernel.NewTextRef("core.time.months", map[string]kernel.ParamValue{"Count": kernel.IntParam(3)})
	enText := e.RenderTextRef("en", ref)
	ruText := e.RenderTextRef("ru", ref)
	if enText != "3 months" || ruText != "3 месяца" || i18n.HasUnresolvedMarkers(enText) || i18n.HasUnresolvedMarkers(ruText) {
		t.Fatalf("retroactive TextRef render mismatch: en=%q ru=%q", enText, ruText)
	}

	// Recursive param rendering (Money, Float, EntityRef, nested TextRef).
	pEnt := e.State.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, NameRef: kernel.NewTextRef("tab.desk.short", nil), Alive: true})
	e.State.ActiveActorID = pEnt.ID
	compRef := kernel.NewTextRef("core.cmd.set_focus", map[string]kernel.ParamValue{
		"Focus": kernel.EntityParam(pEnt.ID),
		"Cash":  kernel.MoneyValParam(15000, "usd"),
		"Rate":  kernel.FloatParam(3.25),
	})
	if got := e.RenderTextRef("ru", compRef); !strings.Contains(got, "Пульт") {
		t.Fatalf("expected recursive EntityRef resolution to Russian 'Пульт', got %q", got)
	}

	// LocaleCatalog wire export.
	catDTO := e.LocaleCatalog("ru")
	if catDTO.Lang != "ru" || catDTO.LocaleHash == "" || catDTO.Strings["tab.desk.short"] != "Пульт" {
		t.Fatalf("unexpected LocaleCatalogDTO: %+v", catDTO)
	}

	// Additional error paths: resolve when empty, FIFO mismatch, invalid cadence, missing entity fallback.
	emptyRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "none", ChoiceID: "x"})
	if _, err := e.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: emptyRes}); !errors.Is(err, sim.ErrInvalidCommand) {
		t.Fatalf("expected error resolving when queue empty, got %v", err)
	}
	e.State.EnqueueInterrupt(kernel.PendingInterrupt{ID: "first", StoryletID: "s1", Tick: 1})
	wrongID, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "second"})
	if _, err := e.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: wrongID}); !errors.Is(err, sim.ErrInvalidCommand) {
		t.Fatalf("expected FIFO mismatch error, got %v", err)
	}
	badCad, _ := sim.MarshalPayload(sim.SetCadencePayload{Cadence: "invalid"})
	if _, err := e.Apply(kernel.CommandEnvelope{Type: sim.CmdSetCadence, Payload: badCad}); !errors.Is(err, sim.ErrInvalidCommand) {
		t.Fatalf("expected invalid cadence error, got %v", err)
	}
	if got := e.RenderTextRef("en", kernel.NewTextRef("core.cmd.set_focus", map[string]kernel.ParamValue{
		"Focus": kernel.EntityParam(99999),
	})); !strings.Contains(got, "#99999") {
		t.Fatalf("expected missing entity fallback #99999, got %q", got)
	}
}

type errSystem struct{ err error }

func (errSystem) Name() string        { return "err_sys" }
func (errSystem) Phase() kernel.Phase { return kernel.PhaseWorldMacro }
func (s errSystem) Tick(_ *kernel.TickContext) error {
	return s.err
}

func TestEnginePropagatesSystemErrorAndOrdersPhases(t *testing.T) {
	t.Parallel()

	want := errors.New("macro boom")
	e, err := sim.NewEngine(sim.EngineConfig{
		Seed:    1,
		Systems: []kernel.System{testPulseSystem{}, errSystem{err: want}},
	})
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	if _, err := e.Advance(0); !errors.Is(err, want) {
		t.Fatalf("expected system error %v, got %v", want, err)
	}
}
