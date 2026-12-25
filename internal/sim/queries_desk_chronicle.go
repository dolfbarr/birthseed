package sim

import (
	"math"
	"strings"

	"birthseed/internal/chronicle"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (e *Engine) QueryDesk(lang string, chronicleLimit int) DeskView {
	ws := e.State
	if chronicleLimit <= 0 {
		chronicleLimit = 14
	}
	locked := len(ws.PendingInterrupts) > 0
	opps := make([]OpportunityRow, 0, len(ws.Opportunities))
	for _, o := range ws.Opportunities {
		priceTxt := e.FormatDisplayMoney(o.Price, o.Resource)
		if o.Price <= 0 {
			priceTxt = "Free"
			if lang == "ru" {
				priceTxt = "Бесплатно"
			}
		}
		exp := o.ExpiresAt - ws.Clock.Tick
		if exp < 0 {
			exp = 0
		}
		cat := o.Category
		if cat == "" {
			cat = modern.OpportunityCategory(o.Kind)
		}
		tier := o.Tier
		if tier == "" {
			tier = modern.OppTierLikely
		}
		opps = append(opps, OpportunityRow{
			ID:            o.ID,
			Kind:          o.Kind,
			KindLabel:     e.RenderTextRef(lang, kernel.NewTextRef("modern.opp_kind."+o.Kind, nil)),
			Category:      cat,
			CategoryLabel: e.RenderTextRef(lang, kernel.NewTextRef("modern.opp_cat."+cat, nil)),
			Tier:          tier,
			TierLabel:     e.RenderTextRef(lang, kernel.NewTextRef("modern.opp_tier."+tier, nil)),
			Title:         e.RenderTextRef(lang, o.Title),
			Detail:        e.RenderTextRef(lang, o.Detail),
			PriceText:     priceTxt,
			Pinned:        o.Pinned,
			ExpiresIn:     exp,
			Locked:        locked,
			Choices:       e.buildOpportunityChoices(lang, o),
		})
	}

	// Strictly separate personal Life Story from World News, and filter Desk World News
	// to headlines relevant to the active character's country, currencies, employer/businesses,
	// and active investments (full unfiltered global feed remains on [3] People & World -> World).
	newsCtx := e.buildActorNewsContext()
	chron := make([]ChronicleRow, 0, chronicleLimit)
	worldNews := make([]ChronicleRow, 0, chronicleLimit)
	for i := len(ws.Chronicle) - 1; i >= 0 && (len(chron) < chronicleLimit || len(worldNews) < chronicleLimit); i-- {
		entry := ws.Chronicle[i]
		isWorld := isWorldNewsEntry(entry)
		if isWorld {
			if len(worldNews) >= chronicleLimit || !e.isWorldNewsRelevantToActor(entry, newsCtx) {
				continue
			}
		} else if len(chron) >= chronicleLimit {
			continue
		}
		cause := ""
		if entry.Cause != nil {
			cause = e.RenderTextRefAtTick(lang, *entry.Cause, entry.Tick)
		}
		cls := e.ClassifyChronicleEntryForActor(entry, newsCtx)
		row := ChronicleRow{
			Tick:       entry.Tick,
			Date:       ws.Clock.FormatLang(entry.Tick, lang),
			Category:   entry.Category,
			Tone:       cls.LegacyTone(),
			Text:       e.RenderTextRefAtTick(lang, entry.Text, entry.Tick),
			Cause:      cause,
			Scope:      cls.Scope,
			Sentiment:  cls.Sentiment,
			Importance: cls.Importance,
			Domain:     cls.Domain,
			WorldNews:  cls.WorldNews,
			CountryID:  cls.CountryID,
		}
		if isWorld {
			worldNews = append(worldNews, row)
		} else {
			chron = append(chron, row)
		}
	}
	var healthView HealthSummaryView
	var hobbiesView HobbiesSummaryView
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		if pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); hasPC {
			var curCC modern.CountryComponent
			if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
				curCC, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
			}
			healthView = e.buildHealthSummary(lang, actor, pc, curCC)
			hobbiesView = e.buildHobbiesSummary(lang, actor, curCC)
		}
	}
	return DeskView{
		Opportunities: opps,
		Chronicle:     chron,
		WorldNews:     worldNews,
		LockedByIntr:  locked,
		Health:        healthView,
		Hobbies:       hobbiesView,
	}
}

// chronicleTone classifies a chronicle entry key as "good" (positive highlight), "bad" (warning/negative highlight), or "" (neutral),
// delegating directly to the single-source chronicle.ClassifyChronicleEntry classifier (UP-56).
func chronicleTone(key string) string {
	return chronicle.ClassifyChronicleEntry(kernel.ChronicleEntry{
		Text: kernel.NewTextRef(key, nil),
	}).LegacyTone()
}

