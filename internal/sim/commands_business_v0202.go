package sim

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/systems/business"
)

// v0.20.2 Deep Entrepreneurship commands: Co-Founders, CapTable Funding Rounds, M&A LBOs & IPOs.
const (
	CmdRecruitCofounder  = "recruit_cofounder"
	CmdRaiseFundingRound = "raise_funding_round"
	CmdAcquireFirm       = "acquire_firm"
	CmdTakeCompanyPublic = "take_company_public"
)

func (e *Engine) registerBusinessV0202Commands() {
	e.RegisterCommand(CmdRecruitCofounder, &recruitCofounderHandler{eng: e})
	e.RegisterCommand(CmdRaiseFundingRound, &raiseFundingRoundHandler{eng: e})
	e.RegisterCommand(CmdAcquireFirm, &acquireFirmHandler{eng: e})
	e.RegisterCommand(CmdTakeCompanyPublic, &takeCompanyPublicHandler{eng: e})
}

func (e *Engine) resolveBusinessGeo(state *kernel.WorldState, cityID kernel.EntityID) (modern.CityComponent, modern.CountryComponent, kernel.Amount) {
	var city modern.CityComponent
	var cc modern.CountryComponent
	if cEnt := state.Entities.Get(cityID); cEnt != nil {
		if ci, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okC {
			city = ci
			if ctyEnt := state.Entities.Get(ci.CountryID); ctyEnt != nil {
				if cty, okCty, _ := kernel.GetComponent[modern.CountryComponent](ctyEnt, e.Components, modern.CompCountry); okCty {
					cc = cty
				}
			}
		}
	}
	scaledWage := modern.ScaleLocalReal2026(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	if scaledWage < 10_000 {
		scaledWage = 10_000
	}
	return city, cc, scaledWage
}

// --- Shared Clean Business Exit / Strategic Buyout Waterfall ---

func executeBusinessExitCore(
	ctx *kernel.TickContext,
	ws *kernel.WorldState,
	eng *Engine,
	actorID, bid kernel.EntityID,
	relID kernel.RelationID,
	fc modern.FirmComponent,
	grossProceeds kernel.Amount,
	chronicleKey string,
) error {
	bizCash := ws.Ledger.Balance(bid, fc.Currency)
	_, cc, _ := eng.resolveBusinessGeo(ws, fc.CityID)
	actor := ws.Entities.Get(actorID)
	var pc modern.PersonComponent
	if actor != nil {
		pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	}
	var bizCountryID kernel.EntityID
	if cEnt := ws.Entities.Get(fc.CityID); cEnt != nil {
		if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); hasC {
			bizCountryID = ci.CountryID
		}
	}

	founderProceed, payouts := modern.ComputeExitWaterfall(fc, actorID, grossProceeds, ws.Clock.Tick)
	var capTax, hostCapTax, usResidual kernel.Amount
	var treasuryID, usTreasuryID kernel.EntityID
	if founderProceed > fc.SeedCapital {
		gain := founderProceed - fc.SeedCapital
		hostCapTax, treasuryID, usResidual, usTreasuryID = modern.ComputeCapitalGainsTaxSplit(ws, ctx.Components, pc, bizCountryID, gain)
		capTax = hostCapTax + usResidual
		if capTax > founderProceed {
			capTax = founderProceed
			hostCapTax = min(hostCapTax, capTax)
			usResidual = capTax - hostCapTax
		}
	}

	sweepPool := eng.CapPoolID
	if sweepPool == 0 {
		sweepPool = cc.HouseholdPoolID
	}
	if bizCash > 0 && sweepPool != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, bid, sweepPool, fc.Currency, bizCash, "business:exit_sweep", false); err != nil {
			return err
		}
	}
	if founderProceed > 0 && sweepPool != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, sweepPool, actorID, fc.Currency, founderProceed, "business:exit_equity", true); err != nil {
			return err
		}
	}
	for _, po := range payouts {
		if po.Role != modern.EquityRoleCofounder || po.HolderID == 0 || po.HolderID == actorID || po.Amount <= 0 || sweepPool == 0 {
			continue
		}
		if hEnt := ws.Entities.Get(po.HolderID); hEnt != nil && hEnt.Alive {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, sweepPool, po.HolderID, fc.Currency, po.Amount, "business:exit_cofounder", true); err != nil {
				return err
			}
		}
	}
	if hostCapTax > 0 && treasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, actorID, treasuryID, fc.Currency, hostCapTax, "tax:business_exit_cgt", false); err != nil {
			return err
		}
	}
	if usResidual > 0 && usTreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, actorID, usTreasuryID, fc.Currency, usResidual, "tax:us_cbt_cap_gains", false); err != nil {
			return err
		}
	}
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == bid {
			c.Active = false
		}
	}
	ws.Contracts.RebuildIndexes()
	if fc.PremisesPropertyID != 0 {
		if propEnt := ws.Entities.Get(fc.PremisesPropertyID); propEnt != nil && propEnt.Alive {
			if prop, hasP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty); hasP && prop.OccupiedByBusinessID == bid {
				prop.OccupiedByBusinessID = 0
				if prop.VacantMonths < 2 {
					prop.VacantMonths = 2
				}
				_ = kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, prop)
			}
		}
	}
	if relID != 0 {
		ws.Graph.Remove(relID)
	} else {
		for _, rid := range slices.Clone(ws.Graph.FindBetween(actorID, bid, kernel.RelOwns)) {
			ws.Graph.Remove(rid)
		}
	}
	if ent := ws.Entities.Get(bid); ent != nil {
		ent.Alive = false
	}
	if actor != nil && actor.Alive {
		if syn, hasSyn, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, ctx.Components, modern.CompSyndicate); hasSyn && len(syn.Rackets) > 0 {
			synChanged := false
			for i := range syn.Rackets {
				if syn.Rackets[i].FrontFirmID == bid && syn.Rackets[i].Active {
					syn.Rackets[i].Active = false
					synChanged = true
				}
			}
			if synChanged {
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompSyndicate, syn)
			}
		}
		if fc.TaintedProceedsUSD > 0 || fc.IsSyndicateFront {
			if pcNow, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); hasPC {
				pcNow.ComplianceRisk = clampFloat(pcNow.ComplianceRisk+15, 0, 100)
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pcNow)
			}
		}
		// P0-4: Exiting the last owned business restores job-market eligibility for working-age non-retired founders.
		if pcNow, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); hasPC &&
			pcNow.NotSeekingJob && !pcNow.Retired && pcNow.AgeYears >= 18 && pcNow.AgeYears < 65 {
			hasOtherBiz := false
			for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
				if edge.To == bid {
					continue
				}
				if bEnt := ws.Entities.Get(edge.To); bEnt != nil && bEnt.Alive && bEnt.Kind == kernel.KindBusiness {
					hasOtherBiz = true
					break
				}
			}
			if !hasOtherBiz {
				pcNow.NotSeekingJob = false
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pcNow)
			}
		}
	}
	if fc.SeedCapital > 0 && founderProceed >= (fc.SeedCapital*3)/2 {
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventReliefShock,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: bid,
			Payload: modern.ReliefShockPayload{
				PersonID: actorID,
				Key:      "biz_successful_exit",
				Shock:    modern.ReliefShockBizSuccessfulExit(founderProceed >= fc.SeedCapital*5),
			},
		})
	}
	if chronicleKey == "" {
		chronicleKey = "modern.chron.business_exit"
	}
	if chronicleKey == "modern.chron.strategic_buyout_accepted" {
		ctx.RecordChronicle("business", kernel.NewTextRef(chronicleKey, map[string]kernel.ParamValue{
			"Business": kernel.EntityParam(bid),
			"Amount":   kernel.MoneyValParam(grossProceeds, fc.Currency),
		}), nil)
	} else {
		ctx.RecordChronicle("business", kernel.NewTextRef(chronicleKey, map[string]kernel.ParamValue{
			"Business": kernel.EntityParam(bid),
		}), nil)
	}
	return nil
}

