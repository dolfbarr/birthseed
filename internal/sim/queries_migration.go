package sim

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// MobilityQuoteTarget abstracts an active KindCity/CountryComponent or a SimLODCity/Country
// so EstimateCityMobilityQuote provides bit-identical numbers to World tab, Global Search, Relocate, and PromoteAndRelocate.
type MobilityQuoteTarget struct {
	TargetCityID     kernel.EntityID
	TargetCityDefID  string
	TargetCountryID  kernel.EntityID
	TargetISO3       string
	Currency         kernel.ResourceID
	FXRate           float64
	CPIIndex         float64
	GDPPerCapitaUSD  float64
	Stability        float64
	SanctionRisk     float64
	MedianFormalWage kernel.Amount
	CostOfLivingMult float64
	RentIndex        float64
	MonthlyDepthUSD  kernel.Amount
}

// CityMobilityQuote holds deterministic zero-RNG relocation, visa, exit-tax, COL, and language visibility.
type CityMobilityQuote struct {
	COLMult           float64
	COLDeltaPct       float64
	MoveCostLocal     kernel.Amount
	MoveCostCcy       kernel.ResourceID
	VisaFeeLocal      kernel.Amount
	VisaFeeCcy        kernel.ResourceID
	EstExitTaxLocal   kernel.Amount
	EstExitTaxCcy     kernel.ResourceID
	TotalUpfrontLocal kernel.Amount
	TotalUpfrontCcy   kernel.ResourceID
	VisaStatus        string
	BlocName          string
	BestVisaKind      string
	HostLangID        string
	HostLangFluency   float64
	CanAffordUpfront  bool
	EligibleNow       bool
	BlockReason       string
}

func resolveCountryISO3(state *kernel.WorldState, reg *kernel.ComponentRegistry, cid kernel.EntityID) string {
	if state == nil || cid == 0 {
		return ""
	}
	if ent := state.Entities.Get(cid); ent != nil {
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, reg, modern.CompCountry); ok {
			return strings.ToUpper(strings.TrimSpace(cc.ISO3))
		}
	}
	return ""
}

func mobilityTargetFromEntity(state *kernel.WorldState, reg *kernel.ComponentRegistry, cityID kernel.EntityID) (MobilityQuoteTarget, bool) {
	if state == nil || cityID == 0 {
		return MobilityQuoteTarget{}, false
	}
	cityEnt := state.Entities.Get(cityID)
	if cityEnt == nil || cityEnt.Kind != kernel.KindCity {
		return MobilityQuoteTarget{}, false
	}
	ci, ok, _ := kernel.GetComponent[modern.CityComponent](cityEnt, reg, modern.CompCity)
	if !ok {
		return MobilityQuoteTarget{}, false
	}
	cEnt := state.Entities.Get(ci.CountryID)
	if cEnt == nil {
		return MobilityQuoteTarget{}, false
	}
	cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry)
	if !ok {
		return MobilityQuoteTarget{}, false
	}
	fx := state.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	cpi := cc.CPIIndex
	if cpi <= 0 {
		cpi = 1.0
	}
	return MobilityQuoteTarget{
		TargetCityID:     cityID,
		TargetCityDefID:  cityEnt.DefID,
		TargetCountryID:  ci.CountryID,
		TargetISO3:       strings.ToUpper(cc.ISO3),
		Currency:         cc.Currency,
		FXRate:           fx,
		CPIIndex:         cpi,
		GDPPerCapitaUSD:  cc.GDPPerCapitaUSD,
		Stability:        cEnt.BaseStats["modern:stat:stability"],
		SanctionRisk:     cc.SanctionRisk,
		MedianFormalWage: ci.MedianFormalWage,
		CostOfLivingMult: ci.CostOfLivingMult,
		RentIndex:        ci.RentIndex,
		MonthlyDepthUSD:  ci.MonthlyDepthUSD,
	}, true
}

