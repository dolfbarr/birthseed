package sim

import (
	"encoding/json"
	"fmt"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// v0.21.3 two-phase command identifiers (Bucket List, Civil Lawsuits & Granular Mental Health).
const (
	CmdToggleBucketGoal   = "toggle_bucket_goal"
	CmdFileCivilLawsuit   = "file_civil_lawsuit"
	CmdSettleCivilLawsuit = "settle_civil_lawsuit"
	CmdTogglePsychMed     = "toggle_psych_med"
)

// ToggleBucketGoalPayload toggles an uncompleted lifetime aspiration on/off for the active character.
type ToggleBucketGoalPayload struct {
	GoalID string `json:"goal_id"`
}

// FileCivilLawsuitPayload initiates a non-criminal civil claim as plaintiff.
type FileCivilLawsuitPayload struct {
	Kind          string `json:"kind"`
	RetainCounsel bool   `json:"retain_counsel,omitempty"`
}

// SettleCivilLawsuitPayload accepts or pays the pretrial settlement for an active civil case.
type SettleCivilLawsuitPayload struct {
	CaseID string `json:"case_id,omitempty"`
}

// TogglePsychMedPayload toggles psychiatric medication treatment; nil Enable flips the current state.
type TogglePsychMedPayload struct {
	Enable *bool `json:"enable,omitempty"`
}

func (e *Engine) registerV0213Commands() {
	e.RegisterCommand(CmdToggleBucketGoal, &toggleBucketGoalHandler{eng: e})
	e.RegisterCommand(CmdFileCivilLawsuit, &fileCivilLawsuitHandler{eng: e})
	e.RegisterCommand(CmdSettleCivilLawsuit, &settleCivilLawsuitHandler{eng: e})
	e.RegisterCommand(CmdTogglePsychMed, &togglePsychMedHandler{eng: e})
}

func civilUSDToLocal(ws *kernel.WorldState, comps *kernel.ComponentRegistry, usdAmt kernel.Amount, ccy kernel.ResourceID) kernel.Amount {
	if usdAmt <= 0 {
		return 0
	}
	if ccy == "" || ccy == kernel.ReserveCurrency || ws == nil || ws.Ledger == nil {
		return modern.ScaleUSDReal2026ToLocal(usdAmt, modern.USCPIIndex(ws, comps), 1.0)
	}
	fx := ws.Ledger.FXRates[ccy]
	if fx <= 0 {
		fx = 1.0
	}
	return modern.ScaleUSDReal2026ToLocal(usdAmt, modern.USCPIIndex(ws, comps), fx)
}

func civilPlaintiffFilingCostUSD(kind string, claimUSD kernel.Amount, retainerActive, retainCounsel bool) kernel.Amount {
	_ = kind
	if retainCounsel {
		if retainerActive {
			return 0
		}
		return modern.CivilLawsuitCounselFeeUSD(claimUSD, false)
	}
	filing := modern.CivilLawsuitCourtCostUSD(claimUSD) / 4
	if filing < 15_000 {
		filing = 15_000 // $150 clerk filing fee pro se
	}
	return filing
}

type civilPlaintiffEligibility struct {
	Eligible bool
	ReasonEN string
	ReasonRU string
	PrereqEN string
	PrereqRU string
	Detail   string
}

func evaluateCivilPlaintiffEligibility(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actor *kernel.Entity,
	pc modern.PersonComponent,
	kind string,
) civilPlaintiffEligibility {
	switch kind {
	case modern.CivilKindWrongfulTerm:
		if pc.LastLayoffInvoluntary && ws.Clock.Tick > 0 && pc.LastLayoffTick > 0 && ws.Clock.Tick-pc.LastLayoffTick <= 6 {
			return civilPlaintiffEligibility{Eligible: true}
		}
		return civilPlaintiffEligibility{
			ReasonEN: "Requires involuntary layoff within the past 6 months",
			ReasonRU: "Требуется вынужденное увольнение за последние 6 месяцев",
			PrereqEN: "Recent Layoff",
			PrereqRU: "Увольнение (<6м)",
			Detail:   "civil_prereq_wrongful_term",
		}
	case modern.CivilKindLandlordTenant:
		hasLease := pc.HousingMode == modern.HousingRent && pc.PrimaryLeaseContractID != 0
		if !hasLease && ws != nil && ws.Contracts != nil {
			for _, c := range ws.Contracts.ActiveOutflows() {
				if c.Payer == actor.ID && c.Kind == "rent" {
					hasLease = true
					break
				}
			}
		}
		if hasLease {
			return civilPlaintiffEligibility{Eligible: true}
		}
		return civilPlaintiffEligibility{
			ReasonEN: "Requires an active residential lease",
			ReasonRU: "Требуется действующий договор аренды жилья",
			PrereqEN: "Active Lease",
			PrereqRU: "Договор аренды",
			Detail:   "civil_prereq_landlord_tenant",
		}
	case modern.CivilKindIPPatent:
		hasOwnedFirm := false
		if ws != nil && ws.Graph != nil && comps != nil {
			for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
				if target := ws.Entities.Get(edge.To); target != nil && target.Alive && target.Kind == kernel.KindBusiness {
					if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](target, comps, modern.CompFirm); okF && fc.PlayerOwned {
						hasOwnedFirm = true
						break
					}
				}
			}
		}
		if len(pc.Patents) > 0 || pc.PublicationsCount > 0 || hasOwnedFirm {
			return civilPlaintiffEligibility{Eligible: true}
		}
		return civilPlaintiffEligibility{
			ReasonEN: "Requires a granted patent, publication, or owned business",
			ReasonRU: "Требуется патент, научная публикация или собственный бизнес",
			PrereqEN: "Patent/Publication/Firm",
			PrereqRU: "Патент/Бизнес",
			Detail:   "civil_prereq_ip_patent",
		}
	case modern.CivilKindDefamationNDA:
		hasSeniorProfile := actor.BaseStats["core:stat:reputation"] >= 45 || pc.CivicOffice != nil
		if !hasSeniorProfile && comps != nil {
			if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, comps, modern.CompCareer); okC && car.EmployerID != 0 && car.Rung >= 4 {
				hasSeniorProfile = true
			}
		}
		if !hasSeniorProfile && ws != nil && ws.Graph != nil && comps != nil {
			for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
				if target := ws.Entities.Get(edge.To); target != nil && target.Alive && target.Kind == kernel.KindBusiness {
					if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](target, comps, modern.CompFirm); okF && fc.PlayerOwned && fc.PublicMarketID != 0 {
						hasSeniorProfile = true
						break
					}
				}
			}
		}
		if hasSeniorProfile {
			return civilPlaintiffEligibility{Eligible: true}
		}
		return civilPlaintiffEligibility{
			ReasonEN: "Requires Reputation 45+, Rung 4+ executive role, public firm, or civic office",
			ReasonRU: "Требуется репутация 45+, уровень 4+, публичная фирма или госдолжность",
			PrereqEN: "Public Standing",
			PrereqRU: "Публичный статус",
			Detail:   "civil_prereq_defamation_nda",
		}
	default:
		return civilPlaintiffEligibility{
			ReasonEN: "Unsupported plaintiff cause of action",
			ReasonRU: "Недопустимое основание для гражданского иска",
			Detail:   "unsupported civil cause",
		}
	}
}

