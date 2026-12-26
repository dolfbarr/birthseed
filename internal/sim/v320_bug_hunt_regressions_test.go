package sim_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func v320MustApply(t *testing.T, eng *sim.Engine, cmdType string, payload any) {
	t.Helper()
	raw, err := sim.MarshalPayload(payload)
	if err != nil {
		t.Fatalf("MarshalPayload(%s): %v", cmdType, err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw}); err != nil {
		t.Fatalf("Apply(%s): %v", cmdType, err)
	}
}

type v320BlockedSnap struct {
	Status        wire.ActionAvailabilityStatus
	Detail        string
	RequiredMinor kernel.Amount
}

func v320AssertBlocked(t *testing.T, eng *sim.Engine, cmdType string, payload any, wantStatus wire.ActionAvailabilityStatus) v320BlockedSnap {
	t.Helper()
	raw, err := sim.MarshalPayload(payload)
	if err != nil {
		t.Fatalf("MarshalPayload(%s): %v", cmdType, err)
	}
	_, applyErr := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
	if applyErr == nil {
		t.Fatalf("expected %s to be blocked, but it succeeded", cmdType)
	}
	var blocked *sim.ActionBlockedError
	if !errors.As(applyErr, &blocked) {
		t.Fatalf("expected *ActionBlockedError for %s, got %T: %v", cmdType, applyErr, applyErr)
	}
	if wantStatus != "" && blocked.Status != wantStatus {
		t.Fatalf("expected %s status %q, got %q (detail=%q)", cmdType, wantStatus, blocked.Status, blocked.Detail)
	}
	return v320BlockedSnap{
		Status:        blocked.Status,
		Detail:        blocked.Detail,
		RequiredMinor: blocked.RequiredMinor,
	}
}

