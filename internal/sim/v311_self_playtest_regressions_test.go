package sim_test

import (
	"strconv"
	"strings"
	"testing"
	"unicode"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
	"birthseed/internal/systems/household"
)

func TestV311VersionIs311(t *testing.T) {
	t.Parallel()
	if sim.SimVersion != "3.1.1" && sim.SimVersion != "3.2.0" && sim.SimVersion != "3.2.2" && sim.SimVersion != "4.0.0" && sim.SimVersion != "4.1.0" && sim.SimVersion != "4.2.0" && sim.SimVersion != "4.3.0" && sim.SimVersion != "4.4.0" && sim.SimVersion != "4.5.0" && sim.SimVersion != "4.6.0" && sim.SimVersion != "4.7.0" && sim.SimVersion != "4.8.0" && sim.SimVersion != "4.8.1" && sim.SimVersion != "5.0.0" {
		t.Fatalf("SimVersion = %q, want 3.1.1..5.0.0", sim.SimVersion)
	}
}

func TestV311SA02SA07RussianGrammaticalGenderOrientationAndReligiosity(t *testing.T) {
	t.Parallel()
	// Male actor must receive masculine forms (Гетероромантичный / Соблюдающий), never feminine.
	engM, err := sim.NewPlayableModernEngine(31102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		CountryISO3:         "USA",
		StartingAge:         28,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      "man",
		RomanticOrientation: "heteroromantic",
		ReligionOverride:    string(modern.ReligionCatholic),
		ReligiosityOverride: string(modern.ReligiosityObservant),
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(male): %v", err)
	}
	idM := engM.QueryIdentityOverview("ru")
	if idM.OrientationLabel != "Гетероромантичный" {
		t.Fatalf("SA-02 male RU OrientationLabel = %q, want Гетероромантичный", idM.OrientationLabel)
	}
	if idM.ReligiosityLabel != "Соблюдающий" {
		t.Fatalf("SA-07 male RU ReligiosityLabel = %q, want Соблюдающий", idM.ReligiosityLabel)
	}
	if strings.Contains(idM.BeliefSummary, "Соблюдающая") {
		t.Fatalf("SA-07 male RU BeliefSummary leaked feminine form: %q", idM.BeliefSummary)
	}

	// Female actor must receive feminine forms (Гетероромантичная / Соблюдающая).
	engF, err := sim.NewPlayableModernEngine(31103, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		CountryISO3:         "USA",
		StartingAge:         28,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      "woman",
		RomanticOrientation: "heteroromantic",
		ReligionOverride:    string(modern.ReligionCatholic),
		ReligiosityOverride: string(modern.ReligiosityObservant),
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(female): %v", err)
	}
	idF := engF.QueryIdentityOverview("ru")
	if idF.OrientationLabel != "Гетероромантичная" {
		t.Fatalf("SA-02 female RU OrientationLabel = %q, want Гетероромантичная", idF.OrientationLabel)
	}
	if idF.ReligiosityLabel != "Соблюдающая" {
		t.Fatalf("SA-07 female RU ReligiosityLabel = %q, want Соблюдающая", idF.ReligiosityLabel)
	}
}

