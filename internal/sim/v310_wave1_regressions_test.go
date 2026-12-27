package sim_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV310PT49AppealWrongfulConvictionRejectsForgedID(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(31049, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 28,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	cashBefore := ws.Ledger.Balance(actorID, "usd")

	for _, forged := range []string{"forged_id", "wc_forged_999", ""} {
		raw, _ := sim.MarshalPayload(sim.AppealWrongfulConvictionPayload{ConvictionID: forged})
		prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAppealWrongfulConviction, Payload: raw})
		if prev.Valid {
			t.Fatalf("PT-49 exploit: forged conviction_id %q was accepted as valid!", forged)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAppealWrongfulConviction, Payload: raw}); err == nil {
			t.Fatalf("PT-49 exploit: Apply succeeded for forged conviction_id %q!", forged)
		}
	}
	if cashAfter := ws.Ledger.Balance(actorID, "usd"); cashAfter != cashBefore {
		t.Fatalf("PT-49: treasury payout leaked to innocent actor: before=%d after=%d", cashBefore, cashAfter)
	}
}

func TestV310PT50Age0NewbornCatalogZeroAdultCommandsAndZeroStderrSpam(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(31050, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 0,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	// Capture os.Stderr during WireCommandCatalogLocalized to assert zero [birthseed:error_contract:raw] spam.
	origStderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stderr = w
	cat := eng.WireCommandCatalogLocalized("en")
	_ = w.Close()
	os.Stderr = origStderr
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(r)
	_ = r.Close()

	if strings.Contains(buf.String(), "[birthseed:error_contract:raw]") {
		t.Fatalf("PT-50: commands.catalog emitted [birthseed:error_contract:raw] stderr spam:\n%s", buf.String())
	}

	adultSample := map[string]bool{
		sim.CmdBribeOfficial:         true,
		sim.CmdDeclareCandidacy:      true,
		sim.CmdTakeCompanyPublic:     true,
		sim.CmdEnterStreetRace:       true,
		sim.CmdManageSyndicateRacket: true,
		sim.CmdSetContraception:      true,
		sim.CmdApplyJob:              true,
		sim.CmdCommitOffense:         true,
		sim.CmdRegisterBirth:         true,
	}
	for _, c := range cat.Commands {
		if adultSample[c.Type] && c.Available {
			t.Fatalf("PT-50: adult command %q marked available=true for Age-0 newborn", c.Type)
		}
	}

	// PT-58: Verify complete enum lists emitted in commands.catalog.
	wantEnums := map[string]string{
		sim.CmdCommitOffense:         "offense_id",
		sim.CmdApplyWelfare:          "program",
		sim.CmdStartCreativeProject:  "medium",
		sim.CmdStartPrototype:        "domain",
		sim.CmdTakeLifeVow:           "vow_id",
		sim.CmdJoinSyndicate:         "archetype",
		sim.CmdManageSyndicateRacket: "racket_id",
	}
	byType := make(map[string]wire.CommandSchemaDTO, len(cat.Commands))
	for _, c := range cat.Commands {
		byType[c.Type] = c
	}
	for cmd, fld := range wantEnums {
		schema, ok := byType[cmd]
		if !ok {
			t.Fatalf("PT-58: command %q missing from catalog", cmd)
		}
		found := false
		for _, f := range schema.Fields {
			if f.Name == fld {
				found = true
				if len(f.Enum) == 0 {
					t.Fatalf("PT-58: command %q field %q emitted empty enum list", cmd, fld)
				}
			}
		}
		if !found {
			t.Fatalf("PT-58: command %q missing field %q", cmd, fld)
		}
	}
}

func TestV310PT52CrimeBotchedAndArrestedMutuallyExclusive(t *testing.T) {
	t.Parallel()
	for seed := uint64(310520); seed < 310545; seed++ {
		eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 24,
		})
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		raw, _ := sim.MarshalPayload(sim.CommitOffensePayload{OffenseID: modern.OffenseStreetRobbery})
		before := len(eng.State.Chronicle)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: raw}); err != nil {
			continue
		}
		var sawBotched, sawArrested bool
		for _, ce := range eng.State.Chronicle[before:] {
			if ce.Text.Key == "modern.chron.crime_botched" {
				sawBotched = true
			}
			if ce.Text.Key == "modern.chron.crime_arrested" {
				sawArrested = true
			}
		}
		if sawBotched && sawArrested {
			t.Fatalf("PT-52: seed %d logged contradictory crime_botched AND crime_arrested on the same tick", seed)
		}
	}
}

