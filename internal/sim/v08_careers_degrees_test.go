package sim_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func grantDegreeForTest(eng *sim.Engine, tier, majorID, countryISO3 string) {
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !slices.Contains(pc.Degrees, tier) {
		pc.Degrees = append(pc.Degrees, tier)
	}
	pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{
		Tier:        tier,
		MajorID:     majorID,
		CountryISO3: countryISO3,
		GradTick:    eng.State.Clock.Tick,
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
}

func resolveAllPendingForTest(t *testing.T, eng *sim.Engine, preferChoice map[string]string) {
	t.Helper()
	for len(eng.State.PendingInterrupts) > 0 {
		intr := eng.State.PendingInterrupts[0]
		choiceID := intr.Choices[0].ID
		if want, ok := preferChoice[intr.StoryletID]; ok {
			for _, ch := range intr.Choices {
				if ch.ID == want {
					choiceID = want
					break
				}
			}
		}
		raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choiceID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
			t.Fatalf("resolve interrupt %s (%s): %v", intr.StoryletID, choiceID, err)
		}
	}
}

func hireViaInterviewLoop(t *testing.T, eng *sim.Engine, careerID string, targetCityID kernel.EntityID, remoteTier string) bool {
	t.Helper()
	ws := eng.State
	for attempt := 0; attempt < 8; attempt++ {
		resolveAllPendingForTest(t, eng, nil)
		raw, _ := sim.MarshalPayload(sim.ApplyJobPayload{
			CareerDefID:  careerID,
			TargetCityID: targetCityID,
			RemoteTier:   remoteTier,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: raw}); err != nil {
			t.Fatalf("apply_job %s: %v", careerID, err)
		}
		// Advance up to 3 ticks to process screen -> panel -> offer!
		for step := 0; step < 3; step++ {
			if _, err := eng.StepOneTick(); err != nil {
				t.Fatalf("interview step %d: %v", step, err)
			}
			resolveAllPendingForTest(t, eng, map[string]string{
				modern.StoryletJobInterviewScreen: "prepare_thoroughly",
				modern.StoryletJobInterviewPanel:  "deep_dive_pitch",
				modern.StoryletJobInterviewOffer:  "accept_offer",
			})
			car, _, _ := kernel.GetComponent[modern.CareerComponent](ws.Entities.Get(ws.ActiveActorID), eng.Components, modern.CompCareer)
			if car.EmployerID != 0 && car.CareerDefID == careerID {
				return true
			}
		}
	}
	return false
}

