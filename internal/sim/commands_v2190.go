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
	"birthseed/internal/systems/household"
)

// v2.19.0 Wave J command identifiers.
const (
	CmdVisitClinicWorkup        = "visit_clinic_workup"
	CmdCancerScreening          = "cancer_screening"
	CmdSetOrganDonorStatus      = "set_organ_donor_status"
	CmdElectPalliativeCare      = "elect_palliative_care"
	CmdUpdateRoutineHabits      = "update_routine_habits"
	CmdRequestAccommodation     = "request_accommodation"
	CmdManageSpecialNeedsCare   = "manage_special_needs_care"
	CmdAppealWrongfulConviction = "appeal_wrongful_conviction"
	CmdAppealDeportation        = "appeal_deportation"
	CmdAttemptIrregularCrossing = "attempt_irregular_crossing"
	CmdApplyRegularization      = "apply_regularization"
	CmdAttemptDefection         = "attempt_defection"
	CmdDonateBlood              = "donate_blood"
)

func (e *Engine) registerV2190Commands() {
	e.RegisterCommand(CmdVisitClinicWorkup, &visitClinicWorkupHandler{eng: e})
	e.RegisterCommand(CmdCancerScreening, &cancerScreeningHandler{eng: e})
	e.RegisterCommand(CmdSetOrganDonorStatus, &setOrganDonorStatusHandler{eng: e})
	e.RegisterCommand(CmdElectPalliativeCare, &electPalliativeCareHandler{eng: e})
	e.RegisterCommand(CmdUpdateRoutineHabits, &updateRoutineHabitsHandler{eng: e})
	e.RegisterCommand(CmdRequestAccommodation, &requestAccommodationHandler{eng: e})
	e.RegisterCommand(CmdManageSpecialNeedsCare, &manageSpecialNeedsCareHandler{eng: e})
	e.RegisterCommand(CmdAppealWrongfulConviction, &appealWrongfulConvictionHandler{eng: e})
	e.RegisterCommand(CmdAppealDeportation, &appealDeportationHandler{eng: e})
	e.RegisterCommand(CmdAttemptIrregularCrossing, &attemptIrregularCrossingHandler{eng: e})
	e.RegisterCommand(CmdApplyRegularization, &applyRegularizationHandler{eng: e})
	e.RegisterCommand(CmdAttemptDefection, &attemptDefectionHandler{eng: e})
	e.RegisterCommand(CmdDonateBlood, &donateBloodHandler{eng: e})
}

// --- 1. VisitClinicWorkup (symptom triage, dental checkup, glasses, LASIK) ---

type VisitClinicWorkupPayload struct {
	Mode string `json:"mode,omitempty"` // "symptom_workup" | "dental_checkup" | "glasses" | "lasik"
}

type visitClinicWorkupPlan struct {
	ActorID    kernel.EntityID
	Mode       string
	CostLocal  kernel.Amount
	Currency   kernel.ResourceID
	PoolID     kernel.EntityID
	DepthUSD   kernel.Amount
	BeforeCash kernel.Amount
}

type visitClinicWorkupHandler struct{ eng *Engine }

func (h *visitClinicWorkupHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p VisitClinicWorkupPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	mode := strings.ToLower(strings.TrimSpace(p.Mode))
	if mode == "" {
		mode = "symptom_workup"
	}
	var baseUSD kernel.Amount
	switch mode {
	case "symptom_workup":
		baseUSD = modern.ClinicWorkupUSD
	case "dental_checkup":
		baseUSD = modern.DentalCheckupUSD
	case "glasses":
		baseUSD = modern.GlassesPurchaseUSD
	case "lasik":
		baseUSD = modern.LASIKSurgeryUSD
	default:
		return ActionPlan{}, fmt.Errorf("%w: invalid clinic mode %q", ErrInvalidCommand, p.Mode)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 16 {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrorCode("modern.err.v322_clinic_age_gate"),
			Status: wire.ActionStatusAgeLocked,
			MinAge: 16,
		}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeIncarcerated,
			Status: wire.ActionStatusBlocked,
		}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	switch mode {
	case "symptom_workup":
		if hc.RoutineHabits != nil && hc.RoutineHabits.SymptomWorkupCount > 0 && state.Clock.Tick < hc.RoutineHabits.LastSymptomWorkupTick+3 {
			return ActionPlan{}, &ActionBlockedError{
				Code:           ErrorCode("modern.err.v322_clinic_workup_cd"),
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: int((hc.RoutineHabits.LastSymptomWorkupTick + 3) - state.Clock.Tick),
			}
		}
	case "dental_checkup":
		if hc.RoutineHabits != nil && hc.RoutineHabits.DentalCheckupCount > 0 && state.Clock.Tick < hc.RoutineHabits.LastDentalCheckupTick+6 {
			return ActionPlan{}, &ActionBlockedError{
				Code:           ErrorCode("modern.err.v322_clinic_workup_cd"),
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: int((hc.RoutineHabits.LastDentalCheckupTick + 6) - state.Clock.Tick),
			}
		}
	case "glasses":
		if hc.RoutineHabits != nil && (hc.RoutineHabits.VisionCorrected == modern.VisionCorrectionGlasses || hc.RoutineHabits.VisionCorrected == modern.VisionCorrectionLASIK) {
			return ActionPlan{}, &ActionBlockedError{
				Code:   ErrorCode("modern.err.v322_vision_already_corrected"),
				Status: wire.ActionStatusCompleted,
			}
		}
	case "lasik":
		if hc.RoutineHabits != nil && hc.RoutineHabits.VisionCorrected == modern.VisionCorrectionLASIK {
			return ActionPlan{}, &ActionBlockedError{
				Code:   ErrorCode("modern.err.v322_vision_already_corrected"),
				Status: wire.ActionStatusCompleted,
			}
		}
	}
	applyOOP := mode != "lasik"
	costLocal, _ := h.eng.actorHealthServiceCost(state, actor, &city, &cc, baseUSD, applyOOP)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	if costLocal > 0 && bal < costLocal {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: costLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient_funds",
		}
	}
	return ActionPlan{
		CommandType: CmdVisitClinicWorkup,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:    kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before:   h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:    h.eng.FormatDisplayMoney(bal-costLocal, cc.Currency),
				Delta:    "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
				DeltaRef: signedMoneyBilingualRef(h.eng, -costLocal, cc.Currency),
			},
		},
		InternalData: visitClinicWorkupPlan{
			ActorID: actor.ID, Mode: mode, CostLocal: costLocal,
			Currency: cc.Currency, PoolID: cc.HouseholdPoolID,
			DepthUSD: city.MonthlyDepthUSD, BeforeCash: bal,
		},
	}, nil
}

