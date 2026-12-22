package server_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV2231WebUIContractBugFixesL10nAndEligibility(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	toddlerSrv, err := server.New(ctx, server.Config{
		Seed:        223101,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
		LaunchOptions: &sim.LaunchOptions{
			Mode:        "custom_birth",
			CountryISO3: "ITA",
			StartingAge: 2,
		},
	})
	if err != nil {
		t.Fatalf("server.New(toddler): %v", err)
	}
	defer func() { _ = toddlerSrv.Close() }()

	// 1. ActionBlockedError NEVER emits "[missing:]" (EN and RU) + set_lifestyle blocked for < 18.
	for _, lang := range []string{"en", "ru"} {
		_ = rpcCall(t, toddlerSrv, "session.set_prefs", wire.SessionPrefsDTO{Lang: lang})
		resp := rpcCall(t, toddlerSrv, "sim.apply", map[string]any{
			"type":    "set_lifestyle",
			"payload": map[string]any{"tier": "luxury"},
		})
		if resp.Error == nil {
			t.Fatalf("[%s] expected set_lifestyle blocked for 2-year-old", lang)
		}
		if resp.Error.Code != wire.CodeSimBlocked {
			t.Fatalf("[%s] expected CodeSimBlocked (-32001), got %d (%s)", lang, resp.Error.Code, resp.Error.Message)
		}
		if resp.Error.Message == "" || strings.Contains(resp.Error.Message, "[missing:") {
			t.Fatalf("[%s] ActionBlockedError leaked missing/empty message: %q", lang, resp.Error.Message)
		}

		// Church tax opt-out also blocked for < 16 with clean message.
		chResp := rpcCall(t, toddlerSrv, "sim.apply", map[string]any{
			"type":    "church_tax_opt_out",
			"payload": map[string]any{},
		})
		if chResp.Error == nil {
			t.Fatalf("[%s] expected church_tax_opt_out blocked for 2-year-old", lang)
		}
		if chResp.Error.Message == "" || strings.Contains(chResp.Error.Message, "[missing:") {
			t.Fatalf("[%s] church_tax_opt_out leaked missing/empty message: %q", lang, chResp.Error.Message)
		}
	}
	_ = rpcCall(t, toddlerSrv, "session.set_prefs", wire.SessionPrefsDTO{Lang: "en"})

	// 2. query.lifestyle exposes age_locked: true for toddler.
	lifeResp := rpcCall(t, toddlerSrv, "query.lifestyle", map[string]any{"lang": "en"})
	if lifeResp.Error != nil {
		t.Fatalf("query.lifestyle error: %+v", lifeResp.Error)
	}
	lifeView, ok := lifeResp.Result.(wire.GenericViewDTO)
	if !ok || len(lifeView.Items) == 0 {
		t.Fatalf("unexpected query.lifestyle result: %#v", lifeResp.Result)
	}
	if locked, _ := lifeView.Items[0]["age_locked"].(bool); !locked {
		t.Fatalf("expected age_locked=true for 2yo lifestyle options, got %+v", lifeView.Items[0])
	}

	// 3. query.civic and query.civic_office both succeed cleanly.
	for _, method := range []string{"query.civic", "query.civic_office"} {
		resp := rpcCall(t, toddlerSrv, method, map[string]any{"lang": "en"})
		if resp.Error != nil {
			t.Fatalf("%s failed: %+v", method, resp.Error)
		}
		gv, ok := resp.Result.(wire.GenericViewDTO)
		if !ok || gv.Meta["civic_track"] == nil {
			t.Fatalf("%s returned unexpected payload: %#v", method, resp.Result)
		}
	}

	// 4. query.identity for 2-year-old returns <= 2 languages (zero unlearned A1) and adult-edit flags false.
	idResp := rpcCall(t, toddlerSrv, "query.identity", map[string]any{"lang": "en"})
	if idResp.Error != nil {
		t.Fatalf("query.identity error: %+v", idResp.Error)
	}
	idView := idResp.Result.(wire.GenericViewDTO)
	langCount := 0
	for _, it := range idView.Items {
		if it["kind"] == "language" {
			langCount++
			if flu, _ := it["fluency"].(float64); flu <= 0 {
				t.Fatalf("toddler query.identity leaked unlearned language: %+v", it)
			}
			if cefr, _ := it["cefr"].(string); cefr == "A1" {
				if flu, _ := it["fluency"].(float64); flu <= 0 {
					t.Fatalf("toddler query.identity leaked A1 on 0 fluency: %+v", it)
				}
			}
		}
	}
	if langCount == 0 || langCount > 2 {
		t.Fatalf("expected 1..2 known languages for 2yo Italian toddler, got %d", langCount)
	}
	if canEdit, _ := idView.Meta["can_edit_identity"].(bool); canEdit {
		t.Fatalf("expected can_edit_identity=false for 2yo")
	}
	if showAdult, _ := idView.Meta["show_adult_identity"].(bool); showAdult {
		t.Fatalf("expected show_adult_identity=false for 2yo")
	}
	if _, hasReg := idView.Meta["birth_registered"]; !hasReg {
		t.Fatalf("expected birth_registered in query.identity meta")
	}

	// Verify mobility catalog unlearned languages have empty CEFR (not "A1").
	mobResp := rpcCall(t, toddlerSrv, "query.mobility", map[string]any{"lang": "en"})
	if mobResp.Error != nil {
		t.Fatalf("query.mobility error: %+v", mobResp.Error)
	}
	mobView := mobResp.Result.(wire.GenericViewDTO)
	mobRaw, _ := json.Marshal(mobView.Meta["languages"])
	var mobLangs []struct {
		Fluency float64 `json:"Fluency"`
		CEFR    string  `json:"CEFR"`
	}
	if err := json.Unmarshal(mobRaw, &mobLangs); err != nil {
		t.Fatalf("unmarshal mobility languages: %v", err)
	}
	checkedZero := false
	for _, ml := range mobLangs {
		if ml.Fluency <= 0 {
			checkedZero = true
			if ml.CEFR != "" {
				t.Fatalf("expected empty CEFR for 0 fluency language, got %q", ml.CEFR)
			}
		}
	}
	if !checkedZero {
		t.Fatalf("expected at least one 0-fluency language in mobility catalog")
	}

	// 5. query.actions_hub returns localized categories, visibility, available, lock_reason; hides adult actions for 2yo.
	hubResp := rpcCall(t, toddlerSrv, "query.actions_hub", map[string]any{"lang": "ru"})
	if hubResp.Error != nil {
		t.Fatalf("query.actions_hub error: %+v", hubResp.Error)
	}
	hubView := hubResp.Result.(wire.GenericViewDTO)
	cats, ok := hubView.Meta["categories"].([]map[string]any)
	if !ok || len(cats) != 8 {
		t.Fatalf("expected 8 category summaries in actions_hub meta, got %#v", hubView.Meta["categories"])
	}
	hiddenAdultCount := 0
	for _, item := range hubView.Items {
		vis, _ := item["visibility"].(string)
		if vis != "show" && vis != "locked" && vis != "hidden" {
			t.Fatalf("unexpected actions_hub visibility %q on %+v", vis, item)
		}
		if minAge, _ := item["min_age"].(int); minAge >= 18 && item["status"] == string(wire.ActionStatusAgeLocked) {
			if vis != "hidden" {
				t.Fatalf("expected age 18+ action %q to be hidden for 2yo, got vis=%q", item["id"], vis)
			}
			hiddenAdultCount++
		}
	}
	if hiddenAdultCount == 0 {
		t.Fatalf("expected adult actions to be marked hidden for a 2-year-old")
	}

	// 6. commands.catalog returns Russian titles, category_label, field titles & live availability when lang="ru".
	catResp := rpcCall(t, toddlerSrv, "commands.catalog", map[string]any{"lang": "ru"})
	if catResp.Error != nil {
		t.Fatalf("commands.catalog(ru) error: %+v", catResp.Error)
	}
	catDTO, ok := catResp.Result.(wire.CommandCatalogDTO)
	if !ok || len(catDTO.Commands) < 100 {
		t.Fatalf("unexpected commands.catalog result: %d cmds", len(catDTO.Commands))
	}
	hasCyrillic := func(s string) bool {
		for _, r := range s {
			if r >= 0x0400 && r <= 0x04FF {
				return true
			}
		}
		return false
	}
	checkedSetLifestyle := false
	for _, c := range catDTO.Commands {
		if c.Title == "" || strings.Contains(c.Title, "[missing:") {
			t.Fatalf("command %q has empty or missing title: %q", c.Type, c.Title)
		}
		if c.CategoryLabel == "" || !hasCyrillic(c.CategoryLabel) {
			t.Fatalf("command %q missing Russian category_label: %q", c.Type, c.CategoryLabel)
		}
		if !hasCyrillic(c.Title) {
			t.Fatalf("command %q title not localized to Russian: %q", c.Type, c.Title)
		}
		if c.Type == "set_lifestyle" {
			checkedSetLifestyle = true
			if c.Available {
				t.Fatalf("expected set_lifestyle Available=false for 2yo in commands.catalog")
			}
			if len(c.Fields) == 0 || !hasCyrillic(c.Fields[0].Title) {
				t.Fatalf("expected Russian field title on set_lifestyle, got %+v", c.Fields)
			}
		}
	}
	if !checkedSetLifestyle {
		t.Fatalf("set_lifestyle missing from commands.catalog")
	}

	// 7. query.geopolitics, query.planner_visa, query.remittances, query.cashflow, query.items, query.crime_legal, query.overview, query.trophy_wall.
	geoResp := rpcCall(t, toddlerSrv, "query.geopolitics", map[string]any{"lang": "ru"})
	if geoResp.Error != nil {
		t.Fatalf("query.geopolitics error: %+v", geoResp.Error)
	}
	geoView := geoResp.Result.(wire.GenericViewDTO)
	for _, edge := range geoView.Items {
		if edge["kind"] == "frozen_escrow" {
			continue
		}
		kl, _ := edge["kind_label"].(string)
		if kl == "" || !hasCyrillic(kl) {
			t.Fatalf("expected Russian kind_label on geopolitics edge, got %+v", edge)
		}
	}

	visaResp := rpcCall(t, toddlerSrv, "query.planner_visa", map[string]any{"lang": "ru"})
	if visaResp.Error != nil {
		t.Fatalf("query.planner_visa error: %+v", visaResp.Error)
	}
	visaView := visaResp.Result.(wire.GenericViewDTO)
	if len(visaView.Items) == 0 {
		t.Fatalf("expected planner_visa rows")
	}
	if ul, _ := visaView.Items[0]["same_sex_union_label"].(string); ul == "" || !hasCyrillic(ul) {
		t.Fatalf("expected Russian same_sex_union_label, got %+v", visaView.Items[0])
	}
	if ll, _ := visaView.Items[0]["gender_lgr_label"].(string); ll == "" || !hasCyrillic(ll) {
		t.Fatalf("expected Russian gender_lgr_label, got %+v", visaView.Items[0])
	}

	// Italian toddler's Italian family all live in Italy -> remittances abroad_count must be 0!
	remitResp := rpcCall(t, toddlerSrv, "query.remittances", map[string]any{"lang": "ru"})
	if remitResp.Error != nil {
		t.Fatalf("query.remittances error: %+v", remitResp.Error)
	}
	remitView := remitResp.Result.(wire.GenericViewDTO)
	if ac, _ := remitView.Meta["abroad_count"].(int); ac != 0 {
		t.Fatalf("expected abroad_count=0 for Italian toddler with domestic family, got %d (items=%+v)", ac, remitView.Items)
	}
	if len(remitView.Items) != 0 {
		t.Fatalf("expected 0 abroad remittance items, got %d", len(remitView.Items))
	}

	// Overview includes Currency Symbol in MoneyDTO (EUR -> €).
	ovResp := rpcCall(t, toddlerSrv, "query.overview", map[string]any{"lang": "ru"})
	if ovResp.Error != nil {
		t.Fatalf("query.overview error: %+v", ovResp.Error)
	}
	ovDTO := ovResp.Result.(wire.OverviewDTO)
	if ovDTO.CashLocal.Symbol == "" {
		t.Fatalf("expected MoneyDTO.Symbol populated on CashLocal, got %+v", ovDTO.CashLocal)
	}

	// Trophy wall Russian progress has zero raw "false" or English "Gen "/"lives".
	twResp := rpcCall(t, toddlerSrv, "query.trophy_wall", map[string]any{"lang": "ru"})
	if twResp.Error != nil {
		t.Fatalf("query.trophy_wall error: %+v", twResp.Error)
	}
	twView := twResp.Result.(wire.GenericViewDTO)
	for _, tr := range twView.Items {
		prog, _ := tr["progress"].(string)
		if prog == "false" || prog == "true" || strings.Contains(prog, "Gen ") || strings.Contains(prog, " lives") {
			t.Fatalf("trophy %q leaked raw/English progress in RU: %q", tr["id"], prog)
		}
	}

	// Items catalog exposes min_age, available, lock_reason.
	itResp := rpcCall(t, toddlerSrv, "query.items", map[string]any{"lang": "ru"})
	if itResp.Error != nil {
		t.Fatalf("query.items error: %+v", itResp.Error)
	}
	itView := itResp.Result.(wire.GenericViewDTO)
	checkedCatalogItem := false
	for _, it := range itView.Items {
		if it["group"] == "catalog" {
			checkedCatalogItem = true
			if _, ok := it["available"].(bool); !ok {
				t.Fatalf("missing available bool on catalog item: %+v", it)
			}
			if _, ok := it["min_age"].(int); !ok {
				t.Fatalf("missing min_age int on catalog item: %+v", it)
			}
			break
		}
	}
	if !checkedCatalogItem {
		t.Fatalf("expected at least one catalog item in query.items")
	}

	// 8. Paid ritual affordability check on broke adult + query.agency_rhythm ritual metadata.
	adultSrv, err := server.New(ctx, server.Config{
		Seed:        223102,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
		LaunchOptions: &sim.LaunchOptions{
			Mode:        "custom_birth",
			CountryISO3: "USA",
			StartingAge: 25,
		},
	})
	if err != nil {
		t.Fatalf("server.New(adult): %v", err)
	}
	defer func() { _ = adultSrv.Close() }()

	// Drain actor USD cash to 0 cleanly by checking ritual affordability via Engine state.
	eng := adultSrv.Engine()
	ws := eng.State
	bal := ws.Ledger.Balance(ws.ActiveActorID, "usd")
	if bal > 0 {
		// Transfer cash to household pool to keep SFC conserved while testing 0-cash ritual gate.
		var sinkID kernel.EntityID
		for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
			if cEnt := ws.Entities.Get(cid); cEnt != nil && cEnt.DefID != "" {
				sinkID = cid
				break
			}
		}
		if sinkID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, ws.ActiveActorID, sinkID, "usd", bal, "test:zero_cash", false)
		}
	}
	arResp := rpcCall(t, adultSrv, "query.agency_rhythm", map[string]any{"lang": "en"})
	if arResp.Error != nil {
		t.Fatalf("query.agency_rhythm error: %+v", arResp.Error)
	}
	arView := arResp.Result.(wire.GenericViewDTO)
	rRaw, _ := json.Marshal(arView.Meta["rituals"])
	var rituals []sim.RitualRowView
	if err := json.Unmarshal(rRaw, &rituals); err != nil {
		t.Fatalf("unmarshal rituals: %v", err)
	}
	paidRitualID := ""
	for _, r := range rituals {
		if r.CostMoney.MinorUnits != "" && r.CostMoney.MinorUnits != "0" {
			paidRitualID = r.ID
			if r.Available {
				t.Fatalf("expected paid ritual %q unavailable with 0 cash, got %+v", r.ID, r)
			}
			if r.LockReason == "" || strings.Contains(r.LockReason, "[missing:") {
				t.Fatalf("expected clean lock_reason on unaffordable ritual %q, got %q", r.ID, r.LockReason)
			}
			break
		}
	}
	if paidRitualID == "" {
		t.Fatalf("expected at least one paid ritual in rituals.yaml")
	}
	trResp := rpcCall(t, adultSrv, "sim.apply", map[string]any{
		"type":    "toggle_ritual",
		"payload": map[string]any{"ritual_id": paidRitualID},
	})
	if trResp.Error == nil || trResp.Error.Code != wire.CodeSimBlocked || strings.Contains(trResp.Error.Message, "[missing:") {
		t.Fatalf("expected paid ritual blocked cleanly with 0 cash, got %+v", trResp.Error)
	}

	// 9. sim.apply -> sim.advance with expected_seq = receipt.NewSeq succeeds & mismatch returns -32002;
	// zero-tick step_until_boundary does NOT drift headSeq.
	applyResp := rpcCall(t, adultSrv, "sim.apply", map[string]any{
		"type":    "set_focus",
		"payload": map[string]any{"focus": "upskill"},
	})
	if applyResp.Error != nil {
		t.Fatalf("sim.apply(set_focus) failed: %+v", applyResp.Error)
	}
	receipt := applyResp.Result.(wire.CommandReceiptDTO)
	if receipt.NewSeq != 1 {
		t.Fatalf("expected NewSeq=1 after first apply, got %d", receipt.NewSeq)
	}

	// Mismatch expected_seq must return -32002 (CodeSeqMismatch).
	badSeq := receipt.NewSeq + 99
	misResp := rpcCall(t, adultSrv, "sim.advance", map[string]any{
		"ticks":        1,
		"expected_seq": badSeq,
	})
	if misResp.Error == nil || misResp.Error.Code != wire.CodeSeqMismatch {
		t.Fatalf("expected CodeSeqMismatch (-32002), got %+v", misResp.Error)
	}

	// Exact expected_seq = receipt.NewSeq succeeds cleanly.
	advResp := rpcCall(t, adultSrv, "sim.advance", map[string]any{
		"ticks":        1,
		"expected_seq": receipt.NewSeq,
	})
	if advResp.Error != nil {
		t.Fatalf("sim.advance(expected_seq=%d) failed: %+v", receipt.NewSeq, advResp.Error)
	}
	advDelta := advResp.Result.(wire.TickDeltaDTO)
	if advDelta.ToSeq != receipt.NewSeq+1 {
		t.Fatalf("expected ToSeq=%d, got %d", receipt.NewSeq+1, advDelta.ToSeq)
	}

	// Enqueue an interrupt so step_until_boundary stops at 0 ticks -> headSeq must NOT drift!
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "test_boundary_zero_tick",
		StoryletID: "test_zero",
		Tick:       ws.Clock.Tick,
		Title:      kernel.NewTextRef("core.literal_text", map[string]kernel.ParamValue{"Text": kernel.StrParam("Pause")}),
		Body:       kernel.NewTextRef("core.literal_text", map[string]kernel.ParamValue{"Text": kernel.StrParam("Pause")}),
		Choices:    []kernel.InterruptChoice{{ID: "ok", Label: kernel.NewTextRef("core.literal_text", map[string]kernel.ParamValue{"Text": kernel.StrParam("OK")})}},
	})
	stepBlocked := rpcCall(t, adultSrv, "sim.step_until_boundary", map[string]any{"max_ticks": 12})
	if stepBlocked.Error == nil || stepBlocked.Error.Code != wire.CodeInterruptPending {
		t.Fatalf("expected CodeInterruptPending when interrupt pending, got %+v", stepBlocked.Error)
	}
	helloBlocked := rpcCall(t, adultSrv, "session.hello", nil).Result.(wire.SessionHelloDTO)
	if helloBlocked.HeadSeq != advDelta.ToSeq {
		t.Fatalf("server headSeq drifted on blocked step_until_boundary: want %d got %d", advDelta.ToSeq, helloBlocked.HeadSeq)
	}

	// Clear interrupt and step_until_boundary -> advances cleanly and keeps headSeq == ToSeq.
	ws.PendingInterrupts = nil
	stepResp := rpcCall(t, adultSrv, "sim.step_until_boundary", map[string]any{"max_ticks": 3})
	if stepResp.Error != nil {
		t.Fatalf("sim.step_until_boundary failed: %+v", stepResp.Error)
	}
	stepDelta := stepResp.Result.(wire.TickDeltaDTO)
	if stepDelta.TicksExecuted <= 0 {
		t.Fatalf("expected >0 ticks executed on step_until_boundary, got %d", stepDelta.TicksExecuted)
	}
	helloAfter := rpcCall(t, adultSrv, "session.hello", nil).Result.(wire.SessionHelloDTO)
	if helloAfter.HeadSeq != stepDelta.ToSeq {
		t.Fatalf("server headSeq out of sync with step_until_boundary ToSeq: want %d got %d", stepDelta.ToSeq, helloAfter.HeadSeq)
	}

	// 10. timeline.save works both in-memory (persisted=false) and with SQLite DataDir (persisted=true).
	memSave := rpcCall(t, adultSrv, "timeline.save", nil)
	if memSave.Error != nil {
		t.Fatalf("timeline.save (in-memory) error: %+v", memSave.Error)
	}
	memSaveMap, ok := memSave.Result.(map[string]any)
	if !ok || memSaveMap["saved"] != true || memSaveMap["head_seq"] != helloAfter.HeadSeq {
		t.Fatalf("unexpected in-memory timeline.save response: %#v", memSave.Result)
	}

	diskSrv, err := server.New(ctx, server.Config{
		DataDir:     t.TempDir(),
		Seed:        223103,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("server.New(disk): %v", err)
	}
	defer func() { _ = diskSrv.Close() }()
	diskSave := rpcCall(t, diskSrv, "timeline.save", nil)
	if diskSave.Error != nil {
		t.Fatalf("timeline.save (sqlite) error: %+v", diskSave.Error)
	}
	diskSaveMap, ok := diskSave.Result.(map[string]any)
	if !ok || diskSaveMap["saved"] != true || diskSaveMap["persisted"] != true || diskSaveMap["timeline_id"] == "" {
		t.Fatalf("unexpected sqlite timeline.save response: %#v", diskSave.Result)
	}
}

