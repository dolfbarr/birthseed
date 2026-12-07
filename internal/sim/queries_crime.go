package sim

import (
	"fmt"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

// OffenseRowView projects one T1–T3 criminal operation for Crime & Legal UI surfaces.
type OffenseRowView struct {
	OffenseID        string
	Title            string
	Desc             string
	Tier             int
	Class            string
	ClassText        string
	BandwidthCost    int
	CooldownLeft     int
	IsToggleRacket   bool
	ToggleActive     bool
	MinPayText       string
	MaxPayText       string
	DefaultStakeUSD  kernel.Amount
	SuccessOddsPct   int
	DetectionOddsPct int
	Available        bool
	BlockedReason    string
}

// ConvictionRowView projects one historical criminal conviction and expungement readiness.
type ConvictionRowView struct {
	ID              string
	OffenseID       string
	Title           string
	Class           string
	ClassText       string
	CountryISO3     string
	SentenceMonths  int
	Expunged        bool
	WaitRemainingMo int
	FeeText         string
	ExpungeOddsPct  int
	CanExpunge      bool
}

// PrisonRoutineRowView projects one standing custodial routine option.
type PrisonRoutineRowView struct {
	ID     string
	Title  string
	Desc   string
	Active bool
}

// CrimeLegalView projects full criminal standing, operations catalog, prison loop, laundering, and record history.
type CrimeLegalView struct {
	LegalStatus        string
	LegalStatusText    string
	CountryISO3        string
	IllicitHeat        float64
	DirtyProceedsUSD   kernel.Amount
	DirtyProceedsText  string
	UnderworldRep      float64
	RacketActive       bool
	HasBizFront        bool
	OffshoreOK         bool
	LegalDefenseTier   int
	DefenseTier1Fee    string
	DefenseTier2Fee    string
	Incarcerated       bool
	ServedMonths       int
	RemainingMonths    int
	GoodBehavior       float64
	StudyMonths        int
	PrisonEduCompleted bool
	ActiveRoutine      string
	ParoleMonthsLeft   int
	PendingOffenseText string
	BailText           string
	DetainedPretrial   bool
	Offenses           []OffenseRowView
	Routines           []PrisonRoutineRowView
	Convictions        []ConvictionRowView
}

// QueryCrimeLegal builds the localized Crime, Justice & Prison overview for the active character.
func (e *Engine) QueryCrimeLegal(lang string) CrimeLegalView {
	v := CrimeLegalView{
		LegalStatus:     modern.LegalStatusClean,
		LegalStatusText: e.RenderTextRef(lang, kernel.NewTextRef("modern.legal.clean", nil)),
	}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return v
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return v
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return v
	}
	cc, _ := getCountryComp(ws, e.Components, pc.ResidenceCountryID)
	var city modern.CityComponent
	if ci := ws.Entities.Get(pc.ResidenceCityID); ci != nil {
		city, _, _ = kernel.GetComponent[modern.CityComponent](ci, e.Components, modern.CompCity)
	}
	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	gov := modern.EffectiveCountryGovernance(cc)
	status := pc.LegalStatus
	if status == "" {
		status = modern.LegalStatusClean
	}
	hasFront, _ := actorActiveBusinessFront(ws, e.Components, actor.ID)

	v.LegalStatus = status
	v.LegalStatusText = e.RenderTextRef(lang, kernel.NewTextRef("modern.legal."+status, nil))
	v.CountryISO3 = cc.ISO3
	v.IllicitHeat = pc.IllicitHeat
	v.DirtyProceedsUSD = pc.DirtyProceedsUSD
	v.DirtyProceedsText = modern.FormatUSDDisplay(pc.DirtyProceedsUSD)
	v.UnderworldRep = pc.UnderworldRep
	v.RacketActive = pc.RacketActive
	v.HasBizFront = hasFront
	v.OffshoreOK = pc.OffshoreBalanceUSD >= 5_000_000
	v.LegalDefenseTier = pc.LegalDefenseTier
	v.DefenseTier1Fee = e.FormatDisplayMoney(modern.USDToLocalRounded(modern.ScaledNominalAmount(modern.ScaledLegalDefenseCostUSD(1, pc.PendingCase), cc.CPIIndex, ws.RedenomFactor[cc.Currency]), fx), cc.Currency)
	v.DefenseTier2Fee = e.FormatDisplayMoney(modern.USDToLocalRounded(modern.ScaledNominalAmount(modern.ScaledLegalDefenseCostUSD(2, pc.PendingCase), cc.CPIIndex, ws.RedenomFactor[cc.Currency]), fx), cc.Currency)
	v.ParoleMonthsLeft = pc.ParoleMonthsRemaining

	if pc.PendingCase != nil {
		v.PendingOffenseText = e.RenderTextRef(lang, kernel.NewTextRef("modern.crime.offense."+pc.PendingCase.OffenseID, nil))
		v.BailText = modern.FormatUSDDisplay(pc.PendingCase.BailUSD)
		v.DetainedPretrial = pc.PendingCase.DetainedPretrial
	}
	if status == modern.LegalStatusIncarcerated {
		v.Incarcerated = true
		if ws.Clock.Tick < pc.IncarceratedUntilTick {
			v.RemainingMonths = int(pc.IncarceratedUntilTick - ws.Clock.Tick)
		}
		if pc.PrisonState != nil {
			v.ServedMonths = pc.PrisonState.ServedMonths
			v.GoodBehavior = pc.PrisonState.GoodBehavior
			v.StudyMonths = pc.PrisonState.StudyMonths
			v.PrisonEduCompleted = pc.PrisonState.PrisonEduCompleted
			v.ActiveRoutine = modern.NormalizePrisonRoutine(pc.PrisonState.Routine)
		}
	}

	// Standing Prison Routines.
	for _, rid := range modern.AllPrisonRoutines() {
		v.Routines = append(v.Routines, PrisonRoutineRowView{
			ID:     rid,
			Title:  e.RenderTextRef(lang, kernel.NewTextRef("modern.prison.routine."+rid, nil)),
			Desc:   e.RenderTextRef(lang, kernel.NewTextRef("modern.prison.routine."+rid+".desc", nil)),
			Active: rid == v.ActiveRoutine,
		})
	}

	// T1–T3 Offenses Catalog.
	cityWageUSD := modern.ConvertCurrencyFX(ws, city.MedianFormalWage, cc.Currency, kernel.ReserveCurrency)
	if cityWageUSD < 100_000 {
		cityWageUSD = 250_000
	}
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	edu := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	_, activeConv := modern.CountActiveConvictions(pc.CriminalRecord)
	curRung := 0
	if hasCar {
		curRung = car.Rung
	}

	for _, def := range modern.AllOffenseDefs() {
		stakeUSD := def.FixedMinStake
		if def.RequiresStake && stakeUSD <= 0 {
			stakeUSD = maxAmountLocal(100_000, cityWageUSD/2)
		}
		minPay := kernel.Amount(float64(cityWageUSD) * def.MinWageMult)
		maxPay := kernel.Amount(float64(cityWageUSD) * def.MaxWageMult)
		if def.ID == modern.OffenseInsiderTrading {
			minPay = kernel.Amount(float64(stakeUSD) * 1.25)
			maxPay = kernel.Amount(float64(stakeUSD) * 2.20)
		}
		succ := modern.ComputeOffenseSuccessOdds(modern.OffenseSuccessInput{
			Def: def, Innate: pc.Innate, Stress: actor.BaseStats["core:stat:stress"], Education: edu,
			UnderworldRep: pc.UnderworldRep, CareerRung: curRung, ComplianceRisk: pc.ComplianceRisk,
			HasBizFront: hasFront, GDPPerCapita: cc.GDPPerCapitaUSD,
		})
		det := modern.ComputeOffenseDetectionOdds(modern.OffenseDetectionInput{
			Def: def, Innate: pc.Innate, ClearanceMult: gov.EnforcementClearanceMult, IllicitHeat: pc.IllicitHeat,
			ActiveConvictions: activeConv, StakeUSD: maxAmountLocal(stakeUSD, maxPay), HasBizFront: hasFront,
			LegalDefenseTier: pc.LegalDefenseTier, OffshoreCustodyOK: v.OffshoreOK,
		})
		var cdLeft int
		if pc.OffenseCooldowns != nil && pc.OffenseCooldowns[def.ID] > ws.Clock.Tick {
			cdLeft = int(pc.OffenseCooldowns[def.ID] - ws.Clock.Tick)
		}
		rawPay, _ := MarshalPayload(CommitOffensePayload{OffenseID: def.ID, StakeUSD: stakeUSD})
		prev := e.Preview(lang, kernel.CommandEnvelope{Type: CmdCommitOffense, Payload: rawPay})
		v.Offenses = append(v.Offenses, OffenseRowView{
			OffenseID:        def.ID,
			Title:            e.RenderTextRef(lang, kernel.NewTextRef("modern.crime.offense."+def.ID, nil)),
			Desc:             e.RenderTextRef(lang, kernel.NewTextRef("modern.crime.offense."+def.ID+".desc", nil)),
			Tier:             def.Tier,
			Class:            def.Class,
			ClassText:        e.RenderTextRef(lang, kernel.NewTextRef("modern.crime.class."+def.Class, nil)),
			BandwidthCost:    def.BandwidthCost,
			CooldownLeft:     cdLeft,
			IsToggleRacket:   def.IsToggleRacket,
			ToggleActive:     def.IsToggleRacket && pc.RacketActive,
			MinPayText:       modern.FormatUSDDisplay(minPay),
			MaxPayText:       modern.FormatUSDDisplay(maxPay),
			DefaultStakeUSD:  stakeUSD,
			SuccessOddsPct:   int(succ.FinalOdds*100 + 0.5),
			DetectionOddsPct: int(det.FinalOdds*100 + 0.5),
			Available:        prev.Valid,
			BlockedReason:    prev.ErrorText,
		})
	}

	// Criminal Record & Expungement Eligibility.
	rep := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	employed := hasCar && car.EmployerID != 0
	hasEdu := actor.Tags["prison_ged"] || len(pc.EarnedDegrees) > 0
	for _, r := range pc.CriminalRecord {
		waitMo, feeUSD, _ := modern.ExpungementWaitAndFee(r.Class)
		var rem int
		if !r.Expunged {
			if r.CompletedTick == 0 {
				rem = waitMo
			} else if ws.Clock.Tick < r.CompletedTick+kernel.Tick(waitMo) {
				rem = int(r.CompletedTick + kernel.Tick(waitMo) - ws.Clock.Tick)
			}
		}
		feeLocal := modern.USDToLocalRounded(modern.ScaledNominalAmount(feeUSD, cc.CPIIndex, ws.RedenomFactor[cc.Currency]), fx)
		expOdds := modern.ComputeExpungementOdds(r, pc.LegalDefenseTier, rep, employed, hasEdu, activeConv)
		v.Convictions = append(v.Convictions, ConvictionRowView{
			ID:              r.ID,
			OffenseID:       r.OffenseID,
			Title:           e.RenderTextRef(lang, kernel.NewTextRef("modern.crime.offense."+r.OffenseID, nil)),
			Class:           r.Class,
			ClassText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.crime.class."+r.Class, nil)),
			CountryISO3:     r.CountryISO3,
			SentenceMonths:  r.SentenceMonths,
			Expunged:        r.Expunged,
			WaitRemainingMo: rem,
			FeeText:         e.FormatDisplayMoney(feeLocal, cc.Currency),
			ExpungeOddsPct:  int(expOdds.FinalOdds*100 + 0.5),
			CanExpunge:      !r.Expunged && rem == 0 && status == modern.LegalStatusClean && ws.Clock.Tick >= pc.ExpungementCooldownTick,
		})
	}

	_ = fmt.Sprintf // keep fmt available if extended
	return v
}
