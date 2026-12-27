package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"birthseed/packs"
)

// Natural Earth projection constants (Savric et al., 2011).
const (
	neA0 = 0.8707
	neA1 = -0.131979
	neA2 = -0.013791
	neA3 = 0.003971
	neA4 = -0.001529

	neB0 = 1.007226
	neB1 = 0.015085
	neB2 = -0.044475
	neB3 = 0.028874
	neB4 = -0.005916

	worldMapViewW = 1000.0
	worldMapViewH = 490.0
	worldMapPadX  = 14.0
	worldMapPadY  = 12.0
)

func rawNaturalEarth(lonDeg, latDeg float64) (float64, float64) {
	lon := math.Max(-180, math.Min(180, lonDeg))
	lat := math.Max(-58, math.Min(84, latDeg))
	lam := lon * math.Pi / 180.0
	phi := lat * math.Pi / 180.0
	p2 := phi * phi
	p4 := p2 * p2
	x := lam * (neA0 + p2*(neA1+p2*(neA2+p4*(neA3+p2*neA4))))
	y := phi * (neB0 + p2*(neB1+p4*(neB2+p2*(neB3+p2*neB4))))
	return x, y
}

var (
	neXMax, _ = rawNaturalEarth(180, 0)
	_, neYTop = rawNaturalEarth(0, 84)
	_, neYBot = rawNaturalEarth(0, -58)
)

func projectNaturalEarth(lonDeg, latDeg float64) (float64, float64) {
	rx, ry := rawNaturalEarth(lonDeg, latDeg)
	sx := worldMapPadX + ((rx+neXMax)/(2*neXMax))*(worldMapViewW-2*worldMapPadX)
	sy := worldMapPadY + ((neYTop-ry)/(neYTop-neYBot))*(worldMapViewH-2*worldMapPadY)
	return sx, sy
}

func fmtCoord(v float64) string {
	r := math.Round(v*10) / 10
	s := strconv.FormatFloat(r, 'f', 1, 64)
	return strings.TrimSuffix(s, ".0")
}

type geoJSONCollection struct {
	Features []struct {
		Properties map[string]any `json:"properties"`
		Geometry   struct {
			Type        string          `json:"type"`
			Coordinates json.RawMessage `json:"coordinates"`
		} `json:"geometry"`
	} `json:"features"`
}

func normalizeNaturalEarthISO3(props map[string]any) string {
	overrides := map[string]string{
		"CYN": "CYP",
		"SOL": "SOM",
		"SDS": "SSD",
		"KOS": "XKX",
		"PSX": "PSE",
	}
	for _, key := range []string{"ISO_A3", "ISO_A3_EH", "ADM0_A3", "SOV_A3"} {
		raw, ok := props[key]
		if !ok || raw == nil {
			continue
		}
		val := strings.ToUpper(strings.TrimSpace(fmt.Sprint(raw)))
		if mapped, ok := overrides[val]; ok {
			return mapped
		}
		if len(val) == 3 && val != "-99" {
			allAlpha := true
			for i := 0; i < 3; i++ {
				if val[i] < 'A' || val[i] > 'Z' {
					allAlpha = false
					break
				}
			}
			if allAlpha {
				return val
			}
		}
	}
	return ""
}

type ringStats struct {
	path string
	area float64
	cx   float64
	cy   float64
}

func encodeProjectedRing(ring [][]float64) ringStats {
	type pt struct{ x, y float64 }
	pts := make([]pt, 0, len(ring))
	for _, c := range ring {
		if len(c) < 2 || c[1] < -58.5 {
			continue
		}
		x, y := projectNaturalEarth(c[0], c[1])
		rx := math.Round(x*10) / 10
		ry := math.Round(y*10) / 10
		if len(pts) == 0 || math.Abs(rx-pts[len(pts)-1].x) >= 0.6 || math.Abs(ry-pts[len(pts)-1].y) >= 0.6 {
			pts = append(pts, pt{x: rx, y: ry})
		}
	}
	if len(pts) > 1 && pts[0] == pts[len(pts)-1] {
		pts = pts[:len(pts)-1]
	}
	if len(pts) < 3 {
		return ringStats{}
	}
	var area2, cx, cy float64
	n := len(pts)
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		cross := pts[i].x*pts[j].y - pts[j].x*pts[i].y
		area2 += cross
		cx += (pts[i].x + pts[j].x) * cross
		cy += (pts[i].y + pts[j].y) * cross
	}
	area := math.Abs(area2) * 0.5
	if area < 0.25 || area2 == 0 {
		return ringStats{}
	}
	cx /= 3.0 * area2
	cy /= 3.0 * area2

	var sb strings.Builder
	sb.WriteString("M")
	sb.WriteString(fmtCoord(pts[0].x))
	sb.WriteString(",")
	sb.WriteString(fmtCoord(pts[0].y))
	for _, p := range pts[1:] {
		sb.WriteString("L")
		sb.WriteString(fmtCoord(p.x))
		sb.WriteString(",")
		sb.WriteString(fmtCoord(p.y))
	}
	sb.WriteString("Z")
	return ringStats{path: sb.String(), area: area, cx: cx, cy: cy}
}

