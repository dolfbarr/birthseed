package sim_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func mustApplyV500(t *testing.T, eng *sim.Engine, cmdType string, payload any) {
	t.Helper()
	raw, err := sim.MarshalPayload(payload)
	if err != nil {
		t.Fatalf("marshal %s: %v", cmdType, err)
	}
	env := kernel.CommandEnvelope{Type: cmdType, Payload: raw}
	prevEN := eng.Preview("en", env)
	prevRU := eng.Preview("ru", env)
	if !prevEN.Valid || !prevRU.Valid {
		t.Fatalf("expected valid preview for %s: en=%+v ru=%+v", cmdType, prevEN, prevRU)
	}
	if _, err := eng.Apply(env); err != nil {
		t.Fatalf("apply %s: %v", cmdType, err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation after %s: %v", cmdType, err)
	}
}

func TestV500UnifiedSalaryCalibrationUkraineDeveloperNoLowball(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(500101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "UKR",
		StartingAge:       26,
		StartingEducation: 85,
		StartingCashUSD:   500_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(UKR): %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{
		Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "UKR",
	})
	pc.JobSearchActive = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Verify vacancy listing + ApplyJob preview calibrate UKR tech developer well above unrealistic 80 EUR/mo.
	ch := eng.QueryCharacter("en")
	if len(ch.Careers) == 0 {
		t.Fatal("expected job search careers in UKR")
	}
	rawApply, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "software_engineer"})
	prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawApply})
	if !prev.Valid {
		// Fall back to junior_developer if software_engineer requires extra rung/exp.
		rawApply, _ = sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "junior_developer"})
		prev = eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawApply})
	}
	if !prev.Valid {
		t.Fatalf("expected valid UKR developer apply preview, got %+v", prev)
	}
	if prev.Odds == nil || prev.Odds.FinalOdds <= 0 {
		t.Fatalf("expected valid odds breakdown, got %+v", prev.Odds)
	}
	// Check raw domain formula on Kyiv city wage in USD equivalent (>= $700/mo, never $80/mo).
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	city, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity)
	ctryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ctryEnt, eng.Components, modern.CompCountry)
	salLocal := modern.ComputeJobOfferSalary(modern.JobOfferSalaryInput{
		MedianFormalWage: city.MedianFormalWage,
		GDPPerCapUSD:     cc.GDPPerCapitaUSD,
		SectorID:         "tech",
		Rung:             2,
		WageMult:         1.6,
		IsMNC:            true,
		Scale:            modern.NominalScale(cc.CPIIndex, ws.RedenomFactor[cc.Currency]),
	})
	salUSD := modern.ConvertCurrencyFX(ws, salLocal, cc.Currency, kernel.ReserveCurrency)
	if salUSD < 100_000 { // >= $1,000/mo in cents
		t.Fatalf("expected calibrated UKR developer offer >= $1,000/mo, got %d cents", salUSD)
	}
}

