package sim

import (
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func provideBusinessMoneyActions(e *Engine, lang string, ctx ActionHubContext) []ActionSpec {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	ws := e.State
	bizList := e.QueryBusinesses(lang)
	mkts := e.QueryMarkets(lang, 0, 0)

	sectorID := ctx.SelectedSectorID
	if sectorID == "" {
		sectorID = "tech"
		if e.Bundle != nil {
			if _, ok := e.Bundle.Sectors[sectorID]; !ok {
				secs := e.Bundle.SectorList()
				if len(secs) > 0 {
					sectorID = secs[0].ID
				}
			}
		}
	}
	archID := modern.NormalizeBusinessArchetype(ctx.SelectedArchetype)
	if !modern.ArchetypeSupportsSector(archID, sectorID) {
		sectorID = modern.DefaultSectorForArchetype(archID)
	}
	secName := e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+sectorID, nil))
	var minSeed kernel.Amount = 100_000
	resCcy := kernel.ReserveCurrency
	if _, _, city, cc, err := e.activeActorContext(ws); err == nil {
		resCcy = cc.Currency
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		multBps := int64(20_000)
		if specArch, okA := modern.LookupBusinessArchetype(archID); okA && specArch.MinSeedMult > 0 {
			multBps = int64(math.Round(specArch.MinSeedMult * 10_000))
		}
		if s, errM := kernel.MulDiv(scaledWage, multBps, 10_000); errM == nil && s > 0 {
			minSeed = s
		}
	}

	var selBiz *BusinessRow
	for i := range bizList {
		if ctx.SelectedBusinessID != 0 && bizList[i].BusinessID == ctx.SelectedBusinessID {
			selBiz = &bizList[i]
			break
		}
	}
	if selBiz == nil && len(bizList) > 0 {
		selBiz = &bizList[0]
	}

	var selEq *EquityRow
	var ownedEq *EquityRow
	for i := range mkts.Equities {
		if ctx.SelectedMarketID != 0 && mkts.Equities[i].MarketID == ctx.SelectedMarketID {
			selEq = &mkts.Equities[i]
		}
		if mkts.Equities[i].OwnedMillis > 0 && ownedEq == nil {
			ownedEq = &mkts.Equities[i]
		}
	}
	if selEq == nil && len(mkts.Equities) > 0 {
		selEq = &mkts.Equities[0]
	}

	var selBond *BondRow
	var ownedBond *BondRow
	for i := range mkts.Bonds {
		if ctx.SelectedBondCountryID != 0 && mkts.Bonds[i].CountryID == ctx.SelectedBondCountryID {
			selBond = &mkts.Bonds[i]
		}
		if mkts.Bonds[i].OwnedPrincipal > 0 && ownedBond == nil {
			ownedBond = &mkts.Bonds[i]
		}
	}
	if selBond == nil && len(mkts.Bonds) > 0 {
		selBond = &mkts.Bonds[0]
	}

	var specs []ActionSpec

	// 1. Start Business (Self-Managed)
	specs = append(specs, ActionSpec{
		ID:       "biz:start_self",
		Category: ActionCatBusinessMoney,
		Order:    10,
		Kind:     ActionKindCommand,
		Title:    pick("Start Business ("+secName+" · Self-Run)", "Открыть бизнес ("+secName+" · Самому)"),
		Subtitle: pick("Min seed ", "Мин. капитал ") + e.FormatDisplayMoney(minSeed, resCcy),
		Keywords: "start business company startup venture private practice saas franchise открыть бизнес стартап практика",
		Command:  hubCmd(CmdStartBusiness, StartBusinessPayload{SectorID: sectorID, SeedCapital: minSeed, HireManager: false, Archetype: archID}),
	})

	// 2. Start Business with Manager
	specs = append(specs, ActionSpec{
		ID:       "biz:start_gm",
		Category: ActionCatBusinessMoney,
		Order:    20,
		Kind:     ActionKindCommand,
		Title:    pick("Start Business ("+secName+" · With Manager)", "Открыть бизнес ("+secName+" · С директором)"),
		Subtitle: pick("Zero personal bandwidth cost", "Не тратит личную нагрузку"),
		Keywords: "start business manager delegated venture бизнес директор",
		Command:  hubCmd(CmdStartBusiness, StartBusinessPayload{SectorID: sectorID, SeedCapital: minSeed, HireManager: true, Archetype: archID}),
	})

	// 3. Deep-Tech Patent Spinout (v0.9.0)
	specs = append(specs, ActionSpec{
		ID:       "biz:spinout_deep_tech",
		Category: ActionCatBusinessMoney,
		Order:    30,
		Kind:     ActionKindCommand,
		Title:    pick("Deep-Tech Patent Spinout (1.35x Prod)", "Наукоёмкий спин-аут по патенту (1.35x)"),
		Subtitle: pick("Commercialize granted patent (-35% seed)", "Коммерциализация патента (-35% капитала)"),
		Keywords: "spinout deep tech patent startup venture спин-аут патент стартап",
		Command:  hubCmd(CmdSpinoutDeepTech, SpinoutDeepTechPayload{}),
	})
	if selBiz != nil && selBiz.IsHospitality {
		nextTier := modern.MenuTierBistro
		switch selBiz.MenuTier {
		case modern.MenuTierBistro:
			nextTier = modern.MenuTierFineDining
		case modern.MenuTierFineDining:
			nextTier = modern.MenuTierCasual
		}
		specs = append(specs, ActionSpec{
			ID:       "biz:set_restaurant_ops",
			Category: ActionCatBusinessMoney,
			Order:    32,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.restaurant_ops_title", map[string]kernel.ParamValue{"Firm": kernel.StrParam(selBiz.Name)})),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.restaurant_ops_sub", nil)),
			Keywords: "restaurant hospitality menu cuisine hygiene kitchen",
			Command:  hubCmd(CmdSetRestaurantOps, SetRestaurantOpsPayload{BusinessID: selBiz.BusinessID, MenuTier: nextTier, HygieneBudgetTier: modern.HygieneBudgetStrict}),
		})
	}
	if selBiz != nil && selBiz.CanExpandVenue {
		specs = append(specs, ActionSpec{
			ID:       "biz:expand_venue_location",
			Category: ActionCatBusinessMoney,
			Order:    34,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.expand_venue_title", map[string]kernel.ParamValue{"Firm": kernel.StrParam(selBiz.Name)})),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.expand_venue_sub", map[string]kernel.ParamValue{"Cost": kernel.StrParam(e.FormatDisplayMoney(selBiz.ExpandVenueCost, selBiz.Currency))})),
			Keywords: "expand venue location multi-unit retail cafe restaurant franchise",
			Command:  hubCmd(CmdExpandVenueLocation, ExpandVenueLocationPayload{BusinessID: selBiz.BusinessID}),
		})
	}

	// 3b. Pitch Angel / VC Investor (v0.13.0)
	var invID kernel.EntityID
	socBizHub := e.QuerySocial(lang)
	for _, c := range socBizHub.Contacts {
		if c.Alive && c.Relation == kernel.RelInvestor {
			invID = c.PersonID
			break
		}
	}
	pitchSpec := ActionSpec{
		ID:       "business:pitch_investor",
		Category: ActionCatBusinessMoney,
		Order:    35,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.pitch_investor", nil)),
		Subtitle: pick("6m equity matching term sheet for launches", "Инвестиционное предложение на 6 мес. для стартапа"),
		Keywords: "pitch angel vc investor seed funding term sheet инвестор венчур стартап",
		Command:  hubCmd(CmdPitchInvestor, PitchInvestorPayload{InvestorID: invID}),
		MinAge:   18,
	}
	if invID == 0 {
		pitchSpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Angel/VC contact",
			PrereqTextRU: "Нужен инвестор",
			Detail:       "not_eligible_broker",
		}
	}
	specs = append(specs, pitchSpec)

	// 4. Venture Pitch Campaign
	ventureCampSpec := ActionSpec{
		ID:       "biz:venture_pitch",
		Category: ActionCatBusinessMoney,
		Order:    40,
		Kind:     ActionKindCommand,
		Title:    pick("Launch Venture Pitch Campaign (3m)", "Запустить бизнес-кампанию (3м)"),
		Subtitle: pick("Attracts cofounder & deal opportunities", "Привлекает сделки и партнёров"),
		Keywords: "venture pitch campaign deals бизнес кампания сделки",
		Command:  hubCmd(CmdRunCampaign, RunCampaignPayload{Kind: "venture_pitch"}),
	}
	if cd := e.QueryCharacter(lang).CampaignCooldownMonths; cd > 0 {
		ventureCampSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: cd}
	}
	specs = append(specs, ventureCampSpec)

	// 5. Toggle Business GM
	gmSpec := ActionSpec{
		ID:       "biz:toggle_gm",
		Category: ActionCatBusinessMoney,
		Order:    50,
		Kind:     ActionKindCommand,
		Title:    pick("Hire / Release Business Manager", "Нанять / убрать директора бизнеса"),
		Keywords: "manager gm delegate business директор менеджер бизнес",
	}
	if selBiz != nil {
		gmSpec.Subtitle = selBiz.Name
		gmSpec.Command = hubCmd(CmdSetBusinessLevers, SetBusinessLeversPayload{
			BusinessID:     selBiz.BusinessID,
			Headcount:      selBiz.Headcount,
			PricingLever:   selBiz.PricingLever,
			MarketingLever: selBiz.MarketingLever,
			ReinvestLever:  selBiz.ReinvestLever,
			HasGM:          !selBiz.HasGM,
		})
	} else {
		gmSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, gmSpec)

	// 5b. Owned Business Levers (Headcount, Marketing/Reinvest, Pricing) & Foreign Subsidiary (MNC).
	hcSpec := ActionSpec{
		ID:       "biz:levers_expand",
		Category: ActionCatBusinessMoney,
		Order:    52,
		Kind:     ActionKindCommand,
		Title:    pick("Scale Business Staff (+1 Headcount)", "Увеличить штат бизнеса (+1 сотр.)"),
		Keywords: "business headcount hire staff scale бизнес штат найм масштаб",
	}
	mktSpec := ActionSpec{
		ID:       "biz:levers_growth",
		Category: ActionCatBusinessMoney,
		Order:    53,
		Kind:     ActionKindCommand,
		Title:    pick("Boost Business Marketing & Reinvestment (+5%)", "Усилить маркетинг и реинвест бизнеса (+5%)"),
		Keywords: "business marketing reinvest growth lever бизнес маркетинг реинвестирование",
	}
	prcSpec := ActionSpec{
		ID:       "biz:levers_pricing",
		Category: ActionCatBusinessMoney,
		Order:    54,
		Kind:     ActionKindCommand,
		Title:    pick("Raise Business Pricing Margin (+5%)", "Повысить ценовую маржу бизнеса (+5%)"),
		Keywords: "business pricing margin lever цена маржа бизнес",
	}
	subSpec := ActionSpec{
		ID:       "biz:open_foreign_subsidiary",
		Category: ActionCatBusinessMoney,
		Order:    56,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.open_foreign_subsidiary", nil)),
		Keywords: "mnc foreign subsidiary expand global филиал экспансия зарубежный бизнес",
		MinAge:   18,
	}
	if selBiz != nil {
		nextHC := min(250, selBiz.Headcount+1)
		hcSpec.Subtitle = fmt.Sprintf("%s · %d -> %d", selBiz.Name, selBiz.Headcount, nextHC)
		hcSpec.Command = hubCmd(CmdSetBusinessLevers, SetBusinessLeversPayload{
			BusinessID:     selBiz.BusinessID,
			Headcount:      nextHC,
			PricingLever:   selBiz.PricingLever,
			MarketingLever: selBiz.MarketingLever,
			ReinvestLever:  selBiz.ReinvestLever,
			HasGM:          selBiz.HasGM,
		})
		nextMkt := math.Min(0.30, selBiz.MarketingLever+0.05)
		nextReinv := math.Min(0.50, selBiz.ReinvestLever+0.05)
		mktSpec.Subtitle = fmt.Sprintf("%s · Mkt %.0f%% · Reinv %.0f%%", selBiz.Name, nextMkt*100, nextReinv*100)
		mktSpec.Command = hubCmd(CmdSetBusinessLevers, SetBusinessLeversPayload{
			BusinessID:     selBiz.BusinessID,
			Headcount:      selBiz.Headcount,
			PricingLever:   selBiz.PricingLever,
			MarketingLever: nextMkt,
			ReinvestLever:  nextReinv,
			HasGM:          selBiz.HasGM,
		})
		nextPrice := math.Min(0.25, selBiz.PricingLever+0.05)
		prcSpec.Subtitle = fmt.Sprintf("%s · Price %+.0f%%", selBiz.Name, nextPrice*100)
		prcSpec.Command = hubCmd(CmdSetBusinessLevers, SetBusinessLeversPayload{
			BusinessID:     selBiz.BusinessID,
			Headcount:      selBiz.Headcount,
			PricingLever:   nextPrice,
			MarketingLever: selBiz.MarketingLever,
			ReinvestLever:  selBiz.ReinvestLever,
			HasGM:          selBiz.HasGM,
		})

		originISO := ""
		if bEnt := ws.Entities.Get(selBiz.BusinessID); bEnt != nil {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, e.Components, modern.CompFirm); okF {
				if cEnt := ws.Entities.Get(fc.CityID); cEnt != nil {
					if ci, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okC {
						originISO = resolveCountryISO3(ws, e.Components, ci.CountryID)
					}
				}
			}
		}
		worldCities := e.QueryWorld(lang).Cities
		var tgtCity CityRow
		for _, wc := range worldCities {
			if ctx.SelectedCityID != 0 && wc.CityID == ctx.SelectedCityID && !strings.EqualFold(wc.CountryISO3, originISO) {
				tgtCity = wc
				break
			}
		}
		if tgtCity.CityID == 0 {
			for _, wc := range worldCities {
				if wc.CityID != 0 && !strings.EqualFold(wc.CountryISO3, originISO) {
					tgtCity = wc
					break
				}
			}
		}
		if tgtCity.CityID != 0 {
			subSpec.Subtitle = fmt.Sprintf("%s -> %s (%s)", selBiz.Name, tgtCity.Name, tgtCity.CountryISO3)
			subSpec.Command = hubCmd(CmdOpenForeignSubsidiary, OpenForeignSubsidiaryPayload{
				BusinessID:   selBiz.BusinessID,
				TargetCityID: tgtCity.CityID,
				TargetISO3:   tgtCity.CountryISO3,
			})
		} else {
			subSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Foreign Market", PrereqTextRU: "Иностранный рынок", Detail: "no foreign market"}
		}
	} else {
		noBiz := &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
		hcSpec.OverrideBlocked = noBiz
		mktSpec.OverrideBlocked = noBiz
		prcSpec.OverrideBlocked = noBiz
		subSpec.OverrideBlocked = noBiz
	}
	specs = append(specs, hcSpec, mktSpec, prcSpec, subSpec)

	// 5b-1. Recruit Co-Founder (v0.20.2 CapTable partnership)
	cofSpec := ActionSpec{
		ID:       "biz:recruit_cofounder",
		Category: ActionCatBusinessMoney,
		Order:    55,
		Kind:     ActionKindCommand,
		Title:    pick("Recruit Co-Founder (25%)", "Пригласить сооснователя (25%)"),
		Keywords: "cofounder partner cap table equity vesting сооснователь партнёр доля капитал",
		MinAge:   18,
	}
	if selBiz != nil {
		eligCofs := e.QueryEligibleCofounders(lang, selBiz.BusinessID)
		if len(eligCofs) > 0 {
			cofSpec.Subtitle = fmt.Sprintf("%s · %s", selBiz.Name, eligCofs[0].Name)
			cofSpec.Command = hubCmd(CmdRecruitCofounder, RecruitCofounderPayload{
				BusinessID: selBiz.BusinessID,
				PersonID:   eligCofs[0].PersonID,
				EquityBps:  2500,
			})
		} else {
			cofSpec.Subtitle = selBiz.Name
			cofSpec.Command = hubCmd(CmdRecruitCofounder, RecruitCofounderPayload{BusinessID: selBiz.BusinessID})
		}
	} else {
		cofSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, cofSpec)

	// 5b-2. Raise Venture Round (Seed -> Series A -> Series B)
	roundSpec := ActionSpec{
		ID:       "biz:raise_funding_round",
		Category: ActionCatBusinessMoney,
		Order:    57,
		Kind:     ActionKindCommand,
		Title:    pick("Raise Venture Funding Round", "Привлечь венчурный раунд"),
		Keywords: "raise funding seed series a b venture cap table раунд инвестиции посевной венчур",
		MinAge:   18,
	}
	if selBiz != nil {
		roundSub := selBiz.Name
		if selBiz.NextRoundText != "" {
			roundSub = fmt.Sprintf("%s · %s", selBiz.Name, selBiz.NextRoundText)
		}
		roundSpec.Subtitle = roundSub
		secPct := 0
		if selBiz.NextRoundStage == modern.FundingStageSeriesA || selBiz.NextRoundStage == modern.FundingStageSeriesB {
			secPct = 10
		}
		roundSpec.Command = hubCmd(CmdRaiseFundingRound, RaiseFundingRoundPayload{
			BusinessID:   selBiz.BusinessID,
			SecondaryPct: secPct,
		})
	} else {
		roundSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, roundSpec)

	// 5c. Launch Franchise Network (v0.20.1, HC >= 30 & Prod >= 1.50)
	franSpec := ActionSpec{
		ID:       "biz:launch_franchise_network",
		Category: ActionCatBusinessMoney,
		Order:    58,
		Kind:     ActionKindCommand,
		Title:    pick("Launch Franchise Network", "Запустить сеть франшиз"),
		Keywords: "franchise network royalties franchisor expand бизнес франшиза сеть роялти",
		MinAge:   18,
	}
	if selBiz != nil {
		franSpec.Subtitle = fmt.Sprintf("%s · %d/%d", selBiz.Name, selBiz.Headcount, modern.FranchisorMinHeadcount)
		franSpec.Command = hubCmd(CmdLaunchFranchiseNetwork, LaunchFranchiseNetworkPayload{BusinessID: selBiz.BusinessID})
	} else {
		franSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, franSpec)

	// 6. Business Credit Line
	debtSpec := ActionSpec{
		ID:       "biz:take_debt",
		Category: ActionCatBusinessMoney,
		Order:    60,
		Kind:     ActionKindCommand,
		Title:    pick("Draw Business Credit Line", "Взять корпоративный кредит"),
		Keywords: "business debt loan credit line бизнес кредит заём",
	}
	if selBiz != nil {
		amt := selBiz.MonthlyRevenue * 2
		if amt < 100_000 {
			amt = 100_000
		}
		debtSpec.Subtitle = fmt.Sprintf("%s · %s", selBiz.Name, e.FormatDisplayMoney(amt, selBiz.Currency))
		debtSpec.Command = hubCmd(CmdTakeBusinessDebt, TakeBusinessDebtPayload{BusinessID: selBiz.BusinessID, Amount: amt})
	} else {
		debtSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, debtSpec)

	// 6b. Acquire Rival Firm (M&A / 50% LBO)
	acqSpec := ActionSpec{
		ID:       "biz:acquire_firm",
		Category: ActionCatBusinessMoney,
		Order:    62,
		Kind:     ActionKindCommand,
		Title:    pick("Acquire Rival Firm (M&A)", "Поглотить конкурента"),
		Keywords: "acquire merger lbo buyout market share firm поглощение слияние выкуп доля рынка",
		MinAge:   18,
	}
	if selBiz != nil {
		targets := e.QueryAcquirableFirms(lang, selBiz.BusinessID)
		if len(targets) > 0 {
			t0 := targets[0]
			acqSpec.Subtitle = fmt.Sprintf("%s -> %s (%s)", selBiz.Name, t0.Name, e.FormatDisplayMoney(t0.CashRequired, t0.Currency))
			acqSpec.Command = hubCmd(CmdAcquireFirm, AcquireFirmPayload{
				BuyerBusinessID: selBiz.BusinessID,
				TargetFirmID:    t0.FirmID,
				LeveragePct:     50,
			})
		} else {
			acqSpec.Subtitle = selBiz.Name
			acqSpec.Command = hubCmd(CmdAcquireFirm, AcquireFirmPayload{BuyerBusinessID: selBiz.BusinessID, LeveragePct: 50})
		}
	} else {
		acqSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, acqSpec)

	// 7. Exit / Sell Business
	exitSpec := ActionSpec{
		ID:       "biz:exit",
		Category: ActionCatBusinessMoney,
		Order:    70,
		Kind:     ActionKindCommand,
		Title:    pick("Sell / Exit Business", "Продать бизнес (выход)"),
		Keywords: "exit sell business company продать бизнес выход",
	}
	if selBiz != nil {
		exitSpec.Subtitle = selBiz.Name
		exitSpec.Command = hubCmd(CmdExitBusiness, ExitBusinessPayload{BusinessID: selBiz.BusinessID})
	} else {
		exitSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, exitSpec)

	// 7b. Take Company Public (IPO >= $50M EV & 24m Profit)
	ipoSpec := ActionSpec{
		ID:       "biz:take_public_ipo",
		Category: ActionCatBusinessMoney,
		Order:    75,
		Kind:     ActionKindCommand,
		Title:    pick("Take Company Public (IPO)", "Вывести компанию на биржу (IPO)"),
		Keywords: "ipo public stock listing exchange shares размещение биржа акции публичная",
		MinAge:   18,
	}
	if selBiz != nil {
		ipoSpec.Subtitle = fmt.Sprintf("%s · %s (%d/24m)", selBiz.Name, e.FormatDisplayMoney(selBiz.EstimatedEquityValue, selBiz.Currency), selBiz.PositiveEBITDAStreak)
		ipoSpec.Command = hubCmd(CmdTakeCompanyPublic, TakeCompanyPublicPayload{
			BusinessID:       selBiz.BusinessID,
			SecondarySellPct: 10,
		})
	} else {
		ipoSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, ipoSpec)

	// 7c. Shareholder Proxy Fight & Take-Private LBO (v2.4.0 G4)
	proxySpec := ActionSpec{
		ID:       "biz:proxy_fight",
		Category: ActionCatBusinessMoney,
		Order:    76,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.proxy_fight", nil)),
		Keywords: "proxy fight board shareholder activist governance",
		MinAge:   18,
	}
	lboSpec := ActionSpec{
		ID:       "biz:take_private_lbo",
		Category: ActionCatBusinessMoney,
		Order:    77,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.take_private_lbo", nil)),
		Keywords: "take private lbo buyout delist public float",
		MinAge:   18,
	}
	if selBiz != nil {
		proxySpec.Subtitle = selBiz.Name
		proxySpec.Command = hubCmd(CmdLaunchProxyFight, LaunchProxyFightPayload{BusinessID: selBiz.BusinessID})
		lboSpec.Subtitle = selBiz.Name
		lboSpec.Command = hubCmd(CmdTakePrivateLBO, TakePrivateLBOPayload{BusinessID: selBiz.BusinessID, LeveragePct: 40})
	} else {
		noBiz := &ActionBlockedError{Status: wire.ActionStatusPrereq, Code: "modern.err.cmd.no_external_board", Detail: "no owned business"}
		proxySpec.OverrideBlocked = noBiz
		lboSpec.OverrideBlocked = noBiz
	}
	specs = append(specs, proxySpec, lboSpec)

	// 7d. Childhood After-School Activity & Active Retirement Pursuit (v2.4.0 G3)
	specs = append(specs,
		ActionSpec{
			ID:       "edu:childhood_activity",
			Category: ActionCatEducation,
			Order:    12,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.childhood_activity", nil)),
			Keywords: "childhood school club sports olympiad arts coding volunteer",
			Command:  hubCmd(CmdSetChildhoodActivity, SetChildhoodActivityPayload{Activity: modern.ChildActOlympiad}),
		},
		ActionSpec{
			ID:       "biz:youth_allowance_policy",
			Category: ActionCatBusinessMoney,
			Order:    13,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.youth_allowance_policy", nil)),
			Keywords: "youth pocket money allowance save spend friends books hobbies",
			Command:  hubCmd(CmdSetYouthAllowancePolicy, SetYouthAllowancePolicyPayload{Policy: modern.YouthAllowanceBalanced}),
		},
		ActionSpec{
			ID:       "wellness:retirement_pursuit",
			Category: ActionCatWellness,
			Order:    92,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.retirement_pursuit", nil)),
			Keywords: "retirement senior pursuit board advisory mentoring volunteer memoir",
			Command:  hubCmd(CmdSetRetirementPursuit, SetRetirementPursuitPayload{Pursuit: modern.RetPursuitMentoring}),
		},
	)

	specs = append(specs, provideMarketsMoneyActions(e, lang, ctx, mkts, selEq, ownedEq, selBond, ownedBond)...)
	return specs
}
