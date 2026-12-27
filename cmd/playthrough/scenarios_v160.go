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
	sc := newScenarioCtx("19. v1.6.0 Scenarios, Quick-Starts, Ironman, 3 Planners, Evolved World & Hall of Fame")

	// 1. Curated Scenario (refugee_to_founder) + Ironman lock.
	opts := sim.DefaultLaunchOptions()
	opts.ScenarioID = "refugee_to_founder"
	opts.Ironman = true
	eng := sc.newPlayable(16001, kernel.CadenceMonthly, opts)
	if sc.failed {
		return sc.rep
	}
	sc.require(eng.IsIronman() && !eng.StateSummary().IsSandboxMode, "Ironman scenario did not lock SandboxMode")
	for range 24 {
		eng.State.PendingInterrupts = nil
		_, err := eng.StepOneTick()
		sc.check(err, "scenario tick")
	}

	// 2. Zero-mutation check across all 3 planners (Visa Matrix, City Compare, Tax/FIRE).
	beforeSnap, err := eng.EncodeSnapshot()
	sc.check(err, "encode before planners")
	vm := eng.QueryVisaMatrix("en", sim.VisaMatrixFilter{VisaMode: "all", SortBy: "odds"})
	cc := eng.QueryCityComparison("en", []string{"modern:city:singapore", "modern:city:nyc"})
	tf := eng.QueryTaxFIRESimulation("en", sim.TaxFIRESimParams{SafeWithdrawalPct: 4.0, ExpectedRealReturn: 0.05, IncludeStatePension: true})
	afterSnap, err := eng.EncodeSnapshot()
	sc.check(err, "encode after planners")
	sc.require(bytes.Equal(beforeSnap, afterSnap), "zero-mutation planner invariant breached")
	sc.require(vm.TotalCountries >= 180 && len(cc.Columns) == 3 && len(tf.Jurisdictions) == 3,
		fmt.Sprintf("unexpected planner output: visa=%d cities=%d taxJur=%d", vm.TotalCountries, len(cc.Columns), len(tf.Jurisdictions)))

	// 3. Hall of Fame persistence via TimelineArchive + Evolved World spawn.
	tmpDir, err := os.MkdirTemp("", "birthseed-pt19-*")
	sc.check(err, "mkdirtemp")
	defer func() { _ = os.RemoveAll(tmpDir) }()
	ctx := context.Background()
	archive, err := sim.OpenTimelineArchive(ctx, tmpDir)
	sc.check(err, "open timeline archive")
	defer func() { _ = archive.Close() }()
	hofRec := eng.BuildHallOfFameRecord("scenario_iron_1", "retired")
	sc.check(archive.UpsertHallOfFame(ctx, hofRec), "upsert hall_of_fame")
	rows, err := archive.QueryHallOfFame(ctx, sim.HallOfFameFilter{FilterMode: "ironman", SortBy: "net_worth"})
	sc.require(err == nil && len(rows) == 1, fmt.Sprintf("query hall_of_fame: len=%d err=%v", len(rows), err))

	// 4. Adult Quick-Start inside Evolved World (+10 years -> 2036).
	sc.check(eng.EvolveWorldToYear(2036), "EvolveWorldToYear")
	qsOpts := sim.DefaultLaunchOptions()
	qsOpts.Mode = modern.LaunchModeCustomBirth
	qsOpts.CountryISO3 = "USA"
	qsOpts.CityDefID = "modern:city:nyc"
	qsOpts.QuickStartPreset = modern.QuickStartAge35
	_, err = eng.SpawnNewLifeInEvolvedWorld(qsOpts)
	sc.check(err, "SpawnNewLifeInEvolvedWorld")
	for range 12 {
		eng.State.PendingInterrupts = nil
		_, err := eng.StepOneTick()
		sc.check(err, "evolved tick")
	}

	sc.rep.Notes = []string{
		fmt.Sprintf("visa_matrix=%d countries, city_compare=%d cols, tax_fire_age=%d, hof_rows=%d, evolved_year=%d",
			vm.TotalCountries, len(cc.Columns), tf.ProjectedFIREAge, len(rows), eng.State.Clock.Year(eng.State.Clock.Tick)),
	}
	return sc.finish(eng)
}
