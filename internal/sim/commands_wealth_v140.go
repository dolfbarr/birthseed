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
	CmdEstablishFamilyOffice = "modern:cmd:establish_family_office"
	CmdFundFamilyOffice      = "modern:cmd:fund_family_office"
	CmdRaiseFOLPCapital      = "modern:cmd:raise_fo_lp_capital"
	CmdFOAllocate            = "modern:cmd:fo_allocate"
	CmdStartLandDevelopment  = "modern:cmd:start_land_development"
	CmdDrawHELOC             = "modern:cmd:draw_heloc"
	CmdRepayHELOC            = "modern:cmd:repay_heloc"
	CmdHarvestTaxLoss        = "modern:cmd:harvest_tax_loss"
)

func (e *Engine) registerWealthV140Commands() {
	e.RegisterCommand(CmdEstablishFamilyOffice, &establishFamilyOfficeHandler{eng: e})
	e.RegisterCommand(CmdFundFamilyOffice, &fundFamilyOfficeHandler{eng: e})
	e.RegisterCommand(CmdRaiseFOLPCapital, &raiseFOLPCapitalHandler{eng: e})
	e.RegisterCommand(CmdFOAllocate, &foAllocateHandler{eng: e})
	e.RegisterCommand(CmdStartLandDevelopment, &startLandDevelopmentHandler{eng: e})
	e.RegisterCommand(CmdDrawHELOC, &drawHELOCHandler{eng: e})
	e.RegisterCommand(CmdRepayHELOC, &repayHELOCHandler{eng: e})
	e.RegisterCommand(CmdHarvestTaxLoss, &harvestTaxLossHandler{eng: e})
}

// reconcileV140OnLoad backfills CountryComponent DebtToGDP/ForeignDebtShare/SovereignRating,
// converts legacy FirmComponent.DebtPrincipal > 0 into one CorpDebtTranche, and defaults CapTable VotingMult=1
// so v1.0.0–v1.3.0 JSON snapshots upgrade seamlessly without SnapshotFormatVersion bumps.
func (e *Engine) reconcileV140OnLoad() {
	if e == nil || e.State == nil {
		return
	}
	ws := e.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil {
			continue
		}
		if legacy, ok := ent.BaseStats["core:stat:compliance_risk"]; ok {
			if legacy > 0 {
				if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson); okP {
					if legacy > pc.ComplianceRisk {
						pc.ComplianceRisk = kernel.Clamp(legacy, 0, 100)
						_ = kernel.SetComponent(ent, e.Components, modern.CompPerson, pc)
					}
				}
			}
			delete(ent.BaseStats, "core:stat:compliance_risk")
		}
	}
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(cid)
		if ent == nil || !ent.Alive {
			continue
		}
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, e.Components, modern.CompCountry)
		if !ok {
			continue
		}
		dirty := false
		if cc.DebtToGDP <= 0 {
			d, fxS, _ := modern.DefaultSovereignFiscalForISO(cc.ISO3)
			cc.DebtToGDP = d
			cc.ForeignDebtShare = fxS
			dirty = true
		}
		if cc.SovereignRating == "" {
			pol := ent.BaseStats["modern:stat:policy_rate"]
			stab := ent.BaseStats["modern:stat:stability"]
			cpi := ent.BaseStats["modern:stat:inflation"]
			y := modern.SovereignBondYieldV140(pol, stab, cpi, 60, cc.DebtToGDP, cc.ForeignDebtShare, 0, modern.IsReserveCurrencyISO(cc.ISO3), cc.ISO3)
			cc.SovereignRating = modern.SovereignRatingFromSpread(y-pol, false)
			dirty = true
		}
		if dirty {
			_ = kernel.SetComponent(ent, e.Components, modern.CompCountry, cc)
		}
	}
	for _, bid := range ws.Entities.ByKind(kernel.KindBusiness) {
		ent := ws.Entities.Get(bid)
		if ent == nil || !ent.Alive {
			continue
		}
		fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ent, e.Components, modern.CompFirm)
		if !ok {
			continue
		}
		dirty := false
		if fc.DebtPrincipal > 0 && len(fc.DebtTranches) == 0 {
			var cid kernel.ContractID
			if ws.Contracts != nil {
				for _, c := range ws.Contracts.ActiveOutflows() {
					if c.Payer == bid && c.Kind == "corp_interest" {
						cid = c.ID
						break
					}
				}
			}
			fc.DebtTranches = []modern.CorpDebtTranche{{
				ID:                fmt.Sprintf("legacy_debt_%d", bid),
				Kind:              modern.CorpDebtTermLoan,
				Principal:         fc.DebtPrincipal,
				OriginalPrincipal: fc.DebtPrincipal,
				AnnualRate:        0.075,
				ContractID:        cid,
				LenderID:          e.CapPoolID,
				IssuedTick:        ent.CreatedAt,
				MaturityTick:      ws.Clock.Tick + 60,
			}}
			dirty = true
		}
		for i := range fc.CapTable {
			if fc.CapTable[i].VotingMult <= 0 {
				fc.CapTable[i].VotingMult = 1
				dirty = true
			}
		}
		if dirty {
			_ = kernel.SetComponent(ent, e.Components, modern.CompFirm, fc)
		}
	}
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		ent := ws.Entities.Get(mid)
		if ent == nil || !ent.Alive {
			continue
		}
		mc, ok, _ := kernel.GetComponent[modern.MarketComponent](ent, e.Components, modern.CompMarket)
		if ok && mc.IsCompanyListing && mc.TotalSharesMillis <= 0 {
			mc.TotalSharesMillis = 100_000_000
			_ = kernel.SetComponent(ent, e.Components, modern.CompMarket, mc)
		}
	}
}

// --- 1. CmdEstablishFamilyOffice ---

type EstablishFamilyOfficePayload struct {
	GPSeedAmount kernel.Amount `json:"gp_seed_amount"`
	Strategy     string        `json:"strategy,omitempty"`
}

type establishFOPlan struct {
	ActorID     kernel.EntityID
	CountryID   kernel.EntityID
	Currency    kernel.ResourceID
	HHPoolID    kernel.EntityID
	GPSeedLocal kernel.Amount
	LegalFee    kernel.Amount
	MonthlyOpEx kernel.Amount
	Strategy    string
}

type establishFamilyOfficeHandler struct{ eng *Engine }

func (h *establishFamilyOfficeHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p EstablishFamilyOfficePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.FamilyOfficeID != 0 {
		if foEnt := state.Entities.Get(pc.FamilyOfficeID); foEnt != nil && foEnt.Alive {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Family Office already established", PrereqTextRU: "Семейный офис уже создан", Detail: "fo_exists"}
		}
	}
	cpi := cc.CPIIndex
	if cpi <= 0 {
		cpi = 1.0
	}
	nwUSD := modern.EstimateNetWorthUSD(state, h.eng.Components, actor.ID)
	minNW := kernel.Amount(math.Round(float64(modern.FOMinNetWorthUSD) * cpi))
	if nwUSD < minNW {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Requires Net Worth >= $10M", PrereqTextRU: "Нужен капитал >= $10M", Detail: "fo_min_net_worth"}
	}
	minSeedUSD := kernel.Amount(math.Round(float64(modern.FOMinGPSeedUSD) * cpi))
	minSeedLocal := modern.ConvertCurrencyFX(state, minSeedUSD, kernel.ReserveCurrency, cc.Currency)
	seed := p.GPSeedAmount
	if seed <= 0 {
		seed = minSeedLocal
	}
	if seed < minSeedLocal {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Minimum GP seed $2M", PrereqTextRU: "Мин. капитал GP $2M", Detail: "fo_min_seed"}
	}
	feeUSD := kernel.Amount(math.Round(float64(modern.FOSetupLegalFeeUSD) * cpi))
	feeLocal := modern.ConvertCurrencyFX(state, feeUSD, kernel.ReserveCurrency, cc.Currency)
	opexUSD := kernel.Amount(math.Round(float64(modern.FOBaseMonthlyOpExUS) * cpi))
	opexLocal := modern.ConvertCurrencyFX(state, opexUSD, kernel.ReserveCurrency, cc.Currency)
	totalUpfront := seed + feeLocal
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, totalUpfront) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: totalUpfront, RequiredCcy: cc.Currency, Detail: "insufficient_funds"}
	}
	strat := p.Strategy
	if strat == "" {
		strat = modern.FOStrategyMultiAsset
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdEstablishFamilyOffice,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal-totalUpfront, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(totalUpfront, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: establishFOPlan{
			ActorID:     actor.ID,
			CountryID:   pc.ResidenceCountryID,
			Currency:    cc.Currency,
			HHPoolID:    cc.HouseholdPoolID,
			GPSeedLocal: seed,
			LegalFee:    feeLocal,
			MonthlyOpEx: opexLocal,
			Strategy:    strat,
		},
	}, nil
}

