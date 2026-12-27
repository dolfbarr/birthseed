package sim

import (
	"encoding/json"
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

const (
	CmdSetRemittance        = "modern:cmd:set_remittance"
	CmdSendRemittanceOneOff = "modern:cmd:send_remittance_one_off"
	CmdSponsorRelativeVisa  = "modern:cmd:sponsor_relative_visa"
	CmdSetChildHeritagePlan = "modern:cmd:set_child_heritage_plan"
)

func (e *Engine) registerMigrationV140Commands() {
	e.RegisterCommand(CmdSetRemittance, &setRemittanceHandler{eng: e})
	e.RegisterCommand(CmdSendRemittanceOneOff, &sendRemittanceOneOffHandler{eng: e})
	e.RegisterCommand(CmdSponsorRelativeVisa, &sponsorRelativeVisaHandler{eng: e})
	e.RegisterCommand(CmdSetChildHeritagePlan, &setChildHeritagePlanHandler{eng: e})
}

func isEligibleRemittanceRelative(ws *kernel.WorldState, actorID, recipientID kernel.EntityID) (string, bool) {
	for _, kind := range []string{kernel.RelParent, kernel.RelSibling, kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelChild, kernel.RelGrandparent} {
		if len(ws.Graph.FindBetween(actorID, recipientID, kind)) > 0 {
			return kind, true
		}
	}
	return "", false
}

// --- 1. CmdSetRemittance ---

type SetRemittancePayload struct {
	RecipientID   kernel.EntityID `json:"recipient_id"`
	MonthlyAmount kernel.Amount   `json:"monthly_amount"`
	Cancel        bool            `json:"cancel,omitempty"`
}

type setRemittancePlan struct {
	ActorID         kernel.EntityID
	RecipientID     kernel.EntityID
	TargetCountryID kernel.EntityID
	SendCcy         kernel.ResourceID
	RecvCcy         kernel.ResourceID
	MonthlyAmount   kernel.Amount
	FeeBps          int64
	Cancel          bool
}

type setRemittanceHandler struct{ eng *Engine }

func (h *setRemittanceHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetRemittancePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, fromCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	rEnt := state.Entities.Get(p.RecipientID)
	if rEnt == nil || !rEnt.Alive || rEnt.Kind != kernel.KindPerson {
		return ActionPlan{}, fmt.Errorf("%w: recipient not found", ErrInvalidCommand)
	}
	if _, okRel := isEligibleRemittanceRelative(state, actor.ID, p.RecipientID); !okRel {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "remittance_not_family"}
	}
	rPC, okR, _ := kernel.GetComponent[modern.PersonComponent](rEnt, h.eng.Components, modern.CompPerson)
	if !okR {
		return ActionPlan{}, fmt.Errorf("%w: recipient missing person component", ErrInvalidCommand)
	}
	var toCC modern.CountryComponent
	if tEnt := state.Entities.Get(rPC.ResidenceCountryID); tEnt != nil {
		toCC, _, _ = kernel.GetComponent[modern.CountryComponent](tEnt, h.eng.Components, modern.CompCountry)
	}
	recvCcy := toCC.Currency
	if recvCcy == "" {
		recvCcy = fromCC.Currency
	}
	var maxSanc float64
	for _, rid := range state.Graph.FindBetween(pc.ResidenceCountryID, rPC.ResidenceCountryID, kernel.RelSanctions) {
		if e := state.Graph.Edges[rid]; e != nil && e.Strength > maxSanc {
			maxSanc = e.Strength
		}
	}
	feeBps, blocked := modern.ComputeRemittanceCorridorFeeBps(
		fromCC.ISO3, toCC.ISO3, fromCC.Currency, recvCcy,
		fromCC.PassportTier, toCC.PassportTier, maxSanc, toCC.CapitalControlRate,
	)
	if !p.Cancel && blocked {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Corridor blocked by sanctions embargo", PrereqTextRU: "Коридор заблокирован эмбарго", Detail: "remittance_sanctions_embargo"}
	}
	if !p.Cancel && p.MonthlyAmount <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: monthly_amount must be > 0", ErrInvalidCommand)
	}
	delta := "-" + h.eng.FormatDisplayMoney(p.MonthlyAmount, fromCC.Currency) + "/mo"
	if p.Cancel {
		delta = "0"
	}
	return ActionPlan{
		CommandType: CmdSetRemittance,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.remittance", nil),
			Before: fmt.Sprintf("%.1f%% fee", float64(feeBps)/100.0),
			After:  delta,
			Delta:  delta,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setRemittancePlan{
			ActorID:         actor.ID,
			RecipientID:     p.RecipientID,
			TargetCountryID: rPC.ResidenceCountryID,
			SendCcy:         fromCC.Currency,
			RecvCcy:         recvCcy,
			MonthlyAmount:   p.MonthlyAmount,
			FeeBps:          feeBps,
			Cancel:          p.Cancel,
		},
	}, nil
}

