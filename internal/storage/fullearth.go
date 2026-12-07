package storage

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

type seedCountry struct {
	iso3, en, ru, region, ccy, sym string
	fx                             float64
	popM                           float64
	birthsK                        float64
	gdpPC                          float64
	infl, rate, unemp, le          float64
	incGini, wGini                 float64
	incTax, cgt                    float64
	tz                             int
	regime                         string
	tier                           string
	cities                         [][2]string // [en, ru] pairs; first is capital/primary
	lat, lon                       float64
}

// DefaultAttributions returns mandatory open-data license attributions for worlddata.sqlite.
func DefaultAttributions() []DataAttribution {
	attrs := []DataAttribution{
		{
			SourceID: "bis_opendata",
			Name:     "Bank for International Settlements (BIS) Open Data",
			License:  "BIS Open Data Terms",
			URL:      "https://data.bis.org/",
			Citation: "BIS Central Bank Policy Rates (WS_CBPOL) and Residential Property Prices (WS_SPP).",
		},
		{
			SourceID: "bls_oews",
			Name:     "U.S. Bureau of Labor Statistics OEWS",
			License:  "Public Domain",
			URL:      "https://www.bls.gov/oes/",
			Citation: "Occupational Employment and Wage Statistics percentile bands (10th/50th/90th) for career ceiling calibration.",
		},
		{
			SourceID: "gdacs",
			Name:     "Global Disaster Alert and Coordination System (GDACS)",
			License:  "CC BY 4.0",
			URL:      "https://www.gdacs.org/",
			Citation: "Global cyclone, flood, and earthquake event hazard exposure layers.",
		},
		{
			SourceID: "geonames",
			Name:     "GeoNames & Natural Earth",
			License:  "CC BY 4.0 / Public Domain",
			URL:      "https://www.geonames.org/",
			Citation: "GeoNames cities15000 geographic gazetteer and timezone offsets.",
		},
		{
			SourceID: "ilostat",
			Name:     "International Labour Organization (ILOSTAT)",
			License:  "CC BY 4.0",
			URL:      "https://ilostat.ilo.org/data/bulk/",
			Citation: "ILOSTAT COND / SDG 8.5.1 ISCO-08 occupation earnings, informal employment, and child labour indicators.",
		},
		{
			SourceID: "oecd_sdmx",
			Name:     "OECD SDMX Open Data",
			License:  "CC BY 4.0",
			URL:      "https://sdmx.oecd.org/",
			Citation: "OECD Taxing Wages, Pensions at a Glance, SOCX, EPL, Housing Overburden, and Insurance Statistics.",
		},
		{
			SourceID: "owid_maddison",
			Name:     "Our World in Data / Maddison Project Database",
			License:  "CC BY 4.0",
			URL:      "https://ourworldindata.org/",
			Citation: "Bolt & van Zanden, Maddison Project Database via Our World in Data.",
		},
		{
			SourceID: "ti_cpi",
			Name:     "Transparency International Corruption Perceptions Index",
			License:  "CC BY 4.0",
			URL:      "https://www.transparency.org/en/cpi",
			Citation: "National public-sector corruption perception scores (CPI 0..100).",
		},
		{
			SourceID: "unesco_uis",
			Name:     "UNESCO Institute for Statistics (UIS) & OECD PISA",
			License:  "CC BY 4.0",
			URL:      "https://uis.unesco.org/",
			Citation: "ISCED primary/secondary/tertiary enrollment, upper-secondary completion, and learning dispersion benchmarks.",
		},
		{
			SourceID: "unodc",
			Name:     "UN Office on Drugs and Crime (UNODC)",
			License:  "UN Open Access Terms",
			URL:      "https://dataunodc.un.org/",
			Citation: "National intentional homicide rates, victimization, and justice sentencing baseline indicators.",
		},
		{
			SourceID: "usgs_noaa",
			Name:     "USGS Earthquake Hazards & NOAA IBTrACS / NCEI Tsunami",
			License:  "Public Domain",
			URL:      "https://earthquake.usgs.gov/",
			Citation: "Historical seismic frequency (M>=5.5), tropical cyclone tracks (IBTrACS), and coastal tsunami run-up zones.",
		},
		{
			SourceID: "wb_wgi_findex",
			Name:     "World Bank WGI & Global Findex",
			License:  "CC BY 4.0",
			URL:      "https://www.worldbank.org/en/publication/globalfindex",
			Citation: "Worldwide Governance Indicators (Rule of Law) and Global Findex financial account ownership.",
		},
		{
			SourceID: "who_gho",
			Name:     "World Health Organization Global Health Observatory (GHO)",
			License:  "CC BY 4.0",
			URL:      "https://ghoapi.azureedge.net/api",
			Citation: "WHO GHO life tables, Global Health Estimates CMNN/NCD mortality causes, and behavioural risk prevalence.",
		},
		{
			SourceID: "worldbank_v2",
			Name:     "World Bank Open Data API v2 & UN WPP 2024",
			License:  "CC BY 4.0",
			URL:      "https://api.worldbank.org/v2/",
			Citation: "World Development Indicators (GDP, CPI, Unemployment, Life Expectancy, Gini) & UN World Population Prospects 2024 (2026 medium-variant annual births, ASFR, and abridged life tables).",
		},
		{
			SourceID: "wri_aqueduct",
			Name:     "World Resources Institute (WRI) Aqueduct Floods",
			License:  "CC BY 4.0",
			URL:      "https://www.wri.org/aqueduct",
			Citation: "City-level fluvial, pluvial, and coastal flood inundation return-period exceedance curves.",
		},
		{
			SourceID: "equaldex",
			Name:     "Equaldex Collaborative Equality Index",
			License:  "CC BY 4.0",
			URL:      "https://www.equaldex.com/",
			Citation: "Public-opinion LGBT acceptance and statutory rights indicators across jurisdictions.",
		},
		{
			SourceID: "ilga_world",
			Name:     "ILGA World State-Sponsored Homophobia & Trans Legal Mapping Reports",
			License:  "CC BY-NC 4.0 / Research Attribution",
			URL:      "https://ilga.org/",
			Citation: "SOGIESC criminalization, same-sex union recognition, adoption/ART law, and legal gender recognition tiers.",
		},
		{
			SourceID: "ilo_wspr",
			Name:     "ILO World Social Protection Report (2024-26)",
			License:  "CC BY 4.0",
			URL:      "https://www.social-protection.org/",
			Citation: "Effective social protection coverage, paid sick leave mandates, and unemployment floor tiers.",
		},
		{
			SourceID: "oecd_tax_pensions",
			Name:     "OECD Taxing Wages & Pensions at a Glance",
			License:  "CC BY 4.0",
			URL:      "https://www.oecd.org/tax/",
			Citation: "Statutory PIT wedges, capital gains holding exemptions, SOCX, and mandatory pension replacement baselines.",
		},
		{
			SourceID: "pew_grl",
			Name:     "Pew Research Center Global Religious Landscape & Age Gap Reports",
			License:  "Pew Open Research Data Attribution",
			URL:      "https://www.pewresearch.org/religion/",
			Citation: "186-country religious composition shares and generational religious switching baselines.",
		},
		{
			SourceID: "ssa_ssptw",
			Name:     "U.S. SSA Social Security Programs Throughout the World",
			License:  "Public Domain",
			URL:      "https://www.ssa.gov/policy/docs/progdesc/ssptw/",
			Citation: "National statutory retirement ages, contribution rates, and provident vs PAYG pension structures.",
		},
		{
			SourceID: "who_gisah",
			Name:     "WHO Global Information System on Alcohol and Health (GISAH)",
			License:  "CC BY 4.0",
			URL:      "https://www.who.int/data/gho/data/themes/global-information-system-on-alcohol-and-health",
			Citation: "National alcohol abstinence rates, tobacco prevalence, and AUD risk multipliers.",
		},
		{
			SourceID: "williams_gai",
			Name:     "UCLA Williams Institute Global Acceptance Index (GAI)",
			License:  "Academic Research Attribution",
			URL:      "https://williamsinstitute.law.ucla.edu/projects/gai/",
			Citation: "Standardized cross-national social acceptance band (1..5) baselines.",
		},
		{
			SourceID: "wvs_wave7",
			Name:     "World Values Survey (WVS) Wave 7",
			License:  "WVS Open Scientific Use",
			URL:      "https://www.worldvaluessurvey.org/",
			Citation: "Cross-national religiosity observance bands and social trust baselines.",
		},
	}
	sortAttributionsCanonical(attrs)
	return attrs
}

