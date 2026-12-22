package sim

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// ScenarioObjectiveStatusDTO describes one scenario objective's progress for UI/API consumers.
type ScenarioObjectiveStatusDTO struct {
	ID           string
	Label        string
	Required     bool
	MedalTier    string
	Completed    bool
	DeadlineYear int
	ProgressText string
}

// ScenarioFailRuleStatusDTO describes one scenario failure constraint for UI/API consumers.
type ScenarioFailRuleStatusDTO struct {
	ID       string
	Label    string
	Kind     string
	Breached bool
}

// ScenarioSummaryView is a launch-screen catalog entry for one curated scenario.
type ScenarioSummaryView struct {
	ID                 string
	Title              string
	Summary            string
	Difficulty         string
	Category           string
	CountryISO3        string
	CityDefID          string
	StartingAge        int
	StartingCashUSD    kernel.Amount
	LockIronmanDefault bool
	DisableAutopilot   bool
	Objectives         []ScenarioObjectiveStatusDTO
	FailRules          []ScenarioFailRuleStatusDTO
}

// ScenarioProgressView summarizes the active run's scenario status and medal progression.
type ScenarioProgressView struct {
	Active          bool
	ScenarioID      string
	Title           string
	Summary         string
	Difficulty      string
	Status          string
	BestMedal       string
	FailReason      string
	VerifiedIronman bool
	Objectives      []ScenarioObjectiveStatusDTO
	FailRules       []ScenarioFailRuleStatusDTO
}

// initScenarioRuntime configures initial scenario conditions (citizenship/asylum, macro shock,
// and ScenarioRuntimeComponent) on the canonical modern:pool:scenario entity.
func (e *Engine) initScenarioRuntime(
	person *kernel.Entity,
	cc modern.CountryComponent,
	scDef modern.ScenarioDef,
	ironman bool,
) error {
	ws := e.State
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](person, e.Components, modern.CompPerson)
	if !okP {
		return nil
	}

	// Distinct citizenship / asylum arrival setup (e.g. refugee_to_founder: SYR national in DEU Berlin).
	if citISO := strings.ToUpper(strings.TrimSpace(scDef.Start.CitizenshipISO3)); citISO != "" && !strings.EqualFold(citISO, cc.ISO3) {
		pc.CitizenshipISO3s = []string{citISO}
		if citID, _, okCit := modern.ResolveCountryByISO(ws, e.Components, citISO); okCit {
			pc.CitizenshipCountryID = citID
		} else {
			pc.CitizenshipCountryID = 0
		}
		visaKind := strings.TrimSpace(scDef.Start.InitialVisaKind)
		if visaKind == "" {
			visaKind = modern.VisaAsylum
		}
		if visaKind == modern.VisaAsylum {
			pc.DocumentedStatePersecution = true
		}
		pc.ResidencyMonths = 0
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   cc.ISO3,
			Kind:          visaKind,
			WorkRight:     modern.WorkRightFull,
			GrantedAtTick: ws.Clock.Tick,
			ExpiresAtTick: ws.Clock.Tick + 60,
		})
		// Moderate starter host language fluency (~15.0 A1) so player must integrate.
		if langs := modern.CountryLanguageProfileForISO(cc.ISO3).PrimaryLangs; len(langs) > 0 && langs[0] != "" {
			if pc.LanguageFluencies == nil {
				pc.LanguageFluencies = make(map[string]float64)
			}
			pc.LanguageFluencies[langs[0]] = 15.0
		}
		if err := kernel.SetComponent(person, e.Components, modern.CompPerson, pc); err != nil {
			return err
		}
	}

	// Optional initial macro shock (e.g. high_fx_survivor energy shock).
	if sh := strings.TrimSpace(scDef.Start.InitialMacroShock); sh != "" {
		mrEnt, mr := modern.FindOrCreateMacroRegime(ws, e.Components)
		if mrEnt != nil {
			mr.ActiveShocks = append(mr.ActiveShocks, modern.ActiveMacroShock{
				ID:              "scenario_shock:" + scDef.ID,
				Kind:            sh,
				Severity:        0.75,
				StartTick:       ws.Clock.Tick,
				EndTick:         ws.Clock.Tick + 18,
				OriginCountryID: pc.ResidenceCountryID,
			})
			_ = kernel.SetComponent(mrEnt, e.Components, modern.CompMacroRegime, mr)
		}
	}

	initNW := modern.EstimateNetWorthUSD(ws, e.Components, person.ID)
	if initNW < 10_000 {
		initNW = 10_000
	}
	scEnt, _ := modern.FindOrCreateScenarioState(ws, e.Components)
	rt := modern.ScenarioRuntimeComponent{
		ScenarioID:        scDef.ID,
		Status:            modern.ScenarioStatusActive,
		StartedTick:       ws.Clock.Tick,
		VerifiedIronman:   ironman,
		InitialRealNWUSD:  initNW,
		OriginCountryISO3: cc.ISO3,
	}
	return kernel.SetComponent(scEnt, e.Components, modern.CompScenario, rt)
}

