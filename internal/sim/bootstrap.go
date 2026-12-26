package sim

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
	"birthseed/internal/storage"
	"birthseed/internal/systems/accounting"
	"birthseed/internal/systems/agents"
	"birthseed/internal/systems/business"
	"birthseed/internal/systems/career"
	"birthseed/internal/systems/crime"
	"birthseed/internal/systems/events"
	"birthseed/internal/systems/health"
	"birthseed/internal/systems/hobbies"
	"birthseed/internal/systems/household"
	"birthseed/internal/systems/housing"
	"birthseed/internal/systems/legal"
	"birthseed/internal/systems/macro"
	"birthseed/internal/systems/markets"
	"birthseed/internal/systems/migration"
	"birthseed/internal/systems/opportunities"
	"birthseed/internal/systems/policy"
	"birthseed/internal/systems/politics"
	"birthseed/internal/systems/secrets"
	"birthseed/internal/systems/simlod"
	"birthseed/internal/systems/social"
	"birthseed/internal/systems/techwaves"
	"birthseed/packs"
)

// LaunchOptions configures new character creation ("random_birth" vs "custom_birth").
type LaunchOptions struct {
	Mode                          string        // modern.LaunchModeRandomBirth (default) or modern.LaunchModeCustomBirth
	BirthRegion                   string        // "" or "whole_world" (default, all 186), "europe", "asia", "africa", "americas", "mena", "core_6"
	StartingAge                   int           // 0 (birth, default) or explicit starting age for adult scenarios
	CountryISO3                   string        // optional override in custom_birth (e.g. "NGA", "DEU", "IND", "PAK")
	InitialCitizenshipISO3        string        // optional origin citizenship override (e.g. "SYR" residing in "DEU") used for naming/heritage
	CityDefID                     string        // optional override in custom_birth (e.g. "modern:city:lagos", "world:city:deu_munich")
	StartingCashUSD               kernel.Amount // >= 0 overrides sampled cash in custom_birth; < 0 uses default
	StartingEducation             float64       // > 0 overrides starting education
	FamilyWealthClass             string        // optional explicit 5-tier family wealth class in custom_birth
	BiologicalSex                 string        // optional override in custom_birth ("female" | "male")
	GenderIdentity                string        // optional override in custom_birth ("woman" | "man" | "non_binary")
	RomanticOrientation           string        // optional override in custom_birth ("heteroromantic" | "homoromantic" | "biromantic" | "aromantic")
	EthnicityOverride             string        // optional override in custom_birth (e.g. "russian_slavic", "emirati_citizen")
	SecondaryEthnicityOverride    string        // optional second parent ethnicity in custom_birth -> 50/50 blended child heritage (v2.16.0)
	ReligionOverride              string        // optional override in custom_birth (e.g. "orthodox", "unaffiliated")
	ReligiosityOverride           string        // optional override in custom_birth ("secular" | "cultural" | "observant" | "devout")
	AutoPilotGuardrails           bool
	StorytellerPreset             string // "" / "balanced" (default), "calm", or "intense"
	QuickStartPreset              string // "" | "age18_uni_trade" | "age25_early_career" | "age35_mid_family" | "age50_late_pivot"
	BirthEra                      string // "" | "1960" | "1980" | "2000" | "2026"
	ScenarioID                    string // optional scenario ID from packs/modern-2026/scenarios.yaml
	Ironman                       bool   // locks single timeline; disables forks, rewinds, and actor switching
	CustomGivenEN                 string // optional custom given name EN (v2.16.0 Custom Birth Studio)
	CustomGivenRU                 string // optional custom given name RU
	CustomPatronymicEN            string // optional custom patronymic EN
	CustomPatronymicRU            string // optional custom patronymic RU
	CustomSurname1EN              string // optional custom primary surname EN
	CustomSurname1RU              string // optional custom primary surname RU
	CustomSurname2EN              string // optional custom secondary dual surname EN
	CustomSurname2RU              string // optional custom secondary dual surname RU
	BirthMonth                    int    // 1..12 optional birth month override (0 = default)
	FamilyStructure               string // "" | "two_parents" | "single_parent" | "orphan_kin" | "orphan_foster"
	MultipleBirthMode             string // "" (natural) | "single" | "mz_twin" | "dz_twin" | "triplet"
	SocialStratumOverride         string // optional contextual social stratum / caste override
	TraditionalLivelihoodOverride string // optional traditional livelihood override
	BirthRegisteredOverride       string // "" (auto) | "registered" | "unregistered"
	BankingTierOverride           string // "" (auto) | "unbanked" | "mobile_money" | "formal_bank" (v2.18.0 H1)
	DisabilityOverride            string // "" (random) | "none" | "autism" | "adhd" | "dyslexia" | ... (v2.19.0 I2)
	StudioMode                    string // "" | "custom" (point-buy <= 55) | "sandbox" (free sliders 1..20)
	InnateIntellect               int    // optional studio attribute override (1..20)
	InnatePhysique                int    // optional studio attribute override (1..20)
	InnateCharisma                int    // optional studio attribute override (1..20)
	InnateWillpower               int    // optional studio attribute override (1..20)
	InnateLuck                    int    // optional studio attribute override (1..20)
}

func allowLaunchOverrides(mode string) bool {
	return mode == modern.LaunchModeCustomBirth || mode == modern.LaunchModeScenario
}

// DefaultLaunchOptions returns the default Age-0 UN WPP 2024 186-country demographic-weighted birth configuration.
func DefaultLaunchOptions() LaunchOptions {
	return LaunchOptions{
		Mode:                modern.LaunchModeRandomBirth,
		BirthRegion:         BirthRegionWholeWorld,
		StartingAge:         0,
		StartingCashUSD:     -1,
		AutoPilotGuardrails: true,
	}
}

// NewModernEngine bootstraps a complete Stock-Flow Consistent modern-2026 living world economy:
// 6 countries (each with Central Bank, Treasury, AggregateHousehold clearing pools),
// 8 cities, CapitalMarketsPool, 36 sector equities (6 countries x 6 sectors),
// 48 autonomous AI firms (>= 1 per city x sector), bilateral relations,
// all 9 domain systems (macro, policy, markets, agents, career, household, opportunities, events, accounting),
// and all modern two-phase player commands.
func NewModernEngine(seed uint64, cadence kernel.TurnCadence) (*Engine, error) {
	bundle, err := packs.LoadEmbeddedModern()
	if err != nil {
		return nil, fmt.Errorf("load modern-2026 pack: %w", err)
	}
	return NewEngineFromBundle(bundle, seed, cadence)
}

