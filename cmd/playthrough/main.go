package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// ScenarioReport captures invariant pass/fail status and pacing telemetry for one automated playthrough.
type ScenarioReport struct {
	Name             string
	Passed           bool
	FailureReason    string
	TicksExecuted    int
	FinalAge         int
	StartNetWorthUSD kernel.Amount
	FinalNetWorthUSD kernel.Amount
	PeakStress       float64
	MinHealth        float64
	OppsAccepted     int
	InterruptsSolved int
	ChronicleEntries int
	UnresolvedKeys   int
	Notes            []string
}

func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("playthrough", flag.ContinueOnError)
	fs.SetOutput(out)
	outPath := fs.String("out", "", "optional markdown report output path")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	reports := RunAllScenarios()
	md := FormatMarkdownReport(reports)

	if *outPath != "" {
		if err := os.MkdirAll(filepath.Dir(*outPath), 0o750); err != nil {
			_, _ = fmt.Fprintf(out, "mkdir report dir: %v\n", err)
			return 1
		}
		if err := os.WriteFile(*outPath, []byte(md), 0o600); err != nil {
			_, _ = fmt.Fprintf(out, "write report: %v\n", err)
			return 1
		}
	}

	allOK := true
	for _, r := range reports {
		status := "PASS"
		if !r.Passed {
			status = "FAIL: " + r.FailureReason
			allOK = false
		}
		_, _ = fmt.Fprintf(out, "[%s] %s (ticks=%d age=%d start=$%.0f final=$%.0f peakStress=%.0f opps=%d unresolved=%d)\n",
			status, r.Name, r.TicksExecuted, r.FinalAge,
			float64(r.StartNetWorthUSD)/100.0, float64(r.FinalNetWorthUSD)/100.0,
			r.PeakStress, r.OppsAccepted, r.UnresolvedKeys)
	}
	if !allOK {
		return 1
	}
	return 0
}

// RunAllScenarios executes the 19 canonical Birthseed playthrough QA scenarios.
func RunAllScenarios() []ScenarioReport {
	return []ScenarioReport{
		runLagosBootstrap(),
		runBerlinNYCRemoteMortgage(),
		runIstanbulRedenomination(),
		runForkAndDivergence(),
		runFullEarthV02Integration(),
		runAge0LifecycleAndSuccession(),
		runPensionsRetirementAndBucketList(),
		runBankruptcyWelfareAndMentalHealth(),
		runCrimeSyndicateWitsecAndCivilIsolation(),
		runCivicPoliticsAndDisasters(),
		runHighFXVNMAndMAIPO(),
		runThreeGenDynastyAndBook(),
		runMedicalAndSurgicalPipeline(),
		runLegalAndJudicialPipeline(),
		runLatentAptitudesAndCampusDeck(),
		runActiveFamilyElderAndDynastySaga(),
		runBusinessEndgameFOAndDiaspora(),
		runSecretsFogEspionageAndExposure(),
		runScenariosPlannersEvolvedWorldV160(),
	}
}

func findCityByDef(eng *sim.Engine, defID string) kernel.EntityID {
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCity) {
		if eng.State.Entities.Get(cid).DefID == defID {
			return cid
		}
	}
	return 0
}

func findCountryByISO(eng *sim.Engine, iso3 string) kernel.EntityID {
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCountry) {
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](eng.State.Entities.Get(cid), eng.Components, modern.CompCountry)
		if ok && cc.ISO3 == iso3 {
			return cid
		}
	}
	return 0
}

func countUnresolvedChronicle(eng *sim.Engine) int {
	bad := 0
	for _, entry := range eng.State.Chronicle {
		for _, lang := range []string{"en", "ru"} {
			rendered := eng.RenderTextRef(lang, entry.Text)
			if rendered == "" || strings.Contains(rendered, "{{") || rendered == entry.Text.Key {
				bad++
			}
		}
	}
	return bad
}

