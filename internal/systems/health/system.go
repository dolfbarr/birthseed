package health

import (
	"fmt"
	"math"
	"strconv"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const (
	statHealth     kernel.StatID = "core:stat:health"
	statStress     kernel.StatID = "core:stat:stress"
	statEfficiency kernel.StatID = "modern:stat:efficiency"

	therapyMonthlyUSD    kernel.Amount = 14_000 // $140/mo baseline
	chronicMedMonthlyUSD kernel.Amount = 4_500  // $45/mo baseline maintenance meds
)

// System simulates empirical acute CMNN morbidity, injuries, chronic NCDs,
// preventive screening dampers, therapy, pets, sabbaticals/medical leaves, aging wear,
// and raw Age 0+ Gompertz-Makeham mortality for both active protagonists and NPCs.
type System struct {
	contentFilter       string
	leaveOutFrightening bool
}

// SetContentFilter configures non-serialized classroom mode (disables severe MH crisis mortality tail and illicit habits).
func (s *System) SetContentFilter(mode string) {
	if s != nil {
		if mode == "classroom" {
			s.contentFilter = "classroom"
		} else {
			s.contentFilter = "standard"
		}
	}
}

// SetLeaveOutFrightening configures non-serialized suppression of frightening scenes (MH crisis mortality & overdose lethality).
func (s *System) SetLeaveOutFrightening(v bool) {
	if s != nil {
		s.leaveOutFrightening = v
	}
}

// New returns a stateless Health System ready for kernel registration.
func New() *System { return &System{} }

func (*System) Name() string        { return "health" }
func (*System) Phase() kernel.Phase { return kernel.PhasePlayer }

// Tick executes one atomic 1-month health lifecycle step across all alive KindPerson entities.
func (s *System) Tick(ctx *kernel.TickContext) error {
	if ctx == nil || ctx.State == nil || ctx.State.Entities == nil {
		return nil
	}
	tickCitySEIREpidemics(ctx)
	ws := ctx.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		if err := s.tickPerson(ctx, ent); err != nil {
			return err
		}
	}
	return nil
}

var defaultHealthCountry = modern.CountryComponent{ISO3: "USA", LifeExpectancy: 78.0}

