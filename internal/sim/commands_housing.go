package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

const (
	CmdChangeHousing          = "change_housing"
	CmdSellProperty           = "sell_property"
	CmdSetPropertyRent        = "set_property_rent"
	CmdRepairProperty         = "repair_property"
	CmdRenovateProperty       = "renovate_property"
	CmdAssignBusinessPremises = "assign_business_premises"
)

func (e *Engine) registerHousingCommands() {
	e.RegisterCommand(CmdChangeHousing, &changeHousingHandler{eng: e})
	e.RegisterCommand(CmdSellProperty, &sellPropertyHandler{eng: e})
	e.RegisterCommand(CmdSetPropertyRent, &setPropertyRentHandler{eng: e})
	e.RegisterCommand(CmdRepairProperty, &repairPropertyHandler{eng: e})
	e.RegisterCommand(CmdRenovateProperty, &renovatePropertyHandler{eng: e})
	e.RegisterCommand(CmdAssignBusinessPremises, &assignBusinessPremisesHandler{eng: e})
}

// reconcileHousingAndLoansOnLoad migrates legacy snapshots onto v0.15.0 housing/property/KindLoan invariants.
func (e *Engine) reconcileHousingAndLoansOnLoad(simVersion string) {
	if e == nil || e.State == nil || !kernel.SemVerLess(simVersion, "0.15.0") {
		return
	}
	ws := e.State

	for _, propID := range ws.Entities.ByKind(kernel.KindProperty) {
		ent := ws.Entities.Get(propID)
		if ent == nil {
			continue
		}
		prop, ok, err := kernel.GetComponent[modern.PropertyComponent](ent, e.Components, modern.CompProperty)
		if err != nil || !ok {
			continue
		}
		cityPropIdx := 1.0
		if cEnt := ws.Entities.Get(prop.CityID); cEnt != nil {
			if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); hasC && ci.PropertyIndex > 0 {
				cityPropIdx = ci.PropertyIndex
			}
		}
		orig := prop
		modern.NormalizePropertyDefaults(&prop, cityPropIdx)
		if !reflect.DeepEqual(prop, orig) {
			_ = kernel.SetComponent(ent, e.Components, modern.CompProperty, prop)
		}
	}

	// Synthesize KindLoan + RelOwes for legacy mortgage contracts that predate KindLoan tracking.
	existingLoanByContract := make(map[kernel.ContractID]kernel.EntityID)
	for _, loanID := range ws.Entities.ByKind(kernel.KindLoan) {
		ent := ws.Entities.Get(loanID)
		if ent == nil || !ent.Alive {
			continue
		}
		if lc, has, _ := kernel.GetComponent[modern.LoanComponent](ent, e.Components, modern.CompLoan); has && lc.ContractID != 0 {
			existingLoanByContract[lc.ContractID] = loanID
		}
	}
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Kind != "mortgage" || existingLoanByContract[c.ID] != 0 {
			continue
		}
		remMo := int(c.ExpiresAt - ws.Clock.Tick)
		if remMo <= 0 {
			remMo = 180
		}
		rate := 0.065
		var countryID kernel.EntityID
		var maxCap kernel.Amount
		if pEnt := ws.Entities.Get(c.Payer); pEnt != nil {
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](pEnt, e.Components, modern.CompPerson); ok {
				countryID = pc.ResidenceCountryID
				if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
					rate = clampFloat(cEnt.BaseStats["modern:stat:policy_rate"]+0.025, 0.02, 0.45)
				}
			}
		}
		if c.CollateralEntityID != 0 {
			if propEnt := ws.Entities.Get(c.CollateralEntityID); propEnt != nil {
				if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, e.Components, modern.CompProperty); ok {
					maxCap = prop.PurchasePrice
				}
			}
		}
		estPrincipal := c.Amount * kernel.Amount(remMo)
		if rate > 0 {
			r := rate / 12.0
			pvFactor := (1.0 - math.Pow(1.0+r, float64(-remMo))) / r
			if pvFactor > 0 {
				estPrincipal = kernel.Amount(math.Round(float64(c.Amount) * pvFactor))
			}
		}
		if maxCap > 0 && estPrincipal > maxCap {
			estPrincipal = maxCap
		}
		if estPrincipal < c.Amount {
			estPrincipal = c.Amount
		}
		loanEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindLoan,
			DefID:     "modern:loan:mortgage",
			NameRef:   kernel.NewTextRef("modern.loan_kind.mortgage", nil),
			CreatedAt: c.CreatedAt,
			Alive:     true,
		})
		_ = kernel.SetComponent(loanEnt, e.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind:           modern.LoanKindMortgage,
			RateType:           modern.RateTypeFixed,
			CountryID:          countryID,
			Currency:           c.Resource,
			LenderID:           c.Payee,
			CollateralEntityID: c.CollateralEntityID,
			ContractID:         c.ID,
			OriginalPrincipal:  estPrincipal,
			RemainingPrincipal: estPrincipal,
			AnnualRate:         rate,
			BaseSpread:         0.025,
			InitialRate:        rate,
			TermMonths:         240,
			RemainingMonths:    remMo,
		})
		ws.Graph.Add(kernel.Relation{From: c.Payer, To: loanEnt.ID, Kind: kernel.RelOwes, CreatedAt: c.CreatedAt})
		if c.CollateralEntityID != 0 {
			if propEnt := ws.Entities.Get(c.CollateralEntityID); propEnt != nil {
				if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, e.Components, modern.CompProperty); ok && prop.LoanEntityID == 0 {
					prop.LoanEntityID = loanEnt.ID
					_ = kernel.SetComponent(propEnt, e.Components, modern.CompProperty, prop)
				}
			}
		}
	}

	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pc, ok, err := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson)
		if err != nil || !ok {
			continue
		}
		changed := false
		if pc.HousingMode == "" {
			if e.actorOwnsPrimaryHome(pid, pc.ResidenceCityID) {
				pc.HousingMode = modern.HousingOwnedPrimary
			} else if pc.PrimaryLeaseContractID != 0 {
				if lc := ws.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
					pc.HousingMode = modern.HousingRent
				}
			}
			if pc.HousingMode == "" {
				if pc.AgeYears < 18 || actorHasLivingLocalParent(ws, e.Components, pid, pc.ResidenceCityID) {
					pc.HousingMode = modern.HousingParents
				} else {
					pc.HousingMode = modern.HousingRoommates
				}
			}
			changed = true
		}
		if pc.HousingTier == "" {
			pc.HousingTier = modern.Tier1BR
			changed = true
		}
		if changed {
			_ = kernel.SetComponent(ent, e.Components, modern.CompPerson, pc)
		}
	}
}

