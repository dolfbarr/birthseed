package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
)

// v0.14.0 Global Mobility, Visa, Naturalization & Language Course command names.
const (
	CmdApplyVisa           = "apply_visa"
	CmdTakeLanguageCourse  = "take_language_course"
	CmdApplyNaturalization = "apply_naturalization"
)

func (e *Engine) registerMigrationCommands() {
	e.RegisterCommand(CmdApplyVisa, &applyVisaHandler{eng: e})
	e.RegisterCommand(CmdTakeLanguageCourse, &takeLanguageCourseHandler{eng: e})
	e.RegisterCommand(CmdApplyNaturalization, &applyNaturalizationHandler{eng: e})
}

// ApplyVisaPayload parameterizes skilled work, working holiday, spouse, investor, PR, and asylum petitions.
type ApplyVisaPayload struct {
	TargetISO3      string `json:"target_iso3"`
	Kind            string `json:"kind"`
	AccompanyFamily bool   `json:"accompany_family,omitempty"`
}

// TakeLanguageCoursePayload starts/switches (or stops when LanguageID=="") a monthly language course.
type TakeLanguageCoursePayload struct {
	LanguageID string `json:"language_id"`
}

// ApplyNaturalizationPayload petitions for citizenship naturalization in TargetISO3.
type ApplyNaturalizationPayload struct {
	TargetISO3 string `json:"target_iso3"`
}

type targetCountrySnapshot struct {
	ISO3               string
	NameEN             string
	NameRU             string
	CountryID          kernel.EntityID
	CapitalCityID      kernel.EntityID
	CapitalDefID       string
	Currency           kernel.ResourceID
	FXRate             float64
	CPIIndex           float64
	GDPPerCapitaUSD    float64
	MedianFormalWage   kernel.Amount
	COLMult            float64
	NeutralRate        float64
	TertiaryEnrollRate float64
	Stability          float64
	SanctionRisk       float64
	TreasuryID         kernel.EntityID
	HouseholdPoolID    kernel.EntityID
	Promoted           bool
}

func (e *Engine) resolveTargetCountrySnapshot(state *kernel.WorldState, iso3 string) (targetCountrySnapshot, bool) {
	iso := strings.ToUpper(strings.TrimSpace(iso3))
	if state == nil || iso == "" {
		return targetCountrySnapshot{}, false
	}
	for _, cid := range state.Entities.ByKind(kernel.KindCountry) {
		cEnt := state.Entities.Get(cid)
		if cEnt == nil {
			continue
		}
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
		if !ok || !strings.EqualFold(cc.ISO3, iso) {
			continue
		}
		fx := state.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		cpi := cc.CPIIndex
		if cpi <= 0 {
			cpi = 1.0
		}
		var capID kernel.EntityID
		var capDef string
		capWage := kernel.Amount(450_000)
		capCOL := 1.0
		for _, cityID := range state.Entities.ByKind(kernel.KindCity) {
			ciEnt := state.Entities.Get(cityID)
			if ciEnt == nil || !ciEnt.Alive {
				continue
			}
			if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](ciEnt, e.Components, modern.CompCity); hasC && ci.CountryID == cid {
				capID = cityID
				capDef = ciEnt.DefID
				if ci.MedianFormalWage > 0 {
					capWage = ci.MedianFormalWage
				}
				if ci.CostOfLivingMult > 0 {
					capCOL = ci.CostOfLivingMult
				}
				break
			}
		}
		return targetCountrySnapshot{
			ISO3:               iso,
			NameEN:             e.RenderTextRef("en", cEnt.NameRef),
			NameRU:             e.RenderTextRef("ru", cEnt.NameRef),
			CountryID:          cid,
			CapitalCityID:      capID,
			CapitalDefID:       capDef,
			Currency:           cc.Currency,
			FXRate:             fx,
			CPIIndex:           cpi,
			GDPPerCapitaUSD:    cc.GDPPerCapitaUSD,
			MedianFormalWage:   capWage,
			COLMult:            capCOL,
			NeutralRate:        cc.NeutralRate,
			TertiaryEnrollRate: cc.TertiaryEnrollRate,
			Stability:          cEnt.BaseStats["modern:stat:stability"],
			SanctionRisk:       cc.SanctionRisk,
			TreasuryID:         cc.TreasuryID,
			HouseholdPoolID:    cc.HouseholdPoolID,
			Promoted:           true,
		}, true
	}

	if poolEnt := e.findSimLODPool(); poolEnt != nil {
		if comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD); ok {
			for _, lc := range comp.Countries {
				if !strings.EqualFold(lc.ISO3, iso) {
					continue
				}
				ccy := kernel.ResourceID(strings.ToLower(strings.TrimSpace(lc.CurrencyCode)))
				if ccy == "" {
					ccy = kernel.ReserveCurrency
				}
				fx := lc.FXRate
				if fx <= 0 {
					fx = lc.BaseFX
				}
				if live := state.Ledger.FXRates[ccy]; live > 0 {
					fx = live
				}
				if fx <= 0 {
					fx = 1.0
				}
				var capDef string
				capWage := kernel.Amount(400_000)
				capCOL := 1.0
				for _, ci := range comp.Cities {
					if strings.EqualFold(ci.CountryISO3, iso) {
						capDef = ci.ID
						if ci.MedianFormalWage > 0 {
							capWage = ci.MedianFormalWage
						}
						if ci.CostOfLivingMult > 0 {
							capCOL = ci.CostOfLivingMult
						}
						if ci.IsCapital {
							break
						}
					}
				}
				nameEN, nameRU := lc.NameEN, lc.NameRU
				if nameEN == "" {
					nameEN = iso
				}
				if nameRU == "" {
					nameRU = nameEN
				}
				return targetCountrySnapshot{
					ISO3:               iso,
					NameEN:             nameEN,
					NameRU:             nameRU,
					CapitalDefID:       capDef,
					Currency:           ccy,
					FXRate:             fx,
					CPIIndex:           max(lc.CPIIndex, 1.0),
					GDPPerCapitaUSD:    lc.GDPPerCapitaUSD,
					MedianFormalWage:   capWage,
					COLMult:            capCOL,
					NeutralRate:        lc.PolicyRate,
					TertiaryEnrollRate: lc.TertiaryEnrollRate,
					Stability:          lc.Stability,
					Promoted:           false,
				}, true
			}
		}
	}
	return targetCountrySnapshot{}, false
}

func inferVisaQualAndSector(pc modern.PersonComponent, car modern.CareerComponent, edu float64, targetISO string) (qualTier int, hasLocalDeg bool, sectorID string, peakRung int) {
	peakRung = car.Rung
	for _, tr := range pc.CareerHistory {
		if tr.PeakRung > peakRung {
			peakRung = tr.PeakRung
		}
	}
	if peakRung >= 4 {
		qualTier = 3
	} else if peakRung == 3 {
		qualTier = 2
	} else if peakRung >= 2 || edu >= 65 {
		qualTier = 1
	}
	bestMajor := ""
	for _, d := range pc.EarnedDegrees {
		if strings.EqualFold(d.CountryISO3, targetISO) {
			hasLocalDeg = true
		}
		switch d.Tier {
		case modern.DegreePhD, modern.DegreeProfessional:
			if qualTier < 3 {
				qualTier = 3
			}
			bestMajor = d.MajorID
		case modern.DegreeMasters, modern.DegreeMBA:
			if qualTier < 2 {
				qualTier = 2
			}
			if bestMajor == "" {
				bestMajor = d.MajorID
			}
		case modern.DegreeBachelors, modern.DegreeVocational:
			if qualTier < 1 {
				qualTier = 1
			}
			if bestMajor == "" {
				bestMajor = d.MajorID
			}
		}
	}
	if len(pc.Degrees) > 0 && qualTier < 1 {
		qualTier = 1
	}
	if car.EmployerID != 0 && car.SectorID != "" {
		sectorID = car.SectorID
	} else {
		switch {
		case strings.Contains(bestMajor, "cs"), strings.Contains(bestMajor, "eng"), strings.Contains(bestMajor, "tech"):
			sectorID = "tech"
		case strings.Contains(bestMajor, "econ"), strings.Contains(bestMajor, "fin"), strings.Contains(bestMajor, "bus"):
			sectorID = "finance"
		case strings.Contains(bestMajor, "med"), strings.Contains(bestMajor, "health"), strings.Contains(bestMajor, "nurs"):
			sectorID = "healthcare"
		case strings.Contains(bestMajor, "law"), strings.Contains(bestMajor, "legal"):
			sectorID = "legal"
		case strings.Contains(bestMajor, "sci"), strings.Contains(bestMajor, "bio"), strings.Contains(bestMajor, "phys"), strings.Contains(bestMajor, "chem"):
			sectorID = "science"
		default:
			sectorID = "consumer"
		}
	}
	return qualTier, hasLocalDeg, sectorID, peakRung
}