// --- 1. CmdRecruitCofounder ---

type RecruitCofounderPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
	PersonID   kernel.EntityID `json:"person_id"`
	EquityBps  int64           `json:"equity_bps,omitempty"` // default 2500 (25%)
}

type recruitCofounderPlan struct {
	ActorID    kernel.EntityID
	BusinessID kernel.EntityID
	PersonID   kernel.EntityID
	Currency   kernel.ResourceID
	EquityBps  int64
	BuyIn      kernel.Amount
}

type recruitCofounderHandler struct{ eng *Engine }

func eligibleCofounderRelation(ws *kernel.WorldState, actorID, personID kernel.EntityID) (*kernel.Relation, bool) {
	if ws == nil || actorID == 0 || personID == 0 || personID == actorID {
		return nil, false
	}
	for _, kind := range []string{kernel.RelColleague, kernel.RelFriend, kernel.RelMentor, kernel.RelSpouse} {
		for _, rid := range ws.Graph.FindBetween(actorID, personID, kind) {
			if r := ws.Graph.Get(rid); r != nil && r.Strength >= 45 {
				return r, true
			}
		}
	}
	return nil, false
}

func (h *recruitCofounderHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RecruitCofounderPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot manage business while incarcerated"}
	}
	_, fc, err := h.eng.ownedBusinessForActor(state, actor.ID, p.BusinessID)
	if err != nil {
		return ActionPlan{}, err
	}
	if fc.PublicMarketID != 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Private Venture", PrereqTextRU: "Частная компания", Detail: "ipo_already_public"}
	}
	if len(modern.ActiveCofounderIDs(state, fc)) >= modern.MaxActiveCofounders {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Max 2 Co-Founders", PrereqTextRU: "Максимум 2 сооснователя", Detail: "max_cofounders"}
	}
	if p.PersonID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Eligible Contact (Rel >= 45)", PrereqTextRU: "Контакт с доверием >= 45", Detail: "no_eligible_cofounder"}
	}
	pEnt := state.Entities.Get(p.PersonID)
	if pEnt == nil || !pEnt.Alive || pEnt.Kind != kernel.KindPerson {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Eligible Contact", PrereqTextRU: "Подходящий контакт", Detail: "no_eligible_cofounder"}
	}
	if opc, okO, _ := kernel.GetComponent[modern.PersonComponent](pEnt, h.eng.Components, modern.CompPerson); okO && opc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Adult 18+", PrereqTextRU: "Взрослый 18+", Detail: "no_eligible_cofounder"}
	}
	if _, okRel := eligibleCofounderRelation(state, actor.ID, p.PersonID); !okRel {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Contact Trust >= 45", PrereqTextRU: "Доверие контакта >= 45", Detail: "no_eligible_cofounder"}
	}
	for _, holder := range fc.CapTable {
		if holder.Active && holder.HolderID == p.PersonID {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "already_cofounder"}
		}
	}
	eqBps := p.EquityBps
	if eqBps == 0 {
		eqBps = 2500
	}
	if eqBps < 1000 || eqBps > 4500 {
		return ActionPlan{}, fmt.Errorf("%w: co-founder equity_bps must be in [1000, 4500]", ErrInvalidCommand)
	}
	founderBps := modern.FounderEquityBps(fc, actor.ID)
	afterFounderBps := (founderBps * (10_000 - eqBps)) / 10_000
	if afterFounderBps < modern.MinFounderPostGrantBps {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Founder Equity >= 30%", PrereqTextRU: "Доля основателя >= 30%", Detail: "funding_founder_floor"}
	}

	_, _, scaledWage := h.eng.resolveBusinessGeo(state, fc.CityID)
	baseBuyIn := max(fc.SeedCapital, scaledWage*2)
	buyIn, _ := kernel.MulDiv(baseBuyIn, eqBps, 10_000)
	maxBuyIn := max(fc.SeedCapital/2, scaledWage*2)
	if buyIn > maxBuyIn {
		buyIn = maxBuyIn
	}
	if buyIn < 100 {
		buyIn = 100
	}

	bizCash := state.Ledger.Balance(p.BusinessID, fc.Currency)
	return ActionPlan{
		CommandType: CmdRecruitCofounder,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.preview.founder_equity", nil),
				Before: fmt.Sprintf("%.1f%%", float64(founderBps)/100.0),
				After:  fmt.Sprintf("%.1f%%", float64(afterFounderBps)/100.0),
				Delta:  fmt.Sprintf("-%.1f%%", float64(founderBps-afterFounderBps)/100.0),
			},
			{
				Label:  kernel.NewTextRef("modern.preview.venture_cash", nil),
				Before: h.eng.FormatDisplayMoney(bizCash, fc.Currency),
				After:  h.eng.FormatDisplayMoney(bizCash+buyIn, fc.Currency),
				Delta:  "+" + h.eng.FormatDisplayMoney(buyIn, fc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: recruitCofounderPlan{
			ActorID:    actor.ID,
			BusinessID: p.BusinessID,
			PersonID:   p.PersonID,
			Currency:   fc.Currency,
			EquityBps:  eqBps,
			BuyIn:      buyIn,
		},
	}, nil
}

func (h *recruitCofounderHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(recruitCofounderPlan)
	if !ok {
		return fmt.Errorf("%w: invalid recruit_cofounder plan", ErrInvalidCommand)
	}
	ws := ctx.State
	bizEnt := ws.Entities.Get(p.BusinessID)
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF || !bizEnt.Alive {
		return fmt.Errorf("%w: business not active", ErrInvalidCommand)
	}
	_, cc, _ := h.eng.resolveBusinessGeo(ws, fc.CityID)
	poolID := h.eng.CapPoolID
	if poolID == 0 {
		poolID = cc.HouseholdPoolID
	}
	if p.BuyIn > 0 && poolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, poolID, p.BusinessID, p.Currency, p.BuyIn, "business:cofounder_buyin", true); err != nil {
			return err
		}
	}
	modern.ApplyDilution(&fc, p.ActorID, modern.EquityHolder{
		HolderID:          p.PersonID,
		Role:              modern.EquityRoleCofounder,
		EquityBps:         p.EquityBps,
		InvestedPrincipal: p.BuyIn,
		VestStartTick:     ws.Clock.Tick,
		VestCliffMonths:   modern.CofounderVestCliffMonths,
		VestTotalMonths:   modern.CofounderVestTotalMonths,
		JoinedAt:          ws.Clock.Tick,
		Active:            true,
	})
	fc.Productivity = clampFloat(fc.Productivity+0.08, 0.5, 2.5)
	if err := kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc); err != nil {
		return err
	}
	if rel, okR := eligibleCofounderRelation(ws, p.ActorID, p.PersonID); okR {
		modern.SetRelationTag(rel, "cofounder")
		rel.Strength = clampFloat(rel.Strength+5, 0, 100)
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.cofounder_recruited", map[string]kernel.ParamValue{
		"Business":  kernel.EntityParam(p.BusinessID),
		"Cofounder": kernel.EntityParam(p.PersonID),
	}), nil)
	return nil
}

// --- 2. CmdRaiseFundingRound ---

type RaiseFundingRoundPayload struct {
	BusinessID   kernel.EntityID `json:"business_id"`
	SecondaryPct int             `json:"secondary_pct,omitempty"` // 0..15 of round proceeds for founder liquidity at Series A/B
}