func (s *System) tickPerson(ctx *kernel.TickContext, ent *kernel.Entity) error {
	ws := ctx.State
	pid := ent.ID
	isActive := pid == ws.ActiveActorID

	pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
	if err != nil || !hasPC {
		return err
	}
	hc, _, errHC := kernel.GetComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth)
	if errHC != nil {
		return errHC
	}
	pcChanged := false
	hcChanged := false

	cityPtr, ccPtr, hasGeo := personGeo(ctx, pc.ResidenceCityID, pc.ResidenceCountryID)
	if !hasGeo {
		ccPtr = &defaultHealthCountry
	}
	lifeExp := ccPtr.LifeExpectancy
	if lifeExp <= 40 {
		lifeExp = 78.0
	}
	if hasGeo && cityPtr != nil {
		lifeExp = kernel.Clamp(lifeExp+modern.SubnationalStructuralLEDelta(*cityPtr, pc, ccPtr.ISO3), 45.0, 92.0)
	}
	ccEff := *ccPtr
	ccEff.LifeExpectancy = lifeExp
	prof := modern.HealthProfileFor(ccEff)

	car, hasCareer, _ := kernel.BorrowComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
	var carPtr *modern.CareerComponent
	employed := hasCareer && car.EmployerID != 0
	if employed {
		carPtr = car
	}
	var aggCityPtr *modern.CityComponent
	var aggCCPtr *modern.CountryComponent
	if hasGeo {
		aggCityPtr = cityPtr
		aggCCPtr = ccPtr
	}
	var agg modern.ItemAggregateEffects
	if ws.Graph.HasOutgoingKind(pid, kernel.RelOwns) {
		agg = modern.AggregateActorItemEffects(ws, ctx.Components, ctx.Catalog, pid, aggCityPtr, aggCCPtr, &pc, carPtr)
	}
	oopFrac := modern.EffectiveMedicalOOPFraction(prof, agg, employed, false)

	// 1. Sabbatical & medical leave expiry and statutory replacement refresh.
	if hc.SabbaticalUntilTick > 0 && ws.Clock.Tick >= hc.SabbaticalUntilTick {
		abroad := hc.SabbaticalAbroad
		hc.SabbaticalUntilTick = 0
		hc.SabbaticalStartedTick = 0
		hc.SabbaticalAbroad = false
		hc.LastSabbaticalEndTick = ws.Clock.Tick
		hcChanged = true
		immDelta := -8.0
		afterglow := -5.0
		if abroad {
			immDelta = -10.0
			afterglow = -6.0
		}
		emitReliefShock(ctx, pid, "sabbatical_done", modern.ReliefEventShock{
			ID:             "sabbatical_done",
			ImmediateDelta: immDelta,
			AfterglowPeak:  afterglow,
			HalfLifeMonths: 3.0,
			MaxMonths:      6,
			Source:         kernel.NewTextRef("modern.chron.sabbatical_ended", nil),
		})
		if isActive {
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.sabbatical_ended", nil), nil)
		}
	}
	if hc.MedicalLeaveUntilTick > 0 {
		if ws.Clock.Tick >= hc.MedicalLeaveUntilTick {
			hc.MedicalLeaveUntilTick = 0
			hc.MedicalLeaveStartedTick = 0
			hc.MedicalLeavePayRatio = 0
			hcChanged = true
			if isActive {
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.medical_leave_ended", nil), nil)
			}
		} else {
			monthIdx := int(ws.Clock.Tick-hc.MedicalLeaveStartedTick) + 1
			nextRatio := modern.PaidSickRatio(prof.PaidSickTier, monthIdx, employed, agg.MedicalCostDiscount > 0)
			if math.Abs(nextRatio-hc.MedicalLeavePayRatio) > 1e-6 {
				hc.MedicalLeavePayRatio = nextRatio
				hcChanged = true
			}
		}
	}

	// 2. Recurring Therapy & Psychiatric Medication SFC debits, social isolation, and clinical mental-health remission.
	if hasGeo && ccPtr.HealthcareRegime == modern.HealthRegimeMEP && (pc.COBRACoverageKind == modern.HealthCoverageCOBRA || pc.COBRACoverageKind == modern.HealthCoverageACAMarketplace) && ccPtr.HouseholdPoolID != 0 {
		scaledW := modern.ScaledNominalAmount(cityPtr.MedianFormalWage, ccPtr.CPIIndex, ws.RedenomFactor[ccPtr.Currency])
		var prem kernel.Amount
		if pc.COBRACoverageKind == modern.HealthCoverageCOBRA {
			prem = modern.COBRAMonthlyPremiumLocal(scaledW)
			if pc.COBRAMonthsLeft > 0 {
				pc.COBRAMonthsLeft--
				pcChanged = true
			}
		} else {
			var incLocal kernel.Amount
			if carH, okCarH, _ := kernel.BorrowComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okCarH && carH.EmployerID != 0 {
				incLocal = carH.MonthlySalary
			}
			prem = modern.ACAMarketplaceMonthlyLocal(scaledW, incLocal)
		}
		if prem > 0 {
			if ws.Ledger.Balance(pid, ccPtr.Currency) >= prem {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, pid, ccPtr.HouseholdPoolID, ccPtr.Currency, prem, "health:coverage_premium", false)
			} else {
				pc.COBRACoverageKind = modern.HealthCoverageUninsured
				pc.COBRAMonthsLeft = 0
				pcChanged = true
				if isActive {
					ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.cobra_lapsed", nil), nil)
				}
			}
		}
		if pc.COBRACoverageKind == modern.HealthCoverageCOBRA && pc.COBRAMonthsLeft <= 0 {
			pc.COBRACoverageKind = modern.HealthCoverageUninsured
			pcChanged = true
		}
	}
	if s.tickPsychMedAndMentalHealth(ctx, ent, &pc, &hc, cityPtr, ccPtr, oopFrac, hasGeo, isActive) {
		hcChanged = true
	}
	if hc.TherapyActive {
		costLocal := kernel.Amount(0)
		if hasGeo && ccPtr.Currency != "" && ccPtr.HouseholdPoolID != 0 {
			costLocal = modern.ComputeHealthServiceCostLocal(ws, ctx.Components, cityPtr, ccPtr, therapyMonthlyUSD, oopFrac)
		}
		paid := true
		if costLocal > 0 {
			if ws.Ledger.Balance(pid, ccPtr.Currency) >= costLocal &&
				ws.Ledger.Transfer(ws.Clock.Tick, pid, ccPtr.HouseholdPoolID, ccPtr.Currency, costLocal, "health:therapy", false) == nil {
				paid = true
			} else {
				paid = false
			}
		}
		if paid {
			hc.TherapyStreakMonths++
			pc.TherapyBufferUntilTick = ws.Clock.Tick + 2
			pcChanged = true
			hcChanged = true
			if mh, okMH := modern.HasChronic(&hc, modern.MHKindLegacy); okMH && hc.TherapyStreakMonths >= 6 {
				rng := kernel.SplitRNG(ws.Seed, "health_therapy_remit", pid, ws.Clock.Tick)
				// AUD-13: Smooth Weibull mental-health remission hazard replacing hardcoded 0.25/mo magic float.
				remitProb := modern.SmoothWeibullMHRemissionHazard(hc.TherapyActive, hc.PsychMedActive, ent.BaseStats[statStress], hc.AllostaticLoad, hc.TherapyStreakMonths)
				if rng.Float64() < remitProb {
					if mh.Stage == "uncontrolled" {
						mh.Stage = "managed"
						mh.DiagnosedAtTick = ws.Clock.Tick
						hc.Chronics = modern.UpsertChronic(hc.Chronics, mh)
					} else {
						filtered := make([]modern.ChronicCondition, 0, len(hc.Chronics))
						for _, c := range hc.Chronics {
							if c.Kind != modern.MHKindLegacy {
								filtered = append(filtered, c)
							}
						}
						hc.Chronics = filtered
					}
					if isActive {
						ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.therapy_remission", nil), nil)
					}
				}
			}
		} else {
			hc.TherapyActive = false
			hc.TherapyStreakMonths = 0
			hcChanged = true
			if isActive {
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.therapy_paused_funds", nil), nil)
			}
		}
	}
	if s.tickGranularMentalHealthRemissionAndOnset(ctx, ent, &pc, &hc, isActive) {
		hcChanged = true
	}
	if mhPC, mhHC, mhFatal := s.tickSafeMHCrisisGuardrail(ctx, ent, &pc, &hc, isActive); mhPC || mhHC || mhFatal {
		if mhPC {
			pcChanged = true
		}
		if mhHC {
			hcChanged = true
		}
		if mhFatal {
			ent.Alive = false
			pc.DeathTick = ws.Clock.Tick
			pidStr := strconv.FormatUint(uint64(pid), 10)
			ws.Modifiers.RemoveByID("acute_eff:" + pidStr)
			ws.Modifiers.RemoveByID("injury_eff:" + pidStr)
			ws.Modifiers.RemoveByID("habit_eff:" + pidStr)
			if isActive {
				cause := kernel.NewTextRef("modern.death_cause."+pc.DeathCauseKey, nil)
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.death", map[string]kernel.ParamValue{
					"Age": kernel.IntParam(int64(pc.AgeYears)),
				}), &cause)
			}
			ctx.Bus.Emit(kernel.Event{
				Type:     modern.EventPersonDied,
				Tick:     ws.Clock.Tick,
				Seq:      ws.NextEventSeq(),
				SourceID: pid,
				Payload: modern.PersonDiedPayload{
					PersonID:      pid,
					AgeYears:      pc.AgeYears,
					DeathCauseKey: pc.DeathCauseKey,
				},
			})
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompHealth, hc)
			return nil
		}
	}

	// 3. Companion pets: monthly aging, SFC upkeep, shortfalls, vet emergencies, end-of-life mourning.
	if len(hc.Pets) > 0 {
		hc.Pets = tickPets(ctx, ent, &pc, hc.Pets, cityPtr, ccPtr, hasGeo, isActive)
		for _, pet := range hc.Pets {
			if pet.Species == modern.PetSpeciesHorse && pet.ShortfallMonths == 0 && pet.Health >= 40 {
				if curHP, okHP := ent.BaseStats[statHealth]; okHP && curHP < 92.0 {
					ent.BaseStats[statHealth] = math.Min(92.0, curHP+0.25)
				}
				break
			}
		}
		hcChanged = true
		pcChanged = true
	}

	// 3b. Habits, addictions, withdrawal/H2 relapse UX & youth truancy/bad-company drift.
	pChgHab, hChgHab, odDied := tickHabitsAndYouth(ctx, ent, &pc, &hc, cityPtr, ccPtr, hasGeo, isActive, s.contentFilter == "classroom", s.leaveOutFrightening)
	if pChgHab {
		pcChanged = true
	}
	if hChgHab {
		hcChanged = true
	}
	if tickGamblingMonthly(ctx, ent, &hc, cityPtr, ccPtr, hasGeo, isActive) {
		hcChanged = true
	}
	if odDied {
		ent.Alive = false
		pc.DeathTick = ws.Clock.Tick
		pcChanged = true
		pidStr := strconv.FormatUint(uint64(pid), 10)
		ws.Modifiers.RemoveByID("acute_eff:" + pidStr)
		ws.Modifiers.RemoveByID("injury_eff:" + pidStr)
		ws.Modifiers.RemoveByID("habit_eff:" + pidStr)
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventPersonDied,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: pid,
			Payload: modern.PersonDiedPayload{
				PersonID:      pid,
				AgeYears:      pc.AgeYears,
				DeathCauseKey: pc.DeathCauseKey,
			},
		})
		if pcChanged {
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
		}
		if hcChanged {
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompHealth, hc)
		}
		return nil
	}

	// 4. Active Acute & Injury progression and efficiency debuffs.
	if tickActiveConditions(ctx, ent, &pc, &hc, isActive) {
		hcChanged = true
	}

	// 4b. v2.16.0 Country-calibrated biological milestones (menarche, voice breaking, individualized/surgical menopause & HRT).
	if s.tickBiologicalMilestonesV2160(ctx, ent, &pc, &hc, cityPtr, ccPtr, oopFrac, hasGeo, isActive) {
		pcChanged = true
	}

	// 4c. v2.19.0 Clinical medicine (I1), Disability/Neurodivergence/Hikikomori (I2), and Allostatic Load (I5).
	pChgV219, hChgV219 := s.tickClinicalAndDisabilityV2190(ctx, ent, &pc, &hc, cityPtr, ccPtr, agg, oopFrac, hasGeo, isActive, employed)
	if pChgV219 {
		pcChanged = true
	}
	if hChgV219 {
		hcChanged = true
	}

	// 5. Chronic maintenance medication transfers & uncontrolled wear.
	if tickChronicMaintenance(ctx, ent, &hc, cityPtr, ccPtr, oopFrac, hasGeo, isActive) {
		hcChanged = true
	}

	// 6 & 7 & 8. Morbidity rolls, post-45 aging wear, and Gompertz-Makeham mortality (H1, Age 0+).
	ownedPrimary := hasPrimaryHome(ws, ctx.Components, pid)
	sectorID := ""
	trackID := ""
	if employed {
		sectorID = car.SectorID
		trackID = car.TrackID
	}
	var sportsInjDelta, sportsNCDDelta float64
	if hob, hasHob, _ := kernel.BorrowComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies); hasHob {
		sportsInjDelta, sportsNCDDelta = modern.HobbySportsHealthModifiers(hob)
	}
	if employed && modern.IsProAthleteCareer(car.CareerDefID) && sportsInjDelta < 0.65 {
		sportsInjDelta = 0.65
	}
	acuteHazardMult := 1.0
	if agg.HasHomeCooking {
		acuteHazardMult *= 0.90
	}
	if agg.HasClimateControlled && ((ws.Clock.Tick%12 >= 5 && ws.Clock.Tick%12 <= 7) || (hasGeo && ccPtr.GDPPerCapitaUSD < 15_000)) {
		acuteHazardMult *= 0.88
	}
	acuteHazardMult *= modern.CrisisHazardMultiplier(pc.CrisisAdaptation)
	chronicHazardMult := 1.0
	if agg.HasActiveCommute || agg.HasFitnessGear {
		chronicHazardMult = 0.92
	}
	if hasGeo && cityPtr != nil {
		hasFilter := false
		for _, edge := range ws.Graph.Outgoing(pid, kernel.RelOwns) {
			if it := ws.Entities.Get(edge.To); it != nil && it.Alive && it.Kind == kernel.KindItem {
				if ic, okIC, _ := kernel.BorrowComponent[modern.ItemComponent](it, ctx.Components, modern.CompItem); okIC && ic.DefID == "water_air_filtration" && ic.IsActivePaid() {
					hasFilter = true
					break
				}
			}
		}
		acuteHazardMult *= modern.WASHWaterborneCMNNMult(*cityPtr, hasFilter, pc.LifestyleTier)
		acuteHazardMult *= modern.SEIRMorbidityMult(cityPtr.EpidemicSEIR)
		chronicHazardMult *= modern.RespiratoryNCDRiskMult(*cityPtr, hasFilter, pc.LifestyleTier)
	}
	chronicHazardMult *= modern.EarlyMenopauseNCDMultiplier(pc)
	chronicHazardMult *= modern.SleepDietNCDRiskMult(hc.RoutineHabits)
	outcome := stepMorbidityAndMortality(morbidityStepInput{
		Seed:                ws.Seed,
		Tick:                ws.Clock.Tick,
		IsActiveActor:       isActive,
		Entity:              ent,
		Person:              &pc,
		Health:              &hc,
		Country:             ccPtr,
		Profile:             prof,
		Employed:            employed,
		SectorID:            sectorID,
		TrackID:             trackID,
		InjuryLogOdds:       agg.InjuryRiskLogOdds,
		HasHomeMedical:      agg.HasHomeMedical,
		SportsInjuryOdds:    sportsInjDelta,
		SportsNCDOdds:       sportsNCDDelta,
		AcuteHazardMult:     acuteHazardMult,
		ChronicHazardMult:   chronicHazardMult,
		MedDiscount:         agg.MedicalCostDiscount,
		CrimeHazardDiscount: agg.CrimeHazardDiscount,
		OwnedPrimary:        ownedPrimary,
		RollMorbidity:       true,
	})
	if outcome.HealthChanged {
		hcChanged = true
	}
	if outcome.ChronicDiagnosedNotice {
		pcChanged = true
	}
	if outcome.AcuteOnset && isActive {
		ref := kernel.RefParam(kernel.NewTextRef("modern.health.acute."+hc.Acute.Kind, nil))
		sev := kernel.RefParam(kernel.NewTextRef("modern.health.severity."+hc.Acute.Severity, nil))
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.acute_onset", map[string]kernel.ParamValue{
			"Kind":     ref,
			"Severity": sev,
			"Months":   kernel.IntParam(int64(hc.Acute.MonthsLeft)),
		}), nil)
		if hc.Acute.Severity == "severe" && !hasPendingInterrupt(ws, modern.StoryletHealthAcuteSevere) {
			enqueueSevereAcuteInterrupt(ws)
		}
	}
	if outcome.InjuryOnset && isActive {
		ref := kernel.RefParam(kernel.NewTextRef("modern.health.injury."+hc.Injury.Kind, nil))
		sev := kernel.RefParam(kernel.NewTextRef("modern.health.severity."+hc.Injury.Severity, nil))
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.injury_onset", map[string]kernel.ParamValue{
			"Kind":     ref,
			"Severity": sev,
			"Months":   kernel.IntParam(int64(hc.Injury.MonthsLeft)),
		}), nil)
		if hc.Injury.Severity == "severe" && !hasPendingInterrupt(ws, modern.StoryletHealthInjurySevere) {
			enqueueSevereInjuryInterrupt(ws)
		}
	}
	if outcome.ChronicOnsetKind != "" && isActive {
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.chronic_onset", map[string]kernel.ParamValue{
			"Kind": kernel.RefParam(kernel.NewTextRef("modern.health.chronic."+outcome.ChronicOnsetKind, nil)),
		}), nil)
	}

	if outcome.Died {
		ent.Alive = false
		pc.DeathTick = ws.Clock.Tick
		pidStr := strconv.FormatUint(uint64(pid), 10)
		ws.Modifiers.RemoveByID("acute_eff:" + pidStr)
		ws.Modifiers.RemoveByID("injury_eff:" + pidStr)
		ws.Modifiers.RemoveByID("habit_eff:" + pidStr)
		pcChanged = true
		if isActive {
			cause := kernel.NewTextRef("modern.death_cause."+pc.DeathCauseKey, nil)
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.death", map[string]kernel.ParamValue{
				"Age": kernel.IntParam(int64(pc.AgeYears)),
			}), &cause)
		}
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventPersonDied,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: pid,
			Payload: modern.PersonDiedPayload{
				PersonID:      pid,
				AgeYears:      pc.AgeYears,
				DeathCauseKey: pc.DeathCauseKey,
			},
		})
	}

	// 9. Keep active Life Journal Health snapshot synchronized with post-health tick HP.
	if isActive && len(pc.JournalHistory) > 0 && pc.JournalHistory[len(pc.JournalHistory)-1].Tick == ws.Clock.Tick {
		pc.JournalHistory[len(pc.JournalHistory)-1].Health = ent.BaseStats[statHealth]
		pcChanged = true
	}

	if pcChanged {
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
			return fmt.Errorf("health save person component: %w", err)
		}
	}
	if hcChanged {
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompHealth, hc); err != nil {
			return fmt.Errorf("health save health component: %w", err)
		}
	}
	return nil
}