// ClassifyChronicleEntryForActor enriches canonical chronicle classification with actor-relative scope
// ("residence" vs "exposed_asset" vs "world_macro") for world news entries.
func (e *Engine) ClassifyChronicleEntryForActor(entry kernel.ChronicleEntry, rel actorNewsContext) chronicle.ChronicleClassification {
	cls := chronicle.ClassifyChronicleEntry(entry)
	if !cls.WorldNews || rel.actorEntityID == 0 || e == nil || e.State == nil {
		return cls
	}
	if e.isWorldNewsRelevantToActor(entry, rel) {
		var resCountryID kernel.EntityID
		if actor := e.State.Entities.Get(rel.actorEntityID); actor != nil {
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
				resCountryID = pc.ResidenceCountryID
			}
		}
		if resCountryID != 0 && entryMatchesCountryID(entry, resCountryID) {
			cls.Scope = chronicle.ScopeResidence
		} else {
			cls.Scope = chronicle.ScopeExposedAsset
		}
	}
	return cls
}

func entryMatchesCountryID(entry kernel.ChronicleEntry, cid kernel.EntityID) bool {
	if cid == 0 || len(entry.Text.Params) == 0 {
		return false
	}
	for _, k := range []string{"Country", "CountryID", "From", "To"} {
		if p, ok := entry.Text.Params[k]; ok && p.Kind == kernel.ParamEntityRef && p.EntityID == cid {
			return true
		}
	}
	return false
}

type actorNewsContext struct {
	countryIDs        map[kernel.EntityID]bool
	countryNames      map[string]bool
	currencies        map[kernel.ResourceID]bool
	sectorIDs         map[string]bool
	firmIDs           map[kernel.EntityID]bool
	ageYears          int
	hasDefaulted      bool
	hasActiveInv      bool
	hasDebtOrMortgage bool
	actorEntityID     kernel.EntityID
}

func (e *Engine) buildActorNewsContext() actorNewsContext {
	ctx := actorNewsContext{
		countryIDs:   make(map[kernel.EntityID]bool),
		countryNames: make(map[string]bool),
		currencies:   make(map[kernel.ResourceID]bool),
		sectorIDs:    make(map[string]bool),
		firmIDs:      make(map[kernel.EntityID]bool),
	}
	ws := e.State
	if ws == nil || ws.ActiveActorID == 0 {
		return ctx
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return ctx
	}
	ctx.actorEntityID = actor.ID
	addCountry := func(cid kernel.EntityID) {
		if cid == 0 {
			return
		}
		ctx.countryIDs[cid] = true
		if cEnt := ws.Entities.Get(cid); cEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok {
				if cc.Currency != "" {
					ctx.currencies[cc.Currency] = true
				}
				if cc.ISO3 != "" {
					ctx.countryNames[strings.ToLower(cc.ISO3)] = true
				}
			}
			for _, lng := range []string{"en", "ru"} {
				name := strings.ToLower(strings.TrimSpace(e.RenderTextRef(lng, cEnt.NameRef)))
				if name != "" {
					ctx.countryNames[name] = true
				}
			}
		}
	}
	addCityCountry := func(cityID kernel.EntityID) {
		if cityEnt := ws.Entities.Get(cityID); cityEnt != nil {
			if ci, ok, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity); ok {
				addCountry(ci.CountryID)
			}
		}
	}
	if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		ctx.ageYears = pc.AgeYears
		addCountry(pc.ResidenceCountryID)
		addCountry(pc.TaxResidencyCountryID)
		addCityCountry(pc.ResidenceCityID)
	}
	if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); ok && car.EmployerID != 0 {
		ctx.firmIDs[car.EmployerID] = true
		if car.SectorID != "" {
			ctx.sectorIDs[car.SectorID] = true
		}
		if empEnt := ws.Entities.Get(car.EmployerID); empEnt != nil {
			if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](empEnt, e.Components, modern.CompFirm); hasF {
				addCityCountry(fc.CityID)
				if fc.SectorID != "" {
					ctx.sectorIDs[fc.SectorID] = true
				}
			}
		}
	}
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive {
			continue
		}
		switch ent.Kind {
		case kernel.KindMarket:
			mQty := int64(math.Round(edge.Meta["qty_millis"]))
			if mQty <= 0 {
				mQty = int64(math.Round(edge.Meta["qty"])) * 1000
			}
			if mQty > 0 {
				ctx.hasActiveInv = true
				if mc, ok, _ := kernel.GetComponent[modern.MarketComponent](ent, e.Components, modern.CompMarket); ok {
					addCountry(mc.CountryID)
					if mc.SectorID != "" {
						ctx.sectorIDs[mc.SectorID] = true
					}
					if mc.Currency != "" {
						ctx.currencies[mc.Currency] = true
					}
				}
			}
		case kernel.KindItem:
			if dep, okD, _ := kernel.GetComponent[modern.DepositComponent](ent, e.Components, modern.CompDeposit); okD && dep.Principal > 0 {
				ctx.hasActiveInv = true
				addCountry(dep.CountryID)
			} else if bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](ent, e.Components, modern.CompBond); ok && bc.Principal > 0 {
				ctx.hasActiveInv = true
				addCountry(bc.CountryID)
			}
		case kernel.KindFirm, kernel.KindBusiness:
			ctx.hasActiveInv = true
			ctx.firmIDs[ent.ID] = true
			if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ent, e.Components, modern.CompFirm); ok {
				addCityCountry(fc.CityID)
				if fc.SectorID != "" {
					ctx.sectorIDs[fc.SectorID] = true
				}
			}
		case kernel.KindProperty:
			if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](ent, e.Components, modern.CompProperty); ok {
				addCityCountry(prop.CityID)
			}
		default:
			// Other owned entity kinds do not contribute country/sector news filters.
		}
	}
	for res := range ws.Ledger.Defs {
		if ws.Ledger.Balance(actor.ID, res) > 0 {
			ctx.currencies[res] = true
		}
	}
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer != actor.ID {
			continue
		}
		if c.Priority == kernel.PrioritySecuredDebt || c.Priority == kernel.PriorityUnsecuredDebt {
			ctx.hasDebtOrMortgage = true
		}
		if c.MissedStreak > 0 {
			ctx.hasDefaulted = true
		}
	}
	return ctx
}

