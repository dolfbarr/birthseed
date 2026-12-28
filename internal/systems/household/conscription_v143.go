package household

import (
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const conscriptionApprehensionChance = 0.18

// ProcessConscriptionTick advances active conscription service, stipends, stat drifts,
// deferred re-triggers, and domestic draft-evasion enforcement for the active actor.
func ProcessConscriptionTick(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	country modern.CountryComponent,
	hasGeo bool,
) {
	ProcessConscriptionTickWithSafety(ctx, ent, pc, city, country, hasGeo, false)
}

// ProcessConscriptionTickWithSafety advances conscription state while gating wartime/coercive call-ups
// and evasion arrests when suppressWartime (classroom or leaveOutFrightening) is active.
func ProcessConscriptionTickWithSafety(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	country modern.CountryComponent,
	hasGeo bool,
	suppressWartime bool,
) {
	if ctx == nil || ctx.State == nil || ent == nil || !ent.Alive || pc == nil || ent.ID != ctx.State.ActiveActorID {
		return
	}
	ws := ctx.State
	citID, citCC, citCity, citISO, okCit := resolveConscriptionCitizenship(ctx, *pc, city, country, hasGeo)
	if !okCit {
		return
	}
	policy := modern.CountryConscriptionPolicyFor(citISO)

	if modern.IsInAnyActiveConscription(pc.Conscription) {
		activeISO := pc.Conscription.CountryISO3
		if activeISO == "" {
			activeISO = citISO
		}
		activePol := modern.CountryConscriptionPolicyFor(activeISO)
		sID, sCC, sCity, sOK := findCountryAndCityByISO3(ctx, activeISO)
		if !sOK {
			sID, sCC, sCity = citID, citCC, citCity
		}

		// 1. Monthly SFC conscript stipend (TreasuryID -> ActorID; weekend SMN continues civilian job so no state pay).
		if !pc.Conscription.WeekendOnlyActive && activePol.StipendWageFrac > 0 && sCC.Currency != "" && sCity.MedianFormalWage > 0 {
			redenom := max(ws.RedenomFactor[sCC.Currency], 1.0)
			scaledMedian := modern.ScaledNominalAmount(sCity.MedianFormalWage, sCC.CPIIndex, redenom)
			stipendBps := int64(math.Round(activePol.StipendWageFrac * 10_000))
			if stipendLocal, err := kernel.MulDiv(scaledMedian, stipendBps, 10_000); err == nil && stipendLocal > 0 {
				payerID := sCC.TreasuryID
				if payerID == 0 {
					payerID = sCC.HouseholdPoolID
				}
				if payerID != 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, payerID, ent.ID, sCC.Currency, stipendLocal, "military:conscript_stipend", true)
				}
			}
		}

		// 2. Monthly physical fitness, health, and harshness-calibrated stress drifts.
		baseStress := kernel.Clamp(0.6*math.Max(activePol.HarshnessMult, 0.6), 0.4, 1.8)
		switch pc.Conscription.Status {
		case modern.ConscriptionStatusActive:
			if pc.Conscription.WeekendOnlyActive {
				baseStress *= 0.35
			} else {
				if curHP := ent.BaseStats[statHealth]; curHP < 95 {
					ent.BaseStats[statHealth] = kernel.Clamp(curHP+0.5, 0, 95)
				}
				pc.Conscription.FitnessAccum += 0.4
				for pc.Conscription.FitnessAccum >= 2.5 && pc.Conscription.FitnessGained < 2 {
					pc.Conscription.FitnessAccum -= 2.5
					pc.Conscription.FitnessGained++
					if pc.Innate.Physique == 0 {
						pc.Innate = pc.Innate.Normalized()
					}
					if pc.Innate.Physique < 20 {
						pc.Innate.Physique++
					}
				}
			}
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+baseStress, 0, 100)
		case modern.ConscriptionStatusCivilian:
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+baseStress*0.4, 0, 100)
		default:
		}

		// 3. Countdown & honorable completion restoring paused career/studies cleanly.
		pc.Conscription.MonthsLeft--
		if pc.Conscription.MonthsLeft <= 0 {
			wasActive := pc.Conscription.Status == modern.ConscriptionStatusActive
			pc.Conscription.MonthsLeft = 0
			pc.Conscription.Status = modern.ConscriptionStatusCompleted
			pc.Conscription.JobPausedForService = false
			pc.Conscription.WeekendOnlyActive = false
			delete(ent.Tags, modern.TagConscripted)
			if wasActive {
				if ent.Tags == nil {
					ent.Tags = make(map[string]bool)
				}
				ent.Tags[modern.TagVeteranService] = true
				ent.BaseStats["core:stat:reputation"] = kernel.Clamp(ent.BaseStats["core:stat:reputation"]+4.0, -100, 100)
			}
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_completed", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(sID),
			}), nil)
		}
		return
	}

	// Deferred conscription re-trigger when deferment term expires, degree finishes, or student drops out.
	if pc.Conscription.Status == modern.ConscriptionStatusDeferred {
		defISO := pc.Conscription.CountryISO3
		if defISO == "" {
			defISO = citISO
		}
		defPol := modern.CountryConscriptionPolicyFor(defISO)
		defID, _, _, okDef := findCountryAndCityByISO3(ctx, defISO)
		if !okDef {
			defID = citID
		}
		if pc.AgeYears > defPol.MaxAge {
			pc.Conscription.Status = modern.ConscriptionStatusCompleted
			pc.Conscription.DeferredUntilTick = 0
			return
		}
		if !suppressWartime && pc.LegalStatus != modern.LegalStatusIncarcerated && !hasPendingConscriptionInterrupt(ws) {
			timedOut := pc.Conscription.DeferredUntilTick > 0 && ws.Clock.Tick >= pc.Conscription.DeferredUntilTick
			studyEnded := pc.Conscription.BuyoutDeferCount == 0 && (pc.EnrolledDegree == "" || pc.DegreeMonthsLeft <= 0)
			if timedOut || studyEnded {
				pc.Conscription.DeferredUntilTick = 0
				enqueueConscriptionCallupInterrupt(ws, pc, defPol, defID, defISO)
			}
		}
		return
	}

	// Domestic draft-evasion apprehension hazard while remaining inside warrant country.
	if !suppressWartime && hasGeo && country.ISO3 != "" && pc.LegalStatus != modern.LegalStatusIncarcerated &&
		modern.HasDraftEvasionWarrant(pc.Conscription, country.ISO3, pc.AgeYears) &&
		!hasPendingConscriptionArrestInterrupt(ws) {
		rng := kernel.SplitRNG(ws.Seed, "conscription_evade_catch", ent.ID, ws.Clock.Tick)
		if rng.Float64() < conscriptionApprehensionChance {
			enqueueConscriptionEvasionArrestInterrupt(ws, pc.ResidenceCountryID, country.ISO3)
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_arrest_domestic", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(pc.ResidenceCountryID),
			}), nil)
		}
	}
	_ = policy
}

