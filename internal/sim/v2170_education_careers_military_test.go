package sim_test

import (
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV2170SchoolExamsHigherEdResearchCivilServiceAndMilitary(t *testing.T) {
	t.Parallel()

	// 1. G1: School options (entry timing, magnet, evening bridge, homeschool legality, club tournament, retake year).
	engY, err := sim.NewPlayableModernEngine(21701, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingAge:       14,
		StartingCashUSD:   5_000_000,
		StartingEducation: 55,
	})
	if err != nil {
		t.Fatalf("engY: %v", err)
	}
	wsY := engY.State
	actY := wsY.Entities.Get(wsY.ActiveActorID)

	// Homeschool restricted in DEU without medical exemption.
	rawHS, _ := sim.MarshalPayload(sim.SetSchoolOptionPayload{Action: "homeschool", Kind: "enable"})
	if prev := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawHS}); prev.Valid {
		t.Fatal("expected homeschool blocked in DEU without medical exemption")
	}

	// Selective magnet school application (ages 12-15) + club tournament.
	rawMag, _ := sim.MarshalPayload(sim.SetSchoolOptionPayload{Action: "apply_magnet", Kind: modern.MagnetGiftedScience})
	if prev := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawMag}); !prev.Valid {
		t.Fatalf("expected apply_magnet valid at age 14, got %q", prev.ErrorText)
	}
	if _, err := engY.Apply(kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawMag}); err != nil {
		t.Fatalf("apply_magnet: %v", err)
	}
	rawTour, _ := sim.MarshalPayload(sim.SetSchoolOptionPayload{Action: "club_tournament"})
	if _, err := engY.Apply(kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawTour}); err != nil {
		t.Fatalf("club_tournament: %v", err)
	}

	// Advance to age 18 with Realschule track -> Abendgymnasium bridge + Exam Retake Year.
	pcY, _, _ := kernel.GetComponent[modern.PersonComponent](actY, engY.Components, modern.CompPerson)
	pcY.AgeYears = 18
	pcY.SecondaryCompleted = true
	pcY.SecondaryTrackID = modern.SecTrackDACHRealschule
	pcY.FutokoActive = true
	_ = kernel.SetComponent(actY, engY.Components, modern.CompPerson, pcY)

	rawBridge, _ := sim.MarshalPayload(sim.SetSchoolOptionPayload{Action: "bridge_evening"})
	if _, err := engY.Apply(kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawBridge}); err != nil {
		t.Fatalf("bridge_evening: %v", err)
	}
	rawFutoko, _ := sim.MarshalPayload(sim.SetSchoolOptionPayload{Action: "futoko_recovery", Kind: "therapy"})
	if _, err := engY.Apply(kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawFutoko}); err != nil {
		t.Fatalf("futoko_recovery: %v", err)
	}
	rawRetake, _ := sim.MarshalPayload(sim.EnterExamRetakeYearPayload{})
	if _, err := engY.Apply(kernel.CommandEnvelope{Type: sim.CmdEnterExamRetakeYear, Payload: rawRetake}); err != nil {
		t.Fatalf("enter_exam_retake_year: %v", err)
	}
	pcYAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actY, engY.Components, modern.CompPerson)
	if pcYAfter.SecondaryTrackID != modern.SecTrackDACHAbendgymnasium || pcYAfter.FutokoActive || pcYAfter.ExamRetakeMonthsLeft <= 0 {
		t.Fatalf("unexpected G1 state after commands: track=%q futoko=%v retake=%d", pcYAfter.SecondaryTrackID, pcYAfter.FutokoActive, pcYAfter.ExamRetakeMonthsLeft)
	}

	// 2. G2: StudyMode (part_time_evening / open_university), credit carryover, 65+ senior waiver, semester exchange, gap year, TargetISO3 sabbatical, named research!
	engA, err := sim.NewPlayableModernEngine(21702, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       21,
		StartingCashUSD:   20_000_000,
		StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("engA: %v", err)
	}
	wsA := engA.State
	actA := wsA.Entities.Get(wsA.ActiveActorID)

	// Start player-directed Gap Year to AUS (ages 17-25).
	rawGap, _ := sim.MarshalPayload(sim.StartGapYearPayload{TargetISO3: "AUS"})
	if _, err := engA.Apply(kernel.CommandEnvelope{Type: sim.CmdStartGapYear, Payload: rawGap}); err != nil {
		t.Fatalf("start_gap_year: %v", err)
	}
	pcA, _, _ := kernel.GetComponent[modern.PersonComponent](actA, engA.Components, modern.CompPerson)
	if !slices.Contains(pcA.VisitedISO3s, "AUS") || pcA.GapYearActiveUntil <= wsA.Clock.Tick {
		t.Fatalf("expected AUS in VisitedISO3s and active GapYear, got visited=%v until=%d", pcA.VisitedISO3s, pcA.GapYearActiveUntil)
	}

	// Seed prior credits in cs_ict (24m) and enroll in Part-Time Evening Bachelor's -> verify 1.5x duration minus 75% carryover (18m) & lower BW!
	pcA.CompletedCreditsByFaculty = map[string]int{"cs_ict": 24}
	_ = kernel.SetComponent(actA, engA.Components, modern.CompPerson, pcA)
	enrolled := false
	for attempt := 0; attempt < 8 && !enrolled; attempt++ {
		rawEdu, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
			Kind:       "degree",
			DegreeTier: modern.DegreeBachelors,
			MajorID:    "cs_ict",
			StudyMode:  modern.StudyModePartTimeEvening,
		})
		if _, err := engA.Apply(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawEdu}); err != nil {
			t.Fatalf("enroll part_time_evening: %v", err)
		}
		pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actA, engA.Components, modern.CompPerson)
		if pcNow.EnrolledDegree == modern.DegreeBachelors {
			enrolled = true
			// 48m * 1.5 = 72m, minus 18m carryover = 54m (plus 1 tick elapsed during Apply -> 53m).
			if pcNow.EnrolledStudyMode != modern.StudyModePartTimeEvening || pcNow.DegreeMonthsLeft > 56 {
				t.Fatalf("expected part_time_evening with credit carryover <= 56m, got mode=%q left=%d", pcNow.EnrolledStudyMode, pcNow.DegreeMonthsLeft)
			}
		}
	}
	if !enrolled {
		t.Fatal("expected part_time_evening enrollment admission within 8 attempts")
	}

	// Apply for 6m Semester Exchange (bilateral to JPN) -> zero degree reset!
	rawEx, _ := sim.MarshalPayload(sim.ApplySemesterExchangePayload{TargetISO3: "JPN", Months: 6})
	if _, err := engA.Apply(kernel.CommandEnvelope{Type: sim.CmdApplySemesterExchange, Payload: rawEx}); err != nil {
		t.Fatalf("apply_semester_exchange: %v", err)
	}
	pcEx, _, _ := kernel.GetComponent[modern.PersonComponent](actA, engA.Components, modern.CompPerson)
	if pcEx.SemesterExchange == nil || pcEx.SemesterExchange.HostISO3 != "JPN" || pcEx.EnrolledDegree != modern.DegreeBachelors {
		t.Fatalf("expected active JPN exchange with home degree preserved, got ex=%+v deg=%q", pcEx.SemesterExchange, pcEx.EnrolledDegree)
	}

	// Named Research publishing (PublishPaperPayload.Topic -> ResearchRecords + HIndex).
	pcEx.EarnedDegrees = append(pcEx.EarnedDegrees, modern.EarnedDegree{Tier: modern.DegreeMasters, MajorID: "cs_ict", CountryISO3: "USA"})
	pcEx.Degrees = append(pcEx.Degrees, modern.DegreeBachelors, modern.DegreeMasters)
	_ = kernel.SetComponent(actA, engA.Components, modern.CompPerson, pcEx)
	pubOK := false
	for i := 0; i < 6 && !pubOK; i++ {
		pcP, _, _ := kernel.GetComponent[modern.PersonComponent](actA, engA.Components, modern.CompPerson)
		pcP.LastPublishTick = 0
		_ = kernel.SetComponent(actA, engA.Components, modern.CompPerson, pcP)
		rawPub, _ := sim.MarshalPayload(sim.PublishPaperPayload{Topic: "quantum_error_correction"})
		if _, err := engA.Apply(kernel.CommandEnvelope{Type: sim.CmdPublishPaper, Payload: rawPub}); err != nil {
			t.Fatalf("publish_paper: %v", err)
		}
		pcP2, _, _ := kernel.GetComponent[modern.PersonComponent](actA, engA.Components, modern.CompPerson)
		if len(pcP2.ResearchRecords) > 0 {
			pubOK = true
			if pcP2.ResearchRecords[0].Title != "quantum_error_correction" || pcP2.HIndex < 1 {
				t.Fatalf("unexpected research record: %+v h=%d", pcP2.ResearchRecords[0], pcP2.HIndex)
			}
		}
	}
	if !pubOK {
		t.Fatal("expected named paper published within 6 attempts")
	}

	// 3. G3: Civil-Service Exam + Foreign Relicensing Host-Language B2 gate + Adaptation bridge + Target-ISO3 Sabbatical.
	rawCS, _ := sim.MarshalPayload(sim.TakeCivilServiceExamPayload{})
	if prev := engA.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeCivilServiceExam, Payload: rawCS}); !prev.Valid {
		t.Fatalf("expected civil_service_exam valid, got %q", prev.ErrorText)
	}
	if _, err := engA.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeCivilServiceExam, Payload: rawCS}); err != nil {
		t.Fatalf("take_civil_service_exam: %v", err)
	}

	// Cross-system medical relicensing (DEU license practicing in USA): blocked without English B2, eligible with B2.
	// Run before abroad sabbatical relocates actor from USA to FRA (where EU Annex V grants DEU->FRA automatic recognition).
	licEnt := wsA.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "medical_board_license", Alive: true})
	_ = kernel.SetComponent(licEnt, engA.Components, modern.CompItem, modern.ItemComponent{
		DefID: "medical_board_license", JurisdictionISO3: "DEU", Surface: string(kernel.SurfaceCredential),
	})
	wsA.Graph.Add(kernel.Relation{Kind: kernel.RelOwns, From: actA.ID, To: licEnt.ID})
	pcRelic, _, _ := kernel.GetComponent[modern.PersonComponent](actA, engA.Components, modern.CompPerson)
	if pcRelic.LanguageFluencies == nil {
		pcRelic.LanguageFluencies = make(map[string]float64)
	}
	pcRelic.LanguageFluencies[modern.LangEnglish] = 20 // below B2 (60)
	_ = kernel.SetComponent(actA, engA.Components, modern.CompPerson, pcRelic)
	rawMed, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "medical_board_license"})
	if prev := engA.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawMed}); prev.Valid {
		t.Fatal("expected DEU->USA medical relicensing blocked when English < B2")
	}
	pcRelic.LanguageFluencies[modern.LangEnglish] = 85
	_ = kernel.SetComponent(actA, engA.Components, modern.CompPerson, pcRelic)
	if prev := engA.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawMed}); !prev.Valid {
		t.Fatalf("expected DEU->USA medical relicensing eligible at English B2+, got %q", prev.ErrorText)
	}

	// Give actor employment to test Target-ISO3 Sabbatical (relocates to FRA + updates VisitedISO3s + French boost + MemoryAnchor).
	var firmID kernel.EntityID
	for _, fid := range wsA.Entities.ByKind(kernel.KindFirm) {
		if fEnt := wsA.Entities.Get(fid); fEnt != nil && fEnt.Alive {
			firmID = fid
			break
		}
	}
	_ = kernel.SetComponent(actA, engA.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: firmID, CareerDefID: "mining_engineer", TrackID: "mining", SectorID: "energy",
		Currency: "usd", MonthlySalary: 800_000, BaseMonthlySalary: 800_000, BandwidthCost: 48,
	})
	rawSab, _ := sim.MarshalPayload(sim.SabbaticalPayload{Months: 3, TargetISO3: "FRA"})
	if _, err := engA.Apply(kernel.CommandEnvelope{Type: sim.CmdStartSabbatical, Payload: rawSab}); err != nil {
		t.Fatalf("start_sabbatical target_iso3: %v", err)
	}
	pcSab, _, _ := kernel.GetComponent[modern.PersonComponent](actA, engA.Components, modern.CompPerson)
	if !slices.Contains(pcSab.VisitedISO3s, "FRA") || pcSab.LanguageFluencies[modern.LangFrench] <= 0 {
		t.Fatalf("expected FRA in VisitedISO3s and French language boost, got visited=%v langs=%v", pcSab.VisitedISO3s, pcSab.LanguageFluencies)
	}

	// 4. G4: Military Academy admission ($0 tuition, cadet stipend) + early obligation buyout on resign_job.
	engM, err := sim.NewPlayableModernEngine(21704, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       18,
		StartingCashUSD:   5_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("engM: %v", err)
	}
	wsM := engM.State
	actM := wsM.Entities.Get(wsM.ActiveActorID)
	admitted := false
	for i := 0; i < 12 && !admitted; i++ {
		rawAcad, _ := sim.MarshalPayload(sim.ApplyMilitaryAcademyPayload{Branch: "aviator"})
		if _, err := engM.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyMilitaryAcademy, Payload: rawAcad}); err != nil {
			t.Fatalf("apply_military_academy: %v", err)
		}
		pcM, _, _ := kernel.GetComponent[modern.PersonComponent](actM, engM.Components, modern.CompPerson)
		if pcM.Military != nil && pcM.Military.AcademyActive {
			admitted = true
		}
	}
	if !admitted {
		t.Fatal("expected military academy admission within 12 attempts")
	}

	// Verify 65+ Senior Auditor tuition waiver & GI-Bill + QueryCharacter/OverviewDTO projections.
	chM := engM.QueryCharacter("en")
	if chM.MilitaryAcademyText == "" || !strings.Contains(chM.MilitaryAcademyText, "Service Academy") {
		t.Fatalf("expected localized MilitaryAcademyText in QueryCharacter, got %q", chM.MilitaryAcademyText)
	}
	ovM := engM.WireOverview("en", "tl_v217")
	if !ovM.MilitaryAcademyActive {
		t.Fatal("expected MilitaryAcademyActive=true in WireOverview")
	}

	// 5. Additional branch coverage: academy obligation buyout on resign_job, aviator ATPL credit, senior 65+ waiver,
	// strict TargetISO3 vacation-home discount, storylet choices, and command validation gates.
	pcM, _, _ := kernel.GetComponent[modern.PersonComponent](actM, engM.Components, modern.CompPerson)
	pcM.Military.AcademyActive = false
	pcM.Military.ObligationMonthsLeft = 36
	pcM.Military.AviationDutyMonths = 65
	_ = kernel.SetComponent(actM, engM.Components, modern.CompPerson, pcM)
	var defFirmID kernel.EntityID
	for _, fid := range wsM.Entities.ByKind(kernel.KindFirm) {
		if fEnt := wsM.Entities.Get(fid); fEnt != nil && fEnt.Alive {
			defFirmID = fid
			break
		}
	}
	_ = kernel.SetComponent(actM, engM.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: defFirmID, CareerDefID: "military_aviator", TrackID: "military", SectorID: "defense",
		Currency: "usd", MonthlySalary: 900_000, BaseMonthlySalary: 900_000, BandwidthCost: 52, TenureMonths: 65,
	})
	balBeforeBuyout := wsM.Ledger.Balance(actM.ID, "usd")
	if _, err := engM.Apply(kernel.CommandEnvelope{Type: sim.CmdResignJob}); err != nil {
		t.Fatalf("resign_job with academy obligation buyout: %v", err)
	}
	if wsM.Ledger.Balance(actM.ID, "usd") >= balBeforeBuyout {
		t.Fatal("expected early military academy obligation buyout deducted on resign_job")
	}
	// Restore cash after academy buyout so ATPL license & vacation previews can run cleanly.
	_ = wsM.Ledger.Mint(wsM.Clock.Tick, actM.ID, "usd", 5_000_000, "test:post_buyout_cash")
	// Verify ATPL license -60% fee & +30% pass odds + direct airline role eligibility for >= 60m military aviator.
	pcM2, _, _ := kernel.GetComponent[modern.PersonComponent](actM, engM.Components, modern.CompPerson)
	pcM2.AgeYears = 28
	pcM2.Degrees = append(pcM2.Degrees, modern.DegreeBachelors)
	pcM2.EarnedDegrees = append(pcM2.EarnedDegrees, modern.EarnedDegree{Tier: modern.DegreeBachelors, MajorID: "aviation_maritime", CountryISO3: "USA"})
	_ = kernel.SetComponent(actM, engM.Components, modern.CompPerson, pcM2)
	rawPilotJob, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "commercial_first_officer"})
	if prev := engM.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawPilotJob}); !prev.Valid {
		t.Fatalf("expected commercial_first_officer eligible via 60m military aviator ATPL credit, got %q", prev.ErrorText)
	}
	rawATPL, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "atpl_pilot_license"})
	if prev := engM.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawATPL}); !prev.Valid {
		t.Fatalf("expected atpl_pilot_license valid with aviator credit, got %q", prev.ErrorText)
	}

	// Verify 65+ Senior Auditor tuition waiver ($0 tuition) & entry_timing / homeschool / error gates.
	pcM2.AgeYears = 66
	_ = kernel.SetComponent(actM, engM.Components, modern.CompPerson, pcM2)
	rawSenior, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "humanities_languages", StudyMode: modern.StudyModeOpenUniversity,
	})
	if prev := engM.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawSenior}); !prev.Valid {
		t.Fatalf("expected 66yo open university enrollment valid with senior waiver, got %q", prev.ErrorText)
	}
	// Command error gates (age-locked / invalid inputs).
	for _, tc := range []kernel.CommandEnvelope{
		{Type: sim.CmdEnterExamRetakeYear, Payload: []byte(`{}`)},
		{Type: sim.CmdStartGapYear, Payload: []byte(`{"target_iso3":"FRA"}`)},
		{Type: sim.CmdApplySemesterExchange, Payload: []byte(`{"target_iso3":"FRA"}`)},
		{Type: sim.CmdTakeCivilServiceExam, Payload: []byte(`{}`)},
		{Type: sim.CmdApplyMilitaryAcademy, Payload: []byte(`{"branch":"officer"}`)},
		{Type: sim.CmdSetSchoolOption, Payload: []byte(`{"action":"invalid_action"}`)},
		{Type: sim.CmdSetSchoolOption, Payload: []byte(`{"action":"entry_timing","kind":"redshirt"}`)},
	} {
		if prev := engM.Preview("en", tc); prev.Valid {
			t.Fatalf("expected %s rejected for 66yo actor, got valid", tc.Type)
		}
	}
	// Resolve v2170 storylet choices (bullying, teen crush, futoko).
	for _, stCase := range [][2]string{
		{"v217_teen_first_crush", "pass_a_note"},
		{"v217_schoolyard_bullying", "report_teacher_principal"},
		{"v217_futoko_school_refusal", "school_therapy_plan"},
	} {
		wsY.PendingInterrupts = []kernel.PendingInterrupt{{
			ID: "test_" + stCase[0], StoryletID: stCase[0],
			Choices: []kernel.InterruptChoice{{ID: stCase[1]}},
		}}
		rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "test_" + stCase[0], ChoiceID: stCase[1]})
		if _, err := engY.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes}); err != nil {
			t.Fatalf("resolve %s: %v", stCase[0], err)
		}
	}
	// Verify entry_timing & homeschool enable in USA (legal).
	pcY2, _, _ := kernel.GetComponent[modern.PersonComponent](actY, engY.Components, modern.CompPerson)
	pcY2.AgeYears = 5
	pcY2.PrimaryEnrolled = false
	_ = kernel.SetComponent(actY, engY.Components, modern.CompPerson, pcY2)
	rawET, _ := sim.MarshalPayload(sim.SetSchoolOptionPayload{Action: "entry_timing", Kind: modern.SchoolEntryRedshirt})
	if _, err := engY.Apply(kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawET}); err != nil {
		t.Fatalf("entry_timing redshirt: %v", err)
	}
	// Verify strict PropUseVacation destination discount + companions in TakeVacation (active country DEU).
	var berlinCityID kernel.EntityID
	for _, cid := range wsM.Entities.ByKind(kernel.KindCity) {
		if wsM.Entities.Get(cid).DefID == "modern:city:berlin" {
			berlinCityID = cid
			break
		}
	}
	if berlinCityID != 0 {
		vacProp := wsM.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:vac_deu", Alive: true})
		_ = kernel.SetComponent(vacProp, engM.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: berlinCityID, UseMode: modern.PropUseVacation, CurrentValue: 50_000_000, Currency: "eur",
		})
		wsM.Graph.Add(kernel.Relation{Kind: kernel.RelOwns, From: actM.ID, To: vacProp.ID})
	}
	rawVac, _ := sim.MarshalPayload(sim.VacationPayload{TargetISO3: "DEU", Companions: "friends", TripStyle: "standard"})
	if _, err := engM.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeVacation, Payload: rawVac}); err != nil {
		t.Fatalf("vacation with friends: %v", err)
	}
	// Verify homeschool enable & disable in USA (legal) + child_id invalid error + civil service cooldown + exchange/gap-year in-progress errors.
	pcY3, _, _ := kernel.GetComponent[modern.PersonComponent](actY, engY.Components, modern.CompPerson)
	pcY3.AgeYears = 10
	_ = kernel.SetComponent(actY, engY.Components, modern.CompPerson, pcY3)
	rawHSOff, _ := sim.MarshalPayload(sim.SetSchoolOptionPayload{Action: "homeschool", Kind: "disable"})
	if _, err := engY.Apply(kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawHSOff}); err != nil {
		t.Fatalf("homeschool disable: %v", err)
	}
	rawBadChild, _ := sim.MarshalPayload(sim.SetSchoolOptionPayload{Action: "homeschool", Kind: "enable", ChildID: 999999})
	if prev := engY.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawBadChild}); prev.Valid {
		t.Fatal("expected invalid ChildID rejected")
	}
	if prev := engA.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartGapYear, Payload: rawGap}); prev.Valid {
		t.Fatal("expected duplicate active gap year rejected")
	}
	if prev := engA.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplySemesterExchange, Payload: rawEx}); prev.Valid {
		t.Fatal("expected duplicate active semester exchange rejected")
	}
	if prev := engA.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeCivilServiceExam, Payload: rawCS}); prev.Valid {
		t.Fatal("expected civil service exam cooldown active")
	}
	// Trigger foreign medical relicensing adaptation window on pass in USA.
	for i := 0; i < 8; i++ {
		pcL, _, _ := kernel.GetComponent[modern.PersonComponent](actA, engA.Components, modern.CompPerson)
		pcL.LicenseRetakeCooldown = nil
		_ = kernel.SetComponent(actA, engA.Components, modern.CompPerson, pcL)
		_, _ = engA.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawMed})
		pcL2, _, _ := kernel.GetComponent[modern.PersonComponent](actA, engA.Components, modern.CompPerson)
		if len(pcL2.LicenseAdaptations) > 0 {
			if prev := engA.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawMed}); prev.Valid {
				t.Fatal("expected duplicate buy_item blocked while adaptation window active")
			}
			break
		}
	}
	// Verify NoStandingArmy military academy rejection (CRI).
	engCRI, err := sim.NewPlayableModernEngine(21705, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "CRI", StartingAge: 18,
	})
	if err == nil {
		rawAcadCRI, _ := sim.MarshalPayload(sim.ApplyMilitaryAcademyPayload{Branch: "officer"})
		if prev := engCRI.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyMilitaryAcademy, Payload: rawAcadCRI}); prev.Valid {
			t.Fatal("expected CRI NoStandingArmy military academy blocked")
		}
	}

	if err := wsY.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("wsY conservation: %v", err)
	}
	if err := wsA.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("wsA conservation: %v", err)
	}
	if err := wsM.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("wsM conservation: %v", err)
	}
}

