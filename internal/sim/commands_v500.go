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

// v5.0.0 two-phase command identifiers (6-axis discrimination recourse, gender institutions,
// work FTE schedules, COBRA/ACA, student-loan IDR/PSLF, hukou points, public housing queues,
// frozen deposit cash-out, trailing-spouse EAD & Hague child-relocation consent).
const (
	CmdFileDiscriminationClaim = "file_discrimination_claim"
	CmdUndergroundStudy        = "underground_study"
	CmdSetWorkSchedule         = "set_work_schedule"
	CmdManageHealthCoverage    = "manage_health_coverage"
	CmdSetStudentLoanPlan      = "set_student_loan_plan"
	CmdApplyHukouPoints        = "apply_hukou_points"
	CmdApplyPublicHousingQueue = "apply_public_housing_queue"
	CmdWithdrawFrozenDeposit   = "withdraw_frozen_deposit"
	CmdRequestSpouseEAD        = "request_spouse_ead"
	CmdRequestHagueConsent     = "request_hague_consent"
)

func (e *Engine) registerV500Commands() {
	e.registerCommandBindings([]commandBinding{
		{CmdFileDiscriminationClaim, &fileDiscriminationClaimHandler{eng: e}},
		{CmdUndergroundStudy, &undergroundStudyHandler{eng: e}},
		{CmdSetWorkSchedule, &setWorkScheduleHandler{eng: e}},
		{CmdManageHealthCoverage, &manageHealthCoverageHandler{eng: e}},
		{CmdSetStudentLoanPlan, &setStudentLoanPlanHandler{eng: e}},
		{CmdApplyHukouPoints, &applyHukouPointsHandler{eng: e}},
		{CmdApplyPublicHousingQueue, &applyPublicHousingQueueHandler{eng: e}},
		{CmdWithdrawFrozenDeposit, &withdrawFrozenDepositHandler{eng: e}},
		{CmdRequestSpouseEAD, &requestSpouseEADHandler{eng: e}},
		{CmdRequestHagueConsent, &requestHagueConsentHandler{eng: e}},
	})
}

// =============================================================================
// 1. file_discrimination_claim (ADR-0008 §4.3 — EEOC / Equality Tribunal)
// =============================================================================

type FileDiscriminationClaimPayload struct {
	Axis          string `json:"axis,omitempty"`          // sexism|ageism|racism_caste_foreigner|classism|ableism|religion
	TargetDomain  string `json:"target_domain,omitempty"` // employment|housing|credit|education
	RetainCounsel bool   `json:"retain_counsel,omitempty"`
}

type fileDiscriminationClaimPlan struct {
	ActorID               kernel.EntityID
	HHPoolID              kernel.EntityID
	Currency              kernel.ResourceID
	CountryISO3           string
	Axis                  string
	TargetDomain          string
	ClaimUSD              kernel.Amount
	SettlementUSD         kernel.Amount
	UpfrontLocal          kernel.Amount
	DepthUSD              kernel.Amount
	RetainCounsel         bool
	WinOdds               float64
	RetaliationRisk       float64
	ReinstatementEligible bool
	EvidenceStreak        int
	ClassroomSafe         bool
}

type fileDiscriminationClaimHandler struct{ eng *Engine }

var validBiasAxes = []string{
	modern.BiasAxisSexism,
	modern.BiasAxisAgeism,
	modern.BiasAxisRacismCasteForeigner,
	modern.BiasAxisClassism,
	modern.BiasAxisAbleism,
	modern.BiasAxisReligion,
}

