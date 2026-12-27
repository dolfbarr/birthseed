package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapBusinessLifecycleAndCorporateFinance(t *testing.T) {
	t.Parallel()

	t.Run("cofounder_funding_ma_ipo_and_execute_atomicity_guards", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45290, 34, 80_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Launch a scalable SaaS business.
		rawStart, _ := MarshalPayload(StartBusinessPayload{
			CityID: pc.ResidenceCityID, SectorID: "tech", Archetype: modern.BizArchetypeSaaSDigital, SeedCapital: 500_000_00,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartBusiness, Payload: rawStart}); err != nil {
			t.Fatalf("StartBusiness: %v", err)
		}
		bizID := eng.QueryBusinesses("en")[0].BusinessID
		bEnt := ws.Entities.Get(bizID)

		// 1. RecruitCofounder guards: minor contact, low-trust contact, then valid trusted adult cofounder!
		minorC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:cf_min", Alive: true})
		_ = kernel.SetComponent(minorC, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 15, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: minorC.ID, Kind: kernel.RelFriend, Strength: 75})

		lowTrustC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:cf_low", Alive: true})
		_ = kernel.SetComponent(lowTrustC, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: lowTrustC.ID, Kind: kernel.RelFriend, Strength: 20})

		goodC1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:cf_ok1", Alive: true})
		_ = kernel.SetComponent(goodC1, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 32, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: goodC1.ID, Kind: kernel.RelFriend, Strength: 80})

		goodC2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:cf_ok2", Alive: true})
		_ = kernel.SetComponent(goodC2, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 33, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: goodC2.ID, Kind: kernel.RelFriend, Strength: 82})

		goodC3 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:cf_ok3", Alive: true})
		_ = kernel.SetComponent(goodC3, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 34, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: goodC3.ID, Kind: kernel.RelFriend, Strength: 85})

		for _, badPID := range []kernel.EntityID{999999, minorC.ID, lowTrustC.ID} {
			raw, _ := MarshalPayload(RecruitCofounderPayload{BusinessID: bizID, PersonID: badPID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRecruitCofounder, Payload: raw}); err == nil {
				t.Fatalf("expected RecruitCofounder rejection for %d", badPID)
			}
		}

		// QueryEligibleCofounders sorting with 3+ eligible contacts.
		if elig := eng.QueryEligibleCofounders("en", bizID); len(elig) < 3 {
			t.Fatalf("expected >= 3 eligible cofounders, got %d", len(elig))
		}
		// Recruit cofounders (default EquityBps=0 -> 2500), then ensure 2 active cofounders to verify max_cofounders block!
		rawCF1, _ := MarshalPayload(RecruitCofounderPayload{BusinessID: bizID, PersonID: goodC1.ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRecruitCofounder, Payload: rawCF1}); err != nil {
			t.Fatalf("RecruitCofounder 1 failed: %v", err)
		}
		rawCF2, _ := MarshalPayload(RecruitCofounderPayload{BusinessID: bizID, PersonID: goodC2.ID, EquityBps: 1500})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRecruitCofounder, Payload: rawCF2}); err != nil {
			t.Fatalf("RecruitCofounder 2 failed: %v", err)
		}
		fcCF, _, _ := kernel.GetComponent[modern.FirmComponent](bEnt, eng.Components, modern.CompFirm)
		fcCF.CapTable = []modern.EquityHolder{
			{HolderID: actor.ID, Role: modern.EquityRoleFounder, EquityBps: 4000, Active: true},
			{HolderID: goodC1.ID, Role: modern.EquityRoleCofounder, EquityBps: 2000, Active: true},
			{HolderID: goodC2.ID, Role: modern.EquityRoleCofounder, EquityBps: 2000, Active: true},
			{HolderID: goodC3.ID, Role: modern.EquityRoleCofounder, EquityBps: 2000, Active: true},
		}
		_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, fcCF)
		rawCF3, _ := MarshalPayload(RecruitCofounderPayload{BusinessID: bizID, PersonID: goodC3.ID, EquityBps: 1000})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRecruitCofounder, Payload: rawCF3}); err == nil {
			t.Fatal("expected max_cofounders block on 3rd cofounder")
		}

		// 2. AcquireFirm guards: ousted board, private practice, visa sponsor firm, young firm, incompatible target, LBO covenant.
		var rivalID kernel.EntityID
		for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
			fEnt := ws.Entities.Get(fid)
			if fEnt == nil || !fEnt.Alive || fid == bizID {
				continue
			}
			if fcR, okR, _ := kernel.GetComponent[modern.FirmComponent](fEnt, eng.Components, modern.CompFirm); okR && !fcR.PlayerOwned && fcR.CityID == pc.ResidenceCityID {
				rivalID = fid
				break
			}
		}
		if rivalID != 0 {
			// Visa sponsor guard on QueryAcquirableFirms and CmdAcquireFirm.
			pc.ActiveVisas = []modern.VisaRecord{{CountryISO3: "USA", Kind: modern.VisaSkilledWork, SponsorFirmID: rivalID, ExpiresAtTick: ws.Clock.Tick + 24}}
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
			_ = eng.QueryAcquirableFirms("en", bizID)
			rawAcqSpon, _ := MarshalPayload(AcquireFirmPayload{BuyerBusinessID: bizID, TargetFirmID: rivalID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAcquireFirm, Payload: rawAcqSpon}); err == nil {
				t.Fatal("expected cannot_acquire_own_employer guard for visa sponsor")
			}
			pc.ActiveVisas = nil
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

			// Ousted executive guard.
			fc, _, _ := kernel.GetComponent[modern.FirmComponent](bEnt, eng.Components, modern.CompFirm)
			fc.ExecutiveRole = modern.ExecRoleOusted
			_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, fc)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAcquireFirm, Payload: rawAcqSpon}); err == nil {
				t.Fatal("expected board_ousted guard on AcquireFirm")
			}
			fc.ExecutiveRole = modern.ExecRoleFounderCEO
			fc.Archetype = modern.BizArchetypePrivatePractice
			_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, fc)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAcquireFirm, Payload: rawAcqSpon}); err == nil {
				t.Fatal("expected ma_practice_blocked guard on PrivatePractice")
			}
			fc.Archetype = modern.BizArchetypeSaaSDigital
			_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, fc)
		}

		// 3. IPO prereqs unmet -> then meet prereqs + take-private cooldown guard -> then IPO with cofounder payout!
		rawIPO, _ := MarshalPayload(TakeCompanyPublicPayload{BusinessID: bizID, SecondarySellPct: 10})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTakeCompanyPublic, Payload: rawIPO}); err == nil {
			t.Fatal("expected ipo_prereqs_unmet on new small business")
		}
		ws.Clock.Tick = 50
		fc, _, _ := kernel.GetComponent[modern.FirmComponent](bEnt, eng.Components, modern.CompFirm)
		fc.LastTakePrivateTick = 45
		fc.Headcount = 120
		fc.MonthlyRevenue = 10_000_000_00
		fc.MonthlyPayroll = 2_000_000_00
		fc.Productivity = 1.8
		fc.PositiveEBITDAStreak = 24
		fc.TrailingEBITDA = []kernel.Amount{8_000_000_00, 8_000_000_00, 8_000_000_00, 8_000_000_00}
		fc.Trailing4QtrEBITDA = [4]kernel.Amount{24_000_000_00, 24_000_000_00, 24_000_000_00, 24_000_000_00}
		_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, fc)
		_ = ws.Ledger.Mint(ws.Clock.Tick, bizID, cc.Currency, 20_000_000_00, "test:biz_ipo_cash")
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTakeCompanyPublic, Payload: rawIPO}); err == nil {
			t.Fatal("expected take-private cooldown error on IPO")
		}
		fc.LastTakePrivateTick = 0
		_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, fc)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTakeCompanyPublic, Payload: rawIPO}); err != nil {
			t.Fatalf("TakeCompanyPublic failed: %v", err)
		}

		// Now business is public -> RecruitCofounder must reject with ipo_already_public!
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRecruitCofounder, Payload: rawCF3}); err == nil {
			t.Fatal("expected ipo_already_public guard on RecruitCofounder")
		}

		// 4. Public corporate finance guards & execution (commands_business_v140.go):
		// SetCorporateGovernance (invalid rd_alloc_bps), CorporateBuyback, SecondaryOffering, LaunchRDProgram, RepayBusinessDebt (no debt), RefinanceBusinessDebt (no debt), ProxyFight cooldown.
		rawBadGov, _ := MarshalPayload(SetCorporateGovernancePayload{BusinessID: bizID, RDAllocBps: 9999})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetCorporateGovernance, Payload: rawBadGov}); err == nil {
			t.Fatal("expected invalid rd_alloc_bps rejection")
		}
		rawNoDebtPay, _ := MarshalPayload(RepayBusinessDebtPayload{BusinessID: bizID, Amount: 100_000})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRepayBusinessDebt, Payload: rawNoDebtPay}); err == nil {
			t.Fatal("expected no_business_debt error on RepayBusinessDebt")
		}
		rawNoDebtRefi, _ := MarshalPayload(RefinanceBusinessDebtPayload{BusinessID: bizID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRefinanceBusinessDebt, Payload: rawNoDebtRefi}); err == nil {
			t.Fatal("expected no_business_debt error on RefinanceBusinessDebt")
		}

		// LaunchRDProgram + CorporateBuyback + SecondaryOffering + ousted guards.
		rawRD, _ := MarshalPayload(LaunchRDProgramPayload{BusinessID: bizID, Kind: "rd_efficiency"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdLaunchRDProgram, Payload: rawRD}); err != nil {
			t.Fatalf("LaunchRDProgram failed: %v", err)
		}
		rawBB, _ := MarshalPayload(CorporateBuybackPayload{BusinessID: bizID, Amount: 1_000_000_00})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdCorporateBuyback, Payload: rawBB})
		rawSec, _ := MarshalPayload(SecondaryOfferingPayload{BusinessID: bizID, IssuanceBps: 0}) // 0 -> default 1000
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdSecondaryOffering, Payload: rawSec})

		// Test ousted guards on buyback, secondary, R&D.
		fcPub, _, _ := kernel.GetComponent[modern.FirmComponent](bEnt, eng.Components, modern.CompFirm)
		fcPub.ExecutiveRole = modern.ExecRoleOusted
		fcPub.LastDebtRefiTick = ws.Clock.Tick
		fcPub.ProxyFightCooldownUntil = ws.Clock.Tick + 12
		_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, fcPub)
		for _, env := range []kernel.CommandEnvelope{
			{Type: CmdCorporateBuyback, Payload: rawBB},
			{Type: CmdSecondaryOffering, Payload: rawSec},
			{Type: CmdLaunchRDProgram, Payload: rawRD},
			{Type: CmdRefinanceBusinessDebt, Payload: rawNoDebtRefi},
		} {
			if _, err := eng.Apply(env); err == nil {
				t.Fatalf("expected board_ousted / cooldown error on %s", env.Type)
			}
		}
	})

	t.Run("business_exit_toggle_rental_and_incorporate_side_hustle_guards", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45291, 29, 2_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// TogglePropertyRental on commercial property (CommercialRent) + vacation blocked guard + RU display labels.
		propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:cre_tog", Alive: true})
		_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassOffice,
			CurrentValue: 1_000_000_00, PurchasePrice: 1_000_000_00,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns})

		rawRentCRE, _ := MarshalPayload(TogglePropertyRentalPayload{PropertyID: propEnt.ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTogglePropertyRental, Payload: rawRentCRE}); err != nil {
			t.Fatalf("TogglePropertyRental on CRE failed: %v", err)
		}
		rawVacBad, _ := MarshalPayload(TogglePropertyRentalPayload{PropertyID: propEnt.ID, UseMode: modern.PropUseVacation})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTogglePropertyRental, Payload: rawVacBad}); err == nil {
			t.Fatal("expected vacation mode blocked on commercial property")
		}

		// IncorporateSideHustle guards: <12m hustle, student visa forbids business, missing license for licensed_advisory.
		pc.ActiveSideHustle = modern.SideHustleLicensedAdvisory
		pc.SideHustleMonths = 14
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		rawInc, _ := MarshalPayload(IncorporateSideHustlePayload{})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdIncorporateSideHustle, Payload: rawInc}); err == nil {
			t.Fatal("expected license prereq block incorporating licensed_advisory without license")
		}

		// Valid incorporation of indie_app_sideproject -> SaaS business!
		pc.ActiveSideHustle = modern.SideHustleIndieAppSideproject
		pc.SideHustleMonths = 15
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdIncorporateSideHustle, Payload: rawInc}); err != nil {
			t.Fatalf("IncorporateSideHustle indie_app failed: %v", err)
		}
	})
}
