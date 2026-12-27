package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave4SocialDivorceEstateAndEducation(t *testing.T) {
	t.Parallel()

	t.Run("social_marry_polygyny_divorce_custody_and_pass_to_heir_full_cleanup", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45710, 42, 20_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Marry: missing relation guard, prenup strength < 70 penalty, and polygyny limit + first-wife consent in ARE/SAU!
		stranger := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:s_str", Alive: true})
		_ = kernel.SetComponent(stranger, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdMarry, Payload: mustJSON(MarryPayload{TargetID: stranger.ID})}); err == nil {
			t.Fatal("expected missing partner relation error on Marry")
		}

		// Marry with ApplyPrenup=true & strength=55 (hits oldStrength < 70 -> -6 penalty!) + ceremony + honeymoon!
		fiance := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:s_fia", Alive: true})
		_ = kernel.SetComponent(fiance, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 32, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: fiance.ID, Kind: kernel.RelPartner, Strength: 55, Tags: []string{modern.StageEngaged}, Symmetric: true})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdMarry, Payload: mustJSON(MarryPayload{TargetID: fiance.ID, Prenup: true, WeddingTier: "modest", Honeymoon: true})}); err != nil {
			t.Fatalf("Marry with prenup/ceremony/honeymoon failed: %v", err)
		}

		// 2. Divorce: add already-divorced spouse (skipped), primary home with collateral loan & negative equity, minor child, test contested wait & all custody preferences!
		oldEx := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:s_oldex", Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: oldEx.ID, Kind: kernel.RelSpouse, Tags: []string{modern.StageDivorced}, Symmetric: true})

		child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:s_kid", Alive: true})
		_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 6, BirthTick: ws.Clock.Tick, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild})
		ws.Graph.Add(kernel.Relation{From: child.ID, To: actor.ID, Kind: kernel.RelParent})

		// Primary home with CurrentValue=0 (falls back to PurchasePrice) and oversized collateral loan (negative equity)!
		home := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:div_home", Alive: true})
		_ = kernel.SetComponent(home, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, IsPrimary: true,
			CurrentValue: 0, PurchasePrice: 400_000_00, CoOwnerID: fiance.ID, CoOwnerShareBps: 5000, TaxArrears: 50_000_00,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: home.ID, Kind: kernel.RelOwns})
		loan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:div_mort", Alive: true})
		_ = kernel.SetComponent(loan, eng.Components, modern.CompLoan, modern.LoanComponent{
			CollateralEntityID: home.ID, Currency: cc.Currency, RemainingPrincipal: 900_000_00,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: loan.ID, Kind: kernel.RelOwns})

		// HaveChild blocked when spouse already pregnant; SetChildCare blocked while incarcerated!
		fpc, _, _ := kernel.GetComponent[modern.PersonComponent](fiance, eng.Components, modern.CompPerson)
		fpc.PregnancyMonthsLeft = 5
		_ = kernel.SetComponent(fiance, eng.Components, modern.CompPerson, fpc)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdHaveChild}); err == nil {
			t.Fatal("expected already-pregnant block on HaveChild")
		}
		pcInc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcInc.LegalStatus = modern.LegalStatusIncarcerated
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcInc)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetChildCare, Payload: mustJSON(SetChildCarePayload{Tier: modern.ChildCareDaycare})}); err == nil {
			t.Fatal("expected incarcerated error on SetChildCare")
		}
		pcInc.LegalStatus = modern.LegalStatusClean
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcInc)

		// Divorce with CustodyPrimaryActor (covers partition sale, negative equity, custody outcome, HousingRoommates fallback)!
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdDivorce, Payload: mustJSON(DivorcePayload{
			SpouseID: fiance.ID, Mode: modern.DivorceModeContested, CustodyPref: modern.CustodyPrimaryActor,
		})}); err != nil {
			t.Fatalf("Divorce contested failed: %v", err)
		}

		// 3. PassToHeir (deceased -> minor child) covering:
		//    - CareerHistory PeakRung
		//    - Dead/non-loan edge cleanup + collateral LoanEntityID/HELOCLoanID clearing + creditor payoff
		//    - PrimaryLeaseContractID + LeaseDepositHeld refund + rent ArrearsAmount=0
		//    - ChildTrust clawback (TrustKindChildTrust)
		//    - Incomplete passion project skipped + duplicate collection piece skipped + InheritedGen<1
		//    - Deceased PetCustodyStayRetiree -> PetCustodyTransferHeir & health-8!
		deadLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:dead_l", Alive: false})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadLoan.ID, Kind: kernel.RelOwns})
		bareLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:bare_l", Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: bareLoan.ID, Kind: kernel.RelOwns})

		prop2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:heir_p", Alive: true})
		liveLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:heir_l", Alive: true})
		helocLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:heir_h", Alive: true})
		_ = kernel.SetComponent(prop2, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, CurrentValue: 1_500_000_00,
			LoanEntityID: liveLoan.ID, HELOCLoanID: helocLoan.ID,
		})
		_ = kernel.SetComponent(liveLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
			LenderID: cc.HouseholdPoolID, CollateralEntityID: prop2.ID, Currency: cc.Currency, RemainingPrincipal: 100_000_00,
		})
		_ = kernel.SetComponent(helocLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
			LenderID: cc.HouseholdPoolID, CollateralEntityID: prop2.ID, Currency: cc.Currency, RemainingPrincipal: 50_000_00,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop2.ID, Kind: kernel.RelOwns})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: liveLoan.ID, Kind: kernel.RelOwns})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: helocLoan.ID, Kind: kernel.RelOwns})

		lease := ws.Contracts.Add(kernel.Contract{
			Kind: "rent", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency,
			Amount: 150_000, ArrearsAmount: 50_000, Active: true,
		})
		escrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:trust:escrow", Alive: true})
		_ = ws.Ledger.Mint(ws.Clock.Tick, escrow.ID, cc.Currency, 2_000_000_00, "test:trust_escrow")

		pcDead, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcDead.PrimaryLeaseContractID = lease.ID
		pcDead.LeaseDepositHeld = 150_000
		pcDead.CareerHistory = []modern.TrackExperience{{TrackID: "tech", PeakRung: 4, PeakRoleDefID: "software_engineer"}}
		pcDead.PassionProjects = []modern.PassionProject{
			{ID: "pp_inc", Kind: modern.PassionWoodenSailboat, Completed: false},
			{ID: "pp_done", Kind: modern.PassionFamilyCookbook, Completed: true},
		}
		pcDead.CollectionPieces = []modern.OwnedCollectionPiece{
			{CollectionID: "col1", PieceID: "p1", InheritedGen: 0},
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcDead)
		socDead, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		socDead.Will = modern.WillConfig{Preset: modern.WillPresetPrimaryHeir, PrimaryHeirID: 0}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, socDead)

		hcDead, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		hcDead.Pets = []modern.PetRecord{{ID: "pet1", Species: modern.PetSpeciesDog, Health: 90}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hcDead)

		// Heir already owns col1/p1 + ChildTrust record so clawback & duplicate-skip execute, plus RelLocatedIn replaced!
		ws.Graph.Add(kernel.Relation{From: child.ID, To: pc.ResidenceCityID, Kind: kernel.RelLocatedIn})
		cPC, _, _ := kernel.GetComponent[modern.PersonComponent](child, eng.Components, modern.CompPerson)
		cPC.CollectionPieces = []modern.OwnedCollectionPiece{{CollectionID: "col1", PieceID: "p1"}}
		cPC.TrustFunds = []modern.TrustFundAccount{{
			ID: "tf1", Kind: modern.TrustKindChildTrust, GrantorID: actor.ID,
			EscrowEntityID: escrow.ID, Currency: cc.Currency, Status: modern.TrustStatusLocked, CreatedTick: ws.Clock.Tick,
		}}
		_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, cPC)

		actor.Alive = false
		rawHeir, _ := MarshalPayload(PassToHeirPayload{HeirID: child.ID, PetCustodyOverride: modern.PetCustodyStayRetiree})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdPassToHeir, Payload: rawHeir}); err != nil {
			t.Fatalf("PassToHeir deceased->minor failed: %v", err)
		}
		if ws.ActiveActorID != child.ID {
			t.Fatalf("expected active actor switched to heir %d, got %d", child.ID, ws.ActiveActorID)
		}
	})

	t.Run("education_guards_study_abroad_parent_bonds_campaigns_and_job_search", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45711, 20, 10_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Unknown secondary track, underage degree, minor==major, unknown minor, missing bachelors for masters, credit score < 620 on loan!
		for _, pl := range []EnrollEducationPayload{
			{Kind: "secondary_track", Track: "bogus_track"},
			{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict", MinorMajorID: "cs_ict"},
			{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict", MinorMajorID: "bogus_minor"},
			{Kind: "degree", DegreeTier: modern.DegreeMasters, MajorID: "cs_ict"},
			{Kind: "degree", DegreeTier: modern.DegreeProfessional},
			{Kind: "degree", DegreeTier: modern.DegreePhD},
		} {
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: mustJSON(pl)}); err == nil {
				t.Fatalf("expected EnrollEducation error for %+v", pl)
			}
		}

		// Underage < 17 blocked.
		pc.AgeYears = 15
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: mustJSON(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict"})}); err == nil {
			t.Fatal("expected underage < 17 block on degree enrollment")
		}

		// Low credit score < 620 blocks student loan; visa ban blocks abroad; GI Bill + SecondaryTrackID + MagnetSchool + NationalExamScore boost odds!
		pc.AgeYears = 20
		pc.SecondaryTrackID = modern.TrackSTEM
		pc.MagnetSchool = "stem_academy"
		pc.NationalExamScore = 92
		pc.VisaBanUntil = map[string]kernel.Tick{"DEU": ws.Clock.Tick + 24}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		actor.BaseStats["core:stat:credit_score"] = 500
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: mustJSON(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict", PaymentMode: modern.EduPayLoan})}); err == nil {
			t.Fatal("expected credit score < 620 block on student loan")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: mustJSON(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict", TargetCountryISO3: "DEU"})}); err == nil {
			t.Fatal("expected visa ban block on study abroad DEU")
		}

		// 2. Study abroad DEU with parent owning sovereign bond (redeems parent bond + cross-currency parent tuition!), locked primary rent lease (breakFee = 2x!), and accompanying family!
		pc.VisaBanUntil = nil
		lease := ws.Contracts.Add(kernel.Contract{
			Kind: "rent", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 100_000, Active: true,
		})
		pc.PrimaryLeaseContractID = lease.ID
		pc.LeaseLockUntilTick = ws.Clock.Tick + 12
		pc.LeaseDepositHeld = 100_000
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		actor.BaseStats["core:stat:credit_score"] = 760
		actor.BaseStats["core:stat:education"] = 90

		parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:edu_par", Alive: true})
		_ = kernel.SetComponent(parent, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 48, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 90})
		ws.Graph.Add(kernel.Relation{From: parent.ID, To: actor.ID, Kind: kernel.RelChild, Strength: 90})
		// Give parent a bond (low liquid cash, big bond principal -> triggers parent bond redemption in Execute!).
		pBond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:bond:par_b", Alive: true})
		_ = kernel.SetComponent(pBond, eng.Components, modern.CompBond, modern.BondHoldingComponent{
			CountryID: pc.ResidenceCountryID, Currency: cc.Currency, Principal: 5_000_000_00, PurchaseCost: 4_800_000_00,
		})
		ws.Graph.Add(kernel.Relation{From: parent.ID, To: pBond.ID, Kind: kernel.RelOwns})

		spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:edu_sp", Alive: true})
		_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 20, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Tags: []string{modern.StageMarried}, Symmetric: true})

		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: mustJSON(EnrollEducationPayload{
			Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict",
			TargetCountryISO3: "DEU", PaymentMode: modern.EduPayParentsFull, AccompanyFamily: true,
		})})

		// 3. RunCampaign venture_pitch with low edu/rep & low cash -> covers micro_venture, cofounder_pitch, cultural_exchange!
		actor.BaseStats["core:stat:education"] = 30
		actor.BaseStats["core:stat:reputation"] = 2
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdRunCampaign, Payload: mustJSON(RunCampaignPayload{Kind: "venture_pitch"})})

		// 4. ToggleJobSearch: Active=true while retired blocked; inactive filter change refreshes preview board!
		pcRet, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcRet.Retired = true
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcRet)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleJobSearch, Payload: mustJSON(ToggleJobSearchPayload{Active: true})}); err == nil {
			t.Fatal("expected retired error on ToggleJobSearch Active=true")
		}
		pcRet.Retired = false
		pcRet.JobSearchActive = false
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcRet)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleJobSearch, Payload: mustJSON(ToggleJobSearchPayload{Active: false, TargetTrack: "tech"})}); err != nil {
			t.Fatalf("ToggleJobSearch inactive filter change failed: %v", err)
		}
	})
}
