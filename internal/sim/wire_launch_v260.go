package sim

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// LaunchCityOptionDTO represents one searchable city row for the WebUI/Desktop Custom Sandbox explorer.
type LaunchCityOptionDTO struct {
	CityID           string        `json:"city_id"`
	CountryISO3      string        `json:"country_iso3"`
	CityName         string        `json:"city_name"`
	CountryName      string        `json:"country_name"`
	Region           string        `json:"region"`
	CurrencyCode     string        `json:"currency_code"`
	CurrencySymbol   string        `json:"currency_symbol"`
	Population       int64         `json:"population"`
	MedianFormalWage wire.MoneyDTO `json:"median_formal_wage"`
	COLMult          float64       `json:"col_mult"`
	IsCapital        bool          `json:"is_capital"`
}

// LaunchRegionOptionDTO represents one birth region option for Random Birth mode.
type LaunchRegionOptionDTO struct {
	Key          string `json:"key"`
	Label        string `json:"label"`
	CountryCount int    `json:"country_count"`
	CityCount    int    `json:"city_count"`
	TotalBirths  int64  `json:"total_births"`
}

// LaunchEnumOptionDTO represents one localized dropdown choice (family class, gender, quick-start).
type LaunchEnumOptionDTO struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// LaunchCatalogDTO returns localized launch/sandbox metadata for WebUI and Desktop clients (v2.6.0+).
type LaunchCatalogDTO struct {
	TotalCountries       int                     `json:"total_countries"`
	TotalCities          int                     `json:"total_cities"`
	Regions              []LaunchRegionOptionDTO `json:"regions"`
	Cities               []LaunchCityOptionDTO   `json:"cities"`
	FamilyClasses        []LaunchEnumOptionDTO   `json:"family_classes"`
	BiologicalSexes      []LaunchEnumOptionDTO   `json:"biological_sexes"`
	Genders              []LaunchEnumOptionDTO   `json:"genders"`
	RomanticOrientations []LaunchEnumOptionDTO   `json:"romantic_orientations"`
	QuickStarts          []LaunchEnumOptionDTO   `json:"quick_starts"`
	BirthEras            []LaunchEnumOptionDTO   `json:"birth_eras"`
	Scenarios            []wire.ScenarioRowDTO   `json:"scenarios"`
}

