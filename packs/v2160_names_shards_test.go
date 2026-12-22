package packs

import (
	"io/fs"
	"strings"
	"testing"
)

func TestV2160NamesShardsSizeBudgetAndPackCheckBranches(t *testing.T) {
	t.Parallel()

	// 1. Verify all 7 regional shards exist in embedded modern-2026 and stay <= 300 KiB each.
	for _, shard := range namesYAMLShards {
		if shard == "names.yaml" {
			continue
		}
		data, err := fs.ReadFile(EmbeddedFS, "modern-2026/"+shard)
		if err != nil {
			t.Fatalf("missing embedded shard %s: %v", shard, err)
		}
		if len(data) > 300*1024 {
			t.Fatalf("shard %s is %d bytes (> 300 KiB budget)", shard, len(data))
		}
	}

	// 2. Verify checkNamesYAML catches malformed pools, era weights, routes, and missing ISO coverage.
	bad := &NamesPackData{
		CulturePools: map[string]CulturePoolYAML{
			"broken": {
				First: []BiNameYAML{
					{EN: "", RU: "Имя", W: []uint64{10, 0}},
				},
				Last: []BiNameYAML{
					{EN: "OnlyEN", RU: ""},
				},
			},
		},
		SubcommunityRoutes: []SubcommunityRouteYAML{
			{ID: "bad_route", ISO3: "USA", Pool: "does_not_exist"},
		},
		ISOCultureMap:   map[string]string{"USA": "missing_pool"},
		Nationalities:   map[string]BiNameYAML{"USA": {EN: "American", RU: ""}},
		NeutralOriginRU: map[string]string{},
	}
	errs := checkNamesYAML(bad, map[string]WorldCountryYAML{"USA": {ISO3: "USA"}, "DEU": {ISO3: "DEU"}})
	joined := strings.Join(errs, "\n")
	for _, want := range []string{
		"missing EN/RU pair",
		"era weights len=2",
		"era weight[1] is zero",
		"references unknown pool",
		"missing iso_culture_map for DEU",
		"missing EN/RU nationality for USA",
		"missing neutral_origin_ru for USA",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected checkNamesYAML diagnostic containing %q, got:\n%s", want, joined)
		}
	}

	// 3. Verify mergeNamesPackData merges both initial and overlapping/additional shards cleanly.
	var dst *NamesPackData
	mergeNamesPackData(&dst, nil)
	wrTrue := true
	mergeNamesPackData(&dst, &NamesPackData{
		CulturePools: map[string]CulturePoolYAML{
			"anglo": {First: []BiNameYAML{{EN: "A", RU: "А"}}, Last: []BiNameYAML{{EN: "B", RU: "Б"}}},
		},
		ISOCultureMap:              map[string]string{"USA": "anglo"},
		Nationalities:              map[string]BiNameYAML{"USA": {EN: "American", RU: "Американец"}},
		FemRussianDemonymOverrides: map[string]string{"USA": "Американка"},
		NeutralOriginRU:            map[string]string{"USA": "из США"},
		SubcommunityRoutes:         []SubcommunityRouteYAML{{ID: "r1", Pool: "anglo", WifeRetains: &wrTrue}},
		MorphologyRules:            []MorphologyRuleYAML{{System: "invariant", InvariantSuffix: []string{"ko"}}},
		IrregularPatronymics:       []IrregularPatronymicYAML{{System: "east_slavic", Father: "Илья", MaleRU: "Ильич"}},
		SinosphereTaboos:           []SinosphereTabooYAML{{System: "chinese_bihui", BannedGlobalPy: []string{"si"}, BannedSurnamePy: map[string][]string{"du": {"zi"}}}},
	})
	mergeNamesPackData(&dst, &NamesPackData{
		CulturePools: map[string]CulturePoolYAML{
			"anglo":   {First: []BiNameYAML{{EN: "A2", RU: "А2"}}, Last: []BiNameYAML{{EN: "B2", RU: "Б2"}}},
			"spanish": {First: []BiNameYAML{{EN: "C", RU: "С"}}, Last: []BiNameYAML{{EN: "D", RU: "Д"}}},
		},
		ISOCultureMap:              map[string]string{"ESP": "spanish"},
		Nationalities:              map[string]BiNameYAML{"ESP": {EN: "Spanish", RU: "Испанец"}},
		FemRussianDemonymOverrides: map[string]string{"ESP": "Испанка"},
		NeutralOriginRU:            map[string]string{"ESP": "из Испании"},
		SubcommunityRoutes: []SubcommunityRouteYAML{
			{ID: "r1", Pool: "anglo", WifeRetains: &wrTrue},
			{ID: "r2", Pool: "spanish", WifeRetains: &wrTrue},
		},
		MorphologyRules: []MorphologyRuleYAML{
			{System: "invariant", InvariantSuffix: []string{"enko"}},
			{System: "polish", InvariantSuffix: []string{"ak"}},
		},
		IrregularPatronymics: []IrregularPatronymicYAML{
			{System: "east_slavic", Father: "Илья", MaleRU: "Ильич", FemaleRU: "Ильинична"},
			{System: "east_slavic", Father: "Лев", MaleRU: "Львович", FemaleRU: "Львовна"},
		},
		SinosphereTaboos: []SinosphereTabooYAML{
			{System: "chinese_bihui", BannedGlobalPy: []string{"si", "sha"}, BannedSurnamePy: map[string][]string{"du": {"zi"}}},
			{System: "korean_syl", BannedGlobalPy: []string{"kim"}},
		},
	})
	if len(dst.CulturePools) != 2 || len(dst.SubcommunityRoutes) != 2 || len(dst.MorphologyRules) != 2 || len(dst.IrregularPatronymics) != 2 || len(dst.SinosphereTaboos) != 2 {
		t.Fatalf("mergeNamesPackData second-shard merge failed: %+v", dst)
	}
}
