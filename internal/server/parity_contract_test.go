package server_test

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"birthseed/internal/config"
	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

// TestSettingsPrefsParity enforces a machine-checked 1:1 contract between persistent config.Config
// and wire.SessionPrefsDTO so no non-terminal user preference can drift across TUI and Desktop.
func TestSettingsPrefsParity(t *testing.T) {
	t.Parallel()

	// Explicit mapping from config.Config field name -> wire.SessionPrefsDTO field name.
	configToPrefs := map[string]string{
		"Language":                  "Lang",
		"DisplayCurrency":           "DisplayCurrency",
		"DisplayPriceBasis":         "DisplayPriceBasis",
		"MeasurementUnits":          "Units",
		"DefaultCadence":            "DefaultCadence",
		"StorytellerPreset":         "StorytellerPreset",
		"DefaultBirthRegion":        "DefaultBirthRegion",
		"ProMarketsMode":            "ProMarketsMode",
		"AutoInvestMode":            "AutoInvestMode",
		"AutoInvestBasis":           "AutoInvestBasis",
		"AutoInvestPct":             "AutoInvestPct",
		"AutoInvestReserveMonths":   "AutoInvestReserveMonths",
		"AutopilotDefault":          "AutopilotDefault",
		"AutopilotPreset":           "AutopilotPreset",
		"AutopilotMilestoneMode":    "AutopilotMilestoneMode",
		"PronounPolicy":             "PronounPolicy",
		"ColorPolarity":             "Theme",
		"ContentFilter":             "ContentFilter",
		"DefaultPlaySpeed":          "DefaultPlaySpeed",
		"LeaveOutFrighteningScenes": "LeaveOutFrighteningScenes",
		"PauseAndReflect":           "PauseAndReflect",
		"HideDecisionCardsAuto":     "HideDecisionCardsAuto",
		"BreakReminderMinutes":      "BreakReminderMinutes",
		"FontScale":                 "FontScale",
		"TutorialCompleted":         "TutorialCompleted",
		"TutorialHintsEnabled":      "TutorialHintsEnabled",
		"AudioEnabled":              "AudioEnabled",
		"MasterVolume":              "MasterVolume",
		"MusicVolume":               "MusicVolume",
		"SFXVolume":                 "SFXVolume",
	}

	// Explicitly allowlisted config.Config fields that are strictly terminal-native,
	// local file metadata, or managed by dedicated RPC endpoints instead of SessionPrefsDTO.
	allowlist := map[string]string{
		"SchemaVersion":       "local config.yaml schema version metadata",
		"LogFileMode":         "local process log file path/mode",
		"ASCIIMode":           "terminal-native 7-bit ASCII borders/icons",
		"NerdFonts":           "terminal-native patched Nerd Font glyphs",
		"MouseEnabled":        "terminal-native mouse capture toggle",
		"ColorMode":           "terminal-native TUI palette mode",
		"MemoirVoice":         "passed per-request to query.biography / export.biography",
		"AutopilotMilestones": "managed per-actor via toggle_autopilot command",
		"DefaultIronman":      "launch studio option (LaunchOptionsDTO.Ironman)",
		"DefaultQuickStart":   "launch studio option (LaunchOptionsDTO.QuickStartPreset)",
		"PackDirs":            "managed via packs.list / packs.apply RPCs",
		"EnabledPackIDs":      "managed via packs.list / packs.apply RPCs",
		"BlockedNames":        "local cross-life name blocklist",
		"SeenStorylets":       "local cross-life storylet dedupe list",
		"CharacterPresets":    "managed via presets.list / presets.save / presets.delete RPCs",
	}

	prefsType := reflect.TypeOf(wire.SessionPrefsDTO{})
	prefsFields := make(map[string]reflect.StructField, prefsType.NumField())
	for i := range prefsType.NumField() {
		f := prefsType.Field(i)
		prefsFields[f.Name] = f
		tag := f.Tag.Get("json")
		if tag == "" || tag == "-" {
			t.Errorf("wire.SessionPrefsDTO.%s missing json tag", f.Name)
		}
	}

	cfgType := reflect.TypeOf(config.Config{})
	mappedPrefs := make(map[string]bool, len(configToPrefs))
	for i := range cfgType.NumField() {
		f := cfgType.Field(i)
		if dst, ok := configToPrefs[f.Name]; ok {
			if _, exists := prefsFields[dst]; !exists {
				t.Errorf("config.Config.%s maps to missing wire.SessionPrefsDTO.%s", f.Name, dst)
			}
			mappedPrefs[dst] = true
			continue
		}
		if _, ok := allowlist[f.Name]; ok {
			continue
		}
		t.Errorf("config.Config.%s is neither mapped to wire.SessionPrefsDTO nor explicitly allowlisted in TestSettingsPrefsParity", f.Name)
	}

	for name := range prefsFields {
		if !mappedPrefs[name] {
			t.Errorf("wire.SessionPrefsDTO.%s is not mapped back to config.Config in TestSettingsPrefsParity", name)
		}
	}
}