func mobilityTargetFromSimLOD(state *kernel.WorldState, reg *kernel.ComponentRegistry, city modern.SimLODCity, country modern.SimLODCountry) MobilityQuoteTarget {
	tCcy := kernel.ResourceID(strings.ToLower(strings.TrimSpace(country.CurrencyCode)))
	if tCcy == "" {
		tCcy = kernel.ReserveCurrency
	}
	cpi := country.CPIIndex
	if cpi < 1.0 {
		cpi = 1.0
	}
	targetFX := country.FXRate
	if targetFX <= 0 {
		targetFX = country.BaseFX
	}
	if state != nil && state.Ledger != nil {
		if liveFX := state.Ledger.FXRates[tCcy]; liveFX > 0 {
			targetFX = liveFX
		}
	}
	if targetFX <= 0 {
		targetFX = 1.0
	}
	var cEntID kernel.EntityID
	stab := country.Stability
	var sanc float64
	if country.Promoted && country.EntityID != 0 && state != nil {
		if cEnt := state.Entities.Get(country.EntityID); cEnt != nil {
			cEntID = country.EntityID
			if s := cEnt.BaseStats["modern:stat:stability"]; s > 0 {
				stab = s
			}
			if liveCC, okLive, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry); okLive {
				if liveCC.Currency != "" {
					tCcy = liveCC.Currency
				}
				if liveCC.CPIIndex > 0 {
					cpi = liveCC.CPIIndex
				}
				sanc = liveCC.SanctionRisk
			}
		}
	}
	baseWage := city.MedianFormalWage
	if baseWage <= 0 {
		baseWage = 50_000
	}
	return MobilityQuoteTarget{
		TargetCityID:     city.EntityID,
		TargetCityDefID:  city.ID,
		TargetCountryID:  cEntID,
		TargetISO3:       strings.ToUpper(country.ISO3),
		Currency:         tCcy,
		FXRate:           targetFX,
		CPIIndex:         cpi,
		GDPPerCapitaUSD:  country.GDPPerCapitaUSD,
		Stability:        stab,
		SanctionRisk:     sanc,
		MedianFormalWage: baseWage,
		CostOfLivingMult: city.CostOfLivingMult,
		RentIndex:        city.RentIndex,
		MonthlyDepthUSD:  city.MonthlyDepthUSD,
	}
}