// evaluateScenarioProgress runs deterministically with zero RNG at the end of StepOneTick.
func (e *Engine) evaluateScenarioProgress(ctx *kernel.TickContext) {
	if e == nil || e.State == nil || e.Bundle == nil || ctx == nil {
		return
	}
	ws := e.State
	scEnt, rt, ok := modern.FindScenarioState(ws, e.Components)
	if !ok || rt.ScenarioID == "" || rt.Status == modern.ScenarioStatusFailed {
		return
	}
	scDef, okDef := e.Bundle.Scenarios[rt.ScenarioID]
	if !okDef {
		return
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return
	}
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !okP {
		return
	}

	dirty := false
	nowYear := ws.Clock.Year(ws.Clock.Tick)
	if pc.BankruptcyCount > 0 || pc.BankruptUntilTick > ws.Clock.Tick {
		rt.EverBankrupt = true
		dirty = true
	}
	if len(pc.CriminalRecord) > 0 || pc.LegalStatus == modern.LegalStatusIncarcerated {
		rt.EverConvicted = true
		dirty = true
	}
	if pc.CivicOffice != nil && pc.CivicOffice.IllicitFundsTaken > 0 {
		rt.EverIllicit = true
		dirty = true
	}
	if syn, okS, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, e.Components, modern.CompSyndicate); okS && syn.Rank > modern.SyndRankNone {
		rt.EverIllicit = true
		dirty = true
	}
	if rt.OriginCountryISO3 != "" && pc.ResidenceCountryID != 0 {
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			if resCC, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okC && !strings.EqualFold(resCC.ISO3, rt.OriginCountryISO3) {
				rt.EverEmigrated = true
				dirty = true
			}
		}
	}

	// Check whether any objective is a multi-generation dynasty goal (allows living heir succession on death).
	hasDynastyObj := false
	for _, obj := range scDef.Objectives {
		if obj.Kind == modern.ScenarioObjDynastyGen {
			hasDynastyObj = true
			break
		}
	}

	// Evaluate objectives (monotonic completion).
	reqTotal := 0
	reqDone := 0
	for _, obj := range scDef.Objectives {
		if obj.Required {
			reqTotal++
		}
		already := slices.Contains(rt.CompletedObjIDs, obj.ID)
		if !already && (obj.DeadlineYear == 0 || nowYear <= obj.DeadlineYear) {
			if e.checkScenarioObjectiveMet(actor, pc, rt, obj, nowYear) {
				rt.CompletedObjIDs = modern.AddUniqueString(rt.CompletedObjIDs, obj.ID)
				already = true
				dirty = true
				if obj.MedalTier != "" && modern.MedalRank(obj.MedalTier) > modern.MedalRank(rt.BestMedal) {
					rt.BestMedal = obj.MedalTier
				}
				if !slices.Contains(rt.NotifiedObjIDs, obj.ID) {
					rt.NotifiedObjIDs = modern.AddUniqueString(rt.NotifiedObjIDs, obj.ID)
					medalKey := "ui.scenario.medal_" + obj.MedalTier
					if obj.MedalTier == "" {
						medalKey = "ui.scenario.medal_bronze"
					}
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.scenario_medal", map[string]kernel.ParamValue{
						"Objective": kernel.RefParam(kernel.NewTextRef(obj.LabelKey, nil)),
						"Medal":     kernel.RefParam(kernel.NewTextRef(medalKey, nil)),
					}), nil)
				}
			}
		}
		if obj.Required && already {
			reqDone++
		}
	}

	// Evaluate failure rules ONLY while status is still active (once won, optional gold objectives can still unlock!).
	if rt.Status == modern.ScenarioStatusActive {
		if reqTotal > 0 && reqDone == reqTotal {
			rt.Status = modern.ScenarioStatusWon
			rt.ResolvedTick = ws.Clock.Tick
			if rt.BestMedal == "" {
				rt.BestMedal = modern.ScenarioMedalBronze
			}
			dirty = true
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.scenario_won", map[string]kernel.ParamValue{
				"Scenario": kernel.RefParam(kernel.NewTextRef(scDef.TitleKey, nil)),
				"Medal":    kernel.RefParam(kernel.NewTextRef("ui.scenario.medal_"+rt.BestMedal, nil)),
			}), nil)
		} else {
			for _, fr := range scDef.FailRules {
				if e.checkScenarioFailRuleBreached(actor, rt, fr, nowYear, hasDynastyObj) {
					rt.Status = modern.ScenarioStatusFailed
					rt.ResolvedTick = ws.Clock.Tick
					rt.FailReasonKey = fr.LabelKey
					dirty = true
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.scenario_failed", map[string]kernel.ParamValue{
						"Scenario": kernel.RefParam(kernel.NewTextRef(scDef.TitleKey, nil)),
						"Reason":   kernel.RefParam(kernel.NewTextRef(fr.LabelKey, nil)),
					}), nil)
					break
				}
			}
		}
	}

	if dirty && scEnt != nil {
		_ = kernel.SetComponent(scEnt, e.Components, modern.CompScenario, rt)
	}
}

