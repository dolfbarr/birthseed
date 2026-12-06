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

// ApplyVisaPayload parameterizes skilled work, investor/golden, permanent residency, and asylum petitions.
type ApplyVisaPayload struct {
	TargetISO3 string `json:"target_iso3"`
	Kind       string `json:"kind"`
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
	ISO3            string
	CountryID       kernel.EntityID
	CapitalCityID   kernel.EntityID
	CapitalDefID    string
	Currency        kernel.ResourceID
	FXRate          float64
	CPIIndex        float64
	GDPPerCapitaUSD float64
	Stability       float64
	SanctionRisk    float64
	TreasuryID      kernel.EntityID
	HouseholdPoolID kernel.EntityID
	Promoted        bool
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
		for _, cityID := range state.Entities.ByKind(kernel.KindCity) {
			ciEnt := state.Entities.Get(cityID)
			if ciEnt == nil || !ciEnt.Alive {
				continue
			}
			if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](ciEnt, e.Components, modern.CompCity); hasC && ci.CountryID == cid {
				capID = cityID
				capDef = ciEnt.DefID
				break
			}
		}
		return targetCountrySnapshot{
			ISO3:            iso,
			CountryID:       cid,
			CapitalCityID:   capID,
			CapitalDefID:    capDef,
			Currency:        cc.Currency,
			FXRate:          fx,
			CPIIndex:        cpi,
			GDPPerCapitaUSD: cc.GDPPerCapitaUSD,
			Stability:       cEnt.BaseStats["modern:stat:stability"],
			SanctionRisk:    cc.SanctionRisk,
			TreasuryID:      cc.TreasuryID,
			HouseholdPoolID: cc.HouseholdPoolID,
			Promoted:        true,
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
				for _, ci := range comp.Cities {
					if strings.EqualFold(ci.CountryISO3, iso) {
						capDef = ci.ID
						if ci.IsCapital {
							break
						}
					}
				}
				return targetCountrySnapshot{
					ISO3:            iso,
					CapitalDefID:    capDef,
					Currency:        ccy,
					FXRate:          fx,
					CPIIndex:        max(lc.CPIIndex, 1.0),
					GDPPerCapitaUSD: lc.GDPPerCapitaUSD,
					Stability:       lc.Stability,
					Promoted:        false,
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
	DepthUSD         kernel.Amount
	FinalOdds        float64
	SectorID         string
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

	var feeLocal, lockLocal, travelLocal kernel.Amount
	var oddsRes modern.LogOddsResult
	var sectorID, origISO string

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
		_, hostLangScore := modern.HostLanguageFluency(pc.LanguageFluencies, iso)
		passBoost := slices.Contains(pc.EarnedTraits, "cosmopolitan")
		oddsRes = modern.ComputeSkilledWorkVisaOdds(modern.SkilledVisaOddsInput{
			TargetISO3:      iso,
			PassportTier:    modern.CountryMobilityProfileForISO(citISO, resCC.GDPPerCapitaUSD).PassportTier,
			QualTier:        qTier,
			HostLangFluency: hostLangScore,
			EnglishFluency:  pc.LanguageFluencies[modern.LangEnglish],
			HasLocalDegree:  hasLocDeg,
			Rep:             rep,
			PeakRung:        peakRung,
			LegalStatus:     pc.LegalStatus,
			ComplianceRisk:  pc.ComplianceRisk,
			SanctionRisk:    resCC.SanctionRisk,
			VisaCrimStrict:  langProf.VisaCriminalStrictness,
			SectorID:        sectorID,
			PassportBoost:   passBoost,
		})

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

	totalNeeded := feeLocal + lockLocal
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
			DepthUSD:         1_000_000_000,
			FinalOdds:        oddsRes.FinalOdds,
			SectorID:         sectorID,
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
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   p.TargetISO3,
			CountryID:     tgt.CountryID,
			Kind:          modern.VisaSkilledWork,
			SponsorFirmID: sponsorID,
			GrantedAtTick: ws.Clock.Tick,
			ExpiresAtTick: ws.Clock.Tick + 36,
			RenewableLeft: 2,
			WorkRight:     modern.WorkRightEmployerBound,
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
		var expTick kernel.Tick = ws.Clock.Tick + 60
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
				Label:    kernel.NewTextRef("modern.delta.language", nil),
				Before:   h.eng.RenderTextRef("en", lRef),
				After:    "-",
				Delta:    "-6 BW",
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
			Label:    kernel.NewTextRef("modern.delta.language", nil),
			Before:   fmt.Sprintf("%.0f%% (%s)", pc.LanguageFluencies[langID], modern.CEFRBand(pc.LanguageFluencies[langID])),
			After:    fmt.Sprintf("%s (+%.1f/mo, -%s/mo)", h.eng.RenderTextRef("en", lRef), gain, h.eng.FormatDisplayMoney(tuition, resCC.Currency)),
			Delta:    "+6 BW",
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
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
	ActorID             kernel.EntityID
	TargetISO3          string
	TargetCountryID     kernel.EntityID
	TargetCurrency      kernel.ResourceID
	TargetTreasuryID    kernel.EntityID
	PriorCitISO3        string
	PriorCitCountryID   kernel.EntityID
	PriorCitCurrency    kernel.ResourceID
	PriorCitTreasuryID  kernel.EntityID
	FeeLocal            kernel.Amount
	ExitTaxLocal        kernel.Amount
	RenouncePrior       bool
	FromCurrency        kernel.ResourceID
	FinalOdds           float64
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