func (h *establishFamilyOfficeHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(establishFOPlan)
	if !ok {
		return fmt.Errorf("%w: invalid establish_fo plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	foEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindFamilyOffice,
		DefID:     fmt.Sprintf("modern:family_office:%d", p.ActorID),
		NameRef:   kernel.NewTextRef("modern.fo.default_name", nil),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, foEnt.ID, p.Currency, p.Currency, p.GPSeedLocal, 10_000_000_000, "fo:gp_seed"); err != nil {
		foEnt.Alive = false
		return err
	}
	if p.LegalFee > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.LegalFee, 10_000_000_000, "fo:setup_legal_fee"); err != nil {
			return err
		}
	}
	var opexCID kernel.ContractID
	if p.MonthlyOpEx > 0 && p.HHPoolID != 0 {
		opexC := ws.Contracts.Add(kernel.Contract{
			Kind:      "fo_opex",
			Direction: kernel.DirectionOutflow,
			Priority:  kernel.PriorityDiscretionary,
			Payer:     foEnt.ID,
			Payee:     p.HHPoolID,
			Resource:  p.Currency,
			Amount:    p.MonthlyOpEx,
			OnDefault: kernel.DefaultAccrueArrears,
			Active:    true,
			CreatedAt: ws.Clock.Tick,
		})
		opexCID = opexC.ID
	}
	if err := kernel.SetComponent(foEnt, ctx.Components, modern.CompFamilyOffice, modern.FamilyOfficeComponent{
		OwnerID:        p.ActorID,
		CountryID:      p.CountryID,
		Currency:       p.Currency,
		Tier:           modern.FOTierSFO,
		FoundedTick:    ws.Clock.Tick,
		GPCapital:      p.GPSeedLocal,
		OpExContractID: opexCID,
		Strategy:       p.Strategy,
	}); err != nil {
		return err
	}
	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: foEnt.ID, Kind: kernel.RelOwns, Strength: 100, CreatedAt: ws.Clock.Tick})
	pc.FamilyOfficeID = foEnt.ID
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.fo_established", map[string]kernel.ParamValue{
		"Amount": kernel.MoneyValParam(p.GPSeedLocal, p.Currency),
	}), nil)
	return nil
}

// --- 2. CmdFundFamilyOffice ---

type FundFamilyOfficePayload struct {
	FOID     kernel.EntityID `json:"fo_id,omitempty"`
	Amount   kernel.Amount   `json:"amount"`
	Withdraw bool            `json:"withdraw,omitempty"`
}

type fundFOPlan struct {
	ActorID      kernel.EntityID
	FOID         kernel.EntityID
	Currency     kernel.ResourceID
	Amount       kernel.Amount
	Withdraw     bool
	HostCGT      kernel.Amount
	TreasuryID   kernel.EntityID
	USCGT        kernel.Amount
	USTreasuryID kernel.EntityID
}

type fundFamilyOfficeHandler struct{ eng *Engine }

func (h *fundFamilyOfficeHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p FundFamilyOfficePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	foID := p.FOID
	if foID == 0 {
		foID = pc.FamilyOfficeID
	}
	foEnt := state.Entities.Get(foID)
	if foEnt == nil || !foEnt.Alive || foEnt.Kind != kernel.KindFamilyOffice {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "no_family_office"}
	}
	fo, ok, _ := kernel.GetComponent[modern.FamilyOfficeComponent](foEnt, h.eng.Components, modern.CompFamilyOffice)
	if !ok || fo.OwnerID != actor.ID {
		return ActionPlan{}, fmt.Errorf("%w: not FO owner", ErrInvalidCommand)
	}
	if p.Amount <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: amount must be > 0", ErrInvalidCommand)
	}
	var hostCGT, usCGT kernel.Amount
	var treasuryID, usTreasuryID kernel.EntityID
	if p.Withdraw {
		nav, liquid := modern.ComputeFamilyOfficeNAV(state, h.eng.Components, foID, fo.Currency)
		gpEq := modern.ComputeFamilyOfficeGPEquity(nav, fo)
		maxW := min(liquid, gpEq)
		// E-P0-8: Enforce GP minimum skin-in-the-game floor whenever external LPs are invested.
		if fo.ExternalLPCapital > 0 {
			minGPRequired := fo.ExternalLPCapital / modern.FOMaxLPToGPRatio
			minFloorLocal := modern.ConvertCurrencyFX(state, 10_000_000, kernel.ReserveCurrency, fo.Currency) // $100K USD floor
			if minGPRequired < minFloorLocal {
				minGPRequired = minFloorLocal
			}
			availAboveFloor := max(kernel.Amount(0), gpEq-minGPRequired)
			if p.Amount > availAboveFloor {
				return ActionPlan{}, &ActionBlockedError{
					Status:    wire.ActionStatusBlocked,
					PrereqKey: "modern.prereq.fo_gp_skin_in_game",
					Detail:    "fo_gp_skin_in_game_floor",
				}
			}
		}
		if p.Amount > maxW {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: p.Amount, RequiredCcy: fo.Currency, Detail: "fo_insufficient_gp_liquidity"}
		}
		// Tax realized profit portion exceeding contributed GP capital as capital gain.
		if p.Amount > fo.GPCapital {
			gain := p.Amount - fo.GPCapital
			hostCGT, treasuryID, usCGT, usTreasuryID = modern.ComputeCapitalGainsTaxSplitWithHolding(state, h.eng.Components, pc, fo.CountryID, gain, 12, false)
			if hostCGT+usCGT > p.Amount {
				hostCGT = min(hostCGT, p.Amount)
				usCGT = p.Amount - hostCGT
			}
		}
	} else {
		if !canAffordWithAutoFX(state, actor.ID, fo.Currency, cc.Currency, p.Amount) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: p.Amount, RequiredCcy: fo.Currency, Detail: "insufficient_funds"}
		}
	}
	bal := state.Ledger.Balance(actor.ID, fo.Currency)
	after := bal - p.Amount
	delta := "-" + h.eng.FormatDisplayMoney(p.Amount, fo.Currency)
	if p.Withdraw {
		netW := p.Amount - hostCGT - usCGT
		after = bal + netW
		delta = "+" + h.eng.FormatDisplayMoney(netW, fo.Currency)
	}
	return ActionPlan{
		CommandType: CmdFundFamilyOffice,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(fo.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, fo.Currency),
			After:  h.eng.FormatDisplayMoney(after, fo.Currency),
			Delta:  delta,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: fundFOPlan{
			ActorID: actor.ID, FOID: foID, Currency: fo.Currency, Amount: p.Amount, Withdraw: p.Withdraw,
			HostCGT: hostCGT, TreasuryID: treasuryID, USCGT: usCGT, USTreasuryID: usTreasuryID,
		},
	}, nil
}