func (e *Engine) isWorldNewsRelevantToActor(entry kernel.ChronicleEntry, rel actorNewsContext) bool {
	if rel.actorEntityID == 0 {
		return true
	}
	matchesCountryParam := func(p kernel.ParamValue) bool {
		if p.Kind == kernel.ParamEntityRef && p.EntityID != 0 {
			return rel.countryIDs[p.EntityID]
		}
		if p.Kind == kernel.ParamString && p.Str != "" {
			return rel.countryNames[strings.ToLower(strings.TrimSpace(p.Str))]
		}
		return false
	}
	hasFinancialExposure := rel.hasActiveInv || rel.hasDebtOrMortgage
	switch entry.Text.Key {
	case "modern.chron.policy_rate":
		// Central bank rate changes only matter on Desk for adults with active loans, mortgages, investments, or businesses.
		if rel.ageYears < 18 || !hasFinancialExposure {
			return false
		}
		if cp, ok := entry.Text.Params["Country"]; ok {
			return matchesCountryParam(cp)
		}
		return false
	case "modern.chron.election", "modern.chron.capital_controls", "modern.chron.country_promoted", "modern.chron.v2200_coalition_collapsed":
		// Young children (< 14) are insulated from national political/macro churn on Desk (all news stays on World tab).
		if rel.ageYears < 14 {
			return false
		}
		if cp, ok := entry.Text.Params["Country"]; ok {
			return matchesCountryParam(cp)
		}
		return false
	case "modern.chron.sanctions_imposed", "modern.chron.sanctions_lifted", "modern.chron.trade_pact_signed":
		if rel.ageYears < 14 {
			return false
		}
		if fp, ok := entry.Text.Params["From"]; ok && matchesCountryParam(fp) {
			return true
		}
		if tp, ok := entry.Text.Params["To"]; ok && matchesCountryParam(tp) {
			return true
		}
		return false
	case "modern.chron.redenom":
		if rel.ageYears < 14 {
			return false
		}
		if cp, ok := entry.Text.Params["Currency"]; ok && cp.Str != "" {
			return rel.currencies[kernel.ResourceID(cp.Str)]
		}
		return false
	case "modern.chron.firm_bankrupt":
		if rel.ageYears < 18 {
			return false
		}
		fp, ok := entry.Text.Params["Firm"]
		if !ok || fp.EntityID == 0 {
			return false
		}
		if rel.firmIDs[fp.EntityID] {
			return true
		}
		if fEnt := e.State.Entities.Get(fp.EntityID); fEnt != nil {
			if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, e.Components, modern.CompFirm); hasF {
				inRelevantCountry := false
				if cityEnt := e.State.Entities.Get(fc.CityID); cityEnt != nil {
					if ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity); hasCi {
						inRelevantCountry = rel.countryIDs[ci.CountryID]
					}
				}
				return inRelevantCountry && rel.sectorIDs[fc.SectorID]
			}
		}
		return false
	case "modern.chron.tech_wave_phase":
		wp, ok := entry.Text.Params["Wave"]
		if !ok || wp.Ref == nil {
			return false
		}
		waveID := strings.TrimPrefix(wp.Ref.Key, "modern.techwave.")
		waves, _ := e.QueryTechWaves("en")
		for _, wd := range waves {
			if wd.ID == waveID {
				return rel.sectorIDs[wd.BoostSectorID] || rel.sectorIDs[wd.DisruptSectorID]
			}
		}
		return false
	case "modern.chron.contract_default":
		return rel.hasDefaulted
	default:
		if cp, ok := entry.Text.Params["Country"]; ok {
			return matchesCountryParam(cp)
		}
		return false
	}
}

