package sim

import (
	"cmp"
	"slices"
	"strings"
	"sync"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
	"birthseed/internal/storage"
	"birthseed/packs"
)

type hydratedPackTables struct {
	worldEarth *storage.FullEarthTableData
	heritage   *statsdb.HeritageTableData
	names      *statsdb.NamesTableData
}

var (
	hydrateMu           sync.RWMutex
	hydratedTableCache  = make(map[string]*hydratedPackTables)
	lastHydratedSimHash string
)

// HydratePackTables installs the canonical YAML world tables from bundle into the
// thread-safe atomic registries of storage, domain/modern, and statsdb, caching converted
// tables per SimPackHash so multi-pack engines avoid redundant conversions.
func HydratePackTables(b *packs.LoadedBundle) {
	if b == nil {
		return
	}
	if b.WorldEarth == nil && b.Religions == nil && b.TuitionTiers == nil && b.Heritage == nil && b.Names == nil {
		return
	}
	hash := b.SimPackHash()
	hydrateMu.RLock()
	if hash != "" && hash == lastHydratedSimHash &&
		(b.WorldEarth == nil || storage.HasFullEarthData()) &&
		(b.Religions == nil || modern.HasReligionData()) &&
		(b.TuitionTiers == nil || modern.HasTuitionData()) &&
		(b.Heritage == nil || statsdb.HasHeritageData()) &&
		(b.Names == nil || statsdb.HasNamesData()) {
		hydrateMu.RUnlock()
		return
	}
	cached := hydratedTableCache[hash]
	hydrateMu.RUnlock()

	hydrateMu.Lock()
	defer hydrateMu.Unlock()
	if hash != "" && hash == lastHydratedSimHash &&
		(b.WorldEarth == nil || storage.HasFullEarthData()) &&
		(b.Religions == nil || modern.HasReligionData()) &&
		(b.TuitionTiers == nil || modern.HasTuitionData()) &&
		(b.Heritage == nil || statsdb.HasHeritageData()) &&
		(b.Names == nil || statsdb.HasNamesData()) {
		return
	}
	if cached == nil && hash != "" {
		cached = hydratedTableCache[hash]
	}
	if cached == nil {
		cached = &hydratedPackTables{
			worldEarth: worldEarthFromPack(b.WorldEarth),
			heritage:   heritageFromPack(b.Heritage),
			names:      namesFromPack(b.Names),
		}
		if hash != "" {
			hydratedTableCache[hash] = cached
		}
	}
	if cached.worldEarth != nil {
		storage.SetFullEarthData(cached.worldEarth)
		fxFallback := make(map[kernel.ResourceID]float64, len(cached.worldEarth.Countries))
		for _, c := range cached.worldEarth.Countries {
			if c.CurrencyCode != "" && c.BaseFX > 0 {
				ccy := kernel.ResourceID(strings.ToLower(strings.TrimSpace(c.CurrencyCode)))
				if _, exists := fxFallback[ccy]; !exists {
					fxFallback[ccy] = c.BaseFX
				}
			}
		}
		modern.SetFallbackFXRates(fxFallback)
	}
	if b.Religions != nil {
		modern.SetReligionData(b.Religions)
	}
	if b.TuitionTiers != nil {
		modern.SetTuitionData(b.TuitionTiers)
	}
	if cached.heritage != nil {
		statsdb.SetHeritageData(cached.heritage)
	}
	if cached.names != nil {
		statsdb.SetNamesData(cached.names)
	}
	lastHydratedSimHash = hash
}

// EnsureEmbeddedModernHydrated loads the embedded modern-2026 pack and hydrates all
// leaf world-table registries if not already populated.
func EnsureEmbeddedModernHydrated() error {
	b, err := packs.LoadEmbeddedModern()
	if err != nil {
		return err
	}
	HydratePackTables(b)
	return nil
}

