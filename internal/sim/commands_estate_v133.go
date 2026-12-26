package sim

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// v0.13.3 Child Custody, Formal Wills, Forced Heirship, Family Business Handover & Term Life commands.
const (
	CmdSetWill            = "set_will"
	CmdAssignBusinessHeir = "assign_business_heir"
	CmdHandoverBusiness   = "handover_business"
	CmdManageTermLife     = "manage_term_life"
)

func registerV0133EstateCommands(e *Engine) {
	e.RegisterCommand(CmdSetWill, &setWillHandler{eng: e})
	e.RegisterCommand(CmdAssignBusinessHeir, &assignBusinessHeirHandler{eng: e})
	e.RegisterCommand(CmdHandoverBusiness, &handoverBusinessHandler{eng: e})
	e.RegisterCommand(CmdManageTermLife, &manageTermLifeHandler{eng: e})
}

// --- 1. SetWill ---

// SetWillPayload configures formal will presets, primary heir, minor guardian, and UAE/GCC civil opt-out.
type SetWillPayload struct {
	Preset          string          `json:"preset"`
	PrimaryHeirID   kernel.EntityID `json:"primary_heir_id,omitempty"`
	GuardianID      kernel.EntityID `json:"guardian_id,omitempty"`
	CivilWillOptOut bool            `json:"civil_will_opt_out,omitempty"`
	CharityShareBps int64           `json:"charity_share_bps,omitempty"`
}

type setWillPlan struct {
	ActorID         kernel.EntityID
	Preset          string
	PrimaryHeirID   kernel.EntityID
	GuardianID      kernel.EntityID
	CivilWillOptOut bool
	CharityShareBps int64
	NotaryFee       kernel.Amount
	Currency        kernel.ResourceID
	HHPoolID        kernel.EntityID
	DepthUSD        kernel.Amount
}

type setWillHandler struct{ eng *Engine }

