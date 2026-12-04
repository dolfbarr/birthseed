package sim

import (
	"encoding/json"
	"fmt"
	"math"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
	"worldline/internal/statsdb"
)

// v0.6/v0.8 Structured Education, Child Schooling, Active Job-Search & Tiered Campaign commands.
const (
	CmdEnrollEducation = "enroll_education"
	CmdSetChildSchool  = "set_child_school"
	CmdRunCampaign     = "run_campaign"
	CmdToggleJobSearch = "toggle_job_search"
)

func (e *Engine) registerEducationCommands() {
	e.RegisterCommand(CmdEnrollEducation, &enrollEducationHandler{eng: e})
	e.RegisterCommand(CmdSetChildSchool, &setChildSchoolHandler{eng: e})
	e.RegisterCommand(CmdRunCampaign, &runCampaignHandler{eng: e})
	e.RegisterCommand(CmdToggleJobSearch, &toggleJobSearchHandler{eng: e})
}

// --- 1. EnrollEducation (night_school | secondary_track | degree with ISCED-F faculty, specialization, minor & student loan) ---

type EnrollEducationPayload struct {
	Kind             string `json:"kind"`                        // "night_school", "secondary_track", "degree"
	Track            string `json:"track,omitempty"`             // for secondary_track: stem, economics, humanities, trades, athletics
	DegreeTier       string `json:"degree_tier,omitempty"`       // vocational, bachelors, masters, mba, professional, phd
	MajorID          string `json:"major_id,omitempty"`          // ISCED-F faculty ID (defaults if omitted)
	SpecializationID string `json:"specialization_id,omitempty"` // optional narrow sub-specialization
	MinorMajorID     string `json:"minor_major_id,omitempty"`    // optional interdisciplinary minor (bachelors only)
	UseLoan          bool   `json:"use_loan,omitempty"`          // deferred student loan (CreditScore >= 620)
}

type enrollEducationPlan struct {
	ActorID          kernel.EntityID
	Kind             string
	Track            string
	DegreeTier       string
	MajorID          string
	SpecializationID string
	MinorMajorID     string
	CountryISO3      string
	CityID           kernel.EntityID
	DurationMo       int
	TuitionLocal     kernel.Amount
	UsedVoucher      bool
	UseLoan          bool
	LoanAnnualRate   float64
	Currency         kernel.ResourceID
	HHPoolID         kernel.EntityID
	DepthUSD         kernel.Amount
	FinalOdds        float64
	Deterministic    bool
}

type enrollEducationHandler struct{ eng *Engine }

