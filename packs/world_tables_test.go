package packs_test

import (
	"testing"
	"testing/fstest"

	"gopkg.in/yaml.v3"

	"birthseed/internal/domain/modern"
	"birthseed/packs"
)

func TestWave3WorldTablesIncludedInSimPackHashAndInvariantToLocale(t *testing.T) {
	t.Parallel()

	base, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	if base.WorldEarth == nil || base.Religions == nil || base.TuitionTiers == nil || base.Heritage == nil || base.Names == nil {
		t.Fatalf("expected all 5 canonical YAML world tables loaded: we=%v rel=%v tui=%v her=%v nam=%v",
			base.WorldEarth != nil, base.Religions != nil, base.TuitionTiers != nil, base.Heritage != nil, base.Names != nil)
	}
	if len(base.WorldEarth.Countries) != packs.ExpectedWorldDataCountries || len(base.WorldEarth.Cities) != packs.ExpectedWorldDataCities {
		t.Fatalf("unexpected world_earth counts: countries=%d cities=%d", len(base.WorldEarth.Countries), len(base.WorldEarth.Cities))
	}
	if err := packs.Check(base); err != nil {
		t.Fatalf("packs.Check(embedded): %v", err)
	}

	// Build minimal overlay FS mutating each of the 5 YAML tables individually and verify SimPackHash changes every time.
	overlayCases := []struct {
		name string
		file string
		body any
	}{
		{
			name: "world_earth",
			file: "mod/world_earth.yaml",
			body: packs.WorldEarthPackData{
				Countries: []packs.WorldCountryYAML{{ISO3: "USA", NameEN: "United States (Mod)", Tier: "active"}},
			},
		},
		{
			name: "religions",
			file: "mod/religions.yaml",
			body: modern.ReligionTableData{
				CountryProfiles: map[string]modern.CountryReligionProfile{
					"USA": {
						ISO3:         "USA",
						Affiliations: []modern.ReligionWeight{{ID: modern.ReligionUnaffiliated, Bps: 10000}},
						Religiosity:  modern.ReligiosityDist{SecularBps: 10000},
					},
				},
			},
		},
		{
			name: "tuition_tiers",
			file: "mod/tuition_tiers.yaml",
			body: modern.TuitionTableData{
				CountryProfiles: map[string]modern.CountryTuitionProfile{
					"USA": {ISO3: "USA", Regime: modern.TuitionStatutoryFree, MaxUniTier: modern.UniTier1GlobalElite},
				},
			},
		},
		{
			name: "heritage",
			file: "mod/heritage.yaml",
			body: packs.HeritagePackData{
				CountryWeights: map[string][]packs.EthnicityWeightYAML{
					"USA": {{EthnicityID: "anglo_euro_american", WeightBPS: 10000}},
				},
			},
		},
		{
			name: "names",
			file: "mod/names.yaml",
			body: packs.NamesPackData{
				ISOCultureMap: map[string]string{"USA": "germanic"},
			},
		},
	}

	for _, tc := range overlayCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			raw, err := yaml.Marshal(tc.body)
			if err != nil {
				t.Fatalf("yaml.Marshal(%s): %v", tc.name, err)
			}
			mfs := fstest.MapFS{
				"base/pack.yaml": &fstest.MapFile{Data: []byte("id: base\nversion: 1\n")},
				"mod/pack.yaml":  &fstest.MapFile{Data: []byte("id: mod\nversion: 1\ndepends_on: [base]\n")},
				tc.file:          &fstest.MapFile{Data: raw},
			}
			bBase, err := packs.LoadFromFS(mfs, []string{"base"})
			if err != nil {
				t.Fatalf("LoadFromFS(base): %v", err)
			}
			bMod, err := packs.LoadFromFS(mfs, []string{"base", "mod"})
			if err != nil {
				t.Fatalf("LoadFromFS(mod): %v", err)
			}
			if bBase.SimPackHash() == bMod.SimPackHash() {
				t.Fatalf("mutating %s did NOT change SimPackHash (%s)", tc.file, bMod.SimPackHash())
			}
			if bBase.LocaleHash() != bMod.LocaleHash() {
				t.Fatalf("mutating %s unexpectedly changed LocaleHash", tc.file)
			}
		})
	}
}

