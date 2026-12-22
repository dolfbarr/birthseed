package modern

import (
	"math"
	"slices"
	"testing"

	"birthseed/internal/kernel"
)

func TestV0201BusinessArchetypesLicensesCREAndIncorporation(t *testing.T) {
	t.Parallel()

	archs := CanonicalBusinessArchetypes()
	if len(archs) != 11 {
		t.Fatalf("expected 11 canonical business archetypes, got %d", len(archs))
	}
	std, okStd := LookupBusinessArchetype("")
	if !okStd || std.ID != BizArchetypeStandard || std.MinSeedMult != 2.0 || std.InitHeadcount != 4 {
		t.Fatalf("expected empty archetype to normalize cleanly to standard defaults, got %+v ok=%v", std, okStd)
	}
	if _, ok := LookupBusinessArchetype("nonexistent_arch"); ok {
		t.Fatal("expected unknown archetype lookup to return false")
	}
	if !ArchetypeSupportsSector(BizArchetypeHospitalityVenue, "consumer") || ArchetypeSupportsSector(BizArchetypeHospitalityVenue, "defense") {
		t.Fatal("hospitality_venue sector support mismatch")
	}
	if got := DefaultSectorForArchetype(BizArchetypeSaaSDigital); got != "tech" {
		t.Fatalf("expected saas_digital default sector tech, got %q", got)
	}
	if got := DefaultSectorForArchetype("unknown"); got != "tech" {
		t.Fatalf("expected unknown default sector fallback tech, got %q", got)
	}

	// Private practice 8 licenses & alias normalization.
	lics := PrivatePracticeLicenses()
	if len(lics) != 8 {
		t.Fatalf("expected 8 private practice licenses, got %d", len(lics))
	}
	if norm := NormalizeLicenseTag("trade_master_cert"); norm != "trade_certified" {
		t.Fatalf("expected trade_master_cert alias -> trade_certified, got %q", norm)
	}
	if spec, ok := LookupPrivatePracticeLicense("trade_master_cert"); !ok || spec.Tag != "trade_certified" || spec.SectorID != "consumer" {
		t.Fatalf("unexpected trade license lookup: %+v ok=%v", spec, ok)
	}
	if first, ok := FirstActivePrivatePracticeLicense([]string{"foo", "bar_admitted", "licensed_md"}); !ok || first.Tag != "licensed_md" {
		t.Fatalf("expected canonical priority licensed_md over bar_admitted, got %+v ok=%v", first, ok)
	}
	if m, ok := MatchActivePrivatePracticeLicense([]string{"cpa_certified", "bar_admitted"}, "", "legal"); !ok || m.Tag != "bar_admitted" {
		t.Fatalf("expected sector match bar_admitted for legal, got %+v ok=%v", m, ok)
	}
	if _, ok := MatchActivePrivatePracticeLicense([]string{"cpa_certified"}, "licensed_md", ""); ok {
		t.Fatal("expected unowned requested license to fail match")
	}
	if _, ok := MatchActivePrivatePracticeLicense([]string{"cpa_certified"}, "cpa_certified", "legal"); ok {
		t.Fatal("expected sector-mismatched requested license to fail")
	}

	// Equity multiples: legacy/standard == 4x, SaaS scales in 6x..8x range.
	trailing := make([]kernel.Amount, 12)
	for i := range trailing {
		trailing[i] = 100_000
	}
	evStd := ComputeFirmEquityValue(FirmComponent{TrailingEBITDA: trailing}, 0)
	if evStd != 4_800_000 {
		t.Fatalf("expected 4x legacy/standard equity valuation 4800000, got %d", evStd)
	}
	evSaaSLow := ComputeFirmEquityValue(FirmComponent{Archetype: BizArchetypeSaaSDigital, Productivity: 1.0, TrailingEBITDA: trailing}, 0)
	evSaaSHigh := ComputeFirmEquityValue(FirmComponent{Archetype: BizArchetypeSaaSDigital, Productivity: 2.4, MarketShare: 0.25, TrailingEBITDA: trailing}, 0)
	if evSaaSLow != 7_200_000 || evSaaSHigh != 9_600_000 {
		t.Fatalf("expected 6x (7.2M) .. 8x (9.6M) SaaS valuation range, got low=%d high=%d", evSaaSLow, evSaaSHigh)
	}

	// Failure hazard wrapper preserves baseline for "" and cuts 40% for franchise_unit.
	inn := DefaultInnateAttributes()
	baseHaz := MonthlyBusinessFailureHazard(18, "consumer", 0.02, false, 1.0, 55, inn, nil, 0, false, 4.0)
	wrapStd := MonthlyBusinessFailureHazardForArchetype("", 18, "consumer", 0.02, false, 1.0, 55, inn, nil, 0, false, 4.0)
	wrapFran := MonthlyBusinessFailureHazardForArchetype(BizArchetypeFranchiseUnit, 18, "consumer", 0.02, false, 1.0, 55, inn, nil, 0, false, 4.0)
	if math.Abs(wrapStd-baseHaz) > 1e-12 {
		t.Fatalf("expected wrapper to match baseline exact for empty archetype: std=%v base=%v", wrapStd, baseHaz)
	}
	if math.Abs(wrapFran-baseHaz*0.60) > 1e-6 {
		t.Fatalf("expected franchise_unit hazard = 0.60x baseline: got %v want %v", wrapFran, baseHaz*0.60)
	}

	// CRE compatibility matrix.
	if !IsBusinessCompatibleWithCRE("healthcare", BizArchetypePrivatePractice, PropClassOffice) ||
		!IsBusinessCompatibleWithCRE("healthcare", BizArchetypePrivatePractice, PropClassRetail) {
		t.Fatal("private_practice should allow both office and retail CRE")
	}
	if !IsBusinessCompatibleWithCRE("real_estate", BizArchetypeTradesContractor, PropClassWarehouse) ||
		IsBusinessCompatibleWithCRE("real_estate", BizArchetypeHospitalityVenue, PropClassOffice) {
		t.Fatal("unexpected CRE archetype compatibility result")
	}
	if !IsBusinessCompatibleWithCRE("tech", BizArchetypeSaaSDigital, PropClassOffice) {
		t.Fatal("saas_digital should accept office CRE")
	}
}