// ProcessConscriptionBirthday runs annual birthday conscription screening, Tier-3 peacetime
// registration Chronicle beats, medical exemptions, and Swiss Wehrpflichtersatzabgabe surcharges.
func ProcessConscriptionBirthday(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	country modern.CountryComponent,
	hasGeo bool,
) {
	ProcessConscriptionBirthdayWithSafety(ctx, ent, pc, city, country, hasGeo, false)
}

// ProcessConscriptionBirthdayWithSafety runs annual birthday conscription screening while suppressing
// wartime/active draft call-ups under classroom or leaveOutFrightening safety filters.
func ProcessConscriptionBirthdayWithSafety(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	country modern.CountryComponent,
	hasGeo bool,
	suppressWartime bool,
) {
	if ctx == nil || ctx.State == nil || ent == nil || !ent.Alive || pc == nil || ent.ID != ctx.State.ActiveActorID {
		return
	}
	ws := ctx.State

	// 1. Swiss Wehrpflichtersatzabgabe (3% annual exemption surcharge for unfit males up to age 37).
	if pc.Conscription.ExemptionTaxUntil > 0 && pc.AgeYears <= pc.Conscription.ExemptionTaxUntil && pc.LegalStatus != modern.LegalStatusIncarcerated {
		applySwissExemptionTax(ctx, ent, *pc, city, country, hasGeo)
	}

	citID, _, _, citISO, okCit := resolveConscriptionCitizenship(ctx, *pc, city, country, hasGeo)
	if !okCit {
		return
	}
	policy := modern.CountryConscriptionPolicyFor(citISO)

	switch policy.Tier {
	case modern.ConscriptionTierVolunteerOrNone:
		return
	case modern.ConscriptionTierDeJureSuspended:
		if policy.HasPeacetimeRegistration && !pc.Conscription.Tier3Registered &&
			pc.AgeYears >= 18 && pc.AgeYears <= 19 &&
			modern.IsConscriptionEligibleGender(policy, pc.BiologicalSex) {
			pc.Conscription.Tier3Registered = true
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_tier3_registered", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(citID),
			}), nil)
		}
		return
	case modern.ConscriptionTierSelectiveLottery, modern.ConscriptionTierUniversalActive:
	}

	if pc.Conscription.Status != modern.ConscriptionStatusNone || !modern.IsConscriptionEligibleGender(policy, pc.BiologicalSex) {
		// v5.0.0: Annual post-service Reservist In-Camp Training (ICT) recall (SGP/ISR/CHE/KOR/FIN).
		if !suppressWartime && pc.Conscription.Status == modern.ConscriptionStatusCompleted &&
			pc.LegalStatus != modern.LegalStatusIncarcerated && !hasPendingConscriptionInterrupt(ws) {
			if hasICT, maxResAge, cadenceMo := modern.HasReserveICTRecallPolicy(citISO); hasICT && pc.AgeYears <= maxResAge {
				if pc.Conscription.LastReserveICTTick == 0 || ws.Clock.Tick >= pc.Conscription.LastReserveICTTick+kernel.Tick(cadenceMo) {
					pc.Conscription.LastReserveICTTick = ws.Clock.Tick
					pc.Conscription.ReserveICTCount++
					ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+3.0, 0, 100)
					ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_reserve_ict", map[string]kernel.ParamValue{
						"Country": kernel.EntityParam(citID),
						"Count":   kernel.IntParam(int64(pc.Conscription.ReserveICTCount)),
					}), nil)
				}
			}
		}
		return
	}
	if pc.AgeYears > policy.MaxAge {
		pc.Conscription.Status = modern.ConscriptionStatusCompleted
		pc.Conscription.CountryISO3 = citISO
		return
	}
	if pc.AgeYears < policy.MinAge || pc.LegalStatus == modern.LegalStatusIncarcerated || hasPendingConscriptionInterrupt(ws) {
		return
	}

	var hcPtr *modern.HealthComponent
	if hc, hasHC, _ := kernel.GetComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth); hasHC {
		hcPtr = &hc
	}
	if modern.IsMedicallyExemptFromConscription(pc.CongenitalTraits, hcPtr, ent.BaseStats[statHealth]) {
		pc.Conscription.Status = modern.ConscriptionStatusExemptMedical
		pc.Conscription.CountryISO3 = citISO
		if policy.ExemptionTaxRate > 0 {
			pc.Conscription.ExemptionTaxUntil = 37
		}
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_exempt_medical", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(citID),
		}), nil)
		return
	}

	if suppressWartime {
		return
	}
	rng := kernel.SplitRNG(ws.Seed, "conscription_callup", ent.ID, ws.Clock.Tick)
	if rng.Float64() < policy.CallUpRate {
		enqueueConscriptionCallupInterrupt(ws, pc, policy, citID, citISO)
		return
	}
	if policy.Tier == modern.ConscriptionTierSelectiveLottery {
		pc.Conscription.Status = modern.ConscriptionStatusExemptQuota
		pc.Conscription.CountryISO3 = citISO
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_exempt_quota", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(citID),
		}), nil)
	}
}

