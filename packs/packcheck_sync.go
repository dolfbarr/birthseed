package packs

import (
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

// WorldDataSyncCountry is the DAG-safe projection of one worlddata.sqlite Schema v3 country row.
type WorldDataSyncCountry struct {
	ISO3                string
	Tier                string
	NameEN              string
	NameRU              string
	Region              string
	CurrencyCode        string
	CurrencySymbol      string
	BaseFX              float64
	AnnualBirths        int64
	TZOffset            int
	GDPPerCapitaUSD     float64
	PotentialGDP        float64
	TargetInflation     float64
	NaturalUnemp        float64
	NeutralRate         float64
	InitGDPGrowth       float64
	InitInflation       float64
	InitPolicyRate      float64
	InitUnemployment    float64
	InitStability       float64
	IncomeTaxRate       float64
	CapGainsTaxRate     float64
	InheritanceTaxRate  float64
	ExitTaxThresholdUSD int64
	LifeExpectancy      float64
	IncomeGini          float64
	WealthGini          float64
	WealthParetoAlpha   float64
	PrimaryEnrollRate   float64
	SecondaryEnrollRate float64
	TertiaryEnrollRate  float64
	ChildLabourRate     float64
	IllnessRiskMult     float64
	SeismicHazard       float64
	HomicideRatePer100K float64
	InformalEmpRate     float64

	// Optional v3 partition enums for 186-country invariant verification.
	UnionTier           string
	GenderLGRTier       string
	GenderMedTier       string
	MaxUniTier          string
	ConscriptionTier    int
	HasConscriptionTier bool
	EduFamily           string
	SentencingTier      string
	MaritalProp         string
	DivorceAccess       string
	HealthcareRegime    string
	WelfareTier         string
}

// WorldDataSyncCity is the DAG-safe projection of one worlddata.sqlite Schema v3 city row.
type WorldDataSyncCity struct {
	ID                     string
	CountryISO3            string
	Tier                   string
	NameEN                 string
	NameRU                 string
	Population             int64
	MedianFormalWage       int64
	CostOfLivingMult       float64
	PropertyIndex          float64
	RentIndex              float64
	MonthlyDepthUSD        int64
	IsCapital              bool
	SeismicAnnualProb      float64
	CycloneAnnualProb      float64
	FloodAnnualProb        float64
	DroughtHeatAnnualProb  float64
	CoastalTsunamiRisk     bool
	BuildingCodeResilience float64
	SectorBonuses          map[string]float64
}

// WorldDataSyncWeightGroup verifies exact 10,000 BPS normalization across ethnicity/religion/observance tables.
type WorldDataSyncWeightGroup struct {
	Kind     string
	ScopeID  string
	RowCount int
	SumBPS   int
}

// WorldDataSyncAttribution carries license and provenance metadata for commercial-compliance gating.
type WorldDataSyncAttribution struct {
	SourceID string
	Name     string
	License  string
	URL      string
	Citation string
}

// WorldDataSyncSnapshot carries Schema v3 tables into packs without violating storage_isolation.
type WorldDataSyncSnapshot struct {
	SchemaVersion        int
	SchemaDigest         string
	ExpectedDigest       string
	Countries            []WorldDataSyncCountry
	Cities               []WorldDataSyncCity
	WeightGroups         []WorldDataSyncWeightGroup
	AttributionSourceIDs []string
	Attributions         []WorldDataSyncAttribution
}

// CheckWithWorldData runs Check(b) plus the 5-stage Zero-Drift Sync Guard against Schema v3 worlddata.
func CheckWithWorldData(b *LoadedBundle, snap WorldDataSyncSnapshot) error {
	if err := Check(b); err != nil {
		return err
	}
	return checkWorldDataZeroDrift(b, snap)
}

func checkWorldDataZeroDrift(b *LoadedBundle, snap WorldDataSyncSnapshot) error {
	if snap.SchemaVersion != 3 {
		return fmt.Errorf("packcheck sync failed: expected SchemaVersion=3, got %d", snap.SchemaVersion)
	}

	var errs []string
	byISO, activeCountries, citiesByCountry, cityByID, activeCities := indexSyncSnapshot(snap)

	errs = append(errs, checkSyncCardinality(b, snap, activeCountries, citiesByCountry, activeCities)...)
	errs = append(errs, checkSyncCoreCountries(b, byISO)...)
	errs = append(errs, checkSyncCoreCities(b, cityByID)...)
	errs = append(errs, checkSyncMNCFootprintCities(b, cityByID)...)
	errs = append(errs, checkSyncScenarios(b, byISO, cityByID)...)
	errs = append(errs, checkSyncAuthenticCities(snap.Cities, byISO)...)
	errs = append(errs, checkSyncV3Invariants(snap)...)
	errs = append(errs, checkSyncDigest(snap)...)

	if len(errs) > 0 {
		return fmt.Errorf("packcheck worlddata zero-drift check failed (%d issue(s)):\n- %s", len(errs), strings.Join(errs, "\n- "))
	}
	return nil
}

func indexSyncSnapshot(snap WorldDataSyncSnapshot) (
	byISO map[string]WorldDataSyncCountry,
	activeCountries []WorldDataSyncCountry,
	citiesByCountry map[string][]WorldDataSyncCity,
	cityByID map[string]WorldDataSyncCity,
	activeCities []WorldDataSyncCity,
) {
	byISO = make(map[string]WorldDataSyncCountry, len(snap.Countries))
	for _, c := range snap.Countries {
		byISO[c.ISO3] = c
		if c.Tier == "active" {
			activeCountries = append(activeCountries, c)
		}
	}
	citiesByCountry = make(map[string][]WorldDataSyncCity, len(snap.Countries))
	cityByID = make(map[string]WorldDataSyncCity, len(snap.Cities))
	for _, ci := range snap.Cities {
		cityByID[ci.ID] = ci
		citiesByCountry[ci.CountryISO3] = append(citiesByCountry[ci.CountryISO3], ci)
		if ci.Tier == "active" {
			activeCities = append(activeCities, ci)
		}
	}
	return byISO, activeCountries, citiesByCountry, cityByID, activeCities
}

func checkSyncCardinality(
	b *LoadedBundle,
	snap WorldDataSyncSnapshot,
	activeCountries []WorldDataSyncCountry,
	citiesByCountry map[string][]WorldDataSyncCity,
	activeCities []WorldDataSyncCity,
) []string {
	var errs []string
	if len(snap.Countries) != ExpectedWorldDataCountries {
		errs = append(errs, fmt.Sprintf("country cardinality mismatch: got %d, want %d", len(snap.Countries), ExpectedWorldDataCountries))
	}
	if len(snap.Cities) != ExpectedWorldDataCities {
		errs = append(errs, fmt.Sprintf("city cardinality mismatch: got %d, want %d", len(snap.Cities), ExpectedWorldDataCities))
	}
	if len(activeCountries) != len(b.Countries) {
		errs = append(errs, fmt.Sprintf("active country count mismatch: worlddata=%d, pack=%d", len(activeCountries), len(b.Countries)))
	}
	if len(activeCities) != len(b.Cities) {
		errs = append(errs, fmt.Sprintf("active city count mismatch: worlddata=%d, pack=%d", len(activeCities), len(b.Cities)))
	}
	for _, c := range snap.Countries {
		list := citiesByCountry[c.ISO3]
		if len(list) != 6 {
			errs = append(errs, fmt.Sprintf("country %s expected 6 cities, got %d", c.ISO3, len(list)))
		}
		capitals := 0
		for _, ci := range list {
			if ci.IsCapital {
				capitals++
			}
		}
		if capitals != 1 {
			errs = append(errs, fmt.Sprintf("country %s expected 1 capital city, got %d", c.ISO3, capitals))
		}
	}
	return errs
}

func checkSyncCoreCountries(b *LoadedBundle, byISO map[string]WorldDataSyncCountry) []string {
	var errs []string
	for _, cdef := range b.CountryList() {
		wc, ok := byISO[cdef.ISO3]
		if !ok {
			errs = append(errs, fmt.Sprintf("pack country %s missing from worlddata", cdef.ISO3))
			continue
		}
		if wantID := "modern:country:" + strings.ToLower(wc.ISO3); cdef.ID != wantID {
			errs = append(errs, fmt.Sprintf("country %s id mismatch: pack=%q want=%q", cdef.ISO3, cdef.ID, wantID))
		}
		if wc.Tier != "active" {
			errs = append(errs, fmt.Sprintf("core country %s tier=%q, want active", cdef.ISO3, wc.Tier))
		}
		res, okRes := b.Resources[cdef.Currency]
		if !okRes {
			errs = append(errs, fmt.Sprintf("core country %s missing currency resource %q", cdef.ISO3, cdef.Currency))
		} else {
			if strings.ToLower(wc.CurrencyCode) != string(cdef.Currency) {
				errs = append(errs, fmt.Sprintf("core country %s currency_code=%q vs pack=%q", cdef.ISO3, wc.CurrencyCode, cdef.Currency))
			}
			if wc.CurrencySymbol != res.Symbol {
				errs = append(errs, fmt.Sprintf("core country %s currency_symbol=%q vs resource=%q", cdef.ISO3, wc.CurrencySymbol, res.Symbol))
			}
			if !approxEq(wc.BaseFX, res.BaseFX) {
				errs = append(errs, fmt.Sprintf("core country %s base_fx=%v vs resource=%v", cdef.ISO3, wc.BaseFX, res.BaseFX))
			}
		}
		errs = append(errs, checkCoreCountryScalars(cdef, wc, b.Catalog)...)
	}
	return errs
}

func checkCoreCountryScalars(cdef CountryDef, wc WorldDataSyncCountry, cat *i18n.Catalog) []string {
	var errs []string
	cmpFloat := func(field string, packVal, wdVal float64) {
		if !approxEq(packVal, wdVal) {
			errs = append(errs, fmt.Sprintf("country %s %s drift: pack=%v vs worlddata=%v", cdef.ISO3, field, packVal, wdVal))
		}
	}
	if cdef.AnnualBirths != wc.AnnualBirths {
		errs = append(errs, fmt.Sprintf("country %s annual_births drift: pack=%d vs worlddata=%d", cdef.ISO3, cdef.AnnualBirths, wc.AnnualBirths))
	}
	if cdef.TZOffset != wc.TZOffset {
		errs = append(errs, fmt.Sprintf("country %s tz_offset drift: pack=%d vs worlddata=%d", cdef.ISO3, cdef.TZOffset, wc.TZOffset))
	}
	if int64(cdef.ExitTaxThreshold) != wc.ExitTaxThresholdUSD {
		errs = append(errs, fmt.Sprintf("country %s exit_tax_threshold drift: pack=%d vs worlddata=%d", cdef.ISO3, cdef.ExitTaxThreshold, wc.ExitTaxThresholdUSD))
	}
	if cdef.Region != wc.Region {
		errs = append(errs, fmt.Sprintf("country %s region drift: pack=%q vs worlddata=%q", cdef.ISO3, cdef.Region, wc.Region))
	}

	cmpFloat("potential_gdp", cdef.PotentialGDP, wc.PotentialGDP)
	cmpFloat("target_inflation", cdef.TargetInflation, wc.TargetInflation)
	cmpFloat("natural_unemp", cdef.NaturalUnemp, wc.NaturalUnemp)
	cmpFloat("neutral_rate", cdef.NeutralRate, wc.NeutralRate)
	cmpFloat("init_gdp", cdef.InitGDP, wc.InitGDPGrowth)
	cmpFloat("init_inflation", cdef.InitInflation, wc.InitInflation)
	cmpFloat("init_policy_rate", cdef.InitPolicyRate, wc.InitPolicyRate)
	cmpFloat("init_unemployment", cdef.InitUnemployment, wc.InitUnemployment)
	cmpFloat("init_stability", cdef.InitStability, wc.InitStability)
	cmpFloat("income_tax_rate", cdef.IncomeTaxRate, wc.IncomeTaxRate)
	cmpFloat("cap_gains_tax_rate", cdef.CapGainsTaxRate, wc.CapGainsTaxRate)
	cmpFloat("inheritance_tax_rate", cdef.InheritanceTaxRate, wc.InheritanceTaxRate)
	cmpFloat("life_expectancy", cdef.LifeExpectancy, wc.LifeExpectancy)
	cmpFloat("income_gini", cdef.IncomeGini, wc.IncomeGini)
	cmpFloat("wealth_gini", cdef.WealthGini, wc.WealthGini)
	cmpFloat("wealth_pareto_alpha", cdef.WealthParetoAlpha, wc.WealthParetoAlpha)
	cmpFloat("gdp_per_capita_usd", cdef.GDPPerCapitaUSD, wc.GDPPerCapitaUSD)
	cmpFloat("primary_enroll_rate", cdef.PrimaryEnrollRate, wc.PrimaryEnrollRate)
	cmpFloat("secondary_enroll_rate", cdef.SecondaryEnrollRate, wc.SecondaryEnrollRate)
	cmpFloat("tertiary_enroll_rate", cdef.TertiaryEnrollRate, wc.TertiaryEnrollRate)
	cmpFloat("child_labour_rate", cdef.ChildLabourRate, wc.ChildLabourRate)
	cmpFloat("illness_risk_mult", cdef.IllnessRiskMult, wc.IllnessRiskMult)

	errs = append(errs, checkLocaleParity(cat, "country", cdef.ISO3, cdef.NameKey, wc.NameEN, wc.NameRU)...)
	return errs
}

func checkSyncCoreCities(b *LoadedBundle, cityByID map[string]WorldDataSyncCity) []string {
	var errs []string
	for _, ciDef := range b.CityList() {
		wci, ok := cityByID[ciDef.ID]
		if !ok {
			errs = append(errs, fmt.Sprintf("pack city %s missing from worlddata", ciDef.ID))
			continue
		}
		if wci.Tier != "active" {
			errs = append(errs, fmt.Sprintf("core city %s tier=%q, want active", ciDef.ID, wci.Tier))
		}
		parentCountry, okP := b.Countries[ciDef.CountryID]
		if !okP || parentCountry.ISO3 != wci.CountryISO3 {
			errs = append(errs, fmt.Sprintf("core city %s country_iso3=%q mismatch with pack country %q", ciDef.ID, wci.CountryISO3, ciDef.CountryID))
		}
		if ciDef.Population != wci.Population {
			errs = append(errs, fmt.Sprintf("core city %s population drift: pack=%d vs worlddata=%d", ciDef.ID, ciDef.Population, wci.Population))
		}
		if int64(ciDef.MedianFormalWage) != wci.MedianFormalWage {
			errs = append(errs, fmt.Sprintf("core city %s median_formal_wage drift: pack=%d vs worlddata=%d", ciDef.ID, ciDef.MedianFormalWage, wci.MedianFormalWage))
		}
		if int64(ciDef.MonthlyDepthUSD) != wci.MonthlyDepthUSD {
			errs = append(errs, fmt.Sprintf("core city %s monthly_depth_usd drift: pack=%d vs worlddata=%d", ciDef.ID, ciDef.MonthlyDepthUSD, wci.MonthlyDepthUSD))
		}
		if !approxEq(ciDef.CostOfLivingMult, wci.CostOfLivingMult) {
			errs = append(errs, fmt.Sprintf("core city %s cost_of_living_mult drift: pack=%v vs worlddata=%v", ciDef.ID, ciDef.CostOfLivingMult, wci.CostOfLivingMult))
		}
		if !approxEq(ciDef.PropertyIndex, wci.PropertyIndex) {
			errs = append(errs, fmt.Sprintf("core city %s property_index drift: pack=%v vs worlddata=%v", ciDef.ID, ciDef.PropertyIndex, wci.PropertyIndex))
		}
		if !approxEq(ciDef.RentIndex, wci.RentIndex) {
			errs = append(errs, fmt.Sprintf("core city %s rent_index drift: pack=%v vs worlddata=%v", ciDef.ID, ciDef.RentIndex, wci.RentIndex))
		}
		errs = append(errs, checkCitySectorBonuses(b, ciDef, wci)...)
		errs = append(errs, checkLocaleParity(b.Catalog, "city", ciDef.ID, ciDef.NameKey, wci.NameEN, wci.NameRU)...)
	}
	return errs
}

func checkCitySectorBonuses(b *LoadedBundle, ciDef CityDef, wci WorldDataSyncCity) []string {
	var errs []string
	if len(ciDef.SectorBonuses) != len(wci.SectorBonuses) {
		errs = append(errs, fmt.Sprintf("core city %s sector_bonuses len drift: pack=%d vs worlddata=%d",
			ciDef.ID, len(ciDef.SectorBonuses), len(wci.SectorBonuses)))
		return errs
	}
	keys := make([]string, 0, len(ciDef.SectorBonuses))
	for k := range ciDef.SectorBonuses {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if _, okSec := b.Sectors[k]; !okSec {
			errs = append(errs, fmt.Sprintf("core city %s sector_bonus %q references unknown sector", ciDef.ID, k))
		}
		wdVal, okWD := wci.SectorBonuses[k]
		if !okWD || !approxEq(ciDef.SectorBonuses[k], wdVal) {
			errs = append(errs, fmt.Sprintf("core city %s sector_bonus[%q] drift: pack=%v vs worlddata=%v",
				ciDef.ID, k, ciDef.SectorBonuses[k], wdVal))
		}
	}
	return errs
}

func checkSyncV3Invariants(snap WorldDataSyncSnapshot) []string {
	var errs []string
	zeroEstate := 0
	zeroPIT := 0
	for _, c := range snap.Countries {
		if c.SeismicHazard != 0.0 {
			errs = append(errs, fmt.Sprintf("country %s deprecated seismic_hazard=%v must be 0.0 in Schema v3", c.ISO3, c.SeismicHazard))
		}
		if c.InheritanceTaxRate == 0.0 {
			zeroEstate++
		}
		if c.IncomeTaxRate == 0.0 {
			zeroPIT++
		}
		if c.InformalEmpRate < 0.02 || c.InformalEmpRate > 0.98 {
			errs = append(errs, fmt.Sprintf("country %s informal_emp_rate=%v out of [0.02, 0.98]", c.ISO3, c.InformalEmpRate))
		}
		if c.HomicideRatePer100K <= 0 || c.HomicideRatePer100K > 80 {
			errs = append(errs, fmt.Sprintf("country %s homicide_rate_per_100k=%v out of (0, 80]", c.ISO3, c.HomicideRatePer100K))
		}
	}
	if zeroEstate < 61 {
		errs = append(errs, fmt.Sprintf("zero-estate sovereign guard failed: got %d, want >= 61", zeroEstate))
	}
	if zeroPIT < 6 {
		errs = append(errs, fmt.Sprintf("zero-PIT sovereign guard failed: got %d, want >= 6", zeroPIT))
	}

	for _, ci := range snap.Cities {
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
				errs = append(errs, fmt.Sprintf("city %s %s=%v out of [0, 1]", ci.ID, item.name, item.v))
			}
		}
		if ci.BuildingCodeResilience < 0.25 || ci.BuildingCodeResilience > 0.95 {
			errs = append(errs, fmt.Sprintf("city %s building_code_resilience=%v out of [0.25, 0.95]", ci.ID, ci.BuildingCodeResilience))
		}
	}

	errs = append(errs, checkSyncPartitionCounts(snap.Countries)...)

	for _, wg := range snap.WeightGroups {
		if wg.RowCount <= 0 || wg.SumBPS != modern.HeritageTotalBPS {
			errs = append(errs, fmt.Sprintf("weight group %s/%s invalid rows=%d sum_bps=%d (want 10000)",
				wg.Kind, wg.ScopeID, wg.RowCount, wg.SumBPS))
		}
	}

	if len(snap.AttributionSourceIDs) < 15 {
		errs = append(errs, fmt.Sprintf("expected >= 15 license-clean data_attributions, got %d", len(snap.AttributionSourceIDs)))
	}
	if len(snap.Attributions) < 15 {
		errs = append(errs, fmt.Sprintf("expected >= 15 licensed attribution records, got %d", len(snap.Attributions)))
	}
	for _, src := range snap.AttributionSourceIDs {
		if tok := findBannedAttributionToken(src); tok != "" {
			errs = append(errs, fmt.Sprintf("prohibited non-commercial/proprietary attribution source_id %q (matched %q)", src, tok))
		}
	}
	hasWB, hasWPP, hasILO, hasOECD := false, false, false, false
	for _, attr := range snap.Attributions {
		if !isApprovedCommercialLicense(attr.License) {
			errs = append(errs, fmt.Sprintf("attribution %q carries unapproved/non-commercial license %q", attr.SourceID, attr.License))
		}
		meta := attr.SourceID + " " + attr.Name + " " + attr.License + " " + attr.URL + " " + attr.Citation
		if tok := findBannedAttributionToken(meta); tok != "" {
			errs = append(errs, fmt.Sprintf("prohibited non-commercial/proprietary attribution %q (matched %q)", attr.SourceID, tok))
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
		errs = append(errs, fmt.Sprintf("missing required clean-room baseline attributions worldbank_v2=%v un_wpp_2024=%v ilostat=%v oecd_sdmx=%v",
			hasWB, hasWPP, hasILO, hasOECD))
	}
	return errs
}