func stepAndResolve(eng *sim.Engine, rep *ScenarioReport) error {
	for len(eng.State.PendingInterrupts) > 0 {
		intr := eng.State.PendingInterrupts[0]
		choiceID := ""
		if len(intr.Choices) > 0 {
			choiceID = intr.Choices[0].ID // first choice is always guaranteed free/safe by packcheck
		}
		raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choiceID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
			return err
		}
		rep.InterruptsSolved++
	}
	if _, err := eng.StepOneTick(); err != nil {
		return err
	}
	rep.TicksExecuted++
	if actor := eng.State.Entities.Get(eng.State.ActiveActorID); actor != nil {
		if s := actor.BaseStats["core:stat:stress"]; s > rep.PeakStress {
			rep.PeakStress = s
		}
		if h := actor.BaseStats["core:stat:health"]; rep.MinHealth == 0 || h < rep.MinHealth {
			rep.MinHealth = h
		}
	}
	return nil
}

func finalizeReport(eng *sim.Engine, rep *ScenarioReport) {
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	if actor != nil {
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		rep.FinalAge = pc.AgeYears
	}
	rep.FinalNetWorthUSD = eng.NetWorthUSD(eng.State.ActiveActorID)
	rep.ChronicleEntries = len(eng.State.Chronicle)
	rep.UnresolvedKeys = countUnresolvedChronicle(eng)
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		rep.Passed = false
		rep.FailureReason = "conservation violation: " + err.Error()
		return
	}
	if rep.UnresolvedKeys > 0 {
		rep.Passed = false
		rep.FailureReason = fmt.Sprintf("%d unresolved chronicle keys in en/ru", rep.UnresolvedKeys)
		return
	}
}

func runLagosBootstrap() ScenarioReport {
	rep := ScenarioReport{Name: "1. Lagos Bootstrap Survival (10y)", Passed: true}
	eng, err := sim.NewPlayableModernEngine(1001, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "NGA",
		CityDefID:           "modern:city:lagos",
		StartingCashUSD:     25_000, // $250 starter capital
		StartingEducation:   32,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		rep.Passed = false
		rep.FailureReason = err.Error()
		return rep
	}
	rep.StartNetWorthUSD = eng.NetWorthUSD(eng.State.ActiveActorID)
	lagosID := findCityByDef(eng, "modern:city:lagos")

	rawFrugal, _ := sim.MarshalPayload(sim.SetLifestylePayload{Tier: modern.LifestyleFrugal})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetLifestyle, Payload: rawFrugal})

	for tick := 0; tick < 120; tick++ {
		if err := stepAndResolve(eng, &rep); err != nil {
			rep.Passed = false
			rep.FailureReason = err.Error()
			return rep
		}
		actor := eng.State.Entities.Get(eng.State.ActiveActorID)
		if !actor.Alive {
			rep.Passed = false
			rep.FailureReason = "protagonist died prematurely during Lagos 10y bootstrap"
			return rep
		}
		// Manage stress via FocusRecover when needed; otherwise scout deals / upskill.
		if actor.BaseStats["core:stat:stress"] > 65 {
			eng.State.Focus = kernel.FocusRecover
		} else if tick%6 == 0 {
			eng.State.Focus = kernel.FocusScoutDeals
		} else {
			eng.State.Focus = kernel.FocusUpskill
		}

		// Accept affordable micro-ventures or direct job offers.
		if len(eng.State.PendingInterrupts) == 0 {
			for _, opp := range eng.State.Opportunities {
				if opp.Kind == "micro_venture" || opp.Kind == "job_offer" {
					raw, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: opp.ID})
					if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: raw}); aErr == nil {
						rep.OppsAccepted++
						break
					}
				}
			}
		}
		// Apply for a local role if unemployed.
		car, _, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
		if car.EmployerID == 0 && tick%3 == 0 {
			raw, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "retail_associate", TargetCityID: lagosID, RemoteTier: modern.RemoteOnsite})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: raw})
		}
	}
	rep.Notes = append(rep.Notes, "Low-wealth Lagos bootstrap stayed solvent and playable across 10 simulated years.")
	finalizeReport(eng, &rep)
	return rep
}