func (h *visitClinicWorkupHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p := plan.InternalData.(visitClinicWorkupPlan)
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	if p.CostLocal > 0 && p.PoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.PoolID, p.Currency, p.CostLocal, "health:"+p.Mode, false); err != nil {
			return err
		}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	if hc.RoutineHabits == nil {
		hc.RoutineHabits = &modern.RoutineHealthHabits{SleepQuality: 72, DietQuality: 68}
	}
	switch p.Mode {
	case "symptom_workup":
		hadClinicalNeed := false
		for i := range hc.ActiveSymptoms {
			if !hc.ActiveSymptoms[i].WorkedUp {
				hadClinicalNeed = true
			}
			hc.ActiveSymptoms[i].WorkedUp = true
		}
		for i := range hc.Chronics {
			if hc.Chronics[i].Stage == "undiagnosed" {
				hadClinicalNeed = true
				hc.Chronics[i].Stage = "managed"
				hc.Chronics[i].DiagnosedAtTick = ws.Clock.Tick
			}
		}
		hc.RoutineHabits.LastSymptomWorkupTick = ws.Clock.Tick
		hc.RoutineHabits.SymptomWorkupCount++
		if hadClinicalNeed {
			actor.BaseStats["core:stat:health"] = kernel.Clamp(actor.BaseStats["core:stat:health"]+2.0, 0, 100)
		}
	case "dental_checkup":
		hadDentalNeglect := hc.RoutineHabits.DentalNeglectMonths > 0
		hc.RoutineHabits.LastDentalCheckupTick = ws.Clock.Tick
		hc.RoutineHabits.DentalCheckupCount++
		hc.RoutineHabits.DentalNeglectMonths = 0
		if hadDentalNeglect {
			actor.BaseStats["core:stat:health"] = kernel.Clamp(actor.BaseStats["core:stat:health"]+1.5, 0, 100)
		}
	case "glasses":
		hc.RoutineHabits.VisionCorrected = modern.VisionCorrectionGlasses
	case "lasik":
		hc.RoutineHabits.VisionKind = modern.VisionRefractionNone
		hc.RoutineHabits.VisionCorrected = modern.VisionCorrectionLASIK
	}
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc); err != nil {
		return err
	}
	ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_clinic_workup", map[string]kernel.ParamValue{
		"Mode": kernel.RefParam(kernel.NewTextRef("modern.clinical.mode."+p.Mode, nil)),
	}), nil)
	return nil
}

// --- 2. CancerScreening ---

type CancerScreeningPayload struct {
	Program string `json:"program,omitempty"` // mammography | cervical_pap | colonoscopy | psa | ldct
}

type cancerScreeningPlan struct {
	ActorID   kernel.EntityID
	Program   string
	CostLocal kernel.Amount
	Currency  kernel.ResourceID
	PoolID    kernel.EntityID
}

type cancerScreeningHandler struct{ eng *Engine }

func (h *cancerScreeningHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CancerScreeningPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	heavySmoker := modern.HasActiveHabitStage(&hc, modern.HabitSmoking, modern.HabitStageDependent)
	eligible := modern.EligibleCancerScreenings(pc.AgeYears, pc.BiologicalSex, heavySmoker)
	if len(eligible) == 0 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_cancer_age"), Status: wire.ActionStatusAgeLocked, MinAge: 21}
	}
	prog := strings.ToLower(strings.TrimSpace(p.Program))
	if prog == "" {
		prog = eligible[0]
	}
	if !slices.Contains(eligible, prog) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_cancer_prog"), Status: wire.ActionStatusPrereq}
	}
	if hc.LastCancerScreenTick != nil && hc.LastCancerScreenTick[prog] > 0 && state.Clock.Tick-hc.LastCancerScreenTick[prog] < 12 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_cancer_cd"), Status: wire.ActionStatusCooldown, CooldownMonths: int(12 - (state.Clock.Tick - hc.LastCancerScreenTick[prog]))}
	}
	costLocal, _ := h.eng.actorHealthServiceCost(state, actor, &city, &cc, modern.CancerScreeningUSD, true)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	if costLocal > 0 && bal < costLocal {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: costLocal, RequiredCcy: cc.Currency, Detail: "insufficient_funds"}
	}
	return ActionPlan{
		CommandType: CmdCancerScreening,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:    kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before:   h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:    h.eng.FormatDisplayMoney(bal-costLocal, cc.Currency),
				Delta:    "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
				DeltaRef: signedMoneyBilingualRef(h.eng, -costLocal, cc.Currency),
			},
		},
		InternalData: cancerScreeningPlan{
			ActorID: actor.ID, Program: prog, CostLocal: costLocal, Currency: cc.Currency, PoolID: cc.HouseholdPoolID,
		},
	}, nil
}

func (h *cancerScreeningHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p := plan.InternalData.(cancerScreeningPlan)
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	if p.CostLocal > 0 && p.PoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.PoolID, p.Currency, p.CostLocal, "health:cancer_screen", false); err != nil {
			return err
		}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	if hc.LastCancerScreenTick == nil {
		hc.LastCancerScreenTick = make(map[string]kernel.Tick)
	}
	hc.LastCancerScreenTick[p.Program] = ws.Clock.Tick
	// Early-stage detection probability (~2.5% per screening) starts Stage 1/2 treatment track early!
	rng := kernel.SplitRNG(ws.Seed, "cancer_screen:"+p.Program, p.ActorID, ws.Clock.Tick)
	if (hc.Oncology == nil || (!hc.Oncology.Active && !hc.Oncology.InRemission)) && rng.Float64() < 0.025 {
		stage := modern.OncologyStage1
		if rng.Float64() < 0.30 {
			stage = modern.OncologyStage2
		}
		hc.Oncology = &modern.OncologyState{
			Active:        true,
			Site:          p.Program,
			Stage:         stage,
			Modality:      modern.OncologyModalitySurgery,
			RelapseRisk:   0.004,
			DiagnosedTick: ws.Clock.Tick,
		}
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_cancer_early_detected", map[string]kernel.ParamValue{
			"Program": kernel.RefParam(kernel.NewTextRef("modern.clinical.screen."+p.Program, nil)),
		}), nil)
	} else {
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_cancer_screen_clear", map[string]kernel.ParamValue{
			"Program": kernel.RefParam(kernel.NewTextRef("modern.clinical.screen."+p.Program, nil)),
		}), nil)
	}
	return kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc)
}

// --- 3. SetOrganDonorStatus ---

type SetOrganDonorStatusPayload struct {
	Status string `json:"status"` // opt_in | opt_out | declined
}

type setOrganDonorPlan struct {
	ActorID kernel.EntityID
	Status  string
}

type setOrganDonorStatusHandler struct{ eng *Engine }

func (h *setOrganDonorStatusHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetOrganDonorStatusPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	st := strings.ToLower(strings.TrimSpace(p.Status))
	switch st {
	case modern.OrganDonorOptIn, modern.OrganDonorOptOut, modern.OrganDonorDeclined:
	default:
		return ActionPlan{}, fmt.Errorf("%w: invalid organ donor status %q", ErrInvalidCommand, p.Status)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_age_18"), Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	return ActionPlan{
		CommandType: CmdSetOrganDonorStatus,
		InternalData: setOrganDonorPlan{
			ActorID: actor.ID, Status: st,
		},
	}, nil
}

func (h *setOrganDonorStatusHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p := plan.InternalData.(setOrganDonorPlan)
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	hc.OrganDonorStatus = p.Status
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc); err != nil {
		return err
	}
	ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_organ_donor_updated", map[string]kernel.ParamValue{
		"Status": kernel.RefParam(kernel.NewTextRef("modern.clinical.donor."+p.Status, nil)),
	}), nil)
	return nil
}

