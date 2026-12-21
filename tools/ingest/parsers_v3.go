package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"birthseed/internal/storage"
)

func parseKeyedFloatCSV(r io.Reader, label string, keyCols, timeCols, valCols []string, normalizeISO bool) (map[string]float64, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read %s header: %w", label, err)
	}
	keyIdx, timeIdx, valIdx := -1, -1, -1
	matchCol := func(h string, cands []string) bool {
		low := strings.ToLower(strings.TrimSpace(h))
		for _, cand := range cands {
			if low == cand {
				return true
			}
		}
		return false
	}
	for i, h := range header {
		switch {
		case keyIdx < 0 && matchCol(h, keyCols):
			keyIdx = i
		case timeIdx < 0 && matchCol(h, timeCols):
			timeIdx = i
		case valIdx < 0 && matchCol(h, valCols):
			valIdx = i
		}
	}
	if keyIdx < 0 || valIdx < 0 {
		return nil, fmt.Errorf("%s missing required key or value column", label)
	}

	latest := make(map[string]string)
	out := make(map[string]float64)
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read %s row: %w", label, err)
		}
		if keyIdx >= len(rec) || valIdx >= len(rec) {
			continue
		}
		k := strings.TrimSpace(rec[keyIdx])
		if normalizeISO {
			k = iso2ToISO3(k)
			if len(k) != 3 {
				continue
			}
		}
		if k == "" {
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
		if prev, ok := latest[k]; !ok || tp >= prev {
			latest[k] = tp
			out[k] = v
		}
	}
	return out, nil
}

// ParseUNODCHomicideCSV parses UNODC Data Portal aggregate intentional homicide per 100k CSV indicators.
func ParseUNODCHomicideCSV(r io.Reader) (map[string]float64, error) {
	return parseKeyedFloatCSV(
		r,
		"unodc homicide csv",
		[]string{"iso3_code", "iso3", "ref_area", "country"},
		[]string{"year", "time_period", "time"},
		[]string{"value", "obs_value", "rate", "homicide_rate_per_100k"},
		true,
	)
}

// ParseILOSTATInformalCSV parses ILOSTAT informal employment share CSV (normalized to [0, 1]).
func ParseILOSTATInformalCSV(r io.Reader) (map[string]float64, error) {
	raw, err := ParseILOSTATCSV(r)
	if err != nil {
		return nil, err
	}
	for k, v := range raw {
		if v > 1.0 {
			v /= 100.0
		}
		raw[k] = clampVal(v, 0.02, 0.96)
	}
	return raw, nil
}

// ParseTICPICSV parses Transparency International Corruption Perceptions Index CSV (0..100).
func ParseTICPICSV(r io.Reader) (map[string]float64, error) {
	return parseKeyedFloatCSV(
		r,
		"ti cpi csv",
		[]string{"iso3", "country", "ref_area"},
		[]string{"year", "time"},
		[]string{"cpi score", "cpi_score", "score", "value", "corruption_index"},
		true,
	)
}

// ParseWRIFloodCSV parses WRI Aqueduct city/country annualized flood probability CSV (`city_id` or `iso3`).
func ParseWRIFloodCSV(r io.Reader) (map[string]float64, error) {
	return parseKeyedFloatCSV(
		r,
		"wri flood csv",
		[]string{"city_id", "id", "iso3"},
		[]string{"year", "time"},
		[]string{"flood_annual_prob", "prob", "value"},
		false,
	)
}

