package main

import (
	"crypto/rand"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/tui"
)

type tuiLauncher func(m *tui.Model) error

func run(args []string, out io.Writer, launcher tuiLauncher) int {
	fs := flag.NewFlagSet("worldline", flag.ContinueOnError)
	fs.SetOutput(out)

	showVersion := fs.Bool("version", false, "print version and exit")
	seed := fs.Uint64("seed", 42, "deterministic world seed")
	cadenceStr := fs.String("cadence", "3m", "turn cadence (1m, 3m, 12m)")
	lang := fs.String("lang", "en", "display language (en, ru)")
	ascii := fs.Bool("ascii", false, "render ASCII-only borders and sparklines")
	nerdFonts := fs.Bool("nerd-fonts", false, "render Nerd Font icons (requires a patched Nerd Font terminal)")
	logFile := fs.String("log-file", "", "debug run log path (default ~/.local/share/worldline/logs/latest.log; pass 'off' to disable)")
	headlessTicks := fs.Int64("headless-sim", 0, "run headless simulation for N atomic ticks and print summary")
	simBatch := fs.Int("sim-batch", 0, "run multi-seed batch simulation across N seeds")
	batchTicks := fs.Int64("ticks", 120, "ticks per seed when --sim-batch is set")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	seedExplicit := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "seed" {
			seedExplicit = true
		}
	})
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

	effectiveSeed := *seed
	if !seedExplicit {
		effectiveSeed = randomLaunchSeed()
	}

	eng, err := sim.NewModernEngine(effectiveSeed, cadence)
	if err != nil {
		_, _ = fmt.Fprintf(out, "engine init error: %v\n", err)
		return 1
	}

	var runLog *sim.RunLogger
	resolvedLogPath := ""
	if *logFile != "off" {
		targetPath := *logFile
		if targetPath == "" && launcher == nil {
			targetPath = sim.DefaultRunLogPath()
		}
		if targetPath != "" {
			if rl, lErr := sim.OpenRunLogger(targetPath); lErr == nil {
				rl.Logf("START", "version=%s seed=%d lang=%s ascii=%v nerd_fonts=%v pack=%s",
					sim.SimVersion, effectiveSeed, *lang, *ascii, *nerdFonts, eng.Bundle.SimPackHash()[:12])
				eng.SetRunLogger(rl)
				runLog = rl
				resolvedLogPath = rl.Path()
				defer func() { _ = rl.Close() }()
			}
		}
	}

	model := tui.NewModel(eng, tui.Options{
		Lang:        *lang,
		ASCII:       *ascii,
		NerdFonts:   *nerdFonts,
		LogPath:     resolvedLogPath,
		RunLog:      runLog,
		StartOnFork: true,
		Seed:        effectiveSeed,
	})
	if launcher == nil {
		launcher = runBubbleTea
	}
	if err := launcher(model); err != nil {
		_, _ = fmt.Fprintf(out, "tui error: %v\n", err)
		return 1
	}
	return 0
}

func runBubbleTea(m *tui.Model) error {
	_, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	return err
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

func randomLaunchSeed() uint64 {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err == nil {
		v := binary.LittleEndian.Uint64(buf[:])
		if v != 0 {
			return v
		}
	}
	return 42
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, runBubbleTea))
}
