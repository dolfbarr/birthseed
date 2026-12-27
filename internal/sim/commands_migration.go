package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
)

// v0.14.0 - v0.14.2 Global Mobility, Visa, Naturalization, Language & MNC command names.
const (
	CmdApplyVisa             = "apply_visa"
	CmdTakeLanguageCourse    = "take_language_course"
	CmdApplyNaturalization   = "apply_naturalization"
	CmdRequestICT            = "request_ict"
	CmdOpenForeignSubsidiary = "open_foreign_subsidiary"
)

func (e *Engine) registerMigrationCommands() {
	e.RegisterCommand(CmdApplyVisa, &applyVisaHandler{eng: e})
	e.RegisterCommand(CmdTakeLanguageCourse, &takeLanguageCourseHandler{eng: e})
	e.RegisterCommand(CmdApplyNaturalization, &applyNaturalizationHandler{eng: e})
	e.RegisterCommand(CmdRequestICT, &requestICTHandler{eng: e})
	e.RegisterCommand(CmdOpenForeignSubsidiary, &openForeignSubsidiaryHandler{eng: e})
}

// ApplyVisaPayload parameterizes skilled work, working holiday, spouse, digital nomad, investor, PR, and asylum petitions.
type ApplyVisaPayload struct {
	TargetISO3      string `json:"target_iso3"`
	Kind            string `json:"kind"`
	AccompanyFamily bool   `json:"accompany_family,omitempty"`
}

// RequestICTPayload petitions for an MNC Intra-Company Transfer (L-1 / EU ICT) to a sister hub city.
type RequestICTPayload struct {
	TargetCityID    kernel.EntityID `json:"target_city_id,omitempty"`
	GlobalCityID    string          `json:"global_city_id,omitempty"`
	AccompanyFamily bool            `json:"accompany_family,omitempty"`
}

// OpenForeignSubsidiaryPayload expands a scaled player-owned business into a foreign market, unlocking MNC status.
type OpenForeignSubsidiaryPayload struct {
	BusinessID   kernel.EntityID `json:"business_id"`
	TargetISO3   string          `json:"target_iso3,omitempty"`
	TargetCityID kernel.EntityID `json:"target_city_id,omitempty"`
}

// TakeLanguageCoursePayload starts/switches (or stops when LanguageID=="") a monthly language course.
type TakeLanguageCoursePayload struct {
	LanguageID string `json:"language_id"`
}

// ApplyNaturalizationPayload petitions for citizenship naturalization in TargetISO3.
type ApplyNaturalizationPayload struct {
	TargetISO3          string `json:"target_iso3"`
	AdoptLocalGivenName bool   `json:"adopt_local_given_name,omitempty"`
	AdoptedGivenEN      string `json:"adopted_given_en,omitempty"`
	AdoptedGivenRU      string `json:"adopted_given_ru,omitempty"`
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
	TZOffset           int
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
			TZOffset:           cc.TZOffset,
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
					TZOffset:           lc.TZOffset,
					Promoted:           false,
				}, true
			}
		}
	}
	return targetCountrySnapshot{}, false
}

// resolveAndPromoteCountryCity ensures iso3 resolves to an active KindCountry and active KindCity entity,
// promoting the target SimLOD city/country if needed.
func (e *Engine) resolveAndPromoteCountryCity(ws *kernel.WorldState, iso3 string) (kernel.EntityID, kernel.EntityID, bool) {
	iso := strings.ToUpper(strings.TrimSpace(iso3))
	if e == nil || ws == nil || iso == "" {
		return 0, 0, false
	}
	tgt, ok := e.resolveTargetCountrySnapshot(ws, iso)
	if !ok {
		return 0, 0, false
	}
	if tgt.Promoted && tgt.CountryID != 0 && tgt.CapitalCityID != 0 {
		return tgt.CountryID, tgt.CapitalCityID, true
	}
	if tgt.CapitalDefID != "" {
		if cID, cityID, err := e.PromoteCityToActive(tgt.CapitalDefID); err == nil && cID != 0 && cityID != 0 {
			return cID, cityID, true
		}
	}
	if _, err := e.PromoteCountryToActive(iso); err == nil {
		if promoted, okP := e.resolveTargetCountrySnapshot(ws, iso); okP && promoted.CountryID != 0 && promoted.CapitalCityID != 0 {
			return promoted.CountryID, promoted.CapitalCityID, true
		}
	}
	if poolEnt := e.findSimLODPool(); poolEnt != nil {
		if comp, okS, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD); okS {
			for _, ci := range comp.Cities {
				if strings.EqualFold(ci.CountryISO3, iso) {
					if cID, cityID, err := e.PromoteCityToActive(ci.ID); err == nil && cID != 0 && cityID != 0 {
						return cID, cityID, true
					}
				}
			}
		}
	}
	return 0, 0, false
}

func inferVisaQualAndSector(pc modern.PersonComponent, car modern.CareerComponent, edu float64, targetISO string) (qualTier int, hasLocalDeg bool, sectorID, trackID string, peakRung int) {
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
		trackID = car.TrackID
	} else {
		switch {
		case strings.Contains(bestMajor, "natural_sci"):
			sectorID = "tech"
			trackID = "science"
		case strings.Contains(bestMajor, "cs"), strings.Contains(bestMajor, "eng"), strings.Contains(bestMajor, "tech"):
			sectorID = "tech"
			trackID = "tech"
		case strings.Contains(bestMajor, "econ"), strings.Contains(bestMajor, "fin"), strings.Contains(bestMajor, "bus"):
			sectorID = "finance"
			trackID = "finance"
		case strings.Contains(bestMajor, "med"), strings.Contains(bestMajor, "health"), strings.Contains(bestMajor, "nurs"):
			sectorID = "healthcare"
			trackID = "medicine"
		case strings.Contains(bestMajor, "law"), strings.Contains(bestMajor, "legal"):
			sectorID = "legal"
			trackID = "law"
		case strings.Contains(bestMajor, "sci"), strings.Contains(bestMajor, "bio"), strings.Contains(bestMajor, "phys"), strings.Contains(bestMajor, "chem"):
			sectorID = "tech"
			trackID = "science"
		default:
			sectorID = "consumer"
			trackID = "consumer"
		}
	}
	return qualTier, hasLocalDeg, sectorID, trackID, peakRung
}

type applyVisaPlan struct {
	ActorID               kernel.EntityID
	FromCountryID         kernel.EntityID
	FromCurrency          kernel.ResourceID
	TargetISO3            string
	Kind                  string
	NeedsPromote          bool
	CapitalDefID          string
	Currency              kernel.ResourceID
	FeeLocal              kernel.Amount
	LockLocal             kernel.Amount
	FundsProofLocal       kernel.Amount
	DepthUSD              kernel.Amount
	FinalOdds             float64
	SectorID              string
	SponsorSpouseID       kernel.EntityID
	AccompanyFamily       bool
	WHVDurationMo         int
	WHVIsStudentSWT       bool
	DNVDurationMo         int
	DNVRenewLeft          int
	AsylumOriginISO3      string
	AsylumOriginCityDefID string
	AsylumTravelCost      kernel.Amount
	AsylumClimateTPS      bool
	QualifyingPropertyID  kernel.EntityID
}

type applyVisaHandler struct{ eng *Engine }