func applySwissExemptionTax(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc modern.PersonComponent,
	resCity modern.CityComponent,
	resCC modern.CountryComponent,
	hasGeo bool,
) {
	ws := ctx.State
	cheID, cheCC, cheCity, okCHE := findCountryAndCityByISO3(ctx, "CHE")
	if !okCHE || cheCC.TreasuryID == 0 || cheCC.Currency == "" {
		return
	}
	cheRedenom := max(ws.RedenomFactor[cheCC.Currency], 1.0)
	cheFX := max(ws.Ledger.FXRates[cheCC.Currency], 0.0001)

	var annualUSD float64
	if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 && car.MonthlySalary > 0 {
		empFX := max(ws.Ledger.FXRates[car.Currency], 0.0001)
		annualUSD = float64(car.MonthlySalary) / empFX * 12.0
	} else {
		baseWage := cheCity.MedianFormalWage
		if baseWage <= 0 {
			baseWage = 650_000
		}
		scaledChe := modern.ScaledNominalAmount(baseWage, cheCC.CPIIndex, cheRedenom)
		annualUSD = float64(scaledChe) / cheFX * 12.0 * 0.50
	}
	taxUSD := annualUSD * 0.03
	taxChe := kernel.Amount(math.Round(taxUSD * cheFX))
	if taxChe <= 0 {
		return
	}
	fromCcy := cheCC.Currency
	if ws.Ledger.Balance(ent.ID, fromCcy) < taxChe && hasGeo && resCC.Currency != "" && ws.Ledger.Balance(ent.ID, resCC.Currency) > 0 {
		fromCcy = resCC.Currency
	}
	depth := max(resCity.MonthlyDepthUSD, 1_000_000_000)
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cheCC.TreasuryID, cheCC.Currency, fromCcy, taxChe, depth, "military:exemption_tax"); err == nil {
		sym := string(cheCC.Currency)
		if ctx.Catalog != nil {
			if rdef, okR := ctx.Catalog.ResourceDef(cheCC.Currency); okR && rdef.Symbol != "" {
				sym = rdef.Symbol
			}
		} else if rdef, okR := ws.Ledger.Defs[cheCC.Currency]; okR && rdef.Symbol != "" {
			sym = rdef.Symbol
		}
		amtStr := fmt.Sprintf("%s%d", sym, taxChe/100)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_exemption_tax", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(cheID),
			"Amount":  kernel.StrParam(amtStr),
		}), nil)
	}
}

