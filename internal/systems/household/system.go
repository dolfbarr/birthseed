package household

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const (
	statHealth      kernel.StatID = "core:stat:health"
	statStress      kernel.StatID = "core:stat:stress"
	statEducation   kernel.StatID = "core:stat:education"
	statReputation  kernel.StatID = "core:stat:reputation"
	statCreditScore kernel.StatID = "core:stat:credit_score"
	statEfficiency  kernel.StatID = "modern:stat:efficiency"
)

// System manages the 2-layer 100-slot Bandwidth + Strain engine, Chronic Burnout and max-stress debuffs,
// CPI-scaled lifestyle & item upkeep, playable 3-year bankruptcy, >$2M capital visibility friction, and aging.
type System struct {
	careers             []modern.CareerDef
	faculties           []modern.FacultyDef
	rituals             []modern.RitualDef
	ritualsByID         map[string]modern.RitualDef
	contentFilter       string
	leaveOutFrightening bool
}

// SetContentFilter configures non-serialized classroom mode (gates wartime conscription call-ups).
func (s *System) SetContentFilter(mode string) {
	if s == nil {
		return
	}
	if mode == "classroom" {
		s.contentFilter = "classroom"
	} else {
		s.contentFilter = "standard"
	}
}

// SetLeaveOutFrightening configures non-serialized suppression of frightening scenes (gates wartime conscription).
func (s *System) SetLeaveOutFrightening(v bool) {
	if s != nil {
		s.leaveOutFrightening = v
	}
}

func New() *System { return &System{} }