// reconcileV0204RealEstateOnLoad normalizes PropertyComponent defaults across snapshots loaded into v0.20.4+.
func (e *Engine) reconcileV0204RealEstateOnLoad() {
	if e == nil || e.State == nil {
		return
	}
	ws := e.State
	for _, propID := range ws.Entities.ByKind(kernel.KindProperty) {
		ent := ws.Entities.Get(propID)
		if ent == nil || !ent.Alive {
			continue
		}
		prop, ok, err := kernel.GetComponent[modern.PropertyComponent](ent, e.Components, modern.CompProperty)
		if err != nil || !ok {
			continue
		}
		cityPropIdx := 1.0
		if cEnt := ws.Entities.Get(prop.CityID); cEnt != nil {
			if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); hasC && ci.PropertyIndex > 0 {
				cityPropIdx = ci.PropertyIndex
			}
		}
		orig := prop
		modern.NormalizePropertyDefaults(&prop, cityPropIdx)
		if !reflect.DeepEqual(prop, orig) {
			_ = kernel.SetComponent(ent, e.Components, modern.CompProperty, prop)
		}
	}
}

func actorHasLivingLocalParent(ws *kernel.WorldState, reg *kernel.ComponentRegistry, pid, cityID kernel.EntityID) bool {
	return modern.HasLivingLocalParent(ws, reg, pid, cityID, 45)
}

// --- 1. ChangeHousing ---

type ChangeHousingPayload struct {
	Mode string `json:"mode"`           // parents, roommates, rent, owned_primary
	Tier string `json:"tier,omitempty"` // studio, apartment_1br, family_home, suburban_house, luxury_penthouse
}

type changeHousingPlan struct {
	ActorID             kernel.EntityID
	Mode                string
	Tier                string
	Currency            kernel.ResourceID
	HHPoolID            kernel.EntityID
	DepthUSD            kernel.Amount
	OldLeaseID          kernel.ContractID
	OldDepositHeld      kernel.Amount
	EarlyBreakFee       kernel.Amount
	NewMonthlyRent      kernel.Amount
	NewDeposit          kernel.Amount
	SharedSplitApplied  bool
	NetCashDue          kernel.Amount // >0 Actor->HHPool, <0 HHPool->Actor refund
	RentIndex           float64
	PrimaryPropertyID   kernel.EntityID
	PrimaryPropertyTier string
	PrevRentMonthly     kernel.Amount
	GraceLimit          int
}

type changeHousingHandler struct{ eng *Engine }

func (h *changeHousingHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ChangeHousingPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "cannot change housing while incarcerated"}
	}

	mode := p.Mode
	if mode != modern.HousingParents && mode != modern.HousingRoommates && mode != modern.HousingRent && mode != modern.HousingOwnedPrimary {
		return ActionPlan{}, fmt.Errorf("%w: invalid housing mode %q", ErrInvalidCommand, p.Mode)
	}
	tier := p.Tier
	if tier == "" {
		tier = pc.HousingTier
		if tier == "" {
			tier = modern.Tier1BR
		}
	}
	if mode == modern.HousingRent && (tier == modern.TierPenthouse || tier == modern.TierSuburban) && state.Clock.Tick < pc.BankruptUntilTick {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Post-bankruptcy lock",
			PrereqTextRU: "Ограничение банкротства",
			Detail:       "luxury lease unavailable during bankruptcy",
		}
	}

	var primaryPropID kernel.EntityID
	if mode == modern.HousingParents {
		if !actorHasLivingLocalParent(state, h.eng.Components, actor.ID, pc.ResidenceCityID) {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Living local parent",
				PrereqTextRU: "Родитель рядом",
				Detail:       "no living local parent for co-residence",
			}
		}
	} else if mode == modern.HousingOwnedPrimary {
		for _, eid := range h.eng.sortedOwnedPropertyIDs(actor.ID) {
			ent := state.Entities.Get(eid)
			if ent == nil || !ent.Alive {
				continue
			}
			prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](ent, h.eng.Components, modern.CompProperty)
			if !ok || prop.CityID != pc.ResidenceCityID || modern.IsCommercialPropertyClass(prop.PropertyClass) || prop.OccupiedByBusinessID != 0 {
				continue
			}
			primaryPropID = eid
			if prop.PropertyTier != "" {
				tier = prop.PropertyTier
			}
			break
		}
		if primaryPropID == 0 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Owned local home",
				PrereqTextRU: "Своё жильё в городе",
				Detail:       "no owned local residential property available",
			}
		}
	}

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	shortStay := modern.IsShortStayNomadRent(pc, state.Clock.Tick)
	newRent := modern.ComputeHousingMonthlyRent(scaledWage, city.RentIndex, mode, tier, false, false)
	if (mode == modern.HousingRent || mode == modern.HousingRoommates) && newRent > 0 {
		if pc.CommuteZone != "" {
			cEff := modern.ComputeCommuteEffects(pc.CommuteMode, pc.CommuteZone, false)
			if cEff.RentMult > 0 && math.Abs(cEff.RentMult-1.0) > 0.001 {
				newRent = kernel.Amount(math.Round(float64(newRent) * cEff.RentMult))
			}
		}
		if shortStay {
			if adj, errAdj := kernel.MulDiv(newRent, 118, 100); errAdj == nil && adj > 0 {
				newRent = adj
			}
		}
	}
	sharedSplit := false
	if mode == modern.HousingRent && newRent > 50 && modern.HasSharedHousingPartner(state, h.eng.Components, actor.ID, pc.ResidenceCityID) {
		if splitRent, errS := kernel.MulDiv(newRent, 6500, 10_000); errS == nil {
			newRent = max(splitRent, 50)
			sharedSplit = true
		}
	}
	var newDeposit kernel.Amount
	if mode == modern.HousingRent {
		newDeposit, _ = kernel.MulDiv(newRent, 15, 10)
	}

	var oldLeaseID kernel.ContractID
	var oldArrears, prevRent, earlyBreakFee kernel.Amount
	if pc.PrimaryLeaseContractID != 0 {
		if c := state.Contracts.Get(pc.PrimaryLeaseContractID); c != nil && c.Active && c.Kind == "rent" {
			oldLeaseID = c.ID
			prevRent = c.Amount
			oldArrears = c.ArrearsAmount
			if state.Clock.Tick < pc.LeaseLockUntilTick && (mode != modern.HousingRent || tier != pc.HousingTier) {
				earlyBreakFee = c.Amount * 2
			}
		}
	}
	if prevRent == 0 {
		prevRent = modern.ComputeHousingMonthlyRent(scaledWage, city.RentIndex, pc.HousingMode, pc.HousingTier, false, false)
		if shortStay && (pc.HousingMode == modern.HousingRent || pc.HousingMode == modern.HousingRoommates) && prevRent > 0 {
			if adj, errAdj := kernel.MulDiv(prevRent, 118, 100); errAdj == nil && adj > 0 {
				prevRent = adj
			}
		}
	}

	netCashDue := newDeposit + earlyBreakFee + oldArrears - pc.LeaseDepositHeld
	if netCashDue > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, netCashDue) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: netCashDue,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for housing deposit or lease break fee",
		}
	}

	cashDeltaStr := h.eng.FormatDisplayMoney(0, cc.Currency)
	if netCashDue > 0 {
		cashDeltaStr = "-" + h.eng.FormatDisplayMoney(netCashDue, cc.Currency)
	} else if netCashDue < 0 {
		cashDeltaStr = "+" + h.eng.FormatDisplayMoney(-netCashDue, cc.Currency)
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	graceLimit := max(2, modern.WelfarePolicyFor(modern.EffectiveWelfareTier(cc)).EvictionGraceMonths)

	return ActionPlan{
		CommandType: CmdChangeHousing,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.housing_rent", nil),
				Before: h.eng.FormatDisplayMoney(prevRent, cc.Currency),
				After:  h.eng.FormatDisplayMoney(newRent, cc.Currency),
				Delta:  fmt.Sprintf("%s -> %s", h.eng.FormatDisplayMoney(prevRent, cc.Currency), h.eng.FormatDisplayMoney(newRent, cc.Currency)),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(bal-netCashDue, cc.Currency),
				Delta:  cashDeltaStr,
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: changeHousingPlan{
			ActorID:             actor.ID,
			Mode:                mode,
			Tier:                tier,
			Currency:            cc.Currency,
			HHPoolID:            cc.HouseholdPoolID,
			DepthUSD:            city.MonthlyDepthUSD,
			OldLeaseID:          oldLeaseID,
			OldDepositHeld:      pc.LeaseDepositHeld,
			EarlyBreakFee:       earlyBreakFee,
			NewMonthlyRent:      newRent,
			NewDeposit:          newDeposit,
			SharedSplitApplied:  sharedSplit,
			NetCashDue:          netCashDue,
			RentIndex:           city.RentIndex,
			PrimaryPropertyID:   primaryPropID,
			PrimaryPropertyTier: tier,
			PrevRentMonthly:     prevRent,
			GraceLimit:          graceLimit,
		},
	}, nil
}

