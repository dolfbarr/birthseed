package sim

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
)

func (e *Engine) QueryItems(lang string) ItemsView {
	ws := e.State
	ru := lang == "ru"
	v := ItemsView{CashSymbol: "$", CashCurrency: kernel.ReserveCurrency}
	if ws.ActiveActorID == 0 {
		return v
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	var pc modern.PersonComponent
	var hasPC bool
	var city modern.CityComponent
	var hasCity bool
	var cc modern.CountryComponent
	var hasCC bool
	var carPtr *modern.CareerComponent
	if pComp, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		pc = pComp
		hasPC = true
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			city, hasCity, _ = kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
		}
		if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
			if cty, okC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okC {
				cc = cty
				hasCC = true
				v.CashCurrency = cc.Currency
				v.CashSymbol = e.currencySymbol(cc.Currency)
				v.CashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)
			}
		}
	}
	if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
		carPtr = &car
	}
	nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)
	v.HomeQuote = e.EstimateCityHomeQuote(lang)

	var cityPtr *modern.CityComponent
	var ccPtr *modern.CountryComponent
	if hasCity {
		cityPtr = &city
	}
	if hasCC {
		ccPtr = &cc
	}
	perMo := "/mo"
	if ru {
		perMo = "/мес."
	}

	ownedDefSet := make(map[string]bool)
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive {
			continue
		}
		switch ent.Kind {
		case kernel.KindItem:
			ic, ok, _ := kernel.GetComponent[modern.ItemComponent](ent, e.Components, modern.CompItem)
			if !ok {
				continue
			}
			def := kernel.ItemDef{ID: ic.DefID, NameKey: ent.NameRef.Key, Liquidity: ic.Liquidity, UpkeepPerMonth: ic.UpkeepMonthly}
			var hasDef bool
			if e.Bundle != nil {
				if d, exists := e.Bundle.Items[ic.DefID]; exists {
					def = d
					hasDef = true
				}
			}
			surface := ic.Surface
			if surface == "" && hasDef {
				surface = string(def.EffectiveSurface())
			}
			if surface == "" {
				surface = string(kernel.SurfaceStore)
			}
			if surface == string(kernel.SurfaceSubscription) {
				if ic.SubscriptionActive {
					v.ActivePlansCount++
					upLoc := ic.UpkeepMonthly
					if hasDef && ccPtr != nil {
						_, dyn := modern.ComputeItemPricing(ws, e.Components, cityPtr, ccPtr, carPtr, def, nwUSD)
						if dyn > 0 {
							upLoc = dyn
						}
					}
					v.ActivePlansMonthlyLocal += modern.ConvertCurrencyFX(ws, upLoc, ic.Currency, v.CashCurrency)
				}
				continue
			}
			if surface != string(kernel.SurfaceStore) {
				continue
			}
			ownedDefSet[ic.DefID] = true
			upkeep := ""
			if ic.UpkeepMonthly > 0 {
				upLoc := ic.UpkeepMonthly
				if hasDef && ccPtr != nil {
					_, dyn := modern.ComputeItemPricing(ws, e.Components, cityPtr, ccPtr, carPtr, def, nwUSD)
					if dyn > 0 {
						upLoc = dyn
					}
				}
				upkeep = e.FormatDisplayMoney(upLoc, v.CashCurrency) + perMo
			}
			icCopy := ic
			icCopy.Surface = surface
			resale := modern.EstimateItemResaleValue(icCopy, ws.Clock.Tick)
			var depPct, appPct float64
			if ic.PurchasePrice > 0 && ic.Liquidity > 0 {
				fullBase := float64(ic.PurchasePrice) * ic.Liquidity
				if fullBase > 0 {
					if ic.AppreciationPerMonth > 0 && float64(resale) > fullBase {
						appPct = (float64(resale) / fullBase) - 1.0
					} else {
						depPct = math.Max(0, 1.0-(float64(resale)/fullBase))
					}
				}
			}
			originName := ic.HeirloomOriginNameEN
			if ru && ic.HeirloomOriginNameRU != "" {
				originName = ic.HeirloomOriginNameRU
			}
			v.OwnedItems = append(v.OwnedItems, OwnedItemRow{
				EntityID:             ent.ID,
				DefID:                ic.DefID,
				Name:                 e.RenderTextRef(lang, ent.NameRef),
				CategoryText:         formatItemCategoryLabel(def.Category, ru),
				Surface:              surface,
				StoreAisle:           def.StoreAisle,
				Slot:                 def.Slot,
				PriceText:            e.FormatDisplayMoney(ic.PurchasePrice, ic.Currency),
				ResaleLocal:          resale,
				ResaleText:           e.FormatDisplayMoney(resale, ic.Currency),
				DepreciationPct:      depPct,
				AppreciationPerMonth: ic.AppreciationPerMonth,
				AppreciationPct:      appPct,
				UpkeepText:           upkeep,
				BonusesText:          formatItemBonusesText(def, ru),
				UpkeepLapsed:         ic.UpkeepLapsed,
				SubscribedMonths:     ic.SubscribedMonths,
				IsHeirloom:           ic.IsHeirloom,
				HeirloomOriginName:   originName,
				HeirloomGenCount:     ic.HeirloomGenCount,
			})
		case kernel.KindProperty:
			prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](ent, e.Components, modern.CompProperty)
			if !ok {
				continue
			}
			cityName := ""
			ctryISO := ""
			ctryName := ""
			var propCountryID kernel.EntityID
			propIdx := 1.0
			if cEnt := ws.Entities.Get(prop.CityID); cEnt != nil {
				cityName = e.RenderTextRef(lang, cEnt.NameRef)
				if ciComp, hasCI, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); hasCI {
					propCountryID = ciComp.CountryID
					if ciComp.PropertyIndex > 0 {
						propIdx = ciComp.PropertyIndex
					}
					if ctEnt := ws.Entities.Get(ciComp.CountryID); ctEnt != nil {
						ctryName = e.RenderTextRef(lang, ctEnt.NameRef)
						if pcc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); hasCC {
							ctryISO = pcc.ISO3
						}
					}
				}
			}
			modern.NormalizePropertyDefaults(&prop, propIdx)
			isCRE := modern.IsCommercialPropertyClass(prop.PropertyClass)
			var areaSqm float64
			switch {
			case isCRE:
				areaSqm = float64(modern.LookupCommercialSpec(prop.PropertyClass, prop.PropertyTier).FloorAreaSqm)
			case modern.IsMultifamilyPropertyClass(prop.PropertyClass):
				areaSqm = float64(modern.LookupMultifamilySpec(prop.PropertyTier).FloorAreaSqm)
			case modern.IsLandAgriPropertyClass(prop.PropertyClass):
				areaSqm = float64(modern.LookupLandAgriSpec(prop.PropertyTier).FloorAreaSqm)
			default:
				rs := modern.LookupResidentialTier(prop.PropertyTier)
				areaSqm = math.Round(rs.BaseAreaSqm * clampFloat(propIdx, 0.8, 1.3))
			}
			var loanRem kernel.Amount
			loanID := prop.LoanEntityID
			if loanID != 0 {
				if lEnt := ws.Entities.Get(loanID); lEnt != nil && lEnt.Alive {
					if lc, hasL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, e.Components, modern.CompLoan); hasL {
						loanRem = lc.RemainingPrincipal
					}
				}
			}
			loanRemTxt := ""
			if loanRem > 0 {
				loanRemTxt = e.FormatDisplayMoney(loanRem, prop.Currency)
			}
			bizName := ""
			if prop.OccupiedByBusinessID != 0 {
				if bEnt := ws.Entities.Get(prop.OccupiedByBusinessID); bEnt != nil {
					bizName = e.RenderTextRef(lang, bEnt.NameRef)
				}
			}
			coOwnerName := ""
			if prop.CoOwnerID != 0 {
				if coEnt := ws.Entities.Get(prop.CoOwnerID); coEnt != nil && coEnt.Alive {
					coOwnerName = e.RenderTextRef(lang, coEnt.NameRef)
				}
			}
			renoMonthsLeft := 0
			if prop.PendingRenovationLevel > 0 && prop.RenovationLockUntil > ws.Clock.Tick {
				renoMonthsLeft = int(prop.RenovationLockUntil - ws.Clock.Tick)
			}
			gvAsset := false
			for _, vr := range pc.ActiveVisas {
				if vr.LockedAssetID == ent.ID && (vr.Kind == modern.VisaInvestor || vr.Kind == modern.VisaPermanentRes) {
					gvAsset = true
					break
				}
			}
			tierLabel := propertyTierLabel(lang, prop.PropertyClass, prop.PropertyTier)
			useMode := modern.NormalizePropertyUseMode(prop)
			ownerSharePct := float64(modern.PropertyOwnerShareBps(prop)) / 100.0
			v.OwnedProperties = append(v.OwnedProperties, PropertyRow{
				EntityID:               ent.ID,
				Name:                   e.RenderTextRef(lang, ent.NameRef),
				CityName:               cityName,
				CountryISO3:            ctryISO,
				CountryName:            ctryName,
				IsForeign:              propCountryID != 0 && propCountryID != pc.ResidenceCountryID,
				ValueText:              e.FormatDisplayMoney(prop.CurrentValue, prop.Currency),
				FloorAreaText:          i18n.FormatArea(areaSqm, e.MeasurementUnits(), lang),
				IsPrimary:              prop.IsPrimary,
				UseMode:                useMode,
				UseModeText:            propertyUseModeLabel(lang, useMode),
				ManagedByAgency:        prop.ManagedByAgency,
				PropertyClass:          prop.PropertyClass,
				PropertyClassText:      propertyClassLabel(lang, prop.PropertyClass),
				PropertyTier:           prop.PropertyTier,
				PropertyTierText:       tierLabel,
				IsCommercial:           isCRE,
				Condition:              prop.Condition,
				RenovationLevel:        prop.RenovationLevel,
				PendingRenovationLevel: prop.PendingRenovationLevel,
				RenovationMonthsLeft:   renoMonthsLeft,
				RentAskMult:            prop.RentAskMult,
				VacantMonths:           prop.VacantMonths,
				TenantEvictionActive:   prop.TenantEvictionActive,
				DistressedPurchase:     prop.DistressedPurchase,
				RezonedBonusPct:        int(prop.RezonedBonusBps / 100),
				CoOwnerID:              prop.CoOwnerID,
				CoOwnerName:            coOwnerName,
				CoOwnerSharePct:        ownerSharePct,
				JointMortgage:          prop.JointMortgage,
				TotalUnits:             prop.TotalUnits,
				OccupiedUnits:          prop.OccupiedUnits,
				GoldenVisaAsset:        gvAsset,
				OccupiedByBusinessID:   prop.OccupiedByBusinessID,
				OccupiedByBizName:      bizName,
				LoanEntityID:           loanID,
				LoanRemainingLocal:     loanRem,
				LoanRemainingText:      loanRemTxt,
				CapacityHeadcount:      prop.CapacityHeadcount,
				Currency:               prop.Currency,
			})
		default:
		}
	}

	v.ActivePlansMonthlyText = e.FormatDisplayMoney(v.ActivePlansMonthlyLocal, v.CashCurrency)

	if e.Bundle != nil {
		var ids []string
		for id, def := range e.Bundle.Items {
			if def.FeatureGate != "" {
				continue
			}
			if def.EffectiveSurface() == kernel.SurfaceStore {
				ids = append(ids, id)
			}
		}
		slices.SortFunc(ids, func(a, b string) int {
			da, db := e.Bundle.Items[a], e.Bundle.Items[b]
			if oa, ob := storeAisleOrder(da.StoreAisle), storeAisleOrder(db.StoreAisle); oa != ob {
				if oa < ob {
					return -1
				}
				return 1
			}
			if da.BasePrice != db.BasePrice {
				if da.BasePrice < db.BasePrice {
					return -1
				}
				return 1
			}
			return strings.Compare(a, b)
		})
		var storeCtyID kernel.EntityID
		if cityPtr != nil {
			storeCtyID = cityPtr.CountryID
		} else if hasPC {
			storeCtyID = pc.ResidenceCountryID
		}
		_, _, tradeWar := macroCreditHooks(ws, e.Components, storeCtyID)
		for _, id := range ids {
			def := e.Bundle.Items[id]
			elig := itemEligibilityResult{Eligible: true}
			if hasPC {
				elig = e.evaluateItemEligibility(ws, actor, pc, cc, def)
			}
			alreadyOwned := ownedDefSet[def.ID]
			eligibilityBlocked := !elig.Eligible && !elig.AlreadyOwned
			priceLoc, upkeepLoc := modern.ComputeItemPricingWithShock(ws, e.Components, cityPtr, ccPtr, carPtr, def, nwUSD, tradeWar)
			upkeepTxt := ""
			if upkeepLoc > 0 {
				upkeepTxt = e.FormatDisplayMoney(upkeepLoc, v.CashCurrency) + perMo
			}
			reason := elig.ReasonEN
			if ru {
				reason = elig.ReasonRU
			}
			minAge := elig.MinAge
			if minAge == 0 {
				minAge = def.EffectiveMinAge()
				if hasCC {
					switch {
					case def.ID == "drivers_license":
						minAge = modern.MinCarLicenseAge(cc.ISO3)
					case def.ID == "commuter_scooter_moto":
						minAge = modern.MinMopedLicenseAge(cc.ISO3)
					case slices.Contains(def.RequiredCredTags, "drivers_license"):
						minAge = modern.MinCarLicenseAge(cc.ISO3)
					}
				}
			}
			v.Catalog = append(v.Catalog, CatalogItemRow{
				DefID:                def.ID,
				Name:                 e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil)),
				Category:             def.Category,
				CategoryText:         formatItemCategoryLabel(def.Category, ru),
				Surface:              string(def.EffectiveSurface()),
				StoreAisle:           def.StoreAisle,
				Slot:                 def.Slot,
				PriceLocal:           priceLoc,
				UpkeepLocal:          upkeepLoc,
				PriceText:            e.FormatDisplayMoney(priceLoc, v.CashCurrency),
				UpkeepText:           upkeepTxt,
				BonusesText:          formatItemBonusesText(def, ru),
				DepreciationPerMonth: def.DepreciationPerMonth,
				AppreciationPerMonth: def.AppreciationPerMonth,
				AlreadyOwned:         alreadyOwned,
				MinAge:               minAge,
				EligibilityBlocked:   eligibilityBlocked,
				EligibilityReason:    reason,
				CooldownMonths:       elig.CooldownMonths,
				NonResellable:        def.Liquidity <= 0,
				CanAutoFinance:       slices.Contains(def.GrantedTags, "vehicle") && def.EffectiveSurface() == kernel.SurfaceStore,
			})
		}
	}
	return v
}

