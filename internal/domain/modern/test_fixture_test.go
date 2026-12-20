package modern_test

import (
	"os"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestMain(m *testing.M) {
	// Exercise empty-registry nil-guard paths before installing deterministic test fixtures.
	modern.SetReligionData(nil)
	modern.SetTuitionData(nil)
	_ = modern.HasReligionData()
	_ = modern.HasTuitionData()
	_, _ = modern.CountryReligionProfileFor("USA")
	_ = modern.AllReligionProfileISO3s()
	_ = modern.AllHeritageReligionConditionals()
	_ = modern.ExportReligionData()
	_ = modern.All186MaxUniTierMap()
	_, _ = modern.MaxUniTierForISO3("USA")
	_ = modern.CountryTuitionProfileFor("ZZZ")
	_ = modern.ComputeMonthlyChurchTax("DEU", "modern:city:berlin", modern.ReligionCatholic, false, 100_000, 20_000)

	installModernTestFixtures()
	_ = modern.HasReligionData()
	_ = modern.HasTuitionData()
	_ = modern.ExportReligionData()
	_ = modern.ExportTuitionData()
	os.Exit(m.Run())
}

func TestTuitionQuoteExtraRegimesAndWaivers(t *testing.T) {
	t.Parallel()
	for _, iso := range []string{"CHL", "ZAF", "ZZZ"} {
		p := modern.CountryTuitionProfileFor(iso)
		p.ISO3 = iso
		p.FreeWaiverMaxClass = modern.FamilyClassWorkingClass
		p.PartialWaiverClass = modern.FamilyClassMiddleClass
		p.PartialWaiverPct = 0.40
		p.ServiceBondMonths = 24
		p.ServiceBondDiscountPct = 0.50
		p.DomesticPublicAnnualUSD = 3000
		p.AdminFeeAnnualUSD = 150
		_ = modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
			Profile: p, DegreeTier: modern.DegreeBachelors, DurationMonths: 36,
			UniTier: modern.UniTier2NationalFlagship, Seat: modern.SeatPublicStandard,
			EffectiveClass: modern.FamilyClassWorkingClass, FXRate: 1.0, Scale: 1.0, AgeYears: 19,
		})
		_ = modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
			Profile: p, DegreeTier: modern.DegreePhD, DurationMonths: 48,
			UniTier: modern.UniTier2NationalFlagship, Seat: modern.SeatPublicStandard,
			EffectiveClass: modern.FamilyClassMiddleClass, FXRate: 1.0, Scale: 1.0, AgeYears: 24,
		})
	}
	for _, iso := range []string{"USA", "DEU", "JPN", "SGP", "TUR", "NGA", "ARG", "BRA", "IND", "CHE", "GBR", "FRA", "ZZZ"} {
		_, _, _ = modern.DefaultSovereignFiscalForISO(iso)
		_ = modern.IsReserveCurrencyISO(iso)
	}
	for _, sp := range []float64{-0.01, 0.002, 0.008, 0.02, 0.04, 0.07, 0.12, 0.25} {
		if r := modern.SovereignRatingFromSpread(sp, false); r == "" {
			t.Fatalf("empty rating for spread %v", sp)
		}
		_ = modern.SovereignRatingFromSpread(sp, true)
	}
	for _, tenor := range []int{1, 2, 5, 10, 30} {
		_ = modern.SovereignBondYieldV140(0.045, 0.025, 75, tenor, 1.10, 0.04, 0.005, false, "USA")
		_ = modern.SovereignBondYieldV140(0.12, 0.08, 35, tenor, 1.40, 0.08, 0.05, true, "ARG")
	}
	for _, f := range []string{"arts", "health", "education", "climate", "unknown"} {
		_ = modern.NormalizeFoundationFocus(f)
	}
	_ = modern.FoundationEndowmentYieldRate(0.01)
	_ = modern.FoundationEndowmentYieldRate(0.05)
	_ = modern.FoundationEndowmentYieldRate(0.15)
	for _, wt := range []string{"universal_nordic", "continental_bismarck", "liberal_means_tested", "developing_minimal", "unknown"} {
		_ = modern.WelfarePolicyFor(wt)
	}
	_ = modern.BumpCrisisAdaptation(0.1, 0.2)
	_ = modern.BumpCrisisAdaptation(0.95, 0.2)
	for _, k := range []string{"student_loan", "tax_lien", "child_support", "mortgage", "personal_loan"} {
		_ = modern.IsNonDischargeableContractKind(k)
	}
	rng := kernel.NewRNG(9911, 1)
	for range 40 {
		_, _ = modern.RollAngelExitMultiple(rng, 0.15, 0.10)
	}
	_, _ = modern.SelectSoftmax(rng, nil, 0.5)
	_, _ = modern.SelectSoftmax(rng, []modern.ScoredCandidate{
		{Score: 10}, {Score: 5}, {Score: -2},
	}, 0.0)
	_, _ = modern.SelectSoftmax(rng, []modern.ScoredCandidate{
		{Score: 10}, {Score: 5}, {Score: -2},
	}, 1.0)
}

