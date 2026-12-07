package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
)

// Canonical crime, prison custody, money laundering, and expungement command types.
const (
	CmdCommitOffense    = "commit_offense"
	CmdSetPrisonRoutine = "set_prison_routine"
	CmdLaunderProceeds  = "launder_proceeds"
	CmdExpungeRecord    = "expunge_record"
)

// Laundering mode identifiers.
const (
	LaunderModeBusinessFront = "business_front"
	LaunderModeOffshore      = "offshore"
)

// CommitOffensePayload executes one T1–T3 criminal operation or toggles the solo underground racket.
type CommitOffensePayload struct {
	OffenseID string        `json:"offense_id"`
	StakeUSD  kernel.Amount `json:"stake_usd,omitempty"`
}

// SetPrisonRoutinePayload switches the active standing custodial routine while incarcerated.
type SetPrisonRoutinePayload struct {
	Routine string `json:"routine"`
}

// LaunderProceedsPayload converts dirty criminal proceeds into clean usable capital with structuring haircut/tax.
type LaunderProceedsPayload struct {
	Mode      string        `json:"mode"` // "business_front" | "offshore"
	AmountUSD kernel.Amount `json:"amount_usd,omitempty"`
}

// ExpungeRecordPayload files an expungement/pardon petition for an eligible completed conviction.
type ExpungeRecordPayload struct {
	ConvictionID string `json:"conviction_id,omitempty"`
}

func (e *Engine) registerCrimeCommands() {
	e.RegisterCommand(CmdCommitOffense, &commitOffenseHandler{eng: e})
	e.RegisterCommand(CmdSetPrisonRoutine, &setPrisonRoutineHandler{eng: e})
	e.RegisterCommand(CmdLaunderProceeds, &launderProceedsHandler{eng: e})
	e.RegisterCommand(CmdExpungeRecord, &expungeRecordHandler{eng: e})
}

// reconcileCrimeGovernanceOnLoad hydrates 186-country governance fields on legacy saves deterministically.
func (e *Engine) reconcileCrimeGovernanceOnLoad(_ string) {
	if e == nil || e.State == nil || e.Components == nil {
		return
	}
	ws := e.State
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(cid)
		if ent == nil || !ent.Alive {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, e.Components, modern.CompCountry); ok &&
			cc.CorruptionIndex <= 0 && cc.RuleOfLaw <= 0 {
			modern.HydrateCountryGovernance(&cc)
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
			if c.CorruptionIndex <= 0 && c.RuleOfLaw <= 0 {
				modern.HydrateSimLODGovernance(c)
				changed = true
			}
		}
		if changed {
			_ = kernel.SetComponent(ent, e.Components, modern.CompSimLOD, comp)
		}
	}
}

func toWireOdds(e *Engine, res modern.LogOddsResult) *wire.OddsBreakdownDTO {
	factors := make([]wire.OddsFactorDTO, 0, len(res.Factors))
	for _, f := range res.Factors {
		factors = append(factors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{
				Key:  f.LabelKey,
				Text: e.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil)),
			},
			Delta: f.Delta,
		})
	}
	return &wire.OddsBreakdownDTO{
		BaseRate:  res.BaseRate,
		Factors:   factors,
		FinalOdds: res.FinalOdds,
	}
}

func actorActiveBusinessFront(state *kernel.WorldState, comps *kernel.ComponentRegistry, actorID kernel.EntityID) (hasFront bool, maxMonthlyRevUSD kernel.Amount) {
	if state == nil || state.Graph == nil || actorID == 0 {
		return false, 0
	}
	for _, e := range state.Graph.Outgoing(actorID, kernel.RelOwns) {
		bEnt := state.Entities.Get(e.To)
		if bEnt == nil || !bEnt.Alive || (bEnt.Kind != kernel.KindBusiness && bEnt.Kind != kernel.KindFirm) {
			continue
		}
		fc, ok, _ := kernel.GetComponent[modern.FirmComponent](bEnt, comps, modern.CompFirm)
		if !ok {
			continue
		}
		hasFront = true
		rev := fc.MonthlyRevenue
		if rev < 1_000_000 {
			rev = 1_000_000
		}
		revUSD := modern.ConvertCurrencyFX(state, rev, fc.Currency, kernel.ReserveCurrency)
		if revUSD > maxMonthlyRevUSD {
			maxMonthlyRevUSD = revUSD
		}
	}
	return hasFront, maxMonthlyRevUSD
}

func maxAmountLocal(a, b kernel.Amount) kernel.Amount {
	if a >= b {
		return a
	}
	return b
}

// --- 1. CmdCommitOffense ---

type commitOffensePlan struct {
	ActorID       kernel.EntityID
	HHPoolID      kernel.EntityID
	Currency      kernel.ResourceID
	FXRate        float64
	DepthUSD      kernel.Amount
	Def           modern.OffenseDef
	Gov           modern.CountryGovernanceProfile
	CityWageUSD   kernel.Amount
	CountryISO3   string
	StakeUSD      kernel.Amount
	StakeLocal    kernel.Amount
	MinPayUSD     kernel.Amount
	MaxPayUSD     kernel.Amount
	SuccessOdds   float64
	DetectionOdds float64
	ToggleOff     bool
}

type commitOffenseHandler struct{ eng *Engine }

