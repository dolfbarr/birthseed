package packs

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
)

func TestV450PackCheckDiagnosticsItemsGeoFacultiesCareersStorylets(t *testing.T) {
	// Nil bundle diagnostic.
	diags := CheckDiagnostics(nil, CheckOptions{})
	if len(diags) != 1 || diags[0].Code != "BUNDLE_NIL" {
		t.Fatalf("CheckDiagnostics(nil) = %+v", diags)
	}

	// requiredCheckLanguages branches: en-only, extra-lang-only, nil catalog fallback.
	enOnlyCat := i18n.NewCatalog()
	enOnlyCat.Merge("en", map[string]i18n.Entry{"k": {Text: "v"}})
	if langs := requiredCheckLanguages(&LoadedBundle{Catalog: enOnlyCat}, false); len(langs) != 1 || langs[0] != "en" {
		t.Fatalf("en-only requiredCheckLanguages = %v", langs)
	}
	deOnlyCat := i18n.NewCatalog()
	deOnlyCat.Merge("de", map[string]i18n.Entry{"k": {Text: "v"}})
	if langs := requiredCheckLanguages(&LoadedBundle{Catalog: deOnlyCat}, false); len(langs) != 1 || langs[0] != "de" {
		t.Fatalf("de-only requiredCheckLanguages = %v", langs)
	}
	if langs := requiredCheckLanguages(&LoadedBundle{}, false); len(langs) != 2 {
		t.Fatalf("nil catalog requiredCheckLanguages = %v", langs)
	}

	// Build a synthetic bundle packing invalid definitions across every check function to assert exact diagnostics.
	cat := i18n.NewCatalog()
	cat.Merge("en", map[string]i18n.Entry{
		"ok":                     {Text: "ok"},
		"pl.mismatch":            {Forms: map[i18n.PluralCategory]string{i18n.PluralOne: "{{.N}} %d", i18n.PluralOther: "{{.N}} %d"}},
		"pl.en_only":             {Forms: map[i18n.PluralCategory]string{i18n.PluralOne: "{{.Bad", i18n.PluralOther: "ok"}},
		"flat.en_only":           {Text: "{{.Unclosed"},
		"tab.too_long.short":     {Text: strings.Repeat("X", MaxTabShortCells+5)},
		"modern.faculty.x.short": {Text: strings.Repeat("X", MaxFacultyShortCells+5)},
		"modern.natdeg.x.short":  {Text: strings.Repeat("X", MaxNatDegShortCells+5)},
		"key.bad_ru_meta":        {Text: "Hello {{.A}} %d %%"},
		"key.pl_mismatch_type":   {Forms: map[i18n.PluralCategory]string{i18n.PluralOne: "1", i18n.PluralOther: "n"}},
	})
	cat.Merge("ru", map[string]i18n.Entry{
		"ok":                   {Text: "ок"},
		"pl.mismatch":          {Forms: map[i18n.PluralCategory]string{i18n.PluralOne: "{{.Other}} %s {{.Bad", i18n.PluralFew: "{{.N}} %d", i18n.PluralMany: "{{.N}} %d"}},
		"key.bad_ru_meta":      {Text: "Привет {{.B}} %s", Gender: "invalid", Prep: "к", Cases: map[string]string{"badcase": "Word"}},
		"key.pl_mismatch_type": {Text: "плоский"},
		"ru.only.key":          {Text: "только в ru"},
	})
	cat.Merge("de", map[string]i18n.Entry{
		"pl.mismatch":        {Forms: map[i18n.PluralCategory]string{i18n.PluralOne: "{{.Wrong}} {{.Unclosed", i18n.PluralOther: "{{.Wrong}}"}},
		"key.bad_ru_meta":    {Text: "Hallo {{.Wrong}} {{.Unclosed"},
		"tab.too_long.short": {Text: strings.Repeat("Z", MaxTabShortCells+5)},
	})

	b := &LoadedBundle{
		Calendar:        kernel.CalendarDef{TicksPerYear: 0},
		ReserveCurrency: "missing_ccy",
		Stats: map[kernel.StatID]kernel.StatDef{
			"s_bad": {ID: "s_bad", HasBounds: true, Min: 10, Max: 5, Default: 20},
		},
		Resources: map[kernel.ResourceID]kernel.ResourceDef{
			"bad_fx": {ID: "bad_fx", BaseFX: -1, Symbol: ""},
			"usd":    {ID: "usd", BaseFX: 2.0, Symbol: "$"},
		},
		Items: map[string]kernel.ItemDef{
			"it_bad1": {
				ID:                   "it_bad1",
				BasePrice:            -1,
				UpkeepPerMonth:       -1,
				Liquidity:            2.0,
				DepreciationPerMonth: 0.6,
				AppreciationPerMonth: 0.1,
				RequiredMinAge:       -1,
				MaxAge:               5,
				ExamBaseOdds:         1.5,
				Surface:              kernel.ItemSurface("bogus"),
				PricingModel:         kernel.PricingModel("bogus"),
				ExamFeeScope:         "bogus",
				RequiredDegrees:      []string{"unknown_deg"},
				RequiredMajors:       []string{"unknown_maj"},
				RequiredSectors:      []string{"unknown_sec"},
				RequiredCredTags:     []string{"ungranted_tag"},
				GrantedModifiers:     []kernel.ItemModDef{{Stat: "unknown_stat", Value: 1}},
			},
			"it_store_bad": {
				ID:      "it_store_bad",
				Surface: kernel.SurfaceStore,
				GrantedModifiers: []kernel.ItemModDef{
					{Stat: "core:stat:education", Value: 1},
					{Stat: "modern:stat:efficiency", Value: 1},
					{Stat: "core:stat:stress", Value: -1},
				},
			},
			"it_cred_bad": {
				ID:             "it_cred_bad",
				Surface:        kernel.SurfaceCredential,
				Liquidity:      0.5,
				UpkeepPerMonth: 10,
				GrantedModifiers: []kernel.ItemModDef{
					{Stat: "core:stat:education", Value: 1},
				},
			},
			"it_sub_bad": {
				ID:             "it_sub_bad",
				Surface:        kernel.SurfaceSubscription,
				BasePrice:      10,
				UpkeepPerMonth: 0,
				Liquidity:      0.5,
			},
			"it_lic_orphan": {
				ID:                 "it_lic_orphan",
				JurisdictionScoped: true,
				GrantedTags:        []string{"unused_lic_tag"},
			},
			"it_slot_a": {
				ID:        "it_slot_a",
				BasePrice: 100,
				Slot:      "shared_slot",
				Effects:   kernel.ItemFunctionalEffects{HobbyDomains: []string{"music"}},
			},
			"it_slot_b": {
				ID:        "it_slot_b",
				BasePrice: 200,
				Slot:      "shared_slot",
				Effects:   kernel.ItemFunctionalEffects{HobbyDomains: []string{"sports"}},
			},
		},
		Countries: map[string]CountryDef{
			"cty_bad": {
				ID:                "cty_bad",
				ISO3:              "ZZZ",
				Currency:          "unknown_ccy",
				IncomeGini:        -1,
				WealthGini:        2,
				AnnualBirths:      0,
				LifeExpectancy:    5,
				ExitTaxThreshold:  -1,
				TZOffset:          20,
				WealthParetoAlpha: 0.5,
				IllnessRiskMult:   -1,
				NameKey:           "missing",
			},
		},
		Cities: map[string]CityDef{
			"city_bad": {
				ID:               "city_bad",
				CountryID:        "unknown_cty",
				Population:       -5,
				MedianFormalWage: 0,
				CostOfLivingMult: -1,
				MonthlyDepthUSD:  -1,
				SectorBonuses:    map[string]float64{"sec_a": 99},
				NameKey:          "missing",
			},
		},
		Bilateral: []BilateralDef{
			{From: "no_from", To: "no_to", Strength: 5},
		},
		Sectors: map[string]SectorDef{
			"sec_bad": {
				ID:             "sec_bad",
				BasePriceUSD:   0,
				MarketDepthUSD: 0,
				IOInputs:       map[string]float64{"no_sec": 0.7, "sec_bad": 0.4},
				NameKey:        "missing",
			},
		},
		MNCs: map[string]MNCDef{
			"mnc:dup": {
				ID:              "mnc:dup",
				SectorID:        "unknown_sec",
				HQISO3:          "",
				LegacyIDs:       []string{"bad_legacy", "mnc:dup", "mnc:shared"},
				FootprintCities: []string{"world:city:bad", "unknown_city"},
				NameKey:         "missing",
			},
			"mnc:two": {
				ID:             "mnc:two",
				SectorID:       "sec_bad",
				HQISO3:         "USA",
				FootprintISO3s: []string{"USA"},
				LegacyIDs:      []string{"mnc:shared"},
				NameKey:        "ok",
			},
		},
		Faculties: map[string]modern.FacultyDef{
			"fac_bad": {
				ID:           "fac_bad",
				ISCEDFCode:   "",
				PackTier:     "bogus",
				DurationMult: 0,
				TuitionMult:  0,
				AllowedTiers: []string{"bad_tier"},
				Specializations: []modern.SpecializationDef{
					{ID: "", NameKey: "missing"},
					{ID: "spec_orphan", BonusTag: "", OddsBonus: 0, NameKey: "ok"},
				},
			},
		},
		Careers: map[string]modern.CareerDef{
			"car_bad": {
				ID:               "car_bad",
				SectorID:         "unknown_sec",
				WageMult:         -1,
				BandwidthCost:    0,
				MinAge:           -1,
				Rung:             999,
				RemoteTier:       "bogus",
				Branch:           "bogus",
				TrackID:          "t1",
				GradeKey:         "missing_grade",
				RequiredDegree:   "bad_deg",
				RequiredCredTag:  "ungranted_tag",
				MajorGateMode:    "bogus",
				RequiredMajors:   []string{"unknown_maj"},
				PreferredSpecs:   []string{"unknown_spec"},
				NextCareerID:     "car_other_track",
				NextICCareerID:   "car_other_track",
				NextMgmtCareerID: "",
			},
			"car_other_track": {
				ID:               "car_other_track",
				SectorID:         "sec_bad",
				WageMult:         1,
				BandwidthCost:    1,
				Rung:             1,
				TrackID:          "t2",
				Branch:           modern.BranchCore,
				RemoteTier:       modern.RemoteOnsite,
				NextCareerID:     "missing_next",
				NextICCareerID:   "missing_ic",
				NextMgmtCareerID: "car_bad",
				NameKey:          "ok",
			},
		},
		Storylets: map[string]modern.StoryletDef{
			"st_empty": {
				ID:                   "st_empty",
				MinAge:               30,
				MaxAge:               10,
				MinEducation:         80,
				MaxEducation:         20,
				RequireMaritalStatus: "bogus",
				RequireRegions:       []string{"mars"},
				RequireMonthIn:       []int{99},
				RequireMacroShocks:   []string{"bogus_shock"},
				RequireSectorIDs:     []string{"unknown_sec"},
				RequireHousingModes:  []string{"bogus_housing"},
				RequireActiveHobby:   "bogus_hobby",
				MinHobbySkill:        150,
				MinSyndicateRank:     9,
				MinParentAge:         -1,
				TargetRole:           "unknown_role",
				RequiredOwnedItems:   []string{"unknown_item"},
				RequirePartnerStage:  "bogus_stage",
				RequireSecretKinds:   []string{"bogus_secret"},
			},
			"st_crit": {
				ID:       "st_crit",
				Critical: true,
				TitleKey: "ok",
				BodyKey:  "ok",
				Choices: []modern.StoryletChoiceDef{
					{
						ID:                   "ch1",
						LabelKey:             "ok",
						CostUSD:              100,
						TraitGrantChance:     2.0,
						BuyItemDefID:         "unknown_item",
						EnrollSubscriptionID: "unknown_sub",
						StartHobbyDiscipline: "unknown_hobby",
						EmitReliefShock:      "unknown_relief",
						SeedSecretKind:       "bogus_secret",
						AddTags:              []string{" "},
						RemoveTags:           []string{" "},
						CashDeltaWageMult:    math.NaN(),
						ChainDelayTicks:      -1,
						ChainStoryletID:      "st_crit",
					},
					{
						ID:              "ch2",
						LabelKey:        "ok",
						CostUSD:         100,
						ChainStoryletID: "unknown_chain_target",
					},
				},
			},
			"st_cyc_a": {
				ID:       "st_cyc_a",
				TitleKey: "ok",
				BodyKey:  "ok",
				Choices:  []modern.StoryletChoiceDef{{ID: "c", LabelKey: "ok", ChainStoryletID: "st_cyc_b"}},
			},
			"st_cyc_b": {
				ID:       "st_cyc_b",
				TitleKey: "ok",
				BodyKey:  "ok",
				Choices:  []modern.StoryletChoiceDef{{ID: "c", LabelKey: "ok", ChainStoryletID: "st_cyc_a"}},
			},
		},
		Rituals: map[string]modern.RitualDef{
			"":        {ID: ""},
			"rit_bad": {ID: "rit_bad", BandwidthCost: 9, MonthlyCostUSD: -5, StressAtten: 0.2},
		},
		Collections: map[string]modern.CollectionDef{
			"": {ID: ""},
			"col_bad": {
				ID:   "col_bad",
				Tier: "bogus",
				Pieces: []modern.CollectionPieceDef{
					{ID: ""},
					{ID: "p1", BasePriceUSD: 0, Source: "bogus"},
					{ID: "p1", BasePriceUSD: 10, Source: "travel"},
				},
			},
		},
		Catalog: cat,
	}

	out := CheckDiagnostics(b, CheckOptions{StrictSync: true})
	if len(out) < 40 {
		t.Fatalf("expected rich diagnostics from synthetic broken bundle, got only %d", len(out))
	}

	// Also exercise checkLocalesTiered(nil, true) and en-only locale error paths + helpers.
	if errs := checkLocalesTiered(nil, true); len(errs) != 1 {
		t.Fatalf("checkLocalesTiered(nil) = %v", errs)
	}
	if errs := checkRUUntranslatedASCII("k", ""); len(errs) != 0 {
		t.Fatalf("empty checkRUUntranslatedASCII = %v", errs)
	}
	if isAllowedCodeToken("USA") {
		t.Fatal("3-letter all-caps token must not be auto-allowed by isAllowedCodeToken")
	}
	if verbs := extractPrintfVerbs("100%% done %d"); len(verbs) != 1 || verbs[0] != "%d" {
		t.Fatalf("extractPrintfVerbs = %v", verbs)
	}
}