func (h *fileDiscriminationClaimHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p FileDiscriminationClaimPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if len(pc.ActiveCivilCases) >= modern.MaxActiveCivilCases {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_civil_docket_full", Status: wire.ActionStatusBlocked, Detail: "civil_docket_full"}
	}
	if pc.CivilCooldowns != nil && pc.CivilCooldowns[modern.CivilKindDiscrimination] > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: int(pc.CivilCooldowns[modern.CivilKindDiscrimination] - state.Clock.Tick),
			Detail:         "civil_cooldown",
		}
	}

	axis := strings.ToLower(strings.TrimSpace(p.Axis))
	if axis == "" {
		axis = modern.BiasAxisSexism
	}
	if !slices.Contains(validBiasAxes, axis) {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_invalid_bias_axis", Status: wire.ActionStatusBlocked, Detail: "invalid_bias_axis"}
	}
	domain := strings.ToLower(strings.TrimSpace(p.TargetDomain))
	if domain == "" {
		domain = "employment"
	}
	if domain != "employment" && domain != "housing" && domain != "credit" && domain != "education" {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_invalid_claim_domain", Status: wire.ActionStatusBlocked, Detail: "invalid_claim_domain"}
	}

	var monthlyIncUSD kernel.Amount
	employed := false
	sectorID := "consumer"
	rung := 1
	isMNC := false
	if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); okC && car.EmployerID != 0 {
		employed = true
		sectorID = car.SectorID
		rung = car.Rung
		monthlyIncUSD = modern.ConvertCurrencyFX(state, car.MonthlySalary, car.Currency, kernel.ReserveCurrency)
		if fEnt := state.Entities.Get(car.EmployerID); fEnt != nil {
			if fc, okF, _ := kernel.BorrowComponent[modern.FirmComponent](fEnt, h.eng.Components, modern.CompFirm); okF {
				isMNC = fc.MNCGroupID != ""
			}
		}
	}

	claimUSD := modern.CivilLawsuitBaseClaimUSD(modern.CivilKindDiscrimination, cc.GDPPerCapitaUSD, monthlyIncUSD)
	settleUSD := modern.CivilLawsuitSettlementUSD(claimUSD)
	retainerActive := pc.TaxRetainerActive || actorHasTaxRetainerItem(state, h.eng.Components, actor.ID)
	upfrontUSD := civilPlaintiffFilingCostUSD(modern.CivilKindDiscrimination, claimUSD, retainerActive, p.RetainCounsel)
	upfrontLocal := civilUSDToLocal(state, h.eng.Components, upfrontUSD, cc.Currency)
	if upfrontLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, upfrontLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: upfrontLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient cash to file civil lawsuit",
		}
	}

	gProf := modern.GenderInstitutionProfileForISO3(cc.ISO3, state.Clock.Year(state.Clock.Tick))
	winOdds := modern.ComputeDiscriminationClaimWinOdds(
		cc.RuleOfLaw,
		(gProf.WBLWorkplace+gProf.WBLPay)/2.0,
		pc.DiscriminationEvidenceStreak,
		pc.UnionActive,
		p.RetainCounsel || retainerActive,
	)
	biasOut := modern.EvaluateStructuralBias(modern.BuildBiasContext(state, h.eng.Components, actor, pc, city, cc, sectorID, rung, isMNC, h.eng.contentFilter, h.eng.leaveOutFrightening))

	retalRisk := 0.0
	if domain == "employment" && employed {
		retalRisk = kernel.Clamp(0.28*(1.0-kernel.Clamp(cc.RuleOfLaw, 0, 100)/140.0), 0.04, 0.30)
		if pc.UnionActive {
			retalRisk *= 0.65
		}
		if h.eng.leaveOutFrightening || h.eng.contentFilter == modern.ContentFilterClassroom {
			retalRisk *= 0.50
		}
	}

	factors := []wire.OddsFactorDTO{
		{Source: wire.LocalizedText{Key: "modern.odds.rule_of_law", Text: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.odds.rule_of_law", nil))}, Delta: (cc.RuleOfLaw - 50.0) / 200.0},
	}
	if pc.UnionActive {
		factors = append(factors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: "modern.odds.union_support", Text: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.odds.union_support", nil))},
			Delta:  0.09,
		})
	}
	if biasOut.DocumentaryFramingNote != "" {
		factors = append(factors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: biasOut.DocumentaryFramingNote, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(biasOut.DocumentaryFramingNote, nil))},
			Delta:  0,
		})
	}

	awardLocal := civilUSDToLocal(state, h.eng.Components, claimUSD, cc.Currency)
	return ActionPlan{
		CommandType: CmdFileDiscriminationClaim,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(state.Ledger.Balance(actor.ID, cc.Currency), cc.Currency),
				After:  "-" + h.eng.FormatDisplayMoney(upfrontLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(upfrontLocal, cc.Currency),
			},
		},
		OnSuccess: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.civil_award", nil),
				Before: h.eng.FormatDisplayMoney(0, cc.Currency),
				After:  h.eng.FormatDisplayMoney(awardLocal, cc.Currency),
				Delta:  "+" + h.eng.FormatDisplayMoney(awardLocal, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      winOdds,
			Factors:       factors,
			FinalOdds:     winOdds,
			Deterministic: false,
		},
		InternalData: fileDiscriminationClaimPlan{
			ActorID:               actor.ID,
			HHPoolID:              cc.HouseholdPoolID,
			Currency:              cc.Currency,
			CountryISO3:           cc.ISO3,
			Axis:                  axis,
			TargetDomain:          domain,
			ClaimUSD:              claimUSD,
			SettlementUSD:         settleUSD,
			UpfrontLocal:          upfrontLocal,
			DepthUSD:              max(city.MonthlyDepthUSD, 1_000_000_000),
			RetainCounsel:         p.RetainCounsel || retainerActive,
			WinOdds:               winOdds,
			RetaliationRisk:       retalRisk,
			ReinstatementEligible: domain == "employment",
			EvidenceStreak:        pc.DiscriminationEvidenceStreak,
			ClassroomSafe:         h.eng.contentFilter == modern.ContentFilterClassroom || h.eng.leaveOutFrightening,
		},
	}, nil
}

