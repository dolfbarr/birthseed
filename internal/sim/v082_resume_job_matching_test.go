package sim_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func TestV082ResumeLifecycleResignEligibilityAndOddsParity(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(8201, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       26,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   20_000_000,
		StartingEducation: 74,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Grant CS Bachelor's and place actor in R4 senior_software_engineer (tech, IC) to accumulate history.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Degrees = []string{modern.DegreeBachelors}
	pc.EarnedDegrees = []modern.EarnedDegree{{
		Tier:        modern.DegreeBachelors,
		MajorID:     "cs_ict",
		CountryISO3: "USA",
		GradTick:    0,
	}}
	pc.JobSearchActive = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	var techFirmID, nycID, usaID kernel.EntityID
	nycID = pc.ResidenceCityID
	usaID = pc.ResidenceCountryID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm)
		if ok && fc.CityID == nycID && fc.SectorID == "tech" {
			techFirmID = fid
			break
		}
	}
	if techFirmID == 0 {
		t.Fatal("expected tech firm in NYC")
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID:        techFirmID,
		EmployerCityID:    nycID,
		EmployerCountryID: usaID,
		CareerDefID:       "senior_software_engineer",
		SectorID:          "tech",
		TrackID:           "tech",
		Branch:            modern.BranchIC,
		GradeKey:          "senior",
		Rung:              4,
		RemoteTier:        modern.RemoteRegional,
		Currency:          "usd",
		MonthlySalary:     1_200_000,
		BaseMonthlySalary: 1_200_000,
		BandwidthCost:     48,
		TenureMonths:      0,
		Performance:       75,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: techFirmID, Kind: kernel.RelEmployedBy})

	// Step 15 months to accumulate real CareerHistory (monthly ticks -> TotalMonths >= 15, PeakRung = 4).
	for m := 0; m < 15; m++ {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			choice := intr.Choices[0].ID
			if intr.StoryletID == modern.StoryletCareerLayoffNotice {
				choice = "negotiate_transfer"
			}
			r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choice})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("step %d: %v", m, err)
		}
	}
	// Resolve any pending interrupt before voluntary resignation.
	for len(ws.PendingInterrupts) > 0 {
		intr := ws.PendingInterrupts[0]
		r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
	}

	// Ensure actor is still employed before resigning (re-seat if random layoff occurred during 15m).
	curCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
	if curCar.EmployerID == 0 {
		curCar.EmployerID = techFirmID
		curCar.EmployerCityID = nycID
		curCar.EmployerCountryID = usaID
		curCar.CareerDefID = "senior_software_engineer"
		curCar.SectorID = "tech"
		curCar.TrackID = "tech"
		curCar.Branch = modern.BranchIC
		curCar.GradeKey = "senior"
		curCar.Rung = 4
		curCar.Currency = "usd"
		curCar.MonthlySalary = 1_200_000
		curCar.BaseMonthlySalary = 1_200_000
		curCar.BandwidthCost = 48
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, curCar)
		if pcReseat, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson); okP && pcReseat.SeveranceMonthsLeft > 0 {
			pcReseat.SeveranceMonthsLeft = 0
			pcReseat.SeveranceMonthlyAmt = 0
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcReseat)
		}
	}

	// 1. Verify CmdResignJob Preview() is strictly read-only & Plan.GuaranteedDeltas == Execute!
	beforeSnap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("encode before snapshot: %v", err)
	}
	prevEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdResignJob})
	prevRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdResignJob})
	if !prevEN.Valid || !prevRU.Valid {
		t.Fatalf("expected valid CmdResignJob preview, got en=%q ru=%q", prevEN.ErrorText, prevRU.ErrorText)
	}
	afterPrevSnap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("encode after preview snapshot: %v", err)
	}
	if !bytes.Equal(beforeSnap, afterPrevSnap) {
		t.Fatal("Preview(resign_job) mutated WorldState or RNG")
	}

	stressBefore := actor.BaseStats["core:stat:stress"]
	firmBefore, _, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(techFirmID), eng.Components, modern.CompFirm)
	plan, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResignJob})
	if err != nil {
		t.Fatalf("Apply(resign_job): %v", err)
	}
	if len(plan.GuaranteedDeltas) < 2 {
		t.Fatalf("expected >=2 GuaranteedDeltas for resign_job, got %+v", plan.GuaranteedDeltas)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	carAfter, _, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
	firmAfter, _, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(techFirmID), eng.Components, modern.CompFirm)
	if carAfter.EmployerID != 0 {
		t.Fatalf("expected unemployed after resign_job, got EmployerID=%d", carAfter.EmployerID)
	}
	if pcAfter.SeveranceMonthsLeft != 0 {
		t.Fatalf("expected 0 severance on voluntary resign, got %d", pcAfter.SeveranceMonthsLeft)
	}
	if firmBefore.Headcount > 1 && firmAfter.Headcount != firmBefore.Headcount-1 {
		t.Fatalf("expected employer headcount decremented by 1: before=%d after=%d", firmBefore.Headcount, firmAfter.Headcount)
	}
	if stressBefore >= 4 && actor.BaseStats["core:stat:stress"] > stressBefore {
		t.Fatalf("expected stress relief on voluntary resign: before=%.1f after=%.1f", stressBefore, actor.BaseStats["core:stat:stress"])
	}
	// CareerHistory preserved + JobBoardDefIDs refreshed immediately with R4-R5 tech roles!
	if len(pcAfter.CareerHistory) == 0 || pcAfter.CareerHistory[0].TrackID != "tech" || pcAfter.CareerHistory[0].PeakRung < 4 || pcAfter.CareerHistory[0].TotalMonths < 12 {
		t.Fatalf("expected preserved tech R4+ CareerHistory after resign, got %+v", pcAfter.CareerHistory)
	}
	if len(pcAfter.JobBoardDefIDs) == 0 {
		t.Fatal("expected JobBoardDefIDs refreshed immediately after resign_job")
	}
	hasHighTech := false
	for _, id := range pcAfter.JobBoardDefIDs {
		if cdef, ok := eng.Bundle.Careers[id]; ok && cdef.TrackID == "tech" && cdef.Rung >= 4 {
			hasHighTech = true
		}
	}
	if !hasHighTech {
		t.Fatalf("expected R4-R5 tech roles on post-resign Job Board, got %v", pcAfter.JobBoardDefIDs)
	}

	// Second resign while unemployed must be cleanly rejected with EN/RU error.
	prevUnempEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdResignJob})
	prevUnempRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdResignJob})
	if prevUnempEN.Valid || !strings.Contains(prevUnempEN.ErrorText, "not currently employed") || !strings.Contains(prevUnempRU.ErrorText, "трудоустроены") {
		t.Fatalf("expected localized error for unemployed resign, got en=%q ru=%q", prevUnempEN.ErrorText, prevUnempRU.ErrorText)
	}

	// 2. Eligibility preserved after job exit: exec_coaching (RequiredMinRung >= 3) stays eligible via CareerHistory!
	subsView := eng.QuerySubscriptions("en")
	foundExecOK := false
	for _, it := range subsView.Catalog {
		if it.DefID == "exec_coaching" && !it.EligibilityBlocked {
			foundExecOK = true
		}
	}
	if !foundExecOK {
		t.Fatal("expected exec_coaching eligibility preserved via CareerHistory after resigning R4 role")
	}

	// 3. apply_job.Preview() displays modern.odds.experience factor cleanly for R4 tech veteran!
	rawApply, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "staff_engineer", TargetCityID: nycID, RemoteTier: modern.RemoteGlobal})
	prevApply := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawApply})
	if !prevApply.Valid || prevApply.Odds == nil {
		t.Fatalf("expected valid apply_job preview for staff_engineer, got %+v", prevApply)
	}
	hasExpFactor := false
	for _, f := range prevApply.Odds.Factors {
		if f.Source.Key == "modern.odds.experience" && f.Delta > 0 {
			hasExpFactor = true
		}
	}
	if !hasExpFactor {
		t.Fatalf("expected positive modern.odds.experience factor in apply_job preview, got %+v", prevApply.Odds.Factors)
	}

	// 4. MBA admission includes modern.odds.experience factor for experienced candidates!
	rawMBA, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeMBA, MajorID: "economics_finance"})
	prevMBA := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawMBA})
	if !prevMBA.Valid || prevMBA.Odds == nil {
		t.Fatalf("expected valid MBA preview, got %+v", prevMBA)
	}
	hasMBAExp := false
	for _, f := range prevMBA.Odds.Factors {
		if f.Source.Key == "modern.odds.experience" && f.Delta > 0 {
			hasMBAExp = true
		}
	}
	if !hasMBAExp {
		t.Fatalf("expected modern.odds.experience factor in MBA admission preview, got %+v", prevMBA.Odds.Factors)
	}

	// 5. QueryCharacter Resume + Dossier Markdown export in EN & RU.
	chEN := eng.QueryCharacter("en")
	if len(chEN.Resume) == 0 || chEN.TotalWorkMonths < 12 {
		t.Fatalf("expected non-empty Resume in QueryCharacter, got resume=%+v total=%d", chEN.Resume, chEN.TotalWorkMonths)
	}
	mdEN, err := eng.ExportDossierMarkdown("en")
	if err != nil || !strings.Contains(mdEN, "**Resume:**") {
		t.Fatalf("expected Resume bullets in EN dossier, err=%v:\n%s", err, mdEN)
	}
	mdRU, err := eng.ExportDossierMarkdown("ru")
	if err != nil || !strings.Contains(mdRU, "**Опыт работы:**") {
		t.Fatalf("expected Resume bullets in RU dossier, err=%v:\n%s", err, mdRU)
	}

	// 6. Explicit track filter (Locked Option A) with law track on CS grad -> shows filter hint & strict law matches.
	rawLawFilter, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{Active: true, TargetTrack: "law"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: rawLawFilter}); err != nil {
		t.Fatalf("toggle law filter: %v", err)
	}
	chLaw := eng.QueryCharacter("en")
	if chLaw.JobSearchTargetTrack != "law" || chLaw.JobSearchTargetTrackText != "Law" {
		t.Fatalf("expected target track Law, got %q / %q", chLaw.JobSearchTargetTrack, chLaw.JobSearchTargetTrackText)
	}
	if len(chLaw.Careers) == 0 || len(chLaw.Careers) >= 6 {
		t.Fatalf("expected strictly unlocked law roles (<6) for CS BA without Bar, got %d: %+v", len(chLaw.Careers), chLaw.Careers)
	}
	for _, row := range chLaw.Careers {
		if row.TrackID != "law" {
			t.Fatalf("explicit law filter leaked non-law role %q", row.DefID)
		}
	}
	if chLaw.JobSearchFilterHint == "" {
		t.Fatal("expected non-empty JobSearchFilterHint when explicit track filter has <6 unlocked roles")
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}