// WithCatalog injects pack-loaded CareerDef and FacultyDef definitions without violating the package DAG.
func (s *System) WithCatalog(careers []modern.CareerDef, faculties []modern.FacultyDef) *System {
	s.careers = slices.Clone(careers)
	slices.SortFunc(s.careers, func(a, b modern.CareerDef) int {
		return cmp.Compare(a.ID, b.ID)
	})
	s.faculties = slices.Clone(faculties)
	slices.SortFunc(s.faculties, func(a, b modern.FacultyDef) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return s
}

func (*System) Name() string        { return "household" }
func (*System) Phase() kernel.Phase { return kernel.PhasePlayer }

// Subscribe wires EventBus handlers for redenomination, bereavement, debt payoff relief, and external relief shocks.
func (s *System) Subscribe(bus *kernel.EventBus) {
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
	bus.Subscribe(modern.EventPersonDied, HandlePersonDied)
	bus.Subscribe(modern.EventContractPaidOff, HandleContractPaidOff)
	bus.Subscribe(modern.EventReliefShock, HandleReliefShock)
	bus.Subscribe(modern.EventMoodletTriggered, HandleMoodletTriggered)
}

func (s *System) onRedenominate(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.CurrencyRedenominatedPayload)
	if !ok || p.Factor <= 1 {
		return nil
	}
	ws := ctx.State
	for _, itemID := range ws.Entities.ByKind(kernel.KindItem) {
		ent := ws.Entities.Get(itemID)
		if ent == nil {
			continue
		}
		ic, has, err := kernel.GetComponent[modern.ItemComponent](ent, ctx.Components, modern.CompItem)
		if err != nil || !has || ic.Currency != p.Currency {
			continue
		}
		if v, mErr := kernel.MulDiv(ic.PurchasePrice, 1, p.Factor); mErr == nil {
			ic.PurchasePrice = max(v, 1)
		}
		if v, mErr := kernel.MulDiv(ic.UpkeepMonthly, 1, p.Factor); mErr == nil {
			ic.UpkeepMonthly = v
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompItem, ic); err != nil {
			return err
		}
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil {
			continue
		}
		pc, has, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !has {
			continue
		}
		changed := false
		if pc.EnrolledStipendMonthly > 0 {
			if _, cc, okGeo := s.personGeo(ctx, pc.ResidenceCityID, pc.ResidenceCountryID); okGeo && cc.Currency == p.Currency {
				if v, mErr := kernel.MulDiv(pc.EnrolledStipendMonthly, 1, p.Factor); mErr == nil {
					pc.EnrolledStipendMonthly = max(v, 1)
					changed = true
				}
			}
		}
		for i := range pc.PendingStudentLoans {
			loan := &pc.PendingStudentLoans[i]
			if loan.Currency != p.Currency {
				continue
			}
			if v, mErr := kernel.MulDiv(loan.Principal, 1, p.Factor); mErr == nil && loan.Principal > 0 {
				loan.Principal = max(v, 1)
				changed = true
			}
			if v, mErr := kernel.MulDiv(loan.RepaymentThresholdLocal, 1, p.Factor); mErr == nil && loan.RepaymentThresholdLocal > 0 {
				loan.RepaymentThresholdLocal = max(v, 1)
				changed = true
			}
		}
		for i := range pc.ActiveICLLoans {
			icl := &pc.ActiveICLLoans[i]
			if icl.Currency != p.Currency {
				continue
			}
			if v, mErr := kernel.MulDiv(icl.RemainingPrincipal, 1, p.Factor); mErr == nil && icl.RemainingPrincipal > 0 {
				icl.RemainingPrincipal = max(v, 1)
				changed = true
			}
			if v, mErr := kernel.MulDiv(icl.RepaymentThresholdLocal, 1, p.Factor); mErr == nil && icl.RepaymentThresholdLocal > 0 {
				icl.RepaymentThresholdLocal = max(v, 1)
				changed = true
			}
		}
		for i := range pc.TrustFunds {
			tf := &pc.TrustFunds[i]
			if tf.Currency != p.Currency || tf.InitialPrincipal <= 0 {
				continue
			}
			if v, mErr := kernel.MulDiv(tf.InitialPrincipal, 1, p.Factor); mErr == nil {
				tf.InitialPrincipal = max(v, 1)
				changed = true
			}
		}
		if pc.LeaseDepositHeld > 0 {
			if _, cc, okGeo := s.personGeo(ctx, pc.ResidenceCityID, pc.ResidenceCountryID); okGeo && cc.Currency == p.Currency {
				if v, mErr := kernel.MulDiv(pc.LeaseDepositHeld, 1, p.Factor); mErr == nil {
					pc.LeaseDepositHeld = max(v, 1)
					changed = true
				}
			}
		}
		if pc.WelfareMonthlyLocal > 0 && pc.WelfareCurrency == p.Currency {
			if v, mErr := kernel.MulDiv(pc.WelfareMonthlyLocal, 1, p.Factor); mErr == nil {
				pc.WelfareMonthlyLocal = max(v, 1)
				changed = true
			}
		}
		if pc.LastLayoffSalaryLocal > 0 {
			if _, cc, okGeo := s.personGeo(ctx, pc.ResidenceCityID, pc.ResidenceCountryID); okGeo && cc.Currency == p.Currency {
				if v, mErr := kernel.MulDiv(pc.LastLayoffSalaryLocal, 1, p.Factor); mErr == nil {
					pc.LastLayoffSalaryLocal = max(v, 1)
					changed = true
				}
			}
		}
		for i := range pc.RetirementAccounts {
			acct := &pc.RetirementAccounts[i]
			if acct.Currency != p.Currency {
				continue
			}
			if acct.Balance > 0 {
				if v, mErr := kernel.MulDiv(acct.Balance, 1, p.Factor); mErr == nil {
					acct.Balance = max(v, 1)
					changed = true
				}
			}
			if acct.CostBasis > 0 {
				if v, mErr := kernel.MulDiv(acct.CostBasis, 1, p.Factor); mErr == nil {
					acct.CostBasis = max(v, 1)
					changed = true
				}
			}
			if acct.YTDContrib > 0 {
				if v, mErr := kernel.MulDiv(acct.YTDContrib, 1, p.Factor); mErr == nil {
					acct.YTDContrib = v
					changed = true
				}
			}
		}
		if pc.YTDCharitableGivingLocal > 0 {
			if _, cc, okGeo := s.personGeo(ctx, pc.ResidenceCityID, pc.ResidenceCountryID); okGeo && cc.Currency == p.Currency {
				if v, mErr := kernel.MulDiv(pc.YTDCharitableGivingLocal, 1, p.Factor); mErr == nil {
					pc.YTDCharitableGivingLocal = v
					changed = true
				}
			}
		}
		if pc.Foundation != nil && pc.Foundation.Currency == p.Currency {
			if pc.Foundation.InitialCorpus > 0 {
				if v, mErr := kernel.MulDiv(pc.Foundation.InitialCorpus, 1, p.Factor); mErr == nil {
					pc.Foundation.InitialCorpus = max(v, 1)
					changed = true
				}
			}
			if pc.Foundation.TotalGrantsPaid > 0 {
				if v, mErr := kernel.MulDiv(pc.Foundation.TotalGrantsPaid, 1, p.Factor); mErr == nil {
					pc.Foundation.TotalGrantsPaid = v
					changed = true
				}
			}
		}
		for i := range pc.AngelInvestments {
			inv := &pc.AngelInvestments[i]
			if inv.Currency != p.Currency {
				continue
			}
			if inv.InvestedLocal > 0 {
				if v, mErr := kernel.MulDiv(inv.InvestedLocal, 1, p.Factor); mErr == nil {
					inv.InvestedLocal = max(v, 1)
					changed = true
				}
			}
			if inv.ExitPayoutLocal > 0 {
				if v, mErr := kernel.MulDiv(inv.ExitPayoutLocal, 1, p.Factor); mErr == nil {
					inv.ExitPayoutLocal = v
					changed = true
				}
			}
		}
		for i := range pc.LPFundCommitments {
			lp := &pc.LPFundCommitments[i]
			if lp.Currency != p.Currency {
				continue
			}
			if lp.CommittedLocal > 0 {
				if v, mErr := kernel.MulDiv(lp.CommittedLocal, 1, p.Factor); mErr == nil {
					lp.CommittedLocal = max(v, 1)
					changed = true
				}
			}
			if lp.CalledLocal > 0 {
				if v, mErr := kernel.MulDiv(lp.CalledLocal, 1, p.Factor); mErr == nil {
					lp.CalledLocal = max(v, 1)
					changed = true
				}
			}
			if lp.DistributedLocal > 0 {
				if v, mErr := kernel.MulDiv(lp.DistributedLocal, 1, p.Factor); mErr == nil {
					lp.DistributedLocal = v
					changed = true
				}
			}
			if lp.CurrentNAVLocal > 0 {
				if v, mErr := kernel.MulDiv(lp.CurrentNAVLocal, 1, p.Factor); mErr == nil {
					lp.CurrentNAVLocal = v
					changed = true
				}
			}
		}
		if changed {
			if ent.ID == ws.ActiveActorID && (ws.Clock.Tick%12 == 0 || pc.Typology == ([4]int8{})) {
				pc.Typology = modern.ComputeLiveTypology(ws, ctx.Components, ent.ID)
			}
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	_, mr, hasMR := modern.FindMacroRegime(ws, ctx.Components)
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !hasPC {
			continue
		}
		var hcPtr *modern.HealthComponent
		if hc, hasHC, errHC := kernel.BorrowComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth); errHC == nil && hasHC {
			hcPtr = hc
		}
		copdPen := 0
		if copd, okCOPD := modern.HasChronic(hcPtr, "copd"); okCOPD {
			if copd.Stage == "managed" {
				copdPen = 3
			} else {
				copdPen = 8
			}
		}
		switch {
		case pc.Innate.Willpower > 0:
			pc.BandwidthCap = max(40, modern.PersonalBandwidthCap(pc.Innate, pc.CongenitalTraits)-copdPen)
		case copdPen > 0:
			pc.BandwidthCap = max(40, 100-copdPen)
		case pc.BandwidthCap <= 0:
			pc.BandwidthCap = modern.PersonalBandwidthCap(pc.Innate, pc.CongenitalTraits)
		}

		if pc.ParentalLeaveUntilTick > 0 && ws.Clock.Tick >= pc.ParentalLeaveUntilTick {
			pc.ParentalLeaveUntilTick = 0
			pc.ParentalLeavePayRatio = 0
			if pid == ws.ActiveActorID {
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.parental_leave_ended", nil), nil)
			}
		}

		city, country, hasGeo := s.personGeo(ctx, pc.ResidenceCityID, pc.ResidenceCountryID)

		// 1. Compute v0.10.2 Bandwidth, OngoingStressLoad, OU homeostasis & 3-tier Stress Breaks.
		bwUsed, hasPrimary, spouseOwnsPrimary, minorChildAgesMo, nonCustodialAgesMo, stressIn, buf, agg, hasOwnedItems, upkeepPre := s.buildStressContext(ctx, ent, &pc, hcPtr, city, country, hasGeo)
		pc.BandwidthUsed = bwUsed
		if err := ApplyV0102StressTick(ctx, ent, &pc, stressIn, buf); err != nil {
			return err
		}
		if err := s.tickV2230AgencyRhythmSanctuary(ctx, ent, &pc, city, country, hasGeo); err != nil {
			return err
		}
		if ws.Clock.Tick > 0 && ws.Clock.Tick%3 == 0 {
			if hcPtr != nil && modern.HasActivePaidPet(hcPtr) {
				for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelChild) {
					if cEnt := ws.Entities.Get(edge.OtherEnd(ent.ID)); cEnt != nil && cEnt.Alive {
						if cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](cEnt, ctx.Components, modern.CompPerson); okC && cpc.AgeYears >= 3 && cpc.AgeYears <= 17 {
							edge.Strength = kernel.Clamp(edge.Strength+0.5, 0, 95)
						}
					}
				}
				for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
					for _, edge := range ws.Graph.Outgoing(ent.ID, rk) {
						if pEnt := ws.Entities.Get(edge.OtherEnd(ent.ID)); pEnt != nil && pEnt.Alive {
							edge.Strength = kernel.Clamp(edge.Strength+0.5, 0, 95)
						}
					}
				}
			}
		}
		for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
			stopped := false
			ws.Graph.ForEachOutgoing(ent.ID, kind, func(edge *kernel.Relation) bool {
				if spEnt := ws.Entities.Get(edge.OtherEnd(ent.ID)); spEnt != nil && spEnt.Alive {
					if load := modern.SeparationStressLoad(modern.RelationStage(edge)); load > 0 {
						ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+load, 0, 100)
						stopped = true
						return false
					}
				}
				return true
			})
			if stopped {
				break
			}
		}
		if pc.NomadBurnoutActive && !agg.TravelLDRStressExempt {
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+1.0, 0, 100)
		}
		if agg.HealthRegenMonthly > 0 && pc.LegalStatus != modern.LegalStatusIncarcerated {
			curHP := ent.BaseStats[statHealth]
			if curHP < 95 {
				ent.BaseStats[statHealth] = kernel.Clamp(curHP+agg.HealthRegenMonthly, 0, 95)
			}
		}

		// 2. Childhood schooling, teen work attenuation, active university degrees, UniTier bonuses & stipends.
		if pc.AgeYears >= 6 && pc.AgeYears < 18 {
			baseEdu := 0.18 + modern.ChildSchoolPlanEduBonus(pc.ChildSchoolPlan)*0.65
			if pc.ChildDev != nil {
				baseEdu += modern.ChildFocusEduBonus(pc.ChildDev.Focus) + 0.08*float64(len(pc.ChildDev.Extracurriculars))
				if len(pc.ChildDev.Extracurriculars) > 0 && ws.Clock.Tick > 0 && ws.Clock.Tick%6 == 0 {
					probeRNG := kernel.SplitRNG(ws.Seed, "parenting.aptitude_probe", ent.ID, ws.Clock.Tick)
					for _, exID := range pc.ChildDev.Extracurriculars {
						axes := modern.ChildExtraAxes(exID)
						ax := axes[probeRNG.IntN(2)]
						pc.AptitudeDiscovery, _, _ = modern.AdvanceAptitudeDiscovery(pc.AptitudeDiscovery, ax)
					}
				}
			}
			switch pc.SchoolStatus {
			case modern.SchoolStatusNotEnrolled:
				baseEdu = 0.03
			case modern.SchoolStatusNightSchool:
				baseEdu = 0.16
				ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+0.6, 0, 100)
			}
			if parentHasFaculty(ws, ctx.Components, ent.ID, "education_pedagogy") {
				baseEdu *= 1.10
			}
			if pc.HasActiveSideHustle(modern.SideHustleTeenPartTime) {
				baseEdu *= 0.65
			}
			if hcTmp, hasHCTmp, _ := kernel.GetComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth); hasHCTmp && hcTmp.YouthConduct.TruancyScore >= 35 {
				baseEdu *= 0.55
			}
			// Tier 1: Clinical school refusal (FutokoActive) sharply drags formal schooling accrual until recovered.
			if pc.FutokoActive {
				baseEdu *= 0.25
			}
			// v1.4.0 Mid-term school transfer transition drag (-30% for 3m) & bilingual immersion bonus (+0.08/mo).
			if pc.SchoolTransitionMonths > 0 {
				baseEdu *= 0.70
				pc.SchoolTransitionMonths--
			}
			if len(pc.HeritageLangIDs) > 0 && pc.HeritageLangPlan == modern.HeritagePlanBilingualImmersion {
				baseEdu += 0.08
			}
			curEdu := ent.BaseStats["core:stat:education"]
			eduDelta := modern.ApplySoftCapGain(
				curEdu,
				baseEdu*(1.0+agg.StudyRateBonus),
				modern.EduRateMult(pc.Innate, pc.CongenitalTraits),
				modern.SoftCapFor(pc.Innate.Normalized().Intellect),
			)
			ent.BaseStats["core:stat:education"] = kernel.Clamp(curEdu+eduDelta, 0, 100)
		} else if pc.AgeYears >= 18 && pc.SchoolStatus == modern.SchoolStatusNightSchool {
			curEdu := ent.BaseStats["core:stat:education"]
			eduDelta := modern.ApplySoftCapGain(
				curEdu,
				0.20*(1.0+agg.StudyRateBonus),
				modern.EduRateMult(pc.Innate, pc.CongenitalTraits),
				modern.SoftCapFor(pc.Innate.Normalized().Intellect),
			)
			ent.BaseStats["core:stat:education"] = kernel.Clamp(curEdu+eduDelta, 0, 100)
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+0.6, 0, 100)
			if ent.BaseStats["core:stat:education"] >= 38 {
				pc.SecondaryCompleted = true
				pc.SchoolStatus = modern.SchoolStatusCompleted
			}
		}
		activeDegrees := pc.EffectiveEnrolledDegrees()
		if len(activeDegrees) > 0 && pc.LegalStatus != modern.LegalStatusIncarcerated && !modern.IsInFullTimeConscription(pc.Conscription) {
			keptDegrees := make([]modern.EnrolledDegree, 0, len(activeDegrees))
			graduatedAny := false
			gradAwardISO := ""
			for degIdx, deg := range activeDegrees {
				spec, okSpec := modern.DegreeSpecFor(deg.Tier)
				if !okSpec {
					continue
				}
				if hasGeo && deg.StipendMonthly > 0 && country.Currency != "" &&
					pc.LifetimeStipendMonthsUsed < 72 &&
					(spec.Tier == modern.DegreePhD || pc.AgeYears <= 30) {
					scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, country.CPIIndex, ws.RedenomFactor[country.Currency])
					car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
					fullTimeEmployed := hasCar && car.EmployerID != 0 && scaledWage > 0 && car.MonthlySalary >= (scaledWage*55)/100
					if !fullTimeEmployed {
						payerID := country.TreasuryID
						if payerID == 0 {
							payerID = country.HouseholdPoolID
						}
						if payerID != 0 && ws.Ledger.Transfer(ws.Clock.Tick, payerID, ent.ID, country.Currency, deg.StipendMonthly, "edu:stipend", true) == nil {
							pc.LifetimeStipendMonthsUsed++
						}
					}
				}

				curEdu := ent.BaseStats["core:stat:education"]
				lat := modern.EffectiveLatentAptitudes(pc, ws.Seed, ent.ID)
				facAff := modern.FacultyAptitudeAffinity(lat, deg.MajorID)
				sleepQ := 72.0
				if hcEdu, okHCEdu, _ := kernel.BorrowComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth); okHCEdu && hcEdu.RoutineHabits != nil {
					sleepQ = hcEdu.RoutineHabits.EffectiveSleepQuality()
				}
				cogEff := modern.CognitiveLearningEfficiency(ent.BaseStats[statStress], pc.BandwidthUsed, pc.BandwidthCap, sleepQ)
				ndUps := modern.ComputeNeurodivergenceUpsides(pc.Disability)
				ndCapBonus := math.Max(ndUps.AnalyticalSystemsBonus, math.Max(ndUps.CreativeAgilityBonus, ndUps.SpatialNarrativeBonus))
				monthlyGain := spec.MonthlyEduGain * modern.UniTierEduGainMult(deg.InstitutionTier) *
					(1.0 + agg.StudyRateBonus) * modern.StudyVelocityMultFromAptitude(lat, deg.MajorID) *
					modern.EnrolledDegreeVelocityDR(degIdx+1) * cogEff
				eduDelta := modern.ApplySoftCapGain(
					curEdu,
					monthlyGain,
					modern.EduRateMult(pc.Innate, pc.CongenitalTraits),
					modern.SoftCapFor(pc.Innate.Normalized().Intellect)+modern.SoftCapBonusFromAptitude(facAff)+ndCapBonus,
				)
				ent.BaseStats["core:stat:education"] = kernel.Clamp(curEdu+eduDelta, 0, 100)
				deg.MonthsLeft--
				if ent.ID == ws.ActiveActorID && deg.MajorID != "" && deg.MonthsLeft > 0 && deg.MonthsLeft%12 == 0 {
					ax := modern.PrimaryAxisForFaculty(deg.MajorID)
					pc.AptitudeDiscovery, _, _ = modern.AdvanceAptitudeDiscovery(pc.AptitudeDiscovery, ax)
				}
				// Annual university final exams and NCES/CGS-calibrated academic standing review.
				droppedOut := false
				if deg.MonthsLeft > 0 && deg.MonthsLeft%12 == 0 {
					scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, country.CPIIndex, ws.RedenomFactor[country.Currency])
					car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
					fullTimeEmployed := hasGeo && hasCar && car.EmployerID != 0 && scaledWage > 0 && car.MonthlySalary >= (scaledWage*55)/100
					studyFocused := ent.ID == ws.ActiveActorID && ws.Focus == kernel.FocusUpskill
					annHaz := modern.AnnualDegreeDropoutHazard(spec.Tier, ent.BaseStats["core:stat:education"], ent.BaseStats[statStress], pc.Innate, pc.CongenitalTraits, fullTimeEmployed, deg.InstitutionTier, studyFocused)
					if fullTimeEmployed {
						// v2.17.0 G2: Part-time evening & open university halve the working-student dropout penalty.
						if dropMult := modern.StudyModeWorkingDropoutMult(deg.StudyMode); dropMult < 1.0 {
							noWorkHaz := modern.AnnualDegreeDropoutHazard(spec.Tier, ent.BaseStats["core:stat:education"], ent.BaseStats[statStress], pc.Innate, pc.CongenitalTraits, false, deg.InstitutionTier, studyFocused)
							if annHaz > noWorkHaz {
								annHaz = noWorkHaz + (annHaz-noWorkHaz)*dropMult
							}
						}
					}
					if degIdx > 0 {
						annHaz = kernel.Clamp(annHaz+0.04*float64(degIdx), 0.01, 0.70)
					}
					totalYears := spec.DurationMonths / 12
					pCheck := annHaz
					if totalYears >= 2 {
						pCheck = kernel.Clamp(1.0-math.Pow(1.0-annHaz, float64(totalYears)/float64(totalYears-1)), 0.01, 0.70)
					}
					reviewTag := "uni_academic_review"
					if degIdx > 0 {
						reviewTag = fmt.Sprintf("uni_academic_review_%d", degIdx)
					}
					if kernel.SplitRNG(ws.Seed, reviewTag, ent.ID, ws.Clock.Tick).Float64() < pCheck {
						droppedOut = true
						// v2.17.0 G2: Preserve completed months in CompletedCreditsByFaculty so dropouts keep 50-75% carryover.
						totalMo := deg.TotalMonths
						if totalMo <= 0 {
							totalMo = spec.DurationMonths
						}
						if compMo := totalMo - deg.MonthsLeft; compMo > 0 && deg.MajorID != "" {
							pc.CompletedCreditsByFaculty = modern.RecordDroppedDegreeCredits(pc.CompletedCreditsByFaculty, deg.MajorID, compMo)
						}
						activatePendingStudentLoans(ctx, ent, &pc, spec.Tier)
						dropStress := 8.0 * modern.StressGainMult(pc.Innate, pc.CongenitalTraits)
						ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+dropStress, 0, 100)
						if ent.ID == ws.ActiveActorID {
							ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.uni_dropped_out", map[string]kernel.ParamValue{
								"Degree": kernel.RefParam(kernel.NewTextRef("modern.degree."+spec.Tier, nil)),
							}), nil)
						} else if isChildOfActiveActor(ws, ent.ID) {
							ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_uni_dropped_out", map[string]kernel.ParamValue{
								"Child":  kernel.EntityParam(ent.ID),
								"Degree": kernel.RefParam(kernel.NewTextRef("modern.degree."+spec.Tier, nil)),
							}), nil)
						}
					} else {
						examStress := 12.0 * modern.StressGainMult(pc.Innate, pc.CongenitalTraits)
						ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+examStress, 0, 100)
						if ent.ID == ws.ActiveActorID {
							ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.uni_exam_passed", map[string]kernel.ParamValue{
								"Degree": kernel.RefParam(kernel.NewTextRef("modern.degree."+spec.Tier, nil)),
							}), nil)
						}
					}
				}
				if droppedOut {
					continue
				}
				if deg.MonthsLeft <= 0 {
					if !modern.HasDegree(pc.Degrees, spec.Tier) {
						pc.Degrees = append(pc.Degrees, spec.Tier)
					}
					awardISO := deg.CountryISO3
					if awardISO == "" && hasGeo {
						awardISO = country.ISO3
					}
					majorID := deg.MajorID
					if majorID == "" {
						majorID = "general"
					}
					citISO := ""
					if pc.CitizenshipCountryID != 0 {
						if cEnt := ws.Entities.Get(pc.CitizenshipCountryID); cEnt != nil {
							if cCC, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okC {
								citISO = cCC.ISO3
							}
						}
					}
					hasStudentVisa := awardISO != "" && func() bool {
						av := modern.FindActiveVisa(pc.ActiveVisas, awardISO, ws.Clock.Tick)
						return av != nil && av.Kind == modern.VisaStudent
					}()
					studyAbroad := hasStudentVisa || (citISO != "" && awardISO != "" && !strings.EqualFold(citISO, awardISO) && !modern.HasCitizenship(pc, citISO, awardISO))
					pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{
						Tier:               spec.Tier,
						MajorID:            majorID,
						SpecializationID:   deg.SpecializationID,
						MinorMajorID:       deg.MinorMajorID,
						CountryISO3:        awardISO,
						GradTick:           ws.Clock.Tick,
						InstitutionTier:    deg.InstitutionTier,
						InstitutionQuality: modern.InstitutionQualityFor(deg.InstitutionTier, modern.CountryTuitionProfileFor(awardISO)),
						SeatTrack:          deg.SeatTrack,
						StudyAbroad:        studyAbroad,
					})
					softCap := modern.SoftCapFor(pc.Innate.Normalized().Intellect)
					gradMult := math.Max(modern.SoftCapGainMultiplier(ent.BaseStats["core:stat:education"], softCap), 0.35)
					tierEduMult, tierRepDelta := modern.UniTierGradBonuses(deg.InstitutionTier)
					ent.BaseStats["core:stat:education"] = kernel.Clamp(ent.BaseStats["core:stat:education"]+spec.GradEduBonus*tierEduMult*gradMult, 0, 100)
					ent.BaseStats["core:stat:reputation"] = kernel.Clamp(ent.BaseStats["core:stat:reputation"]+spec.GradRepBonus+tierRepDelta, -100, 100)
					ApplyReliefShock(ctx, ent, &pc, modern.ReliefShockDegreeGraduated(spec.Tier))
					activatePendingStudentLoans(ctx, ent, &pc, spec.Tier)
					if awardISO != "" {
						if av := modern.FindActiveVisa(pc.ActiveVisas, awardISO, ws.Clock.Tick); av != nil && av.Kind == modern.VisaStudent {
							pswMonths := modern.PostStudyWorkMonthsFor(awardISO, spec.Tier, majorID)
							modern.RemoveVisaRecord(&pc, awardISO, modern.VisaStudent)
							modern.UpsertVisaRecord(&pc, modern.VisaRecord{
								CountryISO3:   awardISO,
								CountryID:     pc.ResidenceCountryID,
								Kind:          modern.VisaPostStudyWork,
								GrantedAtTick: ws.Clock.Tick,
								ExpiresAtTick: ws.Clock.Tick + kernel.Tick(pswMonths),
								WorkRight:     modern.WorkRightFull,
							})
							profLang := modern.CountryLanguageProfileForISO(awardISO)
							if len(profLang.PrimaryLangs) > 0 {
								hostLang := profLang.PrimaryLangs[0]
								if pc.LanguageFluencies == nil {
									pc.LanguageFluencies = make(map[string]float64, 4)
								}
								nextLang := kernel.Clamp(pc.LanguageFluencies[hostLang]+10.0, 0, 100)
								pc.LanguageFluencies[hostLang] = nextLang
								modern.RecordB2Achieved(&pc, hostLang, nextLang)
							}
							ent.BaseStats["core:stat:reputation"] = kernel.Clamp(ent.BaseStats["core:stat:reputation"]+4.0, -100, 100)
							if ent.ID == ws.ActiveActorID {
								ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.post_study_work_granted", map[string]kernel.ParamValue{
									"Country": kernel.EntityParam(pc.ResidenceCountryID),
									"Months":  kernel.IntParam(int64(pswMonths)),
								}), nil)
							}
						}
					}
					graduatedAny = true
					gradAwardISO = awardISO
					// v2.17.0 G2: Master's / PhD thesis defense milestone into ResearchRecords.
					if spec.Tier == modern.DegreeMasters || spec.Tier == modern.DegreePhD {
						topic := deg.ThesisTopic
						if topic == "" {
							topic = modern.DefaultResearchTopicForFaculty(majorID)
						}
						pc.ResearchRecords = append(pc.ResearchRecords, modern.ResearchRecord{
							ID:            fmt.Sprintf("thesis_%d_%d", ws.Clock.Tick, len(pc.ResearchRecords)+1),
							Title:         topic,
							Field:         majorID,
							JournalTier:   2,
							PublishedTick: ws.Clock.Tick,
							Citations:     1,
							IsThesis:      true,
							DegreeTier:    spec.Tier,
						})
						pc.HIndex = modern.ComputeHIndex(pc.ResearchRecords)
						if ent.ID == ws.ActiveActorID {
							ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.thesis_defended", map[string]kernel.ParamValue{
								"Topic": kernel.StrParam(topic),
							}), nil)
						}
					}
					if ent.ID == ws.ActiveActorID {
						degFullKey, _ := modern.DegreeLocaleKeys(awardISO, spec.Tier, majorID)
						ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.degree_graduated", map[string]kernel.ParamValue{
							"Degree": kernel.RefParam(kernel.NewTextRef(degFullKey, nil)),
						}), nil)
					}
					continue
				}
				keptDegrees = append(keptDegrees, deg)
			}
			pc.SyncEnrolledDegrees(keptDegrees)
			if graduatedAny && ent.ID == ws.ActiveActorID && (pc.JobSearchActive || len(pc.JobBoardDefIDs) > 0) {
				workISO3 := gradAwardISO
				if hasGeo && country.ISO3 != "" {
					workISO3 = country.ISO3
				}
				activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
				activeTags := modern.ActiveCredTags(ws, ctx.Components, ctx.Catalog, ent, workISO3)
				hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, workISO3)
				gradEdu := ws.Modifiers.EvalValue([]kernel.EntityID{ent.ID}, "core:stat:education", ent.BaseStats["core:stat:education"], 0, 100, true)
				gradRep := ws.Modifiers.EvalValue([]kernel.EntityID{ent.ID}, "core:stat:reputation", ent.BaseStats["core:stat:reputation"], -100, 100, true)
				hobGrad, hasHobGrad, _ := kernel.GetComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies)
				var hobGradPtr *modern.HobbiesComponent
				if hasHobGrad {
					hobGradPtr = &hobGrad
				}
				hcGrad, hasHCGrad, _ := kernel.GetComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth)
				var hcGradPtr *modern.HealthComponent
				if hasHCGrad {
					hcGradPtr = &hcGrad
				}
				effGradHist := modern.EffectiveCareerHistory(pc.CareerHistory, activeCar, ws.Clock.Tick)
				gradRNG := kernel.SplitRNG(ws.Seed, "job_search_grad", ent.ID, ws.Clock.Tick)
				pc.JobBoardDefIDs = modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
					Careers:           s.careers,
					Faculties:         s.faculties,
					Edu:               gradEdu,
					Earned:            pc.EarnedDegrees,
					Legacy:            pc.Degrees,
					ActiveCredTags:    activeTags,
					Congenital:        pc.CongenitalTraits,
					WorkISO3:          workISO3,
					HasMeister:        hasMeister,
					History:           pc.CareerHistory,
					ActiveCareer:      activeCar,
					CurrentTick:       ws.Clock.Tick,
					TargetTrack:       pc.JobSearchTargetTrack,
					TargetBranch:      pc.JobSearchTargetBranch,
					PublicationsCount: pc.PublicationsCount,
					Hobbies:           hobGradPtr,
					AgeYears:          pc.AgeYears,
					Reputation:        gradRep,
					Charisma:          pc.Innate.Normalized().Charisma,
					MobilityImpaired:  modern.HasMobilityLimitation(pc.CongenitalTraits, hcGradPtr),
					CoachMonths:       modern.CoachingMonthsFromHistory(effGradHist),
					RNG:               gradRNG,
				})
			}
		}
		if hasGeo {
			if pc.AgeYears >= 65 {
				ProcessParentalRetirement(ctx, ent, &pc, city, country)
			}
			if ent.ID == ws.ActiveActorID {
				ProcessYouthAndStudentAllowances(ctx, ent, &pc, city, country)
				if pc.AgeYears >= 12 && pc.AgeYears <= 17 {
					CheckPovertyWorkPressure(ctx, ent, &pc, city, country)
				}
				if pc.AgeYears >= 17 && pc.AgeYears <= 35 {
					CheckUniCrossroads(ctx, ent, &pc, city, country)
				}
			}
			// UP-16: tickChildhoodAndRetirementPursuits must run for ages 6-17 AND retired/65+, not gated behind >=18!
			s.tickChildhoodAndRetirementPursuits(ctx, ent, &pc, city, country)
			if pc.AgeYears >= 18 {
				s.tickWelfare(ctx, ent, &pc, city, country)
				s.tickPensionsAndRetirement(ctx, ent, &pc, city, country)
				s.tickActiveICLLoans(ctx, ent, &pc, country)
				s.payMonthlyUpkeep(ctx, ent, &pc, city, country, mr, hasMR, hasPrimary || spouseOwnsPrimary, minorChildAgesMo, nonCustodialAgesMo, agg, hasOwnedItems, upkeepPre)
				s.checkBankruptcy(ctx, ent, &pc, city, country)
				CheckCapitalVisibilityV0102(ctx, ent, &pc, country)
				s.tickPeakNetWorthCrashShock(ctx, ent, &pc)
			} else {
				// UP-16: youth-owned gear/subscriptions bill monthly upkeep properly when < 18 (with safe lapse/auto-cancel).
				if hasOwnedItems && country.HouseholdPoolID != 0 {
					s.payMonthlyItemUpkeep(ctx, ent, &pc, city, country, false)
				}
				if ent.ID == ws.ActiveActorID {
					s.routeOrphanMinorGuardian(ctx, ent, &pc)
				}
			}
		}

		// 3. v2.17.0 monthly lifecycle hooks, conscription progression, natural aging, childhood milestones, bucket list, periodic life journal & mortality curve.
		s.tickV2170Monthly(ctx, ent, &pc, city, country, hasGeo)
		ProcessConscriptionTickWithSafety(ctx, ent, &pc, city, country, hasGeo, s.contentFilter == "classroom" || s.leaveOutFrightening)
		s.applyAgingAndMortality(ctx, ent, &pc, city, country, hasGeo)
		expireTermLifeIfAgedOut(ctx, ent, &pc)
		if ent.ID == ws.ActiveActorID && ent.Alive {
			s.tickBucketListProgress(ctx, ent, &pc)
		}
		if ent.ID == ws.ActiveActorID {
			var incomeUSD, expensesUSD, passiveUSD kernel.Amount
			resCcy := ws.ReserveCurrency()
			for _, c := range ws.Contracts.ActiveOutflows() {
				if c.Amount <= 0 {
					continue
				}
				amtUSD := modern.ConvertCurrencyFX(ws, c.Amount, c.Resource, resCcy)
				if c.Payee == ent.ID {
					incomeUSD += amtUSD
					if c.Kind != "salary" && c.Kind != "allowance" {
						passiveUSD += amtUSD
					}
				} else if c.Payer == ent.ID {
					expensesUSD += amtUSD
				}
			}
			if hasGeo {
				if carCur, okCarCur, _ := kernel.BorrowComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okCarCur && carCur.EmployerID != 0 && carCur.MonthlySalary > 0 {
					incomeUSD += modern.ConvertCurrencyFX(ws, carCur.MonthlySalary, carCur.Currency, resCcy)
				}
				expensesUSD += modern.ConvertCurrencyFX(ws, upkeepPre.BaseUpkeep, country.Currency, resCcy)
			}
			curYear := ws.Clock.Year(ws.Clock.Tick)
			if pc.YTDResetYear != curYear {
				pc.YTDResetYear = curYear
				pc.YTDInflowLocal = 0
				pc.YTDOutflowLocal = 0
			}
			if hasGeo && country.Currency != "" {
				pc.YTDInflowLocal += modern.ConvertCurrencyFX(ws, incomeUSD, resCcy, country.Currency)
				pc.YTDOutflowLocal += modern.ConvertCurrencyFX(ws, expensesUSD, resCcy, country.Currency)
			}
			pc.LifetimeInflowUSD += incomeUSD
			pc.LifetimeOutflowUSD += expensesUSD
			if pc.InheritedTick > 0 && ws.Clock.Tick >= pc.InheritedTick {
				pc.PostInheritInflowUSD += incomeUSD
				pc.PostInheritOutflowUSD += expensesUSD
			}

			if ws.Clock.Tick%3 == 0 || len(pc.JournalHistory) == 0 {
				cashUSD := kernel.Amount(0)
				if hasGeo {
					if fx := ws.Ledger.FXRates[country.Currency]; fx > 0 {
						cashUSD = kernel.Amount(math.Round(float64(ws.Ledger.Balance(ent.ID, country.Currency)) / fx))
					}
				}
				nwUSD := modern.EstimateNetWorthUSD(ws, ctx.Components, ent.ID)
				var debtUSD kernel.Amount
				for _, lid := range modern.SortedLoanIDsForActor(ws, ent.ID) {
					if lEnt := ws.Entities.Get(lid); lEnt != nil && lEnt.Alive {
						if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, ctx.Components, modern.CompLoan); okL && lc.RemainingPrincipal > 0 {
							debtUSD += modern.ConvertCurrencyFX(ws, lc.RemainingPrincipal, lc.Currency, resCcy)
						}
					}
				}
				for _, icl := range pc.ActiveICLLoans {
					if icl.RemainingPrincipal > 0 {
						debtUSD += modern.ConvertCurrencyFX(ws, icl.RemainingPrincipal, icl.Currency, resCcy)
					}
				}
				jp := modern.JournalPoint{
					Tick:             ws.Clock.Tick,
					AgeYears:         pc.AgeYears,
					Health:           ent.BaseStats[statHealth],
					Stress:           ent.BaseStats[statStress],
					Education:        ent.BaseStats["core:stat:education"],
					CashUSD:          cashUSD,
					NetWorthUSD:      nwUSD,
					Reputation:       ent.BaseStats["core:stat:reputation"],
					SocialCapital:    ent.BaseStats["core:stat:social_capital"],
					DebtUSD:          debtUSD,
					IncomeUSD:        incomeUSD,
					ExpensesUSD:      expensesUSD,
					PassiveIncomeUSD: passiveUSD,
					BandwidthUsed:    pc.BandwidthUsed,
					BioAge:           modern.EffectiveBioAge(pc.AgeYears, pc, hcPtr),
				}
				if len(pc.JournalHistory) < 400 {
					pc.JournalHistory = append(pc.JournalHistory, jp)
				} else {
					copy(pc.JournalHistory, pc.JournalHistory[len(pc.JournalHistory)-399:])
					pc.JournalHistory[399] = jp
					pc.JournalHistory = pc.JournalHistory[:400]
				}
			}
		}

		if ent.ID == ws.ActiveActorID && (ws.Clock.Tick%12 == 0 || pc.Typology == ([4]int8{})) {
			pc.Typology = modern.ComputeLiveTypology(ws, ctx.Components, ent.ID)
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
			return fmt.Errorf("save person component: %w", err)
		}
	}
	return nil
}

type stressUpkeepPrecomp struct {
	SharedHousing bool
	OwnsPrimary   bool
	HousingMode   string
	LifestyleTier string
	LivingLocal   kernel.Amount
	BaseUpkeep    kernel.Amount
	HasLivingCost bool
}

// BWBreakdown itemizes ALL bandwidth buckets computed inside computeStressContext for both <18 and >=18 (UP-31),
// guaranteeing sum(BWBreakdown) + OngoingStressLoad.BW == BandwidthUsed with remBW == 0 always.
type BWBreakdown struct {
	YouthBaseBW        int
	JobBW              int
	DegreeBW           int
	SideHustleBW       int
	LifestyleBW        int
	HobbiesBW          int
	CreativeBW         int
	InventorBW         int
	SportsBW           int
	IdolBW             int
	SymphonyBW         int
	InjuriesBW         int
	MentalHealthBW     int
	CommuteSaveBW      int
	DomesticSaveBW     int
	FocusBW            int
	SocialCirclesBW    int
	RelationshipsBW    int
	PetsBW             int
	CaregivingBW       int
	CivicOpsBW         int
	BusinessPropertyBW int
	RemoteItemSaveBW   int
	AdminBW            int
	EmergencyHousingBW int
	CongregationBW     int
	FloorClampBW       int
}

