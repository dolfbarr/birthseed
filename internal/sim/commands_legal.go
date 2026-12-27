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
	"birthseed/internal/systems/legal"
)

// Legal & compliance two-phase command identifiers.
const (
	CmdOffshoreTransfer = "offshore_transfer"
	CmdLegalDefense     = "legal_defense"
	CmdSetTaxRetainer   = "set_tax_retainer"
)

// Offshore transfer directions.
const (
	OffshoreDeposit    = "deposit"
	OffshoreRepatriate = "repatriate"
)

const (
	minOffshoreTransferUSD kernel.Amount = 1_000_000  // $10,000 minimum
	boutiqueDefenseUSD     kernel.Amount = 2_500_000  // $25,000 real USD
	eliteDefenseUSD        kernel.Amount = 12_000_000 // $120,000 real USD
	taxRetainerMonthlyUSD  kernel.Amount = 32_000     // $320/mo real USD
	incarcerationMonths    kernel.Tick   = 12
)

func (e *Engine) registerLegalCommands() {
	e.RegisterCommand(CmdOffshoreTransfer, &offshoreTransferHandler{eng: e})
	e.RegisterCommand(CmdLegalDefense, &legalDefenseHandler{eng: e})
	e.RegisterCommand(CmdSetTaxRetainer, &setTaxRetainerHandler{eng: e})
}

// OffshoreTransferPayload moves USD capital to/from a cross-border offshore custody jurisdiction.
type OffshoreTransferPayload struct {
	Direction    string        `json:"direction"`    // "deposit" or "repatriate"
	AmountUSD    kernel.Amount `json:"amount_usd"`   // USD minor units
	Jurisdiction string        `json:"jurisdiction"` // "CHE", "SGP", "CYM"
}

type offshoreTransferPlan struct {
	ActorID      kernel.EntityID
	TreasuryID   kernel.EntityID
	ResCcy       kernel.ResourceID
	Direction    string
	Jurisdiction string
	AmountUSD    kernel.Amount
	FeeOrLevyUSD kernel.Amount
	RiskDelta    float64
	DepthUSD     kernel.Amount
}

type offshoreTransferHandler struct{ eng *Engine }