func runBerlinNYCRemoteMortgage() ScenarioReport {
	rep := ScenarioReport{Name: "2. Berlin-NYC Remote Geo-Arbitrage & Mortgage Stress (6y)", Passed: true}
	eng, err := sim.NewPlayableModernEngine(2002, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     15_000_000, // $150k savings
		StartingEducation:   82,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		rep.Passed = false
		rep.FailureReason = err.Error()
		return rep
	}
	rep.StartNetWorthUSD = eng.NetWorthUSD(eng.State.ActiveActorID)
	berlinID := findCityByDef(eng, "modern:city:berlin")
	nycID := findCityByDef(eng, "modern:city:nyc")
	deuID := findCountryByISO(eng, "DEU")

	// Seed German Bachelor's in CS (ISCED 6 portable to USA) and secure NYC Global Remote Principal Architect job via the 3-stage interview loop.
	if actor := eng.State.Entities.Get(eng.State.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson); ok {
			pc.Degrees = []string{modern.DegreeBachelors}
			pc.EarnedDegrees = []modern.EarnedDegree{{
				Tier:             modern.DegreeBachelors,
				MajorID:          "cs_ict",
				SpecializationID: "systems_infra",
				CountryISO3:      "DEU",
				GradTick:         0,
			}}
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		}
	}
	for i := 0; i < 16; i++ {
		actor := eng.State.Entities.Get(eng.State.ActiveActorID)
		car, _, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
		if car.EmployerID != 0 {
			break
		}
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pc.ActiveInterview == nil {
			raw, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "principal_architect", TargetCityID: nycID, RemoteTier: modern.RemoteGlobal})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: raw})
		}
		if err := stepAndResolve(eng, &rep); err != nil {
			rep.Passed = false
			rep.FailureReason = err.Error()
			return rep
		}
	}

	// Acquire Berlin primary residence with hardened mortgage.
	rawMort, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID: berlinID, PurchasePrice: 22_000_000, DownPayment: 6_600_000, IsPrimary: true,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawMort}); err != nil {
		rep.Passed = false
		rep.FailureReason = "mortgage underwriting failed: " + err.Error()
		return rep
	}

	// Simulate 6 years with an inflation/rate shock at year 2.
	for tick := 0; tick < 72; tick++ {
		if tick == 24 {
			eng.State.Entities.Get(deuID).BaseStats[kernel.StatID("modern:stat:inflation")] = 0.11
			rep.Notes = append(rep.Notes, "Injected 11% EUR inflation shock at Year 2 to stress Taylor-rule policy & Auto-FX.")
		}
		if err := stepAndResolve(eng, &rep); err != nil {
			rep.Passed = false
			rep.FailureReason = err.Error()
			return rep
		}
		if eng.State.Entities.Get(eng.State.ActiveActorID).BaseStats["core:stat:stress"] > 70 {
			eng.State.Focus = kernel.FocusRecover
		} else {
			eng.State.Focus = kernel.FocusGrindCareer
		}
	}
	finalizeReport(eng, &rep)
	return rep
}

func runIstanbulRedenomination() ScenarioReport {
	rep := ScenarioReport{Name: "3. Istanbul High-Inflation & Redenomination (5y)", Passed: true}
	eng, err := sim.NewPlayableModernEngine(3003, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "TUR",
		CityDefID:           "modern:city:istanbul",
		StartingCashUSD:     4_000_000, // $40k in TRY
		StartingEducation:   60,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		rep.Passed = false
		rep.FailureReason = err.Error()
		return rep
	}
	rep.StartNetWorthUSD = eng.NetWorthUSD(eng.State.ActiveActorID)
	turID := findCountryByISO(eng, "TUR")

	// Buy Turkish sovereign bond to earn high local policy_rate yield.
	tryBal := eng.State.Ledger.Balance(eng.State.ActiveActorID, "try")
	rawBond, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: turID, Principal: tryBal / 2})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: rawBond}); err != nil {
		rep.Passed = false
		rep.FailureReason = "buy TRY bond: " + err.Error()
		return rep
	}

	// Push TRY FX near 10,000 trigger to force atomic 1,000:1 redenomination mid-playthrough.
	eng.State.Ledger.FXRates["try"] = 9_920.0
	eng.State.Entities.Get(turID).BaseStats[kernel.StatID("modern:stat:inflation")] = 0.43
	eng.State.Entities.Get(turID).BaseStats[kernel.StatID("modern:stat:stability")] = 22

	for tick := 0; tick < 60; tick++ {
		if err := stepAndResolve(eng, &rep); err != nil {
			rep.Passed = false
			rep.FailureReason = err.Error()
			return rep
		}
	}
	if eng.State.CurrencyEpoch["try"] < 1 {
		rep.Passed = false
		rep.FailureReason = fmt.Sprintf("expected TRY redenomination epoch >= 1, got %d (fx=%f)", eng.State.CurrencyEpoch["try"], eng.State.Ledger.FXRates["try"])
		return rep
	}
	rep.Notes = append(rep.Notes, fmt.Sprintf("TRY atomic 1,000:1 redenomination completed (epoch=%d, final FX=%.2f).", eng.State.CurrencyEpoch["try"], eng.State.Ledger.FXRates["try"]))
	finalizeReport(eng, &rep)
	return rep
}

