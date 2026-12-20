package main

import (
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestStratifiedNonCore6BucketCoverage(t *testing.T) {
	t.Parallel()

	buckets := buildNonCore6IncomeBuckets()
	if got := classifyIncomeTierWB(800); got != IncomeTierLow {
		t.Fatalf("expected IncomeTierLow for $800, got %s", got)
	}
	if got := classifyIncomeTierWB(2500); got != IncomeTierLowerMiddle {
		t.Fatalf("expected IncomeTierLowerMiddle for $2500, got %s", got)
	}
	if got := classifyIncomeTierWB(8500); got != IncomeTierUpperMiddle {
		t.Fatalf("expected IncomeTierUpperMiddle for $8500, got %s", got)
	}
	if got := classifyIncomeTierWB(28000); got != IncomeTierHigh {
		t.Fatalf("expected IncomeTierHigh for $28000, got %s", got)
	}

	totalCountries := 0
	for _, tier := range AllIncomeTiers {
		targets := buckets[tier]
		if len(targets) == 0 {
			t.Fatalf("expected non-empty country bucket for WB tier %s", tier)
		}
		for _, tgt := range targets {
			if core6ISO3Set[tgt.ISO3] {
				t.Fatalf("Core-6 ISO3 %s leaked into stratified non-Core-6 tier %s", tgt.ISO3, tier)
			}
			if tgt.CityID == "" {
				t.Fatalf("missing CityID for country %s in tier %s", tgt.ISO3, tier)
			}
		}
		totalCountries += len(targets)
	}
	if totalCountries < 150 {
		t.Fatalf("expected >= 150 non-Core-6 countries across 4 tiers, got %d", totalCountries)
	}
}

func TestStratifiedMonteCarloSmokeAndMarkdown(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping stratified Monte Carlo smoke in -short mode")
	}
	t.Parallel()

	sum := RunStratifiedMonteCarlo(MonteCarloConfig{Seeds: 2, Workers: 2})
	if sum.ConservationErrors != 0 {
		t.Fatalf("expected 0 conservation errors in stratified MC, got %d", sum.ConservationErrors)
	}
	if sum.NaNOrPanicErrors != 0 {
		t.Fatalf("expected 0 NaN errors in stratified MC, got %d", sum.NaNOrPanicErrors)
	}
	md := FormatStratifiedMCMarkdown(sum)
	if !strings.Contains(md, "## 12. Stratified Non-Core-6 Regional Income-Tier Monte Carlo Summary") {
		t.Fatalf("missing Section 12 heading in stratified markdown:\n%s", md)
	}
	for _, tier := range AllIncomeTiers {
		r, ok := sum.Tiers[tier]
		if !ok || r.Seeds != 2 {
			t.Fatalf("expected 2 seeds for tier %s, got %+v", tier, r)
		}
		if !strings.Contains(md, string(tier)) {
			t.Fatalf("missing tier %s in markdown:\n%s", tier, md)
		}
	}
	for _, reg := range AllMacroRegionsMC {
		r, ok := sum.Regions[reg]
		if !ok || r.Seeds == 0 {
			t.Fatalf("expected macro-region %s runs in stratified MC, got %+v", reg, r)
		}
		if !strings.Contains(md, reg) {
			t.Fatalf("missing macro-region %s in markdown:\n%s", reg, md)
		}
	}
	if sum.HighFXCountries < 7 || sum.HighFXResult.Seeds < 7 || !strings.Contains(md, "BaseFX > 10,000") {
		t.Fatalf("expected >= 7 BaseFX > 10,000 countries in stratified MC, got countries=%d res=%+v", sum.HighFXCountries, sum.HighFXResult)
	}
}