// --- 1. Toggle Bucket-List Aspiration (0m) ---

type toggleBucketGoalPlan struct {
	ActorID kernel.EntityID
	GoalID  string
	Enable  bool
}

type toggleBucketGoalHandler struct{ eng *Engine }

func (h *toggleBucketGoalHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ToggleBucketGoalPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	def, ok := modern.LookupBucketGoal(p.GoalID)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown bucket goal %q", ErrInvalidCommand, p.GoalID)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 12 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked, MinAge: 12, Detail: "bucket_list_age_locked",
		}
	}

	idx := -1
	for i, g := range pc.BucketList {
		if g.GoalID == def.ID {
			idx = i
			if g.Completed {
				return ActionPlan{}, &ActionBlockedError{
					Status:       wire.ActionStatusCompleted,
					PrereqTextEN: "Completed",
					PrereqTextRU: "Выполнено",
					Detail:       "bucket goal already completed",
				}
			}
			break
		}
	}

	enable := idx < 0
	curLen := len(pc.BucketList)
	var nextLen int
	deltaTxt := "+1"
	if enable {
		if curLen >= modern.BucketListMaxSelection {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "Max 5 Goals",
				PrereqTextRU: "Максимум 5 целей",
				Detail:       "bucket_list_full",
			}
		}
		nextLen = curLen + 1
	} else {
		if curLen <= modern.BucketListMinSelection {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Min 3 Goals",
				PrereqTextRU: "Минимум 3 цели",
				Detail:       "bucket_list_min_three",
			}
		}
		nextLen = curLen - 1
		deltaTxt = "-1"
	}

	return ActionPlan{
		CommandType: CmdToggleBucketGoal,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.bucket_list", nil),
			Before: fmt.Sprintf("%d", curLen),
			After:  fmt.Sprintf("%d", nextLen),
			Delta:  deltaTxt,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: toggleBucketGoalPlan{
			ActorID: actor.ID,
			GoalID:  def.ID,
			Enable:  enable,
		},
	}, nil
}

