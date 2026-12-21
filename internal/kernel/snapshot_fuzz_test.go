package kernel_test

import (
	"testing"

	"birthseed/internal/kernel"
)

func FuzzDecodeSnapshot(f *testing.F) {
	reg := kernel.NewComponentRegistry()
	_ = kernel.RegisterComponent[struct{ V int }](reg, "test:comp", 1, nil)
	ws := kernel.NewWorldState(7, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	ent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(ent, reg, "test:comp", struct{ V int }{V: 42})
	if raw, err := kernel.EncodeSnapshot(ws, kernel.SnapshotMeta{SimVersion: "2.1.2"}, reg); err == nil {
		f.Add(raw)
	}
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"format_version":999}`))
	f.Add([]byte(`not-json`))

	f.Fuzz(func(t *testing.T, data []byte) {
		decoded, _, err := kernel.DecodeSnapshot(data, reg)
		if err != nil {
			return
		}
		if decoded == nil || decoded.Ledger == nil {
			t.Fatalf("DecodeSnapshot returned nil WorldState or Ledger without error")
		}
		if cErr := decoded.Ledger.VerifyConservation(); cErr != nil {
			t.Fatalf("decoded snapshot failed VerifyConservation: %v", cErr)
		}
	})
}
