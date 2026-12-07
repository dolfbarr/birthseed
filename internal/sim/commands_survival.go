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

const (
	CmdFileBankruptcy       = "file_bankruptcy"
	CmdApplyWelfare         = "apply_welfare"
	CmdDayLabor             = "day_labor"
	CmdRequestFamilyShelter = "request_family_shelter"
)

func (e *Engine) registerSurvivalCommands() {
	e.RegisterCommand(CmdFileBankruptcy, &fileBankruptcyHandler{eng: e})
	e.RegisterCommand(CmdApplyWelfare, &applyWelfareHandler{eng: e})
	e.RegisterCommand(CmdDayLabor, &dayLaborHandler{eng: e})
	e.RegisterCommand(CmdRequestFamilyShelter, &requestFamilyShelterHandler{eng: e})
}

func shouldReconcilePreV0161(ver string) bool {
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
	if maj != 0 {
		return false
	}
	if min < 16 {
		return true
	}
	if min > 16 || len(parts) < 3 {
		return min == 16
	}
	patch, errPat := strconv.Atoi(parts[2])
	if errPat != nil {
		return true
	}
	return patch < 1
}

// reconcileWelfareAndBankruptcyOnLoad hydrates 5-tier WelfareTier metadata on pre-v0.16.1
// snapshots safely without altering existing balances or active contracts.
func (e *Engine) reconcileWelfareAndBankruptcyOnLoad(simVersion string) {
	if e == nil || e.State == nil || e.Components == nil || !shouldReconcilePreV0161(simVersion) {
		return
	}
	ws := e.State
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(cid)
		if ent == nil || !ent.Alive {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, e.Components, modern.CompCountry); ok && !modern.IsValidWelfareTier(cc.WelfareTier) {
			cc.WelfareTier = modern.WelfareTierForISO(cc.ISO3, cc.GDPPerCapitaUSD)
			_ = kernel.SetComponent(ent, e.Components, modern.CompCountry, cc)
		}
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPool) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](ent, e.Components, modern.CompSimLOD)
		if !ok || len(comp.Countries) == 0 {
			continue
		}
		changed := false
		for i := range comp.Countries {
			c := &comp.Countries[i]
			if !modern.IsValidWelfareTier(c.WelfareTier) {
				c.WelfareTier = modern.WelfareTierForISO(c.ISO3, c.GDPPerCapitaUSD)
				changed = true
			}
		}
		if changed {
			_ = kernel.SetComponent(ent, e.Components, modern.CompSimLOD, comp)
		}
	}
}

func (e *Engine) adultSurvivalContext(state *kernel.WorldState) (*kernel.Entity, modern.PersonComponent, modern.CityComponent, modern.CountryComponent, error) {
	actor, pc, city, cc, err := e.activeActorContext(state)
	if err != nil {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, err
	}
	if pc.AgeYears < 18 {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18",
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked, Detail: "action unavailable while incarcerated",
		}
	}
	return actor, pc, city, cc, nil
}

// --- 1. FileBankruptcy ---

type FileBankruptcyPayload struct{}

type fileBankruptcyPlan struct {
	ActorID  kernel.EntityID
	Currency kernel.ResourceID
}

type fileBankruptcyHandler struct{ eng *Engine }

func (h *fileBankruptcyHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.adultSurvivalContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if state.Clock.Tick < pc.BankruptUntilTick {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked, Detail: "already in active bankruptcy restructuring",
		}
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	ins := modern.ComputeInsolvencyMetrics(state, h.eng.Components, actor.ID, scaledWage, cc.Currency)
	if !ins.CanFileVoluntary && !ins.MeetsInvoluntary {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Insolvency",
			PrereqTextRU: "Неплатёжеспособность",
			Detail:       "debt load or arrears insufficient for voluntary bankruptcy",
		}
	}
	curCS := actor.BaseStats["core:stat:credit_score"]
	csDelta := 350.0 - curCS
	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.credit_score", nil),
			Before: fmt.Sprintf("%.0f", curCS),
			After:  "350",
			Delta:  fmt.Sprintf("%+.0f", csDelta),
		},
	}
	if ins.TotalArrearsLocal > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.bankruptcy", nil),
			Before: h.eng.FormatDisplayMoney(ins.TotalArrearsLocal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(0, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(ins.TotalArrearsLocal, cc.Currency),
		})
	}
	return ActionPlan{
		CommandType:      CmdFileBankruptcy,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData:     fileBankruptcyPlan{ActorID: actor.ID, Currency: cc.Currency},
	}, nil
}