type raiseFundingRoundPlan struct {
	ActorID            kernel.EntityID
	BusinessID         kernel.EntityID
	Spec               modern.FundingRoundSpec
	Currency           kernel.ResourceID
	PrimaryCash        kernel.Amount
	SecondaryCash      kernel.Amount
	CapGainsTax        kernel.Amount
	HostCapGainsTax    kernel.Amount
	USCapGainsResidual kernel.Amount
	TreasuryID         kernel.EntityID
	USTreasuryID       kernel.EntityID
}

type raiseFundingRoundHandler struct{ eng *Engine }

func (h *raiseFundingRoundHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RaiseFundingRoundPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot manage business while incarcerated"}
	}
	_, fc, err := h.eng.ownedBusinessForActor(state, actor.ID, p.BusinessID)
	if err != nil {
		return ActionPlan{}, err
	}
	bizCash := state.Ledger.Balance(p.BusinessID, fc.Currency)
	totalEV := business.ComputeEquityValue(fc, bizCash)
	_, _, scaledWage := h.eng.resolveBusinessGeo(state, fc.CityID)

	spec, blockCode := modern.NextFundingRoundSpec(fc, totalEV, scaledWage, state.Clock.Tick)
	if blockCode != "" {
		switch blockCode {
		case "funding_max_stage":
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Private Venture (< Series B)", PrereqTextRU: "До выхода на IPO", Detail: blockCode}
		case "funding_cooldown":
			left := int((fc.LastRoundTick + modern.FundingRoundCooldownTicks) - state.Clock.Tick)
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusCooldown, CooldownMonths: max(left, 1),
				PrereqTextEN: fmt.Sprintf("12m round cooldown (%dm)", max(left, 1)),
				PrereqTextRU: fmt.Sprintf("Перерыв раундов (%d мес.)", max(left, 1)),
				Detail:       blockCode,
			}
		case "funding_founder_floor":
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Founder Equity >= 20%", PrereqTextRU: "Доля основателя >= 20%", Detail: blockCode}
		default:
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "3m+ Revenue / Traction", PrereqTextRU: "3+ мес. выручки / роста", Detail: blockCode}
		}
	}

	secPct := clampIntRange(p.SecondaryPct, 0, spec.MaxSecondaryPct)
	secondaryCash := kernel.Amount(0)
	if secPct > 0 {
		if s, sErr := kernel.MulDiv(spec.RaiseAmount, int64(secPct), 100); sErr == nil && s > 0 {
			secondaryCash = s
		}
	}
	primaryCash := spec.RaiseAmount - secondaryCash

	var capTax, hostCapTax, usResidual kernel.Amount
	var treasuryID, usTreasuryID kernel.EntityID
	var bizCountryID kernel.EntityID
	if cEnt := state.Entities.Get(fc.CityID); cEnt != nil {
		if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, h.eng.Components, modern.CompCity); hasC {
			bizCountryID = ci.CountryID
		}
	}
	if secondaryCash > 0 {
		basisSlice, _ := kernel.MulDiv(fc.SeedCapital, spec.DilutionBps, 10_000)
		if secondaryCash > basisSlice {
			gain := secondaryCash - basisSlice
			hostCapTax, treasuryID, usResidual, usTreasuryID = modern.ComputeCapitalGainsTaxSplit(state, h.eng.Components, pc, bizCountryID, gain)
			capTax = hostCapTax + usResidual
			if capTax > secondaryCash {
				capTax = secondaryCash
				hostCapTax = min(hostCapTax, capTax)
				usResidual = capTax - hostCapTax
			}
		}
	}

	var deltas []PlanDelta
	if secondaryCash > capTax {
		balBefore := state.Ledger.Balance(actor.ID, fc.Currency)
		net := secondaryCash - capTax
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(fc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, fc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore+net, fc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(net, fc.Currency),
		})
	} else {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.preview.venture_cash", nil),
			Before: h.eng.FormatDisplayMoney(bizCash, fc.Currency),
			After:  h.eng.FormatDisplayMoney(bizCash+primaryCash, fc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(primaryCash, fc.Currency),
		})
	}

	return ActionPlan{
		CommandType:      CmdRaiseFundingRound,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: raiseFundingRoundPlan{
			ActorID:            actor.ID,
			BusinessID:         p.BusinessID,
			Spec:               spec,
			Currency:           fc.Currency,
			PrimaryCash:        primaryCash,
			SecondaryCash:      secondaryCash,
			CapGainsTax:        capTax,
			HostCapGainsTax:    hostCapTax,
			USCapGainsResidual: usResidual,
			TreasuryID:         treasuryID,
			USTreasuryID:       usTreasuryID,
		},
	}, nil
}

func (h *raiseFundingRoundHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(raiseFundingRoundPlan)
	if !ok {
		return fmt.Errorf("%w: invalid raise_funding_round plan", ErrInvalidCommand)
	}
	ws := ctx.State
	bizEnt := ws.Entities.Get(p.BusinessID)
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF || !bizEnt.Alive {
		return fmt.Errorf("%w: business not active", ErrInvalidCommand)
	}
	_, cc, _ := h.eng.resolveBusinessGeo(ws, fc.CityID)
	poolID := h.eng.CapPoolID
	if poolID == 0 {
		poolID = cc.HouseholdPoolID
	}
	if p.PrimaryCash > 0 && poolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, poolID, p.BusinessID, p.Currency, p.PrimaryCash, "business:funding_round", true); err != nil {
			return err
		}
	}
	if p.SecondaryCash > 0 && poolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, poolID, p.ActorID, p.Currency, p.SecondaryCash, "business:secondary_sale", true); err != nil {
			return err
		}
		if p.HostCapGainsTax > 0 && p.TreasuryID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.HostCapGainsTax, "tax:business_exit_cgt", false)
		}
		if p.USCapGainsResidual > 0 && p.USTreasuryID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.USTreasuryID, p.Currency, p.USCapGainsResidual, "tax:us_cbt_cap_gains", false)
		}
	}

	role := modern.EquityRoleVC
	if p.Spec.Stage == modern.FundingStageSeed {
		role = modern.EquityRoleAngel
	}
	modern.ApplyDilution(&fc, p.ActorID, modern.EquityHolder{
		HolderID:          poolID,
		Role:              role,
		RoundStage:        p.Spec.Stage,
		EquityBps:         p.Spec.DilutionBps,
		InvestedPrincipal: p.Spec.RaiseAmount,
		LiqPrefMultBps:    10_000,
		JoinedAt:          ws.Clock.Tick,
		LockupUntil:       ws.Clock.Tick + kernel.Tick(p.Spec.LockupMonths),
		BoardSeat:         p.Spec.BoardSeat,
		Active:            true,
	})
	fc.FundingStage = p.Spec.Stage
	fc.LastValuation = p.Spec.PreMoney + p.Spec.RaiseAmount
	fc.LastRoundTick = ws.Clock.Tick
	fc.BoardPressure = clampFloat(fc.BoardPressure-15, 0, 100)
	fc.Productivity = clampFloat(fc.Productivity+0.05, 0.5, 2.5)
	if err := kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc); err != nil {
		return err
	}

	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.funding_round_closed", map[string]kernel.ParamValue{
		"Business":  kernel.EntityParam(p.BusinessID),
		"Round":     kernel.RefParam(kernel.NewTextRef("modern.funding_stage."+p.Spec.Stage, nil)),
		"Valuation": kernel.MoneyValParam(fc.LastValuation, p.Currency),
	}), nil)
	return nil
}

// --- 3. CmdAcquireFirm (M&A / Leveraged Buyout of AI KindFirm) ---

type AcquireFirmPayload struct {
	BuyerBusinessID       kernel.EntityID `json:"buyer_business_id"`
	TargetFirmID          kernel.EntityID `json:"target_firm_id"`
	LeveragePct           int             `json:"leverage_pct,omitempty"` // 0..60
	FundingMix            string          `json:"funding_mix,omitempty"`  // cash | debt | stock_swap
	StockConsiderationBps int64           `json:"stock_consideration_bps,omitempty"`
}

