package sim

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// TypologyAxisView describes one localized axis in the 4-axis Behavioral Typology compass (v2.22.0).
type TypologyAxisView struct {
	Index    int    `json:"index"`
	ID       string `json:"id"`
	Name     string `json:"name"`
	NegLabel string `json:"neg_label"`
	PosLabel string `json:"pos_label"`
	Value    int8   `json:"value"` // [-100, +100]
	PoleCode string `json:"pole_code"`
}

// AspirationPairDTO describes one localized Bradley-Terry pairwise life trade-off (v2.22.0 L5).
type AspirationPairDTO struct {
	ID         string `json:"id"`
	Index      int    `json:"index"`
	Prompt     string `json:"prompt"`
	LeftLabel  string `json:"left_label"`
	RightLabel string `json:"right_label"`
}

// AspirationProfileDTO captures the fitted Bradley-Terry "The Life I Wish For" overlay and narrative.
type AspirationProfileDTO struct {
	Axes           [4]int8                `json:"axes"`
	ArchetypeCode  string                 `json:"archetype_code"`
	ArchetypeName  string                 `json:"archetype_name"`
	ArchetypeDesc  string                 `json:"archetype_desc"`
	Palette        modern.TypologyPalette `json:"palette"`
	DualEmblemSVG  string                 `json:"dual_emblem_svg"`
	DeltaNarrative string                 `json:"delta_narrative"`
	Choices        []int                  `json:"choices,omitempty"`
	UpdatedAt      int64                  `json:"updated_at,omitempty"`
}

// TypologyView is the full behavioral typology projection for the active actor (TUI + WebUI).
type TypologyView struct {
	Axes          [4]int8                `json:"axes"`
	ArchetypeCode string                 `json:"archetype_code"`
	ArchetypeName string                 `json:"archetype_name"`
	ArchetypeDesc string                 `json:"archetype_desc"`
	Palette       modern.TypologyPalette `json:"palette"`
	TUIBadge      string                 `json:"tui_badge"`
	EmblemSVGDark string                 `json:"emblem_svg_dark"`
	EmblemSVGLgt  string                 `json:"emblem_svg_light"`
	AxisRows      []TypologyAxisView     `json:"axis_rows"`
	AgeAlpha      float64                `json:"age_alpha"`
	Aspiration    *AspirationProfileDTO  `json:"aspiration,omitempty"`
}

// VillagePlotDTO represents one archived past life rendered inside the offline "Village of Past Lives" diorama.
type VillagePlotDTO struct {
	ID               string   `json:"id"`
	TimelineID       string   `json:"timeline_id"`
	FullName         string   `json:"full_name"`
	BirthCountryISO3 string   `json:"birth_country_iso3"`
	FinalCountryISO3 string   `json:"final_country_iso3"`
	BirthYear        int      `json:"birth_year"`
	EndYear          int      `json:"end_year"`
	AgeYears         int      `json:"age_years"`
	Outcome          string   `json:"outcome"`
	EraBand          string   `json:"era_band"`       // 1960s | 1980s | 2000s | 2026+
	DwellingStyle    string   `json:"dwelling_style"` // cottage | villa | tower | garden_monument | lighthouse
	ArchetypeCode    string   `json:"archetype_code"`
	ArchetypeName    string   `json:"archetype_name"`
	Axes             [4]int8  `json:"axes"`
	ColorHexDark     string   `json:"color_hex_dark"`
	ColorHexLight    string   `json:"color_hex_light"`
	PeakNetWorth     string   `json:"peak_net_worth"`
	PeakNetWorthUSD  int64    `json:"peak_net_worth_usd"`
	ChildrenCount    int      `json:"children_count"`
	CountriesLived   int      `json:"countries_lived"`
	DynastyGen       int      `json:"dynasty_generation"`
	Highlights       []string `json:"highlights,omitempty"`
}

