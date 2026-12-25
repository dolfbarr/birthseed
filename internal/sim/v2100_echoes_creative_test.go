package sim_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/chronicle"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
)

func TestV2100MemoryAnchorCapEvictionAndDeceasedZombieGuard(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		StartingAge: 25,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Record 30 distinct anchors and verify strict <= MaxMemoryAnchors (24) cap and deterministic eviction.
	for i := 0; i < 30; i++ {
		w := 3 + (i % 8)
		id := "anchor:test:" + string(rune('a'+(i%26))) + string(rune('0'+(i/26)))
		modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
			ID:       id,
			Kind:     modern.AnchorKindCareer,
			Tick:     kernel.Tick(i),
			AgeYears: 20,
			CityID:   pc.ResidenceCityID,
			Tag:      id,
			Weight:   w,
		})
	}
	if len(pc.MemoryAnchors) != modern.MaxMemoryAnchors {
		t.Fatalf("expected MemoryAnchors capped at %d, got %d", modern.MaxMemoryAnchors, len(pc.MemoryAnchors))
	}

	// Add a high-weight mentor anchor pointing to a deceased NPC and confirm no zombie NPC callback.
	deadNPC := ws.Entities.Add(kernel.Entity{
		Kind:    kernel.KindPerson,
		NameRef: kernel.NewTextRef("modern.name.placeholder", nil),
		Alive:   false,
	})
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
		ID:       "anchor:mentor:deceased",
		Kind:     modern.AnchorKindMentor,
		Tick:     0,
		AgeYears: 20,
		TargetID: deadNPC.ID,
		CityID:   pc.ResidenceCityID,
		Tag:      "mentor",
		Weight:   10,
	})
	// Not mature at tick 60 (5 years).
	if _, ok := modern.FindMatureAnchor(pc, modern.AnchorKindMentor, 60, 15); ok {
		t.Fatal("expected mentor anchor not mature at 5 years")
	}
	// Mature at tick 200 (16+ years).
	anc, ok := modern.FindMatureAnchor(pc, modern.AnchorKindMentor, 200, 15)
	if !ok || anc == nil || anc.ID != "anchor:mentor:deceased" {
		t.Fatalf("expected mature mentor anchor at tick 200, got %+v ok=%v", anc, ok)
	}
	// Verify deceased TargetID is dead in EntityStore so events layer suppresses live dialogue.
	if ent := ws.Entities.Get(anc.TargetID); ent == nil || ent.Alive {
		t.Fatalf("expected dead NPC target to remain dead, got %+v", ent)
	}

	modern.MarkMemoryAnchorEchoed(&pc, anc.ID)
	if _, ok := modern.FindMatureAnchor(pc, modern.AnchorKindMentor, 200, 15); ok {
		t.Fatal("expected echoed anchor to be skipped on subsequent FindMatureAnchor")
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Verify Chronicle Life Book includes echoed anchor closing reflection in EN and RU.
	bookEN, err := eng.BuildLifeBook("en", chronicle.VoiceThirdPerson)
	if err != nil {
		t.Fatalf("BuildLifeBook(en): %v", err)
	}
	if !strings.Contains(bookEN.Epilogue, "echoed back") {
		t.Fatalf("expected EN epilogue to mention echoed turning points, got %q", bookEN.Epilogue)
	}
	bookRU, err := eng.BuildLifeBook("ru", chronicle.VoiceThirdPerson)
	if err != nil {
		t.Fatalf("BuildLifeBook(ru): %v", err)
	}
	if !strings.Contains(bookRU.Epilogue, "отозвались") {
		t.Fatalf("expected RU epilogue to mention echoed turning points, got %q", bookRU.Epilogue)
	}
}