type acquireFirmPlan struct {
	ActorID               kernel.EntityID
	BuyerBusinessID       kernel.EntityID
	TargetFirmID          kernel.EntityID
	Currency              kernel.ResourceID
	ResCcy                kernel.ResourceID
	Quote                 modern.AcquisitionQuote
	TargetCash            kernel.Amount
	DepthUSD              kernel.Amount
	MonthlyInterest       kernel.Amount
	StockConsiderationBps int64
	StockMintedMillis     int64
}

type acquireFirmHandler struct{ eng *Engine }

func (h *acquireFirmHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AcquireFirmPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot manage business while incarcerated"}
	}
	_, buyerFC, err := h.eng.ownedBusinessForActor(state, actor.ID, p.BuyerBusinessID)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.EffectiveExecutiveRole(buyerFC) == modern.ExecRoleOusted {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "board_ousted"}
	}
	if buyerFC.Archetype == modern.BizArchetypePrivatePractice {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Commercial Company", PrereqTextRU: "Коммерческая компания", Detail: "ma_practice_blocked"}
	}
	if p.TargetFirmID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Eligible Rival Firm", PrereqTextRU: "Подходящая фирма", Detail: "no_eligible_target_firm"}
	}
	tgtEnt := state.Entities.Get(p.TargetFirmID)
	if tgtEnt == nil || !tgtEnt.Alive || tgtEnt.Kind != kernel.KindFirm {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Active Rival Firm", PrereqTextRU: "Действующая фирма", Detail: "no_eligible_target_firm"}
	}
	tgtFC, okT, _ := kernel.GetComponent[modern.FirmComponent](tgtEnt, h.eng.Components, modern.CompFirm)
	if !okT || tgtFC.PlayerOwned {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Active Rival Firm", PrereqTextRU: "Действующая фирма", Detail: "no_eligible_target_firm"}
	}
	if tgtFC.SectorID != buyerFC.SectorID && tgtFC.CityID != buyerFC.CityID {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Same City or Sector", PrereqTextRU: "Тот же город или сектор", Detail: "ma_incompatible_target"}
	}
	if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); hasCar && car.EmployerID == p.TargetFirmID {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Not Current Employer", PrereqTextRU: "Не текущий работодатель", Detail: "cannot_acquire_own_employer"}
	}
	for _, v := range pc.ActiveVisas {
		if v.SponsorFirmID == p.TargetFirmID && v.ExpiresAtTick > state.Clock.Tick {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Not Visa Sponsor", PrereqTextRU: "Не визовый спонсор", Detail: "cannot_acquire_own_employer"}
		}
	}
	if state.Clock.Tick-tgtEnt.CreatedAt < 3 && len(tgtFC.TrailingEBITDA) < 3 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Operating History (3m+)", PrereqTextRU: "История работы (3+ мес.)", Detail: "ma_target_too_young"}
	}

	tgtCash := state.Ledger.Balance(p.TargetFirmID, tgtFC.Currency)
	_, _, tgtScaledWage := h.eng.resolveBusinessGeo(state, tgtFC.CityID)
	quote := modern.ComputeAcquisitionQuote(tgtFC, tgtCash, tgtScaledWage, p.LeveragePct)

	buyerCash := state.Ledger.Balance(p.BuyerBusinessID, buyerFC.Currency)
	buyerEV := business.ComputeEquityValue(buyerFC, buyerCash)
	tgtValInBuyerCcy := modern.ConvertCurrencyFX(state, quote.TargetValuation, tgtFC.Currency, buyerFC.Currency)
	debtInBuyerCcy := modern.ConvertCurrencyFX(state, quote.DebtAmount, tgtFC.Currency, buyerFC.Currency)
	covenantCap := max(3*(buyerEV+tgtValInBuyerCcy), (debtInBuyerCcy*130)/100)
	if quote.DebtAmount > 0 && buyerFC.DebtPrincipal+debtInBuyerCcy > covenantCap {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "LBO Debt Covenant", PrereqTextRU: "Долговой ковенант", Detail: "lbo_covenant_exceeded"}
	}

	if quote.CashRequired > 0 && !canAffordWithAutoFX(state, actor.ID, tgtFC.Currency, resCC.Currency, quote.CashRequired) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: quote.CashRequired,
			RequiredCcy:   tgtFC.Currency,
			Detail:        "need cash for M&A acquisition equity check",
		}
	}

	rate := 0.08
	if cEnt := state.Entities.Get(tgtFC.CityID); cEnt != nil {
		if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, h.eng.Components, modern.CompCity); okCi {
			if ctyEnt := state.Entities.Get(ci.CountryID); ctyEnt != nil {
				rate = clampFloat(ctyEnt.BaseStats["modern:stat:policy_rate"]+0.035, 0.04, 0.45)
			}
		}
	}
	var monthlyInterest kernel.Amount
	if debtInBuyerCcy > 0 {
		monthlyBps := int64(math.Round((rate / 12.0) * 100_000))
		monthlyInterest, _ = kernel.MulDiv(debtInBuyerCcy, monthlyBps, 100_000)
		if monthlyInterest < 100 {
			monthlyInterest = 100
		}
	}

	var deltas []PlanDelta
	if balTgt := state.Ledger.Balance(actor.ID, tgtFC.Currency); balTgt >= quote.CashRequired {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(tgtFC.Currency))}),
			Before: h.eng.FormatDisplayMoney(balTgt, tgtFC.Currency),
			After:  h.eng.FormatDisplayMoney(balTgt-quote.CashRequired, tgtFC.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(quote.CashRequired, tgtFC.Currency),
		})
	} else {
		costRes := modern.ConvertCurrencyFX(state, quote.CashRequired, tgtFC.Currency, resCC.Currency)
		balRes := state.Ledger.Balance(actor.ID, resCC.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(resCC.Currency))}),
			Before: h.eng.FormatDisplayMoney(balRes, resCC.Currency),
			After:  h.eng.FormatDisplayMoney(balRes-costRes, resCC.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(costRes, resCC.Currency),
		})
	}

	return ActionPlan{
		CommandType:      CmdAcquireFirm,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: acquireFirmPlan{
			ActorID:         actor.ID,
			BuyerBusinessID: p.BuyerBusinessID,
			TargetFirmID:    p.TargetFirmID,
			Currency:        tgtFC.Currency,
			ResCcy:          resCC.Currency,
			Quote:           quote,
			TargetCash:      tgtCash,
			DepthUSD:        city.MonthlyDepthUSD,
			MonthlyInterest: monthlyInterest,
		},
	}, nil
}