func (h *commitOffenseHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CommitOffensePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	def, ok := modern.OffenseDefByID(p.OffenseID)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown offense %q", ErrInvalidCommand, p.OffenseID)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < def.MinAge {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusAgeLocked,
			MinAge:       def.MinAge,
			PrereqTextEN: fmt.Sprintf("Age %d+", def.MinAge),
			PrereqTextRU: fmt.Sprintf("Возраст %d+", def.MinAge),
			Detail:       fmt.Sprintf("crime_requires_min_age_%d", def.MinAge),
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated || pc.LegalStatus == modern.LegalStatusArrested {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Custody",
			PrereqTextRU: "Под стражей",
			Detail:       "crime_blocked_in_custody",
		}
	}
	toggleOff := def.IsToggleRacket && pc.RacketActive
	if !toggleOff && pc.OffenseCooldowns != nil && state.Clock.Tick < pc.OffenseCooldowns[def.ID] {
		left := int(pc.OffenseCooldowns[def.ID] - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: left,
			PrereqTextEN:   fmt.Sprintf("Wait %dm", left),
			PrereqTextRU:   fmt.Sprintf("Ждать %dм", left),
			Detail:         "offense cooldown active",
		}
	}
	bwCap := pc.BandwidthCap
	if bwCap <= 0 {
		bwCap = 100
	}
	if !toggleOff && pc.BandwidthUsed+def.BandwidthCost > bwCap {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Bandwidth",
			PrereqTextRU: "Ресурс",
			Detail:       "insufficient bandwidth for offense",
		}
	}

	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	hasFront, _ := actorActiveBusinessFront(state, h.eng.Components, actor.ID)
	switch def.ID {
	case modern.OffenseEmbezzlement:
		if (!hasCar || car.EmployerID == 0 || car.Rung < 2) && !hasFront {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Rung 2+ / Business",
				PrereqTextRU: "Ур. 2+ / Бизнес",
				Detail:       "embezzlement_requires_position",
			}
		}
	case modern.OffenseShellTaxFraud:
		if !hasFront && modern.EstimateNetWorthUSD(state, h.eng.Components, actor.ID) < 10_000_000 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Business / $100K+ NW",
				PrereqTextRU: "Бизнес / Капитал $100K+",
				Detail:       "tax_fraud_requires_assets",
			}
		}
	}

	fx := state.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	cityWageUSD := modern.ConvertCurrencyFX(state, city.MedianFormalWage, cc.Currency, kernel.ReserveCurrency)
	if cityWageUSD < 100_000 {
		cityWageUSD = 250_000
	}

	var stakeUSD, stakeLocal kernel.Amount
	if !toggleOff && def.RequiresStake {
		stakeUSD = p.StakeUSD
		if def.FixedMinStake > 0 {
			if stakeUSD < def.FixedMinStake {
				stakeUSD = def.FixedMinStake
			}
			if def.FixedMaxStake > 0 && stakeUSD > def.FixedMaxStake {
				stakeUSD = def.FixedMaxStake
			}
		} else if stakeUSD <= 0 {
			stakeUSD = maxAmountLocal(100_000, cityWageUSD/2)
		}
		stakeLocal = modern.USDToLocalRounded(stakeUSD, fx)
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, stakeLocal) {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: stakeLocal,
				RequiredCcy:   cc.Currency,
				Detail:        "insufficient cash for operation stake",
			}
		}
	}

	minPayUSD := kernel.Amount(math.Round(float64(cityWageUSD) * def.MinWageMult))
	maxPayUSD := kernel.Amount(math.Round(float64(cityWageUSD) * def.MaxWageMult))
	if def.ID == modern.OffenseInsiderTrading {
		minPayUSD = kernel.Amount(math.Round(float64(stakeUSD) * 1.25))
		maxPayUSD = kernel.Amount(math.Round(float64(stakeUSD) * 2.20))
	}
	if minPayUSD < 15_000 {
		minPayUSD = 15_000
	}
	if maxPayUSD < minPayUSD {
		maxPayUSD = minPayUSD
	}

	gov := modern.EffectiveCountryGovernance(cc)
	edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	stress := actor.BaseStats["core:stat:stress"]
	curRung := 0
	if hasCar {
		curRung = car.Rung
	}
	succRes := modern.ComputeOffenseSuccessOdds(modern.OffenseSuccessInput{
		Def:            def,
		Innate:         pc.Innate,
		Stress:         stress,
		Education:      edu,
		UnderworldRep:  pc.UnderworldRep,
		CareerRung:     curRung,
		ComplianceRisk: pc.ComplianceRisk,
		HasBizFront:    hasFront,
		GDPPerCapita:   cc.GDPPerCapitaUSD,
	})
	_, activeConv := modern.CountActiveConvictions(pc.CriminalRecord)
	riskRes := modern.ComputeOffenseDetectionOdds(modern.OffenseDetectionInput{
		Def:               def,
		Innate:            pc.Innate,
		ClearanceMult:     gov.EnforcementClearanceMult,
		IllicitHeat:       pc.IllicitHeat,
		ActiveConvictions: activeConv,
		StakeUSD:          maxAmountLocal(stakeUSD, maxPayUSD),
		HasBizFront:       hasFront,
		LegalDefenseTier:  pc.LegalDefenseTier,
		OffshoreCustodyOK: pc.OffshoreBalanceUSD >= 5_000_000,
	})

	var guaranteed []PlanDelta
	if def.IsToggleRacket {
		beforeTxt, afterTxt := "Off", "Active"
		beforeRef, afterRef := bilingualRef("Off", "Выкл"), bilingualRef("Active", "Активен")
		if toggleOff {
			beforeTxt, afterTxt = "Active", "Off"
			beforeRef, afterRef = bilingualRef("Active", "Активен"), bilingualRef("Off", "Выкл")
		}
		guaranteed = append(guaranteed, PlanDelta{
			Label:     kernel.NewTextRef("modern.crime.offense."+def.ID, nil),
			Before:    beforeTxt,
			BeforeRef: beforeRef,
			After:     afterTxt,
			AfterRef:  afterRef,
			Delta:     afterTxt,
			DeltaRef:  afterRef,
		})
	} else if stakeLocal > 0 {
		cashBal := state.Ledger.Balance(actor.ID, cc.Currency)
		afterCash := cashBal - stakeLocal
		if afterCash < 0 {
			afterCash = 0
		}
		guaranteed = append(guaranteed, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
			Before: h.eng.FormatDisplayMoney(cashBal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(afterCash, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(stakeLocal, cc.Currency),
		})
	}

	oddsDTO := toWireOdds(h.eng, succRes)
	if def.IsToggleRacket {
		oddsDTO = &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0}
	}
	var riskDTO *wire.OddsBreakdownDTO
	if !toggleOff {
		riskDTO = toWireOdds(h.eng, riskRes)
	}

	var onSucc, onFail []PlanDelta
	if !toggleOff {
		avgPayStr := modern.FormatUSDDisplay((minPayUSD + maxPayUSD) / 2)
		onSucc = append(onSucc,
			PlanDelta{
				Label:  kernel.NewTextRef("modern.delta.illicit_heat", nil),
				Before: fmt.Sprintf("%.0f%%", pc.IllicitHeat),
				After:  fmt.Sprintf("%.0f%%", clampFloat(pc.IllicitHeat+def.HeatDelta, 0, 100)),
				Delta:  fmt.Sprintf("+%.0f%%", def.HeatDelta),
			},
			PlanDelta{
				Label:  kernel.NewTextRef("modern.delta.dirty_proceeds", nil),
				Before: modern.FormatUSDDisplay(pc.DirtyProceedsUSD),
				After:  "~" + avgPayStr,
				Delta:  "+" + avgPayStr,
			},
		)
		cleanRef := kernel.NewTextRef("modern.legal.clean", nil)
		arrRef := kernel.NewTextRef("modern.legal.arrested", nil)
		onFail = append(onFail, PlanDelta{
			Label:     kernel.NewTextRef("modern.delta.criminal_record", nil),
			Before:    h.eng.RenderTextRef("en", cleanRef),
			BeforeRef: &cleanRef,
			After:     h.eng.RenderTextRef("en", arrRef),
			AfterRef:  &arrRef,
			Delta:     fmt.Sprintf("%.0f%%", riskRes.FinalOdds*100),
		})
	}

	return ActionPlan{
		CommandType:      CmdCommitOffense,
		GuaranteedDeltas: guaranteed,
		Odds:             oddsDTO,
		RiskOdds:         riskDTO,
		OnSuccess:        onSucc,
		OnFailure:        onFail,
		InternalData: commitOffensePlan{
			ActorID:       actor.ID,
			HHPoolID:      cc.HouseholdPoolID,
			Currency:      cc.Currency,
			FXRate:        fx,
			DepthUSD:      city.MonthlyDepthUSD,
			Def:           def,
			Gov:           gov,
			CityWageUSD:   cityWageUSD,
			CountryISO3:   cc.ISO3,
			StakeUSD:      stakeUSD,
			StakeLocal:    stakeLocal,
			MinPayUSD:     minPayUSD,
			MaxPayUSD:     maxPayUSD,
			SuccessOdds:   succRes.FinalOdds,
			DetectionOdds: riskRes.FinalOdds,
			ToggleOff:     toggleOff,
		},
	}, nil
}

