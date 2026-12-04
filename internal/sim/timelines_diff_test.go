package sim_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/storage"
)

func TestRetireAndLifeReviewMarkdown(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(701, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     25_000_000,
		StartingEducation:   80,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Age 18: cannot retire and ExportLifeReviewMarkdown must fail with ErrLifeReviewNotEligible.
	prevEarly := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRetire})
	if prevEarly.Valid {
		t.Fatal("expected CmdRetire to be invalid at age 18")
	}
	if _, err := eng.ExportLifeReviewMarkdown("en"); !errors.Is(err, sim.ErrLifeReviewNotEligible) {
		t.Fatalf("expected ErrLifeReviewNotEligible before retirement/death, got %v", err)
	}

	// Acquire business, equity, bond, property, item, and job so Life Review covers every section.
	rawJob, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "software_engineer", RemoteTier: modern.RemoteOnsite})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJob})
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 3_000_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz}); err != nil {
		t.Fatalf("StartBusiness: %v", err)
	}
	mkts := eng.State.Entities.ByKind(kernel.KindMarket)
	if len(mkts) > 0 {
		rawEq, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: mkts[0], Qty: 3})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawEq})
	}
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCountry) {
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](eng.State.Entities.Get(cid), eng.Components, modern.CompCountry)
		if ok && cc.ISO3 == "DEU" {
			rawBond, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: cid, Principal: 1_000_000})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: rawBond})
			break
		}
	}
	// Spawn a primary residence directly owned by actor to cover property dossier & diff paths.
	actorForProp := eng.State.Entities.Get(eng.State.ActiveActorID)
	pcForProp, _, _ := kernel.GetComponent[modern.PersonComponent](actorForProp, eng.Components, modern.CompPerson)
	propEnt := eng.State.Entities.Add(kernel.Entity{
		Kind: kernel.KindProperty, DefID: "modern:prop:test", Alive: true,
		NameRef: kernel.NewTextRef("modern.property.name", map[string]kernel.ParamValue{"City": kernel.EntityParam(pcForProp.ResidenceCityID)}),
	})
	_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pcForProp.ResidenceCityID, Currency: "currency:EUR", PurchasePrice: 20_000_000, CurrentValue: 22_000_000, IsPrimary: true,
	})
	eng.State.Graph.Add(kernel.Relation{From: actorForProp.ID, To: propEnt.ID, Kind: kernel.RelOwns, Strength: 100})
	rawItem, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_laptop"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawItem})

	// Also verify ExportDossierMarkdown on active character (EN & RU) before retirement.
	for _, lang := range []string{"en", "ru"} {
		mdActive, err := eng.ExportDossierMarkdown(lang)
		if err != nil || strings.Contains(mdActive, "{{") {
			t.Fatalf("ExportDossierMarkdown(%s): err=%v", lang, err)
		}
	}

	// Advance character age to 56 so voluntary retirement is unlocked.
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 56
	if err := kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc); err != nil {
		t.Fatalf("set person age: %v", err)
	}

	prevRetire := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRetire})
	if !prevRetire.Valid || len(prevRetire.GuaranteedDeltas) == 0 {
		t.Fatalf("expected valid retire preview at age 56, got %+v", prevRetire)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRetire}); err != nil {
		t.Fatalf("CmdRetire execute: %v", err)
	}
	if !eng.CanExportLifeReview() {
		t.Fatal("expected CanExportLifeReview == true after voluntary retirement")
	}

	// Second retire attempt must be rejected.
	if prevAgain := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRetire}); prevAgain.Valid {
		t.Fatal("expected second CmdRetire to be invalid")
	}

	// Export Markdown in both English and Russian and verify structure & zero unresolved templates.
	for _, lang := range []string{"en", "ru"} {
		md, err := eng.ExportLifeReviewMarkdown(lang)
		if err != nil {
			t.Fatalf("ExportLifeReviewMarkdown(%s): %v", lang, err)
		}
		if strings.Contains(md, "{{") {
			t.Fatalf("Life Review (%s) contains unresolved placeholder:\n%s", lang, md)
		}
		if lang == "en" {
			for _, want := range []string{"# Worldline — Life Review", "Retired", "## Career & Lifestyle", "## Businesses & Real Estate", "## Financial Portfolio", "## Family, Network & Cohort Peers", "## Chronicle Highlights"} {
				if !strings.Contains(md, want) {
					t.Fatalf("EN Life Review missing %q:\n%s", want, md)
				}
			}
		} else {
			for _, want := range []string{"# Worldline — Итоги жизни", "На пенсии", "## Карьера и образ жизни", "## Бизнес и недвижимость", "## Финансовый портфель", "## Семья, контакты и сверстники", "## Хроника ключевых событий"} {
				if !strings.Contains(md, want) {
					t.Fatalf("RU Life Review missing %q:\n%s", want, md)
				}
			}
		}
	}

	// Also verify death unlocks Life Review even if Retired == false.
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc2.Retired = false
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc2)
	actor.Alive = false
	if !eng.CanExportLifeReview() {
		t.Fatal("expected CanExportLifeReview == true upon character death")
	}
	mdDead, err := eng.ExportLifeReviewMarkdown("en")
	if err != nil || !strings.Contains(mdDead, "Deceased") {
		t.Fatalf("expected Deceased status in Life Review, err=%v", err)
	}
}