// --- 4. ElectPalliativeCare ---

type ElectPalliativeCarePayload struct {
	ElectHospice        bool `json:"elect_hospice"`
	AdvanceDirectiveDNR bool `json:"advance_directive_dnr"`
}

type electPalliativePlan struct {
	ActorID             kernel.EntityID
	ElectHospice        bool
	AdvanceDirectiveDNR bool
}

type electPalliativeCareHandler struct{ eng *Engine }

func (h *electPalliativeCareHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ElectPalliativeCarePayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_age_18"), Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	if hc.Palliative != nil && hc.Palliative.ElectedHospice == p.ElectHospice && hc.Palliative.AdvanceDirectiveDNR == p.AdvanceDirectiveDNR {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrorCode("modern.err.v322_palliative_already_elected"),
			Status: wire.ActionStatusCompleted,
		}
	}
	if p.ElectHospice && !modern.IsTerminalPrognosis(&hc, actor.BaseStats["core:stat:health"], pc.AgeYears) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_terminal_req"), Status: wire.ActionStatusPrereq}
	}
	return ActionPlan{
		CommandType: CmdElectPalliativeCare,
		InternalData: electPalliativePlan{
			ActorID: actor.ID, ElectHospice: p.ElectHospice, AdvanceDirectiveDNR: p.AdvanceDirectiveDNR,
		},
	}, nil
}

func (h *electPalliativeCareHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p := plan.InternalData.(electPalliativePlan)
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	if hc.Palliative == nil {
		hc.Palliative = &modern.PalliativeCareState{}
	}
	wasHospice := hc.Palliative.ElectedHospice
	hc.Palliative.ElectedHospice = p.ElectHospice
	hc.Palliative.AdvanceDirectiveDNR = p.AdvanceDirectiveDNR
	hc.Palliative.ElectedTick = ws.Clock.Tick
	if p.ElectHospice && !wasHospice {
		hc.Palliative.ComfortBonus = 12.0
		actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]-12.0, 0, 100)
	}
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc); err != nil {
		return err
	}
	ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_palliative_elected", nil), nil)
	return nil
}

// --- 5. UpdateRoutineHabits (sleep & diet quality) ---

type UpdateRoutineHabitsPayload struct {
	SleepQuality float64 `json:"sleep_quality"` // 20..100
	DietQuality  float64 `json:"diet_quality"`  // 20..100
}

type updateRoutineHabitsPlan struct {
	ActorID      kernel.EntityID
	SleepQuality float64
	DietQuality  float64
}

type updateRoutineHabitsHandler struct{ eng *Engine }

func (h *updateRoutineHabitsHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p UpdateRoutineHabitsPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if math.IsNaN(p.SleepQuality) || math.IsInf(p.SleepQuality, 0) || p.SleepQuality < 0 || p.SleepQuality > 100 || (p.SleepQuality > 0 && p.SleepQuality < 20) {
		return ActionPlan{}, fmt.Errorf("%w: sleep_quality must be finite and in [20, 100] (or 0 for default)", ErrInvalidCommand)
	}
	if math.IsNaN(p.DietQuality) || math.IsInf(p.DietQuality, 0) || p.DietQuality < 0 || p.DietQuality > 100 || (p.DietQuality > 0 && p.DietQuality < 20) {
		return ActionPlan{}, fmt.Errorf("%w: diet_quality must be finite and in [20, 100] (or 0 for default)", ErrInvalidCommand)
	}
	sq := kernel.Clamp(p.SleepQuality, 20, 100)
	dq := kernel.Clamp(p.DietQuality, 20, 100)
	if p.SleepQuality == 0 {
		sq = 82
	}
	if p.DietQuality == 0 {
		dq = 80
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	prevSleep := hc.RoutineHabits.EffectiveSleepQuality()
	prevDiet := hc.RoutineHabits.EffectiveDietQuality()
	nextRH := &modern.RoutineHealthHabits{SleepQuality: sq, DietQuality: dq}
	prevBW := modern.SleepRoutineBandwidthTradeoff(hc.RoutineHabits) + modern.DietRoutinePrepBandwidth(hc.RoutineHabits)
	nextBW := modern.SleepRoutineBandwidthTradeoff(nextRH) + modern.DietRoutinePrepBandwidth(nextRH)
	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.v400_sleep_routine_bw", nil),
			Before: fmt.Sprintf("%.0f/100", prevSleep),
			After:  fmt.Sprintf("%.0f/100 (%+d BW)", sq, modern.SleepRoutineBandwidthTradeoff(nextRH)),
			Delta:  fmt.Sprintf("%+d BW", nextBW-prevBW),
		},
		{
			Label:  kernel.NewTextRef("modern.delta.v400_diet_routine_cost", nil),
			Before: fmt.Sprintf("%.0f/100 (%.2fx)", prevDiet, modern.DietRoutineMonthlyCostMult(hc.RoutineHabits)),
			After:  fmt.Sprintf("%.0f/100 (%.2fx, %+d BW)", dq, modern.DietRoutineMonthlyCostMult(nextRH), modern.DietRoutinePrepBandwidth(nextRH)),
			Delta:  fmt.Sprintf("%+.0f%% food", (modern.DietRoutineMonthlyCostMult(nextRH)-modern.DietRoutineMonthlyCostMult(hc.RoutineHabits))*100),
		},
	}
	if pc.AgeYears >= 18 && cc.Currency != "" {
		ownsPrimary := h.eng.actorOwnsPrimaryHome(actor.ID, pc.ResidenceCityID)
		sharedHousing := modern.HasSharedHousingPartner(state, h.eng.Components, actor.ID, pc.ResidenceCityID)
		agg := h.eng.itemAggregateEffects(state, actor.ID)
		_, livingEst, _ := household.EstimateMonthlyLivingCostWithHousehold(state, city, cc, pc, ownsPrimary, sharedHousing, agg)
		prevFoodDelta := modern.DietRoutineLivingDeltaLocal(livingEst, hc.RoutineHabits)
		nextFoodDelta := modern.DietRoutineLivingDeltaLocal(livingEst, nextRH)
		if diff := nextFoodDelta - prevFoodDelta; diff != 0 {
			sign := "+"
			absDiff := diff
			if diff < 0 {
				sign = "-"
				absDiff = -diff
			}
			deltas[1].Delta = sign + h.eng.FormatDisplayMoney(absDiff, cc.Currency) + "/mo"
		}
	}
	return ActionPlan{
		CommandType:      CmdUpdateRoutineHabits,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
		InternalData:     updateRoutineHabitsPlan{ActorID: actor.ID, SleepQuality: sq, DietQuality: dq},
	}, nil
}

func (h *updateRoutineHabitsHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p := plan.InternalData.(updateRoutineHabitsPlan)
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	if hc.RoutineHabits == nil {
		hc.RoutineHabits = &modern.RoutineHealthHabits{}
	}
	hc.RoutineHabits.SleepQuality = p.SleepQuality
	hc.RoutineHabits.DietQuality = p.DietQuality
	return kernel.SetComponent(actor, h.eng.Components, modern.CompHealth, hc)
}

