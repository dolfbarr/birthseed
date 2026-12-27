package sim

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
	"birthseed/internal/storage"
	"birthseed/internal/systems/macro"
	"birthseed/internal/systems/simlod"
)

// Canonical Launch Screen birth-region filter identifiers (v0.8.1).
const (
	BirthRegionWholeWorld = storage.BirthRegionWholeWorld
	BirthRegionEurope     = storage.BirthRegionEurope
	BirthRegionAsia       = storage.BirthRegionAsia
	BirthRegionAfrica     = storage.BirthRegionAfrica
	BirthRegionAmericas   = storage.BirthRegionAmericas
	BirthRegionMENA       = storage.BirthRegionMENA
	BirthRegionCore6      = storage.BirthRegionCore6
)

// BirthRegionOrder returns the canonical Launch Screen birth-region filter order.
func BirthRegionOrder() []string { return storage.BirthRegionOrder() }

// NormalizeBirthRegion normalizes empty or unknown filter strings to BirthRegionWholeWorld.
func NormalizeBirthRegion(filter string) string { return storage.NormalizeBirthRegion(filter) }

// MatchesBirthRegion classifies any of the 186 nations into a Launch Screen birth-region filter.
func MatchesBirthRegion(iso3, datasetRegion, filter string) bool {
	return storage.MatchesBirthRegion(iso3, datasetRegion, filter)
}

// BirthShareRow captures one country's share of annual births inside a region pool.
type BirthShareRow struct {
	ISO3     string
	SharePct float64
}

// BirthRegionInfo summarizes one Launch Screen birth-region filter pool with UN WPP 2024 top shares.
type BirthRegionInfo struct {
	Key          string
	CountryCount int
	CityCount    int
	TotalBirths  int64
	TopShares    []BirthShareRow
}

// CmdPromoteAndRelocate atomically promotes a SimLOD cohort country/city to full SFC simulation
// (if not already active) and relocates the active protagonist there.
const CmdPromoteAndRelocate = "promote_and_relocate"

// GlobalCityRow projects one of the 1,116 global cities for TUI search, Launch Picker, and promotion preview.
type GlobalCityRow struct {
	CityID            string
	CountryISO3       string
	CountryName       string
	CityName          string
	Region            string
	CurrencyCode      string
	CurrencySymbol    string
	Population        int64
	MedianFormalWage  kernel.Amount
	COLMult           float64
	COLDeltaPct       float64
	GDPGrowth         float64
	Inflation         float64
	IsCapital         bool
	IsSynthetic       bool
	Promoted          bool
	EntityID          kernel.EntityID
	Latitude          float64
	Longitude         float64
	DistanceKm        float64
	DistanceText      string
	MoveCostLocal     kernel.Amount
	MoveCostText      string
	VisaFeeLocal      kernel.Amount
	VisaFeeText       string
	TotalUpfrontLocal kernel.Amount
	TotalUpfrontText  string
	VisaStatus        string
	VisaStatusText    string
	BestVisaKind      string
	HostLangID        string
	HostLangFluency   float64
	HostLangCEFR      string
	CanAffordUpfront  bool
	EligibleNow       bool
}

// SimLODSummary summarizes active vs statistical cohort scale across Earth.
type SimLODSummary struct {
	TotalCountries  int
	ActiveCountries int
	TotalCities     int
	ActiveCities    int
	CohortCountries int
	CohortCities    int
}

func (e *Engine) registerSimLODCommands() {
	e.RegisterCommand(CmdPromoteAndRelocate, &promoteAndRelocateHandler{eng: e})
}

func init() {
	modern.RegisterSimLODStaticProvider(cachedDefaultSimLODStaticMaps)
}

var (
	simLODBaselineOnce      sync.Once
	simLODBaselineCountries []modern.SimLODCountry
	simLODBaselineCities    []modern.SimLODCity
	simLODStaticCountryMap  map[string]modern.SimLODCountry
	simLODStaticCityMap     map[string]modern.SimLODCity
)

func buildSimLODSlices(countries []storage.WorldCountryRecord, cities []storage.WorldCityRecord) ([]modern.SimLODCountry, []modern.SimLODCity) {
	medianWageByISO := make(map[string]kernel.Amount, len(countries))
	for _, ci := range cities {
		if ci.MedianFormalWage <= 0 {
			continue
		}
		if ci.IsCapital || medianWageByISO[ci.CountryISO3] == 0 {
			medianWageByISO[ci.CountryISO3] = kernel.Amount(ci.MedianFormalWage)
		}
	}
	lodCountries := make([]modern.SimLODCountry, 0, len(countries))
	for _, c := range countries {
		hp := modern.HealthProfileForISO(c.ISO3, c.Region, c.GDPPerCapitaUSD, c.LifeExpectancy)
		lodCountries = append(lodCountries, modern.SimLODCountry{
			ISO3:                      c.ISO3,
			NameEN:                    c.NameEN,
			NameRU:                    c.NameRU,
			Region:                    c.Region,
			CurrencyCode:              c.CurrencyCode,
			CurrencySymbol:            c.CurrencySymbol,
			BaseFX:                    c.BaseFX,
			FXRate:                    c.BaseFX,
			Population:                c.Population,
			AnnualBirths:              c.AnnualBirths,
			GDPPerCapitaUSD:           c.GDPPerCapitaUSD,
			PotentialGDP:              c.PotentialGDP,
			TargetInflation:           c.TargetInflation,
			NaturalUnemp:              c.NaturalUnemp,
			NeutralRate:               c.NeutralRate,
			GDPGrowth:                 c.InitGDPGrowth,
			Inflation:                 c.InitInflation,
			PolicyRate:                c.InitPolicyRate,
			Unemployment:              c.InitUnemployment,
			Stability:                 c.InitStability,
			CPIIndex:                  1.0,
			LifeExpectancy:            c.LifeExpectancy,
			IncomeGini:                c.IncomeGini,
			WealthGini:                c.WealthGini,
			WealthParetoAlpha:         c.WealthParetoAlpha,
			IncomeTaxRate:             c.IncomeTaxRate,
			CapGainsTaxRate:           c.CapGainsTaxRate,
			InheritanceTaxRate:        c.InheritanceTaxRate,
			ExitTaxThreshold:          kernel.Amount(c.ExitTaxThresholdUSD),
			PropCGTExemptMonths:       c.PropCGTExemptMonths,
			EqCGTExemptMonths:         c.EqCGTExemptMonths,
			TZOffset:                  c.TZOffset,
			RegimeType:                c.RegimeType,
			PrimaryEnrollRate:         c.PrimaryEnrollRate,
			SecondaryEnrollRate:       c.SecondaryEnrollRate,
			TertiaryEnrollRate:        c.TertiaryEnrollRate,
			UpperSecCompletionRate:    c.UpperSecCompletionRate,
			ChildLabourRate:           c.ChildLabourRate,
			InformalEmpRate:           c.InformalEmpRate,
			LayoffEPLMult:             c.LayoffEPLMult,
			AccountOwnershipRate:      c.AccountOwnershipRate,
			MobileMoneyRate:           modern.CountryFinancialInclusionProfile(c.ISO3, c.Region, c.AccountOwnershipRate).MobileMoneyRate,
			PaymentRailTag:            modern.CountryFinancialInclusionProfile(c.ISO3, c.Region, c.AccountOwnershipRate).PaymentRailTag,
			PovertyHeadcountRate:      c.PovertyHeadcountRate,
			StrikeDaysPer1K:           c.StrikeDaysPer1K,
			HousingOverburdenRate:     c.HousingOverburdenRate,
			InsurancePenetration:      c.InsurancePenetration,
			CrudeMarriageRate:         c.CrudeMarriageRate,
			CrudeDivorceRate:          c.CrudeDivorceRate,
			HomicideRatePer100K:       c.HomicideRatePer100K,
			ViolentVictimizationRate:  c.ViolentVictimizationRate,
			PropertyVictimizationRate: c.PropertyVictimizationRate,
			IllnessRiskMult:           hp.IllnessRiskMult,
			CMNNHazardMult:            c.CMNNHazardMult,
			NCDHazardMult:             c.NCDHazardMult,
			TaxRegime:                 c.TaxRegime,
			MedianWageLocal:           medianWageByISO[c.ISO3],
			HealthcareRegime:          hp.Regime,
			HealthcareOOPShare:        hp.OOPShare,
			PaidSickTier:              hp.PaidSickTier,
			TobaccoPrev:               hp.TobaccoPrev,
			AUDPrev:                   hp.AUDPrev,
			WelfareTier:               modern.WelfareTierForISO(c.ISO3, c.GDPPerCapitaUSD),
		})
		modern.HydrateSimLODPension(&lodCountries[len(lodCountries)-1])
		modern.HydrateSimLODGovernance(&lodCountries[len(lodCountries)-1])
		modern.HydrateSimLODCivic(&lodCountries[len(lodCountries)-1])
	}

	lodCities := make([]modern.SimLODCity, 0, len(cities))
	for _, ci := range cities {
		var bonuses map[string]float64
		if ci.SectorBonusesJSON != "" && ci.SectorBonusesJSON != "{}" {
			_ = json.Unmarshal([]byte(ci.SectorBonusesJSON), &bonuses)
		}
		lodCities = append(lodCities, modern.SimLODCity{
			ID:                     ci.ID,
			CountryISO3:            ci.CountryISO3,
			NameEN:                 ci.NameEN,
			NameRU:                 ci.NameRU,
			Population:             ci.Population,
			Latitude:               ci.Latitude,
			Longitude:              ci.Longitude,
			TZOffset:               ci.TZOffset,
			MedianFormalWage:       kernel.Amount(ci.MedianFormalWage),
			CostOfLivingMult:       ci.CostOfLivingMult,
			PropertyIndex:          ci.PropertyIndex,
			RentIndex:              ci.RentIndex,
			MonthlyDepthUSD:        kernel.Amount(ci.MonthlyDepthUSD),
			IsCapital:              ci.IsCapital,
			SeismicAnnualProb:      ci.SeismicAnnualProb,
			CycloneAnnualProb:      ci.CycloneAnnualProb,
			FloodAnnualProb:        ci.FloodAnnualProb,
			DroughtHeatAnnualProb:  ci.DroughtHeatAnnualProb,
			CoastalTsunamiRisk:     ci.CoastalTsunamiRisk,
			BuildingCodeResilience: ci.BuildingCodeResilience,
			SectorBonuses:          bonuses,
		})
	}
	return lodCountries, lodCities
}

