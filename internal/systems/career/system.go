package career

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const (
	statHealth     kernel.StatID = "core:stat:health"
	statStress     kernel.StatID = "core:stat:stress"
	statEducation  kernel.StatID = "core:stat:education"
	statReputation kernel.StatID = "core:stat:reputation"
	statEfficiency kernel.StatID = "modern:stat:efficiency"
)

// System handles employment payroll, 3-rule international tax residency withholding,
// Garden Leave / Severance payouts, dual-track IC/Management promotions & forks,
// interactive layoff notices, active job-search recruiter invites, and bankruptcy layoffs.
type System struct {
	careers             map[string]modern.CareerDef
	careerIDs           []string
	faculties           map[string]modern.FacultyDef
	facultyList         []modern.FacultyDef
	contentFilter       string
	leaveOutFrightening bool
}

// SetContentFilter configures non-serialized classroom mode (suppresses workplace harassment interrupts).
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

// SetLeaveOutFrightening configures non-serialized suppression of frightening scenes (suppresses workplace harassment).
func (s *System) SetLeaveOutFrightening(v bool) {
	if s != nil {
		s.leaveOutFrightening = v
	}
}

func New() *System { return &System{} }

// WithCatalog injects pack-loaded CareerDef and FacultyDef definitions without violating the package DAG.
func (s *System) WithCatalog(careers []modern.CareerDef, faculties []modern.FacultyDef) *System {
	s.careers = make(map[string]modern.CareerDef, len(careers))
	s.careerIDs = make([]string, 0, len(careers))
	for _, c := range careers {
		s.careers[c.ID] = c
		s.careerIDs = append(s.careerIDs, c.ID)
	}
	slices.Sort(s.careerIDs)
	s.faculties = make(map[string]modern.FacultyDef, len(faculties))
	s.facultyList = make([]modern.FacultyDef, 0, len(faculties))
	for _, f := range faculties {
		s.faculties[f.ID] = f
		s.facultyList = append(s.facultyList, f)
	}
	slices.SortFunc(s.facultyList, func(a, b modern.FacultyDef) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return s
}

func (*System) Name() string        { return "career" }
func (*System) Phase() kernel.Phase { return kernel.PhasePlayer }

// Subscribe wires EventBus handlers for employer bankruptcy layoffs and atomic currency redenomination.
func (s *System) Subscribe(bus *kernel.EventBus) {
	bus.Subscribe(modern.EventFirmBankrupt, s.onFirmBankrupt)
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
}

func (s *System) onFirmBankrupt(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.FirmBankruptPayload)
	if !ok {
		return nil
	}
	ws := ctx.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		cc, has, err := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
		if err != nil || !has || cc.EmployerID != p.FirmID {
			continue
		}
		oldCareer := cc
		clearCareerFields(&cc)
		for _, edge := range ws.Graph.Outgoing(pid, kernel.RelEmployedBy) {
			ws.Graph.Remove(edge.ID)
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, cc); err != nil {
			return err
		}
		if pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson); hasPC {
			pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, oldCareer, ws.Clock.Tick, 0)
			forfeitEmployerRSUs(ws, pid, p.FirmID)
			if pid == ws.ActiveActorID {
				pc.LastLayoffTick = ws.Clock.Tick
				pc.LastLayoffSalaryLocal = oldCareer.MonthlySalary
				pc.LastLayoffInvoluntary = true
				shock := modern.StressEventShock(18.0, pc.Innate, pc.CongenitalTraits, pc.CrisisAdaptation)
				ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+shock, 0, 100)
				pc.ActiveTraumas = modern.UpsertTrauma(pc.ActiveTraumas, modern.StressTrauma{
					ID:          fmt.Sprintf("bankrupt_layoff:%d", p.FirmID),
					Kind:        "bankruptcy_layoff",
					SourceKey:   "modern.cause.distress",
					TargetID:    p.FirmID,
					InitialLoad: 12.0,
					HalfLifeMo:  3.0,
					StartTick:   ws.Clock.Tick,
					ExpiresTick: ws.Clock.Tick + 9,
				}, ws.Clock.Tick)
				pc.CrisisAdaptation = modern.BumpCrisisAdaptation(pc.CrisisAdaptation, 0.35)
				if pc.PendingLayoff == nil {
					s.enqueueLayoffNotice(ctx, ent, &pc, oldCareer, p.FirmID, 4, true)
				}
			}
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
		}
		if pid == ws.ActiveActorID {
			cause := kernel.NewTextRef("modern.cause.distress", nil)
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.job_lost", nil), &cause)
		}
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventJobLost,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: pid,
			Payload:  modern.JobLostPayload{PersonID: pid, FirmID: p.FirmID},
		})
	}
	return nil
}

func (*System) onRedenominate(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.CurrencyRedenominatedPayload)
	if !ok || p.Factor <= 1 {
		return nil
	}
	ws := ctx.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil {
			continue
		}
		if cc, has, err := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); err == nil && has && cc.Currency == p.Currency {
			carDirty := false
			if cc.MonthlySalary > 0 {
				if scaled, mErr := kernel.MulDiv(cc.MonthlySalary, 1, p.Factor); mErr == nil {
					cc.MonthlySalary = max(scaled, 1)
					carDirty = true
				}
			}
			if cc.BaseMonthlySalary > 0 {
				if scaledBase, bErr := kernel.MulDiv(cc.BaseMonthlySalary, 1, p.Factor); bErr == nil {
					cc.BaseMonthlySalary = max(scaledBase, 1)
					carDirty = true
				}
			}
			if cc.ExpatStipendMonthly > 0 {
				if scaledStipend, sErr := kernel.MulDiv(cc.ExpatStipendMonthly, 1, p.Factor); sErr == nil {
					cc.ExpatStipendMonthly = max(scaledStipend, 1)
					carDirty = true
				}
			}
			if carDirty {
				if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, cc); err != nil {
					return err
				}
			}
		}
		if pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson); err == nil && hasPC {
			dirty := false
			if pc.SeveranceCurrency == p.Currency && pc.SeveranceMonthlyAmt > 0 {
				if scaled, mErr := kernel.MulDiv(pc.SeveranceMonthlyAmt, 1, p.Factor); mErr == nil {
					pc.SeveranceMonthlyAmt = max(scaled, 1)
					dirty = true
				}
			}
			if pc.ActiveInterview != nil && pc.ActiveInterview.Currency == p.Currency && pc.ActiveInterview.EstSalary > 0 {
				if scaled, mErr := kernel.MulDiv(pc.ActiveInterview.EstSalary, 1, p.Factor); mErr == nil {
					pc.ActiveInterview.EstSalary = max(scaled, 1)
					dirty = true
				}
			}
			if pc.PendingLayoff != nil && pc.PendingLayoff.Currency == p.Currency {
				if scaled, mErr := kernel.MulDiv(pc.PendingLayoff.SeveranceMonthly, 1, p.Factor); mErr == nil && pc.PendingLayoff.SeveranceMonthly > 0 {
					pc.PendingLayoff.SeveranceMonthly = max(scaled, 1)
					dirty = true
				}
				if scaled, mErr := kernel.MulDiv(pc.PendingLayoff.MonthlySalary, 1, p.Factor); mErr == nil && pc.PendingLayoff.MonthlySalary > 0 {
					pc.PendingLayoff.MonthlySalary = max(scaled, 1)
					dirty = true
				}
			}
			if pc.PendingPromotionFork != nil && pc.PendingPromotionFork.Currency == p.Currency {
				if scaled, mErr := kernel.MulDiv(pc.PendingPromotionFork.ICSalary, 1, p.Factor); mErr == nil && pc.PendingPromotionFork.ICSalary > 0 {
					pc.PendingPromotionFork.ICSalary = max(scaled, 1)
					dirty = true
				}
				if scaled, mErr := kernel.MulDiv(pc.PendingPromotionFork.MgmtSalary, 1, p.Factor); mErr == nil && pc.PendingPromotionFork.MgmtSalary > 0 {
					pc.PendingPromotionFork.MgmtSalary = max(scaled, 1)
					dirty = true
				}
			}
			if dirty {
				if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
					return err
				}
			}
		}
	}
	for i := range ws.PendingInterrupts {
		intr := &ws.PendingInterrupts[i]
		if intr.Resource != p.Currency {
			continue
		}
		if intr.Amount > 0 {
			if scaled, mErr := kernel.MulDiv(intr.Amount, 1, p.Factor); mErr == nil {
				intr.Amount = max(scaled, 1)
			}
		}
		rescaleTextRefMoney(&intr.Title, p.Currency, p.Factor)
		rescaleTextRefMoney(&intr.Body, p.Currency, p.Factor)
		for j := range intr.Choices {
			rescaleTextRefMoney(&intr.Choices[j].Label, p.Currency, p.Factor)
		}
	}
	return nil
}

func rescaleTextRefMoney(ref *kernel.TextRef, ccy kernel.ResourceID, factor int64) {
	if ref == nil || len(ref.Params) == 0 || factor <= 1 {
		return
	}
	for k, pv := range ref.Params {
		if pv.Kind == kernel.ParamMoney && pv.Money != nil && pv.Money.Resource == ccy && pv.Money.Amount > 0 {
			if scaled, err := kernel.MulDiv(pv.Money.Amount, 1, factor); err == nil {
				pv.Money.Amount = max(scaled, 1)
				ref.Params[k] = pv
			}
		}
	}
}

