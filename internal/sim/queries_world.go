package sim

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

func (e *Engine) QueryWorld(lang string) WorldView {
	ws := e.State
	var curCityID kernel.EntityID
	var curCountryID kernel.EntityID
	var actorMNCFootprint []string
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			curCityID = pc.ResidenceCityID
			curCountryID = pc.ResidenceCountryID
		}
		if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okC && car.EmployerID != 0 {
			if empEnt := ws.Entities.Get(car.EmployerID); empEnt != nil {
				if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](empEnt, e.Components, modern.CompFirm); hasF && fc.MNCGroupID != "" {
					actorMNCFootprint = slices.Clone(fc.MNCFootprintISO3s)
				}
			}
		}
		if len(actorMNCFootprint) == 0 {
			for _, ownEdge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
				if bEnt := ws.Entities.Get(ownEdge.To); bEnt != nil && bEnt.Alive && bEnt.Kind == kernel.KindBusiness {
					if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, e.Components, modern.CompFirm); hasF && fc.MNCGroupID != "" {
						actorMNCFootprint = slices.Clone(fc.MNCFootprintISO3s)
						break
					}
				}
			}
		}
	}

	countries := make([]CountryRow, 0, 6)
	isoByCountry := make(map[kernel.EntityID]string, 6)
	ccyByCountry := make(map[kernel.EntityID]kernel.ResourceID, 6)
	cpiByCountry := make(map[kernel.EntityID]float64, 6)
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		cc, ok, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
		if !ok {
			continue
		}
		isoByCountry[cid] = cc.ISO3
		ccyByCountry[cid] = cc.Currency
		cpiByCountry[cid] = cc.CPIIndex
		coalition := cc.RulingCoalition
		if coalition == "" {
			coalition = modern.CoalitionCentrist
		}
		cProf := modern.EffectiveCountryCivic(*cc)
		countries = append(countries, CountryRow{
			CountryID:          cid,
			ISO3:               cc.ISO3,
			Name:               e.RenderTextRef(lang, cEnt.NameRef),
			Currency:           cc.Currency,
			Symbol:             e.currencySymbol(cc.Currency),
			GDPGrowth:          cEnt.BaseStats["modern:stat:gdp_growth"],
			Inflation:          cEnt.BaseStats["modern:stat:inflation"],
			PolicyRate:         cEnt.BaseStats["modern:stat:policy_rate"],
			Unemployment:       cEnt.BaseStats["modern:stat:unemployment"],
			FXRate:             ws.Ledger.FXRates[cc.Currency],
			Epoch:              ws.CurrencyEpoch[cc.Currency],
			RulingCoalition:    coalition,
			CoalitionText:      e.RenderTextRef(lang, kernel.NewTextRef("modern.coalition."+coalition, nil)),
			CivicTrack:         cProf.CivicTrack,
			CivicTrackText:     e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.track."+cProf.CivicTrack, nil)),
			NextElectionTick:   cc.NextElectionTick,
			CapitalControlRate: cc.CapitalControlRate,
			IncomeTaxRate:      cc.IncomeTaxRate,
			CapGainsTaxRate:    cc.CapGainsTaxRate,
			DebtToGDP:          cc.DebtToGDP,
			SovereignRating:    cc.SovereignRating,
			SanctionCount:      len(ws.Graph.Incoming(cid, kernel.RelSanctions)),
			TradePactCount:     len(ws.Graph.Incoming(cid, kernel.RelTradePact)),
			TariffCount:        len(ws.Graph.Incoming(cid, kernel.RelTariffs)),
		})
	}

	cities := make([]CityRow, 0, 8)
	for _, cityID := range ws.Entities.ByKind(kernel.KindCity) {
		ent := ws.Entities.Get(cityID)
		ci, ok, _ := kernel.GetComponent[modern.CityComponent](ent, e.Components, modern.CompCity)
		if !ok {
			continue
		}
		ccy := ccyByCountry[ci.CountryID]
		cpi := cpiByCountry[ci.CountryID]
		if cpi == 0 {
			cpi = 1.0
		}
		lat, lon, hasLatLon := e.cityLatLonByDefID(ent.DefID)
		distKm, distText := e.formatDistanceFromActor(lang, ent.DefID, lat, lon, hasLatLon)
		var q CityMobilityQuote
		if tgt, okT := mobilityTargetFromEntity(ws, e.Components, cityID); okT {
			q = e.EstimateCityMobilityQuote(ws, ws.ActiveActorID, tgt)
		} else {
			q = CityMobilityQuote{COLMult: ci.CostOfLivingMult, MoveCostCcy: ccy, VisaFeeCcy: ccy, TotalUpfrontCcy: ccy, VisaStatus: modern.VisaStatusVisaRequired}
		}
		var activeVisa *modern.VisaRecord
		if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
			if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okP {
				activeVisa = modern.FindActiveVisa(pc.ActiveVisas, isoByCountry[ci.CountryID], ws.Clock.Tick)
			}
		}
		visaFeeTxt := e.FormatDisplayMoney(0, q.VisaFeeCcy)
		if q.VisaFeeLocal > 0 {
			visaFeeTxt = e.FormatDisplayMoney(q.VisaFeeLocal, q.VisaFeeCcy)
		}
		exitTaxTxt := e.FormatDisplayMoney(0, ccy)
		if q.EstExitTaxLocal > 0 {
			exitTaxTxt = e.FormatDisplayMoney(q.EstExitTaxLocal, q.EstExitTaxCcy)
		}
		bestVisaTxt := ""
		if q.BestVisaKind != "" {
			bestVisaTxt = e.RenderTextRef(lang, kernel.NewTextRef("modern.visa."+q.BestVisaKind, nil))
		}
		cityISO := isoByCountry[ci.CountryID]
		isMNCHub := false
		if ci.CountryID != curCountryID && len(actorMNCFootprint) > 0 {
			for _, fp := range actorMNCFootprint {
				if strings.EqualFold(fp, cityISO) {
					isMNCHub = true
					break
				}
			}
		}
		var canReqICT bool
		var ictBlockReason string
		if ws.ActiveActorID != 0 && curCountryID != 0 && ci.CountryID != curCountryID {
			if rawICT, mErr := MarshalPayload(RequestICTPayload{TargetCityID: cityID}); mErr == nil {
				prevICT := e.previewInternal(lang, kernel.CommandEnvelope{Type: CmdRequestICT, Payload: rawICT}, true)
				canReqICT = prevICT.Valid
				ictBlockReason = prevICT.ErrorText
			}
		}
		activeDisKind := ""
		activeDisMonths := 0
		if ci.ActiveDisasterKind != "" && ci.ActiveDisasterUntilTick > ws.Clock.Tick {
			activeDisKind = ci.ActiveDisasterKind
			activeDisMonths = int(ci.ActiveDisasterUntilTick - ws.Clock.Tick)
		}
		cities = append(cities, CityRow{
			CityID:                   cityID,
			DefID:                    ent.DefID,
			Name:                     e.RenderTextRef(lang, ent.NameRef),
			CountryISO3:              cityISO,
			Currency:                 ccy,
			Symbol:                   e.currencySymbol(ccy),
			Population:               ci.Population,
			MedianWage:               modern.ScaledNominalAmount(ci.MedianFormalWage, cpi, ws.RedenomFactor[ccy]),
			COLMult:                  ci.CostOfLivingMult,
			COLDeltaPct:              q.COLDeltaPct,
			PropertyIndex:            ci.PropertyIndex,
			RentIndex:                ci.RentIndex,
			IsCurrent:                cityID == curCityID,
			DistanceKm:               distKm,
			DistanceText:             distText,
			MoveCostLocal:            q.MoveCostLocal,
			MoveCostText:             e.FormatDisplayMoney(q.MoveCostLocal, q.MoveCostCcy),
			VisaFeeLocal:             q.VisaFeeLocal,
			VisaFeeText:              visaFeeTxt,
			EstExitTaxLocal:          q.EstExitTaxLocal,
			EstExitTaxCcy:            q.EstExitTaxCcy,
			EstExitTaxText:           exitTaxTxt,
			TotalUpfrontLocal:        q.TotalUpfrontLocal,
			TotalUpfrontText:         e.FormatDisplayMoney(q.TotalUpfrontLocal, q.TotalUpfrontCcy),
			VisaStatus:               q.VisaStatus,
			VisaStatusText:           e.formatVisaStatusText(lang, q.VisaStatus, q.BlocName, activeVisa),
			BlocName:                 q.BlocName,
			BestVisaKind:             q.BestVisaKind,
			BestVisaText:             bestVisaTxt,
			HostLangID:               q.HostLangID,
			HostLangName:             e.formatLanguageName(lang, q.HostLangID),
			HostLangFluency:          q.HostLangFluency,
			HostLangCEFR:             modern.CEFRBand(q.HostLangFluency),
			CanAffordUpfront:         q.CanAffordUpfront,
			EligibleNow:              q.EligibleNow,
			BlockReason:              e.FormatCommandErrorText(lang, q.BlockReason),
			IsMNCHub:                 isMNCHub,
			CanRequestICT:            canReqICT,
			ICTBlockReason:           ictBlockReason,
			ForeignStampDutyPct:      e.cityForeignStampPct(ws, cityISO),
			NonResidentMaxLTVPct:     e.cityForeignMaxLTV(ws, cityISO),
			GoldenVisaREEligible:     modern.CountryMobilityProfileForISO(cityISO, 45_000).GoldenVisaAllowRealEstate,
			SeismicAnnualProb:        ci.SeismicAnnualProb,
			CycloneAnnualProb:        ci.CycloneAnnualProb,
			FloodAnnualProb:          ci.FloodAnnualProb,
			DroughtHeatAnnualProb:    ci.DroughtHeatAnnualProb,
			CoastalTsunamiRisk:       ci.CoastalTsunamiRisk,
			BuildingCodeResilience:   ci.BuildingCodeResilience,
			ActiveDisasterKind:       activeDisKind,
			ActiveDisasterMonthsLeft: activeDisMonths,
		})
	}
	worldChron := make([]ChronicleRow, 0, 24)
	for i := len(ws.Chronicle) - 1; i >= 0 && len(worldChron) < 24; i-- {
		entry := ws.Chronicle[i]
		if !isWorldNewsEntry(entry) {
			continue
		}
		cause := ""
		if entry.Cause != nil {
			cause = e.RenderTextRefAtTick(lang, *entry.Cause, entry.Tick)
		}
		worldChron = append(worldChron, ChronicleRow{
			Tick:     entry.Tick,
			Date:     ws.Clock.FormatLang(entry.Tick, lang),
			Category: entry.Category,
			Text:     e.RenderTextRefAtTick(lang, entry.Text, entry.Tick),
			Cause:    cause,
		})
	}
	var activeShocks []ActiveShockRow
	var creditSpreadAdd float64
	if _, mr, okMR := modern.FindMacroRegime(ws, e.Components); okMR {
		creditSpreadAdd = mr.CreditSpreadAdd
		for _, sh := range mr.ActiveShocks {
			if sh.EndTick <= ws.Clock.Tick {
				continue
			}
			rem := int(sh.EndTick - ws.Clock.Tick)
			if rem < 1 {
				rem = 1
			}
			activeShocks = append(activeShocks, ActiveShockRow{
				Kind:            sh.Kind,
				Title:           e.RenderTextRef(lang, kernel.NewTextRef("modern.macro_shock."+sh.Kind, nil)),
				RemainingMonths: rem,
				Severity:        sh.Severity,
				Global:          len(sh.AffectedCountries) == 0,
				CountryISO3:     isoByCountry[sh.OriginCountryID],
			})
		}
	}
	return WorldView{
		Countries:       countries,
		Cities:          cities,
		WorldChronicle:  worldChron,
		ActiveShocks:    activeShocks,
		CreditSpreadAdd: creditSpreadAdd,
	}
}

