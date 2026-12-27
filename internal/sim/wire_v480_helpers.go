package sim

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func (e *Engine) wireDisplayFXMeta(localCur, resCur kernel.ResourceID) (code, sym string, perLocal, perReserve float64) {
	const fxProbe kernel.Amount = 100_000_00
	if localCur == "" {
		localCur = resCur
	}
	if localCur == "" {
		localCur = kernel.ReserveCurrency
	}
	if resCur == "" {
		resCur = kernel.ReserveCurrency
	}
	dc := e.DisplayCurrency()
	basis := e.DisplayPriceBasis()
	if dc == "" || dc == DisplayCurrencyLocal {
		code = strings.ToUpper(string(localCur))
	} else {
		code = strings.ToUpper(dc)
	}
	localConv, localSym := e.ConvertForDisplay(fxProbe, localCur)
	sym = localSym
	perLocal = 1.0
	if localConv > 0 {
		perLocal = float64(localConv) / float64(fxProbe)
	}
	var resConv kernel.Amount
	switch {
	case basis == DisplayPriceBasisPPP2026:
		resConv, _ = e.ConvertForDisplay(fxProbe, resCur)
	case dc == "" || dc == DisplayCurrencyLocal:
		resConv, _ = e.convertNominalToCurrency(fxProbe, resCur, localCur)
		if basis == DisplayPriceBasisReal2026 {
			resConv = e.applyPriceBasisDeflation(resConv, localCur)
		}
	default:
		resConv, _ = e.ConvertForDisplay(fxProbe, resCur)
	}
	perReserve = 1.0
	if resConv > 0 {
		perReserve = float64(resConv) / float64(fxProbe)
	}
	return code, sym, perLocal, perReserve
}

func (e *Engine) rdProgramKindLabel(lang, kind string) string {
	switch kind {
	case modern.RDKindEfficiency:
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.rd_track.process_efficiency", nil))
	case modern.RDKindAdjacentSKU:
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.rd_track.adjacent_product", nil))
	case modern.RDKindBreakthrough:
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.rd_track.breakthrough_ip", nil))
	default:
		return humanizeCommandTitle(kind)
	}
}

func entityIDOrEmpty(id kernel.EntityID) string {
	if id == 0 {
		return ""
	}
	return string(wire.NewEntityIDStr(id))
}