func clearCareerFields(cc *modern.CareerComponent) {
	if cc == nil {
		return
	}
	*cc = modern.CareerComponent{}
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

		// 1. 3-Rule International Tax Residency (standalone fallback when migration.System is not running).
		if len(pc.PresenceWindow) == 0 {
			pc.ResidencyMonths++
			if pc.ResidencyMonths >= 6 && pc.ResidenceCountryID != 0 {
				pc.TaxResidencyCountryID = pc.ResidenceCountryID
			} else if pc.TaxResidencyCountryID == 0 {
				if pc.CitizenshipCountryID != 0 {
					pc.TaxResidencyCountryID = pc.CitizenshipCountryID
				} else {
					pc.TaxResidencyCountryID = pc.ResidenceCountryID
				}
			}
		}

		// 1b. Monthly Garden Leave / Severance payout (strictly SFC conserved, taxed normally).
		if pc.SeveranceMonthsLeft > 0 && pc.SeveranceMonthlyAmt > 0 && pc.SeveranceCurrency != "" {
			s.paySeveranceInstallment(ctx, pid, &pc)
		}

		// 2. Active actor focus progression & side-hustle payouts/remittances.
		career, hasCareer, err := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
		if err != nil {
			return err
		}
		hc, hasHC, _ := kernel.BorrowComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth)
		onMilitaryPause := modern.IsInFullTimeConscription(pc.Conscription) || pc.Conscription.JobPausedForService
		onSabbatical := (hasHC && hc.SabbaticalUntilTick > ws.Clock.Tick) || onMilitaryPause
		onMedicalLeave := hasHC && hc.MedicalLeaveUntilTick > ws.Clock.Tick && !onSabbatical
		onParentalLeave := pc.ParentalLeaveUntilTick > ws.Clock.Tick && !onSabbatical && !onMedicalLeave

		var carPtr *modern.CareerComponent
		if hasCareer && career.EmployerID != 0 {
			carPtr = &career
		}
		agg := s.itemEffects(ctx, ent, pc, carPtr)
		if pid == ws.ActiveActorID {
			s.applyFocus(ws.Focus, ent, &career, hasCareer && !onSabbatical && !onMedicalLeave && !onParentalLeave, pc, agg)
			// 2b. Hybrid Active Job-Search & Stage 2 Interview progression.
			s.tickJobSearchAndInterviews(ctx, ent, &pc, career, hasCareer)
		}
		canWorkOrDues := !pc.Retired && pc.LegalStatus != modern.LegalStatusIncarcerated
		if canWorkOrDues {
			s.processSideHustle(ctx, ent, &pc, agg)
		}
		s.processRSUVesting(ctx, pid, pc, career, hasCareer)

		// Trade Union / Professional Association monthly dues billing (employed & unemployed members >= 18).
		if canWorkOrDues && pc.UnionActive && pc.AgeYears >= 18 {
			var unionCC modern.CountryComponent
			var hasUnionCC bool
			var scaledWage kernel.Amount
			if resCtry := ws.Entities.Get(pc.ResidenceCountryID); resCtry != nil {
				if rc, okRC, _ := kernel.GetComponent[modern.CountryComponent](resCtry, ctx.Components, modern.CompCountry); okRC {
					unionCC = rc
					hasUnionCC = true
				}
			}
			if !hasUnionCC && hasCareer && career.EmployerCountryID != 0 {
				if empCtry := ws.Entities.Get(career.EmployerCountryID); empCtry != nil {
					if ec, okEC, _ := kernel.GetComponent[modern.CountryComponent](empCtry, ctx.Components, modern.CompCountry); okEC {
						unionCC = ec
						hasUnionCC = true
					}
				}
			}
			depth := kernel.Amount(1_000_000_000)
			if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
				if city, okC, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); okC && hasUnionCC {
					scaledWage = modern.ScaledNominalAmount(city.MedianFormalWage, unionCC.CPIIndex, ws.RedenomFactor[unionCC.Currency])
					if city.MonthlyDepthUSD > depth {
						depth = city.MonthlyDepthUSD
					}
				}
			}
			if hasUnionCC && unionCC.HouseholdPoolID != 0 {
				var salary kernel.Amount
				payCcy := unionCC.Currency
				if hasCareer && career.EmployerID != 0 && career.MonthlySalary > 0 {
					salary = career.MonthlySalary
					if career.Currency != "" {
						payCcy = career.Currency
					}
				}
				dues := modern.ComputeUnionMonthlyDues(salary, scaledWage)
				if pErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, pid, unionCC.HouseholdPoolID, payCcy, unionCC.Currency, dues, depth, "union:dues"); pErr != nil {
					pc.UnionActive = false
					pc.UnionSectorID = ""
					if pid == ws.ActiveActorID {
						ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.union_lapsed", nil), nil)
					}
				}
			}
		}

		if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}

		if !hasCareer || career.EmployerID == 0 || career.MonthlySalary <= 0 {
			if hasCareer {
				if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, career); err != nil {
					return err
				}
			}
			continue
		}

		if onSabbatical {
			// Active sabbatical: $0 salary, frozen Performance, no layoff or promo rolls.
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return fmt.Errorf("save person component: %w", err)
			}
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, career); err != nil {
				return fmt.Errorf("save career component: %w", err)
			}
			continue
		}

		if !onMedicalLeave && !onParentalLeave {
			if hasPlayerSelfManagedBusiness(ws, ctx.Components, pid) && (pid != ws.ActiveActorID || ws.Focus != kernel.FocusGrindCareer) {
				career.Performance = kernel.Clamp(career.Performance-2.5, 0, 100)
			}
			if pc.ActiveSideHustle != "" && pc.BandwidthUsed > pc.BandwidthCap {
				career.Performance = kernel.Clamp(career.Performance-1.0, 0, 100)
			}
			if agg.WorkPerfMonthly > 0 {
				career.Performance = kernel.Clamp(career.Performance+agg.WorkPerfMonthly, 0, 100)
			}
			if !agg.HasGridResilient && (career.RemoteTier != modern.RemoteOnsite || career.SectorID == "tech" || career.SectorID == "finance" || career.TrackID == "science" || career.SectorID == "legal") {
				if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil && cEnt.BaseStats != nil {
					if stab, hasStab := cEnt.BaseStats["modern:stat:stability"]; hasStab && stab < 62 {
						career.Performance = kernel.Clamp(career.Performance-0.25, 0, 100)
					}
				}
			}
			if modern.IsDancerCareer(career.CareerDefID) {
				if drag := modern.DancerMonthlyPerfDrag(pc.AgeYears); drag > 0 {
					career.Performance = kernel.Clamp(career.Performance-drag, 0, 100)
				}
			}
			if modern.IsProAthleteCareer(career.CareerDefID) {
				var hcPtr *modern.HealthComponent
				if hasHC {
					hcPtr = hc
				}
				cut, err := tickProCompetitiveCareer(ctx, ent, pid, &pc, &career, hcPtr, proCompetitiveSpec{
					isEsports:       false,
					minCutAge:       28,
					repGainRung3:    0.60,
					repGainRung4:    1.00,
					rngTag:          "athlete_cut_v2190",
					cutChronicleKey: "modern.chron.pro_athlete_aging_cut",
					monthlyDrag:     modern.ProAthleteMonthlyPerfDrag,
					peakRungPtr:     func(h *modern.HobbiesComponent) *int { return &h.ProAthletePeakRung },
				})
				if err != nil {
					return err
				}
				if cut {
					continue
				}
			}
			if modern.IsEsportsProCareer(career.CareerDefID) {
				var hcPtrE *modern.HealthComponent
				if hasHC {
					hcPtrE = hc
				}
				cut, err := tickProCompetitiveCareer(ctx, ent, pid, &pc, &career, hcPtrE, proCompetitiveSpec{
					isEsports:       true,
					minCutAge:       23,
					repGainRung3:    0.50,
					repGainRung4:    0.85,
					rngTag:          "esports_cut_v2190",
					cutChronicleKey: "modern.chron.esports_aging_cut",
					monthlyDrag:     modern.EsportsMonthlyPerfDrag,
					peakRungPtr:     func(h *modern.HobbiesComponent) *int { return &h.ProEsportsPeakRung },
				})
				if err != nil {
					return err
				}
				if cut {
					continue
				}
			}
		}

		// 3. Output efficiency modifier (burnout / max-stress -25% debuff, T3 onsite -5% fatigue, v5.0.0 FTE & ZAF Eskom).
		effMult := ws.Modifiers.EvalValue([]kernel.EntityID{pid}, statEfficiency, 1.0, 0.5, 1.5, true)
		if !onSabbatical && !onMedicalLeave && !onParentalLeave && pc.PregnancyMonthsLeft >= 1 && pc.PregnancyMonthsLeft <= 3 && career.RemoteTier == modern.RemoteOnsite {
			effMult *= 0.95
		}
		if fteBps := modern.EffectiveWorkFTEBps(pc); fteBps < 10_000 {
			effMult *= float64(fteBps) / 10_000.0
		}
		if empISO := s.countryISO3(ctx, career.EmployerCountryID, pc.ResidenceCountryID); empISO == "ZAF" {
			effMult *= modern.EskomLoadSheddingEfficiencyMult(empISO, agg.HasGridResilient)
		}
		effBps := int64(math.Round(effMult * 10_000))
		grossSalary, err := kernel.MulDiv(career.MonthlySalary, effBps, 10_000)
		if err != nil || grossSalary <= 0 {
			grossSalary = career.MonthlySalary
		}
		// v2.17.0 G3: Commodity-indexed pay (±15-25%) for agritech, mining, and energy tracks.
		if !onSabbatical && !onMedicalLeave && !onParentalLeave && modern.IsCommodityIndexedTrack(career.TrackID, career.SectorID) {
			cmdMult := modern.CommodityCycleMultiplier(ws, ctx.Components, career.EmployerCountryID)
			grossSalary = modern.ApplyCommodityCycleToAmount(grossSalary, cmdMult)
		}
		if onMedicalLeave {
			payRatio := kernel.Clamp(hc.MedicalLeavePayRatio, 0, 1)
			payBps := int64(math.Round(payRatio * 10_000))
			if payBps <= 0 {
				grossSalary = 0
			} else if sickPay, pErr := kernel.MulDiv(grossSalary, payBps, 10_000); pErr == nil {
				grossSalary = sickPay
			}
		} else if onParentalLeave {
			payRatio := kernel.Clamp(pc.ParentalLeavePayRatio, 0, 1)
			payBps := int64(math.Round(payRatio * 10_000))
			if payBps <= 0 {
				grossSalary = 0
			} else if parPay, pErr := kernel.MulDiv(grossSalary, payBps, 10_000); pErr == nil {
				grossSalary = parPay
			}
		}

		// 4. SFC Salary & Expat Stipend Transfers: Employer firm -> Person.
		// v2.11.0 N2 Payroll Integrity: when a real employer firm (with CompFirm) lacks cash, pay available
		// cash and record payroll arrears + distress escalation instead of masking insolvency via HouseholdPoolID.
		var netSalary kernel.Amount
		if grossSalary > 0 {
			txReason := "career:salary"
			if onParentalLeave {
				txReason = "career:parental_leave"
			}
			paidSalary := kernel.Amount(0)
			var handledRealFirm bool
			if career.EmployerID != 0 {
				if fEnt := ws.Entities.Get(career.EmployerID); fEnt != nil && fEnt.Alive {
					if empFC, hasEmpFC, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); hasEmpFC {
						handledRealFirm = true
						firmBal := ws.Ledger.Balance(career.EmployerID, career.Currency)
						if firmBal >= grossSalary {
							if err := ws.Ledger.Transfer(ws.Clock.Tick, career.EmployerID, pid, career.Currency, grossSalary, txReason, false); err == nil {
								paidSalary = grossSalary
								if empFC.PayrollArrearsStreak > 0 {
									empFC.PayrollArrearsStreak = 0
									_ = kernel.SetComponent(fEnt, ctx.Components, modern.CompFirm, empFC)
								}
							}
						} else {
							if firmBal > 0 {
								if err := ws.Ledger.Transfer(ws.Clock.Tick, career.EmployerID, pid, career.Currency, firmBal, txReason, false); err == nil {
									paidSalary = firmBal
								}
							}
							shortfall := grossSalary - paidSalary
							if shortfall > 0 {
								empFC.PayrollArrears += shortfall
								empFC.PayrollArrearsStreak++
								empFC.DistressStreak++
								_ = kernel.SetComponent(fEnt, ctx.Components, modern.CompFirm, empFC)
								if pid == ws.ActiveActorID {
									ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+4.0, 0, 100)
									ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.payroll_arrears", map[string]kernel.ParamValue{
										"Firm":   kernel.EntityParam(career.EmployerID),
										"Amount": kernel.MoneyValParam(shortfall, career.Currency),
									}), nil)
								}
							}
						}
					}
				}
			}
			if !handledRealFirm {
				payerID, allowOD := resolveFirmOrPoolPayer(ctx, career.EmployerID, career.EmployerCountryID, pc.ResidenceCountryID, career.Currency, grossSalary)
				if payerID != 0 {
					if err := ws.Ledger.Transfer(ws.Clock.Tick, payerID, pid, career.Currency, grossSalary, txReason, allowOD); err == nil {
						paidSalary = grossSalary
					}
				}
			}
			grossSalary = paidSalary

			// 5. Tax Residency Personal Income Tax Withholding & Mandatory Payroll Pension Contributions.
			if grossSalary > 0 {
				netSalary = s.withholdIncomeTax(ctx, pid, pc, career.Currency, grossSalary)
				if !onSabbatical && !onMedicalLeave {
					netSalary = s.applyPayrollPensionContribution(ctx, pid, &pc, career.Currency, career.EmployerID, career.EmployerCountryID, grossSalary, netSalary)
				}
			}
		}
		if !onSabbatical && !onMedicalLeave && !onParentalLeave && career.ExpatStipendMonthsLeft > 0 && career.ExpatStipendMonthly > 0 {
			stPayer, stOD := resolveFirmOrPoolPayer(ctx, career.EmployerID, career.EmployerCountryID, pc.ResidenceCountryID, career.Currency, career.ExpatStipendMonthly)
			if stPayer != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, stPayer, pid, career.Currency, career.ExpatStipendMonthly, "career:expat_stipend", stOD)
			}
			career.ExpatStipendMonthsLeft--
		}

		// 6. Country-calibrated wage garnishment during bankruptcy (v2.18.0 H3: US CCPA, DE Pfändungsfreigrenze, JP 25%, RU 50/70%).
		if netSalary > 0 && ws.Clock.Tick < pc.BankruptUntilTick {
			if resCountry := ws.Entities.Get(pc.ResidenceCountryID); resCountry != nil {
				if resCC, ok, _ := kernel.GetComponent[modern.CountryComponent](resCountry, ctx.Components, modern.CompCountry); ok && resCC.HouseholdPoolID != 0 {
					var scaledMedWage kernel.Amount
					if resCity := ws.Entities.Get(pc.ResidenceCityID); resCity != nil {
						if cityComp, hasCity, _ := kernel.GetComponent[modern.CityComponent](resCity, ctx.Components, modern.CompCity); hasCity {
							scaledMedWage = modern.ScaledNominalAmount(cityComp.MedianFormalWage, resCC.CPIIndex, ws.RedenomFactor[resCC.Currency])
						}
					}
					if garnish := modern.ComputeCountryWageGarnishment(resCC.ISO3, modern.GarnishKindBankruptcy, netSalary, scaledMedWage); garnish > 0 {
						_ = ws.Ledger.Transfer(ws.Clock.Tick, pid, resCC.HouseholdPoolID, career.Currency, garnish, "bankruptcy:garnish", false)
					}
				}
			}
		}
		// 6b. v2.18.0 H1: Formal payroll auto-onboards unbanked/mobile_money workers to formal_bank if birth is legally registered!
		if netSalary > 0 && career.EmployerID != 0 && pc.IsBirthRegistered() && modern.EffectiveBankingTier(pc) != modern.BankingTierFormalBank {
			pc.BankingTier = modern.BankingTierFormalBank
			if pid == ws.ActiveActorID {
				ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.payroll_bank_onboard", nil), nil)
			}
		}

		// 7. Tenure, MNC continuity, timezone desync friction, career history, layoff hazard, and promotions.
		if career.BaseMonthlySalary <= 0 {
			career.BaseMonthlySalary = career.MonthlySalary
		}
		career.TenureMonths++
		firmDistress := 0
		isMNCFirm := false
		if fEnt := ws.Entities.Get(career.EmployerID); fEnt != nil {
			if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); hasF {
				firmDistress = fc.DistressStreak
				isMNCFirm = fc.MNCGroupID != ""
			}
		}
		if isMNCFirm {
			career.CumulativeMNCMonths++
		}
		var tzLayoffFriction float64
		if career.EmployerCountryID != 0 && pc.ResidenceCountryID != 0 && career.EmployerCountryID != pc.ResidenceCountryID &&
			(career.RemoteTier == modern.RemoteGlobal || career.RemoteTier == modern.RemoteRegional) {
			if tzDiff, okTZ := countryTZDiff(ctx, career.EmployerCountryID, pc.ResidenceCountryID); okTZ {
				tzStress, tzPerfCap, _, tzLay := modern.TimezoneDesyncPenalty(tzDiff)
				if tzStress > 0 {
					ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+tzStress, 0, 100)
				}
				if tzPerfCap < 100 && career.Performance > tzPerfCap {
					career.Performance = tzPerfCap
				}
				tzLayoffFriction = tzLay
			}
		}
		pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, career, ws.Clock.Tick, 1)
		if pid == ws.ActiveActorID && career.TrackID != "" && !onMedicalLeave && !onParentalLeave {
			lat := modern.EffectiveLatentAptitudes(pc, ws.Seed, pid)
			if vDelta := modern.VocationAlignmentStressDelta(lat, career.TrackID); vDelta != 0 {
				ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+vDelta*0.45, 0, 100)
			}
			if career.TenureMonths > 0 && career.TenureMonths%12 == 0 {
				ax := modern.PrimaryAxisForTrack(career.TrackID)
				pc.AptitudeDiscovery, _, _ = modern.AdvanceAptitudeDiscovery(pc.AptitudeDiscovery, ax)
			}
		}
		if career.TrackID == "military" && career.TenureMonths >= 12 {
			if ent.Tags == nil {
				ent.Tags = make(map[string]bool)
			}
			ent.Tags[modern.TagVeteranService] = true
		}

		// v1.1.0 Structured Clinical Residency (Ординатура) & Legal Clerkship (Referendariat / Articling) progression.
		if modern.IsResidencyRole(career.CareerDefID) {
			workISO3 := s.countryISO3(ctx, career.EmployerCountryID, pc.ResidenceCountryID)
			resTrack := "general"
			if career.CareerDefID == "surgical_resident" {
				resTrack = "surgery"
			}
			reqMo := modern.ResidencyDurationMonthsForCountry(workISO3, resTrack)
			if pc.ClinicalTraining == nil {
				pc.ClinicalTraining = &modern.ClinicalTrainingProgress{
					Track:          resTrack,
					CountryISO3:    workISO3,
					RequiredMonths: reqMo,
					StartedTick:    ws.Clock.Tick,
				}
			} else if resTrack == "surgery" && pc.ClinicalTraining.Track != "surgery" {
				pc.ClinicalTraining.Track = "surgery"
				pc.ClinicalTraining.RequiredMonths = reqMo
				pc.ClinicalTraining.Completed = pc.ClinicalTraining.SurgicalCompleted
			}
			pc.ClinicalTraining.CompletedMonths++
			if !pc.ClinicalTraining.Completed && pc.ClinicalTraining.CompletedMonths >= pc.ClinicalTraining.RequiredMonths {
				pc.ClinicalTraining.Completed = true
				pc.ClinicalTraining.CompletedTick = ws.Clock.Tick
				if pc.ClinicalTraining.Track == "surgery" {
					pc.ClinicalTraining.SurgicalCompleted = true
				}
				if pid == ws.ActiveActorID {
					trackKey := "modern.spec.general_med"
					if pc.ClinicalTraining.Track == "surgery" {
						trackKey = "modern.spec.surgery"
					}
					ctx.RecordChronicle("career", kernel.NewTextRef("modern.chronicle.residency_completed", map[string]kernel.ParamValue{
						"Track": kernel.RefParam(kernel.NewTextRef(trackKey, nil)),
					}), nil)
				}
			}
		}
		if modern.IsLegalClerkshipRole(career.CareerDefID) || (career.TrackID == "law" && career.Rung >= 2) {
			workISO3 := s.countryISO3(ctx, career.EmployerCountryID, pc.ResidenceCountryID)
			reqMo := modern.LegalClerkshipDurationMonthsForCountry(workISO3)
			if reqMo > 0 || modern.IsLegalClerkshipRole(career.CareerDefID) {
				targetMo := reqMo
				if targetMo <= 0 {
					targetMo = 12
				}
				if pc.LegalTraining == nil {
					pc.LegalTraining = &modern.LegalTrainingProgress{
						Profile:        modern.LegalQualificationProfileForCountry(workISO3),
						CountryISO3:    workISO3,
						RequiredMonths: targetMo,
						StartedTick:    ws.Clock.Tick,
					}
				}
				pc.LegalTraining.CompletedMonths++
				if !pc.LegalTraining.Completed && pc.LegalTraining.CompletedMonths >= pc.LegalTraining.RequiredMonths {
					pc.LegalTraining.Completed = true
					pc.LegalTraining.CompletedTick = ws.Clock.Tick
					if pid == ws.ActiveActorID {
						ctx.RecordChronicle("career", kernel.NewTextRef("modern.chronicle.legal_clerkship_completed", map[string]kernel.ParamValue{
							"Months": kernel.IntParam(int64(pc.LegalTraining.RequiredMonths)),
						}), nil)
					}
				}
			}
		}

		if onMedicalLeave || onParentalLeave {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return fmt.Errorf("save person component: %w", err)
			}
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, career); err != nil {
				return fmt.Errorf("save career component: %w", err)
			}
			continue
		}

		empUnemp := 0.0
		var empCC modern.CountryComponent
		var hasEmpCC bool
		if empCtry := ws.Entities.Get(career.EmployerCountryID); empCtry != nil {
			empUnemp = empCtry.BaseStats["modern:stat:unemployment"]
			empCC, hasEmpCC, _ = kernel.GetComponent[modern.CountryComponent](empCtry, ctx.Components, modern.CompCountry)
		}
		if hasEmpCC && empCC.CPIIndex > 0 {
			if career.LastCOLACPIIndex <= 0 || career.LastCOLACPIIndex > empCC.CPIIndex*100.0 {
				career.LastCOLACPIIndex = empCC.CPIIndex
			}
		}

		// v2.17.0 G4: Military service months, aviator flight hours, GI-Bill, 20-year pension vesting,
		// and Officer Promotion Boards with Up-or-Out separation.
		if s.applyV2170MilitaryCareerTick(ctx, ent, pid, &pc, &career, empCC, hasEmpCC) {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return fmt.Errorf("save person component: %w", err)
			}
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, career); err != nil {
				return fmt.Errorf("save career component: %w", err)
			}
			continue
		}

		// 7a. Monthly restructuring layoff hazard (respects 12m healthy grace for all hires, 6m distressed active grace & 12m post-layoff cooldown unless firm nears bankruptcy).
		cooldownOK := pid != ws.ActiveActorID || pc.LastLayoffTick == 0 || ws.Clock.Tick-pc.LastLayoffTick >= 12
		healthyBaseline := firmDistress < 2 && empUnemp < 0.12
		minGrace := 6
		if healthyBaseline {
			minGrace = 12
		}
		tenureGraceOK := (!healthyBaseline && pid != ws.ActiveActorID) || career.TenureMonths >= minGrace
		cDefLayoff, hasDefLayoff := s.careers[career.CareerDefID]
		isLayoffImmune := modern.IsJudicialRole(career.CareerDefID) || modern.IsCommissionedOfficerRole(career.CareerDefID) || (hasDefLayoff && cDefLayoff.LayoffImmune)
		if !isLayoffImmune && pc.PendingLayoff == nil && (firmDistress >= 5 || (tenureGraceOK && cooldownOK)) {
			roleRisk := 0.03
			if hasDefLayoff && cDefLayoff.LayoffRisk > 0 {
				roleRisk = cDefLayoff.LayoffRisk
			}
			hazard := modern.LayoffHazardWithRoleAndEPL(empUnemp, firmDistress, career.Rung, roleRisk, empCC.LayoffEPLMult, career.Performance, pc.Innate, pc.CongenitalTraits)
			if tzLayoffFriction > 0 {
				hazard = kernel.Clamp(hazard+tzLayoffFriction, 0, 0.95)
			}
			if career.Performance < 45 && firmDistress > 0 && career.TenureMonths >= 6 {
				hazard = kernel.Clamp(hazard+0.02, 0, 0.95)
			}
			if hasHC {
				if modern.HasActiveHabitStage(hc, modern.HabitAlcohol, modern.HabitStageDependent) {
					hazard = kernel.Clamp(hazard+0.015, 0, 0.95)
				}
				if modern.HasActiveHabitStage(hc, modern.HabitSubstance, modern.HabitStageDependent) {
					hazard = kernel.Clamp(hazard+0.04, 0, 0.95)
				}
			}
			macroShock := false
			if _, mr, okMR := modern.FindMacroRegime(ws, ctx.Components); okMR {
				if _, hasCredit := modern.HasActiveShock(mr, modern.ShockCreditCrisis, career.EmployerCountryID); hasCredit {
					hazard = kernel.Clamp(hazard*1.5, 0, 0.95)
					macroShock = true
				}
				if _, hasEnergy := modern.HasActiveShock(mr, modern.ShockEnergy, career.EmployerCountryID); hasEnergy {
					macroShock = true
				}
			}
			hazard = kernel.Clamp(hazard*modern.UnionLayoffHazardMult(pc.UnionActive, pc.UnionSectorID, career.SectorID)*modern.CrisisHazardMultiplier(pc.CrisisAdaptation), 0, 0.95)
			// v5.0.0: 6-axis structural bias layoff log-odds (zero-centered, union-damped 35%).
			if empCC.ISO3 != "" {
				var empCity modern.CityComponent
				if ecEnt := ws.Entities.Get(career.EmployerCityID); ecEnt != nil {
					empCity, _, _ = kernel.GetComponent[modern.CityComponent](ecEnt, ctx.Components, modern.CompCity)
				}
				isMNC := false
				if fEnt := ws.Entities.Get(career.EmployerID); fEnt != nil {
					if fc, okF, _ := kernel.BorrowComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); okF {
						isMNC = fc.MNCGroupID != ""
					}
				}
				bOut := modern.EvaluateStructuralBias(modern.BuildBiasContext(ws, ctx.Components, ent, pc, empCity, empCC, career.SectorID, career.Rung, isMNC, s.contentFilter, s.leaveOutFrightening))
				if math.Abs(bOut.LayoffLogOdds) > 1e-4 {
					hazard = modern.ComputeLogOddsProb(hazard, []modern.LogOddsFactor{{LogOddsDelta: bOut.LayoffLogOdds}}, 0.0005, 0.95)
				}
			}
			if hazard > 0 {
				if kernel.SplitRNG(ws.Seed, "career_layoff", pid, ws.Clock.Tick).Float64() < hazard {
					if pid == ws.ActiveActorID {
						// Blocking interactive layoff event with Garden Leave / Severance / Transfer options!
						pc.LastLayoffTick = ws.Clock.Tick
						pc.LastLayoffSalaryLocal = career.MonthlySalary
						pc.LastLayoffInvoluntary = true
						if empCC.HealthcareRegime == modern.HealthRegimeMEP && pc.COBRAMonthsLeft <= 0 {
							pc.COBRACoverageKind = modern.HealthCoverageCOBRA
							pc.COBRAMonthsLeft = modern.COBRAMaxWindowMonth
						}
						adaptBump := 0.20
						if macroShock {
							adaptBump = 0.35
						}
						pc.CrisisAdaptation = modern.BumpCrisisAdaptation(pc.CrisisAdaptation, adaptBump)
						s.enqueueLayoffNotice(ctx, ent, &pc, career, career.EmployerID, firmDistress, false)
						if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
							return fmt.Errorf("save person layoff context: %w", err)
						}
						if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, career); err != nil {
							return fmt.Errorf("save career component: %w", err)
						}
						continue
					}
					// Non-active NPC/peer immediate restructuring layoff.
					pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, career, ws.Clock.Tick, 0)
					oldFirmID := career.EmployerID
					decrementEmployerHeadcount(ws, ctx.Components, oldFirmID)
					forfeitEmployerRSUs(ws, pid, oldFirmID)
					clearCareerFields(&career)
					for _, edge := range ws.Graph.Outgoing(pid, kernel.RelEmployedBy) {
						ws.Graph.Remove(edge.ID)
					}
					ctx.Bus.Emit(kernel.Event{
						Type:     modern.EventJobLost,
						Tick:     ws.Clock.Tick,
						Seq:      ws.NextEventSeq(),
						SourceID: pid,
						Payload:  modern.JobLostPayload{PersonID: pid, FirmID: oldFirmID},
					})
					if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
						return fmt.Errorf("save person career history: %w", err)
					}
					if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, career); err != nil {
						return fmt.Errorf("save career component: %w", err)
					}
					continue
				}
			}
		}

		// 7a2. Annual partial employer inflation COLA (55%–80% healthy pass-through when lagging CPI >= 2%).
		if career.TenureMonths > 0 && career.TenureMonths%12 == 0 && hasEmpCC && empCC.CPIIndex > 0 && career.LastCOLACPIIndex > 0 {
			if infRatio := modern.ComputeCOLAGap(empCC.CPIIndex, career.LastCOLACPIIndex); infRatio >= 0.02 {
				// v2.19.0 I5: Phillips-curve COLA pass-through explicitly wiring UnionActive.
				pt := modern.PhillipsCurveCOLAPassThrough(empUnemp, empCC.NaturalUnemp, career.Performance, pc.UnionActive, firmDistress > 0)
				adj := kernel.Clamp(infRatio*pt, 0, 0.35)
				scaleBps := int64(math.Round((1.0 + adj) * 10_000.0))
				if s1, e1 := kernel.MulDiv(career.MonthlySalary, scaleBps, 10_000); e1 == nil && s1 > career.MonthlySalary {
					career.MonthlySalary = s1
				}
				if s2, e2 := kernel.MulDiv(career.BaseMonthlySalary, scaleBps, 10_000); e2 == nil && s2 > career.BaseMonthlySalary {
					career.BaseMonthlySalary = s2
				}
				career.LastCOLACPIIndex *= (1.0 + adj)
				if pid == ws.ActiveActorID {
					ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.cola_adjustment", map[string]kernel.ParamValue{
						"RaisePct": kernel.StrParam(fmt.Sprintf("%.1f", adj*100.0)),
						"InfPct":   kernel.StrParam(fmt.Sprintf("%.1f", infRatio*100.0)),
					}), nil)
				}
			}
		}

		// 7b. Annual performance review: dual IC/Management promotion fork or direct rung promotion.
		promotedRung := s.tryAnnualPromotion(ctx, ent, pid, &pc, &career, firmDistress)

		// 7c. v2.19.0 I5: Smooth Compa-Ratio annual merit raise (replacing discrete 5%/3%/2% step tiers), capped at 1.65x base.
		if !promotedRung && career.TenureMonths%12 == 0 && career.Performance >= 58 {
			compaRatio := 1.0
			if career.BaseMonthlySalary > 0 {
				compaRatio = float64(career.MonthlySalary) / float64(career.BaseMonthlySalary)
			}
			raiseFrac := modern.SmoothCompaRatioMeritRaise(career.Performance, compaRatio)
			raiseBps := int64(math.Round(raiseFrac * 10_000.0))
			raisePct := int64(math.Round(raiseFrac * 100.0))
			ceiling, cErr := kernel.MulDiv(career.BaseMonthlySalary, 165, 100)
			if cErr != nil || ceiling < career.BaseMonthlySalary {
				ceiling = career.BaseMonthlySalary
			}
			if raiseBps > 0 && career.MonthlySalary < ceiling {
				if raised, rErr := kernel.MulDiv(career.MonthlySalary, 10_000+raiseBps, 10_000); rErr == nil {
					if raised > ceiling {
						raised = ceiling
					}
					if raised > career.MonthlySalary {
						career.MonthlySalary = raised
						career.Performance = 55
						ctx.Bus.Emit(kernel.Event{
							Type:     modern.EventReliefShock,
							Tick:     ws.Clock.Tick,
							Seq:      ws.NextEventSeq(),
							SourceID: pid,
							Payload: modern.ReliefShockPayload{
								PersonID: pid,
								Key:      "merit_raise",
								Shock: modern.ReliefEventShock{
									ID:             "merit_raise",
									ImmediateDelta: -2.5,
									AfterglowPeak:  -2.0,
									HalfLifeMonths: 2.0,
									MaxMonths:      4,
									Source:         kernel.NewTextRef("modern.delta.stress", nil),
								},
							},
						})
						if pid == ws.ActiveActorID {
							ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.promoted", map[string]kernel.ParamValue{
								"Pct": kernel.IntParam(raisePct),
							}), nil)
						}
					}
				}
			}
		}
		// v2.19.0 I3: Role-tailored Workplace Harassment interrupt (gated under classroom & leaveOutFrightening).
		if s.contentFilter != "classroom" && !s.leaveOutFrightening && pid == ws.ActiveActorID && pc.AgeYears >= 18 && len(ws.PendingInterrupts) == 0 && career.TenureMonths >= 3 {
			harRNG := kernel.SplitRNG(ws.Seed, "work_harass_v2190", pid, ws.Clock.Tick)
			if harRNG.Float64() < 0.0025 {
				variant := modern.WorkplaceHarassmentVariantForSector(career.SectorID, career.TrackID)
				ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
					ID:         fmt.Sprintf("v2190_harass_%d_%d", pid, ws.Clock.Tick),
					StoryletID: modern.StoryletWorkplaceHarassment,
					Title:      kernel.NewTextRef("modern.storylet.v2190_workplace_harassment.title", nil),
					Body: kernel.NewTextRef("modern.storylet.v2190_workplace_harassment.body", map[string]kernel.ParamValue{
						"Variant": kernel.RefParam(kernel.NewTextRef("modern.harassment.variant."+variant, nil)),
					}),
					Choices: []kernel.InterruptChoice{
						{ID: "report_hr_union", Label: kernel.NewTextRef("modern.storylet.v2190_workplace_harassment.c_hr", nil)},
						{ID: "regulator_civil_claim", Label: kernel.NewTextRef("modern.storylet.v2190_workplace_harassment.c_legal", nil)},
						{ID: "quiet_exit", Label: kernel.NewTextRef("modern.storylet.v2190_workplace_harassment.c_exit", nil)},
					},
				})
			}
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
			return fmt.Errorf("save person component: %w", err)
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, career); err != nil {
			return fmt.Errorf("save career component: %w", err)
		}
	}
	if err := s.tickV2120OperationalVerticals(ctx); err != nil {
		return err
	}
	return s.tickV2210ArtsAndSports(ctx)
}