func (*fileBankruptcyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(fileBankruptcyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid file_bankruptcy plan", ErrInvalidCommand)
	}
	res, err := modern.ExecuteDeepBankruptcy(ctx.State, ctx.Components, ctx.Catalog, ctx.Bus, p.ActorID, 0, true)
	if err != nil {
		return err
	}
	cause := kernel.NewTextRef("modern.cause.insolvency", nil)
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.bankruptcy_filed", map[string]kernel.ParamValue{
		"Discharged": kernel.MoneyValParam(res.DischargedLocal, p.Currency),
	}), &cause)
	if res.MovedToEmergency {
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.entered_emergency_housing", nil), nil)
	}
	return nil
}

// --- 2. ApplyWelfare ---

type ApplyWelfarePayload struct {
	Program string `json:"program"` // unemployment or basic_aid
}

type applyWelfarePlan struct {
	ActorID      kernel.EntityID
	Program      string
	Months       int
	MonthlyLocal kernel.Amount
	Currency     kernel.ResourceID
	CountryID    kernel.EntityID
	TreasuryID   kernel.EntityID
}

type applyWelfareHandler struct{ eng *Engine }

func (h *applyWelfareHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ApplyWelfarePayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
		}
	}
	if p.Program != modern.WelfareProgramUnemployment && p.Program != modern.WelfareProgramBasicAid {
		return ActionPlan{}, fmt.Errorf("%w: invalid welfare program %q", ErrInvalidCommand, p.Program)
	}
	actor, pc, city, cc, err := h.eng.adultSurvivalContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.WelfareProgram == p.Program && pc.WelfareMonthsLeft > 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted, Detail: "already enrolled in this welfare program",
		}
	}

	pol := modern.WelfarePolicyFor(modern.EffectiveWelfareTier(cc))
	citOrPR := modern.IsCitizenOrPermanentResident(pc, cc.ISO3, state.Clock.Tick)
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	employed := hasCar && car.EmployerID != 0

	var monthly kernel.Amount
	var months int
	switch p.Program {
	case modern.WelfareProgramUnemployment:
		if employed {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Unemployed",
				PrereqTextRU: "Без работы",
				Detail:       "unemployment insurance requires unemployment",
			}
		}
		if !pc.LastLayoffInvoluntary || pc.LastLayoffSalaryLocal <= 0 || state.Clock.Tick > pc.LastLayoffTick+3 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Recent layoff",
				PrereqTextRU: "Увольнение",
				Detail:       "unemployment insurance requires recent involuntary layoff",
			}
		}
		monthly, months = modern.ComputeUIBenefitMonthly(pol, pc.LastLayoffSalaryLocal, scaledWage, citOrPR)
		if months <= 0 || monthly <= 0 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "UI eligible",
				PrereqTextRU: "Право на пособие",
				Detail:       "unemployment insurance unavailable in current welfare tier or residency",
			}
		}
	case modern.WelfareProgramBasicAid:
		monthly = modern.ComputeSocialAssistMonthly(pol, scaledWage, citOrPR)
		months = 12
		if monthly <= 0 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Citizen/PR or Tier",
				PrereqTextRU: "Статус/Уровень",
				Detail:       "social assistance unavailable for current citizenship or tier",
			}
		}
		phaseOut, _ := kernel.MulDiv(scaledWage, 250, 100)
		salCap, _ := kernel.MulDiv(scaledWage, 85, 100)
		if (scaledWage > 0 && state.Ledger.Balance(actor.ID, cc.Currency) >= phaseOut) ||
			(employed && scaledWage > 0 && car.MonthlySalary >= salCap) {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Low cash/income",
				PrereqTextRU: "Низкий доход",
				Detail:       "income or savings exceed social assistance threshold",
			}
		}
	}

	treasury := cc.TreasuryID
	if treasury == 0 {
		treasury = cc.HouseholdPoolID
	}
	cashBal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdApplyWelfare,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.welfare", nil),
				Before: h.eng.FormatDisplayMoney(0, cc.Currency),
				After:  h.eng.FormatDisplayMoney(monthly, cc.Currency),
				Delta:  "+" + h.eng.FormatDisplayMoney(monthly, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(cashBal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(cashBal+monthly, cc.Currency),
				Delta:  "+" + h.eng.FormatDisplayMoney(monthly, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: applyWelfarePlan{
			ActorID: actor.ID, Program: p.Program, Months: months,
			MonthlyLocal: monthly, Currency: cc.Currency,
			CountryID: pc.ResidenceCountryID, TreasuryID: treasury,
		},
	}, nil
}

func (*applyWelfareHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(applyWelfarePlan)
	if !ok {
		return fmt.Errorf("%w: invalid apply_welfare plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: missing active actor", ErrInvalidCommand)
	}
	pc, okPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !okPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if p.TreasuryID != 0 && p.MonthlyLocal > 0 && p.Currency != "" {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.TreasuryID, p.ActorID, p.Currency, p.MonthlyLocal, "welfare:"+p.Program, true); err != nil {
			return err
		}
	}
	remMonths := p.Months - 1
	if remMonths > 0 {
		pc.WelfareProgram = p.Program
		pc.WelfareMonthsLeft = remMonths
		pc.WelfareMonthlyLocal = p.MonthlyLocal
		pc.WelfareCurrency = p.Currency
		pc.WelfareCountryID = p.CountryID
	} else {
		pc.WelfareProgram = ""
		pc.WelfareMonthsLeft = 0
		pc.WelfareMonthlyLocal = 0
		pc.WelfareCurrency = ""
		pc.WelfareCountryID = 0
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.welfare_enrolled", map[string]kernel.ParamValue{
		"Program": kernel.RefParam(kernel.NewTextRef("modern.welfare.program."+p.Program, nil)),
		"Monthly": kernel.MoneyValParam(p.MonthlyLocal, p.Currency),
		"Months":  kernel.IntParam(int64(p.Months)),
	}), nil)
	return nil
}

