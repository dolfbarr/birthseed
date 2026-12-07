package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
)

func shouldReconcilePreV0160(ver string) bool {
	ver = strings.TrimPrefix(strings.TrimSpace(ver), "v")
	if ver == "" {
		return true
	}
	parts := strings.Split(ver, ".")
	if len(parts) < 2 {
		return true
	}
	maj, errMaj := strconv.Atoi(parts[0])
	min, errMin := strconv.Atoi(parts[1])
	if errMaj != nil || errMin != nil {
		return true
	}
	return maj == 0 && min < 16
}

func macroCreditHooks(state *kernel.WorldState, comps *kernel.ComponentRegistry, countryID kernel.EntityID) (spreadAdd float64, creditCrisis, tradeWar bool) {
	if state == nil || comps == nil {
		return 0, false, false
	}
	_, mr, ok := modern.FindMacroRegime(state, comps)
	if !ok {
		return 0, false, false
	}
	spreadAdd = mr.CreditSpreadAdd
	_, creditCrisis = modern.HasActiveShock(mr, modern.ShockCreditCrisis, countryID)
	_, tradeWar = modern.HasActiveShock(mr, modern.ShockTradeWar, countryID)
	return spreadAdd, creditCrisis, tradeWar
}

// reconcileMacroAndBondsOnLoad upgrades pre-v0.16.0 snapshots cleanly to full macro regime,
// duration bond, equity vol/dividend, and COLA baseline metadata without mutating live balances.
func (e *Engine) reconcileMacroAndBondsOnLoad(simVersion string) {
	if e == nil || e.State == nil || e.Components == nil || !shouldReconcilePreV0160(simVersion) {
		return
	}
	ws := e.State
	modern.FindOrCreateMacroRegime(ws, e.Components)

	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		ent := ws.Entities.Get(mid)
		if ent == nil || !ent.Alive {
			continue
		}
		mc, ok, _ := kernel.GetComponent[modern.MarketComponent](ent, e.Components, modern.CompMarket)
		if !ok {
			continue
		}
		defVol, defDiv := modern.DefaultSectorVolAndDiv(mc.SectorID)
		changed := false
		if mc.Volatility <= 0 {
			mc.Volatility = defVol
			changed = true
		}
		if mc.DividendYieldBase <= 0 {
			mc.DividendYieldBase = defDiv
			changed = true
		}
		if changed {
			_ = kernel.SetComponent(ent, e.Components, modern.CompMarket, mc)
		}
	}

	for _, itemID := range ws.Entities.ByKind(kernel.KindItem) {
		ent := ws.Entities.Get(itemID)
		if ent == nil || !ent.Alive {
			continue
		}
		bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](ent, e.Components, modern.CompBond)
		if !ok || bc.Principal <= 0 {
			continue
		}
		changed := false
		if bc.TenorMonths <= 0 {
			bc.TenorMonths = 60
			changed = true
		}
		rate, stab, cpi := 0.03, 80.0, 0.02
		if cEnt := ws.Entities.Get(bc.CountryID); cEnt != nil {
			rate = cEnt.BaseStats["modern:stat:policy_rate"]
			if s := cEnt.BaseStats["modern:stat:stability"]; s > 0 {
				stab = s
			}
			cpi = cEnt.BaseStats["modern:stat:inflation"]
		}
		liveYield := modern.SovereignBondYield(rate, stab, cpi, bc.TenorMonths)
		if bc.YieldRate <= 0 {
			bc.YieldRate = liveYield
			changed = true
		}
		if bc.CouponRate <= 0 {
			bc.CouponRate = bc.YieldRate
			changed = true
		}
		if bc.MaturityTick <= bc.IssuedTick {
			bc.MaturityTick = bc.IssuedTick + kernel.Tick(bc.TenorMonths)
			changed = true
		}
		if bc.PurchaseCost <= 0 {
			bc.PurchaseCost = bc.Principal
			changed = true
		}
		if changed {
			_ = kernel.SetComponent(ent, e.Components, modern.CompBond, bc)
		}
	}

	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		car, ok, _ := kernel.GetComponent[modern.CareerComponent](ent, e.Components, modern.CompCareer)
		if !ok || car.EmployerID == 0 || car.LastCOLACPIIndex > 0 {
			continue
		}
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson)
		initCPI := 1.0
		for _, cid := range []kernel.EntityID{car.EmployerCountryID, pc.ResidenceCountryID} {
			if cEnt := ws.Entities.Get(cid); cEnt != nil {
				if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); hasCC && cc.CPIIndex > 0 {
					initCPI = cc.CPIIndex
					break
				}
			}
		}
		car.LastCOLACPIIndex = initCPI
		_ = kernel.SetComponent(ent, e.Components, modern.CompCareer, car)
	}
}