func (h *changeHousingHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(changeHousingPlan)
	if !ok {
		return fmt.Errorf("%w: invalid change_housing plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if p.NetCashDue > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.NetCashDue, depth, "housing:deposit_or_break"); err != nil {
			return err
		}
	} else if p.NetCashDue < 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Currency, -p.NetCashDue, "housing:deposit_refund", true); err != nil {
			return err
		}
	}

	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)

	if p.OldLeaseID != 0 {
		if c := ws.Contracts.Get(p.OldLeaseID); c != nil {
			c.Active = false
			c.ArrearsAmount = 0
		}
		pc.PrimaryLeaseContractID = 0
		pc.LeaseDepositHeld = 0
		pc.LeaseLockUntilTick = 0
	}

	if p.Mode == modern.HousingRent {
		grace := p.GraceLimit
		if grace < 2 {
			grace = 2
		}
		lease := ws.Contracts.Add(kernel.Contract{
			Kind:       "rent",
			Direction:  kernel.DirectionOutflow,
			Priority:   kernel.PriorityEssential,
			Payer:      p.ActorID,
			Payee:      p.HHPoolID,
			Resource:   p.Currency,
			Amount:     p.NewMonthlyRent,
			OnDefault:  kernel.DefaultGracePeriod,
			GraceLimit: grace,
			Source:     kernel.NewTextRef("modern.housing_mode.rent", nil),
			CreatedAt:  ws.Clock.Tick,
			ExpiresAt:  ws.Clock.Tick + 12,
			Active:     true,
		})
		pc.PrimaryLeaseContractID = lease.ID
		pc.LeaseSharedSplitApplied = p.SharedSplitApplied
		pc.LeaseDepositHeld = p.NewDeposit
		pc.LeaseLockUntilTick = ws.Clock.Tick + 12
		pc.LeaseSignedRentIndex = p.RentIndex
	} else {
		pc.PrimaryLeaseContractID = 0
		pc.LeaseSharedSplitApplied = false
		pc.LeaseDepositHeld = 0
		pc.LeaseLockUntilTick = 0
	}
	ws.Contracts.RebuildIndexes()

	if p.Mode == modern.HousingOwnedPrimary && p.PrimaryPropertyID != 0 {
		if propEnt := ws.Entities.Get(p.PrimaryPropertyID); propEnt != nil && propEnt.Alive {
			if prop, okProp, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty); okProp {
				prop.IsPrimary = true
				prop.UseMode = modern.PropUsePrimary
				prop.ManagedByAgency = false
				prop.VacantMonths = 0
				prop.LeaseMonthsLeft = 0
				_ = kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, prop)
			}
		}
		clearOtherPrimaryResidences(ws, ctx.Components, p.ActorID, p.PrimaryPropertyID, pc.ResidenceCityID)
	} else {
		clearOtherPrimaryResidences(ws, ctx.Components, p.ActorID, 0, 0)
	}

	wasEmergency := pc.HousingMode == modern.HousingEmergency && p.Mode != modern.HousingEmergency
	pc.HousingMode = p.Mode
	pc.HousingTier = p.Tier
	if wasEmergency {
		pc.EmergencyHousingMonths = 0
		pc.ShelterStage = ""
		modern.GrantEarnedTrait(&pc, modern.EarnedResilientSurvivor)
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	if p.Mode == modern.HousingRoommates && p.ActorID == ws.ActiveActorID {
		ensureNamedRoommateNPC(ctx, ws, actor, pc)
	}
	if wasEmergency {
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.exited_emergency_housing", nil), nil)
	} else {
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.housing_changed", map[string]kernel.ParamValue{
			"Mode": kernel.RefParam(kernel.NewTextRef("modern.housing_mode."+p.Mode, nil)),
		}), nil)
	}
	return nil
}

