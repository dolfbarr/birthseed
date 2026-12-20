package storage_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"birthseed/internal/storage"
)

func TestWorldDataStoreWriteReadImmutableAndSearch(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "worlddata", "worlddata.sqlite")

	countries := []storage.WorldCountryRecord{
		{
			ISO3: "DEU", NameEN: "Germany", NameRU: "Германия", Region: "europe",
			CurrencyCode: "EUR", CurrencySymbol: "€", BaseFX: 0.92,
			Population: 84_000_000, AnnualBirths: 690_000, GDPPerCapitaUSD: 54000,
			PotentialGDP: 0.014, InitGDPGrowth: 0.011, InitInflation: 0.024, InitPolicyRate: 0.032,
			InitUnemployment: 0.058, InitStability: 84, LifeExpectancy: 81.4,
			IncomeGini: 0.31, WealthGini: 0.77, IncomeTaxRate: 0.34, CapGainsTaxRate: 0.26,
			InheritanceTaxRate: 0.15, TZOffset: 1, RegimeType: "parliamentary_democracy", Tier: "active",
		},
		{
			ISO3: "SRB", NameEN: "Serbia", NameRU: "Сербия", Region: "europe",
			CurrencyCode: "RSD", CurrencySymbol: "RSD", BaseFX: 108.0,
			Population: 6_600_000, AnnualBirths: 61_000, GDPPerCapitaUSD: 12500,
			PotentialGDP: 0.034, InitGDPGrowth: 0.035, InitInflation: 0.042, InitPolicyRate: 0.057,
			InitUnemployment: 0.088, InitStability: 70, LifeExpectancy: 76.2,
			IncomeGini: 0.34, WealthGini: 0.71, IncomeTaxRate: 0.15, CapGainsTaxRate: 0.15,
			InheritanceTaxRate: 0.02, TZOffset: 1, RegimeType: "parliamentary_republic", Tier: "cohort",
		},
	}
	cities := []storage.WorldCityRecord{
		{
			ID: "modern:city:berlin", CountryISO3: "DEU", NameEN: "Berlin", NameRU: "Берлин",
			Population: 3_750_000, Latitude: 52.52, Longitude: 13.40, TZOffset: 1,
			MedianFormalWage: 410_000, CostOfLivingMult: 1.05, PropertyIndex: 1.15, RentIndex: 1.08,
			MonthlyDepthUSD: 600_000_000, IsCapital: true,
		},
		{
			ID: "world:city:belgrade", CountryISO3: "SRB", NameEN: "Belgrade", NameRU: "Белград",
			Population: 1_380_000, Latitude: 44.81, Longitude: 20.45, TZOffset: 1,
			MedianFormalWage: 14_500_000, CostOfLivingMult: 0.62, PropertyIndex: 0.74, RentIndex: 0.68,
			MonthlyDepthUSD: 140_000_000, IsCapital: true,
		},
	}
	hist := []storage.HistoricalSeriesPoint{
		{CountryISO3: "DEU", Year: 1950, GDPPerCapitaUSD: 6200, LifeExpectancy: 67.5, EnergyCleanShare: 0.04},
		{CountryISO3: "DEU", Year: 2026, GDPPerCapitaUSD: 54000, LifeExpectancy: 81.4, EnergyCleanShare: 0.56},
	}
	attrs := []storage.DataAttribution{
		{SourceID: "worldbank", Name: "World Bank Open Data", License: "CC BY 4.0", URL: "https://api.worldbank.org/v2/", Citation: "World Bank"},
	}

	if err := storage.WriteWorldDataSQLite(ctx, dbPath, countries, cities, hist, attrs); err != nil {
		t.Fatalf("WriteWorldDataSQLite: %v", err)
	}

	store, err := storage.OpenWorldDataStore(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenWorldDataStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	cCnt, cityCnt, err := store.Counts(ctx)
	if err != nil || cCnt != 2 || cityCnt != 2 {
		t.Fatalf("Counts mismatch: c=%d city=%d err=%v", cCnt, cityCnt, err)
	}

	allC, err := store.ListCountries(ctx)
	if err != nil || len(allC) != 2 || allC[0].ISO3 != "DEU" || allC[1].ISO3 != "SRB" {
		t.Fatalf("ListCountries mismatch: %+v err=%v", allC, err)
	}
	srb, err := store.CountryByISO3(ctx, "srb")
	if err != nil || srb.NameRU != "Сербия" {
		t.Fatalf("CountryByISO3(srb): %+v err=%v", srb, err)
	}
	if _, err := store.CountryByISO3(ctx, "ZZZ"); !errors.Is(err, storage.ErrWorldCountryNotFound) {
		t.Fatalf("expected ErrWorldCountryNotFound, got %v", err)
	}

	deuCities, err := store.ListCitiesByCountry(ctx, "DEU")
	if err != nil || len(deuCities) != 1 || !deuCities[0].IsCapital {
		t.Fatalf("ListCitiesByCountry: %+v err=%v", deuCities, err)
	}

	// Cyrillic case-insensitive search finds Белград cleanly.
	ruRes, err := store.SearchCities(ctx, "белгр", 10)
	if err != nil || len(ruRes) != 1 || ruRes[0].ID != "world:city:belgrade" {
		t.Fatalf("SearchCities(белгр): %+v err=%v", ruRes, err)
	}
	emptyRes, err := store.SearchCities(ctx, "", 1)
	if err != nil || len(emptyRes) != 1 || emptyRes[0].ID != "modern:city:berlin" {
		t.Fatalf("SearchCities empty top-1: %+v err=%v", emptyRes, err)
	}

	series, err := store.HistoricalSeries(ctx, "DEU")
	if err != nil || len(series) != 2 || series[1].Year != 2026 {
		t.Fatalf("HistoricalSeries: %+v err=%v", series, err)
	}
	gotAttrs, err := store.Attributions(ctx)
	if err != nil || len(gotAttrs) != 1 || gotAttrs[0].License != "CC BY 4.0" {
		t.Fatalf("Attributions: %+v err=%v", gotAttrs, err)
	}

	// Missing file and empty path error checks.
	if err := storage.WriteWorldDataSQLite(ctx, "", nil, nil, nil, nil); err == nil {
		t.Fatal("expected error for empty dbPath")
	}
	if _, err := storage.OpenWorldDataStore(ctx, filepath.Join(t.TempDir(), "missing.sqlite")); err == nil {
		t.Fatal("expected error opening missing worlddata.sqlite")
	}
}

func TestDefaultFullEarthDatasetRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	countries, cities, hist, attrs := storage.DefaultFullEarthDataset()
	if len(countries) < 10 || len(cities) < 10 || len(hist) < 10 || len(attrs) < 4 {
		t.Fatalf("unexpected dataset sizes: countries=%d cities=%d hist=%d attrs=%d",
			len(countries), len(cities), len(hist), len(attrs))
	}
	if storage.DefaultWorldDataDigest() == "" || len(storage.DefaultAttributions()) != len(attrs) {
		t.Fatal("expected non-empty DefaultWorldDataDigest and DefaultAttributions")
	}
	if got := storage.CanonicalSectorBonusesJSON(map[string]float64{"tech": 1.2, "finance": 1.1}); got != `{"finance":1.1,"tech":1.2}` {
		t.Fatalf("CanonicalSectorBonusesJSON = %q", got)
	}
	if got := storage.CanonicalSectorBonusesJSON(nil); got != "{}" {
		t.Fatalf("CanonicalSectorBonusesJSON(nil) = %q", got)
	}
	for _, c := range countries {
		if c.PrimaryEnrollRate < 0.45 || c.PrimaryEnrollRate > 1.0 ||
			c.SecondaryEnrollRate < 0.20 || c.SecondaryEnrollRate > 1.0 ||
			c.TertiaryEnrollRate < 0.03 || c.TertiaryEnrollRate > 1.0 ||
			c.ChildLabourRate < 0 || c.ChildLabourRate > 0.50 ||
			c.InformalEmpRate < 0.05 || c.InformalEmpRate > 0.95 ||
			c.IllnessRiskMult < 0.50 || c.IllnessRiskMult > 2.50 ||
			c.SeismicHazard != 0.0 ||
			c.HomicideRatePer100K <= 0 ||
			c.CrimeRatePer100K <= 0 {
			t.Fatalf("country %s empirical v3 calibration out of bounds: %+v", c.ISO3, c)
		}
	}

	dbPath := filepath.Join(t.TempDir(), "worlddata.sqlite")
	if err := storage.WriteWorldDataSQLite(ctx, dbPath, countries, cities, hist, attrs); err != nil {
		t.Fatalf("WriteWorldDataSQLite full earth: %v", err)
	}
	store, err := storage.OpenWorldDataStore(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenWorldDataStore full earth: %v", err)
	}
	defer func() { _ = store.Close() }()

	cCnt, cityCnt, err := store.Counts(ctx)
	if err != nil || cCnt != len(countries) || cityCnt != len(cities) {
		t.Fatalf("Counts mismatch: got %d/%d want %d/%d err=%v", cCnt, cityCnt, len(countries), len(cities), err)
	}

	// Verify active core countries and cohort countries are present and searchable in EN & RU.
	for _, iso := range []string{"USA", "DEU", "JPN", "SGP", "TUR", "NGA", "SRB", "BRA", "IND", "CHE"} {
		if _, err := store.CountryByISO3(ctx, iso); err != nil {
			t.Fatalf("missing country %s: %v", iso, err)
		}
	}
	if res, err := store.SearchCities(ctx, "токио", 5); err != nil || len(res) == 0 {
		t.Fatalf("expected Cyrillic search for Токио, got %+v err=%v", res, err)
	}
	if res, err := store.ListCities(ctx, 10); err != nil || len(res) != 10 {
		t.Fatalf("expected top 10 cities, got %d err=%v", len(res), err)
	}
	if res, err := store.SearchCities(ctx, "a", 2); err != nil || len(res) != 2 {
		t.Fatalf("expected SearchCities limit=2, got %d err=%v", len(res), err)
	}
	if res, err := store.SearchCities(ctx, "tokyo", 0); err != nil || len(res) == 0 {
		t.Fatalf("expected SearchCities default limit, got %d err=%v", len(res), err)
	}
	var nilStore *storage.WorldDataStore
	if err := nilStore.Close(); err != nil {
		t.Fatalf("nil Close failed: %v", err)
	}

	// Constraint & corrupted file error paths.
	errPath := filepath.Join(t.TempDir(), "bad.sqlite")
	if err := storage.WriteWorldDataSQLite(ctx, errPath, []storage.WorldCountryRecord{{ISO3: "AAA"}, {ISO3: "AAA"}}, nil, nil, nil); err == nil {
		t.Fatal("expected duplicate country PK error")
	}
	if err := storage.WriteWorldDataSQLite(ctx, errPath, nil, []storage.WorldCityRecord{{ID: "c1", CountryISO3: "NOPE"}}, nil, nil); err == nil {
		t.Fatal("expected FK city error")
	}
	if err := storage.WriteWorldDataSQLite(ctx, errPath, []storage.WorldCountryRecord{{ISO3: "AAA"}}, nil, []storage.HistoricalSeriesPoint{{CountryISO3: "AAA", Year: 2020}, {CountryISO3: "AAA", Year: 2020}}, nil); err == nil {
		t.Fatal("expected duplicate historical PK error")
	}
	if err := storage.WriteWorldDataSQLite(ctx, errPath, nil, nil, nil, []storage.DataAttribution{{SourceID: "s1"}, {SourceID: "s1"}}); err == nil {
		t.Fatal("expected duplicate attribution PK error")
	}
	corruptPath := filepath.Join(t.TempDir(), "corrupt.sqlite")
	_ = os.WriteFile(corruptPath, []byte("not a sqlite database"), 0o600)
	if _, err := storage.OpenWorldDataStore(ctx, corruptPath); err == nil {
		t.Fatal("expected schema error on corrupt file")
	}
}

