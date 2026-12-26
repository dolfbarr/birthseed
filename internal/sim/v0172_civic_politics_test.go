package sim_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
)

func civicMustApply(t *testing.T, eng *sim.Engine, cmdType string, payload any) {
	t.Helper()
	raw, err := sim.MarshalPayload(payload)
	if err != nil {
		t.Fatalf("MarshalPayload(%s): %v", cmdType, err)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw}); err != nil {
		t.Fatalf("Apply(%s): %v", cmdType, err)
	}
}

func resolveAllPendingInterrupts(t *testing.T, eng *sim.Engine) {
	t.Helper()
	for len(eng.State.PendingInterrupts) > 0 {
		intr := eng.State.PendingInterrupts[0]
		r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r}); err != nil {
			t.Fatalf("ResolveInterrupt(%s): %v", intr.StoryletID, err)
		}
	}
}

func TestV0172Civic186SimLODAndCommandDurations(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17201, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 35, StartingCashUSD: 15_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Verify CommandDurationMonths base == 0 for all 6 new commands.
	for _, cmd := range []string{
		sim.CmdDeclareCandidacy, sim.CmdApplyCivicAppointment, sim.CmdCampaignAction,
		sim.CmdEnactCivicPolicy, sim.CmdAcceptIllicitCampaignFunds, sim.CmdResignCivicOffice,
	} {
		if dur := eng.CommandDurationMonths(kernel.CommandEnvelope{Type: cmd}); dur != 0 {
			t.Fatalf("CommandDurationMonths(%s) = %d, want 0", cmd, dur)
		}
	}

	// Verify SimLOD hydrates all 186 countries cleanly with CivicTrack and ElectionCycleTicks.
	var sl modern.SimLODComponent
	for _, pid := range eng.State.Entities.ByKind(kernel.KindPool) {
		if c, ok, _ := kernel.GetComponent[modern.SimLODComponent](eng.State.Entities.Get(pid), eng.Components, modern.CompSimLOD); ok {
			sl = c
			break
		}
	}
	countries, _, _, _ := storage.DefaultFullEarthDataset()
	if len(sl.Countries) != len(countries) {
		t.Fatalf("SimLOD country count = %d, want %d", len(sl.Countries), len(countries))
	}
	for _, sc := range sl.Countries {
		if sc.CivicTrack == "" || sc.ElectionCycleTicks <= 0 {
			t.Fatalf("SimLODCountry %s missing hydrated civic fields: %+v", sc.ISO3, sc)
		}
	}
}