func matchesCredentialDomain(pc modern.PersonComponent, car *modern.CareerComponent, def kernel.ItemDef) bool {
	if def.CivicPermit {
		minAge := max(16, def.EffectiveMinAge())
		return pc.AgeYears >= minAge
	}
	for _, maj := range def.RequiredMajors {
		if pc.EnrolledMajor == maj || pc.EnrolledMinorMajor == maj {
			return true
		}
		for _, ed := range pc.EarnedDegrees {
			if ed.MajorID == maj || ed.MinorMajorID == maj {
				return true
			}
		}
	}
	for _, sec := range def.RequiredSectors {
		if car != nil && car.EmployerID != 0 && car.SectorID == sec {
			return true
		}
		for _, hist := range pc.CareerHistory {
			if hist.SectorID == sec {
				return true
			}
		}
	}
	return false
}

// QueryCredentials projects Surface 2 (Statutory Board Licenses, Civic Permits, and Industry Certifications).
func (e *Engine) QueryCredentials(lang string, showAll bool) CredentialsView {
	ws := e.State
	ru := lang == "ru"
	v := CredentialsView{CashSymbol: "$", CashCurrency: kernel.ReserveCurrency, ShowAll: showAll}
	if ws.ActiveActorID == 0 {
		return v
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	var pc modern.PersonComponent
	var hasPC bool
	var city modern.CityComponent
	var hasCity bool
	var cc modern.CountryComponent
	var hasCC bool
	var carPtr *modern.CareerComponent
	if pComp, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		pc = pComp
		hasPC = true
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			city, hasCity, _ = kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
		}
		if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
			if cty, okC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okC {
				cc = cty
				hasCC = true
				v.CountryISO3 = cc.ISO3
				v.CashCurrency = cc.Currency
				v.CashSymbol = e.currencySymbol(cc.Currency)
				v.CashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)
			}
		}
	}
	if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
		carPtr = &car
	}
	nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)

	var cityPtr *modern.CityComponent
	var ccPtr *modern.CountryComponent
	if hasCity {
		cityPtr = &city
	}
	if hasCC {
		ccPtr = &cc
	}

	ownedICByDef := make(map[string]modern.ItemComponent)
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindItem {
			continue
		}
		ic, ok, _ := kernel.GetComponent[modern.ItemComponent](ent, e.Components, modern.CompItem)
		if !ok {
			continue
		}
		var def kernel.ItemDef
		var hasDef bool
		if e.Bundle != nil {
			def, hasDef = e.Bundle.Items[ic.DefID]
		}
		surface := ic.Surface
		if surface == "" && hasDef {
			surface = string(def.EffectiveSurface())
		}
		if surface != string(kernel.SurfaceCredential) {
			continue
		}
		ownedICByDef[ic.DefID] = ic
		v.OwnedCredentials = append(v.OwnedCredentials, OwnedItemRow{
			EntityID:     ent.ID,
			DefID:        ic.DefID,
			Name:         e.RenderTextRef(lang, ent.NameRef),
			CategoryText: formatItemCategoryLabel(def.Category, ru),
			Surface:      surface,
			PriceText:    e.FormatDisplayMoney(ic.PurchasePrice, ic.Currency),
			BonusesText:  formatItemBonusesText(def, ru),
			CountryISO3:  ic.JurisdictionISO3,
		})
	}

	if e.Bundle == nil {
		return v
	}
	var ids []string
	for id, def := range e.Bundle.Items {
		if def.FeatureGate != "" {
			continue
		}
		if def.EffectiveSurface() == kernel.SurfaceCredential {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(a, b string) int {
		da, db := e.Bundle.Items[a], e.Bundle.Items[b]
		if da.BasePrice != db.BasePrice {
			if da.BasePrice < db.BasePrice {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	})

	var credCtyID kernel.EntityID
	if cityPtr != nil {
		credCtyID = cityPtr.CountryID
	} else if hasPC {
		credCtyID = pc.ResidenceCountryID
	}
	_, _, credTradeWar := macroCreditHooks(ws, e.Components, credCtyID)
	for _, id := range ids {
		def := e.Bundle.Items[id]
		elig := itemEligibilityResult{Eligible: true}
		if hasPC {
			elig = e.evaluateItemEligibility(ws, actor, pc, cc, def)
		}
		ownedIC, hasOwned := ownedICByDef[def.ID]
		alreadyOwned := hasOwned && !elig.NeedsRecert
		eligibilityBlocked := !elig.Eligible && !elig.AlreadyOwned
		relevant := alreadyOwned || elig.NeedsRecert || elig.Eligible || elig.CooldownMonths > 0 || matchesCredentialDomain(pc, carPtr, def)
		if !showAll && !relevant {
			v.HiddenCount++
			continue
		}
		priceLoc, _ := modern.ComputeItemPricingWithShock(ws, e.Components, cityPtr, ccPtr, carPtr, def, nwUSD, credTradeWar)
		recertTxt := ""
		recertPct := 0
		if elig.NeedsRecert {
			feeMult := elig.RecertFeeMult
			if feeMult <= 0 {
				feeMult = 0.35
			}
			recertPct = int(math.Round(feeMult * 100))
			priceLoc = kernel.Amount(math.Round(float64(priceLoc) * feeMult))
			if priceLoc < 100 {
				priceLoc = 100
			}
			recertTxt = e.FormatDisplayMoney(priceLoc, v.CashCurrency)
		}
		examOdds := 0.0
		if hasPC && def.ExamBaseOdds > 0 && def.ExamBaseOdds < 1.0 {
			examOdds = e.computeCredentialExamOddsWithRecert(ws, actor, pc, def, elig).FinalOdds
		}
		reason := elig.ReasonEN
		if ru {
			reason = elig.ReasonRU
		}
		validLocal := hasOwned && !elig.NeedsRecert && (!def.JurisdictionScoped || ownedIC.JurisdictionISO3 == "" || cc.ISO3 == "" || modern.EvaluateLicenseReciprocity(ownedIC.JurisdictionISO3, cc.ISO3, def.ID).AutomaticRecognition)
		row := CatalogItemRow{
			DefID:              def.ID,
			Name:               e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil)),
			Category:           def.Category,
			CategoryText:       formatItemCategoryLabel(def.Category, ru),
			Surface:            string(kernel.SurfaceCredential),
			PriceLocal:         priceLoc,
			PriceText:          e.FormatDisplayMoney(priceLoc, v.CashCurrency),
			BonusesText:        formatItemBonusesText(def, ru),
			AlreadyOwned:       alreadyOwned,
			EligibilityBlocked: eligibilityBlocked,
			EligibilityReason:  reason,
			ExamOdds:           examOdds,
			CooldownMonths:     elig.CooldownMonths,
			NeedsRecert:        elig.NeedsRecert,
			RecertFeePct:       recertPct,
			RecertFeeText:      recertTxt,
			ValidInCurrentISO:  validLocal,
			Relevant:           relevant,
			NonResellable:      true,
		}
		if def.JurisdictionScoped || def.CivicPermit {
			v.Licenses = append(v.Licenses, row)
		} else {
			v.Certifications = append(v.Certifications, row)
		}
	}
	return v
}

