package sim

import (
	"errors"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450SocialMarryDivorcePassToHeirAndRomance(t *testing.T) {
	t.Parallel()

	// --- Part 1: Romance, Marry (cultural transfer, mahr, prenup, polygyny, same-sex), Divorce (khula, mahr, partition sale, contested custody) ---
	eng, err := NewPlayableModernEngine(45035, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "SAU",
		StartingAge:     32,
		StartingCashUSD: 3_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine SAU: %v", err)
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
	addNPC := func(age int, sex string) kernel.EntityID {
		ent := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, DefID: "modern:person:npc", Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Partner NPC"), "ru": kernel.StrParam("Партнёр")}),
		})
		_ = kernel.SetComponent(ent, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: age, BirthTick: ws.Clock.Tick - kernel.Tick(age*12),
			ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
			BiologicalSex: sex, GenderIdentity: sex, RomanticOrientation: "bisexual",
			ReligionID: string(modern.ReligionSunniIslam), FullNameEN: "Partner NPC", FullNameRU: "Партнёр",
		})
		return ent.ID
	}

	// Ensure male Muslim actor in SAU for polygyny, cultural transfer, mahr, and same-sex criminalized guard.
	pc.BiologicalSex = modern.BioSexMale
	pc.GenderIdentity = modern.GenderMan
	pc.RomanticOrientation = "bisexual"
	pc.ReligionID = string(modern.ReligionSunniIslam)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Romance helpers & dating profile / messaging / actions (commands_romance.go).
	lowCity := modern.CityComponent{MedianFormalWage: 100}
	_ = datingBoostMonthlyFee(ws, lowCity, cc)
	_ = romanceActionCostLocal(ws, lowCity, cc, "date_night")
	_ = actorPairCompatScore(ws, eng.Components, 0, 0, "", nil)
	_, _, _ = eng.romanceInterruptCostLocalForIntr(nil, kernel.PendingInterrupt{}, "c")

	bTrue := true
	_ = apply(CmdManageDatingProfile, ManageDatingProfilePayload{Action: "bogus"})
	_ = apply(CmdManageDatingProfile, ManageDatingProfilePayload{
		Action: "configure", PlatformStyle: modern.DatingPlatformSerious, Intent: modern.DatingIntentLongTerm,
		MinAge: 22, MaxAge: 38, FilterSharedHobby: &bTrue, FilterEducation: &bTrue, FilterFamilyPlans: &bTrue,
	})
	_ = apply(CmdManageDatingProfile, ManageDatingProfilePayload{Action: "toggle_boost"})
	_ = apply(CmdManageDatingProfile, ManageDatingProfilePayload{Action: "toggle_boost"}) // turn off boost
	_ = apply(CmdManageDatingProfile, ManageDatingProfilePayload{Action: "toggle"})       // turn off profile

	appMatchID := addNPC(28, modern.BioSexFemale)
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: appMatchID, Kind: kernel.RelAppMatch, Strength: 40,
		Meta: map[string]float64{modern.MetaCompatibility: 45, modern.MetaCompatUncertainty: 0},
	})
	_ = apply(CmdDatingMessage, DatingMessagePayload{TargetID: appMatchID, Kind: "bogus"})
	_ = apply(CmdDatingMessage, DatingMessagePayload{TargetID: appMatchID, Kind: "casual_chat"})
	_ = apply(CmdDatingMessage, DatingMessagePayload{TargetID: appMatchID, Kind: "values_check"})
	_ = apply(CmdDatingMessage, DatingMessagePayload{TargetID: appMatchID, Kind: "verify_video"})
	_ = apply(CmdDatingMessage, DatingMessagePayload{TargetID: appMatchID, Kind: "verify_video"}) // already verified
	_ = apply(CmdDatingMessage, DatingMessagePayload{TargetID: appMatchID, Kind: "unmatch"})

	// Romance actions: ask_out, date_night, shared_trip, become_exclusive, cohabit, propose (incl decline), break_up (was_boss), rekindle, counseling, reconcile, toggle_ldr_travel.
	dateNPC := addNPC(29, modern.BioSexFemale)
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: dateNPC, Kind: kernel.RelPartner, Strength: 60,
		Tags: []string{"stage:" + modern.StageExclusive, "was_boss"},
	})
	_ = apply(CmdRomanceAction, RomanceActionPayload{TargetID: dateNPC, Kind: "bogus"})
	_ = apply(CmdRomanceAction, RomanceActionPayload{TargetID: dateNPC, Kind: "toggle_ldr_travel"}) // same city no ldr tag
	_ = apply(CmdRomanceAction, RomanceActionPayload{TargetID: dateNPC, Kind: "counseling"})
	for tick := kernel.Tick(1); tick <= 12; tick++ {
		ws.Clock.Tick = tick
		_ = apply(CmdRomanceAction, RomanceActionPayload{TargetID: dateNPC, Kind: "propose"})
	}
	_ = apply(CmdRomanceAction, RomanceActionPayload{TargetID: dateNPC, Kind: "break_up"})
	for tick := kernel.Tick(13); tick <= 20; tick++ {
		ws.Clock.Tick = tick
		_ = apply(CmdRomanceAction, RomanceActionPayload{TargetID: dateNPC, Kind: "rekindle"})
	}

	// Same-sex marriage criminalized guard in SAU.
	malePartner := addNPC(30, modern.BioSexMale)
	rMale := kernel.Relation{
		From: actor.ID, To: malePartner, Kind: kernel.RelPartner, Strength: 85,
		Meta: map[string]float64{modern.MetaRomance: 85},
	}
	modern.SetRelationStage(&rMale, modern.StageEngaged, ws.Clock.Tick)
	ws.Graph.Add(rMale)
	if err := apply(CmdMarry, MarryPayload{TargetID: malePartner}); err == nil {
		t.Fatal("expected criminalized same-sex marriage error in SAU")
	}

	// 1st wife marriage with cultural transfer, deferred mahr, prenup, and partner loan disclosure.
	wife1 := addNPC(28, modern.BioSexFemale)
	rWife1 := kernel.Relation{
		From: actor.ID, To: wife1, Kind: kernel.RelPartner, Strength: 65,
		Tags: []string{"was_boss", "discreet_mode"},
		Meta: map[string]float64{modern.MetaRomance: 80},
	}
	modern.SetRelationStage(&rWife1, modern.StageEngaged, ws.Clock.Tick)
	ws.Graph.Add(rWife1)
	wLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:personal", Alive: true})
	_ = kernel.SetComponent(wLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindCreditLine, Currency: cc.Currency, RemainingPrincipal: 500_000,
	})
	ws.Graph.Add(kernel.Relation{From: wife1, To: wLoan.ID, Kind: kernel.RelOwes})

	if err := apply(CmdMarry, MarryPayload{
		TargetID: wife1, Prenup: true, Honeymoon: true, WeddingTier: modern.WeddingTierLavish,
		PayCulturalTransfer: true, MahrDeferredLocal: 500_000,
	}); err != nil {
		t.Fatalf("CmdMarry wife1 failed: %v", err)
	}

	// 2nd wife polygyny in SAU (requires first wife notice / consent, then succeeds with FirstWifeConsent: true).
	wife2 := addNPC(27, modern.BioSexFemale)
	rWife2 := kernel.Relation{
		From: actor.ID, To: wife2, Kind: kernel.RelPartner, Strength: 85,
		Meta: map[string]float64{modern.MetaRomance: 85},
	}
	modern.SetRelationStage(&rWife2, modern.StageEngaged, ws.Clock.Tick)
	ws.Graph.Add(rWife2)
	_ = apply(CmdMarry, MarryPayload{TargetID: wife2, FirstWifeConsent: false})
	_ = apply(CmdMarry, MarryPayload{TargetID: wife2, FirstWifeConsent: true})

	// Divorce wife1 with co-owned primary property + business-occupied property + underwater loan + shared minor child + deferred mahr + SurnameRevertBirth.
	chShared := addNPC(7, modern.BioSexFemale)
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: chShared, Kind: kernel.RelChild, Strength: 80})
	ws.Graph.Add(kernel.Relation{From: wife1, To: chShared, Kind: kernel.RelChild, Strength: 80})

	// Co-owned primary property with collateral loan + arrears + tax arrears.
	prop1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:home1", Alive: true})
	_ = kernel.SetComponent(prop1, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassResidential,
		PropertyTier: modern.TierFamily, PurchasePrice: 20_000_000, CurrentValue: 10_000_000,
		Condition: 85, IsPrimary: true, CoOwnerID: wife1, CoOwnerShareBps: 5000, TaxArrears: 50_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop1.ID, Kind: kernel.RelOwns})
	// Attach collateral mortgage discovered via CollateralEntityID (prop.LoanEntityID == 0) + arrears contract.
	mtgLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:mtg1", Alive: true})
	_ = kernel.SetComponent(mtgLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindMortgage, CollateralEntityID: prop1.ID, Currency: cc.Currency,
		OriginalPrincipal: 15_000_000, RemainingPrincipal: 12_000_000, AnnualRate: 0.05, RemainingMonths: 240,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mtgLoan.ID, Kind: kernel.RelOwes})
	ws.Contracts.Add(kernel.Contract{
		Kind: "mortgage", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency,
		Amount: 100_000, ArrearsAmount: 50_000, Active: true,
	})

	// Drain actor cash low enough to force partition sale (not buyout) on divorce.
	curBal := ws.Ledger.Balance(actor.ID, cc.Currency)
	if curBal > 800_000 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, curBal-800_000, "test:drain_for_partition", false)
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.HousingMode = modern.HousingOwnedPrimary
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	_ = apply(CmdDivorce, DivorcePayload{SpouseID: wife1, Mode: "bogus"})
	_ = apply(CmdDivorce, DivorcePayload{SpouseID: wife1, Mode: modern.DivorceModeContested, CustodyPref: modern.CustodyPrimaryActor, SurnameChoice: modern.SurnameRevertBirth})

	// Social action, have child, set child care, switch actor guards.
	_ = apply(CmdSwitchActor, SwitchActorPayload{TargetPersonID: actor.ID})
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdSetChildCare, Payload: []byte("{bad")}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bad JSON SetChildCare = %v", err)
	}
	_ = apply(CmdSocialAction, SocialActionPayload{TargetID: wife2, Kind: "gift_support"})
	_ = apply(CmdSocialAction, SocialActionPayload{TargetID: wife2, Kind: "gift_support"}) // cooldown

	// --- Part 2: PassToHeir (deceased estate waterfall, child trust 36m clawback, foundation merge, syndicate front cleanup, pet custody, living handover) ---
	eng2, err := NewPlayableModernEngine(45036, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     62,
		StartingCashUSD: 15_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine USA: %v", err)
	}
	ws2 := eng2.State
	a2 := ws2.Entities.Get(ws2.ActiveActorID)
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](a2, eng2.Components, modern.CompPerson)
	cc2Ent := ws2.Entities.Get(pc2.ResidenceCountryID)
	cc2, _, _ := kernel.GetComponent[modern.CountryComponent](cc2Ent, eng2.Components, modern.CompCountry)
	cc2.InheritanceTaxRate = 0.40
	_ = kernel.SetComponent(cc2Ent, eng2.Components, modern.CompCountry, cc2)

	// Adult heir with existing Foundation + max pets + co-owned property + shared market holding.
	heirEnt := ws2.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:heir", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Heir"), "ru": kernel.StrParam("Наследник")}),
	})
	heirFoundEsc := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:heir_found", Alive: true})
	_ = ws2.Ledger.Mint(ws2.Clock.Tick, heirFoundEsc.ID, cc2.Currency, 2_000_000, "test:heir_found")
	_ = kernel.SetComponent(heirEnt, eng2.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, BirthTick: ws2.Clock.Tick - 360, ResidenceCityID: pc2.ResidenceCityID, ResidenceCountryID: pc2.ResidenceCountryID,
		FullNameEN: "Heir", FullNameRU: "Наследник",
		Foundation: &modern.PrivateFoundationAccount{EscrowEntityID: heirFoundEsc.ID, Currency: cc2.Currency, Focus: "education"},
	})
	_ = kernel.SetComponent(heirEnt, eng2.Components, modern.CompHealth, modern.HealthComponent{
		Pets: []modern.PetRecord{
			{ID: "hp1", Species: modern.PetSpeciesDog},
			{ID: "hp2", Species: modern.PetSpeciesCat},
			{ID: "hp3", Species: modern.PetSpeciesDog},
			{ID: "hp4", Species: modern.PetSpeciesCat},
		},
	})
	ws2.Graph.Add(kernel.Relation{From: a2.ID, To: heirEnt.ID, Kind: kernel.RelChild, Strength: 90})

	// From-actor has Foundation, Pets, ChildTrust on heir (for 36m clawback), co-owned property with heir, shared market, syndicate front.
	fromFoundEsc := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:from_found", Alive: true})
	_ = ws2.Ledger.Mint(ws2.Clock.Tick, fromFoundEsc.ID, cc2.Currency, 5_000_000, "test:from_found")
	trustEsc := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:child_trust", Alive: true})
	_ = ws2.Ledger.Mint(ws2.Clock.Tick, trustEsc.ID, cc2.Currency, 50_000_000_00, "test:child_trust")
	if hpc, okH, _ := kernel.GetComponent[modern.PersonComponent](heirEnt, eng2.Components, modern.CompPerson); okH {
		hpc.TrustFunds = []modern.TrustFundAccount{{
			ID: "tf1", Kind: modern.TrustKindChildTrust, GrantorID: a2.ID, Status: modern.TrustStatusLocked,
			CreatedTick: ws2.Clock.Tick, EscrowEntityID: trustEsc.ID, Currency: cc2.Currency, UnlockAge: 35,
		}}
		_ = kernel.SetComponent(heirEnt, eng2.Components, modern.CompPerson, hpc)
	}
	// Co-owned property with heir.
	coProp := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:co", Alive: true})
	_ = kernel.SetComponent(coProp, eng2.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc2.ResidenceCityID, Currency: cc2.Currency, PropertyClass: modern.PropClassResidential,
		PropertyTier: modern.TierFamily, PurchasePrice: 30_000_000, CurrentValue: 35_000_000,
		CoOwnerID: heirEnt.ID, CoOwnerShareBps: 5000, JointMortgage: true,
	})
	ws2.Graph.Add(kernel.Relation{From: a2.ID, To: coProp.ID, Kind: kernel.RelOwns})

	// Shared market holding (both a2 and heir own same market -> merge branch).
	for _, mid := range ws2.Entities.ByKind(kernel.KindMarket) {
		mEnt := ws2.Entities.Get(mid)
		if mEnt != nil && mEnt.Alive {
			ws2.Graph.Add(kernel.Relation{From: a2.ID, To: mid, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 5000, "cost_basis": 500_000}})
			ws2.Graph.Add(kernel.Relation{From: heirEnt.ID, To: mid, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 2000, "cost_basis": 200_000}})
			break
		}
	}

	// Active lease for living handover test first (PetCustodyStayRetiree).
	leaseC := ws2.Contracts.Add(kernel.Contract{
		Kind: "rent", Payer: a2.ID, Payee: cc2.HouseholdPoolID, Resource: cc2.Currency, Amount: 200_000, Active: true,
	})
	pc2.PrimaryLeaseContractID = leaseC.ID
	pc2.LeaseDepositHeld = 400_000
	pc2.Foundation = &modern.PrivateFoundationAccount{EscrowEntityID: fromFoundEsc.ID, Currency: cc2.Currency, Focus: "education"}
	pc2.CivicOffice = &modern.CivicOfficeState{CampaignWarChestLocal: 100_000}
	_ = kernel.SetComponent(a2, eng2.Components, modern.CompPerson, pc2)
	_ = kernel.SetComponent(a2, eng2.Components, modern.CompHealth, modern.HealthComponent{
		Pets: []modern.PetRecord{{ID: "fp1", Species: modern.PetSpeciesDog}},
	})

	// Execute deceased PassToHeir (triggers inheritance tax clawback, foundation merge, co-owner cleanup, market merge, pet excess grief).
	a2.Alive = false
	// Drain a2 cash so inheritance tax must claw back from child trust escrow!
	bal2 := ws2.Ledger.Balance(a2.ID, cc2.Currency)
	if bal2 > 100_000 {
		_ = ws2.Ledger.Transfer(ws2.Clock.Tick, a2.ID, cc2.HouseholdPoolID, cc2.Currency, bal2-100_000, "test:drain_estate", false)
	}
	rawPTH, _ := MarshalPayload(PassToHeirPayload{HeirID: heirEnt.ID, PetCustodyOverride: modern.PetCustodyStayRetiree})
	if err := eng2.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdPassToHeir, Payload: rawPTH}); err != nil {
		t.Fatalf("CmdPassToHeir deceased failed: %v", err)
	}
	if ws2.ActiveActorID != heirEnt.ID {
		t.Fatalf("ActiveActorID = %d want %d", ws2.ActiveActorID, heirEnt.ID)
	}
}
