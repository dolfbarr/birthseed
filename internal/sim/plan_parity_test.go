package sim_test

import (
	"bytes"
	"fmt"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// TestPlanExecuteGuaranteedDeltaParity enforces the unified two-phase Plan/Execute contract:
//  1. Preview() is strictly read-only: WorldState + RNG bytes before Preview == after Preview.
//  2. GuaranteedDeltas produced by Plan() match exact post-Execute ledger, stat, and state mutations.
func TestPlanExecuteGuaranteedDeltaParity(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(707, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     50_000_000, // $500,000
		StartingEducation:   85,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID

	var nycID, austinID, usaID, mktUSD kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		switch ws.Entities.Get(cid).DefID {
		case "modern:city:nyc":
			nycID = cid
		case "modern:city:austin":
			austinID = cid
		}
	}
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cid), eng.Components, modern.CompCountry)
		if cc.ISO3 == "USA" {
			usaID = cid
		}
	}
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mc, _, _ := kernel.GetComponent[modern.MarketComponent](ws.Entities.Get(mid), eng.Components, modern.CompMarket)
		if mc.Currency == "usd" {
			mktUSD = mid
			break
		}
	}

	checkReadOnlyPreviewAndApply := func(cmdType string, payload any) sim.ActionPlan {
		t.Helper()
		raw, mErr := sim.MarshalPayload(payload)
		if mErr != nil {
			t.Fatalf("marshal %s: %v", cmdType, mErr)
		}
		beforeSnap, sErr := eng.EncodeSnapshot()
		if sErr != nil {
			t.Fatalf("before snapshot %s: %v", cmdType, sErr)
		}
		prevEN := eng.Preview("en", kernel.CommandEnvelope{Type: cmdType, Payload: raw})
		prevRU := eng.Preview("ru", kernel.CommandEnvelope{Type: cmdType, Payload: raw})
		if !prevEN.Valid || !prevRU.Valid {
			t.Fatalf("preview %s invalid: en=%q ru=%q", cmdType, prevEN.ErrorText, prevRU.ErrorText)
		}
		afterPreviewSnap, sErr := eng.EncodeSnapshot()
		if sErr != nil {
			t.Fatalf("after preview snapshot %s: %v", cmdType, sErr)
		}
		if !bytes.Equal(beforeSnap, afterPreviewSnap) {
			t.Fatalf("Preview(%s) mutated WorldState or RNG", cmdType)
		}
		plan, aErr := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
		if aErr != nil {
			t.Fatalf("Apply(%s) failed: %v", cmdType, aErr)
		}
		return plan
	}

	// 1. SetCadence
	pCad := checkReadOnlyPreviewAndApply(sim.CmdSetCadence, sim.SetCadencePayload{Cadence: "3m"})
	if pCad.GuaranteedDeltas[0].After != ws.Clock.Cadence.String() {
		t.Fatalf("cadence parity mismatch: plan=%s actual=%s", pCad.GuaranteedDeltas[0].After, ws.Clock.Cadence.String())
	}

	// 2. SetFocus
	pFoc := checkReadOnlyPreviewAndApply(sim.CmdSetFocus, sim.SetFocusPayload{Focus: kernel.FocusUpskill})
	if pFoc.GuaranteedDeltas[0].After != string(ws.Focus) {
		t.Fatalf("focus parity mismatch: plan=%s actual=%s", pFoc.GuaranteedDeltas[0].After, ws.Focus)
	}

	// 3. SetLifestyle
	pLife := checkReadOnlyPreviewAndApply(sim.CmdSetLifestyle, sim.SetLifestylePayload{Tier: modern.LifestyleFrugal})
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(actorID), eng.Components, modern.CompPerson)
	if pLife.GuaranteedDeltas[0].After != pc.LifestyleTier {
		t.Fatalf("lifestyle parity mismatch: plan=%s actual=%s", pLife.GuaranteedDeltas[0].After, pc.LifestyleTier)
	}

	// 4. BuyAsset (same currency USD -> exact human-formatted cash delta parity)
	pBuy := checkReadOnlyPreviewAndApply(sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktUSD, Qty: 5})
	actualBal := sim.FormatHumanMoney(ws.Ledger.Balance(actorID, "usd"), "$")
	if pBuy.GuaranteedDeltas[0].After != actualBal {
		t.Fatalf("buy_asset cash parity mismatch: plan=%s actual=%s", pBuy.GuaranteedDeltas[0].After, actualBal)
	}

	// 5. SellAsset (exact net proceeds after cap gains parity)
	pSell := checkReadOnlyPreviewAndApply(sim.CmdSellAsset, sim.SellAssetPayload{MarketID: mktUSD, Qty: 5})
	actualBal = sim.FormatHumanMoney(ws.Ledger.Balance(actorID, "usd"), "$")
	if pSell.GuaranteedDeltas[0].After != actualBal {
		t.Fatalf("sell_asset cash parity mismatch: plan=%s actual=%s", pSell.GuaranteedDeltas[0].After, actualBal)
	}

	// 5b. BuyAsset again + CmdSellAllAssets batch liquidation parity
	_ = checkReadOnlyPreviewAndApply(sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktUSD, Qty: 4})
	pSellAll := checkReadOnlyPreviewAndApply(sim.CmdSellAllAssets, sim.SellAllAssetsPayload{})
	actualBal = sim.FormatHumanMoney(ws.Ledger.Balance(actorID, "usd"), "$")
	if pSellAll.GuaranteedDeltas[0].After != actualBal {
		t.Fatalf("sell_all_assets cash parity mismatch: plan=%s actual=%s", pSellAll.GuaranteedDeltas[0].After, actualBal)
	}

	// 6. BuyBond + SellBond (exact principal & cash delta parity)
	pBond := checkReadOnlyPreviewAndApply(sim.CmdBuyBond, sim.BuyBondPayload{CountryID: usaID, Principal: 1_000_000})
	if pBond.GuaranteedDeltas[0].After != sim.FormatHumanMoney(1_000_000, "$") {
		t.Fatalf("buy_bond principal mismatch: %+v", pBond.GuaranteedDeltas[0])
	}
	var bondID kernel.EntityID
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		if _, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](ws.Entities.Get(edge.To), eng.Components, modern.CompBond); ok {
			bondID = edge.To
			break
		}
	}
	pSellBond := checkReadOnlyPreviewAndApply(sim.CmdSellBond, sim.SellBondPayload{BondID: bondID})
	actualBal = sim.FormatHumanMoney(ws.Ledger.Balance(actorID, "usd"), "$")
	if pSellBond.GuaranteedDeltas[0].After != actualBal {
		t.Fatalf("sell_bond cash parity mismatch: plan=%s actual=%s", pSellBond.GuaranteedDeltas[0].After, actualBal)
	}

	// 7. BuyItem + SellItem (exact cash resale delta parity)
	_ = checkReadOnlyPreviewAndApply(sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "used_laptop"})
	var itemID kernel.EntityID
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		if _, ok, _ := kernel.GetComponent[modern.ItemComponent](ws.Entities.Get(edge.To), eng.Components, modern.CompItem); ok {
			itemID = edge.To
			break
		}
	}
	pSellItem := checkReadOnlyPreviewAndApply(sim.CmdSellItem, sim.SellItemPayload{ItemID: itemID})
	actualBal = sim.FormatHumanMoney(ws.Ledger.Balance(actorID, "usd"), "$")
	if pSellItem.GuaranteedDeltas[0].After != actualBal {
		t.Fatalf("sell_item cash parity mismatch: plan=%s actual=%s", pSellItem.GuaranteedDeltas[0].After, actualBal)
	}

	// 8. ApplyJob (guaranteed interview stress +3 ALWAYS applies identically to Plan)
	grantDegreeForTest(eng, modern.DegreeBachelors, "cs_ict", "USA")
	pJob := checkReadOnlyPreviewAndApply(sim.CmdApplyJob, sim.ApplyJobPayload{CareerDefID: "software_engineer", TargetCityID: nycID, RemoteTier: modern.RemoteOnsite})
	actualStress := fmt.Sprintf("%.0f", ws.Entities.Get(actorID).BaseStats["core:stat:stress"])
	if pJob.GuaranteedDeltas[0].After != actualStress {
		t.Fatalf("apply_job guaranteed stress parity mismatch: plan=%s actual=%s", pJob.GuaranteedDeltas[0].After, actualStress)
	}

	// 9. Relocate (exact human city name transition parity)
	pMove := checkReadOnlyPreviewAndApply(sim.CmdRelocate, sim.RelocatePayload{TargetCityID: austinID})
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(actorID), eng.Components, modern.CompPerson)
	actualCity := eng.RenderTextRef("en", ws.Entities.Get(pcAfter.ResidenceCityID).NameRef)
	if pMove.GuaranteedDeltas[0].After != actualCity {
		t.Fatalf("relocate city parity mismatch: plan=%s actual=%s", pMove.GuaranteedDeltas[0].After, actualCity)
	}

	// 10. ResolveInterrupt (exact pending interrupt count parity)
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "parity_intr", StoryletID: "burnout_warning",
		Choices: []kernel.InterruptChoice{{ID: "rest_unpaid"}},
	})
	pIntr := checkReadOnlyPreviewAndApply(sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "parity_intr", ChoiceID: "rest_unpaid"})
	if pIntr.GuaranteedDeltas[0].After != fmt.Sprintf("%d", len(ws.PendingInterrupts)) {
		t.Fatalf("resolve_interrupt count parity mismatch: plan=%s actual=%d", pIntr.GuaranteedDeltas[0].After, len(ws.PendingInterrupts))
	}
}
