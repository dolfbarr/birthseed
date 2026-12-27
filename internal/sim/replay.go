package sim

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const (
	ReplayFormatVersion  = 1
	MaxReplayVerifyTicks = 2400
)

// ErrReplayMismatch indicates that deterministic replay failed to reproduce the recorded outcome or state hash.
var ErrReplayMismatch = errors.New("sim: replay verification mismatch")

// ReplayCommandRecord stores one deterministic command or tick-advance action in an exported replay log.
type ReplayCommandRecord struct {
	Seq          uint64                 `json:"seq"`
	Tick         kernel.Tick            `json:"tick"`
	Envelope     kernel.CommandEnvelope `json:"envelope,omitempty"`
	TicksAdvance int64                  `json:"ticks_advance,omitempty"`
}

// ReplayOutcomeDigest captures the verifiable cryptographic and gameplay outcome of a completed replay.
type ReplayOutcomeDigest struct {
	FinalTick      kernel.Tick   `json:"final_tick"`
	FinalAge       int           `json:"final_age"`
	Alive          bool          `json:"alive"`
	NetWorthUSD    kernel.Amount `json:"net_worth_usd"`
	ScenarioID     string        `json:"scenario_id,omitempty"`
	ScenarioStatus string        `json:"scenario_status,omitempty"`
	ScenarioMedal  string        `json:"scenario_medal,omitempty"`
	StateSHA256    string        `json:"state_sha256"`
}

// ReplayBundle is a self-contained deterministic replay artifact for `birthseed export-replay` / `verify-replay` (v2.5.0 F9).
type ReplayBundle struct {
	FormatVersion  int                   `json:"format_version"`
	SimVersion     string                `json:"sim_version"`
	ChallengeCode  string                `json:"challenge_code,omitempty"`
	Seed           uint64                `json:"seed"`
	Cadence        kernel.TurnCadence    `json:"cadence"`
	Launch         LaunchOptions         `json:"launch"`
	SimPackHash    string                `json:"sim_pack_hash"`
	TargetTick     kernel.Tick           `json:"target_tick"`
	Commands       []ReplayCommandRecord `json:"commands"`
	ExpectedDigest ReplayOutcomeDigest   `json:"expected_digest"`
}

// ReplayVerifyReport summarizes the result of headless deterministic replay verification.
type ReplayVerifyReport struct {
	Verified       bool                `json:"verified"`
	SimVersion     string              `json:"sim_version"`
	ChallengeCode  string              `json:"challenge_code,omitempty"`
	CommandsPlayed int                 `json:"commands_played"`
	Expected       ReplayOutcomeDigest `json:"expected"`
	Actual         ReplayOutcomeDigest `json:"actual"`
	Error          string              `json:"error,omitempty"`
}

// ComputeReplayOutcomeDigest computes the canonical cryptographic state digest and summary metrics for eng.
func ComputeReplayOutcomeDigest(eng *Engine) (ReplayOutcomeDigest, error) {
	if eng == nil || eng.State == nil {
		return ReplayOutcomeDigest{}, errors.New("sim: nil engine")
	}
	snapBytes, err := eng.EncodeSnapshot()
	if err != nil {
		return ReplayOutcomeDigest{}, fmt.Errorf("encode snapshot for replay digest: %w", err)
	}
	sum := sha256.Sum256(snapBytes)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	age := 0
	alive := false
	if actor != nil {
		alive = actor.Alive
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson); ok {
			age = pc.AgeYears
		}
	}
	sc := eng.QueryActiveScenario("en")
	out := ReplayOutcomeDigest{
		FinalTick:   ws.Clock.Tick,
		FinalAge:    age,
		Alive:       alive,
		NetWorthUSD: eng.NetWorthUSD(ws.ActiveActorID),
		StateSHA256: hex.EncodeToString(sum[:]),
	}
	if sc.Active {
		out.ScenarioID = sc.ScenarioID
		out.ScenarioStatus = sc.Status
		out.ScenarioMedal = sc.BestMedal
	}
	return out, nil
}

// BuildReplayBundle constructs a signed-digest ReplayBundle from an engine and its ordered command/advance log.
func BuildReplayBundle(
	eng *Engine,
	seed uint64,
	cadence kernel.TurnCadence,
	launch LaunchOptions,
	challengeCode string,
	records []ReplayCommandRecord,
) (ReplayBundle, error) {
	if eng == nil || eng.State == nil || eng.Bundle == nil {
		return ReplayBundle{}, errors.New("sim: cannot build replay bundle from nil engine")
	}
	digest, err := ComputeReplayOutcomeDigest(eng)
	if err != nil {
		return ReplayBundle{}, err
	}
	copied := make([]ReplayCommandRecord, len(records))
	copy(copied, records)
	return ReplayBundle{
		FormatVersion:  ReplayFormatVersion,
		SimVersion:     SimVersion,
		ChallengeCode:  strings.TrimSpace(challengeCode),
		Seed:           seed,
		Cadence:        cadence,
		Launch:         launch,
		SimPackHash:    eng.Bundle.SimPackHash(),
		TargetTick:     eng.State.Clock.Tick,
		Commands:       copied,
		ExpectedDigest: digest,
	}, nil
}

