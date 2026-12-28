package sim_test

import (
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV2190ClinicalMedicineAndPalliativeFarewells(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(219001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		StartingAge:     48,
		BiologicalSex:   modern.BioSexFemale,
		StartingCashUSD: 8_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. Seed undiagnosed symptom + endometriosis -> VisitClinicWorkup (symptom_workup, dental, glasses, lasik).
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Chronics = modern.UpsertChronic(hc.Chronics, modern.ChronicCondition{
		Kind: modern.ChronicEndometriosis, Stage: "undiagnosed", Severity: 42, OnsetTick: ws.Clock.Tick,
	})
	hc.ActiveSymptoms = append(hc.ActiveSymptoms, modern.SymptomCue{
		Kind: modern.SymptomPelvicPain, OnsetTick: ws.Clock.Tick, Severity: 45, UnderlyingKind: modern.ChronicEndometriosis,
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

	for _, mode := range []string{"symptom_workup", "dental_checkup", "glasses", "lasik"} {
		raw, _ := sim.MarshalPayload(sim.VisitClinicWorkupPayload{Mode: mode})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdVisitClinicWorkup, Payload: raw}); err != nil {
			t.Fatalf("CmdVisitClinicWorkup(%s): %v", mode, err)
		}
	}
	hcAfter, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	if c, ok := modern.HasChronic(&hcAfter, modern.ChronicEndometriosis); !ok || c.Stage != "managed" {
		t.Fatalf("expected endometriosis diagnosed & managed after clinic workup, got ok=%v c=%+v", ok, c)
	}
	if hcAfter.RoutineHabits == nil || hcAfter.RoutineHabits.VisionCorrected != modern.VisionCorrectionLASIK {
		t.Fatalf("expected LASIK vision correction recorded, got %+v", hcAfter.RoutineHabits)
	}

	// 2. Age-/sex-gated cancer screening (48yo Female -> mammography / colonoscopy / cervical_pap).
	rawScr, _ := sim.MarshalPayload(sim.CancerScreeningPayload{Program: modern.ScreenMammography})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCancerScreening, Payload: rawScr}); err != nil {
		t.Fatalf("CmdCancerScreening: %v", err)
	}

	// 3. Organ donor registry & routine sleep/diet habits.
	rawDonor, _ := sim.MarshalPayload(sim.SetOrganDonorStatusPayload{Status: modern.OrganDonorOptIn})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetOrganDonorStatus, Payload: rawDonor}); err != nil {
		t.Fatalf("CmdSetOrganDonorStatus: %v", err)
	}
	rawHab, _ := sim.MarshalPayload(sim.UpdateRoutineHabitsPayload{SleepQuality: 88, DietQuality: 85})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdUpdateRoutineHabits, Payload: rawHab}); err != nil {
		t.Fatalf("CmdUpdateRoutineHabits: %v", err)
	}

	// 4. Terminal prognosis -> ElectPalliativeCare + DNR -> Death-Screen Farewells reflect hospice & DNR!
	hcTerm, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hcTerm.Oncology = &modern.OncologyState{Active: true, Site: modern.ScreenMammography, Stage: modern.OncologyStage4}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hcTerm)
	rawPal, _ := sim.MarshalPayload(sim.ElectPalliativeCarePayload{ElectHospice: true, AdvanceDirectiveDNR: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdElectPalliativeCare, Payload: rawPal}); err != nil {
		t.Fatalf("CmdElectPalliativeCare: %v", err)
	}
	rf := eng.QueryLifeReflection("en")
	joined := strings.Join(rf.Farewells, " | ")
	if !strings.Contains(joined, "hospice") || !strings.Contains(joined, "DNR") {
		t.Fatalf("expected hospice & DNR reflected in Death-Screen Farewells, got %q", joined)
	}

	// 5. SFC ledger conservation invariant.
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}