func (h *toggleBucketGoalHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(toggleBucketGoalPlan)
	if !ok {
		return fmt.Errorf("%w: invalid toggle_bucket_goal plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if p.Enable {
		exists := false
		for _, g := range pc.BucketList {
			if g.GoalID == p.GoalID {
				exists = true
				break
			}
		}
		if !exists && len(pc.BucketList) < modern.BucketListMaxSelection {
			pc.BucketList = append(pc.BucketList, modern.BucketGoalRecord{
				GoalID:       p.GoalID,
				SelectedTick: ws.Clock.Tick,
			})
		}
	} else {
		filtered := make([]modern.BucketGoalRecord, 0, len(pc.BucketList))
		for _, g := range pc.BucketList {
			if g.GoalID == p.GoalID && !g.Completed {
				continue
			}
			filtered = append(filtered, g)
		}
		pc.BucketList = filtered
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- 2. File Civil Lawsuit as Plaintiff (1m) ---

type fileCivilLawsuitPlan struct {
	ActorID       kernel.EntityID
	HHPoolID      kernel.EntityID
	Currency      kernel.ResourceID
	CountryISO3   string
	Kind          string
	ClaimUSD      kernel.Amount
	SettlementUSD kernel.Amount
	UpfrontLocal  kernel.Amount
	DepthUSD      kernel.Amount
	RetainCounsel bool
	WinOdds       float64
}

type fileCivilLawsuitHandler struct{ eng *Engine }

func (h *fileCivilLawsuitHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p FileCivilLawsuitPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "civil_age_locked",
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Incarcerated",
			PrereqTextRU: "В заключении",
			Detail:       "civil_incarcerated",
		}
	}
	if !modern.IsValidCivilLawsuitKind(p.Kind) || p.Kind == modern.CivilKindMalpractice {
		return ActionPlan{}, fmt.Errorf("%w: invalid plaintiff civil lawsuit kind %q", ErrInvalidCommand, p.Kind)
	}
	if len(pc.ActiveCivilCases) >= modern.MaxActiveCivilCases {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Docket Full (2)",
			PrereqTextRU: "Максимум 2 дела",
			Detail:       "civil_docket_full",
		}
	}
	if pc.CivilCooldowns != nil && pc.CivilCooldowns[p.Kind] > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: int(pc.CivilCooldowns[p.Kind] - state.Clock.Tick),
			Detail:         "civil_cooldown",
		}
	}
	elig := evaluateCivilPlaintiffEligibility(state, h.eng.Components, actor, pc, p.Kind)
	if !elig.Eligible {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: elig.PrereqEN,
			PrereqTextRU: elig.PrereqRU,
			Detail:       elig.Detail,
		}
	}

	var monthlyIncUSD kernel.Amount
	if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); okC && car.EmployerID != 0 {
		monthlyIncUSD = modern.ConvertCurrencyFX(state, car.MonthlySalary, car.Currency, kernel.ReserveCurrency)
	}
	claimUSD := modern.CivilLawsuitBaseClaimUSD(p.Kind, cc.GDPPerCapitaUSD, monthlyIncUSD)
	settleUSD := modern.CivilLawsuitSettlementUSD(claimUSD)
	retainerActive := pc.TaxRetainerActive || actorHasTaxRetainerItem(state, h.eng.Components, actor.ID)
	upfrontUSD := civilPlaintiffFilingCostUSD(p.Kind, claimUSD, retainerActive, p.RetainCounsel)
	upfrontLocal := civilUSDToLocal(state, h.eng.Components, upfrontUSD, cc.Currency)
	if upfrontLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, upfrontLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: upfrontLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient cash to file civil lawsuit",
		}
	}

	winOdds := modern.ComputeCivilWinOdds(
		p.Kind,
		modern.CivilRolePlaintiff,
		cc.LayoffEPLMult,
		pc.LegalDefenseTier,
		retainerActive,
		p.RetainCounsel,
		actor.BaseStats["core:stat:reputation"],
	)

	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.civil_docket", nil),
			Before: fmt.Sprintf("%d/%d", len(pc.ActiveCivilCases), modern.MaxActiveCivilCases),
			After:  fmt.Sprintf("%d/%d", len(pc.ActiveCivilCases)+1, modern.MaxActiveCivilCases),
			Delta:  "3m",
		},
	}
	if upfrontLocal > 0 {
		bal := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal-upfrontLocal, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(upfrontLocal, cc.Currency),
		})
	}
	claimLocal := civilUSDToLocal(state, h.eng.Components, claimUSD, cc.Currency)
	courtLossUSD := modern.CivilLawsuitCourtCostUSD(claimUSD)
	courtLossLocal := civilUSDToLocal(state, h.eng.Components, courtLossUSD, cc.Currency)

	return ActionPlan{
		CommandType:      CmdFileCivilLawsuit,
		GuaranteedDeltas: deltas,
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      0.46,
			FinalOdds:     winOdds,
			Deterministic: false,
		},
		OnSuccess: []PlanDelta{{
			Label: kernel.NewTextRef("modern.delta.civil_award", nil),
			Delta: "+" + h.eng.FormatDisplayMoney(claimLocal, cc.Currency),
		}},
		OnFailure: []PlanDelta{{
			Label: kernel.NewTextRef("modern.delta.civil_costs", nil),
			Delta: "-" + h.eng.FormatDisplayMoney(courtLossLocal, cc.Currency),
		}},
		InternalData: fileCivilLawsuitPlan{
			ActorID:       actor.ID,
			HHPoolID:      cc.HouseholdPoolID,
			Currency:      cc.Currency,
			CountryISO3:   cc.ISO3,
			Kind:          p.Kind,
			ClaimUSD:      claimUSD,
			SettlementUSD: settleUSD,
			UpfrontLocal:  upfrontLocal,
			DepthUSD:      city.MonthlyDepthUSD,
			RetainCounsel: p.RetainCounsel,
			WinOdds:       winOdds,
		},
	}, nil
}

