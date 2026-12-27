package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/storage"
)

func TestV450IngestCoreAndV04ParsersComprehensive(t *testing.T) {
	t.Parallel()

	// 1. ParseBISPolicyCSV: valid rows (percent -> decimal, already decimal, ISO2->ISO3, latest TIME_PERIOD wins, malformed rows skipped) + errors.
	bisCSV := `REF_AREA,TIME_PERIOD,OBS_VALUE
US,2024-01,5.25
US,2025-01,4.50
DE,2025-01,0.0325
ZZ,2025-01,5.0
JP,2025-01,notanumber
US
`
	bisRates, err := ParseBISPolicyCSV(strings.NewReader(bisCSV))
	if err != nil {
		t.Fatalf("ParseBISPolicyCSV: %v", err)
	}
	if bisRates["USA"] != 0.045 || bisRates["DEU"] != 0.0325 || len(bisRates) != 2 {
		t.Fatalf("unexpected BIS policy rates: %+v", bisRates)
	}
	if _, err := ParseBISPolicyCSV(strings.NewReader("")); err == nil {
		t.Fatal("expected header error on empty BIS CSV")
	}
	if _, err := ParseBISPolicyCSV(strings.NewReader("REF_AREA,OBS_VALUE\n\"unterminated")); err == nil {
		t.Fatal("expected parse error on broken BIS CSV row")
	}

	// 2. ParseUNESCOUISJSON: valid rows (percent -> [0,1], negative skipped, null/bad ISO skipped, latest year wins) + error.
	uisJSON := `{"records":[
		{"geoUnit":"DEU","year":2022,"value":95.0},
		{"geoUnit":"DEU","year":2024,"value":99.1},
		{"geoUnit":"USA","year":2023,"value":0.88},
		{"geoUnit":"USA","year":2024,"value":-5.0},
		{"geoUnit":"XX","year":2024,"value":50.0},
		{"geoUnit":"JPN","year":2024,"value":null}
	]}`
	uisRates, err := ParseUNESCOUISJSON(strings.NewReader(uisJSON))
	if err != nil {
		t.Fatalf("ParseUNESCOUISJSON: %v", err)
	}
	if uisRates["DEU"] < 0.99 || uisRates["USA"] != 0.88 || len(uisRates) != 2 {
		t.Fatalf("unexpected UNESCO UIS rates: %+v", uisRates)
	}

	// 3. ParseWHOGHOJSON: valid rows + null/invalid skipped + latest TimeDim wins.
	whoJSON := `{"value":[
		{"SpatialDim":"JPN","TimeDim":2021,"NumericValue":84.1},
		{"SpatialDim":"JPN","TimeDim":2023,"NumericValue":84.7},
		{"SpatialDim":"XX","TimeDim":2023,"NumericValue":70.0},
		{"SpatialDim":"DEU","TimeDim":2023,"NumericValue":null}
	]}`
	whoLE, err := ParseWHOGHOJSON(strings.NewReader(whoJSON))
	if err != nil {
		t.Fatalf("ParseWHOGHOJSON: %v", err)
	}
	if whoLE["JPN"] != 84.7 || len(whoLE) != 1 {
		t.Fatalf("unexpected WHO GHO LE: %+v", whoLE)
	}

	// 4. ParseUSGSEarthquakeCSV: country-level M>=5.5 seismic hazard index + malformed/short/below-threshold rows + errors.
	usgsCSV := `iso3,mag
JP,6.5
JP,7.2
US,4.2
ZZ,7.0
DE,bad
JP
`
	usgsHaz, err := ParseUSGSEarthquakeCSV(strings.NewReader(usgsCSV))
	if err != nil {
		t.Fatalf("ParseUSGSEarthquakeCSV: %v", err)
	}
	if usgsHaz["JPN"] <= 0.1 || len(usgsHaz) != 1 {
		t.Fatalf("unexpected USGS country seismic hazard: %+v", usgsHaz)
	}
	if _, err := ParseUSGSEarthquakeCSV(strings.NewReader("")); err == nil {
		t.Fatal("expected error on empty USGS CSV")
	}
	if _, err := ParseUSGSEarthquakeCSV(strings.NewReader("iso3,mag\n\"unterminated")); err == nil {
		t.Fatal("expected error on malformed USGS CSV row")
	}

	// 5. MergeV04Overrides across all 6 override maps + MergeCountryOverrides + clampVal/maxInt64 edges.
	countries := []storage.WorldCountryRecord{
		{ISO3: "DEU", GDPPerCapitaUSD: 50_000, LifeExpectancy: 80},
		{ISO3: "JPN", GDPPerCapitaUSD: 35_000, LifeExpectancy: 84},
	}
	nV04 := MergeV04Overrides(
		countries,
		map[string]float64{"DEU": 0.99},
		map[string]float64{"DEU": 0.96},
		map[string]float64{"DEU": 0.72},
		map[string]float64{"JPN": 84.7},
		map[string]float64{"DEU": 2.0},
		map[string]float64{"JPN": 0.85},
	)
	if nV04 != 2 || countries[0].TertiaryEnrollRate != 0.72 || countries[1].SeismicHazard != 0.85 || countries[0].ChildLabourRate != 0.02 {
		t.Fatalf("unexpected MergeV04Overrides result: n=%d countries=%+v", nV04, countries)
	}
	nCty := MergeCountryOverrides(countries, nil, map[string]float64{"DEU": 95.0}, map[string]float64{"DEU": 0.001}, bisRates)
	if nCty != 1 || countries[0].InitPolicyRate != 0.0325 || countries[0].InitInflation != 0.80 || countries[0].InitUnemployment != 0.01 {
		t.Fatalf("unexpected MergeCountryOverrides clamping: n=%d deu=%+v", nCty, countries[0])
	}
	if clampVal(-5, 0, 10) != 0 || clampVal(25, 0, 10) != 10 || maxInt64(10, 5) != 10 || maxInt64(5, 10) != 10 {
		t.Fatal("clampVal or maxInt64 edge assertion failed")
	}
	if iso2ToISO3("ZZ") != "" || iso2ToISO3("usa") != "USA" {
		t.Fatal("iso2ToISO3 edge assertion failed")
	}

	// 6. ParseGeoNamesCitiesTSV edge rows: comments, short lines, low pop, invalid ISO2, empty asciiname fallback, TZ clamping.
	geoTSV := strings.Join([]string{
		"# comment line",
		"",
		"short\trow",
		"1\tTinyTown\tTinyTown\t\t10.0\t20.0\tP\tPPL\tUS\t\t\t\t\t\t1000",
		"2\tBadISO\tBadISO\t\t10.0\t20.0\tP\tPPL\tZZ\t\t\t\t\t\t500000",
		"3\tWestEdge\t\t\t10.0\t-195.0\tP\tPPLC\tUS\t\t\t\t\t\t600000",
		"4\tEastEdge\tEastEdge\t\t10.0\t225.0\tP\tPPL\tJP\t\t\t\t\t\t800000",
	}, "\n")
	geoCities, err := ParseGeoNamesCitiesTSV(strings.NewReader(geoTSV), 15_000)
	if err != nil {
		t.Fatalf("ParseGeoNamesCitiesTSV: %v", err)
	}
	if len(geoCities) != 2 || geoCities[0].NameEN != "WestEdge" || geoCities[0].TZOffset != -12 || geoCities[1].TZOffset != 14 {
		t.Fatalf("unexpected ParseGeoNamesCitiesTSV output: %+v", geoCities)
	}

	// 7. Error paths on WorldBank, OWID, ILOSTAT, BLS, USGS catalog, NOAA IBTrACS, parseKeyedFloatCSV, commercial filters.
	if _, err := ParseWorldBankJSON(strings.NewReader(`[{"page":1}, "not-an-array"]`)); err == nil {
		t.Fatal("expected unmarshal error on invalid WorldBank rows")
	}
	if _, err := ParseOWIDHistoricalCSV(strings.NewReader("")); err == nil {
		t.Fatal("expected header error on empty OWID CSV")
	}
	if _, err := ParseOWIDHistoricalCSV(strings.NewReader("Code,Year,GDP,Life,Clean\n\"unterminated")); err == nil {
		t.Fatal("expected row error on broken OWID CSV")
	}
	owidPts, err := ParseOWIDHistoricalCSV(strings.NewReader("Code,Year,GDP,Life,Clean\nUS\nXX,2020,1000,70,20\nUSA,1700,1000,70,20\nUSA,2020,65000,78.5,22.0\n"))
	if err != nil || len(owidPts) != 1 || owidPts[0].EnergyCleanShare != 0.22 {
		t.Fatalf("unexpected OWID parsed points: %+v err=%v", owidPts, err)
	}
	if _, err := ParseILOSTATCSV(strings.NewReader("")); err == nil {
		t.Fatal("expected header error on empty ILOSTAT CSV")
	}
	if _, err := ParseILOSTATCSV(strings.NewReader("ref_area,obs_value\n\"unterminated")); err == nil {
		t.Fatal("expected row error on broken ILOSTAT CSV")
	}
	if iloRes, err := ParseILOSTATCSV(strings.NewReader("ref_area,time,obs_value\nUS\nZZ,2024,5\nUS,2024,bad\nUS,2024,3.5\n")); err != nil || iloRes["USA"] != 3.5 {
		t.Fatalf("unexpected ILOSTAT edge parse: %+v err=%v", iloRes, err)
	}
	if _, err := ParseBLSOEWSCsv(strings.NewReader("")); err == nil {
		t.Fatal("expected header error on empty BLS CSV")
	}
	if _, err := ParseBLSOEWSCsv(strings.NewReader("OCC_CODE,A_MEDIAN,A_PCT90\n\"unterminated")); err == nil {
		t.Fatal("expected row error on broken BLS CSV")
	}
	if blsRes, err := ParseBLSOEWSCsv(strings.NewReader("OCC_CODE,A_MEDIAN,A_PCT90\n15-1252\n,50000,90000\n15-1252,100000,160000\n")); err != nil || len(blsRes) != 1 {
		t.Fatalf("unexpected BLS edge parse: %+v err=%v", blsRes, err)
	}
	if _, err := ParseUSGSEarthquakeCatalog(strings.NewReader("")); err == nil {
		t.Fatal("expected header error on empty USGS catalog")
	}
	if _, err := ParseUSGSEarthquakeCatalog(strings.NewReader("latitude,longitude,mag\n\"unterminated")); err == nil {
		t.Fatal("expected row error on broken USGS catalog")
	}
	if evs, err := ParseUSGSEarthquakeCatalog(strings.NewReader("latitude,longitude,mag\n35.0\n35.0,139.0,6.2\n")); err != nil || len(evs) != 1 {
		t.Fatalf("unexpected USGS catalog edge parse: %+v err=%v", evs, err)
	}
	if _, err := ParseNOAAIBTrACSCSV(strings.NewReader("")); err == nil {
		t.Fatal("expected header error on empty NOAA CSV")
	}
	if _, err := ParseWRIFloodCSV(strings.NewReader("")); err == nil {
		t.Fatal("expected header error on empty WRI CSV")
	}
	if _, err := ParseWRIFloodCSV(strings.NewReader("city_id,value\n\"unterminated")); err == nil {
		t.Fatal("expected row error on broken WRI CSV")
	}
	if wri, err := ParseWRIFloodCSV(strings.NewReader("city_id,value\nonlyone\n,0.1\nUSA,notnum\nUSA,0.08\n")); err != nil || wri["USA"] != 0.08 {
		t.Fatalf("unexpected WRI flood edge parse: %+v err=%v", wri, err)
	}
	if _, err := ParseTICPICSV(strings.NewReader("iso3,score\nZZ,50\nDEU,78\n")); err != nil {
		t.Fatalf("ParseTICPICSV: %v", err)
	}

	// Commercial filters remaining branches.
	if err := FilterWorldBankIndicator("NY.GDP.PCAP.CD", "International Monetary Fund stats"); err == nil {
		t.Fatal("expected IMF full-name rejection")
	}
	if err := FilterWHOEndpoint("https://example.org/gho", "WHO"); err == nil {
		t.Fatal("expected non-data.who.int endpoint rejection")
	}
	if err := FilterWHOEndpoint("https://data.who.int/api", "CC BY-NC third-party"); err == nil {
		t.Fatal("expected non-commercial attribution rejection")
	}

	// ApplyCitySeismicCatalog / ApplyCityCycloneCatalog default yearsSpan + zero-hit >=20 reset + MergeV3Overrides UNODC homicide.
	testCities := []storage.WorldCityRecord{
		{ID: "c1", CountryISO3: "USA", Latitude: 25.7, Longitude: -80.2, CycloneAnnualProb: 0.1},
		{ID: "c2", CountryISO3: "CHE", Latitude: 47.3, Longitude: 8.5, CycloneAnnualProb: 0.2},
	}
	if n := ApplyCitySeismicCatalog(testCities, []GeoHazardEvent{{Lat: 25.7, Lon: -80.2, Intensity: 6.0}}, 0); n != 1 {
		t.Fatalf("ApplyCitySeismicCatalog(yearsSpan=0) updated %d, want 1", n)
	}
	twentyCyclones := make([]GeoHazardEvent, 20)
	for i := range twentyCyclones {
		twentyCyclones[i] = GeoHazardEvent{Lat: 25.7, Lon: -80.2, Intensity: 85}
	}
	if n := ApplyCityCycloneCatalog(testCities, twentyCyclones, 0); n != 1 || testCities[1].CycloneAnnualProb != 0.0 {
		t.Fatalf("ApplyCityCycloneCatalog(>=20 events) n=%d c2=%v", n, testCities[1].CycloneAnnualProb)
	}
	testCty := []storage.WorldCountryRecord{{ISO3: "USA"}}
	if n := MergeV3Overrides(testCty, testCities, map[string]float64{"USA": 6.4}, nil, nil, nil, nil, nil); n != 1 || testCty[0].HomicideRatePer100K != 6.4 {
		t.Fatalf("MergeV3Overrides(unodc) n=%d usa=%+v", n, testCty[0])
	}

	// Empirical v220 CSV parser error branches & buildEmpirical helpers.
	if _, err := ParseUNWPPQXCSV(strings.NewReader("\"unterminated")); err == nil {
		t.Fatal("expected error on malformed UN WPP QX CSV")
	}
	qxRow := "iso3,0,1,5,10,15,20,25,30,35,40,45,50,55,60,65,70,75,80,85\n" +
		"XX,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0\n" +
		"DEU,0.003,0.001,0.001,0.001,0.001,0.002,0.002,0.003,0.004,0.006,0.01,0.015,0.02,0.03,0.05,0.08,0.13,0.22,0.45\n"
	if qxMap, err := ParseUNWPPQXCSV(strings.NewReader(qxRow)); err != nil || qxMap["DEU"] == "" {
		t.Fatalf("ParseUNWPPQXCSV: map=%v err=%v", qxMap, err)
	}
	if _, _, err := ParseUNWPPASFRCSV(strings.NewReader("\"unterminated")); err == nil {
		t.Fatal("expected error on malformed UN WPP ASFR CSV")
	}
	asfrRow := "iso3,15_19,20_24,25_29,30_34,35_39,40_44,45_49\n" +
		"XX,0.01,0.05,0.1,0.1,0.05,0.01,0.001\n" +
		"DEU,0.005,0.035,0.09,0.11,0.055,0.012,0.001\n"
	if aMap, tMap, err := ParseUNWPPASFRCSV(strings.NewReader(asfrRow)); err != nil || aMap["DEU"] == "" || tMap["DEU"] <= 0 {
		t.Fatalf("ParseUNWPPASFRCSV: a=%v t=%v err=%v", aMap, tMap, err)
	}
	if qx := buildEmpiricalQXJSON(storage.WorldCountryRecord{ISO3: "ZZ1", LifeExpectancy: 40, CMNNHazardMult: 0, NCDHazardMult: 0, IllnessRiskMult: 1.2, HomicideRatePer100K: 30}); !strings.HasPrefix(qx, "[") {
		t.Fatalf("unexpected low-LE empirical QX JSON: %s", qx)
	}
	if qx := buildEmpiricalQXJSON(storage.WorldCountryRecord{ISO3: "ZZ3", LifeExpectancy: 92, CMNNHazardMult: 0.7, NCDHazardMult: 0.8}); !strings.HasPrefix(qx, "[") {
		t.Fatalf("unexpected high-LE empirical QX JSON: %s", qx)
	}
	if asfr := buildEmpiricalASFRJSON(storage.WorldCountryRecord{ISO3: "ZZ2", TFR: 0, GDPPerCapitaUSD: 2000}); !strings.HasPrefix(asfr, "[") {
		t.Fatalf("unexpected fallback empirical ASFR JSON: %s", asfr)
	}
}

