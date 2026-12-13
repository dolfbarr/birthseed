package kernel

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
)

const SnapshotFormatVersion = 3

var (
	ErrUnsupportedSnapshotVersion = errors.New("kernel: unsupported snapshot format version")
	ErrSnapshotChecksumMismatch   = errors.New("kernel: snapshot checksum mismatch")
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

func computeSnapshotChecksum(env SnapshotEnvelope) string {
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "v=%d|sim=%s|pack=%s|wd=%s|t=%d|",
		env.FormatVersion, env.SimVersion, env.PackSimHash, env.WorldDataHash, env.Tick)
	_, _ = h.Write(env.PRNGState)
	_, _ = h.Write([]byte("|"))
	_, _ = h.Write(env.StatePayload)
	return hex.EncodeToString(h.Sum(nil))
}

// EncodeSnapshot serializes state into a canonical, checksum-protected SnapshotEnvelope JSON payload.
func EncodeSnapshot(state *WorldState, meta SnapshotMeta, reg *ComponentRegistry) ([]byte, error) {
	if state == nil {
		return nil, fmt.Errorf("encode snapshot: nil world state")
	}
	for _, id := range state.Entities.AllIDs() {
		e := state.Entities.Get(id)
		if err := e.FlushComponents(); err != nil {
			return nil, fmt.Errorf("encode snapshot flush entity %d: %w", id, err)
		}
		if reg != nil {
			for compID, compEnv := range e.Components {
				if _, err := reg.ValidateEnvelope(compID, compEnv); err != nil {
					return nil, fmt.Errorf("encode snapshot entity %d: %w", id, err)
				}
			}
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
	return json.Marshal(env)
}

// DecodeSnapshot verifies version and checksum, restores WorldState + RNG, upcasts/validates components,
// and runs WorldState.RebuildIndexes() unconditionally.
func DecodeSnapshot(data []byte, reg *ComponentRegistry) (*WorldState, SnapshotEnvelope, error) {
	var env SnapshotEnvelope
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, env, fmt.Errorf("decode snapshot envelope: %w", err)
	}
	if env.FormatVersion != SnapshotFormatVersion {
		return nil, env, fmt.Errorf("%w: got %d, want %d", ErrUnsupportedSnapshotVersion, env.FormatVersion, SnapshotFormatVersion)
	}
	expected := computeSnapshotChecksum(env)
	if env.Checksum != expected {
		return nil, env, fmt.Errorf("%w: got %s, want %s", ErrSnapshotChecksumMismatch, env.Checksum, expected)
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
			for compID, compEnv := range e.Components {
				upcasted, err := reg.ValidateEnvelope(compID, compEnv)
				if err != nil {
					return nil, env, fmt.Errorf("decode snapshot entity %d: %w", id, err)
				}
				e.Components[compID] = upcasted
			}
		}
	}
	return &state, env, nil
}