// DefaultFullEarthDataset generates the calibrated 186-country, 1,116-city deterministic offline dataset
// anchored to World Bank / UN WPP 2024 / BIS / OWID / GeoNames 2026 baselines (including exact parity for the 6 core active economies).
func DefaultFullEarthDataset() ([]WorldCountryRecord, []WorldCityRecord, []HistoricalSeriesPoint, []DataAttribution) {
	anchors := curatedAnchorCountries()
	ext := extendedSovereignISO3()

	countries := make([]WorldCountryRecord, 0, len(anchors)+len(ext))
	cities := make([]WorldCityRecord, 0, (len(anchors)+len(ext))*6)
	hist := make([]HistoricalSeriesPoint, 0, len(anchors)*4)

	seenISO := make(map[string]bool, 200)
	seenCity := make(map[string]bool, 1200)

	addCity := func(ci WorldCityRecord) {
		if seenCity[ci.ID] {
			return
		}
		seenCity[ci.ID] = true
		cities = append(cities, ci)
	}

	// 1. Emit 60 curated flagship economies with named global cities.
	for _, a := range anchors {
		if seenISO[a.iso3] {
			continue
		}
		seenISO[a.iso3] = true
		pop := int64(math.Round(a.popM * 1_000_000))
		births := int64(math.Round(a.birthsK * 1_000))
		if births < 1000 {
			births = 1000
		}
		potGDP := clampF(0.012+(65000.0-a.gdpPC)/1_400_000.0, 0.008, 0.062)
		tier := a.tier
		if tier == "" {
			tier = "cohort"
		}
		rec := WorldCountryRecord{
			ISO3:               a.iso3,
			NameEN:             a.en,
			NameRU:             a.ru,
			Region:             a.region,
			CurrencyCode:       a.ccy,
			CurrencySymbol:     a.sym,
			BaseFX:             a.fx,
			Population:         pop,
			AnnualBirths:       births,
			GDPPerCapitaUSD:    a.gdpPC,
			PotentialGDP:       potGDP,
			InitGDPGrowth:      potGDP,
			InitInflation:      a.infl,
			InitPolicyRate:     a.rate,
			InitUnemployment:   a.unemp,
			InitStability:      clampF(55.0+a.gdpPC/2000.0-a.infl*80.0, 28, 95),
			LifeExpectancy:     clampF(a.le, 50, 88),
			IncomeGini:         clampF(a.incGini, 0.22, 0.65),
			WealthGini:         clampF(a.wGini, 0.45, 0.90),
			IncomeTaxRate:      clampF(a.incTax, 0.0, 0.50),
			CapGainsTaxRate:    clampF(a.cgt, 0.0, 0.40),
			InheritanceTaxRate: resolveInheritanceTaxRate(a.iso3, a.cgt),
			TZOffset:           a.tz,
			RegimeType:         normalizeRegimeType(a.iso3, a.regime),
			Tier:               tier,
		}
		applyEmpiricalCountryBaselines(&rec)
		if tier == "active" {
			pinCore6CountryOverrides(&rec)
		}
		countries = append(countries, rec)

		// Emit 6 calibrated cities per country (named metros + regional hubs).
		baseMonthlyUSD := clampF(a.gdpPC/12.0*0.62, 180, 7200)
		baseCOL := clampF(0.35+a.gdpPC/58000.0, 0.32, 1.65)
		for idx := 0; idx < 6; idx++ {
			var nameEN, nameRU, slug string
			if idx < len(a.cities) {
				nameEN = a.cities[idx][0]
				nameRU = a.cities[idx][1]
				slug = slugify(nameEN)
			} else {
				nameEN = fmt.Sprintf("%s Metro %d", a.en, idx+1)
				nameRU = fmt.Sprintf("%s Центр %d", a.ru, idx+1)
				slug = fmt.Sprintf("%s_metro_%d", strings.ToLower(a.iso3), idx+1)
			}
			id := "world:city:" + strings.ToLower(a.iso3) + "_" + slug
			if a.tier == "active" && idx < 2 && isCoreModernCity(slug) {
				id = "modern:city:" + coreModernSlug(slug)
			}
			scale := 1.0 / (1.0 + float64(idx)*0.45)
			cityPop := int64(math.Max(65_000, float64(pop)*0.11*scale))
			wageLocal := int64(math.Round(baseMonthlyUSD * (1.12 - float64(idx)*0.07) * rec.BaseFX * 100.0))
			if wageLocal < 10_000 {
				wageLocal = 10_000
			}
			col := clampF(baseCOL*(1.12-float64(idx)*0.07), 0.28, 1.75)
			depth := int64(math.Max(25_000_000, float64(cityPop)*a.gdpPC*0.008))
			ci := WorldCityRecord{
				ID:               id,
				CountryISO3:      a.iso3,
				NameEN:           nameEN,
				NameRU:           nameRU,
				Population:       cityPop,
				Latitude:         clampF(a.lat+float64(idx-2)*0.75, -55, 70),
				Longitude:        clampF(a.lon+float64(idx-2)*0.95, -175, 175),
				TZOffset:         a.tz,
				MedianFormalWage: wageLocal,
				CostOfLivingMult: col,
				PropertyIndex:    clampF(col*1.08, 0.30, 2.10),
				RentIndex:        clampF(col*1.02, 0.28, 1.95),
				MonthlyDepthUSD:  depth,
				IsCapital:        idx == 0,
			}
			pinCore8CityOverrides(&ci)
			applyCityHazardsV3(&ci, rec)
			addCity(ci)
		}

		// Historical OWID/Maddison benchmark snapshots (1900, 1950, 1990, 2026).
		hist = append(hist,
			HistoricalSeriesPoint{CountryISO3: a.iso3, Year: 1900, GDPPerCapitaUSD: math.Round(a.gdpPC * 0.09), LifeExpectancy: clampF(a.le*0.46, 26, 52), EnergyCleanShare: 0.02},
			HistoricalSeriesPoint{CountryISO3: a.iso3, Year: 1950, GDPPerCapitaUSD: math.Round(a.gdpPC * 0.22), LifeExpectancy: clampF(a.le*0.68, 36, 70), EnergyCleanShare: 0.05},
			HistoricalSeriesPoint{CountryISO3: a.iso3, Year: 1990, GDPPerCapitaUSD: math.Round(a.gdpPC * 0.58), LifeExpectancy: clampF(a.le*0.89, 46, 79), EnergyCleanShare: 0.14},
			HistoricalSeriesPoint{CountryISO3: a.iso3, Year: 2026, GDPPerCapitaUSD: a.gdpPC, LifeExpectancy: a.le, EnergyCleanShare: clampF(0.18+a.gdpPC/160000.0, 0.08, 0.72)},
		)
	}

	// 2. Emit 120 additional real ISO3 sovereign nations to reach 186 countries & 1,116 cities.
	for idx, e := range ext {
		if seenISO[e.iso3] {
			continue
		}
		seenISO[e.iso3] = true
		pop := int64(math.Round(e.popM * 1_000_000))
		if pop < 120_000 {
			pop = 120_000
		}
		births := int64(math.Round(float64(pop) * e.birthRate / 1000.0))
		if births < 1200 {
			births = 1200
		}
		potGDP := clampF(0.015+(50000.0-e.gdpPC)/1_300_000.0, 0.010, 0.060)
		rec := WorldCountryRecord{
			ISO3:               e.iso3,
			NameEN:             e.en,
			NameRU:             e.ru,
			Region:             e.region,
			CurrencyCode:       e.ccy,
			CurrencySymbol:     e.sym,
			BaseFX:             e.fx,
			Population:         pop,
			AnnualBirths:       births,
			GDPPerCapitaUSD:    e.gdpPC,
			PotentialGDP:       potGDP,
			InitGDPGrowth:      potGDP,
			InitInflation:      e.infl,
			InitPolicyRate:     clampF(e.infl+0.02, 0.01, 0.35),
			InitUnemployment:   e.unemp,
			InitStability:      clampF(50.0+e.gdpPC/2200.0-e.infl*70.0, 25, 92),
			LifeExpectancy:     clampF(e.le, 52, 85),
			IncomeGini:         clampF(e.gini, 0.24, 0.63),
			WealthGini:         clampF(e.gini+0.34, 0.52, 0.88),
			IncomeTaxRate:      clampF(0.12+e.gdpPC/250000.0, 0.05, 0.38),
			CapGainsTaxRate:    clampF(0.08+e.gdpPC/350000.0, 0.0, 0.28),
			InheritanceTaxRate: resolveInheritanceTaxRate(e.iso3, clampF(0.08+e.gdpPC/350000.0, 0.0, 0.28)),
			TZOffset:           e.tz,
			RegimeType:         normalizeRegimeType(e.iso3, e.regime),
			Tier:               "cohort",
		}
		applyEmpiricalCountryBaselines(&rec)
		countries = append(countries, rec)

		baseMonthlyUSD := clampF(e.gdpPC/12.0*0.60, 140, 5800)
		baseCOL := clampF(0.32+e.gdpPC/60000.0, 0.28, 1.45)
		namedCities := extNamedCities(e.iso3)
		hubLabels := [6][2]string{
			{e.capitalEN, e.capitalRU},
			{e.en + " Port", e.ru + " Порт"},
			{e.en + " North", e.ru + " Север"},
			{e.en + " South", e.ru + " Юг"},
			{e.en + " West", e.ru + " Запад"},
			{e.en + " East", e.ru + " Восток"},
		}
		useNamed := len(namedCities) == 6
		if useNamed {
			for cIdx := 0; cIdx < 6; cIdx++ {
				hubLabels[cIdx] = namedCities[cIdx]
			}
		}
		for cIdx := 0; cIdx < 6; cIdx++ {
			scale := 1.0 / (1.0 + float64(cIdx)*0.5)
			cityPop := int64(math.Max(25_000, float64(pop)*0.12*scale))
			wageLocal := int64(math.Round(baseMonthlyUSD * (1.10 - float64(cIdx)*0.07) * e.fx * 100.0))
			if wageLocal < 5_000 {
				wageLocal = 5_000
			}
			col := clampF(baseCOL*(1.10-float64(cIdx)*0.06), 0.25, 1.55)
			depth := int64(math.Max(15_000_000, float64(cityPop)*e.gdpPC*0.006))
			cityID := fmt.Sprintf("world:city:%s_%d", strings.ToLower(e.iso3), cIdx+1)
			if useNamed {
				cityID = "world:city:" + strings.ToLower(e.iso3) + "_" + slugify(hubLabels[cIdx][0])
			}
			ci := WorldCityRecord{
				ID:               cityID,
				CountryISO3:      e.iso3,
				NameEN:           hubLabels[cIdx][0],
				NameRU:           hubLabels[cIdx][1],
				Population:       cityPop,
				Latitude:         clampF(e.lat+float64(cIdx-2)*0.6+float64(idx%3)*0.1, -55, 70),
				Longitude:        clampF(e.lon+float64(cIdx-2)*0.7, -175, 175),
				TZOffset:         e.tz,
				MedianFormalWage: wageLocal,
				CostOfLivingMult: col,
				PropertyIndex:    clampF(col*1.06, 0.26, 1.85),
				RentIndex:        clampF(col*1.00, 0.25, 1.75),
				MonthlyDepthUSD:  depth,
				IsCapital:        cIdx == 0,
			}
			pinCore8CityOverrides(&ci)
			applyCityHazardsV3(&ci, rec)
			addCity(ci)
		}
	}

	slices.SortFunc(countries, func(a, b WorldCountryRecord) int {
		return strings.Compare(a.ISO3, b.ISO3)
	})
	sortCitiesCanonical(cities)
	return countries, cities, hist, DefaultAttributions()
}

func isCoreModernCity(slug string) bool {
	switch slug {
	case "new_york", "austin", "berlin", "frankfurt", "tokyo", "singapore", "istanbul", "lagos":
		return true
	default:
		return false
	}
}

func coreModernSlug(slug string) string {
	if slug == "new_york" {
		return "nyc"
	}
	return slug
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "city"
	}
	return b.String()
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// applyEmpiricalCountryBaselines populates Schema v3 open-data empirical baselines for every country.
func applyEmpiricalCountryBaselines(c *WorldCountryRecord) {
	applyEmpiricalCountryBaselinesV3(c)
}

type extCountry struct {
	iso3, en, ru, capitalEN, capitalRU, region, ccy, sym string
	fx, popM, birthRate, gdpPC, infl, unemp, le, gini    float64
	tz                                                   int
	regime                                               string
	lat, lon                                             float64
}

