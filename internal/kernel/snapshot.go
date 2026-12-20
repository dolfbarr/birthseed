package kernel

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
)

const (
	// SnapshotFormatVersion is the canonical latest SnapshotEnvelope container format.
	SnapshotFormatVersion = 3
	// MinSupportedSnapshotFormatVersion is the oldest SnapshotEnvelope format accepted via upcasters.
	MinSupportedSnapshotFormatVersion = 3
	// MaxSnapshotBytes bounds raw JSON snapshot decoding payloads (64 MiB).
	MaxSnapshotBytes = 64 << 20
)

// SnapshotEnvelopeUpcaster migrates a checksum-verified SnapshotEnvelope from FormatVersion v toward SnapshotFormatVersion.
type SnapshotEnvelopeUpcaster func(SnapshotEnvelope) (SnapshotEnvelope, error)

var defaultSnapshotEnvelopeUpcasters = map[int]SnapshotEnvelopeUpcaster{}

var (
	ErrUnsupportedSnapshotVersion = errors.New("kernel: unsupported snapshot format version")
	ErrSnapshotChecksumMismatch   = errors.New("kernel: snapshot checksum mismatch")
	ErrSnapshotTooLarge           = errors.New("kernel: snapshot exceeds maximum allowed size")
)

// SnapshotEnvelope is the canonical versioned wire/storage wrapper for WorldState keyframes.
// PRNGState is persisted explicitly alongside StatePayload and protected by a SHA-256 checksum.
type SnapshotEnvelope struct {
	FormatVersion int             `json:"format_version"`
	SimVersion    string          `json:"sim_version"`
	PackSimHash   string          `json:"pack_sim_hash"`
	WorldDataHash string          `json:"world_data_hash,omitempty"`
	Tick          Tick            `json:"tick"`
	PRNGState     json.RawMessage `json:"prng_state"`
	StatePayload  json.RawMessage `json:"state_payload"`
	Checksum      string          `json:"checksum"`
}

// SnapshotMeta carries build and scenario-pack hashes embedded into each snapshot.
type SnapshotMeta struct {
	SimVersion    string
	PackSimHash   string
	WorldDataHash string
}

// CommandEnvelope is the storage/transport-safe command wrapper defined in kernel
// so internal/storage can persist command_log entries without importing internal/sim.
type CommandEnvelope struct {
	IdempotencyKey string          `json:"idempotency_key,omitempty"`
	TimelineID     string          `json:"timeline_id,omitempty"`
	ExpectedSeq    uint64          `json:"expected_seq,omitempty"`
	Tick           Tick            `json:"tick"`
	SeqNo          uint64          `json:"seq_no"`
	Type           string          `json:"type"`
	Payload        json.RawMessage `json:"payload"`
}

// WorldCatalog is the read-only definition lookup interface injected into TickContext
// so domain systems never import packs or yaml.v3 directly.
type WorldCatalog interface {
	StatDef(id StatID) (StatDef, bool)
	ItemDef(id string) (ItemDef, bool)
	ResourceDef(id ResourceID) (ResourceDef, bool)
	SimPackHash() string
}

// RulesetProvider is an optional interface implemented by pack bundles providing
// an era/scenario WorldRuleset without coupling internal/kernel to domain packages.
type RulesetProvider interface {
	Ruleset() any
}

func computeSnapshotChecksum(env SnapshotEnvelope) string {
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "v=%d|sim=%s|pack=%s|wd=%s|t=%d|",
		env.FormatVersion, env.SimVersion, env.PackSimHash, env.WorldDataHash, env.Tick)
	_, _ = h.Write(env.PRNGState)
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write(env.StatePayload)
	return hex.EncodeToString(h.Sum(nil))
}

var snapshotStateSentinel = []byte(`"__BIRTHSEED_STATE__"`)

// EncodeSnapshot serializes state into a canonical, checksum-protected SnapshotEnvelope JSON payload.
func EncodeSnapshot(state *WorldState, meta SnapshotMeta, reg *ComponentRegistry) ([]byte, error) {
	if state == nil {
		return nil, fmt.Errorf("encode snapshot: nil world state")
	}
	for _, id := range state.Entities.AllIDs() {
		e := state.Entities.Get(id)
		if err := e.FlushAndValidate(reg); err != nil {
			return nil, fmt.Errorf("encode snapshot entity %d: %w", id, err)
		}
	}
	prngBytes, err := json.Marshal(state.RNG)
	if err != nil {
		return nil, fmt.Errorf("encode snapshot prng: %w", err)
	}
	stateBytes, err := json.Marshal(state)
	if err != nil {
		return nil, fmt.Errorf("encode snapshot state: %w", err)
	}
	env := SnapshotEnvelope{
		FormatVersion: SnapshotFormatVersion,
		SimVersion:    meta.SimVersion,
		PackSimHash:   meta.PackSimHash,
		WorldDataHash: meta.WorldDataHash,
		Tick:          state.Clock.Tick,
		PRNGState:     prngBytes,
		StatePayload:  stateBytes,
	}
	env.Checksum = computeSnapshotChecksum(env)

	// Fast-path envelope serialization avoids json/v2 re-scanning/reformatting the ~1.5 MB StatePayload.
	envMetaOnly := env
	envMetaOnly.StatePayload = snapshotStateSentinel
	metaBytes, err := json.Marshal(envMetaOnly)
	if err != nil {
		return nil, err
	}
	if idx := bytes.Index(metaBytes, snapshotStateSentinel); idx >= 0 && bytes.Count(metaBytes, snapshotStateSentinel) == 1 {
		out := make([]byte, 0, len(metaBytes)-len(snapshotStateSentinel)+len(stateBytes))
		out = append(out, metaBytes[:idx]...)
		out = append(out, stateBytes...)
		out = append(out, metaBytes[idx+len(snapshotStateSentinel):]...)
		return out, nil
	}
	return json.Marshal(env)
}

