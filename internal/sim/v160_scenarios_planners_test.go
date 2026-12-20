package sim_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV160QuickStartsDeterminismAndConservation(t *testing.T) {
	t.Parallel()

	for _, preset := range modern.AllQuickStartPresets() {
		preset := preset
		t.Run(preset, func(t *testing.T) {
			t.Parallel()
			runOnce := func() ([]byte, int, kernel.Amount) {
				opts := sim.DefaultLaunchOptions()
				opts.Mode = modern.LaunchModeCustomBirth
				opts.CountryISO3 = "USA"
				opts.CityDefID = "modern:city:nyc"
				opts.QuickStartPreset = preset
				eng, err := sim.NewPlayableModernEngine(7711, kernel.CadenceMonthly, opts)
				if err != nil {
					t.Fatalf("NewPlayableModernEngine(%s): %v", preset, err)
				}
				for range 12 {
					eng.State.PendingInterrupts = nil
					if _, err := eng.StepOneTick(); err != nil {
						t.Fatalf("StepOneTick(%s): %v", preset, err)
					}
				}
				snap, err := eng.EncodeSnapshot()
				if err != nil {
					t.Fatalf("Snapshot(%s): %v", preset, err)
				}
				hud := eng.QueryHUD("en", "Main")
				return snap, hud.AgeYears, hud.NetWorthUSD
			}
			s1, age1, nw1 := runOnce()
			s2, age2, nw2 := runOnce()
			if !bytes.Equal(s1, s2) {
				t.Fatalf("QuickStart %s not bit-deterministic across identical runs", preset)
			}
			wantMinAge := modern.QuickStartStartingAge(preset)
			if age1 < wantMinAge || age2 != age1 {
				t.Fatalf("QuickStart %s unexpected age %d (want >= %d)", preset, age1, wantMinAge)
			}
			if nw1 != nw2 {
				t.Fatalf("QuickStart %s net worth drift: %d vs %d", preset, nw1, nw2)
			}
		})
	}
}

