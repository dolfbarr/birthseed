package household

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

const (
	statHealth      kernel.StatID = "core:stat:health"
	statStress      kernel.StatID = "core:stat:stress"
	statCreditScore kernel.StatID = "core:stat:credit_score"
	statEfficiency  kernel.StatID = "modern:stat:efficiency"

	wealthVisibilityUSD             = kernel.Amount(200_000_000) // $2,000,000 in 2026 real USD minor units
	bankruptcyTermTicks kernel.Tick = 36
	maxAgeYears                     = 105
)

// System manages the 2-layer 100-slot Bandwidth + Strain engine, Chronic Burnout and max-stress debuffs,
// CPI-scaled lifestyle & item upkeep, playable 3-year bankruptcy, >$2M capital visibility friction, and aging.
type System struct {
	careers   []modern.CareerDef
	faculties []modern.FacultyDef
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

// Subscribe wires atomic currency redenomination rescaling for owned properties and durable items.
func (s *System) Subscribe(bus *kernel.EventBus) {
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
}

func (*System) onRedenominate(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.CurrencyRedenominatedPayload)
	if !ok || p.Factor <= 1 {
		return nil
	}
	ws := ctx.State
	for _, propID := range ws.Entities.ByKind(kernel.KindProperty) {
		ent := ws.Entities.Get(propID)
		if ent == nil {
			continue
		}
		pc, has, err := kernel.GetComponent[modern.PropertyComponent](ent, ctx.Components, modern.CompProperty)
		if err != nil || !has || pc.Currency != p.Currency {
			continue
		}
		if v, mErr := kernel.MulDiv(pc.PurchasePrice, 1, p.Factor); mErr == nil {
			pc.PurchasePrice = maxAmount(v, 100)
		}
		if v, mErr := kernel.MulDiv(pc.CurrentValue, 1, p.Factor); mErr == nil {
			pc.CurrentValue = maxAmount(v, 100)
		}
		if v, mErr := kernel.MulDiv(pc.MonthlyRent, 1, p.Factor); mErr == nil {
			pc.MonthlyRent = v
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, pc); err != nil {
			return err
		}
	}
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
			ic.PurchasePrice = maxAmount(v, 1)
		}
		if v, mErr := kernel.MulDiv(ic.UpkeepMonthly, 1, p.Factor); mErr == nil {
			ic.UpkeepMonthly = v
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompItem, ic); err != nil {
			return err
		}
	}
	return nil
}

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !hasPC {
			continue
		}
		if pc.BandwidthCap <= 0 {
			pc.BandwidthCap = modern.PersonalBandwidthCap(pc.Innate, pc.CongenitalTraits)
		}

		// 1. Compute 2-layer Bandwidth & Strain.
		bwUsed, ownedProps, ownsPrimaryHome := s.computeBandwidth(ctx, pid, pc)
		pc.BandwidthUsed = bwUsed
		if err := s.updateStrainAndDebuffs(ctx, ent, &pc); err != nil {
			return err
		}
		_ = ownedProps

		// 2. Childhood schooling (per-country enrollment status + child school plan), active university degrees & adult living expenses.
		city, country, hasGeo := s.personGeo(ctx, pc)
		if pc.AgeYears >= 6 && pc.AgeYears < 18 {
			baseEdu := 0.18 + modern.ChildSchoolPlanEduBonus(pc.ChildSchoolPlan)*0.65
			switch pc.SchoolStatus {
			case modern.SchoolStatusNotEnrolled:
				baseEdu = 0.03
			case modern.SchoolStatusNightSchool:
				baseEdu = 0.16
				ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+0.6, 0, 100)
			}
			if parentHasFaculty(ws, ctx.Components, ent.ID, "education_pedagogy") {
				baseEdu *= 1.10
			}
			curEdu := ent.BaseStats["core:stat:education"]
			eduDelta := modern.ApplySoftCapGain(
				curEdu,
				baseEdu,
				modern.EduRateMult(pc.Innate, pc.CongenitalTraits),
				modern.SoftCapFor(pc.Innate.Normalized().Intellect),
			)
			ent.BaseStats["core:stat:education"] = clamp(curEdu+eduDelta, 0, 100)
		} else if pc.AgeYears >= 18 && pc.SchoolStatus == modern.SchoolStatusNightSchool {
			curEdu := ent.BaseStats["core:stat:education"]
			eduDelta := modern.ApplySoftCapGain(
				curEdu,
				0.20,
				modern.EduRateMult(pc.Innate, pc.CongenitalTraits),
				modern.SoftCapFor(pc.Innate.Normalized().Intellect),
			)
			ent.BaseStats["core:stat:education"] = clamp(curEdu+eduDelta, 0, 100)
			ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+0.6, 0, 100)
			if ent.BaseStats["core:stat:education"] >= 38 {
				pc.SecondaryCompleted = true
				pc.SchoolStatus = modern.SchoolStatusCompleted
			}
		}
		if pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0 && pc.LegalStatus != modern.LegalStatusIncarcerated {
			if spec, okSpec := modern.DegreeSpecFor(pc.EnrolledDegree); okSpec {
				curEdu := ent.BaseStats["core:stat:education"]
				eduDelta := modern.ApplySoftCapGain(
					curEdu,
					spec.MonthlyEduGain,
					modern.EduRateMult(pc.Innate, pc.CongenitalTraits),
					modern.SoftCapFor(pc.Innate.Normalized().Intellect),
				)
				ent.BaseStats["core:stat:education"] = clamp(curEdu+eduDelta, 0, 100)
				pc.DegreeMonthsLeft--
				// Annual university final exams add genuine academic stress!
				if pc.DegreeMonthsLeft > 0 && pc.DegreeMonthsLeft%12 == 0 {
					examStress := 12.0 * modern.StressGainMult(pc.Innate, pc.CongenitalTraits)
					ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+examStress, 0, 100)
					if ent.ID == ws.ActiveActorID {
						ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.uni_exam_passed", map[string]kernel.ParamValue{
							"Degree": kernel.RefParam(kernel.NewTextRef("modern.degree."+spec.Tier, nil)),
						}), nil)
					}
				}
				if pc.DegreeMonthsLeft <= 0 {
					if !modern.HasDegree(pc.Degrees, spec.Tier) {
						pc.Degrees = append(pc.Degrees, spec.Tier)
					}
					awardISO := pc.EnrolledCountryISO3
					if awardISO == "" && hasGeo {
						awardISO = country.ISO3
					}
					majorID := pc.EnrolledMajor
					if majorID == "" {
						majorID = "general"
					}
					pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{
						Tier:             spec.Tier,
						MajorID:          majorID,
						SpecializationID: pc.EnrolledSpecialization,
						MinorMajorID:     pc.EnrolledMinorMajor,
						CountryISO3:      awardISO,
						GradTick:         ws.Clock.Tick,
					})
					softCap := modern.SoftCapFor(pc.Innate.Normalized().Intellect)
					gradMult := math.Max(modern.SoftCapGainMultiplier(ent.BaseStats["core:stat:education"], softCap), 0.35)
					ent.BaseStats["core:stat:education"] = clamp(ent.BaseStats["core:stat:education"]+spec.GradEduBonus*gradMult, 0, 100)
					ent.BaseStats["core:stat:reputation"] = clamp(ent.BaseStats["core:stat:reputation"]+spec.GradRepBonus, -100, 100)

					// Activate any deferred student loan contracts tied to this graduation (120-month repayment).
					if len(pc.PendingStudentLoans) > 0 {
						keptLoans := pc.PendingStudentLoans[:0]
						for _, loan := range pc.PendingStudentLoans {
							if loan.DegreeTier == spec.Tier || loan.DegreeTier == "" {
								term := loan.TermMonths
								if term <= 0 {
									term = 120
								}
								monthlyPmt := modern.ComputeMonthlyLoanPayment(loan.Principal, loan.AnnualRate, term)
								if monthlyPmt > 0 && loan.PayeeID != 0 {
									ws.Contracts.Add(kernel.Contract{
										Kind:      "student_loan:" + spec.Tier,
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
											"Degree":  kernel.RefParam(kernel.NewTextRef("modern.degree."+spec.Tier, nil)),
											"Monthly": kernel.StrParam(fmt.Sprintf("%d", monthlyPmt/100)),
										}), nil)
									}
								}
							} else {
								keptLoans = append(keptLoans, loan)
							}
						}
						pc.PendingStudentLoans = keptLoans
					}

					pc.EnrolledDegree = ""
					pc.EnrolledMajor = ""
					pc.EnrolledSpecialization = ""
					pc.EnrolledMinorMajor = ""
					pc.EnrolledCountryISO3 = ""
					pc.DegreeMonthsLeft = 0
					if ent.ID == ws.ActiveActorID {
						degFullKey, _ := modern.DegreeLocaleKeys(awardISO, spec.Tier, majorID)
						ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.degree_graduated", map[string]kernel.ParamValue{
							"Degree": kernel.RefParam(kernel.NewTextRef(degFullKey, nil)),
						}), nil)
						// Immediately refresh Job Search Board upon graduation if active or already populated
						// (Age-18 coming-of-age starts empty and stays untouched until searched).
						if pc.JobSearchActive || len(pc.JobBoardDefIDs) > 0 {
							workISO3 := awardISO
							if hasGeo && country.ISO3 != "" {
								workISO3 = country.ISO3
							}
							activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
							activeTags := modern.ActiveCredTags(ws, ctx.Components, ctx.Catalog, ent, workISO3)
							hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, workISO3)
							gradEdu := ws.Modifiers.EvalValue([]kernel.EntityID{ent.ID}, "core:stat:education", ent.BaseStats["core:stat:education"], 0, 100, true)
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
								RNG:               gradRNG,
							})
						}
					}
				}
			}
		}
		if hasGeo {
			if pc.AgeYears >= 18 {
				s.payMonthlyUpkeep(ctx, ent, pc, city, country, ownsPrimaryHome)
				s.checkBankruptcy(ctx, ent, &pc, city, country)
				s.checkCapitalVisibility(ctx, ent, &pc, country)
			}
		}

		// 3. Natural aging, childhood milestones, periodic life journal snapshot & mortality curve.
		s.applyAgingAndMortality(ctx, ent, &pc, city, country, hasGeo)
		if ent.ID == ws.ActiveActorID && (ws.Clock.Tick%3 == 0 || len(pc.JournalHistory) == 0) {
			cashUSD := kernel.Amount(0)
			if hasGeo {
				if fx := ws.Ledger.FXRates[country.Currency]; fx > 0 {
					cashUSD = kernel.Amount(math.Round(float64(ws.Ledger.Balance(ent.ID, country.Currency)) / fx))
				}
			}
			pc.JournalHistory = append(pc.JournalHistory, modern.JournalPoint{
				Tick:      ws.Clock.Tick,
				AgeYears:  pc.AgeYears,
				Health:    ent.BaseStats[statHealth],
				Stress:    ent.BaseStats[statStress],
				Education: ent.BaseStats["core:stat:education"],
				CashUSD:   cashUSD,
			})
			if len(pc.JournalHistory) > 400 {
				pc.JournalHistory = pc.JournalHistory[len(pc.JournalHistory)-400:]
			}
		}

		if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
			return fmt.Errorf("save person component: %w", err)
		}
	}
	return nil
}