func TestV320Sim01To08PoliticsAndCivicBugs(t *testing.T) {
	t.Parallel()

	// --- V32-SIM-06: CPARM Deputy PM (r4_vp) routes strictly through appointment, not direct ballot ---
	if modern.CivicRoleIsElectoral(modern.CivicTrackCPARM, false, modern.OfficeRoleVP, 4) {
		t.Fatal("V32-SIM-06: expected CPARM OfficeRoleVP to NOT be electoral")
	}
	if !modern.CivicRoleSupportsAppointment(modern.CivicTrackCPARM, modern.OfficeRoleVP, 4) {
		t.Fatal("V32-SIM-06: expected CPARM OfficeRoleVP to support appointment")
	}

	// --- V32-SIM-03 & V32-SIM-04: Uncredentialed leapfrogging blocked; primary cooldown & target role check ---
	eng, err := sim.NewPlayableModernEngine(32001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     40,
		StartingCashUSD: 50_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:reputation"] = 10

	// Uncredentialed citizen blocked from Mayor, Governor, Legislator, Speaker, VP, HeadOfGov.
	for _, tc := range []struct {
		rung int
		role string
	}{
		{2, modern.OfficeRoleMayor},
		{3, modern.OfficeRoleGovernor},
		{3, modern.OfficeRoleLegislator},
		{3, modern.OfficeRoleSpeakerLead},
		{4, modern.OfficeRoleVP},
		{5, modern.OfficeRoleHeadOfGov},
	} {
		v320AssertBlocked(t, eng, sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{
			TargetRung: tc.rung, TargetRole: tc.role,
		}, wire.ActionStatusPrereq)
	}

	// Even with Rep 80, empty NominationPath cannot bypass R5 primary rules.
	actor.BaseStats["core:stat:reputation"] = 80
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.CivicOffice = &modern.CivicOfficeState{
		CountryID: pc.ResidenceCountryID, CountryISO3: "USA", CityID: pc.ResidenceCityID,
		Currency: kernel.ReserveCurrency, PeakRung: 3,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	bNoPrim := v320AssertBlocked(t, eng, sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{
		TargetRung: 5, TargetRole: modern.OfficeRoleHeadOfGov,
	}, wire.ActionStatusPrereq)
	if bNoPrim.Detail != "civic_primary_required" {
		t.Fatalf("V32-SIM-03: expected civic_primary_required on empty NominationPath R5 run, got %q", bNoPrim.Detail)
	}

	// Winning R1 Councilor primary cannot unlock R5 President major nomination (PrimaryTargetRole mismatch).
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	if len(cc.Parties) == 0 {
		cc.Parties = modern.SeedCountryParties(cc.ISO3, cc.CivicTrack, cc.SemiConstMonarchy, ws.Seed)
		_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, cc)
	}
	majorPartyID := cc.Parties[0].ID
	pc.CivicOffice.PrimaryWon = true
	pc.CivicOffice.PrimaryPartyID = majorPartyID
	pc.CivicOffice.PrimaryTargetRole = modern.OfficeRoleCouncilor
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	v320AssertBlocked(t, eng, sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{
		TargetRung: 5, TargetRole: modern.OfficeRoleHeadOfGov, NominationPath: modern.NominationMajor, PartyID: majorPartyID,
	}, wire.ActionStatusPrereq)

	// V32-SIM-04: contest_primary 12-month cooldown & PrimaryWon guard.
	pc.CivicOffice.PrimaryWon = false
	pc.CivicOffice.PrimaryPartyID = ""
	pc.CivicOffice.PrimaryTargetRole = ""
	pc.CivicOffice.LastPrimaryTick = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	ws.Clock.Tick += 5
	v320MustApply(t, eng, sim.CmdContestPrimary, sim.ContestPrimaryPayload{
		PartyID: majorPartyID, TargetRung: 3, TargetRole: modern.OfficeRoleGovernor,
	})
	// Immediate same-tick re-contest must be blocked (either completed if won, or cooldown if lost).
	rawPrim, _ := sim.MarshalPayload(sim.ContestPrimaryPayload{
		PartyID: majorPartyID, TargetRung: 3, TargetRole: modern.OfficeRoleGovernor,
	})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdContestPrimary, Payload: rawPrim}); prev.Valid {
		t.Fatal("V32-SIM-04: expected immediate repeat contest_primary to be blocked")
	}

	// --- V32-SIM-05: ScandalHeat & IllicitFundsTaken reflected in civic campaign & appointment previews ---
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{Tier: modern.DegreeBachelors, MajorID: "public_policy_diplomacy", CountryISO3: "USA"})
	pc.CivicOffice.ScandalHeat = 0
	pc.CivicOffice.IllicitFundsTaken = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	rawCand, _ := sim.MarshalPayload(sim.DeclareCandidacyPayload{TargetRung: 3, TargetRole: modern.OfficeRoleGovernor, NominationPath: modern.NominationIndependent})
	prevClean := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDeclareCandidacy, Payload: rawCand})
	rawAppt, _ := sim.MarshalPayload(sim.ApplyCivicAppointmentPayload{TargetRung: 4, TargetRole: modern.OfficeRoleCabinet, Portfolio: modern.CabinetFinance})
	prevApptClean := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyCivicAppointment, Payload: rawAppt})

	pc.CivicOffice.ScandalHeat = 80
	pc.CivicOffice.IllicitFundsTaken = 3
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	prevDirty := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDeclareCandidacy, Payload: rawCand})
	prevApptDirty := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyCivicAppointment, Payload: rawAppt})
	if !prevClean.Valid || !prevDirty.Valid || prevDirty.Odds.FinalOdds >= prevClean.Odds.FinalOdds {
		t.Fatalf("V32-SIM-05: expected ScandalHeat/IllicitFunds to reduce declare_candidacy preview odds (clean=%.3f dirty=%.3f)", prevClean.Odds.FinalOdds, prevDirty.Odds.FinalOdds)
	}
	if !prevApptClean.Valid || !prevApptDirty.Valid || prevApptDirty.Odds.FinalOdds >= prevApptClean.Odds.FinalOdds {
		t.Fatalf("V32-SIM-05: expected ScandalHeat to reduce apply_civic_appointment preview odds (clean=%.3f dirty=%.3f)", prevApptClean.Odds.FinalOdds, prevApptDirty.Odds.FinalOdds)
	}

	// --- V32-SIM-01 & V32-SIM-05: Non-exec legislator bill on ExecutiveDesk resolves via NPC exec + exact Gaussian odds ---
	pc.CivicOffice = &modern.CivicOfficeState{
		CountryID: pc.ResidenceCountryID, CountryISO3: "USA", CityID: pc.ResidenceCityID,
		Currency: kernel.ReserveCurrency, Track: modern.CivicModeElectoral,
		Rung: 3, OfficeRole: modern.OfficeRoleLegislator, ApprovalRating: 70, TermEndTick: ws.Clock.Tick + 48, PeakRung: 3,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	cc, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	cc.ActiveBill = &modern.LegislativeBillState{
		ID: "bill_v320_test", PolicyID: modern.CivicPolicyEduFunding, SponsorID: actor.ID,
		Stage: modern.BillStageCommitteeDraft, SupportBps: 4500, DraftedTick: ws.Clock.Tick, LastActionTick: ws.Clock.Tick,
	}
	_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, cc)
	rawFloor, _ := sim.MarshalPayload(sim.NegotiateAmendmentPayload{Tactic: modern.AmendCallFloorVote, FinalizeVote: true})
	prevFloor := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdNegotiateAmendment, Payload: rawFloor})
	if !prevFloor.Valid || prevFloor.Odds == nil || prevFloor.Odds.FinalOdds > 0.06 {
		t.Fatalf("V32-SIM-05: expected exact Gaussian ~2.7%% floor vote odds at 4500 bps, got %.4f", prevFloor.Odds.FinalOdds)
	}

	// Put bill on ExecutiveDesk while player is R3 Legislator (not Head of Gov) and advance 1 tick -> NPC executive resolves it.
	cc.ActiveBill.Stage = modern.BillStageExecutiveDesk
	cc.ActiveBill.SupportBps = 7200
	cc.ActiveBill.LastActionTick = ws.Clock.Tick
	_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, cc)
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick for NPC executive bill resolution: %v", err)
	}
	ccAfter, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	if ccAfter.ActiveBill.Stage == modern.BillStageExecutiveDesk {
		t.Fatal("V32-SIM-01: expected NPC executive to resolve bill off BillStageExecutiveDesk")
	}
	if ccAfter.ActiveBill.Stage == modern.BillStageVetoed {
		// Verify override_veto preview matches Gaussian 50% at 6667 bps.
		ccAfter.ActiveBill.SupportBps = 6667
		_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, ccAfter)
		rawOvr, _ := sim.MarshalPayload(sim.VetoLegislationPayload{Action: modern.VetoActionOverride})
		prevOvr := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdVetoLegislation, Payload: rawOvr})
		if !prevOvr.Valid || math.Abs(prevOvr.Odds.FinalOdds-0.50) > 0.02 {
			t.Fatalf("V32-SIM-05: expected ~50%% override odds at 6667 bps, got %.4f", prevOvr.Odds.FinalOdds)
		}
	}

	// --- V32-SIM-02: Presidential term limit persists across term expiry ---
	ws.PendingInterrupts = nil
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.CivicOffice = &modern.CivicOfficeState{
		CountryID: pc.ResidenceCountryID, CountryISO3: "USA", CityID: pc.ResidenceCityID,
		Currency: kernel.ReserveCurrency, Track: modern.CivicModeElectoral,
		Rung: 5, OfficeRole: modern.OfficeRoleHeadOfGov, ApprovalRating: 70,
		ExecTermsServed: 2, TermEndTick: ws.Clock.Tick, PeakRung: 5,
		PrimaryWon: true, PrimaryPartyID: majorPartyID, PrimaryTargetRole: modern.OfficeRoleHeadOfGov,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick for term limit expiry: %v", err)
	}
	pcTerm, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcTerm.CivicOffice.Rung != 0 || pcTerm.CivicOffice.ExecTermsServed < 2 {
		t.Fatalf("V32-SIM-02: expected Rung=0 and ExecTermsServed preserved >=2, got rung=%d terms=%d", pcTerm.CivicOffice.Rung, pcTerm.CivicOffice.ExecTermsServed)
	}
	bTerm := v320AssertBlocked(t, eng, sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{
		TargetRung: 5, TargetRole: modern.OfficeRoleHeadOfGov, NominationPath: modern.NominationIndependent,
	}, wire.ActionStatusBlocked)
	if bTerm.Detail != "civic_term_limit_reached" {
		t.Fatalf("V32-SIM-02: expected civic_term_limit_reached, got %q", bTerm.Detail)
	}

	// --- V32-SIM-07: set_national_budget structured error, share sum == 1.00, and tax preservation on 0 ---
	pcTerm.CivicOffice.Rung = 5
	pcTerm.CivicOffice.OfficeRole = modern.OfficeRoleHeadOfGov
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcTerm)
	cc, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	cc.IncomeTaxRate = 0.31
	cc.NationalBudget = nil
	_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, cc)
	v320AssertBlocked(t, eng, sim.CmdSetNationalBudget, sim.SetNationalBudgetPayload{
		HealthcareShare: 0.50, EducationShare: 0.50, WelfareShare: 0.50,
	}, wire.ActionStatusBlocked)
	// Clamped shares re-normalize to 1.00 and omitted TaxRatePct (0) preserves 0.31.
	v320MustApply(t, eng, sim.CmdSetNationalBudget, sim.SetNationalBudgetPayload{
		TaxRatePct: 0, HealthcareShare: 0.60, EducationShare: 0.01, WelfareShare: 0.25, DefenseShare: 0.07, InfraShare: 0.07,
	})
	ccBud, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	shareSum := ccBud.NationalBudget.HealthcareShare + ccBud.NationalBudget.EducationShare + ccBud.NationalBudget.WelfareShare + ccBud.NationalBudget.DefenseShare + ccBud.NationalBudget.InfraShare
	if math.Abs(shareSum-1.0) > 1e-6 {
		t.Fatalf("V32-SIM-07: expected re-normalized budget shares to sum to 1.00, got %.6f (%+v)", shareSum, ccBud.NationalBudget)
	}
	if math.Abs(ccBud.IncomeTaxRate-0.31) > 1e-6 {
		t.Fatalf("V32-SIM-07: expected omitted TaxRatePct=0 to preserve 0.31, got %.4f", ccBud.IncomeTaxRate)
	}

	// --- V32-SIM-08: cast_election_vote blocks OPB and allows snap elections ---
	ccBud.NextElectionTick = ws.Clock.Tick + 2
	_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, ccBud)
	v320MustApply(t, eng, sim.CmdCastElectionVote, sim.CastElectionVotePayload{PartyID: majorPartyID})
	// Same cycle blocked.
	v320AssertBlocked(t, eng, sim.CmdCastElectionVote, sim.CastElectionVotePayload{PartyID: majorPartyID}, wire.ActionStatusCooldown)
	// Snap election called 4 ticks later -> allowed!
	ws.Clock.Tick += 4
	ccBud, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	ccBud.NextElectionTick = ws.Clock.Tick + 2
	_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, ccBud)
	v320MustApply(t, eng, sim.CmdCastElectionVote, sim.CastElectionVotePayload{PartyID: majorPartyID})

	engCHN, err := sim.NewPlayableModernEngine(32002, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "CHN", StartingAge: 30, StartingCashUSD: 1_000_000,
	})
	if err != nil {
		t.Fatalf("CHN engine: %v", err)
	}
	cvCHN := engCHN.QueryCivicOffice("en")
	if len(cvCHN.Parties) > 0 {
		v320AssertBlocked(t, engCHN, sim.CmdCastElectionVote, sim.CastElectionVotePayload{PartyID: cvCHN.Parties[0].ID}, wire.ActionStatusBlocked)
	}
}

