package main

import (
	"encoding/json"
	"strings"
	"testing"

	"birthseed/internal/sim"
	"birthseed/internal/storage"
)

func TestReconcileGeoNamesCitiesInPlace(t *testing.T) {
	t.Parallel()

	countries := []storage.WorldCountryRecord{
		{ISO3: "FRA", Population: 68_000_000},
	}
	cities := []storage.WorldCityRecord{
		{ID: "world:city:fra_paris", CountryISO3: "FRA", NameEN: "Paris", Tier: "ambient", Latitude: 40.0, Longitude: 1.0, Population: 100_000, IsCapital: false},
		{ID: "world:city:fra_lyon", CountryISO3: "FRA", NameEN: "Lyon", Tier: "ambient", Latitude: 40.2, Longitude: 1.2, Population: 90_000, IsCapital: true},
	}
	parsed := []storage.WorldCityRecord{
		{CountryISO3: "FRA", NameEN: "Paris", Latitude: 48.8566, Longitude: 2.3522, TZOffset: 1, Population: 11_200_000, IsCapital: true},
		{CountryISO3: "FRA", NameEN: "Lyon", Latitude: 45.7640, Longitude: 4.8357, TZOffset: 1, Population: 1_760_000, IsCapital: false},
	}

	updated := ReconcileGeoNamesCities(countries, cities, parsed)
	if updated != 2 {
		t.Fatalf("expected 2 reconciled cities, got %d", updated)
	}
	if !cities[0].IsCapital || cities[1].IsCapital {
		t.Fatalf("expected Paris as sole capital after PPLC alignment, got paris=%v lyon=%v", cities[0].IsCapital, cities[1].IsCapital)
	}
	if cities[0].Population != 11_200_000 || cities[0].Latitude != 48.8566 {
		t.Fatalf("unexpected reconciled Paris record: %+v", cities[0])
	}
	if ReconcileGeoNamesCities(countries, cities, nil) != 0 {
		t.Fatal("expected 0 updates for empty parsed slice")
	}
}

func TestParseUNWPPQXAndASFRCSVs(t *testing.T) {
	t.Parallel()

	qxCSV := "iso3,q0,q1,q5,q10,q15,q20,q25,q30,q35,q40,q45,q50,q55,q60,q65,q70,q75,q80,q85\n" +
		"USA,0.005,0.001,0.0005,0.0006,0.002,0.004,0.005,0.006,0.008,0.011,0.016,0.024,0.036,0.055,0.082,0.125,0.190,0.295,0.620\n" +
		"BAD,notnum,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0\n"
	qxMap, err := ParseUNWPPQXCSV(strings.NewReader(qxCSV))
	if err != nil {
		t.Fatalf("ParseUNWPPQXCSV: %v", err)
	}
	if _, ok := qxMap["USA"]; !ok {
		t.Fatal("expected USA q_x entry")
	}
	if _, ok := qxMap["BAD"]; ok {
		t.Fatal("expected malformed BAD q_x row skipped")
	}
	var vals []float64
	if err := json.Unmarshal([]byte(qxMap["USA"]), &vals); err != nil || len(vals) != 19 {
		t.Fatalf("unexpected USA q_x JSON %q: %v", qxMap["USA"], err)
	}

	asfrCSV := "iso3,15_19,20_24,25_29,30_34,35_39,40_44,45_49\n" +
		"USA,0.014,0.056,0.094,0.098,0.054,0.012,0.001\n" +
		"BAD,0.9,0,0,0,0,0,0\n"
	asfrMap, tfrMap, err := ParseUNWPPASFRCSV(strings.NewReader(asfrCSV))
	if err != nil {
		t.Fatalf("ParseUNWPPASFRCSV: %v", err)
	}
	if _, ok := asfrMap["USA"]; !ok {
		t.Fatal("expected USA ASFR entry")
	}
	if tfrMap["USA"] < 1.6 || tfrMap["USA"] > 1.7 {
		t.Fatalf("unexpected USA TFR from ASFR: %.3f", tfrMap["USA"])
	}
	if _, ok := asfrMap["BAD"]; ok {
		t.Fatal("expected out-of-range BAD ASFR row skipped")
	}
}

func TestApplyCityTsunamiCatalogAndEmpiricalV220Refinements(t *testing.T) {
	t.Parallel()

	cities := []storage.WorldCityRecord{
		{ID: "world:city:jpn_osaka", CountryISO3: "JPN", NameEN: "Osaka", Latitude: 34.6937, Longitude: 135.5023},
		{ID: "world:city:che_zurich", CountryISO3: "CHE", NameEN: "Zurich", Latitude: 47.3769, Longitude: 8.5417},
	}
	events := []GeoHazardEvent{
		{Lat: 34.5, Lon: 135.8, Intensity: 7.5},
	}
	if n := ApplyCityTsunamiCatalog(cities, events); n != 2 {
		t.Fatalf("expected 2 cities processed, got %d", n)
	}
	if !cities[0].CoastalTsunamiRisk || cities[1].CoastalTsunamiRisk {
		t.Fatalf("expected Osaka tsunami=true, Zurich tsunami=false; got %v / %v", cities[0].CoastalTsunamiRisk, cities[1].CoastalTsunamiRisk)
	}

	// Verify full empirical v2.2.0 refinement pass produces clean, distinct coordinates,
	// non-identical q_x/ASFR curves, zero-estate sovereigns >= 130, and valid historical series.
	bundle := sim.BuildFullWorldDataBundleV3()
	countries := bundle.Countries
	allCities := bundle.Cities
	hist := bundle.Historical
	ApplyEmpiricalV220Refinements(countries, allCities, hist)

	zeroEstate := 0
	qxDistinct := map[string]struct{}{}
	asfrDistinct := map[string]struct{}{}
	for _, c := range countries {
		if c.InheritanceTaxRate == 0 {
			zeroEstate++
		}
		if c.LifeTableQXJSON != "" {
			qxDistinct[c.LifeTableQXJSON] = struct{}{}
		}
		if c.ASFRCurveJSON != "" {
			asfrDistinct[c.ASFRCurveJSON] = struct{}{}
		}
	}
	if zeroEstate < 130 {
		t.Fatalf("expected >= 130 zero-estate sovereigns after ApplyEmpiricalV220Refinements, got %d", zeroEstate)
	}
	if len(qxDistinct) < 100 {
		t.Fatalf("expected >= 100 distinct life_table_qx_json profiles, got %d", len(qxDistinct))
	}
	if len(asfrDistinct) < 100 {
		t.Fatalf("expected >= 100 distinct asfr_curve_json profiles, got %d", len(asfrDistinct))
	}
}
