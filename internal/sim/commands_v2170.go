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
	"birthseed/internal/statsdb"
)

// Canonical v2.17.0 Wave H commands.
const (
	CmdEnterExamRetakeYear   = "enter_exam_retake_year"
	CmdSetSchoolOption       = "set_school_option"
	CmdApplySemesterExchange = "apply_semester_exchange"
	CmdStartGapYear          = "start_gap_year"
	CmdTakeCivilServiceExam  = "take_civil_service_exam"
	CmdApplyMilitaryAcademy  = "apply_military_academy"
)

const civilServiceCooldownKey = "exam:civil_service"

func (e *Engine) registerV2170Commands() {
	e.RegisterCommand(CmdEnterExamRetakeYear, &enterExamRetakeYearHandler{eng: e})
	e.RegisterCommand(CmdSetSchoolOption, &setSchoolOptionHandler{eng: e})
	e.RegisterCommand(CmdApplySemesterExchange, &applySemesterExchangeHandler{eng: e})
	e.RegisterCommand(CmdStartGapYear, &startGapYearHandler{eng: e})
	e.RegisterCommand(CmdTakeCivilServiceExam, &takeCivilServiceExamHandler{eng: e})
	e.RegisterCommand(CmdApplyMilitaryAcademy, &applyMilitaryAcademyHandler{eng: e})
}

// --- 1. enter_exam_retake_year (G1: 12m ronin / jaesu / fudu cram-school retake year) ---

type EnterExamRetakeYearPayload struct{}

type enterExamRetakePlan struct {
	ActorID    kernel.EntityID
	HHPoolID   kernel.EntityID
	Currency   kernel.ResourceID
	FeeLocal   kernel.Amount
	DepthUSD   kernel.Amount
	RetakeKey  string
	CountryISO string
}

type enterExamRetakeYearHandler struct{ eng *Engine }

func (h *enterExamRetakeYearHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if len(payload) > 0 {
		var p EnterExamRetakeYearPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated || modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "unavailable during incarceration or conscription"}
	}
	if pc.HasAnyEnrolledDegree() || len(pc.EarnedDegrees) > 0 {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.exam_retake_ineligible",
			Status: wire.ActionStatusCompleted,
			Detail: "modern.err.exam_retake_ineligible",
		}
	}
	if pc.AgeYears < 17 || pc.AgeYears > 24 || (!pc.SecondaryCompleted && pc.AgeYears < 18) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.exam_retake_ineligible",
			Status: wire.ActionStatusAgeLocked,
			MinAge: 17,
			MaxAge: 24,
			Detail: "modern.err.exam_retake_ineligible",
		}
	}
	if pc.ExamRetakeMonthsLeft > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "already enrolled in an exam retake year"}
	}
	if modern.ExceedsPhysicalBWCeiling(pc.BandwidthUsed, pc.BandwidthCap, modern.ExamRetakeBWCost) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "exceeds physical bandwidth ceiling"}
	}
	scaledW := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	feeLocal, _ := kernel.MulDiv(scaledW, 40, 100)
	if feeLocal < 15_000 {
		feeLocal = 15_000
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: feeLocal, RequiredCcy: cc.Currency,
			Detail: "insufficient cash for cram-school retake tuition",
		}
	}
	exam := modern.NationalExamForISO(cc.ISO3)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdEnterExamRetakeYear,
		GuaranteedDeltas: []PlanDelta{
			{
				Label: kernel.NewTextRef("modern.delta.exam_retake", nil),
				After: fmt.Sprintf("12m (+%d Load)", modern.ExamRetakeBWCost),
				Delta: "+12m cram loop",
			},
			{
				Label:    kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before:   h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:    h.eng.FormatDisplayMoney(bal-feeLocal, cc.Currency),
				Delta:    "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
				DeltaRef: signedMoneyBilingualRef(h.eng, -feeLocal, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: enterExamRetakePlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			FeeLocal: feeLocal, DepthUSD: city.MonthlyDepthUSD, RetakeKey: exam.RetakeLabelKey, CountryISO: cc.ISO3,
		},
	}, nil
}

func (h *enterExamRetakeYearHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(enterExamRetakePlan)
	if !ok {
		return fmt.Errorf("%w: invalid enter_exam_retake_year plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	if p.FeeLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.FeeLocal, maxAmount(p.DepthUSD, 1_000_000_000), "edu:exam_retake"); err != nil {
			return err
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.ExamRetakeMonthsLeft = modern.ExamRetakeDurationMonths
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.exam_retake_started", map[string]kernel.ParamValue{
		"Retake": kernel.RefParam(kernel.NewTextRef(p.RetakeKey, nil)),
	}), nil)
	return nil
}

