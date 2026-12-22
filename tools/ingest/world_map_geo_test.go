package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorldMapGeoProjectionAndGenerator(t *testing.T) {
	t.Parallel()

	// Projection bounds & monotonicity.
	xW, yN := projectNaturalEarth(-180, 84)
	xE, yS := projectNaturalEarth(180, -58)
	if !(xW < xE) || !(yN < yS) {
		t.Fatalf("unexpected projection order: (%v,%v) vs (%v,%v)", xW, yN, xE, yS)
	}
	if xW < 0 || xE > worldMapViewW || yN < 0 || yS > worldMapViewH {
		t.Fatalf("projection out of viewBox bounds: (%v,%v) (%v,%v)", xW, yN, xE, yS)
	}

	// ISO3 normalization quirks (Natural Earth -99 fallback + overrides).
	if got := normalizeNaturalEarthISO3(map[string]any{"ISO_A3": "-99", "ADM0_A3": "FRA"}); got != "FRA" {
		t.Fatalf("normalize FRA fallback = %q, want FRA", got)
	}
	if got := normalizeNaturalEarthISO3(map[string]any{"ISO_A3": "CYN"}); got != "CYP" {
		t.Fatalf("normalize CYN override = %q, want CYP", got)
	}
	if got := normalizeNaturalEarthISO3(map[string]any{"ISO_A3": "-99"}); got != "" {
		t.Fatalf("normalize invalid = %q, want empty", got)
	}

	// Ring encoder, globe outline, and graticules.
	st := encodeProjectedRing([][]float64{
		{5, 47}, {15, 47}, {15, 55}, {5, 55}, {5, 47},
	})
	if !strings.HasPrefix(st.path, "M") || !strings.HasSuffix(st.path, "Z") || st.area <= 0 {
		t.Fatalf("unexpected ring stats: %+v", st)
	}
	if outline := buildGlobeOutlinePath(); !strings.HasPrefix(outline, "M") || !strings.HasSuffix(outline, "Z") {
		t.Fatalf("invalid globe outline path: %q", outline)
	}
	if grats := buildGraticulePaths(); len(grats) != 9 {
		t.Fatalf("expected 9 graticule paths, got %d", len(grats))
	}

	// End-to-end CLI invocation with synthetic GeoJSON containing Polygon & MultiPolygon.
	tmp := t.TempDir()
	geoPath := filepath.Join(tmp, "sample.geojson")
	outJS := filepath.Join(tmp, "world_geo_data.js")
	sample := `{
		"type": "FeatureCollection",
		"features": [
			{"type":"Feature","properties":{"ISO_A3":"DEU"},"geometry":{"type":"Polygon","coordinates":[[[6,47],[15,47],[15,55],[6,55],[6,47]]]}},
			{"type":"Feature","properties":{"ISO_A3":"-99","ADM0_A3":"FRA"},"geometry":{"type":"MultiPolygon","coordinates":[[[[-4,42],[8,42],[8,51],[-4,51],[-4,42]]]]}},
			{"type":"Feature","properties":{"ISO_A3":"ATA"},"geometry":{"type":"Polygon","coordinates":[[[-10,-80],[10,-80],[10,-70],[-10,-70],[-10,-80]]]}}
		]
	}`
	if err := os.WriteFile(geoPath, []byte(sample), 0o644); err != nil {
		t.Fatalf("write sample geojson: %v", err)
	}
	var buf bytes.Buffer
	if code := run([]string{"-world-map-geojson", geoPath, "-world-map-out", outJS}, &buf); code != 0 {
		t.Fatalf("run(-world-map-geojson) exit %d: %s", code, buf.String())
	}
	raw, err := os.ReadFile(outJS)
	if err != nil {
		t.Fatalf("read generated js: %v", err)
	}
	js := string(raw)
	for _, want := range []string{"export function projectNaturalEarth", "WORLD_COUNTRY_PATHS", `"DEU"`, `"FRA"`, `"SGP"`} {
		if !strings.Contains(js, want) {
			t.Fatalf("generated JS missing %q", want)
		}
	}
	if strings.Contains(js, `"ATA"`) {
		t.Fatalf("Antarctica ATA should be excluded from habitable choropleth map")
	}
}