func (h *commitOffenseHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(commitOffensePlan)
	if !ok {
		return fmt.Errorf("%w: invalid commit_offense plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)

	if p.Def.IsToggleRacket {
		pc.RacketActive = !p.ToggleOff
		if pc.RacketActive {
			pc.RacketCityID = pc.ResidenceCityID
		} else {
			pc.RacketCityID = 0
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.racket_toggled", nil), nil)
		return nil
	}

	if p.StakeLocal > 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.StakeLocal, depth, "crime:stake_"+p.Def.ID); err != nil {
			return err
		}
	}
	if pc.OffenseCooldowns == nil {
		pc.OffenseCooldowns = make(map[string]kernel.Tick)
	}
	pc.OffenseCooldowns[p.Def.ID] = ws.Clock.Tick + kernel.Tick(maxIntSim(p.Def.CooldownMonths, 1))

	rngExec := kernel.SplitRNG(ws.Seed, "crime_exec_"+p.Def.ID, p.ActorID, ws.Clock.Tick)
	var illicitUSD kernel.Amount
	opRef := kernel.NewTextRef("modern.crime.offense."+p.Def.ID, nil)

	if rngExec.Float64() < p.SuccessOdds {
		span := p.MaxPayUSD - p.MinPayUSD
		grossUSD := p.MinPayUSD
		if span > 0 {
			grossUSD += kernel.Amount(math.Round(rngExec.Float64() * float64(span)))
		}
		grossLocal := modern.USDToLocalRounded(grossUSD, p.FXRate)
		if grossLocal > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Currency, grossLocal, "crime:proceeds_"+p.Def.ID, true); err != nil {
				return err
			}
		}
		illicitUSD = grossUSD
		pc.DirtyProceedsUSD += grossUSD
		pc.IllicitHeat = clampFloat(pc.IllicitHeat+p.Def.HeatDelta, 0, 100)
		pc.UnderworldRep = clampFloat(pc.UnderworldRep+p.Def.UnderworldDelta, 0, 100)
		pc.ComplianceRisk = clampFloat(pc.ComplianceRisk+p.Def.ComplianceDelta, 0, 100)
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+p.Def.RepDelta, -100, 100)
		if p.Def.DelayedHazardYr > 0 && p.Def.LookbackMonths > 0 {
			pc.DelayedInvestigations = append(pc.DelayedInvestigations, modern.DelayedInvestigation{
				ID:           fmt.Sprintf("inv_%s_%d", p.Def.ID, ws.Clock.Tick),
				OffenseID:    p.Def.ID,
				Class:        p.Def.Class,
				CountryISO3:  p.CountryISO3,
				IllicitUSD:   grossUSD,
				AnnualHazard: p.Def.DelayedHazardYr,
				ExpiresTick:  ws.Clock.Tick + kernel.Tick(p.Def.LookbackMonths),
			})
		}
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.crime_success", map[string]kernel.ParamValue{
			"Op":     kernel.RefParam(opRef),
			"Amount": kernel.StrParam(h.eng.FormatDisplayMoney(grossLocal, p.Currency)),
		}), nil)
	} else {
		pc.IllicitHeat = clampFloat(pc.IllicitHeat+p.Def.HeatDelta*0.6, 0, 100)
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+p.Def.RepDelta, -100, 100)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.crime_botched", map[string]kernel.ParamValue{
			"Op":   kernel.RefParam(opRef),
			"Heat": kernel.IntParam(int64(math.Round(pc.IllicitHeat))),
		}), nil)
	}

	rngDet := kernel.SplitRNG(ws.Seed, "crime_detect_"+p.Def.ID, p.ActorID, ws.Clock.Tick)
	if rngDet.Float64() < p.DetectionOdds && pc.PendingCase == nil && !modern.HasPendingInterruptStorylet(ws, modern.StoryletCriminalArrestBooking) {
		_, priorFel := modern.CountActiveConvictions(pc.CriminalRecord)
		victimInj := p.Def.Class == modern.OffenseClassFelViolent && rngDet.Float64() < 0.25
		lc := modern.BuildLegalCase(rngDet, ws.Clock.Tick, p.Def.ID, p.Def.Class, p.CountryISO3, maxAmountLocal(illicitUSD, p.StakeUSD), priorFel, p.Gov, victimInj)
		pc.LegalStatus = modern.LegalStatusArrested
		pc.PendingCase = &lc
		intr := modern.BuildArrestBookingInterrupt(ws.Clock.Tick, lc)
		intr.EventSeq = ws.NextEventSeq()
		ws.EnqueueInterrupt(intr)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.crime_arrested", map[string]kernel.ParamValue{
			"Op": kernel.RefParam(opRef),
		}), nil)
	}

	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- 2. CmdSetPrisonRoutine ---

type setPrisonRoutinePlan struct {
	ActorID kernel.EntityID
	Routine string
}

type setPrisonRoutineHandler struct{ eng *Engine }