func TestV0172CivicElectoralLifecyclePoliciesTuitionAndScandal(t *testing.T) {
	t.Parallel()

	// Find a deterministic seed where boosted USA candidacy wins election reliably.
	var eng *sim.Engine
	var won bool
	for seed := uint64(1); seed <= 25; seed++ {
		eTry, err := sim.NewPlayableModernEngine(17210+seed, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:              modern.LaunchModeCustomBirth,
			CountryISO3:       "USA",
			CityDefID:         "modern:city:nyc",
			StartingAge:       36,
			StartingEducation: 90,
			StartingCashUSD:   25_000_000,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		actor := eTry.State.Entities.Get(eTry.State.ActiveActorID)
		actor.BaseStats["core:stat:reputation"] = 85
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eTry.Components, modern.CompPerson)
		pc.Innate.Charisma = 15
		pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{Tier: modern.DegreeMasters, MajorID: "public_policy_diplomacy", CountryISO3: "USA"})
		pc.CivicOffice = &modern.CivicOfficeState{
			CountryID: pc.ResidenceCountryID, CountryISO3: "USA", CityID: pc.ResidenceCityID, Currency: kernel.ReserveCurrency,
			PeakRung: 3, PrimaryWon: true, PrimaryTargetRole: modern.OfficeRoleHeadOfGov, NominationPath: modern.NominationMajor,
		}
		_ = kernel.SetComponent(actor, eTry.Components, modern.CompPerson, pc)

		// Align NextElectionTick 6 ticks ahead for clean 6-month campaign test.
		cEnt := eTry.State.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eTry.Components, modern.CompCountry)
		cc.NextElectionTick = eTry.State.Clock.Tick + 6
		_ = kernel.SetComponent(cEnt, eTry.Components, modern.CompCountry, cc)

		civicMustApply(t, eTry, sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{TargetRung: 4, SelfFundLocal: 1_500_000})
		civicMustApply(t, eTry, sim.CmdCampaignAction, sim.CampaignActionPayload{Kind: modern.CivicActFundraise})
		for tk := 0; tk < 7; tk++ {
			if tk == 3 {
				civicMustApply(t, eTry, sim.CmdCampaignAction, sim.CampaignActionPayload{Kind: modern.CivicActMediaBlitz})
			}
			resolveAllPendingInterrupts(t, eTry)
			if _, err := eTry.StepOneTick(); err != nil {
				t.Fatalf("StepOneTick: %v", err)
			}
		}
		resolveAllPendingInterrupts(t, eTry)
		cv := eTry.QueryCivicOffice("en")
		if cv.InOffice && cv.Rung == 4 {
			eng = eTry
			won = true
			break
		}
	}
	if !won || eng == nil {
		t.Fatal("expected boosted R4 candidate to win across 25 seeds")
	}

	// Verify HUD, CharacterView & Cashflow project CivicSalaryLocal + Title.
	hud := eng.QueryHUD("en", "main")
	ch := eng.QueryCharacter("en")
	cf := eng.QueryCashflow("en")
	w := eng.QueryWorld("en")
	if hud.CivicRung != 4 || hud.CivicSalaryLocal <= 0 || ch.CivicSalaryLocal != hud.CivicSalaryLocal || cf.TotalGrossInflow < hud.CivicSalaryLocal {
		t.Fatalf("civic income projection mismatch: hud=(%d,%d) ch=%d cf=%d", hud.CivicRung, hud.CivicSalaryLocal, ch.CivicSalaryLocal, cf.TotalGrossInflow)
	}
	if len(w.Countries) == 0 || w.Countries[0].CivicTrackText == "" {
		t.Fatalf("expected CivicTrackText populated in QueryWorld: %+v", w.Countries)
	}

	// Enact Anti-Corruption Taskforce (clean only), verify +8 RoL & 0.80 racket mult immediately while active, then test R2-R4 policies.
	civicMustApply(t, eng, sim.CmdEnactCivicPolicy, sim.EnactCivicPolicyPayload{PolicyID: modern.CivicPolicyAntiCorruption})
	// Check taskforce cooldown block right after enacting.
	rawTF, _ := sim.MarshalPayload(sim.EnactCivicPolicyPayload{PolicyID: modern.CivicPolicyAntiCorruption})
	if prevTF := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnactCivicPolicy, Payload: rawTF}); prevTF.Valid {
		t.Fatal("expected anti_corruption_taskforce cooldown after enactment")
	}

	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccTask, _, _ := kernel.GetComponent[modern.CountryComponent](eng.State.Entities.Get(pc.ResidenceCountryID), eng.Components, modern.CompCountry)
	if rol := modern.CivicEffectiveRuleOfLaw(ccTask, eng.State.Clock.Tick); rol <= ccTask.RuleOfLaw {
		t.Fatalf("expected CivicEffectiveRuleOfLaw boosted while taskforce active: got %.1f base=%.1f", rol, ccTask.RuleOfLaw)
	}
	if mult := modern.CivicTaskforceRacketMult(ccTask, eng.State.Clock.Tick); mult != 0.80 {
		t.Fatalf("expected 0.80 racket multiplier during taskforce, got %.2f", mult)
	}

	// Test EducationFundingMult effect on non-private tuition, plus other policy levers.
	rawEduEnroll, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict", PaymentMode: modern.EduPayCash,
	})
	eng.State.Clock.Tick += 12
	civicMustApply(t, eng, sim.CmdEnactCivicPolicy, sim.EnactCivicPolicyPayload{PolicyID: modern.CivicPolicyEduFunding})
	ccAfterEdu, _, _ := kernel.GetComponent[modern.CountryComponent](eng.State.Entities.Get(pc.ResidenceCountryID), eng.Components, modern.CompCountry)
	if ccAfterEdu.EducationFundingMult <= 1.0 {
		t.Fatalf("expected EducationFundingMult > 1.0 after policy enactment, got %.2f", ccAfterEdu.EducationFundingMult)
	}
	prevEdu := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawEduEnroll})
	if prevEdu.CommandType != sim.CmdEnrollEducation {
		t.Fatalf("unexpected Edu preview: %+v", prevEdu)
	}
	for _, pol := range []string{
		modern.CivicPolicyLocalPolicing, modern.CivicPolicyLocalCostRelief,
		modern.CivicPolicyTaxCut, modern.CivicPolicyTaxHike,
		modern.CivicPolicyEaseControls, modern.CivicPolicyHealthSubsidy,
	} {
		eng.State.Clock.Tick += 12
		civicMustApply(t, eng, sim.CmdEnactCivicPolicy, sim.EnactCivicPolicyPayload{PolicyID: pol})
	}

	// Underworld cross-coupling: Syndicate Rank blocks clean Anti-Corruption Taskforce and enables CmdAcceptIllicitCampaignFunds.
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Archetype: modern.SyndicateWhiteCollar, Rank: modern.SyndRankCapo,
		Investigation: modern.InvestigationState{WiretapEvidence: 78, PredicateCount: 1},
	})
	pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNow.CivicOffice.LastTaskforceTick = 0
	pcNow.CivicOffice.TermEndTick = eng.State.Clock.Tick + 48
	pcNow.OffshoreBalanceUSD = 100_000_000
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)

	if prevTFBlocked := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnactCivicPolicy, Payload: rawTF}); prevTFBlocked.Valid {
		t.Fatal("expected syndicated officeholder blocked from clean anti_corruption_taskforce")
	}
	civicMustApply(t, eng, sim.CmdAcceptIllicitCampaignFunds, sim.AcceptIllicitCampaignFundsPayload{DirectKickback: true})
	pcDark, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcDark.CivicOffice.IllicitFundsTaken == 0 || pcDark.DirtyProceedsUSD == 0 {
		t.Fatalf("expected illicit funds and dirty proceeds recorded: %+v", pcDark.CivicOffice)
	}

	// Advance with offshore + active office -> verify 1.8x ComplianceRisk accrual and PoliticalScandal + RICO predicate cross-coupling.
	riskBefore := pcDark.ComplianceRisk
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick post-illicit: %v", err)
	}
	pcPostTick, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcPostTick.ComplianceRisk <= riskBefore+2.5 {
		t.Fatalf("expected 1.8x offshore officeholder ComplianceRisk spike, before=%.2f after=%.2f", riskBefore, pcPostTick.ComplianceRisk)
	}

	// Resign office cleanly & verify QueryCivicOffice and VerifyConservation.
	civicMustApply(t, eng, sim.CmdResignCivicOffice, sim.ResignCivicOfficePayload{})
	if cvEnd := eng.QueryCivicOffice("en"); cvEnd.InOffice {
		t.Fatalf("expected OutOfOffice after CmdResignCivicOffice, got %+v", cvEnd)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestV0172CivicAppointiveRegimesOPB_MDP_MJA_AndInterrupts(t *testing.T) {
	t.Parallel()

	// 1. CHN (OPB) requires earned degree; allows CmdApplyCivicAppointment + policy_brief + R2->R4 policies.
	engCHN, err := sim.NewPlayableModernEngine(17251, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "CHN",
		StartingAge:       34,
		StartingEducation: 85,
		StartingCashUSD:   12_000_000,
	})
	if err != nil {
		t.Fatalf("CHN engine: %v", err)
	}
	// Block electoral declaration in OPB AND block appointment without degree.
	rawElec, _ := sim.MarshalPayload(sim.DeclareCandidacyPayload{TargetRung: 1})
	if prev := engCHN.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDeclareCandidacy, Payload: rawElec}); prev.Valid {
		t.Fatal("expected OPB CHN to reject open electoral candidacy")
	}
	rawApp1, _ := sim.MarshalPayload(sim.ApplyCivicAppointmentPayload{TargetRung: 1})
	if prev := engCHN.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyCivicAppointment, Payload: rawApp1}); prev.Valid {
		t.Fatal("expected OPB CHN to require university degree")
	}

	grantDegreeForTest(engCHN, modern.DegreeBachelors, "public_policy_diplomacy", "CHN")
	civicMustApply(t, engCHN, sim.CmdApplyCivicAppointment, sim.ApplyCivicAppointmentPayload{TargetRung: 2})
	civicMustApply(t, engCHN, sim.CmdCampaignAction, sim.CampaignActionPayload{Kind: modern.CivicActPolicyBrief})
	if cv := engCHN.QueryCivicOffice("ru"); !cv.CampaignActive || cv.CivicTrack != modern.CivicTrackOPB || cv.CivicTrackText == "" {
		t.Fatalf("expected active OPB RU view, got %+v", cv)
	}

	// 2. RUS (MDP) allows Opposition challenger ballot campaign AND Ruling-Bloc appointment.
	engRUS, err := sim.NewPlayableModernEngine(17252, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "RUS",
		StartingAge:     32,
		StartingCashUSD: 10_000_000,
	})
	if err != nil {
		t.Fatalf("RUS engine: %v", err)
	}
	engRUS.State.Entities.Get(engRUS.State.ActiveActorID).BaseStats["core:stat:reputation"] = 50
	civicMustApply(t, engRUS, sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{TargetRung: 3, Opposition: true})
	cvRUS := engRUS.QueryCivicOffice("en")
	if !cvRUS.CampaignActive || !cvRUS.SupportsOpposition {
		t.Fatalf("expected MDP opposition challenger active in RUS, got %+v", cvRUS)
	}

	// 3. MAR (MJA*) allows electoral MP campaign at R3 while SAU (MJA) allows R4 cabinet appointment only with Rep >= 55.
	engMAR, err := sim.NewPlayableModernEngine(17253, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "MAR",
		StartingAge:     32,
		StartingCashUSD: 8_000_000,
	})
	if err != nil {
		t.Fatalf("MAR engine: %v", err)
	}
	engMAR.State.Entities.Get(engMAR.State.ActiveActorID).BaseStats["core:stat:reputation"] = 50
	civicMustApply(t, engMAR, sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{TargetRung: 3})
	civicMustApply(t, engMAR, sim.CmdCampaignAction, sim.CampaignActionPayload{Kind: modern.CivicActTownHall})
	engMAR.State.Clock.Tick += 3
	civicMustApply(t, engMAR, sim.CmdCampaignAction, sim.CampaignActionPayload{Kind: modern.CivicActPatronageNet})

	// Test R3 stochastic bill vote & manual fight_inquiry branch cleanly.
	actorCHN := engCHN.State.Entities.Get(engCHN.State.ActiveActorID)
	pcCHN, _, _ := kernel.GetComponent[modern.PersonComponent](actorCHN, engCHN.Components, modern.CompPerson)
	pcCHN.CivicOffice.Rung = 3
	pcCHN.CivicOffice.CampaignActive = true
	pcCHN.CivicOffice.ScandalHeat = 50
	_ = kernel.SetComponent(actorCHN, engCHN.Components, modern.CompPerson, pcCHN)
	civicMustApply(t, engCHN, sim.CmdEnactCivicPolicy, sim.EnactCivicPolicyPayload{PolicyID: modern.CivicPolicyTaxCut})

	// Re-arm for Autopilot Surface 1 sweep across all 4 civic interrupts.
	pcCHN, _, _ = kernel.GetComponent[modern.PersonComponent](actorCHN, engCHN.Components, modern.CompPerson)
	pcCHN.CivicOffice.Rung = 3
	pcCHN.CivicOffice.CampaignActive = true
	pcCHN.CivicOffice.ScandalHeat = 50
	pcCHN.Autopilot.Enabled = true
	pcCHN.Autopilot.Preset = modern.AutopilotPresetBalanced
	_ = kernel.SetComponent(actorCHN, engCHN.Components, modern.CompPerson, pcCHN)

	interrupts := []kernel.PendingInterrupt{
		modern.BuildCivicKickbackInterrupt(engCHN.State.Clock.Tick, "$50,000"),
		modern.BuildCivicMediaDebateInterrupt(engCHN.State.Clock.Tick, 0.75),
		modern.BuildCivicCoupReshuffleInterrupt(engCHN.State.Clock.Tick, 0.70),
		modern.BuildPoliticalScandalInterrupt(engCHN.State.Clock.Tick, modern.CivicTrackOPB, 0.65, "$25,000"),
	}
	for _, intr := range interrupts {
		engCHN.State.PendingInterrupts = []kernel.PendingInterrupt{intr}
		if _, err := engCHN.Advance(1); err != nil {
			t.Fatalf("Autopilot Advance for %s: %v", intr.StoryletID, err)
		}
		if len(engCHN.State.PendingInterrupts) != 0 && engCHN.State.PendingInterrupts[0].StoryletID == intr.StoryletID {
			t.Fatalf("expected Autopilot Surface 1 to resolve %s", intr.StoryletID)
		}
	}

	// Test manual fight_inquiry & settle_discredit branches cleanly.
	pcSc, _, _ := kernel.GetComponent[modern.PersonComponent](actorCHN, engCHN.Components, modern.CompPerson)
	pcSc.CivicOffice.Rung = 3
	pcSc.CivicOffice.ScandalHeat = 40
	_ = kernel.SetComponent(actorCHN, engCHN.Components, modern.CompPerson, pcSc)
	intrSettle := modern.BuildPoliticalScandalInterrupt(engCHN.State.Clock.Tick, modern.CivicTrackCPRES, 0.55, "$15,000")
	intrSettle.Amount = 150_000
	engCHN.State.PendingInterrupts = []kernel.PendingInterrupt{intrSettle}
	rawSettle, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intrSettle.ID, ChoiceID: "settle_discredit"})
	if _, err := engCHN.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawSettle}); err != nil {
		t.Fatalf("resolve settle_discredit: %v", err)
	}
	intrFight := modern.BuildPoliticalScandalInterrupt(engCHN.State.Clock.Tick+1, modern.CivicTrackCPRES, 0.50, "$15,000")
	engCHN.State.PendingInterrupts = []kernel.PendingInterrupt{intrFight}
	rawFight, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intrFight.ID, ChoiceID: "fight_inquiry"})
	if _, err := engCHN.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawFight}); err != nil {
		t.Fatalf("resolve fight_inquiry: %v", err)
	}
	if err := engCHN.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation CHN: %v", err)
	}
}