func (e *Engine) checkScenarioObjectiveMet(
	actor *kernel.Entity,
	pc modern.PersonComponent,
	rt modern.ScenarioRuntimeComponent,
	obj modern.ScenarioObjectiveDef,
	nowYear int,
) bool {
	ws := e.State
	switch obj.Kind {
	case modern.ScenarioObjNetWorthUSD:
		return modern.EstimateNetWorthUSD(ws, e.Components, actor.ID) >= kernel.Amount(obj.TargetNum)
	case modern.ScenarioObjOwnBusinessEV:
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			bEnt := ws.Entities.Get(edge.To)
			if bEnt == nil || !bEnt.Alive || bEnt.Kind != kernel.KindBusiness {
				continue
			}
			fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, e.Components, modern.CompFirm)
			if !okF || !fc.PlayerOwned {
				continue
			}
			evLocal := max(fc.LastValuation, fc.MonthlyRevenue*36)
			evUSD := modern.ConvertCurrencyFX(ws, evLocal, fc.Currency, kernel.ReserveCurrency)
			if evUSD >= kernel.Amount(obj.TargetNum) {
				return true
			}
		}
		return false
	case modern.ScenarioObjTakePublicIPO:
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			bEnt := ws.Entities.Get(edge.To)
			if bEnt == nil || !bEnt.Alive || bEnt.Kind != kernel.KindBusiness {
				continue
			}
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, e.Components, modern.CompFirm); okF && fc.PublicMarketID != 0 {
				return true
			}
		}
		return false
	case modern.ScenarioObjCivicRung:
		return pc.CivicOffice != nil && pc.CivicOffice.Rung >= int(obj.TargetNum)
	case modern.ScenarioObjCitizenshipISO:
		citISO := ""
		if pc.CitizenshipCountryID != 0 {
			if cEnt := ws.Entities.Get(pc.CitizenshipCountryID); cEnt != nil {
				if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okC {
					citISO = cc.ISO3
				}
			}
		}
		return modern.HasCitizenship(pc, citISO, obj.TargetStr)
	case modern.ScenarioObjDynastyGen:
		return pc.DynastyGeneration >= int(obj.TargetNum)
	case modern.ScenarioObjDegreeTier:
		return slices.Contains(pc.Degrees, obj.TargetStr)
	case modern.ScenarioObjSurviveYear:
		return actor.Alive && nowYear >= int(obj.TargetNum)
	case modern.ScenarioObjSurviveAge:
		return actor.Alive && pc.AgeYears >= int(obj.TargetNum)
	case modern.ScenarioObjRealNWPreserve:
		mult := obj.TargetFloat
		if mult <= 0 {
			mult = 1.0
		}
		usCPI := modern.USCPIIndex(ws, e.Components)
		if usCPI <= 0 {
			usCPI = 1.0
		}
		realNW := float64(modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)) / usCPI
		return realNW >= float64(rt.InitialRealNWUSD)*mult
	case modern.ScenarioObjZeroCriminalHist:
		return !rt.EverConvicted && !rt.EverIllicit && len(pc.CriminalRecord) == 0
	case modern.ScenarioObjFamilyOffice:
		if pc.FamilyOfficeID == 0 {
			return false
		}
		foEnt := ws.Entities.Get(pc.FamilyOfficeID)
		return foEnt != nil && foEnt.Alive
	case modern.ScenarioObjSyndicateRank:
		syn, okS, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, e.Components, modern.CompSyndicate)
		return okS && int64(syn.Rank) >= obj.TargetNum
	case modern.ScenarioObjCareerRung:
		car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
		return okC && car.EmployerID != 0 && int64(car.Rung) >= obj.TargetNum
	case modern.ScenarioObjPropertiesOwned:
		var cnt int64
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			if pEnt := ws.Entities.Get(edge.To); pEnt != nil && pEnt.Alive && pEnt.Kind == kernel.KindProperty {
				cnt++
			}
		}
		return cnt >= obj.TargetNum
	case modern.ScenarioObjLanguagesFluent:
		var fluent int64
		for _, prof := range pc.LanguageFluencies {
			if prof >= 75 {
				fluent++
			}
		}
		return fluent >= obj.TargetNum
	case modern.ScenarioObjBucketCompleted:
		var done int64
		for _, g := range pc.BucketList {
			if g.Completed {
				done++
			}
		}
		return done >= obj.TargetNum
	default:
		return false
	}
}