// EstimateCityMobilityQuote computes deterministic zero-RNG relocation costs, visa access, exit tax, and language fit.
func (e *Engine) EstimateCityMobilityQuote(state *kernel.WorldState, actorID kernel.EntityID, tgt MobilityQuoteTarget) CityMobilityQuote {
	q := CityMobilityQuote{
		COLMult:         tgt.CostOfLivingMult,
		MoveCostCcy:     tgt.Currency,
		VisaFeeCcy:      tgt.Currency,
		TotalUpfrontCcy: tgt.Currency,
		VisaStatus:      modern.VisaStatusVisaRequired,
		BestVisaKind:    modern.VisaSkilledWork,
	}
	if q.MoveCostCcy == "" {
		q.MoveCostCcy = kernel.ReserveCurrency
		q.VisaFeeCcy = kernel.ReserveCurrency
		q.TotalUpfrontCcy = kernel.ReserveCurrency
	}
	if state == nil {
		return q
	}
	redenom := state.RedenomFactor[tgt.Currency]
	if redenom <= 0 {
		redenom = 1.0
	}
	cpi := tgt.CPIIndex
	if cpi <= 0 {
		cpi = 1.0
	}
	scale := modern.NominalScale(cpi, redenom)
	baseWage := tgt.MedianFormalWage
	if baseWage <= 0 {
		baseWage = 50_000
	}
	mvCost := kernel.Amount(math.Round(0.50 * float64(baseWage) * scale))
	if mvCost < 100 {
		mvCost = 100
	}
	q.MoveCostLocal = mvCost

	actor := state.Entities.Get(actorID)
	if actor == nil {
		return q
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return q
	}

	var fromCC modern.CountryComponent
	var fromCity modern.CityComponent
	var fromCityDefID string
	if fCountryEnt := state.Entities.Get(pc.ResidenceCountryID); fCountryEnt != nil {
		fromCC, _, _ = kernel.GetComponent[modern.CountryComponent](fCountryEnt, e.Components, modern.CompCountry)
	}
	if fCityEnt := state.Entities.Get(pc.ResidenceCityID); fCityEnt != nil {
		fromCityDefID = fCityEnt.DefID
		fromCity, _, _ = kernel.GetComponent[modern.CityComponent](fCityEnt, e.Components, modern.CompCity)
	}
	// v1.4.0 Distance- and household-scaled relocation cost quote.
	var tLat float64
	var tTZ int
	if tCityEnt := state.Entities.Get(tgt.TargetCityID); tCityEnt != nil {
		if tc, okTC, _ := kernel.GetComponent[modern.CityComponent](tCityEnt, e.Components, modern.CompCity); okTC {
			tLat = tc.Latitude
			if tCtryEnt := state.Entities.Get(tc.CountryID); tCtryEnt != nil {
				if tcc, okTCC, _ := kernel.GetComponent[modern.CountryComponent](tCtryEnt, e.Components, modern.CompCountry); okTCC {
					tTZ = tcc.TZOffset
				}
			}
		}
	}
	isDom := tgt.TargetCountryID != 0 && tgt.TargetCountryID == pc.ResidenceCountryID
	distKm := modern.ApproxCityDistanceKm(fromCity.Latitude, fromCC.TZOffset, tLat, tTZ)
	fromWInTgt := modern.ConvertCurrencyFX(state, modern.ScaledNominalAmount(fromCity.MedianFormalWage, fromCC.CPIIndex, state.RedenomFactor[fromCC.Currency]), fromCC.Currency, tgt.Currency)
	toWTgt := kernel.Amount(math.Round(float64(baseWage) * scale))
	q.MoveCostLocal = modern.ComputeRelocationCostLocal(isDom, distKm, fromWInTgt, toWTgt, false, 0, false)
	fromCOL := fromCity.CostOfLivingMult
	if fromCOL <= 0 {
		fromCOL = 1.0
	}
	q.COLDeltaPct = math.Round((tgt.CostOfLivingMult/fromCOL - 1.0) * 100.0)

	q.HostLangID, q.HostLangFluency = modern.HostLanguageFluency(pc.LanguageFluencies, tgt.TargetISO3)

	citISO := resolveCountryISO3(state, e.Components, pc.CitizenshipCountryID)
	resISO := strings.ToUpper(fromCC.ISO3)

	if (tgt.TargetCityID != 0 && tgt.TargetCityID == pc.ResidenceCityID) ||
		(tgt.TargetCityDefID != "" && pc.ResidenceCityID != 0 && fromCityDefID == tgt.TargetCityDefID) {
		q.VisaStatus = modern.VisaStatusHome
		q.BestVisaKind = ""
		q.MoveCostLocal = 0
		return q
	}

	status, activeV, bloc := modern.EvaluateEntryAuthorization(pc, citISO, resISO, tgt.TargetISO3, tgt.SanctionRisk, state.Clock.Tick)
	q.VisaStatus = status
	q.BlocName = bloc
	if activeV != nil {
		q.BestVisaKind = activeV.Kind
	}

	mobProf := modern.CountryMobilityProfileForISO(tgt.TargetISO3, tgt.GDPPerCapitaUSD)
	if status == modern.VisaStatusVisaRequired {
		var fromStab float64
		if fCountryEnt := state.Entities.Get(pc.ResidenceCountryID); fCountryEnt != nil {
			fromStab = fCountryEnt.BaseStats["modern:stat:stability"]
		}
		eligAsylum, _, _, _ := modern.EligibleForAsylumPathwayAtTick(resISO, fromCityDefID, fromStab, fromCC.SanctionRisk, pc, state.Clock.Tick)
		if !eligAsylum && citISO != "" && citISO != resISO {
			if citEnt := state.Entities.Get(pc.CitizenshipCountryID); citEnt != nil {
				eligAsylum, _, _, _ = modern.EligibleForAsylumPathwayAtTick(citISO, "", citEnt.BaseStats["modern:stat:stability"], 0, pc, state.Clock.Tick)
			}
		}
		liquidUSD := modern.ComputeLiquidUSD(state, actor.ID)
		scaledTgtWage := modern.ScaledNominalAmount(baseWage, cpi, redenom)
		tgtWageUSD := kernel.Amount(math.Round(float64(scaledTgtWage) / max(tgt.FXRate, 0.0001)))
		dnvPol := modern.DigitalNomadPolicyForISO(tgt.TargetISO3, tgtWageUSD)
		carMob, hasCarMob, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
		isMNCTransferHub := false
		if hasCarMob && carMob.EmployerID != 0 && carMob.TenureMonths+carMob.CumulativeMNCMonths >= 18 && carMob.Rung >= 2 && carMob.Performance >= 68 {
			if empEnt := state.Entities.Get(carMob.EmployerID); empEnt != nil {
				if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](empEnt, e.Components, modern.CompFirm); hasF && fc.MNCGroupID != "" && fc.DistressStreak == 0 {
					for _, fp := range fc.MNCFootprintISO3s {
						if strings.EqualFold(fp, tgt.TargetISO3) {
							isMNCTransferHub = true
							break
						}
					}
				}
			}
		}
		hasSaaSBiz := false
		for _, ownEdge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			bEnt := state.Entities.Get(ownEdge.To)
			if bEnt == nil || !bEnt.Alive || bEnt.Kind != kernel.KindBusiness {
				continue
			}
			if bFC, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, e.Components, modern.CompFirm); okF && bFC.Archetype == modern.BizArchetypeSaaSDigital {
				hasSaaSBiz = true
				break
			}
		}
		usCPI := modern.USCPIIndex(state, e.Components)
		switch {
		case eligAsylum && tgt.Stability >= 45 && tgt.SanctionRisk < 0.70:
			q.BestVisaKind = modern.VisaAsylum
			q.VisaFeeLocal = 0
		case isMNCTransferHub:
			q.BestVisaKind = modern.VisaICT
			q.VisaFeeLocal = 0
		case dnvPol.Eligible && (hasSaaSBiz || (hasCarMob && (carMob.RemoteTier == modern.RemoteGlobal || carMob.RemoteTier == modern.RemoteRegional))):
			q.BestVisaKind = modern.VisaDigitalNomad
			q.VisaFeeLocal = modern.ScaleUSDReal2026ToLocal(dnvPol.VisaFeeUSD, usCPI, tgt.FXRate)
		case mobProf.GoldenVisaMinUSD > 0 && liquidUSD >= mobProf.GoldenVisaMinUSD+mobProf.GoldenVisaFeeUSD:
			q.BestVisaKind = modern.VisaInvestor
			q.VisaFeeLocal = modern.ScaleUSDReal2026ToLocal(mobProf.GoldenVisaFeeUSD, usCPI, tgt.FXRate)
		default:
			q.BestVisaKind = modern.VisaSkilledWork
			q.VisaFeeLocal = modern.ScaleUSDReal2026ToLocal(mobProf.SkilledVisaFeeUSD, usCPI, tgt.FXRate)
		}
	}

	// Exit Tax if crossing borders as current tax resident above ExitTaxThreshold (never on temporary student/WHV/short-stay hops) + Capital Control outflow levy.
	q.EstExitTaxCcy = fromCC.Currency
	if resISO != "" && tgt.TargetISO3 != resISO {
		tempHop := false
		if activeV != nil {
			switch activeV.Kind {
			case modern.VisaStudent, modern.VisaWorkingHoliday, modern.VisaShortStay:
				tempHop = true
			case modern.VisaDigitalNomad:
				if modern.DigitalNomadPolicyForISO(tgt.TargetISO3, 0).TaxExemptDNV {
					tempHop = true
				}
			}
		}
		isDepartingTaxResident := pc.TaxResidencyCountryID == 0 || pc.TaxResidencyCountryID == pc.ResidenceCountryID
		if !tempHop && isDepartingTaxResident && fromCC.ExitTaxThreshold > 0 {
			nwUSD := e.NetWorthUSD(actor.ID)
			if nwUSD > fromCC.ExitTaxThreshold {
				excessUSD := nwUSD - fromCC.ExitTaxThreshold
				if taxUSD, tErr := kernel.MulDiv(excessUSD, 1500, 10_000); tErr == nil && taxUSD > 0 {
					fromFX := state.Ledger.FXRates[fromCC.Currency]
					if fromFX <= 0 {
						fromFX = 1.0
					}
					q.EstExitTaxLocal = kernel.Amount(math.Round(float64(taxUSD) * fromFX))
				}
			}
		}
		if fromCC.CapitalControlRate > 0 {
			localBal := state.Ledger.Balance(actor.ID, fromCC.Currency)
			if localBal > 0 {
				if levy, lErr := kernel.MulDiv(localBal, int64(math.Round(fromCC.CapitalControlRate*10_000)), 10_000); lErr == nil && levy > 0 {
					q.EstExitTaxLocal += levy
				}
			}
		}
	}

	var exitInTarget kernel.Amount
	if q.EstExitTaxLocal > 0 {
		fromFX := state.Ledger.FXRates[fromCC.Currency]
		if fromFX <= 0 {
			fromFX = 1.0
		}
		tFX := tgt.FXRate
		if tFX <= 0 {
			tFX = 1.0
		}
		exitInTarget = kernel.Amount(math.Round((float64(q.EstExitTaxLocal) / fromFX) * tFX))
	}

	q.TotalUpfrontLocal = q.MoveCostLocal + q.VisaFeeLocal + exitInTarget
	q.CanAffordUpfront = canAffordWithAutoFX(state, actor.ID, tgt.Currency, fromCC.Currency, q.TotalUpfrontLocal, tgt.FXRate)

	canPayMove := canAffordWithAutoFX(state, actor.ID, tgt.Currency, fromCC.Currency, q.MoveCostLocal, tgt.FXRate)
	switch q.VisaStatus {
	case modern.VisaStatusDomestic, modern.VisaStatusFreeMove, modern.VisaStatusActiveVisa:
		if pc.LegalStatus == modern.LegalStatusIncarcerated {
			q.BlockReason = "cannot relocate while incarcerated"
		} else if modern.IsInFullTimeConscription(pc.Conscription) {
			q.BlockReason = "cannot relocate during compulsory military service"
		} else if canPayMove {
			q.EligibleNow = true
		} else {
			q.BlockReason = "insufficient funds for relocation"
		}
	case modern.VisaStatusSanctioned:
		q.BlockReason = fmt.Sprintf("entry restricted or re-entry ban active for %s", tgt.TargetISO3)
	default:
		q.BlockReason = fmt.Sprintf("requires valid visa or free-movement rights for %s", tgt.TargetISO3)
	}
	return q
}