func TestDiffTimelineInputsCommonTickVsLatestHeads(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(808, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     20_000_000,
		StartingEducation:   78,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	stepClean := func(e *sim.Engine, ticks int64) {
		t.Helper()
		for i := int64(0); i < ticks; i++ {
			for len(e.State.PendingInterrupts) > 0 {
				intr := e.State.PendingInterrupts[0]
				raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
				_, _ = e.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
			}
			if _, err := e.StepOneTick(); err != nil {
				t.Fatalf("StepOneTick: %v", err)
			}
		}
	}

	mainHist := make(map[kernel.Tick][]byte)
	snap0, _ := eng.EncodeSnapshot()
	mainHist[0] = snap0

	// Step shared root to tick 3, then fork!
	stepClean(eng, 3)
	snapFork, _ := eng.EncodeSnapshot()
	mainHist[3] = snapFork

	// Branch A ("main"): start a tech business, buy laptop, step to tick 9 (recording tick 6 and tick 9).
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 3_000_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz}); err != nil {
		t.Fatalf("main StartBusiness: %v", err)
	}
	rawItem, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_laptop"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawItem})
	stepClean(eng, 3)
	snapMain6, _ := eng.EncodeSnapshot()
	mainHist[6] = snapMain6
	stepClean(eng, 3)
	snapMain9, _ := eng.EncodeSnapshot()
	mainHist[9] = snapMain9

	// Branch B ("fork-1"): restore from snapFork (tick 3), buy equity + sovereign bond, relocate to NYC, step to tick 12!
	engB, err := sim.NewModernEngine(808, kernel.CadenceQuarterly)
	if err != nil {
		t.Fatalf("NewModernEngine B: %v", err)
	}
	if _, err := engB.LoadSnapshot(snapFork); err != nil {
		t.Fatalf("LoadSnapshot B: %v", err)
	}
	forkHist := map[kernel.Tick][]byte{0: snap0, 3: snapFork}
	mkts := engB.State.Entities.ByKind(kernel.KindMarket)
	if len(mkts) > 0 {
		rawEq, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: mkts[0], Qty: 5})
		_, _ = engB.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawEq})
	}
	for _, cid := range engB.State.Entities.ByKind(kernel.KindCountry) {
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](engB.State.Entities.Get(cid), engB.Components, modern.CompCountry)
		if ok && cc.ISO3 == "DEU" {
			rawBond, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: cid, Principal: 2_000_000})
			_, _ = engB.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: rawBond})
			break
		}
	}
	for _, cityID := range engB.State.Entities.ByKind(kernel.KindCity) {
		if engB.State.Entities.Get(cityID).DefID == "modern:city:nyc" {
			rawReloc, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: cityID})
			_, _ = engB.Apply(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawReloc})
			break
		}
	}
	stepClean(engB, 3)
	snapB6, _ := engB.EncodeSnapshot()
	forkHist[6] = snapB6
	stepClean(engB, 3)
	snapB9, _ := engB.EncodeSnapshot()
	forkHist[9] = snapB9
	stepClean(engB, 3)
	snapB12, _ := engB.EncodeSnapshot()
	forkHist[12] = snapB12

	inputs := []sim.TimelineBranchInput{
		{ID: "main", Name: "main", HeadTick: 9, HeadSnapshot: snapMain9, History: mainHist},
		{ID: "fork-1", Name: "fork-1", ParentID: "main", ForkTick: 3, HeadTick: 12, HeadSnapshot: snapB12, History: forkHist},
	}

	// Default Common-Tick USD mode: aligns both branches at min(9, 12) == 9!
	for _, lang := range []string{"en", "ru"} {
		diffCommon, err := eng.DiffTimelineInputs(lang, inputs, "main", "fork-1", false)
		if err != nil {
			t.Fatalf("DiffTimelineInputs common (%s): %v", lang, err)
		}
		if diffCommon.LCABranchID != "main" || diffCommon.LCAForkTick != 3 {
			t.Fatalf("expected LCA main@3, got %s@%d", diffCommon.LCABranchID, diffCommon.LCAForkTick)
		}
		if !diffCommon.ExactCommon || diffCommon.ComparedTickA != 9 || diffCommon.ComparedTickB != 9 {
			t.Fatalf("expected exact common tick 9 vs 9, got %d vs %d (exact=%v)", diffCommon.ComparedTickA, diffCommon.ComparedTickB, diffCommon.ExactCommon)
		}
		if len(diffCommon.ActorMetrics) < 8 || len(diffCommon.MacroDeltas) < 5 {
			t.Fatalf("expected full actor & macro diff rows, got %d / %d", len(diffCommon.ActorMetrics), len(diffCommon.MacroDeltas))
		}
		if len(diffCommon.OnlyInA) < 2 || len(diffCommon.OnlyInB) < 2 {
			t.Fatalf("expected exclusive entities in both branches, OnlyInA=%+v OnlyInB=%+v", diffCommon.OnlyInA, diffCommon.OnlyInB)
		}
	}

	// Latest Heads mode: compares main@9 vs fork-1@12.
	diffLatest, err := eng.DiffTimelineInputs("en", inputs, "main", "fork-1", true)
	if err != nil {
		t.Fatalf("DiffTimelineInputs latest: %v", err)
	}
	if diffLatest.ExactCommon || diffLatest.ComparedTickA != 9 || diffLatest.ComparedTickB != 12 {
		t.Fatalf("expected latest heads 9 vs 12, got %d vs %d", diffLatest.ComparedTickA, diffLatest.ComparedTickB)
	}
}

