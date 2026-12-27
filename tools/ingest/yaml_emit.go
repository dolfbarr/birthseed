package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"gopkg.in/yaml.v3"

	"birthseed/internal/domain/modern"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
	"birthseed/packs"
)

const maxNamesShardBytes = 512 * 1024

var canonicalNamesPoolShard = map[string]string{
	// names_anglo_west_eu.yaml
	"african_american": "names_anglo_west_eu.yaml",
	"anglo":            "names_anglo_west_eu.yaml",
	"dutch_flemish":    "names_anglo_west_eu.yaml",
	"french":           "names_anglo_west_eu.yaml",
	"germanic":         "names_anglo_west_eu.yaml",
	"greek":            "names_anglo_west_eu.yaml",
	"icelandic":        "names_anglo_west_eu.yaml",
	"irish_celtic":     "names_anglo_west_eu.yaml",
	"italian":          "names_anglo_west_eu.yaml",
	"nordic":           "names_anglo_west_eu.yaml",

	// names_slavic_baltic.yaml
	"albanian":       "names_slavic_baltic.yaml",
	"balkan_slavic":  "names_slavic_baltic.yaml",
	"baltic":         "names_slavic_baltic.yaml",
	"bulgarian":      "names_slavic_baltic.yaml",
	"czech_slovak":   "names_slavic_baltic.yaml",
	"east_slavic":    "names_slavic_baltic.yaml",
	"hungarian":      "names_slavic_baltic.yaml",
	"latvian":        "names_slavic_baltic.yaml",
	"lithuanian":     "names_slavic_baltic.yaml",
	"north_caucasus": "names_slavic_baltic.yaml",
	"polish":         "names_slavic_baltic.yaml",
	"romanian":       "names_slavic_baltic.yaml",
	"ukrainian":      "names_slavic_baltic.yaml",
	"volga_tatar":    "names_slavic_baltic.yaml",
	"west_slavic":    "names_slavic_baltic.yaml",

	// names_east_asia.yaml
	"ainu":                "names_east_asia.yaml",
	"chinese":             "names_east_asia.yaml",
	"east_asian":          "names_east_asia.yaml",
	"japanese":            "names_east_asia.yaml",
	"korean":              "names_east_asia.yaml",
	"mongolian":           "names_east_asia.yaml",
	"singaporean_chinese": "names_east_asia.yaml",
	"taiwan_indigenous":   "names_east_asia.yaml",
	"tibetan":             "names_east_asia.yaml",
	"uyghur":              "names_east_asia.yaml",
	"vietnamese":          "names_east_asia.yaml",

	// names_south_se_asia.yaml
	"burmese_bamar":        "names_south_se_asia.yaml",
	"burmese_karen":        "names_south_se_asia.yaml",
	"burmese_muslim":       "names_south_se_asia.yaml",
	"burmese_shan":         "names_south_se_asia.yaml",
	"filipino":             "names_south_se_asia.yaml",
	"indian_christian":     "names_south_se_asia.yaml",
	"indian_sc_st_neutral": "names_south_se_asia.yaml",
	"indian_sikh":          "names_south_se_asia.yaml",
	"indonesian_balinese":  "names_south_se_asia.yaml",
	"indonesian_batak":     "names_south_se_asia.yaml",
	"indonesian_chinese":   "names_south_se_asia.yaml",
	"indonesian_javanese":  "names_south_se_asia.yaml",
	"malay_indonesian":     "names_south_se_asia.yaml",
	"malaysian_malay":      "names_south_se_asia.yaml",
	"malaysian_tamil":      "names_south_se_asia.yaml",
	"north_indian":         "names_south_se_asia.yaml",
	"south_asian":          "names_south_se_asia.yaml",
	"south_asian_muslim":   "names_south_se_asia.yaml",
	"south_indian":         "names_south_se_asia.yaml",
	"southeast_asian":      "names_south_se_asia.yaml",
	"thai_khmer_lao":       "names_south_se_asia.yaml",

	// names_mena_central_asia.yaml
	"armenian":             "names_mena_central_asia.yaml",
	"azerbaijani":          "names_mena_central_asia.yaml",
	"caucasus":             "names_mena_central_asia.yaml",
	"central_asian_turkic": "names_mena_central_asia.yaml",
	"egyptian_coptic":      "names_mena_central_asia.yaml",
	"georgian":             "names_mena_central_asia.yaml",
	"hebrew_israeli":       "names_mena_central_asia.yaml",
	"kazakh":               "names_mena_central_asia.yaml",
	"kurdish":              "names_mena_central_asia.yaml",
	"kyrgyz":               "names_mena_central_asia.yaml",
	"levantine_christian":  "names_mena_central_asia.yaml",
	"levantine_druze":      "names_mena_central_asia.yaml",
	"maghreb_amazigh":      "names_mena_central_asia.yaml",
	"mena":                 "names_mena_central_asia.yaml",
	"persian":              "names_mena_central_asia.yaml",
	"tajik":                "names_mena_central_asia.yaml",
	"turkish":              "names_mena_central_asia.yaml",
	"turkmen":              "names_mena_central_asia.yaml",
	"uzbek":                "names_mena_central_asia.yaml",

	// names_latam_africa.yaml
	"akan":                     "names_latam_africa.yaml",
	"andean_indigenous":        "names_latam_africa.yaml",
	"caribbean":                "names_latam_africa.yaml",
	"central_african":          "names_latam_africa.yaml",
	"east_south_african":       "names_latam_africa.yaml",
	"hispanic":                 "names_latam_africa.yaml",
	"horn_of_africa":           "names_latam_africa.yaml",
	"lusophone":                "names_latam_africa.yaml",
	"malagasy":                 "names_latam_africa.yaml",
	"mesoamerican_indigenous":  "names_latam_africa.yaml",
	"nigerian_hausa":           "names_latam_africa.yaml",
	"nigerian_igbo":            "names_latam_africa.yaml",
	"nigerian_yoruba":          "names_latam_africa.yaml",
	"pacific":                  "names_latam_africa.yaml",
	"southern_african":         "names_latam_africa.yaml",
	"swahili":                  "names_latam_africa.yaml",
	"west_african":             "names_latam_africa.yaml",
	"west_african_francophone": "names_latam_africa.yaml",
}

