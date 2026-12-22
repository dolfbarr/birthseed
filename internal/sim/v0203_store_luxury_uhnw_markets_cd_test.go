package sim_test

import (
	"bytes"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func advanceMonthsResolveInterrupts(t *testing.T, eng *sim.Engine, months int) {
	t.Helper()
	for i := 0; i < months; i++ {
		for guard := 0; guard < 16 && len(eng.State.PendingInterrupts) > 0; guard++ {
			intr := eng.State.PendingInterrupts[0]
			resolved := false
			for _, ch := range intr.Choices {
				raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: ch.ID})
				env := kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}
				if eng.Preview("en", env).Valid {
					if _, err := eng.Apply(env); err != nil {
						t.Fatalf("ResolveInterrupt(%s/%s): %v", intr.StoryletID, ch.ID, err)
					}
					resolved = true
					break
				}
			}
			if !resolved {
				t.Fatalf("no resolvable choice for pending interrupt %s (%s)", intr.ID, intr.StoryletID)
			}
		}
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("Advance(%d): %v", i, err)
		}
	}
	for guard := 0; guard < 16 && len(eng.State.PendingInterrupts) > 0; guard++ {
		intr := eng.State.PendingInterrupts[0]
		resolved := false
		for _, ch := range intr.Choices {
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: ch.ID})
			env := kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}
			if eng.Preview("en", env).Valid {
				if _, err := eng.Apply(env); err != nil {
					t.Fatalf("ResolveInterrupt(%s/%s): %v", intr.StoryletID, ch.ID, err)
				}
				resolved = true
				break
			}
		}
		if !resolved {
			t.Fatalf("no resolvable choice for pending interrupt %s (%s)", intr.ID, intr.StoryletID)
		}
	}
}

