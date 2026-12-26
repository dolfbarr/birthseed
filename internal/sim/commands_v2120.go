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

// Canonical v2.12.0 Operational Verticals two-phase commands (Wave C: B1-B3).
const (
	CmdSetRestaurantOps       = "set_restaurant_ops"
	CmdExpandVenueLocation    = "expand_venue_location"
	CmdStartPrototype         = "start_prototype"
	CmdCommercializePrototype = "commercialize_prototype"
	CmdScheduleBoutOrSeason   = "schedule_bout_or_season"
	CmdSignSportsEndorsement  = "sign_sports_endorsement"
	CmdRetireFromSport        = "retire_from_sport"
)

func (e *Engine) registerV2120Commands() {
	e.RegisterCommand(CmdSetRestaurantOps, &setRestaurantOpsHandler{eng: e})
	e.RegisterCommand(CmdExpandVenueLocation, &expandVenueLocationHandler{eng: e})
	e.RegisterCommand(CmdStartPrototype, &startPrototypeHandler{eng: e})
	e.RegisterCommand(CmdCommercializePrototype, &commercializePrototypeHandler{eng: e})
	e.RegisterCommand(CmdScheduleBoutOrSeason, &scheduleBoutOrSeasonHandler{eng: e})
	e.RegisterCommand(CmdSignSportsEndorsement, &signSportsEndorsementHandler{eng: e})
	e.RegisterCommand(CmdRetireFromSport, &retireFromSportHandler{eng: e})
}

// --- B1 Commands: SetRestaurantOps & ExpandVenueLocation ---

type SetRestaurantOpsPayload struct {
	BusinessID        kernel.EntityID `json:"business_id"`
	MenuTier          string          `json:"menu_tier,omitempty"`           // casual | bistro | fine_dining
	OriginCuisineISO3 string          `json:"origin_cuisine_iso3,omitempty"` // ISO3 or "LOCAL"
	KitchenFOHRatio   float64         `json:"kitchen_foh_ratio,omitempty"`   // 0.25..0.75
	HygieneBudgetTier string          `json:"hygiene_budget_tier,omitempty"` // minimal | standard | strict
}

type setRestaurantOpsPlan struct {
	ActorID    kernel.EntityID
	BusinessID kernel.EntityID
	HHPoolID   kernel.EntityID
	Currency   kernel.ResourceID
	RetoolFee  kernel.Amount
	NextOps    modern.HospitalityOpsState
}

type setRestaurantOpsHandler struct{ eng *Engine }

func (h *setRestaurantOpsHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetRestaurantOpsPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot configure restaurant operations while incarcerated"}
	}
	if p.BusinessID == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Code:      "modern.err.cmd.requires_owned_business",
			Status:    wire.ActionStatusPrereq,
			PrereqKey: "modern.prereq.owned_business",
			Detail:    "business_id is required",
		}
	}
	bizEnt := state.Entities.Get(p.BusinessID)
	if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
		return ActionPlan{}, fmt.Errorf("%w: invalid business %d", ErrInvalidCommand, p.BusinessID)
	}
	if len(state.Graph.FindBetween(actor.ID, p.BusinessID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: actor does not own business %d", ErrInvalidCommand, p.BusinessID)
	}
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
	if !okF {
		return ActionPlan{}, fmt.Errorf("%w: missing firm component", ErrInvalidCommand)
	}
	arch := modern.NormalizeBusinessArchetype(fc.Archetype)
	if !modern.IsHospitalityArchetype(arch) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq,
			Detail: "restaurant operations apply only to hospitality or specialty cafe venues",
		}
	}
	curOps := modern.NormalizeHospitalityOps(fc.HospitalityOps)
	nextOps := curOps
	if p.MenuTier != "" {
		switch p.MenuTier {
		case modern.MenuTierCasual, modern.MenuTierBistro, modern.MenuTierFineDining:
			nextOps.MenuTier = p.MenuTier
		default:
			return ActionPlan{}, fmt.Errorf("%w: invalid menu_tier %q", ErrInvalidCommand, p.MenuTier)
		}
	}
	if p.HygieneBudgetTier != "" {
		switch p.HygieneBudgetTier {
		case modern.HygieneBudgetMinimal, modern.HygieneBudgetStandard, modern.HygieneBudgetStrict:
			nextOps.HygieneBudgetTier = p.HygieneBudgetTier
		default:
			return ActionPlan{}, fmt.Errorf("%w: invalid hygiene_budget_tier %q", ErrInvalidCommand, p.HygieneBudgetTier)
		}
	}
	if p.OriginCuisineISO3 != "" {
		if !modern.IsValidOriginCuisineChoice(p.OriginCuisineISO3, nil) {
			return ActionPlan{}, fmt.Errorf("%w: invalid origin_cuisine_iso3 %q", ErrInvalidCommand, p.OriginCuisineISO3)
		}
		nextOps.OriginCuisineISO3 = strings.ToUpper(strings.TrimSpace(p.OriginCuisineISO3))
	}
	if p.KitchenFOHRatio > 0 {
		if p.KitchenFOHRatio < 0.25 || p.KitchenFOHRatio > 0.75 {
			return ActionPlan{}, fmt.Errorf("%w: kitchen_foh_ratio must be in [0.25, 0.75]", ErrInvalidCommand)
		}
		nextOps.KitchenFOHRatio = p.KitchenFOHRatio
	}

	_, cc, scaledWage := h.eng.resolveBusinessGeo(state, fc.CityID)
	var retoolFee kernel.Amount
	if nextOps.MenuTier != curOps.MenuTier {
		retoolFee, _ = kernel.MulDiv(max(scaledWage, kernel.Amount(200_000)), 2500, 10_000)
	}
	if retoolFee > 0 && state.Ledger.Balance(p.BusinessID, fc.Currency) < retoolFee {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: retoolFee,
			RequiredCcy:   fc.Currency,
			Detail:        "insufficient business cash for menu retooling",
		}
	}
	bizBal := state.Ledger.Balance(p.BusinessID, fc.Currency)
	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.cmd.set_restaurant_ops", nil),
			Before: fmt.Sprintf("%s / %s", curOps.MenuTier, curOps.HygieneBudgetTier),
			After:  fmt.Sprintf("%s / %s (%s)", nextOps.MenuTier, nextOps.HygieneBudgetTier, nextOps.OriginCuisineISO3),
			Delta:  fmt.Sprintf("Kitchen %.0f%%", nextOps.KitchenFOHRatio*100),
		},
	}
	if retoolFee > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(fc.Currency))}),
			Before: formatMoneyShort(bizBal, fc.Currency),
			After:  formatMoneyShort(bizBal-retoolFee, fc.Currency),
			Delta:  "-" + formatMoneyShort(retoolFee, fc.Currency),
		})
	}
	return ActionPlan{
		CommandType:      CmdSetRestaurantOps,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1, FinalOdds: 1},
		InternalData: setRestaurantOpsPlan{
			ActorID:    actor.ID,
			BusinessID: p.BusinessID,
			HHPoolID:   cc.HouseholdPoolID,
			Currency:   fc.Currency,
			RetoolFee:  retoolFee,
			NextOps:    nextOps,
		},
	}, nil
}

func (h *setRestaurantOpsHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setRestaurantOpsPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_restaurant_ops plan", ErrInvalidCommand)
	}
	ws := ctx.State
	bizEnt := ws.Entities.Get(p.BusinessID)
	if bizEnt == nil || !bizEnt.Alive {
		return fmt.Errorf("%w: business missing", ErrInvalidCommand)
	}
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF {
		return fmt.Errorf("%w: firm component missing", ErrInvalidCommand)
	}
	if p.RetoolFee > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.BusinessID, p.HHPoolID, p.Currency, p.RetoolFee, "business:restaurant_retool", false); err != nil {
			return err
		}
	}
	ops := p.NextOps
	fc.HospitalityOps = &ops
	if err := kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc); err != nil {
		return err
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.restaurant_ops_updated", map[string]kernel.ParamValue{
		"Firm": kernel.EntityParam(p.BusinessID),
		"Tier": kernel.RefParam(kernel.NewTextRef("modern.hosp.menu."+ops.MenuTier, nil)),
	}), nil)
	return nil
}