func (h *enrollEducationHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p EnrollEducationPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, fmt.Errorf("%w: cannot enroll in education while incarcerated", ErrInvalidCommand)
	}

	switch p.Kind {
	case "night_school":
		if pc.AgeYears < 8 {
			return ActionPlan{}, fmt.Errorf("%w: night school requires age 8+ (current age %d)", ErrInvalidCommand, pc.AgeYears)
		}
		if pc.SchoolStatus == modern.SchoolStatusNightSchool {
			return ActionPlan{}, fmt.Errorf("%w: already enrolled in night school", ErrInvalidCommand)
		}
		if pc.SchoolStatus == modern.SchoolStatusEnrolled {
			return ActionPlan{}, fmt.Errorf("%w: already attending formal school", ErrInvalidCommand)
		}
		beforeRef := kernel.NewTextRef("modern.school."+defaultSchoolKey(pc.SchoolStatus), nil)
		afterRef := kernel.NewTextRef("modern.school.night_school", nil)
		return ActionPlan{
			CommandType: CmdEnrollEducation,
			GuaranteedDeltas: []PlanDelta{{
				Label:     kernel.NewTextRef("modern.delta.school", nil),
				Before:    h.eng.RenderTextRef("en", beforeRef),
				After:     h.eng.RenderTextRef("en", afterRef),
				Delta:     "+0.16-0.24 Edu/mo",
				BeforeRef: &beforeRef,
				AfterRef:  &afterRef,
			}},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: enrollEducationPlan{
				ActorID:       actor.ID,
				Kind:          p.Kind,
				Deterministic: true,
				FinalOdds:     1.0,
			},
		}, nil

	case "secondary_track":
		if pc.AgeYears < 12 || pc.AgeYears >= 18 {
			return ActionPlan{}, fmt.Errorf("%w: secondary track selection is for ages 12-17 (current age %d)", ErrInvalidCommand, pc.AgeYears)
		}
		if !modern.IsValidSecondaryTrack(p.Track) {
			return ActionPlan{}, fmt.Errorf("%w: unknown secondary track %q", ErrInvalidCommand, p.Track)
		}
		if pc.SchoolStatus == modern.SchoolStatusNotEnrolled {
			return ActionPlan{}, fmt.Errorf("%w: enroll in school or night school before selecting a track", ErrInvalidCommand)
		}
		prevTrack := pc.SecondaryTrack
		if prevTrack == "" {
			prevTrack = "none"
		}
		afterRef := kernel.NewTextRef("modern.track."+p.Track, nil)
		return ActionPlan{
			CommandType: CmdEnrollEducation,
			GuaranteedDeltas: []PlanDelta{{
				Label:    kernel.NewTextRef("modern.delta.school", nil),
				Before:   prevTrack,
				After:    h.eng.RenderTextRef("en", afterRef),
				Delta:    "+2",
				AfterRef: &afterRef,
			}},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: enrollEducationPlan{
				ActorID:       actor.ID,
				Kind:          p.Kind,
				Track:         p.Track,
				Deterministic: true,
				FinalOdds:     1.0,
			},
		}, nil

	case "degree":
		if pc.AgeYears < 17 {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusAgeLocked,
				MinAge: 17,
				Detail: fmt.Sprintf("degree programs require age 17+ (current age %d)", pc.AgeYears),
			}
		}
		spec, ok := modern.DegreeSpecFor(p.DegreeTier)
		if !ok {
			return ActionPlan{}, fmt.Errorf("%w: unknown degree tier %q", ErrInvalidCommand, p.DegreeTier)
		}
		if pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0 {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusInProgress,
				Detail: fmt.Sprintf("already enrolled in %s (%d months remaining)", pc.EnrolledDegree, pc.DegreeMonthsLeft),
			}
		}

		// Resolve faculty (default cleanly when omitted for backward compatibility).
		majorID := p.MajorID
		if majorID == "" {
			switch spec.Tier {
			case modern.DegreeMBA:
				majorID = "economics_finance"
			case modern.DegreeProfessional:
				majorID = "medicine_clinical"
			case modern.DegreePhD:
				majorID = "natural_sciences"
			case modern.DegreeVocational:
				majorID = "applied_trades"
			default:
				majorID = "cs_ict"
			}
		}
		var fac modern.FacultyDef
		hasFac := false
		if h.eng.Bundle != nil && len(h.eng.Bundle.Faculties) > 0 {
			fac, hasFac = h.eng.Bundle.Faculties[majorID]
			if !hasFac {
				return ActionPlan{}, fmt.Errorf("%w: unknown faculty %q", ErrInvalidCommand, majorID)
			}
			// Check allowed tiers (allowing 24m Conversion Master's for non-medical fields if holding BA+).
			tierAllowed := false
			for _, at := range fac.AllowedTiers {
				if at == spec.Tier {
					tierAllowed = true
					break
				}
			}
			if !tierAllowed && spec.Tier == modern.DegreeMasters && modern.ConversionMastersEligible(pc.EarnedDegrees, pc.Degrees, majorID) {
				tierAllowed = true
			}
			if !tierAllowed {
				return ActionPlan{}, fmt.Errorf("%w: degree tier %q is not offered for faculty %q", ErrInvalidCommand, spec.Tier, majorID)
			}
		}

		// Check duplicate (Tier, MajorID) already earned (or legacy same tier if MajorID was omitted).
		alreadyEarned := false
		if len(pc.EarnedDegrees) > 0 {
			for _, ed := range pc.EarnedDegrees {
				if ed.Tier == spec.Tier && (ed.MajorID == majorID || p.MajorID == "") {
					alreadyEarned = true
					break
				}
			}
		} else if p.MajorID == "" && modern.HasDegree(pc.Degrees, spec.Tier) {
			alreadyEarned = true
		}
		if alreadyEarned {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusCompleted,
				Detail: fmt.Sprintf("already hold %s degree", spec.Tier),
			}
		}

		// Validate optional specialization and minor.
		specID := p.SpecializationID
		if specID != "" && hasFac {
			foundSpec := false
			for _, sp := range fac.Specializations {
				if sp.ID == specID {
					foundSpec = true
					break
				}
			}
			if !foundSpec {
				return ActionPlan{}, fmt.Errorf("%w: unknown specialization %q for faculty %q", ErrInvalidCommand, specID, majorID)
			}
		}
		minorID := p.MinorMajorID
		if minorID != "" {
			if spec.Tier != modern.DegreeBachelors {
				return ActionPlan{}, fmt.Errorf("%w: interdisciplinary minor is available only for bachelor's degrees", ErrInvalidCommand)
			}
			if minorID == majorID {
				return ActionPlan{}, fmt.Errorf("%w: minor faculty must differ from primary major", ErrInvalidCommand)
			}
			if h.eng.Bundle != nil && len(h.eng.Bundle.Faculties) > 0 {
				if _, okMinor := h.eng.Bundle.Faculties[minorID]; !okMinor {
					return ActionPlan{}, fmt.Errorf("%w: unknown minor faculty %q", ErrInvalidCommand, minorID)
				}
			}
		}

		// Country-authentic degree prerequisite checks (post-BA vs direct-entry professional, PhD entry).
		hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, h.eng.actorActiveCredTags(state, actor, cc.ISO3), cc.ISO3)
		switch spec.Tier {
		case modern.DegreeMasters, modern.DegreeMBA:
			if !modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", cc.ISO3, hasMeister) {
				return ActionPlan{}, fmt.Errorf("%w: prerequisite degree %q required", ErrInvalidCommand, modern.DegreeBachelors)
			}
		case modern.DegreeProfessional:
			if modern.ProfessionalRequiresBachelors(cc.ISO3, majorID) &&
				!modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", cc.ISO3, hasMeister) {
				return ActionPlan{}, fmt.Errorf("%w: prerequisite degree %q required", ErrInvalidCommand, modern.DegreeBachelors)
			}
		case modern.DegreePhD:
			if !modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeMasters, "", cc.ISO3, hasMeister) &&
				!modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeProfessional, "", cc.ISO3, hasMeister) {
				return ActionPlan{}, fmt.Errorf("%w: prerequisite degree %q required", ErrInvalidCommand, modern.DegreeMasters)
			}
		}

		// National duration & tuition multiplier with faculty & minor scaling.
		durMo := modern.CountryDegreeDurationMonths(cc.ISO3, spec.Tier, majorID)
		if hasFac && fac.DurationMult > 0 && spec.Tier != modern.DegreeProfessional {
			durMo = int(math.Round(float64(durMo) * fac.DurationMult))
			if durMo < 12 {
				durMo = 12
			}
		}
		facTuitionMult := 1.0
		if hasFac && fac.TuitionMult > 0 {
			facTuitionMult = fac.TuitionMult
		}
		countryTuitionMult := modern.CountryTuitionMultiplier(cc.ISO3, spec.Tier)
		minorMult := 1.0
		if minorID != "" {
			minorMult = 1.15
		}
		effMinEdu := spec.MinEducation
		if hasFac {
			effMinEdu = clampFloat(spec.MinEducation+fac.MinEduDelta, 15, 88)
		}
		effSpec := spec
		effSpec.MinEducation = effMinEdu

		edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
		discount := modern.ScholarshipDiscount(pc.Innate, pc.CongenitalTraits, edu, effMinEdu)
		usedVoucher := false
		if pc.ScholarshipVoucherPct > 0 && state.Clock.Tick <= pc.ScholarshipVoucherExpires {
			usedVoucher = true
			if pc.ScholarshipVoucherPct > discount {
				discount = pc.ScholarshipVoucherPct
			}
			if discount > 1.0 {
				discount = 1.0
			}
		}
		fx := state.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		redenom := state.RedenomFactor[cc.Currency]
		if redenom <= 0 {
			redenom = 1.0
		}
		scale := cc.CPIIndex / redenom
		if scale < 0.001 {
			scale = 1.0
		}
		tuitionLocal := kernel.Amount(math.Round(float64(spec.TuitionUSD) * facTuitionMult * countryTuitionMult * minorMult * fx * scale * (1.0 - discount)))
		if tuitionLocal < 0 {
			tuitionLocal = 0
		}
		useLoan := p.UseLoan && tuitionLocal > 0
		loanRate := cc.NeutralRate + 0.02
		if loanRate < 0.02 {
			loanRate = 0.04
		}
		if useLoan {
			cs := actor.BaseStats["core:stat:credit_score"]
			if cs < 620 {
				return ActionPlan{}, &ActionBlockedError{
					Status:       wire.ActionStatusPrereq,
					PrereqTextEN: "Credit 620+",
					PrereqTextRU: "Рейтинг 620+",
					Detail:       fmt.Sprintf("student loan requires credit score >= 620 (current %.0f)", cs),
				}
			}
		} else if tuitionLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, tuitionLocal) {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: tuitionLocal,
				RequiredCcy:   cc.Currency,
				Detail:        fmt.Sprintf("insufficient funds for tuition (%s)", h.eng.FormatDisplayMoney(tuitionLocal, cc.Currency)),
			}
		}

		baseRate, eduD, aptD, tertD, luckD := modern.DegreeAdmissionOdds(effSpec, edu, pc.Innate, pc.CongenitalTraits, cc.TertiaryEnrollRate, pc.Degrees)
		factors := []statsdb.OddsFactor{
			{LabelKey: "modern.odds.education", Delta: eduD},
			{LabelKey: "modern.odds.aptitude", Delta: aptD},
			{LabelKey: "modern.odds.tertiary_access", Delta: tertD},
		}
		if hasFac && pc.SecondaryTrack != "" {
			if trBonus := fac.SecondaryTracks[pc.SecondaryTrack]; trBonus != 0 {
				factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.secondary_track", Delta: trBonus})
			}
		}
		if hasFac && fac.SelectivityDelta != 0 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.selectivity", Delta: fac.SelectivityDelta})
		}
		if luckD != 0 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.luck", Delta: luckD})
		}
		if usedVoucher {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.scholarship", Delta: 0.15})
		}
		if overPen := modern.OverCapOddsPenalty(effMinEdu, modern.SoftCapFor(pc.Innate.Normalized().Intellect)); overPen < 0 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.over_cap", Delta: overPen})
		}
		if earnedBias := modern.EarnedTraitOddsBias(pc.EarnedTraits, "education"); earnedBias != 0 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.earned_traits", Delta: earnedBias})
		}
		if spec.Tier == modern.DegreeMBA {
			activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
			effHist := modern.EffectiveCareerHistory(pc.CareerHistory, activeCar, state.Clock.Tick)
			if totalMo := modern.TotalCareerMonths(effHist); totalMo > 0 {
				expBonus := 0.02 * math.Min(float64(totalMo)/12.0, 5.0)
				factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.experience", Delta: expBonus})
			}
		}
		odds := statsdb.ComputeOdds(baseRate, factors)

		dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
		for _, f := range odds.Factors {
			dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
				Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
				Delta:  f.Delta,
			})
		}

		tuitionLabel := "Full Scholarship (" + h.eng.FormatDisplayMoney(0, cc.Currency) + ")"
		if useLoan {
			pmt := modern.ComputeMonthlyLoanPayment(tuitionLocal, loanRate, 120)
			tuitionLabel = fmt.Sprintf("Student Loan %s (%s/mo after grad)", h.eng.FormatDisplayMoney(tuitionLocal, cc.Currency), h.eng.FormatDisplayMoney(pmt, cc.Currency))
		} else if tuitionLocal > 0 {
			tuitionLabel = "-" + h.eng.FormatDisplayMoney(tuitionLocal, cc.Currency)
			if discount > 0 {
				tuitionLabel += " (50% scholarship)"
			}
		}
		degFullKey, _ := modern.DegreeLocaleKeys(cc.ISO3, spec.Tier, majorID)
		degName := h.eng.RenderTextRef("en", kernel.NewTextRef(degFullKey, nil))
		if hasFac {
			degName += " · " + h.eng.RenderTextRef("en", kernel.NewTextRef(fac.ShortKey, nil))
		}
		stressBefore := actor.BaseStats["core:stat:stress"]
		return ActionPlan{
			CommandType: CmdEnrollEducation,
			GuaranteedDeltas: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.stress", nil),
				Before: fmt.Sprintf("%.0f", stressBefore),
				After:  fmt.Sprintf("%.0f", clampFloat(stressBefore+3, 0, 100)),
				Delta:  "+3",
			}},
			Odds: &wire.OddsBreakdownDTO{
				BaseRate:      odds.BaseRate,
				Factors:       dtoFactors,
				FinalOdds:     odds.FinalOdds,
				Deterministic: false,
			},
			OnSuccess: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.degree", nil),
				Before: "-",
				After:  fmt.Sprintf("%s (%s)", degName, FormatHumanDuration(durMo, "en")),
				Delta:  tuitionLabel,
			}},
			OnFailure: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.degree", nil),
				Before: "-",
				After:  "Not admitted",
				Delta:  "Tuition refunded (try again next cycle)",
			}},
			InternalData: enrollEducationPlan{
				ActorID:          actor.ID,
				Kind:             p.Kind,
				DegreeTier:       spec.Tier,
				MajorID:          majorID,
				SpecializationID: specID,
				MinorMajorID:     minorID,
				CountryISO3:      cc.ISO3,
				CityID:           pc.ResidenceCityID,
				DurationMo:       durMo,
				TuitionLocal:     tuitionLocal,
				UsedVoucher:      usedVoucher,
				UseLoan:          useLoan,
				LoanAnnualRate:   loanRate,
				Currency:         cc.Currency,
				HHPoolID:         cc.HouseholdPoolID,
				DepthUSD:         city.MonthlyDepthUSD,
				FinalOdds:        odds.FinalOdds,
				Deterministic:    false,
			},
		}, nil

	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown enroll_education kind %q", ErrInvalidCommand, p.Kind)
	}
}

