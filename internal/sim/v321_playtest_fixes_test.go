package sim_test

import (
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV321SpawnBirthFamilyGrandparentsNoDuplicatesAndSpouseEdges(t *testing.T) {
	t.Parallel()

	var seenMatGM, seenMatGF, seenPatGM, seenPatGF int
	var seenMatSpouse, seenPatSpouse int
	var seenAuntUncleLinked int

	for seed := uint64(321001); seed <= 321060; seed++ {
		eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:        modern.LaunchModeCustomBirth,
			CountryISO3: "RUS",
			StartingAge: 18,
		})
		if err != nil {
			t.Fatalf("seed %d: NewPlayableModernEngine: %v", seed, err)
		}
		ws := eng.State
		playerID := ws.ActiveActorID

		var matGMs, matGFs, patGMs, patGFs []kernel.EntityID
		for _, edge := range ws.Graph.Outgoing(playerID, kernel.RelGrandparent) {
			gpEnt := ws.Entities.Get(edge.To)
			if gpEnt == nil || !gpEnt.Alive {
				continue
			}
			pc, ok, _ := kernel.GetComponent[modern.PersonComponent](gpEnt, eng.Components, modern.CompPerson)
			if !ok {
				t.Fatalf("seed %d: grandparent %d missing PersonComponent", seed, gpEnt.ID)
			}
			isMaternal := slices.Contains(edge.Tags, "maternal")
			isPaternal := slices.Contains(edge.Tags, "paternal")
			if isMaternal == isPaternal {
				t.Fatalf("seed %d: grandparent %d must have exactly one side tag, got %v", seed, gpEnt.ID, edge.Tags)
			}
			switch {
			case isMaternal && pc.BiologicalSex == modern.BioSexFemale:
				matGMs = append(matGMs, gpEnt.ID)
			case isMaternal && pc.BiologicalSex == modern.BioSexMale:
				matGFs = append(matGFs, gpEnt.ID)
			case isPaternal && pc.BiologicalSex == modern.BioSexFemale:
				patGMs = append(patGMs, gpEnt.ID)
			case isPaternal && pc.BiologicalSex == modern.BioSexMale:
				patGFs = append(patGFs, gpEnt.ID)
			}
		}

		if len(matGMs) > 1 || len(matGFs) > 1 || len(patGMs) > 1 || len(patGFs) > 1 {
			t.Fatalf("seed %d: duplicate biological grandparent slot detected: matGM=%d matGF=%d patGM=%d patGF=%d",
				seed, len(matGMs), len(matGFs), len(patGMs), len(patGFs))
		}
		seenMatGM += len(matGMs)
		seenMatGF += len(matGFs)
		seenPatGM += len(patGMs)
		seenPatGF += len(patGFs)

		// Same-side grandparent pairs must be wired with a real RelSpouse edge.
		if len(matGMs) == 1 && len(matGFs) == 1 {
			if len(ws.Graph.FindBetween(matGMs[0], matGFs[0], kernel.RelSpouse)) == 0 {
				t.Fatalf("seed %d: expected RelSpouse between maternal grandparents %d and %d", seed, matGMs[0], matGFs[0])
			}
			seenMatSpouse++
		}
		if len(patGMs) == 1 && len(patGFs) == 1 {
			if len(ws.Graph.FindBetween(patGMs[0], patGFs[0], kernel.RelSpouse)) == 0 {
				t.Fatalf("seed %d: expected RelSpouse between paternal grandparents %d and %d", seed, patGMs[0], patGFs[0])
			}
			seenPatSpouse++
		}

		matAll := append(slices.Clone(matGMs), matGFs...)
		patAll := append(slices.Clone(patGMs), patGFs...)

		// Maternal/paternal aunts & uncles must link to ALL spawned grandparents on their side.
		for _, edge := range ws.Graph.Outgoing(playerID, kernel.RelAuntUncle) {
			auID := edge.To
			var expectedGPs []kernel.EntityID
			if slices.Contains(edge.Tags, "maternal") {
				expectedGPs = matAll
			} else if slices.Contains(edge.Tags, "paternal") {
				expectedGPs = patAll
			}
			for _, gpID := range expectedGPs {
				if len(ws.Graph.FindBetween(auID, gpID, kernel.RelParent)) == 0 ||
					len(ws.Graph.FindBetween(gpID, auID, kernel.RelChild)) == 0 {
					t.Fatalf("seed %d: aunt/uncle %d missing parent/child link to same-side grandparent %d", seed, auID, gpID)
				}
				seenAuntUncleLinked++
			}
		}
	}

	if seenMatGM == 0 || seenMatGF == 0 || seenPatGM == 0 || seenPatGF == 0 {
		t.Fatalf("expected all 4 biological grandparent slots across 60 seeds, got matGM=%d matGF=%d patGM=%d patGF=%d",
			seenMatGM, seenMatGF, seenPatGM, seenPatGF)
	}
	if seenMatSpouse == 0 || seenPatSpouse == 0 || seenAuntUncleLinked == 0 {
		t.Fatalf("expected spouse and aunt/uncle links exercised across 60 seeds, got matSpouse=%d patSpouse=%d auLinks=%d",
			seenMatSpouse, seenPatSpouse, seenAuntUncleLinked)
	}
}