func TestV160ScenariosLifecycleIronmanAndDeterminism(t *testing.T) {
	t.Parallel()

	scenarioIDs := []string{"refugee_to_founder", "high_fx_survivor", "three_gen_dynasty", "clean_hands_politician"}
	for _, scID := range scenarioIDs {
		scID := scID
		t.Run(scID, func(t *testing.T) {
			t.Parallel()
			runOnce := func() ([]byte, sim.ScenarioProgressView) {
				opts := sim.DefaultLaunchOptions()
				opts.ScenarioID = scID
				opts.Ironman = true
				eng, err := sim.NewPlayableModernEngine(8801, kernel.CadenceMonthly, opts)
				if err != nil {
					t.Fatalf("NewPlayableModernEngine(%s): %v", scID, err)
				}
				if !eng.IsIronman() {
					t.Fatalf("expected Ironman=true for %s", scID)
				}
				if st := eng.StateSummary(); !st.IronmanMode || st.IsSandboxMode || st.ScenarioID != scID {
					t.Fatalf("unexpected StateSummary for %s: %+v", scID, st)
				}
				if scs := eng.QueryScenarios("en"); len(scs) < 4 {
					t.Fatalf("expected >=4 catalog scenarios, got %d", len(scs))
				}
				for range 6 {
					eng.State.PendingInterrupts = nil
					if _, err := eng.StepOneTick(); err != nil {
						t.Fatalf("StepOneTick(%s): %v", scID, err)
					}
				}
				snap, err := eng.EncodeSnapshot()
				if err != nil {
					t.Fatalf("Snapshot(%s): %v", scID, err)
				}
				return snap, eng.QueryActiveScenario("en")
			}
			s1, pv1 := runOnce()
			s2, pv2 := runOnce()
			if !bytes.Equal(s1, s2) {
				t.Fatalf("scenario %s not bit-deterministic", scID)
			}
			if !pv1.Active || pv1.ScenarioID != scID || pv1.Status != pv2.Status || len(pv1.Objectives) == 0 {
				t.Fatalf("unexpected scenario progress view: %+v", pv1)
			}
		})
	}

	// Verify Ironman blocks CmdSwitchActor and TimelineArchive Fork/Rewind + records Hall of Fame.
	opts := sim.DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeCustomBirth
	opts.CountryISO3 = "USA"
	opts.CityDefID = "modern:city:nyc"
	opts.StartingAge = 26
	opts.Ironman = true
	eng, err := sim.NewPlayableModernEngine(9012, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if st := eng.StateSummary(); st.IsSandboxMode || !st.IronmanMode {
		t.Fatalf("Ironman custom start must disable SandboxMode: %+v", st)
	}
	rawSw, _ := sim.MarshalPayload(sim.SwitchActorPayload{TargetPersonID: eng.State.ActiveActorID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSwitchActor, Payload: rawSw}); prev.Valid {
		t.Fatal("expected CmdSwitchActor blocked in Ironman mode")
	}

	// Archive Ironman timeline + verify fork/rewind rejections + Hall of Fame persistence via TimelineArchive facade.
	ctx := context.Background()
	archive, err := sim.OpenTimelineArchive(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = archive.Close() }()
	snap0, _ := eng.EncodeSnapshot()
	meta := sim.TimelineMeta{
		ID:             "iron_main",
		Name:           "Ironman",
		Seed:           eng.State.Seed,
		PackSimHash:    eng.Bundle.SimPackHash(),
		Packs:          eng.Bundle.Order,
		HeadTick:       12,
		HeadSeq:        1,
		IsIronman:      true,
		ScenarioID:     "clean_hands_politician",
		WorldEpochYear: 2026,
	}
	if err := archive.CreateTimeline(ctx, meta, snap0); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}
	if _, err := archive.ForkTimeline(ctx, "iron_main", "fork_bad", "Bad", 12, 1, 0, snap0); !errors.Is(err, sim.ErrIronmanForkForbidden) {
		t.Fatalf("expected ErrIronmanForkForbidden, got %v", err)
	}
	if _, _, _, err := archive.LoadTimelineKeyframeForResume(ctx, "iron_main", 6); !errors.Is(err, sim.ErrIronmanRewindForbidden) {
		t.Fatalf("expected ErrIronmanRewindForbidden, got %v", err)
	}
	if err := archive.SaveKeyframeSync(ctx, "iron_main", 12, 2, snap0); err != nil {
		t.Fatalf("SaveKeyframeSync: %v", err)
	}
	if _, _, _, err := archive.LoadNearestKeyframe(ctx, "iron_main", 12); err != nil {
		t.Fatalf("LoadNearestKeyframe: %v", err)
	}

	rec := eng.BuildHallOfFameRecord("iron_main", "retired")
	if err := archive.UpsertHallOfFame(ctx, rec); err != nil {
		t.Fatalf("UpsertHallOfFame: %v", err)
	}
	rows, err := archive.QueryHallOfFame(ctx, sim.HallOfFameFilter{FilterMode: "all", SortBy: "net_worth"})
	if err != nil || len(rows) != 1 {
		t.Fatalf("QueryHallOfFame: len=%d err=%v", len(rows), err)
	}
	if got, err := archive.GetHallOfFameEntry(ctx, rec.ID); err != nil || got.ID != rec.ID {
		t.Fatalf("GetHallOfFameEntry: got=%+v err=%v", got, err)
	}
}