func (h *setPrisonRoutineHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetPrisonRoutinePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus != modern.LegalStatusIncarcerated || pc.PrisonState == nil {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Incarcerated",
			PrereqTextRU: "В заключении",
			Detail:       "prison_routine_requires_incarceration",
		}
	}
	norm := modern.NormalizePrisonRoutine(p.Routine)
	beforeRef := kernel.NewTextRef("modern.prison.routine."+modern.NormalizePrisonRoutine(pc.PrisonState.Routine), nil)
	afterRef := kernel.NewTextRef("modern.prison.routine."+norm, nil)
	return ActionPlan{
		CommandType: CmdSetPrisonRoutine,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.prison_routine", nil),
			Before:    h.eng.RenderTextRef("en", beforeRef),
			BeforeRef: &beforeRef,
			After:     h.eng.RenderTextRef("en", afterRef),
			AfterRef:  &afterRef,
			Delta:     h.eng.RenderTextRef("en", afterRef),
			DeltaRef:  &afterRef,
		}},
		Odds:         &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
		InternalData: setPrisonRoutinePlan{ActorID: actor.ID, Routine: norm},
	}, nil
}

func (h *setPrisonRoutineHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setPrisonRoutinePlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_prison_routine plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if pc.PrisonState == nil {
		return fmt.Errorf("%w: not incarcerated", ErrInvalidCommand)
	}
	pc.PrisonState.Routine = p.Routine
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- 3. CmdLaunderProceeds ---

type launderProceedsPlan struct {
	ActorID      kernel.EntityID
	HHPoolID     kernel.EntityID
	TreasuryID   kernel.EntityID
	Currency     kernel.ResourceID
	DepthUSD     kernel.Amount
	Mode         string
	GrossUSD     kernel.Amount
	HaircutLocal kernel.Amount
	TaxLocal     kernel.Amount
	HasFront     bool
	CompDelta    float64
}

type launderProceedsHandler struct{ eng *Engine }

func (h *launderProceedsHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p LaunderProceedsPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	mode := p.Mode
	if mode == "" {
		mode = LaunderModeBusinessFront
	}
	if mode != LaunderModeBusinessFront && mode != LaunderModeOffshore {
		return ActionPlan{}, fmt.Errorf("%w: invalid launder mode %q", ErrInvalidCommand, p.Mode)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "crime_blocked_in_custody"}
	}
	if pc.DirtyProceedsUSD <= 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Dirty Proceeds",
			PrereqTextRU: "Теневая выручка",
			Detail:       "no_dirty_proceeds_to_launder",
		}
	}

	hasFront, maxRevUSD := actorActiveBusinessFront(state, h.eng.Components, actor.ID)
	var capUSD kernel.Amount
	var haircutRate, corpTaxRate, compDelta float64
	if mode == LaunderModeBusinessFront {
		if !hasFront {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Owned Business",
				PrereqTextRU: "Свой бизнес",
				Detail:       "launder_business_requires_owned_firm",
			}
		}
		capUSD = maxAmountLocal(2_500_000, (maxRevUSD*40)/100)
		haircutRate = clampFloat(0.22-pc.LaunderEffBonus, 0.08, 0.30)
		corpTaxRate = 0.15
	} else {
		if pc.OffshoreBalanceUSD < 5_000_000 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "$50K+ Offshore",
				PrereqTextRU: "Офшор $50K+",
				Detail:       "launder_offshore_requires_50k",
			}
		}
		capUSD = maxAmountLocal(5_000_000, pc.OffshoreBalanceUSD)
		haircutRate = clampFloat(0.10-pc.LaunderEffBonus*0.5, 0.05, 0.12)
		compDelta = 4.0
	}

	grossUSD := p.AmountUSD
	if grossUSD <= 0 || grossUSD > pc.DirtyProceedsUSD {
		grossUSD = pc.DirtyProceedsUSD
	}
	if grossUSD > capUSD {
		grossUSD = capUSD
	}

	fx := state.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	haircutUSD := kernel.Amount(math.Round(float64(grossUSD) * haircutRate))
	taxUSD := kernel.Amount(math.Round(float64(grossUSD) * corpTaxRate))
	haircutLocal := modern.USDToLocalRounded(haircutUSD, fx)
	taxLocal := modern.USDToLocalRounded(taxUSD, fx)
	totalCostLocal := haircutLocal + taxLocal
	if totalCostLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, totalCostLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: totalCostLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient cash for laundering structuring cost",
		}
	}

	nextDirty := pc.DirtyProceedsUSD - grossUSD
	nextHeat := clampFloat(pc.IllicitHeat-3.0, 0, 100)
	return ActionPlan{
		CommandType: CmdLaunderProceeds,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.dirty_proceeds", nil),
				Before: modern.FormatUSDDisplay(pc.DirtyProceedsUSD),
				After:  modern.FormatUSDDisplay(nextDirty),
				Delta:  "-" + modern.FormatUSDDisplay(grossUSD),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.illicit_heat", nil),
				Before: fmt.Sprintf("%.0f%%", pc.IllicitHeat),
				After:  fmt.Sprintf("%.0f%%", nextHeat),
				Delta:  fmt.Sprintf("%.0f%%", nextHeat-pc.IllicitHeat),
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1.0, FinalOdds: 1.0},
		InternalData: launderProceedsPlan{
			ActorID:      actor.ID,
			HHPoolID:     cc.HouseholdPoolID,
			TreasuryID:   cc.TreasuryID,
			Currency:     cc.Currency,
			DepthUSD:     city.MonthlyDepthUSD,
			Mode:         mode,
			GrossUSD:     grossUSD,
			HaircutLocal: haircutLocal,
			TaxLocal:     taxLocal,
			HasFront:     hasFront,
			CompDelta:    compDelta,
		},
	}, nil
}