func (h *setWillHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetWillPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "will_age_18",
		}
	}
	trimmedPreset := strings.ToLower(strings.TrimSpace(p.Preset))
	if trimmedPreset != "" &&
		trimmedPreset != modern.WillPresetIntestate &&
		trimmedPreset != modern.WillPresetEqualFamily &&
		trimmedPreset != modern.WillPresetPrimaryHeir &&
		trimmedPreset != modern.WillPresetCharityLegacy {
		return ActionPlan{}, fmt.Errorf("%w: unknown will preset %q", ErrInvalidCommand, p.Preset)
	}
	preset := modern.NormalizeWillPreset(trimmedPreset)

	if p.PrimaryHeirID != 0 {
		hEnt := state.Entities.Get(p.PrimaryHeirID)
		if hEnt == nil || !hEnt.Alive || hEnt.Kind != kernel.KindPerson || hEnt.ID == actor.ID {
			return ActionPlan{}, fmt.Errorf("%w: invalid primary heir %d", ErrInvalidCommand, p.PrimaryHeirID)
		}
	}
	if p.GuardianID != 0 {
		gEnt := state.Entities.Get(p.GuardianID)
		gPC, okG, _ := kernel.GetComponent[modern.PersonComponent](gEnt, h.eng.Components, modern.CompPerson)
		if gEnt == nil || !gEnt.Alive || gEnt.Kind != kernel.KindPerson || !okG || gPC.AgeYears < 18 || gPC.LegalStatus == modern.LegalStatusIncarcerated {
			return ActionPlan{}, fmt.Errorf("%w: guardian must be a living adult not incarcerated", ErrInvalidCommand)
		}
	}
	rel := modern.ReligionID(pc.ReligionID)
	isMuslim := rel == modern.ReligionSunniIslam || rel == modern.ReligionShiaIslam
	if p.CivilWillOptOut && (!modern.SupportsCivilWillOptOut(cc.ISO3) || isMuslim) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "Expat GCC Civil Will", PrereqTextRU: "Гражд. завещ. ОАЭ", Detail: "civil_opt_out_restricted",
		}
	}

	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)
	curPreset := modern.NormalizeWillPreset(soc.Will.Preset)
	var charityShareBps int64
	if preset == modern.WillPresetCharityLegacy {
		inBps := p.CharityShareBps
		if inBps <= 0 {
			inBps = soc.Will.CharityShareBps
		}
		charityShareBps = modern.ComputeEstateCharityShareBps(modern.WillConfig{CharityShareBps: inBps})
	}
	var notaryFee kernel.Amount
	if curPreset == modern.WillPresetIntestate && preset != modern.WillPresetIntestate {
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
		if fee, err := kernel.MulDiv(scaledWage, 8, 100); err == nil {
			notaryFee = fee
		}
		if notaryFee < 500 {
			notaryFee = 500
		}
	}
	if notaryFee > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, notaryFee) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: notaryFee,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for will registration notary fee",
		}
	}

	curProbate := modern.ProbateRateBps(curPreset) / 100
	nextProbate := modern.ProbateRateBps(preset) / 100
	deltas := []PlanDelta{{
		Label:    kernel.NewTextRef("modern.delta.will_probate", nil),
		Before:   fmt.Sprintf("%d%%", curProbate),
		After:    fmt.Sprintf("%d%%", nextProbate),
		Delta:    h.eng.RenderTextRef("en", kernel.NewTextRef("modern.will."+preset, nil)),
		DeltaRef: textRefPtr("modern.will."+preset, nil),
	}}
	if notaryFee > 0 {
		balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
		afterBal := max(balBefore-notaryFee, 0)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
			After:  h.eng.FormatDisplayMoney(afterBal, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(notaryFee, cc.Currency),
		})
	}
	return ActionPlan{
		CommandType:      CmdSetWill,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setWillPlan{
			ActorID:         actor.ID,
			Preset:          preset,
			PrimaryHeirID:   p.PrimaryHeirID,
			GuardianID:      p.GuardianID,
			CivilWillOptOut: p.CivilWillOptOut,
			CharityShareBps: charityShareBps,
			NotaryFee:       notaryFee,
			Currency:        cc.Currency,
			HHPoolID:        cc.HouseholdPoolID,
			DepthUSD:        city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *setWillHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setWillPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_will plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: missing actor entity", ErrInvalidCommand)
	}
	if p.NotaryFee > 0 && p.HHPoolID != 0 {
		depth := max(p.DepthUSD, 1_000_000_000)
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.NotaryFee, depth, "estate:will_notary"); err != nil {
			return err
		}
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	soc.Will = modern.WillConfig{
		Preset:          p.Preset,
		PrimaryHeirID:   p.PrimaryHeirID,
		GuardianID:      p.GuardianID,
		CivilWillOptOut: p.CivilWillOptOut,
		CharityShareBps: p.CharityShareBps,
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.will_updated", map[string]kernel.ParamValue{
		"Preset":     kernel.RefParam(kernel.NewTextRef("modern.will."+p.Preset, nil)),
		"ProbatePct": kernel.IntParam(modern.ProbateRateBps(p.Preset) / 100),
	}), nil)
	return nil
}

// --- 2. AssignBusinessHeir ---

// AssignBusinessHeirPayload designates a living adult child as successor GM for a player-owned business.
type AssignBusinessHeirPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
	HeirID     kernel.EntityID `json:"heir_id"` // 0 clears designation
}

type assignBusinessHeirPlan struct {
	ActorID    kernel.EntityID
	BusinessID kernel.EntityID
	HeirID     kernel.EntityID
}

type assignBusinessHeirHandler struct{ eng *Engine }

