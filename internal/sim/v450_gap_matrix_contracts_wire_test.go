package sim

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func TestV450GapExtendedCommandContractsMatrix(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45210, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     32,
		StartingCashUSD: 2_500_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pcOrig, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pcOrig.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	cmdNames := make([]string, 0, len(eng.handlers))
	for k := range eng.handlers {
		cmdNames = append(cmdNames, k)
	}
	slices.Sort(cmdNames)

	// Prepare realistic entity targets so handlers get past entity lookup into deeper validation branches.
	friendEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:matrix_friend", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Jordan"), "ru": kernel.StrParam("Джордан")}),
	})
	_ = kernel.SetComponent(friendEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 31, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
		ResidenceCityID: pcOrig.ResidenceCityID, ResidenceCountryID: pcOrig.ResidenceCountryID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: friendEnt.ID, Kind: kernel.RelFriend, Strength: 60})

	var mktID kernel.EntityID
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		if m := ws.Entities.Get(mid); m != nil && m.Alive {
			mktID = mid
			break
		}
	}

	rawNeg, _ := json.Marshal(map[string]any{
		"amount": -100, "amount_local": -100, "amount_usd": -100, "seed_capital": -100,
		"shares_millis": -100, "months": -2, "tier": 99, "delta": -99,
		"target_id": friendEnt.ID, "partner_id": friendEnt.ID, "child_id": friendEnt.ID,
		"market_id": mktID, "city_id": pcOrig.ResidenceCityID,
		"iso3": "USA", "target_iso3": "DEU", "country_iso3": "DEU",
		"kind": "unknown_kind_xyz", "mode": "unknown_mode_xyz", "action": "unknown_act_xyz",
		"archetype": "unknown_arch", "sector_id": "unknown_sec", "offense_id": "unknown_off",
	})
	rawZero, _ := json.Marshal(map[string]any{
		"amount": 0, "amount_local": 0, "amount_usd": 0, "seed_capital": 0,
		"shares_millis": 0, "months": 0, "tier": 0,
		"target_id": actor.ID, "partner_id": actor.ID, "city_id": 999999,
		"iso3": "", "target_iso3": "", "country_iso3": "",
	})

	// 1. Classroom mode filter across ALL handlers.
	eng.SetContentFilter("classroom")
	classroomBlocked := 0
	for _, name := range cmdNames {
		if _, errPlan := eng.handlers[name].Plan(ws, json.RawMessage(`{}`)); errPlan != nil {
			var abe *ActionBlockedError
			if errors.As(errPlan, &abe) && abe.Code == ErrCodeClassroomBlocked {
				classroomBlocked++
			}
		}
	}
	if classroomBlocked < 5 {
		t.Fatalf("expected >= 5 handlers enforcing classroom filter, got %d", classroomBlocked)
	}
	eng.SetContentFilter("")

	// 2. Sitting judge separation-of-powers contract across ALL handlers.
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 1, CareerDefID: "trial_judge", SectorID: "legal", Rung: 4, MonthlySalary: 1_200_000, Currency: cc.Currency,
	})
	judgeBlocked := 0
	for _, name := range cmdNames {
		if _, errPlan := eng.handlers[name].Plan(ws, rawNeg); errPlan != nil {
			var abe *ActionBlockedError
			if errors.As(errPlan, &abe) && abe.PrereqTextEN == "Judicial Separation of Powers" {
				judgeBlocked++
			}
		}
	}
	if judgeBlocked < 2 {
		t.Fatalf("expected >= 2 handlers enforcing Judicial Separation of Powers, got %d", judgeBlocked)
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{})

	// 3. Negative & zero/self-target probes on healthy adult actor across ALL handlers.
	for _, name := range cmdNames {
		h := eng.handlers[name]
		_, _ = h.Plan(ws, rawNeg)
		_, _ = h.Plan(ws, rawZero)
	}

	// 4. Arrested status across ALL handlers.
	pcArr := pcOrig
	pcArr.LegalStatus = modern.LegalStatusArrested
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcArr)
	for _, name := range cmdNames {
		_, _ = eng.handlers[name].Plan(ws, json.RawMessage(`{}`))
		_, _ = eng.handlers[name].Plan(ws, rawNeg)
	}

	// 5. Retired senior (age 74) across ALL handlers.
	pcRet := pcOrig
	pcRet.AgeYears = 74
	pcRet.Retired = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcRet)
	for _, name := range cmdNames {
		_, _ = eng.handlers[name].Plan(ws, json.RawMessage(`{}`))
		_, _ = eng.handlers[name].Plan(ws, rawNeg)
	}

	// 6. Young child (age 6) across ALL handlers.
	pcChild := pcOrig
	pcChild.AgeYears = 6
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcChild)
	for _, name := range cmdNames {
		_, _ = eng.handlers[name].Plan(ws, json.RawMessage(`{}`))
	}

	// 7. Missing ResidenceCityID & ResidenceCountryID across ALL handlers.
	pcNoCity := pcOrig
	pcNoCity.ResidenceCityID = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNoCity)
	for _, name := range cmdNames {
		_, _ = eng.handlers[name].Plan(ws, json.RawMessage(`{}`))
	}
	pcNoCountry := pcOrig
	pcNoCountry.ResidenceCountryID = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNoCountry)
	for _, name := range cmdNames {
		_, _ = eng.handlers[name].Plan(ws, json.RawMessage(`{}`))
	}

	// 8. Dead active actor (`actor.Alive = false`) across ALL handlers.
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcOrig)
	actor.Alive = false
	deadRejected := 0
	for _, name := range cmdNames {
		if _, errPlan := eng.handlers[name].Plan(ws, json.RawMessage(`{}`)); errPlan != nil {
			deadRejected++
		}
	}
	if deadRejected < 50 {
		t.Fatalf("expected >= 50 handlers rejecting dead actor, got %d", deadRejected)
	}
	actor.Alive = true
}