// NewEngineFromBundle bootstraps a deterministic Stock-Flow Consistent world from an arbitrary
// validated LoadedBundle (modern-2026, gameplay mods, or standalone historical/sci-fi scenarios).
func NewEngineFromBundle(bundle *packs.LoadedBundle, seed uint64, cadence kernel.TurnCadence) (*Engine, error) {
	if bundle == nil {
		var err error
		bundle, err = packs.LoadEmbeddedModern()
		if err != nil {
			return nil, fmt.Errorf("load modern-2026 pack: %w", err)
		}
	}
	eng, err := NewEngine(EngineConfig{
		Seed:    seed,
		Cadence: cadence,
		Bundle:  bundle,
	})
	if err != nil {
		return nil, err
	}

	ws := eng.State
	// Global CapitalMarketsPool clearing entity (ID 4).
	capPool := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPool,
		DefID:     "modern:pool:capital_markets",
		NameRef:   kernel.NewTextRef("modern.pool.capital_markets", nil),
		CreatedAt: 0,
		Alive:     true,
	})
	eng.CapPoolID = capPool.ID

	// 1. Spawn countries + SFC per-country clearing entities (Central Bank, Treasury, HouseholdPool).
	wdCountryByISO := make(map[string]storage.WorldCountryRecord)
	wdCityByID := make(map[string]storage.WorldCityRecord)
	var customWDCountries []storage.WorldCountryRecord
	var customWDCities []storage.WorldCityRecord
	if bundle.WorldDataSQLitePath != "" {
		wstore, wErr := storage.OpenWorldDataStoreVerified(context.Background(), bundle.WorldDataSQLitePath, bundle.WorldDataSQLiteSHA256)
		if wErr != nil {
			return nil, fmt.Errorf("open pack worlddata sqlite %q: %w", bundle.WorldDataSQLitePath, wErr)
		}
		var lErr error
		customWDCountries, lErr = wstore.ListCountries(context.Background())
		if lErr == nil {
			customWDCities, lErr = wstore.ListCities(context.Background(), 0)
		}
		digest, _ := wstore.SchemaDigest(context.Background())
		_ = wstore.Close()
		if lErr != nil {
			return nil, fmt.Errorf("read pack worlddata sqlite %q: %w", bundle.WorldDataSQLitePath, lErr)
		}
		if digest == "" {
			digest = bundle.WorldDataSQLiteSHA256
		}
		eng.worldDataDigest = digest
		wdCountryByISO = make(map[string]storage.WorldCountryRecord, len(customWDCountries))
		for _, rec := range customWDCountries {
			wdCountryByISO[rec.ISO3] = rec
		}
		wdCityByID = make(map[string]storage.WorldCityRecord, len(customWDCities))
		for _, rec := range customWDCities {
			wdCityByID[rec.ID] = rec
		}
	} else if !bundle.DisableDefaultEarth {
		wdCountries, wdCities, _, _ := storage.DefaultFullEarthDataset()
		wdCountryByISO = make(map[string]storage.WorldCountryRecord, len(wdCountries))
		for _, rec := range wdCountries {
			wdCountryByISO[rec.ISO3] = rec
		}
		wdCityByID = make(map[string]storage.WorldCityRecord, len(wdCities))
		for _, rec := range wdCities {
			wdCityByID[rec.ID] = rec
		}
	}
	countryIDByDef := make(map[string]kernel.EntityID, len(bundle.Countries))
	for _, cdef := range bundle.CountryList() {
		cEnt := ws.Entities.Add(kernel.Entity{
			Kind:    kernel.KindCountry,
			DefID:   cdef.ID,
			NameRef: kernel.NewTextRef(cdef.NameKey, nil),
			BaseStats: map[kernel.StatID]float64{
				macro.StatGDPGrowth:    cdef.InitGDP,
				macro.StatInflation:    cdef.InitInflation,
				macro.StatPolicyRate:   cdef.InitPolicyRate,
				macro.StatUnemployment: cdef.InitUnemployment,
				macro.StatStability:    cdef.InitStability,
			},
			CreatedAt: 0,
			Alive:     true,
		})
		countryIDByDef[cdef.ID] = cEnt.ID

		cbEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindBank,
			DefID:     "modern:bank:" + cdef.ISO3,
			NameRef:   kernel.NewTextRef("modern.pool.central_bank", map[string]kernel.ParamValue{"Country": kernel.EntityParam(cEnt.ID)}),
			CreatedAt: 0,
			Alive:     true,
		})
		trEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindTreasury,
			DefID:     "modern:treasury:" + cdef.ISO3,
			NameRef:   kernel.NewTextRef("modern.pool.treasury", map[string]kernel.ParamValue{"Country": kernel.EntityParam(cEnt.ID)}),
			CreatedAt: 0,
			Alive:     true,
		})
		hhEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPool,
			DefID:     "modern:household:" + cdef.ISO3,
			NameRef:   kernel.NewTextRef("modern.pool.household", map[string]kernel.ParamValue{"Country": kernel.EntityParam(cEnt.ID)}),
			CreatedAt: 0,
			Alive:     true,
		})

		hp := modern.HealthProfileForISO(cdef.ISO3, cdef.Region, cdef.GDPPerCapitaUSD, cdef.LifeExpectancy)
		region := cdef.Region
		if region == "" {
			region = hp.Region
		}
		illnessMult := cdef.IllnessRiskMult
		if illnessMult <= 0 {
			illnessMult = hp.IllnessRiskMult
		}
		hRegime := cdef.HealthcareRegime
		if hRegime == "" {
			hRegime = hp.Regime
		}
		hOOP := cdef.HealthcareOOPShare
		if hOOP <= 0 {
			hOOP = hp.OOPShare
		}
		sickTier := cdef.PaidSickTier
		if sickTier == "" {
			sickTier = hp.PaidSickTier
		}
		tobPrev := cdef.TobaccoPrev
		if tobPrev <= 0 {
			tobPrev = hp.TobaccoPrev
		}
		audPrev := cdef.AUDPrev
		if audPrev <= 0 {
			audPrev = hp.AUDPrev
		}

		var idLawPtr *modern.CountryIdentityFamilyLaw
		if idLaw, okLaw := modern.IdentityFamilyLawFor(cdef.ISO3); okLaw {
			idLawCopy := idLaw
			idLawPtr = &idLawCopy
		}
		langProf := modern.CountryLanguageProfileForISO(cdef.ISO3)
		mobProf := modern.CountryMobilityProfileForISO(cdef.ISO3, cdef.GDPPerCapitaUSD)
		wdC := wdCountryByISO[cdef.ISO3]
		var countryMedianWage kernel.Amount
		for _, ci := range bundle.CityList() {
			if ci.CountryID == cdef.ID && ci.MedianFormalWage > 0 {
				if countryMedianWage == 0 || ci.MedianFormalWage > countryMedianWage {
					countryMedianWage = ci.MedianFormalWage
				}
			}
		}
		birthRegProf := modern.CountryBirthRegistrationProfile(cdef.ISO3, region, cdef.GDPPerCapitaUSD)
		countryComp := modern.CountryComponent{
			ISO3:                      cdef.ISO3,
			Currency:                  cdef.Currency,
			PotentialGDP:              cdef.PotentialGDP,
			TargetInflation:           cdef.TargetInflation,
			NaturalUnemp:              cdef.NaturalUnemp,
			NeutralRate:               cdef.NeutralRate,
			PrevPolicyRate:            cdef.InitPolicyRate,
			CPIIndex:                  1.0,
			TaxRegime:                 wdC.TaxRegime,
			MedianWageLocal:           countryMedianWage,
			IncomeTaxRate:             cdef.IncomeTaxRate,
			CapGainsTaxRate:           cdef.CapGainsTaxRate,
			InheritanceTaxRate:        cdef.InheritanceTaxRate,
			ExitTaxThreshold:          cdef.ExitTaxThreshold,
			PropCGTExemptMonths:       wdC.PropCGTExemptMonths,
			EqCGTExemptMonths:         wdC.EqCGTExemptMonths,
			LifeExpectancy:            cdef.LifeExpectancy,
			IncomeGini:                cdef.IncomeGini,
			WealthGini:                cdef.WealthGini,
			AnnualBirths:              cdef.AnnualBirths,
			TZOffset:                  cdef.TZOffset,
			RegimeType:                wdC.RegimeType,
			CentralBankID:             cbEnt.ID,
			TreasuryID:                trEnt.ID,
			HouseholdPoolID:           hhEnt.ID,
			PrimaryEnrollRate:         cdef.PrimaryEnrollRate,
			SecondaryEnrollRate:       cdef.SecondaryEnrollRate,
			TertiaryEnrollRate:        cdef.TertiaryEnrollRate,
			UpperSecCompletionRate:    wdC.UpperSecCompletionRate,
			ChildLabourRate:           cdef.ChildLabourRate,
			InformalEmpRate:           wdC.InformalEmpRate,
			LayoffEPLMult:             wdC.LayoffEPLMult,
			AccountOwnershipRate:      wdC.AccountOwnershipRate,
			MobileMoneyRate:           modern.CountryFinancialInclusionProfile(cdef.ISO3, region, wdC.AccountOwnershipRate).MobileMoneyRate,
			PaymentRailTag:            modern.CountryFinancialInclusionProfile(cdef.ISO3, region, wdC.AccountOwnershipRate).PaymentRailTag,
			PovertyHeadcountRate:      wdC.PovertyHeadcountRate,
			StrikeDaysPer1K:           wdC.StrikeDaysPer1K,
			HousingOverburdenRate:     wdC.HousingOverburdenRate,
			InsurancePenetration:      wdC.InsurancePenetration,
			CrudeMarriageRate:         wdC.CrudeMarriageRate,
			CrudeDivorceRate:          wdC.CrudeDivorceRate,
			LaborMarketTightness:      1.0,
			HomicideRatePer100K:       wdC.HomicideRatePer100K,
			ViolentVictimizationRate:  wdC.ViolentVictimizationRate,
			PropertyVictimizationRate: wdC.PropertyVictimizationRate,
			GDPPerCapitaUSD:           cdef.GDPPerCapitaUSD,
			WealthParetoAlpha: func() float64 {
				if cdef.WealthParetoAlpha > 0 {
					return cdef.WealthParetoAlpha
				}
				return statsdb.DeriveWealthParetoAlpha(cdef.ISO3, cdef.WealthGini)
			}(),
			Region:                    region,
			IllnessRiskMult:           illnessMult,
			CMNNHazardMult:            wdC.CMNNHazardMult,
			NCDHazardMult:             wdC.NCDHazardMult,
			PPPAnchorMinor:            modern.ActiveRuleset(bundle).EffectivePPPWageAnchor(),
			HealthcareRegime:          hRegime,
			HealthcareOOPShare:        hOOP,
			PaidSickTier:              sickTier,
			TobaccoPrev:               tobPrev,
			AUDPrev:                   audPrev,
			WelfareTier:               modern.WelfareTierForISO(cdef.ISO3, cdef.GDPPerCapitaUSD),
			IdentityFamilyLaw:         idLawPtr,
			PrimaryLangs:              langProf.PrimaryLangs,
			EnglishProficiencyTier:    langProf.EnglishTier,
			MobilityBlocs:             mobProf.MobilityBlocs,
			PassportTier:              mobProf.PassportTier,
			NaturalizationYears:       mobProf.NaturalizationYears,
			DualCitizenshipAllowed:    mobProf.DualCitizenshipAllowed,
			GoldenVisaMinUSD:          mobProf.GoldenVisaMinUSD,
			GoldenVisaAllowRealEstate: mobProf.GoldenVisaAllowRealEstate,
			VisaCriminalStrictness:    langProf.VisaCriminalStrictness,
			BirthRegistrationRate:     birthRegProf.BirthRegistrationRate,
			BirthRegUrbanRuralRatio:   birthRegProf.UrbanRuralRatio,
			CitizenshipRule:           birthRegProf.CitizenshipRule,
		}
		modern.HydrateCountryPension(&countryComp)
		modern.HydrateCountryGovernance(&countryComp)
		if cbtRule, hasCBT := modern.ActiveRuleset(bundle).CitizenshipTaxRuleForISO(cdef.ISO3); hasCBT {
			countryComp.HasCitizenshipTax = true
			countryComp.FEIEThresholdMinor = cbtRule.FEIEThresholdMinor
		}
		modern.HydrateCountryCivic(&countryComp)
		if err := kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, countryComp); err != nil {
			return nil, err
		}

		// Seed initial domestic money supply from Central Bank -> HouseholdPool & CapitalMarketsPool.
		fx := ws.Ledger.FXRates[cdef.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		hhSeed := kernel.Amount(math.Round(100_000_000_000 * fx))
		if hhSeed <= 0 {
			hhSeed = 100_000_000_000
		}
		if err := ws.Ledger.Mint(0, hhEnt.ID, cdef.Currency, hhSeed, "bootstrap:hh_supply"); err != nil {
			return nil, err
		}
		if err := ws.Ledger.Mint(0, capPool.ID, cdef.Currency, hhSeed/2, "bootstrap:cap_pool"); err != nil {
			return nil, err
		}
		if err := ws.Ledger.Mint(0, trEnt.ID, cdef.Currency, hhSeed/4, "bootstrap:treasury"); err != nil {
			return nil, err
		}
	}

	// 2. Bilateral relations (trade pacts, tariffs).
	for _, bi := range bundle.Bilateral {
		fromID := countryIDByDef[bi.From]
		toID := countryIDByDef[bi.To]
		if fromID == 0 || toID == 0 {
			continue
		}
		ws.Graph.Add(kernel.Relation{
			From:      fromID,
			To:        toID,
			Kind:      bi.Kind,
			Strength:  bi.Strength,
			Symmetric: bi.Kind == kernel.RelTradePact,
			CreatedAt: 0,
		})
	}

	// 2b. v2.15.0 E1: Seed RelHistoricalScar edges from BilateralHistory scaled by birth era.
	originYear := ws.Clock.Calendar.StartYear
	if originYear <= 0 {
		originYear = 2026
	}
	cList := bundle.CountryList()
	for i := 0; i < len(cList); i++ {
		idA := countryIDByDef[cList[i].ID]
		if idA == 0 {
			continue
		}
		for j := i + 1; j < len(cList); j++ {
			idB := countryIDByDef[cList[j].ID]
			if idB == 0 {
				continue
			}
			if scar, okScar := modern.SeedBilateralScarStrength(cList[i].ISO3, cList[j].ISO3, originYear); okScar {
				ws.Graph.Add(kernel.Relation{
					From:      idA,
					To:        idB,
					Kind:      kernel.RelHistoricalScar,
					Strength:  scar,
					Symmetric: true,
					CreatedAt: 0,
				})
			}
		}
	}

	// 3. Spawn 8 cities linked via RelLocatedIn -> Country.
	cityIDs := make([]kernel.EntityID, 0, len(bundle.Cities))
	for _, cidef := range bundle.CityList() {
		countryID := countryIDByDef[cidef.CountryID]
		cityEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindCity,
			DefID:     cidef.ID,
			NameRef:   kernel.NewTextRef(cidef.NameKey, nil),
			CreatedAt: 0,
			Alive:     true,
		})
		wdCi := wdCityByID[cidef.ID]
		var cISO, cReg string
		var cGDP float64
		if cEnt := ws.Entities.Get(countryID); cEnt != nil {
			if cc, okCC, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); okCC {
				cISO, cReg, cGDP = cc.ISO3, cc.Region, cc.GDPPerCapitaUSD
			}
		}
		subProf := modern.ResolveSubnationalCityProfile(cidef.ID, cISO, cidef.Population)
		envProf := modern.ResolveCityEnvironmentalProfile(cISO, cReg, subProf.SettlementTier, wdCi.DroughtHeatAnnualProb, cGDP)
		if err := kernel.SetComponent(cityEnt, eng.Components, modern.CompCity, modern.CityComponent{
			CountryID:               countryID,
			Population:              cidef.Population,
			CostOfLivingMult:        cidef.CostOfLivingMult,
			MedianFormalWage:        cidef.MedianFormalWage,
			PropertyIndex:           cidef.PropertyIndex,
			RentIndex:               cidef.RentIndex,
			MonthlyDepthUSD:         cidef.MonthlyDepthUSD,
			SectorBonuses:           cidef.SectorBonuses,
			SeismicAnnualProb:       wdCi.SeismicAnnualProb,
			CycloneAnnualProb:       wdCi.CycloneAnnualProb,
			FloodAnnualProb:         wdCi.FloodAnnualProb,
			DroughtHeatAnnualProb:   wdCi.DroughtHeatAnnualProb,
			CoastalTsunamiRisk:      wdCi.CoastalTsunamiRisk,
			BuildingCodeResilience:  wdCi.BuildingCodeResilience,
			Latitude:                wdCi.Latitude,
			AdminRegion:             subProf.AdminRegion,
			SettlementTier:          subProf.SettlementTier,
			SubnationalLEDeltaYears: subProf.LEDeltaYears,
			SubnationalLiteracyMult: subProf.LiteracyMult,
			SubnationalInformalMult: subProf.InformalMult,
			WildfireAnnualProb:      envProf.WildfireAnnualProb,
			PM25AnnualUgM3:          envProf.PM25AnnualUgM3,
			CleanCookingAccessPct:   envProf.CleanCookingAccessPct,
			PowerOutageMonthlyAvg:   envProf.PowerOutageMonthlyAvg,
			WASHSafeWaterPct:        envProf.WASHSafeWaterPct,
			WASHSanitationPct:       envProf.WASHSanitationPct,
		}); err != nil {
			return nil, err
		}
		ws.Graph.Add(kernel.Relation{
			From:      cityEnt.ID,
			To:        countryID,
			Kind:      kernel.RelLocatedIn,
			CreatedAt: 0,
		})
		cityIDs = append(cityIDs, cityEnt.ID)
	}

	// 4. Spawn 36 sector equities (6 countries x 6 sectors).
	sectors := bundle.SectorList()
	sectorIDs := make([]string, 0, len(sectors))
	for _, s := range sectors {
		sectorIDs = append(sectorIDs, s.ID)
	}
	for _, cdef := range bundle.CountryList() {
		countryID := countryIDByDef[cdef.ID]
		fx := ws.Ledger.FXRates[cdef.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		for _, sec := range sectors {
			localPrice := kernel.Amount(math.Round(float64(sec.BasePriceUSD) * fx))
			if localPrice < 100 {
				localPrice = 100
			}
			qDiv := kernel.Amount(math.Round(float64(localPrice) * sec.DividendYield / 4.0))
			mEnt := ws.Entities.Add(kernel.Entity{
				Kind:  kernel.KindMarket,
				DefID: fmt.Sprintf("modern:market:%s:%s", cdef.ISO3, sec.ID),
				NameRef: kernel.NewTextRef("modern.market.name", map[string]kernel.ParamValue{
					"Country": kernel.EntityParam(countryID),
					"Sector":  kernel.RefParam(kernel.NewTextRef(sec.NameKey, nil)),
				}),
				CreatedAt: 0,
				Alive:     true,
			})
			defVol, defDiv := modern.DefaultSectorVolAndDiv(sec.ID)
			if sec.Volatility > 0 {
				defVol = sec.Volatility
			}
			if sec.DividendYield > 0 {
				defDiv = sec.DividendYield
			}
			if err := kernel.SetComponent(mEnt, eng.Components, modern.CompMarket, modern.MarketComponent{
				SectorID:             sec.ID,
				CountryID:            countryID,
				Currency:             cdef.Currency,
				Price:                localPrice,
				PrevPrice:            localPrice,
				QuarterlyDividend:    qDiv,
				MarketDepthUSD:       sec.MarketDepthUSD,
				History:              []kernel.Amount{localPrice},
				RateSensitivity:      sec.RateSensitivity,
				InflationPassthrough: sec.InflationPassthrough,
				Beta:                 sec.Beta,
				Volatility:           defVol,
				DividendYieldBase:    defDiv,
			}); err != nil {
				return nil, err
			}
		}
	}
	if err := ensureGlobalBenchmarkMarketsForBundle(ws, eng.Components, bundle); err != nil {
		return nil, err
	}

	// 5. Spawn autonomous AI firms (1 per City x Sector) and deterministically link global MNCs.
	firmNum := int64(1)
	for _, cityID := range cityIDs {
		cityEnt := ws.Entities.Get(cityID)
		ci, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity)
		countryEnt := ws.Entities.Get(ci.CountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, eng.Components, modern.CompCountry)
		usedCityMNCs := make(map[string]bool, len(sectors))

		for _, sec := range sectors {
			nameRef := kernel.NewTextRef("modern.firm.name", map[string]kernel.ParamValue{
				"Sector": kernel.RefParam(kernel.NewTextRef(sec.NameKey, nil)),
				"Num":    kernel.IntParam(firmNum),
				"City":   kernel.EntityParam(cityID),
			})
			sponsorTier := modern.IsSponsorshipEligibleFirm(sec.ID, 15, false)
			var mncGroupID string
			var mncFootprint []string
			if mnc, okMNC := assignMNCFirmMetadata(bundle, cityEnt.DefID, cc.ISO3, sec.ID, usedCityMNCs); okMNC {
				nameRef = kernel.NewTextRef(mnc.NameKey, nil)
				mncGroupID = mnc.ID
				mncFootprint = append([]string(nil), mnc.FootprintISO3s...)
				sponsorTier = 2
			}
			fEnt := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindFirm,
				DefID:     fmt.Sprintf("modern:firm:%s:%s", sec.ID, cc.ISO3),
				NameRef:   nameRef,
				CreatedAt: 0,
				Alive:     true,
			})
			firmNum++
			seedCap, err := kernel.MulDiv(ci.MedianFormalWage, 40, 1)
			if err != nil || seedCap < 10_000 {
				seedCap = 10_000
			}
			if err := ws.Ledger.Transfer(0, capPool.ID, fEnt.ID, cc.Currency, seedCap, "bootstrap:firm_seed", true); err != nil {
				return nil, err
			}
			ws.Graph.Add(kernel.Relation{
				From:      fEnt.ID,
				To:        cityID,
				Kind:      kernel.RelLocatedIn,
				CreatedAt: 0,
			})
			if err := kernel.SetComponent(fEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
				CityID:              cityID,
				SectorID:            sec.ID,
				Currency:            cc.Currency,
				Headcount:           15,
				VisaSponsorshipTier: sponsorTier,
				MNCGroupID:          mncGroupID,
				MNCFootprintISO3s:   mncFootprint,
			}); err != nil {
				return nil, err
			}
		}
	}

	// 6-7. Wire modern systems, EventBus subscriptions, two-phase commands & initialize SimLOD pool.
	eng.wireModernRuntime(capPool.ID, sectorIDs)
	if bundle.WorldDataSQLitePath != "" {
		if err := eng.InitSimLODFromDataset(customWDCountries, customWDCities); err != nil {
			return nil, fmt.Errorf("init custom simlod cohort pool: %w", err)
		}
	} else if !bundle.DisableDefaultEarth {
		if err := eng.InitSimLODDefault(); err != nil {
			return nil, fmt.Errorf("init simlod cohort pool: %w", err)
		}
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		return nil, fmt.Errorf("post-bootstrap conservation check: %w", err)
	}
	return eng, nil
}

