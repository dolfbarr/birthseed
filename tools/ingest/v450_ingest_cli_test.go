package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/sim"
	"birthseed/internal/storage"
	"birthseed/packs"
)

func TestV450IngestCLIFlagsOverridesAndErrorPaths(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	writeF := func(name, body string) string {
		t.Helper()
		p := filepath.Join(tmp, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		return p
	}

	wbGDP := writeF("wb_gdp.json", `[{"page":1},[{"countryiso3code":"DEU","date":"2024","value":54000}]]`)
	wbCPI := writeF("wb_cpi.json", `[{"page":1},[{"countryiso3code":"DEU","date":"2024","value":2.4}]]`)
	wbUnemp := writeF("wb_unemp.json", `[{"page":1},[{"countryiso3code":"DEU","date":"2024","value":3.2}]]`)
	iloChild := writeF("ilo_child.csv", "ref_area,time,obs_value\nDEU,2024,0.5\n")
	blsCSV := writeF("bls.csv", "OCC_CODE,OCC_TITLE,A_PCT10,A_MEDIAN,A_PCT90\n15-1252,Software Developers,80000,130000,210000\n")
	geoTSV := writeF("geo.tsv", "2950159\tBerlin\tBerlin\t\t52.52\t13.405\tP\tPPLC\tDE\t\t\t\t\t\t3700000\n")
	iloInf := writeF("ilo_inf.csv", "ref_area,time,obs_value\nDEU,2024,8.5\n")
	tiCPI := writeF("ti_cpi.csv", "iso3,year,cpi_score\nDEU,2024,78\n")
	wriFlood := writeF("wri.csv", "iso3,year,flood_annual_prob\nDEU,2024,0.02\n")
	usgsCat := writeF("usgs.csv", "latitude,longitude,mag\n35.6,139.7,6.4\n")
	noaaCyc := writeF("noaa.csv", "LAT,LON,WMO_WIND\n25.7,-80.2,90\n")
	noaaTsu := writeF("tsunami.csv", "latitude,longitude,mag\n35.6,139.7,7.5\n")
	unQX := writeF("qx.csv", "iso3,0,1,5,10,15,20,25,30,35,40,45,50,55,60,65,70,75,80,85\nDEU,0.003,0.001,0.001,0.001,0.001,0.002,0.002,0.003,0.004,0.006,0.01,0.015,0.02,0.03,0.05,0.08,0.13,0.22,0.45\n")
	unASFR := writeF("asfr.csv", "iso3,15_19,20_24,25_29,30_34,35_39,40_44,45_49\nDEU,0.005,0.035,0.09,0.11,0.055,0.012,0.001\n")
	owidCSV := writeF("owid.csv", "Code,Year,GDP,Life,Clean\nZZZ,2020,1000,70,10\nDEU,2024,54000,81.5,48.0\nDEU,1991,31000,75.5,5.0\n")

	outDB := filepath.Join(tmp, "full_override.sqlite")
	var buf bytes.Buffer
	code := run([]string{
		"-out", outDB,
		"-wb-gdp", wbGDP,
		"-wb-cpi", wbCPI,
		"-wb-unemp", wbUnemp,
		"-ilostat-child-labour", iloChild,
		"-bls-oews", blsCSV,
		"-geonames-tsv", geoTSV,
		"-ilostat-informal", iloInf,
		"-ti-cpi", tiCPI,
		"-wri-flood", wriFlood,
		"-usgs-catalog", usgsCat,
		"-noaa-ibtracs", noaaCyc,
		"-noaa-tsunami", noaaTsu,
		"-un-wpp-qx", unQX,
		"-un-wpp-asfr", unASFR,
		"-owid-csv", owidCSV,
		"-apply-v220-empirical",
		"-verify=true",
	}, &buf)
	if code != 0 {
		t.Fatalf("full-override run exited %d:\n%s", code, buf.String())
	}
	if !strings.Contains(buf.String(), "worlddata v3 built:") {
		t.Fatalf("expected built summary in output:\n%s", buf.String())
	}

	// Test -world-map-geojson CLI dispatch (error path + success path).
	buf.Reset()
	if c := run([]string{"-world-map-geojson", filepath.Join(tmp, "missing.geojson")}, &buf); c != 1 {
		t.Fatalf("expected exit 1 on missing world-map-geojson, got %d", c)
	}

	// Test -emit-yaml with empty -out (exits 0 after emitting canonical YAML without SQLite write).
	yamlDir := filepath.Join(tmp, "yaml_only")
	buf.Reset()
	if c := run([]string{"-emit-yaml", yamlDir, "-out", ""}, &buf); c != 0 {
		t.Fatalf("emit-yaml with empty -out exited %d:\n%s", c, buf.String())
	}
	if !strings.Contains(buf.String(), "canonical world YAML emitted to") {
		t.Fatalf("expected emit-yaml confirmation:\n%s", buf.String())
	}

	// Error cases for every CLI input flag in run().
	missing := filepath.Join(tmp, "does-not-exist")
	blocker := writeF("blocker", "x")
	badASFR := writeF("bad_asfr.csv", "\"unterminated")
	errOutDB := filepath.Join(tmp, "err_out.sqlite")
	errFlags := [][]string{
		{"-out", errOutDB, "-wb-gdp", missing},
		{"-out", errOutDB, "-wb-cpi", missing},
		{"-out", errOutDB, "-wb-unemp", missing},
		{"-out", errOutDB, "-ilostat-child-labour", missing},
		{"-out", errOutDB, "-bls-oews", missing},
		{"-out", errOutDB, "-geonames-tsv", missing},
		{"-out", errOutDB, "-ilostat-informal", missing},
		{"-out", errOutDB, "-ti-cpi", filepath.Join(tmp, "report.pdf")},
		{"-out", errOutDB, "-ti-cpi", missing + ".csv"},
		{"-out", errOutDB, "-wri-flood", missing},
		{"-out", errOutDB, "-usgs-catalog", missing},
		{"-out", errOutDB, "-noaa-ibtracs", missing},
		{"-out", errOutDB, "-noaa-tsunami", missing},
		{"-out", errOutDB, "-un-wpp-qx", missing},
		{"-out", errOutDB, "-un-wpp-asfr", missing},
		{"-out", errOutDB, "-un-wpp-asfr", badASFR},
		{"-out", errOutDB, "-owid-csv", missing},
		{"-emit-yaml", filepath.Join(blocker, "sub"), "-out", ""},
		{"-out", filepath.Join(blocker, "sub", "db.sqlite")},
	}
	for _, args := range errFlags {
		buf.Reset()
		if c := run(args, &buf); c != 1 {
			t.Errorf("run(%v) = %d, want 1 (out=%s)", args, c, buf.String())
		}
	}

	// verifyWorldDataArtifact failure paths & checkVerifiedCitiesAuthentic guards.
	ctx := context.Background()
	if err := verifyWorldDataArtifact(ctx, filepath.Join(tmp, "missing.sqlite"), "", false); err == nil {
		t.Fatal("expected open error from verifyWorldDataArtifact")
	}
	// Too-few countries / cities DB triggers counts error.
	smallDB := filepath.Join(tmp, "small.sqlite")
	smallBundle := sim.BuildFullWorldDataBundleV3()
	smallBundle.Countries = smallBundle.Countries[:5]
	keptISOs := make(map[string]bool, 5)
	for _, c := range smallBundle.Countries {
		keptISOs[c.ISO3] = true
	}
	var keptCities []storage.WorldCityRecord
	for _, ci := range smallBundle.Cities {
		if keptISOs[ci.CountryISO3] {
			keptCities = append(keptCities, ci)
		}
	}
	var keptHist []storage.HistoricalSeriesPoint
	for _, h := range smallBundle.Historical {
		if keptISOs[h.CountryISO3] {
			keptHist = append(keptHist, h)
		}
	}
	smallBundle.Cities = keptCities
	smallBundle.Historical = keptHist
	smallBundle.Refs = storage.WorldDataV3RefTables{}
	smallBundle.SchemaDigest = storage.ComputeWorldDataDigest(smallBundle)
	if err := storage.WriteWorldDataSQLiteV3(ctx, smallDB, smallBundle); err != nil {
		t.Fatalf("write smallDB: %v", err)
	}
	if err := verifyWorldDataArtifact(ctx, smallDB, "", false); err == nil {
		t.Fatal("expected counts threshold error from verifyWorldDataArtifact")
	}
	// Bad packsDir triggers loadPackBundleForVerify error.
	if err := verifyWorldDataArtifact(ctx, outDB, filepath.Join(tmp, "bad-packs"), true); err == nil {
		t.Fatal("expected load packs error for bad packsDir")
	}

	// checkVerifiedCitiesAuthentic synthetic-name and missing-name guards.
	baseCty := []storage.WorldCountryRecord{{ISO3: "DEU", NameEN: "Germany", NameRU: "Германия"}}
	for _, badCity := range []storage.WorldCityRecord{
		{ID: "world:city:deu_x", CountryISO3: "DEU", NameEN: "", NameRU: "Берлин"},
		{ID: "world:city:deu_12", CountryISO3: "DEU", NameEN: "Berlin", NameRU: "Берлин"},
		{ID: "world:city:deu_port", CountryISO3: "DEU", NameEN: "Germany Port", NameRU: "Берлин"},
		{ID: "world:city:deu_ruport", CountryISO3: "DEU", NameEN: "Hamburg", NameRU: "Германия Порт"},
		{ID: "world:city:deu_rumetro", CountryISO3: "DEU", NameEN: "Munich", NameRU: "Германия Метро 1"},
	} {
		if err := checkVerifiedCitiesAuthentic(baseCty, []storage.WorldCityRecord{badCity}); err == nil {
			t.Errorf("checkVerifiedCitiesAuthentic should reject %+v", badCity)
		}
	}

	// emitShardedNamesYAML error path with unknown culture pool fallback + unwritable dir.
	namesData := &packs.NamesPackData{
		CulturePools: map[string]packs.CulturePoolYAML{
			"unknown_custom_culture": {Order: "western"},
		},
	}
	customNamesDir := filepath.Join(tmp, "names_custom")
	if err := emitShardedNamesYAML(customNamesDir, namesData); err != nil {
		t.Fatalf("emitShardedNamesYAML(unknown culture): %v", err)
	}
	if err := emitShardedNamesYAML(filepath.Join(blocker, "sub"), namesData); err == nil {
		t.Fatal("expected error from emitShardedNamesYAML on unwritable dir")
	}
	// emitCanonicalWorldTablesYAML error on unwritable dir.
	if err := emitCanonicalWorldTablesYAML(filepath.Join(blocker, "sub"), smallBundle); err == nil {
		t.Fatal("expected error from emitCanonicalWorldTablesYAML on unwritable dir")
	}
}
