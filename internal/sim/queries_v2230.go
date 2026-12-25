package sim

import (
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// WhimRowView is a localized DTO for an active wish or fear (v2.23.0 O1).
type WhimRowView struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	TemplateID string `json:"template_id"`
	Label      string `json:"label"`
	MonthsLeft int    `json:"months_left"`
	Confronted bool   `json:"confronted,omitempty"`
	Fulfilled  bool   `json:"fulfilled,omitempty"`
}

// CustomGoalRowView is a localized DTO for a self-authored player goal (v2.23.0 O1).
type CustomGoalRowView struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	MetricKind   string `json:"metric_kind"`
	MetricLabel  string `json:"metric_label"`
	TargetValue  int64  `json:"target_value"`
	Completed    bool   `json:"completed"`
	DeadlineLeft int    `json:"deadline_left,omitempty"`
}

// LifeVowRowView is a localized DTO for one Personal Life Vow option or active vow (v2.23.0 O1).
type LifeVowRowView struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Desc              string `json:"desc"`
	MemoirTitle       string `json:"memoir_title"`
	Active            bool   `json:"active"`
	SustainedMonths   int    `json:"sustained_months"`
	Breached          bool   `json:"breached"`
	PendingCrossroads bool   `json:"pending_crossroads"`
}

// RitualRowView is a localized DTO for one signature personal ritual (v2.23.0 O2).
type RitualRowView struct {
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	Desc       string        `json:"desc"`
	Bandwidth  int           `json:"bandwidth"`
	CostText   string        `json:"cost_text"`
	CostMoney  wire.MoneyDTO `json:"cost_money"`
	Active     bool          `json:"active"`
	MinAge     int           `json:"min_age,omitempty"`
	Available  bool          `json:"available"`
	LockReason string        `json:"lock_reason,omitempty"`
}

// AgencyRhythmView aggregates O1 (Whims/Fears/Custom Goals/Life Vows) & O2 (40-Block Life Rhythm, Moodlets, Rituals).
type AgencyRhythmView struct {
	CustomRhythmActive bool                  `json:"custom_rhythm_active"`
	RoutineBlocks      [6]uint8              `json:"routine_blocks"`
	RhythmSlotLabels   [6]string             `json:"rhythm_slot_labels"`
	RhythmBW           int                   `json:"rhythm_bw"`
	Whims              []WhimRowView         `json:"whims"`
	CustomGoals        []CustomGoalRowView   `json:"custom_goals"`
	LifeVows           []LifeVowRowView      `json:"life_vows"`
	Moodlets           []wire.MoodletChipDTO `json:"moodlets"`
	Rituals            []RitualRowView       `json:"rituals"`
	WeatherSeasonKey   string                `json:"weather_season_key"`
	WeatherUtilityPct  int                   `json:"weather_utility_pct"`
	TotalWhimsDone     int                   `json:"total_whims_done"`
}

// PassionProjectRowView is a localized DTO for an active or completed Magnum Opus build (v2.23.0 O3).
type PassionProjectRowView struct {
	ID             string `json:"id"`
	Kind           string `json:"kind"`
	Name           string `json:"name"`
	Title          string `json:"title,omitempty"`
	Inscription    string `json:"inscription,omitempty"`
	ProgressMonths int    `json:"progress_months"`
	TargetMonths   int    `json:"target_months"`
	Bandwidth      int    `json:"bandwidth"`
	Completed      bool   `json:"completed"`
	InheritedGen   int    `json:"inherited_gen,omitempty"`
}

// CollectionPieceRowView describes one piece in a 5-piece themed collection (v2.23.0 O3).
type CollectionPieceRowView struct {
	PieceID   string `json:"piece_id"`
	Name      string `json:"name"`
	Source    string `json:"source"`
	PriceText string `json:"price_text"`
	Owned     bool   `json:"owned"`
}