// wireModernRuntime registers all modern domain systems, EventBus subscriptions,
// two-phase command handlers, and action catalog providers onto e without building world entities.
func (e *Engine) wireModernRuntime(capPoolID kernel.EntityID, sectorIDs []string) {
	bundle := e.Bundle
	if len(sectorIDs) == 0 && bundle != nil {
		sectors := bundle.SectorList()
		sectorIDs = make([]string, 0, len(sectors))
		for _, s := range sectors {
			sectorIDs = append(sectorIDs, s.ID)
		}
	}
	if e.Bus == nil {
		e.Bus = kernel.NewEventBus()
	}
	if e.handlers == nil {
		e.handlers = make(map[string]CommandHandler)
	}
	e.registerBuiltinCommands()

	macroSys := macro.New()
	policySys := policy.New()
	marketSys := markets.New(capPoolID)
	marketSys.Subscribe(e.Bus)
	agentSys := agents.New(capPoolID, sectorIDs)
	agentSys.Subscribe(e.Bus)
	migSys := migration.New()
	migSys.Subscribe(e.Bus)
	careerSys := career.New().WithCatalog(bundle.CareerList(), bundle.FacultyList())
	careerSys.Subscribe(e.Bus)
	bizSys := business.New(capPoolID)
	bizSys.Subscribe(e.Bus)
	crimeSys := crime.New(capPoolID)
	crimeSys.Subscribe(e.Bus)
	housingSys := housing.New()
	housingSys.Subscribe(e.Bus)
	socialSys := social.New(capPoolID)
	socialSys.Subscribe(e.Bus)
	secretsSys := secrets.New(capPoolID)
	secretsSys.Subscribe(e.Bus)
	householdSys := household.New().WithCatalog(bundle.CareerList(), bundle.FacultyList()).WithRituals(bundle.RitualList())
	householdSys.Subscribe(e.Bus)
	healthSys := health.New()
	oppSys := opportunities.New().WithCatalog(bundle.CareerList(), bundle.FacultyList())
	eventSys := events.New(bundle.StoryletList())
	legalSys := legal.New()
	legalSys.Subscribe(e.Bus)
	acctSys := accounting.New()
	acctSys.Subscribe(e.Bus)

	e.RegisterSystem(macroSys)
	e.RegisterSystem(simlod.New())
	e.RegisterSystem(techwaves.New())
	e.RegisterSystem(policySys)
	polSys := politics.New()
	polSys.Subscribe(e.Bus)
	e.RegisterSystem(polSys)
	e.RegisterSystem(marketSys)
	e.RegisterSystem(agentSys)
	e.RegisterSystem(migSys)
	e.RegisterSystem(careerSys)
	e.RegisterSystem(bizSys)
	e.RegisterSystem(crimeSys)
	e.RegisterSystem(housingSys)
	e.RegisterSystem(socialSys)
	e.RegisterSystem(secretsSys)
	e.RegisterSystem(hobbies.New())
	e.RegisterSystem(householdSys)
	e.RegisterSystem(healthSys)
	e.RegisterSystem(oppSys)
	e.RegisterSystem(eventSys)
	e.RegisterSystem(legalSys)
	e.RegisterSystem(acctSys)

	e.registerModernCommands()
	e.registerBusinessCommands()
	e.registerHousingCommands()
	e.registerCreditCommands()
	e.registerSurvivalCommands()
	e.registerRetirementCommands()
	e.registerSocialCommands()
	e.registerEducationCommands()
	e.registerSimLODCommands()
	e.registerPoliticsCommands()
	e.registerTechWaveCommands()
	e.registerLegalCommands()
	e.registerCrimeCommands()
	e.registerMigrationCommands()
	e.registerResearchCommands()
	e.registerHealthCommands()
	e.registerHabitCommands()
	e.registerHobbyCommands()
	registerV0205WealthCommands(e)
	e.registerV0213Commands()
	e.registerBusinessV140Commands()
	e.registerLifecycleV240Commands()
	e.registerWealthV140Commands()
	e.registerGeopoliticsV140Commands()
	e.registerMigrationV140Commands()
	e.registerSecretsCommands()
	e.registerCreativeV2100Commands()
	e.registerV2110Commands()
	e.registerV2120Commands()
	e.registerV2130Commands()
	e.registerV2140Commands()
	e.registerV2150Commands()
	e.registerV2170Commands()
	e.registerV2180Commands()
	e.registerV2190Commands()
	e.registerV2210Commands()
	e.registerV2230Commands()
	e.registerModernActionProviders()
	e.reconcileV140OnLoad()
}

// NewPlayableModernEngine creates the modern-2026 living world and spawns a protagonist via opts.
func NewPlayableModernEngine(seed uint64, cadence kernel.TurnCadence, opts LaunchOptions) (*Engine, error) {
	bundle, err := packs.LoadEmbeddedModern()
	if err != nil {
		return nil, fmt.Errorf("load modern-2026 pack: %w", err)
	}
	return NewPlayableEngineFromBundle(bundle, seed, cadence, opts)
}

// NewPlayableEngineFromBundle creates a living world from bundle and spawns a protagonist via opts.
func NewPlayableEngineFromBundle(bundle *packs.LoadedBundle, seed uint64, cadence kernel.TurnCadence, opts LaunchOptions) (*Engine, error) {
	eng, err := NewEngineFromBundle(bundle, seed, cadence)
	if err != nil {
		return nil, err
	}
	if _, err := eng.SpawnCharacter(opts); err != nil {
		return nil, err
	}
	modern.FindOrCreateMacroRegime(eng.State, eng.Components)
	if err := eng.seedAllExpandedMarkets(); err != nil {
		return nil, err
	}
	return eng, nil
}

