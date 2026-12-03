package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"worldline/internal/storage"
)

// ParseWorldBankJSON parses World Bank Open Data API v2 paginated JSON ([meta, rows])
// returning the latest non-null numeric value per ISO3 country code.
func ParseWorldBankJSON(r io.Reader) (map[string]float64, error) {
	var raw []json.RawMessage
	if err := json.NewDecoder(r).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode worldbank json: %w", err)
	}
	if len(raw) < 2 {
		return nil, fmt.Errorf("worldbank payload missing data array")
	}
	type wbRow struct {
		ISO3  string   `json:"countryiso3code"`
		Date  string   `json:"date"`
		Value *float64 `json:"value"`
	}
	var rows []wbRow
	if err := json.Unmarshal(raw[1], &rows); err != nil {
		return nil, fmt.Errorf("unmarshal worldbank rows: %w", err)
	}
	latestYear := make(map[string]int, len(rows))
	out := make(map[string]float64, len(rows))
	for _, row := range rows {
		iso := strings.ToUpper(strings.TrimSpace(row.ISO3))
		if len(iso) != 3 || row.Value == nil || math.IsNaN(*row.Value) || math.IsInf(*row.Value, 0) {
			continue
		}
		yr, _ := strconv.Atoi(strings.TrimSpace(row.Date))
		if prevYr, ok := latestYear[iso]; !ok || yr >= prevYr {
			latestYear[iso] = yr
			out[iso] = *row.Value
		}
	}
	return out, nil
}

// ParseBISPolicyCSV parses BIS Open Data SDMX CSV (WS_CBPOL) returning the latest policy rate (as decimal, e.g. 0.045) per ISO2/ISO3 code.
func ParseBISPolicyCSV(r io.Reader) (map[string]float64, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read bis csv header: %w", err)
	}
	refIdx, timeIdx, valIdx := -1, -1, -1
	for i, h := range header {
		col := strings.ToUpper(strings.TrimSpace(h))
		switch col {
		case "REF_AREA", "ISO3", "COUNTRY":
			refIdx = i
		case "TIME_PERIOD", "DATE":
			timeIdx = i
		case "OBS_VALUE", "VALUE":
			valIdx = i
		}
	}
	if refIdx < 0 || valIdx < 0 {
		return nil, fmt.Errorf("bis csv missing REF_AREA or OBS_VALUE column")
	}

	latestTime := make(map[string]string)
	out := make(map[string]float64)
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read bis csv row: %w", err)
		}
		if refIdx >= len(rec) || valIdx >= len(rec) {
			continue
		}
		code := iso2ToISO3(strings.ToUpper(strings.TrimSpace(rec[refIdx])))
		if len(code) != 3 {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(rec[valIdx]), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		// BIS reports percentage points (e.g. 4.50 -> 0.045).
		if v > 1.0 {
			v /= 100.0
		}
		tp := ""
		if timeIdx >= 0 && timeIdx < len(rec) {
			tp = strings.TrimSpace(rec[timeIdx])
		}
		if prev, ok := latestTime[code]; !ok || tp >= prev {
			latestTime[code] = tp
			out[code] = v
		}
	}
	return out, nil
}

// ParseOWIDHistoricalCSV parses Our World in Data / Maddison historical series CSV
// expecting columns Code (ISO3), Year, GDPPerCapita, LifeExpectancy, CleanEnergyShare.
func ParseOWIDHistoricalCSV(r io.Reader) ([]storage.HistoricalSeriesPoint, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read owid csv header: %w", err)
	}
	codeIdx, yrIdx, gdpIdx, leIdx, cleanIdx := -1, -1, -1, -1, -1
	for i, h := range header {
		col := strings.ToLower(strings.TrimSpace(h))
		switch {
		case col == "code" || col == "iso3":
			codeIdx = i
		case col == "year":
			yrIdx = i
		case strings.Contains(col, "gdp"):
			gdpIdx = i
		case strings.Contains(col, "life"):
			leIdx = i
		case strings.Contains(col, "clean") || strings.Contains(col, "energy"):
			cleanIdx = i
		}
	}
	if codeIdx < 0 || yrIdx < 0 || gdpIdx < 0 {
		return nil, fmt.Errorf("owid csv missing required Code/Year/GDP columns")
	}

	var pts []storage.HistoricalSeriesPoint
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read owid csv row: %w", err)
		}
		if codeIdx >= len(rec) || yrIdx >= len(rec) || gdpIdx >= len(rec) {
			continue
		}
		iso := strings.ToUpper(strings.TrimSpace(rec[codeIdx]))
		if len(iso) != 3 {
			continue
		}
		yr, err1 := strconv.Atoi(strings.TrimSpace(rec[yrIdx]))
		gdp, err2 := strconv.ParseFloat(strings.TrimSpace(rec[gdpIdx]), 64)
		if err1 != nil || err2 != nil || yr < 1800 || gdp <= 0 {
			continue
		}
		le := 70.0
		if leIdx >= 0 && leIdx < len(rec) {
			if parsed, err := strconv.ParseFloat(strings.TrimSpace(rec[leIdx]), 64); err == nil && parsed > 20 {
				le = parsed
			}
		}
		clean := 0.15
		if cleanIdx >= 0 && cleanIdx < len(rec) {
			if parsed, err := strconv.ParseFloat(strings.TrimSpace(rec[cleanIdx]), 64); err == nil && parsed >= 0 {
				if parsed > 1.0 {
					parsed /= 100.0
				}
				clean = parsed
			}
		}
		pts = append(pts, storage.HistoricalSeriesPoint{
			CountryISO3:      iso,
			Year:             yr,
			GDPPerCapitaUSD:  gdp,
			LifeExpectancy:   le,
			EnergyCleanShare: clean,
		})
	}
	return pts, nil
}