func (h *offshoreTransferHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p OffshoreTransferPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: "available from age 18",
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot execute offshore transfers while incarcerated",
		}
	}
	if p.AmountUSD < minOffshoreTransferUSD {
		return ActionPlan{}, fmt.Errorf("%w: minimum offshore transfer is $10,000", ErrInvalidCommand)
	}
	rs := modern.ActiveRuleset(h.eng.Bundle)
	jur := strings.ToUpper(strings.TrimSpace(p.Jurisdiction))
	if jur == "" {
		if pc.OffshoreJurisdiction != "" {
			jur = pc.OffshoreJurisdiction
		} else if jurs := rs.EffectiveOffshoreJurisdictions(); len(jurs) > 0 {
			jur = strings.ToUpper(strings.TrimSpace(jurs[0].ISO3))
		} else {
			jur = "CHE"
		}
	}
	if !rs.IsOffshoreJurisdiction(jur) {
		return ActionPlan{}, fmt.Errorf("%w: unsupported offshore jurisdiction %q", ErrInvalidCommand, jur)
	}

	resCcy := state.ReserveCurrency()
	var feeUSD kernel.Amount
	var riskDelta float64
	var nextOffshore kernel.Amount

	switch p.Direction {
	case OffshoreDeposit:
		feeUSD, _ = kernel.MulDiv(p.AmountUSD, 150, 10_000) // 1.5% structuring fee
		totalReq := p.AmountUSD + feeUSD
		if !canAffordWithAutoFX(state, actor.ID, resCcy, cc.Currency, totalReq) {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: totalReq,
				RequiredCcy:   resCcy,
				Detail:        "insufficient funds for offshore deposit",
			}
		}
		riskDelta = clampFloat(6.0+float64(p.AmountUSD)/25_000_000.0, 6.0, 18.0)
		nextOffshore = pc.OffshoreBalanceUSD + p.AmountUSD
	case OffshoreRepatriate:
		if pc.OffshoreBalanceUSD < p.AmountUSD {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: p.AmountUSD,
				RequiredCcy:   resCcy,
				Detail:        "insufficient offshore balance",
			}
		}
		levyBps := int64(math.Round(cc.CapGainsTaxRate * 0.5 * 10_000))
		if levyBps < 200 {
			levyBps = 200 // minimum 2% disclosure levy
		}
		feeUSD, _ = kernel.MulDiv(p.AmountUSD, levyBps, 10_000)
		riskDelta = -8.0
		nextOffshore = pc.OffshoreBalanceUSD - p.AmountUSD
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown offshore direction %q", ErrInvalidCommand, p.Direction)
	}

	nextRisk := clampFloat(pc.ComplianceRisk+riskDelta, 0, 100)
	return ActionPlan{
		CommandType: CmdOffshoreTransfer,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.offshore", nil),
				Before: h.eng.FormatDisplayMoney(pc.OffshoreBalanceUSD, resCcy),
				After:  h.eng.FormatDisplayMoney(nextOffshore, resCcy),
				Delta:  fmt.Sprintf("%s (%s, fee %s)", p.Direction, jur, h.eng.FormatDisplayMoney(feeUSD, resCcy)),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.compliance_risk", nil),
				Before: fmt.Sprintf("%.0f%%", pc.ComplianceRisk),
				After:  fmt.Sprintf("%.0f%%", nextRisk),
				Delta:  fmt.Sprintf("%+.0f%%", nextRisk-pc.ComplianceRisk),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
		InternalData: offshoreTransferPlan{
			ActorID:      actor.ID,
			TreasuryID:   cc.TreasuryID,
			ResCcy:       cc.Currency,
			Direction:    p.Direction,
			Jurisdiction: jur,
			AmountUSD:    p.AmountUSD,
			FeeOrLevyUSD: feeUSD,
			RiskDelta:    riskDelta,
			DepthUSD:     city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *offshoreTransferHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(offshoreTransferPlan)
	if !ok {
		return fmt.Errorf("%w: invalid offshore_transfer plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)

	switch p.Direction {
	case OffshoreDeposit:
		totalReq := p.AmountUSD + p.FeeOrLevyUSD
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, h.eng.CapPoolID, kernel.ReserveCurrency, p.ResCcy, totalReq, depth, "legal:offshore_deposit"); err != nil {
			return err
		}
		pc.OffshoreBalanceUSD += p.AmountUSD
		pc.OffshoreJurisdiction = p.Jurisdiction
		jurParam := kernel.StrParam(p.Jurisdiction)
		if p.Jurisdiction == "CHE" || p.Jurisdiction == "SGP" || p.Jurisdiction == "CYM" {
			jurParam = kernel.RefParam(kernel.NewTextRef("modern.jur."+p.Jurisdiction, nil))
		}
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.offshore_deposit", map[string]kernel.ParamValue{
			"Jur": jurParam,
		}), nil)
	case OffshoreRepatriate:
		netUSD := p.AmountUSD - p.FeeOrLevyUSD
		if netUSD > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, h.eng.CapPoolID, p.ActorID, kernel.ReserveCurrency, netUSD, "legal:offshore_repatriate", false); err != nil {
				return err
			}
		}
		if p.FeeOrLevyUSD > 0 && p.TreasuryID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, h.eng.CapPoolID, p.TreasuryID, kernel.ReserveCurrency, p.FeeOrLevyUSD, "legal:repatriation_levy", false); err != nil {
				return err
			}
		}
		pc.OffshoreBalanceUSD -= p.AmountUSD
		if pc.OffshoreBalanceUSD < 0 {
			pc.OffshoreBalanceUSD = 0
		}
		jurParam := kernel.StrParam(p.Jurisdiction)
		if p.Jurisdiction == "CHE" || p.Jurisdiction == "SGP" || p.Jurisdiction == "CYM" {
			jurParam = kernel.RefParam(kernel.NewTextRef("modern.jur."+p.Jurisdiction, nil))
		}
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.offshore_repatriate", map[string]kernel.ParamValue{
			"Jur": jurParam,
		}), nil)
	}

	pc.ComplianceRisk = clampFloat(pc.ComplianceRisk+p.RiskDelta, 0, 100)
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// LegalDefensePayload retains Tier 1 (Boutique) or Tier 2 (Elite) compliance & trial counsel.
type LegalDefensePayload struct {
	Tier int `json:"tier"` // 1 or 2
}

type legalDefensePlan struct {
	ActorID    kernel.EntityID
	HHPoolID   kernel.EntityID
	Currency   kernel.ResourceID
	Tier       int
	CostLocal  kernel.Amount
	DepthUSD   kernel.Amount
	RiskRelief float64
}

type legalDefenseHandler struct{ eng *Engine }