type applyVisaPlan struct {
	ActorID          kernel.EntityID
	FromCountryID    kernel.EntityID
	FromCurrency     kernel.ResourceID
	TargetISO3       string
	Kind             string
	NeedsPromote     bool
	CapitalDefID     string
	Currency         kernel.ResourceID
	FeeLocal         kernel.Amount
	LockLocal        kernel.Amount
	FundsProofLocal  kernel.Amount
	DepthUSD         kernel.Amount
	FinalOdds        float64
	SectorID         string
	SponsorSpouseID  kernel.EntityID
	AccompanyFamily  bool
	WHVDurationMo    int
	WHVIsStudentSWT  bool
	AsylumOriginISO3 string
	AsylumTravelCost kernel.Amount
}

type applyVisaHandler struct{ eng *Engine }

func (h *applyVisaHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ApplyVisaPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	iso := strings.ToUpper(strings.TrimSpace(p.TargetISO3))
	tgt, ok := h.eng.resolveTargetCountrySnapshot(state, iso)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown country %q", ErrInvalidCommand, p.TargetISO3)
	}
	actor, pc, resCity, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "visa application requires age 18+"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot apply for visas while incarcerated"}
	}
	if iso == "PRK" || tgt.SanctionRisk >= 0.85 || (pc.VisaBanUntil != nil && pc.VisaBanUntil[iso] > state.Clock.Tick) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: fmt.Sprintf("visa_banned_or_sanctioned %s", iso)}
	}

	citISO := resolveCountryISO3(state, h.eng.Components, pc.CitizenshipCountryID)
	if modern.HasCitizenship(pc, citISO, iso) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, PrereqTextEN: "Citizen", PrereqTextRU: "Гражданин", Detail: "already a citizen of target country"}
	}
	mobProf := modern.CountryMobilityProfileForISO(iso, tgt.GDPPerCapitaUSD)
	langProf := modern.CountryLanguageProfileForISO(iso)
	redenom := state.RedenomFactor[tgt.Currency]
	if redenom <= 0 {
		redenom = 1.0
	}
	av := modern.FindActiveVisa(pc.ActiveVisas, iso, state.Clock.Tick)

	var feeLocal, lockLocal, travelLocal, fundsProofLocal kernel.Amount
	var oddsRes modern.LogOddsResult
	var sectorID, origISO string
	var sponsorSpouseID kernel.EntityID
	var whvDurMo int
	var whvSWT bool
	famMult := modern.FamilyFinancialMultiplier(p.AccompanyFamily)

	switch p.Kind {
	case modern.VisaSkilledWork:
		if hasBloc, _ := modern.SharesMobilityBloc(modern.EffectiveCitizenships(pc, citISO), iso); hasBloc || (av != nil && (av.Kind == modern.VisaPermanentRes || av.Kind == modern.VisaSkilledWork)) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, PrereqTextEN: "Authorized", PrereqTextRU: "Разрешено", Detail: "already holds work authorization in target country"}
		}
		car, _, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
		edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
		rep := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
		qTier, hasLocDeg, secID, peakRung := inferVisaQualAndSector(pc, car, edu, iso)
		if qTier < 1 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Degree or Rung 2+",
				PrereqTextRU: "Диплом или опыт ур. 2+",
				Detail:       "skilled_work_requires_qualification",
			}
		}
		sectorID = secID
		feeLocal = modern.USDToLocalRounded(mobProf.SkilledVisaFeeUSD, tgt.FXRate/redenom)
		if famMult > 1.0 {
			fundsProofLocal = kernel.Amount(math.Round(float64(modern.USDToLocalRounded(300_000, tgt.FXRate/redenom)) * famMult))
		}
		_, hostLangScore := modern.HostLanguageFluency(pc.LanguageFluencies, iso)
		passBoost := slices.Contains(pc.EarnedTraits, "cosmopolitan")
		oddsRes = modern.ComputeSkilledWorkVisaOdds(modern.SkilledVisaOddsInput{
			TargetISO3:       iso,
			PassportTier:     modern.CountryMobilityProfileForISO(citISO, resCC.GDPPerCapitaUSD).PassportTier,
			QualTier:         qTier,
			HostLangFluency:  hostLangScore,
			EnglishFluency:   pc.LanguageFluencies[modern.LangEnglish],
			HasLocalDegree:   hasLocDeg,
			Rep:              rep,
			PeakRung:         peakRung,
			LegalStatus:      pc.LegalStatus,
			ComplianceRisk:   pc.ComplianceRisk,
			SanctionRisk:     resCC.SanctionRisk,
			VisaCrimStrict:   langProf.VisaCriminalStrictness,
			SectorID:         sectorID,
			PassportBoost:    passBoost,
			HasPostStudyWork: av != nil && av.Kind == modern.VisaPostStudyWork,
		})

	case modern.VisaWorkingHoliday:
		if hasBloc, _ := modern.SharesMobilityBloc(modern.EffectiveCitizenships(pc, citISO), iso); hasBloc {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, PrereqTextEN: "Authorized", PrereqTextRU: "Разрешено", Detail: "free movement already held"}
		}
		if av != nil && av.Kind == modern.VisaWorkingHoliday {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, PrereqTextEN: "Held", PrereqTextRU: "Оформлено", Detail: "working holiday visa already active"}
		}
		tpy := state.Clock.Calendar.TicksPerYear
		if tpy <= 0 {
			tpy = 12
		}
		monthInYear := int(int64(state.Clock.Tick)%tpy) + 1
		whvElig := modern.WHVEligibilityFor(citISO, iso, pc.AgeYears, pc.EnrolledDegree, monthInYear, pc.UsedWorkingHolidays)
		if !whvElig.Eligible {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Age 18-30/35 Treaty or Student SWT",
				PrereqTextRU: "18-30/35 (договор) или J-1 SWT",
				Detail:       whvElig.ReasonCode,
			}
		}
		whvDurMo = whvElig.DurationMonths
		whvSWT = whvElig.IsStudentSWT
		feeLocal = modern.USDToLocalRounded(35_000, tgt.FXRate/redenom)
		tgtScale := max(tgt.CPIIndex/redenom, 0.001)
		baseProof, _ := kernel.MulDiv(tgt.MedianFormalWage, int64(math.Round(1.5*tgtScale*famMult*1000)), 1000)
		if baseProof < modern.USDToLocalRounded(150_000, tgt.FXRate/redenom) {
			baseProof = modern.USDToLocalRounded(kernel.Amount(math.Round(150_000*famMult)), tgt.FXRate/redenom)
		}
		fundsProofLocal = baseProof
		oddsRes = modern.ComputeWHVVisaOdds(modern.CountryMobilityProfileForISO(citISO, resCC.GDPPerCapitaUSD).PassportTier, pc.LegalStatus, pc.ComplianceRisk, resCC.SanctionRisk)

	case modern.VisaSpouseFamily:
		if hasBloc, _ := modern.SharesMobilityBloc(modern.EffectiveCitizenships(pc, citISO), iso); hasBloc || (av != nil && av.Kind == modern.VisaSpouseFamily) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, PrereqTextEN: "Held", PrereqTextRU: "Оформлено", Detail: "spouse visa or free movement already held"}
		}
		partnerRel, partnerEnt, isEngaged, partnerIncome := findSponsorSpouseInISO(state, h.eng.Components, actor.ID, iso)
		if partnerRel == nil || partnerEnt == nil {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Citizen/PR Spouse",
				PrereqTextRU: "Супруг(а) гр./ПМЖ",
				Detail:       "spouse_visa_requires_partner",
			}
		}
		sponsorSpouseID = partnerEnt.ID
		relMonths := int(state.Clock.Tick - partnerRel.CreatedAt)
		if relMonths < 0 {
			relMonths = 0
		}
		if partnerRel.Strength < 65.0 || relMonths < 6 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Strength 65+, 6m+ history",
				PrereqTextRU: "Доверие 65+, стаж от 6 мес.",
				Detail:       "spouse_visa_requires_history",
			}
		}
		marriedMonths := 0
		if !isEngaged {
			stageTick := kernel.Tick(partnerRel.Meta[modern.MetaStageSince])
			if state.Clock.Tick >= stageTick {
				marriedMonths = int(state.Clock.Tick - stageTick)
			}
		}
		tgtScale := max(tgt.CPIIndex/redenom, 0.001)
		carAct, hasCarAct, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
		actIncUSD := 0.0
		if hasCarAct && carAct.EmployerID != 0 && carAct.MonthlySalary > 0 {
			actFX := state.Ledger.FXRates[carAct.Currency]
			if actFX <= 0 {
				actFX = 1.0
			}
			actIncUSD = float64(carAct.MonthlySalary) / actFX
		}
		combinedUSD := actIncUSD + partnerIncome
		tgtFloorLocal, _ := kernel.MulDiv(tgt.MedianFormalWage, int64(math.Round(0.85*tgtScale*famMult*1000)), 1000)
		tgtFloorUSD := float64(tgtFloorLocal) / max(tgt.FXRate, 0.0001)
		if combinedUSD < tgtFloorUSD {
			savingsReq, _ := kernel.MulDiv(tgt.MedianFormalWage, int64(math.Round(24*0.55*tgtScale*famMult*1000)), 1000)
			if savingsReq < modern.USDToLocalRounded(kernel.Amount(math.Round(1_200_000*famMult)), tgt.FXRate/redenom) {
				savingsReq = modern.USDToLocalRounded(kernel.Amount(math.Round(1_200_000*famMult)), tgt.FXRate/redenom)
			}
			fundsProofLocal = savingsReq
		}
		feeLocal = modern.USDToLocalRounded(90_000, tgt.FXRate/redenom)
		oddsRes = modern.ComputeSpouseVisaOdds(partnerRel.Strength, relMonths, marriedMonths, isEngaged, pc.LegalStatus, pc.ComplianceRisk, resCC.SanctionRisk)

	case modern.VisaInvestor:
		if mobProf.GoldenVisaMinUSD <= 0 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: fmt.Sprintf("golden_visa_unavailable %s", iso)}
		}
		if av != nil && (av.Kind == modern.VisaPermanentRes || av.Kind == modern.VisaInvestor) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, PrereqTextEN: "Held", PrereqTextRU: "Оформлено", Detail: "investor visa or PR already held"}
		}
		lockLocal = modern.USDToLocalRounded(mobProf.GoldenVisaMinUSD, tgt.FXRate/redenom)
		feeLocal = modern.USDToLocalRounded(mobProf.GoldenVisaFeeUSD, tgt.FXRate/redenom)
		oddsRes = modern.ComputeInvestorVisaOdds(pc.LegalStatus, pc.ComplianceRisk, langProf.VisaCriminalStrictness)

	case modern.VisaPermanentRes:
		if !tgt.Promoted {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: fmt.Sprintf("%dy Stay", mobProf.PRYears), PrereqTextRU: fmt.Sprintf("%d л. стажа", mobProf.PRYears), Detail: "permanent_residency_requires_stay"}
		}
		if av != nil && av.Kind == modern.VisaPermanentRes {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, PrereqTextEN: "PR", PrereqTextRU: "ПМЖ", Detail: "already permanent resident"}
		}
		stay := 0
		if pc.CountryStayMonths != nil {
			stay = pc.CountryStayMonths[iso]
		}
		reqMo := mobProf.PRYears * 12
		if stay < reqMo {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: fmt.Sprintf("%d/%dm Stay", stay, reqMo),
				PrereqTextRU: fmt.Sprintf("Стаж %d/%dм", stay, reqMo),
				Detail:       fmt.Sprintf("permanent_residency_requires_stay (%d/%dm)", stay, reqMo),
			}
		}
		feeLocal = modern.USDToLocalRounded(mobProf.PRFeeUSD, tgt.FXRate/redenom)
		_, hostScore := modern.HostLanguageFluency(pc.LanguageFluencies, iso)
		car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
		oddsRes = modern.ComputePermanentResidencyOdds(stay, reqMo, hostScore, hasCar && car.EmployerID != 0, pc.LegalStatus)

	case modern.VisaAsylum:
		if strings.EqualFold(iso, resCC.ISO3) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot request asylum inside current residence country"}
		}
		resEnt := state.Entities.Get(pc.ResidenceCountryID)
		resStab := 70.0
		if resEnt != nil {
			resStab = resEnt.BaseStats["modern:stat:stability"]
		}
		var resCityDef string
		if rcEnt := state.Entities.Get(pc.ResidenceCityID); rcEnt != nil {
			resCityDef = rcEnt.DefID
		}
		eligRes, sogRes, boostRes := modern.EligibleForAsylumPathway(resCC.ISO3, resCityDef, resStab, resCC.SanctionRisk, pc)
		origISO = resCC.ISO3
		finalSog, finalBoost, finalStab, finalSanc := sogRes, boostRes, resStab, resCC.SanctionRisk
		if !eligRes && citISO != "" && !strings.EqualFold(citISO, resCC.ISO3) {
			citStab := 70.0
			if cEnt := state.Entities.Get(pc.CitizenshipCountryID); cEnt != nil {
				citStab = cEnt.BaseStats["modern:stat:stability"]
			}
			eligCit, sogCit, boostCit := modern.EligibleForAsylumPathway(citISO, "", citStab, 0, pc)
			if eligCit {
				eligRes = true
				origISO = citISO
				finalSog, finalBoost, finalStab, finalSanc = sogCit, boostCit, citStab, 0
			}
		}
		if !eligRes {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "asylum_requires_crisis_or_persecution"}
		}
		if tgt.Stability < 45 || tgt.SanctionRisk >= 0.70 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "asylum_destination_unsafe"}
		}
		if finalSog {
			tier := modern.EffectiveUnionTierForCity(iso, tgt.CapitalDefID)
			if tier == modern.UnionCriminalizedPrison || tier == modern.UnionCriminalizedCapital {
				return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "asylum_destination_unsafe"}
			}
		}
		resScale := resCC.CPIIndex / max(state.RedenomFactor[resCC.Currency], 1.0)
		travelLocal, _ = kernel.MulDiv(resCity.MedianFormalWage, int64(math.Round(0.15*resScale*1000)), 1000)
		if travelLocal < 100 {
			travelLocal = 100
		}
		if !canAffordWithAutoFX(state, actor.ID, resCC.Currency, resCC.Currency, travelLocal) {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: travelLocal,
				RequiredCcy:   resCC.Currency,
				Detail:        "insufficient funds for asylum emergency travel",
			}
		}
		oddsRes = modern.ComputeAsylumRecognitionOdds(finalStab, finalSanc, finalSog, finalBoost)

	default:
		return ActionPlan{}, fmt.Errorf("%w: unsupported visa kind %q", ErrInvalidCommand, p.Kind)
	}

	totalNeeded := feeLocal + lockLocal + fundsProofLocal
	if totalNeeded > 0 && !canAffordWithAutoFX(state, actor.ID, tgt.Currency, resCC.Currency, totalNeeded, tgt.FXRate) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: totalNeeded,
			RequiredCcy:   tgt.Currency,
			Detail:        fmt.Sprintf("insufficient funds for visa %s fees", p.Kind),
		}
	}

	visaRef := kernel.NewTextRef("modern.visa."+p.Kind, nil)
	deltas := []PlanDelta{
		{
			Label:    kernel.NewTextRef("modern.delta.visa", nil),
			Before:   "-",
			After:    h.eng.RenderTextRef("en", visaRef) + " (" + iso + ")",
			AfterRef: &visaRef,
			Delta:    iso,
		},
	}
	if feeLocal > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.visa_fee", nil),
			Before: h.eng.FormatDisplayMoney(feeLocal, tgt.Currency),
			After:  "$0",
			Delta:  "-" + h.eng.FormatDisplayMoney(feeLocal, tgt.Currency),
		})
	}
	if lockLocal > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.capital_lock", nil),
			Before: "-",
			After:  h.eng.FormatDisplayMoney(lockLocal, tgt.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(lockLocal, tgt.Currency),
		})
	}
	if fundsProofLocal > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.subsistence_proof", nil),
			Before: "0",
			After:  h.eng.FormatDisplayMoney(fundsProofLocal, tgt.Currency),
			Delta:  "Proof >= " + h.eng.FormatDisplayMoney(fundsProofLocal, tgt.Currency),
		})
	}
	if travelLocal > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(resCC.Currency))}),
			Before: h.eng.FormatDisplayMoney(state.Ledger.Balance(actor.ID, resCC.Currency), resCC.Currency),
			After:  h.eng.FormatDisplayMoney(state.Ledger.Balance(actor.ID, resCC.Currency)-travelLocal, resCC.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(travelLocal, resCC.Currency),
		})
	}

	return ActionPlan{
		CommandType:      CmdApplyVisa,
		GuaranteedDeltas: deltas,
		Odds:             oddsFromResult(h.eng, "en", oddsRes),
		InternalData: applyVisaPlan{
			ActorID:          actor.ID,
			FromCountryID:    pc.ResidenceCountryID,
			FromCurrency:     resCC.Currency,
			TargetISO3:       iso,
			Kind:             p.Kind,
			NeedsPromote:     !tgt.Promoted,
			CapitalDefID:     tgt.CapitalDefID,
			Currency:         tgt.Currency,
			FeeLocal:         feeLocal,
			LockLocal:        lockLocal,
			FundsProofLocal:  fundsProofLocal,
			DepthUSD:         1_000_000_000,
			FinalOdds:        oddsRes.FinalOdds,
			SectorID:         sectorID,
			SponsorSpouseID:  sponsorSpouseID,
			AccompanyFamily:  p.AccompanyFamily,
			WHVDurationMo:    whvDurMo,
			WHVIsStudentSWT:  whvSWT,
			AsylumOriginISO3: origISO,
			AsylumTravelCost: travelLocal,
		},
	}, nil
}