func (h *assignBusinessHeirHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AssignBusinessHeirPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	bizEnt, fc, err := h.eng.ownedBusinessForActor(state, actor.ID, p.BusinessID)
	if err != nil {
		return ActionPlan{}, err
	}
	_ = fc
	if p.HeirID != 0 {
		if !h.eng.isEligibleBusinessHeir(state, actor.ID, p.HeirID) {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusPrereq, PrereqTextEN: "Adult Child 18+", PrereqTextRU: "Ребёнок 18+", Detail: "biz_heir_ineligible",
			}
		}
	}
	afterName := "None"
	afterRef := textRefPtr("modern.preview.none", nil)
	if p.HeirID != 0 {
		afterRef = &state.Entities.Get(p.HeirID).NameRef
		afterName = h.eng.RenderTextRef("en", *afterRef)
	}
	return ActionPlan{
		CommandType: CmdAssignBusinessHeir,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.business_handover", nil),
			Before:    h.eng.RenderTextRef("en", bizEnt.NameRef),
			BeforeRef: &bizEnt.NameRef,
			After:     afterName,
			AfterRef:  afterRef,
			Delta:     "Heir GM",
			DeltaRef:  textRefPtr("modern.preview.heir_gm", nil),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: assignBusinessHeirPlan{
			ActorID:    actor.ID,
			BusinessID: bizEnt.ID,
			HeirID:     p.HeirID,
		},
	}, nil
}

func (h *assignBusinessHeirHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(assignBusinessHeirPlan)
	if !ok {
		return fmt.Errorf("%w: invalid assign_business_heir plan", ErrInvalidCommand)
	}
	ws := ctx.State
	bizEnt := ws.Entities.Get(p.BusinessID)
	if bizEnt == nil || !bizEnt.Alive {
		return fmt.Errorf("%w: business not found", ErrInvalidCommand)
	}
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF {
		return fmt.Errorf("%w: missing firm component", ErrInvalidCommand)
	}
	fc.HeirGMID = p.HeirID
	if err := kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc); err != nil {
		return err
	}
	if p.HeirID != 0 {
		ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.business_heir_assigned", map[string]kernel.ParamValue{
			"Heir": kernel.EntityParam(p.HeirID),
		}), nil)
	}
	return nil
}

// --- 3. HandoverBusiness ---

// HandoverBusinessPayload initiates an executive continuity handover to the designated business heir.
type HandoverBusinessPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
}

type handoverBusinessPlan struct {
	ActorID    kernel.EntityID
	BusinessID kernel.EntityID
	HeirID     kernel.EntityID
}

type handoverBusinessHandler struct{ eng *Engine }

func (h *handoverBusinessHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p HandoverBusinessPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	bizEnt, fc, err := h.eng.ownedBusinessForActor(state, actor.ID, p.BusinessID)
	if err != nil {
		return ActionPlan{}, err
	}
	if fc.HeirGMID == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "Assign Heir", PrereqTextRU: "Назначьте преемника", Detail: "biz_no_heir_designated",
		}
	}
	if !h.eng.isEligibleBusinessHeir(state, actor.ID, fc.HeirGMID) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "Adult Child 18+", PrereqTextRU: "Ребёнок 18+", Detail: "biz_heir_ineligible",
		}
	}
	return ActionPlan{
		CommandType: CmdHandoverBusiness,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.business_handover", nil),
			Before:    h.eng.RenderTextRef("en", bizEnt.NameRef),
			BeforeRef: &bizEnt.NameRef,
			After:     h.eng.RenderTextRef("en", state.Entities.Get(fc.HeirGMID).NameRef),
			AfterRef:  &state.Entities.Get(fc.HeirGMID).NameRef,
			Delta:     "+10% Continuity · -50% GM Cost (24m)",
			DeltaRef:  textRefPtr("modern.preview.handover_delta", nil),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: handoverBusinessPlan{
			ActorID:    actor.ID,
			BusinessID: bizEnt.ID,
			HeirID:     fc.HeirGMID,
		},
	}, nil
}