func (h *applyVisaHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ApplyVisaPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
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
	if modern.ActiveRuleset(h.eng.Bundle).IsSanctionedHardBan(iso) || tgt.SanctionRisk >= 0.85 || (pc.VisaBanUntil != nil && pc.VisaBanUntil[iso] > state.Clock.Tick) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqKey:    "modern.prereq.visa_not_banned",
			PrereqParams: map[string]kernel.ParamValue{"ISO3": kernel.StrParam(iso)},
			Detail:       fmt.Sprintf("visa_banned_or_sanctioned %s", iso),
		}
	}

	citISO := resolveCountryISO3(state, h.eng.Components, pc.CitizenshipCountryID)
	if p.Kind != modern.VisaAsylum && modern.BlocksPassportAndForeignTravel(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.passport_blocked_unregistered",
			Status: wire.ActionStatusPrereq,
			Detail: "modern.err.passport_blocked_unregistered",
		}
	}
	if p.Kind != modern.VisaAsylum {
		if bilatBlocked, _ := modern.EvaluateBilateralVisaBarrier(state, pc.CitizenshipCountryID, tgt.CountryID, citISO, iso); bilatBlocked {
			return ActionPlan{}, &ActionBlockedError{
				Code:   "modern.err.bilateral_non_recognition",
				Status: wire.ActionStatusBlocked,
				Detail: "modern.err.bilateral_non_recognition",
			}
		}
	}
	if modern.HasCitizenship(pc, citISO, iso) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, PrereqTextEN: "Citizen", PrereqTextRU: "Гражданин", Detail: "already a citizen of target country"}
	}
	mobProf := modern.CountryMobilityProfileForISO(iso, tgt.GDPPerCapitaUSD)
	langProf := modern.CountryLanguageProfileForISO(iso)
	if p.Kind == modern.VisaAsylum {
		for _, rec := range pc.CriminalRecord {
			if !rec.Expunged && (rec.Class == modern.OffenseClassFelViolent || rec.Class == modern.OffenseClassFelOrganized) {
				return ActionPlan{}, &ActionBlockedError{
					Status:       wire.ActionStatusBlocked,
					PrereqTextEN: "Article 1F Bar",
					PrereqTextRU: "Барьер ст. 1F",
					Detail:       "asylum_article_1f_bar",
				}
			}
		}
	} else if len(pc.CriminalRecord) > 0 {
		if crimBar, _ := modern.EvaluateCriminalVisaImpact(pc.CriminalRecord, langProf.VisaCriminalStrictness, state.Clock.Tick); crimBar {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "Criminal Bar",
				PrereqTextRU: "Судимость",
				Detail:       "visa_criminal_inadmissible",
			}
		}
	}
	redenom := state.RedenomFactor[tgt.Currency]
	if redenom <= 0 {
		redenom = 1.0
	}
	usCPI := modern.USCPIIndex(state, h.eng.Components)
	av := modern.FindActiveVisa(pc.ActiveVisas, iso, state.Clock.Tick)

	var feeLocal, lockLocal, travelLocal, fundsProofLocal kernel.Amount
	var oddsRes modern.LogOddsResult
	var sectorID, origISO, origCityDef string
	var asylumClimateTPS bool
	var sponsorSpouseID, qualifyingPropID kernel.EntityID
	var whvDurMo, dnvDurMo, dnvRenewLeft int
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
		qTier, hasLocDeg, secID, trkID, peakRung := inferVisaQualAndSector(pc, car, edu, iso)
		if qTier < 1 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Degree or Rung 2+",
				PrereqTextRU: "Диплом или опыт ур. 2+",
				Detail:       "skilled_work_requires_qualification",
			}
		}
		sectorID = secID
		feeLocal = modern.ScaleUSDReal2026ToLocal(mobProf.SkilledVisaFeeUSD, usCPI, tgt.FXRate)
		if famMult > 1.0 {
			fundsProofLocal = kernel.Amount(math.Round(float64(modern.ScaleUSDReal2026ToLocal(300_000, usCPI, tgt.FXRate)) * famMult))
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
			TrackID:          trkID,
			PassportBoost:    passBoost,
			HasPostStudyWork: av != nil && av.Kind == modern.VisaPostStudyWork,
			CriminalRecord:   pc.CriminalRecord,
			NowTick:          state.Clock.Tick,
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
		feeLocal = modern.ScaleUSDReal2026ToLocal(35_000, usCPI, tgt.FXRate)
		tgtScale := modern.NominalScale(tgt.CPIIndex, redenom)
		baseProof := kernel.Amount(math.Round(float64(tgt.MedianFormalWage) * 1.5 * tgtScale * famMult))
		minProof := modern.ScaleUSDReal2026ToLocal(kernel.Amount(math.Round(150_000*famMult)), usCPI, tgt.FXRate)
		if baseProof < minProof {
			baseProof = minProof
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
				PrereqTextRU: "Брак с гр./ПМЖ",
				Detail:       "spouse_visa_requires_partner",
			}
		}
		pPC, _, _ := kernel.GetComponent[modern.PersonComponent](partnerEnt, h.eng.Components, modern.CompPerson)
		if modern.IsSameSexCouple(pc, pPC) {
			if _, visaEligible := modern.EvaluateForeignUnionOnRelocation(iso, true, partnerRel.Kind == kernel.RelSpouse); !visaEligible {
				return ActionPlan{}, &ActionBlockedError{
					Status: wire.ActionStatusBlocked,
					Detail: "modern.err.samesex_union_not_recognized",
				}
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
		tgtScale := modern.NominalScale(tgt.CPIIndex, redenom)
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
		tgtFloorLocal := kernel.Amount(math.Round(float64(tgt.MedianFormalWage) * 0.85 * tgtScale * famMult))
		tgtFloorUSD := float64(tgtFloorLocal) / max(tgt.FXRate, 0.0001)
		if combinedUSD < tgtFloorUSD {
			savingsReq := kernel.Amount(math.Round(float64(tgt.MedianFormalWage) * 24 * 0.55 * tgtScale * famMult))
			minSavingsReq := modern.ScaleUSDReal2026ToLocal(kernel.Amount(math.Round(1_200_000*famMult)), usCPI, tgt.FXRate)
			if savingsReq < minSavingsReq {
				savingsReq = minSavingsReq
			}
			fundsProofLocal = savingsReq
		}
		feeLocal = modern.ScaleUSDReal2026ToLocal(90_000, usCPI, tgt.FXRate)
		oddsRes = modern.ComputeSpouseVisaOdds(partnerRel.Strength, relMonths, marriedMonths, isEngaged, pc.LegalStatus, pc.ComplianceRisk, resCC.SanctionRisk)

	case modern.VisaGuestWorker:
		gwProf := modern.GuestWorkerProfileForISO(iso)
		if !gwProf.Eligible {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqKey:    "modern.prereq.guest_worker_unavailable",
				PrereqParams: map[string]kernel.ParamValue{"ISO3": kernel.StrParam(iso)},
				Detail:       fmt.Sprintf("guest_worker_visa_unavailable %s", iso),
			}
		}
		feeLocal = modern.ScaleUSDReal2026ToLocal(gwProf.FeeUSD, usCPI, tgt.FXRate)
		oddsRes = modern.ComputeLogOdds(0.76, nil, 0.35, 0.92)

	case modern.VisaInvestor:
		if mobProf.GoldenVisaMinUSD <= 0 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqKey:    "modern.prereq.golden_visa_unavailable",
				PrereqParams: map[string]kernel.ParamValue{"ISO3": kernel.StrParam(iso)},
				Detail:       fmt.Sprintf("golden_visa_unavailable %s", iso),
			}
		}
		if av != nil && (av.Kind == modern.VisaPermanentRes || av.Kind == modern.VisaInvestor) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, PrereqTextEN: "Held", PrereqTextRU: "Оформлено", Detail: "investor visa or PR already held"}
		}
		lockLocal = modern.ScaleUSDReal2026ToLocal(mobProf.GoldenVisaMinUSD, usCPI, tgt.FXRate)
		feeLocal = modern.ScaleUSDReal2026ToLocal(mobProf.GoldenVisaFeeUSD, usCPI, tgt.FXRate)
		if mobProf.GoldenVisaAllowRealEstate && tgt.CountryID != 0 {
			if qPropID := h.eng.findQualifyingGoldenVisaProperty(state, actor.ID, iso, 0, lockLocal); qPropID != 0 {
				qualifyingPropID = qPropID
				lockLocal = 0
			}
		}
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
		// v2.19.0 I4: US Green-Card India/China EB-2/EB-3 per-country backlog (bypassable via EB-1 / PhD+citations / MNC exec / US spouse).
		if iso == "USA" {
			birthISO := citISO
			if pc.BirthCityID != 0 {
				if bcEnt := state.Entities.Get(pc.BirthCityID); bcEnt != nil {
					if bCity, okBC, _ := kernel.BorrowComponent[modern.CityComponent](bcEnt, h.eng.Components, modern.CompCity); okBC {
						if bCtyEnt := state.Entities.Get(bCity.CountryID); bCtyEnt != nil {
							if bCC, okBCC, _ := kernel.BorrowComponent[modern.CountryComponent](bCtyEnt, h.eng.Components, modern.CompCountry); okBCC && bCC.ISO3 != "" {
								birthISO = bCC.ISO3
							}
						}
					}
				}
			}
			hasPhDCit := slices.ContainsFunc(pc.EarnedDegrees, func(d modern.EarnedDegree) bool { return d.Tier == modern.DegreePhD }) && pc.HIndex >= 5
			carCheck, hasCarC, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
			isMNCExec := hasCarC && carCheck.Rung >= 4 && carCheck.CumulativeMNCMonths >= 12
			hasUSSpouse := false
			for _, spEdge := range state.Graph.Outgoing(actor.ID, kernel.RelSpouse) {
				if spEnt := state.Entities.Get(spEdge.OtherEnd(actor.ID)); spEnt != nil && spEnt.Alive {
					if spPC, okSP, _ := kernel.BorrowComponent[modern.PersonComponent](spEnt, h.eng.Components, modern.CompPerson); okSP && modern.HasCitizenship(*spPC, "", "USA") {
						hasUSSpouse = true
						break
					}
				}
			}
			waitYrs := modern.USEmploymentPRWaitYears(birthISO, pc.USImmigrationCategory, hasPhDCit, isMNCExec, hasUSSpouse)
			reqMo = waitYrs * 12
		}
		if stay < reqMo {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: fmt.Sprintf("%d/%dm Stay", stay, reqMo),
				PrereqTextRU: fmt.Sprintf("Стаж %d/%dм", stay, reqMo),
				Detail:       fmt.Sprintf("permanent_residency_requires_stay (%d/%dm)", stay, reqMo),
			}
		}
		feeLocal = modern.ScaleUSDReal2026ToLocal(mobProf.PRFeeUSD, usCPI, tgt.FXRate)
		_, hostScore := modern.HostLanguageFluency(pc.LanguageFluencies, iso)
		car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
		oddsRes = modern.ComputePermanentResidencyOdds(stay, reqMo, hostScore, hasCar && car.EmployerID != 0, pc.LegalStatus)

	case modern.VisaAsylum:
		if strings.EqualFold(iso, resCC.ISO3) {
			return ActionPlan{}, &ActionBlockedError{
				Status:    wire.ActionStatusBlocked,
				PrereqKey: "modern.prereq.asylum_outside_residence",
				Detail:    "cannot request asylum inside current residence country",
			}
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
		eligRes, sogRes, tpsRes, boostRes := modern.EligibleForAsylumPathwayAtTick(resCC.ISO3, resCityDef, resStab, resCC.SanctionRisk, pc, state.Clock.Tick)
		origISO = resCC.ISO3
		origCityDef = resCityDef
		finalSog, finalTPS, finalBoost, finalStab, finalSanc := sogRes, tpsRes, boostRes, resStab, resCC.SanctionRisk
		if !eligRes && citISO != "" && !strings.EqualFold(citISO, resCC.ISO3) {
			citStab := 70.0
			if cEnt := state.Entities.Get(pc.CitizenshipCountryID); cEnt != nil {
				citStab = cEnt.BaseStats["modern:stat:stability"]
			}
			eligCit, sogCit, tpsCit, boostCit := modern.EligibleForAsylumPathwayAtTick(citISO, "", citStab, 0, pc, state.Clock.Tick)
			if eligCit {
				eligRes = true
				origISO = citISO
				origCityDef = ""
				finalSog, finalTPS, finalBoost, finalStab, finalSanc = sogCit, tpsCit, boostCit, citStab, 0
			}
		}
		if !eligRes {
			return ActionPlan{}, &ActionBlockedError{
				Status:    wire.ActionStatusBlocked,
				PrereqKey: "modern.prereq.asylum_requires_crisis",
				Detail:    "asylum_requires_crisis_or_persecution",
			}
		}
		if tgt.Stability < 45 || tgt.SanctionRisk >= 0.70 {
			return ActionPlan{}, &ActionBlockedError{
				Status:    wire.ActionStatusBlocked,
				PrereqKey: "modern.prereq.asylum_safe_destination",
				Detail:    "asylum_destination_unsafe",
			}
		}
		if finalSog {
			tier := modern.EffectiveUnionTierForCity(iso, tgt.CapitalDefID)
			if tier != modern.UnionMarriageEqual && tier != modern.UnionCivilUnion {
				return ActionPlan{}, &ActionBlockedError{
					Status:    wire.ActionStatusBlocked,
					PrereqKey: "modern.prereq.asylum_safe_destination",
					Detail:    "asylum_destination_unsafe",
				}
			}
		}
		resScale := resCC.CPIIndex / max(state.RedenomFactor[resCC.Currency], 1.0)
		travelLocal, _ = kernel.MulDiv(resCity.MedianFormalWage, int64(math.Round(0.15*resScale*1000)), 1000)
		if travelLocal < 100 {
			travelLocal = 100
		}
		if !canAffordWithAutoFX(state, actor.ID, resCC.Currency, resCC.Currency, travelLocal) {
			travelLocal = 0
		}
		asylumClimateTPS = finalTPS
		oddsRes = modern.ComputeAsylumRecognitionOddsForDest(iso, finalStab, finalSanc, finalSog, finalTPS, finalBoost)

	case modern.VisaDigitalNomad:
		if hasBloc, _ := modern.SharesMobilityBloc(modern.EffectiveCitizenships(pc, citISO), iso); hasBloc || (av != nil && (av.Kind == modern.VisaDigitalNomad || av.Kind == modern.VisaPermanentRes)) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, PrereqTextEN: "Held", PrereqTextRU: "Оформлено", Detail: "digital nomad visa or residency already held"}
		}
		if pc.ICTCoolingOff != nil && pc.ICTCoolingOff[iso] > state.Clock.Tick {
			left := int(pc.ICTCoolingOff[iso] - state.Clock.Tick)
			return ActionPlan{}, &ActionBlockedError{
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: left,
				PrereqTextEN:   fmt.Sprintf("Cooling-off (%dm)", left),
				PrereqTextRU:   fmt.Sprintf("Пауза (%dм)", left),
				Detail:         "ict_cooling_off_active",
			}
		}
		scaledTgtWage := modern.ScaledNominalAmount(tgt.MedianFormalWage, tgt.CPIIndex, redenom)
		tgtWageUSD := kernel.Amount(math.Round(float64(scaledTgtWage) / max(tgt.FXRate, 0.0001)))
		dnvPol := modern.DigitalNomadPolicyForISO(iso, tgtWageUSD)
		if !dnvPol.Eligible {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqKey:    "modern.prereq.dnv_unavailable",
				PrereqParams: map[string]kernel.ParamValue{"ISO3": kernel.StrParam(iso)},
				Detail:       fmt.Sprintf("digital_nomad_visa_unavailable %s", iso),
			}
		}

		car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
		var hasRemoteJob, hasNomadBiz bool
		var monthlyIncomeUSD kernel.Amount
		if hasCar && car.EmployerID != 0 {
			sectorID = car.SectorID
			salUSD := modern.ConvertCurrencyFX(state, car.MonthlySalary, car.Currency, kernel.ReserveCurrency)
			switch car.RemoteTier {
			case modern.RemoteGlobal:
				hasRemoteJob = true
				monthlyIncomeUSD += salUSD
			case modern.RemoteRegional:
				var empTZ int
				if empCEnt := state.Entities.Get(car.EmployerCountryID); empCEnt != nil {
					if empCC, okE, _ := kernel.GetComponent[modern.CountryComponent](empCEnt, h.eng.Components, modern.CompCountry); okE {
						empTZ = empCC.TZOffset
					}
				}
				tzDiff := empTZ - tgt.TZOffset
				if tzDiff < 0 {
					tzDiff = -tzDiff
				}
				if tzDiff <= 6 {
					hasRemoteJob = true
					monthlyIncomeUSD += salUSD
				}
			}
		}
		for _, ownEdge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			bEnt := state.Entities.Get(ownEdge.To)
			if bEnt == nil || !bEnt.Alive || bEnt.Kind != kernel.KindBusiness {
				continue
			}
			if bFC, hasF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, h.eng.Components, modern.CompFirm); hasF {
				if bFC.SectorID == "tech" || bFC.SectorID == "finance" || bFC.HasGM || bFC.Archetype == modern.BizArchetypeSaaSDigital {
					hasNomadBiz = true
					if sectorID == "" {
						sectorID = bFC.SectorID
					}
					if len(bFC.TrailingEBITDA) > 0 {
						var sumEBITDA int64
						win := bFC.TrailingEBITDA
						if len(win) > 6 {
							win = win[len(win)-6:]
						}
						for _, eVal := range win {
							sumEBITDA += int64(eVal)
						}
						if avg := sumEBITDA / int64(len(win)); avg > 0 {
							monthlyIncomeUSD += modern.ConvertCurrencyFX(state, kernel.Amount(avg), bFC.Currency, kernel.ReserveCurrency)
						}
					} else if bFC.MonthlyRevenue > bFC.MonthlyPayroll {
						monthlyIncomeUSD += modern.ConvertCurrencyFX(state, bFC.MonthlyRevenue-bFC.MonthlyPayroll, bFC.Currency, kernel.ReserveCurrency)
					}
				}
			}
		}
		if !hasRemoteJob && !hasNomadBiz && !dnvPol.RequiresSavingsOnly && iso != "HRV" {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Remote Job or Online Biz",
				PrereqTextRU: "Удалёнка / IT-бизнес",
				Detail:       "dnv_requires_remote_income",
			}
		}

		liquidUSD := modern.ComputeLiquidUSD(state, actor.ID)
		reqIncUSD := kernel.Amount(math.Round(float64(dnvPol.MinMonthlyIncomeUSD) * famMult))
		reqSavUSD := kernel.Amount(math.Round(float64(dnvPol.MinSavingsUSD) * famMult))
		meetsFin := false
		incomeRatio := 1.0
		switch {
		case dnvPol.RequiresSavingsOnly:
			meetsFin = liquidUSD >= reqSavUSD
			if reqSavUSD > 0 {
				incomeRatio = float64(liquidUSD) / float64(reqSavUSD)
			}
		case iso == "HRV" && reqSavUSD > 0 && liquidUSD >= reqSavUSD:
			meetsFin = true
			incomeRatio = float64(liquidUSD) / float64(reqSavUSD)
		case reqIncUSD > 0 && monthlyIncomeUSD >= reqIncUSD && (reqSavUSD == 0 || liquidUSD >= reqSavUSD):
			meetsFin = true
			incomeRatio = float64(monthlyIncomeUSD) / float64(reqIncUSD)
		}
		if !meetsFin {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Remote Income/Savings",
				PrereqTextRU: "Доход / Сбережения DNV",
				Detail:       "dnv_income_or_savings_insufficient",
			}
		}
		dnvDurMo = dnvPol.DurationMonths
		dnvRenewLeft = dnvPol.RenewableLeft
		feeLocal = modern.ScaleUSDReal2026ToLocal(dnvPol.VisaFeeUSD, usCPI, tgt.FXRate)
		oddsRes = modern.ComputeDNVVisaOdds(modern.CountryMobilityProfileForISO(citISO, resCC.GDPPerCapitaUSD).PassportTier, pc.LegalStatus, pc.ComplianceRisk, resCC.SanctionRisk, incomeRatio)

	case modern.VisaAncestryRepatriation:
		prof, _, elig := modern.EligibleForAncestryRepatriation(pc, iso)
		if !elig {
			return ActionPlan{}, &ActionBlockedError{
				Code:   "modern.err.ancestry_repatriation_ineligible",
				Status: wire.ActionStatusPrereq,
				Detail: "modern.err.ancestry_repatriation_ineligible",
			}
		}
		if av != nil && (av.Kind == modern.VisaPermanentRes || av.Kind == modern.VisaAncestryRepatriation) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCompleted, Detail: "ancestry repatriation or PR already held"}
		}
		feeLocal = modern.ScaleUSDReal2026ToLocal(prof.FilingFeeUSD, usCPI, tgt.FXRate)
		oddsRes = modern.LogOddsResult{BaseRate: 0.92, FinalOdds: 0.95}

	default:
		return ActionPlan{}, fmt.Errorf("%w: unsupported visa kind %q", ErrInvalidCommand, p.Kind)
	}
	if p.Kind != modern.VisaAsylum && p.Kind != modern.VisaAncestryRepatriation {
		if _, scarDelta := modern.EvaluateBilateralVisaBarrier(state, pc.CitizenshipCountryID, tgt.CountryID, citISO, iso); scarDelta != 0 {
			oddsRes.FinalOdds = kernel.Clamp(oddsRes.FinalOdds+scarDelta*0.12, 0.05, 0.98)
		}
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
			After:  h.eng.FormatDisplayMoney(0, tgt.Currency),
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
			ActorID:               actor.ID,
			FromCountryID:         pc.ResidenceCountryID,
			FromCurrency:          resCC.Currency,
			TargetISO3:            iso,
			Kind:                  p.Kind,
			NeedsPromote:          !tgt.Promoted,
			CapitalDefID:          tgt.CapitalDefID,
			Currency:              tgt.Currency,
			FeeLocal:              feeLocal,
			LockLocal:             lockLocal,
			FundsProofLocal:       fundsProofLocal,
			DepthUSD:              1_000_000_000,
			FinalOdds:             oddsRes.FinalOdds,
			SectorID:              sectorID,
			SponsorSpouseID:       sponsorSpouseID,
			AccompanyFamily:       p.AccompanyFamily,
			WHVDurationMo:         whvDurMo,
			WHVIsStudentSWT:       whvSWT,
			DNVDurationMo:         dnvDurMo,
			DNVRenewLeft:          dnvRenewLeft,
			AsylumOriginISO3:      origISO,
			AsylumOriginCityDefID: origCityDef,
			AsylumTravelCost:      travelLocal,
			AsylumClimateTPS:      asylumClimateTPS,
			QualifyingPropertyID:  qualifyingPropID,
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
		pc.SettledMonthsInCity = 0
		modern.RecordRecentMove(&pc, ws.Clock.Tick)
		syncForeignUnionTagsOnCountryMove(ws, ctx.Components, p.ActorID, p.TargetISO3)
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
			CountryISO3:           p.TargetISO3,
			CountryID:             tgt.CountryID,
			Kind:                  modern.VisaAsylum,
			GrantedAtTick:         ws.Clock.Tick,
			WorkRight:             modern.WorkRightNone,
			PendingAdjudication:   true,
			AdjudicationTick:      ws.Clock.Tick + 4,
			AsylumOriginISO3:      p.AsylumOriginISO3,
			AsylumOriginCityDefID: p.AsylumOriginCityDefID,
			IsClimateTPS:          p.AsylumClimateTPS,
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
		edu := actor.BaseStats["core:stat:education"]
		_, flatRate, taxDurMo, _ := modern.AutoExpatTaxRegimeForArrival(p.TargetISO3, p.SectorID, edu, modern.VisaSkilledWork)
		var taxUntil kernel.Tick
		if taxDurMo > 0 {
			taxUntil = ws.Clock.Tick + kernel.Tick(taxDurMo)
		}
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:         p.TargetISO3,
			CountryID:           tgt.CountryID,
			Kind:                modern.VisaSkilledWork,
			SponsorFirmID:       sponsorID,
			DependentIDs:        depIDs,
			GrantedAtTick:       ws.Clock.Tick,
			ExpiresAtTick:       ws.Clock.Tick + 36,
			RenewableLeft:       2,
			WorkRight:           modern.WorkRightEmployerBound,
			ExpatTaxActiveUntil: taxUntil,
			ExpatFlatTaxRate:    flatRate,
		})

	case modern.VisaDigitalNomad:
		durMo := p.DNVDurationMo
		if durMo <= 0 {
			durMo = 12
		}
		var depIDs []kernel.EntityID
		if p.AccompanyFamily {
			depIDs = collectAccompanyingFamilyIDs(ws, ctx.Components, p.ActorID)
		}
		edu := actor.BaseStats["core:stat:education"]
		_, flatRate, taxDurMo, _ := modern.AutoExpatTaxRegimeForArrival(p.TargetISO3, p.SectorID, edu, modern.VisaDigitalNomad)
		var taxUntil kernel.Tick
		if taxDurMo > 0 {
			taxUntil = ws.Clock.Tick + kernel.Tick(taxDurMo)
		}
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:         p.TargetISO3,
			CountryID:           tgt.CountryID,
			Kind:                modern.VisaDigitalNomad,
			DependentIDs:        depIDs,
			GrantedAtTick:       ws.Clock.Tick,
			ExpiresAtTick:       ws.Clock.Tick + kernel.Tick(durMo),
			RenewableLeft:       p.DNVRenewLeft,
			WorkRight:           modern.WorkRightRemoteOnly,
			ExpatTaxActiveUntil: taxUntil,
			ExpatFlatTaxRate:    flatRate,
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

	case modern.VisaAncestryRepatriation:
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   p.TargetISO3,
			CountryID:     tgt.CountryID,
			Kind:          modern.VisaAncestryRepatriation,
			GrantedAtTick: ws.Clock.Tick,
			ExpiresAtTick: 0, // permanent ancestry repatriation right
			WorkRight:     modern.WorkRightFull,
		})

	case modern.VisaGuestWorker:
		gwProf := modern.GuestWorkerProfileForISO(p.TargetISO3)
		dur := gwProf.DurationMonths
		if dur <= 0 {
			dur = 12
		}
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   p.TargetISO3,
			CountryID:     tgt.CountryID,
			Kind:          modern.VisaGuestWorker,
			GrantedAtTick: ws.Clock.Tick,
			ExpiresAtTick: ws.Clock.Tick + kernel.Tick(dur),
			WorkRight:     modern.WorkRightEmployerBound,
		})
		ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.v2190_guest_worker_visa", map[string]kernel.ParamValue{
			"ISO3": kernel.StrParam(p.TargetISO3),
		}), nil)

	case modern.VisaInvestor:
		if p.QualifyingPropertyID != 0 {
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
				LockedAssetID: p.QualifyingPropertyID,
				GrantedAtTick: ws.Clock.Tick,
				ExpiresAtTick: expTick,
				WorkRight:     modern.WorkRightFull,
			})
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.golden_visa_property", map[string]kernel.ParamValue{
				"Country":  kernel.EntityParam(tgt.CountryID),
				"Property": kernel.EntityParam(p.QualifyingPropertyID),
			}), nil)
			break
		}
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
		bRate, bStab, bCPI := targetCC.PrevPolicyRate, 80.0, 0.02
		if tCtryEnt := ws.Entities.Get(tgt.CountryID); tCtryEnt != nil {
			if pr := tCtryEnt.BaseStats["modern:stat:policy_rate"]; pr > 0 {
				bRate = pr
			}
			if st := tCtryEnt.BaseStats["modern:stat:stability"]; st > 0 {
				bStab = st
			}
			bCPI = tCtryEnt.BaseStats["modern:stat:inflation"]
		}
		gvYield := modern.SovereignBondYield(bRate, bStab, bCPI, 60)
		_ = kernel.SetComponent(bondEnt, ctx.Components, modern.CompBond, modern.BondHoldingComponent{
			CountryID:    tgt.CountryID,
			Currency:     tgt.Currency,
			Principal:    p.LockLocal,
			YieldRate:    gvYield,
			TenorMonths:  60,
			CouponRate:   gvYield,
			IssuedTick:   ws.Clock.Tick,
			MaturityTick: ws.Clock.Tick + 60,
			PurchaseCost: p.LockLocal,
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
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, resCity, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	langID := strings.TrimSpace(p.LanguageID)
	activeCourses := pc.EffectiveLanguageCourses()
	if langID == "" {
		if len(activeCourses) == 0 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "no active language course to stop"}
		}
		lRef := kernel.NewTextRef("modern.lang."+modern.BaseMacroLanguageID(activeCourses[0]), nil)
		curBW := modern.LanguageCoursesBandwidth(len(activeCourses))
		return ActionPlan{
			CommandType: CmdTakeLanguageCourse,
			GuaranteedDeltas: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.language", nil),
				Before: h.eng.RenderTextRef("en", lRef),
				After:  "-",
				Delta:  fmt.Sprintf("-%d Load", curBW),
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
	alreadyTaking := slices.Contains(activeCourses, langID)
	if alreadyTaking {
		lRef := kernel.NewTextRef("modern.lang."+modern.BaseMacroLanguageID(langID), nil)
		bwDrop := modern.LanguageCoursesBandwidth(len(activeCourses)) - modern.LanguageCoursesBandwidth(len(activeCourses)-1)
		return ActionPlan{
			CommandType: CmdTakeLanguageCourse,
			GuaranteedDeltas: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.language", nil),
				Before: h.eng.RenderTextRef("en", lRef),
				After:  "-",
				Delta:  fmt.Sprintf("-%d Load", bwDrop),
			}},
			Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: takeLangCoursePlan{ActorID: actor.ID, LangID: langID},
		}, nil
	}
	if len(activeCourses) >= modern.MaxActiveLanguageCourses {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqKey:    "modern.prereq.max_lang_courses",
			PrereqParams: map[string]kernel.ParamValue{"Max": kernel.IntParam(modern.MaxActiveLanguageCourses)},
			PrereqTextEN: fmt.Sprintf("Max %d courses", modern.MaxActiveLanguageCourses),
			Detail:       fmt.Sprintf("maximum %d concurrent language courses reached", modern.MaxActiveLanguageCourses),
		}
	}
	if pc.LanguageFluencies[langID] >= 85.0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusCompleted,
			PrereqTextEN: "C1+ (85%)",
			PrereqTextRU: "C1+ (85%)",
			Detail:       "classroom language cap C1 (85%) reached; live abroad for C2 immersion",
		}
	}
	bwDelta := modern.LanguageCoursesBandwidth(len(activeCourses)+1) - modern.LanguageCoursesBandwidth(len(activeCourses))
	if modern.ExceedsPhysicalBWCeiling(pc.BandwidthUsed, pc.BandwidthCap, bwDelta) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqKey:    "modern.prereq.bw_ceiling",
			PrereqTextEN: "Mental Bandwidth Ceiling",
			Detail:       "exceeds physical bandwidth ceiling (cap + 75)",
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
	gain := modern.LanguageCourseMonthlyGain(langID, pc.LanguageFluencies, pc.Innate.Normalized().Intellect) *
		modern.LanguageCourseInterferenceDR(len(activeCourses)+1)
	lRef := kernel.NewTextRef("modern.lang."+modern.BaseMacroLanguageID(langID), nil)
	beforeBand := modern.CEFRBand(pc.LanguageFluencies[langID])
	if beforeBand == "" {
		beforeBand = "—"
	}
	return ActionPlan{
		CommandType: CmdTakeLanguageCourse,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.language", nil),
			Before: fmt.Sprintf("%.0f%% (%s)", pc.LanguageFluencies[langID], beforeBand),
			After:  fmt.Sprintf("%s (+%.1f/mo, -%s/mo)", h.eng.RenderTextRef("en", lRef), gain, h.eng.FormatDisplayMoney(tuition, resCC.Currency)),
			Delta:  fmt.Sprintf("+%d Load", bwDelta),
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
	curCourses := pc.EffectiveLanguageCourses()
	if p.LangID == "" {
		pc.SyncLanguageCourses(nil)
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		if len(curCourses) > 0 {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.lang_course_stopped", map[string]kernel.ParamValue{
				"Language": kernel.RefParam(kernel.NewTextRef("modern.lang."+modern.BaseMacroLanguageID(curCourses[0]), nil)),
			}), nil)
		}
		return nil
	}
	if slices.Contains(curCourses, p.LangID) {
		kept := make([]string, 0, len(curCourses))
		for _, c := range curCourses {
			if c != p.LangID {
				kept = append(kept, c)
			}
		}
		pc.SyncLanguageCourses(kept)
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.lang_course_stopped", map[string]kernel.ParamValue{
			"Language": kernel.RefParam(kernel.NewTextRef("modern.lang."+modern.BaseMacroLanguageID(p.LangID), nil)),
		}), nil)
		return nil
	}
	curCourses = append(curCourses, p.LangID)
	pc.SyncLanguageCourses(curCourses)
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
	ActorID             kernel.EntityID
	TargetISO3          string
	TargetCountryID     kernel.EntityID
	TargetCurrency      kernel.ResourceID
	TargetTreasuryID    kernel.EntityID
	PriorCitISO3        string
	PriorCitCountryID   kernel.EntityID
	PriorCitCurrency    kernel.ResourceID
	PriorCitTreasuryID  kernel.EntityID
	RenouncedISOs       []string
	FeeLocal            kernel.Amount
	ExitTaxLocal        kernel.Amount
	RenouncePrior       bool
	FromCurrency        kernel.ResourceID
	FinalOdds           float64
	AdoptLocalGivenName bool
	AdoptedGivenEN      string
	AdoptedGivenRU      string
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
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	iso := strings.ToUpper(strings.TrimSpace(p.TargetISO3))
	tgt, ok := h.eng.resolveTargetCountrySnapshot(state, iso)
	if !ok || !tgt.Promoted || tgt.CountryID == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:    wire.ActionStatusPrereq,
			PrereqKey: "modern.prereq.naturalization_residency",
			Detail:    "naturalization_requires_active_residency",
		}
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
	if tie, hasTie := modern.LookupBilateralHistory(citISO, iso); hasTie && tie.FastTrackNaturalizationYrs > 0 {
		fastMo := tie.FastTrackNaturalizationYrs * 12
		if fastMo < reqMo {
			reqMo = fastMo
		}
	}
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

	feeLocal := modern.ScaleUSDReal2026ToLocal(mobProf.NaturalizationFeeUSD, modern.USCPIIndex(state, h.eng.Components), tgt.FXRate)

	existingCits := modern.EffectiveCitizenships(pc, citISO)
	var renouncedISOs []string
	for _, origISO := range existingCits {
		if origISO == "" || origISO == iso {
			continue
		}
		origAllowsDual := modern.CountryMobilityProfileForISO(origISO, 0).DualCitizenshipAllowed
		if !mobProf.DualCitizenshipAllowed || !origAllowsDual {
			renouncedISOs = append(renouncedISOs, origISO)
		}
	}
	renouncePrior := len(renouncedISOs) > 0
	primaryRenounced := citISO != "" && slices.Contains(renouncedISOs, citISO)
	var exitTaxLocal kernel.Amount
	var priorCC modern.CountryComponent
	if primaryRenounced && pc.CitizenshipCountryID != 0 {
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

	oddsRes := modern.ComputeNaturalizationOddsForISO(iso, stay, reqMo, langScore, pc.LegalStatus)
	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.citizenship", nil),
			Before: strings.Join(existingCits, ", "),
			After:  iso,
			Delta:  "+" + iso + " (-" + h.eng.FormatDisplayMoney(feeLocal, tgt.Currency) + ")",
		},
	}
	if renouncePrior {
		remList := make([]string, 0, len(existingCits)+1)
		for _, c := range existingCits {
			if !slices.Contains(renouncedISOs, c) {
				remList = append(remList, c)
			}
		}
		if !slices.Contains(remList, iso) {
			remList = append(remList, iso)
		}
		afterStr := strings.Join(remList, ", ")
		if len(remList) == 1 {
			afterStr = iso + " only"
		}
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.renounce_citizenship", nil),
			Before: strings.Join(renouncedISOs, ", "),
			After:  afterStr,
			Delta:  "-" + strings.Join(renouncedISOs, ", -"),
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

	adoptGivenEN := strings.TrimSpace(p.AdoptedGivenEN)
	adoptGivenRU := strings.TrimSpace(p.AdoptedGivenRU)
	if len([]rune(adoptGivenEN)) > 48 {
		adoptGivenEN = string([]rune(adoptGivenEN)[:48])
	}
	if len([]rune(adoptGivenRU)) > 48 {
		adoptGivenRU = string([]rune(adoptGivenRU)[:48])
	}
	if p.AdoptLocalGivenName {
		afterName := "Local birth-era given name"
		if adoptGivenEN != "" {
			afterName = adoptGivenEN
		}
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.adopted_given_name", nil),
			Before: pc.FullNameEN,
			After:  afterName,
			Delta:  "Naturalization",
		})
	}

	return ActionPlan{
		CommandType:      CmdApplyNaturalization,
		GuaranteedDeltas: deltas,
		Odds:             oddsFromResult(h.eng, "en", oddsRes),
		InternalData: naturalizationPlan{
			ActorID:             actor.ID,
			TargetISO3:          iso,
			TargetCountryID:     tgt.CountryID,
			TargetCurrency:      tgt.Currency,
			TargetTreasuryID:    tgt.TreasuryID,
			PriorCitISO3:        citISO,
			PriorCitCountryID:   pc.CitizenshipCountryID,
			PriorCitCurrency:    priorCC.Currency,
			PriorCitTreasuryID:  priorCC.TreasuryID,
			RenouncedISOs:       renouncedISOs,
			FeeLocal:            feeLocal,
			ExitTaxLocal:        exitTaxLocal,
			RenouncePrior:       renouncePrior,
			FromCurrency:        resCC.Currency,
			FinalOdds:           oddsRes.FinalOdds,
			AdoptLocalGivenName: p.AdoptLocalGivenName,
			AdoptedGivenEN:      adoptGivenEN,
			AdoptedGivenRU:      adoptGivenRU,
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
		renounced := p.RenouncedISOs
		if len(renounced) == 0 && p.PriorCitISO3 != "" {
			renounced = []string{p.PriorCitISO3}
		}
		kept := make([]string, 0, len(cits))
		for _, c := range cits {
			if !slices.Contains(renounced, c) {
				kept = append(kept, c)
			}
		}
		cits = kept
		for _, rISO := range renounced {
			modern.RemoveDraftEvaderISO3(&pc.Conscription, rISO)
			if pc.Conscription.Status == modern.ConscriptionStatusEvaded && strings.EqualFold(pc.Conscription.CountryISO3, rISO) {
				pc.Conscription.Status = modern.ConscriptionStatusCompleted
			}
			var rCountryID kernel.EntityID
			if strings.EqualFold(rISO, p.PriorCitISO3) {
				rCountryID = p.PriorCitCountryID
			} else {
				for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
					if cEnt := ws.Entities.Get(cid); cEnt != nil {
						if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC && strings.EqualFold(cc.ISO3, rISO) {
							rCountryID = cid
							break
						}
					}
				}
			}
			if rCountryID != 0 {
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.citizenship_renounced", map[string]kernel.ParamValue{
					"Country": kernel.EntityParam(rCountryID),
				}), nil)
			}
		}
		if p.PriorCitISO3 == "" || slices.Contains(renounced, p.PriorCitISO3) || pc.CitizenshipCountryID == 0 {
			pc.CitizenshipCountryID = p.TargetCountryID
		}
	} else if pc.CitizenshipCountryID == 0 {
		pc.CitizenshipCountryID = p.TargetCountryID
	}
	if !slices.Contains(cits, p.TargetISO3) {
		cits = append(cits, p.TargetISO3)
	}
	pc.CitizenshipISO3s = cits
	modern.RemoveVisaRecord(&pc, p.TargetISO3, "")
	// v2.19.0 I4: Naturalization Oath Ceremony milestone beat (MemoryAnchor + belonging relief).
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
		ID:       fmt.Sprintf("nat_oath_%s_%d", p.TargetISO3, ws.Clock.Tick),
		Kind:     "naturalization_oath",
		Tick:     ws.Clock.Tick,
		AgeYears: pc.AgeYears,
		CityID:   pc.ResidenceCityID,
		Tag:      p.TargetISO3,
		Weight:   9,
	})
	ctx.RecordChronicle("civic", kernel.NewTextRef("modern.chron.v2190_naturalization_oath", map[string]kernel.ParamValue{
		"ISO3": kernel.StrParam(p.TargetISO3),
	}), nil)
	actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]-6.0, 0, 100)

	// v2.16.0 F1: Optional birth-era-matched naturalization adopted local given name recorded in IdentityHistory.
	adoptedLocal := false
	if p.AdoptLocalGivenName {
		oldEN, oldRU := pc.FullNameEN, pc.FullNameRU
		birthYear := ws.Clock.Year(pc.BirthTick)
		newGivenEN := p.AdoptedGivenEN
		newGivenRU := p.AdoptedGivenRU
		if newGivenEN == "" {
			natRNG := kernel.SplitRNG(ws.Seed, "nat_adopt_name_v2160", p.ActorID, ws.Clock.Tick)
			sampled := statsdb.GenerateIdentityV2160(natRNG, statsdb.NameGenRequest{
				ISO3:      p.TargetISO3,
				Sex:       pc.BiologicalSex,
				BirthYear: birthYear,
			}, nil)
			newGivenEN = sampled.FirstNameEN
			newGivenRU = sampled.FirstNameRU
		}
		if newGivenRU == "" {
			newGivenRU = newGivenEN
		}
		if newGivenEN != "" {
			sur1EN, sur1RU := pc.Surname1EN, pc.Surname1RU
			if sur1EN == "" {
				sur1EN = statsdb.ExtractSurname(pc.FullNameEN)
			}
			if sur1RU == "" {
				sur1RU = statsdb.ExtractSurname(pc.FullNameRU)
			}
			order := pc.NameOrder
			if order == "" {
				order = statsdb.NameOrderGivenFirst
			}
			pc.GivenNameEN = newGivenEN
			pc.GivenNameRU = newGivenRU
			tok := statsdb.NameTokens{
				GivenEN:     newGivenEN,
				GivenRU:     newGivenRU,
				Surname1EN:  sur1EN,
				Surname1RU:  sur1RU,
				Surname2EN:  pc.Surname2EN,
				Surname2RU:  pc.Surname2RU,
				HonorificEN: pc.HonorificEN,
				HonorificRU: pc.HonorificRU,
				Order:       order,
			}
			pc.FullNameEN = statsdb.FormatDisplayName(tok, "en")
			pc.FullNameRU = statsdb.FormatDisplayName(tok, "ru")
			actor.NameRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(pc.FullNameEN),
				"ru": kernel.StrParam(pc.FullNameRU),
			})
			if len(pc.IdentityHistory) == 0 {
				pc.IdentityHistory = append(pc.IdentityHistory, modern.IdentityChangeRecord{
					Tick:           pc.BirthTick,
					FullNameEN:     oldEN,
					FullNameRU:     oldRU,
					PatronymicRU:   pc.PatronymicRU,
					GenderIdentity: pc.GenderIdentity,
				})
			}
			pc.IdentityHistory = append(pc.IdentityHistory, modern.IdentityChangeRecord{
				Tick:              ws.Clock.Tick,
				FullNameEN:        pc.FullNameEN,
				FullNameRU:        pc.FullNameRU,
				PatronymicRU:      pc.PatronymicRU,
				GenderIdentity:    pc.GenderIdentity,
				Reason:            "naturalization",
				TargetISO3:        p.TargetISO3,
				AdoptedLocalGiven: true,
			})
			adoptedLocal = true
		}
	}

	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	if adoptedLocal {
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.naturalized_adopted_name", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(p.TargetCountryID),
			"Name": kernel.RefParam(kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(pc.FullNameEN),
				"ru": kernel.StrParam(pc.FullNameRU),
			})),
		}), nil)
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