var regionalNamesShards = []string{
	"names_anglo_west_eu.yaml",
	"names_slavic_baltic.yaml",
	"names_east_asia.yaml",
	"names_south_se_asia.yaml",
	"names_mena_central_asia.yaml",
	"names_latam_africa.yaml",
}

func writeCanonicalYAML(filePath string, header string, v any) error {
	if err := os.MkdirAll(filepath.Dir(filePath), 0o750); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(filePath), err)
	}
	var buf bytes.Buffer
	if header != "" {
		buf.WriteString(header)
		if header[len(header)-1] != '\n' {
			buf.WriteByte('\n')
		}
	}
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("encode %s: %w", filePath, err)
	}
	if err := enc.Close(); err != nil {
		return fmt.Errorf("close encoder %s: %w", filePath, err)
	}
	tmp := filePath + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("write tmp %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, filePath); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("rename %s: %w", filePath, err)
	}
	return nil
}

func emitShardedNamesYAML(packDir string, names *packs.NamesPackData) error {
	if names == nil {
		return nil
	}
	meta := &packs.NamesPackData{
		ISOCultureMap:              names.ISOCultureMap,
		Nationalities:              names.Nationalities,
		FemRussianDemonymOverrides: names.FemRussianDemonymOverrides,
		NeutralOriginRU:            names.NeutralOriginRU,
		SubcommunityRoutes:         names.SubcommunityRoutes,
		MorphologyRules:            names.MorphologyRules,
		IrregularPatronymics:       names.IrregularPatronymics,
		SinosphereTaboos:           names.SinosphereTaboos,
	}
	metaPath := filepath.Join(packDir, "names_meta.yaml")
	if err := writeCanonicalYAML(
		metaPath,
		"# Canonical 186-country bilingual demonyms, subcommunity routes, and morphology metadata (sharded; covered by SimPackHash).",
		meta,
	); err != nil {
		return err
	}

	buckets := make(map[string]map[string]packs.CulturePoolYAML, len(regionalNamesShards))
	for _, fn := range regionalNamesShards {
		buckets[fn] = make(map[string]packs.CulturePoolYAML)
	}
	poolKeys := make([]string, 0, len(names.CulturePools))
	for k := range names.CulturePools {
		poolKeys = append(poolKeys, k)
	}
	slices.Sort(poolKeys)
	for _, k := range poolKeys {
		shard := canonicalNamesPoolShard[k]
		if shard == "" {
			shard = "names_anglo_west_eu.yaml"
		}
		buckets[shard][k] = names.CulturePools[k]
	}

	for _, fn := range regionalNamesShards {
		shardPath := filepath.Join(packDir, fn)
		shardData := &packs.NamesPackData{CulturePools: buckets[fn]}
		if err := writeCanonicalYAML(
			shardPath,
			fmt.Sprintf("# Canonical regional cultural naming shard %s (<=512 KiB; covered by SimPackHash).", fn),
			shardData,
		); err != nil {
			return err
		}
		if st, err := os.Stat(shardPath); err == nil && st.Size() > maxNamesShardBytes {
			return fmt.Errorf("emitted names shard %s exceeds 512 KiB budget (%d bytes)", fn, st.Size())
		}
	}
	return nil
}

func emitCanonicalWorldTablesYAML(packDir string, bundle storage.WorldDataBundleV3) error {
	we := sim.BuildWorldEarthPackData(bundle.Countries, bundle.Cities, bundle.Historical, bundle.Attributions)
	if err := writeCanonicalYAML(
		filepath.Join(packDir, "world_earth.yaml"),
		"# Canonical 186-country, 1,116-city World Earth dataset (generated by tools/ingest --emit-yaml; covered by SimPackHash).",
		we,
	); err != nil {
		return err
	}
	rel := modern.ExportReligionData()
	if err := writeCanonicalYAML(
		filepath.Join(packDir, "religions.yaml"),
		"# Canonical 186-country religion profiles, church tax rules, and heritage/city conditionals (covered by SimPackHash).",
		rel,
	); err != nil {
		return err
	}
	tuit := modern.ExportTuitionData()
	if err := writeCanonicalYAML(
		filepath.Join(packDir, "tuition_tiers.yaml"),
		"# Canonical 186-country higher-education tiers and tuition profiles (covered by SimPackHash).",
		tuit,
	); err != nil {
		return err
	}
	her := sim.BuildHeritagePackData()
	if err := writeCanonicalYAML(
		filepath.Join(packDir, "heritage.yaml"),
		"# Canonical ethnicity specs, 186-country census tables, and city overrides (covered by SimPackHash).",
		her,
	); err != nil {
		return err
	}
	names := sim.BuildNamesPackData()
	if err := emitShardedNamesYAML(packDir, &names); err != nil {
		return err
	}
	return nil
}