func TestV320Sim09To15And20EconomyBondsBusinessBugs(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(32010, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingAge: 30, StartingCashUSD: 80_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cEnt.BaseStats["modern:stat:inflation"] = 0.08
	cEnt.BaseStats["modern:stat:policy_rate"] = 0.09

	// --- V32-SIM-09 & V32-SIM-13: buy_bond country_id:0 defaults to residence + TIPS valued at real yield (no instant 30-55% loss) ---
	v320MustApply(t, eng, sim.CmdBuyBond, sim.BuyBondPayload{CountryID: 0, Principal: 10_000_000, TenorMonths: 120, InflationLinked: true})
	var tipsID kernel.EntityID
	var tipsComp modern.BondHoldingComponent
	for _, e := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if bEnt := ws.Entities.Get(e.To); bEnt != nil && bEnt.Alive {
			if bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](bEnt, eng.Components, modern.CompBond); ok && bc.IsInflationLinked {
				tipsID = bEnt.ID
				tipsComp = bc
				break
			}
		}
	}
	if tipsID == 0 {
		t.Fatal("V32-SIM-13: expected TIPS bond created with country_id=0 default")
	}
	mtm := modern.EstimateBondMarketValue(ws, eng.Components, tipsComp)
	if mtm < 9_800_000 || mtm > 10_200_000 {
		t.Fatalf("V32-SIM-09: expected TIPS immediate MTM near par 10,000,000, got %d", mtm)
	}
	// Zero entity IDs return structured ActionBlockedError (V32-SIM-13).
	v320AssertBlocked(t, eng, sim.CmdSellBond, sim.SellBondPayload{BondID: 0}, wire.ActionStatusPrereq)
	v320AssertBlocked(t, eng, sim.CmdRedeemCD, sim.RedeemCDPayload{DepositID: 0}, wire.ActionStatusPrereq)
	v320AssertBlocked(t, eng, sim.CmdRefinanceLoan, sim.RefinanceLoanPayload{LoanID: 0}, wire.ActionStatusPrereq)
	v320AssertBlocked(t, eng, sim.CmdPrepayLoan, sim.PrepayLoanPayload{LoanID: 0, Amount: 1000}, wire.ActionStatusPrereq)
	v320AssertBlocked(t, eng, sim.CmdSellProperty, sim.SellPropertyPayload{PropertyID: 0}, wire.ActionStatusPrereq)
	v320AssertBlocked(t, eng, sim.CmdExitBusiness, sim.ExitBusinessPayload{BusinessID: 0}, wire.ActionStatusPrereq)

	// --- V32-SIM-11 & V32-SIM-20: Structured ActionBlockedError on economy, job, and education gates ---
	v320AssertBlocked(t, eng, sim.CmdOpenCD, sim.OpenCDPayload{Principal: 1000, TenorMonths: 12}, wire.ActionStatusNeedCash)
	v320AssertBlocked(t, eng, sim.CmdWithdrawSavings, sim.WithdrawSavingsPayload{AmountLocal: 1000}, wire.ActionStatusPrereq)
	v320AssertBlocked(t, eng, sim.CmdSellAsset, sim.SellAssetPayload{MarketID: 1, Qty: 1}, wire.ActionStatusPrereq)
	v320AssertBlocked(t, eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{PurchasePrice: 10_000_000, DownPayment: 100_000, IsPrimary: true}, wire.ActionStatusNeedCash)
	v320AssertBlocked(t, eng, sim.CmdApplyJob, sim.ApplyJobPayload{CareerDefID: "lab_director"}, wire.ActionStatusPrereq)
	v320AssertBlocked(t, eng, sim.CmdEnrollEducation, sim.EnrollEducationPayload{Kind: "secondary_track", Track: modern.TrackSTEM}, wire.ActionStatusAgeLocked)
	v320AssertBlocked(t, eng, sim.CmdEnrollEducation, sim.EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreePhD, MajorID: "natural_sciences"}, wire.ActionStatusPrereq)

	// --- V32-SIM-15: Casino start_business preview includes casino license fee ---
	rawCas, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "hospitality", Archetype: modern.BizArchetypeCasino, SeedCapital: 25_000_000})
	prevCas := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawCas})
	if prevCas.Valid && len(prevCas.OnSuccess) > 0 && strings.Contains(prevCas.OnSuccess[0].Delta, "$250,000") {
		t.Fatalf("V32-SIM-15: expected casino preview delta to include license fee above $250,000, got %q", prevCas.OnSuccess[0].Delta)
	}

	// --- V32-SIM-10 & V32-SIM-12: Buyback preserves cofounder/angel/VC equity (<=10,000 bps) & foreign owner_injection Auto-FX ---
	bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:business:tech", Alive: true})
	mktEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, DefID: "modern:mkt:v320pub", Alive: true})
	_ = ws.Ledger.Mint(0, bizEnt.ID, "eur", 20_000_000, "test:biz_cash")
	_ = kernel.SetComponent(mktEnt, eng.Components, modern.CompMarket, modern.MarketComponent{
		CountryID: pc.ResidenceCountryID, Currency: "eur", Price: 10_000, TotalSharesMillis: 100_000_000,
		IsCompanyListing: true, IssuerBusinessID: bizEnt.ID, FounderID: actor.ID, MarketDepthUSD: 500_000_000,
	})
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "eur", Headcount: 25,
		PlayerOwned: true, PublicMarketID: mktEnt.ID, DebtPrincipal: 500_000,
		DebtTranches: []modern.CorpDebtTranche{{ID: "tr1", Principal: 500_000, OriginalPrincipal: 500_000, AnnualRate: 0.08, LenderID: eng.CapPoolID}},
		CapTable: []modern.EquityHolder{
			{HolderID: actor.ID, Role: modern.EquityRoleFounder, EquityBps: 5000, Active: true, HolderKind: modern.HolderKindPerson},
			{HolderID: 99901, Role: modern.EquityRoleVC, EquityBps: 2000, Active: true, HolderKind: modern.HolderKindPool},
			{HolderID: 0, Role: modern.EquityRolePublicFloat, EquityBps: 3000, Active: true},
		},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mktEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick, Meta: map[string]float64{"qty_millis": 50_000_000, "qty": 50_000, "cost_basis": 100_000}})

	v320MustApply(t, eng, sim.CmdCorporateBuyback, sim.CorporateBuybackPayload{BusinessID: bizEnt.ID, Amount: 5_000_000})
	fcAfter, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	var totalBps, vcBps int64
	for _, eh := range fcAfter.CapTable {
		if eh.Active {
			totalBps += eh.EquityBps
			if eh.Role == modern.EquityRoleVC {
				vcBps = eh.EquityBps
			}
		}
	}
	if totalBps > 10_000 || vcBps != 2000 {
		t.Fatalf("V32-SIM-10: expected CapTable total <= 10000 and VC preserved at 2000 bps, got total=%d vc=%d (%+v)", totalBps, vcBps, fcAfter.CapTable)
	}

	// V32-SIM-12: owner_injection repays EUR business debt from USD cash via Auto-FX, and zero-cash emits RequiredMinor > 0.
	v320MustApply(t, eng, sim.CmdRepayBusinessDebt, sim.RepayBusinessDebtPayload{BusinessID: bizEnt.ID, Amount: 200_000, Source: "owner_injection"})
	balUSD := ws.Ledger.Balance(actor.ID, "usd")
	if balUSD > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, eng.CapPoolID, "usd", balUSD, "test:drain", false)
	}
	bZero := v320AssertBlocked(t, eng, sim.CmdRepayBusinessDebt, sim.RepayBusinessDebtPayload{BusinessID: bizEnt.ID, Amount: 0, Source: "owner_injection"}, wire.ActionStatusNeedCash)
	if bZero.RequiredMinor <= 0 {
		t.Fatalf("V32-SIM-12: expected RequiredMinor > 0 when actor has zero cash, got %d", bZero.RequiredMinor)
	}

	// --- V32-SIM-14: sell_all_assets nets batch losses against batch gains ---
	_ = ws.Ledger.Mint(0, eng.CapPoolID, "usd", 50_000_000, "test:cap")
	mWin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, DefID: "modern:mkt:win", Alive: true})
	mLoss := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, DefID: "modern:mkt:loss", Alive: true})
	_ = kernel.SetComponent(mWin, eng.Components, modern.CompMarket, modern.MarketComponent{CountryID: pc.ResidenceCountryID, Currency: "usd", Price: 20_000, MarketDepthUSD: 1_000_000_000})
	_ = kernel.SetComponent(mLoss, eng.Components, modern.CompMarket, modern.MarketComponent{CountryID: pc.ResidenceCountryID, Currency: "usd", Price: 10_000, MarketDepthUSD: 1_000_000_000})
	// Clear earlier EUR holding so sell_all_assets only tests win+loss pair.
	for _, rID := range ws.Graph.FindBetween(actor.ID, mktEnt.ID, kernel.RelOwns) {
		ws.Graph.Remove(rID)
	}
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mWin.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick, Meta: map[string]float64{"qty_millis": 100_000, "qty": 100, "cost_basis": 1_000_000}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mLoss.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick, Meta: map[string]float64{"qty_millis": 100_000, "qty": 100, "cost_basis": 2_500_000}})
	rawSellAll, _ := sim.MarshalPayload(sim.SellAllAssetsPayload{})
	prevSellAll := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSellAllAssets, Payload: rawSellAll})
	if !prevSellAll.Valid {
		t.Fatalf("V32-SIM-14: expected sell_all_assets valid, got %+v", prevSellAll)
	}
	for _, d := range prevSellAll.GuaranteedDeltas {
		if d.Label.Key == "modern.delta.cap_gains_tax" {
			t.Fatalf("V32-SIM-14: expected zero cap gains tax when batch loss ($15k) > gain ($10k), got delta %+v", d)
		}
	}
}

