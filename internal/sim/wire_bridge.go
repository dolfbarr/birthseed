package sim

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/storage"
)

var (
	choiceParenRe     = regexp.MustCompile(`\s*\(([^()]*)\)`)
	choiceMultiSpcRe  = regexp.MustCompile(`\s{2,}`)
	choicePunctSpcRe  = regexp.MustCompile(`\s+([.,;:!?])`)
	choicePureMoneyRe = regexp.MustCompile(`^\s*[+-]?(?:[$€£¥₽]|Int\$|USD|EUR|RUB|GBP|CHF|CNY)?\s*[\d,.\s]+(?:[kKmMbB])?\s*(?:[$€£¥₽]|USD|EUR|RUB)?\s*$`)
	choiceSpoilerKwRe = regexp.MustCompile(`(?i)(?:[+-]\s*(?:\d|\p{L})|\d+\s*%|\b(?:stress|strain|odds|rep|reputation|edu|education|health|bond|bonds|warmth|trust|affinity|rel|heat|risk|chance|int|phy|cha|wil|luk|bw|bandwidth|load|skill|skills|xp|grade|grades|salary|bonus|panel|ic|high-int|high-cha|high-wil|high-phy|penalty|fine|free|paid|safe|no cost|no fee|no loss|months|month|sentence|prison|jail|condition|recovery|morale|happiness|respect|standing|approval|support|seats|votes|survival|retention|audit|compliance|burnout|trauma|coping|energy|mood|social|career|promo|promotion|keep searching|acquittal|upside|uncertainty|asylum record|favor|cooldown|focus:|starts recovery)\b)`)
)

// StripEventChoiceStatSpoilers removes parenthesized stat, odds, stress, and mechanic spoiler tags
// from narrative event choice labels while preserving factual currency-only parentheticals (e.g. "($500)").
func StripEventChoiceStatSpoilers(label string) string {
	if !strings.Contains(label, "(") {
		return strings.TrimSpace(label)
	}
	cleaned := choiceParenRe.ReplaceAllStringFunc(label, func(seg string) string {
		m := choiceParenRe.FindStringSubmatch(seg)
		if len(m) < 2 {
			return seg
		}
		inner := strings.TrimSpace(m[1])
		if inner == "" {
			return ""
		}
		if choicePureMoneyRe.MatchString(inner) {
			return seg
		}
		if choiceSpoilerKwRe.MatchString(inner) {
			return ""
		}
		return seg
	})
	cleaned = choiceMultiSpcRe.ReplaceAllString(strings.TrimSpace(cleaned), " ")
	cleaned = choicePunctSpcRe.ReplaceAllString(cleaned, "$1")
	if cleaned == "" {
		return strings.TrimSpace(label)
	}
	return cleaned
}

// LocaleCatalogWithMorphology returns a complete LocaleCatalogDTO including CLDR plurals and RU morphology.
func (e *Engine) LocaleCatalogWithMorphology(lang string) wire.LocaleCatalogDTO {
	if e == nil || e.Bundle == nil || e.Bundle.Catalog == nil {
		return wire.LocaleCatalogDTO{Lang: lang}
	}
	base := e.LocaleCatalog(lang)
	keys := e.Bundle.Catalog.Keys(lang)
	entries := make(map[string]wire.LocaleEntryDTO, len(keys))
	for _, k := range keys {
		ent := e.Bundle.Catalog.Bundles[lang][k]
		dto := wire.LocaleEntryDTO{
			Text:   ent.Text,
			Gender: ent.Gender,
			Prep:   ent.Prep,
			Cases:  ent.Cases,
		}
		if len(ent.Forms) > 0 {
			dto.Forms = make(map[string]string, len(ent.Forms))
			for cat, txt := range ent.Forms {
				dto.Forms[string(cat)] = txt
			}
		}
		entries[k] = dto
	}
	base.Entries = entries
	return base
}

// WireMoney formats a fixed-point Amount into a transport-safe MoneyDTO with optional display-currency conversion.
func (e *Engine) WireMoney(a kernel.Amount, ccy kernel.ResourceID) wire.MoneyDTO {
	if ccy == "" && e != nil && e.State != nil {
		ccy = e.State.ReserveCurrency()
	}
	if ccy == "" {
		ccy = kernel.ReserveCurrency
	}
	sym := "$"
	if e != nil {
		sym = e.currencySymbol(ccy)
	}
	dto := wire.NewMoneyDTO(a, ccy, sym)
	if e != nil && (e.DisplayCurrency() != DisplayCurrencyLocal || e.DisplayPriceBasis() == DisplayPriceBasisReal2026) {
		dispCcy := ccy
		if dc := e.DisplayCurrency(); dc != DisplayCurrencyLocal {
			dispCcy = kernel.ResourceID(dc)
		}
		if dispCcy != ccy || e.DisplayPriceBasis() == DisplayPriceBasisReal2026 {
			conv, dispSym := e.ConvertForDisplay(a, ccy)
			disp := wire.NewMoneyDTO(conv, dispCcy, dispSym)
			dto.Display = &disp
		}
	}
	return dto
}

func (e *Engine) actorLocalCurrency() kernel.ResourceID {
	if e == nil || e.State == nil {
		return kernel.ReserveCurrency
	}
	ws := e.State
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.BorrowComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			if pc.ResidenceCountryID != 0 {
				if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
					if cc, okC, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okC && cc.Currency != "" {
						return cc.Currency
					}
				}
			}
		}
	}
	return ws.ReserveCurrency()
}

// wireMoneyPreferLocal populates MoneyDTO.Display in localCcy when DisplayCurrency is Local ("local" / "")
// and localCcy differs from nativeCcy (e.g. reserve USD converted into EUR for an Italian character),
// preserving MinorUnits & Currency in native reserve units for full wire backward compatibility.
func (e *Engine) wireMoneyPreferLocal(a kernel.Amount, nativeCcy, localCcy kernel.ResourceID) wire.MoneyDTO {
	dto := e.WireMoney(a, nativeCcy)
	if e == nil || e.State == nil {
		return dto
	}
	dc := e.DisplayCurrency()
	if (dc != "" && dc != DisplayCurrencyLocal) || e.DisplayPriceBasis() == DisplayPriceBasisPPP2026 {
		return dto
	}
	normNative := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(nativeCcy))))
	normLocal := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(localCcy))))
	if normLocal == "" || normLocal == normNative {
		return dto
	}
	conv, sym := e.convertNominalToCurrency(a, normNative, normLocal)
	if e.DisplayPriceBasis() == DisplayPriceBasisReal2026 {
		conv = e.applyPriceBasisDeflation(conv, normLocal)
	}
	disp := wire.NewMoneyDTO(conv, normLocal, sym)
	dto.Display = &disp
	return dto
}

// WireCommandCatalog returns the sorted command registry metadata with generated typed field schemas.
func (e *Engine) WireCommandCatalog() wire.CommandCatalogDTO {
	return e.WireCommandCatalogLocalized("en")
}

// lookupLocaleFirst returns the first present localized text for the given keys, or "" if none exist.
func (e *Engine) lookupLocaleFirst(lang string, keys ...string) string {
	if e == nil || e.Bundle == nil || e.Bundle.Catalog == nil {
		return ""
	}
	for _, k := range keys {
		if k == "" {
			continue
		}
		if e.Bundle.Catalog.HasKey(lang, k) || e.Bundle.Catalog.HasKey("en", k) {
			txt := e.RenderTextRef(lang, kernel.NewTextRef(k, nil))
			if txt != "" && !strings.HasPrefix(txt, "[missing:") {
				return txt
			}
		}
	}
	return ""
}

// WireCommandCatalogLocalized returns the sorted command registry metadata with localized titles,
// category/field labels, descriptions, and live actor availability (v2.3.0 F2 / v2.23.1).
func (e *Engine) WireCommandCatalogLocalized(lang string) wire.CommandCatalogDTO {
	if lang != "ru" {
		lang = "en"
	}
	cmds := e.RegisteredCommands()

	isSandbox := false
	actorAge := -1
	actorAlive := false
	if e != nil && e.State != nil {
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			actorAlive = actor.Alive
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
				isSandbox = pc.Mode == modern.LaunchModeCustomBirth && !e.IsIronman()
				actorAge = pc.AgeYears
			}
		}
	}

	hubByCmd := make(map[string]ActionRowView, 64)
	hubByIntent := make(map[string]ActionRowView, 16)
	if e != nil && e.State != nil {
		hub := e.QueryActionsHub(lang, ActionHubContext{})
		for _, cat := range hub.Categories {
			for _, act := range cat.Actions {
				if act.IntentID != "" {
					hubByIntent[act.IntentID] = act
				}
				if act.Command == nil || act.Command.Type == "" {
					continue
				}
				prev, exists := hubByCmd[act.Command.Type]
				if !exists || (prev.Status != wire.ActionStatusReady && act.Status == wire.ActionStatusReady) {
					hubByCmd[act.Command.Type] = act
				}
			}
		}
	}
	// Map intent-driven Actions Hub rows to their underlying command types so commands.catalog shares live gating.
	intentToCmd := map[string]string{
		"open_lifestyle_modal": CmdSetLifestyle,
		"open_job_search":      CmdApplyJob,
	}
	for intentID, mappedCmd := range intentToCmd {
		if _, hasCmd := hubByCmd[mappedCmd]; !hasCmd {
			if act, hasInt := hubByIntent[intentID]; hasInt {
				hubByCmd[mappedCmd] = act
			}
		}
	}

	out := make([]wire.CommandSchemaDTO, 0, len(cmds))
	for _, cmdType := range cmds {
		cat := categorizeWireCommand(cmdType)
		catLabel := e.lookupLocaleFirst(lang, "ui.cmd_cat."+cat)
		if catLabel == "" {
			catLabel = humanizeCommandTitle(cat)
		}

		hr, inHub := hubByCmd[cmdType]
		cmdKey := strings.TrimPrefix(cmdType, "modern:cmd:")
		cmdKey = strings.TrimPrefix(cmdKey, "core:cmd:")
		cmdKey = strings.TrimPrefix(cmdKey, "modern:")
		cmdKey = strings.TrimPrefix(cmdKey, "core:")
		title := e.lookupLocaleFirst(lang, "modern.cmd."+cmdKey, "ui.cmd."+cmdKey, "ui.cmd."+cmdKey+".title")
		if title == "" && inHub && hr.Title != "" {
			title = hr.Title
		}
		if title == "" {
			title = humanizeCommandTitle(cmdKey)
		}

		desc := e.lookupLocaleFirst(lang, "ui.cmd."+cmdKey+"_sub", "ui.cmd."+cmdKey+".sub")
		if desc == "" && inHub {
			desc = hr.Subtitle
		}

		rawFields := generatedCommandFieldSchemas[cmdType]
		var fields []wire.CommandFieldSchemaDTO
		hasRequired := false
		if len(rawFields) > 0 {
			fields = make([]wire.CommandFieldSchemaDTO, len(rawFields))
			for i, rf := range rawFields {
				f := rf
				f.Title = e.lookupLocaleFirst(lang, "ui.cmd_field."+f.Name)
				if f.Title == "" {
					f.Title = humanizeCommandTitle(f.Name)
				}
				if len(f.Enum) == 0 {
					if canon := canonicalCommandFieldEnums(cmdType, f.Name); len(canon) > 0 {
						f.Enum = canon
					}
				}
				if f.Required {
					hasRequired = true
				}
				fields[i] = f
			}
		}

		status := wire.ActionStatusReady
		avail := true
		lockReason := ""
		minAge := commandCatalogMinAge(cmdType)
		switch {
		case strings.HasPrefix(cmdType, "sandbox_") && !isSandbox:
			status = wire.ActionStatusSandboxOnly
			avail = false
			lockReason = e.RenderTextRef(lang, kernel.NewTextRef("modern.err.sandbox_only_detail", nil))
		case actorAge >= 0 && !actorAlive && !isPostDeathAllowedCommand(cmdType):
			status = wire.ActionStatusBlocked
			avail = false
			lockReason = e.RenderTextRef(lang, kernel.NewTextRef("modern.err.unavailable", nil))
		case actorAge >= 0 && minAge > 0 && actorAge < minAge:
			// PT-50: Enforce MinAge lifecycle gate BEFORE invoking Preview({}) so Age-0 newborns
			// never expose adult commands as available and never trigger error_contract stderr spam.
			status = wire.ActionStatusAgeLocked
			avail = false
			lockReason = e.RenderTextRef(lang, kernel.NewTextRef("modern.err.age_min_detail", map[string]kernel.ParamValue{
				"Min": kernel.IntParam(int64(minAge)),
			}))
		case inHub:
			status = hr.Status
			avail = hr.Status == wire.ActionStatusReady
			lockReason = hr.BlockReason
			if hr.MinAge > minAge {
				minAge = hr.MinAge
			}
		case !hasRequired && e != nil && e.State != nil:
			prev := e.previewInternal(lang, kernel.CommandEnvelope{Type: cmdType}, true)
			status = prev.Status
			avail = prev.Valid
			lockReason = prev.ErrorText
			if prev.MinAge > minAge {
				minAge = prev.MinAge
			}
		case hasRequired && e != nil && e.State != nil:
			prev := e.previewInternal(lang, kernel.CommandEnvelope{Type: cmdType, Payload: []byte("{}")}, true)
			if prev.Status == wire.ActionStatusAgeLocked || prev.Status == wire.ActionStatusSandboxOnly ||
				prev.Status == wire.ActionStatusPrereq || prev.Status == wire.ActionStatusCompleted ||
				prev.Status == wire.ActionStatusCooldown || prev.Status == wire.ActionStatusInProgress {
				status = prev.Status
				avail = false
				lockReason = prev.ErrorText
				if prev.MinAge > minAge {
					minAge = prev.MinAge
				}
			}
		}

		out = append(out, wire.CommandSchemaDTO{
			Type:          cmdType,
			Title:         title,
			Category:      cat,
			CategoryLabel: catLabel,
			Description:   desc,
			Available:     avail,
			Status:        status,
			LockReason:    lockReason,
			MinAge:        minAge,
			Fields:        fields,
		})
	}
	return wire.CommandCatalogDTO{
		WireVersion: wire.WireVersion,
		Commands:    out,
	}
}

func isPostDeathAllowedCommand(cmdType string) bool {
	switch cmdType {
	case CmdPassToHeir, CmdSwitchActor, CmdSetCadence, CmdToggleAutopilot,
		CmdToggleStarChronicle, CmdAddJournalNote, CmdSetNicknameEpitaph, CmdResolveInterrupt:
		return true
	}
	return false
}

// commandCatalogMinAge returns the canonical minimum actor age for commands.catalog introspection (PT-50).
// Adult gameplay commands default to 18; only explicitly infant/child/teen/meta commands allow younger ages.
func commandCatalogMinAge(cmdType string) int {
	if strings.HasPrefix(cmdType, "sandbox_") {
		return 0
	}
	switch cmdType {
	// Meta / lifecycle / narrative / infant-safe commands (age 0+).
	case CmdResolveInterrupt, CmdSetFocus, CmdSetCadence, CmdToggleAutopilot,
		CmdSwitchActor, CmdPassToHeir,
		CmdToggleStarChronicle, CmdAddJournalNote, CmdPinMemoryAnchor, CmdSetNicknameEpitaph,
		CmdDismissWhim, CmdConfrontFear, CmdAddCustomGoal, CmdToggleBucketGoal,
		CmdAcceptOpportunity, CmdPinOpportunity,
		CmdSocialAction, CmdSetSocialPriority, CmdSetContactPin,
		CmdManageSpecialNeedsCare, CmdVisitClinicWorkup:
		return 0
	// Childhood / elementary school age (6+).
	case CmdSetChildhoodActivity, CmdSetSchoolOption, CmdStartHobby, CmdUpgradeHobbyTier,
		CmdDropHobby, CmdAttendHobbyClub, CmdEnterCompetition,
		CmdAdoptFavoriteClub, CmdAttendClubMatch, CmdUpdateRoutineHabits:
		return 6
	// Pre-teen (12+).
	case CmdTakeLanguageCourse, CmdToggleRitual, CmdStartPassionProject, CmdAdvancePassionProject,
		CmdAcquireCollectionPiece, CmdRenamePet:
		return 12
	// Early teen (14+).
	case CmdRegisterBirth, CmdSetLifeRhythm, CmdTakeLifeVow, CmdResolveVowCrossroads,
		CmdChangeName, CmdSetPronounPolicy, CmdToggleDiscreetMode,
		CmdEnrollEducation,
		CmdAskRecommendation, CmdRequestAccommodation:
		return 14
	// Older teen (16+).
	case CmdChangeBelief, CmdStartCreativeProject, CmdToggleSideHustle, CmdAdoptPet,
		CmdBuyItem, CmdPublishWork, CmdAuditionIdol, CmdAuditionSymphony,
		CmdPreventiveScreening, CmdAttendTherapy, CmdQuitHabit, CmdDistancePeer,
		CmdDonateBlood, CmdEnterShelter, CmdSetYouthAllowancePolicy:
		return 16
	case CmdBecomeFosterParent:
		return 25
	default:
		// All remaining adult career, finance, housing, crime, politics, migration, business,
		// markets, family planning, romance, legal, and civic commands require age 18+.
		return 18
	}
}