func (h *fileCivilLawsuitHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(fileCivilLawsuitPlan)
	if !ok {
		return fmt.Errorf("%w: invalid file_civil_lawsuit plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if p.UpfrontLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.UpfrontLocal, depth, "civil:file_lawsuit"); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	if pc.CivilCooldowns == nil {
		pc.CivilCooldowns = make(map[string]kernel.Tick)
	}
	pc.CivilCooldowns[p.Kind] = ws.Clock.Tick + 24

	caseID := fmt.Sprintf("civ_%s_%d_%d", p.Kind, ws.Clock.Tick, len(pc.ActiveCivilCases)+len(pc.CivilHistory)+1)
	pc.ActiveCivilCases = append(pc.ActiveCivilCases, modern.CivilLawsuit{
		CaseID:          caseID,
		Kind:            p.Kind,
		Role:            modern.CivilRolePlaintiff,
		CountryISO3:     p.CountryISO3,
		ClaimUSD:        p.ClaimUSD,
		SettlementUSD:   p.SettlementUSD,
		RetainedCounsel: p.RetainCounsel,
		FiledTick:       ws.Clock.Tick,
		ResolveTick:     ws.Clock.Tick + modern.CivilCaseDurationTicks,
		WinOdds:         p.WinOdds,
	})
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.civil_lawsuit_filed", map[string]kernel.ParamValue{
		"Kind": kernel.RefParam(kernel.NewTextRef("modern.civil.kind."+p.Kind, nil)),
	}), nil)
	return nil
}