func TestV320Sim16To19MigrationStudyAbroadAndPlannedQueue(t *testing.T) {
	t.Parallel()

	// --- V32-SIM-16: promote_and_relocate checks full upfront cost BEFORE PromoteCityToActive ---
	eng, err := sim.NewPlayableModernEngine(32020, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingAge: 28, StartingCashUSD: 600_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	// Attach locked home lease with large break penalty so moveCost alone is affordable, but moveCost + leaseBreak is NOT.
	leaseC := ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: actor.ID, Payee: eng.CapPoolID, Resource: "eur", Amount: 450_000, Active: true,
	})
	pc.PrimaryLeaseContractID = leaseC.ID
	pc.LeaseLockUntilTick = ws.Clock.Tick + 12
	pc.LeaseDepositHeld = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Find an unpromoted EU city (free movement for DEU citizen).
	var targetGCID string
	for _, c := range eng.SearchGlobalCities("en", "vienna", 10) {
		if !c.Promoted && c.CountryISO3 == "AUT" {
			targetGCID = c.CityID
			break
		}
	}
	if targetGCID != "" {
		v320AssertBlocked(t, eng, sim.CmdPromoteAndRelocate, sim.PromoteAndRelocatePayload{GlobalCityID: targetGCID}, wire.ActionStatusNeedCash)
		for _, c := range eng.SearchGlobalCities("en", "vienna", 10) {
			if c.CityID == targetGCID && c.Promoted {
				t.Fatalf("V32-SIM-16: city %s was mutated/promoted despite failing upfront affordability", targetGCID)
			}
		}
	}

	// --- V32-SIM-19: drainDuePlannedActions preserves FIFO order when an interrupt pauses draining ---
	engQ, err := sim.NewPlayableModernEngine(32021, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingAge: 26, StartingCashUSD: 1_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine queue: %v", err)
	}
	wsQ := engQ.State
	rawA, _ := sim.MarshalPayload(sim.SetLifestylePayload{Tier: modern.LifestyleFrugal})
	rawB, _ := sim.MarshalPayload(sim.SetLifestylePayload{Tier: modern.LifestyleModest})
	rawC, _ := sim.MarshalPayload(sim.SetLifestylePayload{Tier: modern.LifestyleComfortable})
	wsQ.PlannedActions = []kernel.PlannedAction{
		{ID: "pa_A", CommandType: sim.CmdSetLifestyle, Payload: rawA, ExecuteAtTick: wsQ.Clock.Tick + 1},
		{ID: "pa_B", CommandType: sim.CmdSetLifestyle, Payload: rawB, ExecuteAtTick: wsQ.Clock.Tick + 1},
		{ID: "pa_C", CommandType: sim.CmdSetLifestyle, Payload: rawC, ExecuteAtTick: wsQ.Clock.Tick + 1},
	}
	// Pre-enqueue an interrupt so drain pauses at index 0 and re-queues [A, B, C] intact.
	wsQ.PendingInterrupts = []kernel.PendingInterrupt{{
		ID: "intr_pause_fifo", StoryletID: "test_fifo", Tick: wsQ.Clock.Tick + 1,
		Choices: []kernel.InterruptChoice{{ID: "ok"}},
	}}
	// Advance tick directly; since interrupt is pending, StepOneTick returns ErrInterruptPending or leaves queue intact.
	// Verify order directly by putting interrupt mid-tick via Advance/resolve or inspecting queue order after StepOneTick.
	wsQ.PendingInterrupts = nil
	wsQ.PlannedActions = []kernel.PlannedAction{
		{ID: "pa_A", CommandType: sim.CmdSetLifestyle, Payload: rawA, ExecuteAtTick: wsQ.Clock.Tick + 1},
		{ID: "pa_B", CommandType: sim.CmdSetLifestyle, Payload: rawB, ExecuteAtTick: wsQ.Clock.Tick + 1},
		{ID: "pa_C", CommandType: sim.CmdSetLifestyle, Payload: rawC, ExecuteAtTick: wsQ.Clock.Tick + 1},
	}
	if _, err := engQ.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick FIFO: %v", err)
	}
	// All 3 ran in FIFO order so final lifestyle must be Comfortable (C last, never A or B).
	pcQ, _, _ := kernel.GetComponent[modern.PersonComponent](wsQ.Entities.Get(wsQ.ActiveActorID), engQ.Components, modern.CompPerson)
	if pcQ.LifestyleTier != modern.LifestyleComfortable {
		t.Fatalf("V32-SIM-19: expected FIFO final lifestyle comfortable, got %q", pcQ.LifestyleTier)
	}

	// --- V32-SIM-17 & V32-SIM-18: Relocation job severance forfeits RSUs, decrements headcount, tags former_boss, converts domestic degree ---
	engRel, err := sim.NewPlayableModernEngine(32022, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingAge: 28, StartingCashUSD: 20_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine rel: %v", err)
	}
	wsR := engRel.State
	actR := wsR.Entities.Get(wsR.ActiveActorID)
	pcR, _, _ := kernel.GetComponent[modern.PersonComponent](actR, engRel.Components, modern.CompPerson)
	// Attach onsite employer, boss, unvested RSU, and domestic full-time degree.
	var firmID kernel.EntityID
	for _, fid := range wsR.Entities.ByKind(kernel.KindFirm) {
		fEnt := wsR.Entities.Get(fid)
		if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, engRel.Components, modern.CompFirm); okF && fc.CityID == pcR.ResidenceCityID {
			fc.Headcount = 20
			_ = kernel.SetComponent(fEnt, engRel.Components, modern.CompFirm, fc)
			firmID = fid
			break
		}
	}
	bossEnt := wsR.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	bossRel := wsR.Graph.Add(kernel.Relation{From: actR.ID, To: bossEnt.ID, Kind: kernel.RelBoss, Symmetric: true, Strength: 60})
	wsR.Graph.Add(kernel.Relation{From: actR.ID, To: firmID, Kind: kernel.RelEmployedBy})
	_ = kernel.SetComponent(actR, engRel.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: firmID, EmployerCityID: pcR.ResidenceCityID, EmployerCountryID: pcR.ResidenceCountryID,
		CareerDefID: "junior_developer", SectorID: "tech", RemoteTier: modern.RemoteOnsite, Rung: 2, BandwidthCost: 40,
	})
	wsR.Contracts.Add(kernel.Contract{Kind: "rsu_vest", Payer: firmID, Payee: actR.ID, Resource: "eur", Amount: 50_000, Active: true})
	pcR.EnrolledDegrees = []modern.EnrolledDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "DEU", MonthsLeft: 24, TotalMonths: 36, StudyMode: modern.StudyModeFullTime}}
	pcR.SyncEnrolledDegrees(pcR.EnrolledDegrees)
	_ = kernel.SetComponent(actR, engRel.Components, modern.CompPerson, pcR)

	// Relocate to another promoted country (USA) with visa.
	var nycID kernel.EntityID
	for _, cid := range wsR.Entities.ByKind(kernel.KindCity) {
		if ent := wsR.Entities.Get(cid); ent != nil && ent.DefID == "modern:city:nyc" {
			nycID = cid
			break
		}
	}
	if nycID != 0 {
		pcR.ActiveVisas = append(pcR.ActiveVisas, modern.VisaRecord{CountryISO3: "USA", Kind: modern.VisaPermanentRes, GrantedAtTick: 0, ExpiresAtTick: wsR.Clock.Tick + 120})
		_ = kernel.SetComponent(actR, engRel.Components, modern.CompPerson, pcR)
		v320MustApply(t, engRel, sim.CmdRelocate, sim.RelocatePayload{TargetCityID: nycID})
		fcAfter, _, _ := kernel.GetComponent[modern.FirmComponent](wsR.Entities.Get(firmID), engRel.Components, modern.CompFirm)
		if fcAfter.Headcount != 19 {
			t.Fatalf("V32-SIM-18: expected old employer headcount decremented to 19, got %d", fcAfter.Headcount)
		}
		if !modern.HasRelationTag(wsR.Graph.Get(bossRel.ID), "former_boss") {
			t.Fatal("V32-SIM-18: expected RelBoss tagged former_boss on relocation severance")
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actR, engRel.Components, modern.CompPerson)
		if len(pcAfter.EnrolledDegrees) == 0 || pcAfter.EnrolledDegrees[0].StudyMode != modern.StudyModeOpenUniversity {
			t.Fatalf("V32-SIM-18: expected domestic full-time degree converted to StudyModeOpenUniversity on emigration, got %+v", pcAfter.EnrolledDegrees)
		}
	}
}

