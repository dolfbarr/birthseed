package sim

import (
	"cmp"
	"encoding/json"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
	"birthseed/internal/storage"
)

// BuildFullWorldDataBundleV3 builds the canonical 186-country, 1,116-city Schema v3 bundle
// combining canonical YAML world tables with all 9 normalized domain/statsdb reference tables.
func BuildFullWorldDataBundleV3() storage.WorldDataBundleV3 {
	_ = EnsureEmbeddedModernHydrated()
	countries, cities, hist, attrs := storage.DefaultFullEarthDataset()

	cityExists := make(map[string]bool, len(cities))
	for _, ci := range cities {
		cityExists[ci.ID] = true
	}

	var refs storage.WorldDataV3RefTables
	for i := range countries {
		c := &countries[i]
		hydrateCountryRecordV3(c)

		// 1. country_ethnicities
		if ews, ok := statsdb.CountryEthnicityWeights(c.ISO3); ok {
			for _, ew := range ews {
				if ew.WeightBPS <= 0 {
					continue
				}
				spec, okSpec := statsdb.LookupEthnicity(ew.EthnicityID)
				pool := spec.NamingPoolID
				if !okSpec || pool == "" {
					pool = "anglo"
				}
				hLang := spec.HeritageLangID
				if hLang == "" {
					hLang = "english"
				}
				decl := spec.DeclensionClass
				if decl == "" {
					decl = "consonant_foreign"
				}
				refs.CountryEthnicities = append(refs.CountryEthnicities, storage.CountryEthnicityRow{
					CountryISO3:     c.ISO3,
					EthnicityID:     ew.EthnicityID,
					WeightBPS:       ew.WeightBPS,
					NamingPoolID:    pool,
					HeritageLangID:  hLang,
					DeclensionClass: decl,
				})
			}
		}

		// 2. country_religions & country_religion_profiles
		if rp, ok := modern.CountryReligionProfileFor(c.ISO3); ok {
			for _, rw := range rp.Affiliations {
				if rw.Bps == 0 {
					continue
				}
				refs.CountryReligions = append(refs.CountryReligions, storage.CountryReligionRow{
					CountryISO3: c.ISO3,
					ReligionID:  string(rw.ID),
					WeightBPS:   int(rw.Bps),
				})
			}
			refs.CountryReligionProfiles = append(refs.CountryReligionProfiles, buildReligionProfileRow(c.ISO3, rp))
		}

		// 3. country_languages
		refs.CountryLanguages = append(refs.CountryLanguages, buildCountryLanguageRows(c.ISO3)...)

		// 4. country_education_tuition
		refs.CountryEducationTuition = append(refs.CountryEducationTuition, buildCountryEduTuitionRow(c.ISO3))

		// 5. country_conscription
		cp := modern.CountryConscriptionPolicyFor(c.ISO3)
		refs.CountryConscription = append(refs.CountryConscription, storage.CountryConscriptionRow{
			CountryISO3:         c.ISO3,
			Tier:                int(cp.Tier),
			Gender:              int(cp.Gender),
			NoStandingArmy:      cp.NoStandingArmy,
			MinAge:              cp.MinAge,
			MaxAge:              cp.MaxAge,
			MaxDeferAge:         cp.MaxDeferAge,
			CallUpRate:          cp.CallUpRate,
			ServiceMonths:       cp.ServiceMonths,
			FemaleServiceMonths: cp.FemaleServiceMonths,
			GradServiceMonths:   cp.GradServiceMonths,
			CivilianAltMonths:   cp.CivilianAltMonths,
			AllowsUniDeferment:  cp.AllowsUniDeferment,
			WeekendOnly:         cp.WeekendOnly,
			BuyoutUSD:           int64(cp.BuyoutUSD),
			BuyoutShortMonths:   cp.BuyoutShortMonths,
			BuyoutIsDeferOnly:   cp.BuyoutIsDeferOnly,
			ExemptionTaxRate:    cp.ExemptionTaxRate,
			StipendWageFrac:     cp.StipendWageFrac,
			HarshnessMult:       cp.HarshnessMult,
		})

		// 6. country_mobility
		mp := modern.CountryMobilityProfileForISO(c.ISO3, c.GDPPerCapitaUSD)
		dnv := modern.DigitalNomadPolicyForISO(c.ISO3, 200_000)
		psw := modern.PostStudyWorkMonthsFor(c.ISO3, modern.DegreeBachelors, "")
		stemPsw := modern.PostStudyWorkMonthsFor(c.ISO3, modern.DegreeBachelors, "comp_sci")
		stemBonus := 0
		if stemPsw > psw {
			stemBonus = stemPsw - psw
		}
		whvGrp := ""
		if modern.WHVEligibilityFor("USA", c.ISO3, 24, "", 6, nil).Eligible || modern.WHVEligibilityFor("AUS", c.ISO3, 24, "", 6, nil).Eligible {
			whvGrp = "whv_partner"
		}
		refs.CountryMobility = append(refs.CountryMobility, storage.CountryMobilityRow{
			CountryISO3:               c.ISO3,
			PassportTier:              mp.PassportTier,
			MobilityBlocsCSV:          strings.Join(mp.MobilityBlocs, ","),
			DNVEnabled:                dnv.Eligible,
			DNVIncomeMult:             0,
			DNVSavingsUSD:             int64(dnv.MinSavingsUSD),
			DNVDurationMonths:         dnv.DurationMonths,
			GoldenVisaMinUSD:          int64(mp.GoldenVisaMinUSD),
			GoldenVisaAllowRealEstate: mp.GoldenVisaAllowRealEstate,
			NaturalizationYears:       mp.NaturalizationYears,
			DualCitizenshipAllowed:    mp.DualCitizenshipAllowed,
			PostStudyWorkMonths:       psw,
			PostStudySTEMBonusMonths:  stemBonus,
			WHVPartnerGroup:           whvGrp,
		})
	}

	// 7. city_ethnicities
	for _, cityID := range statsdb.AllCityEthnicityOverrideIDs() {
		if !cityExists[cityID] {
			continue
		}
		if ews, ok := statsdb.CityEthnicityWeights(cityID); ok {
			for _, ew := range ews {
				if ew.WeightBPS <= 0 {
					continue
				}
				refs.CityEthnicities = append(refs.CityEthnicities, storage.CityEthnicityRow{
					CityID:      cityID,
					EthnicityID: ew.EthnicityID,
					WeightBPS:   ew.WeightBPS,
				})
			}
		}
	}

	// 8. heritage_religion_conditionals
	for _, hr := range modern.AllHeritageReligionConditionals() {
		for _, w := range hr.Weights {
			if w.Bps == 0 {
				continue
			}
			refs.HeritageReligionConditionals = append(refs.HeritageReligionConditionals, storage.HeritageReligionConditionalRow{
				CountryISO3: hr.ISO3,
				EthnicityID: hr.EthnicityID,
				ReligionID:  string(w.ID),
				WeightBPS:   int(w.Bps),
			})
		}
	}

	bundle := storage.WorldDataBundleV3{
		Countries:    countries,
		Cities:       cities,
		Historical:   hist,
		Attributions: attrs,
		Refs:         refs,
	}
	bundle.SchemaDigest = storage.ComputeWorldDataDigest(bundle)
	return bundle
}

