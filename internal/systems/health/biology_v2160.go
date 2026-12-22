package health

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const hrtMonthlyUSD kernel.Amount = 6_500 // $65/mo baseline hormone replacement therapy

// tickBiologicalMilestonesV2160 manages country-calibrated female menarche, male voice breaking,
// individualized natural/early/POI menopause, surgical menopause, and HRT clinical mitigation.
func (s *System) tickBiologicalMilestonesV2160(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	hc *modern.HealthComponent,
	cityPtr *modern.CityComponent,
	ccPtr *modern.CountryComponent,
	oopFrac float64,
	hasGeo, isActive bool,
) bool {
	if ent == nil || !ent.Alive || pc == nil {
		return false
	}
	ws := ctx.State
	changed := false
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	ageMonths := int(ws.Clock.Tick - pc.BirthTick)
	if ageMonths < 0 {
		ageMonths = pc.AgeYears * 12
	}
	birthYear := ws.Clock.Year(ws.Clock.Tick) - pc.AgeYears
	iso3, region := "USA", "north_america"
	gdp := 45_000.0
	if ccPtr != nil {
		if ccPtr.ISO3 != "" {
			iso3 = ccPtr.ISO3
		}
		if ccPtr.Region != "" {
			region = ccPtr.Region
		}
		if ccPtr.GDPPerCapitaUSD > 0 {
			gdp = ccPtr.GDPPerCapitaUSD
		}
	}
	settlement := ""
	if cityPtr != nil {
		settlement = cityPtr.SettlementTier
	}

	// 1. Lazy deterministic sampling of developmental & reproductive milestones.
	switch pc.BiologicalSex {
	case modern.BioSexFemale:
		if pc.MenarcheAgeMonths == 0 {
			mRNG := kernel.SplitRNG(ws.Seed, "bio_menarche_v2160", ent.ID, 0)
			pc.MenarcheAgeMonths = modern.SampleMenarcheAgeMonths(iso3, region, gdp, settlement, birthYear, pc.FamilyWealthClass, mRNG)
			if ageMonths >= pc.MenarcheAgeMonths {
				pc.MenarcheOccurred = true
			}
			changed = true
		}
		if pc.MenopauseAgeMonths == 0 && pc.AgeYears >= 16 {
			sm, hasSm := modern.GetHabit(hc, modern.HabitSmoking)
			smoker := hasSm && (sm.Stage == modern.HabitStageCasual || sm.Stage == modern.HabitStageDependent)
			underweight := pc.FamilyWealthClass == modern.FamilyClassExtremePoverty && gdp < 4_500
			mRNG := kernel.SplitRNG(ws.Seed, "bio_menopause_v2160", ent.ID, 0)
			pc.MenopauseAgeMonths = modern.SampleMenopauseAgeMonths(iso3, region, gdp, smoker, underweight, mRNG)
			if ageMonths >= pc.MenopauseAgeMonths {
				pc.MenopauseOccurred = true
			}
			changed = true
		}

		// 2. Female Menarche beat.
		if !pc.MenarcheOccurred && pc.MenarcheAgeMonths > 0 && ageMonths >= pc.MenarcheAgeMonths {
			pc.MenarcheOccurred = true
			changed = true
			if isActive {
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.menarche_reached", nil), nil)
			}
		}

		// 3. Natural, Early (40-44), or POI (<40) Menopause beat.
		if !pc.MenopauseOccurred && !pc.SurgicalMenopause && pc.MenopauseAgeMonths > 0 && ageMonths >= pc.MenopauseAgeMonths {
			pc.MenopauseOccurred = true
			pc.TryingToConceive = false
			changed = true
			if isActive {
				key := "modern.chron.menopause_natural"
				switch {
				case pc.AgeYears < 40:
					key = "modern.chron.menopause_poi"
				case pc.AgeYears < 45:
					key = "modern.chron.menopause_early"
				}
				ctx.RecordChronicle("health", kernel.NewTextRef(key, nil), nil)
			}
		}

		// 4. Surgical menopause roll (hysterectomy/bilateral oophorectomy, age 30..53).
		if !pc.MenopauseOccurred && !pc.SurgicalMenopause && pc.PregnancyMonthsLeft == 0 && pc.AgeYears >= 30 && pc.AgeYears < 54 {
			annP := modern.AnnualSurgicalMenopauseProb(pc.AgeYears, iso3, gdp)
			if annP > 0 {
				moP := annP / float64(tpy)
				if kernel.SplitRNG(ws.Seed, "bio_surg_meno_v2160", ent.ID, ws.Clock.Tick).Float64() < moP {
					pc.SurgicalMenopause = true
					pc.MenopauseOccurred = true
					pc.MenopauseAgeMonths = ageMonths
					pc.TryingToConceive = false
					changed = true
					if isActive {
						ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.menopause_surgical", nil), nil)
					}
				}
			}
		}

		// 5. Active HRT monthly clinical billing (SFC conserved transfer to HouseholdPool).
		if pc.HRTActive && isActive {
			costLocal := kernel.Amount(0)
			if hasGeo && ccPtr != nil && ccPtr.Currency != "" && ccPtr.HouseholdPoolID != 0 {
				costLocal = modern.ComputeHealthServiceCostLocal(ws, ctx.Components, cityPtr, ccPtr, hrtMonthlyUSD, oopFrac)
			}
			if costLocal > 0 {
				if ws.Ledger.Balance(ent.ID, ccPtr.Currency) >= costLocal {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, ent.ID, ccPtr.HouseholdPoolID, ccPtr.Currency, costLocal, "health:hrt", false)
				} else {
					pc.HRTActive = false
					changed = true
					ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.hrt_paused_funds", nil), nil)
				}
			}
		}
	case modern.BioSexMale:
		if pc.VoiceBreakAgeMonths == 0 {
			vRNG := kernel.SplitRNG(ws.Seed, "bio_voice_break_v2160", ent.ID, 0)
			pc.VoiceBreakAgeMonths = modern.SampleVoiceBreakAgeMonths(iso3, region, gdp, settlement, birthYear, pc.FamilyWealthClass, vRNG)
			if ageMonths >= pc.VoiceBreakAgeMonths {
				pc.VoiceBreakOccurred = true
			}
			changed = true
		}
		if !pc.VoiceBreakOccurred && pc.VoiceBreakAgeMonths > 0 && ageMonths >= pc.VoiceBreakAgeMonths {
			pc.VoiceBreakOccurred = true
			changed = true
			if isActive {
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.voice_break_reached", nil), nil)
			}
		}
	}

	return changed
}
