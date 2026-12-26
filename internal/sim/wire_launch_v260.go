package sim

import (
	"fmt"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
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
	TotalCountries         int                     `json:"total_countries"`
	TotalCities            int                     `json:"total_cities"`
	Regions                []LaunchRegionOptionDTO `json:"regions"`
	Cities                 []LaunchCityOptionDTO   `json:"cities"`
	FamilyClasses          []LaunchEnumOptionDTO   `json:"family_classes"`
	BiologicalSexes        []LaunchEnumOptionDTO   `json:"biological_sexes"`
	Genders                []LaunchEnumOptionDTO   `json:"genders"`
	RomanticOrientations   []LaunchEnumOptionDTO   `json:"romantic_orientations"`
	QuickStarts            []LaunchEnumOptionDTO   `json:"quick_starts"`
	BirthEras              []LaunchEnumOptionDTO   `json:"birth_eras"`
	BirthMonths            []LaunchEnumOptionDTO   `json:"birth_months,omitempty"`
	FamilyStructures       []LaunchEnumOptionDTO   `json:"family_structures,omitempty"`
	MultipleBirthModes     []LaunchEnumOptionDTO   `json:"multiple_birth_modes,omitempty"`
	BirthRegistrationModes []LaunchEnumOptionDTO   `json:"birth_registration_modes,omitempty"`
	Religions              []LaunchEnumOptionDTO   `json:"religions,omitempty"`
	Religiosities          []LaunchEnumOptionDTO   `json:"religiosities,omitempty"`
	SocialStrata           []LaunchEnumOptionDTO   `json:"social_strata,omitempty"`
	TraditionalLivelihoods []LaunchEnumOptionDTO   `json:"traditional_livelihoods,omitempty"`
	Ethnicities            []LaunchEnumOptionDTO   `json:"ethnicities,omitempty"`
	Disabilities           []LaunchEnumOptionDTO   `json:"disabilities,omitempty"`
	Scenarios              []wire.ScenarioRowDTO   `json:"scenarios"`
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

	birthMonths := []LaunchEnumOptionDTO{
		{ID: "", Label: e.launchOptionLabel(lang, "ui.launch.gender_random", "Random")},
	}
	for m := 1; m <= 12; m++ {
		id := fmt.Sprintf("%d", m)
		birthMonths = append(birthMonths, LaunchEnumOptionDTO{
			ID:    id,
			Label: e.launchOptionLabel(lang, fmt.Sprintf("ui.studio.month.%02d", m), id),
		})
	}

	famStructures := []LaunchEnumOptionDTO{
		{ID: modern.FamilyStructTwoParents, Label: e.launchOptionLabel(lang, "ui.studio.fam.two_parents", "Two Parents")},
		{ID: modern.FamilyStructSingleParent, Label: e.launchOptionLabel(lang, "ui.studio.fam.single_parent", "Single Parent")},
		{ID: modern.FamilyStructOrphanKin, Label: e.launchOptionLabel(lang, "ui.studio.fam.orphan_kin", "Orphan (Kinship Care)")},
		{ID: modern.FamilyStructOrphanFoster, Label: e.launchOptionLabel(lang, "ui.studio.fam.orphan_foster", "Orphan (Foster Care)")},
	}

	multModes := []LaunchEnumOptionDTO{
		{ID: "", Label: e.launchOptionLabel(lang, "ui.studio.mult.auto", "Demographic Natural Roll")},
		{ID: modern.MultipleModeSingle, Label: e.launchOptionLabel(lang, "ui.studio.mult.single", "Singleton")},
		{ID: modern.MultipleModeMZTwin, Label: e.launchOptionLabel(lang, "ui.studio.mult.mz_twin", "Identical (MZ) Twin")},
		{ID: modern.MultipleModeDZTwin, Label: e.launchOptionLabel(lang, "ui.studio.mult.dz_twin", "Fraternal (DZ) Twin")},
		{ID: modern.MultipleModeTriplet, Label: e.launchOptionLabel(lang, "ui.studio.mult.triplet", "Triplet")},
	}

	birthRegModes := []LaunchEnumOptionDTO{
		{ID: "", Label: e.launchOptionLabel(lang, "ui.studio.birth_reg.auto", "Country Natural Rate")},
		{ID: "registered", Label: e.launchOptionLabel(lang, "ui.studio.birth_reg.registered", "Registered at Birth")},
		{ID: "unregistered", Label: e.launchOptionLabel(lang, "ui.studio.birth_reg.unregistered", "Unregistered at Birth")},
	}

	religions := []LaunchEnumOptionDTO{
		{ID: "", Label: e.launchOptionLabel(lang, "ui.launch.gender_random", "Random")},
	}
	for _, r := range modern.AllCanonicalReligions() {
		id := string(r)
		religions = append(religions, LaunchEnumOptionDTO{
			ID:    id,
			Label: e.launchOptionLabel(lang, "modern.religion."+id, id),
		})
	}

	religiosities := []LaunchEnumOptionDTO{
		{ID: "", Label: e.launchOptionLabel(lang, "ui.launch.gender_random", "Random")},
		{ID: string(modern.ReligiositySecular), Label: e.launchOptionLabel(lang, "modern.religiosity.secular", "Secular")},
		{ID: string(modern.ReligiosityCultural), Label: e.launchOptionLabel(lang, "modern.religiosity.cultural", "Cultural")},
		{ID: string(modern.ReligiosityObservant), Label: e.launchOptionLabel(lang, "modern.religiosity.observant", "Observant")},
		{ID: string(modern.ReligiosityDevout), Label: e.launchOptionLabel(lang, "modern.religiosity.devout", "Devout")},
	}

	socialStrata := []LaunchEnumOptionDTO{
		{ID: "", Label: e.launchOptionLabel(lang, "ui.studio.stratum.auto", "Country Natural Roll")},
		{ID: "general_forward", Label: e.launchOptionLabel(lang, "modern.stratum.general_forward", "General / Forward")},
		{ID: "obc", Label: e.launchOptionLabel(lang, "modern.stratum.obc", "OBC")},
		{ID: "sc_dalit", Label: e.launchOptionLabel(lang, "modern.stratum.sc_dalit", "Scheduled Caste (SC)")},
		{ID: "st_adivasi", Label: e.launchOptionLabel(lang, "modern.stratum.st_adivasi", "Scheduled Tribe (ST)")},
		{ID: "hukou_urban", Label: e.launchOptionLabel(lang, "modern.stratum.hukou_urban", "Urban Hukou")},
		{ID: "hukou_rural", Label: e.launchOptionLabel(lang, "modern.stratum.hukou_rural", "Rural Hukou")},
		{ID: "burakumin", Label: e.launchOptionLabel(lang, "modern.stratum.burakumin", "Burakumin")},
		{ID: "indigenous_protected", Label: e.launchOptionLabel(lang, "modern.stratum.indigenous_protected", "Indigenous Community")},
	}

	tradLivelihoods := []LaunchEnumOptionDTO{
		{ID: "", Label: e.launchOptionLabel(lang, "ui.studio.livelihood.auto", "Country Natural Roll")},
		{ID: modern.LivelihoodJejuHaenyeo, Label: e.launchOptionLabel(lang, "modern.livelihood."+modern.LivelihoodJejuHaenyeo, "Jeju Haenyeo (Sea Diver)")},
		{ID: modern.LivelihoodSamiReindeer, Label: e.launchOptionLabel(lang, "modern.livelihood."+modern.LivelihoodSamiReindeer, "Sámi Reindeer Herder")},
		{ID: modern.LivelihoodMaasaiPastoral, Label: e.launchOptionLabel(lang, "modern.livelihood."+modern.LivelihoodMaasaiPastoral, "Maasai Pastoralist")},
		{ID: modern.LivelihoodInuitArctic, Label: e.launchOptionLabel(lang, "modern.livelihood."+modern.LivelihoodInuitArctic, "Inuit Arctic Subsistence")},
		{ID: modern.LivelihoodMongolMalchin, Label: e.launchOptionLabel(lang, "modern.livelihood."+modern.LivelihoodMongolMalchin, "Mongolian Malchin Herder")},
		{ID: modern.LivelihoodAndeanAgro, Label: e.launchOptionLabel(lang, "modern.livelihood."+modern.LivelihoodAndeanAgro, "Andean Quechua / Aymara Agro-Pastoralist")},
		{ID: modern.LivelihoodMayaMilpa, Label: e.launchOptionLabel(lang, "modern.livelihood."+modern.LivelihoodMayaMilpa, "Maya Milpa Steward")},
		{ID: modern.LivelihoodMaoriKaitiaki, Label: e.launchOptionLabel(lang, "modern.livelihood."+modern.LivelihoodMaoriKaitiaki, "Māori Kaitiakitanga")},
		{ID: modern.LivelihoodFirstNations, Label: e.launchOptionLabel(lang, "modern.livelihood."+modern.LivelihoodFirstNations, "First Nations / Métis Traditional")},
		{ID: modern.LivelihoodAdivasiForest, Label: e.launchOptionLabel(lang, "modern.livelihood."+modern.LivelihoodAdivasiForest, "Adivasi Forest Steward")},
	}

	ethnicities := []LaunchEnumOptionDTO{
		{ID: "", Label: e.launchOptionLabel(lang, "ui.launch.gender_random", "Random")},
	}
	ethISO := "USA"
	if len(cities) > 0 && strings.TrimSpace(query) != "" {
		ethISO = cities[0].CountryISO3
	}
	seenEth := make(map[string]bool)
	for _, spec := range statsdb.TopCountryEthnicities(ethISO, 24) {
		if spec.ID == "" || seenEth[spec.ID] {
			continue
		}
		seenEth[spec.ID] = true
		lbl := spec.LabelEN
		if lang == "ru" && spec.LabelRU != "" {
			lbl = spec.LabelRU
		}
		ethnicities = append(ethnicities, LaunchEnumOptionDTO{ID: spec.ID, Label: lbl})
	}

	disabilities := make([]LaunchEnumOptionDTO, 0, len(modern.AllDisabilityStudioPresets()))
	for _, preset := range modern.AllDisabilityStudioPresets() {
		disabilities = append(disabilities, LaunchEnumOptionDTO{
			ID:    preset,
			Label: e.launchOptionLabel(lang, "modern.disability.preset."+preset, preset),
		})
	}

	return LaunchCatalogDTO{
		TotalCountries:         totalCountries,
		TotalCities:            totalCities,
		Regions:                regions,
		Cities:                 cities,
		FamilyClasses:          famClasses,
		BiologicalSexes:        bioSexes,
		Genders:                genders,
		RomanticOrientations:   orientations,
		QuickStarts:            quickStarts,
		BirthEras:              birthEras,
		BirthMonths:            birthMonths,
		FamilyStructures:       famStructures,
		MultipleBirthModes:     multModes,
		BirthRegistrationModes: birthRegModes,
		Religions:              religions,
		Religiosities:          religiosities,
		SocialStrata:           socialStrata,
		TraditionalLivelihoods: tradLivelihoods,
		Ethnicities:            ethnicities,
		Disabilities:           disabilities,
		Scenarios:              e.WireScenarios(lang),
	}
}

func (e *Engine) launchOptionLabel(lang, key, fallback string) string {
	if e != nil && e.Bundle != nil && e.Bundle.Catalog != nil {
		if s := e.Bundle.Catalog.Render(lang, key, nil, nil); s != "" && s != key && !strings.HasPrefix(s, "[missing:") {
			return s
		}
	}
	return fallback
}