func (h *legalDefenseHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p LegalDefensePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.Tier != 1 && p.Tier != 2 {
		return ActionPlan{}, fmt.Errorf("%w: legal defense tier must be 1 or 2", ErrInvalidCommand)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if p.Tier < pc.LegalDefenseTier {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted,
			Detail: fmt.Sprintf("already retained higher tier %d counsel", pc.LegalDefenseTier),
		}
	}
	if p.Tier == pc.LegalDefenseTier && pc.ComplianceRisk < 30.0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted,
			Detail: fmt.Sprintf("tier %d counsel already active", p.Tier),
		}
	}

	baseUSD := modern.ScaledLegalDefenseCostUSD(p.Tier, pc.PendingCase)
	fx := state.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	costLocal := modern.ScaleUSDReal2026ToLocal(baseUSD, modern.USCPIIndex(state, h.eng.Components), fx)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: costLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for legal defense retainer",
		}
	}

	relief := float64(p.Tier) * 10.0
	nextRisk := clampFloat(pc.ComplianceRisk-relief, 0, 100)
	return ActionPlan{
		CommandType: CmdLegalDefense,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.legal_defense", nil),
				Before: fmt.Sprintf("Tier %d", pc.LegalDefenseTier),
				After:  fmt.Sprintf("Tier %d", p.Tier),
				Delta:  "-" + h.eng.FormatDisplayMoney(costLocal, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.compliance_risk", nil),
				Before: fmt.Sprintf("%.0f%%", pc.ComplianceRisk),
				After:  fmt.Sprintf("%.0f%%", nextRisk),
				Delta:  fmt.Sprintf("%+.0f%%", nextRisk-pc.ComplianceRisk),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
		InternalData: legalDefensePlan{
			ActorID:    actor.ID,
			HHPoolID:   cc.HouseholdPoolID,
			Currency:   cc.Currency,
			Tier:       p.Tier,
			CostLocal:  costLocal,
			DepthUSD:   city.MonthlyDepthUSD,
			RiskRelief: relief,
		},
	}, nil
}

func (h *legalDefenseHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(legalDefensePlan)
	if !ok {
		return fmt.Errorf("%w: invalid legal_defense plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, depth, "legal:defense_retainer"); err != nil {
		return err
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.LegalDefenseTier = p.Tier
	pc.ComplianceRisk = clampFloat(pc.ComplianceRisk-p.RiskRelief, 0, 100)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.legal_defense", map[string]kernel.ParamValue{
		"Tier": kernel.IntParam(int64(p.Tier)),
	}), nil)
	return nil
}

// SetTaxRetainerPayload toggles active retained tax counsel for background audit handling and trial bonus.
type SetTaxRetainerPayload struct {
	Enable bool `json:"enable"`
}

type setTaxRetainerPlan struct {
	ActorID      kernel.EntityID
	HHPoolID     kernel.EntityID
	Currency     kernel.ResourceID
	CountryISO3  string
	Enable       bool
	MonthlyLocal kernel.Amount
	DepthUSD     kernel.Amount
	ItemDef      kernel.ItemDef
	HasDef       bool
}

type setTaxRetainerHandler struct{ eng *Engine }

func (h *setTaxRetainerHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetTaxRetainerPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: "available from age 18",
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot modify tax retainer while incarcerated",
		}
	}
	currentlyActive := pc.TaxRetainerActive || actorHasTaxRetainerItem(state, h.eng.Components, actor.ID)
	if p.Enable == currentlyActive {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted,
			Detail: "tax retainer already in requested state",
		}
	}

	retDef, hasDef := h.eng.Bundle.ItemDef("tax_legal_retainer")
	var monthlyLocal kernel.Amount
	if p.Enable {
		nwUSD := modern.EstimateNetWorthUSD(state, h.eng.Components, actor.ID)
		if nwUSD < 25_000_000 && !h.eng.actorOwnsBusiness(state, actor.ID) && pc.OffshoreBalanceUSD <= 0 {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusBlocked,
				Detail: "requires $250K net worth, an active business, or offshore account",
			}
		}
		if hasDef {
			var carPtr *modern.CareerComponent
			if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); okC && car.EmployerID != 0 {
				carPtr = &car
			}
			_, monthlyLocal = modern.ComputeItemPricing(state, h.eng.Components, &city, &cc, carPtr, retDef, nwUSD)
		}
		if monthlyLocal <= 0 {
			fx := state.Ledger.FXRates[cc.Currency]
			if fx <= 0 {
				fx = 1.0
			}
			monthlyLocal = modern.ScaleUSDReal2026ToLocal(taxRetainerMonthlyUSD, modern.USCPIIndex(state, h.eng.Components), fx)
		}
		if monthlyLocal < 1 {
			monthlyLocal = 1
		}
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, monthlyLocal) {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: monthlyLocal,
				RequiredCcy:   cc.Currency,
				Detail:        "insufficient funds for tax retainer monthly fee",
			}
		}
	}

	beforeStr, afterStr, deltaStr := "Inactive", "Active", "-"+h.eng.FormatDisplayMoney(monthlyLocal, cc.Currency)
	if !p.Enable {
		beforeStr, afterStr, deltaStr = "Active", "Inactive", h.eng.FormatDisplayMoney(0, cc.Currency)
	}
	return ActionPlan{
		CommandType: CmdSetTaxRetainer,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.item.tax_legal_retainer", nil),
			Before: beforeStr,
			After:  afterStr,
			Delta:  deltaStr,
		}},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
		InternalData: setTaxRetainerPlan{
			ActorID:      actor.ID,
			HHPoolID:     cc.HouseholdPoolID,
			Currency:     cc.Currency,
			CountryISO3:  cc.ISO3,
			Enable:       p.Enable,
			MonthlyLocal: monthlyLocal,
			DepthUSD:     city.MonthlyDepthUSD,
			ItemDef:      retDef,
			HasDef:       hasDef,
		},
	}, nil
}