// --- 6. RequestAccommodation (IEP / workplace accommodation & adult late-diagnosis neurodivergence assessment) ---

type RequestAccommodationPayload struct {
	Mode string `json:"mode,omitempty"` // "workplace_iep" | "late_diagnosis"
}

type requestAccommodationPlan struct {
	ActorID   kernel.EntityID
	Mode      string
	CostLocal kernel.Amount
	Currency  kernel.ResourceID
	PoolID    kernel.EntityID
}

type requestAccommodationHandler struct{ eng *Engine }

func (h *requestAccommodationHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RequestAccommodationPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	mode := strings.ToLower(strings.TrimSpace(p.Mode))
	if mode == "" {
		mode = "workplace_iep"
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.Disability == nil || !pc.Disability.HasAnyCondition() {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_no_disability"), Status: wire.ActionStatusPrereq}
	}
	var costLocal kernel.Amount
	if mode == "late_diagnosis" {
		costLocal, _ = h.eng.actorHealthServiceCost(state, actor, &city, &cc, 28_000, true)
		if bal := state.Ledger.Balance(actor.ID, cc.Currency); costLocal > 0 && bal < costLocal {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: costLocal, RequiredCcy: cc.Currency, Detail: "insufficient_funds"}
		}
	}
	return ActionPlan{
		CommandType:  CmdRequestAccommodation,
		InternalData: requestAccommodationPlan{ActorID: actor.ID, Mode: mode, CostLocal: costLocal, Currency: cc.Currency, PoolID: cc.HouseholdPoolID},
	}, nil
}

func (h *requestAccommodationHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p := plan.InternalData.(requestAccommodationPlan)
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	if p.CostLocal > 0 && p.PoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.PoolID, p.Currency, p.CostLocal, "health:late_diagnosis", false); err != nil {
			return err
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if pc.Disability == nil {
		return nil
	}
	if p.Mode == "late_diagnosis" {
		if pc.Disability.Autism {
			pc.Disability.AutismDiagnosed = true
		}
		if pc.Disability.ADHD {
			pc.Disability.ADHDDiagnosed = true
		}
		if pc.Disability.Dyslexia {
			pc.Disability.DyslexiaDiagnosed = true
		}
		pc.Disability.MaskingBurnout = kernel.Clamp(pc.Disability.MaskingBurnout-18, 0, 100)
	} else {
		pc.Disability.AccommodationsGranted = true
		if pc.AgeYears < 18 {
			pc.Disability.IEPActive = true
		}
		pc.Disability.AccommodationRequestedTick = ws.Clock.Tick
		pc.Disability.MaskingBurnout = kernel.Clamp(pc.Disability.MaskingBurnout-25, 0, 100)
	}
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_accommodation_granted", nil), nil)
	return nil
}

// --- 7. ManageSpecialNeedsCare (disabled child caregiving OR Hikikomori graded re-entry) ---

type ManageSpecialNeedsCarePayload struct {
	ChildID           uint64 `json:"child_id,omitempty"`
	Plan              string `json:"plan,omitempty"` // early_intervention | iep_advocacy | respite_care | guardianship_trust
	HikikomoriReentry bool   `json:"hikikomori_reentry,omitempty"`
}

type manageSpecialNeedsPlan struct {
	ActorID           kernel.EntityID
	ChildID           kernel.EntityID
	Plan              string
	HikikomoriReentry bool
}

type manageSpecialNeedsCareHandler struct{ eng *Engine }

func (h *manageSpecialNeedsCareHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ManageSpecialNeedsCarePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if p.HikikomoriReentry {
		if pc.Disability == nil || !pc.Disability.HikikomoriActive {
			return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_no_hikikomori"), Status: wire.ActionStatusPrereq}
		}
		return ActionPlan{
			CommandType:  CmdManageSpecialNeedsCare,
			InternalData: manageSpecialNeedsPlan{ActorID: actor.ID, HikikomoriReentry: true},
		}, nil
	}
	childID := kernel.EntityID(p.ChildID)
	if childID == 0 || len(state.Graph.FindBetween(actor.ID, childID, kernel.RelChild)) == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Code:      "modern.err.cmd.child_not_found",
			Status:    wire.ActionStatusPrereq,
			PrereqKey: "modern.prereq.living_child",
			Detail:    "child not found",
		}
	}
	switch p.Plan {
	case modern.SpecialNeedsEarlyIntervention, modern.SpecialNeedsIEPAdvocacy,
		modern.SpecialNeedsRespiteCare, modern.SpecialNeedsGuardianshipTrust:
	default:
		return ActionPlan{}, fmt.Errorf("%w: invalid special needs plan %q", ErrInvalidCommand, p.Plan)
	}
	return ActionPlan{
		CommandType:  CmdManageSpecialNeedsCare,
		InternalData: manageSpecialNeedsPlan{ActorID: actor.ID, ChildID: childID, Plan: p.Plan},
	}, nil
}

func (h *manageSpecialNeedsCareHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p := plan.InternalData.(manageSpecialNeedsPlan)
	ws := ctx.State
	if p.HikikomoriReentry {
		actor := ws.Entities.Get(p.ActorID)
		if actor == nil || !actor.Alive {
			return ErrInvalidCommand
		}
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
		if pc.Disability != nil && pc.Disability.HikikomoriActive {
			pc.Disability.HikikomoriReentryStage++
			if pc.Disability.HikikomoriReentryStage >= 3 {
				pc.Disability.HikikomoriActive = false
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_hikikomori_recovered", nil), nil)
			} else {
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_hikikomori_step", nil), nil)
			}
			actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]-6.0, 0, 100)
			return kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
		}
		return nil
	}
	cEnt := ws.Entities.Get(p.ChildID)
	if cEnt == nil || !cEnt.Alive {
		return ErrInvalidCommand
	}
	cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](cEnt, h.eng.Components, modern.CompPerson)
	if !okC {
		return ErrInvalidCommand
	}
	if cpc.ChildDev == nil {
		cpc.ChildDev = &modern.ChildDevState{}
	}
	cpc.ChildDev.SpecialNeedsCarePlan = p.Plan
	switch p.Plan {
	case modern.SpecialNeedsEarlyIntervention:
		cpc.ChildDev.TherapySubsidized = true
	case modern.SpecialNeedsIEPAdvocacy:
		cpc.ChildDev.IEPAdvocacyActive = true
		if cpc.Disability != nil {
			cpc.Disability.IEPActive = true
		}
	case modern.SpecialNeedsRespiteCare:
		cpc.ChildDev.RespiteCareActive = true
	case modern.SpecialNeedsGuardianshipTrust:
		cpc.ChildDev.GuardianshipTrustSetup = true
	}
	if err := kernel.SetComponent(cEnt, h.eng.Components, modern.CompPerson, cpc); err != nil {
		return err
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.v2190_special_needs_plan", nil), nil)
	return nil
}

// --- 8. AppealWrongfulConviction (innocence-project appeal -> expungement + TreasuryID statutory compensation) ---

type AppealWrongfulConvictionPayload struct {
	ConvictionID string `json:"conviction_id,omitempty"`
}