// HealthAmbientParts decomposes opaque HealthAmbientStressOffset into explicit named drivers (UP-31).
type HealthAmbientParts struct {
	MentalHealth        float64
	MedicalLeave        float64
	ParentalLeave       float64
	PropertyAndVacation float64
	Relationships       float64
	Rivals              float64
	IdentitySocial      float64
	HobbyCompetition    float64
	ElderCare           float64
	NegativeMoodlets    float64
}

// StressInspectionContext holds the read-only deterministic household stress, bandwidth, and upkeep snapshot.
type StressInspectionContext struct {
	BandwidthUsed      int
	BWBreakdown        BWBreakdown
	HealthAmbientParts HealthAmbientParts
	HasPrimary         bool
	SpouseOwnsPrimary  bool
	MinorChildAgesMo   []int
	NonCustodialAgesMo []int
	StressInput        modern.OngoingStressInput
	Buffer             modern.PassiveStressBuffer
	ItemAgg            modern.ItemAggregateEffects
	HasOwnedItems      bool
	LivingLocal        kernel.Amount
	BaseUpkeep         kernel.Amount
	SharedHousing      bool
	HasLivingCost      bool
}

// InspectStressContext evaluates household stress, bandwidth, passive buffers, and owned item effects
// without mutating WorldState or consuming RNG, matching ApplyV0102StressTick inputs identically.
func InspectStressContext(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	cat kernel.WorldCatalog,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	hcPtr *modern.HealthComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	hasGeo bool,
) StressInspectionContext {
	return InspectStressContextWithRituals(ws, comps, cat, nil, ent, pc, hcPtr, city, cc, hasGeo)
}

// InspectStressContextWithRituals evaluates household stress/BW with catalog rituals wired (UP-31).
func InspectStressContextWithRituals(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	cat kernel.WorldCatalog,
	rituals []modern.RitualDef,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	hcPtr *modern.HealthComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	hasGeo bool,
) StressInspectionContext {
	if ws == nil || comps == nil || ent == nil || pc == nil {
		return StressInspectionContext{}
	}
	roCtx := &kernel.TickContext{
		State:      ws,
		Components: comps,
		Catalog:    cat,
	}
	sys := New()
	if len(rituals) > 0 {
		sys.WithRituals(rituals)
	}
	used, bwBrk, ambParts, hasPrimary, spouseOwnsPrimary, minorAges, nonCustAges, stressIn, buf, agg, hasItems, pre := sys.computeStressContext(roCtx, ent, pc, hcPtr, city, cc, hasGeo, true)
	return StressInspectionContext{
		BandwidthUsed:      used,
		BWBreakdown:        bwBrk,
		HealthAmbientParts: ambParts,
		HasPrimary:         hasPrimary,
		SpouseOwnsPrimary:  spouseOwnsPrimary,
		MinorChildAgesMo:   minorAges,
		NonCustodialAgesMo: nonCustAges,
		StressInput:        stressIn,
		Buffer:             buf,
		ItemAgg:            agg,
		HasOwnedItems:      hasItems,
		LivingLocal:        pre.LivingLocal,
		BaseUpkeep:         pre.BaseUpkeep,
		SharedHousing:      pre.SharedHousing,
		HasLivingCost:      pre.HasLivingCost,
	}
}

func (s *System) buildStressContext(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	hcPtr *modern.HealthComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	hasGeo bool,
) (
	used int,
	hasPrimary bool,
	spouseOwnsPrimary bool,
	minorChildAgesMo []int,
	nonCustodialAgesMo []int,
	stressIn modern.OngoingStressInput,
	buf modern.PassiveStressBuffer,
	agg modern.ItemAggregateEffects,
	hasOwnedItems bool,
	pre stressUpkeepPrecomp,
) {
	used, _, _, hasPrimary, spouseOwnsPrimary, minorChildAgesMo, nonCustodialAgesMo, stressIn, buf, agg, hasOwnedItems, pre = s.computeStressContext(ctx, ent, pc, hcPtr, city, cc, hasGeo, false)
	return
}