func TestV500DiscriminationClaimClassroomModeAndZeroStatMutation(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(500102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       54,
		StartingEducation: 85,
		StartingCashUSD:   5_000_000,
		BiologicalSex:     modern.BioSexFemale,
		GenderIdentity:    modern.GenderWoman,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.SetContentFilter(modern.ContentFilterClassroom)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pcBefore, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	innBefore := pcBefore.Innate

	// Preview job application in classroom mode -> verify documentary framing note present & zero innate stat mutation.
	rawApply, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "junior_developer"})
	prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawApply})
	if prev.Odds != nil {
		foundDocNote := false
		for _, f := range prev.Odds.Factors {
			if f.Source.Key == modern.ClassroomDocumentaryFramingKey {
				foundDocNote = true
				break
			}
		}
		if !foundDocNote {
			t.Fatalf("expected classroom documentary note in OddsBreakdownDTO factors, got %+v", prev.Odds.Factors)
		}
	}

	// File discrimination claim via CmdFileDiscriminationClaim.
	mustApplyV500(t, eng, sim.CmdFileDiscriminationClaim, sim.FileDiscriminationClaimPayload{
		Axis:          modern.BiasAxisAgeism,
		TargetDomain:  "employment",
		RetainCounsel: true,
	})
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcAfter.Innate != innBefore {
		t.Fatalf("innate stats mutated: before=%+v after=%+v", innBefore, pcAfter.Innate)
	}
	if len(pcAfter.ActiveCivilCases) != 1 || pcAfter.ActiveCivilCases[0].Kind != modern.CivilKindDiscrimination {
		t.Fatalf("expected active discrimination_claim civil case, got %+v", pcAfter.ActiveCivilCases)
	}

	// Step forward to resolve civil case.
	for range 4 {
		eng.State.PendingInterrupts = nil
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick: %v", err)
		}
	}
	pcDone, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pcDone.CivilHistory) == 0 || pcDone.CivilHistory[0].Kind != modern.CivilKindDiscrimination {
		t.Fatalf("expected resolved discrimination claim in CivilHistory, got %+v", pcDone.CivilHistory)
	}

	// Verify invalid axis and invalid domain return clean localized errors.
	for _, bad := range []sim.FileDiscriminationClaimPayload{
		{Axis: "unknown_axis"},
		{Axis: modern.BiasAxisSexism, TargetDomain: "mars"},
	} {
		rawBad, _ := sim.MarshalPayload(bad)
		pBad := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdFileDiscriminationClaim, Payload: rawBad})
		if pBad.Valid || strings.TrimSpace(pBad.ErrorText) == "" {
			t.Fatalf("expected blocked RU error for %+v, got %+v", bad, pBad)
		}
	}
}

func TestV500AFGFemaleEduBanAndUndergroundStudy(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(500103, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "AFG",
		StartingAge:       19,
		StartingEducation: 55,
		StartingCashUSD:   500_000,
		BiologicalSex:     modern.BioSexFemale,
		GenderIdentity:    modern.GenderWoman,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(AFG): %v", err)
	}
	// Formal university degree enrollment must be blocked with modern.err.female_edu_banned.
	rawUni, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind:       "degree",
		DegreeTier: modern.DegreeBachelors,
		MajorID:    "cs_ict",
	})
	prevUni := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawUni})
	if prevUni.Valid {
		t.Fatal("expected AFG female formal university enrollment blocked")
	}
	ov := eng.WireOverview("en", "tl_v500")
	if !ov.FemaleEduBanned || !ov.GuardianshipActive {
		t.Fatalf("expected OverviewDTO FemaleEduBanned & GuardianshipActive true in AFG, got %+v", ov)
	}

	// Underground study must succeed and increase Education & UndergroundStudyCount.
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	eduBefore := actor.BaseStats["core:stat:education"]
	mustApplyV500(t, eng, sim.CmdUndergroundStudy, sim.UndergroundStudyPayload{
		Channel: modern.UndergroundChannelForeignCorrespondenc,
	})
	if actor.BaseStats["core:stat:education"] <= eduBefore {
		t.Fatalf("expected education gain from underground_study: before=%.2f after=%.2f", eduBefore, actor.BaseStats["core:stat:education"])
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.UndergroundStudyCount != 1 {
		t.Fatalf("expected UndergroundStudyCount=1, got %d", pc.UndergroundStudyCount)
	}
}

