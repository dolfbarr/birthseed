package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// Canonical v0.11.0 Health, Wellness, Leave & Pet command types.
const (
	CmdPreventiveScreening = "preventive_screening"
	CmdAttendTherapy       = "attend_therapy"
	CmdTakeVacation        = "take_vacation"
	CmdStartSabbatical     = "start_sabbatical"
	CmdEndSabbaticalEarly  = "end_sabbatical_early"
	CmdTakeMedicalLeave    = "take_medical_leave"
	CmdAdoptPet            = "adopt_pet"
	CmdToggleHRT           = "toggle_hrt"
)

const (
	screeningCooldownKey  = "health:screening"
	vacationCooldownKey   = "health:vacation"
	sabbaticalCooldownKey = "health:sabbatical"

	screeningBaseUSD  kernel.Amount = 18_000  // $180
	therapySessionUSD kernel.Amount = 14_000  // $140/mo
	hrtMonthlyBaseUSD kernel.Amount = 6_500   // $65/mo hormone replacement therapy
	vacationDomUSD    kernel.Amount = 65_000  // $650 domestic
	vacationAbrUSD    kernel.Amount = 220_000 // $2,200 abroad
	sabbaticalAbrUSD  kernel.Amount = 120_000 // $1,200 travel deposit if abroad
	vetEmergencyUSD   kernel.Amount = 120_000 // $1,200 full vet surgery
	vetBasicUSD       kernel.Amount = 25_000  // $250 basic care
	petCatchupUSD     kernel.Amount = 20_000  // $200 overdue supplies
)

type VacationPayload struct {
	Mode       string `json:"mode,omitempty"`        // domestic | abroad
	TargetISO3 string `json:"target_iso3,omitempty"` // destination country ISO3
	TripStyle  string `json:"trip_style,omitempty"`  // budget | standard | luxury
	Companions string `json:"companions,omitempty"`  // solo | partner | family
}

type SabbaticalPayload struct {
	Months     int    `json:"months,omitempty"` // 3, 6, or 12
	Abroad     bool   `json:"abroad,omitempty"`
	TargetISO3 string `json:"target_iso3,omitempty"` // v2.17.0 G2: target destination ISO3 for sabbatical immersion & vacation-home synergy
}

type MedicalLeavePayload struct {
	Months int `json:"months,omitempty"` // 1..6
}

type AdoptPetPayload struct {
	Species string `json:"species,omitempty"` // dog | cat | bird | small_pet | horse
	Origin  string `json:"origin,omitempty"`  // shelter | breeder
}

func (e *Engine) registerHealthCommands() {
	e.RegisterCommand(CmdPreventiveScreening, &preventiveScreeningHandler{eng: e})
	e.RegisterCommand(CmdAttendTherapy, &attendTherapyHandler{eng: e})
	e.RegisterCommand(CmdTakeVacation, &takeVacationHandler{eng: e})
	e.RegisterCommand(CmdStartSabbatical, &startSabbaticalHandler{eng: e})
	e.RegisterCommand(CmdEndSabbaticalEarly, &endSabbaticalEarlyHandler{eng: e})
	e.RegisterCommand(CmdTakeMedicalLeave, &takeMedicalLeaveHandler{eng: e})
	e.RegisterCommand(CmdAdoptPet, &adoptPetHandler{eng: e})
	e.RegisterCommand(CmdTrainPet, &trainPetHandler{eng: e})
	e.RegisterCommand(CmdToggleHRT, &toggleHRTHandler{eng: e})
}

// reconcileCountriesForHealthOnLoad backfills v0.11.0 healthcare/morbidity metadata
// onto legacy snapshots deterministically when missing on active or SimLOD countries.
func (e *Engine) reconcileCountriesForHealthOnLoad(simVersion string) {
	if e == nil || e.State == nil || e.State.Entities == nil {
		return
	}
	forceLegacy := kernel.SemVerLess(simVersion, "0.11.0")
	ws := e.State
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(cid)
		if ent == nil {
			continue
		}
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, e.Components, modern.CompCountry)
		if !ok {
			continue
		}
		if forceLegacy || cc.HealthcareRegime == "" || cc.PaidSickTier == "" || cc.IllnessRiskMult <= 0 {
			prof := modern.HealthProfileForISO(cc.ISO3, cc.Region, cc.GDPPerCapitaUSD, cc.LifeExpectancy)
			if cc.Region == "" {
				cc.Region = prof.Region
			}
			if cc.IllnessRiskMult <= 0 {
				cc.IllnessRiskMult = prof.IllnessRiskMult
			}
			if cc.HealthcareRegime == "" {
				cc.HealthcareRegime = prof.Regime
			}
			if cc.HealthcareOOPShare <= 0 {
				cc.HealthcareOOPShare = prof.OOPShare
			}
			if cc.PaidSickTier == "" {
				cc.PaidSickTier = prof.PaidSickTier
			}
			if cc.TobaccoPrev <= 0 {
				cc.TobaccoPrev = prof.TobaccoPrev
			}
			if cc.AUDPrev <= 0 {
				cc.AUDPrev = prof.AUDPrev
			}
			_ = kernel.SetComponent(ent, e.Components, modern.CompCountry, cc)
		}
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPool) {
		ent := ws.Entities.Get(pid)
		if ent == nil || ent.DefID != "modern:simlod_world" {
			continue
		}
		lod, ok, _ := kernel.GetComponent[modern.SimLODComponent](ent, e.Components, modern.CompSimLOD)
		if !ok {
			continue
		}
		changed := false
		for i := range lod.Countries {
			c := &lod.Countries[i]
			if forceLegacy || c.HealthcareRegime == "" || c.PaidSickTier == "" || c.IllnessRiskMult <= 0 {
				prof := modern.HealthProfileForISO(c.ISO3, c.Region, c.GDPPerCapitaUSD, c.LifeExpectancy)
				if c.Region == "" {
					c.Region = prof.Region
				}
				if c.IllnessRiskMult <= 0 {
					c.IllnessRiskMult = prof.IllnessRiskMult
				}
				if c.HealthcareRegime == "" {
					c.HealthcareRegime = prof.Regime
				}
				if c.HealthcareOOPShare <= 0 {
					c.HealthcareOOPShare = prof.OOPShare
				}
				if c.PaidSickTier == "" {
					c.PaidSickTier = prof.PaidSickTier
				}
				if c.TobaccoPrev <= 0 {
					c.TobaccoPrev = prof.TobaccoPrev
				}
				if c.AUDPrev <= 0 {
					c.AUDPrev = prof.AUDPrev
				}
				changed = true
			}
		}
		if changed {
			_ = kernel.SetComponent(ent, e.Components, modern.CompSimLOD, lod)
		}
	}
}

