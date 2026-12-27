package sim

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapReconcilersErrorsAndStoryletHooks(t *testing.T) {
	t.Parallel()

	t.Run("reconcile_health_items_and_housing_on_load", func(t *testing.T) {
		t.Parallel()
		// Nil engine guards.
		var nilEng *Engine
		nilEng.reconcileCountriesForHealthOnLoad("0.1.0")
		nilEng.reconcileOwnedItemsOnLoad("0.1.0")
		nilEng.reconcileHousingAndLoansOnLoad("0.1.0")

		eng := newV450AutopilotEngine(t, 45250, 28, 1_000_000_00)
		ws := eng.State

		// Zero out health metadata on active countries and SimLOD countries to trigger full backfill.
		for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
			if cEnt := ws.Entities.Get(cid); cEnt != nil {
				if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); ok {
					cc.Region = ""
					cc.IllnessRiskMult = 0
					cc.HealthcareRegime = ""
					cc.HealthcareOOPShare = 0
					cc.PaidSickTier = ""
					cc.TobaccoPrev = 0
					cc.AUDPrev = 0
					_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, cc)
				}
			}
		}
		// Also seed a SimLOD pool entity with zeroed health fields so the SimLOD reconciliation loop runs.
		lodPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:simlod_world", Alive: true})
		_ = kernel.SetComponent(lodPool, eng.Components, modern.CompSimLOD, modern.SimLODComponent{
			Countries: []modern.SimLODCountry{
				{ISO3: "FRA", GDPPerCapitaUSD: 44_000, LifeExpectancy: 82.5},
			},
		})
		for _, pid := range ws.Entities.ByKind(kernel.KindPool) {
			if pEnt := ws.Entities.Get(pid); pEnt != nil && pEnt.DefID == "modern:simlod_world" {
				if lod, ok, _ := kernel.GetComponent[modern.SimLODComponent](pEnt, eng.Components, modern.CompSimLOD); ok {
					for i := range lod.Countries {
						lod.Countries[i].Region = ""
						lod.Countries[i].IllnessRiskMult = 0
						lod.Countries[i].HealthcareRegime = ""
						lod.Countries[i].HealthcareOOPShare = 0
						lod.Countries[i].PaidSickTier = ""
						lod.Countries[i].TobaccoPrev = 0
						lod.Countries[i].AUDPrev = 0
					}
					_ = kernel.SetComponent(pEnt, eng.Components, modern.CompSimLOD, lod)
				}
			}
		}

		eng.reconcileCountriesForHealthOnLoad("0.10.0")
		lodAfter, okLOD, _ := kernel.GetComponent[modern.SimLODComponent](lodPool, eng.Components, modern.CompSimLOD)
		if !okLOD || len(lodAfter.Countries) == 0 || lodAfter.Countries[0].HealthcareRegime == "" || lodAfter.Countries[0].PaidSickTier == "" || lodAfter.Countries[0].IllnessRiskMult <= 0 {
			t.Fatalf("SimLOD country health fields not reconciled: %+v", lodAfter)
		}
		for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
			cEnt := ws.Entities.Get(cid)
			cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
			if cc.HealthcareRegime == "" || cc.PaidSickTier == "" || cc.IllnessRiskMult <= 0 {
				t.Fatalf("country %s health fields not reconciled: %+v", cc.ISO3, cc)
			}
		}

		// Legacy owned item & housing/loan load reconcilers.
		actor := ws.Entities.Get(ws.ActiveActorID)
		for defID := range eng.Bundle.Items {
			it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: defID, Alive: true})
			_ = kernel.SetComponent(it, eng.Components, modern.CompItem, modern.ItemComponent{DefID: defID})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns})
			break
		}
		eng.reconcileOwnedItemsOnLoad("0.1.0")
		eng.reconcileHousingAndLoansOnLoad("0.1.0")
	})

	t.Run("resolve_legacy_error_ref_all_branches", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45251, 26, 500_000_00)
		var sampleItemID string
		for id := range eng.Bundle.Items {
			sampleItemID = id
			break
		}
		cases := []struct {
			msg     string
			wantKey string
		}{
			{"minimum 25% down payment required", "modern.err.cmd.down_payment_pct"},
			{"minimum % down payment required", "modern.err.cmd.down_payment_20"},
			{"insufficient funds for item \"" + sampleItemID + "\"", "modern.err.no_cash.item_named"},
			{"insufficient funds for item ", "modern.err.no_cash.item_generic"},
			{"insufficient funds for tuition ($12,000)", "modern.err.no_cash.tuition_amt"},
			{"insufficient funds for tuition", "modern.err.no_cash.tuition"},
			{"insufficient funds for business seed capital ($50,000 required)", "modern.err.no_cash.seed_amt"},
			{"insufficient funds for business seed capital", "modern.err.no_cash.seed"},
			{"seed capital must be at least $25,000", "modern.err.cmd.biz_min_seed"},
			{"seed capital must be at least ", "modern.err.cmd.spinout_min_seed"},
			{"requires degree \"bachelors\"", "modern.err.cmd.requires_degree_named"},
			{"requires degree ", "modern.err.cmd.requires_degree_generic"},
			{"requires regulated faculty \"medicine_clinical\"", "modern.err.cmd.requires_faculty_named"},
			{"requires regulated faculty ", "modern.err.cmd.requires_faculty_generic"},
			{"prerequisite degree \"bachelors\" required", "modern.err.cmd.prereq_degree_named"},
			{"prerequisite degree required", "modern.err.cmd.prereq_degree_generic"},
			{"entry restricted or re-entry ban active for DEU", "modern.err.cmd.entry_restricted_country"},
			{"requires valid visa or free-movement rights for JPN", "modern.err.cmd.visa_required_country"},
			{"visa_banned_or_sanctioned IRN", "modern.err.cmd.visa_banned_country"},
		}
		for _, tc := range cases {
			ref, ok := resolveLegacyErrorRef(eng, "en", tc.msg)
			if !ok || ref.Key != tc.wantKey {
				t.Fatalf("resolveLegacyErrorRef(%q) = (%q, %v), want (%q, true)", tc.msg, ref.Key, ok, tc.wantKey)
			}
		}
	})

	t.Run("apply_storylet_extended_hooks_full_matrix", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45252, 30, 1_500_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: eng.Components}

		// Nil guards.
		eng.applyStoryletExtendedHooks(nil, actor, &modern.StoryletChoiceDef{})
		eng.applyStoryletExtendedHooks(ctx, nil, &modern.StoryletChoiceDef{})

		// Attach property, business, and friend relation so every hook mutates real entities.
		propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:hook", Alive: true})
		_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Condition: 0,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns})

		bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:hook", Alive: true})
		_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Productivity: 0, PlayerOwned: true,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns})

		frEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:hook_fr", Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: frEnt.ID, Kind: kernel.RelFriend, Strength: 60})

		// Pick a critical storylet ID from Bundle to test both delayed and immediate critical chaining.
		var critStoryID string
		for sid, st := range eng.Bundle.Storylets {
			if st.Critical && len(st.Choices) > 0 {
				critStoryID = sid
				break
			}
		}

		// 1. Seed secret, adjust property/business/relation, add tag, emit relief shock, schedule delayed chain.
		eng.applyStoryletExtendedHooks(ctx, actor, &modern.StoryletChoiceDef{
			RelStrengthDelta:       5,
			EmitReliefShock:        "holiday_break",
			PropertyConditionDelta: -10,
			BusinessProdDelta:      0.2,
			SeedSecretKind:         modern.SecretKindAccountingFraud,
			SecretEvidenceDelta:    15,
			AddTags:                []string{"tag_keep", "tag_remove"},
			ChainStoryletID:        critStoryID,
			ChainDelayTicks:        3,
		})
		if !actor.Tags["tag_keep"] || !actor.Tags["tag_remove"] {
			t.Fatalf("expected AddTags applied, got %+v", actor.Tags)
		}
		propAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, eng.Components, modern.CompProperty)
		if propAfter.Condition != 90 {
			t.Fatalf("expected property condition 90, got %.1f", propAfter.Condition)
		}
		bizAfter, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
		if bizAfter.Productivity <= 1.0 {
			t.Fatalf("expected business productivity > 1.0, got %.2f", bizAfter.Productivity)
		}

		// 2. Evidence delta without SeedSecretKind, RemoveTags, and immediate critical chain + dedupe.
		eng.applyStoryletExtendedHooks(ctx, actor, &modern.StoryletChoiceDef{
			SecretEvidenceDelta: 10,
			RemoveTags:          []string{"tag_remove"},
			ChainStoryletID:     critStoryID,
			ChainDelayTicks:     0,
		})
		if actor.Tags["tag_remove"] {
			t.Fatal("expected tag_remove removed")
		}
		// Calling a second time must deduplicate already-pending critical interrupt.
		prevLen := len(ws.PendingInterrupts)
		eng.applyStoryletExtendedHooks(ctx, actor, &modern.StoryletChoiceDef{
			ChainStoryletID: critStoryID,
			ChainDelayTicks: 0,
		})
		if len(ws.PendingInterrupts) != prevLen {
			t.Fatalf("expected duplicate critical chain ignored, pending went %d -> %d", prevLen, len(ws.PendingInterrupts))
		}
	})
}