func TestV311SA19WorldAtlasVisaFreeAndCityCompareRealEffectiveTax(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(31119, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		StartingAge: 28,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// 1. World Atlas US citizen must have Visa-Free / Без виз for DEU, JPN, SGP and high visa_free_count.
	rowsRU := eng.WireWorldCountries("ru")
	rowsEN := eng.WireWorldCountries("en")

	ruByISO := make(map[string]string, len(rowsRU))
	vfCount := 0
	for _, r := range rowsRU {
		ruByISO[r.ISO3] = r.VisaStatus
		if r.VisaFreeCount > vfCount {
			vfCount = r.VisaFreeCount
		}
	}
	for _, iso := range []string{"DEU", "JPN", "SGP"} {
		if got := ruByISO[iso]; got != "Без виз" {
			t.Fatalf("SA-19 US citizen RU WireWorldCountries[%s].VisaStatus = %q, want Без виз", iso, got)
		}
	}
	if vfCount < 100 {
		t.Fatalf("SA-19 US citizen VisaFreeCount = %d, want >= 100", vfCount)
	}
	enByISO := make(map[string]string, len(rowsEN))
	for _, r := range rowsEN {
		enByISO[r.ISO3] = r.VisaStatus
	}
	for _, iso := range []string{"DEU", "JPN", "SGP"} {
		if got := enByISO[iso]; got != "Visa-Free" {
			t.Fatalf("SA-19 US citizen EN WireWorldCountries[%s].VisaStatus = %q, want Visa-Free", iso, got)
		}
	}

	// 2. City Compare for Berlin must report Germany's real non-zero effective tax rate (never 0.0%).
	cmp := eng.QueryCityComparison("ru", []string{"modern:city:berlin"})
	foundBerlin := false
	for _, col := range cmp.Columns {
		if col.CountryISO3 == "DEU" {
			foundBerlin = true
			if col.EstEffectiveTaxPct < 15.0 {
				t.Fatalf("SA-19 Berlin EstEffectiveTaxPct = %.2f%%, want >= 15%% (must not zero out via worldwide expat stub)", col.EstEffectiveTaxPct)
			}
		}
	}
	if !foundBerlin {
		t.Fatal("SA-19 QueryCityComparison did not include Berlin (DEU)")
	}
}

func TestV311SA18QueryItemsEmitsCanonicalCategoryAndAisle(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(31118, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		StartingAge: 28,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	dto, err := eng.WireQueryGenericView("ru", "query.items", nil)
	if err != nil {
		t.Fatalf("WireQueryGenericView(query.items): %v", err)
	}
	sawTech := false
	sawMobility := false
	for _, it := range dto.Items {
		if it["group"] != "catalog" {
			continue
		}
		catID, _ := it["category_id"].(string)
		aisle, _ := it["store_aisle"].(string)
		if catID == "gear" && aisle == "tech_office" {
			sawTech = true
		}
		if catID == "transport" && aisle == "mobility" {
			sawMobility = true
		}
	}
	if !sawTech || !sawMobility {
		t.Fatalf("SA-18 query.items missing canonical category_id/store_aisle (sawTech=%v, sawMobility=%v)", sawTech, sawMobility)
	}
}

func TestV311SA23EstateDistinguishesRelChildFromNonChildHeirs(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(31123, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		StartingAge: 28,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	dto, err := eng.WireQueryGenericView("ru", "query.estate", nil)
	if err != nil {
		t.Fatalf("WireQueryGenericView(query.estate): %v", err)
	}
	if hasChild, _ := dto.Meta["has_living_child"].(bool); hasChild {
		t.Fatal("SA-23 childless 28yo actor should have has_living_child=false")
	}
	for _, h := range dto.Items {
		if isChild, _ := h["is_child"].(bool); isChild {
			t.Fatalf("SA-23 childless actor heir %+v unexpectedly marked is_child=true", h)
		}
	}
}

func TestV311SA26StrictTouristVisaRequiredForTier1Passports(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(31126, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		StartingAge: 28,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	rowsRU := eng.WireWorldCountries("ru")
	rowsEN := eng.WireWorldCountries("en")
	vfCount := 0
	ruByISO := make(map[string]string, len(rowsRU))
	enByISO := make(map[string]string, len(rowsEN))
	for _, r := range rowsRU {
		ruByISO[r.ISO3] = r.VisaStatus
		if r.VisaFreeCount > vfCount {
			vfCount = r.VisaFreeCount
		}
	}
	for _, r := range rowsEN {
		enByISO[r.ISO3] = r.VisaStatus
	}
	if vfCount < 120 || vfCount > 150 {
		t.Fatalf("SA-26 USA VisaFreeCount = %d, want realistic [120..150] (must not be 185)", vfCount)
	}
	for _, iso := range []string{"AFG", "NGA", "RUS", "CHN", "IRN"} {
		needs, fee, blk := modern.RequiresTouristVisa([]string{"USA"}, iso, 10_000)
		if !needs || fee != 6_000 || blk {
			t.Fatalf("SA-26 RequiresTouristVisa(USA->%s) = (%v,%d,%v), want (true,6000,false)", iso, needs, fee, blk)
		}
		if got := ruByISO[iso]; got == "Без виз" || got == "" {
			t.Fatalf("SA-26 USA->%s RU VisaStatus = %q, must require visa", iso, got)
		}
		if got := enByISO[iso]; got == "Visa-Free" || got == "" {
			t.Fatalf("SA-26 USA->%s EN VisaStatus = %q, must require visa", iso, got)
		}
	}
}

func TestV311SA28EstateExcludesCohortPeers(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(31128, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		StartingAge: 28,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	peerIDs := make(map[kernel.EntityID]bool)
	for _, edge := range ws.Graph.Outgoing(ws.ActiveActorID, kernel.RelPeer) {
		peerIDs[edge.OtherEnd(ws.ActiveActorID)] = true
	}
	est := eng.QueryEstateOverview("ru")
	for _, h := range est.HeirCandidates {
		if peerIDs[h.PersonID] {
			t.Fatalf("SA-28 cohort peer %d (%s, %s) leaked into Estate HeirCandidates", h.PersonID, h.Name, h.RelationText)
		}
		if strings.Contains(strings.ToLower(h.RelationText), "ровесн") || strings.Contains(strings.ToLower(h.RelationText), "peer") {
			t.Fatalf("SA-28 peer relation %q leaked into Estate HeirCandidates", h.RelationText)
		}
	}
}

func TestV311SA30AndSA32SimLODBalanceSheetAndCreditGating(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		scenarioID string
		wantCcy    kernel.ResourceID
	}{
		{name: "ZurichCHF", scenarioID: "zurich_property_baron", wantCcy: "chf"},
		{name: "MedellinCOP", scenarioID: "medellin_underworld_kingpin", wantCcy: "cop"},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			eng, err := sim.NewPlayableModernEngine(31132, kernel.CadenceMonthly, sim.LaunchOptions{
				ScenarioID:      tc.scenarioID,
				StartingCashUSD: -1,
			})
			if err != nil {
				t.Fatalf("NewPlayableModernEngine(%s): %v", tc.scenarioID, err)
			}
			pf := eng.WirePortfolio("ru")
			cashMinor, err := strconv.ParseInt(pf.TotalCashReserve.MinorUnits, 10, 64)
			if err != nil || cashMinor <= 0 {
				t.Fatalf("SA-32 %s WirePortfolio.TotalCashReserve = %+v, want > 0", tc.scenarioID, pf.TotalCashReserve)
			}
			bal, err := eng.WireQueryGenericView("ru", "query.balance_sheet", nil)
			if err != nil {
				t.Fatalf("WireQueryGenericView(query.balance_sheet): %v", err)
			}
			totDTO, ok := bal.Meta["total_assets"].(wire.MoneyDTO)
			if !ok {
				t.Fatalf("SA-32 %s total_assets missing or wrong type: %T", tc.scenarioID, bal.Meta["total_assets"])
			}
			totMinor, _ := strconv.ParseInt(totDTO.MinorUnits, 10, 64)
			if totMinor <= 0 {
				t.Fatalf("SA-32 %s total_assets minor_units = %d, want > 0", tc.scenarioID, totMinor)
			}
			nwDTO, _ := bal.Meta["net_worth"].(wire.MoneyDTO)
			nwMinor, _ := strconv.ParseInt(nwDTO.MinorUnits, 10, 64)
			if totMinor < nwMinor {
				t.Fatalf("SA-32 %s total_assets (%d) < net_worth (%d)", tc.scenarioID, totMinor, nwMinor)
			}
			var cashPct float64
			for _, it := range bal.Items {
				if it["id"] == "cash" {
					cashPct, _ = it["pct"].(float64)
				}
			}
			if cashPct <= 0 {
				t.Fatalf("SA-32 %s cash donut bucket pct = %.1f, want > 0", tc.scenarioID, cashPct)
			}
			foundLocalBal := false
			for _, b := range eng.WireLedgerBalances() {
				if b.Resource == tc.wantCcy {
					foundLocalBal = true
				}
			}
			if !foundLocalBal {
				t.Fatalf("SA-32 %s WireLedgerBalances omitted SimLOD currency %q", tc.scenarioID, tc.wantCcy)
			}
			if tc.scenarioID == "zurich_property_baron" {
				canDraw, _ := bal.Meta["can_draw_credit"].(bool)
				reason, _ := bal.Meta["draw_credit_reason"].(string)
				if canDraw {
					t.Fatalf("SA-30 unemployed zurich_property_baron should have can_draw_credit=false")
				}
				if strings.TrimSpace(reason) == "" {
					t.Fatalf("SA-30 expected non-empty draw_credit_reason when can_draw_credit=false")
				}
			}
		})
	}
}

func TestV311SA31ScenarioTimelineLabelLocalizesLiveENRU(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(31131, kernel.CadenceMonthly, sim.LaunchOptions{
		ScenarioID:      "medellin_underworld_kingpin",
		StartingCashUSD: -1,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	rawTimelines := []wire.TimelineMetaDTO{{
		ID:         "tl_med",
		Name:       "Сценарий: Архитектор теневого синдиката",
		ScenarioID: "medellin_underworld_kingpin",
	}}
	wbEN := eng.WireWorkstationBundleWithOptions("en", "tl_med", rawTimelines, sim.WorkstationBundleOptions{})
	if len(wbEN.Timelines) != 1 {
		t.Fatalf("expected 1 timeline, got %d", len(wbEN.Timelines))
	}
	gotEN := wbEN.Timelines[0].Name
	if !strings.HasPrefix(gotEN, "Scenario: ") {
		t.Fatalf("SA-31 EN timeline name = %q, want prefix 'Scenario: '", gotEN)
	}
	for _, r := range gotEN {
		if unicode.In(r, unicode.Cyrillic) {
			t.Fatalf("SA-31 EN timeline name %q leaked Cyrillic rune %q", gotEN, r)
		}
	}
	wbRU := eng.WireWorkstationBundleWithOptions("ru", "tl_med", []wire.TimelineMetaDTO{{
		ID:         "tl_med",
		Name:       gotEN,
		ScenarioID: "medellin_underworld_kingpin",
	}}, sim.WorkstationBundleOptions{})
	if !strings.HasPrefix(wbRU.Timelines[0].Name, "Сценарий: ") {
		t.Fatalf("SA-31 RU timeline name = %q, want prefix 'Сценарий: '", wbRU.Timelines[0].Name)
	}
}

func TestV311RefugeeToFounderAuthenticSyrianNamePool(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(310_483, kernel.CadenceMonthly, sim.LaunchOptions{
		ScenarioID:      "refugee_to_founder",
		StartingCashUSD: -1,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(refugee_to_founder): %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	nameEN := eng.RenderTextRef("en", actor.NameRef)
	if strings.Contains(nameEN, "Popov") || strings.Contains(nameEN, "Müller") || strings.Contains(nameEN, "Schmidt") {
		t.Fatalf("refugee_to_founder generated non-Syrian host-country name: %q", nameEN)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pc.CitizenshipISO3s) == 0 || pc.CitizenshipISO3s[0] != "SYR" {
		t.Fatalf("refugee_to_founder CitizenshipISO3s = %v, want [SYR]", pc.CitizenshipISO3s)
	}
}

func TestV311SA46SA49MemoryAnchorTagsAndEduPrestigeLabelsClean(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(31146, kernel.CadenceMonthly, sim.LaunchOptions{
		CountryISO3:     "USA",
		StartingAge:     22,
		StartingCashUSD: 500_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !ok {
		t.Fatal("missing PersonComponent")
	}
	// Inject representative MemoryAnchors covering passive tags, whims, careers, and prefixed tags (SA-46).
	pc.MemoryAnchors = []modern.MemoryAnchor{
		{ID: "a1", Kind: modern.AnchorKindChildhood, Tick: 10, AgeYears: 10, CityID: pc.BirthCityID, Tag: "hometown", Weight: 7},
		{ID: "a2", Kind: modern.AnchorKindChildhood, Tick: 20, AgeYears: 14, CityID: pc.BirthCityID, Tag: "teen_first_crush", Weight: 2},
		{ID: "a3", Kind: "whim_fulfilled", Tick: 30, AgeYears: 20, CityID: pc.BirthCityID, Tag: "read_classic_novel", Weight: 1},
		{ID: "a4", Kind: modern.AnchorKindCareer, Tick: 40, AgeYears: 22, CityID: pc.BirthCityID, Tag: "business_analyst_consultant", Weight: 7},
		{ID: "a5", Kind: modern.AnchorKindCareer, Tick: 50, AgeYears: 22, CityID: pc.BirthCityID, Tag: "store_manager", Weight: 7},
		{ID: "a6", Kind: modern.AnchorKindMigration, Tick: 60, AgeYears: 22, CityID: pc.BirthCityID, Tag: "gap_year:DEU", Weight: 2},
	}
	if err := kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc); err != nil {
		t.Fatalf("SetComponent: %v", err)
	}
	for _, lang := range []string{"en", "ru"} {
		rf := eng.QueryLifeReflection(lang)
		if len(rf.Album) < 6 {
			t.Fatalf("SA-46 (%s): expected >= 6 album entries, got %d", lang, len(rf.Album))
		}
		for _, entry := range rf.Album {
			if strings.Contains(entry.Detail, "_") || strings.Contains(entry.Detail, ":") {
				t.Fatalf("SA-46 (%s): raw snake_case/colon leaked in album detail %q (kind=%s)", lang, entry.Detail, entry.Kind)
			}
			if lang == "ru" && strings.Contains(strings.ToLower(entry.Detail), "hometown") {
				t.Fatalf("SA-46 (ru): untranslated hometown in album detail %q", entry.Detail)
			}
		}
	}

	// SA-49: QueryDomesticUniOptions university option titles must not wrap tier tags in raw TUI brackets.
	for _, lang := range []string{"en", "ru"} {
		opts := eng.QueryDomesticUniOptions(lang, string(modern.DegreeBachelors), "computer_science", "")
		if len(opts) == 0 {
			t.Fatalf("SA-49 (%s): expected non-empty DomesticUniOptions", lang)
		}
		for _, opt := range opts {
			if strings.Contains(opt.Title, "[") || strings.Contains(opt.Title, "]") {
				t.Fatalf("SA-49 (%s): raw TUI bracket in UniOptionRow.Title = %q", lang, opt.Title)
			}
		}
	}
}

func TestV311SA53SA54ChildBereavementChoicesAndZeroStrangerPeers(t *testing.T) {
	t.Parallel()
	// SA-54: Neither Age-0 Random Birth nor Age-25 Custom Birth spawns random stranger RelPeer contacts.
	for _, opts := range []sim.LaunchOptions{
		sim.DefaultLaunchOptions(),
		{Mode: modern.LaunchModeCustomBirth, CountryISO3: "UKR", StartingAge: 11},
		{Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 25},
	} {
		eng, err := sim.NewPlayableModernEngine(31154, kernel.CadenceMonthly, opts)
		if err != nil {
			t.Fatalf("NewPlayableModernEngine(%+v): %v", opts, err)
		}
		if peers := eng.State.Graph.Outgoing(eng.State.ActiveActorID, kernel.RelPeer); len(peers) != 0 {
			t.Fatalf("SA-54: expected 0 RelPeer edges on launch (%+v), got %d", opts, len(peers))
		}
		soc := eng.QuerySocial("ru")
		if len(soc.Peers) != 0 {
			t.Fatalf("SA-54: QuerySocial.Peers = %d, want 0", len(soc.Peers))
		}
		for _, c := range soc.Contacts {
			if c.IsPeer || c.Relation == kernel.RelPeer {
				t.Fatalf("SA-54: stranger peer leaked into Contacts: %+v", c)
			}
		}
	}

	// SA-53: 11-year-old child experiencing parent death must NOT be offered work leave or throwing themselves into work.
	childEng, err := sim.NewPlayableModernEngine(31153, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "UKR",
		StartingAge: 11,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(child): %v", err)
	}
	ws := childEng.State
	parents := ws.Graph.Outgoing(ws.ActiveActorID, kernel.RelParent)
	if len(parents) == 0 {
		t.Fatal("expected at least 1 living parent on Age-11 launch")
	}
	parentID := parents[0].OtherEnd(ws.ActiveActorID)
	parentEnt := ws.Entities.Get(parentID)
	parentEnt.Alive = false
	parentPC, _, _ := kernel.GetComponent[modern.PersonComponent](parentEnt, childEng.Components, modern.CompPerson)
	ctx := &kernel.TickContext{
		State:      ws,
		Bus:        kernel.NewEventBus(),
		Components: childEng.Components,
	}
	if err := household.HandlePersonDied(ctx, kernel.Event{
		Type: modern.EventPersonDied,
		Payload: modern.PersonDiedPayload{
			PersonID: parentID,
			AgeYears: parentPC.AgeYears,
		},
	}); err != nil {
		t.Fatalf("HandlePersonDied: %v", err)
	}
	var berIntr *kernel.PendingInterrupt
	for i := range ws.PendingInterrupts {
		if ws.PendingInterrupts[i].StoryletID == modern.StoryletBereavementMourning {
			berIntr = &ws.PendingInterrupts[i]
			break
		}
	}
	if berIntr == nil {
		t.Fatal("SA-53: expected bereavement interrupt queued for child on parent death")
	}
	for _, ch := range berIntr.Choices {
		ruTxt := strings.ToLower(childEng.RenderTextRef("ru", ch.Label))
		enTxt := strings.ToLower(childEng.RenderTextRef("en", ch.Label))
		if strings.Contains(ruTxt, "отпуск") || strings.Contains(ruTxt, "работ") {
			t.Fatalf("SA-53: child bereavement RU choice %q mentions work/leave: %q", ch.ID, ruTxt)
		}
		if strings.Contains(enTxt, "work") && !strings.Contains(enTxt, "schoolwork") {
			t.Fatalf("SA-53: child bereavement EN choice %q mentions work: %q", ch.ID, enTxt)
		}
	}
}

func TestV311SA55ToSA58FamilySidesChessGatingBandwidthFormulaAndUKRSchengen(t *testing.T) {
	t.Parallel()

	// SA-58: Ukrainian biometric passport grants 90-day visa-free entry into Germany & Schengen Area (EU Reg 2018/1806 Annex II).
	for _, dest := range []string{"DEU", "FRA", "POL", "ITA", "ESP"} {
		needs, fee, blk := modern.RequiresTouristVisa([]string{"UKR"}, dest, 55_000)
		if needs || fee != 0 || blk {
			t.Fatalf("SA-58 RequiresTouristVisa(UKR->%s) = (%v,%d,%v), want visa-free (false,0,false)", dest, needs, fee, blk)
		}
	}

	// SA-55 + SA-57: Birth family links aunts/uncles to grandparents with maternal/paternal side labels,
	// and QueryVitalStatus exposes additive BandwidthCapDrivers formula.
	eng, err := sim.NewPlayableModernEngine(31155, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "UKR",
		StartingAge: 14,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ft := eng.QueryFamilyTree("ru")
	sawSideLabel := false
	for _, n := range ft.Nodes {
		if n.Relation == kernel.RelAuntUncle || n.Relation == kernel.RelGrandparent {
			if strings.Contains(n.RelationText, "по матери") || strings.Contains(n.RelationText, "по отцу") {
				sawSideLabel = true
			}
		}
	}
	if !sawSideLabel {
		t.Fatalf("SA-55: expected maternal/paternal side labels on grandparents or aunts/uncles in RU FamilyTree, got %+v", ft.Nodes)
	}
	vs := eng.QueryVitalStatus("ru")
	if len(vs.BandwidthCapDrivers) == 0 {
		t.Fatal("SA-57: expected non-empty BandwidthCapDrivers explaining max mental load formula")
	}
	if vs.BandwidthCapDrivers[0].DriverKey != "bw_cap_base" || vs.BandwidthCapDrivers[0].Delta != 100 {
		t.Fatalf("SA-57: unexpected base BandwidthCapDriver: %+v", vs.BandwidthCapDrivers[0])
	}

	// SA-56: Hobby upgrade into national squad requires skill >= 70 + medal (or skill >= 80), NOT skill 55 with 0 medals!
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{
			Discipline: modern.HobbyChess,
			Tier:       modern.HobbyTierCompetitive,
			Skill:      55,
			Active:     true,
		}},
	})
	rawUpg, _ := sim.MarshalPayload(sim.UpgradeHobbyTierPayload{Discipline: modern.HobbyChess})
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdUpgradeHobbyTier, Payload: rawUpg}); prev.Valid {
		t.Fatal("SA-56: Chess skill 55 with 0 medals must NOT be able to join National Squad in 1 click")
	}
}