func TestV500WorkScheduleCOBRAStudentLoanPlanAndFertilityCryo(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(500104, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       31,
		StartingEducation: 82,
		StartingCashUSD:   5_000_000,
		BiologicalSex:     modern.BioSexFemale,
		GenderIdentity:    modern.GenderWoman,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(USA): %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Give actor an active job + student loan + recent layoff window so all 3 commands exercise cleanly.
	var firmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		firmID = fid
		break
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID:        firmID,
		EmployerCityID:    pc.ResidenceCityID,
		EmployerCountryID: pc.ResidenceCountryID,
		CareerDefID:       "software_engineer",
		SectorID:          "tech",
		TrackID:           "tech",
		Rung:              2,
		MonthlySalary:     800_000,
		BaseMonthlySalary: 800_000,
		Currency:          "usd",
		BandwidthCost:     45,
	})
	pc.LastLayoffTick = 1
	pc.COBRAMonthsLeft = modern.COBRAMaxWindowMonth
	pc.PendingStudentLoans = append(pc.PendingStudentLoans, modern.DeferredStudentLoan{
		Principal: 4_000_000, Currency: "usd", AnnualRate: 0.055, TermMonths: 120, DegreeTier: modern.DegreeBachelors,
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// 1. Set WorkFTEBps to 60%.
	mustApplyV500(t, eng, sim.CmdSetWorkSchedule, sim.SetWorkSchedulePayload{FTEPct: 60})
	// 2. Manage Health Coverage (COBRA -> ACA).
	mustApplyV500(t, eng, sim.CmdManageHealthCoverage, sim.ManageHealthCoveragePayload{PlanKind: modern.HealthCoverageCOBRA})
	mustApplyV500(t, eng, sim.CmdManageHealthCoverage, sim.ManageHealthCoveragePayload{PlanKind: modern.HealthCoverageACAMarketplace})
	// 3. Set Student Loan Plan to PSLF.
	mustApplyV500(t, eng, sim.CmdSetStudentLoanPlan, sim.SetStudentLoanPlanPayload{Plan: modern.StudentLoanPlanPSLF})
	// 4. Preserve Fertility -> stores FertilityCryoAge == 31.
	mustApplyV500(t, eng, sim.CmdFamilyPlan, sim.FamilyPlanPayload{Kind: "preserve_fertility"})

	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcAfter.WorkFTEBps != 6_000 || pcAfter.COBRACoverageKind != modern.HealthCoverageACAMarketplace ||
		pcAfter.StudentLoanRepaymentPlan != modern.StudentLoanPlanPSLF || !pcAfter.FertilityPreserved || pcAfter.FertilityCryoAge != 31 {
		t.Fatalf("unexpected v5.0.0 state after commands: %+v", pcAfter)
	}
	ov := eng.WireOverview("en", "tl_v500")
	if ov.WorkFTEPct != 60 || ov.COBRACoverageKind != modern.HealthCoverageACAMarketplace || ov.StudentLoanPlan != modern.StudentLoanPlanPSLF {
		t.Fatalf("unexpected OverviewDTO fields: %+v", ov)
	}
}

func TestV500HukouHDBBTOLollarFXAndRelCousin(t *testing.T) {
	t.Parallel()
	// 1. China Hukou Rural -> Urban conversion via points.
	engCHN, err := sim.NewPlayableModernEngine(500105, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                  modern.LaunchModeCustomBirth,
		CountryISO3:           "CHN",
		StartingAge:           28,
		StartingEducation:     90,
		StartingCashUSD:       2_000_000,
		SocialStratumOverride: modern.StratumCHNHukouRural,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(CHN): %v", err)
	}
	actorCHN := engCHN.State.Entities.Get(engCHN.State.ActiveActorID)
	pcCHN, _, _ := kernel.GetComponent[modern.PersonComponent](actorCHN, engCHN.Components, modern.CompPerson)
	pcCHN.EarnedDegrees = append(pcCHN.EarnedDegrees, modern.EarnedDegree{Tier: modern.DegreePhD, MajorID: "cs_ict", CountryISO3: "CHN"})
	pcCHN.HukouPoints = 40
	_ = kernel.SetComponent(actorCHN, engCHN.Components, modern.CompPerson, pcCHN)
	mustApplyV500(t, engCHN, sim.CmdApplyHukouPoints, sim.ApplyHukouPointsPayload{})
	pcCHNAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actorCHN, engCHN.Components, modern.CompPerson)
	if pcCHNAfter.SocialStratum != modern.StratumCHNHukouUrban {
		t.Fatalf("expected hukou_urban, got %q", pcCHNAfter.SocialStratum)
	}

	// 2. Singapore HDB BTO married-or-35+ gate.
	engSGP, err := sim.NewPlayableModernEngine(500106, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "SGP",
		StartingAge: 28,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(SGP): %v", err)
	}
	rawBTO, _ := sim.MarshalPayload(sim.ApplyPublicHousingQueuePayload{Scheme: modern.PublicHousingSGPBTO})
	if prev := engSGP.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyPublicHousingQueue, Payload: rawBTO}); prev.Valid {
		t.Fatal("unmarried 28yo in SGP must be blocked from HDB BTO")
	}
	actorSGP := engSGP.State.Entities.Get(engSGP.State.ActiveActorID)
	pcSGP, _, _ := kernel.GetComponent[modern.PersonComponent](actorSGP, engSGP.Components, modern.CompPerson)
	pcSGP.AgeYears = 36
	_ = kernel.SetComponent(actorSGP, engSGP.Components, modern.CompPerson, pcSGP)
	mustApplyV500(t, engSGP, sim.CmdApplyPublicHousingQueue, sim.ApplyPublicHousingQueuePayload{Scheme: modern.PublicHousingSGPBTO})

	// 3. Lebanon Lollar frozen deposit cash-out (85% haircut, SFC-conserved) + Multi-currency Retail FX + RelCousin in GBR.
	engGBR, err := sim.NewPlayableModernEngine(500107, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "GBR",
		StartingAge:     29,
		StartingCashUSD: 3_000_000,
		BiologicalSex:   modern.BioSexMale,
		GenderIdentity:  modern.GenderMan,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(GBR): %v", err)
	}
	wsGBR := engGBR.State
	actorGBR := wsGBR.Entities.Get(wsGBR.ActiveActorID)
	pcGBR, _, _ := kernel.GetComponent[modern.PersonComponent](actorGBR, engGBR.Components, modern.CompPerson)
	pcGBR.FrozenDepositLocal = 1_000_000
	pcGBR.FrozenDepositCurrency = "gbp"
	_ = kernel.SetComponent(actorGBR, engGBR.Components, modern.CompPerson, pcGBR)
	balBefore := wsGBR.Ledger.Balance(actorGBR.ID, "gbp")
	mustApplyV500(t, engGBR, sim.CmdWithdrawFrozenDeposit, sim.WithdrawFrozenDepositPayload{AmountLocal: 1_000_000, AcceptHaircut: true})
	if got := wsGBR.Ledger.Balance(actorGBR.ID, "gbp") - balBefore; got != 150_000 {
		t.Fatalf("expected 150,000 Lollar haircut payout, got %d", got)
	}

	// Ensure CHF currency exists in ledger and test retail FX swap to CHF.
	if _, ok := wsGBR.Ledger.Defs["chf"]; !ok {
		wsGBR.Ledger.Defs["chf"] = kernel.ResourceDef{ID: "chf", Symbol: "CHF", BaseFX: 0.88}
		wsGBR.Ledger.FXRates["chf"] = 0.88
	}
	mustApplyV500(t, engGBR, sim.CmdSwapRetailFX, sim.SwapRetailFXPayload{
		TargetCurrency: "chf", Direction: "buy", AmountLocal: 100_000,
	})
	if wsGBR.Ledger.Balance(actorGBR.ID, "chf") <= 0 {
		t.Fatal("expected positive CHF balance after retail FX swap")
	}

	// Test RelCousin legal in GBR (vs blocked in USA).
	cousin := wsGBR.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(cousin, engGBR.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 27, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero, ResidenceCountryID: pcGBR.ResidenceCountryID, ResidenceCityID: pcGBR.ResidenceCityID,
	})
	wsGBR.Graph.Add(kernel.Relation{From: actorGBR.ID, To: cousin.ID, Kind: kernel.RelCousin, Symmetric: true, Strength: 75, CreatedAt: 1})
	wsGBR.Graph.Add(kernel.Relation{From: actorGBR.ID, To: cousin.ID, Kind: kernel.RelAcquaintance, Symmetric: true, Strength: 75, CreatedAt: 1})
	rawAsk, _ := sim.MarshalPayload(sim.RomanceActionPayload{TargetID: cousin.ID, Kind: "ask_out"})
	if prev := engGBR.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRomanceAction, Payload: rawAsk}); !prev.Valid {
		t.Fatalf("expected RelCousin ask_out legal in GBR, got %+v", prev)
	}
}

