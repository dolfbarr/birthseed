package career

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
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
	careers     map[string]modern.CareerDef
	careerIDs   []string
	faculties   map[string]modern.FacultyDef
	facultyList []modern.FacultyDef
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
		cc.EmployerID = 0
		cc.MonthlySalary = 0
		cc.BaseMonthlySalary = 0
		cc.BandwidthCost = 0
		cc.TenureMonths = 0
		cc.Rung = 0
		for _, edge := range ws.Graph.Outgoing(pid, kernel.RelEmployedBy) {
			ws.Graph.Remove(edge.ID)
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, cc); err != nil {
			return err
		}
		if pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson); hasPC {
			pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, oldCareer, ws.Clock.Tick, 0)
			if pid == ws.ActiveActorID && pc.PendingLayoff == nil {
				s.enqueueLayoffNotice(ctx, ent, &pc, oldCareer, p.FirmID, 4, true)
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
		if cc, has, err := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); err == nil && has && cc.Currency == p.Currency && cc.MonthlySalary > 0 {
			if scaled, mErr := kernel.MulDiv(cc.MonthlySalary, 1, p.Factor); mErr == nil {
				cc.MonthlySalary = maxAmount(scaled, 1)
				if cc.BaseMonthlySalary > 0 {
					if scaledBase, bErr := kernel.MulDiv(cc.BaseMonthlySalary, 1, p.Factor); bErr == nil {
						cc.BaseMonthlySalary = maxAmount(scaledBase, 1)
					}
				}
				if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, cc); err != nil {
					return err
				}
			}
		}
		if pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson); err == nil && hasPC {
			dirty := false
			if pc.SeveranceCurrency == p.Currency && pc.SeveranceMonthlyAmt > 0 {
				if scaled, mErr := kernel.MulDiv(pc.SeveranceMonthlyAmt, 1, p.Factor); mErr == nil {
					pc.SeveranceMonthlyAmt = maxAmount(scaled, 1)
					dirty = true
				}
			}
			if pc.ActiveInterview != nil && pc.ActiveInterview.Currency == p.Currency && pc.ActiveInterview.EstSalary > 0 {
				if scaled, mErr := kernel.MulDiv(pc.ActiveInterview.EstSalary, 1, p.Factor); mErr == nil {
					pc.ActiveInterview.EstSalary = maxAmount(scaled, 1)
					dirty = true
				}
			}
			if pc.PendingLayoff != nil && pc.PendingLayoff.Currency == p.Currency {
				if scaled, mErr := kernel.MulDiv(pc.PendingLayoff.SeveranceMonthly, 1, p.Factor); mErr == nil && pc.PendingLayoff.SeveranceMonthly > 0 {
					pc.PendingLayoff.SeveranceMonthly = maxAmount(scaled, 1)
					dirty = true
				}
				if scaled, mErr := kernel.MulDiv(pc.PendingLayoff.MonthlySalary, 1, p.Factor); mErr == nil && pc.PendingLayoff.MonthlySalary > 0 {
					pc.PendingLayoff.MonthlySalary = maxAmount(scaled, 1)
					dirty = true
				}
			}
			if pc.PendingPromotionFork != nil && pc.PendingPromotionFork.Currency == p.Currency {
				if scaled, mErr := kernel.MulDiv(pc.PendingPromotionFork.ICSalary, 1, p.Factor); mErr == nil && pc.PendingPromotionFork.ICSalary > 0 {
					pc.PendingPromotionFork.ICSalary = maxAmount(scaled, 1)
					dirty = true
				}
				if scaled, mErr := kernel.MulDiv(pc.PendingPromotionFork.MgmtSalary, 1, p.Factor); mErr == nil && pc.PendingPromotionFork.MgmtSalary > 0 {
					pc.PendingPromotionFork.MgmtSalary = maxAmount(scaled, 1)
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

		// 1. 3-Rule International Tax Residency.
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

		// 1b. Monthly Garden Leave / Severance payout (strictly SFC conserved, taxed normally).
		if pc.SeveranceMonthsLeft > 0 && pc.SeveranceMonthlyAmt > 0 && pc.SeveranceCurrency != "" {
			s.paySeveranceInstallment(ctx, pid, &pc)
		}

		// 2. Active actor focus progression.
		career, hasCareer, err := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
		if err != nil {
			return err
		}
		if pid == ws.ActiveActorID {
			s.applyFocus(ws.Focus, ent, &career, hasCareer, pc)
			// 2b. Hybrid Active Job-Search & Stage 2 Interview progression.
			s.tickJobSearchAndInterviews(ctx, ent, &pc, career, hasCareer)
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

		// 3. Output efficiency modifier (burnout / max-stress -25% debuff).
		effMult := ws.Modifiers.EvalValue([]kernel.EntityID{pid}, statEfficiency, 1.0, 0.5, 1.5, true)
		effBps := int64(math.Round(effMult * 10_000))
		grossSalary, err := kernel.MulDiv(career.MonthlySalary, effBps, 10_000)
		if err != nil || grossSalary <= 0 {
			grossSalary = career.MonthlySalary
		}

		// 4. SFC Salary Transfer: Employer firm -> Person (fallback to Employer country HouseholdPool).
		payerID := career.EmployerID
		allowOD := false
		if ws.Ledger.Balance(payerID, career.Currency) < grossSalary {
			if empCountry := ws.Entities.Get(career.EmployerCountryID); empCountry != nil {
				if empCC, ok, _ := kernel.GetComponent[modern.CountryComponent](empCountry, ctx.Components, modern.CompCountry); ok && empCC.HouseholdPoolID != 0 {
					payerID = empCC.HouseholdPoolID
					allowOD = true
				}
			}
		}
		if payerID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, payerID, pid, career.Currency, grossSalary, "career:salary", allowOD); err != nil {
				grossSalary = 0
			}
		}

		// 5. Tax Residency Personal Income Tax Withholding.
		netSalary := s.withholdIncomeTax(ctx, pid, pc, career.Currency, grossSalary)

		// 6. Playable 3-year bankruptcy wage garnishment (20% of net pay to household pool).
		if netSalary > 0 && ws.Clock.Tick < pc.BankruptUntilTick {
			if resCountry := ws.Entities.Get(pc.ResidenceCountryID); resCountry != nil {
				if resCC, ok, _ := kernel.GetComponent[modern.CountryComponent](resCountry, ctx.Components, modern.CompCountry); ok && resCC.HouseholdPoolID != 0 {
					if garnish, gErr := kernel.MulDiv(netSalary, 2_000, 10_000); gErr == nil && garnish > 0 {
						_ = ws.Ledger.Transfer(ws.Clock.Tick, pid, resCC.HouseholdPoolID, career.Currency, garnish, "bankruptcy:garnish", false)
					}
				}
			}
		}

		// 7. Tenure, career history accumulation, layoff hazard (interactive for active actor), dual-track promotion / fork, and merit raise.
		if career.BaseMonthlySalary <= 0 {
			career.BaseMonthlySalary = career.MonthlySalary
		}
		career.TenureMonths++
		pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, career, ws.Clock.Tick, 1)

		firmDistress := 0
		if fEnt := ws.Entities.Get(career.EmployerID); fEnt != nil {
			if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); hasF {
				firmDistress = fc.DistressStreak
			}
		}
		empUnemp := 0.0
		if empCtry := ws.Entities.Get(career.EmployerCountryID); empCtry != nil {
			empUnemp = empCtry.BaseStats["modern:stat:unemployment"]
		}

		// 7a. Monthly restructuring layoff hazard (skip if a layoff notice is already pending).
		if pc.PendingLayoff == nil {
			if hazard := modern.LayoffHazard(empUnemp, firmDistress, career.Rung, pc.Innate, pc.CongenitalTraits); hazard > 0 {
				if kernel.SplitRNG(ws.Seed, "career_layoff", pid, ws.Clock.Tick).Float64() < hazard {
					if pid == ws.ActiveActorID {
						// Blocking interactive layoff event with Garden Leave / Severance / Transfer options!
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
					career.EmployerID = 0
					career.MonthlySalary = 0
					career.BaseMonthlySalary = 0
					career.BandwidthCost = 0
					career.TenureMonths = 0
					career.Rung = 0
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

		// 7b. Annual performance review: dual IC/Management promotion fork or direct rung promotion.
		promotedRung := s.tryAnnualPromotion(ctx, ent, pid, &pc, &career, firmDistress)

		// 7c. Same-rung empirically tapered annual merit raise (+5%/+3%/+2%, capped at 1.65x base).
		if !promotedRung && career.TenureMonths%12 == 0 && career.Performance >= 70 {
			raisePct := int64(5)
			switch {
			case career.TenureMonths > 84:
				raisePct = 2
			case career.TenureMonths > 36:
				raisePct = 3
			}
			ceiling, cErr := kernel.MulDiv(career.BaseMonthlySalary, 165, 100)
			if cErr != nil || ceiling < career.BaseMonthlySalary {
				ceiling = career.BaseMonthlySalary
			}
			if career.MonthlySalary < ceiling {
				if raised, rErr := kernel.MulDiv(career.MonthlySalary, 10_000+raisePct*100, 10_000); rErr == nil {
					if raised > ceiling {
						raised = ceiling
					}
					if raised > career.MonthlySalary {
						career.MonthlySalary = raised
						career.Performance = 55
						if pid == ws.ActiveActorID {
							ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.promoted", map[string]kernel.ParamValue{
								"Pct": kernel.IntParam(raisePct),
							}), nil)
						}
					}
				}
			}
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
			return fmt.Errorf("save person component: %w", err)
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, career); err != nil {
			return fmt.Errorf("save career component: %w", err)
		}
	}
	return nil
}