// --- 2. SellProperty ---

type SellPropertyPayload struct {
	PropertyID kernel.EntityID `json:"property_id"`
}

type propertyLienPayoff struct {
	LoanEntityID kernel.EntityID
	ContractID   kernel.ContractID
	LenderID     kernel.EntityID
	Currency     kernel.ResourceID
	PayoffAmount kernel.Amount
}

type sellPropertyPlan struct {
	ActorID         kernel.EntityID
	PropertyID      kernel.EntityID
	RelID           kernel.RelationID
	CityID          kernel.EntityID
	Currency        kernel.ResourceID
	ResCcy          kernel.ResourceID
	HHPoolID        kernel.EntityID
	DepthUSD        kernel.Amount
	GrossValue      kernel.Amount
	ClosingFee      kernel.Amount
	NetProceeds     kernel.Amount
	CoOwnerID       kernel.EntityID
	CoOwnerProceeds kernel.Amount
	TreasuryID      kernel.EntityID
	TaxArrears      kernel.Amount
	HostCGT         kernel.Amount
	CGTTreasuryID   kernel.EntityID
	USCGTResidual   kernel.Amount
	USCGTTreasuryID kernel.EntityID
	Liens           []propertyLienPayoff
	LoanPayoff      kernel.Amount
	CostBasis       kernel.Amount
	WasPrimary      bool
	OccupiedByBizID kernel.EntityID
}

type sellPropertyHandler struct{ eng *Engine }

func (h *sellPropertyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SellPropertyPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if p.PropertyID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.select_property", Detail: "select an owned property"}
	}
	rels := state.Graph.FindBetween(actor.ID, p.PropertyID, kernel.RelOwns)
	if len(rels) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: property %d not owned", ErrInvalidCommand, p.PropertyID)
	}
	propEnt := state.Entities.Get(p.PropertyID)
	if propEnt == nil || !propEnt.Alive || propEnt.Kind != kernel.KindProperty {
		return ActionPlan{}, fmt.Errorf("%w: property not active", ErrInvalidCommand)
	}
	prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, h.eng.Components, modern.CompProperty)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing property component", ErrInvalidCommand)
	}
	if prop.FrozenByCountryID != 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Property frozen by sanctions",
			PrereqTextRU: "Недвижимость заморожена санкциями",
			Detail:       "sanctions_asset_frozen",
		}
	}
	hhPool := kernel.EntityID(0)
	var propCountryID kernel.EntityID
	treasuryID := resCC.TreasuryID
	depth := kernel.Amount(1_000_000_000)
	if cEnt := state.Entities.Get(prop.CityID); cEnt != nil {
		if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, h.eng.Components, modern.CompCity); hasC {
			propCountryID = ci.CountryID
			if ci.MonthlyDepthUSD > 0 {
				depth = ci.MonthlyDepthUSD
			}
			if ctEnt := state.Entities.Get(ci.CountryID); ctEnt != nil {
				if pCC, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, h.eng.Components, modern.CompCountry); hasCC {
					hhPool = pCC.HouseholdPoolID
					if pCC.TreasuryID != 0 {
						treasuryID = pCC.TreasuryID
					}
				}
			}
		}
	}

	gross := prop.CurrentValue
	if gross <= 0 {
		gross = prop.PurchasePrice
	}
	closingFee, _ := kernel.MulDiv(gross, 6, 100)
	netProceeds := gross - closingFee

	// E-P0-6: Scan ALL unique RelOwes liens attached to this property (senior mortgage, HELOC, reverse mortgage, construction loan).
	seenLiens := make(map[kernel.EntityID]struct{})
	var liens []propertyLienPayoff
	var loanPayoff kernel.Amount
	addLien := func(lid kernel.EntityID) {
		if lid == 0 {
			return
		}
		if _, dup := seenLiens[lid]; dup {
			return
		}
		seenLiens[lid] = struct{}{}
		lEnt := state.Entities.Get(lid)
		if lEnt == nil || !lEnt.Alive {
			return
		}
		lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan)
		if !okL {
			return
		}
		payoff := lc.RemainingPrincipal
		if lc.ContractID != 0 && state.Contracts != nil {
			if mc := state.Contracts.Get(lc.ContractID); mc != nil && mc.ArrearsAmount > 0 {
				payoff += mc.ArrearsAmount
			}
		}
		lender := lc.LenderID
		if lender == 0 {
			lender = hhPool
		}
		lienCcy := lc.Currency
		if lienCcy == "" {
			lienCcy = prop.Currency
		}
		liens = append(liens, propertyLienPayoff{
			LoanEntityID: lid,
			ContractID:   lc.ContractID,
			LenderID:     lender,
			Currency:     lienCcy,
			PayoffAmount: payoff,
		})
		loanPayoff += modern.ConvertCurrencyFX(state, payoff, lienCcy, prop.Currency)
	}
	addLien(prop.LoanEntityID)
	addLien(prop.HELOCLoanID)
	for _, lid := range modern.SortedLoanIDsForActor(state, actor.ID) {
		if lEnt := state.Entities.Get(lid); lEnt != nil && lEnt.Alive {
			if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan); okL && lc.CollateralEntityID == p.PropertyID {
				addLien(lid)
			}
		}
	}

	taxArrearsPayoff := prop.TaxArrears
	distributableNet := netProceeds - loanPayoff - taxArrearsPayoff
	var coOwnerID kernel.EntityID
	var coOwnerProceeds kernel.Amount
	actorShareBps := int64(10_000)
	if prop.CoOwnerID != 0 && prop.CoOwnerShareBps > 0 && prop.CoOwnerShareBps < 10_000 {
		if coEnt := state.Entities.Get(prop.CoOwnerID); coEnt != nil && coEnt.Alive {
			coOwnerID = prop.CoOwnerID
			actorShareBps = 10_000 - prop.CoOwnerShareBps
			if distributableNet > 0 {
				if coAmt, mErr := kernel.MulDiv(distributableNet, prop.CoOwnerShareBps, 10_000); mErr == nil && coAmt > 0 {
					coOwnerProceeds = coAmt
				}
			}
		}
	}

	shortfall := loanPayoff + taxArrearsPayoff - netProceeds
	if shortfall > 0 && !canAffordWithAutoFX(state, actor.ID, prop.Currency, resCC.Currency, shortfall) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: shortfall,
			RequiredCcy:   prop.Currency,
			Detail:        "insufficient funds to cover underwater mortgage payoff",
		}
	}

	bal := state.Ledger.Balance(actor.ID, prop.Currency)
	actorNetPreCGT := netProceeds - coOwnerProceeds
	availForCGT := max(min(actorNetPreCGT-loanPayoff-taxArrearsPayoff, bal+actorNetPreCGT-loanPayoff-taxArrearsPayoff), 0)
	costBasis := prop.PurchasePrice + prop.PurchaseStampDuty + prop.RenovationCostBasis
	var hostCGT, usCGT kernel.Amount
	var hostCGTTreasury, usCGTTreasury kernel.EntityID
	if !prop.IsPrimary && netProceeds > costBasis && availForCGT > 0 {
		gain := netProceeds - costBasis
		if actorShareBps < 10_000 {
			if shGain, mErr := kernel.MulDiv(gain, actorShareBps, 10_000); mErr == nil {
				gain = shGain
			}
		}
		acqTick := prop.AcquiredTick
		if acqTick == 0 && len(rels) > 0 {
			if r := state.Graph.Get(rels[0]); r != nil {
				acqTick = r.CreatedAt
			}
		}
		heldMo := max(int(state.Clock.Tick-acqTick), 0)
		hostCGT, hostCGTTreasury, usCGT, usCGTTreasury = modern.ComputeCapitalGainsTaxSplitWithHolding(
			state, h.eng.Components, pc, propCountryID, gain, heldMo, true,
		)
		totalCGT := hostCGT + usCGT
		if totalCGT > availForCGT {
			hostCGT = min(hostCGT, availForCGT)
			usCGT = min(usCGT, max(availForCGT-hostCGT, 0))
		}
	}

	netCash := actorNetPreCGT - loanPayoff - taxArrearsPayoff - hostCGT - usCGT
	deltaStr := "+" + h.eng.FormatDisplayMoney(netCash, prop.Currency)
	if netCash < 0 {
		deltaStr = "-" + h.eng.FormatDisplayMoney(-netCash, prop.Currency)
	}
	return ActionPlan{
		CommandType: CmdSellProperty,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.property_sale", nil),
			Before: h.eng.FormatDisplayMoney(bal, prop.Currency),
			After:  h.eng.FormatDisplayMoney(bal+netCash, prop.Currency),
			Delta:  deltaStr,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: sellPropertyPlan{
			ActorID:         actor.ID,
			PropertyID:      p.PropertyID,
			RelID:           rels[0],
			CityID:          prop.CityID,
			Currency:        prop.Currency,
			ResCcy:          resCC.Currency,
			HHPoolID:        hhPool,
			DepthUSD:        depth,
			GrossValue:      gross,
			ClosingFee:      closingFee,
			NetProceeds:     netProceeds,
			CoOwnerID:       coOwnerID,
			CoOwnerProceeds: coOwnerProceeds,
			TreasuryID:      treasuryID,
			TaxArrears:      taxArrearsPayoff,
			HostCGT:         hostCGT,
			CGTTreasuryID:   hostCGTTreasury,
			USCGTResidual:   usCGT,
			USCGTTreasuryID: usCGTTreasury,
			Liens:           liens,
			LoanPayoff:      loanPayoff,
			CostBasis:       costBasis,
			WasPrimary:      prop.IsPrimary,
			OccupiedByBizID: prop.OccupiedByBusinessID,
		},
	}, nil
}