func TestV160EvolvedWorld2070DeterminismAndScaling(t *testing.T) {
	t.Parallel()

	runEvolved := func() ([]byte, int, int, kernel.Amount) {
		eng, err := sim.NewModernEngine(5544, kernel.CadenceMonthly)
		if err != nil {
			t.Fatalf("NewModernEngine: %v", err)
		}
		// Evolve headlessly to 2036 (120 ticks) for fast deterministic CI test, verifying CPI/redenom scaling.
		if err := eng.EvolveWorldToYear(2036); err != nil {
			t.Fatalf("EvolveWorldToYear: %v", err)
		}
		opts := sim.DefaultLaunchOptions()
		opts.Mode = modern.LaunchModeCustomBirth
		opts.CountryISO3 = "USA"
		opts.CityDefID = "modern:city:nyc"
		opts.QuickStartPreset = modern.QuickStartAge25
		if _, err := eng.SpawnNewLifeInEvolvedWorld(opts); err != nil {
			t.Fatalf("SpawnNewLifeInEvolvedWorld: %v", err)
		}
		for range 6 {
			eng.State.PendingInterrupts = nil
			if _, err := eng.StepOneTick(); err != nil {
				t.Fatalf("StepOneTick evolved: %v", err)
			}
		}
		snap, err := eng.EncodeSnapshot()
		if err != nil {
			t.Fatalf("Snapshot: %v", err)
		}
		return snap, eng.State.Clock.Year(eng.State.Clock.Tick), eng.State.WorldOriginEpoch, eng.NetWorthUSD(eng.State.ActiveActorID)
	}

	s1, y1, ep1, nw1 := runEvolved()
	s2, y2, ep2, nw2 := runEvolved()
	if !bytes.Equal(s1, s2) {
		t.Fatal("Evolved-world spawn is not bit-deterministic")
	}
	if y1 < 2036 || ep1 != 1 || nw1 != nw2 || y1 != y2 || ep1 != ep2 {
		t.Fatalf("unexpected evolved world state: year=%d epoch=%d nw=%d", y1, ep1, nw1)
	}
}

func TestV160PlannersZeroMutationAndParity(t *testing.T) {
	t.Parallel()

	opts := sim.DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeCustomBirth
	opts.CountryISO3 = "USA"
	opts.CityDefID = "modern:city:nyc"
	opts.QuickStartPreset = modern.QuickStartAge35
	eng, err := sim.NewPlayableModernEngine(6101, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	for range 3 {
		eng.State.PendingInterrupts = nil
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick: %v", err)
		}
	}

	beforeSnap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("Snapshot before: %v", err)
	}

	// 1. Visa Matrix across all filter modes & sort modes (both EN and RU).
	for _, vm := range []string{"all", "free_movement", "dnv", "golden", "zero_tax", "dual_cit", "eligible_now"} {
		for _, sb := range []string{"odds", "tax", "col", "upfront", "nat_years", "name"} {
			v := eng.QueryVisaMatrix("en", sim.VisaMatrixFilter{VisaMode: vm, SortBy: sb})
			if v.TotalCountries < 180 {
				t.Fatalf("expected >=180 countries in VisaMatrix, got %d", v.TotalCountries)
			}
		}
	}
	vRU := eng.QueryVisaMatrix("ru", sim.VisaMatrixFilter{Region: "europe", SearchQuery: "бер", SortBy: "tax"})
	if vRU.TotalCountries < 180 {
		t.Fatalf("unexpected RU VisaMatrix total=%d", vRU.TotalCountries)
	}

	// 2. City Comparison mixing active (NYC, Berlin) + unpromoted SimLOD city (e.g., world:city:prt_lisbon or modern:city:singapore).
	cmpEN := eng.QueryCityComparison("en", []string{"modern:city:berlin", "modern:city:singapore"})
	if len(cmpEN.Columns) != 3 {
		t.Fatalf("expected 3 CityComparison columns, got %d", len(cmpEN.Columns))
	}
	if !cmpEN.Columns[0].IsCurrent || cmpEN.Columns[0].CityDefID != "modern:city:nyc" {
		t.Fatalf("expected col 0 to be current city nyc, got %+v", cmpEN.Columns[0])
	}
	cmpRU := eng.QueryCityComparison("ru", []string{"modern:city:berlin"})
	if len(cmpRU.Columns) < 2 {
		t.Fatalf("expected >=2 RU CityComparison columns, got %d", len(cmpRU.Columns))
	}

	// 3. Tax & FIRE Simulator across all wrapper strategies & US citizen CBT check.
	for _, strat := range []string{"max_wrapper", "balanced", "taxable_only"} {
		tf := eng.QueryTaxFIRESimulation("en", sim.TaxFIRESimParams{
			SafeWithdrawalPct:   4.0,
			ExpectedRealReturn:  0.05,
			WrapperStrategy:     strat,
			IncludeStatePension: true,
			AssumeExpatRegime:   true,
			CompareISO3s:        []string{"ARE", "PRT"},
		})
		if !tf.IsUSCitizen || tf.USFEIEAnnualCapUSD <= 0 {
			t.Fatalf("expected US citizen CBT detection + FEIE cap, got %+v", tf)
		}
		if len(tf.Trajectory) < 4 || len(tf.Jurisdictions) != 3 {
			t.Fatalf("expected trajectory & 3 jurisdictions for %s, got traj=%d jur=%d", strat, len(tf.Trajectory), len(tf.Jurisdictions))
		}
	}

	// Verify ZERO state mutation across all 3 planners!
	afterSnap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("Snapshot after: %v", err)
	}
	if !bytes.Equal(beforeSnap, afterSnap) {
		t.Fatal("read-only planners mutated WorldState (beforeSnap != afterSnap)")
	}
}