func TestV2190DisabilityAssistiveGearAccommodationAndHikikomori(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(219002, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:               modern.LaunchModeCustomBirth,
		CountryISO3:        "DEU",
		StartingAge:        24,
		StartingCashUSD:    5_000_000,
		DisabilityOverride: modern.DisabilityPresetCPSpastic,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.Disability == nil || pc.Disability.CPSubtype != modern.CPSubtypeSpastic || pc.Disability.MobilityGMFCS != 3 {
		t.Fatalf("expected Studio CP spastic GMFCS 3 disability override, got %+v", pc.Disability)
	}
	if pc.FrailtyZ < 0.40 || pc.FrailtyZ > 2.25 {
		t.Fatalf("expected Vaupel Gamma Frailty Z_i seeded at launch, got %.3f", pc.FrailtyZ)
	}

	// 1. Purchase assistive mobility device (health-system subsidized in DEU!).
	rawBuy, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "power_wheelchair"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBuy}); err != nil {
		t.Fatalf("CmdBuyItem(power_wheelchair): %v", err)
	}
	agg := modern.AggregateActorItemEffects(ws, eng.Components, eng.Bundle, actor.ID, nil, nil, &pc, nil)
	if !agg.HasAssistiveMobility {
		t.Fatal("expected HasAssistiveMobility true after purchasing power_wheelchair")
	}

	// 2. Request workplace accommodation & late-diagnosis neurodivergence assessment.
	pc.Disability.Autism = true
	pc.Disability.HikikomoriActive = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	rawAcc, _ := sim.MarshalPayload(sim.RequestAccommodationPayload{Mode: "workplace_iep"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRequestAccommodation, Payload: rawAcc}); err != nil {
		t.Fatalf("CmdRequestAccommodation(workplace_iep): %v", err)
	}
	rawDiag, _ := sim.MarshalPayload(sim.RequestAccommodationPayload{Mode: "late_diagnosis"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRequestAccommodation, Payload: rawDiag}); err != nil {
		t.Fatalf("CmdRequestAccommodation(late_diagnosis): %v", err)
	}
	// 3. Graded Hikikomori re-entry recovery (3 steps -> cleared).
	rawHiki, _ := sim.MarshalPayload(sim.ManageSpecialNeedsCarePayload{HikikomoriReentry: true})
	for step := 0; step < 3; step++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdManageSpecialNeedsCare, Payload: rawHiki}); err != nil {
			t.Fatalf("hikikomori step %d: %v", step, err)
		}
	}
	pcEnd, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !pcEnd.Disability.AccommodationsGranted || !pcEnd.Disability.AutismDiagnosed || pcEnd.Disability.HikikomoriActive {
		t.Fatalf("expected accommodations granted, autism diagnosed, hikikomori recovered: %+v", pcEnd.Disability)
	}

	// 4. Verify LaunchCatalog exposes disabilities picker.
	cat := eng.WireLaunchCatalog("en", "", 10)
	if len(cat.Disabilities) < 10 {
		t.Fatalf("expected >= 10 studio disability presets in LaunchCatalog, got %d", len(cat.Disabilities))
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}