type morbidityStepInput struct {
	Seed                uint64
	Tick                kernel.Tick
	IsActiveActor       bool
	Entity              *kernel.Entity
	Person              *modern.PersonComponent
	Health              *modern.HealthComponent
	Country             *modern.CountryComponent
	Profile             modern.CountryHealthProfile
	Employed            bool
	SectorID            string
	TrackID             string
	InjuryLogOdds       float64
	HasHomeMedical      bool
	SportsInjuryOdds    float64
	SportsNCDOdds       float64
	AcuteHazardMult     float64
	ChronicHazardMult   float64
	MedDiscount         float64
	CrimeHazardDiscount float64
	OwnedPrimary        bool
	RollMorbidity       bool
	RNG                 *kernel.RNG
	Lambda              float64
	Alpha               float64
}

type morbidityStepOutcome struct {
	HealthChanged          bool
	AcuteOnset             bool
	InjuryOnset            bool
	ChronicOnsetKind       string
	ChronicDiagnosedNotice bool
	Died                   bool
}

func stepMorbidityAndMortality(in morbidityStepInput) morbidityStepOutcome {
	var out morbidityStepOutcome
	ent := in.Entity
	pc := in.Person
	hc := in.Health
	if ent == nil || !ent.Alive || pc == nil || hc == nil {
		return out
	}
	if ent.BaseStats == nil {
		ent.BaseStats = make(map[kernel.StatID]float64)
	}
	stress := ent.BaseStats[statStress]
	hp := ent.BaseStats[statHealth]
	rng := in.RNG
	if rng == nil {
		rng = kernel.SplitRNG(in.Seed, "health_step", ent.ID, in.Tick)
	}
	var fBuf [8]modern.LogOddsFactor

	if in.RollMorbidity && pc.AgeYears >= 1 && pc.LegalStatus != modern.LegalStatusIncarcerated {
		screeningDelta := 0.0
		if hc.MorbidityDamperUntilTick > in.Tick {
			screeningDelta = -0.45
		}

		// Channel A: Acute CMNN infection / cardiac burnout flare (single CMNNHazardMult factor, zero double-count).
		if hc.Acute == nil {
			iso3 := ""
			if in.Country != nil {
				iso3 = in.Country.ISO3
			}
			cmnnMult := in.Profile.CMNNHazardMult
			if cmnnMult <= 0 {
				cmnnMult = in.Profile.IllnessRiskMult
			}
			if cmnnMult <= 0 {
				cmnnMult = 1.0
			}
			baseCMNN := 0.06 * cmnnMult
			if iso3 == "NGA" || in.Profile.Region == "sub_saharan_africa" {
				baseCMNN = kernel.Clamp(0.11*cmnnMult, 0.03, 0.35)
			}
			factors := fBuf[:0]
			factors = append(factors,
				modern.LogOddsFactor{LabelKey: "modern.factor.screening", LogOddsDelta: screeningDelta},
			)
			if stress >= 75 || pc.ChronicBurnout {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.stress", LogOddsDelta: 0.45})
			}
			if hp < 50 {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.health_low", LogOddsDelta: 0.55})
			}
			if !in.OwnedPrimary && pc.AgeYears >= 18 && pc.UpkeepShortfallStreak > 0 {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.housing", LogOddsDelta: 0.35})
			}
			if modern.HasActiveHabitStage(hc, modern.HabitSmoking, modern.HabitStageDependent) {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.habit.kind.smoking", LogOddsDelta: 0.30})
			}
			if in.HasHomeMedical {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.home_medical_monitor", LogOddsDelta: -0.20})
			}
			pAcute := modern.ComputeLogOddsProb(baseCMNN, factors, 0.005, 0.65)
			if in.AcuteHazardMult > 0 && in.AcuteHazardMult != 1.0 {
				pAcute = kernel.Clamp(pAcute*in.AcuteHazardMult, 0.004, 0.65)
			}
			qAcute := modern.AnnualToTickHazard(pAcute, 12)
			if rng.Float64() < qAcute {
				kind, vector, sev, months := pickAcuteEpisode(rng, pc.AgeYears, in.Profile.Region, pc.ChronicBurnout, stress)
				treated := "none"
				if sev != "severe" && (in.Profile.Regime == modern.HealthRegimeUTF || in.Profile.Regime == modern.HealthRegimeUSI || in.MedDiscount > 0) {
					treated = "public"
				}
				hc.Acute = &modern.AcuteEpisode{
					Kind:          kind,
					Vector:        vector,
					Severity:      sev,
					MonthsLeft:    months,
					TreatedTier:   treated,
					StartedAtTick: in.Tick,
				}
				out.HealthChanged = true
				out.AcuteOnset = true
			}
		}

		// Channel B: Musculoskeletal Injury.
		if hc.Injury == nil && pc.AgeYears >= 5 {
			baseInj := 0.035
			factors := fBuf[:0]
			factors = append(factors,
				modern.LogOddsFactor{LabelKey: "modern.factor.transport", LogOddsDelta: in.InjuryLogOdds},
				modern.LogOddsFactor{LabelKey: "modern.factor.screening", LogOddsDelta: screeningDelta * 0.35},
			)
			if in.Employed && (in.TrackID == "trades" || in.TrackID == "public_safety" || in.TrackID == "transport") {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.physical_job", LogOddsDelta: 0.45})
			}
			if pc.BandwidthUsed > pc.BandwidthCap {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.overwork", LogOddsDelta: 0.30})
			}
			if modern.HasActiveHabitStage(hc, modern.HabitAlcohol, modern.HabitStageDependent) {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.habit.kind.alcohol", LogOddsDelta: 0.70})
			}
			if modern.HasActiveHabitStage(hc, modern.HabitSubstance, modern.HabitStageDependent) {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.habit.kind.substance", LogOddsDelta: 0.95})
			}
			if modern.HasTrait(pc.EarnedTraits, modern.EarnedReckless) {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.earned.reckless", LogOddsDelta: 0.20})
			}
			if in.SportsInjuryOdds > 0 {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.sports_injury", LogOddsDelta: in.SportsInjuryOdds})
			}
			pInj := modern.ComputeLogOddsProb(baseInj, factors, 0.003, 0.40)
			qInj := modern.AnnualToTickHazard(pInj, 12)
			if in.CrimeHazardDiscount > 0 {
				qInj *= kernel.Clamp(1.0-in.CrimeHazardDiscount, 0.25, 1.0)
			}
			if rng.Float64() < qInj {
				kind, sev, months, bwPen, effPen := pickInjuryEpisode(rng)
				hc.Injury = &modern.InjuryCondition{
					Kind:          kind,
					Severity:      sev,
					MonthsLeft:    months,
					BandwidthPen:  bwPen,
					EfficiencyPen: effPen,
					PausesSports:  sev == "severe" || sev == "moderate",
					StartedAtTick: in.Tick,
				}
				out.HealthChanged = true
				out.InjuryOnset = true
			}
		}

		// Channel C: Chronic NCD / mental_health onset (adults).
		if pc.AgeYears >= 22 {
			effAge := modern.EffectiveBioAge(pc.AgeYears, *pc, hc)
			baseChronic := 0.004
			if effAge >= 45 {
				baseChronic += 0.0012 * (effAge - 45)
			}
			ncdMult := in.Profile.NCDHazardMult
			if ncdMult <= 0 {
				ncdMult = in.Profile.IllnessRiskMult
			}
			if ncdMult <= 0 {
				ncdMult = 1.0
			}
			factors := fBuf[:0]
			factors = append(factors,
				modern.LogOddsFactor{LabelKey: "modern.factor.country_risk", LogOddsDelta: 0.45 * math.Log(kernel.Clamp(ncdMult, 0.5, 2.2))},
				modern.LogOddsFactor{LabelKey: "modern.factor.screening", LogOddsDelta: screeningDelta},
			)
			if stress >= 65 || pc.ChronicBurnout {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.stress", LogOddsDelta: 0.40})
			}
			if len(hc.Chronics) > 0 {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.chronic_comorbid", LogOddsDelta: 0.30})
			}
			if modern.HasActiveHabitStage(hc, modern.HabitSmoking, modern.HabitStageDependent) {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.habit.kind.smoking", LogOddsDelta: 0.35})
			}
			if modern.HasActiveHabitStage(hc, modern.HabitAlcohol, modern.HabitStageDependent) ||
				modern.HasActiveHabitStage(hc, modern.HabitSubstance, modern.HabitStageDependent) {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.habit.kind.alcohol", LogOddsDelta: 0.45})
			}
			if in.SportsNCDOdds < 0 {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.sports_protective", LogOddsDelta: in.SportsNCDOdds})
			}
			if in.HasHomeMedical {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.home_medical_monitor", LogOddsDelta: -0.20})
			}
			pChron := modern.ComputeLogOddsProb(baseChronic, factors, 0.001, 0.25)
			if in.ChronicHazardMult > 0 && in.ChronicHazardMult != 1.0 {
				pChron = kernel.Clamp(pChron*in.ChronicHazardMult, 0.0008, 0.25)
			}
			qChron := modern.AnnualToTickHazard(pChron, 12)
			if rng.Float64() < qChron {
				kind := pickChronicKind(rng, effAge, stress, pc.ChronicBurnout)
				if _, exists := modern.HasChronic(hc, kind); !exists {
					stage := "undiagnosed"
					if !in.IsActiveActor && (in.Profile.Regime == modern.HealthRegimeUTF ||
						in.Profile.Regime == modern.HealthRegimeUSI ||
						in.Profile.Regime == modern.HealthRegimeMEP) {
						stage = "managed"
					}
					hc.Chronics = modern.UpsertChronic(hc.Chronics, modern.ChronicCondition{
						Kind:      kind,
						Stage:     stage,
						Severity:  0.45,
						OnsetTick: in.Tick,
					})
					hc.ChronicBioAgeYears = modern.RecomputeChronicBioAge(hc.Chronics)
					out.HealthChanged = true
					out.ChronicOnsetKind = kind
				}
			}
		}
	}

	// v1.3.0 Annual birthday geriatric autonomy progression (Age 65+).
	if pc.AgeYears >= 65 && in.Tick > 0 && int(in.Tick-pc.BirthTick)%12 == 0 {
		if hc.ElderAutonomy == nil {
			hc.ElderAutonomy = &modern.ElderAutonomyState{}
		}
		hasUncontrolled := false
		for _, ch := range hc.Chronics {
			if ch.Stage != "managed" && ch.Stage != "remission" {
				hasUncontrolled = true
				break
			}
		}
		changed, _ := modern.RollElderAutonomyAnnual(
			hc.ElderAutonomy,
			pc.AgeYears,
			hp,
			hasUncontrolled,
			in.SportsNCDOdds < 0,
			pc.BioAgeOffsetYears > 0,
			in.Seed,
			ent.ID,
			in.Tick,
		)
		if changed {
			out.HealthChanged = true
		}
	}

	// Aging health wear post-45 biological age (modulated by elder care quality for Age 65+).
	effBio := modern.EffectiveBioAge(pc.AgeYears, *pc, hc)
	wear := modern.MonthlyAgingHealthWear(effBio, pc.Innate, pc.CongenitalTraits)
	if pc.AgeYears >= 65 && hc.ElderAutonomy != nil {
		wear *= modern.ElderCareHealthWearMult(hc.ElderAutonomy.ActiveCareQuality, modern.CareNeedTier(hc.ElderAutonomy))
	}
	if wear > 0 {
		hp = kernel.Clamp(hp-wear, 0, 100)
		ent.BaseStats[statHealth] = hp
	}

	// Raw Gompertz-Makeham mortality hazard (Age 0+, zero <50 shield).
	le := 78.0
	if in.Country != nil && in.Country.LifeExpectancy > 40 {
		le = in.Country.LifeExpectancy
	}
	lambda, alpha := in.Lambda, in.Alpha
	if lambda <= 0 || alpha <= 0 {
		lambda, alpha = modern.SolveGompertzParams(le, in.Profile.IllnessRiskMult)
	}
	qMort := modern.ComputeMonthlyMortalityHazardPrecomputed(lambda, alpha, hp, *pc, hc, modern.HabitMortalityExtRiskMult(hc), 12.0)
	if in.Country != nil && pc.BiologicalSex != "" {
		qMort = kernel.Clamp(qMort*modern.SexSplitMortalityMultiplier(in.Country.ISO3, pc.BiologicalSex, pc.AgeYears), 0, 1)
	}
	if pc.AgeYears >= 65 && hc.ElderAutonomy != nil {
		qMort = kernel.Clamp(qMort*modern.ElderCareMortalityMult(hc.ElderAutonomy.ActiveCareQuality, modern.CareNeedTier(hc.ElderAutonomy)), 0, 1)
	}
	// v5.0.0: Age 70+ / ableism medical rationing subtle impact when acute condition is untreated.
	if in.Country != nil && hc.Acute != nil && hc.Acute.TreatedTier == "none" && (pc.AgeYears >= 70 || pc.Disability != nil) {
		bOut := modern.EvaluateStructuralBias(modern.BiasContextInput{
			ISO3:                    in.Country.ISO3,
			RuleOfLaw:               in.Country.RuleOfLaw,
			AgeYears:                pc.AgeYears,
			BiologicalSex:           pc.BiologicalSex,
			GenderIdentity:          pc.GenderIdentity,
			IsEthnicMajority:        !modern.IsMarginalizedStratum(pc.SocialStratum),
			SocialStratum:           pc.SocialStratum,
			ReligionMatchesMajority: true,
		})
		if bOut.MedicalRationingLogOdds > 0 {
			qMort = kernel.Clamp(qMort*(1.0+bOut.MedicalRationingLogOdds*0.18), 0, 1)
		}
	}
	if hp < 0.5 || rng.Float64() < qMort {
		if pc.DeathCauseKey == "" {
			pc.DeathCauseKey = modern.PickDeathCauseKey(pc.AgeYears, le, stress, pc.ChronicBurnout, hc)
		}
		out.Died = true
	}
	return out
}