// --- ExpandVenueLocation (Multi-Unit Expansion Gamble for <30-Staff SMBs) ---

type ExpandVenueLocationPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
}

type expandVenueLocationPlan struct {
	ActorID      kernel.EntityID
	BusinessID   kernel.EntityID
	HHPoolID     kernel.EntityID
	Currency     kernel.ResourceID
	ResCcy       kernel.ResourceID
	DepthUSD     kernel.Amount
	CapitalCost  kernel.Amount
	SunkLoss     kernel.Amount
	UseBizCash   bool
	CurVenues    int
	SuccessOdds  float64
	HeadcountAdd int
}

type expandVenueLocationHandler struct{ eng *Engine }

func (h *expandVenueLocationHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ExpandVenueLocationPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot expand venues while incarcerated"}
	}
	if p.BusinessID == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Code:      "modern.err.cmd.requires_owned_business",
			Status:    wire.ActionStatusPrereq,
			PrereqKey: "modern.prereq.owned_business",
			Detail:    "business_id is required",
		}
	}
	bizEnt := state.Entities.Get(p.BusinessID)
	if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
		return ActionPlan{}, fmt.Errorf("%w: invalid business %d", ErrInvalidCommand, p.BusinessID)
	}
	if len(state.Graph.FindBetween(actor.ID, p.BusinessID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: actor does not own business %d", ErrInvalidCommand, p.BusinessID)
	}
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
	if !okF {
		return ActionPlan{}, fmt.Errorf("%w: missing firm component", ErrInvalidCommand)
	}
	arch := modern.NormalizeBusinessArchetype(fc.Archetype)
	if !modern.IsVenueExpandableArchetype(arch) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq,
			Detail: "multi-venue expansion applies to hospitality, retail, and franchise firms",
		}
	}
	if fc.Headcount >= modern.VenueExpansionMaxStaffCap {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "multi-venue SMB expansion is scoped to firms with fewer than 30 staff",
		}
	}
	ops := modern.NormalizeHospitalityOps(fc.HospitalityOps)
	if ops.VenueCount >= modern.MaxSMBVenueCount {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted,
			Detail: fmt.Sprintf("maximum %d local venues reached", modern.MaxSMBVenueCount),
		}
	}
	city, cc, scaledWage := h.eng.resolveBusinessGeo(state, fc.CityID)
	cost := modern.ComputeVenueExpansionCost(scaledWage, ops.VenueCount, arch)
	useBizCash := state.Ledger.Balance(p.BusinessID, fc.Currency) >= cost
	if !useBizCash && !canAffordWithAutoFX(state, actor.ID, fc.Currency, resCC.Currency, cost) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: cost,
			RequiredCcy:   fc.Currency,
			Detail:        "insufficient business or personal capital for venue expansion",
		}
	}
	sunkLoss, _ := kernel.MulDiv(cost, 40, 100)
	if sunkLoss < 100 {
		sunkLoss = 100
	}
	odds := clampFloat(0.76-float64(ops.VenueCount-1)*0.06+(ops.HygieneScore-70.0)*0.003+(fc.Productivity-1.0)*0.12, 0.32, 0.90)
	payerBal := state.Ledger.Balance(actor.ID, fc.Currency)
	if useBizCash {
		payerBal = state.Ledger.Balance(p.BusinessID, fc.Currency)
	}
	hcAdd := 2
	if fc.Headcount+hcAdd >= modern.VenueExpansionMaxStaffCap {
		hcAdd = max(0, modern.VenueExpansionMaxStaffCap-1-fc.Headcount)
	}
	return ActionPlan{
		CommandType: CmdExpandVenueLocation,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.stress", nil),
				Before: fmt.Sprintf("%.0f", actor.BaseStats["core:stat:stress"]),
				After:  fmt.Sprintf("%.0f", clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)),
				Delta:  "+4",
			},
		},
		Odds: &wire.OddsBreakdownDTO{
			Deterministic: false,
			BaseRate:      0.76,
			FinalOdds:     odds,
		},
		OnSuccess: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.cmd.expand_venue_location", nil),
				Before: fmt.Sprintf("%d", ops.VenueCount),
				After:  fmt.Sprintf("%d", ops.VenueCount+1),
				Delta:  fmt.Sprintf("+1 (%s)", "-"+formatMoneyShort(cost, fc.Currency)),
			},
		},
		OnFailure: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(fc.Currency))}),
				Before: formatMoneyShort(payerBal, fc.Currency),
				After:  formatMoneyShort(max(kernel.Amount(0), payerBal-sunkLoss), fc.Currency),
				Delta:  "-" + formatMoneyShort(sunkLoss, fc.Currency),
			},
		},
		InternalData: expandVenueLocationPlan{
			ActorID:      actor.ID,
			BusinessID:   p.BusinessID,
			HHPoolID:     cc.HouseholdPoolID,
			Currency:     fc.Currency,
			ResCcy:       resCC.Currency,
			DepthUSD:     city.MonthlyDepthUSD,
			CapitalCost:  cost,
			SunkLoss:     sunkLoss,
			UseBizCash:   useBizCash,
			CurVenues:    ops.VenueCount,
			SuccessOdds:  odds,
			HeadcountAdd: hcAdd,
		},
	}, nil
}

func (h *expandVenueLocationHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(expandVenueLocationPlan)
	if !ok {
		return fmt.Errorf("%w: invalid expand_venue_location plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	bizEnt := ws.Entities.Get(p.BusinessID)
	if actor == nil || bizEnt == nil || !bizEnt.Alive {
		return fmt.Errorf("%w: actor or business missing", ErrInvalidCommand)
	}
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF {
		return fmt.Errorf("%w: missing firm component", ErrInvalidCommand)
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	payOut := func(amt kernel.Amount, reason string) error {
		if amt <= 0 || p.HHPoolID == 0 {
			return nil
		}
		if p.UseBizCash && ws.Ledger.Balance(p.BusinessID, p.Currency) >= amt {
			return ws.Ledger.Transfer(ws.Clock.Tick, p.BusinessID, p.HHPoolID, p.Currency, amt, reason, false)
		}
		return ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.ResCcy, amt, depth, reason)
	}
	rng := kernel.SplitRNG(ws.Seed, "biz:expand_venue", p.BusinessID, ws.Clock.Tick)
	if rng.Float64() >= p.SuccessOdds {
		if err := payOut(p.SunkLoss, "business:venue_expansion_failed"); err != nil {
			return err
		}
		ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.venue_expansion_failed", map[string]kernel.ParamValue{
			"Firm": kernel.EntityParam(p.BusinessID),
		}), nil)
		return nil
	}
	if err := payOut(p.CapitalCost, "business:venue_expansion"); err != nil {
		return err
	}
	ops := modern.NormalizeHospitalityOps(fc.HospitalityOps)
	ops.VenueCount = min(modern.MaxSMBVenueCount, ops.VenueCount+1)
	// Cannibalization & coordination risk: slight initial hygiene & productivity wobble on expansion.
	ops.HygieneScore = kernel.Clamp(ops.HygieneScore-3.0, 0, 100)
	fc.HospitalityOps = &ops
	fc.Headcount += p.HeadcountAdd
	if err := kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc); err != nil {
		return err
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.venue_expanded", map[string]kernel.ParamValue{
		"Firm":   kernel.EntityParam(p.BusinessID),
		"Venues": kernel.IntParam(int64(ops.VenueCount)),
	}), nil)
	return nil
}

// --- B2 Commands: Inventor's Lab (StartPrototype & CommercializePrototype) ---

type StartPrototypePayload struct {
	Domain    string        `json:"domain"`
	BudgetUSD kernel.Amount `json:"budget_usd,omitempty"`
}

type startPrototypePlan struct {
	ActorID      kernel.EntityID
	PoolID       kernel.EntityID
	Currency     kernel.ResourceID
	LocalCost    kernel.Amount
	BudgetUSD    kernel.Amount
	TechWaveID   string
	PatentLinked bool
	Spec         modern.PrototypeDomainSpec
}

type startPrototypeHandler struct{ eng *Engine }