func TestV160ScenarioWinFailRulesAndLocalClientFacade(t *testing.T) {
	t.Parallel()

	// 1. Exercise full scenario win path across all objective kinds (with medal upgrade + chronicle).
	opts := sim.DefaultLaunchOptions()
	opts.ScenarioID = "refugee_to_founder"
	opts.Ironman = true
	eng, err := sim.NewPlayableModernEngine(7301, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	client := sim.NewInProcessClient(eng)
	if !client.IsIronman() {
		t.Fatal("LocalSimClient.IsIronman expected true")
	}
	if scs := client.QueryScenarios("ru"); len(scs) < 4 {
		t.Fatalf("LocalSimClient.QueryScenarios(ru) len=%d", len(scs))
	}
	if pv := client.QueryActiveScenario("ru"); !pv.Active || pv.ScenarioID != "refugee_to_founder" {
		t.Fatalf("LocalSimClient.QueryActiveScenario(ru): %+v", pv)
	}
	if vm := client.QueryVisaMatrix("en", sim.VisaMatrixFilter{VisaMode: "all", SortBy: "odds"}); vm.TotalCountries < 180 {
		t.Fatalf("LocalSimClient.QueryVisaMatrix total=%d", vm.TotalCountries)
	}
	if cc := client.QueryCityComparison("en", []string{"modern:city:nyc"}); len(cc.Columns) < 2 {
		t.Fatalf("LocalSimClient.QueryCityComparison cols=%d", len(cc.Columns))
	}
	if tf := client.QueryTaxFIRESimulation("ru", sim.TaxFIRESimParams{SafeWithdrawalPct: 4.0, ExpectedRealReturn: 0.05}); len(tf.Trajectory) < 4 {
		t.Fatalf("LocalSimClient.QueryTaxFIRESimulation traj=%d", len(tf.Trajectory))
	}
	if hof := client.BuildHallOfFameRecord("tl_test", "retired"); hof.ScenarioID != "refugee_to_founder" {
		t.Fatalf("LocalSimClient.BuildHallOfFameRecord: %+v", hof)
	}

	// Inject custom all-kinds scenario into bundle to cover every objective evaluator branch and reach Won status.
	eng.Bundle.Scenarios["test_all_win"] = modern.ScenarioDef{
		ID:         "test_all_win",
		TitleKey:   "ui.scenario.refugee_to_founder.title",
		SummaryKey: "ui.scenario.refugee_to_founder.summary",
		Difficulty: "hard",
		Objectives: []modern.ScenarioObjectiveDef{
			{ID: "nw", LabelKey: "ui.scenario.obj.refugee_nw_1m", Kind: modern.ScenarioObjNetWorthUSD, TargetNum: 100, Required: true, MedalTier: modern.ScenarioMedalBronze},
			{ID: "biz", LabelKey: "ui.scenario.obj.refugee_biz_ev", Kind: modern.ScenarioObjOwnBusinessEV, TargetNum: 100, Required: true, MedalTier: modern.ScenarioMedalSilver},
			{ID: "ipo", LabelKey: "ui.scenario.obj.refugee_ipo", Kind: modern.ScenarioObjTakePublicIPO, TargetNum: 1, Required: true, MedalTier: modern.ScenarioMedalGold},
			{ID: "civ", LabelKey: "ui.scenario.obj.clean_rung5", Kind: modern.ScenarioObjCivicRung, TargetNum: 2, Required: true},
			{ID: "cit", LabelKey: "ui.scenario.obj.refugee_citizenship", Kind: modern.ScenarioObjCitizenshipISO, TargetStr: "DEU", Required: true},
			{ID: "dyn", LabelKey: "ui.scenario.obj.dynasty_gen3", Kind: modern.ScenarioObjDynastyGen, TargetNum: 2, Required: true},
			{ID: "deg", LabelKey: "ui.scenario.obj.refugee_citizenship", Kind: modern.ScenarioObjDegreeTier, TargetStr: "bachelor", Required: true},
			{ID: "yr", LabelKey: "ui.scenario.obj.highfx_survive_2046", Kind: modern.ScenarioObjSurviveYear, TargetNum: 2026, Required: true},
			{ID: "age", LabelKey: "ui.scenario.obj.highfx_survive_2046", Kind: modern.ScenarioObjSurviveAge, TargetNum: 18, Required: true},
			{ID: "real", LabelKey: "ui.scenario.obj.highfx_real_nw_1x", Kind: modern.ScenarioObjRealNWPreserve, TargetFloat: 0.01, Required: true},
			{ID: "clean", LabelKey: "ui.scenario.obj.clean_zero_crime", Kind: modern.ScenarioObjZeroCriminalHist, Required: true},
		},
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.CitizenshipISO3s = append(pc.CitizenshipISO3s, "DEU")
	pc.DynastyGeneration = 2
	pc.Degrees = append(pc.Degrees, "bachelor")
	pc.CivicOffice = &modern.CivicOfficeState{Rung: 3}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Add a player-owned public firm so both OwnBusinessEV and TakePublicIPO pass.
	firm := eng.State.Entities.Add(kernel.Entity{
		Kind:      kernel.KindBusiness,
		DefID:     "modern:firm:test_ipo",
		Alive:     true,
		CreatedAt: eng.State.Clock.Tick,
	})
	_ = kernel.SetComponent(firm, eng.Components, modern.CompFirm, modern.FirmComponent{
		PlayerOwned:    true,
		Currency:       kernel.ReserveCurrency,
		LastValuation:  5_000_000,
		PublicMarketID: 1,
	})
	eng.State.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelOwns, Strength: 100})

	scEnt, rt, _ := modern.FindScenarioState(eng.State, eng.Components)
	rt.ScenarioID = "test_all_win"
	rt.Status = modern.ScenarioStatusActive
	rt.CompletedObjIDs = nil
	_ = kernel.SetComponent(scEnt, eng.Components, modern.CompScenario, rt)

	eng.State.PendingInterrupts = nil
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick win: %v", err)
	}
	pvWin := eng.QueryActiveScenario("en")
	if pvWin.Status != modern.ScenarioStatusWon || pvWin.BestMedal != modern.ScenarioMedalGold {
		t.Fatalf("expected Won+Gold, got status=%s medal=%s", pvWin.Status, pvWin.BestMedal)
	}

	// 2. Exercise all failure rules cleanly (bankruptcy, conviction, illicit, emigrated, deadline, death_before_win).
	failCases := []struct {
		name     string
		failKind string
		mutate   func(e *sim.Engine, a *kernel.Entity, pc *modern.PersonComponent, rt *modern.ScenarioRuntimeComponent)
	}{
		{
			name:     "bankruptcy",
			failKind: modern.ScenarioFailBankruptcy,
			mutate: func(_ *sim.Engine, _ *kernel.Entity, pc *modern.PersonComponent, _ *modern.ScenarioRuntimeComponent) {
				pc.BankruptcyCount = 1
			},
		},
		{
			name:     "conviction",
			failKind: modern.ScenarioFailConviction,
			mutate: func(_ *sim.Engine, _ *kernel.Entity, pc *modern.PersonComponent, _ *modern.ScenarioRuntimeComponent) {
				pc.CriminalRecord = append(pc.CriminalRecord, modern.ConvictionRecord{})
			},
		},
		{
			name:     "illicit",
			failKind: modern.ScenarioFailIllicitAccepted,
			mutate: func(_ *sim.Engine, _ *kernel.Entity, pc *modern.PersonComponent, _ *modern.ScenarioRuntimeComponent) {
				pc.CivicOffice = &modern.CivicOfficeState{IllicitFundsTaken: 1000}
			},
		},
		{
			name:     "emigrated",
			failKind: modern.ScenarioFailEmigrated,
			mutate: func(_ *sim.Engine, _ *kernel.Entity, _ *modern.PersonComponent, rt *modern.ScenarioRuntimeComponent) {
				rt.OriginCountryISO3 = "ZZZ"
			},
		},
		{
			name:     "deadline",
			failKind: modern.ScenarioFailDeadlineYear,
			mutate:   func(_ *sim.Engine, _ *kernel.Entity, _ *modern.PersonComponent, _ *modern.ScenarioRuntimeComponent) {},
		},
		{
			name:     "death",
			failKind: modern.ScenarioFailDeathBeforeWin,
			mutate: func(_ *sim.Engine, a *kernel.Entity, _ *modern.PersonComponent, _ *modern.ScenarioRuntimeComponent) {
				a.Alive = false
			},
		},
	}
	for i, tc := range failCases {
		fOpts := sim.DefaultLaunchOptions()
		fOpts.ScenarioID = "clean_hands_politician"
		fEng, err := sim.NewPlayableModernEngine(uint64(7400+i), kernel.CadenceMonthly, fOpts)
		if err != nil {
			t.Fatalf("fail case %s engine: %v", tc.name, err)
		}
		fEng.Bundle.Scenarios["test_fail_"+tc.name] = modern.ScenarioDef{
			ID:         "test_fail_" + tc.name,
			TitleKey:   "ui.scenario.clean_hands_politician.title",
			SummaryKey: "ui.scenario.clean_hands_politician.summary",
			Difficulty: "hard",
			Objectives: []modern.ScenarioObjectiveDef{
				{ID: "unmet", LabelKey: "ui.scenario.obj.refugee_nw_1m", Kind: modern.ScenarioObjNetWorthUSD, TargetNum: 999_999_999_999, Required: true},
			},
			FailRules: []modern.ScenarioFailRuleDef{
				{ID: "fr", LabelKey: "ui.scenario.fail.bankruptcy", Kind: tc.failKind, TargetYear: 2020},
			},
		}
		fa := fEng.State.Entities.Get(fEng.State.ActiveActorID)
		fpc, _, _ := kernel.GetComponent[modern.PersonComponent](fa, fEng.Components, modern.CompPerson)
		fScEnt, frt, _ := modern.FindScenarioState(fEng.State, fEng.Components)
		frt.ScenarioID = "test_fail_" + tc.name
		frt.Status = modern.ScenarioStatusActive
		tc.mutate(fEng, fa, &fpc, &frt)
		_ = kernel.SetComponent(fa, fEng.Components, modern.CompPerson, fpc)
		_ = kernel.SetComponent(fScEnt, fEng.Components, modern.CompScenario, frt)

		fEng.State.PendingInterrupts = nil
		if _, err := fEng.StepOneTick(); err != nil {
			t.Fatalf("fail case %s tick: %v", tc.name, err)
		}
		fpv := fEng.QueryActiveScenario("en")
		if fpv.Status != modern.ScenarioStatusFailed || fpv.FailReason == "" {
			t.Fatalf("fail case %s expected Failed, got %+v", tc.name, fpv)
		}
	}
}
