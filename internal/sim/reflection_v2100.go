package sim

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

// QuirkyTriviaItem stores one fun lifetime counter rendered on the Death Screen ("Life in Quirky Numbers").
type QuirkyTriviaItem struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Value string `json:"value"`
}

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
	BirthCountryISO3       string                     `json:"birth_country_iso3"`
	BirthCountryName       string                     `json:"birth_country_name"`
	AgeYears               int                        `json:"age_years"`
	BirthLifeExpectancy    float64                    `json:"birth_life_expectancy"`
	BirthUpperSecRate      float64                    `json:"birth_upper_sec_rate"`
	BirthIncomeGini        float64                    `json:"birth_income_gini"`
	CountriesVisited       int                        `json:"countries_visited"`
	MemoryAnchorsTotal     int                        `json:"memory_anchors_total"`
	MemoryAnchorsEchoed    int                        `json:"memory_anchors_echoed"`
	CreativeWorksCount     int                        `json:"creative_works_count"`
	CreativeAwardsCount    int                        `json:"creative_awards_count"`
	LocalHallRunsCount     int                        `json:"local_hall_runs_count"`
	LocalHallWealthPct     float64                    `json:"local_hall_wealth_pct"`
	LocalHallLongevityPct  float64                    `json:"local_hall_longevity_pct"`
	Metrics                []LifeReflectionMetric     `json:"metrics"`
	Album                  []MilestoneAlbumEntry      `json:"album"`
	UnachievedDreams       []string                   `json:"unachieved_dreams,omitempty"`
	EstrangedKin           []string                   `json:"estranged_kin,omitempty"`
	Farewells              []string                   `json:"farewells,omitempty"`
	QuirkyTrivia           []QuirkyTriviaItem         `json:"quirky_trivia,omitempty"`
	CustomNickname         string                     `json:"custom_nickname,omitempty"`
	CustomEpitaph          string                     `json:"custom_epitaph,omitempty"`
	HeirLetter             string                     `json:"heir_letter,omitempty"`
	FuneralWishes          string                     `json:"funeral_wishes,omitempty"`
	CrisisHelplines        []modern.CrisisHelpline    `json:"crisis_helplines,omitempty"`
	CohortPeers            []modern.CohortPeerSummary `json:"cohort_peers,omitempty"`
	HumanitarianNGOs       []modern.HumanitarianNGO   `json:"humanitarian_ngos,omitempty"`
	BiographyPrompt        string                     `json:"biography_prompt,omitempty"`
	PlainTextSummary       string                     `json:"plain_text_summary,omitempty"`
	SummaryNote            string                     `json:"summary_note"`
	OfflinePrivacyFootnote string                     `json:"offline_privacy_footnote"`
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
		SourceNote:    e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.src.un_wpp", nil)),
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
		SourceNote:    e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.src.wb_oecd", nil)),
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
	giniCountryDelta := v.BirthCountryName
	if giniCountryDelta == "" {
		giniCountryDelta = v.BirthCountryISO3
	}
	v.Metrics = append(v.Metrics, LifeReflectionMetric{
		ID:            "income_gini",
		Label:         e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.income_gini", nil)),
		ActorValue:    fmt.Sprintf("%.2f", v.BirthIncomeGini),
		BenchmarkText: giniLabel,
		DeltaText:     giniCountryDelta,
		SourceNote:    e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.src.wb_sdg10", nil)),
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
		SourceNote:    e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.src.local_atlas", nil)),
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
		BenchmarkText: e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.bench_max", map[string]kernel.ParamValue{"Max": kernel.IntParam(modern.MaxMemoryAnchors)})),
		DeltaText:     fmt.Sprintf("%.0f%%", echoPct),
		SourceNote:    e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.src.memory_anchors", nil)),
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
				BenchmarkText: e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.bench_runs", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(v.LocalHallRunsCount))})),
				DeltaText:     e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.delta_age_pct", map[string]kernel.ParamValue{"Pct": kernel.IntParam(int64(math.Round(v.LocalHallLongevityPct)))})),
				SourceNote:    e.RenderTextRef(lang, kernel.NewTextRef("modern.reflection.src.local_hof", nil)),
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
		tagLabel := e.localizeAnchorTag(lang, a)
		if tagLabel != "" {
			if detail != "" {
				detail += " · " + tagLabel
			} else {
				detail = tagLabel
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

	// v2.14.0 D1: Explicit Death-Screen Epilogue (UnachievedDreams, EstrangedKin, Farewells, QuirkyTrivia, Helplines, Offline Exports).
	v.CustomNickname = pc.CustomNickname
	v.CustomEpitaph = pc.CustomEpitaph
	v.HeirLetter = pc.HeirLetter
	v.FuneralWishes = pc.FuneralWishes

	// 1. UnachievedDreams: uncompleted BucketList goals, unfulfilled ChildhoodDreamTrack, and un-echoed high-weight MemoryAnchors.
	if pc.ChildhoodDreamTrack != "" && !pc.ChildhoodDreamFulfilled {
		v.UnachievedDreams = append(v.UnachievedDreams, e.RenderTextRef(lang, kernel.NewTextRef("modern.epilogue.unfulfilled_dream", map[string]kernel.ParamValue{
			"Track": kernel.RefParam(kernel.NewTextRef("modern.track."+pc.ChildhoodDreamTrack, nil)),
		})))
	}
	for _, bg := range pc.BucketList {
		if !bg.Completed {
			v.UnachievedDreams = append(v.UnachievedDreams, e.RenderTextRef(lang, kernel.NewTextRef("modern.bucket.goal."+bg.GoalID, nil)))
		}
	}
	for _, a := range anchors {
		if !a.Echoed && a.Weight >= 2 && len(v.UnachievedDreams) < 6 {
			v.UnachievedDreams = append(v.UnachievedDreams, e.anchorKindLabel(lang, a.Kind))
		}
	}

	// 2. EstrangedKin (Strength < 25) & 3. Farewells (closest living spouse/partner/children/confidants Strength >= 65).
	estrangedKinds := []string{kernel.RelParent, kernel.RelChild, kernel.RelSibling, kernel.RelInLaw, kernel.RelExSpouse}
	farewellKinds := []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelChild, kernel.RelParent, kernel.RelSibling, kernel.RelFriend}
	seenEstranged := make(map[kernel.EntityID]bool)
	seenFarewell := make(map[kernel.EntityID]bool)
	type farewellCand struct {
		id       kernel.EntityID
		strength float64
		kind     string
	}
	var farewells []farewellCand
	for _, k := range estrangedKinds {
		for _, edge := range ws.Graph.Outgoing(actor.ID, k) {
			otherID := edge.OtherEnd(actor.ID)
			if seenEstranged[otherID] || (edge.Strength >= 25 && !modern.IsEstrangedEdge(edge)) {
				continue
			}
			other := ws.Entities.Get(otherID)
			if other == nil {
				continue
			}
			seenEstranged[otherID] = true
			v.EstrangedKin = append(v.EstrangedKin, e.RenderTextRef(lang, kernel.NewTextRef("modern.epilogue.estranged_entry", map[string]kernel.ParamValue{
				"Name":     kernel.EntityParam(otherID),
				"Relation": kernel.StrParam(e.ResolveRelationLabel(lang, k, actor.ID, otherID)),
			})))
		}
	}
	for _, k := range farewellKinds {
		for _, edge := range ws.Graph.Outgoing(actor.ID, k) {
			otherID := edge.OtherEnd(actor.ID)
			if seenFarewell[otherID] || edge.Strength < 65 {
				continue
			}
			other := ws.Entities.Get(otherID)
			if other == nil || !other.Alive {
				continue
			}
			seenFarewell[otherID] = true
			farewells = append(farewells, farewellCand{id: otherID, strength: edge.Strength, kind: k})
		}
	}
	slices.SortFunc(farewells, func(a, b farewellCand) int {
		if a.strength > b.strength {
			return -1
		}
		if a.strength < b.strength {
			return 1
		}
		if a.id < b.id {
			return -1
		}
		return 1
	})
	actorArch := modern.ArchetypeFor(modern.ComputeLiveTypology(ws, e.Components, actor.ID))
	for i := 0; i < len(farewells) && i < 4; i++ {
		fc := farewells[i]
		toneKey := actorArch.FarewellKey
		if i > 0 {
			if spEnt := ws.Entities.Get(fc.id); spEnt != nil {
				if spPC, okSP, _ := kernel.GetComponent[modern.PersonComponent](spEnt, e.Components, modern.CompPerson); okSP {
					modern.EnsurePersonTypology(&spPC)
					toneKey = modern.ArchetypeFor(spPC.Typology).FarewellKey
				}
			}
		}
		v.Farewells = append(v.Farewells, e.RenderTextRef(lang, kernel.NewTextRef("modern.epilogue.farewell_typed", map[string]kernel.ParamValue{
			"Person":   kernel.EntityParam(fc.id),
			"Relation": kernel.StrParam(e.ResolveRelationLabel(lang, fc.kind, actor.ID, fc.id)),
			"Tone":     kernel.RefParam(kernel.NewTextRef(toneKey, nil)),
		})))
	}
	if len(v.Farewells) == 0 {
		v.Farewells = append(v.Farewells, e.RenderTextRef(lang, kernel.NewTextRef("modern.epilogue.farewell_solitude", nil)))
	}
	// v2.19.0 I1: Terminal Hospice / Palliative Care & Advance Directive/DNR reflection inside Death-Screen Farewells.
	if hc, okHC, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth); okHC && hc.Palliative != nil {
		if hc.Palliative.ElectedHospice {
			v.Farewells = append(v.Farewells, e.RenderTextRef(lang, kernel.NewTextRef("modern.epilogue.v2190_farewell_hospice", nil)))
		}
		if hc.Palliative.AdvanceDirectiveDNR {
			v.Farewells = append(v.Farewells, e.RenderTextRef(lang, kernel.NewTextRef("modern.epilogue.v2190_farewell_dnr", nil)))
		}
	}

	// 4. QuirkyTrivia ("Life in Quirky Numbers").
	lm := modern.LifetimeMetrics{}
	if pc.LifetimeMetrics != nil {
		lm = *pc.LifetimeMetrics
	}
	if lm.FlightsTaken < pc.TripsTaken {
		lm.FlightsTaken = pc.TripsTaken
	}
	v.QuirkyTrivia = []QuirkyTriviaItem{
		{ID: "coffees", Label: e.RenderTextRef(lang, kernel.NewTextRef("modern.trivia.coffees", nil)), Value: fmt.Sprintf("%d", lm.CoffeesOrTeas)},
		{ID: "books", Label: e.RenderTextRef(lang, kernel.NewTextRef("modern.trivia.books", nil)), Value: fmt.Sprintf("%d", lm.BooksRead)},
		{ID: "flights", Label: e.RenderTextRef(lang, kernel.NewTextRef("modern.trivia.flights", nil)), Value: fmt.Sprintf("%d", lm.FlightsTaken)},
		{ID: "pets", Label: e.RenderTextRef(lang, kernel.NewTextRef("modern.trivia.pets", nil)), Value: fmt.Sprintf("%d", lm.PetsLoved)},
		{ID: "years_worked", Label: e.RenderTextRef(lang, kernel.NewTextRef("modern.trivia.years_worked", nil)), Value: fmt.Sprintf("%d", lm.YearsWorked)},
	}

	// 5. Offline localized Crisis Helplines.
	resISO := v.BirthCountryISO3
	if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
		if rcc, okR, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okR && rcc.ISO3 != "" {
			resISO = rcc.ISO3
		}
	}
	helplines := modern.LookupCrisisHelplines(resISO)
	for i := range helplines {
		if helplines[i].NameKey != "" {
			if rendered := e.RenderTextRef(lang, kernel.NewTextRef(helplines[i].NameKey, nil)); rendered != "" && rendered != helplines[i].NameKey {
				helplines[i].Name = rendered
			}
		}
	}
	v.CrisisHelplines = helplines

	// 6. v2.15.0 E5: 3 Deterministic Offline Cohort Peers & Offline Humanitarian NGO Directory ("The World This Life Met").
	peers := modern.GenerateCohortPeers(ws.Seed, actor.ID, pc.AgeYears, lang)
	for i := range peers {
		if peers[i].NameKey != "" {
			if rendered := e.RenderTextRef(lang, kernel.NewTextRef(peers[i].NameKey, nil)); rendered != "" && !strings.HasPrefix(rendered, "[missing:") {
				peers[i].Name = rendered
			}
		}
		if peers[i].CountryKey != "" {
			if rendered := e.RenderTextRef(lang, kernel.NewTextRef(peers[i].CountryKey, nil)); rendered != "" && !strings.HasPrefix(rendered, "[missing:") {
				peers[i].CountryName = rendered
			}
		}
		peers[i].SummaryText = e.RenderTextRef(lang, kernel.NewTextRef(peers[i].MilestoneKey, nil))
	}
	v.CohortPeers = peers

	ngoCtx := modern.NGOMatchContext{
		HadStatelessness:     pc.StatelessCohortID != "",
		HadUnregisteredBirth: !pc.IsBirthRegistered(),
		HadWASHOrPoverty:     pc.FamilyWealthClass == modern.FamilyClassExtremePoverty || pc.StartingWealthTier == modern.FamilyClassExtremePoverty,
		HadWarOrDisaster:     pc.ClimateTPSUntilTick > 0,
	}
	if hc, okH, _ := kernel.BorrowComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth); okH && len(hc.Chronics) > 0 {
		ngoCtx.HadSevereHealth = true
	}
	ngos := modern.MatchHumanitarianNGOs(ngoCtx)
	for i := range ngos {
		if ngos[i].NameKey != "" {
			if rendered := e.RenderTextRef(lang, kernel.NewTextRef(ngos[i].NameKey, nil)); rendered != "" && !strings.HasPrefix(rendered, "[missing:") {
				ngos[i].Name = rendered
			}
		}
		ngos[i].FocusText = e.RenderTextRef(lang, kernel.NewTextRef(ngos[i].FocusKey, nil))
	}
	v.HumanitarianNGOs = ngos

	v.BiographyPrompt = e.BuildBiographyPrompt(lang)
	v.PlainTextSummary = e.BuildPlainTextLifeSummary(lang)
	return v
}