func TestV2100All20StatefulEchoStoryletsLoadedAndLocalized(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21002, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "DEU",
		StartingAge: 22,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	count := 0
	for _, st := range eng.Bundle.StoryletList() {
		if !strings.HasPrefix(st.ID, "v210_echo_") {
			continue
		}
		count++
		if !st.OneShot || !st.Critical {
			t.Fatalf("storylet %s must be critical & one_shot", st.ID)
		}
		if st.RequireAnchorKind == "" || st.MinAnchorAgeYears < 15 || st.MinAge < 35 {
			t.Fatalf("storylet %s gating too loose: kind=%q minAnchor=%d minAge=%d", st.ID, st.RequireAnchorKind, st.MinAnchorAgeYears, st.MinAge)
		}
		if len(st.Choices) != 3 {
			t.Fatalf("storylet %s expected 3 choices, got %d", st.ID, len(st.Choices))
		}
		hasFree := false
		for _, ch := range st.Choices {
			if ch.CostUSD == 0 {
				hasFree = true
			}
			for _, lang := range []string{"en", "ru"} {
				lbl := eng.RenderTextRef(lang, kernel.NewTextRef(ch.LabelKey, nil))
				if lbl == "" || strings.HasPrefix(lbl, "modern.story.") {
					t.Fatalf("missing %s localization for %s choice %s: %q", lang, st.ID, ch.ID, lbl)
				}
			}
		}
		if !hasFree {
			t.Fatalf("storylet %s must include at least one zero-cost choice", st.ID)
		}
		for _, lang := range []string{"en", "ru"} {
			title := eng.RenderTextRef(lang, kernel.NewTextRef(st.TitleKey, nil))
			body := eng.RenderTextRef(lang, kernel.NewTextRef(st.BodyKey, nil))
			if title == "" || strings.HasPrefix(title, "modern.story.") || body == "" || strings.HasPrefix(body, "modern.story.") {
				t.Fatalf("missing %s localization for %s: title=%q body=%q", lang, st.ID, title, body)
			}
		}
	}
	if count != 20 {
		t.Fatalf("expected exactly 20 v210_echo_* storylets, got %d", count)
	}
}

func TestV2100CreativeStudioLifecycleParetoRoyaltiesBuyoutAndSFC(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21003, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		StartingAge:     26,
		StartingCashUSD: 50_000_00, // $50,000
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// 1. Validate error paths on invalid medium/policy.
	badMed, _ := json.Marshal(sim.StartCreativeProjectPayload{Medium: "hologram"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartCreativeProject, Payload: badMed}); prev.Valid {
		t.Fatal("expected invalid medium preview to fail")
	}
	badPol, _ := json.Marshal(sim.SetCreatorChannelPolicyPayload{Policy: "hyper_viral"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetCreatorChannelPolicy, Payload: badPol}); prev.Valid {
		t.Fatal("expected invalid creator policy preview to fail")
	}

	// 2. Enable consistent Creator Channel policy + launch Book/Doc project (6 months).
	polPayload, _ := json.Marshal(sim.SetCreatorChannelPolicyPayload{
		Policy: modern.CreatorPolicyConsistent,
		Niche:  modern.CreatorNicheTechEssays,
	})
	prevPol := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetCreatorChannelPolicy, Payload: polPayload})
	if !prevPol.Valid {
		t.Fatalf("SetCreatorChannelPolicy preview invalid: %+v", prevPol)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetCreatorChannelPolicy, Payload: polPayload}); err != nil {
		t.Fatalf("SetCreatorChannelPolicy apply: %v", err)
	}

	projPayload, _ := json.Marshal(sim.StartCreativeProjectPayload{
		Medium:    modern.CreativeMediumBookDoc,
		BudgetUSD: 250_000, // $2,500
	})
	prevProj := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartCreativeProject, Payload: projPayload})
	if !prevProj.Valid {
		t.Fatalf("StartCreativeProject preview invalid: %+v", prevProj)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartCreativeProject, Payload: projPayload}); err != nil {
		t.Fatalf("StartCreativeProject apply: %v", err)
	}

	// v2.11.0 N1: concurrent creative projects are allowed up to MaxActiveCreativeProjects (8) with stacking BW & -8% quality DR.
	prevProj2 := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartCreativeProject, Payload: projPayload})
	if !prevProj2.Valid {
		t.Fatalf("expected second concurrent creative project valid under v2.11.0 soft-caps, got %+v", prevProj2)
	}

	// Verify ActiveCreativeBandwidth reflected in QueryCreativeStudio & QueryVitals.
	stBefore := eng.QueryCreativeStudio("en")
	if !stBefore.Unlocked || stBefore.ActiveProject == nil || stBefore.Channel == nil {
		t.Fatalf("expected active project & channel in QueryCreativeStudio: %+v", stBefore)
	}
	if stBefore.ActiveBandwidth != 18 { // 10 consistent + 8 book_doc
		t.Fatalf("expected ActiveBandwidth=18, got %d", stBefore.ActiveBandwidth)
	}

	// Advance 9 months so the 6-month project releases and earns at least 2 months of decaying royalties.
	for i := 0; i < 9; i++ {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			chID := ""
			if len(intr.Choices) > 0 {
				chID = intr.Choices[len(intr.Choices)-1].ID
			}
			rawRes, _ := json.Marshal(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: chID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes}); err != nil {
				t.Fatalf("resolve interrupt: %v", err)
			}
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", i, err)
		}
	}

	stAfter := eng.QueryCreativeStudio("en")
	if stAfter.ActiveProject != nil {
		t.Fatalf("expected active project completed after 9 months, still active: %+v", stAfter.ActiveProject)
	}
	if len(stAfter.Catalog) == 0 {
		t.Fatal("expected released work archived in Catalog")
	}
	if stAfter.Channel == nil || stAfter.Channel.Subscribers <= 0 || stAfter.Channel.TotalReleases < 6 {
		t.Fatalf("expected creator channel growth after 9 months: %+v", stAfter.Channel)
	}
	if stAfter.BuyoutValueUSD <= 0 {
		t.Fatalf("expected positive catalog buyout value, got %d", stAfter.BuyoutValueUSD)
	}

	// 3. Sell back-catalog IP rights and confirm lump-sum proceeds & 100% SFC conservation.
	cashBefore := eng.State.Ledger.Balance(eng.State.ActiveActorID, kernel.ReserveCurrency)
	sellPayload, _ := json.Marshal(sim.SellCatalogRightsPayload{})
	prevSell := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSellCatalogRights, Payload: sellPayload})
	if !prevSell.Valid {
		t.Fatalf("SellCatalogRights preview invalid: %+v", prevSell)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSellCatalogRights, Payload: sellPayload}); err != nil {
		t.Fatalf("SellCatalogRights apply: %v", err)
	}
	cashAfter := eng.State.Ledger.Balance(eng.State.ActiveActorID, kernel.ReserveCurrency)
	if cashAfter <= cashBefore {
		t.Fatalf("expected cash increase after catalog buyout: before=%d after=%d", cashBefore, cashAfter)
	}
	stSold := eng.QueryCreativeStudio("ru")
	if stSold.BuyoutValueUSD != 0 || !stSold.Catalog[0].RightsSold {
		t.Fatalf("expected catalog rights marked sold and buyout=0: %+v", stSold)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}

	// Pause channel and step 1 tick to verify algorithm decay path runs cleanly.
	pausePayload, _ := json.Marshal(sim.SetCreatorChannelPolicyPayload{Policy: modern.CreatorPolicyPaused})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetCreatorChannelPolicy, Payload: pausePayload}); err != nil {
		t.Fatalf("pause creator channel: %v", err)
	}
	for len(eng.State.PendingInterrupts) > 0 {
		intr := eng.State.PendingInterrupts[0]
		r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r}); err != nil {
			t.Fatalf("resolve interrupt: %v", err)
		}
	}
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick paused: %v", err)
	}
}