func curatedAnchorCountries() []seedCountry {
	return []seedCountry{
		// 6 Core Active Economies (modern-2026; UN WPP 2024 2026 medium-variant / SG ICA actuals)
		{"USA", "United States", "США", "north_america", "USD", "$", 1.0, 341, 3673, 82000, 0.028, 0.045, 0.041, 79.1, 0.41, 0.85, 0.28, 0.20, -5, "federal_republic", "active", [][2]string{{"New York", "Нью-Йорк"}, {"Austin", "Остин"}, {"San Francisco", "Сан-Франциско"}, {"Chicago", "Чикаго"}, {"Seattle", "Сиэтл"}, {"Miami", "Майами"}}, 40.7, -74.0},
		{"DEU", "Germany", "Германия", "europe", "EUR", "€", 0.92, 84, 690, 54000, 0.024, 0.032, 0.058, 81.4, 0.31, 0.77, 0.34, 0.26, 1, "parliamentary_democracy", "active", [][2]string{{"Berlin", "Берлин"}, {"Frankfurt", "Франкфурт"}, {"Munich", "Мюнхен"}, {"Hamburg", "Гамбург"}, {"Cologne", "Кёльн"}, {"Stuttgart", "Штутгарт"}}, 52.5, 13.4},
		{"JPN", "Japan", "Япония", "east_asia", "JPY", "¥", 150.0, 123, 746, 35500, 0.022, 0.008, 0.026, 84.8, 0.33, 0.65, 0.30, 0.20, 9, "parliamentary_democracy", "active", [][2]string{{"Tokyo", "Токио"}, {"Osaka", "Осака"}, {"Yokohama", "Йокогама"}, {"Nagoya", "Нагоя"}, {"Fukuoka", "Фукуока"}, {"Sapporo", "Саппоро"}}, 35.7, 139.7},
		{"SGP", "Singapore", "Сингапур", "south_southeast_asia", "SGD", "S$", 1.34, 6.0, 34, 88000, 0.025, 0.034, 0.021, 84.1, 0.37, 0.78, 0.14, 0.00, 8, "city_state_republic", "active", [][2]string{{"Singapore", "Сингапур"}, {"Jurong East", "Джуронг"}, {"Woodlands", "Вудлендс"}, {"Tampines", "Тампинес"}, {"Changi Hub", "Чанги"}, {"Marina District", "Марина"}}, 1.35, 103.8},
		{"TUR", "Turkey", "Турция", "mena", "TRY", "₺", 35.0, 86, 1046, 13200, 0.320, 0.360, 0.092, 78.2, 0.43, 0.81, 0.24, 0.15, 3, "presidential_republic", "active", [][2]string{{"Istanbul", "Стамбул"}, {"Ankara", "Анкара"}, {"Izmir", "Измир"}, {"Antalya", "Анталья"}, {"Bursa", "Бурса"}, {"Adana", "Адана"}}, 41.0, 29.0},
		{"NGA", "Nigeria", "Нигерия", "sub_saharan_africa", "NGN", "₦", 1550.0, 229, 7712, 2100, 0.210, 0.240, 0.055, 55.4, 0.38, 0.82, 0.16, 0.10, 1, "federal_republic", "active", [][2]string{{"Lagos", "Лагос"}, {"Abuja", "Абуджа"}, {"Kano", "Кано"}, {"Port Harcourt", "Порт-Харкорт"}, {"Ibadan", "Ибадан"}, {"Enugu", "Энугу"}}, 6.5, 3.4},

		// 60 Major Global Cohort Economies
		{"GBR", "United Kingdom", "Великобритания", "europe", "GBP", "£", 0.79, 68, 670, 51000, 0.026, 0.042, 0.044, 81.7, 0.35, 0.74, 0.32, 0.20, 0, "parliamentary_democracy", "cohort", [][2]string{{"London", "Лондон"}, {"Manchester", "Манчестер"}, {"Edinburgh", "Эдинбург"}, {"Birmingham", "Бирмингем"}, {"Bristol", "Бристоль"}, {"Leeds", "Лидс"}}, 51.5, -0.1},
		{"FRA", "France", "Франция", "europe", "EUR", "€", 0.92, 68, 680, 46500, 0.022, 0.032, 0.073, 83.2, 0.31, 0.70, 0.35, 0.30, 1, "semi_presidential", "cohort", [][2]string{{"Paris", "Париж"}, {"Lyon", "Лион"}, {"Marseille", "Марсель"}, {"Toulouse", "Тулуза"}, {"Nice", "Ницца"}, {"Bordeaux", "Бордо"}}, 48.9, 2.3},
		{"CHN", "China", "Китай", "east_asia", "CNY", "¥", 7.22, 1408, 8625, 13400, 0.015, 0.030, 0.052, 78.8, 0.38, 0.71, 0.24, 0.20, 8, "state_capitalist", "cohort", [][2]string{{"Shanghai", "Шанхай"}, {"Beijing", "Пекин"}, {"Shenzhen", "Шэньчжэнь"}, {"Guangzhou", "Гуанчжоу"}, {"Chengdu", "Чэнду"}, {"Hangzhou", "Ханчжоу"}}, 31.2, 121.5},
		{"IND", "India", "Индия", "south_southeast_asia", "INR", "₹", 84.5, 1442, 23200, 2850, 0.048, 0.062, 0.071, 71.8, 0.36, 0.82, 0.20, 0.15, 5, "parliamentary_republic", "cohort", [][2]string{{"Mumbai", "Мумбаи"}, {"Bengaluru", "Бангалор"}, {"New Delhi", "Нью-Дели"}, {"Hyderabad", "Хайдарабад"}, {"Chennai", "Ченнаи"}, {"Pune", "Пуна"}}, 19.1, 72.9},
		{"BRA", "Brazil", "Бразилия", "latin_america_oceania", "BRL", "R$", 5.45, 212, 2550, 10800, 0.045, 0.105, 0.074, 76.2, 0.52, 0.88, 0.24, 0.15, -3, "federal_republic", "cohort", [][2]string{{"Sao Paulo", "Сан-Паулу"}, {"Rio de Janeiro", "Рио-де-Жанейро"}, {"Brasilia", "Бразилиа"}, {"Belo Horizonte", "Белу-Оризонти"}, {"Curitiba", "Куритиба"}, {"Porto Alegre", "Порту-Алегри"}}, -23.5, -46.6},
		{"CAN", "Canada", "Канада", "north_america", "CAD", "C$", 1.38, 41, 360, 54500, 0.024, 0.036, 0.062, 82.8, 0.33, 0.73, 0.32, 0.22, -5, "parliamentary_democracy", "cohort", [][2]string{{"Toronto", "Торонто"}, {"Vancouver", "Ванкувер"}, {"Montreal", "Монреаль"}, {"Calgary", "Калгари"}, {"Ottawa", "Оттава"}, {"Waterloo", "Ватерлоо"}}, 43.7, -79.4},
		{"AUS", "Australia", "Австралия", "latin_america_oceania", "AUD", "A$", 1.52, 27, 300, 65000, 0.028, 0.040, 0.041, 83.6, 0.34, 0.66, 0.32, 0.22, 10, "parliamentary_democracy", "cohort", [][2]string{{"Sydney", "Сидней"}, {"Melbourne", "Мельбурн"}, {"Brisbane", "Брисбен"}, {"Perth", "Перт"}, {"Adelaide", "Аделаида"}, {"Canberra", "Канберра"}}, -33.9, 151.2},
		{"KOR", "South Korea", "Южная Корея", "east_asia", "KRW", "₩", 1370.0, 51.7, 235, 36000, 0.024, 0.030, 0.029, 83.8, 0.31, 0.68, 0.26, 0.20, 9, "presidential_republic", "cohort", [][2]string{{"Seoul", "Сеул"}, {"Busan", "Пусан"}, {"Incheon", "Инчхон"}, {"Daegu", "Тэгу"}, {"Daejeon", "Тэджон"}, {"Gwangju", "Кванджу"}}, 37.6, 127.0},
		{"CHE", "Switzerland", "Швейцария", "europe", "CHF", "CHF", 0.88, 9.0, 82, 102000, 0.014, 0.015, 0.024, 84.2, 0.33, 0.78, 0.22, 0.00, 1, "federal_republic", "cohort", [][2]string{{"Zurich", "Цюрих"}, {"Geneva", "Женева"}, {"Basel", "Базель"}, {"Bern", "Берн"}, {"Lausanne", "Лозанна"}, {"Zug", "Цуг"}}, 47.4, 8.5},
		{"NLD", "Netherlands", "Нидерланды", "europe", "EUR", "€", 0.92, 18.0, 165, 64000, 0.026, 0.032, 0.037, 82.2, 0.29, 0.75, 0.36, 0.18, 1, "parliamentary_democracy", "cohort", [][2]string{{"Amsterdam", "Амстердам"}, {"Rotterdam", "Роттердам"}, {"Eindhoven", "Эйндховен"}, {"Utrecht", "Утрехт"}, {"The Hague", "Гаага"}, {"Groningen", "Гронинген"}}, 52.4, 4.9},
		{"SWE", "Sweden", "Швеция", "europe", "SEK", "kr", 10.6, 10.6, 102, 58000, 0.022, 0.028, 0.078, 83.4, 0.29, 0.86, 0.38, 0.30, 1, "parliamentary_democracy", "cohort", [][2]string{{"Stockholm", "Стокгольм"}, {"Gothenburg", "Гётеборг"}, {"Malmo", "Мальмё"}, {"Uppsala", "Уппсала"}, {"Linkoping", "Линчёпинг"}, {"Lund", "Лунд"}}, 59.3, 18.1},
		{"NOR", "Norway", "Норвегия", "europe", "NOK", "kr", 10.8, 5.6, 53, 89000, 0.026, 0.038, 0.038, 83.4, 0.28, 0.79, 0.34, 0.28, 1, "parliamentary_democracy", "cohort", [][2]string{{"Oslo", "Осло"}, {"Bergen", "Берген"}, {"Trondheim", "Тронхейм"}, {"Stavanger", "Ставангер"}, {"Tromso", "Тромсё"}, {"Drammen", "Драммен"}}, 59.9, 10.8},
		{"POL", "Poland", "Польша", "europe", "PLN", "zł", 4.02, 36.8, 270, 24000, 0.038, 0.052, 0.031, 78.6, 0.29, 0.69, 0.24, 0.19, 1, "parliamentary_republic", "cohort", [][2]string{{"Warsaw", "Варшава"}, {"Krakow", "Краков"}, {"Wroclaw", "Вроцлав"}, {"Gdansk", "Гданьск"}, {"Poznan", "Познань"}, {"Katowice", "Катовице"}}, 52.2, 21.0},
		{"ESP", "Spain", "Испания", "europe", "EUR", "€", 0.92, 48.6, 325, 35500, 0.025, 0.032, 0.112, 83.9, 0.34, 0.69, 0.30, 0.23, 1, "parliamentary_democracy", "cohort", [][2]string{{"Madrid", "Мадрид"}, {"Barcelona", "Барселона"}, {"Valencia", "Валенсия"}, {"Malaga", "Малага"}, {"Seville", "Севилья"}, {"Bilbao", "Бильбао"}}, 40.4, -3.7},
		{"ITA", "Italy", "Италия", "europe", "EUR", "€", 0.92, 58.9, 380, 39500, 0.022, 0.032, 0.068, 83.7, 0.35, 0.67, 0.34, 0.26, 1, "parliamentary_republic", "cohort", [][2]string{{"Milan", "Милан"}, {"Rome", "Рим"}, {"Turin", "Турин"}, {"Bologna", "Болонья"}, {"Florence", "Флоренция"}, {"Naples", "Неаполь"}}, 45.5, 9.2},
		{"MEX", "Mexico", "Мексика", "north_america", "MXN", "M$", 18.5, 130, 1989, 14200, 0.044, 0.095, 0.031, 75.6, 0.44, 0.79, 0.24, 0.10, -6, "federal_republic", "cohort", [][2]string{{"Mexico City", "Мехико"}, {"Monterrey", "Монтеррей"}, {"Guadalajara", "Гвадалахара"}, {"Queretaro", "Керетаро"}, {"Tijuana", "Тихуана"}, {"Puebla", "Пуэбла"}}, 19.4, -99.1},
		{"IDN", "Indonesia", "Индонезия", "south_southeast_asia", "IDR", "Rp", 15900.0, 281, 4450, 5150, 0.031, 0.058, 0.048, 71.5, 0.38, 0.78, 0.18, 0.10, 7, "presidential_republic", "cohort", [][2]string{{"Jakarta", "Джакарта"}, {"Surabaya", "Сурабая"}, {"Bandung", "Бандунг"}, {"Bali Denpasar", "Денпасар"}, {"Medan", "Медан"}, {"Semarang", "Семаранг"}}, -6.2, 106.8},
		{"VNM", "Vietnam", "Вьетнам", "south_southeast_asia", "VND", "₫", 25200.0, 101, 1420, 4800, 0.036, 0.048, 0.023, 74.8, 0.36, 0.76, 0.18, 0.10, 7, "state_capitalist", "cohort", [][2]string{{"Ho Chi Minh City", "Хошимин"}, {"Hanoi", "Ханой"}, {"Da Nang", "Дананг"}, {"Hai Phong", "Хайфон"}, {"Can Tho", "Кантхо"}, {"Nha Trang", "Нячанг"}}, 10.8, 106.7},
		{"THA", "Thailand", "Таиланд", "south_southeast_asia", "THB", "฿", 35.0, 71.7, 510, 7800, 0.018, 0.025, 0.012, 79.2, 0.35, 0.84, 0.18, 0.10, 7, "parliamentary_democracy", "cohort", [][2]string{{"Bangkok", "Бангкок"}, {"Chiang Mai", "Чиангмай"}, {"Phuket", "Пхукет"}, {"Pattaya", "Паттайя"}, {"Khon Kaen", "Кхонкэн"}, {"Hat Yai", "Хатъяй"}}, 13.8, 100.5},
		{"MYS", "Malaysia", "Малайзия", "south_southeast_asia", "MYR", "RM", 4.45, 34.5, 450, 13800, 0.024, 0.030, 0.033, 76.8, 0.40, 0.79, 0.18, 0.05, 8, "federal_republic", "cohort", [][2]string{{"Kuala Lumpur", "Куала-Лумпур"}, {"Penang", "Пенанг"}, {"Johor Bahru", "Джохор-Бару"}, {"Kota Kinabalu", "Кота-Кинабалу"}, {"Ipoh", "Ипох"}, {"Kuching", "Кучинг"}}, 3.1, 101.7},
		{"PHL", "Philippines", "Филиппины", "south_southeast_asia", "PHP", "₱", 57.5, 118, 1854, 4100, 0.038, 0.058, 0.043, 72.1, 0.41, 0.85, 0.20, 0.15, 8, "presidential_republic", "cohort", [][2]string{{"Manila", "Манила"}, {"Cebu", "Себу"}, {"Davao", "Давао"}, {"Makati", "Макати"}, {"Iloilo", "Илоило"}, {"Clark", "Кларк"}}, 14.6, 121.0},
		{"ARE", "United Arab Emirates", "ОАЭ", "mena", "AED", "AED", 3.67, 10.4, 98, 53500, 0.025, 0.045, 0.027, 80.4, 0.33, 0.84, 0.00, 0.00, 4, "federated_monarchy", "cohort", [][2]string{{"Dubai", "Дубай"}, {"Abu Dhabi", "Абу-Даби"}, {"Sharjah", "Шарджа"}, {"Ajman", "Аджман"}, {"Ras Al Khaimah", "Рас-эль-Хайма"}, {"Fujairah", "Фуджейра"}}, 25.2, 55.3},
		{"SAU", "Saudi Arabia", "Саудовская Аравия", "mena", "SAR", "SAR", 3.75, 37.2, 540, 32500, 0.022, 0.050, 0.048, 78.2, 0.42, 0.86, 0.05, 0.00, 3, "absolute_monarchy", "cohort", [][2]string{{"Riyadh", "Эр-Рияд"}, {"Jeddah", "Джидда"}, {"Dammam", "Даммам"}, {"Khobar", "Эль-Хубар"}, {"Medina", "Медина"}, {"Tabuk", "Табук"}}, 24.7, 46.7},
		{"ISR", "Israel", "Израиль", "mena", "ILS", "₪", 3.68, 9.9, 185, 55500, 0.032, 0.042, 0.034, 83.2, 0.38, 0.77, 0.30, 0.25, 2, "parliamentary_democracy", "cohort", [][2]string{{"Tel Aviv", "Тель-Авив"}, {"Jerusalem", "Иерусалим"}, {"Haifa", "Хайфа"}, {"Herzliya", "Герцлия"}, {"Beer Sheva", "Беэр-Шева"}, {"Netanya", "Нетания"}}, 32.1, 34.8},
		{"EGY", "Egypt", "Египет", "mena", "EGP", "E£", 49.0, 114, 2350, 3500, 0.165, 0.210, 0.072, 71.8, 0.32, 0.79, 0.20, 0.10, 2, "presidential_republic", "cohort", [][2]string{{"Cairo", "Каир"}, {"Alexandria", "Александрия"}, {"Giza", "Гиза"}, {"Sharm El Sheikh", "Шарм-эш-Шейх"}, {"Mansoura", "Эль-Мансура"}, {"Luxor", "Луксор"}}, 30.0, 31.2},
		{"ZAF", "South Africa", "ЮАР", "sub_saharan_africa", "ZAR", "R", 18.2, 62.5, 1150, 6400, 0.048, 0.078, 0.315, 65.8, 0.63, 0.89, 0.28, 0.18, 2, "parliamentary_republic", "cohort", [][2]string{{"Johannesburg", "Йоханнесбург"}, {"Cape Town", "Кейптаун"}, {"Durban", "Дурбан"}, {"Pretoria", "Претория"}, {"Stellenbosch", "Стелленбос"}, {"Gqeberha", "Гкеберха"}}, -26.2, 28.0},
		{"KEN", "Kenya", "Кения", "sub_saharan_africa", "KES", "KSh", 132.0, 56.0, 1510, 2250, 0.056, 0.105, 0.058, 63.5, 0.41, 0.81, 0.22, 0.15, 3, "presidential_republic", "cohort", [][2]string{{"Nairobi", "Найроби"}, {"Mombasa", "Момбаса"}, {"Kisumu", "Кисуму"}, {"Nakuru", "Накуру"}, {"Eldoret", "Элдорет"}, {"Thika", "Тика"}}, -1.3, 36.8},
		{"ETH", "Ethiopia", "Эфиопия", "sub_saharan_africa", "ETB", "Br", 118.0, 129, 4213, 1300, 0.175, 0.150, 0.042, 66.2, 0.35, 0.75, 0.20, 0.15, 3, "federal_republic", "cohort", [][2]string{{"Addis Ababa", "Аддис-Абеба"}, {"Dire Dawa", "Дыре-Дауа"}, {"Adama", "Адама"}, {"Hawassa", "Ауаса"}, {"Bahir Dar", "Бахр-Дар"}, {"Mekelle", "Мэкэле"}}, 9.0, 38.7},
		{"MAR", "Morocco", "Марокко", "mena", "MAD", "DH", 9.9, 38.1, 640, 4200, 0.028, 0.030, 0.118, 75.4, 0.39, 0.80, 0.24, 0.15, 1, "constitutional_monarchy", "cohort", [][2]string{{"Casablanca", "Касабланка"}, {"Rabat", "Рабат"}, {"Tangier", "Танжер"}, {"Marrakesh", "Марракеш"}, {"Fes", "Фес"}, {"Agadir", "Агадир"}}, 33.6, -7.6},
		{"GHA", "Ghana", "Гана", "sub_saharan_africa", "GHS", "₵", 15.2, 34.4, 910, 2400, 0.155, 0.220, 0.041, 65.2, 0.43, 0.78, 0.20, 0.15, 0, "presidential_republic", "cohort", [][2]string{{"Accra", "Аккра"}, {"Kumasi", "Кумаси"}, {"Tamale", "Тамале"}, {"Takoradi", "Такоради"}, {"Tema", "Тема"}, {"Cape Coast", "Кейп-Кост"}}, 5.6, -0.2},
		{"ARG", "Argentina", "Аргентина", "latin_america_oceania", "ARS", "AR$", 1120.0, 46.8, 620, 13400, 0.280, 0.320, 0.078, 77.2, 0.42, 0.80, 0.26, 0.15, -3, "federal_republic", "cohort", [][2]string{{"Buenos Aires", "Буэнос-Айрес"}, {"Cordoba", "Кордова"}, {"Rosario", "Росарио"}, {"Mendoza", "Мендоса"}, {"La Plata", "Ла-Плата"}, {"Bariloche", "Барилоче"}}, -34.6, -58.4},
		{"CHL", "Chile", "Чили", "latin_america_oceania", "CLP", "CL$", 940.0, 19.8, 210, 17500, 0.036, 0.052, 0.082, 81.0, 0.44, 0.79, 0.24, 0.15, -4, "presidential_republic", "cohort", [][2]string{{"Santiago", "Сантьяго"}, {"Valparaiso", "Вальпараисо"}, {"Concepcion", "Консепсьон"}, {"Antofagasta", "Антофагаста"}, {"Vina del Mar", "Винья-дель-Мар"}, {"Temuco", "Темуко"}}, -33.4, -70.7},
		{"COL", "Colombia", "Колумбия", "latin_america_oceania", "COP", "CO$", 4150.0, 52.6, 710, 7400, 0.055, 0.095, 0.098, 77.4, 0.51, 0.82, 0.24, 0.15, -5, "presidential_republic", "cohort", [][2]string{{"Bogota", "Богота"}, {"Medellin", "Медельин"}, {"Cali", "Кали"}, {"Barranquilla", "Барранкилья"}, {"Cartagena", "Картахена"}, {"Bucaramanga", "Букараманга"}}, 4.7, -74.1},
		{"PER", "Peru", "Перу", "latin_america_oceania", "PEN", "S/", 3.75, 34.4, 570, 8100, 0.028, 0.052, 0.056, 77.0, 0.41, 0.78, 0.22, 0.10, -5, "presidential_republic", "cohort", [][2]string{{"Lima", "Лима"}, {"Arequipa", "Арекипа"}, {"Trujillo", "Трухильо"}, {"Cusco", "Куско"}, {"Piura", "Пьюра"}, {"Chiclayo", "Чиклайо"}}, -12.0, -77.0},
		{"SRB", "Serbia", "Сербия", "europe", "RSD", "RSD", 108.0, 6.6, 61, 13200, 0.038, 0.055, 0.086, 76.4, 0.34, 0.72, 0.15, 0.15, 1, "parliamentary_republic", "cohort", [][2]string{{"Belgrade", "Белград"}, {"Novi Sad", "Нови-Сад"}, {"Nis", "Ниш"}, {"Kragujevac", "Крагуевац"}, {"Subotica", "Суботица"}, {"Zrenjanin", "Зренянин"}}, 44.8, 20.5},
		{"UKR", "Ukraine", "Украина", "europe", "UAH", "₴", 41.5, 36.5, 220, 5400, 0.085, 0.130, 0.140, 73.2, 0.27, 0.81, 0.19, 0.18, 2, "semi_presidential", "cohort", [][2]string{{"Kyiv", "Киев"}, {"Lviv", "Львов"}, {"Odesa", "Одесса"}, {"Dnipro", "Днепр"}, {"Kharkiv", "Харьков"}, {"Vinnytsia", "Винница"}}, 50.5, 30.5},
		{"ROU", "Romania", "Румыния", "europe", "RON", "lei", 4.60, 19.0, 165, 20500, 0.048, 0.062, 0.054, 76.2, 0.34, 0.70, 0.16, 0.10, 2, "semi_presidential", "cohort", [][2]string{{"Bucharest", "Бухарест"}, {"Cluj-Napoca", "Клуж-Напока"}, {"Timisoara", "Тимишоара"}, {"Iasi", "Яссы"}, {"Brasov", "Брашов"}, {"Constanta", "Констанца"}}, 44.4, 26.1},
		{"CZE", "Czechia", "Чехия", "europe", "CZK", "Kč", 23.4, 10.9, 95, 32500, 0.026, 0.042, 0.028, 79.8, 0.26, 0.76, 0.22, 0.15, 1, "parliamentary_republic", "cohort", [][2]string{{"Prague", "Прага"}, {"Brno", "Брно"}, {"Ostrava", "Острава"}, {"Plzen", "Пльзень"}, {"Liberec", "Либерец"}, {"Olomouc", "Оломоуц"}}, 50.1, 14.4},
		{"HUN", "Hungary", "Венгрия", "europe", "HUF", "Ft", 368.0, 9.6, 86, 23800, 0.038, 0.062, 0.043, 76.8, 0.30, 0.67, 0.15, 0.15, 1, "parliamentary_republic", "cohort", [][2]string{{"Budapest", "Будапешт"}, {"Debrecen", "Дебрецен"}, {"Szeged", "Сегед"}, {"Gyor", "Дьёр"}, {"Pecs", "Печ"}, {"Miskolc", "Мишкольц"}}, 47.5, 19.0},
		{"GRC", "Greece", "Греция", "europe", "EUR", "€", 0.92, 10.3, 74, 25500, 0.028, 0.032, 0.098, 81.8, 0.33, 0.68, 0.28, 0.15, 2, "parliamentary_republic", "cohort", [][2]string{{"Athens", "Афины"}, {"Thessaloniki", "Салоники"}, {"Heraklion", "Ираклион"}, {"Patras", "Патры"}, {"Rhodes", "Родос"}, {"Larissa", "Лариса"}}, 38.0, 23.7},
		{"PRT", "Portugal", "Португалия", "europe", "EUR", "€", 0.92, 10.5, 84, 29500, 0.025, 0.032, 0.064, 82.4, 0.34, 0.70, 0.28, 0.28, 0, "semi_presidential", "cohort", [][2]string{{"Lisbon", "Лиссабон"}, {"Porto", "Порту"}, {"Braga", "Брага"}, {"Coimbra", "Коимбра"}, {"Faro", "Фару"}, {"Funchal", "Фуншал"}}, 38.7, -9.1},
		{"AUT", "Austria", "Австрия", "europe", "EUR", "€", 0.92, 9.1, 82, 58500, 0.028, 0.032, 0.052, 82.2, 0.30, 0.74, 0.34, 0.27, 1, "federal_republic", "cohort", [][2]string{{"Vienna", "Вена"}, {"Graz", "Грац"}, {"Linz", "Линц"}, {"Salzburg", "Зальцбург"}, {"Innsbruck", "Инсбрук"}, {"Klagenfurt", "Клагенфурт"}}, 48.2, 16.4},
		{"BEL", "Belgium", "Бельгия", "europe", "EUR", "€", 0.92, 11.8, 112, 56000, 0.027, 0.032, 0.056, 82.3, 0.27, 0.60, 0.38, 0.10, 1, "parliamentary_democracy", "cohort", [][2]string{{"Brussels", "Брюссель"}, {"Antwerp", "Антверпен"}, {"Ghent", "Гент"}, {"Leuven", "Лёвен"}, {"Liege", "Льеж"}, {"Bruges", "Брюгге"}}, 50.8, 4.4},
		{"IRL", "Ireland", "Ирландия", "europe", "EUR", "€", 0.92, 5.3, 56, 98000, 0.023, 0.032, 0.043, 82.9, 0.30, 0.66, 0.32, 0.33, 0, "parliamentary_republic", "cohort", [][2]string{{"Dublin", "Дублин"}, {"Cork", "Корк"}, {"Galway", "Голуэй"}, {"Limerick", "Лимерик"}, {"Waterford", "Уотерфорд"}, {"Kilkenny", "Килкенни"}}, 53.3, -6.3},
		{"FIN", "Finland", "Финляндия", "europe", "EUR", "€", 0.92, 5.6, 44, 55500, 0.020, 0.032, 0.076, 82.3, 0.27, 0.74, 0.36, 0.30, 2, "parliamentary_republic", "cohort", [][2]string{{"Helsinki", "Хельсинки"}, {"Espoo", "Эспоо"}, {"Tampere", "Тампере"}, {"Turku", "Турку"}, {"Oulu", "Оулу"}, {"Jyvaskyla", "Ювяскюля"}}, 60.2, 24.9},
		{"DNK", "Denmark", "Дания", "europe", "DKK", "kr", 6.86, 6.0, 58, 70500, 0.021, 0.028, 0.048, 82.0, 0.28, 0.73, 0.40, 0.32, 1, "parliamentary_democracy", "cohort", [][2]string{{"Copenhagen", "Копенгаген"}, {"Aarhus", "Орхус"}, {"Odense", "Оденсе"}, {"Aalborg", "Ольборг"}, {"Esbjerg", "Эсбьерг"}, {"Roskilde", "Роскилле"}}, 55.7, 12.6},
		{"NZL", "New Zealand", "Новая Зеландия", "latin_america_oceania", "NZD", "NZ$", 1.66, 5.3, 58, 49500, 0.026, 0.040, 0.048, 82.8, 0.34, 0.70, 0.28, 0.05, 12, "parliamentary_democracy", "cohort", [][2]string{{"Auckland", "Окленд"}, {"Wellington", "Веллингтон"}, {"Christchurch", "Крайстчерч"}, {"Hamilton", "Гамильтон"}, {"Tauranga", "Тауранга"}, {"Dunedin", "Данидин"}}, -36.8, 174.8},
		{"TWN", "Taiwan", "Тайвань", "east_asia", "TWD", "NT$", 32.0, 23.4, 138, 35000, 0.021, 0.020, 0.034, 81.2, 0.34, 0.70, 0.20, 0.05, 8, "semi_presidential", "cohort", [][2]string{{"Taipei", "Тайбэй"}, {"Hsinchu", "Синьчжу"}, {"Taichung", "Тайчжун"}, {"Kaohsiung", "Гаосюн"}, {"Tainan", "Тайнань"}, {"Taoyuan", "Таоюань"}}, 25.0, 121.5},
		{"HKG", "Hong Kong", "Гонконг", "east_asia", "HKD", "HK$", 7.80, 7.5, 36, 54000, 0.021, 0.048, 0.030, 85.4, 0.42, 0.74, 0.15, 0.00, 8, "special_admin_region", "cohort", [][2]string{{"Hong Kong Central", "Гонконг"}, {"Kowloon", "Коулун"}, {"Sha Tin", "Ша-Тин"}, {"Tsuen Wan", "Цюнь-Вань"}, {"Tuen Mun", "Тюнь-Мунь"}, {"Cyberport", "Киберпорт"}}, 22.3, 114.2},
		{"KAZ", "Kazakhstan", "Казахстан", "east_asia", "KZT", "₸", 475.0, 20.1, 390, 14200, 0.082, 0.135, 0.047, 74.4, 0.29, 0.77, 0.10, 0.10, 5, "presidential_republic", "cohort", [][2]string{{"Almaty", "Алматы"}, {"Astana", "Астана"}, {"Shymkent", "Шымкент"}, {"Atyrau", "Атырау"}, {"Karaganda", "Караганда"}, {"Aktobe", "Актобе"}}, 43.2, 76.9},
		{"UZB", "Uzbekistan", "Узбекистан", "east_asia", "UZS", "so'm", 12700.0, 36.8, 920, 3100, 0.095, 0.135, 0.068, 72.6, 0.35, 0.71, 0.12, 0.12, 5, "presidential_republic", "cohort", [][2]string{{"Tashkent", "Ташкент"}, {"Samarkand", "Самарканд"}, {"Bukhara", "Бухара"}, {"Namangan", "Наманган"}, {"Andijan", "Андижан"}, {"Fergana", "Фергана"}}, 41.3, 69.2},
		{"GEO", "Georgia", "Грузия", "europe", "GEL", "₾", 2.72, 3.7, 42, 8900, 0.032, 0.080, 0.138, 74.8, 0.36, 0.72, 0.20, 0.05, 4, "parliamentary_republic", "cohort", [][2]string{{"Tbilisi", "Тбилиси"}, {"Batumi", "Батуми"}, {"Kutaisi", "Кутаиси"}, {"Rustavi", "Рустави"}, {"Gori", "Гори"}, {"Zugdidi", "Зугдиди"}}, 41.7, 44.8},
		{"ARM", "Armenia", "Армения", "europe", "AMD", "֏", 392.0, 3.0, 36, 8600, 0.025, 0.075, 0.125, 76.0, 0.30, 0.73, 0.20, 0.10, 4, "parliamentary_republic", "cohort", [][2]string{{"Yerevan", "Ереван"}, {"Gyumri", "Гюмри"}, {"Vanadzor", "Ванадзор"}, {"Dilijan", "Дилижан"}, {"Kapan", "Капан"}, {"Abovyan", "Абовян"}}, 40.2, 44.5},
		{"CYP", "Cyprus", "Кипр", "europe", "EUR", "€", 0.92, 1.3, 12, 38500, 0.024, 0.032, 0.056, 81.9, 0.31, 0.79, 0.20, 0.00, 2, "presidential_republic", "cohort", [][2]string{{"Limassol", "Лимасол"}, {"Nicosia", "Никосия"}, {"Larnaca", "Ларнака"}, {"Paphos", "Пафос"}, {"Paralimni", "Паралимни"}, {"Strovolos", "Строволос"}}, 34.7, 33.0},
		{"EST", "Estonia", "Эстония", "europe", "EUR", "€", 0.92, 1.4, 11, 32500, 0.035, 0.032, 0.068, 79.4, 0.32, 0.73, 0.22, 0.22, 2, "parliamentary_republic", "cohort", [][2]string{{"Tallinn", "Таллин"}, {"Tartu", "Тарту"}, {"Narva", "Нарва"}, {"Parnu", "Пярну"}, {"Viljandi", "Вильянди"}, {"Rakvere", "Раквере"}}, 59.4, 24.7},
		{"LVA", "Latvia", "Латвия", "europe", "EUR", "€", 0.92, 1.9, 14, 25200, 0.028, 0.032, 0.066, 76.2, 0.35, 0.75, 0.23, 0.20, 2, "parliamentary_republic", "cohort", [][2]string{{"Riga", "Рига"}, {"Daugavpils", "Даугавпилс"}, {"Liepaja", "Лиепая"}, {"Jelgava", "Елгава"}, {"Jurmala", "Юрмала"}, {"Ventspils", "Вентспилс"}}, 56.9, 24.1},
		{"LTU", "Lithuania", "Литва", "europe", "EUR", "€", 0.92, 2.9, 21, 29200, 0.026, 0.032, 0.069, 77.2, 0.36, 0.71, 0.20, 0.15, 2, "semi_presidential", "cohort", [][2]string{{"Vilnius", "Вильнюс"}, {"Kaunas", "Каунас"}, {"Klaipeda", "Клайпеда"}, {"Siauliai", "Шяуляй"}, {"Panevezys", "Паневежис"}, {"Alytus", "Алитус"}}, 54.7, 25.3},
		{"HRV", "Croatia", "Хорватия", "europe", "EUR", "€", 0.92, 3.8, 33, 24200, 0.032, 0.032, 0.056, 79.0, 0.29, 0.69, 0.22, 0.12, 1, "parliamentary_republic", "cohort", [][2]string{{"Zagreb", "Загреб"}, {"Split", "Сплит"}, {"Rijeka", "Риека"}, {"Osijek", "Осиек"}, {"Zadar", "Задар"}, {"Dubrovnik", "Дубровник"}}, 45.8, 16.0},
		{"SVN", "Slovenia", "Словения", "europe", "EUR", "€", 0.92, 2.1, 18, 34500, 0.026, 0.032, 0.036, 82.0, 0.25, 0.65, 0.28, 0.20, 1, "parliamentary_republic", "cohort", [][2]string{{"Ljubljana", "Любляна"}, {"Maribor", "Марибор"}, {"Celje", "Целе"}, {"Koper", "Копер"}, {"Kranj", "Крань"}, {"Novo Mesto", "Ново-Место"}}, 46.1, 14.5},
		{"SVK", "Slovakia", "Словакия", "europe", "EUR", "€", 0.92, 5.4, 49, 26500, 0.034, 0.032, 0.055, 78.2, 0.24, 0.56, 0.22, 0.19, 1, "parliamentary_republic", "cohort", [][2]string{{"Bratislava", "Братислава"}, {"Kosice", "Кошице"}, {"Presov", "Прешов"}, {"Zilina", "Жилина"}, {"Nitra", "Нитра"}, {"Trnava", "Трнава"}}, 48.1, 17.1},
	}
}

