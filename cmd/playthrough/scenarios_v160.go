package main

import (
	"bytes"
	"context"
	"fmt"
	"os"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// runScenariosPlannersEvolvedWorldV160 (Scenario 19) verifies v1.6.0 Replayability:
// Adult Quick-Starts, Curated Scenarios + Ironman, 3 Zero-Mutation Planners, Evolved World & Hall of Fame.
func runScenariosPlannersEvolvedWorldV160() ScenarioReport {
	rep := ScenarioReport{
		Name:   "19. v1.6.0 Scenarios, Quick-Starts, Ironman, 3 Planners, Evolved World & Hall of Fame",
		Passed: true,
	}

	// 1. Curated Scenario (refugee_to_founder) + Ironman lock.
	opts := sim.DefaultLaunchOptions()
	opts.ScenarioID = "refugee_to_founder"
	opts.Ironman = true
	eng, err := sim.NewPlayableModernEngine(16001, kernel.CadenceMonthly, opts)
	if err != nil {
		return failReport(&rep, fmt.Sprintf("init refugee_to_founder: %v", err))
	}
	if !eng.IsIronman() || eng.StateSummary().IsSandboxMode {
		return failReport(&rep, "Ironman scenario did not lock SandboxMode")
	}
	for range 24 {
		eng.State.PendingInterrupts = nil
		if _, err := eng.StepOneTick(); err != nil {
			return failReport(&rep, fmt.Sprintf("scenario tick: %v", err))
		}
	}

	// 2. Zero-mutation check across all 3 planners (Visa Matrix, City Compare, Tax/FIRE).
	beforeSnap, err := eng.EncodeSnapshot()
	if err != nil {
		return failReport(&rep, fmt.Sprintf("encode before planners: %v", err))
	}
	vm := eng.QueryVisaMatrix("en", sim.VisaMatrixFilter{VisaMode: "all", SortBy: "odds"})
	cc := eng.QueryCityComparison("en", []string{"modern:city:singapore", "modern:city:nyc"})
	tf := eng.QueryTaxFIRESimulation("en", sim.TaxFIRESimParams{SafeWithdrawalPct: 4.0, ExpectedRealReturn: 0.05, IncludeStatePension: true})
	afterSnap, err := eng.EncodeSnapshot()
	if err != nil {
		return failReport(&rep, fmt.Sprintf("encode after planners: %v", err))
	}
	if !bytes.Equal(beforeSnap, afterSnap) {
		return failReport(&rep, "zero-mutation planner invariant breached")
	}
	if vm.TotalCountries < 180 || len(cc.Columns) != 3 || len(tf.Jurisdictions) != 3 {
		return failReport(&rep, fmt.Sprintf("unexpected planner output: visa=%d cities=%d taxJur=%d", vm.TotalCountries, len(cc.Columns), len(tf.Jurisdictions)))
	}

	// 3. Hall of Fame persistence via TimelineArchive + Evolved World spawn.
	tmpDir, err := os.MkdirTemp("", "birthseed-pt19-*")
	if err != nil {
		return failReport(&rep, fmt.Sprintf("mkdirtemp: %v", err))
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()
	ctx := context.Background()
	archive, err := sim.OpenTimelineArchive(ctx, tmpDir)
	if err != nil {
		return failReport(&rep, fmt.Sprintf("open timeline archive: %v", err))
	}
	defer func() { _ = archive.Close() }()
	hofRec := eng.BuildHallOfFameRecord("scenario_iron_1", "retired")
	if err := archive.UpsertHallOfFame(ctx, hofRec); err != nil {
		return failReport(&rep, fmt.Sprintf("upsert hall_of_fame: %v", err))
	}
	rows, err := archive.QueryHallOfFame(ctx, sim.HallOfFameFilter{FilterMode: "ironman", SortBy: "net_worth"})
	if err != nil || len(rows) != 1 {
		return failReport(&rep, fmt.Sprintf("query hall_of_fame: len=%d err=%v", len(rows), err))
	}

	// 4. Adult Quick-Start inside Evolved World (+10 years -> 2036).
	if err := eng.EvolveWorldToYear(2036); err != nil {
		return failReport(&rep, fmt.Sprintf("EvolveWorldToYear: %v", err))
	}
	qsOpts := sim.DefaultLaunchOptions()
	qsOpts.Mode = modern.LaunchModeCustomBirth
	qsOpts.CountryISO3 = "USA"
	qsOpts.CityDefID = "modern:city:nyc"
	qsOpts.QuickStartPreset = modern.QuickStartAge35
	if _, err := eng.SpawnNewLifeInEvolvedWorld(qsOpts); err != nil {
		return failReport(&rep, fmt.Sprintf("SpawnNewLifeInEvolvedWorld: %v", err))
	}
	for range 12 {
		eng.State.PendingInterrupts = nil
		if _, err := eng.StepOneTick(); err != nil {
			return failReport(&rep, fmt.Sprintf("evolved tick: %v", err))
		}
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		return failReport(&rep, fmt.Sprintf("conservation: %v", err))
	}

	rep.Notes = []string{
		fmt.Sprintf("visa_matrix=%d countries, city_compare=%d cols, tax_fire_age=%d, hof_rows=%d, evolved_year=%d",
			vm.TotalCountries, len(cc.Columns), tf.ProjectedFIREAge, len(rows), eng.State.Clock.Year(eng.State.Clock.Tick)),
	}
	finalizeReport(eng, &rep)
	return rep
}