func TestV310PT54IrregularCrossingResetsParentsHousing(t *testing.T) {
	t.Parallel()
	var succeeded bool
	for seed := uint64(310540); seed < 310590; seed++ {
		eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "MEX", StartingAge: 22,
		})
		if err != nil {
			continue
		}
		_, _ = eng.PromoteCountryToActive("USA")
		actor := eng.State.Entities.Get(eng.State.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.HousingMode = modern.HousingParents
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		raw, _ := sim.MarshalPayload(sim.AttemptIrregularCrossingPayload{TargetISO3: "USA"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAttemptIrregularCrossing, Payload: raw}); err != nil {
			continue
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcAfter.IrregularEntryISO3 == "USA" {
			succeeded = true
			if pcAfter.HousingMode == modern.HousingParents {
				t.Fatalf("PT-54: irregular crossing to USA left housing_mode=%q", pcAfter.HousingMode)
			}
			break
		}
	}
	if !succeeded {
		t.Fatal("PT-54: expected at least one successful irregular crossing across seeds")
	}
}

func TestV310PT55ClinicalMedicalDebtAndHighRoLWrongfulConvictionTail(t *testing.T) {
	t.Parallel()
	// Verify continuous non-zero wrongful conviction tail for high-RuleOfLaw countries (USA = 82..90).
	if h := modern.WrongfulConvictionMonthlyHazard(85, false, false); h <= 0 {
		t.Fatalf("PT-55: expected positive wrongful conviction hazard for RuleOfLaw=85, got %v", h)
	}
	if h := modern.WrongfulConvictionMonthlyHazard(75, true, true); h <= 0 {
		t.Fatalf("PT-55: expected positive wrongful conviction hazard for RuleOfLaw=75, got %v", h)
	}

	// Verify unpaid clinical bills accrue into medical_collections debt rather than silently skipping.
	eng, err := sim.NewPlayableModernEngine(31055, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 45, StartingCashUSD: 0,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	// Drain all cash to 0 cleanly via household pool transfer so conservation holds.
	var hhID kernel.EntityID
	if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson); ok {
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); okC {
				hhID = cc.HouseholdPoolID
			}
		}
	}
	if bal := ws.Ledger.Balance(actor.ID, "usd"); bal > 0 && hhID != 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, hhID, "usd", bal, "test:drain", false)
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Oncology = &modern.OncologyState{Active: true, Stage: "stage_2", Site: "lung"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}
	var medArrears kernel.Amount
	for _, c := range ws.Contracts.OutflowsForPayer(actor.ID) {
		if c.Kind == "medical_collections" && c.ArrearsAmount > 0 {
			medArrears += c.ArrearsAmount
		}
	}
	if medArrears <= 0 {
		t.Fatalf("PT-55: expected unpaid oncology treatment to accrue medical_collections arrears, got 0")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("PT-55: ledger conservation violated: %v", err)
	}
	// Verify QueryLoans surfaces medical_collections debt so Общий долг reconciles (PT-19).
	loans := eng.QueryLoans("en")
	foundMedLoan := false
	for _, ln := range loans {
		if ln.LoanKind == "arrears_medical_collections" && ln.RemainingPrincipal == medArrears {
			foundMedLoan = true
		}
	}
	if !foundMedLoan {
		t.Fatalf("PT-19/PT-55: expected medical_collections debt surfaced in QueryLoans, got %+v", loans)
	}
}