func (h *sellPropertyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sellPropertyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sell_property plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	actorGrossTransfer := p.NetProceeds - p.CoOwnerProceeds
	if actorGrossTransfer > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Currency, actorGrossTransfer, "property:sale", true); err != nil {
			return err
		}
	}
	if p.CoOwnerProceeds > 0 && p.CoOwnerID != 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.CoOwnerID, p.Currency, p.CoOwnerProceeds, "property:sale_co_owner", true); err != nil {
			return err
		}
	}
	if p.TaxArrears > 0 && p.TreasuryID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.ResCcy, p.TaxArrears, depth, "property:tax_arrears_sale"); err != nil {
			return err
		}
	}
	if p.HostCGT > 0 && p.CGTTreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.CGTTreasuryID, p.Currency, p.HostCGT, "tax:property_cap_gains", false); err != nil {
			return err
		}
	}
	if p.USCGTResidual > 0 && p.USCGTTreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.USCGTTreasuryID, p.Currency, p.USCGTResidual, "tax:us_cbt_property_cap_gains", false); err != nil {
			return err
		}
	}
	needRebuild := false
	for _, lien := range p.Liens {
		if lien.PayoffAmount > 0 && lien.LenderID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, lien.LenderID, lien.Currency, p.Currency, lien.PayoffAmount, depth, "loan:property_sale_payoff"); err != nil {
				return err
			}
		}
		if lien.LoanEntityID != 0 {
			if lEnt := ws.Entities.Get(lien.LoanEntityID); lEnt != nil {
				if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, ctx.Components, modern.CompLoan); okL {
					lc.RemainingPrincipal = 0
					lc.CoBorrowerID = 0
					lc.CoBorrowerShareBps = 0
					_ = kernel.SetComponent(lEnt, ctx.Components, modern.CompLoan, lc)
				}
				lEnt.Alive = false
			}
		}
		if lien.ContractID != 0 {
			if c := ws.Contracts.Get(lien.ContractID); c != nil {
				c.Active = false
				c.ArrearsAmount = 0
				needRebuild = true
			}
		}
	}
	if needRebuild {
		ws.Contracts.RebuildIndexes()
	}
	if !p.WasPrimary {
		if actorEnt := ws.Entities.Get(p.ActorID); actorEnt != nil {
			if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actorEnt, ctx.Components, modern.CompPerson); okP {
				modern.BookCapitalGainOrLoss(&pc.TaxLedger, ws.Clock.Year(ws.Clock.Tick), ws.Clock.Tick, p.Currency, 0, p.NetProceeds, p.CostBasis)
				_ = kernel.SetComponent(actorEnt, ctx.Components, modern.CompPerson, pc)
			}
		}
	}
	if p.OccupiedByBizID != 0 {
		if bEnt := ws.Entities.Get(p.OccupiedByBizID); bEnt != nil && bEnt.Alive {
			if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, ctx.Components, modern.CompFirm); hasF && fc.PremisesPropertyID == p.PropertyID {
				fc.PremisesPropertyID = 0
				_ = kernel.SetComponent(bEnt, ctx.Components, modern.CompFirm, fc)
			}
		}
	}
	ws.Graph.Remove(p.RelID)
	if pEnt := ws.Entities.Get(p.PropertyID); pEnt != nil {
		pEnt.Alive = false
	}

	if actor := ws.Entities.Get(p.ActorID); actor != nil {
		if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okP && p.WasPrimary {
			if !h.eng.actorOwnsPrimaryHome(p.ActorID, pc.ResidenceCityID) && pc.HousingMode == modern.HousingOwnedPrimary {
				if actorHasLivingLocalParent(ws, ctx.Components, p.ActorID, pc.ResidenceCityID) {
					pc.HousingMode = modern.HousingParents
				} else {
					pc.HousingMode = modern.HousingRoommates
				}
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			}
		}
	}
	h.revokeInvestorVisaOnPropertySale(ctx, p)
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_sold", map[string]kernel.ParamValue{
		"City": kernel.EntityParam(p.CityID),
	}), nil)
	return nil
}