// --- 3. DayLabor ---

type DayLaborPayload struct{}

type dayLaborPlan struct {
	ActorID    kernel.EntityID
	HHPoolID   kernel.EntityID
	Currency   kernel.ResourceID
	PayLocal   kernel.Amount
	NextStress float64
	NextHealth float64
}

type dayLaborHandler struct{ eng *Engine }

func (h *dayLaborHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.adultSurvivalContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if state.StoryletCooldowns != nil && state.StoryletCooldowns["day_labor"] > state.Clock.Tick {
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: int(state.StoryletCooldowns["day_labor"] - state.Clock.Tick),
			Detail:         "day labor available once per month",
		}
	}
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	employed := hasCar && car.EmployerID != 0
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	cashBal := state.Ledger.Balance(actor.ID, cc.Currency)
	lowCashCap, _ := kernel.MulDiv(scaledWage, 150, 100)
	if employed && pc.HousingMode != modern.HousingEmergency && (scaledWage <= 0 || cashBal >= lowCashCap) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Low cash/distress",
			PrereqTextRU: "Нужда",
			Detail:       "day labor reserved for unemployed, homeless, or low-cash households",
		}
	}
	pay, _ := kernel.MulDiv(scaledWage, 22, 100)
	if pay < 15_000 {
		pay = 15_000
	}
	pool := cc.HouseholdPoolID
	if pool == 0 {
		pool = cc.TreasuryID
	}
	curStress := actor.BaseStats["core:stat:stress"]
	nextStress := math.Min(100.0, curStress+5.0)
	curHealth := actor.BaseStats["core:stat:health"]
	nextHealth := curHealth
	if nextHealth > 15.0 {
		nextHealth = math.Max(15.0, curHealth-2.0)
	}
	return ActionPlan{
		CommandType: CmdDayLabor,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.day_labor", nil),
				Before: h.eng.FormatDisplayMoney(cashBal, cc.Currency),
				After:  h.eng.FormatDisplayMoney(cashBal+pay, cc.Currency),
				Delta:  "+" + h.eng.FormatDisplayMoney(pay, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.stress", nil),
				Before: fmt.Sprintf("%.0f", curStress),
				After:  fmt.Sprintf("%.0f", nextStress),
				Delta:  "+5",
			},
			{
				Label:  kernel.NewTextRef("modern.delta.health", nil),
				Before: fmt.Sprintf("%.0f", curHealth),
				After:  fmt.Sprintf("%.0f", nextHealth),
				Delta:  fmt.Sprintf("%+.0f", nextHealth-curHealth),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: dayLaborPlan{
			ActorID: actor.ID, HHPoolID: pool, Currency: cc.Currency,
			PayLocal: pay, NextStress: nextStress, NextHealth: nextHealth,
		},
	}, nil
}