func (e *Engine) checkScenarioFailRuleBreached(
	actor *kernel.Entity,
	rt modern.ScenarioRuntimeComponent,
	fr modern.ScenarioFailRuleDef,
	nowYear int,
	hasDynastyObj bool,
) bool {
	switch fr.Kind {
	case modern.ScenarioFailDeathBeforeWin:
		if actor.Alive {
			return false
		}
		if hasDynastyObj {
			for _, edge := range e.State.Graph.Outgoing(actor.ID, kernel.RelChild) {
				if ch := e.State.Entities.Get(edge.To); ch != nil && ch.Alive {
					return false
				}
			}
		}
		return true
	case modern.ScenarioFailBankruptcy:
		return rt.EverBankrupt
	case modern.ScenarioFailConviction:
		return rt.EverConvicted
	case modern.ScenarioFailIllicitAccepted:
		return rt.EverIllicit
	case modern.ScenarioFailEmigrated:
		return rt.EverEmigrated
	case modern.ScenarioFailDeadlineYear:
		return fr.TargetYear > 0 && nowYear > fr.TargetYear
	default:
		return false
	}
}

// QueryScenarios returns all curated scenarios from the loaded pack catalog in deterministic ID order.
func (e *Engine) QueryScenarios(lang string) []ScenarioSummaryView {
	if e == nil || e.Bundle == nil {
		return nil
	}
	defs := e.Bundle.ScenarioList()
	out := make([]ScenarioSummaryView, 0, len(defs))
	for _, sc := range defs {
		sv := ScenarioSummaryView{
			ID:                 sc.ID,
			Title:              e.RenderTextRef(lang, kernel.NewTextRef(sc.TitleKey, nil)),
			Summary:            e.RenderTextRef(lang, kernel.NewTextRef(sc.SummaryKey, nil)),
			Difficulty:         sc.Difficulty,
			Category:           sc.Category,
			CountryISO3:        sc.Start.CountryISO3,
			CityDefID:          sc.Start.CityDefID,
			StartingAge:        sc.Start.StartingAge,
			StartingCashUSD:    sc.Start.StartingCashUSD,
			LockIronmanDefault: sc.Start.LockIronmanDefault,
			DisableAutopilot:   sc.Start.DisableAutopilot,
		}
		for _, obj := range sc.Objectives {
			sv.Objectives = append(sv.Objectives, ScenarioObjectiveStatusDTO{
				ID:           obj.ID,
				Label:        e.RenderTextRef(lang, kernel.NewTextRef(obj.LabelKey, nil)),
				Required:     obj.Required,
				MedalTier:    obj.MedalTier,
				DeadlineYear: obj.DeadlineYear,
			})
		}
		for _, fr := range sc.FailRules {
			sv.FailRules = append(sv.FailRules, ScenarioFailRuleStatusDTO{
				ID:    fr.ID,
				Label: e.RenderTextRef(lang, kernel.NewTextRef(fr.LabelKey, nil)),
				Kind:  fr.Kind,
			})
		}
		out = append(out, sv)
	}
	return out
}