func (h *fundFamilyOfficeHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(fundFOPlan)
	if !ok {
		return fmt.Errorf("%w: invalid fund_fo plan", ErrInvalidCommand)
	}
	ws := ctx.State
	foEnt := ws.Entities.Get(p.FOID)
	fo, okF, _ := kernel.GetComponent[modern.FamilyOfficeComponent](foEnt, ctx.Components, modern.CompFamilyOffice)
	if !okF || !foEnt.Alive {
		return fmt.Errorf("%w: FO not active", ErrInvalidCommand)
	}
	if p.Withdraw {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.FOID, p.ActorID, p.Currency, p.Amount, "fo:gp_withdrawal", false); err != nil {
			return err
		}
		if p.HostCGT > 0 && p.TreasuryID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.HostCGT, "tax:fo_gp_cgt", false); err != nil {
				return err
			}
		}
		if p.USCGT > 0 && p.USTreasuryID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.USTreasuryID, p.Currency, p.USCGT, "tax:us_cbt_cap_gains", false); err != nil {
				return err
			}
		}
		fo.GPCapital = max(kernel.Amount(0), fo.GPCapital-p.Amount)
	} else {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.FOID, p.Currency, p.Currency, p.Amount, 10_000_000_000, "fo:gp_deposit"); err != nil {
			return err
		}
		fo.GPCapital += p.Amount
	}
	return kernel.SetComponent(foEnt, ctx.Components, modern.CompFamilyOffice, fo)
}

// --- 3. CmdRaiseFOLPCapital ---

type RaiseFOLPCapitalPayload struct {
	FOID           kernel.EntityID `json:"fo_id,omitempty"`
	TargetLPAmount kernel.Amount   `json:"target_lp_amount"`
	Strategy       string          `json:"strategy,omitempty"`
}

type raiseFOLPPlan struct {
	ActorID     kernel.EntityID
	FOID        kernel.EntityID
	Currency    kernel.ResourceID
	RaiseAmount kernel.Amount
	Strategy    string
}

type raiseFOLPCapitalHandler struct{ eng *Engine }

func (h *raiseFOLPCapitalHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RaiseFOLPCapitalPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	foID := p.FOID
	if foID == 0 {
		foID = pc.FamilyOfficeID
	}
	foEnt := state.Entities.Get(foID)
	if foEnt == nil || !foEnt.Alive {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "no_family_office"}
	}
	fo, ok, _ := kernel.GetComponent[modern.FamilyOfficeComponent](foEnt, h.eng.Components, modern.CompFamilyOffice)
	if !ok || fo.OwnerID != actor.ID {
		return ActionPlan{}, fmt.Errorf("%w: not FO owner", ErrInvalidCommand)
	}
	if fo.LastFundraiseTick > 0 && state.Clock.Tick < fo.LastFundraiseTick+modern.FOFundraiseCooldown {
		left := int(fo.LastFundraiseTick + modern.FOFundraiseCooldown - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: left, Detail: "fo_fundraise_cooldown"}
	}
	// Unlock gate: 24m track record OR Reputation >= 70 + >=2 RelInvestor contacts.
	rep := actor.BaseStats["core:stat:reputation"]
	invCount := len(state.Graph.Outgoing(actor.ID, kernel.RelInvestor))
	hasTrack := state.Clock.Tick >= fo.FoundedTick+modern.FOMFOTrackMonths
	if !hasTrack && !(rep >= 70.0 && invCount >= 2) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Requires 24m SFO track record or Rep >= 70 & 2 investors",
			PrereqTextRU: "Нужен трек-рекорд 24 мес. или Реп. >= 70 и 2 инвестора",
			Detail:       "fo_mfo_prereq",
		}
	}
	_, mr, _ := modern.FindMacroRegime(state, h.eng.Components)
	_, hasCredit := modern.HasActiveShock(mr, modern.ShockCreditCrisis, fo.CountryID)
	gpUSD := modern.ConvertCurrencyFX(state, fo.GPCapital, fo.Currency, kernel.ReserveCurrency)
	maxRaiseUSD := modern.ComputeFOMaxLPFundraiseUSD(gpUSD, rep, hasCredit)
	curLPUSD := modern.ConvertCurrencyFX(state, fo.ExternalLPCapital, fo.Currency, kernel.ReserveCurrency)
	remCapUSD := max(kernel.Amount(0), maxRaiseUSD-curLPUSD)
	if remCapUSD <= 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "fo_lp_cap_reached"}
	}
	remCapLocal := modern.ConvertCurrencyFX(state, remCapUSD, kernel.ReserveCurrency, fo.Currency)
	raise := p.TargetLPAmount
	if raise <= 0 || raise > remCapLocal {
		raise = remCapLocal
	}
	strat := p.Strategy
	if strat == "" {
		strat = fo.Strategy
	}
	if strat == "" {
		strat = modern.FOStrategyMultiAsset
	}
	return ActionPlan{
		CommandType: CmdRaiseFOLPCapital,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.fo_aum", nil),
			Before: h.eng.FormatDisplayMoney(fo.ExternalLPCapital, fo.Currency),
			After:  h.eng.FormatDisplayMoney(fo.ExternalLPCapital+raise, fo.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(raise, fo.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: raiseFOLPPlan{
			ActorID:     actor.ID,
			FOID:        foID,
			Currency:    fo.Currency,
			RaiseAmount: raise,
			Strategy:    strat,
		},
	}, nil
}

func (h *raiseFOLPCapitalHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(raiseFOLPPlan)
	if !ok {
		return fmt.Errorf("%w: invalid raise_fo_lp plan", ErrInvalidCommand)
	}
	ws := ctx.State
	foEnt := ws.Entities.Get(p.FOID)
	fo, okF, _ := kernel.GetComponent[modern.FamilyOfficeComponent](foEnt, ctx.Components, modern.CompFamilyOffice)
	if !okF || !foEnt.Alive {
		return fmt.Errorf("%w: FO not active", ErrInvalidCommand)
	}
	capPool := h.eng.CapPoolID
	if capPool == 0 {
		capPool = modern.FindCapitalMarketsPoolID(ws)
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, capPool, p.FOID, p.Currency, p.RaiseAmount, "fo:lp_subscription", true); err != nil {
		return err
	}
	fo.Tier = modern.FOTierMFO
	fo.Strategy = p.Strategy
	fo.ExternalLPCommitted += p.RaiseAmount
	fo.ExternalLPCapital += p.RaiseAmount
	fo.ExternalLPNAV += p.RaiseAmount
	fo.HighWaterMark += p.RaiseAmount
	fo.PriorYearLPNAV = fo.ExternalLPNAV
	fo.LastFundraiseTick = ws.Clock.Tick
	_ = kernel.SetComponent(foEnt, ctx.Components, modern.CompFamilyOffice, fo)
	ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.fo_lp_raised", map[string]kernel.ParamValue{
		"Amount": kernel.MoneyValParam(p.RaiseAmount, p.Currency),
	}), nil)
	return nil
}

// --- 4. CmdFOAllocate ---

type FOAllocatePayload struct {
	FOID       kernel.EntityID `json:"fo_id,omitempty"`
	MarketID   kernel.EntityID `json:"market_id"`
	BuyAmount  kernel.Amount   `json:"buy_amount,omitempty"`
	SellMillis int64           `json:"sell_millis,omitempty"`
}