func (h *sellPropertyHandler) revokeInvestorVisaOnPropertySale(ctx *kernel.TickContext, p sellPropertyPlan) {
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return
	}
	changed := false
	for i := range pc.ActiveVisas {
		v := &pc.ActiveVisas[i]
		if v.LockedAssetID == p.PropertyID && (v.Kind == modern.VisaInvestor || v.Kind == modern.VisaPermanentRes) {
			if altID := h.eng.findQualifyingGoldenVisaProperty(ws, p.ActorID, v.CountryISO3, p.PropertyID, 0); altID != 0 {
				v.LockedAssetID = altID
				changed = true
				continue
			}
			if v.Kind == modern.VisaInvestor && v.GraceUntilTick == 0 {
				v.GraceUntilTick = ws.Clock.Tick + 3
				changed = true
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.visa_revoked_asset", map[string]kernel.ParamValue{
					"Country": kernel.EntityParam(v.CountryID),
					"Months":  kernel.IntParam(3),
				}), nil)
			}
		}
	}
	if changed {
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	}
}

// --- 3. SetPropertyRent ---

type SetPropertyRentPayload struct {
	PropertyID  kernel.EntityID `json:"property_id"`
	RentAskMult float64         `json:"rent_ask_mult"` // 0.85..1.15
}

type setPropertyRentPlan struct {
	ActorID    kernel.EntityID
	PropertyID kernel.EntityID
	PrevMult   float64
	NextMult   float64
}

type setPropertyRentHandler struct{ eng *Engine }

func (h *setPropertyRentHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetPropertyRentPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if p.PropertyID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.select_property", Detail: "select an owned property"}
	}
	if len(state.Graph.FindBetween(actor.ID, p.PropertyID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: property %d not owned", ErrInvalidCommand, p.PropertyID)
	}
	propEnt := state.Entities.Get(p.PropertyID)
	prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, h.eng.Components, modern.CompProperty)
	if !ok || !propEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: property not active", ErrInvalidCommand)
	}
	if prop.IsPrimary || prop.OccupiedByBusinessID != 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Rental property",
			PrereqTextRU: "Арендный объект",
			Detail:       "cannot set external rent ask on primary or self-occupied CRE property",
		}
	}
	nextMult := clampFloat(p.RentAskMult, 0.85, 1.15)
	prevMult := prop.RentAskMult
	if prevMult <= 0 {
		prevMult = 1.0
	}
	return ActionPlan{
		CommandType: CmdSetPropertyRent,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.rent_ask", nil),
			Before: fmt.Sprintf("%.0f%%", prevMult*100),
			After:  fmt.Sprintf("%.0f%%", nextMult*100),
			Delta:  fmt.Sprintf("%+.0f%%", (nextMult-prevMult)*100),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setPropertyRentPlan{ActorID: actor.ID, PropertyID: p.PropertyID, PrevMult: prevMult, NextMult: nextMult},
	}, nil
}

func (h *setPropertyRentHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setPropertyRentPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_property_rent plan", ErrInvalidCommand)
	}
	ent := ctx.State.Entities.Get(p.PropertyID)
	prop, _, _ := kernel.GetComponent[modern.PropertyComponent](ent, ctx.Components, modern.CompProperty)
	prop.RentAskMult = p.NextMult
	return kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop)
}

// --- 4. RepairProperty ---

type RepairPropertyPayload struct {
	PropertyID kernel.EntityID `json:"property_id"`
}

type repairPropertyPlan struct {
	ActorID    kernel.EntityID
	PropertyID kernel.EntityID
	Currency   kernel.ResourceID
	ResCcy     kernel.ResourceID
	HHPoolID   kernel.EntityID
	DepthUSD   kernel.Amount
	Cost       kernel.Amount
	PropIndex  float64
	CPIIndex   float64
}

type repairPropertyHandler struct{ eng *Engine }

func (h *repairPropertyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RepairPropertyPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if p.PropertyID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.select_property", Detail: "select an owned property"}
	}
	if len(state.Graph.FindBetween(actor.ID, p.PropertyID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: property %d not owned", ErrInvalidCommand, p.PropertyID)
	}
	propEnt := state.Entities.Get(p.PropertyID)
	prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, h.eng.Components, modern.CompProperty)
	if !ok || !propEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: property not active", ErrInvalidCommand)
	}
	cond := prop.Condition
	if cond <= 0 {
		cond = 100
	}
	if cond >= 99.5 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "property already in mint condition"}
	}
	cost := modern.ComputePropertyRepairCost(prop.CurrentValue, cond)
	hhPool := resCC.HouseholdPoolID
	depth := kernel.Amount(1_000_000_000)
	propIdx := 1.0
	cpiIdx := 1.0
	if cEnt := state.Entities.Get(prop.CityID); cEnt != nil {
		if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, h.eng.Components, modern.CompCity); hasC {
			if ci.PropertyIndex > 0 {
				propIdx = ci.PropertyIndex
			}
			if ci.MonthlyDepthUSD > 0 {
				depth = ci.MonthlyDepthUSD
			}
			if ctEnt := state.Entities.Get(ci.CountryID); ctEnt != nil {
				if pCC, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, h.eng.Components, modern.CompCountry); hasCC {
					if pCC.HouseholdPoolID != 0 {
						hhPool = pCC.HouseholdPoolID
					}
					if pCC.CPIIndex > 0 {
						cpiIdx = pCC.CPIIndex
					}
				}
			}
		}
	}
	if !canAffordWithAutoFX(state, actor.ID, prop.Currency, resCC.Currency, cost) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: cost,
			RequiredCcy:   prop.Currency,
			Detail:        "insufficient funds for property repair",
		}
	}
	return ActionPlan{
		CommandType: CmdRepairProperty,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.property_repair", nil),
			Before: fmt.Sprintf("%.0f%%", cond),
			After:  "100%",
			Delta:  "-" + h.eng.FormatDisplayMoney(cost, prop.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: repairPropertyPlan{
			ActorID: actor.ID, PropertyID: p.PropertyID, Currency: prop.Currency, ResCcy: resCC.Currency,
			HHPoolID: hhPool, DepthUSD: depth, Cost: cost, PropIndex: propIdx, CPIIndex: cpiIdx,
		},
	}, nil
}