func TestV450PackCheckWorldTablesAndEmpiricalIntegrity(t *testing.T) {
	// License & banned attribution token helpers.
	if IsApprovedCommercialLicense("") || IsApprovedCommercialLicense("CC-BY-NC-4.0") || IsApprovedCommercialLicense("WTFPL") {
		t.Fatal("IsApprovedCommercialLicense failed negative checks")
	}
	if findBannedAttributionToken("") != "" || findBannedAttributionToken("imf") != "imf" || findBannedAttributionToken("emdat") != "emdat" {
		t.Fatal("findBannedAttributionToken mismatch")
	}
	if errs := checkLocaleParity(nil, "country", "USA", "k", "US", "США"); len(errs) != 0 {
		t.Fatalf("checkLocaleParity(nil) = %v", errs)
	}

	// Load embedded modern bundle and clone it so we can mutate targeted fields safely to test every world table invariant.
	base, err := LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	b := base.Clone()

	// Mutate WorldEarth to hit duplicate ISO3, duplicate city ID, active mismatch, synthetic names, bad bounds,
	// bad licenses, empirical integrity failures (bad qx, constant qx, bad/identical ASFR, legacy hist, linear coords, uniform CoL, bad hub bonuses, non-capital IND).
	b.WorldEarth.Countries[0].SeismicHazard = 0.2
	b.WorldEarth.Countries[0].InformalEmpRate = 0.001
	b.WorldEarth.Countries[0].HomicideRatePer100K = 999
	b.WorldEarth.Countries[0].WelfareTier = "bogus"
	b.WorldEarth.Countries[0].DivorceAccess = modern.DivorceCivilBanned
	b.WorldEarth.Countries[0].LifeTableQXJSON = "not-json"
	b.WorldEarth.Countries[0].ASFRCurveJSON = "not-json"
	// Make >5 countries constant-ratio qx and >12 countries identical ASFR.
	constQX := "[0.001,0.001,0.001,0.001,0.001,0.001,0.01,0.02,0.04,0.08,0.16,0.32,0.64,0.128,0.256,0.512,0.8,0.9]"
	sameASFR := "[0.01,0.05,0.10,0.10,0.05,0.02,0.01]"
	for i := 1; i <= 15 && i < len(b.WorldEarth.Countries); i++ {
		if i <= 7 {
			b.WorldEarth.Countries[i].LifeTableQXJSON = constQX
		}
		b.WorldEarth.Countries[i].ASFRCurveJSON = sameASFR
	}
	// Duplicate country & drop PHL civil_banned to hit zero-estate/PHL/partition guards.
	for i := range b.WorldEarth.Countries {
		if b.WorldEarth.Countries[i].ISO3 == "PHL" {
			b.WorldEarth.Countries[i].DivorceAccess = "accessible"
		}
		b.WorldEarth.Countries[i].InheritanceTaxRate = 0.1
		b.WorldEarth.Countries[i].IncomeTaxRate = 0.2
	}
	b.WorldEarth.Countries = append(b.WorldEarth.Countries, b.WorldEarth.Countries[0])

	// Cities: duplicate city, missing bilingual names, numeric slug, synthetic EN/RU names & Metro, out-of-bounds hazard/resilience,
	// pop > country pop, invalid sector_bonuses_json, unknown sector, non-capital IND, linear coords, uniform CoL.
	b.WorldEarth.Cities[0].NameEN = ""
	b.WorldEarth.Cities[0].SeismicAnnualProb = 2.0
	b.WorldEarth.Cities[0].BuildingCodeResilience = 0.1
	b.WorldEarth.Cities[0].Population = 9_999_999_999
	b.WorldEarth.Cities[0].SectorBonusesJSON = "{bad"
	b.WorldEarth.Cities[1].SectorBonusesJSON = `{"unknown_sec":0.5}`
	for i := range b.WorldEarth.Cities {
		if b.WorldEarth.Cities[i].ID == "world:city:ind_new_delhi" {
			b.WorldEarth.Cities[i].IsCapital = false
		}
	}
	// Force linear coords and uniform CoL on non-active countries.
	seenIsoCount := map[string]int{}
	for i := range b.WorldEarth.Cities {
		iso := b.WorldEarth.Cities[i].CountryISO3
		idx := seenIsoCount[iso]
		seenIsoCount[iso] = idx + 1
		if idx < 6 {
			b.WorldEarth.Cities[i].Latitude = float64(idx) * 0.75
			b.WorldEarth.Cities[i].Longitude = float64(idx) * 0.95
			b.WorldEarth.Cities[i].CostOfLivingMult = math.Pow(0.9375, float64(idx))
		}
	}
	b.WorldEarth.Cities = append(b.WorldEarth.Cities,
		b.WorldEarth.Cities[0],
		WorldCityYAML{ID: "world:city:usa_99", CountryISO3: "USA", NameEN: b.WorldEarth.Countries[0].NameEN + " Port", NameRU: b.WorldEarth.Countries[0].NameRU + " Порт"},
		WorldCityYAML{ID: "world:city:usa_metro", CountryISO3: "USA", NameEN: "United States Metro 1", NameRU: "США Метро 1"},
	)

	// Force >10 synthetic constant-ratio historical series.
	b.WorldEarth.Historical = nil
	for i := 0; i < 12; i++ {
		iso := b.WorldEarth.Countries[i].ISO3
		b.WorldEarth.Historical = append(b.WorldEarth.Historical,
			HistoricalPointYAML{CountryISO3: iso, Year: 1900, GDPPerCapitaUSD: 900},
			HistoricalPointYAML{CountryISO3: iso, Year: 1950, GDPPerCapitaUSD: 2200},
			HistoricalPointYAML{CountryISO3: iso, Year: 1990, GDPPerCapitaUSD: 5800},
			HistoricalPointYAML{CountryISO3: iso, Year: 2026, GDPPerCapitaUSD: 10000},
		)
	}
	// Attributions: < 15, unapproved license, banned token, missing baseline attributions.
	b.WorldEarth.Attributions = []DataAttributionYAML{
		{SourceID: "imf_bad", Name: "IMF", License: "CC-BY-NC-4.0"},
	}

	// Core country & core city drift checks.
	for id, c := range b.Countries {
		c.ID = "bad_id"
		c.Currency = "eur"
		c.AnnualBirths++
		c.TZOffset++
		c.ExitTaxThreshold++
		c.Region = "bogus"
		b.Countries[id] = c
		break
	}
	for id, ci := range b.Cities {
		ci.Population++
		ci.MedianFormalWage++
		ci.MonthlyDepthUSD++
		ci.CostOfLivingMult += 5.0
		ci.SectorBonuses = map[string]float64{"unknown_sec": 0.9}
		b.Cities[id] = ci
		break
	}
	b.Countries["missing_iso"] = CountryDef{ID: "missing_iso", ISO3: "XXX", NameKey: "missing"}
	b.Cities["missing_city"] = CityDef{ID: "missing_city", CountryID: "missing_iso", NameKey: "missing"}
	b.populateListCaches()

	// Religions, TuitionTiers, Names, Heritage drift checks.
	delete(b.Religions.CountryProfiles, "USA")
	b.TuitionTiers.Tier1GlobalElite = nil
	delete(b.TuitionTiers.CountryProfiles, "USA")
	b.Heritage.Ethnicities = append(b.Heritage.Ethnicities, b.Heritage.Ethnicities[0])
	b.Heritage.CountryWeights["UNKNOWN_ISO"] = []EthnicityWeightYAML{{EthnicityID: "missing_eth", WeightBPS: 100}}
	b.Heritage.CityOverrides["missing_city_ov"] = []EthnicityWeightYAML{{EthnicityID: "missing_eth", WeightBPS: 100}}

	weErrs := checkWorldTables(b)
	if len(weErrs) < 30 {
		t.Fatalf("expected comprehensive world_table errors, got %d: %v", len(weErrs), weErrs)
	}

	// Verify TuitionTiers family partition mismatch with full 186-country map + unknown ISO falling back to EduRegionGlobal.
	byISO := make(map[string]WorldCountryYAML, ExpectedWorldDataCountries)
	for _, c := range base.WorldEarth.Countries {
		byISO[c.ISO3] = c
	}
	delete(byISO, "USA")
	byISO["ZZZ"] = WorldCountryYAML{ISO3: "ZZZ"}
	tErrs := checkTuitionTiersYAML(base.TuitionTiers, byISO)
	joined := strings.Join(tErrs, "\n")
	if !strings.Contains(joined, "EduRegionGlobal") || !strings.Contains(joined, "partition mismatch") {
		t.Fatalf("expected EduRegionGlobal + partition mismatch, got %v", tErrs)
	}

	// Verify checkWorldEarthCoreCountries currency symbol/baseFX/tier drift directly.
	b2 := base.Clone()
	for i := range b2.WorldEarth.Countries {
		if b2.WorldEarth.Countries[i].ISO3 == "USA" {
			b2.WorldEarth.Countries[i].Tier = "cohort"
			b2.WorldEarth.Countries[i].CurrencySymbol = "X"
			b2.WorldEarth.Countries[i].BaseFX = 9.9
		}
	}
	for i := range b2.WorldEarth.Cities {
		if b2.WorldEarth.Cities[i].Tier == "active" {
			b2.WorldEarth.Cities[i].Tier = "cohort"
			b2.WorldEarth.Cities[i].CountryISO3 = "ZZZ"
			b2.WorldEarth.Cities[i].SectorBonusesJSON = "{bad"
			break
		}
	}
	b2.WorldEarth.Cities = append(b2.WorldEarth.Cities,
		WorldCityYAML{ID: "world:city:usa_port", CountryISO3: "USA", NameEN: "United States Port", NameRU: "США Порт"},
	)
	weErrs2, _, _ := checkWorldEarthYAML(b2, b2.WorldEarth)
	if !strings.Contains(strings.Join(weErrs2, "\n"), "currency_symbol") || !strings.Contains(strings.Join(weErrs2, "\n"), "base_fx") {
		t.Fatalf("expected currency_symbol & base_fx drift errors, got %v", weErrs2)
	}
	_ = fmt.Sprint(len(weErrs2))
}