func (h *launderProceedsHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(launderProceedsPlan)
	if !ok {
		return fmt.Errorf("%w: invalid launder_proceeds plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if p.HaircutLocal > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.HaircutLocal, depth, "crime:launder_haircut"); err != nil {
			return err
		}
	}
	if p.TaxLocal > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.TaxLocal, depth, "crime:launder_corptax"); err != nil {
			return err
		}
	}

	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.DirtyProceedsUSD = maxAmountLocal(0, pc.DirtyProceedsUSD-p.GrossUSD)
	pc.IllicitHeat = clampFloat(pc.IllicitHeat-3.0, 0, 100)
	if p.CompDelta > 0 {
		pc.ComplianceRisk = clampFloat(pc.ComplianceRisk+p.CompDelta, 0, 100)
	}

	totalFeeStr := h.eng.FormatDisplayMoney(p.HaircutLocal+p.TaxLocal, p.Currency)
	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.proceeds_laundered", map[string]kernel.ParamValue{
		"Gross": kernel.StrParam(modern.FormatUSDDisplay(p.GrossUSD)),
		"Fee":   kernel.StrParam(totalFeeStr),
	}), nil)

	if p.GrossUSD >= 5_000_000 && !p.HasFront {
		if kernel.SplitRNG(ws.Seed, "aml_sar_check", p.ActorID, ws.Clock.Tick).Float64() < 0.05 && pc.PendingCase == nil {
			cEnt := ws.Entities.Get(pc.ResidenceCountryID)
			var cc modern.CountryComponent
			if cEnt != nil {
				cc, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
			}
			gov := modern.EffectiveCountryGovernance(cc)
			_, priorFel := modern.CountActiveConvictions(pc.CriminalRecord)
			lc := modern.BuildLegalCase(kernel.SplitRNG(ws.Seed, "aml_sar_case", p.ActorID, ws.Clock.Tick), ws.Clock.Tick, modern.OffenseShellTaxFraud, modern.OffenseClassFelWhiteCol, cc.ISO3, p.GrossUSD, priorFel, gov, false)
			pc.LegalStatus = modern.LegalStatusArrested
			pc.PendingCase = &lc
			intr := modern.BuildArrestBookingInterrupt(ws.Clock.Tick, lc)
			intr.EventSeq = ws.NextEventSeq()
			ws.EnqueueInterrupt(intr)
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.launder_flagged", nil), nil)
		}
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- 4. CmdExpungeRecord ---

type expungeRecordPlan struct {
	ActorID      kernel.EntityID
	TreasuryID   kernel.EntityID
	Currency     kernel.ResourceID
	DepthUSD     kernel.Amount
	ConvictionID string
	FeeLocal     kernel.Amount
	Odds         float64
}

type expungeRecordHandler struct{ eng *Engine }

func (h *expungeRecordHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ExpungeRecordPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus != modern.LegalStatusClean && pc.LegalStatus != "" {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "expungement_requires_clean_status"}
	}
	if state.Clock.Tick < pc.ExpungementCooldownTick {
		left := int(pc.ExpungementCooldownTick - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: left,
			Detail:         "expungement cooldown active",
		}
	}

	var target *modern.ConvictionRecord
	unexpCount := 0
	for i := range pc.CriminalRecord {
		r := &pc.CriminalRecord[i]
		if !r.Expunged {
			unexpCount++
			if (p.ConvictionID == "" || r.ID == p.ConvictionID) && target == nil {
				target = r
			}
		}
	}
	if target == nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "no_unexpunged_conviction"}
	}
	waitMonths, feeUSD, _ := modern.ExpungementWaitAndFee(target.Class)
	if target.CompletedTick == 0 || state.Clock.Tick-target.CompletedTick < kernel.Tick(waitMonths) {
		var rem int
		if target.CompletedTick == 0 {
			rem = waitMonths
		} else {
			rem = waitMonths - int(state.Clock.Tick-target.CompletedTick)
		}
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: rem,
			PrereqTextEN:   fmt.Sprintf("Wait %dm", rem),
			PrereqTextRU:   fmt.Sprintf("Стаж %dм", rem),
			Detail:         "expungement_statutory_wait_active",
		}
	}

	fx := state.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	scaledUSD := modern.ScaledNominalAmount(feeUSD, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	feeLocal := modern.USDToLocalRounded(scaledUSD, fx)
	if feeLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: feeLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient cash for expungement filing",
		}
	}

	rep := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	employed := hasCar && car.EmployerID != 0
	hasEdu := actor.Tags["prison_ged"] || len(pc.EarnedDegrees) > 0
	expOdds := modern.ComputeExpungementOdds(*target, pc.LegalDefenseTier, rep, employed, hasEdu, unexpCount)

	cashBal := state.Ledger.Balance(actor.ID, cc.Currency)
	afterCash := cashBal - feeLocal
	if afterCash < 0 {
		afterCash = 0
	}

	return ActionPlan{
		CommandType: CmdExpungeRecord,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
			Before: h.eng.FormatDisplayMoney(cashBal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(afterCash, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
		}},
		Odds: toWireOdds(h.eng, expOdds),
		InternalData: expungeRecordPlan{
			ActorID:      actor.ID,
			TreasuryID:   cc.TreasuryID,
			Currency:     cc.Currency,
			DepthUSD:     city.MonthlyDepthUSD,
			ConvictionID: target.ID,
			FeeLocal:     feeLocal,
			Odds:         expOdds.FinalOdds,
		},
	}, nil
}

func (h *expungeRecordHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(expungeRecordPlan)
	if !ok {
		return fmt.Errorf("%w: invalid expunge_record plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if p.FeeLocal > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.FeeLocal, depth, "legal:expungement_fee"); err != nil {
			return err
		}
	}

	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if kernel.SplitRNG(ws.Seed, "expunge_"+p.ConvictionID, p.ActorID, ws.Clock.Tick).Float64() < p.Odds {
		for i := range pc.CriminalRecord {
			if pc.CriminalRecord[i].ID == p.ConvictionID {
				pc.CriminalRecord[i].Expunged = true
				pc.CriminalRecord[i].ExpungedTick = ws.Clock.Tick
				break
			}
		}
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.expunged", nil), nil)
	} else {
		pc.ExpungementCooldownTick = ws.Clock.Tick + 12
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.expungement_denied", map[string]kernel.ParamValue{
			"Wait": kernel.IntParam(12),
		}), nil)
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- Interrupt Cost & Choice Resolution for v0.17.0 Storylets ---

