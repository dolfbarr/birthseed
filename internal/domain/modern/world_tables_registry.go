package modern

import (
	"slices"
	"strings"
	"sync/atomic"
)

// ReligionTableData holds the canonical YAML-loaded religion profiles, church tax rules,
// and heritage/city conditional distributions hydrated from packs/modern-2026/religions.yaml.
type ReligionTableData struct {
	CountryProfiles      map[string]CountryReligionProfile `yaml:"country_profiles" json:"country_profiles"`
	HeritageConditionals map[string][]ReligionWeight       `yaml:"heritage_conditionals" json:"heritage_conditionals"`
	CityConditionals     map[string][]ReligionWeight       `yaml:"city_conditionals" json:"city_conditionals"`
}

// TuitionTableData holds the canonical YAML-loaded 186-country higher-education tier and
// tuition profiles hydrated from packs/modern-2026/tuition_tiers.yaml.
type TuitionTableData struct {
	Tier1GlobalElite        []string                         `yaml:"tier1_global_elite" json:"tier1_global_elite"`
	Tier2NationalFlagship   []string                         `yaml:"tier2_national_flagship" json:"tier2_national_flagship"`
	Tier3StandardRegional   []string                         `yaml:"tier3_standard_regional" json:"tier3_standard_regional"`
	Tier4OpenUnderresourced []string                         `yaml:"tier4_open_underresourced" json:"tier4_open_underresourced"`
	CountryProfiles         map[string]CountryTuitionProfile `yaml:"country_profiles" json:"country_profiles"`
}

type religionTableSnapshot struct {
	profiles  map[string]CountryReligionProfile
	churchTax map[string]*ChurchTaxRule
	heritage  map[string][]ReligionWeight
	city      map[string][]ReligionWeight
	isoList   []string
}

type tuitionTableSnapshot struct {
	tierMap  map[string]InstitutionTier
	profiles map[string]CountryTuitionProfile
}

var (
	religionRegistry atomic.Pointer[religionTableSnapshot]
	tuitionRegistry  atomic.Pointer[tuitionTableSnapshot]
)

// SetReligionData atomically replaces the active religion tables with an immutable copy from pack YAML.
func SetReligionData(data *ReligionTableData) {
	if data == nil {
		religionRegistry.Store(nil)
		return
	}
	snap := &religionTableSnapshot{
		profiles:  make(map[string]CountryReligionProfile, len(data.CountryProfiles)),
		churchTax: make(map[string]*ChurchTaxRule, 12),
		heritage:  make(map[string][]ReligionWeight, len(data.HeritageConditionals)),
		city:      make(map[string][]ReligionWeight, len(data.CityConditionals)),
		isoList:   make([]string, 0, len(data.CountryProfiles)),
	}
	for k, p := range data.CountryProfiles {
		iso := strings.ToUpper(strings.TrimSpace(k))
		if iso == "" {
			continue
		}
		p.ISO3 = iso
		p.Affiliations = slices.Clone(p.Affiliations)
		if p.ChurchTax != nil {
			ct := *p.ChurchTax
			ct.CountryISO3 = iso
			ct.AltCitySlugs = slices.Clone(ct.AltCitySlugs)
			ct.TaxedReligions = slices.Clone(ct.TaxedReligions)
			p.ChurchTax = &ct
			snap.churchTax[iso] = &ct
		}
		snap.profiles[iso] = p
		snap.isoList = append(snap.isoList, iso)
	}
	slices.Sort(snap.isoList)
	for k, w := range data.HeritageConditionals {
		snap.heritage[k] = slices.Clone(w)
	}
	for k, w := range data.CityConditionals {
		snap.city[k] = slices.Clone(w)
	}
	religionRegistry.Store(snap)
}

// HasReligionData reports whether pack religion tables have been hydrated.
func HasReligionData() bool {
	return religionRegistry.Load() != nil
}