func (h *setRemittanceHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setRemittancePlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_remittance plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)

	foundIdx := -1
	for i := range pc.Remittances {
		if pc.Remittances[i].RecipientID == p.RecipientID {
			foundIdx = i
			break
		}
	}
	if p.Cancel {
		if foundIdx >= 0 {
			pc.Remittances[foundIdx].Active = false
			if cid := pc.Remittances[foundIdx].ContractID; cid != 0 {
				if c := ws.Contracts.Get(cid); c != nil {
					c.Active = false
					ws.Contracts.RebuildIndexes()
				}
			}
		}
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		return nil
	}
	if foundIdx >= 0 {
		ord := &pc.Remittances[foundIdx]
		ord.MonthlyAmountMinor = p.MonthlyAmount
		ord.CorridorFeeBps = p.FeeBps
		ord.TargetCountryID = p.TargetCountryID
		ord.SendCurrency = p.SendCcy
		ord.ReceiveCurrency = p.RecvCcy
		ord.Active = true
		if ord.ContractID != 0 {
			if c := ws.Contracts.Get(ord.ContractID); c != nil {
				c.Amount = p.MonthlyAmount
				c.Resource = p.SendCcy
				c.Active = true
				ws.Contracts.RebuildIndexes()
			}
		}
	} else {
		cid := ws.Contracts.Add(kernel.Contract{
			Kind:      "remittance",
			Direction: kernel.DirectionOutflow,
			Priority:  kernel.PriorityDiscretionary,
			Payer:     p.ActorID,
			Payee:     p.RecipientID,
			Resource:  p.SendCcy,
			Amount:    p.MonthlyAmount,
			OnDefault: kernel.DefaultCancel,
			Active:    true,
			CreatedAt: ws.Clock.Tick,
		})
		pc.Remittances = append(pc.Remittances, modern.RemittanceOrder{
			ID:                 fmt.Sprintf("remit_%d_%d", p.RecipientID, ws.Clock.Tick),
			RecipientID:        p.RecipientID,
			ContractID:         cid.ID,
			TargetCountryID:    p.TargetCountryID,
			SendCurrency:       p.SendCcy,
			ReceiveCurrency:    p.RecvCcy,
			MonthlyAmountMinor: p.MonthlyAmount,
			CorridorFeeBps:     p.FeeBps,
			CreatedTick:        ws.Clock.Tick,
			Active:             true,
		})
	}
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.remittance_started", map[string]kernel.ParamValue{
		"Person": kernel.EntityParam(p.RecipientID),
		"Amount": kernel.MoneyValParam(p.MonthlyAmount, p.SendCcy),
	}), nil)
	return nil
}

// --- 2. CmdSendRemittanceOneOff ---

type SendRemittanceOneOffPayload struct {
	RecipientID kernel.EntityID `json:"recipient_id"`
	Amount      kernel.Amount   `json:"amount"`
}