func TestV082BusinessOwnerNotSeekingJobAndPrimaryResidenceInvariant(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(8202, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       28,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   80_000_000,
		StartingEducation: 78,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	nycID := pc.ResidenceCityID
	var austinID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ws.Entities.Get(cid).DefID == "modern:city:austin" {
			austinID = cid
			break
		}
	}
	if austinID == 0 {
		t.Fatal("expected austin city in modern-2026 pack")
	}

	// Ensure unemployed and enable JobSearchActive before launching a business.
	pc.JobSearchActive = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{})

	// 1. Launch business without day job -> auto-sets NotSeekingJob = true, JobSearchActive = false, OwnedBusinessCount >= 1.
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 5_000_000})
	launched := false
	for attempt := 0; attempt < 10; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz}); err != nil {
			t.Fatalf("start_business attempt %d: %v", attempt, err)
		}
		if len(eng.QueryBusinesses("en")) > 0 {
			launched = true
			break
		}
	}
	if !launched {
		t.Fatal("expected business launch within 10 attempts")
	}
	chBiz := eng.QueryCharacter("en")
	if chBiz.OwnedBusinessCount < 1 || !chBiz.NotSeekingJob || chBiz.JobSearchActive {
		t.Fatalf("expected OwnedBusinessCount>=1, NotSeekingJob=true, JobSearchActive=false after start_business, got count=%d notSeek=%v active=%v",
			chBiz.OwnedBusinessCount, chBiz.NotSeekingJob, chBiz.JobSearchActive)
	}
	mdBizEN, _ := eng.ExportDossierMarkdown("en")
	if !strings.Contains(mdBizEN, "Business Owner") {
		t.Fatalf("expected Business Owner occupation in EN dossier:\n%s", mdBizEN)
	}

	// 2. While NotSeekingJob == true under FocusScoutDeals, opportunities.System MUST NOT spawn job_offer or headhunter_pitch!
	ws.Focus = kernel.FocusScoutDeals
	ws.Opportunities = nil
	for m := 0; m < 36; m++ {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("scout tick %d: %v", m, err)
		}
		for _, opp := range ws.Opportunities {
			if opp.Kind == "job_offer" || opp.Kind == "headhunter_pitch" {
				t.Fatalf("unsolicited %q spawned while NotSeekingJob=true!", opp.Kind)
			}
		}
		ws.Opportunities = nil
	}

	// 3. Re-enabling JobSearchActive clears NotSeekingJob cleanly.
	rawOptIn, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{Active: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: rawOptIn}); err != nil {
		t.Fatalf("re-enable job search: %v", err)
	}
	chOptIn := eng.QueryCharacter("en")
	if !chOptIn.JobSearchActive || chOptIn.NotSeekingJob {
		t.Fatalf("expected JobSearchActive=true & NotSeekingJob=false after opt-in, got active=%v notSeek=%v", chOptIn.JobSearchActive, chOptIn.NotSeekingJob)
	}

	// 4. Single Active Primary Residence Invariant!
	// Seat high salary so 45% DTI easily passes for two mortgages.
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 99, EmployerCityID: nycID, EmployerCountryID: pc.ResidenceCountryID,
		CareerDefID: "vp_of_engineering", SectorID: "tech", TrackID: "tech", Rung: 7,
		Currency: "usd", MonthlySalary: 5_000_000, BaseMonthlySalary: 5_000_000, BandwidthCost: 48,
	})
	actor.BaseStats["core:stat:credit_score"] = 780

	// 4a. Buying IsPrimary: true in a non-residence city (Austin while living in NYC) MUST be rejected!
	rawBadCity, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID: austinID, PurchasePrice: 8_000_000, DownPayment: 2_000_000, IsPrimary: true,
	})
	prevBadCityEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawBadCity})
	prevBadCityRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawBadCity})
	if prevBadCityEN.Valid || !strings.Contains(prevBadCityEN.ErrorText, "current city") || !strings.Contains(prevBadCityRU.ErrorText, "текущем городе") {
		t.Fatalf("expected non-residence city primary mortgage rejected with EN/RU message, got valid=%v en=%q ru=%q", prevBadCityEN.Valid, prevBadCityEN.ErrorText, prevBadCityRU.ErrorText)
	}

	// 4b. Buy 1st NYC primary home, then buy 2nd NYC primary home -> 1st is automatically demoted (count(IsPrimary) == 1)!
	rawHome1, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID: nycID, PurchasePrice: 8_000_000, DownPayment: 2_000_000, IsPrimary: true,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawHome1}); err != nil {
		t.Fatalf("mortgage home 1: %v", err)
	}
	rawHome2, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID: nycID, PurchasePrice: 9_000_000, DownPayment: 2_500_000, IsPrimary: true,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawHome2}); err != nil {
		t.Fatalf("mortgage home 2: %v", err)
	}
	props := eng.QueryItems("en").OwnedProperties
	if len(props) != 2 {
		t.Fatalf("expected 2 owned properties, got %d", len(props))
	}
	primaryCount := 0
	var home1ID, home2ID kernel.EntityID
	for _, pr := range props {
		if pr.IsPrimary {
			primaryCount++
			home2ID = pr.EntityID
		} else {
			home1ID = pr.EntityID
		}
	}
	if primaryCount != 1 || home1ID == 0 || home2ID == 0 {
		t.Fatalf("expected exactly 1 primary residence after buying 2nd home, got count=%d props=%+v", primaryCount, props)
	}

	// 4c. Advance past 12-tick occupancy lock and toggle home 1 back to IsPrimary: true -> home 2 is automatically demoted!
	ws.Clock.Tick += 15
	rawToggle1, _ := sim.MarshalPayload(sim.TogglePropertyRentalPayload{PropertyID: home1ID, IsPrimary: true, ManagedByAgency: false})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTogglePropertyRental, Payload: rawToggle1}); err != nil {
		t.Fatalf("toggle home 1 primary: %v", err)
	}
	propsAfterToggle := eng.QueryItems("en").OwnedProperties
	primaryIDs := make([]kernel.EntityID, 0, 2)
	for _, pr := range propsAfterToggle {
		if pr.IsPrimary {
			primaryIDs = append(primaryIDs, pr.EntityID)
		}
	}
	if len(primaryIDs) != 1 || primaryIDs[0] != home1ID {
		t.Fatalf("expected only home1 (%d) primary after toggle, got %v", home1ID, primaryIDs)
	}

	// 4d. Relocate NYC -> Austin: old NYC primary home automatically demoted to rental (ManagedByAgency = true),
	// and trying to toggle NYC home back to IsPrimary while living in Austin is rejected!
	rawReloc, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: austinID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawReloc}); err != nil {
		t.Fatalf("relocate to austin: %v", err)
	}
	for _, pr := range eng.QueryItems("en").OwnedProperties {
		if pr.IsPrimary {
			t.Fatalf("expected old-city primary home %d demoted after relocation to Austin", pr.EntityID)
		}
		if pr.EntityID == home1ID && !pr.ManagedByAgency {
			t.Fatalf("expected demoted out-of-city home %d to switch to ManagedByAgency=true", pr.EntityID)
		}
	}
	ws.Clock.Tick += 15
	rawBadToggle, _ := sim.MarshalPayload(sim.TogglePropertyRentalPayload{PropertyID: home1ID, IsPrimary: true})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTogglePropertyRental, Payload: rawBadToggle}); prev.Valid {
		t.Fatal("expected TogglePropertyRental IsPrimary=true in non-residence city to be rejected")
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}

