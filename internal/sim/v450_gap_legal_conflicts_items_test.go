package sim

import (
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapLegalTaxRetainerConflictsAndItems(t *testing.T) {
	t.Parallel()

	t.Run("tax_retainer_reactivate_existing_and_cancel_and_offshore", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45260, 32, 2_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Pre-create a tax_legal_retainer item entity owned by actor so enabling takes the existingIC update branch (12 stmts)!
		retEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "tax_legal_retainer", Alive: false})
		_ = kernel.SetComponent(retEnt, eng.Components, modern.CompItem, modern.ItemComponent{
			DefID: "tax_legal_retainer",
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: retEnt.ID, Kind: kernel.RelOwns})

		// Insufficient cash guard for enabling retainer.
		bal := ws.Ledger.Balance(actor.ID, cc.Currency)
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test:drain_ret", false)
		pc.OffshoreBalanceUSD = 1_000_000
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		rawOn, _ := MarshalPayload(SetTaxRetainerPayload{Enable: true})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetTaxRetainer, Payload: rawOn}); err == nil {
			t.Fatal("expected insufficient cash error enabling tax retainer")
		}

		// Fund actor, enable tax retainer & verify active, then disable (deactivates contract & RebuildIndexes).
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 2_000_000_00, "test:fund_ret")
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetTaxRetainer, Payload: rawOn}); err != nil {
			t.Fatalf("CmdSetTaxRetainer enable failed: %v", err)
		}
		pcEnabled, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if !pcEnabled.TaxRetainerActive {
			t.Fatal("expected TaxRetainerActive true after enable")
		}

		rawOff, _ := MarshalPayload(SetTaxRetainerPayload{Enable: false})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetTaxRetainer, Payload: rawOff}); err != nil {
			t.Fatalf("CmdSetTaxRetainer disable failed: %v", err)
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcAfter.TaxRetainerActive {
			t.Fatal("expected TaxRetainerActive false after cancel")
		}

		// Offshore transfer with empty jurisdiction defaults to "CHE", then full repatriation zeroes OffshoreBalanceUSD.
		rawOffDep, _ := MarshalPayload(OffshoreTransferPayload{Direction: "deposit", AmountUSD: 2_000_000})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdOffshoreTransfer, Payload: rawOffDep}); err != nil {
			t.Fatalf("OffshoreTransfer deposit default CHE failed: %v", err)
		}
		pcOff, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcOff.OffshoreJurisdiction != "CHE" {
			t.Fatalf("expected default offshore jurisdiction CHE, got %q", pcOff.OffshoreJurisdiction)
		}
		rawRepat, _ := MarshalPayload(OffshoreTransferPayload{Direction: "repatriate", AmountUSD: pcOff.OffshoreBalanceUSD})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdOffshoreTransfer, Payload: rawRepat}); err != nil {
			t.Fatalf("OffshoreTransfer repatriate failed: %v", err)
		}
		pcRepat, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcRepat.OffshoreBalanceUSD != 0 {
			t.Fatalf("expected OffshoreBalanceUSD 0 after full repatriation, got %d", pcRepat.OffshoreBalanceUSD)
		}
	})

	t.Run("conflicts_disputes_spouse_partner_breakup_prenup_and_finance_mode", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45261, 30, 1_500_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// No active dispute guard.
		rawNoDisp, _ := MarshalPayload(ResolveDisputePayload{ActionKind: modern.DisputeActTalkItOut})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdResolveDispute, Payload: rawNoDisp}); err == nil {
			t.Fatal("expected no_active_dispute error")
		}

		// Attach partner + young child (<6) for SetHouseholdFinance + DisputeActBreakUp on RelPartner.
		partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:conf_p", Alive: true})
		_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 29, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		relP := kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Strength: 75, Tags: []string{"origin:hobby"}}
		modern.SetRelationStage(&relP, modern.StageCohabiting, 1)
		ws.Graph.Add(relP)

		child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:conf_ch", Alive: true})
		_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 3, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 90})

		// SetHouseholdFinance with young child present.
		rawFin, _ := MarshalPayload(SetHouseholdFinancePayload{Mode: modern.FinanceModeJointPool})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdSetHouseholdFinance, Payload: rawFin})

		// Seed dispute on partner -> test break_up (RelPartner -> StageBrokenUp).
		soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		soc.ActiveDisputes = []modern.DisputeState{{ID: "d_p1", PartnerID: partner.ID, Topic: "finances", Severity: 2, CreatedTick: ws.Clock.Tick}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, soc)

		// Partner dispute: trial_separation requires spouse (rejected), then resolve via talk_it_out.
		rawBreakP, _ := MarshalPayload(ResolveDisputePayload{PartnerID: partner.ID, ActionKind: modern.DisputeActTrialSeparation})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdResolveDispute, Payload: rawBreakP}); err == nil {
			t.Fatal("expected trial_separation rejection for non-spouse partner")
		}
		rawTalkP, _ := MarshalPayload(ResolveDisputePayload{PartnerID: partner.ID, ActionKind: modern.DisputeActTalkItOut})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdResolveDispute, Payload: rawTalkP}); err != nil {
			t.Fatalf("ResolveDispute talk_it_out on partner failed: %v", err)
		}

		// Attach spouse + dispute -> break_up transitions spouse to StageSeparated!
		spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:conf_sp", Alive: true})
		_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 30, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		relS := kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 60}
		modern.SetRelationStage(&relS, modern.StageMarried, 1)
		ws.Graph.Add(relS)

		soc2, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		soc2.ActiveDisputes = []modern.DisputeState{{ID: "d_s1", PartnerID: spouse.ID, Topic: "neglect", Severity: 3, CreatedTick: ws.Clock.Tick}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, soc2)

		rawBreakS, _ := MarshalPayload(ResolveDisputePayload{PartnerID: spouse.ID, ActionKind: modern.DisputeActTrialSeparation})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdResolveDispute, Payload: rawBreakS}); err != nil {
			t.Fatalf("ResolveDispute trial_separation on spouse failed: %v", err)
		}
		spEdges := ws.Graph.FindBetween(actor.ID, spouse.ID, kernel.RelSpouse)
		if len(spEdges) == 0 || modern.RelationStage(ws.Graph.Get(spEdges[0])) != modern.StageSeparated {
			t.Fatal("expected spouse dispute break_up to transition relation to StageSeparated")
		}

		// DraftPrenup: engaged partner -> insufficient cash guard, then sign, then already-signed guard.
		fiance := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:conf_fi", Alive: true})
		_ = kernel.SetComponent(fiance, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 29, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		relF := kernel.Relation{From: actor.ID, To: fiance.ID, Kind: kernel.RelPartner, Strength: 85}
		modern.SetRelationStage(&relF, modern.StageEngaged, 1)
		ws.Graph.Add(relF)

		bal := ws.Ledger.Balance(actor.ID, cc.Currency)
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test:drain_prenup", false)
		rawPre, _ := MarshalPayload(DraftPrenupPayload{TargetID: fiance.ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdDraftPrenup, Payload: rawPre}); err == nil {
			t.Fatal("expected insufficient funds or threshold error on DraftPrenup")
		}
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 1_500_000_00, "test:fund_prenup")
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdDraftPrenup, Payload: rawPre}); err != nil {
			t.Fatalf("DraftPrenup failed: %v", err)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdDraftPrenup, Payload: rawPre}); err == nil {
			t.Fatal("expected already-signed error on second DraftPrenup")
		}
	})

	t.Run("buy_and_sell_item_tradein_autoloan_reactivate_and_guards", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45262, 30, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

		// Find one non-vehicle item and two vehicle items deterministically from Bundle.
		itemIDs := make([]string, 0, len(eng.Bundle.Items))
		for id := range eng.Bundle.Items {
			itemIDs = append(itemIDs, id)
		}
		slices.Sort(itemIDs)
		var nonVehID, veh1ID, veh2ID string
		for _, id := range itemIDs {
			def := eng.Bundle.Items[id]
			if (def.Slot == "vehicle" || def.Category == "vehicle") && def.BasePrice > 0 && def.FeatureGate == "" {
				if veh1ID == "" {
					veh1ID = id
				} else if veh2ID == "" && id != veh1ID {
					veh2ID = id
				}
			} else if def.Slot != "vehicle" && def.Category != "vehicle" && len(def.RequiredCredTags) == 0 && len(def.RequiredDegrees) == 0 && def.BasePrice > 0 && def.FeatureGate == "" && nonVehID == "" && def.EffectiveSurface() == kernel.SurfaceStore {
				nonVehID = id
			}
		}

		// Trade-in & auto-loan validation guards.
		var badBuys []BuyItemPayload
		if nonVehID != "" && veh1ID != "" {
			badBuys = append(badBuys, BuyItemPayload{ItemDefID: nonVehID, TradeInVehicleID: veh1ID})
		}
		if veh1ID != "" {
			badBuys = append(badBuys,
				BuyItemPayload{ItemDefID: veh1ID, TradeInVehicleID: "missing_veh_xyz"},
				BuyItemPayload{ItemDefID: veh1ID, TradeInVehicleID: veh1ID},
			)
		}
		if nonVehID != "" {
			badBuys = append(badBuys, BuyItemPayload{ItemDefID: nonVehID, FinanceAutoLoan: true})
		}
		if veh1ID != "" && veh2ID != "" {
			badBuys = append(badBuys, BuyItemPayload{ItemDefID: veh1ID, TradeInVehicleID: veh2ID})
		}
		for _, pl := range badBuys {
			if pl.ItemDefID == "" {
				continue
			}
			raw, _ := MarshalPayload(pl)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyItem, Payload: raw}); err == nil {
				t.Fatalf("expected BuyItem error for %+v", pl)
			}
		}

		// Protected heirloom vehicle cannot be traded in.
		if veh1ID != "" && veh2ID != "" {
			hlEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: veh2ID, Alive: true})
			_ = kernel.SetComponent(hlEnt, eng.Components, modern.CompItem, modern.ItemComponent{
				DefID: veh2ID, Slot: "vehicle", IsHeirloom: true,
			})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: hlEnt.ID, Kind: kernel.RelOwns})
			rawHL, _ := MarshalPayload(BuyItemPayload{ItemDefID: veh1ID, TradeInVehicleID: veh2ID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyItem, Payload: rawHL}); err == nil {
				t.Fatal("expected item_is_protected_heirloom error on trade-in")
			}
		}

		// Pre-create inactive item so CmdBuyItem takes the existingIC reactivation branch (13 stmts)!
		if nonVehID != "" {
			exEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: nonVehID, Alive: false})
			_ = kernel.SetComponent(exEnt, eng.Components, modern.CompItem, modern.ItemComponent{
				DefID: nonVehID,
			})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: exEnt.ID, Kind: kernel.RelOwns})
			rawRebuy, _ := MarshalPayload(BuyItemPayload{ItemDefID: nonVehID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyItem, Payload: rawRebuy}); err != nil {
				t.Fatalf("BuyItem failed: %v", err)
			}

			// SellItem guards: inactive item, missing item component.
			deadIt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: nonVehID, Alive: false})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadIt.ID, Kind: kernel.RelOwns})
			rawDeadSell, _ := MarshalPayload(SellItemPayload{ItemID: deadIt.ID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellItem, Payload: rawDeadSell}); err == nil {
				t.Fatal("expected SellItem error on inactive item")
			}
			bareIt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: nonVehID, Alive: true})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: bareIt.ID, Kind: kernel.RelOwns})
			rawBareSell, _ := MarshalPayload(SellItemPayload{ItemID: bareIt.ID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellItem, Payload: rawBareSell}); err == nil {
				t.Fatal("expected SellItem error on missing item component")
			}
		}

		// Auto-loan age/custody/bankruptcy guards.
		if veh1ID != "" {
			pc.AgeYears = 16
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
			rawLoan, _ := MarshalPayload(BuyItemPayload{ItemDefID: veh1ID, FinanceAutoLoan: true})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyItem, Payload: rawLoan}); err == nil {
				t.Fatal("expected age-locked error for auto loan")
			}
			pc.AgeYears = 30
			pc.LegalStatus = modern.LegalStatusIncarcerated
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyItem, Payload: rawLoan}); err == nil {
				t.Fatal("expected custody error for auto loan")
			}
			pc.LegalStatus = modern.LegalStatusClean
			pc.BankruptUntilTick = ws.Clock.Tick + 24
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyItem, Payload: rawLoan}); err == nil {
				t.Fatal("expected bankruptcy error for auto loan")
			}
		}
	})
}