func (e *Engine) populateWireBusinesses(lang string, out *wire.GenericViewDTO) {
	ws := e.State
	b := e.QueryBusinesses(lang)
	out.Meta["count"] = len(b)

	actor, pc, city, cc, errCtx := e.activeActorContext(ws)
	taxRetainer := false
	grantedPatents := make([]map[string]any, 0)
	availArchetypes := make([]map[string]any, 0, len(modern.CanonicalBusinessArchetypes()))
	ownedCRE := make([]map[string]any, 0)
	heirCands := make([]map[string]any, 0)
	investorContacts := make([]map[string]any, 0)

	if errCtx == nil {
		taxRetainer = pc.TaxRetainerActive
		for _, pat := range pc.Patents {
			title := pat.ID
			if pat.TitleKey != "" {
				if rendered := e.RenderTextRef(lang, kernel.NewTextRef(pat.TitleKey, nil)); rendered != "" && !strings.HasPrefix(rendered, "[missing:") {
					title = rendered
				} else {
					title = pat.TitleKey
				}
			}
			grantedPatents = append(grantedPatents, map[string]any{
				"id":        pat.ID,
				"title":     title,
				"sector_id": pat.SectorID,
			})
		}

		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		agg := e.itemAggregateEffects(ws, actor.ID)
		activeTags := e.actorActiveCredTags(ws, actor, cc.ISO3)
		for _, spec := range modern.CanonicalBusinessArchetypes() {
			defSec := modern.DefaultSectorForArchetype(spec.ID)
			reqLic := spec.ID == modern.BizArchetypePrivatePractice
			licTag := ""
			if reqLic {
				if licSpec, okL := modern.FirstActivePrivatePracticeLicense(activeTags); okL {
					licTag = licSpec.Tag
					defSec = licSpec.SectorID
				}
			}
			seedBps := int64(math.Round(spec.MinSeedMult * 10_000))
			minSeed, _ := kernel.MulDiv(scaledWage, seedBps, 10_000)
			if agg.StartupCostDiscount > 0 && minSeed > 0 {
				discBps := int64(math.Round((1.0 - clampFloat(agg.StartupCostDiscount, 0, 0.35)) * 10_000))
				if discounted, dErr := kernel.MulDiv(minSeed, discBps, 10_000); dErr == nil && discounted > 100 {
					minSeed = discounted
				}
			}
			rawStart, _ := MarshalPayload(StartBusinessPayload{
				CityID:      pc.ResidenceCityID,
				SectorID:    defSec,
				SeedCapital: minSeed,
				Archetype:   spec.ID,
				LicenseTag:  licTag,
			})
			prev := e.previewInternal(lang, kernel.CommandEnvelope{Type: CmdStartBusiness, Payload: rawStart}, true)
			name := e.RenderTextRef(lang, kernel.NewTextRef("modern.business.archetype."+spec.ID, nil))
			desc := e.lookupLocaleFirst(lang, "modern.business.archetype."+spec.ID+".desc", "modern.business.archetype."+spec.ID)
			if desc == "" {
				desc = name
			}
			availArchetypes = append(availArchetypes, map[string]any{
				"id":               spec.ID,
				"name":             name,
				"description":      desc,
				"sectors":          spec.AllowedSectors,
				"default_sector":   defSec,
				"min_seed":         e.WireMoney(minSeed, cc.Currency),
				"min_seed_minor":   int64(minSeed),
				"init_headcount":   spec.InitHeadcount,
				"requires_license": reqLic,
				"license_tag":      licTag,
				"eligible":         prev.Valid,
				"lock_reason":      prev.ErrorText,
				"is_hospitality":   modern.IsHospitalityArchetype(spec.ID),
				"is_casino":        modern.IsCasinoArchetype(spec.ID),
				"is_franchise":     modern.IsFranchiseArchetype(spec.ID),
			})
		}

		for _, pid := range e.sortedOwnedPropertyIDs(actor.ID) {
			pEnt := ws.Entities.Get(pid)
			if pEnt == nil || !pEnt.Alive {
				continue
			}
			prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, e.Components, modern.CompProperty)
			if !okP || !modern.IsCommercialPropertyClass(prop.PropertyClass) {
				continue
			}
			cName := ""
			if cEnt := ws.Entities.Get(prop.CityID); cEnt != nil {
				cName = e.RenderTextRef(lang, cEnt.NameRef)
			}
			ownedCRE = append(ownedCRE, map[string]any{
				"entity_id":               wire.NewEntityIDStr(pid),
				"name":                    e.RenderTextRef(lang, pEnt.NameRef),
				"city_id":                 wire.NewEntityIDStr(prop.CityID),
				"city_name":               cName,
				"property_class":          prop.PropertyClass,
				"occupied_by_business_id": entityIDOrEmpty(prop.OccupiedByBusinessID),
			})
		}

		seenHeir := make(map[kernel.EntityID]bool)
		var heirIDs []kernel.EntityID
		heirRelKind := make(map[kernel.EntityID]string)
		for _, rk := range []string{kernel.RelChild, kernel.RelGrandchild} {
			for _, edge := range ws.Graph.Outgoing(actor.ID, rk) {
				otherID := edge.OtherEnd(actor.ID)
				if seenHeir[otherID] || !e.isEligibleBusinessHeir(ws, actor.ID, otherID) {
					continue
				}
				seenHeir[otherID] = true
				heirIDs = append(heirIDs, otherID)
				heirRelKind[otherID] = rk
			}
		}
		slices.Sort(heirIDs)
		for _, hid := range heirIDs {
			hEnt := ws.Entities.Get(hid)
			heirCands = append(heirCands, map[string]any{
				"entity_id": wire.NewEntityIDStr(hid),
				"name":      e.RenderTextRef(lang, hEnt.NameRef),
				"relation":  e.ResolveRelationLabel(lang, heirRelKind[hid], actor.ID, hid),
			})
		}

		seenInv := make(map[kernel.EntityID]bool)
		var invIDs []kernel.EntityID
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelInvestor) {
			otherID := edge.OtherEnd(actor.ID)
			if seenInv[otherID] {
				continue
			}
			iEnt := ws.Entities.Get(otherID)
			if iEnt == nil || !iEnt.Alive || iEnt.Kind != kernel.KindPerson {
				continue
			}
			seenInv[otherID] = true
			invIDs = append(invIDs, otherID)
		}
		slices.Sort(invIDs)
		for _, iid := range invIDs {
			iEnt := ws.Entities.Get(iid)
			investorContacts = append(investorContacts, map[string]any{
				"entity_id": wire.NewEntityIDStr(iid),
				"name":      e.RenderTextRef(lang, iEnt.NameRef),
			})
		}
	}

	out.Meta["tax_retainer_active"] = taxRetainer
	out.Meta["granted_patents_count"] = len(grantedPatents)
	out.Meta["granted_patents"] = grantedPatents
	out.Meta["available_archetypes"] = availArchetypes
	out.Meta["owned_commercial_properties"] = ownedCRE
	out.Meta["heir_candidates"] = heirCands
	out.Meta["investor_contacts"] = investorContacts

	for _, row := range b {
		rdPrograms := make([]map[string]any, 0)
		debtTranches := make([]map[string]any, 0)
		isPublic := false
		if bEnt := ws.Entities.Get(row.BusinessID); bEnt != nil {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, e.Components, modern.CompFirm); okF {
				isPublic = fc.PublicMarketID != 0 && fc.FundingStage == modern.FundingStagePublic
				for _, prog := range fc.RDPrograms {
					rdPrograms = append(rdPrograms, map[string]any{
						"kind":            prog.Kind,
						"kind_label":      e.rdProgramKindLabel(lang, prog.Kind),
						"progress_months": prog.ProgressTicks,
						"total_months":    prog.TargetTicks,
						"completed":       prog.Completed,
					})
				}
				for _, tr := range fc.DebtTranches {
					remMo := 0
					if tr.MaturityTick > ws.Clock.Tick {
						remMo = int(tr.MaturityTick - ws.Clock.Tick)
					}
					debtTranches = append(debtTranches, map[string]any{
						"tranche_id":       tr.ID,
						"principal":        e.WireMoney(tr.OriginalPrincipal, row.Currency),
						"remaining":        e.WireMoney(tr.Principal, row.Currency),
						"annual_rate_pct":  math.Round(tr.AnnualRate*10000) / 100,
						"remaining_months": remMo,
					})
				}
			}
		}
		rawPF, _ := MarshalPayload(LaunchProxyFightPayload{BusinessID: row.BusinessID})
		canProxyFight := e.previewInternal(lang, kernel.CommandEnvelope{Type: CmdLaunchProxyFight, Payload: rawPF}, true).Valid
		rawLBO, _ := MarshalPayload(TakePrivateLBOPayload{BusinessID: row.BusinessID, LeveragePct: 50})
		canLBO := e.previewInternal(lang, kernel.CommandEnvelope{Type: CmdTakePrivateLBO, Payload: rawLBO}, true).Valid

		out.Items = append(out.Items, map[string]any{
			"entity_id":                wire.NewEntityIDStr(row.BusinessID),
			"name":                     row.Name,
			"sector":                   row.SectorID,
			"currency":                 string(row.Currency),
			"archetype":                row.Archetype,
			"archetype_text":           row.ArchetypeText,
			"city":                     row.CityName,
			"headcount":                row.Headcount,
			"has_gm":                   row.HasGM,
			"cash":                     e.WireMoney(row.Cash, row.Currency),
			"onboarding_cost_per_hire": e.WireMoney(row.OnboardingCostPerHire, row.Currency),
			"max_headcount":            row.MaxHeadcount,
			"max_hire_step":            row.MaxHireStep,
			"pricing_lever":            row.PricingLever,
			"pricing_locked":           row.PricingLocked,
			"marketing_lever":          row.MarketingLever,
			"reinvest_lever":           row.ReinvestLever,
			"valuation":                e.WireMoney(row.EstimatedEquityValue, row.Currency),
			"owner_equity":             e.WireMoney(row.EstimatedOwnerEquity, row.Currency),
			"revenue":                  e.WireMoney(row.MonthlyRevenue, row.Currency),
			"payroll":                  e.WireMoney(row.MonthlyPayroll, row.Currency),
			"debt":                     e.WireMoney(row.DebtPrincipal, row.Currency),
			"trailing_ebitda":          e.WireMoney(row.TrailingEBITDA, row.Currency),
			"founder_equity_bps":       row.FounderEquityBps,
			"funding_stage":            row.FundingStageText,
			"rd_alloc_bps":             row.RDAllocBps,
			"rd_programs_count":        row.RDProgramsCount,
			"rd_programs":              rdPrograms,
			"debt_tranches_count":      row.DebtTranchesCount,
			"debt_tranches":            debtTranches,
			"dividend_payout_bps":      row.DividendPayoutBps,
			"executive_role":           row.ExecutiveRole,
			"can_ipo":                  row.CanIPO,
			"can_raise_round":          row.CanRaiseRound,
			"can_proxy_fight":          canProxyFight,
			"can_lbo":                  canLBO,
			"is_public":                isPublic,
			"ticker":                   row.Ticker,
			"frozen":                   row.FrozenByCountryID != 0,
			"assigned_premises_id":     entityIDOrEmpty(row.PremisesPropertyID),
			"assigned_premises_name":   row.PremisesName,
			"business_heir_id":         entityIDOrEmpty(row.HeirGMID),
			"business_heir_name":       row.HeirGMName,
			"is_hospitality":           row.IsHospitality,
			"venue_count":              row.VenueCount,
			"can_expand_venue":         row.CanExpandVenue,
			"expand_venue_cost":        e.WireMoney(row.ExpandVenueCost, row.Currency),
			"menu_tier":                row.MenuTier,
			"menu_tier_text":           row.MenuTierText,
			"origin_cuisine_iso3":      row.OriginCuisineISO3,
			"kitchen_foh_ratio":        row.KitchenFOHRatio,
			"hygiene_budget_tier":      row.HygieneBudgetTier,
			"hygiene_score":            math.Round(row.HygieneScore*10) / 10,
			"star_rating":              row.StarRating,
			"reputation_score":         math.Round(row.ReputationScore*10) / 10,
			"review_trend":             math.Round(row.ReviewTrend*10) / 10,
			"is_casino":                row.IsCasino,
			"casino_compliance":        math.Round(row.CasinoCompliance*10) / 10,
			"casino_suspended":         row.CasinoSuspended,
		})
	}
}