func (h *handoverBusinessHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(handoverBusinessPlan)
	if !ok {
		return fmt.Errorf("%w: invalid handover_business plan", ErrInvalidCommand)
	}
	ws := ctx.State
	bizEnt := ws.Entities.Get(p.BusinessID)
	if bizEnt == nil || !bizEnt.Alive {
		return fmt.Errorf("%w: business not found", ErrInvalidCommand)
	}
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF {
		return fmt.Errorf("%w: missing firm component", ErrInvalidCommand)
	}
	fc.HasGM = true
	fc.HeirGMID = p.HeirID
	fc.HandoverBonusUntil = ws.Clock.Tick + 24
	if err := kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc); err != nil {
		return err
	}
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletFamilyBusinessHandover, bizEnt.ID, ws.Clock.Tick),
		StoryletID: modern.StoryletFamilyBusinessHandover,
		TargetID:   bizEnt.ID,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.family_business_handover.title", nil),
		Body:       kernel.NewTextRef("modern.story.family_business_handover.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "complete_succession", Label: kernel.NewTextRef("modern.story.family_business_handover.choice_complete", nil)},
			{ID: "non_executive_advisor", Label: kernel.NewTextRef("modern.story.family_business_handover.choice_advisor", nil)},
		},
	})
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.business_handover_started", map[string]kernel.ParamValue{
		"Business": kernel.EntityParam(bizEnt.ID),
		"Heir":     kernel.EntityParam(p.HeirID),
	}), nil)
	return nil
}

// --- 4. ManageTermLife ---

// ManageTermLifePayload enrolls, resizes, or cancels an actuarial term life insurance contract (<65 payout).
type ManageTermLifePayload struct {
	Action string `json:"action"`         // "enroll" | "change_tier" | "cancel"
	Tier   string `json:"tier,omitempty"` // "2x" | "5x" | "10x"
}

type manageTermLifePlan struct {
	ActorID      kernel.EntityID
	Action       string
	Tier         string
	FaceLocal    kernel.Amount
	MonthlyLocal kernel.Amount
	Currency     kernel.ResourceID
	HHPoolID     kernel.EntityID
	ExpiresTick  kernel.Tick
}

type manageTermLifeHandler struct{ eng *Engine }