// SimulateWHOCohortLifespanYears simulates one deterministic Age 0 -> death lifecycle using
// the live morbidity, post-45 aging wear, and Gompertz-Makeham mortality pipeline.
func SimulateWHOCohortLifespanYears(cc modern.CountryComponent, lambda, alpha float64, seed uint64, entityID kernel.EntityID) float64 {
	prof := modern.HealthProfileFor(cc)
	if lambda <= 0 || alpha <= 0 {
		lambda, alpha = modern.SolveGompertzParams(cc.LifeExpectancy, prof.IllnessRiskMult)
	}
	ent := kernel.Entity{
		ID:    entityID,
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			statHealth: 88.0,
			statStress: 14.0,
		},
	}
	pc := modern.PersonComponent{
		AgeYears:     0,
		Innate:       modern.DefaultInnateAttributes(),
		IsPeer:       true,
		SchoolStatus: modern.SchoolStatusCompleted,
	}
	hc := modern.HealthComponent{}
	cohortRNG := kernel.SplitRNG(seed, "health_cohort", ent.ID, 0)
	ageMonths := 0
	for tick := kernel.Tick(1); tick <= 120*12 && ent.Alive; tick++ {
		pc.AgeYears = ageMonths / 12
		if hc.Acute != nil {
			if hc.Acute.TreatedTier == "none" && prof.Regime != modern.HealthRegimeHOP {
				hc.Acute.TreatedTier = "public"
			}
			hpDelta := -0.2
			if hc.Acute.Severity == "severe" {
				hpDelta = -0.8
			}
			if hc.Acute.TreatedTier == "public" {
				hpDelta += 0.6
			}
			ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]+hpDelta, 0, 100)
			hc.Acute.MonthsLeft--
			if hc.Acute.MonthsLeft <= 0 {
				hc.Acute = nil
			}
		}
		if hc.Injury != nil {
			hc.Injury.MonthsLeft--
			if hc.Injury.MonthsLeft <= 0 {
				hc.Injury = nil
			}
		}
		out := stepMorbidityAndMortality(morbidityStepInput{
			Seed:          seed,
			Tick:          tick,
			Entity:        &ent,
			Person:        &pc,
			Health:        &hc,
			Country:       &cc,
			Profile:       prof,
			RollMorbidity: true,
			RNG:           cohortRNG,
			Lambda:        lambda,
			Alpha:         alpha,
		})
		if out.Died {
			ent.Alive = false
			break
		}
		ageMonths++
	}
	return float64(ageMonths) / 12.0
}