// canonicalCommandFieldEnums provides complete enum options for commands.catalog fields
// whose payload structs accept dynamic or domain-catalog identifiers (PT-58).
func canonicalCommandFieldEnums(cmdType, fieldName string) []string {
	switch {
	case cmdType == CmdCommitOffense && fieldName == "offense_id":
		defs := modern.AllOffenseDefs()
		out := make([]string, 0, len(defs))
		for _, d := range defs {
			out = append(out, d.ID)
		}
		return out
	case cmdType == CmdApplyWelfare && fieldName == "program":
		return []string{modern.WelfareProgramUnemployment, modern.WelfareProgramBasicAid}
	case cmdType == CmdStartCreativeProject && fieldName == "medium":
		return []string{modern.CreativeMediumFilm, modern.CreativeMediumMusicAlbum, modern.CreativeMediumBookDoc}
	case cmdType == CmdStartPrototype && fieldName == "domain":
		specs := modern.CanonicalPrototypeDomains()
		out := make([]string, 0, len(specs))
		for _, s := range specs {
			out = append(out, s.Domain)
		}
		return out
	case (cmdType == CmdTakeLifeVow || cmdType == CmdResolveVowCrossroads) && fieldName == "vow_id":
		return modern.AllLifeVowIDs()
	case (cmdType == CmdJoinSyndicate || cmdType == CmdFoundSyndicateCrew) && fieldName == "archetype":
		defs := modern.AllSyndicateArchetypes()
		out := make([]string, 0, len(defs))
		for _, d := range defs {
			out = append(out, d.ID)
		}
		return out
	case cmdType == CmdStartBusiness && fieldName == "archetype":
		specs := modern.CanonicalBusinessArchetypes()
		out := make([]string, 0, len(specs))
		for _, s := range specs {
			out = append(out, s.ID)
		}
		return out
	case cmdType == CmdManageSyndicateRacket && fieldName == "racket_id":
		defs := modern.AllSyndicateRackets()
		out := make([]string, 0, len(defs))
		for _, d := range defs {
			out = append(out, d.ID)
		}
		return out
	case cmdType == CmdApplyVisa && fieldName == "kind":
		return []string{
			modern.VisaSkilledWork, modern.VisaWorkingHoliday, modern.VisaSpouseFamily,
			modern.VisaDigitalNomad, modern.VisaInvestor, modern.VisaPermanentRes,
			modern.VisaAsylum, modern.VisaGuestWorker, modern.VisaAncestryRepatriation,
		}
	case cmdType == CmdSwapRetailFX && fieldName == "target_currency":
		return []string{"usd", "eur"}
	case cmdType == CmdSwapRetailFX && fieldName == "direction":
		return []string{"buy", "sell"}
	case cmdType == CmdOffshoreTransfer && fieldName == "direction":
		return []string{"deposit", "withdraw"}
	case cmdType == CmdEnrollEducation && fieldName == "kind":
		return []string{"degree", "credential", "course"}
	case cmdType == CmdRunCampaign && fieldName == "kind":
		return []string{"job_hunt", "venture_pitch"}
	case cmdType == CmdStartPassionProject && fieldName == "kind":
		specs := modern.AllPassionProjectSpecs()
		out := make([]string, 0, len(specs))
		for _, s := range specs {
			out = append(out, s.Kind)
		}
		return out
	case cmdType == CmdEstablishHomestead && fieldName == "kind":
		specs := modern.AllHomesteadSpecs()
		out := make([]string, 0, len(specs))
		for _, s := range specs {
			out = append(out, s.Kind)
		}
		return out
	}
	return nil
}

func humanizeCommandTitle(cmdType string) string {
	parts := strings.Split(cmdType, "_")
	for i, p := range parts {
		if len(p) == 0 {
			continue
		}
		switch p {
		case "ipo", "vc", "lp", "cd", "sbloc", "heloc", "mfo", "sfo", "cre", "usd", "ai", "rd", "gm", "ivf", "id", "dna", "nda", "whv", "hrt":
			parts[i] = strings.ToUpper(p)
		default:
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

func categorizeWireCommand(cmdType string) string {
	switch {
	case strings.Contains(cmdType, "equity"), strings.Contains(cmdType, "bond"), strings.Contains(cmdType, "deposit"), strings.Contains(cmdType, "invest"), strings.Contains(cmdType, "loan"), strings.Contains(cmdType, "heloc"), strings.Contains(cmdType, "bankrupt"), strings.Contains(cmdType, "pension"), strings.Contains(cmdType, "retire"), strings.Contains(cmdType, "tax"), strings.Contains(cmdType, "remit"):
		return "finance"
	case strings.Contains(cmdType, "career"), strings.Contains(cmdType, "job"), strings.Contains(cmdType, "study"), strings.Contains(cmdType, "degree"), strings.Contains(cmdType, "uni"), strings.Contains(cmdType, "side_hustle"), strings.Contains(cmdType, "promotion"), strings.Contains(cmdType, "license"), strings.Contains(cmdType, "credential"), strings.Contains(cmdType, "childhood_activity"):
		return "career_education"
	case strings.Contains(cmdType, "business"), strings.Contains(cmdType, "firm"), strings.Contains(cmdType, "ipo"), strings.Contains(cmdType, "vc"), strings.Contains(cmdType, "family_office"), strings.Contains(cmdType, "proxy_fight"), strings.Contains(cmdType, "take_private"):
		return "business"
	case strings.Contains(cmdType, "housing"), strings.Contains(cmdType, "property"), strings.Contains(cmdType, "mortgage"), strings.Contains(cmdType, "relocate"), strings.Contains(cmdType, "visa"), strings.Contains(cmdType, "travel"):
		return "housing_mobility"
	case strings.Contains(cmdType, "health"), strings.Contains(cmdType, "therapy"), strings.Contains(cmdType, "hrt"), strings.Contains(cmdType, "wellness"), strings.Contains(cmdType, "habit"), strings.Contains(cmdType, "hobby"), strings.Contains(cmdType, "pet"), strings.Contains(cmdType, "lifestyle"), strings.Contains(cmdType, "retirement_pursuit"):
		return "health_lifestyle"
	case strings.Contains(cmdType, "social"), strings.Contains(cmdType, "date"), strings.Contains(cmdType, "marry"), strings.Contains(cmdType, "divorce"), strings.Contains(cmdType, "child"), strings.Contains(cmdType, "family"), strings.Contains(cmdType, "heir"), strings.Contains(cmdType, "estate"), strings.Contains(cmdType, "secret"):
		return "social_family"
	case strings.Contains(cmdType, "crime"), strings.Contains(cmdType, "syndicate"), strings.Contains(cmdType, "civic"), strings.Contains(cmdType, "election"), strings.Contains(cmdType, "lobby"):
		return "civic_crime"
	default:
		return "core"
	}
}

// WireOverview maps Engine HUD and active character dossier into wire.OverviewDTO.
func (e *Engine) WireOverview(lang, timelineID string) wire.OverviewDTO {
	if e == nil || e.State == nil {
		return wire.OverviewDTO{TimelineID: timelineID}
	}
	ws := e.State
	hud := e.QueryHUD(lang, timelineID)
	resCur := ws.ReserveCurrency()
	localCur := hud.CashCurrency
	if localCur == "" {
		localCur = e.actorLocalCurrency()
	}
	out := wire.OverviewDTO{
		TimelineID:         timelineID,
		ActorID:            wire.NewEntityIDStr(ws.ActiveActorID),
		FullName:           hud.FullName,
		AgeYears:           hud.AgeYears,
		Alive:              hud.Alive,
		Tick:               ws.Clock.Tick,
		Date:               ws.Clock.FormatLang(ws.Clock.Tick, lang),
		Cadence:            ws.Clock.Cadence.String(),
		Focus:              string(ws.Focus),
		Currency:           hud.CashCurrency,
		ReserveCurrency:    resCur,
		CashLocal:          e.WireMoney(hud.CashLocal, hud.CashCurrency),
		NetWorthReserve:    e.wireMoneyPreferLocal(hud.NetWorthUSD, resCur, localCur),
		MonthlyIncome:      e.WireMoney(0, hud.CashCurrency),
		MonthlyExpenses:    e.WireMoney(0, hud.CashCurrency),
		Health:             hud.Health,
		Stress:             hud.Stress,
		Education:          hud.Education,
		Reputation:         hud.Reputation,
		BandwidthUsed:      hud.BandwidthUsed,
		BandwidthTotal:     hud.BandwidthCap,
		IronmanMode:        ws.IronmanMode,
		PendingInterrupts:  len(ws.PendingInterrupts),
		Opportunities:      len(ws.Opportunities),
		DisplayPriceBasis:  e.DisplayPriceBasis(),
		PriceBasisDeflator: e.PriceBasisDeflator(hud.CashCurrency),
	}
	weather := e.QuerySeasonalWeather(lang)
	out.SeasonalWeatherLabel = weather.Label
	out.SeasonalWeatherKey = weather.SeasonKey
	out.SeasonalTempC = weather.TempC
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		out.Happiness = math.Max(0, math.Min(100, 100.0-hud.Stress*0.65+hud.Health*0.15))
		out.SocialCapital = actor.BaseStats["modern:stat:social_capital"]
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			out.LifeStage = lifeStageKey(pc.AgeYears)
			idOv := e.QueryIdentityOverview(lang)
			out.BiologicalSex = idOv.BioSexLabel
			out.GenderIdentity = idOv.GenderLabel
			out.RomanticOrientation = idOv.OrientationLabel
			out.PronounPolicy = idOv.PronounPolicyLabel
			if pc.ChildhoodActivity != "" {
				out.ChildhoodActivity = e.RenderTextRef(lang, kernel.NewTextRef("modern.child_act."+pc.ChildhoodActivity, nil))
			}
			if pc.AgeYears >= 6 && pc.AgeYears < 18 {
				out.YouthAllowancePolicy = modern.NormalizeYouthAllowancePolicy(pc.YouthAllowancePolicy)
			}
			if pc.RetirementPursuit != "" {
				out.RetirementPursuit = e.RenderTextRef(lang, kernel.NewTextRef("modern.ret_pursuit."+pc.RetirementPursuit, nil))
			}
			out.LifestyleTier = pc.LifestyleTier
			out.HousingMode = pc.HousingMode
			out.Moodlets = e.queryMoodletChips(lang, pc, ws.Clock.Tick)
			if pc.RoutineAlloc != nil && modern.ValidateRoutineAlloc(*pc.RoutineAlloc) {
				cp := *pc.RoutineAlloc
				out.RoutineAlloc = &cp
			}
			out.CustomNickname = pc.CustomNickname
			out.CustomEpitaph = pc.CustomEpitaph
			out.StarredChronicleSeqs = slices.Clone(pc.StarredChronicleSeqs)
			out.DiscoveredGifts = slices.Clone(pc.DiscoveredGifts)
			if len(pc.DiscoveredGifts) > 0 {
				giftLabels := make([]string, 0, len(pc.DiscoveredGifts))
				for _, g := range pc.DiscoveredGifts {
					lbl := e.lookupLocaleFirst(lang, "modern.gift."+g)
					if lbl == "" {
						lbl = humanizeCommandTitle(g)
					}
					giftLabels = append(giftLabels, lbl)
				}
				out.DiscoveredGiftLabels = giftLabels
			}
			out.ChildhoodDreamTrack = pc.ChildhoodDreamTrack
			if pc.ChildhoodDreamTrack != "" {
				out.ChildhoodDreamLabel = e.lookupLocaleFirst(lang, "modern.track."+pc.ChildhoodDreamTrack)
			}
			out.ChildhoodDreamFulfilled = pc.ChildhoodDreamFulfilled
			if pc.Temperament != nil {
				out.TemperamentSurgency = pc.Temperament.Surgency
				out.TemperamentNegAff = pc.Temperament.NegativeAffectivity
				out.TemperamentEffCtrl = pc.Temperament.EffortfulControl
			}
			out.BirthRegistered = pc.IsBirthRegistered()
			out.StatelessCohortID = pc.StatelessCohortID
			if pc.StatelessCohortID != "" {
				out.StatelessCohortLabel = e.lookupLocaleFirst(lang, "modern.stateless."+pc.StatelessCohortID)
			}
			out.SocialStratum = pc.SocialStratum
			if pc.SocialStratum != "" {
				out.SocialStratumLabel = e.lookupLocaleFirst(lang, "modern.stratum."+pc.SocialStratum)
			}
			out.TraditionalLivelihoodID = pc.TraditionalLivelihoodID
			if pc.TraditionalLivelihoodID != "" {
				out.TraditionalLivelihoodLabel = e.lookupLocaleFirst(lang, "modern.livelihood."+pc.TraditionalLivelihoodID)
			}
			out.BirthMonth = pc.BirthMonth
			out.Zygosity = pc.Zygosity
			out.MultipleBirthGroupID = pc.MultipleBirthGroupID
			out.BirthOrderInMultiple = pc.BirthOrderInMultiple
			out.MenarcheOccurred = pc.MenarcheOccurred
			out.VoiceBreakOccurred = pc.VoiceBreakOccurred
			out.MenopauseOccurred = pc.MenopauseOccurred
			out.SurgicalMenopause = pc.SurgicalMenopause
			out.HRTActive = pc.HRTActive
			out.FamilyStructure = pc.FamilyStructure
			out.SecondaryTrackID = pc.SecondaryTrackID
			out.MagnetSchool = pc.MagnetSchool
			out.NationalExamScore = pc.NationalExamScore
			out.ExamRetakeMonthsLeft = pc.ExamRetakeMonthsLeft
			out.EnrolledStudyMode = pc.EnrolledStudyMode
			out.HIndex = pc.HIndex
			out.MilitaryServiceMonths = pc.MilitaryServiceMonths
			if pc.Military != nil {
				out.MilitaryAcademyActive = pc.Military.AcademyActive
				out.MilitaryPensionVested = pc.Military.PensionVested
			}
			out.BankingTier = modern.EffectiveBankingTier(pc)
			out.ShelterStage = pc.ShelterStage
			out.CommuteMode = pc.CommuteMode
			out.CommuteZone = pc.CommuteZone
			if pc.SelfBuild != nil {
				out.SelfBuildStage = pc.SelfBuild.Stage
			}
			out.FoundationChairRole = pc.FoundationChairRole
			out.WorkFTEPct = modern.EffectiveWorkFTEBps(pc) / 100
			out.COBRACoverageKind = pc.COBRACoverageKind
			out.COBRAMonthsLeft = pc.COBRAMonthsLeft
			out.StudentLoanPlan = pc.StudentLoanRepaymentPlan
			out.PSLFMonths = pc.PSLFQualifyingMonths
			if pc.FrozenDepositLocal > 0 {
				fCcy := pc.FrozenDepositCurrency
				if fCcy == "" {
					fCcy = localCur
				}
				m := e.WireMoney(pc.FrozenDepositLocal, fCcy)
				out.FrozenDepositLocal = &m
			}
			out.PublicHousingQueue = pc.PublicHousingQueueScheme
			out.PublicHousingTicks = pc.PublicHousingQueueTicks
			out.UndergroundStudyCount = pc.UndergroundStudyCount
			out.TrailingSpouseEAD = pc.TrailingSpouseEADActive
			out.HagueConsentObtained = pc.HagueConsentObtained
			if pc.ResidenceCountryID != 0 {
				if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
					out.CountryName = e.RenderTextRef(lang, cEnt.NameRef)
					if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okC {
						out.CountryISO3 = cc.ISO3
						out.Currency = cc.Currency
						out.ActiveWarKind = cc.ActiveWarKind
						out.PaymentRailTag = cc.PaymentRailTag
						gProf := modern.GenderInstitutionProfileForISO3(cc.ISO3, ws.Clock.Year(ws.Clock.Tick))
						out.WBLScore = gProf.WBLScore
						out.SIGIScore = gProf.SIGIScore
						out.FemaleEduBanned = gProf.FemaleEduBanLevel == modern.FemaleEduBanSecondaryPlus && (pc.BiologicalSex == modern.BioSexFemale || pc.GenderIdentity == modern.GenderWoman)
						out.GuardianshipActive = gProf.MaleGuardianshipRequired && (pc.BiologicalSex == modern.BioSexFemale || pc.GenderIdentity == modern.GenderWoman)
						out.NationalRegimeFlags = modern.CountryNationalRegimeFlags(cc.ISO3)
					}
				}
			}
			if pc.ResidenceCityID != 0 {
				if ciEnt := ws.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
					out.CityDefID = ciEnt.DefID
					out.CityName = e.RenderTextRef(lang, ciEnt.NameRef)
					if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](ciEnt, e.Components, modern.CompCity); okCi {
						out.AdminRegion = ci.AdminRegion
						out.SettlementTier = ci.SettlementTier
						out.PM25AnnualUgM3 = ci.PM25AnnualUgM3
						out.PowerOutageMonthlyAvg = ci.PowerOutageMonthlyAvg
						out.WASHSafeWaterPct = ci.WASHSafeWaterPct
						out.WildfireHazardPct = int(math.Round(ci.WildfireAnnualProb * 100))
					}
				}
			}
		}
		if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 && car.CareerDefID != "" {
			if cDef, okDef := e.Bundle.Careers[car.CareerDefID]; okDef {
				out.CareerTitle = e.RenderTextRef(lang, kernel.NewTextRef(cDef.NameKey, nil))
			} else {
				out.CareerTitle = car.CareerDefID
			}
		}
		if cv := e.QueryCivicOffice(lang); cv.InOffice && cv.TitleText != "" {
			if out.CareerTitle != "" {
				out.CareerTitle = out.CareerTitle + " · " + cv.TitleText
			} else {
				out.CareerTitle = cv.TitleText
			}
		}
		cf := e.QueryCashflow(lang)
		out.MonthlyIncome = e.WireMoney(cf.TotalGrossInflow, cf.Currency)
		out.MonthlyExpenses = e.WireMoney(cf.TotalOutflow, cf.Currency)
	}
	if sc := e.QueryActiveScenario(lang); sc.Active {
		out.ScenarioID = sc.ScenarioID
		out.ScenarioStatus = sc.Status
		out.ScenarioMedal = sc.BestMedal
	}
	effLocalCur := out.Currency
	if effLocalCur == "" {
		effLocalCur = localCur
	}
	out.DisplayCurrencyCode, out.DisplayCurrencySymbol, out.DisplayPerLocalFX, out.DisplayPerReserveFX = e.wireDisplayFXMeta(effLocalCur, resCur)
	return out
}