func TestV321WorkingHolidayAndAbroadSabbaticalRelocateResidence(t *testing.T) {
	t.Parallel()

	// Part A: StoryletGapYearCrossroads ("working_holiday_year") relocates player to real foreign city.
	engWHV, err := sim.NewPlayableModernEngine(321101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "RUS",
		StartingAge:     18,
		StartingCashUSD: 1_500_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine WHV: %v", err)
	}
	wsWHV := engWHV.State
	actorWHV := wsWHV.Entities.Get(wsWHV.ActiveActorID)
	pcBefore, _, _ := kernel.GetComponent[modern.PersonComponent](actorWHV, engWHV.Components, modern.CompPerson)
	origCountryID := pcBefore.ResidenceCountryID
	origCityID := pcBefore.ResidenceCityID

	wsWHV.PendingInterrupts = append(wsWHV.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "intr_v321_gap_year",
		StoryletID: modern.StoryletGapYearCrossroads,
		Tick:       wsWHV.Clock.Tick,
		Choices: []kernel.InterruptChoice{
			{ID: "working_holiday_year"},
			{ID: "nomad_backpacking"},
			{ID: "stay_home_path"},
		},
	})
	rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
		InterruptID: "intr_v321_gap_year",
		ChoiceID:    "working_holiday_year",
	})
	if _, err := engWHV.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes}); err != nil {
		t.Fatalf("resolve working_holiday_year: %v", err)
	}

	pcAfterWHV, _, _ := kernel.GetComponent[modern.PersonComponent](actorWHV, engWHV.Components, modern.CompPerson)
	if pcAfterWHV.ResidenceCountryID == origCountryID || pcAfterWHV.ResidenceCityID == origCityID {
		t.Fatalf("expected working_holiday_year to relocate residence away from (%d,%d), stayed at (%d,%d)",
			origCountryID, origCityID, pcAfterWHV.ResidenceCountryID, pcAfterWHV.ResidenceCityID)
	}
	newCityEnt := wsWHV.Entities.Get(pcAfterWHV.ResidenceCityID)
	if newCityEnt == nil || newCityEnt.Kind != kernel.KindCity {
		t.Fatalf("expected valid active KindCity after working_holiday_year, got %v", newCityEnt)
	}
	newCityComp, okCity, _ := kernel.GetComponent[modern.CityComponent](newCityEnt, engWHV.Components, modern.CompCity)
	if !okCity || newCityComp.CountryID != pcAfterWHV.ResidenceCountryID {
		t.Fatalf("expected new city %d to belong to new country %d, got country=%d",
			pcAfterWHV.ResidenceCityID, pcAfterWHV.ResidenceCountryID, newCityComp.CountryID)
	}
	newCtyEnt := wsWHV.Entities.Get(pcAfterWHV.ResidenceCountryID)
	newCC, _, _ := kernel.GetComponent[modern.CountryComponent](newCtyEnt, engWHV.Components, modern.CompCountry)
	if len(pcAfterWHV.ActiveVisas) == 0 || !strings.EqualFold(pcAfterWHV.ActiveVisas[0].CountryISO3, newCC.ISO3) {
		t.Fatalf("expected WHV visa ISO to match new residence country %q, visas=%+v", newCC.ISO3, pcAfterWHV.ActiveVisas)
	}

	// Part B: CmdStartSabbatical (abroad: true, TargetISO3: "PRT") relocates residence and records NEW CityID in memory anchor.
	engSab, err := sim.NewPlayableModernEngine(321102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine Sabbatical: %v", err)
	}
	wsSab := engSab.State
	actorSab := wsSab.Entities.Get(wsSab.ActiveActorID)
	pcSabBefore, _, _ := kernel.GetComponent[modern.PersonComponent](actorSab, engSab.Components, modern.CompPerson)
	sabOrigCountryID := pcSabBefore.ResidenceCountryID
	sabOrigCityID := pcSabBefore.ResidenceCityID

	// Ensure actor is actively employed so sabbatical is valid.
	var firmID kernel.EntityID
	for _, fid := range wsSab.Entities.ByKind(kernel.KindFirm) {
		if fEnt := wsSab.Entities.Get(fid); fEnt != nil && fEnt.Alive {
			firmID = fid
			break
		}
	}
	if firmID == 0 {
		t.Fatal("expected at least one firm for sabbatical test")
	}
	_ = kernel.SetComponent(actorSab, engSab.Components, modern.CompCareer, modern.CareerComponent{
		CareerDefID:       "junior_developer",
		SectorID:          "tech",
		TrackID:           "tech",
		EmployerID:        firmID,
		EmployerCityID:    sabOrigCityID,
		EmployerCountryID: sabOrigCountryID,
		Rung:              2,
		RemoteTier:        modern.RemoteOnsite,
		MonthlySalary:     600_000,
		BaseMonthlySalary: 600_000,
	})

	rawSab, _ := sim.MarshalPayload(sim.SabbaticalPayload{
		Months:     6,
		Abroad:     true,
		TargetISO3: "PRT",
	})
	if _, err := engSab.Apply(kernel.CommandEnvelope{Type: sim.CmdStartSabbatical, Payload: rawSab}); err != nil {
		t.Fatalf("CmdStartSabbatical abroad PRT: %v", err)
	}

	pcSabAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actorSab, engSab.Components, modern.CompPerson)
	if pcSabAfter.ResidenceCountryID == sabOrigCountryID || pcSabAfter.ResidenceCityID == sabOrigCityID {
		t.Fatalf("expected abroad sabbatical to relocate from (%d,%d), stayed at (%d,%d)",
			sabOrigCountryID, sabOrigCityID, pcSabAfter.ResidenceCountryID, pcSabAfter.ResidenceCityID)
	}
	prtCityEnt := wsSab.Entities.Get(pcSabAfter.ResidenceCityID)
	prtCity, okPCity, _ := kernel.GetComponent[modern.CityComponent](prtCityEnt, engSab.Components, modern.CompCity)
	prtCtyEnt := wsSab.Entities.Get(pcSabAfter.ResidenceCountryID)
	prtCC, okPCC, _ := kernel.GetComponent[modern.CountryComponent](prtCtyEnt, engSab.Components, modern.CompCountry)
	if !okPCity || !okPCC || prtCity.CountryID != pcSabAfter.ResidenceCountryID || !strings.EqualFold(prtCC.ISO3, "PRT") {
		t.Fatalf("expected active PRT city/country after abroad sabbatical, got iso=%q city.CountryID=%d resCountry=%d",
			prtCC.ISO3, prtCity.CountryID, pcSabAfter.ResidenceCountryID)
	}
	// Employment must stay preserved during sabbatical.
	carAfterSab, _, _ := kernel.GetComponent[modern.CareerComponent](actorSab, engSab.Components, modern.CompCareer)
	if carAfterSab.EmployerID != firmID {
		t.Fatalf("expected employer %d preserved on sabbatical, got %d", firmID, carAfterSab.EmployerID)
	}
	// Memory anchor must record the NEW ResidenceCityID.
	foundAnchor := false
	for _, anc := range pcSabAfter.MemoryAnchors {
		if anc.Tag == "sabbatical:PRT" {
			foundAnchor = true
			if anc.CityID != pcSabAfter.ResidenceCityID {
				t.Fatalf("expected sabbatical memory anchor CityID=%d (new city), got %d (old=%d)",
					pcSabAfter.ResidenceCityID, anc.CityID, sabOrigCityID)
			}
		}
	}
	if !foundAnchor {
		t.Fatalf("expected sabbatical:PRT migration memory anchor, got %+v", pcSabAfter.MemoryAnchors)
	}
}