// --- 2. set_school_option (G1: entry_timing | apply_magnet | bridge_evening | homeschool | futoko_recovery | club_tournament) ---

type SetSchoolOptionPayload struct {
	Action  string          `json:"action"` // entry_timing | apply_magnet | bridge_evening | homeschool | futoko_recovery | club_tournament
	Kind    string          `json:"kind,omitempty"`
	ChildID kernel.EntityID `json:"child_id,omitempty"`
}

type setSchoolOptionPlan struct {
	ActorID       kernel.EntityID
	TargetID      kernel.EntityID
	Action        string
	Kind          string
	CountryISO    string
	FinalOdds     float64
	Deterministic bool
}

type setSchoolOptionHandler struct{ eng *Engine }

func (h *setSchoolOptionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetSchoolOptionPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	targetEnt := actor
	targetPC := pc
	if p.ChildID != 0 && p.ChildID != actor.ID {
		if len(state.Graph.FindBetween(actor.ID, p.ChildID, kernel.RelChild)) == 0 {
			return ActionPlan{}, fmt.Errorf("%w: entity %d is not a child of actor", ErrInvalidCommand, p.ChildID)
		}
		ce := state.Entities.Get(p.ChildID)
		if ce == nil || !ce.Alive {
			return ActionPlan{}, ErrInvalidCommand
		}
		cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](ce, h.eng.Components, modern.CompPerson)
		if !okC {
			return ActionPlan{}, ErrInvalidCommand
		}
		targetEnt = ce
		targetPC = cpc
	}
	if targetPC.HasAnyEnrolledDegree() {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.cmd.already_enrolled_degree", Status: wire.ActionStatusCompleted, Detail: "already enrolled in a university degree"}
	}

	action := strings.ToLower(strings.TrimSpace(p.Action))
	kind := strings.ToLower(strings.TrimSpace(p.Kind))
	finalOdds := 1.0
	det := true

	switch action {
	case "entry_timing":
		if targetPC.AgeYears > 6 || targetPC.PrimaryEnrolled {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MaxAge: 6, Detail: "entry timing applies before primary school enrollment"}
		}
		if kind != modern.SchoolEntryStandard && kind != modern.SchoolEntryRedshirt && kind != modern.SchoolEntryEarly {
			return ActionPlan{}, fmt.Errorf("%w: invalid entry_timing kind %q", ErrInvalidCommand, p.Kind)
		}
	case "apply_magnet":
		if targetPC.AgeYears < 12 || targetPC.AgeYears > 15 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 12, MaxAge: 15, Detail: "magnet school applications are open ages 12-15"}
		}
		if kind == "" {
			kind = modern.MagnetGiftedScience
		}
		if !modern.IsValidMagnetSchool(kind) {
			return ActionPlan{}, fmt.Errorf("%w: invalid magnet school %q", ErrInvalidCommand, p.Kind)
		}
		if targetPC.MagnetSchool == kind {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "already enrolled in magnet school"}
		}
		finalOdds = modern.MagnetAdmissionOdds(kind, targetEnt.BaseStats["core:stat:education"], targetEnt.BaseStats["core:stat:health"], targetPC.Innate, targetPC.CongenitalTraits, targetPC.ChildhoodActivity)
		det = false
	case "bridge_evening":
		if !modern.CanEnrollAbendgymnasium(cc.ISO3, targetPC.SecondaryTrackID, targetPC.AgeYears) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "evening academic bridge requires age 16+ on a non-university secondary track"}
		}
		kind = modern.SecTrackDACHAbendgymnasium
	case "homeschool":
		if targetPC.AgeYears < 6 || targetPC.AgeYears >= 18 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 6, MaxAge: 17, Detail: "homeschooling applies to ages 6-17"}
		}
		enable := kind != "disable" && kind != "off"
		if enable {
			hasMed := targetPC.FutokoActive || len(targetPC.CongenitalTraits) > 0
			if hc, okH, _ := kernel.GetComponent[modern.HealthComponent](targetEnt, h.eng.Components, modern.CompHealth); okH && len(hc.Chronics) > 0 {
				hasMed = true
			}
			if !modern.CanHomeschool(cc.ISO3, hasMed) {
				return ActionPlan{}, &ActionBlockedError{
					Code:   "modern.err.homeschool_restricted",
					Status: wire.ActionStatusBlocked,
					Detail: "modern.err.homeschool_restricted",
				}
			}
			kind = "enable"
		} else {
			kind = "disable"
		}
	case "futoko_recovery":
		if !targetPC.FutokoActive {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "not experiencing school refusal"}
		}
		if kind == "" {
			kind = "therapy"
		}
	case "club_tournament":
		if targetPC.AgeYears < 13 || targetPC.AgeYears >= 18 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 13, MaxAge: 17, Detail: "high-school club tournaments require ages 13-17"}
		}
		if targetPC.ClubTournamentStage >= modern.ClubTournamentStageNational {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "already reached national tournament finals"}
		}
		nextStage := targetPC.ClubTournamentStage + 1
		var hobSkill float64
		if hob := h.eng.actorHobbies(state, targetEnt); hob != nil {
			for _, r := range hob.Hobbies {
				if r.Active && r.Skill > hobSkill {
					hobSkill = r.Skill
				}
			}
		}
		act := targetPC.ChildhoodActivity
		if act == "" {
			act = modern.ChildActSports
		}
		finalOdds = modern.ClubTournamentAdvanceOdds(nextStage, act, targetEnt.BaseStats["core:stat:education"], targetEnt.BaseStats["core:stat:health"], targetPC.Innate, hobSkill, targetPC.MagnetSchool)
		det = false
		kind = act
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown school option action %q", ErrInvalidCommand, p.Action)
	}

	return ActionPlan{
		CommandType: CmdSetSchoolOption,
		GuaranteedDeltas: []PlanDelta{{
			Label: kernel.NewTextRef("modern.delta.school_option", nil),
			After: action + ":" + kind,
			Delta: kind,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: finalOdds, FinalOdds: finalOdds, Deterministic: det},
		InternalData: setSchoolOptionPlan{
			ActorID: actor.ID, TargetID: targetEnt.ID, Action: action, Kind: kind,
			CountryISO: cc.ISO3, FinalOdds: finalOdds, Deterministic: det,
		},
	}, nil
}