// SpawnCharacter creates a protagonist using either demographic-weighted random birth
// or custom birthplace selection, funding starting household wealth via SFC transfer.
func (e *Engine) SpawnCharacter(opts LaunchOptions) (kernel.EntityID, error) {
	ws := e.State
	var scDef modern.ScenarioDef
	hasScenario := false
	if scID := strings.TrimSpace(opts.ScenarioID); scID != "" {
		if e.Bundle == nil {
			return 0, fmt.Errorf("sim: scenario %q requested without loaded bundle", scID)
		}
		def, ok := e.Bundle.Scenarios[scID]
		if !ok {
			return 0, fmt.Errorf("sim: unknown scenario %q", scID)
		}
		scDef = def
		hasScenario = true
		opts.Mode = modern.LaunchModeScenario
		if opts.CountryISO3 == "" {
			opts.CountryISO3 = def.Start.CountryISO3
		}
		if opts.InitialCitizenshipISO3 == "" && def.Start.CitizenshipISO3 != "" {
			opts.InitialCitizenshipISO3 = def.Start.CitizenshipISO3
		}
		if opts.CityDefID == "" {
			opts.CityDefID = def.Start.CityDefID
		}
		if opts.StartingAge == 0 && def.Start.StartingAge > 0 {
			opts.StartingAge = def.Start.StartingAge
		}
		if opts.StartingCashUSD < 0 && def.Start.StartingCashUSD >= 0 {
			opts.StartingCashUSD = def.Start.StartingCashUSD
		}
		if opts.StartingEducation == 0 && def.Start.StartingEducation > 0 {
			opts.StartingEducation = def.Start.StartingEducation
		}
		if opts.FamilyWealthClass == "" && def.Start.FamilyWealthClass != "" {
			opts.FamilyWealthClass = def.Start.FamilyWealthClass
		}
		if opts.QuickStartPreset == "" && def.Start.QuickStartPreset != "" {
			opts.QuickStartPreset = def.Start.QuickStartPreset
		}
		if opts.StorytellerPreset == "" && def.Start.StorytellerPreset != "" {
			opts.StorytellerPreset = def.Start.StorytellerPreset
		}
		if def.Start.LockIronmanDefault {
			opts.Ironman = true
		}
	}
	if opts.Ironman {
		ws.IronmanMode = true
	}
	if opts.StorytellerPreset != "" {
		ws.StorytellerPreset = opts.StorytellerPreset
	}
	if strings.TrimSpace(opts.BirthEra) != "" {
		ApplyBirthEra(ws, e.Components, opts.BirthEra)
	}
	mode := opts.Mode
	if mode == "" {
		mode = modern.LaunchModeRandomBirth
	}
	birthRNG := kernel.SplitRNG(ws.Seed, "coming_of_age", kernel.EntityID(ws.WorldOriginEpoch), ws.Clock.Tick) // #nosec G115 -- non-negative epoch

	countryID, cityID, err := e.pickLaunchLocation(birthRNG, mode, opts.BirthRegion, opts.CountryISO3, opts.CityDefID)
	if err != nil {
		return 0, err
	}
	countryEnt := ws.Entities.Get(countryID)
	cityEnt := ws.Entities.Get(cityID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, e.Components, modern.CompCountry)
	city, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity)

	startAge := opts.StartingAge
	if startAge == 0 && opts.QuickStartPreset != "" {
		startAge = modern.QuickStartStartingAge(opts.QuickStartPreset)
	}
	if startAge < 0 {
		startAge = 0
	}

	// Scale base 2026 wage to current world CPI/redenomination when spawning into an evolved world (Tick > 0).
	effMedianWage := city.MedianFormalWage
	if ws.Clock.Tick > 0 {
		effMedianWage = modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		if effMedianWage < 10_000 {
			effMedianWage = 10_000
		}
	}

	// Sample 3-part starting wealth mixture for adult starts AND 5-tier family socioeconomic class;
	// Age 0..17 starts with family household support ($0 personal cash until Age 18 coming-of-age).
	wealthRes := statsdb.SampleStartingWealth(birthRNG, effMedianWage, cc.WealthGini)
	startCashLocal := kernel.Amount(0)
	wealthTier := string(wealthRes.Tier)
	if startAge >= 18 {
		startCashLocal = wealthRes.Amount
	}
	overrideCash := allowLaunchOverrides(mode) && opts.StartingCashUSD >= 0
	if overrideCash {
		fx := ws.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		if ws.Clock.Tick > 0 {
			startCashLocal = modern.ScaleUSDReal2026ToLocal(opts.StartingCashUSD, modern.USCPIIndex(ws, e.Components), fx)
		} else {
			startCashLocal = kernel.Amount(math.Round(float64(opts.StartingCashUSD) * fx))
		}
		wealthTier = "custom"
	}

	famIn := statsdb.FamilyWealthInput{
		ISO3:              cc.ISO3,
		MedianMonthlyWage: effMedianWage,
		GDPPerCapitaUSD:   cc.GDPPerCapitaUSD,
		WealthGini:        cc.WealthGini,
		WealthParetoAlpha: cc.WealthParetoAlpha,
		ChildLabourRate:   cc.ChildLabourRate,
	}
	famRNG := kernel.SplitRNG(ws.Seed, "family_wealth_class", kernel.EntityID(ws.WorldOriginEpoch), ws.Clock.Tick) // #nosec G115 -- non-negative epoch
	famWealth := statsdb.SampleFamilyWealth(famRNG, famIn)
	if allowLaunchOverrides(mode) {
		if wantClass := strings.TrimSpace(opts.FamilyWealthClass); statsdb.IsValidFamilyWealthClass(wantClass) {
			famWealth = statsdb.SampleFamilyWealthForClass(famRNG, statsdb.FamilyWealthClass(wantClass), famIn)
		} else if startAge >= 18 && opts.StartingCashUSD > 0 {
			annualWage, _ := kernel.MulDiv(effMedianWage, 12, 1)
			inferred := statsdb.InferFamilyWealthClassFromCash(startCashLocal, annualWage)
			famWealth = statsdb.SampleFamilyWealthForClass(famRNG, inferred, famIn)
		}
	}

	var edu, health, stress, rep float64
	if startAge < 18 {
		health = 95
		stress = 5
		rep = 5
		if startAge >= 6 {
			edu = math.Min(float64(startAge-5)*4.0, 55.0)
		}
	} else {
		health = 88
		stress = 12
		rep = 10
		edu = 38.0 + birthRNG.Float64()*24.0
		switch wealthRes.Tier {
		case statsdb.WealthTierTop:
			edu = math.Min(edu+16.0, 90.0)
		case statsdb.WealthTierBottom:
			edu = math.Max(edu-12.0, 18.0)
		case statsdb.WealthTierMiddle:
		}
	}
	if opts.StartingEducation > 0 {
		edu = opts.StartingEducation
	}

	idRNG := kernel.SplitRNG(ws.Seed, "birth_identity", 0, ws.Clock.Tick)
	bioSex, genderID, orient := modern.SampleIdentity(idRNG)
	if opts.BiologicalSex == modern.BioSexFemale || opts.BiologicalSex == modern.BioSexMale {
		bioSex = opts.BiologicalSex
		if bioSex == modern.BioSexFemale {
			genderID = modern.GenderWoman
		} else {
			genderID = modern.GenderMan
		}
	}
	if opts.GenderIdentity == modern.GenderWoman || opts.GenderIdentity == modern.GenderMan || opts.GenderIdentity == modern.GenderNonBinary {
		genderID = opts.GenderIdentity
	}
	if opts.RomanticOrientation == modern.OrientHetero || opts.RomanticOrientation == modern.OrientHomo ||
		opts.RomanticOrientation == modern.OrientBi || opts.RomanticOrientation == modern.OrientAro {
		orient = opts.RomanticOrientation
	}
	cityDefID := ""
	if cEnt := ws.Entities.Get(cityID); cEnt != nil {
		cityDefID = cEnt.DefID
	}
	if allowLaunchOverrides(mode) && startAge == 0 && ws.Clock.Tick == 0 && opts.BirthMonth >= 2 && opts.BirthMonth <= 12 {
		ws.Clock.Tick = kernel.Tick(opts.BirthMonth - 1)
	}
	birthYear := resolveBirthYearFromEraOrClock(ws, opts.BirthEra, startAge)
	nameISO3 := cc.ISO3
	nameCityDefID := cityDefID
	if citISO := strings.ToUpper(strings.TrimSpace(opts.InitialCitizenshipISO3)); citISO != "" && !strings.EqualFold(citISO, cc.ISO3) {
		nameISO3 = citISO
		nameCityDefID = ""
	}
	lineage := buildBirthLineageV131(ws.Seed, cityID, ws.Clock.Tick, nameISO3, nameCityDefID, birthYear, opts)
	isFemPlayer := bioSex == modern.BioSexFemale
	nameGuard := statsdb.NewNameGuard()
	nameGuard.BlockedSubstrings = e.blockedNames
	ident := statsdb.GenerateIdentityV2160(birthRNG, statsdb.NameGenRequest{
		ISO3:               nameISO3,
		HeritageID:         modern.PrimaryEthnicity(lineage.ChildHer),
		ReligionID:         string(lineage.PlayerRel),
		CityDefID:          nameCityDefID,
		PoolOverride:       lineage.ChildRoute.PoolID,
		Sex:                bioSex,
		BirthYear:          birthYear,
		SurnameEN:          lineage.ChildSur1EN,
		SurnameRU:          lineage.ChildSur1RU,
		Surname2EN:         lineage.ChildSur2EN,
		Surname2RU:         lineage.ChildSur2RU,
		BirthOrderInFamily: 1,
		AgeYears:           startAge,
	}, nameGuard)
	ident = applyCustomNameOverrides(ident, lineage.ChildRoute, isFemPlayer, birthYear, opts)
	nameGuard.RecordPerson(ident.FirstNameEN, ident.FullNameEN, splitCSVTokens(ident.PyCSV), ident.Hz, splitCSVTokens(ident.SylCSV), false, true)
	if ident.Surname1EN != "" {
		lineage.ChildSur1EN = statsdb.InflectSurnameBySystemEN(ident.Surname1EN, lineage.ChildDecl, false, false, birthYear)
		lineage.FamilySurEN = lineage.ChildSur1EN
	}
	if ident.Surname1RU != "" {
		lineage.ChildSur1RU = statsdb.InflectSurnameBySystemRU(ident.Surname1RU, lineage.ChildDecl, false, false, birthYear)
		lineage.FamilySurRU = lineage.ChildSur1RU
	}
	if ident.Surname2EN != "" {
		lineage.ChildSur2EN = ident.Surname2EN
	}
	if ident.Surname2RU != "" {
		lineage.ChildSur2RU = ident.Surname2RU
	}
	apt := statsdb.SampleBirthAptitude(kernel.SplitRNG(ws.Seed, "birth_aptitude", 0, ws.Clock.Tick))
	studioInnate, err := applyStudioInnateOverrides(apt.Innate, opts)
	if err != nil {
		return 0, err
	}
	apt.Innate = studioInnate
	revealedCong := apt.RevealedCongenital
	if startAge >= 14 {
		revealedCong = slices.Clone(apt.CongenitalTraits)
	}
	// v2.14.0 D3: Blank-slate infancy (0..4) -> Emergent Age-5 Rothbart CBQ temperament & 6 childhood gifts.
	var playerTraits []string
	var playerTemperament *modern.ChildhoodTemperament
	if startAge >= 5 {
		tempRNG := kernel.SplitRNG(ws.Seed, "birth_temperament", cityID, ws.Clock.Tick)
		temp, emerged := modern.EmergeAge5Temperament(nil, nil, 0.55, tempRNG)
		playerTemperament = &temp
		playerTraits = emerged
	}

	person := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		DefID: "modern:person:player",
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(ident.FullNameEN),
			"ru": kernel.StrParam(ident.FullNameRU),
		}),
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       health,
			"core:stat:stress":       stress,
			"core:stat:education":    math.Round(edu),
			"core:stat:credit_score": 650,
			"core:stat:reputation":   rep,
		},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})

	if startCashLocal > 0 && cc.HouseholdPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, person.ID, cc.Currency, startCashLocal, "launch:family_wealth", true); err != nil {
			return 0, fmt.Errorf("fund starting wealth: %w", err)
		}
	}

	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	initCashUSD := kernel.Amount(0)
	if fx := ws.Ledger.FXRates[cc.Currency]; fx > 0 && startCashLocal > 0 {
		initCashUSD = kernel.Amount(math.Round(float64(startCashLocal) / fx))
	}
	schoolStatus := modern.SchoolStatusNotYet
	primaryEnr, primaryComp, secEnr, secComp := false, false, false, false
	if startAge >= 18 {
		schoolStatus = modern.SchoolStatusCompleted
		primaryEnr, primaryComp, secEnr, secComp = true, true, true, true
	} else if startAge >= 6 {
		schoolStatus = modern.SchoolStatusEnrolled
		primaryEnr = true
		if startAge >= 12 {
			primaryComp = true
			secEnr = true
		}
	}
	var initJobBoard []string
	if startAge >= 18 {
		searchRNG := kernel.SplitRNG(ws.Seed, "job_search_init", person.ID, ws.Clock.Tick)
		initJobBoard = modern.BuildJobSearchBoard(math.Round(edu), nil, apt.CongenitalTraits, 0, searchRNG)
	}
	initPresenceCount := min(max(startAge*12, 1), 12)
	initPresence := make([]string, initPresenceCount)
	for i := range initPresence {
		initPresence[i] = cc.ISO3
	}
	var initStayMonths map[string]int
	if startAge > 0 {
		initStayMonths = map[string]int{cc.ISO3: startAge * 12}
	}
	initLangs := modern.SeedInitialLanguages(cc.ISO3, startAge, apt.Innate.Normalized().Intellect, modern.ChildSchoolPublic)
	initLatent := modern.SampleLatentAptitudes(kernel.SplitRNG(ws.Seed, "latent_aptitude", person.ID, ws.Clock.Tick))
	initGifts := modern.SampleChildhoodGifts(initLatent, kernel.SplitRNG(ws.Seed, "child_gifts", person.ID, ws.Clock.Tick))
	var initDiscoveredGifts []string
	if startAge >= 14 {
		initDiscoveredGifts = slices.Clone(initGifts)
	}
	// v2.15.0 E2/E3: Structural SocialStratum, TraditionalLivelihoodID, and UNICEF/UNHCR birth registration on random births.
	var birthAdminRegion, birthSettlementTier string
	if cEnt := ws.Entities.Get(cityID); cEnt != nil {
		if bci, okBC, _ := kernel.BorrowComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okBC {
			birthAdminRegion = bci.AdminRegion
			birthSettlementTier = bci.SettlementTier
		}
	}
	initStratum := modern.SampleSocialStratum(cc.ISO3, birthAdminRegion, kernel.SplitRNG(ws.Seed, "birth_stratum_v2150", person.ID, ws.Clock.Tick))
	if allowLaunchOverrides(mode) && strings.TrimSpace(opts.SocialStratumOverride) != "" {
		initStratum = strings.TrimSpace(opts.SocialStratumOverride)
	}
	initLivelihood := modern.SampleTraditionalLivelihood(cc.ISO3, birthSettlementTier, initStratum, lineage.ChildHer, kernel.SplitRNG(ws.Seed, "birth_livelihood_v2150", person.ID, ws.Clock.Tick))
	if allowLaunchOverrides(mode) && strings.TrimSpace(opts.TraditionalLivelihoodOverride) != "" {
		initLivelihood = strings.TrimSpace(opts.TraditionalLivelihoodOverride)
	}
	initBirthUnregistered := false
	initStatelessCohort := ""
	initCitISO3s := []string{cc.ISO3}
	if mode == modern.LaunchModeRandomBirth && startAge == 0 {
		citOut := modern.ResolveNewbornCitizenship(
			cc.ISO3, cc.Region, cc.GDPPerCapitaUSD, birthSettlementTier, nil, nil,
			kernel.SplitRNG(ws.Seed, "birth_reg_v2150", person.ID, ws.Clock.Tick),
		)
		initBirthUnregistered = !citOut.BirthRegistered
		initStatelessCohort = citOut.StatelessCohortID
		if len(citOut.CitizenshipISO3s) > 0 {
			initCitISO3s = citOut.CitizenshipISO3s
		} else if initStatelessCohort != "" {
			initCitISO3s = nil
		}
	}
	if allowLaunchOverrides(mode) {
		switch strings.ToLower(strings.TrimSpace(opts.BirthRegisteredOverride)) {
		case "unregistered":
			initBirthUnregistered = true
		case "registered":
			initBirthUnregistered = false
		}
	}
	initBirthTick := ws.Clock.Tick - kernel.Tick(startAge*int(tpy))
	initBirthMonth := ws.Clock.SubUnit(initBirthTick)
	if allowLaunchOverrides(mode) && opts.BirthMonth >= 1 && opts.BirthMonth <= 12 {
		initBirthMonth = opts.BirthMonth
		if startAge > 0 {
			curSub := ws.Clock.SubUnit(initBirthTick)
			initBirthTick += kernel.Tick(opts.BirthMonth - curSub)
		}
	}
	famStructure := modern.FamilyStructTwoParents
	if allowLaunchOverrides(mode) && strings.TrimSpace(opts.FamilyStructure) != "" {
		famStructure = modern.NormalizeFamilyStructure(opts.FamilyStructure)
	}
	initBankingTier := modern.BankingTierFormalBank
	if mode == modern.LaunchModeRandomBirth && startAge == 0 {
		initBankingTier = modern.SeedInitialBankingTier(
			kernel.SplitRNG(ws.Seed, "banking_tier_v2180", person.ID, ws.Clock.Tick),
			cc.AccountOwnershipRate, cc.MobileMoneyRate, birthSettlementTier, initStratum, !initBirthUnregistered,
		)
	}
	if allowLaunchOverrides(mode) {
		if ovBT := modern.NormalizeBankingTier(opts.BankingTierOverride); ovBT != "" {
			initBankingTier = ovBT
		}
	}
	// v2.19.0 I2 & I5: Consolidated Disability/Neurodivergence birth profile + Vaupel (1979) Gamma Frailty Z_i.
	disPreset := modern.DisabilityPresetRandom
	if allowLaunchOverrides(mode) && strings.TrimSpace(opts.DisabilityOverride) != "" {
		disPreset = modern.NormalizeDisabilityPreset(opts.DisabilityOverride)
	}
	initDisability := modern.BuildDisabilityProfileFromPreset(
		disPreset,
		28,
		cc.HealthcareRegime,
		kernel.SplitRNG(ws.Seed, "disability_v2190", person.ID, ws.Clock.Tick),
	)
	initFrailtyZ := modern.SampleGammaFrailty(kernel.SplitRNG(ws.Seed, "frailty_v2190", person.ID, ws.Clock.Tick))
	if err := kernel.SetComponent(person, e.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:               ident.FullNameEN,
		FullNameRU:               ident.FullNameRU,
		GivenNameEN:              ident.FirstNameEN,
		GivenNameRU:              ident.FirstNameRU,
		Surname1EN:               ident.Surname1EN,
		Surname1RU:               ident.Surname1RU,
		Surname2EN:               ident.Surname2EN,
		Surname2RU:               ident.Surname2RU,
		PatronymicEN:             ident.PatronymicEN,
		PatronymicRU:             ident.PatronymicRU,
		HonorificEN:              ident.HonorificEN,
		HonorificRU:              ident.HonorificRU,
		NameOrder:                ident.NameOrder,
		NationalityEN:            ident.NationalityEN,
		NationalityRU:            ident.NationalityRU,
		BiologicalSex:            bioSex,
		GenderIdentity:           genderID,
		RomanticOrientation:      orient,
		TransitionState:          modern.TransitionNone,
		Heritage:                 lineage.ChildHer,
		CulturePoolID:            lineage.ChildPool,
		SocialStratum:            initStratum,
		TraditionalLivelihoodID:  initLivelihood,
		BirthUnregistered:        initBirthUnregistered,
		BankingTier:              initBankingTier,
		Disability:               initDisability,
		FrailtyZ:                 initFrailtyZ,
		StatelessCohortID:        initStatelessCohort,
		ReligionID:               string(lineage.PlayerRel),
		UpbringingReligionID:     string(lineage.PlayerRel),
		Religiosity:              string(lineage.PlayerObs),
		BirthCityID:              cityID,
		BirthTick:                initBirthTick,
		BirthMonth:               initBirthMonth,
		FamilyStructure:          famStructure,
		IsFosterChild:            famStructure == modern.FamilyStructOrphanFoster && startAge < 18,
		AgeYears:                 startAge,
		LastMilestoneAge:         startAge,
		LastBirthdayMilestoneAge: startAge,
		CitizenshipCountryID:     countryID,
		CitizenshipISO3s:         initCitISO3s,
		ResidenceCountryID:       countryID,
		ResidenceCityID:          cityID,
		ResidencyMonths:          startAge * 12,
		TaxResidencyCountryID:    countryID,
		PresenceWindow:           initPresence,
		CountryStayMonths:        initStayMonths,
		LanguageFluencies:        initLangs,
		LifestyleTier:            modern.LifestyleModest,
		BandwidthCap:             modern.PersonalBandwidthCap(apt.Innate, apt.CongenitalTraits),
		Innate:                   apt.Innate,
		LatentAptitudes:          initLatent,
		Temperament:              playerTemperament,
		ChildhoodGifts:           initGifts,
		DiscoveredGifts:          initDiscoveredGifts,
		CongenitalTraits:         apt.CongenitalTraits,
		RevealedCongenital:       revealedCong,
		Mode:                     mode,
		DynastyGeneration:        1,
		DynastyFounderID:         person.ID,
		DynastyFoundedTick:       ws.Clock.Tick,
		DynastySurnameEN:         statsdb.ExtractSurname(ident.FullNameEN),
		DynastySurnameRU:         statsdb.ExtractSurname(ident.FullNameRU),
		StartingWealthTier:       wealthTier,
		FamilyWealthClass:        string(famWealth.Class),
		AutoPilotGuardrails:      opts.AutoPilotGuardrails,
		Autopilot:                defaultScenarioAutopilotState(hasScenario, scDef),
		Traits:                   playerTraits,
		SchoolStatus:             schoolStatus,
		PrimaryEnrolled:          primaryEnr,
		PrimaryCompleted:         primaryComp,
		SecondaryEnrolled:        secEnr,
		SecondaryCompleted:       secComp,
		JobBoardDefIDs:           initJobBoard,
		JournalHistory: []modern.JournalPoint{{
			Tick:        ws.Clock.Tick,
			AgeYears:    startAge,
			Health:      health,
			Stress:      stress,
			Education:   math.Round(edu),
			CashUSD:     initCashUSD,
			NetWorthUSD: modern.EstimateNetWorthUSD(ws, e.Components, person.ID),
		}},
	}); err != nil {
		return 0, err
	}
	if err := kernel.SetComponent(person, e.Components, modern.CompCareer, modern.CareerComponent{}); err != nil {
		return 0, err
	}
	if err := kernel.SetComponent(person, e.Components, modern.CompSocial, modern.SocialProfileComponent{}); err != nil {
		return 0, err
	}

	// Default to calm balanced focus so stress never climbs automatically on Turn 1.
	ws.Focus = kernel.FocusRecover
	ws.ActiveActorID = person.ID
	if ws.Clock.Tick > 0 {
		ws.Chronicle = append(ws.Chronicle, kernel.ChronicleEntry{
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextChronicleSeq(),
			ActorID:  person.ID,
			Category: "life",
			Text: kernel.NewTextRef("modern.chron.born_evolved_world", map[string]kernel.ParamValue{
				"Year":    kernel.IntParam(int64(ws.Clock.Year(ws.Clock.Tick))),
				"City":    kernel.EntityParam(cityID),
				"Country": kernel.EntityParam(countryID),
			}),
		})
	} else if startAge == 0 {
		ws.Chronicle = append(ws.Chronicle, kernel.ChronicleEntry{
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextChronicleSeq(),
			ActorID:  person.ID,
			Category: "life",
			Text: kernel.NewTextRef("modern.chron.born", map[string]kernel.ParamValue{
				"City":    kernel.EntityParam(cityID),
				"Country": kernel.EntityParam(countryID),
			}),
		})
	} else if normQS := modern.NormalizeQuickStartPreset(opts.QuickStartPreset); normQS != "" {
		ws.Chronicle = append(ws.Chronicle, kernel.ChronicleEntry{
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextChronicleSeq(),
			ActorID:  person.ID,
			Category: "life",
			Text: kernel.NewTextRef("modern.chron.quickstart_begin", map[string]kernel.ParamValue{
				"Age":     kernel.IntParam(int64(startAge)),
				"City":    kernel.EntityParam(cityID),
				"Country": kernel.EntityParam(countryID),
				"Preset":  kernel.RefParam(kernel.NewTextRef("ui.quickstart."+normQS, nil)),
			}),
		})
	}
	if err := e.spawnParallelPeersAndContacts(person.ID, cityID, countryID, startAge, nameGuard); err != nil {
		return 0, err
	}
	if err := e.spawnBirthFamily(person.ID, ident, cc, city, cityID, countryID, startAge, famWealth, lineage, opts, famStructure, nameGuard); err != nil {
		return 0, err
	}
	if opts.QuickStartPreset != "" {
		if err := e.applyQuickStartPreset(person, cc, city, opts.QuickStartPreset, overrideCash); err != nil {
			return 0, err
		}
	}
	if hasScenario {
		if err := e.initScenarioRuntime(person, cc, scDef, ws.IronmanMode); err != nil {
			return 0, err
		}
	}
	if pComp, okP, _ := kernel.GetComponent[modern.PersonComponent](person, e.Components, modern.CompPerson); okP {
		dirty := false
		if ws.Clock.Tick > 0 && pComp.WorldOriginYear == 0 {
			pComp.WorldOriginYear = ws.Clock.Year(ws.Clock.Tick)
			dirty = true
		}
		if len(pComp.BucketList) == 0 {
			pComp.BucketList = modern.DefaultBucketListForPerson(pComp, ws.Clock.Tick)
			dirty = true
		}
		if pComp.HousingMode == "" {
			hasLocalParent := false
			for _, edge := range ws.Graph.Outgoing(person.ID, kernel.RelParent) {
				if par := ws.Entities.Get(edge.To); par != nil && par.Alive && edge.Strength >= 45 {
					if ppc, okPar, _ := kernel.GetComponent[modern.PersonComponent](par, e.Components, modern.CompPerson); okPar && ppc.ResidenceCityID == cityID {
						hasLocalParent = true
						break
					}
				}
			}
			if startAge < 18 || (hasLocalParent && startAge < 22) {
				pComp.HousingMode = modern.HousingParents
			} else {
				pComp.HousingMode = modern.HousingRoommates
			}
			pComp.HousingTier = modern.Tier1BR
			dirty = true
		}
		if dirty {
			if err := kernel.SetComponent(person, e.Components, modern.CompPerson, pComp); err != nil {
				return 0, err
			}
		}
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		return 0, err
	}
	return person.ID, nil
}