func TestV321QueryCareerTrackTextAndSideHustlesCatalog(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(321201, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "RUS",
		StartingAge: 22,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.JobBoardDefIDs = []string{"flight_cadet_officer", "junior_developer", "classroom_teacher"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	actor.BaseStats["core:stat:education"] = 30 // low edu so academic_tutoring / freelance_consulting are ineligible with real reasons

	// Verify all 25 canonical career tracks have real localized EN & RU strings.
	for _, trackID := range modern.CanonicalCareerTracks() {
		key := "modern.career_track." + trackID
		enTxt := eng.RenderTextRef("en", kernel.NewTextRef(key, nil))
		ruTxt := eng.RenderTextRef("ru", kernel.NewTextRef(key, nil))
		if enTxt == "" || strings.Contains(enTxt, "modern.career_track.") {
			t.Fatalf("missing EN localization for %s: %q", key, enTxt)
		}
		if ruTxt == "" || strings.Contains(ruTxt, "modern.career_track.") {
			t.Fatalf("missing RU localization for %s: %q", key, ruTxt)
		}
	}

	// Verify both query.career and query.character expose track_text and canonical side_hustles.
	for _, viewName := range []string{"query.career", "query.character"} {
		dtoRU, err := eng.WireQueryGenericView("ru", viewName, nil)
		if err != nil {
			t.Fatalf("WireQueryGenericView(ru, %s): %v", viewName, err)
		}
		foundFlight := false
		for _, item := range dtoRU.Items {
			if item["def_id"] == "flight_cadet_officer" {
				foundFlight = true
				if got, _ := item["track_text"].(string); got != "Транспорт и авиация" {
					t.Fatalf("%s (ru): expected flight_cadet_officer track_text=%q, got %q", viewName, "Транспорт и авиация", got)
				}
			}
		}
		if !foundFlight {
			t.Fatalf("%s (ru): expected flight_cadet_officer in items", viewName)
		}

		dtoEN, err := eng.WireQueryGenericView("en", viewName, nil)
		if err != nil {
			t.Fatalf("WireQueryGenericView(en, %s): %v", viewName, err)
		}
		for _, item := range dtoEN.Items {
			if item["def_id"] == "flight_cadet_officer" {
				if got, _ := item["track_text"].(string); got != "Transport & Aviation" {
					t.Fatalf("%s (en): expected flight_cadet_officer track_text=%q, got %q", viewName, "Transport & Aviation", got)
				}
			}
		}

		hustlesRaw, ok := dtoRU.Meta["side_hustles"].([]map[string]any)
		if !ok || len(hustlesRaw) != len(modern.AllSideHustleIDs()) {
			t.Fatalf("%s (ru): expected %d canonical side_hustles in meta, got %T len=%d",
				viewName, len(modern.AllSideHustleIDs()), dtoRU.Meta["side_hustles"], len(hustlesRaw))
		}
		byID := make(map[string]map[string]any, len(hustlesRaw))
		for _, h := range hustlesRaw {
			id, _ := h["id"].(string)
			byID[id] = h
			name, _ := h["name"].(string)
			desc, _ := h["desc"].(string)
			if name == "" || strings.Contains(name, "modern.hustle.") {
				t.Fatalf("%s: unlocalized side hustle name for %q: %q", viewName, id, name)
			}
			if desc == "" || strings.Contains(desc, "modern.hustle.") {
				t.Fatalf("%s: unlocalized side hustle desc for %q: %q", viewName, id, desc)
			}
		}
		for _, reqID := range []string{modern.SideHustleAcademicTutoring, modern.SideHustleFreelanceConsulting, modern.SideHustleGigDelivery} {
			if _, exists := byID[reqID]; !exists {
				t.Fatalf("%s: missing canonical side hustle %q", viewName, reqID)
			}
		}
		if elig, _ := byID[modern.SideHustleGigDelivery]["eligible"].(bool); !elig {
			t.Fatalf("%s: expected gig_delivery eligible for age 22 adult, got %+v", viewName, byID[modern.SideHustleGigDelivery])
		}
		tut := byID[modern.SideHustleAcademicTutoring]
		if elig, _ := tut["eligible"].(bool); elig {
			t.Fatalf("%s: expected academic_tutoring ineligible at edu=30, got %+v", viewName, tut)
		}
		if errTxt, _ := tut["error_text"].(string); strings.TrimSpace(errTxt) == "" {
			t.Fatalf("%s: expected non-empty localized error_text for blocked academic_tutoring, got %+v", viewName, tut)
		}
	}
}

func TestV321PlannedActionsQueueBuyLicenseAndEnrollEducation(t *testing.T) {
	t.Parallel()

	// Verify IsImmediateOnlyCommand boundaries.
	if sim.IsImmediateOnlyCommand(sim.CmdBuyItem) {
		t.Fatal("CmdBuyItem must NOT be immediate-only")
	}
	if sim.IsImmediateOnlyCommand(sim.CmdEnrollEducation) {
		t.Fatal("CmdEnrollEducation must NOT be immediate-only")
	}
	for _, metaCmd := range []string{
		sim.CmdResolveInterrupt, sim.CmdToggleAutopilot, sim.CmdSetFocus,
		sim.CmdSetCadence, sim.CmdPassToHeir, sim.CmdSwitchActor,
		sim.CmdToggleStarChronicle, sim.CmdAddJournalNote,
		sim.CmdPinMemoryAnchor, sim.CmdSetNicknameEpitaph, sim.CmdSandboxGrantCash,
	} {
		if !sim.IsImmediateOnlyCommand(metaCmd) {
			t.Fatalf("expected %q to be immediate-only", metaCmd)
		}
	}

	// Part A: Queue CmdBuyItem (drivers_license) -> 2m lead, money:items route, deferred execution.
	engLic, err := sim.NewPlayableModernEngine(321301, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     20,
		StartingCashUSD: 2_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine license: %v", err)
	}
	wsLic := engLic.State
	actorLic := wsLic.Entities.Get(wsLic.ActiveActorID)
	cashBefore := wsLic.Ledger.Balance(actorLic.ID, "usd")

	rawLic, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	paLic, err := engLic.QueuePlannedAction("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic})
	if err != nil {
		t.Fatalf("QueuePlannedAction drivers_license: %v", err)
	}
	if paLic.LeadMonths != 2 {
		t.Fatalf("expected LeadMonths=2 for drivers_license, got %d", paLic.LeadMonths)
	}
	if paLic.RouteTab != "money:items" {
		t.Fatalf("expected RouteTab=money:items for CmdBuyItem, got %q", paLic.RouteTab)
	}
	if strings.TrimSpace(paLic.Subtitle) == "" {
		t.Fatal("expected non-empty item name subtitle for queued CmdBuyItem")
	}
	if gotCash := wsLic.Ledger.Balance(actorLic.ID, "usd"); gotCash != cashBefore {
		t.Fatalf("QueuePlannedAction must not mutate cash immediately: before=%d after=%d", cashBefore, gotCash)
	}
	hasDriversLicense := func() bool {
		for _, ow := range wsLic.Graph.Outgoing(actorLic.ID, kernel.RelOwns) {
			if it := wsLic.Entities.Get(ow.To); it != nil && it.Alive && it.Kind == kernel.KindItem {
				if ic, ok, _ := kernel.GetComponent[modern.ItemComponent](it, engLic.Components, modern.CompItem); ok && ic.DefID == "drivers_license" {
					return true
				}
			}
		}
		return false
	}
	if hasDriversLicense() {
		t.Fatal("drivers_license must not be granted immediately on QueuePlannedAction")
	}

	// Helper to advance 1 tick while clearing any unrelated interrupts so planned actions can drain.
	stepClear := func(eng *sim.Engine) {
		eng.State.PendingInterrupts = nil
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("eng.StepOneTick(): %v", err)
		}
		eng.State.PendingInterrupts = nil
	}

	stepClear(engLic) // +1 month: still waiting for 2m exam lead
	if hasDriversLicense() {
		t.Fatal("drivers_license must not execute after only 1 month (2m lead required)")
	}
	stepClear(engLic) // +2 months: executes cleanly
	if !hasDriversLicense() {
		t.Fatal("expected drivers_license to be granted after 2-month planned lead")
	}

	// Also verify CmdChangeHousing uses life:housing route tab.
	rawHouse, _ := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: modern.HousingRent, Tier: modern.TierStudio})
	paHouse, err := engLic.QueuePlannedAction("en", kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: rawHouse})
	if err != nil {
		t.Fatalf("QueuePlannedAction CmdChangeHousing: %v", err)
	}
	if paHouse.RouteTab != "life:housing" {
		t.Fatalf("expected CmdChangeHousing RouteTab=life:housing, got %q", paHouse.RouteTab)
	}

	// Part B: Queue CmdEnrollEducation (secondary_track: stem) -> 1m lead, life:education route, deferred execution.
	engEdu, err := sim.NewPlayableModernEngine(321302, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		CityDefID:   "modern:city:nyc",
		StartingAge: 15,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine edu: %v", err)
	}
	wsEdu := engEdu.State
	actorEdu := wsEdu.Entities.Get(wsEdu.ActiveActorID)
	pcEduBefore, _, _ := kernel.GetComponent[modern.PersonComponent](actorEdu, engEdu.Components, modern.CompPerson)
	pcEduBefore.SecondaryTrack = ""
	pcEduBefore.SchoolStatus = modern.SchoolStatusEnrolled
	_ = kernel.SetComponent(actorEdu, engEdu.Components, modern.CompPerson, pcEduBefore)

	rawEdu, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "secondary_track", Track: "stem"})
	paEdu, err := engEdu.QueuePlannedAction("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawEdu})
	if err != nil {
		t.Fatalf("QueuePlannedAction secondary_track: %v", err)
	}
	if paEdu.LeadMonths != 1 {
		t.Fatalf("expected LeadMonths=1 for CmdEnrollEducation, got %d", paEdu.LeadMonths)
	}
	if paEdu.RouteTab != "life:education" {
		t.Fatalf("expected RouteTab=life:education for CmdEnrollEducation, got %q", paEdu.RouteTab)
	}
	if strings.TrimSpace(paEdu.Subtitle) == "" {
		t.Fatal("expected non-empty track subtitle for queued CmdEnrollEducation")
	}
	pcEduQueued, _, _ := kernel.GetComponent[modern.PersonComponent](actorEdu, engEdu.Components, modern.CompPerson)
	if pcEduQueued.SecondaryTrack != "" {
		t.Fatalf("expected SecondaryTrack unchanged immediately after queueing, got %q", pcEduQueued.SecondaryTrack)
	}
	stepClear(engEdu)
	pcEduAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actorEdu, engEdu.Components, modern.CompPerson)
	if pcEduAfter.SecondaryTrack != "stem" {
		t.Fatalf("expected SecondaryTrack=stem after 1 tick, got %q", pcEduAfter.SecondaryTrack)
	}
}