func (h *acquireFirmHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(acquireFirmPlan)
	if !ok {
		return fmt.Errorf("%w: invalid acquire_firm plan", ErrInvalidCommand)
	}
	ws := ctx.State
	buyerEnt := ws.Entities.Get(p.BuyerBusinessID)
	tgtEnt := ws.Entities.Get(p.TargetFirmID)
	if buyerEnt == nil || !buyerEnt.Alive || tgtEnt == nil || !tgtEnt.Alive {
		return fmt.Errorf("%w: buyer or target firm inactive", ErrInvalidCommand)
	}
	buyerFC, okB, _ := kernel.GetComponent[modern.FirmComponent](buyerEnt, ctx.Components, modern.CompFirm)
	if !okB {
		return fmt.Errorf("%w: missing buyer firm component", ErrInvalidCommand)
	}
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	poolID := h.eng.CapPoolID
	if poolID == 0 {
		_, cc, _ := h.eng.resolveBusinessGeo(ws, buyerFC.CityID)
		poolID = cc.HouseholdPoolID
	}
	if p.Quote.CashRequired > 0 && poolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, poolID, p.Currency, p.ResCcy, p.Quote.CashRequired, depth, "business:ma_acquire"); err != nil {
			return err
		}
	}
	if tgtCash := ws.Ledger.Balance(p.TargetFirmID, p.Currency); tgtCash > 0 && poolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.TargetFirmID, poolID, p.Currency, tgtCash, "business:ma_target_sweep", false); err != nil {
			return err
		}
	}

	archSpec, _ := modern.LookupBusinessArchetype(modern.NormalizeBusinessArchetype(buyerFC.Archetype))
	maxHC := max(archSpec.MaxHeadcount, 250)
	buyerFC.Headcount = min(buyerFC.Headcount+p.Quote.HeadcountGain, maxHC)
	buyerFC.MarketShare = clampFloat(buyerFC.MarketShare+p.Quote.ShareGain, 0.01, 0.85)
	buyerFC.Productivity = clampFloat(buyerFC.Productivity+0.06, 0.5, 2.5)
	buyerFC.IntegrationDragUntilTick = ws.Clock.Tick + 12
	costInBuyer := modern.ConvertCurrencyFX(ws, p.Quote.CashRequired, p.Currency, buyerFC.Currency)
	buyerFC.SeedCapital += costInBuyer

	if p.Quote.DebtAmount > 0 && poolID != 0 {
		debtInBuyer := modern.ConvertCurrencyFX(ws, p.Quote.DebtAmount, p.Currency, buyerFC.Currency)
		cid := ws.Contracts.Add(kernel.Contract{
			Kind:      "corp_interest",
			Direction: kernel.DirectionOutflow,
			Priority:  kernel.PrioritySecuredDebt,
			Payer:     p.BuyerBusinessID,
			Payee:     poolID,
			Resource:  buyerFC.Currency,
			Amount:    p.MonthlyInterest,
			OnDefault: kernel.DefaultAccrueArrears,
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: ws.Clock.Tick + 60,
			Active:    true,
		})
		rate := 0.085
		if debtInBuyer > 0 && p.MonthlyInterest > 0 {
			rate = (float64(p.MonthlyInterest) * 12.0) / float64(debtInBuyer)
		}
		buyerFC.DebtTranches = append(buyerFC.DebtTranches, modern.CorpDebtTranche{
			ID:                fmt.Sprintf("lbo_%d_%d", ws.Clock.Tick, len(buyerFC.DebtTranches)+1),
			Kind:              modern.CorpDebtLBOFacility,
			Principal:         debtInBuyer,
			OriginalPrincipal: debtInBuyer,
			AnnualRate:        rate,
			ContractID:        cid.ID,
			LenderID:          poolID,
			IssuedTick:        ws.Clock.Tick,
			MaturityTick:      ws.Clock.Tick + 60,
		})
		modern.SyncFirmDebtPrincipal(&buyerFC)
	}
	if err := kernel.SetComponent(buyerEnt, ctx.Components, modern.CompFirm, buyerFC); err != nil {
		return err
	}

	// Re-home all living NPC employees, RSU vestings, and visa sponsorships from TargetFirmID to BuyerBusinessID cleanly (no bankruptcy shock!).
	for _, edge := range slices.Clone(ws.Graph.Incoming(p.TargetFirmID, kernel.RelEmployedBy)) {
		ws.Graph.Remove(edge.ID)
		empEnt := ws.Entities.Get(edge.From)
		if empEnt == nil || !empEnt.Alive {
			continue
		}
		ws.Graph.Add(kernel.Relation{
			From:      edge.From,
			To:        p.BuyerBusinessID,
			Kind:      kernel.RelEmployedBy,
			Meta:      maps.Clone(edge.Meta),
			Tags:      slices.Clone(edge.Tags),
			CreatedAt: ws.Clock.Tick,
		})
		if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](empEnt, ctx.Components, modern.CompCareer); hasCar && car.EmployerID == p.TargetFirmID {
			car.EmployerID = p.BuyerBusinessID
			_ = kernel.SetComponent(empEnt, ctx.Components, modern.CompCareer, car)
		}
		if epc, hasEPC, _ := kernel.GetComponent[modern.PersonComponent](empEnt, ctx.Components, modern.CompPerson); hasEPC && len(epc.ActiveVisas) > 0 {
			changed := false
			for i := range epc.ActiveVisas {
				if epc.ActiveVisas[i].SponsorFirmID == p.TargetFirmID {
					epc.ActiveVisas[i].SponsorFirmID = p.BuyerBusinessID
					changed = true
				}
			}
			if changed {
				_ = kernel.SetComponent(empEnt, ctx.Components, modern.CompPerson, epc)
			}
		}
	}
	for i := range ws.Contracts.Vesting {
		if ws.Contracts.Vesting[i].Grantor == p.TargetFirmID {
			ws.Contracts.Vesting[i].Grantor = p.BuyerBusinessID
		}
	}
	ws.Contracts.RebuildIndexes()
	tgtEnt.Alive = false

	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.firm_acquired", map[string]kernel.ParamValue{
		"Business": kernel.EntityParam(p.BuyerBusinessID),
		"Target":   kernel.EntityParam(p.TargetFirmID),
		"Amount":   kernel.MoneyValParam(p.Quote.TotalPrice, p.Currency),
	}), nil)
	return nil
}

// --- 4. CmdTakeCompanyPublic (IPO onto KindMarket) ---

type TakeCompanyPublicPayload struct {
	BusinessID       kernel.EntityID `json:"business_id"`
	SecondarySellPct int             `json:"secondary_sell_pct,omitempty"` // 0..25
}

type takeCompanyPublicPlan struct {
	ActorID            kernel.EntityID
	BusinessID         kernel.EntityID
	RelID              kernel.RelationID
	CityID             kernel.EntityID
	CountryID          kernel.EntityID
	SectorID           string
	SectorKey          string
	Currency           kernel.ResourceID
	Ticker             string
	EVUSD              kernel.Amount
	IPOGross           kernel.Amount
	BusinessCash       kernel.Amount
	FounderCashSlice   kernel.Amount
	RetainedValue      kernel.Amount
	SharePrice         kernel.Amount
	FounderShares      int64
	TotalSharesMillis  int64
	PrimaryProceeds    kernel.Amount
	RetainedCostBasis  kernel.Amount
	CapGainsTax        kernel.Amount
	HostCapGainsTax    kernel.Amount
	USCapGainsResidual kernel.Amount
	TreasuryID         kernel.EntityID
	USTreasuryID       kernel.EntityID
	Payouts            []modern.ExitPayout
}

type takeCompanyPublicHandler struct{ eng *Engine }