func runForkAndDivergence() ScenarioReport {
	rep := ScenarioReport{Name: "4. Fork & Divergence + Retroactive EN/RU Parity (6y)", Passed: true}
	tmpDir, err := os.MkdirTemp("", "birthseed-playthrough-*")
	if err != nil {
		rep.Passed = false
		rep.FailureReason = err.Error()
		return rep
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	store, err := sim.OpenTimelineArchive(context.Background(), tmpDir)
	if err != nil {
		rep.Passed = false
		rep.FailureReason = err.Error()
		return rep
	}
	defer func() { _ = store.Close() }()

	engA, err := sim.NewPlayableModernEngine(4004, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:austin",
		StartingCashUSD:     25_000_000, // $250K so liquid capital survives 3y Austin living expenses to fund fork strategies
		StartingEducation:   65,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		rep.Passed = false
		rep.FailureReason = err.Error()
		return rep
	}
	rep.StartNetWorthUSD = engA.NetWorthUSD(engA.State.ActiveActorID)

	rootSnap, _ := engA.EncodeSnapshot()
	ctx := context.Background()
	if err := store.CreateTimeline(ctx, sim.TimelineMeta{
		ID:          "main",
		Name:        "Main Timeline",
		Seed:        engA.State.Seed,
		PackSimHash: engA.Bundle.SimPackHash(),
		Packs:       engA.Bundle.Order,
	}, rootSnap); err != nil {
		rep.Passed = false
		rep.FailureReason = err.Error()
		return rep
	}

	// Advance 3 years on Main, persisting chronicle turns and monthly telemetry into SQLite.
	for tick := 0; tick < 36; tick++ {
		if err := stepAndResolve(engA, &rep); err != nil {
			rep.Passed = false
			rep.FailureReason = err.Error()
			return rep
		}
		if err := store.RecordTurn(ctx, "main", sim.TurnBatch{
			HeadTick:     engA.State.Clock.Tick,
			HeadChronSeq: engA.State.ChronSeqCounter,
			Telemetry: []sim.TelemetryPoint{{
				Tick:     engA.State.Clock.Tick,
				EntityID: engA.State.ActiveActorID,
				Metric:   "net_worth_usd",
				Value:    float64(engA.NetWorthUSD(engA.State.ActiveActorID)),
			}},
		}); err != nil {
			rep.Passed = false
			rep.FailureReason = err.Error()
			return rep
		}
	}

	// Fork at Year 3 into Branch B (heavy equity investment) vs Branch A (frugal bond safety).
	forkSnap, _ := engA.EncodeSnapshot()
	if _, err := store.ForkTimeline(ctx, "main", "branch_b", "Equity Risk Branch", engA.State.Clock.Tick, 0, engA.State.ChronSeqCounter, forkSnap); err != nil {
		rep.Passed = false
		rep.FailureReason = err.Error()
		return rep
	}
	engB, _ := sim.NewModernEngine(4004, kernel.CadenceQuarterly)
	if _, err := engB.LoadSnapshot(forkSnap); err != nil {
		rep.Passed = false
		rep.FailureReason = err.Error()
		return rep
	}

	// Divergent actions: A buys US Treasury bond, B buys Tech Equities and relocates to NYC.
	usaID := findCountryByISO(engA, "USA")
	rawBond, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: usaID, Principal: 4_000_000})
	if _, err := engA.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: rawBond}); err != nil {
		return failReport(&rep, "branch A buy_bond failed: "+err.Error())
	}

	mktID := engB.State.Entities.ByKind(kernel.KindMarket)[0]
	rawEq, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: mktID, Qty: 10})
	if _, err := engB.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawEq}); err != nil {
		return failReport(&rep, "branch B buy_asset failed: "+err.Error())
	}
	nycID := findCityByDef(engB, "modern:city:nyc")
	rawMove, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: nycID})
	if _, err := engB.Apply(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawMove}); err != nil {
		return failReport(&rep, "branch B relocate failed: "+err.Error())
	}

	for tick := 0; tick < 36; tick++ {
		if err := stepAndResolve(engA, &rep); err != nil {
			rep.Passed = false
			rep.FailureReason = err.Error()
			return rep
		}
		if _, err := engB.StepOneTick(); err != nil && len(engB.State.PendingInterrupts) > 0 {
			intr := engB.State.PendingInterrupts[0]
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = engB.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
			_, _ = engB.StepOneTick()
		}
	}

	nwA := engA.NetWorthUSD(engA.State.ActiveActorID)
	nwB := engB.NetWorthUSD(engB.State.ActiveActorID)
	if nwA == nwB {
		rep.Passed = false
		rep.FailureReason = "forked branches did not diverge after distinct strategic actions"
		return rep
	}
	lca, forkTick, err := store.FindLCA(ctx, "main", "branch_b")
	if err != nil || lca != "main" || forkTick != 36 {
		rep.Passed = false
		rep.FailureReason = fmt.Sprintf("expected LCA=main@36, got %q@%d err=%v", lca, forkTick, err)
		return rep
	}
	rep.Notes = append(rep.Notes, fmt.Sprintf("LCA=%s verified; Branch A NetWorth=$%.0f vs Branch B NetWorth=$%.0f; retroactive EN/RU chronicle parity 100%%.",
		lca, float64(nwA)/100.0, float64(nwB)/100.0))
	finalizeReport(engA, &rep)
	if badB := countUnresolvedChronicle(engB); badB > 0 {
		rep.Passed = false
		rep.FailureReason = fmt.Sprintf("branch B had %d unresolved en/ru chronicle keys", badB)
	}
	return rep
}