// CollectionSetRowView describes one themed 5-piece collection set (v2.23.0 O3).
type CollectionSetRowView struct {
	ID         string                   `json:"id"`
	Name       string                   `json:"name"`
	Desc       string                   `json:"desc"`
	Tier       string                   `json:"tier"`
	OwnedCount int                      `json:"owned_count"`
	TotalCount int                      `json:"total_count"`
	Completed  bool                     `json:"completed"`
	MuseumLoan bool                     `json:"museum_loan"`
	Pieces     []CollectionPieceRowView `json:"pieces"`
}

// PropertySanctuaryRowView summarizes rooms & decor on one owned residential property (v2.23.0 O3).
type PropertySanctuaryRowView struct {
	PropertyID wire.EntityIDStr `json:"property_id"`
	Name       string           `json:"name"`
	Tier       string           `json:"tier"`
	DecorStyle string           `json:"decor_style"`
	DecorLabel string           `json:"decor_label"`
	MaxRooms   int              `json:"max_rooms"`
	Rooms      []string         `json:"rooms"`
	RoomLabels []string         `json:"room_labels"`
}

// HomesteadView summarizes active smallholding state (v2.23.0 O3).
type HomesteadView struct {
	Active             bool             `json:"active"`
	Kind               string           `json:"kind,omitempty"`
	Name               string           `json:"name,omitempty"`
	PropertyID         wire.EntityIDStr `json:"property_id,omitempty"`
	SoilHealth         float64          `json:"soil_health,omitempty"`
	TendedThisSeason   bool             `json:"tended_this_season,omitempty"`
	TotalHarvests      int              `json:"total_harvests,omitempty"`
	GroceryOffsetPct   int              `json:"grocery_offset_pct,omitempty"`
	LifetimeMarketText string           `json:"lifetime_market_text,omitempty"`
}

// AltDwellingOptionView describes one of the 4 alternative/nomadic living modes (v2.23.0 O3).
type AltDwellingOptionView struct {
	Mode     string `json:"mode"`
	Label    string `json:"label"`
	Desc     string `json:"desc"`
	CostText string `json:"cost_text"`
	Current  bool   `json:"current"`
}

// SanctuaryView aggregates O3 (Passion Projects, Sanctuary Rooms & Decor, Collections, Homesteading, Alt Dwellings).
type SanctuaryView struct {
	PassionProjects []PassionProjectRowView    `json:"passion_projects"`
	PassionOptions  []map[string]any           `json:"passion_options"`
	Properties      []PropertySanctuaryRowView `json:"properties"`
	RoomOptions     []map[string]any           `json:"room_options"`
	DecorOptions    []map[string]any           `json:"decor_options"`
	Collections     []CollectionSetRowView     `json:"collections"`
	Homestead       HomesteadView              `json:"homestead"`
	HomesteadOpts   []map[string]any           `json:"homestead_options"`
	AltDwellings    []AltDwellingOptionView    `json:"alt_dwellings"`
	HousingMode     string                     `json:"housing_mode"`
}

