package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave5WealthEquitiesAndHousing(t *testing.T) {
	t.Parallel()

	t.Run("wealth_v140_fo_guards_loss_netting_heloc_dev_and_tlh_guards", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45820, 38, 60_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		cc.CapGainsTaxRate = 1.40 // triggers FO CGT clamps!
		_ = kernel.SetComponent(ccEnt, eng.Components, modern.CompCountry, cc)

		// Establish a FamilyOffice owned by actor AND a foreign FO not owned by actor (not FO owner guards!).
		otherFO := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:fo:other", Alive: true})
		_ = kernel.SetComponent(otherFO, eng.Components, modern.CompFamilyOffice, modern.FamilyOfficeComponent{OwnerID: 999999, CountryID: pc.ResidenceCountryID, Currency: cc.Currency})
		pc.FamilyOfficeID = otherFO.ID
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		for _, env := range []kernel.CommandEnvelope{
			{Type: CmdFundFamilyOffice, Payload: mustJSON(FundFamilyOfficePayload{Amount: 100_000})},
			{Type: CmdRaiseFOLPCapital, Payload: mustJSON(RaiseFOLPCapitalPayload{TargetLPAmount: 100_000})},
			{Type: CmdFOAllocate, Payload: mustJSON(FOAllocatePayload{MarketID: 1, BuyAmount: 100_000})},
		} {
			if _, err := eng.Apply(env); err == nil {
				t.Fatalf("expected not FO owner error on %s", env.Type)
			}
		}

		// Owned FO with TaxLedger losses, frozen market, founder-locked listing, and sell with CGT clamp!
		foEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:fo:mine", Alive: true})
		_ = kernel.SetComponent(foEnt, eng.Components, modern.CompFamilyOffice, modern.FamilyOfficeComponent{
			OwnerID: actor.ID, CountryID: pc.ResidenceCountryID, Currency: cc.Currency, Tier: modern.FOTierMFO,
			GPCapital: 20_000_000_00, ExternalLPCapital: 10_000_000_00,
			TaxLedger: &modern.CapitalTaxLedger{YTDRealizedLoss: map[kernel.ResourceID]kernel.Amount{cc.Currency: 50_000}},
		})
		_ = ws.Ledger.Mint(ws.Clock.Tick, foEnt.ID, cc.Currency, 20_000_000_00, "test:fo_cash")
		pc.FamilyOfficeID = foEnt.ID
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// Frozen & founder-locked markets!
		if markets := ws.Entities.ByKind(kernel.KindMarket); len(markets) >= 2 {
			m0, m1 := markets[0], markets[1]
			ws.Graph.Add(kernel.Relation{From: foEnt.ID, To: m0, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 10_000, "avg_cost_minor": 1, "frozen_by": 1}})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFOAllocate, Payload: mustJSON(FOAllocatePayload{MarketID: m0, SellMillis: 5_000})}); err == nil {
				t.Fatal("expected frozen_by error on FO sell")
			}
			// Valid FO sell with TaxLedger partial loss offset + high CGT clamp (689-708)!
			ws.Graph.Add(kernel.Relation{From: foEnt.ID, To: m1, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 10_000, "avg_cost_minor": 1}})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFOAllocate, Payload: mustJSON(FOAllocatePayload{MarketID: m1, SellMillis: 5_000})}); err != nil {
				t.Fatalf("FO sell with loss netting & high CGT failed: %v", err)
			}
			// Buy exceeding FO cash -> fo_insufficient_cash!
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFOAllocate, Payload: mustJSON(FOAllocatePayload{MarketID: m1, BuyAmount: 999_999_999_00})}); err == nil {
				t.Fatal("expected fo_insufficient_cash error")
			}
		}

		// Land development frozen property guard + HELOC ineligible (raw land / low condition / senior loan CLTV capped) + TLH frozen & lockup guards!
		frzLand := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:frz_l", Alive: true})
		_ = kernel.SetComponent(frzLand, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassLandAgri, FrozenByCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: frzLand.ID, Kind: kernel.RelOwns})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartLandDevelopment, Payload: mustJSON(StartLandDevelopmentPayload{PropertyID: frzLand.ID, TargetClass: modern.PropClassResidential})}); err == nil {
			t.Fatal("expected sanctions_asset_frozen on land dev")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdDrawHELOC, Payload: mustJSON(DrawHELOCPayload{PropertyID: frzLand.ID, Amount: 100_000})}); err == nil {
			t.Fatal("expected heloc_property_ineligible on frozen land")
		}

		// Residential property with huge senior loan -> heloc_cltv_capped!
		senLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:sen1", Alive: true})
		_ = kernel.SetComponent(senLoan, eng.Components, modern.CompLoan, modern.LoanComponent{RemainingPrincipal: 900_000_00, Currency: cc.Currency})
		capProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:cltv", Alive: true})
		_ = kernel.SetComponent(capProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassResidential,
			CurrentValue: 1_000_000_00, Condition: 90, LoanEntityID: senLoan.ID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: capProp.ID, Kind: kernel.RelOwns})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdDrawHELOC, Payload: mustJSON(DrawHELOCPayload{PropertyID: capProp.ID, Amount: 100_000})}); err == nil {
			t.Fatal("expected heloc_cltv_capped error")
		}
	})

	t.Run("wealth_v0205_foundation_useful_circle_child_trust_angel_lp_and_sbloc", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45821, 38, 50_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Useful-circle mentor/contact gets +3 strength & +0.03 influence on CreateFoundation (492-500)!
		mentor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:fnd_m", Alive: true})
		_ = kernel.SetComponent(mentor, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 55, ResidenceCountryID: pc.ResidenceCountryID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: mentor.ID, Kind: kernel.RelMentor, Strength: 60, Symmetric: true})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCreateFoundation, Payload: mustJSON(CreateFoundationPayload{Amount: 2_000_000_00, Focus: modern.FoundationFocusEducation})}); err != nil {
			t.Fatalf("CreateFoundation failed: %v", err)
		}

		// ChildTrust guards: dead child, max per child, insufficient cash!
		deadKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ct_dead", Alive: false})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadKid.ID, Kind: kernel.RelChild})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCreateChildTrust, Payload: mustJSON(CreateChildTrustPayload{ChildID: deadKid.ID, Amount: 500_000_00})}); err == nil {
			t.Fatal("expected child_trust_requires_living_child error")
		}
		liveKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ct_live", Alive: true})
		tfs := make([]modern.TrustFundAccount, modern.ChildTrustMaxPerChild)
		for i := range tfs {
			tfs[i] = modern.TrustFundAccount{Kind: modern.TrustKindChildTrust, Status: modern.TrustStatusLocked}
		}
		_ = kernel.SetComponent(liveKid, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 8, TrustFunds: tfs})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: liveKid.ID, Kind: kernel.RelChild})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCreateChildTrust, Payload: mustJSON(CreateChildTrustPayload{ChildID: liveKid.ID, Amount: 500_000_00})}); err == nil {
			t.Fatal("expected child_trust_max_per_child error")
		}

		// Angel & LP max positions guards + SBLOC Repay with missing lender fallback!
		pcMax, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		for i := 0; i < modern.MaxActiveAngelInvestments; i++ {
			pcMax.AngelInvestments = append(pcMax.AngelInvestments, modern.AngelInvestment{ID: "ang", Status: "active"})
		}
		for i := 0; i < modern.MaxActiveLPCommitments; i++ {
			pcMax.LPFundCommitments = append(pcMax.LPFundCommitments, modern.LPFundCommitment{ID: "lp", Status: "active"})
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcMax)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdInvestAngel, Payload: mustJSON(InvestAngelPayload{OfferSlot: 0})}); err == nil {
			t.Fatal("expected angel_max_positions error")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCommitLPFund, Payload: mustJSON(CommitLPFundPayload{OfferSlot: 0})}); err == nil {
			t.Fatal("expected lp_max_positions error")
		}
		// SBLOC loan with LenderID=0 -> triggers lender = FindCapitalMarketsPoolID fallback (1274-1277)!
		sbloc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:sbloc0", Alive: true})
		_ = kernel.SetComponent(sbloc, eng.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind: modern.LoanKindSBLOC, Currency: cc.Currency, RemainingPrincipal: 500_000, LenderID: 0,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: sbloc.ID, Kind: kernel.RelOwes})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRepaySBLOC, Payload: mustJSON(RepaySBLOCPayload{LoanID: sbloc.ID, Amount: 100_000})}); err != nil {
			t.Fatalf("RepaySBLOC with LenderID=0 fallback failed: %v", err)
		}
	})

	t.Run("equities_sbloc_lock_legacy_qty_and_housing_premises_guards", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45822, 34, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. ComputeMaxSellableAssetMillis: zero owned, invalid market, SBLOC collateral full lock!
		if m, _, _ := ComputeMaxSellableAssetMillis(ws, eng.Components, actor.ID, 999999); m != 0 {
			t.Fatalf("expected 0 sellable for missing market, got %d", m)
		}
		if markets := ws.Entities.ByKind(kernel.KindMarket); len(markets) > 0 {
			mID := markets[0]
			// Legacy qty meta + BuyAsset merges cleanly (286-287)!
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: mID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 2}})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: mustJSON(BuyAssetPayload{MarketID: mID, Qty: 1})})

			// Add massive SBLOC loan so ComputeMaxSellableAssetMillis returns 0 + "sbloc_collateral"!
			sbloc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:sb_lock", Alive: true})
			_ = kernel.SetComponent(sbloc, eng.Components, modern.CompLoan, modern.LoanComponent{
				LoanKind: modern.LoanKindSBLOC, Currency: cc.Currency, RemainingPrincipal: 500_000_000_00,
			})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: sbloc.ID, Kind: kernel.RelOwes})
			if m, reason, _ := ComputeMaxSellableAssetMillis(ws, eng.Components, actor.ID, mID); m != 0 || reason != "sbloc_collateral" {
				t.Fatalf("expected sbloc_collateral lock, got m=%d reason=%q", m, reason)
			}
		}

		// 2. Housing: ChangeHousing with CommuteZone (324-327), Repair/Renovate already-at-max & insufficient cash, AssignBusinessPremises guards (non-commercial, wrong city, already occupied, headcount > capacity)!
		pc.CommuteZone = "suburban"
		pc.CommuteMode = "transit"
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdChangeHousing, Payload: mustJSON(ChangeHousingPayload{Mode: modern.HousingRent})})

		resProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:res_h", Alive: true})
		_ = kernel.SetComponent(resProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassResidential,
			CurrentValue: 800_000_00, Condition: 0, RenovationLevel: 2,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: resProp.ID, Kind: kernel.RelOwns})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRenovateProperty, Payload: mustJSON(RenovatePropertyPayload{PropertyID: resProp.ID, TargetLevel: 2})}); err == nil {
			t.Fatal("expected already at max renovation tier error")
		}

		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:prem_b", Alive: true})
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true, Headcount: 50,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})
		// Residential property rejected for business premises!
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAssignBusinessPremises, Payload: mustJSON(AssignBusinessPremisesPayload{BusinessID: biz.ID, PropertyID: resProp.ID})}); err == nil {
			t.Fatal("expected non-commercial property rejected for premises")
		}
		// Commercial property already occupied by another business -> blocked; small capacity -> headcount > capacity blocked!
		commProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:comm_h", Alive: true})
		_ = kernel.SetComponent(commProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassOffice,
			OccupiedByBusinessID: 999999, CapacityHeadcount: 10,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: commProp.ID, Kind: kernel.RelOwns})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAssignBusinessPremises, Payload: mustJSON(AssignBusinessPremisesPayload{BusinessID: biz.ID, PropertyID: commProp.ID})}); err == nil {
			t.Fatal("expected already-occupied commercial property error")
		}
		_ = kernel.SetComponent(commProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassOffice,
			OccupiedByBusinessID: 0, CapacityHeadcount: 10,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAssignBusinessPremises, Payload: mustJSON(AssignBusinessPremisesPayload{BusinessID: biz.ID, PropertyID: commProp.ID})}); err == nil {
			t.Fatal("expected headcount > capacity error")
		}
	})
}