func TestV500TrailingSpouseEADHagueConsentAndFaraidPreview(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(500108, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     32,
		StartingCashUSD: 3_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(USA): %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Give actor foreign citizenship + active USA VisaSpouseFamily (H-4) -> verify work blocked until EAD granted.
	var deuID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cid), eng.Components, modern.CompCountry); ok && cc.ISO3 == "DEU" {
			deuID = cid
			break
		}
	}
	if deuID != 0 {
		pc.CitizenshipCountryID = deuID
		pc.CitizenshipISO3s = []string{"DEU"}
		pc.ActiveVisas = []modern.VisaRecord{{
			CountryID: pc.ResidenceCountryID, CountryISO3: "USA", Kind: modern.VisaSpouseFamily,
			WorkRight: modern.WorkRightFull, GrantedAtTick: ws.Clock.Tick, ExpiresAtTick: ws.Clock.Tick + 60,
		}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		rawJob, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "retail_associate"})
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJob}); prev.Valid {
			t.Fatal("expected USA H-4 trailing spouse blocked from local job prior to EAD")
		}
		mustApplyV500(t, eng, sim.CmdRequestSpouseEAD, sim.RequestSpouseEADPayload{})
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJob}); !prev.Valid {
			t.Fatalf("expected USA H-4 trailing spouse allowed after EAD, got %+v", prev)
		}
	}

	// Add living co-parent & minor child -> verify CmdRequestHagueConsent executes cleanly.
	coParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(coParent, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 32, ResidenceCountryID: pc.ResidenceCountryID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: coParent.ID, Kind: kernel.RelExSpouse, Symmetric: true, Strength: 95, CreatedAt: 1})
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 7, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Meta: map[string]float64{"coparent_id": float64(coParent.ID)}, CreatedAt: 1})

	rawHague, _ := sim.MarshalPayload(sim.RequestHagueConsentPayload{TargetISO3: "DEU"})
	prevHague := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestHagueConsent, Payload: rawHague})
	if !prevHague.Valid || prevHague.Odds == nil || prevHague.Odds.FinalOdds <= 0.5 {
		t.Fatalf("expected valid Hague consent preview with high trust odds, got %+v", prevHague)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRequestHagueConsent, Payload: rawHague}); err != nil {
		t.Fatalf("Apply CmdRequestHagueConsent: %v", err)
	}

	// Verify wiregen command catalog includes all 10 new v5.0.0 commands.
	cat := eng.WireCommandCatalog()
	found := map[string]bool{}
	for _, c := range cat.Commands {
		found[c.Type] = true
	}
	for _, want := range []string{
		sim.CmdFileDiscriminationClaim, sim.CmdUndergroundStudy, sim.CmdSetWorkSchedule,
		sim.CmdManageHealthCoverage, sim.CmdSetStudentLoanPlan, sim.CmdApplyHukouPoints,
		sim.CmdApplyPublicHousingQueue, sim.CmdWithdrawFrozenDeposit,
		sim.CmdRequestSpouseEAD, sim.CmdRequestHagueConsent,
	} {
		if !found[want] {
			t.Fatalf("expected v5.0.0 command %q in WireCommandCatalog", want)
		}
	}

	// Verify OverviewDTO marshals cleanly to JSON without NaN.
	ov := eng.WireOverview("en", "tl_v500")
	if math.IsNaN(ov.WBLScore) || math.IsNaN(ov.SIGIScore) {
		t.Fatalf("NaN in OverviewDTO WBL/SIGI: %+v", ov)
	}
	if _, err := json.Marshal(ov); err != nil {
		t.Fatalf("marshal OverviewDTO: %v", err)
	}
	_ = wire.ActionStatusReady
}