// --- 3. Settle Active Civil Lawsuit (0m) ---

type settleCivilLawsuitPlan struct {
	ActorID    kernel.EntityID
	HHPoolID   kernel.EntityID
	Currency   kernel.ResourceID
	CaseID     string
	Kind       string
	Role       string
	SettleUSD  kernel.Amount
	AmountLoc  kernel.Amount
	DepthUSD   kernel.Amount
	CaseIsPaid bool
}

type settleCivilLawsuitHandler struct{ eng *Engine }

func (h *settleCivilLawsuitHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SettleCivilLawsuitPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if len(pc.ActiveCivilCases) == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Active Lawsuit",
			PrereqTextRU: "Активный иск",
			Detail:       "no active civil case matching selection",
		}
	}
	chosenIdx := -1
	if p.CaseID == "" {
		chosenIdx = 0
	} else {
		for i, c := range pc.ActiveCivilCases {
			if c.CaseID == p.CaseID {
				chosenIdx = i
				break
			}
		}
	}
	if chosenIdx < 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Active Lawsuit",
			PrereqTextRU: "Активный иск",
			Detail:       "no active civil case matching selection",
		}
	}
	c := pc.ActiveCivilCases[chosenIdx]
	settleUSD := c.SettlementUSD
	if settleUSD <= 0 {
		settleUSD = modern.CivilLawsuitSettlementUSD(c.ClaimUSD)
	}
	amtLocal := civilUSDToLocal(state, h.eng.Components, settleUSD, cc.Currency)
	isDefendant := c.Role == modern.CivilRoleDefendant
	if isDefendant && amtLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, amtLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: amtLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient cash to settle civil lawsuit",
		}
	}

	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	deltaCash := amtLocal
	if isDefendant {
		deltaCash = -amtLocal
	}
	return ActionPlan{
		CommandType: CmdSettleCivilLawsuit,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.civil_docket", nil),
				Before: fmt.Sprintf("%d", len(pc.ActiveCivilCases)),
				After:  fmt.Sprintf("%d", len(pc.ActiveCivilCases)-1),
				Delta:  "-1",
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal+deltaCash, cc.Currency),
				Delta:  formatSignedMoneyDelta(h.eng, deltaCash, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: settleCivilLawsuitPlan{
			ActorID:    actor.ID,
			HHPoolID:   cc.HouseholdPoolID,
			Currency:   cc.Currency,
			CaseID:     c.CaseID,
			Kind:       c.Kind,
			Role:       c.Role,
			SettleUSD:  settleUSD,
			AmountLoc:  amtLocal,
			DepthUSD:   city.MonthlyDepthUSD,
			CaseIsPaid: !isDefendant,
		},
	}, nil
}

func formatSignedMoneyDelta(eng *Engine, delta kernel.Amount, ccy kernel.ResourceID) string {
	sign := "+"
	abs := delta
	if abs < 0 {
		sign = "-"
		abs = -abs
	}
	return sign + eng.FormatDisplayMoney(abs, ccy)
}

