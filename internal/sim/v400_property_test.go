package sim_test

import (
	"bytes"
	"testing"

	"pgregory.net/rapid"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestPropertyClockDateAndAgeArithmetic(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(rt *rapid.T) {
		startYear := rapid.IntRange(1800, 2200).Draw(rt, "startYear")
		tpy := rapid.Int64Range(1, 365).Draw(rt, "tpy")
		tpq := rapid.Int64Range(1, tpy).Draw(rt, "tpq")
		tick := kernel.Tick(rapid.Int64Range(-10_000, 10_000).Draw(rt, "tick"))

		clk := kernel.NewClock(kernel.CalendarDef{
			StartYear:       startYear,
			TicksPerYear:    tpy,
			TicksPerQuarter: tpq,
			UnitName:        "month",
			DefaultCadence:  1,
		})

		year := clk.Year(tick)
		subUnit := clk.SubUnit(tick)
		if subUnit < 1 || int64(subUnit) > tpy {
			rt.Fatalf("SubUnit(%d) = %d out of [1, %d]", tick, subUnit, tpy)
		}
		// Exact tick <-> (year, subUnit) round-trip identity.
		reconstructed := int64(year-startYear)*tpy + int64(subUnit-1)
		if reconstructed != int64(tick) {
			rt.Fatalf("tick round-trip mismatch: tick=%d -> year=%d subUnit=%d -> %d (startYear=%d tpy=%d)",
				tick, year, subUnit, reconstructed, startYear, tpy)
		}

		// Adding exactly 1 year advances Year by 1 and preserves SubUnit.
		nextYearTick := tick + kernel.Tick(tpy)
		if clk.Year(nextYearTick) != year+1 || clk.SubUnit(nextYearTick) != subUnit {
			rt.Fatalf("+1 year invariant failed: tick=%d (%d,%d) vs +%d (%d,%d)",
				tick, year, subUnit, tpy, clk.Year(nextYearTick), clk.SubUnit(nextYearTick))
		}

		// Age in whole years matches floor((now - birth) / tpy) when now >= birth.
		deltaTicks := rapid.Int64Range(0, 120*tpy).Draw(rt, "deltaTicks")
		ageYears := deltaTicks / tpy
		if clk.Year(tick+kernel.Tick(deltaTicks))-year < int(ageYears) {
			rt.Fatalf("calendar year delta smaller than whole-year age %d", ageYears)
		}

		if q := clk.Quarter(tick); q < 1 {
			rt.Fatalf("Quarter(%d) = %d < 1", tick, q)
		}
		if !clk.IsQuarterBoundary(0) {
			rt.Fatal("IsQuarterBoundary(0) must be true")
		}
		if clk.FormatLang(tick, "en") == "" || clk.FormatLang(tick, "ru") == "" {
			rt.Fatalf("FormatLang returned empty string for tick %d", tick)
		}
	})
}

func TestPropertyDeterministicBootstrapAndStepParity(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(rt *rapid.T) {
		seed := rapid.Uint64().Draw(rt, "seed")
		cadence := rapid.SampledFrom([]kernel.TurnCadence{
			kernel.CadenceMonthly,
			kernel.CadenceQuarterly,
			kernel.CadenceYearly,
		}).Draw(rt, "cadence")
		turns := rapid.IntRange(1, 6).Draw(rt, "turns")
		splitTurn := rapid.IntRange(0, turns-1).Draw(rt, "splitTurn")
		lang := rapid.SampledFrom([]string{"en", "ru"}).Draw(rt, "lang")

		e1, err := sim.NewEngine(sim.EngineConfig{
			Seed:    seed,
			Cadence: cadence,
			Systems: []kernel.System{testPulseSystem{}},
		})
		if err != nil {
			rt.Fatalf("NewEngine e1: %v", err)
		}
		e2, err := sim.NewEngine(sim.EngineConfig{
			Seed:    seed,
			Cadence: cadence,
			Systems: []kernel.System{testPulseSystem{}},
		})
		if err != nil {
			rt.Fatalf("NewEngine e2: %v", err)
		}

		for i := 0; i < turns; i++ {
			res1, err := e1.AdvanceTurn(lang)
			if err != nil {
				rt.Fatalf("e1 AdvanceTurn %d: %v", i, err)
			}
			res2, err := e2.AdvanceTurn(lang)
			if err != nil {
				rt.Fatalf("e2 AdvanceTurn %d: %v", i, err)
			}
			if res1.TicksExecuted != res2.TicksExecuted {
				rt.Fatalf("seed %d turn %d TicksExecuted mismatch: %d vs %d",
					seed, i, res1.TicksExecuted, res2.TicksExecuted)
			}

			// Exercise mid-run snapshot encode + reload into a fresh engine with different initial seed.
			if i == splitTurn {
				snap, err := e2.EncodeSnapshot()
				if err != nil {
					rt.Fatalf("EncodeSnapshot at turn %d: %v", i, err)
				}
				reloaded, err := sim.NewEngine(sim.EngineConfig{
					Seed:    seed ^ 0x5a5a5a5a5a5a5a5a,
					Cadence: cadence,
					Systems: []kernel.System{testPulseSystem{}},
				})
				if err != nil {
					rt.Fatalf("NewEngine reloaded: %v", err)
				}
				if _, err := reloaded.LoadSnapshot(snap); err != nil {
					rt.Fatalf("LoadSnapshot at turn %d: %v", i, err)
				}
				e2 = reloaded
			}
		}

		snap1, err := e1.EncodeSnapshot()
		if err != nil {
			rt.Fatalf("final EncodeSnapshot e1: %v", err)
		}
		snap2, err := e2.EncodeSnapshot()
		if err != nil {
			rt.Fatalf("final EncodeSnapshot e2: %v", err)
		}
		if !bytes.Equal(snap1, snap2) {
			rt.Fatalf("seed %d cadence %d turns %d snapshot parity mismatch after mid-run reload", seed, cadence, turns)
		}
	})
}