// DecodeSnapshot verifies version and checksum, upcasts envelopes & components deterministically,
// restores WorldState + RNG, and runs WorldState.RebuildIndexes() unconditionally.
func DecodeSnapshot(data []byte, reg *ComponentRegistry) (*WorldState, SnapshotEnvelope, error) {
	return DecodeSnapshotWithUpcasters(data, reg, defaultSnapshotEnvelopeUpcasters)
}

// DecodeSnapshotReader reads a bounded snapshot envelope stream (<= MaxSnapshotBytes) and decodes it.
func DecodeSnapshotReader(
	r io.Reader,
	reg *ComponentRegistry,
	upcasters map[int]SnapshotEnvelopeUpcaster,
) (*WorldState, SnapshotEnvelope, error) {
	if r == nil {
		return nil, SnapshotEnvelope{}, fmt.Errorf("kernel: nil snapshot reader")
	}
	raw, err := io.ReadAll(io.LimitReader(r, MaxSnapshotBytes+1))
	if err != nil {
		return nil, SnapshotEnvelope{}, fmt.Errorf("read snapshot: %w", err)
	}
	if int64(len(raw)) > MaxSnapshotBytes {
		return nil, SnapshotEnvelope{}, fmt.Errorf("%w: exceeds %d bytes", ErrSnapshotTooLarge, MaxSnapshotBytes)
	}
	return DecodeSnapshotWithUpcasters(raw, reg, upcasters)
}

// DecodeSnapshotWithUpcasters verifies the raw envelope checksum first, runs registered format-version
// upcasters toward SnapshotFormatVersion, validates sorted component envelopes, and rebuilds indexes.
func DecodeSnapshotWithUpcasters(
	data []byte,
	reg *ComponentRegistry,
	upcasters map[int]SnapshotEnvelopeUpcaster,
) (*WorldState, SnapshotEnvelope, error) {
	if int64(len(data)) > MaxSnapshotBytes {
		return nil, SnapshotEnvelope{}, fmt.Errorf("%w: %d > %d", ErrSnapshotTooLarge, len(data), MaxSnapshotBytes)
	}
	var env SnapshotEnvelope
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, env, fmt.Errorf("decode snapshot envelope: %w", err)
	}
	if env.FormatVersion < MinSupportedSnapshotFormatVersion || env.FormatVersion > SnapshotFormatVersion {
		return nil, env, fmt.Errorf("%w: got %d, want [%d..%d]", ErrUnsupportedSnapshotVersion, env.FormatVersion, MinSupportedSnapshotFormatVersion, SnapshotFormatVersion)
	}
	// Verify SHA-256 checksum against the original persisted raw envelope before running upcasters.
	expected := computeSnapshotChecksum(env)
	if env.Checksum != expected {
		return nil, env, fmt.Errorf("%w: got %s, want %s", ErrSnapshotChecksumMismatch, env.Checksum, expected)
	}
	for env.FormatVersion < SnapshotFormatVersion {
		up, ok := upcasters[env.FormatVersion]
		if !ok || up == nil {
			return nil, env, fmt.Errorf("%w: missing upcaster for format_version %d", ErrUnsupportedSnapshotVersion, env.FormatVersion)
		}
		prevVer := env.FormatVersion
		nextEnv, err := up(env)
		if err != nil {
			return nil, env, fmt.Errorf("upcast snapshot format %d: %w", prevVer, err)
		}
		if nextEnv.FormatVersion <= prevVer || nextEnv.FormatVersion > SnapshotFormatVersion {
			return nil, env, fmt.Errorf("%w: invalid upcast target version %d from %d", ErrUnsupportedSnapshotVersion, nextEnv.FormatVersion, prevVer)
		}
		env = nextEnv
	}

	var state WorldState
	if err := json.Unmarshal(env.StatePayload, &state); err != nil {
		return nil, env, fmt.Errorf("decode snapshot state: %w", err)
	}
	rng := &RNG{}
	if err := json.Unmarshal(env.PRNGState, rng); err != nil {
		return nil, env, fmt.Errorf("decode snapshot prng: %w", err)
	}
	state.RNG = rng
	state.RebuildIndexes()

	if reg != nil {
		for _, id := range state.Entities.AllIDs() {
			e := state.Entities.Get(id)
			if len(e.Components) == 0 {
				continue
			}
			compIDs := make([]string, 0, len(e.Components))
			for compID := range e.Components {
				compIDs = append(compIDs, compID)
			}
			slices.Sort(compIDs)
			for _, compID := range compIDs {
				upcasted, err := reg.ValidateEnvelope(compID, e.Components[compID])
				if err != nil {
					return nil, env, fmt.Errorf("decode snapshot entity %d: %w", id, err)
				}
				upcasted.validated = true
				e.Components[compID] = upcasted
			}
		}
	}
	return &state, env, nil
}