func (e *Engine) spawnParallelPeersAndContacts(playerID, homeCityID, homeCountryID kernel.EntityID, startAge int, guard *statsdb.NameGuard) error {
	ws := e.State
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	peerRNG := kernel.SplitRNG(ws.Seed, "parallel_peers", playerID, ws.Clock.Tick)
	cityIDs := ws.Entities.ByKind(kernel.KindCity)
	if len(cityIDs) == 0 {
		return nil
	}

	// Spawn 3 cohort peers across distinct global cities with distinct autonomous traits.
	peerTraits := [][]string{
		{"ambitious", "risk_taker"},
		{"frugal", "loyal"},
		{"connected", "ambitious"},
	}
	for i := 0; i < 3; i++ {
		pCityID := cityIDs[(i*3+peerRNG.IntN(len(cityIDs)))%len(cityIDs)]
		pCityEnt := ws.Entities.Get(pCityID)
		pCity, okCi, _ := kernel.GetComponent[modern.CityComponent](pCityEnt, e.Components, modern.CompCity)
		if !okCi {
			continue
		}
		pCtryEnt := ws.Entities.Get(pCity.CountryID)
		pCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](pCtryEnt, e.Components, modern.CompCountry)
		if !okCC {
			continue
		}
		peerEdu := float64(0)
		peerStress := 5.0
		if startAge >= 18 {
			peerEdu = 45 + float64(i*10)
			peerStress = 12.0
		}
		pSex, pGen, pOri := modern.SampleIdentity(peerRNG)
		pCityDefID := ""
		if pCityEnt != nil {
			pCityDefID = pCityEnt.DefID
		}
		pEth := statsdb.SampleNonMixedBirthEthnicity(pCC.ISO3, pCityDefID, "", peerRNG)
		pHer := []modern.HeritageShare(nil)
		if pEth != "" {
			pHer = modern.NormalizeHeritage([]modern.HeritageShare{{EthnicityID: pEth, WeightBPS: 10_000}})
		}
		pRel, pObs := modern.SampleBirthReligion(peerRNG, pCC.ISO3, pCityDefID, pEth)
		peerBirthYear := ws.Clock.Year(ws.Clock.Tick) - startAge
		peerIdent := statsdb.GenerateIdentityV2160(peerRNG, statsdb.NameGenRequest{
			ISO3:       pCC.ISO3,
			HeritageID: pEth,
			ReligionID: string(pRel),
			CityDefID:  pCityDefID,
			Sex:        pSex,
			BirthYear:  peerBirthYear,
			AgeYears:   startAge,
		}, guard)
		if guard != nil {
			guard.RecordPerson(peerIdent.FirstNameEN, peerIdent.FullNameEN, splitCSVTokens(peerIdent.PyCSV), peerIdent.Hz, splitCSVTokens(peerIdent.SylCSV), false, false)
		}
		pPool := peerIdent.Culture
		peer := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			DefID: fmt.Sprintf("modern:peer:%d", i+1),
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(peerIdent.FullNameEN),
				"ru": kernel.StrParam(peerIdent.FullNameRU),
			}),
			BaseStats: map[kernel.StatID]float64{
				"core:stat:health":       92,
				"core:stat:stress":       peerStress,
				"core:stat:education":    peerEdu,
				"core:stat:credit_score": 660,
				"core:stat:reputation":   10,
			},
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		if startAge >= 18 {
			wealth := statsdb.SampleStartingWealth(peerRNG, pCity.MedianFormalWage, pCC.WealthGini)
			if wealth.Amount > 0 && pCC.HouseholdPoolID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, pCC.HouseholdPoolID, peer.ID, pCC.Currency, wealth.Amount, "peer:init_wealth", true)
			}
		}
		peerApt := statsdb.SampleBirthAptitude(kernel.SplitRNG(ws.Seed, "peer_aptitude", peer.ID, ws.Clock.Tick))
		peerRevealed := peerApt.RevealedCongenital
		if startAge >= 14 {
			peerRevealed = slices.Clone(peerApt.CongenitalTraits)
		}
		if err := kernel.SetComponent(peer, e.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN:            peerIdent.FullNameEN,
			FullNameRU:            peerIdent.FullNameRU,
			NationalityEN:         peerIdent.NationalityEN,
			NationalityRU:         peerIdent.NationalityRU,
			BiologicalSex:         pSex,
			GenderIdentity:        pGen,
			RomanticOrientation:   pOri,
			TransitionState:       modern.TransitionNone,
			Heritage:              pHer,
			CulturePoolID:         pPool,
			ReligionID:            string(pRel),
			UpbringingReligionID:  string(pRel),
			Religiosity:           string(pObs),
			BirthCityID:           pCityID,
			BirthTick:             ws.Clock.Tick - kernel.Tick(startAge*int(tpy)),
			AgeYears:              startAge,
			CitizenshipCountryID:  pCity.CountryID,
			ResidenceCountryID:    pCity.CountryID,
			ResidenceCityID:       pCityID,
			ResidencyMonths:       startAge * 12,
			TaxResidencyCountryID: pCity.CountryID,
			LifestyleTier:         modern.LifestyleModest,
			BandwidthCap:          modern.PersonalBandwidthCap(peerApt.Innate, peerApt.CongenitalTraits),
			Innate:                peerApt.Innate,
			LatentAptitudes:       modern.SampleLatentAptitudes(kernel.SplitRNG(ws.Seed, "latent_aptitude", peer.ID, ws.Clock.Tick)),
			CongenitalTraits:      peerApt.CongenitalTraits,
			RevealedCongenital:    peerRevealed,
			IsPeer:                true,
			Traits:                peerTraits[i],
		}); err != nil {
			return err
		}
		ws.Graph.Add(kernel.Relation{
			From: playerID, To: peer.ID, Kind: kernel.RelPeer,
			Symmetric: true, Strength: 55, CreatedAt: ws.Clock.Tick,
		})
	}

	// Gate starter local friend strictly to adult sandbox starts (Age >= 18).
	// Age-0 births begin cleanly with birth family + cohort peers only; friendships form organically in school,
	// and mentors will be recruited organically in v0.13.0 (legacy starter RelMentor removed in v0.10.0).
	if startAge >= 18 {
		homeISO := "USA"
		if hcEnt := ws.Entities.Get(homeCountryID); hcEnt != nil {
			if hcc, ok, _ := kernel.GetComponent[modern.CountryComponent](hcEnt, e.Components, modern.CompCountry); ok {
				homeISO = hcc.ISO3
			}
		}
		var actorPC modern.PersonComponent
		if pEnt := ws.Entities.Get(playerID); pEnt != nil {
			actorPC, _, _ = kernel.GetComponent[modern.PersonComponent](pEnt, e.Components, modern.CompPerson)
		}
		cGen := modern.PreferredTargetGender(peerRNG, actorPC)
		cSex := modern.BioSexMale
		if cGen == modern.GenderWoman {
			cSex = modern.BioSexFemale
		}
		cOri := actorPC.RomanticOrientation
		if cOri == "" || cOri == modern.OrientAro {
			cOri = modern.OrientHetero
		}
		friendAge := startAge + 1
		homeCityDefID := ""
		if hcEnt := ws.Entities.Get(homeCityID); hcEnt != nil {
			homeCityDefID = hcEnt.DefID
		}
		cEth := statsdb.SampleNonMixedBirthEthnicity(homeISO, homeCityDefID, "", peerRNG)
		cHer := []modern.HeritageShare(nil)
		if cEth != "" {
			cHer = modern.NormalizeHeritage([]modern.HeritageShare{{EthnicityID: cEth, WeightBPS: 10_000}})
		}
		cRel, cObs := modern.SampleBirthReligion(peerRNG, homeISO, homeCityDefID, cEth)
		cIdent := statsdb.GenerateIdentityV2160(peerRNG, statsdb.NameGenRequest{
			ISO3:       homeISO,
			HeritageID: cEth,
			ReligionID: string(cRel),
			CityDefID:  homeCityDefID,
			Sex:        cSex,
			BirthYear:  ws.Clock.Year(ws.Clock.Tick) - friendAge,
			AgeYears:   friendAge,
		}, guard)
		if guard != nil {
			guard.RecordPerson(cIdent.FirstNameEN, cIdent.FullNameEN, splitCSVTokens(cIdent.PyCSV), cIdent.Hz, splitCSVTokens(cIdent.SylCSV), false, false)
		}
		cPool := cIdent.Culture
		cApt := statsdb.SampleBirthAptitude(peerRNG)
		c := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			DefID: "modern:contact:1",
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(cIdent.FullNameEN),
				"ru": kernel.StrParam(cIdent.FullNameRU),
			}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 86, "core:stat:stress": 14, "core:stat:education": 60},
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		_ = kernel.SetComponent(c, e.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN:            cIdent.FullNameEN,
			FullNameRU:            cIdent.FullNameRU,
			NationalityEN:         cIdent.NationalityEN,
			NationalityRU:         cIdent.NationalityRU,
			BiologicalSex:         cSex,
			GenderIdentity:        cGen,
			RomanticOrientation:   cOri,
			TransitionState:       modern.TransitionNone,
			Heritage:              cHer,
			CulturePoolID:         cPool,
			ReligionID:            string(cRel),
			UpbringingReligionID:  string(cRel),
			Religiosity:           string(cObs),
			BirthCityID:           homeCityID,
			BirthTick:             ws.Clock.Tick - kernel.Tick(friendAge*int(tpy)),
			AgeYears:              friendAge,
			CitizenshipCountryID:  homeCountryID,
			ResidenceCountryID:    homeCountryID,
			ResidenceCityID:       homeCityID,
			TaxResidencyCountryID: homeCountryID,
			LifestyleTier:         modern.LifestyleModest,
			BandwidthCap:          100,
			Innate:                cApt.Innate,
			LatentAptitudes:       modern.SampleLatentAptitudes(kernel.SplitRNG(ws.Seed, "latent_aptitude", c.ID, ws.Clock.Tick)),
			CongenitalTraits:      cApt.CongenitalTraits,
			Traits:                []string{"loyal", "empathetic"},
		})
		ws.Graph.Add(kernel.Relation{
			From: playerID, To: c.ID, Kind: kernel.RelFriend,
			Symmetric: true,
			Strength:  55,
			Meta:      map[string]float64{modern.MetaLastInteractTick: float64(ws.Clock.Tick)},
			CreatedAt: ws.Clock.Tick,
		})
	}
	return nil
}

