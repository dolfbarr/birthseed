package sim_test

import (
	"encoding/json"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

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
			t.Fatalf("Preview(%q) mutated engine state", cmdType)
		}
	})
}