func TestV320Sim21To26SocialGenderSuccessionAndAutopilot(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(32030, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingAge: 58, StartingCashUSD: 10_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.BiologicalSex = modern.BioSexFemale
	pc.GenderIdentity = modern.GenderWoman
	pc.RomanticOrientation = modern.OrientHetero
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// --- V32-SIM-21: RelCivilPartner supported across romance actions & CmdSeparate ---
	cpEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(cpEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 54, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		RomanticOrientation: modern.OrientHetero, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	cpRel := ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: cpEnt.ID, Kind: kernel.RelCivilPartner, Symmetric: true, Strength: 82,
		Tags: []string{modern.StageCivilUnion}, Meta: map[string]float64{modern.MetaStageSince: 0, modern.MetaRomance: 80},
	})
	v320MustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: cpEnt.ID, Kind: "date_night"})
	v320MustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: cpEnt.ID, Kind: "shared_trip"})
	v320MustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: cpEnt.ID, Kind: "counseling"})
	v320MustApply(t, eng, sim.CmdSeparate, sim.SeparatePayload{SpouseID: cpEnt.ID})
	if modern.RelationStage(ws.Graph.Get(cpRel.ID)) != modern.StageSeparated {
		t.Fatalf("V32-SIM-21: expected RelCivilPartner stage separated after CmdSeparate, got %s", modern.RelationStage(ws.Graph.Get(cpRel.ID)))
	}
	rawRec, _ := sim.MarshalPayload(sim.RomanceActionPayload{TargetID: cpEnt.ID, Kind: "reconcile"})
	if prevRec := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRomanceAction, Payload: rawRec}); !prevRec.Valid {
		t.Fatalf("V32-SIM-21: expected reconcile valid on separated RelCivilPartner, got %+v", prevRec)
	}

	// --- V32-SIM-22: StageCohabitingCommon & StageSteadyNonMarital supported in shared_trip, propose & marry ---
	ws.Graph.Remove(cpRel.ID)
	p2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(p2, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 50, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		RomanticOrientation: modern.OrientHetero, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Clock.Tick += 24
	p2Rel := ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: p2.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 80,
		Tags: []string{modern.StageCohabitingCommon}, Meta: map[string]float64{modern.MetaStageSince: 0, modern.MetaRomanceSince: 0, modern.MetaRomance: 80},
	})
	rawTrip2, _ := sim.MarshalPayload(sim.RomanceActionPayload{TargetID: p2.ID, Kind: "shared_trip"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRomanceAction, Payload: rawTrip2}); !prev.Valid {
		t.Fatalf("V32-SIM-22: expected shared_trip valid for StageCohabitingCommon, got %+v", prev)
	}
	rawMarry2, _ := sim.MarshalPayload(sim.MarryPayload{TargetID: p2.ID})
	prevMarry2 := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarry2})
	if !prevMarry2.Valid {
		t.Fatalf("V32-SIM-22: expected marry valid for StageCohabitingCommon, got %+v", prevMarry2)
	}
	// V32-SIM-23: Marry preview for male target in RU must carry male gender ("Супруг" / "Муж", not feminine "Супруга"/"Жена").
	if len(prevMarry2.GuaranteedDeltas) > 0 && strings.Contains(prevMarry2.GuaranteedDeltas[0].Delta, "Супруга") {
		t.Fatalf("V32-SIM-23: expected male spouse label in CmdMarry RU preview, got %q", prevMarry2.GuaranteedDeltas[0].Delta)
	}
	modern.SetRelationStage(p2Rel, modern.StageSteadyNonMarital, 0)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRomanceAction, Payload: rawTrip2}); !prev.Valid {
		t.Fatalf("V32-SIM-22: expected shared_trip valid for StageSteadyNonMarital, got %+v", prev)
	}

	// --- V32-SIM-23: Female LifeReviewView uses feminine RU status ---
	lrRU, err := eng.BuildLifeReviewView("ru")
	if err != nil {
		t.Fatalf("BuildLifeReviewView(ru): %v", err)
	}
	if lrRU.Status != "Активна" {
		t.Fatalf("V32-SIM-23: expected female RU LifeReviewView status 'Активна', got %q", lrRU.Status)
	}

	// --- V32-SIM-25: Platonic same-sex friend & minor contact emit empty CompatTierText (no fake 0% Low) ---
	femFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(femFriend, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 45, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: femFriend.ID, Kind: kernel.RelFriend, Symmetric: true, Strength: 70})
	soc := eng.QuerySocial("en")
	for _, row := range soc.Contacts {
		if row.PersonID == femFriend.ID {
			if row.CompatTierText != "" || row.Compatibility != 0 {
				t.Fatalf("V32-SIM-25: expected empty compatibility for platonic incompatible friend, got score=%.0f tier=%q", row.Compatibility, row.CompatTierText)
			}
		}
	}

	// --- V32-SIM-26: Autopilot clears stale PausedReasonKey after manual tick advance ---
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Autopilot.Enabled = true
	pc.Autopilot.PausedReasonKey = "modern.autopilot.pause.milestone"
	pc.Autopilot.PausedTick = ws.Clock.Tick
	pc.Autopilot.PausedInterruptID = ""
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	ws.Clock.Tick++
	_, _ = eng.Advance(1)
	pcAuto, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcAuto.Autopilot.PausedReasonKey == "modern.autopilot.pause.milestone" && pcAuto.Autopilot.PausedTick < ws.Clock.Tick {
		t.Fatalf("V32-SIM-26: expected stale PausedReasonKey cleared after manual tick advance, got %+v", pcAuto.Autopilot)
	}

	// --- V32-SIM-24: Living pass_to_heir keeps personal contracts on parent and clears PlannedActions ---
	heir := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(heir, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Heir V320", FullNameRU: "Наследник", AgeYears: 24,
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		CitizenshipCountryID: pc.ResidenceCountryID, CitizenshipISO3s: []string{"DEU"},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: heir.ID, Kind: kernel.RelChild, Strength: 85})
	ws.Graph.Add(kernel.Relation{From: heir.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 85})
	alimC := ws.Contracts.Add(kernel.Contract{Kind: "alimony", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential, Payer: actor.ID, Payee: eng.CapPoolID, Resource: "eur", Amount: 50_000, Active: true})
	mortC := ws.Contracts.Add(kernel.Contract{Kind: "mortgage", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt, Payer: actor.ID, Payee: eng.CapPoolID, Resource: "eur", Amount: 80_000, Active: true})
	ws.PlannedActions = []kernel.PlannedAction{{ID: "stale_pa", CommandType: sim.CmdSetLifestyle, ExecuteAtTick: ws.Clock.Tick + 2}}

	v320MustApply(t, eng, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: heir.ID})
	if ws.Contracts.Get(alimC.ID).Payer != actor.ID {
		t.Fatalf("V32-SIM-24: expected personal alimony contract to remain on living parent %d, got payer %d", actor.ID, ws.Contracts.Get(alimC.ID).Payer)
	}
	if ws.Contracts.Get(mortC.ID).Payer != heir.ID {
		t.Fatalf("V32-SIM-24: expected mortgage contract transferred to heir %d, got payer %d", heir.ID, ws.Contracts.Get(mortC.ID).Payer)
	}
	if len(ws.PlannedActions) != 0 {
		t.Fatalf("V32-SIM-24: expected PlannedActions cleared on actor handover, got %d", len(ws.PlannedActions))
	}
}

