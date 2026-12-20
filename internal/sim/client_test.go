package sim

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestInProcessClientBoundaryMethodsAndEnums(t *testing.T) {
	t.Parallel()

	if NewInProcessClient(nil) != nil {
		t.Fatal("expected nil InProcessClient for nil engine")
	}
	var nilClient *InProcessClient
	if nilClient.UnderlyingEngine() != nil {
		t.Fatal("expected nil UnderlyingEngine on nil client")
	}

	var nilEng *Engine
	nilEng.SetStorytellerPreset("calm")
	nilEng.PruneArchivedPersonalChronicle(50)
	if nilEng.StateCacheKey().Tick != 0 || nilEng.StateSummary().HasState {
		t.Fatal("expected zero state key/summary on nil engine")
	}
	if nilEng.StateChronicleSince(0) != nil || nilEng.FormatTickDate(1, "en") != "" {
		t.Fatal("expected empty chronicle/date on nil engine")
	}
	if nilEng.ConvertCurrencyFX(500, "usd", "eur") != 500 || nilEng.ScaleUSD2026ToLocal(0, "usd") != 0 || nilEng.ScaleUSD2026ToLocal(500, "usd") != 500 {
		t.Fatal("unexpected nil-engine FX/scale fallback")
	}
	if nilEng.SectorList() != nil || nilEng.SectorName("tech", "en") != "tech" {
		t.Fatal("unexpected nil-engine sector fallback")
	}
	if nilEng.QueryBusinessSetupDefaults("en", BizArchetypeStandard, "tech").DefaultSeedCapital <= 0 {
		t.Fatal("expected positive fallback seed capital")
	}
	if nilEng.QueryPartnerRelocatePreview("en", 0, "").HasLivingPartner {
		t.Fatal("expected no living partner on nil engine")
	}
	if nilEng.QueryJournalWindowChronicle("en", 0, 6) != nil {
		t.Fatal("expected nil journal chronicle on nil engine")
	}
	if nilEng.RenderCatalogKey("en", "missing.key", nil) != "missing.key" {
		t.Fatal("expected key passthrough on nil engine")
	}

	eng, err := NewPlayableModernEngine(8801, kernel.CadenceQuarterly, LaunchOptions{
		Mode:              LaunchModeCustomBirth,
		CityDefID:         "modern:city:nyc",
		CountryISO3:       "USA",
		StartingAge:       25,
		FamilyWealthClass: FamilyClassMiddleClass,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	client := NewInProcessClient(eng)
	if client.UnderlyingEngine() != eng {
		t.Fatal("UnderlyingEngine mismatch")
	}

	k0 := client.StateCacheKey()
	summary := client.StateSummary()
	if !summary.HasState || !summary.ActorAlive || !summary.IsSandboxMode || summary.ActiveActorID == 0 {
		t.Fatalf("unexpected initial StateSummary: %+v", summary)
	}
	if len(summary.PackOrder) == 0 || summary.PackSimHash == "" {
		t.Fatalf("expected non-empty PackOrder/PackSimHash: %+v", summary)
	}

	client.SetStorytellerPreset("turbulent")
	k1 := client.StateCacheKey()
	if k1.Storyteller != "turbulent" || k1.Epoch <= k0.Epoch {
		t.Fatalf("SetStorytellerPreset did not update cache key: k0=%+v k1=%+v", k0, k1)
	}
	if client.FormatTickDate(summary.Tick, "en") == "" || client.FormatTickDate(summary.Tick, "ru") == "" {
		t.Fatal("expected non-empty formatted dates")
	}
	if client.ConvertCurrencyFX(10_000, kernel.ReserveCurrency, kernel.ReserveCurrency) != 10_000 {
		t.Fatal("expected identity FX conversion")
	}
	if client.ScaleUSD2026ToLocal(10_000, kernel.ReserveCurrency) < 100 {
		t.Fatal("expected scaled local amount >= 100")
	}

	sectors := client.SectorList()
	if len(sectors) == 0 {
		t.Fatal("expected non-empty SectorList")
	}
	if client.SectorName(sectors[0].ID, "en") == "" || client.SectorName(sectors[0].ID, "ru") == "" {
		t.Fatal("expected localized SectorName")
	}
	if client.SectorName("unknown_sector", "en") != "unknown_sector" {
		t.Fatal("expected unknown sector fallback")
	}

	bizDef := client.QueryBusinessSetupDefaults("en", BizArchetypeStandard, sectors[0].ID)
	if bizDef.DefaultSeedCapital <= 0 || bizDef.SnappedSectorID == "" {
		t.Fatalf("unexpected QueryBusinessSetupDefaults: %+v", bizDef)
	}
	ppDef := client.QueryBusinessSetupDefaults("en", BizArchetypePrivatePractice, "")
	if ppDef.SnappedSectorID == "" {
		t.Fatalf("expected non-empty snapped sector for private practice: %+v", ppDef)
	}

	_ = client.StateChronicleSince(0)
	_ = client.QueryJournalWindowChronicle("en", summary.Tick, 6)
	_ = client.QueryPartnerRelocatePreview("en", 0, "modern:city:berlin")
	client.PruneArchivedPersonalChronicle(200)
	if rendered := client.RenderCatalogKey("en", "ui.desk.title", nil); rendered == "" {
		t.Fatal("expected non-empty RenderCatalogKey")
	}

	client.SetDisplayCurrency("eur")
	client.SetMeasurementUnits("imperial")
	if err := client.ResetWorld(9902, kernel.CadenceMonthly); err != nil {
		t.Fatalf("ResetWorld: %v", err)
	}
	if client.DisplayCurrency() != "eur" || client.MeasurementUnits() != "imperial" {
		t.Fatalf("ResetWorld lost display settings: ccy=%s units=%s", client.DisplayCurrency(), client.MeasurementUnits())
	}
	if client.StateSummary().Seed != 9902 || client.StateSummary().Cadence != kernel.CadenceMonthly {
		t.Fatalf("ResetWorld seed/cadence mismatch: %+v", client.StateSummary())
	}

	// Exercise stateless UI enum helpers.
	if len(AllCanonicalReligions()) == 0 || len(AllPropertyClasses()) == 0 || len(CanonicalBusinessArchetypes()) == 0 || len(AllWeddingTiers()) == 0 || len(AllCrewRoles()) == 0 {
		t.Fatal("expected non-empty UI enum helper slices")
	}
	wedTier := AllWeddingTiers()[len(AllWeddingTiers())-1]
	if NormalizeAutopilotPreset("balanced") != AutopilotPresetBalanced {
		t.Fatalf("NormalizeAutopilotPreset mismatch")
	}
	if InferMilestoneMode(MilestoneGuardrails{}) != MilestoneModeOff {
		t.Fatalf("InferMilestoneMode mismatch: %q", InferMilestoneMode(MilestoneGuardrails{}))
	}
	if NormalizePropertyClass(PropClassResidential) != PropClassResidential ||
		!IsCommercialPropertyClass(PropClassRetail) ||
		!IsMultifamilyPropertyClass(PropClassMultifamily) ||
		!IsLandAgriPropertyClass(PropClassLandAgri) ||
		!IsIncomeOnlyPropertyClass(PropClassRetail) {
		t.Fatal("property class helpers mismatch")
	}
	if len(AllCommercialGrades()) == 0 || len(AllMultifamilyGrades()) == 0 || len(AllLandAgriGrades()) == 0 || len(AllResidentialPurchaseTiers()) == 0 {
		t.Fatal("grade/tier slices empty")
	}
	if DefaultSectorForArchetype(BizArchetypeStandard) == "" ||
		!ArchetypeSupportsSector(BizArchetypeStandard, DefaultSectorForArchetype(BizArchetypeStandard)) {
		t.Fatal("archetype sector helpers mismatch")
	}
	if NormalizeBondTenor(120) != 120 ||
		!IsNonDividendAssetClass("crypto") ||
		!IsBloodRelativeKind(kernel.RelParent) {
		t.Fatal("bond/asset/blood helpers mismatch")
	}
	if WeddingCeremonyUSD(wedTier) < 0 ||
		WeddingReliefMultiplier(wedTier, true) <= 0 ||
		WeddingReputationDelta(wedTier) < 0 ||
		WeddingBondDelta(wedTier) < 0 {
		t.Fatalf("wedding helpers mismatch for %q", wedTier)
	}
	if NormalizeTripCompanions(TripCompSolo) != TripCompSolo ||
		NormalizePrisonRoutine(PrisonRoutineYardPT) != PrisonRoutineYardPT {
		t.Fatal("trip/prison helpers mismatch")
	}
	if _, ok := LookupBusinessArchetype(BizArchetypeStandard); !ok {
		t.Fatal("expected BizArchetypeStandard lookup to succeed")
	}
	_ = HeirloomResaleBonusBps(2)
	_ = IsBusinessCompatibleWithCRE("retail", BizArchetypeStandard, PropClassRetail)
}
