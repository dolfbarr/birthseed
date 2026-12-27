package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave7WealthEquitiesAndHousingMatrix(t *testing.T) {
	t.Parallel()

	t.Run("wealth_v140_fo_heloc_land_dev_and_tlh_guards_and_exec_matrix", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 47301, 40, 200_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		bare := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:fo:bare140", Alive: true})
		deadFO := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:fo:dead140", Alive: false})
		ctx := v450NewTickCtx(eng, ws)
		wsD := v450CloneWorldState(t, eng)
		v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)

		// 1. FO owned by someone else -> not FO owner!
		otherFO := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:fo:other", Alive: true})
		_ = kernel.SetComponent(otherFO, eng.Components, modern.CompFamilyOffice, modern.FamilyOfficeComponent{
			OwnerID: 999999, CountryID: pc.ResidenceCountryID, Currency: cc.Currency, GPCapital: 10_000_000_00,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdFundFamilyOffice,
			Payload: mustJSON(FundFamilyOfficePayload{FOID: otherFO.ID, Amount: 1_000_000}),
		}); err == nil {
			t.Fatal("expected not FO owner error")
		}

		// Owned FO at LP cap + Execute errors across all FO commands!
		myFO := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:fo:mine", Alive: true})
		_ = kernel.SetComponent(myFO, eng.Components, modern.CompFamilyOffice, modern.FamilyOfficeComponent{
			OwnerID: actor.ID, CountryID: pc.ResidenceCountryID, Currency: cc.Currency,
			GPCapital: 10_000_000_00, ExternalLPCapital: 1_000_000_000_00,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: myFO.ID, Kind: kernel.RelOwns})
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdRaiseFOLPCapital,
			Payload: mustJSON(RaiseFOLPCapitalPayload{FOID: myFO.ID, TargetLPAmount: 10_000_000}),
		}); err == nil {
			t.Fatal("expected fo_lp_cap_reached error")
		}
		_ = eng.handlers[CmdEstablishFamilyOffice].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: establishFOPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, LegalFee: 500_000,
		}})
		_ = eng.handlers[CmdFundFamilyOffice].Execute(ctx, ActionPlan{InternalData: fundFOPlan{ActorID: actor.ID, FOID: deadFO.ID}})
		_ = eng.handlers[CmdFundFamilyOffice].Execute(ctx, ActionPlan{InternalData: fundFOPlan{
			ActorID: actor.ID, FOID: myFO.ID, Withdraw: true, Currency: cc.Currency, Amount: 999_999_999,
		}})
		_ = eng.handlers[CmdFundFamilyOffice].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: fundFOPlan{
			ActorID: actor.ID, FOID: myFO.ID, Withdraw: false, Currency: cc.Currency, Amount: 500_000,
		}})
		_ = eng.handlers[CmdRaiseFOLPCapital].Execute(ctx, ActionPlan{InternalData: raiseFOLPPlan{ActorID: actor.ID, FOID: deadFO.ID}})
		_ = eng.handlers[CmdFOAllocate].Execute(ctx, ActionPlan{InternalData: foAllocatePlan{ActorID: actor.ID, FOID: deadFO.ID}})
		_ = eng.handlers[CmdFOAllocate].Execute(ctx, ActionPlan{InternalData: foAllocatePlan{
			ActorID: actor.ID, FOID: myFO.ID, Currency: cc.Currency, BuyAmount: 999_999_999, BuyMillis: 1000,
		}})
		_ = eng.handlers[CmdFOAllocate].Execute(ctx, ActionPlan{InternalData: foAllocatePlan{
			ActorID: actor.ID, FOID: myFO.ID, MarketID: 999999, SellMillis: 1000,
		}})

		// 2. HELOC & LandDev: unowned, low condition (<60), CLTV capped, Execute inactive & drained!
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdDrawHELOC,
			Payload: mustJSON(DrawHELOCPayload{PropertyID: bare.ID, Amount: 1_000_000}),
		}); err == nil {
			t.Fatal("expected property not owned error on DrawHELOC")
		}
		badProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:bad140", Alive: true})
		_ = kernel.SetComponent(badProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, CurrentValue: 10_000_000, Condition: 45,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: badProp.ID, Kind: kernel.RelOwns})
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdDrawHELOC,
			Payload: mustJSON(DrawHELOCPayload{PropertyID: badProp.ID, Amount: 1_000_000}),
		}); err == nil {
			t.Fatal("expected heloc_property_ineligible for condition < 60")
		}
		// Raise condition & add huge senior mortgage -> hits seniorDebt + heloc_cltv_capped!
		senLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:sen140", Alive: true})
		_ = kernel.SetComponent(senLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind: modern.LoanKindMortgage, RemainingPrincipal: 9_900_000, Currency: cc.Currency, LenderID: cc.HouseholdPoolID,
		})
		_ = kernel.SetComponent(badProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, CurrentValue: 10_000_000, Condition: 90, LoanEntityID: senLoan.ID,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdDrawHELOC,
			Payload: mustJSON(DrawHELOCPayload{PropertyID: badProp.ID, Amount: 1_000_000}),
		}); err == nil {
			t.Fatal("expected heloc_cltv_capped error")
		}
		_ = eng.handlers[CmdStartLandDevelopment].Execute(ctx, ActionPlan{InternalData: startLandDevPlan{ActorID: actor.ID, PropertyID: deadFO.ID}})
		_ = eng.handlers[CmdStartLandDevelopment].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: startLandDevPlan{
			ActorID: actor.ID, PropertyID: badProp.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, ResCcy: cc.Currency,
			Spec: modern.LandDevSpec{PermitFeeLocal: 500_000},
		}})
		_ = eng.handlers[CmdDrawHELOC].Execute(ctx, ActionPlan{InternalData: drawHELOCPlan{ActorID: actor.ID, PropertyID: deadFO.ID}})
		_ = eng.handlers[CmdRepayHELOC].Execute(ctx, ActionPlan{InternalData: repayHELOCPlan{ActorID: actor.ID, LoanID: deadFO.ID}})
		_ = eng.handlers[CmdRepayHELOC].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: repayHELOCPlan{
			ActorID: actor.ID, LoanID: senLoan.ID, LenderID: cc.HouseholdPoolID, Currency: cc.Currency, ResCcy: cc.Currency, Amount: 500_000,
		}})

		// 3. HarvestTaxLoss: frozen holding & founder lockup guards!
		mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, DefID: "modern:mkt:tlh140", Alive: true})
		_ = kernel.SetComponent(mkt, eng.Components, modern.CompMarket, modern.MarketComponent{
			Price: 5_000, Currency: cc.Currency, IsCompanyListing: true, FounderID: actor.ID, FounderLockupUntil: ws.Clock.Tick + 12,
		})
		relH := ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: mkt.ID, Kind: kernel.RelOwns,
			Meta: map[string]float64{"qty_millis": 10_000, "avg_cost": 10_000, "frozen_by": 1},
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdHarvestTaxLoss,
			Payload: mustJSON(HarvestTaxLossPayload{MarketID: mkt.ID}),
		}); err == nil {
			t.Fatal("expected sanctions_asset_frozen on HarvestTaxLoss")
		}
		delete(relH.Meta, "frozen_by")
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdHarvestTaxLoss,
			Payload: mustJSON(HarvestTaxLossPayload{MarketID: mkt.ID}),
		}); err == nil {
			t.Fatal("expected FounderLockupUntil block on HarvestTaxLoss")
		}
	})

	t.Run("wealth_v0205_foundation_child_trust_angel_lp_and_sbloc_matrix", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 47302, 42, 50_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		bare := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:bare0205", Alive: true})
		ctx := v450NewTickCtx(eng, ws)
		wsD := v450CloneWorldState(t, eng)
		v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)

		// 1. Child trust: cooldown, dead child, max per child, insufficient cash, Execute errors!
		deadCh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:deadch", Alive: false})
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdCreateChildTrust,
			Payload: mustJSON(CreateChildTrustPayload{ChildID: deadCh.ID, Amount: 500_000, UnlockAge: 18}),
		}); err == nil {
			t.Fatal("expected child_trust_requires_living_child error")
		}
		liveCh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:livech", Alive: true})
		chPC := modern.PersonComponent{AgeYears: 8}
		for i := 0; i < modern.ChildTrustMaxPerChild; i++ {
			chPC.TrustFunds = append(chPC.TrustFunds, modern.TrustFundAccount{Kind: modern.TrustKindChildTrust, Status: modern.TrustStatusLocked})
		}
		_ = kernel.SetComponent(liveCh, eng.Components, modern.CompPerson, chPC)
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: liveCh.ID, Kind: kernel.RelChild})
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdCreateChildTrust,
			Payload: mustJSON(CreateChildTrustPayload{ChildID: liveCh.ID, Amount: 500_000, UnlockAge: 18}),
		}); err == nil {
			t.Fatal("expected child_trust_max_per_child error")
		}

		// Execute error paths for Foundation, ChildTrust, Angel, LP, RepaySBLOC!
		_ = eng.handlers[CmdCreateFoundation].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: createFoundationPlan{
			ActorID: actor.ID, Currency: cc.Currency, EscrowCcy: cc.Currency, TransferAmt: 500_000,
		}})
		_ = eng.handlers[CmdCreateChildTrust].Execute(ctx, ActionPlan{InternalData: createChildTrustPlan{ActorID: 999999, ChildID: liveCh.ID}})
		_ = eng.handlers[CmdCreateChildTrust].Execute(ctx, ActionPlan{InternalData: createChildTrustPlan{ActorID: bare.ID, ChildID: liveCh.ID}})
		_ = eng.handlers[CmdCreateChildTrust].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: createChildTrustPlan{
			ActorID: actor.ID, ChildID: liveCh.ID, Currency: cc.Currency, Amount: 500_000,
		}})
		_ = eng.handlers[CmdInvestAngel].Execute(ctx, ActionPlan{InternalData: investAngelPlan{ActorID: 999999}})
		_ = eng.handlers[CmdInvestAngel].Execute(ctx, ActionPlan{InternalData: investAngelPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdInvestAngel].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: investAngelPlan{
			ActorID: actor.ID, CapPoolID: eng.CapPoolID, Currency: cc.Currency, InvestedLocal: 500_000,
		}})
		// Empty DealNameKey fallback!
		if err := eng.handlers[CmdInvestAngel].Execute(ctx, ActionPlan{InternalData: investAngelPlan{
			ActorID: actor.ID, CapPoolID: eng.CapPoolID, Currency: cc.Currency, InvestedLocal: 100_000,
			Offer: modern.AngelDealOffer{DealNameEN: "CustomCo", DealNameRU: "КастомКо"},
		}}); err != nil {
			t.Fatalf("InvestAngel custom DealNameEN failed: %v", err)
		}
		_ = eng.handlers[CmdCommitLPFund].Execute(ctx, ActionPlan{InternalData: commitLPFundPlan{ActorID: 999999}})
		_ = eng.handlers[CmdCommitLPFund].Execute(ctx, ActionPlan{InternalData: commitLPFundPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdCommitLPFund].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: commitLPFundPlan{
			ActorID: actor.ID, CapPoolID: eng.CapPoolID, Currency: cc.Currency, InitialCall: 500_000,
		}})
		// Empty FundNameKey fallback!
		if err := eng.handlers[CmdCommitLPFund].Execute(ctx, ActionPlan{InternalData: commitLPFundPlan{
			ActorID: actor.ID, CapPoolID: eng.CapPoolID, Currency: cc.Currency, CommittedLocal: 400_000, InitialCall: 100_000,
			Offer: modern.LPFundOffer{FundNameEN: "Alpha Fund", FundNameRU: "Альфа Фонд"},
		}}); err != nil {
			t.Fatalf("CommitLPFund custom FundNameEN failed: %v", err)
		}
		_ = eng.handlers[CmdRepaySBLOC].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: repaySBLOCPlan{
			ActorID: actor.ID, LenderID: cc.HouseholdPoolID, Currency: cc.Currency, ResCcy: cc.Currency, PayAmount: 500_000,
		}})
	})

	t.Run("equities_and_housing_cap_table_sbloc_sell_all_and_premises_matrix", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 47303, 38, 80_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		ctx := v450NewTickCtx(eng, ws)
		wsD := v450CloneWorldState(t, eng)
		v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)

		// 1. ComputeMaxSellableAssetMillis edge cases (missing holding, dead market, 100% SBLOC locked)!
		if m, _, _ := ComputeMaxSellableAssetMillis(ws, eng.Components, actor.ID, 999999); m != 0 {
			t.Fatalf("expected 0 sellable millis for unheld market, got %d", m)
		}
		lockedMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, DefID: "modern:mkt:eq_lock", Alive: true})
		_ = kernel.SetComponent(lockedMkt, eng.Components, modern.CompMarket, modern.MarketComponent{
			Price: 10_000, Currency: cc.Currency, IsCompanyListing: true, FounderID: actor.ID, FounderLockupUntil: ws.Clock.Tick + 12,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: lockedMkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 100_000, "avg_cost": 10_000}})
		// SellAllAssets with ONLY IPO-locked stock -> ipoLockCount > 0 && sblocLockCount == 0!
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellAllAssets, Payload: mustJSON(SellAllAssetsPayload{})}); err == nil {
			t.Fatal("expected IPO lockup error on SellAllAssets")
		}

		// 2. Housing: AssignBusinessPremises wrong city, occupied by another biz, Headcount > CapacityHeadcount!
		var otherCityID kernel.EntityID
		for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
			if cid != pc.ResidenceCityID {
				otherCityID = cid
				break
			}
		}
		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:prem_b", Alive: true})
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
			PlayerOwned: true, CityID: pc.ResidenceCityID, Currency: cc.Currency, Headcount: 50,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

		commProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:prem_p", Alive: true})
		_ = kernel.SetComponent(commProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: otherCityID, Currency: cc.Currency, PropertyClass: modern.PropClassOffice,
			CurrentValue: 20_000_000, CapacityHeadcount: 10, OccupiedByBusinessID: 999999,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: commProp.ID, Kind: kernel.RelOwns})
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdAssignBusinessPremises,
			Payload: mustJSON(AssignBusinessPremisesPayload{BusinessID: biz.ID, PropertyID: commProp.ID}),
		}); err == nil {
			t.Fatal("expected city mismatch error on AssignBusinessPremises")
		}
		// Match city -> hits OccupiedByBusinessID!
		pr, _, _ := kernel.GetComponent[modern.PropertyComponent](commProp, eng.Components, modern.CompProperty)
		pr.CityID = pc.ResidenceCityID
		_ = kernel.SetComponent(commProp, eng.Components, modern.CompProperty, pr)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdAssignBusinessPremises,
			Payload: mustJSON(AssignBusinessPremisesPayload{BusinessID: biz.ID, PropertyID: commProp.ID}),
		}); err == nil {
			t.Fatal("expected already occupied error on AssignBusinessPremises")
		}
		// Clear OccupiedByBusinessID -> hits Headcount > CapacityHeadcount!
		pr.OccupiedByBusinessID = 0
		_ = kernel.SetComponent(commProp, eng.Components, modern.CompProperty, pr)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdAssignBusinessPremises,
			Payload: mustJSON(AssignBusinessPremisesPayload{BusinessID: biz.ID, PropertyID: commProp.ID}),
		}); err == nil {
			t.Fatal("expected headcount > capacity error on AssignBusinessPremises")
		}

		// 3. SellProperty: co-owner share < 10000, high CGT clamp, underwater shortfall unaffordable, Execute transfer failures!
		resProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:sell_co", Alive: true})
		_ = kernel.SetComponent(resProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PurchasePrice: 5_000_000, CurrentValue: 0, // hits gross<=0 fallback!
			CoOwnerID: cc.HouseholdPoolID, CoOwnerShareBps: 5000, TaxArrears: 100_000,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: resProp.ID, Kind: kernel.RelOwns})
		_ = eng.handlers[CmdSellProperty].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: sellPropertyPlan{
			ActorID: actor.ID, PropertyID: resProp.ID, HHPoolID: cc.HouseholdPoolID, TreasuryID: cc.TreasuryID,
			CGTTreasuryID: cc.TreasuryID, Currency: cc.Currency, ResCcy: cc.Currency, TaxArrears: 500_000,
		}})
		_ = eng.handlers[CmdSellProperty].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: sellPropertyPlan{
			ActorID: actor.ID, PropertyID: resProp.ID, HHPoolID: cc.HouseholdPoolID, CGTTreasuryID: cc.TreasuryID,
			Currency: cc.Currency, ResCcy: cc.Currency, HostCGT: 500_000,
		}})
		_ = eng.handlers[CmdChangeHousing].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: changeHousingPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, NetCashDue: 500_000,
		}})

		// Repair/Renovate inactive property & unaffordable!
		deadProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:dead_p", Alive: false})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadProp.ID, Kind: kernel.RelOwns})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRepairProperty, Payload: mustJSON(RepairPropertyPayload{PropertyID: deadProp.ID})}); err == nil {
			t.Fatal("expected inactive property error on RepairProperty")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRenovateProperty, Payload: mustJSON(RenovatePropertyPayload{PropertyID: deadProp.ID})}); err == nil {
			t.Fatal("expected inactive property error on RenovateProperty")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetPropertyRent, Payload: mustJSON(SetPropertyRentPayload{PropertyID: deadProp.ID, RentAskMult: 1.0})}); err == nil {
			t.Fatal("expected inactive property error on SetPropertyRent")
		}
		_ = ctx
	})
}