func (e *Engine) spawnBirthFamily(
	playerID kernel.EntityID,
	playerIdent statsdb.GeneratedIdentity,
	cc modern.CountryComponent,
	city modern.CityComponent,
	homeCityID, homeCountryID kernel.EntityID,
	startAge int,
	famWealth statsdb.FamilyWealthSample,
	lineage birthLineageInfo,
	opts LaunchOptions,
	famStructure string,
	guard *statsdb.NameGuard,
) error {
	ws := e.State
	homeISO := cc.ISO3
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	famRNG := kernel.SplitRNG(ws.Seed, "birth_family", playerID, ws.Clock.Tick)
	if guard == nil {
		guard = statsdb.NewNameGuard()
		guard.BlockedSubstrings = e.blockedNames
		guard.RecordPerson(playerIdent.FirstNameEN, playerIdent.FullNameEN, splitCSVTokens(playerIdent.PyCSV), playerIdent.Hz, splitCSVTokens(playerIdent.SylCSV), false, true)
	}
	relProf, _ := modern.CountryReligionProfileFor(homeISO)
	gpShiftProb := 0.10
	if relProf.YouthSwitchBps >= 1800 {
		gpShiftProb = 0.35
	}
	homeCityDefID := ""
	if cEnt := ws.Entities.Get(homeCityID); cEnt != nil {
		homeCityDefID = cEnt.DefID
	}

	spawnRelative := func(
		defSuffix, relKind string, tags []string, symmetric bool,
		female *bool, age int, strength float64, traits []string,
		relHer []modern.HeritageShare, relPool string,
		rID modern.ReligionID, rLvl modern.ReligiosityLevel,
		sur1EN, sur1RU, sur2EN, sur2RU string,
		married, isAsc, isSib bool,
		fatherGivenEN, fatherGivenRU string,
		birthOrder int,
	) (kernel.EntityID, error) {
		if age < 0 || age >= 96 {
			return 0, nil
		}
		relBioSex, relGender, relOrient := modern.SampleIdentity(famRNG)
		if female != nil {
			if *female {
				relBioSex = modern.BioSexFemale
				relGender = modern.GenderWoman
			} else {
				relBioSex = modern.BioSexMale
				relGender = modern.GenderMan
			}
		}
		relBirthYear := ws.Clock.Year(ws.Clock.Tick) - age
		relIdent := statsdb.GenerateIdentityV2160(famRNG, statsdb.NameGenRequest{
			ISO3:               homeISO,
			HeritageID:         modern.PrimaryEthnicity(relHer),
			ReligionID:         string(rID),
			CityDefID:          homeCityDefID,
			PoolOverride:       relPool,
			Sex:                relBioSex,
			BirthYear:          relBirthYear,
			Married:            married,
			SurnameEN:          sur1EN,
			SurnameRU:          sur1RU,
			Surname2EN:         sur2EN,
			Surname2RU:         sur2RU,
			FatherGivenEN:      fatherGivenEN,
			FatherGivenRU:      fatherGivenRU,
			BirthOrderInFamily: birthOrder,
			AgeYears:           age,
		}, guard)
		guard.RecordPerson(relIdent.FirstNameEN, relIdent.FullNameEN, splitCSVTokens(relIdent.PyCSV), relIdent.Hz, splitCSVTokens(relIdent.SylCSV), isAsc, isSib)

		health := 92.0 - math.Max(0, float64(age-20))*0.45
		if health < 55 {
			health = 55
		}
		edu := 55.0
		if age < 18 {
			edu = math.Min(45, float64(age)*2.5)
		}
		relEnt := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			DefID: "modern:family:" + defSuffix,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(relIdent.FullNameEN),
				"ru": kernel.StrParam(relIdent.FullNameRU),
			}),
			BaseStats: map[kernel.StatID]float64{
				"core:stat:health":       math.Round(health),
				"core:stat:stress":       14,
				"core:stat:education":    math.Round(edu),
				"core:stat:credit_score": 660,
				"core:stat:reputation":   12,
			},
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		schoolStatus := modern.SchoolStatusCompleted
		if age < 6 {
			schoolStatus = modern.SchoolStatusNotYet
		} else if age < 18 {
			schoolStatus = modern.SchoolStatusEnrolled
		}
		lifestyle := famWealth.LifestyleTier
		if lifestyle == "" {
			lifestyle = modern.LifestyleModest
		}
		if err := kernel.SetComponent(relEnt, e.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN:            relIdent.FullNameEN,
			FullNameRU:            relIdent.FullNameRU,
			GivenNameEN:           relIdent.FirstNameEN,
			GivenNameRU:           relIdent.FirstNameRU,
			Surname1EN:            relIdent.Surname1EN,
			Surname1RU:            relIdent.Surname1RU,
			Surname2EN:            relIdent.Surname2EN,
			Surname2RU:            relIdent.Surname2RU,
			PatronymicEN:          relIdent.PatronymicEN,
			PatronymicRU:          relIdent.PatronymicRU,
			HonorificEN:           relIdent.HonorificEN,
			HonorificRU:           relIdent.HonorificRU,
			NameOrder:             relIdent.NameOrder,
			NationalityEN:         relIdent.NationalityEN,
			NationalityRU:         relIdent.NationalityRU,
			BiologicalSex:         relBioSex,
			GenderIdentity:        relGender,
			RomanticOrientation:   relOrient,
			TransitionState:       modern.TransitionNone,
			Heritage:              relHer,
			CulturePoolID:         relIdent.Culture,
			ReligionID:            string(rID),
			UpbringingReligionID:  string(rID),
			Religiosity:           string(rLvl),
			BirthCityID:           homeCityID,
			BirthTick:             ws.Clock.Tick - kernel.Tick(age*int(tpy)),
			AgeYears:              age,
			Retired:               age >= 65,
			CitizenshipCountryID:  homeCountryID,
			ResidenceCountryID:    homeCountryID,
			ResidenceCityID:       homeCityID,
			ResidencyMonths:       age * 12,
			TaxResidencyCountryID: homeCountryID,
			LifestyleTier:         lifestyle,
			FamilyWealthClass:     string(famWealth.Class),
			BandwidthCap:          100,
			SchoolStatus:          schoolStatus,
			Traits:                traits,
		}); err != nil {
			return 0, err
		}
		ws.Graph.Add(kernel.Relation{
			From:      playerID,
			To:        relEnt.ID,
			Kind:      relKind,
			Symmetric: symmetric,
			Strength:  strength,
			Tags:      tags,
			CreatedAt: ws.Clock.Tick,
		})
		return relEnt.ID, nil
	}

	isFemale := true
	isMale := false
	motherAge := startAge + 24 + famRNG.IntN(11)
	fatherAge := startAge + 26 + famRNG.IntN(13)

	// Fix audited v2.16.0 retain_own bug: when CountrySurnameNorm == "retain_own" or ChildRoute.WifeRetains,
	// mother keeps her own natal surname (lineage.MotherSurEN/RU); in shared_family she inflects FatherSur with Married=true.
	motherSur1EN, motherSur1RU := lineage.FatherSurEN, lineage.FatherSurRU
	motherMarriedSur := true
	if lineage.SurnameNorm == "retain_own" || lineage.ChildRoute.WifeRetains {
		motherSur1EN, motherSur1RU = lineage.MotherSurEN, lineage.MotherSurRU
		motherMarriedSur = false
	}

	var motherID, fatherID kernel.EntityID
	var err error
	spawnMother := famStructure == modern.FamilyStructTwoParents || (famStructure == modern.FamilyStructSingleParent && famRNG.Float64() < 0.80)
	spawnFather := famStructure == modern.FamilyStructTwoParents || (famStructure == modern.FamilyStructSingleParent && !spawnMother)

	if spawnMother {
		motherID, err = spawnRelative("mother", kernel.RelParent, []string{"mother"}, false, &isFemale, motherAge, 85, []string{"empathetic", "loyal"}, lineage.MotherHer, lineage.MotherPool, lineage.MotherRel, lineage.MotherObs, motherSur1EN, motherSur1RU, "", "", motherMarriedSur, true, false, "", "", 1)
		if err != nil {
			return err
		}
	}
	if spawnFather {
		fatherID, err = spawnRelative("father", kernel.RelParent, []string{"father"}, false, &isMale, fatherAge, 82, []string{"diligent", "loyal"}, lineage.FatherHer, lineage.FatherPool, lineage.FatherRel, lineage.FatherObs, lineage.FatherSurEN, lineage.FatherSurRU, "", "", false, true, false, "", "", 1)
		if err != nil {
			return err
		}
	}
	if motherID != 0 && fatherID != 0 {
		ws.Graph.Add(kernel.Relation{
			From:      motherID,
			To:        fatherID,
			Kind:      kernel.RelSpouse,
			Symmetric: true,
			Strength:  80,
			CreatedAt: ws.Clock.Tick,
		})
	}
	if motherID != 0 {
		ws.Graph.Add(kernel.Relation{
			From:      motherID,
			To:        playerID,
			Kind:      kernel.RelChild,
			Strength:  85,
			CreatedAt: ws.Clock.Tick,
		})
	}
	if fatherID != 0 {
		ws.Graph.Add(kernel.Relation{
			From:      fatherID,
			To:        playerID,
			Kind:      kernel.RelChild,
			Strength:  82,
			CreatedAt: ws.Clock.Tick,
		})
	}

	var fatherGivenEN, fatherGivenRU string
	if fatherID != 0 {
		if fEnt := ws.Entities.Get(fatherID); fEnt != nil {
			if fPC, okF, _ := kernel.GetComponent[modern.PersonComponent](fEnt, e.Components, modern.CompPerson); okF {
				fatherGivenEN = fPC.GivenNameEN
				if fatherGivenEN == "" {
					if fields := strings.Fields(fPC.FullNameEN); len(fields) > 0 {
						fatherGivenEN = fields[0]
					}
				}
				fatherGivenRU = fPC.GivenNameRU
				if fatherGivenRU == "" {
					if fields := strings.Fields(fPC.FullNameRU); len(fields) > 0 {
						fatherGivenRU = fields[0]
					}
				}
			}
		}
	}
	if fatherGivenEN != "" && lineage.ChildRoute.PatronymicSystem != "" && strings.TrimSpace(opts.CustomPatronymicEN) == "" && strings.TrimSpace(opts.CustomPatronymicRU) == "" {
		if pEnt := ws.Entities.Get(playerID); pEnt != nil {
			if pPC, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, e.Components, modern.CompPerson); okP {
				patEN, patRU := statsdb.DerivePatronymic(lineage.ChildRoute.PatronymicSystem, fatherGivenEN, fatherGivenRU, pPC.BiologicalSex == modern.BioSexFemale, lineage.BirthYear)
				if patEN != "" || patRU != "" {
					pPC.PatronymicEN = patEN
					pPC.PatronymicRU = patRU
					if lineage.ChildRoute.PatronymicSystem == "icelandic" && patEN != "" && strings.TrimSpace(opts.CustomSurname1EN) == "" {
						pPC.Surname1EN = patEN
						pPC.Surname1RU = patRU
						tok := statsdb.NameTokens{
							GivenEN: pPC.GivenNameEN, GivenRU: pPC.GivenNameRU,
							Surname1EN: patEN, Surname1RU: patRU,
							Order: pPC.NameOrder,
						}
						pPC.FullNameEN = statsdb.FormatDisplayName(tok, "en")
						pPC.FullNameRU = statsdb.FormatDisplayName(tok, "ru")
						pEnt.NameRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
							"en": kernel.StrParam(pPC.FullNameEN),
							"ru": kernel.StrParam(pPC.FullNameRU),
						})
					}
					if err := kernel.SetComponent(pEnt, e.Components, modern.CompPerson, pPC); err != nil {
						return err
					}
				}
			}
		}
	}

	if err := e.fundBirthParents(playerID, motherID, fatherID, motherAge, fatherAge, cc, city, homeCityID, homeCountryID, famWealth, famRNG); err != nil {
		return err
	}

	// v2.16.0 F3: Playable MZ/DZ twins & triplets at natural demographic rates (or Custom Birth Studio toggle).
	multCount, multZyg := resolveMultipleBirthForLaunch(cc.ISO3, cc.Region, motherAge-startAge, opts, famRNG)
	if multCount >= 2 {
		if err := e.spawnProtagonistMultiplesV2160(
			playerID, motherID, fatherID, cc, homeCityID, homeCountryID, startAge,
			famWealth, lineage, multCount, multZyg, fatherGivenEN, fatherGivenRU, guard, famRNG,
		); err != nil {
			return err
		}
	}

	// Siblings: 0..2 siblings around protagonist age (-4..+5y).
	sibCount := famRNG.IntN(3)
	for i := 0; i < sibCount; i++ {
		sibAge := startAge + famRNG.IntN(10) - 4
		if sibAge < 0 {
			sibAge = 0
		}
		sibRel, sibObs := modern.InheritChildReligion(famRNG, lineage.MotherRel, lineage.FatherRel, lineage.MotherObs, lineage.FatherObs)
		sibID, err := spawnRelative(
			fmt.Sprintf("sibling_%d", i+1), kernel.RelSibling, nil, true, nil, sibAge, 75, []string{"loyal"},
			lineage.ChildHer, lineage.ChildPool, sibRel, sibObs,
			lineage.ChildSur1EN, lineage.ChildSur1RU, lineage.ChildSur2EN, lineage.ChildSur2RU,
			false, false, true, fatherGivenEN, fatherGivenRU, i+2,
		)
		if err != nil {
			return err
		}
		if sibID != 0 {
			modern.WireExtendedKinEdges(ws, motherID, fatherID, sibID)
		}
	}

	// Grandparents: 1..3 grandparents (+52..68y) endowed with lightweight retired wealth.
	gpCount := 1 + famRNG.IntN(3)
	var firstGuardianID kernel.EntityID
	if famStructure == modern.FamilyStructOrphanFoster {
		gpCount = 0
	}
	for i := 0; i < gpCount; i++ {
		gpFemale := i%2 == 0
		gpAge := startAge + 52 + famRNG.IntN(17)
		gpHer, gpPool, gpRel, gpObs := lineage.MotherHer, lineage.MotherPool, lineage.MotherRel, lineage.MotherObs
		gpSurEN, gpSurRU := lineage.MotherSurEN, lineage.MotherSurRU
		if i%2 == 1 {
			gpHer, gpPool, gpRel, gpObs = lineage.FatherHer, lineage.FatherPool, lineage.FatherRel, lineage.FatherObs
			gpSurEN, gpSurRU = lineage.FatherSurEN, lineage.FatherSurRU
		}
		if famRNG.Float64() < gpShiftProb {
			gpObs = stepReligiosityUpOne(gpObs, gpRel)
		}
		gpID, err := spawnRelative(
			fmt.Sprintf("grandparent_%d", i+1), kernel.RelGrandparent, nil, false, &gpFemale, gpAge, 72, []string{"frugal", "loyal"},
			gpHer, gpPool, gpRel, gpObs, gpSurEN, gpSurRU, "", "", gpFemale && lineage.SurnameNorm == "shared_family", true, false, "", "", 1,
		)
		if err != nil {
			return err
		}
		if gpID != 0 && firstGuardianID == 0 {
			firstGuardianID = gpID
		}
		if gpID != 0 {
			ws.Graph.Add(kernel.Relation{
				From:      gpID,
				To:        playerID,
				Kind:      kernel.RelGrandchild,
				Strength:  72,
				CreatedAt: ws.Clock.Tick,
			})
			parentSideID := motherID
			if i%2 == 1 {
				parentSideID = fatherID
			}
			if parentSideID != 0 {
				ws.Graph.Add(kernel.Relation{
					From:      parentSideID,
					To:        gpID,
					Kind:      kernel.RelParent,
					Strength:  78,
					CreatedAt: ws.Clock.Tick,
				})
				ws.Graph.Add(kernel.Relation{
					From:      gpID,
					To:        parentSideID,
					Kind:      kernel.RelChild,
					Strength:  78,
					CreatedAt: ws.Clock.Tick,
				})
			}
		}
		if gpID != 0 && cc.HouseholdPoolID != 0 && famWealth.CombinedNW > 0 {
			bps := int64(2500 + famRNG.IntN(4001))
			if gpAmt, gErr := kernel.MulDiv(famWealth.CombinedNW, bps, 40_000); gErr == nil && gpAmt >= 100 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, gpID, cc.Currency, gpAmt, "launch:relative_wealth", true)
			}
		}
	}

	// Aunts/Uncles: 1..2 relatives (+24..40y) endowed with modest independent savings.
	auCount := 1 + famRNG.IntN(2)
	if famStructure == modern.FamilyStructOrphanFoster {
		auCount = 0
	}
	for i := 0; i < auCount; i++ {
		auFemale := i%2 == 0
		auAge := startAge + 24 + famRNG.IntN(17)
		auHer, auPool, auRel, auObs := lineage.MotherHer, lineage.MotherPool, lineage.MotherRel, lineage.MotherObs
		auSurEN, auSurRU := lineage.MotherSurEN, lineage.MotherSurRU
		if i%2 == 1 {
			auHer, auPool, auRel, auObs = lineage.FatherHer, lineage.FatherPool, lineage.FatherRel, lineage.FatherObs
			auSurEN, auSurRU = lineage.FatherSurEN, lineage.FatherSurRU
		}
		auID, err := spawnRelative(
			fmt.Sprintf("aunt_uncle_%d", i+1), kernel.RelAuntUncle, nil, false, &auFemale, auAge, 65, []string{"connected"},
			auHer, auPool, auRel, auObs, auSurEN, auSurRU, "", "", false, false, false, "", "", 1,
		)
		if err != nil {
			return err
		}
		if auID != 0 && firstGuardianID == 0 {
			firstGuardianID = auID
		}
		if auID != 0 {
			ws.Graph.Add(kernel.Relation{
				From:      auID,
				To:        playerID,
				Kind:      kernel.RelNieceNephew,
				Strength:  65,
				CreatedAt: ws.Clock.Tick,
			})
			parentSideID := motherID
			if i%2 == 1 {
				parentSideID = fatherID
			}
			if parentSideID != 0 {
				ws.Graph.Add(kernel.Relation{
					From:      parentSideID,
					To:        auID,
					Kind:      kernel.RelSibling,
					Symmetric: true,
					Strength:  72,
					CreatedAt: ws.Clock.Tick,
				})
			}
		}
		if auID != 0 && cc.HouseholdPoolID != 0 && famWealth.CombinedNW > 0 {
			bps := int64(4000 + famRNG.IntN(5001))
			if auAmt, aErr := kernel.MulDiv(famWealth.CombinedNW, bps, 40_000); aErr == nil && auAmt >= 100 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, auID, cc.Currency, auAmt, "launch:relative_wealth", true)
			}
		}
	}

	if famStructure == modern.FamilyStructOrphanKin && firstGuardianID != 0 {
		ws.Graph.Add(kernel.Relation{
			From:      playerID,
			To:        firstGuardianID,
			Kind:      kernel.RelGuardian,
			Symmetric: true,
			Strength:  84,
			Tags:      []string{"kinship_guardian"},
			CreatedAt: ws.Clock.Tick,
		})
	}
	return nil
}