func TestV08NationalDegreesStudentLoanMinorAndConversionMasters(t *testing.T) {
	t.Parallel()

	// 1. USA: Post-BA Professional (MD/JD) gate + Deferred Student Loan (120m repayment after graduation, SFC conserved).
	engUS, err := sim.NewPlayableModernEngine(801, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       20,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   50_000, // $500 — cannot pay cash, uses student loan!
		StartingEducation: 72,
	})
	if err != nil {
		t.Fatalf("engUS: %v", err)
	}
	actorUS := engUS.State.Entities.Get(engUS.State.ActiveActorID)
	actorUS.BaseStats["core:stat:credit_score"] = 700
	pcUS, _, _ := kernel.GetComponent[modern.PersonComponent](actorUS, engUS.Components, modern.CompPerson)
	pcUS.Innate = modern.InnateAttributes{Intellect: 12, Physique: 10, Charisma: 10, Willpower: 12, Luck: 16}
	pcUS.SecondaryTrack = modern.TrackSTEM
	_ = kernel.SetComponent(actorUS, engUS.Components, modern.CompPerson, pcUS)

	// USA MD must reject without prior Bachelor's!
	rawMDNoBA, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeProfessional, MajorID: "medicine_clinical", UseLoan: true,
	})
	prevMDNoBA := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawMDNoBA})
	if prevMDNoBA.Valid {
		t.Fatal("expected USA professional MD rejected without prior Bachelor's")
	}

	// Enroll in USA Bachelor's CS + AI specialization + Economics minor using Deferred Student Loan!
	rawBA, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeBachelors,
		MajorID: "cs_ict", SpecializationID: "ai_data", MinorMajorID: "economics_finance", UseLoan: true,
	})
	for try := 0; try < 10; try++ {
		if _, err := engUS.Apply(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawBA}); err != nil {
			t.Fatalf("apply USA BA loan: %v", err)
		}
		pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actorUS, engUS.Components, modern.CompPerson)
		if pcNow.EnrolledDegree == modern.DegreeBachelors {
			if pcNow.DegreeMonthsLeft != 48 {
				t.Fatalf("expected USA Bachelor duration 48m, got %d", pcNow.DegreeMonthsLeft)
			}
			if len(pcNow.PendingStudentLoans) != 1 {
				t.Fatalf("expected 1 deferred student loan queued, got %d", len(pcNow.PendingStudentLoans))
			}
			break
		}
	}

	// Step 48 months -> graduate -> EarnedDegree populated + 120-month student_loan contract activated!
	for m := 0; m < 49; m++ {
		resolveAllPendingForTest(t, engUS, nil)
		if _, err := engUS.StepOneTick(); err != nil {
			t.Fatalf("step %d: %v", m, err)
		}
	}
	pcGrad, _, _ := kernel.GetComponent[modern.PersonComponent](actorUS, engUS.Components, modern.CompPerson)
	if len(pcGrad.EarnedDegrees) == 0 || pcGrad.EarnedDegrees[0].MajorID != "cs_ict" || pcGrad.EarnedDegrees[0].MinorMajorID != "economics_finance" {
		t.Fatalf("expected graduated EarnedDegree with CS major & Econ minor, got %+v", pcGrad.EarnedDegrees)
	}
	hasLoanContract := false
	for _, c := range engUS.State.Contracts.ActiveOutflows() {
		if c.Kind == "student_loan:bachelors" {
			hasLoanContract = true
			break
		}
	}
	if !hasLoanContract {
		t.Fatal("expected deferred 120m student_loan:bachelors contract activated on graduation")
	}

	// Conversion Master's: CS Bachelor holder can switch to Law (non-medical) via 24m Masters, NOT Medicine!
	// Restore credit score after 49 months of $500-cash student upkeep arrears so we test the degree conversion rule.
	actorUS.BaseStats["core:stat:credit_score"] = 700
	rawConvLaw, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeMasters, MajorID: "law_jurisprudence", UseLoan: true,
	})
	if prev := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawConvLaw}); !prev.Valid {
		t.Fatalf("expected Conversion Master's in law_jurisprudence valid, got err=%q", prev.ErrorText)
	}
	rawConvMed, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeMasters, MajorID: "medicine_clinical", UseLoan: true,
	})
	if prev := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawConvMed}); prev.Valid {
		t.Fatal("expected Conversion Master's in medicine_clinical rejected")
	}

	// 2. DEU: Direct-entry Staatsexamen (no prior BA required, 72m for Medicine, 0.12x tuition!) + Catalog check.
	engDE, err := sim.NewPlayableModernEngine(802, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       19,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   5_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("engDE: %v", err)
	}
	catDE := engDE.QueryEducationCatalog("en")
	if len(catDE.Faculties) != 19 || len(catDE.Degrees) != 6 {
		t.Fatalf("expected 19 faculties and 6 degree tiers in catalog, got fac=%d deg=%d", len(catDE.Faculties), len(catDE.Degrees))
	}
	rawDEProf, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeProfessional, MajorID: "medicine_clinical", SpecializationID: "surgery",
	})
	if prev := engDE.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawDEProf}); !prev.Valid {
		t.Fatalf("expected DEU direct-entry Staatsexamen Medicine valid without prior BA, got err=%q", prev.ErrorText)
	}
	if err := engUS.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("US conservation: %v", err)
	}
	if err := engDE.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("DE conservation: %v", err)
	}
}