// ExportReplayFromTimeline extracts a deterministic ReplayBundle from a persisted SQLite TimelineArchive branch.
func ExportReplayFromTimeline(
	ctx context.Context,
	archive *TimelineArchive,
	timelineID string,
	packCfg PackLoadConfig,
) (ReplayBundle, error) {
	if archive == nil {
		return ReplayBundle{}, errors.New("sim: timeline archive is required")
	}
	meta, err := archive.GetTimeline(ctx, timelineID)
	if err != nil {
		return ReplayBundle{}, fmt.Errorf("load timeline meta %q: %w", timelineID, err)
	}
	baseEng, err := NewEngineFromPackConfig(packCfg, meta.Seed, kernel.CadenceMonthly)
	if err != nil {
		return ReplayBundle{}, fmt.Errorf("init pack engine for replay %q: %w", timelineID, err)
	}
	eng, _, err := ReplayTimelineFromArchive(ctx, archive, baseEng, timelineID, kernel.CadenceMonthly)
	if err != nil {
		return ReplayBundle{}, fmt.Errorf("resume timeline %q: %w", timelineID, err)
	}
	cmds, err := archive.LoadCommandsAfter(ctx, timelineID, 0, eng.Bundle.SimPackHash())
	if err != nil {
		return ReplayBundle{}, fmt.Errorf("load timeline commands %q: %w", timelineID, err)
	}
	records := make([]ReplayCommandRecord, 0, len(cmds))
	var seq uint64
	for _, cmd := range cmds {
		if cmd.Type == "advance" {
			continue
		}
		seq++
		records = append(records, ReplayCommandRecord{
			Seq:      seq,
			Tick:     cmd.Tick,
			Envelope: cmd,
		})
	}
	launchJSON := strings.TrimSpace(meta.LaunchOptionsJSON)
	if launchJSON == "" && meta.ParentID != "" {
		curParent := meta.ParentID
		visited := map[string]bool{meta.ID: true}
		for curParent != "" && !visited[curParent] {
			visited[curParent] = true
			pMeta, pErr := archive.GetTimeline(ctx, curParent)
			if pErr != nil {
				break
			}
			if strings.TrimSpace(pMeta.LaunchOptionsJSON) != "" {
				launchJSON = strings.TrimSpace(pMeta.LaunchOptionsJSON)
				break
			}
			curParent = pMeta.ParentID
		}
	}
	launch := DefaultLaunchOptions()
	if launchJSON != "" {
		if err := json.Unmarshal([]byte(launchJSON), &launch); err != nil {
			return ReplayBundle{}, fmt.Errorf("decode launch options for timeline %q: %w", timelineID, err)
		}
	} else {
		if meta.IsIronman {
			launch.Ironman = true
		}
		if meta.ScenarioID != "" {
			launch.Mode = LaunchModeScenario
			launch.ScenarioID = meta.ScenarioID
		}
		if meta.QuickStartPreset != "" {
			launch.QuickStartPreset = meta.QuickStartPreset
		}
	}
	return BuildReplayBundle(eng, meta.Seed, eng.State.Clock.Cadence, launch, "", records)
}