func (h *enrollEducationHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(enrollEducationPlan)
	if !ok {
		return fmt.Errorf("%w: invalid enroll_education plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)

	switch p.Kind {
	case "night_school":
		pc.SchoolStatus = modern.SchoolStatusNightSchool
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.night_school_enrolled", nil), nil)
		return nil

	case "secondary_track":
		pc.SecondaryTrack = p.Track
		switch p.Track {
		case modern.TrackAthletics:
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+2, 0, 100)
		case modern.TrackTrades:
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
		default:
			actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+2, 0, 100)
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.secondary_track_set", map[string]kernel.ParamValue{
			"Track": kernel.RefParam(kernel.NewTextRef("modern.track."+p.Track, nil)),
		}), nil)
		return nil

	case "degree":
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)
		degFullKey, _ := modern.DegreeLocaleKeys(p.CountryISO3, p.DegreeTier, p.MajorID)
		if ws.RNG.Float64() >= p.FinalOdds {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.degree_rejected", map[string]kernel.ParamValue{
				"Degree": kernel.RefParam(kernel.NewTextRef(degFullKey, nil)),
			}), nil)
			return nil
		}
		if p.TuitionLocal > 0 && p.HHPoolID != 0 {
			if p.UseLoan {
				// Deferred Student Loan: strictly SFC conserved (HouseholdPool -> Actor -> edu:tuition).
				if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Currency, p.TuitionLocal, "edu:student_loan", true); err != nil {
					return err
				}
				if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.TuitionLocal, "edu:tuition", false); err != nil {
					return err
				}
				pc.PendingStudentLoans = append(pc.PendingStudentLoans, modern.DeferredStudentLoan{
					Principal:  p.TuitionLocal,
					Currency:   p.Currency,
					AnnualRate: p.LoanAnnualRate,
					PayeeID:    p.HHPoolID,
					TermMonths: 120,
					DegreeTier: p.DegreeTier,
				})
			} else {
				depth := p.DepthUSD
				if depth <= 0 {
					depth = 1_000_000_000
				}
				if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.TuitionLocal, depth, "edu:tuition"); err != nil {
					return err
				}
			}
		}
		pc.EnrolledDegree = p.DegreeTier
		pc.EnrolledMajor = p.MajorID
		pc.EnrolledSpecialization = p.SpecializationID
		pc.EnrolledMinorMajor = p.MinorMajorID
		pc.EnrolledCountryISO3 = p.CountryISO3
		pc.DegreeMonthsLeft = p.DurationMo
		if p.UsedVoucher {
			pc.ScholarshipVoucherPct = 0
			pc.ScholarshipVoucherExpires = 0
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		facKey := "modern.faculty." + p.MajorID
		specKey := ""
		if p.SpecializationID != "" {
			specKey = "modern.spec." + p.SpecializationID
		}
		if h.eng != nil && h.eng.Bundle != nil {
			if fac, ok := h.eng.Bundle.Faculties[p.MajorID]; ok {
				facKey = fac.NameKey
				for _, sp := range fac.Specializations {
					if sp.ID == p.SpecializationID {
						specKey = sp.NameKey
						break
					}
				}
			}
		}
		cityID := p.CityID
		if cityID == 0 {
			cityID = pc.ResidenceCityID
		}
		if specKey != "" {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.enrolled_university", map[string]kernel.ParamValue{
				"Degree":   kernel.RefParam(kernel.NewTextRef(degFullKey, nil)),
				"Faculty":  kernel.RefParam(kernel.NewTextRef(facKey, nil)),
				"Spec":     kernel.RefParam(kernel.NewTextRef(specKey, nil)),
				"City":     kernel.EntityParam(cityID),
				"Duration": kernel.StrParam(FormatHumanDuration(p.DurationMo, "en")),
			}), nil)
		} else {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.enrolled_university_basic", map[string]kernel.ParamValue{
				"Degree":   kernel.RefParam(kernel.NewTextRef(degFullKey, nil)),
				"Faculty":  kernel.RefParam(kernel.NewTextRef(facKey, nil)),
				"City":     kernel.EntityParam(cityID),
				"Duration": kernel.StrParam(FormatHumanDuration(p.DurationMo, "en")),
			}), nil)
		}
		return nil
	}
	return nil
}