// QueryActiveScenario returns the current scenario progress view, or Active:false if not in a scenario.
func (e *Engine) QueryActiveScenario(lang string) ScenarioProgressView {
	if e == nil || e.State == nil || e.Bundle == nil {
		return ScenarioProgressView{}
	}
	_, rt, ok := modern.FindScenarioState(e.State, e.Components)
	if !ok || rt.ScenarioID == "" {
		return ScenarioProgressView{}
	}
	scDef, okDef := e.Bundle.Scenarios[rt.ScenarioID]
	if !okDef {
		return ScenarioProgressView{}
	}
	view := ScenarioProgressView{
		Active:          true,
		ScenarioID:      rt.ScenarioID,
		Title:           e.RenderTextRef(lang, kernel.NewTextRef(scDef.TitleKey, nil)),
		Summary:         e.RenderTextRef(lang, kernel.NewTextRef(scDef.SummaryKey, nil)),
		Difficulty:      scDef.Difficulty,
		Status:          rt.Status,
		BestMedal:       rt.BestMedal,
		VerifiedIronman: rt.VerifiedIronman,
	}
	if rt.FailReasonKey != "" {
		view.FailReason = e.RenderTextRef(lang, kernel.NewTextRef(rt.FailReasonKey, nil))
	}
	for _, obj := range scDef.Objectives {
		done := slices.Contains(rt.CompletedObjIDs, obj.ID)
		prog := "[ ]"
		if done {
			prog = "[x]"
		}
		view.Objectives = append(view.Objectives, ScenarioObjectiveStatusDTO{
			ID:           obj.ID,
			Label:        e.RenderTextRef(lang, kernel.NewTextRef(obj.LabelKey, nil)),
			Required:     obj.Required,
			MedalTier:    obj.MedalTier,
			Completed:    done,
			DeadlineYear: obj.DeadlineYear,
			ProgressText: prog,
		})
	}
	for _, fr := range scDef.FailRules {
		view.FailRules = append(view.FailRules, ScenarioFailRuleStatusDTO{
			ID:       fr.ID,
			Label:    e.RenderTextRef(lang, kernel.NewTextRef(fr.LabelKey, nil)),
			Kind:     fr.Kind,
			Breached: rt.Status == modern.ScenarioStatusFailed && rt.FailReasonKey == fr.LabelKey,
		})
	}
	return view
}

// isScenarioAutopilotDisabled reports whether the active scenario disables autopilot.
func (e *Engine) isScenarioAutopilotDisabled() bool {
	if e == nil || e.State == nil || e.Bundle == nil {
		return false
	}
	_, rt, ok := modern.FindScenarioState(e.State, e.Components)
	if !ok || rt.ScenarioID == "" {
		return false
	}
	if scDef, okDef := e.Bundle.Scenarios[rt.ScenarioID]; okDef {
		return scDef.Start.DisableAutopilot
	}
	return false
}