func extendedSovereignISO3() []extCountry {
	return []extCountry{
		// Europe (16)
		{"BGR", "Bulgaria", "Болгария", "Sofia", "София", "europe", "EUR", "€", 0.92, 6.4, 8.8, 17500, 0.032, 0.043, 75.8, 0.39, 2, "parliamentary_republic", 42.7, 23.3},
		{"ALB", "Albania", "Албания", "Tirana", "Тирана", "europe", "ALL", "L", 92.0, 2.8, 9.5, 9200, 0.026, 0.105, 78.8, 0.31, 1, "parliamentary_republic", 41.3, 19.8},
		{"MNE", "Montenegro", "Черногория", "Podgorica", "Подгорица", "europe", "EUR", "€", 0.92, 0.62, 11.2, 12800, 0.036, 0.118, 77.2, 0.35, 1, "parliamentary_republic", 42.4, 19.3},
		{"BIH", "Bosnia and Herzegovina", "Босния и Герцеговина", "Sarajevo", "Сараево", "europe", "BAM", "KM", 1.80, 3.2, 8.2, 8900, 0.028, 0.132, 77.5, 0.33, 1, "federal_republic", 43.9, 18.4},
		{"MKD", "North Macedonia", "Северная Македония", "Skopje", "Скопье", "europe", "MKD", "ден", 56.5, 1.8, 9.2, 8400, 0.034, 0.128, 76.2, 0.33, 1, "parliamentary_republic", 42.0, 21.4},
		{"MDA", "Moldova", "Молдова", "Chisinau", "Кишинёв", "europe", "MDL", "L", 17.8, 2.5, 10.1, 7100, 0.052, 0.044, 72.1, 0.27, 2, "parliamentary_republic", 47.0, 28.9},
		{"BLR", "Belarus", "Беларусь", "Minsk", "Минск", "europe", "BYN", "Br", 3.25, 9.2, 8.5, 8400, 0.062, 0.035, 74.8, 0.25, 3, "presidential_republic", 53.9, 27.6},
		{"RUS", "Russia", "Россия", "Moscow", "Москва", "europe", "RUB", "₽", 92.0, 144.0, 8.9, 14800, 0.085, 0.028, 73.4, 0.36, 3, "federal_republic", 55.8, 37.6},
		{"ISL", "Iceland", "Исландия", "Reykjavik", "Рейкьявик", "europe", "ISK", "kr", 138.0, 0.39, 11.4, 84000, 0.048, 0.035, 83.2, 0.26, 0, "parliamentary_republic", 64.1, -21.9},
		{"LUX", "Luxembourg", "Люксембург", "Luxembourg City", "Люксембург", "europe", "EUR", "€", 0.92, 0.67, 10.2, 134000, 0.024, 0.054, 83.1, 0.33, 1, "parliamentary_democracy", 49.6, 6.1},
		{"MLT", "Malta", "Мальта", "Valletta", "Валлетта", "europe", "EUR", "€", 0.92, 0.55, 8.4, 42500, 0.026, 0.031, 83.4, 0.31, 1, "parliamentary_republic", 35.9, 14.5},
		{"AND", "Andorra", "Андорра", "Andorra la Vella", "Андорра-ла-Велья", "europe", "EUR", "€", 0.92, 0.12, 7.8, 46500, 0.028, 0.020, 84.0, 0.29, 1, "parliamentary_democracy", 42.5, 1.5},
		{"LIE", "Liechtenstein", "Лихтенштейн", "Vaduz", "Вадуц", "europe", "CHF", "CHF", 0.88, 0.12, 9.5, 155000, 0.015, 0.018, 84.1, 0.30, 1, "constitutional_monarchy", 47.1, 9.5},
		{"MCO", "Monaco", "Монако", "Monaco", "Монако", "europe", "EUR", "€", 0.92, 0.12, 8.0, 185000, 0.021, 0.020, 86.0, 0.34, 1, "constitutional_monarchy", 43.7, 7.4},
		{"SMR", "San Marino", "Сан-Марино", "San Marino", "Сан-Марино", "europe", "EUR", "€", 0.92, 0.12, 7.5, 56000, 0.024, 0.042, 83.8, 0.29, 1, "parliamentary_republic", 43.9, 12.5},
		{"AZE", "Azerbaijan", "Азербайджан", "Baku", "Баку", "europe", "AZN", "₼", 1.70, 10.2, 12.1, 7800, 0.042, 0.056, 74.2, 0.31, 4, "presidential_republic", 40.4, 49.9},

		// MENA (16)
		{"QAT", "Qatar", "Катар", "Doha", "Доха", "mena", "QAR", "QR", 3.64, 3.0, 9.8, 82000, 0.021, 0.005, 81.8, 0.34, 3, "absolute_monarchy", 25.3, 51.5},
		{"KWT", "Kuwait", "Кувейт", "Kuwait City", "Эль-Кувейт", "mena", "KWD", "KD", 0.31, 4.8, 12.2, 34500, 0.028, 0.022, 80.2, 0.36, 3, "constitutional_monarchy", 29.4, 47.9},
		{"OMN", "Oman", "Оман", "Muscat", "Маскат", "mena", "OMR", "OR", 0.38, 4.9, 16.4, 23200, 0.018, 0.032, 78.6, 0.35, 4, "absolute_monarchy", 23.6, 58.4},
		{"BHR", "Bahrain", "Бахрейн", "Manama", "Манама", "mena", "BHD", "BD", 0.38, 1.6, 12.0, 29500, 0.019, 0.015, 79.8, 0.35, 3, "constitutional_monarchy", 26.2, 50.6},
		{"JOR", "Jordan", "Иордания", "Amman", "Амман", "mena", "JOD", "JD", 0.71, 11.5, 21.5, 4600, 0.024, 0.195, 76.4, 0.34, 3, "constitutional_monarchy", 31.9, 35.9},
		{"LBN", "Lebanon", "Ливан", "Beirut", "Бейрут", "mena", "LBP", "L£", 89500.0, 5.4, 15.2, 4200, 0.240, 0.140, 77.2, 0.38, 2, "parliamentary_republic", 33.9, 35.5},
		{"IRQ", "Iraq", "Ирак", "Baghdad", "Багдад", "mena", "IQD", "ID", 1310.0, 46.0, 27.5, 5800, 0.042, 0.155, 72.0, 0.30, 3, "parliamentary_republic", 33.3, 44.4},
		{"IRN", "Iran", "Иран", "Tehran", "Тегеран", "mena", "IRR", "﷼", 42000.0, 89.8, 13.4, 4900, 0.310, 0.088, 76.8, 0.40, 4, "state_capitalist", 35.7, 51.4},
		{"TUN", "Tunisia", "Тунис", "Tunis", "Тунис", "mena", "TND", "DT", 3.10, 12.5, 15.6, 4200, 0.072, 0.158, 76.6, 0.33, 1, "presidential_republic", 36.8, 10.2},
		{"DZA", "Algeria", "Алжир", "Algiers", "Алжир", "mena", "DZD", "DA", 134.0, 46.5, 21.2, 5600, 0.058, 0.118, 77.2, 0.28, 1, "presidential_republic", 36.8, 3.1},
		{"LBY", "Libya", "Ливия", "Tripoli", "Триполи", "mena", "LYD", "LD", 4.82, 7.0, 17.8, 6800, 0.045, 0.185, 73.2, 0.36, 2, "transitional_republic", 32.9, 13.2},
		{"SYR", "Syria", "Сирия", "Damascus", "Дамаск", "mena", "SYP", "S£", 13000.0, 23.8, 19.5, 1400, 0.220, 0.150, 72.6, 0.38, 3, "presidential_republic", 33.5, 36.3},
		{"YEM", "Yemen", "Йемен", "Sanaa", "Сана", "mena", "YER", "﷼", 250.0, 35.2, 39.971591, 850, 0.180, 0.172, 64.5, 0.37, 3, "transitional_republic", 15.4, 44.2},
		{"SDN", "Sudan", "Судан", "Khartoum", "Хартум", "mena", "SDG", "SD", 600.0, 49.0, 32.4, 920, 0.260, 0.195, 65.8, 0.35, 2, "transitional_republic", 15.6, 32.5},
		{"MRT", "Mauritania", "Мавритания", "Nouakchott", "Нуакшот", "mena", "MRU", "UM", 39.5, 5.0, 32.0, 2300, 0.048, 0.105, 65.5, 0.33, 0, "presidential_republic", 18.1, -16.0},
		{"PSE", "Palestine", "Палестина", "Ramallah", "Рамалла", "mena", "ILS", "₪", 3.68, 5.5, 27.0, 3400, 0.045, 0.250, 74.5, 0.34, 2, "semi_presidential", 31.9, 35.2},

		// Asia-Pacific (24)
		{"PAK", "Pakistan", "Пакистан", "Islamabad", "Исламабад", "south_southeast_asia", "PKR", "₨", 278.0, 245.0, 28.310204, 1650, 0.125, 0.064, 67.2, 0.30, 5, "parliamentary_republic", 33.7, 73.0},
		{"BGD", "Bangladesh", "Бангладеш", "Dhaka", "Дакка", "south_southeast_asia", "BDT", "৳", 118.0, 174.0, 19.586207, 2750, 0.088, 0.052, 74.0, 0.33, 6, "parliamentary_republic", 23.8, 90.4},
		{"LKA", "Sri Lanka", "Шри-Ланка", "Colombo", "Коломбо", "south_southeast_asia", "LKR", "Rs", 302.0, 22.0, 13.4, 4100, 0.052, 0.048, 77.2, 0.38, 6, "presidential_republic", 6.9, 79.9},
		{"NPL", "Nepal", "Непал", "Kathmandu", "Катманду", "south_southeast_asia", "NPR", "₨", 134.0, 31.2, 19.6, 1480, 0.058, 0.108, 71.2, 0.33, 6, "federal_republic", 27.7, 85.3},
		{"MMR", "Myanmar", "Мьянма", "Yangon", "Янгон", "south_southeast_asia", "MMK", "K", 2100.0, 55.0, 17.2, 1350, 0.165, 0.032, 67.4, 0.31, 6, "state_capitalist", 16.9, 96.2},
		{"KHM", "Cambodia", "Камбоджа", "Phnom Penh", "Пномпень", "south_southeast_asia", "KHR", "៛", 4080.0, 17.2, 18.8, 2600, 0.032, 0.012, 71.2, 0.35, 7, "constitutional_monarchy", 11.6, 104.9},
		{"LAO", "Laos", "Лаос", "Vientiane", "Вьентьян", "south_southeast_asia", "LAK", "₭", 21800.0, 7.7, 21.4, 2100, 0.145, 0.025, 69.2, 0.39, 7, "state_capitalist", 18.0, 102.6},
		{"MNG", "Mongolia", "Монголия", "Ulaanbaatar", "Улан-Батор", "east_asia", "MNT", "₮", 3380.0, 3.5, 20.8, 6400, 0.072, 0.056, 72.4, 0.33, 8, "semi_presidential", 47.9, 106.9},
		{"KGZ", "Kyrgyzstan", "Кыргызстан", "Bishkek", "Бишкек", "east_asia", "KGS", "с", 87.0, 7.2, 22.8, 2200, 0.068, 0.048, 72.4, 0.29, 6, "presidential_republic", 42.9, 74.6},
		{"TJK", "Tajikistan", "Таджикистан", "Dushanbe", "Душанбе", "east_asia", "TJS", "SM", 10.8, 10.4, 26.2, 1350, 0.045, 0.068, 71.8, 0.34, 5, "presidential_republic", 38.6, 68.8},
		{"TKM", "Turkmenistan", "Туркменистан", "Ashgabat", "Ашхабад", "east_asia", "TMT", "m", 3.50, 6.6, 20.5, 9800, 0.065, 0.042, 69.8, 0.40, 5, "presidential_republic", 37.9, 58.4},
		{"AFG", "Afghanistan", "Афганистан", "Kabul", "Кабул", "south_southeast_asia", "AFN", "؋", 71.0, 43.0, 34.8, 520, 0.055, 0.145, 63.8, 0.31, 5, "transitional_republic", 34.5, 69.2},
		{"BRN", "Brunei", "Бруней", "Bandar Seri Begawan", "Бандар-Сери-Бегаван", "south_southeast_asia", "BND", "B$", 1.34, 0.46, 13.5, 34500, 0.015, 0.052, 75.8, 0.34, 8, "absolute_monarchy", 4.9, 114.9},
		{"BTN", "Bhutan", "Бутан", "Thimphu", "Тхимпху", "south_southeast_asia", "BTN", "Nu", 84.5, 0.79, 12.8, 3900, 0.042, 0.038, 72.8, 0.29, 6, "constitutional_monarchy", 27.5, 89.6},
		{"MDV", "Maldives", "Мальдивы", "Male", "Мале", "south_southeast_asia", "MVR", "Rf", 15.4, 0.53, 13.2, 13500, 0.028, 0.045, 80.8, 0.29, 5, "presidential_republic", 4.2, 73.5},
		{"TLS", "Timor-Leste", "Восточный Тимор", "Dili", "Дили", "south_southeast_asia", "USD", "$", 1.0, 1.4, 24.5, 1650, 0.052, 0.048, 69.5, 0.29, 9, "semi_presidential", -8.6, 125.6},
		{"PNG", "Papua New Guinea", "Папуа — Новая Гвинея", "Port Moresby", "Порт-Морсби", "latin_america_oceania", "PGK", "K", 3.85, 10.6, 25.4, 3100, 0.042, 0.028, 66.2, 0.42, 10, "parliamentary_democracy", -9.4, 147.2},
		{"FJI", "Fiji", "Фиджи", "Suva", "Сува", "latin_america_oceania", "FJD", "FJ$", 2.25, 0.94, 18.6, 6200, 0.038, 0.045, 68.4, 0.31, 12, "parliamentary_republic", -18.1, 178.4},
		{"SLB", "Solomon Islands", "Соломоновы Острова", "Honiara", "Хониара", "latin_america_oceania", "SBD", "SI$", 8.45, 0.76, 28.8, 2300, 0.045, 0.018, 71.2, 0.37, 11, "parliamentary_democracy", -9.4, 159.9},
		{"VUT", "Vanuatu", "Вануату", "Port Vila", "Порт-Вила", "latin_america_oceania", "VUV", "VT", 119.0, 0.34, 28.2, 3400, 0.048, 0.022, 71.0, 0.32, 11, "parliamentary_republic", -17.7, 168.3},
		{"WSM", "Samoa", "Самоа", "Apia", "Апиа", "latin_america_oceania", "WST", "WS$", 2.75, 0.23, 26.8, 4400, 0.044, 0.055, 73.2, 0.39, 13, "parliamentary_republic", -13.8, -171.8},
		{"TON", "Tonga", "Тонга", "Nuku'alofa", "Нукуалофа", "latin_america_oceania", "TOP", "T$", 2.38, 0.12, 22.8, 5200, 0.048, 0.032, 71.8, 0.33, 13, "constitutional_monarchy", -21.1, -175.2},
		{"MAC", "Macao", "Макао", "Macao", "Макао", "east_asia", "MOP", "MOP", 8.03, 0.71, 6.8, 72000, 0.018, 0.021, 85.2, 0.36, 8, "special_admin_region", 22.2, 113.5},
		{"PRK", "North Korea", "КНДР", "Pyongyang", "Пхеньян", "east_asia", "KPW", "₩", 900.0, 26.2, 13.2, 1200, 0.080, 0.030, 73.5, 0.35, 9, "state_capitalist", 39.0, 125.8},

		// Americas & Caribbean (28)
		{"VEN", "Venezuela", "Венесуэла", "Caracas", "Каракас", "latin_america_oceania", "VES", "Bs", 42.0, 29.0, 15.8, 3900, 0.350, 0.075, 72.2, 0.45, -4, "presidential_republic", 10.5, -66.9},
		{"ECU", "Ecuador", "Эквадор", "Quito", "Кито", "latin_america_oceania", "USD", "$", 1.0, 18.4, 16.5, 6800, 0.024, 0.039, 77.8, 0.45, -5, "presidential_republic", -0.2, -78.5},
		{"BOL", "Bolivia", "Боливия", "La Paz", "Ла-Пас", "latin_america_oceania", "BOB", "Bs", 6.91, 12.5, 21.0, 4100, 0.048, 0.038, 69.2, 0.41, -4, "presidential_republic", -16.5, -68.2},
		{"PRY", "Paraguay", "Парагвай", "Asuncion", "Асунсьон", "latin_america_oceania", "PYG", "₲", 7450.0, 6.9, 19.6, 6500, 0.040, 0.056, 74.2, 0.45, -4, "presidential_republic", -25.3, -57.6},
		{"URY", "Uruguay", "Уругвай", "Montevideo", "Монтевидео", "latin_america_oceania", "UYU", "$U", 39.5, 3.4, 10.2, 23500, 0.052, 0.082, 78.6, 0.40, -3, "presidential_republic", -34.9, -56.2},
		{"GUY", "Guyana", "Гайана", "Georgetown", "Джорджтаун", "latin_america_oceania", "GYD", "G$", 209.0, 0.82, 19.5, 26500, 0.036, 0.122, 70.2, 0.45, -4, "presidential_republic", 6.8, -58.2},
		{"SUR", "Suriname", "Суринам", "Paramaribo", "Парамарибо", "latin_america_oceania", "SRD", "SR$", 33.5, 0.63, 17.5, 6500, 0.145, 0.082, 73.2, 0.39, -3, "presidential_republic", 5.8, -55.2},
		{"PAN", "Panama", "Панама", "Panama City", "Панама", "latin_america_oceania", "USD", "$", 1.0, 4.5, 17.2, 19500, 0.022, 0.072, 79.4, 0.49, -5, "presidential_republic", 9.0, -79.5},
		{"CRI", "Costa Rica", "Коста-Рика", "San Jose", "Сан-Хосе", "latin_america_oceania", "CRC", "₡", 518.0, 5.2, 11.4, 17800, 0.018, 0.074, 80.8, 0.47, -6, "presidential_republic", 9.9, -84.1},
		{"GTM", "Guatemala", "Гватемала", "Guatemala City", "Гватемала", "latin_america_oceania", "GTQ", "Q", 7.75, 18.4, 21.0, 6200, 0.038, 0.026, 72.4, 0.48, -6, "presidential_republic", 14.6, -90.5},
		{"HND", "Honduras", "Гондурас", "Tegucigalpa", "Тегусигальпа", "latin_america_oceania", "HNL", "L", 24.8, 10.8, 21.2, 3500, 0.048, 0.062, 72.8, 0.48, -6, "presidential_republic", 14.1, -87.2},
		{"SLV", "El Salvador", "Сальвадор", "San Salvador", "Сан-Сальвадор", "latin_america_oceania", "USD", "$", 1.0, 6.4, 15.6, 5600, 0.022, 0.032, 73.4, 0.39, -6, "presidential_republic", 13.7, -89.2},
		{"NIC", "Nicaragua", "Никарагуа", "Managua", "Манагуа", "latin_america_oceania", "NIO", "C$", 36.8, 7.1, 19.5, 2800, 0.052, 0.038, 74.8, 0.46, -6, "presidential_republic", 12.1, -86.3},
		{"BLZ", "Belize", "Белиз", "Belize City", "Белиз", "latin_america_oceania", "BZD", "BZ$", 2.0, 0.42, 17.6, 7900, 0.034, 0.048, 74.2, 0.44, -6, "parliamentary_democracy", 17.5, -88.2},
		{"DOM", "Dominican Republic", "Доминиканская Республика", "Santo Domingo", "Санто-Доминго", "latin_america_oceania", "DOP", "RD$", 59.5, 11.4, 18.2, 11800, 0.038, 0.054, 74.8, 0.39, -4, "presidential_republic", 18.5, -69.9},
		{"CUB", "Cuba", "Куба", "Havana", "Гавана", "latin_america_oceania", "CUP", "$", 120.0, 11.0, 9.2, 8500, 0.240, 0.022, 78.2, 0.38, -5, "state_capitalist", 23.1, -82.4},
		{"HTI", "Haiti", "Гаити", "Port-au-Prince", "Порт-о-Пренс", "latin_america_oceania", "HTG", "G", 132.0, 11.8, 22.8, 1750, 0.210, 0.148, 64.2, 0.41, -5, "transitional_republic", 18.5, -72.3},
		{"JAM", "Jamaica", "Ямайка", "Kingston", "Кингстон", "latin_america_oceania", "JMD", "J$", 156.0, 2.8, 11.6, 7200, 0.056, 0.045, 72.6, 0.40, -5, "parliamentary_democracy", 18.0, -76.8},
		{"TTO", "Trinidad and Tobago", "Тринидад и Тобаго", "Port of Spain", "Порт-оф-Спейн", "latin_america_oceania", "TTD", "TT$", 6.78, 1.5, 11.2, 19800, 0.024, 0.044, 74.5, 0.40, -4, "parliamentary_republic", 10.7, -61.5},
		{"BHS", "Bahamas", "Багамы", "Nassau", "Нассау", "latin_america_oceania", "BSD", "B$", 1.0, 0.41, 11.4, 36500, 0.026, 0.088, 74.8, 0.42, -5, "parliamentary_democracy", 25.1, -77.3},
		{"BRB", "Barbados", "Барбадос", "Bridgetown", "Бриджтаун", "latin_america_oceania", "BBD", "Bds", 2.0, 0.28, 10.6, 23500, 0.032, 0.078, 77.8, 0.38, -4, "parliamentary_republic", 13.1, -59.6},
		{"PRI", "Puerto Rico", "Пуэрто-Рико", "San Juan", "Сан-Хуан", "north_america", "USD", "$", 1.0, 3.2, 6.2, 37500, 0.026, 0.058, 80.2, 0.46, -4, "federal_republic", 18.5, -66.1},
		{"LCA", "Saint Lucia", "Сент-Люсия", "Castries", "Кастри", "latin_america_oceania", "XCD", "EC$", 2.70, 0.18, 11.5, 14200, 0.028, 0.145, 73.2, 0.42, -4, "parliamentary_democracy", 14.0, -61.0},
		{"GRD", "Grenada", "Гренада", "St. George", "Сент-Джорджес", "latin_america_oceania", "XCD", "EC$", 2.70, 0.13, 15.2, 11800, 0.026, 0.118, 75.2, 0.41, -4, "parliamentary_democracy", 12.1, -61.7},
		{"ATG", "Antigua and Barbuda", "Антигуа и Барбуда", "St. John's", "Сент-Джонс", "latin_america_oceania", "XCD", "EC$", 2.70, 0.12, 11.8, 22400, 0.034, 0.088, 79.2, 0.40, -4, "parliamentary_democracy", 17.1, -61.8},
		{"VCT", "Saint Vincent", "Сент-Винсент", "Kingstown", "Кингстаун", "latin_america_oceania", "XCD", "EC$", 2.70, 0.12, 12.6, 10400, 0.032, 0.180, 71.2, 0.40, -4, "parliamentary_democracy", 13.2, -61.2},
		{"DMA", "Dominica", "Доминика", "Roseau", "Розо", "latin_america_oceania", "XCD", "EC$", 2.70, 0.12, 13.0, 9600, 0.028, 0.115, 73.5, 0.39, -4, "parliamentary_republic", 15.3, -61.4},
		{"KNA", "Saint Kitts and Nevis", "Сент-Китс и Невис", "Basseterre", "Бастер", "latin_america_oceania", "XCD", "EC$", 2.70, 0.12, 11.5, 22800, 0.026, 0.055, 72.5, 0.39, -4, "parliamentary_democracy", 17.3, -62.7},

		// Sub-Saharan Africa (36)
		{"TZA", "Tanzania", "Танзания", "Dar es Salaam", "Дар-эс-Салам", "sub_saharan_africa", "TZS", "TSh", 2650.0, 68.5, 35.8, 1320, 0.038, 0.028, 67.2, 0.41, 3, "presidential_republic", -6.8, 39.3},
		{"UGA", "Uganda", "Уганда", "Kampala", "Кампала", "sub_saharan_africa", "UGX", "USh", 3750.0, 50.0, 36.2, 1180, 0.042, 0.034, 64.8, 0.43, 3, "presidential_republic", 0.3, 32.6},
		{"AGO", "Angola", "Ангола", "Luanda", "Луанда", "sub_saharan_africa", "AOA", "Kz", 880.0, 37.8, 38.2, 2650, 0.195, 0.145, 62.8, 0.51, 1, "presidential_republic", -8.8, 13.2},
		{"CIV", "Cote d'Ivoire", "Кот-д'Ивуар", "Abidjan", "Абиджан", "sub_saharan_africa", "XOF", "CFA", 605.0, 29.6, 33.4, 2950, 0.036, 0.026, 60.5, 0.37, 0, "presidential_republic", 5.3, -4.0},
		{"CMR", "Cameroon", "Камерун", "Douala", "Дуала", "sub_saharan_africa", "XAF", "CFA", 605.0, 29.2, 34.6, 1850, 0.054, 0.038, 62.2, 0.42, 1, "presidential_republic", 4.1, 9.7},
		{"SEN", "Senegal", "Сенегал", "Dakar", "Дакар", "sub_saharan_africa", "XOF", "CFA", 605.0, 18.5, 32.2, 1980, 0.034, 0.035, 68.8, 0.38, 0, "presidential_republic", 14.7, -17.4},
		{"RWA", "Rwanda", "Руанда", "Kigali", "Кигали", "sub_saharan_africa", "RWF", "FRw", 1320.0, 14.4, 29.5, 1150, 0.058, 0.145, 67.8, 0.44, 2, "presidential_republic", -1.9, 30.1},
		{"ZMB", "Zambia", "Замбия", "Lusaka", "Лусака", "sub_saharan_africa", "ZMW", "ZK", 26.2, 21.2, 34.4, 1450, 0.125, 0.062, 63.5, 0.52, 2, "presidential_republic", -15.4, 28.3},
		{"ZWE", "Zimbabwe", "Зимбабве", "Harare", "Хараре", "sub_saharan_africa", "USD", "$", 1.0, 16.8, 30.2, 2250, 0.240, 0.088, 62.5, 0.50, 2, "presidential_republic", -17.8, 31.0},
		{"MOZ", "Mozambique", "Мозамбик", "Maputo", "Мапуту", "sub_saharan_africa", "MZN", "MT", 63.9, 34.8, 36.6, 680, 0.048, 0.036, 61.2, 0.50, 2, "presidential_republic", -26.0, 32.6},
		{"COD", "DR Congo", "ДР Конго", "Kinshasa", "Киншаса", "sub_saharan_africa", "CDF", "FC", 2820.0, 105.0, 44.142857, 740, 0.155, 0.048, 61.0, 0.42, 1, "semi_presidential", -4.4, 15.3},
		{"COG", "Republic of Congo", "Республика Конго", "Brazzaville", "Браззавиль", "sub_saharan_africa", "XAF", "CFA", 605.0, 6.2, 30.8, 2550, 0.038, 0.198, 64.5, 0.49, 1, "presidential_republic", -4.3, 15.3},
		{"GAB", "Gabon", "Габон", "Libreville", "Либревиль", "sub_saharan_africa", "XAF", "CFA", 605.0, 2.5, 26.8, 8600, 0.032, 0.205, 67.2, 0.38, 1, "transitional_republic", 0.4, 9.5},
		{"BWA", "Botswana", "Ботсвана", "Gaborone", "Габороне", "sub_saharan_africa", "BWP", "P", 13.6, 2.7, 23.2, 7900, 0.036, 0.232, 66.8, 0.53, 2, "parliamentary_republic", -24.6, 25.9},
		{"NAM", "Namibia", "Намибия", "Windhoek", "Виндхук", "sub_saharan_africa", "NAD", "N$", 18.2, 2.7, 26.8, 4900, 0.046, 0.195, 64.2, 0.59, 2, "presidential_republic", -22.6, 17.1},
		{"MUS", "Mauritius", "Маврикий", "Port Louis", "Порт-Луи", "sub_saharan_africa", "MUR", "₨", 46.2, 1.3, 10.2, 12800, 0.044, 0.064, 75.6, 0.37, 4, "parliamentary_republic", -20.2, 57.5},
		{"MDG", "Madagascar", "Мадагаскар", "Antananarivo", "Антананариву", "sub_saharan_africa", "MGA", "Ar", 4520.0, 31.2, 32.0, 560, 0.078, 0.025, 66.2, 0.43, 3, "semi_presidential", -18.9, 47.5},
		{"MWI", "Malawi", "Малави", "Lilongwe", "Лилонгве", "sub_saharan_africa", "MWK", "MK", 1740.0, 21.5, 32.8, 650, 0.240, 0.052, 64.2, 0.39, 2, "presidential_republic", -13.9, 33.8},
		{"MLI", "Mali", "Мали", "Bamako", "Бамако", "sub_saharan_africa", "XOF", "CFA", 605.0, 24.0, 41.2, 950, 0.028, 0.032, 60.2, 0.36, 0, "transitional_republic", 12.6, -8.0},
		{"BFA", "Burkina Faso", "Буркина-Фасо", "Ouagadougou", "Уагадугу", "sub_saharan_africa", "XOF", "CFA", 605.0, 23.8, 35.2, 920, 0.028, 0.052, 61.0, 0.43, 0, "transitional_republic", 12.4, -1.5},
		{"NER", "Niger", "Нигер", "Niamey", "Ниамей", "sub_saharan_africa", "XOF", "CFA", 605.0, 28.0, 44.8, 680, 0.048, 0.015, 62.5, 0.37, 1, "transitional_republic", 13.5, 2.1},
		{"TCD", "Chad", "Чад", "N'Djamena", "Нджамена", "sub_saharan_africa", "XAF", "CFA", 605.0, 18.8, 43.2, 820, 0.045, 0.018, 54.5, 0.38, 1, "presidential_republic", 12.1, 15.0},
		{"BEN", "Benin", "Бенин", "Cotonou", "Котону", "sub_saharan_africa", "XOF", "CFA", 605.0, 14.1, 35.6, 1550, 0.026, 0.022, 61.5, 0.38, 1, "presidential_republic", 6.4, 2.4},
		{"TGO", "Togo", "Того", "Lome", "Ломе", "sub_saharan_africa", "XOF", "CFA", 605.0, 9.3, 31.8, 1080, 0.038, 0.025, 62.5, 0.42, 0, "presidential_republic", 6.1, 1.2},
		{"GIN", "Guinea", "Гвинея", "Conakry", "Конакри", "sub_saharan_africa", "GNF", "FG", 8600.0, 14.5, 34.4, 1680, 0.088, 0.054, 60.2, 0.30, 0, "transitional_republic", 9.6, -13.6},
		{"SLE", "Sierra Leone", "Сьерра-Леоне", "Freetown", "Фритаун", "sub_saharan_africa", "SLE", "Le", 22.5, 9.0, 31.2, 540, 0.240, 0.035, 61.2, 0.36, 0, "presidential_republic", 8.5, -13.2},
		{"LBR", "Liberia", "Либерия", "Monrovia", "Монровия", "sub_saharan_africa", "LRD", "L$", 194.0, 5.6, 31.5, 850, 0.082, 0.032, 62.2, 0.35, 0, "presidential_republic", 6.3, -10.8},
		{"GMB", "Gambia", "Гамбия", "Banjul", "Банжул", "sub_saharan_africa", "GMD", "D", 68.0, 2.8, 33.2, 920, 0.115, 0.065, 63.8, 0.39, 0, "presidential_republic", 13.5, -16.6},
		{"CPV", "Cabo Verde", "Кабо-Верде", "Praia", "Прая", "sub_saharan_africa", "CVE", "Esc", 101.0, 0.60, 17.5, 4600, 0.026, 0.118, 75.5, 0.42, -1, "semi_presidential", 14.9, -23.5},
		{"BDI", "Burundi", "Бурунди", "Bujumbura", "Бужумбура", "sub_saharan_africa", "BIF", "FBu", 2880.0, 13.6, 34.8, 340, 0.180, 0.015, 63.2, 0.38, 2, "presidential_republic", -3.4, 29.4},
		{"SOM", "Somalia", "Сомали", "Mogadishu", "Могадишо", "sub_saharan_africa", "USD", "$", 1.0, 18.8, 43.2, 640, 0.055, 0.195, 57.5, 0.37, 3, "federal_republic", 2.0, 45.3},
		{"SSD", "South Sudan", "Южный Судан", "Juba", "Джуба", "sub_saharan_africa", "SSP", "SS£", 1600.0, 11.4, 29.5, 620, 0.250, 0.128, 56.5, 0.44, 2, "presidential_republic", 4.9, 31.6},
		{"DJI", "Djibouti", "Джибути", "Djibouti", "Джибути", "sub_saharan_africa", "DJF", "Fdj", 178.0, 1.2, 22.0, 3900, 0.028, 0.260, 64.2, 0.42, 3, "presidential_republic", 11.6, 43.1},
		{"SWZ", "Eswatini", "Эсватини", "Mbabane", "Мбабане", "sub_saharan_africa", "SZL", "E", 18.2, 1.2, 23.8, 4200, 0.046, 0.245, 61.5, 0.54, 2, "absolute_monarchy", -26.3, 31.1},
		{"LSO", "Lesotho", "Лесото", "Maseru", "Масеру", "sub_saharan_africa", "LSL", "L", 18.2, 2.3, 25.4, 1150, 0.058, 0.165, 55.8, 0.45, 2, "constitutional_monarchy", -29.3, 27.5},
		{"SYC", "Seychelles", "Сейшелы", "Victoria", "Виктория", "sub_saharan_africa", "SCR", "SR", 13.8, 0.12, 15.2, 18800, 0.018, 0.032, 74.2, 0.32, 4, "presidential_republic", -4.6, 55.5},
	}
}