func (s *System) withholdIncomeTax(ctx *kernel.TickContext, pid kernel.EntityID, pc modern.PersonComponent, ccy kernel.ResourceID, gross kernel.Amount) kernel.Amount {
	return modern.WithholdIncomeTax(ctx.State, ctx.Components, pid, pc, ccy, gross)
}

func (s *System) applyPayrollPensionContribution(
	ctx *kernel.TickContext,
	pid kernel.EntityID,
	pc *modern.PersonComponent,
	salaryCcy kernel.ResourceID,
	employerID, empCountryID kernel.EntityID,
	grossSalary, netSalary kernel.Amount,
) kernel.Amount {
	ws := ctx.State
	if ws == nil || ws.Ledger == nil || pc == nil || grossSalary <= 0 {
		return netSalary
	}
	taxCountryID := pc.TaxResidencyCountryID
	if taxCountryID == 0 {
		taxCountryID = pc.ResidenceCountryID
	}
	if taxCountryID == 0 {
		return netSalary
	}
	taxCtyEnt := ws.Entities.Get(taxCountryID)
	if taxCtyEnt == nil {
		return netSalary
	}
	taxCC, ok, _ := kernel.GetComponent[modern.CountryComponent](taxCtyEnt, ctx.Components, modern.CompCountry)
	if !ok || !modern.HasHydratedPension(taxCC) {
		return netSalary
	}

	scaledTaxMedian := modern.CountryCityScaledMedianWage(ws, ctx.Components, taxCountryID, taxCC)
	contribBase := grossSalary
	if scaledTaxMedian > 0 {
		capTaxCcy := scaledTaxMedian * 3
		capSalCcy := modern.ConvertCurrencyFX(ws, capTaxCcy, taxCC.Currency, salaryCcy)
		if capSalCcy > 0 && contribBase > capSalCcy {
			contribBase = capSalCcy
		}
	}

	empBps := int64(math.Round(taxCC.PensionEmpRate * 10_000 * modern.HukouPensionAccrualMult(taxCC.ISO3, pc.SocialStratum)))
	erBps := int64(math.Round(taxCC.PensionErRate * 10_000 * modern.HukouPensionAccrualMult(taxCC.ISO3, pc.SocialStratum)))
	var empAmt, erAmt kernel.Amount
	if empBps > 0 && netSalary > 0 {
		if v, err := kernel.MulDiv(contribBase, empBps, 10_000); err == nil && v > 0 {
			empAmt = v
			if empAmt > netSalary {
				empAmt = netSalary
			}
		}
	}
	if erBps > 0 {
		if v, err := kernel.MulDiv(contribBase, erBps, 10_000); err == nil && v > 0 {
			erAmt = v
		}
	}

	isProvident := taxCC.WrapperArch == modern.WrapperMandatoryProvident
	destPool := taxCC.TreasuryID
	if isProvident {
		if cp := modern.FindCapitalMarketsPoolID(ws); cp != 0 {
			destPool = cp
		}
	}
	var creditedSalaryCcy kernel.Amount
	if destPool != 0 {
		if empAmt > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, pid, destPool, salaryCcy, empAmt, "career:pension_contrib", false); err == nil {
				netSalary -= empAmt
				if netSalary < 0 {
					netSalary = 0
				}
				creditedSalaryCcy += empAmt
			}
		}
		if erAmt > 0 {
			erPayer, erOD := resolveFirmOrPoolPayer(ctx, employerID, empCountryID, pc.ResidenceCountryID, salaryCcy, erAmt)
			if erPayer != 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, erPayer, destPool, salaryCcy, erAmt, "pension:employer_contrib", erOD); err == nil {
					creditedSalaryCcy += erAmt
				}
			}
		}
	}

	if isProvident && creditedSalaryCcy > 0 {
		pol := modern.EffectiveCountryPensionPolicy(taxCC)
		creditedLocal := modern.ConvertCurrencyFX(ws, creditedSalaryCcy, salaryCcy, taxCC.Currency)
		if creditedLocal > 0 {
			curYear := int(ws.Clock.Tick / 12)
			foundIdx := -1
			for i := range pc.RetirementAccounts {
				if pc.RetirementAccounts[i].CountryISO3 == taxCC.ISO3 {
					foundIdx = i
					break
				}
			}
			if foundIdx < 0 {
				pc.RetirementAccounts = append(pc.RetirementAccounts, modern.RetirementAccount{
					CountryISO3:      taxCC.ISO3,
					WrapperKey:       pol.WrapperKey,
					Currency:         taxCC.Currency,
					TaxTreatment:     modern.RetirementTaxTEE,
					UnlockAge:        pol.UnlockAge,
					EarlyPenaltyRate: pol.EarlyPenaltyRate,
					YTDResetYear:     curYear,
				})
				foundIdx = len(pc.RetirementAccounts) - 1
			}
			acct := &pc.RetirementAccounts[foundIdx]
			acct.Balance += creditedLocal
			acct.CostBasis += creditedLocal
		}
	}

	if taxCC.ISO3 != "" {
		if pc.PensionContribMonthsByISO == nil {
			pc.PensionContribMonthsByISO = make(map[string]int)
		}
		if pc.PensionAvgRealWageByISO == nil {
			pc.PensionAvgRealWageByISO = make(map[string]kernel.Amount)
		}
		nomTaxWage := modern.ConvertCurrencyFX(ws, contribBase, salaryCcy, taxCC.Currency)
		scale := taxCC.CPIIndex
		if scale <= 0 {
			scale = 1.0
		}
		if ws.RedenomFactor != nil && ws.RedenomFactor[taxCC.Currency] > 0 {
			scale /= ws.RedenomFactor[taxCC.Currency]
		}
		realWage := kernel.Amount(math.Round(float64(nomTaxWage) / scale))
		if realWage > 0 {
			n := pc.PensionContribMonthsByISO[taxCC.ISO3]
			prev := pc.PensionAvgRealWageByISO[taxCC.ISO3]
			newAvg := (prev*kernel.Amount(n) + realWage) / kernel.Amount(n+1)
			pc.PensionContribMonthsByISO[taxCC.ISO3] = n + 1
			pc.PensionAvgRealWageByISO[taxCC.ISO3] = newAvg
		}
	}
	return netSalary
}