func (*System) computeBandwidth(ctx *kernel.TickContext, pid kernel.EntityID, pc modern.PersonComponent) (used int, propCount int, hasPrimary bool) {
	ws := ctx.State
	if pc.AgeYears < 18 {
		used = 10
		if pc.AgeYears >= 6 && pc.SchoolStatus != modern.SchoolStatusNotEnrolled {
			used = 25 // school workload
		}
		if pid == ws.ActiveActorID && ws.Focus != kernel.FocusRecover {
			used += 15
		}
		return used, 0, false
	}

	used = 15 // base life administration
	if pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0 {
		if spec, ok := modern.DegreeSpecFor(pc.EnrolledDegree); ok {
			used += spec.BandwidthCost
		}
		if pc.EnrolledMinorMajor != "" {
			used += 4 // optional interdisciplinary minor workload
		}
	}

	// Job bandwidth & Active Job-Search toggle (+12 BW employed / +8 BW unemployed).
	employed := false
	if ent := ws.Entities.Get(pid); ent != nil {
		if cc, ok, err := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); err == nil && ok && cc.EmployerID != 0 {
			employed = true
			if cc.BandwidthCost > 0 {
				used += cc.BandwidthCost
			} else {
				used += 45
			}
		}
	}
	if pc.JobSearchActive {
		if employed {
			used += 12
		} else {
			used += 8
		}
	}

	// Lifestyle overhead.
	switch pc.LifestyleTier {
	case modern.LifestyleFrugal:
		used += 8
	case modern.LifestyleComfortable:
		used += 6
	case modern.LifestyleLuxury:
		used += 12
	default:
		used += 5
	}

	// Focus bandwidth on active actor.
	if pid == ws.ActiveActorID {
		switch ws.Focus {
		case kernel.FocusGrindCareer:
			used += 25
		case kernel.FocusUpskill:
			used += 20
		case kernel.FocusNetwork:
			used += 18
		case kernel.FocusScoutDeals:
			used += 22
		case kernel.FocusRecover:
			used += 5
		}
	}

	// Owned properties & player-owned businesses consume management slots unless delegated.
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelOwns) {
		target := ws.Entities.Get(edge.To)
		if target == nil || !target.Alive {
			continue
		}
		switch target.Kind {
		case kernel.KindProperty:
			propCount++
			if prop, ok, err := kernel.GetComponent[modern.PropertyComponent](target, ctx.Components, modern.CompProperty); err == nil && ok {
				if prop.IsPrimary && prop.CityID == pc.ResidenceCityID {
					hasPrimary = true
				}
				if !prop.ManagedByAgency {
					used += 10
				}
			}
		case kernel.KindFirm, kernel.KindBusiness:
			if fc, ok, err := kernel.GetComponent[modern.FirmComponent](target, ctx.Components, modern.CompFirm); err == nil && ok && fc.PlayerOwned && !fc.HasGM {
				used += 22
			}
		default:
		}
	}
	return used, propCount, hasPrimary
}

