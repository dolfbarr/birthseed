package sim

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func TestV450PlannedActionsReplayAndClientBoundaries(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(4571, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     26,
		StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// --- planned_actions.go ---
	if !IsImmediateOnlyCommand("sandbox_grant_cash") || !IsImmediateOnlyCommand(CmdSetFocus) || IsImmediateOnlyCommand(CmdChangeHousing) {
		t.Fatal("IsImmediateOnlyCommand mismatch")
	}
	var nilEng *Engine
	if nilEng.PlannedActionLeadMonths(kernel.CommandEnvelope{Type: CmdChangeHousing}) != 1 ||
		nilEng.relocationLeadMonths(0, "DEU") != 2 ||
		nilEng.QueryPlannedActions("en") != nil {
		t.Fatal("nil engine planned action fallbacks mismatch")
	}
	if _, err := nilEng.QueuePlannedAction("en", kernel.CommandEnvelope{}); err == nil {
		t.Fatal("nil engine QueuePlannedAction must fail")
	}
	if _, err := nilEng.CancelPlannedAction("en", "id"); err == nil {
		t.Fatal("nil engine CancelPlannedAction must fail")
	}

	// PlannedActionLeadMonths across housing, mortgage, license item, normal item, education, relocate (domestic/regional/cross-regional), promote_and_relocate.
	licRaw, _ := MarshalPayload(BuyItemPayload{ItemDefID: "drivers_license"})
	nonLicRaw, _ := MarshalPayload(BuyItemPayload{ItemDefID: "laptop_basic"})
	if eng.PlannedActionLeadMonths(kernel.CommandEnvelope{Type: CmdChangeHousing}) != 1 ||
		eng.PlannedActionLeadMonths(kernel.CommandEnvelope{Type: CmdTakeMortgage}) != 2 ||
		eng.PlannedActionLeadMonths(kernel.CommandEnvelope{Type: CmdBuyItem, Payload: licRaw}) != 2 ||
		eng.PlannedActionLeadMonths(kernel.CommandEnvelope{Type: CmdBuyItem, Payload: nonLicRaw}) != 1 ||
		eng.PlannedActionLeadMonths(kernel.CommandEnvelope{Type: CmdEnrollEducation}) != 1 ||
		eng.PlannedActionLeadMonths(kernel.CommandEnvelope{Type: CmdRelocate}) != 2 ||
		eng.PlannedActionLeadMonths(kernel.CommandEnvelope{Type: CmdPromoteAndRelocate}) != 2 {
		t.Fatal("PlannedActionLeadMonths base cases mismatch")
	}
	// Domestic, same-region, and cross-region relocation lead times.
	if eng.relocationLeadMonths(0, "USA") != 1 {
		t.Fatalf("same-country relocation lead = %d want 1", eng.relocationLeadMonths(0, "USA"))
	}
	if eng.relocationLeadMonths(0, "CAN") != 2 {
		t.Fatalf("same-region relocation lead = %d want 2", eng.relocationLeadMonths(0, "CAN"))
	}
	if eng.relocationLeadMonths(0, "DEU") != 3 {
		t.Fatalf("cross-region relocation lead = %d want 3", eng.relocationLeadMonths(0, "DEU"))
	}
	// Find a loaded non-US city to exercise TargetCityID resolution in relocationLeadMonths & plannedActionMetadata.
	var foreignCityID kernel.EntityID
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCity) {
		cEnt := eng.State.Entities.Get(cid)
		if cEnt == nil {
			continue
		}
		if ci, ok, _ := kernel.GetComponent[modern.CityComponent](cEnt, eng.Components, modern.CompCity); ok {
			if ci.CountryID != 0 {
				if ctyEnt := eng.State.Entities.Get(ci.CountryID); ctyEnt != nil {
					if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](ctyEnt, eng.Components, modern.CompCountry); okC && cc.ISO3 != "USA" {
						foreignCityID = cid
						break
					}
				}
			}
		}
	}
	if foreignCityID != 0 {
		relRaw, _ := MarshalPayload(RelocatePayload{TargetCityID: foreignCityID})
		if lead := eng.PlannedActionLeadMonths(kernel.CommandEnvelope{Type: CmdRelocate, Payload: relRaw}); lead < 2 {
			t.Fatalf("foreign loaded city lead = %d want >= 2", lead)
		}
		_, title, sub, tab := eng.plannedActionMetadata("en", kernel.CommandEnvelope{Type: CmdRelocate, Payload: relRaw})
		if title == "" || sub == "" || tab != "world:atlas" {
			t.Fatalf("relocate metadata mismatch: %q %q %q", title, sub, tab)
		}
	}
	// PromoteAndRelocate lead & metadata (both EN and RU).
	if eng.Bundle != nil && eng.Bundle.WorldEarth != nil && len(eng.Bundle.WorldEarth.Cities) > 0 {
		gcID := eng.Bundle.WorldEarth.Cities[0].ID
		prRaw, _ := MarshalPayload(PromoteAndRelocatePayload{GlobalCityID: gcID})
		_ = eng.PlannedActionLeadMonths(kernel.CommandEnvelope{Type: CmdPromoteAndRelocate, Payload: prRaw})
		_, _, subEN, tab := eng.plannedActionMetadata("en", kernel.CommandEnvelope{Type: CmdPromoteAndRelocate, Payload: prRaw})
		_, _, subRU, _ := eng.plannedActionMetadata("ru", kernel.CommandEnvelope{Type: CmdPromoteAndRelocate, Payload: prRaw})
		if subEN == "" || subRU == "" || tab != "world:atlas" {
			t.Fatalf("promote_and_relocate metadata mismatch: en=%q ru=%q tab=%q", subEN, subRU, tab)
		}
	}
	// plannedActionMetadata across education variants, housing, mortgage, buy_item, and default categories.
	eduSecRaw, _ := MarshalPayload(EnrollEducationPayload{Kind: "secondary_track", Track: "academic"})
	eduNightRaw, _ := MarshalPayload(EnrollEducationPayload{Kind: "night_school"})
	eduDegRaw, _ := MarshalPayload(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict"})
	housRaw, _ := MarshalPayload(ChangeHousingPayload{Mode: modern.HousingRent, Tier: "apartment_1br"})
	for _, env := range []kernel.CommandEnvelope{
		{Type: CmdChangeHousing, Payload: housRaw},
		{Type: CmdTakeMortgage},
		{Type: CmdBuyItem, Payload: licRaw},
		{Type: CmdBuyItem, Payload: nonLicRaw},
		{Type: CmdEnrollEducation, Payload: eduSecRaw},
		{Type: CmdEnrollEducation, Payload: eduNightRaw},
		{Type: CmdEnrollEducation, Payload: eduDegRaw},
		{Type: CmdStartBusiness},
		{Type: CmdApplyJob},
		{Type: CmdSocialAction},
		{Type: CmdDeclareCandidacy},
	} {
		_, title, _, tab := eng.plannedActionMetadata("en", env)
		if title == "" || tab == "" {
			t.Fatalf("plannedActionMetadata(%s) empty: title=%q tab=%q", env.Type, title, tab)
		}
	}

	// QueuePlannedAction error guards + happy path + duplicate guard + CancelPlannedAction + ApplyLoggedCommand.
	if _, err := eng.QueuePlannedAction("en", kernel.CommandEnvelope{}); err == nil {
		t.Fatal("empty command type must fail")
	}
	if _, err := eng.QueuePlannedAction("en", kernel.CommandEnvelope{Type: CmdSetFocus}); err == nil {
		t.Fatal("immediate-only command must fail QueuePlannedAction")
	}
	if _, err := eng.QueuePlannedAction("en", kernel.CommandEnvelope{Type: "unknown_cmd"}); err == nil {
		t.Fatal("invalid command must fail QueuePlannedAction")
	}
	if _, err := eng.CancelPlannedAction("en", ""); err == nil {
		t.Fatal("empty planned action ID must fail")
	}
	if _, err := eng.CancelPlannedAction("en", "missing_id"); err == nil {
		t.Fatal("missing planned action ID must fail")
	}

	// Queue a valid housing change via ApplyLoggedCommand(LogCmdQueueAction), verify QueryPlannedActions, duplicate guard, then cancel via ApplyLoggedCommand.
	qLogPayload, _ := json.Marshal(QueueActionLogPayload{Type: CmdChangeHousing, Payload: housRaw, Lang: "en"})
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: LogCmdQueueAction, Payload: qLogPayload}); err != nil {
		t.Fatalf("ApplyLoggedCommand(queue_action): %v", err)
	}
	queued := eng.QueryPlannedActions("en")
	if len(queued) != 1 || queued[0].CommandType != CmdChangeHousing || !queued[0].Cancellable {
		t.Fatalf("QueryPlannedActions = %+v", queued)
	}
	// Duplicate queue must be rejected.
	if _, err := eng.QueuePlannedAction("en", kernel.CommandEnvelope{Type: CmdChangeHousing, Payload: housRaw}); err == nil {
		t.Fatal("duplicate planned action must fail")
	}
	// Cancel via ApplyLoggedCommand.
	cLogPayload, _ := json.Marshal(CancelQueuedActionLogPayload{ID: queued[0].ID, Lang: "en"})
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: LogCmdCancelQueuedAction, Payload: cLogPayload}); err != nil {
		t.Fatalf("ApplyLoggedCommand(cancel): %v", err)
	}
	if len(eng.QueryPlannedActions("en")) != 0 {
		t.Fatal("expected 0 planned actions after cancel")
	}
	// Bad JSON payloads for ApplyLoggedCommand + no-op "" / "advance".
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: ""}); err != nil {
		t.Fatal("empty logged command must be no-op")
	}
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: "advance"}); err != nil {
		t.Fatal("advance logged command must be no-op")
	}
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: LogCmdQueueAction, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad queue_action JSON must fail")
	}
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: LogCmdCancelQueuedAction, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad cancel_queued_action JSON must fail")
	}

	// drainDuePlannedActions: 1 valid due action, 1 failing due action (records skipped chronicle), 1 future action, plus interrupt pause FIFO preservation.
	eng.State.PlannedActions = []kernel.PlannedAction{
		{ID: "p_ok", CommandType: CmdChangeHousing, Payload: housRaw, ExecuteAtTick: eng.State.Clock.Tick + 1, LeadMonths: 1},
		{ID: "p_fail", CommandType: "nonexistent_cmd", ExecuteAtTick: eng.State.Clock.Tick + 1, LeadMonths: 1},
		{ID: "p_future", CommandType: CmdChangeHousing, Payload: housRaw, ExecuteAtTick: eng.State.Clock.Tick + 5, LeadMonths: 5},
	}
	ctx := &kernel.TickContext{State: eng.State, Components: eng.Components}
	execCount := eng.drainDuePlannedActions(ctx, eng.State.Clock.Tick+1)
	if execCount != 1 || len(eng.State.PlannedActions) != 1 || eng.State.PlannedActions[0].ID != "p_future" {
		t.Fatalf("drainDuePlannedActions = %d remaining=%+v", execCount, eng.State.PlannedActions)
	}
	// Interrupt present -> preserves due action in FIFO order.
	eng.State.PendingInterrupts = []kernel.PendingInterrupt{{ID: "intr_hold", StoryletID: "hold"}}
	eng.State.PlannedActions = []kernel.PlannedAction{
		{ID: "p_due", CommandType: CmdChangeHousing, Payload: housRaw, ExecuteAtTick: eng.State.Clock.Tick + 1, LeadMonths: 1},
		{ID: "p_later", CommandType: CmdChangeHousing, Payload: housRaw, ExecuteAtTick: eng.State.Clock.Tick + 4, LeadMonths: 4},
	}
	if n := eng.drainDuePlannedActions(ctx, eng.State.Clock.Tick+1); n != 0 || len(eng.State.PlannedActions) != 2 || eng.State.PlannedActions[0].ID != "p_due" {
		t.Fatalf("interrupt drain must preserve FIFO: n=%d rem=%+v", n, eng.State.PlannedActions)
	}
	eng.State.PendingInterrupts = nil
	eng.State.PlannedActions = nil

	// --- client.go + engine.go ---
	client := NewInProcessClient(eng)
	eng.SetBlockedNames([]string{"BlockedName"})
	eng.SetLaunchOptions(LaunchOptions{CountryISO3: "USA"})
	lo, okLO := eng.LaunchOptions()
	if len(eng.BlockedNames()) != 1 || !okLO || lo.CountryISO3 != "USA" {
		t.Fatal("SetBlockedNames / LaunchOptions mismatch")
	}
	if _, okNil := (*Engine)(nil).LaunchOptions(); okNil {
		t.Fatal("nil engine LaunchOptions must be false")
	}
	if len(eng.AvailableLanguages()) < 2 || eng.IsIronman() {
		t.Fatal("AvailableLanguages / IsIronman mismatch")
	}
	eng.SetCadence(kernel.CadenceQuarterly)
	eng.SetPronounPolicy("historical")
	eng.SetPronounPolicy("invalid_policy")
	if eng.StateCacheKey().PronounPolicy != "historical" || eng.StateSummary().Cadence != kernel.CadenceQuarterly {
		t.Fatal("SetCadence / SetPronounPolicy mismatch")
	}
	if entries := eng.StateChronicleSince(0); len(entries) == 0 {
		t.Fatal("expected chronicle entries after drain skip")
	}
	// QueryPartnerRelocatePreview with a living spouse + loaded foreign city & global city.
	spouse := eng.State.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 27, Traits: []string{"loyal"}})
	eng.State.Graph.Add(kernel.Relation{From: eng.State.ActiveActorID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 80})
	prevLoaded := eng.QueryPartnerRelocatePreview("en", foreignCityID, "")
	if !prevLoaded.HasLivingPartner || prevLoaded.RelocateOdds <= 0 {
		t.Fatalf("QueryPartnerRelocatePreview(loaded) = %+v", prevLoaded)
	}
	if eng.Bundle != nil && eng.Bundle.WorldEarth != nil && len(eng.Bundle.WorldEarth.Cities) > 0 {
		prevGlob := eng.QueryPartnerRelocatePreview("en", 0, eng.Bundle.WorldEarth.Cities[0].ID)
		if !prevGlob.HasLivingPartner || prevGlob.RelocateOdds <= 0 {
			t.Fatalf("QueryPartnerRelocatePreview(global) = %+v", prevGlob)
		}
	}
	// ReloadWorldWithPacks & ResetWorldToYear on client.
	if err := (*InProcessClient)(nil).ReloadWorldWithPacks(PackLoadConfig{}, 1, kernel.CadenceMonthly); !errors.Is(err, ErrTimelineArchiveNil) {
		t.Fatal("nil client ReloadWorldWithPacks must fail")
	}
	if err := client.ReloadWorldWithPacks(PackLoadConfig{}, 4572, kernel.CadenceMonthly); err != nil {
		t.Fatalf("ReloadWorldWithPacks: %v", err)
	}
	if err := client.ResetWorldToYear(4573, kernel.CadenceMonthly, 2026); err != nil {
		t.Fatalf("ResetWorldToYear(2026): %v", err)
	}

	// --- replay.go + timeline_facade.go + timeline_session.go ---
	if _, err := ComputeReplayOutcomeDigest(nil); err == nil {
		t.Fatal("nil engine digest must fail")
	}
	if _, err := BuildReplayBundle(nil, 1, kernel.CadenceMonthly, LaunchOptions{}, "", nil); err == nil {
		t.Fatal("nil engine BuildReplayBundle must fail")
	}
	if _, err := ExportReplayFromTimeline(context.Background(), nil, "tl", PackLoadConfig{}); err == nil {
		t.Fatal("nil archive ExportReplayFromTimeline must fail")
	}
	// VerifyReplay validation failures (format version, seed, pack hash, target_tick, negative/non-monotonic/oversized commands, bad challenge code).
	badBundles := []ReplayBundle{
		{FormatVersion: 99},
		{FormatVersion: ReplayFormatVersion, Seed: 0},
		{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: ""},
		{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: "h", TargetTick: MaxReplayVerifyTicks + 1},
		{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: "h", Commands: []ReplayCommandRecord{{Seq: 1, Tick: -1}}},
		{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: "h", Commands: []ReplayCommandRecord{{Seq: 1, Tick: MaxReplayVerifyTicks + 1}}},
		{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: "h", Commands: []ReplayCommandRecord{{Seq: 1, Tick: 5}, {Seq: 2, Tick: 3}}},
		{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: "h", Commands: []ReplayCommandRecord{{Seq: 1, Tick: 1, TicksAdvance: -1}}},
		{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: "h", Commands: []ReplayCommandRecord{{Seq: 1, Tick: 1, TicksAdvance: MaxReplayVerifyTicks + 1}}},
		{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: "h", Commands: []ReplayCommandRecord{{Seq: 1, Tick: 1, Envelope: kernel.CommandEnvelope{Type: "advance", Payload: json.RawMessage(`{"ticks":-1}`)}}}},
		{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: "h", Commands: []ReplayCommandRecord{{Seq: 1, Tick: 1, Envelope: kernel.CommandEnvelope{Type: "advance", Payload: json.RawMessage(`{"ticks":99999}`)}}}},
		{FormatVersion: ReplayFormatVersion, Seed: 1, SimPackHash: "h", TargetTick: 1, ChallengeCode: "INVALID-CHALLENGE"},
	}
	for i, bb := range badBundles {
		if rep, err := VerifyReplay(bb, PackLoadConfig{}); err == nil || rep.Verified {
			t.Fatalf("bad bundle #%d unexpectedly verified", i)
		}
	}
	// End-to-end replay build, write/read file, verify bit-exact match, plus archive ExportReplayFromTimeline + RenameTimeline + DeleteTimeline!
	repLaunch := LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     24,
		StartingCashUSD: 2_000_000,
	}
	repEng, err := NewPlayableModernEngine(4574, kernel.CadenceMonthly, repLaunch)
	if err != nil {
		t.Fatalf("repEng: %v", err)
	}
	focRaw, _ := MarshalPayload(SetFocusPayload{Focus: kernel.FocusRecover})
	if _, err := repEng.Apply(kernel.CommandEnvelope{Type: CmdSetFocus, Payload: focRaw}); err != nil {
		t.Fatalf("Apply SetFocus: %v", err)
	}
	advRes, err := repEng.Advance(2)
	if err != nil {
		t.Fatalf("Advance(2): %v", err)
	}
	bundle, err := BuildReplayBundle(repEng, 4574, kernel.CadenceMonthly, repLaunch, "", []ReplayCommandRecord{
		{Seq: 1, Tick: 0, Envelope: kernel.CommandEnvelope{Type: CmdSetFocus, Payload: focRaw}, TicksAdvance: advRes.TicksExecuted},
	})
	if err != nil {
		t.Fatalf("BuildReplayBundle: %v", err)
	}
	replayPath := filepath.Join(t.TempDir(), "sub", "replay.json")
	if err := WriteReplayFile("", bundle); err == nil {
		t.Fatal("empty replay path must fail")
	}
	if err := WriteReplayFile(replayPath, bundle); err != nil {
		t.Fatalf("WriteReplayFile: %v", err)
	}
	loadedBundle, err := ReadReplayFile(replayPath)
	if err != nil {
		t.Fatalf("ReadReplayFile: %v", err)
	}
	verRep, err := VerifyReplay(loadedBundle, PackLoadConfig{})
	if err != nil || !verRep.Verified {
		t.Fatalf("VerifyReplay failed: rep=%+v err=%v", verRep, err)
	}
	// Tampered expected digest must fail verification.
	tampered := loadedBundle
	tampered.ExpectedDigest.StateSHA256 = "0000"
	if _, err := VerifyReplay(tampered, PackLoadConfig{}); !errors.Is(err, ErrReplayMismatch) {
		t.Fatalf("tampered digest must fail with ErrReplayMismatch, got %v", err)
	}

	// TimelineArchive + ExportReplayFromTimeline + RenameTimeline + DeleteTimeline + TimelineSession.Close
	dataDir := t.TempDir()
	arch, err := OpenTimelineArchive(context.Background(), dataDir)
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = arch.Close() }()
	launchRaw, _ := json.Marshal(repLaunch)
	snapRaw, err := repEng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	if err := arch.CreateTimeline(context.Background(), TimelineMeta{
		ID:                "tl_root_4574",
		Name:              "Root 4574",
		Seed:              4574,
		PackSimHash:       repEng.Bundle.SimPackHash(),
		LaunchOptionsJSON: string(launchRaw),
		HeadTick:          repEng.State.Clock.Tick,
	}, snapRaw); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}
	if _, err := arch.RenameTimeline(context.Background(), "tl_root_4574", "Renamed 4574"); err != nil {
		t.Fatalf("RenameTimeline: %v", err)
	}
	if _, err := ExportReplayFromTimeline(context.Background(), arch, "tl_root_4574", PackLoadConfig{}); err != nil {
		t.Fatalf("ExportReplayFromTimeline: %v", err)
	}
	if err := arch.CreateTimeline(context.Background(), TimelineMeta{
		ID:          "tl_delete_4574",
		Name:        "Temp Delete",
		Seed:        4574,
		PackSimHash: repEng.Bundle.SimPackHash(),
		HeadTick:    repEng.State.Clock.Tick,
	}, snapRaw); err != nil {
		t.Fatalf("CreateTimeline(delete): %v", err)
	}
	if err := arch.DeleteTimeline(context.Background(), "tl_delete_4574"); err != nil {
		t.Fatalf("DeleteTimeline: %v", err)
	}
	sess := &TimelineSession{Archive: arch, ActiveTimelineID: "tl_root_4574"}
	if err := sess.Close(context.Background(), repEng); err != nil {
		t.Fatalf("sess.Close: %v", err)
	}
	// unused wire import guard
	var _ wire.PlannedActionDTO
}