func (*dayLaborHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(dayLaborPlan)
	if !ok {
		return fmt.Errorf("%w: invalid day_labor plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: missing active actor", ErrInvalidCommand)
	}
	if p.HHPoolID != 0 && p.PayLocal > 0 && p.Currency != "" {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Currency, p.PayLocal, "survival:day_labor", true); err != nil {
			return err
		}
	}
	actor.BaseStats["core:stat:stress"] = p.NextStress
	actor.BaseStats["core:stat:health"] = p.NextHealth
	if ws.StoryletCooldowns == nil {
		ws.StoryletCooldowns = make(map[string]kernel.Tick)
	}
	ws.StoryletCooldowns["day_labor"] = ws.Clock.Tick + 1
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.day_labor_paid", map[string]kernel.ParamValue{
		"Pay": kernel.MoneyValParam(p.PayLocal, p.Currency),
	}), nil)
	return nil
}

// --- 4. RequestFamilyShelter ---

type RequestFamilyShelterPayload struct{}

type requestFamilyShelterPlan struct {
	ActorID    kernel.EntityID
	OldLeaseID kernel.ContractID
	Currency   kernel.ResourceID
	PrevRent   kernel.Amount
}

type requestFamilyShelterHandler struct{ eng *Engine }

func (h *requestFamilyShelterHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, city, cc, err := h.eng.adultSurvivalContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.HousingMode == modern.HousingParents {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusCompleted, Detail: "already living with parents",
		}
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	cashBal := state.Ledger.Balance(actor.ID, cc.Currency)
	if pc.HousingMode != modern.HousingEmergency && (pc.HousingMode != modern.HousingRoommates || (scaledWage > 0 && cashBal >= scaledWage)) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Housing distress",
			PrereqTextRU: "Жилищный кризис",
			Detail:       "family shelter reserved for housing distress",
		}
	}
	if !modern.HasLivingLocalParent(state, h.eng.Components, actor.ID, pc.ResidenceCityID, 30) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Living local parent",
			PrereqTextRU: "Родитель рядом",
			Detail:       "no living local parent available for emergency shelter",
		}
	}
	var oldLeaseID kernel.ContractID
	prevRent := modern.ComputeHousingMonthlyRent(scaledWage, city.RentIndex, pc.HousingMode, pc.HousingTier, false, false)
	if pc.PrimaryLeaseContractID != 0 {
		if lc := state.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
			oldLeaseID = lc.ID
			prevRent = lc.Amount
		}
	}
	return ActionPlan{
		CommandType: CmdRequestFamilyShelter,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.housing_rent", nil),
				Before: h.eng.FormatDisplayMoney(prevRent, cc.Currency),
				After:  h.eng.FormatDisplayMoney(0, cc.Currency),
				Delta:  fmt.Sprintf("%s -> %s", h.eng.FormatDisplayMoney(prevRent, cc.Currency), h.eng.FormatDisplayMoney(0, cc.Currency)),
			},
		},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: requestFamilyShelterPlan{ActorID: actor.ID, OldLeaseID: oldLeaseID, Currency: cc.Currency, PrevRent: prevRent},
	}, nil
}

func (*requestFamilyShelterHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(requestFamilyShelterPlan)
	if !ok {
		return fmt.Errorf("%w: invalid request_family_shelter plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: missing active actor", ErrInvalidCommand)
	}
	pc, okPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !okPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if p.OldLeaseID != 0 {
		if lc := ws.Contracts.Get(p.OldLeaseID); lc != nil {
			lc.Active = false
			lc.ArrearsAmount = 0
		}
		pc.PrimaryLeaseContractID = 0
		pc.LeaseDepositHeld = 0
		pc.LeaseLockUntilTick = 0
		ws.Contracts.RebuildIndexes()
	}
	wasEmergency := pc.HousingMode == modern.HousingEmergency
	pc.HousingMode = modern.HousingParents
	pc.HousingTier = ""
	pc.EmergencyHousingMonths = 0
	if wasEmergency {
		modern.GrantEarnedTrait(&pc, modern.EarnedResilientSurvivor)
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	if wasEmergency {
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.exited_emergency_housing", nil), nil)
	} else {
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.housing_changed", map[string]kernel.ParamValue{
			"Mode": kernel.RefParam(kernel.NewTextRef("modern.housing_mode."+modern.HousingParents, nil)),
		}), nil)
	}
	return nil
}
