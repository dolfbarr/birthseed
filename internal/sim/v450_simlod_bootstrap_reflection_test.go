package sim

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
	"birthseed/internal/storage"
)

func TestV450SimLODBootstrapPlannersReflectionEducation(t *testing.T) {
	t.Parallel()

	// 1. Bootstrap edge cases: NewEngineFromBundle(nil), invalid WorldDataSQLitePath, ISL & NGA multiples.
	if nilEng, err := NewEngineFromBundle(nil, 1, kernel.CadenceMonthly); err != nil || nilEng == nil {
		t.Fatalf("NewEngineFromBundle(nil) = (%v, %v), expected default bundle fallback", nilEng, err)
	}

	// Spawn multiples across ISL (Icelandic patronymic) and NGA (Yoruba twin ritual).
	for _, tc := range []struct {
		iso  string
		mode string
		want int
	}{
		{"ISL", modern.MultipleModeMZTwin, 2},
		{"NGA", modern.MultipleModeDZTwin, 2},
		{"NGA", modern.MultipleModeTriplet, 3},
		{"USA", modern.MultipleModeSingle, 1},
	} {
		eM, err := NewPlayableModernEngine(45010, kernel.CadenceMonthly, LaunchOptions{
			Mode:              LaunchModeCustomBirth,
			CountryISO3:       tc.iso,
			StartingAge:       0,
			MultipleBirthMode: tc.mode,
		})
		if err != nil {
			t.Fatalf("spawn %s/%s: %v", tc.iso, tc.mode, err)
		}
		siblings := len(eM.State.Graph.Outgoing(eM.State.ActiveActorID, kernel.RelSibling))
		if tc.want >= 2 && siblings < tc.want-1 {
			t.Fatalf("spawn %s/%s: expected >=%d twin/triplet siblings, got %d", tc.iso, tc.mode, tc.want-1, siblings)
		}
	}

	// applyStudioInnateOverrides (custom valid/invalid, sandbox).
	baseInnate := modern.InnateAttributes{Intellect: 10, Physique: 10, Charisma: 10, Willpower: 10, Luck: 10}
	if _, err := applyStudioInnateOverrides(baseInnate, LaunchOptions{
		Mode: LaunchModeCustomBirth, StudioMode: "custom",
		InnateIntellect: 18, InnatePhysique: 18, InnateCharisma: 18, InnateWillpower: 18, InnateLuck: 18,
	}); err == nil {
		t.Fatal("expected point-buy validation failure for maxed stats")
	}
	if got, err := applyStudioInnateOverrides(baseInnate, LaunchOptions{
		Mode: LaunchModeCustomBirth, StudioMode: "sandbox",
		InnateIntellect: 16, InnatePhysique: 14, InnateCharisma: 12, InnateWillpower: 12, InnateLuck: 11,
	}); err != nil || got.Intellect != 16 {
		t.Fatalf("sandbox innate override failed: got=%+v err=%v", got, err)
	}

	// applyCustomNameOverrides (EN-only, RU-only, patronymic, surname2, empty NameOrder).
	baseID := statsdb.GeneratedIdentity{FirstNameEN: "John", FirstNameRU: "Джон", Surname1EN: "Doe", Surname1RU: "Доу"}
	idEN := applyCustomNameOverrides(baseID, statsdb.OnomasticsRoute{}, false, 1995, LaunchOptions{
		Mode: LaunchModeCustomBirth, CustomGivenEN: "Alex", CustomPatronymicEN: "Ivanovich", CustomSurname1EN: "Petrov", CustomSurname2EN: "Jr",
	})
	if idEN.FirstNameRU != "Alex" || idEN.Surname2RU != "Jr" {
		t.Fatalf("EN-only override mismatch: %+v", idEN)
	}
	idRU := applyCustomNameOverrides(baseID, statsdb.OnomasticsRoute{}, true, 1995, LaunchOptions{
		Mode: LaunchModeCustomBirth, CustomGivenRU: "Анна", CustomPatronymicRU: "Ивановна", CustomSurname1RU: "Смирнова", CustomSurname2RU: "Белова",
	})
	if idRU.FirstNameEN != "Анна" || idRU.Surname2EN != "Белова" {
		t.Fatalf("RU-only override mismatch: %+v", idRU)
	}

	// Main engine for SimLOD, NamePool, WildcardRoll, Planners, Reflection, Education.
	eng, err := NewPlayableModernEngine(45011, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 5_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	badBundle := *eng.Bundle
	badBundle.WorldDataSQLitePath = filepath.Join(t.TempDir(), "does_not_exist.sqlite")
	if _, err := NewEngineFromBundle(&badBundle, 101, kernel.CadenceMonthly); err == nil {
		t.Fatal("expected error for nonexistent WorldDataSQLitePath")
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// 2. WireNamePool & WireWildcardRoll.
	for _, req := range []wire.NamePoolRequestDTO{
		{ISO3: ""},
		{ISO3: "RUS", BiologicalSex: "bogus", BirthEra: "1995", Limit: 200, PreviewGivenEN: "Ivan", PreviewSurname1EN: "Ivanov"},
		{ISO3: "USA", BiologicalSex: modern.BioSexFemale, PreviewGivenRU: "Мэри", PreviewPatronymRU: "Энн", PreviewSurname1RU: "Смит", PreviewSurname2RU: "Джонс"},
	} {
		resp := eng.WireNamePool(req)
		if resp.PoolID == "" {
			t.Fatalf("WireNamePool returned empty PoolID for req %+v", req)
		}
	}
	for s := uint64(1); s <= 15; s++ {
		wc := eng.WireWildcardRoll(wire.WildcardRollRequestDTO{Lang: "en", Seed: wire.NewSeedStr(s)})
		if wc.PremiseEN == "" || wc.Launch.CountryISO3 == "" {
			t.Fatalf("WireWildcardRoll seed %d incomplete: %+v", s, wc)
		}
	}

	// 3. SimLOD: PromoteCityToActive + CmdPromoteAndRelocate Plan guards & Execute.
	sum := eng.QuerySimLODSummary()
	if sum.TotalCountries < 50 || sum.TotalCities < 100 {
		t.Fatalf("unexpected SimLOD summary: %+v", sum)
	}
	regions := eng.QueryBirthRegions()
	if len(regions) == 0 {
		t.Fatal("expected non-empty QueryBirthRegions")
	}
	if _, _, err := eng.PromoteCityToActive("nonexistent_city_xyz"); err == nil {
		t.Fatal("expected error promoting unknown city")
	}

	// Find an unpromoted city in a cohort country and an unpromoted city in a promoted country (USA).
	poolEnt := eng.findSimLODPool()
	lodComp, _, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, eng.Components, modern.CompSimLOD)
	var unpromotedCohortCityID, unpromotedDomesticCityID, promotedForeignCityID string
	for _, ci := range lodComp.Cities {
		if !ci.Promoted && ci.CountryISO3 == "USA" && unpromotedDomesticCityID == "" {
			unpromotedDomesticCityID = ci.ID
		}
		if !ci.Promoted && ci.CountryISO3 != "USA" && ci.CountryISO3 != "GBR" && ci.CountryISO3 != "DEU" && ci.CountryISO3 != "JPN" && unpromotedCohortCityID == "" {
			unpromotedCohortCityID = ci.ID
		}
		if ci.Promoted && ci.CountryISO3 != "USA" && promotedForeignCityID == "" {
			promotedForeignCityID = ci.ID
		}
	}
	if unpromotedDomesticCityID != "" {
		cID1, cityID1, err := eng.PromoteCityToActive(unpromotedDomesticCityID)
		if err != nil || cID1 == 0 || cityID1 == 0 {
			t.Fatalf("PromoteCityToActive(domestic unpromoted %s): err=%v", unpromotedDomesticCityID, err)
		}
		// Idempotent 2nd call.
		cID2, cityID2, err := eng.PromoteCityToActive(unpromotedDomesticCityID)
		if err != nil || cID2 != cID1 || cityID2 != cityID1 {
			t.Fatalf("idempotent PromoteCityToActive mismatch: (%d,%d) vs (%d,%d) err=%v", cID2, cityID2, cID1, cityID1, err)
		}
	}

	execPromote := func(p PromoteAndRelocatePayload) error {
		raw, _ := MarshalPayload(p)
		return eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdPromoteAndRelocate, Payload: raw})
	}
	// Plan guard: empty ID, unknown ID, already in current city.
	if err := execPromote(PromoteAndRelocatePayload{}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("empty city expected ErrInvalidCommand, got %v", err)
	}
	if err := execPromote(PromoteAndRelocatePayload{GlobalCityID: "no_such_city"}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("unknown city expected ErrInvalidCommand, got %v", err)
	}
	if err := execPromote(PromoteAndRelocatePayload{GlobalCityID: "modern:city:nyc"}); err == nil {
		t.Fatal("expected blocked error relocating to current city")
	}
	// Plan guard: incarcerated & conscripted.
	pc.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if err := execPromote(PromoteAndRelocatePayload{GlobalCityID: unpromotedCohortCityID}); err == nil {
		t.Fatal("expected blocked error while incarcerated")
	}
	pc.LegalStatus = modern.LegalStatusClean
	pc.Conscription = modern.ConscriptionState{Status: modern.ConscriptionStatusActive}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if err := execPromote(PromoteAndRelocatePayload{GlobalCityID: unpromotedCohortCityID}); err == nil {
		t.Fatal("expected blocked error during conscription")
	}
	pc.Conscription = modern.ConscriptionState{}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Plan guard: foreign no visa -> prereq; then grant citizenship/visa and test bad PartnerPlan -> invalid.
	if unpromotedCohortCityID != "" {
		var cohortISO string
		for _, ci := range lodComp.Cities {
			if ci.ID == unpromotedCohortCityID {
				cohortISO = ci.CountryISO3
				break
			}
		}
		if err := execPromote(PromoteAndRelocatePayload{GlobalCityID: unpromotedCohortCityID}); err == nil {
			t.Fatal("expected visa prereq error for foreign cohort city")
		}
		pc.ActiveVisas = append(pc.ActiveVisas, modern.VisaRecord{CountryISO3: cohortISO, Kind: modern.VisaPermanentRes, ExpiresAtTick: ws.Clock.Tick + 120})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if err := execPromote(PromoteAndRelocatePayload{GlobalCityID: unpromotedCohortCityID, PartnerPlan: "bogus"}); !errors.Is(err, ErrInvalidCommand) {
			t.Fatalf("bad partner_plan expected ErrInvalidCommand, got %v", err)
		}
		// Execute promotion + relocation to unpromoted cohort city!
		if err := execPromote(PromoteAndRelocatePayload{GlobalCityID: unpromotedCohortCityID}); err != nil {
			t.Fatalf("PromoteAndRelocate to cohort city %s failed: %v", unpromotedCohortCityID, err)
		}
	}

	// 4. Planners: projectCountryAndCityReadOnly, simLODCountryToComponent, QueryCityComparison, QueryTaxFIRESimulation.
	if _, _, _, _, ok := eng.projectCountryAndCityReadOnly("en", "missing_city"); ok {
		t.Fatal("expected false for missing city")
	}
	var anotherCohortCity string
	lodComp, _, _ = kernel.GetComponent[modern.SimLODComponent](poolEnt, eng.Components, modern.CompSimLOD)
	for _, ci := range lodComp.Cities {
		if !ci.Promoted {
			anotherCohortCity = ci.ID
			break
		}
	}
	if anotherCohortCity != "" {
		if _, _, cnEN, _, ok := eng.projectCountryAndCityReadOnly("en", anotherCohortCity); !ok || cnEN == "" {
			t.Fatalf("projectCountryAndCityReadOnly(en, %s) failed", anotherCohortCity)
		}
		if _, _, cnRU, _, ok := eng.projectCountryAndCityReadOnly("ru", anotherCohortCity); !ok || cnRU == "" {
			t.Fatalf("projectCountryAndCityReadOnly(ru, %s) failed", anotherCohortCity)
		}
	}
	_ = simLODCountryToComponent(ws, eng.Components, modern.SimLODCountry{ISO3: "ZZZ"})
	cmpEN := eng.QueryCityComparison("en", []string{"modern:city:nyc", anotherCohortCity})
	if len(cmpEN.Columns) == 0 {
		t.Fatal("expected columns from QueryCityComparison")
	}
	cmpRU := eng.QueryCityComparison("ru", []string{"modern:city:nyc", anotherCohortCity})
	if len(cmpRU.Columns) == 0 {
		t.Fatal("expected RU columns from QueryCityComparison")
	}
	fireRU := eng.QueryTaxFIRESimulation("ru", TaxFIRESimParams{
		IncludeStatePension: true,
		AssumeExpatRegime:   true,
		CompareISO3s:        []string{"ARE", "PRT"},
	})
	if len(fireRU.Trajectory) == 0 || len(fireRU.Jurisdictions) == 0 {
		t.Fatalf("expected FIRE trajectory and jurisdictions, got traj=%d jur=%d", len(fireRU.Trajectory), len(fireRU.Jurisdictions))
	}

	// 5. Reflection: localizeAnchorTag variants & QueryLifeReflection (EN/RU, >12 anchors, HallOfFame).
	storeDir := t.TempDir()
	ts, err := storage.OpenTimelineStore(context.Background(), filepath.Join(storeDir, "hof.sqlite"))
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	defer func() { _ = ts.Close() }()
	if err := ts.UpsertHallOfFame(context.Background(), storage.HallOfFameRecord{
		TimelineID: "h1", ActorEntityID: 1, FullNameEN: "A", AgeYears: 65, PeakNetWorthUSD: 1_000_000_00,
	}); err != nil {
		t.Fatalf("UpsertHallOfFame: %v", err)
	}
	eng.timelineStore = ts

	tags := []modern.MemoryAnchor{
		{ID: "a1", Caption: "Custom Cap"},
		{ID: "a2", Tag: ""},
		{ID: "a3", Tag: "childhood_dream:astronaut"},
		{ID: "a4", Tag: "gap_year:backpack"},
		{ID: "a5", Tag: "club_tournament:football"},
		{ID: "a6", Tag: "foundation_grant:clinic"},
		{ID: "a7", Tag: "USA"},
		{ID: "a8", Tag: "snake_case_milestone"},
		{ID: "a9", Tag: "PlainTag"},
		{ID: "a10", Tag: "extra_1", Tick: 10},
		{ID: "a11", Tag: "extra_2", Tick: 11},
		{ID: "a12", Tag: "extra_3", Tick: 12},
		{ID: "a13", Tag: "extra_4", Tick: 13},
	}
	for _, a := range tags {
		_ = eng.localizeAnchorTag("en", a)
		_ = eng.localizeAnchorTag("ru", a)
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.MemoryAnchors = tags
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	refEN := eng.QueryLifeReflection("en")
	if len(refEN.Album) != 12 || refEN.LocalHallRunsCount != 1 {
		t.Fatalf("QueryLifeReflection album=%d hof=%d", len(refEN.Album), refEN.LocalHallRunsCount)
	}
	refRU := eng.QueryLifeReflection("ru")
	if len(refRU.Metrics) == 0 {
		t.Fatal("expected RU reflection metrics")
	}

	// 6. Education helpers: FormatEarnedDegreeLabel (Meister DEU, empty ISO, spec/minor), QueryParentTuitionSupport, QueryStudyAbroadDestinations.
	meister := eng.FormatEarnedDegreeLabel("en", modern.EarnedDegree{CountryISO3: "DEU", Tier: modern.DegreeVocational, MajorID: "applied_trades"}, true)
	if meister == "" {
		t.Fatal("expected non-empty Meister label")
	}
	var specMajor, specID, minorMajor string
	for id, fac := range eng.Bundle.Faculties {
		if len(fac.Specializations) > 0 && specMajor == "" {
			specMajor = id
			specID = fac.Specializations[0].ID
		} else if minorMajor == "" && id != specMajor {
			minorMajor = id
		}
	}
	degLbl := eng.FormatEarnedDegreeLabel("en", modern.EarnedDegree{
		CountryISO3: "", Tier: modern.DegreeBachelors, MajorID: specMajor, SpecializationID: specID, MinorMajorID: minorMajor,
	}, false)
	if degLbl == "" {
		t.Fatal("expected formatted degree label")
	}
	_ = eng.QueryParentTuitionSupport("en", modern.DegreeBachelors, 500_000)
	_ = eng.QueryParentTuitionSupport("ru", modern.DegreeBachelors, 500_000)
	if dests := eng.QueryStudyAbroadDestinations("en"); len(dests) == 0 {
		t.Fatal("expected study abroad destinations")
	}
}
