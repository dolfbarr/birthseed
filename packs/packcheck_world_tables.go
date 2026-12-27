package packs

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
)

const (
	ExpectedWorldDataCountries = 186
	ExpectedWorldDataCities    = 1116
	SyncFloatEpsilon           = 1e-6
)

var approvedCommercialLicenses = map[string]bool{
	"Public Domain": true,
	"CC0":           true,
	"CC0 1.0":       true,
	"CC BY 3.0 IGO": true,
	"CC BY 4.0":     true,
	"CC BY":         true,
	"OGL v3.0":      true,
	"Unicode-3.0":   true,
}

// IsApprovedCommercialLicense reports whether license is strictly commercial-permissive.
func IsApprovedCommercialLicense(license string) bool {
	trimmed := strings.TrimSpace(license)
	if trimmed == "" {
		return false
	}
	low := strings.ToLower(trimmed)
	for _, bad := range []string{
		"by-nc", "-nc", "nc-", "non-commercial", "noncommercial",
		"by-sa", "sharealike", "share-alike",
		"by-nd", "noders", "no-derivatives",
		"all rights reserved", "proprietary", "scientific use", "open access terms",
	} {
		if strings.Contains(low, bad) {
			return false
		}
	}
	parts := strings.Split(trimmed, "/")
	if len(parts) == 0 {
		return false
	}
	for _, part := range parts {
		if !approvedCommercialLicenses[strings.TrimSpace(part)] {
			return false
		}
	}
	return true
}