func TestDiffStoredTimelinesSQLite(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store, err := storage.OpenTimelineStore(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	eng, err := sim.NewPlayableModernEngine(909, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     12_000_000,
		StartingEducation:   75,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	snap0, _ := eng.EncodeSnapshot()
	if err := store.CreateTimeline(ctx, storage.TimelineMeta{
		ID:          "root",
		Name:        "root",
		Seed:        909,
		PackSimHash: eng.Bundle.SimPackHash(),
		Packs:       []string{"core", "modern-2026"},
		HeadTick:    0,
	}, snap0); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}

	var rootSeq uint64
	stepResolvingInterrupts := func(branchID string, seq *uint64, steps int) []kernel.CommandEnvelope {
		var resolved []kernel.CommandEnvelope
		for i := 0; i < steps; i++ {
			for len(eng.State.PendingInterrupts) > 0 {
				intr := eng.State.PendingInterrupts[0]
				r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
				*seq++
				env := kernel.CommandEnvelope{
					TimelineID: branchID,
					SeqNo:      *seq,
					Tick:       eng.State.Clock.Tick,
					Type:       sim.CmdResolveInterrupt,
					Payload:    r,
				}
				if _, err := eng.Apply(env); err != nil {
					t.Fatalf("resolve interrupt on %s tick %d: %v", branchID, eng.State.Clock.Tick, err)
				}
				resolved = append(resolved, env)
			}
			if _, err := eng.StepOneTick(); err != nil {
				t.Fatalf("StepOneTick on %s: %v", branchID, err)
			}
		}
		return resolved
	}

	// Step root to tick 2 and record turn.
	rootCmds02 := stepResolvingInterrupts("root", &rootSeq, 2)
	if err := store.RecordTurn(ctx, "root", storage.TurnBatch{
		HeadTick: eng.State.Clock.Tick,
		HeadSeq:  rootSeq,
		Commands: rootCmds02,
	}); err != nil {
		t.Fatalf("RecordTurn root@2: %v", err)
	}
	snapFork, _ := eng.EncodeSnapshot()

	// Fork branch "alt" at tick 2.
	if _, err := store.ForkTimeline(ctx, "root", "alt", "alt", 2, rootSeq, 0, snapFork); err != nil {
		t.Fatalf("ForkTimeline: %v", err)
	}

	// On "root", buy laptop at tick 2 and advance to tick 4.
	rawItem, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_laptop"})
	rootSeq++
	cmdItem := kernel.CommandEnvelope{TimelineID: "root", SeqNo: rootSeq, Tick: 2, Type: sim.CmdBuyItem, Payload: rawItem}
	if _, err := eng.Apply(cmdItem); err != nil {
		t.Fatalf("root apply item: %v", err)
	}
	rootCmds24 := append([]kernel.CommandEnvelope{cmdItem}, stepResolvingInterrupts("root", &rootSeq, 2)...)
	if err := store.RecordTurn(ctx, "root", storage.TurnBatch{
		HeadTick: eng.State.Clock.Tick,
		HeadSeq:  rootSeq,
		Commands: rootCmds24,
	}); err != nil {
		t.Fatalf("RecordTurn root@4: %v", err)
	}

	// On "alt", load snapFork, buy equity at tick 2, advance to tick 6.
	if _, err := eng.LoadSnapshot(snapFork); err != nil {
		t.Fatalf("LoadSnapshot alt: %v", err)
	}
	mkts := eng.State.Entities.ByKind(kernel.KindMarket)
	rawEq, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: mkts[0], Qty: 4})
	altSeq := rootSeq + 1
	cmdEq := kernel.CommandEnvelope{TimelineID: "alt", SeqNo: altSeq, Tick: 2, Type: sim.CmdBuyAsset, Payload: rawEq}
	if _, err := eng.Apply(cmdEq); err != nil {
		t.Fatalf("alt apply equity: %v", err)
	}
	altCmds26 := append([]kernel.CommandEnvelope{cmdEq}, stepResolvingInterrupts("alt", &altSeq, 4)...)
	if err := store.RecordTurn(ctx, "alt", storage.TurnBatch{
		HeadTick: eng.State.Clock.Tick,
		HeadSeq:  altSeq,
		Commands: altCmds26,
	}); err != nil {
		t.Fatalf("RecordTurn alt@6: %v", err)
	}

	// DiffStoredTimelines default (Common-Tick = 4) vs Latest Heads (4 vs 6).
	diffCommon, err := eng.DiffStoredTimelines(ctx, store, "en", "root", "alt", false)
	if err != nil {
		t.Fatalf("DiffStoredTimelines common: %v", err)
	}
	if diffCommon.LCABranchID != "root" || diffCommon.LCAForkTick != 2 {
		t.Fatalf("expected SQLite LCA root@2, got %s@%d", diffCommon.LCABranchID, diffCommon.LCAForkTick)
	}
	if !diffCommon.ExactCommon || diffCommon.ComparedTickA != 4 || diffCommon.ComparedTickB != 4 {
		t.Fatalf("expected SQLite common tick 4 vs 4, got %d vs %d", diffCommon.ComparedTickA, diffCommon.ComparedTickB)
	}
	if len(diffCommon.OnlyInA) == 0 || len(diffCommon.OnlyInB) == 0 {
		t.Fatalf("expected exclusive entities across SQLite branches, A=%+v B=%+v", diffCommon.OnlyInA, diffCommon.OnlyInB)
	}

	diffLatest, err := eng.DiffStoredTimelines(ctx, store, "ru", "root", "alt", true)
	if err != nil {
		t.Fatalf("DiffStoredTimelines latest: %v", err)
	}
	if diffLatest.ComparedTickA != 4 || diffLatest.ComparedTickB != 6 {
		t.Fatalf("expected SQLite latest 4 vs 6, got %d vs %d", diffLatest.ComparedTickA, diffLatest.ComparedTickB)
	}
	if _, err := eng.DiffStoredTimelines(ctx, store, "en", "missing", "alt", false); err == nil {
		t.Fatal("expected error for missing timeline A")
	}
	if _, err := eng.DiffStoredTimelines(ctx, store, "en", "root", "missing", false); err == nil {
		t.Fatal("expected error for missing timeline B")
	}
}

