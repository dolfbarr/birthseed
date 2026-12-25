package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
)

func TestUP42IsParentElderCareEligible(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		pc   modern.PersonComponent
		hc   modern.HealthComponent
		mode string
		want bool
	}{
		{
			name: "healthy_43yo_parent_ineligible",
			pc:   modern.PersonComponent{AgeYears: 43},
			hc:   modern.HealthComponent{},
			mode: modern.ParentCareNone,
			want: false,
		},
		{
			name: "healthy_64yo_parent_ineligible",
			pc:   modern.PersonComponent{AgeYears: 64},
			hc:   modern.HealthComponent{},
			mode: modern.ParentCareNone,
			want: false,
		},
		{
			name: "age_59_mobility_impaired_ineligible",
			pc:   modern.PersonComponent{AgeYears: 59},
			hc:   modern.HealthComponent{AcquiredMobilityImpaired: true},
			mode: modern.ParentCareNone,
			want: false,
		},
		{
			name: "age_60_mobility_impaired_eligible",
			pc:   modern.PersonComponent{AgeYears: 60},
			hc:   modern.HealthComponent{AcquiredMobilityImpaired: true},
			mode: modern.ParentCareNone,
			want: true,
		},
		{
			name: "age_65_healthy_eligible",
			pc:   modern.PersonComponent{AgeYears: 65},
			hc:   modern.HealthComponent{},
			mode: modern.ParentCareNone,
			want: true,
		},
		{
			name: "younger_parent_with_care_need_eligible",
			pc:   modern.PersonComponent{AgeYears: 50},
			hc:   modern.HealthComponent{ElderAutonomy: &modern.ElderAutonomyState{MobilityTier: modern.MobilityAssisted}},
			mode: modern.ParentCareNone,
			want: true,
		},
		{
			name: "active_care_mode_keeps_eligible",
			pc:   modern.PersonComponent{AgeYears: 43},
			hc:   modern.HealthComponent{},
			mode: modern.ParentCareInHomeAide,
			want: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := modern.IsParentElderCareEligible(tc.pc, tc.hc, tc.mode)
			if got != tc.want {
				t.Fatalf("IsParentElderCareEligible(%+v, %+v, %q) = %v, want %v", tc.pc, tc.hc, tc.mode, got, tc.want)
			}
		})
	}
}

func TestUP74IsCoastalCity(t *testing.T) {
	t.Parallel()

	landlocked := []struct {
		defID, name, iso3 string
	}{
		{"world:city:rus_yekaterinburg", "Yekaterinburg", "RUS"},
		{"world:city:rus_moscow", "Moscow", "RUS"},
		{"world:city:rus_novosibirsk", "Novosibirsk", "RUS"},
		{"modern:city:austin", "Austin", "USA"},
		{"modern:city:berlin", "Berlin", "DEU"},
		{"modern:city:frankfurt", "Frankfurt", "DEU"},
		{"world:city:che_zurich", "Zurich", "CHE"},
		{"world:city:aut_vienna", "Vienna", "AUT"},
		{"world:city:chn_beijing", "Beijing", "CHN"},
		{"world:city:ind_new_delhi", "New Delhi", "IND"},
	}
	for _, c := range landlocked {
		if modern.IsCoastalCity(c.defID, c.name, c.iso3, false) {
			t.Errorf("expected landlocked city %s (%s, %s) to return IsCoastalCity=false", c.defID, c.name, c.iso3)
		}
	}

	coastal := []struct {
		defID, name, iso3 string
	}{
		{"world:city:prt_lisbon", "Lisbon", "PRT"},
		{"world:city:rus_sochi", "Sochi", "RUS"},
		{"world:city:rus_saint_petersburg", "Saint Petersburg", "RUS"},
		{"world:city:aus_sydney", "Sydney", "AUS"},
		{"modern:city:nyc", "New York", "USA"},
		{"modern:city:singapore", "Singapore", "SGP"},
		{"modern:city:tokyo", "Tokyo", "JPN"},
		{"modern:city:istanbul", "Istanbul", "TUR"},
		{"modern:city:lagos", "Lagos", "NGA"},
		{"world:city:gbr_london", "London", "GBR"},
	}
	for _, c := range coastal {
		if !modern.IsCoastalCity(c.defID, c.name, c.iso3, false) {
			t.Errorf("expected coastal city %s (%s, %s) to return IsCoastalCity=true", c.defID, c.name, c.iso3)
		}
	}

	if !modern.IsCoastalCity("world:city:custom_port", "Custom Town", "USA", true) {
		t.Error("expected coastalTsunamiRisk=true in non-landlocked country to be coastal")
	}
	if modern.IsCoastalCity("world:city:che_geneva", "Geneva", "CHE", true) {
		t.Error("expected landlocked country CHE to never be coastal even if tsunami flag set")
	}
	if !modern.IsLandlockedCountry("CHE") || modern.IsLandlockedCountry("PRT") {
		t.Error("unexpected IsLandlockedCountry result")
	}
}