func TestV321QueryHousingCommuteModeAndZone(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(321401, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "RUS",
		StartingAge: 24,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	rawCom, _ := sim.MarshalPayload(sim.SetCommuteModePayload{
		Mode: modern.CommuteCar,
		Zone: modern.ZoneSuburb,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetCommuteMode, Payload: rawCom}); err != nil {
		t.Fatalf("CmdSetCommuteMode(car/suburb): %v", err)
	}
	gv, err := eng.WireQueryGenericView("en", "query.housing", nil)
	if err != nil {
		t.Fatalf("WireQueryGenericView(query.housing): %v", err)
	}
	if got, _ := gv.Meta["commute_mode"].(string); got != modern.CommuteCar {
		t.Fatalf("expected query.housing meta[commute_mode]=%q, got %q", modern.CommuteCar, got)
	}
	if got, _ := gv.Meta["commute_zone"].(string); got != modern.ZoneSuburb {
		t.Fatalf("expected query.housing meta[commute_zone]=%q, got %q", modern.ZoneSuburb, got)
	}
}

func TestV321QueryCharacterUnionAndSideHustleMeta(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(321501, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     26,
		StartingCashUSD: 500_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	var firmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		if fEnt := ws.Entities.Get(fid); fEnt != nil && fEnt.Alive {
			firmID = fid
			break
		}
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		CareerDefID:       "junior_developer",
		SectorID:          "tech",
		TrackID:           "tech",
		EmployerID:        firmID,
		EmployerCityID:    pc.ResidenceCityID,
		EmployerCountryID: pc.ResidenceCountryID,
		Rung:              2,
		MonthlySalary:     500_000,
		BaseMonthlySalary: 500_000,
	})

	rawUnion, _ := sim.MarshalPayload(sim.ManageUnionPayload{Join: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdManageUnion, Payload: rawUnion}); err != nil {
		t.Fatalf("CmdManageUnion(join=true): %v", err)
	}
	rawHustle, _ := sim.MarshalPayload(sim.ToggleSideHustlePayload{HustleID: modern.SideHustleGigDelivery})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleSideHustle, Payload: rawHustle}); err != nil {
		t.Fatalf("CmdToggleSideHustle(gig_delivery): %v", err)
	}

	gv, err := eng.WireQueryGenericView("en", "query.character", nil)
	if err != nil {
		t.Fatalf("WireQueryGenericView(query.character): %v", err)
	}
	if inU, _ := gv.Meta["in_union"].(bool); !inU {
		t.Fatalf("expected query.character meta[in_union]=true, got %v", gv.Meta["in_union"])
	}
	if um, _ := gv.Meta["union_member"].(bool); !um {
		t.Fatalf("expected query.character meta[union_member]=true, got %v", gv.Meta["union_member"])
	}
	if sh, _ := gv.Meta["active_side_hustle"].(string); sh != modern.SideHustleGigDelivery {
		t.Fatalf("expected query.character meta[active_side_hustle]=%q, got %q", modern.SideHustleGigDelivery, sh)
	}
	if shAlias, _ := gv.Meta["side_hustle"].(string); shAlias != modern.SideHustleGigDelivery {
		t.Fatalf("expected query.character meta[side_hustle]=%q, got %q", modern.SideHustleGigDelivery, shAlias)
	}
	if shTxt, _ := gv.Meta["active_side_hustle_text"].(string); strings.TrimSpace(shTxt) == "" {
		t.Fatalf("expected non-empty active_side_hustle_text, got %q", shTxt)
	}
	if ret, _ := gv.Meta["retired"].(bool); ret {
		t.Fatalf("expected retired=false, got %v", gv.Meta["retired"])
	}
}

