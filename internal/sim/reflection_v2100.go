package sim

import (
	"context"
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

// LifeReflectionMetric compares one actor outcome against an embedded offline UN WPP/World Bank/OECD benchmark.
type LifeReflectionMetric struct {
	ID            string  `json:"id"`
	Label         string  `json:"label"`
	ActorValue    string  `json:"actor_value"`
	BenchmarkText string  `json:"benchmark_text"`
	DeltaText     string  `json:"delta_text"`
	SourceNote    string  `json:"source_note"`
	ScorePct      float64 `json:"score_pct"`
}

// MilestoneAlbumEntry represents one curated card in the offline End-of-Life Milestone Album.
type MilestoneAlbumEntry struct {
	ID       string      `json:"id"`
	Kind     string      `json:"kind"`
	Tick     kernel.Tick `json:"tick"`
	AgeYears int         `json:"age_years"`
	Title    string      `json:"title"`
	Detail   string      `json:"detail"`
	Echoed   bool        `json:"echoed"`
}

// LifeReflectionView is the 100% offline End-of-Life Milestone Album & SDG / Birth-Cohort Reflection view (v2.10.0).
type LifeReflectionView struct {
	BirthCountryISO3       string                 `json:"birth_country_iso3"`
	BirthCountryName       string                 `json:"birth_country_name"`
	AgeYears               int                    `json:"age_years"`
	BirthLifeExpectancy    float64                `json:"birth_life_expectancy"`
	BirthUpperSecRate      float64                `json:"birth_upper_sec_rate"`
	BirthIncomeGini        float64                `json:"birth_income_gini"`
	CountriesVisited       int                    `json:"countries_visited"`
	MemoryAnchorsTotal     int                    `json:"memory_anchors_total"`
	MemoryAnchorsEchoed    int                    `json:"memory_anchors_echoed"`
	CreativeWorksCount     int                    `json:"creative_works_count"`
	CreativeAwardsCount    int                    `json:"creative_awards_count"`
	LocalHallRunsCount     int                    `json:"local_hall_runs_count"`
	LocalHallWealthPct     float64                `json:"local_hall_wealth_pct"`
	LocalHallLongevityPct  float64                `json:"local_hall_longevity_pct"`
	Metrics                []LifeReflectionMetric `json:"metrics"`
	Album                  []MilestoneAlbumEntry  `json:"album"`
	SummaryNote            string                 `json:"summary_note"`
	OfflinePrivacyFootnote string                 `json:"offline_privacy_footnote"`
}

// QueryLifeReflection computes an entirely offline birth-cohort & SDG reflection alongside
// the character's Milestone Album and optional local SQLite Hall of Fame percentile.
func (e *Engine) QueryLifeReflection(lang string) LifeReflectionView {
	if lang != "ru" {
		lang = "en"
	}
	v := LifeReflectionView{}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return v
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !okPC {
		return v
	}

	v.AgeYears = pc.AgeYears
	v.CountriesVisited = len(pc.VisitedISO3s)
	v.MemoryAnchorsTotal = len(pc.MemoryAnchors)
	for _, a := range pc.MemoryAnchors {
		if a.Echoed {
			v.MemoryAnchorsEchoed++
		}
	}
	if cs, okCS, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, e.Components, modern.CompCreative); okCS {
		v.CreativeWorksCount = len(cs.Catalog)
		v.CreativeAwardsCount = cs.TotalAwards
	}

	// Resolve birth country embedded UN WPP / World Bank / OECD benchmarks (fallback to residence country).
	var birthCC modern.CountryComponent
	var hasBirthCC bool
	resolveCountryForCity := func(cityID, fallbackCountryID kernel.EntityID) (modern.CountryComponent, string, bool) {
		if cityID != 0 {
			if cEnt := ws.Entities.Get(cityID); cEnt != nil {
				if city, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okC && city.CountryID != 0 {
					if ctEnt := ws.Entities.Get(city.CountryID); ctEnt != nil {
						if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okCC {
							return cc, e.RenderTextRef(lang, ctEnt.NameRef), true
						}
					}
				}
			}
		}
		if fallbackCountryID != 0 {
			if ctEnt := ws.Entities.Get(fallbackCountryID); ctEnt != nil {
				if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okCC {
					return cc, e.RenderTextRef(lang, ctEnt.NameRef), true
				}
			}
		}
		return modern.CountryComponent{}, "", false
	}
	birthCC, v.BirthCountryName, hasBirthCC = resolveCountryForCity(pc.BirthCityID, pc.ResidenceCountryID)
	if hasBirthCC {
		v.BirthCountryISO3 = birthCC.ISO3
		v.BirthLifeExpectancy = birthCC.LifeExpectancy
		v.BirthUpperSecRate = birthCC.UpperSecCompletionRate
		v.BirthIncomeGini = birthCC.IncomeGini
	}
	if v.BirthLifeExpectancy <= 0 {
		v.BirthLifeExpectancy = 73.0
	}
	if v.BirthUpperSecRate <= 0 {
		v.BirthUpperSecRate = 0.65
	}
	if v.BirthIncomeGini <= 0 {
		v.BirthIncomeGini = 0.36
	}

	eduVal := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	nwUSD := e.NetWorthUSD(actor.ID)

	// 1. Longevity vs Birth-Country UN WPP Life Expectancy
	lifeDiff := float64(pc.AgeYears) - v.BirthLifeExpectancy
	unitY := e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.unit_years", nil))
	lifeDelta := fmt.Sprintf("%+.1f %s", lifeDiff, unitY)
	lifeActor := fmt.Sprintf("%d %s", pc.AgeYears, unitY)
	lifeBench := fmt.Sprintf("%.1f %s", v.BirthLifeExpectancy, unitY)
	v.Metrics = append(v.Metrics, LifeReflectionMetric{
		ID:            "longevity",
		Label:         e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.longevity", nil)),
		ActorValue:    lifeActor,
		BenchmarkText: lifeBench,
		DeltaText:     lifeDelta,
		SourceNote:    "UN WPP",
		ScorePct:      kernel.Clamp((float64(pc.AgeYears)/math.Max(1, v.BirthLifeExpectancy))*75.0, 0, 100),
	})

	// 2. Education attainment vs UNESCO/World Bank Upper-Secondary completion benchmark
	upperSecPct := v.BirthUpperSecRate * 100.0
	eduBench := fmt.Sprintf("%.0f%%", upperSecPct)
	eduDelta := fmt.Sprintf("%+.0f", eduVal-upperSecPct*0.6)
	v.Metrics = append(v.Metrics, LifeReflectionMetric{
		ID:            "education",
		Label:         e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.education", nil)),
		ActorValue:    fmt.Sprintf("%.0f/100", eduVal),
		BenchmarkText: eduBench,
		DeltaText:     eduDelta,
		SourceNote:    "World Bank / OECD",
		ScorePct:      kernel.Clamp(eduVal, 0, 100),
	})

	// 3. Birth-country Income Gini context (SDG 10)
	giniKey := "modern.reflection.gini.moderate"
	if v.BirthIncomeGini >= 0.45 {
		giniKey = "modern.reflection.gini.high"
	} else if v.BirthIncomeGini <= 0.30 {
		giniKey = "modern.reflection.gini.low"
	}
	giniLabel := e.RenderTextRef(lang, kernel.NewTextRef(giniKey, nil))
	v.Metrics = append(v.Metrics, LifeReflectionMetric{
		ID:            "income_gini",
		Label:         e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.income_gini", nil)),
		ActorValue:    fmt.Sprintf("%.2f", v.BirthIncomeGini),
		BenchmarkText: giniLabel,
		DeltaText:     v.BirthCountryISO3,
		SourceNote:    "World Bank SDG 10",
		ScorePct:      kernel.Clamp((1.0-v.BirthIncomeGini)*100.0, 0, 100),
	})

	// 4. Global horizon & mobility
	visited := max(1, v.CountriesVisited)
	v.Metrics = append(v.Metrics, LifeReflectionMetric{
		ID:            "mobility",
		Label:         e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.mobility", nil)),
		ActorValue:    fmt.Sprintf("%d", visited),
		BenchmarkText: "186",
		DeltaText:     fmt.Sprintf("%.1f%%", float64(visited)/186.0*100.0),
		SourceNote:    "Local World Atlas",
		ScorePct:      kernel.Clamp(float64(visited)/25.0*100.0, 0, 100),
	})

	// 5. Multi-decade Memory Anchors & Echoes
	echoPct := 0.0
	if v.MemoryAnchorsTotal > 0 {
		echoPct = float64(v.MemoryAnchorsEchoed) / float64(v.MemoryAnchorsTotal) * 100.0
	}
	v.Metrics = append(v.Metrics, LifeReflectionMetric{
		ID:            "echoes",
		Label:         e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.echoes", nil)),
		ActorValue:    fmt.Sprintf("%d/%d", v.MemoryAnchorsEchoed, v.MemoryAnchorsTotal),
		BenchmarkText: fmt.Sprintf("%d max", modern.MaxMemoryAnchors),
		DeltaText:     fmt.Sprintf("%.0f%%", echoPct),
		SourceNote:    "Memory Anchors",
		ScorePct:      kernel.Clamp(echoPct, 0, 100),
	})

	// 6. Optional local SQLite Hall of Fame percentile (strictly local, zero network).
	if e.timelineStore != nil {
		if rows, err := e.timelineStore.QueryHallOfFame(context.Background(), storage.HallOfFameFilter{
			FilterMode: "all",
			SortBy:     "net_worth",
			Limit:      500,
		}); err == nil && len(rows) > 0 {
			v.LocalHallRunsCount = len(rows)
			belowNW := 0
			belowAge := 0
			for _, r := range rows {
				if nwUSD >= r.PeakNetWorthUSD {
					belowNW++
				}
				if pc.AgeYears >= r.AgeYears {
					belowAge++
				}
			}
			v.LocalHallWealthPct = math.Round(float64(belowNW)/float64(len(rows))*1000.0) / 10.0
			v.LocalHallLongevityPct = math.Round(float64(belowAge)/float64(len(rows))*1000.0) / 10.0
			v.Metrics = append(v.Metrics, LifeReflectionMetric{
				ID:            "hall_rank",
				Label:         e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.hall_rank", nil)),
				ActorValue:    fmt.Sprintf("P%.0f", v.LocalHallWealthPct),
				BenchmarkText: fmt.Sprintf("%d runs", v.LocalHallRunsCount),
				DeltaText:     fmt.Sprintf("Age P%.0f", v.LocalHallLongevityPct),
				SourceNote:    "Local Hall of Fame",
				ScorePct:      v.LocalHallWealthPct,
			})
		}
	}

	// Build Milestone Album (up to 12 curated entries from MemoryAnchors sorted chronologically).
	anchors := slices.Clone(pc.MemoryAnchors)
	slices.SortFunc(anchors, func(a, b modern.MemoryAnchor) int {
		if a.Tick != b.Tick {
			if a.Tick < b.Tick {
				return -1
			}
			return 1
		}
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})
	for _, a := range anchors {
		if len(v.Album) >= 12 {
			break
		}
		cityName := ""
		if a.CityID != 0 {
			if cEnt := ws.Entities.Get(a.CityID); cEnt != nil {
				cityName = e.RenderTextRef(lang, cEnt.NameRef)
			}
		}
		title := e.anchorKindLabel(lang, a.Kind)
		detail := cityName
		if a.Tag != "" {
			if detail != "" {
				detail += " · " + a.Tag
			} else {
				detail = a.Tag
			}
		}
		v.Album = append(v.Album, MilestoneAlbumEntry{
			ID:       a.ID,
			Kind:     a.Kind,
			Tick:     a.Tick,
			AgeYears: a.AgeYears,
			Title:    title,
			Detail:   detail,
			Echoed:   a.Echoed,
		})
	}

	v.SummaryNote = e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.summary_note", map[string]kernel.ParamValue{
		"Country": kernel.StrParam(v.BirthCountryName),
		"LE":      kernel.StrParam(fmt.Sprintf("%.1f", v.BirthLifeExpectancy)),
		"Gini":    kernel.StrParam(fmt.Sprintf("%.2f", v.BirthIncomeGini)),
		"Total":   kernel.IntParam(int64(v.MemoryAnchorsTotal)),
		"Echoed":  kernel.IntParam(int64(v.MemoryAnchorsEchoed)),
	}))
	v.OfflinePrivacyFootnote = e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.offline_footnote", nil))
	return v
}

func (e *Engine) anchorKindLabel(lang, kind string) string {
	switch kind {
	case modern.AnchorKindChildhood,
		modern.AnchorKindMentor,
		modern.AnchorKindUniversity,
		modern.AnchorKindCareer,
		modern.AnchorKindMigration,
		modern.AnchorKindFamily,
		modern.AnchorKindBusiness,
		modern.AnchorKindCreative,
		modern.AnchorKindCrisis,
		modern.AnchorKindCivic:
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.anchor.kind."+kind, nil))
	default:
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.anchor.kind.default", nil))
	}
}