// MyGrainView projects cross-life "My Grain" signature plus paginated Village of Past Lives diorama entries.
type MyGrainView struct {
	TotalLives         int                      `json:"total_lives"`
	CentroidAxes       [4]int8                  `json:"centroid_axes"`
	CentroidArchetype  string                   `json:"centroid_archetype"`
	CentroidName       string                   `json:"centroid_name"`
	CentroidDesc       string                   `json:"centroid_desc"`
	CentroidPalette    modern.TypologyPalette   `json:"centroid_palette"`
	CentroidBadge      string                   `json:"centroid_badge"`
	CentroidSVGDark    string                   `json:"centroid_svg_dark"`
	CentroidSVGLight   string                   `json:"centroid_svg_light"`
	DispersionRMS      float64                  `json:"dispersion_rms"`
	ConsistencyBandKey string                   `json:"consistency_band_key"`
	ConsistencyBand    string                   `json:"consistency_band"`
	SignatureAxisIdx   int                      `json:"signature_axis_idx"`
	SignatureAxisName  string                   `json:"signature_axis_name"`
	SignaturePoleKey   string                   `json:"signature_pole_key"`
	SignaturePoleLabel string                   `json:"signature_pole_label"`
	Sparkline          []modern.GrainSparkPoint `json:"sparkline"`
	VillageOffset      int                      `json:"village_offset"`
	VillageLimit       int                      `json:"village_limit"`
	VillagePlots       []VillagePlotDTO         `json:"village_plots"`
}

// LifeAlbumChapterDTO summarizes one chapter for the Printable PDF Life Album.
type LifeAlbumChapterDTO struct {
	Number     int      `json:"number"`
	Title      string   `json:"title"`
	Years      string   `json:"years"`
	City       string   `json:"city"`
	Paragraphs []string `json:"paragraphs"`
}

// LifeAlbumCurvePointDTO stores one annual point for income, net worth, health, and survival probability.
type LifeAlbumCurvePointDTO struct {
	AgeYears     int     `json:"age_years"`
	Year         int     `json:"year"`
	NetWorthUSD  float64 `json:"net_worth_usd"`
	IncomeUSD    float64 `json:"income_usd"`
	Health       float64 `json:"health"`
	SurvivalProb float64 `json:"survival_prob"`
}

// LifeAlbumView is the zero-dependency structured payload for Printable PDF Life Album export (v2.22.0 L5).
type LifeAlbumView struct {
	Title             string                   `json:"title"`
	FullName          string                   `json:"full_name"`
	LifespanText      string                   `json:"lifespan_text"`
	BirthPlace        string                   `json:"birth_place"`
	CurrentPlace      string                   `json:"current_place"`
	NetWorthText      string                   `json:"net_worth_text"`
	CareerText        string                   `json:"career_text"`
	DynastyGeneration int                      `json:"dynasty_generation"`
	Typology          TypologyView             `json:"typology"`
	Chapters          []LifeAlbumChapterDTO    `json:"chapters"`
	MigrationISOs     []string                 `json:"migration_isos"`
	Curves            []LifeAlbumCurvePointDTO `json:"curves"`
	FamilyNodes       []FamilyTreeNode         `json:"family_nodes"`
	Farewells         []string                 `json:"farewells,omitempty"`
}

// NPCTypologyProjection holds Fog-of-Discovery-masked typology display fields for a single NPC.
type NPCTypologyProjection struct {
	FogTier       int
	Badge         string
	ColorHex      string
	ArchetypeCode string
	ArchetypeName string
	Axes          []int8
}

// ProjectNPCTypology masks an NPC's behavioral typology according to progressive Fog-of-Discovery
// (Relation.Strength >= 25/50/70). Never leaks hidden axes at lower tiers.
func (e *Engine) ProjectNPCTypology(lang string, pc modern.PersonComponent, relStrength float64, isActiveActor, isImmediateFamily bool) NPCTypologyProjection {
	modern.EnsurePersonTypology(&pc)
	tier := modern.TypologyFogTier(relStrength, isActiveActor, isImmediateFamily)
	if tier <= 0 {
		return NPCTypologyProjection{FogTier: 0}
	}
	typ := pc.Typology
	pal := modern.ComputeTypologyPalette(typ)
	out := NPCTypologyProjection{
		FogTier:  tier,
		ColorHex: pal.DarkPrimary,
	}
	if tier >= 2 {
		out.Badge = modern.TypologyTUIBadge(typ)
	}
	if tier >= 3 {
		def := modern.ArchetypeFor(typ)
		out.ArchetypeCode = def.Code
		out.ArchetypeName = e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil))
		out.Axes = []int8{typ[0], typ[1], typ[2], typ[3]}
		return out
	}
	// Tier 1 reveals 1 dominant axis; Tier 2 reveals top 2 axes (zeroing masked axes).
	masked := make([]int8, 4)
	dom := modern.DominantAxisIndex(typ)
	masked[dom] = typ[dom]
	if tier >= 2 {
		secondIdx := -1
		secondMag := -1
		for i := 0; i < 4; i++ {
			if i == dom {
				continue
			}
			m := int(typ[i])
			if m < 0 {
				m = -m
			}
			if m > secondMag {
				secondMag = m
				secondIdx = i
			}
		}
		if secondIdx >= 0 && secondIdx < len(masked) {
			masked[secondIdx] = typ[secondIdx]
		}
	}
	out.Axes = masked
	return out
}