func (*System) updateStrainAndDebuffs(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) error {
	ws := ctx.State
	stress := ent.BaseStats[statStress]
	health := ent.BaseStats[statHealth]

	stressGainMult := modern.StressGainMult(pc.Innate, pc.CongenitalTraits)
	stressRecMult := modern.StressRecoverMult(pc.Innate, pc.CongenitalTraits)
	healthWearMult := modern.HealthWearMult(pc.Innate, pc.CongenitalTraits)
	if pc.HealthNeglectUntilTick > ws.Clock.Tick {
		healthWearMult *= 1.50
		health = clamp(health-0.35*healthWearMult, 0, 100)
	}

	if pc.BandwidthUsed > pc.BandwidthCap {
		excess := float64(pc.BandwidthUsed - pc.BandwidthCap)
		overload := math.Min(excess, 60.0)
		pc.StrainLevel++
		// Gradual stress build-up capped per month so burnout and health decline unfold over time, never instantaneously.
		stress += (1.5 + 0.12*overload) * stressGainMult
		if pc.StrainLevel >= 3 && !pc.ChronicBurnout {
			pc.ChronicBurnout = true
			burnTag := fmt.Sprintf("burnout_debuff:%d", ent.ID)
			if err := ws.Modifiers.Add(kernel.Modifier{
				ID:       burnTag,
				EntityID: ent.ID,
				Stat:     statEfficiency,
				Op:       kernel.ModAdd,
				Value:    -0.25,
				Source:   kernel.NewTextRef("modern.cause.bandwidth_overload", nil),
			}); err != nil {
				return err
			}
			if ent.ID == ws.ActiveActorID {
				cause := kernel.NewTextRef("modern.cause.bandwidth_overload", nil)
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.burnout", nil), &cause)
			}
		}
	} else if pc.StrainLevel > 0 {
		pc.StrainLevel--
	}

	// Gradual mean-reverting stress recovery toward realistic ambient school/work baseline.
	// Active Rest & Recharge drives stress all the way to 0; active study/work carries genuine ambient tension.
	ambientStress := 0.0
	if pc.AgeYears >= 6 && pc.AgeYears < 18 && pc.SchoolStatus != modern.SchoolStatusNotEnrolled {
		ambientStress = 8.0
		if pc.AgeYears >= 12 {
			ambientStress = 13.0
		}
		if ent.ID == ws.ActiveActorID && ws.Focus != kernel.FocusRecover {
			ambientStress += 5.0
		}
	} else if pc.AgeYears >= 18 && pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0 {
		ambientStress = 14.0
	}
	if pc.AgeYears >= 18 && pc.JobSearchActive {
		employed := false
		if cc, ok, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); ok && cc.EmployerID != 0 {
			employed = true
		}
		if employed {
			stress += 1.5 * stressGainMult
		} else {
			stress += 0.8 * stressGainMult
		}
	}
	if ent.ID == ws.ActiveActorID && ws.Focus == kernel.FocusRecover {
		stress -= (1.5 + 0.015*stress) * stressRecMult
		health += 0.8
	} else if pc.BandwidthUsed <= pc.BandwidthCap {
		if stress > ambientStress {
			dec := (0.4 + 0.01*(stress-ambientStress)) * stressRecMult
			if stress-dec < ambientStress {
				stress = ambientStress
			} else {
				stress -= dec
			}
		} else if stress < ambientStress {
			inc := 0.8 * stressGainMult
			if stress+inc > ambientStress {
				stress = ambientStress
			} else {
				stress += inc
			}
		}
		switch pc.LifestyleTier {
		case modern.LifestyleComfortable:
			if stress > ambientStress {
				stress = math.Max(ambientStress, stress-0.2)
			}
			health += 0.2
		case modern.LifestyleLuxury:
			if stress > ambientStress {
				stress = math.Max(ambientStress, stress-0.35)
			}
			health += 0.3
		}
		if pc.AgeYears < 18 {
			health += 0.3
		}
	}

	stress = clamp(stress, 0, 100)
	health = clamp(health, 0, 100)

	// Clear chronic burnout once stress and bandwidth return to healthy range.
	if pc.ChronicBurnout && stress < 40 && pc.BandwidthUsed <= pc.BandwidthCap-10 {
		pc.ChronicBurnout = false
		ws.Modifiers.RemoveByID(fmt.Sprintf("burnout_debuff:%d", ent.ID))
		if ent.ID == ws.ActiveActorID {
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.burnout_recovered", nil), nil)
		}
	}

	// Sustained high stress & Chronic Burnout accelerate monthly health wear (never instant death).
	stressTag := fmt.Sprintf("stress_debuff:%d", ent.ID)
	switch {
	case stress >= 95:
		wear := 2.6
		if pc.ChronicBurnout {
			wear += 1.0
		}
		health = clamp(health-wear*healthWearMult, 0, 100)
		if err := ws.Modifiers.Add(kernel.Modifier{
			ID:       stressTag,
			EntityID: ent.ID,
			Stat:     statEfficiency,
			Op:       kernel.ModAdd,
			Value:    -0.25,
			Source:   kernel.NewTextRef("modern.cause.bandwidth_overload", nil),
		}); err != nil {
			return err
		}
	case stress >= 85:
		wear := 1.8
		if pc.ChronicBurnout {
			wear += 0.8
		}
		health = clamp(health-wear*healthWearMult, 0, 100)
		ws.Modifiers.RemoveByID(stressTag)
	case pc.ChronicBurnout:
		health = clamp(health-1.2*healthWearMult, 0, 100)
		ws.Modifiers.RemoveByID(stressTag)
	case stress >= 70:
		health = clamp(health-0.6*healthWearMult, 0, 100)
		ws.Modifiers.RemoveByID(stressTag)
	default:
		ws.Modifiers.RemoveByID(stressTag)
	}

	ent.BaseStats[statStress] = stress
	ent.BaseStats[statHealth] = health
	return nil
}

