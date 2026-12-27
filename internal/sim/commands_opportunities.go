package sim

import (
	"encoding/json"
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
)

// --- 8. AcceptOpportunity & PinOpportunity ---

type OpportunityPayload struct {
	OpportunityID   string `json:"opportunity_id"`
	ChoiceID        string `json:"choice_id,omitempty"` // "full" (default), "light", or "pass"
	AccompanyFamily bool   `json:"accompany_family,omitempty"`
}

type acceptOppPlan struct {
	ActorID         kernel.EntityID
	Index           int
	Opp             kernel.Opportunity
	ChoiceID        string
	AccompanyFamily bool
	EffectivePrice  kernel.Amount
	ResCcy          kernel.ResourceID
	TargetCountryID kernel.EntityID
	HHPoolID        kernel.EntityID
	DepthUSD        kernel.Amount
	MedianWage      kernel.Amount
	FinalOdds       float64
}

type acceptOpportunityHandler struct{ eng *Engine }

func (h *acceptOpportunityHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p OpportunityPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if len(state.PendingInterrupts) > 0 {
		return ActionPlan{}, ErrPendingInterrupt
	}
	choiceID := p.ChoiceID
	if choiceID == "" {
		choiceID = "full"
	}
	switch choiceID {
	case "full", "light", "pass":
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown opportunity choice %q", ErrInvalidCommand, choiceID)
	}
	actor, pcRes, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	idx := -1
	for i, o := range state.Opportunities {
		if o.ID == p.OpportunityID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ActionPlan{}, fmt.Errorf("%w: unknown opportunity %q", ErrInvalidCommand, p.OpportunityID)
	}
	opp := state.Opportunities[idx]
	tCity := city
	tCC := cc
	targetCountryID := pcRes.ResidenceCountryID
	if opp.TargetID != 0 {
		if tCityEnt := state.Entities.Get(opp.TargetID); tCityEnt != nil && tCityEnt.Alive {
			if tc, okTC, _ := kernel.GetComponent[modern.CityComponent](tCityEnt, h.eng.Components, modern.CompCity); okTC {
				tCity = tc
				if tc.CountryID != 0 {
					if tCountryEnt := state.Entities.Get(tc.CountryID); tCountryEnt != nil && tCountryEnt.Alive {
						if tCountry, okCty, _ := kernel.GetComponent[modern.CountryComponent](tCountryEnt, h.eng.Components, modern.CompCountry); okCty {
							tCC = tCountry
							targetCountryID = tc.CountryID
						}
					}
				}
			}
		}
	}
	effectivePrice := opp.Price
	switch choiceID {
	case "pass":
		effectivePrice = 0
	case "light":
		effectivePrice = opp.Price / 2
	}
	if effectivePrice > 0 && !canAffordWithAutoFX(state, actor.ID, opp.Resource, cc.Currency, effectivePrice) {
		return ActionPlan{}, fmt.Errorf("%w: insufficient funds for opportunity %q", ErrInvalidCommand, opp.ID)
	}

	oddsDTO := &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true}
	finalOdds := 1.0
	if choiceID == "full" && (opp.Kind == "micro_venture" || opp.Kind == "cofounder_pitch" || opp.Kind == "headhunter_pitch" || opp.Kind == "research_fellowship") {
		edu := actor.BaseStats["core:stat:education"]
		pcActor, _, _ := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
		baseRate := 0.68
		switch opp.Kind {
		case "cofounder_pitch":
			baseRate = 0.56
		case "headhunter_pitch":
			baseRate = 0.60
		case "research_fellowship":
			baseRate = 0.54
		}
		facs := []statsdb.OddsFactor{
			{LabelKey: "modern.odds.skill_fit", Delta: clampFloat((edu-35)*0.005, -0.12, 0.22)},
		}
		if lb := modern.LuckOddsBias(pcActor.Innate, pcActor.CongenitalTraits); lb != 0 {
			facs = append(facs, statsdb.OddsFactor{LabelKey: "modern.odds.luck", Delta: lb})
		}
		res := computeLogOddsAdapter(baseRate, facs, 0.05, 0.95)
		finalOdds = res.FinalOdds
		dtoFacs := make([]wire.OddsFactorDTO, 0, len(res.Factors))
		for _, f := range res.Factors {
			dtoFacs = append(dtoFacs, wire.OddsFactorDTO{
				Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
				Delta:  f.Delta,
			})
		}
		oddsDTO = &wire.OddsBreakdownDTO{
			BaseRate:      res.BaseRate,
			FinalOdds:     res.FinalOdds,
			Deterministic: false,
			Factors:       dtoFacs,
		}
	}

	var deltas []PlanDelta
	if choiceID == "pass" {
		curStress := actor.BaseStats["core:stat:stress"]
		deltas = []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", curStress),
			After:  fmt.Sprintf("%.0f", curStress),
			Delta:  "0",
		}}
	} else {
		balBefore := state.Ledger.Balance(actor.ID, opp.Resource)
		deltaStr := "Free"
		deltaRef := textRefPtr("modern.preview.free", nil)
		if effectivePrice > 0 {
			deltaStr = "-" + h.eng.FormatDisplayMoney(effectivePrice, opp.Resource)
			deltaRef = nil
		}
		deltas = []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(opp.Resource))}),
			Before:   h.eng.FormatDisplayMoney(balBefore, opp.Resource),
			After:    h.eng.FormatDisplayMoney(balBefore-effectivePrice, opp.Resource),
			Delta:    deltaStr,
			DeltaRef: deltaRef,
		}}
	}

	scaledMedianWage := modern.ScaledNominalAmount(tCity.MedianFormalWage, tCC.CPIIndex, state.RedenomFactor[tCC.Currency])
	return ActionPlan{
		CommandType:      CmdAcceptOpportunity,
		GuaranteedDeltas: deltas,
		Odds:             oddsDTO,
		InternalData: acceptOppPlan{
			ActorID:         actor.ID,
			Index:           idx,
			Opp:             opp,
			ChoiceID:        choiceID,
			AccompanyFamily: p.AccompanyFamily,
			EffectivePrice:  effectivePrice,
			ResCcy:          tCC.Currency,
			TargetCountryID: targetCountryID,
			HHPoolID:        tCC.HouseholdPoolID,
			DepthUSD:        tCity.MonthlyDepthUSD,
			MedianWage:      scaledMedianWage,
			FinalOdds:       finalOdds,
		},
	}, nil
}