func capitalizeFirstRune(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError && size == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

func (e *Engine) resolveDisplayNationality(lang string, ws *kernel.WorldState, pc modern.PersonComponent) string {
	nat := pc.NationalityEN
	if lang != "ru" {
		return nat
	}
	if pc.NationalityRU != "" {
		nat = pc.NationalityRU
	}
	if pc.GenderIdentity == modern.GenderNonBinary {
		citISO := e.countryISO3For(ws, pc.CitizenshipCountryID, pc.ResidenceCountryID)
		if citISO != "" {
			_, ruNB := statsdb.ResolveNationalityForGender(citISO, pc.GenderIdentity)
			if !strings.HasPrefix(ruNB, "Человек (") && ruNB != "Житель" {
				return ruNB
			}
			cID := pc.CitizenshipCountryID
			if cID == 0 {
				cID = pc.ResidenceCountryID
			}
			if cEnt := ws.Entities.Get(cID); cEnt != nil && e.Bundle != nil && e.Bundle.Catalog != nil {
				ctName := e.RenderTextRef("ru", cEnt.NameRef)
				if ctName != "" {
					lexKey := "iso3:" + strings.ToUpper(citISO)
					genCt := e.Bundle.Catalog.InflectText("ru", ctName, i18n.CaseGen, i18n.GenderUnknown, i18n.ClassCountry, lexKey, "", false)
					prep := e.Bundle.Catalog.AgreePreposition("ru", "из", genCt, lexKey, ctName)
					return capitalizeFirstRune(prep)
				}
			}
			if ruNB != "" {
				return ruNB
			}
		}
	}
	return nat
}

// QueryTravelCatalog returns deterministically sorted countries with tourist-visa requirement and base local pricing.
type EthnicityOptionRow struct {
	EthnicityID string
	Label       string
	WeightBps   int
}

// QueryCountryEthnicities returns deterministic sorted ethnicity options for cityDefID / iso3.
func QueryCountryEthnicities(lang, iso3, cityDefID string) []EthnicityOptionRow {
	weights, ok := statsdb.CityEthnicityWeights(cityDefID)
	if !ok || len(weights) == 0 {
		weights, ok = statsdb.CountryEthnicityWeights(iso3)
	}
	if !ok || len(weights) == 0 {
		return nil
	}
	sorted := make([]statsdb.EthnicityWeight, len(weights))
	copy(sorted, weights)
	slices.SortFunc(sorted, func(a, b statsdb.EthnicityWeight) int {
		if a.WeightBPS != b.WeightBPS {
			return cmp.Compare(b.WeightBPS, a.WeightBPS)
		}
		return strings.Compare(a.EthnicityID, b.EthnicityID)
	})
	rows := make([]EthnicityOptionRow, 0, len(sorted))
	for _, w := range sorted {
		label := w.EthnicityID
		if spec, found := statsdb.LookupEthnicity(w.EthnicityID); found {
			if lang == "ru" && spec.LabelRU != "" {
				label = spec.LabelRU
			} else if spec.LabelEN != "" {
				label = spec.LabelEN
			}
		}
		rows = append(rows, EthnicityOptionRow{
			EthnicityID: w.EthnicityID,
			Label:       label,
			WeightBps:   w.WeightBPS,
		})
	}
	return rows
}
