package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"birthseed/internal/sim"
	"birthseed/internal/storage"
	"birthseed/packs"
)

func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("ingest", flag.ContinueOnError)
	fs.SetOutput(out)
	outPath := fs.String("out", "worlddata.sqlite", "output path for immutable worlddata.sqlite")
	emitYAMLDir := fs.String("emit-yaml", "", "optional pack directory to emit canonical world_earth/religions/tuition_tiers/heritage/names YAML files")
	wbGDPPath := fs.String("wb-gdp", "", "optional World Bank API v2 JSON file for GDP per capita")
	wbCPIPath := fs.String("wb-cpi", "", "optional World Bank API v2 JSON file for CPI inflation")
	wbUnempPath := fs.String("wb-unemp", "", "optional World Bank API v2 JSON file for unemployment")
	bisRatesPath := fs.String("bis-rates", "", "optional BIS SDMX CSV file for central bank policy rates")
	owidPath := fs.String("owid-csv", "", "optional OWID/Maddison historical series CSV file")
	geoNamesPath := fs.String("geonames-tsv", "", "optional GeoNames cities15000 TSV file")
	unescoPriPath := fs.String("unesco-primary", "", "optional UNESCO UIS JSON file for primary net enrollment")
	unescoSecPath := fs.String("unesco-secondary", "", "optional UNESCO UIS JSON file for secondary net enrollment")
	unescoTerPath := fs.String("unesco-tertiary", "", "optional UNESCO UIS JSON file for tertiary enrollment")
	whoLEPath := fs.String("who-le", "", "optional WHO GHO OData JSON file for life expectancy")
	iloChildPath := fs.String("ilostat-child-labour", "", "optional ILOSTAT CSV file for child labour prevalence")
	usgsPath := fs.String("usgs-quakes", "", "optional legacy iso3/mag USGS earthquake CSV file")
	usgsCatalogPath := fs.String("usgs-catalog", "", "optional spatial USGS FDSN earthquake CSV (latitude,longitude,mag)")
	unodcPath := fs.String("unodc-homicide", "", "optional UNODC intentional homicide CSV file")
	iloInformalPath := fs.String("ilostat-informal", "", "optional ILOSTAT informal employment CSV file")
	wriFloodPath := fs.String("wri-flood", "", "optional WRI Aqueduct flood exceedance CSV file")
	noaaCyclonePath := fs.String("noaa-ibtracs", "", "optional NOAA IBTrACS tropical cyclone track CSV file")
	noaaTsunamiPath := fs.String("noaa-tsunami", "", "optional NOAA NCEI coastal tsunami run-up CSV file")
	tiCPIPath := fs.String("ti-cpi", "", "optional Transparency International CPI CSV file")
	unWPPQXPath := fs.String("un-wpp-qx", "", "optional UN WPP 2024 abridged life-table q_x CSV file")
	unWPPASFRPath := fs.String("un-wpp-asfr", "", "optional UN WPP 2024 7-bin ASFR CSV file")
	applyEmpiricalV220 := fs.Bool("apply-v220-empirical", false, "apply v2.2.0 empirical city/demographic/historical/estate refinements")
	packsDir := fs.String("packs-dir", "", "optional packs directory for strict zero-drift sync check")
	strictSync := fs.Bool("strict-sync", true, "enforce packs.CheckWithWorldData zero-drift guard when no overrides supplied")
	verify := fs.Bool("verify", true, "re-open generated worlddata.sqlite in immutable mode and assert v3 invariants")
	allowNonCommercial := fs.Bool("non-commercial-research", false, "opt-in gate required when using legacy non-commercial research override flags")
	worldMapGeoJSON := fs.String("world-map-geojson", "", "optional Natural Earth 110m Admin-0 GeoJSON path to regenerate offline WebUI world_geo_data.js")
	worldMapOut := fs.String("world-map-out", "internal/webui/assets/js/world_geo_data.js", "output JS path for -world-map-geojson")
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

	if !*allowNonCommercial && (*bisRatesPath != "" || *unescoPriPath != "" || *unescoSecPath != "" ||
		*unescoTerPath != "" || *whoLEPath != "" || *unodcPath != "") {
		_, _ = fmt.Fprintln(out, "error: legacy non-commercial research override flags (--bis-rates, --unesco-*, --who-le, --unodc-homicide) require explicit --non-commercial-research opt-in")
		return 2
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

	hasOverrides := *wbGDPPath != "" || *wbCPIPath != "" || *wbUnempPath != "" || *bisRatesPath != "" ||
		*owidPath != "" || *geoNamesPath != "" || *unescoPriPath != "" || *unescoSecPath != "" ||
		*unescoTerPath != "" || *whoLEPath != "" || *iloChildPath != "" || *usgsPath != "" ||
		*usgsCatalogPath != "" || *unodcPath != "" || *iloInformalPath != "" || *wriFloodPath != "" ||
		*noaaCyclonePath != "" || *noaaTsunamiPath != "" || *tiCPIPath != "" ||
		*unWPPQXPath != "" || *unWPPASFRPath != "" || *applyEmpiricalV220

	var wbGDP, wbCPI, wbUnemp, bisRates map[string]float64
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
	if *bisRatesPath != "" {
		if bisRates, err = parseFile(*bisRatesPath, ParseBISPolicyCSV); err != nil {
			_, _ = fmt.Fprintf(out, "bis-rates error: %v\n", err)
			return 1
		}
	}
	merged := MergeCountryOverrides(countries, wbGDP, wbCPI, wbUnemp, bisRates)

	var uPri, uSec, uTer, whoLE, iloChild, usgsSeis map[string]float64
	if *unescoPriPath != "" {
		if uPri, err = parseFile(*unescoPriPath, ParseUNESCOUISJSON); err != nil {
			_, _ = fmt.Fprintf(out, "unesco-primary error: %v\n", err)
			return 1
		}
	}
	if *unescoSecPath != "" {
		if uSec, err = parseFile(*unescoSecPath, ParseUNESCOUISJSON); err != nil {
			_, _ = fmt.Fprintf(out, "unesco-secondary error: %v\n", err)
			return 1
		}
	}
	if *unescoTerPath != "" {
		if uTer, err = parseFile(*unescoTerPath, ParseUNESCOUISJSON); err != nil {
			_, _ = fmt.Fprintf(out, "unesco-tertiary error: %v\n", err)
			return 1
		}
	}
	if *whoLEPath != "" {
		if whoLE, err = parseFile(*whoLEPath, ParseWHOGHOJSON); err != nil {
			_, _ = fmt.Fprintf(out, "who-le error: %v\n", err)
			return 1
		}
	}
	if *iloChildPath != "" {
		if iloChild, err = parseFile(*iloChildPath, ParseILOSTATCSV); err != nil {
			_, _ = fmt.Fprintf(out, "ilostat-child-labour error: %v\n", err)
			return 1
		}
	}
	if *usgsPath != "" {
		if usgsSeis, err = parseFile(*usgsPath, ParseUSGSEarthquakeCSV); err != nil {
			_, _ = fmt.Fprintf(out, "usgs-quakes error: %v\n", err)
			return 1
		}
	}
	merged += MergeV04Overrides(countries, uPri, uSec, uTer, whoLE, iloChild, usgsSeis)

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

	var unodcHom, iloInformal, tiCPI, wriFlood map[string]float64
	var usgsCat, noaaCyclones, noaaTsunami []GeoHazardEvent
	if *unodcPath != "" {
		if unodcHom, err = parseFile(*unodcPath, ParseUNODCHomicideCSV); err != nil {
			_, _ = fmt.Fprintf(out, "unodc-homicide error: %v\n", err)
			return 1
		}
	}
	if *iloInformalPath != "" {
		if iloInformal, err = parseFile(*iloInformalPath, ParseILOSTATInformalCSV); err != nil {
			_, _ = fmt.Fprintf(out, "ilostat-informal error: %v\n", err)
			return 1
		}
	}
	if *tiCPIPath != "" {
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
	merged += MergeV3Overrides(countries, cities, unodcHom, iloInformal, tiCPI, wriFlood, usgsCat, noaaCyclones)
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

	if *owidPath != "" {
		extraHist, err := parseFile(*owidPath, ParseOWIDHistoricalCSV)
		if err != nil {
			_, _ = fmt.Fprintf(out, "owid-csv error: %v\n", err)
			return 1
		}
		knownC := make(map[string]bool, len(countries))
		for _, c := range countries {
			knownC[c.ISO3] = true
		}
		histIdx := make(map[string]int, len(hist))
		for i, h := range hist {
			histIdx[fmt.Sprintf("%s:%d", h.CountryISO3, h.Year)] = i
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

	if *applyEmpiricalV220 {
		ApplyEmpiricalV220Refinements(countries, cities, hist)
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
		_, _ = fmt.Fprintf(out, "canonical world YAML emitted to %s (countries=%d cities=%d historical=%d)\n",
			*emitYAMLDir, len(bundle.Countries), len(bundle.Cities), len(hist))
		if *outPath == "" {
			return 0
		}
	}

	ctx := context.Background()
	if err := storage.WriteWorldDataSQLiteV3(ctx, *outPath, bundle); err != nil {
		_, _ = fmt.Fprintf(out, "write worlddata v3 error: %v\n", err)
		return 1
	}

	if *verify {
		if err := verifyWorldDataArtifact(ctx, *outPath, *packsDir, *strictSync && !hasOverrides); err != nil {
			_, _ = fmt.Fprintf(out, "verify failed: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(out, "worlddata v3 built: %s (countries=%d cities=%d historical=%d merged_overrides=%d digest=%s)\n",
			*outPath, len(bundle.Countries), len(bundle.Cities), len(hist), merged, bundle.SchemaDigest[:16])
	}
	return 0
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