func hydrateCountryRecordV3(c *storage.WorldCountryRecord) {
	if c.Tier != "active" && c.WealthParetoAlpha <= 0 {
		c.WealthParetoAlpha = statsdb.DeriveWealthParetoAlpha(c.ISO3, c.WealthGini)
	}
	if c.ISO3 == "USA" {
		c.FEIEThresholdUSD = 13_290_000
	}
	c.ExpatRegime = modern.ExpatRegimeKeyForISO(c.ISO3)
	c.RemittanceTaxed = modern.IsRemittanceTaxedISO(c.ISO3)
	switch {
	case c.ISO3 == "USA":
		c.TaxRegime = modern.TaxRegimeCitizenship
	case modern.IsZeroPITISO(c.ISO3):
		c.TaxRegime = "zero_pit"
	case modern.IsTerritorialTaxISO(c.ISO3):
		c.TaxRegime = modern.TaxRegimeTerritorial
	case c.TaxRegime == "" || c.TaxRegime == modern.TaxRegimeWorldwide || c.TaxRegime == modern.TaxRegimeSpecialExpat || c.TaxRegime == modern.TaxRegimeExemptDNV:
		c.TaxRegime = "progressive_developing"
	}
	if fh, ok := modern.ForcedHeirshipForISO(c.ISO3); ok {
		c.ForcedHeirship = fh
	}
	c.CivilWillOptOut = modern.SupportsCivilWillOptOut(c.ISO3)
	c.EstateExemptionUSD = int64(modern.EstateExemptionUSDForISO(c.ISO3))

	pen := modern.PensionPolicyForISO(c.ISO3, c.GDPPerCapitaUSD)
	c.StatRetireAge = pen.StatRetireAge
	c.PensionEmpRate = pen.EmpRate
	c.PensionErRate = pen.ErRate
	c.PensionVestYears = pen.VestYears
	c.PensionFullYears = pen.FullYears
	c.PensionNetReplRate = pen.NetReplRate
	c.PensionSocialFloor = pen.SocialFloorMult
	c.WrapperArch = pen.WrapperArch
	c.WrapperKey = pen.WrapperKey
	c.WrapperAnnualCapUSD = int64(pen.WrapperAnnualCapUSD)
	c.WrapperMatchRate = pen.WrapperMatchRate
	c.WelfareTier = modern.WelfareTierForISO(c.ISO3, c.GDPPerCapitaUSD)

	hp := modern.HealthProfileForISO(c.ISO3, c.Region, c.GDPPerCapitaUSD, c.LifeExpectancy)
	c.HealthRegime = hp.Regime
	c.HealthOOP = hp.OOPShare
	c.PaidSickTier = hp.PaidSickTier
	if c.Tier != "active" {
		c.IllnessRiskMult = hp.IllnessRiskMult
	}
	c.TobaccoPrev = hp.TobaccoPrev
	c.AUDPrev = hp.AUDPrev
	c.EducationFundingMult = 1.0

	lp := modern.CountryLanguageProfileForISO(c.ISO3)
	c.PrimaryLangsCSV = strings.Join(lp.PrimaryLangs, ",")
	c.EnglishTier = lp.EnglishTier
	c.VisaCrimStrict = lp.VisaCriminalStrictness

	cv := modern.CivicProfileForISO(c.ISO3)
	c.CivicTrack = cv.CivicTrack
	c.SemiConstMonarchy = cv.SemiConstMonarchy
	c.ElectionCycleMos = int(cv.ElectionCycleTicks)
	c.ExecTermLimit = cv.ExecTermLimit

	gov := modern.DeriveCountryGovernance(c.ISO3, c.Region, c.RegimeType, c.GDPPerCapitaUSD, c.InitStability/100.0)
	if c.CorruptionIndex <= 0 {
		c.CorruptionIndex = gov.CorruptionIndex
	}
	if c.RuleOfLaw <= 0 {
		c.RuleOfLaw = gov.RuleOfLaw
	}
	if c.EnforcementClearanceMult <= 0 {
		c.EnforcementClearanceMult = gov.EnforcementClearanceMult
	}
	if c.SentencingTier == "" {
		c.SentencingTier = gov.SentencingTier
	}

	ml := modern.MaritalLawProfileForISO(c.ISO3)
	c.MaritalProp = ml.MaritalProp
	c.DivorceAccess = ml.DivorceAccess

	if idLaw, ok := modern.IdentityFamilyLawFor(c.ISO3); ok {
		c.GenderLGRTier = string(idLaw.GenderLGR)
		c.GenderMedTier = string(idLaw.GenderMed)
		c.SameSexUnionTier = string(idLaw.UnionTier)
		c.PublicExpressionRestricted = idLaw.PublicExpressionRestricted
		c.ForeignUnionRec = string(idLaw.ForeignUnionRec)
		c.SameSexParentingTier = string(idLaw.ParentingTier)
		c.SurrogacyRegime = string(idLaw.Surrogacy)
		c.ExtraterritorialSurrBan = idLaw.ExtraterritorialSurrBan
		c.SocialAcceptanceBand = int(idLaw.SocialAcceptanceBand)
	}
}

