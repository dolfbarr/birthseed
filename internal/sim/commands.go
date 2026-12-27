package sim

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// Canonical built-in command types.
const (
	CmdSetCadence       = "set_cadence"
	CmdSetFocus         = "set_focus"
	CmdResolveInterrupt = "resolve_interrupt"
)

// PlanDelta represents one guaranteed or conditional metric delta computed during Plan().
// Optional BeforeRef/AfterRef/DeltaRef override literal strings with lang-localized TextRefs in Preview().
type PlanDelta struct {
	Label     kernel.TextRef
	Before    string
	After     string
	Delta     string
	BeforeRef *kernel.TextRef
	AfterRef  *kernel.TextRef
	DeltaRef  *kernel.TextRef
}

func textRefPtr(key string, params map[string]kernel.ParamValue) *kernel.TextRef {
	ref := kernel.NewTextRef(key, params)
	return &ref
}

func signedMoneyBilingualRef(eng *Engine, delta kernel.Amount, ccy kernel.ResourceID) *kernel.TextRef {
	sign := "+"
	abs := delta
	if abs < 0 {
		sign = "-"
		abs = -abs
	}
	txt := sign + eng.FormatDisplayMoney(abs, ccy)
	return textRefPtr("core.literal_text", map[string]kernel.ParamValue{"Text": kernel.StrParam(txt)})
}

func entityNameRefPtr(ws *kernel.WorldState, id kernel.EntityID) *kernel.TextRef {
	if ws == nil || id == 0 {
		return nil
	}
	if ent := ws.Entities.Get(id); ent != nil {
		ref := ent.NameRef
		return &ref
	}
	return nil
}

// ActionPlan is the pure read-only output of CommandHandler.Plan, consumed identically by Preview and Execute.
type ActionPlan struct {
	CommandType      string
	GuaranteedDeltas []PlanDelta
	Odds             *wire.OddsBreakdownDTO
	RiskOdds         *wire.OddsBreakdownDTO
	OnSuccess        []PlanDelta
	OnFailure        []PlanDelta
	InternalData     any // typed execution payload validated during Plan
}

// CommandHandler implements the unified two-phase Plan (read-only, zero RNG) / Execute contract.
type CommandHandler interface {
	Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error)
	Execute(ctx *kernel.TickContext, plan ActionPlan) error
}

// ErrorCode is a typed, pack-backed localization key for command validation errors (Wave 3).
type ErrorCode string

// ActionBlockedError carries structured upfront gating metadata from CommandHandler.Plan().
// Unwrap() returns ErrInvalidCommand so all existing errors.Is(err, ErrInvalidCommand) checks remain valid.
type ActionBlockedError struct {
	Code           ErrorCode
	Params         map[string]kernel.ParamValue
	Status         wire.ActionAvailabilityStatus
	MinAge         int
	MaxAge         int
	RequiredMinor  kernel.Amount     // optional raw minor amount for live DisplayCurrency formatting
	RequiredCcy    kernel.ResourceID // currency of RequiredMinor
	RequiredAmount string            // fallback pre-formatted amount if RequiredMinor == 0
	CooldownMonths int
	PrereqKey      string                       // optional locale key for short badge suffix (preferred over PrereqTextEN/RU)
	PrereqParams   map[string]kernel.ParamValue // optional params for PrereqKey
	PrereqTextEN   string                       // legacy short badge suffix, e.g. "Degree", "License", "Credit 580+", "Income/DTI"
	PrereqTextRU   string                       // legacy RU badge suffix
	Detail         string                       // passed to FormatCommandErrorText when Code is empty
}

func (e *ActionBlockedError) Error() string {
	if e.Detail != "" {
		return ErrInvalidCommand.Error() + ": " + e.Detail
	}
	if e.Code != "" {
		return ErrInvalidCommand.Error() + ": " + string(e.Code)
	}
	return ErrInvalidCommand.Error()
}

func (e *ActionBlockedError) Unwrap() error { return ErrInvalidCommand }

// CommandDurationMonths returns total execution preparation months for cmdType including any aptitude over-cap extra months.
func (e *Engine) CommandDurationMonths(env kernel.CommandEnvelope) int {
	return e.commandDurationMonthsForPlan(env.Type, nil, env.Payload)
}

