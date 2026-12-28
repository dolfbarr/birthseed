package sim_test

import (
	"encoding/json"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV500CommandsFullBranchCoverage(t *testing.T) {
	t.Parallel()

	// 1. Invalid JSON & underage gates across all 10 v5.0.0 commands.
	engMinor, err := sim.NewPlayableModernEngine(500901, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 10,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(minor): %v", err)
	}
	allV500Cmds := []string{
		sim.CmdFileDiscriminationClaim,
		sim.CmdUndergroundStudy,
		sim.CmdSetWorkSchedule,
		sim.CmdManageHealthCoverage,
		sim.CmdSetStudentLoanPlan,
		sim.CmdApplyHukouPoints,
		sim.CmdApplyPublicHousingQueue,
		sim.CmdWithdrawFrozenDeposit,
		sim.CmdRequestSpouseEAD,
		sim.CmdRequestHagueConsent,
	}
	for _, cmd := range allV500Cmds {
		if prev := engMinor.Preview("en", kernel.CommandEnvelope{Type: cmd, Payload: json.RawMessage("{")}); prev.Valid {
			t.Fatalf("%s: expected invalid JSON rejected", cmd)
		}
		if prev := engMinor.Preview("en", kernel.CommandEnvelope{Type: cmd, Payload: json.RawMessage("{}")}); prev.Valid {
			t.Fatalf("%s: expected age-10 minor rejected", cmd)
		}
	}

	// 2. USA adult: discrimination claim (incarcerated, docket full, bad axis/domain, low cash, classroom mode),
	//    health coverage (COBRA without separation vs recent layoff), student loan plan (contract outflow + ActiveICLLoans),
	//    public housing (eu_social_housing blocked in USA, student_coop blocked unenrolled),
	//    frozen deposit (default full amount & empty currency), spouse EAD (low cash), Hague consent (denied branch).
	engUS, err := sim.NewPlayableModernEngine(500902, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 28, StartingCashUSD: 0,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(USA): %v", err)
	}
	engUS.SetContentFilter(modern.ContentFilterClassroom)
	engUS.SetLeaveOutFrightening(true)
	ws := engUS.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engUS.Components, modern.CompPerson)

	// Incarcerated gate on discrimination claim & underground study.
	pc.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actor, engUS.Components, modern.CompPerson, pc)
	for _, cmd := range []string{sim.CmdFileDiscriminationClaim, sim.CmdUndergroundStudy} {
		if prev := engUS.Preview("en", kernel.CommandEnvelope{Type: cmd, Payload: json.RawMessage("{}")}); prev.Valid {
			t.Fatalf("%s: expected incarcerated blocked", cmd)
		}
	}
	pc.LegalStatus = modern.LegalStatusClean

	// Docket full gate.
	pc.ActiveCivilCases = make([]modern.CivilLawsuit, modern.MaxActiveCivilCases)
	_ = kernel.SetComponent(actor, engUS.Components, modern.CompPerson, pc)
	if prev := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFileDiscriminationClaim, Payload: json.RawMessage("{}")}); prev.Valid {
		t.Fatal("expected civil docket full blocked")
	}
	pc.ActiveCivilCases = nil
	_ = kernel.SetComponent(actor, engUS.Components, modern.CompPerson, pc)

	// Invalid axis & invalid domain.
	rawBadAxis, _ := sim.MarshalPayload(sim.FileDiscriminationClaimPayload{Axis: "invalid_axis"})
	if prev := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFileDiscriminationClaim, Payload: rawBadAxis}); prev.Valid {
		t.Fatal("expected invalid bias axis rejected")
	}
	rawBadDom, _ := sim.MarshalPayload(sim.FileDiscriminationClaimPayload{Axis: modern.BiasAxisSexism, TargetDomain: "mars"})
	if prev := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFileDiscriminationClaim, Payload: rawBadDom}); prev.Valid {
		t.Fatal("expected invalid claim domain rejected")
	}

	// Drain cash to trigger insufficient funds on RetainCounsel=true and request_spouse_ead.
	curBal := ws.Ledger.Balance(actor.ID, "usd")
	if curBal > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, engUS.CapPoolID, "usd", curBal, "test:drain", false)
	}
	rawRetain, _ := sim.MarshalPayload(sim.FileDiscriminationClaimPayload{Axis: modern.BiasAxisAgeism, TargetDomain: "employment", RetainCounsel: true})
	if prev := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFileDiscriminationClaim, Payload: rawRetain}); prev.Valid {
		t.Fatal("expected insufficient cash for retained counsel")
	}
	// Employed + classroom-safe discrimination claim (empty axis/domain defaults).
	var firmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		firmID = fid
		break
	}
	_ = kernel.SetComponent(actor, engUS.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: firmID, SectorID: "tech", Rung: 2, MonthlySalary: 500_000, Currency: "usd", TenureMonths: 24,
	})
	_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, "usd", 5_000_000, "test:fund")
	if _, err := engUS.Apply(kernel.CommandEnvelope{Type: sim.CmdFileDiscriminationClaim, Payload: json.RawMessage("{}")}); err != nil {
		t.Fatalf("classroom-safe default discrimination claim failed: %v", err)
	}

	// COBRA requires recent layoff when COBRAMonthsLeft == 0, then succeeds after recent layoff.
	rawCobra, _ := sim.MarshalPayload(sim.ManageHealthCoveragePayload{PlanKind: modern.HealthCoverageCOBRA})
	if prev := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdManageHealthCoverage, Payload: rawCobra}); prev.Valid {
		t.Fatal("expected COBRA blocked without separation")
	}
	ws.Clock.Tick = 10
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, engUS.Components, modern.CompPerson)
	pc.LastLayoffTick = 8
	pc.COBRAMonthsLeft = 0
	_ = kernel.SetComponent(actor, engUS.Components, modern.CompPerson, pc)
	if _, err := engUS.Apply(kernel.CommandEnvelope{Type: sim.CmdManageHealthCoverage, Payload: rawCobra}); err != nil {
		t.Fatalf("COBRA after recent layoff failed: %v", err)
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, engUS.Components, modern.CompPerson)
	if pc.COBRAMonthsLeft != modern.COBRAMaxWindowMonth {
		t.Fatalf("expected COBRAMonthsLeft=%d, got %d", modern.COBRAMaxWindowMonth, pc.COBRAMonthsLeft)
	}

	// Student loan via active contract outflow + ActiveICLLoans update in Execute.
	ws.Contracts.Add(kernel.Contract{
		Kind:   "student_loan_gov",
		Payer:  actor.ID,
		Payee:  engUS.CapPoolID,
		Active: true,
	})
	rawIDR, _ := sim.MarshalPayload(sim.SetStudentLoanPlanPayload{Plan: modern.StudentLoanPlanIDR10Pct})
	if _, err := engUS.Apply(kernel.CommandEnvelope{Type: sim.CmdSetStudentLoanPlan, Payload: rawIDR}); err != nil {
		t.Fatalf("set_student_loan_plan via contract outflow failed: %v", err)
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, engUS.Components, modern.CompPerson)
	pc.ActiveICLLoans = []modern.ActiveICLLoan{{RemainingPrincipal: 2_000_000, Currency: "usd", RepaymentPlan: modern.StudentLoanPlanStandard}}
	_ = kernel.SetComponent(actor, engUS.Components, modern.CompPerson, pc)
	rawPSLF, _ := sim.MarshalPayload(sim.SetStudentLoanPlanPayload{Plan: modern.StudentLoanPlanPSLF})
	if _, err := engUS.Apply(kernel.CommandEnvelope{Type: sim.CmdSetStudentLoanPlan, Payload: rawPSLF}); err != nil {
		t.Fatalf("set_student_loan_plan with ActiveICLLoans failed: %v", err)
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, engUS.Components, modern.CompPerson)
	if pc.ActiveICLLoans[0].RepaymentPlan != modern.StudentLoanPlanPSLF {
		t.Fatalf("expected ActiveICLLoans updated to pslf_public, got %q", pc.ActiveICLLoans[0].RepaymentPlan)
	}

	// Public housing errors in USA: eu_social_housing unavailable, student_coop requires enrollment.
	rawEU, _ := sim.MarshalPayload(sim.ApplyPublicHousingQueuePayload{Scheme: modern.PublicHousingEUSocial})
	if prev := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyPublicHousingQueue, Payload: rawEU}); prev.Valid {
		t.Fatal("expected eu_social_housing blocked in USA")
	}
	rawCoop, _ := sim.MarshalPayload(sim.ApplyPublicHousingQueuePayload{Scheme: modern.PublicHousingStudentCo})
	if prev := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyPublicHousingQueue, Payload: rawCoop}); prev.Valid {
		t.Fatal("expected student_coop blocked when not enrolled")
	}

	// Frozen deposit cash-out with AmountLocal=0 (full balance) and empty FrozenDepositCurrency (falls back to cc.Currency).
	pc.FrozenDepositLocal = 200_000
	pc.FrozenDepositCurrency = ""
	_ = kernel.SetComponent(actor, engUS.Components, modern.CompPerson, pc)
	rawFullFD, _ := sim.MarshalPayload(sim.WithdrawFrozenDepositPayload{AmountLocal: 0, AcceptHaircut: true})
	if _, err := engUS.Apply(kernel.CommandEnvelope{Type: sim.CmdWithdrawFrozenDeposit, Payload: rawFullFD}); err != nil {
		t.Fatalf("withdraw_frozen_deposit full balance fallback failed: %v", err)
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, engUS.Components, modern.CompPerson)
	if pc.FrozenDepositLocal != 0 {
		t.Fatalf("expected FrozenDepositLocal=0 after full cash-out, got %d", pc.FrozenDepositLocal)
	}

	// RequestSpouseEAD insufficient cash path.
	curBal = ws.Ledger.Balance(actor.ID, "usd")
	if curBal > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, engUS.CapPoolID, "usd", curBal, "test:drain2", false)
	}
	pc.ActiveVisas = []modern.VisaRecord{{CountryISO3: "USA", Kind: modern.VisaSpouseFamily, ExpiresAtTick: ws.Clock.Tick + 24}}
	pc.TrailingSpouseEADActive = false
	_ = kernel.SetComponent(actor, engUS.Components, modern.CompPerson, pc)
	if prev := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestSpouseEAD, Payload: json.RawMessage("{}")}); prev.Valid {
		t.Fatal("expected request_spouse_ead blocked with 0 cash")
	}

	// Hague consent denied branch: low-trust co-parent + iterate ticks until denial triggers.
	coParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child, engUS.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 6})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: coParent.ID, Kind: kernel.RelExSpouse, Strength: 0})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 80, Meta: map[string]float64{"coparent_id": float64(coParent.ID)}})
	deniedObserved := false
	for tick := kernel.Tick(20); tick < 60; tick++ {
		ws.Clock.Tick = tick
		pcLoop, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engUS.Components, modern.CompPerson)
		pcLoop.HagueConsentObtained = false
		_ = kernel.SetComponent(actor, engUS.Components, modern.CompPerson, pcLoop)
		rawH, _ := sim.MarshalPayload(sim.RequestHagueConsentPayload{TargetISO3: "CAN"})
		if _, err := engUS.Apply(kernel.CommandEnvelope{Type: sim.CmdRequestHagueConsent, Payload: rawH}); err != nil {
			t.Fatalf("request_hague_consent failed: %v", err)
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engUS.Components, modern.CompPerson)
		if !pcAfter.HagueConsentObtained {
			deniedObserved = true
			break
		}
	}
	if !deniedObserved {
		t.Fatal("expected Hague consent denial branch to execute across ticks with low co-parent trust")
	}

	// 3. AFG female: underground_study default channel (classroom safe -> detectProb=0) + non-classroom patrol disruption.
	engAFG, err := sim.NewPlayableModernEngine(500903, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "AFG", StartingAge: 18, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(AFG): %v", err)
	}
	engAFG.SetContentFilter(modern.ContentFilterClassroom)
	if _, err := engAFG.Apply(kernel.CommandEnvelope{Type: sim.CmdUndergroundStudy, Payload: json.RawMessage("{}")}); err != nil {
		t.Fatalf("classroom-safe default underground_study failed: %v", err)
	}
	engAFG.SetContentFilter(modern.ContentFilterStandard)
	engAFG.SetLeaveOutFrightening(false)
	disrupted := false
	for tick := kernel.Tick(1); tick < 120; tick++ {
		engAFG.State.Clock.Tick = tick
		beforeStress := engAFG.State.Entities.Get(engAFG.State.ActiveActorID).BaseStats["core:stat:stress"]
		if _, err := engAFG.Apply(kernel.CommandEnvelope{Type: sim.CmdUndergroundStudy, Payload: json.RawMessage(`{"channel":"home_circle"}`)}); err != nil {
			t.Fatalf("underground_study tick %d failed: %v", tick, err)
		}
		afterStress := engAFG.State.Entities.Get(engAFG.State.ActiveActorID).BaseStats["core:stat:stress"]
		if afterStress > beforeStress {
			disrupted = true
			break
		}
	}
	if !disrupted {
		t.Fatal("expected underground_study patrol disruption branch to trigger across 120 ticks")
	}

	// 4. CHN rural hukou: insufficient points error + explicit TargetCityID + employed tenure bonus.
	engCHN, err := sim.NewPlayableModernEngine(500904, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "CHN", StartingAge: 24, StartingEducation: 20,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(CHN): %v", err)
	}
	wsC := engCHN.State
	actorC := wsC.Entities.Get(wsC.ActiveActorID)
	pcC, _, _ := kernel.GetComponent[modern.PersonComponent](actorC, engCHN.Components, modern.CompPerson)
	pcC.SocialStratum = modern.StratumCHNHukouRural
	_ = kernel.SetComponent(actorC, engCHN.Components, modern.CompPerson, pcC)
	actorC.BaseStats["core:stat:education"] = 20

	var altCityID kernel.EntityID
	for _, cid := range wsC.Entities.ByKind(kernel.KindCity) {
		if cid != pcC.ResidenceCityID {
			altCityID = cid
			break
		}
	}
	rawInsuff, _ := sim.MarshalPayload(sim.ApplyHukouPointsPayload{TargetCityID: altCityID})
	if prev := engCHN.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyHukouPoints, Payload: rawInsuff}); prev.Valid {
		t.Fatal("expected hukou points insufficient with edu=20 and 0 tenure")
	}
	// Now grant employment tenure & high education to pass with explicit TargetCityID.
	_ = kernel.SetComponent(actorC, engCHN.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 1, SectorID: "tech", Rung: 2, TenureMonths: 60,
	})
	actorC.BaseStats["core:stat:education"] = 90
	pcC.Degrees = []string{modern.DegreeBachelors, modern.DegreeMasters}
	_ = kernel.SetComponent(actorC, engCHN.Components, modern.CompPerson, pcC)
	if _, err := engCHN.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyHukouPoints, Payload: rawInsuff}); err != nil {
		t.Fatalf("apply_hukou_points with explicit target city and employment failed: %v", err)
	}
}