func TestWave3PackCheckWorldTablesCatchesDriftAndLicenseViolations(t *testing.T) {
	t.Parallel()

	base, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}

	// 1. Non-commercial license rejection.
	if packs.IsApprovedCommercialLicense("CC BY-NC 4.0") || packs.IsApprovedCommercialLicense("") {
		t.Fatal("expected CC BY-NC / empty license rejected")
	}
	if !packs.IsApprovedCommercialLicense("CC BY 4.0") || !packs.IsApprovedCommercialLicense("Public Domain / CC0") {
		t.Fatal("expected CC BY 4.0 and Public Domain / CC0 accepted")
	}

	mutators := []struct {
		name   string
		mutate func(b *packs.LoadedBundle)
	}{
		{
			name: "country_cardinality",
			mutate: func(b *packs.LoadedBundle) {
				b.WorldEarth.Countries = b.WorldEarth.Countries[:185]
			},
		},
		{
			name: "deprecated_seismic_hazard",
			mutate: func(b *packs.LoadedBundle) {
				b.WorldEarth.Countries[0].SeismicHazard = 0.25
			},
		},
		{
			name: "banned_attribution_license",
			mutate: func(b *packs.LoadedBundle) {
				b.WorldEarth.Attributions[0].License = "CC BY-NC-SA 4.0"
			},
		},
		{
			name: "banned_attribution_token",
			mutate: func(b *packs.LoadedBundle) {
				b.WorldEarth.Attributions[0].Citation = "Derived from Pew Research"
			},
		},
		{
			name: "synthetic_city_name",
			mutate: func(b *packs.LoadedBundle) {
				iso := b.WorldEarth.Cities[0].CountryISO3
				for _, c := range b.WorldEarth.Countries {
					if c.ISO3 == iso {
						b.WorldEarth.Cities[0].NameEN = c.NameEN + " Port"
						return
					}
				}
			},
		},
		{
			name: "religion_bps_drift",
			mutate: func(b *packs.LoadedBundle) {
				p := b.Religions.CountryProfiles["USA"]
				p.Affiliations[0].Bps += 10
				b.Religions.CountryProfiles["USA"] = p
			},
		},
		{
			name: "tuition_tier_partition_drift",
			mutate: func(b *packs.LoadedBundle) {
				b.TuitionTiers.Tier1GlobalElite = b.TuitionTiers.Tier1GlobalElite[:15]
			},
		},
		{
			name: "names_pool_odd_count",
			mutate: func(b *packs.LoadedBundle) {
				p := b.Names.CulturePools["anglo"]
				p.First = p.First[:3]
				b.Names.CulturePools["anglo"] = p
			},
		},
		{
			name: "heritage_bps_drift",
			mutate: func(b *packs.LoadedBundle) {
				w := b.Heritage.CountryWeights["USA"]
				w[0].WeightBPS -= 50
				b.Heritage.CountryWeights["USA"] = w
			},
		},
		{
			name: "core_country_scalar_drift",
			mutate: func(b *packs.LoadedBundle) {
				for i := range b.WorldEarth.Countries {
					if b.WorldEarth.Countries[i].ISO3 == "USA" {
						b.WorldEarth.Countries[i].IncomeTaxRate += 0.05
						b.WorldEarth.Countries[i].AnnualBirths += 10
						b.WorldEarth.Countries[i].TZOffset += 1
						b.WorldEarth.Countries[i].Region = "europe"
						b.WorldEarth.Countries[i].NameEN = "Drift USA"
						break
					}
				}
			},
		},
		{
			name: "core_city_scalar_and_sector_drift",
			mutate: func(b *packs.LoadedBundle) {
				for i := range b.WorldEarth.Cities {
					if b.WorldEarth.Cities[i].ID == "modern:city:nyc" {
						b.WorldEarth.Cities[i].Population += 100
						b.WorldEarth.Cities[i].MedianFormalWage += 10
						b.WorldEarth.Cities[i].MonthlyDepthUSD += 10
						b.WorldEarth.Cities[i].CostOfLivingMult += 0.5
						b.WorldEarth.Cities[i].SectorBonusesJSON = `{"tech":9.9}`
						b.WorldEarth.Cities[i].NameRU = "Дрифт"
						break
					}
				}
			},
		},
		{
			name: "city_synthetic_slug_and_ru_name_and_bounds",
			mutate: func(b *packs.LoadedBundle) {
				b.WorldEarth.Cities[0].ID = "world:city:" + "usa_123"
				b.WorldEarth.Cities[0].CountryISO3 = "USA"
				b.WorldEarth.Cities[0].NameRU = b.WorldEarth.Countries[0].NameRU + " Порт"
				b.WorldEarth.Cities[0].SeismicAnnualProb = 1.5
				b.WorldEarth.Cities[0].BuildingCodeResilience = 0.10
			},
		},
		{
			name: "religion_city_and_heritage_drift",
			mutate: func(b *packs.LoadedBundle) {
				b.Religions.CityConditionals["unknown:city"] = []modern.ReligionWeight{{ID: modern.ReligionCatholic, Bps: 5000}}
				b.Religions.HeritageConditionals["USA:bad"] = []modern.ReligionWeight{{ID: modern.ReligionCatholic, Bps: 5000}}
				p := b.Religions.CountryProfiles["USA"]
				p.Religiosity.SecularBps += 100
				b.Religions.CountryProfiles["USA"] = p
			},
		},
		{
			name: "names_and_heritage_missing_refs",
			mutate: func(b *packs.LoadedBundle) {
				b.Names.ISOCultureMap["USA"] = "nonexistent_pool"
				delete(b.Names.Nationalities, "USA")
				delete(b.Names.NeutralOriginRU, "USA")
				b.Heritage.CityOverrides["unknown:city"] = []packs.EthnicityWeightYAML{{EthnicityID: "unknown_eth", WeightBPS: 5000}}
				b.Heritage.Ethnicities = append(b.Heritage.Ethnicities, packs.EthnicitySpecYAML{ID: "german", NamingPoolID: "missing_pool"})
			},
		},
	}

	for _, tc := range mutators {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := base.Clone()
			tc.mutate(c)
			if err := packs.Check(c); err == nil {
				t.Fatalf("expected packs.Check to fail for %s", tc.name)
			}
		})
	}
}

