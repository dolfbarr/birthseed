package career

import (
	"fmt"
	"math"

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
// focus-driven skill/reputation/performance growth, merit raises, and bankruptcy layoffs.
type System struct{}

func New() *System { return &System{} }

func (*System) Name() string        { return "career" }
func (*System) Phase() kernel.Phase { return kernel.PhasePlayer }

// Subscribe wires EventBus handlers for employer bankruptcy layoffs and atomic currency redenomination.
func (s *System) Subscribe(bus *kernel.EventBus) {
	bus.Subscribe(modern.EventFirmBankrupt, s.onFirmBankrupt)
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
}

func (*System) onFirmBankrupt(ctx *kernel.TickContext, e kernel.Event) error {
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
		cc.EmployerID = 0
		cc.MonthlySalary = 0
		cc.BandwidthCost = 0
		cc.TenureMonths = 0
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, cc); err != nil {
			return err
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
		cc, has, err := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
		if err != nil || !has || cc.Currency != p.Currency || cc.MonthlySalary <= 0 {
			continue
		}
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

		// 1. 3-Rule International Tax Residency:
		//    Rule 1: >= 6 months physical stay -> residence country becomes tax residency.
		//    Rule 2: Otherwise retain existing TaxResidencyCountryID.
		//    Rule 3: Fallback to CitizenshipCountryID or ResidenceCountryID.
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
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}

		// 2. Active actor focus progression.
		career, hasCareer, err := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
		if err != nil {
			return err
		}
		if pid == ws.ActiveActorID {
			s.applyFocus(ws.Focus, ent, &career, hasCareer, pc)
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
				// If firm had zero balance and no fallback pool, skip salary cleanly rather than crashing.
				grossSalary = 0
			}
		}

		// 5. Tax Residency Personal Income Tax Withholding.
		netSalary := grossSalary
		if grossSalary > 0 && pc.TaxResidencyCountryID != 0 {
			if taxCountryEnt := ws.Entities.Get(pc.TaxResidencyCountryID); taxCountryEnt != nil {
				if taxCC, ok, _ := kernel.GetComponent[modern.CountryComponent](taxCountryEnt, ctx.Components, modern.CompCountry); ok && taxCC.TreasuryID != 0 {
					taxBps := int64(math.Round(clamp(taxCC.IncomeTaxRate, 0.0, 0.65) * 10_000))
					if taxAmt, tErr := kernel.MulDiv(grossSalary, taxBps, 10_000); tErr == nil && taxAmt > 0 {
						if err := ws.Ledger.Transfer(ws.Clock.Tick, pid, taxCC.TreasuryID, career.Currency, taxAmt, "career:income_tax", false); err == nil {
							netSalary -= taxAmt
						}
					}
				}
			}
		}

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

		// 7. Tenure, empirically tapered annual merit raise (+5% yrs 1-3, +3% yrs 4-7, +2% yrs 8+,
		//    capped at 1.65x role starting wage), organic multi-rung ladder promotion, and layoff hazard.
		if career.BaseMonthlySalary <= 0 {
			career.BaseMonthlySalary = career.MonthlySalary
		}
		career.TenureMonths++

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

		// 7a. Monthly layoff / restructuring hazard during firm distress or severe regional unemployment.
		if hazard := modern.LayoffHazard(empUnemp, firmDistress, career.Rung, pc.Innate, pc.CongenitalTraits); hazard > 0 {
			if kernel.SplitRNG(ws.Seed, "career_layoff", pid, ws.Clock.Tick).Float64() < hazard {
				oldRoleKey := "modern.career." + career.CareerDefID
				if career.CareerDefID == "" || career.CareerDefID == "direct_offer" {
					oldRoleKey = "modern.career.direct_offer"
				}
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
				if pid == ws.ActiveActorID {
					cause := kernel.NewTextRef("modern.cause.restructuring", nil)
					ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.laid_off", map[string]kernel.ParamValue{
						"Role": kernel.RefParam(kernel.NewTextRef(oldRoleKey, nil)),
					}), &cause)
				}
				ctx.Bus.Emit(kernel.Event{
					Type:     modern.EventJobLost,
					Tick:     ws.Clock.Tick,
					Seq:      ws.NextEventSeq(),
					SourceID: pid,
					Payload:  modern.JobLostPayload{PersonID: pid, FirmID: oldFirmID},
				})
				if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, career); err != nil {
					return fmt.Errorf("save career component: %w", err)
				}
				continue
			}
		}

		// 7b. Annual performance review: attempt multi-rung ladder promotion before same-rung merit raise.
		promotedRung := false
		if career.TenureMonths%12 == 0 && career.TenureMonths >= 24 && career.Performance >= 72 {
			if step, hasNext := modern.NextCareerRung(career.CareerDefID); hasNext {
				edu := ent.BaseStats[statEducation]
				if edu >= step.MinEducation-8 {
					degMatch := step.PreferredDeg != "" && modern.HasDegree(pc.Degrees, step.PreferredDeg)
					prob := modern.PromotionChance(career.Performance, career.TenureMonths, pc.Innate, pc.CongenitalTraits, firmDistress, degMatch)
					if prob > 0 && kernel.SplitRNG(ws.Seed, "career_promo", pid, ws.Clock.Tick).Float64() < prob {
						newSal, _ := kernel.MulDiv(career.MonthlySalary, 112, 100)
						if empCityEnt := ws.Entities.Get(career.EmployerCityID); empCityEnt != nil {
							if empCity, okCi, _ := kernel.GetComponent[modern.CityComponent](empCityEnt, ctx.Components, modern.CompCity); okCi {
								cpi := 1.0
								if empCtry := ws.Entities.Get(career.EmployerCountryID); empCtry != nil {
									if empCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](empCtry, ctx.Components, modern.CompCountry); okCC && empCC.CPIIndex > 0 {
										cpi = empCC.CPIIndex
									}
								}
								scaledMed := modern.ScaledNominalAmount(empCity.MedianFormalWage, cpi, ws.RedenomFactor[career.Currency])
								if targetSal, sErr := kernel.MulDiv(scaledMed, int64(math.Round(step.NextWageMult*10_000)), 10_000); sErr == nil && targetSal > newSal {
									newSal = targetSal
								}
							}
						}
						career.CareerDefID = step.NextCareerID
						career.Rung = step.NextRung
						if step.NextBandwidth > 0 {
							career.BandwidthCost = step.NextBandwidth
						}
						career.MonthlySalary = maxAmount(newSal, career.MonthlySalary+1)
						career.BaseMonthlySalary = career.MonthlySalary
						career.TenureMonths = 0
						career.Performance = 55
						promotedRung = true
						if pid == ws.ActiveActorID {
							ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.rung_promoted", map[string]kernel.ParamValue{
								"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+step.NextCareerID, nil)),
							}), nil)
						}
					}
				}
			}
		}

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
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, career); err != nil {
			return fmt.Errorf("save career component: %w", err)
		}
	}
	return nil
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
			baseGain = 0.16 // calibrated so school + Study & Learn finishes Age 18 around ~45-62 (never 100 in high school)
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
		// Recovery adjustments handled by household system.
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