func TestV0201SideHustlesTechWavesAndIncorporationMapping(t *testing.T) {
	t.Parallel()

	all := AllSideHustleIDs()
	adults := AllAdultSideHustleIDs()
	if len(all) != 10 || len(adults) != 9 {
		t.Fatalf("expected 10 total / 9 adult side hustles, got %d / %d", len(all), len(adults))
	}
	for _, id := range adults {
		spec, ok := LookupSideHustle(id)
		if !ok || spec.BaseWageMult <= 0 {
			t.Fatalf("invalid adult hustle spec for %q", id)
		}
		if g := ComputeSideHustleMonthlyGross(spec, 500_000, 80); g <= 0 {
			t.Fatalf("expected positive monthly gross for %q", id)
		}
	}
	if !SideHustleRequiresVehicle(SideHustleRideshareDriver) || !SideHustleRequiresLicense(SideHustleLicensedAdvisory) || !SideHustleRequiresRemoteReady(SideHustleIndieAppSideproject) {
		t.Fatal("hustle prerequisite helpers mismatch")
	}

	if _, _, _, ok := IncorporationTargetForHustle(SideHustleTeenPartTime, nil); ok {
		t.Fatal("teen_part_time must not incorporate directly")
	}
	if _, _, _, ok := IncorporationTargetForHustle(SideHustleLicensedAdvisory, nil); ok {
		t.Fatal("licensed_advisory incorporation without active license must report ok=false")
	}
	arch, sec, tag, ok := IncorporationTargetForHustle(SideHustleLicensedAdvisory, []string{"bar_admitted"})
	if !ok || arch != BizArchetypePrivatePractice || sec != "legal" || tag != "bar_admitted" {
		t.Fatalf("unexpected licensed_advisory incorporation mapping: %q %q %q ok=%v", arch, sec, tag, ok)
	}
	archSaaS, secSaaS, _, okSaaS := IncorporationTargetForHustle(SideHustleIndieAppSideproject, nil)
	if !okSaaS || archSaaS != BizArchetypeSaaSDigital || secSaaS != "tech" {
		t.Fatalf("unexpected indie app incorporation mapping: %q %q ok=%v", archSaaS, secSaaS, okSaaS)
	}

	// TechWave boost helper check.
	reg := kernel.NewComponentRegistry()
	_ = RegisterAll(reg)
	ws := kernel.NewWorldState(10, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:techwaves", Alive: true})
	_ = kernel.SetComponent(pool, reg, CompTechWaves, TechWavesComponent{
		Waves: []TechWaveRecord{
			{ID: "ai_automation", Phase: WavePhaseBoom, Maturity: 0.90, BoostSectorID: "tech", DisruptSectorID: "finance"},
			{ID: "dormant", Phase: WavePhaseDormant, Maturity: 0.0, BoostSectorID: "energy"},
		},
	})
	if boost := ActiveTechWaveBoostForSector(ws, reg, "tech"); boost <= 0.20 {
		t.Fatalf("expected strong positive tech wave boost, got %v", boost)
	}
	if drag := ActiveTechWaveBoostForSector(ws, reg, "finance"); drag >= 0 {
		t.Fatalf("expected negative disruption drag on finance, got %v", drag)
	}
	if !slices.Contains(all, SideHustleCreatorChannel) {
		t.Fatal("missing SideHustleCreatorChannel in canonical IDs")
	}
}