// SetTuitionData atomically replaces the active tuition tables with an immutable copy from pack YAML.
func SetTuitionData(data *TuitionTableData) {
	if data == nil {
		tuitionRegistry.Store(nil)
		return
	}
	snap := &tuitionTableSnapshot{
		tierMap:  make(map[string]InstitutionTier, len(data.Tier1GlobalElite)+len(data.Tier2NationalFlagship)+len(data.Tier3StandardRegional)+len(data.Tier4OpenUnderresourced)),
		profiles: make(map[string]CountryTuitionProfile, len(data.CountryProfiles)),
	}
	for _, iso := range data.Tier1GlobalElite {
		snap.tierMap[strings.ToUpper(strings.TrimSpace(iso))] = UniTier1GlobalElite
	}
	for _, iso := range data.Tier2NationalFlagship {
		snap.tierMap[strings.ToUpper(strings.TrimSpace(iso))] = UniTier2NationalFlagship
	}
	for _, iso := range data.Tier3StandardRegional {
		snap.tierMap[strings.ToUpper(strings.TrimSpace(iso))] = UniTier3StandardRegional
	}
	for _, iso := range data.Tier4OpenUnderresourced {
		snap.tierMap[strings.ToUpper(strings.TrimSpace(iso))] = UniTier4OpenUnderresourced
	}
	for k, p := range data.CountryProfiles {
		iso := strings.ToUpper(strings.TrimSpace(k))
		if iso == "" {
			continue
		}
		p.ISO3 = iso
		snap.profiles[iso] = p
		if _, exists := snap.tierMap[iso]; !exists && p.MaxUniTier != "" {
			snap.tierMap[iso] = p.MaxUniTier
		}
	}
	tuitionRegistry.Store(snap)
}

// HasTuitionData reports whether pack tuition tables have been hydrated.
func HasTuitionData() bool {
	return tuitionRegistry.Load() != nil
}

// ExportReligionData exports the currently active religion tables for canonical YAML generation.
func ExportReligionData() ReligionTableData {
	snap := religionRegistry.Load()
	if snap == nil {
		return ReligionTableData{
			CountryProfiles:      map[string]CountryReligionProfile{},
			HeritageConditionals: map[string][]ReligionWeight{},
			CityConditionals:     map[string][]ReligionWeight{},
		}
	}
	out := ReligionTableData{
		CountryProfiles:      make(map[string]CountryReligionProfile, len(snap.profiles)),
		HeritageConditionals: make(map[string][]ReligionWeight, len(snap.heritage)),
		CityConditionals:     make(map[string][]ReligionWeight, len(snap.city)),
	}
	for k, p := range snap.profiles {
		p.Affiliations = slices.Clone(p.Affiliations)
		if p.ChurchTax != nil {
			ct := *p.ChurchTax
			ct.AltCitySlugs = slices.Clone(ct.AltCitySlugs)
			ct.TaxedReligions = slices.Clone(ct.TaxedReligions)
			p.ChurchTax = &ct
		}
		out.CountryProfiles[k] = p
	}
	for k, w := range snap.heritage {
		out.HeritageConditionals[k] = slices.Clone(w)
	}
	for k, w := range snap.city {
		out.CityConditionals[k] = slices.Clone(w)
	}
	return out
}

// ExportTuitionData exports the currently active 186-country tuition tables for canonical YAML generation.
func ExportTuitionData() TuitionTableData {
	m := All186MaxUniTierMap()
	out := TuitionTableData{
		CountryProfiles: make(map[string]CountryTuitionProfile, len(m)),
	}
	for iso, tier := range m {
		switch tier {
		case UniTier1GlobalElite:
			out.Tier1GlobalElite = append(out.Tier1GlobalElite, iso)
		case UniTier2NationalFlagship:
			out.Tier2NationalFlagship = append(out.Tier2NationalFlagship, iso)
		case UniTier3StandardRegional:
			out.Tier3StandardRegional = append(out.Tier3StandardRegional, iso)
		case UniTier4OpenUnderresourced:
			out.Tier4OpenUnderresourced = append(out.Tier4OpenUnderresourced, iso)
		}
		out.CountryProfiles[iso] = CountryTuitionProfileFor(iso)
	}
	slices.Sort(out.Tier1GlobalElite)
	slices.Sort(out.Tier2NationalFlagship)
	slices.Sort(out.Tier3StandardRegional)
	slices.Sort(out.Tier4OpenUnderresourced)
	return out
}