func remainingCooldown(pc modern.PersonComponent, key string, tick kernel.Tick) kernel.Tick {
	if pc.CommandCooldowns == nil {
		return 0
	}
	until, ok := pc.CommandCooldowns[key]
	if !ok || until <= tick {
		return 0
	}
	return until - tick
}

func (e *Engine) actorHealthServiceCost(ws *kernel.WorldState, actor *kernel.Entity, city *modern.CityComponent, cc *modern.CountryComponent, baseUSD kernel.Amount, applyOOP bool) (kernel.Amount, float64) {
	prof := modern.HealthProfileFor(*cc)
	agg := e.itemAggregateEffects(ws, actor.ID)
	oopFrac := 1.0
	if applyOOP {
		car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
		oopFrac = modern.EffectiveMedicalOOPFraction(prof, agg, hasCar && car.EmployerID != 0, false)
	}
	return modern.ComputeHealthServiceCostLocal(ws, e.Components, city, cc, baseUSD, oopFrac), oopFrac
}

// --- 1. Preventive Screening ---

type screeningPlan struct {
	ActorID       kernel.EntityID
	HHPoolID      kernel.EntityID
	Currency      kernel.ResourceID
	CostLocal     kernel.Amount
	DiagnosedCnt  int
	FirstDiagKind string
}

type preventiveScreeningHandler struct{ eng *Engine }

func (h *preventiveScreeningHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "screening available from age 18"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	if rem := remainingCooldown(pc, screeningCooldownKey, state.Clock.Tick); rem > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(rem), Detail: "screening cooldown active"}
	}
	costLocal, _ := h.eng.actorHealthServiceCost(state, actor, &city, &cc, screeningBaseUSD, true)
	if costLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: costLocal, RequiredCcy: cc.Currency,
			Detail: "insufficient cash for preventive screening",
		}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	diagCount := 0
	firstDiag := ""
	for _, c := range hc.Chronics {
		if c.Stage == "undiagnosed" {
			diagCount++
			if firstDiag == "" {
				firstDiag = c.Kind
			}
		}
	}
	deltas := []PlanDelta{{
		Label:  kernel.NewTextRef("modern.delta.screening", nil),
		Before: "0m",
		After:  "12m",
		Delta:  fmt.Sprintf("12m shield / -%s", h.eng.FormatDisplayMoney(costLocal, cc.Currency)),
	}}
	if costLocal > 0 {
		bal := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal-costLocal, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
		})
	}
	return ActionPlan{
		CommandType:      CmdPreventiveScreening,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: screeningPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			CostLocal: costLocal, DiagnosedCnt: diagCount, FirstDiagKind: firstDiag,
		},
	}, nil
}

func (h *preventiveScreeningHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(screeningPlan)
	if !ok {
		return fmt.Errorf("%w: invalid screening plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	if p.CostLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, 1_000_000_000, "health:screening"); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if pc.CommandCooldowns == nil {
		pc.CommandCooldowns = make(map[string]kernel.Tick)
	}
	pc.CommandCooldowns[screeningCooldownKey] = ws.Clock.Tick + 12
	_ = kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)

	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	hc.LastScreeningTick = ws.Clock.Tick
	hc.MorbidityDamperUntilTick = ws.Clock.Tick + 12
	diagnosedAny := ""
	for i := range hc.Chronics {
		if hc.Chronics[i].Stage == "undiagnosed" {
			if modern.IsMentalHealthKind(hc.Chronics[i].Kind) && hc.Chronics[i].Kind != modern.MHKindLegacy {
				hc.Chronics[i].Stage = "uncontrolled"
			} else {
				hc.Chronics[i].Stage = "managed"
			}
			hc.Chronics[i].DiagnosedAtTick = ws.Clock.Tick
			if diagnosedAny == "" {
				diagnosedAny = hc.Chronics[i].Kind
			}
		}
	}
	hc.ChronicBioAgeYears = modern.RecomputeChronicBioAge(hc.Chronics)
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc); err != nil {
		return err
	}
	if diagnosedAny != "" {
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.screening_diagnosed", map[string]kernel.ParamValue{
			"Condition": kernel.RefParam(kernel.NewTextRef("modern.health.chronic."+diagnosedAny, nil)),
		}), nil)
	} else {
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.screening_clear", map[string]kernel.ParamValue{
			"Months": kernel.IntParam(12),
		}), nil)
	}
	return nil
}

// --- 2. Attend Therapy (0m Toggle) ---

type therapyPlan struct {
	ActorID   kernel.EntityID
	HHPoolID  kernel.EntityID
	Currency  kernel.ResourceID
	Enable    bool
	CostLocal kernel.Amount
}

type attendTherapyHandler struct{ eng *Engine }

func (h *attendTherapyHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 16 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 16, Detail: "therapy available from age 16"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	nextEnable := !hc.TherapyActive
	var costLocal kernel.Amount
	if nextEnable {
		costLocal, _ = h.eng.actorHealthServiceCost(state, actor, &city, &cc, therapySessionUSD, true)
		if costLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusNeedCash, RequiredMinor: costLocal, RequiredCcy: cc.Currency,
				Detail: "insufficient cash to begin therapy",
			}
		}
	}
	beforeStr, afterStr := "Off", "On"
	if !nextEnable {
		beforeStr, afterStr = "On", "Off"
	}
	deltaStr := "Pause"
	if nextEnable {
		deltaStr = fmt.Sprintf("+4 Load / -%s/mo", h.eng.FormatDisplayMoney(costLocal, cc.Currency))
	}
	return ActionPlan{
		CommandType: CmdAttendTherapy,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.therapy", nil),
			Before: beforeStr,
			After:  afterStr,
			Delta:  deltaStr,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: therapyPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			Enable: nextEnable, CostLocal: costLocal,
		},
	}, nil
}

func (h *attendTherapyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(therapyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid therapy plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if p.Enable {
		if p.CostLocal > 0 && p.HHPoolID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, 1_000_000_000, "health:therapy_start"); err != nil {
				return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
			}
		}
		hc.TherapyActive = true
		hc.TherapyStreakMonths++
		pc.TherapyBufferUntilTick = ws.Clock.Tick + 2
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc)
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.therapy_started", map[string]kernel.ParamValue{
			"Cost": kernel.MoneyValParam(p.CostLocal, p.Currency),
		}), nil)
	} else {
		hc.TherapyActive = false
		hc.TherapyStreakMonths = 0
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc)
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.therapy_stopped", nil), nil)
	}
	return nil
}