func (h *applyVisaHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(applyVisaPlan)
	if !ok {
		return fmt.Errorf("%w: invalid apply_visa plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	if p.NeedsPromote {
		if _, err := h.eng.PromoteCountryToActive(p.TargetISO3); err != nil {
			return err
		}
	}
	tgt, ok := h.eng.resolveTargetCountrySnapshot(ws, p.TargetISO3)
	if !ok || tgt.CountryID == 0 {
		return fmt.Errorf("%w: promoted target country %s missing", ErrInvalidCommand, p.TargetISO3)
	}
	var targetCC modern.CountryComponent
	if cEnt := ws.Entities.Get(tgt.CountryID); cEnt != nil {
		targetCC, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	}

	if p.FeeLocal > 0 && tgt.TreasuryID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, tgt.TreasuryID, tgt.Currency, p.FromCurrency, p.FeeLocal, p.DepthUSD, "visa:fee"); err != nil {
			return err
		}
	}

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	visaRef := kernel.NewTextRef("modern.visa."+p.Kind, nil)

	if p.Kind == modern.VisaAsylum {
		if p.AsylumTravelCost > 0 && tgt.HouseholdPoolID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, tgt.HouseholdPoolID, p.FromCurrency, p.FromCurrency, p.AsylumTravelCost, p.DepthUSD, "asylum:travel"); err != nil {
				return err
			}
		}
		targetCityID := tgt.CapitalCityID
		if targetCityID == 0 {
			return fmt.Errorf("%w: target city missing for %s", ErrInvalidCommand, p.TargetISO3)
		}
		// Immediately relocate without exit tax; sever old onsite/domestic/timezone-incompatible work.
		pc.ResidenceCountryID = tgt.CountryID
		pc.ResidenceCityID = targetCityID
		pc.ResidencyMonths = 0
		modern.RecordRecentMove(&pc, ws.Clock.Tick)
		clearOtherPrimaryResidences(ws, ctx.Components, p.ActorID, 0, targetCityID)
		if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
			if car.RemoteTier == modern.RemoteOnsite || car.RemoteTier == modern.RemoteDomestic {
				pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, car, ws.Clock.Tick, 0)
				for _, edge := range ws.Graph.Outgoing(p.ActorID, kernel.RelEmployedBy) {
					ws.Graph.Remove(edge.ID)
				}
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompCareer, modern.CareerComponent{})
			}
		}
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:         p.TargetISO3,
			CountryID:           tgt.CountryID,
			Kind:                modern.VisaAsylum,
			GrantedAtTick:       ws.Clock.Tick,
			WorkRight:           modern.WorkRightNone,
			PendingAdjudication: true,
			AdjudicationTick:    ws.Clock.Tick + 4,
			AsylumOriginISO3:    p.AsylumOriginISO3,
		})
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.asylum_pending", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(tgt.CountryID),
			"Months":  kernel.IntParam(4),
		}), nil)
		return nil
	}

	rng := kernel.SplitRNG(ws.Seed, "apply_visa_"+p.Kind, p.ActorID, ws.Clock.Tick)
	if rng.Float64() >= p.FinalOdds {
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.visa_denied", map[string]kernel.ParamValue{
			"Visa":    kernel.RefParam(visaRef),
			"Country": kernel.EntityParam(tgt.CountryID),
		}), nil)
		return nil
	}

	switch p.Kind {
	case modern.VisaSkilledWork:
		var sponsorID kernel.EntityID
		for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
			fEnt := ws.Entities.Get(fid)
			if fEnt == nil || !fEnt.Alive {
				continue
			}
			fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
			if !hasF {
				continue
			}
			cEnt := ws.Entities.Get(fc.CityID)
			if cEnt == nil {
				continue
			}
			if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); hasC && ci.CountryID == tgt.CountryID {
				if fc.VisaSponsorshipTier >= 1 {
					if fc.SectorID == p.SectorID || sponsorID == 0 {
						sponsorID = fid
						if fc.SectorID == p.SectorID {
							break
						}
					}
				} else if sponsorID == 0 {
					sponsorID = fid
				}
			}
		}
		var depIDs []kernel.EntityID
		if p.AccompanyFamily {
			depIDs = collectAccompanyingFamilyIDs(ws, ctx.Components, p.ActorID)
		}
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   p.TargetISO3,
			CountryID:     tgt.CountryID,
			Kind:          modern.VisaSkilledWork,
			SponsorFirmID: sponsorID,
			DependentIDs:  depIDs,
			GrantedAtTick: ws.Clock.Tick,
			ExpiresAtTick: ws.Clock.Tick + 36,
			RenewableLeft: 2,
			WorkRight:     modern.WorkRightEmployerBound,
		})

	case modern.VisaWorkingHoliday:
		durMo := p.WHVDurationMo
		if durMo <= 0 {
			durMo = 12
		}
		if !p.WHVIsStudentSWT && !slices.Contains(pc.UsedWorkingHolidays, p.TargetISO3) {
			pc.UsedWorkingHolidays = append(pc.UsedWorkingHolidays, p.TargetISO3)
		}
		pc.WHVMonthsAbroad = 0
		pc.WHVCurrentEmployerID = 0
		pc.WHVCurrentEmployerMonths = 0
		var depIDs []kernel.EntityID
		if p.AccompanyFamily {
			depIDs = collectAccompanyingFamilyIDs(ws, ctx.Components, p.ActorID)
		}
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   p.TargetISO3,
			CountryID:     tgt.CountryID,
			Kind:          modern.VisaWorkingHoliday,
			DependentIDs:  depIDs,
			GrantedAtTick: ws.Clock.Tick,
			ExpiresAtTick: ws.Clock.Tick + kernel.Tick(durMo),
			WorkRight:     modern.WorkRightSeasonal,
		})

	case modern.VisaSpouseFamily:
		var depIDs []kernel.EntityID
		if p.AccompanyFamily {
			depIDs = collectAccompanyingFamilyIDs(ws, ctx.Components, p.ActorID)
		}
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:     p.TargetISO3,
			CountryID:       tgt.CountryID,
			Kind:            modern.VisaSpouseFamily,
			SponsorSpouseID: p.SponsorSpouseID,
			DependentIDs:    depIDs,
			GrantedAtTick:   ws.Clock.Tick,
			ExpiresAtTick:   ws.Clock.Tick + 24,
			WorkRight:       modern.WorkRightFull,
		})

	case modern.VisaInvestor:
		if p.LockLocal > 0 && tgt.TreasuryID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, tgt.TreasuryID, tgt.Currency, p.FromCurrency, p.LockLocal, p.DepthUSD, "visa:investor_lock"); err != nil {
				return err
			}
		}
		bondEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindItem,
			DefID:     "modern:bond:golden_visa",
			NameRef:   kernel.NewTextRef("modern.bond.name", map[string]kernel.ParamValue{"Country": kernel.EntityParam(tgt.CountryID)}),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		_ = kernel.SetComponent(bondEnt, ctx.Components, modern.CompBond, modern.BondHoldingComponent{
			CountryID: tgt.CountryID,
			Currency:  tgt.Currency,
			Principal: p.LockLocal,
			YieldRate: targetCC.PrevPolicyRate,
		})
		ws.Graph.Add(kernel.Relation{From: p.ActorID, To: bondEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
		vKind := modern.VisaInvestor
		expTick := ws.Clock.Tick + 60
		if modern.GoldenVisaGrantsInstantPR(p.TargetISO3) {
			vKind = modern.VisaPermanentRes
			expTick = 0
		}
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   p.TargetISO3,
			CountryID:     tgt.CountryID,
			Kind:          vKind,
			LockedAssetID: bondEnt.ID,
			GrantedAtTick: ws.Clock.Tick,
			ExpiresAtTick: expTick,
			WorkRight:     modern.WorkRightFull,
		})

	case modern.VisaPermanentRes:
		// Clear any old golden visa asset lock and temporary permits for targetISO3.
		modern.RemoveVisaRecord(&pc, p.TargetISO3, "")
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   p.TargetISO3,
			CountryID:     tgt.CountryID,
			Kind:          modern.VisaPermanentRes,
			GrantedAtTick: ws.Clock.Tick,
			ExpiresAtTick: 0,
			WorkRight:     modern.WorkRightFull,
		})
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.pr_granted", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(tgt.CountryID),
		}), nil)
		return nil
	}

	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.visa_granted", map[string]kernel.ParamValue{
		"Visa":    kernel.RefParam(visaRef),
		"Country": kernel.EntityParam(tgt.CountryID),
	}), nil)
	return nil
}