func (h *settleCivilLawsuitHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(settleCivilLawsuitPlan)
	if !ok {
		return fmt.Errorf("%w: invalid settle_civil_lawsuit plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	remaining := make([]modern.CivilLawsuit, 0, len(pc.ActiveCivilCases))
	removed := false
	for _, c := range pc.ActiveCivilCases {
		if !removed && c.CaseID == p.CaseID {
			removed = true
			continue
		}
		remaining = append(remaining, c)
	}
	if !removed {
		return fmt.Errorf("%w: civil case no longer active", ErrInvalidCommand)
	}
	pc.ActiveCivilCases = remaining

	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	var netDeltaUSD kernel.Amount
	if p.CaseIsPaid {
		if p.AmountLoc > 0 && p.HHPoolID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Currency, p.AmountLoc, "civil:settle_plaintiff", true)
		}
		netDeltaUSD = p.SettleUSD
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3.0, 0, 100)
	} else {
		if p.AmountLoc > 0 && p.HHPoolID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.AmountLoc, depth, "civil:settle_defendant"); err != nil {
				return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
			}
		}
		netDeltaUSD = -p.SettleUSD
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+1.0, 0, 100)
	}

	pc.CivilHistory = append(pc.CivilHistory, modern.CivilLawsuitRecord{
		CaseID:       p.CaseID,
		Kind:         p.Kind,
		Role:         p.Role,
		Outcome:      modern.CivilOutcomeSettled,
		NetDeltaUSD:  netDeltaUSD,
		ResolvedTick: ws.Clock.Tick,
	})
	if len(pc.CivilHistory) > 30 {
		pc.CivilHistory = pc.CivilHistory[len(pc.CivilHistory)-30:]
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.civil_lawsuit_settled", map[string]kernel.ParamValue{
		"Kind":   kernel.RefParam(kernel.NewTextRef("modern.civil.kind."+p.Kind, nil)),
		"Amount": kernel.MoneyValParam(p.AmountLoc, p.Currency),
	}), nil)
	return nil
}

// --- 4. Toggle Psychiatric Medication (0m) ---

type psychMedPlan struct {
	ActorID   kernel.EntityID
	HHPoolID  kernel.EntityID
	Currency  kernel.ResourceID
	Enable    bool
	CostLocal kernel.Amount
}

type togglePsychMedHandler struct{ eng *Engine }

func (h *togglePsychMedHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p TogglePsychMedPayload
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &p)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 16 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked, MinAge: 16, Detail: "psych_med_age_locked",
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked, PrereqTextEN: "Incarcerated", PrereqTextRU: "В заключении", Detail: "psych_med_incarcerated",
		}
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	nextEnable := !hc.PsychMedActive
	if p.Enable != nil {
		nextEnable = *p.Enable
	}
	if nextEnable && !modern.HasAnyMentalHealthCondition(&hc) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Mental Health Condition",
			PrereqTextRU: "Диагноз",
			Detail:       "psych_med_requires_condition",
		}
	}

	var costLocal kernel.Amount
	if nextEnable {
		costLocal, _ = h.eng.actorHealthServiceCost(state, actor, &city, &cc, modern.PsychMedMonthlyUSD, true)
		if costLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: costLocal,
				RequiredCcy:   cc.Currency,
				Detail:        "insufficient cash to start psychiatric medication",
			}
		}
	}

	beforeRef := textRefPtr("modern.preview.off", nil)
	afterRef := textRefPtr("modern.preview.on", nil)
	deltaRef := textRefPtr("modern.preview.minus_money_mo", map[string]kernel.ParamValue{
		"Amount": kernel.StrParam(h.eng.FormatDisplayMoney(costLocal, cc.Currency)),
	})
	if !nextEnable {
		beforeRef = textRefPtr("modern.preview.on", nil)
		afterRef = textRefPtr("modern.preview.off", nil)
		deltaRef = textRefPtr("modern.preview.paused", nil)
	}

	return ActionPlan{
		CommandType: CmdTogglePsychMed,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.psych_med", nil),
			BeforeRef: beforeRef,
			AfterRef:  afterRef,
			DeltaRef:  deltaRef,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: psychMedPlan{
			ActorID:   actor.ID,
			HHPoolID:  cc.HouseholdPoolID,
			Currency:  cc.Currency,
			Enable:    nextEnable,
			CostLocal: costLocal,
		},
	}, nil
}

