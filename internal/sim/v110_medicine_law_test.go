package sim_test

import (
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV110MedicineSurgeryGEMResidencyAndMalpractice(t *testing.T) {
	t.Parallel()

	// 1. DEU actor with Natural Sciences BA gets 48m GEM credit + can enroll in medicine_clinical Master's (MPH/MSc).
	eng, err := sim.NewPlayableModernEngine(1101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       23,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   5_000_000,
		StartingEducation: 82,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	grantDegreeForTest(eng, modern.DegreeBachelors, "natural_sciences", "DEU")

	cat := eng.QueryEducationCatalog("en")
	if !cat.CanEnrollMedMasters {
		t.Fatal("expected CanEnrollMedMasters=true for natural_sciences BA")
	}
	var profRow sim.DegreeOptionRow
	for _, d := range cat.Degrees {
		if d.Tier == modern.DegreeProfessional {
			profRow = d
			break
		}
	}
	if !profRow.GEMEligible || profRow.DurationMonths != 48 || profRow.Subtitle == "" {
		t.Fatalf("expected GEMEligible=true, DurationMonths=48, non-empty Subtitle, got %+v", profRow)
	}

	// MPH/MSc Clinical Sciences preview succeeds for natural_sciences BA.
	rawMPH, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeMasters, MajorID: "medicine_clinical", SpecializationID: "general_med",
	})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawMPH}); !prev.Valid {
		t.Fatalf("expected MPH/MSc medicine_clinical preview valid for STEM BA, got %q", prev.ErrorText)
	}

	// Enrolling in Professional Medicine applies 48m GEM duration.
	rawGEM, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeProfessional, MajorID: "medicine_clinical", SpecializationID: "surgery",
	})
	for attempt := 0; attempt < 15; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawGEM}); err != nil {
			t.Fatalf("apply GEM: %v", err)
		}
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pc.EnrolledDegree == modern.DegreeProfessional {
			if pc.DegreeMonthsLeft != 48 {
				t.Fatalf("expected 48m GEM DegreeMonthsLeft, got %d", pc.DegreeMonthsLeft)
			}
			pc.EnrolledDegree = ""
			pc.DegreeMonthsLeft = 0
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
			break
		}
	}

	// 2. Attending Surgeon requires completed Surgical Residency!
	grantDegreeForTest(eng, modern.DegreeProfessional, "medicine_clinical", "DEU")
	if actor.Tags == nil {
		actor.Tags = make(map[string]bool)
	}
	actor.Tags["licensed_md"] = true
	rawSurgApply, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "attending_surgeon"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawSurgApply}); prev.Valid {
		t.Fatal("expected attending_surgeon blocked without completed surgical residency")
	}

	// Advance surgical_resident in CIS/DEU through residency completion -> Attending Surgeon unlocks!
	var healthFirmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm)
		if okF && fc.SectorID == "healthcare" {
			healthFirmID = fid
			break
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ClinicalTraining = &modern.ClinicalTrainingProgress{
		Track:           "surgery",
		CountryISO3:     "DEU",
		CompletedMonths: 59,
		RequiredMonths:  60,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: healthFirmID, EmployerCountryID: pc.ResidenceCountryID, EmployerCityID: pc.ResidenceCityID,
		CareerDefID: "surgical_resident", SectorID: "healthcare", TrackID: "medicine", Rung: 2,
		MonthlySalary: 450_000, Currency: "eur", BandwidthCost: 58, Performance: 80,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: healthFirmID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})

	if chBefore := eng.QueryCharacter("en"); !strings.Contains(chBefore.RegulatedTrainingSummary, "59/60m") {
		t.Fatalf("expected 59/60m residency gauge in CharacterView, got %q", chBefore.RegulatedTrainingSummary)
	}
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("step residency completion: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcAfter.ClinicalTraining == nil || !pcAfter.ClinicalTraining.Completed || !pcAfter.ClinicalTraining.SurgicalCompleted {
		t.Fatalf("expected surgical residency completed, got %+v", pcAfter.ClinicalTraining)
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawSurgApply}); !prev.Valid {
		t.Fatalf("expected attending_surgeon unlocked after surgical residency, got err=%q", prev.ErrorText)
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}

