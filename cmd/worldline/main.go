package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("worldline", flag.ContinueOnError)
	fs.SetOutput(out)

	showVersion := fs.Bool("version", false, "print version and exit")
	seed := fs.Uint64("seed", 42, "deterministic world seed")
	cadenceStr := fs.String("cadence", "3m", "turn cadence (1m, 3m, 12m)")
	lang := fs.String("lang", "en", "display language (en, ru)")
	headlessTicks := fs.Int64("headless-sim", 0, "run headless simulation for N atomic ticks and print summary")
	simBatch := fs.Int("sim-batch", 0, "run multi-seed batch simulation across N seeds")
	batchTicks := fs.Int64("ticks", 120, "ticks per seed when --sim-batch is set")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		_, _ = fmt.Fprintf(out, "worldline %s\n", sim.SimVersion)
		return 0
	}
	cadence, err := kernel.ParseCadence(*cadenceStr)
	if err != nil {
		_, _ = fmt.Fprintf(out, "error: %v\n", err)
		return 2
	}

	if *simBatch > 0 {
		return runBatch(*seed, *simBatch, *batchTicks, cadence, out)
	}
	if *headlessTicks > 0 {
		return runHeadless(*seed, *headlessTicks, cadence, *lang, out)
	}

	_, _ = fmt.Fprintf(out, "worldline %s (seed=%d cadence=%s lang=%s; TUI lands in Commit 8)\n",
		sim.SimVersion, *seed, cadence.String(), *lang)
	return 0
}

func runHeadless(seed uint64, ticks int64, cadence kernel.TurnCadence, lang string, out io.Writer) int {
	eng, err := sim.NewModernEngine(seed, cadence)
	if err != nil {
		_, _ = fmt.Fprintf(out, "engine init error: %v\n", err)
		return 1
	}
	res, err := eng.Advance(ticks)
	if err != nil {
		_, _ = fmt.Fprintf(out, "simulation error: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(out, "headless-sim complete: seed=%d lang=%s ticks=%d/%d date=%s countries=%d firms=%d pack=%s\n",
		seed, lang, res.TicksExecuted, res.RequestedTicks,
		eng.State.Clock.Format(eng.State.Clock.Tick),
		len(eng.State.Entities.ByKind(kernel.KindCountry)),
		len(eng.State.Entities.ByKind(kernel.KindFirm)),
		eng.Bundle.SimPackHash()[:12])
	return 0
}

func runBatch(baseSeed uint64, count int, ticks int64, cadence kernel.TurnCadence, out io.Writer) int {
	for i := 0; i < count; i++ {
		s := baseSeed + uint64(i) // #nosec G115 -- loop index i >= 0
		eng, err := sim.NewModernEngine(s, cadence)
		if err != nil {
			_, _ = fmt.Fprintf(out, "batch seed %d init error: %v\n", s, err)
			return 1
		}
		if _, err := eng.Advance(ticks); err != nil {
			_, _ = fmt.Fprintf(out, "batch seed %d sim error: %v\n", s, err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(out, "sim-batch complete: seeds=%d ticks_each=%d base_seed=%d\n", count, ticks, baseSeed)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}
