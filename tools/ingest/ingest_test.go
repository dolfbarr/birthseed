package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/storage"
)

func TestFullEarthDatasetAndOfflineIngestCLI(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "worlddata.sqlite")

	// Write realistic local fixtures for all 4 open-data sources (World Bank JSON, BIS CSV, OWID CSV, GeoNames TSV).
	wbGDP := filepath.Join(tmp, "wb_gdp.json")
	if err := os.WriteFile(wbGDP, []byte(`[{"page":1},[
		{"countryiso3code":"DEU","date":"2024","value":53000},
		{"countryiso3code":"DEU","date":"2025","value":56200},
		{"countryiso3code":"USA","date":"2025","value":85400},
		{"countryiso3code":"WLD","date":"2025","value":null}
	]]`), 0o600); err != nil {
		t.Fatal(err)
	}
	wbCPI := filepath.Join(tmp, "wb_cpi.json")
	if err := os.WriteFile(wbCPI, []byte(`[{"page":1},[
		{"countryiso3code":"TUR","date":"2025","value":29.5},
		{"countryiso3code":"DEU","date":"2025","value":2.1}
	]]`), 0o600); err != nil {
		t.Fatal(err)
	}
	wbUnemp := filepath.Join(tmp, "wb_unemp.json")
	if err := os.WriteFile(wbUnemp, []byte(`[{"page":1},[
		{"countryiso3code":"ESP","date":"2025","value":10.4}
	]]`), 0o600); err != nil {
		t.Fatal(err)
	}
	bisCSV := filepath.Join(tmp, "bis_cbpol.csv")
	if err := os.WriteFile(bisCSV, []byte("REF_AREA,TIME_PERIOD,OBS_VALUE\nUS,2025-11,4.25\nUS,2025-12,4.00\nDE,2025-12,2.85\nJP,2025-12,0.75\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	owidCSV := filepath.Join(tmp, "owid.csv")
	if err := os.WriteFile(owidCSV, []byte("Entity,Code,Year,GDP per capita,Life expectancy,Clean energy\nGermany,DEU,1850,2400,40.5,1.2\nSerbia,SRB,2020,11200,75.4,24.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	geoTSV := filepath.Join(tmp, "cities15000.txt")
	if err := os.WriteFile(geoTSV, []byte(strings.Join([]string{
		"792680\tBelgrade\tBelgrade\tBeograd\t44.80401\t20.46513\tP\tPPLC\tRS\t\t00\t\t\t\t1273651\t117\t120\tEurope/Belgrade\t2025-01-01",
		"2643743\tLondon\tLondon\tLondres\t51.50853\t-0.12574\tP\tPPLC\tGB\t\tENG\t\t\t\t8961989\t25\t25\tEurope/London\t2025-01-01",
	}, "\n")), 0o600); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	// Legacy non-commercial override flags require explicit opt-in.
	if blockedCode := run([]string{"--out", dbPath, "--bis-rates", bisCSV}, &buf); blockedCode != 2 {
		t.Fatalf("expected exit 2 when passing --bis-rates without --non-commercial-research, got %d", blockedCode)
	}
	buf.Reset()
	code := run([]string{
		"--out", dbPath,
		"--non-commercial-research",
		"--wb-gdp", wbGDP,
		"--wb-cpi", wbCPI,
		"--wb-unemp", wbUnemp,
		"--bis-rates", bisCSV,
		"--owid-csv", owidCSV,
		"--geonames-tsv", geoTSV,
	}, &buf)
	if code != 0 {
		t.Fatalf("ingest CLI exited %d:\n%s", code, buf.String())
	}
	if !strings.Contains(buf.String(), "worlddata v3 built:") {
		t.Fatalf("unexpected CLI output: %s", buf.String())
	}

	// Open generated worlddata.sqlite in immutable mode and verify counts, overrides, and bounds.
	ctx := context.Background()
	store, err := storage.OpenWorldDataStore(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenWorldDataStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	cCnt, cityCnt, err := store.Counts(ctx)
	if err != nil || cCnt < 175 || cityCnt < 1050 {
		t.Fatalf("expected >=175 countries & >=1050 cities, got %d / %d err=%v", cCnt, cityCnt, err)
	}

	deu, err := store.CountryByISO3(ctx, "DEU")
	if err != nil || deu.GDPPerCapitaUSD != 56200 || deu.InitPolicyRate < 0.028 || deu.InitPolicyRate > 0.029 {
		t.Fatalf("expected DEU WB+BIS overrides applied, got %+v err=%v", deu, err)
	}
	usa, err := store.CountryByISO3(ctx, "USA")
	if err != nil || usa.GDPPerCapitaUSD != 85400 || usa.InitPolicyRate != 0.04 {
		t.Fatalf("expected USA WB+BIS overrides applied, got %+v err=%v", usa, err)
	}

	// Verify all 180 countries satisfy strict statistical bounds.
	allCountries, err := store.ListCountries(ctx)
	if err != nil {
		t.Fatalf("ListCountries: %v", err)
	}
	for _, c := range allCountries {
		if len(c.ISO3) != 3 || c.AnnualBirths <= 0 || c.BaseFX <= 0 || c.LifeExpectancy < 40 || c.LifeExpectancy > 100 || c.IncomeGini < 0.20 || c.IncomeGini > 0.70 {
			t.Fatalf("country %s violated economic/demographic bounds: %+v", c.ISO3, c)
		}
	}

	// Verify Russian Cyrillic search works on 1,080+ city catalog.
	res, err := store.SearchCities(ctx, "белград", 5)
	if err != nil || len(res) == 0 {
		t.Fatalf("expected Cyrillic search for Белград to succeed, got %+v err=%v", res, err)
	}
	hist, err := store.HistoricalSeries(ctx, "DEU")
	if err != nil || len(hist) < 5 || hist[0].Year != 1850 {
		t.Fatalf("expected merged OWID 1850 row for DEU, got %+v err=%v", hist, err)
	}
	attrs, err := store.Attributions(ctx)
	if err != nil || len(attrs) != 25 {
		t.Fatalf("expected 25 open-data attributions, got %d err=%v", len(attrs), err)
	}

	// Error handling paths.
	if run([]string{"--bad-flag"}, &buf) != 2 {
		t.Fatal("expected exit 2 for bad flag")
	}
	if run([]string{"--out", dbPath, "--wb-gdp", filepath.Join(tmp, "missing.json")}, &buf) != 1 {
		t.Fatal("expected exit 1 for missing wb-gdp file")
	}
}

func TestParserErrorPaths(t *testing.T) {
	t.Parallel()

	if _, err := ParseWorldBankJSON(strings.NewReader(`not json`)); err == nil {
		t.Fatal("expected error for invalid WB JSON")
	}
	if _, err := ParseWorldBankJSON(strings.NewReader(`[{}]`)); err == nil {
		t.Fatal("expected error for truncated WB JSON array")
	}
	if _, err := ParseBISPolicyCSV(strings.NewReader("FOO,BAR\n1,2\n")); err == nil {
		t.Fatal("expected error for missing BIS columns")
	}
	if _, err := ParseOWIDHistoricalCSV(strings.NewReader("Foo,Bar\n1,2\n")); err == nil {
		t.Fatal("expected error for missing OWID columns")
	}
	if _, err := ParseUNESCOUISJSON(strings.NewReader(`bad`)); err == nil {
		t.Fatal("expected error for invalid UNESCO JSON")
	}
	if _, err := ParseWHOGHOJSON(strings.NewReader(`bad`)); err == nil {
		t.Fatal("expected error for invalid WHO GHO JSON")
	}
	if _, err := ParseILOSTATCSV(strings.NewReader("Foo,Bar\n1,2\n")); err == nil {
		t.Fatal("expected error for missing ILOSTAT columns")
	}
	if _, err := ParseBLSOEWSCsv(strings.NewReader("Foo,Bar\n1,2\n")); err == nil {
		t.Fatal("expected error for missing BLS OEWS columns")
	}
	if _, err := ParseUSGSEarthquakeCSV(strings.NewReader("Foo,Bar\n1,2\n")); err == nil {
		t.Fatal("expected error for missing USGS columns")
	}
}

func TestV04OpenDataParsersAndCalibrationOverrides(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "worlddata_v04.sqlite")

	unescoPri := filepath.Join(tmp, "unesco_pri.json")
	_ = os.WriteFile(unescoPri, []byte(`{"records":[{"geoUnit":"NGA","year":2024,"value":69.5},{"geoUnit":"DEU","year":2024,"value":99.3}]}`), 0o600)
	unescoSec := filepath.Join(tmp, "unesco_sec.json")
	_ = os.WriteFile(unescoSec, []byte(`{"records":[{"geoUnit":"NGA","year":2024,"value":47.2}]}`), 0o600)
	unescoTer := filepath.Join(tmp, "unesco_ter.json")
	_ = os.WriteFile(unescoTer, []byte(`{"records":[{"geoUnit":"NGA","year":2024,"value":13.0}]}`), 0o600)
	whoLE := filepath.Join(tmp, "who_le.json")
	_ = os.WriteFile(whoLE, []byte(`{"value":[{"SpatialDim":"JPN","TimeDim":2023,"NumericValue":84.8}]}`), 0o600)
	iloChild := filepath.Join(tmp, "ilo_child.csv")
	_ = os.WriteFile(iloChild, []byte("ref_area,time,obs_value\nNGA,2023,29.5\nTUR,2023,4.2\n"), 0o600)
	usgsCSV := filepath.Join(tmp, "usgs.csv")
	_ = os.WriteFile(usgsCSV, []byte("iso3,mag\nJPN,7.2\nJPN,6.8\nJPN,6.5\nTUR,7.0\n"), 0o600)

	var buf bytes.Buffer
	code := run([]string{
		"--out", dbPath,
		"--non-commercial-research",
		"--unesco-primary", unescoPri,
		"--unesco-secondary", unescoSec,
		"--unesco-tertiary", unescoTer,
		"--who-le", whoLE,
		"--ilostat-child-labour", iloChild,
		"--usgs-quakes", usgsCSV,
	}, &buf)
	if code != 0 {
		t.Fatalf("v0.4 ingest exited %d:\n%s", code, buf.String())
	}

	ctx := context.Background()
	store, err := storage.OpenWorldDataStore(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenWorldDataStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	nga, err := store.CountryByISO3(ctx, "NGA")
	if err != nil || nga.PrimaryEnrollRate < 0.69 || nga.SecondaryEnrollRate < 0.47 || nga.ChildLabourRate < 0.29 || nga.ChildLabourRate > 0.30 {
		t.Fatalf("unexpected NGA v0.4 overrides: %+v err=%v", nga, err)
	}
	jpn, err := store.CountryByISO3(ctx, "JPN")
	tur, errTur := store.CountryByISO3(ctx, "TUR")
	if err != nil || errTur != nil || jpn.LifeExpectancy != 84.8 || jpn.SeismicHazard <= tur.SeismicHazard || jpn.SeismicHazard < 0.40 {
		t.Fatalf("unexpected JPN/TUR v0.4 overrides: jpn=%+v tur=%+v err=%v/%v", jpn, tur, err, errTur)
	}

	blsCSV := "OCC_CODE,OCC_TITLE,A_PCT10,A_MEDIAN,A_PCT90\n15-1252,Software Developers,$79850,$132270,$208620\n41-2031,Retail Salespersons,$25400,$33860,$50120\n"
	bands, err := ParseBLSOEWSCsv(strings.NewReader(blsCSV))
	if err != nil || len(bands) != 2 {
		t.Fatalf("ParseBLSOEWSCsv: %+v err=%v", bands, err)
	}
	if swe := bands["15-1252"]; swe.P90ToMedian < 1.50 || swe.P90ToMedian > 1.65 {
		t.Fatalf("unexpected SWE BLS P90/Median ratio: %+v", swe)
	}
}