func tickPets(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	pets []modern.PetRecord,
	city *modern.CityComponent,
	cc *modern.CountryComponent,
	hasGeo, isActive bool,
) []modern.PetRecord {
	ws := ctx.State
	pid := ent.ID
	alive := make([]modern.PetRecord, 0, len(pets))
	for i, pet := range pets {
		pet.AgeMonths++
		baseUSD := modern.PetSpeciesSpec(pet.Species).UpkeepUSD
		costLocal := kernel.Amount(0)
		if hasGeo && cc.Currency != "" && cc.HouseholdPoolID != 0 {
			surchargeMult := 1.0
			if i >= 2 {
				surchargeMult = 1.0 + 0.25*float64(i-1)
			}
			costLocal = modern.ComputeHealthServiceCostLocal(ws, ctx.Components, city, cc, baseUSD, surchargeMult)
		}
		paid := true
		if costLocal > 0 {
			if ws.Ledger.Balance(pid, cc.Currency) >= costLocal &&
				ws.Ledger.Transfer(ws.Clock.Tick, pid, cc.HouseholdPoolID, cc.Currency, costLocal, "health:pet_upkeep", false) == nil {
				paid = true
			} else {
				paid = false
			}
		}
		if paid {
			pet.ShortfallMonths = 0
			pet.Health = kernel.Clamp(pet.Health+0.5, 0, 100)
		} else {
			pet.ShortfallMonths++
			pet.Health = kernel.Clamp(pet.Health-8.0, 0, 100)
			if isActive && pet.ShortfallMonths == 2 && !hasPendingInterrupt(ws, modern.StoryletPetCareWarning) {
				enqueuePetCareWarningInterrupt(ws, pet)
			}
		}

		if (pet.LifespanMonths > 0 && pet.AgeMonths >= pet.LifespanMonths) || pet.Health <= 0 {
			years := max(pet.AgeMonths/12, 1)
			pc.ActiveTraumas = modern.UpsertTrauma(pc.ActiveTraumas, modern.StressTrauma{
				ID:            "pet_loss:" + pet.ID,
				Kind:          "bereavement",
				SourceKey:     "modern.chron.pet_died",
				InitialLoad:   14.0,
				HalfLifeMo:    3.0,
				StartTick:     ws.Clock.Tick,
				ExpiresTick:   ws.Clock.Tick + 9,
				BWPenalty:     3,
				BWExpiresTick: ws.Clock.Tick + 2,
			}, ws.Clock.Tick)
			if isActive {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.pet_died", map[string]kernel.ParamValue{
					"Name":  kernel.RefParam(kernel.NewTextRef(pet.NameKey, nil)),
					"Years": kernel.IntParam(int64(years)),
				}), nil)
				if !hasPendingInterrupt(ws, modern.StoryletPetMourningBeat) {
					enqueuePetMourningInterrupt(ws, pet)
				}
			}
			continue
		}

		if isActive && pet.AgeMonths >= 24 && pet.LastVetEventTick+24 <= ws.Clock.Tick && !hasPendingInterrupt(ws, modern.StoryletPetVetEmergency) {
			rng := kernel.SplitRNG(ws.Seed, "pet_vet_"+pet.ID, pid, ws.Clock.Tick)
			if rng.Float64() < 0.008 {
				pet.LastVetEventTick = ws.Clock.Tick
				enqueuePetVetEmergencyInterrupt(ws, pet)
			}
		}
		// v2.14.0 D4: Rare lost-pet search & optional pet litter events for dog/cat companions.
		if isActive && !pet.IsLost && len(ws.PendingInterrupts) == 0 && pet.AgeMonths >= 12 {
			if (pet.Species == modern.PetSpeciesDog || pet.Species == modern.PetSpeciesCat) && !pet.LitterBorn && pet.AgeMonths <= 84 && ws.StoryletCooldowns[modern.StoryletPetLitter] <= ws.Clock.Tick {
				lRNG := kernel.SplitRNG(ws.Seed, "pet_litter_"+pet.ID, pid, ws.Clock.Tick)
				if lRNG.Float64() < 0.004 {
					pet.LitterBorn = true
					ws.StoryletCooldowns[modern.StoryletPetLitter] = ws.Clock.Tick + 60
					enqueuePetLitterInterrupt(ws, pet)
				}
			} else if ws.StoryletCooldowns[modern.StoryletPetLostSearch] <= ws.Clock.Tick {
				lostRNG := kernel.SplitRNG(ws.Seed, "pet_lost_"+pet.ID, pid, ws.Clock.Tick)
				if lostRNG.Float64() < 0.003 {
					ws.StoryletCooldowns[modern.StoryletPetLostSearch] = ws.Clock.Tick + 72
					enqueuePetLostInterrupt(ws, pet)
				}
			}
		}
		alive = append(alive, pet)
	}
	return alive
}