// QueryAgencyRhythm projects O1 & O2 state for TUI, WebUI, and JSON-RPC consumers.
func (e *Engine) QueryAgencyRhythm(lang string) AgencyRhythmView {
	out := AgencyRhythmView{
		RhythmSlotLabels: [6]string{
			e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.rhythm.work_study", nil)),
			e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.rhythm.rest_sleep", nil)),
			e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.rhythm.family_social", nil)),
			e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.rhythm.hobbies_craft", nil)),
			e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.rhythm.fitness_outdoors", nil)),
			e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.rhythm.side_ventures", nil)),
		},
	}
	if e == nil || e.State == nil {
		return out
	}
	ws := e.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return out
	}
	if pc.RoutineAlloc != nil && modern.ValidateRoutineAlloc(*pc.RoutineAlloc) {
		out.CustomRhythmActive = true
		out.RoutineBlocks = *pc.RoutineAlloc
		out.RhythmBW = modern.RoutineAllocBandwidth(pc.RoutineAlloc)
	} else {
		out.RoutineBlocks = modern.FocusModeToRoutineAlloc(ws.Focus)
		out.RhythmBW = modern.RoutineAllocBandwidth(&out.RoutineBlocks)
	}
	out.TotalWhimsDone = pc.TotalWhimsFulfilled
	tick := ws.Clock.Tick
	for _, w := range pc.Whims {
		rem := 0
		if w.ExpiresTick > tick {
			rem = int(w.ExpiresTick - tick)
		}
		out.Whims = append(out.Whims, WhimRowView{
			ID:         w.ID,
			Kind:       w.Kind,
			TemplateID: w.TemplateID,
			Label:      e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.whim."+w.TemplateID, nil)),
			MonthsLeft: rem,
			Confronted: w.Confronted,
			Fulfilled:  w.Fulfilled,
		})
	}
	for _, g := range pc.CustomGoals {
		dl := 0
		if g.DeadlineTick > tick {
			dl = int(g.DeadlineTick - tick)
		}
		out.CustomGoals = append(out.CustomGoals, CustomGoalRowView{
			ID:           g.ID,
			Title:        g.Title,
			MetricKind:   g.MetricKind,
			MetricLabel:  e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.goal_metric."+g.MetricKind, nil)),
			TargetValue:  g.TargetValue,
			Completed:    g.Completed,
			DeadlineLeft: dl,
		})
	}
	activeVows := make(map[string]modern.ActiveVow, len(pc.LifeVows))
	for _, v := range pc.LifeVows {
		activeVows[v.ID] = v
	}
	for _, vid := range modern.AllLifeVowIDs() {
		av, isAct := activeVows[vid]
		out.LifeVows = append(out.LifeVows, LifeVowRowView{
			ID:                vid,
			Name:              e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.vow."+vid+".name", nil)),
			Desc:              e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.vow."+vid+".desc", nil)),
			MemoirTitle:       e.RenderTextRef(lang, kernel.NewTextRef(modern.VowMemoirTitleKey(vid), nil)),
			Active:            isAct,
			SustainedMonths:   av.SustainedMonths,
			Breached:          av.Breached,
			PendingCrossroads: av.PendingCrossroads,
		})
	}
	out.Moodlets = e.queryMoodletChips(lang, pc, tick)
	if e.Bundle != nil {
		liquid := ws.Ledger.Balance(actor.ID, cc.Currency)
		for _, r := range e.Bundle.RitualList() {
			costLoc := modern.ScaleUSD2026LocalPPP(ws, e.Components, &city, &cc, r.MonthlyCostUSD)
			isActive := slices.Contains(pc.Rituals, r.ID)
			avail := true
			lockReason := ""
			if !isActive {
				switch {
				case r.MinAge > 0 && pc.AgeYears < r.MinAge:
					avail = false
					lockReason = e.FormatCommandError(lang, &ActionBlockedError{
						Status: wire.ActionStatusAgeLocked,
						MinAge: r.MinAge,
						Detail: fmt.Sprintf("available from age %d", r.MinAge),
					})
				case len(pc.Rituals) >= modern.MaxActiveRituals:
					avail = false
					lockReason = e.RenderTextRef(lang, kernel.NewTextRef("modern.err.v2230_ritual_cap", map[string]kernel.ParamValue{
						"Max": kernel.IntParam(int64(modern.MaxActiveRituals)),
					}))
				case costLoc > 0 && liquid < costLoc:
					avail = false
					lockReason = e.FormatCommandError(lang, &ActionBlockedError{
						Status:        wire.ActionStatusNeedCash,
						RequiredMinor: costLoc,
						RequiredCcy:   cc.Currency,
						Detail:        "insufficient funds for ritual",
					})
				}
			}
			out.Rituals = append(out.Rituals, RitualRowView{
				ID:         r.ID,
				Name:       e.RenderTextRef(lang, kernel.NewTextRef(r.NameKey, nil)),
				Desc:       e.RenderTextRef(lang, kernel.NewTextRef(r.DescKey, nil)),
				Bandwidth:  r.BandwidthCost,
				CostText:   e.FormatDisplayMoney(costLoc, cc.Currency),
				CostMoney:  e.WireMoney(costLoc, cc.Currency),
				Active:     isActive,
				MinAge:     r.MinAge,
				Available:  avail,
				LockReason: lockReason,
			})
		}
	}
	lat := city.Latitude
	if lat == 0 {
		lat = 40.0
	}
	atm := modern.ComputeSeasonalWeatherAtmosphere(lat, int(tick%12), city.ActiveDisasterKind, ws.Seed, pc.ResidenceCityID, tick)
	out.WeatherSeasonKey = atm.SeasonKey
	out.WeatherUtilityPct = int(atm.UtilitySpikeBps / 100)
	return out
}

