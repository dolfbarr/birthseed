package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"birthseed/internal/storage"
)

// BLSOccupationBand holds empirical 10th/50th/90th percentile annual wages (USD)
// parsed from U.S. Bureau of Labor Statistics OEWS CSV dumps.
type BLSOccupationBand struct {
	Code        string
	Title       string
	P10Annual   float64
	Median      float64
	P90Annual   float64
	P90ToMedian float64
}

// ParseUNESCOUISJSON parses UNESCO Institute for Statistics (UIS) API JSON responses
// (`{"records":[{"geoUnit":"DEU","year":2024,"value":99.1}, ...]}`) returning the latest
// normalized [0, 1] rate per ISO3 country code.
func ParseUNESCOUISJSON(r io.Reader) (map[string]float64, error) {
	type uisRow struct {
		GeoUnit string   `json:"geoUnit"`
		Year    int      `json:"year"`
		Value   *float64 `json:"value"`
	}
	var payload struct {
		Records []uisRow `json:"records"`
	}
	if err := json.NewDecoder(r).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode unesco uis json: %w", err)
	}
	latestYear := make(map[string]int, len(payload.Records))
	out := make(map[string]float64, len(payload.Records))
	for _, row := range payload.Records {
		iso := strings.ToUpper(strings.TrimSpace(row.GeoUnit))
		if len(iso) != 3 || row.Value == nil || math.IsNaN(*row.Value) || math.IsInf(*row.Value, 0) {
			continue
		}
		v := *row.Value
		if v > 1.0 {
			v /= 100.0
		}
		if v < 0 {
			continue
		}
		if prevYr, ok := latestYear[iso]; !ok || row.Year >= prevYr {
			latestYear[iso] = row.Year
			out[iso] = clampVal(v, 0.0, 1.0)
		}
	}
	return out, nil
}

// ParseWHOGHOJSON parses WHO Global Health Observatory OData API JSON responses
// (`{"value":[{"SpatialDim":"JPN","TimeDim":2023,"NumericValue":84.5}, ...]}`) returning the
// latest numeric value per ISO3 country code.
func ParseWHOGHOJSON(r io.Reader) (map[string]float64, error) {
	type ghoRow struct {
		SpatialDim   string   `json:"SpatialDim"`
		TimeDim      int      `json:"TimeDim"`
		NumericValue *float64 `json:"NumericValue"`
	}
	var payload struct {
		Value []ghoRow `json:"value"`
	}
	if err := json.NewDecoder(r).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode who gho json: %w", err)
	}
	latestYear := make(map[string]int, len(payload.Value))
	out := make(map[string]float64, len(payload.Value))
	for _, row := range payload.Value {
		iso := strings.ToUpper(strings.TrimSpace(row.SpatialDim))
		if len(iso) != 3 || row.NumericValue == nil || math.IsNaN(*row.NumericValue) || math.IsInf(*row.NumericValue, 0) {
			continue
		}
		if prevYr, ok := latestYear[iso]; !ok || row.TimeDim >= prevYr {
			latestYear[iso] = row.TimeDim
			out[iso] = *row.NumericValue
		}
	}
	return out, nil
}

// ParseILOSTATCSV parses ILOSTAT bulk CSV tables (e.g. Child Labour or SDG 8.5.1 earnings)
// expecting ref_area, time, and obs_value columns; returns the latest observation per ISO3 code.
func ParseILOSTATCSV(r io.Reader) (map[string]float64, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read ilostat csv header: %w", err)
	}
	refIdx, timeIdx, valIdx := -1, -1, -1
	for i, h := range header {
		col := strings.ToLower(strings.TrimSpace(h))
		switch col {
		case "ref_area", "iso3":
			refIdx = i
		case "time", "time_period", "year":
			timeIdx = i
		case "obs_value", "value":
			valIdx = i
		}
	}
	if refIdx < 0 || valIdx < 0 {
		return nil, fmt.Errorf("ilostat csv missing ref_area or obs_value column")
	}

	latestTime := make(map[string]string)
	out := make(map[string]float64)
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read ilostat csv row: %w", err)
		}
		if refIdx >= len(rec) || valIdx >= len(rec) {
			continue
		}
		iso := iso2ToISO3(strings.ToUpper(strings.TrimSpace(rec[refIdx])))
		if len(iso) != 3 {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(rec[valIdx]), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		tp := ""
		if timeIdx >= 0 && timeIdx < len(rec) {
			tp = strings.TrimSpace(rec[timeIdx])
		}
		if prev, ok := latestTime[iso]; !ok || tp >= prev {
			latestTime[iso] = tp
			out[iso] = v
		}
	}
	return out, nil
}