func (s *System) paySeveranceInstallment(ctx *kernel.TickContext, pid kernel.EntityID, pc *modern.PersonComponent) {
	ws := ctx.State
	amt := pc.SeveranceMonthlyAmt
	payerID, allowOD := modern.ResolveSeverancePayer(ws, ctx.Components, pc.SeverancePayerID, pc.SeveranceEmployerCountryID, *pc, pc.SeveranceCurrency, amt)
	if payerID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, payerID, pid, pc.SeveranceCurrency, amt, "career:severance", allowOD); err == nil {
			_ = s.withholdIncomeTax(ctx, pid, *pc, pc.SeveranceCurrency, amt)
		}
	}
	pc.SeveranceMonthsLeft--
	if pc.SeveranceMonthsLeft <= 0 {
		pc.SeveranceMonthsLeft = 0
		pc.SeveranceMonthlyAmt = 0
		pc.SeverancePayerID = 0
		pc.SeveranceEmployerCountryID = 0
		pc.SeveranceCurrency = ""
	}
}

func (s *System) itemEffects(ctx *kernel.TickContext, ent *kernel.Entity, pc modern.PersonComponent, car *modern.CareerComponent) modern.ItemAggregateEffects {
	if ctx == nil || ent == nil || ctx.State == nil || ctx.State.Graph == nil {
		return modern.ItemAggregateEffects{}
	}
	if !ctx.State.Graph.HasOutgoingKind(ent.ID, kernel.RelOwns) {
		return modern.ItemAggregateEffects{}
	}
	var cityPtr *modern.CityComponent
	var ccPtr *modern.CountryComponent
	if cityEnt := ctx.State.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
		if city, ok, _ := kernel.BorrowComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); ok {
			cityPtr = city
		}
	}
	if cEnt := ctx.State.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, ok, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); ok {
			ccPtr = cc
		}
	}
	return modern.AggregateActorItemEffects(ctx.State, ctx.Components, ctx.Catalog, ent.ID, cityPtr, ccPtr, &pc, car)
}