// isWorldNewsEntry classifies global macro, politics, FX redenomination, global tech wave transitions,
// and background AI firm closures as World News so they never mix into the character's personal Life Story.
func isWorldNewsEntry(entry kernel.ChronicleEntry) bool {
	return kernel.IsWorldNewsEntry(entry)
}

// FormatInterruptChoiceEffects returns a clean, human-readable summary of the real simulation effects
// applied by storyletID + choiceID (sourced directly from pack storylet definitions).
type ChroniclePageView struct {
	Category   string
	Offset     int
	Limit      int
	TotalCount int
	Rows       []ChronicleRow
}

func matchesChronicleCategory(entry kernel.ChronicleEntry, cat string) bool {
	switch cat {
	case "", "all":
		return !isWorldNewsEntry(entry)
	case "everything":
		return true
	case "career":
		return !isWorldNewsEntry(entry) && (entry.Category == "career" || entry.Category == "education" || entry.Category == "study" || entry.Category == "tech" || entry.Category == "creative")
	case "finance":
		return !isWorldNewsEntry(entry) && (entry.Category == "finance" || entry.Category == "market" || entry.Category == "economy" || entry.Category == "business" || entry.Category == "item" || entry.Category == "autopilot" || entry.Category == "housing" || entry.Category == "wealth")
	case "family":
		return !isWorldNewsEntry(entry) && (entry.Category == "family" || entry.Category == "social" || entry.Category == "life" || entry.Category == "hobby" || entry.Category == "culture")
	case "health":
		return !isWorldNewsEntry(entry) && entry.Category == "health"
	case "world":
		return isWorldNewsEntry(entry)
	default:
		if isWorldNewsEntry(entry) {
			return false
		}
		cls := chronicle.ClassifyChronicleEntry(entry)
		return entry.Category == cat || cls.Domain == cat
	}
}

// QueryChroniclePage returns filtered, paginated reverse-chronological Chronicle rows.
func (e *Engine) QueryChroniclePage(lang, category string, offset, limit int) ChroniclePageView {
	if category == "" {
		category = "all"
	}
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 24
	}
	v := ChroniclePageView{
		Category: category,
		Offset:   offset,
		Limit:    limit,
	}
	if e == nil || e.State == nil {
		return v
	}
	ws := e.State
	var matched []int
	for i := len(ws.Chronicle) - 1; i >= 0; i-- {
		if matchesChronicleCategory(ws.Chronicle[i], category) {
			matched = append(matched, i)
		}
	}
	v.TotalCount = len(matched)
	if offset >= v.TotalCount {
		return v
	}
	end := min(offset+limit, v.TotalCount)
	newsCtx := e.buildActorNewsContext()
	v.Rows = make([]ChronicleRow, 0, end-offset)
	for _, idx := range matched[offset:end] {
		entry := ws.Chronicle[idx]
		cause := ""
		if entry.Cause != nil {
			cause = e.RenderTextRefAtTick(lang, *entry.Cause, entry.Tick)
		}
		cls := e.ClassifyChronicleEntryForActor(entry, newsCtx)
		v.Rows = append(v.Rows, ChronicleRow{
			Tick:       entry.Tick,
			Date:       ws.Clock.FormatLang(entry.Tick, lang),
			Category:   entry.Category,
			Tone:       cls.LegacyTone(),
			Text:       e.RenderTextRefAtTick(lang, entry.Text, entry.Tick),
			Cause:      cause,
			Scope:      cls.Scope,
			Sentiment:  cls.Sentiment,
			Importance: cls.Importance,
			Domain:     cls.Domain,
			WorldNews:  cls.WorldNews,
			CountryID:  cls.CountryID,
		})
	}
	return v
}

// EthnicityOptionRow projects one selectable heritage ethnicity for the Custom Birth Launch Wizard.