func enqueueConscriptionCallupInterrupt(
	ws *kernel.WorldState,
	pc *modern.PersonComponent,
	policy modern.CountryConscriptionPolicy,
	citID kernel.EntityID,
	citISO string,
) {
	choices := []kernel.InterruptChoice{
		{ID: "serve_active", Label: kernel.NewTextRef("modern.story.conscription_callup_notice.choice_serve_active", nil)},
	}
	if policy.AllowsUniDeferment {
		choices = append(choices, kernel.InterruptChoice{
			ID:    "defer_university",
			Label: kernel.NewTextRef("modern.story.conscription_callup_notice.choice_defer_university", nil),
		})
	}
	if policy.CivilianAltMonths > 0 {
		choices = append(choices, kernel.InterruptChoice{
			ID:    "serve_civilian",
			Label: kernel.NewTextRef("modern.story.conscription_callup_notice.choice_serve_civilian", nil),
		})
	}
	if policy.BuyoutUSD > 0 {
		choices = append(choices, kernel.InterruptChoice{
			ID:    "pay_buyout",
			Label: kernel.NewTextRef("modern.story.conscription_callup_notice.choice_pay_buyout", nil),
		})
	}
	choices = append(choices, kernel.InterruptChoice{
		ID:    "evade_draft",
		Label: kernel.NewTextRef("modern.story.conscription_callup_notice.choice_evade_draft", nil),
	})

	pc.Conscription.PendingNoticeCountryISO3 = citISO
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%s_%d", modern.StoryletConscriptionCallup, citISO, ws.Clock.Tick),
		StoryletID: modern.StoryletConscriptionCallup,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhaseEvents),
		EventSeq:   ws.NextEventSeq(),
		TargetID:   citID,
		Title:      kernel.NewTextRef("modern.story.conscription_callup_notice.title", nil),
		Body: kernel.NewTextRef("modern.story.conscription_callup_notice.body", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(citID),
		}),
		Choices: choices,
	})
}