func buildGlobeOutlinePath() string {
	var parts []string
	add := func(lon, lat float64) {
		x, y := projectNaturalEarth(lon, lat)
		parts = append(parts, fmtCoord(x)+","+fmtCoord(y))
	}
	for lon := -180; lon <= 180; lon += 10 {
		add(float64(lon), 84)
	}
	for lat := 84; lat >= -58; lat -= 4 {
		add(180, float64(lat))
	}
	for lon := 180; lon >= -180; lon -= 10 {
		add(float64(lon), -58)
	}
	for lat := -58; lat <= 84; lat += 4 {
		add(-180, float64(lat))
	}
	return "M" + strings.Join(parts, "L") + "Z"
}

func buildGraticulePaths() []string {
	var out []string
	for _, lat := range []float64{-30, 0, 30, 60} {
		var pts []string
		for lon := -180; lon <= 180; lon += 10 {
			x, y := projectNaturalEarth(float64(lon), lat)
			pts = append(pts, fmtCoord(x)+","+fmtCoord(y))
		}
		out = append(out, "M"+strings.Join(pts, "L"))
	}
	for _, lon := range []float64{-120, -60, 0, 60, 120} {
		var pts []string
		for lat := -58; lat <= 84; lat += 6 {
			x, y := projectNaturalEarth(lon, float64(lat))
			pts = append(pts, fmtCoord(x)+","+fmtCoord(y))
		}
		out = append(out, "M"+strings.Join(pts, "L"))
	}
	return out
}

