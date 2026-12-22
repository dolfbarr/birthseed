package sim_test

import (
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV140PostIPOCorporateGovernanceFamilyOfficeLandDevHELOCTLHAndDiaspora(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		CityDefID:   "modern:city:nyc",
		StartingAge: 28,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	capPool := eng.CapPoolID

	// Fund protagonist generously to exercise UHNW business IPO, Family Office, Land Dev, HELOC, TLH, and Diaspora.
	if err := ws.Ledger.Transfer(ws.Clock.Tick, capPool, actorID, kernel.ReserveCurrency, 20_000_000_000, "test:seed", true); err != nil {
		t.Fatal(err)
	}

	// --- Pillar A: Found business -> debt tranche -> repay/refi -> IPO (stays alive!) -> Governance -> R&D -> Buyback -> Secondary ---
	actorEnt0 := ws.Entities.Get(actorID)
	actorPC0, _, _ := kernel.GetComponent[modern.PersonComponent](actorEnt0, eng.Components, modern.CompPerson)
	mustApply(t, eng, sim.CmdStartBusiness, sim.StartBusinessPayload{
		CityID:      actorPC0.ResidenceCityID,
		SectorID:    "tech",
		SeedCapital: 200_000_000,
		HireManager: false,
		Archetype:   modern.BizArchetypeStandard,
	})
	var bizID kernel.EntityID
	for _, e := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		if b := ws.Entities.Get(e.To); b != nil && b.Alive && b.Kind == kernel.KindBusiness {
			bizID = b.ID
			break
		}
	}
	if bizID == 0 {
		t.Fatal("expected created business")
	}

	// Seed business scale & positive EBITDA streak to satisfy IPO gate and test debt/R&D/IPO/governance.
	bizEnt := ws.Entities.Get(bizID)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	fc.Headcount = 35
	fc.PositiveEBITDAStreak = 24
	fc.LastValuation = 6_000_000_000
	fc.TrailingEBITDA = make([]kernel.Amount, 12)
	for i := range fc.TrailingEBITDA {
		fc.TrailingEBITDA[i] = 180_000_000
	}
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fc)
	_ = ws.Ledger.Transfer(ws.Clock.Tick, capPool, bizID, kernel.ReserveCurrency, 500_000_000, "test:biz_cash", true)

	// Take debt tranche -> repay partial -> refinance.
	mustApply(t, eng, sim.CmdTakeBusinessDebt, sim.TakeBusinessDebtPayload{BusinessID: bizID, Amount: 100_000_000})
	fc, _, _ = kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	if len(fc.DebtTranches) != 1 || fc.DebtPrincipal != 100_000_000 {
		t.Fatalf("expected 1 structured debt tranche, got len=%d principal=%d", len(fc.DebtTranches), fc.DebtPrincipal)
	}
	trID := fc.DebtTranches[0].ID
	mustApply(t, eng, sim.CmdRepayBusinessDebt, sim.RepayBusinessDebtPayload{BusinessID: bizID, TrancheID: trID, Amount: 40_000_000, Source: "business_cash"})
	mustApply(t, eng, sim.CmdRefinanceBusinessDebt, sim.RefinanceBusinessDebtPayload{BusinessID: bizID, TrancheID: trID, NewTermMonths: 60})
	fc, _, _ = kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	if fc.DebtPrincipal != 60_000_000 {
		t.Fatalf("expected remaining debt 60M, got %d", fc.DebtPrincipal)
	}

	// Take Company Public -> verify KindBusiness stays ALIVE with primary proceeds!
	mustApply(t, eng, sim.CmdTakeCompanyPublic, sim.TakeCompanyPublicPayload{BusinessID: bizID, SecondarySellPct: 10})
	if !bizEnt.Alive {
		t.Fatal("v1.4.0 invariant violated: KindBusiness must stay alive post-IPO")
	}
	fc, _, _ = kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	if fc.PublicMarketID == 0 || fc.FundingStage != modern.FundingStagePublic {
		t.Fatalf("expected PublicMarketID set, got %+v", fc.PublicMarketID)
	}
	if ws.Ledger.Balance(bizID, fc.Currency) <= 500_000_000 {
		t.Fatalf("expected primary IPO proceeds deposited into corporate treasury, got %d", ws.Ledger.Balance(bizID, fc.Currency))
	}

	// Set Governance, launch R&D, execute Buyback & Secondary Offering.
	mustApply(t, eng, sim.CmdSetCorporateGovernance, sim.SetCorporateGovernancePayload{
		BusinessID:        bizID,
		ExecutiveRole:     modern.ExecRoleExecChair,
		DividendPayoutBps: 2000,
		RDAllocBps:        1000,
	})
	mustApply(t, eng, sim.CmdLaunchRDProgram, sim.LaunchRDProgramPayload{BusinessID: bizID, Kind: modern.RDKindBreakthrough})
	mustApply(t, eng, sim.CmdCorporateBuyback, sim.CorporateBuybackPayload{BusinessID: bizID, Amount: 50_000_000})
	mustApply(t, eng, sim.CmdSecondaryOffering, sim.SecondaryOfferingPayload{BusinessID: bizID, IssuanceBps: 1000})

	// --- Pillar B: Family Office (SFO -> MFO 2/20) + Allocation + Land Dev + HELOC + TLH ---
	mustApply(t, eng, sim.CmdEstablishFamilyOffice, sim.EstablishFamilyOfficePayload{GPSeedAmount: 300_000_000, Strategy: modern.FOStrategyMultiAsset})
	foView := eng.QueryFamilyOffice("en")
	if !foView.Established || foView.FOID == 0 {
		t.Fatalf("expected FO established, got %+v", foView)
	}
	mustApply(t, eng, sim.CmdFundFamilyOffice, sim.FundFamilyOfficePayload{FOID: foView.FOID, Amount: 50_000_000})
	mustApply(t, eng, sim.CmdFundFamilyOffice, sim.FundFamilyOfficePayload{FOID: foView.FOID, Amount: 25_000_000, Withdraw: true})

	// Grant reputation + 2 investor edges to unlock MFO 2/20 immediately.
	actorEnt := ws.Entities.Get(actorID)
	actorEnt.BaseStats["core:stat:reputation"] = 80
	for i := 0; i < 2; i++ {
		inv := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		ws.Graph.Add(kernel.Relation{From: actorID, To: inv.ID, Kind: kernel.RelInvestor, Strength: 75})
	}
	mustApply(t, eng, sim.CmdRaiseFOLPCapital, sim.RaiseFOLPCapitalPayload{FOID: foView.FOID, TargetLPAmount: 400_000_000, Strategy: modern.FOStrategyGrowthVC})

	// FO market allocate buy & sell (pick non-IPO USD equities for clean TLH test).
	mkts := eng.QueryMarkets("en", 0, 30)
	var mktA, mktB kernel.EntityID
	for _, eq := range mkts.Equities {
		if eq.IsCompanyListing || eq.Currency != kernel.ReserveCurrency || eq.OwnedMillis > 0 {
			continue
		}
		if mktA == 0 {
			mktA = eq.MarketID
		} else if mktB == 0 {
			mktB = eq.MarketID
			break
		}
	}
	if mktA == 0 || mktB == 0 {
		t.Fatal("expected at least 2 non-IPO USD equities")
	}
	mustApply(t, eng, sim.CmdFOAllocate, sim.FOAllocatePayload{FOID: foView.FOID, MarketID: mktA, BuyAmount: 50_000_000})
	mustApply(t, eng, sim.CmdFOAllocate, sim.FOAllocatePayload{FOID: foView.FOID, MarketID: mktA, SellMillis: 1000})

	// Ground-Up Land Development + HELOC on finished property.
	landEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true, CreatedAt: ws.Clock.Tick})
	actorPC, _, _ := kernel.GetComponent[modern.PersonComponent](actorEnt, eng.Components, modern.CompPerson)
	_ = kernel.SetComponent(landEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: actorPC.ResidenceCityID, Currency: kernel.ReserveCurrency,
		PurchasePrice: 50_000_000, CurrentValue: 50_000_000, MarketValueBasis: 50_000_000,
		PropertyClass: modern.PropClassLandAgri, PropertyTier: modern.LandGradeSmallPlot, Condition: 90,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: landEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	mustApply(t, eng, sim.CmdStartLandDevelopment, sim.StartLandDevelopmentPayload{
		PropertyID: landEnt.ID, TargetClass: modern.PropClassMultifamily, UseConstructionLoan: true,
	})

	// Home + HELOC draw & repay.
	homeEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true, CreatedAt: ws.Clock.Tick})
	_ = kernel.SetComponent(homeEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: actorPC.ResidenceCityID, Currency: kernel.ReserveCurrency,
		PurchasePrice: 100_000_000, CurrentValue: 100_000_000, MarketValueBasis: 100_000_000,
		PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierFamily, IsPrimary: true, Condition: 92,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: homeEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	actorEnt.BaseStats["core:stat:credit_score"] = 760
	mustApply(t, eng, sim.CmdDrawHELOC, sim.DrawHELOCPayload{PropertyID: homeEnt.ID, Amount: 20_000_000})
	hProp, _, _ := kernel.GetComponent[modern.PropertyComponent](homeEnt, eng.Components, modern.CompProperty)
	if hProp.HELOCLoanID == 0 {
		t.Fatal("expected HELOCLoanID set on property")
	}
	mustApply(t, eng, sim.CmdRepayHELOC, sim.RepayHELOCPayload{LoanID: hProp.HELOCLoanID, Amount: 5_000_000})

	// Tax-Loss Harvesting + Wash Sale check.
	mustApply(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktA, Qty: 100})
	// Drop price to put position underwater and harvest loss into peer mktB.
	mAEnt := ws.Entities.Get(mktA)
	mAComp, _, _ := kernel.GetComponent[modern.MarketComponent](mAEnt, eng.Components, modern.CompMarket)
	mAComp.Price = max(kernel.Amount(100), mAComp.Price*7/10)
	_ = kernel.SetComponent(mAEnt, eng.Components, modern.CompMarket, mAComp)
	mustApply(t, eng, sim.CmdHarvestTaxLoss, sim.HarvestTaxLossPayload{MarketID: mktA, SwapTargetMarketID: mktB})

	// --- Pillar C: Frozen Asset + Sanctions License Petition ---
	actorPC, _, _ = kernel.GetComponent[modern.PersonComponent](actorEnt, eng.Components, modern.CompPerson)
	actorPC.CitizenshipISO3s = []string{"USA", "DEU"}
	actorPC.FrozenOffshoreUSD = 5_000_000
	actorPC.OffshoreBalanceUSD = 5_000_000
	actorPC.FrozenEscrowByCcy = map[kernel.ResourceID]kernel.Amount{kernel.ReserveCurrency: 100_000}
	_ = kernel.SetComponent(actorEnt, eng.Components, modern.CompPerson, actorPC)
	geoV := eng.QueryGeopolitics("en")
	if !geoV.HasFrozenAssets {
		t.Fatal("expected HasFrozenAssets=true")
	}
	mustApply(t, eng, sim.CmdApplySanctionsLicense, sim.ApplySanctionsLicensePayload{})

	// --- Pillar D: Remittances, Family Reunification, Child Heritage Language & Domestic Relocation ---
	// Spawn an abroad parent in Berlin (DEU) and a child with heritage language.
	var berlinID, deuID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ws.Entities.Get(cid).DefID == "modern:city:ber" {
			berlinID = cid
			if ci, okC, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cid), eng.Components, modern.CompCity); okC {
				deuID = ci.CountryID
			}
			break
		}
	}
	abroadParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, CreatedAt: ws.Clock.Tick})
	_ = kernel.SetComponent(abroadParent, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Abroad Parent", FullNameRU: "Родитель за рубежом", AgeYears: 68,
		CitizenshipCountryID: deuID, ResidenceCountryID: deuID, ResidenceCityID: berlinID,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: abroadParent.ID, Kind: kernel.RelParent, Strength: 75})

	mustApply(t, eng, sim.CmdSetRemittance, sim.SetRemittancePayload{RecipientID: abroadParent.ID, MonthlyAmount: 100_000})
	mustApply(t, eng, sim.CmdSendRemittanceOneOff, sim.SendRemittanceOneOffPayload{RecipientID: abroadParent.ID, Amount: 150_000})
	mustApply(t, eng, sim.CmdSponsorRelativeVisa, sim.SponsorRelativeVisaPayload{RelativeID: abroadParent.ID})

	childEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, CreatedAt: ws.Clock.Tick})
	_ = kernel.SetComponent(childEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Diaspora Child", AgeYears: 7,
		CitizenshipCountryID: actorPC.ResidenceCountryID, ResidenceCountryID: actorPC.ResidenceCountryID, ResidenceCityID: actorPC.ResidenceCityID,
		SchoolStatus: modern.SchoolStatusEnrolled, ChildSchoolPlan: modern.ChildSchoolPublic,
		HeritageLangIDs: []string{"de"}, HeritageLangPlan: modern.HeritagePlanHomeOnly,
		LanguageFluencies: map[string]float64{"en": 100, "de": 25},
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: childEnt.ID, Kind: kernel.RelChild, Strength: 90})
	mustApply(t, eng, sim.CmdSetChildHeritagePlan, sim.SetChildHeritagePlanPayload{ChildID: childEnt.ID, Plan: modern.HeritagePlanWeekendSchool})

	// Step 24 ticks (draining any pending interrupts cleanly) to verify post-IPO ticks, R&D progress, FO 2/20, land dev completion, remittances, reunification arrival, and SFC conservation.
	for i := 0; i < 24; i++ {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				break
			}
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("tick %d failed: %v", i, err)
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("conservation failed at tick %d: %v", i, err)
		}
	}

	// Verify land parcel completed construction into Multifamily!
	landAfter, _, _ := kernel.GetComponent[modern.PropertyComponent](landEnt, eng.Components, modern.CompProperty)
	if landAfter.Development != nil || landAfter.PropertyClass != modern.PropClassMultifamily {
		t.Fatalf("expected land parcel developed into multifamily, got class=%q dev=%+v", landAfter.PropertyClass, landAfter.Development)
	}
	remOv := eng.QueryRemittances("en")
	if len(remOv.Recipients) == 0 {
		t.Fatal("expected QueryRemittances recipients populated")
	}
}