func buildReligionProfileRow(iso3 string, rp modern.CountryReligionProfile) storage.CountryReligionProfileRow {
	row := storage.CountryReligionProfileRow{
		CountryISO3:            iso3,
		SecularBps:             int(rp.Religiosity.SecularBps),
		CulturalBps:            int(rp.Religiosity.CulturalBps),
		ObservantBps:           int(rp.Religiosity.ObservantBps),
		DevoutBps:              int(rp.Religiosity.DevoutBps),
		InterfaithRateBps:      int(rp.InterfaithRateBps),
		YouthSwitchBps:         int(rp.YouthSwitchBps),
		PluralPersonalLaw:      rp.PluralPersonalLaw,
		CivilInterfaithBar:     rp.CivilInterfaithBar,
		ChurchTaxAltCitiesJSON: "[]",
	}
	if rp.ChurchTax != nil {
		row.ChurchTaxBase = int(rp.ChurchTax.Base)
		row.ChurchTaxRateBps = int(rp.ChurchTax.RateBps)
		row.ChurchTaxAltBps = int(rp.ChurchTax.AltRateBps)
		row.ChurchExitFeeUSD = int64(rp.ChurchTax.ExitFeeUSD)
		row.ChurchTaxLocaleKey = rp.ChurchTax.LocaleNameKey
		if len(rp.ChurchTax.AltCitySlugs) > 0 {
			altCities := slices.Clone(rp.ChurchTax.AltCitySlugs)
			slices.Sort(altCities)
			bAlt, _ := json.Marshal(altCities)
			row.ChurchTaxAltCitiesJSON = string(bAlt)
		}
		taxed := make([]string, 0, len(rp.ChurchTax.TaxedReligions))
		for _, tr := range rp.ChurchTax.TaxedReligions {
			taxed = append(taxed, string(tr))
		}
		row.TaxedReligionsCSV = strings.Join(taxed, ",")
	}
	return row
}