func (*System) personGeo(ctx *kernel.TickContext, pc modern.PersonComponent) (modern.CityComponent, modern.CountryComponent, bool) {
	ws := ctx.State
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cityEnt == nil || countryEnt == nil {
		return modern.CityComponent{}, modern.CountryComponent{}, false
	}
	city, ok1, err1 := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
	cc, ok2, err2 := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
	if err1 != nil || err2 != nil || !ok1 || !ok2 {
		return modern.CityComponent{}, modern.CountryComponent{}, false
	}
	return city, cc, true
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
	redenom := ws.RedenomFactor[cc.Currency]
	if redenom <= 0 {
		redenom = 1.0
	}
	scale := cc.CPIIndex / redenom
	if scale < 0.001 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		scale = 1.0
	}

	rentMult := clamp(city.RentIndex, 0.70, 1.85)
	colMult := clamp(city.CostOfLivingMult, 0.70, 1.85)
	var houseTier, foodTier float64
	switch pc.LifestyleTier {
	case modern.LifestyleFrugal:
		houseTier, foodTier = 0.72, 0.75
	case modern.LifestyleComfortable:
		houseTier, foodTier = 1.50, 1.45
	case modern.LifestyleLuxury:
		houseTier, foodTier = 2.50, 2.40
	default: // Modest
		houseTier, foodTier = 1.00, 1.00
	}
	if ownsPrimary {
		houseTier *= 0.25 // owner pays property tax & maintenance instead of rent
	}

	rentBps := int64(math.Round(0.34 * rentMult * houseTier * scale * 10_000))
	foodBps := int64(math.Round(0.28 * colMult * foodTier * scale * 10_000))
	rentLocal, _ = kernel.MulDiv(city.MedianFormalWage, rentBps, 10_000)
	livingLocal, _ = kernel.MulDiv(city.MedianFormalWage, foodBps, 10_000)
	if rentLocal < 50 {
		rentLocal = 50
	}
	if livingLocal < 50 {
		livingLocal = 50
	}
	totalLocal = rentLocal + livingLocal
	return rentLocal, livingLocal, totalLocal
}