type foAllocatePlan struct {
	ActorID            kernel.EntityID
	FOID               kernel.EntityID
	MarketID           kernel.EntityID
	Currency           kernel.ResourceID
	BuyAmount          kernel.Amount
	BuyMillis          int64
	SellMillis         int64
	SellGross          kernel.Amount
	FlowUSD            kernel.Amount
	HostCapGainsTax    kernel.Amount
	USCapGainsResidual kernel.Amount
	TreasuryID         kernel.EntityID
	USTreasuryID       kernel.EntityID
	RelID              kernel.RelationID
}

type foAllocateHandler struct{ eng *Engine }

func (h *foAllocateHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p FOAllocatePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	foID := p.FOID
	if foID == 0 {
		foID = pc.FamilyOfficeID
	}
	foEnt := state.Entities.Get(foID)
	if foEnt == nil || !foEnt.Alive {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "no_family_office"}
	}
	fo, ok, _ := kernel.GetComponent[modern.FamilyOfficeComponent](foEnt, h.eng.Components, modern.CompFamilyOffice)
	if !ok || fo.OwnerID != actor.ID {
		return ActionPlan{}, fmt.Errorf("%w: not FO owner", ErrInvalidCommand)
	}
	mEnt := state.Entities.Get(p.MarketID)
	mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, h.eng.Components, modern.CompMarket)
	if !okM || mc.Price <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: invalid market", ErrInvalidCommand)
	}
	fx := state.Ledger.FXRates[mc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	if p.BuyAmount > 0 {
		millis, _ := kernel.MulDiv(p.BuyAmount, 1000, int64(mc.Price))
		if millis <= 0 {
			return ActionPlan{}, fmt.Errorf("%w: buy amount too small", ErrInvalidCommand)
		}
		baseCost, _ := kernel.MulDiv(mc.Price, int64(millis), 1000)
		flowUSD := kernel.Amount(math.Round(float64(baseCost) / fx))
		slipBps := 10_000 + computeEquitySlippageBps(mc.TickSignedFlowUSD, flowUSD, mc.MarketDepthUSD, true)
		actualCost, _ := kernel.MulDiv(baseCost, slipBps, 10_000)
		if !canAffordWithAutoFX(state, foID, mc.Currency, fo.Currency, actualCost) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: actualCost, RequiredCcy: mc.Currency, Detail: "fo_insufficient_cash"}
		}
		return ActionPlan{
			CommandType: CmdFOAllocate,
			GuaranteedDeltas: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.fo_aum", nil),
				Before: h.eng.FormatDisplayMoney(state.Ledger.Balance(foID, mc.Currency), mc.Currency),
				After:  h.eng.FormatDisplayMoney(state.Ledger.Balance(foID, mc.Currency)-actualCost, mc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(actualCost, mc.Currency),
			}},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: foAllocatePlan{
				ActorID: actor.ID, FOID: foID, MarketID: p.MarketID, Currency: mc.Currency,
				BuyAmount: actualCost, BuyMillis: int64(millis), FlowUSD: flowUSD,
			},
		}, nil
	}
	if p.SellMillis > 0 {
		rels := state.Graph.FindBetween(foID, p.MarketID, kernel.RelOwns)
		if len(rels) == 0 {
			return ActionPlan{}, fmt.Errorf("%w: FO does not hold market %d", ErrInvalidCommand, p.MarketID)
		}
		rel := state.Graph.Get(rels[0])
		if rel.Meta["frozen_by"] > 0 {
			return ActionPlan{}, &ActionBlockedError{
				Status:    wire.ActionStatusBlocked,
				PrereqKey: "modern.prereq.sanctions_asset_frozen",
				Detail:    "sanctions_asset_frozen",
			}
		}
		if mc.IsCompanyListing && mc.FounderID == actor.ID && state.Clock.Tick < mc.FounderLockupUntil {
			left := int(mc.FounderLockupUntil - state.Clock.Tick)
			return ActionPlan{}, &ActionBlockedError{
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: left,
				Detail:         "ipo_lockup",
			}
		}
		owned := int64(rel.Meta["qty_millis"])
		sellM := min(p.SellMillis, owned)
		if sellM <= 0 {
			return ActionPlan{}, fmt.Errorf("%w: nothing to sell", ErrInvalidCommand)
		}
		baseGross, _ := kernel.MulDiv(mc.Price, sellM, 1000)
		flowUSD := kernel.Amount(math.Round(float64(baseGross) / fx))
		sellSlipBps := computeEquitySlippageBps(mc.TickSignedFlowUSD, flowUSD, mc.MarketDepthUSD, false)
		gross, _ := kernel.MulDiv(baseGross, 10_000-sellSlipBps, 10_000)
		if gross <= 0 {
			return ActionPlan{}, fmt.Errorf("%w: proceeds too small", ErrInvalidCommand)
		}
		// E-P0-8: Enforce Capital Gains Tax on realized FO equity gains.
		var capTax, hostCapTax, usResidual kernel.Amount
		var treasuryID, usTreasuryID kernel.EntityID
		basisPortion := kernel.Amount(math.Round(rel.Meta["cost_basis"] * (float64(sellM) / math.Max(1, float64(owned)))))
		if gross > basisPortion {
			gain := gross - basisPortion
			if fo.TaxLedger != nil {
				availLoss := fo.TaxLedger.YTDRealizedLoss[mc.Currency] + fo.TaxLedger.LossCarryforward[mc.Currency]
				if availLoss >= gain {
					gain = 0
				} else {
					gain -= availLoss
				}
			}
			if gain > 0 {
				acqTick := rel.Meta["acquired_tick"]
				if acqTick <= 0 {
					acqTick = float64(rel.CreatedAt)
				}
				heldMonths := max(int(state.Clock.Tick)-int(math.Round(acqTick)), 0)
				hostCapTax, treasuryID, usResidual, usTreasuryID = modern.ComputeCapitalGainsTaxSplitWithHolding(state, h.eng.Components, pc, mc.CountryID, gain, heldMonths, false)
				capTax = hostCapTax + usResidual
				if capTax > gross {
					capTax = gross
					hostCapTax = min(hostCapTax, capTax)
					usResidual = capTax - hostCapTax
				}
			}
		}
		netProceeds := gross - capTax
		return ActionPlan{
			CommandType: CmdFOAllocate,
			GuaranteedDeltas: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.fo_aum", nil),
				Before: h.eng.FormatDisplayMoney(state.Ledger.Balance(foID, mc.Currency), mc.Currency),
				After:  h.eng.FormatDisplayMoney(state.Ledger.Balance(foID, mc.Currency)+netProceeds, mc.Currency),
				Delta:  "+" + h.eng.FormatDisplayMoney(netProceeds, mc.Currency),
			}},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: foAllocatePlan{
				ActorID: actor.ID, FOID: foID, MarketID: p.MarketID, Currency: mc.Currency,
				SellMillis: sellM, SellGross: gross, FlowUSD: flowUSD,
				HostCapGainsTax: hostCapTax, USCapGainsResidual: usResidual,
				TreasuryID: treasuryID, USTreasuryID: usTreasuryID, RelID: rels[0],
			},
		}, nil
	}
	return ActionPlan{}, fmt.Errorf("%w: specify buy_amount or sell_millis", ErrInvalidCommand)
}