func TestV0203CollectiblesAppreciationAndCGTSell(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20301, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     32,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 250_000_000, // $2.5M
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	mustApply := func(cmdType string, payload any) sim.ActionPlan {
		t.Helper()
		raw, mErr := sim.MarshalPayload(payload)
		if mErr != nil {
			t.Fatalf("marshal %s: %v", cmdType, mErr)
		}
		env := kernel.CommandEnvelope{Type: cmdType, Payload: raw}
		plan, aErr := eng.Apply(env)
		if aErr != nil {
			t.Fatalf("apply %s: %v", cmdType, aErr)
		}
		return plan
	}

	mustApply(sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "tourbillon_watch"})
	mustApply(sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "blue_chip_art_collection"})

	items0 := eng.QueryItems("en")
	var watchID, artID kernel.EntityID
	for _, cat := range items0.Catalog {
		if cat.DefID == "tourbillon_watch" && cat.AppreciationPerMonth <= 0 {
			t.Fatalf("expected tourbillon_watch catalog AppreciationPerMonth > 0, got %v", cat.AppreciationPerMonth)
		}
	}
	for _, own := range items0.OwnedItems {
		if own.DefID == "tourbillon_watch" {
			watchID = own.EntityID
			if own.AppreciationPerMonth <= 0 {
				t.Fatalf("expected owned tourbillon_watch AppreciationPerMonth > 0, got %v", own.AppreciationPerMonth)
			}
		}
		if own.DefID == "blue_chip_art_collection" {
			artID = own.EntityID
		}
	}
	if watchID == 0 || artID == 0 {
		t.Fatalf("expected both collectibles owned, watchID=%d artID=%d", watchID, artID)
	}

	// Age tourbillon_watch by 36 months so appreciation exceeds spread, and age art far back to test 4.0x cap.
	watchEnt := ws.Entities.Get(watchID)
	watchIC, _, _ := kernel.GetComponent[modern.ItemComponent](watchEnt, eng.Components, modern.CompItem)
	watchIC.AcquiredTick = ws.Clock.Tick - 36
	_ = kernel.SetComponent(watchEnt, eng.Components, modern.CompItem, watchIC)

	artEnt := ws.Entities.Get(artID)
	artIC, _, _ := kernel.GetComponent[modern.ItemComponent](artEnt, eng.Components, modern.CompItem)
	artIC.AcquiredTick = ws.Clock.Tick - 1200
	_ = kernel.SetComponent(artEnt, eng.Components, modern.CompItem, artIC)

	itemsAged := eng.QueryItems("en")
	var watchRow, artRow *sim.OwnedItemRow
	for i := range itemsAged.OwnedItems {
		r := &itemsAged.OwnedItems[i]
		switch r.EntityID {
		case watchID:
			watchRow = r
		case artID:
			artRow = r
		}
	}
	if watchRow == nil || watchRow.AppreciationPct <= 0 || watchRow.ResaleLocal <= watchIC.PurchasePrice {
		t.Fatalf("expected appreciated tourbillon_watch resale above purchase %d, got %+v", watchIC.PurchasePrice, watchRow)
	}
	if artRow == nil || artRow.ResaleLocal > artIC.PurchasePrice*4 {
		t.Fatalf("expected 4.0x collectible cap <= %d, got %d", artIC.PurchasePrice*4, artRow.ResaleLocal)
	}

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	treasBefore := ws.Ledger.Balance(cc.TreasuryID, cc.Currency)

	// Verify read-only Preview vs Apply and CGT transfer on collectible resale gain.
	sellRaw, _ := sim.MarshalPayload(sim.SellItemPayload{ItemID: artID})
	sellEnv := kernel.CommandEnvelope{Type: sim.CmdSellItem, Payload: sellRaw}
	beforeSnap, _ := eng.EncodeSnapshot()
	prev := eng.Preview("en", sellEnv)
	if !prev.Valid {
		t.Fatalf("expected collectible sell preview valid, got %q", prev.ErrorText)
	}
	afterSnap, _ := eng.EncodeSnapshot()
	if !bytes.Equal(beforeSnap, afterSnap) {
		t.Fatal("Preview(CmdSellItem) mutated snapshot")
	}
	if _, err := eng.Apply(sellEnv); err != nil {
		t.Fatalf("Apply(CmdSellItem art): %v", err)
	}
	treasAfter := ws.Ledger.Balance(cc.TreasuryID, cc.Currency)
	if treasAfter <= treasBefore {
		t.Fatalf("expected CGT transferred to country treasury on appreciated art sale (before=%d after=%d)", treasBefore, treasAfter)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestV0203ATPLPilotGateJetDiscountUHNWLifestyleAndSubs(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20302, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     35,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 6_000_000_000, // $60M
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. light_aircraft is blocked until actor holds atpl_pilot tag.
	rawLA, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "light_aircraft"})
	envLA := kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLA}
	prevBlockedEN := eng.Preview("en", envLA)
	prevBlockedRU := eng.Preview("ru", envLA)
	if prevBlockedEN.Valid || prevBlockedRU.Valid {
		t.Fatalf("expected light_aircraft blocked without atpl_pilot tag")
	}
	if !strings.Contains(prevBlockedEN.ErrorText, "ATPL") || prevBlockedRU.ErrorText == "" {
		t.Fatalf("unexpected ATPL gate errors: en=%q ru=%q", prevBlockedEN.ErrorText, prevBlockedRU.ErrorText)
	}

	if actor.Tags == nil {
		actor.Tags = make(map[string]bool)
	}
	actor.Tags["atpl_pilot"] = true
	if !eng.Preview("en", envLA).Valid {
		t.Fatalf("expected light_aircraft unlocked with atpl_pilot tag, got %q", eng.Preview("en", envLA).ErrorText)
	}
	if _, err := eng.Apply(envLA); err != nil {
		t.Fatalf("Apply light_aircraft: %v", err)
	}
	var laID kernel.EntityID
	for _, own := range eng.QueryItems("en").OwnedItems {
		if own.DefID == "light_aircraft" {
			laID = own.EntityID
			break
		}
	}
	if laID == 0 {
		t.Fatal("expected light_aircraft owned")
	}
	sellLARaw, _ := sim.MarshalPayload(sim.SellItemPayload{ItemID: laID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSellItem, Payload: sellLARaw}); err != nil {
		t.Fatalf("Sell light_aircraft before private_jet: %v", err)
	}

	// 2. Private jet discount (-30% upkeep) with atpl_pilot tag & NomadBurnoutActive stress exemption.
	if num, den := modern.PrivateJetUpkeepScale(ws, actor.ID, "private_jet"); num != 70 || den != 100 {
		t.Fatalf("expected 70/100 ATPL crew discount, got %d/%d", num, den)
	}
	rawJet, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "private_jet"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawJet}); err != nil {
		t.Fatalf("Apply private_jet: %v", err)
	}

	// 3. UHNW subscriptions: chef (+6 BW save), security (-70% crime hazard), wealth manager (+150 bps yield).
	for _, subID := range []string{"private_chef_housekeeper", "private_security_detail", "private_wealth_manager"} {
		rawSub, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: subID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawSub}); err != nil {
			t.Fatalf("Apply %s: %v", subID, err)
		}
	}

	// Compare CD quote before/after removing wealth manager effect vs live with manager.
	mktsWithMgr := eng.QueryMarkets("en", 0, 0)
	if len(mktsWithMgr.CDQuotes) == 0 {
		t.Fatal("expected CDQuotes populated")
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.NomadBurnoutActive = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	agg := modern.AggregateActorItemEffects(ws, eng.Components, eng.Bundle, actor.ID, nil, nil, &pc, nil)
	if agg.DomesticBWSave != 6 || agg.CrimeHazardDiscount < 0.69 || agg.WealthYieldBonusBps < 150 || !agg.TravelLDRStressExempt {
		t.Fatalf("unexpected UHNW aggregated effects: %+v", agg)
	}

	// Compare 12m CD quote with wealth manager vs baseline computation.
	var quote12m float64
	for _, q := range mktsWithMgr.CDQuotes {
		if q.TenorMonths == 12 {
			quote12m = q.AnnualRate
		}
	}
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	base12m := modern.ComputeCDAnnualRate(cEnt.BaseStats["modern:stat:policy_rate"], 12, 0)
	if quote12m <= base12m {
		t.Fatalf("expected private_wealth_manager to boost CD yield above baseline (%v <= %v)", quote12m, base12m)
	}

	// 4. LifestyleUltra command Plan/Execute + monthly advance + conservation.
	rawUltra, _ := sim.MarshalPayload(sim.SetLifestylePayload{Tier: modern.LifestyleUltra})
	envUltra := kernel.CommandEnvelope{Type: sim.CmdSetLifestyle, Payload: rawUltra}
	planUltra, err := eng.Apply(envUltra)
	if err != nil {
		t.Fatalf("Apply CmdSetLifestyle(ultra): %v", err)
	}
	if len(planUltra.GuaranteedDeltas) == 0 || planUltra.GuaranteedDeltas[0].After == "" {
		t.Fatalf("expected non-empty LifestyleUltra guaranteed delta")
	}
	if ch := eng.QueryCharacter("en"); ch.LifestyleTier != modern.LifestyleUltra {
		t.Fatalf("expected CharacterView LifestyleTier=%q, got %q", modern.LifestyleUltra, ch.LifestyleTier)
	}
	advanceMonthsResolveInterrupts(t, eng, 1)
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}

	// 5. Bilingual catalog/credential/subscription/actions coverage + affluent autopilot tick.
	if itRU := eng.QueryItems("ru"); len(itRU.Catalog) < 40 || len(itRU.OwnedItems) == 0 {
		t.Fatalf("expected RU catalog >= 40 and owned items > 0, got %d/%d", len(itRU.Catalog), len(itRU.OwnedItems))
	}
	for _, lang := range []string{"en", "ru"} {
		creds := eng.QueryCredentials(lang, true)
		if len(creds.Licenses)+len(creds.Certifications) == 0 {
			t.Fatalf("expected [%s] credentials populated", lang)
		}
		subs := eng.QuerySubscriptions(lang)
		if len(subs.Catalog)+len(subs.ActivePlans) == 0 {
			t.Fatalf("expected [%s] subscriptions populated", lang)
		}
		hub := eng.QueryActionsHub(lang, sim.ActionHubContext{})
		if len(hub.Categories) == 0 {
			t.Fatalf("expected [%s] Actions Hub categories", lang)
		}
	}
	on := true
	msOff := modern.MilestoneGuardrailsForMode(modern.MilestoneModeOff)
	apRaw, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{
		Enabled: &on, Preset: modern.AutopilotPresetAmbitious, Milestones: &msOff,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: apRaw}); err != nil {
		t.Fatalf("ToggleAutopilot: %v", err)
	}
	if _, err := eng.Advance(3); err != nil {
		t.Fatalf("Advance UHNW autopilot: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation post-autopilot: %v", err)
	}
}