type appealWrongfulPlan struct {
	ActorID      kernel.EntityID
	ConvictionID string
	Odds         float64
	CompLocal    kernel.Amount
	Currency     kernel.ResourceID
	TreasuryID   kernel.EntityID
}

type appealWrongfulConvictionHandler struct{ eng *Engine }

func (h *appealWrongfulConvictionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AppealWrongfulConvictionPayload
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &p)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	targetID := strings.TrimSpace(p.ConvictionID)
	if targetID == "" {
		targetID = pc.WrongfulConvictionID
	}
	if targetID == "" {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_no_wrongful"), Status: wire.ActionStatusPrereq}
	}
	matchedWrongful := pc.WrongfulConvictionID != "" && targetID == pc.WrongfulConvictionID
	monthsServed := 6
	for _, rec := range pc.CriminalRecord {
		if rec.ID == targetID {
			if !rec.Expunged && strings.HasPrefix(rec.ID, "wc_") {
				matchedWrongful = true
			}
			if rec.SentenceMonths > 0 {
				monthsServed = rec.SentenceMonths
			}
			break
		}
	}
	if !matchedWrongful {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_no_wrongful"), Status: wire.ActionStatusPrereq}
	}
	odds := modern.ExonerationAppealOdds(cc.RuleOfLaw, pc.LegalDefenseTier > 0, monthsServed)
	compUSD := modern.StatutoryExonerationCompUSD(monthsServed, cc.GDPPerCapitaUSD)
	compLocal := modern.ConvertCurrencyFX(state, compUSD, state.ReserveCurrency(), cc.Currency)
	return ActionPlan{
		CommandType: CmdAppealWrongfulConviction,
		InternalData: appealWrongfulPlan{
			ActorID: actor.ID, ConvictionID: targetID, Odds: odds,
			CompLocal: compLocal, Currency: cc.Currency, TreasuryID: cc.TreasuryID,
		},
	}, nil
}

func (h *appealWrongfulConvictionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p := plan.InternalData.(appealWrongfulPlan)
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	rng := kernel.SplitRNG(ws.Seed, "appeal_wrongful_v2190", p.ActorID, ws.Clock.Tick)
	if rng.Float64() < p.Odds {
		for i := range pc.CriminalRecord {
			if pc.CriminalRecord[i].ID == p.ConvictionID {
				pc.CriminalRecord[i].Expunged = true
				pc.CriminalRecord[i].ExpungedTick = ws.Clock.Tick
				pc.CriminalRecord[i].CompletedTick = ws.Clock.Tick
			}
		}
		pc.WrongfulConvictionID = ""
		if pc.LegalStatus == modern.LegalStatusIncarcerated {
			pc.LegalStatus = modern.LegalStatusClean
			pc.IncarceratedUntilTick = 0
			pc.PrisonState = nil
		}
		pc.DeportationPendingISO3 = ""
		if p.TreasuryID != 0 && p.CompLocal > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, p.TreasuryID, p.ActorID, p.Currency, p.CompLocal, "legal:exoneration_comp", true)
		}
		actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]+10, -100, 100)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.v2190_exonerated", nil), nil)
	} else {
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.v2190_exoneration_denied", nil), nil)
	}
	return kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
}

// --- 9. AppealDeportation ---

type AppealDeportationPayload struct{}

type appealDeportationPlan struct {
	ActorID kernel.EntityID
	Odds    float64
}

type appealDeportationHandler struct{ eng *Engine }

func (h *appealDeportationHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.DeportationPendingISO3 == "" {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_no_deportation"), Status: wire.ActionStatusPrereq}
	}
	hasFamily := len(state.Graph.Outgoing(actor.ID, kernel.RelSpouse)) > 0 || len(state.Graph.Outgoing(actor.ID, kernel.RelChild)) > 0
	odds := modern.DeportationHardshipAppealOdds(pc.ResidencyMonths, hasFamily, cc.RuleOfLaw)
	return ActionPlan{
		CommandType:  CmdAppealDeportation,
		InternalData: appealDeportationPlan{ActorID: actor.ID, Odds: odds},
	}, nil
}

func (h *appealDeportationHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p := plan.InternalData.(appealDeportationPlan)
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	rng := kernel.SplitRNG(ws.Seed, "appeal_deport_v2190", p.ActorID, ws.Clock.Tick)
	if rng.Float64() < p.Odds {
		pc.DeportationPendingISO3 = ""
		pc.DeportationBanUntilTick = 0
		ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.v2190_deportation_stayed", nil), nil)
	} else {
		h.eng.executeDeportationRemoval(ws, actor, &pc)
		ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.v2190_deportation_executed", nil), nil)
	}
	return kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
}

func (e *Engine) executeDeportationRemoval(ws *kernel.WorldState, actor *kernel.Entity, pc *modern.PersonComponent) {
	if pc.DeportationPendingISO3 != "" {
		if pc.VisaBanUntil == nil {
			pc.VisaBanUntil = make(map[string]kernel.Tick)
		}
		banUntil := pc.DeportationBanUntilTick
		if banUntil <= ws.Clock.Tick {
			banUntil = ws.Clock.Tick + 60
		}
		pc.VisaBanUntil[pc.DeportationPendingISO3] = banUntil
		modern.RemoveVisaRecord(pc, pc.DeportationPendingISO3, "")
	}
	pc.DeportationPendingISO3 = ""
	// Repatriate to primary citizenship country / birth city.
	if pc.CitizenshipCountryID != 0 {
		pc.ResidenceCountryID = pc.CitizenshipCountryID
		if pc.BirthCityID != 0 {
			pc.ResidenceCityID = pc.BirthCityID
		} else {
			for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
				if cent := ws.Entities.Get(cid); cent != nil && cent.Alive {
					if ci, okC, _ := kernel.BorrowComponent[modern.CityComponent](cent, e.Components, modern.CompCity); okC && ci.CountryID == pc.CitizenshipCountryID {
						pc.ResidenceCityID = cid
						break
					}
				}
			}
		}
		pc.ResidencyMonths = 0
		for _, ed := range slices.Clone(ws.Graph.Outgoing(actor.ID, kernel.RelEmployedBy)) {
			ws.Graph.Remove(ed.ID)
		}
	}
}

// --- 10. AttemptIrregularCrossing ---

type AttemptIrregularCrossingPayload struct {
	TargetISO3 string `json:"target_iso3"`
}

type attemptIrregularPlan struct {
	ActorID      kernel.EntityID
	TargetISO3   string
	TargetCtyID  kernel.EntityID
	TargetCityID kernel.EntityID
	Odds         float64
}

type attemptIrregularCrossingHandler struct{ eng *Engine }