func (h *startPrototypeHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p StartPrototypePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	spec, ok := modern.LookupPrototypeDomainSpec(p.Domain)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown prototype domain %q", ErrInvalidCommand, p.Domain)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot use inventor's lab while incarcerated"}
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
	}
	edu := actor.BaseStats["core:stat:education"]
	if edu < spec.MinEducation {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqKey:    "modern.prereq.min_education",
			PrereqParams: map[string]kernel.ParamValue{"Min": kernel.IntParam(int64(spec.MinEducation))},
			PrereqTextEN: fmt.Sprintf("Education >= %.0f", spec.MinEducation),
			Detail:       fmt.Sprintf("prototype domain %q requires education >= %.0f", spec.Domain, spec.MinEducation),
		}
	}
	if len(pc.Prototypes) >= modern.MaxPrototypes {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: fmt.Sprintf("prototype catalog ceiling (%d) reached", modern.MaxPrototypes),
		}
	}
	if modern.ActivePrototypeCount(pc.Prototypes) >= modern.MaxActivePrototypes {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: fmt.Sprintf("maximum %d concurrent active prototypes reached", modern.MaxActivePrototypes),
		}
	}
	if modern.ExceedsPhysicalBWCeiling(pc.BandwidthUsed, pc.BandwidthCap, spec.BandwidthCost) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "exceeds physical bandwidth ceiling",
		}
	}
	budgetUSD := p.BudgetUSD
	if budgetUSD <= 0 {
		budgetUSD = spec.MinBudgetUSD
	}
	if budgetUSD < spec.MinBudgetUSD || budgetUSD > spec.MaxBudgetUSD {
		return ActionPlan{}, fmt.Errorf("%w: budget %d outside [%d, %d]", ErrInvalidCommand, budgetUSD, spec.MinBudgetUSD, spec.MaxBudgetUSD)
	}
	localCost := convertUSDToLocalAmount(state, budgetUSD, cc.Currency)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	if bal < localCost {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: localCost,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for prototype R&D budget",
		}
	}
	techWaveID := h.eng.bestActiveTechWaveForSector(state, spec.SectorID)
	patentLinked := len(pc.Patents) > 0
	return ActionPlan{
		CommandType: CmdStartPrototype,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.cmd.start_prototype", map[string]kernel.ParamValue{"Domain": kernel.RefParam(kernel.NewTextRef("modern.inventor.domain."+spec.Domain, nil))}),
				Before: formatMoneyShort(bal, cc.Currency),
				After:  formatMoneyShort(bal-localCost, cc.Currency),
				Delta:  "-" + formatMoneyShort(localCost, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.vital.driver.bw_inventor_lab", nil),
				Before: fmt.Sprintf("%d", modern.ActiveInventorBandwidth(pc.Prototypes)),
				After:  fmt.Sprintf("%d", modern.ActiveInventorBandwidth(pc.Prototypes)+spec.BandwidthCost),
				Delta:  fmt.Sprintf("+%d", spec.BandwidthCost),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1, FinalOdds: 1},
		InternalData: startPrototypePlan{
			ActorID:      actor.ID,
			PoolID:       cc.HouseholdPoolID,
			Currency:     cc.Currency,
			LocalCost:    localCost,
			BudgetUSD:    budgetUSD,
			TechWaveID:   techWaveID,
			PatentLinked: patentLinked,
			Spec:         spec,
		},
	}, nil
}

func (h *startPrototypeHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(startPrototypePlan)
	if !ok {
		return fmt.Errorf("%w: invalid start_prototype plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.PoolID, p.Currency, p.LocalCost, "inventor:prototype_budget", false); err != nil {
		return err
	}
	budgetRatio := clampFloat(float64(p.BudgetUSD)/float64(max(p.Spec.MinBudgetUSD, kernel.Amount(1))), 1.0, 4.0)
	initQuality := clampFloat(28.0+actor.BaseStats["core:stat:education"]*0.22+budgetRatio*5.0, 20, 75)
	proto := modern.PrototypeProject{
		ID:           fmt.Sprintf("proto:%s:%d:%d", p.Spec.Domain, ws.Clock.Tick, len(pc.Prototypes)+1),
		Domain:       p.Spec.Domain,
		SectorID:     p.Spec.SectorID,
		TechWaveID:   p.TechWaveID,
		Stage:        modern.ProtoStagePrototyping,
		BudgetUSD:    p.BudgetUSD,
		MonthsTotal:  p.Spec.Months,
		MonthsDone:   0,
		QualityScore: initQuality,
		PatentLinked: p.PatentLinked,
		StartedTick:  ws.Clock.Tick,
	}
	pc.Prototypes = append(pc.Prototypes, proto)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.prototype_started", map[string]kernel.ParamValue{
		"Domain": kernel.RefParam(kernel.NewTextRef("modern.inventor.domain."+p.Spec.Domain, nil)),
	}), nil)
	return nil
}

type CommercializePrototypePayload struct {
	PrototypeID string `json:"prototype_id"`
	Mode        string `json:"mode,omitempty"` // license | product_launch
}

type commercializePrototypePlan struct {
	ActorID      kernel.EntityID
	PoolID       kernel.EntityID
	Currency     kernel.ResourceID
	PrototypeIdx int
	PrototypeID  string
	Domain       string
	Mode         string
	TechWaveMult float64
	PatentCount  int
}

type commercializePrototypeHandler struct{ eng *Engine }

func (h *commercializePrototypeHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CommercializePrototypePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot commercialize while incarcerated"}
	}
	mode := p.Mode
	if mode == "" {
		mode = modern.ProtoCommercialLicense
	}
	if mode != modern.ProtoCommercialLicense && mode != modern.ProtoCommercialProductLaunch {
		return ActionPlan{}, fmt.Errorf("%w: invalid commercialization mode %q", ErrInvalidCommand, mode)
	}
	idx := -1
	for i := range pc.Prototypes {
		if (p.PrototypeID != "" && pc.Prototypes[i].ID == p.PrototypeID) ||
			(p.PrototypeID == "" && pc.Prototypes[i].Stage == modern.ProtoStageReady) {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "no ready prototype found"}
	}
	pr := pc.Prototypes[idx]
	if pr.Stage != modern.ProtoStageReady {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "prototype is not ready for commercialization"}
	}
	waveBoost := modern.ActiveTechWaveBoostForSector(state, h.eng.Components, pr.SectorID)
	estUpfront, estMonthly := modern.ComputePrototypeCommercialReturn(pr, mode, waveBoost, len(pc.Patents), 0.55)
	poolID := h.eng.CapPoolID
	if poolID == 0 {
		poolID = cc.HouseholdPoolID
	}
	return ActionPlan{
		CommandType: CmdCommercializePrototype,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.cmd.commercialize_prototype", map[string]kernel.ParamValue{"Domain": kernel.RefParam(kernel.NewTextRef("modern.inventor.domain."+pr.Domain, nil))}),
				Before: pr.Stage,
				After:  modern.ProtoStageCommercialized,
				Delta:  fmt.Sprintf("~%s + %s/m", formatMoneyShort(estUpfront, state.ReserveCurrency()), formatMoneyShort(estMonthly, state.ReserveCurrency())),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: false, BaseRate: 0.70, FinalOdds: 0.70},
		InternalData: commercializePrototypePlan{
			ActorID:      actor.ID,
			PoolID:       poolID,
			Currency:     cc.Currency,
			PrototypeIdx: idx,
			PrototypeID:  pr.ID,
			Domain:       pr.Domain,
			Mode:         mode,
			TechWaveMult: waveBoost,
			PatentCount:  len(pc.Patents),
		},
	}, nil
}