func TestEvaluateStratifiedStrictFailureBranches(t *testing.T) {
	t.Parallel()

	badRegions := make(map[string]StratifiedTierSummary, len(AllMacroRegionsMC))
	for _, reg := range AllMacroRegionsMC {
		badRegions[reg] = StratifiedTierSummary{Tier: IncomeTierID(reg), Seeds: 12, LifespanP50: 35, LifespanP90: 106, BankruptcyPct: 40}
	}
	bad := StratifiedMCSummary{
		Config:             MonteCarloConfig{Seeds: 20, Workers: 4},
		ConservationErrors: 1,
		NaNOrPanicErrors:   1,
		Tiers: map[IncomeTierID]StratifiedTierSummary{
			IncomeTierLow:         {Tier: IncomeTierLow, Seeds: 20, LifespanP50: 32, LifespanP90: 106, PeakNWP50USD: 50000},
			IncomeTierLowerMiddle: {Tier: IncomeTierLowerMiddle, Seeds: 20, LifespanP50: 45, PeakNWP50USD: 40000},
			IncomeTierUpperMiddle: {Tier: IncomeTierUpperMiddle, Seeds: 20, LifespanP50: 48, PeakNWP50USD: 30000},
			// IncomeTierHigh also low NW and low lifespan
			IncomeTierHigh: {Tier: IncomeTierHigh, Seeds: 20, LifespanP50: 50, PeakNWP50USD: 20000},
		},
		Regions:      badRegions,
		HighFXResult: StratifiedTierSummary{Tier: "high_fx", Seeds: 14, LifespanP50: 40, LifespanP90: 106, BankruptcyPct: 40},
	}
	viols := EvaluateStratifiedStrict(bad)
	if len(viols) < 20 {
		t.Fatalf("expected >= 20 strict stratified violations across tiers, regions, and HighFX, got %v", viols)
	}

	missing := StratifiedMCSummary{
		Config: MonteCarloConfig{Seeds: 2, Workers: 1},
		Tiers:  map[IncomeTierID]StratifiedTierSummary{},
	}
	if len(EvaluateStratifiedStrict(missing)) != 12 {
		t.Fatalf("expected 12 missing-stratum failures (4 tiers + 7 regions + 1 highFX), got %v", EvaluateStratifiedStrict(missing))
	}
}

func TestArchetypeBotsPromoForkUpgradeAndFixedIDs(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(19499, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingAge: 24, StartingCashUSD: 8_000_000, StartingEducation: 90,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)

	// Verify promo fork resolves using fixed choose_mgmt choice ID instead of stale management/ic ID.
	ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "promo_test",
		StoryletID: modern.StoryletCareerPromoFork,
		EventSeq:   ws.NextEventSeq(),
		Choices: []kernel.InterruptChoice{
			{ID: "defer", Label: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Defer")})},
			{ID: "choose_mgmt", Label: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Mgmt")})},
			{ID: "choose_ic", Label: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("IC")})},
		},
	})
	if err := mcResolveInterrupts(eng, ArchGrinder); err != nil {
		t.Fatalf("mcResolveInterrupts promo fork: %v", err)
	}
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected promo fork interrupt resolved, remaining=%d", len(ws.PendingInterrupts))
	}

	// Exercise sorted careers & mcPickCareerID + upgrade path + ArchRiskFounder/ArchFrugalInvestor/ArchAdversarialExpl policy paths.
	sortedCareers := make([]modern.CareerDef, 0, len(eng.Bundle.Careers))
	for _, cdef := range eng.Bundle.Careers {
		sortedCareers = append(sortedCareers, cdef)
	}
	slices.SortFunc(sortedCareers, func(a, b modern.CareerDef) int {
		if a.Rung != b.Rung {
			if a.Rung > b.Rung {
				return -1
			}
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	if cid := mcPickCareerID(sortedCareers, pc, 90, "USA", true); cid == "" {
		t.Fatal("expected valid top career match for 90 edu")
	}
	if err := kernel.SetComponent(act, eng.Components, modern.CompCareer, modern.CareerComponent{
		CareerDefID:  "junior_analyst",
		EmployerID:   1,
		Rung:         1,
		TenureMonths: 14,
	}); err != nil {
		t.Fatalf("SetComponent career: %v", err)
	}

	lastTick := kernel.Tick(-12)
	mcRunArchetypePolicy(eng, act, pc, ArchFrugalInvestor, sortedCareers, &lastTick)
	lastTick = kernel.Tick(-12)
	mcRunArchetypePolicy(eng, act, pc, ArchRiskFounder, sortedCareers, &lastTick)
	lastTick = kernel.Tick(-12)
	mcRunArchetypePolicy(eng, act, pc, ArchAdversarialExpl, sortedCareers, &lastTick)
}