// --- 3. Take Vacation ---

type vacationPlan struct {
	ActorID         kernel.EntityID
	HHPoolID        kernel.EntityID
	Currency        kernel.ResourceID
	Mode            string
	TargetISO3      string
	TargetNameRef   kernel.TextRef
	TripStyle       string
	Companions      string
	CostLocal       kernel.Amount
	HasVacationHome bool
	VisaRequired    bool
}

type takeVacationHandler struct{ eng *Engine }

func (h *takeVacationHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p VacationPayload
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &p)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "vacation command available from age 18"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	if rem := remainingCooldown(pc, vacationCooldownKey, state.Clock.Tick); rem > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(rem), Detail: "vacation cooldown active"}
	}

	targetISO3 := strings.ToUpper(strings.TrimSpace(p.TargetISO3))
	isDomestic := true
	mode := "domestic"
	var targetCC *modern.CountryComponent
	var targetNameRef kernel.TextRef
	if targetISO3 != "" {
		found := false
		for _, cid := range state.Entities.ByKind(kernel.KindCountry) {
			cEnt := state.Entities.Get(cid)
			if cEnt == nil {
				continue
			}
			if tc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry); okC && strings.EqualFold(tc.ISO3, targetISO3) {
				targetISO3 = strings.ToUpper(tc.ISO3)
				tcCopy := tc
				targetCC = &tcCopy
				targetNameRef = cEnt.NameRef
				found = true
				break
			}
		}
		if !found {
			return ActionPlan{}, fmt.Errorf("%w: unknown destination country %q", ErrInvalidCommand, p.TargetISO3)
		}
		isDomestic = strings.EqualFold(targetISO3, cc.ISO3)
		if !isDomestic {
			mode = "abroad"
		}
	} else if strings.EqualFold(p.Mode, "abroad") {
		isDomestic = false
		mode = "abroad"
	}

	style := modern.NormalizeTripStyle(p.TripStyle)
	companions := modern.NormalizeTripCompanions(p.Companions)

	hasVacHome := false
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if pEnt := state.Entities.Get(edge.To); pEnt != nil && pEnt.Alive && pEnt.Kind == kernel.KindProperty {
			if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, h.eng.Components, modern.CompProperty); okP && modern.NormalizePropertyUseMode(prop) == modern.PropUseVacation {
				if targetISO3 == "" {
					hasVacHome = true
					break
				}
				// v2.17.0 G2: Match PropUseVacation cost discounts strictly to owned vacation properties in TargetISO3.
				if pCityEnt := state.Entities.Get(prop.CityID); pCityEnt != nil {
					if pCity, okPC, _ := kernel.GetComponent[modern.CityComponent](pCityEnt, h.eng.Components, modern.CompCity); okPC {
						if strings.EqualFold(resolveCountryISO3(state, h.eng.Components, pCity.CountryID), targetISO3) {
							hasVacHome = true
							break
						}
					}
				}
			}
		}
	}
	baseUSD := modern.ComputeDestinationTripUSD(isDomestic, style, companions, hasVacHome)
	visaReq := false
	if !isDomestic && targetCC != nil {
		citISO := resolveCountryISO3(state, h.eng.Components, pc.CitizenshipCountryID)
		cits := modern.EffectiveCitizenships(pc, citISO)
		needsVisa, visaFeeUSD, blocked := modern.RequiresTouristVisa(cits, targetISO3, targetCC.GDPPerCapitaUSD)
		if blocked {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "Entry Restricted", PrereqTextRU: "Въезд ограничен",
				Detail: "tourist travel blocked for destination",
			}
		}
		if needsVisa {
			visaReq = true
			baseUSD += visaFeeUSD
		}
	}
	costLocal, _ := h.eng.actorHealthServiceCost(state, actor, &city, &cc, baseUSD, false)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: costLocal, RequiredCcy: cc.Currency,
			Detail: "insufficient cash for vacation break",
		}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdTakeVacation,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.vacation", nil),
				Before: fmt.Sprintf("Stress %.0f", actor.BaseStats["core:stat:stress"]),
				After:  fmt.Sprintf("Recovered (-%s)", h.eng.FormatDisplayMoney(costLocal, cc.Currency)),
				Delta:  mode,
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal-costLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: vacationPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			Mode: mode, TargetISO3: targetISO3, TargetNameRef: targetNameRef,
			TripStyle: style, Companions: companions,
			CostLocal: costLocal, HasVacationHome: hasVacHome, VisaRequired: visaReq,
		},
	}, nil
}

func (h *takeVacationHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(vacationPlan)
	if !ok {
		return fmt.Errorf("%w: invalid vacation plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	if p.CostLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, 1_000_000_000, "health:vacation"); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if pc.CommandCooldowns == nil {
		pc.CommandCooldowns = make(map[string]kernel.Tick)
	}
	pc.CommandCooldowns[vacationCooldownKey] = ws.Clock.Tick + 6
	pc.TripsTaken++
	if p.TargetISO3 != "" && !slices.Contains(pc.VisitedISO3s, p.TargetISO3) {
		pc.VisitedISO3s = append(pc.VisitedISO3s, p.TargetISO3)
	}
	_ = kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)

	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	hc.LastVacationTick = ws.Clock.Tick
	_ = kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc)

	switch p.Companions {
	case modern.TripCompPartner:
		for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
			adjustRelKindStrength(ws, actor.ID, rk, 4)
		}
	case modern.TripCompFamily:
		for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelChild, kernel.RelParent} {
			adjustRelKindStrength(ws, actor.ID, rk, 3)
		}
	case "friends":
		adjustRelKindStrength(ws, actor.ID, kernel.RelFriend, 3)
	}

	shock := modern.TripReliefShock(p.TripStyle, p.HasVacationHome)
	shock.ID = "vacation_" + p.Mode
	shock.Channel = "vacation"
	shock.Source = kernel.NewTextRef("modern.delta.vacation", nil)
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventReliefShock,
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextEventSeq(),
		SourceID: p.ActorID,
		Payload: modern.ReliefShockPayload{
			PersonID: p.ActorID,
			Key:      "vacation_" + p.Mode,
			Shock:    shock,
		},
	})
	if p.TargetISO3 != "" {
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.vacation_dest", map[string]kernel.ParamValue{
			"Country": kernel.RefParam(p.TargetNameRef),
			"Style":   kernel.RefParam(kernel.NewTextRef("modern.trip.style."+p.TripStyle, nil)),
			"Cost":    kernel.MoneyValParam(p.CostLocal, p.Currency),
		}), nil)
	} else {
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.vacation", map[string]kernel.ParamValue{
			"Mode": kernel.StrParam(p.Mode),
			"Cost": kernel.MoneyValParam(p.CostLocal, p.Currency),
		}), nil)
	}
	return nil
}