// --- TakeLanguageCourse ---

type takeLangCoursePlan struct {
	ActorID kernel.EntityID
	LangID  string
	Tuition kernel.Amount
	Ccy     kernel.ResourceID
}

type takeLanguageCourseHandler struct{ eng *Engine }

func (h *takeLanguageCourseHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p TakeLanguageCoursePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, resCity, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	langID := strings.TrimSpace(p.LanguageID)
	if langID == "" {
		if pc.ActiveLanguageCourse == "" {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "no active language course to stop"}
		}
		lRef := kernel.NewTextRef("modern.lang."+modern.BaseMacroLanguageID(pc.ActiveLanguageCourse), nil)
		return ActionPlan{
			CommandType: CmdTakeLanguageCourse,
			GuaranteedDeltas: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.language", nil),
				Before: h.eng.RenderTextRef("en", lRef),
				After:  "-",
				Delta:  "-6 BW",
			}},
			Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: takeLangCoursePlan{ActorID: actor.ID, LangID: ""},
		}, nil
	}
	validLang := slices.Contains(modern.AllGlobalMacroLanguages(), langID)
	if !validLang && strings.HasPrefix(langID, modern.LangLocalNational+":") && len(langID) == len(modern.LangLocalNational)+1+3 {
		iso := langID[len(modern.LangLocalNational)+1:]
		validLang = iso[0] >= 'A' && iso[0] <= 'Z' && iso[1] >= 'A' && iso[1] <= 'Z' && iso[2] >= 'A' && iso[2] <= 'Z'
	}
	if !validLang {
		return ActionPlan{}, fmt.Errorf("%w: unknown language %q", ErrInvalidCommand, langID)
	}
	if pc.AgeYears < 12 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 12, Detail: "language courses require age 12+"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot enroll in language course while incarcerated"}
	}
	if pc.LanguageFluencies[langID] >= 85.0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusCompleted,
			PrereqTextEN: "C1+ (85%)",
			PrereqTextRU: "C1+ (85%)",
			Detail:       "classroom language cap C1 (85%) reached; live abroad for C2 immersion",
		}
	}
	scale := resCC.CPIIndex / max(state.RedenomFactor[resCC.Currency], 1.0)
	tuition, _ := kernel.MulDiv(modern.ScaledNominalAmount(resCity.MedianFormalWage, resCC.CPIIndex, max(state.RedenomFactor[resCC.Currency], 1.0)), 800, 10_000)
	_ = scale
	if tuition < 100 {
		tuition = 100
	}
	if !canAffordWithAutoFX(state, actor.ID, resCC.Currency, resCC.Currency, tuition) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: tuition,
			RequiredCcy:   resCC.Currency,
			Detail:        "insufficient funds for monthly language course tuition",
		}
	}
	gain := modern.LanguageCourseMonthlyGain(langID, pc.LanguageFluencies, pc.Innate.Normalized().Intellect)
	lRef := kernel.NewTextRef("modern.lang."+modern.BaseMacroLanguageID(langID), nil)
	return ActionPlan{
		CommandType: CmdTakeLanguageCourse,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.language", nil),
			Before: fmt.Sprintf("%.0f%% (%s)", pc.LanguageFluencies[langID], modern.CEFRBand(pc.LanguageFluencies[langID])),
			After:  fmt.Sprintf("%s (+%.1f/mo, -%s/mo)", h.eng.RenderTextRef("en", lRef), gain, h.eng.FormatDisplayMoney(tuition, resCC.Currency)),
			Delta:  "+6 BW",
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: takeLangCoursePlan{ActorID: actor.ID, LangID: langID, Tuition: tuition, Ccy: resCC.Currency},
	}, nil
}