func generateWorldMapGeoJS(geojsonPath, outJSPath string, out io.Writer) error {
	raw, err := os.ReadFile(geojsonPath) //nolint:gosec // CLI tool intentionally reads user-supplied GeoJSON path.
	if err != nil {
		return fmt.Errorf("read geojson %s: %w", geojsonPath, err)
	}
	var fc geoJSONCollection
	if err := json.Unmarshal(raw, &fc); err != nil {
		return fmt.Errorf("parse geojson: %w", err)
	}
	bundle, err := packs.LoadEmbeddedModern()
	if err != nil {
		return fmt.Errorf("load embedded modern pack: %w", err)
	}

	birthseedISOs := make(map[string]bool, len(bundle.WorldEarth.Countries))
	for _, c := range bundle.WorldEarth.Countries {
		birthseedISOs[c.ISO3] = true
	}
	type cityRank struct {
		isCap bool
		pop   int64
		lon   float64
		lat   float64
	}
	bestCity := make(map[string]cityRank, len(birthseedISOs))
	for _, ci := range bundle.WorldEarth.Cities {
		prev, ok := bestCity[ci.CountryISO3]
		if !ok || (ci.IsCapital && !prev.isCap) || (ci.IsCapital == prev.isCap && ci.Population > prev.pop) {
			bestCity[ci.CountryISO3] = cityRank{
				isCap: ci.IsCapital,
				pop:   ci.Population,
				lon:   ci.Longitude,
				lat:   ci.Latitude,
			}
		}
	}

	pathsByISO := make(map[string][]string, 190)
	bestRingByISO := make(map[string]ringStats, 190)

	for _, feat := range fc.Features {
		iso := normalizeNaturalEarthISO3(feat.Properties)
		if iso == "" || iso == "ATA" {
			continue
		}
		var polys [][][][]float64
		switch feat.Geometry.Type {
		case "Polygon":
			var p [][][]float64
			if err := json.Unmarshal(feat.Geometry.Coordinates, &p); err == nil {
				polys = append(polys, p)
			}
		case "MultiPolygon":
			_ = json.Unmarshal(feat.Geometry.Coordinates, &polys)
		}
		for _, poly := range polys {
			if len(poly) == 0 {
				continue
			}
			st := encodeProjectedRing(poly[0])
			if st.path == "" {
				continue
			}
			pathsByISO[iso] = append(pathsByISO[iso], st.path)
			if prev, ok := bestRingByISO[iso]; !ok || st.area > prev.area {
				bestRingByISO[iso] = st
			}
		}
	}

	mergedPaths := make(map[string]string, len(pathsByISO))
	for iso, parts := range pathsByISO {
		mergedPaths[iso] = strings.Join(parts, "")
	}

	allISOsMap := make(map[string]bool, len(birthseedISOs)+len(mergedPaths))
	for iso := range birthseedISOs {
		allISOsMap[iso] = true
	}
	for iso := range mergedPaths {
		allISOsMap[iso] = true
	}
	allISOs := make([]string, 0, len(allISOsMap))
	for iso := range allISOsMap {
		allISOs = append(allISOs, iso)
	}
	slices.Sort(allISOs)

	centroids := make(map[string][2]float64, len(allISOs))
	var smallISOs []string
	for _, iso := range allISOs {
		ring, hasRing := bestRingByISO[iso]
		city, hasCity := bestCity[iso]
		if hasCity {
			px, py := projectNaturalEarth(city.lon, city.lat)
			if hasRing && ring.area >= 120.0 {
				centroids[iso] = [2]float64{math.Round(ring.cx*10) / 10, math.Round(ring.cy*10) / 10}
			} else {
				centroids[iso] = [2]float64{math.Round(px*10) / 10, math.Round(py*10) / 10}
			}
		} else if hasRing {
			centroids[iso] = [2]float64{math.Round(ring.cx*10) / 10, math.Round(ring.cy*10) / 10}
		}
		if birthseedISOs[iso] && (!hasRing || ring.area < 8.0) {
			smallISOs = append(smallISOs, iso)
		}
	}

	var missing []string
	for iso := range birthseedISOs {
		if _, ok := centroids[iso]; !ok {
			missing = append(missing, iso)
		}
	}
	slices.Sort(missing)
	if len(missing) > 0 {
		return fmt.Errorf("missing projected centroids for Birthseed ISO3s: %v", missing)
	}

	globeJSON, _ := json.Marshal(buildGlobeOutlinePath())
	gratJSON, _ := json.Marshal(buildGraticulePaths())
	pathsJSON, _ := json.Marshal(mergedPaths)
	centroidsJSON, _ := json.Marshal(centroids)
	smallJSON, _ := json.Marshal(smallISOs)

	js := fmt.Sprintf(`// Auto-generated offline Natural Earth 110m Admin-0 Countries vector geometry (Public Domain / CC0).
// Regenerate via: go run ./tools/ingest -world-map-geojson ne_110m_admin_0_countries.geojson -world-map-out internal/webui/src/world_geo_data.ts
// Projection: Natural Earth (Savric et al., 2011), viewBox="0 0 1000 490", lat [-58, +84].
// Covers all %d Birthseed countries (%d polygons + %d microstate/island markers).

export const WORLD_MAP_WIDTH: number = 1000;
export const WORLD_MAP_HEIGHT: number = 490;

const NE_A0 = 0.8707;
const NE_A1 = -0.131979;
const NE_A2 = -0.013791;
const NE_A3 = 0.003971;
const NE_A4 = -0.001529;
const NE_B0 = 1.007226;
const NE_B1 = 0.015085;
const NE_B2 = -0.044475;
const NE_B3 = 0.028874;
const NE_B4 = -0.005916;
const NE_X_MAX = %.8f;
const NE_Y_TOP = %.8f;
const NE_Y_BOT = %.8f;

export function projectNaturalEarth(lonDeg: number, latDeg: number): [number, number] {
  const lon = Math.max(-180, Math.min(180, Number(lonDeg) || 0));
  const lat = Math.max(-58, Math.min(84, Number(latDeg) || 0));
  const lam = (lon * Math.PI) / 180;
  const phi = (lat * Math.PI) / 180;
  const p2 = phi * phi;
  const p4 = p2 * p2;
  const rx = lam * (NE_A0 + p2 * (NE_A1 + p2 * (NE_A2 + p4 * (NE_A3 + p2 * NE_A4))));
  const ry = phi * (NE_B0 + p2 * (NE_B1 + p4 * (NE_B2 + p2 * (NE_B3 + p2 * NE_B4))));
  const x = 14 + ((rx + NE_X_MAX) / (2 * NE_X_MAX)) * (WORLD_MAP_WIDTH - 28);
  const y = 12 + ((NE_Y_TOP - ry) / (NE_Y_TOP - NE_Y_BOT)) * (WORLD_MAP_HEIGHT - 24);
  return [x, y];
}

export const WORLD_GLOBE_OUTLINE: string = %s;
export const WORLD_GRATICULES: readonly string[] = %s;
export const WORLD_COUNTRY_PATHS: Readonly<Record<string, string>> = %s;
export const WORLD_COUNTRY_CENTROIDS: Readonly<Record<string, readonly [number, number]>> = %s;
export const WORLD_SMALL_ISOS: ReadonlySet<string> = new Set<string>(%s);
`, len(birthseedISOs), len(mergedPaths), len(smallISOs), neXMax, neYTop, neYBot, globeJSON, gratJSON, pathsJSON, centroidsJSON, smallJSON)

	if err := os.WriteFile(outJSPath, []byte(js), 0o600); err != nil { //nolint:gosec // CLI tool writes generated output path.
		return fmt.Errorf("write %s: %w", outJSPath, err)
	}
	_, _ = fmt.Fprintf(out, "wrote %s (%.1f KiB): %d Birthseed ISOs, %d polygons, %d microstate markers\n",
		outJSPath, float64(len(js))/1024.0, len(birthseedISOs), len(mergedPaths), len(smallISOs))
	return nil
}
