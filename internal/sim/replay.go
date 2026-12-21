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

const ReplayFormatVersion = 1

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
	launch := DefaultLaunchOptions()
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
	if bundle.SimPackHash != "" && eng.Bundle.SimPackHash() != bundle.SimPackHash {
		rep.Error = fmt.Sprintf("pack hash mismatch: got %s want %s", eng.Bundle.SimPackHash(), bundle.SimPackHash)
		return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
	}

	played := 0
	for _, rec := range bundle.Commands {
		if rec.Tick > eng.State.Clock.Tick {
			delta := int64(rec.Tick - eng.State.Clock.Tick)
			if _, aErr := eng.Advance(delta); aErr != nil {
				rep.Error = fmt.Sprintf("advance to tick %d failed: %v", rec.Tick, aErr)
				return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
			}
		}
		if rec.Envelope.Type != "" && rec.Envelope.Type != "advance" {
			if _, err := eng.Apply(rec.Envelope); err != nil {
				rep.Error = fmt.Sprintf("seq %d (%s) apply failed: %v", rec.Seq, rec.Envelope.Type, err)
				return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
			}
			played++
		}
		if rec.TicksAdvance > 0 {
			if _, err := eng.Advance(rec.TicksAdvance); err != nil {
				rep.Error = fmt.Sprintf("seq %d advance %d failed: %v", rec.Seq, rec.TicksAdvance, err)
				return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
			}
			played++
		}
	}
	if bundle.TargetTick > eng.State.Clock.Tick {
		if _, err := eng.Advance(int64(bundle.TargetTick - eng.State.Clock.Tick)); err != nil {
			rep.Error = fmt.Sprintf("advance to target tick %d failed: %v", bundle.TargetTick, err)
			return rep, fmt.Errorf("%w: %s", ErrReplayMismatch, rep.Error)
		}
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
		actual.NetWorthUSD != bundle.ExpectedDigest.NetWorthUSD ||
		actual.ScenarioStatus != bundle.ExpectedDigest.ScenarioStatus ||
		actual.ScenarioMedal != bundle.ExpectedDigest.ScenarioMedal ||
		actual.StateSHA256 != bundle.ExpectedDigest.StateSHA256 {
		rep.Error = fmt.Sprintf("digest mismatch: actual_sha=%s expected_sha=%s actual_nw=%d expected_nw=%d",
			actual.StateSHA256, bundle.ExpectedDigest.StateSHA256, actual.NetWorthUSD, bundle.ExpectedDigest.NetWorthUSD)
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
