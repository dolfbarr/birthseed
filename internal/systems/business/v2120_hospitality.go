package business

import (
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// resolveBirthISO3 returns the ISO3 code of a person's birth country, or "".
func resolveBirthISO3(ws *kernel.WorldState, comps *kernel.ComponentRegistry, pc modern.PersonComponent) string {
	if ws == nil || comps == nil || pc.BirthCityID == 0 {
		return ""
	}
	bCityEnt := ws.Entities.Get(pc.BirthCityID)
	if bCityEnt == nil {
		return ""
	}
	bCity, hasCi, _ := kernel.GetComponent[modern.CityComponent](bCityEnt, comps, modern.CompCity)
	if !hasCi || bCity.CountryID == 0 {
		return ""
	}
	bCountryEnt := ws.Entities.Get(bCity.CountryID)
	if bCountryEnt == nil {
		return ""
	}
	bCC, hasCC, _ := kernel.GetComponent[modern.CountryComponent](bCountryEnt, comps, modern.CompCountry)
	if !hasCC {
		return ""
	}
	return bCC.ISO3
}

// applyV2120HospitalityAndFranchiseRevMod layers hands-on hospitality operations (menu tier,
// origin/ethnic cuisine authenticity, kitchen/FOH ratio, hygiene, stars, reputation),
// regional East Asian convenience/cafe saturation competition curves, and multi-venue scaling.
func applyV2120HospitalityAndFranchiseRevMod(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	fc *modern.FirmComponent,
	arch string,
	hostISO3 string,
	ownerPC modern.PersonComponent,
	hasOwnerPC bool,
	revMult float64,
	maxRevClamp float64,
) (float64, float64) {
	if modern.IsHospitalityArchetype(arch) || fc.HospitalityOps != nil {
		ops := modern.NormalizeHospitalityOps(fc.HospitalityOps)
		birthISO3 := ""
		var visited []string
		var heritage []modern.HeritageShare
		if hasOwnerPC {
			birthISO3 = resolveBirthISO3(ws, comps, ownerPC)
			visited = ownerPC.VisitedISO3s
			heritage = ownerPC.Heritage
		}
		if modern.IsHospitalityArchetype(arch) {
			hospMult := modern.ComputeHospitalityRevenueMult(ops, hostISO3, birthISO3, visited, heritage)
			revMult = kernel.Clamp(revMult*hospMult, 0.40, maxRevClamp+0.35)
		}
		// Multi-venue scaling for <30-staff SMB firms (diminishing return + cannibalization drag).
		if ops.VenueCount > 1 && fc.Headcount <= modern.VenueExpansionMaxStaffCap {
			venueFactor := modern.VenueMultiUnitRevenueFactor(ops.VenueCount)
			revMult = kernel.Clamp(revMult*venueFactor, 0.40, (maxRevClamp+0.35)*venueFactor)
			maxRevClamp = (maxRevClamp + 0.35) * venueFactor
		}
	}
	if marginMult, _ := modern.RegionalFranchiseSaturationFactor(hostISO3, arch); marginMult != 1.0 {
		revMult = kernel.Clamp(revMult*marginMult, 0.40, maxRevClamp)
	}
	return revMult, maxRevClamp
}

// tickHospitalityOpsMonthly advances hygiene score, reputation/review trends, pays monthly hygiene
// upkeep via SFC (business -> HouseholdPool), updates star ratings, and may enqueue deterministic
// health-inspection or food-critic interrupts (with Choices[0] strictly free/unblocked for MC safety).
func tickHospitalityOpsMonthly(
	ctx *kernel.TickContext,
	ws *kernel.WorldState,
	bid kernel.EntityID,
	fc *modern.FirmComponent,
	arch string,
	cc modern.CountryComponent,
	scaledWage kernel.Amount,
	ownerID kernel.EntityID,
) kernel.Amount {
	if !modern.IsHospitalityArchetype(arch) && fc.HospitalityOps == nil {
		return 0
	}
	ops := modern.NormalizeHospitalityOps(fc.HospitalityOps)
	venues := ops.VenueCount
	if venues < 1 {
		venues = 1
	}

	// 1. Pay monthly hygiene & food-safety maintenance budget via SFC.
	var hygieneSpent kernel.Amount
	if modern.IsHospitalityArchetype(arch) && cc.HouseholdPoolID != 0 && scaledWage > 0 {
		bps := modern.HygieneMonthlyCostPctBps(ops.HygieneBudgetTier)
		rawCost, err := kernel.MulDiv(scaledWage, bps*int64(venues), 10_000)
		if err == nil && rawCost > 0 {
			pay := minAmount(rawCost, ws.Ledger.Balance(bid, fc.Currency))
			if pay > 0 {
				if tErr := ws.Ledger.Transfer(ws.Clock.Tick, bid, cc.HouseholdPoolID, fc.Currency, pay, "business:hospitality_hygiene", false); tErr == nil {
					hygieneSpent = pay
				}
			}
			// Underfunded hygiene erodes hygiene score.
			if pay < rawCost {
				ops.HygieneScore = kernel.Clamp(ops.HygieneScore-4.5, 0, 100)
			}
		}
	}

	// 2. Monthly hygiene & reputation/review trend drift (multi-venue coordination drag adds inspection pressure).
	if modern.IsHospitalityArchetype(arch) {
		venueDrag := float64(venues-1) * 0.65
		switch ops.HygieneBudgetTier {
		case modern.HygieneBudgetMinimal:
			ops.HygieneScore = kernel.Clamp(ops.HygieneScore-1.6-venueDrag, 0, 100)
		case modern.HygieneBudgetStrict:
			ops.HygieneScore = kernel.Clamp(ops.HygieneScore+1.4-venueDrag*0.4, 0, 100)
		default:
			ops.HygieneScore = kernel.Clamp(ops.HygieneScore+0.2-venueDrag*0.6, 0, 100)
		}

		optRatio := modern.OptimalKitchenFOHRatio(ops.MenuTier)
		ratioQual := 1.0 - math.Min(1.0, math.Abs(ops.KitchenFOHRatio-optRatio)*3.0)
		trendDelta := (ratioQual-0.5)*1.8 + (ops.HygieneScore-70.0)*0.035 - venueDrag*0.25
		ops.ReviewTrend = kernel.Clamp(ops.ReviewTrend*0.75+trendDelta, -10, 10)
		ops.ReputationScore = kernel.Clamp(ops.ReputationScore+ops.ReviewTrend*0.35, 0, 100)

		// Star rating decay if hygiene collapses.
		if ops.HygieneScore < 50 && ops.StarRating > 0 {
			ops.StarRating--
		}
	}

	// 3. Monthly deterministic Hospitality Inspection & Food Critic interrupts (active actor only, 1 pending slot guard).
	if modern.IsHospitalityArchetype(arch) && ownerID != 0 && ownerID == ws.ActiveActorID && len(ws.PendingInterrupts) == 0 {
		rng := kernel.SplitRNG(ws.Seed, "biz:hospitality_evt", bid, ws.Clock.Tick)
		inspProb := 0.05 + float64(venues-1)*0.015
		if ops.HygieneScore < 65 {
			inspProb += 0.06
		}
		if ws.Clock.Tick >= ops.LastInspectionTick+12 && rng.Float64() < inspProb {
			ops.LastInspectionTick = ws.Clock.Tick
			fineAmt, _ := kernel.MulDiv(maxAmount(scaledWage, 200_000), 3500+int64(venues-1)*1000, 10_000)
			if ops.HygieneScore >= 82 {
				fineAmt = 0
			}
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         fmt.Sprintf("v212_hosp_insp:%d:%d", bid, ws.Clock.Tick),
				StoryletID: modern.StoryletHospitalityInspection,
				Tick:       ws.Clock.Tick,
				PhaseOrder: 43,
				EventSeq:   ws.NextEventSeq(),
				TargetID:   bid,
				Resource:   fc.Currency,
				Amount:     fineAmt,
				Title: kernel.NewTextRef("modern.story.v212_hosp_inspection.title", map[string]kernel.ParamValue{
					"Firm": kernel.EntityParam(bid),
				}),
				Body: kernel.NewTextRef("modern.story.v212_hosp_inspection.body", map[string]kernel.ParamValue{
					"Firm":    kernel.EntityParam(bid),
					"Hygiene": kernel.IntParam(int64(math.Round(ops.HygieneScore))),
				}),
				Choices: []kernel.InterruptChoice{
					{ID: "standard_audit", Label: kernel.NewTextRef("modern.story.v212_hosp_inspection.choice.standard", nil)},
					{ID: "deep_sanitize", Label: kernel.NewTextRef("modern.story.v212_hosp_inspection.choice.deep_sanitize", map[string]kernel.ParamValue{
						"Amount": kernel.MoneyValParam(maxAmount(fineAmt, scaledWage/4), fc.Currency),
					})},
				},
			})
		} else if ws.Clock.Tick >= ops.LastCriticTick+15 && ops.ReputationScore >= 58 && rng.Float64() < 0.045 {
			ops.LastCriticTick = ws.Clock.Tick
			tastingCost, _ := kernel.MulDiv(maxAmount(scaledWage, 200_000), 2500, 10_000)
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         fmt.Sprintf("v212_hosp_critic:%d:%d", bid, ws.Clock.Tick),
				StoryletID: modern.StoryletHospitalityFoodCritic,
				Tick:       ws.Clock.Tick,
				PhaseOrder: 44,
				EventSeq:   ws.NextEventSeq(),
				TargetID:   bid,
				Resource:   fc.Currency,
				Amount:     tastingCost,
				Title: kernel.NewTextRef("modern.story.v212_hosp_critic.title", map[string]kernel.ParamValue{
					"Firm": kernel.EntityParam(bid),
				}),
				Body: kernel.NewTextRef("modern.story.v212_hosp_critic.body", map[string]kernel.ParamValue{
					"Firm":  kernel.EntityParam(bid),
					"Stars": kernel.IntParam(int64(ops.StarRating)),
				}),
				Choices: []kernel.InterruptChoice{
					{ID: "serve_house_menu", Label: kernel.NewTextRef("modern.story.v212_hosp_critic.choice.house_menu", nil)},
					{ID: "chef_tasting", Label: kernel.NewTextRef("modern.story.v212_hosp_critic.choice.chef_tasting", map[string]kernel.ParamValue{
						"Amount": kernel.MoneyValParam(tastingCost, fc.Currency),
					})},
				},
			})
		}
	}

	opsCopy := ops
	fc.HospitalityOps = &opsCopy
	return hygieneSpent
}