func defaultSchoolKey(status string) string {
	if status == "" {
		return modern.SchoolStatusNotYet
	}
	return status
}

// --- 2. SetChildSchool (public | tutored | private schooling plan for a living minor child) ---

type SetChildSchoolPayload struct {
	ChildID kernel.EntityID `json:"child_id"`
	Plan    string          `json:"plan"` // "public", "tutored", "private"
}

type setChildSchoolPlan struct {
	ActorID     kernel.EntityID
	ChildID     kernel.EntityID
	Plan        string
	MonthlyCost kernel.Amount
	Currency    kernel.ResourceID
	HHPoolID    kernel.EntityID
	RemainingMo int
}

type setChildSchoolHandler struct{ eng *Engine }

func (h *setChildSchoolHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetChildSchoolPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	if !modern.IsValidChildSchoolPlan(p.Plan) {
		return ActionPlan{}, fmt.Errorf("%w: unknown child school plan %q", ErrInvalidCommand, p.Plan)
	}
	actor, _, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if len(state.Graph.FindBetween(actor.ID, p.ChildID, kernel.RelChild)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: entity %d is not a child of active character", ErrInvalidCommand, p.ChildID)
	}
	childEnt := state.Entities.Get(p.ChildID)
	if childEnt == nil || !childEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: child %d not alive", ErrInvalidCommand, p.ChildID)
	}
	cpc, ok, _ := kernel.GetComponent[modern.PersonComponent](childEnt, h.eng.Components, modern.CompPerson)
	if !ok || cpc.AgeYears >= 18 {
		return ActionPlan{}, fmt.Errorf("%w: child school plan applies to minor children (< 18)", ErrInvalidCommand)
	}

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	costMult := modern.ChildSchoolPlanCostMult(p.Plan)
	monthlyCost := kernel.Amount(0)
	if costMult > 0 {
		monthlyCost, _ = kernel.MulDiv(scaledWage, int64(math.Round(costMult*10_000)), 10_000)
		if monthlyCost < 100 {
			monthlyCost = 100
		}
	}
	remMo := (18 - cpc.AgeYears) * 12
	if remMo < 12 {
		remMo = 12
	}
	prevPlan := cpc.ChildSchoolPlan
	if prevPlan == "" {
		prevPlan = modern.ChildSchoolPublic
	}
	costStr := "Free"
	if monthlyCost > 0 {
		costStr = "-" + h.eng.FormatDisplayMoney(monthlyCost, cc.Currency) + "/mo"
	}
	beforeRef := kernel.NewTextRef("modern.child_school."+prevPlan, nil)
	afterRef := kernel.NewTextRef("modern.child_school."+p.Plan, nil)
	return ActionPlan{
		CommandType: CmdSetChildSchool,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.school", nil),
			Before:    h.eng.RenderTextRef("en", beforeRef),
			After:     h.eng.RenderTextRef("en", afterRef),
			Delta:     costStr,
			BeforeRef: &beforeRef,
			AfterRef:  &afterRef,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setChildSchoolPlan{
			ActorID:     actor.ID,
			ChildID:     p.ChildID,
			Plan:        p.Plan,
			MonthlyCost: monthlyCost,
			Currency:    cc.Currency,
			HHPoolID:    cc.HouseholdPoolID,
			RemainingMo: remMo,
		},
	}, nil
}