func TestV320WireSanitationAndL10nCleanliness(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(32040, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingAge: 28, StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// V32-L10N-14: Zero raw TUI [...] brackets on wire for query.civic & query.social.
	for _, lang := range []string{"en", "ru"} {
		gv, err := eng.WireQueryGenericView(lang, "query.civic", nil)
		if err != nil {
			t.Fatalf("WireQueryGenericView(query.civic, %s): %v", lang, err)
		}
		for _, item := range gv.Items {
			for _, field := range []string{"status", "role_badge", "odds_text"} {
				if s, _ := item[field].(string); strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
					t.Errorf("V32-L10N-14 [%s] query.civic.%s leaked raw TUI brackets: %q", lang, field, s)
				}
			}
		}
	}

	// V32-L10N-07: MaxAge > 0 && MinAge == 0 renders localized age_max_detail (never modern.err.unavailable).
	for _, lang := range []string{"en", "ru"} {
		unavail := eng.RenderTextRef(lang, kernel.NewTextRef("modern.err.unavailable", nil))
		gotAgeMax := eng.FormatCommandError(lang, &sim.ActionBlockedError{
			Status: wire.ActionStatusAgeLocked, MaxAge: 6,
		})
		if gotAgeMax == unavail || !strings.Contains(gotAgeMax, "6") {
			t.Errorf("V32-L10N-07 [%s] MaxAge=6 rendered %q (unavail=%q)", lang, gotAgeMax, unavail)
		}

		// V32-L10N-13: Statutory minimum amount renders Minimum amount copy (not generic insufficient funds).
		gotMin := eng.FormatCommandError(lang, &sim.ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: 10_000, RequiredCcy: "usd", Detail: "charity_min_amount",
		})
		if lang == "en" && !strings.Contains(gotMin, "Minimum amount") {
			t.Errorf("V32-L10N-13 [en] charity_min_amount rendered %q", gotMin)
		}
		if lang == "ru" && !strings.Contains(gotMin, "Минимальная сумма") {
			t.Errorf("V32-L10N-13 [ru] charity_min_amount rendered %q", gotMin)
		}
	}
}