// --- 4. Start Sabbatical ---

type sabbaticalPlan struct {
	ActorID         kernel.EntityID
	HHPoolID        kernel.EntityID
	Currency        kernel.ResourceID
	Months          int
	Abroad          bool
	TargetISO3      string
	HasVacationHome bool
	CostLocal       kernel.Amount
}

type startSabbaticalHandler struct{ eng *Engine }

func (h *startSabbaticalHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SabbaticalPayload
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &p)
	}
	months := 3
	if p.Months == 6 || p.Months == 12 {
		months = p.Months
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	if !hasCar || car.EmployerID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Employed Only", PrereqTextRU: "Нужна работа", Detail: "requires active employment"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	if hc.SabbaticalUntilTick > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, PrereqTextEN: "On Sabbatical", PrereqTextRU: "В саббатикале", Detail: "already on sabbatical"}
	}
	remSab := remainingCooldown(pc, sabbaticalCooldownKey, state.Clock.Tick)
	if hc.LastSabbaticalEndTick > 0 && state.Clock.Tick < hc.LastSabbaticalEndTick+24 {
		if r := hc.LastSabbaticalEndTick + 24 - state.Clock.Tick; r > remSab {
			remSab = r
		}
	}
	if remSab > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(remSab), Detail: "sabbatical cooldown active"}
	}
	targetISO := strings.ToUpper(strings.TrimSpace(p.TargetISO3))
	abroad := p.Abroad
	hasVacHome := false
	if targetISO != "" {
		tgt, okTgt := h.eng.resolveTargetCountrySnapshot(state, targetISO)
		if !okTgt {
			return ActionPlan{}, fmt.Errorf("%w: unknown sabbatical destination %q", ErrInvalidCommand, p.TargetISO3)
		}
		if !strings.EqualFold(targetISO, cc.ISO3) {
			abroad = true
			if modern.ActiveRuleset(h.eng.Bundle).IsSanctionedHardBan(targetISO) || tgt.SanctionRisk >= 0.85 {
				return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "sabbatical destination restricted"}
			}
		}
		for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			if pEnt := state.Entities.Get(edge.To); pEnt != nil && pEnt.Alive && pEnt.Kind == kernel.KindProperty {
				if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, h.eng.Components, modern.CompProperty); okP && modern.NormalizePropertyUseMode(prop) == modern.PropUseVacation {
					if pCityEnt := state.Entities.Get(prop.CityID); pCityEnt != nil {
						if pCity, okPC, _ := kernel.GetComponent[modern.CityComponent](pCityEnt, h.eng.Components, modern.CompCity); okPC {
							if strings.EqualFold(resolveCountryISO3(state, h.eng.Components, pCity.CountryID), targetISO) {
								hasVacHome = true
								break
							}
						}
					}
				}
			}
		}
	}
	var costLocal kernel.Amount
	if abroad {
		baseUSD := sabbaticalAbrUSD
		if hasVacHome {
			baseUSD = (baseUSD * 55) / 100
		}
		costLocal, _ = h.eng.actorHealthServiceCost(state, actor, &city, &cc, baseUSD, false)
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusNeedCash, RequiredMinor: costLocal, RequiredCcy: cc.Currency,
				Detail: "insufficient cash for abroad sabbatical",
			}
		}
	}
	return ActionPlan{
		CommandType: CmdStartSabbatical,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.sabbatical", nil),
			Before: "Working",
			After:  fmt.Sprintf("%dm (%s pay, perf frozen)", months, h.eng.FormatDisplayMoney(0, cc.Currency)),
			Delta:  fmt.Sprintf("%dm unpaid leave", months),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: sabbaticalPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			Months: months, Abroad: abroad, TargetISO3: targetISO, HasVacationHome: hasVacHome, CostLocal: costLocal,
		},
	}, nil
}

func (h *startSabbaticalHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sabbaticalPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sabbatical plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	if p.CostLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, 1_000_000_000, "health:sabbatical"); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	hc.SabbaticalStartedTick = ws.Clock.Tick
	hc.SabbaticalUntilTick = ws.Clock.Tick + kernel.Tick(p.Months)
	hc.SabbaticalAbroad = p.Abroad
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc); err != nil {
		return err
	}
	if p.TargetISO3 != "" {
		if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson); okP {
			curISO := h.eng.countryISO3For(ws, pc.ResidenceCountryID, pc.CitizenshipCountryID)
			if p.Abroad && !strings.EqualFold(p.TargetISO3, curISO) {
				if destCountryID, destCityID, okDest := h.eng.resolveAndPromoteCountryCity(ws, p.TargetISO3); okDest && destCountryID != 0 && destCityID != 0 {
					pc.ResidenceCountryID = destCountryID
					pc.ResidenceCityID = destCityID
					pc.ResidencyMonths = 0
					pc.SettledMonthsInCity = 0
					modern.RecordRecentMove(&pc, ws.Clock.Tick)
					clearOtherPrimaryResidences(ws, h.eng.Components, actor.ID, 0, destCityID)
				}
			}
			if !slices.Contains(pc.VisitedISO3s, p.TargetISO3) {
				pc.VisitedISO3s = append(pc.VisitedISO3s, p.TargetISO3)
			}
			profLang := modern.CountryLanguageProfileForISO(p.TargetISO3)
			if len(profLang.PrimaryLangs) > 0 {
				hl := profLang.PrimaryLangs[0]
				if pc.LanguageFluencies == nil {
					pc.LanguageFluencies = make(map[string]float64)
				}
				nextF := clampFloat(pc.LanguageFluencies[hl]+float64(p.Months)*1.5, 0, 100)
				pc.LanguageFluencies[hl] = nextF
				modern.RecordB2Achieved(&pc, hl, nextF)
			}
			modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
				ID: fmt.Sprintf("sabbatical_%s_%d", p.TargetISO3, ws.Clock.Tick), Kind: modern.AnchorKindMigration,
				Tick: ws.Clock.Tick, AgeYears: pc.AgeYears, CityID: pc.ResidenceCityID,
				Tag: "sabbatical:" + p.TargetISO3, Weight: 2,
			})
			_ = kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
		}
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.sabbatical_dest_started", map[string]kernel.ParamValue{
			"Months":  kernel.IntParam(int64(p.Months)),
			"Country": kernel.StrParam(p.TargetISO3),
		}), nil)
		return nil
	}
	ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.sabbatical_started", map[string]kernel.ParamValue{
		"Months": kernel.IntParam(int64(p.Months)),
	}), nil)
	return nil
}