func (*setChildSchoolHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setChildSchoolPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_child_school plan", ErrInvalidCommand)
	}
	ws := ctx.State
	childEnt := ws.Entities.Get(p.ChildID)
	cpc, _, _ := kernel.GetComponent[modern.PersonComponent](childEnt, ctx.Components, modern.CompPerson)
	cpc.ChildSchoolPlan = p.Plan
	if err := kernel.SetComponent(childEnt, ctx.Components, modern.CompPerson, cpc); err != nil {
		return err
	}

	// Replace any existing child_school tuition contract for this child cleanly.
	contractKind := fmt.Sprintf("child_school:%d", p.ChildID)
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == p.ActorID && c.Kind == contractKind {
			c.Active = false
		}
	}
	ws.Contracts.RebuildIndexes()
	if p.MonthlyCost > 0 && p.HHPoolID != 0 {
		ws.Contracts.Add(kernel.Contract{
			Kind:      contractKind,
			Direction: kernel.DirectionOutflow,
			Priority:  kernel.PriorityDiscretionary,
			Payer:     p.ActorID,
			Payee:     p.HHPoolID,
			Resource:  p.Currency,
			Amount:    p.MonthlyCost,
			OnDefault: kernel.DefaultCancel,
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: ws.Clock.Tick + kernel.Tick(p.RemainingMo),
			Active:    true,
		})
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_school_plan", map[string]kernel.ParamValue{
		"Child": kernel.EntityParam(p.ChildID),
		"Plan":  kernel.RefParam(kernel.NewTextRef("modern.child_school."+p.Plan, nil)),
	}), nil)
	return nil
}