func findBannedAttributionToken(text string) string {
	low := strings.ToLower(strings.TrimSpace(text))
	if low == "" {
		return ""
	}
	for _, bad := range []string{
		"non-commercial", "noncommercial", "by-nc", "by-sa", "by-nd",
		"-nc-", "_nc_", "emdat", "em-dat", "swiss",
		"ilga", "equaldex", "wvs", "pew", "williams",
		"who_gisah", "who_gho", "unesco_uis", "unodc", "bis_opendata",
		"v_dem", "v-dem", "ef_epi", "world_prison", "world_policy",
		"ethnologue", "human dignity",
		// v4.0.0 Tier 0.3 RED commercial ban tokens (Doc 28).
		"parline", "ihme", "mics", "acled", "gsdb",
		"wiid", "faolex", "bankofengland", "hmd_input", "hfd_input",
	} {
		if strings.Contains(low, bad) {
			return bad
		}
	}
	tokens := strings.FieldsFunc(low, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
	for _, tok := range tokens {
		switch tok {
		case "nc", "ipu", "imf", "gbd", "dhs", "jst":
			return tok
		}
	}
	return ""
}

func checkWorldTables(b *LoadedBundle) []string {
	var errs []string
	var byISO map[string]WorldCountryYAML
	var cityByID map[string]WorldCityYAML

	if b.WorldEarth != nil {
		weErrs, cMap, ciMap := checkWorldEarthYAML(b, b.WorldEarth)
		errs = append(errs, weErrs...)
		byISO = cMap
		cityByID = ciMap
	}
	if b.Religions != nil {
		errs = append(errs, checkReligionsYAML(b.Religions, byISO, cityByID)...)
	}
	if b.TuitionTiers != nil {
		errs = append(errs, checkTuitionTiersYAML(b.TuitionTiers, byISO)...)
	}
	if b.Names != nil {
		errs = append(errs, checkNamesYAML(b.Names, byISO)...)
	}
	if b.Heritage != nil {
		errs = append(errs, checkHeritageYAML(b.Heritage, b.Names, byISO, cityByID)...)
	}
	return errs
}

func checkWorldEarthYAML(b *LoadedBundle, we *WorldEarthPackData) ([]string, map[string]WorldCountryYAML, map[string]WorldCityYAML) {
	var errs []string
	byISO := make(map[string]WorldCountryYAML, len(we.Countries))
	activeCountries := 0
	for _, c := range we.Countries {
		if _, dup := byISO[c.ISO3]; dup {
			errs = append(errs, fmt.Sprintf("world_earth: duplicate country iso3 %q", c.ISO3))
		}
		byISO[c.ISO3] = c
		if c.Tier == "active" {
			activeCountries++
		}
	}
	citiesByCountry := make(map[string][]WorldCityYAML, len(we.Countries))
	cityByID := make(map[string]WorldCityYAML, len(we.Cities))
	activeCities := 0
	for _, ci := range we.Cities {
		if _, dup := cityByID[ci.ID]; dup {
			errs = append(errs, fmt.Sprintf("world_earth: duplicate city id %q", ci.ID))
		}
		cityByID[ci.ID] = ci
		citiesByCountry[ci.CountryISO3] = append(citiesByCountry[ci.CountryISO3], ci)
		if ci.Tier == "active" {
			activeCities++
		}
	}

	if len(we.Countries) != ExpectedWorldDataCountries {
		errs = append(errs, fmt.Sprintf("world_earth: country cardinality mismatch: got %d, want %d", len(we.Countries), ExpectedWorldDataCountries))
	}
	if len(we.Cities) != ExpectedWorldDataCities {
		errs = append(errs, fmt.Sprintf("world_earth: city cardinality mismatch: got %d, want %d", len(we.Cities), ExpectedWorldDataCities))
	}
	if activeCountries != len(b.Countries) {
		errs = append(errs, fmt.Sprintf("world_earth: active country count mismatch: yaml=%d, geography=%d", activeCountries, len(b.Countries)))
	}
	if activeCities != len(b.Cities) {
		errs = append(errs, fmt.Sprintf("world_earth: active city count mismatch: yaml=%d, geography=%d", activeCities, len(b.Cities)))
	}

	for _, c := range we.Countries {
		list := citiesByCountry[c.ISO3]
		if len(list) != 6 {
			errs = append(errs, fmt.Sprintf("world_earth: country %s expected 6 cities, got %d", c.ISO3, len(list)))
		}
		capitals := 0
		for _, ci := range list {
			if ci.IsCapital {
				capitals++
			}
		}
		if capitals != 1 {
			errs = append(errs, fmt.Sprintf("world_earth: country %s expected 1 capital city, got %d", c.ISO3, capitals))
		}
	}

	errs = append(errs, checkWorldEarthCoreCountries(b, byISO)...)
	errs = append(errs, checkWorldEarthCoreCities(b, cityByID)...)
	errs = append(errs, checkWorldEarthMNCAndScenarios(b, byISO, cityByID)...)
	errs = append(errs, checkWorldEarthAuthenticCities(we.Cities, byISO)...)
	errs = append(errs, checkWorldEarthV3BoundsAndLicenses(we)...)
	errs = append(errs, checkWorldEarthEmpiricalIntegrity(b, we, byISO, cityByID)...)
	return errs, byISO, cityByID
}

func checkWorldEarthCoreCountries(b *LoadedBundle, byISO map[string]WorldCountryYAML) []string {
	var errs []string
	for _, cdef := range b.CountryList() {
		wc, ok := byISO[cdef.ISO3]
		if !ok {
			errs = append(errs, fmt.Sprintf("world_earth: pack country %s missing", cdef.ISO3))
			continue
		}
		if wantID := "modern:country:" + strings.ToLower(wc.ISO3); cdef.ID != wantID {
			errs = append(errs, fmt.Sprintf("world_earth: country %s id mismatch: pack=%q want=%q", cdef.ISO3, cdef.ID, wantID))
		}
		if wc.Tier != "active" {
			errs = append(errs, fmt.Sprintf("world_earth: core country %s tier=%q, want active", cdef.ISO3, wc.Tier))
		}
		if res, okRes := b.Resources[cdef.Currency]; okRes {
			if strings.ToLower(wc.CurrencyCode) != string(cdef.Currency) {
				errs = append(errs, fmt.Sprintf("world_earth: core country %s currency_code=%q vs pack=%q", cdef.ISO3, wc.CurrencyCode, cdef.Currency))
			}
			if wc.CurrencySymbol != res.Symbol {
				errs = append(errs, fmt.Sprintf("world_earth: core country %s currency_symbol=%q vs resource=%q", cdef.ISO3, wc.CurrencySymbol, res.Symbol))
			}
			if !approxEq(wc.BaseFX, res.BaseFX) {
				errs = append(errs, fmt.Sprintf("world_earth: core country %s base_fx=%v vs resource=%v", cdef.ISO3, wc.BaseFX, res.BaseFX))
			}
		}
		cmpF := func(field string, pv, wv float64) {
			if !approxEq(pv, wv) {
				errs = append(errs, fmt.Sprintf("world_earth: country %s %s drift: pack=%v vs world_earth=%v", cdef.ISO3, field, pv, wv))
			}
		}
		if cdef.AnnualBirths != wc.AnnualBirths {
			errs = append(errs, fmt.Sprintf("world_earth: country %s annual_births drift: %d vs %d", cdef.ISO3, cdef.AnnualBirths, wc.AnnualBirths))
		}
		if cdef.TZOffset != wc.TZOffset {
			errs = append(errs, fmt.Sprintf("world_earth: country %s tz_offset drift: %d vs %d", cdef.ISO3, cdef.TZOffset, wc.TZOffset))
		}
		if int64(cdef.ExitTaxThreshold) != wc.ExitTaxThresholdUSD {
			errs = append(errs, fmt.Sprintf("world_earth: country %s exit_tax_threshold drift: %d vs %d", cdef.ISO3, cdef.ExitTaxThreshold, wc.ExitTaxThresholdUSD))
		}
		if cdef.Region != wc.Region {
			errs = append(errs, fmt.Sprintf("world_earth: country %s region drift: %q vs %q", cdef.ISO3, cdef.Region, wc.Region))
		}
		cmpF("potential_gdp", cdef.PotentialGDP, wc.PotentialGDP)
		cmpF("target_inflation", cdef.TargetInflation, wc.TargetInflation)
		cmpF("natural_unemp", cdef.NaturalUnemp, wc.NaturalUnemp)
		cmpF("neutral_rate", cdef.NeutralRate, wc.NeutralRate)
		cmpF("init_gdp", cdef.InitGDP, wc.InitGDPGrowth)
		cmpF("init_inflation", cdef.InitInflation, wc.InitInflation)
		cmpF("init_policy_rate", cdef.InitPolicyRate, wc.InitPolicyRate)
		cmpF("init_unemployment", cdef.InitUnemployment, wc.InitUnemployment)
		cmpF("init_stability", cdef.InitStability, wc.InitStability)
		cmpF("income_tax_rate", cdef.IncomeTaxRate, wc.IncomeTaxRate)
		cmpF("cap_gains_tax_rate", cdef.CapGainsTaxRate, wc.CapGainsTaxRate)
		cmpF("inheritance_tax_rate", cdef.InheritanceTaxRate, wc.InheritanceTaxRate)
		cmpF("life_expectancy", cdef.LifeExpectancy, wc.LifeExpectancy)
		cmpF("income_gini", cdef.IncomeGini, wc.IncomeGini)
		cmpF("wealth_gini", cdef.WealthGini, wc.WealthGini)
		cmpF("wealth_pareto_alpha", cdef.WealthParetoAlpha, wc.WealthParetoAlpha)
		cmpF("gdp_per_capita_usd", cdef.GDPPerCapitaUSD, wc.GDPPerCapitaUSD)
		cmpF("primary_enroll_rate", cdef.PrimaryEnrollRate, wc.PrimaryEnrollRate)
		cmpF("secondary_enroll_rate", cdef.SecondaryEnrollRate, wc.SecondaryEnrollRate)
		cmpF("tertiary_enroll_rate", cdef.TertiaryEnrollRate, wc.TertiaryEnrollRate)
		cmpF("child_labour_rate", cdef.ChildLabourRate, wc.ChildLabourRate)
		cmpF("illness_risk_mult", cdef.IllnessRiskMult, wc.IllnessRiskMult)
		errs = append(errs, checkLocaleParity(b.Catalog, "country", cdef.ISO3, cdef.NameKey, wc.NameEN, wc.NameRU)...)
	}
	return errs
}

func checkWorldEarthCoreCities(b *LoadedBundle, cityByID map[string]WorldCityYAML) []string {
	var errs []string
	for _, ciDef := range b.CityList() {
		wci, ok := cityByID[ciDef.ID]
		if !ok {
			errs = append(errs, fmt.Sprintf("world_earth: pack city %s missing", ciDef.ID))
			continue
		}
		if wci.Tier != "active" {
			errs = append(errs, fmt.Sprintf("world_earth: core city %s tier=%q, want active", ciDef.ID, wci.Tier))
		}
		if parent, okP := b.Countries[ciDef.CountryID]; !okP || parent.ISO3 != wci.CountryISO3 {
			errs = append(errs, fmt.Sprintf("world_earth: core city %s country_iso3=%q mismatch with pack country %q", ciDef.ID, wci.CountryISO3, ciDef.CountryID))
		}
		if ciDef.Population != wci.Population {
			errs = append(errs, fmt.Sprintf("world_earth: core city %s population drift: %d vs %d", ciDef.ID, ciDef.Population, wci.Population))
		}
		if int64(ciDef.MedianFormalWage) != wci.MedianFormalWage {
			errs = append(errs, fmt.Sprintf("world_earth: core city %s median_formal_wage drift: %d vs %d", ciDef.ID, ciDef.MedianFormalWage, wci.MedianFormalWage))
		}
		if int64(ciDef.MonthlyDepthUSD) != wci.MonthlyDepthUSD {
			errs = append(errs, fmt.Sprintf("world_earth: core city %s monthly_depth_usd drift: %d vs %d", ciDef.ID, ciDef.MonthlyDepthUSD, wci.MonthlyDepthUSD))
		}
		if !approxEq(ciDef.CostOfLivingMult, wci.CostOfLivingMult) || !approxEq(ciDef.PropertyIndex, wci.PropertyIndex) || !approxEq(ciDef.RentIndex, wci.RentIndex) {
			errs = append(errs, fmt.Sprintf("world_earth: core city %s col/prop/rent drift", ciDef.ID))
		}
		var sb map[string]float64
		if strings.TrimSpace(wci.SectorBonusesJSON) != "" {
			if err := json.Unmarshal([]byte(wci.SectorBonusesJSON), &sb); err != nil {
				errs = append(errs, fmt.Sprintf("world_earth: core city %s invalid sector_bonuses_json: %v", ciDef.ID, err))
			}
		}
		if len(ciDef.SectorBonuses) != len(sb) {
			errs = append(errs, fmt.Sprintf("world_earth: core city %s sector_bonuses len drift: %d vs %d", ciDef.ID, len(ciDef.SectorBonuses), len(sb)))
		} else {
			for k, pv := range ciDef.SectorBonuses {
				if _, okSec := b.Sectors[k]; !okSec {
					errs = append(errs, fmt.Sprintf("world_earth: core city %s unknown sector %q", ciDef.ID, k))
				}
				if wv, okW := sb[k]; !okW || !approxEq(pv, wv) {
					errs = append(errs, fmt.Sprintf("world_earth: core city %s sector_bonus[%q] drift: %v vs %v", ciDef.ID, k, pv, wv))
				}
			}
		}
		errs = append(errs, checkLocaleParity(b.Catalog, "city", ciDef.ID, ciDef.NameKey, wci.NameEN, wci.NameRU)...)
	}
	return errs
}

func checkWorldEarthMNCAndScenarios(b *LoadedBundle, byISO map[string]WorldCountryYAML, cityByID map[string]WorldCityYAML) []string {
	var errs []string
	for _, m := range b.MNCList() {
		for _, cID := range m.FootprintCities {
			if _, ok := cityByID[cID]; !ok {
				errs = append(errs, fmt.Sprintf("mnc %s footprint_city %q missing from world_earth cities", m.ID, cID))
			}
		}
	}
	for _, sc := range b.ScenarioList() {
		if sc.Start.CountryISO3 != "" {
			if _, ok := byISO[sc.Start.CountryISO3]; !ok {
				errs = append(errs, fmt.Sprintf("scenario %q start.country_iso3 %q not found in world_earth", sc.ID, sc.Start.CountryISO3))
			}
		}
		if sc.Start.CitizenshipISO3 != "" {
			if _, ok := byISO[sc.Start.CitizenshipISO3]; !ok {
				errs = append(errs, fmt.Sprintf("scenario %q start.citizenship_iso3 %q not found in world_earth", sc.ID, sc.Start.CitizenshipISO3))
			}
		}
		if sc.Start.CityDefID != "" {
			ci, ok := cityByID[sc.Start.CityDefID]
			if !ok {
				errs = append(errs, fmt.Sprintf("scenario %q start.city_def_id %q not found in world_earth", sc.ID, sc.Start.CityDefID))
			} else if sc.Start.CountryISO3 != "" && ci.CountryISO3 != sc.Start.CountryISO3 {
				errs = append(errs, fmt.Sprintf("scenario %q start.city_def_id %q belongs to %q, not %q", sc.ID, sc.Start.CityDefID, ci.CountryISO3, sc.Start.CountryISO3))
			}
		}
	}
	return errs
}

func checkWorldEarthAuthenticCities(cities []WorldCityYAML, byISO map[string]WorldCountryYAML) []string {
	var errs []string
	for _, ci := range cities {
		if strings.TrimSpace(ci.NameEN) == "" || strings.TrimSpace(ci.NameRU) == "" {
			errs = append(errs, fmt.Sprintf("world_earth: city %s missing bilingual names", ci.ID))
		}
		prefix := "world:city:" + strings.ToLower(ci.CountryISO3) + "_"
		if rest, ok := strings.CutPrefix(ci.ID, prefix); ok && rest != "" && isAllASCIIDigits(rest) {
			errs = append(errs, fmt.Sprintf("world_earth: city %s uses synthetic numeric slug ID", ci.ID))
		}
		c, ok := byISO[ci.CountryISO3]
		if !ok {
			continue
		}
		if c.NameEN != "" {
			for _, suffix := range []string{" Port", " North", " South", " West", " East"} {
				if ci.NameEN == c.NameEN+suffix {
					errs = append(errs, fmt.Sprintf("world_earth: city %s has synthetic EN name %q", ci.ID, ci.NameEN))
					break
				}
			}
			if strings.HasPrefix(ci.NameEN, c.NameEN+" Metro ") {
				errs = append(errs, fmt.Sprintf("world_earth: city %s has synthetic EN Metro name %q", ci.ID, ci.NameEN))
			}
		}
		if c.NameRU != "" {
			for _, suffix := range []string{" Порт", " Север", " Юг", " Запад", " Восток"} {
				if ci.NameRU == c.NameRU+suffix {
					errs = append(errs, fmt.Sprintf("world_earth: city %s has synthetic RU name %q", ci.ID, ci.NameRU))
					break
				}
			}
			if strings.HasPrefix(ci.NameRU, c.NameRU+" Метро ") {
				errs = append(errs, fmt.Sprintf("world_earth: city %s has synthetic RU Metro name %q", ci.ID, ci.NameRU))
			}
		}
	}
	return errs
}

func checkWorldEarthV3BoundsAndLicenses(we *WorldEarthPackData) []string {
	var errs []string
	zeroEstate, zeroPIT := 0, 0
	unionCounts := make(map[string]int, 5)
	lgrCounts := make(map[string]int, 3)
	medCounts := make(map[string]int, 3)
	phlDivBanned := false
	for _, c := range we.Countries {
		if c.SeismicHazard != 0.0 {
			errs = append(errs, fmt.Sprintf("world_earth: country %s deprecated seismic_hazard=%v must be 0.0", c.ISO3, c.SeismicHazard))
		}
		if c.InheritanceTaxRate == 0.0 {
			zeroEstate++
		}
		if c.IncomeTaxRate == 0.0 {
			zeroPIT++
		}
		if c.InformalEmpRate < 0.02 || c.InformalEmpRate > 0.98 {
			errs = append(errs, fmt.Sprintf("world_earth: country %s informal_emp_rate=%v out of [0.02, 0.98]", c.ISO3, c.InformalEmpRate))
		}
		if c.HomicideRatePer100K <= 0 || c.HomicideRatePer100K > 80 {
			errs = append(errs, fmt.Sprintf("world_earth: country %s homicide_rate_per_100k=%v out of (0, 80]", c.ISO3, c.HomicideRatePer100K))
		}
		if c.SameSexUnionTier != "" {
			unionCounts[c.SameSexUnionTier]++
		}
		if c.GenderLGRTier != "" {
			lgrCounts[c.GenderLGRTier]++
		}
		if c.GenderMedTier != "" {
			medCounts[c.GenderMedTier]++
		}
		if c.WelfareTier != "" && !modern.IsValidWelfareTier(c.WelfareTier) {
			errs = append(errs, fmt.Sprintf("world_earth: country %s invalid welfare_tier %q", c.ISO3, c.WelfareTier))
		}
		if c.DivorceAccess == modern.DivorceCivilBanned {
			if c.ISO3 == "PHL" {
				phlDivBanned = true
			} else {
				errs = append(errs, fmt.Sprintf("world_earth: unexpected civil_banned divorce country %s", c.ISO3))
			}
		}
	}
	if zeroEstate < 130 {
		errs = append(errs, fmt.Sprintf("world_earth: zero-estate guard failed: got %d, want >= 130", zeroEstate))
	}
	if zeroPIT < 6 {
		errs = append(errs, fmt.Sprintf("world_earth: zero-PIT guard failed: got %d, want >= 6", zeroPIT))
	}
	if !phlDivBanned {
		errs = append(errs, "world_earth: PHL must carry civil_banned divorce_access")
	}
	if unionCounts[string(modern.UnionMarriageEqual)] != 40 ||
		unionCounts[string(modern.UnionCivilUnion)] != 13 ||
		unionCounts[string(modern.UnionUnrecognizedLegal)] != 74 ||
		unionCounts[string(modern.UnionCriminalizedPrison)] != 49 ||
		unionCounts[string(modern.UnionCriminalizedCapital)] != 10 {
		errs = append(errs, fmt.Sprintf("world_earth: same_sex_union_tier partition mismatch: %v", unionCounts))
	}
	if lgrCounts[string(modern.GenderLGRSelfID)] != 27 ||
		lgrCounts[string(modern.GenderLGRMedGated)] != 49 ||
		lgrCounts[string(modern.GenderLGRRestricted)] != 110 {
		errs = append(errs, fmt.Sprintf("world_earth: gender_lgr_tier partition mismatch: %v", lgrCounts))
	}
	if medCounts[string(modern.GenderMedAccessible)] != 34 ||
		medCounts[string(modern.GenderMedClinicalGated)] != 68 ||
		medCounts[string(modern.GenderMedBanned)] != 84 {
		errs = append(errs, fmt.Sprintf("world_earth: gender_med_tier partition mismatch: %v", medCounts))
	}

	for _, ci := range we.Cities {
		for _, item := range []struct {
			name string
			v    float64
		}{
			{"seismic_annual_prob", ci.SeismicAnnualProb},
			{"cyclone_annual_prob", ci.CycloneAnnualProb},
			{"flood_annual_prob", ci.FloodAnnualProb},
			{"drought_heat_annual_prob", ci.DroughtHeatAnnualProb},
		} {
			if item.v < 0 || item.v > 1 {
				errs = append(errs, fmt.Sprintf("world_earth: city %s %s=%v out of [0, 1]", ci.ID, item.name, item.v))
			}
		}
		if ci.BuildingCodeResilience < 0.25 || ci.BuildingCodeResilience > 0.95 {
			errs = append(errs, fmt.Sprintf("world_earth: city %s building_code_resilience=%v out of [0.25, 0.95]", ci.ID, ci.BuildingCodeResilience))
		}
	}

	if len(we.Attributions) < 15 {
		errs = append(errs, fmt.Sprintf("world_earth: expected >= 15 commercial attributions, got %d", len(we.Attributions)))
	}
	hasWB, hasWPP, hasILO, hasOECD := false, false, false, false
	for _, attr := range we.Attributions {
		if !IsApprovedCommercialLicense(attr.License) {
			errs = append(errs, fmt.Sprintf("world_earth: attribution %q unapproved license %q", attr.SourceID, attr.License))
		}
		meta := attr.SourceID + " " + attr.Name + " " + attr.License + " " + attr.URL + " " + attr.Citation
		if tok := findBannedAttributionToken(meta); tok != "" {
			errs = append(errs, fmt.Sprintf("world_earth: prohibited attribution %q (matched %q)", attr.SourceID, tok))
		}
		switch strings.ToLower(strings.TrimSpace(attr.SourceID)) {
		case "worldbank_v2":
			hasWB = true
		case "un_wpp_2024":
			hasWPP = true
		case "ilostat":
			hasILO = true
		case "oecd_sdmx":
			hasOECD = true
		}
	}
	if !hasWB || !hasWPP || !hasILO || !hasOECD {
		errs = append(errs, fmt.Sprintf("world_earth: missing required baseline attributions wb=%v wpp=%v ilo=%v oecd=%v", hasWB, hasWPP, hasILO, hasOECD))
	}
	return errs
}

func checkReligionsYAML(rd *modern.ReligionTableData, byISO map[string]WorldCountryYAML, cityByID map[string]WorldCityYAML) []string {
	var errs []string
	if len(rd.CountryProfiles) != ExpectedWorldDataCountries {
		errs = append(errs, fmt.Sprintf("religions.yaml: expected %d country profiles, got %d", ExpectedWorldDataCountries, len(rd.CountryProfiles)))
	}
	keys := make([]string, 0, len(rd.CountryProfiles))
	for k := range rd.CountryProfiles {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, iso := range keys {
		p := rd.CountryProfiles[iso]
		if byISO != nil {
			if _, ok := byISO[iso]; !ok {
				errs = append(errs, fmt.Sprintf("religions.yaml: unknown country %q", iso))
			}
		}
		sumAff := 0
		for _, w := range p.Affiliations {
			sumAff += int(w.Bps)
		}
		if len(p.Affiliations) == 0 || sumAff != modern.HeritageTotalBPS {
			errs = append(errs, fmt.Sprintf("religions.yaml: country %s affiliations sum=%d (want 10000)", iso, sumAff))
		}
		sumRel := int(p.Religiosity.SecularBps) + int(p.Religiosity.CulturalBps) + int(p.Religiosity.ObservantBps) + int(p.Religiosity.DevoutBps)
		if sumRel != modern.HeritageTotalBPS {
			errs = append(errs, fmt.Sprintf("religions.yaml: country %s religiosity sum=%d (want 10000)", iso, sumRel))
		}
	}
	hKeys := make([]string, 0, len(rd.HeritageConditionals))
	for k := range rd.HeritageConditionals {
		hKeys = append(hKeys, k)
	}
	slices.Sort(hKeys)
	for _, k := range hKeys {
		sum := 0
		for _, w := range rd.HeritageConditionals[k] {
			sum += int(w.Bps)
		}
		if sum != modern.HeritageTotalBPS {
			errs = append(errs, fmt.Sprintf("religions.yaml: heritage_conditional %s sum=%d (want 10000)", k, sum))
		}
	}
	cKeys := make([]string, 0, len(rd.CityConditionals))
	for k := range rd.CityConditionals {
		cKeys = append(cKeys, k)
	}
	slices.Sort(cKeys)
	for _, k := range cKeys {
		if cityByID != nil {
			if _, ok := cityByID[k]; !ok {
				errs = append(errs, fmt.Sprintf("religions.yaml: unknown city_conditional %q", k))
			}
		}
		sum := 0
		for _, w := range rd.CityConditionals[k] {
			sum += int(w.Bps)
		}
		if sum != modern.HeritageTotalBPS {
			errs = append(errs, fmt.Sprintf("religions.yaml: city_conditional %s sum=%d (want 10000)", k, sum))
		}
	}
	return errs
}

func checkTuitionTiersYAML(td *modern.TuitionTableData, byISO map[string]WorldCountryYAML) []string {
	var errs []string
	if len(td.Tier1GlobalElite) != 16 ||
		len(td.Tier2NationalFlagship) != 56 ||
		len(td.Tier3StandardRegional) != 71 ||
		len(td.Tier4OpenUnderresourced) != 43 {
		errs = append(errs, fmt.Sprintf("tuition_tiers.yaml: tier partition mismatch: %d/%d/%d/%d (want 16/56/71/43)",
			len(td.Tier1GlobalElite), len(td.Tier2NationalFlagship), len(td.Tier3StandardRegional), len(td.Tier4OpenUnderresourced)))
	}
	if len(td.CountryProfiles) != ExpectedWorldDataCountries {
		errs = append(errs, fmt.Sprintf("tuition_tiers.yaml: expected %d country profiles, got %d", ExpectedWorldDataCountries, len(td.CountryProfiles)))
	}
	familyCounts := make(map[string]int, 7)
	if byISO != nil {
		for iso := range byISO {
			if _, ok := td.CountryProfiles[iso]; !ok {
				errs = append(errs, fmt.Sprintf("tuition_tiers.yaml: missing country profile %s", iso))
			}
			reg := modern.CountryEducationRegion(iso)
			if reg == modern.EduRegionGlobal {
				errs = append(errs, fmt.Sprintf("tuition_tiers.yaml: country %s fell back to EduRegionGlobal", iso))
			}
			familyCounts[reg]++
		}
		if len(byISO) == ExpectedWorldDataCountries && (familyCounts[modern.EduRegionBolognaEU] != 40 ||
			familyCounts[modern.EduRegionNorthAmerica] != 3 ||
			familyCounts[modern.EduRegionCommonwealth] != 54 ||
			familyCounts[modern.EduRegionCIS] != 10 ||
			familyCounts[modern.EduRegionEastSEAsia] != 16 ||
			familyCounts[modern.EduRegionLatinAmerica] != 21 ||
			familyCounts[modern.EduRegionMENAFrancoLMD] != 42) {
			errs = append(errs, fmt.Sprintf("tuition_tiers.yaml: 186 edu family partition mismatch: %v", familyCounts))
		}
	}
	return errs
}

const maxNamesShardBytes = 300 * 1024

func checkNamesYAML(nd *NamesPackData, byISO map[string]WorldCountryYAML) []string {
	var errs []string
	if len(nd.CulturePools) < 55 {
		errs = append(errs, fmt.Sprintf("names shards: expected >= 55 culture_pools, got %d", len(nd.CulturePools)))
	}
	// Enforce <= 300 KiB size gate on all embedded names_*.yaml shards.
	for _, shard := range namesYAMLShards {
		if shard == "names.yaml" {
			continue
		}
		if st, err := EmbeddedFS.Open("modern-2026/" + shard); err == nil {
			if info, iErr := st.Stat(); iErr == nil && info.Size() > maxNamesShardBytes {
				errs = append(errs, fmt.Sprintf("names shard %s size=%d exceeds 300 KiB (%d bytes)", shard, info.Size(), maxNamesShardBytes))
			}
			_ = st.Close()
		}
	}
	poolKeys := make([]string, 0, len(nd.CulturePools))
	for k := range nd.CulturePools {
		poolKeys = append(poolKeys, k)
	}
	slices.Sort(poolKeys)
	for _, k := range poolKeys {
		p := nd.CulturePools[k]
		if len(p.First) < 16 || len(p.First)%2 != 0 {
			errs = append(errs, fmt.Sprintf("names shards: pool %q first count=%d must be even and >= 16", k, len(p.First)))
		}
		if len(p.Last) < 8 {
			errs = append(errs, fmt.Sprintf("names shards: pool %q last count=%d must be >= 8", k, len(p.Last)))
		}
		for i, f := range p.First {
			if strings.TrimSpace(f.EN) == "" || strings.TrimSpace(f.RU) == "" {
				errs = append(errs, fmt.Sprintf("names shards: pool %q first[%d] missing EN/RU pair", k, i))
			}
			if len(f.W) > 0 {
				if len(f.W) != 4 {
					errs = append(errs, fmt.Sprintf("names shards: pool %q first[%d] era weights len=%d (want 4)", k, i, len(f.W)))
				}
				for ei, wv := range f.W {
					if wv == 0 {
						errs = append(errs, fmt.Sprintf("names shards: pool %q first[%d] era weight[%d] is zero", k, i, ei))
					}
				}
			}
		}
		for i, l := range p.Last {
			if strings.TrimSpace(l.EN) == "" || strings.TrimSpace(l.RU) == "" {
				errs = append(errs, fmt.Sprintf("names shards: pool %q last[%d] missing EN/RU pair", k, i))
			}
		}
	}
	for _, r := range nd.SubcommunityRoutes {
		if _, ok := nd.CulturePools[r.Pool]; !ok {
			errs = append(errs, fmt.Sprintf("names_meta.yaml: subcommunity route %q references unknown pool %q", r.ID, r.Pool))
		}
	}
	if len(nd.ISOCultureMap) < ExpectedWorldDataCountries {
		errs = append(errs, fmt.Sprintf("names_meta.yaml: iso_culture_map count=%d < %d", len(nd.ISOCultureMap), ExpectedWorldDataCountries))
	}
	if len(nd.Nationalities) < ExpectedWorldDataCountries {
		errs = append(errs, fmt.Sprintf("names_meta.yaml: nationalities count=%d < %d", len(nd.Nationalities), ExpectedWorldDataCountries))
	}
	if len(nd.NeutralOriginRU) < ExpectedWorldDataCountries {
		errs = append(errs, fmt.Sprintf("names_meta.yaml: neutral_origin_ru count=%d < %d", len(nd.NeutralOriginRU), ExpectedWorldDataCountries))
	}
	for iso := range byISO {
		pool, ok := nd.ISOCultureMap[iso]
		if !ok {
			errs = append(errs, fmt.Sprintf("names_meta.yaml: missing iso_culture_map for %s", iso))
		} else if _, okP := nd.CulturePools[pool]; !okP {
			errs = append(errs, fmt.Sprintf("names_meta.yaml: iso %s references unknown pool %q", iso, pool))
		}
		if nat, okN := nd.Nationalities[iso]; !okN || strings.TrimSpace(nat.EN) == "" || strings.TrimSpace(nat.RU) == "" {
			errs = append(errs, fmt.Sprintf("names_meta.yaml: missing EN/RU nationality for %s", iso))
		}
		if _, okR := nd.NeutralOriginRU[iso]; !okR {
			errs = append(errs, fmt.Sprintf("names_meta.yaml: missing neutral_origin_ru for %s", iso))
		}
	}
	return errs
}

func checkHeritageYAML(hd *HeritagePackData, nd *NamesPackData, byISO map[string]WorldCountryYAML, cityByID map[string]WorldCityYAML) []string {
	var errs []string
	ethByID := make(map[string]EthnicitySpecYAML, len(hd.Ethnicities))
	for _, e := range hd.Ethnicities {
		if _, dup := ethByID[e.ID]; dup {
			errs = append(errs, fmt.Sprintf("heritage.yaml: duplicate ethnicity id %q", e.ID))
		}
		ethByID[e.ID] = e
		if nd != nil {
			if _, okP := nd.CulturePools[e.NamingPoolID]; !okP {
				errs = append(errs, fmt.Sprintf("heritage.yaml: ethnicity %q references unknown pool %q", e.ID, e.NamingPoolID))
			}
		}
	}
	if len(hd.CountryWeights) != ExpectedWorldDataCountries {
		errs = append(errs, fmt.Sprintf("heritage.yaml: expected %d country_weights, got %d", ExpectedWorldDataCountries, len(hd.CountryWeights)))
	}
	cKeys := make([]string, 0, len(hd.CountryWeights))
	for k := range hd.CountryWeights {
		cKeys = append(cKeys, k)
	}
	slices.Sort(cKeys)
	for _, iso := range cKeys {
		if byISO != nil {
			if _, ok := byISO[iso]; !ok {
				errs = append(errs, fmt.Sprintf("heritage.yaml: unknown country %q", iso))
			}
		}
		sum := 0
		for _, w := range hd.CountryWeights[iso] {
			sum += w.WeightBPS
			if _, ok := ethByID[w.EthnicityID]; !ok {
				errs = append(errs, fmt.Sprintf("heritage.yaml: country %s unknown ethnicity %q", iso, w.EthnicityID))
			}
		}
		if sum != modern.HeritageTotalBPS {
			errs = append(errs, fmt.Sprintf("heritage.yaml: country %s weights sum=%d (want 10000)", iso, sum))
		}
	}
	ciKeys := make([]string, 0, len(hd.CityOverrides))
	for k := range hd.CityOverrides {
		ciKeys = append(ciKeys, k)
	}
	slices.Sort(ciKeys)
	for _, cid := range ciKeys {
		if cityByID != nil {
			if _, ok := cityByID[cid]; !ok {
				errs = append(errs, fmt.Sprintf("heritage.yaml: unknown city_override %q", cid))
			}
		}
		sum := 0
		for _, w := range hd.CityOverrides[cid] {
			sum += w.WeightBPS
			if _, ok := ethByID[w.EthnicityID]; !ok {
				errs = append(errs, fmt.Sprintf("heritage.yaml: city %s unknown ethnicity %q", cid, w.EthnicityID))
			}
		}
		if sum != modern.HeritageTotalBPS {
			errs = append(errs, fmt.Sprintf("heritage.yaml: city %s weights sum=%d (want 10000)", cid, sum))
		}
	}
	return errs
}

func checkLocaleParity(cat *i18n.Catalog, kind, id, key, wantEN, wantRU string) []string {
	var errs []string
	if cat == nil {
		return errs
	}
	enEntry, okEN := cat.Bundles["en"][key]
	ruEntry, okRU := cat.Bundles["ru"][key]
	if !okEN || enEntry.Text != wantEN {
		got := ""
		if okEN {
			got = enEntry.Text
		}
		errs = append(errs, fmt.Sprintf("%s %s EN locale %q=%q vs world_earth=%q", kind, id, key, got, wantEN))
	}
	if !okRU || ruEntry.Text != wantRU {
		got := ""
		if okRU {
			got = ruEntry.Text
		}
		errs = append(errs, fmt.Sprintf("%s %s RU locale %q=%q vs world_earth=%q", kind, id, key, got, wantRU))
	}
	return errs
}

func isAllASCIIDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}

func approxEq(a, b float64) bool {
	return math.Abs(a-b) <= SyncFloatEpsilon
}

// checkWorldEarthEmpiricalIntegrity enforces anti-constant-ratio and spatial realism invariants
// introduced in Wave 3 (v2.2.0 D1/D3/D4) across life_table_qx_json, asfr_curve_json, historical
// trajectories, city coordinates/populations/capitals/CoL, and top-80 global hub sector bonuses.
func checkWorldEarthEmpiricalIntegrity(
	b *LoadedBundle,
	we *WorldEarthPackData,
	byISO map[string]WorldCountryYAML,
	cityByID map[string]WorldCityYAML,
) []string {
	var errs []string

	// 1. life_table_qx_json: reject constant-ratio synthetic Gompertz templates.
	constRatioQX := 0
	// 2. asfr_curve_json: reject identical normalized templates across > 12 countries.
	asfrShapeCounts := make(map[string]int, len(we.Countries))
	for _, c := range we.Countries {
		if c.LifeTableQXJSON != "" {
			var qx []float64
			if err := json.Unmarshal([]byte(c.LifeTableQXJSON), &qx); err != nil || len(qx) < 18 {
				errs = append(errs, fmt.Sprintf("world_earth: country %s invalid life_table_qx_json (len=%d err=%v)", c.ISO3, len(qx), err))
			} else {
				// Check adult bins 6..15 (ages 25..74) for constant consecutive ratio.
				minR, maxR := 999.0, 0.0
				validRatios := 0
				for i := 7; i <= 15 && i < len(qx); i++ {
					if qx[i-1] > 0 {
						r := qx[i] / qx[i-1]
						if r < minR {
							minR = r
						}
						if r > maxR {
							maxR = r
						}
						validRatios++
					}
				}
				if validRatios >= 6 && maxR-minR < 0.015 {
					constRatioQX++
				}
			}
		}
		if c.ASFRCurveJSON != "" {
			var asfr []float64
			if err := json.Unmarshal([]byte(c.ASFRCurveJSON), &asfr); err != nil || len(asfr) != 7 {
				errs = append(errs, fmt.Sprintf("world_earth: country %s invalid asfr_curve_json (len=%d err=%v)", c.ISO3, len(asfr), err))
			} else {
				sum := 0.0
				for _, v := range asfr {
					sum += v
				}
				if sum > 0 {
					var sb strings.Builder
					for i, v := range asfr {
						if i > 0 {
							sb.WriteByte(',')
						}
						_, _ = fmt.Fprintf(&sb, "%.3f", v/sum)
					}
					asfrShapeCounts[sb.String()]++
				}
			}
		}
	}
	if constRatioQX > 5 {
		errs = append(errs, fmt.Sprintf("world_earth: %d countries have synthetic constant-ratio life_table_qx_json (max 5 allowed)", constRatioQX))
	}
	for shape, cnt := range asfrShapeCounts {
		if cnt > 12 {
			errs = append(errs, fmt.Sprintf("world_earth: %d countries share identical normalized asfr_curve_json %q (max 12 allowed)", cnt, shape))
			break
		}
	}

	// 3. Historical series: reject legacy constant (0.09, 0.22, 0.58) GDP or (0.46, 0.68, 0.89) LE ratio templates.
	histByISO := make(map[string]map[int]HistoricalPointYAML)
	for _, h := range we.Historical {
		if histByISO[h.CountryISO3] == nil {
			histByISO[h.CountryISO3] = make(map[int]HistoricalPointYAML)
		}
		histByISO[h.CountryISO3][h.Year] = h
	}
	legacyHistCount := 0
	for _, pts := range histByISO {
		p26, ok26 := pts[2026]
		p90, ok90 := pts[1990]
		p50, ok50 := pts[1950]
		p00, ok00 := pts[1900]
		if ok26 && ok90 && ok50 && ok00 && p26.GDPPerCapitaUSD > 0 {
			r00 := p00.GDPPerCapitaUSD / p26.GDPPerCapitaUSD
			r50 := p50.GDPPerCapitaUSD / p26.GDPPerCapitaUSD
			r90 := p90.GDPPerCapitaUSD / p26.GDPPerCapitaUSD
			if math.Abs(r00-0.09) < 0.004 && math.Abs(r50-0.22) < 0.004 && math.Abs(r90-0.58) < 0.004 {
				legacyHistCount++
			}
		}
	}
	if legacyHistCount > 10 {
		errs = append(errs, fmt.Sprintf("world_earth: %d countries retain synthetic constant-ratio (0.09/0.22/0.58) historical series (max 10 allowed)", legacyHistCount))
	}

	// 4. City population <= country population, non-linear coordinates, non-uniform CoL, major capitals, and >= 80 hub bonuses.
	citiesByISO := make(map[string][]WorldCityYAML, len(byISO))
	hubBonusCount := 0
	for _, ci := range we.Cities {
		citiesByISO[ci.CountryISO3] = append(citiesByISO[ci.CountryISO3], ci)
		if c, okC := byISO[ci.CountryISO3]; okC && c.Population > 0 && ci.Population > c.Population {
			errs = append(errs, fmt.Sprintf("world_earth: city %s population %d exceeds country %s population %d", ci.ID, ci.Population, c.ISO3, c.Population))
		}
		if ci.SectorBonusesJSON != "" && ci.SectorBonusesJSON != "{}" {
			var bonuses map[string]float64
			if err := json.Unmarshal([]byte(ci.SectorBonusesJSON), &bonuses); err != nil {
				errs = append(errs, fmt.Sprintf("world_earth: city %s invalid sector_bonuses_json: %v", ci.ID, err))
			} else if len(bonuses) > 0 {
				hubBonusCount++
				for secID := range bonuses {
					if len(b.Sectors) > 0 {
						if _, okSec := b.Sectors[secID]; !okSec {
							errs = append(errs, fmt.Sprintf("world_earth: city %s references unknown sector %q in sector_bonuses_json", ci.ID, secID))
						}
					}
				}
			}
		}
	}
	if hubBonusCount < 80 {
		errs = append(errs, fmt.Sprintf("world_earth: expected >= 80 cities with global hub sector_bonuses_json, got %d", hubBonusCount))
	}

	requiredCapitals := map[string]string{
		"IND": "world:city:ind_new_delhi",
		"CHN": "world:city:chn_beijing",
		"TUR": "world:city:tur_ankara",
		"BRA": "world:city:bra_brasilia",
		"AUS": "world:city:aus_canberra",
		"CHE": "world:city:che_bern",
		"NGA": "world:city:nga_abuja",
	}
	for iso, wantID := range requiredCapitals {
		if ci, ok := cityByID[wantID]; ok && !ci.IsCapital {
			errs = append(errs, fmt.Sprintf("world_earth: %s capital %s must have is_capital=true", iso, wantID))
		}
	}

	linearCoordCountries := 0
	uniformCoLCountries := 0
	for iso, list := range citiesByISO {
		if len(list) < 4 {
			continue
		}
		linPairs := 0
		for i := 1; i < len(list); i++ {
			dLat := math.Abs(list[i].Latitude - list[i-1].Latitude)
			dLon := math.Abs(list[i].Longitude - list[i-1].Longitude)
			if math.Abs(dLat-0.75) < 0.01 && math.Abs(dLon-0.95) < 0.01 {
				linPairs++
			}
		}
		if linPairs >= 3 {
			linearCoordCountries++
		}
		if c, ok := byISO[iso]; ok && c.Tier != "active" {
			uniformPairs := 0
			for i := 1; i < len(list); i++ {
				if list[i-1].CostOfLivingMult > 0 {
					r := list[i].CostOfLivingMult / list[i-1].CostOfLivingMult
					if math.Abs(r-0.9375) < 0.002 {
						uniformPairs++
					}
				}
			}
			if uniformPairs >= 4 {
				uniformCoLCountries++
			}
		}
	}
	if linearCoordCountries > 0 {
		errs = append(errs, fmt.Sprintf("world_earth: %d countries still have synthetic +0.75/+0.95 linear city coordinate grids", linearCoordCountries))
	}
	if uniformCoLCountries > 20 {
		errs = append(errs, fmt.Sprintf("world_earth: %d non-active countries retain uniform -6.25%% CoL staircase (max 20 allowed)", uniformCoLCountries))
	}
	return errs
}
