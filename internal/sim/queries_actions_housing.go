package sim

import (
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func provideHousingCreditActions(e *Engine, lang string, ctx ActionHubContext) []ActionSpec {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	items := e.QueryItems(lang)
	quote := items.HomeQuote

	var specs []ActionSpec

	// 1. On-Demand Buy Home with Mortgage (20% down).
	mortSpec := ActionSpec{
		ID:       "housing:buy_home_mortgage",
		Category: ActionCatHousingCredit,
		Order:    10,
		Kind:     ActionKindCommand,
		Title:    pick("Buy Home with Mortgage (20% Down)", "Купить жильё в ипотеку (взнос 20%)"),
		Keywords: "buy home house apartment mortgage property real estate купить жильё квартира дом ипотека недвижимость",
	}
	if quote != nil && len(quote.Presets) > 0 {
		p0 := quote.Presets[0]
		mortSpec.Subtitle = fmt.Sprintf("%s · %s (%s · %s %s)",
			quote.CityName, quote.PurchasePriceText, quote.FloorAreaText,
			pick("down", "взнос"), p0.DownPaymentText)
		mortSpec.Command = hubCmd(CmdTakeMortgage, TakeMortgagePayload{
			CityID:        quote.CityID,
			PurchasePrice: quote.PurchasePriceLocal,
			DownPayment:   p0.DownPaymentLocal,
			IsPrimary:     quote.DefaultIsPrimary,
		})
	} else {
		mortSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "no residential market quote available"}
	}
	specs = append(specs, mortSpec)

	// 1b. Change Housing / Lease & Tier Modal ([H]).
	ch := e.QueryCharacter(lang)
	specs = append(specs, ActionSpec{
		ID:       "housing:open_housing_modal",
		Category: ActionCatHousingCredit,
		Order:    12,
		Kind:     ActionKindIntent,
		Title:    pick("Change Housing & Residential Lease", "Сменить жильё или аренду (5 классов)"),
		Subtitle: fmt.Sprintf("%s · %s", ch.HousingModeText, ch.HousingTierText),
		Keywords: "housing rent studio apartment penthouse roommates parents жильё аренда съём квартира",
		Shortcut: "[H]",
		IntentID: "open_housing_modal",
		MinAge:   18,
	})

	// 1c. Credit Line, Auto Loans & Mortgage Refinancing Modal ([C]).
	clSub := pick("Draw credit line, prepay loans or refinance mortgages", "Кредитная линия, досрочное погашение и рефинансирование")
	if ch.CreditLineLimitLocal > 0 {
		clSub = fmt.Sprintf("%s: %s / %s", pick("Credit Line", "Кредитная линия"),
			e.FormatDisplayMoney(ch.CreditLineUsedLocal, items.CashCurrency),
			e.FormatDisplayMoney(ch.CreditLineLimitLocal, items.CashCurrency))
	}
	specs = append(specs, ActionSpec{
		ID:       "housing:open_credit_modal",
		Category: ActionCatHousingCredit,
		Order:    15,
		Kind:     ActionKindIntent,
		Title:    pick("Credit Line, Refinancing & Active Loans", "Кредитная линия, рефинансирование и долги"),
		Subtitle: clSub,
		Keywords: "credit line refinance prepay loan auto debt кредит линия рефинансирование долг",
		Shortcut: "[C]",
		IntentID: "open_credit_modal",
		MinAge:   18,
	})

	// 2. Configure Home & Commercial Mortgage Modal (Residential 5 tiers / CRE / Cash / Fixed vs ARM).
	cfgSub := pick("Compare 20% / 30% / 50% down & Primary vs Rental", "Выбор взноса 20% / 30% / 50% и типа владения")
	if quote != nil {
		cfgSub = fmt.Sprintf("%s · %s · %.1f%% %s", quote.CityName, quote.PurchasePriceText, quote.AnnualRate*100, pick("APR", "годовых"))
	}
	specs = append(specs, ActionSpec{
		ID:       "housing:open_mortgage_picker",
		Category: ActionCatHousingCredit,
		Order:    20,
		Kind:     ActionKindIntent,
		Title:    pick("Configure Home Mortgage (20%/30%/50%)", "Калькулятор ипотеки (20%/30%/50%)"),
		Subtitle: cfgSub,
		Keywords: "mortgage calculator home buy rental primary ипотека жильё квартира калькулятор",
		Shortcut: "[M]",
		IntentID: "open_mortgage_modal",
		MinAge:   18,
	})

	// 3. Toggle Property Primary/Rental.
	var propRow *PropertyRow
	for i := range items.OwnedProperties {
		if ctx.SelectedPropertyID != 0 && items.OwnedProperties[i].EntityID == ctx.SelectedPropertyID {
			propRow = &items.OwnedProperties[i]
			break
		}
	}
	if propRow == nil && len(items.OwnedProperties) > 0 {
		propRow = &items.OwnedProperties[0]
	}
	togglePropSpec := ActionSpec{
		ID:       "housing:toggle_property",
		Category: ActionCatHousingCredit,
		Order:    30,
		Kind:     ActionKindCommand,
		Title:    pick("Switch Property Primary / Rental", "Переключить статус жилья (Основное / Аренда)"),
		Keywords: "property rental primary home lease недвижимость аренда жильё",
		Shortcut: "[R]",
	}
	if propRow != nil {
		togglePropSpec.Subtitle = fmt.Sprintf("%s · %s", propRow.Name, propRow.ValueText)
		togglePropSpec.Command = hubCmd(CmdTogglePropertyRental, TogglePropertyRentalPayload{
			PropertyID:      propRow.EntityID,
			IsPrimary:       !propRow.IsPrimary,
			ManagedByAgency: propRow.IsPrimary,
		})
	} else {
		togglePropSpec.Subtitle = pick("Own a property first", "Сначала приобретите недвижимость")
		togglePropSpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Property",
			PrereqTextRU: "Жильё",
			Detail:       "no owned property to toggle",
		}
	}
	specs = append(specs, togglePropSpec)

	// 4. Open Items & Shop [5].
	specs = append(specs, ActionSpec{
		ID:       "housing:open_shop",
		Category: ActionCatHousingCredit,
		Order:    40,
		Kind:     ActionKindIntent,
		Title:    pick("Open Items, Shop & Real Estate", "Открыть магазин, вещи и недвижимость"),
		Subtitle: pick(fmt.Sprintf("%d catalog items · %d properties", len(items.Catalog), len(items.OwnedProperties)),
			fmt.Sprintf("Товаров: %d · объектов жилья: %d", len(items.Catalog), len(items.OwnedProperties))),
		Keywords: "shop store items gear buy real estate магазин вещи покупки недвижимость",
		IntentID: "open_items_shop",
	})

	// 5. Buy Selected Shop Item.
	var selCat *CatalogItemRow
	for i := range items.Catalog {
		if ctx.SelectedItemDefID != "" && items.Catalog[i].DefID == ctx.SelectedItemDefID {
			selCat = &items.Catalog[i]
			break
		}
	}
	if selCat == nil {
		for i := range items.Catalog {
			if !items.Catalog[i].AlreadyOwned && !items.Catalog[i].EligibilityBlocked {
				selCat = &items.Catalog[i]
				break
			}
		}
	}
	if selCat == nil && len(items.Catalog) > 0 {
		selCat = &items.Catalog[0]
	}
	if selCat != nil {
		specs = append(specs, ActionSpec{
			ID:       "housing:buy_item",
			Category: ActionCatHousingCredit,
			Order:    50,
			Kind:     ActionKindCommand,
			Title:    pick("Buy Item: "+selCat.Name, "Купить: "+selCat.Name),
			Subtitle: selCat.PriceText,
			Keywords: "buy item gear laptop phone car купить товар вещь",
			Command:  hubCmd(CmdBuyItem, BuyItemPayload{ItemDefID: selCat.DefID}),
		})
	}

	// 6. Sell Owned Item (skip designated family heirlooms).
	var sellItem *OwnedItemRow
	for i := range items.OwnedItems {
		if items.OwnedItems[i].IsHeirloom {
			continue
		}
		if e.Bundle != nil {
			if def, ok := e.Bundle.Items[items.OwnedItems[i].DefID]; ok && def.Liquidity <= 0 {
				continue
			}
		}
		sellItem = &items.OwnedItems[i]
		break
	}
	sellSpec := ActionSpec{
		ID:       "housing:sell_item",
		Category: ActionCatHousingCredit,
		Order:    60,
		Kind:     ActionKindCommand,
		Title:    pick("Sell Owned Gear", "Продать имеющуюся вещь"),
		Keywords: "sell item gear cash продать вещь предмет",
	}
	if sellItem != nil {
		sellSpec.Title = pick("Sell Item: "+sellItem.Name, "Продать: "+sellItem.Name)
		if sellItem.ResaleText != "" {
			sellSpec.Subtitle = pick("Resale ", "Выкуп ") + sellItem.ResaleText
		} else {
			sellSpec.Subtitle = sellItem.PriceText
		}
		sellSpec.Command = hubCmd(CmdSellItem, SellItemPayload{ItemID: sellItem.EntityID})
	} else {
		sellSpec.Subtitle = pick("No resellable gear owned", "Нет вещей для продажи")
		sellSpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Item",
			PrereqTextRU: "Вещь",
			Detail:       "no resellable owned gear",
		}
	}
	specs = append(specs, sellSpec)

	// 6b. Designate / Unmark Family Heirloom [D].
	var heirloomTarget *OwnedItemRow
	for i := range items.OwnedItems {
		if ctx.SelectedOwnedItemID != 0 && items.OwnedItems[i].EntityID == ctx.SelectedOwnedItemID {
			heirloomTarget = &items.OwnedItems[i]
			break
		}
	}
	if heirloomTarget == nil && len(items.OwnedItems) > 0 {
		heirloomTarget = &items.OwnedItems[0]
	}
	heirloomSpec := ActionSpec{
		ID:       "housing:toggle_heirloom",
		Category: ActionCatHousingCredit,
		Order:    62,
		Kind:     ActionKindCommand,
		Title:    pick("Designate / Unmark Family Heirloom", "Статус семейной реликвии"),
		Keywords: "heirloom family legacy dynasty relic protect реликвия семья династия",
		Shortcut: "[D]",
	}
	if heirloomTarget != nil {
		if heirloomTarget.IsHeirloom {
			heirloomSpec.Title = pick("Unmark Heirloom: "+heirloomTarget.Name, "Снять статус реликвии: "+heirloomTarget.Name)
			heirloomSpec.Subtitle = pick(
				fmt.Sprintf("Gen %d heirloom (protected from sale)", max(heirloomTarget.HeirloomGenCount, 1)),
				fmt.Sprintf("Реликвия (Пок. %d) — защита от продажи", max(heirloomTarget.HeirloomGenCount, 1)),
			)
		} else {
			heirloomSpec.Title = pick("Designate Heirloom: "+heirloomTarget.Name, "Сделать реликвией: "+heirloomTarget.Name)
			heirloomSpec.Subtitle = pick("Protect from sale & pass down (+8%/gen resale & prestige)", "Защита от продажи и передача потомкам (+8% за пок.)")
		}
		heirloomSpec.Command = hubCmd(CmdDesignateHeirloom, DesignateHeirloomPayload{ItemEntityID: heirloomTarget.EntityID})
	} else {
		heirloomSpec.Subtitle = pick("Buy a store item first", "Сначала купите вещь в магазине")
		heirloomSpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Owned item",
			PrereqTextRU: "Вещь в собственности",
			Detail:       "no owned store item",
		}
	}
	specs = append(specs, heirloomSpec)

	// 5. Survival, Welfare & Bankruptcy actions (instant, 0 BW).
	specs = append(specs,
		ActionSpec{
			ID:       "survival:apply_welfare_ui",
			Category: ActionCatHousingCredit,
			Order:    70,
			Kind:     ActionKindCommand,
			Title:    pick("Claim Unemployment Insurance", "Подать на пособие по безработице"),
			Subtitle: pick("Statutory income replacement after recent involuntary layoff", "Компенсация дохода после вынужденного увольнения"),
			Keywords: "welfare unemployment benefit ui пособие безработица выплата",
			MinAge:   18,
			Command:  hubCmd(CmdApplyWelfare, ApplyWelfarePayload{Program: modern.WelfareProgramUnemployment}),
		},
		ActionSpec{
			ID:       "survival:apply_welfare_aid",
			Category: ActionCatHousingCredit,
			Order:    72,
			Kind:     ActionKindCommand,
			Title:    pick("Apply for Social Assistance", "Оформить социальную помощь"),
			Subtitle: pick("Means-tested public subsistence stipend", "Базовое адресное пособие при низком доходе"),
			Keywords: "welfare social aid assistance subsistence соцпомощь пособие проживание",
			MinAge:   18,
			Command:  hubCmd(CmdApplyWelfare, ApplyWelfarePayload{Program: modern.WelfareProgramBasicAid}),
		},
		ActionSpec{
			ID:       "survival:day_labor",
			Category: ActionCatHousingCredit,
			Order:    74,
			Kind:     ActionKindCommand,
			Title:    pick("Work Temporary Day Labor Shift", "Выйти на подработку (подёнщина)"),
			Subtitle: pick("Immediate cash shift (+cash, +stress, slight health wear)", "Быстрая смена за наличные (+доход, +стресс, -здоровье)"),
			Keywords: "day labor gig survival emergency cash подработка смена наличные выживание",
			MinAge:   18,
			Command:  hubCmd(CmdDayLabor, DayLaborPayload{}),
		},
		ActionSpec{
			ID:       "survival:request_family_shelter",
			Category: ActionCatHousingCredit,
			Order:    76,
			Kind:     ActionKindCommand,
			Title:    pick("Request Emergency Shelter with Parents", "Переехать к родителям в кризис"),
			Subtitle: pick("Exit emergency shelter to local parental household", "Выход из ЧП-жилья к проживающим рядом родителям"),
			Keywords: "family shelter parents emergency housing родители приют жильё",
			MinAge:   18,
			Command:  hubCmd(CmdRequestFamilyShelter, RequestFamilyShelterPayload{}),
		},
		ActionSpec{
			ID:       "survival:file_bankruptcy",
			Category: ActionCatHousingCredit,
			Order:    78,
			Kind:     ActionKindCommand,
			Title:    pick("File Personal Bankruptcy", "Объявить личное банкротство"),
			Subtitle: pick("Liquidate non-exempt assets & discharge unsecured debt/arrears", "Ликвидация активов и списание необеспеченных долгов"),
			Keywords: "bankruptcy insolvency debt discharge банкротство долг списание",
			MinAge:   18,
			Command:  hubCmd(CmdFileBankruptcy, FileBankruptcyPayload{}),
		},
		ActionSpec{
			ID:       "housing:start_self_build",
			Category: ActionCatHousingCredit,
			Order:    80,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.start_self_build.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.start_self_build.sub", nil)),
			Keywords: "self build rural house plot mortgage free stage",
			MinAge:   18,
			Command:  hubCmd(CmdStartSelfBuild, StartSelfBuildPayload{}),
		},
		ActionSpec{
			ID:       "housing:advance_self_build_stage",
			Category: ActionCatHousingCredit,
			Order:    82,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.advance_self_build_stage.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.advance_self_build_stage.sub", nil)),
			Keywords: "self build stage shell roof interior home",
			MinAge:   18,
			Command:  hubCmd(CmdAdvanceSelfBuildStage, AdvanceSelfBuildStagePayload{}),
		},
		ActionSpec{
			ID:       "housing:enter_shelter",
			Category: ActionCatHousingCredit,
			Order:    84,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.enter_shelter.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.enter_shelter.sub", nil)),
			Keywords: "shelter homeless transitional emergency housing",
			MinAge:   18,
			Command:  hubCmd(CmdEnterShelter, EnterShelterPayload{TargetStage: modern.ShelterPublic}),
		},
		ActionSpec{
			ID:       "housing:set_commute_mode",
			Category: ActionCatHousingCredit,
			Order:    86,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.set_commute_mode.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.set_commute_mode.sub", nil)),
			Keywords: "commute walk transit car remote suburb downtown",
			MinAge:   18,
			Command:  hubCmd(CmdSetCommuteMode, SetCommuteModePayload{Mode: modern.CommuteTransit, Zone: modern.ZoneDowntown}),
		},
		func() ActionSpec {
			scheme := modern.PublicHousingStudentCo
			if _, pc, _, cc, errAct := e.activeActorContext(e.State); errAct == nil {
				switch {
				case cc.ISO3 == "SGP":
					scheme = modern.PublicHousingSGPBTO
				case modern.CountryEducationRegion(cc.ISO3) == modern.EduRegionBolognaEU:
					scheme = modern.PublicHousingEUSocial
				case len(pc.EffectiveEnrolledDegrees()) > 0:
					scheme = modern.PublicHousingStudentCo
				}
			}
			schemeLbl := e.RenderTextRef(lang, kernel.NewTextRef("modern.v500.scheme."+scheme, nil))
			return ActionSpec{
				ID:       "housing:apply_public_housing_queue",
				Category: ActionCatHousingCredit,
				Order:    88,
				Kind:     ActionKindCommand,
				Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.apply_public_housing_queue", nil)) + ": " + schemeLbl,
				Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.apply_public_housing_queue_sub", nil)),
				Keywords: "public housing queue hdb bto social housing student coop социальное жильё очередь",
				MinAge:   18,
				Command:  hubCmd(CmdApplyPublicHousingQueue, ApplyPublicHousingQueuePayload{Scheme: scheme}),
			}
		}(),
	)

	return specs
}