// WireVitalStatus maps QueryVitalStatus into transport-safe wire.VitalStatusDTO.
func (e *Engine) WireVitalStatus(lang string) wire.VitalStatusDTO {
	if e == nil || e.State == nil {
		return wire.VitalStatusDTO{}
	}
	v := e.QueryVitalStatus(lang)
	ws := e.State
	alive := false
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		alive = actor.Alive
	}
	toContribs := func(drivers []VitalDriverView) []wire.VitalContributorDTO {
		out := make([]wire.VitalContributorDTO, 0, len(drivers))
		for _, d := range drivers {
			dir := "neutral"
			switch d.Severity {
			case "positive":
				dir = "positive"
			case "negative", "warning":
				dir = "negative"
			}
			out = append(out, wire.VitalContributorDTO{
				Label:     wire.LocalizedText{Key: d.DriverKey, Text: d.Label},
				Category:  d.Category,
				Unit:      d.Unit,
				Group:     d.GroupKey,
				Delta:     d.Delta,
				Direction: dir,
			})
		}
		return out
	}
	toMods := func(mods []VitalModRow) []wire.VitalModDTO {
		if len(mods) == 0 {
			return nil
		}
		out := make([]wire.VitalModDTO, 0, len(mods))
		for _, m := range mods {
			out = append(out, wire.VitalModDTO{
				SourceText:  m.SourceText,
				Op:          string(m.Op),
				Value:       m.Value,
				ExpiresText: m.ExpiresText,
			})
		}
		return out
	}
	healthStatus := "healthy"
	if v.HealthEffective < 35 {
		healthStatus = "critical"
	} else if v.HealthEffective < 60 {
		healthStatus = "caution"
	}
	stressStatus := "healthy"
	if v.StressEffective >= 78 {
		stressStatus = "critical"
	} else if v.StressEffective >= 55 {
		stressStatus = "caution"
	}
	bwStatus := "healthy"
	if v.BandwidthCap > 0 && v.BandwidthUsed > v.BandwidthCap {
		bwStatus = "critical"
	} else if v.BandwidthCap > 0 && float64(v.BandwidthUsed) >= float64(v.BandwidthCap)*0.85 {
		bwStatus = "caution"
	}
	conds := make([]string, 0, len(v.Conditions))
	for _, c := range v.Conditions {
		conds = append(conds, c.Label)
	}
	habRows := make([]wire.VitalContributorDTO, 0, len(v.ReliefHabituation))
	for _, h := range v.ReliefHabituation {
		dir := "positive"
		if h.EffectPct < 60 {
			dir = "negative"
		} else if h.EffectPct < 85 {
			dir = "neutral"
		}
		habRows = append(habRows, wire.VitalContributorDTO{
			Label:     wire.LocalizedText{Key: "modern.vital.relief." + h.Channel, Text: h.Label},
			Category:  "habituation",
			Unit:      "pct",
			Group:     "habituation",
			Delta:     h.EffectPct,
			Direction: dir,
		})
	}
	rems := make([]wire.VitalRemediationDTO, 0, len(v.Remediations))
	for _, r := range v.Remediations {
		rems = append(rems, wire.VitalRemediationDTO{
			ActionID:    r.ActionID,
			Label:       r.Label,
			Subtitle:    r.Subtitle,
			CommandType: r.CommandType,
			PayloadJSON: r.PayloadJSON,
			Available:   r.Available,
			Urgent:      r.Urgent,
			Reason:      r.Reason,
		})
	}
	var traumas []wire.VitalTraumaDTO
	for _, tr := range v.ActiveTraumas {
		traumas = append(traumas, wire.VitalTraumaDTO{
			Label:           tr.Label,
			RemainingLoad:   tr.RemainingLoad,
			RemainingMonths: tr.RemainingMonths,
			BWPenalty:       tr.BWPenalty,
		})
	}
	var afterglows []wire.VitalAfterglowDTO
	for _, ag := range v.ActiveAfterglows {
		afterglows = append(afterglows, wire.VitalAfterglowDTO{
			Label:           ag.Label,
			Delta:           ag.Delta,
			RemainingMonths: ag.RemainingMonths,
		})
	}
	var shocks []wire.VitalShockDTO
	for _, sh := range v.RecentShocks {
		shocks = append(shocks, wire.VitalShockDTO{
			Tick:     sh.Tick,
			Date:     sh.Date,
			Category: sh.Category,
			Tone:     sh.Tone,
			Text:     sh.Text,
			Cause:    sh.Cause,
		})
	}
	var copingText wire.LocalizedText
	if v.CopingSummaryText != "" {
		copingText = wire.LocalizedText{Key: "modern.vital.coping_summary", Text: v.CopingSummaryText}
	}
	return wire.VitalStatusDTO{
		Tick:                  ws.Clock.Tick,
		Date:                  ws.Clock.FormatLang(ws.Clock.Tick, lang),
		AgeYears:              v.AgeYears,
		Alive:                 alive,
		LifeStage:             lifeStageKey(v.AgeYears),
		BioAge:                v.EffectiveBioAge,
		BioAgeOffset:          v.BioAgeOffsetYears,
		BioAgeDelta:           v.BioAgeDelta,
		HabitBioAgeYears:      v.HabitBioAgeYears,
		ChronicBioAgeYears:    v.ChronicBioAgeYears,
		PhysiqueWearMult:      v.PhysiqueWearMult,
		HealthRegimeText:      v.HealthRegimeText,
		HasHomeMedicalMonitor: v.HasHomeMedicalMonitor,
		HealthNetMonthly:      v.HealthNetMonthly,
		StressNetMonthly:      v.StressNetMonthly,
		StressEquilibrium:     v.StressEquilibrium,
		WorkLifeAmbient:       v.WorkLifeAmbient,
		NonSuppressibleFloor:  v.NonSuppressibleFloor,
		RecoveryFloor:         v.RecoveryFloor,
		IsRecoveryMode:        v.IsRecoveryMode,
		PassiveAttenPct:       v.PassiveAttenPct,
		MainReliefPerMonth:    v.MainReliefPerMonth,
		StressGainMult:        v.StressGainMult,
		StressRecoverMult:     v.StressRecoverMult,
		CrisisAdaptation:      v.CrisisAdaptation,
		StrainLevel:           v.StrainLevel,
		ChronicBurnout:        v.ChronicBurnout,
		OverloadStressMonthly: v.OverloadStressMonthly,
		EfficiencyMult:        v.EfficiencyMult,
		NextStressThreshold:   v.NextStressThreshold,
		CopingSummary:         copingText,
		CopingTraits:          v.CopingTraitsText,
		ResilienceScore:       v.ResilienceScore,
		FloorDrivers:          toContribs(v.FloorDrivers),
		StressMonthlyDrivers:  toContribs(v.StressMonthlyDrivers),
		BufferSources:         toContribs(v.BufferSources),
		EfficiencyDrivers:     toContribs(v.EfficiencyDrivers),
		BandwidthCapDrivers:   toContribs(v.BandwidthCapDrivers),
		HealthModifiers:       toMods(v.HealthModifiers),
		StressModifiers:       toMods(v.StressModifiers),
		ActiveTraumas:         traumas,
		ActiveAfterglows:      afterglows,
		RecentShocks:          shocks,
		ReliefHabituation:     habRows,
		Remediations:          rems,
		Bars: []wire.VitalBarDTO{
			{
				ID:           "health",
				Label:        wire.LocalizedText{Key: "hud.hp", Text: e.RenderTextRef(lang, kernel.NewTextRef("hud.hp", nil))},
				Value:        v.HealthEffective,
				BaseValue:    v.HealthBase,
				NetMonthly:   v.HealthNetMonthly,
				Max:          100,
				Status:       healthStatus,
				Contributors: toContribs(v.HealthDrivers),
			},
			{
				ID:           "stress",
				Label:        wire.LocalizedText{Key: "hud.stress", Text: e.RenderTextRef(lang, kernel.NewTextRef("hud.stress", nil))},
				Value:        v.StressEffective,
				BaseValue:    v.StressBase,
				NetMonthly:   v.StressNetMonthly,
				TargetValue:  v.StressEquilibrium,
				Max:          100,
				Status:       stressStatus,
				Contributors: toContribs(v.StressMonthlyDrivers),
			},
			{
				ID:           "bandwidth",
				Label:        wire.LocalizedText{Key: "modern.delta.bandwidth", Text: e.RenderTextRef(lang, kernel.NewTextRef("modern.delta.bandwidth", nil))},
				Value:        float64(v.BandwidthUsed),
				BaseValue:    float64(v.BandwidthUsed),
				Max:          float64(max(1, v.BandwidthCap)),
				Status:       bwStatus,
				Contributors: toContribs(v.BWDrivers),
			},
		},
		Conditions: conds,
	}
}

func (e *Engine) wireMarketsFromEquities(equities []EquityRow) []wire.MarketRowDTO {
	out := make([]wire.MarketRowDTO, 0, len(equities))
	for _, eq := range equities {
		defID := ""
		if ent := e.State.Entities.Get(eq.MarketID); ent != nil {
			defID = ent.DefID
		}
		out = append(out, wire.MarketRowDTO{
			EntityID:      wire.NewEntityIDStr(eq.MarketID),
			DefID:         defID,
			Ticker:        eq.Ticker,
			Name:          eq.Name,
			CountryISO3:   eq.CountryISO3,
			SectorID:      eq.SectorID,
			AssetClass:    eq.AssetClass,
			Currency:      eq.Currency,
			Price:         e.WireMoney(eq.Price, eq.Currency),
			Change1MPct:   eq.DeltaPct,
			DividendYield: eq.DividendYieldPct,
			Volatility:    eq.Volatility,
			HeldShares:    eq.OwnedMillis / 1000,
		})
	}
	return out
}

// WireMarkets maps active tradable markets into wire.MarketRowDTO slices without computing bonds/CDs/offers.
func (e *Engine) WireMarkets(lang string, offset, limit int) []wire.MarketRowDTO {
	if e == nil || e.State == nil {
		return nil
	}
	return e.wireMarketsFromEquities(e.queryMarketEquities(lang, offset, limit))
}

func (e *Engine) wirePortfolioFromEquities(lang string, equities []EquityRow) wire.PortfolioDTO {
	ws := e.State
	resCur := ws.ReserveCurrency()
	localCur := e.actorLocalCurrency()
	var totalEqReserve kernel.Amount
	holdings := make([]wire.HoldingRowDTO, 0)
	for _, eq := range equities {
		if eq.OwnedMillis <= 0 {
			continue
		}
		valLocal, _ := kernel.MulDiv(eq.Price, eq.OwnedMillis, 1000)
		valRes, _ := ws.Ledger.ConvertToReserve(eq.Currency, valLocal)
		totalEqReserve += valRes
		var avgCost kernel.Amount
		if eq.OwnedMillis > 0 {
			avgCost = kernel.Amount(math.Round(float64(eq.CostBasisLocal) * 1000.0 / float64(eq.OwnedMillis)))
		}
		pnl := eq.UnrealizedPnLLocal
		holdings = append(holdings, wire.HoldingRowDTO{
			MarketID:      wire.NewEntityIDStr(eq.MarketID),
			Ticker:        eq.Ticker,
			Name:          eq.Name,
			Shares:        eq.OwnedMillis / 1000,
			AvgCost:       e.WireMoney(avgCost, eq.Currency),
			MarketValue:   e.WireMoney(valLocal, eq.Currency),
			UnrealizedPnL: e.WireMoney(pnl, eq.Currency),
			ReturnPct:     eq.UnrealizedPnLPct,
		})
	}
	var totalCashRes, totalDebtRes, nw kernel.Amount
	var trajectory []wire.TrajectoryPt
	if ws.ActiveActorID != 0 {
		// QA-18: Single-source-of-truth reserve breakdown guarantees Sidebar Cash == Asset Donut Cash
		// and Total Assets - Total Debt == Net Worth on every tick and currency.
		bd := modern.EstimateNetWorthBreakdownUSD(ws, e.Components, ws.ActiveActorID)
		totalCashRes = bd.CashUSD
		totalEqReserve = bd.EquitiesUSD
		totalDebtRes = bd.TotalDebtUSD
		nw = bd.NetWorthUSD
		if actorEnt := ws.Entities.Get(ws.ActiveActorID); actorEnt != nil {
			if pc, okP, _ := kernel.BorrowComponent[modern.PersonComponent](actorEnt, e.Components, modern.CompPerson); okP && len(pc.JournalHistory) > 0 {
				trajectory = make([]wire.TrajectoryPt, 0, len(pc.JournalHistory))
				for _, pt := range pc.JournalHistory {
					nwPt := pt.EffectiveNetWorthUSD()
					nwDTO := e.wireMoneyPreferLocal(nwPt, resCur, localCur)
					dispStr := nwDTO.Formatted
					if nwDTO.Display != nil && nwDTO.Display.Formatted != "" {
						dispStr = nwDTO.Display.Formatted
					}
					trajectory = append(trajectory, wire.TrajectoryPt{
						Tick:    pt.Tick,
						Label:   ws.Clock.FormatLang(pt.Tick, lang),
						Value:   float64(nwPt) / 100.0,
						Display: dispStr,
						Health:  pt.Health,
						Stress:  pt.Stress,
						CashUSD: float64(pt.CashUSD) / 100.0,
						DebtUSD: float64(pt.DebtUSD) / 100.0,
					})
				}
			}
		}
	}
	return wire.PortfolioDTO{
		TotalEquityValue: e.wireMoneyPreferLocal(totalEqReserve, resCur, localCur),
		TotalCashReserve: e.wireMoneyPreferLocal(totalCashRes, resCur, localCur),
		TotalDebtReserve: e.wireMoneyPreferLocal(totalDebtRes, resCur, localCur),
		NetWorthReserve:  e.wireMoneyPreferLocal(nw, resCur, localCur),
		Holdings:         holdings,
		WealthTrajectory: trajectory,
	}
}

// WirePortfolio maps the active actor's holdings, cash, debt, and net worth into wire.PortfolioDTO.
func (e *Engine) WirePortfolio(lang string) wire.PortfolioDTO {
	if e == nil || e.State == nil {
		return wire.PortfolioDTO{}
	}
	return e.wirePortfolioFromEquities(lang, e.queryMarketEquities(lang, 0, 0))
}