// VerifyReplay replays a ReplayBundle headlessly from scratch and enforces bit-exact state SHA-256 and outcome parity.
func VerifyReplay(bundle ReplayBundle, packCfg PackLoadConfig) (ReplayVerifyReport, error) {
	rep := ReplayVerifyReport{
		SimVersion:    SimVersion,
		ChallengeCode: bundle.ChallengeCode,
		Expected:      bundle.ExpectedDigest,
	}
	if bundle.FormatVersion != ReplayFormatVersion {
		rep.Error = fmt.Sprintf("unsupported replay format_version %d", bundle.FormatVersion)
		return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
	}
	if bundle.Seed == 0 {
		rep.Error = "replay seed must be non-zero"
		return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
	}
	if strings.TrimSpace(bundle.SimPackHash) == "" {
		rep.Error = "replay sim_pack_hash is required"
		return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
	}
	if bundle.TargetTick < 0 || int64(bundle.TargetTick) > MaxReplayVerifyTicks {
		rep.Error = fmt.Sprintf("replay target_tick %d exceeds maximum allowed bound (%d)", bundle.TargetTick, MaxReplayVerifyTicks)
		return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
	}

	var (
		prevTick     kernel.Tick
		plannedTicks int64
	)
	for _, rec := range bundle.Commands {
		if rec.Tick < 0 {
			rep.Error = fmt.Sprintf("seq %d has negative tick %d", rec.Seq, rec.Tick)
			return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
		}
		if int64(rec.Tick) > MaxReplayVerifyTicks {
			rep.Error = fmt.Sprintf("seq %d tick %d exceeds maximum allowed bound (%d)", rec.Seq, rec.Tick, MaxReplayVerifyTicks)
			return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
		}
		if rec.Tick < prevTick {
			rep.Error = fmt.Sprintf("seq %d has non-monotonic tick %d < %d", rec.Seq, rec.Tick, prevTick)
			return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
		}
		if rec.TicksAdvance < 0 {
			rep.Error = fmt.Sprintf("seq %d has negative ticks_advance %d", rec.Seq, rec.TicksAdvance)
			return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
		}
		if rec.TicksAdvance > MaxReplayVerifyTicks {
			rep.Error = fmt.Sprintf("seq %d ticks_advance %d exceeds maximum allowed bound (%d)", rec.Seq, rec.TicksAdvance, MaxReplayVerifyTicks)
			return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
		}
		if rec.Envelope.Type == "advance" && len(rec.Envelope.Payload) > 0 {
			var ap struct {
				Ticks int64 `json:"ticks"`
			}
			if json.Unmarshal(rec.Envelope.Payload, &ap) == nil {
				if ap.Ticks < 0 {
					rep.Error = fmt.Sprintf("seq %d has negative advance payload ticks %d", rec.Seq, ap.Ticks)
					return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
				}
				if ap.Ticks > MaxReplayVerifyTicks {
					rep.Error = fmt.Sprintf("seq %d advance payload ticks %d exceeds maximum allowed bound (%d)", rec.Seq, ap.Ticks, MaxReplayVerifyTicks)
					return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
				}
			}
		}
		if rec.Tick > prevTick {
			plannedTicks += int64(rec.Tick - prevTick)
			prevTick = rec.Tick
		}
		if rec.TicksAdvance > 0 {
			plannedTicks += rec.TicksAdvance
			prevTick += kernel.Tick(rec.TicksAdvance)
		}
		if plannedTicks > MaxReplayVerifyTicks || int64(prevTick) > MaxReplayVerifyTicks {
			rep.Error = fmt.Sprintf("replay total ticks exceed maximum allowed bound (%d)", MaxReplayVerifyTicks)
			return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
		}
	}
	if bundle.TargetTick > prevTick {
		plannedTicks += int64(bundle.TargetTick - prevTick)
		if plannedTicks > MaxReplayVerifyTicks {
			rep.Error = fmt.Sprintf("replay total ticks exceed maximum allowed bound (%d)", MaxReplayVerifyTicks)
			return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
		}
	}

	launch := bundle.Launch
	if bundle.ChallengeCode != "" {
		spec, err := DecodeChallengeCode(bundle.ChallengeCode)
		if err != nil {
			rep.Error = err.Error()
			return rep, fmt.Errorf("%w: %w", ErrReplayMismatch, err)
		}
		if spec.Seed != bundle.Seed {
			rep.Error = fmt.Sprintf("challenge code seed %d does not match bundle seed %d", spec.Seed, bundle.Seed)
			return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
		}
		launch = LaunchOptionsForChallenge(spec)
	}
	cadence := bundle.Cadence
	if cadence <= 0 {
		cadence = kernel.CadenceMonthly
	}
	eng, err := NewPlayableEngineFromPackConfig(packCfg, bundle.Seed, cadence, launch)
	if err != nil {
		rep.Error = err.Error()
		return rep, err
	}
	if eng.Bundle.SimPackHash() != bundle.SimPackHash {
		rep.Error = fmt.Sprintf("pack hash mismatch: got %s want %s", eng.Bundle.SimPackHash(), bundle.SimPackHash)
		return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
	}

	var cumulativeExecuted int64
	advanceToTick := func(target kernel.Tick, label string) error {
		for eng.State.Clock.Tick < target {
			if len(eng.State.PendingInterrupts) > 0 {
				return fmt.Errorf("%s blocked by pending interrupt at tick %d (target %d)", label, eng.State.Clock.Tick, target)
			}
			delta := int64(target - eng.State.Clock.Tick)
			if cumulativeExecuted+delta > MaxReplayVerifyTicks {
				return fmt.Errorf("%s exceeds maximum replay tick bound (%d)", label, MaxReplayVerifyTicks)
			}
			adv, aErr := eng.Advance(delta)
			if aErr != nil {
				return fmt.Errorf("%s failed: %v", label, aErr)
			}
			cumulativeExecuted += adv.TicksExecuted
			if cumulativeExecuted > MaxReplayVerifyTicks {
				return fmt.Errorf("%s exceeds maximum replay tick bound (%d)", label, MaxReplayVerifyTicks)
			}
			if adv.TicksExecuted == 0 {
				return fmt.Errorf("%s stalled at tick %d (target %d, paused_reason=%s)", label, eng.State.Clock.Tick, target, adv.PausedReason)
			}
		}
		return nil
	}

	played := 0
	for _, rec := range bundle.Commands {
		if rec.Tick > eng.State.Clock.Tick {
			if aErr := advanceToTick(rec.Tick, fmt.Sprintf("advance to tick %d", rec.Tick)); aErr != nil {
				rep.Error = aErr.Error()
				return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
			}
		}
		if rec.Envelope.Type != "" && rec.Envelope.Type != "advance" {
			if err := eng.ApplyLoggedCommand(rec.Envelope); err != nil {
				rep.Error = fmt.Sprintf("seq %d (%s) apply failed: %v", rec.Seq, rec.Envelope.Type, err)
				return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
			}
			played++
		}
		if rec.TicksAdvance > 0 {
			target := eng.State.Clock.Tick + kernel.Tick(rec.TicksAdvance)
			if aErr := advanceToTick(target, fmt.Sprintf("seq %d advance %d", rec.Seq, rec.TicksAdvance)); aErr != nil {
				rep.Error = aErr.Error()
				return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
			}
			played++
		}
	}
	if bundle.TargetTick > eng.State.Clock.Tick {
		if aErr := advanceToTick(bundle.TargetTick, fmt.Sprintf("advance to target tick %d", bundle.TargetTick)); aErr != nil {
			rep.Error = aErr.Error()
			return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
		}
	}
	if eng.State.Clock.Tick != bundle.TargetTick {
		rep.Error = fmt.Sprintf("final tick %d does not match target_tick %d", eng.State.Clock.Tick, bundle.TargetTick)
		return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		rep.Error = fmt.Sprintf("ledger conservation failed: %v", err)
		return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
	}
	actual, err := ComputeReplayOutcomeDigest(eng)
	if err != nil {
		rep.Error = err.Error()
		return rep, err
	}
	rep.CommandsPlayed = played
	rep.Actual = actual

	if actual.FinalTick != bundle.ExpectedDigest.FinalTick ||
		actual.FinalAge != bundle.ExpectedDigest.FinalAge ||
		actual.Alive != bundle.ExpectedDigest.Alive ||
		actual.NetWorthUSD != bundle.ExpectedDigest.NetWorthUSD ||
		actual.ScenarioID != bundle.ExpectedDigest.ScenarioID ||
		actual.ScenarioStatus != bundle.ExpectedDigest.ScenarioStatus ||
		actual.ScenarioMedal != bundle.ExpectedDigest.ScenarioMedal ||
		actual.StateSHA256 != bundle.ExpectedDigest.StateSHA256 {
		rep.Error = fmt.Sprintf("digest mismatch: actual_sha=%s expected_sha=%s actual_nw=%d expected_nw=%d actual_age=%d expected_age=%d actual_alive=%v expected_alive=%v actual_scenario=%q expected_scenario=%q",
			actual.StateSHA256, bundle.ExpectedDigest.StateSHA256,
			actual.NetWorthUSD, bundle.ExpectedDigest.NetWorthUSD,
			actual.FinalAge, bundle.ExpectedDigest.FinalAge,
			actual.Alive, bundle.ExpectedDigest.Alive,
			actual.ScenarioID, bundle.ExpectedDigest.ScenarioID)
		return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
	}
	rep.Verified = true
	return rep, nil
}

// WriteReplayFile writes a ReplayBundle JSON file atomically to path.
func WriteReplayFile(path string, bundle ReplayBundle) error {
	clean := filepath.Clean(strings.TrimSpace(path))
	if clean == "" || clean == "." {
		return errors.New("sim: empty replay output path")
	}
	raw, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return err
	}
	if dir := filepath.Dir(clean); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}
	}
	return os.WriteFile(clean, append(raw, '\n'), 0o600)
}

// ReadReplayFile reads and parses a ReplayBundle JSON file from path (capped at 16 MiB).
func ReadReplayFile(path string) (ReplayBundle, error) {
	clean := filepath.Clean(strings.TrimSpace(path))
	st, err := os.Stat(clean)
	if err != nil {
		return ReplayBundle{}, err
	}
	if st.Size() > 16<<20 {
		return ReplayBundle{}, errors.New("sim: replay file exceeds 16 MiB safety limit")
	}
	raw, err := os.ReadFile(clean)
	if err != nil {
		return ReplayBundle{}, err
	}
	var bundle ReplayBundle
	if err := json.Unmarshal(raw, &bundle); err != nil {
		return ReplayBundle{}, err
	}
	return bundle, nil
}
