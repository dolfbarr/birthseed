package sim_test

import (
	"encoding/json"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV270WireGenericViewsRichActorCoverage(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(27001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		QuickStartPreset:  modern.QuickStartAge35,
		StartingCashUSD:   500_000_000, // $5M to buy equity, bond, business, mortgage, items
		StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Buy an equity, bond, mortgage, and start a hobby with valid typed payloads and asserted error checks (AUD-14).
	mkts := eng.QueryMarkets("en", 0, 5)
	if len(mkts.Equities) > 0 {
		raw, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: mkts.Equities[0].MarketID, Millis: 5000})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: raw}); err != nil {
			t.Fatalf("CmdBuyAsset: %v", err)
		}
	}
	if len(mkts.Bonds) > 0 {
		raw, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: mkts.Bonds[0].CountryID, TenorMonths: 60, Principal: 500_000})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: raw}); err != nil {
			t.Fatalf("CmdBuyBond: %v", err)
		}
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	rawMort, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID:        pc.ResidenceCityID,
		PurchasePrice: 40_000_000,
		DownPayment:   10_000_000,
		IsPrimary:     true,
		PropertyTier:  "family_home",
		TermMonths:    360,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawMort}); err != nil {
		t.Fatalf("CmdTakeMortgage: %v", err)
	}

	rawHobby, _ := json.Marshal(map[string]any{"discipline": modern.HobbyChess})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: "start_hobby", Payload: rawHobby}); err != nil {
		t.Fatalf("start_hobby: %v", err)
	}

	for i := 0; i < 6; i++ {
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", i, err)
		}
		if len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			cid := ""
			if len(intr.Choices) > 0 {
				cid = intr.Choices[0].ID
			}
			raw, _ := json.Marshal(map[string]any{"interrupt_id": intr.ID, "choice_id": cid})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: "resolve_interrupt", Payload: raw}); err != nil {
				t.Fatalf("resolve_interrupt: %v", err)
			}
		}
	}

	views := []string{
		"query.identity",
		"query.balance_sheet",
		"query.tax_breakdown",
		"query.loans",
		"query.mobility",
		"query.estate",
		"query.family_tree",
		"query.markets_extended",
		"query.parenting",
		"query.elder_care",
		"query.family_plan",
		"query.civil_legal",
		"query.credentials",
		"query.subscriptions",
		"query.lifestyle",
		"query.travel",
		"query.world_news",
		"query.cashflow",
		"query.planner_tax_fire",
	}
	for _, lang := range []string{"en", "ru"} {
		ov := eng.WireOverview(lang, "main")
		if ov.BiologicalSex == "" || ov.RomanticOrientation == "" {
			t.Fatalf("WireOverview(%s) missing identity fields: %+v", lang, ov)
		}
		vs := eng.WireVitalStatus(lang)
		if vs.BioAge <= 0 {
			t.Fatalf("WireVitalStatus(%s) missing BioAge", lang)
		}
		contacts := eng.WireSocialContacts(lang)
		for _, c := range contacts {
			if c.RelationLabel == "" {
				t.Fatalf("WireSocialContacts(%s) missing RelationLabel for %+v", lang, c)
			}
		}
		for _, v := range views {
			res, err := eng.WireQueryGenericView(lang, v, json.RawMessage(`{"target_iso3":"DEU"}`))
			if err != nil {
				t.Fatalf("WireQueryGenericView(%s, %s): %v", lang, v, err)
			}
			if res.View != v {
				t.Fatalf("unexpected view name %q", res.View)
			}
		}
	}

	// Cover youth ChildhoodActivity + retired RetirementPursuit branches on WireOverview & query.identity.
	engYouth, err := sim.NewPlayableModernEngine(27002, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "DEU",
		StartingAge: 10,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine youth: %v", err)
	}
	rawAct, _ := sim.MarshalPayload(sim.SetChildhoodActivityPayload{Activity: modern.ChildActOlympiad})
	_, _ = engYouth.Apply(kernel.CommandEnvelope{Type: sim.CmdSetChildhoodActivity, Payload: rawAct})
	if ov := engYouth.WireOverview("en", "main"); ov.ChildhoodActivity == "" {
		t.Fatalf("expected ChildhoodActivity on youth WireOverview")
	}
	if _, err := engYouth.WireQueryGenericView("en", "query.identity", nil); err != nil {
		t.Fatalf("youth query.identity: %v", err)
	}

	engRet, err := sim.NewPlayableModernEngine(27003, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "ARE", // zero_pit regime coverage in query.tax_breakdown
		StartingAge: 68,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine retired: %v", err)
	}
	rawRet, _ := sim.MarshalPayload(sim.SetRetirementPursuitPayload{Pursuit: modern.RetPursuitBoard})
	_, _ = engRet.Apply(kernel.CommandEnvelope{Type: sim.CmdSetRetirementPursuit, Payload: rawRet})
	if ov := engRet.WireOverview("en", "main"); ov.RetirementPursuit == "" {
		t.Fatalf("expected RetirementPursuit on senior WireOverview")
	}
	if _, err := engRet.WireQueryGenericView("en", "query.tax_breakdown", nil); err != nil {
		t.Fatalf("zero_pit query.tax_breakdown: %v", err)
	}
}