func tickActiveConditions(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, hc *modern.HealthComponent, isActive bool) bool {
	ws := ctx.State
	pid := ent.ID
	changed := false

	if hc.Acute != nil {
		changed = true
		acuteTag := "acute_eff:" + strconv.FormatUint(uint64(pid), 10)
		hpDelta := 0.0
		effPen := -0.10
		switch hc.Acute.Severity {
		case "moderate":
			effPen = -0.20
			hpDelta = -0.6
		case "severe":
			effPen = -0.35
			hpDelta = -2.2
		default:
			hpDelta = -0.2
		}
		switch hc.Acute.TreatedTier {
		case "private":
			effPen *= 0.50
			hpDelta += 2.4
		case "public":
			effPen *= 0.70
			hpDelta += 1.2
		}
		ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]+hpDelta, 0, 100)
		_ = ws.Modifiers.Add(kernel.Modifier{
			ID: acuteTag, EntityID: pid, Stat: statEfficiency, Op: kernel.ModAdd, Value: effPen,
			Source: kernel.NewTextRef("modern.cause.acute_illness", nil),
		})
		hc.Acute.MonthsLeft--
		acuteElapsed := int(ws.Clock.Tick - hc.Acute.StartedAtTick)
		acuteRecRNG := kernel.SplitRNG(ws.Seed, "acute_rec_v2190", pid, ws.Clock.Tick)
		acuteRecProb := modern.ComputeMonthlyRecoveryHazard(hc.Acute.Severity, hc.Acute.TreatedTier, ent.BaseStats[statHealth], float64(pc.AgeYears), hc.AllostaticLoad, acuteElapsed)
		if hc.Acute.MonthsLeft <= 0 || (acuteElapsed >= 1 && acuteRecRNG.Float64() < acuteRecProb) {
			recoveredKind := hc.Acute.Kind
			hc.Acute = nil
			ws.Modifiers.RemoveByID(acuteTag)
			if isActive {
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.acute_recovered", map[string]kernel.ParamValue{
					"Kind": kernel.RefParam(kernel.NewTextRef("modern.health.acute."+recoveredKind, nil)),
				}), nil)
			}
		}
	} else if ws.Modifiers.HasTarget(pid, statEfficiency) {
		ws.Modifiers.RemoveByID("acute_eff:" + strconv.FormatUint(uint64(pid), 10))
	}

	if hc.Injury != nil {
		changed = true
		injuryTag := "injury_eff:" + strconv.FormatUint(uint64(pid), 10)
		_ = ws.Modifiers.Add(kernel.Modifier{
			ID: injuryTag, EntityID: pid, Stat: statEfficiency, Op: kernel.ModAdd, Value: hc.Injury.EfficiencyPen,
			Source: kernel.NewTextRef("modern.cause.injury_recovery", nil),
		})
		hc.Injury.MonthsLeft--
		injElapsed := int(ws.Clock.Tick - hc.Injury.StartedAtTick)
		injRecRNG := kernel.SplitRNG(ws.Seed, "inj_rec_v2190", pid, ws.Clock.Tick)
		injRecProb := modern.ComputeMonthlyRecoveryHazard(hc.Injury.Severity, "public", ent.BaseStats[statHealth], float64(pc.AgeYears), hc.AllostaticLoad, injElapsed)
		if hc.Injury.MonthsLeft <= 0 || (injElapsed >= 1 && injRecRNG.Float64() < injRecProb) {
			healedKind := hc.Injury.Kind
			hc.Injury = nil
			ws.Modifiers.RemoveByID(injuryTag)
			if isActive {
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.injury_recovered", map[string]kernel.ParamValue{
					"Kind": kernel.RefParam(kernel.NewTextRef("modern.health.injury."+healedKind, nil)),
				}), nil)
			}
		}
	} else if ws.Modifiers.HasTarget(pid, statEfficiency) {
		ws.Modifiers.RemoveByID("injury_eff:" + strconv.FormatUint(uint64(pid), 10))
	}
	return changed
}