func (*System) applyFocus(focus kernel.FocusMode, ent *kernel.Entity, career *modern.CareerComponent, hasCareer bool, pc modern.PersonComponent, agg modern.ItemAggregateEffects) {
	eduMult := modern.EduRateMult(pc.Innate, pc.CongenitalTraits)
	eduCap := modern.SoftCapFor(pc.Innate.Normalized().Intellect)
	socMult := modern.SocialRateMult(pc.Innate, pc.CongenitalTraits)
	socCap := modern.SoftCapFor(pc.Innate.Normalized().Charisma)

	switch focus {
	case kernel.FocusGrindCareer:
		if pc.AgeYears < 6 {
			// AUD-13: Early childhood "Play" focus nurtures health & lowers stress rather than acting as a stress trap.
			curEdu := ent.BaseStats[statEducation]
			gain := modern.ApplySoftCapGain(curEdu, 0.08*(1.0+agg.StudyRateBonus), eduMult, eduCap)
			ent.BaseStats[statEducation] = kernel.Clamp(curEdu+gain, 0, 100)
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-0.5, 0, 100)
			return
		}
		if pc.AgeYears < 18 {
			curEdu := ent.BaseStats[statEducation]
			gain := modern.ApplySoftCapGain(curEdu, 0.14*(1.0+agg.StudyRateBonus), eduMult, eduCap)
			ent.BaseStats[statEducation] = kernel.Clamp(curEdu+gain, 0, 100)
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+0.4, 0, 100)
			return
		}
		if hasCareer && career.EmployerID != 0 {
			perfAdd := 3.0
			if modern.IsDancerCareer(career.CareerDefID) {
				if drag := modern.DancerMonthlyPerfDrag(pc.AgeYears); drag > 0 {
					career.Performance = kernel.Clamp(career.Performance-drag, 0, 100)
				}
			}
			if modern.IsProAthleteCareer(career.CareerDefID) {
				switch {
				case pc.AgeYears >= 34:
					perfAdd = 0
				case pc.AgeYears >= 30:
					perfAdd = 0.25
				}
			}
			if modern.IsEsportsProCareer(career.CareerDefID) {
				switch {
				case pc.AgeYears >= 27:
					perfAdd = 0
				case pc.AgeYears >= 24:
					perfAdd = 0.30
				}
			}
			if perfAdd > 0 {
				career.Performance = kernel.Clamp(career.Performance+perfAdd, 0, 100)
			}
		}
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+1.1, 0, 100)
	case kernel.FocusUpskill:
		baseGain := 0.55
		stressGain := 0.8
		if pc.AgeYears < 18 {
			baseGain = 0.16
			stressGain = 0.85
		}
		// v2.19.0 I5: Cognitive learning efficiency closes the 95-stress / 140%-BW grind exploit.
		cogEff := modern.CognitiveLearningEfficiency(ent.BaseStats[statStress], pc.BandwidthUsed, pc.BandwidthCap, 72.0)
		curEdu := ent.BaseStats[statEducation]
		gain := modern.ApplySoftCapGain(curEdu, baseGain*(1.0+agg.StudyRateBonus)*cogEff, eduMult, eduCap)
		ent.BaseStats[statEducation] = kernel.Clamp(curEdu+gain, 0, 100)
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+stressGain, 0, 100)
	case kernel.FocusNetwork:
		curRep := ent.BaseStats[statReputation]
		baseNet := 0.60 * (1.0 + agg.NetworkingBonus)
		gain := baseNet * socMult
		if curRep >= 0 {
			gain = modern.ApplySoftCapGain(curRep, baseNet, socMult, socCap)
		}
		ent.BaseStats[statReputation] = kernel.Clamp(curRep+gain, -100, 100)
		if pc.AgeYears < 18 {
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+0.15, 0, 100)
		} else {
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+0.6, 0, 100)
		}
	case kernel.FocusScoutDeals:
		if pc.AgeYears < 6 {
			// AUD-13: Early childhood "Explore" nurtures curiosity & eases stress.
			curEdu := ent.BaseStats[statEducation]
			gain := modern.ApplySoftCapGain(curEdu, 0.12, eduMult, eduCap)
			ent.BaseStats[statEducation] = kernel.Clamp(curEdu+gain, 0, 100)
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-0.6, 0, 100)
		} else if pc.AgeYears < 18 {
			// AUD-13: Youth "Hobbies" builds curiosity & social capital while relieving stress.
			curEdu := ent.BaseStats[statEducation]
			gain := modern.ApplySoftCapGain(curEdu, 0.10, eduMult, eduCap)
			ent.BaseStats[statEducation] = kernel.Clamp(curEdu+gain, 0, 100)
			ent.BaseStats["core:stat:social_capital"] = kernel.Clamp(ent.BaseStats["core:stat:social_capital"]+0.25, 0, 100)
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-0.4, 0, 100)
		} else {
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+0.8, 0, 100)
		}
	case kernel.FocusRecover:
		if hasCareer && career.EmployerID != 0 && career.Performance > 35 {
			career.Performance = math.Max(35, career.Performance-1.5)
		}
		_ = ent.BaseStats[statHealth]
	}
}