func (h *setSchoolOptionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setSchoolOptionPlan)
	if !ok {
		return ErrInvalidCommand
	}
	ws := ctx.State
	targetEnt := ws.Entities.Get(p.TargetID)
	if targetEnt == nil || !targetEnt.Alive {
		return ErrInvalidCommand
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](targetEnt, ctx.Components, modern.CompPerson)

	switch p.Action {
	case "entry_timing":
		pc.SchoolEntryChoice = p.Kind
		if p.TargetID == ws.ActiveActorID {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.school_entry_choice", map[string]kernel.ParamValue{
				"Choice": kernel.StrParam(p.Kind),
			}), nil)
		}
	case "apply_magnet":
		if ws.RNG.Float64() < p.FinalOdds {
			pc.MagnetSchool = p.Kind
			targetEnt.BaseStats["core:stat:education"] = clampFloat(targetEnt.BaseStats["core:stat:education"]+3, 0, 100)
			targetEnt.BaseStats["core:stat:reputation"] = clampFloat(targetEnt.BaseStats["core:stat:reputation"]+3, -100, 100)
			if p.TargetID == ws.ActiveActorID {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.magnet_admitted", map[string]kernel.ParamValue{
					"Magnet": kernel.RefParam(kernel.NewTextRef("modern.magnet."+p.Kind, nil)),
				}), nil)
			}
		} else if p.TargetID == ws.ActiveActorID {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.magnet_rejected", map[string]kernel.ParamValue{
				"Magnet": kernel.RefParam(kernel.NewTextRef("modern.magnet."+p.Kind, nil)),
			}), nil)
		}
	case "bridge_evening":
		pc.SecondaryTrackID = modern.SecTrackDACHAbendgymnasium
		pc.SchoolStatus = modern.SchoolStatusNightSchool
		if p.TargetID == ws.ActiveActorID {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.abendgymnasium_enrolled", map[string]kernel.ParamValue{
				"Track": kernel.RefParam(kernel.NewTextRef("modern.sec_track."+modern.SecTrackDACHAbendgymnasium, nil)),
			}), nil)
		}
	case "homeschool":
		pc.HomeschoolActive = p.Kind == "enable"
		if pc.HomeschoolActive {
			pc.SchoolStatus = modern.SchoolStatusEnrolled
		}
		if p.TargetID == ws.ActiveActorID {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.homeschool_toggled", map[string]kernel.ParamValue{
				"Mode": kernel.StrParam(p.Kind),
			}), nil)
		}
	case "futoko_recovery":
		pc.FutokoActive = false
		targetEnt.BaseStats["core:stat:stress"] = clampFloat(targetEnt.BaseStats["core:stat:stress"]-10, 0, 100)
		if p.TargetID == ws.ActiveActorID {
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.futoko_recovered", map[string]kernel.ParamValue{
				"Path": kernel.StrParam(p.Kind),
			}), nil)
		}
	case "club_tournament":
		nextStage := pc.ClubTournamentStage + 1
		tKey := modern.ClubTournamentLabelKey(p.CountryISO, p.Kind)
		if ws.RNG.Float64() < p.FinalOdds {
			pc.ClubTournamentStage = nextStage
			targetEnt.BaseStats["core:stat:reputation"] = clampFloat(targetEnt.BaseStats["core:stat:reputation"]+float64(nextStage)*2.5, -100, 100)
			if nextStage >= modern.ClubTournamentStageRegional {
				voucher := 0.25
				if nextStage >= modern.ClubTournamentStageNational {
					voucher = 0.50
					modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
						ID: fmt.Sprintf("tournament_%d", ws.Clock.Tick), Kind: modern.AnchorKindChildhood,
						Tick: ws.Clock.Tick, AgeYears: pc.AgeYears, CityID: pc.ResidenceCityID,
						Tag: "club_tournament:" + p.Kind, Weight: 3,
					})
				}
				if voucher > pc.ScholarshipVoucherPct {
					pc.ScholarshipVoucherPct = voucher
					pc.ScholarshipVoucherExpires = ws.Clock.Tick + 36
				}
			}
			if p.TargetID == ws.ActiveActorID {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.club_tournament_won", map[string]kernel.ParamValue{
					"Tournament": kernel.RefParam(kernel.NewTextRef(tKey, nil)),
					"Stage":      kernel.IntParam(int64(nextStage)),
				}), nil)
			}
		} else if p.TargetID == ws.ActiveActorID {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.club_tournament_eliminated", map[string]kernel.ParamValue{
				"Tournament": kernel.RefParam(kernel.NewTextRef(tKey, nil)),
				"Stage":      kernel.IntParam(int64(nextStage)),
			}), nil)
		}
	}
	return kernel.SetComponent(targetEnt, ctx.Components, modern.CompPerson, pc)
}