func (h *fileDiscriminationClaimHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(fileDiscriminationClaimPlan)
	if !ok {
		return fmt.Errorf("%w: invalid file_discrimination_claim plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	if p.UpfrontLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.UpfrontLocal, p.DepthUSD, "civil:discrimination_filing"); err != nil {
			return err
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	caseID := fmt.Sprintf("civil_disc_%d_%d", ws.Clock.Tick, len(pc.ActiveCivilCases)+1)
	pc.ActiveCivilCases = append(pc.ActiveCivilCases, modern.CivilLawsuit{
		CaseID:                caseID,
		Kind:                  modern.CivilKindDiscrimination,
		Role:                  modern.CivilRolePlaintiff,
		CountryISO3:           p.CountryISO3,
		ClaimUSD:              p.ClaimUSD,
		SettlementUSD:         p.SettlementUSD,
		RetainedCounsel:       p.RetainCounsel,
		FiledTick:             ws.Clock.Tick,
		ResolveTick:           ws.Clock.Tick + modern.CivilCaseDurationTicks,
		WinOdds:               p.WinOdds,
		Axis:                  p.Axis,
		EvidenceStreak:        p.EvidenceStreak,
		RetaliationRisk:       p.RetaliationRisk,
		ReinstatementEligible: p.ReinstatementEligible,
	})
	if pc.CivilCooldowns == nil {
		pc.CivilCooldowns = make(map[string]kernel.Tick)
	}
	pc.CivilCooldowns[modern.CivilKindDiscrimination] = ws.Clock.Tick + 12
	pc.DiscriminationEvidenceStreak++

	// Non-graphic workplace retaliation check (damped by RuleOfLaw & Union).
	if p.RetaliationRisk > 0 && kernel.SplitRNG(ws.Seed, "disc_retaliation", p.ActorID, ws.Clock.Tick).Float64() < p.RetaliationRisk {
		actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]+6.0, 0, 100)
		if !p.ClassroomSafe {
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.discrimination_retaliation", nil), nil)
		}
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.discrimination_claim_filed", map[string]kernel.ParamValue{
		"Claim": kernel.MoneyValParam(p.ClaimUSD, kernel.ReserveCurrency),
	}), nil)
	return nil
}

// =============================================================================
// 2. underground_study (AFG Female Education Ban Counter-Action)
// =============================================================================

type UndergroundStudyPayload struct {
	Channel string `json:"channel,omitempty"` // home_circle|radio_online|foreign_correspondence
}

type undergroundStudyPlan struct {
	ActorID       kernel.EntityID
	Channel       string
	EduGain       float64
	DetectProb    float64
	ClassroomSafe bool
}

type undergroundStudyHandler struct{ eng *Engine }

func (h *undergroundStudyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p UndergroundStudyPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 12 {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_underground_age", Status: wire.ActionStatusAgeLocked, MinAge: 12}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	prof := modern.GenderInstitutionProfileForISO3(cc.ISO3, state.Clock.Year(state.Clock.Tick))
	isFemale := pc.BiologicalSex == modern.BioSexFemale || pc.GenderIdentity == modern.GenderWoman
	if !isFemale || prof.FemaleEduBanLevel != modern.FemaleEduBanSecondaryPlus {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.v500_underground_not_needed",
			Status: wire.ActionStatusPrereq,
			Detail: "underground_study_not_needed",
		}
	}
	ch := strings.ToLower(strings.TrimSpace(p.Channel))
	if ch == "" {
		ch = modern.UndergroundChannelHomeCircle
	}
	var eduGain, detectProb float64
	switch ch {
	case modern.UndergroundChannelHomeCircle:
		eduGain, detectProb = 3.0, 0.08
	case modern.UndergroundChannelRadioOnline:
		eduGain, detectProb = 2.5, 0.04
	case modern.UndergroundChannelForeignCorrespondenc:
		eduGain, detectProb = 4.0, 0.06
	default:
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_invalid_study_channel", Status: wire.ActionStatusBlocked, Detail: "invalid_study_channel"}
	}
	safe := h.eng.contentFilter == modern.ContentFilterClassroom || h.eng.leaveOutFrightening
	if safe {
		detectProb = 0
	}
	curEdu := actor.BaseStats["core:stat:education"]
	return ActionPlan{
		CommandType: CmdUndergroundStudy,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.education", nil),
			Before: fmt.Sprintf("%.0f", curEdu),
			After:  fmt.Sprintf("%.0f", clampFloat(curEdu+eduGain, 0, 100)),
			Delta:  fmt.Sprintf("+%.1f", eduGain),
		}},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      1.0 - detectProb,
			FinalOdds:     1.0 - detectProb,
			Deterministic: detectProb == 0,
		},
		InternalData: undergroundStudyPlan{
			ActorID:       actor.ID,
			Channel:       ch,
			EduGain:       eduGain,
			DetectProb:    detectProb,
			ClassroomSafe: safe,
		},
	}, nil
}

