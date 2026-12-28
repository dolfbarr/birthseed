package sim

import (
	"encoding/json"
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func TestV500AutopilotEquityCashBufferLiquidation(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(500901, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     34,
		StartingCashUSD: 1_000_000_000_00, // $1,000,000,000
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	// Pick a liquid USD equity market and seed a $1B equity holding directly, then drain cash to $0.
	mkts := eng.QueryMarkets("en", 0, 0)
	var targetEq EquityRow
	for _, eq := range mkts.Equities {
		if eq.Price > 0 && eq.Currency == cc.Currency && !eq.IsCompanyListing {
			targetEq = eq
			break
		}
	}
	if targetEq.MarketID == 0 {
		t.Fatal("expected at least one liquid USD equity market")
	}
	billionMinor := kernel.Amount(100_000_000_000) // $1B in cents
	billionMillis := int64((billionMinor * 1000) / targetEq.Price)
	ws.Graph.Add(kernel.Relation{
		From: actor.ID,
		To:   targetEq.MarketID,
		Kind: kernel.RelOwns,
		Meta: map[string]float64{
			"qty_millis":    float64(billionMillis),
			"qty":           math.Floor(float64(billionMillis) / 1000.0),
			"cost_basis":    float64(billionMinor / 2),
			"acquired_tick": 0,
		},
		CreatedAt: 0,
	})
	// Drain all cash to $0 (no arrears yet!).
	if bal := ws.Ledger.Balance(actor.ID, cc.Currency); bal > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test:zero_cash", false); err != nil {
			t.Fatalf("drain cash: %v", err)
		}
	}

	// Enable Autopilot (Balanced) and advance 1 tick so proactive finance runs.
	pc.Autopilot.Enabled = true
	pc.Autopilot.Preset = modern.AutopilotPresetBalanced
	if err := kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc); err != nil {
		t.Fatalf("set person autopilot: %v", err)
	}
	ws.Clock.Tick = 12

	prof, act, pcNow, _, ccNow, ok := eng.buildAutopilotProfile()
	if !ok {
		t.Fatal("buildAutopilotProfile failed")
	}
	if prof.ArrearsUSD != 0 {
		t.Fatalf("expected 0 arrears before proactive sell, got %d", prof.ArrearsUSD)
	}
	if prof.RunwayMonths >= 2.0 {
		t.Fatalf("expected <2m runway with $0 cash, got %.2f", prof.RunwayMonths)
	}

	executed := 0
	chronCount := 0
	didSell := eng.runProactiveLiquidityReplenishment(prof, act, &pcNow, &executed, 2, &chronCount)
	if !didSell || executed < 1 {
		t.Fatalf("expected proactive liquidity replenishment to sell equities, didSell=%v executed=%d", didSell, executed)
	}

	// Verify fractional shares sold > 1 full share (not capped at Qty: 1) and multi-month runway restored!
	rels := ws.Graph.FindBetween(actor.ID, targetEq.MarketID, kernel.RelOwns)
	if len(rels) == 0 {
		t.Fatal("expected billionaire to keep remaining equity stake after cash top-up")
	}
	remMillis := int64(math.Round(ws.Graph.Get(rels[0]).Meta["qty_millis"]))
	soldMillis := billionMillis - remMillis
	if soldMillis <= 1000 {
		t.Fatalf("expected Autopilot to sell >1 share (millis>1000) to refill cash runway, soldMillis=%d", soldMillis)
	}
	profAfter, _, _, _, _, okAfter := eng.buildAutopilotProfile()
	if !okAfter {
		t.Fatal("buildAutopilotProfile after sell failed")
	}
	if profAfter.RunwayMonths < 2.5 {
		t.Fatalf("expected multi-month cash runway >= 2.5m after equity sale, got %.2fm (cash=%d outflow=%d)",
			profAfter.RunwayMonths, profAfter.LiquidCashUSD, profAfter.MonthlyOutflowUSD)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation after autopilot liquidation: %v", err)
	}
	_ = ccNow
}