func TestV450GapRunlogMigrationAndReplayVerification(t *testing.T) {
	t.Parallel()

	t.Run("runlog_and_legacy_store_migration", func(t *testing.T) {
		t.Parallel()
		tmp := t.TempDir()

		// Path helpers & nil RunLogger safety.
		if DefaultDataDir() == "" || LegacyDefaultDataDir() == "" || DefaultRunLogPath() == "" || DefaultPacksDir() == "" {
			t.Fatal("expected non-empty default XDG paths")
		}
		var nilLog *RunLogger
		if nilLog.Path() != "" || nilLog.Close() != nil {
			t.Fatal("expected safe nil RunLogger Path/Close")
		}
		logPath := filepath.Join(tmp, "logs", "test.log")
		rl, err := OpenRunLogger(logPath)
		if err != nil || rl.Path() != logPath {
			t.Fatalf("OpenRunLogger failed: rl=%v err=%v", rl, err)
		}
		if err := rl.Close(); err != nil {
			t.Fatalf("RunLogger.Close failed: %v", err)
		}

		// MigrateLegacyTimelineStoreIfNeeded edge cases: empty/same dirs, missing legacy, legacy is dir, valid migration + WAL, already exists.
		if migrated, err := MigrateLegacyTimelineStoreIfNeeded("", tmp); migrated || err != nil {
			t.Fatalf("empty primary should no-op, got %v %v", migrated, err)
		}
		if migrated, err := MigrateLegacyTimelineStoreIfNeeded(tmp, tmp); migrated || err != nil {
			t.Fatalf("same dir should no-op, got %v %v", migrated, err)
		}
		primary := filepath.Join(tmp, "primary")
		legacy := filepath.Join(tmp, "legacy")
		if migrated, err := MigrateLegacyTimelineStoreIfNeeded(primary, legacy); migrated || err != nil {
			t.Fatalf("missing legacy should no-op, got %v %v", migrated, err)
		}

		// Legacy DB is a directory -> no-op.
		legacyDB := filepath.Join(legacy, "state", "timelines.sqlite")
		if err := os.MkdirAll(legacyDB, 0o750); err != nil {
			t.Fatal(err)
		}
		if migrated, err := MigrateLegacyTimelineStoreIfNeeded(primary, legacy); migrated || err != nil {
			t.Fatalf("legacy dir should no-op, got %v %v", migrated, err)
		}
		_ = os.RemoveAll(legacyDB)

		// Valid legacy DB + WAL migration.
		if err := os.WriteFile(legacyDB, []byte("sqlite-bytes"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(legacyDB+"-wal", []byte("wal-bytes"), 0o600); err != nil {
			t.Fatal(err)
		}
		if migrated, err := MigrateLegacyTimelineStoreIfNeeded(primary, legacy); !migrated || err != nil {
			t.Fatalf("expected successful migration, got migrated=%v err=%v", migrated, err)
		}
		// Second call when primary exists must be a no-op.
		if migrated, err := MigrateLegacyTimelineStoreIfNeeded(primary, legacy); migrated || err != nil {
			t.Fatalf("expected no-op when primary already exists, got migrated=%v err=%v", migrated, err)
		}

		// copyFileAtomicReadOnly error paths: missing src, exceeds maxBytes.
		if err := copyFileAtomicReadOnly(filepath.Join(tmp, "missing.db"), filepath.Join(tmp, "out.db"), 1024); err == nil {
			t.Fatal("expected error copying missing source")
		}
		if err := copyFileAtomicReadOnly(legacyDB, filepath.Join(tmp, "too_big.db"), 4); err == nil {
			t.Fatal("expected error when source exceeds maxBytes")
		}
	})

	t.Run("replay_verify_errors_and_export_from_timeline", func(t *testing.T) {
		t.Parallel()
		packCfg := PackLoadConfig{}
		eng := newV450AutopilotEngine(t, 45253, 25, 1_000_000_00)
		validHash := eng.Bundle.SimPackHash()

		// VerifyReplay validation matrix covering every defensive guard.
		badBundles := []ReplayBundle{
			{FormatVersion: 999, Seed: 1, SimPackHash: validHash},
			{FormatVersion: ReplayFormatVersion, Seed: 0, SimPackHash: validHash},
			{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: ""},
			{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: validHash, TargetTick: -1},
			{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: validHash, TargetTick: kernel.Tick(MaxReplayVerifyTicks + 1)},
			{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: validHash, Commands: []ReplayCommandRecord{{Seq: 1, Tick: -1}}},
			{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: validHash, Commands: []ReplayCommandRecord{{Seq: 1, Tick: kernel.Tick(MaxReplayVerifyTicks + 1)}}},
			{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: validHash, Commands: []ReplayCommandRecord{{Seq: 1, Tick: 5}, {Seq: 2, Tick: 2}}},
			{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: validHash, Commands: []ReplayCommandRecord{{Seq: 1, Tick: 1, TicksAdvance: -1}}},
			{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: validHash, Commands: []ReplayCommandRecord{{Seq: 1, Tick: 1, TicksAdvance: MaxReplayVerifyTicks + 1}}},
			{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: validHash, Commands: []ReplayCommandRecord{{Seq: 1, Tick: 1, Envelope: kernel.CommandEnvelope{Type: "advance", Payload: json.RawMessage(`{"ticks":-5}`)}}}},
			{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: validHash, Commands: []ReplayCommandRecord{{Seq: 1, Tick: 1, Envelope: kernel.CommandEnvelope{Type: "advance", Payload: json.RawMessage(`{"ticks":9999999}`)}}}},
			{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: validHash, ChallengeCode: "INVALID-CHALLENGE"},
			{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: "wrong_pack_hash"},
			{FormatVersion: ReplayFormatVersion, Seed: 45253, SimPackHash: validHash, Launch: DefaultLaunchOptions(), Commands: []ReplayCommandRecord{{Seq: 1, Tick: 0, Envelope: kernel.CommandEnvelope{Type: "unknown_cmd_xyz"}}}},
		}
		for i, b := range badBundles {
			if _, err := VerifyReplay(b, packCfg); err == nil {
				t.Fatalf("badBundle[%d] expected VerifyReplay error", i)
			}
		}

		// ExportReplayFromTimeline: nil archive, missing timeline, and valid child branch inheriting parent launch options.
		ctx := context.Background()
		if _, err := ExportReplayFromTimeline(ctx, nil, "tl1", packCfg); err == nil {
			t.Fatal("expected error for nil archive")
		}
		archive, err := OpenTimelineArchive(ctx, t.TempDir())
		if err != nil {
			t.Fatalf("OpenTimelineArchive: %v", err)
		}
		t.Cleanup(func() { _ = archive.Close() })
		if _, err := ExportReplayFromTimeline(ctx, archive, "missing_tl", packCfg); err == nil {
			t.Fatal("expected error for missing timeline")
		}

		// Create parent timeline with launch options & child timeline without launch options + advance/focus commands.
		snapBytes, err := eng.EncodeSnapshot()
		if err != nil {
			t.Fatalf("EncodeSnapshot: %v", err)
		}
		launchJSON, _ := json.Marshal(LaunchOptions{Mode: LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 25, StartingCashUSD: 100_000_00})
		parentMeta := TimelineMeta{
			ID: "tl_parent", Name: "Parent", Seed: 45253, PackSimHash: validHash, LaunchOptionsJSON: string(launchJSON),
		}
		if err := archive.CreateTimeline(ctx, parentMeta, snapBytes); err != nil {
			t.Fatalf("CreateTimeline parent: %v", err)
		}
		childMeta := TimelineMeta{
			ID: "tl_child", Name: "Child", ParentID: "tl_parent", Seed: 45253, PackSimHash: validHash,
		}
		if err := archive.CreateTimeline(ctx, childMeta, snapBytes); err != nil {
			t.Fatalf("CreateTimeline child: %v", err)
		}
		rawFoc, _ := MarshalPayload(SetFocusPayload{Focus: kernel.FocusGrindCareer})
		if err := archive.RecordTurn(ctx, "tl_child", TurnBatch{
			Commands: []kernel.CommandEnvelope{
				{SeqNo: 1, Type: "advance", Tick: 0, Payload: json.RawMessage(`{"ticks":1}`)},
				{SeqNo: 2, Type: CmdSetFocus, Tick: 1, Payload: rawFoc},
			},
		}); err != nil {
			t.Fatalf("RecordTurn: %v", err)
		}

		bundle, err := ExportReplayFromTimeline(ctx, archive, "tl_child", packCfg)
		if err != nil {
			t.Fatalf("ExportReplayFromTimeline child failed: %v", err)
		}
		if bundle.Launch.StartingAge != 25 || bundle.Seed != 45253 {
			t.Fatalf("expected child replay to inherit parent launch options (age 25, seed 45253), got %+v", bundle.Launch)
		}
	})
}