func (h *takeCompanyPublicHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p TakeCompanyPublicPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot manage business while incarcerated"}
	}
	rels := state.Graph.FindBetween(actor.ID, p.BusinessID, kernel.RelOwns)
	if len(rels) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: business %d not owned", ErrInvalidCommand, p.BusinessID)
	}
	_, fc, err := h.eng.ownedBusinessForActor(state, actor.ID, p.BusinessID)
	if err != nil {
		return ActionPlan{}, err
	}
	if locked, left := modern.HasActiveLockup(fc, state.Clock.Tick); locked {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCooldown, CooldownMonths: left,
			PrereqTextEN: fmt.Sprintf("18m lockup (%dm left)", left),
			PrereqTextRU: fmt.Sprintf("Локап (%d мес.)", left),
			Detail:       "investor_lockup",
		}
	}
	if fc.LastTakePrivateTick > 0 && state.Clock.Tick < fc.LastTakePrivateTick+36 {
		left := int(fc.LastTakePrivateTick + 36 - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: left,
			Detail:         "re_ipo_cooldown",
		}
	}
	bizCash := state.Ledger.Balance(p.BusinessID, fc.Currency)
	evLocal := business.ComputeEquityValue(fc, bizCash)
	evUSD := modern.ConvertCurrencyFX(state, evLocal, fc.Currency, kernel.ReserveCurrency)
	okIPO, reason := modern.CheckIPOEligibility(fc, evUSD)
	if !okIPO {
		if reason == "ipo_already_public" {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: reason}
		}
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "EV >= $50M & 24m+ Profit",
			PrereqTextRU: "Оценка >= $50M и 24+ мес. прибыли",
			Detail:       "ipo_prereqs_unmet",
		}
	}

	ipoBase := max(evLocal, fc.LastValuation)
	ipoGross, err := kernel.MulDiv(ipoBase, 11_500, 10_000) // +15% IPO liquidity re-rating
	if err != nil || ipoGross <= 0 {
		ipoGross = ipoBase
	}
	fee, _ := kernel.MulDiv(ipoGross, modern.IPOUnderwritingFeeBps, 10_000)
	ipoNet := max(ipoGross-fee, 1)

	founderShare, payouts := modern.ComputeExitWaterfall(fc, actor.ID, ipoNet, state.Clock.Tick)
	if founderShare <= 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "ipo_prereqs_unmet"}
	}

	secSellPct := clampIntRange(p.SecondarySellPct, 0, 25)
	cashSlice := kernel.Amount(0)
	if secSellPct > 0 {
		if c, cErr := kernel.MulDiv(founderShare, int64(secSellPct), 100); cErr == nil && c > 0 {
			cashSlice = c
		}
	}
	retainedVal := founderShare - cashSlice

	fx := state.Ledger.FXRates[fc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	sharePrice := kernel.Amount(math.Round(10_000.0 * fx)) // ~$100 per share
	if sharePrice < 1000 {
		sharePrice = 1000
	}
	founderShares := int64(retainedVal / sharePrice)
	if founderShares < 1 {
		founderShares = 1
		sharePrice = retainedVal
		if sharePrice < 100 {
			sharePrice = 100
		}
	}
	// Primary issuance dilution (v2.2.0 B3): 35% primary proceeds mint new public float shares so
	// post-IPO fairEV / TotalSharesMillis cannot create free founder equity out of primary cash.
	primaryProceeds, _ := kernel.MulDiv(ipoGross, 3500, 10_000)
	preMoneyShares := max(int64(ipoNet/sharePrice), founderShares)
	primaryShares := int64(primaryProceeds / sharePrice)
	totalShares := max(preMoneyShares+primaryShares, founderShares+primaryShares)
	totalSharesMillis := max(int64(1000), totalShares*1000)

	var bizCountryID kernel.EntityID
	if cEnt := state.Entities.Get(fc.CityID); cEnt != nil {
		if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, h.eng.Components, modern.CompCity); hasC {
			bizCountryID = ci.CountryID
		}
	}

	soldBasis, _ := kernel.MulDiv(fc.SeedCapital, int64(secSellPct), 100)
	retainedBasis := fc.SeedCapital - soldBasis
	if retainedBasis < 0 {
		retainedBasis = 0
	}
	var capTax, hostCapTax, usResidual kernel.Amount
	var treasuryID, usTreasuryID kernel.EntityID
	if cashSlice > soldBasis {
		gain := cashSlice - soldBasis
		hostCapTax, treasuryID, usResidual, usTreasuryID = modern.ComputeCapitalGainsTaxSplit(state, h.eng.Components, pc, bizCountryID, gain)
		capTax = hostCapTax + usResidual
		if capTax > cashSlice {
			capTax = cashSlice
			hostCapTax = min(hostCapTax, capTax)
			usResidual = capTax - hostCapTax
		}
	}

	ticker := modern.GenerateCompanyTicker(fc.SectorID, p.BusinessID)
	secKey := "modern.sector." + fc.SectorID
	balBefore := state.Ledger.Balance(actor.ID, fc.Currency)
	netCash := cashSlice - capTax
	return ActionPlan{
		CommandType: CmdTakeCompanyPublic,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(fc.Currency))}),
				Before: h.eng.FormatDisplayMoney(balBefore, fc.Currency),
				After:  h.eng.FormatDisplayMoney(balBefore+netCash, fc.Currency),
				Delta:  "+" + h.eng.FormatDisplayMoney(netCash, fc.Currency),
			},
			{
				Label:    kernel.NewTextRef("modern.preview.public_stock_ticker", map[string]kernel.ParamValue{"Ticker": kernel.StrParam(ticker)}),
				Before:   h.eng.FormatDisplayMoney(0, fc.Currency),
				After:    h.eng.FormatDisplayMoney(kernel.Amount(founderShares)*sharePrice, fc.Currency),
				Delta:    fmt.Sprintf("%d sh.", founderShares),
				DeltaRef: textRefPtr("modern.preview.shares_count", map[string]kernel.ParamValue{"Shares": kernel.IntParam(founderShares)}),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: takeCompanyPublicPlan{
			ActorID:            actor.ID,
			BusinessID:         p.BusinessID,
			RelID:              rels[0],
			CityID:             fc.CityID,
			CountryID:          bizCountryID,
			SectorID:           fc.SectorID,
			SectorKey:          secKey,
			Currency:           fc.Currency,
			Ticker:             ticker,
			EVUSD:              evUSD,
			IPOGross:           ipoGross,
			BusinessCash:       bizCash,
			FounderCashSlice:   cashSlice,
			RetainedValue:      retainedVal,
			SharePrice:         sharePrice,
			FounderShares:      founderShares,
			TotalSharesMillis:  totalSharesMillis,
			PrimaryProceeds:    primaryProceeds,
			RetainedCostBasis:  retainedBasis,
			CapGainsTax:        capTax,
			HostCapGainsTax:    hostCapTax,
			USCapGainsResidual: usResidual,
			TreasuryID:         treasuryID,
			USTreasuryID:       usTreasuryID,
			Payouts:            payouts,
		},
	}, nil
}