func TestV310PT56SmoothTropicalSubtropicalTemperatureModel(t *testing.T) {
	t.Parallel()
	// Verify Muscat (OMN), Mumbai (IND), Dosso (NER), and Reykjavik (ISL) January temperatures.
	cases := []struct {
		iso     string
		cityDef string
		minJanC int
		maxJanC int
	}{
		{"OMN", "world:city:omn_muscat", 17, 26},
		{"IND", "world:city:ind_mumbai", 19, 27},
		{"NER", "world:city:ner_dosso", 21, 29},
		{"RUS", "modern:city:moscow", -12, 2},
	}
	for _, tc := range cases {
		eng, err := sim.NewPlayableModernEngine(31056, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: tc.iso, CityDefID: tc.cityDef, StartingAge: 25,
		})
		if err != nil {
			// Fallback to country default city if exact cityDef not present.
			eng, err = sim.NewPlayableModernEngine(31056, kernel.CadenceMonthly, sim.LaunchOptions{
				Mode: modern.LaunchModeCustomBirth, CountryISO3: tc.iso, StartingAge: 25,
			})
			if err != nil {
				t.Fatalf("%s: %v", tc.iso, err)
			}
		}
		eng.State.Clock.Tick = 0 // January
		w := eng.QuerySeasonalWeather("en")
		if w.TempC < tc.minJanC || w.TempC > tc.maxJanC {
			t.Fatalf("PT-56: %s Jan TempC=%d (lat=%.1f season=%s), want [%d, %d]", tc.iso, w.TempC, w.Latitude, w.SeasonKey, tc.minJanC, tc.maxJanC)
		}
		if w.Latitude < 23.5 && w.Latitude > -23.5 && w.SeasonKey == "winter" {
			t.Fatalf("PT-56: tropical city %s (lat=%.1f) must not show Winter label", tc.iso, w.Latitude)
		}
	}
}

func TestV310PT57RegisterBirthAgeGateAndEarlyFIRERetire(t *testing.T) {
	t.Parallel()
	// 1. Age-0 newborn cannot self-file register_birth.
	eng0, err := sim.NewPlayableModernEngine(310570, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "SOM", StartingAge: 0,
	})
	if err != nil {
		t.Fatalf("SOM age-0: %v", err)
	}
	a0 := eng0.State.Entities.Get(eng0.State.ActiveActorID)
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](a0, eng0.Components, modern.CompPerson)
	pc0.SetBirthRegistered(false)
	_ = kernel.SetComponent(a0, eng0.Components, modern.CompPerson, pc0)
	rawReg, _ := sim.MarshalPayload(sim.RegisterBirthPayload{UseLegalAid: true})
	if prev := eng0.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRegisterBirth, Payload: rawReg}); prev.Valid {
		t.Fatal("PT-57: Age-0 newborn must not be able to self-file register_birth")
	}

	// 2. Age-40 financially independent actor CAN retire early via FIRE, while statutory state pension stays gated until pension age.
	engFIRE, err := sim.NewPlayableModernEngine(310571, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 40, StartingCashUSD: 300_000_000, // $3M USD
	})
	if err != nil {
		t.Fatalf("USA FIRE: %v", err)
	}
	ws := engFIRE.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engFIRE.Components, modern.CompPerson)
	pc.PensionContribMonthsByISO = map[string]int{"USA": 240}
	_ = kernel.SetComponent(actor, engFIRE.Components, modern.CompPerson, pc)

	prevRet := engFIRE.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRetire})
	if !prevRet.Valid {
		t.Fatalf("PT-57: expected FIRE-eligible age-40 actor ($3M NW) to be able to retire, got %+v", prevRet)
	}
	if _, err := engFIRE.Apply(kernel.CommandEnvelope{Type: sim.CmdRetire}); err != nil {
		t.Fatalf("PT-57 FIRE retire apply: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engFIRE.Components, modern.CompPerson)
	if !pcAfter.Retired || pcAfter.PensionClaimAge < 55 {
		t.Fatalf("PT-57: expected Retired=true and PensionClaimAge>=55, got retired=%v claimAge=%d", pcAfter.Retired, pcAfter.PensionClaimAge)
	}
	// Tick once and verify state pension does NOT pay out at age 40!
	if _, err := engFIRE.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick after FIRE retire: %v", err)
	}
	pcTick, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engFIRE.Components, modern.CompPerson)
	if pcTick.StatePensionStarted {
		t.Fatal("PT-57: statutory state pension must not start paying out at age 40 for early FIRE retiree")
	}
}

