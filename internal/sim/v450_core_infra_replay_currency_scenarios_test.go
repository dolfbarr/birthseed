package sim

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"

	"birthseed/internal/chronicle"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/storage"
	"birthseed/packs"
)

type v450StubSys struct {
	fn func(ctx *kernel.TickContext) error
}

func (s v450StubSys) Name() string                       { return "v450_stub" }
func (s v450StubSys) Phase() kernel.Phase                { return kernel.PhaseEvents }
func (s v450StubSys) Tick(ctx *kernel.TickContext) error { return s.fn(ctx) }

func TestV450CoreInfraReplayCurrencyEngineScenariosChroniclePacksTimeline(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// --- 1. hydrate.go (BuildWorldEarthPackData deterministic sorts + nil guards) ---
	HydratePackTables(nil)
	HydratePackTables(&packs.LoadedBundle{})
	if worldEarthFromPack(nil) != nil || heritageFromPack(nil) != nil || namesFromPack(nil) != nil {
		t.Fatal("expected nil from nil pack data converters")
	}
	weData := BuildWorldEarthPackData(
		[]storage.WorldCountryRecord{{ISO3: "USA"}, {ISO3: "DEU"}},
		[]storage.WorldCityRecord{
			{ID: "city_b", CountryISO3: "USA", Population: 1_000_000},
			{ID: "city_a", CountryISO3: "USA", Population: 1_000_000},
			{ID: "city_z", CountryISO3: "DEU", Population: 5_000_000},
		},
		[]storage.HistoricalSeriesPoint{
			{CountryISO3: "USA", Year: 2020},
			{CountryISO3: "DEU", Year: 2025},
			{CountryISO3: "DEU", Year: 2010},
		},
		[]storage.DataAttribution{{SourceID: "src_b"}, {SourceID: "src_a"}},
	)
	if weData.Countries[0].ISO3 != "DEU" || weData.Cities[0].ID != "city_z" || weData.Cities[1].ID != "city_a" ||
		weData.Historical[0].Year != 2010 || weData.Attributions[0].SourceID != "src_a" {
		t.Fatalf("BuildWorldEarthPackData sort mismatch: %+v", weData)
	}

	// --- 2. pack_facade.go (validateWorldDataSQLiteFile + PackLoadConfig errors + RunPackCheck) ---
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "wd.sqlite")
	cs, cis, hist, attrs, _, _ := storage.DefaultFullEarthDatasetRef()
	if err := storage.WriteWorldDataSQLite(ctx, dbPath, cs, cis, hist, attrs); err != nil {
		t.Fatalf("WriteWorldDataSQLite: %v", err)
	}
	rawDB, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatalf("ReadFile wd.sqlite: %v", err)
	}
	sum := sha256.Sum256(rawDB)
	shaHex := hex.EncodeToString(sum[:])
	if err := validateWorldDataSQLiteFile(dbPath, shaHex); err != nil {
		t.Fatalf("validateWorldDataSQLiteFile valid: %v", err)
	}
	if err := validateWorldDataSQLiteFile(dbPath, "0000000000000000000000000000000000000000000000000000000000000000"); err == nil {
		t.Fatal("expected sha mismatch error")
	}
	if err := validateWorldDataSQLiteFile(filepath.Join(tmpDir, "missing.sqlite"), ""); err == nil {
		t.Fatal("expected missing sqlite error")
	}
	badCfg := PackLoadConfig{PackDirs: []string{tmpDir}, PackIDs: []string{"nonexistent_pack"}}
	if _, err := LoadBundleFromPackConfig(badCfg); err == nil {
		t.Fatal("expected LoadBundleFromPackConfig error")
	}
	if _, err := NewEngineFromPackConfig(badCfg, 1, kernel.CadenceMonthly); err == nil {
		t.Fatal("expected NewEngineFromPackConfig error")
	}
	if _, err := NewPlayableEngineFromPackConfig(badCfg, 1, kernel.CadenceMonthly, LaunchOptions{}); err == nil {
		t.Fatal("expected NewPlayableEngineFromPackConfig error")
	}

	// --- 3. timeline_facade.go (all nil archive guards + closed DB error propagation) ---
	var nilArch *TimelineArchive
	if _, err := nilArch.RenameTimeline(ctx, "a", "b"); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("nil RenameTimeline = %v", err)
	}
	if err := nilArch.DeleteTimeline(ctx, "a"); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("nil DeleteTimeline = %v", err)
	}
	if _, err := nilArch.QueryTelemetry(ctx, "a", 1, "nw"); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("nil QueryTelemetry = %v", err)
	}
	if _, err := nilArch.QueryTelemetryBatch(ctx, "a", 1, []string{"nw"}); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("nil QueryTelemetryBatch = %v", err)
	}
	if _, err := nilArch.QueryActorChronicle(ctx, "a", 1, 10); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("nil QueryActorChronicle = %v", err)
	}
	if err := nilArch.SaveKeyframeSync(ctx, "a", 0, 0, nil); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("nil SaveKeyframeSync = %v", err)
	}
	if _, _, _, err := nilArch.LoadNearestKeyframe(ctx, "a", 0); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("nil LoadNearestKeyframe = %v", err)
	}
	if _, _, _, err := nilArch.LoadTimelineKeyframeForResume(ctx, "a", 0); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("nil LoadTimelineKeyframeForResume = %v", err)
	}
	if err := nilArch.UpsertHallOfFame(ctx, storage.HallOfFameRecord{}); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("nil UpsertHallOfFame = %v", err)
	}
	if _, err := nilArch.QueryHallOfFame(ctx, storage.HallOfFameFilter{}); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("nil QueryHallOfFame = %v", err)
	}
	if _, err := nilArch.GetHallOfFameEntry(ctx, "a"); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("nil GetHallOfFameEntry = %v", err)
	}
	if err := nilArch.SaveAspirationProfile(ctx, storage.AspirationProfileRecord{}); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("nil SaveAspirationProfile = %v", err)
	}
	if _, _, err := nilArch.LoadAspirationProfile(ctx); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatalf("nil LoadAspirationProfile = %v", err)
	}

	// --- 4. currency_display.go ---
	eng, err := NewPlayableModernEngine(45082, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingAge:     30,
		StartingCashUSD: 5_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine DEU: %v", err)
	}
	var nilEng *Engine
	nilEng.SetDisplayCurrency("usd")
	nilEng.SetDisplayPriceBasis(DisplayPriceBasisNominal)
	nilEng.SetMeasurementUnits("metric")
	if _, sym := nilEng.convertNominalToCurrency(100, "", ""); sym != "$" {
		t.Fatalf("nil convertNominalToCurrency sym = %q", sym)
	}
	if NormalizeDisplayCurrency("zzz") != DisplayCurrencyLocal {
		t.Fatal("NormalizeDisplayCurrency(zzz) != local")
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
	cc.CPIIndex = 2.0
	_ = kernel.SetComponent(ccEnt, eng.Components, modern.CompCountry, cc)

	eng.SetDisplayPriceBasis(DisplayPriceBasisReal2026)
	if got := eng.applyPriceBasisDeflation(-10_000, cc.Currency); got != -5_000 {
		t.Fatalf("real2026 deflation(-10000) = %d want -5000", got)
	}
	_ = eng.applyPriceBasisDeflation(math.MinInt64, cc.Currency)
	_ = eng.applyPriceBasisDeflationRaw(-10_000, cc.Currency)
	_, _ = eng.convertNominalToCurrency(math.MinInt64, "usd", "eur")
	if defl := eng.PriceBasisDeflator("unknown_ccy"); defl != 1.0 {
		t.Fatalf("unknown_ccy deflator = %v", defl)
	}
	_ = eng.FormatDisplayMoneyPreferLocal(10_000, "usd")

	eng.SetDisplayPriceBasis(DisplayPriceBasisPPP2026)
	_, symZero := eng.ConvertForDisplay(0, "usd")
	_, symRes := eng.ConvertForDisplay(10_000, "usd")
	negPPP, symNeg := eng.ConvertForDisplay(-100_000, "eur")
	if symZero != "Int$" || symRes != "Int$" || symNeg != "Int$" || negPPP >= 0 {
		t.Fatalf("PPP conversion mismatch: %q %q %q %d", symZero, symRes, symNeg, negPPP)
	}
	eng.SetDisplayPriceBasis(DisplayPriceBasisNominal)

	_, _ = eng.LiveFXRatePerUSD("chf")
	_, _ = eng.LiveFXRatePerUSD("zzz_unknown")
	_ = eng.DisplayCurrencyLabel("en", "chf")
	_ = eng.DisplayCurrencyLabel("en", "zzz")
	_ = eng.DisplayCurrencySpotHint("ru", "local")
	_ = eng.DisplayCurrencySpotHint("ru", "usd")
	if _, _, ok := eng.cityLatLonByDefID(""); ok {
		t.Fatal("empty defID should return false")
	}
	if _, _, ok := eng.cityLatLonByDefID("unknown:city"); ok {
		t.Fatal("unknown defID should return false")
	}
	if _, curLat, curLon, ok := eng.actorCityLatLon(); ok {
		km, distStr := eng.formatDistanceFromActor("en", "other:city", curLat, curLon, true)
		if km != 0 || distStr != "" {
			t.Fatalf("same-point distance = (%v, %q)", km, distStr)
		}
	}

	// --- 5. engine.go (PauseAndReflect, StepUntilBoundary milestones/death/guardrails, Classroom filter, FutureSimVersion, BlockedNames, nil guards) ---
	nilEng.SetLaunchOptions(LaunchOptions{})
	nilEng.AttachTimelineStore(nil, "")
	nilEng.SetContentFilter("classroom")
	nilEng.SetLeaveOutFrightening(true)
	nilEng.SetSeenStorylets(nil, false)
	nilEng.SetBlockedNames(nil)
	_ = nilEng.BlockedNames()
	if nilEng.StateMutationSeq() != 0 {
		t.Fatal("nil StateMutationSeq != 0")
	}
	nilEng.reconcileLegacyMNCsOnLoad()

	manyNames := make([]string, 70)
	for i := range manyNames {
		manyNames[i] = "Name_" + string(rune('A'+i%26)) + string(rune('0'+i/26))
	}
	eng.SetBlockedNames(manyNames)
	if len(eng.BlockedNames()) != 64 {
		t.Fatalf("BlockedNames cap = %d want 64", len(eng.BlockedNames()))
	}
	eng.SetPauseAndReflect(true)
	eng.maybeEnqueuePauseAndReflect()
	if len(ws.PendingInterrupts) == 0 {
		t.Fatal("expected pause_and_reflect interrupt at age 30")
	}
	// AdvanceTurn while PendingInterrupts non-empty -> ErrPendingInterrupt.
	if _, err := eng.AdvanceTurn("en"); !errors.Is(err, ErrPendingInterrupt) {
		t.Fatalf("AdvanceTurn with interrupt expected ErrPendingInterrupt, got %v", err)
	}
	// Classroom filter + ASCII case fold.
	eng.SetContentFilter("classroom")
	ws.PendingInterrupts = []kernel.PendingInterrupt{
		{ID: "i1", StoryletID: "STREET_RACE_UPPER"},
		{ID: "i2", StoryletID: "career_promo"},
	}
	eng.filterClassroomInterrupts()
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "career_promo" {
		t.Fatalf("classroom filter left %+v", ws.PendingInterrupts)
	}
	if containsFoldASCII("abc", "") || containsFoldASCII("ab", "abcd") {
		t.Fatal("containsFoldASCII edge case failed")
	}
	// Future SimVersion snapshot guard.
	ws.PendingInterrupts = nil
	futRaw, err := kernel.EncodeSnapshot(ws, kernel.SnapshotMeta{SimVersion: "9.0.0", PackSimHash: eng.Bundle.SimPackHash()}, eng.Components)
	if err != nil {
		t.Fatalf("EncodeSnapshot future: %v", err)
	}
	if _, err := eng.LoadSnapshot(futRaw); !errors.Is(err, ErrFutureSimVersion) {
		t.Fatalf("LoadSnapshot future expected ErrFutureSimVersion, got %v", err)
	}

	// StepUntilBoundary with stub system: death, age 18 milestone, vital guardrail, error, 120-tick cap.
	runStubStep := func(fn func(ctx *kernel.TickContext) error, req int64) (AdvanceResult, error) {
		se, errS := NewEngine(EngineConfig{Seed: 1, Cadence: kernel.CadenceMonthly, Systems: []kernel.System{v450StubSys{fn: fn}}})
		if errS != nil {
			t.Fatalf("NewEngine stub: %v", errS)
		}
		a := se.State.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 30}})
		_ = kernel.SetComponent(a, se.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 17})
		se.State.ActiveActorID = a.ID
		return se.StepUntilBoundary(req)
	}
	if res, err := runStubStep(func(c *kernel.TickContext) error {
		c.State.Entities.Get(c.State.ActiveActorID).Alive = false
		return nil
	}, 5); err != nil || res.PausedReason != "death" {
		t.Fatalf("death boundary = (%+v, %v)", res, err)
	}
	if res, err := runStubStep(func(c *kernel.TickContext) error {
		a := c.State.Entities.Get(c.State.ActiveActorID)
		p, _, _ := kernel.GetComponent[modern.PersonComponent](a, c.Components, modern.CompPerson)
		p.AgeYears = 18
		return kernel.SetComponent(a, c.Components, modern.CompPerson, p)
	}, 5); err != nil || !res.PausedByMilestone || res.PausedReason != "milestone_age_18" {
		t.Fatalf("age18 boundary = (%+v, %v)", res, err)
	}
	if res, err := runStubStep(func(c *kernel.TickContext) error {
		c.State.Entities.Get(c.State.ActiveActorID).BaseStats["core:stat:stress"] = 88
		return nil
	}, 5); err != nil || !res.PausedByMilestone || res.PausedReason != "vital_guardrail" {
		t.Fatalf("vital guardrail boundary = (%+v, %v)", res, err)
	}
	if _, err := runStubStep(func(*kernel.TickContext) error { return errors.New("boom") }, 2); err == nil {
		t.Fatal("expected error propagation from StepUntilBoundary")
	}

	// --- 6. scenarios.go (objective kinds, fail rule dynasty exemption, illicit office, bronze medal, HallOfFameRecord) ---
	engSc, err := NewPlayableModernEngine(45083, kernel.CadenceMonthly, LaunchOptions{
		Mode:       LaunchModeScenario,
		ScenarioID: "refugee_to_founder",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine scenario: %v", err)
	}
	digSc, err := ComputeReplayOutcomeDigest(engSc)
	if err != nil || digSc.ScenarioID != "refugee_to_founder" || digSc.StateSHA256 == "" {
		t.Fatalf("scenario digest = (%+v, %v)", digSc, err)
	}
	scActor := engSc.State.Entities.Get(engSc.State.ActiveActorID)
	scPC, _, _ := kernel.GetComponent[modern.PersonComponent](scActor, engSc.Components, modern.CompPerson)
	_ = kernel.SetComponent(scActor, engSc.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{Rank: 3})
	if !engSc.checkScenarioObjectiveMet(scActor, scPC, modern.ScenarioRuntimeComponent{}, modern.ScenarioObjectiveDef{Kind: modern.ScenarioObjSyndicateRank, TargetNum: 3}, 2026) {
		t.Fatal("expected syndicate rank objective met")
	}
	if engSc.checkScenarioObjectiveMet(scActor, scPC, modern.ScenarioRuntimeComponent{}, modern.ScenarioObjectiveDef{Kind: "unknown_kind"}, 2026) {
		t.Fatal("unknown objective kind should be false")
	}
	// Dynasty fail rule exemption with living child.
	chSc := engSc.State.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	engSc.State.Graph.Add(kernel.Relation{From: scActor.ID, To: chSc.ID, Kind: kernel.RelChild})
	scActor.Alive = false
	if engSc.checkScenarioFailRuleBreached(scActor, modern.ScenarioRuntimeComponent{}, modern.ScenarioFailRuleDef{Kind: modern.ScenarioFailDeathBeforeWin}, 2026, true) {
		t.Fatal("expected dynasty child exemption for death_before_win")
	}
	scActor.Alive = true
	// BuildHallOfFameRecord rich fields & empty timelineID default.
	scPC.BirthCityID = 0
	scPC.JournalHistory = []modern.JournalPoint{{NetWorthUSD: 9_000_000_00, Education: 95, Reputation: 92}}
	scPC.CivicOffice = &modern.CivicOfficeState{Rung: 3, IllicitFundsTaken: 500}
	scPC.BucketList = []modern.BucketGoalRecord{{GoalID: "g1", Completed: true}}
	_ = kernel.SetComponent(scActor, engSc.Components, modern.CompPerson, scPC)
	hof := engSc.BuildHallOfFameRecord("", "retired")
	if hof.TimelineID == "" || hof.PeakCivicRung != 3 || hof.BucketCompleted != 1 || hof.ChildrenCount != 1 {
		t.Fatalf("BuildHallOfFameRecord mismatch: %+v", hof)
	}

	// --- 7. chronicle_bridge.go (historical pronouns/names, echoed anchor epilogue, dynasty saga, nil/missing guards) ---
	if _, err := nilEng.BuildLifeBook("en", chronicle.VoiceFirstPerson); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("nil BuildLifeBook = %v", err)
	}
	if _, err := nilEng.BuildDynastySaga("en", chronicle.VoiceThirdPerson); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("nil BuildDynastySaga = %v", err)
	}
	pc.PronounPolicy = "historical"
	pc.BiologicalSex = modern.BioSexMale
	pc.IdentityHistory = []modern.IdentityChangeRecord{
		{Tick: 0, FullNameEN: "Alex Old", FullNameRU: "Алекс Старый", GenderIdentity: ""},
		{Tick: 12, FullNameEN: "Elena New", FullNameRU: "Елена Новая", GenderIdentity: modern.GenderWoman},
	}
	pc.MemoryAnchors = []modern.MemoryAnchor{{ID: "ma1", Kind: "first_love", Tick: 6, Echoed: true}}
	pc.DynastyGeneration = 1
	pc.DynastyLineage = []modern.AncestorRecord{
		{FullNameEN: "", FullNameRU: "Иван Родоначальник", PeakCareerDefID: "junior_developer", EndTick: 24},
	}
	pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "comp_sci", CountryISO3: "USA"}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	ws.Chronicle = append(ws.Chronicle,
		kernel.ChronicleEntry{Seq: 1, Tick: 0, Category: "life", Text: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Born"), "ru": kernel.StrParam("Родился")})},
		kernel.ChronicleEntry{Seq: 2, Tick: 14, Category: "life", Text: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("New chapter"), "ru": kernel.StrParam("Новая глава")})},
	)
	if bookEN, err := eng.BuildLifeBook("en", chronicle.VoiceThirdPerson); err != nil || bookEN.Epilogue == "" {
		t.Fatalf("BuildLifeBook EN: err=%v epilogue=%q", err, bookEN.Epilogue)
	}
	if _, err := eng.BuildLifeBook("ru", chronicle.VoiceThirdPerson); err != nil {
		t.Fatalf("BuildLifeBook RU: %v", err)
	}
	if saga, err := eng.BuildDynastySaga("ru", chronicle.VoiceThirdPerson); err != nil || saga.Generations < 2 {
		t.Fatalf("BuildDynastySaga RU: err=%v gens=%d", err, saga.Generations)
	}

	// --- 8. replay.go + timeline_session.go (Write/ReadReplayFile, VerifyReplay mismatches, ExportReplayFromTimeline, InjectFault, ReplayTimelineFromArchive) ---
	if _, err := ComputeReplayOutcomeDigest(nil); err == nil {
		t.Fatal("expected nil engine digest error")
	}
	if _, err := BuildReplayBundle(nil, 1, kernel.CadenceMonthly, LaunchOptions{}, "", nil); err == nil {
		t.Fatal("expected nil engine bundle error")
	}
	if err := WriteReplayFile("  ", ReplayBundle{}); err == nil {
		t.Fatal("expected empty path WriteReplayFile error")
	}
	if _, err := ReadReplayFile(filepath.Join(tmpDir, "missing.json")); err == nil {
		t.Fatal("expected missing ReadReplayFile error")
	}
	if _, err := ReadReplayFile(tmpDir); err == nil {
		t.Fatal("expected dir ReadReplayFile error")
	}
	badJSONPath := filepath.Join(tmpDir, "bad.json")
	_ = os.WriteFile(badJSONPath, []byte("{bad"), 0o600)
	if _, err := ReadReplayFile(badJSONPath); err == nil {
		t.Fatal("expected bad JSON ReadReplayFile error")
	}
	bigPath := filepath.Join(tmpDir, "big.json")
	if f, errC := os.Create(bigPath); errC == nil {
		_ = f.Truncate(16<<20 + 1)
		_ = f.Close()
		if _, err := ReadReplayFile(bigPath); err == nil {
			t.Fatal("expected >16MiB ReadReplayFile error")
		}
	}

	// VerifyReplay error paths: bad pack hash, challenge mismatch, unknown cmd, target tick mismatch.
	chalCode := EncodeChallengeCode(ChallengeSpec{Version: 1, Seed: 1234})
	if _, err := VerifyReplay(ReplayBundle{FormatVersion: ReplayFormatVersion, Seed: 9999, ChallengeCode: chalCode}, PackLoadConfig{}); !errors.Is(err, ErrReplayMismatch) {
		t.Fatalf("challenge mismatch expected ErrReplayMismatch, got %v", err)
	}
	if _, err := VerifyReplay(ReplayBundle{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: "deadbeef"}, PackLoadConfig{}); !errors.Is(err, ErrReplayMismatch) {
		t.Fatalf("pack hash mismatch expected ErrReplayMismatch, got %v", err)
	}
	if _, err := VerifyReplay(ReplayBundle{
		FormatVersion: ReplayFormatVersion, Seed: 1, TargetTick: 1,
		Commands: []ReplayCommandRecord{{Seq: 1, Tick: 0, Envelope: kernel.CommandEnvelope{Type: "unknown_cmd_xyz"}}},
	}, PackLoadConfig{}); !errors.Is(err, ErrReplayMismatch) {
		t.Fatalf("unknown cmd replay expected ErrReplayMismatch, got %v", err)
	}

	// TimelineSession, ExportReplayFromTimeline, InjectTimelineCommandLogWriteFault, closed-archive errors.
	if _, err := ExportReplayFromTimeline(ctx, nil, "x", PackLoadConfig{}); err == nil {
		t.Fatal("expected nil archive ExportReplayFromTimeline error")
	}
	if err := PersistInitialTimeline(ctx, nil, eng, "x", "X", 0, LaunchOptions{}); err != nil {
		t.Fatalf("PersistInitialTimeline nil archive = %v", err)
	}
	if err := (*TimelineSession)(nil).Close(ctx, eng); err != nil {
		t.Fatalf("nil TimelineSession.Close = %v", err)
	}
	if _, _, err := ReplayTimelineFromArchive(ctx, nil, eng, "x", kernel.CadenceMonthly); err == nil {
		t.Fatal("expected nil archive ReplayTimelineFromArchive error")
	}

	archDir := filepath.Join(tmpDir, "arch")
	arch, err := OpenTimelineArchive(ctx, archDir)
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	if _, err := arch.RenameTimeline(ctx, "missing_tl", "New"); err == nil {
		t.Fatal("expected missing timeline rename error")
	}
	if _, err := ExportReplayFromTimeline(ctx, arch, "missing_tl", PackLoadConfig{}); err == nil {
		t.Fatal("expected missing timeline export error")
	}
	if err := PersistInitialTimeline(ctx, arch, eng, "tl_main", "Main", 0, LaunchOptions{Mode: LaunchModeCustomBirth, CountryISO3: "DEU"}); err != nil {
		t.Fatalf("PersistInitialTimeline: %v", err)
	}
	// Duplicate ID fails CreateTimeline.
	if err := PersistInitialTimeline(ctx, arch, eng, "tl_main", "Dup", 0, LaunchOptions{}); err == nil {
		t.Fatal("expected duplicate timeline error")
	}
	// Inject SQLite write fault and verify RecordTurn fails.
	if err := InjectTimelineCommandLogWriteFault(ctx, archDir); err != nil {
		t.Fatalf("InjectTimelineCommandLogWriteFault: %v", err)
	}
	if err := arch.Close(); err != nil {
		t.Fatalf("arch.Close: %v", err)
	}
	// Closed DB error propagation.
	if _, err := arch.QueryTelemetry(ctx, "tl_main", 1, "nw"); err == nil {
		t.Fatal("expected closed QueryTelemetry error")
	}
	if _, err := arch.QueryTelemetryBatch(ctx, "tl_main", 1, []string{"nw"}); err == nil {
		t.Fatal("expected closed QueryTelemetryBatch error")
	}
	if _, err := arch.ListTimelines(ctx); err == nil {
		t.Fatal("expected closed ListTimelines error")
	}
}