func (h *foAllocateHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(foAllocatePlan)
	if !ok {
		return fmt.Errorf("%w: invalid fo_allocate plan", ErrInvalidCommand)
	}
	ws := ctx.State
	foEnt := ws.Entities.Get(p.FOID)
	fo, okF, _ := kernel.GetComponent[modern.FamilyOfficeComponent](foEnt, ctx.Components, modern.CompFamilyOffice)
	if !okF || !foEnt.Alive {
		return fmt.Errorf("%w: FO not active", ErrInvalidCommand)
	}
	capPool := h.eng.CapPoolID
	if capPool == 0 {
		capPool = modern.FindCapitalMarketsPoolID(ws)
	}
	if p.BuyMillis > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.FOID, capPool, p.Currency, fo.Currency, p.BuyAmount, 10_000_000_000, "fo:buy_market"); err != nil {
			return err
		}
		if mEnt := ws.Entities.Get(p.MarketID); mEnt != nil {
			if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket); okM {
				mc.TickSignedFlowUSD += p.FlowUSD
				_ = kernel.SetComponent(mEnt, ctx.Components, modern.CompMarket, mc)
			}
		}
		disallowed := modern.ApplyWashSaleOnBuy(fo.TaxLedger, ws.Clock.Tick, p.Currency, p.MarketID, p.BuyAmount)
		existing := ws.Graph.FindBetween(p.FOID, p.MarketID, kernel.RelOwns)
		if len(existing) > 0 {
			rel := ws.Graph.Get(existing[0])
			prevMillis := rel.Meta["qty_millis"]
			prevAcq := rel.Meta["acquired_tick"]
			if prevAcq <= 0 && prevMillis > 0 {
				prevAcq = float64(rel.CreatedAt)
			}
			nextMillis := prevMillis + float64(p.BuyMillis)
			if nextMillis > 0 {
				rel.Meta["acquired_tick"] = (prevAcq*prevMillis + float64(ws.Clock.Tick)*float64(p.BuyMillis)) / nextMillis
			}
			rel.Meta["qty_millis"] = nextMillis
			rel.Meta["cost_basis"] += float64(p.BuyAmount + disallowed)
			rel.Meta["last_buy_tick"] = float64(ws.Clock.Tick)
		} else {
			ws.Graph.Add(kernel.Relation{
				From:      p.FOID,
				To:        p.MarketID,
				Kind:      kernel.RelOwns,
				CreatedAt: ws.Clock.Tick,
				Meta: map[string]float64{
					"qty_millis":    float64(p.BuyMillis),
					"cost_basis":    float64(p.BuyAmount + disallowed),
					"acquired_tick": float64(ws.Clock.Tick),
					"last_buy_tick": float64(ws.Clock.Tick),
				},
			})
		}
		_ = kernel.SetComponent(foEnt, ctx.Components, modern.CompFamilyOffice, fo)
		return nil
	}
	if p.SellMillis > 0 {
		rel := ws.Graph.Get(p.RelID)
		if rel == nil {
			return fmt.Errorf("%w: missing FO holding", ErrInvalidCommand)
		}
		owned := int64(rel.Meta["qty_millis"])
		basisPortion := kernel.Amount(math.Round(rel.Meta["cost_basis"] * (float64(p.SellMillis) / math.Max(1, float64(owned)))))
		if err := ws.Ledger.Transfer(ws.Clock.Tick, capPool, p.FOID, p.Currency, p.SellGross, "fo:sell_market", true); err != nil {
			return err
		}
		if p.HostCapGainsTax > 0 && p.TreasuryID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, p.FOID, p.TreasuryID, p.Currency, p.HostCapGainsTax, "tax:fo_cap_gains", false); err != nil {
				return err
			}
		}
		if p.USCapGainsResidual > 0 && p.USTreasuryID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, p.FOID, p.USTreasuryID, p.Currency, p.USCapGainsResidual, "tax:us_cbt_cap_gains", false); err != nil {
				return err
			}
		}
		if mEnt := ws.Entities.Get(p.MarketID); mEnt != nil {
			if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket); okM {
				mc.TickSignedFlowUSD -= p.FlowUSD
				_ = kernel.SetComponent(mEnt, ctx.Components, modern.CompMarket, mc)
			}
		}
		modern.BookCapitalGainOrLoss(&fo.TaxLedger, ws.Clock.Year(ws.Clock.Tick), ws.Clock.Tick, p.Currency, p.MarketID, p.SellGross, basisPortion)
		if p.SellMillis >= owned {
			ws.Graph.Remove(p.RelID)
		} else {
			rel.Meta["qty_millis"] = float64(owned - p.SellMillis)
			rel.Meta["cost_basis"] = math.Max(0, rel.Meta["cost_basis"]-float64(basisPortion))
		}
		_ = kernel.SetComponent(foEnt, ctx.Components, modern.CompFamilyOffice, fo)
	}
	return nil
}

// --- 5. CmdStartLandDevelopment ---

type StartLandDevelopmentPayload struct {
	PropertyID          kernel.EntityID `json:"property_id"`
	TargetClass         string          `json:"target_class"`
	TargetTier          string          `json:"target_tier,omitempty"`
	UseConstructionLoan bool            `json:"use_construction_loan,omitempty"`
}

type startLandDevPlan struct {
	ActorID             kernel.EntityID
	PropertyID          kernel.EntityID
	CountryID           kernel.EntityID
	Currency            kernel.ResourceID
	ResCcy              kernel.ResourceID
	TreasuryID          kernel.EntityID
	HHPoolID            kernel.EntityID
	Spec                modern.LandDevSpec
	UseConstructionLoan bool
	LoanRate            float64
	LoanLimit           kernel.Amount
}

type startLandDevelopmentHandler struct{ eng *Engine }