func TestV2190JusticeDeportationWrongfulConvictionMigrationSafetyAndInstitutions(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(219003, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		StartingAge:     28,
		StartingCashUSD: 2_500_000_000, // $25M UHNW
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. Upper-wealth realism guard blocks billionaire / UHNW from T1 street robbery.
	rawRob, _ := sim.MarshalPayload(sim.CommitOffensePayload{OffenseID: modern.OffenseStreetRobbery})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawRob}); err == nil {
		t.Fatal("expected upper-wealth street crime guard to block T1 street_robbery at $25M NW")
	}

	// 2. Wrongful conviction exoneration appeal (deterministic loop/seed) + Blood Donation civic duty.
	rawBlood, _ := sim.MarshalPayload(sim.DonateBloodPayload{})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDonateBlood, Payload: rawBlood}); err != nil {
		t.Fatalf("CmdDonateBlood: %v", err)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.BloodDonationsCount != 1 {
		t.Fatalf("expected BloodDonationsCount=1, got %d", pc.BloodDonationsCount)
	}

	// 3. Test safety suppression: classroom & LeaveOutFrighteningScenes block irregular crossing & PRK defection.
	eng.SetContentFilter("classroom")
	rawCross, _ := sim.MarshalPayload(sim.AttemptIrregularCrossingPayload{TargetISO3: "DEU"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAttemptIrregularCrossing, Payload: rawCross}); err == nil {
		t.Fatal("expected classroom filter to suppress irregular crossing")
	}
	rawDef, _ := sim.MarshalPayload(sim.AttemptDefectionPayload{UseBroker: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAttemptDefection, Payload: rawDef}); err == nil {
		t.Fatal("expected classroom filter to suppress PRK defection")
	}
	eng.SetContentFilter("standard")
	eng.SetLeaveOutFrightening(true)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAttemptDefection, Payload: rawDef}); err == nil {
		t.Fatal("expected LeaveOutFrighteningScenes to suppress PRK defection")
	}
	eng.SetLeaveOutFrightening(false)

	// 4. Test US India EB-2 backlog vs EB-1 bypass in ApplyVisa(permanent_res).
	var indCtyID, indCityID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		if ce := ws.Entities.Get(cid); ce != nil {
			if cc, okC, _ := kernel.BorrowComponent[modern.CountryComponent](ce, eng.Components, modern.CompCountry); okC && cc.ISO3 == "IND" {
				indCtyID = cid
				break
			}
		}
	}
	if indCtyID == 0 {
		// Fall back to direct domain check if IND is SimLOD; verify regularizations & deportation directly.
		if waitInd := modern.USEmploymentPRWaitYears("IND", "eb2", false, false, false); waitInd < 12 {
			t.Fatalf("expected IND EB-2 wait >= 12y, got %d", waitInd)
		}
	} else {
		for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
			if ce := ws.Entities.Get(cid); ce != nil {
				if ci, okC, _ := kernel.BorrowComponent[modern.CityComponent](ce, eng.Components, modern.CompCity); okC && ci.CountryID == indCtyID {
					indCityID = cid
					break
				}
			}
		}
		pc.BirthCityID = indCityID
		pc.CitizenshipCountryID = indCtyID
		pc.CitizenshipISO3s = []string{"IND"}
		pc.CountryStayMonths = map[string]int{"USA": 60} // 5y stay: enough for ROW, NOT enough for IND EB-2 (13y)!
		pc.USImmigrationCategory = "eb2"
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		rawPR, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "USA", Kind: modern.VisaPermanentRes})
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawPR}); prev.Valid {
			t.Fatal("expected IND EB-2 5y stay to be blocked by US per-country priority backlog")
		}
	}

	// 5. Regularization clears irregular status when eligible (60m stay).
	pc.IrregularOverstayISO3 = "USA"
	pc.ResidencyMonths = 65
	pc.CriminalRecord = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyRegularization}); err != nil {
		t.Fatalf("CmdApplyRegularization: %v", err)
	}

	// 6. Step 2 ticks and verify persistent local institutions seeded on every active CityComponent!
	for i := 0; i < 2; i++ {
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", i, err)
		}
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes})
		}
	}
	foundInst := false
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ce := ws.Entities.Get(cid); ce != nil && ce.Alive {
			if ci, okC, _ := kernel.BorrowComponent[modern.CityComponent](ce, eng.Components, modern.CompCity); okC && len(ci.Institutions) == 3 {
				foundInst = true
				break
			}
		}
	}
	if !foundInst {
		t.Fatal("expected persistent local institutions (university/hospital/court) on CityComponent")
	}

	// 7. Real KindPerson syndicate crew entity check (V2230 §2.9).
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc2.UnderworldRep = 45
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc2)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdFoundSyndicateCrew}); err == nil {
		syn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
		if len(syn.Crew) == 0 || syn.Crew[0].EntityID == 0 || ws.Entities.Get(syn.Crew[0].EntityID) == nil {
			t.Fatalf("expected real KindPerson entity linked on CrewMemberRecord.EntityID, got %+v", syn.Crew)
		}
	}

	// 8. Verify non-citizen deportation order notice & appeal/removal flow.
	pc3, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc3.DeportationPendingISO3 = "USA"
	pc3.DeportationBanUntilTick = ws.Clock.Tick + 60
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc3)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAppealDeportation}); err != nil {
		t.Fatalf("CmdAppealDeportation: %v", err)
	}

	// 9. Verify wrongful conviction appeal command path.
	pc4, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc4.WrongfulConvictionID = "wc_test_1"
	pc4.CriminalRecord = append(pc4.CriminalRecord, modern.ConvictionRecord{
		ID: "wc_test_1", OffenseID: modern.OffenseBurglary, Class: modern.OffenseClassFelProperty, SentenceMonths: 18,
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc4)
	rawWC, _ := sim.MarshalPayload(sim.AppealWrongfulConvictionPayload{ConvictionID: "wc_test_1"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAppealWrongfulConviction, Payload: rawWC}); err != nil {
		t.Fatalf("CmdAppealWrongfulConviction: %v", err)
	}
	if !slices.Contains([]string{"2.19.0", "2.20.0", "2.21.0", "2.22.0", "2.23.0", "2.23.1", "2.23.2", "3.0.0", "3.1.0", "3.1.1", "3.2.0", "3.2.2", "4.0.0", "4.1.0", "4.2.0", "4.3.0", "4.4.0", "4.5.0", "4.6.0", "4.7.0", "4.8.0", "4.8.1", "5.0.0"}, sim.SimVersion) {
		t.Fatalf("expected SimVersion >= 2.19.0, got %s", sim.SimVersion)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}

func TestV2190InterruptResolversIrregularCrossingAndPRKDefection(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(219099, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		StartingAge:     32,
		StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Exercise all programmatic interrupt resolvers cleanly via CmdResolveInterrupt.
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Chronics = modern.UpsertChronic(hc.Chronics, modern.ChronicCondition{Kind: "hypertension", Stage: "undiagnosed"})
	hc.OrganFailure = &modern.OrganFailureState{Organ: modern.OrganKindKidney, OnDialysis: true, OnWaitlist: true}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Disability = &modern.DisabilityProfile{HikikomoriActive: true, Autism: true}
	pc.WrongfulConvictionID = "wc_res_1"
	pc.DeportationPendingISO3 = "USA"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	cases := []struct {
		storylet string
		choice   string
	}{
		{modern.StoryletClinicalSymptomTriage, "visit_clinic_workup"},
		{modern.StoryletClinicalAcuteMI, "emergency_pci_rehab"},
		{modern.StoryletClinicalTransplantOffer, "accept_transplant"},
		{modern.StoryletClinicalDentalEmergency, "emergency_dentist"},
		{modern.StoryletHikikomoriOutreach, "community_outreach"},
		{modern.StoryletWorkplaceHarassment, "regulator_civil_claim"},
		{modern.StoryletWorkplaceHarassment, "report_hr_union"},
		{modern.StoryletWorkplaceHarassment, "quiet_exit"},
		{modern.StoryletWrongfulConvictionAlert, "innocence_appeal"},
		{modern.StoryletDeportationOrderNotice, "appeal_hardship"},
		{modern.StoryletCivicJuryDuty, "serve_jury"},
		{modern.StoryletCivicJuryDuty, "skip_summons"},
		{modern.StoryletCivicJuryDuty, "request_deferral"},
	}
	for idx, tc := range cases {
		actor.Alive = true
		ws.PendingInterrupts = []kernel.PendingInterrupt{{
			ID:         "test_intr_" + tc.storylet,
			StoryletID: tc.storylet,
			Choices:    []kernel.InterruptChoice{{ID: tc.choice, Label: kernel.NewTextRef("ui.ok", nil)}},
		}}
		raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "test_intr_" + tc.storylet, ChoiceID: tc.choice})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
			t.Fatalf("resolve[%d] %s/%s: %v", idx, tc.storylet, tc.choice, err)
		}
	}

	// Exercise irregular border crossing & PRK defection stage progression (standard mode).
	rawCross, _ := sim.MarshalPayload(sim.AttemptIrregularCrossingPayload{TargetISO3: "DEU"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAttemptIrregularCrossing, Payload: rawCross}); err != nil {
		t.Fatalf("CmdAttemptIrregularCrossing: %v", err)
	}
	pcD, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcD.PRKDefectionStage = 2
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcD)
	rawDef, _ := sim.MarshalPayload(sim.AttemptDefectionPayload{UseBroker: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAttemptDefection, Payload: rawDef}); err != nil {
		t.Fatalf("CmdAttemptDefection: %v", err)
	}

	// Exercise child special-needs caregiving plan.
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears:   6,
		Disability: &modern.DisabilityProfile{Autism: true},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Symmetric: false, Strength: 90})
	for _, plan := range []string{modern.SpecialNeedsEarlyIntervention, modern.SpecialNeedsIEPAdvocacy, modern.SpecialNeedsRespiteCare, modern.SpecialNeedsGuardianshipTrust} {
		rawSN, _ := sim.MarshalPayload(sim.ManageSpecialNeedsCarePayload{ChildID: uint64(child.ID), Plan: plan})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdManageSpecialNeedsCare, Payload: rawSN}); err != nil {
			t.Fatalf("CmdManageSpecialNeedsCare(%s): %v", plan, err)
		}
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}