func TestV110LawCivilMAJudiciarySeparationOfPowersAndDisbarment(t *testing.T) {
	t.Parallel()

	// 1. JPN Step-1 Professional Degree disambiguation: Med direct-entry (no BA needed), Law requires BA.
	engJP, err := sim.NewPlayableModernEngine(1102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       19,
		CountryISO3:       "JPN",
		CityDefID:         "modern:city:tokyo",
		StartingCashUSD:   5_000_000,
		StartingEducation: 80,
	})
	if err != nil {
		t.Fatalf("engJP: %v", err)
	}
	catJP := engJP.QueryEducationCatalog("en")
	for _, d := range catJP.Degrees {
		if d.Tier == modern.DegreeProfessional && !d.Eligible {
			t.Fatalf("expected JPN Step-1 DegreeProfessional eligible (direct-entry Medicine), got %+v", d)
		}
	}
	var lawFacJP sim.FacultyOptionRow
	for _, f := range catJP.Faculties {
		if f.ID == "law_jurisprudence" {
			lawFacJP = f
		}
	}
	if !lawFacJP.RequiresBachelorsForProf {
		t.Fatal("expected law_jurisprudence.RequiresBachelorsForProf=true in JPN")
	}

	// 2. USA JobSearchFilterHint for Law prompts JD (NOT MD!).
	engUS, err := sim.NewPlayableModernEngine(1103, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       22,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   5_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("engUS: %v", err)
	}
	wsUS := engUS.State
	actorUS := wsUS.Entities.Get(wsUS.ActiveActorID)
	pcUS, _, _ := kernel.GetComponent[modern.PersonComponent](actorUS, engUS.Components, modern.CompPerson)
	pcUS.JobSearchActive = true
	pcUS.JobSearchTargetTrack = "law"
	_ = kernel.SetComponent(actorUS, engUS.Components, modern.CompPerson, pcUS)
	if hint := engUS.QueryCharacter("en").JobSearchFilterHint; strings.Contains(hint, "MD") {
		t.Fatalf("expected USA law filter hint not to prompt MD, got %q", hint)
	}

	// 3. RUS Civil-Law MA -> CIS 24m Bar gate -> 60m Judicial gate -> Trial Judge Separation of Powers & Layoff Immunity!
	engRU, err := sim.NewPlayableModernEngine(1104, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       27,
		CountryISO3:       "RUS",
		CityDefID:         "modern:city:moscow",
		StartingCashUSD:   8_000_000,
		StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("engRU: %v", err)
	}
	wsRU := engRU.State
	actorRU := wsRU.Entities.Get(wsRU.ActiveActorID)
	grantDegreeForTest(engRU, modern.DegreeMasters, "law_jurisprudence", "RUS")

	// Bar exam in RUS requires 24m legal practice/clerkship first.
	rawBar, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "bar_exam_license"})
	if prev := engRU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBar}); prev.Valid {
		t.Fatal("expected bar_exam_license blocked in RUS before 24m legal clerkship/practice")
	}

	// Grant 60m legal track history -> both Bar and Judicial exam become eligible!
	pcRU, _, _ := kernel.GetComponent[modern.PersonComponent](actorRU, engRU.Components, modern.CompPerson)
	pcRU.CareerHistory = []modern.TrackExperience{{TrackID: "law", SectorID: "legal", TotalMonths: 60, PeakRung: 3}}
	_ = kernel.SetComponent(actorRU, engRU.Components, modern.CompPerson, pcRU)
	if prev := engRU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBar}); !prev.Valid {
		t.Fatalf("expected bar_exam_license eligible in RUS with Law MA + 60m experience, got %q", prev.ErrorText)
	}
	rawJudExam, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "judicial_exam_license"})
	if prev := engRU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawJudExam}); !prev.Valid {
		t.Fatalf("expected judicial_exam_license eligible in RUS at age 27 + 60m experience, got %q", prev.ErrorText)
	}

	// Seat actor as Trial Judge -> Separation of Powers blocks Business, Side Hustle & Syndicate!
	var legalFirmID kernel.EntityID
	for _, fid := range wsRU.Entities.ByKind(kernel.KindFirm) {
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](wsRU.Entities.Get(fid), engRU.Components, modern.CompFirm)
		if okF && fc.SectorID == "legal" {
			legalFirmID = fid
			break
		}
	}
	if actorRU.Tags == nil {
		actorRU.Tags = make(map[string]bool)
	}
	actorRU.Tags["judicial_qualified"] = true
	_ = kernel.SetComponent(actorRU, engRU.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: legalFirmID, EmployerCountryID: pcRU.ResidenceCountryID, EmployerCityID: pcRU.ResidenceCityID,
		CareerDefID: "trial_judge", SectorID: "legal", TrackID: "law", Rung: 4,
		MonthlySalary: 600_000, Currency: "rub", BandwidthCost: 50, Performance: 85, TenureMonths: 24,
	})
	wsRU.Graph.Add(kernel.Relation{From: actorRU.ID, To: legalFirmID, Kind: kernel.RelEmployedBy, CreatedAt: wsRU.Clock.Tick})

	if chJud := engRU.QueryCharacter("ru"); chJud.JudicialRestrictionNote == "" {
		t.Fatal("expected JudicialRestrictionNote populated for sitting trial_judge")
	}
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "consumer", SeedCapital: 500_000})
	if prev := engRU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz}); prev.Valid {
		t.Fatal("expected sitting trial_judge blocked from starting business")
	}
	rawHustle, _ := sim.MarshalPayload(sim.ToggleSideHustlePayload{HustleID: modern.SideHustleFreelanceConsulting})
	if prev := engRU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleSideHustle, Payload: rawHustle}); prev.Valid {
		t.Fatal("expected sitting trial_judge blocked from side hustle")
	}
	rawSyn, _ := sim.MarshalPayload(sim.JoinSyndicatePayload{})
	if prev := engRU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdJoinSyndicate, Payload: rawSyn}); prev.Valid {
		t.Fatal("expected sitting trial_judge blocked from joining syndicate")
	}

	// Judicial Layoff Immunity: distress employer firm heavily and verify judge is NOT laid off.
	fEnt := wsRU.Entities.Get(legalFirmID)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](fEnt, engRU.Components, modern.CompFirm)
	fc.DistressStreak = 5
	_ = kernel.SetComponent(fEnt, engRU.Components, modern.CompFirm, fc)
	for i := 0; i < 6; i++ {
		if _, err := engRU.StepOneTick(); err != nil {
			t.Fatalf("judge step %d: %v", i, err)
		}
		// Resolve any non-layoff interrupts cleanly.
		for len(wsRU.PendingInterrupts) > 0 {
			intr := wsRU.PendingInterrupts[0]
			if intr.StoryletID == modern.StoryletCareerLayoffNotice {
				t.Fatal("sitting judge must be layoff-immune!")
			}
			chID := intr.Choices[0].ID
			rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: chID})
			_, _ = engRU.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
		}
	}

	// Storylet disbarment / revocation + StripCareer via law_judicial_bribe_approach choice "accept_favor".
	wsRU.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "test_bribe_intr",
		StoryletID: "law_judicial_bribe_approach",
		Tick:       wsRU.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   wsRU.NextEventSeq(),
		Choices:    []kernel.InterruptChoice{{ID: "accept_favor"}},
	})
	rawRev, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "test_bribe_intr", ChoiceID: "accept_favor"})
	if _, err := engRU.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRev}); err != nil {
		t.Fatalf("resolve bribe: %v", err)
	}
	pcRev, _, _ := kernel.GetComponent[modern.PersonComponent](actorRU, engRU.Components, modern.CompPerson)
	carRev, _, _ := kernel.GetComponent[modern.CareerComponent](actorRU, engRU.Components, modern.CompCareer)
	if !pcRev.RevokedCredTags["judicial_qualified"] || carRev.EmployerID != 0 {
		t.Fatalf("expected judicial_qualified revoked and career stripped, got revoked=%v emp=%d", pcRev.RevokedCredTags, carRev.EmployerID)
	}
	tagsNow := modern.ActiveCredTags(wsRU, engRU.Components, engRU.Bundle, actorRU, "RUS")
	if slices.Contains(tagsNow, "judicial_qualified") {
		t.Fatalf("expected revoked judicial_qualified absent from ActiveCredTags, got %v", tagsNow)
	}
	if chRev := engRU.QueryCharacter("en"); !strings.Contains(chRev.SuspendedCredentialsNote, "Revoked") {
		t.Fatalf("expected SuspendedCredentialsNote to surface revoked license, got %q", chRev.SuspendedCredentialsNote)
	}
	if err := wsRU.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}

	// 4. Exercise hireActorIntoCareer branches (surgical_resident, legal_trainee_clerk, trial_judge side-hustle clear,
	//    managing_law_partner equity partner buy-in), notary_license gate, and storylet suspension.
	engHire, err := sim.NewPlayableModernEngine(1105, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       30,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   15_000_000,
		StartingEducation: 88,
	})
	if err != nil {
		t.Fatalf("engHire: %v", err)
	}
	wsH := engHire.State
	actH := wsH.Entities.Get(wsH.ActiveActorID)
	grantDegreeForTest(engHire, modern.DegreeProfessional, "law_jurisprudence", "USA")
	grantDegreeForTest(engHire, modern.DegreeProfessional, "medicine_clinical", "USA")
	if actH.Tags == nil {
		actH.Tags = make(map[string]bool)
	}
	actH.Tags["bar_admitted"] = true
	actH.Tags["judicial_qualified"] = true

	// Notary license requires 12m practice or bar_admitted (bar_admitted unlocks it; criminal record blocks it).
	rawNotary, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "notary_license"})
	if prev := engHire.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawNotary}); !prev.Valid {
		t.Fatalf("expected notary_license eligible with bar_admitted, got %q", prev.ErrorText)
	}

	// Accept offers for surgical_resident, legal_trainee_clerk, trial_judge (clears hustle), and managing_law_partner (buy-in).
	var healthFirmH, legalFirmH kernel.EntityID
	for _, fid := range wsH.Entities.ByKind(kernel.KindFirm) {
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](wsH.Entities.Get(fid), engHire.Components, modern.CompFirm)
		if okF && fc.SectorID == "healthcare" && healthFirmH == 0 {
			healthFirmH = fid
		}
		if okF && fc.SectorID == "legal" && legalFirmH == 0 {
			legalFirmH = fid
		}
	}
	pcH, _, _ := kernel.GetComponent[modern.PersonComponent](actH, engHire.Components, modern.CompPerson)
	acceptOffer := func(roleID string, firmID kernel.EntityID, salary kernel.Amount) {
		t.Helper()
		pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actH, engHire.Components, modern.CompPerson)
		pcCur.ActiveInterview = &modern.InterviewState{
			Stage: "offer", CareerDefID: roleID, FirmID: firmID,
			TargetCityID: pcH.ResidenceCityID, TargetCountryID: pcH.ResidenceCountryID,
			Currency: "usd", RemoteTier: modern.RemoteOnsite, EstSalary: salary,
		}
		_ = kernel.SetComponent(actH, engHire.Components, modern.CompPerson, pcCur)
		wsH.EnqueueInterrupt(kernel.PendingInterrupt{
			ID: "offer_" + roleID, StoryletID: modern.StoryletJobInterviewOffer,
			Tick: wsH.Clock.Tick, PhaseOrder: int(kernel.PhasePlayer), EventSeq: wsH.NextEventSeq(),
			Choices: []kernel.InterruptChoice{{ID: "accept_offer"}},
		})
		rawAcc, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "offer_" + roleID, ChoiceID: "accept_offer"})
		if _, err := engHire.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawAcc}); err != nil {
			t.Fatalf("accept_offer %s: %v", roleID, err)
		}
	}
	acceptOffer("surgical_resident", healthFirmH, 450_000)
	acceptOffer("legal_trainee_clerk", legalFirmH, 500_000)
	pcH, _, _ = kernel.GetComponent[modern.PersonComponent](actH, engHire.Components, modern.CompPerson)
	pcH.ActiveSideHustle = modern.SideHustleFreelanceConsulting
	pcH.SideHustleMonths = 14
	_ = kernel.SetComponent(actH, engHire.Components, modern.CompPerson, pcH)
	acceptOffer("trial_judge", legalFirmH, 700_000)
	pcH, _, _ = kernel.GetComponent[modern.PersonComponent](actH, engHire.Components, modern.CompPerson)
	if pcH.ActiveSideHustle != "" {
		t.Fatalf("expected trial_judge appointment to clear ActiveSideHustle, got %q", pcH.ActiveSideHustle)
	}
	rawInc, _ := sim.MarshalPayload(sim.IncorporateSideHustlePayload{})
	if prev := engHire.Preview("en", kernel.CommandEnvelope{Type: sim.CmdIncorporateSideHustle, Payload: rawInc}); prev.Valid {
		t.Fatal("expected sitting trial_judge blocked from incorporating side hustle")
	}
	rawFoundSyn, _ := sim.MarshalPayload(sim.FoundSyndicateCrewPayload{})
	if prev := engHire.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFoundSyndicateCrew, Payload: rawFoundSyn}); prev.Valid {
		t.Fatal("expected sitting trial_judge blocked from founding syndicate crew")
	}

	// Equity partner buy-in on managing_law_partner preserves SFC ledger conservation!
	cashBefore := wsH.Ledger.Balance(actH.ID, "usd")
	acceptOffer("managing_law_partner", legalFirmH, 900_000)
	if cashAfter := wsH.Ledger.Balance(actH.ID, "usd"); cashAfter >= cashBefore {
		t.Fatalf("expected managing_law_partner equity buy-in to deduct capital: before=%d after=%d", cashBefore, cashAfter)
	}

	// Storylet credential suspension via law_client_conflict_of_interest choice "bill_both".
	wsH.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "conflict_intr", StoryletID: "law_client_conflict_of_interest",
		Tick: wsH.Clock.Tick, PhaseOrder: int(kernel.PhasePlayer), EventSeq: wsH.NextEventSeq(),
		Choices: []kernel.InterruptChoice{{ID: "bill_both"}},
	})
	rawSus, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "conflict_intr", ChoiceID: "bill_both"})
	if _, err := engHire.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawSus}); err != nil {
		t.Fatalf("resolve conflict: %v", err)
	}
	if chSus := engHire.QueryCharacter("ru"); !strings.Contains(chSus.SuspendedCredentialsNote, "Приостановлено") {
		t.Fatalf("expected RU suspended credential note, got %q", chSus.SuspendedCredentialsNote)
	}
	// Verify suspended bar_exam_license is blocked from purchase while suspended, and revoked judicial_exam_license is blocked.
	rawBarH, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "bar_exam_license"})
	if prev := engHire.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBarH}); prev.Valid {
		t.Fatal("expected bar_exam_license blocked while bar_admitted is suspended")
	}
	pcH2, _, _ := kernel.GetComponent[modern.PersonComponent](actH, engHire.Components, modern.CompPerson)
	pcH2.CriminalRecord = []modern.ConvictionRecord{{OffenseID: "fraud"}}
	_ = kernel.SetComponent(actH, engHire.Components, modern.CompPerson, pcH2)
	if prev := engHire.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawNotary}); prev.Valid {
		t.Fatal("expected notary_license blocked with criminal record")
	}
	rawJudApply, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "trial_judge"})
	if prev := engHire.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJudApply}); prev.Valid {
		t.Fatal("expected trial_judge apply blocked with criminal record")
	}
	if err := wsH.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}