// TestGenericQueryViewCoverage verifies key domain generic query views return valid non-error DTOs via Server.Dispatch.
func TestGenericQueryViewCoverage(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		Seed:        223201,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
		LaunchOptions: &sim.LaunchOptions{
			Mode:        "custom_birth",
			CountryISO3: "USA",
			StartingAge: 28,
		},
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	views := []struct {
		method string
		params map[string]any
	}{
		{"query.social_hub", nil},
		{"query.global_cities", map[string]any{"query": "Tok", "limit": 10}},
		{"query.education", nil},
		{"query.cashflow", nil},
		{"query.family_plan", nil},
		{"query.parenting", nil},
		{"query.elder_care", nil},
		{"query.agency_rhythm", nil},
		{"query.sanctuary", nil},
	}

	for _, lang := range []string{"en", "ru"} {
		for _, v := range views {
			p := map[string]any{"lang": lang}
			for k, val := range v.params {
				p[k] = val
			}
			resp := rpcCall(t, srv, v.method, p)
			if resp.Error != nil {
				t.Fatalf("[%s] %s returned error: %+v", lang, v.method, resp.Error)
			}
			gv, ok := resp.Result.(wire.GenericViewDTO)
			if !ok {
				t.Fatalf("[%s] %s returned %T, want wire.GenericViewDTO", lang, v.method, resp.Result)
			}
			if gv.View != v.method {
				t.Fatalf("[%s] %s returned view=%q", lang, v.method, gv.View)
			}
			if v.method == "query.global_cities" {
				if len(gv.Items) == 0 {
					t.Fatalf("[%s] query.global_cities('Tok') returned 0 items", lang)
				}
				first := gv.Items[0]
				for _, key := range []string{"city_def_id", "name", "country_iso3", "country_name", "promoted", "population"} {
					if _, exists := first[key]; !exists {
						t.Fatalf("[%s] query.global_cities item missing %q: %+v", lang, key, first)
					}
				}
				if total, _ := gv.Meta["total_cities"].(int); total < 1000 {
					t.Fatalf("[%s] query.global_cities total_cities=%v, want >= 1000", lang, gv.Meta["total_cities"])
				}
			}
		}
	}

	// Verify region_filter ("core" and "world") on query.global_cities.
	for _, rf := range []string{"core", "world"} {
		resp := rpcCall(t, srv, "query.global_cities", map[string]any{"query": "", "limit": 5, "region_filter": rf})
		if resp.Error != nil {
			t.Fatalf("query.global_cities(%s) error: %+v", rf, resp.Error)
		}
		gv := resp.Result.(wire.GenericViewDTO)
		if len(gv.Items) == 0 {
			t.Fatalf("query.global_cities(%s) returned 0 items", rf)
		}
		for _, it := range gv.Items {
			promoted, _ := it["promoted"].(bool)
			if rf == "core" && !promoted {
				t.Fatalf("core filter returned non-promoted city: %+v", it)
			}
			if rf == "world" && promoted {
				t.Fatalf("world filter returned promoted city: %+v", it)
			}
		}
	}
}