func (h *undergroundStudyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(undergroundStudyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid underground_study plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	eduCap := modern.SoftCapFor(pc.Innate.Normalized().Intellect)
	gain := modern.ApplySoftCapGain(actor.BaseStats["core:stat:education"], p.EduGain, modern.EduRateMult(pc.Innate, pc.CongenitalTraits), eduCap)
	actor.BaseStats["core:stat:education"] = kernel.Clamp(actor.BaseStats["core:stat:education"]+gain, 0, 100)
	pc.UndergroundStudyCount++
	if p.DetectProb > 0 && kernel.SplitRNG(ws.Seed, "underground_study_patrol", p.ActorID, ws.Clock.Tick).Float64() < p.DetectProb {
		actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]+10.0, 0, 100)
		ctx.RecordChronicle("education", kernel.NewTextRef("modern.chron.underground_study_disrupted", nil), nil)
	} else {
		ctx.RecordChronicle("education", kernel.NewTextRef("modern.chron.underground_study_completed", map[string]kernel.ParamValue{
			"Count": kernel.IntParam(int64(pc.UndergroundStudyCount)),
		}), nil)
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// =============================================================================
// 3. set_work_schedule (WorkFTEBps: 50 | 60 | 80 | 100)
// =============================================================================

type SetWorkSchedulePayload struct {
	FTEPct int `json:"fte_pct"` // 50, 60, 80, or 100
}

type setWorkSchedulePlan struct {
	ActorID kernel.EntityID
	PrevBps int
	NextBps int
}

type setWorkScheduleHandler struct{ eng *Engine }

func (h *setWorkScheduleHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetWorkSchedulePayload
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
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	if !okCar || car.EmployerID == 0 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeNotEmployed, Status: wire.ActionStatusPrereq}
	}
	if p.FTEPct != 50 && p.FTEPct != 60 && p.FTEPct != 80 && p.FTEPct != 100 {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_invalid_fte", Status: wire.ActionStatusBlocked, Detail: "invalid_fte_pct"}
	}
	prevBps := modern.EffectiveWorkFTEBps(pc)
	nextBps := p.FTEPct * 100
	return ActionPlan{
		CommandType: CmdSetWorkSchedule,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.work_schedule", nil),
			Before: fmt.Sprintf("%d%%", prevBps/100),
			After:  fmt.Sprintf("%d%%", p.FTEPct),
			Delta:  fmt.Sprintf("%+d%%", p.FTEPct-prevBps/100),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setWorkSchedulePlan{ActorID: actor.ID, PrevBps: prevBps, NextBps: nextBps},
	}, nil
}

func (h *setWorkScheduleHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setWorkSchedulePlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_work_schedule plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.WorkFTEBps = p.NextBps
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.work_schedule_updated", map[string]kernel.ParamValue{
		"FTE": kernel.IntParam(int64(p.NextBps / 100)),
	}), nil)
	return nil
}

// =============================================================================
// 4. manage_health_coverage (USA / MEP COBRA vs ACA Marketplace vs Uninsured)
// =============================================================================

type ManageHealthCoveragePayload struct {
	PlanKind string `json:"plan_kind"` // cobra|aca_marketplace|uninsured
}

type manageHealthCoveragePlan struct {
	ActorID    kernel.EntityID
	PrevKind   string
	NextKind   string
	COBRAMonth int
}

type manageHealthCoverageHandler struct{ eng *Engine }