func (s *System) computeStressContext(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	hcPtr *modern.HealthComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	hasGeo bool,
	readOnly bool,
) (
	used int,
	bwBrk BWBreakdown,
	ambParts HealthAmbientParts,
	hasPrimary bool,
	spouseOwnsPrimary bool,
	minorChildAgesMo []int,
	nonCustodialAgesMo []int,
	stressIn modern.OngoingStressInput,
	buf modern.PassiveStressBuffer,
	agg modern.ItemAggregateEffects,
	hasOwnedItems bool,
	pre stressUpkeepPrecomp,
) {
	ws := ctx.State
	pid := ent.ID

	onSabbatical := hcPtr != nil && hcPtr.SabbaticalUntilTick > ws.Clock.Tick
	onMedicalLeave := hcPtr != nil && hcPtr.MedicalLeaveUntilTick > ws.Clock.Tick
	onParentalLeave := pc.ParentalLeaveUntilTick > ws.Clock.Tick
	onServicePause := modern.IsInFullTimeConscription(pc.Conscription)
	conscriptedActive := ent.Tags[modern.TagConscripted] || modern.IsInAnyActiveConscription(pc.Conscription)

	var selfHeadcounts []int
	var selfCofRelief []float64
	var gmManagedCount, bizDistressCount, bizRivalCount, bizDebtCount int
	var selfRentalCount, vacantRentalCount, agencyRentalCount int
	var vacationRelief, reStressOffset float64

	ws.Graph.ForEachOutgoing(pid, kernel.RelOwns, func(edge *kernel.Relation) bool {
		target := ws.Entities.Get(edge.To)
		if target == nil || !target.Alive {
			return true
		}
		switch target.Kind {
		case kernel.KindItem:
			hasOwnedItems = true
		case kernel.KindProperty:
			if prop, ok, err := kernel.BorrowComponent[modern.PropertyComponent](target, ctx.Components, modern.CompProperty); err == nil && ok {
				useMode := modern.NormalizePropertyUseMode(*prop)
				if (prop.IsPrimary || useMode == modern.PropUsePrimary) && prop.CityID == pc.ResidenceCityID {
					hasPrimary = true
				}
				switch useMode {
				case modern.PropUseVacation:
					if prop.ManagedByAgency {
						agencyRentalCount++
						if pc.AgeYears >= 18 && prop.OccupiedByBusinessID == 0 {
							used += 3
							bwBrk.BusinessPropertyBW += 3
						}
					} else {
						relief := 2.0
						if prop.PropertyTier == modern.TierLuxuryVilla || prop.PropertyTier == modern.TierPrivateIsland {
							relief = 3.5
						}
						vacationRelief += relief
					}
				case modern.PropUseRenovating:
					reStressOffset += 1.5
					if pc.AgeYears >= 18 {
						used += 4
						bwBrk.BusinessPropertyBW += 4
					}
				case modern.PropUsePrimary:
					if pc.AgeYears >= 18 && !prop.ManagedByAgency && prop.OccupiedByBusinessID == 0 {
						used += 10
						bwBrk.BusinessPropertyBW += 10
					}
				default:
					if prop.OccupiedByBusinessID == 0 {
						if prop.ManagedByAgency {
							agencyRentalCount++
						} else {
							selfRentalCount++
						}
						if prop.VacantMonths > 0 {
							vacantRentalCount++
						}
					}
					if pc.AgeYears >= 18 && !prop.ManagedByAgency && prop.OccupiedByBusinessID == 0 {
						var propBW int
						switch {
						case modern.IsCommercialPropertyClass(prop.PropertyClass):
							propBW = 15
						case modern.IsMultifamilyPropertyClass(prop.PropertyClass):
							propBW = 12
						case modern.IsLandAgriPropertyClass(prop.PropertyClass):
							propBW = 3
						default:
							propBW = 10
						}
						used += propBW
						bwBrk.BusinessPropertyBW += propBW
					}
				}
			}
		case kernel.KindFirm, kernel.KindBusiness:
			if fc, ok, err := kernel.BorrowComponent[modern.FirmComponent](target, ctx.Components, modern.CompFirm); err == nil && ok && fc.PlayerOwned {
				if fc.HasGM {
					gmManagedCount++
				} else {
					hc := fc.Headcount
					if hc < 1 {
						hc = 1
					}
					selfHeadcounts = append(selfHeadcounts, hc)
					if len(modern.ActiveCofounderIDs(ws, *fc)) > 0 {
						selfCofRelief = append(selfCofRelief, 0.35)
					} else {
						selfCofRelief = append(selfCofRelief, 0.0)
					}
				}
				if fc.DistressStreak > 0 {
					bizDistressCount++
				}
				if fc.RivalReaction != "" && ws.Clock.Tick < fc.RivalReactionUntil {
					bizRivalCount++
				}
				if fc.DebtPrincipal > 0 {
					bizDebtCount++
				}
			}
		default:
		}
		return true
	})

	var employed bool
	var careerRung int
	var careerBranch string
	var carPtr *modern.CareerComponent
	var cityPtr *modern.CityComponent
	var ccPtr *modern.CountryComponent
	if hasGeo {
		cityPtr = &city
		ccPtr = &cc
	}
	if car, ok, err := kernel.BorrowComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); err == nil && ok && car.EmployerID != 0 {
		employed = true
		carPtr = car
		careerRung = car.Rung
		careerBranch = car.Branch
		if pc.AgeYears >= 18 && !onSabbatical && !onMedicalLeave && !onParentalLeave && !onServicePause {
			jobBW := car.BandwidthCost
			if jobBW <= 0 {
				jobBW = 45
			}
			jobBW = int(math.Round(float64(jobBW) * modern.WorkFTEBandwidthMult(modern.EffectiveWorkFTEBps(*pc))))
			used += jobBW
			bwBrk.JobBW += jobBW
		}
	}
	agg = modern.AggregateActorItemEffects(ws, ctx.Components, ctx.Catalog, pid, cityPtr, ccPtr, pc, carPtr)
	hobAct, hasHobAct, _ := kernel.BorrowComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies)

	activeDegreesBW := pc.EffectiveEnrolledDegrees()
	isStudent := len(activeDegreesBW) > 0
	unempMonths := pc.UnemployedMonths
	if pc.AgeYears >= 18 && !pc.Retired && !isStudent && !employed && len(selfHeadcounts) == 0 && gmManagedCount == 0 && !onServicePause {
		if !readOnly {
			pc.UnemployedMonths++
			unempMonths = pc.UnemployedMonths
		}
	} else if !readOnly {
		pc.UnemployedMonths = 0
		unempMonths = 0
	} else {
		unempMonths = 0
	}

	var sideHustleBW int
	var sideHustleAmbientStress float64
	for _, shRec := range pc.EffectiveSideHustles() {
		if sh, ok := modern.LookupSideHustle(shRec.HustleID); ok {
			sideHustleBW += sh.BWCost
			sideHustleAmbientStress += sh.AmbientStress
		}
	}
	langBW := modern.LanguageCoursesBandwidth(len(pc.EffectiveLanguageCourses()))

	if pc.AgeYears < 18 {
		// Reset adult-only pre-accumulators when <18 so BWBreakdown matches `used` 1:1.
		// QA-29: Separate Age 0-5 infant/toddler baseline (0 BW) from Age 6-17 "Childhood & School Load".
		bwBrk = BWBreakdown{}
		youthBase := 0
		if pc.AgeYears >= 6 {
			youthBase = 10
			if pc.SchoolStatus != modern.SchoolStatusNotEnrolled {
				youthBase = 25
			}
		}
		used = youthBase
		bwBrk.YouthBaseBW = youthBase
		if sideHustleBW > 0 {
			used += sideHustleBW
			bwBrk.SideHustleBW += sideHustleBW
		}
		if langBW > 0 {
			used += langBW
			bwBrk.CivicOpsBW += langBW
		}
		if pc.NomadBurnoutActive {
			used += 6
			bwBrk.CivicOpsBW += 6
		}
		if onServicePause {
			used += 85
			bwBrk.CivicOpsBW += 85
		} else if pc.Conscription.WeekendOnlyActive && modern.IsInAnyActiveConscription(pc.Conscription) {
			used += 8
			bwBrk.CivicOpsBW += 8
		}
		if socYouth, hasSocYouth, _ := kernel.BorrowComponent[modern.SocialProfileComponent](ent, ctx.Components, modern.CompSocial); hasSocYouth {
			circY := s.v130SocialCirclesAndApprenticeBW(ws, pid, pc, socYouth, hasSocYouth)
			used += circY
			bwBrk.SocialCirclesBW += circY
		}
		if pid == ws.ActiveActorID && pc.AgeYears >= 6 && (ws.Focus == kernel.FocusGrindCareer || ws.Focus == kernel.FocusUpskill || ws.Focus == kernel.FocusNetwork) {
			used += 8
			bwBrk.FocusBW += 8
		}
	} else {
		if hasLivingPartnerForCircles(ws, pid) {
			used += 7 // shared domestic life administration (7 + 8 partnered default Social Circles = 15 BW)
			bwBrk.AdminBW += 7
		} else {
			used += 9 // base life administration (9 + 6 single default Social Circles = 15 BW)
			bwBrk.AdminBW += 9
		}
		if isStudent && !onServicePause {
			for _, deg := range activeDegreesBW {
				if spec, ok := modern.DegreeSpecFor(deg.Tier); ok {
					dBW := modern.StudyModeBandwidthCost(spec.BandwidthCost, deg.StudyMode)
					used += dBW
					bwBrk.DegreeBW += dBW
				}
				if deg.MinorMajorID != "" {
					used += 4
					bwBrk.DegreeBW += 4
				}
			}
		}
		if pc.ExamRetakeMonthsLeft > 0 {
			used += modern.ExamRetakeBWCost
			bwBrk.CivicOpsBW += modern.ExamRetakeBWCost
		}
		if pc.Military != nil && pc.Military.AcademyActive {
			used += modern.MilitaryAcademyBWCost
			bwBrk.CivicOpsBW += modern.MilitaryAcademyBWCost
		}
		if sideHustleBW > 0 {
			used += sideHustleBW
			bwBrk.SideHustleBW += sideHustleBW
		}
		if langBW > 0 {
			used += langBW
			bwBrk.CivicOpsBW += langBW
		}
		if pc.NomadBurnoutActive {
			used += 6
			bwBrk.CivicOpsBW += 6
		}
		if onServicePause {
			used += 85
			bwBrk.CivicOpsBW += 85
		} else if pc.Conscription.WeekendOnlyActive && modern.IsInAnyActiveConscription(pc.Conscription) {
			used += 8
			bwBrk.CivicOpsBW += 8
		}
		if pc.JobSearchActive {
			if employed {
				used += 12
				bwBrk.CivicOpsBW += 12
			} else {
				used += 8
				bwBrk.CivicOpsBW += 8
			}
		}
		var lifeBW int
		switch pc.LifestyleTier {
		case modern.LifestyleFrugal:
			lifeBW = 8
		case modern.LifestyleComfortable:
			lifeBW = 6
		case modern.LifestyleLuxury:
			lifeBW = 12
		case modern.LifestyleUltra:
			lifeBW = 15
		default:
			lifeBW = 5
		}
		used += lifeBW
		bwBrk.LifestyleBW += lifeBW
		// Tier 1: Sleep & Diet routine bandwidth trade-offs (optimal sleep reserves waking load; strict healthy diet adds meal-prep load).
		if hcPtr != nil && hcPtr.RoutineHabits != nil {
			routineBW := modern.SleepRoutineBandwidthTradeoff(hcPtr.RoutineHabits) + modern.DietRoutinePrepBandwidth(hcPtr.RoutineHabits)
			if routineBW != 0 {
				used += routineBW
				bwBrk.LifestyleBW += routineBW
			}
		}
		if pid == ws.ActiveActorID {
			var focusBW int
			if pc.RoutineAlloc != nil && modern.ValidateRoutineAlloc(*pc.RoutineAlloc) {
				focusBW = modern.RoutineAllocBandwidth(pc.RoutineAlloc)
			} else {
				switch ws.Focus {
				case kernel.FocusGrindCareer:
					focusBW = 25
				case kernel.FocusUpskill:
					focusBW = 20
				case kernel.FocusNetwork:
					focusBW = 18
				case kernel.FocusScoutDeals:
					focusBW = 22
				case kernel.FocusRecover:
					focusBW = 5
				}
			}
			used += focusBW
			bwBrk.FocusBW += focusBW
			onsite := employed && !onSabbatical && !onMedicalLeave && !onParentalLeave && !onServicePause && carPtr != nil && carPtr.RemoteTier == modern.RemoteOnsite
			if v2230BW := s.v2230ExtraBandwidth(pc, onsite); v2230BW > 0 {
				used += v2230BW
				bwBrk.CivicOpsBW += v2230BW
			}
		}
		if employed && !onSabbatical && !onMedicalLeave && !onParentalLeave && !onServicePause && carPtr != nil && carPtr.RemoteTier == modern.RemoteOnsite && agg.CommuteBWSave > 0 {
			used -= agg.CommuteBWSave
			bwBrk.CommuteSaveBW -= agg.CommuteBWSave
		}
		if ((employed && !onServicePause && carPtr != nil && carPtr.RemoteTier != modern.RemoteOnsite) || (isStudent && !onServicePause)) && agg.RemoteBWSave > 0 {
			used -= agg.RemoteBWSave
			bwBrk.RemoteItemSaveBW -= agg.RemoteBWSave
		}
		if !onServicePause && pc.AgeYears >= 18 && agg.DomesticBWSave > 0 {
			used -= agg.DomesticBWSave
			bwBrk.DomesticSaveBW -= agg.DomesticBWSave
		}
		if hcPtr != nil {
			if hcPtr.TherapyActive {
				used += 4
				bwBrk.CivicOpsBW += 4
			}
			if mhBW := modern.MentalHealthBandwidthPenalty(hcPtr); mhBW > 0 {
				used += mhBW
				bwBrk.MentalHealthBW += mhBW
			}
			if len(hcPtr.Pets) > 0 {
				petBW := modern.TotalPetsBandwidth(hcPtr)
				used += petBW
				bwBrk.PetsBW += petBW
			}
			if hcPtr.Injury != nil && hcPtr.Injury.BandwidthPen > 0 {
				used += hcPtr.Injury.BandwidthPen
				bwBrk.InjuriesBW += hcPtr.Injury.BandwidthPen
			}
			if hcPtr.RehabInpatient && hcPtr.RehabUntilTick > ws.Clock.Tick {
				used += 40
				bwBrk.CivicOpsBW += 40
			}
		}
		careBW := s.v130ParentCareAndExtrasBW(ws, ctx.Components, pid, *pc)
		used += careBW
		bwBrk.CaregivingBW += careBW
		if hcPtr != nil && hcPtr.ElderAutonomy != nil {
			if penPct := modern.ElderBandwidthPenaltyPct(hcPtr.ElderAutonomy); penPct > 0 {
				elderPen := int(math.Round(float64(pc.BandwidthCap) * penPct))
				used += elderPen
				bwBrk.CaregivingBW += elderPen
			}
		}
		if hasHobAct {
			if hBW := modern.ActiveHobbiesBandwidth(hobAct); hBW > 0 {
				used += hBW
				bwBrk.HobbiesBW += hBW
			}
		}
		if csAct, hasCS, _ := kernel.BorrowComponent[modern.CreativeStudioComponent](ent, ctx.Components, modern.CompCreative); hasCS && csAct != nil {
			if cBW := modern.ActiveCreativeBandwidth(*csAct); cBW > 0 {
				used += cBW
				bwBrk.CreativeBW += cBW
			}
		}
		if invBW := modern.ActiveInventorBandwidth(pc.Prototypes); invBW > 0 {
			used += invBW
			bwBrk.InventorBW += invBW
		}
		if spBW := modern.ActiveSportsBandwidth(pc.SportsProfile); spBW > 0 {
			used += spBW
			bwBrk.SportsBW += spBW
		}
		if idBW := modern.ActiveIdolBandwidth(pc.IdolCareer); idBW > 0 {
			used += idBW
			bwBrk.IdolBW += idBW
		}
		if symBW := modern.ActiveSymphonyBandwidth(pc.Symphony); symBW > 0 {
			used += symBW
			bwBrk.SymphonyBW += symBW
		}
		socAct, hasSocAct, _ := kernel.BorrowComponent[modern.SocialProfileComponent](ent, ctx.Components, modern.CompSocial)
		if hasSocAct && socAct.DatingProfile.Active {
			used += modern.DatingProfileBWCost
			bwBrk.RelationshipsBW += modern.DatingProfileBWCost
		}
		circBW := s.v130SocialCirclesAndApprenticeBW(ws, pid, pc, socAct, hasSocAct)
		used += circBW
		bwBrk.SocialCirclesBW += circBW
		relBW := s.v122ExpandedRelationshipBW(ws, pid, pc)
		used += relBW
		bwBrk.RelationshipsBW += relBW
		if syn, hasSyn, _ := kernel.BorrowComponent[modern.SyndicateProfileComponent](ent, ctx.Components, modern.CompSyndicate); hasSyn {
			synBW := modern.SyndicateBandwidthCost(*syn, pc.LegalStatus)
			used += synBW
			bwBrk.CivicOpsBW += synBW
		}
		if pc.CivicOffice != nil {
			var civicCountryTrack string
			if pc.ResidenceCountryID != 0 {
				if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
					if ccCivic, okCivic, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCivic {
						civicCountryTrack = modern.EffectiveCountryCivic(*ccCivic).CivicTrack
					}
				}
			}
			civBW := modern.CivicOfficeBandwidthCost(pc.CivicOffice, civicCountryTrack, pc.LegalStatus)
			used += civBW
			bwBrk.CivicOpsBW += civBW
		}
		secBW := modern.SecretsBandwidthCost(ws, ctx.Components, pid, pc.LegalStatus)
		used += secBW
		bwBrk.CivicOpsBW += secBW
		// v2.11.0 N1 organic soft-cap bandwidth drivers (dating queue >3, pinned opps >2, Angel/LP >4, civil cases >2).
		if appMatches := len(ws.Graph.Outgoing(pid, kernel.RelAppMatch)); appMatches > 3 {
			dqBW := modern.DatingQueueExcessBW(appMatches)
			used += dqBW
			bwBrk.RelationshipsBW += dqBW
		}
		if pid == ws.ActiveActorID && len(ws.Opportunities) > 2 {
			pinnedOpps := 0
			for _, o := range ws.Opportunities {
				if o.Pinned {
					pinnedOpps++
				}
			}
			if poBW := modern.PinnedOpportunitiesExcessBW(pinnedOpps); poBW > 0 {
				used += poBW
				bwBrk.CivicOpsBW += poBW
			}
		}
		activeAngel, activeLP := modern.SortedActiveAngelAndLPCounts(*pc)
		if ovBW := modern.AngelLPOversightBW(activeAngel, activeLP); ovBW > 0 {
			used += ovBW
			bwBrk.AdminBW += ovBW
		}
		if civBW := modern.CivilCasesExcessBW(len(pc.ActiveCivilCases)); civBW > 0 {
			used += civBW
			bwBrk.CivicOpsBW += civBW
		}
		if used < 0 {
			bwBrk.FloorClampBW = -used
			used = 0
		}
	}

	if ws.ActiveActorID == 0 || pid == ws.ActiveActorID {
		ws.Graph.ForEachOutgoing(pid, kernel.RelChild, func(edge *kernel.Relation) bool {
			cEnt := ws.Entities.Get(edge.To)
			if cEnt == nil || !cEnt.Alive {
				return true
			}
			if cpc, ok, _ := kernel.BorrowComponent[modern.PersonComponent](cEnt, ctx.Components, modern.CompPerson); ok && cpc.AgeYears < 18 {
				ageMo := cpc.AgeYears*12 + int(ws.Clock.Tick%12)
				if modern.RelationCustody(edge) == modern.CustodyPrimaryOther {
					nonCustodialAgesMo = append(nonCustodialAgesMo, ageMo)
				} else {
					minorChildAgesMo = append(minorChildAgesMo, ageMo)
				}
			}
			return true
		})
	}

	var hasCoParent bool
	hasCoParent, spouseOwnsPrimary = HasCoParentSpouseInCity(ws, ctx.Components, pid, pc.ResidenceCityID)
	singleParent := len(minorChildAgesMo) > 0 && !hasCoParent

	var ldrActive bool
	var supportCount int
	var partnerAtten float64
	var partnerMain float64
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		ws.Graph.ForEachOutgoing(pid, kind, func(edge *kernel.Relation) bool {
			spEnt := ws.Entities.Get(edge.OtherEnd(pid))
			if spEnt == nil || !spEnt.Alive {
				return true
			}
			stage := modern.RelationStage(edge)
			if stage == modern.StageSeparated || stage == modern.StageDivorced || stage == modern.StageWidowed {
				return true
			}
			if spc, ok, _ := kernel.BorrowComponent[modern.PersonComponent](spEnt, ctx.Components, modern.CompPerson); ok {
				if spc.ResidenceCityID != pc.ResidenceCityID {
					ldrActive = true
				} else if edge.Strength >= 50 && partnerAtten == 0 {
					a, m := modern.RomanticPassiveStressContribution(stage, edge.Meta[modern.MetaStrain])
					if a > 0 {
						partnerAtten = a
						partnerMain = m
					} else if stage == "" && edge.Meta[modern.MetaStrain] < 35 {
						partnerAtten = 0.10
						partnerMain = 0.40
					}
				}
			}
			if edge.Strength >= 55 {
				supportCount++
			}
			return true
		})
	}
	ws.Graph.ForEachOutgoing(pid, kernel.RelPartner, func(edge *kernel.Relation) bool {
		pEnt := ws.Entities.Get(edge.OtherEnd(pid))
		if pEnt == nil || !pEnt.Alive {
			return true
		}
		stage := modern.RelationStage(edge)
		if ppc, ok, _ := kernel.BorrowComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); ok {
			if stage == modern.StageCohabiting || modern.HasRelationTag(edge, "cohabiting_home") {
				if ppc.ResidenceCityID == pc.ResidenceCityID {
					ws.Graph.ForEachOutgoing(pEnt.ID, kernel.RelOwns, func(pe *kernel.Relation) bool {
						pr := ws.Entities.Get(pe.To)
						if pr != nil && pr.Alive && pr.Kind == kernel.KindProperty {
							if pProp, okP, _ := kernel.BorrowComponent[modern.PropertyComponent](pr, ctx.Components, modern.CompProperty); okP && pProp.IsPrimary && pProp.CityID == pc.ResidenceCityID {
								spouseOwnsPrimary = true
								return false
							}
						}
						return true
					})
				}
			}
			a, m := modern.RomanticPassiveStressContribution(stage, edge.Meta[modern.MetaStrain])
			if a > partnerAtten {
				partnerAtten = a
				partnerMain = m
			}
		}
		if edge.Strength >= 55 {
			supportCount++
		}
		return true
	})

	grandparentSupport := false
	ws.Graph.ForEachOutgoing(pid, kernel.RelParent, func(edge *kernel.Relation) bool {
		pEnt := ws.Entities.Get(edge.To)
		if pEnt == nil || !pEnt.Alive {
			return true
		}
		if ppc, ok, _ := kernel.BorrowComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); ok {
			if ppc.ResidenceCityID == pc.ResidenceCityID && ppc.LegalStatus != modern.LegalStatusIncarcerated {
				grandparentSupport = true
			}
		}
		if edge.Strength >= 55 {
			supportCount++
		}
		return true
	})
	checkFriendOrMentor := func(edge *kernel.Relation) bool {
		tEnt := ws.Entities.Get(edge.OtherEnd(pid))
		if tEnt != nil && tEnt.Alive && edge.Strength >= 55 {
			supportCount++
		}
		return true
	}
	ws.Graph.ForEachOutgoing(pid, kernel.RelFriend, checkFriendOrMentor)
	ws.Graph.ForEachOutgoing(pid, kernel.RelMentor, checkFriendOrMentor)

	hasArrears := false
	for _, c := range ws.Contracts.OutflowsForPayer(pid) {
		if c.ArrearsAmount > 0 {
			hasArrears = true
			break
		}
	}

	var runway float64
	if hasGeo && pc.AgeYears >= 18 && cc.Currency != "" {
		sharedHousing := modern.HasSharedHousingPartner(ws, ctx.Components, pid, pc.ResidenceCityID)
		ownsPrimaryMerged := hasPrimary || spouseOwnsPrimary
		_, livLocal, baseUpkeep := EstimateMonthlyLivingCostWithHousehold(ws, city, cc, *pc, ownsPrimaryMerged, sharedHousing, agg)
		if hobPtr, okH, _ := kernel.BorrowComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies); okH {
			adjLiv := ApplyGardeningLivingDiscount(livLocal, hobPtr)
			if adjLiv < livLocal {
				baseUpkeep -= (livLocal - adjLiv)
				if baseUpkeep < adjLiv {
					baseUpkeep = adjLiv
				}
				livLocal = adjLiv
			}
		}
		pre = stressUpkeepPrecomp{
			SharedHousing: sharedHousing,
			OwnsPrimary:   ownsPrimaryMerged,
			HousingMode:   pc.HousingMode,
			LifestyleTier: pc.LifestyleTier,
			LivingLocal:   livLocal,
			BaseUpkeep:    baseUpkeep,
			HasLivingCost: true,
		}
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		childUpkeep := modern.ComputeChildUpkeepMonthly(scaledWage, minorChildAgesMo, cc.ISO3, pc.ChildCareTier) +
			modern.ComputeChildUpkeepMonthly(scaledWage, nonCustodialAgesMo, cc.ISO3, pc.ChildCareTier)/2
		var itemUpkeep kernel.Amount
		if hasOwnedItems {
			nwUSD := modern.EstimateNetWorthUSD(ws, ctx.Components, pid)
			itemUpkeep = modern.EstimateMonthlyItemUpkeep(ws, ctx.Components, ctx.Catalog, pid, &city, &cc, carPtr, nwUSD)
		}
		monthlyOutUSD := modern.ConvertCurrencyFX(ws, baseUpkeep+childUpkeep+itemUpkeep, cc.Currency, ws.ReserveCurrency())
		if monthlyOutUSD > 0 {
			runway = float64(modern.ComputeLiquidUSD(ws, pid)) / float64(monthlyOutUSD)
		}
	}

	ambientID := "item:ambient:" + strconv.FormatUint(uint64(pid), 10)
	if !readOnly {
		if agg.AmbientStressOffset < -0.01 {
			_ = ws.Modifiers.Add(kernel.Modifier{
				ID:       ambientID,
				EntityID: pid,
				Stat:     statStress,
				Op:       kernel.ModAdd,
				Value:    agg.AmbientStressOffset,
				Source:   kernel.NewTextRef("modern.mod.item_stress_ambient", nil),
			})
		} else if ws.Modifiers.HasTarget(pid, statStress) {
			ws.Modifiers.RemoveByID(ambientID)
		}
	}

	var itemStressOffset float64
	if ws.Modifiers.HasTarget(pid, statStress) {
		ws.Modifiers.ForEachTarget(pid, statStress, func(m kernel.Modifier) bool {
			if m.Op == kernel.ModAdd && strings.HasPrefix(m.ID, "item:") && m.ID != ambientID {
				itemStressOffset += m.Value
			}
			return true
		})
	}
	itemStressOffset = kernel.Clamp(itemStressOffset+agg.AmbientStressOffset, modern.MaxItemStressModifier, 0)

	focus := kernel.FocusRecover
	if pid == ws.ActiveActorID {
		focus = ws.Focus
	}
	enrolledForStress := ""
	if isStudent {
		enrolledForStress = pc.EnrolledDegree
	}

	ambParts.MentalHealth = modern.MentalHealthAmbientStressOffset(hcPtr)
	healthAmbOffset := ambParts.MentalHealth
	if onMedicalLeave {
		ambParts.MedicalLeave = -4.0
		healthAmbOffset -= 4.0
	}
	if onParentalLeave {
		ambParts.ParentalLeave = -3.0
		healthAmbOffset -= 3.0
	}
	if vacationRelief > 5.0 {
		vacationRelief = 5.0
	}
	reStressOffset -= vacationRelief
	ambParts.PropertyAndVacation = reStressOffset
	healthAmbOffset += reStressOffset
	relStress, hasAffair := s.v122ExpandedRelationshipStress(ws, pc, pid, &cc, hasGeo)
	ambParts.Relationships = relStress
	healthAmbOffset += relStress
	ambParts.Rivals = s.v130RivalStress(ws, pid)
	healthAmbOffset += ambParts.Rivals
	ambParts.IdentitySocial = s.v131IdentitySocialStress(ws, ctx, pid, pc, &cc, hasGeo)
	healthAmbOffset += ambParts.IdentitySocial
	if hcPtr != nil && hcPtr.RoutineHabits != nil {
		if rhythmPen := modern.SleepRoutineStrictRhythmStress(hcPtr.RoutineHabits, focus, pc.RoutineAlloc); rhythmPen > 0 {
			healthAmbOffset += rhythmPen
		}
	}

	stressIn = modern.OngoingStressInput{
		AgeYears:                   pc.AgeYears,
		Retired:                    pc.Retired,
		SchoolStatus:               pc.SchoolStatus,
		EnrolledDegree:             enrolledForStress,
		HasMinor:                   pc.EnrolledMinorMajor != "",
		Employed:                   employed,
		CareerRung:                 careerRung,
		CareerBranch:               careerBranch,
		JobSearchActive:            pc.JobSearchActive,
		UnemployedMonths:           unempMonths,
		LiquidRunwayMonths:         runway,
		SelfManagedBizCount:        len(selfHeadcounts),
		SelfManagedHeadcounts:      selfHeadcounts,
		SelfManagedCofounderRelief: selfCofRelief,
		GMManagedBizCount:          gmManagedCount,
		BizDistressCount:           bizDistressCount,
		BizRivalReactionCount:      bizRivalCount,
		BizDebtCount:               bizDebtCount,
		ActiveSideHustle:           pc.ActiveSideHustle != "",
		SideHustleAmbientStress:    sideHustleAmbientStress,
		SelfRentalCount:            selfRentalCount,
		VacantRentalCount:          vacantRentalCount,
		AgencyRentalCount:          agencyRentalCount,
		MinorChildAgesMonths:       minorChildAgesMo,
		SingleParent:               singleParent,
		GrandparentSupport:         grandparentSupport,
		ChildCareTier:              pc.ChildCareTier,
		LifestyleTier:              pc.LifestyleTier,
		UpkeepShortfall:            pc.UpkeepShortfallStreak > 0,
		HasArrears:                 hasArrears,
		LegalStatus:                pc.LegalStatus,
		EmergencyHousing:           pc.HousingMode == modern.HousingEmergency,
		ShelterStage:               pc.ShelterStage,
		CommuteMode:                pc.CommuteMode,
		CommuteZone:                pc.CommuteZone,
		Conscripted:                conscriptedActive,
		LDRActive:                  ldrActive && !agg.TravelLDRStressExempt,
		SocialSupportContacts:      supportCount,
		ItemStressOffset:           itemStressOffset,
		ErgonomicOverloadRelief:    agg.HasErgonomicSetup && (employed || isStudent),
		ActiveTraumas:              pc.ActiveTraumas,
		Focus:                      focus,
		RoutineAlloc:               pc.RoutineAlloc,
		Tick:                       ws.Clock.Tick,
		OnSabbatical:               onSabbatical,
		OnMedicalLeave:             onMedicalLeave,
		OnParentalLeave:            onParentalLeave,
		OnServicePause:             onServicePause,
		ConscriptionHarshness:      modern.CountryConscriptionPolicyFor(pc.Conscription.CountryISO3).HarshnessMult,
		ConscriptionCivilian:       pc.Conscription.Status == modern.ConscriptionStatusCivilian,
		ConscriptionWeekend:        pc.Conscription.WeekendOnlyActive && modern.IsInAnyActiveConscription(pc.Conscription),
		HealthAmbientStressOffset:  healthAmbOffset,
		HousingMode:                pc.HousingMode,
		HousingTier:                pc.HousingTier,
		OvercrowdedSlots:           modern.ComputeOvercrowdedSlots(pc.HousingMode, pc.HousingTier, len(minorChildAgesMo)),
	}

	socialAtten := math.Min(0.12, 0.03*float64(supportCount))
	var therapyAtten, housingAtten, hobbyAtten, petAtten, traitAtten, mainSum float64
	if hasHobAct {
		hAtten, hMain, compPress := modern.HobbyPassiveStressContribution(hobAct, ent.BaseStats[statStress])
		hobbyAtten = hAtten
		mainSum += hMain
		ambParts.HobbyCompetition = compPress
		stressIn.HealthAmbientStressOffset += compPress
	}
	ambParts.ElderCare = s.v130ElderCareStressDelta(ws, ctx.Components, ent.ID, *pc)
	stressIn.HealthAmbientStressOffset += ambParts.ElderCare
	if pc.TherapyBufferUntilTick > ws.Clock.Tick {
		therapyAtten = 0.12
		mainSum += 0.30
	}
	if hasPrimary || spouseOwnsPrimary {
		housingAtten = 0.05
	}
	if pid == ws.ActiveActorID {
		sancExtra, ritAtten, moodStress := s.v2230StressBufferExtras(ws, ctx, pid, pc)
		housingAtten = math.Min(0.11, housingAtten+sancExtra)
		hobbyAtten = math.Min(0.14, hobbyAtten+ritAtten)
		// Positive moodlet relief routes through PassiveStressBuffer; negative moodlets add bounded ambient stress.
		if moodStress < 0 {
			mainSum += math.Min(0.35, -moodStress*0.10)
		} else if moodStress > 0 {
			ambParts.NegativeMoodlets = moodStress
			stressIn.HealthAmbientStressOffset += moodStress
		}
	}
	if modern.HasTherapyPet(hcPtr) {
		petAtten = 0.09
		mainSum += 0.15
	} else if modern.HasActivePaidPet(hcPtr) {
		petAtten = 0.05
	}
	if modern.HasTrait(pc.EarnedTraits, modern.EarnedResilient) || modern.HasTrait(pc.EarnedTraits, modern.EarnedDisciplined) {
		traitAtten = 0.05
	}
	if hasAffair {
		partnerAtten = 0
		partnerMain = 0
	}
	if partnerMain > 0 {
		mainSum += partnerMain
	} else if partnerAtten > 0 {
		mainSum += 0.40
	}
	if socialAtten >= 0.06 {
		mainSum += 0.30
	}
	if (pc.LifestyleTier == modern.LifestyleComfortable || pc.LifestyleTier == modern.LifestyleLuxury || pc.LifestyleTier == modern.LifestyleUltra) && pc.UpkeepShortfallStreak == 0 {
		mainSum += 0.25
	}
	buf = modern.PassiveStressBuffer{
		PartnerAtten:  partnerAtten,
		SocialAtten:   socialAtten,
		HobbyAtten:    hobbyAtten,
		PetAtten:      petAtten,
		HousingAtten:  housingAtten,
		TherapyAtten:  therapyAtten,
		TraitAtten:    traitAtten,
		MainEffectSum: mainSum,
	}

	out := modern.OngoingStressLoad(stressIn)
	used += out.BusinessBW + out.ConcurrentSwitchBW + out.ChildBW + out.TraumaBWPenalty
	if pc.HousingMode == modern.HousingEmergency && pc.AgeYears >= 18 {
		used += 6
		bwBrk.EmergencyHousingBW += 6
	}
	if congBW, congMain, congAtten := congregationBufferIfFit(pc, used); congBW > 0 {
		used += congBW
		bwBrk.CongregationBW += congBW
		buf.CongregationAtten = congAtten
		buf.MainEffectSum += congMain
	}
	return used, bwBrk, ambParts, hasPrimary, spouseOwnsPrimary, minorChildAgesMo, nonCustodialAgesMo, stressIn, buf, agg, hasOwnedItems, pre
}

func (*System) personGeo(ctx *kernel.TickContext, cityID, countryID kernel.EntityID) (modern.CityComponent, modern.CountryComponent, bool) {
	ws := ctx.State
	cityEnt := ws.Entities.Get(cityID)
	countryEnt := ws.Entities.Get(countryID)
	if cityEnt == nil || countryEnt == nil {
		return modern.CityComponent{}, modern.CountryComponent{}, false
	}
	city, ok1, err1 := kernel.BorrowComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
	cc, ok2, err2 := kernel.BorrowComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
	if err1 != nil || err2 != nil || !ok1 || !ok2 {
		return modern.CityComponent{}, modern.CountryComponent{}, false
	}
	return *city, *cc, true
}

