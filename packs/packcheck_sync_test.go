package packs_test

import (
	"fmt"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/packs"
)

func buildValidSyncSnapshotForPackTest(b *packs.LoadedBundle) packs.WorldDataSyncSnapshot {
	countries := make([]packs.WorldDataSyncCountry, 0, packs.ExpectedWorldDataCountries)
	cities := make([]packs.WorldDataSyncCity, 0, packs.ExpectedWorldDataCities)

	for _, cdef := range b.CountryList() {
		res := b.Resources[cdef.Currency]
		countries = append(countries, packs.WorldDataSyncCountry{
			ISO3:                cdef.ISO3,
			Tier:                "active",
			NameEN:              b.Catalog.Bundles["en"][cdef.NameKey].Text,
			NameRU:              b.Catalog.Bundles["ru"][cdef.NameKey].Text,
			Region:              cdef.Region,
			CurrencyCode:        strings.ToUpper(string(cdef.Currency)),
			CurrencySymbol:      res.Symbol,
			BaseFX:              res.BaseFX,
			AnnualBirths:        cdef.AnnualBirths,
			TZOffset:            cdef.TZOffset,
			GDPPerCapitaUSD:     cdef.GDPPerCapitaUSD,
			PotentialGDP:        cdef.PotentialGDP,
			TargetInflation:     cdef.TargetInflation,
			NaturalUnemp:        cdef.NaturalUnemp,
			NeutralRate:         cdef.NeutralRate,
			InitGDPGrowth:       cdef.InitGDP,
			InitInflation:       cdef.InitInflation,
			InitPolicyRate:      cdef.InitPolicyRate,
			InitUnemployment:    cdef.InitUnemployment,
			InitStability:       cdef.InitStability,
			IncomeTaxRate:       cdef.IncomeTaxRate,
			CapGainsTaxRate:     cdef.CapGainsTaxRate,
			InheritanceTaxRate:  cdef.InheritanceTaxRate,
			ExitTaxThresholdUSD: int64(cdef.ExitTaxThreshold),
			LifeExpectancy:      cdef.LifeExpectancy,
			IncomeGini:          cdef.IncomeGini,
			WealthGini:          cdef.WealthGini,
			WealthParetoAlpha:   cdef.WealthParetoAlpha,
			PrimaryEnrollRate:   cdef.PrimaryEnrollRate,
			SecondaryEnrollRate: cdef.SecondaryEnrollRate,
			TertiaryEnrollRate:  cdef.TertiaryEnrollRate,
			ChildLabourRate:     cdef.ChildLabourRate,
			IllnessRiskMult:     cdef.IllnessRiskMult,
			SeismicHazard:       0.0,
			HomicideRatePer100K: 2.5,
			InformalEmpRate:     0.25,
		})
	}
	seenCountryISO := make(map[string]bool, len(countries))
	for _, c := range countries {
		seenCountryISO[c.ISO3] = true
	}
	var extraISOs []string
	seenExtra := make(map[string]bool)
	for _, mnc := range b.MNCList() {
		for _, cID := range mnc.FootprintCities {
			if slug, ok := strings.CutPrefix(cID, "world:city:"); ok && len(slug) >= 3 {
				iso := strings.ToUpper(slug[:3])
				if !seenCountryISO[iso] && !seenExtra[iso] {
					seenExtra[iso] = true
					extraISOs = append(extraISOs, iso)
				}
			}
		}
	}
	for _, sc := range b.ScenarioList() {
		for _, iso := range []string{sc.Start.CountryISO3, sc.Start.CitizenshipISO3} {
			if iso != "" && !seenCountryISO[iso] && !seenExtra[iso] {
				seenExtra[iso] = true
				extraISOs = append(extraISOs, iso)
			}
		}
	}
	extraIdx := 0
	for i := len(countries); i < packs.ExpectedWorldDataCountries; i++ {
		iso := fmt.Sprintf("X%02d", i)
		if extraIdx < len(extraISOs) {
			iso = extraISOs[extraIdx]
			extraIdx++
		}
		inh := 0.0
		pit := 0.15
		if i < 16 {
			pit = 0.0
		}
		if i > 80 {
			inh = 0.10
		}
		countries = append(countries, packs.WorldDataSyncCountry{
			ISO3:                iso,
			Tier:                "cohort",
			NameEN:              "Country " + iso,
			NameRU:              "Страна " + iso,
			Region:              "europe",
			IncomeTaxRate:       pit,
			InheritanceTaxRate:  inh,
			HomicideRatePer100K: 1.5,
			InformalEmpRate:     0.20,
		})
	}
	// Populate valid exact 186-country partition enums:
	// Union: 40 ME, 13 CU, 74 UL, 49 CP, 10 CC
	// LGR: 27 S, 49 M, 110 R
	// Med: 34 A, 68 G, 84 B
	// Uni: 16 T1, 56 T2, 71 T3, 43 T4
	// Conscription: 40 T3(universal), 21 T2(selective), 26 T1(suspended), 99 T0(volunteer)
	for i := range countries {
		switch {
		case i < 40:
			countries[i].UnionTier = string(modern.UnionMarriageEqual)
		case i < 53:
			countries[i].UnionTier = string(modern.UnionCivilUnion)
		case i < 127:
			countries[i].UnionTier = string(modern.UnionUnrecognizedLegal)
		case i < 176:
			countries[i].UnionTier = string(modern.UnionCriminalizedPrison)
		default:
			countries[i].UnionTier = string(modern.UnionCriminalizedCapital)
		}
		switch {
		case i < 27:
			countries[i].GenderLGRTier = string(modern.GenderLGRSelfID)
		case i < 76:
			countries[i].GenderLGRTier = string(modern.GenderLGRMedGated)
		default:
			countries[i].GenderLGRTier = string(modern.GenderLGRRestricted)
		}
		switch {
		case i < 34:
			countries[i].GenderMedTier = string(modern.GenderMedAccessible)
		case i < 102:
			countries[i].GenderMedTier = string(modern.GenderMedClinicalGated)
		default:
			countries[i].GenderMedTier = string(modern.GenderMedBanned)
		}
		switch {
		case i < 16:
			countries[i].MaxUniTier = string(modern.UniTier1GlobalElite)
		case i < 72:
			countries[i].MaxUniTier = string(modern.UniTier2NationalFlagship)
		case i < 143:
			countries[i].MaxUniTier = string(modern.UniTier3StandardRegional)
		default:
			countries[i].MaxUniTier = string(modern.UniTier4OpenUnderresourced)
		}
		countries[i].HasConscriptionTier = true
		switch {
		case i < 40:
			countries[i].ConscriptionTier = int(modern.ConscriptionTierUniversalActive)
		case i < 61:
			countries[i].ConscriptionTier = int(modern.ConscriptionTierSelectiveLottery)
		case i < 87:
			countries[i].ConscriptionTier = int(modern.ConscriptionTierDeJureSuspended)
		default:
			countries[i].ConscriptionTier = int(modern.ConscriptionTierVolunteerOrNone)
		}
	}

	cityByCountry := make(map[string]int, len(countries))
	capByCountry := make(map[string]bool, len(countries))
	for _, ciDef := range b.CityList() {
		iso := b.Countries[ciDef.CountryID].ISO3
		cityByCountry[iso]++
		isCap := !capByCountry[iso]
		capByCountry[iso] = true
		cities = append(cities, packs.WorldDataSyncCity{
			ID:                     ciDef.ID,
			CountryISO3:            iso,
			Tier:                   "active",
			NameEN:                 b.Catalog.Bundles["en"][ciDef.NameKey].Text,
			NameRU:                 b.Catalog.Bundles["ru"][ciDef.NameKey].Text,
			Population:             ciDef.Population,
			MedianFormalWage:       int64(ciDef.MedianFormalWage),
			CostOfLivingMult:       ciDef.CostOfLivingMult,
			PropertyIndex:          ciDef.PropertyIndex,
			RentIndex:              ciDef.RentIndex,
			MonthlyDepthUSD:        int64(ciDef.MonthlyDepthUSD),
			IsCapital:              isCap,
			BuildingCodeResilience: 0.75,
			SectorBonuses:          ciDef.SectorBonuses,
		})
	}
	seenCities := make(map[string]bool, len(cities))
	for _, ci := range cities {
		seenCities[ci.ID] = true
	}
	for _, mnc := range b.MNCList() {
		for _, cID := range mnc.FootprintCities {
			if seenCities[cID] || !strings.HasPrefix(cID, "world:city:") {
				continue
			}
			seenCities[cID] = true
			slug := strings.TrimPrefix(cID, "world:city:")
			iso := ""
			if len(slug) >= 3 {
				iso = strings.ToUpper(slug[:3])
			}
			cityByCountry[iso]++
			isCap := !capByCountry[iso]
			capByCountry[iso] = true
			cities = append(cities, packs.WorldDataSyncCity{
				ID:                     cID,
				CountryISO3:            iso,
				Tier:                   "cohort",
				NameEN:                 fmt.Sprintf("%s Hub (%s)", iso, slug),
				NameRU:                 fmt.Sprintf("%s Центр (%s)", iso, slug),
				IsCapital:              isCap,
				BuildingCodeResilience: 0.60,
			})
		}
	}
	for _, c := range countries {
		for cityByCountry[c.ISO3] < 6 {
			idx := cityByCountry[c.ISO3]
			isCap := !capByCountry[c.ISO3]
			capByCountry[c.ISO3] = true
			cityByCountry[c.ISO3]++
			hubLetter := string(rune('a' + idx))
			cities = append(cities, packs.WorldDataSyncCity{
				ID:                     fmt.Sprintf("world:city:%s_hub_%s", strings.ToLower(c.ISO3), hubLetter),
				CountryISO3:            c.ISO3,
				Tier:                   "cohort",
				NameEN:                 fmt.Sprintf("%s City %s", c.ISO3, strings.ToUpper(hubLetter)),
				NameRU:                 fmt.Sprintf("%s Город %s", c.ISO3, strings.ToUpper(hubLetter)),
				IsCapital:              isCap,
				BuildingCodeResilience: 0.60,
			})
		}
	}

	attrIDs := []string{"worldbank_v2", "un_wpp_2024", "ilostat", "oecd_sdmx"}
	attrs := []packs.WorldDataSyncAttribution{
		{SourceID: "worldbank_v2", Name: "World Bank WDI", License: "CC BY 4.0", URL: "https://api.worldbank.org/v2/", Citation: "World Bank Open Data"},
		{SourceID: "un_wpp_2024", Name: "UN DESA WPP 2024", License: "CC BY 3.0 IGO", URL: "https://population.un.org/wpp/", Citation: "UN Population Division"},
		{SourceID: "ilostat", Name: "ILOSTAT", License: "CC BY 4.0", URL: "https://ilostat.ilo.org/data/bulk/", Citation: "ILO Open Access"},
		{SourceID: "oecd_sdmx", Name: "OECD SDMX", License: "CC BY 4.0", URL: "https://sdmx.oecd.org/", Citation: "OECD Open Access"},
	}
	for len(attrIDs) < 15 {
		id := fmt.Sprintf("open_src_%02d", len(attrIDs))
		attrIDs = append(attrIDs, id)
		attrs = append(attrs, packs.WorldDataSyncAttribution{
			SourceID: id,
			Name:     "Clean Open Source",
			License:  "Public Domain",
			URL:      "https://example.org/",
			Citation: "Verified commercial-safe statistical table.",
		})
	}
	return packs.WorldDataSyncSnapshot{
		SchemaVersion:        3,
		SchemaDigest:         "0123456789abcdef",
		ExpectedDigest:       "0123456789abcdef",
		Countries:            countries,
		Cities:               cities,
		AttributionSourceIDs: attrIDs,
		Attributions:         attrs,
		WeightGroups: []packs.WorldDataSyncWeightGroup{
			{Kind: "country_ethnicity", ScopeID: "USA", RowCount: 8, SumBPS: modern.HeritageTotalBPS},
		},
	}
}