func (h *startLandDevelopmentHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p StartLandDevelopmentPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if len(state.Graph.FindBetween(actor.ID, p.PropertyID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: property not owned", ErrInvalidCommand)
	}
	pEnt := state.Entities.Get(p.PropertyID)
	prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, h.eng.Components, modern.CompProperty)
	if !ok || !pEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: invalid property", ErrInvalidCommand)
	}
	if !modern.IsLandAgriPropertyClass(prop.PropertyClass) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "requires_raw_land"}
	}
	if prop.Development != nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "already_developing"}
	}
	if prop.FrozenByCountryID != 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "sanctions_asset_frozen"}
	}
	spec, okSpec := modern.ComputeLandDevSpec(prop.PropertyTier, p.TargetClass, p.TargetTier, prop.CurrentValue, prop.RezonedBonusBps)
	if !okSpec {
		return ActionPlan{}, fmt.Errorf("%w: unsupported land development target %s/%s", ErrInvalidCommand, p.TargetClass, p.TargetTier)
	}
	if !canAffordWithAutoFX(state, actor.ID, prop.Currency, resCC.Currency, spec.PermitFeeLocal) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: spec.PermitFeeLocal, RequiredCcy: prop.Currency, Detail: "insufficient_permit_fee"}
	}
	var propCC modern.CountryComponent
	var propCountryID kernel.EntityID
	if ciEnt := state.Entities.Get(prop.CityID); ciEnt != nil {
		if ci, okC, _ := kernel.GetComponent[modern.CityComponent](ciEnt, h.eng.Components, modern.CompCity); okC {
			propCountryID = ci.CountryID
			if cEnt := state.Entities.Get(ci.CountryID); cEnt != nil {
				propCC, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry)
			}
		}
	}
	var loanRate float64
	var loanLimit kernel.Amount
	if p.UseConstructionLoan {
		pol := 0.04
		if cEnt := state.Entities.Get(propCountryID); cEnt != nil {
			pol = cEnt.BaseStats["modern:stat:policy_rate"]
		}
		_, mr, _ := modern.FindMacroRegime(state, h.eng.Components)
		loanRate = kernel.Clamp(pol+0.035+mr.CreditSpreadAdd, 0.045, 0.35)
		loanLimit, _ = kernel.MulDiv(spec.HardBudgetLocal, modern.LandDevMaxCLTCPct, 100)
	}
	bal := state.Ledger.Balance(actor.ID, prop.Currency)
	return ActionPlan{
		CommandType: CmdStartLandDevelopment,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(prop.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, prop.Currency),
			After:  h.eng.FormatDisplayMoney(bal-spec.PermitFeeLocal, prop.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(spec.PermitFeeLocal, prop.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: startLandDevPlan{
			ActorID:             actor.ID,
			PropertyID:          p.PropertyID,
			CountryID:           propCountryID,
			Currency:            prop.Currency,
			ResCcy:              resCC.Currency,
			TreasuryID:          propCC.TreasuryID,
			HHPoolID:            propCC.HouseholdPoolID,
			Spec:                spec,
			UseConstructionLoan: p.UseConstructionLoan,
			LoanRate:            loanRate,
			LoanLimit:           loanLimit,
		},
	}, nil
}

func (h *startLandDevelopmentHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(startLandDevPlan)
	if !ok {
		return fmt.Errorf("%w: invalid land_dev plan", ErrInvalidCommand)
	}
	ws := ctx.State
	pEnt := ws.Entities.Get(p.PropertyID)
	prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, ctx.Components, modern.CompProperty)
	if !okP || !pEnt.Alive {
		return fmt.Errorf("%w: property not active", ErrInvalidCommand)
	}
	dest := p.TreasuryID
	if dest == 0 {
		dest = p.HHPoolID
	}
	if p.Spec.PermitFeeLocal > 0 && dest != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, dest, p.Currency, p.ResCcy, p.Spec.PermitFeeLocal, 10_000_000_000, "property:dev_permit_fee"); err != nil {
			return err
		}
	}
	var cLoanID kernel.EntityID
	if p.UseConstructionLoan && p.LoanLimit > 0 && p.HHPoolID != 0 {
		lEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true, CreatedAt: ws.Clock.Tick})
		cid := ws.Contracts.Add(kernel.Contract{
			Kind:      "construction_loan",
			Direction: kernel.DirectionOutflow,
			Priority:  kernel.PrioritySecuredDebt,
			Payer:     p.ActorID,
			Payee:     p.HHPoolID,
			Resource:  p.Currency,
			Amount:    0,
			OnDefault: kernel.DefaultAccrueArrears,
			Active:    true,
			CreatedAt: ws.Clock.Tick,
		})
		_ = kernel.SetComponent(lEnt, ctx.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind:           modern.LoanKindConstruction,
			RateType:           modern.RateTypeVariable,
			CountryID:          p.CountryID,
			Currency:           p.Currency,
			LenderID:           p.HHPoolID,
			CollateralEntityID: p.PropertyID,
			ContractID:         cid.ID,
			CreditLimit:        p.LoanLimit,
			AnnualRate:         p.LoanRate,
			BaseSpread:         0.035,
			InitialRate:        p.LoanRate,
			TermMonths:         p.Spec.PermitMonths + p.Spec.BuildMonths,
			RemainingMonths:    p.Spec.PermitMonths + p.Spec.BuildMonths,
			LienRank:           1,
		})
		ws.Graph.Add(kernel.Relation{From: p.ActorID, To: lEnt.ID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})
		cLoanID = lEnt.ID
	}
	monthlyDraw := max(kernel.Amount(100), p.Spec.HardBudgetLocal/kernel.Amount(max(1, p.Spec.BuildMonths)))
	prop.Development = &modern.LandDevState{
		TargetClass:      p.Spec.TargetClass,
		TargetTier:       p.Spec.TargetTier,
		Phase:            modern.LandDevPhasePermitting,
		StartTick:        ws.Clock.Tick,
		PhaseEndTick:     ws.Clock.Tick + kernel.Tick(p.Spec.PermitMonths),
		HardBudget:       p.Spec.HardBudgetLocal,
		SpentSoFar:       p.Spec.PermitFeeLocal,
		MonthlyDraw:      monthlyDraw,
		ConstructionLoan: cLoanID,
	}
	_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompProperty, prop)
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.land_dev_started", map[string]kernel.ParamValue{
		"Property": kernel.EntityParam(p.PropertyID),
	}), nil)
	return nil
}

// --- 6. CmdDrawHELOC ---

type DrawHELOCPayload struct {
	PropertyID kernel.EntityID `json:"property_id"`
	Amount     kernel.Amount   `json:"amount"`
}

type drawHELOCPlan struct {
	ActorID    kernel.EntityID
	PropertyID kernel.EntityID
	LoanID     kernel.EntityID
	CountryID  kernel.EntityID
	Currency   kernel.ResourceID
	HHPoolID   kernel.EntityID
	DrawAmount kernel.Amount
	MaxLimit   kernel.Amount
	AnnualRate float64
}

type drawHELOCHandler struct{ eng *Engine }