// WireWorldCountries maps all 186 world countries (active SimLOD countries first, then catalog countries) into wire.WorldCountryRowDTO slices.
func (e *Engine) WireWorldCountries(lang string) []wire.WorldCountryRowDTO {
	if e == nil || e.State == nil {
		return nil
	}
	ws := e.State
	wv := e.QueryWorld(lang)

	var hasActorPC bool
	var homeISO3 string
	var passports []string
	activeVisasByISO := make(map[string][]string)
	if ws.ActiveActorID != 0 {
		if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
				hasActorPC = true
				citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
				passports = modern.EffectiveCitizenships(pc, citISO)
				homeISO3 = resolveCountryISO3(ws, e.Components, pc.ResidenceCountryID)
				for _, v := range pc.ActiveVisas {
					if v.ExpiresAtTick == 0 || v.ExpiresAtTick > ws.Clock.Tick {
						iso := strings.ToUpper(strings.TrimSpace(v.CountryISO3))
						lbl := e.RenderTextRef(lang, kernel.NewTextRef("modern.visa."+v.Kind, nil))
						activeVisasByISO[iso] = append(activeVisasByISO[iso], lbl)
					}
				}
			}
		}
	}

	gdpByISO := make(map[string]float64, 190)
	if e.Bundle != nil && e.Bundle.WorldEarth != nil {
		for _, wc := range e.Bundle.WorldEarth.Countries {
			gdpByISO[strings.ToUpper(wc.ISO3)] = wc.GDPPerCapitaUSD
		}
	}
	for _, c := range wv.Countries {
		if cEnt := ws.Entities.Get(c.CountryID); cEnt != nil {
			if cc, ok, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok && cc.GDPPerCapitaUSD > 0 {
				gdpByISO[strings.ToUpper(c.ISO3)] = cc.GDPPerCapitaUSD
			}
		}
	}

	visaStatusByISO := make(map[string]string, 190)
	visaFreeCount := 0
	if hasActorPC {
		visaFreeLbl := e.RenderTextRef(lang, kernel.NewTextRef("modern.visa_status.visa_free", nil))
		vm := e.QueryVisaMatrix(lang, VisaMatrixFilter{})
		for _, r := range vm.Rows {
			iso := strings.ToUpper(r.ISO3)
			switch r.VisaStatus {
			case modern.VisaStatusHome, modern.VisaStatusDomestic, modern.VisaStatusFreeMove:
				visaStatusByISO[iso] = r.VisaStatusText
				visaFreeCount++
			case modern.VisaStatusActiveVisa, modern.VisaStatusSanctioned:
				visaStatusByISO[iso] = r.VisaStatusText
			default:
				needsTouristVisa, _, blocked := modern.RequiresTouristVisa(passports, iso, gdpByISO[iso])
				if !needsTouristVisa && !blocked {
					visaStatusByISO[iso] = visaFreeLbl
					visaFreeCount++
				} else {
					visaStatusByISO[iso] = r.VisaStatusText
				}
			}
		}
	}

	citiesPerCountry := make(map[string]int, 190)
	citiesByISO := make(map[string][]wire.WorldCitySummaryDTO, 190)
	seenCityDef := make(map[string]bool, 1200)
	for _, ci := range wv.Cities {
		citiesPerCountry[ci.CountryISO3]++
		defID := ""
		if cEnt := ws.Entities.Get(ci.CityID); cEnt != nil {
			defID = cEnt.DefID
		}
		if defID != "" {
			seenCityDef[defID] = true
		}
		moveMo := 2
		if ci.CountryISO3 == homeISO3 {
			moveMo = 1
		}
		citiesByISO[ci.CountryISO3] = append(citiesByISO[ci.CountryISO3], wire.WorldCitySummaryDTO{
			EntityID:       wire.NewEntityIDStr(ci.CityID),
			DefID:          defID,
			Name:           ci.Name,
			COLIndex:       math.Round(ci.RentIndex * 100),
			MedianWageText: e.FormatDisplayMoney(ci.MedianWage, ci.Currency),
			MoveMonths:     moveMo,
		})
	}
	if e.Bundle != nil && e.Bundle.WorldEarth != nil {
		for _, ci := range e.Bundle.WorldEarth.Cities {
			if seenCityDef[ci.ID] {
				continue
			}
			citiesPerCountry[ci.CountryISO3]++
			if len(citiesByISO[ci.CountryISO3]) >= 8 {
				continue
			}
			cName := ci.NameEN
			if strings.EqualFold(lang, "ru") && ci.NameRU != "" {
				cName = ci.NameRU
			}
			if cName == "" {
				cName = ci.ID
			}
			moveMo := 2
			if ci.CountryISO3 == homeISO3 {
				moveMo = 1
			}
			citiesByISO[ci.CountryISO3] = append(citiesByISO[ci.CountryISO3], wire.WorldCitySummaryDTO{
				DefID:      ci.ID,
				Name:       cName,
				COLIndex:   math.Round(ci.RentIndex * 100),
				MoveMonths: moveMo,
			})
		}
	}

	computeCOL := func(gdp float64) float64 {
		if gdp <= 0 {
			return 55
		}
		return math.Round(clampFloat(math.Pow(gdp/65000.0, 0.42)*100.0, 25, 165))
	}
	computeHealth := func(le, illMult float64) int {
		if le <= 0 {
			le = 73
		}
		sc := (le-50.0)*2.6 - (illMult-1.0)*18.0
		return int(math.Round(clampFloat(sc, 15, 98)))
	}
	computeSafety := func(stab, rol, homRate float64) int {
		if stab <= 0 {
			stab = 55
		}
		if rol <= 0 {
			rol = 50
		}
		sc := stab*0.45 + rol*0.55 - homRate*1.4
		return int(math.Round(clampFloat(sc, 10, 98)))
	}

	capHint := len(wv.Countries)
	if e.Bundle != nil && e.Bundle.WorldEarth != nil && len(e.Bundle.WorldEarth.Countries) > capHint {
		capHint = len(e.Bundle.WorldEarth.Countries)
	}
	out := make([]wire.WorldCountryRowDTO, 0, capHint)
	seen := make(map[string]bool, capHint)
	for _, c := range wv.Countries {
		region := ""
		stability := 55.0
		gdpPC := 0.0
		le := 75.0
		illMult := 1.0
		rol := 55.0
		hom := 2.0
		if cEnt := ws.Entities.Get(c.CountryID); cEnt != nil {
			stability = cEnt.BaseStats["modern:stat:stability"]
			if cc, ok, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok {
				region = cc.Region
				gdpPC = cc.GDPPerCapitaUSD
				le = cc.LifeExpectancy
				illMult = cc.IllnessRiskMult
				rol = cc.RuleOfLaw
				hom = cc.HomicideRatePer100K
			}
		}
		seen[c.ISO3] = true
		out = append(out, wire.WorldCountryRowDTO{
			EntityID:        wire.NewEntityIDStr(c.CountryID),
			ISO3:            c.ISO3,
			Name:            c.Name,
			CountryName:     c.Name,
			Region:          region,
			Currency:        c.Currency,
			Active:          true,
			GDPGrowth:       c.GDPGrowth,
			GDPPerCapitaUSD: math.Round(gdpPC),
			COLIndex:        computeCOL(gdpPC),
			EffectiveTaxPct: math.Round(c.IncomeTaxRate*1000) / 10,
			HealthcareScore: computeHealth(le, illMult),
			SafetyScore:     computeSafety(stability, rol, hom),
			Inflation:       c.Inflation,
			PolicyRate:      c.PolicyRate,
			Unemployment:    c.Unemployment,
			Stability:       stability,
			IncomeTax:       c.IncomeTaxRate,
			CitiesCount:     citiesPerCountry[c.ISO3],
			VisaStatus:      visaStatusByISO[c.ISO3],
			VisaFreeCount:   visaFreeCount,
			ActiveVisas:     activeVisasByISO[c.ISO3],
			Passports:       passports,
			Cities:          citiesByISO[c.ISO3],
		})
	}
	if e.Bundle != nil && e.Bundle.WorldEarth != nil {
		catalogRows := make([]wire.WorldCountryRowDTO, 0, len(e.Bundle.WorldEarth.Countries))
		for _, wc := range e.Bundle.WorldEarth.Countries {
			if seen[wc.ISO3] {
				continue
			}
			name := wc.NameEN
			if strings.EqualFold(lang, "ru") && wc.NameRU != "" {
				name = wc.NameRU
			}
			if name == "" {
				name = wc.ISO3
			}
			catalogRows = append(catalogRows, wire.WorldCountryRowDTO{
				ISO3:            wc.ISO3,
				Name:            name,
				CountryName:     name,
				Region:          wc.Region,
				Currency:        kernel.ResourceID(strings.ToLower(wc.CurrencyCode)),
				Active:          false,
				GDPGrowth:       wc.InitGDPGrowth,
				GDPPerCapitaUSD: math.Round(wc.GDPPerCapitaUSD),
				COLIndex:        computeCOL(wc.GDPPerCapitaUSD),
				EffectiveTaxPct: math.Round(wc.IncomeTaxRate*1000) / 10,
				HealthcareScore: computeHealth(wc.LifeExpectancy, wc.IllnessRiskMult),
				SafetyScore:     computeSafety(wc.InitStability, wc.RuleOfLaw, wc.HomicideRatePer100K),
				Inflation:       wc.InitInflation,
				PolicyRate:      wc.InitPolicyRate,
				Unemployment:    wc.InitUnemployment,
				Stability:       wc.InitStability,
				IncomeTax:       wc.IncomeTaxRate,
				CitiesCount:     citiesPerCountry[wc.ISO3],
				VisaStatus:      visaStatusByISO[wc.ISO3],
				VisaFreeCount:   visaFreeCount,
				ActiveVisas:     activeVisasByISO[wc.ISO3],
				Passports:       passports,
				Cities:          citiesByISO[wc.ISO3],
			})
		}
		slices.SortFunc(catalogRows, func(a, b wire.WorldCountryRowDTO) int {
			return strings.Compare(a.ISO3, b.ISO3)
		})
		out = append(out, catalogRows...)
	}
	return out
}

// WireSocialContacts maps active actor family, partner, friends, and peers into wire.SocialContactDTO slices.
func (e *Engine) WireSocialContacts(lang string) []wire.SocialContactDTO {
	if e == nil || e.State == nil {
		return nil
	}
	sv := e.QuerySocial(lang)
	appendRows := func(dst []wire.SocialContactDTO, rows []SocialContactRow, alive bool) []wire.SocialContactDTO {
		for _, r := range rows {
			factors := make([]wire.CompatFactorDTO, 0, len(r.CompatFactors))
			for _, f := range r.CompatFactors {
				factors = append(factors, wire.CompatFactorDTO{
					Key:       f.Key,
					Label:     f.Label,
					Delta:     f.Delta,
					DeltaText: f.DeltaText,
				})
			}
			actions := make([]wire.ContactActionDTO, 0, len(r.AvailableActions))
			for _, a := range r.AvailableActions {
				actions = append(actions, wire.ContactActionDTO{
					CommandType: a.CommandType,
					Label:       a.Title,
					Detail:      stripTUIBrackets(a.BadgeText),
				})
			}
			dst = append(dst, wire.SocialContactDTO{
				EntityID:              wire.NewEntityIDStr(r.PersonID),
				FullName:              r.Name,
				Relation:              r.Relation,
				RelationLabel:         r.RelationText,
				Category:              r.Category,
				CategoryText:          r.CategoryText,
				Stage:                 r.Stage,
				StageText:             r.StageText,
				Origin:                r.Origin,
				OriginText:            r.OriginText,
				Nationality:           r.Nationality,
				Gender:                r.Gender,
				GenderText:            r.GenderText,
				Orientation:           r.Orientation,
				OrientationText:       r.OrientationText,
				AgeYears:              r.AgeYears,
				Alive:                 alive,
				Affinity:              r.Strength,
				Trust:                 r.Strength,
				Romance:               r.Romance,
				Strain:                r.Strain,
				Compatibility:         r.Compatibility,
				CompatUncertainty:     r.CompatUncertainty,
				CompatTier:            r.CompatTier,
				CompatTierText:        r.CompatTierText,
				CompatFactors:         factors,
				IsRomanticEligible:    r.IsRomanticEligible,
				IsSameCity:            r.IsSameCity,
				IsLDR:                 r.IsLDR,
				StatedIntent:          r.StatedIntent,
				StatedIntentText:      r.StatedIntentText,
				MonthsInStage:         r.MonthsInStage,
				MonthsInRomance:       r.MonthsInRomance,
				CanMarryDirect:        r.CanMarryDirect,
				HasPrenup:             r.HasPrenup,
				InCounseling:          r.InCounseling,
				HasActiveDispute:      r.HasActiveDispute,
				DisputeTopic:          r.DisputeTopic,
				DisputeTopicText:      r.DisputeTopicText,
				RelMode:               r.RelMode,
				RelModeText:           r.RelModeText,
				Circle:                r.Circle,
				PinLevel:              r.PinLevel,
				PinLevelText:          r.PinLevelText,
				ReachTier:             r.ReachTierKey,
				ReachTierText:         r.ReachTierText,
				Influence:             r.Influence,
				FavorBalance:          r.FavorBalance,
				RivalryScore:          r.RivalryScore,
				Occupation:            r.OccupationText,
				SchoolStatus:          r.SchoolStatusText,
				Traits:                r.Traits,
				TraitsText:            r.TraitsText,
				FinancesText:          r.FinancesText,
				HeritageInline:        r.HeritageInline,
				BeliefSummary:         r.BeliefSummary,
				HostLawChip:           r.HostLawChip,
				CoParentName:          r.CoParentName,
				CityName:              r.CityName,
				DeathCause:            r.DeathCauseText,
				DeathYear:             r.DeathYear,
				IsHeirTarget:          r.Relation == "child" && alive,
				TypologyFogTier:       r.TypologyFogTier,
				TypologyBadge:         r.TypologyBadge,
				TypologyColorHex:      r.TypologyColorHex,
				TypologyArchetype:     r.TypologyArchetype,
				TypologyArchetypeName: r.TypologyArchetypeName,
				TypologyAxes:          r.TypologyAxes,
				AvailableActions:      actions,
			})
		}
		return dst
	}
	var out []wire.SocialContactDTO
	out = appendRows(out, sv.Contacts, true)
	out = appendRows(out, sv.Peers, true)
	out = appendRows(out, sv.Memorial, false)
	return out
}

// WireLedgerBalances returns all active actor currency balances with live FX rates (including SimLOD currencies).
func (e *Engine) WireLedgerBalances() []wire.LedgerRowDTO {
	if e == nil || e.State == nil || e.Bundle == nil {
		return nil
	}
	ws := e.State
	seen := make(map[kernel.ResourceID]bool, 8)
	ccys := make([]kernel.ResourceID, 0, 8)
	addCcy := func(c kernel.ResourceID) {
		if c == "" || seen[c] {
			return
		}
		seen[c] = true
		ccys = append(ccys, c)
	}
	for _, r := range e.Bundle.ResourceList() {
		bal := ws.Ledger.Balance(ws.ActiveActorID, r.ID)
		if bal != 0 || r.ID == ws.ReserveCurrency() {
			addCcy(r.ID)
		}
	}
	if acc := ws.Ledger.Accounts[ws.ActiveActorID]; len(acc) > 0 {
		extra := make([]kernel.ResourceID, 0, len(acc))
		for ccy, bal := range acc {
			if bal != 0 && !seen[ccy] {
				extra = append(extra, ccy)
			}
		}
		slices.Sort(extra)
		for _, ccy := range extra {
			addCcy(ccy)
		}
	}
	out := make([]wire.LedgerRowDTO, 0, len(ccys))
	for _, ccy := range ccys {
		bal := ws.Ledger.Balance(ws.ActiveActorID, ccy)
		fx, _ := e.LiveFXRatePerUSD(ccy)
		out = append(out, wire.LedgerRowDTO{
			Resource: ccy,
			Balance:  e.WireMoney(bal, ccy),
			FXRate:   fx,
		})
	}
	return out
}

// WireScenarios maps pack scenarios and active progress into wire.ScenarioRowDTO slices.
func (e *Engine) WireScenarios(lang string) []wire.ScenarioRowDTO {
	if e == nil {
		return nil
	}
	list := e.QueryScenarios(lang)
	active := e.QueryActiveScenario(lang)
	out := make([]wire.ScenarioRowDTO, 0, len(list))
	for _, s := range list {
		row := wire.ScenarioRowDTO{
			ID:         s.ID,
			Title:      s.Title,
			Summary:    s.Summary,
			Difficulty: s.Difficulty,
			Category:   s.Category,
		}
		if active.Active && active.ScenarioID == s.ID {
			row.Active = true
			row.Status = active.Status
			row.Medal = active.BestMedal
		}
		out = append(out, row)
	}
	return out
}

// WireInterrupts maps all pending interrupts into transport-safe wire.InterruptDTO slices.
func (e *Engine) WireInterrupts(lang string) []wire.InterruptDTO {
	if e == nil || e.State == nil {
		return nil
	}
	resCur := e.State.ReserveCurrency()
	var apPC modern.PersonComponent
	var apEnabled bool
	if act := e.State.Entities.Get(e.State.ActiveActorID); act != nil {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](act, e.Components, modern.CompPerson); okPC && pc.Autopilot.Enabled {
			apPC = pc
			apEnabled = true
		}
	}
	out := make([]wire.InterruptDTO, 0, len(e.State.PendingInterrupts))
	for _, intr := range e.State.PendingInterrupts {
		kind := "storylet"
		if intr.StoryletID == "" {
			kind = "notice"
		}
		dto := wire.InterruptDTO{
			ID:      intr.ID,
			Kind:    kind,
			Tick:    intr.Tick,
			Title:   wire.LocalizedText{Key: intr.Title.Key, Text: e.RenderTextRef(lang, intr.Title)},
			Body:    wire.LocalizedText{Key: intr.Body.Key, Text: e.RenderTextRef(lang, intr.Body)},
			StoryID: intr.StoryletID,
			ActorID: wire.NewEntityIDStr(intr.TargetID),
		}
		if apEnabled {
			if matched, reasonKey := matchesInterruptMilestone(intr, apPC.Autopilot.Milestones, apPC); matched && reasonKey != "" {
				dto.AutopilotPauseReason = &wire.LocalizedText{
					Key:  reasonKey,
					Text: e.RenderTextRef(lang, kernel.NewTextRef(reasonKey, nil)),
				}
			} else if apPC.Autopilot.PausedReasonKey != "" && (apPC.Autopilot.PausedInterruptID == intr.ID || apPC.Autopilot.PausedTick == e.State.Clock.Tick) {
				dto.AutopilotPauseReason = &wire.LocalizedText{
					Key:  apPC.Autopilot.PausedReasonKey,
					Text: e.RenderTextRef(lang, kernel.NewTextRef(apPC.Autopilot.PausedReasonKey, nil)),
				}
			}
		}
		applyChoiceGate := func(storyletID string, cDTO *wire.InterruptChoiceDTO) {
			if storyletID == "" || cDTO == nil {
				return
			}
			if e.IsInterruptChoiceBlocked(storyletID, cDTO.ID) {
				cDTO.Disabled = true
				cDTO.DisabledReason = e.lookupLocaleFirst(lang, "ui.intr.disabled.unavailable")
				if cDTO.DisabledReason == "" {
					cDTO.DisabledReason = "Unavailable"
				}
				return
			}
			if !e.CanAffordInterruptChoice(storyletID, cDTO.ID) {
				cDTO.Disabled = true
				cDTO.DisabledReason = e.lookupLocaleFirst(lang, "ui.intr.disabled.no_cash")
				if cDTO.DisabledReason == "" {
					cDTO.DisabledReason = "Not enough cash"
				}
			}
		}
		if len(intr.Choices) > 0 {
			for _, ch := range intr.Choices {
				cDTO := wire.InterruptChoiceDTO{
					ID:    ch.ID,
					Label: wire.LocalizedText{Key: ch.Label.Key, Text: StripEventChoiceStatSpoilers(e.RenderTextRef(lang, ch.Label))},
				}
				if intr.StoryletID != "" && e.Bundle != nil {
					if st, ok := e.Bundle.Storylets[intr.StoryletID]; ok {
						for _, sc := range st.Choices {
							if sc.ID == ch.ID && sc.CostUSD > 0 {
								m := e.wireMoneyPreferLocal(sc.CostUSD, resCur, e.actorLocalCurrency())
								cDTO.Cost = &m
								break
							}
						}
					}
				}
				applyChoiceGate(intr.StoryletID, &cDTO)
				dto.Choices = append(dto.Choices, cDTO)
			}
		} else if intr.StoryletID != "" && e.Bundle != nil {
			if st, ok := e.Bundle.Storylets[intr.StoryletID]; ok {
				for _, ch := range st.Choices {
					cDTO := wire.InterruptChoiceDTO{
						ID:    ch.ID,
						Label: wire.LocalizedText{Key: ch.LabelKey, Text: StripEventChoiceStatSpoilers(e.RenderTextRef(lang, kernel.NewTextRef(ch.LabelKey, nil)))},
					}
					if ch.CostUSD > 0 {
						m := e.wireMoneyPreferLocal(ch.CostUSD, resCur, e.actorLocalCurrency())
						cDTO.Cost = &m
					}
					applyChoiceGate(intr.StoryletID, &cDTO)
					dto.Choices = append(dto.Choices, cDTO)
				}
			}
		}
		dto.DismissOk = len(dto.Choices) == 0
		out = append(out, dto)
	}
	return out
}