func worldEarthFromPack(src *packs.WorldEarthPackData) *storage.FullEarthTableData {
	if src == nil {
		return nil
	}
	out := &storage.FullEarthTableData{
		Countries:    make([]storage.WorldCountryRecord, len(src.Countries)),
		Cities:       make([]storage.WorldCityRecord, len(src.Cities)),
		Historical:   make([]storage.HistoricalSeriesPoint, len(src.Historical)),
		Attributions: make([]storage.DataAttribution, len(src.Attributions)),
	}
	for i, c := range src.Countries {
		out.Countries[i] = storage.WorldCountryRecord{
			ISO3:                       c.ISO3,
			NameEN:                     c.NameEN,
			NameRU:                     c.NameRU,
			Region:                     c.Region,
			CurrencyCode:               c.CurrencyCode,
			CurrencySymbol:             c.CurrencySymbol,
			BaseFX:                     c.BaseFX,
			Population:                 c.Population,
			AnnualBirths:               c.AnnualBirths,
			GDPPerCapitaUSD:            c.GDPPerCapitaUSD,
			PotentialGDP:               c.PotentialGDP,
			InitGDPGrowth:              c.InitGDPGrowth,
			InitInflation:              c.InitInflation,
			InitPolicyRate:             c.InitPolicyRate,
			InitUnemployment:           c.InitUnemployment,
			InitStability:              c.InitStability,
			LifeExpectancy:             c.LifeExpectancy,
			IncomeGini:                 c.IncomeGini,
			WealthGini:                 c.WealthGini,
			IncomeTaxRate:              c.IncomeTaxRate,
			CapGainsTaxRate:            c.CapGainsTaxRate,
			InheritanceTaxRate:         c.InheritanceTaxRate,
			TZOffset:                   c.TZOffset,
			RegimeType:                 c.RegimeType,
			Tier:                       c.Tier,
			PrimaryEnrollRate:          c.PrimaryEnrollRate,
			SecondaryEnrollRate:        c.SecondaryEnrollRate,
			TertiaryEnrollRate:         c.TertiaryEnrollRate,
			ChildLabourRate:            c.ChildLabourRate,
			IllnessRiskMult:            c.IllnessRiskMult,
			SeismicHazard:              c.SeismicHazard,
			CrimeRatePer100K:           c.CrimeRatePer100K,
			TargetInflation:            c.TargetInflation,
			NaturalUnemp:               c.NaturalUnemp,
			NeutralRate:                c.NeutralRate,
			WealthParetoAlpha:          c.WealthParetoAlpha,
			InformalEmpRate:            c.InformalEmpRate,
			LayoffEPLMult:              c.LayoffEPLMult,
			AccountOwnershipRate:       c.AccountOwnershipRate,
			PovertyHeadcountRate:       c.PovertyHeadcountRate,
			StrikeDaysPer1K:            c.StrikeDaysPer1K,
			HousingOverburdenRate:      c.HousingOverburdenRate,
			InsurancePenetration:       c.InsurancePenetration,
			HomicideRatePer100K:        c.HomicideRatePer100K,
			ViolentVictimizationRate:   c.ViolentVictimizationRate,
			PropertyVictimizationRate:  c.PropertyVictimizationRate,
			EnforcementClearanceMult:   c.EnforcementClearanceMult,
			CorruptionIndex:            c.CorruptionIndex,
			RuleOfLaw:                  c.RuleOfLaw,
			UpperSecCompletionRate:     c.UpperSecCompletionRate,
			CMNNHazardMult:             c.CMNNHazardMult,
			NCDHazardMult:              c.NCDHazardMult,
			TobaccoPrev:                c.TobaccoPrev,
			AUDPrev:                    c.AUDPrev,
			TFR:                        c.TFR,
			CrudeMarriageRate:          c.CrudeMarriageRate,
			CrudeDivorceRate:           c.CrudeDivorceRate,
			ASFRCurveJSON:              c.ASFRCurveJSON,
			LifeTableQXJSON:            c.LifeTableQXJSON,
			TaxRegime:                  c.TaxRegime,
			ExpatRegime:                c.ExpatRegime,
			RemittanceTaxed:            c.RemittanceTaxed,
			FEIEThresholdUSD:           c.FEIEThresholdUSD,
			ExitTaxThresholdUSD:        c.ExitTaxThresholdUSD,
			EstateExemptionUSD:         c.EstateExemptionUSD,
			PropCGTExemptMonths:        c.PropCGTExemptMonths,
			EqCGTExemptMonths:          c.EqCGTExemptMonths,
			ForcedHeirship:             c.ForcedHeirship,
			CivilWillOptOut:            c.CivilWillOptOut,
			StatRetireAge:              c.StatRetireAge,
			PensionEmpRate:             c.PensionEmpRate,
			PensionErRate:              c.PensionErRate,
			PensionVestYears:           c.PensionVestYears,
			PensionFullYears:           c.PensionFullYears,
			PensionNetReplRate:         c.PensionNetReplRate,
			PensionSocialFloor:         c.PensionSocialFloor,
			WrapperArch:                c.WrapperArch,
			WrapperKey:                 c.WrapperKey,
			WrapperAnnualCapUSD:        c.WrapperAnnualCapUSD,
			WrapperMatchRate:           c.WrapperMatchRate,
			WelfareTier:                c.WelfareTier,
			HealthRegime:               c.HealthRegime,
			HealthOOP:                  c.HealthOOP,
			PaidSickTier:               c.PaidSickTier,
			EducationFundingMult:       c.EducationFundingMult,
			PrimaryLangsCSV:            c.PrimaryLangsCSV,
			EnglishTier:                c.EnglishTier,
			CivicTrack:                 c.CivicTrack,
			SemiConstMonarchy:          c.SemiConstMonarchy,
			ElectionCycleMos:           c.ElectionCycleMos,
			ExecTermLimit:              c.ExecTermLimit,
			GenderLGRTier:              c.GenderLGRTier,
			GenderMedTier:              c.GenderMedTier,
			MaritalProp:                c.MaritalProp,
			DivorceAccess:              c.DivorceAccess,
			SentencingTier:             c.SentencingTier,
			VisaCrimStrict:             c.VisaCrimStrict,
			SameSexUnionTier:           c.SameSexUnionTier,
			PublicExpressionRestricted: c.PublicExpressionRestricted,
			ForeignUnionRec:            c.ForeignUnionRec,
			SameSexParentingTier:       c.SameSexParentingTier,
			SurrogacyRegime:            c.SurrogacyRegime,
			ExtraterritorialSurrBan:    c.ExtraterritorialSurrBan,
			SocialAcceptanceBand:       c.SocialAcceptanceBand,
		}
	}
	for i, ci := range src.Cities {
		out.Cities[i] = storage.WorldCityRecord{
			ID:                     ci.ID,
			CountryISO3:            ci.CountryISO3,
			NameEN:                 ci.NameEN,
			NameRU:                 ci.NameRU,
			Population:             ci.Population,
			Latitude:               ci.Latitude,
			Longitude:              ci.Longitude,
			TZOffset:               ci.TZOffset,
			MedianFormalWage:       ci.MedianFormalWage,
			CostOfLivingMult:       ci.CostOfLivingMult,
			PropertyIndex:          ci.PropertyIndex,
			RentIndex:              ci.RentIndex,
			MonthlyDepthUSD:        ci.MonthlyDepthUSD,
			IsCapital:              ci.IsCapital,
			SeismicAnnualProb:      ci.SeismicAnnualProb,
			CycloneAnnualProb:      ci.CycloneAnnualProb,
			FloodAnnualProb:        ci.FloodAnnualProb,
			DroughtHeatAnnualProb:  ci.DroughtHeatAnnualProb,
			CoastalTsunamiRisk:     ci.CoastalTsunamiRisk,
			BuildingCodeResilience: ci.BuildingCodeResilience,
			Tier:                   ci.Tier,
			SectorBonusesJSON:      ci.SectorBonusesJSON,
			UnionTierOverride:      ci.UnionTierOverride,
		}
	}
	for i, h := range src.Historical {
		out.Historical[i] = storage.HistoricalSeriesPoint{
			CountryISO3:      h.CountryISO3,
			Year:             h.Year,
			GDPPerCapitaUSD:  h.GDPPerCapitaUSD,
			LifeExpectancy:   h.LifeExpectancy,
			EnergyCleanShare: h.EnergyCleanShare,
		}
	}
	for i, a := range src.Attributions {
		out.Attributions[i] = storage.DataAttribution{
			SourceID: a.SourceID,
			Name:     a.Name,
			License:  a.License,
			URL:      a.URL,
			Citation: a.Citation,
		}
	}
	return out
}

