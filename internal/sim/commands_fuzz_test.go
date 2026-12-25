package sim_test

import (
	"crypto/sha256"
	"encoding/json"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func stateAndRNGDigest(tb testing.TB, eng *sim.Engine) [32]byte {
	tb.Helper()
	snap, err := eng.EncodeSnapshot()
	if err != nil {
		tb.Fatalf("EncodeSnapshot: %v", err)
	}
	h := sha256.New()
	_, _ = h.Write(snap)
	if eng.State != nil && eng.State.RNG != nil {
		rngRaw, _ := json.Marshal(eng.State.RNG)
		_, _ = h.Write(rngRaw)
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func FuzzCommandPlanPayload(f *testing.F) {
	f.Add(uint16(0), []byte(`{}`))
	f.Add(uint16(1), []byte(`{"focus":"rest"}`))
	f.Add(uint16(5), []byte(`{"qty":-999999999}`))
	f.Add(uint16(10), []byte(`not-json`))

	eng, err := sim.NewPlayableModernEngine(20262121, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		f.Fatalf("NewPlayableModernEngine: %v", err)
	}
	cmds := eng.RegisteredCommands()
	if len(cmds) == 0 {
		f.Fatal("no registered commands")
	}
	baselineDigest := stateAndRNGDigest(f, eng)

	f.Fuzz(func(t *testing.T, cmdIdx uint16, payload []byte) {
		if len(payload) > 16384 {
			return
		}
		cmdType := cmds[int(cmdIdx)%len(cmds)]
		prevMut := eng.StateMutationSeq()
		_ = eng.Preview("en", kernel.CommandEnvelope{
			Type:    cmdType,
			Payload: json.RawMessage(payload),
		})
		if eng.StateMutationSeq() != prevMut {
			t.Fatalf("Preview(%q) mutated engine mutation counter", cmdType)
		}
		afterDigest := stateAndRNGDigest(t, eng)
		if afterDigest != baselineDigest {
			t.Fatalf("Preview(%q) mutated WorldState or RNG digest", cmdType)
		}
	})
}