// --- 3. RunCampaign (Job Hunt or Venture Pitch -> 3 tiered Likely / Stretch / Dream Opportunities) ---

type RunCampaignPayload struct {
	Kind string `json:"kind"` // "job_hunt" or "venture_pitch"
}

type runCampaignPlan struct {
	ActorID    kernel.EntityID
	CityID     kernel.EntityID
	Kind       string
	Currency   kernel.ResourceID
	HHPoolID   kernel.EntityID
	CostLocal  kernel.Amount
	DepthUSD   kernel.Amount
	ScaledWage kernel.Amount
}

const CampaignCooldownTicks kernel.Tick = 6

type runCampaignHandler struct{ eng *Engine }

func (h *runCampaignHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RunCampaignPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	if p.Kind != "job_hunt" && p.Kind != "venture_pitch" {
		return ActionPlan{}, fmt.Errorf("%w: unknown campaign kind %q", ErrInvalidCommand, p.Kind)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, fmt.Errorf("%w: campaigns require age 18+", ErrInvalidCommand)
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, fmt.Errorf("%w: cannot run campaigns while incarcerated", ErrInvalidCommand)
	}
	if pc.Retired {
		return ActionPlan{}, fmt.Errorf("%w: retired character cannot launch career or venture campaigns", ErrInvalidCommand)
	}
	if state.Clock.Tick < pc.CampaignCooldownUntil {
		rem := int(pc.CampaignCooldownUntil - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: rem,
			Detail:         fmt.Sprintf("campaign cooldown active (%d months left)", rem),
		}
	}
	if p.Kind == "venture_pitch" && state.Clock.Tick < pc.BankruptUntilTick {
		return ActionPlan{}, fmt.Errorf("%w: venture campaigns unavailable during bankruptcy", ErrInvalidCommand)
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	costLocal := kernel.Amount(0)
	if p.Kind == "venture_pitch" {
		costLocal, _ = kernel.MulDiv(scaledWage, 10, 100)
		if costLocal < 100 {
			costLocal = 100
		}
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
			return ActionPlan{}, fmt.Errorf("%w: insufficient funds for venture pitch campaign", ErrInvalidCommand)
		}
	}

	stressBefore := actor.BaseStats["core:stat:stress"]
	return ActionPlan{
		CommandType: CmdRunCampaign,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.stress", nil),
				Before: fmt.Sprintf("%.0f", stressBefore),
				After:  fmt.Sprintf("%.0f", clampFloat(stressBefore+5, 0, 100)),
				Delta:  "+5",
			},
			{
				Label:  kernel.NewTextRef("modern.delta.campaign", nil),
				Before: fmt.Sprintf("%d leads", len(state.Opportunities)),
				After:  "3 tiered leads",
				Delta:  "Likely / Stretch / Dream",
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: runCampaignPlan{
			ActorID:    actor.ID,
			CityID:     pc.ResidenceCityID,
			Kind:       p.Kind,
			Currency:   cc.Currency,
			HHPoolID:   cc.HouseholdPoolID,
			CostLocal:  costLocal,
			DepthUSD:   city.MonthlyDepthUSD,
			ScaledWage: scaledWage,
		},
	}, nil
}