func (e *Engine) findQualifyingGoldenVisaProperty(ws *kernel.WorldState, actorID kernel.EntityID, targetISO3 string, excludePropID kernel.EntityID, minEquityLocal kernel.Amount) kernel.EntityID {
	if e == nil || ws == nil || actorID == 0 || targetISO3 == "" {
		return 0
	}
	iso := strings.ToUpper(strings.TrimSpace(targetISO3))
	mobProf := modern.CountryMobilityProfileForISO(iso, 45_000)
	if !mobProf.GoldenVisaAllowRealEstate || mobProf.GoldenVisaMinUSD <= 0 {
		return 0
	}
	actor := ws.Entities.Get(actorID)
	if actor == nil || !actor.Alive {
		return 0
	}
	var lockedByOtherVisa map[kernel.EntityID]bool
	if pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); hasPC {
		lockedByOtherVisa = make(map[kernel.EntityID]bool, len(pc.ActiveVisas))
		for _, v := range pc.ActiveVisas {
			if v.LockedAssetID != 0 && v.CountryISO3 != iso {
				lockedByOtherVisa[v.LockedAssetID] = true
			}
		}
	}
	edges := ws.Graph.Outgoing(actorID, kernel.RelOwns)
	propIDs := make([]kernel.EntityID, 0, len(edges))
	for _, ed := range edges {
		if ed.To != excludePropID {
			propIDs = append(propIDs, ed.To)
		}
	}
	slices.Sort(propIDs)
	for _, pid := range propIDs {
		if lockedByOtherVisa[pid] {
			continue
		}
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive || pEnt.Kind != kernel.KindProperty {
			continue
		}
		prop, hasP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, e.Components, modern.CompProperty)
		if !hasP || prop.TaxArrears > 0 {
			continue
		}
		cEnt := ws.Entities.Get(prop.CityID)
		if cEnt == nil {
			continue
		}
		ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
		if !hasCi {
			continue
		}
		ctryEnt := ws.Entities.Get(ci.CountryID)
		if ctryEnt == nil {
			continue
		}
		cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctryEnt, e.Components, modern.CompCountry)
		if !hasCC || !strings.EqualFold(cc.ISO3, iso) {
			continue
		}
		reqLocal := minEquityLocal
		if reqLocal <= 0 {
			fx := ws.Ledger.FXRates[cc.Currency]
			if fx <= 0 {
				fx = 1.0
			}
			reqLocal = modern.ScaleUSDReal2026ToLocal(mobProf.GoldenVisaMinUSD, 1.0, fx)
		}
		var debt kernel.Amount
		if prop.LoanEntityID != 0 {
			if lEnt := ws.Entities.Get(prop.LoanEntityID); lEnt != nil && lEnt.Alive {
				if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, e.Components, modern.CompLoan); okL {
					debt = lc.RemainingPrincipal
				}
			}
		}
		netEq := max(prop.CurrentValue-debt, 0)
		ownerEq, _ := kernel.MulDiv(netEq, modern.PropertyOwnerShareBps(prop), 10_000)
		if ownerEq >= reqLocal {
			return pid
		}
	}
	return 0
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
						pc.SettledMonthsInCity = 0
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
						pc.SettledMonthsInCity = 0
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
	return collectAccompanyingFamilyIDsForISO(ws, comps, actorID, "")
}