var approvedCommercialLicenses = map[string]bool{
	"Public Domain": true,
	"CC0":           true,
	"CC BY 3.0 IGO": true,
	"CC BY 4.0":     true,
	"CC BY":         true,
}

func isApprovedCommercialLicense(license string) bool {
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
	} {
		if strings.Contains(low, bad) {
			return bad
		}
	}
	tokens := strings.FieldsFunc(low, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
	for _, tok := range tokens {
		if tok == "nc" {
			return "nc"
		}
	}
	return ""
}

func checkSyncMNCFootprintCities(b *LoadedBundle, cityByID map[string]WorldDataSyncCity) []string {
	if b == nil {
		return nil
	}
	var errs []string
	for _, m := range b.MNCList() {
		for _, cID := range m.FootprintCities {
			if _, ok := cityByID[cID]; !ok {
				errs = append(errs, fmt.Sprintf("mnc %s footprint_city %q missing from worlddata cities", m.ID, cID))
			}
		}
	}
	return errs
}

func checkSyncAuthenticCities(cities []WorldDataSyncCity, byISO map[string]WorldDataSyncCountry) []string {
	var errs []string
	for _, ci := range cities {
		if strings.TrimSpace(ci.NameEN) == "" || strings.TrimSpace(ci.NameRU) == "" {
			errs = append(errs, fmt.Sprintf("city %s missing bilingual names (en=%q ru=%q)", ci.ID, ci.NameEN, ci.NameRU))
		}
		prefix := "world:city:" + strings.ToLower(ci.CountryISO3) + "_"
		if rest, ok := strings.CutPrefix(ci.ID, prefix); ok && rest != "" && isAllASCIIDigits(rest) {
			errs = append(errs, fmt.Sprintf("city %s uses synthetic numeric slug ID", ci.ID))
		}
		c, ok := byISO[ci.CountryISO3]
		if !ok {
			continue
		}
		if c.NameEN != "" {
			for _, suffix := range []string{" Port", " North", " South", " West", " East"} {
				if ci.NameEN == c.NameEN+suffix {
					errs = append(errs, fmt.Sprintf("city %s has synthetic EN name %q", ci.ID, ci.NameEN))
					break
				}
			}
			if strings.HasPrefix(ci.NameEN, c.NameEN+" Metro ") {
				errs = append(errs, fmt.Sprintf("city %s has synthetic EN Metro name %q", ci.ID, ci.NameEN))
			}
		}
		if c.NameRU != "" {
			for _, suffix := range []string{" Порт", " Север", " Юг", " Запад", " Восток"} {
				if ci.NameRU == c.NameRU+suffix {
					errs = append(errs, fmt.Sprintf("city %s has synthetic RU name %q", ci.ID, ci.NameRU))
					break
				}
			}
			if strings.HasPrefix(ci.NameRU, c.NameRU+" Метро ") {
				errs = append(errs, fmt.Sprintf("city %s has synthetic RU Metro name %q", ci.ID, ci.NameRU))
			}
		}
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

func checkSyncPartitionCounts(countries []WorldDataSyncCountry) []string {
	var errs []string
	unionCounts := make(map[string]int, 5)
	lgrCounts := make(map[string]int, 3)
	medCounts := make(map[string]int, 3)
	uniCounts := make(map[string]int, 4)
	conscrCounts := make(map[int]int, 4)

	hasUnion, hasLGR, hasMed, hasUni, hasConscr := 0, 0, 0, 0, 0
	for _, c := range countries {
		if c.UnionTier != "" {
			hasUnion++
			unionCounts[c.UnionTier]++
		}
		if c.GenderLGRTier != "" {
			hasLGR++
			lgrCounts[c.GenderLGRTier]++
		}
		if c.GenderMedTier != "" {
			hasMed++
			medCounts[c.GenderMedTier]++
		}
		if c.MaxUniTier != "" {
			hasUni++
			uniCounts[c.MaxUniTier]++
		}
		if c.HasConscriptionTier {
			hasConscr++
			conscrCounts[c.ConscriptionTier]++
		}
	}
	if hasUnion > 0 {
		if hasUnion != ExpectedWorldDataCountries ||
			unionCounts[string(modern.UnionMarriageEqual)] != 40 ||
			unionCounts[string(modern.UnionCivilUnion)] != 13 ||
			unionCounts[string(modern.UnionUnrecognizedLegal)] != 74 ||
			unionCounts[string(modern.UnionCriminalizedPrison)] != 49 ||
			unionCounts[string(modern.UnionCriminalizedCapital)] != 10 {
			errs = append(errs, fmt.Sprintf("same_sex_union_tier partition mismatch: total=%d counts=%v (want 40/13/74/49/10)", hasUnion, unionCounts))
		}
	}
	if hasLGR > 0 {
		if hasLGR != ExpectedWorldDataCountries ||
			lgrCounts[string(modern.GenderLGRSelfID)] != 27 ||
			lgrCounts[string(modern.GenderLGRMedGated)] != 49 ||
			lgrCounts[string(modern.GenderLGRRestricted)] != 110 {
			errs = append(errs, fmt.Sprintf("gender_lgr_tier partition mismatch: total=%d counts=%v (want 27/49/110)", hasLGR, lgrCounts))
		}
	}
	if hasMed > 0 {
		if hasMed != ExpectedWorldDataCountries ||
			medCounts[string(modern.GenderMedAccessible)] != 34 ||
			medCounts[string(modern.GenderMedClinicalGated)] != 68 ||
			medCounts[string(modern.GenderMedBanned)] != 84 {
			errs = append(errs, fmt.Sprintf("gender_med_tier partition mismatch: total=%d counts=%v (want 34/68/84)", hasMed, medCounts))
		}
	}
	if hasUni > 0 {
		if hasUni != ExpectedWorldDataCountries ||
			uniCounts[string(modern.UniTier1GlobalElite)] != 16 ||
			uniCounts[string(modern.UniTier2NationalFlagship)] != 56 ||
			uniCounts[string(modern.UniTier3StandardRegional)] != 71 ||
			uniCounts[string(modern.UniTier4OpenUnderresourced)] != 43 {
			errs = append(errs, fmt.Sprintf("max_uni_tier partition mismatch: total=%d counts=%v (want 16/56/71/43)", hasUni, uniCounts))
		}
	}
	if hasConscr > 0 {
		if hasConscr != ExpectedWorldDataCountries ||
			conscrCounts[int(modern.ConscriptionTierUniversalActive)] != 40 ||
			conscrCounts[int(modern.ConscriptionTierSelectiveLottery)] != 21 ||
			conscrCounts[int(modern.ConscriptionTierDeJureSuspended)] != 26 ||
			conscrCounts[int(modern.ConscriptionTierVolunteerOrNone)] != 99 {
			errs = append(errs, fmt.Sprintf("conscription tier partition mismatch: total=%d counts=%v (want 40/21/26/99)", hasConscr, conscrCounts))
		}
	}
	hasEdu, hasSent, hasMar, hasHealth, hasWelfare := 0, 0, 0, 0, 0
	phlDivBanned := false
	for _, c := range countries {
		if c.EduFamily != "" {
			hasEdu++
			if c.EduFamily == modern.EduRegionGlobal {
				errs = append(errs, fmt.Sprintf("country %s fell back to EduRegionGlobal", c.ISO3))
			}
		}
		if c.SentencingTier != "" {
			hasSent++
			switch c.SentencingTier {
			case modern.SentencingRehabilitative, modern.SentencingStandard, modern.SentencingPunitive:
			default:
				errs = append(errs, fmt.Sprintf("country %s invalid sentencing_tier %q", c.ISO3, c.SentencingTier))
			}
		}
		if c.MaritalProp != "" || c.DivorceAccess != "" {
			hasMar++
			if c.DivorceAccess == modern.DivorceCivilBanned {
				phlDivBanned = phlDivBanned || c.ISO3 == "PHL"
				if c.ISO3 != "PHL" {
					errs = append(errs, fmt.Sprintf("unexpected civil_banned divorce country %s", c.ISO3))
				}
			}
		}
		if c.HealthcareRegime != "" {
			hasHealth++
		}
		if c.WelfareTier != "" {
			hasWelfare++
			if !modern.IsValidWelfareTier(c.WelfareTier) {
				errs = append(errs, fmt.Sprintf("country %s invalid welfare_tier %q", c.ISO3, c.WelfareTier))
			}
		}
	}
	if hasEdu > 0 && hasEdu != ExpectedWorldDataCountries {
		errs = append(errs, fmt.Sprintf("edu_family count=%d != %d", hasEdu, ExpectedWorldDataCountries))
	}
	if hasSent > 0 && hasSent != ExpectedWorldDataCountries {
		errs = append(errs, fmt.Sprintf("sentencing_tier count=%d != %d", hasSent, ExpectedWorldDataCountries))
	}
	if hasMar > 0 && (hasMar != ExpectedWorldDataCountries || !phlDivBanned) {
		errs = append(errs, fmt.Sprintf("marital law count=%d phl_civil_banned=%v", hasMar, phlDivBanned))
	}
	if hasHealth > 0 && hasHealth != ExpectedWorldDataCountries {
		errs = append(errs, fmt.Sprintf("healthcare_regime count=%d != %d", hasHealth, ExpectedWorldDataCountries))
	}
	if hasWelfare > 0 && hasWelfare != ExpectedWorldDataCountries {
		errs = append(errs, fmt.Sprintf("welfare_tier count=%d != %d", hasWelfare, ExpectedWorldDataCountries))
	}
	return errs
}

func checkSyncDigest(snap WorldDataSyncSnapshot) []string {
	var errs []string
	if strings.TrimSpace(snap.SchemaDigest) == "" {
		errs = append(errs, "worlddata schema_digest must not be empty")
	}
	if snap.ExpectedDigest != "" && snap.SchemaDigest != snap.ExpectedDigest {
		errs = append(errs, fmt.Sprintf("worlddata schema_digest drift: got=%q want=%q", snap.SchemaDigest, snap.ExpectedDigest))
	}
	return errs
}

func checkLocaleParity(cat *i18n.Catalog, kind, id, key, wantEN, wantRU string) []string {
	var errs []string
	enEntry, okEN := cat.Bundles["en"][key]
	ruEntry, okRU := cat.Bundles["ru"][key]
	if !okEN || enEntry.Text != wantEN {
		got := ""
		if okEN {
			got = enEntry.Text
		}
		errs = append(errs, fmt.Sprintf("%s %s EN locale %q=%q vs worlddata=%q", kind, id, key, got, wantEN))
	}
	if !okRU || ruEntry.Text != wantRU {
		got := ""
		if okRU {
			got = ruEntry.Text
		}
		errs = append(errs, fmt.Sprintf("%s %s RU locale %q=%q vs worlddata=%q", kind, id, key, got, wantRU))
	}
	return errs
}

func approxEq(a, b float64) bool {
	return math.Abs(a-b) <= SyncFloatEpsilon
}