func (h *commercializePrototypeHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(commercializePrototypePlan)
	if !ok {
		return fmt.Errorf("%w: invalid commercialize_prototype plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC || p.PrototypeIdx < 0 || p.PrototypeIdx >= len(pc.Prototypes) {
		return fmt.Errorf("%w: prototype missing", ErrInvalidCommand)
	}
	pr := &pc.Prototypes[p.PrototypeIdx]
	if pr.Stage != modern.ProtoStageReady {
		return fmt.Errorf("%w: prototype not ready", ErrInvalidCommand)
	}
	rng := kernel.SplitRNG(ws.Seed, "inventor_commercialize", p.ActorID, ws.Clock.Tick+kernel.Tick(p.PrototypeIdx*19))
	u := rng.Float64()
	upfrontUSD, monthlyUSD := modern.ComputePrototypeCommercialReturn(*pr, p.Mode, p.TechWaveMult, p.PatentCount, u)
	localUpfront := convertUSDToLocalAmount(ws, upfrontUSD, p.Currency)
	if localUpfront > 0 && p.PoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.PoolID, p.ActorID, p.Currency, localUpfront, "inventor:commercial_upfront", true); err != nil {
			return err
		}
	}
	pr.Stage = modern.ProtoStageCommercialized
	pr.CommercialMode = p.Mode
	pr.MonthlyRoyaltyUSD = monthlyUSD
	pr.LifetimeRevenueUSD += upfrontUSD
	pr.CommercializedTick = ws.Clock.Tick
	actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]+4.0, -100, 100)
	if u > 0.90 {
		modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
			ID:       fmt.Sprintf("inventor:%s:%d", pr.Domain, ws.Clock.Tick),
			Kind:     modern.AnchorKindCareer,
			Tick:     ws.Clock.Tick,
			AgeYears: pc.AgeYears,
			CityID:   pc.ResidenceCityID,
			Tag:      "inventor_breakthrough_" + pr.Domain,
			Weight:   8,
		})
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.prototype_commercialized", map[string]kernel.ParamValue{
		"Domain": kernel.RefParam(kernel.NewTextRef("modern.inventor.domain."+pr.Domain, nil)),
		"Amount": kernel.MoneyValParam(localUpfront, p.Currency),
	}), nil)
	return nil
}

// --- B3 Commands: Pro & Combat Sports Career Loop ---

type ScheduleBoutOrSeasonPayload struct {
	DisciplineID string `json:"discipline_id,omitempty"`
	LeagueID     string `json:"league_id,omitempty"`
	TitleBout    bool   `json:"title_bout,omitempty"`
}

type scheduleBoutPlan struct {
	ActorID      kernel.EntityID
	PoolID       kernel.EntityID
	HHPoolID     kernel.EntityID
	Currency     kernel.ResourceID
	CampFeeLocal kernel.Amount
	Spec         modern.SportsDisciplineSpec
	LeagueID     string
	IsTitleBout  bool
	WinOdds      float64
	EstWinPurse  kernel.Amount
	EstLossPurse kernel.Amount
}

type scheduleBoutOrSeasonHandler struct{ eng *Engine }

func (h *scheduleBoutOrSeasonHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ScheduleBoutOrSeasonPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	discID := p.DisciplineID
	if discID == "" && pc.SportsProfile != nil && pc.SportsProfile.DisciplineID != "" {
		discID = pc.SportsProfile.DisciplineID
	}
	if discID == "" {
		discID = modern.SportDisciplineCombatMMA
	}
	spec, ok := modern.LookupSportsDiscipline(discID)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown sports discipline %q", ErrInvalidCommand, discID)
	}
	minAge := 18
	if discID == modern.SportDisciplineFigureSkating || discID == modern.SportDisciplineSwimming {
		minAge = 16
	}
	if pc.AgeYears < minAge || pc.AgeYears > 42 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: minAge,
			Detail: fmt.Sprintf("pro sports competition requires age %d-42", minAge),
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot compete while incarcerated"}
	}
	if pc.SportsProfile != nil && pc.SportsProfile.Retired {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "already retired from active sports competition"}
	}
	if pc.SportsProfile != nil {
		if pc.SportsProfile.SuspendedUntilTick > state.Clock.Tick {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusBlocked,
				Detail: "athlete is under medical or anti-doping suspension",
			}
		}
		if pc.SportsProfile.NextEventReadyTick > state.Clock.Tick {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusBlocked,
				Detail: "recovery cooldown active before next bout or season",
			}
		}
	}
	if (pc.SportsProfile == nil || !pc.SportsProfile.Active) && modern.ExceedsPhysicalBWCeiling(pc.BandwidthUsed, pc.BandwidthCap, modern.SportsActiveBWCost) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "exceeds physical bandwidth ceiling"}
	}
	campLocal := convertUSDToLocalAmount(state, spec.CampFeeUSD, cc.Currency)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	if bal < campLocal {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: campLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for training camp & entry fee",
		}
	}
	curRank := 65
	curWear := 0.0
	leagueID := p.LeagueID
	if pc.SportsProfile != nil {
		if pc.SportsProfile.DivisionRank > 0 {
			curRank = pc.SportsProfile.DivisionRank
		}
		curWear = pc.SportsProfile.PeakWear
		if leagueID == "" {
			leagueID = pc.SportsProfile.LeagueID
		}
	}
	if leagueID == "" {
		leagueID = modern.LeagueForDivisionRank(curRank, spec.DefaultLeagueID)
	}
	isTitle := p.TitleBout && curRank <= 5
	phys := float64(pc.Innate.Normalized().Physique)
	health := actor.BaseStats["core:stat:health"]
	rep := actor.BaseStats["core:stat:reputation"]
	winOdds := modern.ComputeSportsBoutWinOdds(pc.AgeYears, phys, health, curWear, curRank, isTitle)
	if spec.ID == modern.SportDisciplineFigureSkating {
		peakFS := modern.ComputeAthleticPeakFactorForDiscipline(spec.ID, pc.AgeYears, phys, curWear)
		winOdds = clampFloat(0.44+(peakFS-0.85)*0.55, 0.12, 0.86)
	}
	estWin := modern.ComputeSportsPurseUSD(spec.ID, curRank, true, isTitle, rep)
	estLoss := modern.ComputeSportsPurseUSD(spec.ID, curRank, false, isTitle, rep)
	if modern.IsMartialArtDiscipline(spec.ID) {
		regMult := modern.MartialArtRegionalPrestigeMult(spec.ID, cc.ISO3)
		estWin = kernel.Amount(math.Round(float64(estWin) * regMult))
		estLoss = kernel.Amount(math.Round(float64(estLoss) * regMult))
	}
	poolID := h.eng.CapPoolID
	if poolID == 0 {
		poolID = cc.HouseholdPoolID
	}
	return ActionPlan{
		CommandType: CmdScheduleBoutOrSeason,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.cmd.schedule_bout_or_season", map[string]kernel.ParamValue{"Discipline": kernel.RefParam(kernel.NewTextRef("modern.sports.discipline."+spec.ID, nil))}),
				Before: formatMoneyShort(bal, cc.Currency),
				After:  formatMoneyShort(bal-campLocal, cc.Currency),
				Delta:  "-" + formatMoneyShort(campLocal, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{
			Deterministic: false,
			BaseRate:      winOdds,
			FinalOdds:     winOdds,
		},
		OnSuccess: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.sports.purse_label", nil),
				Before: fmt.Sprintf("#%d", curRank),
				After:  fmt.Sprintf("#%d", max(1, curRank-8)),
				Delta:  "+" + formatMoneyShort(estWin, state.ReserveCurrency()),
			},
		},
		OnFailure: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.sports.purse_label", nil),
				Before: fmt.Sprintf("#%d", curRank),
				After:  fmt.Sprintf("#%d", min(100, curRank+5)),
				Delta:  "+" + formatMoneyShort(estLoss, state.ReserveCurrency()),
			},
		},
		InternalData: scheduleBoutPlan{
			ActorID:      actor.ID,
			PoolID:       poolID,
			HHPoolID:     cc.HouseholdPoolID,
			Currency:     cc.Currency,
			CampFeeLocal: campLocal,
			Spec:         spec,
			LeagueID:     leagueID,
			IsTitleBout:  isTitle,
			WinOdds:      winOdds,
			EstWinPurse:  estWin,
			EstLossPurse: estLoss,
		},
	}, nil
}

func (h *scheduleBoutOrSeasonHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(scheduleBoutPlan)
	if !ok {
		return fmt.Errorf("%w: invalid schedule_bout_or_season plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if p.CampFeeLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.CampFeeLocal, "sports:camp_fee", false); err != nil {
			return err
		}
	}
	if pc.SportsProfile == nil {
		pc.SportsProfile = &modern.SportsCareerState{
			Active:       true,
			LeagueID:     p.LeagueID,
			DisciplineID: p.Spec.ID,
			DivisionRank: 65,
		}
	}
	sp := pc.SportsProfile
	sp.Active = true
	sp.DisciplineID = p.Spec.ID
	sp.NextEventReadyTick = ws.Clock.Tick + kernel.Tick(p.Spec.CooldownMonths)

	rng := kernel.SplitRNG(ws.Seed, "sports:bout", p.ActorID, ws.Clock.Tick)
	won := rng.Float64() < p.WinOdds
	purseUSD := p.EstLossPurse
	if won {
		purseUSD = p.EstWinPurse
		sp.Wins++
		step := 8
		if sp.DivisionRank <= 15 {
			step = 4
		}
		if p.IsTitleBout {
			sp.DivisionRank = 1
			sp.ChampionshipTitles++
			actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]+9.0, -100, 100)
			if sp.ChampionshipTitles == 1 {
				modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
					ID:       fmt.Sprintf("sports_title:%s:%d", sp.DisciplineID, ws.Clock.Tick),
					Kind:     modern.AnchorKindCareer,
					Tick:     ws.Clock.Tick,
					AgeYears: pc.AgeYears,
					CityID:   pc.ResidenceCityID,
					Tag:      "sports_champion_" + sp.DisciplineID,
					Weight:   9,
				})
			}
		} else {
			sp.DivisionRank = max(2, sp.DivisionRank-step)
			actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]+3.5, -100, 100)
		}
	} else {
		sp.Losses++
		sp.DivisionRank = min(100, sp.DivisionRank+5)
		actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]+4.0, 0, 100)
	}
	sp.LeagueID = modern.LeagueForDivisionRank(sp.DivisionRank, p.Spec.DefaultLeagueID)
	if modern.IsMartialArtDiscipline(sp.DisciplineID) {
		sp.MartialArtDiscipline = sp.DisciplineID
		if won && sp.BeltDanGrade < 10 {
			sp.BeltDanGrade++
		}
	}

	// SFC Purse payout from clearing pool -> actor.
	localPurse := convertUSDToLocalAmount(ws, purseUSD, p.Currency)
	if localPurse > 0 && p.PoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.PoolID, p.ActorID, p.Currency, localPurse, "sports:purse", true); err != nil {
			return err
		}
		sp.LifetimePurseUSD += purseUSD
	}

	// Physical wear, concussion/injury suspension, and anti-doping screening gates.
	wearAdd := p.Spec.WearPerEvent
	if pc.AgeYears >= 30 {
		wearAdd *= 1.0 + float64(pc.AgeYears-29)*0.12
	}
	sp.PeakWear = kernel.Clamp(sp.PeakWear+wearAdd, 0, 100)
	injProb := p.Spec.BaseInjuryProb + sp.PeakWear*0.0025
	if rng.Float64() < injProb {
		sp.SuspendedUntilTick = ws.Clock.Tick + 6
		sp.SuspensionReason = modern.SportSuspendMedical
		actor.BaseStats["core:stat:health"] = kernel.Clamp(actor.BaseStats["core:stat:health"]-6.0, 0, 100)
	} else if rng.Float64() < 0.025 {
		// Random anti-doping adverse analytical finding / compliance suspension.
		sp.SuspendedUntilTick = ws.Clock.Tick + 12
		sp.SuspensionReason = modern.SportSuspendAntiDoping
		sp.EndorsementTier = modern.SportEndorseNone
		sp.EndorsementMonthlyUSD = 0
		sp.EndorsementUntilTick = 0
		actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]-12.0, -100, 100)
	}

	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	chronKey := "modern.chron.sports_bout_loss"
	if won {
		chronKey = "modern.chron.sports_bout_win"
	}
	ctx.RecordChronicle("career", kernel.NewTextRef(chronKey, map[string]kernel.ParamValue{
		"Discipline": kernel.RefParam(kernel.NewTextRef("modern.sports.discipline."+sp.DisciplineID, nil)),
		"Amount":     kernel.MoneyValParam(localPurse, p.Currency),
		"Rank":       kernel.IntParam(int64(sp.DivisionRank)),
	}), nil)
	return nil
}

// --- SignSportsEndorsement ---

type SignSportsEndorsementPayload struct{}

type signSportsEndorsementPlan struct {
	ActorID    kernel.EntityID
	Tier       string
	MonthlyUSD kernel.Amount
	DurationMo int
}

type signSportsEndorsementHandler struct{ eng *Engine }

func (h *signSportsEndorsementHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.SportsProfile == nil || !pc.SportsProfile.Active || pc.SportsProfile.Retired {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "requires an active pro sports profile"}
	}
	if pc.SportsProfile.SuspendedUntilTick > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "endorsements blocked during suspension"}
	}
	tier, monthlyUSD, dur := modern.ComputeSportsEndorsementOffer(pc.SportsProfile, actor.BaseStats["core:stat:reputation"], state.Clock.Tick)
	if tier == modern.SportEndorseNone || monthlyUSD <= 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "higher division ranking or wins required for endorsement offers"}
	}
	return ActionPlan{
		CommandType: CmdSignSportsEndorsement,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.cmd.sign_sports_endorsement", nil),
				Before: formatMoneyShort(pc.SportsProfile.EndorsementMonthlyUSD, state.ReserveCurrency()) + "/m",
				After:  formatMoneyShort(monthlyUSD, state.ReserveCurrency()) + "/m",
				Delta:  fmt.Sprintf("%s (%dm)", tier, dur),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1, FinalOdds: 1},
		InternalData: signSportsEndorsementPlan{
			ActorID:    actor.ID,
			Tier:       tier,
			MonthlyUSD: monthlyUSD,
			DurationMo: dur,
		},
	}, nil
}

func (h *signSportsEndorsementHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(signSportsEndorsementPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sign_sports_endorsement plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC || pc.SportsProfile == nil {
		return fmt.Errorf("%w: missing sports profile", ErrInvalidCommand)
	}
	pc.SportsProfile.EndorsementTier = p.Tier
	pc.SportsProfile.EndorsementMonthlyUSD = p.MonthlyUSD
	pc.SportsProfile.EndorsementUntilTick = ws.Clock.Tick + kernel.Tick(p.DurationMo)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.sports_endorsement_signed", map[string]kernel.ParamValue{
		"Tier":   kernel.RefParam(kernel.NewTextRef("modern.sports.endorse."+p.Tier, nil)),
		"Amount": kernel.MoneyValParam(p.MonthlyUSD, ws.ReserveCurrency()),
	}), nil)
	return nil
}

// --- RetireFromSport (Transition to Coach or Commentator) ---

type RetireFromSportPayload struct {
	TransitionRole string `json:"transition_role,omitempty"` // coach | commentator
}

type retireFromSportPlan struct {
	ActorID        kernel.EntityID
	PoolID         kernel.EntityID
	Currency       kernel.ResourceID
	TransitionRole string
	HonorariumUSD  kernel.Amount
	HonorariumLoc  kernel.Amount
}

type retireFromSportHandler struct{ eng *Engine }

func (h *retireFromSportHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RetireFromSportPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.SportsProfile == nil || !pc.SportsProfile.Active || pc.SportsProfile.Retired {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "no active sports career to retire from"}
	}
	role := p.TransitionRole
	if role == "" {
		role = modern.SportPostRoleCoach
	}
	if role != modern.SportPostRoleCoach && role != modern.SportPostRoleCommentator {
		return ActionPlan{}, fmt.Errorf("%w: invalid transition_role %q", ErrInvalidCommand, role)
	}
	honorUSD := kernel.Amount(300_000 + int64(pc.SportsProfile.ChampionshipTitles)*500_000 + int64(pc.SportsProfile.Wins)*40_000)
	if honorUSD > 3_500_000 {
		honorUSD = 3_500_000
	}
	honorLoc := convertUSDToLocalAmount(state, honorUSD, cc.Currency)
	poolID := h.eng.CapPoolID
	if poolID == 0 {
		poolID = cc.HouseholdPoolID
	}
	return ActionPlan{
		CommandType: CmdRetireFromSport,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.cmd.retire_from_sport", nil),
				Before: pc.SportsProfile.DisciplineID,
				After:  role,
				Delta:  "+" + formatMoneyShort(honorLoc, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1, FinalOdds: 1},
		InternalData: retireFromSportPlan{
			ActorID:        actor.ID,
			PoolID:         poolID,
			Currency:       cc.Currency,
			TransitionRole: role,
			HonorariumUSD:  honorUSD,
			HonorariumLoc:  honorLoc,
		},
	}, nil
}