// --- 5. End Sabbatical Early (0m) ---

type endSabbaticalEarlyHandler struct{ eng *Engine }

func (h *endSabbaticalEarlyHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	if hc.SabbaticalUntilTick <= state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Not on Sabbatical", PrereqTextRU: "Нет саббатикала", Detail: "no active sabbatical"}
	}
	rem := hc.SabbaticalUntilTick - state.Clock.Tick
	return ActionPlan{
		CommandType: CmdEndSabbaticalEarly,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.sabbatical", nil),
			Before: fmt.Sprintf("%dm remaining", rem),
			After:  "Active Duty",
			Delta:  "Resume salary",
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: actor.ID,
	}, nil
}

func (h *endSabbaticalEarlyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	pid, ok := plan.InternalData.(kernel.EntityID)
	if !ok {
		return fmt.Errorf("%w: invalid end-sabbatical plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(pid)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	hc.SabbaticalUntilTick = 0
	hc.SabbaticalStartedTick = 0
	hc.SabbaticalAbroad = false
	hc.LastSabbaticalEndTick = ws.Clock.Tick
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc); err != nil {
		return err
	}
	if pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson); hasPC {
		if pc.CommandCooldowns == nil {
			pc.CommandCooldowns = make(map[string]kernel.Tick)
		}
		pc.CommandCooldowns[sabbaticalCooldownKey] = ws.Clock.Tick + 24
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
	}
	ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.sabbatical_ended", nil), nil)
	return nil
}

// --- 6. Take Medical Leave ---

type medicalLeavePlan struct {
	ActorID  kernel.EntityID
	Months   int
	PayRatio float64
}

type takeMedicalLeaveHandler struct{ eng *Engine }

func hasEligibleMedicalCondition(hc modern.HealthComponent) (bool, int) {
	if hc.Acute != nil {
		return true, maxIntSim(1, hc.Acute.MonthsLeft)
	}
	if hc.Injury != nil {
		return true, maxIntSim(1, hc.Injury.MonthsLeft)
	}
	for _, c := range hc.Chronics {
		if c.Stage == "uncontrolled" {
			return true, 2
		}
	}
	return false, 0
}

func (h *takeMedicalLeaveHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p MedicalLeavePayload
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &p)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	if !hasCar || car.EmployerID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Employed Only", PrereqTextRU: "Нужна работа", Detail: "requires active employment"}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	if hc.MedicalLeaveUntilTick > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, PrereqTextEN: "On Leave", PrereqTextRU: "Уже на больничном", Detail: "medical leave already active"}
	}
	eligible, recMonths := hasEligibleMedicalCondition(hc)
	if !eligible {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked, PrereqTextEN: "Needs Illness/Injury", PrereqTextRU: "Нужна болезнь/травма",
			Detail: "requires active acute illness, injury, or uncontrolled chronic condition",
		}
	}
	months := p.Months
	if months <= 0 {
		months = recMonths
	}
	if months < 1 {
		months = 1
	} else if months > 6 {
		months = 6
	}
	prof := modern.HealthProfileFor(cc)
	agg := h.eng.itemAggregateEffects(state, actor.ID)
	payRatio := modern.PaidSickRatio(prof.PaidSickTier, 1, true, agg.MedicalCostDiscount > 0)
	return ActionPlan{
		CommandType: CmdTakeMedicalLeave,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.medical_leave", nil),
			Before: "Working",
			After:  fmt.Sprintf("%dm (%.0f%% pay)", months, payRatio*100),
			Delta:  "Job & perf protected",
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: medicalLeavePlan{
			ActorID: actor.ID, Months: months, PayRatio: payRatio,
		},
	}, nil
}

func (h *takeMedicalLeaveHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(medicalLeavePlan)
	if !ok {
		return fmt.Errorf("%w: invalid medical leave plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	hc.MedicalLeaveStartedTick = ws.Clock.Tick
	hc.MedicalLeaveUntilTick = ws.Clock.Tick + kernel.Tick(p.Months)
	hc.MedicalLeavePayRatio = p.PayRatio
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc); err != nil {
		return err
	}
	ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.medical_leave_started", map[string]kernel.ParamValue{
		"Months": kernel.IntParam(int64(p.Months)),
		"PayPct": kernel.IntParam(int64(math.Round(p.PayRatio * 100))),
	}), nil)
	return nil
}

// --- 7. Adopt Companion Pet ---

type adoptPetPlan struct {
	ActorID   kernel.EntityID
	HHPoolID  kernel.EntityID
	Currency  kernel.ResourceID
	Species   string
	Origin    string
	FeeLocal  kernel.Amount
	PrevCount int
}

type adoptPetHandler struct{ eng *Engine }