func buildCountryLanguageRows(iso3 string) []storage.CountryLanguageRow {
	lp := modern.CountryLanguageProfileForISO(iso3)
	seen := make(map[string]bool, len(lp.PrimaryLangs))
	var langs []string
	for _, l := range lp.PrimaryLangs {
		if l != "" && !seen[l] {
			seen[l] = true
			langs = append(langs, l)
		}
	}
	if len(langs) == 0 {
		langs = []string{"local_national:" + iso3}
	}
	baseShare := 10_000 / len(langs)
	rem := 10_000 - baseShare*len(langs)
	out := make([]storage.CountryLanguageRow, 0, len(langs))
	for i, l := range langs {
		share := baseShare
		if i == 0 {
			share += rem
		}
		out = append(out, storage.CountryLanguageRow{
			CountryISO3:     iso3,
			LangID:          l,
			IsOfficial:      true,
			SpeakerShareBPS: share,
		})
	}
	slices.SortFunc(out, func(a, b storage.CountryLanguageRow) int {
		return cmp.Compare(a.LangID, b.LangID)
	})
	return out
}

func buildCountryEduTuitionRow(iso3 string) storage.CountryEducationTuitionRow {
	tp := modern.CountryTuitionProfileFor(iso3)
	loanRegime := "standard_student_loan"
	if tp.ICLRepaymentRate > 0 {
		loanRegime = "icl_deferred"
	} else if tp.Regime == modern.TuitionStatutoryFree || tp.Regime == modern.TuitionCitizenStipend {
		loanRegime = "grant_or_zero"
	}
	return storage.CountryEducationTuitionRow{
		CountryISO3:              iso3,
		EduFamily:                modern.CountryEducationRegion(iso3),
		LocaleProfileKey:         modern.CountryEducationProfileKey(iso3),
		LoanRegime:               loanRegime,
		BlocsMask:                reciprocityMaskInt(iso3),
		TuitionRegime:            string(tp.Regime),
		MaxUniTier:               string(tp.MaxUniTier),
		UniQualityCeiling:        tp.UniQualityCeiling,
		HasTier4Fallback:         tp.HasTier4Fallback,
		TopTierIsPublic:          tp.TopTierIsPublic,
		FacultyDiffPublic:        tp.FacultyDiffAppliesPublic,
		VocationalMonths:         modern.CountryDegreeDurationMonths(iso3, modern.DegreeVocational, ""),
		BachelorsMonths:          modern.CountryDegreeDurationMonths(iso3, modern.DegreeBachelors, ""),
		MastersMonths:            modern.CountryDegreeDurationMonths(iso3, modern.DegreeMasters, ""),
		MedMonths:                modern.CountryDegreeDurationMonths(iso3, modern.DegreeProfessional, "medicine_clinical"),
		LawMonths:                modern.CountryDegreeDurationMonths(iso3, modern.DegreeProfessional, "law_jurisprudence"),
		PhdMonths:                modern.CountryDegreeDurationMonths(iso3, modern.DegreePhD, ""),
		MedRequiresBA:            modern.ProfessionalRequiresBachelors(iso3, "medicine_clinical"),
		LawRequiresBA:            modern.ProfessionalRequiresBachelors(iso3, "law_jurisprudence"),
		DirectLLB:                modern.DirectLLBJurisdiction(iso3),
		PhdAllowsDirectBA:        modern.PhDAllowsDirectBachelors(iso3),
		EntranceSelectivity:      0.50,
		DomPublicAnnualUSD:       tp.DomesticPublicAnnualUSD,
		DomPublicWageFrac:        tp.DomesticPublicWageFrac,
		AdminFeeAnnualUSD:        tp.AdminFeeAnnualUSD,
		ContractAnnualUSD:        tp.ContractAnnualUSD,
		ElitePrivateAnnualUSD:    tp.ElitePrivateAnnualUSD,
		FreeWaiverMaxClass:       tp.FreeWaiverMaxClass,
		PartialWaiverClass:       tp.PartialWaiverClass,
		PartialWaiverPct:         tp.PartialWaiverPct,
		EliteNeedAidMaxDisc:      tp.EliteNeedAidMaxDiscount,
		BudgetSelectivityDelta:   tp.BudgetSelectivityDelta,
		ContractSelectivityDelta: tp.ContractSelectivityDelta,
		DomStipendWageFrac:       tp.DomesticStipendWageFrac,
		StipendLowIncomeOnly:     tp.StipendLowIncomeOnly,
		NonBlocLocalUSD:          tp.NonBlocLocalLangAnnualUSD,
		NonBlocEnglishUSD:        tp.NonBlocEnglishAnnualUSD,
		EnglishTrackSelectivity:  tp.EnglishTrackSelectivity,
		BlockedAccountMonths:     tp.BlockedAccountMonths,
		ServiceBondMonths:        tp.ServiceBondMonths,
		ServiceBondDiscountPct:   tp.ServiceBondDiscountPct,
		ICLThresholdWageFrac:     tp.ICLThresholdWageFrac,
		ICLRepaymentRate:         tp.ICLRepaymentRate,
		ICLWriteOffMonths:        tp.ICLWriteOffMonths,
		ICLRealInterestRate:      tp.ICLRealInterestRate,
	}
}