func (h *retireFromSportHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(retireFromSportPlan)
	if !ok {
		return fmt.Errorf("%w: invalid retire_from_sport plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC || pc.SportsProfile == nil {
		return fmt.Errorf("%w: missing sports profile", ErrInvalidCommand)
	}
	if p.HonorariumLoc > 0 && p.PoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.PoolID, p.ActorID, p.Currency, p.HonorariumLoc, "sports:retirement_transition", true); err != nil {
			return err
		}
	}
	pc.SportsProfile.Active = false
	pc.SportsProfile.Retired = true
	pc.SportsProfile.PostCareerRole = p.TransitionRole
	pc.SportsProfile.EndorsementTier = modern.SportEndorseNone
	pc.SportsProfile.EndorsementMonthlyUSD = 0
	pc.SportsProfile.EndorsementUntilTick = 0
	if p.TransitionRole == modern.SportPostRoleCommentator {
		actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]+6.0, -100, 100)
	} else {
		// Coach transition unlocks coaching credibility on Job Board.
		if !slices.Contains(pc.JobBoardDefIDs, "club_head_coach") {
			pc.JobBoardDefIDs = append(pc.JobBoardDefIDs, "club_head_coach")
		}
		actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]+4.0, -100, 100)
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.sports_retired", map[string]kernel.ParamValue{
		"Role": kernel.RefParam(kernel.NewTextRef("modern.sports.post_role."+p.TransitionRole, nil)),
	}), nil)
	return nil
}

// --- Interrupt Handlers for B1: Hospitality Inspection, Food Critic & Retirement Business Disposition ---

func (e *Engine) resolveV2120BusinessInterrupt(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return
	}
	bizEnt := ws.Entities.Get(intr.TargetID)
	if bizEnt == nil || !bizEnt.Alive {
		return
	}
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, e.Components, modern.CompFirm)
	if !okF {
		return
	}
	_, cc, scaledWage := e.resolveBusinessGeo(ws, fc.CityID)

	switch intr.StoryletID {
	case modern.StoryletHospitalityInspection:
		ops := modern.NormalizeHospitalityOps(fc.HospitalityOps)
		if choiceID == "deep_sanitize" {
			cost := max(intr.Amount, scaledWage/4)
			pay := min(cost, ws.Ledger.Balance(bizEnt.ID, fc.Currency))
			if pay > 0 && cc.HouseholdPoolID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, bizEnt.ID, cc.HouseholdPoolID, fc.Currency, pay, "business:hygiene_remediation", false)
			}
			ops.HygieneScore = kernel.Clamp(ops.HygieneScore+14.0, 0, 100)
			ops.ReputationScore = kernel.Clamp(ops.ReputationScore+3.0, 0, 100)
		} else {
			// Choices[0] ("standard_audit"): passes cleanly if HygieneScore >= 75, else SFC fine to Treasury.
			if ops.HygieneScore >= 75 {
				ops.ReputationScore = kernel.Clamp(ops.ReputationScore+4.0, 0, 100)
			} else {
				fine := min(intr.Amount, ws.Ledger.Balance(bizEnt.ID, fc.Currency))
				if fine > 0 && cc.TreasuryID != 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, bizEnt.ID, cc.TreasuryID, fc.Currency, fine, "business:hygiene_fine", false)
				}
				ops.ReputationScore = kernel.Clamp(ops.ReputationScore-6.0, 0, 100)
			}
		}
		fc.HospitalityOps = &ops
		_ = kernel.SetComponent(bizEnt, e.Components, modern.CompFirm, fc)
		ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.hosp_inspection_done", map[string]kernel.ParamValue{
			"Firm":    kernel.EntityParam(bizEnt.ID),
			"Hygiene": kernel.IntParam(int64(math.Round(ops.HygieneScore))),
		}), nil)

	case modern.StoryletHospitalityFoodCritic:
		ops := modern.NormalizeHospitalityOps(fc.HospitalityOps)
		scoreBoost := 0.0
		if choiceID == "chef_tasting" {
			cost := min(intr.Amount, ws.Ledger.Balance(bizEnt.ID, fc.Currency))
			if cost > 0 && cc.HouseholdPoolID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, bizEnt.ID, cc.HouseholdPoolID, fc.Currency, cost, "business:critic_tasting", false)
				scoreBoost = 10.0
			}
		}
		criticScore := ops.HygieneScore*0.45 + ops.ReputationScore*0.45 + scoreBoost
		if ops.MenuTier == modern.MenuTierFineDining {
			criticScore += 6.0
		}
		if criticScore >= 78.0 && ops.StarRating < 3 {
			ops.StarRating++
			ops.ReputationScore = kernel.Clamp(ops.ReputationScore+10.0, 0, 100)
			actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]+4.0, -100, 100)
		} else if criticScore >= 60.0 {
			ops.ReputationScore = kernel.Clamp(ops.ReputationScore+4.0, 0, 100)
		} else {
			ops.ReputationScore = kernel.Clamp(ops.ReputationScore-5.0, 0, 100)
		}
		fc.HospitalityOps = &ops
		_ = kernel.SetComponent(bizEnt, e.Components, modern.CompFirm, fc)
		ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.hosp_critic_done", map[string]kernel.ParamValue{
			"Firm":  kernel.EntityParam(bizEnt.ID),
			"Stars": kernel.IntParam(int64(ops.StarRating)),
		}), nil)

	case modern.StoryletRetireBizDisposition:
		switch choiceID {
		case "sell_equity":
			bizCash := ws.Ledger.Balance(bizEnt.ID, fc.Currency)
			payout := modern.ComputeOwnerFirmEquityValue(fc, bizCash, actor.ID, ws.Clock.Tick)
			poolID := e.CapPoolID
			if poolID == 0 {
				poolID = cc.HouseholdPoolID
			}
			if bizCash > 0 && poolID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, bizEnt.ID, poolID, fc.Currency, bizCash, "business:retire_sell_sweep", false)
			}
			if payout > 0 && poolID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, poolID, actor.ID, fc.Currency, payout, "business:retire_sell_proceeds", true)
			}
			for _, c := range ws.Contracts.ActiveOutflows() {
				if c.Payer == bizEnt.ID {
					c.Active = false
				}
			}
			ws.Contracts.RebuildIndexes()
			bizEnt.Alive = false
			ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.retire_biz_sold", map[string]kernel.ParamValue{
				"Firm":   kernel.EntityParam(bizEnt.ID),
				"Amount": kernel.MoneyValParam(payout, fc.Currency),
			}), nil)
		case "handover_heir":
			heirID := fc.HeirGMID
			if heirID == 0 {
				for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
					if ch := ws.Entities.Get(edge.To); ch != nil && ch.Alive {
						if cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](ch, e.Components, modern.CompPerson); okC && cpc.AgeYears >= 18 {
							heirID = ch.ID
							break
						}
					}
				}
			}
			fc.HasGM = true
			if heirID != 0 {
				fc.HeirGMID = heirID
				fc.HandoverBonusUntil = ws.Clock.Tick + 36
			}
			_ = kernel.SetComponent(bizEnt, e.Components, modern.CompFirm, fc)
			ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.retire_biz_handover", map[string]kernel.ParamValue{
				"Firm": kernel.EntityParam(bizEnt.ID),
			}), nil)
		default: // "keep_passive_gm" (Choices[0], always free & unblocked)
			fc.HasGM = true
			_ = kernel.SetComponent(bizEnt, e.Components, modern.CompFirm, fc)
			ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.retire_biz_passive_gm", map[string]kernel.ParamValue{
				"Firm": kernel.EntityParam(bizEnt.ID),
			}), nil)
		}
	}
}