// --- 3. apply_semester_exchange (G2: 6m/12m Erasmus or bilateral exchange with zero degree reset) ---

type ApplySemesterExchangePayload struct {
	TargetISO3 string `json:"target_iso3"`
	Months     int    `json:"months,omitempty"` // 6 or 12
}

type applySemesterExchangePlan struct {
	ActorID        kernel.EntityID
	HostISO3       string
	HostCountryID  kernel.EntityID
	Months         int
	ProgramKey     string
	MonthlyStipend kernel.Amount
	Currency       kernel.ResourceID
}

type applySemesterExchangeHandler struct{ eng *Engine }

func (h *applySemesterExchangeHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ApplySemesterExchangePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated || modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated or serving conscription"}
	}
	if modern.BlocksPassportAndForeignTravel(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.passport_blocked_unregistered", Status: wire.ActionStatusBlocked, Detail: "modern.err.passport_blocked_unregistered"}
	}
	if pc.SemesterExchange != nil && pc.SemesterExchange.MonthsLeft > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "already on an active semester exchange"}
	}
	degs := pc.EffectiveEnrolledDegrees()
	if len(degs) == 0 || degs[0].MonthsLeft < 6 {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.exchange_ineligible",
			Status: wire.ActionStatusPrereq,
			Detail: "modern.err.exchange_ineligible",
		}
	}
	targetISO := strings.ToUpper(strings.TrimSpace(p.TargetISO3))
	if targetISO == "" || strings.EqualFold(targetISO, cc.ISO3) {
		return ActionPlan{}, fmt.Errorf("%w: specify a foreign partner country target_iso3", ErrInvalidCommand)
	}
	tgt, okTgt := h.eng.resolveTargetCountrySnapshot(state, targetISO)
	if !okTgt {
		return ActionPlan{}, fmt.Errorf("%w: unknown partner country %q", ErrInvalidCommand, p.TargetISO3)
	}
	if modern.ActiveRuleset(h.eng.Bundle).IsSanctionedHardBan(targetISO) || tgt.SanctionRisk >= 0.85 || (pc.VisaBanUntil != nil && pc.VisaBanUntil[targetISO] > state.Clock.Tick) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "destination restricted by sanctions or visa ban"}
	}
	months := 6
	if p.Months == 12 && degs[0].MonthsLeft >= 12 {
		months = 12
	}
	progKey := modern.SemesterExchangeProgramKey(cc.ISO3, targetISO)
	stipUSD := modern.SemesterExchangeStipendUSD(cc.ISO3, targetISO)
	fx := state.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	stipLocal := modern.ScaleUSDReal2026ToLocal(stipUSD, modern.USCPIIndex(state, h.eng.Components), fx)
	return ActionPlan{
		CommandType: CmdApplySemesterExchange,
		GuaranteedDeltas: []PlanDelta{{
			Label: kernel.NewTextRef("modern.delta.semester_exchange", nil),
			After: fmt.Sprintf("%s (%dm, +%s/mo)", targetISO, months, h.eng.FormatDisplayMoney(stipLocal, cc.Currency)),
			Delta: progKey,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: applySemesterExchangePlan{
			ActorID: actor.ID, HostISO3: targetISO, HostCountryID: tgt.CountryID,
			Months: months, ProgramKey: progKey, MonthlyStipend: stipLocal, Currency: cc.Currency,
		},
	}, nil
}

func (h *applySemesterExchangeHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(applySemesterExchangePlan)
	if !ok {
		return ErrInvalidCommand
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.SemesterExchange = &modern.SemesterExchangeState{
		HostISO3:       p.HostISO3,
		HostCountryID:  p.HostCountryID,
		MonthsLeft:     p.Months,
		TotalMonths:    p.Months,
		MonthlyStipend: p.MonthlyStipend,
		Currency:       p.Currency,
		ProgramKey:     p.ProgramKey,
		StartedTick:    ws.Clock.Tick,
	}
	if !slices.Contains(pc.VisitedISO3s, p.HostISO3) {
		pc.VisitedISO3s = append(pc.VisitedISO3s, p.HostISO3)
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.semester_exchange_started", map[string]kernel.ParamValue{
		"Months":  kernel.IntParam(int64(p.Months)),
		"Program": kernel.RefParam(kernel.NewTextRef("modern.exchange."+p.ProgramKey, nil)),
		"Country": kernel.StrParam(p.HostISO3),
	}), nil)
	return nil
}