func TestV081RegionClassifierAndSyntheticCityDetection(t *testing.T) {
	t.Parallel()

	countries, _, _, _ := storage.DefaultFullEarthDataset()
	order := storage.BirthRegionOrder()
	if len(order) != 7 || order[0] != storage.BirthRegionWholeWorld {
		t.Fatalf("unexpected BirthRegionOrder: %v", order)
	}
	if storage.NormalizeBirthRegion("") != storage.BirthRegionWholeWorld ||
		storage.NormalizeBirthRegion("unknown") != storage.BirthRegionWholeWorld ||
		storage.NormalizeBirthRegion("europe") != storage.BirthRegionEurope ||
		storage.NormalizeBirthRegion("asia") != storage.BirthRegionAsia ||
		storage.NormalizeBirthRegion("africa") != storage.BirthRegionAfrica ||
		storage.NormalizeBirthRegion("americas") != storage.BirthRegionAmericas ||
		storage.NormalizeBirthRegion("core_6") != storage.BirthRegionCore6 ||
		storage.NormalizeBirthRegion("MENA") != storage.BirthRegionMENA {
		t.Fatal("NormalizeBirthRegion contract failed")
	}
	counts := make(map[string]int, len(order))
	for _, r := range order {
		for _, c := range countries {
			if storage.MatchesBirthRegion(c.ISO3, c.Region, r) {
				counts[r]++
			}
		}
	}
	if counts[storage.BirthRegionWholeWorld] != len(countries) || counts[storage.BirthRegionCore6] != 6 {
		t.Fatalf("unexpected region counts: %+v", counts)
	}
	for _, r := range order {
		if counts[r] == 0 {
			t.Fatalf("region filter %q matched zero countries", r)
		}
	}
	if !storage.MatchesBirthRegion("EGY", "mena", storage.BirthRegionAfrica) ||
		!storage.MatchesBirthRegion("EGY", "mena", storage.BirthRegionMENA) {
		t.Fatal("EGY must match both africa and mena")
	}
	if !storage.MatchesBirthRegion("USA", "north_america", storage.BirthRegionAmericas) ||
		!storage.MatchesBirthRegion("BRA", "latin_america_oceania", storage.BirthRegionAmericas) ||
		storage.MatchesBirthRegion("AUS", "latin_america_oceania", storage.BirthRegionAmericas) {
		t.Fatal("Americas vs Oceania boundary check failed")
	}
	if !storage.IsSyntheticCityName("Cameroon", "Cameroon West") ||
		!storage.IsSyntheticCityName("Cameroon", "Cameroon Port") ||
		!storage.IsSyntheticCityName("Testland", "Testland Metro 2") {
		t.Fatal("IsSyntheticCityName failed to detect synthetic placeholder")
	}
	if storage.IsSyntheticCityName("Sudan", "Port Sudan") || storage.IsSyntheticCityName("", "Anything") {
		t.Fatal("IsSyntheticCityName false positive on real city or empty country")
	}
}