func (h *manageTermLifeHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ManageTermLifePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	action := strings.ToLower(strings.TrimSpace(p.Action))
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)

	switch action {
	case "cancel":
		hasActiveContract := false
		for _, c := range state.Contracts.ActiveOutflows() {
			if c.Payer == actor.ID && c.Kind == "term_life" {
				hasActiveContract = true
				break
			}
		}
		if !hasActiveContract && soc.TermLifeTier == "" {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusPrereq, PrereqTextEN: "Active Policy", PrereqTextRU: "Активный полис", Detail: "term_life_not_active",
			}
		}
		zeroTxt := h.eng.FormatDisplayMoney(0, cc.Currency)
		return ActionPlan{
			CommandType: CmdManageTermLife,
			GuaranteedDeltas: []PlanDelta{{
				Label:     kernel.NewTextRef("modern.delta.term_life", nil),
				Before:    soc.TermLifeTier,
				BeforeRef: termLifeTierRefPtr(soc.TermLifeTier),
				After:     fmt.Sprintf("Off (%s surrender)", zeroTxt),
				AfterRef:  textRefPtr("modern.preview.off_surrender", map[string]kernel.ParamValue{"Amount": kernel.StrParam(zeroTxt)}),
				Delta:     zeroTxt + " fee",
				DeltaRef:  textRefPtr("modern.preview.fee_amt", map[string]kernel.ParamValue{"Amount": kernel.StrParam(zeroTxt)}),
			}},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: manageTermLifePlan{
				ActorID:  actor.ID,
				Action:   "cancel",
				Currency: cc.Currency,
			},
		}, nil

	case "enroll", "change_tier":
		if pc.AgeYears < modern.TermLifeMinAge || pc.AgeYears > modern.TermLifeMaxEntryAge {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusAgeLocked, MinAge: modern.TermLifeMinAge, Detail: "term_life_age_window",
			}
		}
		tier := strings.ToLower(strings.TrimSpace(p.Tier))
		if modern.TermLifeTierMultiplier(tier) <= 0 {
			return ActionPlan{}, fmt.Errorf("%w: unknown term life tier %q", ErrInvalidCommand, p.Tier)
		}
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
		faceLocal := modern.TermLifeFaceAmount(tier, scaledWage)
		smoker, chronicUncontrolled := personTermLifeRiskFactors(state, h.eng.Components, actor)
		// v2.19.0 I5: Live actuarial Term-Life pricing integrating Birthseed's own ComputeMonthlyMortalityHazard.
		hcActor, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
		qMort := modern.ComputeMonthlyMortalityHazard(cc, actor, pc, &hcActor, 1.0, 12.0)
		monthly := modern.ComputeActuarialTermLifePremium(faceLocal, qMort, smoker, chronicUncontrolled)
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, monthly) {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: monthly,
				RequiredCcy:   cc.Currency,
				Detail:        "insufficient funds for term life monthly premium",
			}
		}
		expiresTick := pc.BirthTick + kernel.Tick(modern.TermLifeExpireAge*12)
		if expiresTick <= state.Clock.Tick {
			expiresTick = state.Clock.Tick + 12
		}
		return ActionPlan{
			CommandType: CmdManageTermLife,
			GuaranteedDeltas: []PlanDelta{{
				Label:     kernel.NewTextRef("modern.delta.term_life", nil),
				Before:    soc.TermLifeTier,
				BeforeRef: termLifeTierRefPtr(soc.TermLifeTier),
				After:     fmt.Sprintf("%s (%s until 65)", strings.ToUpper(tier), h.eng.FormatDisplayMoney(faceLocal, cc.Currency)),
				AfterRef: textRefPtr("modern.preview.term_life_after", map[string]kernel.ParamValue{
					"Tier": kernel.StrParam(strings.ToUpper(tier)),
					"Face": kernel.StrParam(h.eng.FormatDisplayMoney(faceLocal, cc.Currency)),
				}),
				Delta: fmt.Sprintf("-%s/mo", h.eng.FormatDisplayMoney(monthly, cc.Currency)),
				DeltaRef: textRefPtr("modern.preview.minus_money_mo", map[string]kernel.ParamValue{
					"Amount": kernel.StrParam(h.eng.FormatDisplayMoney(monthly, cc.Currency)),
				}),
			}},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: manageTermLifePlan{
				ActorID:      actor.ID,
				Action:       action,
				Tier:         tier,
				FaceLocal:    faceLocal,
				MonthlyLocal: monthly,
				Currency:     cc.Currency,
				HHPoolID:     cc.HouseholdPoolID,
				ExpiresTick:  expiresTick,
			},
		}, nil

	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown term life action %q", ErrInvalidCommand, p.Action)
	}
}

func (h *manageTermLifeHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(manageTermLifePlan)
	if !ok {
		return fmt.Errorf("%w: invalid manage_term_life plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: missing actor entity", ErrInvalidCommand)
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	deactivateSocialContractKind(ws, actor.ID, "term_life")

	if p.Action == "cancel" {
		soc.TermLifeTier = ""
		soc.TermLifeFaceLocal = 0
		soc.TermLifeCurrency = ""
		soc.TermLifeExpiresAge = 0
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
			return err
		}
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.term_life_cancelled", nil), nil)
		return nil
	}

	if p.MonthlyLocal > 0 && p.HHPoolID != 0 {
		ws.Contracts.Add(kernel.Contract{
			Kind:      "term_life",
			Direction: kernel.DirectionOutflow,
			Priority:  kernel.PriorityEssential,
			Payer:     actor.ID,
			Payee:     p.HHPoolID,
			Resource:  p.Currency,
			Amount:    p.MonthlyLocal,
			OnDefault: kernel.DefaultCancel,
			Source:    kernel.NewTextRef("modern.delta.term_life", nil),
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: p.ExpiresTick,
			Active:    true,
		})
	}
	soc.TermLifeTier = p.Tier
	soc.TermLifeFaceLocal = p.FaceLocal
	soc.TermLifeCurrency = p.Currency
	soc.TermLifeExpiresAge = modern.TermLifeExpireAge
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.term_life_enrolled", map[string]kernel.ParamValue{
		"Tier": kernel.StrParam(strings.ToUpper(p.Tier)),
		"Face": kernel.MoneyValParam(p.FaceLocal, p.Currency),
	}), nil)
	return nil
}