func (e *Engine) bestActiveTechWaveForSector(state *kernel.WorldState, sectorID string) string {
	if state == nil {
		return ""
	}
	for _, id := range state.Entities.ByKind(kernel.KindPool) {
		ent := state.Entities.Get(id)
		if ent == nil || !ent.Alive || !modern.IsCanonicalPoolDefID(ent.DefID, "techwaves") {
			continue
		}
		tw, ok, _ := kernel.GetComponent[modern.TechWavesComponent](ent, e.Components, modern.CompTechWaves)
		if !ok {
			continue
		}
		for _, w := range tw.Waves {
			if w.Phase != modern.WavePhaseDormant && (w.BoostSectorID == sectorID || w.BoostSectorID == "tech") {
				return w.ID
			}
		}
	}
	return ""
}

// --- Read-Only Projections for Inventor's Lab (B2) & Pro/Combat Sports (B3) ---

type PrototypeRowView struct {
	ID                 string        `json:"id"`
	Domain             string        `json:"domain"`
	DomainLabel        string        `json:"domain_label"`
	SectorID           string        `json:"sector_id"`
	TechWaveID         string        `json:"tech_wave_id,omitempty"`
	Stage              string        `json:"stage"`
	StageLabel         string        `json:"stage_label"`
	BudgetUSD          kernel.Amount `json:"budget_usd"`
	MonthsDone         int           `json:"months_done"`
	MonthsTotal        int           `json:"months_total"`
	QualityScore       float64       `json:"quality_score"`
	PatentLinked       bool          `json:"patent_linked"`
	CommercialMode     string        `json:"commercial_mode,omitempty"`
	MonthlyRoyaltyUSD  kernel.Amount `json:"monthly_royalty_usd"`
	LifetimeRevenueUSD kernel.Amount `json:"lifetime_revenue_usd"`
	CanCommercialize   bool          `json:"can_commercialize"`
}

type PrototypeOptionView struct {
	Domain        string        `json:"domain"`
	Label         string        `json:"label"`
	SectorID      string        `json:"sector_id"`
	MinBudgetUSD  kernel.Amount `json:"min_budget_usd"`
	MaxBudgetUSD  kernel.Amount `json:"max_budget_usd"`
	Months        int           `json:"months"`
	MinEducation  float64       `json:"min_education"`
	BandwidthCost int           `json:"bandwidth_cost"`
	CanStart      bool          `json:"can_start"`
}

type InventorLabView struct {
	Unlocked          bool                  `json:"unlocked"`
	ActiveBandwidth   int                   `json:"active_bandwidth"`
	ActiveCount       int                   `json:"active_count"`
	TotalCount        int                   `json:"total_count"`
	MaxPrototypes     int                   `json:"max_prototypes"`
	PatentsCount      int                   `json:"patents_count"`
	MonthlyRoyaltyUSD kernel.Amount         `json:"monthly_royalty_usd"`
	TotalRevenueUSD   kernel.Amount         `json:"total_revenue_usd"`
	Prototypes        []PrototypeRowView    `json:"prototypes"`
	Options           []PrototypeOptionView `json:"options"`
}

func (e *Engine) QueryInventorLab(lang string) InventorLabView {
	if lang != "ru" {
		lang = "en"
	}
	v := InventorLabView{MaxPrototypes: modern.MaxPrototypes}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return v
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return v
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !okPC {
		return v
	}
	v.Unlocked = pc.AgeYears >= 18 && pc.LegalStatus != modern.LegalStatusIncarcerated
	v.ActiveBandwidth = modern.ActiveInventorBandwidth(pc.Prototypes)
	v.ActiveCount = modern.ActivePrototypeCount(pc.Prototypes)
	v.TotalCount = len(pc.Prototypes)
	v.PatentsCount = len(pc.Patents)
	for _, pr := range pc.Prototypes {
		v.MonthlyRoyaltyUSD += pr.MonthlyRoyaltyUSD
		v.TotalRevenueUSD += pr.LifetimeRevenueUSD
		v.Prototypes = append(v.Prototypes, PrototypeRowView{
			ID:                 pr.ID,
			Domain:             pr.Domain,
			DomainLabel:        e.RenderTextRef(lang, kernel.NewTextRef("modern.inventor.domain."+pr.Domain, nil)),
			SectorID:           pr.SectorID,
			TechWaveID:         pr.TechWaveID,
			Stage:              pr.Stage,
			StageLabel:         e.RenderTextRef(lang, kernel.NewTextRef("modern.inventor.stage."+pr.Stage, nil)),
			BudgetUSD:          pr.BudgetUSD,
			MonthsDone:         pr.MonthsDone,
			MonthsTotal:        pr.MonthsTotal,
			QualityScore:       pr.QualityScore,
			PatentLinked:       pr.PatentLinked,
			CommercialMode:     pr.CommercialMode,
			MonthlyRoyaltyUSD:  pr.MonthlyRoyaltyUSD,
			LifetimeRevenueUSD: pr.LifetimeRevenueUSD,
			CanCommercialize:   v.Unlocked && pr.Stage == modern.ProtoStageReady,
		})
	}
	edu := actor.BaseStats["core:stat:education"]
	liquidUSD := modern.ComputeLiquidUSD(ws, actor.ID)
	for _, spec := range modern.CanonicalPrototypeDomains() {
		v.Options = append(v.Options, PrototypeOptionView{
			Domain:        spec.Domain,
			Label:         e.RenderTextRef(lang, kernel.NewTextRef("modern.inventor.domain."+spec.Domain, nil)),
			SectorID:      spec.SectorID,
			MinBudgetUSD:  spec.MinBudgetUSD,
			MaxBudgetUSD:  spec.MaxBudgetUSD,
			Months:        spec.Months,
			MinEducation:  spec.MinEducation,
			BandwidthCost: spec.BandwidthCost,
			CanStart: v.Unlocked && edu >= spec.MinEducation &&
				v.TotalCount < modern.MaxPrototypes &&
				v.ActiveCount < modern.MaxActivePrototypes &&
				liquidUSD >= spec.MinBudgetUSD,
		})
	}
	return v
}

type SportsDisciplineOptionView struct {
	ID         string        `json:"id"`
	Label      string        `json:"label"`
	CampFeeUSD kernel.Amount `json:"camp_fee_usd"`
	IsCombat   bool          `json:"is_combat"`
}

