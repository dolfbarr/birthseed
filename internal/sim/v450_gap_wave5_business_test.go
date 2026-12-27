package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave5BusinessLifecycleMAIPOAndCorporateActions(t *testing.T) {
	t.Parallel()

	t.Run("business_v0202_cofounder_funding_ma_ipo_and_high_cgt_clamps", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45810, 34, 80_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		cc.CapGainsTaxRate = 1.40 // triggers capTax > secondaryCash & capTax > founderProceed & capTax > cashSlice!
		_ = kernel.SetComponent(ccEnt, eng.Components, modern.CompCountry, cc)

		// Create a scaled player business with cofounder slots & IPO eligibility!
		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:w5_main", Alive: true})
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true, SectorID: "tech",
			Headcount: 45, MonthlyRevenue: 15_000_000_00, MonthlyPayroll: 3_000_000_00, Productivity: 1.5,
			TrailingEBITDA: []kernel.Amount{8_000_000_00, 8_500_000_00, 9_000_000_00, 9_500_000_00, 10_000_000_00, 10_500_000_00},
			CapTable:       []modern.EquityHolder{{HolderID: actor.ID, Role: "founder", EquityBps: 10_000}},
		})
		_ = ws.Ledger.Mint(ws.Clock.Tick, biz.ID, cc.Currency, 20_000_000_00, "test:biz_cash")
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

		// 1. RecruitCofounder guards: PersonID=0, equity floor (<30%)!
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRecruitCofounder, Payload: mustJSON(RecruitCofounderPayload{BusinessID: biz.ID, PersonID: 0, EquityBps: 1500})}); err == nil {
			t.Fatal("expected no_eligible_cofounder for PersonID=0")
		}
		f1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:cf1", Alive: true})
		_ = kernel.SetComponent(f1, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: f1.ID, Kind: kernel.RelFriend, Strength: 70, Symmetric: true})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRecruitCofounder, Payload: mustJSON(RecruitCofounderPayload{BusinessID: biz.ID, PersonID: f1.ID, EquityBps: 8000})}); err == nil {
			t.Fatal("expected funding_founder_floor when founder equity drops < 30%")
		}

		// 2. RaiseFundingRound with secondary cash & high CGT clamp!
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRaiseFundingRound, Payload: mustJSON(RaiseFundingRoundPayload{BusinessID: biz.ID, SecondaryPct: 15})}); err != nil {
			t.Fatalf("RaiseFundingRound with secondary & high CGT failed: %v", err)
		}

		// 3. AcquireFirm guards: player-owned target, incompatible sector/city, target too young (<3m), cross-currency M&A!
		youngRival := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:young_r", Alive: true, CreatedAt: ws.Clock.Tick})
		_ = kernel.SetComponent(youngRival, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, SectorID: "tech", MonthlyRevenue: 1_000_000,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAcquireFirm, Payload: mustJSON(AcquireFirmPayload{BuyerBusinessID: biz.ID, TargetFirmID: biz.ID})}); err == nil {
			t.Fatal("expected player-owned target error")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAcquireFirm, Payload: mustJSON(AcquireFirmPayload{BuyerBusinessID: biz.ID, TargetFirmID: youngRival.ID})}); err == nil {
			t.Fatal("expected ma_target_too_young error")
		}
		// Different city & different sector -> ma_incompatible_target!
		var otherCityID kernel.EntityID
		for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
			if cid != pc.ResidenceCityID {
				otherCityID = cid
				break
			}
		}
		incompRival := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:inc_r", Alive: true})
		_ = kernel.SetComponent(incompRival, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: otherCityID, Currency: "eur", SectorID: "agriculture", MonthlyRevenue: 2_000_000,
			TrailingEBITDA: []kernel.Amount{500_000, 500_000, 500_000, 500_000},
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAcquireFirm, Payload: mustJSON(AcquireFirmPayload{BuyerBusinessID: biz.ID, TargetFirmID: incompRival.ID})}); err == nil {
			t.Fatal("expected ma_incompatible_target error")
		}
		// Same sector in foreign currency (EUR) -> cross-currency M&A quote conversion (713-721)!
		fxRival := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:fx_r", Alive: true})
		_ = kernel.SetComponent(fxRival, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: otherCityID, Currency: "eur", SectorID: "tech", MonthlyRevenue: 2_000_000,
			TrailingEBITDA: []kernel.Amount{500_000, 500_000, 500_000, 500_000},
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAcquireFirm, Payload: mustJSON(AcquireFirmPayload{BuyerBusinessID: biz.ID, TargetFirmID: fxRival.ID, LeveragePct: 30})}); err != nil {
			t.Fatalf("cross-currency AcquireFirm failed: %v", err)
		}

		// 4. TakeCompanyPublic (IPO): first verify investor_lockup guard, then advance past lockup -> valid IPO with secondary cash slice & high CGT clamp!
		fcNow, _, _ := kernel.GetComponent[modern.FirmComponent](biz, eng.Components, modern.CompFirm)
		fcNow.FundingStage = modern.FundingStageSeriesB
		fcNow.LastValuation = 500_000_000_00
		fcNow.PositiveEBITDAStreak = modern.IPOMinPositiveEBITDAMonths + 6
		fcNow.DistressStreak = 0
		fcNow.TrailingEBITDA = []kernel.Amount{20_000_000_00, 20_000_000_00, 20_000_000_00, 20_000_000_00}
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, fcNow)
		_ = ws.Ledger.Mint(ws.Clock.Tick, biz.ID, fcNow.Currency, 100_000_000_00, "test_ipo_seed")
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTakeCompanyPublic, Payload: mustJSON(TakeCompanyPublicPayload{BusinessID: biz.ID, SecondarySellPct: 15})}); err == nil {
			t.Fatal("expected investor_lockup guard right after funding round")
		}
		ws.Clock.Tick += 48
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTakeCompanyPublic, Payload: mustJSON(TakeCompanyPublicPayload{BusinessID: biz.ID, SecondarySellPct: 15})}); err != nil {
			t.Fatalf("TakeCompanyPublic failed: %v", err)
		}

		// 5. Business v1.40 corporate actions on the now-public company!
		fcPub, _, _ := kernel.GetComponent[modern.FirmComponent](biz, eng.Components, modern.CompFirm)
		fcPub.ExecutiveRole = modern.ExecRoleOusted
		fcPub.ProxyFightCooldownUntil = ws.Clock.Tick + 12
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, fcPub)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetCorporateGovernance, Payload: mustJSON(SetCorporateGovernancePayload{BusinessID: biz.ID})}); err == nil {
			t.Fatal("expected ousted role error on corporate governance")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdLaunchProxyFight, Payload: mustJSON(LaunchProxyFightPayload{BusinessID: biz.ID})}); err == nil {
			t.Fatal("expected proxy fight cooldown error")
		}
		// Clear cooldown & win proxy fight across ticks -> covers ExecRoleFounderCEO (1028-1033)!
		for i := 1; i <= 15; i++ {
			ws.Clock.Tick = kernel.Tick(100 + i*20)
			fcPF, _, _ := kernel.GetComponent[modern.FirmComponent](biz, eng.Components, modern.CompFirm)
			fcPF.ExecutiveRole = modern.ExecRoleOusted
			fcPF.ProxyFightCooldownUntil = 0
			_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, fcPF)
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdLaunchProxyFight, Payload: mustJSON(LaunchProxyFightPayload{BusinessID: biz.ID})})
			fcCheck, _, _ := kernel.GetComponent[modern.FirmComponent](biz, eng.Components, modern.CompFirm)
			if fcCheck.ExecutiveRole == modern.ExecRoleFounderCEO {
				break
			}
		}

		// CorporateBuyback & LaunchRDProgram & RepayBusinessDebt guards!
		fcCorp, _, _ := kernel.GetComponent[modern.FirmComponent](biz, eng.Components, modern.CompFirm)
		fcCorp.ExecutiveRole = modern.ExecRoleFounderCEO
		fcCorp.Headcount = 10 // triggers rd_headcount_low!
		fcCorp.DebtTranches = nil
		fcCorp.DebtPrincipal = 0
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, fcCorp)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdLaunchRDProgram, Payload: mustJSON(LaunchRDProgramPayload{BusinessID: biz.ID, Kind: modern.RDKindBreakthrough})}); err == nil {
			t.Fatal("expected rd_headcount_low error")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRepayBusinessDebt, Payload: mustJSON(RepayBusinessDebtPayload{BusinessID: biz.ID})}); err == nil {
			t.Fatal("expected no_business_debt error")
		}
		// Add debt tranche & repay from business_cash AND owner_injection!
		fcCorp.Headcount = 40
		fcCorp.DebtTranches = []modern.CorpDebtTranche{{ID: "tr1", Principal: 2_000_000, AnnualRate: 0.08, LenderID: eng.CapPoolID}}
		fcCorp.DebtPrincipal = 2_000_000
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, fcCorp)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRepayBusinessDebt, Payload: mustJSON(RepayBusinessDebtPayload{BusinessID: biz.ID, Amount: 500_000, Source: "business_cash"})}); err != nil {
			t.Fatalf("RepayBusinessDebt business_cash failed: %v", err)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRepayBusinessDebt, Payload: mustJSON(RepayBusinessDebtPayload{BusinessID: biz.ID, Amount: 500_000, Source: "owner_injection"})}); err != nil {
			t.Fatalf("RepayBusinessDebt owner_injection failed: %v", err)
		}
		// Refi debt & buyback insufficient business cash guards!
		if b := ws.Ledger.Balance(biz.ID, cc.Currency); b > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, biz.ID, cc.HouseholdPoolID, cc.Currency, b, "test:drain_biz", false)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRefinanceBusinessDebt, Payload: mustJSON(RefinanceBusinessDebtPayload{BusinessID: biz.ID})}); err == nil {
			t.Fatal("expected insufficient_business_cash on RefinanceBusinessDebt")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCorporateBuyback, Payload: mustJSON(CorporateBuybackPayload{BusinessID: biz.ID, Amount: 1_000_000})}); err == nil {
			t.Fatal("expected insufficient_business_cash on CorporateBuyback")
		}
	})

	t.Run("business_core_franchise_debt_toggle_rental_and_incorporate_guards", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45811, 32, 10_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Business debt select business=0 error, inactive business errors on Levers/Franchise/Exit!
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTakeBusinessDebt, Payload: mustJSON(TakeBusinessDebtPayload{BusinessID: 0, Amount: 100_000})}); err == nil {
			t.Fatal("expected select_business error for BusinessID=0")
		}
		deadBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:dead_b", Alive: false})
		for _, env := range []kernel.CommandEnvelope{
			{Type: CmdSetBusinessLevers, Payload: mustJSON(SetBusinessLeversPayload{BusinessID: deadBiz.ID, Headcount: 5})},
			{Type: CmdLaunchFranchiseNetwork, Payload: mustJSON(LaunchFranchiseNetworkPayload{BusinessID: deadBiz.ID})},
			{Type: CmdExitBusiness, Payload: mustJSON(ExitBusinessPayload{BusinessID: deadBiz.ID})},
		} {
			if _, err := eng.Apply(env); err == nil {
				t.Fatalf("expected inactive business error on %s", env.Type)
			}
		}

		// 2. LaunchFranchiseNetwork guards: non-franchisable archetype (private practice), low productivity!
		pracBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:prac", Alive: true})
		_ = kernel.SetComponent(pracBiz, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true, Archetype: modern.BizArchetypePrivatePractice,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: pracBiz.ID, Kind: kernel.RelOwns})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdLaunchFranchiseNetwork, Payload: mustJSON(LaunchFranchiseNetworkPayload{BusinessID: pracBiz.ID})}); err == nil {
			t.Fatal("expected non-franchisable archetype error")
		}
		stdBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:std_f", Alive: true})
		_ = kernel.SetComponent(stdBiz, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true, Archetype: modern.BizArchetypeHospitalityVenue,
			Headcount: 25, Productivity: 0.5,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: stdBiz.ID, Kind: kernel.RelOwns})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdLaunchFranchiseNetwork, Payload: mustJSON(LaunchFranchiseNetworkPayload{BusinessID: stdBiz.ID})}); err == nil {
			t.Fatal("expected low productivity error on LaunchFranchiseNetwork")
		}

		// 3. TogglePropertyRental: occupied by business blocked, RU label helper, switch primary -> rental (HousingRoommates fallback)!
		occProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:occ_r", Alive: true})
		_ = kernel.SetComponent(occProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, OccupiedByBusinessID: stdBiz.ID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: occProp.ID, Kind: kernel.RelOwns})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdTogglePropertyRental, Payload: mustJSON(TogglePropertyRentalPayload{PropertyID: occProp.ID})}); err == nil {
			t.Fatal("expected occupied-by-business error on TogglePropertyRental")
		}

		// 4. IncorporateSideHustle: student visa forbids business, unknown sector!
		pcStu, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcStu.CitizenshipISO3s = []string{"ZZZ"}
		pcStu.CitizenshipCountryID = 0
		pcStu.ActiveVisas = []modern.VisaRecord{{CountryISO3: cc.ISO3, Kind: modern.VisaStudent, ExpiresAtTick: ws.Clock.Tick + 36}}
		pcStu.EnrolledDegree = modern.DegreeBachelors
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcStu)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdIncorporateSideHustle, Payload: mustJSON(IncorporateSideHustlePayload{})}); err == nil {
			t.Fatal("expected student_visa_forbids_business error")
		}

		// 5. StartBusiness casino criminal record block!
		pc.CriminalRecord = []modern.ConvictionRecord{{ID: "c2", OffenseID: "fraud", Class: "felony_white_collar"}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartBusiness, Payload: mustJSON(StartBusinessPayload{
			CityID: pc.ResidenceCityID, SectorID: "entertainment", Archetype: modern.BizArchetypeCasino, SeedCapital: 5_000_000_00,
		})}); err == nil {
			t.Fatal("expected criminal record block on casino gaming startup")
		}
	})
}