// BuildBiographyPrompt returns a compact, 100% offline structured summary + literary prompt
// that users can copy locally to any external AI ("Copy Prompt for External AI").
func (e *Engine) BuildBiographyPrompt(lang string) string {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return ""
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return ""
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok {
		return ""
	}
	name := pc.FullNameEN
	if lang == "ru" && pc.FullNameRU != "" {
		name = pc.FullNameRU
	}
	if pc.CustomNickname != "" {
		name = fmt.Sprintf("%s (%q)", name, pc.CustomNickname)
	}
	nwStr := e.FormatDisplayMoney(e.NetWorthUSD(actor.ID), kernel.ReserveCurrency)
	var b strings.Builder
	b.WriteString(e.RenderTextRef(lang, kernel.NewTextRef("modern.export.ai_prompt_header", nil)))
	b.WriteString("\n\n")
	b.WriteString(e.RenderTextRef(lang, kernel.NewTextRef("modern.export.bio_subject_line", map[string]kernel.ParamValue{
		"Name":      kernel.StrParam(name),
		"Age":       kernel.IntParam(int64(pc.AgeYears)),
		"NetWorth":  kernel.StrParam(nwStr),
		"Countries": kernel.IntParam(int64(max(1, len(pc.VisitedISO3s)))),
	})))
	b.WriteByte('\n')
	if len(pc.Traits) > 0 {
		traitsLocalized := make([]string, 0, len(pc.Traits))
		for _, tr := range pc.Traits {
			lbl := e.RenderTextRef(lang, kernel.NewTextRef("modern.trait."+tr, nil))
			if lbl == "" || strings.HasPrefix(lbl, "[missing:") {
				lbl = tr
			}
			traitsLocalized = append(traitsLocalized, lbl)
		}
		b.WriteString(e.RenderTextRef(lang, kernel.NewTextRef("modern.export.bio_traits_line", map[string]kernel.ParamValue{
			"Traits": kernel.StrParam(strings.Join(traitsLocalized, ", ")),
		})))
		b.WriteByte('\n')
	}
	if pc.CustomEpitaph != "" {
		b.WriteString(e.RenderTextRef(lang, kernel.NewTextRef("modern.export.bio_epitaph_line", map[string]kernel.ParamValue{
			"Epitaph": kernel.StrParam(pc.CustomEpitaph),
		})))
		b.WriteByte('\n')
	}
	if len(pc.StarredChronicleSeqs) > 0 {
		b.WriteByte('\n')
		b.WriteString(e.RenderTextRef(lang, kernel.NewTextRef("modern.export.bio_starred_hdr", nil)))
		b.WriteByte('\n')
		starSet := make(map[uint64]bool, len(pc.StarredChronicleSeqs))
		for _, seq := range pc.StarredChronicleSeqs {
			starSet[seq] = true
		}
		for _, entry := range ws.Chronicle {
			if starSet[entry.Seq] {
				fmt.Fprintf(&b, "* [%s] %s\n", e.FormatTickDate(entry.Tick, lang), e.RenderTextRef(lang, entry.Text))
			}
		}
	}
	if len(pc.PlayerNotes) > 0 {
		b.WriteByte('\n')
		b.WriteString(e.RenderTextRef(lang, kernel.NewTextRef("modern.export.bio_notes_hdr", nil)))
		b.WriteByte('\n')
		for _, note := range pc.PlayerNotes {
			fmt.Fprintf(&b, "* [%s] %s\n", e.FormatTickDate(note.Tick, lang), note.Text)
		}
	}
	return b.String()
}