type sendRemittanceOneOffPlan struct {
	ActorID     kernel.EntityID
	RecipientID kernel.EntityID
	SendCcy     kernel.ResourceID
	RecvCcy     kernel.ResourceID
	GrossAmount kernel.Amount
	FeeBps      int64
	DepthUSD    kernel.Amount
}

type sendRemittanceOneOffHandler struct{ eng *Engine }

func (h *sendRemittanceOneOffHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SendRemittanceOneOffPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, fromCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if p.Amount <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: amount must be > 0", ErrInvalidCommand)
	}
	rEnt := state.Entities.Get(p.RecipientID)
	if rEnt == nil || !rEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: recipient not found", ErrInvalidCommand)
	}
	if _, okRel := isEligibleRemittanceRelative(state, actor.ID, p.RecipientID); !okRel {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "remittance_not_family"}
	}
	rPC, _, _ := kernel.GetComponent[modern.PersonComponent](rEnt, h.eng.Components, modern.CompPerson)
	var toCC modern.CountryComponent
	if tEnt := state.Entities.Get(rPC.ResidenceCountryID); tEnt != nil {
		toCC, _, _ = kernel.GetComponent[modern.CountryComponent](tEnt, h.eng.Components, modern.CompCountry)
	}
	recvCcy := toCC.Currency
	if recvCcy == "" {
		recvCcy = fromCC.Currency
	}
	var maxSanc float64
	for _, rid := range state.Graph.FindBetween(pc.ResidenceCountryID, rPC.ResidenceCountryID, kernel.RelSanctions) {
		if e := state.Graph.Edges[rid]; e != nil && e.Strength > maxSanc {
			maxSanc = e.Strength
		}
	}
	feeBps, blocked := modern.ComputeRemittanceCorridorFeeBps(
		fromCC.ISO3, toCC.ISO3, fromCC.Currency, recvCcy,
		fromCC.PassportTier, toCC.PassportTier, maxSanc, toCC.CapitalControlRate,
	)
	if blocked {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "remittance_sanctions_embargo"}
	}
	bal := state.Ledger.Balance(actor.ID, fromCC.Currency)
	if bal < p.Amount {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: p.Amount, RequiredCcy: fromCC.Currency, Detail: "insufficient_funds"}
	}
	return ActionPlan{
		CommandType: CmdSendRemittanceOneOff,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(fromCC.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, fromCC.Currency),
			After:  h.eng.FormatDisplayMoney(bal-p.Amount, fromCC.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(p.Amount, fromCC.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: sendRemittanceOneOffPlan{
			ActorID:     actor.ID,
			RecipientID: p.RecipientID,
			SendCcy:     fromCC.Currency,
			RecvCcy:     recvCcy,
			GrossAmount: p.Amount,
			FeeBps:      feeBps,
			DepthUSD:    max(city.MonthlyDepthUSD, kernel.Amount(1_000_000_000)),
		},
	}, nil
}

func (h *sendRemittanceOneOffHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sendRemittanceOneOffPlan)
	if !ok {
		return fmt.Errorf("%w: invalid one_off remittance plan", ErrInvalidCommand)
	}
	ws := ctx.State
	extraBps := p.FeeBps
	if p.SendCcy != p.RecvCcy && extraBps > 25 {
		extraBps -= 25
	}
	fee, _ := kernel.MulDiv(p.GrossAmount, extraBps, 10_000)
	netSend := p.GrossAmount - fee
	if fee > 0 && ws.Ledger.FXSpreadRevID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, ws.Ledger.FXSpreadRevID, p.SendCcy, fee, "remittance:corridor_fee", false); err != nil {
			return err
		}
	}
	recvAmt := netSend
	if p.SendCcy != p.RecvCcy && netSend > 0 {
		conv, err := ws.Ledger.SwapFX(ws.Clock.Tick, p.ActorID, p.SendCcy, p.RecvCcy, netSend, p.DepthUSD)
		if err != nil {
			return err
		}
		recvAmt = conv
	}
	if recvAmt > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.RecipientID, p.RecvCcy, recvAmt, "remittance:transfer", false); err != nil {
			return err
		}
	}
	for _, kind := range []string{kernel.RelParent, kernel.RelSibling, kernel.RelSpouse, kernel.RelChild, kernel.RelGrandparent} {
		for _, edge := range ws.Graph.Outgoing(p.ActorID, kind) {
			if edge.To == p.RecipientID {
				edge.Strength = kernel.Clamp(edge.Strength+1.5, 0, 100)
				if edge.Meta == nil {
					edge.Meta = make(map[string]float64)
				}
				edge.Meta["last_remit_tick"] = float64(ws.Clock.Tick)
				edge.Meta["last_remit_ratio"] = 0.30
			}
		}
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.remittance_sent", map[string]kernel.ParamValue{
		"Person": kernel.EntityParam(p.RecipientID),
		"Amount": kernel.MoneyValParam(p.GrossAmount, p.SendCcy),
	}), nil)
	return nil
}