func (e *Engine) commandDurationMonthsForPlan(cmdType string, planData any, rawPayload json.RawMessage) int {
	var base int
	switch cmdType {
	case CmdRetire, CmdPassToHeir, CmdSwitchActor, CmdApplyJob, CmdToggleJobSearch, CmdResignJob, CmdToggleSideHustle, CmdSetChildCare, CmdSetChildhoodActivity, CmdSetYouthAllowancePolicy, CmdSetRetirementPursuit, CmdSetCadence, CmdSetFocus, CmdToggleAutopilot, CmdCancelSubscription, CmdAttendTherapy, CmdToggleHRT, CmdTogglePsychMed, CmdEndSabbaticalEarly, CmdEndParentalLeaveEarly, CmdQuitHabit, CmdDistancePeer, CmdDropHobby, CmdSetHouseholdFinance, CmdResolveDispute, CmdCloseRelationship, CmdSetContraception, CmdSetSocialPriority, CmdSetContactPin, CmdToggleDiscreetMode, CmdChangeBelief, CmdSetPronounPolicy, CmdFamilyPlan, CmdSetWill, CmdAssignBusinessHeir, CmdHandoverBusiness, CmdManageTermLife, CmdTakeLanguageCourse, CmdNegotiateCOLARaise, CmdManageUnion, CmdContributeRetirement, CmdWithdrawRetirement, CmdCommitOffense, CmdSetPrisonRoutine, CmdLaunderProceeds, CmdExpungeRecord, CmdJoinSyndicate, CmdFoundSyndicateCrew, CmdPromoteSyndicateRank, CmdRecruitCrew, CmdManageSyndicateRacket, CmdBribeOfficial, CmdSyndicateBuyoutClean, CmdAcceptWitnessProtection, CmdDeclareCandidacy, CmdApplyCivicAppointment, CmdCampaignAction, CmdEnactCivicPolicy, CmdAcceptIllicitCampaignFunds, CmdResignCivicOffice, CmdDonateCharity, CmdCreateFoundation, CmdCreateChildTrust, CmdInvestAngel, CmdCommitLPFund, CmdDrawSBLOC, CmdRepaySBLOC, CmdToggleBucketGoal, CmdSettleCivilLawsuit, CmdHirePI, CmdCorporateEspionage, CmdLeakToPress, CmdDemandBlackmail, CmdNegotiateNDA, CmdCounterIntel, CmdPreemptiveConfess, CmdCancelCovertOp, CmdSandboxAdjustStat, CmdSandboxGrantCash, CmdSandboxTeleportCity, CmdSandboxTriggerStorylet, CmdPinMemoryAnchor, CmdIncorporateCreatorChannel, CmdToggleStarChronicle, CmdAddJournalNote, CmdWriteHeirLetter, CmdSetNicknameEpitaph, CmdRenamePet, CmdOpenReverseMortgage, CmdRegisterBirth, CmdBecomeFosterParent, CmdAcceptKinshipGuardianship, CmdEstrangeRelative, CmdSetSchoolOption, CmdOpenMobileWallet, CmdOpenBankAccount, CmdDepositSavings, CmdWithdrawSavings, CmdSwapRetailFX, CmdBorrowMoneylender, CmdDirectFoundationGrant, CmdEnterShelter, CmdSetCommuteMode, CmdCoOwnProperty, CmdVisitClinicWorkup, CmdCancerScreening, CmdSetOrganDonorStatus, CmdElectPalliativeCare, CmdUpdateRoutineHabits, CmdRequestAccommodation, CmdManageSpecialNeedsCare, CmdAppealWrongfulConviction, CmdAppealDeportation, CmdAttemptIrregularCrossing, CmdApplyRegularization, CmdAttemptDefection, CmdDonateBlood, CmdContestPrimary, CmdFoundPoliticalParty, CmdSetPartyPlatform, CmdRecruitPartyCandidate, CmdDraftLegislation, CmdNegotiateAmendment, CmdVetoLegislation, CmdSetNationalBudget, CmdCastElectionVote, CmdPublishPoliticalMemoir, CmdEstablishPresidentialFoundation, CmdAcceptEnvoyMission, CmdIdolLifecycleAction, CmdNegotiateSportsContract, CmdAdoptFavoriteClub, CmdDismissWhim, CmdConfrontFear, CmdAddCustomGoal, CmdTakeLifeVow, CmdResolveVowCrossroads, CmdSetLifeRhythm, CmdToggleRitual, CmdStartPassionProject, CmdSetPropertyDecor, CmdAcquireCollectionPiece, CmdLoanCollectionToMuseum, CmdEstablishHomestead, CmdTendHomestead, CmdSwitchAlternativeDwelling:
		base = 0
	case CmdApplyVisa:
		kind := ""
		if vp, ok := planData.(applyVisaPlan); ok {
			kind = vp.Kind
		} else if len(rawPayload) > 0 {
			var vp ApplyVisaPayload
			_ = json.Unmarshal(rawPayload, &vp)
			kind = vp.Kind
		}
		if kind == "investor" {
			base = 2
		} else {
			base = 1
		}
	case CmdDivorce:
		mode := ""
		if dp, ok := planData.(divorcePlan); ok {
			mode = dp.Mode
		} else if len(rawPayload) > 0 {
			var dp DivorcePayload
			_ = json.Unmarshal(rawPayload, &dp)
			mode = dp.Mode
		}
		switch mode {
		case "contested":
			base = 4
		case "annulment":
			base = 6
		default:
			base = 2
		}
	case CmdRelocate, CmdPromoteAndRelocate, CmdApplyNaturalization, CmdStartBusiness, CmdSpinoutDeepTech, CmdTakeMortgage, CmdExitBusiness:
		base = 2
	default:
		base = 1
	}
	return base + e.estimateExtraMonthsForPlan(cmdType, planData, rawPayload)
}