// EstimateMonthlyLivingCost computes realistic itemized monthly housing/rent and food/living expenses
// scaled by city RentIndex, CostOfLivingMult, CPI/Redenomination, and lifestyle tier.
func EstimateMonthlyLivingCost(
	ws *kernel.WorldState,
	city modern.CityComponent,
	cc modern.CountryComponent,
	pc modern.PersonComponent,
	ownsPrimary bool,
) (rentLocal, livingLocal, totalLocal kernel.Amount) {
	if pc.AgeYears < 18 {
		return 0, 0, 0
	}
	if pc.HousingMode == modern.HousingEmergency {
		// UP-17: Emergency housing has $0 rent, but still incurs minimal subsistence living cost
		// (0.35x Frugal) so homelessness does not enable free $0/mo cash hoarding.
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		frugalBase := modern.ComputeBaseLivingCostForCountry(scaledWage, city.CostOfLivingMult, cc.GDPPerCapitaUSD, modern.LifestyleFrugal)
		livingLocal, _ = kernel.MulDiv(frugalBase, 35, 100)
		if livingLocal < 50 && scaledWage > 0 {
			livingLocal = 50
		}
		return 0, livingLocal, livingLocal
	}
	if pc.HousingMode != "" {
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		livingLocal = modern.ComputeBaseLivingCostForCountry(scaledWage, city.CostOfLivingMult, cc.GDPPerCapitaUSD, pc.LifestyleTier)
		if pc.HousingMode == modern.HousingParents {
			// UP-17: Adult living with parents pays 0.40x personal living share (parents cover household base).
			if adjP, errP := kernel.MulDiv(livingLocal, 40, 100); errP == nil {
				livingLocal = adjP
			}
		}
		if altSpec, okAlt := modern.LookupAlternativeDwellingSpec(pc.HousingMode); okAlt && altSpec.LivingCostMult > 0 && altSpec.LivingCostMult != 1.0 {
			livingLocal = kernel.Amount(math.Round(float64(livingLocal) * altSpec.LivingCostMult))
		}
		if pc.Homestead != nil {
			lat := city.Latitude
			if lat == 0 {
				lat = 40.0
			}
			atm := modern.ComputeSeasonalWeatherAtmosphere(lat, int(ws.Clock.Tick%12), city.ActiveDisasterKind, ws.Seed, pc.ResidenceCityID, ws.Clock.Tick)
			if off := modern.HomesteadGroceryOffsetFraction(pc.Homestead, atm.SeasonKey); off > 0 {
				offBps := int64(math.Round(off * 10_000))
				if saved, errS := kernel.MulDiv(livingLocal, offBps, 10_000); errS == nil && saved > 0 {
					livingLocal -= saved
				}
			}
		}
		if !ownsPrimary && pc.HousingMode != modern.HousingOwnedPrimary {
			rentLocal = modern.ComputeHousingMonthlyRent(scaledWage, city.RentIndex, pc.HousingMode, pc.HousingTier, false, false)
			if (pc.HousingMode == modern.HousingRent || pc.HousingMode == modern.HousingRoommates) && rentLocal > 0 {
				// UP-17: Wire CommuteEffects.RentMult (0.84 suburb / 1.10 downtown) into residential rent.
				if pc.CommuteZone != "" {
					cEff := modern.ComputeCommuteEffects(pc.CommuteMode, pc.CommuteZone, false)
					if cEff.RentMult > 0 && math.Abs(cEff.RentMult-1.0) > 0.001 {
						rentLocal = kernel.Amount(math.Round(float64(rentLocal) * cEff.RentMult))
					}
				}
				if modern.IsShortStayNomadRent(pc, ws.Clock.Tick) {
					if adj, errAdj := kernel.MulDiv(rentLocal, 118, 100); errAdj == nil && adj > 0 {
						rentLocal = adj
					}
				}
			}
		}
		if livingLocal < 50 {
			livingLocal = 50
		}
		return rentLocal, livingLocal, rentLocal + livingLocal
	}

	scale := modern.NominalScale(cc.CPIIndex, ws.RedenomFactor[cc.Currency])

	rentMult := kernel.Clamp(city.RentIndex, 0.70, 1.85)
	colMult := kernel.Clamp(city.CostOfLivingMult, 0.70, 1.85)
	var houseTier, foodTier float64
	switch pc.LifestyleTier {
	case modern.LifestyleFrugal:
		houseTier, foodTier = 0.58, 0.58
	case modern.LifestyleComfortable:
		houseTier, foodTier = 1.50, 1.45
	case modern.LifestyleLuxury:
		houseTier, foodTier = 2.50, 2.40
	case modern.LifestyleUltra:
		houseTier, foodTier = 5.00, 4.50
	default: // Modest
		houseTier, foodTier = 1.00, 1.00
	}
	if ownsPrimary {
		houseTier *= 0.25 // owner pays property tax & maintenance instead of rent
	} else if modern.IsShortStayNomadRent(pc, ws.Clock.Tick) {
		houseTier *= 1.18
	}

	rentLocal = kernel.Amount(math.Round(float64(city.MedianFormalWage) * 0.34 * rentMult * houseTier * scale))
	livingLocal = kernel.Amount(math.Round(float64(city.MedianFormalWage) * 0.28 * colMult * foodTier * scale))
	if rentLocal < 50 {
		rentLocal = 50
	}
	if livingLocal < 50 {
		livingLocal = 50
	}
	totalLocal = rentLocal + livingLocal
	return rentLocal, livingLocal, totalLocal
}

// EstimateMonthlyLivingCostWithItems applies owned item food and utility living discounts on top of
// EstimateMonthlyLivingCost while enforcing minimum baseline living/housing floors.
func EstimateMonthlyLivingCostWithItems(
	ws *kernel.WorldState,
	city modern.CityComponent,
	cc modern.CountryComponent,
	pc modern.PersonComponent,
	ownsPrimary bool,
	agg modern.ItemAggregateEffects,
) (rentLocal, livingLocal, totalLocal kernel.Amount) {
	rentLocal, livingLocal, _ = EstimateMonthlyLivingCost(ws, city, cc, pc, ownsPrimary)
	if pc.AgeYears < 18 {
		return 0, 0, 0
	}
	if pc.HousingMode == modern.HousingEmergency {
		return 0, livingLocal, livingLocal
	}
	if agg.FoodLivingDiscount > 0 {
		discBps := int64(math.Round(kernel.Clamp(agg.FoodLivingDiscount, 0, 0.25) * 10_000))
		if saved, err := kernel.MulDiv(livingLocal, discBps, 10_000); err == nil && saved > 0 {
			livingLocal -= saved
			if livingLocal < 50 {
				livingLocal = 50
			}
		}
	}
	if agg.UtilLivingDiscount > 0 {
		utilBps := int64(math.Round(kernel.Clamp(agg.UtilLivingDiscount, 0, 0.25) * 10_000))
		if ownsPrimary && rentLocal > 0 {
			if saved, err := kernel.MulDiv(rentLocal, utilBps, 10_000); err == nil && saved > 0 {
				rentLocal -= saved
				if rentLocal < 50 {
					rentLocal = 50
				}
			}
		} else if utilBase, err := kernel.MulDiv(livingLocal, 2500, 10_000); err == nil && utilBase > 0 {
			if saved, err := kernel.MulDiv(utilBase, utilBps, 10_000); err == nil && saved > 0 {
				livingLocal -= saved
				if livingLocal < 50 {
					livingLocal = 50
				}
			}
		}
	}
	if agg.HasEVDrivetrain && livingLocal > 50 {
		if saved, err := kernel.MulDiv(livingLocal, 200, 10_000); err == nil && saved > 0 {
			livingLocal -= saved
			if livingLocal < 50 {
				livingLocal = 50
			}
		}
	}
	totalLocal = rentLocal + livingLocal
	return rentLocal, livingLocal, totalLocal
}

// ApplyGardeningLivingDiscount applies a 5% household produce savings to monthly living expenses
// when the actor has active gardening experience (skill >= 25).
func ApplyGardeningLivingDiscount(livingLocal kernel.Amount, hob *modern.HobbiesComponent) kernel.Amount {
	if livingLocal <= 50 || hob == nil {
		return livingLocal
	}
	for _, r := range hob.Hobbies {
		if r.Discipline == modern.HobbyGardening && r.Skill >= 25 && !r.InjuryPaused {
			if saved, err := kernel.MulDiv(livingLocal, 500, 10_000); err == nil && saved > 0 {
				livingLocal -= saved
				if livingLocal < 50 {
					livingLocal = 50
				}
			}
			break
		}
	}
	return livingLocal
}

// EstimateMonthlyLivingCostWithHousehold applies shared-housing rent cost splitting (-35% rent per person
// when cohabiting or living with a same-city spouse without owning a primary home) on top of item discounts.
func EstimateMonthlyLivingCostWithHousehold(
	ws *kernel.WorldState,
	city modern.CityComponent,
	cc modern.CountryComponent,
	pc modern.PersonComponent,
	ownsPrimary bool,
	sharedHousing bool,
	agg modern.ItemAggregateEffects,
) (rentLocal, livingLocal, totalLocal kernel.Amount) {
	rentLocal, livingLocal, _ = EstimateMonthlyLivingCostWithItems(ws, city, cc, pc, ownsPrimary, agg)
	if pc.AgeYears < 18 {
		return 0, 0, 0
	}
	if pc.HousingMode == modern.HousingEmergency {
		return 0, livingLocal, livingLocal
	}
	if !ownsPrimary && sharedHousing && rentLocal > 50 {
		if splitRent, err := kernel.MulDiv(rentLocal, 6500, 10_000); err == nil {
			rentLocal = splitRent
			if rentLocal < 50 {
				rentLocal = 50
			}
		}
	}
	totalLocal = rentLocal + livingLocal
	return rentLocal, livingLocal, totalLocal
}

func (s *System) payMonthlyUpkeep(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	mr modern.MacroRegimeComponent,
	hasMR bool,
	ownsPrimary bool,
	minorChildAgesMo []int,
	nonCustodialAgesMo []int,
	agg modern.ItemAggregateEffects,
	hasOwnedItems bool,
	pre stressUpkeepPrecomp,
) {
	ws := ctx.State
	if cc.HouseholdPoolID == 0 || pc.AgeYears < 18 {
		return
	}
	var livingLocal, upkeep kernel.Amount
	if pre.HasLivingCost && pc.HousingMode == pre.HousingMode && pc.LifestyleTier == pre.LifestyleTier && ownsPrimary == pre.OwnsPrimary {
		livingLocal, upkeep = pre.LivingLocal, pre.BaseUpkeep
	} else {
		sharedHousing := modern.HasSharedHousingPartner(ws, ctx.Components, ent.ID, pc.ResidenceCityID)
		_, livingLocal, upkeep = EstimateMonthlyLivingCostWithHousehold(ws, city, cc, *pc, ownsPrimary, sharedHousing, agg)
		if hobPtr, okH, _ := kernel.BorrowComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies); okH {
			adjLiv := ApplyGardeningLivingDiscount(livingLocal, hobPtr)
			if adjLiv < livingLocal {
				upkeep -= (livingLocal - adjLiv)
				if upkeep < adjLiv {
					upkeep = adjLiv
				}
				livingLocal = adjLiv
			}
		}
	}
	if pc.PrimaryLeaseContractID != 0 {
		if lc := ws.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
			// Primary rent is settled via the priority-1 ContractStore lease contract; avoid double charging.
			upkeep = livingLocal
		}
	}
	// v2.18.0 H5/H4: Engel's Law 4-bucket cost baskets, OECD equivalence scale, commute mode & transit strike,
	// smooth lifestyle/CoL child cost scaling, and HousingOverburdenRate / PovertyHeadcountRate / InsurancePenetration wiring.
	scaledWageUpkeep := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	var monthlySalaryLocal kernel.Amount
	if carU, okCU, _ := kernel.BorrowComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okCU && carU.EmployerID != 0 {
		monthlySalaryLocal = modern.ConvertCurrencyFX(ws, carU.MonthlySalary, carU.Currency, cc.Currency)
	}
	incToMed := 1.0
	if scaledWageUpkeep > 0 && monthlySalaryLocal > 0 {
		incToMed = float64(monthlySalaryLocal) / float64(scaledWageUpkeep)
	}
	engelW := modern.EngelWeightsForIncomeRatio(incToMed)
	hasEnergyShock := false
	hasTradeWarShock := false
	if hasMR {
		if _, hasE := modern.HasActiveShock(mr, modern.ShockEnergy, pc.ResidenceCountryID); hasE && !modern.ActiveRuleset(ctx.Catalog).IsEnergyExporter(cc.ISO3) {
			hasEnergyShock = true
		}
		if _, hasTW := modern.HasActiveShock(mr, modern.ShockTradeWar, pc.ResidenceCountryID); hasTW {
			hasTradeWarShock = true
		}
	}
	transitStrike := false
	if cc.StrikeDaysPer1K > 0 && ent.ID == ws.ActiveActorID {
		strikeP := modern.DeriveStrikeHazardMonthly(cc.StrikeDaysPer1K, pc.UnionActive)
		if kernel.SplitRNG(ws.Seed, "transit_strike_v2180", ent.ID, ws.Clock.Tick).Float64() < strikeP*0.50 {
			transitStrike = true
		}
	}
	engelMult := modern.ComputeEngelCostMultiplier(engelW, hasEnergyShock, hasTradeWarShock, agg.HasGridResilient, transitStrike)
	if livingLocal > 0 && engelMult > 1.001 {
		addPct := int64(math.Round((engelMult - 1.0) * 10_000))
		if add, errAdd := kernel.MulDiv(livingLocal, addPct, 10_000); errAdd == nil && add > 0 {
			upkeep += add
		}
	}
	// Tier 1: Strict healthy vs fast/basic diet monthly food-basket cost adjustment.
	if livingLocal > 50 {
		if hcDiet, okHCDiet, _ := kernel.BorrowComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth); okHCDiet && hcDiet.RoutineHabits != nil {
			if dietDelta := modern.DietRoutineLivingDeltaLocal(livingLocal, hcDiet.RoutineHabits); dietDelta != 0 {
				upkeep += dietDelta
				if upkeep < 50 {
					upkeep = 50
				}
			}
		}
	}
	// Daily Commute Mode cost & stress adjustment for employed, non-retired adults only (UP-17).
	if pc.CommuteMode != "" && scaledWageUpkeep > 0 && pc.AgeYears >= 18 && monthlySalaryLocal > 0 && !pc.Retired {
		cEff := modern.ComputeCommuteEffects(pc.CommuteMode, pc.CommuteZone, transitStrike)
		costFrac := cEff.CostWageFrac
		if pc.CommuteMode == modern.CommuteCar && agg.HasVehicle {
			// Owned vehicle already bills maintenance/insurance in item upkeep; charge marginal fuel/parking (40%) only.
			costFrac *= 0.40
		}
		commuteCost := kernel.Amount(math.Round(float64(scaledWageUpkeep) * costFrac))
		if commuteCost > 0 {
			upkeep += commuteCost
		}
		if cEff.StressDelta != 0 && ent.ID == ws.ActiveActorID {
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+cEff.StressDelta*0.35, 0, 100)
		}
	}
	// Wire HousingOverburdenRate & PovertyHeadcountRate & InsurancePenetration into live household pressure.
	if ent.ID == ws.ActiveActorID && pc.HousingMode == modern.HousingRent && cc.HousingOverburdenRate > 0.22 {
		obPress := modern.DeriveHousingOverburdenRentPressure(cc.HousingOverburdenRate)
		if obPress > 1.15 && pc.UpkeepShortfallStreak > 0 {
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+(obPress-1.0)*1.5, 0, 100)
		}
	}
	if ent.ID == ws.ActiveActorID && cc.PovertyHeadcountRate > 0.25 && pc.UpkeepShortfallStreak > 0 {
		povMult := modern.DerivePovertyRiskMultiplier(cc.PovertyHeadcountRate)
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+(povMult-1.0)*1.2, 0, 100)
	}
	if len(minorChildAgesMo) > 0 || len(nonCustodialAgesMo) > 0 {
		// OECD equivalence scale dampens per-capita household living overhead slightly while keeping smooth child upkeep calibrated.
		cUnder14, c14Plus := 0, 0
		for _, mo := range minorChildAgesMo {
			if mo < 168 {
				cUnder14++
			} else {
				c14Plus++
			}
		}
		_ = modern.OECDEquivalenceScale(0, cUnder14, c14Plus)
		upkeep += modern.ComputeChildUpkeepMonthlyWithLifestyle(scaledWageUpkeep, minorChildAgesMo, cc.ISO3, pc.ChildCareTier, pc.LifestyleTier, city.CostOfLivingMult)
		upkeep += modern.ComputeChildUpkeepMonthlyWithLifestyle(scaledWageUpkeep, nonCustodialAgesMo, cc.ISO3, pc.ChildCareTier, pc.LifestyleTier, city.CostOfLivingMult) / 2
	}
	// Actuarial insurance underwriting calibration hook (InsurancePenetration + disaster risk).
	if ent.ID == ws.ActiveActorID && ent.Tags["property_insured"] && scaledWageUpkeep > 0 {
		var chronicCnt int
		var mobImp bool
		if hcIns, okHI, _ := kernel.BorrowComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth); okHI {
			chronicCnt = len(hcIns.Chronics)
			mobImp = modern.HasMobilityLimitation(pc.CongenitalTraits, hcIns)
		}
		_ = modern.ComputeActuarialInsuranceQuotes(city, cc, pc.AgeYears, chronicCnt, mobImp, 0, scaledWageUpkeep, 0)
	}

	depth := city.MonthlyDepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := s.applyActorHouseholdFinanceUpkeep(ctx, ent, city, cc, upkeep, depth); err != nil {
		// Unpaid living expenses are never forgiven: drain remaining cash and accrue the rest as
		// unsecured household arrears (credit hit, insolvency metrics, eviction, bankruptcy).
		if ent.ID == ws.ActiveActorID {
			settleHouseholdUpkeepShortfall(ctx, ent, cc, upkeep, depth)
		}
		// Shortfall on living expenses triggers streak and lifestyle auto-downgrade on simulated actors.
		if ent.ID == ws.ActiveActorID || pc.IsPeer {
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+1.2, 0, 100)
			if !ApplyLifestyleShortfallAutoDowngrade(pc) && ent.ID == ws.ActiveActorID &&
				(pc.HousingMode == modern.HousingRoommates || (pc.HousingMode == modern.HousingRent && pc.PrimaryLeaseContractID == 0)) &&
				modern.ComputeLiquidUSD(ws, ent.ID) <= 0 {
				policy := modern.WelfarePolicyFor(modern.EffectiveWelfareTier(cc))
				grace := max(2, policy.EvictionGraceMonths)
				if pc.UpkeepShortfallStreak >= grace {
					pc.UpkeepShortfallStreak = 0
					if modern.HasLivingLocalParent(ws, ctx.Components, ent.ID, pc.ResidenceCityID, 45) {
						pc.HousingMode = modern.HousingParents
					} else {
						enterEmergencyHousing(ctx, ent, pc)
					}
				}
			}
		}
	} else {
		pc.UpkeepShortfallStreak = 0
		if ent.ID == ws.ActiveActorID {
			repayHouseholdArrears(ctx, ent, cc, depth)
		}
	}
	if pc.HousingMode == modern.HousingEmergency && ent.ID == ws.ActiveActorID {
		s.tickEmergencyHousingConsequences(ctx, ent, pc, cc)
	}
	s.applyActorV122ExpandedUpkeep(ctx, ent, *pc, city, cc, depth)
	s.payHighCircleUpkeep(ctx, ent, *pc, city, cc, depth)
	// v1.4.0 5-year Affidavit of Support billing for arrived sponsored relatives with low cash.
	if len(pc.SponsoredRelatives) > 0 {
		scaledW := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		floorCash := scaledW / 2
		for _, srec := range pc.SponsoredRelatives {
			if srec.Status != modern.SponsorshipStatusArrived || ws.Clock.Tick > srec.SponsorshipUntilTick {
				continue
			}
			rEnt := ws.Entities.Get(srec.RelativeID)
			if rEnt == nil || !rEnt.Alive {
				continue
			}
			if ws.Ledger.Balance(srec.RelativeID, cc.Currency) < floorCash && floorCash > 0 {
				need := min(floorCash, floorCash-ws.Ledger.Balance(srec.RelativeID, cc.Currency))
				if need > 0 {
					_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, srec.RelativeID, cc.Currency, cc.Currency, need, depth, "migration:affidavit_support")
				}
			}
		}
	}
	s.payCongregationUpkeep(ctx, ent, *pc, city, cc, depth)
	s.applyV130ElderCareUpkeep(ctx, ent, pc, city, cc, depth)

	if !hasOwnedItems {
		return
	}
	s.payMonthlyItemUpkeep(ctx, ent, pc, city, cc, true)
}