func enqueueConscriptionEvasionArrestInterrupt(ws *kernel.WorldState, targetCountryID kernel.EntityID, iso3 string) {
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%s_%d", modern.StoryletConscriptionEvasionArrest, iso3, ws.Clock.Tick),
		StoryletID: modern.StoryletConscriptionEvasionArrest,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhaseEvents),
		EventSeq:   ws.NextEventSeq(),
		TargetID:   targetCountryID,
		Title:      kernel.NewTextRef("modern.story.conscription_evasion_arrest.title", nil),
		Body: kernel.NewTextRef("modern.story.conscription_evasion_arrest.body", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(targetCountryID),
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "pay_fine_serve", Label: kernel.NewTextRef("modern.story.conscription_evasion_arrest.choice_pay_fine_serve", nil)},
			{ID: "forced_service", Label: kernel.NewTextRef("modern.story.conscription_evasion_arrest.choice_forced_service", nil)},
			{ID: "contest_indictment", Label: kernel.NewTextRef("modern.story.conscription_evasion_arrest.choice_contest_indictment", nil)},
		},
	})
}

func hasPendingConscriptionInterrupt(ws *kernel.WorldState) bool {
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == modern.StoryletConscriptionCallup {
			return true
		}
	}
	return false
}

func hasPendingConscriptionArrestInterrupt(ws *kernel.WorldState) bool {
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == modern.StoryletConscriptionEvasionArrest {
			return true
		}
	}
	return false
}

func resolveConscriptionCitizenship(
	ctx *kernel.TickContext,
	pc modern.PersonComponent,
	resCity modern.CityComponent,
	resCC modern.CountryComponent,
	hasGeo bool,
) (kernel.EntityID, modern.CountryComponent, modern.CityComponent, string, bool) {
	ws := ctx.State
	if pc.CitizenshipCountryID != 0 {
		if cEnt := ws.Entities.Get(pc.CitizenshipCountryID); cEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); ok && cc.ISO3 != "" {
				cityOut := resCity
				if !hasGeo || resCC.ISO3 != cc.ISO3 {
					if fc, okFC := firstCityOfCountry(ctx, cEnt.ID); okFC {
						cityOut = fc
					}
				}
				return cEnt.ID, cc, cityOut, strings.ToUpper(cc.ISO3), true
			}
		}
	}
	if len(pc.CitizenshipISO3s) > 0 {
		iso := strings.ToUpper(strings.TrimSpace(pc.CitizenshipISO3s[0]))
		if iso != "" {
			if cID, cc, fc, ok := findCountryAndCityByISO3(ctx, iso); ok {
				return cID, cc, fc, iso, true
			}
			if hasGeo {
				return pc.ResidenceCountryID, resCC, resCity, iso, true
			}
			return 0, modern.CountryComponent{ISO3: iso}, modern.CityComponent{}, iso, true
		}
	}
	if hasGeo && resCC.ISO3 != "" {
		return pc.ResidenceCountryID, resCC, resCity, strings.ToUpper(resCC.ISO3), true
	}
	return 0, modern.CountryComponent{}, modern.CityComponent{}, "", false
}

func findCountryAndCityByISO3(ctx *kernel.TickContext, iso3 string) (kernel.EntityID, modern.CountryComponent, modern.CityComponent, bool) {
	ws := ctx.State
	key := strings.ToUpper(strings.TrimSpace(iso3))
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); ok && strings.EqualFold(cc.ISO3, key) {
			fc, _ := firstCityOfCountry(ctx, cid)
			return cid, cc, fc, true
		}
	}
	return 0, modern.CountryComponent{}, modern.CityComponent{}, false
}

func firstCityOfCountry(ctx *kernel.TickContext, countryID kernel.EntityID) (modern.CityComponent, bool) {
	ws := ctx.State
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		if ci, ok, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); ok && ci.CountryID == countryID {
			return ci, true
		}
	}
	return modern.CityComponent{}, false
}