// BuildHallOfFameRecord extracts a permanent HallOfFameRecord snapshot for the current active actor.
func (e *Engine) BuildHallOfFameRecord(timelineID, outcome string) HallOfFameRecord {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return HallOfFameRecord{}
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return HallOfFameRecord{}
	}
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !okP {
		return HallOfFameRecord{}
	}
	birthISO := ""
	birthCityDef := ""
	if bCity := ws.Entities.Get(pc.BirthCityID); bCity != nil {
		birthCityDef = bCity.DefID
		if bc, okC, _ := kernel.GetComponent[modern.CityComponent](bCity, e.Components, modern.CompCity); okC {
			if bCtry := ws.Entities.Get(bc.CountryID); bCtry != nil {
				if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](bCtry, e.Components, modern.CompCountry); okCC {
					birthISO = cc.ISO3
				}
			}
		}
	}
	finalISO := ""
	finalCityDef := ""
	if rCity := ws.Entities.Get(pc.ResidenceCityID); rCity != nil {
		finalCityDef = rCity.DefID
	}
	if rCtry := ws.Entities.Get(pc.ResidenceCountryID); rCtry != nil {
		if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](rCtry, e.Components, modern.CompCountry); okCC {
			finalISO = cc.ISO3
		}
	}
	if birthISO == "" {
		birthISO = finalISO
	}

	finalNW := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)
	peakNW := finalNW
	peakEdu := actor.BaseStats["core:stat:education"]
	peakRep := actor.BaseStats["core:stat:reputation"]
	for _, pt := range pc.JournalHistory {
		if effNW := pt.EffectiveNetWorthUSD(); effNW > peakNW {
			peakNW = effNW
		}
		if pt.Education > peakEdu {
			peakEdu = pt.Education
		}
		if pt.Reputation > peakRep {
			peakRep = pt.Reputation
		}
	}
	peakCareer := ""
	totalWorkMonths := 0
	if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar {
		if car.CareerDefID != "" {
			peakCareer = car.CareerDefID
		}
		totalWorkMonths = car.TenureMonths
	}
	for _, exp := range pc.CareerHistory {
		totalWorkMonths += exp.TotalMonths
	}
	childrenCount := 0
	businessesFounded := 0
	if ws.Graph != nil {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
			if ws.Entities.Get(edge.To) != nil {
				childrenCount++
			}
		}
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			if bEnt := ws.Entities.Get(edge.To); bEnt != nil && bEnt.Kind == kernel.KindBusiness {
				businessesFounded++
			}
		}
	}
	countriesLived := len(pc.VisitedISO3s)
	if countriesLived < 1 {
		countriesLived = 1
	}
	// Capture up to 5 personal chronicle highlights as JSON string array (v2.3.0 S9).
	var highlights []string
	for i := len(ws.Chronicle) - 1; i >= 0 && len(highlights) < 5; i-- {
		ce := ws.Chronicle[i]
		if ce.WorldNews || (ce.ActorID != 0 && ce.ActorID != actor.ID) {
			continue
		}
		if txt := strings.TrimSpace(e.RenderTextRef("en", ce.Text)); txt != "" {
			highlights = append(highlights, fmt.Sprintf("%d: %s", ws.Clock.Year(ce.Tick), txt))
		}
	}
	highlightsJSON := "[]"
	if len(highlights) > 0 {
		if rawHL, jErr := json.Marshal(highlights); jErr == nil {
			highlightsJSON = string(rawHL)
		}
	}
	peakCivic := 0
	if pc.CivicOffice != nil {
		peakCivic = pc.CivicOffice.Rung
	}
	bDone := 0
	for _, b := range pc.BucketList {
		if b.Completed {
			bDone++
		}
	}
	scID := ""
	scMedal := ""
	verIron := ws.IronmanMode && pc.Mode != modern.LaunchModeCustomBirth
	if _, rt, okS := modern.FindScenarioState(ws, e.Components); okS && rt.ScenarioID != "" {
		scID = rt.ScenarioID
		scMedal = rt.BestMedal
		verIron = rt.VerifiedIronman
	}
	if timelineID == "" {
		timelineID = fmt.Sprintf("tl_%d", ws.Seed)
	}
	endYear := ws.Clock.Year(ws.Clock.Tick)
	birthYear := endYear - pc.AgeYears
	typ := modern.ComputeLiveTypology(ws, e.Components, actor.ID)
	return HallOfFameRecord{
		ID:                      fmt.Sprintf("hof_%s_%d", timelineID, actor.ID),
		TimelineID:              timelineID,
		ActorEntityID:           actor.ID,
		FullNameEN:              pc.FullNameEN,
		FullNameRU:              pc.FullNameRU,
		BirthCountryISO3:        birthISO,
		BirthCityDefID:          birthCityDef,
		FinalCountryISO3:        finalISO,
		FinalCityDefID:          finalCityDef,
		BirthYear:               birthYear,
		EndYear:                 endYear,
		AgeYears:                pc.AgeYears,
		Outcome:                 outcome,
		DeathCauseKey:           pc.DeathCauseKey,
		LaunchMode:              pc.Mode,
		QuickStartPreset:        pc.QuickStartPreset,
		ScenarioID:              scID,
		ScenarioMedal:           scMedal,
		IsIronman:               ws.IronmanMode,
		VerifiedIronman:         verIron,
		Seed:                    ws.Seed,
		DynastyGeneration:       max(pc.DynastyGeneration, 1),
		FinalNetWorthUSD:        finalNW,
		PeakNetWorthUSD:         peakNW,
		PeakCareerDefID:         peakCareer,
		PeakCivicRung:           peakCivic,
		BucketCompleted:         bDone,
		BucketTotal:             len(pc.BucketList),
		ChildrenCount:           childrenCount,
		CountriesLived:          countriesLived,
		BusinessesFounded:       businessesFounded,
		PeakEducation:           peakEdu,
		PeakReputation:          peakRep,
		TotalCharityUSD:         pc.TotalCharityDonatedUSD,
		TotalWorkMonths:         totalWorkMonths,
		AxisHorizon:             typ[modern.AxisHorizon],
		AxisVenture:             typ[modern.AxisVenture],
		AxisDevotion:            typ[modern.AxisDevotion],
		AxisPurpose:             typ[modern.AxisPurpose],
		ArchetypeID:             modern.ArchetypeCode(typ),
		ChronicleHighlightsJSON: highlightsJSON,
		WorldSnapshotTick:       ws.Clock.Tick,
	}
}