func (h *runCampaignHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(runCampaignPlan)
	if !ok {
		return fmt.Errorf("%w: invalid run_campaign plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)

	if p.CostLocal > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, depth, "campaign:outreach"); err != nil {
			return err
		}
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5, 0, 100)

	// Keep pinned opportunities while replacing unpinned slots with fresh Likely / Stretch / Dream leads.
	var pinned []kernel.Opportunity
	for _, o := range ws.Opportunities {
		if o.Pinned {
			pinned = append(pinned, o)
		}
	}

	pc.CampaignCooldownUntil = ws.Clock.Tick + CampaignCooldownTicks
	params := map[string]kernel.ParamValue{"City": kernel.EntityParam(p.CityID)}
	expiry := ws.Clock.Tick + 5
	var generated []kernel.Opportunity
	if p.Kind == "job_hunt" {
		edu := actor.BaseStats["core:stat:education"]
		activeCar, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
		currentRung := 0
		if hasCar && activeCar.EmployerID != 0 {
			currentRung = activeCar.Rung
		}
		// Refresh active Job Search Board with freshly discovered ISCED/major/license/experience-filtered vacancies & turn on JobSearchActive!
		pc.JobSearchActive = true
		pc.NotSeekingJob = false
		h.eng.refreshJobBoard(ws, actor, &pc, activeCar, "job_search")
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)

		likelyRole := modern.PickRoleForProgression(edu, pc.Degrees, currentRung, modern.OppTierLikely, int(ws.Clock.Tick))
		stretchRole := modern.PickRoleForProgression(edu, pc.Degrees, currentRung, modern.OppTierStretch, int(ws.Clock.Tick)+1)
		if len(pc.JobBoardDefIDs) >= 2 {
			likelyRole = pc.JobBoardDefIDs[0]
			stretchIdx := min(3, len(pc.JobBoardDefIDs)-1)
			stretchRole = pc.JobBoardDefIDs[stretchIdx]
		} else if len(pc.JobBoardDefIDs) == 1 {
			likelyRole = pc.JobBoardDefIDs[0]
			stretchRole = pc.JobBoardDefIDs[0]
		}
		likelyParams := map[string]kernel.ParamValue{
			"City": kernel.EntityParam(p.CityID),
			"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+likelyRole, nil)),
		}
		stretchParams := map[string]kernel.ParamValue{
			"City": kernel.EntityParam(p.CityID),
			"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+stretchRole, nil)),
		}

		enrolledUni := pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0
		dreamKind := "job_offer"
		dreamCat := modern.OppCatCareer
		dreamTarget := p.CityID
		dreamRes := p.Currency
		dreamParams := params
		dreamCareerDef := ""
		foreignCityID, foreignCountryID, hasForeign := modern.PickForeignExpatCity(ws, ctx.Components, pc.ResidenceCountryID, ws.RNG)
		canExpat := hasForeign && hasCar && activeCar.EmployerID != 0 && activeCar.Rung >= 2 &&
			!enrolledUni && pc.AgeYears >= 23 && pc.AgeYears <= 60 &&
			(modern.HasTrait(pc.Traits, "gregarious") || modern.HasTrait(pc.CongenitalTraits, modern.CongCharming) || edu >= 65)
		canAcademic := edu >= 60 || len(pc.EarnedDegrees) > 0 || len(pc.Degrees) > 0 || pc.PublicationsCount > 0
		switch {
		case canExpat:
			dreamKind = "expat_posting"
			dreamCat = modern.OppCatLife
			dreamTarget = foreignCityID
			dreamParams = map[string]kernel.ParamValue{"City": kernel.EntityParam(foreignCityID)}
			if fcEnt := ws.Entities.Get(foreignCountryID); fcEnt != nil {
				if fCC, okFCC, _ := kernel.GetComponent[modern.CountryComponent](fcEnt, ctx.Components, modern.CompCountry); okFCC && fCC.Currency != "" {
					dreamRes = fCC.Currency
				}
			}
		case canAcademic:
			dreamKind = "research_fellowship"
			dreamCat = modern.OppCatCareer
		default:
			dreamCareerDef = stretchRole
			dreamParams = stretchParams
		}
		generated = []kernel.Opportunity{
			{
				ID:          fmt.Sprintf("camp_%d_likely", ws.Clock.Tick),
				Kind:        "job_offer",
				Category:    modern.OppCatCareer,
				Tier:        modern.OppTierLikely,
				CareerDefID: likelyRole,
				Title:       kernel.NewTextRef("modern.opp.job_offer.title", likelyParams),
				Detail:      kernel.NewTextRef("modern.opp.job_offer.detail", likelyParams),
				TargetID:    p.CityID,
				Resource:    p.Currency,
				Price:       0,
				CreatedAt:   ws.Clock.Tick,
				ExpiresAt:   expiry,
			},
			{
				ID:          fmt.Sprintf("camp_%d_stretch", ws.Clock.Tick),
				Kind:        "headhunter_pitch",
				Category:    modern.OppCatCareer,
				Tier:        modern.OppTierStretch,
				CareerDefID: stretchRole,
				Title:       kernel.NewTextRef("modern.opp.headhunter_pitch.title", stretchParams),
				Detail:      kernel.NewTextRef("modern.opp.headhunter_pitch.detail", stretchParams),
				TargetID:    p.CityID,
				Resource:    p.Currency,
				Price:       0,
				CreatedAt:   ws.Clock.Tick,
				ExpiresAt:   expiry,
			},
			{
				ID:          fmt.Sprintf("camp_%d_dream", ws.Clock.Tick),
				Kind:        dreamKind,
				Category:    dreamCat,
				Tier:        modern.OppTierDream,
				CareerDefID: dreamCareerDef,
				Title:       kernel.NewTextRef("modern.opp."+dreamKind+".title", dreamParams),
				Detail:      kernel.NewTextRef("modern.opp."+dreamKind+".detail", dreamParams),
				TargetID:    dreamTarget,
				Resource:    dreamRes,
				Price:       0,
				CreatedAt:   ws.Clock.Tick,
				ExpiresAt:   expiry,
			},
		}
	} else {
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		edu := actor.BaseStats["core:stat:education"]
		rep := actor.BaseStats["core:stat:reputation"]
		cash := ws.Ledger.Balance(p.ActorID, p.Currency)
		microPrice, _ := kernel.MulDiv(p.ScaledWage, 20, 100)
		if microPrice > cash {
			microPrice = 0
		}
		coPrice, _ := kernel.MulDiv(p.ScaledWage, 75, 100)
		franPrice, _ := kernel.MulDiv(p.ScaledWage, 350, 100)

		stretchKind := "cofounder_pitch"
		stretchCat := modern.OppCatBusiness
		stretchPrice := coPrice
		if (edu < 40 && rep < 5) || cash < coPrice {
			stretchKind = "micro_venture"
			stretchPrice = microPrice
		}
		dreamKind := "franchise_buyout"
		dreamCat := modern.OppCatBusiness
		dreamPrice := franPrice
		if pc.AgeYears < 24 || cash < franPrice {
			dreamKind = "cofounder_pitch"
			dreamPrice = coPrice
			if (edu < 40 && rep < 5) || cash < coPrice {
				dreamKind = "cultural_exchange"
				dreamCat = modern.OppCatLife
				dreamPrice = 0
			}
		}
		generated = []kernel.Opportunity{
			{
				ID:        fmt.Sprintf("camp_%d_likely", ws.Clock.Tick),
				Kind:      "micro_venture",
				Category:  modern.OppCatBusiness,
				Tier:      modern.OppTierLikely,
				Title:     kernel.NewTextRef("modern.opp.micro_venture.title", params),
				Detail:    kernel.NewTextRef("modern.opp.micro_venture.detail", params),
				TargetID:  p.CityID,
				Resource:  p.Currency,
				Price:     microPrice,
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: expiry,
			},
			{
				ID:        fmt.Sprintf("camp_%d_stretch", ws.Clock.Tick),
				Kind:      stretchKind,
				Category:  stretchCat,
				Tier:      modern.OppTierStretch,
				Title:     kernel.NewTextRef("modern.opp."+stretchKind+".title", params),
				Detail:    kernel.NewTextRef("modern.opp."+stretchKind+".detail", params),
				TargetID:  p.CityID,
				Resource:  p.Currency,
				Price:     stretchPrice,
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: expiry,
			},
			{
				ID:        fmt.Sprintf("camp_%d_dream", ws.Clock.Tick),
				Kind:      dreamKind,
				Category:  dreamCat,
				Tier:      modern.OppTierDream,
				Title:     kernel.NewTextRef("modern.opp."+dreamKind+".title", params),
				Detail:    kernel.NewTextRef("modern.opp."+dreamKind+".detail", params),
				TargetID:  p.CityID,
				Resource:  p.Currency,
				Price:     dreamPrice,
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: expiry,
			},
		}
	}

	ws.Opportunities = append(pinned, generated...)
	if len(ws.Opportunities) > 4 {
		ws.Opportunities = ws.Opportunities[:4]
	}
	campLabel := "Job Hunt"
	if p.Kind == "venture_pitch" {
		campLabel = "Venture Pitch"
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.campaign_launched", map[string]kernel.ParamValue{
		"Campaign": kernel.StrParam(campLabel),
	}), nil)
	return nil
}