func (e *Engine) crimeInterruptCostLocal(ws *kernel.WorldState, actor *kernel.Entity, storyletID, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if ws == nil || actor == nil {
		return 0, "", 0
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return 0, "", 0
	}
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cEnt == nil {
		return 0, "", 0
	}
	cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
	if !hasCC || cc.Currency == "" {
		return 0, "", 0
	}
	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}

	switch storyletID {
	case modern.StoryletCriminalArrestBooking:
		if pc.PendingCase == nil {
			return 0, "", 0
		}
		switch choiceID {
		case "post_bail":
			return modern.USDToLocalRounded(pc.PendingCase.BailUSD, fx), cc.Currency, cc.TreasuryID
		case "use_bondsman":
			bondFeeUSD := maxAmountLocal(15_000, pc.PendingCase.BailUSD/10)
			return modern.USDToLocalRounded(bondFeeUSD, fx), cc.Currency, cc.HouseholdPoolID
		}
	case modern.StoryletPrisonParoleHearing:
		if choiceID == "retain_counsel" {
			return modern.USDToLocalRounded(modern.ScaledNominalAmount(150_000, cc.CPIIndex, ws.RedenomFactor[cc.Currency]), fx), cc.Currency, cc.HouseholdPoolID
		}
	case modern.StoryletPrisonYardConflict:
		if choiceID == "pay_tribute" {
			return modern.USDToLocalRounded(modern.ScaledNominalAmount(25_000, cc.CPIIndex, ws.RedenomFactor[cc.Currency]), fx), cc.Currency, cc.HouseholdPoolID
		}
	case modern.StoryletPrisonInfirmaryCheck:
		if choiceID == "specialist_care" {
			return modern.USDToLocalRounded(modern.ScaledNominalAmount(150_000, cc.CPIIndex, ws.RedenomFactor[cc.Currency]), fx), cc.Currency, cc.TreasuryID
		}
	case modern.StoryletGuardContrabandProp:
		if choiceID == "smuggle_channel" {
			return modern.USDToLocalRounded(modern.ScaledNominalAmount(120_000, cc.CPIIndex, ws.RedenomFactor[cc.Currency]), fx), cc.Currency, cc.HouseholdPoolID
		}
	case modern.StoryletGuardParolePull:
		switch choiceID {
		case "scrub_writeups":
			return modern.USDToLocalRounded(modern.ScaledNominalAmount(250_000, cc.CPIIndex, ws.RedenomFactor[cc.Currency]), fx), cc.Currency, cc.HouseholdPoolID
		case "bribe_escape":
			return modern.USDToLocalRounded(modern.ScaledNominalAmount(2_500_000, cc.CPIIndex, ws.RedenomFactor[cc.Currency]), fx), cc.Currency, cc.HouseholdPoolID
		}
	case modern.StoryletPublicExpressionCitation:
		if choiceID == "pay_fine" {
			return modern.USDToLocalRounded(modern.ScaledNominalAmount(50_000, cc.CPIIndex, ws.RedenomFactor[cc.Currency]), fx), cc.Currency, cc.TreasuryID
		}
	}
	return 0, "", 0
}