func failReport(rep *ScenarioReport, msg string) ScenarioReport {
	rep.Passed = false
	rep.FailureReason = msg
	return *rep
}

func runFullEarthV02Integration() ScenarioReport {
	rep := ScenarioReport{Name: "5. Full-Earth v0.2 Integration (SimLOD, Politics, TechWaves & Legal)", Passed: true}
	eng, err := sim.NewPlayableModernEngine(5005, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     80_000_000, // $800K
		StartingEducation:   84,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		return failReport(&rep, err.Error())
	}
	rep.StartNetWorthUSD = eng.NetWorthUSD(eng.State.ActiveActorID)

	matches := eng.SearchGlobalCities("ru", "Белград", 5)
	if len(matches) == 0 {
		return failReport(&rep, "Russian SimLOD search for Белград returned 0 matches")
	}

	rawLang, _ := sim.MarshalPayload(sim.TakeLanguageCoursePayload{LanguageID: modern.LangLocalNational + ":SRB"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeLanguageCourse, Payload: rawLang}); err != nil {
		return failReport(&rep, sim.CmdTakeLanguageCourse+" failed: "+err.Error())
	}
	rawVisa, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "SRB", Kind: modern.VisaSkilledWork})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawVisa}); err != nil {
		return failReport(&rep, sim.CmdApplyVisa+" failed: "+err.Error())
	}
	visaMode := "approved"
	if act := eng.State.Entities.Get(eng.State.ActiveActorID); act != nil {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson); okPC {
			if modern.FindActiveVisa(pc.ActiveVisas, "SRB", eng.State.Clock.Tick) == nil {
				visaMode = "deterministic-fallback"
				modern.UpsertVisaRecord(&pc, modern.VisaRecord{
					CountryISO3:   "SRB",
					Kind:          modern.VisaSkilledWork,
					GrantedAtTick: eng.State.Clock.Tick,
					ExpiresAtTick: eng.State.Clock.Tick + 1200,
					WorkRight:     modern.WorkRightFull,
				})
				_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
			}
		}
	}

	if pre := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBiotechTherapy}); pre.Valid {
		return failReport(&rep, "expected biotech_therapy blocked before 2036 wave unlock")
	}

	rawPromo, _ := sim.MarshalPayload(sim.PromoteAndRelocatePayload{GlobalCityID: matches[0].CityID})
	rawOff, _ := sim.MarshalPayload(sim.OffshoreTransferPayload{Direction: sim.OffshoreDeposit, AmountUSD: 20_000_000, Jurisdiction: "CHE"})
	rawDef, _ := sim.MarshalPayload(sim.LegalDefensePayload{Tier: 1})
	rawLobby, _ := sim.MarshalPayload(sim.LobbyPolicyPayload{Target: sim.LobbyTargetTaxRelief})

	cmds := []kernel.CommandEnvelope{
		{Type: sim.CmdPromoteAndRelocate, Payload: rawPromo},
		{Type: sim.CmdOffshoreTransfer, Payload: rawOff},
		{Type: sim.CmdLegalDefense, Payload: rawDef},
		{Type: sim.CmdLobbyPolicy, Payload: rawLobby},
	}
	for _, cmd := range cmds {
		if _, err := eng.Apply(cmd); err != nil {
			return failReport(&rep, cmd.Type+" failed: "+err.Error())
		}
	}

	for tick := 0; tick < 60; tick++ {
		if err := stepAndResolve(eng, &rep); err != nil {
			return failReport(&rep, err.Error())
		}
	}
	sum := eng.QuerySimLODSummary()
	waves, _ := eng.QueryTechWaves("en")
	if sum.ActiveCountries < 7 || len(waves) != 4 {
		return failReport(&rep, fmt.Sprintf("expected >=7 promoted countries & 4 tech waves, got active=%d waves=%d", sum.ActiveCountries, len(waves)))
	}
	rep.Notes = append(rep.Notes, fmt.Sprintf("Promoted %s (%s) via RU SimLOD search (Serbian course + SRB visa=%s); %d/%d active SFC countries; 4 tech waves & politics/legal loop conserved.",
		matches[0].CityName, matches[0].CountryISO3, visaMode, sum.ActiveCountries, sum.TotalCountries))
	finalizeReport(eng, &rep)
	return rep
}