func (e *Engine) fundBirthParents(
	playerID, motherID, fatherID kernel.EntityID,
	motherAge, fatherAge int,
	cc modern.CountryComponent,
	city modern.CityComponent,
	homeCityID, homeCountryID kernel.EntityID,
	famWealth statsdb.FamilyWealthSample,
	famRNG *kernel.RNG,
) error {
	ws := e.State
	var parentIDs []kernel.EntityID
	var parentAges []int
	if motherID != 0 {
		parentIDs = append(parentIDs, motherID)
		parentAges = append(parentAges, motherAge)
	}
	if fatherID != 0 {
		parentIDs = append(parentIDs, fatherID)
		parentAges = append(parentAges, fatherAge)
	}
	if len(parentIDs) == 0 {
		return nil
	}

	// 1. Transfer parental net worth from HouseholdPool -> parents (45%-55% split when two parents live).
	splitBps := int64(10_000)
	if len(parentIDs) == 2 {
		splitBps = int64(4500 + famRNG.IntN(1001))
	}
	firstShare, _ := kernel.MulDiv(famWealth.CombinedNW, splitBps, 10_000)
	shares := []kernel.Amount{firstShare}
	if len(parentIDs) == 2 {
		shares = append(shares, max(0, famWealth.CombinedNW-firstShare))
	}
	if cc.HouseholdPoolID != 0 {
		for i, pid := range parentIDs {
			if shares[i] > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, pid, cc.Currency, shares[i], "launch:parent_wealth", true); err != nil {
					return err
				}
			}
		}
	}

	// 2. Carve out optional TrustFundAccount into dedicated KindPool escrow strictly via SFC transfers.
	if famWealth.HasTrustFund && famWealth.TrustPrincipal >= 100 {
		totalCash := kernel.Amount(0)
		for _, pid := range parentIDs {
			totalCash += ws.Ledger.Balance(pid, cc.Currency)
		}
		targetTrust := famWealth.TrustPrincipal
		if targetTrust > totalCash {
			targetTrust = totalCash
		}
		if targetTrust >= 100 {
			escrow := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindPool,
				DefID:     fmt.Sprintf("modern:trust:%d:0", playerID),
				NameRef:   kernel.NewTextRef("modern.entity.trust_escrow", nil),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			funded := kernel.Amount(0)
			grantorID := parentIDs[0]
			var bestShare kernel.Amount
			rem := targetTrust
			for i, pid := range parentIDs {
				bal := ws.Ledger.Balance(pid, cc.Currency)
				want := rem
				if i < len(parentIDs)-1 && totalCash > 0 {
					w, _ := kernel.MulDiv(targetTrust, int64(bal), int64(totalCash))
					want = w
				}
				if want > bal {
					want = bal
				}
				if want > 0 && ws.Ledger.Transfer(ws.Clock.Tick, pid, escrow.ID, cc.Currency, want, "trust:endow", false) == nil {
					funded += want
					rem -= want
					if want > bestShare {
						bestShare = want
						grantorID = pid
					}
				}
			}
			if funded > 0 {
				if playerEnt := ws.Entities.Get(playerID); playerEnt != nil {
					if ppc, ok, _ := kernel.GetComponent[modern.PersonComponent](playerEnt, e.Components, modern.CompPerson); ok {
						ppc.TrustFunds = append(ppc.TrustFunds, modern.TrustFundAccount{
							ID:               fmt.Sprintf("trust_%d_0", playerID),
							Kind:             modern.TrustKindFamilyEndowment,
							EscrowEntityID:   escrow.ID,
							GrantorID:        grantorID,
							Currency:         cc.Currency,
							InitialPrincipal: funded,
							UnlockAge:        famWealth.TrustUnlockAge,
							Stipulation:      famWealth.TrustStipulation,
							Status:           modern.TrustStatusLocked,
							CreatedTick:      ws.Clock.Tick,
						})
						_ = kernel.SetComponent(playerEnt, e.Components, modern.CompPerson, ppc)
					}
				}
			}
		}
	}

	// 3. Allocate shared primary home (higher-balance parent), sovereign bonds, and domestic equities.
	if famWealth.HomeShare > 0 && cc.HouseholdPoolID != 0 {
		homeOwner := parentIDs[0]
		if len(parentIDs) == 2 && ws.Ledger.Balance(parentIDs[1], cc.Currency) > ws.Ledger.Balance(parentIDs[0], cc.Currency) {
			homeOwner = parentIDs[1]
		}
		bal := ws.Ledger.Balance(homeOwner, cc.Currency)
		homeCost, _ := kernel.MulDiv(famWealth.CombinedNW, int64(math.Round(famWealth.HomeShare*10_000)), 10_000)
		maxHome := (bal * 80) / 100
		if homeCost > maxHome {
			homeCost = maxHome
		}
		if homeCost >= 10_000 && ws.Ledger.Transfer(ws.Clock.Tick, homeOwner, cc.HouseholdPoolID, cc.Currency, homeCost, "launch:parent_property", false) == nil {
			prop := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindProperty,
				DefID:     "modern:property:primary",
				NameRef:   kernel.NewTextRef("modern.property.primary", nil),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			_ = kernel.SetComponent(prop, e.Components, modern.CompProperty, modern.PropertyComponent{
				CityID:                homeCityID,
				Currency:              cc.Currency,
				PurchasePrice:         homeCost,
				CurrentValue:          homeCost,
				IsPrimary:             true,
				BaselinePropertyIndex: max(city.PropertyIndex, 1.0),
				BaselineCPIIndex:      max(cc.CPIIndex, 1.0),
			})
			ws.Graph.Add(kernel.Relation{From: homeOwner, To: prop.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
		}
	}

	var domesticMarkets []kernel.EntityID
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mEnt := ws.Entities.Get(mid)
		if mEnt == nil || !mEnt.Alive {
			continue
		}
		if mc, ok, _ := kernel.GetComponent[modern.MarketComponent](mEnt, e.Components, modern.CompMarket); ok &&
			!mc.IsCompanyListing && modern.NormalizeMarketAssetClass(mc) != modern.AssetClassCrypto &&
			mc.CountryID == homeCountryID && mc.Price > 0 {
			domesticMarkets = append(domesticMarkets, mid)
		}
	}
	policyRate := 0.03
	bondStab := 80.0
	bondCPI := 0.02
	if cEnt := ws.Entities.Get(homeCountryID); cEnt != nil {
		if r := cEnt.BaseStats[macro.StatPolicyRate]; r > 0 {
			policyRate = r
		}
		if s := cEnt.BaseStats[macro.StatStability]; s > 0 {
			bondStab = s
		}
		bondCPI = cEnt.BaseStats[macro.StatInflation]
	}
	parentBondYield := modern.SovereignBondYield(policyRate, bondStab, bondCPI, 60)

	for _, pid := range parentIDs {
		curBal := ws.Ledger.Balance(pid, cc.Currency)
		if curBal <= 0 {
			continue
		}
		if famWealth.BondShare > 0 && cc.TreasuryID != 0 {
			denom := famWealth.CashShare + famWealth.BondShare + famWealth.EquityShare
			if denom <= 0 {
				denom = 1.0
			}
			bondFrac := famWealth.BondShare / denom
			bondAmt, _ := kernel.MulDiv(curBal, int64(math.Round(bondFrac*10_000)), 10_000)
			if bondAmt >= 10_000 && ws.Ledger.Transfer(ws.Clock.Tick, pid, cc.TreasuryID, cc.Currency, bondAmt, "launch:parent_bond", false) == nil {
				bEnt := ws.Entities.Add(kernel.Entity{
					Kind:      kernel.KindItem,
					DefID:     fmt.Sprintf("modern:bond:%s", cc.ISO3),
					CreatedAt: ws.Clock.Tick,
					Alive:     true,
				})
				_ = kernel.SetComponent(bEnt, e.Components, modern.CompBond, modern.BondHoldingComponent{
					CountryID:    homeCountryID,
					Currency:     cc.Currency,
					Principal:    bondAmt,
					YieldRate:    parentBondYield,
					TenorMonths:  60,
					CouponRate:   parentBondYield,
					IssuedTick:   ws.Clock.Tick,
					MaturityTick: ws.Clock.Tick + 60,
					PurchaseCost: bondAmt,
				})
				ws.Graph.Add(kernel.Relation{From: pid, To: bEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
			}
		}
		curBal = ws.Ledger.Balance(pid, cc.Currency)
		if famWealth.EquityShare > 0 && e.CapPoolID != 0 && len(domesticMarkets) > 0 && curBal > 0 {
			eqFrac := famWealth.EquityShare / math.Max(famWealth.CashShare+famWealth.EquityShare, 0.20)
			eqBudget, _ := kernel.MulDiv(curBal, int64(math.Round(eqFrac*10_000)), 10_000)
			picks := 1
			if len(domesticMarkets) >= 2 && famWealth.EquityShare >= 0.30 {
				picks = 2
			}
			perMkt := eqBudget / kernel.Amount(picks)
			startIdx := famRNG.IntN(len(domesticMarkets))
			for j := 0; j < picks; j++ {
				mid := domesticMarkets[(startIdx+j)%len(domesticMarkets)]
				mEnt := ws.Entities.Get(mid)
				mc, ok, _ := kernel.GetComponent[modern.MarketComponent](mEnt, e.Components, modern.CompMarket)
				if !ok || mc.Price <= 0 {
					continue
				}
				liveBal := ws.Ledger.Balance(pid, cc.Currency)
				budget := perMkt
				if budget > liveBal {
					budget = liveBal
				}
				shares := int64(budget / mc.Price)
				if shares <= 0 {
					continue
				}
				cost := kernel.Amount(shares) * mc.Price
				if ws.Ledger.Transfer(ws.Clock.Tick, pid, e.CapPoolID, cc.Currency, cost, "launch:parent_equity", false) == nil {
					ws.Graph.Add(kernel.Relation{
						From:      pid,
						To:        mid,
						Kind:      kernel.RelOwns,
						CreatedAt: ws.Clock.Tick,
						Meta: map[string]float64{
							"qty":        float64(shares),
							"qty_millis": float64(shares * 1000),
						},
					})
				}
			}
		}
	}

	// 4. Assign real pack CareerComponent + RelEmployedBy to working-age parents.
	e.assignBirthParentCareers(parentIDs, parentAges, cc, city, homeCityID, homeCountryID, famWealth, famRNG)
	return nil
}

func (e *Engine) assignBirthParentCareers(
	parentIDs []kernel.EntityID,
	parentAges []int,
	cc modern.CountryComponent,
	city modern.CityComponent,
	homeCityID, homeCountryID kernel.EntityID,
	famWealth statsdb.FamilyWealthSample,
	famRNG *kernel.RNG,
) {
	if e.Bundle == nil || city.MedianFormalWage <= 0 {
		return
	}
	var pool []string
	var minMult, maxMult float64
	switch famWealth.Class {
	case statsdb.FamilyWealthExtremePoverty:
		pool = []string{"retail_associate", "field_technician"}
		minMult, maxMult = 0.40, 0.65
	case statsdb.FamilyWealthWorkingClass:
		pool = []string{"retail_associate", "field_technician", "clinical_nurse", "bank_teller", "it_support_tech", "paralegal_specialist"}
		minMult, maxMult = 0.68, 1.05
	case statsdb.FamilyWealthMiddleClass:
		pool = []string{"junior_developer", "software_engineer", "financial_associate", "plant_engineer", "marketing_specialist", "senior_clinical_nurse", "property_manager"}
		minMult, maxMult = 1.05, 1.60
	case statsdb.FamilyWealthAffluent:
		pool = []string{"senior_software_engineer", "attending_physician", "legal_associate", "finance_manager", "senior_surgeon", "real_estate_director"}
		minMult, maxMult = 1.60, 2.80
	case statsdb.FamilyWealthUltraWealthy:
		pool = []string{"vp_of_engineering", "vp_finance", "managing_law_partner", "chief_medical_officer", "regional_ops_vp", "lab_director"}
		minMult, maxMult = 2.80, 4.50
	default:
		pool = []string{"junior_developer", "software_engineer", "financial_associate"}
		minMult, maxMult = 1.05, 1.60
	}

	ws := e.State
	firmsBySector := make(map[string]kernel.EntityID, 8)
	var fallbackFirm kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fEnt := ws.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](fEnt, e.Components, modern.CompFirm); ok && fc.CityID == homeCityID && !fc.PlayerOwned {
			if fallbackFirm == 0 {
				fallbackFirm = fid
			}
			if firmsBySector[fc.SectorID] == 0 {
				firmsBySector[fc.SectorID] = fid
			}
		}
	}

	for i, pid := range parentIDs {
		if i < len(parentAges) && parentAges[i] >= 65 {
			continue
		}
		if i == 1 && famWealth.Class == statsdb.FamilyWealthExtremePoverty && famRNG.Float64() < 0.35 {
			continue
		}
		roleID := pool[famRNG.IntN(len(pool))]
		cdef, ok := e.Bundle.Careers[roleID]
		if !ok {
			continue
		}
		employerID := firmsBySector[cdef.SectorID]
		if employerID == 0 {
			employerID = fallbackFirm
		}
		if employerID == 0 {
			employerID = cc.HouseholdPoolID
		}
		mult := minMult + famRNG.Float64()*(maxMult-minMult)
		parentBaseWage := city.MedianFormalWage
		if ws.Clock.Tick > 0 {
			parentBaseWage = modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		}
		sal, err := kernel.MulDiv(parentBaseWage, int64(math.Round(mult*10_000)), 10_000)
		if err != nil || sal < 100 {
			sal = 100
		}
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil {
			continue
		}
		_ = kernel.SetComponent(pEnt, e.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID:        employerID,
			EmployerCityID:    homeCityID,
			EmployerCountryID: homeCountryID,
			CareerDefID:       cdef.ID,
			SectorID:          cdef.SectorID,
			TrackID:           cdef.TrackID,
			Branch:            cdef.Branch,
			GradeKey:          cdef.GradeKey,
			Rung:              cdef.Rung,
			RemoteTier:        cdef.RemoteTier,
			Currency:          cc.Currency,
			MonthlySalary:     sal,
			BaseMonthlySalary: sal,
			BandwidthCost:     cdef.BandwidthCost,
			Performance:       62,
		})
		if employerID != 0 {
			ws.Graph.Add(kernel.Relation{From: pid, To: employerID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})
		}
	}
}