// --- 3. CmdSponsorRelativeVisa ---

type SponsorRelativeVisaPayload struct {
	RelativeID kernel.EntityID `json:"relative_id"`
}

type sponsorRelativeVisaPlan struct {
	ActorID         kernel.EntityID
	RelativeID      kernel.EntityID
	RelationKind    string
	TargetCountryID kernel.EntityID
	TargetISO3      string
	Currency        kernel.ResourceID
	TreasuryID      kernel.EntityID
	FilingFeeLocal  kernel.Amount
	QueueMonths     int
	EstOdds         float64
}

type sponsorRelativeVisaHandler struct{ eng *Engine }

func (e *Engine) actorOwnedBusinessMonthlyIncomeLocal(state *kernel.WorldState, actorID kernel.EntityID, targetCcy kernel.ResourceID) kernel.Amount {
	var total kernel.Amount
	for _, edge := range state.Graph.Outgoing(actorID, kernel.RelOwns) {
		bEnt := state.Entities.Get(edge.To)
		if bEnt == nil || !bEnt.Alive || bEnt.Kind != kernel.KindBusiness {
			continue
		}
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, e.Components, modern.CompFirm)
		if !okF || !fc.PlayerOwned || fc.FrozenByCountryID != 0 {
			continue
		}
		netBiz := fc.MonthlyRevenue - fc.MonthlyPayroll - fc.MonthlyPremisesCost
		if netBiz <= 0 && len(fc.TrailingEBITDA) > 0 {
			if last := fc.TrailingEBITDA[len(fc.TrailingEBITDA)-1]; last > 0 {
				netBiz = last
			}
		}
		if netBiz > 0 {
			total += modern.ConvertCurrencyFX(state, netBiz, fc.Currency, targetCcy)
		}
	}
	return total
}