func tickChronicMaintenance(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	hc *modern.HealthComponent,
	city *modern.CityComponent,
	cc *modern.CountryComponent,
	oopFrac float64,
	hasGeo, isActive bool,
) bool {
	if len(hc.Chronics) == 0 {
		return false
	}
	ws := ctx.State
	pid := ent.ID
	changed := false
	for i := range hc.Chronics {
		c := &hc.Chronics[i]
		switch c.Stage {
		case "managed":
			if modern.IsMentalHealthKind(c.Kind) {
				continue
			}
			if hasGeo && cc.Currency != "" && cc.HouseholdPoolID != 0 {
				costLocal := modern.ComputeHealthServiceCostLocal(ws, ctx.Components, city, cc, chronicMedMonthlyUSD, oopFrac)
				if costLocal > 0 {
					if ws.Ledger.Balance(pid, cc.Currency) >= costLocal &&
						ws.Ledger.Transfer(ws.Clock.Tick, pid, cc.HouseholdPoolID, cc.Currency, costLocal, "health:chronic_meds", false) == nil {
						continue
					}
					c.Stage = "uncontrolled"
					changed = true
					if isActive {
						ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.chronic_uncontrolled", map[string]kernel.ParamValue{
							"Kind": kernel.RefParam(kernel.NewTextRef("modern.health.chronic."+c.Kind, nil)),
						}), nil)
					}
				}
			}
		case "uncontrolled":
			if !modern.IsMentalHealthKind(c.Kind) {
				ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]-0.30, 0, 100)
			}
		}
	}
	bioDelta := modern.RecomputeChronicBioAge(hc.Chronics)
	if math.Abs(bioDelta-hc.ChronicBioAgeYears) > 1e-6 {
		hc.ChronicBioAgeYears = bioDelta
		changed = true
	}
	return changed
}

func pickAcuteEpisode(rng *kernel.RNG, ageYears int, region string, burnout bool, stress float64) (kind, vector, sev string, months int) {
	if ageYears >= 25 && (burnout || stress >= 80) && rng.Float64() < 0.30 {
		return "burnout_cardiac_flare", "ncd", "severe", 2
	}
	r := rng.Float64()
	if region == "sub_saharan_africa" && r < 0.45 {
		if rng.Float64() < 0.25 {
			return "malaria_vector", "cmnn", "severe", 2
		}
		return "malaria_vector", "cmnn", "moderate", 1
	}
	switch {
	case r < 0.55:
		return "viral_uri", "cmnn", "mild", 1
	case r < 0.80:
		return "enteric_infection", "cmnn", "moderate", 1
	default:
		if rng.Float64() < 0.32 {
			return "pneumonia", "cmnn", "severe", 2
		}
		return "pneumonia", "cmnn", "moderate", 1
	}
}

func pickInjuryEpisode(rng *kernel.RNG) (kind, sev string, months, bwPen int, effPen float64) {
	r := rng.Float64()
	switch {
	case r < 0.65:
		return "sprain_minor", "minor", 1, 5, -0.10
	case r < 0.90:
		return "fracture_moderate", "moderate", 2, 12, -0.20
	default:
		return "severe_trauma", "severe", 3, 20, -0.35
	}
}

func pickChronicKind(rng *kernel.RNG, effBioAge, stress float64, burnout bool) string {
	if stress >= 65 || burnout {
		if rng.Float64() < 0.35 {
			rMH := rng.Float64()
			switch {
			case burnout && rMH < 0.45:
				return modern.MHKindChronicBurnout
			case rMH < 0.70:
				return modern.MHKindAnxiety
			case rMH < 0.90:
				return modern.MHKindDepression
			default:
				return modern.MHKindPTSDGrief
			}
		}
	}
	r := rng.Float64()
	switch {
	case effBioAge >= 55 && r < 0.30:
		return "cardiovascular"
	case r < 0.58:
		return "hypertension"
	case r < 0.82:
		return "diabetes_t2"
	default:
		return "copd"
	}
}

func emitReliefShock(ctx *kernel.TickContext, pid kernel.EntityID, key string, shock modern.ReliefEventShock) {
	if ctx == nil || ctx.Bus == nil || ctx.State == nil {
		return
	}
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventReliefShock,
		Tick:     ctx.State.Clock.Tick,
		Seq:      ctx.State.NextEventSeq(),
		SourceID: pid,
		Payload: modern.ReliefShockPayload{
			PersonID: pid,
			Key:      key,
			Shock:    shock,
		},
	})
}

func personGeo(ctx *kernel.TickContext, cityID, countryID kernel.EntityID) (*modern.CityComponent, *modern.CountryComponent, bool) {
	ws := ctx.State
	cityEnt := ws.Entities.Get(cityID)
	countryEnt := ws.Entities.Get(countryID)
	if cityEnt == nil || countryEnt == nil {
		return nil, nil, false
	}
	city, ok1, err1 := kernel.BorrowComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
	cc, ok2, err2 := kernel.BorrowComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
	if err1 != nil || err2 != nil || !ok1 || !ok2 {
		return nil, nil, false
	}
	return city, cc, true
}