func (h *attemptIrregularCrossingHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if h.eng.ContentFilter() == "classroom" || h.eng.LeaveOutFrightening() {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_safety_filter"), Status: wire.ActionStatusBlocked}
	}
	var p AttemptIrregularCrossingPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	iso := strings.ToUpper(strings.TrimSpace(p.TargetISO3))
	if iso == "" || iso == "PRK" {
		return ActionPlan{}, fmt.Errorf("%w: invalid target_iso3", ErrInvalidCommand)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_age_18"), Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if cc.ISO3 == iso {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_same_country"), Status: wire.ActionStatusBlocked}
	}
	var tgtCtyID, tgtCityID kernel.EntityID
	tgtRoL := 60.0
	for _, cid := range state.Entities.ByKind(kernel.KindCountry) {
		if ce := state.Entities.Get(cid); ce != nil && ce.Alive {
			if tcc, okC, _ := kernel.BorrowComponent[modern.CountryComponent](ce, h.eng.Components, modern.CompCountry); okC && tcc.ISO3 == iso {
				tgtCtyID = cid
				tgtRoL = tcc.RuleOfLaw
				break
			}
		}
	}
	if tgtCtyID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: target country %s not active", ErrInvalidCommand, iso)
	}
	for _, cid := range state.Entities.ByKind(kernel.KindCity) {
		if ce := state.Entities.Get(cid); ce != nil && ce.Alive {
			if ci, okC, _ := kernel.BorrowComponent[modern.CityComponent](ce, h.eng.Components, modern.CompCity); okC && ci.CountryID == tgtCtyID {
				tgtCityID = cid
				break
			}
		}
	}
	res := modern.ComputeIrregularCrossingOdds(tgtRoL, float64(pc.Innate.Normalized().Physique), float64(pc.Innate.Normalized().Willpower))
	return ActionPlan{
		CommandType: CmdAttemptIrregularCrossing,
		InternalData: attemptIrregularPlan{
			ActorID: actor.ID, TargetISO3: iso, TargetCtyID: tgtCtyID, TargetCityID: tgtCityID, Odds: res.FinalOdds,
		},
	}, nil
}

func (h *attemptIrregularCrossingHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p := plan.InternalData.(attemptIrregularPlan)
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	rng := kernel.SplitRNG(ws.Seed, "irregular_cross_v2190:"+p.TargetISO3, p.ActorID, ws.Clock.Tick)
	if rng.Float64() < p.Odds {
		pc.ResidenceCountryID = p.TargetCtyID
		if p.TargetCityID != 0 {
			pc.ResidenceCityID = p.TargetCityID
		}
		pc.ResidencyMonths = 0
		pc.IrregularEntryISO3 = p.TargetISO3
		pc.IrregularOverstayISO3 = p.TargetISO3
		// PT-54: Reset housing off "parents" on solo cross-border irregular crossing and release old lease.
		if pc.PrimaryLeaseContractID != 0 {
			if lc := ws.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil {
				lc.Active = false
				ws.Contracts.RebuildIndexes()
			}
			pc.PrimaryLeaseContractID = 0
			pc.LeaseDepositHeld = 0
			pc.LeaseLockUntilTick = 0
		}
		if p.TargetCityID == 0 || !actorHasLivingLocalParent(ws, h.eng.Components, actor.ID, p.TargetCityID) {
			if pc.HousingMode == modern.HousingParents || pc.HousingMode == "" || pc.HousingMode == modern.HousingOwnedPrimary {
				pc.HousingMode = modern.HousingEmergency
				if pc.ShelterStage == "" {
					pc.ShelterStage = modern.ShelterPublic
				}
			}
		}
		actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]+14, 0, 100)
		ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.v2190_irregular_crossing_success", map[string]kernel.ParamValue{
			"ISO3": kernel.StrParam(p.TargetISO3),
		}), nil)
	} else {
		if pc.VisaBanUntil == nil {
			pc.VisaBanUntil = make(map[string]kernel.Tick)
		}
		pc.VisaBanUntil[p.TargetISO3] = ws.Clock.Tick + 60
		actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]+16, 0, 100)
		ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.v2190_irregular_crossing_turned_back", map[string]kernel.ParamValue{
			"ISO3": kernel.StrParam(p.TargetISO3),
		}), nil)
	}
	return kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
}

// --- 11. ApplyRegularization (amnesty / long-term residence / family-ties regularization) ---

type ApplyRegularizationPayload struct{}

type applyRegularizationPlan struct {
	ActorID    kernel.EntityID
	TargetISO3 string
	Pathway    string
	Odds       float64
}

type applyRegularizationHandler struct{ eng *Engine }

func (h *applyRegularizationHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.IrregularOverstayISO3 == "" && pc.IrregularEntryISO3 == "" {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_no_irregular"), Status: wire.ActionStatusPrereq}
	}
	hasFamily := len(state.Graph.Outgoing(actor.ID, kernel.RelSpouse)) > 0 || len(state.Graph.Outgoing(actor.ID, kernel.RelChild)) > 0
	cleanRec := len(pc.CriminalRecord) == 0
	elig, pathway, odds := modern.RegularizationEligibility(pc.ResidencyMonths, hasFamily, cleanRec, cc.ISO3)
	if !elig {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_reg_ineligible"), Status: wire.ActionStatusPrereq}
	}
	return ActionPlan{
		CommandType: CmdApplyRegularization,
		InternalData: applyRegularizationPlan{
			ActorID: actor.ID, TargetISO3: cc.ISO3, Pathway: pathway, Odds: odds,
		},
	}, nil
}

func (h *applyRegularizationHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p := plan.InternalData.(applyRegularizationPlan)
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	rng := kernel.SplitRNG(ws.Seed, "regularization_v2190", p.ActorID, ws.Clock.Tick)
	if rng.Float64() < p.Odds {
		pc.IrregularOverstayISO3 = ""
		pc.IrregularEntryISO3 = ""
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   p.TargetISO3,
			Kind:          modern.VisaPermanentRes,
			GrantedAtTick: ws.Clock.Tick,
			WorkRight:     modern.WorkRightFull,
		})
		ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.v2190_regularization_granted", map[string]kernel.ParamValue{
			"ISO3": kernel.StrParam(p.TargetISO3),
		}), nil)
	} else {
		ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.v2190_regularization_denied", nil), nil)
	}
	return kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
}

// --- 12. AttemptDefection (North Korea PRK multi-stage defection -> KOR constitutional citizenship + Hanawon stipend) ---

type AttemptDefectionPayload struct {
	UseBroker bool `json:"use_broker,omitempty"`
}

type attemptDefectionPlan struct {
	ActorID   kernel.EntityID
	Stage     int
	UseBroker bool
	Odds      float64
	KorCtyID  kernel.EntityID
	KorCityID kernel.EntityID
	KorTrID   kernel.EntityID
	KorCcy    kernel.ResourceID
}

type attemptDefectionHandler struct{ eng *Engine }