func (e *Engine) pickLaunchLocation(rng *kernel.RNG, mode, birthRegion, iso3Override, cityDefOverride string) (kernel.EntityID, kernel.EntityID, error) {
	ws := e.State
	countryIDs := ws.Entities.ByKind(kernel.KindCountry)
	cityIDs := ws.Entities.ByKind(kernel.KindCity)
	if len(countryIDs) == 0 || len(cityIDs) == 0 {
		return 0, 0, fmt.Errorf("sim: no countries/cities initialized")
	}

	// Custom Sandbox / Scenario explicit city override: fast-path active KindCity, else promote from 1,116 SimLOD cities.
	if allowLaunchOverrides(mode) && strings.TrimSpace(cityDefOverride) != "" {
		wantCity := strings.TrimSpace(cityDefOverride)
		for _, cid := range cityIDs {
			ent := ws.Entities.Get(cid)
			if ent != nil && ent.DefID == wantCity {
				ci, ok, _ := kernel.GetComponent[modern.CityComponent](ent, e.Components, modern.CompCity)
				if ok {
					if err := e.ensureCitySectorFirms(cid); err != nil {
						return 0, 0, err
					}
					return ci.CountryID, cid, nil
				}
			}
		}
		if cEntID, cityEntID, err := e.PromoteCityToActive(wantCity); err == nil {
			return cEntID, cityEntID, nil
		}
	}

	// Full-Earth 186-country SimLOD demographic sampling & Tick-0 promotion path.
	if poolEnt := e.findSimLODPool(); poolEnt != nil {
		if comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD); ok && len(comp.Countries) > 0 && len(comp.Cities) > 0 {
			var chosenCountry *modern.SimLODCountry

			// Custom Sandbox / Scenario country override (any of the 186 SimLOD sovereign countries).
			if allowLaunchOverrides(mode) && strings.TrimSpace(iso3Override) != "" {
				wantISO := strings.ToUpper(strings.TrimSpace(iso3Override))
				for i := range comp.Countries {
					if comp.Countries[i].ISO3 == wantISO {
						chosenCountry = &comp.Countries[i]
						break
					}
				}
			}

			// Random Birth: filter SimLOD countries by BirthRegion (default whole_world = all 186),
			// sort deterministically by ISO3, and sample weighted by UN WPP 2024 AnnualBirths via Vose Alias.
			if chosenCountry == nil {
				regionKey := storage.NormalizeBirthRegion(birthRegion)
				pool := make([]modern.SimLODCountry, 0, len(comp.Countries))
				for _, c := range comp.Countries {
					if storage.MatchesBirthRegion(c.ISO3, c.Region, regionKey) {
						pool = append(pool, c)
					}
				}
				if len(pool) == 0 {
					pool = slices.Clone(comp.Countries)
				}
				slices.SortFunc(pool, func(a, b modern.SimLODCountry) int {
					return strings.Compare(a.ISO3, b.ISO3)
				})
				weights := make([]uint64, len(pool))
				for i, c := range pool {
					w := uint64(1)
					if c.AnnualBirths > 0 {
						w = uint64(c.AnnualBirths)
					}
					weights[i] = w
				}
				tbl, err := statsdb.NewAliasTable(weights)
				if err != nil {
					return 0, 0, fmt.Errorf("build global birth alias table: %w", err)
				}
				picked := pool[tbl.Sample(rng)]
				chosenCountry = &picked
			}

			// Collect eligible authentic cities inside chosenCountry (excluding synthetic directional placeholders).
			eligible := make([]modern.SimLODCity, 0, 6)
			for _, ci := range comp.Cities {
				if ci.CountryISO3 != chosenCountry.ISO3 {
					continue
				}
				if !ci.IsCapital && storage.IsSyntheticCityName(chosenCountry.NameEN, ci.NameEN) {
					continue
				}
				eligible = append(eligible, ci)
			}
			if len(eligible) == 0 {
				for _, ci := range comp.Cities {
					if ci.CountryISO3 == chosenCountry.ISO3 {
						eligible = append(eligible, ci)
					}
				}
			}
			if len(eligible) > 0 {
				slices.SortFunc(eligible, func(a, b modern.SimLODCity) int {
					return strings.Compare(a.ID, b.ID)
				})
				cityWeights := make([]uint64, len(eligible))
				for i, ci := range eligible {
					w := uint64(1)
					if ci.Population > 0 {
						w = uint64(ci.Population)
					}
					cityWeights[i] = w
				}
				chosenCity := eligible[0]
				if len(eligible) > 1 {
					if cityTbl, err := statsdb.NewAliasTable(cityWeights); err == nil {
						chosenCity = eligible[cityTbl.Sample(rng)]
					}
				}
				return e.PromoteCityToActive(chosenCity.ID)
			}
		}
	}

	// Fallback path (bare engines initialized without SimLOD pool).
	var chosenCountry kernel.EntityID
	if mode == modern.LaunchModeCustomBirth && iso3Override != "" {
		for _, cid := range countryIDs {
			ent := ws.Entities.Get(cid)
			cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, e.Components, modern.CompCountry)
			if ok && cc.ISO3 == iso3Override {
				chosenCountry = cid
				break
			}
		}
	}

	if chosenCountry == 0 {
		weights := make([]uint64, 0, len(countryIDs))
		for _, cid := range countryIDs {
			cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cid), e.Components, modern.CompCountry)
			w := uint64(1)
			if ok && cc.AnnualBirths > 0 {
				w = uint64(cc.AnnualBirths)
			}
			weights = append(weights, w)
		}
		tbl, err := statsdb.NewAliasTable(weights)
		if err != nil {
			return 0, 0, fmt.Errorf("build birth alias table: %w", err)
		}
		chosenCountry = countryIDs[tbl.Sample(rng)]
	}

	matchingCities := make([]kernel.EntityID, 0, 2)
	cityWeights := make([]uint64, 0, 2)
	for _, cityID := range cityIDs {
		ci, ok, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), e.Components, modern.CompCity)
		if ok && ci.CountryID == chosenCountry {
			matchingCities = append(matchingCities, cityID)
			w := uint64(1)
			if ci.Population > 0 {
				w = uint64(ci.Population)
			}
			cityWeights = append(cityWeights, w)
		}
	}
	if len(matchingCities) == 0 {
		return chosenCountry, cityIDs[0], nil
	}
	cityTbl, err := statsdb.NewAliasTable(cityWeights)
	if err != nil {
		return chosenCountry, matchingCities[0], nil //nolint:nilerr // fallback to primary city if alias weights degenerate
	}
	return chosenCountry, matchingCities[cityTbl.Sample(rng)], nil
}

// NetWorthUSD computes total net worth across sorted cash balances, securities, properties,
// owned businesses, and offshore custody less arrears.
func (e *Engine) NetWorthUSD(actorID kernel.EntityID) kernel.Amount {
	return modern.EstimateNetWorthUSD(e.State, e.Components, actorID)
}

func assignMNCFirmMetadata(bundle *packs.LoadedBundle, cityDefID, iso3, sectorID string, usedMNCs map[string]bool) (packs.MNCDef, bool) {
	if bundle == nil {
		return packs.MNCDef{}, false
	}
	for _, m := range bundle.MNCsForCity(cityDefID) {
		if m.SectorID == sectorID && !usedMNCs[m.ID] {
			usedMNCs[m.ID] = true
			return m, true
		}
	}
	if cityDefID != "" && !strings.HasPrefix(cityDefID, "modern:city:") {
		for _, m := range bundle.MNCsForISO3(iso3) {
			if m.SectorID == sectorID && !usedMNCs[m.ID] {
				usedMNCs[m.ID] = true
				return m, true
			}
		}
	}
	return packs.MNCDef{}, false
}

type globalBenchmarkSpec struct {
	SectorID             string
	Ticker               string
	AssetClass           string
	Currency             kernel.ResourceID
	BasePrice            kernel.Amount
	Volatility           float64
	DivYield             float64
	Beta                 float64
	RateSensitivity      float64
	InflationPassthrough float64
	DepthUSD             kernel.Amount
}

var globalBenchmarkSpecs = []globalBenchmarkSpec{
	{SectorID: "etf_world", Ticker: "WRLD", AssetClass: modern.AssetClassIndexETF, Currency: kernel.ReserveCurrency, BasePrice: 12_000, Volatility: 0.032, DivYield: 0.018, Beta: 1.00, RateSensitivity: 1.40, InflationPassthrough: 0.60, DepthUSD: 500_000_000_000},
	{SectorID: "etf_us500", Ticker: "US500", AssetClass: modern.AssetClassIndexETF, Currency: kernel.ReserveCurrency, BasePrice: 55_000, Volatility: 0.036, DivYield: 0.014, Beta: 1.05, RateSensitivity: 1.55, InflationPassthrough: 0.60, DepthUSD: 500_000_000_000},
	{SectorID: "etf_eu", Ticker: "EURX", AssetClass: modern.AssetClassIndexETF, Currency: "eur", BasePrice: 10_000, Volatility: 0.035, DivYield: 0.030, Beta: 0.95, RateSensitivity: 1.35, InflationPassthrough: 0.58, DepthUSD: 250_000_000_000},
	{SectorID: "etf_apac", Ticker: "APAC", AssetClass: modern.AssetClassIndexETF, Currency: kernel.ReserveCurrency, BasePrice: 8_000, Volatility: 0.040, DivYield: 0.024, Beta: 1.05, RateSensitivity: 1.45, InflationPassthrough: 0.58, DepthUSD: 200_000_000_000},
	{SectorID: "etf_em", Ticker: "EMKT", AssetClass: modern.AssetClassIndexETF, Currency: kernel.ReserveCurrency, BasePrice: 4_500, Volatility: 0.052, DivYield: 0.028, Beta: 1.20, RateSensitivity: 1.60, InflationPassthrough: 0.55, DepthUSD: 150_000_000_000},
	{SectorID: "gold", Ticker: "XAU", AssetClass: modern.AssetClassGold, Currency: kernel.ReserveCurrency, BasePrice: 265_000, Volatility: 0.034, DivYield: 0, Beta: -0.10, RateSensitivity: 1.40, InflationPassthrough: 0.85, DepthUSD: 300_000_000_000},
	{SectorID: "commodities", Ticker: "CMDT", AssetClass: modern.AssetClassCommodity, Currency: kernel.ReserveCurrency, BasePrice: 9_500, Volatility: 0.048, DivYield: 0, Beta: 0.35, RateSensitivity: 0.50, InflationPassthrough: 0.90, DepthUSD: 200_000_000_000},
	{SectorID: "crypto_majors", Ticker: "CRYP", AssetClass: modern.AssetClassCrypto, Currency: kernel.ReserveCurrency, BasePrice: 65_000, Volatility: 0.135, DivYield: 0, Beta: 1.65, RateSensitivity: 2.20, InflationPassthrough: 0.40, DepthUSD: 150_000_000_000},
}

func ensureGlobalBenchmarkMarketsForBundle(ws *kernel.WorldState, comps *kernel.ComponentRegistry, bundle *packs.LoadedBundle) error {
	if ws == nil || ws.Entities == nil || comps == nil {
		return nil
	}
	// Only populate global benchmarks inside initialized worlds with sovereign countries and sector markets,
	// keeping synthetic kernel-only unit engines byte-identical.
	if len(ws.Entities.ByKind(kernel.KindCountry)) == 0 || len(ws.Entities.ByKind(kernel.KindMarket)) == 0 {
		return nil
	}
	existing := make(map[string]bool)
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		if mEnt := ws.Entities.Get(mid); mEnt != nil && mEnt.DefID != "" {
			existing[mEnt.DefID] = true
		}
	}
	resCur := ws.ReserveCurrency()
	if bundle != nil && bundle.RulesetDef != nil && !bundle.RulesetDef.InheritModern2026 {
		for _, bm := range bundle.RulesetDef.BenchmarkMarkets {
			if bm.DefID == "" || existing[bm.DefID] {
				continue
			}
			px := kernel.Amount(bm.InitialPx)
			if px < 100 {
				px = 100
			}
			var qDiv kernel.Amount
			if bm.DivYield > 0 && !modern.IsNonDividendAssetClass(bm.AssetClass) {
				qDiv = kernel.Amount(math.Round(float64(px) * bm.DivYield / 4.0))
			}
			mEnt := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindMarket,
				DefID:     bm.DefID,
				NameRef:   kernel.NewTextRef(bm.NameKey, nil),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			if err := kernel.SetComponent(mEnt, comps, modern.CompMarket, modern.MarketComponent{
				SectorID:          bm.SectorID,
				CountryID:         0,
				Currency:          resCur,
				Ticker:            bm.Ticker,
				AssetClass:        bm.AssetClass,
				Price:             px,
				PrevPrice:         px,
				QuarterlyDividend: qDiv,
				MarketDepthUSD:    kernel.Amount(bm.Liquidity),
				History:           []kernel.Amount{px},
				Beta:              bm.Beta,
				Volatility:        bm.Vol,
				DividendYieldBase: bm.DivYield,
			}); err != nil {
				return err
			}
		}
		return nil
	}
	for _, sp := range globalBenchmarkSpecs {
		defID := "modern:market:global:" + sp.SectorID
		if existing[defID] {
			continue
		}
		ccy := sp.Currency
		if ccy != kernel.ReserveCurrency && ws.Ledger != nil {
			if _, ok := ws.Ledger.Defs[ccy]; !ok {
				ccy = kernel.ReserveCurrency
			}
		}
		fx := 1.0
		if ws.Ledger != nil && ws.Ledger.FXRates[ccy] > 0 && ccy != kernel.ReserveCurrency {
			fx = ws.Ledger.FXRates[ccy]
		}
		localPrice := kernel.Amount(math.Round(float64(sp.BasePrice) * fx))
		if localPrice < 100 {
			localPrice = 100
		}
		var qDiv kernel.Amount
		if sp.DivYield > 0 && !modern.IsNonDividendAssetClass(sp.AssetClass) {
			qDiv = kernel.Amount(math.Round(float64(localPrice) * sp.DivYield / 4.0))
		}
		mEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindMarket,
			DefID:     defID,
			NameRef:   kernel.NewTextRef("modern.sector."+sp.SectorID, nil),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		if err := kernel.SetComponent(mEnt, comps, modern.CompMarket, modern.MarketComponent{
			SectorID:             sp.SectorID,
			CountryID:            0,
			Currency:             ccy,
			Ticker:               sp.Ticker,
			AssetClass:           sp.AssetClass,
			Price:                localPrice,
			PrevPrice:            localPrice,
			QuarterlyDividend:    qDiv,
			MarketDepthUSD:       sp.DepthUSD,
			History:              []kernel.Amount{localPrice},
			Beta:                 sp.Beta,
			RateSensitivity:      sp.RateSensitivity,
			InflationPassthrough: sp.InflationPassthrough,
			Volatility:           sp.Volatility,
			DividendYieldBase:    sp.DivYield,
		}); err != nil {
			return err
		}
	}
	return nil
}

// defaultScenarioAutopilotState aligns a scenario's initial Autopilot preset with its archetype (PT-53).
func defaultScenarioAutopilotState(hasScenario bool, scDef modern.ScenarioDef) modern.AutopilotState {
	if !hasScenario {
		return modern.AutopilotState{}
	}
	sid := strings.ToLower(strings.TrimSpace(scDef.ID))
	if strings.Contains(sid, "underworld") || strings.Contains(sid, "kingpin") || strings.Contains(sid, "cartel") || strings.Contains(sid, "syndicate") {
		return modern.AutopilotState{Preset: modern.AutopilotPresetUnderworld}
	}
	for _, obj := range scDef.Objectives {
		if strings.Contains(strings.ToLower(obj.Kind), "syndicate") {
			return modern.AutopilotState{Preset: modern.AutopilotPresetUnderworld}
		}
	}
	return modern.AutopilotState{}
}
