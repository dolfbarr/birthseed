package storage_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/storage"
)

func TestWorldDataV3SchemaRefTablesDigestAndLicenseAudit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	countries, cities, hist, attrs := storage.DefaultFullEarthDataset()

	if len(attrs) < 4 {
		t.Fatalf("expected >=4 license-clean attributions, got %d", len(attrs))
	}
	allowedLicenses := map[string]bool{
		"Public Domain": true,
		"CC0":           true,
		"CC BY 3.0 IGO": true,
		"CC BY 4.0":     true,
		"CC BY":         true,
	}
	for _, a := range attrs {
		if !allowedLicenses[a.License] {
			t.Fatalf("attribution %q carries non-allowlisted license %q", a.SourceID, a.License)
		}
		low := strings.ToLower(a.SourceID + " " + a.Name + " " + a.URL + " " + a.Citation)
		for _, bad := range []string{
			"em-dat", "emdat", "swiss", "ilga", "equaldex", "wvs", "pew",
			"williams", "who_gisah", "who_gho", "unesco_uis", "unodc",
			"bis_opendata", "v_dem", "v-dem", "ef_epi", "world_prison", "world_policy",
		} {
			if strings.Contains(low, bad) {
				t.Fatalf("prohibited non-commercial/proprietary source attribution found (%s): %+v", bad, a)
			}
		}
	}

	d1 := storage.DefaultWorldDataDigest()
	if len(d1) != 64 || d1 != storage.DefaultWorldDataDigest() {
		t.Fatalf("DefaultWorldDataDigest not stable SHA-256: %q", d1)
	}

	if got := storage.CanonicalSectorBonusesJSON(map[string]float64{"tech": 0.15, "finance": 0.20}); got != `{"finance":0.2,"tech":0.15}` {
		t.Fatalf("CanonicalSectorBonusesJSON unexpected: %q", got)
	}
	if got := storage.CanonicalSectorBonusesJSON(nil); got != "{}" {
		t.Fatalf("CanonicalSectorBonusesJSON(nil) = %q, want {}", got)
	}

	refs := storage.WorldDataV3RefTables{
		CountryEthnicities: []storage.CountryEthnicityRow{
			{CountryISO3: "DEU", EthnicityID: "german", WeightBPS: 6960, NamingPoolID: "german", HeritageLangID: "german", DeclensionClass: "consonant_foreign"},
			{CountryISO3: "DEU", EthnicityID: "turkish", WeightBPS: 3040, NamingPoolID: "turkish", HeritageLangID: "turkish", DeclensionClass: "consonant_foreign"},
			{CountryISO3: "USA", EthnicityID: "anglo_euro_american", WeightBPS: 10000, NamingPoolID: "anglo", HeritageLangID: "english", DeclensionClass: "consonant_foreign"},
		},
		CityEthnicities: []storage.CityEthnicityRow{
			{CityID: "modern:city:berlin", EthnicityID: "german", WeightBPS: 6100},
			{CityID: "modern:city:berlin", EthnicityID: "turkish", WeightBPS: 3900},
		},
		CountryReligions: []storage.CountryReligionRow{
			{CountryISO3: "DEU", ReligionID: "catholic", WeightBPS: 2500},
			{CountryISO3: "DEU", ReligionID: "unaffiliated", WeightBPS: 7500},
		},
		CountryReligionProfiles: []storage.CountryReligionProfileRow{
			{
				CountryISO3:            "DEU",
				SecularBps:             4500,
				CulturalBps:            3500,
				ObservantBps:           1500,
				DevoutBps:              500,
				InterfaithRateBps:      2800,
				YouthSwitchBps:         1400,
				ChurchTaxBase:          1,
				ChurchTaxRateBps:       900,
				ChurchTaxAltBps:        800,
				ChurchTaxAltCitiesJSON: `["munich"]`,
				TaxedReligionsCSV:      "catholic,protestant",
				ChurchExitFeeUSD:       3300,
				ChurchTaxLocaleKey:     "modern.religion.church_tax.deu",
			},
		},
		HeritageReligionConditionals: []storage.HeritageReligionConditionalRow{
			{CountryISO3: "DEU", EthnicityID: "turkish", ReligionID: "sunni_islam", WeightBPS: 10000},
		},
		CountryLanguages: []storage.CountryLanguageRow{
			{CountryISO3: "DEU", LangID: "german", IsOfficial: true, SpeakerShareBPS: 9400},
		},
		CountryEducationTuition: []storage.CountryEducationTuitionRow{
			{
				CountryISO3: "DEU", EduFamily: "bologna_eu", LocaleProfileKey: "deu", LoanRegime: "deferred_zero",
				BlocsMask: 1, TuitionRegime: "statutory_free", MaxUniTier: "tier_1_global_elite", UniQualityCeiling: 98,
				HasTier4Fallback: false, TopTierIsPublic: true, FacultyDiffPublic: false,
				VocationalMonths: 30, BachelorsMonths: 36, MastersMonths: 24, MedMonths: 72, LawMonths: 60, PhdMonths: 48,
				EntranceSelectivity: 0.72, AdminFeeAnnualUSD: 680, NonBlocLocalUSD: 3000, NonBlocEnglishUSD: 8000,
				BlockedAccountMonths: 12,
			},
		},
		CountryConscription: []storage.CountryConscriptionRow{
			{CountryISO3: "DEU", Tier: 1, Gender: 1, MinAge: 18, MaxAge: 28, MaxDeferAge: 28, CallUpRate: 0, ServiceMonths: 6, AllowsUniDeferment: true, HarshnessMult: 0.8},
		},
		CountryMobility: []storage.CountryMobilityRow{
			{CountryISO3: "DEU", PassportTier: 2, MobilityBlocsCSV: "eu_eea", NaturalizationYears: 5, DualCitizenshipAllowed: true, PostStudyWorkMonths: 18, PostStudySTEMBonusMonths: 0, WHVPartnerGroup: "youth_mobility"},
		},
	}

	bundle := storage.WorldDataBundleV3{
		Countries:    countries,
		Cities:       cities,
		Historical:   hist,
		Attributions: attrs,
		Refs:         refs,
	}
	bundle.SchemaDigest = storage.ComputeWorldDataDigest(bundle)

	dbPath := filepath.Join(t.TempDir(), "worlddata_v3.sqlite")
	if err := storage.WriteWorldDataSQLiteV3(ctx, dbPath, bundle); err != nil {
		t.Fatalf("WriteWorldDataSQLiteV3: %v", err)
	}

	store, err := storage.OpenWorldDataStore(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenWorldDataStore v3: %v", err)
	}
	defer func() { _ = store.Close() }()

	gotDigest, err := store.SchemaDigest(ctx)
	if err != nil || gotDigest != bundle.SchemaDigest {
		t.Fatalf("SchemaDigest = (%q, %v), want %q", gotDigest, err, bundle.SchemaDigest)
	}

	counts, err := store.ReadV3RefCounts(ctx)
	if err != nil {
		t.Fatalf("ReadV3RefCounts: %v", err)
	}
	if counts["country_ethnicities"] != 3 || counts["city_ethnicities"] != 2 || counts["country_religions"] != 2 ||
		counts["country_religion_profiles"] != 1 || counts["heritage_religion_conditionals"] != 1 ||
		counts["country_languages"] != 1 || counts["country_education_tuition"] != 1 ||
		counts["country_conscription"] != 1 || counts["country_mobility"] != 1 {
		t.Fatalf("unexpected v3 ref counts: %+v", counts)
	}

	readRefs, err := store.ReadV3RefTables(ctx)
	if err != nil || len(readRefs.CountryEthnicities) != 3 || !readRefs.CountryLanguages[0].IsOfficial || !readRefs.CountryMobility[0].DualCitizenshipAllowed {
		t.Fatalf("ReadV3RefTables mismatch: %+v err=%v", readRefs, err)
	}

	readCountries, err := store.ListCountries(ctx)
	if err != nil || len(readCountries) != len(countries) {
		t.Fatalf("ListCountries: %d want %d err=%v", len(readCountries), len(countries), err)
	}
	readCities, err := store.ListCities(ctx, 0)
	if err != nil || len(readCities) != len(cities) {
		t.Fatalf("ListCities: %d want %d err=%v", len(readCities), len(cities), err)
	}
	if !storage.HasFullEarthData() {
		t.Fatal("expected HasFullEarthData=true")
	}
	refC, refCi, _, _, byISO, byID := storage.DefaultFullEarthDatasetRef()
	if len(refC) != len(countries) || len(refCi) != len(cities) || byISO["USA"].ISO3 != "USA" || byID["modern:city:nyc"].ID != "modern:city:nyc" {
		t.Fatalf("DefaultFullEarthDatasetRef mismatch: c=%d ci=%d", len(refC), len(refCi))
	}
	readHist, err := store.ListAllHistorical(ctx)
	if err != nil || len(readHist) != len(hist) {
		t.Fatalf("ListAllHistorical: %d vs %d err=%v", len(readHist), len(hist), err)
	}
	readAttrs, err := store.Attributions(ctx)
	if err != nil {
		t.Fatalf("Attributions: %v", err)
	}

	recomputed := storage.ComputeWorldDataDigest(storage.WorldDataBundleV3{
		Countries:    readCountries,
		Cities:       readCities,
		Historical:   readHist,
		Attributions: readAttrs,
		Refs:         readRefs,
	})
	if recomputed != bundle.SchemaDigest {
		t.Fatalf("round-trip digest mismatch: %q vs %q", recomputed, bundle.SchemaDigest)
	}

	// Error & FK constraints checks.
	if err := storage.WriteWorldDataSQLiteV3(ctx, "", bundle); err == nil {
		t.Fatal("expected error for empty dbPath")
	}
	badFK := storage.WorldDataBundleV3{
		Countries: countries[:1],
		Cities:    cities[:1],
		Refs: storage.WorldDataV3RefTables{
			CountryEthnicities: []storage.CountryEthnicityRow{{CountryISO3: "ZZZ", EthnicityID: "x", WeightBPS: 10000}},
		},
	}
	if err := storage.WriteWorldDataSQLiteV3(ctx, filepath.Join(t.TempDir(), "bad_fk.sqlite"), badFK); err == nil {
		t.Fatal("expected FK failure inserting ZZZ into country_ethnicities")
	}
}