func (h *setTaxRetainerHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setTaxRetainerPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_tax_retainer plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)

	if p.Enable {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.MonthlyLocal, depth, "subscription:enroll"); err != nil {
			return err
		}
		itemEnt, existingIC, found := h.eng.findOwnedItemByDef(ws, p.ActorID, "tax_legal_retainer")
		if found {
			existingIC.Surface = string(kernel.SurfaceSubscription)
			existingIC.Slot = "legal_retainer"
			existingIC.Currency = p.Currency
			existingIC.PurchasePrice = 0
			existingIC.UpkeepMonthly = p.MonthlyLocal
			existingIC.Liquidity = 0
			existingIC.AcquiredTick = ws.Clock.Tick
			existingIC.SubscriptionActive = true
			existingIC.SubscribedMonths = 1
			existingIC.MissedUpkeepMonths = 0
			existingIC.UpkeepLapsed = false
			if err := kernel.SetComponent(itemEnt, ctx.Components, modern.CompItem, existingIC); err != nil {
				return err
			}
		} else {
			itemEnt = ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindItem,
				DefID:     "tax_legal_retainer",
				NameRef:   kernel.NewTextRef("modern.item.tax_legal_retainer", nil),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			if err := kernel.SetComponent(itemEnt, ctx.Components, modern.CompItem, modern.ItemComponent{
				DefID:              "tax_legal_retainer",
				Surface:            string(kernel.SurfaceSubscription),
				Slot:               "legal_retainer",
				Currency:           p.Currency,
				PurchasePrice:      0,
				UpkeepMonthly:      p.MonthlyLocal,
				Liquidity:          0,
				AcquiredTick:       ws.Clock.Tick,
				JurisdictionISO3:   p.CountryISO3,
				SubscriptionActive: true,
				SubscribedMonths:   1,
			}); err != nil {
				return err
			}
			ws.Graph.Add(kernel.Relation{From: p.ActorID, To: itemEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
		}
		pc.TaxRetainerActive = true
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		modern.RebuildActorItemTags(ws, ctx.Components, h.eng.Bundle, actor)
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.policy_enrolled", map[string]kernel.ParamValue{
			"Item":    kernel.RefParam(kernel.NewTextRef("modern.item.tax_legal_retainer", nil)),
			"Monthly": kernel.MoneyValParam(p.MonthlyLocal, p.Currency),
		}), nil)
		return nil
	}

	// Disable canonical subscription item and clean up any legacy tax_retainer contracts.
	for _, edge := range slices.Clone(ws.Graph.Outgoing(p.ActorID, kernel.RelOwns)) {
		itEnt := ws.Entities.Get(edge.To)
		if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
			continue
		}
		if ic, hasIC, _ := kernel.GetComponent[modern.ItemComponent](itEnt, ctx.Components, modern.CompItem); hasIC && ic.DefID == "tax_legal_retainer" {
			ic.SubscriptionActive = false
			ic.UpkeepLapsed = false
			ic.MissedUpkeepMonths = 0
			_ = kernel.SetComponent(itEnt, ctx.Components, modern.CompItem, ic)
			itEnt.Alive = false
			ws.Modifiers.RemoveBySourceTag(fmt.Sprintf("item:%d", itEnt.ID))
			ws.Graph.Remove(edge.ID)
		}
	}
	changed := false
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == p.ActorID && c.Kind == "tax_retainer" {
			c.Active = false
			changed = true
		}
	}
	if changed {
		ws.Contracts.RebuildIndexes()
	}
	pc.TaxRetainerActive = false
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	modern.RebuildActorItemTags(ws, ctx.Components, h.eng.Bundle, actor)
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.policy_canceled", map[string]kernel.ParamValue{
		"Item": kernel.RefParam(kernel.NewTextRef("modern.item.tax_legal_retainer", nil)),
	}), nil)
	return nil
}

