package sim_test

import (
	"context"
	"strings"
	"testing"

	"worldline/internal/chronicle"
	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/storage"
)

func TestV0181ChronicleRetentionAutopilotAndBootstrap(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(18101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "RUS",
		CityDefID:         "modern:city:moscow",
		StartingAge:       0,
		StartingEducation: 20,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	on := true
	ms := modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff)
	autoRaw, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{
		Enabled:    &on,
		Preset:     modern.AutopilotPresetBalanced,
		Milestones: &ms,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: autoRaw}); err != nil {
		t.Fatalf("enable autopilot: %v", err)
	}
	ws := eng.State
	if ws.MaxWorldNews != 200 || ws.MaxChronicle != 0 {
		t.Fatalf("expected MaxWorldNews=200 MaxChronicle=0, got %d/%d", ws.MaxWorldNews, ws.MaxChronicle)
	}
	if len(ws.Chronicle) == 0 || ws.Chronicle[0].ActorID != ws.ActiveActorID || ws.Chronicle[0].Seq == 0 {
		t.Fatalf("expected bootstrap born entry with ActiveActorID=%d and Seq>0, got %+v", ws.ActiveActorID, ws.Chronicle)
	}
	if ws.ChronSeqCounter == 0 {
		t.Fatal("expected ChronSeqCounter > 0 after age-0 birth bootstrap")
	}

	// Flood world news beyond 200 entries before an Autopilot Advance so slice indices shrink/shift.
	ctx := &kernel.TickContext{State: ws, Bus: eng.Bus}
	for range 205 {
		ctx.RecordChronicle("macro", kernel.NewTextRef("modern.chron.macro_shock_started", nil), nil)
	}
	adv, err := eng.Advance(12)
	if err != nil {
		t.Fatalf("Advance under >200 world news: %v", err)
	}
	if adv.TicksExecuted != 12 {
		t.Fatalf("expected 12 ticks executed, got %d", adv.TicksExecuted)
	}

	// Verify LoadSnapshot normalizes legacy MaxChronicle=500 saves to MaxWorldNews=200.
	ws.MaxChronicle = 500
	ws.MaxWorldNews = 0
	snap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	reloaded, err := sim.NewModernEngine(1, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	env, err := reloaded.LoadSnapshot(snap)
	if err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	if env.SimVersion != sim.SimVersion {
		t.Fatalf("expected SimVersion %q, got %q", sim.SimVersion, env.SimVersion)
	}
	if reloaded.State.MaxWorldNews != 200 || reloaded.State.MaxChronicle != 0 {
		t.Fatalf("LoadSnapshot did not normalize legacy cap: %d/%d", reloaded.State.MaxWorldNews, reloaded.State.MaxChronicle)
	}
}