func collectAccompanyingFamilyIDsForISO(ws *kernel.WorldState, comps *kernel.ComponentRegistry, actorID kernel.EntityID, destISO string) []kernel.EntityID {
	var ids []kernel.EntityID
	seen := make(map[kernel.EntityID]bool, 4)
	var actorPC modern.PersonComponent
	hasActorPC := false
	if destISO != "" {
		if actorEnt := ws.Entities.Get(actorID); actorEnt != nil {
			actorPC, hasActorPC, _ = kernel.GetComponent[modern.PersonComponent](actorEnt, comps, modern.CompPerson)
		}
	}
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
			if (kind == kernel.RelSpouse || kind == kernel.RelCivilPartner) && destISO != "" && hasActorPC {
				if opc, okO, _ := kernel.GetComponent[modern.PersonComponent](other, comps, modern.CompPerson); okO && modern.IsSameSexCouple(actorPC, opc) {
					if _, visaEligible := modern.EvaluateForeignUnionOnRelocation(destISO, true, kind == kernel.RelSpouse); !visaEligible {
						continue
					}
				}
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

func syncForeignUnionTagsOnCountryMove(ws *kernel.WorldState, comps *kernel.ComponentRegistry, actorID kernel.EntityID, destISO string) {
	if ws == nil || comps == nil || actorID == 0 || destISO == "" {
		return
	}
	actor := ws.Entities.Get(actorID)
	if actor == nil || !actor.Alive {
		return
	}
	actorPC, okA, _ := kernel.GetComponent[modern.PersonComponent](actor, comps, modern.CompPerson)
	if !okA {
		return
	}
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, edge := range ws.Graph.Outgoing(actorID, kind) {
			st := modern.RelationStage(edge)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageSeparated {
				continue
			}
			other := ws.Entities.Get(edge.OtherEnd(actorID))
			if other == nil || !other.Alive {
				continue
			}
			opc, okO, _ := kernel.GetComponent[modern.PersonComponent](other, comps, modern.CompPerson)
			if !okO || !modern.IsSameSexCouple(actorPC, opc) {
				continue
			}
			localStatus, _ := modern.EvaluateForeignUnionOnRelocation(destISO, true, kind == kernel.RelSpouse)
			modern.ReplaceTagPrefix(edge, "foreign_union:", "foreign_union:"+localStatus)
		}
	}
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
	return moveAccompanyingFamilyExcluding(ctx, actorID, pc, targetISO, targetCountryID, targetCityID, 0)
}

func moveAccompanyingFamilyExcluding(
	ctx *kernel.TickContext,
	actorID kernel.EntityID,
	pc *modern.PersonComponent,
	targetISO string,
	targetCountryID kernel.EntityID,
	targetCityID kernel.EntityID,
	skipEntityID kernel.EntityID,
) int {
	ws := ctx.State
	depIDs := collectAccompanyingFamilyIDsForISO(ws, ctx.Components, actorID, targetISO)
	if len(depIDs) == 0 {
		return 0
	}
	if skipEntityID != 0 {
		filtered := make([]kernel.EntityID, 0, len(depIDs))
		for _, id := range depIDs {
			if id != skipEntityID {
				filtered = append(filtered, id)
			}
		}
		depIDs = filtered
		if len(depIDs) == 0 {
			return 0
		}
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
			if !slices.Contains(depIDs, edge.OtherEnd(actorID)) {
				continue
			}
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

// --- v0.14.2 RequestICT (MNC Intra-Company Transfer) ---

type requestICTPlan struct {
	ActorID          kernel.EntityID
	EmployerID       kernel.EntityID
	EmployerCurrency kernel.ResourceID
	FromCountryID    kernel.EntityID
	FromCurrency     kernel.ResourceID
	MNCGroupID       string
	SectorID         string
	CareerDefID      string
	Rung             int
	TrackID          string
	Branch           string
	GradeKey         string
	FootprintISO3s   []string
	IsFounderOwner   bool
	TargetCityID     kernel.EntityID
	GlobalCityID     string
	NeedsPromote     bool
	TargetISO3       string
	TargetCurrency   kernel.ResourceID
	NewSalary        kernel.Amount
	StipendMonthly   kernel.Amount
	MoveCostLocal    kernel.Amount
	DepthUSD         kernel.Amount
	FinalOdds        float64
	AccompanyFamily  bool
}

type requestICTHandler struct{ eng *Engine }

func (h *requestICTHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RequestICTPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot request ICT while incarcerated"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot request ICT during compulsory military service"}
	}
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)

	var empEnt *kernel.Entity
	var empFC modern.FirmComponent
	var empID kernel.EntityID
	var effTenure, effRung int
	var effPerf float64
	var isFounder bool

	if hasCar && car.EmployerID != 0 {
		if eEnt := state.Entities.Get(car.EmployerID); eEnt != nil && eEnt.Alive {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](eEnt, h.eng.Components, modern.CompFirm); okF && fc.MNCGroupID != "" {
				empEnt = eEnt
				empFC = fc
				empID = eEnt.ID
				effTenure = car.TenureMonths + car.CumulativeMNCMonths
				effRung = car.Rung
				effPerf = car.Performance
			}
		}
	}
	if empEnt == nil {
		for _, ownEdge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			bEnt := state.Entities.Get(ownEdge.To)
			if bEnt == nil || !bEnt.Alive || bEnt.Kind != kernel.KindBusiness {
				continue
			}
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, h.eng.Components, modern.CompFirm); okF && fc.MNCGroupID != "" && len(fc.MNCFootprintISO3s) >= 2 {
				empEnt = bEnt
				empFC = fc
				empID = bEnt.ID
				effTenure = max(24, fc.PositiveEBITDAStreak)
				effRung = 5
				effPerf = 85.0
				isFounder = true
				break
			}
		}
	}
	if empEnt == nil {
		if !hasCar || car.EmployerID == 0 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.mnc_job", Detail: "not currently employed"}
		}
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.mnc_employer", Detail: "ict_requires_mnc_employer"}
	}
	if effTenure < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: fmt.Sprintf("%d/18m Tenure", effTenure), PrereqTextRU: fmt.Sprintf("Стаж %d/18м", effTenure), Detail: "ict_requires_tenure"}
	}
	if effRung < 2 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Rung 2+", PrereqTextRU: "Уровень 2+", Detail: "ict_requires_rung"}
	}
	if effPerf < 68 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.perf_68", Detail: "ict_requires_performance"}
	}
	if empFC.DistressStreak > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "ict_employer_distressed"}
	}

	var tgt MobilityQuoteTarget
	var needsPromote bool
	if p.TargetCityID != 0 {
		qTgt, okT := mobilityTargetFromEntity(state, h.eng.Components, p.TargetCityID)
		if !okT {
			return ActionPlan{}, fmt.Errorf("%w: invalid target_city_id %d", ErrInvalidCommand, p.TargetCityID)
		}
		tgt = qTgt
	} else if gID := strings.TrimSpace(p.GlobalCityID); gID != "" {
		foundActive := false
		for _, cid := range state.Entities.ByKind(kernel.KindCity) {
			cEnt := state.Entities.Get(cid)
			if cEnt != nil && cEnt.Alive && cEnt.DefID == gID {
				if qTgt, okT := mobilityTargetFromEntity(state, h.eng.Components, cid); okT {
					tgt = qTgt
					foundActive = true
					break
				}
			}
		}
		if !foundActive {
			if poolEnt := h.eng.findSimLODPool(); poolEnt != nil {
				if comp, hasC, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, h.eng.Components, modern.CompSimLOD); hasC {
					for _, ci := range comp.Cities {
						if ci.ID == gID {
							for _, co := range comp.Countries {
								if strings.EqualFold(co.ISO3, ci.CountryISO3) {
									tgt = mobilityTargetFromSimLOD(state, h.eng.Components, ci, co)
									needsPromote = !co.Promoted || co.EntityID == 0 || !ci.Promoted || ci.EntityID == 0
									break
								}
							}
							break
						}
					}
				}
			}
		}
		if tgt.TargetISO3 == "" {
			return ActionPlan{}, fmt.Errorf("%w: unknown global_city_id %q", ErrInvalidCommand, p.GlobalCityID)
		}
	} else {
		return ActionPlan{}, fmt.Errorf("%w: target_city_id or global_city_id required", ErrInvalidCommand)
	}

	empISO := ""
	if empFC.CityID != 0 {
		if ecEnt := state.Entities.Get(empFC.CityID); ecEnt != nil {
			if eci, okC, _ := kernel.GetComponent[modern.CityComponent](ecEnt, h.eng.Components, modern.CompCity); okC {
				empISO = resolveCountryISO3(state, h.eng.Components, eci.CountryID)
			}
		}
	}
	if strings.EqualFold(tgt.TargetISO3, resCC.ISO3) || (empISO != "" && strings.EqualFold(tgt.TargetISO3, empISO)) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "ict_requires_foreign_hub"}
	}

	footprint := slices.Clone(empFC.MNCFootprintISO3s)
	if len(footprint) == 0 && h.eng.Bundle != nil {
		if mdef, okM := h.eng.Bundle.LookupMNC(empFC.MNCGroupID); okM {
			footprint = slices.Clone(mdef.FootprintISO3s)
		}
	}
	inFootprint := false
	for _, fp := range footprint {
		if strings.EqualFold(fp, tgt.TargetISO3) {
			inFootprint = true
			break
		}
	}
	if !inFootprint {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "ict_not_in_mnc_footprint"}
	}
	if pc.ICTCoolingOff != nil && pc.ICTCoolingOff[tgt.TargetISO3] > state.Clock.Tick {
		left := int(pc.ICTCoolingOff[tgt.TargetISO3] - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: left, Detail: "ict_cooling_off_active"}
	}
	if modern.ActiveRuleset(h.eng.Bundle).IsSanctionedHardBan(tgt.TargetISO3) || tgt.SanctionRisk >= 0.85 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: fmt.Sprintf("visa_banned_or_sanctioned %s", tgt.TargetISO3)}
	}

	redenom := state.RedenomFactor[tgt.Currency]
	if redenom <= 0 {
		redenom = 1.0
	}
	scaledTgtMedian := modern.ScaledNominalAmount(tgt.MedianFormalWage, tgt.CPIIndex, redenom)
	roleSal := scaledTgtMedian
	if h.eng.Bundle != nil && car.CareerDefID != "" {
		if cdef, okDef := h.eng.Bundle.Careers[car.CareerDefID]; okDef && cdef.WageMult > 0 {
			if rs, rErr := kernel.MulDiv(scaledTgtMedian, int64(math.Round(cdef.WageMult*100)), 100); rErr == nil && rs > 0 {
				roleSal = rs
			}
		}
	}
	oldSalCcy := empFC.Currency
	oldSalAmt := car.BaseMonthlySalary
	if oldSalAmt <= 0 {
		oldSalAmt = car.MonthlySalary
	}
	if oldSalCcy == "" {
		oldSalCcy = resCC.Currency
	}
	oldSalFX := modern.ConvertCurrencyFX(state, oldSalAmt, oldSalCcy, tgt.Currency)
	newSalary, stipendMo := modern.ComputeExpatSalary(roleSal, oldSalFX, scaledTgtMedian)
	if newSalary < 100 {
		newSalary = 100
	}

	quote := h.eng.EstimateCityMobilityQuote(state, actor.ID, tgt)
	moveCost := quote.MoveCostLocal
	if p.AccompanyFamily && h.eng.HasAccompanyingEligibleFamily() {
		moveCost = kernel.Amount(math.Round(float64(moveCost) * modern.FamilyFinancialMultiplier(true)))
	}

	rep := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	oddsRes := modern.ComputeICTOdds(effPerf, effRung, rep, float64(pc.Innate.Normalized().Charisma), tgt.SanctionRisk, empFC.PositiveEBITDAStreak)

	fromCityLabel := fmt.Sprintf("%d", pc.ResidenceCityID)
	if rcEnt := state.Entities.Get(pc.ResidenceCityID); rcEnt != nil {
		fromCityLabel = h.eng.RenderTextRef("en", rcEnt.NameRef)
	}
	targetLabel := tgt.TargetISO3
	if tgt.TargetCityID != 0 {
		if cEnt := state.Entities.Get(tgt.TargetCityID); cEnt != nil {
			targetLabel = h.eng.RenderTextRef("en", cEnt.NameRef)
		}
	}
	stipendRef := kernel.NewTextRef("modern.delta.per_month", map[string]kernel.ParamValue{
		"Amount": kernel.StrParam("+" + h.eng.FormatDisplayMoney(stipendMo, tgt.Currency)),
	})
	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.city", nil),
			Before: fromCityLabel,
			After:  targetLabel,
			Delta:  h.eng.FormatDisplayMoney(0, tgt.Currency) + " (MNC)",
		},
		{
			Label:    kernel.NewTextRef("modern.delta.job", nil),
			Before:   h.eng.FormatDisplayMoney(oldSalAmt, oldSalCcy),
			After:    h.eng.FormatDisplayMoney(newSalary+stipendMo, tgt.Currency),
			DeltaRef: &stipendRef,
		},
	}

	depthUSD := tgt.MonthlyDepthUSD
	if depthUSD <= 0 {
		depthUSD = 1_000_000_000
	}
	return ActionPlan{
		CommandType:      CmdRequestICT,
		GuaranteedDeltas: deltas,
		Odds:             oddsFromResult(h.eng, "en", oddsRes),
		InternalData: requestICTPlan{
			ActorID:          actor.ID,
			EmployerID:       empID,
			EmployerCurrency: oldSalCcy,
			FromCountryID:    pc.ResidenceCountryID,
			FromCurrency:     resCC.Currency,
			MNCGroupID:       empFC.MNCGroupID,
			SectorID:         empFC.SectorID,
			CareerDefID:      car.CareerDefID,
			Rung:             effRung,
			TrackID:          car.TrackID,
			Branch:           car.Branch,
			GradeKey:         car.GradeKey,
			FootprintISO3s:   footprint,
			IsFounderOwner:   isFounder,
			TargetCityID:     tgt.TargetCityID,
			GlobalCityID:     tgt.TargetCityDefID,
			NeedsPromote:     needsPromote,
			TargetISO3:       tgt.TargetISO3,
			TargetCurrency:   tgt.Currency,
			NewSalary:        newSalary,
			StipendMonthly:   stipendMo,
			MoveCostLocal:    moveCost,
			DepthUSD:         depthUSD,
			FinalOdds:        oddsRes.FinalOdds,
			AccompanyFamily:  p.AccompanyFamily,
		},
	}, nil
}