func (*System) payMonthlyUpkeep(ctx *kernel.TickContext, ent *kernel.Entity, pc modern.PersonComponent, city modern.CityComponent, cc modern.CountryComponent, ownsPrimary bool) {
	ws := ctx.State
	if cc.HouseholdPoolID == 0 || pc.AgeYears < 18 {
		return
	}
	_, _, upkeep := EstimateMonthlyLivingCost(ws, city, cc, pc, ownsPrimary)

	depth := city.MonthlyDepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, upkeep, depth, "household:upkeep"); err != nil {
		// Shortfall on living expenses adds mild pressure to active/simulated actors (not zero-cash background relatives).
		if ent.ID == ws.ActiveActorID || pc.IsPeer {
			ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+1.2, 0, 100)
		}
	}

	// Owned item monthly upkeep.
	for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelOwns) {
		itemEnt := ws.Entities.Get(edge.To)
		if itemEnt == nil || !itemEnt.Alive || itemEnt.Kind != kernel.KindItem {
			continue
		}
		ic, ok, err := kernel.GetComponent[modern.ItemComponent](itemEnt, ctx.Components, modern.CompItem)
		if err != nil || !ok || ic.UpkeepMonthly <= 0 {
			continue
		}
		_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, ic.Currency, cc.Currency, ic.UpkeepMonthly, depth, "item:upkeep")
	}
}