// --- Shared Helpers & Storylet Resolvers ---

func (e *Engine) ownedBusinessForActor(state *kernel.WorldState, actorID, bizID kernel.EntityID) (*kernel.Entity, modern.FirmComponent, error) {
	if bizID == 0 {
		return nil, modern.FirmComponent{}, &ActionBlockedError{
			Code:      "modern.err.cmd.requires_owned_business",
			Status:    wire.ActionStatusPrereq,
			PrereqKey: "modern.prereq.owned_business",
			Detail:    "business_id required",
		}
	}
	bizEnt := state.Entities.Get(bizID)
	if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
		return nil, modern.FirmComponent{}, fmt.Errorf("%w: business %d not found", ErrInvalidCommand, bizID)
	}
	if len(state.Graph.FindBetween(actorID, bizID, kernel.RelOwns)) == 0 {
		return nil, modern.FirmComponent{}, fmt.Errorf("%w: business %d not owned by active actor", ErrInvalidCommand, bizID)
	}
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, e.Components, modern.CompFirm)
	if !okF || !fc.PlayerOwned {
		return nil, modern.FirmComponent{}, fmt.Errorf("%w: business %d not player owned", ErrInvalidCommand, bizID)
	}
	return bizEnt, fc, nil
}

func (e *Engine) isEligibleBusinessHeir(state *kernel.WorldState, actorID, heirID kernel.EntityID) bool {
	if heirID == 0 || heirID == actorID {
		return false
	}
	if len(state.Graph.FindBetween(actorID, heirID, kernel.RelChild)) == 0 &&
		len(state.Graph.FindBetween(actorID, heirID, kernel.RelGrandchild)) == 0 {
		return false
	}
	hEnt := state.Entities.Get(heirID)
	if hEnt == nil || !hEnt.Alive || hEnt.Kind != kernel.KindPerson {
		return false
	}
	hpc, ok, _ := kernel.GetComponent[modern.PersonComponent](hEnt, e.Components, modern.CompPerson)
	return ok && hpc.AgeYears >= 18 && hpc.LegalStatus != modern.LegalStatusIncarcerated
}

func personTermLifeRiskFactors(state *kernel.WorldState, comps *kernel.ComponentRegistry, ent *kernel.Entity) (smoker, chronicUncontrolled bool) {
	if state == nil || comps == nil || ent == nil {
		return false, false
	}
	hc, okHC, _ := kernel.GetComponent[modern.HealthComponent](ent, comps, modern.CompHealth)
	if !okHC {
		return false, false
	}
	for _, hb := range hc.Habits {
		if hb.Kind == modern.HabitSmoking && (hb.Stage == modern.HabitStageCasual || hb.Stage == modern.HabitStageDependent) {
			smoker = true
			break
		}
	}
	for _, ch := range hc.Chronics {
		if ch.Stage == "uncontrolled" {
			chronicUncontrolled = true
			break
		}
	}
	return smoker, chronicUncontrolled
}