func hasPlayerSelfManagedBusiness(ws *kernel.WorldState, comps *kernel.ComponentRegistry, pid kernel.EntityID) bool {
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelOwns) {
		bEnt := ws.Entities.Get(edge.To)
		if bEnt == nil || !bEnt.Alive || (bEnt.Kind != kernel.KindBusiness && bEnt.Kind != kernel.KindFirm) {
			continue
		}
		if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](bEnt, comps, modern.CompFirm); ok && fc.PlayerOwned && !fc.HasGM {
			return true
		}
	}
	return false
}

func resolveFirmOrPoolPayer(ctx *kernel.TickContext, employerID, empCountryID, resCountryID kernel.EntityID, ccy kernel.ResourceID, amt kernel.Amount) (kernel.EntityID, bool) {
	ws := ctx.State
	if employerID != 0 && ws.Ledger.Balance(employerID, ccy) >= amt {
		return employerID, false
	}
	for _, cid := range []kernel.EntityID{empCountryID, resCountryID} {
		if cid == 0 {
			continue
		}
		if cEnt := ws.Entities.Get(cid); cEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); ok && cc.HouseholdPoolID != 0 {
				return cc.HouseholdPoolID, true
			}
		}
	}
	return employerID, false
}

func countryTZDiff(ctx *kernel.TickContext, cA, cB kernel.EntityID) (int, bool) {
	entA := ctx.State.Entities.Get(cA)
	entB := ctx.State.Entities.Get(cB)
	if entA == nil || entB == nil {
		return 0, false
	}
	ccA, okA, _ := kernel.GetComponent[modern.CountryComponent](entA, ctx.Components, modern.CompCountry)
	ccB, okB, _ := kernel.GetComponent[modern.CountryComponent](entB, ctx.Components, modern.CompCountry)
	if !okA || !okB {
		return 0, false
	}
	return ccA.TZOffset - ccB.TZOffset, true
}