func (h *manageHealthCoverageHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ManageHealthCoveragePayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if cc.HealthcareRegime != modern.HealthRegimeMEP {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_cobra_mep_only", Status: wire.ActionStatusBlocked, Detail: "cobra_mep_only"}
	}
	kind := strings.ToLower(strings.TrimSpace(p.PlanKind))
	if kind != modern.HealthCoverageCOBRA && kind != modern.HealthCoverageACAMarketplace && kind != modern.HealthCoverageUninsured {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_invalid_health_plan", Status: wire.ActionStatusBlocked, Detail: "invalid_health_plan"}
	}
	cobraMo := pc.COBRAMonthsLeft
	if kind == modern.HealthCoverageCOBRA {
		recentLayoff := pc.LastLayoffTick > 0 && state.Clock.Tick >= pc.LastLayoffTick && state.Clock.Tick-pc.LastLayoffTick <= 6
		if cobraMo <= 0 && !recentLayoff {
			return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_cobra_requires_separation", Status: wire.ActionStatusPrereq, Detail: "cobra_requires_separation"}
		}
		if cobraMo <= 0 {
			cobraMo = modern.COBRAMaxWindowMonth
		}
	}
	prev := pc.COBRACoverageKind
	if prev == "" {
		prev = modern.HealthCoverageUninsured
	}
	return ActionPlan{
		CommandType: CmdManageHealthCoverage,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.health_coverage", nil),
			Before: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.v500.coverage."+prev, nil)),
			After:  h.eng.RenderTextRef("en", kernel.NewTextRef("modern.v500.coverage."+kind, nil)),
			Delta:  h.eng.RenderTextRef("en", kernel.NewTextRef("modern.v500.coverage."+kind, nil)),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: manageHealthCoveragePlan{ActorID: actor.ID, PrevKind: prev, NextKind: kind, COBRAMonth: cobraMo},
	}, nil
}

func (h *manageHealthCoverageHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(manageHealthCoveragePlan)
	if !ok {
		return fmt.Errorf("%w: invalid manage_health_coverage plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.COBRACoverageKind = p.NextKind
	if p.NextKind == modern.HealthCoverageCOBRA {
		pc.COBRAMonthsLeft = p.COBRAMonth
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.health_coverage_changed", map[string]kernel.ParamValue{
		"Plan": kernel.RefParam(kernel.NewTextRef("modern.v500.coverage."+p.NextKind, nil)),
	}), nil)
	return nil
}

// =============================================================================
// 5. set_student_loan_plan (standard | idr_10pct | pslf_public)
// =============================================================================

type SetStudentLoanPlanPayload struct {
	Plan string `json:"plan"` // standard|idr_10pct|pslf_public
}

type setStudentLoanPlanInternal struct {
	ActorID  kernel.EntityID
	PrevPlan string
	NextPlan string
}

type setStudentLoanPlanHandler struct{ eng *Engine }

func (h *setStudentLoanPlanHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetStudentLoanPlanPayload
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
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	plan := strings.ToLower(strings.TrimSpace(p.Plan))
	if plan != modern.StudentLoanPlanStandard && plan != modern.StudentLoanPlanIDR10Pct && plan != modern.StudentLoanPlanPSLF {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_invalid_student_loan_plan", Status: wire.ActionStatusBlocked, Detail: "invalid_student_loan_plan"}
	}
	hasLoan := len(pc.PendingStudentLoans) > 0 || len(pc.ActiveICLLoans) > 0
	if !hasLoan && state.Contracts != nil {
		for _, c := range state.Contracts.ActiveOutflows() {
			if c.Payer == actor.ID && strings.HasPrefix(c.Kind, "student_loan") {
				hasLoan = true
				break
			}
		}
	}
	if !hasLoan {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_no_student_loan", Status: wire.ActionStatusPrereq, Detail: "no_student_loan"}
	}
	prev := pc.StudentLoanRepaymentPlan
	if prev == "" {
		prev = modern.StudentLoanPlanStandard
	}
	return ActionPlan{
		CommandType: CmdSetStudentLoanPlan,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.student_loan_plan", nil),
			Before: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.v500.loan_plan."+prev, nil)),
			After:  h.eng.RenderTextRef("en", kernel.NewTextRef("modern.v500.loan_plan."+plan, nil)),
			Delta:  h.eng.RenderTextRef("en", kernel.NewTextRef("modern.v500.loan_plan."+plan, nil)),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setStudentLoanPlanInternal{ActorID: actor.ID, PrevPlan: prev, NextPlan: plan},
	}, nil
}

func (h *setStudentLoanPlanHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setStudentLoanPlanInternal)
	if !ok {
		return fmt.Errorf("%w: invalid set_student_loan_plan plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.StudentLoanRepaymentPlan = p.NextPlan
	for i := range pc.ActiveICLLoans {
		pc.ActiveICLLoans[i].RepaymentPlan = p.NextPlan
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.student_loan_plan_changed", map[string]kernel.ParamValue{
		"Plan": kernel.RefParam(kernel.NewTextRef("modern.v500.loan_plan."+p.NextPlan, nil)),
	}), nil)
	return nil
}

