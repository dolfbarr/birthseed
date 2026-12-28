package main

import (
	"bytes"
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/sim"
	"birthseed/internal/storage"
)

func TestV500Trap1EmpiricalV220DoesNotClobberExplicitOverrides(t *testing.T) {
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

	wantQX := `[0.0021,0.0004,0.0003,0.0003,0.0009,0.0014,0.0017,0.0022,0.0031,0.0046,0.0072,0.0115,0.0185,0.029,0.046,0.075,0.125,0.21,0.42]`
	unQX := writeF("qx.csv", "iso3,0,1,5,10,15,20,25,30,35,40,45,50,55,60,65,70,75,80,85\nDEU,0.0021,0.0004,0.0003,0.0003,0.0009,0.0014,0.0017,0.0022,0.0031,0.0046,0.0072,0.0115,0.0185,0.029,0.046,0.075,0.125,0.21,0.42\n")
	wantASFR := `[0.004,0.031,0.088,0.112,0.059,0.013,0.001]`
	unASFR := writeF("asfr.csv", "iso3,15_19,20_24,25_29,30_34,35_39,40_44,45_49\nDEU,0.004,0.031,0.088,0.112,0.059,0.013,0.001\n")
	ggdcCSV := writeF("maddison.csv", "Code,Year,GDP,Life,Clean\nDEU,1950,9876,68.4,4.0\n")
	wbGDP := writeF("wb_gdp.json", `[{"page":1},[{"indicator":{"id":"NY.GDP.PCAP.CD"},"sourceOrganization":"World Bank","countryiso3code":"DEU","date":"2025","value":57321}]]`)

	outDB := filepath.Join(tmp, "trap1.sqlite")
	var buf bytes.Buffer
	code := run([]string{
		"--out", outDB,
		"--apply-v220-empirical",
		"--un-wpp-qx", unQX,
		"--un-wpp-asfr", unASFR,
		"--ggdc-maddison-csv", ggdcCSV,
		"--wb-gdp", wbGDP,
		"--verify",
	}, &buf)
	if code != 0 {
		t.Fatalf("ingest CLI failed (code=%d):\n%s", code, buf.String())
	}

	ctx := context.Background()
	store, err := storage.OpenWorldDataStore(ctx, outDB)
	if err != nil {
		t.Fatalf("OpenWorldDataStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	deu, err := store.CountryByISO3(ctx, "DEU")
	if err != nil {
		t.Fatalf("CountryByISO3(DEU): %v", err)
	}
	if deu.LifeTableQXJSON != wantQX {
		t.Fatalf("Trap 1 regression: --un-wpp-qx was clobbered by --apply-v220-empirical: got %s, want %s", deu.LifeTableQXJSON, wantQX)
	}
	if deu.ASFRCurveJSON != wantASFR {
		t.Fatalf("Trap 1 regression: --un-wpp-asfr was clobbered by --apply-v220-empirical: got %s, want %s", deu.ASFRCurveJSON, wantASFR)
	}
	if deu.GDPPerCapitaUSD != 57321 {
		t.Fatalf("expected DEU GDPPerCapitaUSD=57321, got %v", deu.GDPPerCapitaUSD)
	}
	hist, err := store.HistoricalSeries(ctx, "DEU")
	if err != nil {
		t.Fatalf("HistoricalSeries(DEU): %v", err)
	}
	found1950 := false
	for _, h := range hist {
		if h.Year == 1950 {
			found1950 = true
			if h.GDPPerCapitaUSD != 9876 || h.LifeExpectancy != 68.4 {
				t.Fatalf("Trap 1 regression: --ggdc-maddison-csv 1950 row clobbered: %+v", h)
			}
		}
	}
	if !found1950 {
		t.Fatal("expected DEU 1950 historical row from --ggdc-maddison-csv")
	}
}

func TestV500Trap2AlwaysOnCommercialPolicyAndShardLimits(t *testing.T) {
	t.Parallel()

	bundle := sim.BuildFullWorldDataBundleV3()
	if err := verifyWorldDataCommercialPolicy(bundle.Countries, bundle.Cities, bundle.Attributions, ""); err != nil {
		t.Fatalf("baseline bundle must pass commercial policy: %v", err)
	}

	// Too few attributions rejected.
	if err := verifyWorldDataCommercialPolicy(bundle.Countries, bundle.Cities, bundle.Attributions[:3], ""); err == nil {
		t.Fatal("expected error for < 15 attributions")
	}

	// Unapproved commercial license rejected.
	badLic := append([]storage.DataAttribution(nil), bundle.Attributions...)
	badLic[0].License = "CC BY-NC 4.0"
	if err := verifyWorldDataCommercialPolicy(bundle.Countries, bundle.Cities, badLic, ""); err == nil {
		t.Fatal("expected unapproved CC BY-NC 4.0 license rejected")
	}

	// Banned RED tokens (substring & whole-word) rejected.
	for _, tok := range []string{"V-Dem Institute", "UNODC homicide", "IMF WEO", "ACLED conflict", "IPU Parline"} {
		badTok := append([]storage.DataAttribution(nil), bundle.Attributions...)
		badTok[0].Citation = "Derived from " + tok
		if err := verifyWorldDataCommercialPolicy(bundle.Countries, bundle.Cities, badTok, ""); err == nil {
			t.Errorf("expected banned RED token %q rejected", tok)
		}
	}

	// Non-finite and out-of-bounds country checks (both lower and upper bounds).
	countryCases := []struct {
		name string
		mod  func(*storage.WorldCountryRecord)
	}{
		{"nan_gdp", func(c *storage.WorldCountryRecord) { c.GDPPerCapitaUSD = math.NaN() }},
		{"inf_le", func(c *storage.WorldCountryRecord) { c.LifeExpectancy = math.Inf(1) }},
		{"deprecated_seismic", func(c *storage.WorldCountryRecord) { c.SeismicHazard = 0.25 }},
		{"zero_gdp", func(c *storage.WorldCountryRecord) { c.GDPPerCapitaUSD = 0 }},
		{"low_le", func(c *storage.WorldCountryRecord) { c.LifeExpectancy = 39.9 }},
		{"high_le", func(c *storage.WorldCountryRecord) { c.LifeExpectancy = 100.1 }},
		{"low_gini", func(c *storage.WorldCountryRecord) { c.IncomeGini = 0.14 }},
		{"high_gini", func(c *storage.WorldCountryRecord) { c.IncomeGini = 0.76 }},
		{"low_informal", func(c *storage.WorldCountryRecord) { c.InformalEmpRate = 0.01 }},
		{"high_informal", func(c *storage.WorldCountryRecord) { c.InformalEmpRate = 0.99 }},
		{"zero_homicide", func(c *storage.WorldCountryRecord) { c.HomicideRatePer100K = 0 }},
		{"high_homicide", func(c *storage.WorldCountryRecord) { c.HomicideRatePer100K = 80.1 }},
		{"low_cpi", func(c *storage.WorldCountryRecord) { c.CorruptionIndex = -0.1 }},
		{"high_cpi", func(c *storage.WorldCountryRecord) { c.CorruptionIndex = 100.1 }},
	}
	for _, tc := range countryCases {
		cs := append([]storage.WorldCountryRecord(nil), bundle.Countries...)
		tc.mod(&cs[0])
		if err := verifyWorldDataCommercialPolicy(cs, bundle.Cities, bundle.Attributions, ""); err == nil {
			t.Errorf("expected country policy failure for %s", tc.name)
		}
	}

	// Exact boundary acceptance for countries and cities.
	exactC := append([]storage.WorldCountryRecord(nil), bundle.Countries...)
	exactC[0].LifeExpectancy = 40
	exactC[0].IncomeGini = 0.15
	exactC[0].InformalEmpRate = 0.02
	exactC[0].HomicideRatePer100K = 80
	exactC[0].CorruptionIndex = 0
	exactC[1].LifeExpectancy = 100
	exactC[1].IncomeGini = 0.75
	exactC[1].InformalEmpRate = 0.98
	exactC[1].CorruptionIndex = 100
	exactCi := append([]storage.WorldCityRecord(nil), bundle.Cities...)
	exactCi[0].Latitude = -90
	exactCi[0].Longitude = -180
	exactCi[0].FloodAnnualProb = 0
	exactCi[0].BuildingCodeResilience = 0.25
	exactCi[1].Latitude = 90
	exactCi[1].Longitude = 180
	exactCi[1].FloodAnnualProb = 1
	exactCi[1].BuildingCodeResilience = 0.95
	if err := verifyWorldDataCommercialPolicy(exactC, exactCi, bundle.Attributions, ""); err != nil {
		t.Fatalf("exact inclusive bounds must pass: %v", err)
	}

	// Non-finite and out-of-bounds city checks.
	cityCases := []struct {
		name string
		mod  func(*storage.WorldCityRecord)
	}{
		{"nan_lat", func(ci *storage.WorldCityRecord) { ci.Latitude = math.NaN() }},
		{"low_lat", func(ci *storage.WorldCityRecord) { ci.Latitude = -90.1 }},
		{"high_lat", func(ci *storage.WorldCityRecord) { ci.Latitude = 90.1 }},
		{"low_lon", func(ci *storage.WorldCityRecord) { ci.Longitude = -180.1 }},
		{"high_lon", func(ci *storage.WorldCityRecord) { ci.Longitude = 180.1 }},
		{"bad_col", func(ci *storage.WorldCityRecord) { ci.CostOfLivingMult = 0 }},
		{"neg_flood", func(ci *storage.WorldCityRecord) { ci.FloodAnnualProb = -0.01 }},
		{"high_flood", func(ci *storage.WorldCityRecord) { ci.FloodAnnualProb = 1.01 }},
		{"low_resilience", func(ci *storage.WorldCityRecord) { ci.BuildingCodeResilience = 0.24 }},
		{"high_resilience", func(ci *storage.WorldCityRecord) { ci.BuildingCodeResilience = 0.96 }},
	}
	for _, tc := range cityCases {
		cis := append([]storage.WorldCityRecord(nil), bundle.Cities...)
		tc.mod(&cis[0])
		if err := verifyWorldDataCommercialPolicy(bundle.Countries, cis, bundle.Attributions, ""); err == nil {
			t.Errorf("expected city policy failure for %s", tc.name)
		}
	}

	// Emitted YAML shard > 512 KiB rejected; grandfathered world_earth.yaml <= 1536 KiB accepted.
	shardDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(shardDir, "world_v4_big.yaml"), bytes.Repeat([]byte("a"), maxEmittedYAMLShardBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verifyWorldDataCommercialPolicy(bundle.Countries, bundle.Cities, bundle.Attributions, shardDir); err == nil {
		t.Fatal("expected emitted YAML shard > 512 KiB rejected")
	}
	if err := os.Remove(filepath.Join(shardDir, "world_v4_big.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shardDir, "world_v4_ok.yaml"), bytes.Repeat([]byte("a"), 1024), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shardDir, "world_earth.yaml"), bytes.Repeat([]byte("b"), maxEmittedYAMLShardBytes+1024), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verifyWorldDataCommercialPolicy(bundle.Countries, bundle.Cities, bundle.Attributions, shardDir); err != nil {
		t.Fatalf("expected valid shard + grandfathered world_earth.yaml accepted: %v", err)
	}
}

func TestV500Trap3WorldBankJSONCommercialFilter(t *testing.T) {
	t.Parallel()

	// 1. UNODC indicator ID rejected even if value is present or null.
	unodcJSON := `[{"page":1},[{"indicator":{"id":"VC.IHR.PSRC.P5","value":"Intentional homicides"},"countryiso3code":"USA","date":"2024","value":5.7}]]`
	if _, err := ParseWorldBankJSON(strings.NewReader(unodcJSON)); err == nil {
		t.Fatal("expected UNODC VC.IHR.PSRC.P5 rejected by ParseWorldBankJSON")
	}

	// 2. IMF sourceOrganization on row rejected.
	imfRowJSON := `[{"page":1},[{"indicator":{"id":"FP.CPI.TOTL.ZG"},"sourceOrganization":"International Monetary Fund, IFS","countryiso3code":"DEU","date":"2024","value":2.2}]]`
	if _, err := ParseWorldBankJSON(strings.NewReader(imfRowJSON)); err == nil {
		t.Fatal("expected IMF row sourceOrganization rejected by ParseWorldBankJSON")
	}

	// 3. IMF sourceOrganization in metadata header rejected.
	imfMetaJSON := `[{"page":1,"sourceOrganization":"IMF WEO"},[{"countryiso3code":"DEU","date":"2024","value":2.2}]]`
	if _, err := ParseWorldBankJSON(strings.NewReader(imfMetaJSON)); err == nil {
		t.Fatal("expected IMF metadata sourceOrganization rejected by ParseWorldBankJSON")
	}

	// 4. Clean World Bank indicator with metadata accepted.
	cleanJSON := `[{"page":1,"source":"World Bank national accounts"},[{"indicator":{"id":"NY.GDP.PCAP.CD"},"sourceOrganization":"World Bank","countryiso3code":"DEU","date":"2025","value":56200}]]`
	got, err := ParseWorldBankJSON(strings.NewReader(cleanJSON))
	if err != nil || got["DEU"] != 56200 {
		t.Fatalf("expected clean WB payload accepted, got %+v err=%v", got, err)
	}

	// 5. Legacy fixture omitting indicator & sourceOrganization remains backward-compatible.
	legacyJSON := `[{"page":1},[{"countryiso3code":"USA","date":"2025","value":85000}]]`
	gotLegacy, err := ParseWorldBankJSON(strings.NewReader(legacyJSON))
	if err != nil || gotLegacy["USA"] != 85000 {
		t.Fatalf("expected legacy WB payload accepted, got %+v err=%v", gotLegacy, err)
	}
}

func TestV500Trap4BLSOEWSPersistedInSchemaV4AndVerified(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	blsCSV := filepath.Join(tmp, "bls_oews.csv")
	body := strings.Join([]string{
		"OCC_CODE,OCC_TITLE,A_PCT10,A_MEDIAN,A_PCT90",
		"15-1252,Software Developers,$79850,$132270,$208620",
		"29-1141,Registered Nurses,$63720,$86070,$132680",
		"41-2031,Retail Salespersons,$25400,$33860,$50120",
		"23-1011,Lawyers,$74000,$145760,$239200",
		"13-2011,Accountants,$52000,$79880,$137280",
		"47-2111,Electricians,$40000,$61590,$104180",
		"33-3051,Police Officers,$46000,$74910,$116000",
		"99-0000,Misc,$30000,$45000,$75000",
	}, "\n") + "\n"
	if err := os.WriteFile(blsCSV, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	outDB := filepath.Join(tmp, "worlddata_v4_bls.sqlite")
	var buf bytes.Buffer
	code := run([]string{
		"--out", outDB,
		"--bls-oews", blsCSV,
		"--verify",
	}, &buf)
	if code != 0 {
		t.Fatalf("BLS OEWS v4 ingest exited %d:\n%s", code, buf.String())
	}
	if !strings.Contains(buf.String(), "schema_v4=true") || !strings.Contains(buf.String(), "v4_occ_wages=8") {
		t.Fatalf("expected schema_v4=true and v4_occ_wages=8 in output:\n%s", buf.String())
	}

	ctx := context.Background()
	store, err := storage.OpenWorldDataStore(ctx, outDB)
	if err != nil {
		t.Fatalf("OpenWorldDataStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	if !store.HasSchemaV4Tables(ctx) {
		t.Fatal("expected Schema v4 tables present when --bls-oews supplied")
	}
	rows, err := store.OccupationWages(ctx, "USA")
	if err != nil || len(rows) != 8 {
		t.Fatalf("OccupationWages(USA) = (%d rows, %v), want 8", len(rows), err)
	}
	byTier := make(map[string]storage.CountryOccupationWageRow, len(rows))
	for _, r := range rows {
		byTier[r.SkillTier] = r
		if r.P10WageMult <= 0 || r.P50WageMult < r.P10WageMult || r.P90WageMult < r.P50WageMult {
			t.Fatalf("invalid wage mult ordering for %+v", r)
		}
	}
	swe := byTier["15-1252"]
	retail := byTier["41-2031"]
	if swe.SectorID != "tech" || retail.SectorID != "consumer" || swe.P50WageMult <= retail.P50WageMult {
		t.Fatalf("unexpected BLS occupation mapping/hierarchy: swe=%+v retail=%+v", swe, retail)
	}
	if byTier["29-1141"].SectorID != "healthcare" || byTier["23-1011"].SectorID != "legal" ||
		byTier["13-2011"].SectorID != "finance" || byTier["47-2111"].SectorID != "energy" ||
		byTier["33-3051"].SectorID != "defense" || byTier["99-0000"].SectorID != "general" {
		t.Fatalf("unexpected SOC sector mapping: %+v", byTier)
	}

	// Explicit --schema-v4 flag with no BLS also writes valid Schema v4 DB with empty v4 tables.
	v4EmptyDB := filepath.Join(tmp, "worlddata_v4_flag.sqlite")
	buf.Reset()
	if c := run([]string{"--out", v4EmptyDB, "--schema-v4", "--verify"}, &buf); c != 0 {
		t.Fatalf("--schema-v4 exited %d:\n%s", c, buf.String())
	}
	store2, err := storage.OpenWorldDataStore(ctx, v4EmptyDB)
	if err != nil {
		t.Fatalf("OpenWorldDataStore(v4 flag): %v", err)
	}
	defer func() { _ = store2.Close() }()
	if !store2.HasSchemaV4Tables(ctx) {
		t.Fatal("expected HasSchemaV4Tables=true with --schema-v4")
	}
	if d, err := store2.SchemaV4Digest(ctx); err != nil || len(d) != 64 {
		t.Fatalf("SchemaV4Digest = (%q, %v), want 64-char hex", d, err)
	}
	// Missing --ggdc-maddison-csv returns exit 1.
	buf.Reset()
	if c := run([]string{"--out", filepath.Join(tmp, "bad.sqlite"), "--ggdc-maddison-csv", filepath.Join(tmp, "missing.csv")}, &buf); c != 1 {
		t.Fatalf("expected exit 1 for missing --ggdc-maddison-csv, got %d", c)
	}
	// Empty bands helper returns nil cleanly.
	if got := buildOccupationWageRowsFromBLS(nil, nil); got != nil {
		t.Fatalf("expected nil rows for empty bands, got %+v", got)
	}
}

func TestV500OfflineCalibrationEmpiricalBayesAndMortalityScalar(t *testing.T) {
	t.Parallel()

	// EmpiricalBayesShrinkage invariants & edge cases.
	if got := EmpiricalBayesShrinkage(10.0, 5.0, 0.0, 10.0); got != 5.0 {
		t.Fatalf("sampleN=0: got %v, want 5.0", got)
	}
	if got := EmpiricalBayesShrinkage(10.0, 5.0, -3.0, 10.0); got != 5.0 {
		t.Fatalf("sampleN<0: got %v, want 5.0", got)
	}
	if got := EmpiricalBayesShrinkage(10.0, 5.0, 20.0, 0.0); got != 10.0 {
		t.Fatalf("priorStrength=0: got %v, want 10.0", got)
	}
	if got := EmpiricalBayesShrinkage(10.0, 5.0, 20.0, -5.0); got != 10.0 {
		t.Fatalf("priorStrength<0: got %v, want 10.0", got)
	}
	if got := EmpiricalBayesShrinkage(10.0, 5.0, 20.0, math.NaN()); got != 10.0 {
		t.Fatalf("priorStrength=NaN: got %v, want 10.0", got)
	}
	if got := EmpiricalBayesShrinkage(10.0, 4.0, 15.0, 15.0); math.Abs(got-7.0) > 1e-12 {
		t.Fatalf("equal weights: got %v, want 7.0", got)
	}
	small := EmpiricalBayesShrinkage(10.0, 4.0, 2.0, 10.0)
	large := EmpiricalBayesShrinkage(10.0, 4.0, 100.0, 10.0)
	if !(small > 4.0 && small < large && large < 10.0) {
		t.Fatalf("monotonic shrinkage violated: small=%v large=%v", small, large)
	}
	if got := EmpiricalBayesShrinkage(math.NaN(), 6.0, 10.0, 5.0); got != 6.0 {
		t.Fatalf("NaN obs should return priorMean, got %v", got)
	}
	if got := EmpiricalBayesShrinkage(10.0, math.NaN(), 10.0, 5.0); got != 0 {
		t.Fatalf("NaN priorMean should return 0, got %v", got)
	}
	if got := EmpiricalBayesShrinkage(10.0, 4.0, math.Inf(1), 5.0); got != 10.0 {
		t.Fatalf("+Inf sampleN should return obs, got %v", got)
	}
	if got := EmpiricalBayesShrinkage(10.0, 4.0, 5.0, math.Inf(1)); got != 4.0 {
		t.Fatalf("+Inf priorStrength should return priorMean, got %v", got)
	}

	// qxBinForAge exact boundaries (0, 1..4, 5..9, 80..84, 85+).
	if qxBinForAge(0) != 0 || qxBinForAge(1) != 1 || qxBinForAge(4) != 1 ||
		qxBinForAge(5) != 2 || qxBinForAge(84) != 17 || qxBinForAge(85) != 18 || qxBinForAge(100) != 18 {
		t.Fatal("qxBinForAge boundary check failed")
	}

	// SolvePerSexMortalityScalar bisection accuracy <= 0.1y & anti-double-count property.
	stdQX := [19]float64{
		0.0042, 0.0009, 0.0005, 0.0006, 0.0018, 0.0029, 0.0033, 0.0040, 0.0052, 0.0074,
		0.0112, 0.0176, 0.0278, 0.0435, 0.0685, 0.1090, 0.1740, 0.2780, 0.4850,
	}
	baseLE := ExpectedLifespanFromQX(stdQX, 1.0, 0.0)
	if math.Abs(baseLE-80.3767) > 0.01 {
		t.Fatalf("unexpected baseline LE from OECD stdQX: %.4f", baseLE)
	}

	// Infant separation factor ax=0.15 sensitivity check & open-tail survival check.
	highInfantQX := stdQX
	highInfantQX[0] = 0.50
	leHighInf := ExpectedLifespanFromQX(highInfantQX, 1.0, 0.0)
	if math.Abs(leHighInf-(baseLE*0.5+0.15*0.5-0.002)) > 0.5 {
		t.Fatalf("unexpected infant-mortality LE: %.4f (base=%.4f)", leHighInf, baseLE)
	}
	lowTailQX := [19]float64{0.001, 0.001, 0.001, 0.001, 0.001, 0.001, 0.001, 0.001, 0.001, 0.001, 0.001, 0.001, 0.001, 0.001, 0.001, 0.001, 0.001, 0.001, 0.005}
	leTail := ExpectedLifespanFromQX(lowTailQX, 1.0, 0.0)
	if leTail < 500.0 || leTail > 1500.0 {
		t.Fatalf("expected long open-tail LE for very low hazard, got %.2f", leTail)
	}

	// Solve with acute morbidity > 0: residual scalar must drop below 1.0 to prevent double-counting.
	for _, acute := range []float64{0.0, 0.0008, 0.0020} {
		target := baseLE
		scalar := SolvePerSexMortalityScalar(stdQX, target, acute)
		if scalar < minMortalityScalar || scalar > maxMortalityScalar {
			t.Fatalf("scalar %v out of [%v, %v]", scalar, minMortalityScalar, maxMortalityScalar)
		}
		gotLE := ExpectedLifespanFromQX(stdQX, scalar, acute)
		if math.Abs(gotLE-target) > 0.01 {
			t.Fatalf("acute=%.4f: reproduced LE %.4f differs from target %.4f by >0.01y (scalar=%.6f)", acute, gotLE, target, scalar)
		}
	}
	sZero := SolvePerSexMortalityScalar(stdQX, baseLE, 0.0)
	sAcute := SolvePerSexMortalityScalar(stdQX, baseLE, 0.0020)
	if !(sAcute < sZero) {
		t.Fatalf("expected scalar with acute morbidity (%v) < scalar without (%v)", sAcute, sZero)
	}

	// Determinism check.
	if sAcute != SolvePerSexMortalityScalar(stdQX, baseLE, 0.0020) {
		t.Fatal("SolvePerSexMortalityScalar is not deterministic")
	}

	// Boundary clamping at extreme targets and exact boundary values.
	leAtLo := ExpectedLifespanFromQX(stdQX, minMortalityScalar, 0.0)
	leAtHi := ExpectedLifespanFromQX(stdQX, maxMortalityScalar, 0.0)
	if got := SolvePerSexMortalityScalar(stdQX, leAtLo, 0.0); got != minMortalityScalar {
		t.Fatalf("exact leAtLo should return %v, got %v", minMortalityScalar, got)
	}
	if got := SolvePerSexMortalityScalar(stdQX, leAtHi, 0.0); got != maxMortalityScalar {
		t.Fatalf("exact leAtHi should return %v, got %v", maxMortalityScalar, got)
	}
	if got := SolvePerSexMortalityScalar(stdQX, 110.0, 0.0); got != minMortalityScalar {
		t.Fatalf("very high targetLE should clamp to %v, got %v", minMortalityScalar, got)
	}
	if got := SolvePerSexMortalityScalar(stdQX, 50.0, 0.0); got != maxMortalityScalar {
		t.Fatalf("very low targetLE should clamp to %v, got %v", maxMortalityScalar, got)
	}

	// Invalid / degenerate inputs return 1.0 safely.
	if got := SolvePerSexMortalityScalar(stdQX, 0, 0); got != 1.0 {
		t.Fatalf("targetLE=0: got %v, want 1.0", got)
	}
	if got := SolvePerSexMortalityScalar(stdQX, -5, 0); got != 1.0 {
		t.Fatalf("targetLE<0: got %v, want 1.0", got)
	}
	if got := SolvePerSexMortalityScalar(stdQX, math.NaN(), -0.5); got != 1.0 {
		t.Fatalf("targetLE=NaN: got %v, want 1.0", got)
	}
	if got := SolvePerSexMortalityScalar([19]float64{}, 80.0, 0.0); got != 1.0 {
		t.Fatalf("all-zero qx: got %v, want 1.0", got)
	}
	// Sanitization of negative/NaN/gt-1 qx and zero/negative scalar in ExpectedLifespanFromQX.
	badQX := stdQX
	badQX[0] = -0.1
	badQX[1] = math.NaN()
	badQX[18] = 1.5
	if le := ExpectedLifespanFromQX(badQX, 1.0, 0.0); le <= 0 || math.IsNaN(le) || math.IsInf(le, 0) {
		t.Fatalf("ExpectedLifespanFromQX failed to sanitize bad qx: %v", le)
	}
	if le := ExpectedLifespanFromQX(stdQX, -1.0, -0.1); math.Abs(le-baseLE) > 0.01 {
		t.Fatalf("negative scalar/acute should sanitize to scalar=1,acute=0 (baseLE=%.4f), got %v", baseLE, le)
	}
	if le := ExpectedLifespanFromQX(stdQX, 0.0, 0.0); le < 1000.0 {
		t.Fatalf("zero scalar with zero acute should yield huge LE, got %v", le)
	}
}

func TestV500IngestMutantKillCalibrateAndCommercialPolicy(t *testing.T) {
	t.Parallel()

	// Kill calibrate_offline.go surviving mutants:
	// 1. EmpiricalBayesShrinkage(obs, prior, 0, 0) must return priorMean (kills <= -> < on sampleN <= 0).
	if got := EmpiricalBayesShrinkage(10.0, 5.0, 0.0, 0.0); got != 5.0 {
		t.Fatalf("sampleN=0,priorStrength=0: got %v, want 5.0", got)
	}
	if got := EmpiricalBayesShrinkage(10.0, math.Inf(1), 5.0, 5.0); got != 0 {
		t.Fatalf("Inf priorMean: got %v, want 0", got)
	}
	if got := EmpiricalBayesShrinkage(math.Inf(-1), 6.0, 5.0, 5.0); got != 6.0 {
		t.Fatalf("-Inf obs: got %v, want 6.0", got)
	}

	stdQX := [19]float64{
		0.0042, 0.0009, 0.0005, 0.0006, 0.0018, 0.0029, 0.0033, 0.0040, 0.0052, 0.0074,
		0.0112, 0.0176, 0.0278, 0.0435, 0.0685, 0.1090, 0.1740, 0.2780, 0.4850,
	}
	baseLE := ExpectedLifespanFromQX(stdQX, 1.0, 0.0)

	// 2. Individual NaN/Inf/negative sanitization on ExpectedLifespanFromQX (kills || -> && on lines 58, 61).
	for _, sc := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -0.5} {
		if le := ExpectedLifespanFromQX(stdQX, sc, 0.0); math.Abs(le-baseLE) > 0.01 {
			t.Fatalf("scalar=%v should sanitize to 1.0 (baseLE=%.4f), got %v", sc, baseLE, le)
		}
	}
	for _, ac := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -0.05} {
		if le := ExpectedLifespanFromQX(stdQX, 1.0, ac); math.Abs(le-baseLE) > 0.01 {
			t.Fatalf("acute=%v should sanitize to 0.0 (baseLE=%.4f), got %v", ac, baseLE, le)
		}
	}

	// 3. Open-tail survival with non-zero acuteAnnualMort (kills + -> - on line 90).
	lowTailQX := [19]float64{0.0005, 0.0005, 0.0005, 0.0005, 0.0005, 0.0005, 0.0005, 0.0005, 0.0005, 0.0005, 0.0005, 0.0005, 0.0005, 0.0005, 0.0005, 0.0005, 0.0005, 0.0005, 0.010}
	leTailAcute := ExpectedLifespanFromQX(lowTailQX, 1.0, 0.005)
	if leTailAcute < 120.0 || leTailAcute > 220.0 {
		t.Fatalf("expected open-tail LE with acute=0.005 in [120,220], got %.2f", leTailAcute)
	}

	// 4. SolvePerSexMortalityScalar NaN/Inf/negative acute sanitization + NaN/Inf qx filtering (kills lines 102, 107).
	for _, ac := range []float64{math.NaN(), math.Inf(1), -0.02} {
		if s := SolvePerSexMortalityScalar(stdQX, baseLE, ac); math.Abs(s-1.0) > 1e-4 {
			t.Fatalf("SolvePerSexMortalityScalar(acute=%v) = %v, want ~1.0", ac, s)
		}
	}
	var nanQX, infQX [19]float64
	nanQX[0] = math.NaN()
	infQX[0] = math.Inf(1)
	if s := SolvePerSexMortalityScalar(nanQX, 80.0, 0.0); s != 1.0 {
		t.Fatalf("NaN-only qx should return 1.0, got %v", s)
	}
	if s := SolvePerSexMortalityScalar(infQX, 80.0, 0.0); s != 1.0 {
		t.Fatalf("Inf-only qx should return 1.0, got %v", s)
	}
	if s := SolvePerSexMortalityScalar(stdQX, math.Inf(1), 0.0); s != 1.0 {
		t.Fatalf("Inf targetLE should return 1.0, got %v", s)
	}

	// 5. verifyCountryMortalityCalibration direct coverage (empty, "[]", bad JSON, short array, valid 19-bin).
	calCases := []storage.WorldCountryRecord{
		{ISO3: "AAA", LifeExpectancy: 75, LifeTableQXJSON: ""},
		{ISO3: "BBB", LifeExpectancy: 75, LifeTableQXJSON: "[]"},
		{ISO3: "CCC", LifeExpectancy: 75, LifeTableQXJSON: "{bad"},
		{ISO3: "DDD", LifeExpectancy: 75, LifeTableQXJSON: "[0.01,0.02]"},
		{ISO3: "EEE", LifeExpectancy: 80.4, LifeTableQXJSON: `[0.0042,0.0009,0.0005,0.0006,0.0018,0.0029,0.0033,0.0040,0.0052,0.0074,0.0112,0.0176,0.0278,0.0435,0.0685,0.1090,0.1740,0.2780,0.4850]`},
	}
	if err := verifyCountryMortalityCalibration(calCases); err != nil {
		t.Fatalf("verifyCountryMortalityCalibration: %v", err)
	}

	// 6. Kill main.go mutants in buildOccupationWageRowsFromBLS, findIngestBannedREDToken,
	//    verifyWorldDataCommercialPolicy, and checkVerifiedCitiesAuthentic.
	weirdBands := map[string]BLSOccupationBand{
		"15-1252": {Code: "15-1252", P10Annual: 90_000, Median: 80_000, P90Annual: 60_000, P90ToMedian: 0.75},
	}
	lowCities := []storage.WorldCityRecord{{CountryISO3: "USA", MedianFormalWage: 50_000}}     // $6k/yr -> below 20k floor -> fallback 60k
	highCities := []storage.WorldCityRecord{{CountryISO3: "USA", MedianFormalWage: 3_000_000}} // $360k/yr -> above 250k cap -> fallback 60k
	midCities := []storage.WorldCityRecord{{CountryISO3: "USA", MedianFormalWage: 600_000}}    // $72k/yr -> in [20k,250k]
	rLow := buildOccupationWageRowsFromBLS(weirdBands, lowCities)
	rHigh := buildOccupationWageRowsFromBLS(weirdBands, highCities)
	rMid := buildOccupationWageRowsFromBLS(weirdBands, midCities)
	if rLow[0].P50WageMult != rHigh[0].P50WageMult || rMid[0].P50WageMult >= rLow[0].P50WageMult {
		t.Fatalf("unexpected BLS reference wage clamping: low=%+v mid=%+v high=%+v", rLow[0], rMid[0], rHigh[0])
	}
	if rLow[0].P10WageMult != rLow[0].P50WageMult || rLow[0].P90WageMult != rLow[0].P50WageMult {
		t.Fatalf("expected P10/P90 clamped to P50 for inverted band: %+v", rLow[0])
	}

	if tok := findIngestBannedREDToken("   "); tok != "" {
		t.Fatalf("empty text should return no banned token, got %q", tok)
	}
	for _, word := range []string{"nc", "ipu", "imf", "gbd", "dhs", "jst"} {
		if tok := findIngestBannedREDToken("source " + word + " dataset"); tok != word {
			t.Fatalf("expected whole-word RED token %q, got %q", word, tok)
		}
	}
	if tok := findIngestBannedREDToken("World Bank Open Data CC BY 4.0"); tok != "" {
		t.Fatalf("clean attribution flagged: %q", tok)
	}

	// Extra commercial policy & city authenticity branches.
	bundle := sim.BuildFullWorldDataBundleV3()
	shardDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(shardDir, "notes.txt"), bytes.Repeat([]byte("z"), maxEmittedYAMLShardBytes+5000), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verifyWorldDataCommercialPolicy(bundle.Countries, bundle.Cities, bundle.Attributions, shardDir); err != nil {
		t.Fatalf("non-yaml file should be ignored by shard size guard: %v", err)
	}
	if err := os.WriteFile(filepath.Join(shardDir, "too_big.yml"), bytes.Repeat([]byte("z"), maxEmittedYAMLShardBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verifyWorldDataCommercialPolicy(bundle.Countries, bundle.Cities, bundle.Attributions, shardDir); err == nil {
		t.Fatal("expected oversized .yml shard rejected")
	}
	_ = os.Remove(filepath.Join(shardDir, "too_big.yml"))
	if err := os.WriteFile(filepath.Join(shardDir, "world_earth.yaml"), bytes.Repeat([]byte("e"), grandfatheredWorldEarthMaxCap+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verifyWorldDataCommercialPolicy(bundle.Countries, bundle.Cities, bundle.Attributions, shardDir); err == nil {
		t.Fatal("expected world_earth.yaml > 1536 KiB rejected")
	}

	// City authenticity error paths.
	authCountries := []storage.WorldCountryRecord{{ISO3: "USA", NameEN: "United States", NameRU: "США"}}
	badCities := [][]storage.WorldCityRecord{
		{{ID: "world:city:ok", CountryISO3: "USA", NameEN: "", NameRU: "Нью-Йорк"}},
		{{ID: "world:city:ok", CountryISO3: "USA", NameEN: "New York", NameRU: ""}},
		{{ID: "world:city:usa_42", CountryISO3: "USA", NameEN: "New York", NameRU: "Нью-Йорк"}},
		{{ID: "world:city:port", CountryISO3: "USA", NameEN: "New York", NameRU: "США Порт"}},
		{{ID: "world:city:metro", CountryISO3: "USA", NameEN: "New York", NameRU: "США Метро 1"}},
	}
	for i, bc := range badCities {
		if err := checkVerifiedCitiesAuthentic(authCountries, bc); err == nil {
			t.Fatalf("case %d: expected checkVerifiedCitiesAuthentic failure", i)
		}
	}
}