// QuerySubscriptions projects Surface 3 (Recurring Cancellable Plans & Insurance Policies).
func (e *Engine) QuerySubscriptions(lang string) SubscriptionsView {
	ws := e.State
	ru := lang == "ru"
	v := SubscriptionsView{CashSymbol: "$", CashCurrency: kernel.ReserveCurrency}
	if ws.ActiveActorID == 0 {
		return v
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	var pc modern.PersonComponent
	var hasPC bool
	var city modern.CityComponent
	var hasCity bool
	var cc modern.CountryComponent
	var hasCC bool
	var carPtr *modern.CareerComponent
	if pComp, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		pc = pComp
		hasPC = true
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			city, hasCity, _ = kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
		}
		if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
			if cty, okC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okC {
				cc = cty
				hasCC = true
				v.CountryISO3 = cc.ISO3
				v.CashCurrency = cc.Currency
				v.CashSymbol = e.currencySymbol(cc.Currency)
				v.CashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)
			}
		}
	}
	if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
		carPtr = &car
	}
	nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)

	var cityPtr *modern.CityComponent
	var ccPtr *modern.CountryComponent
	if hasCity {
		cityPtr = &city
	}
	if hasCC {
		ccPtr = &cc
	}
	v.HealthcareRegime = modern.CountryHealthcareRegime(cc.ISO3, int64(cc.GDPPerCapitaUSD))
	v.HealthcareRegimeText = e.RenderTextRef(lang, kernel.NewTextRef("modern.healthcare.regime."+v.HealthcareRegime, nil))

	perMo := "/mo"
	if ru {
		perMo = "/мес."
	}

	activeByDef := make(map[string]modern.ItemComponent)
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindItem {
			continue
		}
		ic, ok, _ := kernel.GetComponent[modern.ItemComponent](ent, e.Components, modern.CompItem)
		if !ok {
			continue
		}
		var def kernel.ItemDef
		var hasDef bool
		if e.Bundle != nil {
			def, hasDef = e.Bundle.Items[ic.DefID]
		}
		surface := ic.Surface
		if surface == "" && hasDef {
			surface = string(def.EffectiveSurface())
		}
		if surface != string(kernel.SurfaceSubscription) || !ic.SubscriptionActive {
			continue
		}
		upLoc := ic.UpkeepMonthly
		if hasDef && ccPtr != nil {
			_, dyn := modern.ComputeItemPricing(ws, e.Components, cityPtr, ccPtr, carPtr, def, nwUSD)
			if dyn > 0 {
				upLoc = dyn
			}
		}
		activeByDef[ic.DefID] = ic
		v.TotalMonthlyLocal += modern.ConvertCurrencyFX(ws, upLoc, v.CashCurrency, v.CashCurrency)
		v.ActivePlans = append(v.ActivePlans, OwnedItemRow{
			EntityID:         ent.ID,
			DefID:            ic.DefID,
			Name:             e.RenderTextRef(lang, ent.NameRef),
			Category:         def.Category,
			CategoryText:     formatItemCategoryLabel(def.Category, ru),
			Surface:          surface,
			Slot:             def.Slot,
			UpkeepText:       e.FormatDisplayMoney(upLoc, v.CashCurrency) + perMo,
			BonusesText:      formatItemBonusesText(def, ru),
			UpkeepLapsed:     ic.UpkeepLapsed,
			SubscribedMonths: ic.SubscribedMonths,
		})
	}
	v.TotalMonthlyText = e.FormatDisplayMoney(v.TotalMonthlyLocal, v.CashCurrency) + perMo

	if e.Bundle == nil {
		return v
	}
	var ids []string
	for id, def := range e.Bundle.Items {
		if def.FeatureGate != "" {
			continue
		}
		if def.ID == "basic_health_plan" && v.HealthcareRegime == modern.HealthcareRegimeUniversal {
			continue
		}
		if def.EffectiveSurface() == kernel.SurfaceSubscription {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(a, b string) int {
		da, db := e.Bundle.Items[a], e.Bundle.Items[b]
		if da.UpkeepPerMonth != db.UpkeepPerMonth {
			if da.UpkeepPerMonth < db.UpkeepPerMonth {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	})
	for _, id := range ids {
		def := e.Bundle.Items[id]
		elig := itemEligibilityResult{Eligible: true}
		if hasPC {
			elig = e.evaluateItemEligibility(ws, actor, pc, cc, def)
		}
		_, isActive := activeByDef[def.ID]
		_, upLoc := modern.ComputeItemPricing(ws, e.Components, cityPtr, ccPtr, carPtr, def, nwUSD)
		reason := elig.ReasonEN
		if ru {
			reason = elig.ReasonRU
		}
		v.Catalog = append(v.Catalog, CatalogItemRow{
			DefID:              def.ID,
			Name:               e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil)),
			Category:           def.Category,
			CategoryText:       formatItemCategoryLabel(def.Category, ru),
			Surface:            string(kernel.SurfaceSubscription),
			Slot:               def.Slot,
			PriceLocal:         upLoc,
			UpkeepLocal:        upLoc,
			PriceText:          e.FormatDisplayMoney(upLoc, v.CashCurrency) + perMo,
			UpkeepText:         e.FormatDisplayMoney(upLoc, v.CashCurrency) + perMo,
			BonusesText:        formatItemBonusesText(def, ru),
			AlreadyOwned:       isActive,
			EligibilityBlocked: !elig.Eligible && !elig.AlreadyOwned,
			EligibilityReason:  reason,
			NonResellable:      true,
			SubscriptionActive: isActive,
		})
	}
	return v
}