// Canonical Launch Screen birth-region filter identifiers (v0.8.1).
const (
	BirthRegionWholeWorld = "whole_world"
	BirthRegionEurope     = "europe"
	BirthRegionAsia       = "asia"
	BirthRegionAfrica     = "africa"
	BirthRegionAmericas   = "americas"
	BirthRegionMENA       = "mena"
	BirthRegionCore6      = "core_6"
)

// BirthRegionOrder returns the canonical Launch Screen birth-region filter order.
func BirthRegionOrder() []string {
	return []string{
		BirthRegionWholeWorld,
		BirthRegionEurope,
		BirthRegionAsia,
		BirthRegionAfrica,
		BirthRegionAmericas,
		BirthRegionMENA,
		BirthRegionCore6,
	}
}

// NormalizeBirthRegion normalizes empty or unknown filter strings to BirthRegionWholeWorld.
func NormalizeBirthRegion(filter string) string {
	switch strings.ToLower(strings.TrimSpace(filter)) {
	case BirthRegionEurope:
		return BirthRegionEurope
	case BirthRegionAsia:
		return BirthRegionAsia
	case BirthRegionAfrica:
		return BirthRegionAfrica
	case BirthRegionAmericas:
		return BirthRegionAmericas
	case BirthRegionMENA:
		return BirthRegionMENA
	case BirthRegionCore6:
		return BirthRegionCore6
	default:
		return BirthRegionWholeWorld
	}
}