func (h *takeLanguageCourseHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(takeLangCoursePlan)
	if !ok {
		return fmt.Errorf("%w: invalid take_language_course plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if p.LangID == "" {
		prev := pc.ActiveLanguageCourse
		pc.ActiveLanguageCourse = ""
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		if prev != "" {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.lang_course_stopped", map[string]kernel.ParamValue{
				"Language": kernel.RefParam(kernel.NewTextRef("modern.lang."+modern.BaseMacroLanguageID(prev), nil)),
			}), nil)
		}
		return nil
	}
	pc.ActiveLanguageCourse = p.LangID
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.lang_course_started", map[string]kernel.ParamValue{
		"Language": kernel.RefParam(kernel.NewTextRef("modern.lang."+modern.BaseMacroLanguageID(p.LangID), nil)),
	}), nil)
	return nil
}

// --- ApplyNaturalization ---

type naturalizationPlan struct {
	ActorID            kernel.EntityID
	TargetISO3         string
	TargetCountryID    kernel.EntityID
	TargetCurrency     kernel.ResourceID
	TargetTreasuryID   kernel.EntityID
	PriorCitISO3       string
	PriorCitCountryID  kernel.EntityID
	PriorCitCurrency   kernel.ResourceID
	PriorCitTreasuryID kernel.EntityID
	FeeLocal           kernel.Amount
	ExitTaxLocal       kernel.Amount
	RenouncePrior      bool
	FromCurrency       kernel.ResourceID
	FinalOdds          float64
}

