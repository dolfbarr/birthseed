package sim

import (
	"context"
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

// HallOfFameSummaryView provides paginated, filterable cross-life aggregates scaling cleanly to 3,000+ archived runs (v2.14.0 D2).
type HallOfFameSummaryView struct {
	TotalLives           int                        `json:"total_lives"`
	FilteredLives        int                        `json:"filtered_lives"`
	Offset               int                        `json:"offset"`
	Limit                int                        `json:"limit"`
	AverageAge           float64                    `json:"average_age"`
	MaxAge               int                        `json:"max_age"`
	HighestNetWorthUSD   kernel.Amount              `json:"highest_net_worth_usd"`
	TotalCharityUSD      kernel.Amount              `json:"total_charity_usd"`
	MaxDynastyGen        int                        `json:"max_dynasty_gen"`
	UniqueBirthCountries int                        `json:"unique_birth_countries"`
	IronmanRuns          int                        `json:"ironman_runs"`
	GoldMedals           int                        `json:"gold_medals"`
	Entries              []storage.HallOfFameRecord `json:"entries"`
}

// LifeComparisonDiff presents a side-by-side comparison of two Hall of Fame lives.
type LifeComparisonDiff struct {
	LifeA          storage.HallOfFameRecord `json:"life_a"`
	LifeB          storage.HallOfFameRecord `json:"life_b"`
	AgeDelta       int                      `json:"age_delta"`
	PeakNWDeltaUSD kernel.Amount            `json:"peak_nw_delta_usd"`
	ChildrenDelta  int                      `json:"children_delta"`
	CountriesDelta int                      `json:"countries_delta"`
	CharityDelta   kernel.Amount            `json:"charity_delta"`
	SameCountry    bool                     `json:"same_country"`
}

// QueryHallOfFameSummary computes local SQLite aggregates and returns a paginated slice of Hall of Fame records.
func (e *Engine) QueryHallOfFameSummary(filterMode, sortBy, search string, offset, limit int) HallOfFameSummaryView {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}
	out := HallOfFameSummaryView{Offset: offset, Limit: limit}
	if e == nil || e.timelineStore == nil {
		return out
	}
	rows, err := e.timelineStore.QueryHallOfFame(context.Background(), storage.HallOfFameFilter{
		FilterMode: filterMode,
		SortBy:     sortBy,
		Limit:      5000,
	})
	if err != nil || len(rows) == 0 {
		return out
	}
	out.TotalLives = len(rows)
	q := strings.ToLower(strings.TrimSpace(search))
	filtered := make([]storage.HallOfFameRecord, 0, len(rows))
	birthSet := make(map[string]struct{})
	var ageSum int64
	for _, r := range rows {
		if q != "" {
			if !strings.Contains(strings.ToLower(r.FullNameEN), q) &&
				!strings.Contains(strings.ToLower(r.FullNameRU), q) &&
				!strings.Contains(strings.ToLower(r.BirthCountryISO3), q) &&
				!strings.Contains(strings.ToLower(r.FinalCountryISO3), q) {
				continue
			}
		}
		filtered = append(filtered, r)
		ageSum += int64(r.AgeYears)
		if r.AgeYears > out.MaxAge {
			out.MaxAge = r.AgeYears
		}
		if r.PeakNetWorthUSD > out.HighestNetWorthUSD {
			out.HighestNetWorthUSD = r.PeakNetWorthUSD
		}
		out.TotalCharityUSD += r.TotalCharityUSD
		if r.DynastyGeneration > out.MaxDynastyGen {
			out.MaxDynastyGen = r.DynastyGeneration
		}
		if r.BirthCountryISO3 != "" {
			birthSet[r.BirthCountryISO3] = struct{}{}
		}
		if r.IsIronman {
			out.IronmanRuns++
		}
		if r.ScenarioMedal == "gold" {
			out.GoldMedals++
		}
	}
	out.FilteredLives = len(filtered)
	out.UniqueBirthCountries = len(birthSet)
	if len(filtered) > 0 {
		out.AverageAge = math.Round(float64(ageSum)/float64(len(filtered))*10.0) / 10.0
	}
	if offset < len(filtered) {
		end := min(offset+limit, len(filtered))
		out.Entries = slices.Clone(filtered[offset:end])
	}
	return out
}

// CompareTwoLives computes a deterministic side-by-side comparison between two archived Hall of Fame lives.
func (e *Engine) CompareTwoLives(idA, idB string) (LifeComparisonDiff, bool) {
	if e == nil || e.timelineStore == nil || idA == "" || idB == "" {
		return LifeComparisonDiff{}, false
	}
	rows, err := e.timelineStore.QueryHallOfFame(context.Background(), storage.HallOfFameFilter{
		FilterMode: "all",
		SortBy:     "recent",
		Limit:      5000,
	})
	if err != nil {
		return LifeComparisonDiff{}, false
	}
	var a, b storage.HallOfFameRecord
	var hasA, hasB bool
	for _, r := range rows {
		if r.ID == idA {
			a = r
			hasA = true
		}
		if r.ID == idB {
			b = r
			hasB = true
		}
	}
	if !hasA || !hasB {
		return LifeComparisonDiff{}, false
	}
	return LifeComparisonDiff{
		LifeA:          a,
		LifeB:          b,
		AgeDelta:       a.AgeYears - b.AgeYears,
		PeakNWDeltaUSD: a.PeakNetWorthUSD - b.PeakNetWorthUSD,
		ChildrenDelta:  a.ChildrenCount - b.ChildrenCount,
		CountriesDelta: a.CountriesLived - b.CountriesLived,
		CharityDelta:   a.TotalCharityUSD - b.TotalCharityUSD,
		SameCountry:    a.BirthCountryISO3 != "" && a.BirthCountryISO3 == b.BirthCountryISO3,
	}, true
}