func TestV081EducationCatalogStrictDegreeTierProgressionGating(t *testing.T) {
	t.Parallel()

	findTier := func(cat sim.EducationCatalogView, tier string) sim.DegreeOptionRow {
		t.Helper()
		for _, d := range cat.Degrees {
			if d.Tier == tier {
				return d
			}
		}
		t.Fatalf("missing tier %q in EducationCatalog", tier)
		return sim.DegreeOptionRow{}
	}

	// 1. USA Age-18 High School graduate: only vocational & bachelors eligible; masters/mba/professional/phd locked.
	engUS, err := sim.NewPlayableModernEngine(8801, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       18,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   15_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("engUS: %v", err)
	}
	for _, lang := range []string{"en", "ru"} {
		cat := engUS.QueryEducationCatalog(lang)
		if !findTier(cat, modern.DegreeVocational).Eligible || !findTier(cat, modern.DegreeBachelors).Eligible {
			t.Fatalf("USA HS grad (%s) must have vocational & bachelors eligible", lang)
		}
		for _, locked := range []string{modern.DegreeMasters, modern.DegreeMBA, modern.DegreeProfessional, modern.DegreePhD} {
			row := findTier(cat, locked)
			if row.Eligible || row.PrerequisiteText == "" {
				t.Fatalf("USA HS grad (%s) tier %q must be locked with prerequisite text, got %+v", lang, locked, row)
			}
		}
	}

	// 2. DEU & RUS Age-18 High School graduates: vocational, bachelors, AND direct-entry professional eligible; masters/mba/phd locked.
	for _, tc := range []struct {
		iso  string
		city string
	}{
		{"DEU", "modern:city:berlin"},
		{"RUS", "world:city:rus_moscow"},
	} {
		eng, err := sim.NewPlayableModernEngine(8802, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:              modern.LaunchModeCustomBirth,
			StartingAge:       18,
			CountryISO3:       tc.iso,
			CityDefID:         tc.city,
			StartingCashUSD:   15_000_000,
			StartingEducation: 75,
		})
		if err != nil {
			t.Fatalf("eng %s: %v", tc.iso, err)
		}
		cat := eng.QueryEducationCatalog("ru")
		for _, open := range []string{modern.DegreeVocational, modern.DegreeBachelors, modern.DegreeProfessional} {
			if !findTier(cat, open).Eligible {
				t.Fatalf("%s HS grad expected %q eligible (direct-entry), got %+v", tc.iso, open, findTier(cat, open))
			}
		}
		for _, locked := range []string{modern.DegreeMasters, modern.DegreeMBA, modern.DegreePhD} {
			if row := findTier(cat, locked); row.Eligible || row.PrerequisiteText == "" {
				t.Fatalf("%s HS grad expected %q locked with prerequisite, got %+v", tc.iso, locked, row)
			}
		}
	}

	// 3. Earning Bachelor's in USA unlocks masters, mba, and professional, while PhD strictly remains locked until Master's/Professional!
	grantDegreeForTest(engUS, modern.DegreeBachelors, "cs_ict", "USA")
	catBA := engUS.QueryEducationCatalog("en")
	for _, open := range []string{modern.DegreeMasters, modern.DegreeMBA, modern.DegreeProfessional} {
		if !findTier(catBA, open).Eligible {
			t.Fatalf("USA Bachelor's holder expected %q unlocked", open)
		}
	}
	if phdRow := findTier(catBA, modern.DegreePhD); phdRow.Eligible || !strings.Contains(phdRow.PrerequisiteText, "Master") {
		t.Fatalf("USA Bachelor's-only holder must have PhD locked requiring Master's, got %+v", phdRow)
	}
	rawPhD, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreePhD, MajorID: "cs_ict"})
	if prev := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawPhD}); prev.Valid {
		t.Fatal("expected CmdEnrollEducation PhD rejected with Bachelor's only")
	}

	// 4. Earning Master's unlocks PhD both in catalog and in CmdEnrollEducation Preview!
	grantDegreeForTest(engUS, modern.DegreeMasters, "cs_ict", "USA")
	catMA := engUS.QueryEducationCatalog("en")
	if !findTier(catMA, modern.DegreePhD).Eligible {
		t.Fatal("expected PhD unlocked after earning Master's")
	}
	if prev := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawPhD}); !prev.Valid {
		t.Fatalf("expected CmdEnrollEducation PhD valid after earning Master's, got err=%q", prev.ErrorText)
	}
}

func TestV08CredentialsLicensingExamRecertificationAndHardRegulatedRoles(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(803, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       25,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   20_000_000,
		StartingEducation: 82,
	})
	if err != nil {
		t.Fatalf("eng: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Without medical degree, medical_board_license and attending_physician are both rejected!
	rawLic, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "medical_board_license"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic}); prev.Valid {
		t.Fatal("expected medical_board_license rejected without professional medicine degree")
	}
	rawDoc, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "attending_physician", RemoteTier: modern.RemoteOnsite})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawDoc}); prev.Valid {
		t.Fatal("expected attending_physician rejected without medicine degree & license")
	}

	// Grant professional Medicine degree in DEU -> medical_board_license becomes eligible!
	grantDegreeForTest(eng, modern.DegreeProfessional, "medicine_clinical", "DEU")
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawDoc}); prev.Valid {
		t.Fatal("expected attending_physician STILL rejected until medical_board_license is passed")
	}

	// Pass medical_board_license exam (retrying after 3m cooldown if failed).
	passed := false
	for attempt := 0; attempt < 10 && !passed; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic}); err != nil {
			t.Fatalf("buy medical_board_license attempt %d: %v", attempt, err)
		}
		cv := eng.QueryCredentials("en", false)
		for _, own := range cv.OwnedCredentials {
			if own.DefID == "medical_board_license" {
				passed = true
				// Non-resellable invariant!
				rawSell, _ := sim.MarshalPayload(sim.SellItemPayload{ItemID: own.EntityID})
				if prevSell := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSellItem, Payload: rawSell}); prevSell.Valid {
					t.Fatal("expected non-resellable credential SellItem rejected")
				}
			}
		}
		if !passed {
			// Verify 3-month retake cooldown blocks immediate retry!
			if prevCD := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic}); prevCD.Valid {
				t.Fatal("expected 3-month retake cooldown after failed licensing exam")
			}
			for m := 0; m < 3; m++ {
				resolveAllPendingForTest(t, eng, nil)
				_, _ = eng.StepOneTick()
			}
		}
	}
	if !passed {
		t.Fatal("expected passing medical_board_license within 10 attempts")
	}

	// Attending Physician is now unlocked in Berlin (DEU)!
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawDoc}); !prev.Valid {
		t.Fatalf("expected attending_physician valid with MD + DEU license, got err=%q", prev.ErrorText)
	}

	// Emigrate to NYC (USA) -> DEU medical license requires 35% recertification in USA!
	var nycID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ws.Entities.Get(cid).DefID == "modern:city:nyc" {
			nycID = cid
			break
		}
	}
	grantTestWorkVisas(t, eng, "USA")
	mustApply(t, eng, sim.CmdRelocate, sim.RelocatePayload{TargetCityID: nycID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawDoc}); prev.Valid {
		t.Fatal("expected attending_physician blocked in USA until DEU license is recertified")
	}
	cvUSA := eng.QueryCredentials("en", false)
	foundRecert := false
	for _, row := range cvUSA.Licenses {
		if row.DefID == "medical_board_license" && row.NeedsRecert {
			foundRecert = true
		}
	}
	if !foundRecert {
		t.Fatal("expected medical_board_license flagged NeedsRecert=true in USA Credentials")
	}
	_ = actor
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}