// BuildPlainTextLifeSummary returns a clean 1-click forum/Discord plain-text summary of the current life.
func (e *Engine) BuildPlainTextLifeSummary(lang string) string {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return ""
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return ""
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok {
		return ""
	}
	name := pc.FullNameEN
	if lang == "ru" && pc.FullNameRU != "" {
		name = pc.FullNameRU
	}
	nwStr := e.FormatDisplayMoney(e.NetWorthUSD(actor.ID), kernel.ReserveCurrency)
	var b strings.Builder
	b.WriteString(e.RenderTextRef(lang, kernel.NewTextRef("modern.export.summary_header", map[string]kernel.ParamValue{
		"Name": kernel.StrParam(name),
		"Age":  kernel.IntParam(int64(pc.AgeYears)),
	})))
	b.WriteByte('\n')
	b.WriteString(e.RenderTextRef(lang, kernel.NewTextRef("modern.export.summary_stats", map[string]kernel.ParamValue{
		"Seed":      kernel.StrParam(fmt.Sprintf("%d", ws.Seed)),
		"NetWorth":  kernel.StrParam(nwStr),
		"Countries": kernel.IntParam(int64(max(1, len(pc.VisitedISO3s)))),
		"Gen":       kernel.IntParam(int64(modern.EffectiveDynastyGeneration(pc))),
	})))
	b.WriteByte('\n')
	if pc.CustomEpitaph != "" {
		b.WriteString(e.RenderTextRef(lang, kernel.NewTextRef("modern.export.summary_epitaph", map[string]kernel.ParamValue{
			"Epitaph": kernel.StrParam(pc.CustomEpitaph),
		})))
		b.WriteByte('\n')
	}
	if len(pc.StarredChronicleSeqs) > 0 {
		b.WriteString(e.RenderTextRef(lang, kernel.NewTextRef("modern.export.summary_highlights", map[string]kernel.ParamValue{
			"Starred": kernel.IntParam(int64(len(pc.StarredChronicleSeqs))),
			"Notes":   kernel.IntParam(int64(len(pc.PlayerNotes))),
		})))
		b.WriteByte('\n')
	}
	return b.String()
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

// localizeAnchorTag resolves internal MemoryAnchor tags (career IDs, whims, tracks,
// passive lifecycle tokens, prefixed keys) via pack locale keys with zero raw snake_case leaks (SA-46).
func (e *Engine) localizeAnchorTag(lang string, a modern.MemoryAnchor) string {
	tryKey := func(key string) string {
		if key == "" {
			return ""
		}
		got := strings.TrimSpace(e.RenderTextRef(lang, kernel.NewTextRef(key, nil)))
		if got == "" || got == key || strings.HasPrefix(got, "[missing:") || strings.HasPrefix(got, "modern.") || strings.HasPrefix(got, "ui.") {
			return ""
		}
		return got
	}

	if capTxt := strings.TrimSpace(a.Caption); capTxt != "" && !strings.Contains(capTxt, "_") {
		return capTxt
	}
	raw := strings.TrimSpace(a.Tag)
	if raw == "" {
		return ""
	}

	// Prefixed compound tags: club_tournament:<kind>, gap_year:<ISO3>, foundation_grant:<kind>, childhood_dream:<track>
	if idx := strings.IndexByte(raw, ':'); idx > 0 {
		prefix := strings.ToLower(strings.TrimSpace(raw[:idx]))
		suffix := strings.TrimSpace(raw[idx+1:])
		switch prefix {
		case "childhood_dream":
			if tr := tryKey("modern.track." + suffix); tr != "" {
				return e.RenderTextRef(lang, kernel.NewTextRef("modern.anchor.tag.childhood_dream_prefix", nil)) + tr
			}
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.anchor.tag.childhood_dream", nil))
		case "gap_year":
			if cName := e.countryDisplayNameByISO(lang, strings.ToUpper(suffix)); cName != "" {
				return e.RenderTextRef(lang, kernel.NewTextRef("modern.anchor.tag.gap_year_prefix", nil)) + cName
			}
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.anchor.tag.gap_year", nil))
		case "club_tournament":
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.anchor.tag.club_tournament", nil))
		case "foundation_grant":
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.anchor.tag.foundation_grant", nil))
		}
		raw = suffix
	}

	// Try pack localization tables for passive anchor tags, careers, whims/fears, passion projects, majors, tracks, relations.
	lowerRaw := strings.ToLower(raw)
	for _, key := range []string{
		"modern.anchor.tag." + lowerRaw,
		"modern.career." + raw,
		"modern.v2230.whim." + raw,
		"modern.v2230.passion." + raw + ".name",
		"modern.major." + raw,
		"modern.track." + raw,
		"modern.rel." + raw,
		"modern.bucket.goal." + raw,
	} {
		if resolved := tryKey(key); resolved != "" {
			return resolved
		}
	}

	// If ISO3 country code (e.g. naturalization_oath), resolve country display name.
	if len(raw) == 3 && raw == strings.ToUpper(raw) {
		if cName := e.countryDisplayNameByISO(lang, raw); cName != "" {
			return cName
		}
	}

	// Final safety net: never leak raw snake_case tokens into UI.
	if strings.Contains(raw, "_") {
		words := strings.Split(raw, "_")
		out := make([]string, 0, len(words))
		for _, w := range words {
			w = strings.TrimSpace(w)
			if w == "" {
				continue
			}
			out = append(out, strings.ToUpper(w[:1])+strings.ToLower(w[1:]))
		}
		return strings.Join(out, " ")
	}
	return raw
}

func (e *Engine) countryDisplayNameByISO(lang, iso3 string) string {
	if e == nil || e.State == nil || iso3 == "" {
		return ""
	}
	for _, cid := range e.State.Entities.ByKind(kernel.KindCountry) {
		ent := e.State.Entities.Get(cid)
		if ent == nil {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, e.Components, modern.CompCountry); ok && strings.EqualFold(cc.ISO3, iso3) {
			return e.RenderTextRef(lang, ent.NameRef)
		}
	}
	return ""
}