func reciprocityMaskInt(iso3 string) int {
	m := modern.ReciprocityBlocsMaskForISO(iso3)
	if m > math.MaxInt {
		m = math.MaxInt
	}
	return int(m) // #nosec G115 -- bounded strictly <= math.MaxInt above (reciprocity flags fit bits 0..10)
}

func (e *Engine) reconcileWorldDataV3OnLoad(_ string) {
	if e == nil || e.State == nil {
		return
	}
	if e.Bundle != nil && (e.Bundle.DisableDefaultEarth || e.Bundle.WorldDataSQLitePath != "") {
		return
	}
	_, citiesAll, _, _, countryByISO, cityByID := storage.DefaultFullEarthDatasetRef()
	medianWageByISO := make(map[string]kernel.Amount, len(countryByISO))
	for _, ci := range citiesAll {
		if ci.MedianFormalWage <= 0 {
			continue
		}
		if ci.IsCapital || medianWageByISO[ci.CountryISO3] == 0 {
			medianWageByISO[ci.CountryISO3] = kernel.Amount(ci.MedianFormalWage)
		}
	}

	ws := e.State
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(cid)
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, e.Components, modern.CompCountry)
		if !ok {
			continue
		}
		wd, okWD := countryByISO[cc.ISO3]
		if !okWD {
			continue
		}
		dirty := false
		if cc.InformalEmpRate <= 0 && wd.InformalEmpRate > 0 {
			cc.InformalEmpRate = wd.InformalEmpRate
			dirty = true
		}
		if cc.LayoffEPLMult <= 0 && wd.LayoffEPLMult > 0 {
			cc.LayoffEPLMult = wd.LayoffEPLMult
			dirty = true
		}
		if cc.AccountOwnershipRate <= 0 && wd.AccountOwnershipRate > 0 {
			cc.AccountOwnershipRate = wd.AccountOwnershipRate
			dirty = true
		}
		if cc.PaymentRailTag == "" {
			incl := modern.CountryFinancialInclusionProfile(cc.ISO3, cc.Region, cc.AccountOwnershipRate)
			cc.MobileMoneyRate = incl.MobileMoneyRate
			cc.PaymentRailTag = incl.PaymentRailTag
			dirty = true
		}
		if cc.PovertyHeadcountRate <= 0 && wd.PovertyHeadcountRate > 0 {
			cc.PovertyHeadcountRate = wd.PovertyHeadcountRate
			dirty = true
		}
		if cc.StrikeDaysPer1K <= 0 && wd.StrikeDaysPer1K > 0 {
			cc.StrikeDaysPer1K = wd.StrikeDaysPer1K
			dirty = true
		}
		if cc.HousingOverburdenRate <= 0 && wd.HousingOverburdenRate > 0 {
			cc.HousingOverburdenRate = wd.HousingOverburdenRate
			dirty = true
		}
		if cc.InsurancePenetration <= 0 && wd.InsurancePenetration > 0 {
			cc.InsurancePenetration = wd.InsurancePenetration
			dirty = true
		}
		if cc.CrudeMarriageRate <= 0 && wd.CrudeMarriageRate > 0 {
			cc.CrudeMarriageRate = wd.CrudeMarriageRate
			dirty = true
		}
		if cc.CrudeDivorceRate <= 0 && wd.CrudeDivorceRate > 0 {
			cc.CrudeDivorceRate = wd.CrudeDivorceRate
			dirty = true
		}
		if cc.HomicideRatePer100K <= 0 && wd.HomicideRatePer100K > 0 {
			cc.HomicideRatePer100K = wd.HomicideRatePer100K
			dirty = true
		}
		if cc.ViolentVictimizationRate <= 0 && wd.ViolentVictimizationRate > 0 {
			cc.ViolentVictimizationRate = wd.ViolentVictimizationRate
			dirty = true
		}
		if cc.PropertyVictimizationRate <= 0 && wd.PropertyVictimizationRate > 0 {
			cc.PropertyVictimizationRate = wd.PropertyVictimizationRate
			dirty = true
		}
		if cc.UpperSecCompletionRate <= 0 && wd.UpperSecCompletionRate > 0 {
			cc.UpperSecCompletionRate = wd.UpperSecCompletionRate
			dirty = true
		}
		if cc.CMNNHazardMult <= 0 && wd.CMNNHazardMult > 0 {
			cc.CMNNHazardMult = wd.CMNNHazardMult
			dirty = true
		}
		if cc.NCDHazardMult <= 0 && wd.NCDHazardMult > 0 {
			cc.NCDHazardMult = wd.NCDHazardMult
			dirty = true
		}
		if cc.TaxRegime == "" && wd.TaxRegime != "" {
			cc.TaxRegime = wd.TaxRegime
			dirty = true
		}
		if cc.MedianWageLocal <= 0 && medianWageByISO[cc.ISO3] > 0 {
			cc.MedianWageLocal = medianWageByISO[cc.ISO3]
			dirty = true
		}
		if dirty {
			_ = kernel.SetComponent(ent, e.Components, modern.CompCountry, cc)
		}
	}

	// Backfill global benchmark macro sensitivities on pre-v2.2.0 saves.
	specBySector := make(map[string]globalBenchmarkSpec, len(globalBenchmarkSpecs))
	for _, sp := range globalBenchmarkSpecs {
		specBySector[sp.SectorID] = sp
	}
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		ent := ws.Entities.Get(mid)
		if ent == nil || !ent.Alive {
			continue
		}
		mc, ok, _ := kernel.GetComponent[modern.MarketComponent](ent, e.Components, modern.CompMarket)
		if !ok || mc.CountryID != 0 || (mc.RateSensitivity != 0 || mc.InflationPassthrough != 0) {
			continue
		}
		if sp, okSp := specBySector[mc.SectorID]; okSp {
			mc.RateSensitivity = sp.RateSensitivity
			mc.InflationPassthrough = sp.InflationPassthrough
			_ = kernel.SetComponent(ent, e.Components, modern.CompMarket, mc)
		}
	}

	for _, cityID := range ws.Entities.ByKind(kernel.KindCity) {
		ent := ws.Entities.Get(cityID)
		if ent == nil || !ent.Alive {
			continue
		}
		ci, ok, _ := kernel.GetComponent[modern.CityComponent](ent, e.Components, modern.CompCity)
		if !ok {
			continue
		}
		wd, okWD := cityByID[ent.DefID]
		if !okWD {
			continue
		}
		cityChanged := false
		if ci.BuildingCodeResilience <= 0 {
			ci.SeismicAnnualProb = wd.SeismicAnnualProb
			ci.CycloneAnnualProb = wd.CycloneAnnualProb
			ci.FloodAnnualProb = wd.FloodAnnualProb
			ci.DroughtHeatAnnualProb = wd.DroughtHeatAnnualProb
			ci.CoastalTsunamiRisk = wd.CoastalTsunamiRisk
			ci.BuildingCodeResilience = wd.BuildingCodeResilience
			cityChanged = true
		}
		if ci.Latitude == 0 && wd.Latitude != 0 {
			ci.Latitude = wd.Latitude
			cityChanged = true
		}
		if cityChanged {
			_ = kernel.SetComponent(ent, e.Components, modern.CompCity, ci)
		}
	}

	e.reconcileSimLODWorldDataV3(countryByISO, cityByID, medianWageByISO)
}

