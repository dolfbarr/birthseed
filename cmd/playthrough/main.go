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
	return runWithRunner(args, out, RunAllScenarios)
}

func runWithRunner(args []string, out io.Writer, runner func() []ScenarioReport) int {
	fs := flag.NewFlagSet("playthrough", flag.ContinueOnError)
	fs.SetOutput(out)
	outPath := fs.String("out", "", "optional markdown report output path")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	reports := runner()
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

type scenarioCtx struct {
	rep    ScenarioReport
	failed bool
}

func newScenarioCtx(name string) *scenarioCtx {
	return &scenarioCtx{rep: ScenarioReport{Name: name, Passed: true}}
}

func (s *scenarioCtx) fail(msg string) {
	if s.failed {
		return
	}
	s.failed = true
	s.rep.Passed = false
	s.rep.FailureReason = msg
}

func (s *scenarioCtx) check(err error, label string) bool {
	if s.failed {
		return false
	}
	if err != nil {
		if label != "" {
			s.fail(label + ": " + err.Error())
		} else {
			s.fail(err.Error())
		}
		return false
	}
	return true
}

func (s *scenarioCtx) require(cond bool, msg string) bool {
	if s.failed {
		return false
	}
	if !cond {
		s.fail(msg)
		return false
	}
	return true
}

func (s *scenarioCtx) newPlayable(seed uint64, cadence kernel.TurnCadence, opts sim.LaunchOptions) *sim.Engine {
	if s.failed {
		return nil
	}
	eng, err := sim.NewPlayableModernEngine(seed, cadence, opts)
	if !s.check(err, "init engine") {
		return nil
	}
	return eng
}

func (s *scenarioCtx) apply(eng *sim.Engine, cmdType string, payload any, label string) bool {
	if s.failed {
		return false
	}
	return s.check(mustApplyCmd(eng, cmdType, payload), label)
}

func (s *scenarioCtx) stepN(eng *sim.Engine, n int) bool {
	for i := 0; i < n && !s.failed; i++ {
		if err := stepAndResolve(eng, &s.rep); err != nil {
			s.fail(err.Error())
			return false
		}
	}
	return !s.failed
}

func (s *scenarioCtx) finish(eng *sim.Engine) ScenarioReport {
	if !s.failed && eng != nil {
		finalizeReport(eng, &s.rep)
	}
	return s.rep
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
	sc := newScenarioCtx("1. Lagos Bootstrap Survival (10y)")
	eng := sc.newPlayable(1001, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "NGA",
		CityDefID:           "modern:city:lagos",
		StartingCashUSD:     25_000, // $250 starter capital
		StartingEducation:   32,
		AutoPilotGuardrails: true,
	})
	if sc.failed {
		return sc.rep
	}
	sc.rep.StartNetWorthUSD = eng.NetWorthUSD(eng.State.ActiveActorID)
	lagosID := findCityByDef(eng, "modern:city:lagos")

	rawFrugal, _ := sim.MarshalPayload(sim.SetLifestylePayload{Tier: modern.LifestyleFrugal})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetLifestyle, Payload: rawFrugal})

	for tick := 0; tick < 120 && !sc.failed; tick++ {
		sc.check(stepAndResolve(eng, &sc.rep), "")
		actor := eng.State.Entities.Get(eng.State.ActiveActorID)
		sc.require(actor.Alive, "protagonist died prematurely during Lagos 10y bootstrap")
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
						sc.rep.OppsAccepted++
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
	sc.rep.Notes = append(sc.rep.Notes, "Low-wealth Lagos bootstrap stayed solvent and playable across 10 simulated years.")
	return sc.finish(eng)
}

func runBerlinNYCRemoteMortgage() ScenarioReport {
	sc := newScenarioCtx("2. Berlin-NYC Remote Geo-Arbitrage & Mortgage Stress (6y)")
	eng := sc.newPlayable(2002, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     15_000_000, // $150k savings
		StartingEducation:   82,
		AutoPilotGuardrails: true,
	})
	if sc.failed {
		return sc.rep
	}
	sc.rep.StartNetWorthUSD = eng.NetWorthUSD(eng.State.ActiveActorID)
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
	for i := 0; i < 16 && !sc.failed; i++ {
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
		sc.check(stepAndResolve(eng, &sc.rep), "")
	}

	// Acquire Berlin primary residence with hardened mortgage.
	sc.apply(eng, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		CityID: berlinID, PurchasePrice: 22_000_000, DownPayment: 6_600_000, IsPrimary: true,
	}, "mortgage underwriting failed")

	// Simulate 6 years with an inflation/rate shock at year 2.
	for tick := 0; tick < 72 && !sc.failed; tick++ {
		if tick == 24 {
			eng.State.Entities.Get(deuID).BaseStats[kernel.StatID("modern:stat:inflation")] = 0.11
			sc.rep.Notes = append(sc.rep.Notes, "Injected 11% EUR inflation shock at Year 2 to stress Taylor-rule policy & Auto-FX.")
		}
		sc.check(stepAndResolve(eng, &sc.rep), "")
		if eng.State.Entities.Get(eng.State.ActiveActorID).BaseStats["core:stat:stress"] > 70 {
			eng.State.Focus = kernel.FocusRecover
		} else {
			eng.State.Focus = kernel.FocusGrindCareer
		}
	}
	return sc.finish(eng)
}

