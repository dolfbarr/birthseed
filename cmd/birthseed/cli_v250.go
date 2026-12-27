package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"birthseed/internal/sim"
)

func runChallengeCLI(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("birthseed challenge", flag.ContinueOnError)
	fs.SetOutput(out)

	codeFlag := fs.String("code", "", "decode and validate an existing BS25-* challenge seed code")
	weekFlag := fs.String("week", "", "ISO week YYYY-Www (default: current UTC week)")
	jsonOut := fs.Bool("json", false, "emit machine-readable JSON")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	var spec sim.ChallengeSpec
	if strings.TrimSpace(*codeFlag) != "" {
		decoded, err := sim.DecodeChallengeCode(*codeFlag)
		if err != nil {
			_, _ = fmt.Fprintf(out, "error: %v\n", err)
			return 2
		}
		spec = decoded
	} else {
		packHash := ""
		if b, err := sim.LoadBundleFromPackConfig(sim.PackLoadConfig{}); err == nil && b != nil {
			packHash = b.SimPackHash()
		}
		if strings.TrimSpace(*weekFlag) != "" {
			y, w, err := parseISOWeekArg(*weekFlag)
			if err != nil {
				_, _ = fmt.Fprintf(out, "error: %v\n", err)
				return 2
			}
			spec = sim.WeeklyChallengeSpec(y, w, packHash)
		} else {
			spec = sim.WeeklyChallengeForTime(time.Now().UTC(), packHash)
		}
	}
	sum := sim.SummarizeChallenge(spec)
	if *jsonOut {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		_ = enc.Encode(sum)
		return 0
	}
	_, _ = fmt.Fprintf(out, "Challenge: %s\nCode:      %s\nSeed:      %s\nIronman:   %v\n", sum.Title, sum.Code, sum.Seed, sum.Ironman)
	if sum.ScenarioID != "" {
		_, _ = fmt.Fprintf(out, "Scenario:  %s\n", sum.ScenarioID)
	}
	if sum.BirthRegion != "" {
		_, _ = fmt.Fprintf(out, "Region:    %s\n", sum.BirthRegion)
	}
	return 0
}

func parseISOWeekArg(raw string) (int, int, error) {
	s := strings.ToUpper(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "-W", "W")
	parts := strings.Split(s, "W")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid --week %q (expected YYYY-Www, e.g. 2026-W51)", raw)
	}
	y, err1 := strconv.Atoi(parts[0])
	w, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || y < 2000 || w < 1 || w > 53 {
		return 0, 0, fmt.Errorf("invalid --week %q (expected YYYY-Www, e.g. 2026-W51)", raw)
	}
	return y, w, nil
}