type NegotiateCOLARaisePayload struct{}

type negotiateCOLARaisePlan struct {
	ActorID      kernel.EntityID
	CountryID    kernel.EntityID
	SalaryBefore kernel.Amount
	SalaryAfter  kernel.Amount
	Currency     kernel.ResourceID
	CurCPIIndex  float64
	COLAGap      float64
	Odds         float64
	StressBefore float64
	StressAfter  float64
}

type negotiateCOLARaiseHandler struct{ eng *Engine }

func (h *negotiateCOLARaiseHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if len(payload) > 0 {
		var p NegotiateCOLARaisePayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	if !okCar || car.EmployerID == 0 || car.MonthlySalary <= 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "Employed", PrereqTextRU: "Работа",
			Detail: "not currently employed for COLA negotiation",
		}
	}
	if pc.CommandCooldowns != nil {
		if until := pc.CommandCooldowns[CmdNegotiateCOLARaise]; until > state.Clock.Tick {
			return ActionPlan{}, &ActionBlockedError{
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: int(until - state.Clock.Tick),
				Detail:         "COLA raise negotiation on 12-month cooldown",
			}
		}
	} else if car.LastCOLANegotiateTick > 0 && state.Clock.Tick-car.LastCOLANegotiateTick < 12 {
		rem := int(12 - (state.Clock.Tick - car.LastCOLANegotiateTick))
		if rem < 1 {
			rem = 1
		}
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: rem,
			Detail:         "COLA raise negotiation on 12-month cooldown",
		}
	}
	if pc.BandwidthCap > 0 && pc.BandwidthUsed+10 > pc.BandwidthCap {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "insufficient mental bandwidth",
		}
	}

	empCountryID := car.EmployerCountryID
	if empCountryID == 0 {
		empCountryID = pc.ResidenceCountryID
	}
	curCPI, unemp, natUnemp := 1.0, 0.05, 0.045
	if cEnt := state.Entities.Get(empCountryID); cEnt != nil {
		if u, hasU := cEnt.BaseStats["modern:stat:unemployment"]; hasU {
			unemp = u
		}
		if ecc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry); hasCC {
			if ecc.CPIIndex > 0 {
				curCPI = ecc.CPIIndex
			}
			if ecc.NaturalUnemp > 0 {
				natUnemp = ecc.NaturalUnemp
			}
		}
	}
	baseCPI := car.LastCOLACPIIndex
	if baseCPI <= 0 {
		baseCPI = 1.0
	}
	colaGap := modern.ComputeCOLAGap(curCPI, baseCPI)
	if colaGap < 0.03 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "CPI lag >=3%", PrereqTextRU: "Отставание >=3%",
			Detail: "inflation lag below 3% COLA threshold",
		}
	}

	var firmDistress int
	if fEnt := state.Entities.Get(car.EmployerID); fEnt != nil && fEnt.Alive {
		if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, h.eng.Components, modern.CompFirm); hasF {
			firmDistress = fc.DistressStreak
		}
	}
	_, creditCrisis, _ := macroCreditHooks(state, h.eng.Components, empCountryID)

	base := 0.42
	laborDelta := clampFloat((natUnemp-unemp)*4.0, -0.15, 0.16)
	perfDelta := clampFloat((car.Performance-60.0)*0.004, -0.10, 0.14)
	distressDelta := -float64(firmDistress) * 0.06
	crisisDelta := 0.0
	if creditCrisis {
		crisisDelta = -0.14
	}
	unionDelta := 0.0
	if pc.UnionActive && pc.UnionSectorID != "" && pc.UnionSectorID == car.SectorID {
		unionDelta = 0.15
	}
	finalOdds := clampFloat(base+laborDelta+perfDelta+distressDelta+crisisDelta+unionDelta, 0.10, 0.90)

	factors := []wire.OddsFactorDTO{
		{
			Source: wire.LocalizedText{Key: "modern.odds.labor_tightness", Text: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.odds.labor_tightness", nil))},
			Delta:  laborDelta,
		},
		{
			Source: wire.LocalizedText{Key: "modern.odds.merit", Text: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.odds.merit", nil))},
			Delta:  perfDelta,
		},
	}
	if distressDelta != 0 {
		factors = append(factors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: "modern.odds.firm_distress", Text: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.odds.firm_distress", nil))},
			Delta:  distressDelta,
		})
	}
	if crisisDelta != 0 {
		factors = append(factors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: "modern.odds.credit_crisis", Text: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.odds.credit_crisis", nil))},
			Delta:  crisisDelta,
		})
	}
	if unionDelta > 0 {
		factors = append(factors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: "modern.odds.union_backing", Text: h.eng.RenderTextRef("en", kernel.NewTextRef("modern.odds.union_backing", nil))},
			Delta:  unionDelta,
		})
	}

	adj := math.Min(colaGap, 0.40)
	scaleBps := int64(math.Round((1.0 + adj) * 10_000.0))
	salAfter := car.MonthlySalary
	if next, mErr := kernel.MulDiv(car.MonthlySalary, scaleBps, 10_000); mErr == nil && next > car.MonthlySalary {
		salAfter = next
	}
	stressBefore := actor.BaseStats["core:stat:stress"]
	stressAfter := clampFloat(stressBefore+3.0, 0, 100)

	return ActionPlan{
		CommandType: CmdNegotiateCOLARaise,
		GuaranteedDeltas: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.bandwidth", nil),
			Before:   fmt.Sprintf("%d", pc.BandwidthUsed),
			After:    fmt.Sprintf("%d", pc.BandwidthUsed+10),
			Delta:    "+10 BW (10)",
			DeltaRef: bilingualRef("+10 BW", "+10 нагр."),
		}},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:  base,
			Factors:   factors,
			FinalOdds: finalOdds,
		},
		OnSuccess: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.cola_salary", nil),
			Before:   h.eng.FormatDisplayMoney(car.MonthlySalary, car.Currency),
			After:    h.eng.FormatDisplayMoney(salAfter, car.Currency),
			Delta:    fmt.Sprintf("+%.1f%%", adj*100.0),
			DeltaRef: signedMoneyBilingualRef(h.eng, salAfter-car.MonthlySalary, car.Currency),
		}},
		OnFailure: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", stressBefore),
			After:  fmt.Sprintf("%.0f", stressAfter),
			Delta:  "+3",
		}},
		InternalData: negotiateCOLARaisePlan{
			ActorID:      actor.ID,
			CountryID:    empCountryID,
			SalaryBefore: car.MonthlySalary,
			SalaryAfter:  salAfter,
			Currency:     car.Currency,
			CurCPIIndex:  curCPI,
			COLAGap:      colaGap,
			Odds:         finalOdds,
			StressBefore: stressBefore,
			StressAfter:  stressAfter,
		},
	}, nil
}