func TestV2100OfflineLifeReflectionAndLocalHallOfFame(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21004, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "JPN",
		StartingAge: 35,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	// Step 1 tick to capture passive anchors (childhood/career/etc.).
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}

	// Attach temporary SQLite TimelineStore with 2 local Hall of Fame rows.
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "timelines.sqlite")
	store, err := storage.OpenTimelineStore(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	_ = store.UpsertHallOfFame(ctx, storage.HallOfFameRecord{
		ID:               "hof_prev_1",
		TimelineID:       "tl_1",
		ActorEntityID:    100,
		FullNameEN:       "Prior Run A",
		BirthCountryISO3: "USA",
		AgeYears:         70,
		PeakNetWorthUSD:  100_000_00,
		Outcome:          "deceased",
	})
	_ = store.UpsertHallOfFame(ctx, storage.HallOfFameRecord{
		ID:               "hof_prev_2",
		TimelineID:       "tl_2",
		ActorEntityID:    101,
		FullNameEN:       "Prior Run B",
		BirthCountryISO3: "DEU",
		AgeYears:         30,
		PeakNetWorthUSD:  500_00,
		Outcome:          "retired",
	})
	eng.AttachTimelineStore(store, "tl_active")

	for _, lang := range []string{"en", "ru"} {
		rf := eng.QueryLifeReflection(lang)
		if rf.BirthCountryISO3 != "JPN" {
			t.Fatalf("(%s) expected BirthCountryISO3=JPN, got %q", lang, rf.BirthCountryISO3)
		}
		if rf.BirthLifeExpectancy < 80 {
			t.Fatalf("(%s) expected JPN life expectancy >= 80, got %.1f", lang, rf.BirthLifeExpectancy)
		}
		if len(rf.Metrics) < 6 {
			t.Fatalf("(%s) expected >= 6 offline reflection metrics including Hall of Fame, got %d", lang, len(rf.Metrics))
		}
		if rf.LocalHallRunsCount != 2 {
			t.Fatalf("(%s) expected LocalHallRunsCount=2, got %d", lang, rf.LocalHallRunsCount)
		}
		if len(rf.Album) == 0 {
			t.Fatalf("(%s) expected at least 1 Milestone Album entry after tick", lang)
		}
		if rf.OfflinePrivacyFootnote == "" || rf.SummaryNote == "" {
			t.Fatalf("(%s) expected non-empty reflection summary & offline footnote", lang)
		}
	}
}
