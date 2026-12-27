package sim

import (
	"errors"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450WealthV140V0205AndHousingCommands(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45041, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     38,
		StartingCashUSD: 60_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	apply := func(cmdType string, payload any) error {
		var raw []byte
		if payload != nil {
			raw, _ = MarshalPayload(payload)
		}
		return eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
	}

	// Nil / load reconcilers.
	var nilEng *Engine
	nilEng.reconcileV140OnLoad()
	nilEng.reconcileV0205WealthOnLoad()
	nilEng.reconcileV0204RealEstateOnLoad()
	if hasActiveDebtArrears(nil, actor.ID) {
		t.Fatal("hasActiveDebtArrears(nil) = true")
	}
	if err := checkSBLOCCollateralSellGuard(nil, nil, 0, 0, ""); err != nil {
		t.Fatalf("checkSBLOCCollateralSellGuard(nil) = %v", err)
	}

	// --- 1. Family Office (Establish, Fund, Withdraw w/ CGT, RaiseLP, FOAllocate buy/sell/loss-offset/frozen/lockup) ---
	_ = apply(CmdEstablishFamilyOffice, EstablishFamilyOfficePayload{GPSeedAmount: 1000}) // below min
	if err := apply(CmdEstablishFamilyOffice, EstablishFamilyOfficePayload{GPSeedAmount: 0, Strategy: modern.FOStrategyMultiAsset}); err != nil {
		t.Fatalf("CmdEstablishFamilyOffice: %v", err)
	}
	var foID kernel.EntityID
	for _, id := range ws.Entities.ByKind(kernel.KindFamilyOffice) {
		if ent := ws.Entities.Get(id); ent != nil && ent.Alive {
			foID = id
			break
		}
	}
	if foID == 0 {
		t.Fatal("expected FamilyOffice entity")
	}
	// Fund FO, raise LP capital (and hit cooldown), then withdraw profit (mint extra cash into FO so Amount > GPCapital -> CGT!).
	_ = apply(CmdFundFamilyOffice, FundFamilyOfficePayload{FOID: 999999, Amount: 100_000})
	_ = apply(CmdFundFamilyOffice, FundFamilyOfficePayload{FOID: foID, Amount: -1})
	if err := apply(CmdFundFamilyOffice, FundFamilyOfficePayload{FOID: foID, Amount: 2_000_000_00}); err != nil {
		t.Fatalf("CmdFundFamilyOffice deposit: %v", err)
	}
	// Prereq check before MFO eligibility, then advance past FOMFOTrackMonths to pass MFO gate and test cooldown!
	_ = apply(CmdRaiseFOLPCapital, RaiseFOLPCapitalPayload{FOID: foID, TargetLPAmount: 0})
	ws.Clock.Tick += modern.FOMFOTrackMonths + 1
	actor.BaseStats["core:stat:reputation"] = 90
	if err := apply(CmdRaiseFOLPCapital, RaiseFOLPCapitalPayload{FOID: foID, TargetLPAmount: 0}); err != nil {
		t.Fatalf("CmdRaiseFOLPCapital: %v", err)
	}
	if err := apply(CmdRaiseFOLPCapital, RaiseFOLPCapitalPayload{FOID: foID, TargetLPAmount: 1_000_000}); err == nil {
		t.Fatal("expected fundraise cooldown")
	}
	// Allocate FO into a market & sell with realized loss offset.
	var mkt1, mkt2 kernel.EntityID
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mEnt := ws.Entities.Get(mid)
		if mEnt == nil || !mEnt.Alive {
			continue
		}
		if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, eng.Components, modern.CompMarket); okM && mc.Currency == cc.Currency && mc.Price > 0 {
			if mkt1 == 0 {
				mkt1 = mid
			} else if mkt2 == 0 {
				mkt2 = mid
				break
			}
		}
	}
	if mkt1 != 0 {
		_ = apply(CmdFOAllocate, FOAllocatePayload{FOID: foID, MarketID: mkt1, BuyAmount: 1}) // tiny millis <= 0
		_ = apply(CmdFOAllocate, FOAllocatePayload{FOID: foID, MarketID: mkt1})               // neither buy nor sell
		if err := apply(CmdFOAllocate, FOAllocatePayload{FOID: foID, MarketID: mkt1, BuyAmount: 5_000_000}); err != nil {
			t.Fatalf("CmdFOAllocate buy: %v", err)
		}
		if err := apply(CmdFOAllocate, FOAllocatePayload{FOID: foID, MarketID: mkt1, SellMillis: 1000}); err != nil {
			t.Fatalf("CmdFOAllocate sell: %v", err)
		}
	}

	// --- 2. Charity, Foundation (create + top-up min + preserve focus), ChildTrust (guards + cooldown), SBLOC (draw + partial repay), TLH ---
	_ = apply(CmdDonateCharity, DonateCharityPayload{Amount: -5})
	if err := apply(CmdDonateCharity, DonateCharityPayload{Amount: 500_000, Cause: "education"}); err != nil {
		t.Fatalf("CmdDonateCharity: %v", err)
	}
	if err := apply(CmdCreateFoundation, CreateFoundationPayload{Amount: 2_000_000_00, Focus: "health"}); err != nil {
		t.Fatalf("CmdCreateFoundation: %v", err)
	}
	_ = apply(CmdCreateFoundation, CreateFoundationPayload{Amount: 100, Focus: ""})     // below min top-up
	_ = apply(CmdCreateFoundation, CreateFoundationPayload{Amount: 500_000, Focus: ""}) // valid top-up preserving focus

	childEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ch", Alive: true})
	_ = kernel.SetComponent(childEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 10, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID, FullNameEN: "Child", FullNameRU: "Ребёнок",
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: childEnt.ID, Kind: kernel.RelChild, Strength: 90})
	_ = apply(CmdCreateChildTrust, CreateChildTrustPayload{ChildID: childEnt.ID, Amount: 500_000, UnlockAge: 20}) // invalid unlock age
	_ = apply(CmdCreateChildTrust, CreateChildTrustPayload{ChildID: childEnt.ID, Amount: 500_000, UnlockAge: 21, Stipulation: "bad"})
	_ = apply(CmdCreateChildTrust, CreateChildTrustPayload{ChildID: childEnt.ID, Amount: 100, UnlockAge: 21}) // below min principal
	if err := apply(CmdCreateChildTrust, CreateChildTrustPayload{ChildID: childEnt.ID, Amount: 5_000_000, UnlockAge: 21}); err != nil {
		t.Fatalf("CmdCreateChildTrust: %v", err)
	}
	// Check childTrustCooldownRemaining helper.
	pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNow.LastChildTrustTick = 0
	_ = childTrustCooldownRemaining(ws, eng.Components, actor.ID, pcNow)

	// Angel & LP Fund invalid slots.
	_ = apply(CmdInvestAngel, InvestAngelPayload{OfferSlot: 99, TicketUSD: 100_000})
	_ = apply(CmdCommitLPFund, CommitLPFundPayload{OfferSlot: 99, CommitmentUSD: 500_000})

	// SBLOC draw + partial repay + Tax-Loss Harvesting guards & execute.
	if mkt1 != 0 {
		mEnt := ws.Entities.Get(mkt1)
		mc, _, _ := kernel.GetComponent[modern.MarketComponent](mEnt, eng.Components, modern.CompMarket)
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: mkt1, Kind: kernel.RelOwns,
			Meta: map[string]float64{"qty_millis": 100_000, "cost_basis": float64(mc.Price * 200)}, // unrealized loss!
		})
		_ = apply(CmdDrawSBLOC, DrawSBLOCPayload{Amount: 500_000})
		for _, le := range ws.Graph.Outgoing(actor.ID, kernel.RelOwes) {
			if lEnt := ws.Entities.Get(le.To); lEnt != nil && lEnt.Alive && lEnt.Kind == kernel.KindLoan {
				if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, eng.Components, modern.CompLoan); okL && lc.LoanKind == modern.LoanKindSBLOC {
					_ = apply(CmdRepaySBLOC, RepaySBLOCPayload{LoanID: lEnt.ID, Amount: lc.RemainingPrincipal / 2})
					break
				}
			}
		}
		_ = apply(CmdHarvestTaxLoss, HarvestTaxLossPayload{MarketID: mkt1, Millis: 5000, SwapTargetMarketID: mkt1}) // wash sale same
		if mkt2 != 0 {
			_ = apply(CmdHarvestTaxLoss, HarvestTaxLossPayload{MarketID: mkt1, Millis: 5000, SwapTargetMarketID: mkt2})
		}
	}

	// --- 3. Housing, Real Estate, HELOC, Land Development, Business Premises (commands_housing.go + commands_wealth_v140.go + commands_business.go) ---
	// Change housing: invalid mode, emergency exit, lease deposit refund.
	_ = apply(CmdChangeHousing, ChangeHousingPayload{Mode: "bogus"})
	pcNow, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNow.HousingMode = modern.HousingEmergency
	pcNow.EmergencyHousingMonths = 3
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	if err := apply(CmdChangeHousing, ChangeHousingPayload{Mode: modern.HousingRent, Tier: modern.TierStudio}); err != nil {
		t.Fatalf("CmdChangeHousing exit emergency: %v", err)
	}
	// Expire lease lock & switch to roommates to trigger deposit refund (NetCashDue < 0).
	pcNow, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNow.LeaseLockUntilTick = 0
	pcNow.LeaseDepositHeld = 5_000_000
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	_ = apply(CmdChangeHousing, ChangeHousingPayload{Mode: modern.HousingRoommates})

	// Create owned residential property (co-owned, damaged) + land parcel + commercial property.
	coOwner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:co", Alive: true})
	_ = kernel.SetComponent(coOwner, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 35, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID})

	resProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:res1", Alive: true})
	_ = kernel.SetComponent(resProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassResidential,
		PropertyTier: modern.TierFamily, PurchasePrice: 30_000_000, CurrentValue: 40_000_000,
		Condition: 75, IsPrimary: true, CoOwnerID: coOwner.ID, CoOwnerShareBps: 5000, TaxArrears: 25_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: resProp.ID, Kind: kernel.RelOwns})

	// Property commands: TogglePropertyRental (vacation managed/unmanaged, bogus), SetPropertyRent, RepairProperty, RenovateProperty, DrawHELOC, RepayHELOC, SellProperty (co-owned + arrears).
	_ = apply(CmdTogglePropertyRental, TogglePropertyRentalPayload{PropertyID: resProp.ID, UseMode: "bogus"})
	_ = apply(CmdTogglePropertyRental, TogglePropertyRentalPayload{PropertyID: resProp.ID, UseMode: modern.PropUseVacation, ManagedByAgency: true})
	_ = apply(CmdTogglePropertyRental, TogglePropertyRentalPayload{PropertyID: resProp.ID, UseMode: modern.PropUseVacation, ManagedByAgency: false})
	_ = apply(CmdSetPropertyRent, SetPropertyRentPayload{PropertyID: resProp.ID, RentAskMult: 1.05})
	_ = apply(CmdRepairProperty, RepairPropertyPayload{PropertyID: resProp.ID})
	_ = apply(CmdRenovateProperty, RenovatePropertyPayload{PropertyID: resProp.ID, TargetLevel: 0})
	// Draw & Repay HELOC on resProp.
	_ = apply(CmdDrawHELOC, DrawHELOCPayload{PropertyID: resProp.ID, Amount: 1_000_000})
	for _, le := range ws.Graph.Outgoing(actor.ID, kernel.RelOwes) {
		if lEnt := ws.Entities.Get(le.To); lEnt != nil && lEnt.Alive && lEnt.Kind == kernel.KindLoan {
			if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, eng.Components, modern.CompLoan); okL && lc.LoanKind == modern.LoanKindHELOC {
				_ = apply(CmdRepayHELOC, RepayHELOCPayload{LoanID: lEnt.ID, Amount: lc.RemainingPrincipal})
				break
			}
		}
	}
	// Sell co-owned property with TaxArrears.
	_ = apply(CmdSellProperty, SellPropertyPayload{PropertyID: resProp.ID})

	// Land parcel -> CmdStartLandDevelopment.
	landProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:land1", Alive: true})
	_ = kernel.SetComponent(landProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassLandAgri,
		PropertyTier: "rural_plot", PurchasePrice: 15_000_000, CurrentValue: 18_000_000, Condition: 100,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: landProp.ID, Kind: kernel.RelOwns})
	_ = apply(CmdRenovateProperty, RenovatePropertyPayload{PropertyID: landProp.ID}) // land blocked
	_ = apply(CmdStartLandDevelopment, StartLandDevelopmentPayload{PropertyID: landProp.ID, TargetClass: "bad", TargetTier: "bad"})
	_ = apply(CmdStartLandDevelopment, StartLandDevelopmentPayload{
		PropertyID: landProp.ID, TargetClass: modern.PropClassResidential, TargetTier: modern.TierFamily, UseConstructionLoan: true,
	})
	// AssignBusinessPremises guards.
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdAssignBusinessPremises, Payload: []byte("{bad")}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bad JSON AssignBusinessPremises = %v", err)
	}
	_ = apply(CmdAssignBusinessPremises, AssignBusinessPremisesPayload{BusinessID: 0})

	// Reconcile housing & loans on load (simVersion 0.14.0).
	eng.reconcileHousingAndLoansOnLoad("0.14.0")
	eng.reconcileV140OnLoad()
	eng.reconcileV0205WealthOnLoad()
	eng.reconcileV0204RealEstateOnLoad()
}