func (e *Engine) formatVisaStatusText(lang string, st, bloc string, active *modern.VisaRecord) string {
	switch st {
	case modern.VisaStatusHome:
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.visa_status.home", nil))
	case modern.VisaStatusDomestic:
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.visa_status.domestic", nil))
	case modern.VisaStatusFreeMove:
		if bloc != "" && bloc != modern.VisaCitizen {
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.bloc."+bloc, nil))
		}
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.visa_status.free_move", nil))
	case modern.VisaStatusActiveVisa:
		if active != nil {
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.visa."+active.Kind, nil))
		}
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.visa_status.active_visa", nil))
	case modern.VisaStatusSanctioned:
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.visa_status.sanctioned_blocked", nil))
	default:
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.visa_status.visa_required", nil))
	}
}

func (e *Engine) formatLanguageName(lang, langID string) string {
	base := modern.BaseMacroLanguageID(langID)
	if strings.HasPrefix(langID, modern.LangLocalNational+":") {
		suffix := strings.TrimPrefix(langID, modern.LangLocalNational+":")
		tagKey := "modern.lang.tag." + strings.ToLower(strings.TrimSpace(suffix))
		if e != nil && e.Bundle != nil && e.Bundle.Catalog != nil {
			if _, ok := e.Bundle.Catalog.Bundles["en"][tagKey]; ok {
				return e.RenderTextRef(lang, kernel.NewTextRef(tagKey, nil))
			}
		}
		name := e.RenderTextRef(lang, kernel.NewTextRef("modern.lang."+base, nil))
		return fmt.Sprintf("%s (%s)", name, suffix)
	}
	return e.RenderTextRef(lang, kernel.NewTextRef("modern.lang."+base, nil))
}