// --- 4. start_gap_year (G2: Player-directed Working Holiday Gap Year, ages 17-25) ---

type StartGapYearPayload struct {
	TargetISO3 string `json:"target_iso3"`
}

type startGapYearPlan struct {
	ActorID     kernel.EntityID
	TargetISO3  string
	TargetCtyID kernel.EntityID
	HHPoolID    kernel.EntityID
	Currency    kernel.ResourceID
	CostLocal   kernel.Amount
	DepthUSD    kernel.Amount
}

type startGapYearHandler struct{ eng *Engine }

func (h *startGapYearHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p StartGapYearPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated || modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "unavailable during incarceration or conscription"}
	}
	if modern.BlocksPassportAndForeignTravel(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: "modern.err.passport_blocked_unregistered", Status: wire.ActionStatusBlocked, Detail: "modern.err.passport_blocked_unregistered"}
	}
	if pc.HasAnyEnrolledDegree() {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.gap_year_ineligible",
			Status: wire.ActionStatusInProgress,
			Detail: "modern.err.gap_year_ineligible",
		}
	}
	if pc.AgeYears < 17 || pc.AgeYears > 25 {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.gap_year_ineligible",
			Status: wire.ActionStatusAgeLocked,
			MinAge: 17,
			MaxAge: 25,
			Detail: "modern.err.gap_year_ineligible",
		}
	}
	if pc.GapYearActiveUntil > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "already on an active gap year"}
	}
	targetISO := strings.ToUpper(strings.TrimSpace(p.TargetISO3))
	if targetISO == "" || strings.EqualFold(targetISO, cc.ISO3) {
		return ActionPlan{}, fmt.Errorf("%w: select a destination country from travel catalog", ErrInvalidCommand)
	}
	tgt, okTgt := h.eng.resolveTargetCountrySnapshot(state, targetISO)
	if !okTgt {
		return ActionPlan{}, fmt.Errorf("%w: unknown gap year destination %q", ErrInvalidCommand, p.TargetISO3)
	}
	if modern.ActiveRuleset(h.eng.Bundle).IsSanctionedHardBan(targetISO) || tgt.SanctionRisk >= 0.85 || (pc.VisaBanUntil != nil && pc.VisaBanUntil[targetISO] > state.Clock.Tick) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "destination restricted by sanctions or visa ban"}
	}
	costLocal, _ := h.eng.actorHealthServiceCost(state, actor, &city, &cc, 140_000, false) // $1,400 airfare + WHV fee
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: costLocal, RequiredCcy: cc.Currency,
			Detail: "insufficient funds for gap year travel and working holiday visa",
		}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdStartGapYear,
		GuaranteedDeltas: []PlanDelta{
			{
				Label: kernel.NewTextRef("modern.delta.gap_year", nil),
				After: targetISO + " (12m WHV)",
				Delta: "+12m",
			},
			{
				Label:    kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before:   h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:    h.eng.FormatDisplayMoney(bal-costLocal, cc.Currency),
				Delta:    "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
				DeltaRef: signedMoneyBilingualRef(h.eng, -costLocal, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: startGapYearPlan{
			ActorID: actor.ID, TargetISO3: targetISO, TargetCtyID: tgt.CountryID,
			HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, CostLocal: costLocal, DepthUSD: city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *startGapYearHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(startGapYearPlan)
	if !ok {
		return ErrInvalidCommand
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	if p.CostLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, maxAmount(p.DepthUSD, 1_000_000_000), "travel:gap_year"); err != nil {
			return err
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.GapYearPrompted = true
	pc.GapYearActiveUntil = ws.Clock.Tick + 12
	pc.TripsTaken++
	if !slices.Contains(pc.VisitedISO3s, p.TargetISO3) {
		pc.VisitedISO3s = append(pc.VisitedISO3s, p.TargetISO3)
	}
	if !slices.Contains(pc.UsedWorkingHolidays, p.TargetISO3) {
		pc.UsedWorkingHolidays = append(pc.UsedWorkingHolidays, p.TargetISO3)
	}
	modern.UpsertVisaRecord(&pc, modern.VisaRecord{
		CountryISO3:   p.TargetISO3,
		CountryID:     p.TargetCtyID,
		Kind:          modern.VisaWorkingHoliday,
		GrantedAtTick: ws.Clock.Tick,
		ExpiresAtTick: ws.Clock.Tick + 12,
		WorkRight:     modern.WorkRightPartTime,
	})
	profLang := modern.CountryLanguageProfileForISO(p.TargetISO3)
	if len(profLang.PrimaryLangs) > 0 {
		hl := profLang.PrimaryLangs[0]
		if pc.LanguageFluencies == nil {
			pc.LanguageFluencies = make(map[string]float64)
		}
		nextF := clampFloat(pc.LanguageFluencies[hl]+14.0, 0, 100)
		pc.LanguageFluencies[hl] = nextF
		modern.RecordB2Achieved(&pc, hl, nextF)
	}
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
		ID: fmt.Sprintf("gap_year_%s_%d", p.TargetISO3, ws.Clock.Tick), Kind: modern.AnchorKindMigration,
		Tick: ws.Clock.Tick, AgeYears: pc.AgeYears, CityID: pc.ResidenceCityID,
		Tag: "gap_year:" + p.TargetISO3, Weight: 2,
	})
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-8, 0, 100)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.gap_year_dest_started", map[string]kernel.ParamValue{
		"Country": kernel.StrParam(p.TargetISO3),
	}), nil)
	return nil
}

