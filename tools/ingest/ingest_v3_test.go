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
)

func TestISO2ToISO3CoversAll186CountriesAndV3Parsers(t *testing.T) {
	t.Parallel()
	if err := sim.EnsureEmbeddedModernHydrated(); err != nil {
		t.Fatalf("EnsureEmbeddedModernHydrated: %v", err)
	}

	reverse := make(map[string]string, len(iso2ToISO3Table))
	for k, v := range iso2ToISO3Table {
		if _, exists := reverse[v]; !exists {
			reverse[v] = k
		}
	}
	countries, _, _, _ := storage.DefaultFullEarthDataset()
	if len(countries) != 186 {
		t.Fatalf("expected 186 countries, got %d", len(countries))
	}
	for _, c := range countries {
		iso2, ok := reverse[c.ISO3]
		if !ok || iso2ToISO3(iso2) != c.ISO3 {
			t.Fatalf("country %s (%s) missing from iso2ToISO3Table", c.ISO3, c.NameEN)
		}
	}

	tmp := t.TempDir()
	dbDefault := filepath.Join(tmp, "default_v3.sqlite")
	var buf bytes.Buffer
	if code := run([]string{"--out", dbDefault, "--verify", "--strict-sync"}, &buf); code != 0 {
		t.Fatalf("default --strict-sync build exited %d:\n%s", code, buf.String())
	}

	// Test spatial USGS Haversine catalog, NOAA IBTrACS, ILOSTAT informal, TI CPI & WRI flood.
	usgsCat := filepath.Join(tmp, "usgs_cat.csv")
	_ = os.WriteFile(usgsCat, []byte("latitude,longitude,mag\n35.68,139.65,7.3\n35.72,139.70,6.8\n40.71,-74.01,3.2\n"), 0o600)
	ibtracs := filepath.Join(tmp, "ibtracs.csv")
	_ = os.WriteFile(ibtracs, []byte("LAT,LON,WMO_WIND\n25.76,-80.19,110\n25.80,-80.25,95\n52.52,13.40,20\n"), 0o600)
	informal := filepath.Join(tmp, "informal.csv")
	_ = os.WriteFile(informal, []byte("ref_area,time,obs_value\nID,2024,58.4\n"), 0o600)
	ticpi := filepath.Join(tmp, "ti_cpi.csv")
	_ = os.WriteFile(ticpi, []byte("ISO3,Year,CPI Score\nSGP,2024,84\n"), 0o600)
	wriFlood := filepath.Join(tmp, "wri_flood.csv")
	_ = os.WriteFile(wriFlood, []byte("city_id,year,flood_annual_prob\nmodern:city:lagos,2024,0.125\nBGD,2024,0.11\n"), 0o600)

	dbCustom := filepath.Join(tmp, "custom_v3.sqlite")
	buf.Reset()
	code := run([]string{
		"--out", dbCustom,
		"--usgs-catalog", usgsCat,
		"--noaa-ibtracs", ibtracs,
		"--ilostat-informal", informal,
		"--ti-cpi", ticpi,
		"--wri-flood", wriFlood,
		"--verify",
	}, &buf)
	if code != 0 {
		t.Fatalf("v3 ingest exited %d:\n%s", code, buf.String())
	}

	ctx := context.Background()
	store, err := storage.OpenWorldDataStore(ctx, dbCustom)
	if err != nil {
		t.Fatalf("OpenWorldDataStore custom_v3: %v", err)
	}
	defer func() { _ = store.Close() }()

	idn, err := store.CountryByISO3(ctx, "IDN")
	if err != nil || idn.InformalEmpRate < 0.58 || idn.InformalEmpRate > 0.59 {
		t.Fatalf("expected IDN ILOSTAT informal override ~0.584, got %+v err=%v", idn, err)
	}
	sgp, err := store.CountryByISO3(ctx, "SGP")
	if err != nil || sgp.CorruptionIndex != 84 {
		t.Fatalf("expected SGP TI CPI override 84, got %+v err=%v", sgp, err)
	}
	cities, err := store.ListCitiesByCountry(ctx, "USA")
	if err != nil {
		t.Fatalf("ListCitiesByCountry(USA): %v", err)
	}
	for _, ci := range cities {
		if ci.ID == "world:city:usa_miami" && ci.CycloneAnnualProb <= 0.01 {
			t.Fatalf("expected NOAA IBTrACS Haversine match on Miami, got %+v", ci)
		}
	}
	lagosList, err := store.ListCitiesByCountry(ctx, "NGA")
	if err != nil {
		t.Fatalf("ListCitiesByCountry(NGA): %v", err)
	}
	for _, ci := range lagosList {
		if ci.ID == "modern:city:lagos" && ci.FloodAnnualProb != 0.125 {
			t.Fatalf("expected WRI flood override 0.125 on Lagos, got %+v", ci)
		}
	}

	// Verify parser error branches.
	for name, fn := range map[string]func() error{
		"usgs_cat": func() error { _, err := ParseUSGSEarthquakeCatalog(strings.NewReader("foo,bar\n1,2\n")); return err },
		"ibtracs":  func() error { _, err := ParseNOAAIBTrACSCSV(strings.NewReader("foo,bar\n1,2\n")); return err },
		"unodc":    func() error { _, err := ParseUNODCHomicideCSV(strings.NewReader("foo,bar\n1,2\n")); return err },
		"informal": func() error { _, err := ParseILOSTATInformalCSV(strings.NewReader("foo,bar\n1,2\n")); return err },
		"ticpi":    func() error { _, err := ParseTICPICSV(strings.NewReader("foo,bar\n1,2\n")); return err },
		"wri":      func() error { _, err := ParseWRIFloodCSV(strings.NewReader("foo,bar\n1,2\n")); return err },
	} {
		if err := fn(); err == nil {
			t.Fatalf("expected error on bad header for %s", name)
		}
	}

	// Verify --emit-yaml writes sharded names_*.yaml (<=512 KiB each, never monolithic names.yaml).
	yamlDir := filepath.Join(t.TempDir(), "emitted_pack")
	var yamlOut bytes.Buffer
	if code := run([]string{"--emit-yaml", yamlDir, "--out", ""}, &yamlOut); code != 0 {
		t.Fatalf("--emit-yaml failed (code=%d): %s", code, yamlOut.String())
	}
	if _, err := os.Stat(filepath.Join(yamlDir, "names.yaml")); err == nil {
		t.Fatal("expected monolithic names.yaml NOT to be emitted")
	}
	for _, fn := range []string{
		"world_earth.yaml", "religions.yaml", "tuition_tiers.yaml", "heritage.yaml",
		"names_meta.yaml", "names_anglo_west_eu.yaml", "names_slavic_baltic.yaml",
		"names_east_asia.yaml", "names_south_se_asia.yaml", "names_mena_central_asia.yaml", "names_latam_africa.yaml",
	} {
		st, err := os.Stat(filepath.Join(yamlDir, fn))
		if err != nil || st.Size() < 1000 {
			t.Fatalf("expected emitted %s > 1KB, err=%v", fn, err)
		}
		if strings.HasPrefix(fn, "names_") && st.Size() > maxNamesShardBytes {
			t.Fatalf("emitted %s exceeds 512 KiB (%d bytes)", fn, st.Size())
		}
	}
}