func TestWave3LayeredWorldTablesMerge(t *testing.T) {
	t.Parallel()

	baseWE, _ := yaml.Marshal(packs.WorldEarthPackData{
		Countries:    []packs.WorldCountryYAML{{ISO3: "USA", NameEN: "USA"}},
		Cities:       []packs.WorldCityYAML{{ID: "c1", CountryISO3: "USA", NameEN: "NYC"}},
		Historical:   []packs.HistoricalPointYAML{{CountryISO3: "USA", Year: 2020}},
		Attributions: []packs.DataAttributionYAML{{SourceID: "wb", Name: "WB"}},
	})
	modWE, _ := yaml.Marshal(packs.WorldEarthPackData{
		Countries:    []packs.WorldCountryYAML{{ISO3: "USA", NameEN: "USA2"}, {ISO3: "DEU", NameEN: "DEU"}},
		Cities:       []packs.WorldCityYAML{{ID: "c1", CountryISO3: "USA", NameEN: "NYC2"}, {ID: "c2", CountryISO3: "DEU", NameEN: "Berlin"}},
		Historical:   []packs.HistoricalPointYAML{{CountryISO3: "DEU", Year: 2021}},
		Attributions: []packs.DataAttributionYAML{{SourceID: "wb", Name: "WB2"}, {SourceID: "ilo", Name: "ILO"}},
	})
	baseRel, _ := yaml.Marshal(modern.ReligionTableData{
		CountryProfiles:      map[string]modern.CountryReligionProfile{"USA": {ISO3: "USA"}},
		HeritageConditionals: map[string][]modern.ReligionWeight{"USA:a": {{ID: modern.ReligionCatholic, Bps: 10000}}},
		CityConditionals:     map[string][]modern.ReligionWeight{"c1": {{ID: modern.ReligionCatholic, Bps: 10000}}},
	})
	modRel, _ := yaml.Marshal(modern.ReligionTableData{
		CountryProfiles:      map[string]modern.CountryReligionProfile{"DEU": {ISO3: "DEU"}},
		HeritageConditionals: map[string][]modern.ReligionWeight{"DEU:b": {{ID: modern.ReligionProtestant, Bps: 10000}}},
		CityConditionals:     map[string][]modern.ReligionWeight{"c2": {{ID: modern.ReligionProtestant, Bps: 10000}}},
	})
	baseTuit, _ := yaml.Marshal(modern.TuitionTableData{
		Tier1GlobalElite:        []string{"USA"},
		Tier2NationalFlagship:   []string{"ITA"},
		Tier3StandardRegional:   []string{"NGA"},
		Tier4OpenUnderresourced: []string{"ZMB"},
		CountryProfiles:         map[string]modern.CountryTuitionProfile{"USA": {ISO3: "USA"}},
	})
	modTuit, _ := yaml.Marshal(modern.TuitionTableData{
		Tier1GlobalElite:        []string{"USA", "DEU"},
		Tier2NationalFlagship:   []string{"ITA"},
		Tier3StandardRegional:   []string{"NGA"},
		Tier4OpenUnderresourced: []string{"ZMB"},
		CountryProfiles:         map[string]modern.CountryTuitionProfile{"DEU": {ISO3: "DEU"}},
	})
	baseHer, _ := yaml.Marshal(packs.HeritagePackData{
		Ethnicities:    []packs.EthnicitySpecYAML{{ID: "e1", LabelEN: "E1"}},
		CountryWeights: map[string][]packs.EthnicityWeightYAML{"USA": {{EthnicityID: "e1", WeightBPS: 10000}}},
		CityOverrides:  map[string][]packs.EthnicityWeightYAML{"c1": {{EthnicityID: "e1", WeightBPS: 10000}}},
	})
	modHer, _ := yaml.Marshal(packs.HeritagePackData{
		Ethnicities:    []packs.EthnicitySpecYAML{{ID: "e1", LabelEN: "E1b"}, {ID: "e2", LabelEN: "E2"}},
		CountryWeights: map[string][]packs.EthnicityWeightYAML{"DEU": {{EthnicityID: "e2", WeightBPS: 10000}}},
		CityOverrides:  map[string][]packs.EthnicityWeightYAML{"c2": {{EthnicityID: "e2", WeightBPS: 10000}}},
	})
	baseNames, _ := yaml.Marshal(packs.NamesPackData{
		CulturePools:               map[string]packs.CulturePoolYAML{"p1": {First: []packs.BiNameYAML{{EN: "A", RU: "А"}}}},
		ISOCultureMap:              map[string]string{"USA": "p1"},
		Nationalities:              map[string]packs.BiNameYAML{"USA": {EN: "US", RU: "США"}},
		FemRussianDemonymOverrides: map[string]string{"A": "B"},
		NeutralOriginRU:            map[string]string{"USA": "Из США"},
	})
	modNames, _ := yaml.Marshal(packs.NamesPackData{
		CulturePools:               map[string]packs.CulturePoolYAML{"p2": {First: []packs.BiNameYAML{{EN: "C", RU: "Ц"}}}},
		ISOCultureMap:              map[string]string{"DEU": "p2"},
		Nationalities:              map[string]packs.BiNameYAML{"DEU": {EN: "DE", RU: "Нем"}},
		FemRussianDemonymOverrides: map[string]string{"C": "D"},
		NeutralOriginRU:            map[string]string{"DEU": "Из Германии"},
	})

	mfs := fstest.MapFS{
		"base/pack.yaml":          &fstest.MapFile{Data: []byte("id: base\nversion: 1\n")},
		"base/world_earth.yaml":   &fstest.MapFile{Data: baseWE},
		"base/religions.yaml":     &fstest.MapFile{Data: baseRel},
		"base/tuition_tiers.yaml": &fstest.MapFile{Data: baseTuit},
		"base/heritage.yaml":      &fstest.MapFile{Data: baseHer},
		"base/names.yaml":         &fstest.MapFile{Data: baseNames},
		"mod/pack.yaml":           &fstest.MapFile{Data: []byte("id: mod\nversion: 1\ndepends_on: [base]\n")},
		"mod/world_earth.yaml":    &fstest.MapFile{Data: modWE},
		"mod/religions.yaml":      &fstest.MapFile{Data: modRel},
		"mod/tuition_tiers.yaml":  &fstest.MapFile{Data: modTuit},
		"mod/heritage.yaml":       &fstest.MapFile{Data: modHer},
		"mod/names.yaml":          &fstest.MapFile{Data: modNames},
	}
	b, err := packs.LoadFromFS(mfs, []string{"base", "mod"})
	if err != nil {
		t.Fatalf("LoadFromFS layered world tables: %v", err)
	}
	if len(b.WorldEarth.Countries) != 2 || len(b.WorldEarth.Cities) != 2 || len(b.WorldEarth.Historical) != 2 || len(b.WorldEarth.Attributions) != 2 {
		t.Fatalf("unexpected merged WorldEarth counts: %+v", b.WorldEarth)
	}
	if len(b.Religions.CountryProfiles) != 2 || len(b.TuitionTiers.CountryProfiles) != 2 || len(b.Heritage.Ethnicities) != 2 || len(b.Names.CulturePools) != 2 {
		t.Fatal("unexpected merged table counts across layered packs")
	}
	if b.CanonicalizeMNCNameKey("modern.mnc.missing") != "modern.mnc.missing" {
		t.Fatal("unexpected CanonicalizeMNCNameKey fallback")
	}
}

func TestV220WorldEarthEmpiricalIntegrityCatchesSyntheticDefects(t *testing.T) {
	t.Parallel()

	base, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	clone := base.ShallowClone()
	weCopy := *base.WorldEarth
	weCopy.Countries = append([]packs.WorldCountryYAML(nil), base.WorldEarth.Countries...)
	weCopy.Cities = append([]packs.WorldCityYAML(nil), base.WorldEarth.Cities...)
	weCopy.Historical = append([]packs.HistoricalPointYAML(nil), base.WorldEarth.Historical...)
	clone.WorldEarth = &weCopy

	// Inject universal 10% estate tax defect -> must fail packcheck empirical integrity.
	for i := range clone.WorldEarth.Countries {
		clone.WorldEarth.Countries[i].InheritanceTaxRate = 0.10
	}
	if err := packs.Check(clone); err == nil {
		t.Fatal("expected packs.Check to reject universal 10% inheritance_tax_rate")
	}
}