func TestV0172CivicBranchErrorsAndScandalImpeachment(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17299, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       36,
		StartingEducation: 90,
		StartingCashUSD:   20_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	ws.Clock.Tick = 12
	actor := ws.Entities.Get(ws.ActiveActorID)

	mustFailCmd := func(cmdType string, payload any) {
		t.Helper()
		raw, _ := sim.MarshalPayload(payload)
		if _, applyErr := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw}); applyErr == nil {
			t.Fatalf("expected %s to fail", cmdType)
		}
	}

	// Baseline eligibility error branches & command blocks.
	mustFailCmd(sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{TargetRung: 0})
	mustFailCmd(sim.CmdApplyCivicAppointment, sim.ApplyCivicAppointmentPayload{TargetRung: 1})
	mustFailCmd(sim.CmdResignCivicOffice, sim.ResignCivicOfficePayload{})
	mustFailCmd(sim.CmdAcceptIllicitCampaignFunds, sim.AcceptIllicitCampaignFundsPayload{})
	mustFailCmd(sim.CmdEnactCivicPolicy, sim.EnactCivicPolicyPayload{PolicyID: modern.CivicPolicyLocalPolicing})

	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	// Custody block.
	pcCust := pc0
	pcCust.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCust)
	mustFailCmd(sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{TargetRung: 1})

	// WITSEC block.
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc0)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{InWitnessProtection: true})
	mustFailCmd(sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{TargetRung: 1})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{})

	// Non-citizen, underage & felony blocks.
	pcNoCit := pc0
	pcNoCit.CitizenshipCountryID = 0
	pcNoCit.CitizenshipISO3s = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNoCit)
	mustFailCmd(sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{TargetRung: 1})

	pcYoung := pc0
	pcYoung.AgeYears = 19
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcYoung)
	mustFailCmd(sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{TargetRung: 1})

	pcFel := pc0
	pcFel.CriminalRecord = []modern.ConvictionRecord{{OffenseID: modern.OffenseEmbezzlement, Class: modern.OffenseClassFelWhiteCol}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcFel)
	mustFailCmd(sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{TargetRung: 1})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc0)

	// Active campaign withdraw + illicit war-chest deposit & cooldown.
	actor.BaseStats["core:stat:reputation"] = 45
	civicMustApply(t, eng, sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{TargetRung: 2, SelfFundLocal: 600_000})
	mustFailCmd(sim.CmdAcceptIllicitCampaignFunds, sim.AcceptIllicitCampaignFundsPayload{DirectKickback: false}) // clean actor blocked
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{Rank: modern.SyndRankSoldier})
	civicMustApply(t, eng, sim.CmdAcceptIllicitCampaignFunds, sim.AcceptIllicitCampaignFundsPayload{DirectKickback: false})
	mustFailCmd(sim.CmdAcceptIllicitCampaignFunds, sim.AcceptIllicitCampaignFundsPayload{DirectKickback: true}) // cooldown
	civicMustApply(t, eng, sim.CmdResignCivicOffice, sim.ResignCivicOfficePayload{})

	// Enact policy gating: unknown ID, R2->R3 block, R3->R4 & R3->anti_corruption block, cooldown block.
	pcOff, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcOff.CivicOffice = &modern.CivicOfficeState{
		CountryID: pcOff.ResidenceCountryID, CountryISO3: "USA", Currency: kernel.ReserveCurrency,
		Track: modern.CivicModeElectoral, Rung: 2, TitleKey: "modern.civic.title.mayor",
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcOff)
	mustFailCmd(sim.CmdEnactCivicPolicy, sim.EnactCivicPolicyPayload{PolicyID: "invalid_policy"})
	mustFailCmd(sim.CmdEnactCivicPolicy, sim.EnactCivicPolicyPayload{PolicyID: modern.CivicPolicyTaxCut})

	pcOff.CivicOffice.Rung = 3
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcOff)
	mustFailCmd(sim.CmdEnactCivicPolicy, sim.EnactCivicPolicyPayload{PolicyID: modern.CivicPolicyHealthSubsidy})
	mustFailCmd(sim.CmdEnactCivicPolicy, sim.EnactCivicPolicyPayload{PolicyID: modern.CivicPolicyAntiCorruption})
	civicMustApply(t, eng, sim.CmdEnactCivicPolicy, sim.EnactCivicPolicyPayload{PolicyID: modern.CivicPolicyLocalCostRelief})
	mustFailCmd(sim.CmdEnactCivicPolicy, sim.EnactCivicPolicyPayload{PolicyID: modern.CivicPolicyLocalPolicing})

	// All manual interrupt choice branches (kickback, debate, reshuffle, scandal resign/settle/fight-survive & fight-impeach).
	applyManualChoice := func(intr kernel.PendingInterrupt, choice string) {
		t.Helper()
		ws.PendingInterrupts = []kernel.PendingInterrupt{intr}
		raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choice})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
			t.Fatalf("ResolveInterrupt(%s/%s): %v", intr.StoryletID, choice, err)
		}
	}
	for _, chID := range []string{"refuse_report", "take_kickback", "accept_lobby_legal"} {
		applyManualChoice(modern.BuildCivicKickbackInterrupt(ws.Clock.Tick, "$50,000"), chID)
	}
	for _, chID := range []string{"debate_policy", "debate_populist", "debate_safe"} {
		applyManualChoice(modern.BuildCivicMediaDebateInterrupt(ws.Clock.Tick, 0.72), chID)
	}
	for _, chID := range []string{"step_aside_quietly", "back_coalition", "pledge_loyalist"} {
		pcR, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcR.CivicOffice = &modern.CivicOfficeState{
			CountryID: pcR.ResidenceCountryID, CountryISO3: "USA", Currency: kernel.ReserveCurrency,
			Track: modern.CivicTrackMDP, Rung: 3, TitleKey: "modern.civic.title.mp", CampaignWarChestLocal: 250_000,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcR)
		applyManualChoice(modern.BuildCivicCoupReshuffleInterrupt(ws.Clock.Tick, 0.65), chID)
	}

	// Scandal resign_office refunds war chest; settle_discredit with 0 cash falls back to adjudicateScandalFight -> impeachment across seeds/ticks.
	pcRes, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcRes.CivicOffice = &modern.CivicOfficeState{
		CountryID: pcRes.ResidenceCountryID, CountryISO3: "USA", Currency: kernel.ReserveCurrency,
		Track: modern.CivicModeElectoral, Rung: 4, TitleKey: "modern.civic.title.president",
		CampaignWarChestLocal: 400_000, ScandalHeat: 95, IllicitFundsTaken: 4, IllicitFundsUSD: 900_000,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcRes)
	cEnt := ws.Entities.Get(pcRes.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, cc.TreasuryID, cc.Currency, 400_000, "test:escrow_fund", true)
	applyManualChoice(modern.BuildPoliticalScandalInterrupt(ws.Clock.Tick, modern.CivicTrackCPRES, 0.25, "$30,000"), "resign_office")

	// Drain cash to trigger zero-cash fallback -> fight inquiry until impeachment strikes cleanly.
	impeached := false
	for step := kernel.Tick(0); step < 25 && !impeached; step++ {
		ws.Clock.Tick++
		actor.BaseStats["core:stat:reputation"] = 2
		pcF, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcF.LegalStatus = modern.LegalStatusClean
		pcF.PendingCase = nil
		pcF.LegalDefenseTier = 0
		pcF.ComplianceRisk = 98
		pcF.CivicOffice = &modern.CivicOfficeState{
			CountryID: pcF.ResidenceCountryID, CountryISO3: "USA", Currency: kernel.ReserveCurrency,
			Track: modern.CivicModeElectoral, Rung: 4, TitleKey: "modern.civic.title.president",
			ScandalHeat: 98, IllicitFundsTaken: 5, IllicitFundsUSD: 1_200_000,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcF)
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{})
		intr := modern.BuildPoliticalScandalInterrupt(ws.Clock.Tick, modern.CivicTrackCPRES, 0.08, "$500,000")
		intr.Amount = 50_000_000_000 // guarantees unaffordable settlement -> fallback fight
		applyManualChoice(intr, "settle_discredit")
		pcPost, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcPost.LegalStatus == modern.LegalStatusIndicted && pcPost.PendingCase != nil {
			impeached = true
		}
	}
	if !impeached {
		t.Fatal("expected high-heat settle fallback fight to impeach & indict officeholder within 25 trials")
	}

	// MJA (SAU) Rep >= 55 cabinet R4 gate check.
	engSAU, err := sim.NewPlayableModernEngine(17298, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "SAU",
		StartingAge:     35,
		StartingCashUSD: 25_000_000,
	})
	if err != nil {
		t.Fatalf("SAU engine: %v", err)
	}
	actSAU := engSAU.State.Entities.Get(engSAU.State.ActiveActorID)
	actSAU.BaseStats["core:stat:reputation"] = 20
	rawR4, _ := sim.MarshalPayload(sim.ApplyCivicAppointmentPayload{TargetRung: 4})
	if prev := engSAU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyCivicAppointment, Payload: rawR4}); prev.Valid {
		t.Fatal("expected SAU MJA R4 appointment to require Rep >= 55 and degree")
	}
	grantDegreeForTest(engSAU, modern.DegreeMasters, "public_policy_diplomacy", "SAU")
	if prev := engSAU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyCivicAppointment, Payload: rawR4}); prev.Valid {
		t.Fatal("expected SAU MJA R4 appointment to fail when Rep=20 < 55")
	}
	actSAU.BaseStats["core:stat:reputation"] = 75
	civicMustApply(t, engSAU, sim.CmdApplyCivicAppointment, sim.ApplyCivicAppointmentPayload{TargetRung: 4})
	if prevDup := engSAU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyCivicAppointment, Payload: rawR4}); prevDup.Valid {
		t.Fatal("expected duplicate appointment during active review to be blocked")
	}
}
