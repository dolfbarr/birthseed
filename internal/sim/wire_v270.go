package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// wireQueryV270 handles the expanded v2.7.0 read-only domain views over JSON-RPC 2.0
// (identity, balance_sheet, tax_breakdown, loans, mobility, estate, family_tree, markets_extended,
// parenting, elder_care, family_plan, civil_legal, credentials, subscriptions, lifestyle, travel, world_news).
func (e *Engine) wireQueryV270(lang, viewName string, params json.RawMessage, out wire.GenericViewDTO) (wire.GenericViewDTO, error) {
	ws := e.State
	resCcy := ws.ReserveCurrency()

	switch viewName {
	case "query.identity":
		idOv := e.QueryIdentityOverview(lang)
		ch := e.QueryCharacter(lang)
		mob := e.QueryMobilityOverview(lang, "")
		out.Meta["full_name"] = ch.FullName
		out.Meta["full_name_en"] = idOv.FullNameEN
		out.Meta["full_name_ru"] = idOv.FullNameRU
		out.Meta["age_years"] = idOv.AgeYears
		out.Meta["life_stage"] = ch.LifeStage
		out.Meta["life_stage_text"] = ch.LifeStageText
		out.Meta["nationality"] = ch.Nationality
		out.Meta["birth_origin"] = ch.BirthOriginText
		out.Meta["residence_city"] = ch.ResidenceCityName
		out.Meta["residence_country"] = ch.ResidenceCountryName
		out.Meta["bio_sex_id"] = idOv.BioSexID
		out.Meta["bio_sex_label"] = idOv.BioSexLabel
		out.Meta["gender_id"] = idOv.GenderID
		out.Meta["gender_label"] = idOv.GenderLabel
		out.Meta["orientation_id"] = idOv.OrientationID
		out.Meta["orientation_label"] = idOv.OrientationLabel
		out.Meta["transition_id"] = idOv.TransitionID
		out.Meta["transition_label"] = idOv.TransitionLabel
		out.Meta["pronoun_policy"] = idOv.PronounPolicy
		out.Meta["pronoun_policy_label"] = idOv.PronounPolicyLabel
		out.Meta["heritage_inline"] = idOv.HeritageInline
		out.Meta["heritage_full"] = idOv.HeritageFull
		out.Meta["religion_label"] = idOv.ReligionLabel
		out.Meta["religiosity_label"] = idOv.ReligiosityLabel
		out.Meta["belief_summary"] = idOv.BeliefSummary
		out.Meta["congregation_summary"] = idOv.CongregationSummary
		out.Meta["church_tax_active"] = idOv.ChurchTaxActive
		out.Meta["church_tax_notice"] = idOv.ChurchTaxNotice
		out.Meta["can_church_tax_opt_out"] = idOv.CanChurchTaxOptOut
		out.Meta["family_wealth_class"] = ch.FamilyWealthClassText
		out.Meta["school_status"] = ch.SchoolStatusText
		out.Meta["secondary_track"] = ch.SecondaryTrackText
		out.Meta["enrolled_degree"] = ch.EnrolledDegreeText
		out.Meta["is_sandbox"] = ch.IsSandbox
		out.Meta["host_law"] = map[string]any{
			"country_iso3":           idOv.HostLaw.CountryISO3,
			"summary_chip":           idOv.HostLaw.SummaryChip,
			"union_tier":             idOv.HostLaw.UnionTier,
			"union_tier_label":       idOv.HostLaw.UnionTierLabel,
			"parenting_tier_label":   idOv.HostLaw.ParentingTierLabel,
			"surrogacy_label":        idOv.HostLaw.SurrogacyLabel,
			"lgr_label":              idOv.HostLaw.LGRLabel,
			"med_label":              idOv.HostLaw.MedLabel,
			"public_expr_restricted": idOv.HostLaw.PublicExprRestricted,
			"discreet_recommended":   idOv.HostLaw.DiscreetRecommended,
			"can_civil_union":        idOv.HostLaw.CanCivilUnion,
			"civil_union_target_id":  wire.NewEntityIDStr(idOv.HostLaw.CivilUnionTargetID),
			"can_discreet_toggle":    idOv.HostLaw.CanDiscreetToggle,
			"discreet_active":        idOv.HostLaw.DiscreetActive,
		}
		out.Meta["innate"] = map[string]any{
			"intellect":        ch.Innate.Intellect,
			"physique":         ch.Innate.Physique,
			"charisma":         ch.Innate.Charisma,
			"willpower":        ch.Innate.Willpower,
			"luck":             ch.Innate.Luck,
			"edu_soft_cap":     ch.EduSoftCap,
			"social_soft_cap":  ch.SocialSoftCap,
			"above_edu_cap":    ch.AboveEduSoftCap,
			"above_social_cap": ch.AboveSocialSoftCap,
		}
		out.Meta["traits"] = ch.TraitsText
		out.Meta["earned_traits"] = ch.EarnedTraitsText
		out.Meta["congenital_traits"] = ch.RevealedCongenitalText
		out.Meta["passports"] = mob.Passports
		out.Meta["tax_residency_iso3"] = mob.TaxResidencyISO3
		out.Meta["tax_regime_text"] = mob.TaxRegimeText
		if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
			if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
				out.Meta["birth_registered"] = pc.IsBirthRegistered()
				out.Meta["age_years"] = pc.AgeYears
				out.Meta["can_edit_identity"] = pc.AgeYears >= 16
				out.Meta["show_adult_identity"] = pc.AgeYears >= 13
				out.Meta["lifestyle_tier"] = pc.LifestyleTier
				out.Meta["lifestyle_label"] = e.RenderTextRef(lang, kernel.NewTextRef("modern.lifestyle."+pc.LifestyleTier, nil))
				out.Meta["childhood_activity_id"] = pc.ChildhoodActivity
				if pc.ChildhoodActivity != "" {
					out.Meta["childhood_activity_label"] = e.RenderTextRef(lang, kernel.NewTextRef("modern.child_act."+pc.ChildhoodActivity, nil))
				}
				if pc.AgeYears >= 6 && pc.AgeYears < 18 {
					yap := modern.NormalizeYouthAllowancePolicy(pc.YouthAllowancePolicy)
					out.Meta["youth_allowance_policy_id"] = yap
					out.Meta["youth_allowance_policy_label"] = e.RenderTextRef(lang, kernel.NewTextRef("modern.youth_allowance_policy."+yap, nil))
				}
				out.Meta["retirement_pursuit_id"] = pc.RetirementPursuit
				if pc.RetirementPursuit != "" {
					out.Meta["retirement_pursuit_label"] = e.RenderTextRef(lang, kernel.NewTextRef("modern.ret_pursuit."+pc.RetirementPursuit, nil))
				}
				out.Meta["retired"] = pc.Retired
				var hobbies []map[string]any
				for _, hb := range ch.Hobbies.Active {
					hobbies = append(hobbies, map[string]any{
						"id":     hb.Discipline,
						"label":  hb.DisciplineText,
						"domain": hb.DomainText,
						"tier":   hb.TierText,
						"skill":  hb.Skill,
						"active": hb.Active,
					})
				}
				out.Meta["hobbies"] = hobbies
				var habits []map[string]any
				for _, h := range ch.Health.Habits {
					habits = append(habits, map[string]any{
						"kind":         h.Kind,
						"label":        h.KindText,
						"stage":        h.Stage,
						"stage_text":   h.StageText,
						"months_sober": h.MonthsSober,
					})
				}
				out.Meta["habits"] = habits
				if hc, okHC, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth); okHC {
					out.Meta["sleep_quality"] = hc.RoutineHabits.EffectiveSleepQuality()
					out.Meta["diet_quality"] = hc.RoutineHabits.EffectiveDietQuality()
					out.Meta["sleep_waking_bw_delta"] = modern.SleepRoutineBandwidthTradeoff(hc.RoutineHabits)
					out.Meta["diet_prep_bw_delta"] = modern.DietRoutinePrepBandwidth(hc.RoutineHabits)
					out.Meta["diet_food_cost_mult"] = modern.DietRoutineMonthlyCostMult(hc.RoutineHabits)
					out.Meta["sleep_rhythm_strict"] = hc.RoutineHabits != nil && hc.RoutineHabits.EffectiveSleepQuality() >= 88.0
				}
			}
		}
		for _, lg := range mob.Languages {
			if lg.Fluency <= 0 && !lg.IsNative && !lg.IsActiveCourse {
				continue
			}
			out.Items = append(out.Items, map[string]any{
				"kind":         "language",
				"lang_id":      lg.LangID,
				"name":         lg.Name,
				"fluency":      lg.Fluency,
				"cefr":         lg.CEFR,
				"is_native":    lg.IsNative,
				"is_active":    lg.IsActiveCourse,
				"is_host":      lg.IsHostPrimary,
				"tuition_text": lg.TuitionText,
				"monthly_gain": lg.MonthlyGain,
			})
		}

	case "query.balance_sheet":
		// QA-18: Single-source-of-truth balance sheet from EstimateNetWorthBreakdownUSD includes
		// CompSavings, Offshore Balance, Family Office GP Equity, and owned+co-owned Properties,
		// guaranteeing Total Assets - Total Debt == Net Worth and Sidebar Cash == Asset Donut Cash.
		loans := e.QueryLoans(lang)
		bd := modern.EstimateNetWorthBreakdownUSD(ws, e.Components, ws.ActiveActorID)
		localCcy := e.actorLocalCurrency()
		cashRes := bd.CashUSD
		eqRes := bd.EquitiesUSD
		bondsCDsSavRes := bd.BondsUSD + bd.DepositsUSD + bd.SavingsUSD
		reRes := bd.RealEstateUSD
		bizRes := bd.BusinessesUSD
		retRes := bd.RetirementUSD
		altRes := bd.PrivateWealthUSD + bd.OffshoreUSD + bd.FamilyOfficeGPUSD
		itemRes := bd.CollectiblesUSD
		totalAssets := bd.TotalAssetsUSD
		repayableCount := 0
		for _, ln := range loans {
			if ln.RemainingPrincipal > 0 {
				repayableCount++
			}
		}
		canBankrupt := e.previewInternal(lang, kernel.CommandEnvelope{Type: CmdFileBankruptcy}, true).Valid
		creditPrev := e.previewInternal(lang, kernel.CommandEnvelope{Type: CmdDrawCreditLine, Payload: json.RawMessage(`{"amount":10000}`)}, true)
		out.Meta["net_worth"] = e.wireMoneyPreferLocal(bd.NetWorthUSD, resCcy, localCcy)
		out.Meta["total_assets"] = e.wireMoneyPreferLocal(totalAssets, resCcy, localCcy)
		out.Meta["total_debt"] = e.wireMoneyPreferLocal(bd.TotalDebtUSD, resCcy, localCcy)
		out.Meta["loans_count"] = len(loans)
		out.Meta["repayable_debt_count"] = repayableCount
		out.Meta["can_repay_debt"] = repayableCount > 0
		out.Meta["can_file_bankruptcy"] = canBankrupt
		out.Meta["can_draw_credit"] = creditPrev.Valid
		if !creditPrev.Valid {
			out.Meta["draw_credit_reason"] = creditPrev.ErrorText
			out.Meta["draw_credit_status"] = creditPrev.Status
		}
		buckets := []struct {
			id  string
			key string
			amt kernel.Amount
		}{
			{"cash", "ui.balance.cash", cashRes},
			{"equities", "ui.balance.equities", eqRes},
			{"bonds_cds", "ui.balance.bonds_cds", bondsCDsSavRes},
			{"real_estate", "ui.balance.real_estate", reRes},
			{"businesses", "ui.balance.businesses", bizRes},
			{"retirement", "ui.balance.retirement", retRes},
			{"alternatives", "ui.balance.alternatives", altRes},
			{"collectibles", "ui.balance.collectibles", itemRes},
		}
		for _, b := range buckets {
			lbl := e.RenderTextRef(lang, kernel.NewTextRef(b.key, nil))
			pct := 0.0
			if totalAssets > 0 && b.amt > 0 {
				pct = (float64(b.amt) / float64(totalAssets)) * 100.0
			}
			out.Items = append(out.Items, map[string]any{
				"id":     b.id,
				"label":  lbl,
				"amount": e.wireMoneyPreferLocal(b.amt, resCcy, localCcy),
				"pct":    math.Round(pct*10) / 10,
			})
		}

	case "query.tax_breakdown":
		actor, pc, city, cc, errCtx := e.activeActorContext(ws)
		if errCtx != nil {
			return out, fmt.Errorf("tax breakdown context: %w", errCtx)
		}
		mkts := e.QueryMarkets(lang, 0, 1)
		mob := e.QueryMobilityOverview(lang, "")
		scaledMed := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		var grossSalary, incomeTax kernel.Amount
		if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
			grossSalary, incomeTax = e.monthlyIncomeAndTaxLocal(ws, pc, car, cc)
		}
		effRate := 0.0
		if grossSalary > 0 {
			effRate = (float64(incomeTax) / float64(grossSalary)) * 100.0
		}
		regime := strings.ToLower(strings.TrimSpace(cc.TaxRegime))
		if regime == "" {
			regime = "progressive_oecd"
		}
		baseRate := cc.IncomeTaxRate
		if baseRate > 0.65 {
			baseRate = 0.65
		}
		out.Meta["country_iso3"] = cc.ISO3
		out.Meta["currency"] = cc.Currency
		out.Meta["tax_regime"] = regime
		out.Meta["tax_regime_text"] = mob.TaxRegimeText
		out.Meta["base_rate_pct"] = math.Round(baseRate*1000) / 10
		out.Meta["effective_pit_pct"] = math.Round(effRate*10) / 10
		out.Meta["gross_salary"] = e.WireMoney(grossSalary, cc.Currency)
		out.Meta["monthly_pit"] = e.WireMoney(incomeTax, cc.Currency)
		cgtBD := modern.EstimateCapitalGainsTaxBreakdown(ws, e.Components, pc, cc, 1_000_000, 24, false, false)
		out.Meta["cap_gains_rate_pct"] = math.Round(cgtBD.EffectiveRate*1000) / 10
		out.Meta["ytd_realized_pnl"] = e.WireMoney(mkts.YTDRealizedPnLLocal, cc.Currency)
		out.Meta["ytd_realized_gain"] = e.WireMoney(mkts.YTDRealizedGainLocal, cc.Currency)
		out.Meta["ytd_realized_loss"] = e.WireMoney(mkts.YTDRealizedLossLocal, cc.Currency)
		out.Meta["loss_carryforward"] = e.WireMoney(mkts.LossCarryforwardLocal, cc.Currency)
		out.Meta["wash_sale_locks"] = mkts.WashSaleLocksCount
		out.Meta["tax_year"] = mkts.TaxYear
		out.Meta["expat_flat_rate_pct"] = math.Round(mob.ExpatFlatTaxRate*1000) / 10
		out.Meta["expat_months_left"] = mob.ExpatTaxMonthsLeft

		b1 := scaledMed / 2
		b2 := (scaledMed * 3) / 2
		b3 := scaledMed * 4
		rates := [4]float64{
			math.Min(0.55, baseRate*0.20),
			math.Min(0.55, baseRate*0.70),
			math.Min(0.55, baseRate*1.20),
			math.Min(0.58, baseRate*1.55),
		}
		switch regime {
		case "zero_pit":
			rates = [4]float64{0, 0, 0, 0}
		case "flat_tax":
			rates = [4]float64{baseRate, baseRate, baseRate, baseRate}
		}
		bounds := [4][2]kernel.Amount{{0, b1}, {b1, b2}, {b2, b3}, {b3, 0}}
		for i := range 4 {
			lo, hi := bounds[i][0], bounds[i][1]
			var taxable, taxAmt kernel.Amount
			if grossSalary > lo {
				upper := grossSalary
				if i < 3 && hi > 0 && hi < upper {
					upper = hi
				}
				taxable = upper - lo
				if taxable > 0 {
					bps := int64(math.Round(rates[i] * 10_000))
					if tAmt, errM := kernel.MulDiv(taxable, bps, 10_000); errM == nil {
						taxAmt = tAmt
					}
				}
			}
			out.Items = append(out.Items, map[string]any{
				"bracket":      i + 1,
				"min_local":    e.WireMoney(lo, cc.Currency),
				"max_local":    e.WireMoney(hi, cc.Currency),
				"open_top":     i == 3,
				"rate_pct":     math.Round(rates[i]*1000) / 10,
				"taxable":      e.WireMoney(taxable, cc.Currency),
				"tax_due":      e.WireMoney(taxAmt, cc.Currency),
				"active_slice": taxable > 0,
			})
		}

	case "query.loans":
		loans := e.QueryLoans(lang)
		out.Meta["count"] = len(loans)
		e.populateWireLoansMeta(loans, &out)
		for _, ln := range loans {
			out.Items = append(out.Items, map[string]any{
				"loan_id":          wire.NewEntityIDStr(ln.LoanID),
				"loan_kind":        ln.LoanKind,
				"label":            ln.LoanKindText,
				"rate_type":        ln.RateType,
				"rate_type_text":   ln.RateTypeText,
				"collateral_id":    wire.NewEntityIDStr(ln.CollateralEntityID),
				"collateral_name":  ln.CollateralName,
				"currency":         ln.Currency,
				"original":         e.WireMoney(ln.OriginalPrincipal, ln.Currency),
				"remaining":        e.WireMoney(ln.RemainingPrincipal, ln.Currency),
				"credit_limit":     e.WireMoney(ln.CreditLimit, ln.Currency),
				"monthly_payment":  e.WireMoney(ln.MonthlyPaymentLocal, ln.Currency),
				"annual_rate_pct":  math.Round(ln.AnnualRate*10000) / 100,
				"pmi_spread_pct":   math.Round(ln.PMISpread*10000) / 100,
				"remaining_months": ln.RemainingMonths,
				"can_refinance":    ln.CanRefinance,
				"refi_reason":      ln.RefiBlockReason,
				"margin_calls":     ln.MarginCallCount,
			})
		}

	case "query.mobility":
		var req struct {
			TargetISO3 string `json:"target_iso3"`
		}
		if len(params) > 0 {
			_ = json.Unmarshal(params, &req)
		}
		mob := e.QueryMobilityOverview(lang, req.TargetISO3)
		out.Meta["target_iso3"] = mob.TargetISO3
		out.Meta["target_name"] = mob.TargetName
		out.Meta["passports"] = mob.Passports
		out.Meta["tax_residency_iso3"] = mob.TaxResidencyISO3
		out.Meta["tax_regime_text"] = mob.TaxRegimeText
		out.Meta["presence_in_target"] = mob.PresenceInTarget
		out.Meta["stay_months"] = mob.StayMonthsInTarget
		out.Meta["pr_req_months"] = mob.PRReqMonths
		out.Meta["nat_req_months"] = mob.NatReqMonths
		out.Meta["is_citizen"] = mob.IsCitizen
		out.Meta["dual_allowed"] = mob.DualAllowed
		out.Meta["mnc_group"] = mob.MNCGroupName
		out.Meta["active_course_lang"] = mob.ActiveCourseLangName
		out.Meta["visas"] = mob.ActiveVisas
		out.Meta["languages"] = mob.Languages
		wv := e.QueryWorld(lang)
		relCities := make([]map[string]any, 0, len(wv.Cities))
		for _, cr := range wv.Cities {
			relCities = append(relCities, map[string]any{
				"city_id":          wire.NewEntityIDStr(cr.CityID),
				"def_id":           cr.DefID,
				"name":             cr.Name,
				"country_iso3":     cr.CountryISO3,
				"is_current":       cr.IsCurrent,
				"move_cost_text":   cr.MoveCostText,
				"visa_status_text": cr.VisaStatusText,
				"eligible_now":     cr.EligibleNow,
				"block_reason":     cr.BlockReason,
				"can_request_ict":  cr.CanRequestICT,
			})
		}
		out.Meta["relocate_cities"] = relCities
		for _, p := range mob.Pathways {
			out.Items = append(out.Items, map[string]any{
				"command_type": p.CommandType,
				"kind":         p.Kind,
				"name":         p.Name,
				"fee_text":     p.FeeText,
				"min_capital":  p.MinCapitalText,
				"odds_text":    stripTUIBrackets(p.OddsText),
				"eligible":     p.Eligible,
				"blocked":      p.BlockedReason,
				"already_held": p.AlreadyHeld,
				"is_closed":    p.IsClosed,
			})
		}

	case "query.estate":
		est := e.QueryEstateOverview(lang)
		out.Meta["iso3"] = est.ISO3
		out.Meta["heirship_label"] = est.HeirshipLabel
		out.Meta["will_preset"] = est.WillPreset
		out.Meta["will_preset_label"] = est.WillPresetLabel
		out.Meta["probate_pct"] = est.ProbatePct
		out.Meta["inheritance_tax_pct"] = math.Round(est.InheritanceTaxRate*1000) / 10
		out.Meta["primary_heir_id"] = wire.NewEntityIDStr(est.PrimaryHeirID)
		out.Meta["primary_heir_name"] = est.PrimaryHeirName
		out.Meta["guardian_name"] = est.GuardianName
		out.Meta["est_estate_tax"] = e.WireMoney(est.EstEstateTaxLocal, est.Currency)
		out.Meta["est_probate_fee"] = e.WireMoney(est.EstProbateFeeLocal, est.Currency)
		out.Meta["term_life_active"] = est.TermLifeActive
		out.Meta["term_life_face"] = e.WireMoney(est.TermLifeFaceLocal, est.Currency)
		out.Meta["term_life_monthly"] = e.WireMoney(est.TermLifeMonthlyLocal, est.Currency)
		out.Meta["can_enroll_term_life"] = est.CanEnrollTermLife
		out.Meta["custody_summary"] = est.CustodySummaryText
		out.Meta["has_living_child"] = len(est.ChildTrusts) > 0
		out.Meta["foundation_min_local"] = e.WireMoney(est.FoundationMinLocal, est.Currency)
		out.Meta["civil_will_opt_out"] = est.CivilWillOptOut
		out.Meta["charity_share_bps"] = est.CharityShareBps
		guardCands := make([]map[string]any, 0, len(est.GuardianCandidates))
		for _, g := range est.GuardianCandidates {
			guardCands = append(guardCands, map[string]any{
				"entity_id": wire.NewEntityIDStr(g.PersonID),
				"name":      g.Name,
				"relation":  g.RelationText,
			})
		}
		out.Meta["guardian_candidates"] = guardCands
		estBiz := make([]map[string]any, 0, len(est.BusinessHandoverRows))
		for _, b := range est.BusinessHandoverRows {
			estBiz = append(estBiz, map[string]any{
				"entity_id": wire.NewEntityIDStr(b.BusinessID),
				"name":      b.Name,
				"heir_id":   entityIDOrEmpty(b.HeirGMID),
				"heir_name": b.HeirGMName,
			})
		}
		out.Meta["businesses"] = estBiz
		for _, h := range est.HeirCandidates {
			out.Items = append(out.Items, map[string]any{
				"group":     "heir",
				"entity_id": wire.NewEntityIDStr(h.PersonID),
				"name":      h.Name,
				"relation":  h.RelationText,
				"is_child":  h.IsChild,
				"age_years": h.AgeYears,
			})
		}

	case "query.family_tree":
		ft := e.QueryFamilyTree(lang)
		out.Meta["dynasty_gen"] = ft.DynastyGeneration
		out.Meta["dynasty_surname"] = ft.DynastySurname
		out.Meta["founder_name"] = ft.FounderName
		out.Meta["living_count"] = ft.LivingCount
		out.Meta["deceased_count"] = ft.DeceasedCount
		out.Meta["heirloom_count"] = ft.HeirloomCount
		out.Meta["heirloom_resale"] = ft.HeirloomResaleText
		ancs := make([]map[string]any, 0, len(ft.Ancestors))
		for _, a := range ft.Ancestors {
			ancs = append(ancs, map[string]any{
				"entity_id":  wire.NewEntityIDStr(a.EntityID),
				"generation": a.Generation,
				"name":       a.Name,
				"lifespan":   a.LifespanText,
				"cause":      a.DeathCauseText,
				"final_nw":   a.FinalNetWorthText,
				"career":     a.CareerText,
				"country":    a.CountryName,
			})
		}
		out.Meta["ancestors"] = ancs
		ftEdges := make([]map[string]any, 0, len(ft.Edges))
		for _, ed := range ft.Edges {
			ftEdges = append(ftEdges, map[string]any{
				"from_id": wire.NewEntityIDStr(ed.FromID),
				"to_id":   wire.NewEntityIDStr(ed.ToID),
				"kind":    ed.Kind,
				"stage":   ed.Stage,
				"tags":    ed.Tags,
			})
		}
		out.Meta["edges"] = ftEdges
		for _, n := range ft.Nodes {
			parentStrs := make([]wire.EntityIDStr, 0, len(n.ParentIDs))
			for _, pid := range n.ParentIDs {
				parentStrs = append(parentStrs, wire.NewEntityIDStr(pid))
			}
			out.Items = append(out.Items, map[string]any{
				"entity_id":               wire.NewEntityIDStr(n.PersonID),
				"parent_ids":              parentStrs,
				"tier":                    n.Tier,
				"tier_label":              n.TierLabel,
				"name":                    n.Name,
				"relation":                n.Relation,
				"relation_text":           n.RelationText,
				"stage":                   n.Stage,
				"stage_text":              n.StageText,
				"bio_sex":                 n.BioSex,
				"birth_year":              n.BirthYear,
				"death_year":              n.DeathYear,
				"death_cause":             n.DeathCause,
				"age_years":               n.AgeYears,
				"alive":                   n.Alive,
				"is_active":               n.IsActiveActor,
				"city":                    n.CityName,
				"occupation":              n.OccupationText,
				"spouse_name":             n.SpouseName,
				"children_count":          n.ChildrenCount,
				"trust":                   math.Round(n.Trust),
				"traits":                  n.Traits,
				"typology_fog_tier":       n.TypologyFogTier,
				"typology_badge":          n.TypologyBadge,
				"typology_color_hex":      n.TypologyColorHex,
				"typology_archetype":      n.TypologyArchetype,
				"typology_archetype_name": n.TypologyArchetypeName,
				"typology_axes":           n.TypologyAxes,
			})
		}

	case "query.markets_extended":
		mkts := e.QueryMarkets(lang, 0, 20)
		out.Meta["angel_accredited"] = mkts.AngelAccredited
		out.Meta["lp_qualified"] = mkts.LPQualified
		out.Meta["investor_contacts"] = mkts.InvestorContactCount
		out.Meta["offshore_balance"] = e.WireMoney(mkts.OffshoreBalanceUSD, resCcy)
		out.Meta["offshore_rate_pct"] = math.Round(mkts.OffshoreAnnualRate*1000) / 10
		out.Meta["cd_quotes"] = mkts.CDQuotes
		for _, b := range mkts.Bonds {
			out.Items = append(out.Items, map[string]any{
				"group":        "bond",
				"country_id":   wire.NewEntityIDStr(b.CountryID),
				"country_name": b.CountryName,
				"iso3":         b.ISO3,
				"yield_1y":     math.Round(b.LiveYield1Y*10000) / 100,
				"yield_5y":     math.Round(b.LiveYield5Y*10000) / 100,
				"yield_10y":    math.Round(b.LiveYield10Y*10000) / 100,
				"owned_value":  e.WireMoney(b.OwnedMarketValue, b.Currency),
				"bond_id":      wire.NewEntityIDStr(b.BondEntityID),
			})
		}
		for _, d := range mkts.Deposits {
			out.Items = append(out.Items, map[string]any{
				"group":        "deposit",
				"deposit_id":   wire.NewEntityIDStr(d.DepositID),
				"country_name": d.CountryName,
				"iso3":         d.ISO3,
				"principal":    e.WireMoney(d.Principal, d.Currency),
				"accrued":      e.WireMoney(d.AccruedInterest, d.Currency),
				"annual_rate":  math.Round(d.AnnualRate*10000) / 100,
				"tenor_months": d.TenorMonths,
				"maturity":     d.MaturityTick,
			})
		}
		for _, ao := range mkts.AngelOffers {
			out.Items = append(out.Items, map[string]any{
				"group":          "angel_offer",
				"slot":           ao.Slot,
				"offer_slot":     ao.Slot,
				"deal_name":      ao.DealName,
				"sector":         ao.SectorText,
				"min_ticket":     ao.MinTicketText,
				"max_ticket":     ao.MaxTicketText,
				"min_ticket_usd": int64(ao.MinTicketUSD),
				"max_ticket_usd": int64(ao.MaxTicketUSD),
				"maturity_mo":    ao.MaturityMonths,
			})
		}
		for _, lo := range mkts.LPOffers {
			out.Items = append(out.Items, map[string]any{
				"group":          "lp_offer",
				"slot":           lo.Slot,
				"offer_slot":     lo.Slot,
				"fund_name":      lo.FundName,
				"strategy":       lo.StrategyText,
				"sector":         lo.SectorText,
				"min_commit":     lo.MinCommitText,
				"min_commit_usd": int64(lo.MinCommitUSD),
				"max_commit_usd": int64(lo.MaxCommitUSD),
				"lockup_mo":      lo.LockupMonths,
			})
		}

	case "query.parenting":
		pv := e.QueryParentingOverview(lang)
		out.Meta["childcare_tier"] = pv.ChildCareTier
		out.Meta["childcare_tier_text"] = pv.ChildCareTierText
		for _, c := range pv.Children {
			extras := make([]string, len(c.Extracurriculars))
			copy(extras, c.Extracurriculars)
			heritagePlan, pendingMilestones, hasSpecialNeeds := e.childExtraWireFields(c.ChildID)
			out.Items = append(out.Items, map[string]any{
				"child_id":           wire.NewEntityIDStr(c.ChildID),
				"name":               c.Name,
				"age_years":          c.AgeYears,
				"school_plan":        c.SchoolPlanText,
				"school_plan_id":     c.SchoolPlan,
				"focus":              c.Focus,
				"focus_text":         c.FocusText,
				"extras":             c.ExtraTexts,
				"extracurriculars":   extras,
				"heritage_plan":      heritagePlan,
				"pending_milestones": pendingMilestones,
				"has_special_needs":  hasSpecialNeeds,
				"involvement":        math.Round(c.ParentInvolvement),
				"trust":              math.Round(c.RelationshipTrust),
				"aptitudes":          c.ObservedAptitudes,
				"mentor_cd":          c.MentorCooldownLeft,
			})
		}

	case "query.elder_care":
		ev := e.QueryElderCareOverview(lang)
		out.Meta["actor_age"] = ev.ActorAge
		out.Meta["self_care_mode"] = ev.SelfCareMode
		out.Meta["self_care_mode_text"] = ev.SelfCareModeText
		out.Meta["self_care_cost"] = ev.SelfCareCostText
		out.Meta["self_care_quality"] = math.Round(ev.SelfCareQuality * 100)
		out.Meta["physio_active"] = ev.PhysioActive
		recOffers := make([]map[string]any, 0, 1)
		if ev.ReciprocalOffer != nil {
			ro := ev.ReciprocalOffer
			recOffers = append(recOffers, map[string]any{
				"child_id":       wire.NewEntityIDStr(ro.ChildID),
				"child_name":     ro.ChildName,
				"offer_text":     formatReciprocalOfferText(ro),
				"mode":           ro.Mode,
				"cost_share_pct": ro.CostSharePct,
				"accepted":       ro.Accepted,
			})
		}
		out.Meta["reciprocal_offers"] = recOffers
		for _, p := range ev.Parents {
			out.Items = append(out.Items, map[string]any{
				"parent_id":    wire.NewEntityIDStr(p.ParentID),
				"name":         p.Name,
				"age_years":    p.AgeYears,
				"city":         p.CityName,
				"care_need":    p.CareNeedText,
				"care_mode":    p.CareMode,
				"care_mode_tx": p.CareModeText,
				"care_quality": math.Round(p.CareQuality * 100),
				"monthly_cost": p.MonthlyCostText,
			})
		}

	case "query.family_plan":
		fp := e.QueryFamilyPlanOverview(lang)
		out.Meta["can_start_ivf"] = fp.CanStartIVF
		out.Meta["ivf_cost"] = fp.IVFCostText
		out.Meta["has_active_ivf"] = fp.HasActiveIVF
		out.Meta["ivf_months_left"] = fp.IVFMonthsLeft
		out.Meta["can_start_surrogacy"] = fp.CanStartSurrogacy
		out.Meta["surrogacy_cost"] = fp.SurrogacyCostText
		out.Meta["has_active_surrogacy"] = fp.HasActiveSurrogacy
		out.Meta["has_active_adoption"] = fp.HasActiveAdoption
		out.Meta["adoption_months_left"] = fp.AdoptionMonthsLeft
		out.Meta["can_preserve_fertility"] = fp.CanPreserveFertility
		out.Meta["preserve_cost"] = fp.PreserveCostText
		onParentalLeave := false
		parentalLeaveMonths := 0
		contraceptionStance := modern.ContraceptionNone
		if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
			if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
				if pc.ParentalLeaveUntilTick > ws.Clock.Tick {
					onParentalLeave = true
					parentalLeaveMonths = int(pc.ParentalLeaveUntilTick - ws.Clock.Tick)
				}
				contraceptionStance = modern.NormalizeContraceptionStance(pc.ContraceptionStance)
			}
		}
		out.Meta["on_parental_leave"] = onParentalLeave
		out.Meta["parental_leave_months_left"] = parentalLeaveMonths
		out.Meta["contraception_stance"] = contraceptionStance
		out.Meta["contraception_text"] = e.RenderTextRef(lang, kernel.NewTextRef("modern.contraception."+contraceptionStance, nil))

	case "query.social_hub":
		sv := e.QuerySocial(lang)
		out.Meta["gift_cost_text"] = sv.GiftCostText
		out.Meta["can_afford_gift"] = sv.CanAffordGift
		out.Meta["household_finance_mode"] = sv.HouseholdFinanceMode
		out.Meta["household_finance_mode_text"] = sv.HouseholdFinanceModeText
		out.Meta["committed_partner_count"] = sv.CommittedPartnerCount
		out.Meta["has_active_affair"] = sv.HasActiveAffair
		out.Meta["city_hub_text"] = sv.CityHubText
		out.Meta["marital_prop_text"] = sv.MaritalPropText
		out.Meta["divorce_access_text"] = sv.DivorceAccessText
		out.Meta["circle_priorities"] = sv.CirclePriorities
		out.Meta["dating_profile"] = map[string]any{
			"active":               sv.DatingProfile.Active,
			"paused_for_exclusive": sv.DatingProfile.PausedForExclusive,
			"platform":             sv.DatingProfile.PlatformStyle,
			"platform_text":        sv.DatingProfile.PlatformText,
			"intent":               sv.DatingProfile.Intent,
			"intent_text":          sv.DatingProfile.IntentText,
			"boost_active":         sv.DatingProfile.BoostActive,
			"boost_fee_text":       sv.DatingProfile.BoostFeeText,
			"active_matches":       sv.DatingProfile.ActiveMatchCount,
			"match_cap":            sv.DatingProfile.MaxMatchCount,
			"eligible":             sv.DatingProfile.Eligible,
			"block_reason":         sv.DatingProfile.BlockReason,
		}
		encodeContact := func(group string, r SocialContactRow) map[string]any {
			acts := make([]map[string]any, 0, len(r.AvailableActions))
			for _, a := range r.AvailableActions {
				var payloadObj any
				if len(a.Payload) > 0 {
					_ = json.Unmarshal(a.Payload, &payloadObj)
				}
				acts = append(acts, map[string]any{
					"kind":            a.Kind,
					"command_type":    a.CommandType,
					"title":           a.Title,
					"badge_text":      stripTUIBrackets(a.BadgeText),
					"enabled":         a.Enabled,
					"duration_months": a.DurationMonths,
					"payload":         payloadObj,
				})
			}
			factors := make([]map[string]any, 0, len(r.CompatFactors))
			for _, f := range r.CompatFactors {
				factors = append(factors, map[string]any{
					"key":        f.Key,
					"label":      f.Label,
					"delta":      f.Delta,
					"delta_text": f.DeltaText,
				})
			}
			return map[string]any{
				"group":                   group,
				"person_id":               uint64(r.PersonID),
				"entity_id":               wire.NewEntityIDStr(r.PersonID),
				"name":                    r.Name,
				"nationality":             r.Nationality,
				"gender":                  r.Gender,
				"gender_text":             r.GenderText,
				"orientation":             r.Orientation,
				"orientation_text":        r.OrientationText,
				"origin":                  r.Origin,
				"origin_text":             r.OriginText,
				"relation":                r.Relation,
				"relation_text":           r.RelationText,
				"category":                r.Category,
				"category_text":           r.CategoryText,
				"stage":                   r.Stage,
				"stage_text":              r.StageText,
				"age_years":               r.AgeYears,
				"city":                    r.CityName,
				"strength":                math.Round(r.Strength),
				"romance":                 math.Round(r.Romance),
				"strain":                  math.Round(r.Strain),
				"compatibility":           math.Round(r.Compatibility),
				"compat_uncertainty":      math.Round(r.CompatUncertainty),
				"compat_tier":             r.CompatTier,
				"compat_tier_text":        r.CompatTierText,
				"compat_factors":          factors,
				"is_romantic_eligible":    r.IsRomanticEligible,
				"is_same_city":            r.IsSameCity,
				"is_ldr":                  r.IsLDR,
				"stated_intent":           r.StatedIntent,
				"stated_intent_text":      r.StatedIntentText,
				"months_in_stage":         r.MonthsInStage,
				"months_in_romance":       r.MonthsInRomance,
				"can_marry_direct":        r.CanMarryDirect,
				"has_prenup":              r.HasPrenup,
				"in_counseling":           r.InCounseling,
				"has_active_dispute":      r.HasActiveDispute,
				"dispute_topic":           r.DisputeTopic,
				"dispute_topic_text":      r.DisputeTopicText,
				"rel_mode":                r.RelMode,
				"rel_mode_text":           r.RelModeText,
				"is_secret_affair":        r.IsSecretAffair,
				"circle":                  r.Circle,
				"pin_level":               r.PinLevel,
				"pin_level_text":          r.PinLevelText,
				"reach_tier":              r.ReachTierKey,
				"reach_tier_text":         r.ReachTierText,
				"influence":               math.Round(r.Influence),
				"favor_balance":           math.Round(r.FavorBalance),
				"rivalry_score":           math.Round(r.RivalryScore),
				"occupation":              r.OccupationText,
				"school_status":           r.SchoolStatusText,
				"traits":                  r.Traits,
				"traits_text":             r.TraitsText,
				"finances_text":           r.FinancesText,
				"heritage_inline":         r.HeritageInline,
				"belief_summary":          r.BeliefSummary,
				"host_law_chip":           r.HostLawChip,
				"co_parent_name":          r.CoParentName,
				"alive":                   r.Alive,
				"death_cause":             r.DeathCauseText,
				"death_year":              r.DeathYear,
				"typology_fog_tier":       r.TypologyFogTier,
				"typology_badge":          r.TypologyBadge,
				"typology_color_hex":      r.TypologyColorHex,
				"typology_archetype":      r.TypologyArchetype,
				"typology_archetype_name": r.TypologyArchetypeName,
				"typology_axes":           r.TypologyAxes,
				"available_actions":       acts,
			}
		}
		for _, r := range sv.Contacts {
			out.Items = append(out.Items, encodeContact("contact", r))
		}
		for _, r := range sv.Peers {
			out.Items = append(out.Items, encodeContact("peer", r))
		}
		for _, r := range sv.Memorial {
			out.Items = append(out.Items, encodeContact("memorial", r))
		}

	case "query.civil_legal":
		cl := e.QueryCivilLegal(lang)
		out.Meta["retainer_active"] = cl.RetainerActive
		out.Meta["docket_full"] = cl.DocketFull
		out.Meta["active_judgments"] = cl.ActiveJudgments
		out.Meta["monthly_judgment"] = cl.MonthlyJudgmentText
		out.Meta["active_cases"] = cl.ActiveCases
		out.Meta["file_options"] = cl.FileOptions

	case "query.social_person_detail":
		return e.wireQuerySocialPersonDetail(lang, params, out)

	case "query.in_progress":
		procs := e.QueryActiveProcesses(lang)
		out.Meta["count"] = len(procs)
		for _, p := range procs {
			out.Items = append(out.Items, map[string]any{
				"id":               p.ID,
				"kind":             p.Kind,
				"domain":           p.Domain,
				"title":            p.Title,
				"subtitle":         p.Subtitle,
				"months_elapsed":   p.MonthsElapsed,
				"months_total":     p.MonthsTotal,
				"months_remaining": p.MonthsRemaining,
				"eta_date":         p.ETADate,
				"cancellable":      p.Cancellable,
				"cancel_cmd":       p.CancelCmd,
				"cancel_payload":   p.CancelPayload,
				"route_tab":        p.RouteTab,
			})
		}

	case "query.planned_actions":
		planned := e.QueryPlannedActions(lang)
		out.Meta["count"] = len(planned)
		for _, pa := range planned {
			out.Items = append(out.Items, map[string]any{
				"id":               pa.ID,
				"command_type":     pa.CommandType,
				"title":            pa.Title,
				"subtitle":         pa.Subtitle,
				"queued_at_tick":   pa.QueuedAtTick,
				"execute_at_tick":  pa.ExecuteAtTick,
				"lead_months":      pa.LeadMonths,
				"months_elapsed":   pa.MonthsElapsed,
				"months_remaining": pa.MonthsRemaining,
				"eta_date":         pa.ETADate,
				"route_tab":        pa.RouteTab,
				"cancellable":      pa.Cancellable,
			})
		}

	case "query.credentials":
		cv := e.QueryCredentials(lang, true)
		out.Meta["country_iso3"] = cv.CountryISO3
		// PT-28: Deduplicate owned credentials by def_id so driver_license / licenses never appear twice.
		seenCredDef := make(map[string]bool, len(cv.Licenses)+len(cv.Certifications)+len(cv.OwnedCredentials))
		for _, l := range cv.Licenses {
			if seenCredDef[l.DefID] {
				continue
			}
			seenCredDef[l.DefID] = true
			out.Items = append(out.Items, map[string]any{
				"group":           "license",
				"def_id":          l.DefID,
				"name":            l.Name,
				"price":           e.WireMoney(l.PriceLocal, cv.CashCurrency),
				"owned":           l.AlreadyOwned,
				"blocked":         l.EligibilityBlocked,
				"reason":          l.EligibilityReason,
				"eligible_now":    !l.AlreadyOwned && !l.EligibilityBlocked && l.CooldownMonths == 0,
				"exam_odds":       l.ExamOdds,
				"cooldown_months": l.CooldownMonths,
				"needs_recert":    l.NeedsRecert,
				"relevant":        l.Relevant,
			})
		}
		for _, c := range cv.Certifications {
			if seenCredDef[c.DefID] {
				continue
			}
			seenCredDef[c.DefID] = true
			out.Items = append(out.Items, map[string]any{
				"group":           "cert",
				"def_id":          c.DefID,
				"name":            c.Name,
				"price":           e.WireMoney(c.PriceLocal, cv.CashCurrency),
				"owned":           c.AlreadyOwned,
				"blocked":         c.EligibilityBlocked,
				"reason":          c.EligibilityReason,
				"eligible_now":    !c.AlreadyOwned && !c.EligibilityBlocked && c.CooldownMonths == 0,
				"exam_odds":       c.ExamOdds,
				"cooldown_months": c.CooldownMonths,
				"needs_recert":    c.NeedsRecert,
				"relevant":        c.Relevant,
			})
		}
		for _, o := range cv.OwnedCredentials {
			if seenCredDef[o.DefID] {
				continue
			}
			seenCredDef[o.DefID] = true
			out.Items = append(out.Items, map[string]any{
				"group":           "owned",
				"def_id":          o.DefID,
				"name":            o.Name,
				"category":        o.CategoryText,
				"owned":           true,
				"eligible_now":    false,
				"exam_odds":       0.0,
				"cooldown_months": 0,
				"needs_recert":    false,
				"relevant":        true,
			})
		}

	case "query.subscriptions":
		sv := e.QuerySubscriptions(lang)
		out.Meta["healthcare_regime"] = sv.HealthcareRegimeText
		out.Meta["total_monthly"] = sv.TotalMonthlyText
		for _, a := range sv.ActivePlans {
			out.Items = append(out.Items, map[string]any{
				"group": "active", "entity_id": wire.NewEntityIDStr(a.EntityID), "def_id": a.DefID, "name": a.Name, "category": a.Category, "slot": a.Slot, "upkeep": a.UpkeepText,
			})
		}
		for _, c := range sv.Catalog {
			out.Items = append(out.Items, map[string]any{
				"group": "catalog", "def_id": c.DefID, "name": c.Name, "category": c.Category, "slot": c.Slot, "upkeep": e.WireMoney(c.UpkeepLocal, sv.CashCurrency), "owned": c.AlreadyOwned || c.SubscriptionActive, "blocked": c.EligibilityBlocked, "reason": c.EligibilityReason,
			})
		}

	case "query.lifestyle":
		opts := e.QueryLifestyleOptions(lang)
		for _, o := range opts {
			out.Items = append(out.Items, map[string]any{
				"tier":         o.Tier,
				"label":        o.Label,
				"monthly_cost": o.MonthlyCostText,
				"bw_cost":      o.BWCost,
				"stress_delta": o.StressDelta,
				"health_cue":   o.HealthCueText,
				"rep_cue":      o.RepCueText,
				"current":      o.Current,
				"unaffordable": o.Unaffordable,
				"age_locked":   o.AgeLocked,
			})
		}

	case "query.travel":
		dests := e.QueryTravelCatalog(lang)
		for _, d := range dests {
			out.Items = append(out.Items, map[string]any{
				"iso3":          d.ISO3,
				"country":       d.CountryName,
				"visa_required": d.VisaRequired,
				"is_domestic":   d.IsDomestic,
				"visited":       d.Visited,
				"cost_text":     d.BaseCostText,
			})
		}

	case "query.world_news":
		newsCtx := e.buildActorNewsContext()
		var news []kernel.ChronicleEntry
		for _, ce := range ws.Chronicle {
			if kernel.IsWorldNewsEntry(ce) {
				news = append(news, ce)
			}
		}
		out.Meta["total"] = len(news)
		if len(news) > 60 {
			news = news[len(news)-60:]
		}
		for i := len(news) - 1; i >= 0; i-- {
			ce := news[i]
			cls := e.ClassifyChronicleEntryForActor(ce, newsCtx)
			item := map[string]any{
				"seq":           ce.Seq,
				"tick":          ce.Tick,
				"date":          ws.Clock.FormatLang(ce.Tick, lang),
				"category":      ce.Category,
				"key":           ce.Text.Key,
				"text":          e.RenderTextRef(lang, ce.Text),
				"scope":         cls.Scope,
				"sentiment":     cls.Sentiment,
				"importance":    cls.Importance,
				"domain":        cls.Domain,
				"world_news":    cls.WorldNews,
				"affects_actor": e.isWorldNewsRelevantToActor(ce, newsCtx),
			}
			if cls.CountryID != 0 {
				item["country_id"] = wire.NewEntityIDStr(cls.CountryID)
			}
			out.Items = append(out.Items, item)
		}

	case "query.creative_studio":
		st := e.QueryCreativeStudio(lang)
		localCcy := e.actorLocalCurrency()
		out.Meta["unlocked"] = st.Unlocked
		out.Meta["active_bandwidth"] = st.ActiveBandwidth
		out.Meta["total_royalties"] = e.wireMoneyPreferLocal(st.TotalRoyaltiesUSD, resCcy, localCcy)
		out.Meta["total_awards"] = st.TotalAwards
		out.Meta["buyout_value"] = e.wireMoneyPreferLocal(st.BuyoutValueUSD, resCcy, localCcy)
		if st.Channel != nil {
			out.Meta["channel"] = map[string]any{
				"active":         st.Channel.Active,
				"niche":          st.Channel.Niche,
				"niche_label":    st.ChannelNicheLabel,
				"policy":         st.Channel.Policy,
				"policy_label":   st.ChannelPolicyText,
				"subscribers":    st.Channel.Subscribers,
				"momentum":       st.Channel.Momentum,
				"total_releases": st.Channel.TotalReleases,
				"burnout_streak": st.Channel.BurnoutStreak,
				"ad_rev":         e.wireMoneyPreferLocal(st.Channel.MonthlyAdRevUSD, resCcy, localCcy),
				"sponsor_rev":    e.wireMoneyPreferLocal(st.Channel.MonthlySponsorUSD, resCcy, localCcy),
			}
		}
		if st.ActiveProject != nil {
			out.Meta["active_project"] = map[string]any{
				"id":            st.ActiveProject.ID,
				"medium":        st.ActiveProject.Medium,
				"medium_label":  st.ActiveMediumLabel,
				"budget":        e.wireMoneyPreferLocal(st.ActiveProject.BudgetUSD, resCcy, localCcy),
				"months_done":   st.ActiveProject.MonthsDone,
				"months_total":  st.ActiveProject.MonthsTotal,
				"quality_score": st.ActiveProject.QualityScore,
			}
		}
		projOpts := make([]map[string]any, 0, len(st.ProjectOptions))
		for _, opt := range st.ProjectOptions {
			projOpts = append(projOpts, map[string]any{
				"medium":         opt.Medium,
				"label":          opt.Label,
				"min_budget":     e.wireMoneyPreferLocal(opt.MinBudgetUSD, resCcy, localCcy),
				"max_budget":     e.wireMoneyPreferLocal(opt.MaxBudgetUSD, resCcy, localCcy),
				"min_budget_usd": int64(opt.MinBudgetUSD),
				"months":         opt.Months,
				"bandwidth_cost": opt.BandwidthCost,
				"can_start":      opt.CanStart,
			})
		}
		out.Meta["project_options"] = projOpts
		out.Meta["channel_policies"] = st.ChannelPolicies
		out.Meta["channel_niches"] = st.ChannelNiches
		out.Meta["idol"] = map[string]any{
			"active":               st.Idol.Active,
			"stage":                st.Idol.Stage,
			"stage_label":          st.Idol.StageLabel,
			"agency_tier":          st.Idol.AgencyTier,
			"agency_label":         st.Idol.AgencyLabel,
			"vocal_skill":          st.Idol.VocalSkill,
			"dance_skill":          st.Idol.DanceSkill,
			"trainee_debt":         e.WireMoney(st.Idol.TraineeDebtUSD, resCcy),
			"trainee_months":       st.Idol.TraineeMonths,
			"contract_months_left": st.Idol.ContractMonthsLeft,
			"fanclub_size":         st.Idol.FanclubSize,
			"comebacks_count":      st.Idol.ComebacksCount,
			"touring_revenue":      e.WireMoney(st.Idol.TouringRevenueUSD, resCcy),
			"scrutiny_heat":        st.Idol.ScrutinyHeat,
			"post_idol_track":      st.Idol.PostIdolTrack,
			"can_audition":         st.Idol.CanAudition,
			"can_debut":            st.Idol.CanDebut,
			"can_comeback":         st.Idol.CanComeback,
		}
		out.Meta["symphony"] = map[string]any{
			"active":             st.Symphony.Active,
			"chair_rank":         st.Symphony.ChairRank,
			"chair_label":        st.Symphony.ChairLabel,
			"instrument":         st.Symphony.Instrument,
			"orchestra_tier":     st.Symphony.OrchestraTier,
			"tier_label":         st.Symphony.TierLabel,
			"auditions_passed":   st.Symphony.AuditionsPassed,
			"concerts_played":    st.Symphony.ConcertsPlayed,
			"conservatory_bonus": st.Symphony.ConservatoryBonus,
			"monthly_stipend":    e.WireMoney(st.Symphony.MonthlyStipendUSD, resCcy),
			"lifetime_earnings":  e.WireMoney(st.Symphony.LifetimeEarningsUSD, resCcy),
			"can_audition":       st.Symphony.CanAudition,
		}
		for _, w := range st.Catalog {
			out.Items = append(out.Items, map[string]any{
				"id":               w.ID,
				"medium":           w.Medium,
				"medium_label":     w.MediumLabel,
				"release_age":      w.ReleaseAge,
				"quality_score":    w.QualityScore,
				"award_tier":       w.AwardTier,
				"award_label":      w.AwardLabel,
				"monthly_royalty":  e.WireMoney(w.MonthlyRoyaltyUSD, resCcy),
				"lifetime_revenue": e.WireMoney(w.LifetimeRevenueUSD, resCcy),
				"rights_sold":      w.RightsSold,
			})
		}

	case "query.life_reflection":
		rf := e.QueryLifeReflection(lang)
		out.Meta["birth_country_iso3"] = rf.BirthCountryISO3
		out.Meta["birth_country_name"] = rf.BirthCountryName
		out.Meta["age_years"] = rf.AgeYears
		out.Meta["birth_life_expectancy"] = rf.BirthLifeExpectancy
		out.Meta["birth_upper_sec_rate"] = rf.BirthUpperSecRate
		out.Meta["birth_income_gini"] = rf.BirthIncomeGini
		out.Meta["countries_visited"] = rf.CountriesVisited
		out.Meta["memory_anchors_total"] = rf.MemoryAnchorsTotal
		out.Meta["memory_anchors_echoed"] = rf.MemoryAnchorsEchoed
		out.Meta["creative_works_count"] = rf.CreativeWorksCount
		out.Meta["creative_awards_count"] = rf.CreativeAwardsCount
		out.Meta["local_hall_runs_count"] = rf.LocalHallRunsCount
		out.Meta["local_hall_wealth_pct"] = rf.LocalHallWealthPct
		out.Meta["local_hall_longevity_pct"] = rf.LocalHallLongevityPct
		out.Meta["summary_note"] = rf.SummaryNote
		out.Meta["offline_privacy_footnote"] = rf.OfflinePrivacyFootnote
		out.Meta["album"] = rf.Album
		out.Meta["unachieved_dreams"] = rf.UnachievedDreams
		out.Meta["estranged_kin"] = rf.EstrangedKin
		out.Meta["farewells"] = rf.Farewells
		out.Meta["quirky_trivia"] = rf.QuirkyTrivia
		out.Meta["custom_nickname"] = rf.CustomNickname
		out.Meta["custom_epitaph"] = rf.CustomEpitaph
		out.Meta["heir_letter"] = rf.HeirLetter
		out.Meta["funeral_wishes"] = rf.FuneralWishes
		out.Meta["crisis_helplines"] = rf.CrisisHelplines
		out.Meta["cohort_peers"] = rf.CohortPeers
		out.Meta["humanitarian_ngos"] = rf.HumanitarianNGOs
		out.Meta["biography_prompt"] = rf.BiographyPrompt
		out.Meta["plain_text_summary"] = rf.PlainTextSummary
		for _, m := range rf.Metrics {
			out.Items = append(out.Items, map[string]any{
				"id":             m.ID,
				"label":          m.Label,
				"actor_value":    m.ActorValue,
				"benchmark_text": m.BenchmarkText,
				"delta_text":     m.DeltaText,
				"source_note":    m.SourceNote,
				"score_pct":      m.ScorePct,
			})
		}

	case "query.hall_of_fame_summary":
		var req struct {
			Filter string `json:"filter"`
			Sort   string `json:"sort"`
			Search string `json:"search"`
			Offset int    `json:"offset"`
			Limit  int    `json:"limit"`
		}
		if len(params) > 0 {
			_ = json.Unmarshal(params, &req)
		}
		sum := e.QueryHallOfFameSummary(req.Filter, req.Sort, req.Search, req.Offset, req.Limit)
		out.Meta["total_lives"] = sum.TotalLives
		out.Meta["filtered_lives"] = sum.FilteredLives
		out.Meta["offset"] = sum.Offset
		out.Meta["limit"] = sum.Limit
		out.Meta["average_age"] = sum.AverageAge
		out.Meta["max_age"] = sum.MaxAge
		out.Meta["highest_net_worth"] = e.WireMoney(sum.HighestNetWorthUSD, resCcy)
		out.Meta["total_charity"] = e.WireMoney(sum.TotalCharityUSD, resCcy)
		out.Meta["max_dynasty_gen"] = sum.MaxDynastyGen
		out.Meta["unique_birth_countries"] = sum.UniqueBirthCountries
		out.Meta["ironman_runs"] = sum.IronmanRuns
		out.Meta["gold_medals"] = sum.GoldMedals
		for _, r := range sum.Entries {
			out.Items = append(out.Items, map[string]any{
				"id":                 r.ID,
				"full_name_en":       r.FullNameEN,
				"full_name_ru":       r.FullNameRU,
				"birth_country_iso3": r.BirthCountryISO3,
				"final_country_iso3": r.FinalCountryISO3,
				"age_years":          r.AgeYears,
				"outcome":            r.Outcome,
				"dynasty_generation": r.DynastyGeneration,
				"peak_net_worth":     e.WireMoney(r.PeakNetWorthUSD, resCcy),
				"peak_net_worth_usd": int64(r.PeakNetWorthUSD),
				"children_count":     r.ChildrenCount,
				"countries_lived":    r.CountriesLived,
				"is_ironman":         r.IsIronman,
				"scenario_medal":     r.ScenarioMedal,
				"axis_horizon":       r.AxisHorizon,
				"axis_venture":       r.AxisVenture,
				"axis_devotion":      r.AxisDevotion,
				"axis_purpose":       r.AxisPurpose,
				"archetype_id":       r.ArchetypeID,
			})
		}

	case "query.compare_lives":
		var req struct {
			IDA string `json:"id_a"`
			IDB string `json:"id_b"`
		}
		if len(params) > 0 {
			_ = json.Unmarshal(params, &req)
		}
		diff, ok := e.CompareTwoLives(req.IDA, req.IDB)
		out.Meta["found"] = ok
		if ok {
			out.Meta["life_a"] = diff.LifeA
			out.Meta["life_b"] = diff.LifeB
			out.Meta["age_delta"] = diff.AgeDelta
			out.Meta["peak_nw_delta"] = e.WireMoney(diff.PeakNWDeltaUSD, resCcy)
			out.Meta["children_delta"] = diff.ChildrenDelta
			out.Meta["countries_delta"] = diff.CountriesDelta
			out.Meta["charity_delta"] = e.WireMoney(diff.CharityDelta, resCcy)
			out.Meta["same_country"] = diff.SameCountry
		}

	case "query.trophy_wall":
		tw := e.QueryTrophyWall(lang)
		out.Meta["unlocked_count"] = tw.UnlockedCount
		out.Meta["total_count"] = tw.TotalCount
		for _, tr := range tw.Trophies {
			out.Items = append(out.Items, map[string]any{
				"id":           tr.ID,
				"title":        tr.Title,
				"description":  tr.Description,
				"category":     tr.Category,
				"unlocked":     tr.Unlocked,
				"progress":     tr.Progress,
				"current":      tr.Current,
				"target":       tr.Target,
				"progress_pct": tr.ProgressPct,
			})
		}

	case "query.survival_curve":
		sc := e.QueryGompertzSurvivalCurve(lang)
		out.Meta["country_iso3"] = sc.CountryISO3
		out.Meta["country_name"] = sc.CountryName
		out.Meta["life_expectancy"] = sc.LifeExpectancy
		out.Meta["current_age"] = sc.CurrentAge
		out.Meta["survival_at_age"] = sc.SurvivalAtAge
		out.Meta["longevity_pct_better"] = sc.LongevityPctBetter
		for _, pt := range sc.Points {
			out.Items = append(out.Items, map[string]any{
				"age":      pt.Age,
				"survival": pt.Survival,
			})
		}

	case "query.migration_arcs":
		ma := e.QueryMigrationArcs(lang)
		out.Meta["birth_iso3"] = ma.BirthISO3
		out.Meta["birth_city"] = ma.BirthCity
		out.Meta["birth_lat"] = ma.BirthLat
		out.Meta["birth_lon"] = ma.BirthLon
		out.Meta["current_iso3"] = ma.CurrentISO3
		out.Meta["lived_isos"] = ma.LivedISOs
		out.Meta["visited_isos"] = ma.VisitedISOs
		for _, arc := range ma.Arcs {
			out.Items = append(out.Items, map[string]any{
				"from_iso3": arc.FromISO3,
				"to_iso3":   arc.ToISO3,
				"from_lat":  arc.FromLat,
				"from_lon":  arc.FromLon,
				"to_lat":    arc.ToLat,
				"to_lon":    arc.ToLon,
				"from_city": arc.FromCity,
				"to_city":   arc.ToCity,
			})
		}

	case "query.on_this_day":
		otd := e.QueryOnThisDay(lang)
		out.Meta["count"] = len(otd)
		for _, item := range otd {
			out.Items = append(out.Items, map[string]any{
				"years_ago": item.YearsAgo,
				"tick":      item.Tick,
				"date":      item.Date,
				"category":  item.Category,
				"text":      item.Text,
			})
		}

	case "query.seasonal_weather":
		sw := e.QuerySeasonalWeather(lang)
		out.Meta["season_key"] = sw.SeasonKey
		out.Meta["label"] = sw.Label
		out.Meta["temp_c"] = sw.TempC
		out.Meta["climate_tag"] = sw.ClimateTag
		out.Meta["hemisphere"] = sw.Hemisphere
		out.Meta["latitude"] = sw.Latitude

	case "query.multi_country_pensions":
		rows := e.QueryMultiCountryPensions()
		out.Meta["count"] = len(rows)
		for _, r := range rows {
			out.Items = append(out.Items, map[string]any{
				"iso3":                r.ISO3,
				"months":              r.Months,
				"vest_months":         r.VestMonths,
				"totalized":           r.Totalized,
				"vested":              r.Vested,
				"est_monthly_display": r.EstMonthlyDisplay,
			})
		}

	case "query.journal_trajectory":
		if e.State != nil && e.State.ActiveActorID != 0 {
			if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
				if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
					horizon := "all"
					if len(params) > 0 {
						var hp struct {
							Horizon string `json:"horizon"`
						}
						if json.Unmarshal(params, &hp) == nil && hp.Horizon != "" {
							horizon = hp.Horizon
						}
					}
					pts := modern.FilterJournalByHorizon(pc.JournalHistory, e.State.Clock.Tick, pc.BirthTick, pc.InheritedTick, horizon)
					out.Meta["count"] = len(pts)
					out.Meta["total_count"] = len(pc.JournalHistory)
					out.Meta["horizon"] = horizon
					out.Meta["current_tick"] = e.State.Clock.Tick
					out.Meta["birth_tick"] = pc.BirthTick
					out.Meta["inherited_tick"] = pc.InheritedTick
					out.Meta["is_heir"] = pc.InheritedTick > 0 || pc.DynastyGeneration >= 2
					out.Meta["sample_cadence_months"] = 3
					out.Meta["player_notes"] = pc.PlayerNotes
					out.Meta["starred_chronicle_seqs"] = pc.StarredChronicleSeqs
					for _, jp := range pts {
						out.Items = append(out.Items, map[string]any{
							"tick":               jp.Tick,
							"date":               e.FormatTickDate(jp.Tick, lang),
							"age_years":          jp.AgeYears,
							"health":             jp.Health,
							"stress":             jp.Stress,
							"net_worth_usd":      int64(jp.EffectiveNetWorthUSD()),
							"income_usd":         int64(jp.IncomeUSD),
							"expenses_usd":       int64(jp.ExpensesUSD),
							"passive_income_usd": int64(jp.PassiveIncomeUSD),
							"debt_usd":           int64(jp.DebtUSD),
						})
					}
				}
			}
		}

	case "query.inventor_lab":
		il := e.QueryInventorLab(lang)
		localCcy := e.actorLocalCurrency()
		out.Meta["unlocked"] = il.Unlocked
		out.Meta["active_bandwidth"] = il.ActiveBandwidth
		out.Meta["active_count"] = il.ActiveCount
		out.Meta["total_count"] = il.TotalCount
		out.Meta["max_prototypes"] = il.MaxPrototypes
		out.Meta["patents_count"] = il.PatentsCount
		out.Meta["monthly_royalty"] = e.wireMoneyPreferLocal(il.MonthlyRoyaltyUSD, resCcy, localCcy)
		out.Meta["total_revenue"] = e.wireMoneyPreferLocal(il.TotalRevenueUSD, resCcy, localCcy)
		opts := make([]map[string]any, 0, len(il.Options))
		for _, opt := range il.Options {
			opts = append(opts, map[string]any{
				"domain":         opt.Domain,
				"label":          opt.Label,
				"sector_id":      opt.SectorID,
				"min_budget":     e.wireMoneyPreferLocal(opt.MinBudgetUSD, resCcy, localCcy),
				"min_budget_usd": int64(opt.MinBudgetUSD),
				"months":         opt.Months,
				"min_education":  opt.MinEducation,
				"bandwidth_cost": opt.BandwidthCost,
				"can_start":      opt.CanStart,
			})
		}
		out.Meta["options"] = opts
		for _, pr := range il.Prototypes {
			out.Items = append(out.Items, map[string]any{
				"id":                pr.ID,
				"domain":            pr.Domain,
				"domain_label":      pr.DomainLabel,
				"sector_id":         pr.SectorID,
				"tech_wave_id":      pr.TechWaveID,
				"stage":             pr.Stage,
				"stage_label":       pr.StageLabel,
				"months_done":       pr.MonthsDone,
				"months_total":      pr.MonthsTotal,
				"quality_score":     math.Round(pr.QualityScore*10) / 10,
				"patent_linked":     pr.PatentLinked,
				"commercial_mode":   pr.CommercialMode,
				"monthly_royalty":   e.WireMoney(pr.MonthlyRoyaltyUSD, resCcy),
				"lifetime_revenue":  e.WireMoney(pr.LifetimeRevenueUSD, resCcy),
				"can_commercialize": pr.CanCommercialize,
			})
		}

	case "query.sports_career":
		sp := e.QuerySportsCareer(lang)
		out.Meta["unlocked"] = sp.Unlocked
		out.Meta["active"] = sp.Active
		out.Meta["retired"] = sp.Retired
		out.Meta["league_id"] = sp.LeagueID
		out.Meta["league_label"] = sp.LeagueLabel
		out.Meta["discipline_id"] = sp.DisciplineID
		out.Meta["discipline_label"] = sp.DisciplineLabel
		out.Meta["division_rank"] = sp.DivisionRank
		out.Meta["wins"] = sp.Wins
		out.Meta["losses"] = sp.Losses
		out.Meta["championship_titles"] = sp.ChampionshipTitles
		out.Meta["peak_wear"] = math.Round(sp.PeakWear*10) / 10
		out.Meta["athletic_peak_factor"] = math.Round(sp.AthleticPeakFactor*100) / 100
		out.Meta["suspended"] = sp.Suspended
		out.Meta["suspension_reason"] = sp.SuspensionReason
		out.Meta["suspension_months_left"] = sp.SuspensionMonthsLeft
		out.Meta["cooldown_months_left"] = sp.CooldownMonthsLeft
		out.Meta["endorsement_tier"] = sp.EndorsementTier
		out.Meta["endorsement_label"] = sp.EndorsementLabel
		out.Meta["endorsement_monthly"] = e.WireMoney(sp.EndorsementMonthlyUSD, resCcy)
		out.Meta["lifetime_purse"] = e.WireMoney(sp.LifetimePurseUSD, resCcy)
		out.Meta["post_career_role"] = sp.PostCareerRole
		out.Meta["post_career_role_label"] = sp.PostCareerRoleLabel
		out.Meta["can_compete"] = sp.CanCompete
		out.Meta["can_title_bout"] = sp.CanTitleBout
		out.Meta["can_sign_endorsement"] = sp.CanSignEndorsement
		out.Meta["next_endorsement_monthly"] = e.WireMoney(sp.NextEndorsementMonthly, resCcy)
		out.Meta["pro_team_league_id"] = sp.ProTeamLeagueID
		out.Meta["pro_team_league_label"] = sp.ProTeamLeagueLabel
		out.Meta["team_club_id"] = sp.TeamClubID
		out.Meta["contract_years_left"] = sp.ContractYearsLeft
		out.Meta["contract_annual"] = e.WireMoney(sp.ContractAnnualUSD, resCcy)
		out.Meta["pyramid_tier"] = sp.PyramidTier
		out.Meta["playoff_runs"] = sp.PlayoffRuns
		out.Meta["franchise_legend"] = sp.FranchiseLegend
		out.Meta["martial_art_discipline"] = sp.MartialArtDiscipline
		out.Meta["belt_dan_grade"] = sp.BeltDanGrade
		out.Meta["belt_dan_label"] = sp.BeltDanLabel
		out.Meta["olympic_gold"] = sp.OlympicGold
		out.Meta["olympic_silver"] = sp.OlympicSilver
		out.Meta["olympic_bronze"] = sp.OlympicBronze
		out.Meta["paralympic_medals"] = sp.ParalympicMedals
		out.Meta["olympic_pension_points"] = sp.OlympicPensionPoints
		out.Meta["olympic_pension_monthly"] = e.WireMoney(sp.OlympicPensionMonthlyUSD, resCcy)
		out.Meta["can_compete_olympics"] = sp.CanCompeteOlympics
		proLeagues := make([]map[string]any, 0, len(sp.ProLeagues))
		for _, pl := range sp.ProLeagues {
			proLeagues = append(proLeagues, map[string]any{
				"id":                   pl.ID,
				"label":                pl.Label,
				"sport":                pl.Sport,
				"rookie_annual":        e.WireMoney(pl.RookieAnnualUSD, resCcy),
				"has_promo_relegation": pl.HasPromoRelegation,
			})
		}
		out.Meta["pro_leagues"] = proLeagues
		if sp.BoardGames != nil {
			out.Meta["board_games"] = map[string]any{
				"chess_elo":            sp.BoardGames.ChessElo,
				"chess_peak_elo":       sp.BoardGames.ChessPeakElo,
				"chess_title":          sp.BoardGames.ChessTitle,
				"chess_tournaments":    sp.BoardGames.ChessTournaments,
				"go_rank":              sp.BoardGames.GoRank,
				"go_dan":               sp.BoardGames.GoDan,
				"go_tournaments":       sp.BoardGames.GoTournaments,
				"go_title_matches_won": sp.BoardGames.GoTitleMatchesWon,
				"lifetime_prize":       e.WireMoney(sp.BoardGames.LifetimePrizeUSD, resCcy),
			}
		}
		if sp.FavoriteClub != nil {
			out.Meta["favorite_club"] = map[string]any{
				"club_id":                 sp.FavoriteClub.ClubID,
				"sport":                   sp.FavoriteClub.Sport,
				"inherited_from_family":   sp.FavoriteClub.InheritedFromFamily,
				"season_ticket_active":    sp.FavoriteClub.SeasonTicketActive,
				"matches_attended":        sp.FavoriteClub.MatchesAttended,
				"championships_witnessed": sp.FavoriteClub.ChampionshipsWitnessed,
				"heartbreaks_witnessed":   sp.FavoriteClub.HeartbreaksWitnessed,
				"loyalty_years":           sp.FavoriteClub.LoyaltyYears,
			}
		}
		for _, d := range sp.Disciplines {
			out.Items = append(out.Items, map[string]any{
				"id":           d.ID,
				"label":        d.Label,
				"camp_fee":     e.WireMoney(d.CampFeeUSD, resCcy),
				"camp_fee_usd": int64(d.CampFeeUSD),
				"is_combat":    d.IsCombat,
			})
		}

	case "query.garage":
		gv := e.QueryGarage(lang)
		out.Meta["country_iso3"] = gv.CountryISO3
		out.Meta["min_car_license_age"] = gv.MinCarLicenseAge
		out.Meta["min_moped_license_age"] = gv.MinMopedLicenseAge
		out.Meta["has_drivers_license"] = gv.HasDriversLicense
		out.Meta["license_suspended"] = gv.LicenseSuspended
		out.Meta["suspended_months_left"] = gv.SuspendedMonthsLeft
		out.Meta["classroom_suppressed"] = gv.ClassroomSuppressed
		out.Meta["vehicle_count"] = gv.VehicleCount
		out.Meta["max_vehicles"] = gv.MaxVehicles
		out.Meta["monthly_storage"] = e.WireMoney(gv.MonthlyStorageUSD, resCcy)
		out.Meta["career_circuit_wins"] = gv.CareerCircuitWins
		out.Meta["career_street_wins"] = gv.CareerStreetWins
		out.Meta["total_race_purses"] = e.WireMoney(gv.TotalRacePursesUSD, resCcy)
		out.Meta["can_race_this_month"] = gv.CanRaceThisMonth
		out.Meta["trade_in_targets"] = gv.TradeInTargets
		for _, vr := range gv.Vehicles {
			out.Items = append(out.Items, map[string]any{
				"id":                   vr.ID,
				"item_entity_id":       wire.NewEntityIDStr(vr.ItemEntityID),
				"item_id":              vr.ItemID,
				"name":                 vr.Name,
				"kind":                 vr.Kind,
				"kind_label":           vr.KindLabel,
				"condition":            math.Round(vr.Condition*10) / 10,
				"tuning_tier":          vr.TuningTier,
				"current_value":        e.WireMoney(vr.CurrentValueUSD, resCcy),
				"trade_in_credit":      e.WireMoney(vr.TradeInCreditUSD, resCcy),
				"classic_appreciation": math.Round(vr.ClassicAppreciation*1000) / 1000,
				"races_entered":        vr.RacesEntered,
				"wins":                 vr.Wins,
				"tune_cost":            e.WireMoney(vr.TuneCostUSD, resCcy),
				"maintain_cost":        e.WireMoney(vr.MaintainCostUSD, resCcy),
				"can_tune":             vr.CanTune,
				"can_maintain":         vr.CanMaintain,
				"can_circuit_race":     vr.CanCircuitRace,
				"can_street_race":      vr.CanStreetRace,
			})
		}

	case "query.gambling":
		gm := e.QueryGambling(lang)
		out.Meta["country_iso3"] = gm.CountryISO3
		out.Meta["classroom_suppressed"] = gm.ClassroomSuppressed
		out.Meta["jurisdiction_legal"] = gm.JurisdictionLegal
		out.Meta["min_gambling_age"] = gm.MinGamblingAge
		out.Meta["eligible"] = gm.Eligible
		out.Meta["total_wagered"] = e.WireMoney(gm.TotalWageredUSD, resCcy)
		out.Meta["total_won"] = e.WireMoney(gm.TotalWonUSD, resCcy)
		out.Meta["monthly_sessions"] = gm.MonthlySessions
		out.Meta["max_monthly_sessions"] = gm.MaxMonthlySessions
		out.Meta["compulsion_risk"] = math.Round(gm.CompulsionRisk*10) / 10
		out.Meta["compulsion_active"] = gm.CompulsionActive
		out.Meta["self_excluded"] = gm.SelfExcluded
		out.Meta["self_excluded_months"] = gm.SelfExcludedMonths
		out.Meta["in_therapy"] = gm.InTherapy
		out.Meta["monthly_loss_limit"] = e.WireMoney(gm.MonthlyLossLimitUSD, resCcy)
		out.Meta["monthly_net_loss"] = e.WireMoney(gm.MonthlyNetLossUSD, resCcy)
		for _, pr := range gm.Profiles {
			out.Items = append(out.Items, map[string]any{
				"id":             pr.ID,
				"label":          pr.Label,
				"house_edge_pct": pr.HouseEdgePct,
				"expected_roi":   pr.ExpectedROI,
				"min_stake":      e.WireMoney(pr.MinStakeUSD, resCcy),
				"min_stake_usd":  int64(pr.MinStakeUSD),
				"max_stake":      e.WireMoney(pr.MaxStakeUSD, resCcy),
				"max_stake_usd":  int64(pr.MaxStakeUSD),
				"win_odds":       pr.WinOdds,
			})
		}

	case "query.typology":
		return e.wireTypologyViewToGeneric(lang), nil

	case "query.agency_rhythm":
		ar := e.QueryAgencyRhythm(lang)
		out.Meta["custom_rhythm_active"] = ar.CustomRhythmActive
		out.Meta["routine_blocks"] = ar.RoutineBlocks
		out.Meta["rhythm_slot_labels"] = ar.RhythmSlotLabels
		out.Meta["rhythm_bw"] = ar.RhythmBW
		out.Meta["whims"] = ar.Whims
		out.Meta["custom_goals"] = ar.CustomGoals
		out.Meta["life_vows"] = ar.LifeVows
		out.Meta["moodlets"] = ar.Moodlets
		out.Meta["rituals"] = ar.Rituals
		out.Meta["weather_season_key"] = ar.WeatherSeasonKey
		out.Meta["weather_utility_pct"] = ar.WeatherUtilityPct
		out.Meta["total_whims_done"] = ar.TotalWhimsDone

	case "query.sanctuary":
		sv := e.QuerySanctuary(lang)
		out.Meta["passion_projects"] = sv.PassionProjects
		out.Meta["passion_options"] = sv.PassionOptions
		out.Meta["properties"] = sv.Properties
		out.Meta["room_options"] = sv.RoomOptions
		out.Meta["decor_options"] = sv.DecorOptions
		out.Meta["collections"] = sv.Collections
		out.Meta["homestead"] = sv.Homestead
		out.Meta["homestead_options"] = sv.HomesteadOpts
		out.Meta["alt_dwellings"] = sv.AltDwellings
		out.Meta["housing_mode"] = sv.HousingMode

	case "query.global_cities":
		var req struct {
			Query        string `json:"query"`
			Limit        int    `json:"limit"`
			Lang         string `json:"lang"`
			RegionFilter string `json:"region_filter"`
		}
		if len(params) > 0 {
			_ = json.Unmarshal(params, &req)
		}
		effLang := lang
		if strings.TrimSpace(req.Lang) != "" {
			effLang = strings.TrimSpace(req.Lang)
		}
		limit := req.Limit
		if limit <= 0 {
			limit = 30
		}
		if limit > 200 {
			limit = 200
		}
		summary := e.QuerySimLODSummary()
		out.Meta["total_countries"] = summary.TotalCountries
		out.Meta["active_countries"] = summary.ActiveCountries
		out.Meta["total_cities"] = summary.TotalCities
		out.Meta["active_cities"] = summary.ActiveCities
		out.Meta["query"] = strings.TrimSpace(req.Query)
		searchLimit := limit
		rf := strings.ToLower(strings.TrimSpace(req.RegionFilter))
		if rf == "core" || rf == "world" {
			searchLimit = 2000
		}
		rows := e.SearchGlobalCities(effLang, req.Query, searchLimit)
		for _, ci := range rows {
			if rf == "core" && !ci.Promoted {
				continue
			}
			if rf == "world" && ci.Promoted {
				continue
			}
			out.Items = append(out.Items, map[string]any{
				"city_def_id":        ci.CityID,
				"name":               ci.CityName,
				"country_iso3":       ci.CountryISO3,
				"country_name":       ci.CountryName,
				"region":             ci.Region,
				"currency_code":      ci.CurrencyCode,
				"currency_symbol":    ci.CurrencySymbol,
				"promoted":           ci.Promoted,
				"is_capital":         ci.IsCapital,
				"population":         ci.Population,
				"col_mult":           math.Round(ci.COLMult*100) / 100,
				"col_delta_pct":      math.Round(ci.COLDeltaPct*10) / 10,
				"distance_km":        math.Round(ci.DistanceKm),
				"distance_text":      ci.DistanceText,
				"move_cost_text":     ci.MoveCostText,
				"visa_fee_text":      ci.VisaFeeText,
				"total_upfront_text": ci.TotalUpfrontText,
				"visa_status":        ci.VisaStatus,
				"visa_status_text":   ci.VisaStatusText,
				"best_visa_kind":     ci.BestVisaKind,
				"host_lang_id":       ci.HostLangID,
				"host_lang_cefr":     ci.HostLangCEFR,
				"can_afford_upfront": ci.CanAffordUpfront,
				"eligible_now":       ci.EligibleNow,
			})
			if len(out.Items) >= limit {
				break
			}
		}
		out.Meta["returned_count"] = len(out.Items)

	default:
		return wire.GenericViewDTO{}, fmt.Errorf("%w: %s", ErrUnknownCommand, viewName)
	}
	return out, nil
}
