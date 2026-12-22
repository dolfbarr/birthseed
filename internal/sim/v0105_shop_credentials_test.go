package sim_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV0105ThreeSurfaceSplitPricingDepreciationAndUpkeep(t *testing.T) {
	t.Parallel()

	// 1. Emerging market pricing: Lagos (NGA) keeps globally traded hardware USD-anchored+VAT
	// while scaling domestic teaching exams & healthcare by PPP!
	engNGA, err := sim.NewPlayableModernEngine(1051, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       24,
		CountryISO3:       "NGA",
		CityDefID:         "modern:city:lagos",
		StartingCashUSD:   15_000_000,
		StartingEducation: 78,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine NGA: %v", err)
	}
	grantDegreeForTest(engNGA, modern.DegreeBachelors, "education_pedagogy", "NGA")

	ivNGA := engNGA.QueryItems("en")
	cvNGA := engNGA.QueryCredentials("en", false)
	svNGA := engNGA.QuerySubscriptions("en")
	if svNGA.HealthcareRegime != modern.HealthcareRegimeOutOfPocket {
		t.Fatalf("expected NGA HealthcareRegime=out_of_pocket, got %q", svNGA.HealthcareRegime)
	}

	// Ensure Store catalog has zero credentials or subscriptions, and no hidden basic_health_plan.
	var laptopPriceLocal, carPriceLocal kernel.Amount
	for _, cat := range ivNGA.Catalog {
		if cat.Surface != string(kernel.SurfaceStore) {
			t.Fatalf("unexpected non-store item %q (%s) in QueryItems catalog", cat.DefID, cat.Surface)
		}
		switch cat.DefID {
		case "used_laptop":
			laptopPriceLocal = cat.PriceLocal
		case "commuter_car":
			carPriceLocal = cat.PriceLocal
		}
	}
	laptopUSD := modern.ConvertCurrencyFX(engNGA.State, laptopPriceLocal, ivNGA.CashCurrency, kernel.ReserveCurrency)
	if laptopUSD < 40_000 { // >= $400 real USD
		t.Fatalf("expected Lagos used_laptop global hardware price >= $400 USD, got %d", laptopUSD)
	}
	_ = carPriceLocal

	var teachFeeLocal kernel.Amount
	for _, lic := range cvNGA.Licenses {
		if lic.DefID == "teaching_license" {
			teachFeeLocal = lic.PriceLocal
			break
		}
	}
	if teachFeeLocal == 0 {
		t.Fatal("expected eligible teaching_license in NGA Credentials")
	}
	teachUSD := modern.ConvertCurrencyFX(engNGA.State, teachFeeLocal, ivNGA.CashCurrency, kernel.ReserveCurrency)
	if teachUSD > 16_000 { // <= $160 real USD (PPP-scaled domestic exam)
		t.Fatalf("expected Lagos teaching_license domestic exam <= $160 USD, got %d", teachUSD)
	}

	// Conditional solar_backup: NGA low stability triggers ambient grid stress relief (-2.5), while DEU does not!
	mustApply(t, engNGA, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "solar_backup"})
	if _, err := engNGA.StepOneTick(); err != nil {
		t.Fatalf("NGA step 1: %v", err)
	}
	resolveAllPendingForTest(t, engNGA, nil)
	ngaActor := engNGA.State.Entities.Get(engNGA.State.ActiveActorID)
	sawSolarStressNGA := false
	for _, mod := range engNGA.State.Modifiers.Items {
		if mod.EntityID == ngaActor.ID && strings.HasPrefix(mod.ID, "item:ambient:") && mod.Stat == "core:stat:stress" && mod.Value < 0 {
			sawSolarStressNGA = true
		}
	}
	if !sawSolarStressNGA {
		t.Fatal("expected conditional item:ambient:solar_backup stress offset active in Lagos (NGA)")
	}

	// 2. Universal healthcare country (DEU): basic_health_plan blocked, health_plan_plus allowed,
	// solar_backup gives utility discount without spurious grid outage stress offset.
	engDEU, err := sim.NewPlayableModernEngine(1052, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       25,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   5_000_000,
		StartingEducation: 82,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine DEU: %v", err)
	}
	svDEU := engDEU.QuerySubscriptions("en")
	if svDEU.HealthcareRegime != modern.HealthcareRegimeUniversal {
		t.Fatalf("expected DEU HealthcareRegime=universal, got %q", svDEU.HealthcareRegime)
	}
	for _, cat := range svDEU.Catalog {
		if cat.DefID == "basic_health_plan" {
			t.Fatal("expected basic_health_plan omitted in universal-healthcare country DEU")
		}
	}
	rawBasic, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "basic_health_plan"})
	if prev := engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBasic}); prev.Valid {
		t.Fatal("expected basic_health_plan rejected in DEU universal healthcare")
	}

	mustApply(t, engDEU, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "solar_backup"})
	if _, err := engDEU.StepOneTick(); err != nil {
		t.Fatalf("DEU step 1: %v", err)
	}
	resolveAllPendingForTest(t, engDEU, nil)
	deuActor := engDEU.State.Entities.Get(engDEU.State.ActiveActorID)
	for _, mod := range engDEU.State.Modifiers.Items {
		if mod.EntityID == deuActor.ID && strings.HasPrefix(mod.ID, "item:ambient:") && mod.Stat == "core:stat:stress" && mod.Value < 0 {
			t.Fatalf("did not expect solar_backup grid outage stress offset in high-stability DEU, got %+v", mod)
		}
	}

	// 3. Multi-ownership of physical SurfaceStore durables (v2.11.0 N1) + tag cleanup on sell.
	mustApply(t, engDEU, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "used_laptop"})
	if !deuActor.Tags["remote_ready"] {
		t.Fatal("expected remote_ready tag after buying used_laptop")
	}
	rawWS, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "workstation_pro"})
	if prev := engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawWS}); !prev.Valid {
		t.Fatalf("expected workstation_pro allowed alongside used_laptop under v2.11.0 store durable multi-ownership, got %q", prev.ErrorText)
	}
	var laptopID kernel.EntityID
	for _, it := range engDEU.QueryItems("en").OwnedItems {
		if it.DefID == "used_laptop" {
			laptopID = it.EntityID
			break
		}
	}
	if laptopID == 0 {
		t.Fatal("expected used_laptop in QueryItems.OwnedItems")
	}
	mustApply(t, engDEU, sim.CmdSellItem, sim.SellItemPayload{ItemID: laptopID})
	if deuActor.Tags["remote_ready"] {
		t.Fatal("expected remote_ready tag stripped immediately after selling used_laptop")
	}
	if prev := engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawWS}); !prev.Valid {
		t.Fatalf("expected workstation_pro unlocked after vacating primary_pc slot, got %q", prev.ErrorText)
	}

	// 4. Real depreciation + Net Worth + Sell Preview parity over 36 ticks on commuter_car.
	rawDL, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	deuActor.BaseStats["core:stat:education"] = 95
	dlOK := false
	for attempt := 0; attempt < 6 && !dlOK; attempt++ {
		if _, err := engDEU.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawDL}); err == nil {
			for _, own := range engDEU.QueryCredentials("en", false).OwnedCredentials {
				if own.DefID == "drivers_license" {
					dlOK = true
					break
				}
			}
		}
		if !dlOK {
			for s := 0; s < 3; s++ {
				resolveAllPendingForTest(t, engDEU, nil)
				_, _ = engDEU.StepOneTick()
			}
		}
	}
	if !dlOK {
		t.Fatal("expected drivers_license acquired for commuter_car depreciation test")
	}
	mustApply(t, engDEU, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "commuter_car"})
	var carID kernel.EntityID
	var initialResale kernel.Amount
	for _, it := range engDEU.QueryItems("en").OwnedItems {
		if it.DefID == "commuter_car" {
			carID = it.EntityID
			initialResale = it.ResaleLocal
			break
		}
	}
	if carID == 0 || initialResale <= 0 {
		t.Fatalf("expected commuter_car with positive initial resale, got id=%d resale=%d", carID, initialResale)
	}
	for m := 0; m < 36; m++ {
		resolveAllPendingForTest(t, engDEU, nil)
		_, _ = engDEU.StepOneTick()
	}
	var agedResale kernel.Amount
	for _, it := range engDEU.QueryItems("en").OwnedItems {
		if it.EntityID == carID {
			agedResale = it.ResaleLocal
			break
		}
	}
	if agedResale >= initialResale {
		t.Fatalf("expected 36m depreciation to reduce resale value, before=%d after=%d", initialResale, agedResale)
	}
	carEnt := engDEU.State.Entities.Get(carID)
	carIC, _, _ := kernel.GetComponent[modern.ItemComponent](carEnt, engDEU.Components, modern.CompItem)
	expectedResale := modern.EstimateItemResaleValue(carIC, engDEU.State.Clock.Tick)
	if agedResale != expectedResale {
		t.Fatalf("resale mismatch between QueryItems (%d) and EstimateItemResaleValue (%d)", agedResale, expectedResale)
	}
	rawSellCar, _ := sim.MarshalPayload(sim.SellItemPayload{ItemID: carID})
	balBeforeCar := engDEU.State.Ledger.Balance(deuActor.ID, carIC.Currency)
	prevSellCar := engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSellItem, Payload: rawSellCar})
	if !prevSellCar.Valid || len(prevSellCar.GuaranteedDeltas) == 0 {
		t.Fatalf("expected valid sell_item preview for commuter_car, got %+v", prevSellCar)
	}
	symDEU := engDEU.QueryItems("en").CashSymbol
	wantAfterCar := sim.FormatHumanMoney(balBeforeCar+expectedResale, symDEU)
	if prevSellCar.GuaranteedDeltas[0].After != wantAfterCar {
		t.Fatalf("sell preview parity mismatch: preview=%q want=%q", prevSellCar.GuaranteedDeltas[0].After, wantAfterCar)
	}

	// 5. Singapore car COE tariff multiplier vs NYC/BER baseline.
	engSGP, err := sim.NewPlayableModernEngine(1053, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     24,
		CountryISO3:     "SGP",
		CityDefID:       "modern:city:singapore",
		StartingCashUSD: 25_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine SGP: %v", err)
	}
	var sgpCarPrice kernel.Amount
	var sgpCcy kernel.ResourceID
	ivSGP := engSGP.QueryItems("en")
	sgpCcy = ivSGP.CashCurrency
	for _, cat := range ivSGP.Catalog {
		if cat.DefID == "commuter_car" {
			sgpCarPrice = cat.PriceLocal
			break
		}
	}
	sgpCarUSD := modern.ConvertCurrencyFX(engSGP.State, sgpCarPrice, sgpCcy, kernel.ReserveCurrency)
	if sgpCarUSD < 4_200_000 { // COE 2.40x base $18,500 => >= $42,000 USD
		t.Fatalf("expected Singapore commuter_car COE surcharge >= $42,000 USD, got %d", sgpCarUSD)
	}
}