func TestV310PT14PT53AutopilotChildhoodNoPauseInfantFocusAndUnderworldPreset(t *testing.T) {
	t.Parallel()
	// 1. Childhood / birthday / pet / grandchild storylets must NOT pause Autopilot!
	eng, err := sim.NewPlayableModernEngine(31014, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 4,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	en := true
	rawAuto, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{Enabled: &en})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: rawAuto}); err != nil {
		t.Fatalf("toggle autopilot: %v", err)
	}
	for _, falseSid := range []string{"child_curiosity", "v24_child_school_fair", "v216_twin_shared_birthday", "desire_adopt_pet", "v24_ret_grandchild_storytime"} {
		eng.State.PendingInterrupts = []kernel.PendingInterrupt{{
			ID: "false_" + falseSid, StoryletID: falseSid,
			Title:   kernel.NewTextRef("modern.story.burnout.title", nil),
			Choices: []kernel.InterruptChoice{{ID: "accept", Label: kernel.NewTextRef("modern.story.burnout.choice_rest", nil)}},
		}}
		res, aErr := eng.Advance(1)
		if aErr != nil {
			t.Fatalf("Advance(%s): %v", falseSid, aErr)
		}
		if res.PausedByMilestone {
			t.Fatalf("PT-14: autopilot falsely paused on %q (reason=%q)", falseSid, res.AutopilotPausedReasonKey)
		}
	}
	// Infant/toddler (age < 6) must remain on FocusRecover (never Work Hard / Study & Learn).
	if eng.State.Focus != kernel.FocusRecover {
		t.Fatalf("PT-53: age-4 toddler autopilot selected adult focus %q, want FocusRecover", eng.State.Focus)
	}

	// 2. medellin_underworld_kingpin launches with default AutopilotPresetUnderworld.
	engUW, err := sim.NewPlayableModernEngine(31053, kernel.CadenceMonthly, sim.LaunchOptions{
		ScenarioID: "medellin_underworld_kingpin",
	})
	if err != nil {
		t.Fatalf("underworld scenario: %v", err)
	}
	actorUW := engUW.State.Entities.Get(engUW.State.ActiveActorID)
	pcUW, _, _ := kernel.GetComponent[modern.PersonComponent](actorUW, engUW.Components, modern.CompPerson)
	if pcUW.Autopilot.Preset != modern.AutopilotPresetUnderworld {
		t.Fatalf("PT-53: medellin_underworld_kingpin preset=%q, want %q", pcUW.Autopilot.Preset, modern.AutopilotPresetUnderworld)
	}
}

