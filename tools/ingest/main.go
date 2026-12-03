package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"worldline/internal/storage"
)

func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("ingest", flag.ContinueOnError)
	fs.SetOutput(out)
	outPath := fs.String("out", "worlddata.sqlite", "output path for immutable worlddata.sqlite")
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
	usgsPath := fs.String("usgs-quakes", "", "optional USGS earthquake catalog CSV file for seismic hazard")
	verify := fs.Bool("verify", true, "re-open generated worlddata.sqlite in immutable mode and assert bounds")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	countries, cities, hist, attrs := storage.DefaultFullEarthDataset()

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
		seenHist := make(map[string]bool, len(hist))
		for _, h := range hist {
			seenHist[fmt.Sprintf("%s:%d", h.CountryISO3, h.Year)] = true
		}
		for _, h := range extraHist {
			k := fmt.Sprintf("%s:%d", h.CountryISO3, h.Year)
			if knownC[h.CountryISO3] && !seenHist[k] {
				seenHist[k] = true
				hist = append(hist, h)
			}
		}
	}

	if *geoNamesPath != "" {
		extraCities, err := parseFile(*geoNamesPath, func(r io.Reader) ([]storage.WorldCityRecord, error) {
			return ParseGeoNamesCitiesTSV(r, 100_000)
		})
		if err != nil {
			_, _ = fmt.Fprintf(out, "geonames-tsv error: %v\n", err)
			return 1
		}
		knownC := make(map[string]bool, len(countries))
		for _, c := range countries {
			knownC[c.ISO3] = true
		}
		seenID := make(map[string]bool, len(cities))
		for _, ci := range cities {
			seenID[ci.ID] = true
		}
		for _, ci := range extraCities {
			if knownC[ci.CountryISO3] && !seenID[ci.ID] {
				seenID[ci.ID] = true
				cities = append(cities, ci)
			}
		}
	}

	ctx := context.Background()
	if err := storage.WriteWorldDataSQLite(ctx, *outPath, countries, cities, hist, attrs); err != nil {
		_, _ = fmt.Fprintf(out, "write worlddata error: %v\n", err)
		return 1
	}

	if *verify {
		store, err := storage.OpenWorldDataStore(ctx, *outPath)
		if err != nil {
			_, _ = fmt.Fprintf(out, "verify open error: %v\n", err)
			return 1
		}
		defer func() { _ = store.Close() }()
		cCnt, cityCnt, err := store.Counts(ctx)
		if err != nil {
			_, _ = fmt.Fprintf(out, "verify counts error: %v\n", err)
			return 1
		}
		if cCnt < 170 || cityCnt < 1000 {
			_, _ = fmt.Fprintf(out, "verify failed: expected >=170 countries & >=1000 cities, got %d / %d\n", cCnt, cityCnt)
			return 1
		}
		_, _ = fmt.Fprintf(out, "worlddata built: %s (countries=%d cities=%d historical=%d merged_overrides=%d)\n",
			*outPath, cCnt, cityCnt, len(hist), merged)
	}
	return 0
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