func (e *Engine) estimateExtraMonthsForPlan(cmdType string, planData any, rawPayload json.RawMessage) int {
	if e.Bundle == nil {
		return 0
	}
	actor := e.State.Entities.Get(e.State.ActiveActorID)
	if actor == nil {
		return 0
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok {
		return 0
	}
	softCap := modern.SoftCapFor(pc.Innate.Normalized().Intellect)
	switch cmdType {
	case CmdApplyJob:
		if jp, ok := planData.(applyJobPlan); ok {
			return modern.OverCapExtraMonths(jp.CareerDef.MinEducation, softCap)
		}
		var p ApplyJobPayload
		if err := json.Unmarshal(rawPayload, &p); err != nil {
			return 0
		}
		if cdef, has := e.Bundle.Careers[p.CareerDefID]; has {
			return modern.OverCapExtraMonths(cdef.MinEducation, softCap)
		}
	case CmdEnrollEducation:
		if ep, ok := planData.(enrollEducationPlan); ok {
			if ep.Kind == "degree" {
				if spec, has := modern.DegreeSpecFor(ep.DegreeTier); has {
					return modern.OverCapExtraMonths(spec.MinEducation, softCap)
				}
			}
			return 0
		}
		var p EnrollEducationPayload
		if err := json.Unmarshal(rawPayload, &p); err == nil && p.Kind == "degree" {
			if spec, has := modern.DegreeSpecFor(p.DegreeTier); has {
				return modern.OverCapExtraMonths(spec.MinEducation, softCap)
			}
		}
	}
	return 0
}

// EstimateCommandExtraMonths returns additional preparation months (0..2) when an action pushes
// beyond the active character's natural aptitude soft cap (e.g. applying for an over-cap career role or degree).
func (e *Engine) EstimateCommandExtraMonths(cmd kernel.CommandEnvelope) int {
	return e.estimateExtraMonthsForPlan(cmd.Type, nil, cmd.Payload)
}

// Preview evaluates cmd strictly via Plan() without mutating WorldState or consuming RNG.
func (e *Engine) Preview(lang string, env kernel.CommandEnvelope) wire.ActionPreviewDTO {
	return e.previewInternal(lang, env, false)
}

func (e *Engine) previewInternal(lang string, env kernel.CommandEnvelope, silent bool) wire.ActionPreviewDTO {
	h, ok := e.handlers[env.Type]
	if !ok {
		err := fmt.Errorf("%w: %s", ErrUnknownCommand, env.Type)
		return wire.ActionPreviewDTO{
			CommandType: env.Type,
			Valid:       false,
			Status:      wire.ActionStatusBlocked,
			BadgeText:   e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.blocked", nil)),
			ErrorText:   e.formatCommandErrorInternal(lang, err, silent),
		}
	}
	plan, err := h.Plan(e.State, env.Payload)
	if err != nil {
		var blocked *ActionBlockedError
		var status wire.ActionAvailabilityStatus
		var badge, costTxt string
		var minAge int
		if errors.As(err, &blocked) {
			status, badge, costTxt = e.formatActionBlockedMeta(lang, blocked)
			minAge = blocked.MinAge
		} else {
			status, badge, costTxt = e.classifyCommandError(lang, err)
		}
		return wire.ActionPreviewDTO{
			CommandType:    env.Type,
			Valid:          false,
			Status:         status,
			BadgeText:      badge,
			CostText:       costTxt,
			MinAge:         minAge,
			DurationMonths: e.CommandDurationMonths(env),
			ErrorText:      e.formatCommandErrorInternal(lang, err, silent),
		}
	}
	localizeOdds := func(in *wire.OddsBreakdownDTO) *wire.OddsBreakdownDTO {
		if in == nil {
			return nil
		}
		cp := *in
		if len(in.Factors) > 0 {
			cp.Factors = make([]wire.OddsFactorDTO, len(in.Factors))
			for i, f := range in.Factors {
				cp.Factors[i] = wire.OddsFactorDTO{
					Source: wire.LocalizedText{
						Key:  f.Source.Key,
						Text: e.RenderTextRef(lang, kernel.NewTextRef(f.Source.Key, nil)),
					},
					Delta: f.Delta,
				}
			}
		}
		return &cp
	}
	odds := localizeOdds(plan.Odds)
	riskOdds := localizeOdds(plan.RiskOdds)
	deltas := e.renderPlanDeltas(lang, plan.GuaranteedDeltas)
	costTxt := extractPreviewCostText(deltas)
	readyBadge := e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.ready", nil))
	return wire.ActionPreviewDTO{
		CommandType:      env.Type,
		Valid:            true,
		Status:           wire.ActionStatusReady,
		BadgeText:        readyBadge,
		CostText:         costTxt,
		DurationMonths:   e.commandDurationMonthsForPlan(env.Type, plan.InternalData, nil),
		GuaranteedDeltas: deltas,
		Odds:             odds,
		RiskOdds:         riskOdds,
		OnSuccess:        e.renderPlanDeltas(lang, plan.OnSuccess),
		OnFailure:        e.renderPlanDeltas(lang, plan.OnFailure),
	}
}

func extractPreviewCostText(deltas []wire.DeltaLineDTO) string {
	for _, d := range deltas {
		t := strings.TrimSpace(d.Delta)
		if !strings.HasPrefix(t, "-") || len(t) <= 1 {
			continue
		}
		rest := strings.TrimSpace(t[1:])
		// Skip non-monetary counters starting with a digit ("-1", "-4 Stress").
		r, _ := utf8.DecodeRuneInString(rest)
		if r == utf8.RuneError || unicode.IsDigit(r) {
			continue
		}
		if idx := strings.Index(rest, " ("); idx > 0 {
			rest = rest[:idx]
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			continue
		}
		if len(fields) >= 2 && !strings.ContainsAny(fields[0], "0123456789") && strings.ContainsAny(fields[1], "0123456789") {
			return fields[0] + " " + fields[1]
		}
		if strings.ContainsAny(fields[0], "0123456789") {
			return fields[0]
		}
	}
	return ""
}

// Apply runs Plan() followed immediately by Execute() using the exact same ActionPlan,
// then drains any events emitted during command execution and verifies ledger conservation.
func (e *Engine) Apply(env kernel.CommandEnvelope) (ActionPlan, error) {
	h, ok := e.handlers[env.Type]
	if !ok {
		err := fmt.Errorf("%w: %s", ErrUnknownCommand, env.Type)
		e.runLog.LogCommand(e.State.Clock.Tick, env.Type, err)
		return ActionPlan{}, err
	}
	plan, err := h.Plan(e.State, env.Payload)
	if err != nil {
		e.runLog.LogCommand(e.State.Clock.Tick, env.Type, err)
		return ActionPlan{}, err
	}
	ctx := &kernel.TickContext{
		State:      e.State,
		Bus:        e.Bus,
		Catalog:    e.Bundle,
		Components: e.Components,
	}
	if err := h.Execute(ctx, plan); err != nil {
		e.runLog.LogCommand(e.State.Clock.Tick, env.Type, err)
		return plan, err
	}
	if err := e.Bus.Drain(ctx); err != nil {
		e.runLog.LogCommand(e.State.Clock.Tick, env.Type, err)
		return plan, err
	}
	if err := e.State.Ledger.VerifyConservation(); err != nil {
		e.runLog.LogCommand(e.State.Clock.Tick, env.Type, err)
		return plan, err
	}
	e.NextCommandSeq()
	e.runLog.LogCommand(e.State.Clock.Tick, env.Type, nil)
	return plan, nil
}

func (e *Engine) renderPlanDeltas(lang string, deltas []PlanDelta) []wire.DeltaLineDTO {
	if len(deltas) == 0 {
		return nil
	}
	out := make([]wire.DeltaLineDTO, 0, len(deltas))
	for _, d := range deltas {
		before := d.Before
		if d.BeforeRef != nil {
			before = e.RenderTextRef(lang, *d.BeforeRef)
		}
		after := d.After
		if d.AfterRef != nil {
			after = e.RenderTextRef(lang, *d.AfterRef)
		}
		delta := d.Delta
		if d.DeltaRef != nil {
			delta = e.RenderTextRef(lang, *d.DeltaRef)
		}
		out = append(out, wire.DeltaLineDTO{
			Label: wire.LocalizedText{
				Key:  d.Label.Key,
				Text: e.RenderTextRef(lang, d.Label),
			},
			Before: before,
			After:  after,
			Delta:  delta,
		})
	}
	return out
}

func (e *Engine) registerBuiltinCommands() {
	e.RegisterCommand(CmdSetCadence, setCadenceHandler{})
	e.RegisterCommand(CmdSetFocus, setFocusHandler{eng: e})
	e.RegisterCommand(CmdResolveInterrupt, resolveInterruptHandler{eng: e})
	e.RegisterCommand(CmdToggleAutopilot, &toggleAutopilotHandler{eng: e})
}

type SetCadencePayload struct {
	Cadence string `json:"cadence"`
}

type setCadenceHandler struct{}

func (setCadenceHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetCadencePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	next, err := kernel.ParseCadence(p.Cadence)
	if err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	return ActionPlan{
		CommandType: CmdSetCadence,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("core.cmd.set_cadence", map[string]kernel.ParamValue{"Cadence": kernel.RefParam(FormatHumanDurationRef(int(next)))}),
			Before:    state.Clock.Cadence.String(),
			BeforeRef: ptrTextRef(FormatHumanDurationRef(int(state.Clock.Cadence))),
			After:     next.String(),
			AfterRef:  ptrTextRef(FormatHumanDurationRef(int(next))),
			Delta:     next.String(),
			DeltaRef:  ptrTextRef(FormatHumanDurationRef(int(next))),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: next,
	}, nil
}

func (setCadenceHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	next, ok := plan.InternalData.(kernel.TurnCadence)
	if !ok {
		return fmt.Errorf("%w: invalid cadence plan data", ErrInvalidCommand)
	}
	ctx.State.Clock.Cadence = next
	return nil
}

type SetFocusPayload struct {
	Focus kernel.FocusMode `json:"focus"`
}

type setFocusHandler struct{ eng *Engine }

func (h setFocusHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetFocusPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	switch p.Focus {
	case kernel.FocusGrindCareer, kernel.FocusUpskill, kernel.FocusNetwork, kernel.FocusScoutDeals, kernel.FocusRecover:
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown focus %q", ErrInvalidCommand, p.Focus)
	}
	if state.ActiveActorID != 0 {
		actor := state.Entities.Get(state.ActiveActorID)
		if actor != nil && !actor.Alive {
			return ActionPlan{}, &ActionBlockedError{Code: ErrCodeActorNotAlive, Status: wire.ActionStatusBlocked}
		}
		if actor != nil && h.eng != nil && p.Focus == kernel.FocusGrindCareer {
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson); ok && pc.AgeYears < 16 {
				return ActionPlan{}, &ActionBlockedError{
					Code:   ErrorCode("modern.err.v322_focus_youth_age"),
					Status: wire.ActionStatusAgeLocked,
					MinAge: 16,
				}
			}
		}
	}
	return ActionPlan{
		CommandType: CmdSetFocus,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("core.cmd.set_focus", map[string]kernel.ParamValue{"Focus": kernel.RefParam(kernel.NewTextRef("core.focus."+string(p.Focus), nil))}),
			Before:    string(state.Focus),
			BeforeRef: textRefPtr("core.focus."+string(state.Focus), nil),
			After:     string(p.Focus),
			AfterRef:  textRefPtr("core.focus."+string(p.Focus), nil),
			Delta:     string(p.Focus),
			DeltaRef:  textRefPtr("core.focus."+string(p.Focus), nil),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: p.Focus,
	}, nil
}