func ensureDefaultSimLODBaseline() {
	simLODBaselineOnce.Do(func() {
		countries, cities, _, _, _, _ := storage.DefaultFullEarthDatasetRef()
		simLODBaselineCountries, simLODBaselineCities = buildSimLODSlices(countries, cities)
		simLODStaticCountryMap = make(map[string]modern.SimLODCountry, len(simLODBaselineCountries))
		for _, c := range simLODBaselineCountries {
			simLODStaticCountryMap[c.ISO3] = c
		}
		simLODStaticCityMap = make(map[string]modern.SimLODCity, len(simLODBaselineCities))
		for _, ci := range simLODBaselineCities {
			simLODStaticCityMap[ci.ID] = ci
		}
	})
}

func cachedDefaultSimLODStaticMaps() (map[string]modern.SimLODCountry, map[string]modern.SimLODCity) {
	ensureDefaultSimLODBaseline()
	return simLODStaticCountryMap, simLODStaticCityMap
}

// InitSimLODDefault initializes the full 180-country / 1,080-city SimLOD statistical cohort pool
// from the curated offline World Bank / UN WPP 2024 / FRED / GeoNames baseline dataset.
func (e *Engine) InitSimLODDefault() error {
	ensureDefaultSimLODBaseline()
	lodCountries := slices.Clone(simLODBaselineCountries)
	lodCities := make([]modern.SimLODCity, len(simLODBaselineCities))
	copy(lodCities, simLODBaselineCities)
	for i := range lodCities {
		if len(lodCities[i].SectorBonuses) > 0 {
			lodCities[i].SectorBonuses = maps.Clone(lodCities[i].SectorBonuses)
		}
	}
	return e.bindSimLODPool(lodCountries, lodCities)
}

// InitSimLODFromStore initializes SimLOD directly from an immutable read-only worlddata.sqlite store.
func (e *Engine) InitSimLODFromStore(ctx context.Context, store *storage.WorldDataStore) error {
	countries, err := store.ListCountries(ctx)
	if err != nil {
		return fmt.Errorf("load worlddata countries: %w", err)
	}
	cities, err := store.ListCities(ctx, 0)
	if err != nil {
		return fmt.Errorf("load worlddata cities: %w", err)
	}
	return e.InitSimLODFromDataset(countries, cities)
}

// InitSimLODFromDataset attaches or replaces the canonical SimLOD pool entity and binds any already-active SFC entities.
func (e *Engine) InitSimLODFromDataset(countries []storage.WorldCountryRecord, cities []storage.WorldCityRecord) error {
	lodCountries, lodCities := buildSimLODSlices(countries, cities)
	return e.bindSimLODPool(lodCountries, lodCities)
}

func (e *Engine) bindSimLODPool(lodCountries []modern.SimLODCountry, lodCities []modern.SimLODCity) error {
	ws := e.State

	activeCountryByISO := make(map[string]kernel.EntityID)
	for _, id := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(id)
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, e.Components, modern.CompCountry); ok {
			activeCountryByISO[cc.ISO3] = id
		}
	}
	activeCityByDef := make(map[string]kernel.EntityID)
	for _, id := range ws.Entities.ByKind(kernel.KindCity) {
		ent := ws.Entities.Get(id)
		if ent != nil && ent.Alive {
			activeCityByDef[ent.DefID] = id
		}
	}

	for i := range lodCountries {
		entID := activeCountryByISO[lodCountries[i].ISO3]
		lodCountries[i].Promoted = entID != 0
		lodCountries[i].EntityID = entID
	}
	for i := range lodCities {
		entID := activeCityByDef[lodCities[i].ID]
		lodCities[i].Promoted = entID != 0
		lodCities[i].EntityID = entID
	}

	poolEnt := e.findSimLODPool()
	if poolEnt == nil {
		poolEnt = ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPool,
			DefID:     simlod.PoolDefID,
			NameRef:   kernel.NewTextRef("modern.pool.simlod", nil),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
	}
	return kernel.SetComponent(poolEnt, e.Components, modern.CompSimLOD, modern.SimLODComponent{
		Countries: lodCountries,
		Cities:    lodCities,
	})
}

func (e *Engine) findSimLODPool() *kernel.Entity {
	for _, id := range e.State.Entities.ByKind(kernel.KindPool) {
		ent := e.State.Entities.Get(id)
		if ent != nil && ent.Alive && ent.DefID == simlod.PoolDefID {
			return ent
		}
	}
	return nil
}

// QuerySimLODSummary returns counts of active SFC vs lightweight statistical cohort countries & cities.
func (e *Engine) QuerySimLODSummary() SimLODSummary {
	poolEnt := e.findSimLODPool()
	if poolEnt == nil {
		return SimLODSummary{}
	}
	comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
	if !ok {
		return SimLODSummary{}
	}
	var sum SimLODSummary
	sum.TotalCountries = len(comp.Countries)
	sum.TotalCities = len(comp.Cities)
	for _, c := range comp.Countries {
		if c.Promoted {
			sum.ActiveCountries++
		} else {
			sum.CohortCountries++
		}
	}
	for _, ci := range comp.Cities {
		if ci.Promoted {
			sum.ActiveCities++
		} else {
			sum.CohortCities++
		}
	}
	return sum
}

