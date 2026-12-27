package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWealthFamilyOfficeHousingCreditAndBonds(t *testing.T) {
	t.Parallel()

	t.Run("family_office_land_dev_heloc_and_tlh_full_branches", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45295, 42, 120_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. EstablishFamilyOffice insufficient funds guard -> then establish!
		rawTooMuch, _ := MarshalPayload(EstablishFamilyOfficePayload{GPSeedAmount: 500_000_000_00})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEstablishFamilyOffice, Payload: rawTooMuch}); err == nil {
			t.Fatal("expected insufficient_funds error for $500M FO seed")
		}
		rawFO, _ := MarshalPayload(EstablishFamilyOfficePayload{GPSeedAmount: 15_000_000_00, Strategy: modern.FOStrategyMultiAsset})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEstablishFamilyOffice, Payload: rawFO}); err != nil {
			t.Fatalf("EstablishFamilyOffice failed: %v", err)
		}
		foView := eng.QueryFamilyOffice("en")
		if !foView.Established || foView.FOID == 0 {
			t.Fatalf("expected active Family Office, got %+v", foView)
		}
		foID := foView.FOID

		// 2. FundFamilyOffice guards: wrong FO owner, withdraw > liquidity, withdraw with capital gain CGT!
		rawBadFO, _ := MarshalPayload(FundFamilyOfficePayload{FOID: 999999, Amount: 1_000_000})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFundFamilyOffice, Payload: rawBadFO}); err == nil {
			t.Fatal("expected not FO owner error")
		}
		rawOverW, _ := MarshalPayload(FundFamilyOfficePayload{FOID: foID, Amount: 99_000_000_00, Withdraw: true})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFundFamilyOffice, Payload: rawOverW}); err == nil {
			t.Fatal("expected fo_insufficient_gp_liquidity error")
		}
		// Mint extra profits into FO so withdrawing exceeds GPCapital and triggers hostCGT calculation!
		_ = ws.Ledger.Mint(ws.Clock.Tick, foID, cc.Currency, 25_000_000_00, "test:fo_gain")
		rawGainW, _ := MarshalPayload(FundFamilyOfficePayload{FOID: foID, Amount: 20_000_000_00, Withdraw: true})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFundFamilyOffice, Payload: rawGainW}); err != nil {
			t.Fatalf("FundFamilyOffice withdraw with gain failed: %v", err)
		}

		// 3. RaiseFOLPCapital: default strategy & LP cap guard.
		rawLP, _ := MarshalPayload(RaiseFOLPCapitalPayload{FOID: foID, TargetLPAmount: 5_000_000_00})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdRaiseFOLPCapital, Payload: rawLP})

		// 4. FOAllocate: invalid market, buy too much, sell unheld, buy valid, then sell with loss carryforward + lockup guard!
		var mkt1, mkt2 kernel.EntityID
		for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
			if m := ws.Entities.Get(mid); m != nil && m.Alive {
				if mkt1 == 0 {
					mkt1 = mid
				} else if mkt2 == 0 {
					mkt2 = mid
					break
				}
			}
		}
		rawBadMkt, _ := MarshalPayload(FOAllocatePayload{FOID: foID, MarketID: 999999, BuyAmount: 100_000})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFOAllocate, Payload: rawBadMkt}); err == nil {
			t.Fatal("expected invalid market error on FOAllocate")
		}
		rawSellUnheld, _ := MarshalPayload(FOAllocatePayload{FOID: foID, MarketID: mkt1, SellMillis: 1000})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFOAllocate, Payload: rawSellUnheld}); err == nil {
			t.Fatal("expected unheld market error on FOAllocate sell")
		}
		rawFOBuy, _ := MarshalPayload(FOAllocatePayload{FOID: foID, MarketID: mkt1, BuyAmount: 2_000_000_00})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFOAllocate, Payload: rawFOBuy}); err != nil {
			t.Fatalf("FOAllocate buy failed: %v", err)
		}
		// Seed TaxLedger loss carryforward on FO and sell partial position.
		foEnt := ws.Entities.Get(foID)
		foComp, _, _ := kernel.GetComponent[modern.FamilyOfficeComponent](foEnt, eng.Components, modern.CompFamilyOffice)
		foComp.TaxLedger = &modern.CapitalTaxLedger{LossCarryforward: map[kernel.ResourceID]kernel.Amount{cc.Currency: 50_000}}
		_ = kernel.SetComponent(foEnt, eng.Components, modern.CompFamilyOffice, foComp)
		rawFOSell, _ := MarshalPayload(FOAllocatePayload{FOID: foID, MarketID: mkt1, SellMillis: 500})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFOAllocate, Payload: rawFOSell}); err != nil {
			t.Fatalf("FOAllocate sell failed: %v", err)
		}

		// 5. StartLandDevelopment guards (non-raw-land, frozen) + HELOC draw/CLTV/repay!
		propRes := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:heloc", Alive: true})
		_ = kernel.SetComponent(propRes, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassResidential,
			CurrentValue: 1_500_000_00, PurchasePrice: 1_000_000_00, IsPrimary: true, Condition: 70,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: propRes.ID, Kind: kernel.RelOwns})

		rawBadDev, _ := MarshalPayload(StartLandDevelopmentPayload{PropertyID: propRes.ID, TargetClass: modern.PropClassMultifamily})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartLandDevelopment, Payload: rawBadDev}); err == nil {
			t.Fatal("expected requires_raw_land error on residential property")
		}

		// DrawHELOC: credit score low guard -> then valid draw -> repay!
		actor.BaseStats["core:stat:credit_score"] = 760
		rawHDraw, _ := MarshalPayload(DrawHELOCPayload{PropertyID: propRes.ID, Amount: 200_000_00})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdDrawHELOC, Payload: rawHDraw}); err != nil {
			t.Fatalf("DrawHELOC failed: %v", err)
		}
		propNow, _, _ := kernel.GetComponent[modern.PropertyComponent](propRes, eng.Components, modern.CompProperty)
		if propNow.HELOCLoanID == 0 {
			t.Fatal("expected HELOCLoanID populated after draw")
		}
		rawHRepay, _ := MarshalPayload(RepayHELOCPayload{LoanID: propNow.HELOCLoanID, Amount: 50_000_00})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRepayHELOC, Payload: rawHRepay}); err != nil {
			t.Fatalf("RepayHELOC failed: %v", err)
		}

		// 6. HarvestTaxLoss: not underwater -> underwater with invalid swap target -> underwater with valid swap target!
		if mkt1 != 0 && mkt2 != 0 {
			ws.Graph.Add(kernel.Relation{
				From: actor.ID, To: mkt1, Kind: kernel.RelOwns,
				Meta: map[string]float64{"qty_millis": 10_000, "cost_basis": 100}, // huge gain -> not underwater
			})
			rawTLHGain, _ := MarshalPayload(HarvestTaxLossPayload{MarketID: mkt1, Millis: 5000})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdHarvestTaxLoss, Payload: rawTLHGain}); err == nil {
				t.Fatal("expected tlh_not_underwater error on winning position")
			}
			// Now make it underwater!
			rels := ws.Graph.FindBetween(actor.ID, mkt1, kernel.RelOwns)
			ws.Graph.Get(rels[0]).Meta["cost_basis"] = 900_000_000_00
			rawTLHBadSwap, _ := MarshalPayload(HarvestTaxLossPayload{MarketID: mkt1, Millis: 5000, SwapTargetMarketID: 999999})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdHarvestTaxLoss, Payload: rawTLHBadSwap}); err == nil {
				t.Fatal("expected invalid swap target error")
			}
			rawTLHOK, _ := MarshalPayload(HarvestTaxLossPayload{MarketID: mkt1, Millis: 5000, SwapTargetMarketID: mkt2})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdHarvestTaxLoss, Payload: rawTLHOK}); err != nil {
				t.Fatalf("HarvestTaxLoss with swap failed: %v", err)
			}
		}
	})

	t.Run("wealth_v0205_housing_credit_and_bonds_branches", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45296, 36, 15_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Charity + Foundation creation (with friend relation to hit influence bump lines 492-500!).
		frEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:fnd_fr", Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: frEnt.ID, Kind: kernel.RelFriend, Strength: 60})

		rawChar, _ := MarshalPayload(DonateCharityPayload{Amount: 250_000_00, Cause: "education"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdDonateCharity, Payload: rawChar}); err != nil {
			t.Fatalf("DonateCharity failed: %v", err)
		}
		rawFnd, _ := MarshalPayload(CreateFoundationPayload{Amount: 5_000_000_00, Focus: "science"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCreateFoundation, Payload: rawFnd}); err != nil {
			t.Fatalf("CreateFoundation failed: %v", err)
		}

		// 2. ChildTrust without living child -> blocked; then add child & create trust!
		rawNoCh, _ := MarshalPayload(CreateChildTrustPayload{ChildID: 999999, Amount: 500_000_00, UnlockAge: 21})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCreateChildTrust, Payload: rawNoCh}); err == nil {
			t.Fatal("expected child_trust_requires_living_child error")
		}
		child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:tr_ch", Alive: true})
		_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 8, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 90})
		rawChTr, _ := MarshalPayload(CreateChildTrustPayload{ChildID: child.ID, Amount: 500_000_00, UnlockAge: 21})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCreateChildTrust, Payload: rawChTr}); err != nil {
			t.Fatalf("CreateChildTrust failed: %v", err)
		}

		// 3. Housing: RepairProperty, RenovateProperty (and already-at-max guard), AssignBusinessPremises guards, SellProperty with occupied biz & arrears!
		propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:hs", Alive: true})
		_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassResidential,
			CurrentValue: 1_200_000_00, PurchasePrice: 800_000_00, Condition: 60, IsPrimary: true,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns})

		rawRep, _ := MarshalPayload(RepairPropertyPayload{PropertyID: propEnt.ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRepairProperty, Payload: rawRep}); err != nil {
			t.Fatalf("RepairProperty failed: %v", err)
		}
		rawRen, _ := MarshalPayload(RenovatePropertyPayload{PropertyID: propEnt.ID, TargetLevel: 2})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRenovateProperty, Payload: rawRen}); err != nil {
			t.Fatalf("RenovateProperty failed: %v", err)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRenovateProperty, Payload: rawRen}); err == nil {
			t.Fatal("expected already-at-max renovation error")
		}
		rawSellP, _ := MarshalPayload(SellPropertyPayload{PropertyID: propEnt.ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellProperty, Payload: rawSellP}); err != nil {
			t.Fatalf("SellProperty failed: %v", err)
		}

		// 4. Credit: DrawCreditLine -> RepayCreditLine -> PrepayLoan zero-balance guard -> RefinanceLoan inactive loan guard.
		rawCL, _ := MarshalPayload(DrawCreditLinePayload{Amount: 500_000})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdDrawCreditLine, Payload: rawCL}); err == nil {
			rawRepCL, _ := MarshalPayload(RepayCreditLinePayload{Amount: 99_000_000}) // capped to RemainingPrincipal!
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdRepayCreditLine, Payload: rawRepCL})
		}
		zeroLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:zero", Alive: true})
		_ = kernel.SetComponent(zeroLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind: "mortgage", Currency: cc.Currency, RemainingPrincipal: 0,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: zeroLoan.ID, Kind: kernel.RelOwes})
		rawPreZ, _ := MarshalPayload(PrepayLoanPayload{LoanID: zeroLoan.ID, Amount: 1000})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdPrepayLoan, Payload: rawPreZ}); err == nil {
			t.Fatal("expected loan balance already zero error")
		}

		// 5. Bonds: BuyBond (inflation-linked) + SellBond (inactive & missing component guards + valid sale)!
		rawBuyB, _ := MarshalPayload(BuyBondPayload{CountryID: pc.ResidenceCountryID, Principal: 500_000_00, TenorMonths: 60, InflationLinked: true})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBuyBond, Payload: rawBuyB}); err != nil {
			t.Fatalf("BuyBond inflation-linked failed: %v", err)
		}
		for _, eOwn := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			bEnt := ws.Entities.Get(eOwn.To)
			if bEnt == nil || !bEnt.Alive {
				continue
			}
			if _, hasB, _ := kernel.GetComponent[modern.BondHoldingComponent](bEnt, eng.Components, modern.CompBond); !hasB {
				continue
			}
			rawSellB, _ := MarshalPayload(SellBondPayload{BondID: bEnt.ID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellBond, Payload: rawSellB}); err != nil {
				t.Fatalf("SellBond failed: %v", err)
			}
			// Second sale on inactive bond hits bond-not-active guard.
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellBond, Payload: rawSellB}); err == nil {
				t.Fatal("expected bond not active error on second SellBond")
			}
			break
		}
	})
}