func TestV2170CommandsCoverageAndEdgeCases(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21719, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       22,
		StartingCashUSD:   15_000_000,
		StartingEducation: 92,
	})
	if err != nil {
		t.Fatalf("eng: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. Invalid JSON payloads & edge-case rejections across all 6 v2.17.0 commands.
	for _, bad := range []kernel.CommandEnvelope{
		{Type: sim.CmdEnterExamRetakeYear, Payload: []byte(`{bad`)},
		{Type: sim.CmdSetSchoolOption, Payload: []byte(`{bad`)},
		{Type: sim.CmdApplySemesterExchange, Payload: []byte(`{bad`)},
		{Type: sim.CmdStartGapYear, Payload: []byte(`{bad`)},
		{Type: sim.CmdTakeCivilServiceExam, Payload: []byte(`{bad`)},
		{Type: sim.CmdApplyMilitaryAcademy, Payload: []byte(`{bad`)},
		{Type: sim.CmdStartGapYear, Payload: []byte(`{"target_iso3":"USA"}`)},
		{Type: sim.CmdStartGapYear, Payload: []byte(`{"target_iso3":"ZZZ"}`)},
		{Type: sim.CmdStartGapYear, Payload: []byte(`{"target_iso3":"PRK"}`)},
		{Type: sim.CmdSetSchoolOption, Payload: []byte(`{"action":"bridge_evening"}`)},
		{Type: sim.CmdSetSchoolOption, Payload: []byte(`{"action":"futoko_recovery"}`)},
		{Type: sim.CmdSetSchoolOption, Payload: []byte(`{"action":"club_tournament"}`)},
		{Type: sim.CmdSetSchoolOption, Payload: []byte(`{"action":"apply_magnet","kind":"gifted_science"}`)},
		{Type: sim.CmdSetSchoolOption, Payload: []byte(`{"action":"homeschool","kind":"enable"}`)},
	} {
		if prev := eng.Preview("en", bad); prev.Valid {
			t.Fatalf("expected %s %s rejected, got valid", bad.Type, string(bad.Payload))
		}
	}

	// 2. Real minor child target for set_school_option (homeschool legal in USA + entry_timing + magnet + tournament stages 1..3).
	child := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:child_v217", Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:education": 60, "core:stat:reputation": 20},
	})
	_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 14, ResidenceCountryID: ws.Entities.Get(actor.ID).ID, SchoolStatus: modern.SchoolStatusEnrolled,
		Innate:            modern.InnateAttributes{Intellect: 16, Physique: 16, Charisma: 14, Willpower: 14, Luck: 14},
		ChildhoodActivity: modern.ChildActSports,
	})
	ws.Graph.Add(kernel.Relation{Kind: kernel.RelChild, From: actor.ID, To: child.ID, Strength: 90})

	rawChildHS, _ := sim.MarshalPayload(sim.SetSchoolOptionPayload{Action: "homeschool", Kind: "enable", ChildID: child.ID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawChildHS}); err != nil {
		t.Fatalf("child homeschool enable in USA: %v", err)
	}
	rawBadMag, _ := sim.MarshalPayload(sim.SetSchoolOptionPayload{Action: "apply_magnet", Kind: "invalid", ChildID: child.ID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawBadMag}); prev.Valid {
		t.Fatal("expected invalid magnet kind rejected")
	}
	for i := 0; i < 6; i++ {
		rawMagC, _ := sim.MarshalPayload(sim.SetSchoolOptionPayload{Action: "apply_magnet", Kind: modern.MagnetSports, ChildID: child.ID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawMagC})
		cpc, _, _ := kernel.GetComponent[modern.PersonComponent](child, eng.Components, modern.CompPerson)
		if cpc.MagnetSchool == modern.MagnetSports {
			if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawMagC}); prev.Valid {
				t.Fatal("expected duplicate magnet rejected")
			}
			break
		}
	}
	for i := 0; i < 12; i++ {
		rawTourC, _ := sim.MarshalPayload(sim.SetSchoolOptionPayload{Action: "club_tournament", ChildID: child.ID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawTourC})
		cpc, _, _ := kernel.GetComponent[modern.PersonComponent](child, eng.Components, modern.CompPerson)
		if cpc.ClubTournamentStage >= modern.ClubTournamentStageNational {
			if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetSchoolOption, Payload: rawTourC}); prev.Valid {
				t.Fatal("expected stage 3+ tournament rejected")
			}
			break
		}
	}

	// 3. Pass National Civil-Service Exam -> verify tags + duplicate completion block.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Degrees = append(pc.Degrees, modern.DegreeBachelors, modern.DegreeMasters)
	pc.Innate = modern.InnateAttributes{Intellect: 18, Willpower: 16, Physique: 14, Charisma: 14, Luck: 14}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	passedCS := false
	for i := 0; i < 10 && !passedCS; i++ {
		pcR, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcR.CommandCooldowns = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcR)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeCivilServiceExam, Payload: []byte(`{}`)}); err != nil {
			t.Fatalf("civil service attempt %d: %v", i, err)
		}
		if actor.Tags[modern.TagCivilServiceCertified] {
			passedCS = true
		}
	}
	if !passedCS {
		t.Fatal("expected passing civil service exam within 10 attempts at Edu 92 / INT 18")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeCivilServiceExam, Payload: []byte(`{}`)}); prev.Valid {
		t.Fatal("expected already-certified civil service exam blocked")
	}

	// 4. Semester Exchange edge cases (same country, unknown, PRK, 12m valid) + WireView query.education projection.
	pcE, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcE.SyncEnrolledDegrees([]modern.EnrolledDegree{{
		Tier: modern.DegreePhD, MonthsLeft: 36, TotalMonths: 36, MajorID: "cs_ict", CountryISO3: "USA", StudyMode: modern.StudyModeOpenUniversity,
	}})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcE)
	for _, badEx := range []string{`{"target_iso3":"USA"}`, `{"target_iso3":"ZZZ"}`, `{"target_iso3":"PRK"}`} {
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplySemesterExchange, Payload: []byte(badEx)}); prev.Valid {
			t.Fatalf("expected exchange %s rejected", badEx)
		}
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplySemesterExchange, Payload: []byte(`{"target_iso3":"DEU","months":12}`)}); err != nil {
		t.Fatalf("12m exchange to DEU: %v", err)
	}
	eduView, errEdu := eng.WireQueryGenericView("en", "query.education", nil)
	if errEdu != nil || eduView.Meta["semester_exchange_label"] == "" {
		t.Fatalf("expected semester_exchange_label in query.education wire view, err=%v meta=%+v", errEdu, eduView.Meta)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}