func (h *takeCompanyPublicHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(takeCompanyPublicPlan)
	if !ok {
		return fmt.Errorf("%w: invalid take_company_public plan", ErrInvalidCommand)
	}
	ws := ctx.State
	bizEnt := ws.Entities.Get(p.BusinessID)
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF || !bizEnt.Alive {
		return fmt.Errorf("%w: business not active", ErrInvalidCommand)
	}
	_, cc, _ := h.eng.resolveBusinessGeo(ws, fc.CityID)
	poolID := h.eng.CapPoolID
	if poolID == 0 {
		poolID = cc.HouseholdPoolID
	}
	// v1.4.0 Keep KindBusiness alive post-IPO: retain existing corporate cash & deposit 35% Primary IPO Proceeds
	// (diluted proportionally in TotalSharesMillis and fc.CapTable).
	if p.PrimaryProceeds > 0 && poolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, poolID, p.BusinessID, p.Currency, p.PrimaryProceeds, "business:ipo_primary_proceeds", true); err != nil {
			return err
		}
	}
	if p.FounderCashSlice > 0 && poolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, poolID, p.ActorID, p.Currency, p.FounderCashSlice, "business:ipo_secondary", true); err != nil {
			return err
		}
		if p.HostCapGainsTax > 0 && p.TreasuryID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.HostCapGainsTax, "tax:business_exit_cgt", false)
		}
		if p.USCapGainsResidual > 0 && p.USTreasuryID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.USTreasuryID, p.Currency, p.USCapGainsResidual, "tax:us_cbt_cap_gains", false)
		}
	}
	for _, po := range p.Payouts {
		if po.Role != modern.EquityRoleCofounder || po.HolderID == 0 || po.HolderID == p.ActorID || po.Amount <= 0 || poolID == 0 {
			continue
		}
		if hEnt := ws.Entities.Get(po.HolderID); hEnt != nil && hEnt.Alive {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, poolID, po.HolderID, p.Currency, po.Amount, "business:ipo_cofounder_payout", true)
		}
	}

	hist := make([]kernel.Amount, 24)
	for i := range hist {
		hist[i] = p.SharePrice
	}
	qDiv, _ := kernel.MulDiv(p.SharePrice, 200, 40_000) // ~2% annualized base yield
	if qDiv < 1 {
		qDiv = 1
	}
	mktEnt := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindMarket,
		DefID: fmt.Sprintf("modern:market:ipo:%d", p.BusinessID),
		NameRef: kernel.NewTextRef("modern.market.ipo_name", map[string]kernel.ParamValue{
			"Ticker": kernel.StrParam(p.Ticker),
			"Sector": kernel.RefParam(kernel.NewTextRef(p.SectorKey, nil)),
			"City":   kernel.EntityParam(p.CityID),
		}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	lockUntil := ws.Clock.Tick + kernel.Tick(modern.IPOLockupMonths)
	depth := max(p.EVUSD, 5_000_000_000)
	if err := kernel.SetComponent(mktEnt, ctx.Components, modern.CompMarket, modern.MarketComponent{
		SectorID:             p.SectorID,
		CountryID:            p.CountryID,
		Currency:             p.Currency,
		Price:                p.SharePrice,
		PrevPrice:            p.SharePrice,
		QuarterlyDividend:    qDiv,
		MarketDepthUSD:       depth,
		History:              hist,
		RateSensitivity:      1.5,
		InflationPassthrough: 0.5,
		Beta:                 1.25,
		Volatility:           0.085,
		DividendYieldBase:    0.02,
		LastDividendTick:     ws.Clock.Tick,
		IsCompanyListing:     true,
		IssuerBusinessID:     p.BusinessID,
		Ticker:               p.Ticker,
		FounderID:            p.ActorID,
		FounderLockupUntil:   lockUntil,
		LastEarningsTick:     ws.Clock.Tick,
		TotalSharesMillis:    p.TotalSharesMillis,
	}); err != nil {
		return err
	}

	ws.Graph.Add(kernel.Relation{
		From:      p.ActorID,
		To:        mktEnt.ID,
		Kind:      kernel.RelOwns,
		CreatedAt: ws.Clock.Tick,
		Meta: map[string]float64{
			"qty_millis":    float64(p.FounderShares * 1000),
			"qty":           float64(p.FounderShares),
			"cost_basis":    float64(p.RetainedCostBasis),
			"acquired_tick": float64(ws.Clock.Tick),
			"lockup_until":  float64(lockUntil),
		},
	})

	// v1.4.0 Keep KindBusiness alive, keep operational contracts & RelOwns governance link.
	fc.PublicMarketID = mktEnt.ID
	fc.Ticker = p.Ticker
	fc.FundingStage = modern.FundingStagePublic
	fc.IPOLockupUntil = lockUntil
	if p.TotalSharesMillis > 0 {
		founderPostBps := (p.FounderShares * 1000 * 10_000) / p.TotalSharesMillis
		if founderPostBps < 1 {
			founderPostBps = 1
		} else if founderPostBps > 10_000 {
			founderPostBps = 10_000
		}
		publicFloatBps := 10_000 - founderPostBps
		fc.CapTable = []modern.EquityHolder{
			{HolderID: p.ActorID, Role: modern.EquityRoleFounder, EquityBps: founderPostBps, Active: true},
		}
		if publicFloatBps > 0 {
			fc.CapTable = append(fc.CapTable, modern.EquityHolder{
				HolderID: 0, Role: modern.EquityRolePublicFloat, EquityBps: publicFloatBps, Active: true,
			})
		}
	}
	if !fc.DividendPayoutSet {
		fc.DividendPayoutBps = 2500
	}
	if fc.ExecutiveRole == "" {
		fc.ExecutiveRole = modern.ExecRoleFounderCEO
	}
	_ = kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc)

	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventReliefShock,
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextEventSeq(),
		SourceID: p.BusinessID,
		Payload: modern.ReliefShockPayload{
			PersonID: p.ActorID,
			Key:      "biz_successful_exit",
			Shock:    modern.ReliefShockBizSuccessfulExit(true),
		},
	})
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.company_ipo", map[string]kernel.ParamValue{
		"Business":  kernel.EntityParam(p.BusinessID),
		"Ticker":    kernel.StrParam(p.Ticker),
		"Valuation": kernel.MoneyValParam(p.IPOGross, p.Currency),
	}), nil)
	return nil
}

// --- Programmatic Business Interrupt Cost & Resolution ---

func (e *Engine) businessInterruptCostLocal(ws *kernel.WorldState, intr kernel.PendingInterrupt, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if intr.StoryletID != "biz_cofounder_dispute" || choiceID != "buyout" || intr.Amount <= 0 || intr.Resource == "" {
		return 0, "", 0
	}
	poolID := e.CapPoolID
	if poolID == 0 {
		if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
				if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
					if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okC {
						poolID = cc.HouseholdPoolID
					}
				}
			}
		}
	}
	return intr.Amount, intr.Resource, poolID
}

func (e *Engine) resolveBusinessStoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	bizEnt := ws.Entities.Get(intr.TargetID)
	if bizEnt == nil || !bizEnt.Alive {
		return
	}
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF {
		return
	}

	switch intr.StoryletID {
	case "biz_board_pressure":
		switch choiceID {
		case "growth_plan":
			fc.MarketingLever = math.Min(0.30, fc.MarketingLever+0.05)
			fc.ReinvestLever = math.Min(0.50, fc.ReinvestLever+0.05)
			fc.BoardPressure = clampFloat(fc.BoardPressure-30, 0, 100)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		case "install_gm":
			fc.HasGM = true
			fc.BoardPressure = clampFloat(fc.BoardPressure-45, 0, 100)
		case "bridge_dilution":
			_, _, scaledWage := e.resolveBusinessGeo(ws, fc.CityID)
			bridgeCash := max(fc.MonthlyPayroll*4, scaledWage*8)
			if e.CapPoolID != 0 && bridgeCash > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, e.CapPoolID, bizEnt.ID, fc.Currency, bridgeCash, "business:bridge_round", true)
			}
			modern.ApplyDilution(&fc, actor.ID, modern.EquityHolder{
				HolderID:          e.CapPoolID,
				Role:              modern.EquityRoleVC,
				RoundStage:        fc.FundingStage,
				EquityBps:         600,
				InvestedPrincipal: bridgeCash,
				LiqPrefMultBps:    10_000,
				JoinedAt:          ws.Clock.Tick,
				BoardSeat:         true,
				Active:            true,
			})
			fc.BoardPressure = clampFloat(fc.BoardPressure-50, 0, 100)
		}
		_ = kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc)
		ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.board_pressure_resolved", map[string]kernel.ParamValue{
			"Business": kernel.EntityParam(bizEnt.ID),
		}), nil)

	case "biz_cofounder_dispute":
		cofID := intr.SecondaryTargetID
		switch choiceID {
		case "buyout":
			if intr.Amount > 0 && cofID != 0 {
				resCcy := fc.Currency
				var depth kernel.Amount = 1_000_000_000
				if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okP {
					_, cc, _ := e.resolveBusinessGeo(ws, pc.ResidenceCityID)
					if cc.Currency != "" {
						resCcy = cc.Currency
					}
				}
				if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cofID, fc.Currency, resCcy, intr.Amount, depth, "business:cofounder_buyout"); err == nil {
					for i := range fc.CapTable {
						if fc.CapTable[i].HolderID == cofID && fc.CapTable[i].Role == modern.EquityRoleCofounder {
							fc.CapTable[i].Active = false
							fc.CapTable[i].EquityBps = 0
						}
					}
					modern.NormalizeCapTable(&fc, actor.ID)
					_ = kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc)
					ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.cofounder_dispute_buyout", map[string]kernel.ParamValue{
						"Business":  kernel.EntityParam(bizEnt.ID),
						"Cofounder": kernel.EntityParam(cofID),
					}), nil)
					return
				}
			}
			// Fallback to compromise if unaffordable
			fallthrough
		case "compromise":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5, 0, 100)
			if cofID != 0 {
				for _, kind := range []string{kernel.RelColleague, kernel.RelFriend, kernel.RelMentor, kernel.RelSpouse} {
					for _, rid := range ws.Graph.FindBetween(actor.ID, cofID, kind) {
						if r := ws.Graph.Get(rid); r != nil {
							r.Strength = clampFloat(r.Strength+8, 0, 100)
						}
					}
				}
			}
			ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.cofounder_dispute_compromise", map[string]kernel.ParamValue{
				"Business":  kernel.EntityParam(bizEnt.ID),
				"Cofounder": kernel.EntityParam(cofID),
			}), nil)
		case "part_ways":
			var keptBps int64
			for i := range fc.CapTable {
				h := &fc.CapTable[i]
				if h.HolderID == cofID && h.Role == modern.EquityRoleCofounder && h.Active {
					keptBps = modern.VestedEquityBps(*h, ws.Clock.Tick)
					if keptBps > 0 {
						h.EquityBps = keptBps
						h.VestTotalMonths = 0
					} else {
						h.Active = false
						h.EquityBps = 0
					}
				}
			}
			modern.NormalizeCapTable(&fc, actor.ID)
			fc.Productivity = clampFloat(fc.Productivity-0.12, 0.55, 2.5)
			_ = kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc)
			if cofID != 0 {
				for _, kind := range []string{kernel.RelColleague, kernel.RelFriend, kernel.RelMentor, kernel.RelSpouse} {
					for _, rid := range ws.Graph.FindBetween(actor.ID, cofID, kind) {
						if r := ws.Graph.Get(rid); r != nil {
							r.Strength = clampFloat(r.Strength-25, 0, 100)
							modern.RemoveRelationTag(r, "cofounder")
						}
					}
				}
			}
			ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.cofounder_dispute_departed", map[string]kernel.ParamValue{
				"Business":  kernel.EntityParam(bizEnt.ID),
				"Cofounder": kernel.EntityParam(cofID),
			}), nil)
		}

	case "biz_strategic_buyout_offer":
		if choiceID == "accept" && intr.Amount > 0 {
			_ = executeBusinessExitCore(ctx, ws, e, actor.ID, bizEnt.ID, 0, fc, intr.Amount, "modern.chron.strategic_buyout_accepted")
		}
	}
}