func TestV450IngestWorldMapGeoAndYAMLEmitEdgeCases(t *testing.T) {
	t.Parallel()

	// normalizeNaturalEarthISO3 non-alpha 3-char code + missing.
	if got := normalizeNaturalEarthISO3(map[string]any{"ISO_A3": "12A", "ADM0_A3": "DEU"}); got != "DEU" {
		t.Fatalf("normalizeNaturalEarthISO3 = %q, want DEU", got)
	}
	if got := normalizeNaturalEarthISO3(map[string]any{"ISO_A3": "999"}); got != "" {
		t.Fatalf("normalizeNaturalEarthISO3(digits) = %q, want empty", got)
	}

	// encodeProjectedRing degenerate cases: south of -58.5, fewer than 3 pts, tiny area.
	if st := encodeProjectedRing([][]float64{{0, -70}, {1, -70}, {1, -71}}); st.path != "" {
		t.Fatalf("expected empty ring south of -58.5, got %+v", st)
	}
	if st := encodeProjectedRing([][]float64{{0, 0}, {0.01, 0}, {0, 0.01}}); st.path != "" {
		t.Fatalf("expected empty ring for tiny area, got %+v", st)
	}

	// generateWorldMapGeoJS error paths + non-Birthseed ISO polygon (hasRing && !hasCity) + empty poly.
	tmp := t.TempDir()
	var buf bytes.Buffer
	if err := generateWorldMapGeoJS(filepath.Join(tmp, "missing.geojson"), filepath.Join(tmp, "out.ts"), &buf); err == nil {
		t.Fatal("expected error on missing geojson")
	}
	badGeo := filepath.Join(tmp, "bad.geojson")
	if err := os.WriteFile(badGeo, []byte("{not-json"), 0o600); err != nil {
		t.Fatalf("write bad.geojson: %v", err)
	}
	if err := generateWorldMapGeoJS(badGeo, filepath.Join(tmp, "out.ts"), &buf); err == nil {
		t.Fatal("expected JSON parse error on bad geojson")
	}

	synthGeo := map[string]any{
		"type": "FeatureCollection",
		"features": []any{
			map[string]any{
				"type":       "Feature",
				"properties": map[string]any{"ISO_A3": "XXX"},
				"geometry": map[string]any{
					"type": "Polygon",
					"coordinates": [][][]float64{
						{{0, 10}, {20, 10}, {20, 30}, {0, 30}, {0, 10}},
					},
				},
			},
			map[string]any{
				"type":       "Feature",
				"properties": map[string]any{"ISO_A3": "USA"},
				"geometry": map[string]any{
					"type":        "MultiPolygon",
					"coordinates": [][][][]float64{{}, {{{0, 0}, {0.001, 0}, {0, 0.001}}}},
				},
			},
		},
	}
	rawGeo, _ := json.Marshal(synthGeo)
	geoPath := filepath.Join(tmp, "synth.geojson")
	if err := os.WriteFile(geoPath, rawGeo, 0o600); err != nil {
		t.Fatalf("write synth.geojson: %v", err)
	}
	dirAsFile := filepath.Join(tmp, "dir-out")
	if err := os.MkdirAll(dirAsFile, 0o750); err != nil {
		t.Fatalf("mkdir dir-out: %v", err)
	}
	if err := generateWorldMapGeoJS(geoPath, dirAsFile, &buf); err == nil {
		t.Fatal("expected write error when outJSPath is a directory")
	}
	outJS := filepath.Join(tmp, "world_geo.ts")
	if err := generateWorldMapGeoJS(geoPath, outJS, &buf); err != nil {
		t.Fatalf("generateWorldMapGeoJS(synth): %v", err)
	}
	rawOutJS, err := os.ReadFile(outJS)
	if err != nil || !strings.Contains(string(rawOutJS), `"XXX"`) {
		t.Fatalf("expected non-Birthseed XXX polygon centroid in generated TS: err=%v", err)
	}

	// writeCanonicalYAML & emitShardedNamesYAML edge and error paths.
	blocker := filepath.Join(tmp, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	if err := writeCanonicalYAML(filepath.Join(blocker, "sub", "f.yaml"), "# hdr", map[string]int{"a": 1}); err == nil {
		t.Fatal("expected mkdir error from writeCanonicalYAML")
	}
	if err := writeCanonicalYAML(dirAsFile, "# hdr", map[string]int{"a": 1}); err == nil {
		t.Fatal("expected rename error when target is a directory")
	}
	if err := emitShardedNamesYAML(tmp, nil); err != nil {
		t.Fatalf("emitShardedNamesYAML(nil) should be no-op, got %v", err)
	}
}