type applyNaturalizationHandler struct{ eng *Engine }

func hasCitizenSpouseInISO(state *kernel.WorldState, reg *kernel.ComponentRegistry, actorID kernel.EntityID, targetISO string) bool {
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, edge := range state.Graph.Outgoing(actorID, kind) {
			st := modern.RelationStage(edge)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp {
				continue
			}
			if other := state.Entities.Get(edge.OtherEnd(actorID)); other != nil && other.Alive {
				if spPC, hasP, _ := kernel.GetComponent[modern.PersonComponent](other, reg, modern.CompPerson); hasP {
					spCit := resolveCountryISO3(state, reg, spPC.CitizenshipCountryID)
					if modern.HasCitizenship(spPC, spCit, targetISO) {
						return true
					}
				}
			}
		}
	}
	return false
}

func (h *applyNaturalizationHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ApplyNaturalizationPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	iso := strings.ToUpper(strings.TrimSpace(p.TargetISO3))
	tgt, ok := h.eng.resolveTargetCountrySnapshot(state, iso)
	if !ok || !tgt.Promoted || tgt.CountryID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "naturalization_requires_active_residency"}
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "naturalization requires age 18+"}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot naturalize while incarcerated"}
	}
	citISO := resolveCountryISO3(state, h.eng.Components, pc.CitizenshipCountryID)
	if modern.HasCitizenship(pc, citISO, iso) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, PrereqTextEN: "Citizen", PrereqTextRU: "Гражданин", Detail: "already citizen of target country"}
	}

	mobProf := modern.CountryMobilityProfileForISO(iso, tgt.GDPPerCapitaUSD)
	reqMo := mobProf.NaturalizationYears * 12
	if hasCitizenSpouseInISO(state, h.eng.Components, actor.ID, iso) && reqMo > 36 {
		reqMo = max(int(math.Round(float64(reqMo)*0.60)), 36)
	}
	stay := 0
	if pc.CountryStayMonths != nil {
		stay = pc.CountryStayMonths[iso]
	}
	if stay < reqMo {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: fmt.Sprintf("%d/%dm Stay", stay, reqMo),
			PrereqTextRU: fmt.Sprintf("Стаж %d/%dм", stay, reqMo),
			Detail:       fmt.Sprintf("naturalization_requires_stay (%d/%dm)", stay, reqMo),
		}
	}
	_, langScore := modern.HostLanguageFluency(pc.LanguageFluencies, iso)
	if langScore < 50.0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Language B1 (50%)",
			PrereqTextRU: "Язык B1 (50%)",
			Detail:       "naturalization_requires_b1_language",
		}
	}

	redenom := max(state.RedenomFactor[tgt.Currency], 1.0)
	feeLocal := modern.USDToLocalRounded(mobProf.NaturalizationFeeUSD, tgt.FXRate/redenom)

	renouncePrior := !mobProf.DualCitizenshipAllowed && citISO != ""
	var exitTaxLocal kernel.Amount
	var priorCC modern.CountryComponent
	if renouncePrior && pc.CitizenshipCountryID != 0 {
		if pEnt := state.Entities.Get(pc.CitizenshipCountryID); pEnt != nil {
			priorCC, _, _ = kernel.GetComponent[modern.CountryComponent](pEnt, h.eng.Components, modern.CompCountry)
			if priorCC.ExitTaxThreshold > 0 {
				nwUSD := h.eng.NetWorthUSD(actor.ID)
				if nwUSD > priorCC.ExitTaxThreshold {
					if taxUSD, tErr := kernel.MulDiv(nwUSD-priorCC.ExitTaxThreshold, 1500, 10_000); tErr == nil && taxUSD > 0 {
						pFX := state.Ledger.FXRates[priorCC.Currency]
						if pFX <= 0 {
							pFX = 1.0
						}
						exitTaxLocal = kernel.Amount(math.Round(float64(taxUSD) * pFX))
					}
				}
			}
		}
	}

	if !canAffordWithAutoFX(state, actor.ID, tgt.Currency, resCC.Currency, feeLocal, tgt.FXRate) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: feeLocal,
			RequiredCcy:   tgt.Currency,
			Detail:        "insufficient funds for naturalization filing fee",
		}
	}

	oddsRes := modern.ComputeNaturalizationOdds(stay, reqMo, langScore, pc.LegalStatus)
	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.citizenship", nil),
			Before: strings.Join(modern.EffectiveCitizenships(pc, citISO), ", "),
			After:  iso,
			Delta:  "+" + iso + " (-" + h.eng.FormatDisplayMoney(feeLocal, tgt.Currency) + ")",
		},
	}
	if renouncePrior {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.renounce_citizenship", nil),
			Before: citISO,
			After:  iso + " only",
			Delta:  "-" + citISO,
		})
	}
	if exitTaxLocal > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.exit_tax", nil),
			Before: h.eng.FormatDisplayMoney(0, priorCC.Currency),
			After:  h.eng.FormatDisplayMoney(exitTaxLocal, priorCC.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(exitTaxLocal, priorCC.Currency),
		})
	}

	return ActionPlan{
		CommandType:      CmdApplyNaturalization,
		GuaranteedDeltas: deltas,
		Odds:             oddsFromResult(h.eng, "en", oddsRes),
		InternalData: naturalizationPlan{
			ActorID:            actor.ID,
			TargetISO3:         iso,
			TargetCountryID:    tgt.CountryID,
			TargetCurrency:     tgt.Currency,
			TargetTreasuryID:   tgt.TreasuryID,
			PriorCitISO3:       citISO,
			PriorCitCountryID:  pc.CitizenshipCountryID,
			PriorCitCurrency:   priorCC.Currency,
			PriorCitTreasuryID: priorCC.TreasuryID,
			FeeLocal:           feeLocal,
			ExitTaxLocal:       exitTaxLocal,
			RenouncePrior:      renouncePrior,
			FromCurrency:       resCC.Currency,
			FinalOdds:          oddsRes.FinalOdds,
		},
	}, nil
}

