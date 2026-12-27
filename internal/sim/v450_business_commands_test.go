package sim

import (
	"errors"
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450BusinessCommandsV0202AndV140(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45040, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     32,
		StartingCashUSD: 25_000_000_00,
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

	// Helpers: isActiveSittingJudge, resolveBusinessGeo, eligibleCofounderRelation, clampIntRange, businessInterruptCostLocal.
	if isActiveSittingJudge(nil, nil) {
		t.Fatal("isActiveSittingJudge(nil,nil) = true")
	}
	_, _, _ = eng.resolveBusinessGeo(ws, 0)
	if _, ok := eligibleCofounderRelation(nil, actor.ID, actor.ID); ok {
		t.Fatal("eligibleCofounderRelation self should be false")
	}
	if clampIntRange(1, 5, 10) != 5 || clampIntRange(20, 5, 10) != 10 {
		t.Fatal("clampIntRange mismatch")
	}
	if amt, _, _ := eng.businessInterruptCostLocal(ws, kernel.PendingInterrupt{StoryletID: "biz_cofounder_dispute", Amount: 50_000, Resource: cc.Currency}, "buyout"); amt != 50_000 {
		t.Fatalf("businessInterruptCostLocal = %d want 50000", amt)
	}

	// 1. CmdStartBusiness: guards (bad JSON, underage, bad city, casino criminal record) + valid startup.
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdStartBusiness, Payload: []byte("{bad")}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bad JSON StartBusiness = %v", err)
	}
	pc.AgeYears = 16
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if err := apply(CmdStartBusiness, StartBusinessPayload{CityID: pc.ResidenceCityID, SectorID: "tech", SeedCapital: 5_000_000}); err == nil {
		t.Fatal("expected underage block on StartBusiness")
	}
	pc.AgeYears = 32
	pc.ChronicBurnout = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if err := apply(CmdStartBusiness, StartBusinessPayload{CityID: 999999, SectorID: "tech", SeedCapital: 5_000_000}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bad city StartBusiness = %v", err)
	}
	// Loop tick until probabilistic StartBusiness succeeds so downstream business commands execute on a real firm.
	var bizID kernel.EntityID
	for tick := kernel.Tick(1); tick <= 20 && bizID == 0; tick++ {
		ws.Clock.Tick = tick
		_ = apply(CmdStartBusiness, StartBusinessPayload{CityID: pc.ResidenceCityID, SectorID: "tech", SeedCapital: 10_000_000, HireManager: true})
		for _, e := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			ent := ws.Entities.Get(e.To)
			if ent != nil && ent.Alive && ent.Kind == kernel.KindBusiness {
				bizID = ent.ID
				break
			}
		}
	}
	if bizID == 0 {
		t.Fatal("expected player-owned business after StartBusiness")
	}

	// 2. CmdSetBusinessLevers, CmdTakeBusinessDebt, CmdLaunchFranchiseNetwork, CmdIncorporateSideHustle guards.
	if err := apply(CmdSetBusinessLevers, SetBusinessLeversPayload{BusinessID: bizID, ReinvestLever: math.NaN()}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("NaN reinvest expected ErrInvalidCommand, got %v", err)
	}
	if err := apply(CmdSetBusinessLevers, SetBusinessLeversPayload{BusinessID: bizID, Headcount: 10, PricingLever: 0.10, MarketingLever: 0.1, ReinvestLever: 0.25, HasGM: true}); err != nil {
		t.Fatalf("CmdSetBusinessLevers failed: %v", err)
	}
	if err := apply(CmdTakeBusinessDebt, TakeBusinessDebtPayload{BusinessID: bizID, Amount: -10}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("negative debt = %v", err)
	}
	_ = apply(CmdTakeBusinessDebt, TakeBusinessDebtPayload{BusinessID: bizID, Amount: 500_000})
	_ = apply(CmdLaunchFranchiseNetwork, LaunchFranchiseNetworkPayload{BusinessID: bizID})
	_ = apply(CmdIncorporateSideHustle, IncorporateSideHustlePayload{})

	// 3. CmdRecruitCofounder & QueryEligibleCofounders & resolveBusinessStoryletChoice.
	cofEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:cof", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Cofounder"), "ru": kernel.StrParam("Сооснователь")}),
	})
	_ = kernel.SetComponent(cofEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 31, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID, FullNameEN: "Cofounder", FullNameRU: "Сооснователь",
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: cofEnt.ID, Kind: kernel.RelFriend, Strength: 75})
	if rows := eng.QueryEligibleCofounders("en", bizID); len(rows) == 0 {
		t.Fatal("expected eligible cofounder row")
	}
	if err := apply(CmdRecruitCofounder, RecruitCofounderPayload{BusinessID: bizID, PersonID: cofEnt.ID, EquityBps: 500}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("EquityBps 500 expected ErrInvalidCommand, got %v", err)
	}
	if err := apply(CmdRecruitCofounder, RecruitCofounderPayload{BusinessID: bizID, PersonID: cofEnt.ID, EquityBps: 2000}); err != nil {
		t.Fatalf("CmdRecruitCofounder failed: %v", err)
	}
	// Duplicate cofounder guard.
	if err := apply(CmdRecruitCofounder, RecruitCofounderPayload{BusinessID: bizID, PersonID: cofEnt.ID, EquityBps: 2000}); err == nil {
		t.Fatal("expected already_cofounder error")
	}
	// Co-founder dispute storylet: buyout unaffordable -> compromise, and pre-cliff part_ways.
	ctx := &kernel.TickContext{State: ws}
	eng.resolveBusinessStoryletChoice(ctx, kernel.PendingInterrupt{
		StoryletID: "biz_cofounder_dispute", TargetID: bizID, SecondaryTargetID: cofEnt.ID, Amount: 999_999_999_999, Resource: cc.Currency,
	}, "buyout")
	eng.resolveBusinessStoryletChoice(ctx, kernel.PendingInterrupt{
		StoryletID: "biz_cofounder_dispute", TargetID: bizID, SecondaryTargetID: cofEnt.ID,
	}, "part_ways")

	// 4. CmdRaiseFundingRound, CmdAcquireFirm (guards & QueryAcquirableFirms), CmdTakeCompanyPublic.
	bizEnt := ws.Entities.Get(bizID)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	fc.Headcount = 35
	fc.MonthlyRevenue = 10_000_000
	fc.MonthlyPayroll = 2_000_000
	fc.TrailingEBITDA = []kernel.Amount{6_000_000, 6_500_000, 7_000_000, 7_500_000, 8_000_000, 8_500_000}
	fc.LastValuation = 150_000_000
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fc)
	_ = ws.Ledger.Mint(ws.Clock.Tick, bizID, cc.Currency, 50_000_000, "test:biz_cash")

	_ = eng.QueryAcquirableFirms("en", 0)
	_ = eng.QueryAcquirableFirms("en", bizID)
	_ = apply(CmdAcquireFirm, AcquireFirmPayload{BuyerBusinessID: bizID, TargetFirmID: 0})
	_ = apply(CmdRaiseFundingRound, RaiseFundingRoundPayload{BusinessID: bizID, SecondaryPct: 10})

	// Clear investor lockup & satisfy IPO prereqs (EV >= $50M, 24m+ profit) -> take company public!
	ws.Clock.Tick += 48
	fc, _, _ = kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	fc.Headcount = 60
	fc.PositiveEBITDAStreak = modern.IPOMinPositiveEBITDAMonths + 2
	fc.MonthlyRevenue = 300_000_000
	fc.MonthlyPayroll = 40_000_000
	fc.TrailingEBITDA = []kernel.Amount{
		150_000_000, 150_000_000, 150_000_000, 150_000_000, 150_000_000, 150_000_000,
		150_000_000, 150_000_000, 150_000_000, 150_000_000, 150_000_000, 150_000_000,
	}
	fc.InvestorLockUntil = 0
	for i := range fc.CapTable {
		fc.CapTable[i].LockupUntil = 0
	}
	fc.LastValuation = 80_000_000_00
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fc)
	_ = ws.Ledger.Mint(ws.Clock.Tick, bizID, cc.Currency, 60_000_000_00, "test:biz_ipo_cash")
	if err := apply(CmdTakeCompanyPublic, TakeCompanyPublicPayload{BusinessID: bizID, SecondarySellPct: 15}); err != nil {
		t.Fatalf("CmdTakeCompanyPublic failed: %v", err)
	}
	// Already public guard.
	if err := apply(CmdTakeCompanyPublic, TakeCompanyPublicPayload{BusinessID: bizID}); err == nil {
		t.Fatal("expected already public error")
	}

	// 5. Corporate Governance v140: SetCorporateGovernance, CorporateBuyback, SecondaryOffering, LaunchRDProgram, RepayBusinessDebt, RefinanceBusinessDebt, LaunchProxyFight, TakePrivateLBO.
	_ = apply(CmdSetCorporateGovernance, SetCorporateGovernancePayload{BusinessID: bizID, ExecutiveRole: "bogus"})
	_ = apply(CmdSetCorporateGovernance, SetCorporateGovernancePayload{BusinessID: bizID, ExecutiveRole: modern.ExecRoleFounderCEO, DividendPayoutBps: 9000})
	if err := apply(CmdSetCorporateGovernance, SetCorporateGovernancePayload{
		BusinessID: bizID, ExecutiveRole: modern.ExecRoleFounderCEO, DividendPayoutBps: 2500, RDAllocBps: 800,
	}); err != nil {
		t.Fatalf("CmdSetCorporateGovernance failed: %v", err)
	}

	// Buyback & Secondary Offering.
	_ = apply(CmdCorporateBuyback, CorporateBuybackPayload{BusinessID: bizID, Amount: 1}) // too small
	_ = apply(CmdCorporateBuyback, CorporateBuybackPayload{BusinessID: bizID, Amount: 2_000_000})
	_ = apply(CmdCorporateBuyback, CorporateBuybackPayload{BusinessID: bizID, Amount: 2_000_000})  // cooldown
	_ = apply(CmdSecondaryOffering, SecondaryOfferingPayload{BusinessID: bizID, IssuanceBps: 100}) // invalid
	_ = apply(CmdSecondaryOffering, SecondaryOfferingPayload{BusinessID: bizID, IssuanceBps: 1000})
	_ = apply(CmdSecondaryOffering, SecondaryOfferingPayload{BusinessID: bizID, IssuanceBps: 1000}) // cooldown

	// Launch R&D program (AdjacentSKU, Breakthrough, unknown).
	_ = apply(CmdLaunchRDProgram, LaunchRDProgramPayload{BusinessID: bizID, Kind: "bogus"})
	_ = apply(CmdLaunchRDProgram, LaunchRDProgramPayload{BusinessID: bizID, Kind: modern.RDKindAdjacentSKU})
	_ = apply(CmdLaunchRDProgram, LaunchRDProgramPayload{BusinessID: bizID, Kind: modern.RDKindBreakthrough})

	// Legacy business debt repayment + tranche refinancing.
	fc, _, _ = kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	fc.DebtPrincipal = 1_000_000
	fc.DebtTranches = nil
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fc)
	ws.Contracts.Add(kernel.Contract{Kind: "corp_interest", Payer: bizID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 5_000, Active: true})
	_ = apply(CmdRepayBusinessDebt, RepayBusinessDebtPayload{BusinessID: bizID, Source: "bad"})
	_ = apply(CmdRepayBusinessDebt, RepayBusinessDebtPayload{BusinessID: bizID, Amount: 1_000_000, Source: "business_cash"})

	// Multi-tranche debt refinance + repay 2nd tranche.
	fc, _, _ = kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	fc.DebtPrincipal = 2_000_000
	fc.DebtTranches = []modern.CorpDebtTranche{
		{ID: "tr1", Kind: "term_loan", Principal: 1_000_000, OriginalPrincipal: 1_000_000, AnnualRate: 0.08},
		{ID: "tr2", Kind: "term_loan", Principal: 1_000_000, OriginalPrincipal: 1_000_000, AnnualRate: 0.09},
	}
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fc)
	_ = apply(CmdRefinanceBusinessDebt, RefinanceBusinessDebtPayload{BusinessID: bizID, TrancheID: "missing"})
	_ = apply(CmdRefinanceBusinessDebt, RefinanceBusinessDebtPayload{BusinessID: bizID, TrancheID: "tr2", NewTermMonths: 12})
	_ = apply(CmdRepayBusinessDebt, RepayBusinessDebtPayload{BusinessID: bizID, TrancheID: "tr2", Amount: 500_000, Source: "owner_injection"})

	// Proxy fight (board control intact guard, then high board pressure -> execute).
	_ = apply(CmdLaunchProxyFight, LaunchProxyFightPayload{BusinessID: bizID})
	fc, _, _ = kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	fc.BoardPressure = 85
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fc)
	_ = apply(CmdLaunchProxyFight, LaunchProxyFightPayload{BusinessID: bizID})

	// Take Private LBO & ExitBusiness.
	_ = apply(CmdTakePrivateLBO, TakePrivateLBOPayload{BusinessID: bizID, LeveragePct: 40})
	_ = apply(CmdExitBusiness, ExitBusinessPayload{BusinessID: bizID})
}