type pinOpportunityHandler struct{ eng *Engine }

func (*pinOpportunityHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p OpportunityPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	idx := -1
	pinnedCount := 0
	for i, o := range state.Opportunities {
		if o.Pinned {
			pinnedCount++
		}
		if o.ID == p.OpportunityID {
			idx = i
		}
	}
	if idx < 0 {
		return ActionPlan{}, fmt.Errorf("%w: unknown opportunity %q", ErrInvalidCommand, p.OpportunityID)
	}
	if !state.Opportunities[idx].Pinned && pinnedCount >= modern.MaxPinnedOpportunities {
		return ActionPlan{}, fmt.Errorf("%w: max %d opportunities may be pinned", ErrInvalidCommand, modern.MaxPinnedOpportunities)
	}
	return ActionPlan{
		CommandType:  CmdPinOpportunity,
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: idx,
	}, nil
}

func (*pinOpportunityHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	idx, ok := plan.InternalData.(int)
	if !ok || idx < 0 || idx >= len(ctx.State.Opportunities) {
		return fmt.Errorf("%w: invalid pin_opportunity plan", ErrInvalidCommand)
	}
	opp := &ctx.State.Opportunities[idx]
	opp.Pinned = !opp.Pinned
	if opp.Pinned {
		opp.ExpiresAt += 3
	}
	return nil
}