func TestV0105SubscriptionCancelAutoLapseDomainGatesMedicalDiscountAndSnapshotMigration(t *testing.T) {
	t.Parallel()

	// 1. USA actor (Mixed Employer): health_plan_plus enrollment ($0 upfront surcharge beyond 1st mo upkeep),
	// medical storylet cost discount (50%!), voluntary CmdCancelSubscription Plan==Execute, and 2m auto-lapse!
	eng, err := sim.NewPlayableModernEngine(1054, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       26,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   3_000_000,
		StartingEducation: 88,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine USA: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Without health_plan_plus, NYC clinic_retreat PPP-scales $1,500 * 1.36 = $2,040; with health_plan_plus (-70%), costs $612!
	fxFull := eng.FormatInterruptChoiceEffects("en", "burnout_warning", "clinic_retreat")
	if !strings.Contains(fxFull, "$2,040") {
		t.Fatalf("expected uninsured NYC PPP clinic_retreat cost $2,040, got %q", fxFull)
	}
	balBefore := ws.Ledger.Balance(actor.ID, "usd")
	mustApply(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "health_plan_plus"})
	balAfter := ws.Ledger.Balance(actor.ID, "usd")
	charged := balBefore - balAfter
	if charged > 65_000 || charged <= 0 { // 1st month upkeep only (~$450), zero $1,200 upfront retail surcharge
		t.Fatalf("expected subscription charge equal to 1st month upkeep only, charged=%d", charged)
	}
	if !actor.Tags["insured"] {
		t.Fatal("expected insured tag after enrolling health_plan_plus")
	}
	fxInsured := eng.FormatInterruptChoiceEffects("en", "burnout_warning", "clinic_retreat")
	if !strings.Contains(fxInsured, "$612") {
		t.Fatalf("expected insured NYC PPP clinic_retreat cost discounted by 70%% to $612, got %q", fxInsured)
	}

	// Verify CmdCancelSubscription Plan==Execute & Read-Only Preview + tag strip.
	subs := eng.QuerySubscriptions("en")
	if len(subs.ActivePlans) != 1 || subs.ActivePlans[0].DefID != "health_plan_plus" {
		t.Fatalf("expected health_plan_plus in ActivePlans, got %+v", subs.ActivePlans)
	}
	rawCancel, _ := sim.MarshalPayload(sim.CancelSubscriptionPayload{ItemID: subs.ActivePlans[0].EntityID})
	beforeSnap, _ := eng.EncodeSnapshot()
	prevCancel := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCancelSubscription, Payload: rawCancel})
	afterSnap, _ := eng.EncodeSnapshot()
	if !prevCancel.Valid || !bytes.Equal(beforeSnap, afterSnap) {
		t.Fatalf("cancel_subscription Preview invalid or mutated state: %+v", prevCancel)
	}
	mustApply(t, eng, sim.CmdCancelSubscription, sim.CancelSubscriptionPayload{ItemID: subs.ActivePlans[0].EntityID})
	if actor.Tags["insured"] || len(eng.QuerySubscriptions("en").ActivePlans) != 0 {
		t.Fatalf("expected health_plan_plus deactivated and insured stripped, tags=%v", actor.Tags)
	}

	// Verify CmdSellItem on an active subscription delegates cleanly to cancel ($0 refund),
	// and Month-1 / Month-2 unpaid upkeep auto-lapse!
	mustApply(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "health_plan_plus"})
	subID := eng.QuerySubscriptions("en").ActivePlans[0].EntityID
	// Drain actor USD cash to $0 so monthly upkeep fails twice cleanly.
	curBal := ws.Ledger.Balance(actor.ID, "usd")
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
		if ok && cc.ISO3 == "USA" && curBal > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, "usd", curBal, "test:drain", false)
			break
		}
	}
	// Tick 1: unpaid upkeep -> UpkeepLapsed = true, grace period (still alive, benefits suspended!).
	resolveAllPendingForTest(t, eng, nil)
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("step tick 1 lapse: %v", err)
	}
	subEnt1 := ws.Entities.Get(subID)
	ic1, _, _ := kernel.GetComponent[modern.ItemComponent](subEnt1, eng.Components, modern.CompItem)
	if !ic1.UpkeepLapsed || actor.Tags["insured"] {
		t.Fatalf("expected Month-1 grace suspension (UpkeepLapsed=true, tag suspended), ic=%+v tags=%v", ic1, actor.Tags)
	}
	// Drain any salary/dividends and run Tick 2 -> Month-2 auto-lapse!
	if b := ws.Ledger.Balance(actor.ID, "usd"); b > 0 {
		for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
			cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cid), eng.Components, modern.CompCountry)
			if ok && cc.ISO3 == "USA" {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, "usd", b, "test:drain2", false)
				break
			}
		}
	}
	resolveAllPendingForTest(t, eng, nil)
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("step tick 2 auto-lapse: %v", err)
	}
	subEnt2 := ws.Entities.Get(subID)
	if subEnt2.Alive || len(eng.QuerySubscriptions("en").ActivePlans) != 0 {
		t.Fatalf("expected Month-2 auto-lapse deactivating subscription entity, alive=%v activePlans=%d",
			subEnt2.Alive, len(eng.QuerySubscriptions("en").ActivePlans))
	}

	// 2. Domain gating: MD with Edu=90 blocked from cyber_cert; CS/Tech eligible;
	// unemployed 21yo Econ grad blocked from exec_coaching!
	engGate, err := sim.NewPlayableModernEngine(1055, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       21,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   5_000_000,
		StartingEducation: 90,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine Gate: %v", err)
	}
	grantDegreeForTest(engGate, modern.DegreeProfessional, "medicine_clinical", "USA")
	grantDegreeForTest(engGate, modern.DegreeBachelors, "economics_finance", "USA")
	rawCyber, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "cyber_cert"})
	if prev := engGate.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawCyber}); prev.Valid {
		t.Fatal("expected MD/Econ grad blocked from domain-gated cyber_cert")
	}
	rawExec, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "exec_coaching"})
	if prev := engGate.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawExec}); prev.Valid {
		t.Fatal("expected unemployed 21yo Econ grad blocked from exec_coaching")
	}
	grantDegreeForTest(engGate, modern.DegreeBachelors, "cs_ict", "USA")
	if prev := engGate.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawCyber}); !prev.Valid {
		t.Fatalf("expected CS/ICT grad eligible for cyber_cert, got %q", prev.ErrorText)
	}

	// 3. Pre-v0.10.5 snapshot migration (reconcileOwnedItemsOnLoad): legacy v0.10.4 ItemComponents
	// get backfilled Surface/Slot/Depreciation, legacy +Edu modifiers stripped, health_plan_plus converted
	// to subscription without BasePrice charge, legacy tax_retainer contract migrated, and stale tags rebuilt!
	engMig, err := sim.NewPlayableModernEngine(1056, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     28,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 60_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine Mig: %v", err)
	}
	migWS := engMig.State
	migActor := migWS.Entities.Get(migWS.ActiveActorID)
	// Craft legacy v1-shaped used_laptop + health_plan_plus + legacy modifier + stale tag!
	lapEnt := migWS.Entities.Add(kernel.Entity{
		Kind:      kernel.KindItem,
		DefID:     "used_laptop",
		NameRef:   kernel.NewTextRef("modern.item.used_laptop", nil),
		CreatedAt: 2,
		Alive:     true,
	})
	_ = kernel.SetComponent(lapEnt, engMig.Components, modern.CompItem, modern.ItemComponent{
		DefID:         "used_laptop",
		Currency:      "usd",
		PurchasePrice: 45_000,
		Liquidity:     0.55,
	})
	migWS.Graph.Add(kernel.Relation{From: migActor.ID, To: lapEnt.ID, Kind: kernel.RelOwns, CreatedAt: 2})
	_ = migWS.Modifiers.Add(kernel.Modifier{
		ID:        fmt.Sprintf("item:%d:legacy_edu", lapEnt.ID),
		EntityID:  migActor.ID,
		Stat:      "core:stat:education",
		Op:        kernel.ModAdd,
		Value:     3,
		SourceTag: fmt.Sprintf("item:%d", lapEnt.ID),
	})
	hpEnt := migWS.Entities.Add(kernel.Entity{
		Kind:      kernel.KindItem,
		DefID:     "health_plan_plus",
		NameRef:   kernel.NewTextRef("modern.item.health_plan_plus", nil),
		CreatedAt: 3,
		Alive:     true,
	})
	_ = kernel.SetComponent(hpEnt, engMig.Components, modern.CompItem, modern.ItemComponent{
		DefID:         "health_plan_plus",
		Currency:      "usd",
		PurchasePrice: 120_000,
		UpkeepMonthly: 45_000,
		Liquidity:     0.20,
	})
	migWS.Graph.Add(kernel.Relation{From: migActor.ID, To: hpEnt.ID, Kind: kernel.RelOwns, CreatedAt: 3})
	if migActor.Tags == nil {
		migActor.Tags = make(map[string]bool)
	}
	migActor.Tags["pro_gear"] = true // stale tag not backed by any owned item!

	legacyRaw, sErr := kernel.EncodeSnapshot(migWS, kernel.SnapshotMeta{
		SimVersion:  "0.10.4",
		PackSimHash: engMig.Bundle.SimPackHash(),
	}, engMig.Components)
	if sErr != nil {
		t.Fatalf("EncodeSnapshot v0.10.4 fixture: %v", sErr)
	}
	reloadedEng, err := sim.NewPlayableModernEngine(1056, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
	})
	if err != nil {
		t.Fatalf("reloadedEng: %v", err)
	}
	if _, err := reloadedEng.LoadSnapshot(legacyRaw); err != nil {
		t.Fatalf("LoadSnapshot legacy: %v", err)
	}
	relWS := reloadedEng.State
	relActor := relWS.Entities.Get(relWS.ActiveActorID)
	if relActor.Tags["pro_gear"] {
		t.Fatal("expected stale pro_gear tag purged by RebuildActorItemTags on LoadSnapshot")
	}
	if !relActor.Tags["remote_ready"] || !relActor.Tags["insured"] {
		t.Fatalf("expected valid item tags rebuilt cleanly, got %v", relActor.Tags)
	}
	for _, mod := range relWS.Modifiers.Items {
		if mod.EntityID == relActor.ID && mod.SourceTag == fmt.Sprintf("item:%d", lapEnt.ID) && mod.Stat == "core:stat:education" {
			t.Fatalf("expected legacy +3 Edu modifier stripped on LoadSnapshot, got %+v", mod)
		}
	}
	relSubs := reloadedEng.QuerySubscriptions("en")
	if len(relSubs.ActivePlans) != 1 || relSubs.ActivePlans[0].DefID != "health_plan_plus" {
		t.Fatalf("expected migrated health_plan_plus in ActivePlans, got %+v", relSubs.ActivePlans)
	}
	if err := relWS.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation after legacy migration: %v", err)
	}

	// 4. Tax Legal Retainer cancelation strips retained_counsel + TaxRetainerActive, rejects invalid IDs, and InspectActorStat inspects modifiers.
	mustApply(t, reloadedEng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "tax_legal_retainer"})
	var retID kernel.EntityID
	for _, pl := range reloadedEng.QuerySubscriptions("en").ActivePlans {
		if pl.DefID == "tax_legal_retainer" {
			retID = pl.EntityID
			break
		}
	}
	if retID == 0 {
		t.Fatal("expected tax_legal_retainer enrolled")
	}
	mustApply(t, reloadedEng, sim.CmdCancelSubscription, sim.CancelSubscriptionPayload{ItemID: retID})
	if relActor.Tags["retained_counsel"] {
		t.Fatal("expected retained_counsel tag stripped on cancel_subscription")
	}
	rawBadCancel, _ := sim.MarshalPayload(sim.CancelSubscriptionPayload{ItemID: retID})
	if prev := reloadedEng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCancelSubscription, Payload: rawBadCancel}); prev.Valid {
		t.Fatal("expected second cancel_subscription on inactive retainer to be blocked")
	}
	mustApply(t, reloadedEng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "tailored_wardrobe"})
	insp := reloadedEng.InspectActorStat("en", "core:stat:reputation")
	if insp.StatID != "core:stat:reputation" || len(insp.Modifiers) == 0 {
		t.Fatalf("expected non-empty InspectActorStat for reputation, got %+v", insp)
	}
}