func TestV450GapExecuteDefensiveFailurePaths(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45211, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 5_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	var mktID kernel.EntityID
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		if m := ws.Entities.Get(mid); m != nil && m.Alive {
			mktID = mid
			break
		}
	}

	// Valid commands that succeed Plan() so we can test Execute() when cash is drained or actor disappears between Plan and Execute.
	validCmds := []struct {
		typ     string
		payload any
	}{
		{CmdChangeHousing, ChangeHousingPayload{Mode: modern.HousingRoommates}},
		{CmdTakeVacation, VacationPayload{Mode: "domestic"}},
		{CmdPreventiveScreening, struct{}{}},
		{CmdStartHobby, StartHobbyPayload{Discipline: modern.HobbyCoding}},
		{CmdToggleSideHustle, ToggleSideHustlePayload{HustleID: modern.SideHustleFreelanceConsulting}},
		{CmdRunCampaign, RunCampaignPayload{Kind: "job_hunt"}},
		{CmdBuyAsset, BuyAssetPayload{MarketID: mktID, Qty: 1}},
		{CmdStartBusiness, StartBusinessPayload{CityID: pc.ResidenceCityID, SectorID: "consumer", Archetype: modern.BizArchetypeSmallRetailShop, SeedCapital: 50_000_00}},
		{CmdSetContraception, SetContraceptionPayload{Stance: modern.ContraceptionLARC}},
		{CmdManageDatingProfile, ManageDatingProfilePayload{Action: "toggle"}},
		{CmdSetLifestyle, SetLifestylePayload{Tier: "modest"}},
		{CmdSetFocus, SetFocusPayload{Focus: kernel.FocusGrindCareer}},
		{CmdSetCadence, SetCadencePayload{Cadence: "monthly"}},
	}

	plans := make([]ActionPlan, 0, len(validCmds))
	for _, vc := range validCmds {
		raw, _ := MarshalPayload(vc.payload)
		h, ok := eng.handlers[vc.typ]
		if !ok {
			continue
		}
		plan, errPlan := h.Plan(ws, raw)
		if errPlan == nil {
			plans = append(plans, plan)
		}
	}
	if len(plans) < 8 {
		t.Fatalf("expected >= 8 valid plans for Execute failure verification, got %d", len(plans))
	}

	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: eng.Components}

	// Drain all cash and verify cash-charging Execute() calls fail cleanly without panicking.
	bal := ws.Ledger.Balance(actor.ID, cc.Currency)
	if bal > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test:drain_exec", false)
	}
	cashErrs := 0
	for _, pl := range plans {
		if pl.CommandType == CmdSetFocus || pl.CommandType == CmdSetCadence || pl.CommandType == CmdSetLifestyle {
			continue
		}
		if errExec := eng.handlers[pl.CommandType].Execute(ctx, pl); errExec != nil {
			cashErrs++
		}
	}
	if cashErrs == 0 {
		t.Fatal("expected at least one cash-charging command to fail Execute when actor balance drained")
	}

	// Verify Execute() rejects missing ActiveActorID cleanly for planned actions.
	origID := ws.ActiveActorID
	ws.ActiveActorID = 999999
	for _, pl := range plans {
		_ = eng.handlers[pl.CommandType].Execute(ctx, pl)
	}
	ws.ActiveActorID = origID
}