func (e *Engine) wireCoOwnerCandidates(lang string) []map[string]any {
	ws := e.State
	cands := make([]map[string]any, 0)
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return cands
	}
	type candEntry struct {
		id  kernel.EntityID
		rel string
	}
	seen := map[kernel.EntityID]bool{actor.ID: true}
	var found []candEntry
	for _, rk := range []string{
		kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner,
		kernel.RelSibling, kernel.RelParent, kernel.RelChild,
		kernel.RelFriend, kernel.RelRoommate,
	} {
		for _, edge := range ws.Graph.Outgoing(actor.ID, rk) {
			if edge.Strength < 35 {
				continue
			}
			otherID := edge.OtherEnd(actor.ID)
			if seen[otherID] {
				continue
			}
			oEnt := ws.Entities.Get(otherID)
			if oEnt == nil || !oEnt.Alive || oEnt.Kind != kernel.KindPerson {
				continue
			}
			opc, okP, _ := kernel.GetComponent[modern.PersonComponent](oEnt, e.Components, modern.CompPerson)
			if !okP || opc.AgeYears < 18 {
				continue
			}
			seen[otherID] = true
			found = append(found, candEntry{id: otherID, rel: rk})
		}
	}
	slices.SortFunc(found, func(a, b candEntry) int {
		return cmp.Compare(a.id, b.id)
	})
	for _, c := range found {
		oEnt := ws.Entities.Get(c.id)
		cands = append(cands, map[string]any{
			"entity_id": wire.NewEntityIDStr(c.id),
			"name":      e.RenderTextRef(lang, oEnt.NameRef),
			"relation":  e.ResolveRelationLabel(lang, c.rel, actor.ID, c.id),
		})
	}
	return cands
}