func (h *negotiateCOLARaiseHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(negotiateCOLARaisePlan)
	if !ok {
		return fmt.Errorf("%w: invalid negotiate_cola_raise plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor not found", ErrInvalidCommand)
	}
	car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
	if !okCar {
		return fmt.Errorf("%w: missing career component", ErrInvalidCommand)
	}
	car.LastCOLANegotiateTick = ws.Clock.Tick
	if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okP {
		if pc.CommandCooldowns == nil {
			pc.CommandCooldowns = make(map[string]kernel.Tick)
		}
		pc.CommandCooldowns[CmdNegotiateCOLARaise] = ws.Clock.Tick + 12
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
	}

	roll := kernel.SplitRNG(ws.Seed, "cmd_cola_raise", p.ActorID, ws.Clock.Tick).Float64()
	if roll < p.Odds {
		adj := math.Min(p.COLAGap, 0.40)
		scaleBps := int64(math.Round((1.0 + adj) * 10_000.0))
		if next, mErr := kernel.MulDiv(car.MonthlySalary, scaleBps, 10_000); mErr == nil && next > car.MonthlySalary {
			car.MonthlySalary = next
		}
		if nextBase, mErr := kernel.MulDiv(car.BaseMonthlySalary, scaleBps, 10_000); mErr == nil && nextBase > car.BaseMonthlySalary {
			car.BaseMonthlySalary = nextBase
		}
		car.LastCOLACPIIndex = p.CurCPIIndex
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.cola_raise_won", map[string]kernel.ParamValue{
			"RaisePct": kernel.StrParam(fmt.Sprintf("%.1f", adj*100.0)),
		}), nil)
	} else {
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3.0, 0, 100)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.cola_raise_denied", nil), nil)
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompCareer, car)
}