type SportsCareerView struct {
	Unlocked               bool                         `json:"unlocked"`
	Active                 bool                         `json:"active"`
	Retired                bool                         `json:"retired"`
	LeagueID               string                       `json:"league_id"`
	LeagueLabel            string                       `json:"league_label"`
	DisciplineID           string                       `json:"discipline_id"`
	DisciplineLabel        string                       `json:"discipline_label"`
	DivisionRank           int                          `json:"division_rank"`
	Wins                   int                          `json:"wins"`
	Losses                 int                          `json:"losses"`
	ChampionshipTitles     int                          `json:"championship_titles"`
	PeakWear               float64                      `json:"peak_wear"`
	AthleticPeakFactor     float64                      `json:"athletic_peak_factor"`
	Suspended              bool                         `json:"suspended"`
	SuspensionReason       string                       `json:"suspension_reason"`
	SuspensionMonthsLeft   int                          `json:"suspension_months_left"`
	CooldownMonthsLeft     int                          `json:"cooldown_months_left"`
	EndorsementTier        string                       `json:"endorsement_tier"`
	EndorsementLabel       string                       `json:"endorsement_label"`
	EndorsementMonthlyUSD  kernel.Amount                `json:"endorsement_monthly_usd"`
	LifetimePurseUSD       kernel.Amount                `json:"lifetime_purse_usd"`
	PostCareerRole         string                       `json:"post_career_role"`
	PostCareerRoleLabel    string                       `json:"post_career_role_label"`
	CanCompete             bool                         `json:"can_compete"`
	CanTitleBout           bool                         `json:"can_title_bout"`
	CanSignEndorsement     bool                         `json:"can_sign_endorsement"`
	NextEndorsementMonthly kernel.Amount                `json:"next_endorsement_monthly"`
	Disciplines            []SportsDisciplineOptionView `json:"disciplines"`

	// v2.21.0 Wave L: Regional Pro Team Leagues, Martial Arts Belt/Dan, Olympics/Paralympics, Go/Chess & Fandom.
	ProTeamLeagueID          string                    `json:"pro_team_league_id,omitempty"`
	ProTeamLeagueLabel       string                    `json:"pro_team_league_label,omitempty"`
	TeamClubID               string                    `json:"team_club_id,omitempty"`
	ContractYearsLeft        int                       `json:"contract_years_left,omitempty"`
	ContractAnnualUSD        kernel.Amount             `json:"contract_annual_usd,omitempty"`
	PyramidTier              int                       `json:"pyramid_tier,omitempty"`
	PlayoffRuns              int                       `json:"playoff_runs,omitempty"`
	FranchiseLegend          bool                      `json:"franchise_legend,omitempty"`
	MartialArtDiscipline     string                    `json:"martial_art_discipline,omitempty"`
	BeltDanGrade             int                       `json:"belt_dan_grade,omitempty"`
	BeltDanLabel             string                    `json:"belt_dan_label,omitempty"`
	OlympicGold              int                       `json:"olympic_gold,omitempty"`
	OlympicSilver            int                       `json:"olympic_silver,omitempty"`
	OlympicBronze            int                       `json:"olympic_bronze,omitempty"`
	ParalympicMedals         int                       `json:"paralympic_medals,omitempty"`
	OlympicPensionPoints     int                       `json:"olympic_pension_points,omitempty"`
	OlympicPensionMonthlyUSD kernel.Amount             `json:"olympic_pension_monthly_usd,omitempty"`
	CanCompeteOlympics       bool                      `json:"can_compete_olympics"`
	ProLeagues               []ProTeamLeagueOptionView `json:"pro_leagues,omitempty"`
	BoardGames               *BoardGamesView           `json:"board_games,omitempty"`
	FavoriteClub             *FavoriteClubView         `json:"favorite_club,omitempty"`
}

func (e *Engine) QuerySportsCareer(lang string) SportsCareerView {
	if lang != "ru" {
		lang = "en"
	}
	v := SportsCareerView{}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return v
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return v
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !okPC {
		return v
	}
	v.Unlocked = pc.AgeYears >= 18 && pc.AgeYears <= 42 && pc.LegalStatus != modern.LegalStatusIncarcerated
	phys := float64(pc.Innate.Normalized().Physique)
	wear := 0.0
	if pc.SportsProfile != nil {
		sp := pc.SportsProfile
		v.Active = sp.Active
		v.Retired = sp.Retired
		v.LeagueID = sp.LeagueID
		if sp.LeagueID != "" {
			v.LeagueLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.sports.league."+sp.LeagueID, nil))
		}
		v.DisciplineID = sp.DisciplineID
		if sp.DisciplineID != "" {
			v.DisciplineLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.sports.discipline."+sp.DisciplineID, nil))
		}
		v.DivisionRank = sp.DivisionRank
		v.Wins = sp.Wins
		v.Losses = sp.Losses
		v.ChampionshipTitles = sp.ChampionshipTitles
		v.PeakWear = sp.PeakWear
		wear = sp.PeakWear
		if sp.SuspendedUntilTick > ws.Clock.Tick {
			v.Suspended = true
			v.SuspensionReason = sp.SuspensionReason
			v.SuspensionMonthsLeft = int(sp.SuspendedUntilTick - ws.Clock.Tick)
		}
		if sp.NextEventReadyTick > ws.Clock.Tick {
			v.CooldownMonthsLeft = int(sp.NextEventReadyTick - ws.Clock.Tick)
		}
		v.EndorsementTier = sp.EndorsementTier
		if sp.EndorsementTier != "" && sp.EndorsementTier != modern.SportEndorseNone {
			v.EndorsementLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.sports.endorse."+sp.EndorsementTier, nil))
		}
		v.EndorsementMonthlyUSD = sp.EndorsementMonthlyUSD
		v.LifetimePurseUSD = sp.LifetimePurseUSD
		v.PostCareerRole = sp.PostCareerRole
		if sp.PostCareerRole != "" {
			v.PostCareerRoleLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.sports.post_role."+sp.PostCareerRole, nil))
		}
		eTier, eMonthly, _ := modern.ComputeSportsEndorsementOffer(sp, actor.BaseStats["core:stat:reputation"], ws.Clock.Tick)
		v.CanSignEndorsement = eTier != modern.SportEndorseNone && eMonthly > sp.EndorsementMonthlyUSD
		v.NextEndorsementMonthly = eMonthly
		v.CanTitleBout = v.Active && !v.Retired && !v.Suspended && v.CooldownMonthsLeft == 0 && sp.DivisionRank > 0 && sp.DivisionRank <= 5
		v.ProTeamLeagueID = sp.ProTeamLeagueID
		if sp.ProTeamLeagueID != "" {
			v.ProTeamLeagueLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.sports.pro_league."+sp.ProTeamLeagueID, nil))
		}
		v.TeamClubID = sp.TeamClubID
		v.ContractYearsLeft = sp.ContractYearsLeft
		v.ContractAnnualUSD = sp.ContractAnnualUSD
		v.PyramidTier = sp.PyramidTier
		v.PlayoffRuns = sp.PlayoffRuns
		v.FranchiseLegend = sp.FranchiseLegend
		v.MartialArtDiscipline = sp.MartialArtDiscipline
		v.BeltDanGrade = sp.BeltDanGrade
		if sp.MartialArtDiscipline != "" {
			v.BeltDanLabel = e.RenderTextRef(lang, kernel.NewTextRef(modern.BeltDanLabelKey(sp.BeltDanGrade), nil))
		}
		v.OlympicGold = sp.OlympicGold
		v.OlympicSilver = sp.OlympicSilver
		v.OlympicBronze = sp.OlympicBronze
		v.ParalympicMedals = sp.ParalympicMedals
		v.OlympicPensionPoints = sp.OlympicPensionPoints
		v.OlympicPensionMonthlyUSD = sp.OlympicPensionMonthlyUSD
	}
	cycle := int(ws.Clock.Tick/modern.OlympicsCycleMonths) + 1
	hob := e.actorHobbies(ws, actor)
	v.CanCompeteOlympics = pc.AgeYears >= 15 && pc.AgeYears <= 44 && pc.LegalStatus != modern.LegalStatusIncarcerated &&
		(pc.SportsProfile == nil || pc.SportsProfile.LastOlympicsCycle < cycle) &&
		(modern.HobbyMaxSkillInDomain(hob, modern.HobbyDomainSports) >= 60 || (pc.SportsProfile != nil && pc.SportsProfile.Active))
	for _, pl := range modern.CanonicalProTeamLeagues() {
		v.ProLeagues = append(v.ProLeagues, ProTeamLeagueOptionView{
			ID:                 pl.ID,
			Label:              e.RenderTextRef(lang, kernel.NewTextRef("modern.sports.pro_league."+pl.ID, nil)),
			Sport:              pl.Sport,
			RookieAnnualUSD:    pl.RookieAnnualUSD,
			HasPromoRelegation: pl.HasPromoRelegation,
		})
	}
	v.BoardGames = buildBoardGamesView(pc)
	v.FavoriteClub = buildFavoriteClubView(pc)
	v.AthleticPeakFactor = modern.ComputeAthleticPeakFactorForDiscipline(v.DisciplineID, pc.AgeYears, phys, wear)
	v.CanCompete = v.Unlocked && !v.Retired && !v.Suspended && v.CooldownMonthsLeft == 0
	for _, d := range modern.CanonicalSportsDisciplines() {
		v.Disciplines = append(v.Disciplines, SportsDisciplineOptionView{
			ID:         d.ID,
			Label:      e.RenderTextRef(lang, kernel.NewTextRef("modern.sports.discipline."+d.ID, nil)),
			CampFeeUSD: d.CampFeeUSD,
			IsCombat:   d.IsCombat,
		})
	}
	return v
}