func (h *adoptPetHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AdoptPetPayload
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &p)
	}
	species := strings.ToLower(strings.TrimSpace(p.Species))
	if species == "" {
		species = modern.PetSpeciesDog
	}
	if !modern.IsValidPetSpecies(species) {
		return ActionPlan{}, fmt.Errorf("%w: unsupported pet species %q", ErrInvalidCommand, p.Species)
	}
	origin := modern.PetOriginShelter
	if strings.EqualFold(strings.TrimSpace(p.Origin), modern.PetOriginBreeder) {
		origin = modern.PetOriginBreeder
	}
	spec := modern.PetSpeciesSpec(species)
	baseFeeUSD := spec.ShelterFeeUSD
	if origin == modern.PetOriginBreeder {
		baseFeeUSD = spec.BreederFeeUSD
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 16 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 16, Detail: "pet adoption available from age 16"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "unavailable while incarcerated"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	if pc.HousingMode == modern.HousingEmergency {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.pet_requires_stable_housing",
			Status: wire.ActionStatusBlocked,
			Detail: "pet adoption requires stable housing",
		}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	if len(hc.Pets) >= modern.MaxCompanionPets {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusCompleted,
			PrereqTextEN: fmt.Sprintf("Max %d Pets", modern.MaxCompanionPets),
			PrereqTextRU: fmt.Sprintf("Лимит %d питомцев", modern.MaxCompanionPets),
			Detail:       fmt.Sprintf("maximum %d companion pets reached", modern.MaxCompanionPets),
		}
	}
	feeLocal, _ := h.eng.actorHealthServiceCost(state, actor, &city, &cc, baseFeeUSD, false)
	if feeLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: feeLocal, RequiredCcy: cc.Currency,
			Detail: "insufficient cash for pet adoption fee",
		}
	}
	spEN := h.eng.RenderTextRef("en", kernel.NewTextRef("modern.pet.species."+species, nil))
	costStr := h.eng.FormatDisplayMoney(feeLocal, cc.Currency)
	return ActionPlan{
		CommandType: CmdAdoptPet,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.pet", nil),
			Before: fmt.Sprintf("%d/%d", len(hc.Pets), modern.MaxCompanionPets),
			After:  fmt.Sprintf("%d/%d (%s)", len(hc.Pets)+1, modern.MaxCompanionPets, spEN),
			AfterRef: textRefPtr("modern.preview.pet_count_species", map[string]kernel.ParamValue{
				"Count":   kernel.IntParam(int64(len(hc.Pets) + 1)),
				"Species": kernel.RefParam(kernel.NewTextRef("modern.pet.species."+species, nil)),
			}),
			Delta:    "+1 pet (-" + costStr + ")",
			DeltaRef: textRefPtr("modern.preview.plus_1_pet_cost", map[string]kernel.ParamValue{"Cost": kernel.StrParam(costStr)}),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: adoptPetPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			Species: species, Origin: origin, FeeLocal: feeLocal, PrevCount: len(hc.Pets),
		},
	}, nil
}

func (h *adoptPetHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(adoptPetPlan)
	if !ok {
		return fmt.Errorf("%w: invalid adopt pet plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	if p.FeeLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.FeeLocal, 1_000_000_000, "health:pet_adopt"); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	hc.PetSeq++
	rng := kernel.SplitRNG(ws.Seed, fmt.Sprintf("pet_adopt_%d", hc.PetSeq), p.ActorID, ws.Clock.Tick)
	nameIdx := rng.IntN(6)
	nameKey := fmt.Sprintf("modern.pet.name.%s.%d", p.Species, nameIdx)
	spec := modern.PetSpeciesSpec(p.Species)
	span := max(1, spec.MaxLifeMonths-spec.MinLifeMonths+1)
	lifespan := spec.MinLifeMonths + rng.IntN(span)
	breed, coat, startAgeMonths := modern.SamplePetAppearance(p.Species, p.Origin, rng)
	if startAgeMonths >= lifespan-12 && lifespan > 24 {
		startAgeMonths = lifespan - 18
	}
	rec := modern.PetRecord{
		ID:             fmt.Sprintf("pet_%d_%d", ws.Clock.Tick, hc.PetSeq),
		Species:        p.Species,
		NameKey:        nameKey,
		Breed:          breed,
		CoatColor:      coat,
		AgeMonths:      startAgeMonths,
		LifespanMonths: lifespan,
		Health:         95.0,
		AdoptedAtTick:  ws.Clock.Tick,
		Origin:         p.Origin,
	}
	hc.Pets = append(hc.Pets, rec)
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_adopted", map[string]kernel.ParamValue{
		"Species": kernel.RefParam(kernel.NewTextRef("modern.pet.species."+p.Species, nil)),
		"Name":    kernel.RefParam(kernel.NewTextRef(nameKey, nil)),
	}), nil)
	return nil
}

// --- 8. Programmatic Health & Pet Interrupt Resolution ---

func (e *Engine) healthInterruptCostLocal(ws *kernel.WorldState, actor *kernel.Entity, storyletID, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if ws == nil || actor == nil {
		return 0, "", 0
	}
	cityPtr, ccPtr, ok := e.resolveActorGeoPtrs(ws, actor)
	if !ok {
		return 0, "", 0
	}
	cc := *ccPtr
	var baseUSD kernel.Amount
	applyOOP := false
	switch storyletID {
	case modern.StoryletHealthAcuteSevere:
		switch choiceID {
		case "private_care":
			baseUSD, applyOOP = 240_000, false
		}
	case modern.StoryletHealthInjurySevere:
		switch choiceID {
		case "private_specialist":
			baseUSD, applyOOP = 260_000, false
		}
	case modern.StoryletPetVetEmergency:
		switch choiceID {
		case "pay_vet":
			baseUSD = vetEmergencyUSD
		case "basic_care":
			baseUSD = vetBasicUSD
		}
	case modern.StoryletPetCareWarning:
		if choiceID == "catch_up" {
			baseUSD = petCatchupUSD
		}
	case modern.StoryletPetMourningBeat:
		if choiceID == "hold_memorial" {
			baseUSD = 25_000
		}
	}
	if baseUSD <= 0 {
		return 0, cc.Currency, cc.HouseholdPoolID
	}
	costLocal, _ := e.actorHealthServiceCost(ws, actor, cityPtr, ccPtr, baseUSD, applyOOP)
	return costLocal, cc.Currency, cc.HouseholdPoolID
}

func (e *Engine) payHealthInterruptCost(ws *kernel.WorldState, actor *kernel.Entity, storyletID, choiceID string) {
	amt, ccy, poolID := e.healthInterruptCostLocal(ws, actor, storyletID, choiceID)
	if amt > 0 && poolID != 0 {
		_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, amt, 1_000_000_000, "storylet:"+storyletID)
	}
}

func (e *Engine) resolveHealthAcuteSevere(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	e.payHealthInterruptCost(ws, actor, modern.StoryletHealthAcuteSevere, choiceID)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	if hc.Acute != nil {
		switch choiceID {
		case "private_care":
			hc.Acute.TreatedTier = "private"
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+12, 0, 100)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-6, 0, 100)
		case "public_care":
			hc.Acute.TreatedTier = "public"
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+6, 0, 100)
		default: // endure
			hc.Acute.TreatedTier = "none"
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-8, 0, 100)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		}
		_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)
	}
}