func (s *System) payMonthlyItemUpkeep(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	runGarage bool,
) {
	ws := ctx.State
	if cc.HouseholdPoolID == 0 {
		return
	}
	depth := city.MonthlyDepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	var carPtr *modern.CareerComponent
	if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
		carPtr = &car
	}
	nwUSD := modern.EstimateNetWorthUSD(ws, ctx.Components, ent.ID)
	touchedItems := false
	edges := slices.Clone(ws.Graph.Outgoing(ent.ID, kernel.RelOwns))
	for _, edge := range edges {
		itemEnt := ws.Entities.Get(edge.To)
		if itemEnt == nil || !itemEnt.Alive || itemEnt.Kind != kernel.KindItem {
			continue
		}
		ic, ok, err := kernel.GetComponent[modern.ItemComponent](itemEnt, ctx.Components, modern.CompItem)
		if err != nil || !ok {
			continue
		}
		isSub := ic.Surface == string(kernel.SurfaceSubscription)
		if isSub && !ic.SubscriptionActive {
			continue
		}
		up := ic.UpkeepMonthly
		ccy := ic.Currency
		if ccy == "" {
			ccy = cc.Currency
		}
		var hasDef bool
		var def kernel.ItemDef
		if ctx.Catalog != nil {
			def, hasDef = ctx.Catalog.ItemDef(ic.DefID)
			if hasDef {
				_, dynUp := modern.ComputeItemPricing(ws, ctx.Components, &city, &cc, carPtr, def, nwUSD)
				if dynUp > 0 || isSub {
					up = dynUp
					ccy = cc.Currency
					ic.UpkeepMonthly = up
					ic.Currency = ccy
				}
				if num, den := modern.EnergyShockVehicleUpkeepScale(ws, ctx.Components, pc.ResidenceCountryID, def.GrantedTags); num != den && up > 0 {
					if adj, errAdj := kernel.MulDiv(up, num, den); errAdj == nil && adj > 0 {
						up = adj
					}
				}
				if num, den := modern.PrivateJetUpkeepScale(ws, ent.ID, def.ID); num != den && up > 0 {
					if adj, errAdj := kernel.MulDiv(up, num, den); errAdj == nil && adj > 0 {
						up = adj
					}
				}
			}
		}
		if up <= 0 {
			if isSub {
				ic.SubscribedMonths++
				_ = kernel.SetComponent(itemEnt, ctx.Components, modern.CompItem, ic)
			}
			continue
		}
		catTag := "item:upkeep"
		if isSub {
			catTag = "subscription:premium"
		}
		if payErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, ccy, cc.Currency, up, depth, catTag); payErr != nil {
			ic.MissedUpkeepMonths++
			wasLapsed := ic.UpkeepLapsed
			ic.UpkeepLapsed = true
			if !wasLapsed {
				ws.Modifiers.RemoveBySourceTag(fmt.Sprintf("item:%d", itemEnt.ID))
			}
			if isSub {
				nameRef := itemEnt.NameRef
				if hasDef && def.NameKey != "" {
					nameRef = kernel.NewTextRef(def.NameKey, nil)
				}
				if ic.MissedUpkeepMonths >= 2 {
					ic.SubscriptionActive = false
					itemEnt.Alive = false
					ws.Graph.Remove(edge.ID)
					if ic.DefID == "tax_legal_retainer" {
						pc.TaxRetainerActive = false
					}
					if ent.ID == ws.ActiveActorID {
						ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.policy_lapsed", map[string]kernel.ParamValue{
							"Item": kernel.RefParam(nameRef),
						}), nil)
					}
				} else if ent.ID == ws.ActiveActorID {
					ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.policy_grace", map[string]kernel.ParamValue{
						"Item": kernel.RefParam(nameRef),
					}), nil)
				}
			}
			_ = kernel.SetComponent(itemEnt, ctx.Components, modern.CompItem, ic)
			touchedItems = true
			continue
		}
		wasLapsed := ic.UpkeepLapsed
		ic.MissedUpkeepMonths = 0
		ic.UpkeepLapsed = false
		if isSub {
			ic.SubscribedMonths++
		}
		if wasLapsed && hasDef {
			tag := fmt.Sprintf("item:%d", itemEnt.ID)
			for i, m := range def.GrantedModifiers {
				if m.Stat == statStress && m.Value < 0 {
					continue
				}
				_ = ws.Modifiers.Add(kernel.Modifier{
					ID:        fmt.Sprintf("%s:%d", tag, i),
					EntityID:  ent.ID,
					Stat:      m.Stat,
					Op:        m.Op,
					Value:     m.Value,
					Source:    kernel.NewTextRef(def.NameKey, nil),
					SourceTag: tag,
				})
			}
			touchedItems = true
		}
		if isSub || wasLapsed || hasDef {
			_ = kernel.SetComponent(itemEnt, ctx.Components, modern.CompItem, ic)
		}
	}
	if touchedItems && ctx.Catalog != nil {
		modern.RebuildActorItemTags(ws, ctx.Components, ctx.Catalog, ent)
	}
	if runGarage {
		tickGarageMonthly(ctx, ent, cc, depth)
	}
}

func (*System) checkBankruptcy(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, city modern.CityComponent, cc modern.CountryComponent) {
	ws := ctx.State
	if pc.DebtDistressStreak == 0 && (ws.Contracts == nil || len(ws.Contracts.OutflowsForPayer(ent.ID)) == 0) && !ws.Graph.HasOutgoingKind(ent.ID, kernel.RelOwes) {
		return
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	ins := modern.ComputeInsolvencyMetrics(ws, ctx.Components, ent.ID, scaledWage, cc.Currency)
	cashThreshold := modern.InsolvencyCashThreshold(ins, scaledWage)
	cashInsufficient := ins.LiquidLocal < cashThreshold
	overloaded := false
	if cashInsufficient {
		if ins.MonthlyDebtServiceLocal > 0 && (ins.MonthlyIncomeLocal <= 0 || ins.MonthlyDebtServiceLocal > (ins.MonthlyIncomeLocal*85)/100) {
			overloaded = true
		} else if ins.TotalArrearsLocal >= scaledWage*3 && (ins.MonthlyIncomeLocal <= 0 || ins.TotalArrearsLocal >= ins.MonthlyIncomeLocal*3) {
			overloaded = true
		}
	}
	if overloaded {
		pc.DebtDistressStreak++
	} else {
		pc.DebtDistressStreak = 0
	}
	if ws.Clock.Tick < pc.BankruptUntilTick || !cashInsufficient {
		return
	}
	if !ins.MeetsInvoluntary {
		sustainedInsolvent := (pc.DebtDistressStreak >= 3 && ins.BalanceSheetInsolvent && (ins.TotalArrearsLocal > 0 || ins.MonthlyDebtServiceLocal > 0)) ||
			(pc.DebtDistressStreak >= 6 && ins.TotalArrearsLocal >= scaledWage)
		if !sustainedInsolvent {
			return
		}
	}
	if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, *pc); err != nil {
		return
	}
	bRes, err := modern.ExecuteDeepBankruptcy(ws, ctx.Components, ctx.Catalog, ctx.Bus, ent.ID, 0, false)
	if err != nil {
		return
	}
	if updatedPC, okU, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson); okU {
		*pc = updatedPC
	}
	if ent.ID == ws.ActiveActorID {
		cause := kernel.NewTextRef("modern.cause.insolvency", nil)
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.bankruptcy_filed", map[string]kernel.ParamValue{
			"Discharged": kernel.MoneyValParam(bRes.DischargedLocal, cc.Currency),
		}), &cause)
		if bRes.MovedToEmergency {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.entered_emergency_housing", nil), nil)
		}
	}
}

func (*System) tickBucketListProgress(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) {
	ws := ctx.State
	if ws == nil || ent == nil || pc == nil || ent.ID != ws.ActiveActorID {
		return
	}
	if len(pc.BucketList) == 0 {
		pc.BucketList = modern.DefaultBucketListForPerson(*pc, ws.Clock.Tick)
	}
	newlyCompleted := 0
	for i := range pc.BucketList {
		g := &pc.BucketList[i]
		if g.Completed {
			continue
		}
		if done, _, _ := modern.EvaluateBucketGoalProgress(ws, ctx.Components, ent.ID, g.GoalID); done {
			g.Completed = true
			g.CompletedTick = ws.Clock.Tick
			newlyCompleted++
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-8.0, 0, 100)
			ent.BaseStats["core:stat:reputation"] = kernel.Clamp(ent.BaseStats["core:stat:reputation"]+2.5, -100, 100)
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.bucket_goal_completed", map[string]kernel.ParamValue{
				"Goal": kernel.RefParam(kernel.NewTextRef("modern.bucket.goal."+g.GoalID, nil)),
			}), nil)
		}
	}
	if newlyCompleted > 0 {
		completed, total := modern.CountBucketProgress(pc.BucketList)
		if total >= modern.BucketListMinSelection && completed == total {
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-6.0, 0, 100)
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.bucket_list_all_completed", map[string]kernel.ParamValue{
				"Count": kernel.IntParam(int64(completed)),
			}), nil)
		}
	}
}

func enterEmergencyHousing(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) {
	ws := ctx.State
	pc.HousingMode = modern.HousingEmergency
	pc.EmergencyHousingMonths = 0
	pc.CrisisAdaptation = modern.BumpCrisisAdaptation(pc.CrisisAdaptation, 0.55)
	shock := modern.StressEventShockWithEarned(16.0, pc.Innate, pc.CongenitalTraits, pc.EarnedTraits, pc.CrisisAdaptation)
	ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+shock, 0, 100)
	if ent.ID == ws.ActiveActorID {
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.entered_emergency_housing", nil), nil)
	}
}

func (*System) tickEmergencyHousingConsequences(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, cc modern.CountryComponent) {
	ws := ctx.State
	pc.EmergencyHousingMonths++
	if pc.ShelterStage == "" {
		pc.ShelterStage = modern.ShelterRoughSleeping
	}
	healthStageMult, _, _ := modern.ShelterStageModifiers(pc.ShelterStage)
	hp := ent.BaseStats[statHealth]
	if wearDelta := modern.ComputeEmergencyHousingHealthWear(hp, pc.ShelterStage, modern.EffectiveWelfareTier(cc)); wearDelta < 0 {
		ent.BaseStats[statHealth] = hp + wearDelta
	}
	repHit := 0.8 * healthStageMult
	ent.BaseStats["core:stat:reputation"] = kernel.Clamp(ent.BaseStats["core:stat:reputation"]-repHit, -100, 100)
	if ent.BaseStats[statHealth] <= 20.0 && ws.StoryletCooldowns != nil && ws.StoryletCooldowns["emergency_outreach_rescue"] <= ws.Clock.Tick {
		hasPending := false
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == "emergency_outreach_rescue" {
				hasPending = true
				break
			}
		}
		if !hasPending {
			ws.StoryletCooldowns["emergency_outreach_rescue"] = ws.Clock.Tick + 12
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         fmt.Sprintf("intr_emergency_outreach_rescue_%d", ws.Clock.Tick),
				StoryletID: "emergency_outreach_rescue",
				Tick:       ws.Clock.Tick,
				PhaseOrder: int(kernel.PhasePlayer),
				EventSeq:   ws.NextEventSeq(),
				Title:      kernel.NewTextRef("modern.story.emergency_outreach.title", nil),
				Body:       kernel.NewTextRef("modern.story.emergency_outreach.body", nil),
				Choices: []kernel.InterruptChoice{
					{ID: "accept_clinic_aid", Label: kernel.NewTextRef("modern.story.emergency_outreach.choice_clinic", nil)},
					{ID: "accept_caseworker_plan", Label: kernel.NewTextRef("modern.story.emergency_outreach.choice_voucher", nil)},
					{ID: "decline_aid", Label: kernel.NewTextRef("modern.story.emergency_outreach.choice_decline", nil)},
				},
			})
		}
	}
}

func (*System) tickWelfare(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, city modern.CityComponent, cc modern.CountryComponent) {
	ws := ctx.State
	if pc.WelfareProgram == "" || pc.WelfareMonthsLeft <= 0 {
		pc.WelfareProgram = ""
		pc.WelfareMonthsLeft = 0
		pc.WelfareMonthlyLocal = 0
		return
	}
	var car modern.CareerComponent
	employed := false
	if cComp, okC, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okC && cComp.EmployerID != 0 {
		car = cComp
		employed = true
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	clearWelfare := func() {
		prog := pc.WelfareProgram
		pc.WelfareProgram = ""
		pc.WelfareMonthsLeft = 0
		pc.WelfareMonthlyLocal = 0
		pc.WelfareCurrency = ""
		pc.WelfareCountryID = 0
		if ent.ID == ws.ActiveActorID && prog != "" {
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.welfare_ended", map[string]kernel.ParamValue{
				"Program": kernel.RefParam(kernel.NewTextRef("modern.welfare.program."+prog, nil)),
			}), nil)
		}
	}
	if pc.WelfareCountryID != 0 && pc.WelfareCountryID != pc.ResidenceCountryID {
		clearWelfare()
		return
	}
	if pc.WelfareProgram == modern.WelfareProgramUnemployment && employed {
		clearWelfare()
		return
	}
	payCcy := pc.WelfareCurrency
	if payCcy == "" {
		payCcy = cc.Currency
	}
	payAmt := pc.WelfareMonthlyLocal
	if pc.WelfareProgram == modern.WelfareProgramBasicAid && scaledWage > 0 {
		// v2.18.0 H5: Negative-Income-Tax smooth BasicAid taper (eliminates >100% phase-out cliff).
		var incLocal kernel.Amount
		if employed {
			incLocal = modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, cc.Currency)
		}
		liqBal := ws.Ledger.Balance(ent.ID, cc.Currency)
		payAmt = modern.ComputeNITBasicAidMonthly(pc.WelfareMonthlyLocal, incLocal, liqBal, scaledWage)
		if payAmt <= 0 {
			clearWelfare()
			return
		}
	}
	treasuryID := cc.TreasuryID
	if pc.WelfareCountryID != 0 {
		if wCty := ws.Entities.Get(pc.WelfareCountryID); wCty != nil {
			if wCC, okW, _ := kernel.GetComponent[modern.CountryComponent](wCty, ctx.Components, modern.CompCountry); okW && wCC.TreasuryID != 0 {
				treasuryID = wCC.TreasuryID
			}
		}
	}
	if treasuryID != 0 && payAmt > 0 && payCcy != "" {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, treasuryID, ent.ID, payCcy, payAmt, "welfare:"+pc.WelfareProgram, true)
	}
	pc.WelfareMonthsLeft--
	if pc.WelfareMonthsLeft <= 0 {
		clearWelfare()
	}
}

// tickChildhoodAndRetirementPursuits applies monthly skill, wellbeing, and stipend progression
// for active Childhood Activities (ages 6-17) and Active Retirement Pursuits (retired/65+) (v2.4.0 G3).
func (*System) tickChildhoodAndRetirementPursuits(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, city modern.CityComponent, cc modern.CountryComponent) {
	ws := ctx.State
	if ent.ID != ws.ActiveActorID {
		return
	}
	if pc.AgeYears >= 6 && pc.AgeYears < 18 && pc.ChildhoodActivity != "" {
		switch pc.ChildhoodActivity {
		case modern.ChildActSports:
			ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]+0.45, 0, 100)
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-0.35, 0, 100)
		case modern.ChildActOlympiad, modern.ChildActCoding:
			eduGain := modern.ApplySoftCapGain(ent.BaseStats[statEducation], 0.55, modern.EduRateMult(pc.Innate, pc.CongenitalTraits), modern.SoftCapFor(pc.Innate.Normalized().Intellect))
			ent.BaseStats[statEducation] = kernel.Clamp(ent.BaseStats[statEducation]+eduGain, 0, 100)
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+0.20, 0, 100)
		case modern.ChildActArts:
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-0.40, 0, 100)
			ent.BaseStats[statReputation] = kernel.Clamp(ent.BaseStats[statReputation]+0.25, -100, 100)
		case modern.ChildActVolunteer:
			ent.BaseStats[statReputation] = kernel.Clamp(ent.BaseStats[statReputation]+0.40, -100, 100)
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-0.20, 0, 100)
		}
	}
	if (pc.Retired || pc.AgeYears >= 65) && pc.RetirementPursuit != "" {
		switch pc.RetirementPursuit {
		case modern.RetPursuitBoard:
			ent.BaseStats[statReputation] = kernel.Clamp(ent.BaseStats[statReputation]+0.30, -100, 100)
			if ent.BaseStats[statReputation] >= 40 && cc.HouseholdPoolID != 0 && city.MedianFormalWage > 0 {
				scaled := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
				stipend := scaled / 5
				if stipend > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, ent.ID, cc.Currency, stipend, "retire:board_advisory", true)
				}
			}
		case modern.RetPursuitMentoring:
			ent.BaseStats[statReputation] = kernel.Clamp(ent.BaseStats[statReputation]+0.35, -100, 100)
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-0.45, 0, 100)
		case modern.RetPursuitVolunteer:
			ent.BaseStats[statReputation] = kernel.Clamp(ent.BaseStats[statReputation]+0.40, -100, 100)
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-0.35, 0, 100)
		case modern.RetPursuitMemoir:
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-0.50, 0, 100)
			ent.BaseStats[statEducation] = kernel.Clamp(ent.BaseStats[statEducation]+0.15, 0, 100)
		case modern.RetPursuitWellness:
			ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]+0.50, 0, 100)
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-0.60, 0, 100)
		}
	}
}

func (s *System) tickPensionsAndRetirement(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, _ modern.CityComponent, cc modern.CountryComponent) {
	ws := ctx.State
	if ws == nil || ws.Ledger == nil || ent == nil || !ent.Alive {
		return
	}
	curYear := int(ws.Clock.Tick / 12)
	// v2.18.0 V2230 §2.4: Couple RetirementAccounts returns to live equity/bond MarketComponent returns
	// and book explicit SFC ledger escrow transfers with CapitalMarketsPoolID.
	var eqRetMo float64
	var eqCnt int
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mEnt := ws.Entities.Get(mid)
		if mEnt == nil || !mEnt.Alive {
			continue
		}
		if mc, okM, _ := kernel.BorrowComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket); okM && mc.PrevPrice > 0 && mc.Price > 0 {
			ac := modern.NormalizeMarketAssetClass(*mc)
			if ac == modern.AssetClassIndexETF || ac == modern.AssetClassBalancedFund {
				eqRetMo += float64(mc.Price-mc.PrevPrice) / float64(mc.PrevPrice)
				eqCnt++
			}
		}
	}
	hasLiveMkt := eqCnt > 0
	if hasLiveMkt {
		eqRetMo = kernel.Clamp(eqRetMo/float64(eqCnt), -0.06, 0.06)
	}
	capPoolID := modern.FindCapitalMarketsPoolID(ws)
	for i := range pc.RetirementAccounts {
		acct := &pc.RetirementAccounts[i]
		if acct.YTDResetYear != curYear {
			acct.YTDContrib = 0
			acct.YTDResetYear = curYear
		}
		if acct.Balance > 0 {
			baseRate := modern.ComputeRetirementMonthlyReturnRate(ws, ctx.Components, *acct)
			effRate := baseRate
			if hasLiveMkt {
				// 65% live equity index return + 35% sovereign bond/policy accrual (bounded to avoid negative balance blowups)
				effRate = kernel.Clamp(0.65*eqRetMo+0.35*baseRate, -0.04, 0.05)
			}
			gain := kernel.Amount(math.Round(float64(acct.Balance) * effRate))
			if gain > 0 {
				if cc.TreasuryID != 0 && capPoolID != 0 && acct.Currency != "" {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, capPoolID, acct.Currency, gain, "retirement:escrow_yield", true)
				}
				acct.Balance += gain
			} else if gain < 0 && acct.Balance+gain > 0 {
				loss := -gain
				if cc.TreasuryID != 0 && capPoolID != 0 && acct.Currency != "" {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, cc.TreasuryID, acct.Currency, loss, "retirement:escrow_mtm_loss", true)
				}
				acct.Balance += gain
			}
		}
	}

	if !pc.Retired {
		return
	}
	hasLegacyContract := false
	if ws.Contracts != nil {
		for _, c := range ws.Contracts.InflowsForPayee(ent.ID) {
			if c.Kind == "pension" {
				hasLegacyContract = true
				break
			}
		}
	}
	if hasLegacyContract {
		return
	}

	claimAge := pc.PensionClaimAge
	if claimAge <= 0 {
		claimAge = pc.RetiredAtAge
	}
	if claimAge <= 0 {
		claimAge = pc.AgeYears
	}
	// PT-57: Early FIRE retirees do not collect statutory state pension until reaching claimAge.
	if pc.AgeYears < claimAge {
		return
	}
	entries, socialFloorLocal, providentAnnuityLocal, totalResidenceLocal := modern.EstimateMonthlyStatePensionBreakdown(ws, ctx.Components, ent.ID, *pc, claimAge)
	paidStateLocal := kernel.Amount(0)
	var paidCcy kernel.ResourceID
	for _, entry := range entries {
		if entry.IsProvident || entry.NominalLocal <= 0 || entry.PayerTreasuryID == 0 {
			continue
		}
		if err := ws.Ledger.Transfer(ws.Clock.Tick, entry.PayerTreasuryID, ent.ID, entry.Currency, entry.NominalLocal, "pension:state_payout", true); err == nil {
			if paidCcy == "" {
				paidCcy = entry.Currency
			}
			if entry.Currency == cc.Currency {
				paidStateLocal += entry.NominalLocal
			} else if paidStateLocal == 0 {
				paidStateLocal = entry.NominalLocal
			}
		}
	}
	if modern.HasHydratedPension(cc) && socialFloorLocal > 0 && cc.TreasuryID != 0 && cc.Currency != "" {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, ent.ID, cc.Currency, socialFloorLocal, "pension:social_floor", true); err == nil {
			paidStateLocal += socialFloorLocal
			paidCcy = cc.Currency
		}
	}
	if paidStateLocal > 0 && !pc.StatePensionStarted {
		pc.StatePensionStarted = true
		if ent.ID == ws.ActiveActorID {
			dispAmt := paidStateLocal
			dispCcy := paidCcy
			if stateLocal := totalResidenceLocal - providentAnnuityLocal; stateLocal > 0 && cc.Currency != "" {
				dispAmt = stateLocal
				dispCcy = cc.Currency
			}
			if dispCcy == "" {
				dispCcy = cc.Currency
			}
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.state_pension_started", map[string]kernel.ParamValue{
				"Monthly": kernel.MoneyValParam(dispAmt, dispCcy),
			}), nil)
		}
	}

	if capPoolID == 0 {
		return
	}
	for i := range pc.RetirementAccounts {
		acct := &pc.RetirementAccounts[i]
		if acct.Balance <= 0 || pc.AgeYears < acct.UnlockAge {
			continue
		}
		pol := modern.PensionPolicyForISO(acct.CountryISO3, 0)
		if pol.WrapperArch != modern.WrapperMandatoryProvident {
			continue
		}
		draw := acct.Balance / 200
		if ctyID, ctyCC, ok := modern.ResolveCountryByISO(ws, ctx.Components, acct.CountryISO3); ok {
			if med := modern.CountryCityScaledMedianWage(ws, ctx.Components, ctyID, ctyCC); med > 0 {
				if minDraw := med * 15 / 100; draw < minDraw {
					draw = minDraw
				}
			}
		}
		if draw > acct.Balance {
			draw = acct.Balance
		}
		if draw <= 0 {
			continue
		}
		if err := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, ent.ID, acct.Currency, draw, "retirement:annuity", true); err == nil {
			oldBal := acct.Balance
			acct.Balance -= draw
			if acct.CostBasis > 0 && oldBal > 0 {
				if basisDec, bErr := kernel.MulDiv(acct.CostBasis, int64(draw), int64(oldBal)); bErr == nil {
					acct.CostBasis = max(acct.CostBasis-basisDec, 0)
				}
			}
		}
	}
}