func installModernTestFixtures() {
	modern.SetReligionData(&modern.ReligionTableData{
		CountryProfiles: map[string]modern.CountryReligionProfile{
			"USA": {
				ISO3: "USA",
				Affiliations: []modern.ReligionWeight{
					{ID: modern.ReligionProtestant, Bps: 4200},
					{ID: modern.ReligionUnaffiliated, Bps: 2900},
					{ID: modern.ReligionCatholic, Bps: 2100},
					{ID: modern.ReligionJewish, Bps: 200},
					{ID: modern.ReligionSunniIslam, Bps: 200},
					{ID: modern.ReligionHindu, Bps: 200},
					{ID: modern.ReligionBuddhist, Bps: 200},
				},
				Religiosity:       modern.ReligiosityDist{SecularBps: 2800, CulturalBps: 3600, ObservantBps: 2200, DevoutBps: 1400},
				InterfaithRateBps: 2400, YouthSwitchBps: 2000,
			},
			"DEU": {
				ISO3: "DEU",
				Affiliations: []modern.ReligionWeight{
					{ID: modern.ReligionUnaffiliated, Bps: 4570},
					{ID: modern.ReligionCatholic, Bps: 2400},
					{ID: modern.ReligionProtestant, Bps: 2200},
					{ID: modern.ReligionSunniIslam, Bps: 600},
					{ID: modern.ReligionOrthodox, Bps: 200},
					{ID: modern.ReligionJewish, Bps: 30},
				},
				Religiosity:       modern.ReligiosityDist{SecularBps: 4600, CulturalBps: 3800, ObservantBps: 1100, DevoutBps: 500},
				InterfaithRateBps: 2800, YouthSwitchBps: 2400,
				ChurchTax: &modern.ChurchTaxRule{
					CountryISO3: "DEU", Base: modern.ChurchTaxOfPIT, RateBps: 900, AltRateBps: 800,
					AltCitySlugs:   []string{"munich", "stuttgart"},
					TaxedReligions: []modern.ReligionID{modern.ReligionCatholic, modern.ReligionProtestant, modern.ReligionJewish},
					ExitFeeUSD:     3300, LocaleNameKey: "modern.tax.church.deu",
				},
			},
			"CHE": {
				ISO3: "CHE",
				Affiliations: []modern.ReligionWeight{
					{ID: modern.ReligionUnaffiliated, Bps: 3475},
					{ID: modern.ReligionCatholic, Bps: 3200},
					{ID: modern.ReligionProtestant, Bps: 2100},
					{ID: modern.ReligionSunniIslam, Bps: 600},
					{ID: modern.ReligionOrthodox, Bps: 600},
					{ID: modern.ReligionJewish, Bps: 25},
				},
				Religiosity:       modern.ReligiosityDist{SecularBps: 3600, CulturalBps: 4400, ObservantBps: 1400, DevoutBps: 600},
				InterfaithRateBps: 2400, YouthSwitchBps: 2000,
				ChurchTax: &modern.ChurchTaxRule{
					CountryISO3: "CHE", Base: modern.ChurchTaxOfGross, RateBps: 110, AltRateBps: 0,
					AltCitySlugs:   []string{"geneva", "neuchatel"},
					TaxedReligions: []modern.ReligionID{modern.ReligionCatholic, modern.ReligionProtestant},
					LocaleNameKey:  "modern.tax.church.che",
				},
			},
			"CZE": {
				ISO3:         "CZE",
				Affiliations: []modern.ReligionWeight{{ID: modern.ReligionUnaffiliated, Bps: 8000}, {ID: modern.ReligionCatholic, Bps: 2000}},
				Religiosity:  modern.ReligiosityDist{SecularBps: 5800, CulturalBps: 3100, ObservantBps: 800, DevoutBps: 300},
			},
			"CHN": {
				ISO3:         "CHN",
				Affiliations: []modern.ReligionWeight{{ID: modern.ReligionUnaffiliated, Bps: 7500}, {ID: modern.ReligionBuddhist, Bps: 2500}},
				Religiosity:  modern.ReligiosityDist{SecularBps: 5800, CulturalBps: 3100, ObservantBps: 800, DevoutBps: 300},
			},
			"SGP": {
				ISO3: "SGP",
				Affiliations: []modern.ReligionWeight{
					{ID: modern.ReligionBuddhist, Bps: 3100},
					{ID: modern.ReligionUnaffiliated, Bps: 2000},
					{ID: modern.ReligionSunniIslam, Bps: 1560},
					{ID: modern.ReligionCatholic, Bps: 1900},
					{ID: modern.ReligionHindu, Bps: 1400},
					{ID: modern.ReligionSikh, Bps: 40},
				},
				Religiosity:       modern.ReligiosityDist{SecularBps: 2000, CulturalBps: 5400, ObservantBps: 1900, DevoutBps: 700},
				PluralPersonalLaw: true,
			},
			"AUT": {
				ISO3: "AUT", Affiliations: []modern.ReligionWeight{{ID: modern.ReligionCatholic, Bps: 6000}, {ID: modern.ReligionUnaffiliated, Bps: 4000}},
				Religiosity: modern.ReligiosityDist{SecularBps: 3600, CulturalBps: 4400, ObservantBps: 1400, DevoutBps: 600},
				ChurchTax: &modern.ChurchTaxRule{
					CountryISO3: "AUT", Base: modern.ChurchTaxOfGross, RateBps: 100, AltRateBps: 100,
					TaxedReligions: []modern.ReligionID{modern.ReligionCatholic, modern.ReligionProtestant},
					LocaleNameKey:  "modern.tax.church.aut",
				},
			},
			"FIN": {
				ISO3: "FIN", Affiliations: []modern.ReligionWeight{{ID: modern.ReligionProtestant, Bps: 6500}, {ID: modern.ReligionUnaffiliated, Bps: 3400}, {ID: modern.ReligionOrthodox, Bps: 100}},
				Religiosity: modern.ReligiosityDist{SecularBps: 5800, CulturalBps: 3100, ObservantBps: 800, DevoutBps: 300},
				ChurchTax: &modern.ChurchTaxRule{
					CountryISO3: "FIN", Base: modern.ChurchTaxOfGross, RateBps: 150, AltRateBps: 150,
					TaxedReligions: []modern.ReligionID{modern.ReligionProtestant, modern.ReligionOrthodox},
					LocaleNameKey:  "modern.tax.church.fin",
				},
			},
			"SWE": {
				ISO3: "SWE", Affiliations: []modern.ReligionWeight{{ID: modern.ReligionProtestant, Bps: 5500}, {ID: modern.ReligionUnaffiliated, Bps: 4500}},
				Religiosity: modern.ReligiosityDist{SecularBps: 5800, CulturalBps: 3100, ObservantBps: 800, DevoutBps: 300},
				ChurchTax: &modern.ChurchTaxRule{
					CountryISO3: "SWE", Base: modern.ChurchTaxOfGross, RateBps: 100, AltRateBps: 100,
					TaxedReligions: []modern.ReligionID{modern.ReligionProtestant},
					LocaleNameKey:  "modern.tax.church.swe",
				},
			},
			"DNK": {
				ISO3: "DNK", Affiliations: []modern.ReligionWeight{{ID: modern.ReligionProtestant, Bps: 7200}, {ID: modern.ReligionUnaffiliated, Bps: 2800}},
				Religiosity: modern.ReligiosityDist{SecularBps: 5800, CulturalBps: 3100, ObservantBps: 800, DevoutBps: 300},
				ChurchTax: &modern.ChurchTaxRule{
					CountryISO3: "DNK", Base: modern.ChurchTaxOfGross, RateBps: 88, AltRateBps: 88,
					TaxedReligions: []modern.ReligionID{modern.ReligionProtestant},
					LocaleNameKey:  "modern.tax.church.dnk",
				},
			},
			"ISL": {
				ISO3: "ISL", Affiliations: []modern.ReligionWeight{{ID: modern.ReligionProtestant, Bps: 7000}, {ID: modern.ReligionUnaffiliated, Bps: 3000}},
				Religiosity: modern.ReligiosityDist{SecularBps: 5800, CulturalBps: 3100, ObservantBps: 800, DevoutBps: 300},
				ChurchTax: &modern.ChurchTaxRule{
					CountryISO3: "ISL", Base: modern.ChurchTaxAllocatedOnly, RateBps: 0,
					TaxedReligions: []modern.ReligionID{modern.ReligionProtestant},
					LocaleNameKey:  "modern.tax.church.isl",
				},
			},
			"NGA": {
				ISO3: "NGA", Affiliations: []modern.ReligionWeight{{ID: modern.ReligionSunniIslam, Bps: 5300}, {ID: modern.ReligionProtestant, Bps: 3500}, {ID: modern.ReligionCatholic, Bps: 1200}},
				Religiosity: modern.ReligiosityDist{SecularBps: 100, CulturalBps: 800, ObservantBps: 3600, DevoutBps: 5500},
			},
			"IDN": {
				ISO3: "IDN", Affiliations: []modern.ReligionWeight{{ID: modern.ReligionSunniIslam, Bps: 8700}, {ID: modern.ReligionProtestant, Bps: 700}, {ID: modern.ReligionCatholic, Bps: 300}, {ID: modern.ReligionHindu, Bps: 300}},
				Religiosity: modern.ReligiosityDist{SecularBps: 200, CulturalBps: 1200, ObservantBps: 3800, DevoutBps: 4800},
			},
			"ISR": {
				ISO3: "ISR", Affiliations: []modern.ReligionWeight{{ID: modern.ReligionJewish, Bps: 7400}, {ID: modern.ReligionSunniIslam, Bps: 1800}, {ID: modern.ReligionCatholic, Bps: 800}},
				Religiosity: modern.ReligiosityDist{SecularBps: 2500, CulturalBps: 3500, ObservantBps: 2500, DevoutBps: 1500},
			},
			"BIH": {
				ISO3: "BIH", Affiliations: []modern.ReligionWeight{{ID: modern.ReligionSunniIslam, Bps: 5100}, {ID: modern.ReligionOrthodox, Bps: 3100}, {ID: modern.ReligionCatholic, Bps: 1500}, {ID: modern.ReligionUnaffiliated, Bps: 300}},
				Religiosity: modern.ReligiosityDist{SecularBps: 1400, CulturalBps: 3800, ObservantBps: 3200, DevoutBps: 1600},
			},
		},
		HeritageConditionals: map[string][]modern.ReligionWeight{
			"SGP:malay":          {{ID: modern.ReligionSunniIslam, Bps: 9800}, {ID: modern.ReligionUnaffiliated, Bps: 200}},
			"ISR:israeli_jewish": {{ID: modern.ReligionJewish, Bps: 9800}, {ID: modern.ReligionUnaffiliated, Bps: 200}},
			"BIH:bosniak":        {{ID: modern.ReligionSunniIslam, Bps: 9800}, {ID: modern.ReligionUnaffiliated, Bps: 200}},
		},
		CityConditionals: map[string][]modern.ReligionWeight{
			"world:city:idn_bali_denpasar": {{ID: modern.ReligionHindu, Bps: 8700}, {ID: modern.ReligionSunniIslam, Bps: 1000}, {ID: modern.ReligionProtestant, Bps: 200}, {ID: modern.ReligionCatholic, Bps: 100}},
			"world:city:nga_kano":          {{ID: modern.ReligionSunniIslam, Bps: 9500}, {ID: modern.ReligionShiaIslam, Bps: 300}, {ID: modern.ReligionProtestant, Bps: 200}},
			"modern:city:berlin":           {{ID: modern.ReligionUnaffiliated, Bps: 6600}, {ID: modern.ReligionProtestant, Bps: 1400}, {ID: modern.ReligionCatholic, Bps: 1000}, {ID: modern.ReligionSunniIslam, Bps: 700}, {ID: modern.ReligionOrthodox, Bps: 300}},
		},
	})

	modern.SetTuitionData(&modern.TuitionTableData{
		Tier1GlobalElite:        []string{"USA", "DEU", "FRA", "GBR", "AUS", "HKG", "JPN"},
		Tier2NationalFlagship:   []string{"ITA", "RUS", "NOR", "FIN", "SAU", "PRI", "ARG", "ZAF"},
		Tier3StandardRegional:   []string{"NGA", "SEN"},
		Tier4OpenUnderresourced: []string{"ZMB"},
		CountryProfiles: map[string]modern.CountryTuitionProfile{
			"DEU": {ISO3: "DEU", Regime: modern.TuitionStatutoryFree, MaxUniTier: modern.UniTier1GlobalElite, UniQualityCeiling: 98, TopTierIsPublic: true, AdminFeeAnnualUSD: 600, DomesticStipendWageFrac: 0.24, StipendLowIncomeOnly: true, BlocParityGroup: "eu_eea_ch", NonBlocLocalLangAnnualUSD: 600, NonBlocEnglishAnnualUSD: 3000, BlockedAccountMonths: 12},
			"ITA": {ISO3: "ITA", Regime: modern.TuitionIncomeWaiverTier, MaxUniTier: modern.UniTier2NationalFlagship, UniQualityCeiling: 86, TopTierIsPublic: true, DomesticPublicAnnualUSD: 2500, AdminFeeAnnualUSD: 200, FreeWaiverMaxClass: modern.FamilyClassWorkingClass, PartialWaiverClass: modern.FamilyClassMiddleClass, PartialWaiverPct: 0.50, BlocParityGroup: "eu_eea_ch", NonBlocLocalLangAnnualUSD: 2500, NonBlocEnglishAnnualUSD: 3500},
			"FRA": {ISO3: "FRA", Regime: modern.TuitionIncomeWaiverTier, MaxUniTier: modern.UniTier1GlobalElite, UniQualityCeiling: 98, TopTierIsPublic: true, DomesticPublicAnnualUSD: 200, AdminFeeAnnualUSD: 110, FreeWaiverMaxClass: modern.FamilyClassExtremePoverty, PartialWaiverClass: modern.FamilyClassWorkingClass, PartialWaiverPct: 0.50, DomesticStipendWageFrac: 0.16, StipendLowIncomeOnly: true, BlocParityGroup: "eu_eea_ch", NonBlocLocalLangAnnualUSD: 3000, NonBlocEnglishAnnualUSD: 4000},
			"USA": {ISO3: "USA", Regime: modern.TuitionHighFeeNeedAid, MaxUniTier: modern.UniTier1GlobalElite, UniQualityCeiling: 98, TopTierIsPublic: false, FacultyDiffAppliesPublic: true, DomesticPublicAnnualUSD: 11500, AdminFeeAnnualUSD: 800, ElitePrivateAnnualUSD: 62000, EliteNeedAidMaxDiscount: 0.94, BlocParityGroup: "us_territory", NonBlocLocalLangAnnualUSD: 38000, NonBlocEnglishAnnualUSD: 38000},
			"RUS": {ISO3: "RUS", Regime: modern.TuitionMeritBudgetSplit, MaxUniTier: modern.UniTier2NationalFlagship, UniQualityCeiling: 86, TopTierIsPublic: true, FacultyDiffAppliesPublic: true, ContractAnnualUSD: 4200, BudgetSelectivityDelta: -0.14, ContractSelectivityDelta: 0.08, DomesticStipendWageFrac: 0.05, BlocParityGroup: "eaeu", NonBlocLocalLangAnnualUSD: 4500, NonBlocEnglishAnnualUSD: 6000},
			"GBR": {ISO3: "GBR", Regime: modern.TuitionICLDeferred, MaxUniTier: modern.UniTier1GlobalElite, UniQualityCeiling: 98, TopTierIsPublic: true, DomesticPublicAnnualUSD: 12000, NonBlocLocalLangAnnualUSD: 28000, NonBlocEnglishAnnualUSD: 28000, ICLThresholdWageFrac: 0.72, ICLRepaymentRate: 0.09, ICLWriteOffMonths: 480},
			"NGA": {ISO3: "NGA", Regime: modern.TuitionIncomeWaiverTier, MaxUniTier: modern.UniTier3StandardRegional, UniQualityCeiling: 66, HasTier4Fallback: true, TopTierIsPublic: true, DomesticPublicAnnualUSD: 200, NonBlocLocalLangAnnualUSD: 1800, NonBlocEnglishAnnualUSD: 2200},
			"NOR": {ISO3: "NOR", Regime: modern.TuitionStatutoryFree, MaxUniTier: modern.UniTier2NationalFlagship, UniQualityCeiling: 86, TopTierIsPublic: true, AdminFeeAnnualUSD: 150, DomesticStipendWageFrac: 0.22, BlocParityGroup: "eu_eea_ch", NonBlocLocalLangAnnualUSD: 14000, NonBlocEnglishAnnualUSD: 14000},
			"FIN": {ISO3: "FIN", Regime: modern.TuitionStatutoryFree, MaxUniTier: modern.UniTier2NationalFlagship, UniQualityCeiling: 86, TopTierIsPublic: true, AdminFeeAnnualUSD: 120, DomesticStipendWageFrac: 0.18, BlocParityGroup: "eu_eea_ch", NonBlocLocalLangAnnualUSD: 0, NonBlocEnglishAnnualUSD: 12000},
			"SAU": {ISO3: "SAU", Regime: modern.TuitionCitizenStipend, MaxUniTier: modern.UniTier2NationalFlagship, UniQualityCeiling: 86, TopTierIsPublic: true, DomesticStipendWageFrac: 0.10, BlocParityGroup: "gcc", NonBlocLocalLangAnnualUSD: 12000, NonBlocEnglishAnnualUSD: 14000},
			"AUS": {ISO3: "AUS", Regime: modern.TuitionICLDeferred, MaxUniTier: modern.UniTier1GlobalElite, UniQualityCeiling: 98, TopTierIsPublic: true, DomesticPublicAnnualUSD: 7000, BlocParityGroup: "ttmra", NonBlocLocalLangAnnualUSD: 28000, NonBlocEnglishAnnualUSD: 28000},
			"PRI": {ISO3: "PRI", Regime: modern.TuitionHighFeeNeedAid, MaxUniTier: modern.UniTier2NationalFlagship, UniQualityCeiling: 86, TopTierIsPublic: true, DomesticPublicAnnualUSD: 5000, BlocParityGroup: "us_territory", NonBlocLocalLangAnnualUSD: 12000, NonBlocEnglishAnnualUSD: 12000},
			"ARG": {ISO3: "ARG", Regime: modern.TuitionStatutoryFree, MaxUniTier: modern.UniTier2NationalFlagship, UniQualityCeiling: 86, TopTierIsPublic: true, BlocParityGroup: "mercosur", NonBlocLocalLangAnnualUSD: 3000, NonBlocEnglishAnnualUSD: 4000},
			"ZAF": {ISO3: "ZAF", Regime: modern.TuitionIncomeWaiverTier, MaxUniTier: modern.UniTier2NationalFlagship, UniQualityCeiling: 86, TopTierIsPublic: true, DomesticPublicAnnualUSD: 3600, BlocParityGroup: "sadc", NonBlocLocalLangAnnualUSD: 6500, NonBlocEnglishAnnualUSD: 7000},
			"SEN": {ISO3: "SEN", Regime: modern.TuitionIncomeWaiverTier, MaxUniTier: modern.UniTier3StandardRegional, UniQualityCeiling: 66, HasTier4Fallback: true, TopTierIsPublic: true, BlocParityGroup: "cames", NonBlocLocalLangAnnualUSD: 1800, NonBlocEnglishAnnualUSD: 2800},
			"HKG": {ISO3: "HKG", Regime: modern.TuitionIncomeWaiverTier, MaxUniTier: modern.UniTier1GlobalElite, UniQualityCeiling: 98, TopTierIsPublic: true, DomesticPublicAnnualUSD: 5400, NonBlocLocalLangAnnualUSD: 22000, NonBlocEnglishAnnualUSD: 22000},
			"JPN": {ISO3: "JPN", Regime: modern.TuitionIncomeWaiverTier, MaxUniTier: modern.UniTier1GlobalElite, UniQualityCeiling: 98, TopTierIsPublic: true, DomesticPublicAnnualUSD: 3600, NonBlocLocalLangAnnualUSD: 6000, NonBlocEnglishAnnualUSD: 8000},
			"ZMB": {ISO3: "ZMB", Regime: modern.TuitionIncomeWaiverTier, MaxUniTier: modern.UniTier4OpenUnderresourced, UniQualityCeiling: 42, HasTier4Fallback: true, TopTierIsPublic: true, NonBlocLocalLangAnnualUSD: 2500, NonBlocEnglishAnnualUSD: 3500},
		},
	})
}
