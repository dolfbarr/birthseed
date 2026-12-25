package sim_test

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV2180FinancialInclusionGatesAndExpandedMarkets(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21801, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                    modern.LaunchModeCustomBirth,
		CountryISO3:             "DEU",
		StartingAge:             24,
		StartingCashUSD:         5_000_000, // $50,000
		BirthRegisteredOverride: "unregistered",
		BankingTierOverride:     modern.BankingTierUnbanked,
	})
	if err != nil {
		t.Fatalf("NewPlayableEngine: %v", err)
	}

	// Verify expanded market seeding: BAL60, TDF50, REIT, Domestic ETF (DAX), and MNC Company Stocks.
	var hasBal, hasTDF, hasREIT, hasDomETF, hasStock bool
	var firstMktID kernel.EntityID
	for _, mid := range eng.State.Entities.ByKind(kernel.KindMarket) {
		mEnt := eng.State.Entities.Get(mid)
		if mEnt == nil || !mEnt.Alive {
			continue
		}
		if firstMktID == 0 {
			firstMktID = mid
		}
		mc, ok, _ := kernel.BorrowComponent[modern.MarketComponent](mEnt, eng.Components, modern.CompMarket)
		if !ok {
			continue
		}
		switch mc.AssetClass {
		case modern.AssetClassBalancedFund:
			hasBal = true
		case modern.AssetClassTargetDate:
			hasTDF = true
		case modern.AssetClassREIT:
			hasREIT = true
		case modern.AssetClassCompanyStock:
			hasStock = true
		case modern.AssetClassIndexETF:
			if mc.Ticker == "DAX" {
				hasDomETF = true
			}
		}
	}
	if !hasBal || !hasTDF || !hasREIT || !hasDomETF || !hasStock {
		t.Fatalf("missing expanded v2.18.0 market classes: bal=%v tdf=%v reit=%v domETF=%v stock=%v", hasBal, hasTDF, hasREIT, hasDomETF, hasStock)
	}

	// 1. Unbanked gates: blocks buy_asset, buy_bond, open_cd, deposit_savings, draw_credit_line, financed take_mortgage.
	buyRaw, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: firstMktID, Qty: 1})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: buyRaw}); err == nil {
		t.Fatal("expected unbanked character blocked from buy_asset")
	}
	depRaw, _ := sim.MarshalPayload(sim.DepositSavingsPayload{AmountLocal: 50_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDepositSavings, Payload: depRaw}); err == nil {
		t.Fatal("expected unbanked character blocked from deposit_savings")
	}
	// Open bank account blocked while BirthUnregistered!
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdOpenBankAccount}); err == nil {
		t.Fatal("expected open_bank_account blocked while birth is unregistered")
	}

	// 2. Open mobile wallet works while unregistered & unlocks capped micro-savings.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdOpenMobileWallet}); err != nil {
		t.Fatalf("open_mobile_wallet: %v", err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDepositSavings, Payload: depRaw}); err != nil {
		t.Fatalf("deposit_savings (mobile micro): %v", err)
	}
	// Exceeding $2,500 mobile micro-savings cap is blocked.
	bigDep, _ := sim.MarshalPayload(sim.DepositSavingsPayload{AmountLocal: 500_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDepositSavings, Payload: bigDep}); err == nil {
		t.Fatal("expected mobile micro-savings cap enforced")
	}

	// 3. Register birth -> open_bank_account succeeds -> unlocks HYSA, TIPS bonds, brokerage & retail FX!
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRegisterBirth}); err != nil {
		t.Fatalf("register_birth: %v", err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdOpenBankAccount}); err != nil {
		t.Fatalf("open_bank_account: %v", err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: buyRaw}); err != nil {
		t.Fatalf("buy_asset after formal_bank: %v", err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDepositSavings, Payload: bigDep}); err != nil {
		t.Fatalf("deposit_savings after formal_bank: %v", err)
	}
	wdRaw, _ := sim.MarshalPayload(sim.WithdrawSavingsPayload{AmountLocal: 100_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdWithdrawSavings, Payload: wdRaw}); err != nil {
		t.Fatalf("withdraw_savings: %v", err)
	}

	// TIPS Inflation-Linked Sovereign Bond purchase.
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	tipsRaw, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: pc.ResidenceCountryID, Principal: 200_000, TenorMonths: 60, InflationLinked: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: tipsRaw}); err != nil {
		t.Fatalf("buy_bond TIPS: %v", err)
	}

	// Retail FX cash swap (EUR -> USD -> EUR) without $10k offshore minimum.
	fxBuy, _ := sim.MarshalPayload(sim.SwapRetailFXPayload{TargetCurrency: "usd", Direction: "buy", AmountLocal: 100_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSwapRetailFX, Payload: fxBuy}); err != nil {
		t.Fatalf("swap_retail_fx buy: %v", err)
	}
	usdBal := eng.State.Ledger.Balance(actor.ID, "usd")
	if usdBal <= 0 {
		t.Fatal("expected positive USD cash balance after retail FX buy")
	}
	fxSell, _ := sim.MarshalPayload(sim.SwapRetailFXPayload{TargetCurrency: "usd", Direction: "sell", AmountLocal: usdBal / 2})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSwapRetailFX, Payload: fxSell}); err != nil {
		t.Fatalf("swap_retail_fx sell: %v", err)
	}

	// Informal moneylender loan + Cashflow Annual/YTD + PPP Int$ display mode.
	mlRaw, _ := sim.MarshalPayload(sim.BorrowMoneylenderPayload{AmountLocal: 100_000, TermMonths: 12})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBorrowMoneylender, Payload: mlRaw}); err != nil {
		t.Fatalf("borrow_moneylender: %v", err)
	}
	eng.SetDisplayPriceBasis(sim.DisplayPriceBasisPPP2026)
	if disp := eng.FormatDisplayMoney(100_000, "eur"); disp == "" {
		t.Fatal("expected PPP Int$ formatted output")
	}
	cf := eng.QueryCashflow("en")
	if cf.PriceBasis != sim.DisplayPriceBasisPPP2026 || cf.BankingTier != modern.BankingTierFormalBank || cf.AnnualOutflow != cf.TotalOutflow*12 {
		t.Fatalf("unexpected v2.18.0 cashflow view: %+v", cf)
	}

	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestV2180SelfBuildShelterCommuteCoOwnFoundationAndHistoricalEras(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21802, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		CountryISO3:         "USA",
		StartingAge:         25,
		StartingCashUSD:     80_000_000, // $800k
		BirthEra:            sim.BirthEra1980,
		BankingTierOverride: modern.BankingTierFormalBank,
	})
	if err != nil {
		t.Fatalf("NewPlayableEngine: %v", err)
	}

	// 1. 4-Stage Mortgage-Free Self-Build (livable at Stage 2 -> owned_primary).
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartSelfBuild}); err != nil {
		t.Fatalf("start_self_build: %v", err)
	}
	for stage := 2; stage <= 4; stage++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAdvanceSelfBuildStage}); err != nil {
			t.Fatalf("advance_self_build_stage %d: %v", stage, err)
		}
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.SelfBuild == nil || pc.SelfBuild.Stage != 4 || pc.SelfBuild.PropertyID == 0 || pc.HousingMode != modern.HousingOwnedPrimary {
		t.Fatalf("expected completed 4/4 self-build home: %+v", pc.SelfBuild)
	}

	// 2. Commute mode & zone.
	comRaw, _ := sim.MarshalPayload(sim.SetCommuteModePayload{Mode: modern.CommuteWalk, Zone: modern.ZoneSuburb})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetCommuteMode, Payload: comRaw}); err != nil {
		t.Fatalf("set_commute_mode: %v", err)
	}

	// 3. Co-own property with a funded trusted friend (E-P0-10 requires funded co-owner).
	friend := eng.State.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(friend, eng.Components, modern.CompPerson, modern.PersonComponent{FullNameEN: "Sam CoOwner", AgeYears: 26})
	eng.State.Graph.Add(kernel.Relation{From: actor.ID, To: friend.ID, Kind: kernel.RelFriend, Strength: 65, Symmetric: true})
	if cEnt := eng.State.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); okCC {
			_ = eng.State.Ledger.Transfer(eng.State.Clock.Tick, cc.HouseholdPoolID, friend.ID, cc.Currency, 20_000_000, "test:fund_co_owner", true)
		}
	}
	coRaw, _ := sim.MarshalPayload(sim.CoOwnPropertyPayload{PropertyID: pc.SelfBuild.PropertyID, CoOwnerID: friend.ID, ShareBps: 3000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCoOwnProperty, Payload: coRaw}); err != nil {
		t.Fatalf("co_own_property: %v", err)
	}

	// 4. Create Private Foundation & Direct Grant -> city lift + MemoryAnchor.
	fRaw, _ := sim.MarshalPayload(sim.CreateFoundationPayload{Amount: 20_000_000, Focus: modern.FoundationFocusEducation})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCreateFoundation, Payload: fRaw}); err != nil {
		t.Fatalf("create_foundation: %v", err)
	}
	gRaw, _ := sim.MarshalPayload(sim.DirectFoundationGrantPayload{Kind: modern.FoundationGrantScholarship, AmountLocal: 1_000_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDirectFoundationGrant, Payload: gRaw}); err != nil {
		t.Fatalf("direct_foundation_grant: %v", err)
	}

	// 5. Homelessness shelter stage progression.
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc2.HousingMode = modern.HousingEmergency
	pc2.ShelterStage = modern.ShelterRoughSleeping
	pc2.EmergencyHousingMonths = 3
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc2)
	shRaw, _ := sim.MarshalPayload(sim.EnterShelterPayload{TargetStage: modern.ShelterPublic})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnterShelter, Payload: shRaw}); err != nil {
		t.Fatalf("enter_shelter public: %v", err)
	}
	shRaw2, _ := sim.MarshalPayload(sim.EnterShelterPayload{TargetStage: modern.ShelterTransitional})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnterShelter, Payload: shRaw2}); err != nil {
		t.Fatalf("enter_shelter transitional: %v", err)
	}

	// 6. Historical era 1980 multi-tick smoke test (macro/markets/housing/accounting stability & SFC).
	for range 12 {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			if len(intr.Choices) > 0 {
				raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
				_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
			} else {
				break
			}
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick in 1980 era failed: %v", err)
		}
	}

	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestV2180RoommateNPCStrModePrivatizationAndErrorBranches(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21803, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		CountryISO3:         "USA",
		StartingAge:         22,
		StartingCashUSD:     5_000_000,
		BankingTierOverride: modern.BankingTierFormalBank,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	// Switching to HousingRoommates spawns a persistent RelRoommate NPC.
	rmRaw, _ := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: modern.HousingRoommates, Tier: modern.TierStudio})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: rmRaw}); err != nil {
		t.Fatalf("change_housing roommates: %v", err)
	}
	if len(eng.State.Graph.Outgoing(eng.State.ActiveActorID, kernel.RelRoommate)) == 0 {
		t.Fatal("expected named RelRoommate NPC spawned on entering HousingRoommates")
	}

	// Cover command validation/error paths across v2.18.0 handlers cleanly.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdOpenMobileWallet}); err == nil {
		t.Fatal("expected open_mobile_wallet blocked when already formal_bank")
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdOpenBankAccount}); err == nil {
		t.Fatal("expected open_bank_account blocked when already formal_bank")
	}
	badFX, _ := sim.MarshalPayload(sim.SwapRetailFXPayload{TargetCurrency: "btc", Direction: "buy", AmountLocal: 1000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSwapRetailFX, Payload: badFX}); err == nil {
		t.Fatal("expected invalid retail FX currency rejected")
	}
	sameFX, _ := sim.MarshalPayload(sim.SwapRetailFXPayload{TargetCurrency: "usd", Direction: "buy", AmountLocal: 1000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSwapRetailFX, Payload: sameFX}); err == nil {
		t.Fatal("expected same-currency retail FX rejected")
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnterShelter, Payload: []byte(`{"target_stage":"public_shelter"}`)}); err == nil {
		t.Fatal("expected enter_shelter blocked outside emergency housing")
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDirectFoundationGrant, Payload: []byte(`{"kind":"clinic"}`)}); err == nil {
		t.Fatal("expected direct_foundation_grant blocked without foundation")
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAdvanceSelfBuildStage}); err == nil {
		t.Fatal("expected advance_self_build_stage blocked before start_self_build")
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdWithdrawSavings, Payload: []byte(`{"amount_local":1000}`)}); err == nil {
		t.Fatal("expected withdraw_savings rejected without active savings")
	}
	// Action Hub & Wire generic cashflow query cover new v2.18.0 projections.
	hub := eng.QueryActionsHub("en", sim.ActionHubContext{})
	if len(hub.Categories) == 0 {
		t.Fatal("expected non-empty ActionHub")
	}
	if gv, gErr := eng.WireQueryGenericView("en", "query.cashflow", nil); gErr != nil || gv.Meta["banking_tier"] == nil {
		t.Fatalf("unexpected wire query.cashflow: err=%v meta=%+v", gErr, gv.Meta)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestV2180HistoricalPrivatizationAndCashflowPPP(t *testing.T) {
	t.Parallel()

	// 1. Test 1991 ex-USSR voucher privatization & 1998 China danwei buyout interrupt resolution.
	eng, err := sim.NewPlayableModernEngine(21808, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     28,
		CountryISO3:     "RUS",
		CityDefID:       "modern:city:moscow",
		StartingCashUSD: 2_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(RUS): %v", err)
	}
	ws := eng.State
	// Enqueue & resolve 1991 USSR voucher privatization (claim_privatized_flat).
	ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "intr_priv_ussr_1",
		StoryletID: "v2180_housing_privatization_ussr_1991",
		Choices: []kernel.InterruptChoice{
			{ID: "claim_privatized_flat"},
			{ID: "decline_privatization"},
		},
	})
	resRaw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
		InterruptID: "intr_priv_ussr_1",
		ChoiceID:    "claim_privatized_flat",
	})
	if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: resRaw}); aErr != nil {
		t.Fatalf("resolve USSR privatization: %v", aErr)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(ws.ActiveActorID), eng.Components, modern.CompPerson)
	if pcAfter.HousingMode != modern.HousingOwnedPrimary {
		t.Fatalf("expected HousingOwnedPrimary after USSR privatization, got %q", pcAfter.HousingMode)
	}

	// Enqueue & resolve 1998 China danwei privatization (decline + claim).
	engCN, err := sim.NewPlayableModernEngine(21809, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     30,
		CountryISO3:     "CHN",
		CityDefID:       "modern:city:shanghai",
		StartingCashUSD: 3_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(CHN): %v", err)
	}
	engCN.State.PendingInterrupts = append(engCN.State.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "intr_priv_cn_1",
		StoryletID: "v2180_housing_privatization_china_1998",
		Choices: []kernel.InterruptChoice{
			{ID: "claim_privatized_flat"},
			{ID: "decline_privatization"},
		},
	})
	resCN, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
		InterruptID: "intr_priv_cn_1",
		ChoiceID:    "claim_privatized_flat",
	})
	if _, aErr := engCN.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: resCN}); aErr != nil {
		t.Fatalf("resolve China danwei privatization: %v", aErr)
	}
	// Decline path too.
	engCN.State.PendingInterrupts = append(engCN.State.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "intr_priv_cn_2",
		StoryletID: "v2180_housing_privatization_china_1998",
		Choices:    []kernel.InterruptChoice{{ID: "decline_privatization"}},
	})
	decCN, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
		InterruptID: "intr_priv_cn_2",
		ChoiceID:    "decline_privatization",
	})
	if _, aErr := engCN.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: decCN}); aErr != nil {
		t.Fatalf("resolve China decline privatization: %v", aErr)
	}

	// 2. Verify PPP 2026 display basis formatting + Real 2026 + Nominal across non-USA currency.
	engCN.SetDisplayPriceBasis(sim.DisplayPriceBasisPPP2026)
	if got := engCN.FormatDisplayMoney(100_000, "cny"); !strings.Contains(got, "Int$") {
		t.Fatalf("expected Int$ prefix for ppp_2026 display basis, got %q", got)
	}
	cf := engCN.QueryCashflow("en")
	if cf.PriceBasis != sim.DisplayPriceBasisPPP2026 || cf.AnnualOutflow != cf.TotalOutflow*12 {
		t.Fatalf("expected populated PPP cashflow view, got %+v", cf)
	}
	// 3. Verify capital controls block retail FX buy during ShockCurrencyCrisis.
	pcCN, _, _ := kernel.GetComponent[modern.PersonComponent](engCN.State.Entities.Get(engCN.State.ActiveActorID), engCN.Components, modern.CompPerson)
	if mrEnt, mrCur, okMR := modern.FindMacroRegime(engCN.State, engCN.Components); okMR && mrEnt != nil {
		mrCur.ActiveShocks = append(mrCur.ActiveShocks, modern.ActiveMacroShock{
			ID: "cc_test", Kind: modern.ShockCurrencyCrisis, Severity: 1.2,
			StartTick: 0, EndTick: 24, OriginCountryID: pcCN.ResidenceCountryID,
			AffectedCountries: []kernel.EntityID{pcCN.ResidenceCountryID},
		})
		_ = kernel.SetComponent(mrEnt, engCN.Components, modern.CompMacroRegime, mrCur)
	}
	fxBlock, _ := sim.MarshalPayload(sim.SwapRetailFXPayload{TargetCurrency: "usd", Direction: "buy", AmountLocal: 100_000})
	if prev := engCN.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSwapRetailFX, Payload: fxBlock}); prev.Valid {
		t.Fatal("expected capital controls to block retail FX buy during ShockCurrencyCrisis")
	}
	// 4. Exercise WireMarkets, WirePortfolio, WireInterrupts & WireMoney across all 3 DisplayPriceBasis modes.
	for _, basis := range []string{sim.DisplayPriceBasisNominal, sim.DisplayPriceBasisReal2026, sim.DisplayPriceBasisPPP2026} {
		engCN.SetDisplayPriceBasis(basis)
		m := engCN.WireMoney(500_000, "cny")
		if m.Formatted == "" {
			t.Fatalf("expected non-empty WireMoney for basis %s", basis)
		}
		if neg := engCN.FormatDisplayMoney(-500_000, "cny"); neg == "" {
			t.Fatalf("expected non-empty negative display money for basis %s", basis)
		}
	}
	if wm := engCN.WireMarkets("en", 0, 50); len(wm) == 0 {
		t.Fatal("expected non-empty WireMarkets with v2.18.0 expanded markets")
	}
	_ = engCN.WirePortfolio("en")
	engCN.State.PendingInterrupts = append(engCN.State.PendingInterrupts, kernel.PendingInterrupt{
		ID: "intr_wire_chk", StoryletID: "v2180_housing_privatization_china_1998",
		Title:   kernel.NewTextRef("modern.story.v2180_priv_china.title", nil),
		Body:    kernel.NewTextRef("modern.story.v2180_priv_china.body", nil),
		Choices: []kernel.InterruptChoice{{ID: "decline_privatization", Label: kernel.NewTextRef("modern.story.v2180_priv.choice_decline", nil)}},
	})
	if wi := engCN.WireInterrupts("en"); len(wi) == 0 {
		t.Fatal("expected non-empty WireInterrupts")
	}
	_ = engCN.WireScenarios("en")
	_ = engCN.WireVitalStatus("en")
	_ = engCN.WireScenarios("ru")
	_ = engCN.WireVitalStatus("ru")
	_ = engCN.WireMarkets("ru", 0, 50)
	_ = engCN.WirePortfolio("ru")
	_ = engCN.WireInterrupts("ru")
	_, _ = engCN.WireQueryGenericView("ru", "query.cashflow", nil)
	_, _ = engCN.WireQueryGenericView("en", "query.markets", nil)
	_, _ = engCN.WireQueryGenericView("ru", "query.markets", nil)
	_ = engCN.QueryActionsHub("ru", sim.ActionHubContext{})
	_ = engCN.QueryCashflow("ru")
	// Exercise additional v2.18.0 command edge branches (full HYSA withdrawal, retail FX sell, remote-onsite commute block).
	engUSA, err := sim.NewPlayableModernEngine(21810, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     26,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 3_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(USA): %v", err)
	}
	dep1, _ := sim.MarshalPayload(sim.DepositSavingsPayload{AmountLocal: 200_000})
	if _, aErr := engUSA.Apply(kernel.CommandEnvelope{Type: sim.CmdDepositSavings, Payload: dep1}); aErr != nil {
		t.Fatalf("deposit_savings 1: %v", aErr)
	}
	dep2, _ := sim.MarshalPayload(sim.DepositSavingsPayload{AmountLocal: 100_000})
	if _, aErr := engUSA.Apply(kernel.CommandEnvelope{Type: sim.CmdDepositSavings, Payload: dep2}); aErr != nil {
		t.Fatalf("deposit_savings 2 (existing account): %v", aErr)
	}
	wFull, _ := sim.MarshalPayload(sim.WithdrawSavingsPayload{AmountLocal: 300_000})
	if _, aErr := engUSA.Apply(kernel.CommandEnvelope{Type: sim.CmdWithdrawSavings, Payload: wFull}); aErr != nil {
		t.Fatalf("withdraw_savings full: %v", aErr)
	}
	fxBuyEUR, _ := sim.MarshalPayload(sim.SwapRetailFXPayload{TargetCurrency: "eur", Direction: "buy", AmountLocal: 150_000})
	if _, aErr := engUSA.Apply(kernel.CommandEnvelope{Type: sim.CmdSwapRetailFX, Payload: fxBuyEUR}); aErr != nil {
		t.Fatalf("swap_retail_fx buy EUR: %v", aErr)
	}
	fxSellEUR, _ := sim.MarshalPayload(sim.SwapRetailFXPayload{TargetCurrency: "eur", Direction: "sell", AmountLocal: 50_000})
	if _, aErr := engUSA.Apply(kernel.CommandEnvelope{Type: sim.CmdSwapRetailFX, Payload: fxSellEUR}); aErr != nil {
		t.Fatalf("swap_retail_fx sell EUR: %v", aErr)
	}
	// Onsite job blocks remote commute mode.
	actUSA := engUSA.State.Entities.Get(engUSA.State.ActiveActorID)
	_ = kernel.SetComponent(actUSA, engUSA.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 99, RemoteTier: modern.RemoteOnsite, Currency: "usd", MonthlySalary: 500_000,
	})
	if prev := engUSA.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetCommuteMode, Payload: []byte(`{"mode":"remote"}`)}); prev.Valid {
		t.Fatal("expected onsite job to block remote commute mode")
	}
	// Exercise Real 2026 & PPP 2026 CPI deflation paths on elevated CPIIndex + active HYSA/benefits cashflow rows.
	pcUSA, _, _ := kernel.GetComponent[modern.PersonComponent](actUSA, engUSA.Components, modern.CompPerson)
	if cEnt := engUSA.State.Entities.Get(pcUSA.ResidenceCountryID); cEnt != nil {
		if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, engUSA.Components, modern.CompCountry); okCC {
			cc.CPIIndex = 1.40
			_ = kernel.SetComponent(cEnt, engUSA.Components, modern.CompCountry, cc)
		}
	}
	pcUSA.ActiveChildBenefitKey = "modern.benefit.child.usa_ctc"
	pcUSA.ActiveDisabilityBenefitKey = "modern.benefit.disability.usa_ssdi"
	pcUSA.YTDInflowLocal = 1_200_000
	pcUSA.YTDOutflowLocal = 700_000
	_ = kernel.SetComponent(actUSA, engUSA.Components, modern.CompPerson, pcUSA)
	for _, basis := range []string{sim.DisplayPriceBasisReal2026, sim.DisplayPriceBasisPPP2026} {
		engUSA.SetDisplayPriceBasis(basis)
		_ = engUSA.FormatDisplayMoney(500_000, "usd")
		_ = engUSA.FormatDisplayMoney(500_000, "eur")
		_ = engUSA.WireMoney(500_000, "usd")
		_ = engUSA.WireMoney(500_000, "eur")
		_ = engUSA.QueryCashflow("en")
		_ = engUSA.QueryCashflow("ru")
	}
	// Exercise LocalClient passthroughs (ActivePackOrder, QueryPartnerRelocatePreview).
	cli := sim.NewInProcessClient(engUSA)
	_ = cli.ActivePackOrder()
	_ = cli.QueryPartnerRelocatePreview("en", pcUSA.ResidenceCityID, "")
	if err := engUSA.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation USA: %v", err)
	}
	// 5. Additional validation guards on v2.18.0 commands.
	for _, tc := range []kernel.CommandEnvelope{
		{Type: sim.CmdDepositSavings, Payload: []byte(`{"amount_local":0}`)},
		{Type: sim.CmdWithdrawSavings, Payload: []byte(`{"amount_local":0}`)},
		{Type: sim.CmdSwapRetailFX, Payload: []byte(`{"target_currency":"usd","direction":"sell","amount_local":999999999}`)},
		{Type: sim.CmdBorrowMoneylender, Payload: []byte(`{"amount_local":0}`)},
		{Type: sim.CmdSetCommuteMode, Payload: []byte(`{invalid`)},
		{Type: sim.CmdEnterShelter, Payload: []byte(`{"target_stage":"invalid_stage"}`)},
		{Type: sim.CmdCoOwnProperty, Payload: []byte(`{"co_owner_id":999999,"share_bps":5000}`)},
		{Type: sim.CmdCoOwnProperty, Payload: []byte(`{"co_owner_id":1,"share_bps":9500}`)},
	} {
		if prev := engCN.Preview("en", tc); prev.Valid {
			t.Fatalf("expected invalid preview for %s payload=%s", tc.Type, string(tc.Payload))
		}
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation RUS: %v", err)
	}
	if err := engCN.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation CHN: %v", err)
	}
}