func (h *sponsorRelativeVisaHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SponsorRelativeVisaPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	rEnt := state.Entities.Get(p.RelativeID)
	if rEnt == nil || !rEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: relative not found", ErrInvalidCommand)
	}
	relKind, okRel := isEligibleRemittanceRelative(state, actor.ID, p.RelativeID)
	if !okRel {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "reunification_not_family"}
	}
	rPC, okR, _ := kernel.GetComponent[modern.PersonComponent](rEnt, h.eng.Components, modern.CompPerson)
	if !okR {
		return ActionPlan{}, fmt.Errorf("%w: invalid relative", ErrInvalidCommand)
	}
	if rPC.ResidenceCountryID == pc.ResidenceCountryID {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Relative already resides in your country", PrereqTextRU: "Родственник уже проживает в вашей стране", Detail: "already_in_country"}
	}
	for _, rec := range pc.SponsoredRelatives {
		if rec.RelativeID == p.RelativeID && rec.Status == modern.SponsorshipStatusQueued {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "already_sponsored"}
		}
	}
	pol := modern.FamilyReunificationPolicyForISO(cc.ISO3, relKind, rPC.AgeYears < 18)
	if !pol.Eligible {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: pol.BlockReason}
	}
	citISO := resolveCountryISO3(state, h.eng.Components, pc.CitizenshipCountryID)
	isCit := modern.HasCitizenship(pc, citISO, cc.ISO3)
	hasBloc, _ := modern.SharesMobilityBloc(modern.EffectiveCitizenships(pc, citISO), cc.ISO3)
	av := modern.FindActiveVisa(pc.ActiveVisas, cc.ISO3, state.Clock.Tick)
	isPR := av != nil && av.Kind == modern.VisaPermanentRes
	isWork := av != nil && (av.Kind == modern.VisaSkilledWork || av.Kind == modern.VisaICT)
	isInvestor := av != nil && av.Kind == modern.VisaInvestor
	if pol.RequireCitizen && !isCit {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Requires citizenship in host country", PrereqTextRU: "Требуется гражданство страны пребывания", Detail: "reunification_requires_citizen"}
	}
	if !isCit && !isPR && !hasBloc && !isInvestor && (!pol.AllowSkilledWork || !isWork) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Requires citizenship or PR", PrereqTextRU: "Требуется гражданство или ВНЖ", Detail: "reunification_status_ineligible"}
	}
	nwUSD := modern.EstimateNetWorthUSD(state, h.eng.Components, actor.ID)
	if pol.MinNetWorthUSD > 0 && nwUSD < pol.MinNetWorthUSD {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "reunification_net_worth_low"}
	}
	if pol.RequireParentAge65Plus && rPC.AgeYears < 65 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "reunification_parent_age_65"}
	}
	// Sanctions Tier-3 embargo check.
	var maxSanc float64
	for _, rid := range state.Graph.FindBetween(pc.ResidenceCountryID, rPC.ResidenceCountryID, kernel.RelSanctions) {
		if e := state.Graph.Edges[rid]; e != nil && e.Strength > maxSanc {
			maxSanc = e.Strength
		}
	}
	if maxSanc >= 0.85 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "reunification_sanctions_embargo"}
	}
	// Income floor check (or 36x savings).
	activeCount := 0
	for _, s := range pc.SponsoredRelatives {
		if s.Status == modern.SponsorshipStatusQueued || (s.Status == modern.SponsorshipStatusArrived && state.Clock.Tick <= s.SponsorshipUntilTick) {
			activeCount++
		}
	}
	scaledW := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	floorBps := int64(math.Round((1.25 + 0.35*float64(activeCount)) * 10_000.0))
	incomeFloor, _ := kernel.MulDiv(scaledW, floorBps, 10_000)
	var salary kernel.Amount
	if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); okC && car.EmployerID != 0 {
		salary = modern.ConvertCurrencyFX(state, car.MonthlySalary, car.Currency, cc.Currency)
	}
	bizIncome := h.eng.actorOwnedBusinessMonthlyIncomeLocal(state, actor.ID, cc.Currency)
	effectiveIncome := salary + bizIncome
	cashBal := state.Ledger.Balance(actor.ID, cc.Currency)
	nwLocal := modern.ConvertCurrencyFX(state, nwUSD, kernel.ReserveCurrency, cc.Currency)
	if effectiveIncome < incomeFloor && cashBal < incomeFloor*36 && nwLocal < incomeFloor*48 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: incomeFloor, RequiredCcy: cc.Currency, Detail: "reunification_income_floor"}
	}
	cpi := cc.CPIIndex
	if cpi <= 0 {
		cpi = 1.0
	}
	feeUSD := kernel.Amount(math.Round(float64(pol.FilingFeeUSD) * cpi))
	feeLocal := modern.ConvertCurrencyFX(state, feeUSD, kernel.ReserveCurrency, cc.Currency)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: feeLocal, RequiredCcy: cc.Currency, Detail: "insufficient_funds"}
	}
	incomeRatio := float64(effectiveIncome) / math.Max(1.0, float64(scaledW))
	odds := modern.ComputeFamilyReunificationOdds(len(pc.CriminalRecord) > 0, pc.ComplianceRisk, maxSanc, incomeRatio)
	return ActionPlan{
		CommandType: CmdSponsorRelativeVisa,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(cashBal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(cashBal-feeLocal, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 0.88, FinalOdds: odds, Deterministic: false},
		InternalData: sponsorRelativeVisaPlan{
			ActorID:         actor.ID,
			RelativeID:      p.RelativeID,
			RelationKind:    relKind,
			TargetCountryID: pc.ResidenceCountryID,
			TargetISO3:      cc.ISO3,
			Currency:        cc.Currency,
			TreasuryID:      cc.TreasuryID,
			FilingFeeLocal:  feeLocal,
			QueueMonths:     pol.QueueMonths,
			EstOdds:         odds,
		},
	}, nil
}