// QueryTypology evaluates the active actor's deterministic live 4-axis Behavioral Typology.
func (e *Engine) QueryTypology(lang string) TypologyView {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return TypologyView{}
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return TypologyView{}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	axes := modern.ComputeLiveTypology(ws, e.Components, actor.ID)
	def := modern.ArchetypeFor(axes)
	pal := modern.ComputeTypologyPalette(axes)

	axisSpecs := [4]struct {
		id, negPole, posPole string
	}{
		{"horizon", "R", "G"},
		{"venture", "S", "B"},
		{"devotion", "K", "A"},
		{"purpose", "M", "C"},
	}
	rows := make([]TypologyAxisView, 4)
	for i, sp := range axisSpecs {
		pole := sp.negPole
		if axes[i] >= 0 {
			pole = sp.posPole
		}
		rows[i] = TypologyAxisView{
			Index:    i,
			ID:       sp.id,
			Name:     e.RenderTextRef(lang, kernel.NewTextRef("modern.typology.axis."+sp.id+".name", nil)),
			NegLabel: e.RenderTextRef(lang, kernel.NewTextRef("modern.typology.axis."+sp.id+".neg", nil)),
			PosLabel: e.RenderTextRef(lang, kernel.NewTextRef("modern.typology.axis."+sp.id+".pos", nil)),
			Value:    axes[i],
			PoleCode: pole,
		}
	}

	return TypologyView{
		Axes:          axes,
		ArchetypeCode: def.Code,
		ArchetypeName: e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil)),
		ArchetypeDesc: e.RenderTextRef(lang, kernel.NewTextRef(def.DescKey, nil)),
		Palette:       pal,
		TUIBadge:      modern.TypologyTUIBadge(axes),
		EmblemSVGDark: modern.BuildTypologyEmblemSVG(axes, nil, true),
		EmblemSVGLgt:  modern.BuildTypologyEmblemSVG(axes, nil, false),
		AxisRows:      rows,
		AgeAlpha:      modern.TypologyAgeAlpha(pc.AgeYears),
	}
}

// QueryAspirationPairs returns all 10 localized D-optimal Bradley-Terry pairwise reflection prompts.
func (e *Engine) QueryAspirationPairs(lang string) []AspirationPairDTO {
	pairs := modern.AspirationPairs()
	out := make([]AspirationPairDTO, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, AspirationPairDTO{
			ID:         p.ID,
			Index:      p.Index,
			Prompt:     e.RenderTextRef(lang, kernel.NewTextRef(p.PromptK, nil)),
			LeftLabel:  e.RenderTextRef(lang, kernel.NewTextRef(p.LeftKey, nil)),
			RightLabel: e.RenderTextRef(lang, kernel.NewTextRef(p.RightKey, nil)),
		})
	}
	return out
}