func TestV310PT17PT26PT27PT28PT41PoliticsEducationAndJobBoard(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(31017, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "BGR", StartingAge: 19, StartingEducation: 75, StartingCashUSD: 2_000_000,
	})
	if err != nil {
		t.Fatalf("BGR engine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// PT-17: Voting outside active election window must be rejected, and private citizen omits approval.
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	cc.NextElectionTick = ws.Clock.Tick + 24
	_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, cc)
	cv := eng.QueryCivicOffice("en")
	if cv.CanVote {
		t.Fatal("PT-17: expected CanVote=false when NextElectionTick is 24 months away")
	}
	civicDTO, _ := eng.WireQueryGenericView("ru", "query.civic", nil)
	if _, hasApp := civicDTO.Meta["approval"]; hasApp {
		t.Fatalf("PT-17: expected approval omitted for private non-officeholder citizen, got %v", civicDTO.Meta["approval"])
	}

	// PT-26: DegreeProfessional must reject cs_ict faculty!
	rawProfCS, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeProfessional, MajorID: "cs_ict"})
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawProfCS}); prev.Valid {
		t.Fatal("PT-26: DegreeProfessional must not accept cs_ict faculty")
	}

	// PT-27: ActiveProcesses must localize degree/faculty/country (no raw "professional (cs_ict)" or "BGR").
	pc.EnrolledDegrees = []modern.EnrolledDegree{{
		Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "BGR", MonthsLeft: 36, TotalMonths: 48,
	}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	procs := eng.QueryActiveProcesses("ru")
	if len(procs) == 0 {
		t.Fatal("PT-27: expected active degree process")
	}
	if strings.Contains(procs[0].Title, "cs_ict") || procs[0].Subtitle == "BGR" {
		t.Fatalf("PT-27: raw unlocalized ActiveProcess leaked: title=%q subtitle=%q", procs[0].Title, procs[0].Subtitle)
	}

	// PT-28: Duplicate drivers_license must be deduplicated in query.credentials.
	rawDL, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawDL})
	credsDTO, _ := eng.WireQueryGenericView("ru", "query.credentials", nil)
	dlCount := 0
	for _, m := range credsDTO.Items {
		if m["def_id"] == "drivers_license" {
			dlCount++
		}
	}
	if dlCount > 1 {
		t.Fatalf("PT-28: drivers_license duplicated %d times in query.credentials", dlCount)
	}

	// PT-41: Job board hydrates dynamically & refreshes on monthly ticks while JobSearchActive == true.
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc2.JobSearchActive = true
	pc2.JobBoardDefIDs = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc2)
	chView := eng.QueryCharacter("en")
	if len(chView.Careers) == 0 {
		t.Fatal("PT-41: expected dynamic hydration of empty JobBoardDefIDs when JobSearchActive == true")
	}
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick job search: %v", err)
	}
	pc3, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pc3.JobBoardDefIDs) == 0 {
		t.Fatal("PT-41: expected monthly refresh to populate pc.JobBoardDefIDs while JobSearchActive == true")
	}
	firstBoard := append([]string(nil), pc3.JobBoardDefIDs...)

	// SA-67: Stopping job search clears stale JobBoardDefIDs; restarting generates a fresh, rotated listing.
	rawStop, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{Active: false})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: rawStop}); err != nil {
		t.Fatalf("SA-67 stop job search: %v", err)
	}
	pcStopped, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pcStopped.JobBoardDefIDs) != 0 {
		t.Fatalf("SA-67: expected JobBoardDefIDs cleared when stopping job search, got %v", pcStopped.JobBoardDefIDs)
	}
	rawStart, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{Active: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: rawStart}); err != nil {
		t.Fatalf("SA-67 restart job search: %v", err)
	}
	pcRestarted, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pcRestarted.JobBoardDefIDs) == 0 {
		t.Fatal("SA-67: expected fresh JobBoardDefIDs on restarting job search")
	}
	// Step another month while searching and verify at least one rotation across restarts/months when candidate pool > 6.
	resolveAllInterrupts(eng)
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("SA-67 StepOneTick: %v", err)
	}
	pcMonth2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	sameRestart := len(firstBoard) == len(pcRestarted.JobBoardDefIDs)
	for i := 0; sameRestart && i < len(firstBoard); i++ {
		if firstBoard[i] != pcRestarted.JobBoardDefIDs[i] {
			sameRestart = false
		}
	}
	sameMonth2 := len(pcRestarted.JobBoardDefIDs) == len(pcMonth2.JobBoardDefIDs)
	for i := 0; sameMonth2 && i < len(pcRestarted.JobBoardDefIDs); i++ {
		if pcRestarted.JobBoardDefIDs[i] != pcMonth2.JobBoardDefIDs[i] {
			sameMonth2 = false
		}
	}
	if sameRestart && sameMonth2 {
		t.Fatalf("SA-67: expected job board openings to rotate across restart or monthly refresh, stayed frozen at %v", firstBoard)
	}

	// SA-69: start_business with city_id=0 defaults to actor's ResidenceCityID (never failing with invalid city),
	// and below-minimum seed_capital returns structured ActionStatusNeedCash (never generic ErrInvalidCommand).
	lowSeedRaw, _ := sim.MarshalPayload(sim.StartBusinessPayload{CityID: 0, SectorID: "tech", SeedCapital: 100})
	lowPrev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: lowSeedRaw})
	if lowPrev.Valid {
		t.Fatal("SA-69: expected 100-minor-unit seed capital to be rejected")
	}
	if lowPrev.Status != wire.ActionStatusNeedCash {
		t.Fatalf("SA-69: expected ActionStatusNeedCash for low seed capital (not generic invalid params), got status=%q err=%q", lowPrev.Status, lowPrev.ErrorText)
	}
	okSeedRaw, _ := sim.MarshalPayload(sim.StartBusinessPayload{CityID: 0, SectorID: "tech", SeedCapital: 5_000_000})
	okPrev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: okSeedRaw})
	if strings.Contains(okPrev.ErrorText, "Некорректные") || strings.Contains(okPrev.ErrorText, "invalid city") {
		t.Fatalf("SA-69: start_business with city_id=0 must resolve ResidenceCityID cleanly, got status=%q err=%q", okPrev.Status, okPrev.ErrorText)
	}

	// SA-70: WireInterrupts populates AutopilotPauseReason when Autopilot is enabled and an interrupt matches a milestone guardrail.
	pcAP, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcAP.Autopilot.Enabled = true
	pcAP.Autopilot.Milestones = modern.MilestoneGuardrailsForMode(modern.MilestoneModeStandard)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAP)
	ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "sa70-layoff-intr",
		StoryletID: modern.StoryletCareerLayoffNotice,
		TargetID:   actor.ID,
		Title:      kernel.NewTextRef("modern.autopilot.pause.layoff", nil),
		Body:       kernel.NewTextRef("modern.autopilot.pause.layoff", nil),
	})
	wiredIntrs := eng.WireInterrupts("ru")
	var foundSA70 bool
	for _, wi := range wiredIntrs {
		if wi.ID == "sa70-layoff-intr" {
			foundSA70 = true
			if wi.AutopilotPauseReason == nil || wi.AutopilotPauseReason.Key != "modern.autopilot.pause.layoff" || wi.AutopilotPauseReason.Text == "" {
				t.Fatalf("SA-70: expected localized AutopilotPauseReason on layoff interrupt, got %+v", wi.AutopilotPauseReason)
			}
		}
	}
	if !foundSA70 {
		t.Fatal("SA-70: expected injected layoff interrupt in WireInterrupts")
	}

	// SA-73: Uncredentialed / low-reputation citizen cannot simply apply for Minister of Finance (Rung 4 Cabinet).
	ws.PendingInterrupts = nil
	actor.BaseStats["core:stat:reputation"] = 12
	pcCiv, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcCiv.AgeYears = 35
	pcCiv.EarnedDegrees = nil
	pcCiv.Degrees = nil
	pcCiv.CivicOffice = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCiv)
	cabRaw, _ := sim.MarshalPayload(sim.ApplyCivicAppointmentPayload{TargetRung: 4, TargetRole: modern.OfficeRoleCabinet, Portfolio: modern.CabinetFinance})
	cabPrev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdApplyCivicAppointment, Payload: cabRaw})
	if cabPrev.Valid {
		t.Fatal("SA-73: uncredentialed low-reputation citizen must NOT be eligible for Minister of Finance")
	}
}

