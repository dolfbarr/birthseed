package sim

import (
	"encoding/json"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func TestV450EquitiesBuySellAllAndSBLOC(t *testing.T) {
	t.Parallel()

	// 1. computeEquitySlippageBps edge cases & monotonicity.
	if computeEquitySlippageBps(0, 0, 1_000_000, true) != 0 {
		t.Fatal("zero order flow must produce 0 slippage")
	}
	sBuySmall := computeEquitySlippageBps(0, 10_000_000, 0, true)
	sBuyLarge := computeEquitySlippageBps(200_000_000, 100_000_000, 1_000_000_000, true)
	sSellLarge := computeEquitySlippageBps(-200_000_000, 100_000_000, 1_000_000_000, false)
	if sBuyLarge <= sBuySmall || sSellLarge <= sBuySmall || sBuyLarge > 2500 {
		t.Fatalf("slippage bounds/ordering failed: small=%d buyL=%d sellL=%d", sBuySmall, sBuyLarge, sSellLarge)
	}

	eng, err := NewPlayableModernEngine(4580, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 50_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Pick two live markets (and configure one as a company listing linked to a public firm).
	mIDs := ws.Entities.ByKind(kernel.KindMarket)
	if len(mIDs) < 2 {
		t.Fatalf("expected >= 2 markets, got %d", len(mIDs))
	}
	m1 := mIDs[0]
	m2 := mIDs[1]
	m1Ent := ws.Entities.Get(m1)
	mc1, _, _ := kernel.GetComponent[modern.MarketComponent](m1Ent, eng.Components, modern.CompMarket)
	pubBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(pubBiz, eng.Components, modern.CompFirm, modern.FirmComponent{
		PublicMarketID: m1,
		CapTable: []modern.EquityHolder{
			{HolderID: 99999, Role: modern.EquityRoleVC, EquityBps: 2000, Active: true},
			{HolderID: 0, Role: modern.EquityRolePublicFloat, EquityBps: 8000, Active: true},
		},
	})
	mc1.IsCompanyListing = true
	mc1.IssuerBusinessID = pubBiz.ID
	mc1.TotalSharesMillis = 100_000 // 100 shares
	mc1.FounderID = actor.ID
	mc1.FounderLockupUntil = 0
	mc1.Price = 100_000 // $1,000/share
	mc1.Currency = kernel.ReserveCurrency
	_ = kernel.SetComponent(m1Ent, eng.Components, modern.CompMarket, mc1)

	m2Ent := ws.Entities.Get(m2)
	mc2, _, _ := kernel.GetComponent[modern.MarketComponent](m2Ent, eng.Components, modern.CompMarket)
	mc2.Price = 100_000
	mc2.Currency = kernel.ReserveCurrency
	_ = kernel.SetComponent(m2Ent, eng.Components, modern.CompMarket, mc2)

	// --- BuyAsset Plan guards: bad JSON, underage, custody, unbanked, qty<=0, unknown market, insufficient cash ---
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad buy_asset JSON must fail")
	}
	setPC := func(fn func(*modern.PersonComponent)) {
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		fn(&pc)
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	}
	buyRaw1, _ := MarshalPayload(BuyAssetPayload{MarketID: m1, Qty: 10})
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 16 })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: buyRaw1}); p.Valid || p.Status != wire.ActionStatusAgeLocked {
		t.Fatalf("underage buy preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 28; pc.LegalStatus = modern.LegalStatusIncarcerated })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: buyRaw1}); p.Valid || p.Status != wire.ActionStatusBlocked {
		t.Fatalf("incarcerated buy preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) {
		pc.LegalStatus = modern.LegalStatusClean
		pc.BankingTier = modern.BankingTierUnbanked
	})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: buyRaw1}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("unbanked buy preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) { pc.BankingTier = modern.BankingTierFormalBank })
	zeroBuy, _ := MarshalPayload(BuyAssetPayload{MarketID: m1, Qty: 0})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: zeroBuy}); err == nil {
		t.Fatal("zero qty buy must fail")
	}
	unkBuy, _ := MarshalPayload(BuyAssetPayload{MarketID: 999999, Qty: 1})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: unkBuy}); err == nil {
		t.Fatal("unknown market buy must fail")
	}
	hugeBuy, _ := MarshalPayload(BuyAssetPayload{MarketID: m1, Qty: 999_999})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: hugeBuy}); p.Valid || p.Status != wire.ActionStatusNeedCash {
		t.Fatalf("insufficient cash buy preview = %+v", p)
	}

	// BuyAsset happy path (initial lot + second buy merging cost basis & triggering wash-sale adjustment + cap table sync).
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: buyRaw1}); err != nil {
		t.Fatalf("first BuyAsset: %v", err)
	}
	// Verify public firm cap table updated with actor's 10/100 = 1000 bps stake!
	fcAfter, _, _ := kernel.GetComponent[modern.FirmComponent](pubBiz, eng.Components, modern.CompFirm)
	foundActor := false
	for _, eh := range fcAfter.CapTable {
		if eh.HolderID == actor.ID && eh.EquityBps == 1000 {
			foundActor = true
		}
	}
	if !foundActor {
		t.Fatalf("cap table not synced on buy: %+v", fcAfter.CapTable)
	}
	// Trigger wash-sale disallowance on second buy in same market.
	setPC(func(pc *modern.PersonComponent) {
		modern.BookCapitalGainOrLoss(&pc.TaxLedger, ws.Clock.Year(ws.Clock.Tick), ws.Clock.Tick, kernel.ReserveCurrency, m1, 100_000, 150_000)
	})
	buyFrac, _ := MarshalPayload(BuyAssetPayload{MarketID: m1, Millis: 5_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: buyFrac}); err != nil {
		t.Fatalf("second fractional BuyAsset (wash sale): %v", err)
	}
	// Also buy m2 for multi-leg SellAllAssets tests.
	buyM2, _ := MarshalPayload(BuyAssetPayload{MarketID: m2, Qty: 10})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: buyM2}); err != nil {
		t.Fatalf("BuyAsset m2: %v", err)
	}

	// --- SellAsset guards: bad JSON, underage, qty<=0, no holding, frozen, >owned, IPO lockup, SBLOC floor ---
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellAsset, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad sell_asset JSON must fail")
	}
	sellRaw1, _ := MarshalPayload(SellAssetPayload{MarketID: m1, Qty: 5})
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 16 })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSellAsset, Payload: sellRaw1}); p.Valid || p.Status != wire.ActionStatusAgeLocked {
		t.Fatalf("underage sell preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 28 })
	zeroSell, _ := MarshalPayload(SellAssetPayload{MarketID: m1, Qty: 0})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellAsset, Payload: zeroSell}); err == nil {
		t.Fatal("zero qty sell must fail")
	}
	noHoldSell, _ := MarshalPayload(SellAssetPayload{MarketID: 999999, Qty: 1})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSellAsset, Payload: noHoldSell}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("no holding sell preview = %+v", p)
	}
	tooManySell, _ := MarshalPayload(SellAssetPayload{MarketID: m1, Qty: 500})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSellAsset, Payload: tooManySell}); p.Valid || p.Status != wire.ActionStatusBlocked {
		t.Fatalf("oversell preview = %+v", p)
	}
	// Sanctions frozen guard.
	relIDs := ws.Graph.FindBetween(actor.ID, m1, kernel.RelOwns)
	rel1 := ws.Graph.Get(relIDs[0])
	rel1.Meta["frozen_by"] = 1
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSellAsset, Payload: sellRaw1}); p.Valid || p.Status != wire.ActionStatusBlocked {
		t.Fatalf("frozen asset sell preview = %+v", p)
	}
	rel1.Meta["frozen_by"] = 0
	// IPO lockup guard on both SellAsset and ComputeMaxSellableAssetMillis.
	mc1.FounderLockupUntil = ws.Clock.Tick + 6
	_ = kernel.SetComponent(m1Ent, eng.Components, modern.CompMarket, mc1)
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSellAsset, Payload: sellRaw1}); p.Valid || p.Status != wire.ActionStatusCooldown {
		t.Fatalf("IPO lockup sell preview = %+v", p)
	}
	if maxM, reason, left := ComputeMaxSellableAssetMillis(ws, eng.Components, actor.ID, m1); maxM != 0 || reason != "ipo_lockup" || left != 6 {
		t.Fatalf("ComputeMaxSellableAssetMillis lockup = (%d,%q,%d)", maxM, reason, left)
	}
	mc1.FounderLockupUntil = 0
	// Raise m1 price so partial sale realizes capital gain (testing CGT + loss offset).
	mc1.Price = 160_000
	_ = kernel.SetComponent(m1Ent, eng.Components, modern.CompMarket, mc1)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellAsset, Payload: sellRaw1}); err != nil {
		t.Fatalf("partial SellAsset with gain: %v", err)
	}

	// ComputeMaxSellableAssetMillis with nil/missing and active SBLOC collateral headroom clamp!
	if maxM, _, _ := ComputeMaxSellableAssetMillis(nil, eng.Components, actor.ID, m1); maxM != 0 {
		t.Fatal("nil ws max sellable must be 0")
	}
	sblocEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(sblocEnt, eng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind:           modern.LoanKindSBLOC,
		Currency:           kernel.ReserveCurrency,
		RemainingPrincipal: 1_000_000, // needs >= 2_000_000 collateral at 50% LTV
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: sblocEnt.ID, Kind: kernel.RelOwes})
	maxM, reason, _ := ComputeMaxSellableAssetMillis(ws, eng.Components, actor.ID, m1)
	if reason != "sbloc_collateral" || maxM >= 10_000 {
		t.Fatalf("expected SBLOC clamp on m1: maxM=%d reason=%q", maxM, reason)
	}
	// Make SBLOC huge so SellAllAssets reports sbloc_collateral_locked.
	_ = kernel.SetComponent(sblocEnt, eng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind:           modern.LoanKindSBLOC,
		Currency:           kernel.ReserveCurrency,
		RemainingPrincipal: 50_000_000,
	})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSellAllAssets}); p.Valid || p.Status != wire.ActionStatusBlocked {
		t.Fatalf("SBLOC locked SellAllAssets preview = %+v", p)
	}
	// Remove SBLOC, lower m2 price for a losing leg + keep m1 profitable -> tests intra-batch loss netting in SellAllAssets!
	sblocEnt.Alive = false
	mc2.Price = 70_000
	_ = kernel.SetComponent(m2Ent, eng.Components, modern.CompMarket, mc2)

	// Bad JSON & underage & empty sector SellAllAssets guards.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellAllAssets, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad sell_all_assets JSON must fail")
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 16 })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSellAllAssets}); p.Valid || p.Status != wire.ActionStatusAgeLocked {
		t.Fatalf("underage sell_all preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 28 })
	badSecRaw, _ := MarshalPayload(SellAllAssetsPayload{SectorID: "nonexistent_sector"})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSellAllAssets, Payload: badSecRaw}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("empty sector sell_all preview = %+v", p)
	}
	// Execute SellAllAssets across both m1 (gain) and m2 (loss).
	balBefore := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellAllAssets}); err != nil {
		t.Fatalf("SellAllAssets execute: %v", err)
	}
	if ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency) <= balBefore {
		t.Fatal("SellAllAssets should credit net proceeds")
	}
	if len(ws.Graph.FindBetween(actor.ID, m1, kernel.RelOwns)) != 0 || len(ws.Graph.FindBetween(actor.ID, m2, kernel.RelOwns)) != 0 {
		t.Fatal("SellAllAssets should close both equity holdings")
	}
}