func (h *applyNaturalizationHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(naturalizationPlan)
	if !ok {
		return fmt.Errorf("%w: invalid naturalization plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	if p.FeeLocal > 0 && p.TargetTreasuryID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TargetTreasuryID, p.TargetCurrency, p.FromCurrency, p.FeeLocal, 1_000_000_000, "naturalization:fee"); err != nil {
			return err
		}
	}
	rng := kernel.SplitRNG(ws.Seed, "apply_naturalization", p.ActorID, ws.Clock.Tick)
	if rng.Float64() >= p.FinalOdds {
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.visa_denied", map[string]kernel.ParamValue{
			"Visa":    kernel.RefParam(kernel.NewTextRef("modern.visa.citizen", nil)),
			"Country": kernel.EntityParam(p.TargetCountryID),
		}), nil)
		return nil
	}

	if p.RenouncePrior && p.ExitTaxLocal > 0 && p.PriorCitTreasuryID != 0 {
		_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.PriorCitTreasuryID, p.PriorCitCurrency, p.FromCurrency, p.ExitTaxLocal, 1_000_000_000, "naturalization:exit_tax")
	}

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	cits := modern.EffectiveCitizenships(pc, p.PriorCitISO3)
	if p.RenouncePrior {
		cits = nil
		if p.PriorCitCountryID != 0 {
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.citizenship_renounced", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(p.PriorCitCountryID),
			}), nil)
		}
		pc.CitizenshipCountryID = p.TargetCountryID
	} else if pc.CitizenshipCountryID == 0 {
		pc.CitizenshipCountryID = p.TargetCountryID
	}
	if !slices.Contains(cits, p.TargetISO3) {
		cits = append(cits, p.TargetISO3)
	}
	pc.CitizenshipISO3s = cits
	modern.RemoveVisaRecord(&pc, p.TargetISO3, "")
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventReliefShock,
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextEventSeq(),
		SourceID: p.ActorID,
		Payload: modern.ReliefShockPayload{
			PersonID: p.ActorID,
			Key:      "naturalized:" + p.TargetISO3,
			Shock: modern.ReliefEventShock{
				ID:             "naturalized",
				ImmediateDelta: -8,
				AfterglowPeak:  -4,
				HalfLifeMonths: 4,
				MaxMonths:      6,
				Source:         kernel.NewTextRef("modern.chron.naturalized", map[string]kernel.ParamValue{"Country": kernel.EntityParam(p.TargetCountryID)}),
			},
		},
	})
	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.naturalized", map[string]kernel.ParamValue{
		"Country": kernel.EntityParam(p.TargetCountryID),
	}), nil)
	return nil
}

// revokeInvestorVisaOnBondSale puts a Golden Visa holding into a 3m grace window if its locked bond is liquidated early.
func (h *sellBondHandler) revokeInvestorVisaOnBondSale(ctx *kernel.TickContext, p sellBondPlan) {
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return
	}
	changed := false
	for i := range pc.ActiveVisas {
		v := &pc.ActiveVisas[i]
		if v.Kind == modern.VisaInvestor && v.LockedAssetID == p.BondID && v.GraceUntilTick == 0 {
			v.GraceUntilTick = ws.Clock.Tick + 3
			changed = true
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.visa_revoked_asset", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(v.CountryID),
				"Months":  kernel.IntParam(3),
			}), nil)
		}
	}
	if changed {
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	}
}

// --- Interrupt Resolvers for Immigration Expiry & Asylum Denial ---

func (e *Engine) resolveImmigrationStatusExpiry(ctx *kernel.TickContext, _ kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return
	}
	resISO := resolveCountryISO3(ws, ctx.Components, pc.ResidenceCountryID)
	var resCC modern.CountryComponent
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		resCC, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	}

	repatriate := func() {
		pc.IrregularOverstayISO3 = ""
		if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
			if car.RemoteTier == modern.RemoteOnsite || car.RemoteTier == modern.RemoteDomestic {
				pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, car, ws.Clock.Tick, 0)
				for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelEmployedBy) {
					ws.Graph.Remove(edge.ID)
				}
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompCareer, modern.CareerComponent{})
			}
		}
		targetCit := pc.CitizenshipCountryID
		if targetCit != 0 {
			for _, cityID := range ws.Entities.ByKind(kernel.KindCity) {
				if ciEnt := ws.Entities.Get(cityID); ciEnt != nil && ciEnt.Alive {
					if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](ciEnt, ctx.Components, modern.CompCity); hasC && ci.CountryID == targetCit {
						pc.ResidenceCountryID = targetCit
						pc.ResidenceCityID = cityID
						pc.ResidencyMonths = 0
						ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.relocated", map[string]kernel.ParamValue{
							"City":    kernel.EntityParam(cityID),
							"Country": kernel.EntityParam(targetCit),
						}), nil)
						break
					}
				}
			}
		}
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	}

	switch choiceID {
	case "extend_or_switch":
		fee := modern.USDToLocalRounded(250_000, ws.Ledger.FXRates[resCC.Currency])
		if resCC.TreasuryID != 0 && ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, resCC.TreasuryID, resCC.Currency, resCC.Currency, fee, 1_000_000_000, "migration:extend_visa") == nil {
			wr := modern.WorkRightRemoteOnly
			if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
				wr = modern.WorkRightFull
			}
			modern.UpsertVisaRecord(&pc, modern.VisaRecord{
				CountryISO3:   resISO,
				CountryID:     pc.ResidenceCountryID,
				Kind:          modern.VisaShortStay,
				GrantedAtTick: ws.Clock.Tick,
				ExpiresAtTick: ws.Clock.Tick + 12,
				WorkRight:     wr,
			})
			pc.IrregularOverstayISO3 = ""
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.visa_granted", map[string]kernel.ParamValue{
				"Visa":    kernel.RefParam(kernel.NewTextRef("modern.visa.short_stay", nil)),
				"Country": kernel.EntityParam(pc.ResidenceCountryID),
			}), nil)
			return
		}
		repatriate()

	case "overstay_irregular":
		pc.IrregularOverstayISO3 = resISO
		pc.ComplianceRisk = min(100, pc.ComplianceRisk+15)
		actor.BaseStats["core:stat:stress"] = min(100, actor.BaseStats["core:stat:stress"]+8)
		modern.RemoveVisaRecord(&pc, resISO, "")
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)

	default: // emergency_return
		repatriate()
	}
}