// =============================================================================
// 6. apply_hukou_points (CHN Rural -> Urban Hukou Conversion)
// =============================================================================

type ApplyHukouPointsPayload struct {
	TargetCityID kernel.EntityID `json:"target_city_id,omitempty"`
}

type applyHukouPointsPlan struct {
	ActorID      kernel.EntityID
	TargetCityID kernel.EntityID
	Points       int
	Required     int
}

type applyHukouPointsHandler struct{ eng *Engine }

func (h *applyHukouPointsHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ApplyHukouPointsPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if !modern.IsHukouRuralStratum(cc.ISO3, pc.SocialStratum) {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_hukou_not_rural", Status: wire.ActionStatusPrereq, Detail: "hukou_not_rural"}
	}
	targetCityID := p.TargetCityID
	targetCity := city
	if targetCityID != 0 && targetCityID != pc.ResidenceCityID {
		if cEnt := state.Entities.Get(targetCityID); cEnt != nil && cEnt.Kind == kernel.KindCity {
			if tc, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, h.eng.Components, modern.CompCity); okC {
				targetCity = tc
			}
		}
	} else {
		targetCityID = pc.ResidenceCityID
	}
	tenure := 0
	if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); okC && car.EmployerID != 0 {
		tenure = car.TenureMonths
	}
	ownsHome := h.eng.actorOwnsPrimaryHome(actor.ID, targetCityID)
	pts := modern.ComputeHukouPoints(pc, actor.BaseStats["core:stat:education"], tenure, ownsHome)
	req := modern.HukouPointsRequired(targetCity.SettlementTier)
	if pts < req {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.hukou_points_insufficient",
			Status: wire.ActionStatusPrereq,
			Detail: "hukou_points_insufficient",
		}
	}
	return ActionPlan{
		CommandType: CmdApplyHukouPoints,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.hukou", nil),
			Before: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.v500.hukou.rural", nil)),
			After:  h.eng.RenderTextRef("en", kernel.NewTextRef("modern.v500.hukou.urban", nil)),
			Delta:  fmt.Sprintf("%d/%d", pts, req),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: applyHukouPointsPlan{ActorID: actor.ID, TargetCityID: targetCityID, Points: pts, Required: req},
	}, nil
}

func (h *applyHukouPointsHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(applyHukouPointsPlan)
	if !ok {
		return fmt.Errorf("%w: invalid apply_hukou_points plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.SocialStratum = modern.StratumCHNHukouUrban
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.hukou_converted", map[string]kernel.ParamValue{
		"City": kernel.EntityParam(p.TargetCityID),
	}), nil)
	return nil
}

// =============================================================================
// 7. apply_public_housing_queue (SGP HDB BTO / EU Social Housing / Student Coop)
// =============================================================================

type ApplyPublicHousingQueuePayload struct {
	Scheme string `json:"scheme"` // sgp_hdb_bto|eu_social_housing|student_coop
}

type applyPublicHousingQueuePlan struct {
	ActorID kernel.EntityID
	Scheme  string
}

type applyPublicHousingQueueHandler struct{ eng *Engine }

func (h *applyPublicHousingQueueHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ApplyPublicHousingQueuePayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if pc.PublicHousingQueueScheme != "" {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_already_in_housing_queue", Status: wire.ActionStatusInProgress, Detail: "already_in_housing_queue"}
	}
	scheme := strings.ToLower(strings.TrimSpace(p.Scheme))
	switch scheme {
	case modern.PublicHousingSGPBTO:
		isMarried, _ := modern.HasActiveLegalMarriage(state, actor.ID)
		if okBTO, errCode := modern.EvaluateHDBBTOEligibility(cc.ISO3, pc.AgeYears, isMarried); !okBTO {
			return ActionPlan{}, &ActionBlockedError{Code: ErrorCode(errCode), Status: wire.ActionStatusPrereq, Detail: errCode}
		}
	case modern.PublicHousingEUSocial:
		if !strings.Contains(strings.ToLower(cc.Region), "europ") && modern.CountryEducationRegion(cc.ISO3) != modern.EduRegionBolognaEU {
			return ActionPlan{}, &ActionBlockedError{Code: "modern.err.public_housing_scheme_unavailable", Status: wire.ActionStatusBlocked, Detail: "public_housing_scheme_unavailable"}
		}
	case modern.PublicHousingStudentCo:
		if len(pc.EffectiveEnrolledDegrees()) == 0 {
			return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_student_coop_requires_enrollment", Status: wire.ActionStatusPrereq, Detail: "student_coop_requires_enrollment"}
		}
	default:
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.public_housing_scheme_unavailable", Status: wire.ActionStatusBlocked, Detail: "public_housing_scheme_unavailable"}
	}
	return ActionPlan{
		CommandType: CmdApplyPublicHousingQueue,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.public_housing", nil),
			Before: "-",
			After:  h.eng.RenderTextRef("en", kernel.NewTextRef("modern.v500.scheme."+scheme, nil)),
			Delta:  "+1",
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: applyPublicHousingQueuePlan{ActorID: actor.ID, Scheme: scheme},
	}, nil
}