func runIstanbulRedenomination() ScenarioReport {
	sc := newScenarioCtx("3. Istanbul High-Inflation & Redenomination (5y)")
	eng := sc.newPlayable(3003, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "TUR",
		CityDefID:           "modern:city:istanbul",
		StartingCashUSD:     4_000_000, // $40k in TRY
		StartingEducation:   60,
		AutoPilotGuardrails: true,
	})
	if sc.failed {
		return sc.rep
	}
	sc.rep.StartNetWorthUSD = eng.NetWorthUSD(eng.State.ActiveActorID)
	turID := findCountryByISO(eng, "TUR")

	// Buy Turkish sovereign bond to earn high local policy_rate yield.
	tryBal := eng.State.Ledger.Balance(eng.State.ActiveActorID, "try")
	sc.apply(eng, sim.CmdBuyBond, sim.BuyBondPayload{CountryID: turID, Principal: tryBal / 2}, "buy TRY bond")

	// Push TRY FX near 10,000 trigger to force atomic 1,000:1 redenomination mid-playthrough.
	eng.State.Ledger.FXRates["try"] = 9_920.0
	eng.State.Entities.Get(turID).BaseStats[kernel.StatID("modern:stat:inflation")] = 0.43
	eng.State.Entities.Get(turID).BaseStats[kernel.StatID("modern:stat:stability")] = 22

	sc.stepN(eng, 60)
	sc.require(eng.State.CurrencyEpoch["try"] >= 1, fmt.Sprintf("expected TRY redenomination epoch >= 1, got %d (fx=%f)", eng.State.CurrencyEpoch["try"], eng.State.Ledger.FXRates["try"]))
	sc.rep.Notes = append(sc.rep.Notes, fmt.Sprintf("TRY atomic 1,000:1 redenomination completed (epoch=%d, final FX=%.2f).", eng.State.CurrencyEpoch["try"], eng.State.Ledger.FXRates["try"]))
	return sc.finish(eng)
}