func (*System) checkBankruptcy(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, city modern.CityComponent, cc modern.CountryComponent) {
	ws := ctx.State
	if ws.Clock.Tick < pc.BankruptUntilTick {
		return
	}
	if modern.ComputeLiquidUSD(ws, ent.ID) > 0 {
		return
	}
	arrearsCount := 0
	var totalArrears kernel.Amount
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == ent.ID && c.ArrearsAmount > 0 {
			arrearsCount++
			if sum, err := kernel.SafeAdd(totalArrears, c.ArrearsAmount); err == nil {
				totalArrears = sum
			}
		}
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	threshold, _ := kernel.MulDiv(scaledWage, 3, 1)
	if arrearsCount < 2 || totalArrears <= threshold {
		return
	}

	// Trigger playable 3-year bankruptcy restructuring.
	pc.BankruptUntilTick = ws.Clock.Tick + bankruptcyTermTicks
	pc.MortgageLockUntilTick = ws.Clock.Tick + bankruptcyTermTicks
	ent.BaseStats[statCreditScore] = 350

	// Discharge unsecured arrears contracts so the character can rebuild cleanly.
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == ent.ID && c.Priority >= kernel.PriorityUnsecuredDebt {
			c.Active = false
			c.ArrearsAmount = 0
		}
	}
	ws.Contracts.RebuildIndexes()

	if ent.ID == ws.ActiveActorID {
		cause := kernel.NewTextRef("modern.cause.insolvency", nil)
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.bankruptcy", nil), &cause)
	}
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventEntityBankrupt,
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextEventSeq(),
		SourceID: ent.ID,
		Payload:  modern.EntityBankruptPayload{PersonID: ent.ID, UntilTick: pc.BankruptUntilTick},
	})
}

func (*System) checkCapitalVisibility(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, cc modern.CountryComponent) {
	ws := ctx.State
	if ws.Clock.Tick == 0 || ws.Clock.Tick%12 != 6 || pc.LegalStatus == modern.LegalStatusIncarcerated {
		return
	}
	if ws.StoryletCooldowns != nil && ws.StoryletCooldowns["tax_audit_notice"] > ws.Clock.Tick {
		return
	}
	totalUSD := modern.EstimateNetWorthUSD(ws, ctx.Components, ent.ID)
	if totalUSD < wealthVisibilityUSD || cc.TreasuryID == 0 {
		return
	}
	if ws.RNG.Float64() >= 0.30 {
		return
	}
	// Charge 0.25% compliance / audit fee in residence currency via PayWithAutoFX.
	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	feeUSD, err := kernel.MulDiv(totalUSD, 25, 10_000)
	if err != nil || feeUSD <= 0 {
		return
	}
	feeLocal := kernel.Amount(math.Round(float64(feeUSD) * fx))
	if feeLocal <= 0 {
		return
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.TreasuryID, cc.Currency, cc.Currency, feeLocal, 1_000_000_000, "household:audit_fee"); err == nil {
		pc.AuditCount++
		if ws.StoryletCooldowns != nil && ent.ID == ws.ActiveActorID {
			ws.StoryletCooldowns["tax_audit_notice"] = ws.Clock.Tick + 24
		}
		if ent.ID == ws.ActiveActorID {
			cause := kernel.NewTextRef("modern.cause.wealth_visibility", nil)
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.tax_audit", map[string]kernel.ParamValue{
				"Currency": kernel.StrParam(string(cc.Currency)),
			}), &cause)
		}
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventTaxAudit,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: ent.ID,
			Payload: modern.TaxAuditPayload{
				PersonID:   ent.ID,
				CountryID:  pc.ResidenceCountryID,
				Currency:   cc.Currency,
				PenaltyAmt: feeLocal,
			},
		})
	}
}