// ParseGeoNamesCitiesTSV parses standard GeoNames cities15000.txt tab-separated lines
// (id, name, asciiname, altnames, lat, lon, fclass, fcode, cc2, cc2alt, a1..a4, pop, elev, dem, tz, mod).
func ParseGeoNamesCitiesTSV(r io.Reader, minPop int64) ([]storage.WorldCityRecord, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	var out []storage.WorldCityRecord
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) < 15 {
			continue
		}
		pop, err := strconv.ParseInt(strings.TrimSpace(cols[14]), 10, 64)
		if err != nil || pop < minPop {
			continue
		}
		iso3 := iso2ToISO3(strings.ToUpper(strings.TrimSpace(cols[8])))
		if len(iso3) != 3 {
			continue
		}
		name := strings.TrimSpace(cols[2])
		if name == "" {
			name = strings.TrimSpace(cols[1])
		}
		lat, _ := strconv.ParseFloat(strings.TrimSpace(cols[4]), 64)
		lon, _ := strconv.ParseFloat(strings.TrimSpace(cols[5]), 64)
		tz := int(math.Round(lon / 15.0))
		if tz < -12 {
			tz = -12
		}
		if tz > 14 {
			tz = 14
		}
		out = append(out, storage.WorldCityRecord{
			ID:               fmt.Sprintf("geonames:%s:%s", strings.ToLower(iso3), strings.TrimSpace(cols[0])),
			CountryISO3:      iso3,
			NameEN:           name,
			NameRU:           name,
			Population:       pop,
			Latitude:         lat,
			Longitude:        lon,
			TZOffset:         tz,
			MedianFormalWage: 250_000,
			CostOfLivingMult: 1.0,
			PropertyIndex:    1.0,
			RentIndex:        1.0,
			MonthlyDepthUSD:  maxInt64(25_000_000, pop*50),
			IsCapital:        strings.TrimSpace(cols[7]) == "PPLC",
		})
	}
	return out, sc.Err()
}

// MergeCountryOverrides overlays parsed World Bank & BIS series onto baseline country records with safe bounds.
func MergeCountryOverrides(
	countries []storage.WorldCountryRecord,
	wbGDPPC, wbCPI, wbUnemp, bisRates map[string]float64,
) int {
	updated := 0
	for i := range countries {
		iso := countries[i].ISO3
		changed := false
		if v, ok := wbGDPPC[iso]; ok && v >= 200 && v <= 250_000 {
			countries[i].GDPPerCapitaUSD = v
			changed = true
		}
		if v, ok := wbCPI[iso]; ok && v >= -0.10 && v <= 100.0 {
			if math.Abs(v) > 1.0 {
				v /= 100.0
			}
			countries[i].InitInflation = clampVal(v, -0.05, 0.80)
			changed = true
		}
		if v, ok := wbUnemp[iso]; ok && v >= 0 && v <= 60.0 {
			if v > 1.0 {
				v /= 100.0
			}
			countries[i].InitUnemployment = clampVal(v, 0.01, 0.45)
			changed = true
		}
		if v, ok := bisRates[iso]; ok && v >= -0.01 && v <= 0.65 {
			countries[i].InitPolicyRate = clampVal(v, 0.0, 0.60)
			changed = true
		}
		if changed {
			updated++
		}
	}
	return updated
}

func iso2ToISO3(code string) string {
	if len(code) == 3 {
		return code
	}
	m := map[string]string{
		"US": "USA", "DE": "DEU", "JP": "JPN", "SG": "SGP", "TR": "TUR", "NG": "NGA",
		"GB": "GBR", "FR": "FRA", "CN": "CHN", "IN": "IND", "BR": "BRA", "CA": "CAN",
		"AU": "AUS", "KR": "KOR", "CH": "CHE", "NL": "NLD", "SE": "SWE", "NO": "NOR",
		"PL": "POL", "ES": "ESP", "IT": "ITA", "MX": "MEX", "ID": "IDN", "VN": "VNM",
		"TH": "THA", "MY": "MYS", "PH": "PHL", "AE": "ARE", "SA": "SAU", "IL": "ISR",
		"EG": "EGY", "ZA": "ZAF", "KE": "KEN", "RS": "SRB", "UA": "UKR", "RO": "ROU",
		"CZ": "CZE", "HU": "HUN", "GR": "GRC", "PT": "PRT", "AT": "AUT", "BE": "BEL",
		"IE": "IRL", "FI": "FIN", "DK": "DNK", "NZ": "NZL", "TW": "TWN", "HK": "HKG",
		"AR": "ARG", "CL": "CHL", "CO": "COL", "PE": "PER", "KZ": "KAZ", "GE": "GEO",
	}
	return m[code]
}

func clampVal(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