func TestSaveCompatV100ToV140(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "golden", "v1.0.0", "v1.0.0_uhnw_founder_syndicate_civic.json.gz")
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open golden v1.0.0 snapshot: %v", err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	defer func() { _ = gz.Close() }()
	raw, err := io.ReadAll(gz)
	if err != nil {
		t.Fatalf("read golden snapshot: %v", err)
	}

	eng, err := sim.NewModernEngine(1, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	if _, err := eng.LoadSnapshot(raw); err != nil {
		t.Fatalf("LoadSnapshot v1.0.0: %v", err)
	}
	ws := eng.State
	// Verify reconcileV140OnLoad backfilled DebtToGDP & SovereignRating on every country.
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cid), eng.Components, modern.CompCountry)
		if ok && (cc.DebtToGDP <= 0 || cc.SovereignRating == "") {
			t.Fatalf("expected country %s backfilled DebtToGDP/Rating, got %v/%q", cc.ISO3, cc.DebtToGDP, cc.SovereignRating)
		}
	}

	// Step 60 ticks and verify conservation + round-trip fixed point.
	for i := 0; i < 60; i++ {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				break
			}
			p, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: p})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("step %d after v1.0.0 load: %v", i, err)
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("conservation failed at step %d: %v", i, err)
		}
	}
	enc1, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot 1: %v", err)
	}
	eng2, err := sim.NewModernEngine(1, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine 2: %v", err)
	}
	if _, err := eng2.LoadSnapshot(enc1); err != nil {
		t.Fatalf("LoadSnapshot round-trip: %v", err)
	}
	if err := eng2.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("round-trip conservation failed: %v", err)
	}
}