func TestV2231UnemployedCashStrictDecreaseAndNamedBenefitCashflowVisibility(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(20260711, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "CHE",
		StartingAge:     30,
		StartingCashUSD: 2_500_000, // $25,000
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(CHE 30yo): %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)

	// Mild uncontrolled chronic condition (Severity 0.25 < 0.55) must NOT trigger ghost disability income,
	// and unemployed actor's cash MUST strictly decrease when expenses > 0!
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Chronics = []modern.ChronicCondition{{Kind: "asthma", Stage: "uncontrolled", Severity: 0.25}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

	cfZero := eng.QueryCashflow("en")
	if cfZero.TotalGrossInflow != 0 {
		t.Fatalf("expected 0 gross inflow for unemployed 30yo with mild chronic, got %d (%+v)", cfZero.TotalGrossInflow, cfZero.ActiveIncome)
	}
	if cfZero.TotalOutflow <= 0 {
		t.Fatalf("expected positive living expenses for 30yo, got %d", cfZero.TotalOutflow)
	}
	balBefore := ws.Ledger.Balance(actor.ID, cc.Currency)
	if _, err := eng.Advance(1); err != nil {
		t.Fatalf("Advance(1): %v", err)
	}
	balAfter := ws.Ledger.Balance(actor.ID, cc.Currency)
	if balAfter >= balBefore {
		t.Fatalf("unemployed actor with 0 shown income and %d outflow gained/kept cash: before=%d after=%d",
			cfZero.TotalOutflow, balBefore, balAfter)
	}

	// Severe disabling chronic condition (Severity 0.75 >= 0.55) DOES qualify for disability benefit,
	// AND QueryCashflow MUST explicitly itemize named_disability_benefit in ActiveIncome & TotalGrossInflow!
	hc.Chronics = []modern.ChronicCondition{{Kind: "copd", Stage: "uncontrolled", Severity: 0.75}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
	cfDis := eng.QueryCashflow("en")
	foundDis := false
	for _, ln := range cfDis.ActiveIncome {
		if ln.Key == "named_disability_benefit" && ln.AmountLocal > 0 {
			foundDis = true
			break
		}
	}
	if !foundDis || cfDis.TotalGrossInflow <= 0 {
		t.Fatalf("expected named_disability_benefit itemized in QueryCashflow.ActiveIncome, got %+v", cfDis.ActiveIncome)
	}
}