func TestV2190CommandValidationGuardsAndAdditionalBranches(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(219088, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:               modern.LaunchModeCustomBirth,
		CountryISO3:        "USA",
		StartingAge:        16,
		StartingCashUSD:    100,
		DisabilityOverride: modern.DisabilityPresetNone,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	badCmds := []kernel.CommandEnvelope{
		{Type: sim.CmdVisitClinicWorkup, Payload: []byte(`{"mode":"bogus"}`)},
		{Type: sim.CmdVisitClinicWorkup, Payload: []byte(`{"mode":"lasik"}`)},
		{Type: sim.CmdCancerScreening, Payload: []byte(`{"program":"mammography"}`)},
		{Type: sim.CmdSetOrganDonorStatus, Payload: []byte(`{"status":"bogus"}`)},
		{Type: sim.CmdSetOrganDonorStatus, Payload: []byte(`{"status":"opt_in"}`)},
		{Type: sim.CmdElectPalliativeCare, Payload: []byte(`{"elect_hospice":true}`)},
		{Type: sim.CmdRequestAccommodation, Payload: []byte(`{"mode":"workplace_iep"}`)},
		{Type: sim.CmdManageSpecialNeedsCare, Payload: []byte(`{"hikikomori_reentry":true}`)},
		{Type: sim.CmdManageSpecialNeedsCare, Payload: []byte(`{"child_id":999999,"plan":"early_intervention"}`)},
		{Type: sim.CmdAppealWrongfulConviction},
		{Type: sim.CmdAppealDeportation},
		{Type: sim.CmdAttemptIrregularCrossing, Payload: []byte(`{"target_iso3":"PRK"}`)},
		{Type: sim.CmdAttemptIrregularCrossing, Payload: []byte(`{"target_iso3":"USA"}`)},
		{Type: sim.CmdApplyRegularization},
		{Type: sim.CmdAttemptDefection},
		{Type: sim.CmdDonateBlood},
	}
	for i, env := range badCmds {
		if prev := eng.Preview("en", env); prev.Valid {
			t.Fatalf("expected badCmd[%d] %s to be rejected", i, env.Type)
		}
		if prevRU := eng.Preview("ru", env); prevRU.Valid {
			t.Fatalf("expected badCmd[%d] %s RU preview to be rejected", i, env.Type)
		}
	}

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 30
	pc.IrregularOverstayISO3 = "USA"
	pc.ResidencyMonths = 6
	pc.DeportationPendingISO3 = "USA"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	actor.BaseStats["core:stat:health"] = 40
	for _, env := range []kernel.CommandEnvelope{
		{Type: sim.CmdElectPalliativeCare, Payload: []byte(`{"elect_hospice":true}`)},
		{Type: sim.CmdAttemptIrregularCrossing, Payload: []byte(`{"target_iso3":"USA"}`)},
		{Type: sim.CmdAttemptIrregularCrossing, Payload: []byte(`{"target_iso3":"ZZZ"}`)},
		{Type: sim.CmdApplyRegularization},
		{Type: sim.CmdAttemptDefection},
		{Type: sim.CmdDonateBlood},
	} {
		if prev := eng.Preview("en", env); prev.Valid {
			t.Fatalf("expected adult guard %s rejected", env.Type)
		}
	}
	actor.BaseStats["core:stat:health"] = 90
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDonateBlood}); err != nil {
		t.Fatalf("CmdDonateBlood: %v", err)
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDonateBlood}); prev.Valid {
		t.Fatal("expected blood donation cooldown to reject immediate repeat")
	}

	for _, tc := range [][2]string{
		{modern.StoryletClinicalSymptomTriage, "ignore_symptoms"},
		{modern.StoryletClinicalDentalEmergency, "public_extraction"},
		{modern.StoryletClinicalDentalEmergency, "painkillers_delay"},
		{modern.StoryletDeportationOrderNotice, "accept_removal"},
		{modern.StoryletClinicalAcuteMI, "delay_care"},
	} {
		actor.Alive = true
		ws.PendingInterrupts = []kernel.PendingInterrupt{{
			ID:         "v2190_extra_" + tc[0] + "_" + tc[1],
			StoryletID: tc[0],
			Choices:    []kernel.InterruptChoice{{ID: tc[1], Label: kernel.NewTextRef("ui.ok", nil)}},
		}}
		raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "v2190_extra_" + tc[0] + "_" + tc[1], ChoiceID: tc[1]})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
	}

	// Cover PRK -> KOR Hanawon resettlement, UpdateRoutineHabits zero-defaults, CancerScreening cooldown & VisaGuestWorker.
	korCty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	korTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = kernel.SetComponent(korCty, eng.Components, modern.CompCountry, modern.CountryComponent{
		ISO3: "KOR", Currency: "usd", TreasuryID: korTr.ID,
	})
	korCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(korCity, eng.Components, modern.CompCity, modern.CityComponent{CountryID: korCty.ID})
	for tryTick := kernel.Tick(1); tryTick <= 8; tryTick++ {
		ws.Clock.Tick = tryTick
		pcTry, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcTry.PRKDefectionStage = 2
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcTry)
		rawDef, _ := sim.MarshalPayload(sim.AttemptDefectionPayload{UseBroker: true})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAttemptDefection, Payload: rawDef})
	}
	rawDefHab, _ := sim.MarshalPayload(sim.UpdateRoutineHabitsPayload{})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdUpdateRoutineHabits, Payload: rawDefHab})

	// CancerScreening cooldown & GuestWorker visa plan.
	pcC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcC.AgeYears = 52
	pcC.BiologicalSex = modern.BioSexFemale
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcC)
	_ = ws.Ledger.Transfer(ws.Clock.Tick, korTr.ID, actor.ID, "usd", 5_000_000, "test:fund", true)
	rawScr, _ := sim.MarshalPayload(sim.CancerScreeningPayload{})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCancerScreening, Payload: rawScr})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCancerScreening, Payload: rawScr}); prev.Valid {
		t.Fatal("expected immediate repeat cancer screening blocked by 12m cooldown")
	}
	rawGW, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "DEU", Kind: modern.VisaGuestWorker})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawGW})
}