// --- 4. ToggleJobSearch (v0.8.0 Active Job-Search Toggle & Target Branch/Track Filter) ---

type ToggleJobSearchPayload struct {
	Active        bool   `json:"active"`
	NotSeekingJob *bool  `json:"not_seeking_job,omitempty"`
	TargetTrack   string `json:"target_track,omitempty"`
	TargetBranch  string `json:"target_branch,omitempty"` // "", "ic", "management"
	RemotePref    string `json:"remote_pref,omitempty"`
}

type toggleJobSearchPlan struct {
	ActorID       kernel.EntityID
	Active        bool
	NotSeekingJob bool
	TargetTrack   string
	TargetBranch  string
	RemotePref    string
}

type toggleJobSearchHandler struct{ eng *Engine }

func (h *toggleJobSearchHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ToggleJobSearchPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, fmt.Errorf("%w: job search requires age 18+", ErrInvalidCommand)
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, fmt.Errorf("%w: cannot search for jobs while incarcerated", ErrInvalidCommand)
	}
	if p.TargetBranch != "" && p.TargetBranch != modern.BranchIC && p.TargetBranch != modern.BranchManagement {
		return ActionPlan{}, fmt.Errorf("%w: invalid target_branch %q", ErrInvalidCommand, p.TargetBranch)
	}
	employed := false
	if car, has, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); has && car.EmployerID != 0 {
		employed = true
	}
	nextActive := p.Active
	nextNotSeeking := false
	if !nextActive && p.NotSeekingJob != nil {
		nextNotSeeking = *p.NotSeekingJob
	}
	bwDelta := "+8 BW/mo"
	if employed {
		bwDelta = "+12 BW/mo"
	}
	before := "Off"
	if pc.JobSearchActive {
		before = "Active"
	} else if pc.NotSeekingJob {
		before = "Not Looking"
	}
	after := "Off"
	delta := "0 BW"
	if nextActive {
		after = "Active"
		delta = bwDelta
	} else if nextNotSeeking {
		after = "Not Looking"
		delta = "0 BW (offers muted)"
	}
	return ActionPlan{
		CommandType: CmdToggleJobSearch,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.job_search", nil),
			Before: before,
			After:  after,
			Delta:  delta,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: toggleJobSearchPlan{
			ActorID:       actor.ID,
			Active:        nextActive,
			NotSeekingJob: nextNotSeeking,
			TargetTrack:   p.TargetTrack,
			TargetBranch:  p.TargetBranch,
			RemotePref:    p.RemotePref,
		},
	}, nil
}

func (h *toggleJobSearchHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(toggleJobSearchPlan)
	if !ok {
		return fmt.Errorf("%w: invalid toggle_job_search plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.JobSearchActive = p.Active
	pc.NotSeekingJob = p.NotSeekingJob
	pc.JobSearchTargetTrack = p.TargetTrack
	pc.JobSearchTargetBranch = p.TargetBranch
	pc.JobSearchRemotePref = p.RemotePref
	if !p.Active {
		pc.JobSearchMonthsActive = 0
		if len(pc.JobBoardDefIDs) > 0 || p.TargetTrack != "" || p.TargetBranch != "" {
			activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
			h.eng.refreshJobBoard(ws, actor, &pc, activeCar, "job_search_toggle")
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		if p.NotSeekingJob {
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.job_search_opt_out", nil), nil)
		} else {
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.job_search_off", nil), nil)
		}
		return nil
	}
	// Turning active job search ON immediately clears NotSeekingJob and refreshes the filtered vacancy board!
	activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
	h.eng.refreshJobBoard(ws, actor, &pc, activeCar, "job_search_toggle")
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.job_search_on", nil), nil)
	return nil
}