func (e *Engine) resolveHealthInjurySevere(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	e.payHealthInterruptCost(ws, actor, modern.StoryletHealthInjurySevere, choiceID)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	switch choiceID {
	case "private_specialist":
		if hc.Injury != nil {
			hc.Injury.MonthsLeft = maxIntSim(1, hc.Injury.MonthsLeft-1)
			hc.Injury.EfficiencyPen = -0.15
		}
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+8, 0, 100)
	case "public_rehab":
		if hc.Injury != nil {
			hc.Injury.EfficiencyPen = -0.20
		}
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+4, 0, 100)
	default: // push_through
		hc.AcquiredMobilityImpaired = true
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-10, 0, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+8, 0, 100)
	}
	_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)
}

func targetPetIndex(pets []modern.PetRecord, intr kernel.PendingInterrupt) int {
	for i, pet := range pets {
		if pet.ID != "" && strings.Contains(intr.ID, pet.ID) {
			return i
		}
	}
	return 0
}

func (e *Engine) resolvePetVetEmergency(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	e.payHealthInterruptCost(ws, actor, modern.StoryletPetVetEmergency, choiceID)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	if len(hc.Pets) == 0 {
		return
	}
	idx := targetPetIndex(hc.Pets, intr)
	switch choiceID {
	case "pay_vet":
		hc.Pets[idx].Health = clampFloat(hc.Pets[idx].Health+25, 0, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4, 0, 100)
	case "basic_care":
		hc.Pets[idx].Health = clampFloat(hc.Pets[idx].Health+5, 0, 100)
	default: // rehome
		pet := hc.Pets[idx]
		hc.Pets = append(hc.Pets[:idx], hc.Pets[idx+1:]...)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_rehomed", map[string]kernel.ParamValue{
			"Name": kernel.RefParam(kernel.NewTextRef(pet.NameKey, nil)),
		}), nil)
	}
	_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)
}

func (e *Engine) resolvePetMourningBeat(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	e.payHealthInterruptCost(ws, actor, modern.StoryletPetMourningBeat, choiceID)
	switch choiceID {
	case "take_time":
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-8, 0, 100)
	case "hold_memorial":
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-10, 0, 100)
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
	default: // bury_in_work
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5, 0, 100)
	}
}

func (e *Engine) resolvePetCareWarning(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	e.payHealthInterruptCost(ws, actor, modern.StoryletPetCareWarning, choiceID)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	if len(hc.Pets) == 0 {
		return
	}
	idx := targetPetIndex(hc.Pets, intr)
	switch choiceID {
	case "catch_up":
		for i := range hc.Pets {
			hc.Pets[i].ShortfallMonths = 0
			hc.Pets[i].Health = clampFloat(hc.Pets[i].Health+12, 0, 100)
		}
	case "rehome_pet":
		pet := hc.Pets[idx]
		hc.Pets = append(hc.Pets[:idx], hc.Pets[idx+1:]...)
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_rehomed", map[string]kernel.ParamValue{
			"Name": kernel.RefParam(kernel.NewTextRef(pet.NameKey, nil)),
		}), nil)
	default: // defer
		hc.Pets[idx].Health = clampFloat(hc.Pets[idx].Health-10, 0, 100)
	}
	_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)
}

func (e *Engine) resolvePetLitter(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	if len(hc.Pets) == 0 {
		return
	}
	idx := targetPetIndex(hc.Pets, intr)
	parent := hc.Pets[idx]
	if choiceID == "keep_one" && len(hc.Pets) < modern.MaxCompanionPets {
		hc.PetSeq++
		rng := kernel.SplitRNG(ws.Seed, fmt.Sprintf("pet_litter_baby_%d", hc.PetSeq), actor.ID, ws.Clock.Tick)
		nameKey := fmt.Sprintf("modern.pet.name.%s.%d", parent.Species, rng.IntN(6))
		spec := modern.PetSpeciesSpec(parent.Species)
		span := max(1, spec.MaxLifeMonths-spec.MinLifeMonths+1)
		breed, coat, ageMo := modern.SamplePetAppearance(parent.Species, "litter", rng)
		if parent.Breed != "" {
			breed = parent.Breed
		}
		hc.Pets = append(hc.Pets, modern.PetRecord{
			ID:             fmt.Sprintf("pet_%d_%d", ws.Clock.Tick, hc.PetSeq),
			Species:        parent.Species,
			NameKey:        nameKey,
			Breed:          breed,
			CoatColor:      coat,
			AgeMonths:      ageMo,
			LifespanMonths: spec.MinLifeMonths + rng.IntN(span),
			Health:         98.0,
			AdoptedAtTick:  ws.Clock.Tick,
			Origin:         "litter",
		})
		_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-5, 0, 100)
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_litter_kept", map[string]kernel.ParamValue{
			"Name": kernel.RefParam(kernel.NewTextRef(nameKey, nil)),
		}), nil)
		return
	}
	actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+1, -100, 100)
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_litter_rehomed", nil), nil)
}

func (e *Engine) resolvePetLostSearch(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	if len(hc.Pets) == 0 {
		return
	}
	idx := targetPetIndex(hc.Pets, intr)
	pet := hc.Pets[idx]
	odds := 0.72
	if choiceID == "post_reward" {
		odds = 0.94
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
			if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
				if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okCC && cc.HouseholdPoolID != 0 {
					reward := e.ScaleUSD2026ToLocal(25_000, cc.Currency)
					_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, reward, 1_000_000_000, "health:pet_lost_reward")
				}
			}
		}
	}
	rng := kernel.SplitRNG(ws.Seed, "pet_lost_find_"+pet.ID, actor.ID, ws.Clock.Tick)
	nameParam := kernel.RefParam(kernel.NewTextRef(pet.NameKey, nil))
	if pet.CustomName != "" {
		nameParam = kernel.StrParam(pet.CustomName)
	}
	if rng.Float64() < odds {
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4, 0, 100)
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_found_safe", map[string]kernel.ParamValue{"Name": nameParam}), nil)
	} else {
		hc.Pets = append(hc.Pets[:idx], hc.Pets[idx+1:]...)
		_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+10, 0, 100)
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_lost_gone", map[string]kernel.ParamValue{"Name": nameParam}), nil)
	}
}

func (e *Engine) resolvePauseAndReflect(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return
	}
	if choiceID == "savor_and_star" {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			if ws.ChronSeqCounter > 0 && len(pc.StarredChronicleSeqs) < modern.MaxStarredChronicleSeqs && !slices.Contains(pc.StarredChronicleSeqs, ws.ChronSeqCounter) {
				pc.StarredChronicleSeqs = append(pc.StarredChronicleSeqs, ws.ChronSeqCounter)
				slices.Sort(pc.StarredChronicleSeqs)
				_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
			}
		}
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3, 0, 100)
	}
}

