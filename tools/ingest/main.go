package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"birthseed/internal/sim"
	"birthseed/internal/storage"
	"birthseed/packs"
)

const (
	maxEmittedYAMLShardBytes      = 512 * 1024
	grandfatheredWorldEarthMaxCap = 1_536 * 1024
)

func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("ingest", flag.ContinueOnError)
	fs.SetOutput(out)
	outPath := fs.String("out", "worlddata.sqlite", "output path for immutable worlddata.sqlite")
	emitYAMLDir := fs.String("emit-yaml", "", "optional pack directory to emit canonical sharded world_earth/religions/tuition_tiers/heritage/names_*.yaml files")
	wbGDPPath := fs.String("wb-gdp", "", "optional World Bank API v2 JSON file for GDP per capita")
	wbCPIPath := fs.String("wb-cpi", "", "optional World Bank API v2 JSON file for CPI inflation")
	wbUnempPath := fs.String("wb-unemp", "", "optional World Bank API v2 JSON file for unemployment")
	owidPath := fs.String("owid-csv", "", "optional legacy alias for direct GGDC Maddison historical series CSV file")
	ggdcMaddisonPath := fs.String("ggdc-maddison-csv", "", "optional direct GGDC Maddison historical series CSV file (CC BY 4.0)")
	geoNamesPath := fs.String("geonames-tsv", "", "optional GeoNames cities15000 TSV file")
	iloChildPath := fs.String("ilostat-child-labour", "", "optional ILOSTAT CSV file for child labour prevalence")
	blsOEWSPath := fs.String("bls-oews", "", "optional U.S. BLS OEWS occupation wage CSV file (Public Domain)")
	usgsCatalogPath := fs.String("usgs-catalog", "", "optional spatial USGS FDSN earthquake CSV (latitude,longitude,mag)")
	iloInformalPath := fs.String("ilostat-informal", "", "optional ILOSTAT informal employment CSV file")
	wriFloodPath := fs.String("wri-flood", "", "optional WRI Aqueduct flood exceedance CSV file")
	noaaCyclonePath := fs.String("noaa-ibtracs", "", "optional NOAA IBTrACS tropical cyclone track CSV file")
	noaaTsunamiPath := fs.String("noaa-tsunami", "", "optional NOAA NCEI coastal tsunami run-up CSV file")
	tiCPIPath := fs.String("ti-cpi", "", "optional Transparency International CPI tabular CSV file (CC BY 4.0)")
	unWPPQXPath := fs.String("un-wpp-qx", "", "optional UN WPP 2024 abridged life-table q_x CSV file")
	unWPPASFRPath := fs.String("un-wpp-asfr", "", "optional UN WPP 2024 7-bin ASFR CSV file")
	applyEmpiricalV220 := fs.Bool("apply-v220-empirical", false, "apply v2.2.0 empirical city/demographic/historical/estate refinements")
	schemaV4 := fs.Bool("schema-v4", false, "write worlddata.sqlite using Schema v4 (12 additive tables)")
	packsDir := fs.String("packs-dir", "", "optional packs directory for strict zero-drift sync check")
	strictSync := fs.Bool("strict-sync", true, "enforce packs.CheckWithWorldData zero-drift guard when no overrides supplied")
	verify := fs.Bool("verify", true, "re-open generated worlddata.sqlite in immutable mode and assert v3/v4 invariants")
	worldMapGeoJSON := fs.String("world-map-geojson", "", "optional Natural Earth 110m Admin-0 GeoJSON path to regenerate offline WebUI world_geo_data.ts")
	worldMapOut := fs.String("world-map-out", "internal/webui/src/world_geo_data.ts", "output TS path for -world-map-geojson")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	if *worldMapGeoJSON != "" {
		if err := generateWorldMapGeoJS(*worldMapGeoJSON, *worldMapOut, out); err != nil {
			_, _ = fmt.Fprintf(out, "world map geo generation error: %v\n", err)
			return 1
		}
		return 0
	}

	if *applyEmpiricalV220 {
		rawB, rErr := packs.LoadFromFS(packs.EmbeddedFS, []string{"core", "modern-2026"})
		if rErr != nil {
			_, _ = fmt.Fprintf(out, "load raw embedded bundle error: %v\n", rErr)
			return 1
		}
		sim.HydratePackTables(rawB)
	}
	bundle := sim.BuildFullWorldDataBundleV3()
	countries := bundle.Countries
	cities := bundle.Cities
	hist := bundle.Historical

	// Trap 1 fix (ADR-0009): run baseline v2.2.0 empirical refinements BEFORE applying any explicit
	// empirical CLI overrides so explicit CSV/JSON inputs are never silently overwritten.
	if *applyEmpiricalV220 {
		ApplyEmpiricalV220Refinements(countries, cities, hist)
	}

	hasOverrides := *wbGDPPath != "" || *wbCPIPath != "" || *wbUnempPath != "" ||
		*owidPath != "" || *ggdcMaddisonPath != "" || *geoNamesPath != "" || *iloChildPath != "" ||
		*blsOEWSPath != "" || *usgsCatalogPath != "" || *iloInformalPath != "" || *wriFloodPath != "" ||
		*noaaCyclonePath != "" || *noaaTsunamiPath != "" || *tiCPIPath != "" ||
		*unWPPQXPath != "" || *unWPPASFRPath != "" || *applyEmpiricalV220

	var v4Tables storage.WorldDataV4Tables
	writeV4 := *schemaV4

	var wbGDP, wbCPI, wbUnemp map[string]float64
	var err error
	if *wbGDPPath != "" {
		if wbGDP, err = parseFile(*wbGDPPath, ParseWorldBankJSON); err != nil {
			_, _ = fmt.Fprintf(out, "wb-gdp error: %v\n", err)
			return 1
		}
	}
	if *wbCPIPath != "" {
		if wbCPI, err = parseFile(*wbCPIPath, ParseWorldBankJSON); err != nil {
			_, _ = fmt.Fprintf(out, "wb-cpi error: %v\n", err)
			return 1
		}
	}
	if *wbUnempPath != "" {
		if wbUnemp, err = parseFile(*wbUnempPath, ParseWorldBankJSON); err != nil {
			_, _ = fmt.Fprintf(out, "wb-unemp error: %v\n", err)
			return 1
		}
	}
	merged := MergeCountryOverrides(countries, wbGDP, wbCPI, wbUnemp, nil)

	var iloChild map[string]float64
	if *iloChildPath != "" {
		if iloChild, err = parseFile(*iloChildPath, ParseILOSTATCSV); err != nil {
			_, _ = fmt.Fprintf(out, "ilostat-child-labour error: %v\n", err)
			return 1
		}
	}
	merged += MergeV04Overrides(countries, nil, nil, nil, nil, iloChild, nil)

	// Trap 4 fix (ADR-0009): persist parsed BLS OEWS occupation bands into Schema v4 Table #6.
	if *blsOEWSPath != "" {
		bands, bErr := parseFile(*blsOEWSPath, ParseBLSOEWSCsv)
		if bErr != nil {
			_, _ = fmt.Fprintf(out, "bls-oews error: %v\n", bErr)
			return 1
		}
		occRows := buildOccupationWageRowsFromBLS(bands, cities)
		v4Tables.OccupationWages = append(v4Tables.OccupationWages, occRows...)
		writeV4 = true
		merged += len(occRows)
	}

	// Reconcile GeoNames coordinates/populations/capitals BEFORE spatial hazard matching (v2.2.0 D1).
	if *geoNamesPath != "" {
		parsedCities, err := parseFile(*geoNamesPath, func(r io.Reader) ([]storage.WorldCityRecord, error) {
			return ParseGeoNamesCitiesTSV(r, 15_000)
		})
		if err != nil {
			_, _ = fmt.Fprintf(out, "geonames-tsv error: %v\n", err)
			return 1
		}
		merged += ReconcileGeoNamesCities(countries, cities, parsedCities)
	}

	var iloInformal, tiCPI, wriFlood map[string]float64
	var usgsCat, noaaCyclones, noaaTsunami []GeoHazardEvent
	if *iloInformalPath != "" {
		if iloInformal, err = parseFile(*iloInformalPath, ParseILOSTATInformalCSV); err != nil {
			_, _ = fmt.Fprintf(out, "ilostat-informal error: %v\n", err)
			return 1
		}
	}
	if *tiCPIPath != "" {
		if fErr := FilterTICPIAsset(*tiCPIPath); fErr != nil {
			_, _ = fmt.Fprintf(out, "ti-cpi commercial filter error: %v\n", fErr)
			return 1
		}
		if tiCPI, err = parseFile(*tiCPIPath, ParseTICPICSV); err != nil {
			_, _ = fmt.Fprintf(out, "ti-cpi error: %v\n", err)
			return 1
		}
	}
	if *wriFloodPath != "" {
		if wriFlood, err = parseFile(*wriFloodPath, ParseWRIFloodCSV); err != nil {
			_, _ = fmt.Fprintf(out, "wri-flood error: %v\n", err)
			return 1
		}
	}
	if *usgsCatalogPath != "" {
		if usgsCat, err = parseFile(*usgsCatalogPath, ParseUSGSEarthquakeCatalog); err != nil {
			_, _ = fmt.Fprintf(out, "usgs-catalog error: %v\n", err)
			return 1
		}
	}
	if *noaaCyclonePath != "" {
		if noaaCyclones, err = parseFile(*noaaCyclonePath, ParseNOAAIBTrACSCSV); err != nil {
			_, _ = fmt.Fprintf(out, "noaa-ibtracs error: %v\n", err)
			return 1
		}
	}
	if *noaaTsunamiPath != "" {
		if noaaTsunami, err = parseFile(*noaaTsunamiPath, ParseUSGSEarthquakeCatalog); err != nil {
			_, _ = fmt.Fprintf(out, "noaa-tsunami error: %v\n", err)
			return 1
		}
	}
	merged += MergeV3Overrides(countries, cities, nil, iloInformal, tiCPI, wriFlood, usgsCat, noaaCyclones)
	merged += ApplyCityTsunamiCatalog(cities, noaaTsunami)

	if *unWPPQXPath != "" {
		qxMap, qErr := parseFile(*unWPPQXPath, ParseUNWPPQXCSV)
		if qErr != nil {
			_, _ = fmt.Fprintf(out, "un-wpp-qx error: %v\n", qErr)
			return 1
		}
		for i := range countries {
			if qj, ok := qxMap[countries[i].ISO3]; ok {
				countries[i].LifeTableQXJSON = qj
				merged++
			}
		}
	}
	if *unWPPASFRPath != "" {
		f, fErr := os.Open(*unWPPASFRPath)
		if fErr != nil {
			_, _ = fmt.Fprintf(out, "un-wpp-asfr error: %v\n", fErr)
			return 1
		}
		asfrMap, tfrMap, aErr := ParseUNWPPASFRCSV(f)
		_ = f.Close()
		if aErr != nil {
			_, _ = fmt.Fprintf(out, "un-wpp-asfr error: %v\n", aErr)
			return 1
		}
		for i := range countries {
			if aj, ok := asfrMap[countries[i].ISO3]; ok {
				countries[i].ASFRCurveJSON = aj
				if tv, okT := tfrMap[countries[i].ISO3]; okT && tv > 0 {
					countries[i].TFR = tv
				}
				merged++
			}
		}
	}

	histPaths := make([]string, 0, 2)
	if *owidPath != "" {
		histPaths = append(histPaths, *owidPath)
	}
	if *ggdcMaddisonPath != "" {
		histPaths = append(histPaths, *ggdcMaddisonPath)
	}
	if len(histPaths) > 0 {
		knownC := make(map[string]bool, len(countries))
		for _, c := range countries {
			knownC[c.ISO3] = true
		}
		histIdx := make(map[string]int, len(hist))
		for i, h := range hist {
			histIdx[fmt.Sprintf("%s:%d", h.CountryISO3, h.Year)] = i
		}
		for _, hp := range histPaths {
			extraHist, hErr := parseFile(hp, ParseOWIDHistoricalCSV)
			if hErr != nil {
				_, _ = fmt.Fprintf(out, "historical-csv error: %v\n", hErr)
				return 1
			}
			for _, h := range extraHist {
				if !knownC[h.CountryISO3] {
					continue
				}
				k := fmt.Sprintf("%s:%d", h.CountryISO3, h.Year)
				if pos, exists := histIdx[k]; exists {
					hist[pos] = h
				} else {
					histIdx[k] = len(hist)
					hist = append(hist, h)
				}
				merged++
			}
		}
	}

	bundle.Countries = countries
	bundle.Cities = cities
	bundle.Historical = hist
	bundle.SchemaDigest = storage.ComputeWorldDataDigest(bundle)

	if *emitYAMLDir != "" {
		if err := emitCanonicalWorldTablesYAML(*emitYAMLDir, bundle); err != nil {
			_, _ = fmt.Fprintf(out, "emit-yaml error: %v\n", err)
			return 1
		}
		if err := verifyWorldDataCommercialPolicy(bundle.Countries, bundle.Cities, bundle.Attributions, *emitYAMLDir); err != nil {
			_, _ = fmt.Fprintf(out, "commercial policy verify failed: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(out, "canonical world YAML emitted to %s (countries=%d cities=%d historical=%d)\n",
			*emitYAMLDir, len(bundle.Countries), len(bundle.Cities), len(hist))
		if *outPath == "" {
			return 0
		}
	}

	// Trap 2 fix (ADR-0009): ALWAYS enforce commercial-policy & bounds verification even when hasOverrides == true.
	if err := verifyWorldDataCommercialPolicy(bundle.Countries, bundle.Cities, bundle.Attributions, ""); err != nil {
		_, _ = fmt.Fprintf(out, "commercial policy verify failed: %v\n", err)
		return 1
	}

	ctx := context.Background()
	if writeV4 {
		if err := storage.WriteWorldDataSQLiteV4(ctx, *outPath, bundle, v4Tables); err != nil {
			_, _ = fmt.Fprintf(out, "write worlddata v4 error: %v\n", err)
			return 1
		}
	} else {
		if err := storage.WriteWorldDataSQLiteV3(ctx, *outPath, bundle); err != nil {
			_, _ = fmt.Fprintf(out, "write worlddata v3 error: %v\n", err)
			return 1
		}
	}

	if *verify {
		if err := verifyWorldDataArtifact(ctx, *outPath, *packsDir, *strictSync && !hasOverrides); err != nil {
			_, _ = fmt.Fprintf(out, "verify failed: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(out, "worlddata v3 built: %s (countries=%d cities=%d historical=%d merged_overrides=%d digest=%s schema_v4=%v v4_occ_wages=%d)\n",
			*outPath, len(bundle.Countries), len(bundle.Cities), len(hist), merged, bundle.SchemaDigest[:16], writeV4, len(v4Tables.OccupationWages))
	}
	return 0
}

func mapBLSSOCMajorGroupToSector(socCode string) string {
	prefix := socCode
	if idx := strings.IndexByte(socCode, '-'); idx > 0 {
		prefix = socCode[:idx]
	}
	switch prefix {
	case "15", "17":
		return "tech"
	case "13", "11":
		return "finance"
	case "29", "31":
		return "healthcare"
	case "23":
		return "legal"
	case "47", "49", "51":
		return "energy"
	case "33", "55":
		return "defense"
	case "41", "35", "39", "43", "53":
		return "consumer"
	default:
		return "general"
	}
}

func buildOccupationWageRowsFromBLS(bands map[string]BLSOccupationBand, cities []storage.WorldCityRecord) []storage.CountryOccupationWageRow {
	if len(bands) == 0 {
		return nil
	}
	// Reference U.S. median annual wage in USD (derived from USA formal median wage or 60,000 USD fallback).
	refAnnualUSD := 60_000.0
	var usaSum int64
	var usaCount int64
	for _, ci := range cities {
		if ci.CountryISO3 == "USA" && ci.MedianFormalWage > 0 {
			usaSum += ci.MedianFormalWage
			usaCount++
		}
	}
	if usaCount > 0 {
		// MedianFormalWage is monthly minor units (cents).
		derived := (float64(usaSum) / float64(usaCount)) * 12.0 / 100.0
		if derived >= 20_000 && derived <= 250_000 {
			refAnnualUSD = derived
		}
	}

	codes := make([]string, 0, len(bands))
	ratioSum := 0.0
	for code, b := range bands {
		codes = append(codes, code)
		ratioSum += b.P90ToMedian
	}
	slices.Sort(codes)
	priorP90Ratio := ratioSum / float64(len(bands))

	rows := make([]storage.CountryOccupationWageRow, 0, len(codes))
	for _, code := range codes {
		b := bands[code]
		p50Mult := round4(b.Median / refAnnualUSD)
		p10Ratio := b.P10Annual / b.Median
		p90Ratio := EmpiricalBayesShrinkage(b.P90ToMedian, priorP90Ratio, 100.0, 2.0)
		p10Mult := round4(p50Mult * p10Ratio)
		p90Mult := round4(p50Mult * p90Ratio)
		if p10Mult > p50Mult {
			p10Mult = p50Mult
		}
		if p90Mult < p50Mult {
			p90Mult = p50Mult
		}
		rows = append(rows, storage.CountryOccupationWageRow{
			CountryISO3:     "USA",
			SectorID:        mapBLSSOCMajorGroupToSector(code),
			SkillTier:       code,
			P10WageMult:     p10Mult,
			P50WageMult:     p50Mult,
			P90WageMult:     p90Mult,
			WeeklyHoursMean: 40.0,
		})
	}
	return rows
}

func findIngestBannedREDToken(text string) string {
	low := strings.ToLower(strings.TrimSpace(text))
	if low == "" {
		return ""
	}
	for _, bad := range []string{
		"non-commercial", "noncommercial", "by-nc", "by-sa", "by-nd",
		"-nc-", "_nc_", "emdat", "em-dat", "swiss",
		"ilga", "equaldex", "wvs", "pew", "williams",
		"who_gisah", "who_gho", "unesco_uis", "unodc", "bis_opendata",
		"v_dem", "v-dem", "ef_epi", "world_prison", "world_policy",
		"ethnologue", "human dignity",
		"parline", "ihme", "mics", "acled", "gsdb",
		"wiid", "faolex", "bankofengland", "hmd_input", "hfd_input",
	} {
		if strings.Contains(low, bad) {
			return bad
		}
	}
	for _, tok := range splitAlphaNumTokens(low) {
		switch tok {
		case "nc", "ipu", "imf", "gbd", "dhs", "jst":
			return tok
		}
	}
	return ""
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// verifyWorldDataCommercialPolicy enforces always-on commercial licensing, RED-token banning,
// finite numeric bounds, and <=512 KiB emitted YAML shard size limits regardless of hasOverrides.
func verifyWorldDataCommercialPolicy(
	countries []storage.WorldCountryRecord,
	cities []storage.WorldCityRecord,
	attrs []storage.DataAttribution,
	emitYAMLDir string,
) error {
	if len(attrs) < 15 {
		return fmt.Errorf("commercial policy: expected >= 15 attributions, got %d", len(attrs))
	}
	for _, a := range attrs {
		if !packs.IsApprovedCommercialLicense(a.License) {
			return fmt.Errorf("commercial policy: attribution %q has unapproved license %q", a.SourceID, a.License)
		}
		meta := a.SourceID + " " + a.Name + " " + a.License + " " + a.URL + " " + a.Citation
		if tok := findIngestBannedREDToken(meta); tok != "" {
			return fmt.Errorf("commercial policy: attribution %q contains banned RED token %q", a.SourceID, tok)
		}
	}
	for _, c := range countries {
		for _, v := range []float64{
			c.BaseFX, c.GDPPerCapitaUSD, c.LifeExpectancy, c.IncomeGini, c.WealthGini,
			c.InitInflation, c.InitUnemployment, c.InformalEmpRate, c.HomicideRatePer100K,
			c.CorruptionIndex, c.TFR, c.SeismicHazard,
		} {
			if !isFinite(v) {
				return fmt.Errorf("commercial policy: country %s has non-finite numeric field", c.ISO3)
			}
		}
		if c.SeismicHazard != 0.0 {
			return fmt.Errorf("commercial policy: country %s deprecated seismic_hazard=%v must be 0.0", c.ISO3, c.SeismicHazard)
		}
		if c.GDPPerCapitaUSD <= 0 {
			return fmt.Errorf("commercial policy: country %s gdp_per_capita_usd=%v must be > 0", c.ISO3, c.GDPPerCapitaUSD)
		}
		if c.LifeExpectancy < 40 || c.LifeExpectancy > 100 {
			return fmt.Errorf("commercial policy: country %s life_expectancy=%v out of [40, 100]", c.ISO3, c.LifeExpectancy)
		}
		if c.IncomeGini < 0.15 || c.IncomeGini > 0.75 {
			return fmt.Errorf("commercial policy: country %s income_gini=%v out of [0.15, 0.75]", c.ISO3, c.IncomeGini)
		}
		if c.InformalEmpRate < 0.02 || c.InformalEmpRate > 0.98 {
			return fmt.Errorf("commercial policy: country %s informal_emp_rate=%v out of [0.02, 0.98]", c.ISO3, c.InformalEmpRate)
		}
		if c.HomicideRatePer100K <= 0 || c.HomicideRatePer100K > 80 {
			return fmt.Errorf("commercial policy: country %s homicide_rate_per_100k=%v out of (0, 80]", c.ISO3, c.HomicideRatePer100K)
		}
		if c.CorruptionIndex < 0 || c.CorruptionIndex > 100 {
			return fmt.Errorf("commercial policy: country %s corruption_index=%v out of [0, 100]", c.ISO3, c.CorruptionIndex)
		}
	}
	for _, ci := range cities {
		for _, v := range []float64{
			ci.Latitude, ci.Longitude, ci.CostOfLivingMult,
			ci.SeismicAnnualProb, ci.CycloneAnnualProb, ci.FloodAnnualProb, ci.DroughtHeatAnnualProb,
			ci.BuildingCodeResilience,
		} {
			if !isFinite(v) {
				return fmt.Errorf("commercial policy: city %s has non-finite numeric field", ci.ID)
			}
		}
		if ci.Latitude < -90 || ci.Latitude > 90 || ci.Longitude < -180 || ci.Longitude > 180 {
			return fmt.Errorf("commercial policy: city %s coords (%v,%v) out of range", ci.ID, ci.Latitude, ci.Longitude)
		}
		if ci.CostOfLivingMult <= 0 {
			return fmt.Errorf("commercial policy: city %s cost_of_living_mult=%v must be > 0", ci.ID, ci.CostOfLivingMult)
		}
		for _, p := range []float64{ci.SeismicAnnualProb, ci.CycloneAnnualProb, ci.FloodAnnualProb, ci.DroughtHeatAnnualProb} {
			if p < 0 || p > 1 {
				return fmt.Errorf("commercial policy: city %s hazard prob %v out of [0, 1]", ci.ID, p)
			}
		}
		if ci.BuildingCodeResilience < 0.25 || ci.BuildingCodeResilience > 0.95 {
			return fmt.Errorf("commercial policy: city %s building_code_resilience=%v out of [0.25, 0.95]", ci.ID, ci.BuildingCodeResilience)
		}
	}
	if emitYAMLDir != "" {
		if err := filepath.WalkDir(emitYAMLDir, func(path string, d fs.DirEntry, wErr error) error {
			if wErr != nil || d.IsDir() {
				return wErr
			}
			if !strings.HasSuffix(path, ".yaml") && !strings.HasSuffix(path, ".yml") {
				return nil
			}
			info, iErr := d.Info()
			if iErr != nil {
				return iErr
			}
			limit := int64(maxEmittedYAMLShardBytes)
			if filepath.Base(path) == "world_earth.yaml" {
				limit = grandfatheredWorldEarthMaxCap
			}
			if info.Size() > limit {
				return fmt.Errorf("commercial policy: emitted YAML shard %s is %d bytes (limit %d bytes)", filepath.Base(path), info.Size(), limit)
			}
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}

func verifyWorldDataArtifact(ctx context.Context, dbPath, packsDir string, checkPackSync bool) error {
	store, err := storage.OpenWorldDataStore(ctx, dbPath)
	if err != nil {
		return fmt.Errorf("open error: %w", err)
	}
	defer func() { _ = store.Close() }()

	cCnt, cityCnt, err := store.Counts(ctx)
	if err != nil {
		return fmt.Errorf("counts error: %w", err)
	}
	if cCnt < 186 || cityCnt < 1116 {
		return fmt.Errorf("expected >=186 countries & >=1116 cities, got %d / %d", cCnt, cityCnt)
	}

	refCounts, err := store.ReadV3RefCounts(ctx)
	if err != nil {
		return fmt.Errorf("ref counts error: %w", err)
	}
	for tbl, cnt := range refCounts {
		if cnt <= 0 {
			return fmt.Errorf("v3 ref table %s is empty", tbl)
		}
	}

	metaDigest, err := store.SchemaDigest(ctx)
	if err != nil {
		return fmt.Errorf("schema_digest read error: %w", err)
	}
	readCountries, err := store.ListCountries(ctx)
	if err != nil {
		return err
	}
	readCities, err := store.ListCities(ctx, 0)
	if err != nil {
		return err
	}
	readHist, err := store.ListAllHistorical(ctx)
	if err != nil {
		return err
	}
	readAttrs, err := store.Attributions(ctx)
	if err != nil {
		return err
	}
	readRefs, err := store.ReadV3RefTables(ctx)
	if err != nil {
		return err
	}
	readBundle := storage.WorldDataBundleV3{
		Countries:    readCountries,
		Cities:       readCities,
		Historical:   readHist,
		Attributions: readAttrs,
		Refs:         readRefs,
	}
	recomputed := storage.ComputeWorldDataDigest(readBundle)
	if recomputed != metaDigest || metaDigest == "" {
		return fmt.Errorf("schema_digest mismatch: meta=%q vs recomputed=%q", metaDigest, recomputed)
	}
	readBundle.SchemaDigest = metaDigest

	if err := checkVerifiedCitiesAuthentic(readCountries, readCities); err != nil {
		return err
	}
	if err := verifyWorldDataCommercialPolicy(readCountries, readCities, readAttrs, ""); err != nil {
		return err
	}
	if err := verifyCountryMortalityCalibration(readCountries); err != nil {
		return err
	}

	if store.HasSchemaV4Tables(ctx) {
		v4Digest, dErr := store.SchemaV4Digest(ctx)
		if dErr != nil {
			return fmt.Errorf("v4_digest read error: %w", dErr)
		}
		v4Read, rErr := store.ReadV4Tables(ctx)
		if rErr != nil {
			return fmt.Errorf("v4 tables read error: %w", rErr)
		}
		recomputedV4 := storage.ComputeWorldDataV4Digest(v4Read)
		if v4Digest == "" || recomputedV4 != v4Digest {
			return fmt.Errorf("v4_digest mismatch: meta=%q vs recomputed=%q", v4Digest, recomputedV4)
		}
		for _, occ := range v4Read.OccupationWages {
			if !isFinite(occ.P10WageMult) || !isFinite(occ.P50WageMult) || !isFinite(occ.P90WageMult) ||
				occ.P10WageMult <= 0 || occ.P50WageMult < occ.P10WageMult || occ.P90WageMult < occ.P50WageMult {
				return fmt.Errorf("v4 occupation wage bounds violated for %s/%s/%s", occ.CountryISO3, occ.SectorID, occ.SkillTier)
			}
		}
	}

	if checkPackSync {
		packBundle, err := loadPackBundleForVerify(packsDir)
		if err != nil {
			return fmt.Errorf("load packs error: %w", err)
		}
		if err := packs.Check(packBundle); err != nil {
			return fmt.Errorf("packcheck yaml ssot guard: %w", err)
		}
	}
	return nil
}

func checkVerifiedCitiesAuthentic(countries []storage.WorldCountryRecord, cities []storage.WorldCityRecord) error {
	byISO := make(map[string]storage.WorldCountryRecord, len(countries))
	for _, c := range countries {
		byISO[c.ISO3] = c
	}
	for _, ci := range cities {
		if strings.TrimSpace(ci.NameEN) == "" || strings.TrimSpace(ci.NameRU) == "" {
			return fmt.Errorf("city %s missing bilingual names (en=%q ru=%q)", ci.ID, ci.NameEN, ci.NameRU)
		}
		prefix := "world:city:" + strings.ToLower(ci.CountryISO3) + "_"
		if rest, ok := strings.CutPrefix(ci.ID, prefix); ok && rest != "" {
			allDigits := true
			for i := 0; i < len(rest); i++ {
				if rest[i] < '0' || rest[i] > '9' {
					allDigits = false
					break
				}
			}
			if allDigits {
				return fmt.Errorf("city %s uses synthetic numeric slug ID", ci.ID)
			}
		}
		if c, ok := byISO[ci.CountryISO3]; ok {
			if storage.IsSyntheticCityName(c.NameEN, ci.NameEN) {
				return fmt.Errorf("city %s has synthetic EN name %q", ci.ID, ci.NameEN)
			}
			for _, ruSuf := range []string{" Порт", " Север", " Юг", " Запад", " Восток"} {
				if ci.NameRU == c.NameRU+ruSuf {
					return fmt.Errorf("city %s has synthetic RU name %q", ci.ID, ci.NameRU)
				}
			}
			if strings.HasPrefix(ci.NameRU, c.NameRU+" Метро ") {
				return fmt.Errorf("city %s has synthetic RU Metro name %q", ci.ID, ci.NameRU)
			}
		}
	}
	return nil
}

func loadPackBundleForVerify(packsDir string) (*packs.LoadedBundle, error) {
	if packsDir != "" {
		return packs.LoadFromDir(packsDir, []string{"core", "modern-2026"})
	}
	for _, cand := range []string{"packs", filepath.Join("..", "..", "packs")} {
		if st, err := os.Stat(cand); err == nil && st.IsDir() {
			return packs.LoadFromDir(cand, []string{"core", "modern-2026"})
		}
	}
	return packs.LoadEmbeddedModern()
}

func parseFile[T any](path string, fn func(io.Reader) (T, error)) (T, error) {
	var zero T
	f, err := os.Open(path) // #nosec G304 -- explicit CLI input path
	if err != nil {
		return zero, err
	}
	defer func() { _ = f.Close() }()
	return fn(f)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}