func (h *attemptDefectionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if h.eng.ContentFilter() == "classroom" || h.eng.LeaveOutFrightening() {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_safety_filter"), Status: wire.ActionStatusBlocked}
	}
	var p AttemptDefectionPayload
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &p)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_age_18"), Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if pc.DefectionAttemptsCount > 0 && state.Clock.Tick < pc.LastDefectionAttemptTick+3 {
		return ActionPlan{}, &ActionBlockedError{
			Code:           ErrorCode("modern.err.v322_defection_cd"),
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: int((pc.LastDefectionAttemptTick + 3) - state.Clock.Tick),
		}
	}
	if cc.ISO3 != "PRK" && pc.PRKDefectionStage == 0 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_prk_only"), Status: wire.ActionStatusPrereq}
	}
	var korCtyID, korCityID, korTrID kernel.EntityID
	var korCcy kernel.ResourceID
	for _, cid := range state.Entities.ByKind(kernel.KindCountry) {
		if ce := state.Entities.Get(cid); ce != nil && ce.Alive {
			if kcc, okK, _ := kernel.BorrowComponent[modern.CountryComponent](ce, h.eng.Components, modern.CompCountry); okK && kcc.ISO3 == "KOR" {
				korCtyID = cid
				korTrID = kcc.TreasuryID
				korCcy = kcc.Currency
				break
			}
		}
	}
	if korCtyID != 0 {
		for _, cid := range state.Entities.ByKind(kernel.KindCity) {
			if ce := state.Entities.Get(cid); ce != nil && ce.Alive {
				if ci, okC, _ := kernel.BorrowComponent[modern.CityComponent](ce, h.eng.Components, modern.CompCity); okC && ci.CountryID == korCtyID {
					korCityID = cid
					break
				}
			}
		}
	}
	odds := modern.PRKDefectionSuccessOdds(pc.PRKDefectionStage, float64(pc.Innate.Normalized().Willpower), float64(pc.Innate.Normalized().Physique), float64(pc.Innate.Normalized().Luck), p.UseBroker)
	return ActionPlan{
		CommandType: CmdAttemptDefection,
		InternalData: attemptDefectionPlan{
			ActorID: actor.ID, Stage: pc.PRKDefectionStage, UseBroker: p.UseBroker, Odds: odds,
			KorCtyID: korCtyID, KorCityID: korCityID, KorTrID: korTrID, KorCcy: korCcy,
		},
	}, nil
}

func (h *attemptDefectionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p := plan.InternalData.(attemptDefectionPlan)
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	pc.LastDefectionAttemptTick = ws.Clock.Tick
	pc.DefectionAttemptsCount++
	rng := kernel.SplitRNG(ws.Seed, fmt.Sprintf("prk_defect_s%d", p.Stage), p.ActorID, ws.Clock.Tick)
	if p.UseBroker {
		pc.PRKBrokerDebtUSD += 400_000 // $4k broker debt
	}
	if rng.Float64() < p.Odds {
		pc.PRKDefectionStage++
		if pc.PRKDefectionStage >= 3 {
			// Arrival in KOR: automatic constitutional citizenship + Hanawon resettlement stipend/training!
			pc.PRKDefectionStage = 0
			if p.KorCtyID != 0 {
				pc.ResidenceCountryID = p.KorCtyID
				pc.CitizenshipCountryID = p.KorCtyID
				if p.KorCityID != 0 {
					pc.ResidenceCityID = p.KorCityID
				}
				if pc.HousingMode == modern.HousingParents || pc.HousingMode == "" {
					pc.HousingMode = modern.HousingRoommates
				}
				if p.KorCityID != 0 {
					pc.ResidenceCityID = p.KorCityID
				}
				if !slices.Contains(pc.CitizenshipISO3s, "KOR") {
					pc.CitizenshipISO3s = append(pc.CitizenshipISO3s, "KOR")
				}
				if p.KorTrID != 0 && p.KorCcy != "" {
					stipendLocal := modern.ConvertCurrencyFX(ws, modern.HanawonStipendUSD, ws.ReserveCurrency(), p.KorCcy)
					if stipendLocal > 0 {
						_ = ws.Ledger.Transfer(ws.Clock.Tick, p.KorTrID, p.ActorID, p.KorCcy, stipendLocal, "migration:hanawon_stipend", true)
					}
				}
			}
			actor.BaseStats["core:stat:education"] = kernel.Clamp(actor.BaseStats["core:stat:education"]+3.0, 0, 100)
			ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.v2190_prk_hanawon_resettled", nil), nil)
		} else {
			ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.v2190_prk_defection_stage_ok", map[string]kernel.ParamValue{
				"Stage": kernel.IntParam(int64(pc.PRKDefectionStage)),
			}), nil)
		}
	} else {
		actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]+18, 0, 100)
		ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.v2190_prk_defection_setback", nil), nil)
	}
	return kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc)
}

// --- 13. DonateBlood (everyday civic duty) ---

type DonateBloodPayload struct{}

type donateBloodPlan struct {
	ActorID kernel.EntityID
}

type donateBloodHandler struct{ eng *Engine }

func (h *donateBloodHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 || pc.AgeYears > 70 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_blood_age"), Status: wire.ActionStatusAgeLocked, MinAge: 18, MaxAge: 70}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if pc.BloodDonationsCount > 0 && state.Clock.Tick-pc.LastBloodDonationTick < modern.BloodDonationCooldownTicks {
		return ActionPlan{}, &ActionBlockedError{
			Code:           ErrorCode("modern.err.v2190_blood_cd"),
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: int(modern.BloodDonationCooldownTicks - (state.Clock.Tick - pc.LastBloodDonationTick)),
		}
	}
	if actor.BaseStats["core:stat:health"] < 55 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrorCode("modern.err.v2190_blood_health"), Status: wire.ActionStatusPrereq}
	}
	return ActionPlan{
		CommandType:  CmdDonateBlood,
		InternalData: donateBloodPlan{ActorID: actor.ID},
	}, nil
}

func (h *donateBloodHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p := plan.InternalData.(donateBloodPlan)
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	pc.LastBloodDonationTick = ws.Clock.Tick
	pc.BloodDonationsCount++
	actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]+1.8, -100, 100)
	actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]-1.5, 0, 100)
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("civic", kernel.NewTextRef("modern.chron.v2190_blood_donated", map[string]kernel.ParamValue{
		"Count": kernel.IntParam(int64(pc.BloodDonationsCount)),
	}), nil)
	return nil
}

// --- Programmatic Interrupt Resolver for v2.19.0 Storylets ---