// --- 5. take_civil_service_exam (G3: CN Guokao / IND UPSC / KR Grade 5/9 / FRA INSP / USA FSO / JPN Kokka Komuin) ---

type TakeCivilServiceExamPayload struct{}

type takeCivilServicePlan struct {
	ActorID    kernel.EntityID
	TreasuryID kernel.EntityID
	Currency   kernel.ResourceID
	FeeLocal   kernel.Amount
	DepthUSD   kernel.Amount
	Exam       modern.CivilServiceExamDef
	FinalOdds  float64
}

type takeCivilServiceExamHandler struct{ eng *Engine }

func (h *takeCivilServiceExamHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if len(payload) > 0 {
		var p TakeCivilServiceExamPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "unavailable while incarcerated"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	exam := modern.CivilServiceExamForISO(cc.ISO3)
	if pc.AgeYears < exam.MinAge || pc.AgeYears > exam.MaxAge {
		return ActionPlan{}, &ActionBlockedError{
			Code: "modern.err.civil_exam_ineligible", Status: wire.ActionStatusAgeLocked,
			MinAge: exam.MinAge, MaxAge: exam.MaxAge, Detail: "modern.err.civil_exam_ineligible",
		}
	}
	tagCountry := modern.CivilServiceTagForISO(cc.ISO3)
	if actor.Tags != nil && actor.Tags[tagCountry] {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "already passed national civil-service exam"}
	}
	if rem := remainingCooldown(pc, civilServiceCooldownKey, state.Clock.Tick); rem > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: int(rem), Detail: "civil-service exam cooldown active"}
	}
	edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	hasBA := modern.HasDegree(pc.Degrees, modern.DegreeBachelors) || modern.HasDegree(pc.Degrees, modern.DegreeMasters) || modern.HasDegree(pc.Degrees, modern.DegreeProfessional) || modern.HasDegree(pc.Degrees, modern.DegreePhD)
	if !hasBA && edu < exam.MinEducation {
		return ActionPlan{}, &ActionBlockedError{
			Code: "modern.err.civil_exam_ineligible", Status: wire.ActionStatusPrereq,
			Detail: "modern.err.civil_exam_ineligible",
		}
	}
	feeLocal, _ := h.eng.actorHealthServiceCost(state, actor, &city, &cc, exam.FeeUSD, false)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: feeLocal, RequiredCcy: cc.Currency,
			Detail: "insufficient cash for civil-service exam fee",
		}
	}
	n := pc.Innate.Normalized()
	factors := []statsdb.OddsFactor{
		{LabelKey: "modern.odds.education", Delta: clampFloat((edu-exam.MinEducation)*0.009, -0.15, 0.30)},
		{LabelKey: "modern.odds.intellect", Delta: clampFloat(float64(n.Intellect-10)*0.022, -0.12, 0.18)},
		{LabelKey: "modern.odds.willpower", Delta: clampFloat(float64(n.Willpower-10)*0.012, -0.06, 0.10)},
	}
	if modern.HasDegree(pc.Degrees, modern.DegreeMasters) || modern.HasDegree(pc.Degrees, modern.DegreePhD) {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.phd_bonus", Delta: 0.08})
	}
	odds := computeLogOddsAdapter(exam.BaseOdds, factors, 0.002, 0.85)
	dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
	for _, f := range odds.Factors {
		dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
			Delta:  f.Delta,
		})
	}
	examRef := kernel.NewTextRef(exam.LocaleKey, nil)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdTakeCivilServiceExam,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:    kernel.NewTextRef("modern.delta.civil_service_exam", nil),
				After:    h.eng.RenderTextRef("en", examRef),
				AfterRef: &examRef,
				Delta:    "+6 Stress",
			},
			{
				Label:    kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before:   h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:    h.eng.FormatDisplayMoney(bal-feeLocal, cc.Currency),
				Delta:    "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
				DeltaRef: signedMoneyBilingualRef(h.eng, -feeLocal, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: odds.BaseRate, Factors: dtoFactors, FinalOdds: odds.FinalOdds, Deterministic: false},
		InternalData: takeCivilServicePlan{
			ActorID: actor.ID, TreasuryID: cc.TreasuryID, Currency: cc.Currency,
			FeeLocal: feeLocal, DepthUSD: city.MonthlyDepthUSD, Exam: exam, FinalOdds: odds.FinalOdds,
		},
	}, nil
}