// TestEvolvedWorldAndPrefsRPCs verifies timeline.evolved_world persistence and all new session.set_prefs/session.get_prefs fields end-to-end.
func TestEvolvedWorldAndPrefsRPCs(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dataDir := t.TempDir()
	srv, err := server.New(ctx, server.Config{
		DataDir:     dataDir,
		Seed:        223202,
		Cadence:     kernel.CadenceQuarterly,
		DefaultLang: "en",
		LaunchOptions: &sim.LaunchOptions{
			Mode:        "custom_birth",
			CountryISO3: "DEU",
			StartingAge: 25,
		},
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// 1. session.get_prefs returns initialized defaults.
	getResp := rpcCall(t, srv, "session.get_prefs", nil)
	if getResp.Error != nil {
		t.Fatalf("session.get_prefs error: %+v", getResp.Error)
	}
	initPrefs, ok := getResp.Result.(wire.SessionPrefsDTO)
	if !ok || initPrefs.DefaultCadence != "3m" || initPrefs.StorytellerPreset != "balanced" {
		t.Fatalf("unexpected initial prefs: %#v", getResp.Result)
	}

	// 2. session.set_prefs updates all 8 new v2.23.2 fields and applies cadence/storyteller/pronoun policy to the live engine.
	proTrue := true
	autoTrue := true
	setResp := rpcCall(t, srv, "session.set_prefs", wire.SessionPrefsDTO{
		DefaultCadence:         "12m",
		StorytellerPreset:      "intense",
		DefaultBirthRegion:     "europe",
		ProMarketsMode:         &proTrue,
		AutopilotDefault:       &autoTrue,
		AutopilotPreset:        "ambitious",
		AutopilotMilestoneMode: "minimal",
		PronounPolicy:          "historical",
	})
	if setResp.Error != nil {
		t.Fatalf("session.set_prefs error: %+v", setResp.Error)
	}
	updated, ok := setResp.Result.(wire.SessionPrefsDTO)
	if !ok {
		t.Fatalf("unexpected set_prefs result type: %T", setResp.Result)
	}
	if updated.DefaultCadence != "12m" ||
		updated.StorytellerPreset != "intense" ||
		updated.DefaultBirthRegion != "europe" ||
		updated.ProMarketsMode == nil || !*updated.ProMarketsMode ||
		updated.AutopilotDefault == nil || !*updated.AutopilotDefault ||
		updated.AutopilotPreset != "ambitious" ||
		updated.AutopilotMilestoneMode != "minimal" ||
		updated.PronounPolicy != "historical" {
		t.Fatalf("prefs mismatch after set_prefs: %+v", updated)
	}

	// Verify live engine state reflects cadence, storyteller, and pronoun policy.
	if got := srv.Engine().State.Clock.Cadence; got != kernel.CadenceYearly {
		t.Fatalf("engine cadence = %v, want CadenceYearly", got)
	}
	if got := srv.Engine().State.StorytellerPreset; got != "intense" {
		t.Fatalf("engine storyteller = %q, want intense", got)
	}
	idResp := rpcCall(t, srv, "query.identity", map[string]any{"lang": "en"})
	if idResp.Error != nil {
		t.Fatalf("query.identity error: %+v", idResp.Error)
	}
	if pp, _ := idResp.Result.(wire.GenericViewDTO).Meta["pronoun_policy"].(string); pp != "historical" {
		t.Fatalf("actor pronoun_policy = %q, want historical", pp)
	}

	// Verify session.get_prefs round-trips the exact same values.
	getResp2 := rpcCall(t, srv, "session.get_prefs", nil)
	if getResp2.Error != nil {
		t.Fatalf("session.get_prefs(2) error: %+v", getResp2.Error)
	}
	got2 := getResp2.Result.(wire.SessionPrefsDTO)
	if got2.DefaultCadence != "12m" || got2.AutopilotPreset != "ambitious" || got2.PronounPolicy != "historical" {
		t.Fatalf("session.get_prefs(2) mismatch: %+v", got2)
	}

	// 3. Advance the initial timeline so the world evolves, then call timeline.evolved_world.
	_ = rpcCall(t, srv, "session.set_prefs", wire.SessionPrefsDTO{DefaultCadence: "1m"})
	for range 12 {
		adv := rpcCall(t, srv, "sim.advance", map[string]any{"ticks": 1})
		if adv.Error != nil {
			if adv.Error.Code == wire.CodeInterruptPending {
				intResp := rpcCall(t, srv, "query.interrupts", nil)
				rawInt, _ := json.Marshal(intResp.Result)
				var ints []wire.InterruptDTO
				_ = json.Unmarshal(rawInt, &ints)
				if len(ints) > 0 && len(ints[0].Choices) > 0 {
					_ = rpcCall(t, srv, "sim.apply", map[string]any{
						"type": "resolve_interrupt",
						"payload": map[string]any{
							"interrupt_id": ints[0].ID,
							"choice_id":    ints[0].Choices[0].ID,
						},
					})
				}
				continue
			}
			t.Fatalf("sim.advance error: %+v", adv.Error)
		}
	}
	evolvedTick := srv.CurrentTick()
	if evolvedTick == 0 {
		t.Fatalf("expected evolvedTick > 0 after advancing")
	}
	origActorID := srv.Engine().State.ActiveActorID

	evResp := rpcCall(t, srv, "timeline.evolved_world", map[string]any{
		"name": "Second Life Evolved",
	})
	if evResp.Error != nil {
		t.Fatalf("timeline.evolved_world error: %+v", evResp.Error)
	}
	resync, ok := evResp.Result.(wire.ResyncBundleDTO)
	if !ok {
		t.Fatalf("timeline.evolved_world returned %T, want wire.ResyncBundleDTO", evResp.Result)
	}
	if !strings.HasPrefix(resync.TimelineID, "ev-") {
		t.Fatalf("expected ev-* timeline id, got %q", resync.TimelineID)
	}
	if resync.HeadTick != evolvedTick {
		t.Fatalf("evolved world tick = %d, want preserved tick %d", resync.HeadTick, evolvedTick)
	}
	if resync.HeadSeq != 0 {
		t.Fatalf("evolved world head_seq = %d, want 0", resync.HeadSeq)
	}
	if srv.Engine().State.ActiveActorID == origActorID {
		t.Fatalf("expected new active actor ID in evolved world")
	}
	if srv.Engine().State.WorldOriginEpoch == 0 {
		t.Fatalf("expected WorldOriginEpoch > 0 after evolved world spawn")
	}

	// Verify SQLite archive persisted the new evolved timeline and it can be listed & reloaded.
	listResp := rpcCall(t, srv, "timeline.list", nil)
	if listResp.Error != nil {
		t.Fatalf("timeline.list error: %+v", listResp.Error)
	}
	listMap := listResp.Result.(map[string]any)
	timelines, _ := listMap["timelines"].([]wire.TimelineMetaDTO)
	foundEvolved := false
	for _, tm := range timelines {
		if tm.ID == resync.TimelineID && tm.Name == "Second Life Evolved" && tm.HeadTick == evolvedTick {
			foundEvolved = true
		}
	}
	if !foundEvolved {
		t.Fatalf("evolved timeline %q not found in SQLite timeline.list: %+v", resync.TimelineID, timelines)
	}

	loadResp := rpcCall(t, srv, "timeline.load", map[string]any{"timeline_id": resync.TimelineID})
	if loadResp.Error != nil {
		t.Fatalf("timeline.load(evolved) error: %+v", loadResp.Error)
	}

	// Also verify spawning an evolved world from a specific persisted timeline + tick.
	fromResp := rpcCall(t, srv, "timeline.evolved_world", map[string]any{
		"id":               "ev-from-archive",
		"from_timeline_id": resync.TimelineID,
		"from_tick":        evolvedTick,
	})
	if fromResp.Error != nil {
		t.Fatalf("timeline.evolved_world(from_timeline_id) error: %+v", fromResp.Error)
	}
	fromResync := fromResp.Result.(wire.ResyncBundleDTO)
	if fromResync.TimelineID != "ev-from-archive" {
		t.Fatalf("expected timeline_id=ev-from-archive, got %q", fromResync.TimelineID)
	}
}