func (e *Engine) resolveV2190ProgrammaticInterrupt(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)

	switch intr.StoryletID {
	case modern.StoryletClinicalSymptomTriage:
		switch choiceID {
		case "visit_clinic_workup":
			cost, _ := e.actorHealthServiceCost(ws, actor, &city, &cc, modern.ClinicWorkupUSD, true)
			if cost > 0 && cc.HouseholdPoolID != 0 && ws.Ledger.Balance(actor.ID, cc.Currency) >= cost {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, cost, "health:symptom_workup", false)
			}
			for i := range hc.ActiveSymptoms {
				hc.ActiveSymptoms[i].WorkedUp = true
			}
			for i := range hc.Chronics {
				if hc.Chronics[i].Stage == "undiagnosed" {
					hc.Chronics[i].Stage = "managed"
					hc.Chronics[i].DiagnosedAtTick = ws.Clock.Tick
				}
			}
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_symptom_diagnosed", nil), nil)
		case "ignore_symptoms":
			actor.BaseStats["core:stat:health"] = kernel.Clamp(actor.BaseStats["core:stat:health"]-2.0, 0, 100)
		}
		_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)

	case modern.StoryletClinicalAcuteMI:
		emergencyPCI := choiceID == "emergency_pci_rehab"
		if emergencyPCI {
			dnrMult := modern.AdvanceDirectiveDNRICUCostMult(hc.Palliative)
			rawPCIUSD := kernel.Amount(float64(modern.PCIStentProcedureUSD) * dnrMult)
			cost, _ := e.actorHealthServiceCost(ws, actor, &city, &cc, rawPCIUSD, true)
			if cost > 0 && cc.HouseholdPoolID != 0 && ws.Ledger.Balance(actor.ID, cc.Currency) >= cost {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, cost, "health:pci_stent", false)
			}
		}
		survProb := modern.AcuteMISurvivalProb(cc.HealthcareRegime, pc.AgeYears, emergencyPCI)
		if choiceID == "delay_care" {
			survProb *= 0.65
		}
		rng := kernel.SplitRNG(ws.Seed, "acute_mi_resolve", actor.ID, ws.Clock.Tick)
		if rng.Float64() < survProb {
			if hc.CardiacRehab == nil {
				hc.CardiacRehab = &modern.CardiacRehabState{}
			}
			hc.CardiacRehab.EventsCount++
			hc.CardiacRehab.LastEventTick = ws.Clock.Tick
			hc.CardiacRehab.StentPlaced = hc.CardiacRehab.StentPlaced || emergencyPCI
			hc.CardiacRehab.SecondaryMedsActive = choiceID != "delay_care"
			hc.CardiacRehab.Active = choiceID != "delay_care"
			hc.CardiacRehab.MonthsLeft = 6
			actor.BaseStats["core:stat:health"] = kernel.Clamp(actor.BaseStats["core:stat:health"]-12.0, 15, 100)
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_mi_survived", nil), nil)
		} else {
			actor.Alive = false
			pc.DeathTick = ws.Clock.Tick
			pc.DeathCauseKey = modern.DeathCauseCardiovascular
			_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		}
		_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)

	case modern.StoryletClinicalTransplantOffer:
		if hc.OrganFailure != nil && (choiceID == "accept_transplant" || choiceID == "living_kin_donor") {
			hc.OrganFailure.Transplanted = true
			hc.OrganFailure.OnDialysis = false
			hc.OrganFailure.OnWaitlist = false
			hc.OrganFailure.TransplantTick = ws.Clock.Tick
			hc.OrganFailure.ImmunosuppressActive = true
			actor.BaseStats["core:stat:health"] = kernel.Clamp(actor.BaseStats["core:stat:health"]+18.0, 0, 100)
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_transplant_complete", nil), nil)
			_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)
		}

	case modern.StoryletClinicalDentalEmergency:
		if hc.RoutineHabits == nil {
			hc.RoutineHabits = &modern.RoutineHealthHabits{}
		}
		switch choiceID {
		case "emergency_dentist":
			cost, _ := e.actorHealthServiceCost(ws, actor, &city, &cc, modern.DentalEmergencyUSD, true)
			if cost > 0 && cc.HouseholdPoolID != 0 && ws.Ledger.Balance(actor.ID, cc.Currency) >= cost {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, cost, "health:dental_emergency", false)
			}
			hc.RoutineHabits.DentalNeglectMonths = 0
		case "public_extraction":
			hc.RoutineHabits.DentalNeglectMonths = 0
			actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]+4.0, 0, 100)
		default:
			actor.BaseStats["core:stat:health"] = kernel.Clamp(actor.BaseStats["core:stat:health"]-3.0, 0, 100)
		}
		_ = kernel.SetComponent(actor, e.Components, modern.CompHealth, hc)

	case modern.StoryletHikikomoriOutreach:
		if pc.Disability != nil && pc.Disability.HikikomoriActive {
			if choiceID == "community_outreach" || choiceID == "remote_step" {
				pc.Disability.HikikomoriReentryStage++
				if pc.Disability.HikikomoriReentryStage >= 3 {
					pc.Disability.HikikomoriActive = false
					ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_hikikomori_recovered", nil), nil)
				}
			}
			_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		}

	case modern.StoryletWorkplaceHarassment:
		switch choiceID {
		case "report_hr_union":
			actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]+4.0, 0, 100)
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.v2190_harassment_hr", nil), nil)
		case "regulator_civil_claim":
			claimUSD := kernel.Amount(math.Round(math.Max(1_500_000, cc.GDPPerCapitaUSD*65)))
			pc.ActiveCivilCases = append(pc.ActiveCivilCases, modern.CivilLawsuit{
				CaseID:          fmt.Sprintf("civil_harass_%d_%d", actor.ID, ws.Clock.Tick),
				Kind:            modern.CivilKindWrongfulTerm,
				Role:            modern.CivilRolePlaintiff,
				CountryISO3:     cc.ISO3,
				ClaimUSD:        claimUSD,
				SettlementUSD:   modern.CivilLawsuitSettlementUSD(claimUSD),
				RetainedCounsel: pc.LegalDefenseTier > 0,
				FiledTick:       ws.Clock.Tick,
				ResolveTick:     ws.Clock.Tick + modern.CivilCaseDurationTicks,
				WinOdds:         0.58,
			})
			_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.v2190_harassment_claim_filed", nil), nil)
		default: // quiet_exit
			actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]+6.0, 0, 100)
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.v2190_harassment_quiet_exit", nil), nil)
		}

	case modern.StoryletWrongfulConvictionAlert:
		if choiceID == "innocence_appeal" {
			raw, _ := json.Marshal(AppealWrongfulConvictionPayload{ConvictionID: pc.WrongfulConvictionID})
			if plan, pErr := (&appealWrongfulConvictionHandler{eng: e}).Plan(ws, raw); pErr == nil {
				_ = (&appealWrongfulConvictionHandler{eng: e}).Execute(ctx, plan)
			}
		}

	case modern.StoryletDeportationOrderNotice:
		if choiceID == "appeal_hardship" {
			if plan, pErr := (&appealDeportationHandler{eng: e}).Plan(ws, nil); pErr == nil {
				_ = (&appealDeportationHandler{eng: e}).Execute(ctx, plan)
			}
		} else {
			e.executeDeportationRemoval(ws, actor, &pc)
			_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
			ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.v2190_deportation_executed", nil), nil)
		}

	case modern.StoryletCivicJuryDuty:
		switch choiceID {
		case "serve_jury":
			actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]+2.0, -100, 100)
			if cc.TreasuryID != 0 {
				stipend := modern.ConvertCurrencyFX(ws, 15_000, ws.ReserveCurrency(), cc.Currency)
				if stipend > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, actor.ID, cc.Currency, stipend, "civic:jury_stipend", true)
				}
			}
			ctx.RecordChronicle("civic", kernel.NewTextRef("modern.chron.v2190_jury_served", nil), nil)
		case "skip_summons":
			fine := modern.ConvertCurrencyFX(ws, 35_000, ws.ReserveCurrency(), cc.Currency)
			if fine > 0 && cc.TreasuryID != 0 && ws.Ledger.Balance(actor.ID, cc.Currency) >= fine {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.TreasuryID, cc.Currency, fine, "civic:jury_fine", false)
			}
			ctx.RecordChronicle("civic", kernel.NewTextRef("modern.chron.v2190_jury_fined", nil), nil)
		default:
			ctx.RecordChronicle("civic", kernel.NewTextRef("modern.chron.v2190_jury_deferred", nil), nil)
		}
	}
}