func (s *System) withholdIncomeTax(ctx *kernel.TickContext, pid kernel.EntityID, pc modern.PersonComponent, ccy kernel.ResourceID, gross kernel.Amount) kernel.Amount {
	ws := ctx.State
	net := gross
	if gross > 0 && pc.TaxResidencyCountryID != 0 {
		if taxCountryEnt := ws.Entities.Get(pc.TaxResidencyCountryID); taxCountryEnt != nil {
			if taxCC, ok, _ := kernel.GetComponent[modern.CountryComponent](taxCountryEnt, ctx.Components, modern.CompCountry); ok && taxCC.TreasuryID != 0 {
				taxBps := int64(math.Round(clamp(taxCC.IncomeTaxRate, 0.0, 0.65) * 10_000))
				if taxAmt, tErr := kernel.MulDiv(gross, taxBps, 10_000); tErr == nil && taxAmt > 0 {
					if err := ws.Ledger.Transfer(ws.Clock.Tick, pid, taxCC.TreasuryID, ccy, taxAmt, "career:income_tax", false); err == nil {
						net -= taxAmt
					}
				}
			}
		}
	}
	return net
}

func (s *System) paySeveranceInstallment(ctx *kernel.TickContext, pid kernel.EntityID, pc *modern.PersonComponent) {
	ws := ctx.State
	amt := pc.SeveranceMonthlyAmt
	payerID := pc.SeverancePayerID
	allowOD := false
	if payerID == 0 || ws.Ledger.Balance(payerID, pc.SeveranceCurrency) < amt {
		if resCountry := ws.Entities.Get(pc.ResidenceCountryID); resCountry != nil {
			if resCC, ok, _ := kernel.GetComponent[modern.CountryComponent](resCountry, ctx.Components, modern.CompCountry); ok && resCC.HouseholdPoolID != 0 {
				payerID = resCC.HouseholdPoolID
				allowOD = true
			}
		}
	} else {
		if pEnt := ws.Entities.Get(payerID); pEnt != nil && pEnt.Kind == kernel.KindPool {
			allowOD = true
		}
	}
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
		pc.SeveranceCurrency = ""
	}
}