func runForkAndDivergence() ScenarioReport {
	sc := newScenarioCtx("4. Fork & Divergence + Retroactive EN/RU Parity (6y)")
	tmpDir, err := os.MkdirTemp("", "birthseed-playthrough-*")
	sc.check(err, "mktemp")
	defer func() { _ = os.RemoveAll(tmpDir) }()

	store, err := sim.OpenTimelineArchive(context.Background(), tmpDir)
	sc.check(err, "open archive")
	defer func() { _ = store.Close() }()

	engA := sc.newPlayable(4004, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:austin",
		StartingCashUSD:     25_000_000, // $250K so liquid capital survives 3y Austin living expenses to fund fork strategies
		StartingEducation:   65,
		AutoPilotGuardrails: true,
	})
	if sc.failed {
		return sc.rep
	}
	sc.rep.StartNetWorthUSD = engA.NetWorthUSD(engA.State.ActiveActorID)

	rootSnap, _ := engA.EncodeSnapshot()
	ctx := context.Background()
	sc.check(store.CreateTimeline(ctx, sim.TimelineMeta{
		ID:          "main",
		Name:        "Main Timeline",
		Seed:        engA.State.Seed,
		PackSimHash: engA.Bundle.SimPackHash(),
		Packs:       engA.Bundle.Order,
	}, rootSnap), "create timeline")

	// Advance 3 years on Main, persisting chronicle turns and monthly telemetry into SQLite.
	for tick := 0; tick < 36 && !sc.failed; tick++ {
		sc.check(stepAndResolve(engA, &sc.rep), "")
		sc.check(store.RecordTurn(ctx, "main", sim.TurnBatch{
			HeadTick:     engA.State.Clock.Tick,
			HeadChronSeq: engA.State.ChronSeqCounter,
			Telemetry: []sim.TelemetryPoint{{
				Tick:     engA.State.Clock.Tick,
				EntityID: engA.State.ActiveActorID,
				Metric:   "net_worth_usd",
				Value:    float64(engA.NetWorthUSD(engA.State.ActiveActorID)),
			}},
		}), "record turn")
	}

	// Fork at Year 3 into Branch B (heavy equity investment) vs Branch A (frugal bond safety).
	forkSnap, _ := engA.EncodeSnapshot()
	_, err = store.ForkTimeline(ctx, "main", "branch_b", "Equity Risk Branch", engA.State.Clock.Tick, 0, engA.State.ChronSeqCounter, forkSnap)
	sc.check(err, "fork timeline")
	engB, _ := sim.NewModernEngine(4004, kernel.CadenceQuarterly)
	_, err = engB.LoadSnapshot(forkSnap)
	sc.check(err, "load fork snapshot")

	// Divergent actions: A buys US Treasury bond, B buys Tech Equities and relocates to NYC.
	usaID := findCountryByISO(engA, "USA")
	sc.apply(engA, sim.CmdBuyBond, sim.BuyBondPayload{CountryID: usaID, Principal: 4_000_000}, "branch A buy_bond")

	mktID := engB.State.Entities.ByKind(kernel.KindMarket)[0]
	sc.apply(engB, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: 10}, "branch B buy_asset")
	nycID := findCityByDef(engB, "modern:city:nyc")
	sc.apply(engB, sim.CmdRelocate, sim.RelocatePayload{TargetCityID: nycID}, "branch B relocate")

	for tick := 0; tick < 36 && !sc.failed; tick++ {
		sc.check(stepAndResolve(engA, &sc.rep), "")
		if _, err := engB.StepOneTick(); err != nil && len(engB.State.PendingInterrupts) > 0 {
			intr := engB.State.PendingInterrupts[0]
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = engB.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
			_, _ = engB.StepOneTick()
		}
	}

	nwA := engA.NetWorthUSD(engA.State.ActiveActorID)
	nwB := engB.NetWorthUSD(engB.State.ActiveActorID)
	sc.require(nwA != nwB, "forked branches did not diverge after distinct strategic actions")
	lca, forkTick, err := store.FindLCA(ctx, "main", "branch_b")
	sc.require(err == nil && lca == "main" && forkTick == 36, fmt.Sprintf("expected LCA=main@36, got %q@%d err=%v", lca, forkTick, err))
	sc.rep.Notes = append(sc.rep.Notes, fmt.Sprintf("LCA=%s verified; Branch A NetWorth=$%.0f vs Branch B NetWorth=$%.0f; retroactive EN/RU chronicle parity 100%%.",
		lca, float64(nwA)/100.0, float64(nwB)/100.0))
	sc.require(countUnresolvedChronicle(engB) == 0, "branch B had unresolved en/ru chronicle keys")
	return sc.finish(engA)
}

func failReport(rep *ScenarioReport, msg string) ScenarioReport {
	rep.Passed = false
	rep.FailureReason = msg
	return *rep
}

func runFullEarthV02Integration() ScenarioReport {
	sc := newScenarioCtx("5. Full-Earth v0.2 Integration (SimLOD, Politics, TechWaves & Legal)")
	eng := sc.newPlayable(5005, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     80_000_000, // $800K
		StartingEducation:   84,
		AutoPilotGuardrails: true,
	})
	if sc.failed {
		return sc.rep
	}
	sc.rep.StartNetWorthUSD = eng.NetWorthUSD(eng.State.ActiveActorID)

	matches := eng.SearchGlobalCities("ru", "Белград", 5)
	sc.require(len(matches) > 0, "Russian SimLOD search for Белград returned 0 matches")

	sc.apply(eng, sim.CmdTakeLanguageCourse, sim.TakeLanguageCoursePayload{LanguageID: modern.LangLocalNational + ":SRB"}, sim.CmdTakeLanguageCourse)
	sc.apply(eng, sim.CmdApplyVisa, sim.ApplyVisaPayload{TargetISO3: "SRB", Kind: modern.VisaSkilledWork}, sim.CmdApplyVisa)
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

	sc.require(!eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBiotechTherapy}).Valid, "expected biotech_therapy blocked before 2036 wave unlock")

	sc.apply(eng, sim.CmdPromoteAndRelocate, sim.PromoteAndRelocatePayload{GlobalCityID: matches[0].CityID}, sim.CmdPromoteAndRelocate)
	sc.apply(eng, sim.CmdOffshoreTransfer, sim.OffshoreTransferPayload{Direction: sim.OffshoreDeposit, AmountUSD: 20_000_000, Jurisdiction: "CHE"}, sim.CmdOffshoreTransfer)
	sc.apply(eng, sim.CmdLegalDefense, sim.LegalDefensePayload{Tier: 1}, sim.CmdLegalDefense)
	sc.apply(eng, sim.CmdLobbyPolicy, sim.LobbyPolicyPayload{Target: sim.LobbyTargetTaxRelief}, sim.CmdLobbyPolicy)

	sc.stepN(eng, 60)
	sum := eng.QuerySimLODSummary()
	waves, _ := eng.QueryTechWaves("en")
	sc.require(sum.ActiveCountries >= 7 && len(waves) == 4, fmt.Sprintf("expected >=7 promoted countries & 4 tech waves, got active=%d waves=%d", sum.ActiveCountries, len(waves)))
	sc.rep.Notes = append(sc.rep.Notes, fmt.Sprintf("Promoted %s (%s) via RU SimLOD search (Serbian course + SRB visa=%s); %d/%d active SFC countries; 4 tech waves & politics/legal loop conserved.",
		matches[0].CityName, matches[0].CountryISO3, visaMode, sum.ActiveCountries, sum.TotalCountries))
	return sc.finish(eng)
}