func TestV321CivicOfficeCareerTitleAndPrivateJobIncompatibility(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(77119, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "GBR",
		StartingAge:     34,
		StartingCashUSD: 500_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	act := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	// Simulate former airline captain who left employer (EmployerID == 0) and entered Parliament (Rung 3).
	_ = kernel.SetComponent(act, eng.Components, modern.CompCareer, modern.CareerComponent{
		CareerDefID: "airline_captain",
		SectorID:    "energy",
		TrackID:     "transport",
		EmployerID:  0,
	})
	ovUnemp := eng.WireOverview("ru", "t1")
	if ovUnemp.CareerTitle != "" {
		t.Fatalf("expected empty CareerTitle when EmployerID==0 and not in office, got %q", ovUnemp.CareerTitle)
	}

	pc.CivicOffice = &modern.CivicOfficeState{
		CountryID:  pc.ResidenceCountryID,
		Rung:       3,
		OfficeRole: modern.OfficeRoleLegislator,
		TitleKey:   "modern.civic.title.mp",
	}
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	ovMP := eng.WireOverview("ru", "t1")
	if !strings.Contains(strings.ToLower(ovMP.CareerTitle), "парламент") {
		t.Fatalf("expected Left Dossier CareerTitle to display MP title, got %q", ovMP.CareerTitle)
	}
	chMP := eng.QueryCharacter("ru")
	if !strings.Contains(strings.ToLower(chMP.RoleName), "парламент") {
		t.Fatalf("expected Career RoleName to display MP title, got %q", chMP.RoleName)
	}
	rawApply, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "flight_cadet_officer"})
	prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawApply})
	if prev.Valid {
		t.Fatalf("expected CmdApplyJob blocked while serving as full-time MP (Rung 3)")
	}
	if prev.Status != wire.ActionStatusBlocked {
		t.Fatalf("expected ActionStatusBlocked, got %q (%q)", prev.Status, prev.ErrorText)
	}

	// Verify update_routine_habits persists and surfaces sleep_quality & diet_quality in query.identity.
	rawHab, _ := sim.MarshalPayload(sim.UpdateRoutineHabitsPayload{SleepQuality: 95, DietQuality: 95})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdUpdateRoutineHabits, Payload: rawHab}); err != nil {
		t.Fatalf("CmdUpdateRoutineHabits: %v", err)
	}
	idView, err := eng.WireQueryGenericView("ru", "query.identity", nil)
	if err != nil {
		t.Fatalf("WireQueryGenericView(query.identity): %v", err)
	}
	if sq, _ := idView.Meta["sleep_quality"].(float64); sq != 95 {
		t.Fatalf("expected query.identity meta[sleep_quality]=95, got %v", idView.Meta["sleep_quality"])
	}
	if dq, _ := idView.Meta["diet_quality"].(float64); dq != 95 {
		t.Fatalf("expected query.identity meta[diet_quality]=95, got %v", idView.Meta["diet_quality"])
	}
}
