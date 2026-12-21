package sim_test

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV230CollectMonthlyTelemetry12MetricsAndArchiveQueryBatch(t *testing.T) {
	opts := sim.DefaultLaunchOptions()
	opts.QuickStartPreset = sim.QuickStartAge25
	eng, err := sim.NewPlayableModernEngine(23001, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	dir := t.TempDir()
	ctx := context.Background()
	archive, err := sim.OpenTimelineArchive(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = archive.Close() }()

	if err := sim.PersistInitialTimeline(ctx, archive, eng, "main", "Main", 0, opts); err != nil {
		t.Fatalf("PersistInitialTimeline: %v", err)
	}

	for step := uint64(1); step <= 4; step++ {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			choiceID := ""
			if len(intr.Choices) > 0 {
				choiceID = intr.Choices[0].ID
			}
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choiceID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
				t.Fatalf("resolve interrupt %s: %v", intr.ID, err)
			}
		}
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("Advance %d: %v", step, err)
		}
		pts := eng.CollectMonthlyTelemetry()
		if len(pts) != 12 {
			t.Fatalf("expected 12 telemetry metrics, got %d", len(pts))
		}
		if err := archive.RecordTurn(ctx, "main", sim.TurnBatch{
			HeadTick:     eng.State.Clock.Tick,
			HeadSeq:      step,
			HeadChronSeq: eng.State.ChronSeqCounter,
			Telemetry:    pts,
		}); err != nil {
			t.Fatalf("RecordTurn %d: %v", step, err)
		}
	}

	metrics := []string{
		"net_worth_usd", "cash_usd", "debt_usd",
		"income_usd", "expenses_usd", "passive_income_usd",
		"health", "stress", "education", "reputation",
		"social_capital", "bandwidth_used",
	}
	series, err := archive.QueryTelemetryBatch(ctx, "main", eng.State.ActiveActorID, metrics)
	if err != nil {
		t.Fatalf("QueryTelemetryBatch: %v", err)
	}
	for _, m := range metrics {
		if len(series[m]) < 4 {
			t.Fatalf("metric %q expected >=4 points, got %d", m, len(series[m]))
		}
	}
}