func (e *Engine) populateWireCrimeLegal(lang string, out *wire.GenericViewDTO) {
	cl := e.QueryCrimeLegal(lang)
	wrongfulID := ""
	if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
		if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okP {
			wrongfulID = pc.WrongfulConvictionID
		}
	}
	out.Meta["legal_status"] = cl.LegalStatusText
	out.Meta["legal_status_id"] = cl.LegalStatus
	out.Meta["heat"] = cl.IllicitHeat
	out.Meta["underworld_rep"] = math.Round(cl.UnderworldRep*10) / 10
	out.Meta["pending_offense_text"] = cl.PendingOffenseText
	out.Meta["bail_text"] = cl.BailText
	out.Meta["convictions_count"] = len(cl.Convictions)
	convList := make([]map[string]any, 0, len(cl.Convictions))
	for _, cv := range cl.Convictions {
		convList = append(convList, map[string]any{
			"id":          cv.ID,
			"offense":     cv.Title,
			"wrongful":    wrongfulID != "" && cv.ID == wrongfulID,
			"expungeable": cv.CanExpunge,
		})
	}
	out.Meta["convictions"] = convList
	out.Meta["prison_months_left"] = cl.RemainingMonths
	out.Meta["incarcerated"] = cl.Incarcerated
	out.Meta["active_routine"] = cl.ActiveRoutine
	out.Meta["good_behavior"] = math.Round(cl.GoodBehavior)
	out.Meta["dirty_proceeds_text"] = cl.DirtyProceedsText
	out.Meta["syndicate_rank"] = cl.Syndicate.RankText
	out.Meta["has_syndicate"] = cl.Syndicate.Rank > modern.SyndRankNone
	out.Meta["can_witness_protection"] = cl.Syndicate.CanWITSEC

	rackets := make([]map[string]any, 0, len(cl.Syndicate.Rackets))
	for _, rk := range cl.Syndicate.Rackets {
		rackets = append(rackets, map[string]any{
			"id":              rk.RacketID,
			"racket_id":       rk.RacketID,
			"title":           rk.Title,
			"front_firm_id":   entityIDOrEmpty(rk.FrontFirmID),
			"front_firm_name": rk.FrontFirmName,
			"active":          rk.Active,
			"paused_months":   rk.PausedMonths,
			"can_bind":        rk.CanBind,
			"blocked_reason":  rk.BlockedReason,
		})
	}
	out.Meta["syndicate_rackets"] = rackets

	crew := make([]map[string]any, 0, len(cl.Syndicate.Crew))
	for _, cm := range cl.Syndicate.Crew {
		crew = append(crew, map[string]any{
			"id":         cm.ID,
			"name":       cm.Name,
			"role":       cm.Role,
			"role_text":  cm.RoleText,
			"loyalty":    math.Round(cm.Loyalty),
			"competence": math.Round(cm.Competence),
			"suspected":  cm.Suspected,
			"arrested":   cm.Arrested,
		})
	}
	out.Meta["syndicate_crew"] = crew

	bribes := make([]map[string]any, 0, len(cl.Syndicate.Bribes))
	for _, br := range cl.Syndicate.Bribes {
		bribes = append(bribes, map[string]any{
			"role":             br.Role,
			"role_text":        br.RoleText,
			"official_id":      entityIDOrEmpty(br.OfficialID),
			"monthly_fee_text": br.MonthlyFeeText,
			"active":           br.Active,
			"can_establish":    br.CanEstablish,
			"blocked_reason":   br.BlockedReason,
		})
	}
	out.Meta["syndicate_bribes"] = bribes

	rMaps := make([]map[string]any, 0, len(cl.Routines))
	for _, rt := range cl.Routines {
		rMaps = append(rMaps, map[string]any{
			"id":     rt.ID,
			"title":  rt.Title,
			"desc":   rt.Desc,
			"active": rt.Active,
		})
	}
	out.Meta["routines"] = rMaps
	for _, op := range cl.Offenses {
		out.Items = append(out.Items, map[string]any{
			"id":           op.OffenseID,
			"label":        op.Title,
			"tier":         op.Tier,
			"success_odds": op.SuccessOddsPct,
			"arrest_risk":  op.DetectionOddsPct,
			"available":    op.Available,
		})
	}
}