// WireLaunchCatalog builds the localized Launch Screen & 186-country/1,116-city Sandbox Explorer payload.
func (e *Engine) WireLaunchCatalog(lang, query string, limit int) LaunchCatalogDTO {
	if e == nil || e.State == nil {
		return LaunchCatalogDTO{}
	}
	if limit <= 0 || limit > 250 {
		limit = 60
	}
	resCcy := e.State.ReserveCurrency()

	totalCountries, totalCities := 0, 0
	if poolEnt := e.findSimLODPool(); poolEnt != nil {
		if comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD); ok {
			totalCountries = len(comp.Countries)
			totalCities = len(comp.Cities)
		}
	}

	rawRegions := e.QueryBirthRegions()
	regions := make([]LaunchRegionOptionDTO, 0, len(rawRegions))
	for _, r := range rawRegions {
		lbl := e.launchOptionLabel(lang, "ui.launch.region."+r.Key, r.Key)
		regions = append(regions, LaunchRegionOptionDTO{
			Key:          r.Key,
			Label:        lbl,
			CountryCount: r.CountryCount,
			CityCount:    r.CityCount,
			TotalBirths:  r.TotalBirths,
		})
	}

	rawCities := e.QueryLaunchSandboxCities(lang, query, limit)
	cities := make([]LaunchCityOptionDTO, 0, len(rawCities))
	for _, c := range rawCities {
		cities = append(cities, LaunchCityOptionDTO{
			CityID:           c.CityID,
			CountryISO3:      c.CountryISO3,
			CityName:         c.CityName,
			CountryName:      c.CountryName,
			Region:           c.Region,
			CurrencyCode:     c.CurrencyCode,
			CurrencySymbol:   c.CurrencySymbol,
			Population:       c.Population,
			MedianFormalWage: e.WireMoney(c.MedianFormalWage, resCcy),
			COLMult:          c.COLMult,
			IsCapital:        c.IsCapital,
		})
	}

	famClasses := []LaunchEnumOptionDTO{
		{ID: "", Label: e.launchOptionLabel(lang, "ui.launch.class_random", "Random")},
		{ID: "extreme_poverty", Label: e.launchOptionLabel(lang, "modern.background.extreme_poverty", "Extreme Poverty")},
		{ID: "working_class", Label: e.launchOptionLabel(lang, "modern.background.working_class", "Working Class")},
		{ID: "middle_class", Label: e.launchOptionLabel(lang, "modern.background.middle_class", "Middle Class")},
		{ID: "affluent", Label: e.launchOptionLabel(lang, "modern.background.affluent", "Affluent")},
		{ID: "ultra_wealthy", Label: e.launchOptionLabel(lang, "modern.background.ultra_wealthy", "Ultra-Wealthy")},
	}

	bioSexes := []LaunchEnumOptionDTO{
		{ID: "", Label: e.launchOptionLabel(lang, "ui.launch.gender_random", "Random")},
		{ID: "female", Label: e.launchOptionLabel(lang, "modern.bio_sex.female", "Female")},
		{ID: "male", Label: e.launchOptionLabel(lang, "modern.bio_sex.male", "Male")},
	}

	genders := []LaunchEnumOptionDTO{
		{ID: "", Label: e.launchOptionLabel(lang, "ui.launch.gender_random", "Random")},
		{ID: "woman", Label: e.launchOptionLabel(lang, "ui.gender.woman", "Woman")},
		{ID: "man", Label: e.launchOptionLabel(lang, "ui.gender.man", "Man")},
		{ID: "non_binary", Label: e.launchOptionLabel(lang, "ui.gender.non_binary", "Non-Binary")},
	}

	orientations := []LaunchEnumOptionDTO{
		{ID: "", Label: e.launchOptionLabel(lang, "ui.launch.gender_random", "Random")},
		{ID: "straight", Label: e.launchOptionLabel(lang, "modern.orientation.straight", "Heterosexual")},
		{ID: "bi", Label: e.launchOptionLabel(lang, "modern.orientation.bi", "Bisexual")},
		{ID: "gay", Label: e.launchOptionLabel(lang, "modern.orientation.gay", "Gay / Lesbian")},
		{ID: "aro", Label: e.launchOptionLabel(lang, "modern.orientation.aro", "Aromantic / Asexual")},
	}

	quickStarts := []LaunchEnumOptionDTO{
		{ID: "", Label: e.launchOptionLabel(lang, "ui.quickstart.none", "Age 0 (Birth)")},
		{ID: "age18_uni_trade", Label: e.launchOptionLabel(lang, "ui.quickstart.age18_uni_trade", "Age 18 · University / Trade")},
		{ID: "age25_early_career", Label: e.launchOptionLabel(lang, "ui.quickstart.age25_early_career", "Age 25 · Early Career")},
		{ID: "age35_mid_family", Label: e.launchOptionLabel(lang, "ui.quickstart.age35_mid_family", "Age 35 · Mid-Career & Family")},
		{ID: "age50_late_pivot", Label: e.launchOptionLabel(lang, "ui.quickstart.age50_late_pivot", "Age 50 · Late Pivot")},
	}

	birthEras := []LaunchEnumOptionDTO{
		{ID: BirthEra2026, Label: e.launchOptionLabel(lang, "ui.launch.era.2026", "2026 · Modern Era (Default)")},
		{ID: BirthEra2000, Label: e.launchOptionLabel(lang, "ui.launch.era.2000", "2000 · Turn of the Millennium")},
		{ID: BirthEra1980, Label: e.launchOptionLabel(lang, "ui.launch.era.1980", "1980 · Disinflation & Computing Boom")},
		{ID: BirthEra1960, Label: e.launchOptionLabel(lang, "ui.launch.era.1960", "1960 · Post-War Expansion")},
	}

	return LaunchCatalogDTO{
		TotalCountries:       totalCountries,
		TotalCities:          totalCities,
		Regions:              regions,
		Cities:               cities,
		FamilyClasses:        famClasses,
		BiologicalSexes:      bioSexes,
		Genders:              genders,
		RomanticOrientations: orientations,
		QuickStarts:          quickStarts,
		BirthEras:            birthEras,
		Scenarios:            e.WireScenarios(lang),
	}
}

func (e *Engine) launchOptionLabel(lang, key, fallback string) string {
	if e != nil && e.Bundle != nil && e.Bundle.Catalog != nil {
		if s := e.Bundle.Catalog.Render(lang, key, nil, nil); s != "" && s != key {
			return s
		}
	}
	return fallback
}