func (e *Engine) queryMoodletChips(lang string, pc modern.PersonComponent, tick kernel.Tick) []wire.MoodletChipDTO {
	if len(pc.Moodlets) == 0 {
		return nil
	}
	out := make([]wire.MoodletChipDTO, 0, len(pc.Moodlets))
	for _, m := range pc.Moodlets {
		if m.ExpiresTick > 0 && tick >= m.ExpiresTick {
			continue
		}
		rem := 0
		if m.ExpiresTick > tick {
			rem = int(m.ExpiresTick - tick)
		}
		out = append(out, wire.MoodletChipDTO{
			ID:         m.ID,
			Kind:       m.Kind,
			Label:      e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.moodlet."+m.Kind, nil)),
			Valence:    int(m.Valence),
			MonthsLeft: rem,
		})
	}
	return out
}

// QuerySanctuary projects O3 state (Magnum Opus, Sanctuary Rooms/Decor, Collections, Homestead, Alt Dwellings).
func (e *Engine) QuerySanctuary(lang string) SanctuaryView {
	var out SanctuaryView
	if e == nil || e.State == nil {
		return out
	}
	ws := e.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return out
	}
	out.HousingMode = pc.HousingMode
	for _, pp := range pc.PassionProjects {
		out.PassionProjects = append(out.PassionProjects, PassionProjectRowView{
			ID:             pp.ID,
			Kind:           pp.Kind,
			Name:           e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.passion."+pp.Kind+".name", nil)),
			Title:          pp.Title,
			Inscription:    pp.Inscription,
			ProgressMonths: pp.ProgressMonths,
			TargetMonths:   pp.TargetMonths,
			Bandwidth:      pp.BandwidthCost,
			Completed:      pp.Completed,
			InheritedGen:   pp.InheritedGen,
		})
	}
	for _, sp := range modern.AllPassionProjectSpecs() {
		upLoc := e.ScaleUSD2026ToLocal(sp.UpfrontMaterialUSD, cc.Currency)
		out.PassionOptions = append(out.PassionOptions, map[string]any{
			"kind":          sp.Kind,
			"name":          e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.passion."+sp.Kind+".name", nil)),
			"desc":          e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.passion."+sp.Kind+".desc", nil)),
			"target_months": sp.TargetMonths,
			"bandwidth":     sp.BandwidthCost,
			"cost_text":     e.FormatDisplayMoney(upLoc, cc.Currency),
		})
	}
	for _, pid := range e.sortedOwnedPropertyIDs(actor.ID) {
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, e.Components, modern.CompProperty)
		if !okP || modern.IsIncomeOnlyPropertyClass(modern.NormalizePropertyClass(prop.PropertyClass)) {
			continue
		}
		rooms := make([]string, 0, len(prop.Rooms))
		roomLbls := make([]string, 0, len(prop.Rooms))
		for _, r := range prop.Rooms {
			rooms = append(rooms, r.Kind)
			roomLbls = append(roomLbls, e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.room."+r.Kind+".name", nil)))
		}
		decorLbl := ""
		if modern.IsValidDecorStyle(prop.DecorStyle) {
			decorLbl = e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.decor."+prop.DecorStyle, nil))
		}
		out.Properties = append(out.Properties, PropertySanctuaryRowView{
			PropertyID: wire.NewEntityIDStr(pid),
			Name:       e.RenderTextRef(lang, pEnt.NameRef),
			Tier:       prop.PropertyTier,
			DecorStyle: prop.DecorStyle,
			DecorLabel: decorLbl,
			MaxRooms:   modern.MaxSanctuaryRoomsForProperty(prop.PropertyTier),
			Rooms:      rooms,
			RoomLabels: roomLbls,
		})
	}
	for _, rs := range modern.AllRoomUpgradeSpecs() {
		costLoc := e.ScaleUSD2026ToLocal(rs.CostUSD, cc.Currency)
		out.RoomOptions = append(out.RoomOptions, map[string]any{
			"kind":      rs.Kind,
			"name":      e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.room."+rs.Kind+".name", nil)),
			"desc":      e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.room."+rs.Kind+".desc", nil)),
			"cost_text": e.FormatDisplayMoney(costLoc, cc.Currency),
		})
	}
	for _, ds := range modern.AllDecorStyles() {
		out.DecorOptions = append(out.DecorOptions, map[string]any{
			"style": ds,
			"name":  e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.decor."+ds, nil)),
		})
	}
	if e.Bundle != nil {
		for _, col := range e.Bundle.CollectionList() {
			pieces := make([]CollectionPieceRowView, 0, len(col.Pieces))
			ownedCnt := 0
			for _, cp := range col.Pieces {
				owned := modern.HasOwnedCollectionPiece(pc.CollectionPieces, col.ID, cp.ID)
				if owned {
					ownedCnt++
				}
				pLoc := e.ScaleUSD2026ToLocal(cp.BasePriceUSD, cc.Currency)
				pieces = append(pieces, CollectionPieceRowView{
					PieceID:   cp.ID,
					Name:      e.RenderTextRef(lang, kernel.NewTextRef(cp.NameKey, nil)),
					Source:    cp.Source,
					PriceText: e.FormatDisplayMoney(pLoc, cc.Currency),
					Owned:     owned,
				})
			}
			out.Collections = append(out.Collections, CollectionSetRowView{
				ID:         col.ID,
				Name:       e.RenderTextRef(lang, kernel.NewTextRef(col.NameKey, nil)),
				Desc:       e.RenderTextRef(lang, kernel.NewTextRef(col.DescKey, nil)),
				Tier:       col.Tier,
				OwnedCount: ownedCnt,
				TotalCount: len(col.Pieces),
				Completed:  ownedCnt >= len(col.Pieces),
				MuseumLoan: slices.Contains(pc.LoanedCollections, col.ID),
				Pieces:     pieces,
			})
		}
	}
	if pc.Homestead != nil {
		lat := city.Latitude
		if lat == 0 {
			lat = 40.0
		}
		atm := modern.ComputeSeasonalWeatherAtmosphere(lat, int(ws.Clock.Tick%12), city.ActiveDisasterKind, ws.Seed, pc.ResidenceCityID, ws.Clock.Tick)
		out.Homestead = HomesteadView{
			Active:             true,
			Kind:               pc.Homestead.Kind,
			Name:               e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.homestead."+pc.Homestead.Kind+".name", nil)),
			PropertyID:         wire.NewEntityIDStr(pc.Homestead.PropertyID),
			SoilHealth:         pc.Homestead.SoilHealth,
			TendedThisSeason:   pc.Homestead.TendedThisSeason,
			TotalHarvests:      pc.Homestead.TotalHarvests,
			GroceryOffsetPct:   int(modern.HomesteadGroceryOffsetFraction(pc.Homestead, atm.SeasonKey) * 100),
			LifetimeMarketText: e.FormatDisplayMoney(pc.Homestead.LifetimeMarketRevUSD, ws.ReserveCurrency()),
		}
	}
	for _, hs := range modern.AllHomesteadSpecs() {
		costLoc := e.ScaleUSD2026ToLocal(hs.SetupCostUSD, cc.Currency)
		out.HomesteadOpts = append(out.HomesteadOpts, map[string]any{
			"kind":      hs.Kind,
			"name":      e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.homestead."+hs.Kind+".name", nil)),
			"desc":      e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.homestead."+hs.Kind+".desc", nil)),
			"bandwidth": hs.BandwidthCost,
			"cost_text": e.FormatDisplayMoney(costLoc, cc.Currency),
		})
	}
	for _, ad := range modern.AllAlternativeDwellingSpecs() {
		costLoc := e.ScaleUSD2026ToLocal(ad.PurchaseCostUSD, cc.Currency)
		out.AltDwellings = append(out.AltDwellings, AltDwellingOptionView{
			Mode:     ad.Mode,
			Label:    e.RenderTextRef(lang, kernel.NewTextRef("modern.housing_mode."+ad.Mode, nil)),
			Desc:     e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.dwelling."+ad.Mode+".desc", nil)),
			CostText: e.FormatDisplayMoney(costLoc, cc.Currency),
			Current:  pc.HousingMode == ad.Mode,
		})
	}
	return out
}