// VisaStatusRow projects an active permit held by the player for the Mobility Modal and Inspect Drawer.
type VisaStatusRow struct {
	CountryISO3         string
	Kind                string
	KindText            string
	WorkRight           string
	ExpiresInMonths     int
	PendingAdjudication bool
}

// MobilityVisaPathwayDTO projects one selectable immigration/residency/citizenship pathway in the [V] modal.
type MobilityVisaPathwayDTO struct {
	CommandType    string
	Kind           string
	Name           string
	FeeUSD         kernel.Amount
	FeeText        string
	MinCapitalText string
	OddsText       string
	OddsVal        float64
	Eligible       bool
	BlockedReason  string
	AlreadyHeld    bool
	IsClosed       bool
}

// MobilityLanguageRow projects one macro-language proficiency and optional study course state.
type MobilityLanguageRow struct {
	LangID         string
	Name           string
	Fluency        float64
	CEFR           string
	FSIDifficulty  float64
	MonthlyGain    float64
	TuitionText    string
	IsNative       bool
	IsActiveCourse bool
	IsHostPrimary  bool
}

// MobilityOverviewDTO projects full v0.14.0 passport, residency clock, visa pathways, and language state.
type MobilityOverviewDTO struct {
	TargetISO3           string
	TargetName           string
	Currency             kernel.ResourceID
	Passports            []string
	TaxResidencyISO3     string
	TaxRegime            string
	TaxRegimeText        string
	ExpatFlatTaxRate     float64
	ExpatTaxMonthsLeft   int
	NomadBurnoutActive   bool
	MNCGroupName         string
	PresenceInTarget     int
	StayMonthsInTarget   int
	PRReqMonths          int
	NatReqMonths         int
	IsCitizen            bool
	IsSameOrBloc         bool
	DualAllowed          bool
	ClimateTPSActive     bool
	ClimateTPSMonthsLeft int
	ClimateTPSOriginISO3 string
	ActiveVisas          []VisaStatusRow
	Pathways             []MobilityVisaPathwayDTO
	ActiveCourseLangID   string
	ActiveCourseLangName string
	Languages            []MobilityLanguageRow
}