func (e *Engine) resolveImmigrationAsylumDenied(ctx *kernel.TickContext, _ kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return
	}
	resISO := resolveCountryISO3(ws, ctx.Components, pc.ResidenceCountryID)
	switch choiceID {
	case "appeal_asylum":
		for i := range pc.ActiveVisas {
			if strings.EqualFold(pc.ActiveVisas[i].CountryISO3, resISO) && pc.ActiveVisas[i].Kind == modern.VisaAsylum {
				pc.ActiveVisas[i].PendingAdjudication = true
				pc.ActiveVisas[i].AsylumAppealUsed = true
				pc.ActiveVisas[i].AdjudicationTick = ws.Clock.Tick + 3
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.asylum_appeal_filed", map[string]kernel.ParamValue{
					"Country": kernel.EntityParam(pc.ResidenceCountryID),
				}), nil)
				return
			}
		}
	default: // voluntary_return
		modern.RemoveVisaRecord(&pc, resISO, modern.VisaAsylum)
		if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
			if car.RemoteTier == modern.RemoteOnsite || car.RemoteTier == modern.RemoteDomestic {
				pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, car, ws.Clock.Tick, 0)
				for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelEmployedBy) {
					ws.Graph.Remove(edge.ID)
				}
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompCareer, modern.CareerComponent{})
			}
		}
		targetCit := pc.CitizenshipCountryID
		if targetCit != 0 {
			for _, cityID := range ws.Entities.ByKind(kernel.KindCity) {
				if ciEnt := ws.Entities.Get(cityID); ciEnt != nil && ciEnt.Alive {
					if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](ciEnt, ctx.Components, modern.CompCity); hasC && ci.CountryID == targetCit {
						pc.ResidenceCountryID = targetCit
						pc.ResidenceCityID = cityID
						pc.ResidencyMonths = 0
						ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.relocated", map[string]kernel.ParamValue{
							"City":    kernel.EntityParam(cityID),
							"Country": kernel.EntityParam(targetCit),
						}), nil)
						break
					}
				}
			}
		}
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	}
}

func (e *Engine) resolveWHVSponsorshipOffer(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return
	}
	resISO := resolveCountryISO3(ws, ctx.Components, pc.ResidenceCountryID)
	if choiceID == "accept_whv_sponsorship" {
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+3, -100, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+1, 0, 100)
		modern.RemoveVisaRecord(&pc, resISO, modern.VisaWorkingHoliday)
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   resISO,
			CountryID:     pc.ResidenceCountryID,
			Kind:          modern.VisaSkilledWork,
			SponsorFirmID: intr.TargetID,
			GrantedAtTick: ws.Clock.Tick,
			ExpiresAtTick: ws.Clock.Tick + 36,
			RenewableLeft: 2,
			WorkRight:     modern.WorkRightEmployerBound,
		})
		pc.WHVCurrentEmployerMonths = 0
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.whv_sponsorship_accepted", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(pc.ResidenceCountryID),
			"Firm":    kernel.EntityParam(intr.TargetID),
		}), nil)
	}
}

// HasAccompanyingEligibleFamily reports whether the active actor has a living spouse/civil partner or minor child (< 18).
func (e *Engine) HasAccompanyingEligibleFamily() bool {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return false
	}
	return len(collectAccompanyingFamilyIDs(e.State, e.Components, e.State.ActiveActorID)) > 0
}

func collectAccompanyingFamilyIDs(ws *kernel.WorldState, comps *kernel.ComponentRegistry, actorID kernel.EntityID) []kernel.EntityID {
	var ids []kernel.EntityID
	seen := make(map[kernel.EntityID]bool, 4)
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelChild} {
		for _, edge := range ws.Graph.Outgoing(actorID, kind) {
			if kind == kernel.RelSpouse || kind == kernel.RelCivilPartner {
				st := modern.RelationStage(edge)
				if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageSeparated {
					continue
				}
			}
			other := ws.Entities.Get(edge.OtherEnd(actorID))
			if other == nil || !other.Alive || seen[other.ID] {
				continue
			}
			if kind == kernel.RelChild {
				if cPC, ok, _ := kernel.GetComponent[modern.PersonComponent](other, comps, modern.CompPerson); !ok || cPC.AgeYears >= 18 {
					continue
				}
			}
			seen[other.ID] = true
			ids = append(ids, other.ID)
		}
	}
	slices.Sort(ids)
	return ids
}

func findSponsorSpouseInISO(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actorID kernel.EntityID,
	targetISO string,
) (rel *kernel.Relation, partner *kernel.Entity, isEngaged bool, incomeUSD float64) {
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
		for _, edge := range ws.Graph.Outgoing(actorID, kind) {
			st := modern.RelationStage(edge)
			if kind == kernel.RelPartner {
				if st != modern.StageEngaged {
					continue
				}
			} else if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageSeparated {
				continue
			}
			pEnt := ws.Entities.Get(edge.OtherEnd(actorID))
			if pEnt == nil || !pEnt.Alive {
				continue
			}
			pPC, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, comps, modern.CompPerson)
			if !okP {
				continue
			}
			citP := resolveCountryISO3(ws, comps, pPC.CitizenshipCountryID)
			pAV := modern.FindActiveVisa(pPC.ActiveVisas, targetISO, ws.Clock.Tick)
			if !modern.HasCitizenship(pPC, citP, targetISO) && (pAV == nil || pAV.Kind != modern.VisaPermanentRes) {
				continue
			}
			var incUSD float64
			if pCar, okC, _ := kernel.GetComponent[modern.CareerComponent](pEnt, comps, modern.CompCareer); okC && pCar.EmployerID != 0 && pCar.MonthlySalary > 0 {
				pFX := ws.Ledger.FXRates[pCar.Currency]
				if pFX <= 0 {
					pFX = 1.0
				}
				incUSD = float64(pCar.MonthlySalary) / pFX
			}
			return edge, pEnt, kind == kernel.RelPartner, incUSD
		}
	}
	return nil, nil, false, 0
}

func moveAccompanyingFamily(
	ctx *kernel.TickContext,
	actorID kernel.EntityID,
	pc *modern.PersonComponent,
	targetISO string,
	targetCountryID kernel.EntityID,
	targetCityID kernel.EntityID,
) int {
	ws := ctx.State
	depIDs := collectAccompanyingFamilyIDs(ws, ctx.Components, actorID)
	if len(depIDs) == 0 {
		return 0
	}
	movedSpouse := false
	for _, id := range depIDs {
		ent := ws.Entities.Get(id)
		if ent == nil || !ent.Alive {
			continue
		}
		if dPC, okP, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson); okP {
			oldCountry := dPC.ResidenceCountryID
			dPC.ResidenceCityID = targetCityID
			dPC.ResidenceCountryID = targetCountryID
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, dPC)
			if dPC.AgeYears >= 18 {
				dCar, okC, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
				if okC && dCar.EmployerID != 0 {
					if dCar.RemoteTier == modern.RemoteOnsite || (dCar.RemoteTier == modern.RemoteDomestic && oldCountry != targetCountryID) {
						dPC.CareerHistory = modern.RecordCareerHistoryTick(dPC.CareerHistory, dCar, ws.Clock.Tick, 0)
						for _, eEmp := range ws.Graph.Outgoing(ent.ID, kernel.RelEmployedBy) {
							ws.Graph.Remove(eEmp.ID)
						}
						_ = kernel.SetComponent(ent, ctx.Components, modern.CompCareer, modern.CareerComponent{})
						_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, dPC)
						movedSpouse = true
					}
				} else {
					movedSpouse = true
				}
			}
		}
	}
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, edge := range ws.Graph.Outgoing(actorID, kind) {
			modern.RemoveRelationTag(edge, "ldr")
			if edge.Meta != nil {
				edge.Meta[modern.MetaLDRMonths] = 0
			}
		}
	}
	if movedSpouse && targetCountryID != 0 {
		pc.SpouseJobSearchMonths = 1
	}
	for i := range pc.ActiveVisas {
		if strings.EqualFold(pc.ActiveVisas[i].CountryISO3, targetISO) {
			pc.ActiveVisas[i].DependentIDs = slices.Clone(depIDs)
		}
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.family_relocated_together", map[string]kernel.ParamValue{
		"City":  kernel.EntityParam(targetCityID),
		"Count": kernel.IntParam(int64(len(depIDs))),
	}), nil)
	return len(depIDs)
}