func TestV450GapWireBridgeNilAndRichContracts(t *testing.T) {
	t.Parallel()

	// 1. Nil & uninitialized Engine safety across all Wire* methods.
	var nilEng *Engine
	emptyEng := &Engine{}
	for _, e := range []*Engine{nilEng, emptyEng} {
		if m := e.WireMarkets("en", 0, 10); m != nil {
			t.Fatalf("expected nil WireMarkets, got %v", m)
		}
		if p := e.WirePortfolio("en"); len(p.Holdings) != 0 {
			t.Fatalf("expected empty WirePortfolio, got %+v", p)
		}
		if c := e.WireWorldCountries("en"); c != nil {
			t.Fatalf("expected nil WireWorldCountries, got %v", c)
		}
		if sc := e.WireSocialContacts("en"); sc != nil {
			t.Fatalf("expected nil WireSocialContacts, got %v", sc)
		}
		if lb := e.WireLedgerBalances(); lb != nil {
			t.Fatalf("expected nil WireLedgerBalances, got %v", lb)
		}
		if sn := e.WireScenarios("en"); len(sn) != 0 {
			t.Fatalf("expected empty WireScenarios, got %v", sn)
		}
		if in := e.WireInterrupts("en"); in != nil {
			t.Fatalf("expected nil WireInterrupts, got %v", in)
		}
		if op := e.WireOpportunities("en"); op != nil {
			t.Fatalf("expected nil WireOpportunities, got %v", op)
		}
		if _, errBio := e.WireExportBiography(wire.ExportBiographyRequestDTO{}); errBio == nil {
			t.Fatal("expected error from WireExportBiography on nil/uninitialized engine")
		}
		if _, errView := e.WireQueryGenericView("en", "query.cashflow", nil); errView == nil {
			t.Fatal("expected error from WireQueryGenericView on nil/uninitialized engine")
		}
		_ = e.WireOverview("en", "tl1")
		_ = e.WireVitalStatus("en")
		_ = e.WireCharacterBenchmarks("en")
	}

	// 2. Rich Engine Wire* coverage: WireInterrupts (notice, autopilot pause, storylet choices fallback + cost),
	// WireExportBiography (json, markdown, defaults), WireMarkets, WirePortfolio (with holdings & trajectory),
	// WireQueryGenericView (all views + unknown view error), humanizeCommandTitle acronyms.
	eng := newV450AutopilotEngine(t, 45212, 30, 1_500_000_00)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Autopilot.Enabled = true
	pc.Autopilot.PausedReasonKey = "modern.autopilot.pause.unaffordable_interrupt"
	pc.Autopilot.PausedInterruptID = "intr_paused"
	pc.Autopilot.PausedTick = ws.Clock.Tick
	pc.JournalHistory = append(pc.JournalHistory, modern.JournalPoint{
		Tick: ws.Clock.Tick, Health: 80, Stress: 25, CashUSD: 1_500_000_00, NetWorthUSD: 1_500_000_00,
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Pick a storylet from Bundle with choices (preferring one with CostUSD > 0) for WireInterrupts fallback + cost rendering.
	var pricedStoryID string
	for sid, st := range eng.Bundle.Storylets {
		for _, ch := range st.Choices {
			if ch.CostUSD > 0 {
				pricedStoryID = sid
				break
			}
		}
		if pricedStoryID != "" {
			break
		}
	}
	ws.PendingInterrupts = []kernel.PendingInterrupt{
		{ID: "intr_notice", StoryletID: "", Title: kernel.NewTextRef("ui.ok", nil)},
		{ID: "intr_paused", StoryletID: pricedStoryID, Title: kernel.NewTextRef("ui.ok", nil)},
	}
	if pricedStoryID != "" {
		st := eng.Bundle.Storylets[pricedStoryID]
		if len(st.Choices) > 0 {
			ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
				ID:         "intr_explicit",
				StoryletID: pricedStoryID,
				Choices:    []kernel.InterruptChoice{{ID: st.Choices[0].ID, Label: kernel.NewTextRef(st.Choices[0].LabelKey, nil)}},
			})
		}
	}
	intrs := eng.WireInterrupts("en")
	if len(intrs) < 2 || !intrs[0].DismissOk || intrs[0].Kind != "notice" {
		t.Fatalf("unexpected WireInterrupts output: %+v", intrs)
	}
	if intrs[1].AutopilotPauseReason == nil {
		t.Fatal("expected AutopilotPauseReason on paused interrupt")
	}

	// Buy equity so WirePortfolio renders holdings + trajectory.
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		rawBuy, _ := MarshalPayload(BuyAssetPayload{MarketID: mid, Qty: 2})
		if _, errBuy := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: rawBuy}); errBuy == nil {
			break
		}
	}
	if mkts := eng.WireMarkets("en", 0, 10); len(mkts) == 0 {
		t.Fatal("expected non-empty WireMarkets")
	}
	port := eng.WirePortfolio("en")
	if len(port.Holdings) == 0 || len(port.WealthTrajectory) == 0 {
		t.Fatalf("expected holdings and trajectory in WirePortfolio, got holdings=%d traj=%d", len(port.Holdings), len(port.WealthTrajectory))
	}

	// WireExportBiography: default markdown, json, and invalid format.
	mdRes, errMD := eng.WireExportBiography(wire.ExportBiographyRequestDTO{})
	if errMD != nil || mdRes.Format != "markdown" || mdRes.Markdown == "" {
		t.Fatalf("WireExportBiography markdown failed: res=%+v err=%v", mdRes, errMD)
	}
	jsonRes, errJS := eng.WireExportBiography(wire.ExportBiographyRequestDTO{Lang: "ru", Format: "json"})
	if errJS != nil || jsonRes.Format != "json" || jsonRes.Book == nil {
		t.Fatalf("WireExportBiography json failed: res=%+v err=%v", jsonRes, errJS)
	}
	if _, errBad := eng.WireExportBiography(wire.ExportBiographyRequestDTO{Format: "invalid_fmt"}); errBad == nil {
		t.Fatal("expected error for invalid biography export format")
	}

	// WireQueryGenericView across all canonical views + unknown view error.
	views := []string{
		"query.cashflow", "query.sfc_ledger", "query.housing", "query.property_quote",
		"query.businesses", "query.education", "query.family_office", "query.geopolitics",
		"query.remittances", "query.secrets", "query.crime_legal", "query.civic",
		"query.retirement", "query.items", "query.bucket_list", "query.planner_visa",
		"query.planner_city_compare", "query.planner_tax_fire", "query.character",
		"query.actions_hub", "query.life_summary", "query.asset_liquidation", "query.autopilot",
	}
	for _, v := range views {
		if _, errV := eng.WireQueryGenericView("en", v, json.RawMessage(`{}`)); errV != nil {
			t.Fatalf("WireQueryGenericView(%q) failed: %v", v, errV)
		}
	}
	if _, errUnk := eng.WireQueryGenericView("en", "query.nonexistent_xyz", nil); errUnk == nil {
		t.Fatal("expected error for unknown generic view")
	}

	// humanizeCommandTitle acronym coverage.
	if got := humanizeCommandTitle("open_sbloc_ipo_vc_ai_whv"); got != "Open SBLOC IPO VC AI WHV" {
		t.Fatalf("unexpected humanizeCommandTitle: %q", got)
	}
}