// WireOpportunities maps active opportunities into transport-safe wire.OpportunityDTO slices.
func (e *Engine) WireOpportunities(lang string) []wire.OpportunityDTO {
	if e == nil || e.State == nil {
		return nil
	}
	out := make([]wire.OpportunityDTO, 0, len(e.State.Opportunities))
	for _, opp := range e.State.Opportunities {
		var summary wire.LocalizedText
		if opp.Detail.Key != "" {
			summary = wire.LocalizedText{Key: opp.Detail.Key, Text: e.RenderTextRef(lang, opp.Detail)}
		}
		out = append(out, wire.OpportunityDTO{
			ID:          opp.ID,
			Kind:        opp.Kind,
			Title:       wire.LocalizedText{Key: opp.Title.Key, Text: e.RenderTextRef(lang, opp.Title)},
			Summary:     summary,
			Pinned:      opp.Pinned,
			ExpiresTick: opp.ExpiresAt,
		})
	}
	return out
}

// WireChronicleEntries localizes kernel ChronicleEntry rows into wire.ChronicleEntryWireDTO slices.
func (e *Engine) WireChronicleEntries(lang string, entries []kernel.ChronicleEntry) []wire.ChronicleEntryWireDTO {
	if e == nil || e.State == nil {
		return nil
	}
	newsCtx := e.buildActorNewsContext()
	out := make([]wire.ChronicleEntryWireDTO, 0, len(entries))
	for _, c := range entries {
		cls := e.ClassifyChronicleEntryForActor(c, newsCtx)
		row := wire.ChronicleEntryWireDTO{
			Seq:        c.Seq,
			Tick:       c.Tick,
			Date:       e.State.Clock.FormatLang(c.Tick, lang),
			Category:   c.Category,
			Key:        c.Text.Key,
			Text:       e.RenderTextRef(lang, c.Text),
			Scope:      cls.Scope,
			Sentiment:  cls.Sentiment,
			Importance: cls.Importance,
			Domain:     cls.Domain,
			WorldNews:  cls.WorldNews,
		}
		if c.ActorID != 0 {
			row.ActorID = wire.NewEntityIDStr(c.ActorID)
		}
		if cls.CountryID != 0 {
			row.CountryID = wire.NewEntityIDStr(cls.CountryID)
		}
		if c.Cause != nil {
			row.Cause = e.RenderTextRef(lang, *c.Cause)
		}
		out = append(out, row)
	}
	return out
}

// WorkstationBundleOptions tunes optional lazy sections in WireWorkstationBundleWithOptions.
type WorkstationBundleOptions struct {
	IncludeCountries bool
	MarketsLimit     int
	ContentFilter    string
	SeenPanels       []string
}

// WireWorkstationBundle composes the full multi-pane desktop snapshot in a single call.
func (e *Engine) WireWorkstationBundle(lang, timelineID string, timelines []wire.TimelineMetaDTO) wire.WorkstationBundle {
	return e.WireWorkstationBundleWithOptions(lang, timelineID, timelines, WorkstationBundleOptions{
		IncludeCountries: true,
		MarketsLimit:     60,
	})
}

// WireWorkstationBundleWithOptions composes the multi-pane desktop snapshot while computing
// market equities once and optionally skipping heavy off-tab sections (e.g. Countries).
func (e *Engine) WireWorkstationBundleWithOptions(lang, timelineID string, timelines []wire.TimelineMetaDTO, opts WorkstationBundleOptions) wire.WorkstationBundle {
	if e == nil || e.State == nil {
		return wire.WorkstationBundle{Timelines: timelines}
	}
	personal := make([]kernel.ChronicleEntry, 0, 40)
	for _, c := range e.State.Chronicle {
		if kernel.IsWorldNewsEntry(c) {
			continue
		}
		if e.State.ActiveActorID != 0 && c.ActorID != 0 && c.ActorID != e.State.ActiveActorID {
			continue
		}
		personal = append(personal, c)
	}
	recent := personal
	if len(recent) > 40 {
		recent = recent[len(recent)-40:]
	}
	allEquities := e.queryMarketEquities(lang, 0, 0)
	mktSlice := allEquities
	if opts.MarketsLimit > 0 && len(mktSlice) > opts.MarketsLimit {
		mktSlice = mktSlice[:opts.MarketsLimit]
	}
	var countries []wire.WorldCountryRowDTO
	if opts.IncludeCountries {
		countries = e.WireWorldCountries(lang)
	}
	vis := e.QueryUIVisibilityWithSeen(opts.ContentFilter, opts.SeenPanels)
	locTimelines := e.localizeTimelineMetas(lang, timelines)
	return wire.WorkstationBundle{
		Overview:        e.WireOverview(lang, timelineID),
		VitalStatus:     e.WireVitalStatus(lang),
		Portfolio:       e.wirePortfolioFromEquities(lang, allEquities),
		Chronicle:       e.WireChronicleEntries(lang, recent),
		Interrupts:      e.WireInterrupts(lang),
		Opportunities:   e.WireOpportunities(lang),
		Markets:         e.wireMarketsFromEquities(mktSlice),
		Countries:       countries,
		Contacts:        e.WireSocialContacts(lang),
		Balances:        e.WireLedgerBalances(),
		Timelines:       locTimelines,
		Scenarios:       e.WireScenarios(lang),
		UIVisibility:    &vis,
		ActiveProcesses: e.QueryActiveProcesses(lang),
		PlannedActions:  e.QueryPlannedActions(lang),
	}
}

// LocalizeTimelineName returns a language-consistent display label for a timeline,
// re-rendering scenario timeline labels from pack definitions on live EN<->RU switches (SA-31).
func (e *Engine) LocalizeTimelineName(lang, name, scenarioID string) string {
	scID := strings.TrimSpace(scenarioID)
	if scID != "" && e != nil && e.Bundle != nil {
		if scDef, ok := e.Bundle.Scenarios[scID]; ok {
			trimmed := strings.TrimSpace(name)
			pfxEN := e.RenderTextRef("en", kernel.NewTextRef("ui.timeline.scenario_prefix", nil)) + ":"
			pfxRU := e.RenderTextRef("ru", kernel.NewTextRef("ui.timeline.scenario_prefix", nil)) + ":"
			if trimmed == "" || strings.HasPrefix(trimmed, pfxEN) || strings.HasPrefix(trimmed, pfxRU) {
				title := e.RenderTextRef(lang, kernel.NewTextRef(scDef.TitleKey, nil))
				pfx := e.RenderTextRef(lang, kernel.NewTextRef("ui.timeline.scenario_prefix", nil))
				return pfx + ": " + title
			}
		}
	}
	return name
}

func (e *Engine) localizeTimelineMetas(lang string, timelines []wire.TimelineMetaDTO) []wire.TimelineMetaDTO {
	if len(timelines) == 0 {
		return timelines
	}
	out := make([]wire.TimelineMetaDTO, len(timelines))
	copy(out, timelines)
	for i := range out {
		out[i].Name = e.LocalizeTimelineName(lang, out[i].Name, out[i].ScenarioID)
	}
	return out
}

// WireExportBiography handles export.biography for Markdown or structured JSON LifeBookDTO.
func (e *Engine) WireExportBiography(req wire.ExportBiographyRequestDTO) (wire.ExportBiographyResultDTO, error) {
	if e == nil || e.State == nil {
		return wire.ExportBiographyResultDTO{}, fmt.Errorf("sim: engine not initialized")
	}
	lang := strings.TrimSpace(req.Lang)
	if lang == "" {
		lang = "en"
	}
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = "markdown"
	}
	voice := strings.TrimSpace(req.Voice)
	scope := strings.TrimSpace(req.Scope)
	if format == "json" {
		book := e.QueryLifeBookWithOptions(lang, voice, scope)
		return wire.ExportBiographyResultDTO{
			Format: "json",
			Lang:   lang,
			Book:   &book,
		}, nil
	}
	raw, _, err := e.ExportBiographyWithOptions(lang, format, voice, scope)
	if err != nil {
		return wire.ExportBiographyResultDTO{}, err
	}
	return wire.ExportBiographyResultDTO{
		Format:   format,
		Lang:     lang,
		Markdown: string(raw),
	}, nil
}

// TimelineMetaToWire converts storage.TimelineMeta into a transport-safe wire.TimelineMetaDTO.
func TimelineMetaToWire(m storage.TimelineMeta) wire.TimelineMetaDTO {
	return wire.TimelineMetaDTO{
		ID:               m.ID,
		Name:             m.Name,
		ParentID:         m.ParentID,
		ForkTick:         m.ForkTick,
		ForkSeq:          m.ForkSeq,
		Seed:             strconv.FormatUint(m.Seed, 10),
		PackSimHash:      m.PackSimHash,
		Packs:            slices.Clone(m.Packs),
		HeadTick:         m.HeadTick,
		HeadSeq:          m.HeadSeq,
		CreatedAt:        m.CreatedAt,
		IsIronman:        m.IsIronman,
		ScenarioID:       m.ScenarioID,
		QuickStartPreset: m.QuickStartPreset,
		WorldEpochYear:   m.WorldEpochYear,
	}
}

// ParseLaunchOptionsDTO converts a wire.LaunchOptionsDTO into Engine LaunchOptions with safe BigInt parsing.
func ParseLaunchOptionsDTO(dto wire.LaunchOptionsDTO) (LaunchOptions, error) {
	opts := DefaultLaunchOptions()
	if strings.TrimSpace(dto.Mode) != "" {
		opts.Mode = strings.TrimSpace(dto.Mode)
	}
	if strings.TrimSpace(dto.BirthRegion) != "" {
		opts.BirthRegion = strings.TrimSpace(dto.BirthRegion)
	}
	if dto.StartingAge > 0 {
		opts.StartingAge = dto.StartingAge
	}
	opts.CountryISO3 = strings.TrimSpace(dto.CountryISO3)
	opts.CityDefID = strings.TrimSpace(dto.CityDefID)
	if strings.TrimSpace(dto.StartingCashMinor) != "" {
		v, err := strconv.ParseInt(strings.TrimSpace(dto.StartingCashMinor), 10, 64)
		if err != nil {
			return LaunchOptions{}, fmt.Errorf("invalid starting_cash_minor %q: %w", dto.StartingCashMinor, err)
		}
		opts.StartingCashUSD = kernel.Amount(v)
	}
	opts.StartingEducation = dto.StartingEducation
	opts.FamilyWealthClass = strings.TrimSpace(dto.FamilyWealthClass)
	opts.BiologicalSex = strings.TrimSpace(dto.BiologicalSex)
	opts.GenderIdentity = strings.TrimSpace(dto.GenderIdentity)
	opts.RomanticOrientation = strings.TrimSpace(dto.RomanticOrientation)
	opts.EthnicityOverride = strings.TrimSpace(dto.EthnicityOverride)
	opts.SecondaryEthnicityOverride = strings.TrimSpace(dto.SecondaryEthnicityOverride)
	opts.ReligionOverride = strings.TrimSpace(dto.ReligionOverride)
	opts.ReligiosityOverride = strings.TrimSpace(dto.ReligiosityOverride)
	opts.StorytellerPreset = strings.TrimSpace(dto.StorytellerPreset)
	opts.QuickStartPreset = strings.TrimSpace(dto.QuickStartPreset)
	opts.BirthEra = strings.TrimSpace(dto.BirthEra)
	opts.ScenarioID = strings.TrimSpace(dto.ScenarioID)
	opts.Ironman = dto.Ironman
	opts.CustomGivenEN = clampStudioText(dto.CustomGivenEN, 48)
	opts.CustomGivenRU = clampStudioText(dto.CustomGivenRU, 48)
	opts.CustomPatronymicEN = clampStudioText(dto.CustomPatronymicEN, 48)
	opts.CustomPatronymicRU = clampStudioText(dto.CustomPatronymicRU, 48)
	opts.CustomSurname1EN = clampStudioText(dto.CustomSurname1EN, 48)
	opts.CustomSurname1RU = clampStudioText(dto.CustomSurname1RU, 48)
	opts.CustomSurname2EN = clampStudioText(dto.CustomSurname2EN, 48)
	opts.CustomSurname2RU = clampStudioText(dto.CustomSurname2RU, 48)
	if dto.BirthMonth >= 1 && dto.BirthMonth <= 12 {
		opts.BirthMonth = dto.BirthMonth
	}
	opts.FamilyStructure = strings.TrimSpace(dto.FamilyStructure)
	opts.MultipleBirthMode = strings.TrimSpace(dto.MultipleBirthMode)
	opts.SocialStratumOverride = strings.TrimSpace(dto.SocialStratumOverride)
	opts.TraditionalLivelihoodOverride = strings.TrimSpace(dto.TraditionalLivelihoodOverride)
	opts.BirthRegisteredOverride = strings.TrimSpace(dto.BirthRegisteredOverride)
	opts.BankingTierOverride = strings.TrimSpace(dto.BankingTierOverride)
	opts.DisabilityOverride = strings.TrimSpace(dto.DisabilityOverride)
	opts.StudioMode = strings.TrimSpace(dto.StudioMode)
	opts.InnateIntellect = dto.InnateIntellect
	opts.InnatePhysique = dto.InnatePhysique
	opts.InnateCharisma = dto.InnateCharisma
	opts.InnateWillpower = dto.InnateWillpower
	opts.InnateLuck = dto.InnateLuck
	return opts, nil
}

// MapErrorToWireCode maps internal sim/storage errors to canonical JSON-RPC 2.0 wire error codes.
func MapErrorToWireCode(err error) int {
	if err == nil {
		return 0
	}
	switch {
	case errors.Is(err, ErrPendingInterrupt):
		return wire.CodeInterruptPending
	case errors.Is(err, ErrUnknownCommand):
		return wire.CodeMethodNotFound
	case errors.Is(err, ErrInvalidCommand):
		return wire.CodeInvalidParams
	case errors.Is(err, storage.ErrTimelineNotFound):
		return wire.CodeTimelineNotFound
	case errors.Is(err, storage.ErrPackHashMismatch):
		return wire.CodePackHashMismatch
	case errors.Is(err, storage.ErrIronmanForkForbidden), errors.Is(err, storage.ErrIronmanRewindForbidden):
		return wire.CodeIronmanForbidden
	default:
		var blk *ActionBlockedError
		if errors.As(err, &blk) {
			return wire.CodeSimBlocked
		}
		return wire.CodeSimBlocked
	}
}