func TestV310SYS04FXProgressRingsNPCGenderAndWireDTOs(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(31004, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "BGR", StartingAge: 26,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
	})
	if err != nil {
		t.Fatalf("BGR engine: %v", err)
	}
	ws := eng.State

	// SYS-04: ConvertCurrencyFX converts unpromoted SimLOD currencies (HUF, ISK) via fallback instead of returning raw local amounts!
	hufAmt := kernel.Amount(36_500_000) // 365,000 HUF ≈ $1,000 USD
	usdFromHUF := modern.ConvertCurrencyFX(ws, hufAmt, "huf", "usd")
	if usdFromHUF > 500_000 || usdFromHUF < 20_000 {
		t.Fatalf("SYS-04: ConvertCurrencyFX(365,000 HUF -> USD) = %d minor units (unconverted!)", usdFromHUF)
	}
	iskAmt := kernel.Amount(13_800_000) // 138,000 ISK ≈ $1,000 USD
	usdFromISK := modern.ConvertCurrencyFX(ws, iskAmt, "isk", "usd")
	if usdFromISK > 500_000 || usdFromISK < 20_000 {
		t.Fatalf("SYS-04: ConvertCurrencyFX(138,000 ISK -> USD) = %d minor units (unconverted!)", usdFromISK)
	}

	// PT-44: TrophyWall emits non-zero ProgressPct and zero dingbats; BucketList emits current/target/progress_pct and accurate $1M conversion.
	tw := eng.QueryTrophyWall("ru")
	for _, tr := range tw.Trophies {
		if tr.ID == "centenarian" && tr.ProgressPct != 26 {
			t.Fatalf("PT-44: expected centenarian ProgressPct=26 at age 26, got %d", tr.ProgressPct)
		}
		if strings.ContainsAny(tr.Progress, "★✎💎") {
			t.Fatalf("PT-13/PT-44: dingbat leaked in trophy %q progress: %q", tr.ID, tr.Progress)
		}
	}
	twDTO, _ := eng.WireQueryGenericView("ru", "query.trophy_wall", nil)
	if len(twDTO.Items) == 0 {
		t.Fatal("PT-44: empty query.trophy_wall wire DTO")
	}
	if _, ok := twDTO.Items[0]["progress_pct"]; !ok {
		t.Fatalf("PT-44: query.trophy_wall wire item missing progress_pct: %+v", twDTO.Items[0])
	}
	blDTO, _ := eng.WireQueryGenericView("ru", "query.bucket_list", nil)
	if len(blDTO.Items) == 0 {
		t.Fatal("PT-44: empty query.bucket_list")
	}
	firstGoal := blDTO.Items[0]
	if _, ok := firstGoal["progress_pct"]; !ok {
		t.Fatalf("PT-44: query.bucket_list item missing progress_pct: %+v", firstGoal)
	}

	// PT-12 / PT-22 / PT-45: Male relative in RU gets masculine traits (not player's feminine traits) & zero {{g:...}} macros & hidden compatibility on blood relatives.
	ft := eng.QueryFamilyTree("ru")
	for _, n := range ft.Nodes {
		if n.Relation == kernel.RelParent && n.BioSex == modern.BioSexMale {
			for _, tr := range n.Traits {
				if strings.HasSuffix(tr, "ая") || strings.HasSuffix(tr, "яя") {
					t.Fatalf("PT-12/PT-45: male parent %q received feminine RU trait %q", n.Name, tr)
				}
			}
			rawPID, _ := json.Marshal(map[string]any{"person_id": n.PersonID})
			det, err := eng.WireQueryGenericView("ru", "query.social_person_detail", rawPID)
			if err != nil {
				t.Fatalf("social_person_detail: %v", err)
			}
			rawJSON, _ := json.Marshal(det)
			if strings.Contains(string(rawJSON), "{{") {
				t.Fatalf("PT-22: raw template macro leaked in social_person_detail: %s", string(rawJSON))
			}
			if det.Meta["compat_applicable"] != false {
				t.Fatalf("PT-22: blood relative should have compat_applicable=false, got %v", det.Meta["compat_applicable"])
			}
		}
	}

	// SYS-03: query.subscriptions emits category & slot; query.balance_sheet emits can_file_bankruptcy & can_repay_debt; query.family_plan emits on_parental_leave & contraception_stance.
	subsDTO, _ := eng.WireQueryGenericView("ru", "query.subscriptions", nil)
	if len(subsDTO.Items) > 0 {
		m := subsDTO.Items[0]
		if _, ok := m["category"]; !ok {
			t.Fatalf("SYS-03: query.subscriptions missing category: %+v", m)
		}
		if _, ok := m["slot"]; !ok {
			t.Fatalf("SYS-03: query.subscriptions missing slot: %+v", m)
		}
	}
	bsDTO, _ := eng.WireQueryGenericView("ru", "query.balance_sheet", nil)
	if _, ok := bsDTO.Meta["can_file_bankruptcy"]; !ok {
		t.Fatal("PT-19: query.balance_sheet missing can_file_bankruptcy")
	}
	if _, ok := bsDTO.Meta["can_repay_debt"]; !ok {
		t.Fatal("PT-19: query.balance_sheet missing can_repay_debt")
	}
	fpDTO, _ := eng.WireQueryGenericView("ru", "query.family_plan", nil)
	if _, ok := fpDTO.Meta["on_parental_leave"]; !ok {
		t.Fatal("SYS-03: query.family_plan missing on_parental_leave")
	}
	if _, ok := fpDTO.Meta["contraception_stance"]; !ok {
		t.Fatal("SYS-03: query.family_plan missing contraception_stance")
	}

	// PT-63/PT-64: WireWorldCountries emits Stitch Country Inspector fields.
	wcs := eng.WireWorldCountries("ru")
	if len(wcs) < 180 {
		t.Fatalf("expected 180+ countries, got %d", len(wcs))
	}
	if wcs[0].CountryName == "" || wcs[0].HealthcareScore <= 0 || wcs[0].SafetyScore <= 0 || len(wcs[0].Cities) == 0 {
		t.Fatalf("PT-64: WorldCountryRowDTO missing Stitch inspector fields: %+v", wcs[0])
	}

	// PT-59 / V2232: TraditionalLivelihoods in LaunchCatalog match LookupTraditionalLivelihood; Milan/ITA spawns Italian names (never Gomez).
	lc := eng.WireLaunchCatalog("en", "", 5)
	for _, opt := range lc.TraditionalLivelihoods {
		if opt.ID == "" {
			continue
		}
		if _, ok := modern.LookupTraditionalLivelihood(opt.ID); !ok {
			t.Fatalf("PT-59: LaunchCatalog TraditionalLivelihood %q not recognized by LookupTraditionalLivelihood", opt.ID)
		}
	}
	npITA := eng.WireNamePool(wire.NamePoolRequestDTO{
		ISO3:          "ITA",
		CityDefID:     "world:city:ita_milan",
		BiologicalSex: modern.BioSexMale,
		BirthEra:      "2026",
		Seed:          wire.NewSeedStr(31059),
	})
	if npITA.PoolID != "italian" || len(npITA.GivenNames) == 0 || len(npITA.Surnames) == 0 {
		t.Fatalf("V2232: expected Italian name pool for Milan/ITA, got pool=%q given=%d surnames=%d", npITA.PoolID, len(npITA.GivenNames), len(npITA.Surnames))
	}
	for _, s := range npITA.Surnames {
		if strings.EqualFold(s.EN, "Gomez") || strings.EqualFold(s.EN, "Gómez") {
			t.Fatalf("V2232: Hispanic surname %q leaked into Milan/ITA Italian name pool", s.EN)
		}
	}
	for seed := uint64(310590); seed < 310596; seed++ {
		itaEng, iErr := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "ITA", CityDefID: "world:city:ita_milan", StartingAge: 25,
		})
		if iErr != nil {
			t.Fatalf("V2232 Milan/ITA seed %d: %v", seed, iErr)
		}
		aEnt := itaEng.State.Entities.Get(itaEng.State.ActiveActorID)
		aPC, _, _ := kernel.GetComponent[modern.PersonComponent](aEnt, itaEng.Components, modern.CompPerson)
		if strings.Contains(strings.ToLower(aPC.FullNameEN), "gomez") || strings.Contains(strings.ToLower(aPC.FullNameEN), "gómez") {
			t.Fatalf("V2232: Milan/ITA seed %d spawned leaked surname in %q", seed, aPC.FullNameEN)
		}
		if aPC.CulturePoolID != "italian" && aPC.CulturePoolID != "" {
			// Verify Italian heritage defaults resolve to italian pool when not minority heritage.
			if modern.PrimaryEthnicity(aPC.Heritage) == "italian" {
				t.Fatalf("V2232: Milan/ITA Italian heritage resolved to pool %q instead of italian", aPC.CulturePoolID)
			}
		}
	}
}