// QueryMobilityOverview builds the complete v0.14.0 Visas, Languages, Residency & Citizenship projection for [V] modal.
func (e *Engine) QueryMobilityOverview(lang, targetISO3 string) MobilityOverviewDTO {
	ru := lang == "ru"
	out := MobilityOverviewDTO{}
	ws := e.State
	if ws == nil || ws.ActiveActorID == 0 {
		return out
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return out
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok {
		return out
	}

	citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
	resISO := resolveCountryISO3(ws, e.Components, pc.ResidenceCountryID)
	out.Passports = modern.EffectiveCitizenships(pc, citISO)
	out.TaxResidencyISO3 = resolveCountryISO3(ws, e.Components, pc.TaxResidencyCountryID)
	out.NomadBurnoutActive = pc.NomadBurnoutActive
	if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
		if empEnt := ws.Entities.Get(car.EmployerID); empEnt != nil {
			if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](empEnt, e.Components, modern.CompFirm); hasF && fc.MNCGroupID != "" {
				out.MNCGroupName = e.RenderTextRef(lang, empEnt.NameRef)
			}
		}
	}
	taxRegime := modern.TaxRegimeWorldwide
	if avTax := modern.FindActiveVisa(pc.ActiveVisas, out.TaxResidencyISO3, ws.Clock.Tick); avTax != nil && avTax.ExpatTaxActiveUntil > ws.Clock.Tick {
		if strings.EqualFold(out.TaxResidencyISO3, "HRV") {
			taxRegime = modern.TaxRegimeExemptDNV
		} else {
			taxRegime = modern.TaxRegimeSpecialExpat
		}
		out.ExpatFlatTaxRate = avTax.ExpatFlatTaxRate
		out.ExpatTaxMonthsLeft = int(avTax.ExpatTaxActiveUntil - ws.Clock.Tick)
	} else if modern.IsTerritorialTaxISO(out.TaxResidencyISO3) {
		taxRegime = modern.TaxRegimeTerritorial
	} else if modern.HasCitizenship(pc, citISO, "USA") {
		taxRegime = modern.TaxRegimeCitizenship
	}
	out.TaxRegime = taxRegime
	out.TaxRegimeText = e.RenderTextRef(lang, kernel.NewTextRef("ui.mob.tax_regime."+taxRegime, nil))

	iso := strings.ToUpper(strings.TrimSpace(targetISO3))
	if iso == "" {
		iso = resISO
	}
	out.TargetISO3 = iso

	tCurrency := kernel.ReserveCurrency
	tFX := 1.0
	tGDP := 30_000.0
	var tSanc float64
	tName := iso

	// Resolve target country metadata from active entity or SimLOD cohort.
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil {
			continue
		}
		if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); hasCC && strings.EqualFold(cc.ISO3, iso) {
			tCurrency = cc.Currency
			tName = e.RenderTextRef(lang, cEnt.NameRef)
			if fx := ws.Ledger.FXRates[cc.Currency]; fx > 0 {
				tFX = fx
			}
			if cc.GDPPerCapitaUSD > 0 {
				tGDP = cc.GDPPerCapitaUSD
			}
			tSanc = cc.SanctionRisk
			break
		}
	}
	if tName == iso {
		if poolEnt := e.findSimLODPool(); poolEnt != nil {
			if comp, hasComp, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD); hasComp {
				for _, lc := range comp.Countries {
					if strings.EqualFold(lc.ISO3, iso) {
						if ru && lc.NameRU != "" {
							tName = lc.NameRU
						} else if lc.NameEN != "" {
							tName = lc.NameEN
						}
						if lc.CurrencyCode != "" {
							tCurrency = kernel.ResourceID(strings.ToLower(lc.CurrencyCode))
						}
						if lc.FXRate > 0 {
							tFX = lc.FXRate
						} else if lc.BaseFX > 0 {
							tFX = lc.BaseFX
						}
						if lc.GDPPerCapitaUSD > 0 {
							tGDP = lc.GDPPerCapitaUSD
						}
						break
					}
				}
			}
		}
	}

	mobProf := modern.CountryMobilityProfileForISO(iso, tGDP)
	out.TargetName = tName
	out.Currency = tCurrency
	out.PRReqMonths = mobProf.PRYears * 12
	out.NatReqMonths = mobProf.NaturalizationYears * 12
	out.DualAllowed = mobProf.DualCitizenshipAllowed
	if pc.ClimateTPSUntilTick > ws.Clock.Tick {
		out.ClimateTPSActive = true
		out.ClimateTPSMonthsLeft = int(pc.ClimateTPSUntilTick - ws.Clock.Tick)
		out.ClimateTPSOriginISO3 = pc.ClimateTPSOriginISO3
	}
	if pc.CountryStayMonths != nil {
		out.StayMonthsInTarget = pc.CountryStayMonths[iso]
	}
	for _, pISO := range pc.PresenceWindow {
		if strings.EqualFold(pISO, iso) {
			out.PresenceInTarget++
		}
	}
	hasCit := modern.HasCitizenship(pc, citISO, iso)
	hasBloc, _ := modern.SharesMobilityBloc(out.Passports, iso)
	out.IsCitizen = hasCit
	out.IsSameOrBloc = hasCit || hasBloc
	if hasCit {
		// UP-32: Citizens never have a PR or naturalization clock for a country where they already hold citizenship.
		out.PRReqMonths = 0
		out.NatReqMonths = 0
	}

	for _, v := range pc.ActiveVisas {
		if v.ExpiresAtTick > 0 && ws.Clock.Tick >= v.ExpiresAtTick {
			continue
		}
		expIn := 0
		if v.ExpiresAtTick > ws.Clock.Tick {
			expIn = int(v.ExpiresAtTick - ws.Clock.Tick)
		}
		out.ActiveVisas = append(out.ActiveVisas, VisaStatusRow{
			CountryISO3:         v.CountryISO3,
			Kind:                v.Kind,
			KindText:            e.RenderTextRef(lang, kernel.NewTextRef("modern.visa."+v.Kind, nil)),
			WorkRight:           v.WorkRight,
			ExpiresInMonths:     expIn,
			PendingAdjudication: v.PendingAdjudication,
		})
	}

	usCPI := modern.USCPIIndex(ws, e.Components)
	// Build selectable pathway rows evaluated via real Plan() or lightweight check.
	buildPath := func(cmdType, kind, name string, feeUSD, minCapUSD kernel.Amount, alreadyHeld, closed bool) MobilityVisaPathwayDTO {
		row := MobilityVisaPathwayDTO{
			CommandType: cmdType,
			Kind:        kind,
			Name:        name,
			FeeUSD:      feeUSD,
			FeeText:     e.FormatDisplayMoney(0, tCurrency),
			AlreadyHeld: alreadyHeld,
			IsClosed:    closed,
		}
		if feeUSD > 0 {
			localFee := modern.ScaleUSDReal2026ToLocal(feeUSD, usCPI, tFX)
			row.FeeText = e.FormatDisplayMoney(localFee, tCurrency)
		}
		if minCapUSD > 0 {
			localCap := modern.ScaleUSDReal2026ToLocal(minCapUSD, usCPI, tFX)
			row.MinCapitalText = e.FormatDisplayMoney(localCap, tCurrency)
		}
		var raw []byte
		if cmdType == CmdApplyNaturalization {
			raw, _ = MarshalPayload(ApplyNaturalizationPayload{TargetISO3: iso})
		} else {
			raw, _ = MarshalPayload(ApplyVisaPayload{TargetISO3: iso, Kind: kind})
		}
		prev := e.Preview(lang, kernel.CommandEnvelope{Type: cmdType, Payload: raw})
		row.Eligible = prev.Valid
		if prev.Valid {
			pct := 100
			if prev.Odds != nil && !prev.Odds.Deterministic {
				pct = int(math.Round(prev.Odds.FinalOdds * 100))
				row.OddsVal = prev.Odds.FinalOdds
			} else {
				row.OddsVal = 1.0
			}
			row.OddsText = fmt.Sprintf("%d%%", pct)
		} else {
			row.BlockedReason = prev.ErrorText
			row.OddsText = prev.BadgeText
		}
		return row
	}

	av := modern.FindActiveVisa(pc.ActiveVisas, iso, ws.Clock.Tick)
	_ = tSanc
	dnvPol := modern.DigitalNomadPolicyForISO(iso, kernel.Amount(math.Round(tGDP/12.0*100.0)))
	if !hasCit {
		out.Pathways = []MobilityVisaPathwayDTO{
			buildPath(CmdApplyVisa, modern.VisaSkilledWork, e.RenderTextRef(lang, kernel.NewTextRef("modern.visa.skilled_work", nil)), mobProf.SkilledVisaFeeUSD, 0, av != nil && av.Kind == modern.VisaSkilledWork, false),
			buildPath(CmdApplyVisa, modern.VisaWorkingHoliday, e.RenderTextRef(lang, kernel.NewTextRef("modern.visa.working_holiday", nil)), 35_000, 0, av != nil && av.Kind == modern.VisaWorkingHoliday, false),
			buildPath(CmdApplyVisa, modern.VisaSpouseFamily, e.RenderTextRef(lang, kernel.NewTextRef("modern.visa.spouse_family", nil)), 90_000, 0, av != nil && av.Kind == modern.VisaSpouseFamily, false),
			buildPath(CmdApplyVisa, modern.VisaDigitalNomad, e.RenderTextRef(lang, kernel.NewTextRef("modern.visa.digital_nomad", nil)), dnvPol.VisaFeeUSD, dnvPol.MinSavingsUSD, av != nil && av.Kind == modern.VisaDigitalNomad, !dnvPol.Eligible),
			buildPath(CmdApplyVisa, modern.VisaInvestor, e.RenderTextRef(lang, kernel.NewTextRef("modern.visa.investor", nil)), mobProf.GoldenVisaFeeUSD, mobProf.GoldenVisaMinUSD, av != nil && av.Kind == modern.VisaInvestor, mobProf.GoldenVisaMinUSD == 0),
			buildPath(CmdApplyVisa, modern.VisaPermanentRes, e.RenderTextRef(lang, kernel.NewTextRef("modern.visa.permanent_res", nil)), mobProf.PRFeeUSD, 0, av != nil && av.Kind == modern.VisaPermanentRes, false),
			buildPath(CmdApplyNaturalization, modern.VisaCitizen, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.apply_naturalization", nil)), mobProf.NaturalizationFeeUSD, 0, hasCit, false),
			buildPath(CmdApplyVisa, modern.VisaAsylum, e.RenderTextRef(lang, kernel.NewTextRef("modern.visa.asylum", nil)), 0, 0, av != nil && av.Kind == modern.VisaAsylum, false),
		}
	}

	// Build language rows deterministically prioritized with target primary languages first.
	var resCC modern.CountryComponent
	var resCity modern.CityComponent
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		resCC, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
	}
	if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
		resCity, _, _ = kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity)
	}
	resRedenom := ws.RedenomFactor[resCC.Currency]
	if resRedenom <= 0 {
		resRedenom = 1.0
	}
	scaledWage := modern.ScaledNominalAmount(resCity.MedianFormalWage, resCC.CPIIndex, resRedenom)
	tuitionLocal, _ := kernel.MulDiv(scaledWage, 800, 10_000)
	if tuitionLocal < 100 {
		tuitionLocal = 100
	}
	tuitionTxt := e.FormatDisplayMoney(tuitionLocal, resCC.Currency)

	out.ActiveCourseLangID = pc.ActiveLanguageCourse
	if pc.ActiveLanguageCourse != "" {
		out.ActiveCourseLangName = e.formatLanguageName(lang, pc.ActiveLanguageCourse)
	}

	targetPrim := modern.CountryLanguageProfileForISO(iso).PrimaryLangs
	langList := modern.LearnableLanguagesForTarget(iso)
	// Also append any other native/learned local_national languages on pc cleanly in sorted order.
	seen := make(map[string]bool, len(langList)+4)
	for _, l := range langList {
		seen[l] = true
	}
	if len(pc.LanguageFluencies) > 0 {
		extra := make([]string, 0, len(pc.LanguageFluencies))
		for k := range pc.LanguageFluencies {
			if !seen[k] {
				extra = append(extra, k)
			}
		}
		slices.Sort(extra)
		langList = append(langList, extra...)
	}
	for _, lid := range langList {
		score := pc.LanguageFluencies[lid]
		meta := modern.MacroLanguageMetaFor(lid)
		isHost := false
		for _, tl := range targetPrim {
			if modern.LanguagesMatch(tl, lid) {
				isHost = true
				break
			}
		}
		out.Languages = append(out.Languages, MobilityLanguageRow{
			LangID:         lid,
			Name:           e.formatLanguageName(lang, lid),
			Fluency:        score,
			CEFR:           modern.CEFRBand(score),
			FSIDifficulty:  meta.FSIDifficulty,
			MonthlyGain:    modern.LanguageCourseMonthlyGain(lid, pc.LanguageFluencies, pc.Innate.Normalized().Intellect),
			TuitionText:    tuitionTxt,
			IsNative:       score >= 95.0,
			IsActiveCourse: lid == pc.ActiveLanguageCourse,
			IsHostPrimary:  isHost,
		})
	}
	return out
}