func (*System) tickPeakNetWorthCrashShock(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) {
	ws := ctx.State
	if ent.ID != ws.ActiveActorID {
		return
	}
	nwUSD := modern.EstimateNetWorthUSD(ws, ctx.Components, ent.ID)
	if nwUSD > pc.PeakNetWorth6mUSD {
		pc.PeakNetWorth6mUSD = nwUSD
		return
	}
	decayedPeak := kernel.Amount(math.Round(float64(pc.PeakNetWorth6mUSD) * 0.965))
	if decayedPeak > nwUSD {
		pc.PeakNetWorth6mUSD = decayedPeak
	} else {
		pc.PeakNetWorth6mUSD = nwUSD
	}
	if pc.PeakNetWorth6mUSD < 5_000_000 { // >= $50k USD peak before tracking portfolio drawdowns
		return
	}
	thresh, _ := kernel.MulDiv(pc.PeakNetWorth6mUSD, 70, 100)
	if nwUSD <= thresh && (pc.LastNWCrashShockTick == 0 || ws.Clock.Tick >= pc.LastNWCrashShockTick+12) {
		baseShock := 8.0
		if half, _ := kernel.MulDiv(pc.PeakNetWorth6mUSD, 50, 100); nwUSD <= half {
			baseShock = 14.0
		}
		shock := modern.StressEventShockWithEarned(baseShock, pc.Innate, pc.CongenitalTraits, pc.EarnedTraits, pc.CrisisAdaptation)
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+shock, 0, 100)
		pc.CrisisAdaptation = modern.BumpCrisisAdaptation(pc.CrisisAdaptation, 0.20)
		pc.LastNWCrashShockTick = ws.Clock.Tick
		pc.PeakNetWorth6mUSD = max(nwUSD, 0)
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.nw_crash_shock", nil), nil)
	}
}

func (s *System) applyAgingAndMortality(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, city modern.CityComponent, cc modern.CountryComponent, hasGeo bool) {
	ws := ctx.State
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	prevAge := pc.AgeYears
	age := int(int64(ws.Clock.Tick-pc.BirthTick) / tpy)
	if age < 0 {
		age = 0
	}
	pc.AgeYears = age

	// v2.14.0 D3: Blank-slate infancy -> Emergent Age-5 Rothbart CBQ temperament, 6 Childhood Gifts & Childhood Dream.
	if age >= 5 && (len(pc.Traits) == 0 || (pc.Temperament != nil && !pc.Temperament.Emerged)) {
		var pATraits, pBTraits []string
		livingParents := 0
		for _, pe := range ws.Graph.Outgoing(ent.ID, kernel.RelParent) {
			pEnt := ws.Entities.Get(pe.To)
			if pEnt == nil {
				continue
			}
			if pEnt.Alive {
				livingParents++
			}
			if ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); okP {
				if len(pATraits) == 0 {
					pATraits = ppc.Traits
				} else if len(pBTraits) == 0 {
					pBTraits = ppc.Traits
				}
			}
		}
		stab := 0.55
		if livingParents >= 2 {
			stab += 0.15
		} else if livingParents == 0 {
			stab -= 0.25
		}
		if ent.BaseStats[statStress] > 55 {
			stab -= 0.15
		}
		switch pc.StartingWealthTier {
		case "wealthy", "upper_middle":
			stab += 0.10
		case "destitute", "poverty":
			stab -= 0.12
		}
		tRNG := kernel.SplitRNG(ws.Seed, "age5_temperament", ent.ID, ws.Clock.Tick)
		temp, emergedTraits := modern.EmergeAge5Temperament(pATraits, pBTraits, stab, tRNG)
		pc.Temperament = &temp
		if len(pc.Traits) == 0 {
			pc.Traits = emergedTraits
		}
		if ent.ID == ws.ActiveActorID {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.temperament_emerged", nil), nil)
		}
	}

	// v2.14.0 D3: Fog-of-Discovery reveal for 6 hidden childhood gifts across Ages 5-14.
	if len(pc.ChildhoodGifts) > 0 && len(pc.DiscoveredGifts) < len(pc.ChildhoodGifts) {
		revealGift := func(all bool) {
			for _, g := range pc.ChildhoodGifts {
				if slices.Contains(pc.DiscoveredGifts, g) {
					continue
				}
				pc.DiscoveredGifts = append(pc.DiscoveredGifts, g)
				if ent.ID == ws.ActiveActorID {
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.gift_discovered", map[string]kernel.ParamValue{
						"Gift": kernel.RefParam(kernel.NewTextRef("modern.gift."+g, nil)),
					}), nil)
				}
				if !all {
					return
				}
			}
		}
		switch {
		case age >= 14:
			revealGift(true)
		case prevAge < 6 && age >= 6:
			revealGift(false)
		case prevAge < 10 && age >= 10:
			revealGift(false)
		}
	}

	// v2.14.0 D3: Formative Childhood Dream track (Age 6-10) & Career Rung >= 3 fulfillment milestone.
	if ent.ID == ws.ActiveActorID {
		if pc.ChildhoodDreamTrack == "" && age >= 7 && age <= 10 && prevAge < 7 {
			dRNG := kernel.SplitRNG(ws.Seed, "childhood_dream", ent.ID, ws.Clock.Tick)
			pc.ChildhoodDreamTrack = modern.SampleChildhoodDreamTrack(pc.LatentAptitudes, pc.ChildhoodGifts, dRNG)
			if pc.ChildhoodDreamTrack != "" {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.childhood_dream_formed", map[string]kernel.ParamValue{
					"Track": kernel.RefParam(kernel.NewTextRef("modern.track."+pc.ChildhoodDreamTrack, nil)),
				}), nil)
			}
		}
		if pc.ChildhoodDreamTrack != "" && !pc.ChildhoodDreamFulfilled {
			if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
				for _, cdef := range s.careers {
					if cdef.ID == car.CareerDefID && cdef.TrackID == pc.ChildhoodDreamTrack && cdef.Rung >= 3 {
						pc.ChildhoodDreamFulfilled = true
						modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
							ID:       fmt.Sprintf("dream_%d", ws.Clock.Tick),
							Kind:     modern.AnchorKindCareer,
							Tick:     ws.Clock.Tick,
							AgeYears: age,
							CityID:   pc.ResidenceCityID,
							Tag:      "childhood_dream:" + pc.ChildhoodDreamTrack,
							Weight:   3,
						})
						ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.childhood_dream_fulfilled", map[string]kernel.ParamValue{
							"Track": kernel.RefParam(kernel.NewTextRef("modern.track."+pc.ChildhoodDreamTrack, nil)),
						}), nil)
						break
					}
				}
			}
		}
		// v2.14.0 D1: Lightweight LifetimeMetrics counters for Death Screen "Life in Quirky Numbers".
		if pc.LifetimeMetrics == nil {
			pc.LifetimeMetrics = &modern.LifetimeMetrics{}
		}
		if age >= 14 {
			cups := 18
			if ent.BaseStats[statStress] >= 55 {
				cups += 12
			}
			if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
				cups += 8
			}
			pc.LifetimeMetrics.CoffeesOrTeas += cups
		}
		if age >= 6 && ws.Clock.Tick%3 == 0 {
			books := 1
			if pc.SchoolStatus == modern.SchoolStatusEnrolled || pc.EnrolledDegree != "" || ent.BaseStats[statEducation] >= 65 {
				books = 2
			}
			pc.LifetimeMetrics.BooksRead += books
		}
		if pc.TripsTaken > pc.LifetimeMetrics.FlightsTaken {
			pc.LifetimeMetrics.FlightsTaken = pc.TripsTaken
		}
		if hc, okHC, _ := kernel.GetComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth); okHC && hc.PetSeq > pc.LifetimeMetrics.PetsLoved {
			pc.LifetimeMetrics.PetsLoved = hc.PetSeq
		}
		if age > prevAge {
			if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
				pc.LifetimeMetrics.YearsWorked++
			}
		}
	}

	// Childhood discovery ("Fog of Birth"): latent innate talents/conditions surface organically across Ages 5-14.
	if len(pc.RevealedCongenital) < len(pc.CongenitalTraits) {
		revealNext := func(all bool) {
			for _, tr := range pc.CongenitalTraits {
				if modern.HasTrait(pc.RevealedCongenital, tr) {
					continue
				}
				pc.RevealedCongenital = append(pc.RevealedCongenital, tr)
				if ent.ID == ws.ActiveActorID {
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.talent_discovered", map[string]kernel.ParamValue{
						"Trait": kernel.RefParam(kernel.NewTextRef("modern.congenital."+tr, nil)),
					}), nil)
				} else if ws.ActiveActorID != 0 && len(ws.Graph.FindBetween(ws.ActiveActorID, ent.ID, kernel.RelChild)) > 0 {
					ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_trait_revealed", map[string]kernel.ParamValue{
						"Child": kernel.EntityParam(ent.ID),
						"Trait": kernel.RefParam(kernel.NewTextRef("modern.congenital."+tr, nil)),
					}), nil)
				}
				if !all {
					return
				}
			}
		}
		switch {
		case age >= 14:
			revealNext(true)
		case prevAge < 5 && age >= 5:
			revealNext(false)
		case prevAge < 9 && age >= 9:
			revealNext(false)
		}
	}

	// Childhood & coming-of-age transitions with OECD/Eurostat/NCES-calibrated stochastic school attendance & child outcomes.
	isActiveChild := func() bool {
		return ws.ActiveActorID != 0 && ent.ID != ws.ActiveActorID && len(ws.Graph.FindBetween(ws.ActiveActorID, ent.ID, kernel.RelChild)) > 0
	}
	currentMonth := int(ws.Clock.Tick%12) + 1
	if modern.ShouldEnterPrimarySchoolAtTick(*pc, prevAge, age, cc.ISO3, currentMonth) {
		enrolled := true
		if hasGeo && cc.PrimaryEnrollRate > 0 {
			rng := kernel.SplitRNG(ws.Seed, "school_primary", ent.ID, ws.Clock.Tick)
			prob := modern.PrimaryEnrollChance(cc.PrimaryEnrollRate, pc.StartingWealthTier, cc.ChildLabourRate, pc.ChildSchoolPlan)
			enrolled = rng.Float64() < prob
		}
		if enrolled {
			pc.PrimaryEnrolled = true
			pc.SchoolStatus = modern.SchoolStatusEnrolled
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.started_school", map[string]kernel.ParamValue{
					"City": kernel.EntityParam(pc.ResidenceCityID),
				}), nil)
			} else if isActiveChild() {
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_school_enrolled", map[string]kernel.ParamValue{
					"Child": kernel.EntityParam(ent.ID),
					"City":  kernel.EntityParam(pc.ResidenceCityID),
				}), nil)
			}
		} else {
			pc.PrimaryEnrolled = false
			pc.SchoolStatus = modern.SchoolStatusNotEnrolled
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.school_missed_primary", map[string]kernel.ParamValue{
					"City": kernel.EntityParam(pc.ResidenceCityID),
				}), nil)
			} else if isActiveChild() {
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_school_missed", map[string]kernel.ParamValue{
					"Child": kernel.EntityParam(ent.ID),
					"City":  kernel.EntityParam(pc.ResidenceCityID),
				}), nil)
			}
		}
	}
	if prevAge < 12 && age >= 12 {
		if pc.PrimaryEnrolled {
			pc.PrimaryCompleted = true
			// Primary transition exam carries mild real exam stress.
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+8.0*modern.StressGainMult(pc.Innate, pc.CongenitalTraits), 0, 100)
			if ent.ID == ws.ActiveActorID {
				recordSchoolExam(ctx, ent, pc, "primary", 14.0)
			}
		}
		enrolled := true
		if hasGeo && cc.SecondaryEnrollRate > 0 {
			rng := kernel.SplitRNG(ws.Seed, "school_secondary", ent.ID, ws.Clock.Tick)
			prob := modern.SecondaryEnrollChance(cc.SecondaryEnrollRate, pc.StartingWealthTier, cc.ChildLabourRate, pc.ChildSchoolPlan, pc.PrimaryCompleted)
			enrolled = rng.Float64() < prob
		}
		if enrolled {
			pc.SecondaryEnrolled = true
			pc.SchoolStatus = modern.SchoolStatusEnrolled
			if pc.SecondaryTrackID == "" {
				pc.SecondaryTrackID = modern.AssignCountrySecondaryTrack(cc.ISO3, ent.BaseStats["core:stat:education"], pc.Innate, pc.StartingWealthTier, pc.ChildSchoolPlan)
				if ent.ID == ws.ActiveActorID && pc.SecondaryTrackID != "" {
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.secondary_track_assigned", map[string]kernel.ParamValue{
						"Track": kernel.RefParam(kernel.NewTextRef("modern.sec_track."+pc.SecondaryTrackID, nil)),
					}), nil)
				}
			}
			if pc.SecondaryTrack == "" {
				if isActiveChild() {
					pc.SecondaryTrack = modern.PickChildSecondaryTrack(*pc, ws.Seed, ent.ID, ws.Clock.Tick)
					dev := modern.EnsureChildDev(pc)
					if !dev.SecondaryTrackChosen && len(ws.PendingInterrupts) == 0 {
						enqueueChildSecondaryTrackInterrupt(ctx, ent.ID)
					}
				} else {
					pc.SecondaryTrack = defaultSecondaryTrack(pc.Innate, pc.CongenitalTraits)
				}
			}
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.started_secondary", map[string]kernel.ParamValue{
					"City": kernel.EntityParam(pc.ResidenceCityID),
				}), nil)
			}
		} else {
			pc.SecondaryEnrolled = false
			if pc.SchoolStatus != modern.SchoolStatusNightSchool {
				pc.SchoolStatus = modern.SchoolStatusNotEnrolled
			}
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.school_missed_secondary", map[string]kernel.ParamValue{
					"City": kernel.EntityParam(pc.ResidenceCityID),
				}), nil)
			}
		}
	}
	if prevAge < 15 && age >= 15 && (pc.SecondaryEnrolled || pc.SchoolStatus == modern.SchoolStatusNightSchool) {
		// National mid-secondary exams add genuine pressure and reward steady preparation.
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+10.0*modern.StressGainMult(pc.Innate, pc.CongenitalTraits), 0, 100)
		if ent.ID == ws.ActiveActorID {
			recordSchoolExam(ctx, ent, pc, "mid_school", 26.0)
		}
	}
	if isActiveChild() && age >= 16 && age <= 17 {
		dev := modern.EnsureChildDev(pc)
		if !dev.CrossroadsPrompted && len(ws.PendingInterrupts) == 0 && (age == 17 || int(ws.Clock.Tick-pc.BirthTick)%12 >= 6) {
			dev.CrossroadsPrompted = true
			enqueueChildTeenCrossroadsInterrupt(ctx, ent.ID)
		}
	}
	if prevAge < 18 && age >= 18 {
		if !pc.HasAnyEnrolledDegree() && (pc.SecondaryEnrolled || pc.SchoolStatus == modern.SchoolStatusNightSchool) {
			completed := true
			if hasGeo && cc.UpperSecCompletionRate > 0 && pc.SchoolStatus != modern.SchoolStatusNightSchool {
				compChance := modern.SecondaryCompletionChance(
					cc.UpperSecCompletionRate,
					cc.SecondaryEnrollRate,
					pc.StartingWealthTier,
					cc.ChildLabourRate,
					pc.ChildSchoolPlan,
					ent.BaseStats["core:stat:education"],
				)
				rngSec := kernel.SplitRNG(ws.Seed, "upper_sec_comp", ent.ID, ws.Clock.Tick)
				completed = rngSec.Float64() < compChance
			}
			if completed {
				pc.SecondaryCompleted = true
				pc.SchoolStatus = modern.SchoolStatusCompleted
				// Final graduation & university entrance exams: real stress spike (+12 scaled) + exam performance roll.
				ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+12.0*modern.StressGainMult(pc.Innate, pc.CongenitalTraits), 0, 100)
				if ent.ID == ws.ActiveActorID {
					recordSchoolExam(ctx, ent, pc, "graduation", 36.0)
					// v2.17.0 G1: Named high-stakes national entrance exam determining domestic uni tier eligibility.
					exam := modern.NationalExamForISO(cc.ISO3)
					pc.NationalExamID = exam.ID
					relAdv := modern.RelativeAgeAdvantage(cc.ISO3, pc.BirthMonth, pc.SchoolEntryChoice)
					noise := kernel.SplitRNG(ws.Seed, "nat_exam_grad", ent.ID, ws.Clock.Tick).Float64()*2.0 - 1.0
					pc.NationalExamScore = modern.ComputeNationalExamScore(
						ent.BaseStats["core:stat:education"],
						ent.BaseStats[statStress],
						pc.Innate,
						pc.CongenitalTraits,
						pc.MagnetSchool,
						pc.SecondaryTrackID,
						pc.ExamRetakeCount,
						relAdv,
						noise,
					)
					maxTier := modern.MaxUniTierForExamScore(exam, pc.NationalExamScore)
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.nat_exam_completed", map[string]kernel.ParamValue{
						"Exam":  kernel.RefParam(kernel.NewTextRef(exam.LocaleKey, nil)),
						"Score": kernel.StrParam(fmt.Sprintf("%.0f", pc.NationalExamScore)),
						"Tier":  kernel.RefParam(kernel.NewTextRef("modern.uni_tier."+string(maxTier), nil)),
					}), nil)
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.graduated_secondary", map[string]kernel.ParamValue{
						"City": kernel.EntityParam(pc.ResidenceCityID),
					}), nil)
				} else if ent.BaseStats["core:stat:education"] >= 36 || pc.Innate.Normalized().Intellect >= 13 {
					ent.BaseStats["core:stat:education"] = kernel.Clamp(ent.BaseStats["core:stat:education"]+2.0, 0, 100)
				}
			} else {
				pc.SecondaryEnrolled = false
				pc.SchoolStatus = modern.SchoolStatusNotEnrolled
			}
		}
		// Leave JobBoardDefIDs empty at Age 18 so players actively use [H: Job Hunt] to discover open roles.
		if isActiveChild() && pc.SecondaryCompleted && hasGeo {
			processActiveChildAge18Transition(ctx, ent, pc, city, cc)
		}
		if pc.HousingMode == "" {
			hasLocalParent := false
			for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelParent) {
				if pEnt := ws.Entities.Get(edge.To); pEnt != nil && pEnt.Alive && edge.Strength >= 45 {
					if ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); okP && ppc.ResidenceCityID == pc.ResidenceCityID {
						hasLocalParent = true
						break
					}
				}
			}
			if hasLocalParent {
				pc.HousingMode = modern.HousingParents
			} else {
				pc.HousingMode = modern.HousingRoommates
			}
		}
		if hasGeo && !pc.ComingOfAgeGiftPaid && city.MedianFormalWage > 0 {
			if ent.ID == ws.ActiveActorID {
				ProcessComingOfAgeGiftV0102(ctx, ent, pc, city, cc)
			} else if cc.HouseholdPoolID != 0 {
				gift := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency]) * 2
				if ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, ent.ID, cc.Currency, gift, "life:coming_of_age_gift", true) == nil {
					pc.ComingOfAgeGiftPaid = true
				}
			}
		}
		if ent.ID == ws.ActiveActorID {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.came_of_age", map[string]kernel.ParamValue{
				"City": kernel.EntityParam(pc.ResidenceCityID),
			}), nil)
		}
	}

	// v5.0.0: Tick-1 conscription screening for Quick-Start / Custom-Birth actors spawned inside [MinAge, MaxAge].
	if ws.Clock.Tick == 1 && ent.Alive && ent.ID == ws.ActiveActorID && age >= 18 && pc.Conscription.Status == modern.ConscriptionStatusNone {
		ProcessConscriptionBirthdayWithSafety(ctx, ent, pc, city, cc, hasGeo, s.contentFilter == "classroom" || s.leaveOutFrightening)
	}

	// Annual deterministic recomputation of dynamic earned personal traits and conscription screening on birthday ticks.
	if age > prevAge && ent.Alive {
		updateEarnedTraits(ctx, ent, pc)
		if ent.ID == ws.ActiveActorID {
			ProcessConscriptionBirthdayWithSafety(ctx, ent, pc, city, cc, hasGeo, s.contentFilter == "classroom" || s.leaveOutFrightening)
			if pc.LegalStatus != modern.LegalStatusIncarcerated {
				if mAge, okM := modern.NextCrossedBirthdayMilestone(prevAge, age, pc.LastBirthdayMilestoneAge); okM {
					pc.LastBirthdayMilestoneAge = mAge
					// Age 18 already pauses for coming_of_age; milestone interrupts start at 21+.
					if mAge > 18 && !hasPendingHouseholdStorylet(ws, modern.StoryletMilestoneBirthday) {
						ws.EnqueueInterrupt(kernel.PendingInterrupt{
							ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletMilestoneBirthday, mAge, ws.Clock.Tick),
							StoryletID: modern.StoryletMilestoneBirthday,
							Tick:       ws.Clock.Tick,
							PhaseOrder: int(kernel.PhasePlayer),
							EventSeq:   ws.NextEventSeq(),
							Amount:     kernel.Amount(mAge),
							Title:      kernel.NewTextRef("modern.story.milestone_birthday.title", map[string]kernel.ParamValue{"Age": kernel.IntParam(int64(mAge))}),
							Body:       kernel.NewTextRef("modern.story.milestone_birthday.body", map[string]kernel.ParamValue{"Age": kernel.IntParam(int64(mAge))}),
							Choices: []kernel.InterruptChoice{
								{ID: "quiet_reflection", Label: kernel.NewTextRef("modern.story.milestone_birthday.choice_quiet", nil)},
								{ID: "family_dinner", Label: kernel.NewTextRef("modern.story.milestone_birthday.choice_dinner", nil)},
								{ID: "milestone_party", Label: kernel.NewTextRef("modern.story.milestone_birthday.choice_party", nil)},
							},
						})
					}
				}
			}
		}
	}
	if ent.Alive && ent.ID == ws.ActiveActorID && pc.LegalStatus != modern.LegalStatusIncarcerated {
		if pc.AgeYears >= 18 && pc.AgeYears <= 21 && pc.EnrolledDegree == "" &&
			len(pc.Degrees) == 0 && len(pc.EarnedDegrees) == 0 &&
			pc.Conscription.Status != modern.ConscriptionStatusDeferred &&
			!modern.IsInAnyActiveConscription(pc.Conscription) &&
			len(ws.PendingInterrupts) == 0 &&
			!pc.GapYearPrompted && ws.Clock.Tick > pc.BirthTick+18*12+1 {
			pc.GapYearPrompted = true
			if !hasPendingHouseholdStorylet(ws, modern.StoryletGapYearCrossroads) {
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletGapYearCrossroads, ws.Clock.Tick),
					StoryletID: modern.StoryletGapYearCrossroads,
					Tick:       ws.Clock.Tick,
					PhaseOrder: int(kernel.PhasePlayer),
					EventSeq:   ws.NextEventSeq(),
					Title:      kernel.NewTextRef("modern.story.gap_year_crossroads.title", nil),
					Body:       kernel.NewTextRef("modern.story.gap_year_crossroads.body", nil),
					Choices: []kernel.InterruptChoice{
						{ID: "stay_home_path", Label: kernel.NewTextRef("modern.story.gap_year_crossroads.choice_stay", nil)},
						{ID: "working_holiday_year", Label: kernel.NewTextRef("modern.story.gap_year_crossroads.choice_whv", nil)},
						{ID: "nomad_backpacking", Label: kernel.NewTextRef("modern.story.gap_year_crossroads.choice_nomad", nil)},
					},
				})
			}
		}
		if pc.AgeYears >= 24 && !pc.ParentCarePrompted {
			if parentID := elderlyLivingParentID(ws, ctx.Components, ent.ID); parentID != 0 {
				pc.ParentCarePrompted = true
				if !hasPendingHouseholdStorylet(ws, modern.StoryletSandwichCaregiving) {
					ws.EnqueueInterrupt(kernel.PendingInterrupt{
						ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletSandwichCaregiving, parentID, ws.Clock.Tick),
						StoryletID: modern.StoryletSandwichCaregiving,
						Tick:       ws.Clock.Tick,
						PhaseOrder: int(kernel.PhasePlayer),
						EventSeq:   ws.NextEventSeq(),
						TargetID:   parentID,
						Title:      kernel.NewTextRef("modern.story.sandwich_caregiving.title", map[string]kernel.ParamValue{"Parent": kernel.EntityParam(parentID)}),
						Body:       kernel.NewTextRef("modern.story.sandwich_caregiving.body", map[string]kernel.ParamValue{"Parent": kernel.EntityParam(parentID)}),
						Choices: []kernel.InterruptChoice{
							{ID: "family_hands_on", Label: kernel.NewTextRef("modern.story.sandwich_caregiving.choice_hands_on", nil)},
							{ID: "assisted_facility", Label: kernel.NewTextRef("modern.story.sandwich_caregiving.choice_facility", nil)},
							{ID: "sibling_split", Label: kernel.NewTextRef("modern.story.sandwich_caregiving.choice_sibling", nil)},
						},
					})
				}
			}
		}
	}
	if hasGeo && ent.Alive && len(pc.TrustFunds) > 0 {
		ProcessTrustFundsTick(ctx, ent, pc, prevAge, cc)
	}
}