// ParseNOAAIBTrACSCSV parses NOAA IBTrACS best-track storm CSV rows (`LAT`, `LON`, `WMO_WIND` / `USA_WIND`)
// retaining Cat 1+ (sustained wind >= 64 kt) tropical cyclone track positions.
func ParseNOAAIBTrACSCSV(r io.Reader) ([]GeoHazardEvent, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read noaa ibtracs header: %w", err)
	}
	latIdx, lonIdx, windIdx := -1, -1, -1
	for i, h := range header {
		col := strings.ToUpper(strings.TrimSpace(h))
		switch col {
		case "LAT", "LATITUDE":
			latIdx = i
		case "LON", "LONGITUDE":
			lonIdx = i
		case "WMO_WIND", "USA_WIND", "WIND", "WIND_KT":
			if windIdx < 0 {
				windIdx = i
			}
		}
	}
	if latIdx < 0 || lonIdx < 0 || windIdx < 0 {
		return nil, fmt.Errorf("noaa ibtracs csv missing LAT, LON, or WIND column")
	}

	var events []GeoHazardEvent
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read noaa ibtracs row: %w", err)
		}
		if latIdx >= len(rec) || lonIdx >= len(rec) || windIdx >= len(rec) {
			continue
		}
		lat, err1 := strconv.ParseFloat(strings.TrimSpace(rec[latIdx]), 64)
		lon, err2 := strconv.ParseFloat(strings.TrimSpace(rec[lonIdx]), 64)
		wind, err3 := strconv.ParseFloat(strings.TrimSpace(rec[windIdx]), 64)
		if err1 != nil || err2 != nil || err3 != nil || wind < 64.0 ||
			lat < -90 || lat > 90 || lon < -180 || lon > 180 {
			continue
		}
		events = append(events, GeoHazardEvent{Lat: lat, Lon: lon, Intensity: wind})
	}
	return events, nil
}

// ApplyCityCycloneCatalog computes annualized Cat 1+ strike probability via 200 km Haversine track matching.
func ApplyCityCycloneCatalog(cities []storage.WorldCityRecord, events []GeoHazardEvent, yearsSpan float64) int {
	if len(events) == 0 {
		return 0
	}
	if yearsSpan <= 0 {
		yearsSpan = 40.0
	}
	updated := 0
	for i := range cities {
		hits := 0.0
		for _, ev := range events {
			if d := haversineKm(cities[i].Latitude, cities[i].Longitude, ev.Lat, ev.Lon); d <= 200.0 {
				hits += math.Exp(-d/110.0) * clampVal(ev.Intensity/75.0, 0.85, 2.2)
			}
		}
		if hits > 0 {
			annualRate := (hits * 0.25) / yearsSpan
			cities[i].CycloneAnnualProb = math.Round(clampVal(1.0-math.Exp(-annualRate), 0.002, 0.30)*10000) / 10000
			updated++
		} else if len(events) >= 20 {
			cities[i].CycloneAnnualProb = 0.0
		}
	}
	return updated
}

// MergeV3Overrides applies v3 open-data overrides (UNODC homicide, ILOSTAT informal employment,
// TI CPI, WRI Aqueduct flood probs, spatial USGS earthquakes, and NOAA IBTrACS cyclone tracks).
func MergeV3Overrides(
	countries []storage.WorldCountryRecord,
	cities []storage.WorldCityRecord,
	unodcHomicide, iloInformal, tiCPI, wriFlood map[string]float64,
	usgsCatalog, ibtracsEvents []GeoHazardEvent,
) int {
	updated := 0
	for i := range countries {
		iso := countries[i].ISO3
		touched := false
		if v, ok := unodcHomicide[iso]; ok && v > 0 {
			countries[i].HomicideRatePer100K = clampVal(v, 0.05, 80.0)
			countries[i].CrimeRatePer100K = countries[i].HomicideRatePer100K
			touched = true
		}
		if v, ok := iloInformal[iso]; ok && v >= 0 {
			countries[i].InformalEmpRate = clampVal(v, 0.02, 0.96)
			touched = true
		}
		if v, ok := tiCPI[iso]; ok && v >= 0 && v <= 100 {
			countries[i].CorruptionIndex = clampVal(v, 5.0, 99.0)
			touched = true
		}
		if touched {
			updated++
		}
	}

	if len(wriFlood) > 0 {
		for i := range cities {
			if p, ok := wriFlood[cities[i].ID]; ok {
				cities[i].FloodAnnualProb = clampVal(p, 0.0, 0.50)
				updated++
			} else if p, ok := wriFlood[cities[i].CountryISO3]; ok {
				cities[i].FloodAnnualProb = clampVal(p, 0.0, 0.50)
				updated++
			}
		}
	}
	updated += ApplyCitySeismicCatalog(cities, usgsCatalog, 30.0)
	updated += ApplyCityCycloneCatalog(cities, ibtracsEvents, 40.0)
	return updated
}