func (h *drawHELOCHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p DrawHELOCPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 || pc.LegalStatus == modern.LegalStatusIncarcerated || state.Clock.Tick < pc.BankruptUntilTick {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "heloc_ineligible_actor"}
	}
	cs := int(math.Round(actor.BaseStats["core:stat:credit_score"]))
	if cs < modern.HELOCMinCreditScore {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Requires Credit Score >= 660", PrereqTextRU: "Нужен кредитный рейтинг >= 660", Detail: "heloc_credit_low"}
	}
	if len(state.Graph.FindBetween(actor.ID, p.PropertyID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: property not owned", ErrInvalidCommand)
	}
	pEnt := state.Entities.Get(p.PropertyID)
	prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, h.eng.Components, modern.CompProperty)
	if !ok || !pEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: invalid property", ErrInvalidCommand)
	}
	if modern.IsLandAgriPropertyClass(prop.PropertyClass) || prop.Development != nil || prop.Condition < 60.0 || prop.FrozenByCountryID != 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "heloc_property_ineligible"}
	}
	var seniorDebt, curHELOC kernel.Amount
	if prop.LoanEntityID != 0 {
		if sEnt := state.Entities.Get(prop.LoanEntityID); sEnt != nil && sEnt.Alive {
			if slc, okS, _ := kernel.GetComponent[modern.LoanComponent](sEnt, h.eng.Components, modern.CompLoan); okS {
				seniorDebt = slc.RemainingPrincipal
			}
		}
	}
	var existingLoanID kernel.EntityID
	if prop.HELOCLoanID != 0 {
		if hEnt := state.Entities.Get(prop.HELOCLoanID); hEnt != nil && hEnt.Alive {
			if hlc, okH, _ := kernel.GetComponent[modern.LoanComponent](hEnt, h.eng.Components, modern.CompLoan); okH {
				curHELOC = hlc.RemainingPrincipal
				existingLoanID = hEnt.ID
			}
		}
	}
	maxLim, frozen := modern.ComputeHELOCMaxLimit(prop.CurrentValue, seniorDebt, curHELOC, prop.IsPrimary, cs)
	avail := maxLim - curHELOC
	if frozen || avail <= 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "CLTV limit reached", PrereqTextRU: "Лимит CLTV исчерпан", Detail: "heloc_cltv_capped"}
	}
	draw := p.Amount
	if draw <= 0 || draw > avail {
		draw = avail
	}
	var propCountryID kernel.EntityID
	var hhPool kernel.EntityID
	polRate := 0.04
	if ciEnt := state.Entities.Get(prop.CityID); ciEnt != nil {
		if ci, okC, _ := kernel.GetComponent[modern.CityComponent](ciEnt, h.eng.Components, modern.CompCity); okC {
			propCountryID = ci.CountryID
			if cEnt := state.Entities.Get(ci.CountryID); cEnt != nil {
				polRate = cEnt.BaseStats["modern:stat:policy_rate"]
				if pcc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry); okCC {
					hhPool = pcc.HouseholdPoolID
				}
			}
		}
	}
	_, mr, _ := modern.FindMacroRegime(state, h.eng.Components)
	apr := modern.ComputeHELOCAnnualRate(polRate, cs, mr.CreditSpreadAdd)
	bal := state.Ledger.Balance(actor.ID, prop.Currency)
	return ActionPlan{
		CommandType: CmdDrawHELOC,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(prop.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, prop.Currency),
			After:  h.eng.FormatDisplayMoney(bal+draw, prop.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(draw, prop.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: drawHELOCPlan{
			ActorID:    actor.ID,
			PropertyID: p.PropertyID,
			LoanID:     existingLoanID,
			CountryID:  propCountryID,
			Currency:   prop.Currency,
			HHPoolID:   hhPool,
			DrawAmount: draw,
			MaxLimit:   maxLim,
			AnnualRate: apr,
		},
	}, nil
}

func (h *drawHELOCHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(drawHELOCPlan)
	if !ok {
		return fmt.Errorf("%w: invalid draw_heloc plan", ErrInvalidCommand)
	}
	ws := ctx.State
	pEnt := ws.Entities.Get(p.PropertyID)
	prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, ctx.Components, modern.CompProperty)
	if !okP || !pEnt.Alive {
		return fmt.Errorf("%w: property not active", ErrInvalidCommand)
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Currency, p.DrawAmount, "loan:heloc_draw", true); err != nil {
		return err
	}
	if p.LoanID != 0 {
		lEnt := ws.Entities.Get(p.LoanID)
		lc, _, _ := kernel.GetComponent[modern.LoanComponent](lEnt, ctx.Components, modern.CompLoan)
		lc.RemainingPrincipal += p.DrawAmount
		lc.OriginalPrincipal += p.DrawAmount
		lc.CreditLimit = p.MaxLimit
		lc.AnnualRate = p.AnnualRate
		if lc.ContractID != 0 {
			if c := ws.Contracts.Get(lc.ContractID); c != nil {
				c.Active = true
				c.Amount = modern.ComputeHELOCMonthlyMinPayment(lc)
			}
		}
		_ = kernel.SetComponent(lEnt, ctx.Components, modern.CompLoan, lc)
	} else {
		lEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true, CreatedAt: ws.Clock.Tick})
		lc := modern.LoanComponent{
			LoanKind:           modern.LoanKindHELOC,
			RateType:           modern.RateTypeVariable,
			CountryID:          p.CountryID,
			Currency:           p.Currency,
			LenderID:           p.HHPoolID,
			CollateralEntityID: p.PropertyID,
			OriginalPrincipal:  p.DrawAmount,
			RemainingPrincipal: p.DrawAmount,
			CreditLimit:        p.MaxLimit,
			AnnualRate:         p.AnnualRate,
			BaseSpread:         modern.HELOCBaseSpread,
			InitialRate:        p.AnnualRate,
			TermMonths:         modern.HELOCDrawPeriodMonths + modern.HELOCRepayPeriodMonths,
			RemainingMonths:    modern.HELOCDrawPeriodMonths + modern.HELOCRepayPeriodMonths,
			ResetCadenceTicks:  1,
			NextResetTick:      ws.Clock.Tick + 1,
			LienRank:           2,
		}
		cid := ws.Contracts.Add(kernel.Contract{
			Kind:      "heloc",
			Direction: kernel.DirectionOutflow,
			Priority:  kernel.PrioritySecuredDebt,
			Payer:     p.ActorID,
			Payee:     p.HHPoolID,
			Resource:  p.Currency,
			Amount:    modern.ComputeHELOCMonthlyMinPayment(lc),
			OnDefault: kernel.DefaultAccrueArrears,
			Active:    true,
			CreatedAt: ws.Clock.Tick,
		})
		lc.ContractID = cid.ID
		_ = kernel.SetComponent(lEnt, ctx.Components, modern.CompLoan, lc)
		ws.Graph.Add(kernel.Relation{From: p.ActorID, To: lEnt.ID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})
		prop.HELOCLoanID = lEnt.ID
		_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompProperty, prop)
	}
	return nil
}

// --- 7. CmdRepayHELOC ---

type RepayHELOCPayload struct {
	LoanID kernel.EntityID `json:"loan_id"`
	Amount kernel.Amount   `json:"amount"`
}

type repayHELOCPlan struct {
	ActorID  kernel.EntityID
	LoanID   kernel.EntityID
	LenderID kernel.EntityID
	Currency kernel.ResourceID
	ResCcy   kernel.ResourceID
	Amount   kernel.Amount
}

type repayHELOCHandler struct{ eng *Engine }

func (h *repayHELOCHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RepayHELOCPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	lEnt := state.Entities.Get(p.LoanID)
	lc, ok, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan)
	if !ok || !lEnt.Alive || lc.LoanKind != modern.LoanKindHELOC || lc.RemainingPrincipal <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: invalid HELOC loan", ErrInvalidCommand)
	}
	amt := p.Amount
	if amt <= 0 || amt > lc.RemainingPrincipal {
		amt = lc.RemainingPrincipal
	}
	if !canAffordWithAutoFX(state, actor.ID, lc.Currency, resCC.Currency, amt) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: amt, RequiredCcy: lc.Currency, Detail: "insufficient_funds"}
	}
	bal := state.Ledger.Balance(actor.ID, lc.Currency)
	return ActionPlan{
		CommandType: CmdRepayHELOC,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(lc.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, lc.Currency),
			After:  h.eng.FormatDisplayMoney(bal-amt, lc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(amt, lc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: repayHELOCPlan{
			ActorID:  actor.ID,
			LoanID:   p.LoanID,
			LenderID: lc.LenderID,
			Currency: lc.Currency,
			ResCcy:   resCC.Currency,
			Amount:   amt,
		},
	}, nil
}

func (h *repayHELOCHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(repayHELOCPlan)
	if !ok {
		return fmt.Errorf("%w: invalid repay_heloc plan", ErrInvalidCommand)
	}
	ws := ctx.State
	lEnt := ws.Entities.Get(p.LoanID)
	lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, ctx.Components, modern.CompLoan)
	if !okL || !lEnt.Alive {
		return fmt.Errorf("%w: HELOC not active", ErrInvalidCommand)
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.LenderID, p.Currency, p.ResCcy, p.Amount, 10_000_000_000, "loan:heloc_repay"); err != nil {
		return err
	}
	lc.RemainingPrincipal = max(kernel.Amount(0), lc.RemainingPrincipal-p.Amount)
	if lc.ContractID != 0 {
		if c := ws.Contracts.Get(lc.ContractID); c != nil {
			if lc.RemainingPrincipal == 0 {
				c.Active = false
				c.Amount = 0
				ws.Contracts.RebuildIndexes()
			} else {
				c.Amount = modern.ComputeHELOCMonthlyMinPayment(lc)
			}
		}
	}
	return kernel.SetComponent(lEnt, ctx.Components, modern.CompLoan, lc)
}

// --- 8. CmdHarvestTaxLoss ---

type HarvestTaxLossPayload struct {
	MarketID           kernel.EntityID `json:"market_id"`
	Millis             int64           `json:"millis,omitempty"`
	SwapTargetMarketID kernel.EntityID `json:"swap_target_market_id,omitempty"`
}