// buildHowTheyLivedMemoirParagraph renders the v2.23.0 "How They Lived" epilogue/memoir passage
// synthesizing Signature Personal Rituals, sustained Life Vows titles, and Magnum Opus Crafted Artifacts.
func (e *Engine) buildHowTheyLivedMemoirParagraph(lang string, pc modern.PersonComponent) string {
	var parts []string
	if len(pc.Rituals) > 0 && e.Bundle != nil {
		var rTexts []string
		for _, rid := range pc.Rituals {
			if def, ok := e.Bundle.Rituals[rid]; ok && def.MemoirKey != "" {
				rTexts = append(rTexts, e.RenderTextRef(lang, kernel.NewTextRef(def.MemoirKey, nil)))
			}
		}
		if len(rTexts) > 0 {
			parts = append(parts, e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.memoir.rituals_line", map[string]kernel.ParamValue{
				"Rituals": kernel.StrParam(joinMemoirPhrases(rTexts, lang)),
			})))
		}
	}
	var vowTitles []string
	for _, v := range pc.LifeVows {
		if v.SustainedMonths >= 24 {
			if tk := modern.VowMemoirTitleKey(v.ID); tk != "" {
				vowTitles = append(vowTitles, e.RenderTextRef(lang, kernel.NewTextRef(tk, nil)))
			}
		}
	}
	if len(vowTitles) > 0 {
		parts = append(parts, e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.memoir.vows_line", map[string]kernel.ParamValue{
			"Titles": kernel.StrParam(joinMemoirPhrases(vowTitles, lang)),
		})))
	}
	var artifacts []string
	for _, pp := range pc.PassionProjects {
		if pp.Completed {
			lbl := pp.ArtifactTitle
			if lbl == "" {
				lbl = e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.passion."+pp.Kind+".name", nil))
			}
			if pp.Inscription != "" {
				lbl = fmt.Sprintf("%s (%q)", lbl, pp.Inscription)
			}
			artifacts = append(artifacts, lbl)
		}
	}
	if len(artifacts) > 0 {
		parts = append(parts, e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.memoir.artifacts_line", map[string]kernel.ParamValue{
			"Artifacts": kernel.StrParam(joinMemoirPhrases(artifacts, lang)),
		})))
	}
	if len(parts) == 0 {
		return ""
	}
	heading := e.RenderTextRef(lang, kernel.NewTextRef("modern.v2230.memoir.how_they_lived_heading", nil))
	out := heading + ": "
	for i, p := range parts {
		if i > 0 {
			out += " "
		}
		out += p
	}
	return out
}

func joinMemoirPhrases(items []string, lang string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	case 2:
		conj := LookupPackLocaleText(lang, "modern.v2230.memoir.conj_and")
		if conj == "" {
			conj = " and "
		}
		return strings.Join(items, conj)
	default:
		sep := ", "
		conj := LookupPackLocaleText(lang, "modern.v2230.memoir.conj_oxford_and")
		if conj == "" {
			conj = ", and "
		}
		res := ""
		for i, it := range items {
			if i == len(items)-1 {
				res += conj + it
			} else if i > 0 {
				res += sep + it
			} else {
				res = it
			}
		}
		return res
	}
}