func (e *Engine) populateWireLoansMeta(loans []LoanRow, out *wire.GenericViewDTO) {
	ws := e.State
	localCcy := e.actorLocalCurrency()
	var sblocUsed, sblocCollat, sblocLimit kernel.Amount
	var sblocLTVPct float64
	bankruptMo := 0
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		for _, ln := range loans {
			if ln.LoanKind == modern.LoanKindSBLOC {
				sblocUsed += modern.ConvertCurrencyFX(ws, ln.RemainingPrincipal, ln.Currency, localCcy)
			}
		}
		sblocCollat, _, _ = modern.ComputeEligibleSBLOCCollateral(ws, e.Components, actor.ID, localCcy)
		sblocLimit = modern.ComputeSBLOCMaxLimit(sblocCollat)
		sblocLTVPct = math.Round(modern.ComputeSBLOCLTV(sblocUsed, sblocCollat)*1000) / 10
		if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okP {
			if ws.Clock.Tick < pc.BankruptUntilTick {
				bankruptMo = int(pc.BankruptUntilTick - ws.Clock.Tick)
			}
		}
	}
	out.Meta["sbloc_used"] = e.WireMoney(sblocUsed, localCcy)
	out.Meta["sbloc_limit"] = e.WireMoney(sblocLimit, localCcy)
	out.Meta["sbloc_collateral"] = e.WireMoney(sblocCollat, localCcy)
	out.Meta["sbloc_ltv_pct"] = sblocLTVPct
	out.Meta["bankrupt_months_left"] = bankruptMo
}

