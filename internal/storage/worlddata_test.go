package storage_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
	if len(countries) < 175 || len(cities) < 1050 || len(hist) < 200 || len(attrs) != 25 {
		t.Fatalf("unexpected dataset sizes: countries=%d cities=%d hist=%d attrs=%d",
			len(countries), len(cities), len(hist), len(attrs))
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

func TestV081UNWPPBirthCalibrationRegionClassifierAndTop15Cities(t *testing.T) {
	t.Parallel()

	countries, cities, _, _ := storage.DefaultFullEarthDataset()
	if len(countries) != 186 || len(cities) != 1116 {
		t.Fatalf("expected 186 countries / 1116 cities, got %d / %d", len(countries), len(cities))
	}

	byISO := make(map[string]storage.WorldCountryRecord, len(countries))
	for _, c := range countries {
		byISO[c.ISO3] = c
	}

	// Verify UN WPP 2024 calibrated AnnualBirths (including exact core-6 parity).
	wantBirths := map[string]int64{
		"PHL": 1_854_000,
		"YEM": 1_407_000,
		"BGD": 3_408_000,
		"PAK": 6_936_000,
		"COD": 4_635_000,
		"CHN": 8_625_000,
		"ETH": 4_213_000,
		"MEX": 1_989_000,
		"NGA": 7_712_000,
		"TUR": 1_046_000,
		"USA": 3_673_000,
		"JPN": 746_000,
		"DEU": 690_000,
		"SGP": 34_000,
	}
	for iso, want := range wantBirths {
		got := byISO[iso].AnnualBirths
		if got != want {
			t.Fatalf("AnnualBirths[%s] = %d, want %d", iso, got, want)
		}
	}

	// Verify Schema v3 empirical calibration fixes (no flat 0.45 country seismic, no Asian crime overstatement, ILO child labour vs informal, zero-estate sovereigns).
	cityByID := make(map[string]storage.WorldCityRecord, len(cities))
	for _, ci := range cities {
		cityByID[ci.ID] = ci
	}
	if byISO["VNM"].SeismicHazard != 0 || byISO["BRA"].SeismicHazard != 0 || byISO["KOR"].SeismicHazard != 0 {
		t.Fatalf("expected deprecated country SeismicHazard==0 in v3, got VNM=%v BRA=%v KOR=%v",
			byISO["VNM"].SeismicHazard, byISO["BRA"].SeismicHazard, byISO["KOR"].SeismicHazard)
	}
	if cityByID["modern:city:tokyo"].SeismicAnnualProb <= cityByID["modern:city:nyc"].SeismicAnnualProb ||
		cityByID["world:city:usa_san_francisco"].SeismicAnnualProb <= cityByID["modern:city:nyc"].SeismicAnnualProb {
		t.Fatalf("expected Ring-of-Fire city seismic exposure > NYC: tokyo=%v sf=%v nyc=%v",
			cityByID["modern:city:tokyo"].SeismicAnnualProb, cityByID["world:city:usa_san_francisco"].SeismicAnnualProb, cityByID["modern:city:nyc"].SeismicAnnualProb)
	}
	if byISO["IDN"].HomicideRatePer100K > 1.0 || byISO["CHN"].HomicideRatePer100K > 1.0 || byISO["ZAF"].HomicideRatePer100K < 30.0 {
		t.Fatalf("unexpected v3 homicide rates: IDN=%v CHN=%v ZAF=%v",
			byISO["IDN"].HomicideRatePer100K, byISO["CHN"].HomicideRatePer100K, byISO["ZAF"].HomicideRatePer100K)
	}
	if !cityByID["world:city:cyp_nicosia"].IsCapital || cityByID["world:city:cyp_limassol"].IsCapital {
		t.Fatalf("expected CYP capital to be world:city:cyp_nicosia, got nicosia=%v limassol=%v",
			cityByID["world:city:cyp_nicosia"].IsCapital, cityByID["world:city:cyp_limassol"].IsCapital)
	}
	if byISO["IND"].ChildLabourRate > 0.06 || byISO["IND"].InformalEmpRate < 0.70 {
		t.Fatalf("expected IND child labour <=0.06 and informal >=0.70, got child=%v informal=%v",
			byISO["IND"].ChildLabourRate, byISO["IND"].InformalEmpRate)
	}
	if byISO["SGP"].InheritanceTaxRate != 0 || byISO["SWE"].InheritanceTaxRate != 0 || byISO["CAN"].InheritanceTaxRate != 0 || byISO["RUS"].InheritanceTaxRate != 0 {
		t.Fatalf("expected statutory 0%% inheritance tax on SGP/SWE/CAN/RUS, got %v/%v/%v/%v",
			byISO["SGP"].InheritanceTaxRate, byISO["SWE"].InheritanceTaxRate, byISO["CAN"].InheritanceTaxRate, byISO["RUS"].InheritanceTaxRate)
	}

	// Verify deterministic 7-group Launch Screen region classifier across all 186 nations.
	order := storage.BirthRegionOrder()
	if len(order) != 7 || order[0] != storage.BirthRegionWholeWorld {
		t.Fatalf("unexpected BirthRegionOrder: %v", order)
	}
	if storage.NormalizeBirthRegion("") != storage.BirthRegionWholeWorld ||
		storage.NormalizeBirthRegion("unknown") != storage.BirthRegionWholeWorld ||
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
	if counts[storage.BirthRegionWholeWorld] != 186 || counts[storage.BirthRegionCore6] != 6 {
		t.Fatalf("unexpected region counts: %+v", counts)
	}
	for _, r := range order {
		if counts[r] == 0 {
			t.Fatalf("region filter %q matched zero countries", r)
		}
	}
	// Specific boundary checks: North Africa in africa+mena, MEX/PRI in americas, Oceania NOT in americas.
	for _, iso := range []string{"EGY", "MAR", "SDN", "DZA", "TUN", "LBY", "MRT"} {
		c := byISO[iso]
		if !storage.MatchesBirthRegion(c.ISO3, c.Region, storage.BirthRegionAfrica) ||
			!storage.MatchesBirthRegion(c.ISO3, c.Region, storage.BirthRegionMENA) {
			t.Fatalf("North African nation %s must match both africa and mena", iso)
		}
	}
	for _, iso := range []string{"USA", "CAN", "MEX", "PRI", "BRA", "ARG", "COL"} {
		c := byISO[iso]
		if !storage.MatchesBirthRegion(c.ISO3, c.Region, storage.BirthRegionAmericas) {
			t.Fatalf("Americas nation %s must match americas", iso)
		}
	}
	for _, iso := range []string{"AUS", "NZL", "PNG", "FJI", "SLB", "VUT", "WSM", "TON"} {
		c := byISO[iso]
		if storage.MatchesBirthRegion(c.ISO3, c.Region, storage.BirthRegionAmericas) {
			t.Fatalf("Oceania nation %s must NOT match americas", iso)
		}
	}

	// Verify top 15 extCountry nations have 6 authentic bilingual cities (zero synthetic placeholders).
	citiesByISO := make(map[string][]storage.WorldCityRecord, 186)
	for _, ci := range cities {
		citiesByISO[ci.CountryISO3] = append(citiesByISO[ci.CountryISO3], ci)
	}
	top15Ext := []string{"PAK", "BGD", "COD", "TZA", "UGA", "SDN", "AFG", "AGO", "YEM", "MOZ", "RUS", "IRQ", "IRN", "NER", "MLI"}
	for _, iso := range top15Ext {
		c := byISO[iso]
		list := citiesByISO[iso]
		if len(list) != 6 {
			t.Fatalf("top-15 ext nation %s expected 6 cities, got %d", iso, len(list))
		}
		for _, ci := range list {
			if storage.IsSyntheticCityName(c.NameEN, ci.NameEN) {
				t.Fatalf("top-15 ext nation %s still has synthetic city %q", iso, ci.NameEN)
			}
			if ci.NameEN == "" || ci.NameRU == "" {
				t.Fatalf("top-15 ext nation %s city %q missing bilingual names", iso, ci.ID)
			}
		}
	}
	// Verify synthetic detection catches directional placeholders and spares real cities like Port Sudan.
	if !storage.IsSyntheticCityName("Cameroon", "Cameroon West") ||
		!storage.IsSyntheticCityName("Cameroon", "Cameroon Port") ||
		!storage.IsSyntheticCityName("Testland", "Testland Metro 2") {
		t.Fatal("IsSyntheticCityName failed to detect synthetic placeholder")
	}
	if storage.IsSyntheticCityName("Sudan", "Port Sudan") || storage.IsSyntheticCityName("", "Anything") {
		t.Fatal("IsSyntheticCityName false positive on real city or empty country")
	}
}

func TestNoSyntheticCityNames(t *testing.T) {
	t.Parallel()

	countries, cities, _, _ := storage.DefaultFullEarthDataset()
	if len(countries) != 186 || len(cities) != 1116 {
		t.Fatalf("unexpected dataset cardinality: countries=%d cities=%d (want 186/1116)", len(countries), len(cities))
	}

	byISO := make(map[string]storage.WorldCountryRecord, len(countries))
	for _, c := range countries {
		byISO[c.ISO3] = c
	}

	seenID := make(map[string]bool, len(cities))
	byCountry := make(map[string][]storage.WorldCityRecord, len(countries))
	for _, ci := range cities {
		if seenID[ci.ID] {
			t.Fatalf("duplicate city ID %q", ci.ID)
		}
		seenID[ci.ID] = true
		byCountry[ci.CountryISO3] = append(byCountry[ci.CountryISO3], ci)
	}

	for _, c := range countries {
		list := byCountry[c.ISO3]
		if len(list) != 6 {
			t.Fatalf("country %s expected 6 cities, got %d", c.ISO3, len(list))
		}
		capitals := 0
		namesEN := make(map[string]bool, 6)
		namesRU := make(map[string]bool, 6)
		coords := make(map[string]bool, 6)
		prefix := "world:city:" + strings.ToLower(c.ISO3) + "_"
		for _, ci := range list {
			if ci.IsCapital {
				capitals++
			}
			if strings.TrimSpace(ci.NameEN) == "" || strings.TrimSpace(ci.NameRU) == "" {
				t.Fatalf("country %s city %q has empty bilingual names", c.ISO3, ci.ID)
			}
			if namesEN[ci.NameEN] || namesRU[ci.NameRU] {
				t.Fatalf("country %s duplicate city name en=%q ru=%q", c.ISO3, ci.NameEN, ci.NameRU)
			}
			namesEN[ci.NameEN] = true
			namesRU[ci.NameRU] = true

			if storage.IsSyntheticCityName(c.NameEN, ci.NameEN) {
				t.Fatalf("country %s has synthetic EN city %q (%s)", c.ISO3, ci.NameEN, ci.ID)
			}
			for _, ruSuf := range []string{" Порт", " Север", " Юг", " Запад", " Восток"} {
				if ci.NameRU == c.NameRU+ruSuf {
					t.Fatalf("country %s has synthetic RU city %q (%s)", c.ISO3, ci.NameRU, ci.ID)
				}
			}
			if strings.HasPrefix(ci.NameRU, c.NameRU+" Метро ") {
				t.Fatalf("country %s has synthetic RU Metro city %q (%s)", c.ISO3, ci.NameRU, ci.ID)
			}
			if rest, ok := strings.CutPrefix(ci.ID, prefix); ok && rest != "" {
				allDigits := true
				for i := 0; i < len(rest); i++ {
					if rest[i] < '0' || rest[i] > '9' {
						allDigits = false
						break
					}
				}
				if allDigits {
					t.Fatalf("country %s city %q uses synthetic numeric slug ID %q", c.ISO3, ci.NameEN, ci.ID)
				}
			}
			if ci.Latitude < -60 || ci.Latitude > 75 || ci.Longitude < -180 || ci.Longitude > 180 {
				t.Fatalf("city %s (%s) coords out of WGS84 habitable range: (%v, %v)", ci.ID, ci.NameEN, ci.Latitude, ci.Longitude)
			}
			if ci.Latitude == 0 && ci.Longitude == 0 {
				t.Fatalf("city %s (%s) has zero (0,0) coords", ci.ID, ci.NameEN)
			}
			coordKey := fmt.Sprintf("%.3f,%.3f", ci.Latitude, ci.Longitude)
			if coords[coordKey] {
				t.Errorf("country %s duplicate city coordinates %s at city %q", c.ISO3, coordKey, ci.NameEN)
			}
			coords[coordKey] = true
		}
		if capitals != 1 {
			t.Fatalf("country %s expected 1 capital, got %d", c.ISO3, capitals)
		}
	}
}