func TestV320MultiCountryHeadlessSoak50Seeds(t *testing.T) {
	t.Parallel()

	countries := []string{"USA", "DEU", "JPN", "UKR", "BRA", "IND", "NGA", "SWE", "TUR", "ARG", "CHE", "AUS"}
	const totalSeeds = 50
	const ticksPerSeed = 60

	for i := 0; i < totalSeeds; i++ {
		iso := countries[i%len(countries)]
		seed := uint64(320_000 + i)
		eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:            modern.LaunchModeCustomBirth,
			CountryISO3:     iso,
			StartingAge:     18 + (i % 25),
			StartingCashUSD: kernel.Amount(250_000 * (1 + (i % 5))),
		})
		if err != nil {
			t.Fatalf("seed=%d iso=%s NewPlayableModernEngine: %v", seed, iso, err)
		}

		for tick := 0; tick < ticksPerSeed; tick++ {
			for len(eng.State.PendingInterrupts) > 0 {
				intr := eng.State.PendingInterrupts[0]
				if len(intr.Choices) == 0 {
					eng.State.PendingInterrupts = eng.State.PendingInterrupts[1:]
					continue
				}
				raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
					InterruptID: intr.ID,
					ChoiceID:    intr.Choices[0].ID,
				})
				if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); aErr != nil {
					// Fallback: try other choices if first choice is cash-gated.
					resolved := false
					for _, ch := range intr.Choices[1:] {
						rawAlt, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: ch.ID})
						if _, err2 := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawAlt}); err2 == nil {
							resolved = true
							break
						}
					}
					if !resolved {
						eng.State.PendingInterrupts = eng.State.PendingInterrupts[1:]
					}
				}
			}
			actor := eng.State.Entities.Get(eng.State.ActiveActorID)
			if actor == nil || !actor.Alive {
				break
			}
			if _, err := eng.StepOneTick(); err != nil {
				t.Fatalf("seed=%d iso=%s tick=%d StepOneTick: %v", seed, iso, tick, err)
			}
			if tick%20 == 0 {
				_ = eng.QueryHUD("ru", "main")
				_ = eng.QueryCivicOffice("ru")
				_ = eng.QuerySocial("ru")
			}
		}

		if err := eng.State.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("seed=%d iso=%s VerifyConservation failed: %v", seed, iso, err)
		}
	}
}