func TestV310PT29PlannedActionQueueCancelDrainAndSnapshotRoundTrip(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(31029, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 26, StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	rawRent, _ := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: modern.HousingRent, Tier: modern.Tier1BR})
	pa, err := eng.QueuePlannedAction("en", kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: rawRent})
	if err != nil {
		t.Fatalf("QueuePlannedAction(change_housing): %v", err)
	}
	if pa.LeadMonths != 1 || !pa.Cancellable {
		t.Fatalf("PT-29: unexpected housing move PlannedAction: %+v", pa)
	}
	// Verify it appears in BOTH QueryPlannedActions AND QueryActiveProcesses while pending!
	if got := eng.QueryPlannedActions("en"); len(got) != 1 {
		t.Fatalf("PT-29: expected 1 planned action, got %d", len(got))
	}
	foundProc := false
	for _, p := range eng.QueryActiveProcesses("en") {
		if p.Kind == "housing_move" && p.Cancellable {
			foundProc = true
		}
	}
	if !foundProc {
		t.Fatal("PT-29: expected queued housing_move surfaced in ActiveProcesses")
	}

	// Snapshot round-trip preserves PlannedActions cleanly!
	snap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	if _, err := eng.LoadSnapshot(snap); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	if len(eng.QueryPlannedActions("en")) != 1 {
		t.Fatal("PT-29: PlannedActions lost across snapshot round-trip")
	}

	// Step one tick -> FIFO drain executes housing move!
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}
	if len(eng.QueryPlannedActions("en")) != 0 {
		t.Fatalf("PT-29: expected planned queue drained after tick, got %d", len(eng.QueryPlannedActions("en")))
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.HousingMode != modern.HousingRent {
		t.Fatalf("PT-29: expected HousingMode=%q after queued move drained, got %q", modern.HousingRent, pc.HousingMode)
	}

	// Test cancellation before tick runs.
	rawBack, _ := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: modern.HousingRoommates})
	pa2, err := eng.QueuePlannedAction("en", kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: rawBack})
	if err != nil {
		t.Fatalf("QueuePlannedAction 2: %v", err)
	}
	if ok, err := eng.CancelPlannedAction("en", pa2.ID); err != nil || !ok {
		t.Fatalf("CancelPlannedAction: ok=%v err=%v", ok, err)
	}
	if len(eng.QueryPlannedActions("en")) != 0 {
		t.Fatal("PT-29: cancelled action still in PlannedActions")
	}
}
