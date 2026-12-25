package sim

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV300TimelinePreviewVisibilityProcessesAndFacades(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(20263020, kernel.CadenceMonthly, LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     32,
		StartingCashUSD: 300_000_000, // $3M -> unlocks Family Office visibility
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	ws := eng.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	now := ws.Clock.Tick

	// 1. Populate all active process kinds so QueryActiveProcesses exercises every branch.
	pc.ActiveInterview = &modern.InterviewState{CareerDefID: "modern:career:software_engineer", Stage: "panel", ScheduledTick: now + 2}
	pc.EnrolledDegrees = []modern.EnrolledDegree{{Tier: modern.DegreeMasters, MajorID: "computer_science", CountryISO3: "USA", MonthsLeft: 18}}
	pc.ExamRetakeMonthsLeft = 4
	pc.SemesterExchange = &modern.SemesterExchangeState{HostISO3: "DEU", TotalMonths: 6, MonthsLeft: 3}
	pc.ClinicalTraining = &modern.ClinicalTrainingProgress{Track: "residency", CountryISO3: "USA", RequiredMonths: 36, CompletedMonths: 12}
	pc.LegalTraining = &modern.LegalTrainingProgress{Profile: "pupillage", CountryISO3: "GBR", RequiredMonths: 12, CompletedMonths: 4}
	pc.LicenseAdaptations = []modern.LicenseAdaptationState{{ItemDefID: "modern:item:bar_exam", TargetISO3: "DEU", TotalMonths: 12, MonthsLeft: 5}}
	pc.ActiveVisas = []modern.VisaRecord{{CountryISO3: "CAN", PendingAdjudication: true, GrantedAtTick: now, AdjudicationTick: now + 6}}
	pc.SponsoredRelatives = []modern.SponsorshipRecord{{RelativeID: 99, TargetISO3: "USA", Status: "queued", FiledTick: now, ApproveTick: now + 8}}
	pc.USPriorityDateTick = now
	pc.USImmigrationCategory = "EB2"
	pc.SelfBuild = &modern.SelfBuildProject{CityID: pc.ResidenceCityID, Stage: 2}
	pc.Prototypes = []modern.PrototypeProject{{ID: "proto1", Domain: "biotech", Stage: "prototyping", MonthsTotal: 12, MonthsDone: 4}}
	pc.PassionProjects = []modern.PassionProject{{ID: "pp1", Kind: "book", Title: "Novel", TargetMonths: 10, ProgressMonths: 3}}
	pc.PregnancyMonthsLeft = 5
	pc.ParentalLeaveUntilTick = now + 4
	pc.Conscription = modern.ConscriptionState{CountryISO3: "FIN", Status: modern.ConscriptionStatusActive, MonthsLeft: 6}
	pc.CivicOffice = &modern.CivicOfficeState{
		CountryISO3:         "USA",
		CampaignActive:      true,
		CampaignTargetRole:  "mayor",
		CampaignResolveTick: now + 4,
		PostOffice:          &modern.PostOfficeState{MemoirTitle: "My Term", MemoirRemainingMonths: 6},
	}
	pc.PrisonState = &modern.PrisonState{OrigSentenceMonths: 12, ServedMonths: 3, Routine: "study"}
	pc.IncarceratedUntilTick = now + 9
	pc.GapYearActiveUntil = now + 6
	pc.RetirementAccounts = []modern.RetirementAccount{{Currency: "usd", Balance: 500_000}}
	pc.Remittances = []modern.RemittanceOrder{{Active: true}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, modern.SocialProfileComponent{
		Apprenticeship:  &modern.ApprenticeshipState{TradeSpec: "electrician", MonthsCompleted: 6, MonthsRemaining: 18},
		ActiveIVF:       &modern.IVFCycleState{CountryISO3: "USA", TotalMonths: 6, MonthsLeft: 3},
		ActiveSurrogacy: &modern.SurrogacyState{CountryISO3: "USA", TotalMonths: 12, MonthsLeft: 7},
		ActiveAdoption:  &modern.AdoptionState{Bracket: "infant", TotalMonths: 18, MonthsLeft: 10},
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, modern.HealthComponent{
		MedicalLeaveStartedTick: now,
		MedicalLeaveUntilTick:   now + 3,
		SabbaticalStartedTick:   now,
		SabbaticalUntilTick:     now + 6,
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCreative, modern.CreativeStudioComponent{
		ActiveProjects: []modern.CreativeProject{{ID: "cp1", Medium: "film", MonthsTotal: 12, MonthsDone: 5}},
	})
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true, NameRef: kernel.NewTextRef("modern.prop.home", nil)})
	_ = kernel.SetComponent(prop, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID:              pc.ResidenceCityID,
		PropertyTier:        modern.TierSuburban,
		RenovationLockUntil: now + 4,
		Development:         &modern.LandDevState{Phase: "permitting", StartTick: now, PhaseEndTick: now + 5},
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: prop.ID, Kind: kernel.RelOwns})

	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, NameRef: kernel.NewTextRef("modern.sector.tech", nil)})
	_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
		RDPrograms: []modern.RDProgram{{ID: "rd1", TargetTicks: 12, ProgressTicks: 4}},
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: biz.ID, Kind: kernel.RelOwns})

	storeEnt, sc := modern.FindOrCreateSecretsStore(ws, eng.Components)
	sc.Secrets = append(sc.Secrets, modern.SecretRecord{ID: "s1", SubjectID: actorID, Kind: "affair"})
	sc.ActiveOps = append(sc.ActiveOps, modern.CovertOpRecord{ID: "op1", OperatorID: actorID, OpKind: "intel", StartedTick: now, ResolveTick: now + 3})
	_ = kernel.SetComponent(storeEnt, eng.Components, modern.CompSecrets, sc)

	procs := eng.QueryActiveProcesses("en")
	if len(procs) < 18 {
		t.Fatalf("expected >= 18 active processes, got %d", len(procs))
	}
	if (*Engine)(nil).QueryActiveProcesses("en") != nil {
		t.Fatal("nil engine QueryActiveProcesses should return nil")
	}

	// 2. QueryUIVisibility & QueryUIVisibilityWithSeen.
	vis := eng.QueryUIVisibility("standard")
	if !vis.IsAdult || !vis.ShowFinanceSidebar || !vis.ShowHomestead || !vis.ShowSecrets || vis.SecretsCount == 0 {
		t.Fatalf("unexpected QueryUIVisibility: %+v", vis)
	}
	visSeen := eng.QueryUIVisibilityWithSeen("classroom", []string{PanelMoney, PanelLifeCareer, " "})
	if len(visSeen.SeenPanels) != 2 || len(visSeen.NewUnlocks) >= len(visSeen.UnlockedPanels) {
		t.Fatalf("unexpected QueryUIVisibilityWithSeen: %+v", visSeen)
	}

	// 3. StripEventChoiceStatSpoilers across spoilers, currency-only parens, and clean text.
	if got := StripEventChoiceStatSpoilers("Take the risky deal (+12% odds, -5 stress)"); got != "Take the risky deal" {
		t.Fatalf("StripEventChoiceStatSpoilers spoiler got %q", got)
	}
	if got := StripEventChoiceStatSpoilers("Buy textbook ($500)"); got != "Buy textbook ($500)" {
		t.Fatalf("StripEventChoiceStatSpoilers currency got %q", got)
	}
	if got := StripEventChoiceStatSpoilers("Simple choice"); got != "Simple choice" {
		t.Fatalf("StripEventChoiceStatSpoilers plain got %q", got)
	}
	if got := StripEventChoiceStatSpoilers("Meet Alice (old friend)"); got != "Meet Alice (old friend)" {
		t.Fatalf("StripEventChoiceStatSpoilers non-spoiler got %q", got)
	}

	// 4. ExtractActiveTimelinePreview + classifyTimelineSaveKind + ExtractStoredTimelinePreview + TimelineArchive facades.
	for _, tc := range []struct {
		meta TimelineMeta
		want string
	}{
		{TimelineMeta{IsIronman: true}, "ironman"},
		{TimelineMeta{ScenarioID: "refugee"}, "scenario"},
		{TimelineMeta{Name: "Quicksave 1"}, "quicksave"},
		{TimelineMeta{ID: "main", Name: "Life"}, "autosave"},
		{TimelineMeta{ID: "custom", Name: "Manual Slot"}, "manual"},
	} {
		if got := classifyTimelineSaveKind(tc.meta); got != tc.want {
			t.Errorf("classifyTimelineSaveKind(%+v) = %q, want %q", tc.meta, got, tc.want)
		}
	}

	prev := eng.ExtractActiveTimelinePreview("en", TimelineMeta{ID: "main", Name: "Autosave"})
	if prev.CharacterName == "" || prev.City == "" || prev.Country == "" || prev.SaveKind != "autosave" {
		t.Fatalf("unexpected active preview: %+v", prev)
	}
	// Retired and deceased role labels.
	pc.Retired = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = eng.ExtractActiveTimelinePreview("en", TimelineMeta{ID: "m2", Name: "Slot"})
	actor.Alive = false
	_ = eng.ExtractActiveTimelinePreview("en", TimelineMeta{ID: "m3", Name: "Slot"})
	actor.Alive = true
	pc.Retired = false
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	ctx := context.Background()
	archive, err := OpenTimelineArchive(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = archive.Close() }()

	snap, err := kernel.EncodeSnapshot(eng.State, kernel.SnapshotMeta{SimVersion: SimVersion}, eng.Components)
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	meta := TimelineMeta{ID: "tl-prev", Name: "Manual Save", Seed: eng.State.Seed, PackSimHash: eng.Bundle.SimPackHash()}
	if err := archive.CreateTimeline(ctx, meta, snap); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}
	storedPrev := eng.ExtractStoredTimelinePreview(ctx, archive, "en", meta)
	if storedPrev.CharacterName == "" || storedPrev.SaveKind != "manual" {
		t.Fatalf("ExtractStoredTimelinePreview mismatch: %+v", storedPrev)
	}

	// TimelineArchive facade methods (nil guard + live calls).
	var nilArchive *TimelineArchive
	if _, _, err := nilArchive.LookupIdempotencyKey(ctx, "x", "k"); err == nil {
		t.Fatal("expected nil archive error")
	}
	if _, err := nilArchive.QueryTelemetry(ctx, "x", 1, "nw"); err == nil {
		t.Fatal("expected nil archive error")
	}
	if _, _, err := nilArchive.QueryChroniclePage(ctx, "x", nil, 0, 10); err == nil {
		t.Fatal("expected nil archive error")
	}
	if _, _, err := nilArchive.QueryChroniclePageScoped(ctx, "x", nil, 0, 10, "all"); err == nil {
		t.Fatal("expected nil archive error")
	}
	if _, err := nilArchive.GetSeenPanels(ctx, "x", 1); err == nil {
		t.Fatal("expected nil archive error")
	}
	if err := nilArchive.MarkPanelsSeen(ctx, "x", 1, []string{"a"}, 0); err == nil {
		t.Fatal("expected nil archive error")
	}
	if err := nilArchive.SeedSeenPanels(ctx, "x", 1, []string{"a"}, 0); err == nil {
		t.Fatal("expected nil archive error")
	}

	if _, ok, err := archive.LookupIdempotencyKey(ctx, "tl-prev", "missing"); err != nil || ok {
		t.Fatalf("LookupIdempotencyKey: ok=%v err=%v", ok, err)
	}
	if _, err := archive.QueryTelemetry(ctx, "tl-prev", actorID, "nw_usd"); err != nil {
		t.Fatalf("QueryTelemetry: %v", err)
	}
	if _, _, err := archive.QueryChroniclePage(ctx, "tl-prev", nil, 0, 10); err != nil {
		t.Fatalf("QueryChroniclePage: %v", err)
	}
	if _, _, err := archive.QueryChroniclePageScoped(ctx, "tl-prev", nil, 0, 10, "personal_feed"); err != nil {
		t.Fatalf("QueryChroniclePageScoped: %v", err)
	}
	if err := archive.SeedSeenPanels(ctx, "tl-prev", actorID, []string{"money"}, 0); err != nil {
		t.Fatalf("SeedSeenPanels: %v", err)
	}
	if err := archive.MarkPanelsSeen(ctx, "tl-prev", actorID, []string{"markets"}, 1); err != nil {
		t.Fatalf("MarkPanelsSeen: %v", err)
	}
	seen, err := archive.GetSeenPanels(ctx, "tl-prev", actorID)
	if err != nil || len(seen) != 2 {
		t.Fatalf("GetSeenPanels: %v %v", seen, err)
	}

	// 5. Pack facades: ScaffoldPack & DiscoverPacks & DefaultPacksDir.
	packDir := filepath.Join(t.TempDir(), "my-mod")
	if _, err := ScaffoldPack(PackScaffoldOptions{TargetDir: packDir, ID: "my-mod", Name: "My Mod"}); err != nil {
		t.Fatalf("ScaffoldPack: %v", err)
	}
	if found := DiscoverPacks([]string{filepath.Dir(packDir)}); len(found) == 0 {
		t.Fatal("DiscoverPacks returned empty")
	}
	if d := DefaultPacksDir(); strings.TrimSpace(d) == "" {
		t.Fatal("DefaultPacksDir returned empty")
	}

	// 6. Hydrate pack-data builders and helper utilities.
	heritageData := BuildHeritagePackData()
	if len(heritageData.Ethnicities) == 0 {
		t.Fatal("BuildHeritagePackData returned empty tables")
	}
	namesData := BuildNamesPackData()
	if len(namesData.CulturePools) == 0 {
		t.Fatal("BuildNamesPackData returned empty pools")
	}
	if got := capitalizeFirstRune("hello"); got != "Hello" {
		t.Fatalf("capitalizeFirstRune got %q", got)
	}
	if got := capitalizeFirstRune(""); got != "" {
		t.Fatalf("capitalizeFirstRune empty got %q", got)
	}
	for _, lang := range []string{"en", "ru"} {
		_ = joinMemoirPhrases(nil, lang)
		_ = joinMemoirPhrases([]string{"one"}, lang)
		_ = joinMemoirPhrases([]string{"one", "two"}, lang)
		_ = joinMemoirPhrases([]string{"one", "two", "three"}, lang)
	}
	for _, cat := range []string{"", "all", "life", "career", "finance", "social", "world", "legal"} {
		_ = matchesChronicleCategory(kernel.ChronicleEntry{Category: "life"}, cat)
		_ = matchesChronicleCategory(kernel.ChronicleEntry{Category: "macro", WorldNews: true}, cat)
	}
	_ = defaultPatentSector(modern.PersonComponent{EarnedDegrees: []modern.EarnedDegree{{MajorID: "medicine_health"}}}, modern.CareerComponent{}, func(string) bool { return true })
	_ = defaultPatentSector(modern.PersonComponent{}, modern.CareerComponent{SectorID: "finance"}, func(string) bool { return true })
	_ = defaultPatentSector(modern.PersonComponent{}, modern.CareerComponent{}, func(string) bool { return false })
}