// QueryBirthRegions returns deterministic UN WPP 2024 country/city counts and top-4 birth-share previews
// for all 7 Launch Screen birth-region filter options.
func (e *Engine) QueryBirthRegions() []BirthRegionInfo {
	order := storage.BirthRegionOrder()
	out := make([]BirthRegionInfo, 0, len(order))
	poolEnt := e.findSimLODPool()
	if poolEnt == nil {
		for _, k := range order {
			out = append(out, BirthRegionInfo{Key: k})
		}
		return out
	}
	comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
	if !ok {
		for _, k := range order {
			out = append(out, BirthRegionInfo{Key: k})
		}
		return out
	}

	citiesPerISO := make(map[string]int, len(comp.Countries))
	for _, ci := range comp.Cities {
		citiesPerISO[ci.CountryISO3]++
	}

	for _, key := range order {
		var matched []modern.SimLODCountry
		var totalBirths int64
		cityCount := 0
		for _, c := range comp.Countries {
			if !storage.MatchesBirthRegion(c.ISO3, c.Region, key) {
				continue
			}
			matched = append(matched, c)
			totalBirths += c.AnnualBirths
			cityCount += citiesPerISO[c.ISO3]
		}
		slices.SortFunc(matched, func(a, b modern.SimLODCountry) int {
			if n := cmp.Compare(b.AnnualBirths, a.AnnualBirths); n != 0 {
				return n
			}
			return strings.Compare(a.ISO3, b.ISO3)
		})
		topN := min(4, len(matched))
		shares := make([]BirthShareRow, 0, topN)
		for i := 0; i < topN; i++ {
			pct := 0.0
			if totalBirths > 0 {
				pct = 100.0 * float64(matched[i].AnnualBirths) / float64(totalBirths)
			}
			shares = append(shares, BirthShareRow{
				ISO3:     matched[i].ISO3,
				SharePct: pct,
			})
		}
		out = append(out, BirthRegionInfo{
			Key:          key,
			CountryCount: len(matched),
			CityCount:    cityCount,
			TotalBirths:  totalBirths,
			TopShares:    shares,
		})
	}
	return out
}

// SearchGlobalCities searches all 1,116 global SimLOD cities in English or Russian (matching city, country, or ISO3)
// with deterministic ranking (authentic non-synthetic cities & prefix matches prioritized).
func (e *Engine) SearchGlobalCities(lang, query string, limit int) []GlobalCityRow {
	if limit <= 0 {
		limit = 20
	}
	poolEnt := e.findSimLODPool()
	if poolEnt == nil {
		return nil
	}
	comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
	if !ok {
		return nil
	}
	byISO := make(map[string]modern.SimLODCountry, len(comp.Countries))
	for _, c := range comp.Countries {
		byISO[c.ISO3] = c
	}
	q := strings.TrimSpace(strings.ToLower(query))

	type scoredCity struct {
		row       GlobalCityRow
		rankScore int
	}
	scored := make([]scoredCity, 0, 64)
	for _, ci := range comp.Cities {
		c, hasC := byISO[ci.CountryISO3]
		if !hasC {
			continue
		}
		ciEN := strings.ToLower(ci.NameEN)
		ciRU := strings.ToLower(ci.NameRU)
		cEN := strings.ToLower(c.NameEN)
		cRU := strings.ToLower(c.NameRU)
		isoL := strings.ToLower(c.ISO3)
		isSynth := !ci.IsCapital && storage.IsSyntheticCityName(c.NameEN, ci.NameEN)

		score := 0
		if q != "" {
			matched := false
			switch {
			case ciEN == q || ciRU == q || isoL == q:
				score = 500
				matched = true
			case strings.HasPrefix(ciEN, q) || strings.HasPrefix(ciRU, q):
				score = 400
				matched = true
			case cEN == q || cRU == q:
				score = 350
				matched = true
			case strings.HasPrefix(cEN, q) || strings.HasPrefix(cRU, q):
				score = 300
				matched = true
			case strings.Contains(ciEN, q) || strings.Contains(ciRU, q):
				score = 200
				matched = true
			case strings.Contains(cEN, q) || strings.Contains(cRU, q) || strings.Contains(isoL, q):
				score = 100
				matched = true
			}
			if !matched {
				continue
			}
		}
		if !isSynth {
			score += 1000
		}
		if ci.Promoted {
			score += 40
		}
		if ci.IsCapital {
			score += 20
		}

		cityName, countryName := ci.NameEN, c.NameEN
		if lang == "ru" {
			cityName, countryName = ci.NameRU, c.NameRU
		}
		distKm, distText := e.formatDistanceFromActor(lang, ci.ID, ci.Latitude, ci.Longitude, ci.Latitude != 0 || ci.Longitude != 0)
		q := e.EstimateCityMobilityQuote(e.State, e.State.ActiveActorID, mobilityTargetFromSimLOD(e.State, e.Components, ci, c))
		var activeV *modern.VisaRecord
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			if pc, hasP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); hasP {
				activeV = modern.FindActiveVisa(pc.ActiveVisas, c.ISO3, e.State.Clock.Tick)
			}
		}
		scored = append(scored, scoredCity{
			row: GlobalCityRow{
				CityID:            ci.ID,
				CountryISO3:       c.ISO3,
				CountryName:       countryName,
				CityName:          cityName,
				Region:            c.Region,
				CurrencyCode:      c.CurrencyCode,
				CurrencySymbol:    c.CurrencySymbol,
				Population:        ci.Population,
				MedianFormalWage:  ci.MedianFormalWage,
				COLMult:           ci.CostOfLivingMult,
				COLDeltaPct:       q.COLDeltaPct,
				GDPGrowth:         c.GDPGrowth,
				Inflation:         c.Inflation,
				IsCapital:         ci.IsCapital,
				IsSynthetic:       isSynth,
				Promoted:          ci.Promoted,
				EntityID:          ci.EntityID,
				Latitude:          ci.Latitude,
				Longitude:         ci.Longitude,
				DistanceKm:        distKm,
				DistanceText:      distText,
				MoveCostLocal:     q.MoveCostLocal,
				MoveCostText:      e.FormatDisplayMoney(q.MoveCostLocal, q.MoveCostCcy),
				VisaFeeLocal:      q.VisaFeeLocal,
				VisaFeeText:       e.FormatDisplayMoney(q.VisaFeeLocal, q.VisaFeeCcy),
				TotalUpfrontLocal: q.TotalUpfrontLocal,
				TotalUpfrontText:  e.FormatDisplayMoney(q.TotalUpfrontLocal, q.TotalUpfrontCcy),
				VisaStatus:        q.VisaStatus,
				VisaStatusText:    e.formatVisaStatusText(lang, q.VisaStatus, q.BlocName, activeV),
				BestVisaKind:      q.BestVisaKind,
				HostLangID:        q.HostLangID,
				HostLangFluency:   q.HostLangFluency,
				HostLangCEFR:      modern.CEFRBand(q.HostLangFluency),
				CanAffordUpfront:  q.CanAffordUpfront,
				EligibleNow:       q.EligibleNow,
			},
			rankScore: score,
		})
	}
	if q != "" {
		slices.SortFunc(scored, func(a, b scoredCity) int {
			if n := cmp.Compare(b.rankScore, a.rankScore); n != 0 {
				return n
			}
			if n := cmp.Compare(b.row.Population, a.row.Population); n != 0 {
				return n
			}
			return strings.Compare(a.row.CityID, b.row.CityID)
		})
	}
	if len(scored) > limit {
		scored = scored[:limit]
	}
	out := make([]GlobalCityRow, len(scored))
	for i, sc := range scored {
		out[i] = sc.row
	}
	return out
}