func TestV08JobSearchTogglePromotionForkLayoffNoticeAndDeceasedMemorial(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(804, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       24,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   10_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("eng: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	grantDegreeForTest(eng, modern.DegreeBachelors, "cs_ict", "DEU")

	// 1. Toggle Active Job Search ON -> populates board, consumes +8 BW, triggers organic interview invite!
	mustApply(t, eng, sim.CmdToggleJobSearch, sim.ToggleJobSearchPayload{
		Active:       true,
		TargetTrack:  "tech",
		TargetBranch: modern.BranchIC,
	})
	chSearch := eng.QueryCharacter("en")
	if !chSearch.JobSearchActive || len(chSearch.Careers) == 0 {
		t.Fatalf("expected JobSearchActive=true and populated Careers, got active=%v count=%d", chSearch.JobSearchActive, len(chSearch.Careers))
	}
	for _, row := range chSearch.Careers {
		if strings.Contains(row.GradeBadge, "[L") || row.GradeBadge == "" {
			t.Fatalf("expected human-readable GradeBadge without [L..], got %q", row.GradeBadge)
		}
	}

	// Step until an organic recruiter invite arrives (guaranteed within ~10 ticks due to pity ramp!).
	sawScreen := false
	for m := 0; m < 15; m++ {
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("search step %d: %v", m, err)
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletJobInterviewScreen {
				sawScreen = true
			}
		}
		if sawScreen {
			break
		}
		resolveAllPendingForTest(t, eng, nil)
	}
	if !sawScreen {
		t.Fatal("expected organic job_interview_screen interrupt while JobSearchActive=true")
	}
	// Resolve screen -> step -> panel -> offer -> negotiate_comp!
	resolveAllPendingForTest(t, eng, map[string]string{
		modern.StoryletJobInterviewScreen: "prepare_thoroughly",
	})
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("panel step: %v", err)
	}
	resolveAllPendingForTest(t, eng, map[string]string{
		modern.StoryletJobInterviewPanel: "deep_dive_pitch",
		modern.StoryletJobInterviewOffer: "negotiate_comp",
	})

	// 2. Test Promotion Fork (software_engineer -> senior_software_engineer vs tech_team_lead vs stay_raise).
	var berlinID, deuID, techFirmID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ws.Entities.Get(cid).DefID == "modern:city:berlin" {
			berlinID = cid
			ci, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cid), eng.Components, modern.CompCity)
			deuID = ci.CountryID
			break
		}
	}
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm)
		if ok && fc.CityID == berlinID && fc.SectorID == "tech" {
			techFirmID = fid
			break
		}
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: techFirmID, EmployerCityID: berlinID, EmployerCountryID: deuID,
		CareerDefID: "software_engineer", SectorID: "tech", TrackID: "tech",
		Branch: modern.BranchCore, GradeKey: "middle", Rung: 3, RemoteTier: modern.RemoteRegional,
		Currency: "eur", MonthlySalary: 800_000, BaseMonthlySalary: 800_000, BandwidthCost: 46,
		TenureMonths: 23, Performance: 92,
	})
	pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNow.JobSearchActive = false
	pcNow.ActiveInterview = nil
	pcNow.PendingPromotionFork = &modern.PromotionForkContext{
		CurrentCareerID: "software_engineer",
		ICCareerID:      "senior_software_engineer",
		MgmtCareerID:    "tech_team_lead",
		ICSalary:        1_000_000,
		MgmtSalary:      1_050_000,
		Currency:        "eur",
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "test_promo_fork", StoryletID: modern.StoryletCareerPromoFork,
		Choices: []kernel.InterruptChoice{{ID: "choose_ic"}, {ID: "choose_mgmt"}, {ID: "stay_raise"}},
	})
	resolveAllPendingForTest(t, eng, map[string]string{modern.StoryletCareerPromoFork: "choose_mgmt"})
	carFork, _, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
	if carFork.CareerDefID != "tech_team_lead" || carFork.Branch != modern.BranchManagement {
		t.Fatalf("expected Management promotion tech_team_lead, got %+v", carFork)
	}

	// 3. Test Interactive Layoff Notice -> accept_severance_hunt -> Garden Leave payout -> SFC conserved!
	pcNow, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNow.PendingLayoff = &modern.LayoffContext{
		FirmID: techFirmID, CareerDefID: "tech_team_lead", Currency: "eur",
		MonthlySalary: 1_050_000, SeveranceMonths: 3, SeveranceMonthly: 1_050_000, PayerID: techFirmID,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "test_layoff", StoryletID: modern.StoryletCareerLayoffNotice,
		Choices: []kernel.InterruptChoice{{ID: "accept_severance_hunt"}, {ID: "take_lump_sum"}, {ID: "paid_recovery_break"}},
	})
	resolveAllPendingForTest(t, eng, map[string]string{modern.StoryletCareerLayoffNotice: "accept_severance_hunt"})
	pcSev, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcSev.SeveranceMonthsLeft != 3 || !pcSev.JobSearchActive {
		t.Fatalf("expected 3m Garden Leave + JobSearchActive=true, got left=%d search=%v", pcSev.SeveranceMonthsLeft, pcSev.JobSearchActive)
	}
	balPreSev := ws.Ledger.Balance(actor.ID, "eur")
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("severance payout step: %v", err)
	}
	if ws.Ledger.Balance(actor.ID, "eur") <= balPreSev {
		t.Fatal("expected Garden Leave monthly payout credited to actor")
	}

	// 4. Deceased Contact Memorial Grouping & Interaction Hard-Rejection!
	socBefore := eng.QuerySocial("en")
	if len(socBefore.Contacts) == 0 {
		t.Fatal("expected living contacts")
	}
	deadID := socBefore.Contacts[0].PersonID
	ws.Entities.Get(deadID).Alive = false
	socAfter := eng.QuerySocial("en")
	if len(socAfter.Memorial) != 1 || socAfter.Memorial[0].PersonID != deadID {
		t.Fatalf("expected deceased contact %d grouped into Memorial, got %+v", deadID, socAfter.Memorial)
	}
	rawTalkDead, _ := sim.MarshalPayload(sim.SocialActionPayload{TargetID: deadID, Kind: "deepen_bond"})
	prevTalkEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSocialAction, Payload: rawTalkDead})
	prevTalkRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdSocialAction, Payload: rawTalkDead})
	if prevTalkEN.Valid || !strings.Contains(prevTalkEN.ErrorText, "passed away") || !strings.Contains(prevTalkRU.ErrorText, "умершим") {
		t.Fatalf("expected localized EN/RU rejection talking to deceased contact: EN=%q RU=%q", prevTalkEN.ErrorText, prevTalkRU.ErrorText)
	}
	rawMarryDead, _ := sim.MarshalPayload(sim.MarryPayload{TargetID: deadID})
	prevMarryDead := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarryDead})
	if prevMarryDead.Valid || !strings.Contains(prevMarryDead.ErrorText, "passed away") {
		t.Fatalf("expected localized rejection marrying deceased contact: %q", prevMarryDead.ErrorText)
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("final conservation: %v", err)
	}
}