func (h *applyPublicHousingQueueHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(applyPublicHousingQueuePlan)
	if !ok {
		return fmt.Errorf("%w: invalid apply_public_housing_queue plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.PublicHousingQueueScheme = p.Scheme
	pc.PublicHousingQueueTicks = 1
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("housing", kernel.NewTextRef("modern.chron.public_housing_queued", map[string]kernel.ParamValue{
		"Scheme": kernel.RefParam(kernel.NewTextRef("modern.v500.scheme."+p.Scheme, nil)),
	}), nil)
	return nil
}

// =============================================================================
// 8. withdraw_frozen_deposit (LBN Lollar 85% Haircut Cash-Out, SFC-Conserved)
// =============================================================================

type WithdrawFrozenDepositPayload struct {
	AmountLocal   kernel.Amount `json:"amount_local"`
	AcceptHaircut bool          `json:"accept_haircut"`
}

type withdrawFrozenDepositPlan struct {
	ActorID     kernel.EntityID
	HHPoolID    kernel.EntityID
	Currency    kernel.ResourceID
	WithdrawAmt kernel.Amount
	PayoutAmt   kernel.Amount
}

type withdrawFrozenDepositHandler struct{ eng *Engine }

func (h *withdrawFrozenDepositHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p WithdrawFrozenDepositPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if pc.FrozenDepositLocal <= 0 {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_no_frozen_deposit", Status: wire.ActionStatusPrereq, Detail: "no_frozen_deposit"}
	}
	if !p.AcceptHaircut {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_accept_haircut_required", Status: wire.ActionStatusPrereq, Detail: "accept_haircut_required"}
	}
	amt := p.AmountLocal
	if amt <= 0 || amt > pc.FrozenDepositLocal {
		amt = pc.FrozenDepositLocal
	}
	ccy := pc.FrozenDepositCurrency
	if ccy == "" {
		ccy = cc.Currency
	}
	payout := modern.LollarHaircutPayout(amt)
	return ActionPlan{
		CommandType: CmdWithdrawFrozenDeposit,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.frozen_deposit", nil),
			Before: h.eng.FormatDisplayMoney(pc.FrozenDepositLocal, ccy),
			After:  h.eng.FormatDisplayMoney(pc.FrozenDepositLocal-amt, ccy),
			Delta:  "+" + h.eng.FormatDisplayMoney(payout, ccy),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: withdrawFrozenDepositPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: ccy, WithdrawAmt: amt, PayoutAmt: payout,
		},
	}, nil
}

func (h *withdrawFrozenDepositHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(withdrawFrozenDepositPlan)
	if !ok {
		return fmt.Errorf("%w: invalid withdraw_frozen_deposit plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	if p.PayoutAmt > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Currency, p.PayoutAmt, "banking:lollar_cashout", true); err != nil {
			return err
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.FrozenDepositLocal = max(0, pc.FrozenDepositLocal-p.WithdrawAmt)
	if pc.FrozenDepositLocal == 0 {
		pc.FrozenDepositCurrency = ""
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.lollar_deposit_withdrawn", map[string]kernel.ParamValue{
		"Payout": kernel.MoneyValParam(p.PayoutAmt, p.Currency),
	}), nil)
	return nil
}

// =============================================================================
// 9. request_spouse_ead (Trailing-Spouse Work-Permit EAD)
// =============================================================================

type RequestSpouseEADPayload struct{}

type requestSpouseEADPlan struct {
	ActorID    kernel.EntityID
	TreasuryID kernel.EntityID
	Currency   kernel.ResourceID
	FeeLocal   kernel.Amount
	DepthUSD   kernel.Amount
}

type requestSpouseEADHandler struct{ eng *Engine }

func (h *requestSpouseEADHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if len(payload) > 0 {
		var p RequestSpouseEADPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if pc.TrailingSpouseEADActive {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_ead_already_active", Status: wire.ActionStatusCompleted, Detail: "ead_already_active"}
	}
	av := modern.FindActiveVisa(pc.ActiveVisas, cc.ISO3, state.Clock.Tick)
	if av == nil || av.Kind != modern.VisaSpouseFamily {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_ead_requires_spouse_visa", Status: wire.ActionStatusPrereq, Detail: "ead_requires_spouse_visa"}
	}
	feeLocal := civilUSDToLocal(state, h.eng.Components, 41_000, cc.Currency) // $410 I-765 filing fee
	if feeLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: feeLocal, RequiredCcy: cc.Currency, Detail: "insufficient funds for visa"}
	}
	return ActionPlan{
		CommandType: CmdRequestSpouseEAD,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.work_authorization", nil),
			Before: "-",
			After:  "EAD",
			Delta:  "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: requestSpouseEADPlan{
			ActorID: actor.ID, TreasuryID: cc.TreasuryID, Currency: cc.Currency, FeeLocal: feeLocal, DepthUSD: max(city.MonthlyDepthUSD, 1_000_000_000),
		},
	}, nil
}