func (e *Engine) resolveCrimeStoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return
	}
	cc, _ := getCountryComp(ws, e.Components, pc.ResidenceCountryID)
	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	var depth kernel.Amount = 1_000_000_000
	if ci := ws.Entities.Get(pc.ResidenceCityID); ci != nil {
		if cityC, okC, _ := kernel.GetComponent[modern.CityComponent](ci, e.Components, modern.CompCity); okC && cityC.MonthlyDepthUSD > 0 {
			depth = cityC.MonthlyDepthUSD
		}
	}

	payChoice := func() {
		if cost, ccy, pool := e.crimeInterruptCostLocal(ws, actor, intr.StoryletID, choiceID); cost > 0 && pool != 0 {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, pool, ccy, ccy, cost, depth, "crime:"+intr.StoryletID+":"+choiceID)
		}
	}

	switch intr.StoryletID {
	case modern.StoryletCriminalArrestBooking:
		if pc.PendingCase == nil {
			return
		}
		payChoice()
		switch choiceID {
		case "post_bail":
			pc.PendingCase.BailEscrowUSD = pc.PendingCase.BailUSD
			pc.PendingCase.DetainedPretrial = false
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.bail_posted", map[string]kernel.ParamValue{
				"Amount": kernel.StrParam(modern.FormatUSDDisplay(pc.PendingCase.BailUSD)),
			}), nil)
		case "use_bondsman":
			feeUSD := maxAmountLocal(15_000, pc.PendingCase.BailUSD/10)
			pc.PendingCase.DetainedPretrial = false
			actor.BaseStats["core:stat:credit_score"] = clampFloat(actor.BaseStats["core:stat:credit_score"]-15, 300, 850)
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.bail_bondsman", map[string]kernel.ParamValue{
				"Amount": kernel.StrParam(modern.FormatUSDDisplay(feeUSD)),
			}), nil)
		default: // wait_detained
			pc.PendingCase.DetainedPretrial = true
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.pretrial_detained", nil), nil)
		}

	case modern.StoryletCriminalCourtHearing:
		if pc.PendingCase == nil {
			return
		}
		lc := *pc.PendingCase
		refundBail := func() {
			if lc.BailEscrowUSD > 0 && cc.TreasuryID != 0 {
				amtLocal := modern.USDToLocalRounded(lc.BailEscrowUSD, fx)
				_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, actor.ID, cc.Currency, amtLocal, "legal:bail_refund", true)
			}
		}
		imposeSentence := func(months int, fineUSD kernel.Amount) {
			if months <= 0 {
				months = 0
			}
			// Deduct affordable portion of fine immediately; remaining goes to FineOwedUSD.
			fineLocal := modern.USDToLocalRounded(fineUSD, fx)
			bal := ws.Ledger.Balance(actor.ID, cc.Currency)
			paidLocal := minAmt(bal, fineLocal)
			if paidLocal > 0 && cc.TreasuryID != 0 {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.TreasuryID, cc.Currency, cc.Currency, paidLocal, depth, "legal:criminal_fine")
			}
			paidUSD := kernel.Amount(math.Round(float64(paidLocal) / fx))
			if fineUSD > paidUSD {
				pc.FineOwedUSD += fineUSD - paidUSD
			}

			rec := modern.ConvictionRecord{
				ID:             fmt.Sprintf("conv_%s_%d", lc.OffenseID, ws.Clock.Tick),
				OffenseID:      lc.OffenseID,
				Class:          lc.Class,
				CountryISO3:    lc.CountryISO3,
				ConvictedTick:  ws.Clock.Tick,
				SentenceMonths: months,
				FineUSD:        fineUSD,
			}
			if months == 0 {
				rec.CompletedTick = ws.Clock.Tick
				pc.CriminalRecord = append(pc.CriminalRecord, rec)
				pc.LegalStatus = modern.LegalStatusClean
				pc.PendingCase = nil
				pc.PrisonState = nil
				return
			}
			pc.CriminalRecord = append(pc.CriminalRecord, rec)
			pc.LegalStatus = modern.LegalStatusIncarcerated
			pc.IncarceratedUntilTick = ws.Clock.Tick + kernel.Tick(months)
			pc.PendingCase = nil
			var nextParole kernel.Tick
			if months >= 12 {
				nextParole = ws.Clock.Tick + kernel.Tick(maxIntSim(6, months/2))
			}
			pc.PrisonState = &modern.PrisonState{
				Routine:            modern.PrisonRoutineYardPT,
				StartTick:          ws.Clock.Tick,
				OrigSentenceMonths: months,
				GoodBehavior:       55,
				NextParoleTick:     nextParole,
			}
		}

		if choiceID == "accept_plea" {
			refundBail()
			months := lc.PleaMonths
			imposeSentence(months, lc.PleaFineUSD)
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.plea_accepted", map[string]kernel.ParamValue{
				"Months": kernel.IntParam(int64(months)),
				"Fine":   kernel.StrParam(modern.FormatUSDDisplay(lc.PleaFineUSD)),
			}), nil)
		} else { // contest_trial
			_, priorFel := modern.CountActiveConvictions(pc.CriminalRecord)
			hasRet := pc.TaxRetainerActive || actor.Tags["retained_counsel"]
			tOdds := modern.ComputeCriminalTrialOdds(pc.LegalDefenseTier, lc.EvidenceStrength, priorFel, actor.BaseStats["core:stat:reputation"], pc.Innate.Normalized().Charisma, hasRet)
			refundBail()
			if kernel.SplitRNG(ws.Seed, "court_verdict_"+lc.CaseID, actor.ID, ws.Clock.Tick).Float64() < tOdds.FinalOdds {
				pc.PendingCase = nil
				pc.LegalStatus = modern.LegalStatusClean
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.trial_acquitted_case", nil), nil)
			} else {
				imposeSentence(lc.TrialMonths, lc.TrialFineUSD)
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.trial_convicted_case", map[string]kernel.ParamValue{
					"Months":  kernel.IntParam(int64(lc.TrialMonths)),
					"Forfeit": kernel.StrParam(modern.FormatUSDDisplay(lc.TrialFineUSD)),
				}), nil)
			}
		}

	case modern.StoryletPrisonParoleHearing:
		if pc.PrisonState == nil {
			return
		}
		payChoice()
		ps := pc.PrisonState
		defTier := pc.LegalDefenseTier
		if choiceID == "retain_counsel" && defTier < 1 {
			defTier = 1
		}
		_, priorFel := modern.CountActiveConvictions(pc.CriminalRecord)
		var guardBonus float64
		for _, eEdge := range ws.Graph.Outgoing(actor.ID, kernel.RelFixer) {
			if slices.Contains(eEdge.Tags, "role:prison_guard") || slices.Contains(eEdge.Tags, "role:corrupt_guard") {
				guardBonus = 0.25
				break
			}
		}
		pOdds := modern.ComputeParoleOdds(ps.GoodBehavior, ps.PrisonEduCompleted, priorFel <= 1, defTier, ps.Infractions, guardBonus)
		if kernel.SplitRNG(ws.Seed, "parole_vote", actor.ID, ws.Clock.Tick).Float64() < pOdds.FinalOdds {
			rem := maxIntSim(1, int(pc.IncarceratedUntilTick-ws.Clock.Tick))
			pc.LegalStatus = modern.LegalStatusParole
			pc.IncarceratedUntilTick = 0
			pc.PrisonState = nil
			pc.ParoleMonthsRemaining = rem
			pc.ParoleUntilTick = ws.Clock.Tick + kernel.Tick(rem)
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.parole_granted", map[string]kernel.ParamValue{
				"Months": kernel.IntParam(int64(rem)),
			}), nil)
		} else {
			ps.NextParoleTick = ws.Clock.Tick + 12
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.parole_denied", nil), nil)
		}

	case modern.StoryletPrisonYardConflict:
		payChoice()
		if pc.PrisonState == nil {
			return
		}
		switch choiceID {
		case "stand_ground":
			if float64(pc.Innate.Normalized().Physique) >= 11 {
				pc.UnderworldRep = clampFloat(pc.UnderworldRep+5, 0, 100)
			} else {
				actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-8, 5, 100)
				actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+10, 0, 100)
			}
		case "pay_tribute":
			pc.PrisonState.GoodBehavior = clampFloat(pc.PrisonState.GoodBehavior+2, 0, 100)
		case "report_guards":
			pc.PrisonState.SnitchFlag = true
			pc.PrisonState.GoodBehavior = clampFloat(pc.PrisonState.GoodBehavior+8, 0, 100)
			pc.UnderworldRep = clampFloat(pc.UnderworldRep-6, 0, 100)
		}

	case modern.StoryletPrisonLegalClinic:
		if pc.PrisonState == nil {
			return
		}
		switch choiceID {
		case "file_appeal":
			if pc.IncarceratedUntilTick > ws.Clock.Tick+2 && kernel.SplitRNG(ws.Seed, "prison_appeal", actor.ID, ws.Clock.Tick).Float64() < 0.35 {
				pc.IncarceratedUntilTick -= 2
			}
			pc.PrisonState.GoodBehavior = clampFloat(pc.PrisonState.GoodBehavior+4, 0, 100)
		case "tutor_inmates":
			pc.PrisonState.GoodBehavior = clampFloat(pc.PrisonState.GoodBehavior+7, 0, 100)
			actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+1.5, 0, 100)
		}

	case modern.StoryletPrisonInfirmaryCheck:
		payChoice()
		switch choiceID {
		case "clinic_care":
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+8, 5, 100)
		case "specialist_care":
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+18, 5, 100)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-6, 0, 100)
		case "tough_it_out":
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-4, 5, 100)
		}

	case modern.StoryletGuardContrabandProp:
		payChoice()
		if pc.PrisonState == nil {
			return
		}
		switch choiceID {
		case "decline_clean":
			pc.PrisonState.GoodBehavior = clampFloat(pc.PrisonState.GoodBehavior+4, 0, 100)
		case "trade_rumors":
			bindPrisonNetEdge(ws, actor.ID, intr.TargetID, kernel.RelFixer, 52, 0.35, []string{"origin:prison", "role:prison_guard", "prison_net"})
		case "smuggle_channel":
			bindPrisonNetEdge(ws, actor.ID, intr.TargetID, kernel.RelFixer, 68, 0.45, []string{"origin:prison", "role:corrupt_guard", "prison_net"})
			pc.PrisonState.HasContrabandChannel = true
			pc.PrisonState.ContrabandGuardID = intr.TargetID
			pc.IllicitHeat = clampFloat(pc.IllicitHeat+8, 0, 100)
		}

	case modern.StoryletGuardParolePull:
		payChoice()
		if pc.PrisonState == nil {
			return
		}
		switch choiceID {
		case "certify_conduct":
			bindPrisonNetEdge(ws, actor.ID, intr.TargetID, kernel.RelFixer, 60, 0.42, []string{"origin:prison", "role:prison_guard", "prison_net"})
			pc.PrisonState.GoodBehavior = clampFloat(pc.PrisonState.GoodBehavior+6, 0, 100)
		case "scrub_writeups":
			bindPrisonNetEdge(ws, actor.ID, intr.TargetID, kernel.RelFixer, 72, 0.50, []string{"origin:prison", "role:corrupt_guard", "prison_net"})
			pc.PrisonState.Infractions = 0
			pc.PrisonState.GoodBehavior = clampFloat(pc.PrisonState.GoodBehavior+10, 0, 100)
		case "bribe_escape":
			if kernel.SplitRNG(ws.Seed, "prison_escape", actor.ID, ws.Clock.Tick).Float64() < 0.45 {
				pc.LegalStatus = modern.LegalStatusFugitive
				pc.PendingCase = &modern.LegalCase{
					CaseID: fmt.Sprintf("esc_%d", ws.Clock.Tick), OffenseID: modern.OffenseUndergroundRkt, Class: modern.OffenseClassFelOrganized, CountryISO3: cc.ISO3,
					TrialMonths: maxIntSim(12, int(pc.IncarceratedUntilTick-ws.Clock.Tick)+12),
				}
				pc.IncarceratedUntilTick = 0
				pc.PrisonState = nil
				pc.IllicitHeat = clampFloat(pc.IllicitHeat+25, 0, 100)
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.prison_escape_success", nil), nil)
			} else {
				pc.IncarceratedUntilTick += 24
				pc.PrisonState.Infractions++
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.prison_escape_failed", nil), nil)
			}
		}

	case modern.StoryletInmateWhiteCollarCell:
		if pc.PrisonState == nil {
			return
		}
		switch choiceID {
		case "study_circle":
			actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+4, 0, 100)
			pc.PrisonState.GoodBehavior = clampFloat(pc.PrisonState.GoodBehavior+5, 0, 100)
		case "commissary_budget":
			bindPrisonNetEdge(ws, actor.ID, intr.TargetID, kernel.RelFixer, 58, 0.55, []string{"origin:prison", "role:white_collar_inmate", "prison_net"})
		case "shell_blueprints":
			bindPrisonNetEdge(ws, actor.ID, intr.TargetID, kernel.RelFixer, 72, 0.65, []string{"origin:prison", "role:white_collar_inmate", "prison_net"})
			pc.LaunderEffBonus = clampFloat(pc.LaunderEffBonus+0.05, 0, 0.15)
		}

	case modern.StoryletInmateSyndicateLt:
		if pc.PrisonState == nil {
			return
		}
		arch := modern.RegionalSyndicateArchetype(cc.ISO3, "")
		switch choiceID {
		case "keep_distance":
			pc.PrisonState.GoodBehavior = clampFloat(pc.PrisonState.GoodBehavior+4, 0, 100)
		case "block_solidarity":
			bindPrisonNetEdge(ws, actor.ID, intr.TargetID, kernel.RelSyndicateContact, 60, 0.60, []string{"origin:prison", "role:syndicate_lieutenant", "syndicate:" + arch, "prison_net"})
			pc.UnderworldRep = clampFloat(pc.UnderworldRep+6, 0, 100)
		case "syndicate_sponsor":
			bindPrisonNetEdge(ws, actor.ID, intr.TargetID, kernel.RelSyndicateContact, 76, 0.72, []string{"origin:prison", "role:syndicate_lieutenant", "syndicate:" + arch, "prison_net"})
			pc.PrisonState.SyndicateSponsorArchetype = arch
			pc.UnderworldRep = clampFloat(pc.UnderworldRep+12, 0, 100)
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.prison_syndicate_intro", map[string]kernel.ParamValue{
				"Target": kernel.EntityParam(intr.TargetID),
			}), nil)
		}

	case modern.StoryletPublicExpressionCitation:
		payChoice()
		switch choiceID {
		case "go_discreet":
			if actor.Tags == nil {
				actor.Tags = make(map[string]bool)
			}
			actor.Tags["discreet_mode"] = true
			delete(actor.Tags, "discreet_opt_out")
			for _, k := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
				for _, edge := range ws.Graph.Outgoing(actor.ID, k) {
					rel := ws.Graph.Get(edge.ID)
					if rel == nil {
						continue
					}
					filtered := make([]string, 0, len(rel.Tags)+1)
					for _, t := range rel.Tags {
						if t != "discreet_opt_out" {
							filtered = append(filtered, t)
						}
					}
					if !slices.Contains(filtered, "discreet_mode") {
						filtered = append(filtered, "discreet_mode")
					}
					rel.Tags = filtered
				}
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		case "pay_fine":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
		case "contest_charge":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+10, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-3, -100, 100)
		}
	}
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