// ParseBLSOEWSCsv parses U.S. BLS OEWS occupation wage CSV rows (`OCC_CODE`, `OCC_TITLE`, `A_PCT10`, `A_MEDIAN`, `A_PCT90`)
// and computes empirical P90/Median ceiling multipliers for career-ladder calibration.
func ParseBLSOEWSCsv(r io.Reader) (map[string]BLSOccupationBand, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read bls oews header: %w", err)
	}
	codeIdx, titleIdx, p10Idx, medIdx, p90Idx := -1, -1, -1, -1, -1
	for i, h := range header {
		col := strings.ToUpper(strings.TrimSpace(h))
		switch col {
		case "OCC_CODE":
			codeIdx = i
		case "OCC_TITLE":
			titleIdx = i
		case "A_PCT10":
			p10Idx = i
		case "A_MEDIAN":
			medIdx = i
		case "A_PCT90":
			p90Idx = i
		}
	}
	if codeIdx < 0 || medIdx < 0 || p90Idx < 0 {
		return nil, fmt.Errorf("bls oews csv missing required OCC_CODE/A_MEDIAN/A_PCT90 columns")
	}

	out := make(map[string]BLSOccupationBand)
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read bls oews row: %w", err)
		}
		if codeIdx >= len(rec) || medIdx >= len(rec) || p90Idx >= len(rec) {
			continue
		}
		code := strings.TrimSpace(rec[codeIdx])
		med, err1 := parseDollarNumber(rec[medIdx])
		p90, err2 := parseDollarNumber(rec[p90Idx])
		if code == "" || err1 != nil || err2 != nil || med <= 0 || p90 <= 0 {
			continue
		}
		p10 := med * 0.60
		if p10Idx >= 0 && p10Idx < len(rec) {
			if parsed, err := parseDollarNumber(rec[p10Idx]); err == nil && parsed > 0 {
				p10 = parsed
			}
		}
		title := code
		if titleIdx >= 0 && titleIdx < len(rec) {
			title = strings.TrimSpace(rec[titleIdx])
		}
		out[code] = BLSOccupationBand{
			Code:        code,
			Title:       title,
			P10Annual:   p10,
			Median:      med,
			P90Annual:   p90,
			P90ToMedian: p90 / med,
		}
	}
	return out, nil
}

// ParseUSGSEarthquakeCSV parses USGS FDSN CSV catalogs (`latitude`, `longitude`, `mag`, optional `iso3`)
// aggregating significant M>=5.5 seismic events into normalized [0, 1] country hazard indices.
func ParseUSGSEarthquakeCSV(r io.Reader) (map[string]float64, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read usgs csv header: %w", err)
	}
	isoIdx, magIdx := -1, -1
	for i, h := range header {
		col := strings.ToLower(strings.TrimSpace(h))
		switch col {
		case "iso3", "country":
			isoIdx = i
		case "mag", "magnitude":
			magIdx = i
		}
	}
	if isoIdx < 0 || magIdx < 0 {
		return nil, fmt.Errorf("usgs csv missing iso3 or mag column")
	}

	energy := make(map[string]float64)
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read usgs csv row: %w", err)
		}
		if isoIdx >= len(rec) || magIdx >= len(rec) {
			continue
		}
		iso := iso2ToISO3(strings.ToUpper(strings.TrimSpace(rec[isoIdx])))
		if len(iso) != 3 {
			continue
		}
		mag, err := strconv.ParseFloat(strings.TrimSpace(rec[magIdx]), 64)
		if err != nil || mag < 5.5 {
			continue
		}
		// Weight M>=5.5 events progressively by magnitude above 5.0.
		energy[iso] += math.Pow(2.0, mag-5.5)
	}
	out := make(map[string]float64, len(energy))
	for iso, score := range energy {
		out[iso] = clampVal(1.0-math.Exp(-score/12.0), 0.05, 0.98)
	}
	return out, nil
}