func (*System) applyFocus(focus kernel.FocusMode, ent *kernel.Entity, career *modern.CareerComponent, hasCareer bool, pc modern.PersonComponent) {
	eduMult := modern.EduRateMult(pc.Innate, pc.CongenitalTraits)
	eduCap := modern.SoftCapFor(pc.Innate.Normalized().Intellect)
	socMult := modern.SocialRateMult(pc.Innate, pc.CongenitalTraits)
	socCap := modern.SoftCapFor(pc.Innate.Normalized().Charisma)

	switch focus {
	case kernel.FocusGrindCareer:
		if pc.AgeYears < 18 {
			curEdu := ent.BaseStats[statEducation]
			gain := modern.ApplySoftCapGain(curEdu, 0.10, eduMult, eduCap)
			ent.BaseStats[statEducation] = clamp(curEdu+gain, 0, 100)
			ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+0.9, 0, 100)
			return
		}
		if hasCareer && career.EmployerID != 0 {
			career.Performance = clamp(career.Performance+3.0, 0, 100)
		}
		ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+1.1, 0, 100)
	case kernel.FocusUpskill:
		baseGain := 0.55
		stressGain := 0.8
		if pc.AgeYears < 18 {
			baseGain = 0.16
			stressGain = 0.85
		}
		curEdu := ent.BaseStats[statEducation]
		gain := modern.ApplySoftCapGain(curEdu, baseGain, eduMult, eduCap)
		ent.BaseStats[statEducation] = clamp(curEdu+gain, 0, 100)
		ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+stressGain, 0, 100)
	case kernel.FocusNetwork:
		curRep := ent.BaseStats[statReputation]
		gain := 0.60 * socMult
		if curRep >= 0 {
			gain = modern.ApplySoftCapGain(curRep, 0.60, socMult, socCap)
		}
		ent.BaseStats[statReputation] = clamp(curRep+gain, -100, 100)
		ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+0.6, 0, 100)
	case kernel.FocusScoutDeals:
		ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+0.8, 0, 100)
	case kernel.FocusRecover:
		_ = ent.BaseStats[statHealth]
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