type harvestTaxLossPlan struct {
	ActorID      kernel.EntityID
	MarketID     kernel.EntityID
	RelID        kernel.RelationID
	Millis       int64
	OwnedMillis  int64
	Gross        kernel.Amount
	CostBasis    kernel.Amount
	LossBooked   kernel.Amount
	Currency     kernel.ResourceID
	SwapMarketID kernel.EntityID
	SwapMillis   int64
	SwapCost     kernel.Amount
}

type harvestTaxLossHandler struct{ eng *Engine }

func (h *harvestTaxLossHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p HarvestTaxLossPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	rels := state.Graph.FindBetween(actor.ID, p.MarketID, kernel.RelOwns)
	if len(rels) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: no holdings in market %d", ErrInvalidCommand, p.MarketID)
	}
	rel := state.Graph.Get(rels[0])
	if rel.Meta["frozen_by"] > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "sanctions_asset_frozen"}
	}
	owned := int64(math.Round(rel.Meta["qty_millis"]))
	millis := p.Millis
	if millis <= 0 || millis > owned {
		millis = owned
	}
	mEnt := state.Entities.Get(p.MarketID)
	mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, h.eng.Components, modern.CompMarket)
	if !okM || mc.Price <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: invalid market", ErrInvalidCommand)
	}
	if mc.IsCompanyListing && mc.FounderID == actor.ID && state.Clock.Tick < mc.FounderLockupUntil {
		left := int(mc.FounderLockupUntil - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: left,
			Detail:         "ipo_lockup",
		}
	}
	baseGross, _ := kernel.MulDiv(mc.Price, millis, 1000)
	if p.SwapTargetMarketID == 0 {
		if err := checkSBLOCCollateralSellGuard(state, h.eng.Components, actor.ID, baseGross, mc.Currency); err != nil {
			return ActionPlan{}, err
		}
	}
	fxTLH := state.Ledger.FXRates[mc.Currency]
	if fxTLH <= 0 {
		fxTLH = 1.0
	}
	flowUSD := kernel.Amount(math.Round(float64(baseGross) / fxTLH))
	sellSlipBps := computeEquitySlippageBps(mc.TickSignedFlowUSD, flowUSD, mc.MarketDepthUSD, false)
	gross, _ := kernel.MulDiv(baseGross, 10_000-sellSlipBps, 10_000)
	basisPortion := kernel.Amount(math.Round(rel.Meta["cost_basis"] * (float64(millis) / math.Max(1, float64(owned)))))
	if gross >= basisPortion {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Position is not underwater", PrereqTextRU: "Позиция не в убытке", Detail: "tlh_not_underwater"}
	}
	if p.SwapTargetMarketID != 0 && p.SwapTargetMarketID == p.MarketID {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Cannot swap into same security (wash sale)", PrereqTextRU: "Нельзя менять в тот же актив (wash sale)", Detail: "tlh_wash_sale_same"}
	}
	var swapMillis int64
	var swapCost kernel.Amount
	if p.SwapTargetMarketID != 0 {
		sEnt := state.Entities.Get(p.SwapTargetMarketID)
		smc, okS, _ := kernel.GetComponent[modern.MarketComponent](sEnt, h.eng.Components, modern.CompMarket)
		if !okS || smc.Price <= 0 || smc.Currency != mc.Currency {
			return ActionPlan{}, fmt.Errorf("%w: invalid swap target market", ErrInvalidCommand)
		}
		buySlipBps := computeEquitySlippageBps(smc.TickSignedFlowUSD, flowUSD, smc.MarketDepthUSD, true)
		effBuyPrice, _ := kernel.MulDiv(smc.Price, 10_000+buySlipBps, 10_000)
		if effBuyPrice <= 0 {
			effBuyPrice = smc.Price
		}
		m, _ := kernel.MulDiv(gross, 1000, int64(effBuyPrice))
		swapMillis = int64(m)
		if swapMillis > 0 {
			swapCost, _ = kernel.MulDiv(effBuyPrice, swapMillis, 1000)
			if swapCost > gross {
				swapCost = gross
			}
		}
	}
	loss := basisPortion - gross
	bal := state.Ledger.Balance(actor.ID, mc.Currency)
	netCash := gross - swapCost
	return ActionPlan{
		CommandType: CmdHarvestTaxLoss,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.tlh_loss", nil),
			Before: h.eng.FormatDisplayMoney(bal, mc.Currency),
			After:  h.eng.FormatDisplayMoney(bal+netCash, mc.Currency),
			Delta:  "TLH " + h.eng.FormatDisplayMoney(loss, mc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: harvestTaxLossPlan{
			ActorID:      actor.ID,
			MarketID:     p.MarketID,
			RelID:        rels[0],
			Millis:       millis,
			OwnedMillis:  owned,
			Gross:        gross,
			CostBasis:    basisPortion,
			LossBooked:   loss,
			Currency:     mc.Currency,
			SwapMarketID: p.SwapTargetMarketID,
			SwapMillis:   swapMillis,
			SwapCost:     swapCost,
		},
	}, nil
}

func (h *harvestTaxLossHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(harvestTaxLossPlan)
	if !ok {
		return fmt.Errorf("%w: invalid harvest_tax_loss plan", ErrInvalidCommand)
	}
	ws := ctx.State
	capPool := h.eng.CapPoolID
	if capPool == 0 {
		capPool = modern.FindCapitalMarketsPoolID(ws)
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, capPool, p.ActorID, p.Currency, p.Gross, "market:tlh_sell", true); err != nil {
		return err
	}
	rel := ws.Graph.Get(p.RelID)
	if rel != nil {
		if p.Millis >= p.OwnedMillis {
			ws.Graph.Remove(p.RelID)
		} else {
			rel.Meta["qty_millis"] = float64(p.OwnedMillis - p.Millis)
			rel.Meta["qty"] = math.Floor(rel.Meta["qty_millis"] / 1000.0)
			rel.Meta["cost_basis"] = math.Max(0, rel.Meta["cost_basis"]-float64(p.CostBasis))
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	modern.BookCapitalGainOrLoss(&pc.TaxLedger, ws.Clock.Year(ws.Clock.Tick), ws.Clock.Tick, p.Currency, p.MarketID, p.Gross, p.CostBasis)

	if p.SwapMarketID != 0 && p.SwapMillis > 0 && p.SwapCost > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, capPool, p.Currency, p.SwapCost, "market:tlh_swap_buy", false); err != nil {
			return err
		}
		existing := ws.Graph.FindBetween(p.ActorID, p.SwapMarketID, kernel.RelOwns)
		if len(existing) > 0 {
			sRel := ws.Graph.Get(existing[0])
			sRel.Meta["qty_millis"] += float64(p.SwapMillis)
			sRel.Meta["qty"] = math.Floor(sRel.Meta["qty_millis"] / 1000.0)
			sRel.Meta["cost_basis"] += float64(p.SwapCost)
		} else {
			ws.Graph.Add(kernel.Relation{
				From:      p.ActorID,
				To:        p.SwapMarketID,
				Kind:      kernel.RelOwns,
				CreatedAt: ws.Clock.Tick,
				Meta: map[string]float64{
					"qty_millis":    float64(p.SwapMillis),
					"qty":           math.Floor(float64(p.SwapMillis) / 1000.0),
					"cost_basis":    float64(p.SwapCost),
					"acquired_tick": float64(ws.Clock.Tick),
				},
			})
		}
	}
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.tlh_harvested", map[string]kernel.ParamValue{
		"Market": kernel.EntityParam(p.MarketID),
		"Loss":   kernel.MoneyValParam(p.LossBooked, p.Currency),
	}), nil)
	return nil
}