// WireQueryGenericView exposes secondary read-only domain views over JSON-RPC as safe JSON summaries.
func (e *Engine) WireQueryGenericView(lang, viewName string, params json.RawMessage) (wire.GenericViewDTO, error) {
	if e == nil || e.State == nil {
		return wire.GenericViewDTO{}, fmt.Errorf("sim: engine not initialized")
	}
	out := wire.GenericViewDTO{
		View: viewName,
		Tick: e.State.Clock.Tick,
		Date: e.State.Clock.FormatLang(e.State.Clock.Tick, lang),
		Meta: map[string]any{},
	}
	switch viewName {
	case "query.cashflow":
		horizon := modern.HorizonMonth
		if len(params) > 0 {
			var hp struct {
				Horizon string `json:"horizon"`
			}
			if json.Unmarshal(params, &hp) == nil && hp.Horizon != "" {
				horizon = modern.NormalizeCashflowHorizon(hp.Horizon)
			}
		}
		cf := e.QueryCashflowForHorizon(lang, horizon)
		out.Meta["currency"] = cf.Currency
		out.Meta["horizon"] = cf.Horizon
		out.Meta["horizon_months"] = cf.HorizonMonths
		out.Meta["is_heir"] = cf.IsHeir
		out.Meta["birth_tick"] = cf.BirthTick
		out.Meta["inherited_tick"] = cf.InheritedTick
		out.Meta["housing_and_living_label"] = cf.HousingAndLivingLabel
		out.Meta["total_income"] = e.WireMoney(cf.TotalGrossInflow, cf.Currency)
		out.Meta["total_passive"] = e.WireMoney(cf.TotalPassiveInflow, cf.Currency)
		out.Meta["total_expenses"] = e.WireMoney(cf.TotalOutflow, cf.Currency)
		out.Meta["total_tax"] = e.WireMoney(cf.TotalTax, cf.Currency)
		out.Meta["total_housing"] = e.WireMoney(cf.TotalHousing, cf.Currency)
		out.Meta["total_living"] = e.WireMoney(cf.TotalLiving, cf.Currency)
		out.Meta["total_debt_service"] = e.WireMoney(cf.TotalDebtService, cf.Currency)
		out.Meta["total_debt"] = e.WireMoney(cf.TotalDebtLocal, cf.Currency)
		out.Meta["total_debt_minor"] = cf.TotalDebtMinor
		out.Meta["has_debt"] = cf.HasDebt
		out.Meta["net_monthly"] = e.WireMoney(cf.NetMonthlySurplus, cf.Currency)
		out.Meta["annual_income"] = e.WireMoney(cf.AnnualGrossInflow, cf.Currency)
		out.Meta["annual_expenses"] = e.WireMoney(cf.AnnualOutflow, cf.Currency)
		out.Meta["annual_net"] = e.WireMoney(cf.AnnualNetSurplus, cf.Currency)
		out.Meta["ytd_inflow"] = e.WireMoney(cf.YTDRealizedInflow, cf.Currency)
		out.Meta["ytd_outflow"] = e.WireMoney(cf.YTDRealizedOutflow, cf.Currency)
		out.Meta["ytd_net"] = e.WireMoney(cf.YTDRealizedInflow-cf.YTDRealizedOutflow, cf.Currency)
		out.Meta["banking_tier"] = cf.BankingTier
		if cf.BankingTier != "" {
			out.Meta["banking_tier_label"] = e.lookupLocaleFirst(lang, "ui.banking_tier."+cf.BankingTier)
		}
		out.Meta["payment_rail_tag"] = cf.PaymentRailTag
		if cf.PaymentRailTag != "" && cf.PaymentRailTag != "standard" {
			out.Meta["payment_rail_label"] = e.lookupLocaleFirst(lang, "ui.payment_rail."+cf.PaymentRailTag)
		}
		out.Meta["price_basis"] = cf.PriceBasis
		out.Meta["hysa_interest_monthly"] = e.WireMoney(cf.HYSAInterestMonthly, cf.Currency)
		out.Meta["active_child_benefit_key"] = cf.ActiveChildBenefitKey
		out.Meta["active_disability_benefit_key"] = cf.ActiveDisabilityBenefitKey
		out.Meta["savings_rate_pct"] = cf.SavingsRatePct
		out.Meta["passive_coverage_pct"] = cf.PassiveCoveragePct
		out.Meta["dti_pct"] = cf.DTIPct
		out.Meta["cash_runway_months"] = cf.CashRunwayMonths
		mapLines := func(lines []CashflowLine) []map[string]any {
			res := make([]map[string]any, 0, len(lines))
			for _, ln := range lines {
				res = append(res, map[string]any{
					"key":      ln.Key,
					"label":    ln.Label,
					"category": ln.Category,
					"amount":   e.WireMoney(ln.AmountLocal, cf.Currency),
				})
			}
			return res
		}
		if len(cf.Horizons) > 0 {
			horizonsWire := make(map[string]any, len(cf.Horizons))
			for _, hk := range []string{modern.HorizonMonth, modern.HorizonYTD, modern.HorizonYear, modern.Horizon5Y, modern.HorizonBirth, modern.HorizonInheritance} {
				hs, okH := cf.Horizons[hk]
				if !okH {
					continue
				}
				horizonsWire[hk] = map[string]any{
					"horizon":            hs.Horizon,
					"months":             hs.Months,
					"total_income":       e.WireMoney(hs.GrossInflow, cf.Currency),
					"total_passive":      e.WireMoney(hs.PassiveInflow, cf.Currency),
					"total_expenses":     e.WireMoney(hs.TotalOutflow, cf.Currency),
					"total_tax":          e.WireMoney(hs.TotalTax, cf.Currency),
					"total_housing":      e.WireMoney(hs.TotalHousing, cf.Currency),
					"total_living":       e.WireMoney(hs.TotalLiving, cf.Currency),
					"total_debt_service": e.WireMoney(hs.TotalDebtService, cf.Currency),
					"net_surplus":        e.WireMoney(hs.NetSurplus, cf.Currency),
					"savings_rate_pct":   hs.SavingsRatePct,
					"active_income":      mapLines(hs.ActiveIncome),
					"passive_income":     mapLines(hs.PassiveIncome),
					"tax_and_statutory":  mapLines(hs.TaxAndStatutory),
					"housing":            mapLines(hs.HousingLines),
					"living":             mapLines(hs.LivingLines),
					"housing_and_living": mapLines(hs.HousingAndLiving),
					"debt_service":       mapLines(hs.DebtService),
				}
			}
			out.Meta["horizons"] = horizonsWire
		}
		appendLines := func(group string, lines []CashflowLine) {
			for _, ln := range lines {
				out.Items = append(out.Items, map[string]any{
					"group":    group,
					"category": ln.Category,
					"key":      ln.Key,
					"label":    ln.Label,
					"amount":   e.WireMoney(ln.AmountLocal, cf.Currency),
				})
			}
		}
		appendLines("active_income", cf.ActiveIncome)
		appendLines("passive_income", cf.PassiveIncome)
		appendLines("tax_and_statutory", cf.TaxAndStatutory)
		appendLines("housing_and_living", cf.HousingAndLiving)
		appendLines("debt_service", cf.DebtService)
		out.Meta["housing_lines"] = mapLines(cf.HousingLines)
		out.Meta["living_lines"] = mapLines(cf.LivingLines)
	case "query.sfc_ledger":
		ws := e.State
		resCcy := ws.ReserveCurrency()
		conservedErr := ws.Ledger.VerifyConservation()
		rows := e.WireLedgerBalances()
		ov := e.WireOverview(lang, "")
		pf := e.WirePortfolio(lang)
		out.Meta["conserved"] = conservedErr == nil
		if conservedErr != nil {
			out.Meta["conservation_error"] = conservedErr.Error()
		}
		out.Meta["reserve_currency"] = resCcy
		out.Meta["resource_count"] = len(rows)
		out.Meta["net_worth_reserve"] = ov.NetWorthReserve
		out.Meta["cash_local"] = ov.CashLocal
		out.Meta["total_debt_reserve"] = pf.TotalDebtReserve
		out.Meta["equity_reserve"] = pf.TotalEquityValue
		for _, r := range rows {
			out.Items = append(out.Items, map[string]any{
				"resource": r.Resource,
				"balance":  r.Balance,
				"fx_rate":  r.FXRate,
			})
		}
	case "query.housing":
		h := e.QueryHousingSummary(lang)
		items := e.QueryItems(lang)
		loans := e.QueryLoans(lang)
		reCities := e.QueryRealEstateCities(lang)
		out.Meta["housing_mode"] = h.ModeText
		out.Meta["mode_id"] = h.Mode
		out.Meta["tier"] = h.TierText
		out.Meta["tier_id"] = h.Tier
		out.Meta["current_rent_text"] = h.CurrentRentText
		out.Meta["lease_lock_months"] = h.LeaseLockMonthsLeft
		out.Meta["early_break_fee_text"] = h.EarlyBreakFeeText
		out.Meta["has_living_local_parent"] = h.HasLivingLocalParent
		out.Meta["has_owned_local_home"] = h.HasOwnedLocalHome
		out.Meta["can_family_shelter"] = h.CanFamilyShelter
		out.Meta["can_apply_basic_aid"] = h.CanApplyBasicAid
		out.Meta["overcrowded_slots"] = h.OvercrowdedSlots
		out.Meta["owned_count"] = len(items.OwnedProperties)
		out.Meta["loans_count"] = len(loans)
		commuteMode := modern.CommuteTransit
		commuteZone := modern.ZoneDowntown
		selfBuildActive := false
		canEnterShelter := false
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
				commuteMode = modern.NormalizeCommuteMode(pc.CommuteMode)
				commuteZone = modern.NormalizeCommuteZone(pc.CommuteZone)
				selfBuildActive = pc.SelfBuild != nil && pc.SelfBuild.Stage < modern.SelfBuildStageCount
				canEnterShelter = pc.HousingMode == modern.HousingEmergency
			}
		}
		if !canEnterShelter {
			rawSh, _ := MarshalPayload(EnterShelterPayload{TargetStage: modern.ShelterPublic})
			canEnterShelter = e.previewInternal(lang, kernel.CommandEnvelope{Type: CmdEnterShelter, Payload: rawSh}, true).Valid
		}
		out.Meta["commute_mode"] = commuteMode
		out.Meta["commute_zone"] = commuteZone
		out.Meta["self_build_active"] = selfBuildActive
		out.Meta["can_enter_shelter"] = canEnterShelter
		out.Meta["co_owner_candidates"] = e.wireCoOwnerCandidates(lang)
		rentOpts := make([]map[string]any, 0, len(h.Options))
		for _, ro := range h.Options {
			rentOpts = append(rentOpts, map[string]any{
				"tier":              ro.Tier,
				"label":             ro.TierText,
				"monthly_rent_text": ro.MonthlyRentText,
				"deposit_text":      ro.DepositText,
				"adult_cap":         ro.AdultCap,
				"child_cap":         ro.ChildCap,
				"area_sqm":          ro.AreaSqm,
			})
		}
		out.Meta["rental_options"] = rentOpts
		reCityMaps := make([]map[string]any, 0, len(reCities))
		for _, rc := range reCities {
			reCityMaps = append(reCityMaps, map[string]any{
				"city_id":        wire.NewEntityIDStr(rc.CityID),
				"city_def_id":    rc.CityDefID,
				"city_name":      rc.CityName,
				"country_iso3":   rc.CountryISO3,
				"country_name":   rc.CountryName,
				"is_local":       rc.IsLocal,
				"is_foreign":     rc.IsForeign,
				"stamp_duty_pct": rc.StampDutyPct,
				"max_ltv_pct":    rc.MaxLTVPct,
				"golden_visa_re": rc.GoldenVisaRE,
			})
		}
		out.Meta["re_cities"] = reCityMaps
		for _, prop := range items.OwnedProperties {
			out.Items = append(out.Items, map[string]any{
				"kind":                    "property",
				"entity_id":               wire.NewEntityIDStr(prop.EntityID),
				"name":                    prop.Name,
				"city":                    prop.CityName,
				"tier":                    prop.PropertyTierText,
				"property_tier":           prop.PropertyTier,
				"property_class":          prop.PropertyClass,
				"property_class_label":    propertyClassLabel(lang, prop.PropertyClass),
				"is_income_only":          modern.IsIncomeOnlyPropertyClass(prop.PropertyClass),
				"occupied_by_business_id": entityIDOrEmpty(prop.OccupiedByBusinessID),
				"use_mode":                prop.UseModeText,
				"use_mode_id":             prop.UseMode,
				"managed_by_agency":       prop.ManagedByAgency,
				"rent_ask_mult":           prop.RentAskMult,
				"condition":               math.Round(prop.Condition),
				"renovation_level":        prop.RenovationLevel,
				"value_text":              prop.ValueText,
				"loan_text":               prop.LoanRemainingText,
				"is_primary":              prop.IsPrimary,
				"distressed":              prop.DistressedPurchase,
			})
		}
		for _, ln := range loans {
			out.Items = append(out.Items, map[string]any{
				"kind":             "loan",
				"entity_id":        wire.NewEntityIDStr(ln.LoanID),
				"loan_kind":        ln.LoanKind,
				"label":            ln.LoanKindText,
				"rate_type":        ln.RateTypeText,
				"remaining":        e.WireMoney(ln.RemainingPrincipal, ln.Currency),
				"monthly_payment":  e.WireMoney(ln.MonthlyPaymentLocal, ln.Currency),
				"annual_rate":      ln.AnnualRate,
				"remaining_months": ln.RemainingMonths,
				"can_refinance":    ln.CanRefinance,
			})
		}
	case "query.property_quote":
		var pqReq struct {
			CityID        string `json:"city_id"`
			CityDefID     string `json:"city_def_id"`
			PropertyClass string `json:"property_class"`
			PropertyTier  string `json:"property_tier"`
			RateType      string `json:"rate_type"`
			TermMonths    int    `json:"term_months"`
			UseMode       string `json:"use_mode"`
			JointSpouse   bool   `json:"joint_with_spouse"`
			Distressed    bool   `json:"distressed"`
		}
		if len(params) > 0 {
			_ = json.Unmarshal(params, &pqReq)
		}
		var cid kernel.EntityID
		if n, errParse := strconv.ParseUint(strings.TrimSpace(pqReq.CityID), 10, 64); errParse == nil {
			cid = kernel.EntityID(n)
		}
		if pqReq.TermMonths <= 0 {
			pqReq.TermMonths = 360
		}
		if pqReq.RateType == "" {
			pqReq.RateType = "fixed"
		}
		q := e.EstimatePropertyQuoteForCity(lang, cid, pqReq.CityDefID, pqReq.PropertyClass, pqReq.PropertyTier, pqReq.RateType, pqReq.TermMonths, pqReq.UseMode, pqReq.JointSpouse, pqReq.Distressed)
		if q != nil {
			out.Meta["city_id"] = wire.NewEntityIDStr(q.CityID)
			out.Meta["city_def_id"] = q.TargetCityDefID
			out.Meta["city_name"] = q.CityName
			out.Meta["country_iso3"] = q.TargetISO3
			out.Meta["country_name"] = q.CountryName
			out.Meta["property_class"] = q.PropertyClass
			out.Meta["property_tier"] = q.PropertyTier
			out.Meta["use_mode"] = q.UseMode
			out.Meta["use_mode_text"] = q.UseModeText
			out.Meta["purchase_price_minor"] = int64(q.PurchasePriceLocal)
			out.Meta["purchase_price_text"] = q.PurchasePriceText
			out.Meta["est_monthly_rent_text"] = q.EstMonthlyRentText
			out.Meta["floor_area_text"] = q.FloorAreaText
			out.Meta["annual_rate_pct"] = math.Round(q.AnnualRate*10000) / 100
			out.Meta["term_months"] = q.TermMonths
			out.Meta["cash_purchase_text"] = q.CashPurchaseText
			out.Meta["stamp_duty_text"] = q.StampDutyText
			out.Meta["is_foreign"] = q.IsForeignBuyer
			out.Meta["golden_visa_eligible"] = q.GoldenVisaREEligible
			out.Meta["spouse_eligible"] = q.SpouseEligible
			out.Meta["distressed_allowed"] = q.DistressedAllowed
			for _, pr := range q.Presets {
				out.Items = append(out.Items, map[string]any{
					"down_pct":             pr.DownPct,
					"down_payment_minor":   int64(pr.DownPaymentLocal),
					"down_payment_text":    pr.DownPaymentText,
					"monthly_payment_text": pr.MonthlyPaymentText,
					"valid":                pr.Preview.Valid,
					"error_text":           pr.Preview.ErrorText,
				})
			}
		}
	case "query.businesses":
		e.populateWireBusinesses(lang, &out)
	case "query.education":
		var eduReq struct {
			TargetCountryISO3 string `json:"target_country_iso3"`
			DegreeTier        string `json:"degree_tier"`
			MajorID           string `json:"major_id"`
		}
		if len(params) > 0 {
			_ = json.Unmarshal(params, &eduReq)
		}
		edu := e.QueryEducationCatalogForCountry(lang, eduReq.TargetCountryISO3)
		abroadDests := e.QueryStudyAbroadDestinations(lang)
		abroadMaps := make([]map[string]any, 0, len(abroadDests))
		for _, ad := range abroadDests {
			abroadMaps = append(abroadMaps, map[string]any{
				"iso3":              ad.ISO3,
				"name":              ad.Name,
				"is_home":           ad.IsHome,
				"intl_tuition_mult": ad.IntlTuitionMult,
				"lang_gate_ok":      ad.LangGateOK,
				"lang_ok":           ad.LangGateOK,
				"lang_track":        ad.LangTrack,
				"needs_visa":        ad.NeedsVisa,
				"visa_odds_pct":     ad.VisaOddsPct,
			})
		}
		out.Meta["study_abroad_destinations"] = abroadMaps
		out.Meta["country_iso3"] = edu.CountryISO3
		out.Meta["enrolled_degree"] = edu.EnrolledDegree
		out.Meta["has_bachelors"] = edu.HasBachelors
		if _, pcEdu, _, _, errPC := e.activeActorContext(e.State); errPC == nil {
			activeDegs := pcEdu.EffectiveEnrolledDegrees()
			enrList := make([]map[string]any, 0, len(activeDegs))
			for _, d := range activeDegs {
				majLbl := ""
				if d.MajorID != "" {
					majLbl = e.RenderTextRef(lang, kernel.NewTextRef("modern.faculty."+d.MajorID, nil))
				}
				enrList = append(enrList, map[string]any{
					"tier":         d.Tier,
					"tier_label":   e.RenderTextRef(lang, kernel.NewTextRef("modern.degree."+d.Tier, nil)),
					"major_id":     d.MajorID,
					"major_label":  majLbl,
					"country_iso3": d.CountryISO3,
					"months_left":  d.MonthsLeft,
					"total_months": d.TotalMonths,
					"study_mode":   d.StudyMode,
				})
			}
			out.Meta["enrolled_degrees"] = enrList

			earnedList := make([]map[string]any, 0, len(pcEdu.EarnedDegrees))
			for _, d := range pcEdu.EarnedDegrees {
				majLbl := ""
				if d.MajorID != "" {
					majLbl = e.RenderTextRef(lang, kernel.NewTextRef("modern.faculty."+d.MajorID, nil))
				}
				earnedList = append(earnedList, map[string]any{
					"tier":         d.Tier,
					"tier_label":   e.RenderTextRef(lang, kernel.NewTextRef("modern.degree."+d.Tier, nil)),
					"major_id":     d.MajorID,
					"major_label":  majLbl,
					"country_iso3": d.CountryISO3,
				})
			}
			out.Meta["earned_degrees"] = earnedList
		}
		out.Meta["tuition_regime"] = string(edu.TuitionRegime)
		out.Meta["degrees_count"] = len(edu.Degrees)
		out.Meta["faculties_count"] = len(edu.Faculties)
		out.Meta["can_student_loan"] = edu.CanUseLoan
		out.Meta["credit_score"] = edu.CreditScore
		out.Meta["actor_cash"] = e.WireMoney(edu.ActorCashLocal, edu.Currency)
		out.Meta["country_note"] = edu.CountryNote
		out.Meta["has_scholarship"] = edu.HasScholarshipVoucher
		out.Meta["scholarship_pct"] = edu.ScholarshipVoucherPct
		chEdu := e.QueryCharacter(lang)
		out.Meta["secondary_track_label"] = chEdu.SecondaryTrackIDText
		out.Meta["magnet_school_label"] = chEdu.MagnetSchoolText
		out.Meta["national_exam_label"] = chEdu.NationalExamText
		out.Meta["national_exam_score"] = chEdu.NationalExamScore
		out.Meta["exam_retake_months_left"] = chEdu.ExamRetakeMonthsLeft
		out.Meta["study_mode_label"] = chEdu.EnrolledStudyModeText
		out.Meta["semester_exchange_label"] = chEdu.SemesterExchangeText
		out.Meta["h_index"] = chEdu.HIndex
		out.Meta["publications_count"] = chEdu.PublicationsCount
		out.Meta["military_service_months"] = chEdu.MilitaryServiceMonths
		out.Meta["military_academy_label"] = chEdu.MilitaryAcademyText
		out.Meta["military_officer_grade"] = chEdu.MilitaryOfficerGrade
		out.Meta["military_pension_vested"] = chEdu.MilitaryPensionVested
		out.Meta["military_gi_bill"] = chEdu.MilitaryGIBillEligible

		out.Meta["study_abroad"] = abroadMaps

		selTier := strings.TrimSpace(eduReq.DegreeTier)
		selEstLocal := kernel.Amount(0)
		for _, d := range edu.Degrees {
			if selTier == "" && d.Eligible && !d.AlreadyEnrolled {
				selTier = d.Tier
				selEstLocal = d.EstTuitionLocal
			} else if d.Tier == selTier {
				selEstLocal = d.EstTuitionLocal
			}
			ps := e.QueryParentTuitionSupport(lang, d.Tier, d.EstTuitionLocal)
			out.Items = append(out.Items, map[string]any{
				"kind":              "degree",
				"tier":              d.Tier,
				"label":             d.FullName,
				"subtitle":          d.Subtitle,
				"months":            d.DurationMonths,
				"tuition":           e.WireMoney(d.EstTuitionLocal, edu.Currency),
				"tuition_text":      d.EstTuitionText,
				"can_use_loan":      d.CanUseLoan,
				"loan_monthly_text": d.LoanMonthlyText,
				"can_parents_full":  ps.FullEligible,
				"can_parents_copay": ps.CopayEligible,
				"eligible":          d.Eligible,
				"enrolled":          d.AlreadyEnrolled,
				"prereq_text":       d.PrerequisiteText,
			})
		}
		if selTier == "" && len(edu.Degrees) > 0 {
			selTier = edu.Degrees[0].Tier
			selEstLocal = edu.Degrees[0].EstTuitionLocal
		}
		selMajor := strings.TrimSpace(eduReq.MajorID)
		for _, f := range edu.Faculties {
			if selMajor == "" {
				selMajor = f.ID
			}
			specs := make([]map[string]any, 0, len(f.Specializations))
			for _, sp := range f.Specializations {
				specs = append(specs, map[string]any{
					"id":    sp.ID,
					"label": sp.Name,
				})
			}
			out.Items = append(out.Items, map[string]any{
				"kind":            "faculty",
				"id":              f.ID,
				"label":           f.Name,
				"short_name":      f.ShortName,
				"allowed_tiers":   f.AllowedTiers,
				"tuition_mult":    f.TuitionMult,
				"specializations": specs,
			})
		}
		if selTier != "" {
			uniOpts := e.QueryUniOptionsForCountry(lang, eduReq.TargetCountryISO3, selTier, selMajor, "")
			uniMaps := make([]map[string]any, 0, len(uniOpts))
			canICL := false
			for i, u := range uniOpts {
				if i == 0 && u.TotalLocal > 0 {
					selEstLocal = u.TotalLocal
				}
				if u.ICLEligible {
					canICL = true
				}
				uniMaps = append(uniMaps, map[string]any{
					"tier":              string(u.Tier),
					"seat":              string(u.Seat),
					"title":             u.Title,
					"cost_text":         u.CostText,
					"odds_pct":          u.OddsPct,
					"payoff_line":       u.PayoffLine,
					"total_money":       e.WireMoney(u.TotalLocal, edu.Currency),
					"loan_monthly_text": u.LoanMonthlyText,
					"icl_eligible":      u.ICLEligible,
					"waiver_tag":        u.WaiverTag,
				})
			}
			out.Meta["selected_degree"] = selTier
			out.Meta["selected_major"] = selMajor
			out.Meta["uni_options"] = uniMaps
			out.Meta["can_icl_loan"] = canICL
			ps := e.QueryParentTuitionSupport(lang, selTier, selEstLocal)
			out.Meta["can_parents_pay"] = ps.FullEligible || ps.CopayEligible
			out.Meta["parent_support"] = map[string]any{
				"full_eligible":  ps.FullEligible,
				"copay_eligible": ps.CopayEligible,
				"status_line":    ps.StatusLine,
				"reason_text":    ps.ReasonText,
				"parent_names":   ps.ParentNames,
			}
		}
	case "query.family_office":
		fo := e.QueryFamilyOffice(lang)
		out.Meta["active"] = fo.Established
		out.Meta["fo_id"] = entityIDOrEmpty(fo.FOID)
		out.Meta["tier"] = fo.Tier
		if fo.Tier != "" {
			out.Meta["tier_label"] = e.lookupLocaleFirst(lang, "modern.fo.tier."+fo.Tier)
		}
		out.Meta["strategy"] = fo.Strategy
		if fo.Strategy != "" {
			out.Meta["strategy_label"] = e.lookupLocaleFirst(lang, "modern.fo.strategy."+fo.Strategy)
		}
		out.Meta["aum"] = e.WireMoney(fo.TotalNAV, fo.Currency)
		out.Meta["liquid_cash"] = e.WireMoney(fo.LiquidCash, fo.Currency)
		out.Meta["gp_capital"] = e.WireMoney(fo.GPCapital, fo.Currency)
		out.Meta["gp_equity"] = e.WireMoney(fo.GPEquity, fo.Currency)
		out.Meta["lp_capital"] = e.WireMoney(fo.ExternalLPCapital, fo.Currency)
		out.Meta["hwm"] = e.WireMoney(fo.HighWaterMark, fo.Currency)
		out.Meta["monthly_opex"] = e.WireMoney(fo.MonthlyOpEx, fo.Currency)
		out.Meta["accrued_carry"] = e.WireMoney(fo.AccruedCarry, fo.Currency)
		out.Meta["eligible_for_sfo"] = fo.EligibleForSFO
		out.Meta["can_upgrade_mfo"] = fo.EligibleForMFO
		out.Meta["max_additional_lp"] = e.WireMoney(fo.MaxAdditionalLP, fo.Currency)
		foMarkets := e.WireMarkets(lang, 0, 20)
		foMktMaps := make([]map[string]any, 0, len(foMarkets))
		for _, m := range foMarkets {
			foMktMaps = append(foMktMaps, map[string]any{
				"entity_id": m.EntityID,
				"ticker":    m.Ticker,
				"name":      m.Name,
				"price":     m.Price,
			})
		}
		out.Meta["markets"] = foMktMaps
	case "query.geopolitics":
		gp := e.QueryGeopolitics(lang)
		resCcy := e.State.ReserveCurrency()
		out.Meta["edges_count"] = len(gp.Edges)
		out.Meta["has_frozen_assets"] = gp.HasFrozenAssets
		out.Meta["frozen_offshore"] = e.WireMoney(gp.FrozenOffshore, resCcy)
		out.Meta["escrow_total"] = e.WireMoney(gp.EscrowTotalUSD, resCcy)
		for _, edge := range gp.Edges {
			kindLbl := e.lookupLocaleFirst(lang, "modern.geo."+edge.Kind)
			if kindLbl == "" {
				kindLbl = humanizeCommandTitle(edge.Kind)
			}
			out.Items = append(out.Items, map[string]any{
				"kind":       edge.Kind,
				"kind_label": kindLbl,
				"from_iso3":  edge.FromISO3,
				"to_iso3":    edge.ToISO3,
				"strength":   edge.Strength,
			})
		}
		if len(gp.FrozenEscrowByCcy) > 0 {
			ccys := make([]kernel.ResourceID, 0, len(gp.FrozenEscrowByCcy))
			for c := range gp.FrozenEscrowByCcy {
				ccys = append(ccys, c)
			}
			slices.Sort(ccys)
			for _, c := range ccys {
				out.Items = append(out.Items, map[string]any{
					"kind":     "frozen_escrow",
					"currency": c,
					"amount":   e.WireMoney(gp.FrozenEscrowByCcy[c], c),
				})
			}
		}
	case "query.remittances":
		rm := e.QueryRemittances(lang)
		abroadCount := 0
		for _, r := range rm.Recipients {
			if !r.Abroad {
				continue
			}
			abroadCount++
			relLbl := e.ResolveRelationLabel(lang, r.RelationKind, e.State.ActiveActorID, r.PersonID)
			if relLbl == "" || strings.HasPrefix(relLbl, "[missing:") {
				relLbl = humanizeCommandTitle(r.RelationKind)
			}
			spState := r.SponsorshipState
			spKey := spState
			if spKey == "" {
				spKey = "open"
			}
			spLbl := e.lookupLocaleFirst(lang, "modern.remit.sponsorship."+spKey)
			if spLbl == "" {
				spLbl = humanizeCommandTitle(spKey)
			}
			out.Items = append(out.Items, map[string]any{
				"entity_id":         wire.NewEntityIDStr(r.PersonID),
				"name":              r.Name,
				"relation":          r.RelationKind,
				"relation_label":    relLbl,
				"country_iso3":      r.CountryISO3,
				"abroad":            r.Abroad,
				"fee_bps":           r.CorridorFeeBps,
				"blocked":           r.CorridorBlocked,
				"active_monthly":    e.WireMoney(r.ActiveMonthly, r.Currency),
				"sponsorship":       spState,
				"sponsorship_label": spLbl,
			})
		}
		out.Meta["abroad_count"] = abroadCount
		out.Meta["recipients_count"] = abroadCount
	case "query.secrets":
		sc := e.QuerySecrets(lang)
		out.Meta["own_count"] = len(sc.OwnSecrets)
		out.Meta["leverage_count"] = len(sc.LeverageSecrets)
		out.Meta["active_ops_count"] = len(sc.ActiveOps)
		out.Meta["counter_intel_months_left"] = sc.CounterIntelMonthsLeft
		opsList := make([]map[string]any, 0, len(sc.ActiveOps))
		for _, op := range sc.ActiveOps {
			opsList = append(opsList, map[string]any{
				"id":          op.ID,
				"kind":        op.OpKind,
				"kind_label":  op.OpKindLabel,
				"target_name": op.TargetName,
				"months_left": op.MonthsLeft,
			})
		}
		out.Meta["active_ops"] = opsList
		for _, s := range sc.OwnSecrets {
			out.Items = append(out.Items, map[string]any{
				"group":    "own",
				"id":       s.ID,
				"kind":     s.KindLabel,
				"severity": s.Severity,
				"exposed":  s.Exposed,
				"band":     s.SeverityBand,
			})
		}
		for _, s := range sc.LeverageSecrets {
			out.Items = append(out.Items, map[string]any{
				"group":       "leverage",
				"id":          s.ID,
				"target_id":   wire.NewEntityIDStr(s.SubjectID),
				"target_name": s.SubjectName,
				"kind":        s.KindLabel,
				"severity":    s.Severity,
				"band":        s.SeverityBand,
			})
		}
	case "query.crime_legal":
		e.populateWireCrimeLegal(lang, &out)
	case "query.civic", "query.civic_office":
		cv := e.QueryCivicOffice(lang)
		out.Meta["civic_track"] = cv.CivicTrackText
		out.Meta["civic_track_id"] = cv.CivicTrack
		out.Meta["is_electoral"] = cv.IsElectoral
		out.Meta["current_rung"] = cv.Rung
		out.Meta["in_office"] = cv.InOffice
		out.Meta["office_role"] = cv.OfficeRole
		out.Meta["cabinet_portfolio"] = cv.CabinetPortfolio
		out.Meta["title"] = cv.TitleText
		if cv.InOffice || cv.CampaignActive {
			out.Meta["approval"] = cv.ApprovalRating
		}
		out.Meta["next_election_months"] = cv.NextCycleMonths
		out.Meta["next_election_text"] = cv.NextCycleText
		out.Meta["in_election_window"] = cv.NextCycleMonths > 0 && cv.NextCycleMonths <= 3
		out.Meta["campaign_active"] = cv.CampaignActive
		out.Meta["party_id"] = cv.PartyID
		out.Meta["party_name"] = cv.PartyName
		out.Meta["nomination_path"] = cv.NominationPath
		out.Meta["primary_won"] = cv.PrimaryWon
		out.Meta["is_party_leader"] = cv.IsPartyLeader
		out.Meta["can_vote"] = cv.CanVote
		out.Meta["votes_cast"] = cv.VotesCast
		out.Meta["can_found_party"] = cv.CanFoundParty
		out.Meta["coalition_diameter"] = cv.CoalitionDiameter
		out.Meta["rule_of_law"] = cv.RuleOfLaw
		out.Meta["corruption_index"] = cv.CorruptionIndex
		out.Meta["debt_to_gdp"] = cv.DebtToGDP
		out.Meta["sovereign_rating"] = cv.SovereignRating
		out.Meta["impeached_count"] = cv.ImpeachedCount
		out.Meta["censured_count"] = cv.CensuredCount
		partyMaps := make([]map[string]any, 0, len(cv.Parties))
		for _, pt := range cv.Parties {
			partyMaps = append(partyMaps, map[string]any{
				"id":              pt.ID,
				"name":            pt.Name,
				"tier":            pt.Tier,
				"econ_axis":       pt.EconAxis,
				"inst_axis":       pt.InstAxis,
				"seat_share_pct":  pt.SeatSharePct,
				"vote_share_pct":  pt.VoteSharePct,
				"approval_pct":    pt.ApprovalPct,
				"leader_name":     pt.LeaderName,
				"in_coalition":    pt.InCoalition,
				"is_ruling":       pt.IsRuling,
				"banned":          pt.Banned,
				"founded_by_self": pt.FoundedByActor,
				"candidate_count": pt.CandidateCount,
			})
		}
		out.Meta["parties"] = partyMaps
		if cv.ActiveBill != nil {
			out.Meta["active_bill"] = map[string]any{
				"id":              cv.ActiveBill.ID,
				"policy_id":       cv.ActiveBill.PolicyID,
				"policy_label":    cv.ActiveBill.PolicyLabel,
				"stage":           cv.ActiveBill.Stage,
				"stage_label":     cv.ActiveBill.StageLabel,
				"support_pct":     cv.ActiveBill.SupportPct,
				"amendments_used": cv.ActiveBill.AmendmentsUsed,
				"vetoed_by_exec":  cv.ActiveBill.VetoedByExec,
				"can_amend":       cv.ActiveBill.CanAmend,
				"can_vote_floor":  cv.ActiveBill.CanVoteFloor,
				"can_sign_veto":   cv.ActiveBill.CanSignVeto,
				"can_override":    cv.ActiveBill.CanOverride,
			}
		}
		if cv.NationalBudget != nil {
			out.Meta["national_budget"] = map[string]any{
				"tax_rate_pct":          cv.NationalBudget.TaxRatePct,
				"healthcare_share":      cv.NationalBudget.HealthcareShare,
				"education_share":       cv.NationalBudget.EducationShare,
				"welfare_share":         cv.NationalBudget.WelfareShare,
				"defense_share":         cv.NationalBudget.DefenseShare,
				"infra_share":           cv.NationalBudget.InfraShare,
				"fiscal_balance_pct":    cv.NationalBudget.FiscalBalancePct,
				"can_enact":             cv.NationalBudget.CanEnact,
				"enact_cooldown_months": cv.NationalBudget.EnactCooldownMonths,
			}
		}
		if cv.PostOffice != nil {
			out.Meta["post_office"] = map[string]any{
				"eligible":                 cv.PostOffice.Eligible,
				"peak_office_text":         cv.PostOffice.PeakOfficeText,
				"pension_active":           cv.PostOffice.PensionActive,
				"monthly_pension_text":     cv.PostOffice.MonthlyPensionText,
				"security_detail_active":   cv.PostOffice.SecurityDetailActive,
				"memoir_published":         cv.PostOffice.MemoirPublished,
				"memoir_title":             cv.PostOffice.MemoirTitle,
				"foundation_established":   cv.PostOffice.FoundationEstablished,
				"foundation_focus":         cv.PostOffice.FoundationFocus,
				"envoy_missions_completed": cv.PostOffice.EnvoyMissionsCompleted,
				"can_publish_memoir":       cv.PostOffice.CanPublishMemoir,
				"can_establish_foundation": cv.PostOffice.CanEstablishFoundation,
				"can_accept_envoy":         cv.PostOffice.CanAcceptEnvoy,
			}
		}
		if len(cv.Rivals) > 0 {
			rMaps := make([]map[string]any, 0, len(cv.Rivals))
			for _, rv := range cv.Rivals {
				rMaps = append(rMaps, map[string]any{
					"entity_id":  wire.NewEntityIDStr(rv.EntityID),
					"name":       rv.Name,
					"reputation": rv.Reputation,
				})
			}
			out.Meta["rivals"] = rMaps
		}
		for _, rung := range cv.Ladder {
			out.Items = append(out.Items, map[string]any{
				"rung":        rung.Rung,
				"role":        rung.Role,
				"role_badge":  stripTUIBrackets(rung.RoleBadge),
				"portfolio":   rung.Portfolio,
				"track_mode":  rung.TrackMode,
				"title":       rung.TitleText,
				"eligible":    rung.Eligible,
				"salary_text": rung.SalaryText,
				"status":      stripTUIBrackets(rung.StatusText),
				"odds_text":   stripTUIBrackets(rung.OddsText),
			})
		}
	case "query.retirement":
		rt := e.QueryRetirement(lang)
		out.Meta["retired"] = rt.Retired
		var retActorAge int
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			if pcR, okR, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okR {
				retActorAge = pcR.AgeYears
			}
		}
		prevRetR := e.previewInternal(lang, kernel.CommandEnvelope{Type: CmdRetire}, true)
		out.Meta["can_retire"] = prevRetR.Valid
		out.Meta["can_early_fire"] = prevRetR.Valid && retActorAge > 0 && retActorAge < 55
		out.Meta["retire_error_text"] = prevRetR.ErrorText
		out.Meta["stat_retire_age"] = rt.StatRetireAge
		out.Meta["contrib_months"] = rt.TotalizedMonths
		out.Meta["projected_pension"] = e.WireMoney(rt.CurrentProjLocal, rt.Currency)
		out.Meta["has_wrapper"] = rt.HasWrapper
		out.Meta["wrapper_name"] = rt.WrapperName
		out.Meta["annual_cap_text"] = rt.AnnualCapText
		out.Meta["ytd_contrib_text"] = rt.YTDContribText
		out.Meta["remaining_cap_text"] = rt.RemainingCapText
		out.Meta["quick_10_amount"] = int64(rt.Quick10Amount)
		out.Meta["quick_10_text"] = rt.Quick10Text
		out.Meta["quick_max_amount"] = int64(rt.QuickMaxAmount)
		out.Meta["quick_max_text"] = rt.QuickMaxText
		out.Meta["match_rate_pct"] = rt.MatchRatePct
		out.Meta["unlock_age"] = rt.UnlockAge
		out.Meta["early_penalty_pct"] = rt.EarlyPenaltyPct
		for _, acc := range rt.Accounts {
			out.Items = append(out.Items, map[string]any{
				"id":                 acc.WrapperKey,
				"label":              acc.WrapperName,
				"country":            acc.CountryISO3,
				"balance":            e.WireMoney(acc.Balance, acc.Currency),
				"ytd_text":           acc.YTDText,
				"withdraw_25_amount": int64(acc.Withdraw25Amount),
				"withdraw_25_text":   acc.Withdraw25Text,
			})
		}
	case "query.items":
		it := e.QueryItems(lang)
		out.Meta["owned_count"] = len(it.OwnedItems)
		out.Meta["catalog_count"] = len(it.Catalog)
		for _, ow := range it.OwnedItems {
			catID := ""
			if e.Bundle != nil {
				if def, okDef := e.Bundle.Items[ow.DefID]; okDef {
					catID = def.Category
				}
			}
			out.Items = append(out.Items, map[string]any{
				"group":       "owned",
				"entity_id":   wire.NewEntityIDStr(ow.EntityID),
				"def_id":      ow.DefID,
				"name":        ow.Name,
				"category":    ow.CategoryText,
				"category_id": catID,
				"store_aisle": ow.StoreAisle,
				"is_heirloom": ow.IsHeirloom,
				"resale":      e.WireMoney(ow.ResaleLocal, it.CashCurrency),
				"upkeep":      ow.UpkeepText,
			})
		}
		for _, cat := range it.Catalog {
			avail := !cat.AlreadyOwned && !cat.EligibilityBlocked && cat.PriceLocal <= it.CashLocal
			lockReason := cat.EligibilityReason
			if !cat.AlreadyOwned && !cat.EligibilityBlocked && cat.PriceLocal > it.CashLocal {
				lockReason = e.FormatCommandError(lang, &ActionBlockedError{
					Status:        wire.ActionStatusNeedCash,
					RequiredMinor: cat.PriceLocal,
					RequiredCcy:   it.CashCurrency,
				})
			}
			catID := ""
			if e.Bundle != nil {
				if def, okDef := e.Bundle.Items[cat.DefID]; okDef {
					catID = def.Category
				}
			}
			out.Items = append(out.Items, map[string]any{
				"group":       "catalog",
				"def_id":      cat.DefID,
				"name":        cat.Name,
				"category":    cat.CategoryText,
				"category_id": catID,
				"store_aisle": cat.StoreAisle,
				"price":       e.WireMoney(cat.PriceLocal, it.CashCurrency),
				"upkeep":      e.WireMoney(cat.UpkeepLocal, it.CashCurrency),
				"owned":       cat.AlreadyOwned,
				"min_age":     cat.MinAge,
				"available":   avail,
				"lock_reason": lockReason,
			})
		}
	case "query.bucket_list":
		bl := e.QueryBucketList(lang)
		out.Meta["completed"] = bl.CompletedCount
		out.Meta["total"] = len(bl.Goals)
		for _, g := range bl.Goals {
			out.Items = append(out.Items, map[string]any{
				"id":           g.GoalID,
				"title":        g.Title,
				"description":  g.Description,
				"category":     g.CategoryText,
				"category_id":  g.Category,
				"selected":     g.Selected,
				"completed":    g.Completed,
				"current":      g.Current,
				"target":       g.Target,
				"progress_pct": g.ProgressPct,
				"progress":     g.ProgressText,
			})
		}
	case "query.planner_visa":
		var f VisaMatrixFilter
		if len(params) > 0 {
			_ = json.Unmarshal(params, &f)
		}
		vm := e.QueryVisaMatrix(lang, f)
		out.Meta["rows_count"] = len(vm.Rows)
		out.Meta["matched_countries"] = vm.MatchedCountries
		out.Meta["passports"] = vm.PassportISO3s
		for _, r := range vm.Rows {
			unionLbl := e.lookupLocaleFirst(lang, "modern.law.union."+r.SameSexUnionTier)
			lgrLbl := e.lookupLocaleFirst(lang, "modern.law.lgr."+r.GenderLGRTier)
			out.Items = append(out.Items, map[string]any{
				"iso3":                 r.ISO3,
				"country":              r.CountryName,
				"region":               r.Region,
				"visa_status":          r.VisaStatusText,
				"work_odds":            r.SkilledOddsPct,
				"best_pathway":         r.BestVisaKind,
				"income_tax":           r.IncomeTaxPct,
				"upfront":              r.UpfrontCostText,
				"same_sex_union_tier":  r.SameSexUnionTier,
				"same_sex_union_label": unionLbl,
				"gender_lgr_tier":      r.GenderLGRTier,
				"gender_lgr_label":     lgrLbl,
			})
		}
	case "query.planner_city_compare":
		var req struct {
			Cities []string `json:"cities"`
		}
		if len(params) > 0 {
			_ = json.Unmarshal(params, &req)
		}
		cc := e.QueryCityComparison(lang, req.Cities)
		out.Meta["cities_count"] = len(cc.Columns)
		for _, col := range cc.Columns {
			out.Items = append(out.Items, map[string]any{
				"city_def_id":  col.CityDefID,
				"city_name":    col.CityName,
				"country_iso3": col.CountryISO3,
				"gross_income": e.WireMoney(col.EstActorGrossUSD, e.State.ReserveCurrency()),
				"living_cost":  e.WireMoney(col.EstMonthlyLivingUSD, e.State.ReserveCurrency()),
				"net_surplus":  e.WireMoney(col.EstNetMonthlySaveUSD, e.State.ReserveCurrency()),
				"eff_tax_pct":  col.EstEffectiveTaxPct,
				"visa_status":  col.VisaStatusText,
			})
		}
	case "query.planner_tax_fire":
		var p TaxFIRESimParams
		if len(params) > 0 {
			_ = json.Unmarshal(params, &p)
		}
		tf := e.QueryTaxFIRESimulation(lang, p)
		resCcy := e.State.ReserveCurrency()
		out.Meta["fi_progress_pct"] = tf.FIProgressPct
		out.Meta["fi_number"] = e.WireMoney(tf.FINumberUSD, resCcy)
		out.Meta["years_to_fi"] = tf.YearsToFIRE
		out.Meta["projected_fire_age"] = tf.ProjectedFIREAge
		out.Meta["current_nw"] = e.WireMoney(tf.CurrentNetWorthUSD, resCcy)
		out.Meta["annual_savings"] = e.WireMoney(tf.AnnualSavingsUSD, resCcy)
		out.Meta["jurisdictions"] = tf.Jurisdictions
		for _, pt := range tf.Trajectory {
			out.Items = append(out.Items, map[string]any{
				"year":          pt.Year,
				"age":           pt.AgeYears,
				"net_worth_usd": float64(pt.TotalPortfolioUSD) / 100.0,
				"safe_draw_usd": float64(pt.SafeAnnualDrawUSD) / 100.0,
				"fire_done":     pt.FIREDone,
			})
		}
	case "query.character", "query.career":
		ch := e.QueryCharacter(lang)
		out.Meta["full_name"] = ch.FullName
		out.Meta["age_years"] = ch.AgeYears
		out.Meta["career_name"] = ch.RoleName
		out.Meta["career_rung"] = ch.CurrentRung
		out.Meta["role_badge"] = ch.RoleBadge
		out.Meta["role_branch"] = ch.RoleBranch
		out.Meta["employed"] = ch.Employed
		out.Meta["job_search_active"] = ch.JobSearchActive
		out.Meta["not_seeking_job"] = ch.NotSeekingJob
		out.Meta["job_search_target_track"] = ch.JobSearchTargetTrack
		out.Meta["job_search_target_branch"] = ch.JobSearchTargetBranch
		out.Meta["candidate_tracks"] = ch.CandidateTracks
		out.Meta["publications_count"] = ch.PublicationsCount
		out.Meta["education"] = ch.Education
		out.Meta["credit_score"] = ch.CreditScore
		out.Meta["salary_text"] = ch.SalaryText
		var pcSH modern.PersonComponent
		var hasPCSH bool
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			pcSH, hasPCSH, _ = kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
		}
		out.Meta["in_union"] = hasPCSH && pcSH.UnionActive
		out.Meta["union_member"] = hasPCSH && pcSH.UnionActive
		out.Meta["active_side_hustle"] = ch.ActiveSideHustle
		out.Meta["active_side_hustle_text"] = ch.ActiveSideHustleText
		out.Meta["side_hustle"] = ch.ActiveSideHustle
		out.Meta["side_hustle_id"] = ch.ActiveSideHustle
		out.Meta["retired"] = hasPCSH && pcSH.Retired
		prevRetC := e.previewInternal(lang, kernel.CommandEnvelope{Type: CmdRetire}, true)
		out.Meta["can_retire"] = prevRetC.Valid
		out.Meta["can_early_fire"] = prevRetC.Valid && hasPCSH && pcSH.AgeYears < 55
		out.Meta["retire_error_text"] = prevRetC.ErrorText
		allHustleIDs := modern.AllSideHustleIDs()
		sideHustles := make([]map[string]any, 0, len(allHustleIDs))
		for _, hid := range allHustleIDs {
			spec, okSpec := modern.LookupSideHustle(hid)
			if !okSpec {
				continue
			}
			active := hasPCSH && pcSH.HasActiveSideHustle(hid)
			rawSH, _ := MarshalPayload(ToggleSideHustlePayload{HustleID: hid})
			prevSH := e.previewInternal(lang, kernel.CommandEnvelope{Type: CmdToggleSideHustle, Payload: rawSH}, true)
			sideHustles = append(sideHustles, map[string]any{
				"id":         spec.ID,
				"name":       e.RenderTextRef(lang, kernel.NewTextRef("modern.hustle."+spec.ID, nil)),
				"desc":       e.RenderTextRef(lang, kernel.NewTextRef("modern.hustle."+spec.ID+".desc", nil)),
				"bw_cost":    spec.BWCost,
				"min_age":    spec.MinAge,
				"active":     active,
				"eligible":   prevSH.Valid,
				"error_text": prevSH.ErrorText,
			})
		}
		out.Meta["side_hustles"] = sideHustles
		for _, opt := range ch.Careers {
			out.Items = append(out.Items, map[string]any{
				"def_id":               opt.DefID,
				"name":                 opt.Name,
				"sector":               opt.SectorText,
				"track_id":             opt.TrackID,
				"track_text":           opt.TrackText,
				"branch":               opt.Branch,
				"grade_badge":          opt.GradeBadge,
				"rung":                 opt.Rung,
				"remote_tier":          opt.RemoteTier,
				"remote_text":          opt.RemoteText,
				"required_degree_text": opt.RequiredDegreeText,
				"salary_text":          opt.EstSalaryText,
				"eligible":             !opt.MobilityBlocked && !opt.DegreeBlocked && !opt.MajorBlocked && !opt.LicenseBlocked && !opt.CivicOfficeBlocked,
				"block_reason":         opt.GateReason,
			})
		}
	case "query.actions_hub":
		var actorAge int
		var isSandbox bool
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
				actorAge = pc.AgeYears
				isSandbox = pc.Mode == modern.LaunchModeCustomBirth && !e.IsIronman()
			}
		}
		hub := e.QueryActionsHub(lang, ActionHubContext{})
		total := 0
		catSummaries := make([]map[string]any, 0, len(hub.Categories))
		for _, cat := range hub.Categories {
			readyCnt := 0
			lockedCnt := 0
			for _, act := range cat.Actions {
				total++
				cmdType := ""
				var payloadRaw json.RawMessage
				if act.Command != nil {
					cmdType = act.Command.Type
					if len(act.Command.Payload) > 0 {
						payloadRaw = act.Command.Payload
					}
				}
				avail := act.Status == wire.ActionStatusReady
				var visibility string
				switch {
				case act.Status == wire.ActionStatusSandboxOnly && !isSandbox:
					visibility = "hidden"
				case act.Status == wire.ActionStatusAgeLocked && act.MinAge > 0 && actorAge < act.MinAge-2:
					visibility = "hidden"
				case avail:
					visibility = "show"
					readyCnt++
				default:
					visibility = "locked"
					lockedCnt++
				}
				row := map[string]any{
					"id":          act.ID,
					"category":    string(act.Category),
					"cat_title":   cat.Title,
					"title":       act.Title,
					"subtitle":    act.Subtitle,
					"description": act.Subtitle,
					"cmd_type":    cmdType,
					"intent_id":   act.IntentID,
					"status":      string(act.Status),
					"available":   avail,
					"visibility":  visibility,
					"status_note": act.BlockReason,
					"lock_reason": act.BlockReason,
					"min_age":     act.MinAge,
					"cost_text":   act.CostText,
					"load_cost":   0,
				}
				if len(payloadRaw) > 0 {
					row["payload"] = payloadRaw
				}
				out.Items = append(out.Items, row)
			}
			catSummaries = append(catSummaries, map[string]any{
				"id":           string(cat.ID),
				"title":        cat.Title,
				"ready_count":  readyCnt,
				"locked_count": lockedCnt,
			})
		}
		out.Meta["total"] = total
		out.Meta["actor_age"] = actorAge
		out.Meta["categories"] = catSummaries
	case "query.life_summary":
		ls := e.QueryLifeSummary(lang)
		resCcy := e.State.ReserveCurrency()
		out.Meta["full_name"] = ls.FullName
		out.Meta["age_years"] = ls.AgeYears
		out.Meta["death_cause"] = ls.DeathCauseText
		out.Meta["final_nw"] = e.WireMoney(ls.FinalNetWorthUSD, resCcy)
		out.Meta["peak_nw"] = e.WireMoney(ls.PeakNetWorthUSD, resCcy)
		out.Meta["dynasty_gen"] = ls.DynastyGeneration
		for _, h := range ls.Heirs {
			out.Items = append(out.Items, map[string]any{
				"entity_id": wire.NewEntityIDStr(h.PersonID),
				"name":      h.Name,
				"relation":  h.RelationText,
				"age_years": h.AgeYears,
				"city":      h.CityName,
				"eligible":  h.Eligible,
			})
		}
	case "query.asset_liquidation":
		var req struct {
			MarketID wire.EntityIDStr `json:"market_id"`
		}
		if len(params) > 0 {
			_ = json.Unmarshal(params, &req)
		}
		mid, _ := req.MarketID.ParseEntityID()
		al := e.QueryAssetLiquidationOptions(lang, mid)
		out.Meta["market_id"] = wire.NewEntityIDStr(al.MarketID)
		out.Meta["name"] = al.AssetName
		out.Meta["ticker"] = al.Ticker
		out.Meta["held_millis"] = al.OwnedSharesMillis
		out.Meta["sellable_millis"] = al.MaxSellableMillis
		out.Meta["lock_reason"] = al.LockReason
		for _, p := range al.Presets {
			out.Items = append(out.Items, map[string]any{
				"label":      p.Label,
				"qty_millis": p.Millis,
				"proceeds":   e.WireMoney(p.GrossLocal, al.Currency),
				"gross_text": p.GrossText,
			})
		}
	case "query.autopilot":
		st := e.State
		if actor, pc, _, _, err := e.activeActorContext(st); err == nil && actor != nil {
			out.Meta["enabled"] = pc.Autopilot.Enabled
			out.Meta["preset"] = string(pc.Autopilot.Preset)
			out.Meta["paused_reason"] = pc.Autopilot.PausedReasonKey
		}
	default:
		return e.wireQueryV270(lang, viewName, params, out)
	}
	return out, nil
}