// QueryLaunchSandboxCities returns Launch Screen Sandbox city options:
// when query is empty, returns the 8 active core cities in canonical order followed by curated iconic global cities;
// when query is non-empty, performs live bilingual search across all 186 countries / 1,116 cities.
func (e *Engine) QueryLaunchSandboxCities(lang, query string, limit int) []GlobalCityRow {
	if limit <= 0 {
		limit = 40
	}
	if strings.TrimSpace(query) != "" {
		return e.SearchGlobalCities(lang, query, limit)
	}
	poolEnt := e.findSimLODPool()
	if poolEnt == nil {
		return nil
	}
	comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
	if !ok {
		return nil
	}
	byISO := make(map[string]modern.SimLODCountry, len(comp.Countries))
	for _, c := range comp.Countries {
		byISO[c.ISO3] = c
	}
	byCityID := make(map[string]modern.SimLODCity, len(comp.Cities))
	for _, ci := range comp.Cities {
		byCityID[ci.ID] = ci
	}

	makeRow := func(ci modern.SimLODCity, c modern.SimLODCountry) GlobalCityRow {
		cityName, countryName := ci.NameEN, c.NameEN
		if lang == "ru" {
			cityName, countryName = ci.NameRU, c.NameRU
		}
		distKm, distText := e.formatDistanceFromActor(lang, ci.ID, ci.Latitude, ci.Longitude, ci.Latitude != 0 || ci.Longitude != 0)
		return GlobalCityRow{
			CityID:           ci.ID,
			CountryISO3:      c.ISO3,
			CountryName:      countryName,
			CityName:         cityName,
			Region:           c.Region,
			CurrencyCode:     c.CurrencyCode,
			CurrencySymbol:   c.CurrencySymbol,
			Population:       ci.Population,
			MedianFormalWage: ci.MedianFormalWage,
			COLMult:          ci.CostOfLivingMult,
			GDPGrowth:        c.GDPGrowth,
			Inflation:        c.Inflation,
			IsCapital:        ci.IsCapital,
			IsSynthetic:      !ci.IsCapital && storage.IsSyntheticCityName(c.NameEN, ci.NameEN),
			Promoted:         ci.Promoted,
			EntityID:         ci.EntityID,
			Latitude:         ci.Latitude,
			Longitude:        ci.Longitude,
			DistanceKm:       distKm,
			DistanceText:     distText,
		}
	}

	out := make([]GlobalCityRow, 0, min(limit, 32))
	seen := make(map[string]bool, 32)
	// 1. Active cities first (matching QueryWorld order so quick-select defaults stay consistent).
	world := e.QueryWorld(lang)
	for _, wc := range world.Cities {
		if len(out) >= limit {
			break
		}
		if ci, exists := byCityID[wc.DefID]; exists {
			if c, hasC := byISO[ci.CountryISO3]; hasC && !seen[ci.ID] {
				seen[ci.ID] = true
				row := makeRow(ci, c)
				row.MedianFormalWage = wc.MedianWage
				row.COLMult = wc.COLMult
				row.Promoted = true
				row.EntityID = wc.CityID
				out = append(out, row)
			}
		}
	}
	// 2. Curated iconic global cohort cities across all continents for instant one-click browsing.
	curatedIDs := []string{
		"world:city:gbr_london",
		"world:city:fra_paris",
		"world:city:che_zurich",
		"world:city:deu_munich",
		"world:city:usa_san_francisco",
		"world:city:ind_mumbai",
		"world:city:ind_bengaluru",
		"world:city:chn_shanghai",
		"world:city:kor_seoul",
		"world:city:bra_sao_paulo",
		"world:city:rus_moscow",
		"world:city:are_dubai",
		"world:city:egy_cairo",
		"world:city:aus_sydney",
		"world:city:can_toronto",
		"world:city:mex_mexico_city",
		"world:city:pak_karachi",
		"world:city:bgd_dhaka",
		"world:city:cod_kinshasa",
		"world:city:srb_belgrade",
	}
	for _, cid := range curatedIDs {
		if len(out) >= limit {
			break
		}
		if seen[cid] {
			continue
		}
		if ci, exists := byCityID[cid]; exists {
			if c, hasC := byISO[ci.CountryISO3]; hasC {
				seen[cid] = true
				out = append(out, makeRow(ci, c))
			}
		}
	}
	return out
}

