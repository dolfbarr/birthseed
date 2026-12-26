package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// wireQuerySocialPersonDetail handles query.social_person_detail (UP-39), returning 100% of TUI
// person dossier fields: demographics, career, education, location, traits, health, compatibility
// factors, relationship axes, shared chronicle history, family/social ties, and available actions.
func (e *Engine) wireQuerySocialPersonDetail(lang string, params json.RawMessage, out wire.GenericViewDTO) (wire.GenericViewDTO, error) {
	var req struct {
		PersonID json.RawMessage `json:"person_id"`
		EntityID json.RawMessage `json:"entity_id"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return out, fmt.Errorf("%w: invalid person_id", ErrInvalidCommand)
		}
	}
	parseID := func(raw json.RawMessage) kernel.EntityID {
		s := strings.Trim(strings.TrimSpace(string(raw)), `"`)
		if s == "" || s == "null" {
			return 0
		}
		if v, err := strconv.ParseUint(s, 10, 64); err == nil {
			return kernel.EntityID(v)
		}
		return 0
	}
	targetID := parseID(req.PersonID)
	if targetID == 0 {
		targetID = parseID(req.EntityID)
	}
	if targetID == 0 {
		return out, fmt.Errorf("%w: person_id is required", ErrInvalidCommand)
	}
	ws := e.State
	ent := ws.Entities.Get(targetID)
	if ent == nil || ent.Kind != kernel.KindPerson {
		return out, fmt.Errorf("%w: person not found", ErrInvalidCommand)
	}
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson)
	if !okP {
		return out, fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	modern.EnsurePersonIdentity(ws.Seed, targetID, &pc)

	// Locate matching SocialContactRow from QuerySocial to guarantee 100% parity with TUI.
	sv := e.QuerySocial(lang)
	var row *SocialContactRow
	findIn := func(rows []SocialContactRow) *SocialContactRow {
		for i := range rows {
			if rows[i].PersonID == targetID {
				return &rows[i]
			}
		}
		return nil
	}
	row = findIn(sv.Contacts)
	if row == nil {
		row = findIn(sv.Peers)
	}
	if row == nil {
		row = findIn(sv.Memorial)
	}

	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	birthYear := ws.Clock.Calendar.StartYear + int(int64(pc.BirthTick)/tpy)
	if pc.BirthTick == 0 && pc.AgeYears > 0 {
		birthYear = ws.Clock.Year(ws.Clock.Tick) - pc.AgeYears
	}
	cityName := ""
	countryName := ""
	countryISO3 := ""
	if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
		cityName = e.RenderTextRef(lang, cEnt.NameRef)
	}
	if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
		countryName = e.RenderTextRef(lang, ctEnt.NameRef)
		if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okC {
			countryISO3 = cc.ISO3
		}
	}

	// Career & Education details.
	tCar, _, _ := kernel.GetComponent[modern.CareerComponent](ent, e.Components, modern.CompCareer)
	employerName := ""
	if tCar.EmployerID != 0 {
		if empEnt := ws.Entities.Get(tCar.EmployerID); empEnt != nil {
			employerName = e.RenderTextRef(lang, empEnt.NameRef)
		}
	}
	degrees := make([]map[string]any, 0, len(pc.EarnedDegrees))
	for _, ed := range pc.EarnedDegrees {
		degrees = append(degrees, map[string]any{
			"tier":         ed.Tier,
			"major_id":     ed.MajorID,
			"country_iso3": ed.CountryISO3,
		})
	}

	// Health & status.
	hp := math.Round(ent.BaseStats["core:stat:health"])
	stress := math.Round(ent.BaseStats["core:stat:stress"])

	// Shared chronicle history mentioning targetID.
	sharedHistory := make([]map[string]any, 0, 12)
	for i := len(ws.Chronicle) - 1; i >= 0 && len(sharedHistory) < 12; i-- {
		ce := ws.Chronicle[i]
		if kernel.IsWorldNewsEntry(ce) {
			continue
		}
		mentions := ce.ActorID == targetID
		if !mentions {
			for _, pv := range ce.Text.Params {
				if pv.Kind == kernel.ParamEntityRef && pv.EntityID == targetID {
					mentions = true
					break
				}
			}
		}
		if mentions {
			sharedHistory = append(sharedHistory, map[string]any{
				"seq":      ce.Seq,
				"tick":     ce.Tick,
				"date":     ws.Clock.FormatLang(ce.Tick, lang),
				"category": ce.Category,
				"text":     e.RenderTextRefAtTick(lang, ce.Text, ce.Tick),
			})
		}
	}

	// Family & close ties of targetID.
	ties := make([]map[string]any, 0)
	seenTies := make(map[kernel.EntityID]bool)
	for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelParent, kernel.RelChild, kernel.RelSibling} {
		for _, edge := range ws.Graph.Outgoing(targetID, rk) {
			oid := edge.OtherEnd(targetID)
			if oid == 0 || seenTies[oid] {
				continue
			}
			oEnt := ws.Entities.Get(oid)
			if oEnt == nil || oEnt.Kind != kernel.KindPerson {
				continue
			}
			seenTies[oid] = true
			ties = append(ties, map[string]any{
				"entity_id":     wire.NewEntityIDStr(oid),
				"name":          e.RenderTextRef(lang, oEnt.NameRef),
				"relation":      rk,
				"relation_text": e.ResolveRelationLabel(lang, rk, targetID, oid),
				"alive":         oEnt.Alive,
				"is_player":     oid == ws.ActiveActorID,
			})
		}
	}

	traitsText := make([]string, 0, len(pc.Traits))
	for _, tr := range pc.Traits {
		traitsText = append(traitsText, e.RenderTextRefForEntity(lang, kernel.NewTextRef("modern.trait."+tr, nil), targetID, 0))
	}

	out.Meta["entity_id"] = wire.NewEntityIDStr(targetID)
	out.Meta["person_id"] = uint64(targetID)
	out.Meta["full_name"] = e.RenderTextRef(lang, ent.NameRef)
	out.Meta["age_years"] = pc.AgeYears
	out.Meta["alive"] = ent.Alive
	out.Meta["bio_sex"] = pc.BiologicalSex
	out.Meta["gender"] = pc.GenderIdentity
	out.Meta["orientation"] = pc.RomanticOrientation
	out.Meta["birth_year"] = birthYear
	out.Meta["city"] = cityName
	out.Meta["country"] = countryName
	out.Meta["country_iso3"] = countryISO3
	out.Meta["nationality"] = e.resolveDisplayNationality(lang, ws, pc)
	out.Meta["employer"] = employerName
	out.Meta["sector_id"] = tCar.SectorID
	out.Meta["earned_degrees"] = degrees
	out.Meta["enrolled_degree"] = pc.EnrolledDegree
	out.Meta["traits"] = slices.Clone(pc.Traits)
	out.Meta["traits_text"] = traitsText
	out.Meta["health"] = hp
	out.Meta["stress"] = stress
	out.Meta["is_pregnant"] = pc.PregnancyMonthsLeft > 0
	out.Meta["pregnancy_months_left"] = pc.PregnancyMonthsLeft
	out.Meta["shared_history"] = sharedHistory
	out.Meta["ties"] = ties

	if row != nil {
		factors := make([]map[string]any, 0, len(row.CompatFactors))
		for _, f := range row.CompatFactors {
			factors = append(factors, map[string]any{
				"key":        f.Key,
				"label":      f.Label,
				"delta":      f.Delta,
				"delta_text": f.DeltaText,
			})
		}
		acts := make([]map[string]any, 0, len(row.AvailableActions))
		for _, a := range row.AvailableActions {
			var payloadObj any
			if len(a.Payload) > 0 {
				_ = json.Unmarshal(a.Payload, &payloadObj)
			}
			acts = append(acts, map[string]any{
				"kind":            a.Kind,
				"command_type":    a.CommandType,
				"title":           a.Title,
				"badge_text":      stripTUIBrackets(a.BadgeText),
				"enabled":         a.Enabled,
				"duration_months": a.DurationMonths,
				"payload":         payloadObj,
			})
		}
		out.Meta["relation"] = row.Relation
		out.Meta["relation_text"] = row.RelationText
		out.Meta["category"] = row.Category
		out.Meta["category_text"] = row.CategoryText
		out.Meta["stage"] = row.Stage
		out.Meta["stage_text"] = row.StageText
		out.Meta["origin"] = row.Origin
		out.Meta["origin_text"] = row.OriginText
		out.Meta["gender_text"] = row.GenderText
		out.Meta["orientation_text"] = row.OrientationText
		out.Meta["occupation"] = row.OccupationText
		out.Meta["school_status"] = row.SchoolStatusText
		out.Meta["strength"] = math.Round(row.Strength)
		out.Meta["trust"] = math.Round(row.Strength)
		out.Meta["romance"] = math.Round(row.Romance)
		out.Meta["strain"] = math.Round(row.Strain)
		out.Meta["rivalry_score"] = math.Round(row.RivalryScore)
		out.Meta["influence"] = math.Round(row.Influence)
		out.Meta["favor_balance"] = math.Round(row.FavorBalance)
		compatApplicable := ent.Alive && !modern.IsBloodRelativeKind(row.Relation) && row.CompatTier != ""
		out.Meta["compat_applicable"] = compatApplicable
		if compatApplicable {
			out.Meta["compatibility"] = math.Round(row.Compatibility)
			out.Meta["compat_uncertainty"] = math.Round(row.CompatUncertainty)
			out.Meta["compat_tier"] = row.CompatTier
			out.Meta["compat_tier_text"] = row.CompatTierText
			out.Meta["compat_factors"] = factors
		}
		out.Meta["is_romantic_eligible"] = row.IsRomanticEligible
		out.Meta["is_same_city"] = row.IsSameCity
		out.Meta["is_ldr"] = row.IsLDR
		out.Meta["stated_intent"] = row.StatedIntent
		out.Meta["stated_intent_text"] = row.StatedIntentText
		out.Meta["months_in_stage"] = row.MonthsInStage
		out.Meta["months_in_romance"] = row.MonthsInRomance
		out.Meta["can_marry_direct"] = row.CanMarryDirect
		out.Meta["has_prenup"] = row.HasPrenup
		out.Meta["in_counseling"] = row.InCounseling
		out.Meta["has_active_dispute"] = row.HasActiveDispute
		out.Meta["dispute_topic"] = row.DisputeTopic
		out.Meta["dispute_topic_text"] = row.DisputeTopicText
		out.Meta["rel_mode"] = row.RelMode
		out.Meta["rel_mode_text"] = row.RelModeText
		out.Meta["circle"] = row.Circle
		out.Meta["pin_level"] = row.PinLevel
		out.Meta["pin_level_text"] = row.PinLevelText
		out.Meta["reach_tier"] = row.ReachTierKey
		out.Meta["reach_tier_text"] = row.ReachTierText
		out.Meta["finances_text"] = row.FinancesText
		out.Meta["heritage_inline"] = row.HeritageInline
		out.Meta["belief_summary"] = row.BeliefSummary
		out.Meta["host_law_chip"] = row.HostLawChip
		out.Meta["co_parent_name"] = row.CoParentName
		out.Meta["death_cause"] = row.DeathCauseText
		out.Meta["death_year"] = row.DeathYear
		out.Meta["typology_fog_tier"] = row.TypologyFogTier
		out.Meta["typology_badge"] = row.TypologyBadge
		out.Meta["typology_color_hex"] = row.TypologyColorHex
		out.Meta["typology_archetype"] = row.TypologyArchetype
		out.Meta["typology_archetype_name"] = row.TypologyArchetypeName
		out.Meta["typology_axes"] = row.TypologyAxes
		out.Meta["available_actions"] = acts
	}
	return out, nil
}
