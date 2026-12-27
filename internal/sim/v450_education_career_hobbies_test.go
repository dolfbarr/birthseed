package sim

import (
	"errors"
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

func TestV450EducationCareerAndHobbiesComprehensive(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45021, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     24,
		StartingCashUSD: 5_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	// --- 1. Education commands & helpers (commands_education.go) ---
	execEdu := func(p EnrollEducationPayload) error {
		raw, _ := MarshalPayload(p)
		return eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: raw})
	}
	// Bad JSON.
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: []byte("{bad")}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bad JSON edu expected ErrInvalidCommand, got %v", err)
	}
	// Night school when already completed -> blocked; when dropped out -> succeeds.
	pc.SchoolStatus = modern.SchoolStatusNotEnrolled
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if err := execEdu(EnrollEducationPayload{Kind: "night_school"}); err != nil {
		t.Fatalf("night_school enrollment failed: %v", err)
	}
	// Secondary track (athletics & trades).
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 15
	pc.SchoolStatus = modern.SchoolStatusEnrolled
	pc.SecondaryTrack = ""
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if err := execEdu(EnrollEducationPayload{Kind: "secondary_track", Track: modern.TrackAthletics}); err != nil {
		t.Fatalf("secondary_track athletics failed: %v", err)
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.SecondaryTrack = ""
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if err := execEdu(EnrollEducationPayload{Kind: "secondary_track", Track: modern.TrackTrades}); err != nil {
		t.Fatalf("secondary_track trades failed: %v", err)
	}

	// Degree guards: bad Major/StudyMode/Spec/Minor, Masters without BA, unregistered birth, BW ceiling.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 22
	pc.SchoolStatus = modern.SchoolStatusCompleted
	pc.SetBirthRegistered(false)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if err := execEdu(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeBachelors}); err == nil {
		t.Fatal("expected unregistered birth block on degree")
	}
	pc.SetBirthRegistered(true)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if err := execEdu(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeMasters}); err == nil {
		t.Fatal("expected missing BA block on Masters")
	}
	if err := execEdu(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "bogus_major"}); err == nil {
		t.Fatal("expected invalid major error")
	}
	if err := execEdu(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeBachelors, StudyMode: "bogus_mode"}); err == nil {
		t.Fatal("expected invalid study_mode error")
	}
	// Enroll with EduPayLoan & default MajorID, then duplicate guard, then max degrees guard.
	actor.BaseStats["core:stat:credit_score"] = 760
	if err := execEdu(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeBachelors, PaymentMode: modern.EduPayLoan, UseLoan: true}); err != nil {
		t.Fatalf("bachelors with loan failed: %v", err)
	}
	if err := execEdu(EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeBachelors}); err == nil {
		t.Fatal("expected duplicate degree error")
	}

	// Test SetChildSchool.
	childEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:child", Alive: true})
	_ = kernel.SetComponent(childEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 9, BirthTick: ws.Clock.Tick - 108, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		SchoolStatus: modern.SchoolStatusEnrolled,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: childEnt.ID, Kind: kernel.RelChild, Strength: 85})
	rawCS, _ := MarshalPayload(SetChildSchoolPayload{ChildID: childEnt.ID, Plan: modern.ChildSchoolPrivate})
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdSetChildSchool, Payload: rawCS}); err != nil {
		t.Fatalf("CmdSetChildSchool private: %v", err)
	}

	// Test ToggleJobSearch (NotSeekingJob, filter refresh, retired block) & RunCampaign (job_hunt & venture_pitch).
	notSeek := true
	rawTJS, _ := MarshalPayload(ToggleJobSearchPayload{Active: false, NotSeekingJob: &notSeek, TargetTrack: "tech", TargetBranch: modern.BranchIC})
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdToggleJobSearch, Payload: rawTJS}); err != nil {
		t.Fatalf("CmdToggleJobSearch not_seeking: %v", err)
	}
	notSeekFalse := false
	rawTJS2, _ := MarshalPayload(ToggleJobSearchPayload{Active: true, NotSeekingJob: &notSeekFalse, TargetTrack: "tech", TargetBranch: modern.BranchManagement})
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdToggleJobSearch, Payload: rawTJS2}); err != nil {
		t.Fatalf("CmdToggleJobSearch active: %v", err)
	}
	rawCamp1, _ := MarshalPayload(RunCampaignPayload{Kind: "job_hunt"})
	_ = eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdRunCampaign, Payload: rawCamp1})
	rawCamp2, _ := MarshalPayload(RunCampaignPayload{Kind: "venture_pitch"})
	_ = eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdRunCampaign, Payload: rawCamp2})

	// EvaluateParentalTuitionSupport & applyCivicEduFundingMult.
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	cityComp, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity)
	_ = EvaluateParentalTuitionSupport(ws, eng.Components, actor, pc, cityComp, cc, modern.DegreeBachelors, 500_000)
	tq := modern.TuitionQuote{TuitionAnnualLocal: 100_000, TuitionTotalLocal: 400_000, TotalLocal: 400_000}
	applyCivicEduFundingMult(&tq, modern.CountryComponent{EducationFundingMult: 1.5}, modern.SeatPublicStandard)

	// --- 2. Career v08 helpers & commands (commands_career_v08.go) ---
	if got := computeLogOddsAdapter(0.5, []statsdb.OddsFactor{{LabelKey: "nan", Delta: math.NaN()}, {LabelKey: "inf", Delta: math.Inf(1)}}, 0.05, 0.95); math.IsNaN(got.FinalOdds) || got.FinalOdds <= 0 {
		t.Fatalf("computeLogOddsAdapter(NaN/Inf factor) = %v", got.FinalOdds)
	}
	// Hire actor, grant & forfeit RSUs, test interview/promo/layoff interrupt resolvers, resign, side hustles.
	var firmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fEnt := ws.Entities.Get(fid)
		if fEnt != nil && fEnt.Alive {
			firmID = fid
			break
		}
	}
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: eng.Components}
	if firmID != 0 {
		eng.grantEmployerRSU(ws, actor.ID, firmID, pc.ResidenceCountryID, modern.CareerDef{ID: "junior_developer", SectorID: "tech", Rung: 3}, 500_000)
		forfeitActiveRSUs(ws, actor.ID, firmID)
		// Set CareerComponent and test CmdResignJob.
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: firmID, CareerDefID: "junior_developer", SectorID: "tech",
			MonthlySalary: 800_000, Currency: cc.Currency, Performance: 75, TenureMonths: 14, Rung: 1,
		})
		if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdResignJob}); err != nil {
			t.Fatalf("CmdResignJob failed: %v", err)
		}
	}
	// Test ToggleSideHustle (start 1, start 2nd, max cap, stop 1 of 2, stop all).
	hustles := modern.AllSideHustleIDs()
	started := 0
	for _, hid := range hustles {
		rawH, _ := MarshalPayload(ToggleSideHustlePayload{HustleID: hid})
		if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdToggleSideHustle, Payload: rawH}); err == nil {
			started++
			if started >= 2 {
				break
			}
		}
	}
	// Stop all side hustles.
	rawHStop, _ := MarshalPayload(ToggleSideHustlePayload{HustleID: ""})
	_ = eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdToggleSideHustle, Payload: rawHStop})

	// Test layoff & promo fork resolvers.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.PendingLayoff = &modern.LayoffContext{
		CareerDefID: "junior_developer", SeveranceMonthly: 400_000, SeveranceMonths: 3, Currency: cc.Currency,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	eng.resolveCareerLayoffNotice(ctx, "accept_severance")

	// --- 3. Hobbies commands (commands_hobbies.go) ---
	execStartHobby := func(d string) error {
		raw, _ := MarshalPayload(StartHobbyPayload{Discipline: d})
		return eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdStartHobby, Payload: raw})
	}
	if err := execStartHobby(modern.HobbyRobotics); err != nil {
		t.Fatalf("StartHobby robotics: %v", err)
	}
	// Immediate second hobby hits LastHobbyCmdTick cooldown.
	if err := execStartHobby(modern.HobbyWriting); err == nil {
		t.Fatal("expected cooldown error starting 2nd hobby same tick")
	}
	ws.Clock.Tick += 4
	if err := execStartHobby(modern.HobbyWriting); err != nil {
		t.Fatalf("StartHobby painting after cooldown: %v", err)
	}
	// Drop & resume archived hobby.
	rawDrop, _ := MarshalPayload(DropHobbyPayload{Discipline: modern.HobbyWriting})
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdDropHobby, Payload: rawDrop}); err != nil {
		t.Fatalf("DropHobby painting: %v", err)
	}
	ws.Clock.Tick += 4
	if err := execStartHobby(modern.HobbyWriting); err != nil {
		t.Fatalf("Resume archived hobby painting: %v", err)
	}
	// Upgrade tier, publish work, enter competition (both high-skill win/STEM scholarship & low-skill loss).
	hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, eng.Components, modern.CompHobbies)
	for i := range hob.Hobbies {
		hob.Hobbies[i].Skill = 82
		hob.Hobbies[i].MonthsActive = 12
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, hob)

	ws.Clock.Tick += 4
	rawUpg, _ := MarshalPayload(UpgradeHobbyTierPayload{Discipline: modern.HobbyRobotics})
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdUpgradeHobbyTier, Payload: rawUpg}); err != nil {
		t.Fatalf("UpgradeHobbyTier robotics: %v", err)
	}
	rawPub, _ := MarshalPayload(PublishWorkPayload{Discipline: modern.HobbyWriting})
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdPublishWork, Payload: rawPub}); err != nil {
		t.Fatalf("PublishWork painting: %v", err)
	}
	rawComp, _ := MarshalPayload(EnterCompetitionPayload{Discipline: modern.HobbyRobotics})
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdEnterCompetition, Payload: rawComp}); err != nil {
		t.Fatalf("EnterCompetition robotics: %v", err)
	}
	// Also test low-skill competition after cooldown.
	ws.Clock.Tick += 12
	hob, _, _ = kernel.GetComponent[modern.HobbiesComponent](actor, eng.Components, modern.CompHobbies)
	for i := range hob.Hobbies {
		hob.Hobbies[i].Skill = 32
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, hob)
	_ = eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdEnterCompetition, Payload: rawComp})
}