func (*System) applyAgingAndMortality(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, city modern.CityComponent, cc modern.CountryComponent, hasGeo bool) {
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

	// Childhood & coming-of-age transitions with UNESCO-calibrated stochastic school attendance & child outcomes.
	isActiveChild := ws.ActiveActorID != 0 && ent.ID != ws.ActiveActorID && len(ws.Graph.FindBetween(ws.ActiveActorID, ent.ID, kernel.RelChild)) > 0
	if prevAge < 6 && age >= 6 {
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
			} else if isActiveChild {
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
			} else if isActiveChild {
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
			ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+8.0*modern.StressGainMult(pc.Innate, pc.CongenitalTraits), 0, 100)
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
			if pc.SecondaryTrack == "" {
				pc.SecondaryTrack = defaultSecondaryTrack(pc.Innate, pc.CongenitalTraits)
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
		ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+10.0*modern.StressGainMult(pc.Innate, pc.CongenitalTraits), 0, 100)
		if ent.ID == ws.ActiveActorID {
			recordSchoolExam(ctx, ent, pc, "mid_school", 26.0)
		}
	}
	if prevAge < 18 && age >= 18 {
		if pc.SecondaryEnrolled || pc.SchoolStatus == modern.SchoolStatusNightSchool {
			pc.SecondaryCompleted = true
			pc.SchoolStatus = modern.SchoolStatusCompleted
			// Final graduation & university entrance exams: real stress spike (+12 scaled) + exam performance roll.
			ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+12.0*modern.StressGainMult(pc.Innate, pc.CongenitalTraits), 0, 100)
			if ent.ID == ws.ActiveActorID {
				recordSchoolExam(ctx, ent, pc, "graduation", 36.0)
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.graduated_secondary", map[string]kernel.ParamValue{
					"City": kernel.EntityParam(pc.ResidenceCityID),
				}), nil)
			} else if ent.BaseStats["core:stat:education"] >= 36 || pc.Innate.Normalized().Intellect >= 13 {
				ent.BaseStats["core:stat:education"] = clamp(ent.BaseStats["core:stat:education"]+2.0, 0, 100)
			}
		}
		// Leave JobBoardDefIDs empty at Age 18 so players actively use [H: Job Hunt] to discover open roles.
		if isActiveChild && pc.SecondaryCompleted && hasGeo {
			if bsSpec, okSpec := modern.DegreeSpecFor(modern.DegreeBachelors); okSpec {
				base, ed, ad, td, ld := modern.DegreeAdmissionOdds(bsSpec, ent.BaseStats["core:stat:education"], pc.Innate, pc.CongenitalTraits, cc.TertiaryEnrollRate, pc.Degrees)
				planBoost := 0.0
				switch pc.ChildSchoolPlan {
				case modern.ChildSchoolPrivate:
					planBoost = 0.14
				case modern.ChildSchoolTutored:
					planBoost = 0.07
				}
				if parentHasFaculty(ws, ctx.Components, ent.ID, "education_pedagogy") {
					planBoost += 0.10
				}
				admitProb := clamp(base+ed+ad+td+ld+planBoost, 0.08, 0.95)
				if kernel.SplitRNG(ws.Seed, "child_uni_admit", ent.ID, ws.Clock.Tick).Float64() < admitProb {
					pc.EnrolledDegree = modern.DegreeBachelors
					pc.DegreeMonthsLeft = bsSpec.DurationMonths
					ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_uni_admitted", map[string]kernel.ParamValue{
						"Child": kernel.EntityParam(ent.ID),
					}), nil)
				}
			}
		}
		if hasGeo && cc.HouseholdPoolID != 0 && !pc.ComingOfAgeGiftPaid && city.MedianFormalWage > 0 {
			gift := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency]) * 2
			if ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, ent.ID, cc.Currency, gift, "life:coming_of_age_gift", true) == nil {
				pc.ComingOfAgeGiftPaid = true
			}
		}
		if ent.ID == ws.ActiveActorID {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.came_of_age", map[string]kernel.ParamValue{
				"City": kernel.EntityParam(pc.ResidenceCityID),
			}), nil)
		}
	}

	// Annual deterministic recomputation of dynamic earned personal traits on birthday ticks.
	if age > prevAge && ent.Alive {
		updateEarnedTraits(ctx, ent, pc)
	}

	lifeExp := 78.0
	if hasGeo && cc.LifeExpectancy > 40 {
		lifeExp = cc.LifeExpectancy
	}
	effectiveLifeExp := lifeExp + pc.BioAgeOffsetYears
	if float64(age) > effectiveLifeExp-15 {
		agingDecay := (0.15 + 0.04*(float64(age)-(effectiveLifeExp-15))) * modern.HealthWearMult(pc.Innate, pc.CongenitalTraits)
		ent.BaseStats[statHealth] = clamp(ent.BaseStats[statHealth]-agingDecay, 0, 100)
	}
	if ent.BaseStats[statHealth] <= 0 || float64(age) >= float64(maxAgeYears)+pc.BioAgeOffsetYears {
		ent.Alive = false
		if pc.DeathCauseKey == "" {
			switch {
			case float64(age) >= float64(maxAgeYears)+pc.BioAgeOffsetYears ||
				(float64(age) >= effectiveLifeExp-5 && ent.BaseStats[statStress] < 80 && !pc.ChronicBurnout):
				pc.DeathCauseKey = modern.DeathCauseOldAge
			case pc.ChronicBurnout || ent.BaseStats[statStress] >= 85:
				pc.DeathCauseKey = modern.DeathCauseChronicBurnout
			default:
				pc.DeathCauseKey = modern.DeathCauseHealthFailure
			}
		}
		if ent.ID == ws.ActiveActorID {
			cause := kernel.NewTextRef("modern.death_cause."+pc.DeathCauseKey, nil)
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.death", map[string]kernel.ParamValue{
				"Age": kernel.IntParam(int64(age)),
			}), &cause)
		}
	}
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
		ent.BaseStats["core:stat:education"] = clamp(edu+3.0, 0, 100)
		ent.BaseStats["core:stat:reputation"] = clamp(ent.BaseStats["core:stat:reputation"]+2.0, -100, 100)
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.exam_honors", map[string]kernel.ParamValue{"Exam": examRef}), nil)
	case score >= honorsTarget-10:
		ent.BaseStats["core:stat:education"] = clamp(edu+1.0, 0, 100)
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.exam_passed", map[string]kernel.ParamValue{"Exam": examRef}), nil)
	default:
		ent.BaseStats[statStress] = clamp(stress+4.0, 0, 100)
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
	var netWorthUSD kernel.Amount
	ccys := make([]kernel.ResourceID, 0, len(ws.Ledger.FXRates))
	for ccy := range ws.Ledger.FXRates {
		ccys = append(ccys, ccy)
	}
	slices.Sort(ccys)
	for _, ccy := range ccys {
		fx := ws.Ledger.FXRates[ccy]
		bal := ws.Ledger.Balance(ent.ID, ccy)
		if bal <= 0 || fx <= 0 {
			continue
		}
		usdAmt := kernel.Amount(math.Round(float64(bal) / fx))
		if sum, err := kernel.SafeAdd(netWorthUSD, usdAmt); err == nil {
			netWorthUSD = sum
		}
	}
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
				if mc, ok, _ := kernel.GetComponent[modern.MarketComponent](owned, ctx.Components, modern.CompMarket); ok && mc.Price > 0 {
					fx := ws.Ledger.FXRates[mc.Currency]
					if fx <= 0 {
						fx = 1.0
					}
					valUSD := kernel.Amount(math.Round((float64(mQty) * float64(mc.Price) / 1000.0) / fx))
					if sum, err := kernel.SafeAdd(netWorthUSD, valUSD); err == nil {
						netWorthUSD = sum
					}
				}
			}
		case kernel.KindItem:
			if bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](owned, ctx.Components, modern.CompBond); ok && bc.Principal > 0 {
				hasInvestments = true
				fx := ws.Ledger.FXRates[bc.Currency]
				if fx <= 0 {
					fx = 1.0
				}
				valUSD := kernel.Amount(math.Round(float64(bc.Principal) / fx))
				if sum, err := kernel.SafeAdd(netWorthUSD, valUSD); err == nil {
					netWorthUSD = sum
				}
			}
		case kernel.KindFirm, kernel.KindBusiness:
			hasInvestments = true
			if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](owned, ctx.Components, modern.CompFirm); ok {
				fx := ws.Ledger.FXRates[fc.Currency]
				if fx <= 0 {
					fx = 1.0
				}
				valLocal := fc.SeedCapital
				if rev := fc.MonthlyRevenue * 12; rev > valLocal {
					valLocal = rev
				}
				if valLocal > 0 {
					valUSD := kernel.Amount(math.Round(float64(valLocal) / fx))
					if sum, err := kernel.SafeAdd(netWorthUSD, valUSD); err == nil {
						netWorthUSD = sum
					}
				}
			}
		case kernel.KindProperty:
			if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](owned, ctx.Components, modern.CompProperty); ok {
				if !prop.IsPrimary {
					hasInvestments = true
				}
				if prop.CurrentValue > 0 {
					fx := ws.Ledger.FXRates[prop.Currency]
					if fx <= 0 {
						fx = 1.0
					}
					valUSD := kernel.Amount(math.Round(float64(prop.CurrentValue) / fx))
					if sum, err := kernel.SafeAdd(netWorthUSD, valUSD); err == nil {
						netWorthUSD = sum
					}
				}
			}
		default:
		}
	}
	var focus kernel.FocusMode
	if ent.ID == ws.ActiveActorID {
		focus = ws.Focus
	}
	next := modern.EvaluateEarnedTraits(modern.EarnedTraitInput{
		AgeYears:       pc.AgeYears,
		Education:      ent.BaseStats["core:stat:education"],
		Health:         ent.BaseStats[statHealth],
		Stress:         ent.BaseStats[statStress],
		Reputation:     ent.BaseStats["core:stat:reputation"],
		DegreesCount:   len(pc.Degrees),
		CareerRung:     careerRung,
		TenureMonths:   tenureMonths,
		Employed:       employed,
		ChronicBurnout: pc.ChronicBurnout,
		LivingFriends:  livingFriends,
		HasInvestments: hasInvestments,
		NetWorthUSD:    netWorthUSD,
		Focus:          focus,
		SchoolStatus:   pc.SchoolStatus,
	})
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

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxAmount(a, b kernel.Amount) kernel.Amount {
	if a > b {
		return a
	}
	return b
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
