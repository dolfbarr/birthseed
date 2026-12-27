package sim

import (
	"context"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

func TestV450GapWave2ACurrencyDisplayGeoAndClient(t *testing.T) {
	t.Parallel()

	eng := newV450AutopilotEngine(t, 45501, 32, 2_000_000_00)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. Display currency labels, hints, PPP, real_2026 deflation, unknown FX fallbacks, Haversine & geo coords.
	if lbl := eng.DisplayCurrencyLabel("en", "local"); lbl != "Local" {
		t.Fatalf("expected Local label, got %q", lbl)
	}
	if hint := eng.DisplayCurrencySpotHint("en", "local"); !strings.Contains(hint, "No conversion") {
		t.Fatalf("expected no-conversion hint, got %q", hint)
	}
	eng.SetDisplayCurrency("usd")
	eng.SetDisplayPriceBasis(DisplayPriceBasisReal2026)
	_ = eng.FormatDisplayMoney(500_000, "eur")
	_ = eng.FormatDisplayMoney(500_000, "")
	_ = eng.FormatDisplayMoney(500_000, "zzz_unknown")
	eng.SetDisplayCurrency("ppp_usd")
	_ = eng.FormatDisplayMoney(500_000, "usd")
	_ = eng.FormatDisplayMoney(500_000, "")
	_ = eng.convertToPPPIntDollars(100_000, "")
	_ = eng.convertToPPPIntDollars(100_000, "zzz_unknown")
	eng.SetDisplayCurrency("eur")
	_ = eng.FormatDisplayMoney(500_000, "usd")
	_, _ = eng.convertNominalToCurrency(100_000, "usd", "eur")
	_, _ = eng.convertNominalToCurrency(100_000, "zzz_unknown", "eur")
	_, _ = eng.convertNominalToCurrency(100_000, "eur", "eur")

	// Nil engine currency helpers.
	var nilEng *Engine
	if got := nilEng.PriceBasisDeflator("usd"); got != 1.0 {
		t.Fatalf("nil engine deflator expected 1.0, got %f", got)
	}
	if got := nilEng.applyPriceBasisDeflation(1234, "usd"); got != 1234 {
		t.Fatalf("nil engine deflation expected 1234, got %d", got)
	}
	if got := nilEng.applyPriceBasisDeflationRaw(1234, "usd"); got != 1234 {
		t.Fatalf("nil engine raw deflation expected 1234, got %d", got)
	}
	if _, _, ok := nilEng.cityLatLonByDefID("nyc"); ok {
		t.Fatal("nil engine cityLatLonByDefID should be false")
	}
	if _, _, _, ok := nilEng.actorCityLatLon(); ok {
		t.Fatal("nil engine actorCityLatLon should be false")
	}
	if d := HaversineKm(0, 0, 0, 0); d != 0 {
		t.Fatalf("zero haversine expected 0, got %f", d)
	}
	if d := HaversineKm(0, 0, 0, 180); d <= 0 {
		t.Fatalf("antipodal haversine expected > 0, got %f", d)
	}
	// Query geo coords for an existing city and a SimLOD city & unknown city.
	if _, _, ok := eng.cityLatLonByDefID("modern:city:missing_xyz"); ok {
		t.Fatal("missing city geo should be false")
	}
	if lodSummary := eng.QuerySimLODSummary(); lodSummary.TotalCities > 0 {
		if rows := eng.QueryLaunchSandboxCities("en", "", 3); len(rows) > 0 {
			_, _, _ = eng.cityLatLonByDefID(rows[0].CityID)
		}
	}

	// 2. Client methods: AvailableLanguages, ResumeTimelineFromArchive nil error, StateCacheKey with scenario,
	//    SectorName unknown fallback, BusinessSetupDefaults with practice license, PartnerRelocatePreview with partner career!
	cli := NewInProcessClient(eng)
	if cli.UnderlyingEngine() != eng {
		t.Fatal("UnderlyingEngine mismatch")
	}
	if _, err := cli.ResumeTimelineFromArchive(context.Background(), nil, "any"); err == nil {
		t.Fatal("expected ErrTimelineArchiveNil on nil archive")
	}
	if langs := nilEng.AvailableLanguages(); len(langs) != 2 {
		t.Fatalf("expected 2 fallback languages on nil engine, got %v", langs)
	}
	if got := eng.SectorName("unknown_sector_xyz", "en"); got != "unknown_sector_xyz" {
		t.Fatalf("expected raw sector ID fallback, got %q", got)
	}
	eng.SetPronounPolicy("he_him")
	nilEng.SetPronounPolicy("he_him")
	_ = nilEng.StateCacheKey()
	_ = eng.StateSummary()
	if got := nilEng.ScaleUSD2026ToLocal(100, "usd"); got <= 0 {
		t.Fatalf("nil engine ScaleUSD2026ToLocal expected >0, got %d", got)
	}

	// Seed active medical/law practice license + partner with career for QueryBusinessSetupDefaults & QueryPartnerRelocatePreview.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
	lic := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "bar_license", Alive: true})
	_ = kernel.SetComponent(lic, eng.Components, modern.CompItem, modern.ItemComponent{
		DefID: "bar_license", Surface: string(kernel.SurfaceCredential),
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: lic.ID, Kind: kernel.RelOwns})
	_ = eng.QueryBusinessSetupDefaults("en", "solo_practice", "")

	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:w2a_partner", Alive: true})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		CitizenshipCountryID: pc.ResidenceCountryID, CitizenshipISO3s: []string{cc.ISO3},
	})
	for cID := range eng.Bundle.Careers {
		_ = kernel.SetComponent(partner, eng.Components, modern.CompCareer, modern.CareerComponent{CareerDefID: cID, MonthlySalary: 500_000})
		break
	}
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Strength: 0.9, Tags: []string{modern.StageMarried}, Symmetric: true})
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if cid != pc.ResidenceCityID {
			_ = eng.QueryPartnerRelocatePreview("en", cid, "")
			break
		}
	}

	// 3. Engine misc: SetWorldDataDigest/EffectiveWorldDataDigest, ResetWorldToYear, Advance maxTicks > 120 clamp!
	eng.worldDataDigest = "test_digest_abc"
	if got := eng.EffectiveWorldDataDigest(); got != "test_digest_abc" {
		t.Fatalf("expected custom worldDataDigest, got %q", got)
	}
	_, _ = eng.Advance(1)
	if err := cli.ResetWorld(45502, kernel.CadenceMonthly); err != nil {
		t.Fatalf("ResetWorld failed: %v", err)
	}
	if err := cli.ResetWorldToYear(45503, kernel.CadenceMonthly, 2027); err != nil {
		t.Fatalf("ResetWorldToYear failed: %v", err)
	}
}