func (h *requestSpouseEADHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(requestSpouseEADPlan)
	if !ok {
		return fmt.Errorf("%w: invalid request_spouse_ead plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	if p.FeeLocal > 0 && p.TreasuryID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.FeeLocal, p.DepthUSD, "migration:spouse_ead_fee"); err != nil {
			return err
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.TrailingSpouseEADActive = true
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.spouse_ead_granted", nil), nil)
	return nil
}

// =============================================================================
// 10. request_hague_consent (Hague Convention Cross-Border Child Relocation Consent)
// =============================================================================

type RequestHagueConsentPayload struct {
	TargetISO3 string `json:"target_iso3,omitempty"`
}

type requestHagueConsentPlan struct {
	ActorID    kernel.EntityID
	TargetISO3 string
	Odds       float64
}

type requestHagueConsentHandler struct{ eng *Engine }

func (h *requestHagueConsentHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RequestHagueConsentPayload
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
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if pc.HagueConsentObtained {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_hague_already_obtained", Status: wire.ActionStatusCompleted, Detail: "hague_already_obtained"}
	}
	hasMinorWithCoParent := false
	coParentTrust := 60.0
	for _, ce := range state.Graph.Outgoing(actor.ID, kernel.RelChild) {
		if ch := state.Entities.Get(ce.To); ch != nil && ch.Alive {
			if cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](ch, h.eng.Components, modern.CompPerson); okC && cpc.AgeYears < 18 {
				if cpID := kernel.EntityID(ce.Meta["coparent_id"]); cpID != 0 && cpID != actor.ID {
					if cpEnt := state.Entities.Get(cpID); cpEnt != nil && cpEnt.Alive {
						hasMinorWithCoParent = true
						for _, rk := range []string{kernel.RelSpouse, kernel.RelPartner, kernel.RelExSpouse, kernel.RelExPartner} {
							if rids := state.Graph.FindBetween(actor.ID, cpID, rk); len(rids) > 0 {
								if rel := state.Graph.Get(rids[0]); rel != nil {
									coParentTrust = rel.Strength
									break
								}
							}
						}
						break
					}
				}
			}
		}
	}
	if !hasMinorWithCoParent {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.v500_hague_no_minor_coparent", Status: wire.ActionStatusPrereq, Detail: "hague_no_minor_coparent"}
	}
	odds := kernel.Clamp(0.45+coParentTrust/150.0, 0.35, 0.96)
	return ActionPlan{
		CommandType: CmdRequestHagueConsent,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.hague_consent", nil),
			Before: "-",
			After:  "Hague 1980",
			Delta:  fmt.Sprintf("%.0f%%", math.Round(odds*100)),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: odds, FinalOdds: odds, Deterministic: false},
		InternalData: requestHagueConsentPlan{
			ActorID: actor.ID, TargetISO3: strings.ToUpper(strings.TrimSpace(p.TargetISO3)), Odds: odds,
		},
	}, nil
}

func (h *requestHagueConsentHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(requestHagueConsentPlan)
	if !ok {
		return fmt.Errorf("%w: invalid request_hague_consent plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	if kernel.SplitRNG(ws.Seed, "hague_consent_v500", p.ActorID, ws.Clock.Tick).Float64() < p.Odds {
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
		pc.HagueConsentObtained = true
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.hague_consent_granted", nil), nil)
	} else {
		ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.hague_consent_denied", nil), nil)
	}
	return nil
}