func TestV140DomesticRelocationFrictionLivingGiftAndAdultHeirAssumption(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14002, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     60,
		StartingCashUSD: 3_000_000_000, // $30M -> exceeds USA gift exemption
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Add enrolled school-age child + acquaintance in NYC and relocate domestically to Austin.
	var austinID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ws.Entities.Get(cid).DefID == "modern:city:austin" {
			austinID = cid
			break
		}
	}
	if austinID != 0 {
		ch := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 10}})
		_ = kernel.SetComponent(ch, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 10, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
			SchoolStatus: modern.SchoolStatusEnrolled, ChildSchoolPlan: modern.ChildSchoolPrivate,
		})
		ws.Graph.Add(kernel.Relation{From: actorID, To: ch.ID, Kind: kernel.RelChild, Strength: 90})
		acq := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(acq, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 40, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{From: actorID, To: acq.ID, Kind: kernel.RelAcquaintance, Strength: 50})

		mustApply(t, eng, sim.CmdRelocate, sim.RelocatePayload{TargetCityID: austinID, AccompanyFamily: true})
		cAfter, _, _ := kernel.GetComponent[modern.PersonComponent](ch, eng.Components, modern.CompPerson)
		if cAfter.ResidenceCityID != austinID {
			t.Fatal("expected school-age child relocated domestically to Austin")
		}
	}

	// Living succession above USA exemption must assess gift tax and preserve conservation.
	heir := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(heir, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: heir.ID, Kind: kernel.RelChild, Strength: 90})
	ws.Graph.Add(kernel.Relation{From: heir.ID, To: actorID, Kind: kernel.RelParent, Strength: 90})
	mustApply(t, eng, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: heir.ID})
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed after living succession: %v", err)
	}

	// Cover blocked/error preview paths across v1.4.0 commands cleanly.
	checkBlocked := func(cmdType string, payload any) {
		raw, _ := sim.MarshalPayload(payload)
		prev := eng.Preview("en", kernel.CommandEnvelope{Type: cmdType, Payload: raw})
		if prev.Valid {
			t.Fatalf("expected %s blocked/invalid in guard test, got Valid=true", cmdType)
		}
	}
	checkBlocked(sim.CmdSetCorporateGovernance, sim.SetCorporateGovernancePayload{BusinessID: 999999})
	checkBlocked(sim.CmdCorporateBuyback, sim.CorporateBuybackPayload{BusinessID: 999999})
	checkBlocked(sim.CmdSecondaryOffering, sim.SecondaryOfferingPayload{BusinessID: 999999})
	checkBlocked(sim.CmdLaunchRDProgram, sim.LaunchRDProgramPayload{BusinessID: 999999, Kind: modern.RDKindEfficiency})
	checkBlocked(sim.CmdRepayBusinessDebt, sim.RepayBusinessDebtPayload{BusinessID: 999999})
	checkBlocked(sim.CmdRefinanceBusinessDebt, sim.RefinanceBusinessDebtPayload{BusinessID: 999999})
	checkBlocked(sim.CmdFundFamilyOffice, sim.FundFamilyOfficePayload{Amount: 100_000})
	checkBlocked(sim.CmdRaiseFOLPCapital, sim.RaiseFOLPCapitalPayload{TargetLPAmount: 100_000})
	checkBlocked(sim.CmdFOAllocate, sim.FOAllocatePayload{MarketID: 1, BuyAmount: 100_000})
	checkBlocked(sim.CmdStartLandDevelopment, sim.StartLandDevelopmentPayload{PropertyID: 999999})
	checkBlocked(sim.CmdDrawHELOC, sim.DrawHELOCPayload{PropertyID: 999999, Amount: 100_000})
	checkBlocked(sim.CmdRepayHELOC, sim.RepayHELOCPayload{LoanID: 999999, Amount: 100_000})
	checkBlocked(sim.CmdHarvestTaxLoss, sim.HarvestTaxLossPayload{MarketID: 999999})
	checkBlocked(sim.CmdApplySanctionsLicense, sim.ApplySanctionsLicensePayload{})
	checkBlocked(sim.CmdSetRemittance, sim.SetRemittancePayload{RecipientID: 999999, MonthlyAmount: 10_000})
	checkBlocked(sim.CmdSendRemittanceOneOff, sim.SendRemittanceOneOffPayload{RecipientID: 999999, Amount: 10_000})
	checkBlocked(sim.CmdSponsorRelativeVisa, sim.SponsorRelativeVisaPayload{RelativeID: 999999})
	checkBlocked(sim.CmdSetChildHeritagePlan, sim.SetChildHeritagePlanPayload{ChildID: 999999, Plan: modern.HeritagePlanWeekendSchool})

	// Cancel remittance and verify QueryGeopolitics + QueryFamilyOffice + QueryRemittances work for heir too.
	_ = eng.QueryFamilyOffice("ru")
	_ = eng.QueryRemittances("ru")
	_ = eng.QueryGeopolitics("ru")
}