// activeTermLifeCoverage resolves active term life face value ONCE (taking max(contract, shop fallback) with zero double payout).
func activeTermLifeCoverage(ws *kernel.WorldState, comps *kernel.ComponentRegistry, personID kernel.EntityID, scaledWage kernel.Amount, localCcy kernel.ResourceID) (face kernel.Amount, ccy kernel.ResourceID, source string) {
	if ws == nil || comps == nil || personID == 0 {
		return 0, "", ""
	}
	ent := ws.Entities.Get(personID)
	if ent == nil {
		return 0, "", ""
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](ent, comps, modern.CompPerson)
	if hasPC && pc.AgeYears >= modern.TermLifeExpireAge {
		return 0, "", ""
	}
	soc, hasSoc, _ := kernel.GetComponent[modern.SocialProfileComponent](ent, comps, modern.CompSocial)
	var contractFace kernel.Amount
	var contractCcy kernel.ResourceID
	if hasSoc && soc.TermLifeFaceLocal > 0 && soc.TermLifeCurrency != "" {
		hasContract := false
		for _, c := range ws.Contracts.Items {
			if c.Active && c.Payer == personID && c.Kind == "term_life" {
				hasContract = true
				break
			}
		}
		if hasContract || !ent.Alive {
			contractFace = soc.TermLifeFaceLocal
			contractCcy = soc.TermLifeCurrency
		}
	}

	var shopFace kernel.Amount
	if scaledWage > 0 && localCcy != "" {
		for _, edge := range ws.Graph.Outgoing(personID, kernel.RelOwns) {
			itEnt := ws.Entities.Get(edge.To)
			if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
				continue
			}
			ic, okI, _ := kernel.GetComponent[modern.ItemComponent](itEnt, comps, modern.CompItem)
			if okI && ic.DefID == modern.TermLifeShopFallbackKey && ic.IsActivePaid() {
				shopFace = modern.TermLifeFaceAmount(modern.TermLifeTier5x, scaledWage)
				break
			}
		}
	}

	contractUSD := modern.ConvertCurrencyFX(ws, contractFace, contractCcy, kernel.ReserveCurrency)
	shopUSD := modern.ConvertCurrencyFX(ws, shopFace, localCcy, kernel.ReserveCurrency)
	if contractUSD >= shopUSD && contractFace > 0 {
		return contractFace, contractCcy, "contract"
	}
	if shopFace > 0 {
		return shopFace, localCcy, "shop"
	}
	return 0, "", ""
}

func (e *Engine) formatEstateInterruptEffects(lang, storyletID, choiceID string) string {
	ru := lang == "ru"
	switch storyletID {
	case modern.StoryletFamilyBereavementEstate:
		switch choiceID {
		case "honor_wishes":
			if ru {
				return "Репутация +3 · Снятие стресса от горя -4"
			}
			return "Reputation +3 · Grief Stress Relief -4"
		case "liquidate_assets":
			if ru {
				return "Ускоренное закрытие · Стресс -2"
			}
			return "Clean Expedited Closure · Stress -2"
		case "settle_quietly":
			if ru {
				return "Закрытие в кругу семьи · Стресс -3 · Репутация +1"
			}
			return "Private Family Settlement · Stress -3 · Reputation +1"
		}
	case modern.StoryletFamilyBusinessHandover:
		switch choiceID {
		case "complete_succession":
			if ru {
				return "Передача права владения преемнику · Бонус преемственности +10% на 36м · Реп. +4"
			}
			return "Transfer Business Equity to Heir · +10% Continuity for 36m · Rep +4"
		case "non_executive_advisor":
			if ru {
				return "Сохранить долю владельца · Преемник управляет (-50% расходов на ГД) · Стресс -4"
			}
			return "Keep Ownership Equity · Heir Runs Ops (-50% GM Cost) · Stress -4"
		}
	}
	return ""
}