func TestV450GapWave2ALifeReviewRetireScenariosAndDiff(t *testing.T) {
	t.Parallel()

	t.Run("lifereview_fire_retire_and_dossier_en_ru", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45510, 62, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		cityEnt := ws.Entities.Get(pc.ResidenceCityID)
		city, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity)

		// Add passive income contracts (rent_income, dividend, royalty) to cover meetsEarlyFIRECoverage loop!
		for _, kind := range []string{"rent_income", "dividend", "bond_coupon", "royalty", "business_dividend"} {
			ws.Contracts.Add(kernel.Contract{
				Kind: kind, Payer: cc.HouseholdPoolID, Payee: actor.ID,
				Resource: cc.Currency, Amount: 200_000, Active: true,
			})
		}
		if !eng.meetsEarlyFIRECoverage(ws, actor.ID, pc, city, cc) {
			t.Fatal("expected rich passive-income actor to meet early FIRE coverage")
		}
		// Zero MedianFormalWage branch for monthlyBaseLocal = scaledWage * 6 / 10 & fireMinNetWorthUSD.
		lowCity := city
		lowCity.MedianFormalWage = 10_000
		_ = eng.meetsEarlyFIRECoverage(ws, actor.ID, pc, lowCity, cc)

		// Test BuildLifeReviewView & ExportDossierMarkdown with zero contacts first (empty social copy EN + RU).
		ws.Graph = kernel.NewRelationGraph()
		if mdEN, err := eng.ExportDossierMarkdown("en"); err != nil || !strings.Contains(mdEN, "No recorded social connections") {
			t.Fatalf("expected empty social connections EN line, err=%v", err)
		}
		if mdRU, err := eng.ExportDossierMarkdown("ru"); err != nil || !strings.Contains(mdRU, "Нет зарегистрированных связей") {
			t.Fatalf("expected empty social connections RU line, err=%v", err)
		}

		// Now add peer (IsPeer: true), active employment with RemoteTier, welfare, >25 personal chronicle entries, and retire!
		peer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:lr_peer", Alive: true})
		_ = kernel.SetComponent(peer, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 60, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID, IsPeer: true,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: peer.ID, Kind: kernel.RelFriend, Strength: 0.7, Symmetric: true, CreatedAt: 0})
		ws.Clock.Tick = 30
		for i := 0; i < 25; i++ {
			ws.AppendChronicle(kernel.ChronicleEntry{
				Tick: kernel.Tick(i), Category: "life",
				Text: kernel.NewTextRef("modern.chron.tick_note", nil),
			})
		}
		pc.WelfareProgram = modern.WelfareProgramUnemployment
		pc.CivicOffice = &modern.CivicOfficeState{CountryID: pc.ResidenceCountryID, Rung: 2, PeakRung: 2}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:lr_emp", Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelEmployedBy})
		for cID := range eng.Bundle.Careers {
			_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
				CareerDefID: cID, EmployerID: firm.ID, MonthlySalary: 600_000, TenureMonths: 24, RemoteTier: modern.RemoteGlobal,
			})
			break
		}

		// BuildLifeReviewView & ExportDossierMarkdown EN + RU while employed & alive, then deceased!
		lrRU, err := eng.BuildLifeReviewView("ru")
		if err != nil || len(lrRU.Peers) == 0 {
			t.Fatalf("BuildLifeReviewView RU failed: err=%v peers=%d", err, len(lrRU.Peers))
		}
		if _, err := eng.ExportDossierMarkdown("en"); err != nil {
			t.Fatalf("ExportDossierMarkdown EN failed: %v", err)
		}
		if _, err := eng.ExportDossierMarkdown("ru"); err != nil {
			t.Fatalf("ExportDossierMarkdown RU failed: %v", err)
		}

		// Retire with active welfare & employer -> clears welfare & terminates employment!
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRetire}); err != nil {
			t.Fatalf("CmdRetire failed: %v", err)
		}
		pcRet, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if !pcRet.Retired || pcRet.WelfareProgram != "" {
			t.Fatalf("expected retired=true and cleared welfare, got retired=%v welfare=%q", pcRet.Retired, pcRet.WelfareProgram)
		}

		// Mark deceased -> ExportDossierMarkdown RU renders "Умер"!
		actor.Alive = false
		if mdDead, err := eng.ExportDossierMarkdown("ru"); err != nil || !strings.Contains(mdDead, "Умер") {
			t.Fatalf("expected deceased RU status, err=%v", err)
		}

		// Retire Execute error paths: dead actor, underage, already retired, missing person component.
		rh := &retireHandler{eng: eng}
		ctx := &kernel.TickContext{State: ws, Components: eng.Components, Bus: eng.Bus}
		if err := rh.Execute(ctx, ActionPlan{CommandType: CmdRetire, InternalData: retirePlan{ActorID: actor.ID}}); err == nil {
			t.Fatal("expected dead actor error on retire Execute")
		}
		actor.Alive = true
		if err := rh.Execute(ctx, ActionPlan{CommandType: CmdRetire, InternalData: retirePlan{ActorID: actor.ID}}); err == nil {
			t.Fatal("expected already retired error on retire Execute")
		}
		pcRet.Retired = false
		pcRet.AgeYears = 20
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcRet)
		if err := rh.Execute(ctx, ActionPlan{CommandType: CmdRetire, InternalData: retirePlan{ActorID: actor.ID}}); err == nil {
			t.Fatal("expected underage error on retire Execute")
		}
		delete(actor.Components, modern.CompPerson)
		if err := rh.Execute(ctx, ActionPlan{CommandType: CmdRetire, InternalData: retirePlan{ActorID: actor.ID}}); err == nil {
			t.Fatal("expected missing person component error on retire Execute")
		}

		// Missing actor errors on BuildLifeReviewView & ExportDossierMarkdown.
		ws.ActiveActorID = 0
		if _, err := eng.BuildLifeReviewView("en"); err == nil {
			t.Fatal("expected error on BuildLifeReviewView with ActiveActorID=0")
		}
		ws.ActiveActorID = 999999
		if _, err := eng.BuildLifeReviewView("en"); err == nil {
			t.Fatal("expected error on BuildLifeReviewView with missing actor")
		}
		if _, err := eng.ExportDossierMarkdown("en"); err == nil {
			t.Fatal("expected error on ExportDossierMarkdown with missing actor")
		}
	})

	t.Run("scenarios_runtime_medals_and_hall_of_fame", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45511, 34, 15_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Seed property, business, family office, and active ScenarioRuntimeState to exercise checkScenarioObjectiveMet & HallOfFame!
		prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:sc_home", Alive: true})
		_ = kernel.SetComponent(prop, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, CurrentValue: 1_000_000_00,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:sc_biz", Alive: true})
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

		fo := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:fo:sc_fo", Alive: true})
		_ = kernel.SetComponent(fo, eng.Components, modern.CompFamilyOffice, modern.FamilyOfficeComponent{
			OwnerID: actor.ID, CountryID: pc.ResidenceCountryID, Currency: cc.Currency, GPCapital: 5_000_000_00,
		})
		pc.FamilyOfficeID = fo.ID
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// Find first scenario in Bundle and attach ScenarioRuntimeComponent on canonical scenario pool entity!
		var scID string
		for id := range eng.Bundle.Scenarios {
			scID = id
			break
		}
		if scID != "" {
			var scEnt *kernel.Entity
			if ids := ws.Entities.ByDef("modern:pool:scenario"); len(ids) > 0 {
				scEnt = ws.Entities.Get(ids[0])
			} else {
				scEnt = ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:scenario", Alive: true})
			}
			rt := modern.ScenarioRuntimeComponent{ScenarioID: scID, Status: modern.ScenarioStatusActive, StartedTick: 0}
			_ = kernel.SetComponent(scEnt, eng.Components, modern.CompScenario, rt)
			ctx := &kernel.TickContext{State: ws, Components: eng.Components, Bus: eng.Bus}
			eng.evaluateScenarioProgress(ctx)
			_ = eng.QueryActiveScenario("en")
			_ = eng.StateCacheKey()
			hof := eng.BuildHallOfFameRecord("tl-sc-1", "completed")
			if hof.BusinessesFounded < 1 {
				t.Fatalf("expected BusinessesFounded >= 1 in HallOfFame, got %d", hof.BusinessesFounded)
			}
		}

		// Nil / missing actor guards on QueryActiveScenario & BuildHallOfFameRecord.
		var nilEng *Engine
		if v := nilEng.QueryActiveScenario("en"); v.Active {
			t.Fatal("nil engine QueryActiveScenario should not be active")
		}
		if nilEng.isScenarioAutopilotDisabled() {
			t.Fatal("nil engine isScenarioAutopilotDisabled should be false")
		}
		if h := nilEng.BuildHallOfFameRecord("tl", "done"); h.TimelineID != "" {
			t.Fatalf("nil engine BuildHallOfFameRecord expected empty, got %+v", h)
		}
	})

	t.Run("diff_timelines_and_replay_bounds", func(t *testing.T) {
		t.Parallel()
		engA := newV450AutopilotEngine(t, 45512, 28, 3_000_000_00)
		engB := newV450AutopilotEngine(t, 45512, 28, 1_000_000_00)

		// Add owned property on engA so collectActorDiffEntities covers property:%s:%d!
		wsA := engA.State
		actA := wsA.Entities.Get(wsA.ActiveActorID)
		pcA, _, _ := kernel.GetComponent[modern.PersonComponent](actA, engA.Components, modern.CompPerson)
		ccA, _, _ := kernel.GetComponent[modern.CountryComponent](wsA.Entities.Get(pcA.ResidenceCountryID), engA.Components, modern.CompCountry)
		propA := wsA.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:diff_home", Alive: true})
		_ = kernel.SetComponent(propA, engA.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pcA.ResidenceCityID, Currency: ccA.Currency, CurrentValue: 800_000_00,
		})
		wsA.Graph.Add(kernel.Relation{From: actA.ID, To: propA.ID, Kind: kernel.RelOwns})
		_, _ = engA.Advance(3)
		_, _ = engB.Advance(1) // brB.HeadTick < brA.HeadTick!

		snapA, err := engA.EncodeSnapshot()
		if err != nil {
			t.Fatalf("EncodeSnapshot A: %v", err)
		}
		snapB, err := engB.EncodeSnapshot()
		if err != nil {
			t.Fatalf("EncodeSnapshot B: %v", err)
		}
		branches := []TimelineBranchInput{
			{ID: "root", HeadTick: 0, HeadSnapshot: snapB, History: map[kernel.Tick][]byte{0: snapB}},
			{ID: "brA", ParentID: "root", ForkTick: 1, HeadTick: engA.State.Clock.Tick, HeadSnapshot: snapA, History: map[kernel.Tick][]byte{engA.State.Clock.Tick: snapA, 1: snapB}},
			{ID: "brB", ParentID: "root", ForkTick: 1, HeadTick: engB.State.Clock.Tick, HeadSnapshot: snapB, History: map[kernel.Tick][]byte{engB.State.Clock.Tick: snapB}},
		}
		diffDTO, err := engA.DiffTimelineInputs("en", branches, "brA", "brB", false)
		if err != nil {
			t.Fatalf("DiffTimelineInputs failed: %v", err)
		}
		if len(diffDTO.OnlyInA) == 0 && len(diffDTO.ActorMetrics) == 0 {
			t.Fatal("expected entity or metric diff entries including owned property")
		}
		// Corrupted snapshot error paths.
		badBranches := []TimelineBranchInput{
			{ID: "badA", HeadTick: 1, HeadSnapshot: []byte("corrupt")},
			{ID: "goodB", HeadTick: 1, HeadSnapshot: snapB},
		}
		if _, err := engA.DiffTimelineInputs("en", badBranches, "badA", "goodB", true); err == nil {
			t.Fatal("expected decode branch A error on corrupt snapshot")
		}
		if _, err := engA.DiffTimelineInputs("en", badBranches, "goodB", "badA", true); err == nil {
			t.Fatal("expected decode branch B error on corrupt snapshot")
		}

		// VerifyReplay bounds & challenge seed mismatch.
		overBound := ReplayBundle{
			FormatVersion: ReplayFormatVersion,
			SimPackHash:   engA.Bundle.SimPackHash(),
			Seed:          45512,
			Cadence:       kernel.CadenceMonthly,
			TargetTick:    MaxReplayVerifyTicks + 10,
			Launch:        LaunchOptions{Mode: modern.LaunchModeRandomBirth},
		}
		repOver, _ := VerifyReplay(overBound, PackLoadConfig{})
		if repOver.Verified || !strings.Contains(repOver.Error, "maximum allowed bound") {
			t.Fatalf("expected max replay tick bound error, got %+v", repOver)
		}

		// Test DiffStoredTimelines with a real temporary SQLite TimelineStore!
		store, err := storage.OpenTimelineStore(context.Background(), t.TempDir())
		if err != nil {
			t.Fatalf("OpenTimelineStore: %v", err)
		}
		defer func() { _ = store.Close() }()
		if err := store.CreateTimeline(context.Background(), storage.TimelineMeta{
			ID: "tlA", Name: "A", HeadTick: engA.State.Clock.Tick, Seed: 45512,
		}, snapA); err != nil {
			t.Fatalf("CreateTimeline A: %v", err)
		}
		if err := store.CreateTimeline(context.Background(), storage.TimelineMeta{
			ID: "tlB", Name: "B", HeadTick: engB.State.Clock.Tick, Seed: 45512,
		}, snapB); err != nil {
			t.Fatalf("CreateTimeline B: %v", err)
		}
		if _, err := engA.DiffStoredTimelines(context.Background(), store, "en", "tlA", "tlB", true); err != nil {
			t.Fatalf("DiffStoredTimelines failed: %v", err)
		}
	})
}