func (h *repairPropertyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(repairPropertyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid repair_property plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.Cost > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.ResCcy, p.Cost, p.DepthUSD, "property:repair"); err != nil {
			return err
		}
	}
	ent := ws.Entities.Get(p.PropertyID)
	prop, _, _ := kernel.GetComponent[modern.PropertyComponent](ent, ctx.Components, modern.CompProperty)
	prop.Condition = 100.0
	prop.CurrentValue = modern.ComputePropertyCurrentValueWithCPI(prop, p.PropIndex, p.CPIIndex)
	if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_repair", map[string]kernel.ParamValue{
		"Property": kernel.EntityParam(p.PropertyID),
		"Amount":   kernel.MoneyValParam(p.Cost, p.Currency),
	}), nil)
	return nil
}

// --- 5. RenovateProperty ---

type RenovatePropertyPayload struct {
	PropertyID  kernel.EntityID `json:"property_id"`
	TargetLevel int             `json:"target_level"` // 1 or 2
}

type renovatePropertyPlan struct {
	ActorID        kernel.EntityID
	PropertyID     kernel.EntityID
	TargetLevel    int
	DurationMonths int
	Currency       kernel.ResourceID
	ResCcy         kernel.ResourceID
	HHPoolID       kernel.EntityID
	DepthUSD       kernel.Amount
	Cost           kernel.Amount
	PropIndex      float64
	CPIIndex       float64
}

type renovatePropertyHandler struct{ eng *Engine }

func (h *renovatePropertyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RenovatePropertyPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if p.PropertyID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.select_property", Detail: "select an owned property"}
	}
	if len(state.Graph.FindBetween(actor.ID, p.PropertyID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: property %d not owned", ErrInvalidCommand, p.PropertyID)
	}
	propEnt := state.Entities.Get(p.PropertyID)
	prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, h.eng.Components, modern.CompProperty)
	if !ok || !propEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: property not active", ErrInvalidCommand)
	}
	if modern.IsLandAgriPropertyClass(prop.PropertyClass) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "raw land cannot be renovated"}
	}
	if prop.PendingRenovationLevel > 0 && state.Clock.Tick < prop.RenovationLockUntil {
		rem := max(int(prop.RenovationLockUntil-state.Clock.Tick), 1)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "renovation already in progress"}
	}
	target := p.TargetLevel
	if target == 0 {
		target = prop.RenovationLevel + 1
	}
	if target < 1 || target > 2 || target <= prop.RenovationLevel {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "already at requested or max renovation tier"}
	}
	var cost kernel.Amount
	for lvl := prop.RenovationLevel; lvl < target; lvl++ {
		cost += modern.ComputePropertyRenovationCost(prop.CurrentValue, lvl)
	}
	durMonths := modern.ComputeRenovationDurationMonths(prop.RenovationLevel, target, prop.DistressedPurchase)
	hhPool := resCC.HouseholdPoolID
	depth := kernel.Amount(1_000_000_000)
	propIdx := 1.0
	cpiIdx := 1.0
	if cEnt := state.Entities.Get(prop.CityID); cEnt != nil {
		if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, h.eng.Components, modern.CompCity); hasC {
			if ci.PropertyIndex > 0 {
				propIdx = ci.PropertyIndex
			}
			if ci.MonthlyDepthUSD > 0 {
				depth = ci.MonthlyDepthUSD
			}
			if ctEnt := state.Entities.Get(ci.CountryID); ctEnt != nil {
				if pCC, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, h.eng.Components, modern.CompCountry); hasCC {
					if pCC.HouseholdPoolID != 0 {
						hhPool = pCC.HouseholdPoolID
					}
					if pCC.CPIIndex > 0 {
						cpiIdx = pCC.CPIIndex
					}
				}
			}
		}
	}
	if !canAffordWithAutoFX(state, actor.ID, prop.Currency, resCC.Currency, cost) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: cost,
			RequiredCcy:   prop.Currency,
			Detail:        "insufficient funds for property renovation",
		}
	}
	return ActionPlan{
		CommandType: CmdRenovateProperty,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.property_renovate", nil),
			Before: fmt.Sprintf("L%d", prop.RenovationLevel),
			After:  fmt.Sprintf("L%d (%dm)", target, durMonths),
			Delta:  "-" + h.eng.FormatDisplayMoney(cost, prop.Currency),
			DeltaRef: textRefPtr("modern.preview.renovate_dur_cost", map[string]kernel.ParamValue{
				"Months": kernel.IntParam(int64(durMonths)),
				"Cost":   kernel.StrParam(h.eng.FormatDisplayMoney(cost, prop.Currency)),
			}),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: renovatePropertyPlan{
			ActorID: actor.ID, PropertyID: p.PropertyID, TargetLevel: target, DurationMonths: durMonths,
			Currency: prop.Currency, ResCcy: resCC.Currency,
			HHPoolID: hhPool, DepthUSD: depth, Cost: cost, PropIndex: propIdx, CPIIndex: cpiIdx,
		},
	}, nil
}

func (h *renovatePropertyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(renovatePropertyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid renovate_property plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.Cost > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.ResCcy, p.Cost, p.DepthUSD, "property:renovate"); err != nil {
			return err
		}
	}
	ent := ws.Entities.Get(p.PropertyID)
	prop, _, _ := kernel.GetComponent[modern.PropertyComponent](ent, ctx.Components, modern.CompProperty)
	prop.RenovationCostBasis += p.Cost
	savedMode := modern.NormalizePropertyUseMode(prop)
	prop.SavedUseMode = savedMode
	prop.PendingRenovationLevel = p.TargetLevel
	prop.RenovationLockUntil = ws.Clock.Tick + kernel.Tick(p.DurationMonths)
	prop.RenovationOverrunFired = false
	if !prop.IsPrimary && prop.OccupiedByBusinessID == 0 {
		prop.UseMode = modern.PropUseRenovating
	}
	if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
		return err
	}
	return nil
}