// MergeV04Overrides overlays parsed UNESCO UIS, WHO GHO, ILOSTAT child labour, and USGS seismic
// datasets onto calibrated country rows with strict statistical bounds.
func MergeV04Overrides(
	countries []storage.WorldCountryRecord,
	unescoPrimary, unescoSecondary, unescoTertiary, whoLE, iloChildLabour, usgsSeismic map[string]float64,
) int {
	updated := 0
	for i := range countries {
		iso := countries[i].ISO3
		touched := false
		if v, ok := unescoPrimary[iso]; ok {
			countries[i].PrimaryEnrollRate = clampVal(v, 0.45, 0.995)
			touched = true
		}
		if v, ok := unescoSecondary[iso]; ok {
			countries[i].SecondaryEnrollRate = clampVal(v, 0.25, 0.99)
			touched = true
		}
		if v, ok := unescoTertiary[iso]; ok {
			countries[i].TertiaryEnrollRate = clampVal(v, 0.05, 0.95)
			touched = true
		}
		if v, ok := whoLE[iso]; ok && v >= 45 && v <= 92 {
			countries[i].LifeExpectancy = v
			countries[i].IllnessRiskMult = clampVal(1.0+(76.0-v)*0.045, 0.60, 2.35)
			touched = true
		}
		if v, ok := iloChildLabour[iso]; ok {
			if v > 1.0 {
				v /= 100.0
			}
			countries[i].ChildLabourRate = clampVal(v, 0.0, 0.45)
			touched = true
		}
		if v, ok := usgsSeismic[iso]; ok {
			countries[i].SeismicHazard = clampVal(v, 0.0, 0.98)
			touched = true
		}
		if touched {
			updated++
		}
	}
	return updated
}

func parseDollarNumber(raw string) (float64, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	cleaned = strings.TrimPrefix(cleaned, "$")
	return strconv.ParseFloat(cleaned, 64)
}

// GeoHazardEvent represents one spatially localized earthquake or tropical cyclone track point.
type GeoHazardEvent struct {
	Lat       float64
	Lon       float64
	Intensity float64 // Richter Mag for USGS earthquakes; Max sustained wind (kt) for NOAA IBTrACS
}

func haversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKm = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0
	rLat1 := lat1 * math.Pi / 180.0
	rLat2 := lat2 * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(rLat1)*math.Cos(rLat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(math.Max(0, 1.0-a)))
	return earthRadiusKm * c
}

// ParseUSGSEarthquakeCatalog parses standard raw USGS FDSN CSV catalogs (`latitude`, `longitude`, `mag`)
// extracting M>=5.5 spatial events for Haversine city-level Poisson seismic estimation.
func ParseUSGSEarthquakeCatalog(r io.Reader) ([]GeoHazardEvent, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read usgs catalog header: %w", err)
	}
	latIdx, lonIdx, magIdx := -1, -1, -1
	for i, h := range header {
		col := strings.ToLower(strings.TrimSpace(h))
		switch col {
		case "latitude", "lat":
			latIdx = i
		case "longitude", "lon", "lng":
			lonIdx = i
		case "mag", "magnitude":
			magIdx = i
		}
	}
	if latIdx < 0 || lonIdx < 0 || magIdx < 0 {
		return nil, fmt.Errorf("usgs catalog missing latitude, longitude, or mag column")
	}

	return readGeoHazardCSVRows(cr, latIdx, lonIdx, magIdx, 5.5, "read usgs catalog row")
}

func readGeoHazardCSVRows(cr *csv.Reader, latIdx, lonIdx, valIdx int, minIntensity float64, errPrefix string) ([]GeoHazardEvent, error) {
	var events []GeoHazardEvent
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", errPrefix, err)
		}
		if latIdx >= len(rec) || lonIdx >= len(rec) || valIdx >= len(rec) {
			continue
		}
		lat, err1 := strconv.ParseFloat(strings.TrimSpace(rec[latIdx]), 64)
		lon, err2 := strconv.ParseFloat(strings.TrimSpace(rec[lonIdx]), 64)
		val, err3 := strconv.ParseFloat(strings.TrimSpace(rec[valIdx]), 64)
		if err1 != nil || err2 != nil || err3 != nil || val < minIntensity ||
			lat < -90 || lat > 90 || lon < -180 || lon > 180 {
			continue
		}
		events = append(events, GeoHazardEvent{Lat: lat, Lon: lon, Intensity: val})
	}
	return events, nil
}

// ApplyCitySeismicCatalog projects spatially matched M>=5.5 USGS earthquakes onto cities within 250 km
// using exponential distance decay over yearsSpan to compute Poisson annualized SeismicAnnualProb.
func ApplyCitySeismicCatalog(cities []storage.WorldCityRecord, events []GeoHazardEvent, yearsSpan float64) int {
	if len(events) == 0 {
		return 0
	}
	if yearsSpan <= 0 {
		yearsSpan = 30.0
	}
	updated := 0
	for i := range cities {
		score := 0.0
		for _, ev := range events {
			d := haversineKm(cities[i].Latitude, cities[i].Longitude, ev.Lat, ev.Lon)
			if d <= 250.0 {
				score += math.Pow(2.0, ev.Intensity-5.5) * math.Exp(-d/120.0)
			}
		}
		if score > 0 {
			annualRate := (score * 0.18) / yearsSpan
			cities[i].SeismicAnnualProb = math.Round(clampVal(1.0-math.Exp(-annualRate), 0.001, 0.25)*10000) / 10000
			updated++
		}
	}
	return updated
}