func TestV082GraduationRefreshesBoardAndRealPackMatching(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(8203, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       21,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   10_000_000,
		StartingEducation: 72,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Enroll in final month of Law JD with active job search board -> graduation refreshes board with Law roles!
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.EnrolledDegree = modern.DegreeProfessional
	pc.EnrolledMajor = "law_jurisprudence"
	pc.EnrolledCountryISO3 = "USA"
	pc.DegreeMonthsLeft = 1
	pc.JobSearchActive = true
	pc.JobBoardDefIDs = []string{"retail_associate"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("graduation step: %v", err)
	}
	pcGrad, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !slices.Contains(pcGrad.JobBoardDefIDs, "junior_legal_associate") || !slices.Contains(pcGrad.JobBoardDefIDs, "compliance_legal_analyst") {
		t.Fatalf("expected graduation to refresh JobBoardDefIDs with Law roles, got %v", pcGrad.JobBoardDefIDs)
	}

	// Verify real 57-role pack: Law BA (no Bar) in USA unlocks compliance_legal_analyst (R2)!
	baLaw := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "law_jurisprudence", CountryISO3: "USA", GradTick: ws.Clock.Tick}}
	boardLawBA := modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
		Careers:     eng.Bundle.CareerList(),
		Faculties:   eng.Bundle.FacultyList(),
		Edu:         65,
		Earned:      baLaw,
		Legacy:      []string{modern.DegreeBachelors},
		WorkISO3:    "USA",
		CurrentTick: ws.Clock.Tick,
		TargetTrack: "law",
		RNG:         kernel.NewRNG(12, 1),
	})
	if !slices.Contains(boardLawBA, "compliance_legal_analyst") {
		t.Fatalf("expected USA Law BA to unlock R2 bridge compliance_legal_analyst, got %v", boardLawBA)
	}

	// Verify real 57-role pack: Defense entry bridge junior_defense_analyst (R2) unlocked for CS/EE grads!
	eeBA := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "elec_energy_eng", CountryISO3: "USA", GradTick: ws.Clock.Tick}}
	boardDef := modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
		Careers:     eng.Bundle.CareerList(),
		Faculties:   eng.Bundle.FacultyList(),
		Edu:         65,
		Earned:      eeBA,
		Legacy:      []string{modern.DegreeBachelors},
		WorkISO3:    "USA",
		CurrentTick: ws.Clock.Tick,
		TargetTrack: "defense",
		RNG:         kernel.NewRNG(12, 1),
	})
	if !slices.Contains(boardDef, "junior_defense_analyst") {
		t.Fatalf("expected EE BA to unlock R2 bridge junior_defense_analyst, got %v", boardDef)
	}
}