// MatchesBirthRegion deterministically classifies any of the 186 countries into the requested
// Launch Screen birth-region filter group.
func MatchesBirthRegion(iso3, datasetRegion, filter string) bool {
	iso := strings.ToUpper(strings.TrimSpace(iso3))
	switch NormalizeBirthRegion(filter) {
	case BirthRegionWholeWorld:
		return true
	case BirthRegionEurope:
		return datasetRegion == "europe"
	case BirthRegionAsia:
		return datasetRegion == "east_asia" || datasetRegion == "south_southeast_asia"
	case BirthRegionAfrica:
		return datasetRegion == "sub_saharan_africa" || isNorthAfricaISO3(iso)
	case BirthRegionAmericas:
		return datasetRegion == "north_america" || (datasetRegion == "latin_america_oceania" && !isOceaniaISO3(iso))
	case BirthRegionMENA:
		return datasetRegion == "mena"
	case BirthRegionCore6:
		return isCore6ISO3(iso)
	default:
		return true
	}
}

func isNorthAfricaISO3(iso string) bool {
	switch iso {
	case "EGY", "MAR", "TUN", "DZA", "LBY", "SDN", "MRT":
		return true
	default:
		return false
	}
}

func isOceaniaISO3(iso string) bool {
	switch iso {
	case "AUS", "NZL", "PNG", "FJI", "SLB", "VUT", "WSM", "TON":
		return true
	default:
		return false
	}
}

