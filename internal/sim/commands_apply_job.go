package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// --- 6. ApplyJob (Tiered Remote Work + Timezone/Visa Gates + Transparent Odds) ---

type ApplyJobPayload struct {
	CareerDefID  string          `json:"career_def_id"`
	TargetCityID kernel.EntityID `json:"target_city_id"`
	RemoteTier   string          `json:"remote_tier,omitempty"`
}

type applyJobPlan struct {
	ActorID         kernel.EntityID
	CareerDef       modern.CareerDef
	FirmID          kernel.EntityID
	TargetCityID    kernel.EntityID
	TargetCountryID kernel.EntityID
	Currency        kernel.ResourceID
	RemoteTier      string
	MonthlySalary   kernel.Amount
	FinalOdds       float64
}

type applyJobHandler struct{ eng *Engine }

func (h *applyJobHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ApplyJobPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	cdef, ok := h.eng.Bundle.Careers[p.CareerDefID]
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown career %q", ErrInvalidCommand, p.CareerDefID)
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	minCareerAge := 18
	switch {
	case cdef.ID == "esports_rookie":
		minCareerAge = 16
	case cdef.ID == "pro_athlete_rookie" || modern.IsEsportsProCareer(cdef.ID):
		minCareerAge = 17
	}
	if cdef.MinAge > minCareerAge {
		minCareerAge = cdef.MinAge
	}
	if pc.AgeYears < minCareerAge {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: minCareerAge, Detail: fmt.Sprintf("available from age %d", minCareerAge)}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot apply for employment while incarcerated"}
	}
	if pc.Retired {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot apply for employment while retired",
		}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot apply for employment during compulsory military service",
		}
	}
	if pc.CivicOffice != nil && pc.CivicOffice.Rung >= 2 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "full-time public office holders cannot hold private employment",
		}
	}
	hcAct, hasHCAct, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	var hcPtr *modern.HealthComponent
	if hasHCAct {
		hcPtr = &hcAct
	}
	if cdef.ID == "field_technician" && modern.HasMobilityLimitation(pc.CongenitalTraits, hcPtr) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "physical field role incompatible with mobility condition"}
	}
	if pc.ActiveInterview != nil {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "interview already in progress"}
	}
	targetCityID := p.TargetCityID
	if targetCityID == 0 {
		targetCityID = pc.ResidenceCityID
	}
	tCityEnt := state.Entities.Get(targetCityID)
	if tCityEnt == nil || tCityEnt.Kind != kernel.KindCity {
		return ActionPlan{}, fmt.Errorf("%w: invalid target city %d", ErrInvalidCommand, targetCityID)
	}
	tCity, ok, _ := kernel.GetComponent[modern.CityComponent](tCityEnt, h.eng.Components, modern.CompCity)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing city component", ErrInvalidCommand)
	}
	tCountryEnt := state.Entities.Get(tCity.CountryID)
	tCC, ok, _ := kernel.GetComponent[modern.CountryComponent](tCountryEnt, h.eng.Components, modern.CompCountry)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing target country component", ErrInvalidCommand)
	}

	activeTags := h.eng.actorActiveCredTags(state, actor, tCC.ISO3)
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, tCC.ISO3)
	hobAct := h.eng.actorHobbies(state, actor)
	techWaiver := modern.HasTechHobbySynergy(hobAct) && (cdef.ID == "it_support_tech" || cdef.ID == "junior_developer")
	if cdef.RequiredDegree != "" && !techWaiver && !modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, cdef.RequiredDegree, "", tCC.ISO3, hasMeister) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: fmt.Sprintf("requires degree %q", cdef.RequiredDegree)}
	}
	mm := modern.EvaluateCareerMajorMatchWithFaculties(cdef, pc.EarnedDegrees, pc.Degrees, tCC.ISO3, hasMeister, h.eng.Bundle.FacultyList())
	if mm.HardBlocked {
		reqMaj := ""
		if len(cdef.RequiredMajors) > 0 {
			reqMaj = cdef.RequiredMajors[0]
		}
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: fmt.Sprintf("requires regulated faculty %q", reqMaj)}
	}
	if cdef.RequiredCredTag != "" && !slices.Contains(activeTags, cdef.RequiredCredTag) {
		// v2.17.0 G4: >= 60m Military Aviator flight duty grants direct ATPL eligibility for commercial airline roles.
		aviatorATPLBypass := cdef.RequiredCredTag == "atpl_pilot" &&
			(cdef.ID == "commercial_first_officer" || cdef.ID == "airline_captain") &&
			modern.HasMilitaryAviatorATPLCredit(pc.Military)
		if !aviatorATPLBypass {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: fmt.Sprintf("requires license %q in %s", cdef.RequiredCredTag, tCC.ISO3)}
		}
	}
	if cdef.RequireCleanRecord && len(pc.CriminalRecord) > 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Clean criminal record required",
			PrereqTextRU: "Требуется отсутствие судимости",
			Detail:       fmt.Sprintf("role %q requires a clean criminal record", cdef.ID),
		}
	}
	if modern.IsJudicialRole(cdef.ID) {
		minJudAge := modern.JudicialMinAgeForCountry(tCC.ISO3)
		if pc.AgeYears < minJudAge {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusAgeLocked,
				MinAge: minJudAge,
				Detail: fmt.Sprintf("judicial appointment in %s requires age %d+", tCC.ISO3, minJudAge),
			}
		}
		if syn := loadSyndicate(actor, h.eng.Components); syn.Rank > modern.SyndRankNone {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "Judicial incompatibility (syndicate)",
				PrereqTextRU: "Несовместимость статуса судьи",
				Detail:       "active syndicate members cannot hold judicial office",
			}
		}
	}
	activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	if cdef.RequireSurgicalResidency && (pc.ClinicalTraining == nil || !pc.ClinicalTraining.SurgicalCompleted) {
		alreadySurgeon := modern.IsPracticingSurgeonRole(activeCar.CareerDefID)
		if !alreadySurgeon {
			for _, hist := range pc.CareerHistory {
				if modern.IsPracticingSurgeonRole(hist.PeakRoleDefID) || modern.IsPracticingSurgeonRole(hist.LastCareerDefID) {
					alreadySurgeon = true
					break
				}
			}
		}
		if !alreadySurgeon {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Requires completed Surgical Residency",
				PrereqTextRU: "Требуется завершённая хирургическая ординатура",
				Detail:       fmt.Sprintf("role %q requires completed surgical residency", cdef.ID),
			}
		}
	}
	effHist := modern.EffectiveCareerHistory(pc.CareerHistory, activeCar, state.Clock.Tick)
	rep := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	mobImp := modern.HasMobilityLimitation(pc.CongenitalTraits, hcPtr)
	if modern.IsSpecialHobbyCareer(cdef.ID) {
		hasBach := modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", tCC.ISO3, hasMeister)
		coachMo := modern.CoachingMonthsFromHistory(effHist)
		if okGate, reason := modern.MeetsHobbyCareerGate(cdef.ID, pc.AgeYears, rep, pc.Innate.Normalized().Charisma, hasBach, mobImp, coachMo, hobAct); !okGate {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: reason}
		}
	}

	remoteTier := p.RemoteTier
	if remoteTier == "" {
		remoteTier = cdef.RemoteTier
	}
	// Enforce tiered remote-work & timezone/residency gates.
	switch remoteTier {
	case modern.RemoteOnsite:
		if targetCityID != pc.ResidenceCityID {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "onsite role requires residing in target city"}
		}
	case modern.RemoteDomestic:
		if tCity.CountryID != pc.ResidenceCountryID {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "domestic remote role requires residing in employer country"}
		}
	case modern.RemoteRegional:
		if cdef.RemoteTier != modern.RemoteRegional && cdef.RemoteTier != modern.RemoteGlobal {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: fmt.Sprintf("role %q is not eligible for regional remote", cdef.ID)}
		}
		tzDiff := tCC.TZOffset - resCC.TZOffset
		if tzDiff < 0 {
			tzDiff = -tzDiff
		}
		if tzDiff > 6 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: fmt.Sprintf("regional remote exceeds max timezone gap (%dh > 6h)", tzDiff)}
		}
	case modern.RemoteGlobal:
		if cdef.RemoteTier != modern.RemoteGlobal {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: fmt.Sprintf("role %q is not eligible for global remote", cdef.ID)}
		}
	default:
		return ActionPlan{}, fmt.Errorf("%w: invalid remote_tier %q", ErrInvalidCommand, remoteTier)
	}

	// Locate the healthiest alive firm in (targetCityID, cdef.SectorID), preferring a sponsoring employer when eligible.
	firmID, firmSponsorTier, firmIsMNC := h.eng.findBestHiringFirm(state, targetCityID, cdef.SectorID)
	if firmID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: fmt.Sprintf("no hiring firm in sector %q for city %d", cdef.SectorID, targetCityID)}
	}
	// v5.0.0: 6-axis structural bias & gender institutional gates (ADR-0008).
	biasIn := modern.BuildBiasContext(state, h.eng.Components, actor, pc, tCity, tCC, cdef.SectorID, cdef.Rung, firmIsMNC, h.eng.contentFilter, h.eng.leaveOutFrightening)
	biasOut := modern.EvaluateStructuralBias(biasIn)
	if biasOut.BlockedReasonCode != "" && (remoteTier == modern.RemoteOnsite || remoteTier == modern.RemoteDomestic) &&
		(cdef.RequiredDegree != "" || cdef.Rung >= 2 || cdef.SectorID == "public" || cdef.SectorID == "education" || cdef.SectorID == "legal") {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrorCode(biasOut.BlockedReasonCode),
			Status: wire.ActionStatusPrereq,
			Detail: biasOut.BlockedReasonCode,
		}
	}
	salaryMult := 1.0
	if remoteTier == modern.RemoteOnsite || remoteTier == modern.RemoteDomestic {
		citISO := resolveCountryISO3(state, h.eng.Components, pc.CitizenshipCountryID)
		if okW, wErr := modern.CanWorkLocally(pc, citISO, tCC.ISO3, firmID, firmSponsorTier, state.Clock.Tick); !okW {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: wErr}
		}
		// v5.0.0: Trailing-spouse dependent visa EAD check (e.g. USA H-4 requires EAD before local employment).
		if av := modern.FindActiveVisa(pc.ActiveVisas, tCC.ISO3, state.Clock.Tick); av != nil && av.Kind == modern.VisaSpouseFamily && tCC.ISO3 == "USA" {
			if okEAD, eadErr := modern.CanTrailingSpouseWork(tCC.ISO3, modern.VisaSkilledWork, pc.TrailingSpouseEADActive); !okEAD {
				return ActionPlan{}, &ActionBlockedError{Code: ErrorCode(eadErr), Status: wire.ActionStatusPrereq, Detail: eadErr}
			}
		}
		if okRes, sMult, _, rErr := modern.CheckVisaJobRestrictions(pc, citISO, tCC.ISO3, cdef.SectorID, cdef.TrackID, cdef.Rung, firmID, state.Clock.Tick); !okRes {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: rErr}
		} else if sMult > 0 && sMult < 1.0 {
			salaryMult = sMult
		}
	}

	// Compute unified v5.0.0 calibrated salary (TradableWageDispersion + SectorBonuses + MNC premium + RemoteGeoLocalizationMultV5 + bias WageMult).
	scale := modern.NominalScale(tCC.CPIIndex, state.RedenomFactor[tCC.Currency])
	colaMult := 1.0
	crossBorderNoWorkAuth := false
	if (remoteTier == modern.RemoteRegional || remoteTier == modern.RemoteGlobal) && tCity.CountryID != pc.ResidenceCountryID {
		empWageUSD := float64(modern.ConvertCurrencyFX(state, tCity.MedianFormalWage, tCC.Currency, kernel.ReserveCurrency)) / 100.0
		resWageUSD := empWageUSD
		if resCityEnt := state.Entities.Get(pc.ResidenceCityID); resCityEnt != nil {
			if rCity, okRC, _ := kernel.GetComponent[modern.CityComponent](resCityEnt, h.eng.Components, modern.CompCity); okRC && rCity.MedianFormalWage > 0 {
				resCcy := tCC.Currency
				if resCtyEnt := state.Entities.Get(pc.ResidenceCountryID); resCtyEnt != nil {
					if rCC, okRCC, _ := kernel.GetComponent[modern.CountryComponent](resCtyEnt, h.eng.Components, modern.CompCountry); okRCC {
						resCcy = rCC.Currency
					}
				}
				resWageUSD = float64(modern.ConvertCurrencyFX(state, rCity.MedianFormalWage, resCcy, kernel.ReserveCurrency)) / 100.0
			}
		}
		colaMult = modern.RemoteGeoLocalizationMultV5(resWageUSD, empWageUSD, firmIsMNC && remoteTier == modern.RemoteGlobal)
		citISO := resolveCountryISO3(state, h.eng.Components, pc.CitizenshipCountryID)
		if okW, _ := modern.CanWorkLocally(pc, citISO, tCC.ISO3, firmID, firmSponsorTier, state.Clock.Tick); !okW {
			crossBorderNoWorkAuth = true
		}
	}
	tierMult := modern.UniTierStartingSalaryMult(pc.EarnedDegrees, cdef.Rung, modern.TotalCareerMonths(effHist))
	secBonus := 0.0
	if tCity.SectorBonuses != nil {
		secBonus = tCity.SectorBonuses[cdef.SectorID]
	}
	nashMult := 1.0
	if tCC.LaborMarketTightness > 0 {
		nashMult = modern.ComputeDMPLaborMetrics(tCC.NaturalUnemp, tCC.NaturalUnemp, 0.02, tCC.LaborMarketTightness).NashWageMult
	}
	mincerMult := modern.MincerEarningsMultiplier(float64(modern.TotalCareerMonths(effHist))/12.0, 0)
	salary := modern.ComputeJobOfferSalary(modern.JobOfferSalaryInput{
		MedianFormalWage: tCity.MedianFormalWage,
		GDPPerCapUSD:     tCC.GDPPerCapitaUSD,
		SectorID:         cdef.SectorID,
		Rung:             cdef.Rung,
		WageMult:         cdef.WageMult,
		SectorBonus:      secBonus,
		IsMNC:            firmIsMNC,
		COLAMult:         colaMult,
		Scale:            scale,
		TierMult:         tierMult,
		NashMult:         nashMult,
		MincerMult:       mincerMult,
		StudentCapMult:   salaryMult,
	})
	if biasOut.WageMult > 0 && math.Abs(biasOut.WageMult-1.0) > 0.001 {
		salary = max(100, kernel.Amount(math.Round(float64(salary)*biasOut.WageMult)))
	}

	// Compute transparent odds breakdown via unified v0.8.2 evaluator (pure read-only, zero RNG).
	edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	unemp := tCountryEnt.BaseStats["modern:stat:unemployment"]
	expMatch := modern.EvaluateCareerExperienceMatch(
		cdef, pc.CareerHistory, activeCar, pc.EarnedDegrees, pc.Degrees,
		activeTags, tCC.ISO3, hasMeister, state.Clock.Tick,
	)
	agg := h.eng.itemAggregateEffects(state, actor.ID)
	extraCred := agg.NetworkingBonus
	if remoteTier != modern.RemoteOnsite {
		extraCred += agg.RemoteInterviewAdd
	}
	extraCred += modern.HobbyCareerExtraCredBonus(hobAct, cdef)
	if cdef.ID == "commissioned_officer" && actor.Tags[modern.TagVeteranService] && expMatch.ExperienceOnlyDelta < 0.04 {
		extraCred += 0.04
	}
	// v2.17.0 G2 & G3: Named research h-index boost on science/education and Civil-Service Exam fast-track on policy roles.
	if cdef.TrackID == "science" || cdef.TrackID == "education" {
		extraCred += modern.ResearchAcademicHiringBonus(pc.ResearchRecords, pc.HIndex)
	}
	if cdef.TrackID == "policy" && (actor.Tags[modern.TagCivilServiceCertified] || actor.Tags[modern.CivilServiceTagForISO(tCC.ISO3)]) {
		extraCred += 0.18
	}
	jobTrack := cdef.TrackID
	if jobTrack == "" {
		jobTrack = cdef.SectorID
	}
	prisonEdu := actor.Tags["prison_ged"] || (pc.PrisonState != nil && pc.PrisonState.PrisonEduCompleted)
	crimBlocked, crimDelta := modern.EvaluateCriminalCareerImpactForTrack(pc.CriminalRecord, cdef.SectorID, cdef.TrackID, cdef.Rung, prisonEdu)
	if crimBlocked {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Record Barred",
			PrereqTextRU: "Судимость",
			Detail:       "criminal_record_sector_blocked",
		}
	}
	langDelta := modern.ForeignJobLanguageLogDelta(pc.LanguageFluencies, tCC.ISO3, cdef.SectorID)
	unionBonus := modern.UnionInterviewBonus(pc.UnionActive, pc.UnionSectorID, cdef.SectorID)

	odds := h.eng.computeInterviewOddsForTarget(modern.InterviewOddsInput{
		Edu:                   edu,
		Rep:                   rep,
		Unemp:                 unemp,
		Career:                cdef,
		RemoteTier:            remoteTier,
		ChronicBurnout:        pc.ChronicBurnout,
		Innate:                pc.Innate,
		CongenitalTraits:      pc.CongenitalTraits,
		EarnedTraits:          pc.EarnedTraits,
		MajorMatch:            mm,
		ExpMatch:              expMatch,
		CredBonus:             h.eng.careerCredentialBonus(cdef, activeTags) + extraCred,
		PublicationsCount:     pc.PublicationsCount,
		UniTierHiringDelta:    modern.UniTierHiringDeltaForWorkISO(pc.EarnedDegrees, cdef.Rung, tCC.ISO3),
		VeteranHiringBonus:    modern.VeteranInterviewBonus(actor.Tags, tCC.ISO3, jobTrack),
		PrepBonus:             0,
		PitchDelta:            0,
		CriminalLogDelta:      crimDelta,
		LanguageLogDelta:      langDelta,
		UnionBonus:            unionBonus,
		CrossBorderNoWorkAuth: crossBorderNoWorkAuth,
		UnemployedMonths:      pc.UnemployedMonths,
		AgeYears:              pc.AgeYears,
	}, targetCityID, firmID)

	dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
	for _, f := range odds.Factors {
		dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
			Delta:  f.Delta,
		})
	}

	roleRef := kernel.NewTextRef(cdef.NameKey, nil)
	salFmt := h.eng.FormatDisplayMoney(salary, tCC.Currency)
	perMoRef := kernel.NewTextRef("modern.delta.per_month", map[string]kernel.ParamValue{"Amount": kernel.StrParam(salFmt)})
	noOfferRef := kernel.NewTextRef("modern.delta.no_offer", nil)
	failDeltaRef := kernel.NewTextRef("modern.delta.interview_failed", nil)
	return ActionPlan{
		CommandType: CmdApplyJob,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", actor.BaseStats["core:stat:stress"]),
			After:  fmt.Sprintf("%.0f", clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)),
			Delta:  "+3",
		}},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      odds.BaseRate,
			Factors:       dtoFactors,
			FinalOdds:     odds.FinalOdds,
			Deterministic: false,
		},
		OnSuccess: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.interview", nil),
			Before:   "-",
			After:    salFmt + "/month",
			AfterRef: &perMoRef,
			Delta:    h.eng.RenderTextRef("en", roleRef),
			DeltaRef: &roleRef,
		}},
		OnFailure: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.job", nil),
			Before:   "-",
			After:    "No offer",
			AfterRef: &noOfferRef,
			Delta:    "Rejected at panel (+1 Education)",
			DeltaRef: &failDeltaRef,
		}},
		InternalData: applyJobPlan{
			ActorID:         actor.ID,
			CareerDef:       cdef,
			FirmID:          firmID,
			TargetCityID:    targetCityID,
			TargetCountryID: tCity.CountryID,
			Currency:        tCC.Currency,
			RemoteTier:      remoteTier,
			MonthlySalary:   salary,
			FinalOdds:       odds.FinalOdds,
		},
	}, nil
}

func (h *applyJobHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(applyJobPlan)
	if !ok {
		return fmt.Errorf("%w: invalid apply_job plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)

	// Hybrid Pipeline (v0.8.0 Decision A4): targeted vacancy application queues Stage 1 Recruiter Screen
	// for the next monthly tick, unifying all hiring cleanly under the 3-stage interview loop!
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if hasPC {
		pc.ActiveInterview = &modern.InterviewState{
			Stage:           "screen_queued",
			CareerDefID:     p.CareerDef.ID,
			FirmID:          p.FirmID,
			TargetCityID:    p.TargetCityID,
			TargetCountryID: p.TargetCountryID,
			RemoteTier:      p.RemoteTier,
			Currency:        p.Currency,
			EstSalary:       p.MonthlySalary,
			ScheduledTick:   ws.Clock.Tick,
			TargetedApply:   true,
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
	}
	return nil
}