func runExportReplayCLI(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("birthseed export-replay", flag.ContinueOnError)
	fs.SetOutput(out)

	dataDir := fs.String("data-dir", "", "SQLite timeline state directory (default ~/.local/share/birthseed)")
	timelineID := fs.String("timeline", "", "timeline ID to export (default: most recent timeline)")
	outPath := fs.String("out", "", "output replay JSON file path (required)")
	var packDirs multiStringFlag
	fs.Var(&packDirs, "pack-dir", "optional pack directory")
	var packIDs multiStringFlag
	fs.Var(&packIDs, "packs", "optional explicit pack IDs")

	normalizedArgs := reorderFlagsFirst(args, map[string]bool{
		"data-dir": true, "timeline": true, "out": true, "pack-dir": true, "packs": true,
	})
	if err := fs.Parse(normalizedArgs); err != nil {
		return 2
	}
	if strings.TrimSpace(*outPath) == "" {
		_, _ = fmt.Fprintln(out, "error: --out <replay.json> is required")
		return 2
	}
	cleanOutPath, pErr := sanitizeCLIPath(*outPath)
	if pErr != nil {
		_, _ = fmt.Fprintf(out, "error: invalid --out path: %v\n", pErr)
		return 2
	}
	dir := strings.TrimSpace(*dataDir)
	if dir != "" {
		cleanDir, dErr := sanitizeCLIPath(dir)
		if dErr != nil {
			_, _ = fmt.Fprintf(out, "error: invalid --data-dir path: %v\n", dErr)
			return 2
		}
		dir = cleanDir
	} else {
		dir = sim.DefaultDataDir()
	}
	ctx := context.Background()
	archive, err := sim.OpenTimelineArchive(ctx, dir)
	if err != nil {
		_, _ = fmt.Fprintf(out, "error: open timeline archive: %v\n", err)
		return 1
	}
	defer func() { _ = archive.Close() }()

	tlID := strings.TrimSpace(*timelineID)
	if tlID == "" {
		list, lErr := archive.ListTimelines(ctx)
		if lErr != nil || len(list) == 0 {
			_, _ = fmt.Fprintln(out, "error: no saved timelines found in data-dir")
			return 1
		}
		tlID = list[0].ID
	}
	bundle, err := sim.ExportReplayFromTimeline(ctx, archive, tlID, sim.PackLoadConfig{
		PackDirs: packDirs,
		PackIDs:  packIDs,
	})
	if err != nil {
		_, _ = fmt.Fprintf(out, "error: export replay: %v\n", err)
		return 1
	}
	if err := sim.WriteReplayFile(cleanOutPath, bundle); err != nil {
		_, _ = fmt.Fprintf(out, "error: write replay file: %v\n", err)
		return 1
	}
	shaShort := bundle.ExpectedDigest.StateSHA256[:min(12, len(bundle.ExpectedDigest.StateSHA256))]
	_, _ = fmt.Fprintf(out, "Exported replay (%d commands, tick %d, sha256 %s) -> %s\n",
		len(bundle.Commands), bundle.ExpectedDigest.FinalTick, shaShort, cleanOutPath)
	return 0
}

func runVerifyReplayCLI(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("birthseed verify-replay", flag.ContinueOnError)
	fs.SetOutput(out)

	jsonOut := fs.Bool("json", false, "emit machine-readable JSON verification report")
	var packDirs multiStringFlag
	fs.Var(&packDirs, "pack-dir", "optional pack directory")
	var packIDs multiStringFlag
	fs.Var(&packIDs, "packs", "optional explicit pack IDs")

	normalizedArgs := reorderFlagsFirst(args, map[string]bool{
		"pack-dir": true, "packs": true,
	})
	if err := fs.Parse(normalizedArgs); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		_, _ = fmt.Fprintln(out, "usage: birthseed verify-replay [--json] <replay.json>")
		return 2
	}
	cleanInPath, pErr := sanitizeCLIPath(fs.Arg(0))
	if pErr != nil {
		_, _ = fmt.Fprintf(out, "error: invalid replay path: %v\n", pErr)
		return 2
	}
	bundle, err := sim.ReadReplayFile(cleanInPath)
	if err != nil {
		_, _ = fmt.Fprintf(out, "error: read replay: %v\n", err)
		return 2
	}
	rep, vErr := sim.VerifyReplay(bundle, sim.PackLoadConfig{
		PackDirs: packDirs,
		PackIDs:  packIDs,
	})
	if *jsonOut {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
	} else if rep.Verified {
		shaShort := rep.Actual.StateSHA256[:min(16, len(rep.Actual.StateSHA256))]
		_, _ = fmt.Fprintf(out, "VERIFIED OK · commands=%d · tick=%d · nw_usd=%d · sha256=%s\n",
			rep.CommandsPlayed, rep.Actual.FinalTick, rep.Actual.NetWorthUSD, shaShort)
	} else {
		_, _ = fmt.Fprintf(out, "VERIFICATION FAILED: %s\n", rep.Error)
	}
	if vErr != nil || !rep.Verified {
		return 1
	}
	return 0
}