func (e *Engine) resolveV0133EstateStoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor, _, _, _, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	switch intr.StoryletID {
	case modern.StoryletFamilyBereavementEstate:
		switch choiceID {
		case "honor_wishes":
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+3, -100, 100)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4, 0, 100)
		case "liquidate_assets":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2, 0, 100)
		default:
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+1, -100, 100)
		}
		if sibID := lowestLivingRelID(ws, actor.ID, kernel.RelSibling); intr.TargetID != 0 && sibID != 0 && !hasPendingStoryletSim(ws, modern.StoryletEstateSiblingDispute) {
			hasFormalWill := false
			if socEstate, okSoc, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial); okSoc {
				hasFormalWill = modern.NormalizeWillPreset(socEstate.Will.Preset) != modern.WillPresetIntestate
			}
			disputeProb := 0.42
			if hasFormalWill {
				disputeProb = 0.22
			}
			if kernel.SplitRNG(ws.Seed, "estate_sibling_dispute", intr.TargetID, ws.Clock.Tick).Float64() < disputeProb {
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:                fmt.Sprintf("intr_%s_%d_%d", modern.StoryletEstateSiblingDispute, intr.TargetID, ws.Clock.Tick),
					StoryletID:        modern.StoryletEstateSiblingDispute,
					Tick:              ws.Clock.Tick,
					PhaseOrder:        int(kernel.PhasePlayer),
					EventSeq:          ws.NextEventSeq(),
					TargetID:          intr.TargetID,
					SecondaryTargetID: sibID,
					Title:             kernel.NewTextRef("modern.story.estate_sibling_dispute.title", map[string]kernel.ParamValue{"Sibling": kernel.EntityParam(sibID)}),
					Body:              kernel.NewTextRef("modern.story.estate_sibling_dispute.body", map[string]kernel.ParamValue{"Sibling": kernel.EntityParam(sibID)}),
					Choices: []kernel.InterruptChoice{
						{ID: "split_amicably", Label: kernel.NewTextRef("modern.story.estate_sibling_dispute.choice_split", nil)},
						{ID: "litigate_probate", Label: kernel.NewTextRef("modern.story.estate_sibling_dispute.choice_litigate", nil)},
						{ID: "buy_out_sibling", Label: kernel.NewTextRef("modern.story.estate_sibling_dispute.choice_buyout", nil)},
					},
				})
			}
		}
	case modern.StoryletFamilyBusinessHandover:
		bizID := intr.TargetID
		if bizID == 0 {
			for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
				if ent := ws.Entities.Get(edge.To); ent != nil && ent.Alive && ent.Kind == kernel.KindBusiness {
					if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ent, ctx.Components, modern.CompFirm); ok && fc.HeirGMID != 0 {
						bizID = ent.ID
						break
					}
				}
			}
		}
		if choiceID == "complete_succession" && bizID != 0 {
			if bizEnt := ws.Entities.Get(bizID); bizEnt != nil && bizEnt.Alive {
				if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm); okF && fc.HeirGMID != 0 {
					for _, edge := range slices.Clone(ws.Graph.Outgoing(actor.ID, kernel.RelOwns)) {
						if edge.To == bizID {
							ws.Graph.Remove(edge.ID)
						}
					}
					ws.Graph.Add(kernel.Relation{
						From:      fc.HeirGMID,
						To:        bizID,
						Kind:      kernel.RelOwns,
						CreatedAt: ws.Clock.Tick,
					})
					fc.HasGM = true
					fc.HandoverBonusUntil = max(fc.HandoverBonusUntil, ws.Clock.Tick+36)
					modern.ReassignCapTableFounder(&fc, fc.HeirGMID)
					_ = kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc)
					ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.business_handover_completed", map[string]kernel.ParamValue{
						"Business": kernel.EntityParam(bizID),
						"Heir":     kernel.EntityParam(fc.HeirGMID),
					}), nil)
				}
			}
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+4, -100, 100)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2, 0, 100)
		} else {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
		}
	}
}

func termLifeTierRefPtr(tier string) *kernel.TextRef {
	if tier == "" {
		return textRefPtr("modern.preview.none", nil)
	}
	return textRefPtr("core.literal_text", map[string]kernel.ParamValue{
		"Text": kernel.StrParam(strings.ToUpper(tier)),
	})
}