func (h *requestICTHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(requestICTPlan)
	if !ok {
		return fmt.Errorf("%w: invalid request_ict plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}

	rng := kernel.SplitRNG(ws.Seed, "request_ict", p.ActorID, ws.Clock.Tick)
	if rng.Float64() >= p.FinalOdds {
		tgtInfo, _ := h.eng.resolveTargetCountrySnapshot(ws, p.TargetISO3)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.visa_denied", map[string]kernel.ParamValue{
			"Visa":    kernel.RefParam(kernel.NewTextRef("modern.visa.ict", nil)),
			"Country": kernel.EntityParam(tgtInfo.CountryID),
		}), nil)
		return nil
	}

	targetCityID := p.TargetCityID
	var targetCountryID kernel.EntityID
	if p.NeedsPromote && p.GlobalCityID != "" {
		cID, cityID, err := h.eng.PromoteCityToActive(p.GlobalCityID)
		if err != nil {
			return err
		}
		targetCountryID = cID
		targetCityID = cityID
	} else if targetCityID == 0 && p.GlobalCityID != "" {
		for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
			if cEnt := ws.Entities.Get(cid); cEnt != nil && cEnt.DefID == p.GlobalCityID {
				targetCityID = cid
				break
			}
		}
	}
	if targetCityID != 0 {
		if cEnt := ws.Entities.Get(targetCityID); cEnt != nil {
			if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); hasC {
				targetCountryID = ci.CountryID
			}
		}
	}
	if targetCityID == 0 || targetCountryID == 0 {
		return fmt.Errorf("%w: target city/country missing for ICT", ErrInvalidCommand)
	}

	var tgtCC modern.CountryComponent
	if tCountryEnt := ws.Entities.Get(targetCountryID); tCountryEnt != nil {
		tgtCC, _, _ = kernel.GetComponent[modern.CountryComponent](tCountryEnt, ctx.Components, modern.CompCountry)
	}
	if p.MoveCostLocal > 0 && tgtCC.HouseholdPoolID != 0 {
		empBalInTarget := modern.ConvertCurrencyFX(ws, ws.Ledger.Balance(p.EmployerID, p.EmployerCurrency), p.EmployerCurrency, tgtCC.Currency)
		if p.EmployerID != 0 && empBalInTarget >= p.MoveCostLocal {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.EmployerID, tgtCC.HouseholdPoolID, tgtCC.Currency, p.EmployerCurrency, p.MoveCostLocal, p.DepthUSD, "ict:relocation"); err != nil {
				return err
			}
		} else if h.eng.CapPoolID != 0 {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, h.eng.CapPoolID, tgtCC.HouseholdPoolID, tgtCC.Currency, kernel.ReserveCurrency, p.MoveCostLocal, p.DepthUSD, "ict:relocation")
		}
	}

	// Find matching sister firm/business in targetCityID or materialize a live MNC sister branch.
	var sisterID kernel.EntityID
	var fallbackSister kernel.EntityID
	for _, kind := range []kernel.EntityKind{kernel.KindBusiness, kernel.KindFirm} {
		for _, fid := range ws.Entities.ByKind(kind) {
			fEnt := ws.Entities.Get(fid)
			if fEnt == nil || !fEnt.Alive {
				continue
			}
			fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
			if !hasF || fc.CityID != targetCityID || fc.MNCGroupID != p.MNCGroupID {
				continue
			}
			if fc.SectorID == p.SectorID {
				sisterID = fid
				break
			}
			if fallbackSister == 0 {
				fallbackSister = fid
			}
		}
		if sisterID != 0 {
			break
		}
	}
	if sisterID == 0 {
		sisterID = fallbackSister
	}
	if sisterID == 0 {
		empNameRef := kernel.NewTextRef("modern.firm.name", map[string]kernel.ParamValue{
			"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector."+p.SectorID, nil)),
			"Num":    kernel.IntParam(int64(ws.Clock.Tick + 1)),
			"City":   kernel.EntityParam(targetCityID),
		})
		if empEnt := ws.Entities.Get(p.EmployerID); empEnt != nil {
			empNameRef = empEnt.NameRef
		}
		sisEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindFirm,
			DefID:     fmt.Sprintf("modern:firm:%s:%s", p.SectorID, p.TargetISO3),
			NameRef:   empNameRef,
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		seedCap := max(p.NewSalary*12, 100_000)
		if h.eng.CapPoolID != 0 {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, h.eng.CapPoolID, sisEnt.ID, tgtCC.Currency, kernel.ReserveCurrency, seedCap, p.DepthUSD, "ict:sister_seed")
		}
		ws.Graph.Add(kernel.Relation{From: sisEnt.ID, To: targetCityID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
		_ = kernel.SetComponent(sisEnt, ctx.Components, modern.CompFirm, modern.FirmComponent{
			CityID:              targetCityID,
			SectorID:            p.SectorID,
			Currency:            tgtCC.Currency,
			Headcount:           25,
			VisaSponsorshipTier: 2,
			MNCGroupID:          p.MNCGroupID,
			MNCFootprintISO3s:   slices.Clone(p.FootprintISO3s),
		})
		sisterID = sisEnt.ID
	}

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.ResidenceCountryID = targetCountryID
	pc.ResidenceCityID = targetCityID
	pc.ResidencyMonths = 0
	pc.SettledMonthsInCity = 0
	modern.RecordRecentMove(&pc, ws.Clock.Tick)
	clearOtherPrimaryResidences(ws, ctx.Components, p.ActorID, 0, targetCityID)

	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
	if !p.IsFounderOwner || (hasCar && car.EmployerID == p.EmployerID) {
		for _, edge := range ws.Graph.Outgoing(p.ActorID, kernel.RelEmployedBy) {
			ws.Graph.Remove(edge.ID)
		}
		ws.Graph.Add(kernel.Relation{From: p.ActorID, To: sisterID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})
		car.CumulativeMNCMonths += car.TenureMonths
		car.TenureMonths = 0
		car.EmployerID = sisterID
		car.EmployerCityID = targetCityID
		car.EmployerCountryID = targetCountryID
		car.Currency = tgtCC.Currency
		car.MonthlySalary = p.NewSalary
		car.BaseMonthlySalary = p.NewSalary
		if tgtCC.CPIIndex > 0 {
			car.LastCOLACPIIndex = tgtCC.CPIIndex
		}
		car.ExpatStipendMonthly = p.StipendMonthly
		car.ExpatStipendMonthsLeft = 24
		if car.SectorID == "" {
			car.SectorID = p.SectorID
		}
		if car.Rung < p.Rung {
			car.Rung = p.Rung
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompCareer, car); err != nil {
			return err
		}
	}

	initMo, _, _ := modern.ICTDurationForISO(p.TargetISO3, p.Rung >= 4)
	edu := actor.BaseStats["core:stat:education"]
	_, flatRate, taxDurMo, _ := modern.AutoExpatTaxRegimeForArrival(p.TargetISO3, p.SectorID, edu, modern.VisaICT)
	var taxUntil kernel.Tick
	if taxDurMo > 0 {
		taxUntil = ws.Clock.Tick + kernel.Tick(taxDurMo)
	}
	var depIDs []kernel.EntityID
	if p.AccompanyFamily {
		depIDs = collectAccompanyingFamilyIDs(ws, ctx.Components, p.ActorID)
	}
	modern.UpsertVisaRecord(&pc, modern.VisaRecord{
		CountryISO3:         p.TargetISO3,
		CountryID:           targetCountryID,
		Kind:                modern.VisaICT,
		SponsorFirmID:       sisterID,
		DependentIDs:        depIDs,
		GrantedAtTick:       ws.Clock.Tick,
		ExpiresAtTick:       ws.Clock.Tick + kernel.Tick(initMo),
		RenewableLeft:       1,
		WorkRight:           modern.WorkRightEmployerBound,
		ExpatTaxActiveUntil: taxUntil,
		ExpatFlatTaxRate:    flatRate,
	})
	if p.AccompanyFamily {
		moveAccompanyingFamily(ctx, p.ActorID, &pc, p.TargetISO3, targetCountryID, targetCityID)
	}
	h.eng.checkBorderDraftEvasionArrest(ctx, actor, &pc, targetCountryID)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	addSoftCapStatDelta(actor, pc, true, "core:stat:reputation", 6)

	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.ict_transferred", map[string]kernel.ParamValue{
		"City":    kernel.EntityParam(targetCityID),
		"Country": kernel.EntityParam(targetCountryID),
		"Visa":    kernel.RefParam(kernel.NewTextRef("modern.visa.ict", nil)),
	}), nil)
	return nil
}