// WireCharacterBenchmarks maps QueryCharacterBenchmarks into transport-safe wire.CharacterBenchmarksDTO (v2.3.0 S10).
func (e *Engine) WireCharacterBenchmarks(lang string) wire.CharacterBenchmarksDTO {
	b := e.QueryCharacterBenchmarks(lang)
	rows := make([]wire.CharacterBenchmarkRowDTO, 0, len(b.Rows))
	for _, r := range b.Rows {
		rows = append(rows, wire.CharacterBenchmarkRowDTO{
			MetricID:     r.MetricID,
			Label:        r.Label,
			ValueText:    r.ValueText,
			CohortPct:    r.CohortPct,
			CountryPct:   r.CountryPct,
			GlobalPct:    r.GlobalPct,
			PeerCount:    r.PeerCount,
			SummaryLabel: r.SummaryLabel,
		})
	}
	return wire.CharacterBenchmarksDTO{
		CountryISO3: b.CountryISO3,
		AgeYears:    b.AgeYears,
		Rows:        rows,
	}
}

// stripTUIBrackets removes surrounding TUI keycap/badge square brackets ("[In Office]" -> "In Office")
// centrally before emitting status/badge pills over the JSON-RPC wire to WebUI (V32-L10N-14).
func stripTUIBrackets(s string) string {
	trimmed := strings.TrimSpace(s)
	if len(trimmed) >= 2 && trimmed[0] == '[' && trimmed[len(trimmed)-1] == ']' {
		inner := trimmed[1 : len(trimmed)-1]
		if !strings.ContainsAny(inner, "[]") {
			return strings.TrimSpace(inner)
		}
	}
	return trimmed
}