// PromoteCountryToActive atomically upgrades a SimLOD cohort country and its cities into full Stock-Flow Consistent
// entities (Country, Central Bank, Treasury, HouseholdPool, Currency, 6 Sector Equities, 6 AI Firms) with exact conservation.
func (e *Engine) PromoteCountryToActive(iso3 string) (kernel.EntityID, error) {
	iso3 = strings.ToUpper(strings.TrimSpace(iso3))
	poolEnt := e.findSimLODPool()
	if poolEnt == nil {
		return 0, fmt.Errorf("simlod pool not initialized")
	}
	comp, ok, err := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
	if err != nil || !ok {
		return 0, fmt.Errorf("missing simlod component")
	}

	cIdx := -1
	for i := range comp.Countries {
		if comp.Countries[i].ISO3 == iso3 {
			cIdx = i
			break
		}
	}
	if cIdx < 0 {
		return 0, fmt.Errorf("simlod country %q not found", iso3)
	}
	lc := &comp.Countries[cIdx]
	if lc.Promoted && lc.EntityID != 0 {
		return lc.EntityID, nil
	}

	ws := e.State
	resID := kernel.ResourceID(strings.ToLower(lc.CurrencyCode))
	fx := lc.FXRate
	if fx <= 0 {
		fx = math.Max(lc.BaseFX, 0.1)
	}
	if _, exists := ws.Ledger.Defs[resID]; !exists {
		ws.Ledger.Defs[resID] = kernel.ResourceDef{
			ID:     resID,
			Name:   lc.CurrencyCode,
			Symbol: lc.CurrencySymbol,
			Kind:   "currency",
			BaseFX: fx,
		}
		ws.Ledger.FXRates[resID] = fx
		ws.Ledger.FXFlows[resID] = &kernel.FXFlowState{}
	}

	cEnt := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCountry,
		DefID: "modern:country:" + strings.ToLower(lc.ISO3),
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(lc.NameEN),
			"ru": kernel.StrParam(lc.NameRU),
		}),
		BaseStats: map[kernel.StatID]float64{
			macro.StatGDPGrowth:    lc.GDPGrowth,
			macro.StatInflation:    lc.Inflation,
			macro.StatPolicyRate:   lc.PolicyRate,
			macro.StatUnemployment: lc.Unemployment,
			macro.StatStability:    lc.Stability,
		},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	cbEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindBank, DefID: "modern:bank:" + lc.ISO3,
		NameRef:   kernel.NewTextRef("modern.pool.central_bank", map[string]kernel.ParamValue{"Country": kernel.EntityParam(cEnt.ID)}),
		CreatedAt: ws.Clock.Tick, Alive: true,
	})
	trEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindTreasury, DefID: "modern:treasury:" + lc.ISO3,
		NameRef:   kernel.NewTextRef("modern.pool.treasury", map[string]kernel.ParamValue{"Country": kernel.EntityParam(cEnt.ID)}),
		CreatedAt: ws.Clock.Tick, Alive: true,
	})
	hhEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPool, DefID: "modern:household:" + lc.ISO3,
		NameRef:   kernel.NewTextRef("modern.pool.household", map[string]kernel.ParamValue{"Country": kernel.EntityParam(cEnt.ID)}),
		CreatedAt: ws.Clock.Tick, Alive: true,
	})

	var idLawPtr *modern.CountryIdentityFamilyLaw
	if idLaw, okLaw := modern.IdentityFamilyLawFor(lc.ISO3); okLaw {
		idLawCopy := idLaw
		idLawPtr = &idLawCopy
	}
	langProf := modern.CountryLanguageProfileForISO(lc.ISO3)
	mobProf := modern.CountryMobilityProfileForISO(lc.ISO3, lc.GDPPerCapitaUSD)
	targetInf := lc.TargetInflation
	if targetInf <= 0 {
		targetInf = clampFloat(lc.Inflation*0.6+0.02*0.4, 0.02, 0.08)
	}
	natUnemp := lc.NaturalUnemp
	if natUnemp <= 0 {
		natUnemp = clampFloat(lc.Unemployment, 0.03, 0.14)
	}
	neutralRate := lc.NeutralRate
	if neutralRate <= 0 {
		neutralRate = clampFloat(targetInf+0.025, 0.02, 0.12)
	}
	exitThresh := lc.ExitTaxThreshold
	paretoAlpha := lc.WealthParetoAlpha
	if paretoAlpha <= 0 {
		paretoAlpha = statsdb.DeriveWealthParetoAlpha(lc.ISO3, lc.WealthGini)
	}
	promCC := modern.CountryComponent{
		ISO3:                      lc.ISO3,
		Currency:                  resID,
		PotentialGDP:              lc.PotentialGDP,
		TargetInflation:           targetInf,
		NaturalUnemp:              natUnemp,
		NeutralRate:               neutralRate,
		PrevPolicyRate:            lc.PolicyRate,
		CPIIndex:                  math.Max(lc.CPIIndex, 1.0),
		IncomeTaxRate:             lc.IncomeTaxRate,
		CapGainsTaxRate:           lc.CapGainsTaxRate,
		InheritanceTaxRate:        lc.InheritanceTaxRate,
		ExitTaxThreshold:          exitThresh,
		PropCGTExemptMonths:       lc.PropCGTExemptMonths,
		EqCGTExemptMonths:         lc.EqCGTExemptMonths,
		LifeExpectancy:            lc.LifeExpectancy,
		IncomeGini:                lc.IncomeGini,
		WealthGini:                lc.WealthGini,
		AnnualBirths:              lc.AnnualBirths,
		TZOffset:                  lc.TZOffset,
		RegimeType:                lc.RegimeType,
		CivicTrack:                lc.CivicTrack,
		SemiConstMonarchy:         lc.SemiConstMonarchy,
		ElectionCycleTicks:        lc.ElectionCycleTicks,
		ExecTermLimit:             lc.ExecTermLimit,
		CentralBankID:             cbEnt.ID,
		TreasuryID:                trEnt.ID,
		HouseholdPoolID:           hhEnt.ID,
		PrimaryEnrollRate:         lc.PrimaryEnrollRate,
		SecondaryEnrollRate:       lc.SecondaryEnrollRate,
		TertiaryEnrollRate:        lc.TertiaryEnrollRate,
		UpperSecCompletionRate:    lc.UpperSecCompletionRate,
		ChildLabourRate:           lc.ChildLabourRate,
		InformalEmpRate:           lc.InformalEmpRate,
		LayoffEPLMult:             lc.LayoffEPLMult,
		AccountOwnershipRate:      lc.AccountOwnershipRate,
		MobileMoneyRate:           lc.MobileMoneyRate,
		PaymentRailTag:            lc.PaymentRailTag,
		PovertyHeadcountRate:      lc.PovertyHeadcountRate,
		StrikeDaysPer1K:           lc.StrikeDaysPer1K,
		HousingOverburdenRate:     lc.HousingOverburdenRate,
		InsurancePenetration:      lc.InsurancePenetration,
		CrudeMarriageRate:         lc.CrudeMarriageRate,
		CrudeDivorceRate:          lc.CrudeDivorceRate,
		LaborMarketTightness:      1.0,
		HomicideRatePer100K:       lc.HomicideRatePer100K,
		ViolentVictimizationRate:  lc.ViolentVictimizationRate,
		PropertyVictimizationRate: lc.PropertyVictimizationRate,
		GDPPerCapitaUSD:           lc.GDPPerCapitaUSD,
		WealthParetoAlpha:         paretoAlpha,
		Region:                    lc.Region,
		IllnessRiskMult:           lc.IllnessRiskMult,
		CMNNHazardMult:            lc.CMNNHazardMult,
		NCDHazardMult:             lc.NCDHazardMult,
		TaxRegime:                 lc.TaxRegime,
		MedianWageLocal:           lc.MedianWageLocal,
		HealthcareRegime:          lc.HealthcareRegime,
		HealthcareOOPShare:        lc.HealthcareOOPShare,
		PaidSickTier:              lc.PaidSickTier,
		TobaccoPrev:               lc.TobaccoPrev,
		AUDPrev:                   lc.AUDPrev,
		WelfareTier: func() string {
			if modern.IsValidWelfareTier(lc.WelfareTier) {
				return lc.WelfareTier
			}
			return modern.WelfareTierForISO(lc.ISO3, lc.GDPPerCapitaUSD)
		}(),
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
		CorruptionIndex:           lc.CorruptionIndex,
		RuleOfLaw:                 lc.RuleOfLaw,
		EnforcementClearanceMult:  lc.EnforcementClearanceMult,
		SentencingTier:            lc.SentencingTier,
	}
	modern.HydrateCountryPension(&promCC)
	modern.HydrateCountryGovernance(&promCC)
	modern.HydrateCountryCivic(&promCC)
	if promCC.DebtToGDP <= 0 {
		d, fxS, _ := modern.DefaultSovereignFiscalForISO(promCC.ISO3)
		promCC.DebtToGDP = d
		promCC.ForeignDebtShare = fxS
	}
	if promCC.SovereignRating == "" {
		y := modern.SovereignBondYieldV140(lc.PolicyRate, lc.Stability, lc.Inflation, 60, promCC.DebtToGDP, promCC.ForeignDebtShare, 0, modern.IsReserveCurrencyISO(promCC.ISO3), promCC.ISO3)
		promCC.SovereignRating = modern.SovereignRatingFromSpread(y-lc.PolicyRate, false)
	}
	if err := kernel.SetComponent(cEnt, e.Components, modern.CompCountry, promCC); err != nil {
		return 0, err
	}

	// Seed SFC domestic currency liquidity cleanly via conservation-tracked Mint (clamped against int64 overflow on extreme FX).
	const maxSeedLiquidity kernel.Amount = 1_000_000_000_000_000
	hhSeedFloat := math.Round(100_000_000_000 * fx)
	var hhSeed kernel.Amount
	switch {
	case hhSeedFloat <= 0 || math.IsNaN(hhSeedFloat) || math.IsInf(hhSeedFloat, 0):
		hhSeed = 100_000_000_000
	case hhSeedFloat > float64(maxSeedLiquidity):
		hhSeed = maxSeedLiquidity
	default:
		hhSeed = kernel.Amount(hhSeedFloat)
	}
	if err := ws.Ledger.Mint(ws.Clock.Tick, hhEnt.ID, resID, hhSeed, "simlod:hh_supply"); err != nil {
		return 0, err
	}
	if e.CapPoolID != 0 {
		if err := ws.Ledger.Mint(ws.Clock.Tick, e.CapPoolID, resID, hhSeed/2, "simlod:cap_pool"); err != nil {
			return 0, err
		}
	}
	if err := ws.Ledger.Mint(ws.Clock.Tick, trEnt.ID, resID, hhSeed/4, "simlod:treasury"); err != nil {
		return 0, err
	}

	// Promote all cohort cities belonging to this country.
	var promotedCityIDs []kernel.EntityID
	for i := range comp.Cities {
		ci := &comp.Cities[i]
		if ci.CountryISO3 != lc.ISO3 {
			continue
		}
		if ci.Promoted && ci.EntityID != 0 {
			promotedCityIDs = append(promotedCityIDs, ci.EntityID)
			continue
		}
		cityEnt := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindCity,
			DefID: ci.ID,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(ci.NameEN),
				"ru": kernel.StrParam(ci.NameRU),
			}),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		subProf := modern.ResolveSubnationalCityProfile(ci.ID, lc.ISO3, ci.Population)
		envProf := modern.ResolveCityEnvironmentalProfile(lc.ISO3, lc.Region, subProf.SettlementTier, ci.DroughtHeatAnnualProb, lc.GDPPerCapitaUSD)
		if err := kernel.SetComponent(cityEnt, e.Components, modern.CompCity, modern.CityComponent{
			CountryID:               cEnt.ID,
			Population:              ci.Population,
			CostOfLivingMult:        ci.CostOfLivingMult,
			MedianFormalWage:        ci.MedianFormalWage,
			PropertyIndex:           ci.PropertyIndex,
			RentIndex:               ci.RentIndex,
			MonthlyDepthUSD:         ci.MonthlyDepthUSD,
			SectorBonuses:           ci.SectorBonuses,
			SeismicAnnualProb:       ci.SeismicAnnualProb,
			CycloneAnnualProb:       ci.CycloneAnnualProb,
			FloodAnnualProb:         ci.FloodAnnualProb,
			DroughtHeatAnnualProb:   ci.DroughtHeatAnnualProb,
			CoastalTsunamiRisk:      ci.CoastalTsunamiRisk,
			BuildingCodeResilience:  ci.BuildingCodeResilience,
			Latitude:                ci.Latitude,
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
			return 0, err
		}
		ws.Graph.Add(kernel.Relation{From: cityEnt.ID, To: cEnt.ID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
		ci.Promoted = true
		ci.EntityID = cityEnt.ID
		promotedCityIDs = append(promotedCityIDs, cityEnt.ID)
	}

	// Spawn all sector equity markets (incl. healthcare & legal).
	sectors := e.Bundle.SectorList()
	for _, sec := range sectors {
		localPrice := kernel.Amount(math.Round(float64(sec.BasePriceUSD) * fx))
		if localPrice < 100 {
			localPrice = 100
		}
		qDiv := kernel.Amount(math.Round(float64(localPrice) * sec.DividendYield / 4.0))
		mEnt := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindMarket,
			DefID: fmt.Sprintf("modern:market:%s:%s", lc.ISO3, sec.ID),
			NameRef: kernel.NewTextRef("modern.market.name", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(cEnt.ID),
				"Sector":  kernel.RefParam(kernel.NewTextRef(sec.NameKey, nil)),
			}),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		defVol, defDiv := modern.DefaultSectorVolAndDiv(sec.ID)
		if sec.Volatility > 0 {
			defVol = sec.Volatility
		}
		if sec.DividendYield > 0 {
			defDiv = sec.DividendYield
		}
		if err := kernel.SetComponent(mEnt, e.Components, modern.CompMarket, modern.MarketComponent{
			SectorID:             sec.ID,
			CountryID:            cEnt.ID,
			Currency:             resID,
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
			return 0, err
		}
	}

	if err := seedCountryExpandedMarkets(ws, e.Components, e.Bundle, cEnt.ID, lc.ISO3, resID, fx); err != nil {
		return 0, err
	}

	// Guarantee every promoted city (capital AND non-capital) has hiring firms across all 8 sectors at Tick 0.
	for _, cityEntID := range promotedCityIDs {
		if err := e.ensureCitySectorFirms(cityEntID); err != nil {
			return 0, err
		}
	}

	lc.Promoted = true
	lc.EntityID = cEnt.ID
	if err := kernel.SetComponent(poolEnt, e.Components, modern.CompSimLOD, comp); err != nil {
		return 0, err
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		return 0, fmt.Errorf("simlod promotion conservation check: %w", err)
	}
	return cEnt.ID, nil
}

// PromoteCityToActive atomically ensures the target SimLOD city (and its parent country if still a cohort)
// is promoted to an active SFC KindCity entity with hiring firms across all 8 sectors and exact ledger conservation.
// Handles both cohort countries and the 28 unpromoted non-core cities inside the 6 core active nations.
func (e *Engine) PromoteCityToActive(cityDefID string) (kernel.EntityID, kernel.EntityID, error) {
	cityDefID = strings.TrimSpace(cityDefID)
	if cityDefID == "" {
		return 0, 0, fmt.Errorf("simlod city id must not be empty")
	}
	poolEnt := e.findSimLODPool()
	if poolEnt == nil {
		return 0, 0, fmt.Errorf("simlod pool not initialized")
	}
	comp, ok, err := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
	if err != nil || !ok {
		return 0, 0, fmt.Errorf("missing simlod component")
	}

	cityIdx := -1
	for i := range comp.Cities {
		if comp.Cities[i].ID == cityDefID {
			cityIdx = i
			break
		}
	}
	if cityIdx < 0 {
		return 0, 0, fmt.Errorf("simlod city %q not found", cityDefID)
	}
	iso3 := comp.Cities[cityIdx].CountryISO3

	countryIdx := -1
	for i := range comp.Countries {
		if comp.Countries[i].ISO3 == iso3 {
			countryIdx = i
			break
		}
	}
	if countryIdx < 0 {
		return 0, 0, fmt.Errorf("simlod country %q not found for city %q", iso3, cityDefID)
	}

	// 1. Promote parent country first if still a statistical cohort (which promotes all its cities + sector firms).
	if !comp.Countries[countryIdx].Promoted || comp.Countries[countryIdx].EntityID == 0 {
		countryEntID, err := e.PromoteCountryToActive(iso3)
		if err != nil {
			return 0, 0, err
		}
		comp, ok, err = kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
		if err != nil || !ok {
			return 0, 0, fmt.Errorf("reload simlod component after country promotion")
		}
		for i := range comp.Cities {
			if comp.Cities[i].ID == cityDefID && comp.Cities[i].EntityID != 0 {
				if err := e.ensureCitySectorFirms(comp.Cities[i].EntityID); err != nil {
					return 0, 0, err
				}
				return countryEntID, comp.Cities[i].EntityID, nil
			}
		}
		return 0, 0, fmt.Errorf("promoted city %q missing entity id", cityDefID)
	}

	countryEntID := comp.Countries[countryIdx].EntityID
	ci := &comp.Cities[cityIdx]

	// 2. If already promoted, guarantee all 8 sector firms exist and return immediately.
	if ci.Promoted && ci.EntityID != 0 {
		if err := e.ensureCitySectorFirms(ci.EntityID); err != nil {
			return 0, 0, err
		}
		return countryEntID, ci.EntityID, nil
	}

	// 3. Country is already active (e.g., 6 core nations), promote this individual city + spawn its 8 sector firms.
	ws := e.State
	cityEnt := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindCity,
		DefID: ci.ID,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(ci.NameEN),
			"ru": kernel.StrParam(ci.NameRU),
		}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	lcCity := comp.Countries[countryIdx]
	subProf := modern.ResolveSubnationalCityProfile(ci.ID, lcCity.ISO3, ci.Population)
	envProf := modern.ResolveCityEnvironmentalProfile(lcCity.ISO3, lcCity.Region, subProf.SettlementTier, ci.DroughtHeatAnnualProb, lcCity.GDPPerCapitaUSD)
	if err := kernel.SetComponent(cityEnt, e.Components, modern.CompCity, modern.CityComponent{
		CountryID:               countryEntID,
		Population:              ci.Population,
		CostOfLivingMult:        ci.CostOfLivingMult,
		MedianFormalWage:        ci.MedianFormalWage,
		PropertyIndex:           ci.PropertyIndex,
		RentIndex:               ci.RentIndex,
		MonthlyDepthUSD:         ci.MonthlyDepthUSD,
		SectorBonuses:           ci.SectorBonuses,
		SeismicAnnualProb:       ci.SeismicAnnualProb,
		CycloneAnnualProb:       ci.CycloneAnnualProb,
		FloodAnnualProb:         ci.FloodAnnualProb,
		DroughtHeatAnnualProb:   ci.DroughtHeatAnnualProb,
		CoastalTsunamiRisk:      ci.CoastalTsunamiRisk,
		BuildingCodeResilience:  ci.BuildingCodeResilience,
		Latitude:                ci.Latitude,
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
		return 0, 0, err
	}
	ws.Graph.Add(kernel.Relation{From: cityEnt.ID, To: countryEntID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
	ci.Promoted = true
	ci.EntityID = cityEnt.ID
	if err := kernel.SetComponent(poolEnt, e.Components, modern.CompSimLOD, comp); err != nil {
		return 0, 0, err
	}
	if err := e.ensureCitySectorFirms(cityEnt.ID); err != nil {
		return 0, 0, err
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		return 0, 0, fmt.Errorf("simlod city promotion conservation check: %w", err)
	}
	return countryEntID, cityEnt.ID, nil
}

// ensureCitySectorFirms guarantees cityID has at least one alive hiring firm in every pack sector
// (including healthcare and legal) with conservation-exact capital seeding.
func (e *Engine) ensureCitySectorFirms(cityID kernel.EntityID) error {
	ws := e.State
	cityEnt := ws.Entities.Get(cityID)
	if cityEnt == nil || !cityEnt.Alive {
		return fmt.Errorf("city entity %d not alive", cityID)
	}
	cityComp, ok, err := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity)
	if err != nil || !ok {
		return fmt.Errorf("missing city component on %d", cityID)
	}
	countryEnt := ws.Entities.Get(cityComp.CountryID)
	if countryEnt == nil {
		return fmt.Errorf("missing parent country %d for city %d", cityComp.CountryID, cityID)
	}
	cc, ok, err := kernel.GetComponent[modern.CountryComponent](countryEnt, e.Components, modern.CompCountry)
	if err != nil || !ok {
		return fmt.Errorf("missing country component on %d", cityComp.CountryID)
	}

	existing := make(map[string]bool, 8)
	usedCityMNCs := make(map[string]bool, 8)
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fEnt := ws.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, e.Components, modern.CompFirm)
		if hasF && fc.CityID == cityID {
			existing[fc.SectorID] = true
			if fc.MNCGroupID != "" {
				usedCityMNCs[fc.MNCGroupID] = true
			}
		}
	}

	const maxFirmSeed kernel.Amount = 100_000_000_000_000
	sectors := e.Bundle.SectorList()
	for idx, sec := range sectors {
		if existing[sec.ID] {
			continue
		}
		nameRef := kernel.NewTextRef("modern.firm.name", map[string]kernel.ParamValue{
			"Sector": kernel.RefParam(kernel.NewTextRef(sec.NameKey, nil)),
			"Num":    kernel.IntParam(int64(100 + idx)),
			"City":   kernel.EntityParam(cityID),
		})
		sponsorTier := modern.IsSponsorshipEligibleFirm(sec.ID, 12, false)
		var mncGroupID string
		var mncFootprint []string
		if mnc, okMNC := assignMNCFirmMetadata(e.Bundle, cityEnt.DefID, cc.ISO3, sec.ID, usedCityMNCs); okMNC {
			nameRef = kernel.NewTextRef(mnc.NameKey, nil)
			mncGroupID = mnc.ID
			mncFootprint = append([]string(nil), mnc.FootprintISO3s...)
			sponsorTier = 2
		}
		firmEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindFirm,
			DefID:     fmt.Sprintf("modern:firm:%s:%s", cc.ISO3, sec.ID),
			NameRef:   nameRef,
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		payroll, pErr := kernel.MulDiv(cityComp.MedianFormalWage, 12, 1)
		if pErr != nil || payroll < 100_000 {
			payroll = 100_000
		}
		seedCap, sErr := kernel.MulDiv(payroll, 12, 1)
		if sErr != nil || seedCap < 1_200_000 {
			seedCap = 1_200_000
		}
		if seedCap > maxFirmSeed {
			seedCap = maxFirmSeed
		}
		rev, rErr := kernel.MulDiv(payroll, 12, 10)
		if rErr != nil || rev < payroll {
			rev = payroll
		}
		if err := kernel.SetComponent(firmEnt, e.Components, modern.CompFirm, modern.FirmComponent{
			CityID:              cityID,
			SectorID:            sec.ID,
			Currency:            cc.Currency,
			Headcount:           12,
			MonthlyPayroll:      payroll,
			MonthlyRevenue:      rev,
			Productivity:        1.0,
			VisaSponsorshipTier: sponsorTier,
			MNCGroupID:          mncGroupID,
			MNCFootprintISO3s:   mncFootprint,
		}); err != nil {
			return err
		}
		ws.Graph.Add(kernel.Relation{From: firmEnt.ID, To: cityID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
		if err := ws.Ledger.Mint(ws.Clock.Tick, firmEnt.ID, cc.Currency, seedCap, "simlod:firm_capital"); err != nil {
			return err
		}
	}
	return nil
}

// --- Two-Phase Command: PromoteAndRelocate ---

type PromoteAndRelocatePayload struct {
	GlobalCityID    string `json:"global_city_id"`
	PartnerPlan     string `json:"partner_plan,omitempty"`
	AccompanyFamily bool   `json:"accompany_family,omitempty"`
}

type promoteRelocPlan struct {
	GlobalCityID    string
	CountryISO3     string
	NeedsPromote    bool
	ActorID         kernel.EntityID
	MoveCostLocal   kernel.Amount
	Currency        kernel.ResourceID
	PartnerPlan     string
	AccompanyFamily bool
}

type promoteAndRelocateHandler struct{ eng *Engine }

func (h *promoteAndRelocateHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p PromoteAndRelocatePayload
	if err := json.Unmarshal(payload, &p); err != nil || p.GlobalCityID == "" {
		return ActionPlan{}, fmt.Errorf("%w: invalid global_city_id", ErrInvalidCommand)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot relocate while incarcerated",
		}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot relocate during compulsory military service",
		}
	}
	poolEnt := h.eng.findSimLODPool()
	if poolEnt == nil {
		return ActionPlan{}, fmt.Errorf("%w: simlod pool unavailable", ErrInvalidCommand)
	}
	comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, h.eng.Components, modern.CompSimLOD)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing simlod component", ErrInvalidCommand)
	}
	var targetCity *modern.SimLODCity
	for i := range comp.Cities {
		if comp.Cities[i].ID == p.GlobalCityID {
			targetCity = &comp.Cities[i]
			break
		}
	}
	if targetCity == nil {
		return ActionPlan{}, fmt.Errorf("%w: unknown global city %q", ErrInvalidCommand, p.GlobalCityID)
	}

	var targetCountry modern.SimLODCountry
	for i := range comp.Countries {
		if comp.Countries[i].ISO3 == targetCity.CountryISO3 {
			targetCountry = comp.Countries[i]
			break
		}
	}
	quote := h.eng.EstimateCityMobilityQuote(state, actor.ID, mobilityTargetFromSimLOD(state, h.eng.Components, *targetCity, targetCountry))
	if quote.VisaStatus == modern.VisaStatusHome {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted,
			Detail: fmt.Sprintf("already residing in %s", targetCity.NameEN),
		}
	}
	if quote.VisaStatus == modern.VisaStatusVisaRequired || quote.VisaStatus == modern.VisaStatusSanctioned {
		detail := strings.TrimSpace(quote.BlockReason)
		if detail == "" {
			detail = "valid residence visa required for relocation"
		}
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: h.eng.lookupLocaleFirst("en", "modern.prereq.residence_visa"),
			PrereqTextRU: h.eng.lookupLocaleFirst("ru", "modern.prereq.residence_visa"),
			Detail:       detail,
		}
	}
	partnerPlan := p.PartnerPlan
	if partnerPlan != "" && partnerPlan != "move_together" && partnerPlan != "long_distance" && partnerPlan != "split_up" {
		return ActionPlan{}, fmt.Errorf("%w: unknown promote_and_relocate partner_plan %q", ErrInvalidCommand, p.PartnerPlan)
	}
	accompanyFamily := p.AccompanyFamily || partnerPlan == "move_together"
	if p.AccompanyFamily && partnerPlan == "" {
		partnerPlan = "move_together"
	}
	moveCost := quote.MoveCostLocal
	if targetCity.CountryISO3 != "" && targetCountry.EntityID != pc.ResidenceCountryID && accompanyFamily && h.eng.HasAccompanyingEligibleFamily() {
		moveCost = kernel.Amount(math.Round(float64(moveCost) * modern.FamilyFinancialMultiplier(true)))
	}
	targetFX := targetCountry.FXRate
	if targetFX <= 0 {
		targetFX = targetCountry.BaseFX
	}
	if targetFX <= 0 {
		targetFX = 1.0
	}
	fromFX := state.Ledger.FXRates[cc.Currency]
	if fromFX <= 0 {
		fromFX = 1.0
	}
	convertFromToTarget := func(amt kernel.Amount) kernel.Amount {
		if amt <= 0 {
			return 0
		}
		if cc.Currency == quote.MoveCostCcy {
			return amt
		}
		if state.Ledger.FXRates[quote.MoveCostCcy] > 0 {
			return modern.ConvertCurrencyFX(state, amt, cc.Currency, quote.MoveCostCcy)
		}
		return kernel.Amount(math.Round((float64(amt) / fromFX) * targetFX))
	}

	// V32-SIM-16: Validate FULL upfront relocation cost (moving + school transfer + positive lease break + exit tax)
	// BEFORE Execute() calls PromoteCityToActive and mutates world state.
	var fromCity modern.CityComponent
	if fCityEnt := state.Entities.Get(pc.ResidenceCityID); fCityEnt != nil {
		fromCity, _, _ = kernel.GetComponent[modern.CityComponent](fCityEnt, h.eng.Components, modern.CompCity)
	}
	fromWageTarget := convertFromToTarget(modern.ScaledNominalAmount(fromCity.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency]))
	toWageTarget := targetCity.MedianFormalWage
	if toWageTarget <= 0 {
		toWageTarget = modern.ScaleUSDReal2026ToLocal(350_000, 1.0, targetFX)
	}
	isDomestic := targetCountry.EntityID != 0 && targetCountry.EntityID == pc.ResidenceCountryID
	distKm := modern.ApproxCityDistanceKm(fromCity.Latitude, cc.TZOffset, targetCity.Latitude, targetCountry.TZOffset)
	hasPartner := false
	if pRelTmp, _ := activeHouseholdPartnerRel(state, h.eng.Components, actor.ID); pRelTmp != nil && accompanyFamily {
		hasPartner = true
	}
	minorChildren := 0
	var schoolTransferFee kernel.Amount
	for _, ce := range state.Graph.Outgoing(actor.ID, kernel.RelChild) {
		if ch := state.Entities.Get(ce.To); ch != nil && ch.Alive {
			if cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](ch, h.eng.Components, modern.CompPerson); okC && cpc.AgeYears < 18 && cpc.ResidenceCityID == pc.ResidenceCityID {
				minorChildren++
				if cpc.AgeYears >= 6 && cpc.SchoolStatus == modern.SchoolStatusEnrolled {
					schoolTransferFee += modern.ComputeSchoolTransferFee(toWageTarget, cpc.ChildSchoolPlan)
				}
			}
		}
	}
	ownsVehicle := false
	for _, ie := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if it := state.Entities.Get(ie.To); it != nil && it.Alive && it.Kind == kernel.KindItem {
			if ic, okI, _ := kernel.GetComponent[modern.ItemComponent](it, h.eng.Components, modern.CompItem); okI && ic.Slot == "vehicle" {
				ownsVehicle = true
				break
			}
		}
	}
	relocMovingCost := modern.ComputeRelocationCostLocal(isDomestic, distKm, fromWageTarget, toWageTarget, hasPartner, minorChildren, ownsVehicle)
	if relocMovingCost > moveCost {
		moveCost = relocMovingCost
	}
	var leaseCloseNet kernel.Amount
	if pc.PrimaryLeaseContractID != 0 {
		if lc := state.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
			var breakFee kernel.Amount
			if state.Clock.Tick < pc.LeaseLockUntilTick {
				breakFee = lc.Amount * 2
			}
			leaseCloseNet = breakFee + lc.ArrearsAmount - pc.LeaseDepositHeld
		}
	}
	totalUpfrontTarget := moveCost + schoolTransferFee
	if leaseCloseNet > 0 {
		totalUpfrontTarget += convertFromToTarget(leaseCloseNet)
	}
	if quote.EstExitTaxLocal > 0 {
		totalUpfrontTarget += convertFromToTarget(quote.EstExitTaxLocal)
	}
	if !canAffordWithAutoFX(state, actor.ID, quote.MoveCostCcy, cc.Currency, totalUpfrontTarget, targetFX) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: totalUpfrontTarget,
			RequiredCcy:   quote.MoveCostCcy,
			Detail:        "insufficient funds for international relocation",
		}
	}

	tierAfter := "Active SFC"
	afterKey := "modern.preview.simlod_active_sfc"
	if targetCity.Promoted {
		tierAfter = "Already Active"
		afterKey = "modern.preview.simlod_already_active"
	}
	cityNameRef := kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
		"en": kernel.StrParam(targetCity.NameEN),
		"ru": kernel.StrParam(targetCity.NameRU),
	})
	countryNameRef := kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
		"en": kernel.StrParam(targetCountry.NameEN),
		"ru": kernel.StrParam(targetCountry.NameRU),
	})
	deltas := []PlanDelta{
		{
			Label:     kernel.NewTextRef("modern.delta.simlod", nil),
			Before:    targetCity.CountryISO3,
			BeforeRef: &countryNameRef,
			After:     targetCity.NameEN + " (" + tierAfter + ")",
			AfterRef:  textRefPtr(afterKey, map[string]kernel.ParamValue{"City": kernel.RefParam(cityNameRef)}),
			Delta:     "-" + h.eng.FormatDisplayMoney(moveCost, quote.MoveCostCcy),
		},
	}
	if quote.EstExitTaxLocal > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.exit_tax", nil),
			Before: h.eng.FormatDisplayMoney(0, cc.Currency),
			After:  h.eng.FormatDisplayMoney(quote.EstExitTaxLocal, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(quote.EstExitTaxLocal, cc.Currency),
		})
	}
	oddsDTO := &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0}
	if partnerPlan == "move_together" {
		if pRel, pEnt := activeHouseholdPartnerRel(state, h.eng.Components, actor.ID); pRel != nil && pEnt != nil {
			pPC, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, h.eng.Components, modern.CompPerson)
			pCar, hasPCar, _ := kernel.GetComponent[modern.CareerComponent](pEnt, h.eng.Components, modern.CompCareer)
			pRung := 0
			if hasPCar && pCar.EmployerID != 0 {
				pRung = pCar.Rung
			}
			wageRatio := 1.0
			if fromCityEnt := state.Entities.Get(pc.ResidenceCityID); fromCityEnt != nil {
				if fc, okF, _ := kernel.GetComponent[modern.CityComponent](fromCityEnt, h.eng.Components, modern.CompCity); okF && fc.MedianFormalWage > 0 && targetCity.MedianFormalWage > 0 {
					wageRatio = float64(targetCity.MedianFormalWage) / float64(fc.MedianFormalWage)
				}
			}
			res := modern.ComputePartnerRelocateOdds(modern.RelationStage(pRel), pRel.Strength, wageRatio, pRung, pPC.Traits)
			oddsDTO = oddsFromResult(h.eng, "en", res)
		}
	}
	return ActionPlan{
		CommandType:      CmdPromoteAndRelocate,
		GuaranteedDeltas: deltas,
		Odds:             oddsDTO,
		InternalData: promoteRelocPlan{
			GlobalCityID:    targetCity.ID,
			CountryISO3:     targetCity.CountryISO3,
			NeedsPromote:    !targetCity.Promoted,
			ActorID:         actor.ID,
			MoveCostLocal:   moveCost,
			Currency:        quote.MoveCostCcy,
			PartnerPlan:     partnerPlan,
			AccompanyFamily: accompanyFamily,
		},
	}, nil
}