func TestV500CommandsBranchCoverageAndWartimeExitAndFXMortgage(t *testing.T) {
	t.Parallel()
	// 1. Wartime exit ban in UKR during 2024 (rus_ukr_war) blocks international relocate for adult male.
	engUKR, err := sim.NewPlayableModernEngine(500109, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "UKR",
		StartingAge:     28,
		StartingCashUSD: 2_000_000,
		BiologicalSex:   modern.BioSexMale,
		GenderIdentity:  modern.GenderMan,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(UKR 2024): %v", err)
	}
	engUKR.State.Clock.Calendar.StartYear = 2024
	var foreignCityID kernel.EntityID
	wsU := engUKR.State
	actorU := wsU.Entities.Get(wsU.ActiveActorID)
	pcU, _, _ := kernel.GetComponent[modern.PersonComponent](actorU, engUKR.Components, modern.CompPerson)
	for _, cid := range wsU.Entities.ByKind(kernel.KindCity) {
		if ci, ok, _ := kernel.GetComponent[modern.CityComponent](wsU.Entities.Get(cid), engUKR.Components, modern.CompCity); ok && ci.CountryID != pcU.ResidenceCountryID {
			foreignCityID = cid
			break
		}
	}
	if foreignCityID != 0 {
		rawRel, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: foreignCityID})
		if prev := engUKR.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawRel}); prev.Valid {
			t.Fatal("expected UKR 2024 male blocked from international relocation")
		}
	}

	// 2. FX-denominated mortgage origination (FXCurrency: "chf") & EU social housing queue + error branches.
	engDEU, err := sim.NewPlayableModernEngine(500110, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingAge:     32,
		StartingCashUSD: 8_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(DEU): %v", err)
	}
	wsD := engDEU.State
	actorD := wsD.Entities.Get(wsD.ActiveActorID)
	actorD.BaseStats["core:stat:credit_score"] = 760
	pcD, _, _ := kernel.GetComponent[modern.PersonComponent](actorD, engDEU.Components, modern.CompPerson)
	_ = kernel.SetComponent(actorD, engDEU.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 99, EmployerCityID: pcD.ResidenceCityID, EmployerCountryID: pcD.ResidenceCountryID,
		CareerDefID: "software_engineer", SectorID: "tech", TrackID: "tech", Rung: 3,
		MonthlySalary: 1_200_000, BaseMonthlySalary: 1_200_000, Currency: "eur",
	})
	if _, ok := wsD.Ledger.Defs["chf"]; !ok {
		wsD.Ledger.Defs["chf"] = kernel.ResourceDef{ID: "chf", Symbol: "CHF", BaseFX: 0.90}
		wsD.Ledger.FXRates["chf"] = 0.90
	}
	mustApplyV500(t, engDEU, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID: pcD.ResidenceCityID, PurchasePrice: 20_000_000, DownPayment: 5_000_000,
		IsPrimary: true, RateType: modern.RateTypeFixed, TermMonths: 240, FXCurrency: "chf",
	})
	mustApplyV500(t, engDEU, sim.CmdApplyPublicHousingQueue, sim.ApplyPublicHousingQueuePayload{Scheme: modern.PublicHousingEUSocial})

	// Exercise error guards on v5.0.0 commands (already queued, invalid FTE, non-MEP COBRA, no frozen deposit, no EAD, no Hague).
	for _, tc := range []struct {
		cmd     string
		payload any
	}{
		{sim.CmdApplyPublicHousingQueue, sim.ApplyPublicHousingQueuePayload{Scheme: modern.PublicHousingEUSocial}},
		{sim.CmdApplyPublicHousingQueue, sim.ApplyPublicHousingQueuePayload{Scheme: "bad_scheme"}},
		{sim.CmdSetWorkSchedule, sim.SetWorkSchedulePayload{FTEPct: 33}},
		{sim.CmdManageHealthCoverage, sim.ManageHealthCoveragePayload{PlanKind: modern.HealthCoverageCOBRA}},
		{sim.CmdSetStudentLoanPlan, sim.SetStudentLoanPlanPayload{Plan: "bad"}},
		{sim.CmdSetStudentLoanPlan, sim.SetStudentLoanPlanPayload{Plan: modern.StudentLoanPlanIDR10Pct}},
		{sim.CmdApplyHukouPoints, sim.ApplyHukouPointsPayload{}},
		{sim.CmdWithdrawFrozenDeposit, sim.WithdrawFrozenDepositPayload{AmountLocal: 100, AcceptHaircut: true}},
		{sim.CmdUndergroundStudy, sim.UndergroundStudyPayload{Channel: modern.UndergroundChannelHomeCircle}},
		{sim.CmdRequestSpouseEAD, sim.RequestSpouseEADPayload{}},
		{sim.CmdRequestHagueConsent, sim.RequestHagueConsentPayload{TargetISO3: "USA"}},
	} {
		raw, _ := sim.MarshalPayload(tc.payload)
		if prev := engDEU.Preview("en", kernel.CommandEnvelope{Type: tc.cmd, Payload: raw}); prev.Valid {
			t.Fatalf("expected invalid preview for %s(%+v)", tc.cmd, tc.payload)
		}
	}

	// Cover additional valid/error branches on commands_v500.go: radio_online/home_circle channels, student_coop,
	// hukou insufficient points, accept_haircut=false, discrimination union/cooldown, ead already active, hague already obtained.
	engAFG, err := sim.NewPlayableModernEngine(500111, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "AFG", StartingAge: 20, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(AFG2): %v", err)
	}
	mustApplyV500(t, engAFG, sim.CmdUndergroundStudy, sim.UndergroundStudyPayload{Channel: modern.UndergroundChannelHomeCircle})
	mustApplyV500(t, engAFG, sim.CmdUndergroundStudy, sim.UndergroundStudyPayload{Channel: modern.UndergroundChannelRadioOnline})
	rawBadCh, _ := sim.MarshalPayload(sim.UndergroundStudyPayload{Channel: "invalid_ch"})
	if prev := engAFG.Preview("en", kernel.CommandEnvelope{Type: sim.CmdUndergroundStudy, Payload: rawBadCh}); prev.Valid {
		t.Fatal("expected invalid underground_study channel rejected")
	}

	// Discrimination claim while employed + union + retaliation + cooldown check + already active EAD/Hague + student_coop + hukou insufficient.
	pcD2, _, _ := kernel.GetComponent[modern.PersonComponent](actorD, engDEU.Components, modern.CompPerson)
	pcD2.UnionActive = true
	pcD2.PublicHousingQueueScheme = ""
	pcD2.EnrolledDegree = modern.DegreeBachelors
	pcD2.DegreeMonthsLeft = 24
	pcD2.FrozenDepositLocal = 500_000
	pcD2.FrozenDepositCurrency = "eur"
	pcD2.TrailingSpouseEADActive = true
	pcD2.HagueConsentObtained = true
	_ = kernel.SetComponent(actorD, engDEU.Components, modern.CompPerson, pcD2)
	mustApplyV500(t, engDEU, sim.CmdFileDiscriminationClaim, sim.FileDiscriminationClaimPayload{Axis: modern.BiasAxisSexism, TargetDomain: "employment", RetainCounsel: false})
	rawDiscCD, _ := sim.MarshalPayload(sim.FileDiscriminationClaimPayload{Axis: modern.BiasAxisSexism, TargetDomain: "employment"})
	if prev := engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFileDiscriminationClaim, Payload: rawDiscCD}); prev.Valid {
		t.Fatal("expected discrimination claim cooldown active")
	}
	mustApplyV500(t, engDEU, sim.CmdApplyPublicHousingQueue, sim.ApplyPublicHousingQueuePayload{Scheme: modern.PublicHousingStudentCo})
	rawNoHaircut, _ := sim.MarshalPayload(sim.WithdrawFrozenDepositPayload{AmountLocal: 100_000, AcceptHaircut: false})
	if prev := engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdWithdrawFrozenDeposit, Payload: rawNoHaircut}); prev.Valid {
		t.Fatal("expected accept_haircut=false rejected")
	}
	rawEAD2, _ := sim.MarshalPayload(sim.RequestSpouseEADPayload{})
	if prev := engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestSpouseEAD, Payload: rawEAD2}); prev.Valid {
		t.Fatal("expected already active EAD rejected")
	}
	rawHague2, _ := sim.MarshalPayload(sim.RequestHagueConsentPayload{})
	if prev := engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestHagueConsent, Payload: rawHague2}); prev.Valid {
		t.Fatal("expected already obtained Hague consent rejected")
	}
}
