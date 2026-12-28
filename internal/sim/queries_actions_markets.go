package sim

import (
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func provideMarketsMoneyActions(
	e *Engine,
	lang string,
	ctx ActionHubContext,
	mkts MarketsView,
	selEq, ownedEq *EquityRow,
	selBond, ownedBond *BondRow,
) []ActionSpec {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	var specs []ActionSpec

	// 8. Buy Equity Shares
	if selEq != nil {
		specs = append(specs, ActionSpec{
			ID:       "biz:buy_equity",
			Category: ActionCatBusinessMoney,
			Order:    80,
			Kind:     ActionKindCommand,
			Title:    pick("Buy 1 Share: "+selEq.Name, "Купить 1 акцию: "+selEq.Name),
			Subtitle: fmt.Sprintf("%s · %s", selEq.CountryISO3, e.FormatDisplayMoney(selEq.Price, selEq.Currency)),
			Keywords: "buy stock equity shares invest market купить акции биржа инвестиции",
			Command:  hubCmd(CmdBuyAsset, BuyAssetPayload{MarketID: selEq.MarketID, Qty: 1}),
		})
	}

	// 9. Sell Equity Shares
	sellEqSpec := ActionSpec{
		ID:       "biz:sell_equity",
		Category: ActionCatBusinessMoney,
		Order:    90,
		Kind:     ActionKindCommand,
		Title:    pick("Sell 1 Share of Holdings", "Продать 1 акцию из портфеля"),
		Keywords: "sell stock equity shares market продать акции биржа",
	}
	sellEqTarget := selEq
	if sellEqTarget == nil || sellEqTarget.OwnedMillis <= 0 {
		sellEqTarget = ownedEq
	}
	if sellEqTarget != nil && sellEqTarget.OwnedMillis > 0 {
		sellMillis := int64(1000)
		if sellEqTarget.OwnedMillis < sellMillis {
			sellMillis = sellEqTarget.OwnedMillis
		}
		sellEqSpec.Title = pick("Sell Share: "+sellEqTarget.Name, "Продать акцию: "+sellEqTarget.Name)
		sellEqSpec.Subtitle = fmt.Sprintf("%.2f %s", float64(sellEqTarget.OwnedMillis)/1000.0, pick("sh", "шт"))
		sellEqSpec.Command = hubCmd(CmdSellAsset, SellAssetPayload{MarketID: sellEqTarget.MarketID, Millis: sellMillis})
	} else {
		sellEqSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Holding", PrereqTextRU: "Актив", Detail: "no holdings in market"}
	}
	specs = append(specs, sellEqSpec)

	// 10. Buy Sovereign Bonds (1Y / 5Y / 10Y)
	if selBond != nil {
		bondAmt := kernel.Amount(500_000)
		if fx, _ := e.LiveFXRatePerUSD(selBond.Currency); fx > 0 {
			bondAmt = kernel.Amount(math.Round(500_000.0 * fx))
		}
		if bondAmt < 10_000 {
			bondAmt = 10_000
		}
		for _, bt := range []struct {
			id    string
			order int
			tenor int
			tagEN string
			tagRU string
			yld   float64
		}{
			{"biz:buy_bond_1y", 100, 12, "1Y", "1г", selBond.LiveYield1Y},
			{"biz:buy_bond", 101, 60, "5Y", "5л", selBond.LiveYield5Y},
			{"biz:buy_bond_10y", 102, 120, "10Y", "10л", selBond.LiveYield10Y},
		} {
			specs = append(specs, ActionSpec{
				ID:       bt.id,
				Category: ActionCatBusinessMoney,
				Order:    bt.order,
				Kind:     ActionKindCommand,
				Title:    pick(fmt.Sprintf("Buy Sovereign Bond (%s · %s)", selBond.CountryName, bt.tagEN), fmt.Sprintf("Купить гособлигации (%s · %s)", selBond.CountryName, bt.tagRU)),
				Subtitle: fmt.Sprintf("%s @ %.1f%%", e.FormatDisplayMoney(bondAmt, selBond.Currency), bt.yld*100),
				Keywords: fmt.Sprintf("buy sovereign bond treasury yield duration %s %s купить облигации доходность", bt.tagEN, bt.tagRU),
				Command:  hubCmd(CmdBuyBond, BuyBondPayload{CountryID: selBond.CountryID, Principal: bondAmt, TenorMonths: bt.tenor}),
			})
		}
	}

	// 11. Sell Sovereign Bond
	sellBondSpec := ActionSpec{
		ID:       "biz:sell_bond",
		Category: ActionCatBusinessMoney,
		Order:    110,
		Kind:     ActionKindCommand,
		Title:    pick("Redeem / Sell Sovereign Bond", "Продать гособлигацию"),
		Keywords: "sell redeem sovereign bond продать облигации",
	}
	if ownedBond != nil && ownedBond.BondEntityID != 0 {
		dispVal := ownedBond.OwnedPrincipal
		if ownedBond.OwnedMarketValue > 0 {
			dispVal = ownedBond.OwnedMarketValue
		}
		sellBondSpec.Subtitle = fmt.Sprintf("%s · %s", ownedBond.CountryName, e.FormatDisplayMoney(dispVal, ownedBond.Currency))
		sellBondSpec.Command = hubCmd(CmdSellBond, SellBondPayload{BondID: ownedBond.BondEntityID})
	} else {
		sellBondSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Bond", PrereqTextRU: "Облигация", Detail: "no bond holding to sell"}
	}
	specs = append(specs, sellBondSpec)

	// 11b. Open & Redeem Fixed-Term Deposit (CD)
	if selBond != nil {
		cdAmt := kernel.Amount(500_000)
		if fx, _ := e.LiveFXRatePerUSD(selBond.Currency); fx > 0 {
			cdAmt = kernel.Amount(math.Round(500_000.0 * fx))
		}
		if cdAmt < 10_000 {
			cdAmt = 10_000
		}
		cdRate12 := modern.ComputeCDAnnualRate(selBond.PolicyRate, 12, 0)
		if len(mkts.CDQuotes) > 1 && mkts.CDQuotes[1].TenorMonths == 12 {
			cdRate12 = mkts.CDQuotes[1].AnnualRate
		}
		specs = append(specs, ActionSpec{
			ID:       "biz:open_cd",
			Category: ActionCatBusinessMoney,
			Order:    112,
			Kind:     ActionKindCommand,
			Title:    pick(fmt.Sprintf("Open 12m Fixed Deposit (%s)", selBond.CountryName), fmt.Sprintf("Открыть срочный вклад 12 мес. (%s)", selBond.CountryName)),
			Subtitle: fmt.Sprintf("%s @ %.2f%%", e.FormatDisplayMoney(cdAmt, selBond.Currency), cdRate12*100),
			Keywords: "open fixed deposit cd savings yield interest открыть вклад депозит проценты",
			Command:  hubCmd(CmdOpenCD, OpenCDPayload{CountryID: selBond.CountryID, Principal: cdAmt, TenorMonths: 12}),
		})
	}
	redeemCDSpec := ActionSpec{
		ID:       "biz:redeem_cd",
		Category: ActionCatBusinessMoney,
		Order:    114,
		Kind:     ActionKindCommand,
		Title:    pick("Redeem Fixed Deposit", "Закрыть срочный вклад"),
		Keywords: "redeem break fixed deposit cd закрыть вклад депозит",
	}
	if len(mkts.Deposits) > 0 {
		dep := mkts.Deposits[0]
		redeemCDSpec.Subtitle = fmt.Sprintf("%s · %dm @ %.2f%%", e.FormatDisplayMoney(dep.Principal, dep.Currency), dep.TenorMonths, dep.AnnualRate*100)
		redeemCDSpec.Command = hubCmd(CmdRedeemCD, RedeemCDPayload{DepositID: dep.DepositID})
	} else {
		redeemCDSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Deposit", PrereqTextRU: "Вклад", Detail: "no active fixed deposit to redeem"}
	}
	specs = append(specs, redeemCDSpec)

	// 12. Offshore Deposit
	specs = append(specs, ActionSpec{
		ID:       "biz:offshore_deposit",
		Category: ActionCatBusinessMoney,
		Order:    120,
		Kind:     ActionKindCommand,
		Title:    pick("Offshore Custody Deposit (CHE)", "Перевести в офшор (Швейцария)"),
		Subtitle: pick("Min ", "Мин. ") + e.FormatDisplayMoney(minOffshoreTransferUSD, kernel.ReserveCurrency) + pick(" · raises compliance risk", " · повышает риск проверки"),
		Keywords: "offshore deposit switzerland tax custody офшор перевод швейцария",
		Command:  hubCmd(CmdOffshoreTransfer, OffshoreTransferPayload{Direction: OffshoreDeposit, AmountUSD: minOffshoreTransferUSD, Jurisdiction: "CHE"}),
	})

	// 13. Offshore Repatriate
	specs = append(specs, ActionSpec{
		ID:       "biz:offshore_repatriate",
		Category: ActionCatBusinessMoney,
		Order:    130,
		Kind:     ActionKindCommand,
		Title:    pick("Repatriate Offshore Funds", "Репатриировать средства из офшора"),
		Subtitle: pick("Lowers compliance risk (-8%)", "Снижает риск проверки (-8%)"),
		Keywords: "offshore repatriate return tax compliance офшор возврат репатриация",
		Command:  hubCmd(CmdOffshoreTransfer, OffshoreTransferPayload{Direction: OffshoreRepatriate, AmountUSD: minOffshoreTransferUSD, Jurisdiction: "CHE"}),
	})

	// 14. Tax Legal Retainer (v0.10.2)
	chBiz := e.QueryCharacter(lang)
	retEnable := !chBiz.TaxRetainerActive
	retTitle := pick("Retain Tax Legal Counsel (Audit Shield)", "Нанять налогового адвоката (защита от аудита)")
	retSub := pick("Auto-settles IRS audits (-35% fee) & +10% trial odds", "Авто-закрытие проверок (-35% штраф) и +10% шанс в суде")
	if !retEnable {
		retTitle = pick("Cancel Tax Legal Retainer", "Отказаться от налогового адвоката")
		retSub = pick("Stops monthly retainer billing", "Отменяет ежемесячный платёж адвокату")
	}
	specs = append(specs, ActionSpec{
		ID:       "biz:tax_retainer",
		Category: ActionCatBusinessMoney,
		Order:    135,
		Kind:     ActionKindCommand,
		Title:    retTitle,
		Subtitle: retSub,
		Keywords: "tax retainer counsel audit shield irs lawyer налог адвокат аудит защита",
		Command:  hubCmd(CmdSetTaxRetainer, SetTaxRetainerPayload{Enable: retEnable}),
	})

	// 15. Family Business Heir / Succession Handover (v0.13.3)
	if estBiz := e.QueryEstateOverview(lang); len(estBiz.BusinessHandoverRows) > 0 {
		bizSub := pick("Assign adult child 18+ or initiate continuity handover", "Назначить взрослого ребёнка 18+ или передать управление")
		for _, br := range estBiz.BusinessHandoverRows {
			if br.HeirGMName != "" {
				bizSub = fmt.Sprintf("%s -> %s", br.Name, br.HeirGMName)
				break
			}
		}
		specs = append(specs, ActionSpec{
			ID:       "biz:handover_heir",
			Category: ActionCatBusinessMoney,
			Order:    140,
			Kind:     ActionKindIntent,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.actions.item.biz_handover", nil)),
			Subtitle: bizSub,
			Keywords: "business heir succession handover continuity family firm бизнес преемник наследование передача",
			Shortcut: "[B]",
			IntentID: "estate_wills",
			MinAge:   18,
		})
	}

	// 16. State Pension & Tax-Advantaged Retirement Hub (v0.16.2)
	retSummary := e.QueryRetirement(lang)
	retSub = e.RenderTextRef(lang, kernel.NewTextRef("modern.action.retirement_hub.desc", nil))
	if retSummary.HasWrapper && retSummary.TotalRetBalanceUSD > 0 {
		retSub = fmt.Sprintf("%s · %s", retSummary.WrapperName, retSummary.TotalRetBalanceText)
	}
	specs = append(specs, ActionSpec{
		ID:       "money:retirement",
		Category: ActionCatBusinessMoney,
		Order:    145,
		Kind:     ActionKindIntent,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.retirement_hub", nil)),
		Subtitle: retSub,
		Keywords: "pension retirement 401k ira isa cpf riester superannuation пенсия госпенсия иис пдс",
		Shortcut: "[P]",
		IntentID: "retirement",
		MinAge:   18,
	})
	specs = append(specs, ActionSpec{
		ID:       "money:tax_fire_sim",
		Category: ActionCatBusinessMoney,
		Order:    146,
		Kind:     ActionKindIntent,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.hub.tax_fire_sim.title", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.hub.tax_fire_sim.desc", nil)),
		Keywords: "fire tax retirement planner simulator compound wrapper exit налог пенсия планировщик капитал",
		Shortcut: "[F]",
		IntentID: "open_tax_fire_sim",
		MinAge:   18,
	})

	// 17. Philanthropy, Private Foundations, Angel/VC LP & SBLOC (v0.20.5)
	estWealth := e.QueryEstateOverview(lang)
	donAmt := max(estWealth.SuggestedDonationLocal, 10_000)
	specs = append(specs, ActionSpec{
		ID:       "money:donate_charity",
		Category: ActionCatBusinessMoney,
		Order:    150,
		Kind:     ActionKindCommand,
		Title:    pick("Donate to Charity (Tax Deduction)", "Пожертвовать на благотворительность"),
		Subtitle: pick("Tax rebate ", "Вычет ") + fmt.Sprintf("%.0f%%", estWealth.CharityRebateRatePct) + pick(" · builds reputation", " · повышает репутацию"),
		Keywords: "charity donate philanthropy tax deduction благотворительность пожертвование филантроп",
		Command:  hubCmd(CmdDonateCharity, DonateCharityPayload{Amount: donAmt, Cause: modern.FoundationFocusEducation}),
	})
	specs = append(specs, ActionSpec{
		ID:       "money:create_foundation",
		Category: ActionCatBusinessMoney,
		Order:    152,
		Kind:     ActionKindCommand,
		Title:    pick("Endow Private Family Foundation", "Учредить частный семейный фонд"),
		Subtitle: estWealth.FoundationMinText + pick(" min · 5%/yr grants", " мин. · гранты 5%/год"),
		Keywords: "foundation endowment charity legacy grants частный фонд эндаумент гранты",
		Command:  hubCmd(CmdCreateFoundation, CreateFoundationPayload{Amount: estWealth.FoundationMinLocal, Focus: modern.FoundationFocusEducation}),
	})
	specs = append(specs,
		ActionSpec{
			ID:       "money:open_mobile_wallet",
			Category: ActionCatBusinessMoney,
			Order:    153,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.open_mobile_wallet.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.open_mobile_wallet.sub", nil)),
			Keywords: "mobile wallet mpesa pix upi gcash wave banking",
			MinAge:   16,
			Command:  hubCmd(CmdOpenMobileWallet, OpenMobileWalletPayload{}),
		},
		ActionSpec{
			ID:       "money:open_bank_account",
			Category: ActionCatBusinessMoney,
			Order:    154,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.open_bank_account.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.open_bank_account.sub", nil)),
			Keywords: "bank account formal kyc banking brokerage",
			MinAge:   18,
			Command:  hubCmd(CmdOpenBankAccount, OpenBankAccountPayload{}),
		},
		ActionSpec{
			ID:       "money:deposit_savings",
			Category: ActionCatBusinessMoney,
			Order:    155,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.deposit_savings.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.deposit_savings.sub", nil)),
			Keywords: "hysa savings deposit interest liquid cash",
			MinAge:   16,
			Command:  hubCmd(CmdDepositSavings, DepositSavingsPayload{AmountLocal: max(donAmt, 25_000)}),
		},
		ActionSpec{
			ID:       "money:withdraw_savings",
			Category: ActionCatBusinessMoney,
			Order:    156,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.withdraw_savings.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.withdraw_savings.sub", nil)),
			Keywords: "hysa savings withdraw liquid cash",
			MinAge:   16,
			Command:  hubCmd(CmdWithdrawSavings, WithdrawSavingsPayload{AmountLocal: 0}),
		},
		ActionSpec{
			ID:       "money:swap_retail_fx",
			Category: ActionCatBusinessMoney,
			Order:    157,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.swap_retail_fx.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.swap_retail_fx.sub", nil)),
			Keywords: "retail fx usd eur dollarization inflation hedge currency",
			MinAge:   18,
			Command:  hubCmd(CmdSwapRetailFX, SwapRetailFXPayload{TargetCurrency: "usd", Direction: "buy", AmountLocal: max(donAmt, 50_000)}),
		},
		ActionSpec{
			ID:       "money:borrow_moneylender",
			Category: ActionCatBusinessMoney,
			Order:    158,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.borrow_moneylender.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.borrow_moneylender.sub", nil)),
			Keywords: "moneylender informal loan unbanked emergency credit",
			MinAge:   18,
			Command:  hubCmd(CmdBorrowMoneylender, BorrowMoneylenderPayload{AmountLocal: max(donAmt, 50_000), TermMonths: 12}),
		},
		ActionSpec{
			ID:       "money:direct_foundation_grant",
			Category: ActionCatBusinessMoney,
			Order:    159,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.direct_foundation_grant.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.direct_foundation_grant.sub", nil)),
			Keywords: "foundation grant scholarship clinic civic legacy",
			MinAge:   18,
			Command:  hubCmd(CmdDirectFoundationGrant, DirectFoundationGrantPayload{Kind: modern.FoundationGrantScholarship}),
		},
		ActionSpec{
			ID:       "money:withdraw_frozen_deposit",
			Category: ActionCatBusinessMoney,
			Order:    161,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.withdraw_frozen_deposit", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.withdraw_frozen_deposit_sub", nil)),
			Keywords: "frozen deposit lollar haircut bank cashout crisis замороженный депозит дисконт банк",
			MinAge:   18,
			Command:  hubCmd(CmdWithdrawFrozenDeposit, WithdrawFrozenDepositPayload{AcceptHaircut: true}),
		},
	)
	if len(estWealth.ChildTrusts) > 0 {
		ch0 := estWealth.ChildTrusts[0]
		specs = append(specs, ActionSpec{
			ID:       "money:create_child_trust",
			Category: ActionCatBusinessMoney,
			Order:    154,
			Kind:     ActionKindCommand,
			Title:    pick("Create Child Family Trust", "Открыть детский семейный траст"),
			Subtitle: fmt.Sprintf("%s · %s", ch0.ChildName, estWealth.ChildTrustMinText),
			Keywords: "child trust escrow inheritance clawback детский траст наследство",
			Command:  hubCmd(CmdCreateChildTrust, CreateChildTrustPayload{ChildID: ch0.ChildID, Amount: estWealth.ChildTrustMinLocal, UnlockAge: 21, Stipulation: modern.TrustStipNone}),
		})
	}
	if len(mkts.AngelOffers) > 0 {
		ang0 := mkts.AngelOffers[0]
		specs = append(specs, ActionSpec{
			ID:       "money:invest_angel",
			Category: ActionCatBusinessMoney,
			Order:    156,
			Kind:     ActionKindCommand,
			Title:    pick("Invest Angel Deal: ", "Ангельская сделка: ") + ang0.DealName,
			Subtitle: fmt.Sprintf("%s · %dm", ang0.MinTicketText, ang0.MaturityMonths),
			Keywords: "angel startup venture seed deal ангел стартап венчур",
			Command:  hubCmd(CmdInvestAngel, InvestAngelPayload{OfferSlot: ang0.Slot, TicketUSD: ang0.MinTicketUSD}),
		})
	}
	if len(mkts.LPOffers) > 0 {
		lp0 := mkts.LPOffers[0]
		specs = append(specs, ActionSpec{
			ID:       "money:commit_lp_fund",
			Category: ActionCatBusinessMoney,
			Order:    158,
			Kind:     ActionKindCommand,
			Title:    pick("Commit VC/PE Fund: ", "Войти в фонд: ") + lp0.FundName,
			Subtitle: fmt.Sprintf("%s (%d%% call) · %dm", lp0.MinCommitText, lp0.InitialCallPct, lp0.LockupMonths),
			Keywords: "vc pe fund private equity capital call венчурный фонд частный капитал",
			Command:  hubCmd(CmdCommitLPFund, CommitLPFundPayload{OfferSlot: lp0.Slot, CommitmentUSD: lp0.MinCommitUSD}),
		})
	}
	if chBiz.SBLOCLimitLocal > chBiz.SBLOCUsedLocal {
		drawS := max((chBiz.SBLOCLimitLocal-chBiz.SBLOCUsedLocal)/4, 10_000)
		specs = append(specs, ActionSpec{
			ID:       "money:draw_sbloc",
			Category: ActionCatBusinessMoney,
			Order:    160,
			Kind:     ActionKindCommand,
			Title:    pick("Draw Portfolio Credit (SBLOC 50% LTV)", "Взять кредит под портфель (до 50%)"),
			Subtitle: fmt.Sprintf("%s @ %.2f%%", e.FormatDisplayMoney(drawS, estWealth.Currency), chBiz.SBLOCAnnualRate*100),
			Keywords: "sbloc margin securities backed loan кредит портфель залог",
			Command:  hubCmd(CmdDrawSBLOC, DrawSBLOCPayload{Amount: drawS}),
		})
	}
	if chBiz.SBLOCUsedLocal > 0 && chBiz.SBLOCLoanID != 0 {
		repS := max(chBiz.SBLOCUsedLocal/2, min(chBiz.SBLOCUsedLocal, 10_000))
		specs = append(specs, ActionSpec{
			ID:       "money:repay_sbloc",
			Category: ActionCatBusinessMoney,
			Order:    162,
			Kind:     ActionKindCommand,
			Title:    pick("Repay SBLOC Portfolio Credit", "Погасить кредит под портфель"),
			Subtitle: chBiz.SBLOCUsedText,
			Keywords: "repay sbloc margin portfolio loan погасить кредит портфель",
			Command:  hubCmd(CmdRepaySBLOC, RepaySBLOCPayload{LoanID: chBiz.SBLOCLoanID, Amount: repS}),
		})
	}

	return specs
}
