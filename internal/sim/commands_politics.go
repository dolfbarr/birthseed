package sim

import (
	"encoding/json"
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
)

// CmdLobbyPolicy lobbies the residence country's political coalition for tax relief, easing capital controls,
// or tilting the upcoming election toward pro-market reform (stochastic with transparent Odds Breakdown).
const CmdLobbyPolicy = "lobby_policy"

const (
	LobbyTargetTaxRelief     = "tax_relief"
	LobbyTargetEaseControls  = "ease_controls"
	LobbyTargetProMarketTilt = "pro_market_tilt"
)

type LobbyPolicyPayload struct {
	Target      string        `json:"target"`       // "tax_relief", "ease_controls", "pro_market_tilt"
	BudgetLocal kernel.Amount `json:"budget_local"` // optional; defaults to 4x city median wage
}

type lobbyPolicyPlan struct {
	ActorID     kernel.EntityID
	CountryID   kernel.EntityID
	TreasuryID  kernel.EntityID
	Currency    kernel.ResourceID
	Target      string
	BudgetLocal kernel.Amount
	DepthUSD    kernel.Amount
	FinalOdds   float64
}

func (e *Engine) registerPoliticsCommands() {
	e.RegisterCommand(CmdLobbyPolicy, &lobbyPolicyHandler{eng: e})
	e.registerCivicCommands()
}

type lobbyPolicyHandler struct{ eng *Engine }

func (h *lobbyPolicyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p LobbyPolicyPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	if p.Target == "" {
		p.Target = LobbyTargetTaxRelief
	}
	switch p.Target {
	case LobbyTargetTaxRelief, LobbyTargetEaseControls, LobbyTargetProMarketTilt:
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown lobby target %q", ErrInvalidCommand, p.Target)
	}

	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeIncarcerated,
			Status: wire.ActionStatusBlocked,
			Detail: "cannot lobby politicians while incarcerated",
		}
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	budget := p.BudgetLocal
	if budget <= 0 {
		budget = scaledWage * 4
	}
	if budget < 100_000 {
		budget = 100_000
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, budget) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: budget,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for lobbying campaign",
		}
	}

	// Transparent odds breakdown: base 35% + reputation + owned business clout + budget scale.
	rep := actor.BaseStats["core:stat:reputation"]
	ownedBiz := 0
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if ent := state.Entities.Get(edge.To); ent != nil && ent.Alive && ent.Kind == kernel.KindBusiness {
			ownedBiz++
		}
	}
	budgetRatio := float64(budget) / math.Max(float64(scaledWage*4), 1.0)
	factors := []statsdb.OddsFactor{
		{LabelKey: "modern.odds.reputation", Delta: clampFloat(rep/200.0, -0.15, 0.25)},
		{LabelKey: "modern.odds.business_clout", Delta: clampFloat(float64(ownedBiz)*0.10, 0.0, 0.25)},
		{LabelKey: "modern.odds.lobby_budget", Delta: clampFloat((budgetRatio-1.0)*0.12, -0.05, 0.20)},
	}
	if hasEarnedFaculty(pc.EarnedDegrees, "public_policy_diplomacy") {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.policy_faculty", Delta: 0.15})
	}
	if civicNet := modern.ComputeDomainNetworkScore(state, actor.ID, "civic", "", pc.ResidenceCityID); civicNet > 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.network", Delta: clampFloat(civicNet*0.12, 0, 0.12)})
	}
	oddsRes := computeLogOddsAdapter(0.35, factors, 0.05, 0.95)
	wireFactors := make([]wire.OddsFactorDTO, len(oddsRes.Factors))
	for i, f := range oddsRes.Factors {
		wireFactors[i] = wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: f.LabelKey},
			Delta:  f.Delta,
		}
	}

	return ActionPlan{
		CommandType: CmdLobbyPolicy,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.lobby_budget", nil),
				Before: h.eng.FormatDisplayMoney(state.Ledger.Balance(actor.ID, cc.Currency), cc.Currency),
				After:  h.eng.FormatDisplayMoney(state.Ledger.Balance(actor.ID, cc.Currency)-budget, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(budget, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{
			Deterministic: false,
			BaseRate:      oddsRes.BaseRate,
			FinalOdds:     oddsRes.FinalOdds,
			Factors:       wireFactors,
		},
		OnSuccess: []PlanDelta{
			{
				Label:     kernel.NewTextRef("modern.delta.politics", nil),
				Before:    h.eng.RenderTextRef("en", kernel.NewTextRef("modern.coalition."+cc.RulingCoalition, nil)),
				BeforeRef: textRefPtr("modern.coalition."+cc.RulingCoalition, nil),
				After:     h.eng.RenderTextRef("en", kernel.NewTextRef("modern.lobby_target."+p.Target, nil)),
				AfterRef:  textRefPtr("modern.lobby_target."+p.Target, nil),
				Delta:     "Policy Shift",
				DeltaRef:  textRefPtr("modern.preview.policy_shift", nil),
			},
		},
		OnFailure: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.reputation", nil),
				Before: fmt.Sprintf("%.0f", rep),
				After:  fmt.Sprintf("%.0f", clampFloat(rep-3, -100, 100)),
				Delta:  "-3",
			},
		},
		InternalData: lobbyPolicyPlan{
			ActorID:     actor.ID,
			CountryID:   pc.ResidenceCountryID,
			TreasuryID:  cc.TreasuryID,
			Currency:    cc.Currency,
			Target:      p.Target,
			BudgetLocal: budget,
			DepthUSD:    city.MonthlyDepthUSD,
			FinalOdds:   oddsRes.FinalOdds,
		},
	}, nil
}

func (h *lobbyPolicyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(lobbyPolicyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid lobby_policy plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.BudgetLocal, depth, "politics:lobby"); err != nil {
		return err
	}

	cEnt := ws.Entities.Get(p.CountryID)
	actor := ws.Entities.Get(p.ActorID)
	if cEnt == nil || actor == nil {
		return fmt.Errorf("%w: missing country/actor", ErrInvalidCommand)
	}
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)

	rng := kernel.SplitRNG(ws.Seed, "lobby_policy", p.ActorID, ws.Clock.Tick)
	if rng.Float64() < p.FinalOdds {
		switch p.Target {
		case LobbyTargetTaxRelief:
			minPIT := 0.05
			if cc.IncomeTaxRate <= 0 || modern.IsZeroPITISO(cc.ISO3) {
				minPIT = 0.00
			}
			cc.IncomeTaxRate = clampFloat(cc.IncomeTaxRate-0.015, minPIT, 0.48)
			cc.CapGainsTaxRate = clampFloat(cc.CapGainsTaxRate-0.015, 0.00, 0.35)
			cc.LobbyInfluence = clampFloat(cc.LobbyInfluence+0.20, -1.0, 1.0)
		case LobbyTargetEaseControls:
			cc.CapitalControlRate = clampFloat(cc.CapitalControlRate-0.05, 0.00, 0.25)
			cc.LobbyInfluence = clampFloat(cc.LobbyInfluence+0.15, -1.0, 1.0)
		case LobbyTargetProMarketTilt:
			cc.LobbyInfluence = clampFloat(cc.LobbyInfluence+0.40, -1.0, 1.0)
		}
		if err := kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc); err != nil {
			return err
		}
		ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.lobby_success", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(p.CountryID),
			"Target":  kernel.RefParam(kernel.NewTextRef("modern.lobby_target."+p.Target, nil)),
		}), nil)
	} else {
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-3, -100, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
		ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.lobby_failed", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(p.CountryID),
		}), nil)
	}
	return nil
}