func TestV0203GlobalMarketsZeroDivsFractionalAndSnapshotBackfill(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20303, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     30,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 50_000_000, // $500K
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State

	mktsEN := eng.QueryMarkets("en", 0, 0)
	mktsRU := eng.QueryMarkets("ru", 0, 0)
	if len(mktsEN.Equities) != len(mktsRU.Equities) {
		t.Fatalf("expected equal equity counts EN/RU: %d vs %d", len(mktsEN.Equities), len(mktsRU.Equities))
	}

	wantGlobalSectors := map[string]string{
		"etf_world":     modern.AssetClassIndexETF,
		"etf_us500":     modern.AssetClassIndexETF,
		"etf_eu":        modern.AssetClassIndexETF,
		"etf_apac":      modern.AssetClassIndexETF,
		"etf_em":        modern.AssetClassIndexETF,
		"gold":          modern.AssetClassGold,
		"commodities":   modern.AssetClassCommodity,
		"crypto_majors": modern.AssetClassCrypto,
	}
	seenGlobal := make(map[string]sim.EquityRow)
	for _, eq := range mktsEN.Equities {
		if wantClass, ok := wantGlobalSectors[eq.SectorID]; ok {
			if eq.AssetClass != wantClass || eq.CountryISO3 != "GLB" || eq.AssetClassText == "" {
				t.Fatalf("unexpected global market row %+v", eq)
			}
			if modern.IsNonDividendAssetClass(eq.AssetClass) && (eq.QuarterlyDividend != 0 || eq.DividendYieldPct != 0) {
				t.Fatalf("expected zero dividend on non-yielding market %+v", eq)
			}
			seenGlobal[eq.SectorID] = eq
		}
	}
	if len(seenGlobal) != len(wantGlobalSectors) {
		t.Fatalf("expected all %d global benchmarks, got %d (%v)", len(wantGlobalSectors), len(seenGlobal), seenGlobal)
	}
	for _, eq := range mktsRU.Equities {
		if _, ok := wantGlobalSectors[eq.SectorID]; ok && eq.AssetClassText == "" {
			t.Fatalf("expected localized RU AssetClassText on %q", eq.SectorID)
		}
	}

	// Buy fractional 0.500 share of WRLD ETF and 1.000 unit of CRYP, step across tick 3 quarter dividend.
	wrld := seenGlobal["etf_world"]
	cryp := seenGlobal["crypto_majors"]
	rawBuyETF, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: wrld.MarketID, Millis: 500})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawBuyETF}); err != nil {
		t.Fatalf("Buy fractional ETF: %v", err)
	}
	rawBuyCryp, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: cryp.MarketID, Millis: 1000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawBuyCryp}); err != nil {
		t.Fatalf("Buy crypto_majors: %v", err)
	}
	if ws.Clock.Tick < 3 {
		advanceMonthsResolveInterrupts(t, eng, int(3-ws.Clock.Tick))
	}
	if cashflow := eng.QueryCashflow("en"); cashflow.TotalPassiveInflow <= 0 {
		t.Fatalf("expected fractional ETF dividend in cashflow/income checks, got %+v", cashflow)
	}
	mktsPost := eng.QueryMarkets("en", 0, 0)
	for _, eq := range mktsPost.Equities {
		if eq.SectorID == "crypto_majors" && eq.QuarterlyDividend != 0 {
			t.Fatalf("expected crypto_majors QuarterlyDividend to remain 0 after quarter tick, got %d", eq.QuarterlyDividend)
		}
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}

	// Snapshot backfill: remove all 8 global benchmark entities, encode snapshot, LoadSnapshot into fresh engine.
	for _, eq := range seenGlobal {
		ws.Entities.Delete(eq.MarketID)
	}
	ws.Entities.RebuildIndexes()
	snap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	eng2, err := sim.NewModernEngine(20303, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	if _, err := eng2.LoadSnapshot(snap); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	mktsBackfilled := eng2.QueryMarkets("en", 0, 0)
	foundCount := 0
	for _, eq := range mktsBackfilled.Equities {
		if _, ok := wantGlobalSectors[eq.SectorID]; ok {
			foundCount++
		}
	}
	if foundCount != len(wantGlobalSectors) {
		t.Fatalf("expected LoadSnapshot to backfill all %d global benchmarks, got %d", len(wantGlobalSectors), foundCount)
	}
}