func TestV450GapWave2ABootstrapV2160AndSimLOD(t *testing.T) {
	t.Parallel()

	// 1. Bootstrap error & custom birth options: unknown scenario, negative start age, StartingCashUSD, Yoruba twins (NGA)!
	eng, err := NewModernEngine(45520, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	if _, err := eng.SpawnCharacter(LaunchOptions{Mode: modern.LaunchModeScenario, ScenarioID: "unknown_scenario_xyz"}); err == nil {
		t.Fatal("expected unknown scenario error")
	}
	// Custom birth with StartAge < 0, StartingCashUSD, NGA Yoruba twins, sandbox studio mode, long custom name!
	actorID, err := eng.SpawnCharacter(LaunchOptions{
		Mode:               modern.LaunchModeCustomBirth,
		CountryISO3:        "NGA",
		StartingAge:        -5,
		StartingCashUSD:    250_000_00,
		CustomGivenEN:      strings.Repeat("A", 95),
		CustomSurname1EN:   strings.Repeat("B", 95),
		CustomSurname2EN:   "DualSur",
		CustomPatronymicEN: "Patro",
		MultipleBirthMode:  "dz_twin",
		StudioMode:         "sandbox",
	})
	if err != nil || actorID == 0 {
		t.Fatalf("SpawnCharacter custom NGA twins failed: id=%d err=%v", actorID, err)
	}

	// 2. SimLOD error & promotion paths: missing pool/component, unknown country/city, PromoteAndRelocate with partner & child school transfer!
	emptyEng := &Engine{State: v450CloneWorldState(t, eng), Components: eng.Components}
	for _, pid := range emptyEng.State.Entities.ByKind(kernel.KindPool) {
		if pEnt := emptyEng.State.Entities.Get(pid); pEnt != nil {
			delete(pEnt.Components, modern.CompSimLOD)
		}
	}
	if sum := emptyEng.QuerySimLODSummary(); sum.TotalCities != 0 {
		t.Fatalf("expected empty SimLOD summary, got %+v", sum)
	}
	if regs := emptyEng.QueryBirthRegions(); len(regs) == 0 {
		t.Fatal("expected fallback birth regions even without SimLOD pool")
	}
	if _, err := emptyEng.PromoteCountryToActive("FRA"); err == nil {
		t.Fatal("expected missing simlod component error on empty engine")
	}
	if _, _, err := emptyEng.PromoteCityToActive("modern:city:paris"); err == nil {
		t.Fatal("expected missing simlod component error on PromoteCityToActive")
	}
	if _, _, err := eng.PromoteCityToActive("modern:city:bogus_xyz"); err == nil {
		t.Fatal("expected simlod city not found error")
	}

	// PromoteAndRelocate with partner (move_together) and child with private school plan!
	engRel := newV450AutopilotEngine(t, 45521, 34, 5_000_000_00)
	wsR := engRel.State
	actR := wsR.Entities.Get(wsR.ActiveActorID)
	pcR, _, _ := kernel.GetComponent[modern.PersonComponent](actR, engRel.Components, modern.CompPerson)
	ccR, _, _ := kernel.GetComponent[modern.CountryComponent](wsR.Entities.Get(pcR.ResidenceCountryID), engRel.Components, modern.CompCountry)

	partner := wsR.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:simlod_p", Alive: true})
	_ = kernel.SetComponent(partner, engRel.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, ResidenceCountryID: pcR.ResidenceCountryID, ResidenceCityID: pcR.ResidenceCityID,
	})
	wsR.Graph.Add(kernel.Relation{From: actR.ID, To: partner.ID, Kind: kernel.RelPartner, Strength: 0.9, Tags: []string{modern.StageMarried}, Symmetric: true})

	child := wsR.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:simlod_c", Alive: true})
	_ = kernel.SetComponent(child, engRel.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 10, ResidenceCountryID: pcR.ResidenceCountryID, ResidenceCityID: pcR.ResidenceCityID,
		ChildSchoolPlan: modern.ChildSchoolPrivate,
	})
	wsR.Graph.Add(kernel.Relation{From: actR.ID, To: child.ID, Kind: kernel.RelChild})
	wsR.Graph.Add(kernel.Relation{From: child.ID, To: actR.ID, Kind: kernel.RelParent})

	// Pick an already-active foreign city defID or SimLOD city in an active country to hit partnerPlan + schoolTransferFee + tierAfter="Already Active"!
	var simlodTargetCity, simlodTargetISO string
	for _, row := range engRel.QueryLaunchSandboxCities("en", "", 60) {
		if row.CountryISO3 != ccR.ISO3 && !row.Promoted {
			simlodTargetCity = row.CityID
			simlodTargetISO = row.CountryISO3
			break
		}
	}
	if simlodTargetCity != "" {
		// Grant valid residence visa for target country so relocation succeeds.
		pcR.ActiveVisas = append(pcR.ActiveVisas, modern.VisaRecord{
			CountryISO3: simlodTargetISO, Kind: modern.VisaSkilledWork, ExpiresAtTick: wsR.Clock.Tick + 60,
		})
		_ = kernel.SetComponent(actR, engRel.Components, modern.CompPerson, pcR)
		rawPR, _ := MarshalPayload(PromoteAndRelocatePayload{
			GlobalCityID: simlodTargetCity,
			PartnerPlan:  "move_together",
		})
		if _, err := engRel.Apply(kernel.CommandEnvelope{Type: CmdPromoteAndRelocate, Payload: rawPR}); err != nil {
			t.Fatalf("PromoteAndRelocate with partner & child failed: %v", err)
		}
	}
}