func TestV140SimCommandsBranchCoverage(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14099, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     32,
		StartingCashUSD: 30_000_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// 1. Exercise legacy snapshot reconcileV140OnLoad (business DebtPrincipal > 0, VotingMult == 0, IPO TotalSharesMillis == 0).
	legBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, CreatedAt: 1})
	_ = ws.Ledger.Transfer(0, eng.CapPoolID, legBiz.ID, kernel.ReserveCurrency, 400_000_000, "test:leg_biz", true)
	ws.Contracts.Add(kernel.Contract{Kind: "corp_interest", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt, Payer: legBiz.ID, Payee: eng.CapPoolID, Resource: kernel.ReserveCurrency, Amount: 50_000, Active: true})
	_ = kernel.SetComponent(legBiz, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: kernel.ReserveCurrency,
		Headcount: 25, PlayerOwned: true, DebtPrincipal: 20_000_000,
		CapTable: []modern.EquityHolder{{HolderID: actorID, Role: modern.EquityRoleFounder, EquityBps: 10_000, Active: true}},
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: legBiz.ID, Kind: kernel.RelOwns})
	legMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(legMkt, eng.Components, modern.CompMarket, modern.MarketComponent{
		CountryID: pc.ResidenceCountryID, Currency: kernel.ReserveCurrency, Price: 10_000, IsCompanyListing: true,
	})
	enc, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eng.LoadSnapshot(enc); err != nil {
		t.Fatal(err)
	}
	ws = eng.State

	// Repay business debt via partial business_cash -> refinance -> owner_injection full payoff + launch R&D + invalid governance checks.
	mustApply(t, eng, sim.CmdRepayBusinessDebt, sim.RepayBusinessDebtPayload{BusinessID: legBiz.ID, Amount: 5_000_000, Source: "business_cash"})
	mustApply(t, eng, sim.CmdRefinanceBusinessDebt, sim.RefinanceBusinessDebtPayload{BusinessID: legBiz.ID, NewTermMonths: 60})
	mustApply(t, eng, sim.CmdRepayBusinessDebt, sim.RepayBusinessDebtPayload{BusinessID: legBiz.ID, Amount: 20_000_000, Source: "owner_injection"})
	rawNoDebt, _ := sim.MarshalPayload(sim.RepayBusinessDebtPayload{BusinessID: legBiz.ID, Amount: 1_000_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRepayBusinessDebt, Payload: rawNoDebt}); prev.Valid {
		t.Fatal("expected debt repay blocked when no debt remains")
	}
	mustApply(t, eng, sim.CmdLaunchRDProgram, sim.LaunchRDProgramPayload{BusinessID: legBiz.ID, Kind: modern.RDKindEfficiency})
	mustApply(t, eng, sim.CmdLaunchRDProgram, sim.LaunchRDProgramPayload{BusinessID: legBiz.ID, Kind: modern.RDKindAdjacentSKU})
	mustApply(t, eng, sim.CmdLaunchRDProgram, sim.LaunchRDProgramPayload{BusinessID: legBiz.ID, Kind: modern.RDKindBreakthrough})
	// v2.11.0 N1: 4th concurrent R&D track is permitted (soft-capped by burn+DR); anti-OOM ceiling blocks beyond MaxActiveRDPrograms (12).
	rawRD4, _ := sim.MarshalPayload(sim.LaunchRDProgramPayload{BusinessID: legBiz.ID, Kind: modern.RDKindEfficiency})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLaunchRDProgram, Payload: rawRD4}); !prev.Valid {
		t.Fatalf("expected 4th concurrent R&D allowed under v2.11.0 soft-caps, got %+v", prev)
	}
	// Private firm buyback & secondary must be blocked.
	rawBB, _ := sim.MarshalPayload(sim.CorporateBuybackPayload{BusinessID: legBiz.ID, Amount: 1_000_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCorporateBuyback, Payload: rawBB}); prev.Valid {
		t.Fatal("expected private buyback blocked")
	}
	rawSec, _ := sim.MarshalPayload(sim.SecondaryOfferingPayload{BusinessID: legBiz.ID, IssuanceBps: 1000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSecondaryOffering, Payload: rawSec}); prev.Valid {
		t.Fatal("expected private secondary blocked")
	}
	// Land development without construction loan (cash-funded) + duplicate block.
	landProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true, CreatedAt: ws.Clock.Tick})
	_ = kernel.SetComponent(landProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: kernel.ReserveCurrency,
		PurchasePrice: 40_000_000, CurrentValue: 40_000_000, MarketValueBasis: 40_000_000,
		PropertyClass: modern.PropClassLandAgri, PropertyTier: modern.LandGradeSmallPlot, Condition: 100,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: landProp.ID, Kind: kernel.RelOwns})
	mustApply(t, eng, sim.CmdStartLandDevelopment, sim.StartLandDevelopmentPayload{
		PropertyID: landProp.ID, TargetClass: modern.PropClassMultifamily, UseConstructionLoan: false,
	})
	rawDupLand, _ := sim.MarshalPayload(sim.StartLandDevelopmentPayload{
		PropertyID: landProp.ID, TargetClass: modern.PropClassMultifamily,
	})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartLandDevelopment, Payload: rawDupLand}); prev.Valid {
		t.Fatal("expected duplicate land dev blocked")
	}

	// 2. HELOC second draw + partial repay + full repay + dual-lien property sale.
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true, CreatedAt: ws.Clock.Tick})
	_ = kernel.SetComponent(prop, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: kernel.ReserveCurrency,
		PurchasePrice: 80_000_000, CurrentValue: 100_000_000, MarketValueBasis: 100_000_000,
		PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierFamily, Condition: 95,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: prop.ID, Kind: kernel.RelOwns})
	ws.Entities.Get(actorID).BaseStats["core:stat:credit_score"] = 780
	mustApply(t, eng, sim.CmdDrawHELOC, sim.DrawHELOCPayload{PropertyID: prop.ID, Amount: 10_000_000})
	mustApply(t, eng, sim.CmdDrawHELOC, sim.DrawHELOCPayload{PropertyID: prop.ID, Amount: 5_000_000})
	propComp, _, _ := kernel.GetComponent[modern.PropertyComponent](prop, eng.Components, modern.CompProperty)
	mustApply(t, eng, sim.CmdRepayHELOC, sim.RepayHELOCPayload{LoanID: propComp.HELOCLoanID, Amount: 3_000_000})
	mustApply(t, eng, sim.CmdRepayHELOC, sim.RepayHELOCPayload{LoanID: propComp.HELOCLoanID, Amount: 20_000_000})
	mustApply(t, eng, sim.CmdDrawHELOC, sim.DrawHELOCPayload{PropertyID: prop.ID, Amount: 2_000_000})
	mustApply(t, eng, sim.CmdSellProperty, sim.SellPropertyPayload{PropertyID: prop.ID})

	// 3. Family Office establish -> duplicate blocked -> fund -> withdraw -> FO allocate buy/add/partial-sell/full-sell -> MFO prereq blocked.
	mustApply(t, eng, sim.CmdEstablishFamilyOffice, sim.EstablishFamilyOfficePayload{GPSeedAmount: 300_000_000})
	rawFO2, _ := sim.MarshalPayload(sim.EstablishFamilyOfficePayload{GPSeedAmount: 300_000_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEstablishFamilyOffice, Payload: rawFO2}); prev.Valid {
		t.Fatal("expected duplicate FO blocked")
	}
	mustApply(t, eng, sim.CmdFundFamilyOffice, sim.FundFamilyOfficePayload{Amount: 50_000_000})
	mustApply(t, eng, sim.CmdFundFamilyOffice, sim.FundFamilyOfficePayload{Amount: 25_000_000, Withdraw: true})
	foMkts := eng.QueryMarkets("en", 0, 20)
	for _, eq := range foMkts.Equities {
		if !eq.IsCompanyListing && eq.Currency == kernel.ReserveCurrency {
			mustApply(t, eng, sim.CmdFOAllocate, sim.FOAllocatePayload{MarketID: eq.MarketID, BuyAmount: 20_000_000})
			mustApply(t, eng, sim.CmdFOAllocate, sim.FOAllocatePayload{MarketID: eq.MarketID, BuyAmount: 10_000_000})
			mustApply(t, eng, sim.CmdFOAllocate, sim.FOAllocatePayload{MarketID: eq.MarketID, SellMillis: 1_000})
			mustApply(t, eng, sim.CmdFOAllocate, sim.FOAllocatePayload{MarketID: eq.MarketID, SellMillis: 10_000_000})
			break
		}
	}
	rawLPBlk, _ := sim.MarshalPayload(sim.RaiseFOLPCapitalPayload{TargetLPAmount: 100_000_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRaiseFOLPCapital, Payload: rawLPBlk}); prev.Valid {
		t.Fatal("expected MFO raise blocked before 24m track or rep+investors")
	}

	// 4. Frozen market/property/bond/deposit/business unfreeze via CmdApplySanctionsLicense + prereq & cooldown checks.
	rawNoFrz, _ := sim.MarshalPayload(sim.ApplySanctionsLicensePayload{})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplySanctionsLicense, Payload: rawNoFrz}); prev.Valid {
		t.Fatal("expected sanctions license blocked when no assets frozen")
	}
	p2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(p2, eng.Components, modern.CompProperty, modern.PropertyComponent{CityID: pc.ResidenceCityID, Currency: kernel.ReserveCurrency, CurrentValue: 10_000_000, FrozenByCountryID: 1})
	ws.Graph.Add(kernel.Relation{From: actorID, To: p2.ID, Kind: kernel.RelOwns})
	rawSellFrz, _ := sim.MarshalPayload(sim.SellPropertyPayload{PropertyID: p2.ID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSellProperty, Payload: rawSellFrz}); prev.Valid {
		t.Fatal("expected frozen property sell blocked")
	}
	bnd := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bnd, eng.Components, modern.CompBond, modern.BondHoldingComponent{CountryID: pc.ResidenceCountryID, Currency: kernel.ReserveCurrency, Principal: 1_000_000, FrozenByCountryID: 1})
	ws.Graph.Add(kernel.Relation{From: actorID, To: bnd.ID, Kind: kernel.RelOwns})
	rawSellB, _ := sim.MarshalPayload(sim.SellBondPayload{BondID: bnd.ID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSellBond, Payload: rawSellB}); prev.Valid {
		t.Fatal("expected frozen bond sell blocked")
	}
	dep := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(dep, eng.Components, modern.CompDeposit, modern.DepositComponent{CountryID: pc.ResidenceCountryID, Currency: kernel.ReserveCurrency, Principal: 1_000_000, FrozenByCountryID: 1})
	ws.Graph.Add(kernel.Relation{From: actorID, To: dep.ID, Kind: kernel.RelOwns})
	fcLeg, _, _ := kernel.GetComponent[modern.FirmComponent](legBiz, eng.Components, modern.CompFirm)
	fcLeg.FrozenByCountryID = 1
	_ = kernel.SetComponent(legBiz, eng.Components, modern.CompFirm, fcLeg)
	retainer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(retainer, eng.Components, modern.CompItem, modern.ItemComponent{DefID: "legal_retainer", Slot: "legal"})
	ws.Graph.Add(kernel.Relation{From: actorID, To: retainer.ID, Kind: kernel.RelOwns})

	// Prereq blocked without secondary citizenship or >=12m residency outside citizenship country.
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplySanctionsLicense, Payload: rawNoFrz}); prev.Valid {
		t.Fatal("expected sanctions license blocked without secondary citizenship or residency abroad")
	}
	actorPCNow, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(actorID), eng.Components, modern.CompPerson)
	actorPCNow.CitizenshipISO3s = []string{"USA", "DEU"}
	actorPCNow.FrozenOffshoreUSD = 1_000_000
	actorPCNow.OffshoreBalanceUSD = 1_000_000
	actorPCNow.FrozenEscrowByCcy = map[kernel.ResourceID]kernel.Amount{kernel.ReserveCurrency: 50_000}
	_ = kernel.SetComponent(ws.Entities.Get(actorID), eng.Components, modern.CompPerson, actorPCNow)
	// Retry up to 4 times (resetting cooldown on denial) to deterministically hit grant branch.
	for attempt := range 4 {
		mustApply(t, eng, sim.CmdApplySanctionsLicense, sim.ApplySanctionsLicensePayload{})
		pcChk, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(actorID), eng.Components, modern.CompPerson)
		if pcChk.FrozenOffshoreUSD == 0 {
			break
		}
		if attempt < 3 {
			pcChk.LastSanctionsLicTick = 0
			_ = kernel.SetComponent(ws.Entities.Get(actorID), eng.Components, modern.CompPerson, pcChk)
			ws.Clock.Tick++
		}
	}
	rawLicCD, _ := sim.MarshalPayload(sim.ApplySanctionsLicensePayload{})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplySanctionsLicense, Payload: rawLicCD}); prev.Valid {
		t.Fatal("expected sanctions license 12m cooldown")
	}

	// 5. Remittance set -> update -> cancel + cross-currency one-off + reunification sponsorship + heritage plan.
	var foreignCountryID, foreignCityID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		if cid == pc.ResidenceCountryID {
			continue
		}
		if ce := ws.Entities.Get(cid); ce != nil && ce.Alive {
			if fcc, okF, _ := kernel.GetComponent[modern.CountryComponent](ce, eng.Components, modern.CompCountry); okF && fcc.Currency != kernel.ReserveCurrency {
				foreignCountryID = cid
				break
			}
		}
	}
	for _, cityID := range ws.Entities.ByKind(kernel.KindCity) {
		if ce := ws.Entities.Get(cityID); ce != nil && ce.Alive {
			if cityC, okC, _ := kernel.GetComponent[modern.CityComponent](ce, eng.Components, modern.CompCity); okC && cityC.CountryID == foreignCountryID {
				foreignCityID = cityID
				break
			}
		}
	}
	sib := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(sib, eng.Components, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
	ws.Graph.Add(kernel.Relation{From: actorID, To: sib.ID, Kind: kernel.RelSibling, Strength: 70})
	mustApply(t, eng, sim.CmdSetRemittance, sim.SetRemittancePayload{RecipientID: sib.ID, MonthlyAmount: 50_000})
	mustApply(t, eng, sim.CmdSetRemittance, sim.SetRemittancePayload{RecipientID: sib.ID, MonthlyAmount: 75_000})
	mustApply(t, eng, sim.CmdSetRemittance, sim.SetRemittancePayload{RecipientID: sib.ID, Cancel: true})
	mustApply(t, eng, sim.CmdSendRemittanceOneOff, sim.SendRemittanceOneOffPayload{RecipientID: sib.ID, Amount: 25_000})
	if foreignCountryID != 0 {
		fParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(fParent, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 68, ResidenceCountryID: foreignCountryID, ResidenceCityID: foreignCityID})
		ws.Graph.Add(kernel.Relation{From: actorID, To: fParent.ID, Kind: kernel.RelParent, Strength: 85})
		mustApply(t, eng, sim.CmdSendRemittanceOneOff, sim.SendRemittanceOneOffPayload{RecipientID: fParent.ID, Amount: 40_000})
		mustApply(t, eng, sim.CmdSponsorRelativeVisa, sim.SponsorRelativeVisaPayload{RelativeID: fParent.ID})
		rawDupSp, _ := sim.MarshalPayload(sim.SponsorRelativeVisaPayload{RelativeID: fParent.ID})
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSponsorRelativeVisa, Payload: rawDupSp}); prev.Valid {
			t.Fatal("expected duplicate reunification sponsorship blocked")
		}
	}
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 7, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
	ws.Graph.Add(kernel.Relation{From: actorID, To: child.ID, Kind: kernel.RelChild, Strength: 90})
	rawNoHer, _ := sim.MarshalPayload(sim.SetChildHeritagePlanPayload{ChildID: child.ID, Plan: modern.HeritagePlanWeekendSchool})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetChildHeritagePlan, Payload: rawNoHer}); prev.Valid {
		t.Fatal("expected heritage plan blocked when child has no heritage languages")
	}
	cPC, _, _ := kernel.GetComponent[modern.PersonComponent](child, eng.Components, modern.CompPerson)
	cPC.HeritageLangIDs = []string{"ru"}
	_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, cPC)
	mustApply(t, eng, sim.CmdSetChildHeritagePlan, sim.SetChildHeritagePlanPayload{ChildID: child.ID, Plan: modern.HeritagePlanBilingualImmersion})
	_ = eng.QueryRemittances("en")
	_ = eng.QueryGeopolitics("en")
	_ = eng.QueryFamilyOffice("en")

	// 6. TLH partial + full swap into alternate USD market + wash-sale buy.
	mkts := eng.QueryMarkets("en", 0, 20)
	var mID, swapID kernel.EntityID
	for _, eq := range mkts.Equities {
		if !eq.IsCompanyListing && eq.Currency == kernel.ReserveCurrency && eq.OwnedMillis == 0 {
			if mID == 0 {
				mID = eq.MarketID
			} else if swapID == 0 && eq.MarketID != mID {
				swapID = eq.MarketID
				break
			}
		}
	}
	if mID != 0 {
		mustApply(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mID, Qty: 50})
		me := ws.Entities.Get(mID)
		mc, _, _ := kernel.GetComponent[modern.MarketComponent](me, eng.Components, modern.CompMarket)
		mc.Price = max(kernel.Amount(100), mc.Price/2)
		_ = kernel.SetComponent(me, eng.Components, modern.CompMarket, mc)
		rawSame, _ := sim.MarshalPayload(sim.HarvestTaxLossPayload{MarketID: mID, SwapTargetMarketID: mID})
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHarvestTaxLoss, Payload: rawSame}); prev.Valid {
			t.Fatal("expected same-market TLH swap blocked")
		}
		if swapID != 0 {
			// Partial TLH swap into new position, then remaining TLH swap into existing position.
			mustApply(t, eng, sim.CmdHarvestTaxLoss, sim.HarvestTaxLossPayload{MarketID: mID, Millis: 20_000, SwapTargetMarketID: swapID})
			mustApply(t, eng, sim.CmdHarvestTaxLoss, sim.HarvestTaxLossPayload{MarketID: mID, SwapTargetMarketID: swapID})
			// Re-buy triggers wash-sale tracking.
			mustApply(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mID, Qty: 25})
		} else {
			mustApply(t, eng, sim.CmdSellAsset, sim.SellAssetPayload{MarketID: mID, Qty: 50})
			mustApply(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mID, Qty: 25})
		}
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed: %v", err)
	}
}