// ComputeDeltaNarrative generates a localized reflection contrasting lived vs aspired behavioral axes.
func (e *Engine) ComputeDeltaNarrative(lang string, lived, aspired [4]int8) string {
	bestIdx := -1
	bestDiff := 0
	bestSigned := 0
	for i := 0; i < 4; i++ {
		d := int(aspired[i]) - int(lived[i])
		absD := d
		if absD < 0 {
			absD = -absD
		}
		if absD > bestDiff {
			bestDiff = absD
			bestIdx = i
			bestSigned = d
		}
	}
	key := "modern.typology.delta.aligned"
	if bestDiff >= 25 && bestIdx >= 0 {
		switch bestIdx {
		case modern.AxisHorizon:
			if bestSigned > 0 {
				key = "modern.typology.delta.horizon_more_global"
			} else {
				key = "modern.typology.delta.horizon_more_rooted"
			}
		case modern.AxisVenture:
			if bestSigned > 0 {
				key = "modern.typology.delta.venture_more_bold"
			} else {
				key = "modern.typology.delta.venture_more_steadfast"
			}
		case modern.AxisDevotion:
			if bestSigned > 0 {
				key = "modern.typology.delta.devotion_more_ambition"
			} else {
				key = "modern.typology.delta.devotion_more_kinship"
			}
		case modern.AxisPurpose:
			if bestSigned > 0 {
				key = "modern.typology.delta.purpose_more_civic"
			} else {
				key = "modern.typology.delta.purpose_more_material"
			}
		}
	}
	return e.RenderTextRef(lang, kernel.NewTextRef(key, nil))
}

// BuildAspirationProfileDTO constructs the localized Bradley-Terry aspiration DTO overlaid on liveAxes.
func (e *Engine) BuildAspirationProfileDTO(lang string, liveAxes [4]int8, rec *AspirationProfileRecord) *AspirationProfileDTO {
	if rec == nil {
		return nil
	}
	aspAxes := [4]int8{rec.AxisHorizon, rec.AxisVenture, rec.AxisDevotion, rec.AxisPurpose}
	def := modern.ArchetypeFor(aspAxes)
	pal := modern.ComputeTypologyPalette(aspAxes)
	var choices []int
	if strings.TrimSpace(rec.ChoicesJSON) != "" {
		_ = json.Unmarshal([]byte(rec.ChoicesJSON), &choices)
	}
	return &AspirationProfileDTO{
		Axes:           aspAxes,
		ArchetypeCode:  def.Code,
		ArchetypeName:  e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil)),
		ArchetypeDesc:  e.RenderTextRef(lang, kernel.NewTextRef(def.DescKey, nil)),
		Palette:        pal,
		DualEmblemSVG:  modern.BuildTypologyEmblemSVG(liveAxes, &aspAxes, true),
		DeltaNarrative: e.ComputeDeltaNarrative(lang, liveAxes, aspAxes),
		Choices:        choices,
		UpdatedAt:      rec.UpdatedAt,
	}
}

func classifyEraBand(birthYear int) string {
	switch {
	case birthYear <= 1974:
		return "1960s"
	case birthYear <= 1994:
		return "1980s"
	case birthYear <= 2015:
		return "2000s"
	default:
		return "2026+"
	}
}

func classifyDwellingStyle(axes [4]int8, peakNWUSD kernel.Amount) string {
	switch {
	case axes[modern.AxisPurpose] >= 35 && axes[modern.AxisDevotion] < 0:
		return "garden_monument"
	case axes[modern.AxisHorizon] >= 40:
		return "lighthouse"
	case peakNWUSD >= 100_000_000 || (axes[modern.AxisVenture] >= 35 && axes[modern.AxisDevotion] >= 25):
		return "tower"
	case peakNWUSD >= 20_000_000 || axes[modern.AxisPurpose] < -35:
		return "villa"
	default:
		return "cottage"
	}
}