func (e *Engine) childExtraWireFields(childID kernel.EntityID) (heritagePlan string, pendingMilestones []string, hasSpecialNeeds bool) {
	pendingMilestones = make([]string, 0)
	cEnt := e.State.Entities.Get(childID)
	if cEnt == nil {
		return "", pendingMilestones, false
	}
	cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](cEnt, e.Components, modern.CompPerson)
	if !okC {
		return "", pendingMilestones, false
	}
	if len(cpc.HeritageLangIDs) > 0 || cpc.HeritageLangPlan != "" {
		heritagePlan = modern.NormalizeHeritageLangPlan(cpc.HeritageLangPlan)
	}
	if cpc.AgeYears >= 12 && (cpc.ChildDev == nil || !cpc.ChildDev.SecondaryTrackChosen) {
		pendingMilestones = append(pendingMilestones, "secondary_track")
	}
	if cpc.AgeYears >= 16 && cpc.AgeYears < 18 && (cpc.ChildDev == nil || cpc.ChildDev.CrossroadsChoice == modern.CrossroadsUndecided) {
		pendingMilestones = append(pendingMilestones, "teen_crossroads")
	}
	hasSpecialNeeds = (cpc.Disability != nil && cpc.Disability.HasAnyCondition()) ||
		(cpc.ChildDev != nil && cpc.ChildDev.SpecialNeedsCarePlan != "")
	return heritagePlan, pendingMilestones, hasSpecialNeeds
}

func formatReciprocalOfferText(ro *ReciprocalOfferView) string {
	if ro == nil {
		return ""
	}
	if ro.CostSharePct > 0 {
		return fmt.Sprintf("%s (%d%%)", ro.ModeText, ro.CostSharePct)
	}
	return ro.ModeText
}