type ManageUnionPayload struct {
	Join     bool   `json:"join"`
	SectorID string `json:"sector_id,omitempty"`
}

type manageUnionPlan struct {
	ActorID  kernel.EntityID
	Join     bool
	SectorID string
	Dues     kernel.Amount
	Currency kernel.ResourceID
	HHPoolID kernel.EntityID
	DepthUSD kernel.Amount
}

type manageUnionHandler struct{ eng *Engine }

func (h *manageUnionHandler) resolveUnionSector(car modern.CareerComponent, okCar bool, raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" && okCar && car.EmployerID != 0 {
		s = car.SectorID
	}
	if s == "" {
		s = "consumer"
	}
	if h.eng != nil && h.eng.Bundle != nil {
		if _, ok := h.eng.Bundle.Sectors[s]; ok {
			return s
		}
	}
	switch s {
	case "tech", "energy", "finance", "real_estate", "consumer", "defense", "healthcare", "legal":
		return s
	default:
		return "consumer"
	}
}

func (h *manageUnionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ManageUnionPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	if !p.Join {
		if !pc.UnionActive {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusPrereq, PrereqTextEN: "Union member", PrereqTextRU: "Член профсоюза",
				Detail: "not an active trade union member",
			}
		}
		secRef := kernel.NewTextRef("modern.sector."+pc.UnionSectorID, nil)
		secName := h.eng.RenderTextRef("en", secRef)
		return ActionPlan{
			CommandType: CmdManageUnion,
			GuaranteedDeltas: []PlanDelta{{
				Label:     kernel.NewTextRef("modern.delta.union_membership", nil),
				Before:    secName,
				BeforeRef: &secRef,
				After:     "—",
				AfterRef:  bilingualRef("Inactive", "Не состоит"),
				Delta:     "-1",
				DeltaRef:  bilingualRef("Leave union", "Выход"),
			}},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: manageUnionPlan{
				ActorID:  actor.ID,
				Join:     false,
				SectorID: pc.UnionSectorID,
			},
		}, nil
	}

	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "requires age 18+"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot join union while incarcerated"}
	}
	if pc.Retired {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot join union while retired"}
	}
	if pc.UnionActive {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "already an active trade union member"}
	}
	sectorID := h.resolveUnionSector(car, okCar, p.SectorID)
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	var salaryLocal kernel.Amount
	if okCar && car.EmployerID != 0 && car.MonthlySalary > 0 {
		salaryLocal = modern.ConvertCurrencyFX(state, car.MonthlySalary, car.Currency, cc.Currency)
	}
	dues := modern.ComputeUnionMonthlyDues(salaryLocal, scaledWage)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, dues) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: dues,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for trade union dues",
		}
	}
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	secRef := kernel.NewTextRef("modern.sector."+sectorID, nil)
	secName := h.eng.RenderTextRef("en", secRef)
	return ActionPlan{
		CommandType: CmdManageUnion,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:     kernel.NewTextRef("modern.delta.union_membership", nil),
				Before:    "—",
				BeforeRef: bilingualRef("Inactive", "Не состоит"),
				After:     secName,
				AfterRef:  &secRef,
				Delta:     "+1",
				DeltaRef:  bilingualRef("-30% layoff risk", "-30% риск увольнения"),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
				After:  h.eng.FormatDisplayMoney(balBefore-dues, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(dues, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: manageUnionPlan{
			ActorID:  actor.ID,
			Join:     true,
			SectorID: sectorID,
			Dues:     dues,
			Currency: cc.Currency,
			HHPoolID: cc.HouseholdPoolID,
			DepthUSD: city.MonthlyDepthUSD,
		},
	}, nil
}

func (h *manageUnionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(manageUnionPlan)
	if !ok {
		return fmt.Errorf("%w: invalid manage_union plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor not found", ErrInvalidCommand)
	}
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okP {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if !p.Join {
		pc.UnionActive = false
		pc.UnionSectorID = ""
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.union_left", nil), nil)
		return nil
	}

	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if p.Dues > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.Dues, depth, "union:dues"); err != nil {
			return err
		}
	}
	pc.UnionActive = true
	pc.UnionSectorID = p.SectorID
	pc.UnionJoinedTick = ws.Clock.Tick
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.union_joined", map[string]kernel.ParamValue{
		"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector."+p.SectorID, nil)),
	}), nil)
	return nil
}