func TestDiffAndDossierEmptyAndErrorPaths(t *testing.T) {
	t.Parallel()

	engNoActor, err := sim.NewModernEngine(313, kernel.CadenceQuarterly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	if engNoActor.CanExportLifeReview() {
		t.Fatal("expected CanExportLifeReview false with no actor")
	}
	if _, err := engNoActor.ExportDossierMarkdown("en"); err == nil {
		t.Fatal("expected error exporting dossier with no active actor")
	}

	eng, err := sim.NewPlayableModernEngine(314, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     18,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 500_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	// Clear chronicle & relations to cover empty sections in EN and RU.
	eng.State.Chronicle = nil
	for _, lang := range []string{"en", "ru"} {
		md, err := eng.ExportDossierMarkdown(lang)
		if err != nil || strings.Contains(md, "{{") {
			t.Fatalf("empty dossier (%s): err=%v", lang, err)
		}
	}

	// Missing branch / empty snapshot errors in DiffTimelineInputs.
	if _, err := eng.DiffTimelineInputs("en", nil, "a", "b", false); err == nil {
		t.Fatal("expected error for missing branch A")
	}
	if _, err := eng.DiffTimelineInputs("en", []sim.TimelineBranchInput{{ID: "a"}}, "a", "b", false); err == nil {
		t.Fatal("expected error for missing branch B")
	}
	if _, err := eng.DiffTimelineInputs("en", []sim.TimelineBranchInput{{ID: "a"}, {ID: "b"}}, "a", "b", false); err == nil {
		t.Fatal("expected error for empty snapshots")
	}
}