func (h *promoteAndRelocateHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(promoteRelocPlan)
	if !ok {
		return fmt.Errorf("%w: invalid promote_and_relocate plan", ErrInvalidCommand)
	}
	var targetCityEntID kernel.EntityID
	if p.NeedsPromote {
		countryWasPromoted := false
		if poolEnt := h.eng.findSimLODPool(); poolEnt != nil {
			if comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, h.eng.Components, modern.CompSimLOD); ok {
				for _, c := range comp.Countries {
					if c.ISO3 == p.CountryISO3 {
						countryWasPromoted = c.Promoted && c.EntityID != 0
						break
					}
				}
			}
		}
		cID, cityID, err := h.eng.PromoteCityToActive(p.GlobalCityID)
		if err != nil {
			return err
		}
		targetCityEntID = cityID
		if !countryWasPromoted {
			ctx.RecordWorldChronicle("macro", kernel.NewTextRef("modern.chron.country_promoted", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(cID),
			}), nil)
		}
	}

	// Resolve promoted KindCity entity ID if already promoted.
	if targetCityEntID == 0 {
		for _, cid := range ctx.State.Entities.ByKind(kernel.KindCity) {
			ent := ctx.State.Entities.Get(cid)
			if ent != nil && ent.DefID == p.GlobalCityID {
				targetCityEntID = cid
				break
			}
		}
	}
	if targetCityEntID == 0 {
		return fmt.Errorf("%w: promoted city entity %q not found", ErrInvalidCommand, p.GlobalCityID)
	}

	// Execute standard relocation onto the promoted active city entity.
	raw, err := MarshalPayload(RelocatePayload{
		TargetCityID:    targetCityEntID,
		PartnerPlan:     p.PartnerPlan,
		AccompanyFamily: p.AccompanyFamily,
	})
	if err != nil {
		return err
	}
	relocHandler := h.eng.handlers[CmdRelocate]
	relocPlan, err := relocHandler.Plan(ctx.State, raw)
	if err != nil {
		return err
	}
	return relocHandler.Execute(ctx, relocPlan)
}