func (setFocusHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	focus, ok := plan.InternalData.(kernel.FocusMode)
	if !ok {
		return fmt.Errorf("%w: invalid focus plan data", ErrInvalidCommand)
	}
	ctx.State.Focus = focus
	return nil
}

type ResolveInterruptPayload struct {
	InterruptID string `json:"interrupt_id"`
	ChoiceID    string `json:"choice_id"`
}

type resolvedInterruptPlan struct {
	Index     int
	Interrupt kernel.PendingInterrupt
	ChoiceID  string
}

type resolveInterruptHandler struct {
	eng *Engine
}

func (h resolveInterruptHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ResolveInterruptPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if len(state.PendingInterrupts) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: no pending interrupts", ErrInvalidCommand)
	}
	// FIFO enforcement: caller resolves the head interrupt (index 0) unless explicitly matched.
	head := state.PendingInterrupts[0]
	if p.InterruptID != "" && head.ID != p.InterruptID {
		return ActionPlan{}, fmt.Errorf("%w: must resolve FIFO head interrupt %q before %q", ErrInvalidCommand, head.ID, p.InterruptID)
	}
	if len(head.Choices) > 0 {
		validChoice := false
		for _, ch := range head.Choices {
			if ch.ID == p.ChoiceID {
				validChoice = true
				break
			}
		}
		if !validChoice {
			return ActionPlan{}, fmt.Errorf("%w: invalid choice %q for interrupt %q", ErrInvalidCommand, p.ChoiceID, head.ID)
		}
	}
	if h.eng != nil && h.eng.IsInterruptChoiceBlocked(head.StoryletID, p.ChoiceID) {
		return ActionPlan{}, fmt.Errorf("%w: storylet choice %q is unavailable for character condition", ErrInvalidCommand, p.ChoiceID)
	}
	if h.eng != nil && !h.eng.CanAffordInterruptChoice(head.StoryletID, p.ChoiceID) {
		return ActionPlan{}, fmt.Errorf("%w: insufficient funds for storylet choice %q", ErrInvalidCommand, p.ChoiceID)
	}
	storyletLabel := kernel.StrParam(head.StoryletID)
	if head.Title.Key != "" {
		storyletLabel = kernel.RefParam(head.Title)
	}
	return ActionPlan{
		CommandType: CmdResolveInterrupt,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("core.cmd.resolve_interrupt", map[string]kernel.ParamValue{"Storylet": storyletLabel}),
			Before: fmt.Sprintf("%d", len(state.PendingInterrupts)),
			After:  fmt.Sprintf("%d", len(state.PendingInterrupts)-1),
			Delta:  "-1",
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: resolvedInterruptPlan{
			Index:     0,
			Interrupt: head,
			ChoiceID:  p.ChoiceID,
		},
	}, nil
}