func (h *togglePsychMedHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(psychMedPlan)
	if !ok {
		return fmt.Errorf("%w: invalid toggle_psych_med plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth)
	if p.Enable {
		if p.CostLocal > 0 && p.HHPoolID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, 1_000_000_000, "health:psych_med_start"); err != nil {
				return fmt.Errorf("%w: %w", ErrInvalidCommand, err)
			}
		}
		hc.PsychMedActive = true
		hc.PsychMedStreakMonths = 1
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompHealth, hc); err != nil {
			return err
		}
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.psych_med_started", nil), nil)
	} else {
		hc.PsychMedActive = false
		hc.PsychMedStreakMonths = 0
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompHealth, hc); err != nil {
			return err
		}
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.psych_med_paused", nil), nil)
	}
	return nil
}

// --- 5. Defendant Civil Lawsuit Interrupt Affordability & Resolution ---

func (e *Engine) civilInterruptCostLocal(ws *kernel.WorldState, intr kernel.PendingInterrupt, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if ws == nil || intr.StoryletID != modern.StoryletCivilLawsuit {
		return 0, "", 0
	}
	actor, pc, _, cc, err := e.activeActorContext(ws)
	if err != nil {
		return 0, "", 0
	}
	claimUSD := intr.Amount
	if claimUSD <= 0 {
		claimUSD = 1_500_000
	}
	retainerActive := pc.TaxRetainerActive || actorHasTaxRetainerItem(ws, e.Components, actor.ID)
	switch choiceID {
	case modern.CivilChoiceSettle:
		settleUSD := modern.CivilLawsuitSettlementUSD(claimUSD)
		return civilUSDToLocal(ws, e.Components, settleUSD, cc.Currency), cc.Currency, cc.HouseholdPoolID
	case modern.CivilChoiceLitigate:
		feeUSD := modern.CivilLawsuitCounselFeeUSD(claimUSD, retainerActive)
		if feeUSD <= 0 {
			return 0, cc.Currency, cc.HouseholdPoolID
		}
		return civilUSDToLocal(ws, e.Components, feeUSD, cc.Currency), cc.Currency, cc.HouseholdPoolID
	default: // CivilChoiceProSe
		return 0, cc.Currency, cc.HouseholdPoolID
	}
}

func (e *Engine) resolveCivilLawsuitChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor, pc, _, cc, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	kind := string(intr.Resource)
	if !modern.IsValidCivilLawsuitKind(kind) {
		kind = modern.CivilKindLandlordTenant
	}
	claimUSD := intr.Amount
	if claimUSD <= 0 {
		claimUSD = 1_500_000
	}
	settleUSD := modern.CivilLawsuitSettlementUSD(claimUSD)
	caseID := fmt.Sprintf("civ_def_%s_%d_%d", kind, ws.Clock.Tick, len(pc.ActiveCivilCases)+len(pc.CivilHistory)+1)
	retainerActive := pc.TaxRetainerActive || actorHasTaxRetainerItem(ws, ctx.Components, actor.ID)

	costLocal, ccy, poolID := e.civilInterruptCostLocal(ws, intr, choiceID)
	if costLocal > 0 && poolID != 0 {
		_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, costLocal, 1_000_000_000, "civil:interrupt_"+choiceID)
	}

	switch choiceID {
	case modern.CivilChoiceSettle:
		pc.CivilHistory = append(pc.CivilHistory, modern.CivilLawsuitRecord{
			CaseID:       caseID,
			Kind:         kind,
			Role:         modern.CivilRoleDefendant,
			Outcome:      modern.CivilOutcomeSettled,
			NetDeltaUSD:  -settleUSD,
			ResolvedTick: ws.Clock.Tick,
		})
		if len(pc.CivilHistory) > 30 {
			pc.CivilHistory = pc.CivilHistory[len(pc.CivilHistory)-30:]
		}
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2.0, 0, 100)
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.civil_lawsuit_settled", map[string]kernel.ParamValue{
			"Kind":   kernel.RefParam(kernel.NewTextRef("modern.civil.kind."+kind, nil)),
			"Amount": kernel.MoneyValParam(costLocal, ccy),
		}), nil)
	default:
		retained := choiceID == modern.CivilChoiceLitigate
		winOdds := modern.ComputeCivilWinOdds(
			kind,
			modern.CivilRoleDefendant,
			cc.LayoffEPLMult,
			pc.LegalDefenseTier,
			retainerActive,
			retained,
			actor.BaseStats["core:stat:reputation"],
		)
		pc.ActiveCivilCases = append(pc.ActiveCivilCases, modern.CivilLawsuit{
			CaseID:          caseID,
			Kind:            kind,
			Role:            modern.CivilRoleDefendant,
			CountryISO3:     cc.ISO3,
			ClaimUSD:        claimUSD,
			SettlementUSD:   settleUSD,
			RetainedCounsel: retained,
			FiledTick:       ws.Clock.Tick,
			ResolveTick:     ws.Clock.Tick + modern.CivilCaseDurationTicks,
			WinOdds:         winOdds,
		})
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3.0, 0, 100)
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.civil_lawsuit_filed", map[string]kernel.ParamValue{
			"Kind": kernel.RefParam(kernel.NewTextRef("modern.civil.kind."+kind, nil)),
		}), nil)
	}
}