func TestV2231WebUIAllJSQueryRPCsSupportedByServer(t *testing.T) {
	t.Parallel()

	jsFiles, err := filepath.Glob(filepath.Join("..", "webui", "assets", "js", "*.js"))
	if err != nil {
		t.Fatalf("glob webui js: %v", err)
	}
	if len(jsFiles) == 0 {
		t.Fatalf("expected webui JS files under ../webui/assets/js")
	}

	re := regexp.MustCompile(`(?:safeRPC|rpc)\(\s*['"](query\.[a-z0-9_]+)['"]`)
	methodSet := make(map[string]bool)
	for _, f := range jsFiles {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		for _, m := range re.FindAllStringSubmatch(string(raw), -1) {
			if len(m) >= 2 {
				methodSet[m[1]] = true
			}
		}
	}
	if len(methodSet) < 20 {
		t.Fatalf("expected >= 20 query.* RPC calls across WebUI JS, found %d", len(methodSet))
	}

	methods := make([]string, 0, len(methodSet))
	for m := range methodSet {
		methods = append(methods, m)
	}
	slices.Sort(methods)

	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		Seed:        223199,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
		LaunchOptions: &sim.LaunchOptions{
			Mode:        "custom_birth",
			CountryISO3: "USA",
			StartingAge: 25,
		},
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	for _, method := range methods {
		params := map[string]any{"lang": "en"}
		if method == "query.name_pool" {
			params["iso3"] = "USA"
		}
		resp := rpcCall(t, srv, method, params)
		if resp.Error != nil && resp.Error.Code == wire.CodeMethodNotFound {
			t.Errorf("WebUI JS calls %q which returned -32601 Method Not Found: %s", method, resp.Error.Message)
		}
	}
}