func forfeitEmployerRSUs(ws *kernel.WorldState, pid, employerID kernel.EntityID) {
	if ws == nil || ws.Contracts == nil {
		return
	}
	for i := range ws.Contracts.Vesting {
		if ws.Contracts.Vesting[i].Active && ws.Contracts.Vesting[i].Recipient == pid && ws.Contracts.Vesting[i].Grantor == employerID {
			ws.Contracts.Vesting[i].Active = false
		}
	}
}

func decrementEmployerHeadcount(ws *kernel.WorldState, comps *kernel.ComponentRegistry, firmID kernel.EntityID) {
	if ws == nil || comps == nil || firmID == 0 {
		return
	}
	fEnt := ws.Entities.Get(firmID)
	if fEnt == nil || !fEnt.Alive {
		return
	}
	if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, comps, modern.CompFirm); hasF && fc.Headcount > 1 {
		fc.Headcount--
		_ = kernel.SetComponent(fEnt, comps, modern.CompFirm, fc)
	}
}

func (s *System) processSideHustle(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, agg modern.ItemAggregateEffects) {
	hustles := pc.EffectiveSideHustles()
	if len(hustles) == 0 {
		return
	}
	ws := ctx.State
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	ctryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	var city modern.CityComponent
	var cc modern.CountryComponent
	var hasGeo bool
	if cityEnt != nil && ctryEnt != nil {
		var okCi, okCC bool
		city, okCi, _ = kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
		cc, okCC, _ = kernel.GetComponent[modern.CountryComponent](ctryEnt, ctx.Components, modern.CompCountry)
		hasGeo = okCi && okCC && cc.HouseholdPoolID != 0
	}

	kept := make([]modern.ActiveSideHustleRecord, 0, len(hustles))
	rank := 0
	for _, rec := range hustles {
		if rec.HustleID == modern.SideHustleTeenPartTime && pc.AgeYears >= 18 {
			continue
		}
		spec, ok := modern.LookupSideHustle(rec.HustleID)
		if !ok {
			continue
		}
		rec.MonthsActive++
		// Tier 1 Probability Repair: Gig-platform algorithmic deactivation hazard (ILO digital labor platforms: ~5%/yr,
		// elevated by burnout/high stress, reduced in EU platform-worker protection regimes).
		if ent.ID == ws.ActiveActorID && hasGeo && (rec.HustleID == modern.SideHustleGigDelivery || rec.HustleID == modern.SideHustleRideshareDriver) && rec.MonthsActive >= 3 {
			baseDeactAnn := 0.05
			var dFactors []modern.LogOddsFactor
			if pc.ChronicBurnout || ent.BaseStats[statStress] >= 75 {
				dFactors = append(dFactors, modern.LogOddsFactor{LabelKey: "modern.odds.burnout", LogOddsDelta: 0.70})
			}
			if cc.Region == "western_europe" || cc.Region == "northern_europe" {
				dFactors = append(dFactors, modern.LogOddsFactor{LabelKey: "modern.odds.labor_protection", LogOddsDelta: -0.55})
			}
			pDeact := modern.AnnualToTickHazard(modern.ComputeLogOddsProb(baseDeactAnn, dFactors, 0.015, 0.18), 12)
			if kernel.SplitRNG(ws.Seed, "gig_deact_"+rec.HustleID, ent.ID, ws.Clock.Tick).Float64() < pDeact {
				ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+4.0, 0, 100)
				ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.v400_gig_deactivated", map[string]kernel.ParamValue{
					"Hustle": kernel.RefParam(kernel.NewTextRef("modern.hustle."+rec.HustleID, nil)),
				}), nil)
				continue
			}
		}
		kept = append(kept, rec)
		rank++
		if !hasGeo {
			continue
		}
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		gross := modern.ComputeSideHustleMonthlyGross(spec, scaledWage, ent.BaseStats[statEducation])
		// v2.11.0 N1: diminishing returns 1 / (1 + 0.25*(k-1)) across concurrent side hustles.
		if rank > 1 && gross > 0 {
			drBps := int64(math.Round(modern.SideHustleEarningsDR(rank) * 10_000))
			if scaledDR, dErr := kernel.MulDiv(gross, drBps, 10_000); dErr == nil && scaledDR > 0 {
				gross = scaledDR
			}
		}
		if spec.AdultTaxed && gross > 0 {
			hustleBps := int64(10_000)
			switch rec.HustleID {
			case modern.SideHustleFreelanceConsulting, modern.SideHustleDigitalMicroshop:
				if agg.FreelanceYieldBonus > 0 {
					hustleBps = int64(math.Round((1.0 + kernel.Clamp(agg.FreelanceYieldBonus, 0, 0.60)) * 10_000))
				}
			case modern.SideHustleGigDelivery:
				if agg.HasVehicle {
					hustleBps = 12_500
					if agg.HasEVDrivetrain {
						hustleBps += 500
					}
				} else if agg.HasActiveCommute {
					hustleBps = 11_200
				}
			case modern.SideHustleAcademicTutoring:
				mult := 1.0 + kernel.Clamp(agg.FreelanceYieldBonus*0.35, 0, 0.20)
				if len(pc.EarnedDegrees) > 0 || len(pc.Degrees) > 0 {
					mult += 0.15
					for _, deg := range pc.EarnedDegrees {
						switch deg.MajorID {
						case "cs_ict", "natural_sciences", "medicine_clinical", "education_pedagogy", "elec_energy_eng", "civil_mech_eng", "pharmacy_nursing", "agri_biotech_vet", "economics_finance":
							mult += 0.15
						}
						if mult >= 1.45 {
							break
						}
					}
				}
				hustleBps = int64(math.Round(kernel.Clamp(mult, 1.0, 1.65) * 10_000))
			case modern.SideHustleRideshareDriver:
				mult := 0.50
				if agg.HasVehicle {
					mult = 1.25
					if agg.HasEVDrivetrain {
						mult += 0.05
					}
					if agg.HasStatus {
						mult = 1.35
					}
				}
				hustleBps = int64(math.Round(mult * 10_000))
			case modern.SideHustleSkilledHandyman:
				mult := 1.0 + kernel.Clamp(agg.FreelanceYieldBonus, 0, 0.60)
				credTags := s.activeCredTags(ctx, ent, cc.ISO3)
				hasTradeCred := slices.Contains(credTags, "trade_certified")
				if !hasTradeCred {
					if car, okC, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okC && (car.TrackID == "trades" || car.TrackID == "energy" || car.TrackID == "real_estate") {
						hasTradeCred = true
					}
				}
				if !hasTradeCred {
					for _, deg := range pc.EarnedDegrees {
						if deg.MajorID == "applied_trades" || deg.MajorID == "civil_mech_eng" || deg.MajorID == "elec_energy_eng" {
							hasTradeCred = true
							break
						}
					}
				}
				if hasTradeCred {
					mult += 0.15
				}
				if ent.BaseStats[statHealth] >= 70.0 {
					mult += 0.10
				}
				hustleBps = int64(math.Round(kernel.Clamp(mult, 1.0, 1.85) * 10_000))
			case modern.SideHustleCreatorChannel:
				mult := 1.0 + kernel.Clamp(agg.FreelanceYieldBonus, 0, 0.60)
				if hc, okH, _ := kernel.GetComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies); okH {
					maxSkill := 0.0
					for _, hr := range hc.Hobbies {
						if hr.Discipline == modern.HobbyFilmmaking || hr.Discipline == modern.HobbyWriting || hr.Discipline == modern.HobbyDesign || hr.Discipline == modern.HobbyPhotography {
							if hr.Skill > maxSkill {
								maxSkill = hr.Skill
							}
						}
					}
					if maxSkill > 20.0 {
						mult += kernel.Clamp((maxSkill-20.0)*0.005, 0, 0.40)
					}
					if hc.PublishedWorks >= 2 {
						mult += 0.20
					}
				}
				if rep := ent.BaseStats["core:stat:reputation"]; rep > 20.0 {
					mult += kernel.Clamp((rep-20.0)/200.0, 0, 0.30)
				}
				if curRep := ent.BaseStats["core:stat:reputation"]; curRep < 85.0 {
					ent.BaseStats["core:stat:reputation"] = kernel.Clamp(curRep+0.25, -100, 85.0)
				}
				hustleBps = int64(math.Round(kernel.Clamp(mult, 1.0, 2.20) * 10_000))
			case modern.SideHustleLicensedAdvisory:
				credTags := s.activeCredTags(ctx, ent, cc.ISO3)
				if _, okLic := modern.FirstActivePrivatePracticeLicense(credTags); okLic {
					mult := 1.25 + kernel.Clamp(agg.FreelanceYieldBonus*0.50, 0, 0.30)
					if rep := ent.BaseStats["core:stat:reputation"]; rep > 30.0 {
						mult += kernel.Clamp((rep-30.0)/160.0, 0, 0.35)
					}
					hustleBps = int64(math.Round(kernel.Clamp(mult, 1.25, 1.90) * 10_000))
				} else {
					hustleBps = 4_000 // lost local license reciprocity drag
				}
			case modern.SideHustleIndieAppSideproject:
				mult := 1.0 + kernel.Clamp(agg.FreelanceYieldBonus, 0, 0.60)
				if hc, okH, _ := kernel.GetComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies); okH {
					maxSkill := 0.0
					for _, hr := range hc.Hobbies {
						if hr.Discipline == modern.HobbyCoding || hr.Discipline == modern.HobbyRobotics {
							if hr.Skill > maxSkill {
								maxSkill = hr.Skill
							}
						}
					}
					if maxSkill > 20.0 {
						mult += kernel.Clamp((maxSkill-20.0)*0.005, 0, 0.40)
					}
				}
				if modern.ActiveTechWaveBoostForSector(ws, ctx.Components, "tech") > 0 {
					mult += 0.25
				}
				if rec.MonthsActive >= 12 {
					mult += 0.15
				}
				hustleBps = int64(math.Round(kernel.Clamp(mult, 1.0, 2.20) * 10_000))
			}
			if hustleBps != 10_000 {
				if scaledGross, sErr := kernel.MulDiv(gross, hustleBps, 10_000); sErr == nil && scaledGross > 0 {
					gross = scaledGross
				}
			}
		}
		if gross <= 0 {
			continue
		}
		if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, ent.ID, cc.Currency, gross, "career:side_hustle", true); err != nil {
			continue
		}
		if spec.AdultTaxed {
			_ = s.withholdIncomeTax(ctx, ent.ID, *pc, cc.Currency, gross)
		}
		if rec.HustleID == modern.SideHustleTeenPartTime && rec.TeenWorkRemitShare > 0 {
			var parentIDs []kernel.EntityID
			for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelParent) {
				if pEnt := ws.Entities.Get(edge.To); pEnt != nil && pEnt.Alive {
					parentIDs = append(parentIDs, pEnt.ID)
				}
			}
			if len(parentIDs) > 0 {
				slices.Sort(parentIDs)
				remitBps := int64(math.Round(kernel.Clamp(rec.TeenWorkRemitShare, 0, 0.80) * 10_000))
				remitTotal, err := kernel.MulDiv(gross, remitBps, 10_000)
				if err == nil && remitTotal > 0 {
					each := remitTotal / kernel.Amount(len(parentIDs))
					rem := remitTotal - each*kernel.Amount(len(parentIDs))
					for i, parentID := range parentIDs {
						share := each
						if i == 0 {
							share += rem
						}
						if share > 0 {
							_ = ws.Ledger.Transfer(ws.Clock.Tick, ent.ID, parentID, cc.Currency, share, "family:youth_remittance", false)
						}
					}
				}
			}
		}
	}
	pc.SyncSideHustles(kept)
}