func TestV0181DossierRUStatusGenderAndLifeBookDeterminism(t *testing.T) {
	t.Parallel()

	makeEng := func(sex, gender string, alive bool) *sim.Engine {
		eng, err := sim.NewPlayableModernEngine(18102, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:              modern.LaunchModeCustomBirth,
			CountryISO3:       "DEU",
			CityDefID:         "modern:city:berlin",
			StartingAge:       28,
			BiologicalSex:     sex,
			GenderIdentity:    gender,
			StartingCashUSD:   5_000_000,
			StartingEducation: 85,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		actor := eng.State.Entities.Get(eng.State.ActiveActorID)
		actor.Alive = alive
		if !alive {
			pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			pc.DeathCauseKey = "old_age"
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		}
		return eng
	}

	// Feminine Active / Deceased + NonBinary Plural Active / Deceased
	femAlive, _ := makeEng(modern.BioSexFemale, modern.GenderWoman, true).ExportDossierMarkdown("ru")
	if !strings.Contains(femAlive, "Активна") {
		t.Fatalf("expected feminine RU status Активна:\n%s", femAlive)
	}
	femDead, _ := makeEng(modern.BioSexFemale, modern.GenderWoman, false).ExportDossierMarkdown("ru")
	if !strings.Contains(femDead, "Умерла") {
		t.Fatalf("expected feminine RU status Умерла:\n%s", femDead)
	}
	nbAlive, _ := makeEng(modern.BioSexFemale, modern.GenderNonBinary, true).ExportDossierMarkdown("ru")
	if !strings.Contains(nbAlive, "Активны") {
		t.Fatalf("expected non-binary plural RU status Активны:\n%s", nbAlive)
	}
	nbDead, _ := makeEng(modern.BioSexFemale, modern.GenderNonBinary, false).ExportDossierMarkdown("ru")
	if !strings.Contains(nbDead, "Умерли") {
		t.Fatalf("expected non-binary plural RU status Умерли:\n%s", nbDead)
	}

	// Determinism, timeline archive deduplication, and MD/HTML/JSON exports.
	eng1 := makeEng(modern.BioSexFemale, modern.GenderWoman, true)
	eng2 := makeEng(modern.BioSexFemale, modern.GenderWoman, true)
	for _, e := range []*sim.Engine{eng1, eng2} {
		var munichID kernel.EntityID
		for _, cid := range e.State.Entities.ByKind(kernel.KindCity) {
			if ent := e.State.Entities.Get(cid); ent != nil && strings.Contains(ent.DefID, "munich") {
				munichID = cid
				break
			}
		}
		if munichID != 0 {
			rawReloc, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: munichID})
			_, _ = e.Apply(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawReloc})
		}
		_, _ = e.Advance(18)
	}

	md1, fn1, err := eng1.ExportBiography("ru", "md")
	if err != nil {
		t.Fatalf("ExportBiography md: %v", err)
	}
	md2, fn2, err := eng2.ExportBiography("ru", "md")
	if err != nil {
		t.Fatalf("ExportBiography md 2: %v", err)
	}
	if string(md1) != string(md2) || fn1 != fn2 {
		t.Fatalf("biography export not bit-exact deterministic")
	}
	dto := eng1.QueryLifeBook("en")
	if len(dto.Chapters) == 0 || dto.Epilogue == "" || dto.Title == "" {
		t.Fatalf("expected structured LifeBookDTO, got %+v", dto)
	}
	if htmlBytes, htmlName, err := eng1.ExportBiography("en", "html"); err != nil || !strings.HasSuffix(htmlName, ".html") || !strings.Contains(string(htmlBytes), "<html") {
		t.Fatalf("ExportBiography html failed: name=%q err=%v", htmlName, err)
	}
	if jsonBytes, jsonName, err := eng1.ExportBiography("en", "json"); err != nil || !strings.HasSuffix(jsonName, ".json") || !strings.Contains(string(jsonBytes), `"chapters"`) {
		t.Fatalf("ExportBiography json failed: name=%q err=%v", jsonName, err)
	}
	if _, _, err := eng1.ExportBiography("en", "pdf"); err == nil {
		t.Fatal("expected error for unsupported export format")
	}

	// Attach TimelineStore and verify archive + live dedup merges older archived events.
	ctx := context.Background()
	store, err := storage.OpenTimelineStore(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	snap, _ := eng1.EncodeSnapshot()
	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID: "main", Name: "Main", Seed: eng1.State.Seed, PackSimHash: eng1.Bundle.SimPackHash(), Packs: []string{"core"},
	}, snap); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}
	nextSeq := eng1.State.NextChronicleSeq()
	if err := store.RecordTurn(ctx, "main", storage.TurnBatch{
		HeadTick:     eng1.State.Clock.Tick,
		HeadSeq:      1,
		HeadChronSeq: nextSeq,
		NewChronicle: []kernel.ChronicleEntry{
			{Tick: 1, Seq: nextSeq, ActorID: eng1.State.ActiveActorID, Category: "life", Text: kernel.NewTextRef("modern.chron.born", map[string]kernel.ParamValue{"City": kernel.StrParam("Berlin"), "Country": kernel.StrParam("Germany")})},
		},
	}); err != nil {
		t.Fatalf("RecordTurn: %v", err)
	}
	eng1.AttachTimelineStore(store, "main")
	bookMerged, err := eng1.BuildLifeBook("en", chronicle.VoiceThirdPerson)
	if err != nil || bookMerged.TotalEvents == 0 {
		t.Fatalf("BuildLifeBook with attached store failed: err=%v total=%d", err, bookMerged.TotalEvents)
	}
}