func (h *takeCivilServiceExamHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(takeCivilServicePlan)
	if !ok {
		return ErrInvalidCommand
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	if p.FeeLocal > 0 && p.TreasuryID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.FeeLocal, maxAmount(p.DepthUSD, 1_000_000_000), "civic:civil_service_exam"); err != nil {
			return err
		}
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if pc.CommandCooldowns == nil {
		pc.CommandCooldowns = make(map[string]kernel.Tick)
	}
	pc.CommandCooldowns[civilServiceCooldownKey] = ws.Clock.Tick + modern.CivilServiceCooldownMo

	if ws.RNG.Float64() < p.FinalOdds {
		if actor.Tags == nil {
			actor.Tags = make(map[string]bool)
		}
		actor.Tags[modern.TagCivilServiceCertified] = true
		actor.Tags[modern.CivilServiceTagForISO(p.Exam.CountryISO3)] = true
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+p.Exam.RepBonus, -100, 100)
		actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+2, 0, 100)
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.civil_exam_passed", map[string]kernel.ParamValue{
			"Exam": kernel.RefParam(kernel.NewTextRef(p.Exam.LocaleKey, nil)),
		}), nil)
		return nil
	}
	actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+1, 0, 100)
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.civil_exam_failed", map[string]kernel.ParamValue{
		"Exam": kernel.RefParam(kernel.NewTextRef(p.Exam.LocaleKey, nil)),
	}), nil)
	return nil
}

// --- 6. apply_military_academy (G4: $0 tuition, SFC cadet stipend, 5-8y active-duty officer obligation) ---

type ApplyMilitaryAcademyPayload struct {
	Branch string `json:"branch,omitempty"` // "officer" (default) | "aviator"
}

type applyMilitaryAcademyPlan struct {
	ActorID        kernel.EntityID
	Academy        modern.MilitaryAcademyDef
	Branch         string
	MonthlyStipend kernel.Amount
	Currency       kernel.ResourceID
	FinalOdds      float64
}

