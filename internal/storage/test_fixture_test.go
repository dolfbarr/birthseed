package storage_test

import (
	"os"
	"testing"

	"birthseed/internal/storage"
)

func TestMain(m *testing.M) {
	storage.SetFullEarthData(nil)
	_, _, _, _ = storage.DefaultFullEarthDataset()
	_, _, _, _, _, _ = storage.DefaultFullEarthDatasetRef()
	_ = storage.DefaultAttributions()
	_ = storage.DefaultWorldDataDigest()
	_ = storage.HasFullEarthData()
	installStorageTestFixtures()
	os.Exit(m.Run())
}

func installStorageTestFixtures() {
	specs := []struct {
		iso, en, ru, region, ccy, sym string
		fx                            float64
		pop, births                   int64
		cityID, cityEN, cityRU        string
		tier                          string
	}{
		{"USA", "United States", "США", "north_america", "USD", "$", 1.0, 340_000_000, 3_673_000, "modern:city:nyc", "New York", "Нью-Йорк", "active"},
		{"DEU", "Germany", "Германия", "europe", "EUR", "€", 0.92, 84_000_000, 738_000, "modern:city:berlin", "Berlin", "Берлин", "active"},
		{"JPN", "Japan", "Япония", "east_asia", "JPY", "¥", 150.0, 124_000_000, 720_000, "modern:city:tokyo", "Tokyo", "Токио", "active"},
		{"SGP", "Singapore", "Сингапур", "south_southeast_asia", "SGD", "S$", 1.34, 6_000_000, 34_000, "modern:city:singapore", "Singapore", "Сингапур", "active"},
		{"TUR", "Turkey", "Турция", "mena", "TRY", "₺", 35.0, 86_000_000, 1_046_000, "modern:city:istanbul", "Istanbul", "Стамбул", "active"},
		{"NGA", "Nigeria", "Нигерия", "sub_saharan_africa", "NGN", "₦", 1500.0, 228_000_000, 7_712_000, "modern:city:lagos", "Lagos", "Лагос", "active"},
		{"SRB", "Serbia", "Сербия", "europe", "RSD", "din", 108.0, 6_600_000, 61_000, "world:city:srb_belgrade", "Belgrade", "Белград", "cohort"},
		{"BRA", "Brazil", "Бразилия", "latin_america_oceania", "BRL", "R$", 5.0, 212_000_000, 2_560_000, "world:city:bra_sao_paulo", "Sao Paulo", "Сан-Паулу", "cohort"},
		{"IND", "India", "Индия", "south_southeast_asia", "INR", "₹", 84.0, 1_450_000_000, 23_200_000, "world:city:ind_mumbai", "Mumbai", "Мумбаи", "cohort"},
		{"CHE", "Switzerland", "Швейцария", "europe", "CHF", "Fr", 0.88, 9_000_000, 82_000, "world:city:che_zurich", "Zurich", "Цюрих", "cohort"},
		{"EGY", "Egypt", "Египет", "mena", "EGP", "E£", 48.0, 114_000_000, 2_450_000, "world:city:egy_cairo", "Cairo", "Каир", "cohort"},
		{"AUS", "Australia", "Австралия", "latin_america_oceania", "AUD", "A$", 1.52, 27_000_000, 305_000, "world:city:aus_sydney", "Sydney", "Сидней", "cohort"},
	}

	countries := make([]storage.WorldCountryRecord, 0, len(specs))
	cities := make([]storage.WorldCityRecord, 0, len(specs)*2)
	hist := make([]storage.HistoricalSeriesPoint, 0, len(specs))
	for i, s := range specs {
		countries = append(countries, storage.WorldCountryRecord{
			ISO3:                s.iso,
			NameEN:              s.en,
			NameRU:              s.ru,
			Region:              s.region,
			CurrencyCode:        s.ccy,
			CurrencySymbol:      s.sym,
			BaseFX:              s.fx,
			Population:          s.pop,
			AnnualBirths:        s.births,
			GDPPerCapitaUSD:     35000,
			PotentialGDP:        0.02,
			LifeExpectancy:      78.0,
			IncomeGini:          0.36,
			WealthGini:          0.65,
			IncomeTaxRate:       0.25,
			CapGainsTaxRate:     0.20,
			InheritanceTaxRate:  0.10,
			Tier:                s.tier,
			PrimaryEnrollRate:   0.96,
			SecondaryEnrollRate: 0.90,
			TertiaryEnrollRate:  0.55,
			ChildLabourRate:     0.01,
			InformalEmpRate:     0.15,
			IllnessRiskMult:     1.0,
			SeismicHazard:       0.0,
			HomicideRatePer100K: 2.0,
			CrimeRatePer100K:    180.0,
			WealthParetoAlpha:   1.55,
		})
		cities = append(cities, storage.WorldCityRecord{
			ID:                     s.cityID,
			CountryISO3:            s.iso,
			NameEN:                 s.cityEN,
			NameRU:                 s.cityRU,
			Population:             int64(2_000_000 + i*500_000),
			Latitude:               float64(10 + i),
			Longitude:              float64(20 + i),
			MedianFormalWage:       450000,
			CostOfLivingMult:       1.0,
			PropertyIndex:          1.0,
			RentIndex:              1.0,
			MonthlyDepthUSD:        50_000_000,
			IsCapital:              true,
			BuildingCodeResilience: 0.75,
			Tier:                   s.tier,
			SectorBonusesJSON:      "{}",
		})
		hist = append(hist, storage.HistoricalSeriesPoint{
			CountryISO3:      s.iso,
			Year:             2020,
			GDPPerCapitaUSD:  32000,
			LifeExpectancy:   77.5,
			EnergyCleanShare: 0.35,
		})
	}
	attrs := []storage.DataAttribution{
		{SourceID: "worldbank_v2", Name: "World Bank", License: "CC BY 4.0", URL: "https://data.worldbank.org", Citation: "World Bank"},
		{SourceID: "un_wpp_2024", Name: "UN WPP 2024", License: "CC BY 3.0 IGO", URL: "https://population.un.org", Citation: "UN DESA"},
		{SourceID: "ilostat", Name: "ILOSTAT", License: "CC BY 4.0", URL: "https://ilostat.ilo.org", Citation: "ILO"},
		{SourceID: "oecd_sdmx", Name: "OECD", License: "CC BY 4.0", URL: "https://data.oecd.org", Citation: "OECD"},
	}
	storage.SetFullEarthData(&storage.FullEarthTableData{
		Countries:    countries,
		Cities:       cities,
		Historical:   hist,
		Attributions: attrs,
	})
}