func TestV230BenchmarksPillar5AndWireGenericViews(t *testing.T) {
	opts := sim.DefaultLaunchOptions()
	opts.QuickStartPreset = sim.QuickStartAge25
	eng, err := sim.NewPlayableModernEngine(23002, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if _, err := eng.Advance(3); err != nil {
		t.Fatalf("Advance: %v", err)
	}

	vs := eng.QueryVitalStatus("en")
	if vs.ResilienceScore <= 0 {
		t.Fatalf("expected positive ResilienceScore, got %v", vs.ResilienceScore)
	}
	wvs := eng.WireVitalStatus("en")
	if wvs.ResilienceScore <= 0 {
		t.Fatalf("expected positive WireVitalStatus.ResilienceScore, got %v", wvs.ResilienceScore)
	}

	bm := eng.QueryCharacterBenchmarks("en")
	if len(bm.Rows) < 4 {
		t.Fatalf("expected >=4 benchmark rows, got %d", len(bm.Rows))
	}
	for _, r := range bm.Rows {
		if r.CountryPct < 0 || r.CountryPct > 100 || r.GlobalPct < 0 || r.GlobalPct > 100 {
			t.Fatalf("out-of-range percentile in %+v", r)
		}
	}
	wbm := eng.WireCharacterBenchmarks("en")
	if len(wbm.Rows) != len(bm.Rows) {
		t.Fatalf("WireCharacterBenchmarks row count mismatch: %d vs %d", len(wbm.Rows), len(bm.Rows))
	}

	views := []string{
		"query.cashflow", "query.housing", "query.businesses", "query.education",
		"query.family_office", "query.geopolitics", "query.remittances", "query.secrets",
		"query.crime_legal", "query.civic", "query.retirement", "query.items",
		"query.bucket_list", "query.planner_visa", "query.planner_city_compare",
		"query.planner_tax_fire", "query.character", "query.actions_hub",
		"query.life_summary", "query.asset_liquidation", "query.autopilot",
	}
	for _, v := range views {
		res, err := eng.WireQueryGenericView("en", v, nil)
		if err != nil {
			t.Fatalf("WireQueryGenericView(%s) failed: %v", v, err)
		}
		if res.View != v {
			t.Fatalf("expected view %q, got %q", v, res.View)
		}
	}

	cat := eng.WireCommandCatalogLocalized("en")
	if len(cat.Commands) < 20 {
		t.Fatalf("expected >=20 commands in catalog, got %d", len(cat.Commands))
	}
	foundFields := false
	for _, c := range cat.Commands {
		if c.Type == sim.CmdSetFocus && len(c.Fields) > 0 {
			foundFields = true
			break
		}
	}
	if !foundFields {
		t.Fatalf("expected typed schema fields generated for set_focus")
	}
}

func TestV230EnrichedHallOfFameAndResumeTimeline(t *testing.T) {
	opts := sim.DefaultLaunchOptions()
	opts.QuickStartPreset = sim.QuickStartAge25
	eng, err := sim.NewPlayableModernEngine(23003, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	dir := t.TempDir()
	ctx := context.Background()
	archive, err := sim.OpenTimelineArchive(ctx, dir)
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = archive.Close() }()

	if err := sim.PersistInitialTimeline(ctx, archive, eng, "main", "Main", 0, opts); err != nil {
		t.Fatalf("PersistInitialTimeline: %v", err)
	}
	if _, err := eng.Advance(3); err != nil {
		t.Fatalf("Advance: %v", err)
	}
	snap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	if err := archive.SaveKeyframeSync(ctx, "main", eng.State.Clock.Tick, 1, snap); err != nil {
		t.Fatalf("SaveKeyframeSync: %v", err)
	}
	if err := archive.RecordTurn(ctx, "main", sim.TurnBatch{
		HeadTick:     eng.State.Clock.Tick,
		HeadSeq:      1,
		HeadChronSeq: eng.State.ChronSeqCounter,
	}); err != nil {
		t.Fatalf("RecordTurn: %v", err)
	}

	rec := eng.BuildHallOfFameRecord("main", "retired")
	if rec.CountriesLived < 1 {
		t.Fatalf("expected CountriesLived >= 1, got %d", rec.CountriesLived)
	}
	if err := archive.UpsertHallOfFame(ctx, rec); err != nil {
		t.Fatalf("UpsertHallOfFame: %v", err)
	}
	rows, err := archive.QueryHallOfFame(ctx, sim.HallOfFameFilter{Limit: 10})
	if err != nil || len(rows) != 1 {
		t.Fatalf("QueryHallOfFame: len=%d err=%v", len(rows), err)
	}
	if rows[0].CountriesLived < 1 {
		t.Fatalf("expected persisted CountriesLived >= 1, got %d", rows[0].CountriesLived)
	}

	fresh, err := sim.NewModernEngine(23003, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("fresh engine: %v", err)
	}
	client := sim.NewInProcessClient(fresh)
	meta, err := client.ResumeTimelineFromArchive(ctx, archive, "main")
	if err != nil {
		t.Fatalf("ResumeTimelineFromArchive: %v", err)
	}
	if meta.HeadTick != eng.State.Clock.Tick || client.StateSummary().Tick != eng.State.Clock.Tick {
		t.Fatalf("resumed tick mismatch: meta=%d engine=%d want=%d", meta.HeadTick, client.StateSummary().Tick, eng.State.Clock.Tick)
	}
}

func TestV230DynamicLocaleDeStarterPack(t *testing.T) {
	deDir := filepath.Join("..", "..", "examples", "packs", "locale-de-starter")
	eng, err := sim.NewEngineFromPackConfig(sim.PackLoadConfig{
		PackDirs: []string{deDir},
	}, 23004, kernel.CadenceQuarterly)
	if err != nil {
		t.Fatalf("NewEngineFromPackConfig(de): %v", err)
	}
	langs := eng.AvailableLanguages()
	if !slices.Contains(langs, "de") {
		t.Fatalf("expected 'de' in AvailableLanguages(), got %v", langs)
	}
	cashDE := eng.RenderTextRef("de", kernel.NewTextRef("hud.cash", nil))
	if cashDE != "Bargeld" {
		t.Fatalf("expected German hud.cash == 'Bargeld', got %q", cashDE)
	}
	hpDE := eng.RenderTextRef("de", kernel.NewTextRef("hud.hp", nil))
	if hpDE != "Gesund." {
		t.Fatalf("expected German hud.hp == 'Gesund.', got %q", hpDE)
	}
	tabLifeDE := eng.RenderTextRef("de", kernel.NewTextRef("tab.life.short", nil))
	if tabLifeDE != "Leben" {
		t.Fatalf("expected German tab.life.short == 'Leben', got %q", tabLifeDE)
	}
}