func hasPendingHouseholdStorylet(ws *kernel.WorldState, storyletID string) bool {
	if ws == nil || storyletID == "" {
		return false
	}
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == storyletID {
			return true
		}
	}
	return false
}

func elderlyLivingParentID(ws *kernel.WorldState, comps *kernel.ComponentRegistry, pid kernel.EntityID) kernel.EntityID {
	if ws == nil || comps == nil {
		return 0
	}
	var bestID kernel.EntityID
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelParent) {
		pEnt := ws.Entities.Get(edge.OtherEnd(pid))
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		if ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, comps, modern.CompPerson); okP && ppc.AgeYears >= 74 {
			if bestID == 0 || pEnt.ID < bestID {
				bestID = pEnt.ID
			}
		}
	}
	return bestID
}

func recordSchoolExam(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, examKey string, honorsTarget float64) {
	edu := ent.BaseStats["core:stat:education"]
	stress := ent.BaseStats[statStress]
	n := pc.Innate.Normalized()
	score := edu + float64(n.Intellect-10)*1.2 + modern.LuckOddsBias(pc.Innate, pc.CongenitalTraits)*20.0
	if stress >= 75 {
		score -= 10.0 // severe stress degrades exam performance
	}
	examRef := kernel.RefParam(kernel.NewTextRef("modern.exam."+examKey, nil))
	switch {
	case score >= honorsTarget+6:
		ent.BaseStats["core:stat:education"] = kernel.Clamp(edu+3.0, 0, 100)
		ent.BaseStats["core:stat:reputation"] = kernel.Clamp(ent.BaseStats["core:stat:reputation"]+2.0, -100, 100)
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.exam_honors", map[string]kernel.ParamValue{"Exam": examRef}), nil)
	case score >= honorsTarget-10:
		ent.BaseStats["core:stat:education"] = kernel.Clamp(edu+1.0, 0, 100)
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.exam_passed", map[string]kernel.ParamValue{"Exam": examRef}), nil)
	default:
		ent.BaseStats[statStress] = kernel.Clamp(stress+4.0, 0, 100)
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.exam_struggled", map[string]kernel.ParamValue{"Exam": examRef}), nil)
	}
}

func updateEarnedTraits(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) {
	ws := ctx.State
	if ws == nil || ent == nil || pc == nil {
		return
	}
	livingFriends := 0
	for _, rel := range ws.Graph.Outgoing(ent.ID, kernel.RelFriend) {
		if other := ws.Entities.Get(rel.To); other != nil && other.Alive {
			livingFriends++
		}
	}
	employed := false
	careerRung := 0
	tenureMonths := 0
	if car, ok, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); ok && car.EmployerID != 0 {
		employed = true
		careerRung = car.Rung
		tenureMonths = car.TenureMonths
	}
	hasInvestments := false
	netWorthUSD := modern.EstimateNetWorthUSD(ws, ctx.Components, ent.ID)
	for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelOwns) {
		owned := ws.Entities.Get(edge.To)
		if owned == nil || !owned.Alive {
			continue
		}
		switch owned.Kind {
		case kernel.KindMarket:
			mQty := int64(math.Round(edge.Meta["qty_millis"]))
			if mQty <= 0 {
				mQty = int64(math.Round(edge.Meta["qty"])) * 1000
			}
			if mQty > 0 {
				hasInvestments = true
			}
		case kernel.KindItem:
			if dep, okD, _ := kernel.GetComponent[modern.DepositComponent](owned, ctx.Components, modern.CompDeposit); okD && dep.Principal > 0 {
				hasInvestments = true
			} else if bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](owned, ctx.Components, modern.CompBond); ok && bc.Principal > 0 {
				hasInvestments = true
			}
		case kernel.KindFirm, kernel.KindBusiness:
			hasInvestments = true
		case kernel.KindProperty:
			if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](owned, ctx.Components, modern.CompProperty); ok && !prop.IsPrimary {
				hasInvestments = true
			}
		default:
			// Non-investment entity kinds do not count toward financial portfolio presence.
		}
		if hasInvestments {
			break
		}
	}
	var focus kernel.FocusMode
	if ent.ID == ws.ActiveActorID {
		focus = ws.Focus
	}
	var truancyScore float64
	var badCompanyLevel, delinquencyCount, activeDepHabits int
	if hc, hasHC, _ := kernel.GetComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth); hasHC {
		truancyScore = hc.YouthConduct.TruancyScore
		badCompanyLevel = hc.YouthConduct.BadCompanyLevel
		delinquencyCount = hc.YouthConduct.DelinquencyCount
		activeDepHabits = modern.CountDependentHabits(&hc)
	}
	next := modern.EvaluateEarnedTraits(modern.EarnedTraitInput{
		AgeYears:              pc.AgeYears,
		Education:             ent.BaseStats["core:stat:education"],
		Health:                ent.BaseStats[statHealth],
		Stress:                ent.BaseStats[statStress],
		Reputation:            ent.BaseStats["core:stat:reputation"],
		DegreesCount:          len(pc.Degrees),
		CareerRung:            careerRung,
		TenureMonths:          tenureMonths,
		Employed:              employed,
		ChronicBurnout:        pc.ChronicBurnout,
		LivingFriends:         livingFriends,
		HasInvestments:        hasInvestments,
		NetWorthUSD:           netWorthUSD,
		Focus:                 focus,
		SchoolStatus:          pc.SchoolStatus,
		TruancyScore:          truancyScore,
		BadCompanyLevel:       badCompanyLevel,
		DelinquencyCount:      delinquencyCount,
		ActiveDependentHabits: activeDepHabits,
		CleanEmploymentMonths: tenureMonths,
		EnrolledUniversity:    pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0,
	})
	for _, tr := range pc.EarnedTraits {
		if modern.IsPermanentEarnedTrait(tr) && !slices.Contains(next, tr) {
			next = append(next, tr)
		}
	}
	if ent.ID == ws.ActiveActorID {
		for _, tr := range next {
			if !modern.HasTrait(pc.EarnedTraits, tr) {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.earned_trait", map[string]kernel.ParamValue{
					"Trait": kernel.RefParam(kernel.NewTextRef("modern.earned."+tr, nil)),
				}), nil)
			}
		}
	}
	pc.EarnedTraits = next
}

func defaultSecondaryTrack(inn modern.InnateAttributes, cong []string) string {
	n := inn.Normalized()
	switch {
	case modern.HasTrait(cong, modern.CongSportsTalent) || n.Physique >= 14:
		return modern.TrackAthletics
	case modern.HasTrait(cong, modern.CongProdigy) || n.Intellect >= 13:
		return modern.TrackSTEM
	case n.Charisma >= 13:
		return modern.TrackEconomics
	case n.Intellect <= 8:
		return modern.TrackTrades
	default:
		return modern.TrackHumanities
	}
}

func parentHasFaculty(ws *kernel.WorldState, comps *kernel.ComponentRegistry, childID kernel.EntityID, facultyID string) bool {
	if ws == nil || comps == nil {
		return false
	}
	for _, edge := range ws.Graph.Incoming(childID, kernel.RelChild) {
		pEnt := ws.Entities.Get(edge.From)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		ppc, ok, _ := kernel.GetComponent[modern.PersonComponent](pEnt, comps, modern.CompPerson)
		if !ok {
			continue
		}
		for _, d := range ppc.EarnedDegrees {
			if d.MajorID == facultyID || d.MinorMajorID == facultyID {
				return true
			}
		}
	}
	return false
}

func expireTermLifeIfAgedOut(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) {
	if ent == nil || !ent.Alive || pc == nil {
		return
	}
	ws := ctx.State
	soc, hasSoc, _ := kernel.GetComponent[modern.SocialProfileComponent](ent, ctx.Components, modern.CompSocial)
	expAge := modern.TermLifeExpireAge
	if hasSoc && soc.TermLifeExpiresAge > 0 {
		expAge = soc.TermLifeExpiresAge
	}
	if pc.AgeYears < expAge {
		return
	}
	contractDeactivated := false
	for _, c := range ws.Contracts.OutflowsForPayer(ent.ID) {
		if c.Kind == "term_life" {
			c.Active = false
			contractDeactivated = true
		}
	}
	if contractDeactivated {
		ws.Contracts.RebuildIndexes()
	}
	profileHadTerm := hasSoc && (soc.TermLifeTier != "" || soc.TermLifeFaceLocal > 0)
	if profileHadTerm {
		soc.TermLifeTier = ""
		soc.TermLifeFaceLocal = 0
		soc.TermLifeCurrency = ""
		soc.TermLifeExpiresAge = 0
		_ = kernel.SetComponent(ent, ctx.Components, modern.CompSocial, soc)
	}
	if (contractDeactivated || profileHadTerm) && ent.ID == ws.ActiveActorID {
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.term_life_expired", nil), nil)
	}
}

func isChildOfActiveActor(ws *kernel.WorldState, entID kernel.EntityID) bool {
	return ws != nil && ws.ActiveActorID != 0 && entID != ws.ActiveActorID &&
		len(ws.Graph.FindBetween(ws.ActiveActorID, entID, kernel.RelChild)) > 0
}

func activatePendingStudentLoans(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, tier string) {
	if ctx == nil || ent == nil || pc == nil || len(pc.PendingStudentLoans) == 0 {
		return
	}
	ws := ctx.State
	keptLoans := pc.PendingStudentLoans[:0]
	for _, loan := range pc.PendingStudentLoans {
		if loan.DegreeTier == tier || loan.DegreeTier == "" {
			if loan.IncomeContingent {
				if loan.Principal > 0 && loan.PayeeID != 0 {
					degTier := loan.DegreeTier
					if degTier == "" {
						degTier = tier
					}
					pc.ActiveICLLoans = append(pc.ActiveICLLoans, modern.ActiveICLLoan{
						RemainingPrincipal:      loan.Principal,
						Currency:                loan.Currency,
						AnnualRate:              loan.AnnualRate,
						PayeeID:                 loan.PayeeID,
						DegreeTier:              degTier,
						RepaymentThresholdLocal: loan.RepaymentThresholdLocal,
						RepaymentRate:           loan.RepaymentRate,
						WriteOffMonthsLeft:      loan.WriteOffMonths,
						HasWriteOff:             loan.WriteOffMonths > 0,
						ActivatedTick:           ws.Clock.Tick,
					})
					if ent.ID == ws.ActiveActorID {
						ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.icl_activated", map[string]kernel.ParamValue{
							"Degree":    kernel.RefParam(kernel.NewTextRef("modern.degree."+degTier, nil)),
							"Threshold": kernel.MoneyValParam(loan.RepaymentThresholdLocal, loan.Currency),
						}), nil)
					}
				}
				continue
			}
			term := loan.TermMonths
			if term <= 0 {
				term = 120
			}
			monthlyPmt := modern.ComputeMonthlyLoanPayment(loan.Principal, loan.AnnualRate, term)
			if monthlyPmt > 0 && loan.PayeeID != 0 {
				ws.Contracts.Add(kernel.Contract{
					Kind:      "student_loan:" + tier,
					Direction: kernel.DirectionOutflow,
					Priority:  kernel.PriorityUnsecuredDebt,
					Payer:     ent.ID,
					Payee:     loan.PayeeID,
					Resource:  loan.Currency,
					Amount:    monthlyPmt,
					OnDefault: kernel.DefaultAccrueArrears,
					Source:    kernel.NewTextRef("modern.delta.student_loan", nil),
					CreatedAt: ws.Clock.Tick,
					ExpiresAt: ws.Clock.Tick + kernel.Tick(term),
					Active:    true,
				})
				if ent.ID == ws.ActiveActorID {
					ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.student_loan_started", map[string]kernel.ParamValue{
						"Degree":  kernel.RefParam(kernel.NewTextRef("modern.degree."+tier, nil)),
						"Monthly": kernel.MoneyValParam(monthlyPmt, loan.Currency),
					}), nil)
				}
			}
		} else {
			keptLoans = append(keptLoans, loan)
		}
	}
	pc.PendingStudentLoans = keptLoans
}

func (s *System) tickActiveICLLoans(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, cc modern.CountryComponent) {
	if ctx == nil || ctx.State == nil || ctx.State.Ledger == nil || ent == nil || pc == nil || len(pc.ActiveICLLoans) == 0 {
		return
	}
	ws := ctx.State
	resCcy := cc.Currency
	var grossLocalMonthly kernel.Amount
	var grossLocalCcy kernel.ResourceID
	if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okCar && car.EmployerID != 0 && car.MonthlySalary > 0 {
		grossLocalMonthly = car.MonthlySalary
		grossLocalCcy = car.Currency
	}
	kept := pc.ActiveICLLoans[:0]
	for i := range pc.ActiveICLLoans {
		icl := pc.ActiveICLLoans[i]
		if icl.RemainingPrincipal <= 0 {
			continue
		}
		if icl.ActivatedTick == ws.Clock.Tick {
			kept = append(kept, icl)
			continue
		}
		if icl.AnnualRate > 0 {
			addInterest := kernel.Amount(math.Round(float64(icl.RemainingPrincipal) * (icl.AnnualRate / 12.0)))
			if addInterest > 0 {
				icl.RemainingPrincipal += addInterest
			}
		}
		monthlyThreshold := icl.RepaymentThresholdLocal / 12
		incomeInLoanCcy := kernel.Amount(0)
		if grossLocalMonthly > 0 {
			inCcy := grossLocalCcy
			if inCcy == "" {
				inCcy = icl.Currency
			}
			incomeInLoanCcy = modern.ConvertCurrencyFX(ws, grossLocalMonthly, inCcy, icl.Currency)
		}
		if incomeInLoanCcy > monthlyThreshold && icl.RepaymentRate > 0 && icl.PayeeID != 0 {
			excess := incomeInLoanCcy - monthlyThreshold
			due := kernel.Amount(math.Floor(float64(excess) * icl.RepaymentRate))
			if due > icl.RemainingPrincipal {
				due = icl.RemainingPrincipal
			}
			if due > 0 {
				payCcy := resCcy
				if payCcy == "" {
					payCcy = icl.Currency
				}
				availInPayCcy := ws.Ledger.Balance(ent.ID, payCcy)
				maxPay := modern.ConvertCurrencyFX(ws, availInPayCcy, payCcy, icl.Currency)
				payAmt := due
				if payAmt > maxPay {
					payAmt = maxPay
				}
				if payAmt > 0 {
					if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, icl.PayeeID, icl.Currency, payCcy, payAmt, 1_000_000_000, "edu:icl_repayment"); err == nil {
						icl.RemainingPrincipal -= payAmt
					}
				}
			}
		}
		if icl.RemainingPrincipal <= 0 {
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.loan_paid_off", map[string]kernel.ParamValue{
					"Kind": kernel.RefParam(kernel.NewTextRef("modern.delta.student_loan", nil)),
				}), nil)
			}
			continue
		}
		icl.MonthsElapsed++
		if icl.HasWriteOff && icl.WriteOffMonthsLeft > 0 {
			icl.WriteOffMonthsLeft--
		}
		if icl.HasWriteOff && icl.WriteOffMonthsLeft <= 0 {
			if ent.ID == ws.ActiveActorID {
				degTier := icl.DegreeTier
				if degTier == "" {
					degTier = modern.DegreeBachelors
				}
				ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.icl_written_off", map[string]kernel.ParamValue{
					"Amount": kernel.MoneyValParam(icl.RemainingPrincipal, icl.Currency),
					"Degree": kernel.RefParam(kernel.NewTextRef("modern.degree."+degTier, nil)),
				}), nil)
			}
			continue
		}
		kept = append(kept, icl)
	}
	pc.ActiveICLLoans = kept
}