func hasPrimaryHome(ws *kernel.WorldState, comps *kernel.ComponentRegistry, pid kernel.EntityID) bool {
	found := false
	ws.Graph.ForEachOutgoing(pid, kernel.RelOwns, func(edge *kernel.Relation) bool {
		target := ws.Entities.Get(edge.To)
		if target == nil || !target.Alive || target.Kind != kernel.KindProperty {
			return true
		}
		if prop, ok, err := kernel.BorrowComponent[modern.PropertyComponent](target, comps, modern.CompProperty); err == nil && ok && prop.IsPrimary {
			found = true
			return false
		}
		return true
	})
	return found
}

func hasPendingInterrupt(ws *kernel.WorldState, sid string) bool {
	for _, pi := range ws.PendingInterrupts {
		if pi.StoryletID == sid {
			return true
		}
	}
	return false
}

func enqueueSevereAcuteInterrupt(ws *kernel.WorldState) {
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletHealthAcuteSevere, ws.Clock.Tick),
		StoryletID: modern.StoryletHealthAcuteSevere,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.health_acute_severe.title", nil),
		Body:       kernel.NewTextRef("modern.story.health_acute_severe.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "public_care", Label: kernel.NewTextRef("modern.story.health_acute_severe.choice_public", nil)},
			{ID: "private_care", Label: kernel.NewTextRef("modern.story.health_acute_severe.choice_private", nil)},
			{ID: "endure", Label: kernel.NewTextRef("modern.story.health_acute_severe.choice_endure", nil)},
		},
	})
}

func enqueueSevereInjuryInterrupt(ws *kernel.WorldState) {
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletHealthInjurySevere, ws.Clock.Tick),
		StoryletID: modern.StoryletHealthInjurySevere,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.health_injury_severe.title", nil),
		Body:       kernel.NewTextRef("modern.story.health_injury_severe.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "public_rehab", Label: kernel.NewTextRef("modern.story.health_injury_severe.choice_rehab", nil)},
			{ID: "private_specialist", Label: kernel.NewTextRef("modern.story.health_injury_severe.choice_specialist", nil)},
			{ID: "push_through", Label: kernel.NewTextRef("modern.story.health_injury_severe.choice_push", nil)},
		},
	})
}

func enqueuePetStoryInterrupt(
	ws *kernel.WorldState,
	pet modern.PetRecord,
	storyletID string,
	title, body kernel.TextRef,
	choices []kernel.InterruptChoice,
) {
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%s_%d", storyletID, pet.ID, ws.Clock.Tick),
		StoryletID: storyletID,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      title,
		Body:       body,
		Choices:    choices,
	})
}

func enqueuePetVetEmergencyInterrupt(ws *kernel.WorldState, pet modern.PetRecord) {
	nameParam := kernel.RefParam(kernel.NewTextRef(pet.NameKey, nil))
	enqueuePetStoryInterrupt(
		ws, pet, modern.StoryletPetVetEmergency,
		kernel.NewTextRef("modern.story.pet_vet_emergency.title", map[string]kernel.ParamValue{"Name": nameParam}),
		kernel.NewTextRef("modern.story.pet_vet_emergency.body", map[string]kernel.ParamValue{"Name": nameParam}),
		[]kernel.InterruptChoice{
			{ID: "pay_vet", Label: kernel.NewTextRef("modern.story.pet_vet_emergency.choice_treat", nil)},
			{ID: "basic_care", Label: kernel.NewTextRef("modern.story.pet_vet_emergency.choice_basic", nil)},
			{ID: "rehome", Label: kernel.NewTextRef("modern.story.pet_vet_emergency.choice_rehome", nil)},
		},
	)
}

func enqueuePetMourningInterrupt(ws *kernel.WorldState, pet modern.PetRecord) {
	nameParam := kernel.RefParam(kernel.NewTextRef(pet.NameKey, nil))
	enqueuePetStoryInterrupt(
		ws, pet, modern.StoryletPetMourningBeat,
		kernel.NewTextRef("modern.story.pet_mourning_beat.title", map[string]kernel.ParamValue{"Name": nameParam}),
		kernel.NewTextRef("modern.story.pet_mourning_beat.body", map[string]kernel.ParamValue{"Name": nameParam}),
		[]kernel.InterruptChoice{
			{ID: "take_time", Label: kernel.NewTextRef("modern.story.pet_mourning_beat.choice_grieve", nil)},
			{ID: "hold_memorial", Label: kernel.NewTextRef("modern.story.pet_mourning_beat.choice_memorial", nil)},
			{ID: "bury_in_work", Label: kernel.NewTextRef("modern.story.pet_mourning_beat.choice_work", nil)},
		},
	)
}

func petNameParam(pet modern.PetRecord) kernel.ParamValue {
	if pet.CustomName != "" {
		return kernel.StrParam(pet.CustomName)
	}
	return kernel.RefParam(kernel.NewTextRef(pet.NameKey, nil))
}

func enqueuePetCareWarningInterrupt(ws *kernel.WorldState, pet modern.PetRecord) {
	nameParam := petNameParam(pet)
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%s_%d", modern.StoryletPetCareWarning, pet.ID, ws.Clock.Tick),
		StoryletID: modern.StoryletPetCareWarning,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.pet_care_warning.title", map[string]kernel.ParamValue{"Name": nameParam}),
		Body:       kernel.NewTextRef("modern.story.pet_care_warning.body", map[string]kernel.ParamValue{"Name": nameParam}),
		Choices: []kernel.InterruptChoice{
			{ID: "catch_up", Label: kernel.NewTextRef("modern.story.pet_care_warning.choice_catchup", nil)},
			{ID: "rehome_pet", Label: kernel.NewTextRef("modern.story.pet_care_warning.choice_rehome", nil)},
			{ID: "defer", Label: kernel.NewTextRef("modern.story.pet_care_warning.choice_delay", nil)},
		},
	})
}

func enqueuePetNamedInterrupt(ws *kernel.WorldState, pet modern.PetRecord, storyletID, keyPrefix string, choices []kernel.InterruptChoice) {
	nameParam := petNameParam(pet)
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%s_%d", storyletID, pet.ID, ws.Clock.Tick),
		StoryletID: storyletID,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef(keyPrefix+".title", map[string]kernel.ParamValue{"Name": nameParam}),
		Body:       kernel.NewTextRef(keyPrefix+".body", map[string]kernel.ParamValue{"Name": nameParam}),
		Choices:    choices,
	})
}

func enqueuePetLitterInterrupt(ws *kernel.WorldState, pet modern.PetRecord) {
	enqueuePetNamedInterrupt(ws, pet, modern.StoryletPetLitter, "modern.story.pet_litter", []kernel.InterruptChoice{
		{ID: "keep_one", Label: kernel.NewTextRef("modern.story.pet_litter.choice_keep", nil)},
		{ID: "rehome_litter", Label: kernel.NewTextRef("modern.story.pet_litter.choice_rehome", nil)},
	})
}

func enqueuePetLostInterrupt(ws *kernel.WorldState, pet modern.PetRecord) {
	enqueuePetNamedInterrupt(ws, pet, modern.StoryletPetLostSearch, "modern.story.pet_lost", []kernel.InterruptChoice{
		{ID: "search_neighborhood", Label: kernel.NewTextRef("modern.story.pet_lost.choice_search", nil)},
		{ID: "post_reward", Label: kernel.NewTextRef("modern.story.pet_lost.choice_reward", nil)},
	})
}