// QueryMyGrain computes cross-life "My Grain" summary and paginated Village of Past Lives diorama entries.
func (e *Engine) QueryMyGrain(ctx context.Context, archive *TimelineArchive, lang string, offset, limit int) MyGrainView {
	if limit <= 0 || limit > 200 {
		limit = 48
	}
	if offset < 0 {
		offset = 0
	}
	var allRecs []HallOfFameRecord
	if archive != nil {
		if recs, err := archive.QueryHallOfFame(ctx, HallOfFameFilter{SortBy: "recent", Limit: 5000}); err == nil {
			allRecs = recs
		}
	}
	grainInputs := make([]modern.GrainLifeInput, 0, len(allRecs))
	for _, r := range allRecs {
		nm := r.FullNameEN
		if lang == "ru" && strings.TrimSpace(r.FullNameRU) != "" {
			nm = r.FullNameRU
		}
		axes := [4]int8{r.AxisHorizon, r.AxisVenture, r.AxisDevotion, r.AxisPurpose}
		arch := r.ArchetypeID
		if arch == "" {
			arch = modern.ArchetypeCode(axes)
		}
		grainInputs = append(grainInputs, modern.GrainLifeInput{
			ID:         r.ID,
			FullName:   nm,
			AgeYears:   r.AgeYears,
			BirthYear:  r.BirthYear,
			EndYear:    r.EndYear,
			Typology:   axes,
			Archetype:  arch,
			ArchivedAt: r.ArchivedAt,
		})
	}
	summary := modern.ComputeMyGrain(grainInputs)
	def := modern.ArchetypeByCode(summary.CentroidArchetype)
	pal := modern.ComputeTypologyPalette(summary.CentroidAxes)

	axisIDs := [4]string{"horizon", "venture", "devotion", "purpose"}
	sigAxisID := axisIDs[summary.SignatureAxisIdx]
	sigPoleSuffix := "neg"
	if summary.CentroidAxes[summary.SignatureAxisIdx] >= 0 {
		sigPoleSuffix = "pos"
	}

	// Paginate Village of Past Lives diorama plots (supports 3,000+ archived lives smoothly).
	end := offset + limit
	if offset > len(allRecs) {
		offset = len(allRecs)
	}
	if end > len(allRecs) {
		end = len(allRecs)
	}
	resCcy := kernel.ReserveCurrency
	if e != nil && e.State != nil {
		resCcy = e.State.ReserveCurrency()
	}
	plots := make([]VillagePlotDTO, 0, max(end-offset, 0))
	for _, r := range allRecs[offset:end] {
		nm := r.FullNameEN
		if lang == "ru" && strings.TrimSpace(r.FullNameRU) != "" {
			nm = r.FullNameRU
		}
		axes := [4]int8{r.AxisHorizon, r.AxisVenture, r.AxisDevotion, r.AxisPurpose}
		archDef := modern.ArchetypeFor(axes)
		if r.ArchetypeID != "" {
			archDef = modern.ArchetypeByCode(r.ArchetypeID)
		}
		rPal := modern.ComputeTypologyPalette(axes)
		var hl []string
		if strings.TrimSpace(r.ChronicleHighlightsJSON) != "" {
			_ = json.Unmarshal([]byte(r.ChronicleHighlightsJSON), &hl)
		}
		nwText := fmt.Sprintf("$%d", int64(r.PeakNetWorthUSD)/100)
		if e != nil {
			nwText = e.FormatDisplayMoney(r.PeakNetWorthUSD, resCcy)
		}
		plots = append(plots, VillagePlotDTO{
			ID:               r.ID,
			TimelineID:       r.TimelineID,
			FullName:         nm,
			BirthCountryISO3: r.BirthCountryISO3,
			FinalCountryISO3: r.FinalCountryISO3,
			BirthYear:        r.BirthYear,
			EndYear:          r.EndYear,
			AgeYears:         r.AgeYears,
			Outcome:          r.Outcome,
			EraBand:          classifyEraBand(r.BirthYear),
			DwellingStyle:    classifyDwellingStyle(axes, r.PeakNetWorthUSD),
			ArchetypeCode:    archDef.Code,
			ArchetypeName:    e.RenderTextRef(lang, kernel.NewTextRef(archDef.NameKey, nil)),
			Axes:             axes,
			ColorHexDark:     rPal.DarkPrimary,
			ColorHexLight:    rPal.LightPrimary,
			PeakNetWorth:     nwText,
			PeakNetWorthUSD:  int64(r.PeakNetWorthUSD),
			ChildrenCount:    r.ChildrenCount,
			CountriesLived:   max(r.CountriesLived, 1),
			DynastyGen:       max(r.DynastyGeneration, 1),
			Highlights:       hl,
		})
	}

	return MyGrainView{
		TotalLives:         summary.TotalLives,
		CentroidAxes:       summary.CentroidAxes,
		CentroidArchetype:  def.Code,
		CentroidName:       e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil)),
		CentroidDesc:       e.RenderTextRef(lang, kernel.NewTextRef(def.DescKey, nil)),
		CentroidPalette:    pal,
		CentroidBadge:      modern.TypologyTUIBadge(summary.CentroidAxes),
		CentroidSVGDark:    modern.BuildTypologyEmblemSVG(summary.CentroidAxes, nil, true),
		CentroidSVGLight:   modern.BuildTypologyEmblemSVG(summary.CentroidAxes, nil, false),
		DispersionRMS:      summary.DispersionRMS,
		ConsistencyBandKey: summary.ConsistencyBandKey,
		ConsistencyBand:    e.RenderTextRef(lang, kernel.NewTextRef("modern.typology.band."+summary.ConsistencyBandKey, nil)),
		SignatureAxisIdx:   summary.SignatureAxisIdx,
		SignatureAxisName:  e.RenderTextRef(lang, kernel.NewTextRef("modern.typology.axis."+sigAxisID+".name", nil)),
		SignaturePoleKey:   summary.SignaturePoleKey,
		SignaturePoleLabel: e.RenderTextRef(lang, kernel.NewTextRef("modern.typology.axis."+sigAxisID+"."+sigPoleSuffix, nil)),
		Sparkline:          summary.Sparkline,
		VillageOffset:      offset,
		VillageLimit:       limit,
		VillagePlots:       plots,
	}
}