// --- v0.14.2 OpenForeignSubsidiary (Player-Founded MNC Expansion) ---

type openForeignSubPlan struct {
	ActorID        kernel.EntityID
	BusinessID     kernel.EntityID
	OriginISO3     string
	FromCurrency   kernel.ResourceID
	TargetCityID   kernel.EntityID
	TargetISO3     string
	NeedsPromote   bool
	TargetCurrency kernel.ResourceID
	CostLocal      kernel.Amount
	DepthUSD       kernel.Amount
}

type openForeignSubsidiaryHandler struct{ eng *Engine }

func (h *openForeignSubsidiaryHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p OpenForeignSubsidiaryPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	rels := state.Graph.FindBetween(actor.ID, p.BusinessID, kernel.RelOwns)
	if len(rels) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: business %d not owned", ErrInvalidCommand, p.BusinessID)
	}
	bizEnt := state.Entities.Get(p.BusinessID)
	if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
		return ActionPlan{}, fmt.Errorf("%w: business %d not active", ErrInvalidCommand, p.BusinessID)
	}
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
	if !okF || !fc.PlayerOwned {
		return ActionPlan{}, fmt.Errorf("%w: requires player-owned business", ErrInvalidCommand)
	}
	if fc.Headcount < 50 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Headcount 50+", PrereqTextRU: "Штат 50+", Detail: "subsidiary_requires_headcount"}
	}
	if fc.Productivity < 1.4 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.prod_14", Detail: "subsidiary_requires_productivity"}
	}
	if fc.PositiveEBITDAStreak < 12 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "12m+ EBITDA", PrereqTextRU: "12м+ прибыль", Detail: "subsidiary_requires_ebitda_streak"}
	}

	originISO := ""
	if bCityEnt := state.Entities.Get(fc.CityID); bCityEnt != nil {
		if bci, hasC, _ := kernel.GetComponent[modern.CityComponent](bCityEnt, h.eng.Components, modern.CompCity); hasC {
			originISO = resolveCountryISO3(state, h.eng.Components, bci.CountryID)
		}
	}

	var tgt targetCountrySnapshot
	var targetCityID kernel.EntityID
	if p.TargetCityID != 0 {
		cEnt := state.Entities.Get(p.TargetCityID)
		ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, h.eng.Components, modern.CompCity)
		if !hasC {
			return ActionPlan{}, fmt.Errorf("%w: invalid target_city_id %d", ErrInvalidCommand, p.TargetCityID)
		}
		targetCityID = p.TargetCityID
		iso := resolveCountryISO3(state, h.eng.Components, ci.CountryID)
		snap, okT := h.eng.resolveTargetCountrySnapshot(state, iso)
		if !okT {
			return ActionPlan{}, fmt.Errorf("%w: target country %s missing", ErrInvalidCommand, iso)
		}
		tgt = snap
		tgt.CapitalCityID = targetCityID
		tgt.MedianFormalWage = ci.MedianFormalWage
	} else {
		snap, okT := h.eng.resolveTargetCountrySnapshot(state, p.TargetISO3)
		if !okT {
			return ActionPlan{}, fmt.Errorf("%w: unknown target_iso3 %q", ErrInvalidCommand, p.TargetISO3)
		}
		tgt = snap
		targetCityID = snap.CapitalCityID
	}
	if strings.EqualFold(tgt.ISO3, originISO) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "subsidiary must target a foreign country"}
	}

	redenom := state.RedenomFactor[tgt.Currency]
	if redenom <= 0 {
		redenom = 1.0
	}
	scaledMedian := modern.ScaleLocalReal2026(tgt.MedianFormalWage, tgt.CPIIndex, redenom)
	costLocal, _ := kernel.MulDiv(scaledMedian, 24, 1)
	minCost := modern.ScaleUSDReal2026ToLocal(2_400_000, modern.USCPIIndex(state, h.eng.Components), tgt.FXRate)
	if costLocal < minCost {
		costLocal = minCost
	}
	if !canAffordWithAutoFX(state, actor.ID, tgt.Currency, resCC.Currency, costLocal, tgt.FXRate) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: costLocal,
			RequiredCcy:   tgt.Currency,
			Detail:        "insufficient funds for foreign subsidiary",
		}
	}

	balBefore := state.Ledger.Balance(actor.ID, resCC.Currency)
	costInRes := modern.ConvertCurrencyFX(state, costLocal, tgt.Currency, resCC.Currency)
	balAfter := max(balBefore-costInRes, 0)
	return ActionPlan{
		CommandType: CmdOpenForeignSubsidiary,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.capital_lock", nil),
			Before: h.eng.FormatDisplayMoney(balBefore, resCC.Currency),
			After:  h.eng.FormatDisplayMoney(balAfter, resCC.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(costLocal, tgt.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: openForeignSubPlan{
			ActorID:        actor.ID,
			BusinessID:     p.BusinessID,
			OriginISO3:     originISO,
			FromCurrency:   resCC.Currency,
			TargetCityID:   targetCityID,
			TargetISO3:     tgt.ISO3,
			NeedsPromote:   !tgt.Promoted,
			TargetCurrency: tgt.Currency,
			CostLocal:      costLocal,
			DepthUSD:       1_000_000_000,
		},
	}, nil
}

func (h *openForeignSubsidiaryHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(openForeignSubPlan)
	if !ok {
		return fmt.Errorf("%w: invalid open_foreign_subsidiary plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.NeedsPromote {
		if _, err := h.eng.PromoteCountryToActive(p.TargetISO3); err != nil {
			return err
		}
	}
	tgt, okT := h.eng.resolveTargetCountrySnapshot(ws, p.TargetISO3)
	if !okT || tgt.CountryID == 0 {
		return fmt.Errorf("%w: target country %s missing", ErrInvalidCommand, p.TargetISO3)
	}
	targetCityID := p.TargetCityID
	if targetCityID == 0 {
		targetCityID = tgt.CapitalCityID
	}
	if targetCityID == 0 {
		return fmt.Errorf("%w: target city missing for %s", ErrInvalidCommand, p.TargetISO3)
	}

	bizEnt := ws.Entities.Get(p.BusinessID)
	if bizEnt == nil || !bizEnt.Alive {
		return fmt.Errorf("%w: parent business %d not active", ErrInvalidCommand, p.BusinessID)
	}
	fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	if !okF {
		return fmt.Errorf("%w: missing firm component", ErrInvalidCommand)
	}

	groupID := fc.MNCGroupID
	if groupID == "" {
		groupID = fmt.Sprintf("mnc:player:%d", p.BusinessID)
	}
	fpSet := make(map[string]bool, len(fc.MNCFootprintISO3s)+2)
	for _, iso := range fc.MNCFootprintISO3s {
		fpSet[strings.ToUpper(iso)] = true
	}
	if p.OriginISO3 != "" {
		fpSet[strings.ToUpper(p.OriginISO3)] = true
	}
	fpSet[strings.ToUpper(p.TargetISO3)] = true
	footprint := make([]string, 0, len(fpSet))
	for iso := range fpSet {
		footprint = append(footprint, iso)
	}
	slices.Sort(footprint)

	setupFee := p.CostLocal / 2
	seedCap := p.CostLocal - setupFee
	if setupFee > 0 && tgt.TreasuryID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, tgt.TreasuryID, tgt.Currency, p.FromCurrency, setupFee, p.DepthUSD, "mnc:subsidiary_fee"); err != nil {
			return err
		}
	}
	subEnt := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindBusiness,
		DefID: "modern:business:" + fc.SectorID,
		NameRef: kernel.NewTextRef("modern.business.name", map[string]kernel.ParamValue{
			"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector."+fc.SectorID, nil)),
			"City":   kernel.EntityParam(targetCityID),
		}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	if seedCap > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, subEnt.ID, tgt.Currency, p.FromCurrency, seedCap, p.DepthUSD, "mnc:subsidiary_seed"); err != nil {
			subEnt.Alive = false
			if setupFee > 0 && tgt.TreasuryID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, tgt.TreasuryID, p.ActorID, tgt.Currency, setupFee, "mnc:subsidiary_fee_refund", true)
			}
			return err
		}
	}
	fc.MNCGroupID = groupID
	fc.MNCFootprintISO3s = footprint
	fc.VisaSponsorshipTier = 2
	if err := kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc); err != nil {
		return err
	}
	fcSub := modern.FirmComponent{
		CityID:              targetCityID,
		SectorID:            fc.SectorID,
		Currency:            tgt.Currency,
		Headcount:           15,
		PlayerOwned:         true,
		HasGM:               true,
		SeedCapital:         seedCap,
		Productivity:        1.15,
		VisaSponsorshipTier: 2,
		MNCGroupID:          groupID,
		MNCFootprintISO3s:   slices.Clone(footprint),
		ParentFirmID:        p.BusinessID,
	}
	modern.NormalizeCapTable(&fcSub, p.ActorID)
	if err := kernel.SetComponent(subEnt, ctx.Components, modern.CompFirm, fcSub); err != nil {
		return err
	}
	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: subEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	ws.Graph.Add(kernel.Relation{From: subEnt.ID, To: targetCityID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})

	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.foreign_subsidiary_opened", map[string]kernel.ParamValue{
		"City":    kernel.EntityParam(targetCityID),
		"Country": kernel.EntityParam(tgt.CountryID),
	}), nil)
	return nil
}