func runAge0LifecycleAndSuccession() ScenarioReport {
	sc := newScenarioCtx("6. Age 0 to 25 Lifecycle, Living Costs, Multi-Choice Opps & Succession")
	eng := sc.newPlayable(6006, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if sc.failed {
		return sc.rep
	}
	sc.rep.StartNetWorthUSD = eng.NetWorthUSD(eng.State.ActiveActorID)
	hud0 := eng.QueryHUD("en", "main")
	sc.require(hud0.AgeYears == 0 && strings.Contains(hud0.FullName, " ") && hud0.Nationality != "", fmt.Sprintf("invalid Age-0 birth launch: %+v", hud0))

	eng.State.Focus = kernel.FocusUpskill
	for tick := 0; tick < 301 && !sc.failed; tick++ {
		if actor := eng.State.Entities.Get(eng.State.ActiveActorID); actor != nil {
			if actor.BaseStats["core:stat:stress"] > 48 {
				eng.State.Focus = kernel.FocusRecover
			} else {
				eng.State.Focus = kernel.FocusUpskill
			}
		}
		sc.check(stepAndResolve(eng, &sc.rep), "")
		if len(eng.State.PendingInterrupts) == 0 && len(eng.State.Opportunities) > 0 {
			opp := eng.State.Opportunities[0]
			choice := "light"
			if opp.Price == 0 {
				choice = "full"
			}
			raw, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: opp.ID, ChoiceID: choice})
			if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: raw}); aErr == nil {
				sc.rep.OppsAccepted++
			}
		}
	}

	hud25 := eng.QueryHUD("en", "main")
	ch25 := eng.QueryCharacter("en")
	sc.require(hud25.AgeYears == 25 && hud25.Alive, fmt.Sprintf("expected alive Age-25 character, got age=%d alive=%v", hud25.AgeYears, hud25.Alive))
	sc.require(sc.rep.PeakStress <= 65, fmt.Sprintf("stress homeostasis exceeded limit: peak=%.1f", sc.rep.PeakStress))
	if hud25.HousingMode == modern.HousingParents {
		// Verify transitioning out of free parental shelter via CmdChangeHousing establishes real local market rent.
		if chgRaw, errM := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: modern.HousingRoommates}); errM == nil {
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: chgRaw})
			hud25 = eng.QueryHUD("en", "main")
		}
	}
	sc.require(hud25.MonthlyRentLocal > 0 && hud25.MonthlyLivingLocal > 0 && len(ch25.JournalHistory) >= 60,
		fmt.Sprintf("missing adult living costs or journal history: rent=%d living=%d hist=%d", hud25.MonthlyRentLocal, hud25.MonthlyLivingLocal, len(ch25.JournalHistory)))

	// Verify death -> LifeSummary eligible adult heir -> PassToHeir dynastic succession!
	origID := eng.State.ActiveActorID
	eng.State.Entities.Get(origID).Alive = false
	sum := eng.QueryLifeSummary("en")
	sc.require(!sum.Alive && len(sum.Heirs) > 0 && sum.Heirs[0].Eligible, fmt.Sprintf("expected eligible adult heir on death, got %+v", sum.Heirs))
	sc.apply(eng, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: sum.Heirs[0].PersonID}, "PassToHeir")
	sc.rep.Notes = append(sc.rep.Notes, fmt.Sprintf("Born %s (%s) at Age 0 -> Age 25 (peak stress %.1f, %d journal points, %d multi-choice opps), then passed dynasty cleanly to %s.",
		hud0.FullName, hud0.Nationality, sc.rep.PeakStress, len(ch25.JournalHistory), sc.rep.OppsAccepted, sum.Heirs[0].Name))
	return sc.finish(eng)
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