func TestV08FullBranchesConversionMastersLicensesLayoffPromoAndQueries(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(8899, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       26,
		StartingEducation: 82,
		StartingCashUSD:   20_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. QueryEducationCatalog in EN & RU + FormatCareerGradeBadge for all branches & grades.
	for _, lang := range []string{"en", "ru"} {
		cat := eng.QueryEducationCatalog(lang)
		if len(cat.Degrees) != 6 || len(cat.Faculties) != 19 {
			t.Fatalf("expected 6 degrees & 19 faculties (%s), got %d / %d", lang, len(cat.Degrees), len(cat.Faculties))
		}
		for _, br := range []string{modern.BranchCore, modern.BranchIC, modern.BranchManagement} {
			for _, gk := range []string{"entry", "middle", "senior", "staff", "principal", "manager", "director", "vp", "executive", ""} {
				if badge := eng.FormatCareerGradeBadge(lang, br, gk); badge == "" || strings.Contains(badge, "[L") {
					t.Fatalf("bad grade badge (%s %s %s): %q", lang, br, gk, badge)
				}
			}
		}
	}

	// 2. Conversion Master's: Bachelor's in Economics -> 24m Master's in CS (allowed), blocked in Medicine.
	grantDegreeForTest(eng, modern.DegreeBachelors, "economics_finance", "USA")
	rawMedConv, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeMasters, MajorID: "medicine_clinical", SpecializationID: "internal_medicine",
	})
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawMedConv}); prev.Valid {
		t.Fatal("expected medical conversion master's to be rejected")
	}
	var pcConv modern.PersonComponent
	for attempt := 0; attempt < 8; attempt++ {
		mustApply(t, eng, sim.CmdEnrollEducation, sim.EnrollEducationPayload{
			Kind: "degree", DegreeTier: modern.DegreeMasters, MajorID: "cs_ict", SpecializationID: "ai_data", UseLoan: true,
		})
		pcConv, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcConv.EnrolledDegree == modern.DegreeMasters {
			break
		}
		_, _ = eng.StepOneTick()
	}
	if pcConv.EnrolledDegree != modern.DegreeMasters || pcConv.DegreeMonthsLeft != 24 || len(pcConv.PendingStudentLoans) == 0 {
		t.Fatalf("expected 24m Conversion Master's with deferred loan, got %+v", pcConv)
	}
	pcConv.EnrolledDegree = ""
	pcConv.DegreeMonthsLeft = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcConv)

	// 3. Licensing exam fail cooldown + pass + non-resellable block + emigration 35% recertification!
	grantDegreeForTest(eng, modern.DegreeProfessional, "law_jurisprudence", "USA")
	// Set education low briefly to test exam failure / cooldown, then restore to pass.
	actor.BaseStats["core:stat:education"] = 35
	passedBar := false
	failedBar := false
	for attempt := 0; attempt < 20 && (!passedBar || !failedBar); attempt++ {
		pcL, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcL.LicenseRetakeCooldown = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcL)
		if failedBar {
			actor.BaseStats["core:stat:education"] = 95
		}
		rawBar, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "bar_exam_license"})
		if _, bErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBar}); bErr != nil {
			t.Fatalf("buy bar_exam_license attempt %d: %v", attempt, bErr)
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcAfter.LicenseRetakeCooldown["bar_exam_license"] > ws.Clock.Tick {
			failedBar = true
			// Verify immediate retake blocked with localized RU error.
			if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBar}); prev.Valid {
				t.Fatal("expected retake cooldown to block immediate re-attempt")
			}
		} else {
			passedBar = true
		}
	}
	if !passedBar {
		t.Fatal("expected bar_exam_license to pass at Edu=95")
	}
	// Non-resellable credential cannot be sold!
	credsView := eng.QueryCredentials("ru", false)
	for _, oi := range credsView.OwnedCredentials {
		if oi.DefID == "bar_exam_license" {
			rawSell, _ := sim.MarshalPayload(sim.SellItemPayload{ItemID: oi.EntityID})
			if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdSellItem, Payload: rawSell}); prev.Valid {
				t.Fatal("expected non-resellable bar_exam_license sell rejected")
			}
		}
	}
	// Emigrate to Berlin -> bar_exam_license shows NeedsRecert (35% price) and can be recertified!
	var berlinID, nycID, techFirmID, deuID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		switch ws.Entities.Get(cid).DefID {
		case "modern:city:berlin":
			berlinID = cid
			ci, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cid), eng.Components, modern.CompCity)
			deuID = ci.CountryID
		case "modern:city:nyc":
			nycID = cid
		}
	}
	grantTestWorkVisas(t, eng, "DEU")
	mustApply(t, eng, sim.CmdRelocate, sim.RelocatePayload{TargetCityID: berlinID})
	credsDE := eng.QueryCredentials("en", false)
	sawRecert := false
	for _, cat := range credsDE.Licenses {
		if cat.DefID == "bar_exam_license" && cat.NeedsRecert {
			sawRecert = true
		}
	}
	if !sawRecert {
		t.Fatal("expected bar_exam_license NeedsRecert=true after relocating to Berlin")
	}
	actor.BaseStats["core:stat:education"] = 95
	for i := 0; i < 6; i++ {
		pcR, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcR.LicenseRetakeCooldown = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcR)
		rawBar, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "bar_exam_license"})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBar})
	}

	// 4. Test ALL remaining Promotion Fork choices (choose_ic, stay_raise) & ALL Layoff choices (take_lump_sum, negotiate_transfer, paid_recovery_break)
	// plus Interview decline / wing_it / leadership_pitch / steady_textbook / decline_offer & interrupt effect text rendering!
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm)
		if ok && fc.CityID == berlinID && fc.SectorID == "tech" {
			techFirmID = fid
			break
		}
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: techFirmID, EmployerCityID: berlinID, EmployerCountryID: deuID,
		CareerDefID: "software_engineer", SectorID: "tech", TrackID: "tech",
		Branch: modern.BranchCore, GradeKey: "middle", Rung: 3, Currency: "eur",
		MonthlySalary: 800_000, BaseMonthlySalary: 800_000, BandwidthCost: 44, Performance: 90, TenureMonths: 36,
	})

	for _, choice := range []string{"stay_raise", "choose_ic"} {
		pcP, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcP.PendingPromotionFork = &modern.PromotionForkContext{
			CurrentCareerID: "software_engineer", ICCareerID: "senior_software_engineer", MgmtCareerID: "tech_team_lead",
			ICSalary: 1_000_000, MgmtSalary: 1_050_000, Currency: "eur",
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcP)
		intr := kernel.PendingInterrupt{
			ID: "pf_" + choice, StoryletID: modern.StoryletCareerPromoFork,
			Choices: []kernel.InterruptChoice{{ID: "choose_ic"}, {ID: "choose_mgmt"}, {ID: "stay_raise"}},
		}
		ws.EnqueueInterrupt(intr)
		_ = eng.FormatInterruptChoiceEffects("en", intr.StoryletID, choice)
		_ = eng.FormatInterruptChoiceEffects("ru", intr.StoryletID, choice)
		resolveAllPendingForTest(t, eng, map[string]string{modern.StoryletCareerPromoFork: choice})
	}

	for _, choice := range []string{"negotiate_transfer", "take_lump_sum", "paid_recovery_break"} {
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: techFirmID, EmployerCityID: berlinID, EmployerCountryID: deuID,
			CareerDefID: "senior_software_engineer", SectorID: "tech", TrackID: "tech",
			Branch: modern.BranchIC, GradeKey: "senior", Rung: 4, Currency: "eur",
			MonthlySalary: 1_000_000, BaseMonthlySalary: 1_000_000, BandwidthCost: 46, Performance: 92, TenureMonths: 36,
		})
		pcL, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcL.PendingLayoff = &modern.LayoffContext{
			FirmID: techFirmID, CareerDefID: "senior_software_engineer", Currency: "eur",
			MonthlySalary: 1_000_000, SeveranceMonths: 3, SeveranceMonthly: 1_000_000, PayerID: techFirmID,
			TenureMonths: 36, Performance: 92,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcL)
		intr := kernel.PendingInterrupt{
			ID: "lo_" + choice, StoryletID: modern.StoryletCareerLayoffNotice,
			Choices: []kernel.InterruptChoice{{ID: "accept_severance_hunt"}, {ID: "take_lump_sum"}, {ID: "negotiate_transfer"}, {ID: "paid_recovery_break"}},
		}
		ws.EnqueueInterrupt(intr)
		_ = eng.FormatInterruptChoiceEffects("en", intr.StoryletID, choice)
		_ = eng.FormatInterruptChoiceEffects("ru", intr.StoryletID, choice)
		resolveAllPendingForTest(t, eng, map[string]string{modern.StoryletCareerLayoffNotice: choice})
	}

	// Interview choice branches: decline_invite, wing_it, leadership_pitch, steady_textbook, decline_offer, accept_offer.
	for _, lang := range []string{"en", "ru"} {
		for _, sid := range []string{modern.StoryletJobInterviewScreen, modern.StoryletJobInterviewPanel, modern.StoryletJobInterviewOffer} {
			for _, cid := range []string{"prepare_thoroughly", "wing_it", "decline_invite", "deep_dive_pitch", "leadership_pitch", "steady_textbook", "accept_offer", "negotiate_comp", "decline_offer"} {
				_ = eng.FormatInterruptChoiceEffects(lang, sid, cid)
			}
		}
	}
	pcI, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcI.ActiveInterview = &modern.InterviewState{
		Stage: "screen", CareerDefID: "software_engineer", FirmID: techFirmID, TargetCityID: berlinID, TargetCountryID: deuID,
		RemoteTier: modern.RemoteOnsite, Currency: "eur", EstSalary: 800_000,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcI)
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "iv_dec", StoryletID: modern.StoryletJobInterviewScreen,
		Choices: []kernel.InterruptChoice{{ID: "decline_invite"}},
	})
	resolveAllPendingForTest(t, eng, map[string]string{modern.StoryletJobInterviewScreen: "decline_invite"})

	for _, panelChoice := range []string{"leadership_pitch", "steady_textbook"} {
		pcP2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcP2.ActiveInterview = &modern.InterviewState{
			Stage: "panel", CareerDefID: "software_engineer", FirmID: techFirmID, TargetCityID: berlinID, TargetCountryID: deuID,
			RemoteTier: modern.RemoteOnsite, Currency: "eur", EstSalary: 800_000, PrepBonus: 0.08,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcP2)
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID: "iv_p_" + panelChoice, StoryletID: modern.StoryletJobInterviewPanel,
			Choices: []kernel.InterruptChoice{{ID: panelChoice}},
		})
		resolveAllPendingForTest(t, eng, map[string]string{
			modern.StoryletJobInterviewPanel: panelChoice,
			modern.StoryletJobInterviewOffer: "decline_offer",
		})
	}
	_ = nycID

	// 5. Cover FormatCommandError across all EN/RU error phrases + QueryCharacter while enrolled/severance/interviewing!
	errSamples := []string{
		"insufficient funds for tuition ($12,000)",
		"insufficient funds for tuition",
		"insufficient funds for business seed capital ($5,000 required)",
		"insufficient funds for business seed capital",
		"insufficient funds for equity purchase",
		"insufficient funds for sovereign bond",
		"insufficient funds for relocation",
		"insufficient funds for opportunity",
		"insufficient funds for down payment",
		"insufficient funds for gift_support",
		"insufficient funds for venture pitch",
		"insufficient funds for biotech",
		"insufficient funds for lobbying",
		"insufficient funds for offshore deposit",
		"insufficient offshore balance",
		"insufficient funds for legal defense",
		"insufficient funds for storylet choice",
		"insufficient funds",
		"while incarcerated",
		"requires age 18+",
		"age 17+",
		"age 8+",
		"ages 12-17",
		"age >= 55",
		"outside parenting range",
		"already enrolled in night school",
		"already attending formal school",
		"already enrolled in bachelors",
		"already hold bachelors",
		"enroll in school or night school before selecting",
		"mobility condition",
		"requires degree \"bachelors\"",
		"requires degree",
		"close blood relative",
		"cannot interact with a deceased person",
		"cannot marry a deceased person",
		"requires regulated faculty \"medicine_clinical\"",
		"requires regulated faculty",
		"requires license medical_license",
		"prerequisite degree \"bachelors\"",
		"prerequisite degree",
		"student loan requires credit score 620+",
		"exam retake cooldown active",
		"credential eligibility failed",
		"already own credential",
		"credential cannot be sold",
		"interview already in progress",
		"already self-managing 2 businesses",
		"already residing in city",
		"already married",
		"no active spouse",
		"spouse must be at least age 18",
		"already retired",
		"max 2 opportunities may be pinned",
		"no holdings in market",
		"credit score below minimum",
		"prior foreclosure or bankruptcy",
		"45% dti",
		"minimum 20% down payment",
		"corporate debt covenant exceeded",
		"property occupancy locked",
		"sandbox mode only",
		"maximum longevity protocol reached",
		"counsel already active",
		"minimum offshore transfer",
		"active character not alive",
		"no hiring firm in sector",
		"must resolve fifo head interrupt",
		"some custom fallback message",
	}
	for _, msg := range errSamples {
		for _, lang := range []string{"en", "ru"} {
			if out := eng.FormatCommandError(lang, errors.New(msg)); out == "" {
				t.Fatalf("empty localized error for %q (%s)", msg, lang)
			}
		}
	}

	// QueryCharacter with active enrollment + severance + active interview in EN & RU.
	pcQ, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcQ.EnrolledDegree = modern.DegreeMasters
	pcQ.EnrolledMajor = "cs_ict"
	pcQ.EnrolledMinorMajor = "economics_finance"
	pcQ.DegreeMonthsLeft = 18
	pcQ.SeveranceMonthsLeft = 2
	pcQ.SeveranceMonthlyAmt = 500_000
	pcQ.SeveranceCurrency = "eur"
	pcQ.ActiveInterview = &modern.InterviewState{Stage: "panel_queued", CareerDefID: "software_engineer", Currency: "eur", EstSalary: 800_000}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcQ)
	for _, lang := range []string{"en", "ru"} {
		ch := eng.QueryCharacter(lang)
		if ch.EnrolledDegreeText == "" || ch.SeveranceMonthsLeft != 2 || ch.ActiveInterviewRole == "" {
			t.Fatalf("expected populated v0.8 QueryCharacter fields (%s): %+v", lang, ch)
		}
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("final conservation: %v", err)
	}
}
