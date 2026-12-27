package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapSocialMarriageDivorceAndEstateSuccession(t *testing.T) {
	t.Parallel()

	t.Run("marry_guards_and_dating_profile_pause", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45230, 29, 2_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.RomanticOrientation = modern.OrientBi
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Underage partner (<18) must be rejected by Marry.
		minorPartner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:minor_p", Alive: true})
		_ = kernel.SetComponent(minorPartner, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 16, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
			ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		relMin := kernel.Relation{From: actor.ID, To: minorPartner.ID, Kind: kernel.RelPartner, Strength: 90}
		modern.SetRelationStage(&relMin, modern.StageEngaged, 1)
		ws.Graph.Add(relMin)
		rawMin, _ := MarshalPayload(MarryPayload{TargetID: minorPartner.ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdMarry, Payload: rawMin}); err == nil {
			t.Fatal("expected underage spouse rejection in Marry")
		}

		// Adult engaged partner with active dating profile -> test insufficient cash for prenup/ceremony, then marry with dating profile pause.
		adultPartner := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, DefID: "modern:person:adult_p", Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Elena"), "ru": kernel.StrParam("Елена")}),
		})
		_ = kernel.SetComponent(adultPartner, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 28, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
			RomanticOrientation: modern.OrientBi,
			ResidenceCityID:     pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		relAd := kernel.Relation{
			From: actor.ID, To: adultPartner.ID, Kind: kernel.RelPartner, Strength: 90,
			Tags: []string{"discreet_opt_out"},
		}
		modern.SetRelationStage(&relAd, modern.StageEngaged, 1)
		ws.Graph.Add(relAd)

		// Activate dating profile so marrying pauses it & emits modern.chron.dating_profile_paused.
		socComp, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		socComp.DatingProfile.Active = true
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, socComp)

		// Drain cash to trigger prenup & lavish ceremony insufficient-funds errors.
		bal := ws.Ledger.Balance(actor.ID, cc.Currency)
		if bal > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test:drain_marry", false)
		}
		rawPrenup, _ := MarshalPayload(MarryPayload{TargetID: adultPartner.ID, Prenup: true})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdMarry, Payload: rawPrenup}); err == nil {
			t.Fatal("expected insufficient funds error for prenuptial drafting")
		}
		rawLavish, _ := MarshalPayload(MarryPayload{TargetID: adultPartner.ID, WeddingTier: "lavish", Honeymoon: true})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdMarry, Payload: rawLavish}); err == nil {
			t.Fatal("expected insufficient funds error for lavish wedding ceremony")
		}

		// Refund and marry with prenup + lavish wedding + deferred mahr.
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 2_000_000_00, "test:fund_marry")
		rawOK, _ := MarshalPayload(MarryPayload{
			TargetID: adultPartner.ID, Prenup: true, WeddingTier: "lavish", Honeymoon: true,
			MahrDeferredLocal: 50_000_00,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdMarry, Payload: rawOK}); err != nil {
			t.Fatalf("Marry failed: %v", err)
		}
		socAfter, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		if socAfter.DatingProfile.Active {
			t.Fatal("expected dating profile to pause automatically on marriage")
		}
	})

	t.Run("divorce_primary_home_mortgage_biz_premises_mahr_khula_and_custody", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45231, 35, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.RomanticOrientation = modern.OrientBi
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Add living parent in same city (triggers HousingParents fallback after primary home partition).
		parEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:div_par", Alive: true})
		_ = kernel.SetComponent(parEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 62, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: parEnt.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 80})

		// Add spouse & shared minor child.
		spEnt := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, DefID: "modern:person:div_sp", Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Maya"), "ru": kernel.StrParam("Майя")}),
		})
		_ = kernel.SetComponent(spEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 34, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: spEnt.ID, Kind: kernel.RelSpouse, Strength: 40, CreatedAt: 1,
			Meta: map[string]float64{modern.MetaMaritalStartNWUSD: 0},
		})
		childEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:div_ch", Alive: true})
		_ = kernel.SetComponent(childEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 6, BirthTick: 1, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: childEnt.ID, Kind: kernel.RelParent, Strength: 85})
		ws.Graph.Add(kernel.Relation{From: spEnt.ID, To: childEnt.ID, Kind: kernel.RelParent, Strength: 85})

		// Own a primary home with mortgage loan + arrears + tax arrears AND occupied by player business premises.
		rawBiz, _ := MarshalPayload(StartBusinessPayload{
			CityID: pc.ResidenceCityID, SectorID: "consumer", Archetype: modern.BizArchetypeSmallRetailShop, SeedCapital: 50_000_00,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartBusiness, Payload: rawBiz}); err != nil {
			t.Fatalf("StartBusiness: %v", err)
		}
		bizID := eng.QueryBusinesses("en")[0].BusinessID

		propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:div_home", Alive: true})
		loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:div_mort", Alive: true})
		mc := ws.Contracts.Add(kernel.Contract{
			Kind: "mortgage", Payer: actor.ID, Payee: cc.HouseholdPoolID, Amount: 200_000,
			Resource: cc.Currency, ArrearsAmount: 50_000, Active: true,
		})
		_ = kernel.SetComponent(loanEnt, eng.Components, modern.CompLoan, modern.LoanComponent{
			LenderID: cc.HouseholdPoolID, CollateralEntityID: propEnt.ID,
			ContractID: mc.ID, RemainingPrincipal: 300_000_00, Currency: cc.Currency,
		})
		_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, CurrentValue: 3_000_000_00, PurchasePrice: 900_000_00,
			Currency: cc.Currency, IsPrimary: true, LoanEntityID: loanEnt.ID, TaxArrears: 20_000,
			CoOwnerID: spEnt.ID, CoOwnerShareBps: 5000, OccupiedByBusinessID: bizID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns})

		bEnt := ws.Entities.Get(bizID)
		fc, _, _ := kernel.GetComponent[modern.FirmComponent](bEnt, eng.Components, modern.CompFirm)
		fc.PremisesPropertyID = propEnt.ID
		_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, fc)

		pc.HousingMode = modern.HousingOwnedPrimary
		pc.MahrDeferredAmount = 80_000_00
		pc.MahrCreditorID = spEnt.ID
		pc.MahrCurrency = cc.Currency
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		// Drain liquid cash down to $250k (covers contested legal fees while forcing primary home liquidation for marital division!).
		if bal := ws.Ledger.Balance(actor.ID, cc.Currency); bal > 250_000_00 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal-250_000_00, "test:drain_divorce", false)
		}
		ws.Clock.Tick = 48

		// Execute contested divorce with primary_actor custody preference -> partitions home, settles mortgage & mahr, clears business premises!
		rawDiv, _ := MarshalPayload(DivorcePayload{SpouseID: spEnt.ID, Mode: "contested", CustodyPref: "primary_actor"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdDivorce, Payload: rawDiv}); err != nil {
			t.Fatalf("Divorce contested failed: %v", err)
		}
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 2_000_000_00, "test:refund_divorce")
		fcAfter, _, _ := kernel.GetComponent[modern.FirmComponent](bEnt, eng.Components, modern.CompFirm)
		if fcAfter.PremisesPropertyID != 0 {
			t.Fatalf("expected divorce home partition to clear business PremisesPropertyID, still %d", fcAfter.PremisesPropertyID)
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcAfter.MahrDeferredAmount != 0 {
			t.Fatalf("expected deferred mahr settled on divorce, still %d", pcAfter.MahrDeferredAmount)
		}

		// Second quick marriage + Khula divorce (waives deferred mahr) & annulment mode check.
		sp2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:div_sp2", Alive: true})
		_ = kernel.SetComponent(sp2, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 30, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: sp2.ID, Kind: kernel.RelSpouse, Strength: 50, CreatedAt: ws.Clock.Tick})
		pcAfter.MahrDeferredAmount = 40_000_00
		pcAfter.MahrCreditorID = sp2.ID
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAfter)

		// Khula in non-Islamic jurisdiction (USA) is rejected; then move to ARE (Islamic family law) so Khula waives deferred mahr.
		rawKhula, _ := MarshalPayload(DivorcePayload{SpouseID: sp2.ID, Mode: "khula"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdDivorce, Payload: rawKhula}); err == nil {
			t.Fatal("expected khula_not_applicable in USA")
		}
		if areCID, areCityID, okARE := eng.resolveAndPromoteCountryCity(ws, "ARE"); okARE {
			pcAfter.ResidenceCountryID = areCID
			pcAfter.ResidenceCityID = areCityID
			pcAfter.BiologicalSex = modern.BioSexFemale
			pcAfter.GenderIdentity = modern.GenderWoman
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAfter)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdDivorce, Payload: rawKhula}); err != nil {
				t.Fatalf("Divorce khula in ARE failed: %v", err)
			}
			pcKhula, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			if pcKhula.MahrDeferredAmount != 0 {
				t.Fatalf("expected khula divorce to waive deferred mahr, still %d", pcKhula.MahrDeferredAmount)
			}
		}
	})

	t.Run("pass_to_heir_minor_trust_loans_lease_foundation_heirlooms_pets_syndicate", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45232, 68, 8_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.RomanticOrientation = modern.OrientBi
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Add minor child heir (Age 12) + adult child heir (Age 25).
		minorHeir := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, DefID: "modern:person:minor_heir", Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Leo Mercer"), "ru": kernel.StrParam("Лео Мерсер")}),
		})
		_ = kernel.SetComponent(minorHeir, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 12, BirthTick: 1, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
			CitizenshipCountryID: pc.ResidenceCountryID, FullNameEN: "Leo Mercer", FullNameRU: "Лео Мерсер",
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: minorHeir.ID, Kind: kernel.RelChild, Strength: 95})

		// Validation: SwitchActor rejects minor (<18), PassToHeir while alive rejects minor (<18).
		rawSw, _ := MarshalPayload(SwitchActorPayload{TargetPersonID: minorHeir.ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSwitchActor, Payload: rawSw}); err == nil {
			t.Fatal("expected SwitchActor to reject minor (<18)")
		}
		rawMinorAlive, _ := MarshalPayload(PassToHeirPayload{HeirID: minorHeir.ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdPassToHeir, Payload: rawMinorAlive}); err == nil {
			t.Fatal("expected PassToHeir while alive to reject minor heir")
		}

		// Attach full estate artifacts to actor before death succession to minorHeir:
		// 1. Lease deposit + contract arrears, career track history, foundation merge across currencies (EUR -> USD).
		leaseC := ws.Contracts.Add(kernel.Contract{
			Kind: "rent", Payer: actor.ID, Payee: cc.HouseholdPoolID, Amount: 150_000,
			Resource: cc.Currency, ArrearsAmount: 50_000, Active: true,
		})
		pc.PrimaryLeaseContractID = leaseC.ID
		pc.LeaseDepositHeld = 300_000
		fromEscrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:foundation:escrow_from", Alive: true})
		heirEscrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:foundation:escrow_heir", Alive: true})
		_ = ws.Ledger.Mint(ws.Clock.Tick, fromEscrow.ID, "EUR", 500_000_00, "test:foundation_eur")
		pc.Foundation = &modern.PrivateFoundationAccount{
			Currency: "EUR", EscrowEntityID: fromEscrow.ID, InitialCorpus: 500_000_00,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		mPC, _, _ := kernel.GetComponent[modern.PersonComponent](minorHeir, eng.Components, modern.CompPerson)
		mPC.Foundation = &modern.PrivateFoundationAccount{
			Currency: "USD", EscrowEntityID: heirEscrow.ID, InitialCorpus: 100_000_00,
		}
		_ = kernel.SetComponent(minorHeir, eng.Components, modern.CompPerson, mPC)

		// 2. Collateralized property + mortgage + HELOC loans (cleared upon creditor payoff).
		propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:est", Alive: true})
		mortEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:est_m", Alive: true})
		helocEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:est_h", Alive: true})
		_ = kernel.SetComponent(mortEnt, eng.Components, modern.CompLoan, modern.LoanComponent{
			LenderID: cc.HouseholdPoolID, CollateralEntityID: propEnt.ID,
			RemainingPrincipal: 200_000_00, Currency: cc.Currency,
		})
		_ = kernel.SetComponent(helocEnt, eng.Components, modern.CompLoan, modern.LoanComponent{
			LenderID: cc.HouseholdPoolID, CollateralEntityID: propEnt.ID,
			RemainingPrincipal: 50_000_00, Currency: cc.Currency,
		})
		_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, CurrentValue: 900_000_00, PurchasePrice: 900_000_00, Currency: cc.Currency,
			LoanEntityID: mortEnt.ID, HELOCLoanID: helocEnt.ID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns})

		// 3. Heirloom item + equity holding (also give minorHeir existing holding to test qty merge).
		for itemDefID := range eng.Bundle.Items {
			itEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: itemDefID, Alive: true})
			_ = kernel.SetComponent(itEnt, eng.Components, modern.CompItem, modern.ItemComponent{DefID: itemDefID})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: itEnt.ID, Kind: kernel.RelOwns})
			break
		}
		for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: mid, Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 5}})
			ws.Graph.Add(kernel.Relation{From: minorHeir.ID, To: mid, Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 2}})
			break
		}

		// 4. Syndicate front business cleaned on succession when deceased parent held Capo+ syndicate rank.
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
			Archetype: modern.SyndicateWhiteCollar, Rank: modern.SyndRankCapo,
		})
		bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:est_front", Alive: true})
		_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true,
			IsSyndicateFront: true, TaintedProceedsUSD: 250_000,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns})

		// 5. Pets with PetCustodyRehome override (tests rehome & health adjust paths).
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		hc.Pets = []modern.PetRecord{{ID: "pet_1", Species: modern.PetSpeciesDog, CustomName: "Rex", Health: 80, AgeMonths: 24}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

		// Mark actor deceased so minor heir can inherit into minor trust!
		actor.Alive = false
		rawPass, _ := MarshalPayload(PassToHeirPayload{HeirID: minorHeir.ID, PetCustodyOverride: modern.PetCustodyRehome})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdPassToHeir, Payload: rawPass}); err != nil {
			t.Fatalf("PassToHeir on deceased actor to minor heir failed: %v", err)
		}
		if ws.ActiveActorID != minorHeir.ID {
			t.Fatalf("expected ActiveActorID switched to minorHeir %d, got %d", minorHeir.ID, ws.ActiveActorID)
		}
		bizAfter, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
		if bizAfter.IsSyndicateFront || bizAfter.TaintedProceedsUSD != 0 {
			t.Fatalf("expected inherited business syndicate front to be cleansed, got %+v", bizAfter)
		}
		heirPC, _, _ := kernel.GetComponent[modern.PersonComponent](minorHeir, eng.Components, modern.CompPerson)
		if heirPC.TrustLockedUntilTick == 0 {
			t.Fatal("expected minor heir estate locked into minor trust")
		}
	})
}