func TestV500AutoInvestReverseLiquidationAndRoboFee(t *testing.T) {
	t.Parallel()

	// 1. Auto-Invest Reverse DCA: $1B in equities, $0 cash -> sells equities & pays robo fee with SFC conservation.
	eng, err := NewPlayableModernEngine(500902, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     32,
		StartingCashUSD: 1_000_000_00, // $1,000,000
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	mkts := eng.QueryMarkets("en", 0, 0)
	var eqRow EquityRow
	for _, eq := range mkts.Equities {
		if eq.Price > 0 && eq.Currency == cc.Currency && !eq.IsCompanyListing {
			eqRow = eq
			break
		}
	}
	if eqRow.MarketID == 0 {
		t.Fatal("missing liquid USD equity")
	}

	billionMinor := kernel.Amount(100_000_000_000)
	billionMillis := int64((billionMinor * 1000) / eqRow.Price)
	ws.Clock.Tick = 10
	ws.Graph.Add(kernel.Relation{
		From: actor.ID,
		To:   eqRow.MarketID,
		Kind: kernel.RelOwns,
		Meta: map[string]float64{
			"qty_millis":    float64(billionMillis),
			"qty":           math.Floor(float64(billionMillis) / 1000.0),
			"cost_basis":    float64(billionMinor),
			"acquired_tick": 1,
			"last_buy_tick": 1,
		},
		CreatedAt: 1,
	})
	if bal := ws.Ledger.Balance(actor.ID, cc.Currency); bal > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test:zero_cash", false); err != nil {
			t.Fatalf("drain cash: %v", err)
		}
	}

	capPoolBefore := ws.Ledger.Balance(eng.CapPoolID, cc.Currency)
	envs := eng.RunMonthlyAutoInvestEnvelopes("en", AutoInvestConfig{
		Mode:          "balanced_50_50",
		Basis:         "cash_surplus",
		Pct:           25,
		ReserveMonths: 6,
	})
	if len(envs) < 1 {
		t.Fatalf("expected Auto-Invest reverse liquidation to emit >=1 CmdSellAsset envelope, got %d", len(envs))
	}
	if envs[0].Type != CmdSellAsset {
		t.Fatalf("expected CmdSellAsset envelope, got %q", envs[0].Type)
	}
	var sp SellAssetPayload
	if err := json.Unmarshal(envs[0].Payload, &sp); err != nil {
		t.Fatalf("unmarshal sell payload: %v", err)
	}
	if sp.AutoInvestFeeBps != AutoInvestRoboFeeBps {
		t.Fatalf("expected AutoInvestFeeBps=%d on reverse DCA sell, got %d", AutoInvestRoboFeeBps, sp.AutoInvestFeeBps)
	}
	cashAfter := ws.Ledger.Balance(actor.ID, cc.Currency)
	if cashAfter < 300_000 {
		t.Fatalf("expected cash reserve restored >= $3,000, got %d", cashAfter)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed after reverse DCA: %v", err)
	}
	_ = capPoolBefore

	// 2. Compare manual BuyAsset (0 bps) vs AutoInvest BuyAsset (75 bps) on identical order size.
	engManual, err := NewPlayableModernEngine(500903, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     30,
		StartingCashUSD: 5_000_000, // $50,000
	})
	if err != nil {
		t.Fatalf("engManual: %v", err)
	}
	engRobo, err := NewPlayableModernEngine(500903, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     30,
		StartingCashUSD: 5_000_000, // $50,000
	})
	if err != nil {
		t.Fatalf("engRobo: %v", err)
	}
	mMan := engManual.QueryMarkets("en", 0, 0).Equities[0]
	balBeforeMan := engManual.State.Ledger.Balance(engManual.State.ActiveActorID, mMan.Currency)
	rawMan, _ := MarshalPayload(BuyAssetPayload{MarketID: mMan.MarketID, Millis: 10_000})
	if _, err := engManual.Apply(kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: rawMan}); err != nil {
		t.Fatalf("manual buy_asset: %v", err)
	}
	spentMan := balBeforeMan - engManual.State.Ledger.Balance(engManual.State.ActiveActorID, mMan.Currency)

	balBeforeRobo := engRobo.State.Ledger.Balance(engRobo.State.ActiveActorID, mMan.Currency)
	rawRobo, _ := MarshalPayload(BuyAssetPayload{MarketID: mMan.MarketID, Millis: 10_000, AutoInvestFeeBps: AutoInvestRoboFeeBps})
	if _, err := engRobo.Apply(kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: rawRobo}); err != nil {
		t.Fatalf("robo buy_asset: %v", err)
	}
	spentRobo := balBeforeRobo - engRobo.State.Ledger.Balance(engRobo.State.ActiveActorID, mMan.Currency)
	if spentRobo <= spentMan {
		t.Fatalf("expected robo AutoInvest buy (%d) to cost strictly more than manual buy (%d)", spentRobo, spentMan)
	}
	if err := engRobo.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed after robo buy: %v", err)
	}

	// 3. Invalid AutoInvestFeeBps guards on BuyAsset, SellAsset, BuyBond.
	for _, badBps := range []int{-1, 501} {
		rBuy, _ := MarshalPayload(BuyAssetPayload{MarketID: mMan.MarketID, Millis: 1000, AutoInvestFeeBps: badBps})
		if _, err := engRobo.Apply(kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: rBuy}); err == nil {
			t.Fatalf("expected BuyAsset with bad AutoInvestFeeBps=%d to fail", badBps)
		}
		rSell, _ := MarshalPayload(SellAssetPayload{MarketID: mMan.MarketID, Millis: 1000, AutoInvestFeeBps: badBps})
		if _, err := engRobo.Apply(kernel.CommandEnvelope{Type: CmdSellAsset, Payload: rSell}); err == nil {
			t.Fatalf("expected SellAsset with bad AutoInvestFeeBps=%d to fail", badBps)
		}
		rBond, _ := MarshalPayload(BuyBondPayload{Principal: 100_000, AutoInvestFeeBps: badBps})
		if _, err := engRobo.Apply(kernel.CommandEnvelope{Type: CmdBuyBond, Payload: rBond}); err == nil {
			t.Fatalf("expected BuyBond with bad AutoInvestFeeBps=%d to fail", badBps)
		}
	}
}