func bindPrisonNetEdge(ws *kernel.WorldState, actorID, targetID kernel.EntityID, kind string, strength, influence float64, tags []string) {
	if ws == nil || ws.Graph == nil || actorID == 0 || targetID == 0 {
		return
	}
	if target := ws.Entities.Get(targetID); target == nil || !target.Alive {
		return
	}
	for _, existing := range ws.Graph.Outgoing(actorID, kind) {
		if existing.OtherEnd(actorID) == targetID {
			if rel := ws.Graph.Get(existing.ID); rel != nil {
				rel.Strength = clampFloat(maxFloat(rel.Strength, strength), 0, 100)
				if rel.Meta == nil {
					rel.Meta = make(map[string]float64)
				}
				rel.Meta[modern.MetaLastActionTick] = float64(ws.Clock.Tick)
			}
			return
		}
	}
	totB6a, fixCnt, synCnt := modern.CountUnderworldB6aContacts(ws, actorID)
	totAll := modern.CountNonFamilyLivingContacts(ws, actorID)
	if totAll >= modern.MaxNonFamilyLivingContacts || totB6a >= modern.MaxUnderworldB6aContacts {
		return
	}
	if kind == kernel.RelFixer && fixCnt >= modern.MaxFixerContacts {
		return
	}
	if kind == kernel.RelSyndicateContact && synCnt >= modern.MaxSyndicateContacts {
		return
	}
	ws.Graph.Add(kernel.Relation{
		From:      actorID,
		To:        targetID,
		Kind:      kind,
		Strength:  strength,
		Tags:      tags,
		CreatedAt: ws.Clock.Tick,
		Meta: map[string]float64{
			modern.MetaInfluence:      influence,
			modern.MetaLastActionTick: float64(ws.Clock.Tick),
		},
	})
}

func getCountryComp(ws *kernel.WorldState, reg *kernel.ComponentRegistry, id kernel.EntityID) (modern.CountryComponent, bool) {
	if ws == nil || id == 0 {
		return modern.CountryComponent{}, false
	}
	ent := ws.Entities.Get(id)
	if ent == nil {
		return modern.CountryComponent{}, false
	}
	cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, reg, modern.CompCountry)
	return cc, ok
}

func minAmt(a, b kernel.Amount) kernel.Amount {
	if a <= b {
		return a
	}
	return b
}

func maxFloat(a, b float64) float64 {
	if a >= b {
		return a
	}
	return b
}
