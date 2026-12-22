package career

import (
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// applyV2170MilitaryCareerTick updates military service months, aviator flight hours,
// GI-Bill eligibility (36m), 20-year defined-benefit pension vesting (240m), and
// commissioned-officer Promotion Boards with honorable Up-or-Out separation.
// Returns separated=true when Up-or-Out ends active military employment this tick.
func (s *System) applyV2170MilitaryCareerTick(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pid kernel.EntityID,
	pc *modern.PersonComponent,
	career *modern.CareerComponent,
	empCC modern.CountryComponent,
	hasEmpCC bool,
) (separated bool) {
	ws := ctx.State
	if ws == nil || ent == nil || pc == nil || career == nil || career.TrackID != "military" || career.EmployerID == 0 {
		return false
	}

	pc.MilitaryServiceMonths++
	if pc.Military == nil {
		pc.Military = &modern.MilitaryCareerState{}
	}
	ms := pc.Military

	if ms.ObligationMonthsLeft > 0 {
		ms.ObligationMonthsLeft--
	}
	if career.CareerDefID == "military_aviator" {
		ms.AviationDutyMonths++
	}

	// 1. GI-Bill / Veteran Education Stipend unlock at >= 36m honorable service.
	if pc.MilitaryServiceMonths >= modern.MilitaryGIBillServiceMonths && !ms.GIBillEligible {
		ms.GIBillEligible = true
		ms.GIBillMonthsRemaining = 36
		if pid == ws.ActiveActorID {
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.military_gi_bill_unlocked", nil), nil)
		}
	}

	// 2. 20-Year (240m) Defined-Benefit Military Pension vesting (CPI-indexed 40%..50% final base pay).
	if pc.MilitaryServiceMonths >= modern.MilitaryPensionVestMonths {
		wasVested := ms.PensionVested
		ms.PensionVested = true
		ms.PensionReplacementPct = modern.ComputeMilitaryPensionReplacement(pc.MilitaryServiceMonths)
		if career.EmployerCountryID != 0 {
			ms.PensionCountryID = career.EmployerCountryID
		} else if pc.ResidenceCountryID != 0 {
			ms.PensionCountryID = pc.ResidenceCountryID
		}
		if hasEmpCC && empCC.ISO3 != "" {
			ms.PensionCountryISO3 = empCC.ISO3
		}
		ms.PensionCurrency = career.Currency
		scale := 1.0
		if hasEmpCC {
			scale = modern.NominalScale(empCC.CPIIndex, ws.RedenomFactor[career.Currency])
			if scale <= 0 {
				scale = 1.0
			}
		}
		baseSal := career.MonthlySalary
		if career.BaseMonthlySalary > baseSal {
			baseSal = career.BaseMonthlySalary
		}
		realBase := kernel.Amount(math.Round(float64(baseSal) / scale))
		if realBase > ms.PensionBaseMonthlyReal {
			ms.PensionBaseMonthlyReal = realBase
		}
		if !wasVested && pid == ws.ActiveActorID {
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.military_pension_vested", map[string]kernel.ParamValue{
				"Pct": kernel.IntParam(int64(math.Round(ms.PensionReplacementPct * 100))),
			}), nil)
		}
	}

	// 3. Commissioned Officer Promotion Boards (36-60m windows) & Up-or-Out Discharge after 2 non-selections.
	if !modern.IsCommissionedOfficerRole(career.CareerDefID) {
		return false
	}
	if ms.OfficerGrade <= 0 {
		if career.Rung >= 5 {
			ms.OfficerGrade = 5
		} else {
			ms.OfficerGrade = 1
		}
	}
	if ms.BoardMonthsUntilReview <= 0 {
		ms.BoardMonthsUntilReview = modern.OfficerBoardWindowMonths(ms.OfficerGrade)
		return false
	}
	ms.BoardMonthsUntilReview--
	if ms.BoardMonthsUntilReview > 0 {
		return false
	}
	// Already at top O-6 flag/general grade: reset board window cleanly.
	if ms.OfficerGrade >= modern.MilitaryMaxOfficerGrade {
		ms.BoardMonthsUntilReview = modern.OfficerBoardWindowMonths(ms.OfficerGrade)
		return false
	}

	hasGrad := modern.HasDegree(pc.Degrees, modern.DegreeMasters) || modern.HasDegree(pc.Degrees, modern.DegreePhD)
	odds := modern.OfficerBoardPromotionOdds(
		ms.OfficerGrade,
		career.Performance,
		ent.BaseStats[statEducation],
		ent.BaseStats["core:stat:reputation"],
		pc.Innate,
		hasGrad,
	)
	if kernel.SplitRNG(ws.Seed, "officer_promo_board", pid, ws.Clock.Tick).Float64() < odds {
		ms.OfficerGrade++
		ms.BoardNonSelections = 0
		ms.BoardMonthsUntilReview = modern.OfficerBoardWindowMonths(ms.OfficerGrade)
		if raised, err := kernel.MulDiv(career.MonthlySalary, 110, 100); err == nil && raised > career.MonthlySalary {
			career.MonthlySalary = raised
		}
		if raisedB, err := kernel.MulDiv(career.BaseMonthlySalary, 110, 100); err == nil && raisedB > career.BaseMonthlySalary {
			career.BaseMonthlySalary = raisedB
		}
		if ms.OfficerGrade >= 5 && career.CareerDefID != "senior_command_officer" {
			career.CareerDefID = "senior_command_officer"
			career.Rung = 5
			career.GradeKey = "chief"
		}
		if pid == ws.ActiveActorID {
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.officer_board_promoted", map[string]kernel.ParamValue{
				"Grade": kernel.IntParam(int64(ms.OfficerGrade)),
			}), nil)
		}
		return false
	}

	// Non-selected by promotion board: 2 consecutive non-selections trigger honorable Up-or-Out separation.
	ms.BoardNonSelections++
	if ms.BoardNonSelections < 2 {
		ms.BoardMonthsUntilReview = modern.OfficerBoardWindowMonths(ms.OfficerGrade)
		if pid == ws.ActiveActorID {
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.officer_board_passed_over", map[string]kernel.ParamValue{
				"Count": kernel.IntParam(int64(ms.BoardNonSelections)),
			}), nil)
		}
		return false
	}

	// Honorable Up-or-Out Discharge with 6 months veteran severance.
	pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, *career, ws.Clock.Tick, 0)
	pc.SeveranceMonthsLeft = 6
	pc.SeveranceMonthlyAmt = career.MonthlySalary
	pc.SeveranceCurrency = career.Currency
	pc.SeverancePayerID = career.EmployerID
	pc.SeveranceEmployerCountryID = career.EmployerCountryID
	ms.ObligationMonthsLeft = 0
	ms.BoardNonSelections = 0
	ms.BoardMonthsUntilReview = 0

	oldFirmID := career.EmployerID
	decrementEmployerHeadcount(ws, ctx.Components, oldFirmID)
	clearCareerFields(career)
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelEmployedBy) {
		ws.Graph.Remove(edge.ID)
	}
	if pid == ws.ActiveActorID {
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.officer_up_or_out", nil), nil)
	}
	return true
}