func TestV500PartialSellAllAssetsPercent(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(500904, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     33,
		StartingCashUSD: 20_000_000, // $200,000
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	mkts := eng.QueryMarkets("en", 0, 0).Equities
	var eqA, eqB EquityRow
	for _, eq := range mkts {
		if eq.Price <= 0 || eq.IsCompanyListing || eq.Currency != kernel.ReserveCurrency {
			continue
		}
		if eqA.MarketID == 0 {
			eqA = eq
		} else if eq.SectorID != eqA.SectorID {
			eqB = eq
			break
		}
	}
	if eqA.MarketID == 0 || eqB.MarketID == 0 {
		t.Fatal("expected two distinct USD sector markets")
	}

	// Buy 100.000 shares (100_000 millis) of eqA and 40.000 shares (40_000 millis) of eqB.
	for _, ord := range []BuyAssetPayload{
		{MarketID: eqA.MarketID, Millis: 100_000},
		{MarketID: eqB.MarketID, Millis: 40_000},
	} {
		raw, _ := MarshalPayload(ord)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: raw}); err != nil {
			t.Fatalf("buy seed holding: %v", err)
		}
	}

	// Invalid Percent bounds must fail cleanly.
	for _, badPct := range []int{-1, 101} {
		raw, _ := MarshalPayload(SellAllAssetsPayload{Percent: badPct})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellAllAssets, Payload: raw}); err == nil {
			t.Fatalf("expected SellAllAssets with Percent=%d to fail", badPct)
		}
	}

	getHolding := func(mid kernel.EntityID) (int64, float64) {
		rels := ws.Graph.FindBetween(actorID, mid, kernel.RelOwns)
		if len(rels) == 0 {
			return 0, 0
		}
		rel := ws.Graph.Get(rels[0])
		return int64(math.Round(rel.Meta["qty_millis"])), rel.Meta["cost_basis"]
	}

	// 1. Sell 10% across all holdings -> eqA: 100k -> 90k, eqB: 40k -> 36k, proportional cost basis preserved.
	_, cbABefore := getHolding(eqA.MarketID)
	_, cbBBefore := getHolding(eqB.MarketID)
	raw10, _ := MarshalPayload(SellAllAssetsPayload{Percent: 10})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSellAllAssets, Payload: raw10}); !prev.Valid {
		t.Fatalf("SellAllAssets 10%% preview invalid: %+v", prev)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellAllAssets, Payload: raw10}); err != nil {
		t.Fatalf("SellAllAssets 10%%: %v", err)
	}
	mA, cbA := getHolding(eqA.MarketID)
	mB, cbB := getHolding(eqB.MarketID)
	if mA != 90_000 || mB != 36_000 {
		t.Fatalf("after 10%% sell: got mA=%d mB=%d, want 90000/36000", mA, mB)
	}
	if math.Abs(cbA-cbABefore*0.90) > 2.0 || math.Abs(cbB-cbBBefore*0.90) > 2.0 {
		t.Fatalf("cost basis not preserved proportionally: cbA=%.1f (want ~%.1f), cbB=%.1f (want ~%.1f)", cbA, cbABefore*0.90, cbB, cbBBefore*0.90)
	}

	// 2. Sell 25% of eqA's sector only -> eqA: 90k -> 67.5k, eqB unchanged at 36k.
	rawSec25, _ := MarshalPayload(SellAllAssetsPayload{SectorID: eqA.SectorID, Percent: 25})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellAllAssets, Payload: rawSec25}); err != nil {
		t.Fatalf("SellAllAssets sector 25%%: %v", err)
	}
	mA2, _ := getHolding(eqA.MarketID)
	mB2, _ := getHolding(eqB.MarketID)
	if mA2 != 67_500 || mB2 != 36_000 {
		t.Fatalf("after sector 25%% sell: got mA=%d mB=%d, want 67500/36000", mA2, mB2)
	}

	// 3. Sell 50% across both -> eqA: 67.5k -> 33.75k, eqB: 36k -> 18k.
	raw50, _ := MarshalPayload(SellAllAssetsPayload{Percent: 50})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellAllAssets, Payload: raw50}); err != nil {
		t.Fatalf("SellAllAssets 50%%: %v", err)
	}
	mA3, _ := getHolding(eqA.MarketID)
	mB3, _ := getHolding(eqB.MarketID)
	if mA3 != 33_750 || mB3 != 18_000 {
		t.Fatalf("after 50%% sell: got mA=%d mB=%d, want 33750/18000", mA3, mB3)
	}

	// 4. SBLOC collateral headroom blocks excess liquidation on 50% sell when LTV is maxed.
	collatLocal, _, _ := modern.ComputeEligibleSBLOCCollateral(ws, eng.Components, actorID, kernel.ReserveCurrency)
	loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:sbloc", Alive: true})
	_ = kernel.SetComponent(loanEnt, eng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind:           modern.LoanKindSBLOC,
		Currency:           kernel.ReserveCurrency,
		RemainingPrincipal: collatLocal, // >50% LTV -> zero headroom
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: loanEnt.ID, Kind: kernel.RelOwes})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSellAllAssets, Payload: raw50}); prev.Valid || prev.Status != wire.ActionStatusBlocked {
		t.Fatalf("expected SBLOC-maxed partial sell blocked, got %+v", prev)
	}
	// Remove SBLOC loan.
	loanEnt.Alive = false

	// 5. IPO founder lockup skips locked stock while selling 100% of unlocked holdings.
	mEntB := ws.Entities.Get(eqB.MarketID)
	mcB, _, _ := kernel.GetComponent[modern.MarketComponent](mEntB, eng.Components, modern.CompMarket)
	mcB.IsCompanyListing = true
	mcB.FounderID = actorID
	mcB.FounderLockupUntil = ws.Clock.Tick + 6
	_ = kernel.SetComponent(mEntB, eng.Components, modern.CompMarket, mcB)

	raw100, _ := MarshalPayload(SellAllAssetsPayload{Percent: 100})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellAllAssets, Payload: raw100}); err != nil {
		t.Fatalf("SellAllAssets 100%% with IPO lockup on eqB: %v", err)
	}
	mA4, _ := getHolding(eqA.MarketID)
	mB4, _ := getHolding(eqB.MarketID)
	if mA4 != 0 {
		t.Fatalf("expected unlocked eqA fully liquidated on 100%% sell, rem=%d", mA4)
	}
	if mB4 != 18_000 {
		t.Fatalf("expected IPO-locked eqB preserved untouched, got %d", mB4)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed after partial/full sell_all_assets: %v", err)
	}
}