func (e *Engine) formatCivilInterruptEffects(lang, storyletID, choiceID string) string {
	if storyletID != modern.StoryletCivilLawsuit || e.State == nil {
		return ""
	}
	ru := lang == "ru"
	switch choiceID {
	case modern.CivilChoiceSettle:
		if len(e.State.PendingInterrupts) > 0 && e.State.PendingInterrupts[0].StoryletID == storyletID {
			if costLocal, ccy, _ := e.civilInterruptCostLocal(e.State, e.State.PendingInterrupts[0], choiceID); costLocal > 0 {
				costTxt := e.FormatDisplayMoney(costLocal, ccy)
				if ru {
					return fmt.Sprintf("Досудебное мировое (-%s) · Закрывает иск без судебного риска · Стресс +2", costTxt)
				}
				return fmt.Sprintf("Pretrial settlement (-%s) · Closes claim with zero verdict risk · Stress +2", costTxt)
			}
		}
		if ru {
			return "Досудебное мировое (45% от иска) · Без риска решения суда"
		}
		return "Pretrial settlement (45% of claim) · Zero verdict risk"
	case modern.CivilChoiceLitigate:
		if len(e.State.PendingInterrupts) > 0 && e.State.PendingInterrupts[0].StoryletID == storyletID {
			costLocal, ccy, _ := e.civilInterruptCostLocal(e.State, e.State.PendingInterrupts[0], choiceID)
			if costLocal == 0 {
				if ru {
					return "Судебный адвокат (покрыто абонементом: " + e.FormatDisplayMoney(0, ccy) + ") · +14% шанс победы · 3 мес."
				}
				return "Retain civil counsel (covered by Retainer: " + e.FormatDisplayMoney(0, ccy) + ") · +14% win odds · 3m trial"
			}
			costTxt := e.FormatDisplayMoney(costLocal, ccy)
			if ru {
				return fmt.Sprintf("Нанять адвоката (-%s) · +14%% шанс победы · Решение через 3 мес.", costTxt)
			}
			return fmt.Sprintf("Retain civil counsel (-%s) · +14%% win odds · 3-month verdict", costTxt)
		}
		if ru {
			return "Нанять гражданского адвоката · +14% шанс победы · Решение через 3 мес."
		}
		return "Retain civil trial counsel · +14% win odds · 3-month verdict"
	case modern.CivilChoiceProSe:
		if ru {
			return "Защищаться самостоятельно (" + e.FormatDisplayMoney(0, kernel.ReserveCurrency) + ") · Решение через 3 мес."
		}
		return "Defend pro se ($0 upfront) · Verdict in 3 months"
	default:
		return ""
	}
}