// --- 6. AssignBusinessPremises ---

type AssignBusinessPremisesPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
	PropertyID kernel.EntityID `json:"property_id"` // 0 unassigns current own-CRE premises
}

type assignBusinessPremisesPlan struct {
	ActorID       kernel.EntityID
	BusinessID    kernel.EntityID
	PropertyID    kernel.EntityID
	OldPropertyID kernel.EntityID
}

type assignBusinessPremisesHandler struct{ eng *Engine }

func (h *assignBusinessPremisesHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AssignBusinessPremisesPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if p.BusinessID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.select_business", Detail: "select an owned business"}
	}
	if len(state.Graph.FindBetween(actor.ID, p.BusinessID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: business %d not owned", ErrInvalidCommand, p.BusinessID)
	}
	bizEnt := state.Entities.Get(p.BusinessID)
	if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
		return ActionPlan{}, fmt.Errorf("%w: invalid business", ErrInvalidCommand)
	}
	fc, ok, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing firm component", ErrInvalidCommand)
	}

	if p.PropertyID != 0 {
		if len(state.Graph.FindBetween(actor.ID, p.PropertyID, kernel.RelOwns)) == 0 {
			return ActionPlan{}, fmt.Errorf("%w: property %d not owned", ErrInvalidCommand, p.PropertyID)
		}
		propEnt := state.Entities.Get(p.PropertyID)
		prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, h.eng.Components, modern.CompProperty)
		if !okP || !propEnt.Alive || !modern.IsCommercialPropertyClass(prop.PropertyClass) {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Commercial property",
				PrereqTextRU: "Коммерческий объект",
				Detail:       "must assign a commercial real estate property",
			}
		}
		if prop.CityID != fc.CityID {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Same city",
				PrereqTextRU: "Тот же город",
				Detail:       "commercial premises must be in business city",
			}
		}
		if !modern.IsBusinessCompatibleWithCRE(fc.SectorID, fc.Archetype, prop.PropertyClass) {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Sector fit",
				PrereqTextRU: "Совместимый профиль",
				Detail:       "commercial property class incompatible with business sector",
			}
		}
		if prop.OccupiedByBusinessID != 0 && prop.OccupiedByBusinessID != p.BusinessID {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "commercial property already occupied by another business"}
		}
		modern.NormalizePropertyDefaults(&prop, 1.0)
		if fc.Headcount > prop.CapacityHeadcount {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: fmt.Sprintf("Cap %d+", fc.Headcount),
				PrereqTextRU: fmt.Sprintf("Вместимость %d+", fc.Headcount),
				Detail:       "commercial property capacity smaller than business headcount",
			}
		}
	}

	beforeStrEN := "Market Lease"
	beforeRef := textRefPtr("modern.preview.market_lease", nil)
	if fc.PremisesPropertyID != 0 {
		beforeStrEN = "Own CRE"
		beforeRef = textRefPtr("modern.preview.own_cre", nil)
	}
	afterStrEN := "Market Lease"
	afterRef := textRefPtr("modern.preview.market_lease", nil)
	if p.PropertyID != 0 {
		carryPct := int64(35)
		if spec, okArch := modern.LookupBusinessArchetype(fc.Archetype); okArch && spec.OwnedCRECarryPct > 0 {
			carryPct = spec.OwnedCRECarryPct
		}
		afterStrEN = fmt.Sprintf("Own CRE (%d%% Carry)", carryPct)
		afterRef = textRefPtr("modern.preview.own_cre_carry", map[string]kernel.ParamValue{"Pct": kernel.IntParam(carryPct)})
	}

	return ActionPlan{
		CommandType: CmdAssignBusinessPremises,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.premises", nil),
			Before:    beforeStrEN,
			BeforeRef: beforeRef,
			After:     afterStrEN,
			AfterRef:  afterRef,
			Delta:     "CRE",
			DeltaRef:  textRefPtr("modern.preview.cre", nil),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: assignBusinessPremisesPlan{
			ActorID: actor.ID, BusinessID: p.BusinessID, PropertyID: p.PropertyID, OldPropertyID: fc.PremisesPropertyID,
		},
	}, nil
}

func (h *assignBusinessPremisesHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(assignBusinessPremisesPlan)
	if !ok {
		return fmt.Errorf("%w: invalid assign_business_premises plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.OldPropertyID != 0 && p.OldPropertyID != p.PropertyID {
		if oldEnt := ws.Entities.Get(p.OldPropertyID); oldEnt != nil && oldEnt.Alive {
			if oldProp, okO, _ := kernel.GetComponent[modern.PropertyComponent](oldEnt, ctx.Components, modern.CompProperty); okO && oldProp.OccupiedByBusinessID == p.BusinessID {
				oldProp.OccupiedByBusinessID = 0
				oldProp.VacantMonths = 2
				_ = kernel.SetComponent(oldEnt, ctx.Components, modern.CompProperty, oldProp)
			}
		}
	}
	bizEnt := ws.Entities.Get(p.BusinessID)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	fc.PremisesPropertyID = p.PropertyID
	if err := kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc); err != nil {
		return err
	}
	if p.PropertyID != 0 {
		if propEnt := ws.Entities.Get(p.PropertyID); propEnt != nil && propEnt.Alive {
			if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty); okP {
				prop.OccupiedByBusinessID = p.BusinessID
				prop.VacantMonths = 0
				prop.LeaseMonthsLeft = 0
				prop.ManagedByAgency = false
				if err := kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, prop); err != nil {
					return err
				}
			}
		}
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.premises_updated", map[string]kernel.ParamValue{
		"Business": kernel.EntityParam(p.BusinessID),
	}), nil)
	return nil
}

func (e *Engine) sortedOwnedPropertyIDs(actorID kernel.EntityID) []kernel.EntityID {
	var ids []kernel.EntityID
	for _, edge := range e.State.Graph.Outgoing(actorID, kernel.RelOwns) {
		if ent := e.State.Entities.Get(edge.To); ent != nil && ent.Alive && ent.Kind == kernel.KindProperty {
			ids = append(ids, ent.ID)
		}
	}
	slices.Sort(ids)
	return ids
}