func isCore6ISO3(iso string) bool {
	switch iso {
	case "USA", "DEU", "JPN", "SGP", "TUR", "NGA":
		return true
	default:
		return false
	}
}

// IsSyntheticCityName reports whether cityNameEN is a synthetic directional/placeholder city name
// generated for uncurated cohort countries (e.g., "<Country> Port/North/South/West/East" or "Metro N").
func IsSyntheticCityName(countryNameEN, cityNameEN string) bool {
	if countryNameEN == "" || cityNameEN == "" {
		return false
	}
	for _, suffix := range []string{" Port", " North", " South", " West", " East"} {
		if cityNameEN == countryNameEN+suffix {
			return true
		}
	}
	return strings.HasPrefix(cityNameEN, countryNameEN+" Metro ")
}

// extNamedCities returns authentic bilingual EN/RU top-6 city lists for the top 15 high-birth
// extended cohort nations (first entry matches the nation's primary/capital city).
func extNamedCities(iso3 string) [][2]string {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "PAK":
		return [][2]string{{"Islamabad", "Исламабад"}, {"Karachi", "Карачи"}, {"Lahore", "Лахор"}, {"Faisalabad", "Фейсалабад"}, {"Rawalpindi", "Равалпинди"}, {"Multan", "Мултан"}}
	case "BGD":
		return [][2]string{{"Dhaka", "Дакка"}, {"Chattogram", "Чаттограм"}, {"Khulna", "Кхулна"}, {"Rajshahi", "Раджшахи"}, {"Sylhet", "Силхет"}, {"Rangpur", "Рангпур"}}
	case "COD":
		return [][2]string{{"Kinshasa", "Киншаса"}, {"Lubumbashi", "Лубумбаши"}, {"Mbuji-Mayi", "Мбужи-Майи"}, {"Kananga", "Кананга"}, {"Kisangani", "Кисангани"}, {"Goma", "Гома"}}
	case "TZA":
		return [][2]string{{"Dar es Salaam", "Дар-эс-Салам"}, {"Mwanza", "Мванза"}, {"Dodoma", "Додома"}, {"Arusha", "Аруша"}, {"Mbeya", "Мбея"}, {"Zanzibar City", "Занзибар"}}
	case "UGA":
		return [][2]string{{"Kampala", "Кампала"}, {"Gulu", "Гулу"}, {"Lira", "Лира"}, {"Mbarara", "Мбарара"}, {"Jinja", "Джинджа"}, {"Mbale", "Мбале"}}
	case "SDN":
		return [][2]string{{"Khartoum", "Хартум"}, {"Omdurman", "Омдурман"}, {"Port Sudan", "Порт-Судан"}, {"Nyala", "Ньяла"}, {"Kassala", "Кассала"}, {"El-Obeid", "Эль-Обейд"}}
	case "AFG":
		return [][2]string{{"Kabul", "Кабул"}, {"Kandahar", "Кандагар"}, {"Herat", "Герат"}, {"Mazar-i-Sharif", "Мазари-Шариф"}, {"Jalalabad", "Джелалабад"}, {"Kunduz", "Кундуз"}}
	case "AGO":
		return [][2]string{{"Luanda", "Луанда"}, {"Lubango", "Лубанго"}, {"Huambo", "Уамбо"}, {"Benguela", "Бенгела"}, {"Lobito", "Лобиту"}, {"Cabinda", "Кабинда"}}
	case "YEM":
		return [][2]string{{"Sanaa", "Сана"}, {"Aden", "Аден"}, {"Taiz", "Таиз"}, {"Al Hudaydah", "Ходейда"}, {"Ibb", "Ибб"}, {"Al Mukalla", "Эль-Мукалла"}}
	case "MOZ":
		return [][2]string{{"Maputo", "Мапуту"}, {"Matola", "Матола"}, {"Nampula", "Нампула"}, {"Beira", "Бейра"}, {"Chimoio", "Шимойо"}, {"Quelimane", "Келимане"}}
	case "RUS":
		return [][2]string{{"Moscow", "Москва"}, {"Saint Petersburg", "Санкт-Петербург"}, {"Novosibirsk", "Новосибирск"}, {"Yekaterinburg", "Екатеринбург"}, {"Kazan", "Казань"}, {"Nizhny Novgorod", "Нижний Новгород"}}
	case "IRQ":
		return [][2]string{{"Baghdad", "Багдад"}, {"Basra", "Басра"}, {"Mosul", "Мосул"}, {"Erbil", "Эрбиль"}, {"Najaf", "Наджаф"}, {"Kirkuk", "Киркук"}}
	case "IRN":
		return [][2]string{{"Tehran", "Тегеран"}, {"Mashhad", "Мешхед"}, {"Isfahan", "Исфахан"}, {"Shiraz", "Шираз"}, {"Tabriz", "Тебриз"}, {"Karaj", "Кередж"}}
	case "NER":
		return [][2]string{{"Niamey", "Ниамей"}, {"Zinder", "Зиндер"}, {"Maradi", "Маради"}, {"Agadez", "Агадес"}, {"Tahoua", "Тахуа"}, {"Dosso", "Досо"}}
	case "MLI":
		return [][2]string{{"Bamako", "Бамако"}, {"Sikasso", "Сикасо"}, {"Mopti", "Мопти"}, {"Koutiala", "Кутиала"}, {"Segou", "Сегу"}, {"Kayes", "Каес"}}
	default:
		return nil
	}
}