// BuildWorldEarthPackData converts storage records into canonical sorted packs.WorldEarthPackData for YAML emission.
func BuildWorldEarthPackData(
	countries []storage.WorldCountryRecord,
	cities []storage.WorldCityRecord,
	historical []storage.HistoricalSeriesPoint,
	attributions []storage.DataAttribution,
) packs.WorldEarthPackData {
	out := packs.WorldEarthPackData{
		Countries:    make([]packs.WorldCountryYAML, len(countries)),
		Cities:       make([]packs.WorldCityYAML, len(cities)),
		Historical:   make([]packs.HistoricalPointYAML, len(historical)),
		Attributions: make([]packs.DataAttributionYAML, len(attributions)),
	}
	for i, c := range countries {
		out.Countries[i] = packs.WorldCountryYAML{
			ISO3:                       c.ISO3,
			NameEN:                     c.NameEN,
			NameRU:                     c.NameRU,
			Region:                     c.Region,
			CurrencyCode:               c.CurrencyCode,
			CurrencySymbol:             c.CurrencySymbol,
			BaseFX:                     c.BaseFX,
			Population:                 c.Population,
			AnnualBirths:               c.AnnualBirths,
			GDPPerCapitaUSD:            c.GDPPerCapitaUSD,
			PotentialGDP:               c.PotentialGDP,
			InitGDPGrowth:              c.InitGDPGrowth,
			InitInflation:              c.InitInflation,
			InitPolicyRate:             c.InitPolicyRate,
			InitUnemployment:           c.InitUnemployment,
			InitStability:              c.InitStability,
			LifeExpectancy:             c.LifeExpectancy,
			IncomeGini:                 c.IncomeGini,
			WealthGini:                 c.WealthGini,
			IncomeTaxRate:              c.IncomeTaxRate,
			CapGainsTaxRate:            c.CapGainsTaxRate,
			InheritanceTaxRate:         c.InheritanceTaxRate,
			TZOffset:                   c.TZOffset,
			RegimeType:                 c.RegimeType,
			Tier:                       c.Tier,
			PrimaryEnrollRate:          c.PrimaryEnrollRate,
			SecondaryEnrollRate:        c.SecondaryEnrollRate,
			TertiaryEnrollRate:         c.TertiaryEnrollRate,
			ChildLabourRate:            c.ChildLabourRate,
			IllnessRiskMult:            c.IllnessRiskMult,
			SeismicHazard:              c.SeismicHazard,
			CrimeRatePer100K:           c.CrimeRatePer100K,
			TargetInflation:            c.TargetInflation,
			NaturalUnemp:               c.NaturalUnemp,
			NeutralRate:                c.NeutralRate,
			WealthParetoAlpha:          c.WealthParetoAlpha,
			InformalEmpRate:            c.InformalEmpRate,
			LayoffEPLMult:              c.LayoffEPLMult,
			AccountOwnershipRate:       c.AccountOwnershipRate,
			PovertyHeadcountRate:       c.PovertyHeadcountRate,
			StrikeDaysPer1K:            c.StrikeDaysPer1K,
			HousingOverburdenRate:      c.HousingOverburdenRate,
			InsurancePenetration:       c.InsurancePenetration,
			HomicideRatePer100K:        c.HomicideRatePer100K,
			ViolentVictimizationRate:   c.ViolentVictimizationRate,
			PropertyVictimizationRate:  c.PropertyVictimizationRate,
			EnforcementClearanceMult:   c.EnforcementClearanceMult,
			CorruptionIndex:            c.CorruptionIndex,
			RuleOfLaw:                  c.RuleOfLaw,
			UpperSecCompletionRate:     c.UpperSecCompletionRate,
			CMNNHazardMult:             c.CMNNHazardMult,
			NCDHazardMult:              c.NCDHazardMult,
			TobaccoPrev:                c.TobaccoPrev,
			AUDPrev:                    c.AUDPrev,
			TFR:                        c.TFR,
			CrudeMarriageRate:          c.CrudeMarriageRate,
			CrudeDivorceRate:           c.CrudeDivorceRate,
			ASFRCurveJSON:              c.ASFRCurveJSON,
			LifeTableQXJSON:            c.LifeTableQXJSON,
			TaxRegime:                  c.TaxRegime,
			ExpatRegime:                c.ExpatRegime,
			RemittanceTaxed:            c.RemittanceTaxed,
			FEIEThresholdUSD:           c.FEIEThresholdUSD,
			ExitTaxThresholdUSD:        c.ExitTaxThresholdUSD,
			EstateExemptionUSD:         c.EstateExemptionUSD,
			PropCGTExemptMonths:        c.PropCGTExemptMonths,
			EqCGTExemptMonths:          c.EqCGTExemptMonths,
			ForcedHeirship:             c.ForcedHeirship,
			CivilWillOptOut:            c.CivilWillOptOut,
			StatRetireAge:              c.StatRetireAge,
			PensionEmpRate:             c.PensionEmpRate,
			PensionErRate:              c.PensionErRate,
			PensionVestYears:           c.PensionVestYears,
			PensionFullYears:           c.PensionFullYears,
			PensionNetReplRate:         c.PensionNetReplRate,
			PensionSocialFloor:         c.PensionSocialFloor,
			WrapperArch:                c.WrapperArch,
			WrapperKey:                 c.WrapperKey,
			WrapperAnnualCapUSD:        c.WrapperAnnualCapUSD,
			WrapperMatchRate:           c.WrapperMatchRate,
			WelfareTier:                c.WelfareTier,
			HealthRegime:               c.HealthRegime,
			HealthOOP:                  c.HealthOOP,
			PaidSickTier:               c.PaidSickTier,
			EducationFundingMult:       c.EducationFundingMult,
			PrimaryLangsCSV:            c.PrimaryLangsCSV,
			EnglishTier:                c.EnglishTier,
			CivicTrack:                 c.CivicTrack,
			SemiConstMonarchy:          c.SemiConstMonarchy,
			ElectionCycleMos:           c.ElectionCycleMos,
			ExecTermLimit:              c.ExecTermLimit,
			GenderLGRTier:              c.GenderLGRTier,
			GenderMedTier:              c.GenderMedTier,
			MaritalProp:                c.MaritalProp,
			DivorceAccess:              c.DivorceAccess,
			SentencingTier:             c.SentencingTier,
			VisaCrimStrict:             c.VisaCrimStrict,
			SameSexUnionTier:           c.SameSexUnionTier,
			PublicExpressionRestricted: c.PublicExpressionRestricted,
			ForeignUnionRec:            c.ForeignUnionRec,
			SameSexParentingTier:       c.SameSexParentingTier,
			SurrogacyRegime:            c.SurrogacyRegime,
			ExtraterritorialSurrBan:    c.ExtraterritorialSurrBan,
			SocialAcceptanceBand:       c.SocialAcceptanceBand,
		}
	}
	for i, ci := range cities {
		out.Cities[i] = packs.WorldCityYAML{
			ID:                     ci.ID,
			CountryISO3:            ci.CountryISO3,
			NameEN:                 ci.NameEN,
			NameRU:                 ci.NameRU,
			Population:             ci.Population,
			Latitude:               ci.Latitude,
			Longitude:              ci.Longitude,
			TZOffset:               ci.TZOffset,
			MedianFormalWage:       ci.MedianFormalWage,
			CostOfLivingMult:       ci.CostOfLivingMult,
			PropertyIndex:          ci.PropertyIndex,
			RentIndex:              ci.RentIndex,
			MonthlyDepthUSD:        ci.MonthlyDepthUSD,
			IsCapital:              ci.IsCapital,
			SeismicAnnualProb:      ci.SeismicAnnualProb,
			CycloneAnnualProb:      ci.CycloneAnnualProb,
			FloodAnnualProb:        ci.FloodAnnualProb,
			DroughtHeatAnnualProb:  ci.DroughtHeatAnnualProb,
			CoastalTsunamiRisk:     ci.CoastalTsunamiRisk,
			BuildingCodeResilience: ci.BuildingCodeResilience,
			Tier:                   ci.Tier,
			SectorBonusesJSON:      ci.SectorBonusesJSON,
			UnionTierOverride:      ci.UnionTierOverride,
		}
	}
	for i, h := range historical {
		out.Historical[i] = packs.HistoricalPointYAML{
			CountryISO3:      h.CountryISO3,
			Year:             h.Year,
			GDPPerCapitaUSD:  h.GDPPerCapitaUSD,
			LifeExpectancy:   h.LifeExpectancy,
			EnergyCleanShare: h.EnergyCleanShare,
		}
	}
	for i, a := range attributions {
		out.Attributions[i] = packs.DataAttributionYAML{
			SourceID: a.SourceID,
			Name:     a.Name,
			License:  a.License,
			URL:      a.URL,
			Citation: a.Citation,
		}
	}
	slices.SortFunc(out.Countries, func(a, b packs.WorldCountryYAML) int { return strings.Compare(a.ISO3, b.ISO3) })
	slices.SortFunc(out.Cities, func(a, b packs.WorldCityYAML) int {
		if c := cmp.Compare(b.Population, a.Population); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	slices.SortFunc(out.Historical, func(a, b packs.HistoricalPointYAML) int {
		if cmp := strings.Compare(a.CountryISO3, b.CountryISO3); cmp != 0 {
			return cmp
		}
		return a.Year - b.Year
	})
	slices.SortFunc(out.Attributions, func(a, b packs.DataAttributionYAML) int { return strings.Compare(a.SourceID, b.SourceID) })
	return out
}

func heritageFromPack(src *packs.HeritagePackData) *statsdb.HeritageTableData {
	if src == nil {
		return nil
	}
	out := &statsdb.HeritageTableData{
		Ethnicities:    make([]statsdb.EthnicitySpec, len(src.Ethnicities)),
		CountryWeights: make(map[string][]statsdb.EthnicityWeight, len(src.CountryWeights)),
		CityOverrides:  make(map[string][]statsdb.EthnicityWeight, len(src.CityOverrides)),
	}
	for i, e := range src.Ethnicities {
		out.Ethnicities[i] = statsdb.EthnicitySpec{
			ID:              e.ID,
			LabelEN:         e.LabelEN,
			LabelRU:         e.LabelRU,
			NamingPoolID:    e.NamingPoolID,
			HeritageLangID:  e.HeritageLangID,
			DeclensionClass: e.DeclensionClass,
		}
	}
	for k, ws := range src.CountryWeights {
		rows := make([]statsdb.EthnicityWeight, len(ws))
		for i, w := range ws {
			rows[i] = statsdb.EthnicityWeight{EthnicityID: w.EthnicityID, WeightBPS: w.WeightBPS}
		}
		out.CountryWeights[k] = rows
	}
	for k, ws := range src.CityOverrides {
		rows := make([]statsdb.EthnicityWeight, len(ws))
		for i, w := range ws {
			rows[i] = statsdb.EthnicityWeight{EthnicityID: w.EthnicityID, WeightBPS: w.WeightBPS}
		}
		out.CityOverrides[k] = rows
	}
	return out
}

// BuildHeritagePackData exports the active statsdb heritage tables into packs.HeritagePackData.
func BuildHeritagePackData() packs.HeritagePackData {
	src := statsdb.ExportHeritageData()
	out := packs.HeritagePackData{
		Ethnicities:    make([]packs.EthnicitySpecYAML, len(src.Ethnicities)),
		CountryWeights: make(map[string][]packs.EthnicityWeightYAML, len(src.CountryWeights)),
		CityOverrides:  make(map[string][]packs.EthnicityWeightYAML, len(src.CityOverrides)),
	}
	for i, e := range src.Ethnicities {
		out.Ethnicities[i] = packs.EthnicitySpecYAML{
			ID:              e.ID,
			LabelEN:         e.LabelEN,
			LabelRU:         e.LabelRU,
			NamingPoolID:    e.NamingPoolID,
			HeritageLangID:  e.HeritageLangID,
			DeclensionClass: e.DeclensionClass,
		}
	}
	for k, ws := range src.CountryWeights {
		rows := make([]packs.EthnicityWeightYAML, len(ws))
		for i, w := range ws {
			rows[i] = packs.EthnicityWeightYAML{EthnicityID: w.EthnicityID, WeightBPS: w.WeightBPS}
		}
		out.CountryWeights[k] = rows
	}
	for k, ws := range src.CityOverrides {
		rows := make([]packs.EthnicityWeightYAML, len(ws))
		for i, w := range ws {
			rows[i] = packs.EthnicityWeightYAML{EthnicityID: w.EthnicityID, WeightBPS: w.WeightBPS}
		}
		out.CityOverrides[k] = rows
	}
	return out
}

func namesFromPack(src *packs.NamesPackData) *statsdb.NamesTableData {
	if src == nil {
		return nil
	}
	out := &statsdb.NamesTableData{
		CulturePools:          make(map[string]statsdb.CulturePool, len(src.CulturePools)),
		ISOCultureMap:         make(map[string]string, len(src.ISOCultureMap)),
		Nationalities:         make(map[string]statsdb.BiName, len(src.Nationalities)),
		FemRussianDemonymMap:  make(map[string]string, len(src.FemRussianDemonymOverrides)),
		NeutralOriginRUByISO3: make(map[string]string, len(src.NeutralOriginRU)),
		SubcommunityRoutes:    make([]statsdb.SubcommunityRoute, len(src.SubcommunityRoutes)),
		MorphologyRules:       make([]statsdb.MorphologyRule, len(src.MorphologyRules)),
		IrregularPatronymics:  make([]statsdb.IrregularPatronymic, len(src.IrregularPatronymics)),
		SinosphereTaboos:      make([]statsdb.SinosphereTaboo, len(src.SinosphereTaboos)),
	}
	for k, p := range src.CulturePools {
		cp := statsdb.CulturePool{
			Order:       p.Order,
			Morph:       p.Morph,
			DualSurname: p.DualSurname,
			Patronymic:  p.Patronymic,
			Honorific:   p.Honorific,
			WifeRetains: p.WifeRetains,
			First:       make([]statsdb.BiName, len(p.First)),
			Last:        make([]statsdb.BiName, len(p.Last)),
		}
		for i, n := range p.First {
			cp.First[i] = statsdb.BiName{EN: n.EN, RU: n.RU, W: slices.Clone(n.W), Py: slices.Clone(n.Py), Hz: n.Hz, Syl: slices.Clone(n.Syl)}
		}
		for i, n := range p.Last {
			cp.Last[i] = statsdb.BiName{EN: n.EN, RU: n.RU, Wt: n.Wt, Py: slices.Clone(n.Py), Hz: n.Hz, Syl: slices.Clone(n.Syl)}
		}
		out.CulturePools[k] = cp
	}
	for k, v := range src.ISOCultureMap {
		out.ISOCultureMap[k] = v
	}
	for k, v := range src.Nationalities {
		out.Nationalities[k] = statsdb.BiName{EN: v.EN, RU: v.RU}
	}
	for k, v := range src.FemRussianDemonymOverrides {
		out.FemRussianDemonymMap[k] = v
	}
	for k, v := range src.NeutralOriginRU {
		out.NeutralOriginRUByISO3[k] = v
	}
	for i, r := range src.SubcommunityRoutes {
		sr := statsdb.SubcommunityRoute{
			ID: r.ID, ISO3: r.ISO3, HeritageID: r.HeritageID, ReligionID: r.ReligionID,
			CityPattern: r.CityPattern, Pool: r.Pool, Morph: r.Morph, Order: r.Order,
			DualSurname: r.DualSurname, Patronymic: r.Patronymic, Honorific: r.Honorific,
			Priority: r.Priority,
		}
		if r.WifeRetains != nil {
			v := *r.WifeRetains
			sr.WifeRetains = &v
		}
		out.SubcommunityRoutes[i] = sr
	}
	for i, m := range src.MorphologyRules {
		out.MorphologyRules[i] = statsdb.MorphologyRule{
			System: m.System, InvariantSuffix: slices.Clone(m.InvariantSuffix),
			EraCutoverYear: m.EraCutoverYear, MaritalStatusReq: m.MaritalStatusReq,
		}
	}
	for i, p := range src.IrregularPatronymics {
		out.IrregularPatronymics[i] = statsdb.IrregularPatronymic{
			System: p.System, Father: p.Father, MaleEN: p.MaleEN, FemaleEN: p.FemaleEN, MaleRU: p.MaleRU, FemaleRU: p.FemaleRU,
		}
	}
	for i, t := range src.SinosphereTaboos {
		st := statsdb.SinosphereTaboo{
			System: t.System, BannedGlobalPy: slices.Clone(t.BannedGlobalPy), UrbanMatrilineal: t.UrbanMatrilineal,
		}
		if len(t.BannedSurnamePy) > 0 {
			st.BannedSurnamePy = make(map[string][]string, len(t.BannedSurnamePy))
			for sk, sv := range t.BannedSurnamePy {
				st.BannedSurnamePy[sk] = slices.Clone(sv)
			}
		}
		out.SinosphereTaboos[i] = st
	}
	return out
}

// BuildNamesPackData exports the active statsdb naming pools and nationalities into packs.NamesPackData.
func BuildNamesPackData() packs.NamesPackData {
	src := statsdb.ExportNamesData()
	out := packs.NamesPackData{
		CulturePools:               make(map[string]packs.CulturePoolYAML, len(src.CulturePools)),
		ISOCultureMap:              make(map[string]string, len(src.ISOCultureMap)),
		Nationalities:              make(map[string]packs.BiNameYAML, len(src.Nationalities)),
		FemRussianDemonymOverrides: make(map[string]string, len(src.FemRussianDemonymMap)),
		NeutralOriginRU:            make(map[string]string, len(src.NeutralOriginRUByISO3)),
		SubcommunityRoutes:         make([]packs.SubcommunityRouteYAML, len(src.SubcommunityRoutes)),
		MorphologyRules:            make([]packs.MorphologyRuleYAML, len(src.MorphologyRules)),
		IrregularPatronymics:       make([]packs.IrregularPatronymicYAML, len(src.IrregularPatronymics)),
		SinosphereTaboos:           make([]packs.SinosphereTabooYAML, len(src.SinosphereTaboos)),
	}
	for k, p := range src.CulturePools {
		cp := packs.CulturePoolYAML{
			Order:       p.Order,
			Morph:       p.Morph,
			DualSurname: p.DualSurname,
			Patronymic:  p.Patronymic,
			Honorific:   p.Honorific,
			WifeRetains: p.WifeRetains,
			First:       make([]packs.BiNameYAML, len(p.First)),
			Last:        make([]packs.BiNameYAML, len(p.Last)),
		}
		for i, n := range p.First {
			cp.First[i] = packs.BiNameYAML{EN: n.EN, RU: n.RU, W: slices.Clone(n.W), Py: slices.Clone(n.Py), Hz: n.Hz, Syl: slices.Clone(n.Syl)}
		}
		for i, n := range p.Last {
			cp.Last[i] = packs.BiNameYAML{EN: n.EN, RU: n.RU, Wt: n.Wt, Py: slices.Clone(n.Py), Hz: n.Hz, Syl: slices.Clone(n.Syl)}
		}
		out.CulturePools[k] = cp
	}
	for k, v := range src.ISOCultureMap {
		out.ISOCultureMap[k] = v
	}
	for k, v := range src.Nationalities {
		out.Nationalities[k] = packs.BiNameYAML{EN: v.EN, RU: v.RU}
	}
	for k, v := range src.FemRussianDemonymMap {
		out.FemRussianDemonymOverrides[k] = v
	}
	for k, v := range src.NeutralOriginRUByISO3 {
		out.NeutralOriginRU[k] = v
	}
	for i, r := range src.SubcommunityRoutes {
		sr := packs.SubcommunityRouteYAML{
			ID: r.ID, ISO3: r.ISO3, HeritageID: r.HeritageID, ReligionID: r.ReligionID,
			CityPattern: r.CityPattern, Pool: r.Pool, Morph: r.Morph, Order: r.Order,
			DualSurname: r.DualSurname, Patronymic: r.Patronymic, Honorific: r.Honorific,
			Priority: r.Priority,
		}
		if r.WifeRetains != nil {
			v := *r.WifeRetains
			sr.WifeRetains = &v
		}
		out.SubcommunityRoutes[i] = sr
	}
	for i, m := range src.MorphologyRules {
		out.MorphologyRules[i] = packs.MorphologyRuleYAML{
			System: m.System, InvariantSuffix: slices.Clone(m.InvariantSuffix),
			EraCutoverYear: m.EraCutoverYear, MaritalStatusReq: m.MaritalStatusReq,
		}
	}
	for i, p := range src.IrregularPatronymics {
		out.IrregularPatronymics[i] = packs.IrregularPatronymicYAML{
			System: p.System, Father: p.Father, MaleEN: p.MaleEN, FemaleEN: p.FemaleEN, MaleRU: p.MaleRU, FemaleRU: p.FemaleRU,
		}
	}
	for i, t := range src.SinosphereTaboos {
		st := packs.SinosphereTabooYAML{
			System: t.System, BannedGlobalPy: slices.Clone(t.BannedGlobalPy), UrbanMatrilineal: t.UrbanMatrilineal,
		}
		if len(t.BannedSurnamePy) > 0 {
			st.BannedSurnamePy = make(map[string][]string, len(t.BannedSurnamePy))
			for sk, sv := range t.BannedSurnamePy {
				st.BannedSurnamePy[sk] = slices.Clone(sv)
			}
		}
		out.SinosphereTaboos[i] = st
	}
	return out
}