func (h resolveInterruptHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	rp, ok := plan.InternalData.(resolvedInterruptPlan)
	if !ok {
		return fmt.Errorf("%w: invalid interrupt plan data", ErrInvalidCommand)
	}
	ctx.State.PendingInterrupts = append(ctx.State.PendingInterrupts[:rp.Index], ctx.State.PendingInterrupts[rp.Index+1:]...)
	if h.eng != nil {
		h.eng.applyStoryletChoiceWithInterrupt(ctx, rp.Interrupt, rp.ChoiceID)
		h.eng.runLog.LogInterruptResolution(h.eng, rp.Interrupt, rp.ChoiceID)
	}
	var chosenLabel kernel.TextRef
	for _, ch := range rp.Interrupt.Choices {
		if ch.ID == rp.ChoiceID {
			chosenLabel = ch.Label
			break
		}
	}
	if rp.Interrupt.Title.Key != "" && chosenLabel.Key != "" {
		ctx.RecordChronicle("event", kernel.NewTextRef("core.chron.event_resolved", map[string]kernel.ParamValue{
			"Title":  kernel.RefParam(rp.Interrupt.Title),
			"Choice": kernel.RefParam(chosenLabel),
		}), nil)
		return nil
	}
	storyletParam := kernel.StrParam(rp.Interrupt.StoryletID)
	if rp.Interrupt.Title.Key != "" {
		storyletParam = kernel.RefParam(rp.Interrupt.Title)
	}
	ctx.RecordChronicle("event", kernel.NewTextRef("core.cmd.resolve_interrupt", map[string]kernel.ParamValue{
		"Storylet": storyletParam,
	}), nil)
	return nil
}