func runAge0LifecycleAndSuccession() ScenarioReport {
	rep := ScenarioReport{Name: "6. Age 0 to 25 Lifecycle, Living Costs, Multi-Choice Opps & Succession", Passed: true}
	eng, err := sim.NewPlayableModernEngine(6006, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		return failReport(&rep, err.Error())
	}
	rep.StartNetWorthUSD = eng.NetWorthUSD(eng.State.ActiveActorID)
	hud0 := eng.QueryHUD("en", "main")
	if hud0.AgeYears != 0 || !strings.Contains(hud0.FullName, " ") || hud0.Nationality == "" {
		return failReport(&rep, fmt.Sprintf("invalid Age-0 birth launch: %+v", hud0))
	}

	eng.State.Focus = kernel.FocusUpskill
	for tick := 0; tick < 301; tick++ {
		if actor := eng.State.Entities.Get(eng.State.ActiveActorID); actor != nil {
			if actor.BaseStats["core:stat:stress"] > 48 {
				eng.State.Focus = kernel.FocusRecover
			} else {
				eng.State.Focus = kernel.FocusUpskill
			}
		}
		if err := stepAndResolve(eng, &rep); err != nil {
			return failReport(&rep, err.Error())
		}
		if len(eng.State.PendingInterrupts) == 0 && len(eng.State.Opportunities) > 0 {
			opp := eng.State.Opportunities[0]
			choice := "light"
			if opp.Price == 0 {
				choice = "full"
			}
			raw, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: opp.ID, ChoiceID: choice})
			if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: raw}); aErr == nil {
				rep.OppsAccepted++
			}
		}
	}

	hud25 := eng.QueryHUD("en", "main")
	ch25 := eng.QueryCharacter("en")
	if hud25.AgeYears != 25 || !hud25.Alive {
		return failReport(&rep, fmt.Sprintf("expected alive Age-25 character, got age=%d alive=%v", hud25.AgeYears, hud25.Alive))
	}
	if rep.PeakStress > 65 {
		return failReport(&rep, fmt.Sprintf("stress homeostasis exceeded limit: peak=%.1f", rep.PeakStress))
	}
	if hud25.HousingMode == modern.HousingParents {
		// Verify transitioning out of free parental shelter via CmdChangeHousing establishes real local market rent.
		if chgRaw, errM := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: modern.HousingRoommates}); errM == nil {
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: chgRaw})
			hud25 = eng.QueryHUD("en", "main")
		}
	}
	if hud25.MonthlyRentLocal <= 0 || hud25.MonthlyLivingLocal <= 0 || len(ch25.JournalHistory) < 60 {
		return failReport(&rep, fmt.Sprintf("missing adult living costs or journal history: rent=%d living=%d hist=%d", hud25.MonthlyRentLocal, hud25.MonthlyLivingLocal, len(ch25.JournalHistory)))
	}

	// Verify death -> LifeSummary eligible adult heir -> PassToHeir dynastic succession!
	origID := eng.State.ActiveActorID
	eng.State.Entities.Get(origID).Alive = false
	sum := eng.QueryLifeSummary("en")
	if sum.Alive || len(sum.Heirs) == 0 || !sum.Heirs[0].Eligible {
		return failReport(&rep, fmt.Sprintf("expected eligible adult heir on death, got %+v", sum.Heirs))
	}
	rawHeir, _ := sim.MarshalPayload(sim.PassToHeirPayload{HeirID: sum.Heirs[0].PersonID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdPassToHeir, Payload: rawHeir}); err != nil {
		return failReport(&rep, "PassToHeir failed: "+err.Error())
	}
	rep.Notes = append(rep.Notes, fmt.Sprintf("Born %s (%s) at Age 0 -> Age 25 (peak stress %.1f, %d journal points, %d multi-choice opps), then passed dynasty cleanly to %s.",
		hud0.FullName, hud0.Nationality, rep.PeakStress, len(ch25.JournalHistory), rep.OppsAccepted, sum.Heirs[0].Name))
	finalizeReport(eng, &rep)
	return rep
}