func TestCheckWithWorldDataPassesAndCatchesAllDrift(t *testing.T) {
	t.Parallel()

	b, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	snap := buildValidSyncSnapshotForPackTest(b)
	if err := packs.CheckWithWorldData(b, snap); err != nil {
		t.Fatalf("expected valid snapshot to pass CheckWithWorldData, got: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*packs.WorldDataSyncSnapshot)
	}{
		{"wrong schema version", func(s *packs.WorldDataSyncSnapshot) { s.SchemaVersion = 2 }},
		{"empty schema digest", func(s *packs.WorldDataSyncSnapshot) { s.SchemaDigest = "" }},
		{"digest mismatch", func(s *packs.WorldDataSyncSnapshot) { s.SchemaDigest = "tampered" }},
		{"country cardinality & missing active", func(s *packs.WorldDataSyncSnapshot) {
			s.Countries[0].ISO3 = "ZZZ"
		}},
		{"city count not 6 and 0 capitals", func(s *packs.WorldDataSyncSnapshot) {
			s.Cities[6].IsCapital = false
			s.Cities[6].CountryISO3 = s.Countries[7].ISO3
		}},
		{"active country tier mismatch", func(s *packs.WorldDataSyncSnapshot) { s.Countries[0].Tier = "cohort" }},
		{"core FX/currency/symbol mismatch", func(s *packs.WorldDataSyncSnapshot) {
			s.Countries[0].CurrencyCode = "ZZZ"
			s.Countries[0].CurrencySymbol = "?"
			s.Countries[0].BaseFX += 1.0
		}},
		{"core scalar drift", func(s *packs.WorldDataSyncSnapshot) {
			s.Countries[0].AnnualBirths++
			s.Countries[0].TZOffset++
			s.Countries[0].ExitTaxThresholdUSD++
			s.Countries[0].Region = "wrong"
			s.Countries[0].NameEN = "Wrong"
			s.Countries[0].NameRU = "Неверно"
		}},
		{"core city drift & unknown sector", func(s *packs.WorldDataSyncSnapshot) {
			s.Cities[0].Tier = "cohort"
			s.Cities[0].CountryISO3 = "DEU"
			s.Cities[0].Population++
			s.Cities[0].MedianFormalWage++
			s.Cities[0].MonthlyDepthUSD++
			s.Cities[0].CostOfLivingMult += 0.2
			s.Cities[0].PropertyIndex += 0.2
			s.Cities[0].RentIndex += 0.2
			s.Cities[0].NameEN = "Wrong"
			s.Cities[0].NameRU = "Неверно"
			s.Cities[0].SectorBonuses = map[string]float64{"unknown_sec": 0.1, "tech": 0.2}
		}},
		{"core city missing", func(s *packs.WorldDataSyncSnapshot) {
			s.Cities[0].ID = "world:city:missing"
		}},
		{"core city bonus map size drift", func(s *packs.WorldDataSyncSnapshot) {
			s.Cities[0].SectorBonuses = map[string]float64{"tech": 0.99}
		}},
		{"zero-estate and zero-PIT guards", func(s *packs.WorldDataSyncSnapshot) {
			for i := range s.Countries {
				s.Countries[i].InheritanceTaxRate = 0.10
				s.Countries[i].IncomeTaxRate = 0.20
			}
			s.Countries[0].InformalEmpRate = 0.99
			s.Countries[0].HomicideRatePer100K = 0.0
			s.Countries[0].SeismicHazard = 0.45
		}},
		{"city hazard and resilience bounds", func(s *packs.WorldDataSyncSnapshot) {
			s.Cities[0].SeismicAnnualProb = 1.5
			s.Cities[0].BuildingCodeResilience = 0.10
		}},
		{"partition mismatches", func(s *packs.WorldDataSyncSnapshot) {
			s.Countries[0].UnionTier = string(modern.UnionCivilUnion)
			s.Countries[0].GenderLGRTier = string(modern.GenderLGRMedGated)
			s.Countries[0].GenderMedTier = string(modern.GenderMedBanned)
			s.Countries[0].MaxUniTier = string(modern.UniTier4OpenUnderresourced)
			s.Countries[0].ConscriptionTier = int(modern.ConscriptionTierVolunteerOrNone)
		}},
		{"invalid weight group sum", func(s *packs.WorldDataSyncSnapshot) { s.WeightGroups[0].SumBPS = 9900 }},
		{"too few & prohibited attributions", func(s *packs.WorldDataSyncSnapshot) {
			s.AttributionSourceIDs = []string{"emdat_cred"}
			s.Attributions = nil
		}},
		{"missing required clean-room baseline attribution", func(s *packs.WorldDataSyncSnapshot) {
			s.AttributionSourceIDs[0] = "other_src"
			s.Attributions[0].SourceID = "other_src"
		}},
		{"reject non-commercial BY-NC license", func(s *packs.WorldDataSyncSnapshot) {
			s.Attributions[4].License = "CC BY-NC 4.0"
		}},
		{"reject share-alike BY-SA license", func(s *packs.WorldDataSyncSnapshot) {
			s.Attributions[4].License = "CC BY-SA 4.0"
		}},
		{"reject no-derivatives BY-ND license", func(s *packs.WorldDataSyncSnapshot) {
			s.Attributions[4].License = "CC BY-ND 4.0"
		}},
		{"reject proprietary/unlisted license", func(s *packs.WorldDataSyncSnapshot) {
			s.Attributions[4].License = "Custom Research Terms"
		}},
		{"reject empty license", func(s *packs.WorldDataSyncSnapshot) {
			s.Attributions[4].License = ""
		}},
		{"reject standalone NC token in source metadata", func(s *packs.WorldDataSyncSnapshot) {
			s.Attributions[4].Citation = "Restricted NC dataset"
		}},
		{"reject banned source tokens", func(s *packs.WorldDataSyncSnapshot) {
			s.Attributions[4].SourceID = "ilga_world"
			s.Attributions[5].SourceID = "pew_grl"
			s.Attributions[6].SourceID = "wvs_wave7"
			s.Attributions[7].SourceID = "who_gisah"
			s.Attributions[8].SourceID = "williams_gai"
			s.Attributions[9].SourceID = "unesco_uis"
			s.Attributions[10].SourceID = "unodc"
			s.Attributions[11].SourceID = "bis_opendata"
			s.Attributions[12].SourceID = "ef_epi"
			s.Attributions[13].SourceID = "world_policy"
		}},
		{"v0.19.2 186 field violations", func(s *packs.WorldDataSyncSnapshot) {
			s.Countries[0].EduFamily = modern.EduRegionGlobal
			s.Countries[0].SentencingTier = "bogus"
			s.Countries[0].DivorceAccess = modern.DivorceCivilBanned // USA != PHL
			s.Countries[0].HealthcareRegime = "utf"
			s.Countries[0].WelfareTier = "bogus"
		}},
		{"country cardinality drift", func(s *packs.WorldDataSyncSnapshot) { s.Countries = s.Countries[:180] }},
		{"synthetic city name & numeric ID", func(s *packs.WorldDataSyncSnapshot) {
			for i := range s.Cities {
				if s.Cities[i].Tier == "cohort" {
					cISO := s.Cities[i].CountryISO3
					cNameEN := cISO
					for _, c := range s.Countries {
						if c.ISO3 == cISO {
							cNameEN = c.NameEN
							break
						}
					}
					s.Cities[i].ID = fmt.Sprintf("world:city:%s_2", strings.ToLower(cISO))
					s.Cities[i].NameEN = cNameEN + " North"
					break
				}
			}
		}},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			bad := buildValidSyncSnapshotForPackTest(b)
			tc.mutate(&bad)
			if err := packs.CheckWithWorldData(b, bad); err == nil {
				t.Fatalf("expected CheckWithWorldData error for %s, got nil", tc.name)
			}
		})
	}
}