func (h *sponsorRelativeVisaHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sponsorRelativeVisaPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sponsor_relative_visa plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.FilingFeeLocal > 0 && p.TreasuryID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.FilingFeeLocal, 10_000_000_000, "migration:family_reunification_fee"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.SponsoredRelatives = append(pc.SponsoredRelatives, modern.SponsorshipRecord{
		RelativeID:      p.RelativeID,
		TargetCountryID: p.TargetCountryID,
		TargetISO3:      p.TargetISO3,
		RelationKind:    p.RelationKind,
		FiledTick:       ws.Clock.Tick,
		ApproveTick:     ws.Clock.Tick + kernel.Tick(p.QueueMonths),
		Status:          modern.SponsorshipStatusQueued,
	})
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.reunification_filed", map[string]kernel.ParamValue{
		"Person":  kernel.EntityParam(p.RelativeID),
		"Country": kernel.EntityParam(p.TargetCountryID),
	}), nil)
	return nil
}

// --- 4. CmdSetChildHeritagePlan ---

type SetChildHeritagePlanPayload struct {
	ChildID kernel.EntityID `json:"child_id"`
	Plan    string          `json:"plan"` // none | home_only | weekend_school | bilingual_immersion
}

type setChildHeritagePlan struct {
	ActorID kernel.EntityID
	ChildID kernel.EntityID
	Plan    string
}

type setChildHeritagePlanHandler struct{ eng *Engine }

func (h *setChildHeritagePlanHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetChildHeritagePlanPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if len(state.Graph.FindBetween(actor.ID, p.ChildID, kernel.RelChild)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: child not found", ErrInvalidCommand)
	}
	cEnt := state.Entities.Get(p.ChildID)
	cPC, okC, _ := kernel.GetComponent[modern.PersonComponent](cEnt, h.eng.Components, modern.CompPerson)
	if !okC || !cEnt.Alive || cPC.AgeYears >= 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "child_not_minor"}
	}
	if len(cPC.HeritageLangIDs) == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "No heritage language to maintain", PrereqTextRU: "Нет языка наследия для поддержки", Detail: "no_heritage_lang"}
	}
	norm := modern.NormalizeHeritageLangPlan(p.Plan)
	return ActionPlan{
		CommandType: CmdSetChildHeritagePlan,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.heritage_plan", nil),
			Before: modern.NormalizeHeritageLangPlan(cPC.HeritageLangPlan),
			After:  norm,
			Delta:  norm,
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setChildHeritagePlan{ActorID: actor.ID, ChildID: p.ChildID, Plan: norm},
	}, nil
}

func (h *setChildHeritagePlanHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setChildHeritagePlan)
	if !ok {
		return fmt.Errorf("%w: invalid child_heritage_plan", ErrInvalidCommand)
	}
	ws := ctx.State
	cEnt := ws.Entities.Get(p.ChildID)
	cPC, okC, _ := kernel.GetComponent[modern.PersonComponent](cEnt, ctx.Components, modern.CompPerson)
	if !okC || !cEnt.Alive {
		return fmt.Errorf("%w: child not active", ErrInvalidCommand)
	}
	cPC.HeritageLangPlan = p.Plan
	return kernel.SetComponent(cEnt, ctx.Components, modern.CompPerson, cPC)
}