// resolveTaxEnforcementChoice handles settlement vs contested trial for tax_enforcement_hearing interrupts.
func (e *Engine) resolveTaxEnforcementChoice(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !ok {
		return
	}
	var treasuryID kernel.EntityID
	resCcy := kernel.ReserveCurrency
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, hasC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); hasC {
			treasuryID = cc.TreasuryID
			resCcy = cc.Currency
		}
	}
	if treasuryID == 0 {
		treasuryID = e.CapPoolID
	}

	fineUSD := pc.FineOwedUSD
	if fineUSD <= 0 {
		fineUSD = 1_500_000
	}

	payFineBestEffort := func(amtUSD kernel.Amount) {
		if amtUSD <= 0 {
			return
		}
		if ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, treasuryID, kernel.ReserveCurrency, resCcy, amtUSD, 1_000_000_000, "legal:enforcement_fine") == nil {
			return
		}
		// Fall back to confiscating from offshore custody if domestic cash is short (exact SFC transfer CapPool -> Treasury).
		if pc.OffshoreBalanceUSD > 0 {
			seize := amtUSD
			if seize > pc.OffshoreBalanceUSD {
				seize = pc.OffshoreBalanceUSD
			}
			if ws.Ledger.Transfer(ws.Clock.Tick, e.CapPoolID, treasuryID, kernel.ReserveCurrency, seize, "legal:offshore_seizure", false) == nil {
				pc.OffshoreBalanceUSD -= seize
			}
		}
	}

	switch choiceID {
	case legal.ChoiceContestTrial:
		hasRetainer := pc.TaxRetainerActive || actorHasTaxRetainerItem(ws, ctx.Components, actor.ID)
		acquittalOdds := legal.ComputeTrialAcquittalOddsWithRetainer(pc.LegalDefenseTier, actor.BaseStats["core:stat:reputation"], hasRetainer)
		rng := kernel.SplitRNG(ws.Seed, "legal_trial", actor.ID, ws.Clock.Tick)
		if rng.Float64() < acquittalOdds {
			pc.LegalStatus = modern.LegalStatusClean
			pc.FineOwedUSD = 0
			pc.ComplianceRisk = clampFloat(pc.ComplianceRisk*0.20, 0, 15)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+4, -100, 100)
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.trial_acquitted", nil), nil)
			ctx.Bus.Emit(kernel.Event{
				Type:     modern.EventReliefShock,
				Tick:     ws.Clock.Tick,
				Seq:      ws.NextEventSeq(),
				SourceID: actor.ID,
				Payload: modern.ReliefShockPayload{
					PersonID: actor.ID,
					Key:      "trial_acquittal",
					Shock:    modern.ReliefShockTrialAcquittal(),
				},
			})
		} else {
			payFineBestEffort(fineUSD)
			pc.LegalStatus = modern.LegalStatusIncarcerated
			pc.IncarceratedUntilTick = ws.Clock.Tick + incarcerationMonths
			pc.FineOwedUSD = 0
			convictShock := modern.StressEventShock(24.0, pc.Innate, pc.CongenitalTraits, pc.CrisisAdaptation)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+convictShock, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-15, -100, 100)
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.incarcerated", map[string]kernel.ParamValue{
				"Months": kernel.IntParam(int64(incarcerationMonths)),
			}), nil)
		}
	case legal.ChoiceDeferredPlan:
		pc.LegalStatus = modern.LegalStatusUnderAudit
		pc.FineOwedUSD = 0
		pc.ComplianceRisk = clampFloat(pc.ComplianceRisk+15.0, 0, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-4, -100, 100)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.tax_deferred", nil), nil)
	default: // ChoiceSettleFine (safe default choice)
		payFineBestEffort(fineUSD)
		pc.LegalStatus = modern.LegalStatusClean
		pc.FineOwedUSD = 0
		pc.ComplianceRisk = 15.0
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5, 0, 100)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.tax_settled", nil), nil)
	}
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

func actorHasTaxRetainerItem(ws *kernel.WorldState, comps *kernel.ComponentRegistry, pid kernel.EntityID) bool {
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelOwns) {
		itEnt := ws.Entities.Get(edge.To)
		if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
			continue
		}
		if ic, ok, _ := kernel.GetComponent[modern.ItemComponent](itEnt, comps, modern.CompItem); ok && ic.DefID == "tax_legal_retainer" && ic.IsActivePaid() {
			return true
		}
	}
	return false
}