func (e *Engine) reconcileSimLODWorldDataV3(
	countryByISO map[string]storage.WorldCountryRecord,
	cityByID map[string]storage.WorldCityRecord,
	medianWageByISO map[string]kernel.Amount,
) {
	ws := e.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPool) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](ent, e.Components, modern.CompSimLOD)
		if !ok || len(comp.Countries) == 0 {
			continue
		}
		changed := false
		for i := range comp.Countries {
			lc := &comp.Countries[i]
			wd, okWD := countryByISO[lc.ISO3]
			if !okWD {
				continue
			}
			if lc.InformalEmpRate <= 0 {
				lc.InformalEmpRate = wd.InformalEmpRate
				lc.LayoffEPLMult = wd.LayoffEPLMult
				lc.HomicideRatePer100K = wd.HomicideRatePer100K
				lc.UpperSecCompletionRate = wd.UpperSecCompletionRate
				lc.TargetInflation = wd.TargetInflation
				lc.NaturalUnemp = wd.NaturalUnemp
				lc.NeutralRate = wd.NeutralRate
				lc.ExitTaxThreshold = kernel.Amount(wd.ExitTaxThresholdUSD)
				lc.WealthParetoAlpha = wd.WealthParetoAlpha
				changed = true
			}
			if lc.AccountOwnershipRate <= 0 && wd.AccountOwnershipRate > 0 {
				lc.AccountOwnershipRate = wd.AccountOwnershipRate
				changed = true
			}
			if lc.PaymentRailTag == "" {
				incl := modern.CountryFinancialInclusionProfile(lc.ISO3, lc.Region, lc.AccountOwnershipRate)
				lc.MobileMoneyRate = incl.MobileMoneyRate
				lc.PaymentRailTag = incl.PaymentRailTag
				changed = true
			}
			if lc.PovertyHeadcountRate <= 0 && wd.PovertyHeadcountRate > 0 {
				lc.PovertyHeadcountRate = wd.PovertyHeadcountRate
				changed = true
			}
			if lc.StrikeDaysPer1K <= 0 && wd.StrikeDaysPer1K > 0 {
				lc.StrikeDaysPer1K = wd.StrikeDaysPer1K
				changed = true
			}
			if lc.HousingOverburdenRate <= 0 && wd.HousingOverburdenRate > 0 {
				lc.HousingOverburdenRate = wd.HousingOverburdenRate
				changed = true
			}
			if lc.InsurancePenetration <= 0 && wd.InsurancePenetration > 0 {
				lc.InsurancePenetration = wd.InsurancePenetration
				changed = true
			}
			if lc.CrudeMarriageRate <= 0 && wd.CrudeMarriageRate > 0 {
				lc.CrudeMarriageRate = wd.CrudeMarriageRate
				changed = true
			}
			if lc.CrudeDivorceRate <= 0 && wd.CrudeDivorceRate > 0 {
				lc.CrudeDivorceRate = wd.CrudeDivorceRate
				changed = true
			}
			if lc.ViolentVictimizationRate <= 0 && wd.ViolentVictimizationRate > 0 {
				lc.ViolentVictimizationRate = wd.ViolentVictimizationRate
				changed = true
			}
			if lc.PropertyVictimizationRate <= 0 && wd.PropertyVictimizationRate > 0 {
				lc.PropertyVictimizationRate = wd.PropertyVictimizationRate
				changed = true
			}
			if lc.CMNNHazardMult <= 0 && wd.CMNNHazardMult > 0 {
				lc.CMNNHazardMult = wd.CMNNHazardMult
				changed = true
			}
			if lc.NCDHazardMult <= 0 && wd.NCDHazardMult > 0 {
				lc.NCDHazardMult = wd.NCDHazardMult
				changed = true
			}
			if lc.TaxRegime == "" && wd.TaxRegime != "" {
				lc.TaxRegime = wd.TaxRegime
				changed = true
			}
			if lc.MedianWageLocal <= 0 && medianWageByISO[lc.ISO3] > 0 {
				lc.MedianWageLocal = medianWageByISO[lc.ISO3]
				changed = true
			}
		}
		for i := range comp.Cities {
			lci := &comp.Cities[i]
			wd, okWD := cityByID[lci.ID]
			if !okWD || lci.BuildingCodeResilience > 0 {
				continue
			}
			lci.SeismicAnnualProb = wd.SeismicAnnualProb
			lci.CycloneAnnualProb = wd.CycloneAnnualProb
			lci.FloodAnnualProb = wd.FloodAnnualProb
			lci.DroughtHeatAnnualProb = wd.DroughtHeatAnnualProb
			lci.CoastalTsunamiRisk = wd.CoastalTsunamiRisk
			lci.BuildingCodeResilience = wd.BuildingCodeResilience
			changed = true
		}
		if changed {
			_ = kernel.SetComponent(ent, e.Components, modern.CompSimLOD, comp)
		}
	}
}