func (e *Engine) formatHealthInterruptEffects(lang, storyletID, choiceID string) string {
	ru := lang == "ru"
	switch storyletID {
	case modern.StoryletHealthAcuteSevere, modern.StoryletHealthInjurySevere,
		modern.StoryletPetVetEmergency, modern.StoryletPetMourningBeat, modern.StoryletPetCareWarning:
	default:
		return ""
	}
	actor := e.State.Entities.Get(e.State.ActiveActorID)
	amt, ccy, _ := e.healthInterruptCostLocal(e.State, actor, storyletID, choiceID)
	var parts []string
	if amt > 0 && ccy != "" {
		if ru {
			parts = append(parts, "Стоимость "+e.FormatDisplayMoney(amt, ccy))
		} else {
			parts = append(parts, "Cost "+e.FormatDisplayMoney(amt, ccy))
		}
	}
	switch storyletID {
	case modern.StoryletHealthAcuteSevere:
		switch choiceID {
		case "private_care":
			if ru {
				parts = append(parts, "Здоровье +12 · Стресс -6 · Частный стационар")
			} else {
				parts = append(parts, "Health +12 · Stress -6 · Private Treatment")
			}
		case "public_care":
			if ru {
				parts = append(parts, "Здоровье +6 · По полису")
			} else {
				parts = append(parts, "Health +6 · Public Care")
			}
		case "endure":
			if ru {
				parts = append(parts, "Здоровье -8 · Стресс +6 · Риск")
			} else {
				parts = append(parts, "Health -8 · Stress +6 · Risky")
			}
		}
	case modern.StoryletHealthInjurySevere:
		switch choiceID {
		case "private_specialist":
			if ru {
				parts = append(parts, "Здоровье +8 · Срок травмы -1 мес.")
			} else {
				parts = append(parts, "Health +8 · Faster Rehab (-1m)")
			}
		case "public_rehab":
			if ru {
				parts = append(parts, "Здоровье +4 · Реабилитация")
			} else {
				parts = append(parts, "Health +4 · Standard Rehab")
			}
		case "push_through":
			if ru {
				parts = append(parts, "Здоровье -10 · Стойкое ограничение подвижности")
			} else {
				parts = append(parts, "Health -10 · Risk Lasting Mobility Limitation")
			}
		}
	case modern.StoryletPetVetEmergency:
		switch choiceID {
		case "pay_vet":
			if ru {
				parts = append(parts, "Здоровье питомца +25 · Стресс -4")
			} else {
				parts = append(parts, "Pet Health +25 · Stress -4")
			}
		case "basic_care":
			if ru {
				parts = append(parts, "Здоровье питомца +5")
			} else {
				parts = append(parts, "Pet Health +5")
			}
		case "rehome":
			if ru {
				parts = append(parts, "Пристроить питомца · Стресс +6")
			} else {
				parts = append(parts, "Surrender Pet · Stress +6")
			}
		}
	case modern.StoryletPetMourningBeat:
		switch choiceID {
		case "take_time":
			if ru {
				parts = append(parts, "Стресс -8")
			} else {
				parts = append(parts, "Stress -8")
			}
		case "hold_memorial":
			if ru {
				parts = append(parts, "Стресс -10 · Репутация +2")
			} else {
				parts = append(parts, "Stress -10 · Reputation +2")
			}
		case "bury_in_work":
			if ru {
				parts = append(parts, "Стресс +5")
			} else {
				parts = append(parts, "Stress +5")
			}
		}
	case modern.StoryletPetCareWarning:
		switch choiceID {
		case "catch_up":
			if ru {
				parts = append(parts, "Погасить долг · Здоровье питомца +12")
			} else {
				parts = append(parts, "Clear Arrears · Pet Health +12")
			}
		case "rehome_pet":
			if ru {
				parts = append(parts, "Пристроить питомца в семью")
			} else {
				parts = append(parts, "Rehome Pet")
			}
		case "defer":
			if ru {
				parts = append(parts, "Здоровье питомца -10")
			} else {
				parts = append(parts, "Pet Health -10")
			}
		}
	}
	return strings.Join(parts, " · ")
}

// ToggleHRTPayload toggles monthly clinical Hormone Replacement Therapy (HRT) for post-menopausal characters (v2.16.0 F2).
type ToggleHRTPayload struct{}

type hrtPlan struct {
	ActorID   kernel.EntityID
	HHPoolID  kernel.EntityID
	Currency  kernel.ResourceID
	Enable    bool
	CostLocal kernel.Amount
}

type toggleHRTHandler struct{ eng *Engine }

func (h *toggleHRTHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.BiologicalSex != modern.BioSexFemale {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "HRT is available only after female menopause"}
	}
	if !pc.MenopauseOccurred && !pc.SurgicalMenopause {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "HRT requires menopause onset"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	nextEnable := !pc.HRTActive
	var costLocal kernel.Amount
	if nextEnable {
		costLocal, _ = h.eng.actorHealthServiceCost(state, actor, &city, &cc, hrtMonthlyBaseUSD, true)
		if costLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusNeedCash, RequiredMinor: costLocal, RequiredCcy: cc.Currency,
				Detail: "insufficient cash to begin HRT",
			}
		}
	}
	beforeStr, afterStr := "Off", "On"
	if !nextEnable {
		beforeStr, afterStr = "On", "Off"
	}
	deltaStr := "Pause"
	if nextEnable {
		deltaStr = fmt.Sprintf("-%s/mo", h.eng.FormatDisplayMoney(costLocal, cc.Currency))
	}
	return ActionPlan{
		CommandType: CmdToggleHRT,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.hrt", nil),
			Before: beforeStr,
			After:  afterStr,
			Delta:  deltaStr,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: hrtPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			Enable: nextEnable, CostLocal: costLocal,
		},
	}, nil
}

func (h *toggleHRTHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(hrtPlan)
	if !ok {
		return fmt.Errorf("%w: invalid hrt plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if p.Enable {
		if p.CostLocal > 0 && p.HHPoolID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, 1_000_000_000, "health:hrt_start"); err != nil {
				return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
			}
		}
		pc.HRTActive = true
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.hrt_started", map[string]kernel.ParamValue{
			"Cost": kernel.MoneyValParam(p.CostLocal, p.Currency),
		}), nil)
	} else {
		pc.HRTActive = false
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.hrt_stopped", nil), nil)
	}
	return nil
}