func (s *System) processRSUVesting(
	ctx *kernel.TickContext,
	pid kernel.EntityID,
	pc modern.PersonComponent,
	career modern.CareerComponent,
	hasCareer bool,
) {
	ws := ctx.State
	if ws.Contracts == nil || len(ws.Contracts.Vesting) == 0 {
		return
	}
	for i := range ws.Contracts.Vesting {
		sched := &ws.Contracts.Vesting[i]
		if !sched.Active || sched.Recipient != pid {
			continue
		}
		if !hasCareer || career.EmployerID != sched.Grantor {
			sched.Active = false
			continue
		}
		deltaMillis := modern.ComputeRSUVestedUnitsForTick(*sched, ws.Clock.Tick)
		if deltaMillis <= 0 {
			continue
		}
		mktEnt := ws.Entities.Get(sched.TargetEntityID)
		if mktEnt == nil || !mktEnt.Alive {
			continue
		}
		mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mktEnt, ctx.Components, modern.CompMarket)
		if !okM || mc.Price <= 0 {
			continue
		}
		grossVal, err := kernel.MulDiv(mc.Price, deltaMillis, 1000)
		if err != nil || grossVal <= 0 {
			continue
		}
		taxRate := 0.20
		var taxCC modern.CountryComponent
		hasTaxCC := false
		taxCountryID := pc.TaxResidencyCountryID
		if taxCountryID == 0 {
			taxCountryID = pc.ResidenceCountryID
		}
		if taxCtryEnt := ws.Entities.Get(taxCountryID); taxCtryEnt != nil {
			if tc, okTC, _ := kernel.GetComponent[modern.CountryComponent](taxCtryEnt, ctx.Components, modern.CompCountry); okTC {
				taxCC = tc
				hasTaxCC = true
				taxRate = kernel.Clamp(tc.IncomeTaxRate, 0.05, 0.55)
			}
		}
		taxMillisAmt, _ := kernel.MulDiv(kernel.Amount(deltaMillis), int64(math.Round(taxRate*10_000)), 10_000)
		taxMillis := int64(taxMillisAmt)
		netMillis := deltaMillis - taxMillis
		taxValueMarketCcy, _ := kernel.MulDiv(mc.Price, taxMillis, 1000)
		if taxValueMarketCcy > 0 && hasTaxCC && taxCC.TreasuryID != 0 && taxCC.Currency != "" {
			taxAmt := taxValueMarketCcy
			if taxCC.Currency != mc.Currency {
				taxAmt = modern.ConvertCurrencyFX(ws, taxValueMarketCcy, mc.Currency, taxCC.Currency)
			}
			payerID := sched.Grantor
			allowOD := false
			if payerID == 0 || ws.Ledger.Balance(payerID, taxCC.Currency) < taxAmt {
				if hhPool := s.householdPoolFor(ctx, career.EmployerCountryID, pc.ResidenceCountryID); hhPool != 0 {
					payerID = hhPool
					allowOD = true
				}
			}
			if payerID != 0 && taxAmt > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, payerID, taxCC.TreasuryID, taxCC.Currency, taxAmt, "career:rsu_tax_withhold", allowOD)
			}
		}
		if netMillis > 0 {
			edges := ws.Graph.FindBetween(pid, sched.TargetEntityID, kernel.RelOwns)
			if len(edges) > 0 {
				rel := ws.Graph.Get(edges[0])
				prevMillis := int64(math.Round(rel.Meta["qty_millis"]))
				if prevMillis == 0 {
					prevMillis = int64(math.Round(rel.Meta["qty"])) * 1000
				}
				nextMillis := prevMillis + netMillis
				if rel.Meta == nil {
					rel.Meta = make(map[string]float64, 2)
				}
				rel.Meta["qty_millis"] = float64(nextMillis)
				rel.Meta["qty"] = math.Floor(float64(nextMillis) / 1000.0)
			} else {
				ws.Graph.Add(kernel.Relation{
					From:      pid,
					To:        sched.TargetEntityID,
					Kind:      kernel.RelOwns,
					CreatedAt: ws.Clock.Tick,
					Meta: map[string]float64{
						"qty":        math.Floor(float64(netMillis) / 1000.0),
						"qty_millis": float64(netMillis),
					},
				})
			}
		}
		sched.VestedUnits += deltaMillis
		if sched.VestedUnits >= sched.TotalUnits || ws.Clock.Tick >= sched.EndTick {
			sched.Active = false
		}
		if career.MonthlySalary > 0 && grossVal >= career.MonthlySalary*2 {
			ctx.Bus.Emit(kernel.Event{
				Type:     modern.EventReliefShock,
				Tick:     ws.Clock.Tick,
				Seq:      ws.NextEventSeq(),
				SourceID: pid,
				Payload: modern.ReliefShockPayload{
					PersonID: pid,
					Key:      "rsu_vest_cliff",
					Shock: modern.ReliefEventShock{
						ID:             "rsu_vest_cliff",
						ImmediateDelta: -4.0,
						AfterglowPeak:  -3.0,
						HalfLifeMonths: 2.0,
						MaxMonths:      4,
						Source:         kernel.NewTextRef("modern.delta.stress", nil),
					},
				},
			})
		}
		if pid == ws.ActiveActorID {
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.rsu_vested", map[string]kernel.ParamValue{
				"Value": kernel.MoneyValParam(grossVal-taxValueMarketCcy, mc.Currency),
			}), nil)
		}
	}
}

type proCompetitiveSpec struct {
	isEsports       bool
	minCutAge       int
	repGainRung3    float64
	repGainRung4    float64
	rngTag          string
	cutChronicleKey string
	monthlyDrag     func(int) float64
	peakRungPtr     func(*modern.HobbiesComponent) *int
}

func tickProCompetitiveCareer(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pid kernel.EntityID,
	pc *modern.PersonComponent,
	career *modern.CareerComponent,
	hcPtr *modern.HealthComponent,
	spec proCompetitiveSpec,
) (bool, error) {
	ws := ctx.State
	hob, hasHob, _ := kernel.GetComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies)
	peak := spec.peakRungPtr(&hob)
	if !hasHob || career.Rung > *peak {
		*peak = career.Rung
		_ = kernel.SetComponent(ent, ctx.Components, modern.CompHobbies, hob)
	}
	if drag := spec.monthlyDrag(pc.AgeYears); drag > 0 {
		career.Performance = kernel.Clamp(career.Performance-drag, 0, 100)
	}
	if career.Rung >= 3 {
		repGain := spec.repGainRung3
		if career.Rung >= 4 {
			repGain = spec.repGainRung4
		}
		curRep := ent.BaseStats[statReputation]
		socCap := modern.SoftCapFor(pc.Innate.Normalized().Charisma)
		delta := modern.ApplySoftCapGain(curRep, repGain, modern.SocialRateMult(pc.Innate, pc.CongenitalTraits), socCap)
		ent.BaseStats[statReputation] = kernel.Clamp(curRep+delta, -100, 100)
	}
	effBio := modern.EffectiveBioAge(pc.AgeYears, *pc, hcPtr)
	cutHazard := modern.AthleticRosterCutHazard(spec.isEsports, effBio, career.Performance, 0)
	cutRNG := kernel.SplitRNG(ws.Seed, spec.rngTag, pid, ws.Clock.Tick)
	if pc.AgeYears >= spec.minCutAge && cutRNG.Float64() < cutHazard {
		pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, *career, ws.Clock.Tick, 0)
		oldFirmID := career.EmployerID
		decrementEmployerHeadcount(ws, ctx.Components, oldFirmID)
		forfeitEmployerRSUs(ws, pid, oldFirmID)
		clearCareerFields(career)
		for _, edge := range ws.Graph.Outgoing(pid, kernel.RelEmployedBy) {
			ws.Graph.Remove(edge.ID)
		}
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventJobLost,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: pid,
			Payload:  modern.JobLostPayload{PersonID: pid, FirmID: oldFirmID},
		})
		if pid == ws.ActiveActorID {
			ctx.RecordChronicle("career", kernel.NewTextRef(spec.cutChronicleKey, nil), nil)
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, *pc); err != nil {
			return false, fmt.Errorf("save person career history: %w", err)
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, *career); err != nil {
			return false, fmt.Errorf("save career component: %w", err)
		}
		return true, nil
	}
	return false, nil
}
