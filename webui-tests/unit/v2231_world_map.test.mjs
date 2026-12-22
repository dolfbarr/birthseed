import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  WORLD_MAP_WIDTH,
  WORLD_MAP_HEIGHT,
  WORLD_GLOBE_OUTLINE,
  WORLD_GRATICULES,
  WORLD_COUNTRY_PATHS,
  WORLD_COUNTRY_CENTROIDS,
  WORLD_SMALL_ISOS,
  projectNaturalEarth,
} from '../../internal/webui/assets/js/world_geo_data.js';
import { buildWorldMapSVG } from '../../internal/webui/assets/js/render_viz.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '../..');

test('v2.23.1 offline Natural Earth 110m map geometry covers 186 countries and real polygons', () => {
  assert.equal(WORLD_MAP_WIDTH, 1000);
  assert.equal(WORLD_MAP_HEIGHT, 490);
  assert.ok(WORLD_GLOBE_OUTLINE.startsWith('M') && WORLD_GLOBE_OUTLINE.endsWith('Z'));
  assert.equal(WORLD_GRATICULES.length, 9);
  assert.ok(Object.keys(WORLD_COUNTRY_PATHS).length >= 170, 'expected >= 170 real Natural Earth country polygons');
  assert.ok(Object.keys(WORLD_COUNTRY_CENTROIDS).length >= 186, 'expected >= 186 country centroids');
  for (const iso of ['USA', 'DEU', 'FRA', 'NOR', 'JPN', 'BRA', 'IND', 'CHN', 'AUS', 'ZAF', 'SGP']) {
    assert.ok(Array.isArray(WORLD_COUNTRY_CENTROIDS[iso]), `missing centroid for ${iso}`);
  }
  for (const iso of ['USA', 'DEU', 'FRA', 'NOR', 'JPN', 'BRA', 'IND', 'CHN', 'AUS', 'ZAF']) {
    assert.ok(WORLD_COUNTRY_PATHS[iso] && WORLD_COUNTRY_PATHS[iso].startsWith('M'), `missing polygon for ${iso}`);
  }
  assert.ok(WORLD_SMALL_ISOS.has('SGP'), 'Singapore should have a clickable microstate marker');
  const [x, y] = projectNaturalEarth(13.4, 52.5); // Berlin
  assert.ok(x > 450 && x < 600 && y > 60 && y < 220, `unexpected Berlin projection [${x}, ${y}]`);
});

test('v2.23.1 buildWorldMapSVG renders Natural Earth choropleth, microstate markers, controls & migration arcs', () => {
  const sampleCountries = [
    { iso3: 'DEU', name: 'Germany', active: true, gdp_growth: 0.015, inflation: 0.024, stability: 86, policy_rate: 0.03 },
    { iso3: 'JPN', name: 'Japan', active: true, gdp_growth: 0.008, inflation: 0.018, stability: 90, policy_rate: 0.005 },
    { iso3: 'SGP', name: 'Singapore', active: false, gdp_growth: 0.032, inflation: 0.025, stability: 94, policy_rate: 0.035 },
    { iso3: 'BRA', name: 'Brazil', active: false, gdp_growth: 0.028, inflation: 0.045, stability: 62, policy_rate: 0.105 },
  ];
  const html = buildWorldMapSVG(sampleCountries, 'gdp', 'DEU', {
    meta: { birth_iso3: 'DEU', current_iso3: 'JPN', lived_isos: ['DEU', 'JPN'], visited_isos: ['SGP'] },
    items: [{ from_city: 'Berlin', to_city: 'Tokyo', from_lon: 13.4, from_lat: 52.5, to_lon: 139.7, to_lat: 35.7 }],
  });

  assert.match(html, /class="viz-svg-map"/);
  assert.match(html, /class="map-ocean"/);
  assert.match(html, /data-map-iso="DEU"/);
  assert.match(html, /data-map-iso="SGP"/);
  assert.match(html, /data-map-region="europe"/);
  assert.match(html, /data-map-zoom="in"/);
  assert.match(html, /Berlin → Tokyo/);
  assert.doesNotMatch(html, /M40,55 L175,45/, 'legacy schematic continent blobs must be completely removed');

  // Verify embedded geo data stays well under 512 KiB file size budget.
  const geoStat = fs.statSync(path.join(repoRoot, 'internal/webui/assets/js/world_geo_data.js'));
  assert.ok(geoStat.size < 250 * 1024, `world_geo_data.js too large: ${geoStat.size} bytes`);
});