type applyMilitaryAcademyHandler struct{ eng *Engine }

func (h *applyMilitaryAcademyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ApplyMilitaryAcademyPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	acad, okAcad := modern.MilitaryAcademyForISO(cc.ISO3)
	if !okAcad {
		return ActionPlan{}, &ActionBlockedError{
			Code: "modern.err.no_standing_army", Status: wire.ActionStatusBlocked, Detail: "modern.err.no_standing_army",
		}
	}
	if pc.AgeYears < modern.MilitaryAcademyMinAge || pc.AgeYears > modern.MilitaryAcademyMaxAge {
		return ActionPlan{}, &ActionBlockedError{
			Code: "modern.err.academy_ineligible", Status: wire.ActionStatusAgeLocked,
			MinAge: modern.MilitaryAcademyMinAge, MaxAge: modern.MilitaryAcademyMaxAge, Detail: "modern.err.academy_ineligible",
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated || len(pc.CriminalRecord) > 0 {
		return ActionPlan{}, &ActionBlockedError{
			Code: "modern.err.academy_ineligible", Status: wire.ActionStatusPrereq, Detail: "modern.err.academy_ineligible",
		}
	}
	if pc.Military != nil && pc.Military.AcademyActive {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "already enrolled in a military academy"}
	}
	branch := strings.ToLower(strings.TrimSpace(p.Branch))
	if branch != "aviator" {
		branch = "officer"
	}
	edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	n := pc.Innate.Normalized()
	factors := []statsdb.OddsFactor{
		{LabelKey: "modern.odds.education", Delta: clampFloat((edu-acad.MinEducation)*0.010, -0.18, 0.25)},
		{LabelKey: "modern.odds.intellect", Delta: clampFloat(float64(n.Intellect-10)*0.025, -0.14, 0.20)},
		{LabelKey: "modern.odds.aptitude", Delta: clampFloat(float64(n.Physique-acad.MinPhysique)*0.030, -0.15, 0.22)},
	}
	if branch == "aviator" {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.selectivity", Delta: -0.08})
	}
	odds := computeLogOddsAdapter(acad.BaseOdds, factors, 0.05, 0.95)
	dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
	for _, f := range odds.Factors {
		dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
			Delta:  f.Delta,
		})
	}
	scaledW := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	stipend := kernel.Amount(math.Round(float64(scaledW) * acad.StipendWageFrac))
	if stipend < 10_000 {
		stipend = 10_000
	}
	acadRef := kernel.NewTextRef(acad.LocaleKey, nil)
	return ActionPlan{
		CommandType: CmdApplyMilitaryAcademy,
		GuaranteedDeltas: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.military_academy", nil),
			After:    h.eng.RenderTextRef("en", acadRef),
			AfterRef: &acadRef,
			Delta:    fmt.Sprintf("Free tuition, +%s/mo, %dm service", h.eng.FormatDisplayMoney(stipend, cc.Currency), acad.ObligationMonths),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: odds.BaseRate, Factors: dtoFactors, FinalOdds: odds.FinalOdds, Deterministic: false},
		InternalData: applyMilitaryAcademyPlan{
			ActorID: actor.ID, Academy: acad, Branch: branch, MonthlyStipend: stipend, Currency: cc.Currency, FinalOdds: odds.FinalOdds,
		},
	}, nil
}

func (h *applyMilitaryAcademyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(applyMilitaryAcademyPlan)
	if !ok {
		return ErrInvalidCommand
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return ErrInvalidCommand
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if ws.RNG.Float64() >= p.FinalOdds {
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.academy_rejected", map[string]kernel.ParamValue{
			"Academy": kernel.RefParam(kernel.NewTextRef(p.Academy.LocaleKey, nil)),
		}), nil)
		return nil
	}
	if pc.Military == nil {
		pc.Military = &modern.MilitaryCareerState{}
	}
	pc.Military.AcademyActive = true
	pc.Military.AcademyID = p.Academy.ID
	pc.Military.AcademyBranch = p.Branch
	pc.Military.AcademyCountryISO3 = p.Academy.CountryISO3
	pc.Military.AcademyMonthsLeft = p.Academy.DurationMonths
	pc.Military.AcademyStipendMonthly = p.MonthlyStipend
	pc.Military.AcademyCurrency = p.Currency
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.academy_admitted", map[string]kernel.ParamValue{
		"Academy": kernel.RefParam(kernel.NewTextRef(p.Academy.LocaleKey, nil)),
	}), nil)
	return nil
}