func TestV0203CertificatesOfDepositAndOffshorePrivateBanking(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20304, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     34,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 250_000_000, // $2.5M
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Negative / validation coverage (bad tenor, below $100 min).
	badTenorRaw, _ := sim.MarshalPayload(sim.OpenCDPayload{Principal: 100_000, TenorMonths: 7})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOpenCD, Payload: badTenorRaw}); prev.Valid {
		t.Fatal("expected invalid CD tenor 7 to fail Preview")
	}
	tooSmallRaw, _ := sim.MarshalPayload(sim.OpenCDPayload{Principal: 5_000, TenorMonths: 12})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOpenCD, Payload: tooSmallRaw}); prev.Valid {
		t.Fatal("expected sub-$100 CD principal to fail Preview")
	}

	openCheck := func(principal kernel.Amount, tenor int) kernel.EntityID {
		t.Helper()
		raw, _ := sim.MarshalPayload(sim.OpenCDPayload{Principal: principal, TenorMonths: tenor})
		env := kernel.CommandEnvelope{Type: sim.CmdOpenCD, Payload: raw}
		beforeSnap, _ := eng.EncodeSnapshot()
		prevEN := eng.Preview("en", env)
		prevRU := eng.Preview("ru", env)
		if !prevEN.Valid || !prevRU.Valid || len(prevEN.GuaranteedDeltas) == 0 {
			t.Fatalf("expected valid OpenCD preview (%dm): en=%q ru=%q", tenor, prevEN.ErrorText, prevRU.ErrorText)
		}
		afterSnap, _ := eng.EncodeSnapshot()
		if !bytes.Equal(beforeSnap, afterSnap) {
			t.Fatalf("Preview(CmdOpenCD %dm) mutated snapshot", tenor)
		}
		if _, err := eng.Apply(env); err != nil {
			t.Fatalf("Apply(CmdOpenCD %dm): %v", tenor, err)
		}
		wantTenor := tenor
		if wantTenor == 0 {
			wantTenor = 12
		}
		mkts := eng.QueryMarkets("en", 0, 0)
		var newest kernel.EntityID
		for _, dep := range mkts.Deposits {
			if dep.TenorMonths == wantTenor && dep.DepositID > newest {
				newest = dep.DepositID
			}
		}
		if newest == 0 {
			t.Fatalf("expected newly opened %dm CD in QueryMarkets", tenor)
		}
		return newest
	}

	cd3 := openCheck(1_000_000, 3)   // $10,000 for 3m
	cd12 := openCheck(2_000_000, 12) // $20,000 for 12m
	_ = openCheck(5_000_000, 36)     // $50,000 for 36m

	// Advance 1 tick -> monthly CD interest accrued cleanly.
	advanceMonthsResolveInterrupts(t, eng, 1)
	mktsT1 := eng.QueryMarkets("en", 0, 0)
	if len(mktsT1.Deposits) != 3 || mktsT1.Deposits[0].AccruedInterest <= 0 {
		t.Fatalf("expected 3 active CDs with AccruedInterest > 0 at tick 1, got %+v", mktsT1.Deposits)
	}
	if cf := eng.QueryCashflow("en"); cf.TotalPassiveInflow <= 0 {
		t.Fatalf("expected passive CD interest reflected in cashflow, got %+v", cf)
	}

	// Early redeem cd12 -> Read-only Preview vs Apply parity, penalty assessed, CD removed.
	pcPre, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cEnt := ws.Entities.Get(pcPre.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	cashBeforeRedeem := ws.Ledger.Balance(actor.ID, cc.Currency)

	redeemRaw, _ := sim.MarshalPayload(sim.RedeemCDPayload{DepositID: cd12})
	redeemEnv := kernel.CommandEnvelope{Type: sim.CmdRedeemCD, Payload: redeemRaw}
	beforeSnap, _ := eng.EncodeSnapshot()
	if prev := eng.Preview("en", redeemEnv); !prev.Valid || len(prev.GuaranteedDeltas) == 0 {
		t.Fatalf("expected valid RedeemCD preview, got %+v", prev)
	}
	afterSnap, _ := eng.EncodeSnapshot()
	if !bytes.Equal(beforeSnap, afterSnap) {
		t.Fatal("Preview(CmdRedeemCD) mutated snapshot")
	}
	if _, err := eng.Apply(redeemEnv); err != nil {
		t.Fatalf("Apply(CmdRedeemCD): %v", err)
	}
	cashAfterRedeem := ws.Ledger.Balance(actor.ID, cc.Currency)
	// Penalty on 12m CD keeps net payout strictly positive and < original 2_000_000 Principal.
	if delta := cashAfterRedeem - cashBeforeRedeem; delta <= 0 || delta >= 2_000_000 {
		t.Fatalf("expected early redeem payout in (0, 2_000_000), got %d", delta)
	}
	if cd12Ent := ws.Entities.Get(cd12); cd12Ent == nil || cd12Ent.Alive {
		t.Fatal("expected early-redeemed CD deactivated")
	}

	// Advance past 3m maturity (StepOneTick increments Clock.Tick after systems execute, so tick 3 executes on 4th Advance).
	advanceMonthsResolveInterrupts(t, eng, 3)
	if cd3Ent := ws.Entities.Get(cd3); cd3Ent == nil || cd3Ent.Alive {
		t.Fatal("expected 3m CD auto-matured and closed by tick 3")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}

	// Offshore Private Banking threshold: < $500K ineligible vs >= $500K yields monthly interest.
	pcOff, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcOff.OffshoreBalanceUSD = modern.OffshorePrivateBankMinUSD - 10_000_000 // $400K
	pcOff.OffshoreJurisdiction = "SGP"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcOff)
	if mLow := eng.QueryMarkets("en", 0, 0); mLow.OffshorePrivateBankEligible {
		t.Fatal("expected $400K offshore balance to be below $500K private-bank eligibility")
	}
	advanceMonthsResolveInterrupts(t, eng, 1)
	pcLowAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcLowAfter.OffshoreBalanceUSD != modern.OffshorePrivateBankMinUSD-10_000_000 {
		t.Fatalf("expected ineligible offshore balance unchanged, got %d", pcLowAfter.OffshoreBalanceUSD)
	}

	pcLowAfter.OffshoreBalanceUSD = 100_000_000 // $1M
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcLowAfter)
	if mHigh := eng.QueryMarkets("en", 0, 0); !mHigh.OffshorePrivateBankEligible || mHigh.OffshoreAnnualRate <= 0 {
		t.Fatalf("expected $1M offshore balance eligible with positive rate, got %+v", mHigh)
	}
	advanceMonthsResolveInterrupts(t, eng, 1)
	pcHighAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcHighAfter.OffshoreBalanceUSD <= 100_000_000 {
		t.Fatalf("expected $1M offshore balance to compound monthly yield, got %d", pcHighAfter.OffshoreBalanceUSD)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation final: %v", err)
	}

	// Validation & error branches for CmdOpenCD & CmdRedeemCD, default tenor=0, manual maturity redeem, minor gate.
	for _, badEnv := range []kernel.CommandEnvelope{
		{Type: sim.CmdOpenCD, Payload: []byte("{")},
		{Type: sim.CmdOpenCD, Payload: func() []byte { b, _ := sim.MarshalPayload(sim.OpenCDPayload{Principal: 0, TenorMonths: 12}); return b }()},
		{Type: sim.CmdOpenCD, Payload: func() []byte {
			b, _ := sim.MarshalPayload(sim.OpenCDPayload{CountryID: 999999, Principal: 100_000, TenorMonths: 12})
			return b
		}()},
		{Type: sim.CmdOpenCD, Payload: func() []byte {
			b, _ := sim.MarshalPayload(sim.OpenCDPayload{Principal: 900_000_000_000, TenorMonths: 12})
			return b
		}()},
		{Type: sim.CmdRedeemCD, Payload: []byte("{")},
		{Type: sim.CmdRedeemCD, Payload: func() []byte { b, _ := sim.MarshalPayload(sim.RedeemCDPayload{DepositID: 999999}); return b }()},
	} {
		if p := eng.Preview("en", badEnv); p.Valid {
			t.Fatalf("expected invalid CD command %s preview rejected", badEnv.Type)
		}
		if pRU := eng.Preview("ru", badEnv); pRU.ErrorText == "" {
			t.Fatalf("expected localized RU error text on %s", badEnv.Type)
		}
	}

	// Open default-tenor CD (TenorMonths: 0 -> 12m), mark MaturityTick = now, manually redeem -> matured path (no penalty).
	defCDID := openCheck(500_000, 0)
	defEnt := ws.Entities.Get(defCDID)
	depComp, _, _ := kernel.GetComponent[modern.DepositComponent](defEnt, eng.Components, modern.CompDeposit)
	if depComp.TenorMonths != 12 {
		t.Fatalf("expected default CD tenor 12m, got %d", depComp.TenorMonths)
	}
	depComp.MaturityTick = ws.Clock.Tick
	_ = kernel.SetComponent(defEnt, eng.Components, modern.CompDeposit, depComp)
	for _, lang := range []string{"en", "ru"} {
		hub := eng.QueryActionsHub(lang, sim.ActionHubContext{})
		if len(hub.Categories) == 0 {
			t.Fatalf("expected Actions Hub [%s] with active CD", lang)
		}
	}
	manRedeemRaw, _ := sim.MarshalPayload(sim.RedeemCDPayload{DepositID: defCDID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRedeemCD, Payload: manRedeemRaw}); err != nil {
		t.Fatalf("manual mature RedeemCD: %v", err)
	}
	if prevAgain := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRedeemCD, Payload: manRedeemRaw}); prevAgain.Valid {
		t.Fatal("expected re-redeeming closed CD rejected")
	}

	// Open FX-converted foreign CD in JPN yen.
	var jpnID kernel.EntityID
	for _, b := range eng.QueryMarkets("en", 0, 0).Bonds {
		if b.ISO3 == "JPN" {
			jpnID = b.CountryID
			break
		}
	}
	if jpnID != 0 {
		jpnRaw, _ := sim.MarshalPayload(sim.OpenCDPayload{CountryID: jpnID, Principal: 50_000_000, TenorMonths: 12})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdOpenCD, Payload: jpnRaw}); err != nil {
			t.Fatalf("Open FX CD in JPN: %v", err)
		}
	}

	// Minor age-lock check on CmdOpenCD.
	engMinor, err := sim.NewPlayableModernEngine(20305, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 16, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingCashUSD: 500_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine minor: %v", err)
	}
	minorRaw, _ := sim.MarshalPayload(sim.OpenCDPayload{Principal: 100_000, TenorMonths: 3})
	if prevMinor := engMinor.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOpenCD, Payload: minorRaw}); prevMinor.Valid {
		t.Fatal("expected minor CmdOpenCD blocked")
	}
}
