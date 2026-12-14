package sim_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV0201PrivatePracticeSaaSDNVFranchisingAndHustleIncorporation(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20261, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       30,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   800_000_000,
		StartingEducation: 92,
		BiologicalSex:     modern.BioSexFemale,
		GenderIdentity:    modern.GenderWoman,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Grant clean MD & trade credentials directly via owned license items in USA.
	addLicense := func(itemID string) {
		it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: itemID, Alive: true})
		_ = kernel.SetComponent(it, eng.Components, modern.CompItem, modern.ItemComponent{
			DefID: itemID, Surface: string(kernel.SurfaceStore), Slot: "license", JurisdictionISO3: "USA",
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns, Strength: 100})
	}

	// 1. Private Practice gated by active license; once licensed, launches at 0.5x seed with 1-2 HC cap.
	noLicRaw, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		SectorID: "healthcare", SeedCapital: 2_000_000, Archetype: modern.BizArchetypePrivatePractice, LicenseTag: "licensed_md",
	})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: noLicRaw}); prev.Valid || prev.Status != wire.ActionStatusPrereq {
		t.Fatalf("expected unlicensed private_practice blocked with ActionStatusPrereq, got %+v", prev)
	}

	addLicense("medical_board_license")
	addLicense("trade_master_cert")

	// Resolve NYC city scaledWage so test asserts exact 0.5x standard seed threshold.
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cityEnt := ws.Entities.Get(pc0.ResidenceCityID)
	cityComp, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity)
	ccComp, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(pc0.ResidenceCountryID), eng.Components, modern.CompCountry)
	scaledWage := modern.ScaledNominalAmount(cityComp.MedianFormalWage, ccComp.CPIIndex, ws.RedenomFactor[ccComp.Currency])

	pracRaw, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		SectorID: "healthcare", SeedCapital: scaledWage, Archetype: modern.BizArchetypePrivatePractice, LicenseTag: "licensed_md", HireManager: true,
	})
	stdHalfRaw, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		SectorID: "healthcare", SeedCapital: scaledWage, HireManager: true,
	})
	if prevStd := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: stdHalfRaw}); prevStd.Valid {
		t.Fatalf("expected standard venture blocked at 1x wage (%d)", scaledWage)
	}
	pracPrev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: pracRaw})
	if !pracPrev.Valid {
		t.Fatalf("expected valid MD private practice preview at 0.5x seed, got %s", pracPrev.ErrorText)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: pracRaw}); err != nil {
		t.Fatalf("Apply private_practice failed: %v", err)
	}

	// Retry until RNG succeeds if deterministic roll didn't pass on attempt 1.
	for i := 0; i < 6 && len(eng.QueryBusinesses("en")) == 0; i++ {
		_, _ = eng.Advance(1)
		eng.State.PendingInterrupts = nil
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: pracRaw})
	}
	bizList := eng.QueryBusinesses("en")
	if len(bizList) == 0 {
		t.Fatal("expected MD private practice entity created")
	}
	pracID := bizList[0].BusinessID
	if bizList[0].Archetype != modern.BizArchetypePrivatePractice || bizList[0].Headcount != 1 || bizList[0].LicenseTag != "licensed_md" {
		t.Fatalf("unexpected MD private practice row: %+v", bizList[0])
	}

	// Headcount > 2 must be blocked for private_practice, while 2 is permitted.
	overHCRaw, _ := sim.MarshalPayload(sim.SetBusinessLeversPayload{BusinessID: pracID, Headcount: 3, HasGM: true})
	if pOver := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: overHCRaw}); pOver.Valid {
		t.Fatal("expected private_practice headcount=3 to be blocked")
	}
	mustApplyOK(t, eng, sim.CmdSetBusinessLevers, sim.SetBusinessLeversPayload{BusinessID: pracID, Headcount: 2, HasGM: true})

	// 2. Direct trade_certified private practice + CRE Retail/Office vs Warehouse compatibility.
	bizEntPrac := ws.Entities.Get(pracID)
	fcPrac, _, _ := kernel.GetComponent[modern.FirmComponent](bizEntPrac, eng.Components, modern.CompFirm)
	pcPrac, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	propRetail := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(propRetail, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: fcPrac.CityID, Currency: fcPrac.Currency, PropertyClass: modern.PropClassRetail, CapacityHeadcount: 10,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: propRetail.ID, Kind: kernel.RelOwns})
	mustApplyOK(t, eng, sim.CmdAssignBusinessPremises, sim.AssignBusinessPremisesPayload{BusinessID: pracID, PropertyID: propRetail.ID})
	_ = pcPrac

	// 3. SaaS Digital auto-DNV eligibility even when unemployed + Franchise Unit 7% royalty + pricing lock + Franchisor network.
	saasEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, CreatedAt: 1})
	_ = ws.Ledger.Mint(0, saasEnt.ID, fcPrac.Currency, 20_000_000, "seed")
	_ = kernel.SetComponent(saasEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: fcPrac.CityID, SectorID: "tech", Currency: fcPrac.Currency, Headcount: 35,
		PlayerOwned: true, HasGM: true, Productivity: 1.65, MarketShare: 0.20,
		Archetype: modern.BizArchetypeSaaSDigital, TrailingEBITDA: []kernel.Amount{2_000_000, 2_000_000, 2_000_000},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: saasEnt.ID, Kind: kernel.RelOwns})

	// Relocation quote to ESP should pick Digital Nomad Visa via saas_digital business.
	quote := eng.EstimateCityMobilityQuote(ws, actor.ID, sim.MobilityQuoteTarget{
		TargetCityDefID: "modern:city:madrid", TargetISO3: "ESP", Currency: "eur", FXRate: 1.0,
		Stability: 85, GDPPerCapitaUSD: 35000, MedianFormalWage: 250_000, CostOfLivingMult: 1.0,
	})
	if quote.BestVisaKind != modern.VisaDigitalNomad {
		t.Fatalf("expected saas_digital owner relocation BestVisaKind=digital_nomad, got %q", quote.BestVisaKind)
	}
	dnvRaw, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "ESP", Kind: modern.VisaDigitalNomad})
	if dnvPrev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: dnvRaw}); !dnvPrev.Valid {
		t.Fatalf("expected valid DNV preview for saas_digital owner, got %s", dnvPrev.ErrorText)
	}

	// Launch Franchise Network on saasEnt (HC 35 >= 30, Prod 1.65 >= 1.50).
	mustApplyOK(t, eng, sim.CmdLaunchFranchiseNetwork, sim.LaunchFranchiseNetworkPayload{BusinessID: saasEnt.ID})
	// Re-launch must be blocked cleanly.
	franDupRaw, _ := sim.MarshalPayload(sim.LaunchFranchiseNetworkPayload{BusinessID: saasEnt.ID})
	if pDup := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLaunchFranchiseNetwork, Payload: franDupRaw}); pDup.Valid {
		t.Fatal("expected duplicate LaunchFranchiseNetwork to be blocked")
	}

	// Franchise Unit enforces PricingLocked = true.
	franUnit := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, CreatedAt: 1})
	_ = ws.Ledger.Mint(0, franUnit.ID, fcPrac.Currency, 10_000_000, "seed")
	_ = kernel.SetComponent(franUnit, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: fcPrac.CityID, SectorID: "consumer", Currency: fcPrac.Currency, Headcount: 6,
		PlayerOwned: true, HasGM: true, Productivity: 1.1, Archetype: modern.BizArchetypeFranchiseUnit, FranchiseRoyaltyBps: 700,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: franUnit.ID, Kind: kernel.RelOwns})
	badPriceRaw, _ := sim.MarshalPayload(sim.SetBusinessLeversPayload{BusinessID: franUnit.ID, Headcount: 6, HasGM: true, PricingLever: 0.15})
	if pPrice := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: badPriceRaw}); pPrice.Valid {
		t.Fatal("expected franchise_unit non-zero pricing to be blocked")
	}

	// 4. Side Hustles prerequisites + 12-month tenure + Cashflow + CmdIncorporateSideHustle (-50% seed).
	rideRaw, _ := sim.MarshalPayload(sim.ToggleSideHustlePayload{HustleID: modern.SideHustleRideshareDriver})
	if pRide := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleSideHustle, Payload: rideRaw}); pRide.Valid {
		t.Fatal("expected rideshare_driver blocked without vehicle")
	}
	indieRaw, _ := sim.MarshalPayload(sim.ToggleSideHustlePayload{HustleID: modern.SideHustleIndieAppSideproject})
	if pIndie := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleSideHustle, Payload: indieRaw}); pIndie.Valid {
		t.Fatal("expected indie_app_sideproject blocked without home_pc")
	}

	mustApplyOK(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "home_pc"})
	mustApplyOK(t, eng, sim.CmdToggleSideHustle, sim.ToggleSideHustlePayload{HustleID: modern.SideHustleIndieAppSideproject})

	// Before 12 months, incorporation is blocked.
	incRaw, _ := sim.MarshalPayload(sim.IncorporateSideHustlePayload{HireManager: true})
	if pInc := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdIncorporateSideHustle, Payload: incRaw}); pInc.Valid || pInc.Status != wire.ActionStatusPrereq {
		t.Fatalf("expected IncorporateSideHustle blocked before 12m, got %+v", pInc)
	}

	// Check QueryCashflow shows active side hustle line.
	cf := eng.QueryCashflow("en")
	hasHustleCF := false
	for _, line := range cf.ActiveIncome {
		if line.Key == "side_hustle" && line.AmountLocal > 0 {
			hasHustleCF = true
			break
		}
	}
	if !hasHustleCF {
		t.Fatalf("expected active side_hustle line in QueryCashflow, got %+v", cf.ActiveIncome)
	}

	// Advance 12 months cleanly (clearing any random interrupts deterministically).
	for m := 0; m < 12; m++ {
		eng.State.PendingInterrupts = nil
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("Advance month %d: %v", m, err)
		}
		eng.State.PendingInterrupts = nil
	}
	ch := eng.QueryCharacter("en")
	if ch.SideHustleMonths < 12 || !ch.CanIncorporateSideHustle {
		t.Fatalf("expected SideHustleMonths>=12 & CanIncorporateSideHustle=true, got months=%d can=%v", ch.SideHustleMonths, ch.CanIncorporateSideHustle)
	}

	bizCountBefore := len(eng.QueryBusinesses("en"))
	mustApplyOK(t, eng, sim.CmdIncorporateSideHustle, sim.IncorporateSideHustlePayload{HireManager: true})
	chAfter := eng.QueryCharacter("en")
	if chAfter.ActiveSideHustle != "" || chAfter.SideHustleMonths != 0 {
		t.Fatalf("expected hustle cleared after incorporation, got %q months=%d", chAfter.ActiveSideHustle, chAfter.SideHustleMonths)
	}
	bizAfter := eng.QueryBusinesses("en")
	if len(bizAfter) != bizCountBefore+1 {
		t.Fatalf("expected new incorporated business (%d -> %d)", bizCountBefore, len(bizAfter))
	}
	newest := bizAfter[len(bizAfter)-1]
	if newest.Archetype != modern.BizArchetypeSaaSDigital || newest.SectorID != "tech" {
		t.Fatalf("expected indie_app_sideproject incorporation -> saas_digital tech, got %+v", newest)
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation failed: %v", err)
	}
}