// QueryEligibleCofounders lists living adult contacts eligible to join a CapTable (Strength >= 45).
type EligibleCofounderRow struct {
	PersonID  kernel.EntityID
	Name      string
	Relation  string
	Strength  float64
	EquityBps int64
}

func (e *Engine) QueryEligibleCofounders(lang string, bizID kernel.EntityID) []EligibleCofounderRow {
	ws := e.State
	if ws == nil || ws.ActiveActorID == 0 {
		return nil
	}
	var existing map[kernel.EntityID]bool
	if bizID != 0 {
		if bEnt := ws.Entities.Get(bizID); bEnt != nil {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, e.Components, modern.CompFirm); okF {
				existing = make(map[kernel.EntityID]bool, len(fc.CapTable))
				for _, h := range fc.CapTable {
					if h.Active && h.HolderID != 0 {
						existing[h.HolderID] = true
					}
				}
			}
		}
	}
	seen := make(map[kernel.EntityID]bool)
	var rows []EligibleCofounderRow
	for _, kind := range []string{kernel.RelColleague, kernel.RelFriend, kernel.RelMentor, kernel.RelSpouse} {
		for _, edge := range ws.Graph.Outgoing(ws.ActiveActorID, kind) {
			pid := edge.OtherEnd(ws.ActiveActorID)
			if pid == 0 || seen[pid] || existing[pid] || edge.Strength < 45 {
				continue
			}
			ent := ws.Entities.Get(pid)
			if ent == nil || !ent.Alive || ent.Kind != kernel.KindPerson {
				continue
			}
			if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson); okP && pc.AgeYears < 18 {
				continue
			}
			seen[pid] = true
			rows = append(rows, EligibleCofounderRow{
				PersonID:  pid,
				Name:      e.RenderTextRef(lang, ent.NameRef),
				Relation:  e.ResolveRelationLabel(lang, kind, ws.ActiveActorID, pid),
				Strength:  edge.Strength,
				EquityBps: 2500,
			})
		}
	}
	slices.SortFunc(rows, func(a, b EligibleCofounderRow) int {
		if a.Strength > b.Strength {
			return -1
		}
		if a.Strength < b.Strength {
			return 1
		}
		if a.PersonID < b.PersonID {
			return -1
		}
		return 1
	})
	return rows
}

// AcquirableFirmRow projects an eligible autonomous AI KindFirm target for M&A actions.
type AcquirableFirmRow struct {
	FirmID       kernel.EntityID
	Name         string
	SectorID     string
	Headcount    int
	Currency     kernel.ResourceID
	TotalPrice   kernel.Amount
	DebtAmount   kernel.Amount
	CashRequired kernel.Amount
	ShareGainPct float64
}

func (e *Engine) QueryAcquirableFirms(lang string, buyerBizID kernel.EntityID) []AcquirableFirmRow {
	ws := e.State
	if ws == nil || ws.ActiveActorID == 0 || buyerBizID == 0 {
		return nil
	}
	_, buyerFC, err := e.ownedBusinessForActor(ws, ws.ActiveActorID, buyerBizID)
	if err != nil || buyerFC.PublicMarketID != 0 || buyerFC.Archetype == modern.BizArchetypePrivatePractice {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	var empID kernel.EntityID
	sponsorIDs := make(map[kernel.EntityID]bool)
	if actor != nil {
		if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okC {
			empID = car.EmployerID
		}
		if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okP {
			for _, v := range pc.ActiveVisas {
				if v.SponsorFirmID != 0 && v.ExpiresAtTick > ws.Clock.Tick {
					sponsorIDs[v.SponsorFirmID] = true
				}
			}
		}
	}
	var out []AcquirableFirmRow
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		if fid == empID || sponsorIDs[fid] {
			continue
		}
		fEnt := ws.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		if ws.Clock.Tick-fEnt.CreatedAt < 3 {
			continue
		}
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, e.Components, modern.CompFirm)
		if !okF || fc.PlayerOwned || (fc.SectorID != buyerFC.SectorID && fc.CityID != buyerFC.CityID) {
			continue
		}
		if len(fc.TrailingEBITDA) < 3 && ws.Clock.Tick-fEnt.CreatedAt < 3 {
			continue
		}
		tgtCash := ws.Ledger.Balance(fid, fc.Currency)
		_, _, tgtWage := e.resolveBusinessGeo(ws, fc.CityID)
		q := modern.ComputeAcquisitionQuote(fc, tgtCash, tgtWage, 50)
		out = append(out, AcquirableFirmRow{
			FirmID:       fid,
			Name:         e.RenderTextRef(lang, fEnt.NameRef),
			SectorID:     fc.SectorID,
			Headcount:    fc.Headcount,
			Currency:     fc.Currency,
			TotalPrice:   q.TotalPrice,
			DebtAmount:   q.DebtAmount,
			CashRequired: q.CashRequired,
			ShareGainPct: q.ShareGain * 100.0,
		})
	}
	slices.SortFunc(out, func(a, b AcquirableFirmRow) int {
		if a.TotalPrice < b.TotalPrice {
			return -1
		}
		if a.TotalPrice > b.TotalPrice {
			return 1
		}
		if a.FirmID < b.FirmID {
			return -1
		}
		return 1
	})
	return out
}

func clampIntRange(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