// QueryLifeAlbum assembles the zero-dependency multi-page Printable PDF Life Album dataset (v2.22.0 L5).
func (e *Engine) QueryLifeAlbum(lang string) LifeAlbumView {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return LifeAlbumView{}
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return LifeAlbumView{}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	ov := e.WireOverview(lang, "")
	typ := e.QueryTypology(lang)
	book := e.QueryLifeBookWithOptions(lang, "auto", "actor")
	ft := e.QueryFamilyTree(lang)
	rf := e.QueryLifeReflection(lang)

	curYear := ws.Clock.Year(ws.Clock.Tick)
	birthYear := curYear - pc.AgeYears
	birthPlace := ov.CityName
	if bEnt := ws.Entities.Get(pc.BirthCityID); bEnt != nil {
		birthPlace = e.RenderTextRef(lang, bEnt.NameRef)
	}
	curPlace := ov.CityName
	if ov.CountryName != "" {
		curPlace = curPlace + ", " + ov.CountryName
	}

	chapters := make([]LifeAlbumChapterDTO, 0, len(book.Chapters))
	for _, ch := range book.Chapters {
		var paras []string
		for _, p := range ch.Paragraphs {
			if txt := strings.TrimSpace(p.Text); txt != "" {
				paras = append(paras, txt)
			}
		}
		chapters = append(chapters, LifeAlbumChapterDTO{
			Number:     ch.Number,
			Title:      ch.Title,
			Years:      fmt.Sprintf("%d–%d", ch.StartYear, ch.EndYear),
			City:       ch.City,
			Paragraphs: paras,
		})
	}

	// Build annual trajectory + Gompertz survival curve points from JournalHistory.
	curves := make([]LifeAlbumCurvePointDTO, 0, len(pc.JournalHistory))
	for _, pt := range pc.JournalHistory {
		yr := ws.Clock.Year(pt.Tick)
		age := yr - birthYear
		if age < 0 {
			age = 0
		}
		// Simple calibrated Gompertz-style survival reference curve for visual album printing.
		surv := 1.0
		if age > 30 {
			x := float64(age-30) / 55.0
			surv = 1.0 / (1.0 + x*x*x*x)
		}
		curves = append(curves, LifeAlbumCurvePointDTO{
			AgeYears:     age,
			Year:         yr,
			NetWorthUSD:  float64(pt.EffectiveNetWorthUSD()) / 100.0,
			IncomeUSD:    float64(pt.IncomeUSD) * 12.0 / 100.0,
			Health:       pt.Health,
			SurvivalProb: surv,
		})
	}
	if len(curves) == 0 {
		curves = append(curves, LifeAlbumCurvePointDTO{
			AgeYears:     pc.AgeYears,
			Year:         curYear,
			NetWorthUSD:  float64(modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)) / 100.0,
			Health:       actor.BaseStats["core:stat:health"],
			SurvivalProb: 0.98,
		})
	}

	migISOs := append([]string(nil), pc.VisitedISO3s...)
	if len(migISOs) == 0 && ov.CountryISO3 != "" {
		migISOs = []string{ov.CountryISO3}
	}

	return LifeAlbumView{
		Title:             book.Title,
		FullName:          ov.FullName,
		LifespanText:      fmt.Sprintf("%d–%d (%d)", birthYear, curYear, pc.AgeYears),
		BirthPlace:        birthPlace,
		CurrentPlace:      curPlace,
		NetWorthText:      ov.NetWorthReserve.Formatted,
		CareerText:        ov.CareerTitle,
		DynastyGeneration: max(pc.DynastyGeneration, 1),
		Typology:          typ,
		Chapters:          chapters,
		MigrationISOs:     migISOs,
		Curves:            curves,
		FamilyNodes:       ft.Nodes,
		Farewells:         rf.Farewells,
	}
}