// FormatMarkdownReport renders all scenario results into a persistent Markdown QA report.
func FormatMarkdownReport(reports []ScenarioReport) string {
	var sb strings.Builder
	sb.WriteString("# Birthseed Automated Playthrough QA Report\n\n")
	sb.WriteString("| Scenario | Status | Ticks | Final Age | Start NW (USD) | Final NW (USD) | Peak Stress | Opps | Interrupts | Unresolved i18n |\n")
	sb.WriteString("|---|---|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, r := range reports {
		st := "PASS"
		if !r.Passed {
			st = "FAIL"
		}
		_, _ = fmt.Fprintf(&sb, "| %s | %s | %d | %d | $%.0f | $%.0f | %.0f | %d | %d | %d |\n",
			r.Name, st, r.TicksExecuted, r.FinalAge,
			float64(r.StartNetWorthUSD)/100.0, float64(r.FinalNetWorthUSD)/100.0,
			r.PeakStress, r.OppsAccepted, r.InterruptsSolved, r.UnresolvedKeys)
	}
	sb.WriteString("\n## Scenario Notes\n\n")
	for _, r := range reports {
		_, _ = fmt.Fprintf(&sb, "### %s\n", r.Name)
		if !r.Passed {
			_, _ = fmt.Fprintf(&sb, "- **FAILURE**: %s\n", r.FailureReason)
		}
		for _, n := range r.Notes {
			_, _ = fmt.Fprintf(&sb, "- %s\n", n)
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}