// QueryTypologyWithArchive evaluates the active actor's live typology and attaches any saved
// local Bradley-Terry aspiration overlay from archive.
func (e *Engine) QueryTypologyWithArchive(ctx context.Context, archive *TimelineArchive, lang string) TypologyView {
	tv := e.QueryTypology(lang)
	if archive != nil {
		if rec, ok, err := archive.LoadAspirationProfile(ctx); err == nil && ok {
			tv.Aspiration = e.BuildAspirationProfileDTO(lang, tv.Axes, &rec)
		}
	}
	return tv
}

// QueryLifeAlbumWithArchive assembles the Printable PDF Life Album with any saved aspiration profile overlay.
func (e *Engine) QueryLifeAlbumWithArchive(ctx context.Context, archive *TimelineArchive, lang string) LifeAlbumView {
	alb := e.QueryLifeAlbum(lang)
	if archive != nil {
		if rec, ok, err := archive.LoadAspirationProfile(ctx); err == nil && ok {
			alb.Typology.Aspiration = e.BuildAspirationProfileDTO(lang, alb.Typology.Axes, &rec)
		}
	}
	return alb
}

// FitAndSaveAspirationProfile fits the 10-pair Bradley-Terry (1952) aspiration model, persists it
// to SQLite when archive != nil, and returns the localized AspirationProfileDTO overlaid on the live actor.
func (e *Engine) FitAndSaveAspirationProfile(ctx context.Context, archive *TimelineArchive, lang string, choices []int) (*AspirationProfileDTO, error) {
	norm := make([]int, 10)
	for i := 0; i < 10 && i < len(choices); i++ {
		switch {
		case choices[i] > 0:
			norm[i] = 1
		case choices[i] < 0:
			norm[i] = -1
		default:
			norm[i] = 0
		}
	}
	aspAxes := modern.FitBradleyTerryAspiration(norm)
	rawChoices, _ := json.Marshal(norm)
	rec := AspirationProfileRecord{
		AxisHorizon:  aspAxes[modern.AxisHorizon],
		AxisVenture:  aspAxes[modern.AxisVenture],
		AxisDevotion: aspAxes[modern.AxisDevotion],
		AxisPurpose:  aspAxes[modern.AxisPurpose],
		ArchetypeID:  modern.ArchetypeCode(aspAxes),
		ChoicesJSON:  string(rawChoices),
	}
	if archive != nil {
		if err := archive.SaveAspirationProfile(ctx, rec); err != nil {
			return nil, err
		}
	}
	liveAxes := e.QueryTypology(lang).Axes
	return e.BuildAspirationProfileDTO(lang, liveAxes, &rec), nil
}

// Helper for WireGenericView to keep wire_v270.go concise.
func (e *Engine) wireTypologyViewToGeneric(lang string) wire.GenericViewDTO {
	tv := e.QueryTypology(lang)
	out := wire.GenericViewDTO{
		View: "query.typology",
		Meta: map[string]any{
			"axes":            tv.Axes,
			"archetype_code":  tv.ArchetypeCode,
			"archetype_name":  tv.ArchetypeName,
			"archetype_desc":  tv.ArchetypeDesc,
			"palette":         tv.Palette,
			"tui_badge":       tv.TUIBadge,
			"emblem_svg_dark": tv.EmblemSVGDark,
			"emblem_svg_lgt":  tv.EmblemSVGLgt,
			"age_alpha":       tv.AgeAlpha,
		},
	}
	for _, ax := range tv.AxisRows {
		out.Items = append(out.Items, map[string]any{
			"index":     ax.Index,
			"id":        ax.ID,
			"name":      ax.Name,
			"neg_label": ax.NegLabel,
			"pos_label": ax.PosLabel,
			"value":     ax.Value,
			"pole_code": ax.PoleCode,
		})
	}
	return out
}
